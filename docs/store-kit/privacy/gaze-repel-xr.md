# 眼神退退退 Gaze Repel · 隐私政策中英双语草稿（重点：眼动数据）

- 文档性质：PICO Store / Vibe Lab 上架用隐私政策底稿，**中文在前、English 在后**，两版内容对应。本文件为工作草稿，尚未在任何平台提交，不构成法律意见。
- 事实核查日期：2026-12-04。核查方式：对本机 `/Users/ln/Developer/Personal/gaze-repel-xr` 仓库做只读核查（README.md、PRIVACY.md、vibelab.yaml、docs/SPEC.md、AndroidManifest.xml、构建合并清单、Kotlin 源码、Gradle 依赖），并抓取 PICO 官方眼动文档公开页面。
- 引用约定：正文关键事实后以括号标注来源；仓库内相对路径均相对于 `/Users/ln/Developer/Personal/gaze-repel-xr/`；完整来源清单与待核事项见文末。
- 占位符（定稿前必须替换，且主体须与 PICO 开发者组织认证一致）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`。

---

# 眼神退退退 / Gaze Repel 隐私政策（中文草稿）

**版本**：草稿 v0.1（事实核查日 2026-12-04）
**生效日期**：以 `{{隐私政策网址}}` 页面标注为准（待定）
**运营主体**：`{{发行主体}}`（以下简称"我们"）
**联系邮箱**：`{{联系邮箱}}`
**政策网址**：`{{隐私政策网址}}`

「眼神退退退 / Gaze Repel」（Android 包名 `io.github.boulea7.gazerepel`，版本 0.1.0）是一款运行在 PICO 头显（目标设备 PICO Space Pro）上的离线眼手解压小游戏：玩家注视游戏中原创的「烦恼团子」约 0.6 秒填满蓄力环，再通过裸手捏合或手柄扳机把团子弹飞。本政策说明我们如何处理信息。本应用**完全离线运行，不申请网络权限，不收集、不上传任何个人信息**。（来源：`README.md` 第 1、5、103–105 行；`app/build.gradle.kts` 第 8、12、17–18 行；`PRIVACY.md`）

## 一、眼动与注视数据（本政策重点）

1. **游戏如何使用"注视"**：注视蓄力不读取眼动原始数据，而是经由 PICO Spatial SDK 的空间输入管线——系统把视线焦点与手柄射线统一映射为 Compose 悬停（hover/focus），把裸手捏合与手柄扳机映射为点击（click）。应用在每只团子上放置透明命中盒，只接收"某个团子命中盒被悬停 / 离开"的事件与团子 id；蓄力进度由本地游戏引擎按悬停时长计算（120ms 锁定防抖、约 600ms 满蓄、视线移开后 180ms 衰减且不跨团子保留）。（来源：`app/src/main/kotlin/io/github/boulea7/gazerepel/ui/game/BlobHitLayer.kt` 第 30–39、68–95 行；`docs/SPEC.md` §6「注视 + 捏合主路径」；`README.md`「玩法与输入」第 12–16 行）

2. **本应用不申请眼动权限、不调用眼动原始数据接口**：源 `AndroidManifest.xml` 没有任何 `<uses-permission>` 声明；全文唯一与 `EYE_TRACKING` 有关的内容是一行注释，说明"若未来在 Full Space Stage 中启用 SensePack / TrackingPack，才需在运行时声明并申请 `com.picovr.permission.SPATIAL_DATA`、`HAND_TRACKING`、`EYE_TRACKING` 或 ETFR"。构建合并后的 Manifest 中实际权限只有 AndroidX 自动生成的签名级 `io.github.boulea7.gazerepel.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（另有 AndroidX ProfileInstallReceiver 受系统 `android.permission.DUMP` 保护，属 AndroidX 标准组件，与用户数据无关）。Kotlin 源码中不存在 `requestPermissions` / `checkSelfPermission` 调用，也没有任何 `com.pico.spatial.sense` / `com.pico.spatial.tracking` 的 import 或 API 调用；Gradle 中保留了 `spatial-ui-sense`、`spatial-ui-tracking` 依赖，但首版主源码无调用。（来源：`app/src/main/AndroidManifest.xml` 第 9–10 行；`app/build/intermediates/merged_manifests/debug/processDebugManifest/AndroidManifest.xml`；`gradle/libs.versions.toml` 第 36–37 行；`app/build.gradle.kts` 第 95–96 行；`docs/SPEC.md` §6 权限口径、§12）

3. **PICO 平台眼动权限的官方口径**：PICO 官方文档《视线追踪》载明，`com.picovr.permission.EYE_TRACKING` 属于运行时权限，"使用视线追踪功能前，必须先申请权限。只有在用户明确授权后，应用才能访问视线位置与方向数据"，且"仅当应用的模式为 Full Space 时，才可以获取视线追踪数据"，原始视线数据通过 `EyeTrackingProvider` 读取视线位置与方向。本应用使用 Planar 平面空间窗口（Manifest 中 `pico.spatial.windowcontainer.style=1`），不是 Full Space Stage，也不申请该权限，因此不进入上述原始眼动数据链路。（来源：https://developer-cn.picoxr.com/document/spatial-sdk/eye-tracking/ ，2026-12-04 抓取核查；`app/src/main/AndroidManifest.xml` 第 46–52 行）

4. **眼动相关数据是否存储、是否离开设备**：应用从系统输入管线获得的只有"当前悬停的团子 id"这一 UI 焦点结果，以及本地计算的蓄力值；这些状态仅存在于进程内存（游戏引擎与 RoundSession），不写入任何文件、不持久化，进程结束即清除。两个本地 JSON 存档（`leaderboard.json`、`profile.json`）与 SharedPreferences 中没有任何眼动、注视轨迹、视线坐标或生物特征字段（字段清单见第二节）。应用未声明 `android.permission.INTERNET`，源 Manifest 与合并清单均无网络权限，从 Android 系统层面即无法发起网络连接；依赖中没有任何网络库或统计 / 广告 / 崩溃上报 SDK。因此：**眼动数据不被本应用存储，也不离开你的设备；本应用没有接收任何数据的云端服务器。** 若 PICO 系统运行时在设备层面处理眼动追踪以生成空间焦点，该处理属于 PICO 平台能力，其数据处理遵循 PICO 的隐私政策与设备设置（待核：PICO 官方隐私条款中关于眼动数据的具体表述，定稿前由 `{{发行主体}}` 核对）。（来源：`core/Models.kt` 第 184–238 行；`core/GameRepository.kt`；`data/SettingsStore.kt`；`AndroidManifest.xml`；`app/build.gradle.kts` 第 86–96 行；`gradle/libs.versions.toml`；`PRIVACY.md` 第 20–30 行）

5. **无眼动也能完整游玩**：手柄射线 + 扳机与物理键盘（方向键 / Tab、Space / Enter、E / F、Esc）是两条等价输入路径，走同一 hover/click 命中层与同一游戏引擎；眼动未校准、追踪不可用或你不使用眼动时，开局、击退、大招、结算、分享、挑战码等全部功能均可正常完成。（来源：`README.md`「玩法与输入」第 12–16 行；`docs/SPEC.md` §6 手柄等价 / 键盘等价）

## 二、我们在你的设备上保存的数据

所有持久化数据都位于应用私有目录或系统媒体库，不包含姓名、手机号、邮箱、住址、位置、设备序列号、账号或眼动数据。

| 数据 | 具体字段 | 存放位置 | 用途 | 保存与删除 |
| --- | --- | --- | --- | --- |
| 本地排行榜 | 每条成绩含：对局 id、难度（轻松 / 标准 / 挑战）、分数、击退数、最高连击、称号 id、用时秒数、结束原因（时间到 / 精神值耗尽）、达成时间戳（epoch 毫秒）；每难度保留 Top10、全局上限 100 条 | 应用私有 `filesDir/gazerepel/leaderboard.json` | 「排行榜与成就墙」窗口三档难度 Top10 | 直至清除应用数据或卸载；写入采用 `.tmp` 临时文件 + 原子改名，坏档自动隔离为 `.corrupt-<时间戳>` 并以空数据继续运行 |
| 玩家档案 | 累计统计（总对局、总击退、大招次数、满蓄完美次数、保存分享图次数、各难度"时间到"次数）、12 个成就的解锁 id 与解锁时间、见过的称号 id 列表、首局凝视教练是否完成 `coachCompleted`、每日挑战各日期（`yyyy-MM-dd`）最高分 `dailyBest` | 应用私有 `filesDir/gazerepel/profile.json` | 成就墙、称号、累计统计、教练不再提示、每日最佳 | 同上 |
| 偏好设置 | 语言（简中 / English）、字号（标准 / 大 / 特大）、降低透明度、减弱动态、音效开关、触觉开关、主音量（0–1）、默认难度 | 应用私有 SharedPreferences `gazerepel_settings`（键：`locale`、`font_scale`、`reduce_transparency`、`reduced_motion`、`sound_enabled`、`haptics_enabled`、`volume`、`default_difficulty`） | 个性化体验 | 直至清除应用数据或卸载 |
| 分享图片 | 1080×1350 PNG 结算卡（内容见第三节） | 经 Android MediaStore 写入系统相册 `Pictures/GazeRepel/`（`RELATIVE_PATH`，PNG） | 供你查看、保存与自行分享 | 图片属于系统媒体库，需你在相册中自行删除；应用不联网上传 |

（来源：`core/Models.kt` 第 184–238 行；`core/GameRepository.kt` 第 10–40、60–200 行；`core/JsonFileStore.kt`；`data/SettingsStore.kt` 第 61–71 行；`data/MediaStoreSaver.kt` 第 19–63 行；`README.md`「本地数据与隐私」第 103–105 行；`PRIVACY.md` 第 9–16 行。Manifest 显式 `android:allowBackup="false"`，来源：`app/src/main/AndroidManifest.xml` 第 14 行。）

排行榜与结算卡中的"称号"是游戏根据成绩生成的趣味文案（游戏内梗，如"精神状态良好"一类），不是用户昵称，也不对应任何真实身份。（来源：`core/TitleEvaluator.kt`；`PRIVACY.md` 第 16 行；`i18n/GazeCopy.kt`）

## 三、挑战码与分享卡中包含什么

### 3.1 挑战码 `GR-XXXX-XXXX`

- 每局结算生成一个 8 位挑战码，字母表为 32 个字符（大写字母去除易混的 I/O，数字去除 0/1），格式 `GR-XXXX-XXXX`（`GR` = Gaze Repel）。
- 码内 40 位载荷只编码三项游戏参数：2 位难度序数（三档难度）、32 位确定性波次种子、6 位 XOR 折叠校验和。它**不包含**任何个人信息、设备标识、眼动数据或时间戳；普通对局的种子是应用在本地随机生成的整数（`1..Int.MAX_VALUE-1`）。
- 朋友在主菜单输入同一码（解析容忍大小写、空格、连字符与 `GR` 前缀；校验和或难度非法一律提示重试），应用即在本地按相同难度与种子复现逐只相同的波次计划。编解码是纯 Kotlin 函数，无网络、无新权限、无数据上传。
- 每日挑战使用本地日历日期（ISO `yyyy-MM-dd`）经纯函数派生固定种子（固定标准难度），同一天任何设备得到同一波；每日期最高分以 max 合并写入本机 `profile.json` 的 `dailyBest`。

（来源：`core/ChallengeCode.kt` 第 1–118 行；`core/DailyChallenge.kt` 第 29–37 行；`core/Dates.kt` 第 14–26 行；`README.md`「挑战码同种子约战」「每日挑战」第 16–17 行。）

### 3.2 结算卡与 1080×1350 分享图

应用内结算卡与可保存的分享图包含且仅包含以下游戏内容：

1. 品牌标识：中文「眼神退退退」与英文「GAZE REPEL」、原创团子插画与标语「注视蓄力 · 捏合退退退 / Gaze charge · pinch repel」；
2. 本局称号（游戏生成的趣味文案）；破纪录时显示"新纪录"标记；
3. 难度名称、结束原因（时间到 / 精神值耗尽）与对局日期（`yyyy-MM-dd`，由对局时间戳按设备本地时区格式化）；
4. 挑战码 `GR-XXXX-XXXX`；
5. 每日挑战局额外显示右侧胶囊：`每日挑战 <日期> · 最佳 <分数>`；
6. 战绩数字：总分、击退数、最高连击、满蓄完美次数、漏接数、用时（秒）、大招次数（分享卡六宫格为击退 / 最高连击 / 完美 / 漏接 / 用时 / 大招，总分以大号数字单独展示）；
7. 五只原创「烦恼团子」插画（加班、未读消息、催更、闹钟、周一例会主题的原创卡通形象，均为本项目绘制，不使用任何第三方游戏或影视 IP 形象）。

卡片**不含**姓名、头像、账号、位置、设备信息或眼动 / 注视数据（`ShareCardRenderer` 源码注释明确" The card contains NO personal information — only game data, the bilingual brand and a date"）。分享图仅在你点击"保存分享图"后由 MediaStore 写入相册 `Pictures/GazeRepel`；全仓代码检索没有 `ACTION_SEND` / `createChooser` 等系统分享调用，应用本身不会把图片发送到任何地方。是否把图片或挑战码通过其他应用（社交、通讯等）公开分享完全由你决定；一旦你主动使用其他应用分享，相关数据处理适用该应用的隐私政策。请注意：分享卡含对局日期与战绩，公开发布可能向他人展示你的游戏表现与游玩时间。

（来源：`data/ShareCardRenderer.kt` 第 22–62、119–157、212–303、317–323 行；`data/MediaStoreSaver.kt`；`i18n/GazeCopy.kt` 第 334–348、493–495 行；全仓 grep 无 `ACTION_SEND`；`README.md` 第 3、27–35、107、109 行。）

## 四、权限与系统能力逐项说明

| 权限 / 能力 | 本应用状态 | 用途与说明 |
| --- | --- | --- |
| `android.permission.INTERNET` | 未声明（源 Manifest 与合并清单均无） | 应用纯离线，从系统层面无法发起网络请求 |
| `com.picovr.permission.EYE_TRACKING`（眼动） | 未声明、未运行时申请、无 `EyeTrackingProvider` 等 API 调用 | 注视输入经 PICO Spatial Compose 的 hover/click 高层输入管线获得"焦点落在哪个 UI 节点"的结果；应用不读取视线位置 / 方向原始数据。PICO 官方规定该权限为运行时权限、仅 Full Space 模式可获取视线数据（见第一节来源） |
| `com.picovr.permission.HAND_TRACKING`（手部追踪） | 未声明、无手势追踪 API 调用 | 裸手捏合由系统空间输入管线映射为点击事件；应用不读取手部关节或生物特征数据 |
| `com.picovr.permission.SPATIAL_DATA`（空间数据） | 未声明 | 应用使用 Planar 平面窗口与 Compose 布局 / Canvas 绘制，不使用空间网格、场景理解或世界锚点原始数据 |
| 存储权限（`READ/WRITE_EXTERNAL_STORAGE`、`READ_MEDIA_*`） | 未声明 | 分享图经 MediaStore 写入 `Pictures/GazeRepel`；`minSdk 32`（Android 12L）下该写入不需要存储运行时权限 |
| 相机 `CAMERA`、麦克风 `RECORD_AUDIO`、位置、通讯录、电话 | 均未声明，源码无相关 API 调用 | 无拍照、录音、定位、通讯录或电话功能；音效为随包 CC0 音频经 `SoundPool` 本地播放 |
| `android.hardware.vr.headtracking` | 以 `android:required="false"` 声明的 uses-feature | 仅表示应用可在具备头部追踪能力的设备上运行，不采集或存储头部数据 |
| `io.github.boulea7.gazerepel.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | AndroidX 构建自动生成的签名级权限 | 保护 AndroidX 非导出接收器，安装时自动授予、无需用户操作，无隐私影响 |

本应用没有运行时权限申请流程，不会在使用功能前弹出权限请求。你可以随时在系统"设置 → 应用 → 眼神退退退 → 权限"中查看系统级权限状态；若你在 PICO 系统层面关闭眼动追踪，游戏自动改用手柄射线或键盘路径，全部功能完整可用。（来源：`app/src/main/AndroidManifest.xml` 全文；`app/build/intermediates/merged_manifests/debug/processDebugManifest/AndroidManifest.xml`；`docs/SPEC.md` §12；`PRIVACY.md` 第 18–24 行）

## 五、第三方组件与数据接收方

- **PICO Spatial SDK 6.3.4**（依赖坐标 `com.pico.spatial:bom:6.3.4` 及 `core`、`foundation`、`ui.platform`、`ui.foundation`、`ui.design`、`ui.sense`、`ui.tracking` 模块）：PICO 平台提供的空间 UI 与输入运行时库，构建时从公开 Maven 仓库解析；它提供空间窗口、Compose 空间控件与 hover/click 输入映射。本应用不通过该 SDK 向 `{{发行主体}}` 或任何第三方发送你的数据；SDK 与 PICO 系统运行时自身的数据处理受 PICO 开发者协议及 PICO 隐私政策约束（待核：定稿前在本政策补充 PICO 隐私政策链接与眼动数据处理表述）。
- **AndroidX**（core-ktx 1.13.0、appcompat 1.6.1、annotation 1.7.0）与 Kotlin 2.1.20 标准库：基础兼容与语言运行时，不收集数据。
- **音效与字体**：游戏音效全部为 CC0 1.0 公共领域素材，随应用打包、运行时不联网获取，来源与许可逐一登记于仓库 `ASSET_CREDITS.md`；捆绑字体 Noto Sans SC 为 SIL OFL 1.1 许可（见 `README.md` 第 111 行）。
- 本应用**不集成**统计分析、广告、崩溃上报、账号、推送或热修复 SDK；除你主动保存到系统相册的图片、以及你随后自行通过其他应用分享的内容外，不存在任何数据接收方。

（来源：`gradle/libs.versions.toml`；`app/build.gradle.kts` 第 86–96 行；`ASSET_CREDITS.md`；`README.md` 第 105–111 行；`PRIVACY.md` 第 26–30 行）

## 六、你的权利与数据删除

1. **查看**：排行榜、成就与累计统计可在应用内独立窗口「排行榜与成就墙」直接查看；偏好设置在设置侧栏查看；分享图在系统相册 `Pictures/GazeRepel` 查看。
2. **删除本地数据**：在系统设置中对「眼神退退退」选择"清除存储 / 清除数据"，将删除 `filesDir/gazerepel/` 下的 `leaderboard.json`、`profile.json` 及 SharedPreferences；卸载应用会删除全部应用私有数据。相册中的分享图需你在系统相册或文件管理器中自行删除。
3. **撤回授权**：本应用不申请运行时敏感权限，因此没有应用内授权需要撤回；若你在 PICO 系统设置中关闭眼动 / 手部追踪，游戏仍可用手柄或键盘完整游玩。
4. **账号与注销**：本应用没有账号注册与登录，不收集账号信息，因此无账号注销流程；卸载即删除全部本地游戏记录。
5. **个性化推荐与广告**：本应用不提供个性化推荐、不进行用户画像、不投放广告，也没有相关开关。
6. **投诉与联系**：如对本政策或本地数据处理有疑问、投诉或举报，可发送邮件至 `{{联系邮箱}}`，或联系运营主体 `{{发行主体}}`；也可通过项目公开仓库的 Issues 反馈：<https://github.com/Boulea7/gaze-repel-xr/issues>（应用内"设置 → 隐私政策（简版）"亦载明该渠道；该公开仓库不包含你的个人信息）。

（来源：`PRIVACY.md` 第 32–50 行；`i18n/GazeCopy.kt` 第 318–331 行；`ui/settings/SettingsPanel.kt` 第 249–336 行）

## 七、未成年人保护

本应用是轻松休闲的单机眼手小游戏，不含账号注册、社交聊天、公开 UGC、付费或内购内容，不主动收集任何未成年人个人信息。若你是未成年人，请在监护人指导下使用；若监护人认为我们在未取得有效同意的情况下处理了儿童个人信息，可通过 `{{联系邮箱}}` 联系 `{{发行主体}}` 删除。游戏在 PICO 商店上架时涉及的实名认证、防沉迷等平台要求，以 PICO 平台规则与监管要求为准（待核：中国区个人开发者游戏类目的软件版权 / 备案 / 版号 / 实名防沉迷适用口径，提交前向 PICO 工单书面确认；参见看板仓库 `docs/compliance/README.md` §2.7、§2.9）。

## 八、政策更新

本政策可能随功能变化更新。更新后将在 `{{隐私政策网址}}` 发布新版本并更新日期；若处理目的、方式或范围发生重大变化，我们会在应用内设置的隐私政策入口同步简版说明。应用内"设置 → 关于与素材许可 → 隐私政策"提供简版摘要，完整内容以托管的本政策页面为准。

---

# Gaze Repel / 眼神退退退 — Privacy Policy (English draft)

**Version**: Draft v0.1 (fact-checked 2026-12-04)
**Effective date**: as stated on `{{隐私政策网址}}` (to be confirmed)
**Operator / Legal entity**: `{{发行主体}}` (must match the PICO developer organization)
**Contact email**: `{{联系邮箱}}`
**Policy URL**: `{{隐私政策网址}}`

Gaze Repel (Android package `io.github.boulea7.gazerepel`, version 0.1.0) is an offline eye-hand stress-relief game for PICO headsets (target device: PICO Space Pro). Players gaze at original cartoon "worry blobs" for about 0.6 seconds to fill a charge ring, then use a bare-hand pinch or a controller trigger to repel the blobs. This policy explains how information is handled. The app is fully offline: it requests no network permission and collects or uploads no personal information. (Sources: `README.md` lines 1, 5, 103-105; `app/build.gradle.kts` lines 8, 12, 17-18; `PRIVACY.md`.)

## 1. Eye-tracking and gaze data (focus of this policy)

1. **How gaze is used.** The gaze-charge mechanic does not read raw eye-tracking data. It runs through the PICO Spatial SDK spatial input pipeline, which maps the system gaze focus and the controller ray to Compose hover/focus, and maps bare-hand pinch and controller trigger to click. The app places transparent hit boxes on each blob and receives only hover-enter / hover-exit events carrying a blob id; the charge progress is computed locally by the game engine from hover duration (120 ms lock debounce, about 600 ms to full charge, 180 ms decay after the target is lost, never carried across blobs). (Sources: `app/src/main/kotlin/io/github/boulea7/gazerepel/ui/game/BlobHitLayer.kt` lines 30-39, 68-95; `docs/SPEC.md` §6; `README.md` "Gameplay and inputs" lines 12-16.)

2. **No EYE_TRACKING permission and no raw eye API.** The source `AndroidManifest.xml` declares no `<uses-permission>` at all. The only mention of `EYE_TRACKING` is an XML comment noting that `com.picovr.permission.SPATIAL_DATA`, `HAND_TRACKING`, `EYE_TRACKING` or ETFR would have to be declared and requested at runtime only if SensePack / TrackingPack were enabled inside a Full Space Stage. The merged manifest contains only the AndroidX-generated signature-level `io.github.boulea7.gazerepel.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` (the AndroidX ProfileInstallReceiver is additionally protected by the system `android.permission.DUMP`; this is a standard AndroidX component with no user-data impact). No Kotlin code calls `requestPermissions` / `checkSelfPermission`, and there are no imports or calls of `com.pico.spatial.sense` or `com.pico.spatial.tracking` APIs; the Gradle dependencies `spatial-ui-sense` and `spatial-ui-tracking` are retained but not called by main-source code in the first release. (Sources: `app/src/main/AndroidManifest.xml` lines 9-10; `app/build/intermediates/merged_manifests/debug/processDebugManifest/AndroidManifest.xml`; `gradle/libs.versions.toml` lines 36-37; `app/build.gradle.kts` lines 95-96; `docs/SPEC.md` §6 and §12.)

3. **PICO's official eye-tracking requirement.** PICO's official "Eye tracking" documentation states that `com.picovr.permission.EYE_TRACKING` is a runtime permission: before using eye tracking the app must request it, and only after explicit user authorization can the app access eye position and direction data; eye-tracking data can be obtained only when the app is in Full Space mode; raw eye position and direction are read through `EyeTrackingProvider`. Gaze Repel uses a Planar spatial window (`pico.spatial.windowcontainer.style=1`), not a Full Space Stage, and does not request this permission, so it never enters that raw eye-data path. (Source: https://developer-cn.picoxr.com/document/spatial-sdk/eye-tracking/ , fetched and verified on 2026-12-04; `app/src/main/AndroidManifest.xml` lines 46-52.)

4. **Storage and off-device movement of eye-related data.** The only gaze-derived values the app receives are the hovered blob id (a UI focus result) and the locally computed charge value. They exist in process memory only (the game engine and RoundSession), are never written to disk, and are cleared when the process ends. Neither the two JSON save files (`leaderboard.json`, `profile.json`) nor SharedPreferences contain any eye-tracking, gaze-trace, eye-coordinate or biometric fields (see the field list in Section 2). The app does not declare `android.permission.INTERNET` (absent from both source and merged manifests), so it cannot open network connections at the Android system level; the dependency set contains no networking, analytics, advertising or crash-reporting SDK. **Eye data is therefore neither stored by the app nor leaves the device, and we operate no server that receives it.** If the PICO system runtime processes eye tracking on-device to produce spatial focus, that is a PICO platform capability governed by PICO's privacy policy and device settings (to be verified: the exact eye-data wording in PICO's privacy terms, to be confirmed by `{{发行主体}}` before finalization). (Sources: `core/Models.kt` lines 184-238; `core/GameRepository.kt`; `data/SettingsStore.kt`; `AndroidManifest.xml`; `app/build.gradle.kts` lines 86-96; `gradle/libs.versions.toml`; `PRIVACY.md` lines 20-30.)

5. **Full play without eye tracking.** Controller ray plus trigger and a physical keyboard (arrows / Tab, Space / Enter, E / F, Esc) are equivalent input paths sharing the same hover/click hit layer and engine. If eye tracking is uncalibrated, unavailable or unused, every feature — rounds, repels, ultimate, settlement, share card and challenge codes — remains fully playable. (Sources: `README.md` lines 12-16; `docs/SPEC.md` §6.)

## 2. Data stored on your device

All persistent data resides in app-private storage or the system media library. It contains no name, phone number, email, address, location, device serial number, account or eye data.

| Data | Fields | Location | Purpose | Retention / deletion |
| --- | --- | --- | --- | --- |
| Local leaderboard | Per entry: round id, difficulty (Easy / Normal / Hard), score, repelled count, max combo, title id, duration seconds, end reason (time up / calm depleted), achieved timestamp (epoch ms); Top 10 per difficulty, global cap 100 | App-private `filesDir/gazerepel/leaderboard.json` | Difficulty Top-10 tabs in the "Leaderboard & Achievements" Hall window | Until clear app data or uninstall; writes use a `.tmp` file plus atomic rename; corrupt files are quarantined as `.corrupt-<timestamp>` and the app continues with empty data |
| Player profile | Lifetime totals (rounds, repelled, ultimates, perfect charges, share saves, time-up counts per difficulty), 12 achievements with unlock ids and epoch timestamps, seen title ids, first-round gaze-coach completion flag `coachCompleted`, daily best scores keyed by local date `yyyy-MM-dd` (`dailyBest`) | App-private `filesDir/gazerepel/profile.json` | Achievement wall, titles, totals, coach dismissal, daily best | Same as above |
| Preferences | Language (Simplified Chinese / English), font scale (standard / large / extra-large), reduce transparency, reduce motion, sound on/off, haptics on/off, master volume (0-1), default difficulty | App-private SharedPreferences `gazerepel_settings` (keys: `locale`, `font_scale`, `reduce_transparency`, `reduced_motion`, `sound_enabled`, `haptics_enabled`, `volume`, `default_difficulty`) | Personalization | Until clear app data or uninstall |
| Share images | 1080x1350 PNG settlement cards (contents in Section 3) | System Gallery `Pictures/GazeRepel/` via Android MediaStore (`RELATIVE_PATH`, PNG) | View, keep and share yourself | Public media files; delete them from the Gallery yourself; never uploaded by the app |

(Sources: `core/Models.kt` lines 184-238; `core/GameRepository.kt` lines 10-40, 60-200; `core/JsonFileStore.kt`; `data/SettingsStore.kt` lines 61-71; `data/MediaStoreSaver.kt` lines 19-63; `README.md` "Local data and privacy" lines 103-105; `PRIVACY.md` lines 9-16. The manifest sets `android:allowBackup="false"` — `app/src/main/AndroidManifest.xml` line 14.)

The "titles" on the leaderboard and settlement card are playful in-game labels generated from performance (game-internal joke text), not user nicknames and not linked to real identity. (Sources: `core/TitleEvaluator.kt`; `PRIVACY.md` line 16; `i18n/GazeCopy.kt`.)

## 3. What the challenge code and share card contain

### 3.1 Challenge code `GR-XXXX-XXXX`

- Each settled round produces an 8-character code over a 32-symbol alphabet (uppercase letters excluding the ambiguous I/O; digits excluding 0/1), formatted `GR-XXXX-XXXX` (`GR` = Gaze Repel).
- Its 40-bit payload encodes only game parameters: 2 bits for the difficulty ordinal (three levels), 32 bits for the deterministic wave seed, and a 6-bit XOR-fold checksum. It contains no personal information, device identifier, eye data or timestamp; the seed of a normal round is a locally generated random integer in `1..Int.MAX_VALUE-1`.
- Entering a friend's code in the main menu (parsing tolerates case, spaces, hyphens and the `GR` prefix; an invalid checksum or difficulty prompts a retry) reproduces the exact same wave schedule on your device from the same difficulty and seed. The codec is pure Kotlin with no network, no new permission and no upload.
- The Daily Challenge derives a fixed seed from the local calendar date (ISO `yyyy-MM-dd`) via a pure function (fixed Normal difficulty), so every device gets the same wave on the same day; the per-date best score is merged by max into the local `profile.json` `dailyBest`.

(Sources: `core/ChallengeCode.kt` lines 1-118; `core/DailyChallenge.kt` lines 29-37; `core/Dates.kt` lines 14-26; `README.md` challenge-code and daily-challenge paragraphs lines 16-17.)

### 3.2 Settlement card and 1080x1350 share image

The in-app settlement card and the saveable share image contain only the following game content:

1. Branding: the Chinese wordmark "眼神退退退" and the Latin "GAZE REPEL", original blob illustrations and the tagline "注视蓄力 · 捏合退退退 / Gaze charge · pinch repel";
2. The in-game title earned that round (playful generated text), plus a "new record" badge when applicable;
3. Difficulty name, end reason (time up / calm depleted) and the round date (`yyyy-MM-dd`, formatted from the round timestamp in the device local time zone);
4. The challenge code `GR-XXXX-XXXX`;
5. For daily rounds only, a pill reading `Daily challenge <date> · Best <score>`;
6. Performance numbers: total score, repelled count, max combo, perfect-charge count, escaped count, duration in seconds and ultimate count (the card's 3x2 grid shows repelled / max combo / perfect / escaped / duration / ultimate, with the total score shown as a large hero number);
7. Five original cartoon "worry blob" illustrations (original characters themed around overtime, unread messages, deadlines, alarms and Monday meetings; all drawn for this project, with no third-party game or film IP characters or art).

The card contains no name, avatar, account, location, device information or eye/gaze data (the `ShareCardRenderer` source comment states: "The card contains NO personal information — only game data, the bilingual brand and a date"). The share image is written to Gallery `Pictures/GazeRepel` via MediaStore only after you tap "Save share image"; a repository-wide search finds no `ACTION_SEND` / `createChooser` system-share call, and the app never sends the image anywhere. Whether you then share the image or code through other apps (social or messaging) is entirely your choice; such sharing is governed by those apps' privacy policies. Note that the card includes the round date and results, so public posting may reveal your gameplay performance and play time to others.

(Sources: `data/ShareCardRenderer.kt` lines 22-62, 119-157, 212-303, 317-323; `data/MediaStoreSaver.kt`; `i18n/GazeCopy.kt` lines 334-348, 493-495; repository-wide grep finds no `ACTION_SEND`; `README.md` lines 3, 27-35, 107, 109.)

## 4. Permissions and system capabilities, item by item

| Permission / capability | Status in this app | Purpose and notes |
| --- | --- | --- |
| `android.permission.INTERNET` | Not declared (absent from source and merged manifests) | Fully offline; no network requests at the system level |
| `com.picovr.permission.EYE_TRACKING` (eye tracking) | Not declared, never requested at runtime, no `EyeTrackingProvider` calls | Gaze input arrives through the high-level PICO Spatial Compose hover/click pipeline as "which UI node has focus" results; raw eye position/direction is not read. PICO documents this as a runtime permission available only in Full Space mode (see Section 1) |
| `com.picovr.permission.HAND_TRACKING` (hand tracking) | Not declared, no hand-tracking API calls | Bare-hand pinch is mapped by the system spatial input pipeline to a click; hand-joint or biometric data is not read |
| `com.picovr.permission.SPATIAL_DATA` (spatial data) | Not declared | The app uses Planar windows, Compose layout and Canvas drawing; no spatial mesh, scene understanding or world-anchor raw data |
| Storage permissions (`READ/WRITE_EXTERNAL_STORAGE`, `READ_MEDIA_*`) | Not declared | Share images use MediaStore into `Pictures/GazeRepel`; with `minSdk 32` (Android 12L) this write requires no storage runtime permission |
| Camera `CAMERA`, microphone `RECORD_AUDIO`, location, contacts, phone | Not declared; no related API calls | No photo, recording, location, contacts or telephony features; sound effects are bundled CC0 audio played locally via `SoundPool` |
| `android.hardware.vr.headtracking` | Declared as a uses-feature with `android:required="false"` | Indicates the app can run on devices with head tracking; no head data is collected or stored |
| `io.github.boulea7.gazerepel.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | Signature-level permission auto-generated by AndroidX | Protects AndroidX non-exported receivers; granted automatically at install; no privacy impact |

The app has no runtime permission request flow and never prompts for a permission before a feature is used. You can review system-level permission status anytime in system Settings → Apps → Gaze Repel → Permissions; if you disable eye tracking in PICO system settings, the game automatically falls back to controller ray or keyboard with all features intact. (Sources: `app/src/main/AndroidManifest.xml` (full file); merged manifest; `docs/SPEC.md` §12; `PRIVACY.md` lines 18-24.)

## 5. Third-party components and data recipients

- **PICO Spatial SDK 6.3.4** (coordinates `com.pico.spatial:bom:6.3.4` with the `core`, `foundation`, `ui.platform`, `ui.foundation`, `ui.design`, `ui.sense` and `ui.tracking` modules): the PICO platform spatial UI/input runtime, resolved from the public Maven repository at build time. It provides spatial windows, Compose spatial controls and hover/click input mapping. The app does not send your data to `{{发行主体}}` or any third party through this SDK; the SDK and PICO system runtime's own data handling is governed by the PICO developer agreement and the PICO privacy policy (to be verified: add the PICO privacy policy URL and eye-data wording before finalization).
- **AndroidX** (core-ktx 1.13.0, appcompat 1.6.1, annotation 1.7.0) and the Kotlin 2.1.20 standard library: base compatibility and language runtime; they collect no data.
- **Audio and fonts:** all sound effects are CC0 1.0 public-domain assets bundled with the app and never fetched at runtime; sources and licenses are registered in the repository's `ASSET_CREDITS.md`. The bundled Noto Sans SC font is licensed under SIL OFL 1.1 (`README.md` line 111).
- The app integrates no analytics, advertising, crash-reporting, account, push or hot-fix SDK. Apart from images you actively save to the system Gallery and content you later share yourself through other apps, there is no data recipient.

(Sources: `gradle/libs.versions.toml`; `app/build.gradle.kts` lines 86-96; `ASSET_CREDITS.md`; `README.md` lines 105-111; `PRIVACY.md` lines 26-30.)

## 6. Your rights and data deletion

1. **Access:** leaderboard, achievements and totals are visible in the in-app "Leaderboard & Achievements" Hall window; preferences in the settings panel; share images in the system Gallery folder `Pictures/GazeRepel`.
2. **Delete local data:** use system Settings → Apps → Gaze Repel → Clear storage / Clear data to remove `leaderboard.json` and `profile.json` under `filesDir/gazerepel/` and the SharedPreferences; uninstalling removes all app-private data. Delete saved share images yourself from the Gallery or file manager.
3. **Withdraw consent:** the app requests no runtime sensitive permissions, so there is no in-app consent to withdraw; disabling eye/hand tracking in PICO system settings leaves the controller and keyboard paths fully functional.
4. **Accounts and cancellation:** there is no account registration or login and no account data; no cancellation procedure applies. Uninstalling removes all local game records.
5. **Personalized recommendations and advertising:** none — no profiling, no ads, and no opt-out toggle is required.
6. **Contact and complaints:** email `{{联系邮箱}}` or contact the operator `{{发行主体}}`; you may also use the public repository Issues at <https://github.com/Boulea7/gaze-repel-xr/issues> (the in-app privacy summary under Settings points to the same channel; the public repository contains no personal information about you).

(Sources: `PRIVACY.md` lines 32-50; `i18n/GazeCopy.kt` lines 318-331; `ui/settings/SettingsPanel.kt` lines 249-336.)

## 7. Children

Gaze Repel is a casual single-player offline game with no accounts, social chat, public UGC, payments or in-app purchases, and it does not knowingly collect personal information from children. If you are a minor, use the app with a guardian's guidance. If a guardian believes we have processed a child's personal information without valid consent, contact `{{联系邮箱}}` (`{{发行主体}}`) for deletion. Real-name verification and anti-addiction requirements for games on the PICO store apply per PICO platform rules and regulatory requirements (to be confirmed in writing with PICO support before submission regarding software copyright / app filing / game license / real-name rules for individual developers in the China channel; see the kanban repository's `docs/compliance/README.md` §2.7 and §2.9).

## 8. Policy changes

We may update this policy as features change. New versions will be published at `{{隐私政策网址}}` with an updated date; material changes to purposes, methods or scope will be reflected in the in-app privacy summary under Settings → About & asset credits → Privacy policy. The hosted full policy prevails over the in-app summary.

---

## 事实来源清单（核查依据；定稿托管时可删除本节及正文中的来源标注）

本地只读核查仓库：`/Users/ln/Developer/Personal/gaze-repel-xr`（核查日 2026-12-04）。

1. `README.md` — 玩法与三条输入路径、挑战码、每日挑战、本地数据与隐私、素材许可、提交状态（第 1–5、12–21、101–111、133–137 行）。
2. `PRIVACY.md` — 仓库自带简体中文隐私政策与英文摘要（标注更新日期 2026-12-04）。
3. `vibelab.yaml` — 应用名、`category: game`、SDK `com.pico.spatial:bom:6.3.4`、`build.features` 仅声明 `controller_support`（`eye_tracking` 按注释待真机验证后加）。
4. `docs/SPEC.md` — §6 技术架构与权限口径（第 89–90 行）、§12 权限隐私与合规（第 171–181 行）、§13 首版明确不做项（第 183–191 行）、§15 真机验收待办（第 251、265 行）。
5. `app/src/main/AndroidManifest.xml` — 源 Manifest 零 `<uses-permission>`；`EYE_TRACKING` 仅存于注释（第 9–10 行）；`android:allowBackup="false"`（第 14 行）；`headtracking` uses-feature `required="false"`（第 4–7 行）；Planar 窗口 `style=1`（第 46–52 行）。
6. `app/build/intermediates/merged_manifests/debug/processDebugManifest/AndroidManifest.xml` 与 release 合并清单 — 合并后仅 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` 一个 uses-permission；`EYE_TRACKING` 仅出现在继承的注释中。
7. `app/src/main/kotlin/io/github/boulea7/gazerepel/ui/game/BlobHitLayer.kt` — 命中盒 hover/click 实现、gaze/ray→hover 映射注释、hover 事件写入引擎目标。
8. `app/src/main/kotlin/io/github/boulea7/gazerepel/core/ChallengeCode.kt` — `GR-XXXX-XXXX` 的 40-bit 布局、32 字符字母表、6-bit 校验和、纯本地容错编解码。
9. `app/src/main/kotlin/io/github/boulea7/gazerepel/core/DailyChallenge.kt` 与 `core/Dates.kt` — 日期种子派生与 `yyyy-MM-dd` 格式。
10. `app/src/main/kotlin/io/github/boulea7/gazerepel/data/ShareCardRenderer.kt` — 1080×1350 分享卡的全部文字与数据字段。
11. `app/src/main/kotlin/io/github/boulea7/gazerepel/data/MediaStoreSaver.kt` — `Pictures/GazeRepel`、MediaStore 写入与失败清理。
12. `app/src/main/kotlin/io/github/boulea7/gazerepel/data/SettingsStore.kt` — SharedPreferences 名 `gazerepel_settings` 与全部键。
13. `app/src/main/kotlin/io/github/boulea7/gazerepel/core/GameRepository.kt`、`core/Models.kt`、`core/JsonFileStore.kt` — 两个 JSON 的字段、Top10 / 全局 100 裁剪、原子写与坏档隔离。
14. `app/src/main/kotlin/io/github/boulea7/gazerepel/i18n/GazeCopy.kt`（第 318–348、477–495 行）与 `app/src/main/kotlin/io/github/boulea7/gazerepel/ui/settings/SettingsPanel.kt`（第 66、249–336 行）— 应用内隐私简版中英文案与入口。
15. `gradle/libs.versions.toml`、`app/build.gradle.kts` — 版本目录与实际 `implementation` 依赖；无网络 / 统计 / 广告 / 崩溃 SDK；`minSdk 32`、`targetSdk 35`、`applicationId io.github.boulea7.gazerepel`、versionName `0.1.0`。
16. 公开网页：PICO 开发者平台《视线追踪 / Eye tracking》<https://developer-cn.picoxr.com/document/spatial-sdk/eye-tracking/>（2026-12-04 抓取正文，载明 `EYE_TRACKING` 运行时权限、用户明确授权后才可访问视线位置与方向、仅 Full Space 可获取、`EyeTrackingProvider` 用法）。
17. 看板仓库内既有平台核查：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md` §2.4（PICO 权限与隐私要求、CN/EN 隐私 URL 分渠道、中国大陆隐私政策必备项）与 `docs/compliance/gazedrop.md` 第 3 节（同类中英隐私政策体例参考）。

## 待核 / 定稿前必须处理

- `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 与生效日期待用户填写；运营主体须与 PICO 开发者组织认证主体逐字一致；中国大陆渠道需简体中文且可稳定访问的政策 URL，非中国大陆渠道需英文 URL（依据来源 17）。
- PICO Spatial SDK 6.3.4 与 PICO 系统对视线 / hover 输入数据的隐私条款原文本次未抓取，定稿前应补充 PICO 隐私政策链接并核对表述。
- 眼动注视链路、MediaStore 相册写入与 30 分钟稳定性尚待在 PICO Space Pro 真机验收（`README.md`「提交状态」、`docs/SPEC.md` §15）；本政策关于运行时行为的结论基于 2026-12-04 的代码与构建清单静态核查，未做真机运行验证。
- 中国区游戏类应用的软件版权 / 应用备案 / 游戏版号 / 实名防沉迷对个人开发者的适用口径，需以 PICO 工单或主管部门书面口径为准。
- 若后续版本加入联网、账号、UGC、第三方分享 SDK 或直接眼动原始数据 API（即按 Manifest 注释启用 EYE_TRACKING），本政策必须同步重写，并在功能触发时按 PICO 要求动态申请权限、取得单独同意。
