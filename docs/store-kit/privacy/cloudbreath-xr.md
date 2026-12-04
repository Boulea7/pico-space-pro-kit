# 云息 Cloudbreath 隐私政策（中英双语草稿） / Cloudbreath Privacy Policy (Bilingual Draft)

> 文档性质：`docs/store-kit/privacy/` 下的商店上架隐私政策草稿，中文在前、English 在后。
> 事实核对日期：2026-12-04。事实来源仓库：`/Users/ln/Developer/Personal/cloudbreath-xr`
> （公开仓库 https://github.com/Boulea7/cloudbreath-xr ，仓库地址亦登记于
> `vibelab.yaml` 的 `build.repo_url`）。下文行内「来源」路径均相对于该来源仓库根目录；
> 关键结论的汇总出处与「待核」项见文末附录 A / Appendix A。
> 占位符 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 须由发布者填写后再提交商店；
> 本草稿不编造发行主体、邮箱或政策网址。本草稿仅写入本输出文件，未修改来源仓库或看板仓库的其他文件。

---

# 第一部分 · 中文隐私政策

## 云息 Cloudbreath 隐私政策

- 应用名称：云息 Cloudbreath
- 包名：`io.github.boulea7.cloudbreath`
- 版本：0.1.0（versionCode 1）
- 适用平台：PICO Space Pro / PICO OS 6；PICO Spatial SDK 6.3.4；minSdk 32、targetSdk 35；arm64-v8a
- 政策生效日期：{{生效日期}}（本草稿核对日为 2026-12-04）
- 政策网址：{{隐私政策网址}}
- 发行主体：{{发行主体}}
- 联系邮箱：{{联系邮箱}}

（应用标识、版本与平台事实来源：`vibelab.yaml` 的 `app.name`、`version.name`、`build` 节；
`app/build.gradle.kts` 的 `defaultConfig`；`README.md` 标题与第 3–4 行。）

云息是一款面向 PICO Space Pro 的**完全离线**空间呼吸练习应用，提供 4-7-8、方块、共振三种呼吸节律、
两个无语音练习序列、CC0 音景混音、自动打卡与打卡日历统计。我们的核心承诺是：**设计上不收集、不上传、
不共享任何个人信息；打卡日历与练习记录只保存在你的头显本机，不离开设备。** 请在使用本应用前阅读本政策。
（来源：`README.md` 第 3–4、31、156–173 行；`PRIVACY.md` 第 10–11 行）

## 一、我们收集与存储的数据

云息无账号、无登录、无注册，不要求手机号、邮箱或任何身份信息。应用仅在设备私有存储中写入以下两类数据，
均不包含身份信息：（来源：`README.md` 第 31、158–171 行；`PRIVACY.md` 第 17、26–39 行）

| 数据类别 | 存储位置 | 具体内容 | 用途 |
| --- | --- | --- | --- |
| 应用设置 | `SharedPreferences("cloudbreath_settings")` | 语言（简体中文 / English）、三档字号、减少透明度、减少动效、触觉开关、提示音开关与音量、雨 / 森林鸟鸣 / 风三个音景通道各自的开关与音量 | 记住偏好，重启后恢复 |
| 打卡与练习记录 | 应用私有目录 `filesDir/cloudbreath/journal.json`，并保留 `journal.json.bak` 备份 | 每次练习的日期时间、呼吸模式（4-7-8 / 方块 / 共振）或练习序列 `programId`、计划时长与实际活跃时长、完成方式（自然完成 / 提前结束）、`completed` 标记等 | 打卡日历、近 7 天趋势柱、连续天数、累计分钟 / 次数、本月打卡天数与最近记录 |

打卡日历窗口展示的连续天数、累计分钟、练习次数、本月天数、近 7 天练习趋势与月历五档强度格，
全部由上述本机记录在设备上计算生成，不经过任何网络或服务器。（来源：`README.md` 第 24–29、
166–168 行；`PRIVACY.md` 第 38–39 行；`vibelab.yaml` `version.notes` 关于 `programId` 与 schemaVersion 1 的说明）

打卡文件采用「写入 `journal.json.tmp` → flush + fsync → 原子改名」方式更新，每次提交前保留
`journal.json.bak`；主文件损坏时隔离为 `journal.corrupt-<时间戳>.json` 并尝试从备份恢复。
该目录属于 Android 应用私有目录，其他应用无法访问；清单声明 `android:allowBackup="false"`，
打卡数据不会进入系统云备份。（来源：`README.md` 第 32–33、167–168 行；`PRIVACY.md` 第 33–36 行；
`app/src/main/AndroidManifest.xml` 中 `<application android:allowBackup="false" ...>`）

云息不收集设备标识符、精确或粗略位置、相机 / 麦克风内容、通讯录、相册、短信、生物特征，
也不采集心率等健康生理数据；应用不读取、不记录、不上传头部追踪、眼动或手部追踪数据。
（来源：`app/src/main/AndroidManifest.xml` 全文未声明任何 `uses-permission`；
`app/build.gradle.kts` 的 `dependencies` 中无统计、广告、崩溃上报或网络库；`README.md` 第 160–163 行）

## 二、权限与设备能力

1. **不申请任何权限**：`app/src/main/AndroidManifest.xml` 中没有任何 `<uses-permission>` 声明，
   因此应用没有 `android.permission.INTERNET`，在 Android 系统层面不具备发起网络连接的权限；
   也不申请相机、麦克风、位置、通讯录、存储、身体 / 手部 / 眼动追踪或
   `com.picovr.permission.SPATIAL_DATA` 等运行时权限。（来源：`app/src/main/AndroidManifest.xml` 全文；
   `README.md` 第 160–161 行；`PRIVACY.md` 第 15–16、43–44 行）
2. **头部追踪特性为非强制**：清单声明
   `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false" android:version="1" />`，
   仅表示应用可在支持头部追踪的设备上运行，不是权限申请，也不涉及数据采集。
   （来源：`app/src/main/AndroidManifest.xml` 第 4–7 行；`PRIVACY.md` 第 48–49 行）
3. **注视、捏合与手柄输入由系统提供**：注视悬停、捏合手势、手柄射线与扳机、键盘按键均由
   PICO OS 系统输入链派发为标准交互事件，云息只接收事件（如点击、悬停、按键），
   不调用眼动 / 手部追踪专属 API，不读取追踪数据流。提交清单的特性标签仅如实声明
   `controller_support`（手柄支持）。（来源：`app/src/main/AndroidManifest.xml` 第 9–10 行注释；
   `vibelab.yaml` `build.features` 及注释；`docs/submission/cloudbreath-xr.md` 第 56–61 行的输入兜底说明）
4. **音频全部本地播放**：三套音景与提示 / 完成音为随 APK 打包的音频文件，播放、混音与淡入淡出
   全部在设备本地完成，播放过程不产生网络请求；UI 系统音效由 PICO OS 6 系统提供。
   （来源：`README.md` 第 20–21、169 行；`ASSET_CREDITS.md` 第 45–49 行）

## 三、网络使用、第三方组件与许可

云息默认且唯一的网络状态是**不联网**：清单无 INTERNET 权限，应用内不加载任何远程内容、字体、图片或脚本，
不集成统计、广告、崩溃上报、推送或第三方分析 SDK。（来源：`README.md` 第 31、158–163、169 行；
`PRIVACY.md` 第 18–19、56 行；`app/build.gradle.kts` `dependencies`）

应用包含或依赖的第三方组件及其许可如下：

| 组件 / 素材 | 用途与分发方式 | 许可 | 事实来源 |
| --- | --- | --- | --- |
| 云息应用代码 | 应用本体，开源仓库公开 | MIT License，Copyright (c) 2026 Boulea7 | 来源仓库 `LICENSE`；`README.md` 第 177 行 |
| 5 个音频文件（雨、森林鸟鸣、风三套循环音景，相位钟声、完成轻音，位于 `app/src/main/assets/audio/`） | 随 APK 打包、本地播放 | CC0-1.0 公有领域贡献（无法定署名义务）；逐条原始来源（OpenGameArt / Freesound 页面）、作者署名与文件校验见 `ASSET_CREDITS.md`；本应用未使用任何 CC-BY / OGA-BY 等带署名义务音频 | `ASSET_CREDITS.md` 第 1–7、31–43 行；`README.md` 第 178–181 行；许可文本 https://creativecommons.org/publicdomain/zero/1.0/ （2026-12-04 访问返回 200） |
| Noto Sans SC 字体 | 仅用于商店海报 / 详情图等物料的文字渲染管线（`tools/make_poster.py`），许可文本随仓 `tools/fonts/NotoSansSC-OFL.txt` | SIL Open Font License 1.1 | `README.md` 第 42–46、184–185 行；`ASSET_CREDITS.md` 第 22–26 行 |
| AndroidX 基础库（`androidx.core:core-ktx` 1.13.0、`androidx.annotation:annotation` 1.7.0、`androidx.appcompat:appcompat` 1.6.1） | 编译期依赖，运行时随 Android 应用使用 | Apache License 2.0（许可文本 https://www.apache.org/licenses/LICENSE-2.0 ，2026-12-04 访问返回 200） | `app/build.gradle.kts` `dependencies`；`gradle/libs.versions.toml` |
| Kotlin 标准库与 Kotlin 2.1.20 工具链 | 应用语言与运行时 | Apache License 2.0（Kotlin 项目公开许可；具体随附许可文本以构建产物为准，待核） | `gradle/libs.versions.toml` `kotlin = "2.1.20"` |
| PICO Spatial SDK 6.3.4（`com.pico.spatial:bom:6.3.4` 及 core / foundation / ui.platform / ui.foundation / ui.design / ui.sense / ui.tracking 构件） | PICO 平台空间 UI 与运行时能力，由 PICO OS 6 设备系统提供 | 平台 SDK，许可条款以 PICO 官方 SDK 许可协议为准（许可文本未包含在本仓库内，待核） | `vibelab.yaml` `spatial.sdk`；`app/build.gradle.kts` `dependencies`；`AndroidManifest.xml` 的 `pico.spatial.use_experimental_api` meta-data |
| JUnit 4.13.2、org.json 20240303、Robolectric 4.18.1、Roborazzi 1.49.0、AndroidX Test | 仅用于 JVM 单元测试与商店截图渲染（`testImplementation`），不打包进发布 APK | 各自开源许可（JUnit EPL、Robolectric/Roborazzi 等以其项目许可为准） | `app/build.gradle.kts` `dependencies` 中 `testImplementation` 段；`README.md` 第 121–127 行 |

PICO Spatial SDK 与 AndroidX 是平台 / 基础库：云息不通过这些库向其开发者发送你的练习数据；
设备上的系统音效由 PICO OS 提供，不属于本应用分发的音频文件。（来源：`PRIVACY.md` 第 58–59 行；
`ASSET_CREDITS.md` 第 45–49 行）

## 四、第三方共享、转让与公开披露

我们不会向任何第三方共享、出售、出租或转让你的数据，也不存在数据委托处理方；
应用内没有任何网络端点，因此不存在数据上传或第三方接收环节。若未来版本改变这一设计，
我们将更新本政策并在商店页面与应用内提示。（来源：`PRIVACY.md` 第 53–59 行；
本政策第一节、第二节所列清单与依赖事实）

## 五、你对数据的权利与控制

由于数据仅存于本机且无账号体系，你可以随时完全控制这些数据：

- **查看**：打开应用内「打卡日历」第二窗口（`cloudbreath_journal`），查看全部月历打卡、
  近 7 天趋势、连续天数、累计分钟 / 次数、本月天数与最近 20 条记录；设置子窗口可查看全部偏好。
  （来源：`README.md` 第 24–29、87–88 行）
- **删除**：在「设置 → 数据与隐私 → 清空全部打卡数据」中经二次确认后，应用删除
  `journal.json` 及其备份 / 临时 / 隔离文件；也可在 Android 系统设置中清除应用数据，
  或直接卸载应用——卸载将删除应用私有目录中的全部数据与 `SharedPreferences` 设置。
  （来源：`README.md` 第 88、170–171 行；`PRIVACY.md` 第 67–69 行）
- **更正 / 重新统计**：打卡记录为练习事实记录，不提供逐条编辑；如需重新开始统计，使用
  「清空全部打卡数据」即可。（来源：`PRIVACY.md` 第 70–71 行）
- **撤回同意 / 注销**：本应用不基于同意开展任何数据处理；无账号体系，无需账号注销；
  卸载即停止一切本地存储。（来源：`PRIVACY.md` 第 72–73 行）
- **个性化推荐与广告**：应用不含个性化推荐、广告或广告标识符，无需关闭。
  （来源：`README.md` 第 162–163 行；`PRIVACY.md` 第 74 行）

## 六、健康与安全免责声明（非医疗建议）

云息提供的呼吸节律引导、计时、音景与练习统计仅为**放松、正念与日常健康管理的辅助工具**，
**不构成医疗建议、医学诊断、治疗方案或急救服务**，也不能替代医生或合格医疗专业人员的评估与指导。
（本节为按上架要求新增的通用起草文本；来源仓库 `PRIVACY.md` 无对应章节、应用源码中未检索到
医疗免责文案，发布前建议由 `{{发行主体}}` 法务 / 专业人员复核——待核）

- 呼吸练习包含延长屏息等节律（如 4-7-8 的屏息 7 秒），可能不适合部分人群。
  若你患有呼吸系统疾病、心血管疾病、高血压、癫痫、眩晕症、焦虑或惊恐障碍，
  或处于妊娠、术后恢复及其他健康状况、正在接受治疗，请在使用前咨询医生或合格医疗专业人员。
- 练习过程中如出现头晕、头痛、气短、胸闷、心悸、恶心、手脚发麻或其他不适，
  应立即停止练习、摘下头显并在必要时寻求医疗帮助；如遇紧急情况，请拨打当地急救电话。
- 本应用不采集任何生理指标，不具备健康监测、异常预警或急症识别能力。
- 在适用法律允许的最大范围内，`{{发行主体}}` 不对因使用或无法使用本应用而产生的
  任何健康相关后果承担责任。

## 七、未成年人保护

云息是面向一般用户的放松与呼吸练习工具，不针对未成年人设计，不收集任何年龄信息或个人数据。
若未成年人在监护人指导下使用，其全部练习与设置数据同样仅保存在该设备本机，
监护人可通过本政策第五节的删除方式或卸载应用清除。（来源：`PRIVACY.md` 第 76–80 行）

## 八、政策更新

本政策可能随应用版本或法规要求修订；修订后将更新政策网址 `{{隐私政策网址}}` 上的文本与生效日期，
并在应用内「设置 → 数据与隐私」提供政策要点说明。重大变更将在商店更新说明中提示。
（来源：`PRIVACY.md` 第 82–85 行；`README.md` 第 88 行）

## 九、联系与投诉

如对本政策或云息的数据处理有任何疑问、意见或投诉，可通过以下方式联系：

- 发行主体 / 运营者：`{{发行主体}}`
- 联系邮箱：`{{联系邮箱}}`（请避免在邮件中提供与本应用无关的个人敏感信息）
- 隐私政策网址：`{{隐私政策网址}}`
- 公开代码仓库与问题反馈：https://github.com/Boulea7/cloudbreath-xr/issues
  （仓库地址来源：`vibelab.yaml` `build.repo_url`；`PRIVACY.md` 第 8 行）
- 若通过 PICO Vibe Lab 商店安装，也可通过 Vibe Lab 应用内的反馈 / 投诉渠道向平台提交。
  （来源：`PRIVACY.md` 第 93–94 行；`vibelab.yaml` 头部说明该清单由官方
  `@picoxr/pico-release-cli-cn` 读取）

我们将在合理期限内回复。你也有权依据《中华人民共和国个人信息保护法》《中华人民共和国数据安全法》
《中华人民共和国网络安全法》等法律法规，向有关主管部门反映或投诉。（来源：`PRIVACY.md` 第 96–97 行）

## 十、政策与实际行为的关系

本政策描述的数据流以应用 `AndroidManifest.xml`、`app/build.gradle.kts` 依赖清单与源码实现为准；
若本政策与应用实际行为不一致，以可审计的代码与清单事实为准，并欢迎通过上述仓库 Issues 反馈。
应用代码以 MIT License 开源，全部代码与素材管线可在公开仓库审计。
（来源：`PRIVACY.md` 第 103–104 行；`README.md` 第 42–46、177 行）

---

# Part Two · English Privacy Policy

## Cloudbreath Privacy Policy

- App name: Cloudbreath (云息)
- Package name: `io.github.boulea7.cloudbreath`
- Version: 0.1.0 (versionCode 1)
- Platform: PICO Space Pro / PICO OS 6; PICO Spatial SDK 6.3.4; minSdk 32, targetSdk 35; arm64-v8a
- Policy effective date: {{effective_date}} (draft fact-check date: 2026-12-04)
- Policy URL: {{隐私政策网址}}
- Publisher / legal entity: {{发行主体}}
- Contact email: {{联系邮箱}}

(App identity and version facts: `vibelab.yaml` `app.name`, `version.name`, and the `build` section;
`app/build.gradle.kts` `defaultConfig`; `README.md` title and lines 3–4 of the source repository
`/Users/ln/Developer/Personal/cloudbreath-xr`, public at https://github.com/Boulea7/cloudbreath-xr .
Inline "Source" paths below are relative to that repository root.)

Cloudbreath is a **fully offline** spatial breathing exercise app for the PICO Space Pro. It offers three
verified breathing rhythms (4-7-8, Box, Resonant), two voice-free exercise sequences, mixable CC0 ambient
soundscapes, automatic check-ins, and a check-in calendar with practice statistics. Our core commitment is:
**by design we do not collect, upload, or share any personal information; the check-in calendar and practice
records are stored only on your headset and never leave the device.** Please read this policy before using the app.
(Source: `README.md` lines 3–4, 31, 156–173; `PRIVACY.md` lines 10–11.)

## 1. Data We Collect and Store

Cloudbreath has no account, sign-up, or login, and never asks for a phone number, email address, or any identity
information. The app writes only the following two categories of data into device-private storage; neither contains
identity information. (Source: `README.md` lines 31, 158–171; `PRIVACY.md` lines 17, 26–39.)

| Data category | Storage location | Contents | Purpose |
| --- | --- | --- | --- |
| App settings | `SharedPreferences("cloudbreath_settings")` | Language (Simplified Chinese / English), three font-size steps, reduced transparency, reduced motion, haptics toggle, cue-sound toggle and volume, and per-channel toggles and volumes for the Rain / Forest Birds / Wind soundscapes | Remember preferences and restore them after restart |
| Check-in and practice records | App-private directory `filesDir/cloudbreath/journal.json`, with a `journal.json.bak` backup | Date and time of each session, breathing pattern (4-7-8 / Box / Resonant) or sequence `programId`, planned and actual active duration, completion type (natural completion / early end), `completed` flag, etc. | Check-in calendar, 7-day trend bars, streak days, cumulative minutes / sessions, monthly check-in count, and recent records |

The streak count, cumulative minutes, session count, monthly check-in days, 7-day trend chart, and five-level
calendar intensity cells shown in the calendar window are all computed on-device from these local records; no
network or server is involved. (Source: `README.md` lines 24–29, 166–168; `PRIVACY.md` lines 38–39;
`vibelab.yaml` `version.notes` on `programId` and schemaVersion 1.)

The journal file is updated by writing `journal.json.tmp`, flushing and fsyncing, then atomically renaming; a
`journal.json.bak` is kept before each commit. If the main file is corrupted it is quarantined as
`journal.corrupt-<timestamp>.json` and recovery from the backup is attempted. This directory is the Android
app-private directory, inaccessible to other apps; the manifest sets `android:allowBackup="false"`, so journal
data is not included in system cloud backups. (Source: `README.md` lines 32–33, 167–168; `PRIVACY.md` lines
33–36; `app/src/main/AndroidManifest.xml`, `<application android:allowBackup="false" ...>`.)

Cloudbreath does not collect device identifiers, precise or approximate location, camera or microphone content,
contacts, photos, SMS, biometrics, or physiological data such as heart rate; it does not read, record, or upload
head-tracking, eye-tracking, or hand-tracking data. (Source: the full `app/src/main/AndroidManifest.xml` declares
no `uses-permission`; the `dependencies` block of `app/build.gradle.kts` contains no analytics, advertising, crash
reporting, or networking library; `README.md` lines 160–163.)

## 2. Permissions and Device Capabilities

1. **No permissions requested.** `app/src/main/AndroidManifest.xml` contains no `<uses-permission>` element, so the
   app has no `android.permission.INTERNET` and, at the Android system level, cannot open network connections. It
   also does not request runtime permissions for camera, microphone, location, contacts, storage, body / hand / eye
   tracking, or `com.picovr.permission.SPATIAL_DATA`. (Source: the full `app/src/main/AndroidManifest.xml`;
   `README.md` lines 160–161; `PRIVACY.md` lines 15–16, 43–44.)
2. **Head-tracking feature is optional.** The manifest declares
   `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false" android:version="1" />`.
   This only indicates the app can run on devices with head tracking; it is not a permission request and involves no
   data collection. (Source: `app/src/main/AndroidManifest.xml` lines 4–7; `PRIVACY.md` lines 48–49.)
3. **Gaze, pinch, and controller input are provided by the system.** Gaze hover, pinch gestures, controller ray and
   trigger, and keyboard keys are dispatched by the PICO OS input chain as standard interaction events. Cloudbreath
   only receives the events (clicks, hover, key presses); it does not call dedicated eye-tracking or hand-tracking
   APIs and does not read tracking data streams. The submission manifest declares only the `controller_support`
   feature tag. (Source: `app/src/main/AndroidManifest.xml` comments at lines 9–10; `vibelab.yaml`
   `build.features` and its comments; `docs/submission/cloudbreath-xr.md` lines 56–61 in the kit repository.)
4. **All audio plays locally.** The soundscapes and cue / completion sounds are audio files packaged inside the APK;
   playback, mixing, and fade in/out happen entirely on-device and produce no network requests. UI system sound
   effects are provided by PICO OS 6. (Source: `README.md` lines 20–21, 169; `ASSET_CREDITS.md` lines 45–49.)

## 3. Network Use, Third-Party Components, and Licenses

Cloudbreath's default and only network state is **offline**: the manifest has no INTERNET permission, the app loads
no remote content, fonts, images, or scripts, and it integrates no analytics, advertising, crash reporting, push, or
third-party analysis SDK. (Source: `README.md` lines 31, 158–163, 169; `PRIVACY.md` lines 18–19, 56;
`app/build.gradle.kts` `dependencies`.)

Third-party components and materials included or depended upon:

| Component / material | Use and distribution | License | Source |
| --- | --- | --- | --- |
| Cloudbreath app code | The app itself; open-source repository | MIT License, Copyright (c) 2026 Boulea7 | Source repo `LICENSE`; `README.md` line 177 |
| 5 audio files (Rain / Forest Birds / Wind looped soundscapes, phase bell, completion jingle; `app/src/main/assets/audio/`) | Packaged in the APK and played locally | CC0-1.0 public domain dedication (no attribution obligation); per-file original sources (OpenGameArt / Freesound pages), credits, and checksums are recorded in `ASSET_CREDITS.md`; no CC-BY / OGA-BY or other attribution-required audio is used | `ASSET_CREDITS.md` lines 1–7, 31–43; `README.md` lines 178–181; license text https://creativecommons.org/publicdomain/zero/1.0/ (HTTP 200 on 2026-12-04) |
| Noto Sans SC font | Used only by the store poster / detail-image rendering pipeline (`tools/make_poster.py`); license text bundled at `tools/fonts/NotoSansSC-OFL.txt` | SIL Open Font License 1.1 | `README.md` lines 42–46, 184–185; `ASSET_CREDITS.md` lines 22–26 |
| AndroidX libraries (`androidx.core:core-ktx` 1.13.0, `androidx.annotation:annotation` 1.7.0, `androidx.appcompat:appcompat` 1.6.1) | Compile-time dependencies used at runtime by the Android app | Apache License 2.0 (text at https://www.apache.org/licenses/LICENSE-2.0 , HTTP 200 on 2026-12-04) | `app/build.gradle.kts` `dependencies`; `gradle/libs.versions.toml` |
| Kotlin standard library and Kotlin 2.1.20 toolchain | App language and runtime | Apache License 2.0 (Kotlin project's public license; the exact bundled license text is subject to the build artifact — to be verified) | `gradle/libs.versions.toml` `kotlin = "2.1.20"` |
| PICO Spatial SDK 6.3.4 (`com.pico.spatial:bom:6.3.4` and core / foundation / ui.platform / ui.foundation / ui.design / ui.sense / ui.tracking artifacts) | PICO platform spatial UI and runtime capabilities provided by the PICO OS 6 system | Platform SDK; license terms are governed by the official PICO SDK license agreement (the license text is not included in this repository — to be verified) | `vibelab.yaml` `spatial.sdk`; `app/build.gradle.kts` `dependencies`; the `pico.spatial.use_experimental_api` meta-data in `AndroidManifest.xml` |
| JUnit 4.13.2, org.json 20240303, Robolectric 4.18.1, Roborazzi 1.49.0, AndroidX Test | Used only for JVM unit tests and store screenshot rendering (`testImplementation`); not packaged into the release APK | Their respective open-source licenses (JUnit EPL; Robolectric / Roborazzi under their project licenses) | `app/build.gradle.kts` `testImplementation` block; `README.md` lines 121–127 |

PICO Spatial SDK and AndroidX are platform / base libraries: Cloudbreath does not send your practice data to their
developers through these libraries; the UI system sound effects are provided by PICO OS and are not audio files
distributed with this app. (Source: `PRIVACY.md` lines 58–59; `ASSET_CREDITS.md` lines 45–49.)

## 4. Third-Party Sharing, Transfer, and Disclosure

We do not share, sell, rent, or transfer your data to any third party, and there are no data processors. The app has
no network endpoints, so there is no data upload and no third-party recipient. If a future version changes this
design, we will update this policy and note the change in the store listing and in the app. (Source: `PRIVACY.md`
lines 53–59; the permission and dependency facts in Sections 1–2 of this policy.)

## 5. Your Rights and Control Over Your Data

Because all data is local and there is no account system, you can fully control your data at any time:

- **View**: Open the in-app Check-in Calendar second window (`cloudbreath_journal`) to see the full monthly calendar,
  7-day trend, streak days, cumulative minutes / sessions, monthly count, and the latest 20 records; the Settings
  subwindow shows all current preferences. (Source: `README.md` lines 24–29, 87–88.)
- **Delete**: In "Settings → Data & Privacy → Clear all check-in data", after confirmation the app deletes
  `journal.json` and its backup / temp / quarantine files. You can also clear app data in Android system settings or
  simply uninstall the app; uninstalling removes all data in the app-private directory and the `SharedPreferences`
  settings. (Source: `README.md` lines 88, 170–171; `PRIVACY.md` lines 67–69.)
- **Correct / restart statistics**: Check-in records are factual session records and are not editable one by one; to
  start statistics anew, use "Clear all check-in data". (Source: `PRIVACY.md` lines 70–71.)
- **Withdraw consent / account deletion**: This app does not process data on the basis of consent; there is no account
  system and therefore no account to delete; uninstalling stops all local storage. (Source: `PRIVACY.md` lines 72–73.)
- **Personalized recommendations and ads**: The app contains no personalized recommendations, advertising, or
  advertising identifiers, so there is nothing to opt out of. (Source: `README.md` lines 162–163; `PRIVACY.md` line 74.)

## 6. Health and Safety Disclaimer (Not Medical Advice)

The breathing guidance, timers, soundscapes, and practice statistics provided by Cloudbreath are **auxiliary tools for
relaxation, mindfulness, and general wellness management only**. They do **not** constitute medical advice, diagnosis,
treatment, or emergency services, and they cannot replace evaluation or guidance by a doctor or qualified healthcare
professional. (This section is newly drafted general text required for store submission; the source repository's
`PRIVACY.md` has no corresponding section and no medical-disclaimer string was found in the app source. It should be
reviewed by the publisher's legal / medical reviewers before publication — to be verified.)

- Breathing exercises include extended breath-holds (for example the 7-second hold in 4-7-8) and may not be suitable
  for everyone. If you have a respiratory or cardiovascular condition, high blood pressure, epilepsy, vertigo, anxiety
  or panic disorder, are pregnant or in post-operative recovery, or have any other health condition or are under
  treatment, consult a doctor or qualified healthcare professional before use.
- If you experience dizziness, headache, shortness of breath, chest tightness, palpitations, nausea, numbness or
  tingling, or any other discomfort during practice, stop the exercise immediately, remove the headset, and seek
  medical help if needed. In an emergency, call your local emergency number.
- The app does not collect physiological measurements and has no health monitoring, anomaly alert, or emergency
  recognition capability.
- To the maximum extent permitted by applicable law, `{{发行主体}}` is not liable for any health-related consequences
  arising from use of, or inability to use, the app.

## 7. Children's Protection

Cloudbreath is a relaxation and breathing tool for the general audience; it is not designed for children and collects no
age information or personal data. If a minor uses it under a guardian's guidance, all practice and settings data remains
stored only on that device locally, and the guardian can erase it using the deletion methods in Section 5 or by
uninstalling the app. (Source: `PRIVACY.md` lines 76–80.)

## 8. Policy Updates

This policy may be revised with app versions or regulatory requirements. After revision, the text and effective date
at the policy URL `{{隐私政策网址}}` will be updated, and the in-app "Settings → Data & Privacy" section provides a
summary of the key points. Material changes will be noted in store release notes. (Source: `PRIVACY.md` lines 82–85;
`README.md` line 88.)

## 9. Contact and Complaints

For questions, comments, or complaints about this policy or Cloudbreath's data handling:

- Publisher / operator: `{{发行主体}}`
- Contact email: `{{联系邮箱}}` (please do not include personal sensitive information unrelated to the app)
- Privacy policy URL: `{{隐私政策网址}}`
- Public source repository and issue feedback: https://github.com/Boulea7/cloudbreath-xr/issues
  (repository URL source: `vibelab.yaml` `build.repo_url`; `PRIVACY.md` line 8)
- If you installed the app through the PICO Vibe Lab store, you may also submit feedback or complaints through the
  in-app Vibe Lab channels. (Source: `PRIVACY.md` lines 93–94; the header of `vibelab.yaml` states the manifest is
  read by the official `@picoxr/pico-release-cli-cn`.)

We will reply within a reasonable period. You also have the right to report or complain to the competent authorities
under applicable laws, including the Personal Information Protection Law, the Data Security Law, and the Cybersecurity
Law of the People's Republic of China. (Source: `PRIVACY.md` lines 96–97.)

## 10. Relationship Between This Policy and the App

The data flows described in this policy are grounded in the app's `AndroidManifest.xml`, the dependency list in
`app/build.gradle.kts`, and the source code. If this policy ever conflicts with actual app behavior, the auditable
manifest and code facts prevail; feedback via the repository Issues is welcome. The app code is released under the MIT
License, and the full code and asset pipeline are publicly auditable. (Source: `PRIVACY.md` lines 103–104;
`README.md` lines 42–46, 177.)

---

# 附录 A · 来源清单与待核事项（工作底稿，不随商店粘贴） / Appendix A · Sources and Open Items (working notes)

## A.1 本机来源文件（均在 `/Users/ln/Developer/Personal/cloudbreath-xr/`）

1. `README.md`（14,506 字节，核对日 2026-12-04）：应用定位、离线零权限口径、存储路径、
   打卡字段与统计、清空数据入口、MIT / CC0 / OFL 许可说明。
2. `app/src/main/AndroidManifest.xml`：全文无 `uses-permission`；`allowBackup="false"`（第 14 行）；
   `vr.headtracking` 特性元素在第 4–7 行、`required="false"`；PICO 实验 API meta-data 在第 24–26 行；
   主窗口容器 `MainPlanarWindow` 的多项 `pico.spatial.windowcontainer.*` meta-data 在第 46–64 行
   （第二窗口 `cloudbreath_journal` 由代码打开，登记于 `vibelab.yaml` `spatial.containers`，不在清单内）；
   第 9–10 行注释说明 SensePack / TrackingPack 权限仅在启用时才需运行时申请。
3. `vibelab.yaml`（11,281 字节）：应用名、版本 0.1.0、`build.repo_url`、`tech_stack`、
   `features: [controller_support]`、`spatial.sdk: com.pico.spatial:bom:6.3.4`、min/compile/target SDK。
4. `PRIVACY.md`（仓库内既有中文隐私政策，104 行）：本草稿中文结构与法律表述的主要依据；
   注意该文件同样未含健康免责章节。
5. `ASSET_CREDITS.md`：5 个 CC0 OGG 的路径、来源平台页面、作者署名（仅在该致谢文件中保留，
   本草稿正文不复制个人署名）、许可与校验信息；系统音效由 PICO OS 提供。
6. `app/build.gradle.kts` 与 `gradle/libs.versions.toml`：依赖清单与版本；
   `testImplementation` 依赖不进入发布 APK；release 构建默认无签名配置。
7. `LICENSE`：MIT License，Copyright (c) 2026 Boulea7。
8. 看板仓内旁证：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/cloudbreath-xr.md`
   （申报稿，含输入路径与权限口径核对）。

## A.2 公开网页核对（2026-12-04 本机 curl 探测）

- https://creativecommons.org/publicdomain/zero/1.0/ → HTTP 200（CC0-1.0 许可文本）。
- https://www.apache.org/licenses/LICENSE-2.0 → HTTP 200（Apache License 2.0 文本）。
- 仓库地址 https://github.com/Boulea7/cloudbreath-xr 来自 `vibelab.yaml` 登记值；
  核对代理于 2026-12-04 再次 curl 探测，仓库页与 https://github.com/Boulea7/cloudbreath-xr/issues
  均返回 HTTP 200（公开可访问）。

## A.3 待核 / 发布前必须填写或确认

1. `{{发行主体}}`：商店上架主体（个人开发者或公司主体全称），以 PICO Vibe Lab / 商店后台
   认证信息为准；本草稿未从任何本机文件推断真实主体。
2. `{{联系邮箱}}`：发布者专用联系邮箱；`vibelab.yaml` 中 `contact_email` 为注释模板
   （该字段在清单中仅为注释掉的示例模板，仓库内未登记真实邮箱），故使用占位符。
3. `{{隐私政策网址}}`：政策托管 URL（如 GitHub Pages / 商店要求的隐私页）；
   源仓库现有 `PRIVACY.md` 仅为仓库内文件，尚无公开政策网址登记。
4. `{{生效日期}}`：实际发布日期。
5. 第六节健康免责声明为本次按任务要求新起草的通用文本，源应用与源 `PRIVACY.md` 均无对应内容；
   建议发行主体法务 / 医疗顾问复核，并决定是否在应用内「设置 → 数据与隐私」或完成面板加入简短提示
   （若改应用文案，属于来源仓库改动，本任务未执行）。
6. PICO Spatial SDK 的许可协议文本未在 cloudbreath-xr 仓库内；第三方许可表中其许可类型
   标注「以 PICO 官方 SDK 许可协议为准（待核）」，上架前应从 PICO 开发者文档 / SDK 包内许可确认。
7. Kotlin 标准库随 APK 分发的具体许可文本（Apache-2.0）建议在应用「关于 / 开源许可」页或
   商店隐私材料中附上完整第三方许可清单（可由 Gradle 依赖许可报告生成）。
8. 若商店表单要求填写「数据收集类型」，按本政策应申报：不收集任何个人数据 / 设备数据；
   本地存储仅为应用功能所需的设置与练习记录（不离开设备）。该申报口径需与发布时的实际版本再次核对。

## A.4 写作约束执行说明

- 中文在前、English 在后；所有关键事实结论均在行内标注来源文件路径或 URL；
  无法从本机文件或已核对网页证实的内容均标「待核」或使用占位符。
- 正文未写入真实姓名（MIT 版权行中的公开 GitHub 标识 `Boulea7` 为来源仓库 `LICENSE` 与
  `vibelab.yaml` 登记的公开技术标识，包名与仓库 URL 中同样包含，属可审计事实）、
  手机号、住址、邮箱、IP、设备序列号、令牌或内部信息；音频素材的个人署名仅保留在来源仓库
  `ASSET_CREDITS.md`，本政策正文以「见 ASSET_CREDITS.md」指引。
- 未使用任何第三方游戏 / 影视 IP 的名称、角色或美术；PICO / PICO Space Pro / PICO OS /
  PICO Spatial SDK 仅作为平台与 SDK 官方名称出现。
- 本次仅创建并写入本输出文件（含新建父目录 `docs/store-kit/privacy/`），未修改两个仓库的其他文件，
  未运行 adb、未推送、未执行删除命令。
