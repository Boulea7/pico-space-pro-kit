# FocusSpace 专注舱 — 隐私政策与数据安全说明（中英双语草稿）

- 文档性质：本文件是 FocusSpace 专注舱面向 PICO Vibe Lab / PICO Space Program 与 PICO 商店提交使用的《隐私政策》与《数据安全说明》中英双语草稿，替换占位符并托管为公开 URL 后方可作为正式政策；本草稿不构成法律意见。
- 事实基线日期：2026-12-04。
- 审计对象（本机只读）：`/Users/ln/Developer/Personal/focusspace-xr`（公开仓库 <https://github.com/Boulea7/focusspace-xr>，审计时 HEAD `270bed7`）。
- 适用产品：FocusSpace 专注舱 / FocusSpace；包名 `io.github.boulea7.focusspace`；versionName `0.1.0`、versionCode 1；仅 `arm64-v8a`；minSdk 32 / compileSdk 35 / targetSdk 35（来源：`/Users/ln/Developer/Personal/focusspace-xr/app/build.gradle.kts` defaultConfig；`/Users/ln/Developer/Personal/focusspace-xr/vibelab.yaml` `version.name`）。
- 取证方式：通读 README.md、AndroidManifest.xml、vibelab.yaml、store/README.md、PRIVACY.md、THIRD_PARTY_NOTICES.md、ASSET_CREDITS.md，并 grep 审计 `app/src/main/kotlin` 下权限声明与文件/音频 API、核验 `app/build/intermediates` 合并清单。关键结论后标注来源；无法从本机文件或公开页面核实的事项标「待核」。
- 占位符（须由发行方填写，本机文件未提供）：
  - `{{发行主体}}`：商店开发者 / 隐私政策运营主体全称，须与 PICO 组织认证主体逐字一致（依据 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md` §2.4「隐私政策主体必须与应用运营主体一致」）。
  - `{{联系邮箱}}`：长期可收信的隐私与数据事务联系邮箱。
  - `{{隐私政策网址}}`：本政策正式托管的公开 URL；PICO 控制台中国大陆渠道填简体中文 URL、非中国大陆渠道填英文 URL（同前 README §2.4）。
- 与源仓库 `PRIVACY.md` 的关系：源仓库已有较短的中英隐私说明（`/Users/ln/Developer/Personal/focusspace-xr/PRIVACY.md`，标注生效日期 2026-12-04）；本稿按商店合规口径扩写为完整政策加数据安全说明，事实与其一致，并补充第三方组件许可清单、用户权利与待核事项。

---

# 第一部分　简体中文隐私政策（CN）

## 1. 引言与适用范围

1.1 本政策说明 FocusSpace 专注舱（以下简称「本应用」）在 PICO Space Pro（PICO OS 6）等设备上处理信息的方式。本应用是空间专注工具，功能包括番茄钟、五轨可混音白噪音、原创电子木鱼、休息呼吸引导与第二窗口专注统计（来源：`/Users/ln/Developer/Personal/focusspace-xr/README.md` 开头与「功能」节）。

1.2 本应用的设计原则是**完全离线、无账号、无数据收集、不申请网络权限**：不设开发者服务器，没有账号注册与登录，没有社交、UGC（用户生成内容）、广告、遥测、崩溃上报或云同步功能（来源：`README.md`「离线、权限与数据」节；`PRIVACY.md` 第 1 节；应用内「设置 → 关于」文案 `FocusStrings.kt` 中文 aboutBody：「离线运行 · 无账号 · 无数据收集 · 不申请网络权限」，见 `/Users/ln/Developer/Personal/focusspace-xr/app/src/main/kotlin/io/github/boulea7/focusspace/i18n/FocusStrings.kt:357`）。

1.3 本政策适用于本应用 v0.1.0 及以后版本的 Android 安装包（含 PICO Vibe Lab 云端打包产物）。PICO 平台自身的系统服务（空间窗口运行时、系统交互、系统音效、PICO 账号与商店）由 PICO 平台的隐私政策管辖，不属于本政策范围；PICO 平台隐私政策的具体 URL 待核（以 PICO 官网当日公布为准）。

## 2. 我们处理的信息

2.1 本应用**不收集、不上传**任何个人信息。本应用不请求也不获取姓名、手机号、电子邮箱、住址、位置、通讯录、相机或麦克风音视频、设备标识符（如 Android ID / OAID）、IP 地址、浏览记录、行为分析数据、崩溃日志或广告标识符。对 `app/src/main/kotlin` 的全量 grep 未发现 `HttpURLConnection`、OkHttp、Retrofit 等网络 API，也未发现 Firebase、Sentry、Bugly、Umeng 等分析/崩溃/广告 SDK 或任何遥测代码（来源：2026-12-04 grep 审计；依赖清单见 `/Users/ln/Developer/Personal/focusspace-xr/app/build.gradle.kts` `dependencies` 与 `/Users/ln/Developer/Personal/focusspace-xr/THIRD_PARTY_NOTICES.md` §2）。

2.2 为实现功能，本应用仅在**设备本地**生成并保存以下使用数据。这些数据是用户的使用记录，全部位于应用私有目录，不离开设备：

| 数据类别 | 具体内容 | 存储位置 | 用途 | 来源 |
| --- | --- | --- | --- | --- |
| 偏好设置 | 界面语言（简中/English）、字号档位、降低透明度、减少动效、触觉开关、阶段提示音开关与音量、木鱼音色与音效开关、木鱼缩放、五轨声景开关与音量、番茄预设与 1–120 分钟自定义时长、短/长休时长与轮次、呼吸模式与默认引导、教练提示已读标记 | `SharedPreferences` 文件 `focusspace_settings`（`MODE_PRIVATE`），写入用 `apply()` 异步落盘 | 恢复用户个性化配置 | `core/FocusSettingsCodec.kt:12`；`data/FocusSettingsStore.kt:26-31,44-110,120-122` |
| 专注记录 | 每个专注块/休息块的日期键、时长、类型与完成状态、番茄数 | `filesDir/focusspace/focus-log.json`（UTF-8 JSON，`schemaVersion=1`） | W2 统计窗口：今日分钟/番茄、连续天数、近 7 日柱状图、月历打卡、最近 20 条记录 | `core/FocusModels.kt` 根文档定义；`state/FocusController.kt:63-64,661`；`core/FocusLogStore.kt:40-46` |
| 木鱼计数 | 当日木鱼敲击数、2 秒连击等，随统计状态写入同一日志 | 同上 `focus-log.json` | 木鱼卡片「今日 N 击 / 连击 xN」与 W2「今日木鱼」 | `core/FishStats.kt`；`README.md`「功能」节 |
| 写入辅助文件 | 原子写临时文件 `focus-log.json.tmp`、上一版备份 `focus-log.json.bak`、损坏隔离文件 `focus-log.corrupt-<epochMs>.json` | 与主日志同一目录 `filesDir/focusspace/` | 原子提交、崩溃恢复与损坏隔离 | `core/FocusLogStore.kt:55-56,133-147,154-202` |

2.3 上述数据不含姓名、账号或设备标识，本身不直接识别自然人；但专注与作息记录反映用户的使用习惯，本应用仍按最小化原则仅将其保存在用户设备上，且应用没有任何网络通道可以传出这些数据。

2.4 本应用不使用任何第三方数据分析、广告归因或崩溃收集服务。APK 运行时依赖仅为 AndroidX（core-ktx、appcompat、annotation）与 PICO Spatial SDK 6.3.4 组件；JUnit、org.json、Roborazzi、Robolectric、androidx.test 等均为 `testImplementation`，只用于开发期单元/截图测试，不进入发布 APK（来源：`app/build.gradle.kts` `dependencies` 块；`store/README.md` 说明 Roborazzi/Robolectric 为 testImplementation）。

## 3. 权限及其用途

3.1 源清单 `/Users/ln/Developer/Personal/focusspace-xr/app/src/main/AndroidManifest.xml` **不声明任何 `<uses-permission>`**（该文件共 67 行，grep `uses-permission` 无命中；仅有一个 `uses-feature`，见 3.4）。

3.2 对构建产物合并清单的核验表明，debug 与 release 合并清单中唯一的 `uses-permission` 是 `io.github.boulea7.focusspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，且合并清单同时声明了同名 `<permission android:protectionLevel="signature" />`（来源：`/Users/ln/Developer/Personal/focusspace-xr/app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml:11-21`；`app/build/intermediates/merged_manifest/debug/processDebugMainManifest/AndroidManifest.xml` 同项）。该权限由 AndroidX Core 在构建时自动生成，是应用自有的签名级内部权限，用于安全的动态广播接收器；系统不向用户弹窗，也不授予网络或任何用户数据访问能力（与 `PRIVACY.md` 第 1 节、`README.md`「离线、权限与数据」节记载一致）。

3.3 本应用**不申请** `android.permission.INTERNET`、`ACCESS_NETWORK_STATE`、`CAMERA`、`RECORD_AUDIO`、`READ/WRITE_EXTERNAL_STORAGE`、`ACCESS_FINE_LOCATION`、`ACCESS_COARSE_LOCATION`、`READ_CONTACTS`、`READ_PHONE_STATE` 等任何权限；Kotlin 源码中不存在运行时权限请求调用（来源：2026-12-04 对 `app/src/main/kotlin` 的 grep 审计，`requestPermissions` 无命中；`platform/FocusApplication.kt:17` 注释亦明确「no permissions are requested」）。由于清单不含网络权限，应用在 Android 系统层面即无法建立网络连接。

3.4 清单仅声明一项硬件特性：`android.hardware.vr.headtracking`，`android:required="false"`、`android:version="1"`（`AndroidManifest.xml:4-7`）。这表示头部追踪为可选能力：设备不支持时，应用仍可通过 PICO 手柄、注视悬停 + 捏合/扳机高层事件与物理键盘完成全部操作（键盘映射见 `README.md`「三通道操作与键盘映射」节）。

3.5 空间交互与追踪数据边界：本应用通过 PICO Spatial SDK 6.3.4 的空间窗口与高层交互 API 实现注视/捏合、手柄触觉与系统音效（SDK 坐标见 `vibelab.yaml:100-108`；依赖见 `gradle/libs.versions.toml`）。当前版本**未声明、未运行时申请** PICO 专属运行时权限 `com.picovr.permission.SPATIAL_DATA`、`com.picovr.permission.HAND_TRACKING`、`com.picovr.permission.EYE_TRACKING`、`com.picovr.permission.ETFR`（`AndroidManifest.xml:9-10` 注释明确：仅当在 Full Space Stage 内启用 SensePack / TrackingPack 时才需在运行时声明并申请）；代码中无这些权限的请求，也不读取手部关节、眼动原始数据或空间网格。注视与捏合由平台在系统层处理后以高层点击/焦点事件交付，应用不持久化任何追踪原始数据。若未来版本启用上述底层能力，将在对应功能首次使用前单独申请授权，并先更新本政策。

3.6 当前版本权限/能力用途对照：

| 权限或能力 | 清单状态 | 实际用途 | 数据后果 |
| --- | --- | --- | --- |
| 网络 `INTERNET` 等 | 未声明 | 无任何网络功能 | 系统层面无法联网，无数据传输 |
| 相机 `CAMERA` | 未声明 | 无相机/彩透/拍照功能 | 不采集图像 |
| 麦克风 `RECORD_AUDIO` | 未声明 | 仅经 `MediaPlayer`/`SoundPool` 播放随包音频与合成音效 | 不录音、不采集声音 |
| 存储权限 | 未声明 | 只读写应用私有目录 `filesDir` 与 `SharedPreferences`，无需存储权限 | 数据不进入公共存储 |
| 位置 / 通讯录 / 电话 | 未声明 | 无相关功能 | 不采集 |
| PICO 眼动 / 手追 / 空间数据 | 未声明（当前版本） | 仅使用平台高层注视、捏合与手柄事件 | 不读取/不保存原始追踪数据 |
| `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | 合并清单自动生成 | AndroidX 动态广播接收器的签名级内部保护 | 不涉及用户数据 |

## 4. 本地存储、数据生命周期与用户控制

4.1 存储位置与隔离：全部应用数据位于 Android 应用私有目录（`/data/data/io.github.boulea7.focusspace/` 下的 `shared_prefs/` 与 `files/focusspace/`），受 Android 应用沙箱保护，其他应用默认无法访问；本应用未使用外部存储、`MediaStore`、SAF 或任何跨应用文件共享（grep `getExternalFilesDir`、`MediaStore`、`ContentResolver` 在主代码中无业务命中）。

4.2 统计日志的写入可靠性：`FocusLogStore` 采用「写 `focus-log.json.tmp`（flush + 尽力 fsync）→ 把旧主文件复制为 `focus-log.json.bak` → 原子 rename 覆盖主文件」的提交流程；加载顺序为主文件 → `.bak` 恢复 → 主文件损坏时隔离为 `focus-log.corrupt-<时间戳>.json` 并以空日志启动；写入由单线程 IO 串行化并带 300 ms 合并，Activity 停止时由 `FocusApplication` 生命周期回调强制刷盘（来源：`core/FocusLogStore.kt:36-50,154-220`；`platform/FocusApplication.kt` 生命周期回调；`state/FocusController.kt:63-64`）。这些机制保证数据不损坏，但不改变「数据仅在本机」的事实。

4.3 备份与卸载：清单设置 `android:allowBackup="false"`（`AndroidManifest.xml:14`；合并清单同样保留），Android 系统云备份与设备间迁移不会包含本应用数据；卸载应用会删除全部应用私有数据（设置与统计）。

4.4 应用内删除途径：设置子窗口「数据」分区提供「清空全部统计」按钮，点击后弹出确认卡，确认文案为「将删除全部专注记录、月历打卡与木鱼计数，且无法恢复；语言与偏好设置保留。」（英文：「All focus records, calendar check-ins and fish counts will be permanently deleted. Language and preferences are kept.」）。确认后 `FocusController.confirmClearStats()` 调用 `repository.clearAllStats()`，由 `FocusLogStore.deleteAll()` 删除主日志、`.tmp`、`.bak` 及全部 `focus-log.corrupt-*.json`，并重置内存统计；语言与偏好设置保留（来源：`i18n/FocusStrings.kt:351-354,517-520`；`ui/SettingsSubwindow.kt:263-265,347-372`；`state/FocusController.kt:502-519`；`core/FocusLogStore.kt:204-220`）。

4.5 版本兼容保护：当本地日志的 `schemaVersion` 高于当前构建可理解版本时，应用进入只读降级状态并在主窗口显示 `store_unknown_version` 提示横幅，不崩溃、不覆盖或删除高版本文件（来源：`core/FocusLogStore.kt:14-18,88-92`；`README.md`「离线、权限与数据」节）。

4.6 用户对本地数据的权利：本应用无账号、无服务端，因此不存在账户注册、登录或服务端账户注销；用户可随时在 W2 统计窗口查看全部本地记录（今日数字、近 7 日图、月历、最近 20 条），可在设置中修改全部偏好，可按 4.4 清空统计或直接卸载以删除全部数据。本应用不申请运行时权限，故无系统级授权需要撤回；若未来版本引入权限，将按功能按需申请并在系统设置中可由用户撤回。

## 5. 音频、素材与本地媒体处理

5.1 本应用的音频全部为**随 APK 打包的本地文件**或由仓库脚本离线合成，播放通过 Android `MediaPlayer`（五轨循环声景，每轨一个实例、800 ms 淡入淡出、音频焦点处理）与 `SoundPool`（木鱼敲击、呼吸提示铃）经 `AssetFileDescriptor` 直接读取 assets；代码中没有 `MediaRecorder`、麦克风采集或任何音频上传（来源：`audio/SoundscapeMixer.kt` 类注释与实现；`audio/WoodfishPlayer.kt:11-37`；`audio/StageCuePlayer.kt:9-50`）。

5.2 随包音频清单与许可（目录 `/Users/ln/Developer/Personal/focusspace-xr/app/src/main/assets/audio/`，共 11 个文件；逐条来源、作者、URL 与 SHA-256 前 16 位前缀（已与包内文件实际哈希前缀逐一比对一致）见 `/Users/ln/Developer/Personal/focusspace-xr/ASSET_CREDITS.md`）：

| 文件 | 用途 | 来源与许可 |
| --- | --- | --- |
| `ambient_rain.ogg` | 雨音景循环 | OpenGameArt「30 CC0 SFX Loops」之 `rain.ogg`，贡献者 rubberduck；CC0-1.0：<https://opengameart.org/content/30-cc0-sfx-loops>（来源：ASSET_CREDITS.md §1） |
| `ambient_birds.ogg` | 林鸟音景循环 | Freesound #427085，作者 Black_River_Phonogram；CC0-1.0：<https://freesound.org/people/Black_River_Phonogram/sounds/427085/> |
| `ambient_wind.ogg` | 风音景循环 | Freesound #638434，作者 The_Isot_is_Back；CC0-1.0：<https://freesound.org/people/The_Isot_is_Back/sounds/638434/> |
| `cue_bell.ogg` | 呼吸相位切换 / 休息结束轻铃 | Freesound #846674，作者 NikoletB（Little bell）；CC0-1.0：<https://freesound.org/people/NikoletB/sounds/846674/> |
| `complete_jingle.ogg` | 专注块自然完成提示音 | Freesound #619840，作者 CogFireStudios；CC0-1.0：<https://freesound.org/people/CogFireStudios/sounds/619840/> |
| `white_noise.wav` / `brown_noise.wav` | 白噪 / 棕噪声景 | 仓库 `tools/gen_audio.py` 固定种子（20261204 / 20261205）离线合成，16-bit 单声道 22050 Hz；FocusSpace 原创，MIT（来源：ASSET_CREDITS.md §2） |
| `woodfish_clear.wav` / `woodfish_deep.wav` / `woodfish_bell.wav` | 三种木鱼音色（清亮 / 低沉 / 引磬） | 仓库 `tools/gen_woodfish.py` 固定种子 7101/7102/7103 程序合成；FocusSpace 原创，MIT；可再生成并与入库字节比对（`AudioGeneratorReproTest`） |
| `spatial_commit_cue.wav` | PICO 空间音频适配脚手架的提交提示音资源（48 kHz 16-bit 单声道 WAV，23,084 字节） | 该文件存在于 assets 并被 `spatial/SpatialAudioCuePlayer.kt:91-92` 以资源名引用，但全仓 grep 显示 `SpatialAudioCuePlayer` 当前无生产调用方；ASSET_CREDITS.md 未登记其来源与许可 → **来源与许可待核**，提审前须补充台账或从包中移除 |

5.3 视觉素材：木鱼造型、声景图标、光环粒子、图表、月历、启动器三层图标与商店图均为项目原创 Compose Canvas / 矢量绘制或仓库 Python 脚本（Pillow）生成；商店海报使用的 Noto Sans SC 可变字体为 SIL OFL 1.1（仅用于本机/CI 生成商店物料，不打包进 APK）；PICO SDK 自带 `PicoIcons` 系统图标随 SDK EULA 提供、不在本仓再分发（来源：`ASSET_CREDITS.md` §3-4；`store/README.md` 字体说明）。本应用不使用任何第三方游戏、影视或现有电子木鱼 App 的名称、角色、美术、录音或品牌素材。

5.4 系统音效：UI 提交反馈可调用 PICO Spatial SDK 的 `SpatialAudioEffectPlayer.playSystem(...)` 系统音效，由 PICO OS 6 提供，不属于本应用分发的音频文件（来源：`ASSET_CREDITS.md` §3）。

## 6. 数据安全说明

6.1 **无传输面**：应用未声明网络权限、代码无网络 API，运行期间不产生任何网络连接，因此不存在数据在传输环节被截获或上传的风险；本政策也不描述任何传输加密（如 TLS）措施，因为本应用不传输用户数据。

6.2 **本地隔离**：所有数据写入应用私有目录与 `MODE_PRIVATE` SharedPreferences，受 Android 沙箱与 Linux 文件权限保护；`android:allowBackup="false"` 阻止系统备份/迁移带走数据；应用不导出任何 ContentProvider、Service 或可被其他应用调用的组件（清单中唯一 Activity `LaunchActivity` 为启动入口，`exported="true"` 仅因 LAUNCHER  intent-filter，不接收数据）（来源：`AndroidManifest.xml:36-65`）。

6.3 **写入完整性**：统计日志采用 tmp → fsync → 备份 `.bak` → 原子 rename 的提交方式，并具备损坏隔离与高版本 schema 只读降级，避免异常断电或写入并发导致记录丢失或被错误覆盖（来源：`core/FocusLogStore.kt`；单元测试覆盖落盘并发/恢复，见 `README.md` 构建与测试节）。

6.4 **如实说明加密边界**：本应用**未对本地 JSON / SharedPreferences 做额外加密**（未引入 AndroidX Security / EncryptedSharedPreferences 等组件）；本地数据的保密性依赖 Android 应用沙箱、设备锁屏与用户对设备的控制。若设备被 root 或被他人解锁，私有数据可能被访问。我们不夸大安全措施；如未来版本处理更敏感数据，将评估加密存储并更新本政策。

6.5 **供应链与依赖最小化**：运行时依赖仅限 AndroidX 与 PICO Spatial SDK；未引入广告、统计、崩溃、推送、热修复或可执行代码加载框架（对 `app/src/main/kotlin` grep `DexClassLoader`/`PathClassLoader`/`System.loadLibrary` 无业务命中；APK 内唯一原生库为 AndroidX 的 `lib/arm64-v8a/libandroidx.graphics.path.so`，10,096 字节，来源：2026-12-04 对 `app/build/outputs/apk/release/app-release-unsigned.apk` 的 `aapt2 dump permissions` 与 `unzip -l` 核验）。Release 包默认不挂签名配置，由 PICO Vibe Lab 云端统一签名（来源：`app/build.gradle.kts` release 块；`vibelab.yaml` build 节）。

6.6 **开发与分发环节**：源码在公开 GitHub 仓库维护；Vibe Lab 提交流程由发行方本人提交仓库地址与 commit SHA，平台云打包并签名；本工作流与文档编写过程未对任何设备运行 adb 写操作、未推送代码（任务约束与 `README.md`「安装到 Space Pro」节一致）。

## 7. 第三方组件与开源许可清单

7.1 本应用 APK 运行时包含或链接的第三方组件如下（版本与许可来源：`/Users/ln/Developer/Personal/focusspace-xr/gradle/libs.versions.toml`、`/Users/ln/Developer/Personal/focusspace-xr/THIRD_PARTY_NOTICES.md` §2；2026-12-04 核验）：

| 组件 | 版本 | 许可证 | 在本应用中的角色 | 数据相关说明 |
| --- | --- | --- | --- | --- |
| PICO Spatial SDK（`com.pico.spatial:bom` 及 `core`/`foundation`/`ui.platform`/`ui.foundation`/`ui.design`/`ui.sense`/`ui.tracking`） | BOM 6.3.4 | PICO 专有 EULA（平台 SDK 协议） | 空间窗口、Spatial Compose UI、注视/捏合高层交互、触觉与空间音频适配 | 平台运行时组件；其数据行为遵循 PICO 平台隐私政策；本应用不通过它收集或外传个人数据 |
| AndroidX `core-ktx` | 1.13.0 | Apache License 2.0 | Kotlin 核心扩展、`CoreComponentFactory`、动态广播权限 | 无数据收集 |
| AndroidX `appcompat` | 1.6.1 | Apache License 2.0 | 兼容主题与 Activity 基础 | 无数据收集 |
| AndroidX `annotation` | 1.7.0 | Apache License 2.0 | 编译期注解 | 不进入运行时行为 |
| Kotlin 标准库 / Compose 编译器插件 | Kotlin 2.1.20 | Apache License 2.0 | 语言与 UI 编译 | 构建/运行时基础 |
| Cloudbreath 呼吸领域核心（快照复制到 `breath/` 包） | 快照 commit `b49d7bd5fbd58a345b79070e411c0611246b2bf3` | MIT License（Copyright (c) 2026 Boulea7） | 呼吸相位时间线纯 Kotlin 核心，无 Gradle 依赖 | 纯计算，无 IO、无数据收集（来源：`THIRD_PARTY_NOTICES.md` §1） |
| CC0 音频 5 条（雨/林鸟/风/提示铃/完成音） | 见 §5.2 来源表 | CC0-1.0（公有领域贡献） | 随包播放素材 | 不含用户数据 |
| 程序合成音频 5 条与全部原创图形/图标/商店图 | 本项目生成 | MIT（FocusSpace 原创） | 音效与视觉 | 离线生成，无采样 |
| Noto Sans SC 可变字体（`tools/fonts/`） | 随工具仓 | SIL Open Font License 1.1 | 仅商店海报/详情图生成脚本使用，**不打包进 APK** | 与应用运行时无关 |

7.2 仅用于开发与测试、**不进入发布 APK** 的组件：JUnit 4.13.2（Eclipse Public License 1.0）、`org.json:json:20240303`（JSON License，含「Software shall be used for Good, not Evil」条款；仅测试用真实 org.json）、Roborazzi 1.49.0 与 roborazzi-compose 1.49.0、Robolectric 4.18.1、`androidx.test:core` 1.6.1（来源：`gradle/libs.versions.toml`；`app/build.gradle.kts` `testImplementation`）。

7.3 本项目**未引入** Media3、Room、DataStore、Coil、Glide、OkHttp、Retrofit、Firebase、任何崩溃/分析/广告/推送 SDK，也未引入 GPL/LGPL/AGPL 依赖（来源：`THIRD_PARTY_NOTICES.md` §2 末段）。

7.4 许可履行：FocusSpace 产品代码与原创素材以 MIT License 发布，全文见源仓库 `/Users/ln/Developer/Personal/focusspace-xr/LICENSE`；第三方台账见 `THIRD_PARTY_NOTICES.md` 与 `ASSET_CREDITS.md`（含 CC0 素材逐条 URL、作者与 SHA-256 前 16 位前缀）。**待办（待核）**：当前应用内「设置 → 关于」仅以一行文案提示「MIT code; CC0 or script-synthesised audio; see ASSET_CREDITS.md」（`FocusStrings.kt:357,523`），尚无应用内开源许可全文页；提审前建议在应用内或隐私政策托管页附第三方许可清单与 MIT/CC0/OFL 文本，以满足署名与许可告知要求。

## 8. 平台运行时、构建依赖与分发链路

8.1 运行时平台：本应用构建于 PICO Spatial SDK 6.3.4 之上，空间窗口容器（W1 `MainPlanarWindow` 默认 1120×720 dp、W2 `focus_stats` 720×820 dp）、注视/捏合交互、短触觉与系统音效由 PICO OS 6 平台提供（来源：`AndroidManifest.xml:23-65`；`vibelab.yaml:100-108`；`store/README.md` 窗口尺寸节）。这些平台组件可能按 PICO 自身政策处理设备与交互数据；本应用不向其提供任何用户数据，也不通过它们发起网络请求。

8.2 构建期依赖仓库：Gradle 配置使用公开仓库 `google()`、`mavenCentral()`、`gradlePluginPortal()` 与火山引擎公开仓 `https://artifact.bytedance.com/repository/Volcengine` 拉取 PICO Spatial SDK AAR（来源：`README.md`「环境前置」；`THIRD_PARTY_NOTICES.md` §2）。这些是**构建时**下载，不构成应用运行时的网络连接；本仓不提交、不再分发 SDK 二进制（2026-12-04 核验 `git ls-files '*.aar'` 无跟踪文件；`.gitignore` 实际排除 `build/`、`.gradle/`、`local.properties` 等条目，并无 `*.aar` 规则）。

8.3 分发链路：首版计划经 PICO Vibe Lab（仅中国大陆创作者通道）提交公开 GitHub 仓库地址与完整 commit SHA，由平台云端构建并统一签名；亦可经 PICO 商店正式渠道分发。分发平台对开发者账号、提交内容与下载用户的处理适用 PICO 平台协议与隐私政策；本应用本身没有服务端，不接收、不存储任何商店用户数据。

## 9. 未成年人与敏感信息

9.1 本应用是通用效率工具（番茄钟 / 白噪音 / 木鱼 / 呼吸引导），不面向儿童定向设计，不包含账号、社交、陌生人互动或 UGC 功能，不收集姓名、手机号、邮箱、位置、设备标识符或任何敏感个人信息，也不包含广告与个性化推荐。

9.2 中国大陆商店的应用年龄分级由 PICO 平台评定（依据 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md` §2.6，2026-12-04 核查）；本应用商店元数据不使用「适合幼儿 / 儿童」等暗示性表述（`vibelab.yaml` 描述与 `store/README.md` 物料均为效率工具定位）。若发行方后续面向未成年人推广或增加社交/UGC 功能，须先更新本政策并落实监护人同意、内容检测与未成年人保护要求。

## 10. 用户权利、投诉与联系方式

10.1 由于本应用不收集、不上传个人信息且无服务端，用户对本地数据享有完全控制：

- **查看**：W2「专注统计」窗口展示今日分钟/番茄/连续天数/木鱼数、近 7 日柱状图、月历打卡与最近 20 条记录；
- **更正 / 调整**：所有偏好可在设置子窗口修改并即时持久化；统计记录为只读历史，用户可通过清空功能整体删除；
- **删除**：应用内「设置 → 数据 → 清空全部统计」删除全部统计文件（见 §4.4），或卸载应用删除全部私有数据；
- **撤回同意**：本应用不申请运行时权限、无账号授权，无需撤回；如未来版本引入权限或联网功能，将在使用前单独征得同意并提供撤回路径；
- **投诉与举报**：可通过下列渠道联系发行方；也可通过 PICO 头显「设置 → 通用 → 问题反馈 → 投诉举报」或 PICO 官方客服渠道反映平台相关问题（PICO 公开渠道：`service@picoxr.com`、客服电话 400-1006-822（09:00–21:00），来源：`docs/compliance/README.md` §2.7）。

10.2 发行方联系方式（提审前必须替换占位符并保持长期有效）：

- 发行 / 运营主体：`{{发行主体}}`（须与 PICO 开发者组织认证主体、商店隐私政策主体逐字一致）；
- 隐私与数据事务联系邮箱：`{{联系邮箱}}`；
- 本政策正式托管网址：`{{隐私政策网址}}`（建议中英双语同页或分别托管中文 URL 与英文 URL；中国大陆渠道表单填中文 URL，非中国大陆渠道填英文 URL）；
- 公开代码仓库与 Issue 反馈（源仓库 `PRIVACY.md` 第 6 节指定的反馈渠道）：<https://github.com/Boulea7/focusspace-xr/issues>。提交 Issue 时请勿粘贴密码、令牌、Cookie 或其他敏感信息。

10.3 本应用不设服务端，因此不存在需要在服务端执行的账户查询、更正或删除流程；用户删除本机数据的方式即 §4.4 与 §10.1 所述。

## 11. 政策更新与生效

11.1 本草稿事实基线为 2026-12-04，对应源码 HEAD `270bed7`、versionName 0.1.0。正式政策的生效日期以 `{{隐私政策网址}}` 托管页面标注为准；占位符替换、托管 URL 确定并完成最终 release 包复核后，方可填入 PICO 商店表单。

11.2 本政策更新时，将在同一托管 URL 更新内容与生效日期，并随应用版本说明或应用内「设置 → 关于」提示；涉及新增权限、新增数据收集或第三方共享的重大变更，将在功能启用前以显著方式告知并依法取得必要同意。

11.3 提交前必须完成的核对（待办 / 待核）：① 替换三个占位符；② 用最终提审 release APK 重新运行 `aapt2 dump permissions` 与合并清单核对，确认与本政策 §3 一致；③ 核实 `spatial_commit_cue.wav` 的来源许可或移除该未使用资源（§5.2）；④ 补充应用内或托管页的第三方许可全文（§7.4）；⑤ 实测托管 URL 在大陆网络与海外网络均可访问、内容完整；⑥ PICO Space Pro 真机验收与控制台隐私 URL 字段以提审当日平台要求为准（参见 `docs/compliance/README.md` §2.9 未决项清单）。

---

# Part 2　English Privacy Policy and Data Security Statement

> Draft bilingual privacy policy and data-security statement for store submission (PICO Vibe Lab / PICO Space Program / PICO Store). Fact baseline: 2026-12-04, audited read-only from `/Users/ln/Developer/Personal/focusspace-xr` (public repository <https://github.com/Boulea7/focusspace-xr>, HEAD `270bed7`). Package `io.github.boulea7.focusspace`, versionName `0.1.0` (versionCode 1), `arm64-v8a` only, minSdk 32 / compileSdk 35 / targetSdk 35 (source: `app/build.gradle.kts`, `vibelab.yaml`). Tokens `{{发行主体}}`, `{{联系邮箱}}` and `{{隐私政策网址}}` are placeholders to be replaced by the publisher before submission. This draft is not legal advice.

## 1. Introduction and scope

1.1 This policy describes how FocusSpace (the "App"), a spatial focus companion for PICO Space Pro (PICO OS 6), handles information. The App provides a Pomodoro timer, a five-track mixable soundscape, an original electronic wooden-fish toy, a break breathing guide and a second-window statistics panel (source: `README.md`, feature section).

1.2 The App is designed to be **fully offline, account-free, and data-collection-free, and it does not request the network permission**. It has no developer server and no sign-up, login, social, UGC, advertising, telemetry, crash-reporting or cloud-sync features (source: `README.md` "Offline, permissions and data"; `PRIVACY.md` section 1; in-app About text in `i18n/FocusStrings.kt:523`: "Offline · No account · No data collection · No network permission").

1.3 This policy applies to App version 0.1.0 and later Android packages, including PICO Vibe Lab cloud builds. PICO platform services (the spatial window runtime, system interaction, system sound effects, the PICO account and the store) are governed by PICO's own privacy policy; the exact PICO privacy-policy URL is to be verified on PICO's website on the submission date (marked 待核 / to verify).

## 2. Information we process

2.1 The App **does not collect or upload any personal information**. It does not request or obtain names, phone numbers, email addresses, postal addresses, location, contacts, camera or microphone audio/video, device identifiers (such as Android ID / OAID), IP addresses, browsing history, behavioral analytics, crash logs or advertising identifiers. A full grep of `app/src/main/kotlin` found no `HttpURLConnection`/OkHttp/Retrofit network APIs and no Firebase, Sentry, Bugly, Umeng or other analytics/crash/advertising SDK or telemetry code (2026-12-04 audit; dependency list in `app/build.gradle.kts` and `THIRD_PARTY_NOTICES.md` section 2).

2.2 To provide its features, the App generates and stores the following usage data **on the device only**. All of it lives in the App's private directory and never leaves the device:

| Data category | Contents | Location | Purpose | Source |
| --- | --- | --- | --- | --- |
| Preferences | UI language (Simplified Chinese / English), font scale, reduce-transparency, reduce-motion, haptics toggle, cue-sound toggle and volume, woodfish timbre and sound toggle, fish scale, five sound-channel toggles and volumes, Pomodoro presets and 1–120 min custom durations, break lengths and rounds, breathing mode and default guide, coach hint dismissed flag | `SharedPreferences` file `focusspace_settings` (`MODE_PRIVATE`), written with `apply()` | Restore personal settings | `core/FocusSettingsCodec.kt:12`; `data/FocusSettingsStore.kt:26-31,44-110,120-122` |
| Focus records | Date keys, durations, types and completion status of focus/break blocks | `filesDir/focusspace/focus-log.json` (UTF-8 JSON, `schemaVersion=1`) | Stats window: today's minutes/tomatoes, streak days, 7-day bar chart, month calendar, latest 20 records | `core/FocusModels.kt`; `state/FocusController.kt:63-64,661`; `core/FocusLogStore.kt:40-46` |
| Woodfish counts | Today's taps and 2-second combos, persisted with the stats log | Same `focus-log.json` | "N taps today / Combo xN" on the fish card and the Stats tile | `core/FishStats.kt`; `README.md` features |
| Write helper files | Atomic temp `focus-log.json.tmp`, previous-copy `focus-log.json.bak`, quarantine `focus-log.corrupt-<epochMs>.json` | Same directory `filesDir/focusspace/` | Atomic commit, recovery and corruption isolation | `core/FocusLogStore.kt:55-56,133-147,154-202` |

2.3 This data contains no name, account or device identifier and does not directly identify a natural person; however, focus and routine records reflect usage habits, so the App applies data minimization and keeps them solely on the user's device. The App has no network channel through which the data could be transmitted.

2.4 The App uses no third-party analytics, advertising-attribution or crash-collection service. Runtime dependencies are limited to AndroidX and PICO Spatial SDK 6.3.4 components; JUnit, org.json, Roborazzi, Robolectric and androidx.test are `testImplementation` only and never enter the release APK (source: `app/build.gradle.kts`; `store/README.md`).

## 3. Permissions and their purposes

3.1 The source manifest `/Users/ln/Developer/Personal/focusspace-xr/app/src/main/AndroidManifest.xml` (67 lines) declares **no `<uses-permission>`** (grep for `uses-permission` has no match; it contains one `uses-feature`, see 3.4).

3.2 Verification of the merged manifests shows that the only `uses-permission` in both debug and release merged manifests is `io.github.boulea7.focusspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`, accompanied by a same-named `<permission android:protectionLevel="signature" />` (source: `app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml:11-21`; the debug merged manifest has the same entry). The same fact was re-verified on 2026-12-04 with `aapt2 dump permissions` against `app/build/outputs/apk/release/app-release-unsigned.apk`, which lists only that permission. It is auto-generated at build time by AndroidX Core: an App-owned, signature-level internal permission protecting a safe dynamic broadcast receiver. It shows no runtime prompt and grants no network or user-data access (consistent with `PRIVACY.md` section 1 and `README.md`).

3.3 The App does **not** request `INTERNET`, `ACCESS_NETWORK_STATE`, `CAMERA`, `RECORD_AUDIO`, `READ/WRITE_EXTERNAL_STORAGE`, location, contacts or phone-state permissions; no runtime permission request exists in the Kotlin sources (2026-12-04 grep for `requestPermissions` no match; `platform/FocusApplication.kt:17` states "no permissions are requested"). Without a network permission, the App cannot establish network connections at the Android system level.

3.4 The manifest declares one hardware feature: `android.hardware.vr.headtracking` with `android:required="false"` and `android:version="1"` (`AndroidManifest.xml:4-7`). Head tracking is optional; without it the App remains fully operable with the PICO controller, gaze-plus-pinch/trigger high-level events and a physical keyboard (key map in `README.md`).

3.5 Spatial interaction and tracking-data boundary: the App uses PICO Spatial SDK 6.3.4 spatial windows and high-level interaction APIs for gaze hover, pinch/trigger, controller haptics and system sound effects (`vibelab.yaml:100-108`; `gradle/libs.versions.toml`). The current version does **not** declare or request the PICO runtime permissions `com.picovr.permission.SPATIAL_DATA`, `com.picovr.permission.HAND_TRACKING`, `com.picovr.permission.EYE_TRACKING` or `com.picovr.permission.ETFR`; the manifest comment at `AndroidManifest.xml:9-10` states these are only needed at runtime if SensePack / TrackingPack is enabled inside a Full Space Stage. The code requests none of them and does not read hand joints, eye-tracking raw data or spatial meshes. Gaze and pinch are handled by the platform and delivered as high-level focus/click events; the App does not persist raw tracking data. If a future version enables such capabilities, it will request the relevant permission at the point of use and update this policy first.

3.6 Permission/capability matrix for the current version:

| Permission / capability | Manifest status | Actual use | Data consequence |
| --- | --- | --- | --- |
| Network (`INTERNET`, etc.) | Not declared | No network features | No network connection possible at system level; no data transmission |
| Camera (`CAMERA`) | Not declared | No camera / passthrough / photo feature | No image capture |
| Microphone (`RECORD_AUDIO`) | Not declared | Only plays bundled audio and synthesized cues via `MediaPlayer`/`SoundPool` | No recording; no sound capture |
| Storage permissions | Not declared | Reads/writes only App-private `filesDir` and `SharedPreferences` | Data never enters shared storage |
| Location / contacts / phone | Not declared | No related features | Not collected |
| PICO eye / hand / spatial-data runtime permissions | Not declared (current version) | Only high-level gaze, pinch and controller events | No raw tracking data read or stored |
| `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | Auto-added by merged manifest | Signature-level internal protection for AndroidX dynamic receivers | No user-data access |

## 4. Local storage, data lifecycle and user control

4.1 Storage location and isolation: all App data resides in the Android App-private directory (`shared_prefs/` and `files/focusspace/` under `/data/data/io.github.boulea7.focusspace/`), protected by the Android application sandbox and inaccessible to other apps by default. The App does not use external storage, `MediaStore`, SAF or any cross-app file sharing (grep for `getExternalFilesDir`, `MediaStore` and business `ContentResolver` usage in main code has no hits).

4.2 Write reliability of the stats log: `FocusLogStore` commits via "write `focus-log.json.tmp` (flush + best-effort fsync) → copy the previous main file to `focus-log.json.bak` → atomic rename over the main file". Loading follows main file → `.bak` recovery → quarantine of an unreadable main file as `focus-log.corrupt-<epochMs>.json` and an empty start. Writes are serialized on a single IO thread with 300 ms coalescing, and Activity stop forces a flush through `FocusApplication` lifecycle callbacks (source: `core/FocusLogStore.kt:36-50,154-220`; `platform/FocusApplication.kt`; `state/FocusController.kt:63-64`). These mechanisms protect integrity; they do not change the fact that data stays on the device.

4.3 Backup and uninstall: the manifest sets `android:allowBackup="false"` (`AndroidManifest.xml:14`; retained in the merged manifest), so Android cloud backup and device-to-device migration do not include App data. Uninstalling the App deletes all private data (settings and statistics).

4.4 In-app deletion: the Settings subwindow "Data" section provides "Clear all statistics" with a confirmation dialog whose body states (English): "All focus records, calendar check-ins and fish counts will be permanently deleted. Language and preferences are kept." On confirm, `FocusController.confirmClearStats()` calls `repository.clearAllStats()`; `FocusLogStore.deleteAll()` removes the main log, `.tmp`, `.bak` and every `focus-log.corrupt-*.json`, and resets in-memory stats. Language and preferences are kept (source: `i18n/FocusStrings.kt:351-354,517-520`; `ui/SettingsSubwindow.kt:263-265,347-372`; `state/FocusController.kt:502-519`; `core/FocusLogStore.kt:204-220`).

4.5 Version-compatibility protection: when the local log declares a `schemaVersion` newer than this build understands, the App enters a read-only degraded state and shows the `store_unknown_version` banner; it does not crash and does not overwrite or delete the newer file (source: `core/FocusLogStore.kt:14-18,88-92`; `README.md`).

4.6 User rights over local data: with no account and no server, there is no account registration or server-side account deletion. Users can inspect all local records in the Stats window (KPIs, 7-day chart, calendar, latest 20 records), change every preference in Settings, delete statistics via 4.4, or uninstall to erase everything. The App requests no runtime permissions, so there is no system grant to withdraw; if a future version introduces permissions or networking, consent will be requested at feature use with a withdrawal path.

## 5. Audio, assets and local media handling

5.1 All audio is either a **local file bundled in the APK** or synthesized offline by repository scripts. Playback uses Android `MediaPlayer` (five looping soundscape channels, one player each, 800 ms fade in/out and audio-focus handling) and `SoundPool` (woodfish taps and breathing cues) reading assets through `AssetFileDescriptor`. There is no `MediaRecorder`, no microphone capture and no audio upload (source: `audio/SoundscapeMixer.kt`; `audio/WoodfishPlayer.kt:11-37`; `audio/StageCuePlayer.kt:9-50`).

5.2 Bundled audio inventory and licenses (directory `/Users/ln/Developer/Personal/focusspace-xr/app/src/main/assets/audio/`, 11 files; per-file source URLs, authors and SHA-256 prefixes (first 16 hex chars, each matching the bundled file) in `/Users/ln/Developer/Personal/focusspace-xr/ASSET_CREDITS.md`):

| File | Use | Source and license |
| --- | --- | --- |
| `ambient_rain.ogg` | Rain soundscape loop | `rain.ogg` from OpenGameArt pack "30 CC0 SFX Loops", contributor rubberduck; CC0-1.0: <https://opengameart.org/content/30-cc0-sfx-loops> (ASSET_CREDITS.md §1) |
| `ambient_birds.ogg` | Forest-birds loop | Freesound #427085 by Black_River_Phonogram; CC0-1.0: <https://freesound.org/people/Black_River_Phonogram/sounds/427085/> |
| `ambient_wind.ogg` | Wind loop | Freesound #638434 by The_Isot_is_Back; CC0-1.0: <https://freesound.org/people/The_Isot_is_Back/sounds/638434/> |
| `cue_bell.ogg` | Breathing phase-switch / break-end bell | Freesound #846674 "Little bell" by NikoletB; CC0-1.0: <https://freesound.org/people/NikoletB/sounds/846674/> |
| `complete_jingle.ogg` | Focus-block completion jingle | Freesound #619840 by CogFireStudios; CC0-1.0: <https://freesound.org/people/CogFireStudios/sounds/619840/> |
| `white_noise.wav` / `brown_noise.wav` | White / brown noise channels | Offline synthesis by `tools/gen_audio.py` with fixed seeds 20261204 / 20261205; 16-bit mono 22050 Hz; original FocusSpace work, MIT (ASSET_CREDITS.md §2) |
| `woodfish_clear.wav` / `woodfish_deep.wav` / `woodfish_bell.wav` | Three woodfish timbres (clear / deep / bell) | `tools/gen_woodfish.py` fixed seeds 7101/7102/7103; original synthesized audio, MIT; reproducible byte-for-byte via `AudioGeneratorReproTest` |
| `spatial_commit_cue.wav` | Commit cue resource for the PICO spatial-audio adapter scaffold (48 kHz 16-bit mono WAV, 23,084 bytes) | Referenced by resource name in `spatial/SpatialAudioCuePlayer.kt:91-92`, but a repository-wide grep shows `SpatialAudioCuePlayer` has no production call site; its provenance and license are not recorded in ASSET_CREDITS.md → **source/license to be verified (待核)**; add a ledger entry or remove the asset before submission |

5.3 Visual assets: the woodfish artwork, sound-channel icons, halo/particles, charts, calendar, launcher three-layer icons and store images are original Compose Canvas/vector drawings or generated by repository Python (Pillow) scripts. The Noto Sans SC variable font used by the store-poster scripts is SIL OFL 1.1 and is used only for offline store-material generation, not packaged into the APK. PICO SDK built-in `PicoIcons` are provided under the SDK EULA and are not redistributed by this repository (source: `ASSET_CREDITS.md` §3-4; `store/README.md`). The App uses no names, characters, artwork, recordings or brand material from any third-party game, film/TV IP or existing electronic-woodfish app.

5.4 System sound effects: UI feedback may use the PICO Spatial SDK `SpatialAudioEffectPlayer.playSystem(...)` system sounds provided by PICO OS 6; these are not audio files distributed with the App (source: `ASSET_CREDITS.md` §3).

## 6. Data security statement

6.1 **No transmission surface**: the App declares no network permission and contains no network API code, so it makes no network connections at runtime; there is no transmission step in which data could be intercepted or uploaded. This policy therefore does not describe transport encryption (e.g. TLS), because the App does not transmit user data.

6.2 **Local isolation**: all data is written to the App-private directory and `MODE_PRIVATE` SharedPreferences, protected by the Android sandbox and Unix file permissions. `android:allowBackup="false"` prevents system backup/migration from carrying the data. The App exports no ContentProvider, Service or cross-app-callable component; the only Activity, `LaunchActivity`, is the launcher entry with `exported="true"` solely for its LAUNCHER intent-filter and receives no data (source: `AndroidManifest.xml:36-65`).

6.3 **Write integrity**: the stats log uses tmp → fsync → `.bak` → atomic rename, plus corruption quarantine and read-only downgrade for newer schemas, reducing the risk of loss or overwrite from power loss or write concurrency (source: `core/FocusLogStore.kt`; concurrency/recovery unit tests listed in `README.md`).

6.4 **Encryption boundary stated honestly**: the App does **not** additionally encrypt its local JSON or SharedPreferences (no AndroidX Security / EncryptedSharedPreferences dependency). Confidentiality of local data relies on the Android sandbox, the device lock screen and the user's control of the device; a rooted device or an unlocked device held by another person could access private data. We do not overstate safeguards; if a future version handles more sensitive data, encrypted storage will be evaluated and this policy updated.

6.5 **Supply chain and minimal dependencies**: runtime dependencies are limited to AndroidX and the PICO Spatial SDK; there is no advertising, analytics, crash, push, hot-fix or executable-code-loading framework (grep for `DexClassLoader`/`PathClassLoader`/`System.loadLibrary` in main code has no business hits; the only native library in the APK is AndroidX `lib/arm64-v8a/libandroidx.graphics.path.so`, 10,096 bytes, verified 2026-12-04 via `aapt2 dump permissions` and `unzip -l` on `app/build/outputs/apk/release/app-release-unsigned.apk`). The release build attaches no signing config by default; PICO Vibe Lab signs cloud builds with the platform key (source: `app/build.gradle.kts` release block; `vibelab.yaml` build section).

6.6 **Development and distribution process**: source is maintained in a public GitHub repository. The Vibe Lab submission is completed by the maintainer from the public repository address and commit SHA; the platform builds and signs in the cloud. This documentation workflow performed no adb write operations on any device and pushed no code (consistent with the task constraints and `README.md` "Install to Space Pro").

## 7. Third-party components and open-source licenses

7.1 Third-party components linked into the runtime APK (versions and licenses from `/Users/ln/Developer/Personal/focusspace-xr/gradle/libs.versions.toml` and `THIRD_PARTY_NOTICES.md` §2, verified 2026-12-04):

| Component | Version | License | Role | Data note |
| --- | --- | --- | --- | --- |
| PICO Spatial SDK (`com.pico.spatial:bom` and `core`/`foundation`/`ui.platform`/`ui.foundation`/`ui.design`/`ui.sense`/`ui.tracking`) | BOM 6.3.4 | PICO proprietary EULA | Spatial windows, Spatial Compose UI, gaze/pinch high-level interaction, haptics and spatial-audio adapters | Platform runtime; its data practices follow PICO's privacy policy; the App does not collect or transmit personal data through it |
| AndroidX `core-ktx` | 1.13.0 | Apache License 2.0 | Kotlin core extensions, `CoreComponentFactory`, dynamic-receiver permission | No data collection |
| AndroidX `appcompat` | 1.6.1 | Apache License 2.0 | Compatibility themes and Activity base | No data collection |
| AndroidX `annotation` | 1.7.0 | Apache License 2.0 | Compile-time annotations | No runtime data behavior |
| Kotlin standard library / Compose compiler plugin | Kotlin 2.1.20 | Apache License 2.0 | Language and UI compilation | Build/runtime foundation |
| Cloudbreath breathing domain core (vendored snapshot in `breath/`) | Snapshot commit `b49d7bd5fbd58a345b79070e411c0611246b2bf3` | MIT License (Copyright (c) 2026 Boulea7) | Pure-Kotlin breathing phase timeline; no Gradle dependency | Pure computation, no IO or data collection (`THIRD_PARTY_NOTICES.md` §1) |
| Five CC0 audio files (rain/birds/wind/bell/jingle) | See §5.2 | CC0-1.0 (public-domain dedication) | Bundled playback assets | No user data |
| Five synthesized audio files and all original graphics/icons/store art | Generated by this project | MIT (original FocusSpace work) | Sound effects and visuals | Offline synthesis, no samples |
| Noto Sans SC variable font (`tools/fonts/`) | Bundled with tooling | SIL Open Font License 1.1 | Store poster/detail-image scripts only; **not packaged in the APK** | Unrelated to runtime |

7.2 Development/test-only components that **do not ship in the release APK**: JUnit 4.13.2 (Eclipse Public License 1.0), `org.json:json:20240303` (JSON License, including the "Software shall be used for Good, not Evil" clause; real org.json for JVM tests only), Roborazzi 1.49.0 and roborazzi-compose 1.49.0, Robolectric 4.18.1, `androidx.test:core` 1.6.1 (source: `gradle/libs.versions.toml`; `app/build.gradle.kts` `testImplementation`).

7.3 The project does **not** use Media3, Room, DataStore, Coil, Glide, OkHttp, Retrofit, Firebase, any crash/analytics/advertising/push SDK, or any GPL/LGPL/AGPL dependency (source: `THIRD_PARTY_NOTICES.md` §2).

7.4 License fulfillment: FocusSpace product code and original assets are released under the MIT License, full text in `/Users/ln/Developer/Personal/focusspace-xr/LICENSE`; the third-party ledger is in `THIRD_PARTY_NOTICES.md` and `ASSET_CREDITS.md` (per-file CC0 URLs, authors and SHA-256 16-char prefixes). **To-do / to verify**: the in-app Settings → About row currently only states "MIT code; CC0 or script-synthesised audio; see ASSET_CREDITS.md" (`FocusStrings.kt:357,523`) and there is no in-app open-source license full-text page; before submission we recommend adding a third-party license list with the MIT/CC0/OFL texts in the app or on the hosted policy page to satisfy attribution and license-notice requirements.

## 8. Platform runtime, build dependencies and distribution

8.1 Runtime platform: the App is built on PICO Spatial SDK 6.3.4. Spatial window containers (W1 `MainPlanarWindow` default 1120×720 dp; W2 `focus_stats` 720×820 dp), gaze/pinch interaction, short haptics and system sound effects are provided by PICO OS 6 (source: `AndroidManifest.xml:23-65`; `vibelab.yaml:100-108`; `store/README.md` window-size notes). These platform components may process device and interaction data under PICO's own policies; the App provides no user data to them and makes no network requests through them.

8.2 Build-time repositories: Gradle uses the public repositories `google()`, `mavenCentral()`, `gradlePluginPortal()` and the Volcengine public repository `https://artifact.bytedance.com/repository/Volcengine` to fetch the PICO Spatial SDK AARs (source: `README.md` environment section; `THIRD_PARTY_NOTICES.md` §2). These are build-time downloads, not runtime network connections of the App; the repository does not commit or redistribute the SDK binaries (verified 2026-12-04: `git ls-files '*.aar'` returns no tracked files; `.gitignore` excludes `build/`, `.gradle/`, `local.properties` and similar entries but has no `*.aar` rule).

8.3 Distribution chain: the first release is planned via PICO Vibe Lab (mainland-China creator channel), where the maintainer submits the public GitHub repository address and a full commit SHA and the platform builds and signs the APK in the cloud; distribution via the formal PICO Store is also possible. The distribution platform's handling of developer accounts, submissions and downloading users is governed by PICO platform agreements and privacy policy. The App itself has no server and receives or stores no store-user data.

## 9. Minors and sensitive information

9.1 The App is a general-purpose productivity tool (Pomodoro, white noise, wooden fish, breathing guide), not directed at children. It has no account, social, stranger-interaction or UGC features and does not collect names, phone numbers, email addresses, location, device identifiers or any sensitive personal information; it contains no advertising and no personalized recommendations.

9.2 The mainland-China store age rating is assigned by PICO (per `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md` §2.6, checked 2026-12-04); store metadata (`vibelab.yaml`, `store/README.md`) keeps a productivity-tool positioning and uses no "suitable for young children" wording. If the publisher later promotes to minors or adds social/UGC features, this policy must be updated first with guardian consent, content moderation and child-protection measures.

## 10. User rights, complaints and contact

10.1 Because the App collects and uploads no personal information and has no server, users have full control over local data:

- **Access**: the Stats window shows today's minutes/tomatoes/streak/fish taps, the 7-day bar chart, the month calendar and the latest 20 records;
- **Correct / adjust**: every preference is editable in Settings and persisted immediately; history records are read-only and can be removed wholesale via clear-all;
- **Delete**: "Settings → Data → Clear all statistics" deletes all statistics files (§4.4), or uninstalling the App erases all private data;
- **Withdraw consent**: the App requests no runtime permissions and has no account authorization to withdraw; any future permission or networking will require separate consent at feature use with a withdrawal path;
- **Complaints**: contact the publisher via the channels below; PICO platform issues can also be reported through the headset "Settings → General → Feedback → Report" or PICO official support (public PICO channels recorded in `docs/compliance/README.md` §2.7: `service@picoxr.com`, phone 400-1006-822, 09:00–21:00 UTC+8).

10.2 Publisher contact details (replace placeholders before submission and keep them valid long-term):

- Issuing / operating entity: `{{发行主体}}` (must match the PICO developer-organization certification entity and the privacy-policy entity verbatim);
- Privacy and data-contact email: `{{联系邮箱}}`;
- Hosted URL of this policy: `{{隐私政策网址}}` (a single bilingual page or separate Chinese/English URLs; the mainland-China console field takes the Simplified-Chinese URL and the non-mainland field the English URL);
- Public code repository and issue tracker (the feedback channel named in the source repo `PRIVACY.md` section 6): <https://github.com/Boulea7/focusspace-xr/issues>. Do not paste passwords, tokens, cookies or other sensitive information into issues.

10.3 The App has no server, so there is no server-side account query, correction or deletion process; deleting local data is done as described in §4.4 and §10.1.

## 11. Policy updates and effective date

11.1 The factual baseline of this draft is 2026-12-04, corresponding to source HEAD `270bed7` and versionName 0.1.0. The formal effective date shall be the date stated on the hosted page at `{{隐私政策网址}}`; the placeholders must be replaced, the hosting URL fixed and the final release APK re-checked before the PICO store form is submitted.

11.2 When this policy changes, the same hosted URL will be updated with new content and an effective date, and users will be notified via release notes or the in-app Settings → About row. Material changes involving new permissions, new data collection or third-party sharing will be presented prominently before the feature is enabled and the required consent obtained.

11.3 Pre-submission checklist (to-do / to verify): ① replace the three placeholders; ② re-run `aapt2 dump permissions` and merged-manifest checks on the final submission release APK and confirm consistency with §3; ③ resolve the provenance/license of `spatial_commit_cue.wav` or remove the unused asset (§5.2); ④ add the third-party license full texts in-app or on the hosted policy page (§7.4); ⑤ test the hosted URL from both mainland-China and overseas networks; ⑥ confirm PICO Space Pro real-device acceptance and the current console privacy-URL fields per the submission-day platform requirements (open items tracked in `docs/compliance/README.md` §2.9).

---

# 附录　事实来源与核查说明 / Appendix: Sources and verification notes

本稿全部事实来自以下本机文件与 2026-12-04 的只读核验；未使用任何无法核实的数字或功能描述。/ All facts in this draft come from the following local files and read-only checks performed on 2026-12-04; no unverified numbers or feature claims are introduced.

源应用仓库 `/Users/ln/Developer/Personal/focusspace-xr`（公开 <https://github.com/Boulea7/focusspace-xr>，HEAD `270bed7`）：

- `README.md`（功能、离线/权限/数据节、构建测试、键盘映射、仓库结构）
- `PRIVACY.md`（源仓库既有中英隐私说明）
- `AndroidManifest.xml`（源清单：零 uses-permission、`uses-feature vr.headtracking required=false`、`allowBackup=false`、PICO meta-data 与窗口声明）
- `vibelab.yaml`（应用名/版本/描述/标签、SDK 与窗口容器、仓库 URL、构建口径）
- `store/README.md`（物料规格、JVM 渲染帧性质、OFL 字体、窗口尺寸）
- `THIRD_PARTY_NOTICES.md`（Cloudbreath MIT 快照台账、平台与构建依赖许可、未引入 SDK 清单、MIT 全文）
- `ASSET_CREDITS.md`（5 条 CC0 音频逐条来源/作者/URL/SHA-256 前 16 位前缀、5 条合成 WAV 种子与许可、原创视觉与 OFL 字体）
- `app/build.gradle.kts` 与 `gradle/libs.versions.toml`（SDK 等级、ABI、依赖与版本、测试依赖边界）
- `app/src/main/kotlin/io/github/boulea7/focusspace/` 下 `core/FocusLogStore.kt`、`core/FocusSettingsCodec.kt`、`data/FocusSettingsStore.kt`、`state/FocusController.kt`、`i18n/FocusStrings.kt`、`ui/SettingsSubwindow.kt`、`platform/FocusApplication.kt`、`audio/SoundscapeMixer.kt`、`audio/WoodfishPlayer.kt`、`audio/StageCuePlayer.kt`、`spatial/SpatialAudioCuePlayer.kt`
- `app/src/main/assets/audio/`（11 个音频文件清单与格式）
- 构建产物核验：`app/build/intermediates/merged_manifest/{debug,release}/.../AndroidManifest.xml`（合并清单仅 DYNAMIC_RECEIVER 权限）；对 `app/build/outputs/apk/release/app-release-unsigned.apk` 运行 `aapt2 dump permissions`（仅该权限）与 `unzip -l`（仅 `lib/arm64-v8a/libandroidx.graphics.path.so`）

看板仓库内依据：

- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md`（2026-12-04 PICO 平台隐私/权限/分级/投诉渠道核查摘要与来源 URL 清单）

公开网页来源（素材许可与平台规则，URL 均转引自上述本机台账，未在本任务中重新抓取）：

- CC0-1.0 许可：<https://creativecommons.org/publicdomain/zero/1.0/>
- 素材原始页面：<https://opengameart.org/content/30-cc0-sfx-loops>；<https://freesound.org/people/Black_River_Phonogram/sounds/427085/>；<https://freesound.org/people/The_Isot_is_Back/sounds/638434/>；<https://freesound.org/people/NikoletB/sounds/846674/>；<https://freesound.org/people/CogFireStudios/sounds/619840/>
- PICO 开发者文档入口与隐私/审核要求清单见 `docs/compliance/README.md` §2.10 所列 2026-12-04 抓取 URL（如 <https://developer-cn.picoxr.com/document/distribute/app-information-review/>、<https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/>、<https://developer.picoxr.com/document/distribute/content-review-for-non-mainland-china/>）

未决 / 待核事项汇总：`spatial_commit_cue.wav` 来源许可；PICO 平台隐私政策当前 URL；三个占位符（发行主体、联系邮箱、隐私政策网址）；正式生效日期与托管可达性；最终提审包权限复核；应用内开源许可页；PICO Space Pro 真机验收与控制台字段当日口径。
