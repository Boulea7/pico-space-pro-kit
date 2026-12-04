# TraceSpace 临摹台（TraceSpace XR）隐私政策草稿（中英双语 · 证据版）

- 文档用途：PICO Vibe Lab / PICO Space Program 上架用隐私政策草稿，归入看板 `docs/store-kit/privacy/` 系列；中文在前，English 在后。
- 草稿日期：2026-12-04；对应应用版本 versionName `0.1.0`、versionCode 1（来源：`~/Developer/Personal/tracespace-xr/app/build.gradle.kts`；`~/Developer/Personal/tracespace-xr/vibelab.yaml` 第 70–71 行）。
- 适用产品：临摹台 TraceSpace，Android 包名 `io.github.boulea7.tracespace`，面向 PICO Space Pro 的离线 MR 空间临摹 / 墙绘起型投影应用（来源：`~/Developer/Personal/tracespace-xr/README.md` 第 3–7 行）。
- 事实基线：关键结论均来自本机项目文件或已访问的公开网页，行内标注「来源：…」，文末附来源台账；无法证实者标「待核」，不编造功能、数字或政策。
- 待替换占位符：`{{发行主体}}`（须与 PICO 开发者账号认证主体一致）、`{{联系邮箱}}`、`{{隐私政策网址}}`（正式托管 URL）。
- 内容边界：本稿不含真实姓名、手机号、住址、邮箱、IP 地址、设备序列号、令牌或公司内部信息；不引用任何第三方游戏 / 影视 IP 的名称、角色或美术。

> 平台要求背景：PICO 控制台「隐私政策」页签要求分别填写中国大陆渠道的中文隐私政策 URL 与非中国大陆渠道的英文隐私政策 URL，且隐私政策主体须与开发者认证主体一致（来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/wordspace.md` 第 24–29 行，引 PICO 官方文档《编辑应用信息-隐私政策》，该核查材料标注 [已核]）。

---

# 第一部分　简体中文（政策文案草稿）

## 1. 政策要点（摘要）

1. TraceSpace 完全离线运行：不申请 `INTERNET` 权限，无账号系统，不集成分析、崩溃上报或广告 SDK；主要流程在飞行模式下可用（来源：`~/Developer/Personal/tracespace-xr/README.md`「隐私」节第 86–88 行；`~/Developer/Personal/tracespace-xr/PRIVACY.md` 第 19–28 行；`app/src/main/AndroidManifest.xml`）。
2. 我们不申请相机（`CAMERA`）、麦克风、存储全量访问或位置权限；应用自身代码不调用相机 API。彩色透视由 PICO 系统 VST 合成，TraceSpace 不读取相机帧（来源：`AndroidManifest.xml` 第 9–15 行权限注释与 `<uses-permission>`；2026-12-04 对 `app/src/main/kotlin` 全量检索 `android.hardware.camera`、`CameraManager`、`CameraDevice`、`ImageReader`、`READ_MEDIA` 均无命中）。
3. 你导入的参考图片仅复制到本设备应用私有目录保存，不上传任何服务器；APK 未声明 `INTERNET`，应用进程在 Android 框架层无法发起网络连接；应用源码中也没有任何网络 API 调用（来源：`app/src/main/kotlin/io/github/boulea7/tracespace/data/ReferenceImporter.kt` 第 22–66 行；release 合并 Manifest `app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml` 仅含两项权限；对 `app/src/main/kotlin` 检索 `HttpURLConnection`、`OkHttpClient`、`java.net.Socket` 等无命中）。
4. 平面识别与头部姿态等空间数据仅在设备本地、标定会话期间处理，用于三点标定、取点新鲜度校验与锚点恢复；不写入网络、不离开头显、不与第三方共享（来源：`~/Developer/Personal/tracespace-xr/docs/RUNTIME_WIRING.md` 第 11–12、47–51 行；`PRIVACY.md` 第 44–54 行；应用内隐私文案 `app/src/main/kotlin/io/github/boulea7/tracespace/i18n/TraceCopy.kt` 第 677 行）。
5. 你可在应用内删除导入参考图、在系统设置撤销空间数据权限，或卸载应用清除全部数据；Manifest 设置 `android:allowBackup="false"`，不参与系统备份（来源：`AndroidManifest.xml` 第 18 行；`PRIVACY.md` 第 39–42、69–70 行）。
6. 运营主体与联系方式：{{发行主体}}；联系邮箱 {{联系邮箱}}；本政策正式网址 {{隐私政策网址}}（均为待替换占位符）。

## 2. 发行主体与适用范围

- 本政策由 {{发行主体}} 制定，适用于 TraceSpace 临摹台（包名 `io.github.boulea7.tracespace`，版本 0.1.0）及其应用内隐私页：设置 → 关于 → 隐私政策（来源：`app/src/main/kotlin/io/github/boulea7/tracespace/ui/desk/PrivacyScreen.kt` 第 28–34 行；`README.md` 第 80、88 行）。
- 本政策覆盖你通过系统相册 / SAF 文件选择器（含 U 盘与文档提供方）、系统分享面板（`ACTION_SEND` / `ACTION_VIEW`，`image/*`）或 GazeDrop 收件目录入口向本应用提供图片的全部场景（来源：`AndroidManifest.xml` 第 53–62 行 intent-filter；`app/src/main/kotlin/io/github/boulea7/tracespace/platform/LaunchActivity.kt` 第 43–48、153–170、257–260 行）。
- 本应用无注册 / 登录、无服务器账户；我们不收集你的姓名、手机号、邮箱或设备标识符。若你通过公开代码仓库的 Issue 与我们联系，该平台的数据处理适用其自身条款；请勿在 Issue 中粘贴密码、令牌或其他敏感信息（来源：`PRIVACY.md` 第 72–75 行；`vibelab.yaml` 第 74 行注释：`contact_email` 故意不填，公开仓与商店问卷通过 GitHub Issues 联系）。
- 本政策不覆盖 PICO 平台、Android 系统或其他第三方应用的隐私实践；PICO 平台侧规则见第 8 节。

## 3. 相机与彩色透视（重点说明）

- TraceSpace **不声明、不申请 `android.permission.CAMERA`**，Manifest 中没有任何相机权限；Manifest 注释明确写明「No camera, microphone, storage-wide, location or INTERNET permission is declared: the color passthrough is composited by the system VST and the app never reads camera frames」（来源：`~/Developer/Personal/tracespace-xr/app/src/main/AndroidManifest.xml` 第 9–15 行）。
- 应用源码中不存在相机采集 API 调用：2026-12-04 对 `app/src/main/kotlin` 全量检索 `android.hardware.camera`、`CameraManager`、`CameraDevice`、`CameraCaptureSession`、`ImageReader` 均无命中；图片解码仅使用 `android.graphics.BitmapFactory` 读取你主动选择的图片文件（来源：`app/src/main/kotlin/io/github/boulea7/tracespace/data/ReferenceImporter.kt` 第 4–6、69–79 行）。
- 在 MR 舞台中，你看到的彩色现实画面是 PICO 系统的视频透视（VST）能力合成的；TraceSpace 只在透视画面之上叠加半透明参考图层、标定角点与 HUD。应用通过 PICO Spatial SDK 的平面跟踪 / 头姿接口获得的是平面几何与头部位姿数据，不是相机图像帧（来源：`README.md` 第 7 行「相机 / 透视只用 PICO 公开 API（透视由系统 VST 合成）」；`docs/RUNTIME_WIRING.md` 第 11–12 行）。
- 边界说明（待核）：PICO 系统服务与 Spatial SDK 在设备端实现透视与空间跟踪时如何使用相机数据、是否产生任何平台侧数据，适用 PICO 官方隐私政策（中文页 <https://www.picoxr.com/cn/legal/privacy-policy>、全球页 <https://www.picoxr.com/legal/privacy-policy>；两个 URL 于 2026-12-04 经 `curl -L` 实测返回 HTTP 200，但页面正文为脚本渲染，本次未逐字核对其相机 / 空间数据条款，提审前应由发行方在浏览器中核对并在本政策第 8 节补充引用）。TraceSpace 自身不通过 SDK 发送你的图片或标定数据（来源：`PRIVACY.md` 第 58–60 行）。
- 硬件特性声明 `android.hardware.vr.headtracking` 设为 `android:required="false"`，表示头追硬件为可选特性而非权限申请（来源：`AndroidManifest.xml` 第 5–8 行）。

## 4. 你导入的参考图片（重点说明）

### 4.1 图片从哪里来

- **内置线稿**：应用随包内置 16 张程序化原创线稿（Apache-2.0 许可），不涉及你的个人图片（来源：`README.md` 第 3 行；`THIRD_PARTY_NOTICES.md` 第 5 行；`core/Library.kt` 权威目录，见 `README.md` 第 57 行）。
- **SAF 文件选择器**：你通过系统文件选择器（`Intent.ACTION_OPEN_DOCUMENT`，`image/*`）选择图片，可浏览相册、U 盘与文档提供方；GazeDrop 入口只是把选择器初始位置定位到 `Download/GazeDrop`，仍由你在系统选择器中确认（来源：`platform/LaunchActivity.kt` 第 153–170、259–260 行；`vibelab.yaml` 第 40 行）。
- **系统分享 / 打开**：其他应用（相册、文件管理器、GazeDrop 等）可通过 `ACTION_SEND` 或 `ACTION_VIEW` 把 `image/*` 图片发给 TraceSpace；Activity 接收后复制进私有图库（来源：`AndroidManifest.xml` 第 53–62 行；`platform/LaunchActivity.kt` 第 48–49 行）。

### 4.2 图片如何保存、保存在哪里

- 对每个导入的图片，应用通过 `ContentResolver.openInputStream` 读取内容字节，**复制到应用私有目录** `files/tracespace/references/<id>.<扩展名>`（id 为 `imp-` 加随机 UUID 前缀），并生成长边 ≤320 px 的 PNG 缩略图到 `files/tracespace/cache/thumb/<id>.png`（来源：`data/ReferenceImporter.kt` 第 52–60、118–158、202–204 行；存储根目录定义于 `data/TraceAppContainer.kt` 第 26 行 `File(appContext.filesDir, "tracespace")`）。
- 导入时会做边界读取与长边 ≤2048 px 采样解码校验；损坏、截断或不可解码的图片在入库前即判失败并清理半成品副本，不会替换当前参考图（来源：`ReferenceImporter.kt` 第 68–83、99–116 行；`README.md` 第 34 行）。
- 自持副本的目的：来源 URI 失效、U 盘移除或 GazeDrop 目录被清理后，图库中的参考图仍可使用；这意味着副本只存在于本设备应用私有存储中（来源：`ReferenceImporter.kt` 第 22–27 行注释；`PRIVACY.md` 第 34–36 行）。
- **这些图片不离开设备**：应用没有 `INTERNET` 权限、没有任何网络上传代码或第三方图片 / 分析 SDK（来源同第 1 节第 3 条）。
- 校准页 PNG（A4 100 mm 校准格，300 dpi 本地渲染）写入 `files/tracespace/cache/calibration/sheet.png`，仅在你点击分享时通过 AndroidX `FileProvider`（authority `io.github.boulea7.tracespace.fileprovider`，`exported="false"`、`grantUriPermissions="true"`）以 `content://` URI 交给系统分享面板；是否分享、分享给哪个应用完全由你决定（来源：`AndroidManifest.xml` 第 87–95 行；`res/xml/tracespace_file_paths.xml`；`data/TraceAppContainer.kt` 第 98 行；`README.md` 第 31 行）。

### 4.3 图片的删除

- 你在图库中删除自己导入的参考图时，应用同时删除私有副本 `references/<id>.*` 与缩略图 `cache/thumb/<id>.png`，并删除该参考对应的标定档案；**不会删除设备上的原始文件**（来源：`data/TraceAppContainer.kt` 第 88–90 行；`state/TraceSessionController.kt` 第 223–227 行（删除参考时联动 `deleteProfile` 清除标定档案）；`PRIVACY.md` 第 39–40 行；`README.md` 第 56 行 Store 门面删除规则）。
- 卸载应用会清除 `files/tracespace/` 下全部数据；`android:allowBackup="false"` 使这些数据不进入 Android 备份（来源：`AndroidManifest.xml` 第 18 行）。

## 5. 平面与头部追踪数据是否离开设备（重点说明）

- 应用唯一的运行时权限 `com.picovr.permission.SPATIAL_DATA` 支撑两类本机空间数据：① PICO PlaneTracking 订阅返回的平面锚点（`PlaneAnchor`）、锚点变换 basis 与索引三角形网格；② `HMDTrackingProvider` 以约 50 ms 周期回调的头部姿态（位置 / 旋转）（来源：`docs/RUNTIME_WIRING.md` 第 11–12 行；移植实现见 `app/src/main/kotlin/io/github/boulea7/tracespace/spatial/stage/TraceStageTracker.kt` 等，文件头注明 Adapted from pico-space-pro-kit examples/tracing-table (MIT)，登记于 `THIRD_PARTY_NOTICES.md` 第 43–58 行）。
- 这些数据的用途严格限定于：三点标定取点（头部 8 m 射线与平面三角形求交）、取点姿态 300 ms 新鲜度校验、标定矩形几何计算、表面移动超过 1 mm / 三点脱离平面 / 姿态超时（10 s 宽限）的失效判定，以及标定档案的跨会话恢复（来源：`docs/RUNTIME_WIRING.md` 第 23–51 行；`README.md` 第 49、60 行冻结常量）。
- **去向结论：不离开设备。** 跟踪循环在应用进程内运行，空间样本只用于实时计算与内存状态；标定完成后把锚点 basis 四向量、三点的锚点局部坐标、框尺寸与调整参数序列化为 `profiles.json` 写入应用私有目录 `files/tracespace/`（原子 tmp→fsync→rename + `.bak` 轮转），供下次启动恢复；该文件同样不经过网络（来源：`docs/RUNTIME_WIRING.md` 第 47–51 行；`README.md` 第 56 行 `Store.kt`；`PRIVACY.md` 第 37–38、46–52 行）。
- 结构保障：APK 未声明 `INTERNET` 权限，Android 框架不允许应用进程建立网络连接；源码中无任何网络客户端调用；release 合并 Manifest 的全部 `<uses-permission>` 仅两项（见第 6 节）（来源：`app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml`，2026-12-04 核查）。
- 拒绝或撤销该权限时：图库浏览、内置线稿、SAF / 分享导入、缩略图、校准页渲染与分享、设置与练习统计等非 MR 功能全部可用；仅「开始标定 / 进入 MR 舞台」不可用，应用弹出系统权限请求或显示「空间数据权限已关闭，请退出后重新授权」引导，不提供手动坐标假标定（来源：`docs/RUNTIME_WIRING.md` 第 55–56 行；`app/src/main/kotlin/io/github/boulea7/tracespace/ui/TraceActions.kt` 第 83 行；`platform/LaunchActivity.kt` 第 115–125 行）。
- 待核：PICO 系统侧空间服务对 `SPATIAL_DATA` 的数据处理口径以 PICO 官方隐私政策与权限说明为准（URL 见第 3 节）；本政策描述的是 TraceSpace 应用自身对该数据的处理。

## 6. 权限逐项用途清单

| 权限 / 声明 | 类型 | 是否申请 | 逐项用途 | 来源 |
| --- | --- | --- | --- | --- |
| `com.picovr.permission.SPATIAL_DATA` | PICO 运行时权限（应用经系统权限弹窗请求，见 `LaunchActivity.kt` 第 115–125 行） | 是，唯一业务权限 | 本机平面 / 网格识别、头部姿态获取，用于三点标定、新鲜度校验、失效判定与锚点恢复；不用于读取相机帧 | `AndroidManifest.xml` 第 14 行；`LaunchActivity.kt` 第 115–125、258 行 |
| `io.github.boulea7.tracespace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | AndroidX / AGP 自动生成的签名级权限 | 合并 Manifest 自动加入，非业务申请 | 供 AndroidX 组件内部动态广播接收使用，应用自身不据此收集数据 | release 合并 Manifest（2026-12-04 核查）；`PRIVACY.md` 第 26–28 行 |
| `android.hardware.vr.headtracking`（`required="false"`） | `<uses-feature>` 硬件特性声明，不是权限 | 声明 | 表明应用可利用头追硬件；设备不支持时仍可安装，跟踪不可用走降级提示 | `AndroidManifest.xml` 第 5–8 行 |
| `android.permission.INTERNET` | 网络权限 | **未声明** | 无；应用完全离线，无网络请求 | `AndroidManifest.xml` 全文；合并 Manifest |
| `android.permission.CAMERA` | 相机权限 | **未声明** | 无；透视由 PICO 系统 VST 合成，应用不读相机帧 | `AndroidManifest.xml` 第 9–15 行注释；源码检索无相机 API |
| `android.permission.RECORD_AUDIO` | 麦克风权限 | **未声明** | 无；反馈音为本地合成 / SDK 系统音效，不录音 | `AndroidManifest.xml`；`THIRD_PARTY_NOTICES.md` 第 74–81 行 |
| `android.permission.READ_EXTERNAL_STORAGE` / `READ_MEDIA_IMAGES` 等存储权限 | 存储权限 | **未声明** | 无全量存储访问；图片经 SAF / 分享的 content URI 按需读取，或由 GazeDrop 选择器定位 | `AndroidManifest.xml`；`LaunchActivity.kt` 第 157–170 行 |
| `android.permission.ACCESS_FINE_LOCATION` 等位置权限 | 位置权限 | **未声明** | 无定位功能 | `AndroidManifest.xml` |

- 组件层面：`LaunchActivity` 导出（`exported="true"`）并带 MAIN/LAUNCHER 与 `image/*` 的 SEND/VIEW intent-filter，用于启动与接收图片；`FileProvider` `exported="false"`，仅对单次分享授予 URI 读权限（来源：`AndroidManifest.xml` 第 40–62、87–95 行）。

## 7. 本机数据清单（存储于应用私有目录 `files/tracespace/`）

| 数据 | 文件 / 位置 | 内容 | 是否含个人图片 | 来源 |
| --- | --- | --- | --- | --- |
| 参考图私有副本 | `references/<id>.<png/jpg/webp/gif>` | 你导入的图片字节副本 | 是（你主动选择的图片） | `ReferenceImporter.kt` 第 57–59 行 |
| 缩略图 | `cache/thumb/<id>.png` | 长边 ≤320 px 缩略图 | 是（派生自导入图） | `ReferenceImporter.kt` 第 60、124–150 行 |
| 校准页 | `cache/calibration/sheet.png` | 本地渲染的 A4 校准格 PNG | 否（程序生成） | `TraceAppContainer.kt` 第 98 行；`res/xml/tracespace_file_paths.xml` |
| 图库索引 | `library.json`（经 `TraceStore`） | 参考条目 id、显示名、来源渠道、尺寸、时间、存储相对路径 | 含你导入图片的显示名（来自系统选择器，可能是原文件名） | `README.md` 第 56 行；`ReferenceItem` 模型见 `CoreModel.kt` |
| 设置 | `settings.json` | 语言、透明度 / 颜色 / 增强等默认与偏好、反馈开关 | 否 | `README.md` 第 56 行 |
| 标定档案 | `profiles.json`（含 `.bak` 与 `.corrupt-*` 隔离） | 锚点 UUID、basis 四向量、三点局部坐标、框尺寸、调整参数、时间戳与失效标记 | 否（几何数据，不含图像） | `docs/RUNTIME_WIRING.md` 第 49–51 行；`README.md` 第 56 行 |
| 练习记录 | `practice.json` | 暂停感知练习计时、跨天日历与统计（今日 / 近 7 天 / 连续天数） | 否 | `README.md` 第 53、56 行 |

- 存储机制：`JsonFileStore` 采用 `*.tmp` → fsync → 原子 rename、`.bak` 轮转、主→备→默认恢复与 `*.corrupt-<时间戳>` 隔离；全部位于应用私有目录，其他应用在非 root 设备上无法访问（来源：`README.md` 第 56 行）。
- 备份：`android:allowBackup="false"`，上述数据不随 Android 云备份 / 设备迁移导出（来源：`AndroidManifest.xml` 第 18 行）。

## 8. 第三方组件、许可与数据行为

- **PICO Spatial SDK 6.3.4**（Maven 坐标 `com.pico.spatial:*`，BOM `6.3.4`）是运行时平台能力，提供窗口容器、Stage / 沉浸式 MR、PlaneTracking、HMD 头姿、Spatial Compose 设计组件与系统音效；它是 PICO 专有许可的平台 SDK，仓库不提交 SDK 二进制，构建时从配置的 PICO 制品镜像拉取，适用 PICO 许可与设备条款（来源：`~/Developer/Personal/tracespace-xr/THIRD_PARTY_NOTICES.md` 第 101–109 行；`vibelab.yaml` 第 111 行；`app/build.gradle.kts` dependencies）。
- TraceSpace 不通过该 SDK 发送你的图片或标定数据；但 SDK / PICO 系统服务自身的网络与数据行为以 PICO 官方隐私政策为准：<https://www.picoxr.com/cn/legal/privacy-policy>（中国大陆）、<https://www.picoxr.com/legal/privacy-policy>（全球；2026-12-04 实测两 URL 均返回 HTTP 200，正文条款待发行方核对）（来源：`PRIVACY.md` 第 58–60 行）。
- **MIT 参考内核**：标定数学 / 跟踪闭环语义对齐同作者公开套件 `pico-space-pro-kit` 的 `examples/tracing-table` 与 `examples/spatial-measure`，上游快照 commit `564f960658dfb8496219bfaf56e196412d5e2b40`，以 MIT License 原样快照于 `third_party/tracing-kernel/`（不参与 Gradle 编译）；其中跟踪 / 几何 / 准星 / 场景 / 位图语义已按原算法移植进 `app` 源码集，移植文件头均带 Adapted 声明（来源：`THIRD_PARTY_NOTICES.md` 第 9–64 行；`docs/RUNTIME_WIRING.md` 第 5、102 行）。MIT 许可全文见 `third_party/tracing-kernel/LICENSE-MIT`。
- **应用自身许可**：产品代码与 16 张内置原创线稿以 Apache License 2.0 发布（根 `LICENSE`）；界面图标为自绘 Compose 矢量，启动器 / 海报 / 详情图由仓库脚本用 Pillow 离线生成，均随产品代码 Apache-2.0 发布（来源：`LICENSE`；`THIRD_PARTY_NOTICES.md` 第 1–5、83–99 行）。
- **字体与音频**：`tools/fonts/NotoSansSC-VF.ttf` 为 SIL OFL 1.1 的 Noto Sans SC，仅用于开发期海报 / 图标生成脚本，**不打包进 APK**；提交反馈音 `app/src/main/assets/audio/spatial_commit_cue.wav` 由项目脚本代码合成并以 CC0-1.0 贡献；另调用 PICO SDK 自带系统音效（属 SDK 运行时能力，适用其 EULA，不随仓分发音频文件）（来源：`THIRD_PARTY_NOTICES.md` 第 66–81 行；`ASSET_CREDITS.md`）。
- **构建 / 测试依赖**：AndroidX（core-ktx、appcompat 等）、Kotlin 2.1.20、Android Gradle Plugin 8.13.2、JUnit 4.13.2、org.json、Robolectric / Roborazzi 等仅在开发与构建 / 测试期使用，不随应用收集任何数据；许可为 Apache-2.0 / MIT / EPL 等宽松许可，详见各依赖上游（来源：`app/build.gradle.kts` dependencies；`THIRD_PARTY_NOTICES.md` 第 107–109 行；`README.md` 第 5 行）。
- **无第三方数据 SDK**：依赖清单中没有分析、崩溃上报、推送、广告、统计或热修复 SDK（来源：`app/build.gradle.kts` 依赖块全文；2026-12-04 核查）。

## 9. 你的权利与数据控制

- 访问与删除：你的图片与数据全部在本设备私有目录，应用内图库可删除任意自导入参考（连带缩略图与标定档案）；设置与练习记录可通过卸载应用一次性清除（来源：第 4.3、7 节；`PRIVACY.md` 第 69–70 行）。
- 权限撤回：可在 PICO 系统设置 → 应用权限中撤销「空间数据」权限；撤销后 MR 标定不可用，其余功能不受影响，重新授权后可继续（来源：`docs/RUNTIME_WIRING.md` 第 55 行）。
- 卸载：卸载 TraceSpace 即删除全部应用私有数据；因 `allowBackup=false`，无云端备份残留（来源：`AndroidManifest.xml` 第 18 行）。
- 我们没有服务器端持有你的数据，因此不存在向我们申请查询 / 更正 / 删除服务器数据的路径；如对本政策有疑问或投诉，按第 11 节联系。

## 10. 未成年人

- 本应用为教育 / 创作工具，不设账号、不收集年龄或身份信息、不含社交与 UGC 发布功能；内置线稿与导入图片均在本机处理。若你是未成年人，请在监护人指导下使用设备与导入图片；本政策不针对未成年人设定额外的数据收集（来源：`vibelab.yaml` 第 48 行分类标签 `vibelab_server_vibe_app_tag_education`；`README.md` 第 3 行定位）。

## 11. 政策更新与联系方式

- 本政策可能随功能变化更新；更新后的版本将在 {{隐私政策网址}} 发布，并同步应用内「设置 → 关于 → 隐私政策」页面（来源：应用内隐私页路由见 `ui/desk/PrivacyScreen.kt`；仓库现行双语政策 `~/Developer/Personal/tracespace-xr/PRIVACY.md`）。
- 运营主体：{{发行主体}}（提审前须填写为 PICO 开发者账号认证的主体全称，并与商店隐私政策 URL 页面主体一致）。
- 联系邮箱：{{联系邮箱}}（提审前填写可收信的隐私联系邮箱）。
- 现阶段项目公开联系渠道为代码仓库 Issue：<https://github.com/Boulea7/tracespace-xr/issues>（仓库地址来自 `vibelab.yaml` 第 79 行 `repo_url`；`vibelab.yaml` 第 74 行注明 contact_email 故意不填、通过 GitHub Issues 联系）。若商店表单要求邮箱，应以 {{联系邮箱}} 替换或补充。

## 12. 提审前待核 / 待办清单（草稿状态）

1. 替换全部占位符：{{发行主体}}、{{联系邮箱}}、{{隐私政策网址}}；中文 URL 填 PICO 中国控制台、英文 URL 填全球控制台（来源：`docs/compliance/wordspace.md` 第 24–29 行引 PICO《编辑应用信息-隐私政策》）。
2. 发行方在浏览器逐字核对 PICO 官方隐私政策中相机 / 空间数据 / SDK 条款（第 3、8 节标注「待核」处），并决定是否在本政策中增加 PICO 数据处理摘要链接。
3. 参赛冻结前用最终 release 签名包复核合并 Manifest 权限与依赖树（当前事实基于 2026-12-04 本地代码与未签名 release 构建产物；`README.md` 第 37–38 行记载 MR Stage 真机验收尚未完成；公开仓库已于 2026-12-04 推送并实测可访问，见来源台账，但冻结提交的完整 40 位 SHA 仍需按 `vibelab.yaml` 第 16–18 行锁定）。
4. 本稿为 store-kit 看板证据版草稿；正式上架文案应与 `~/Developer/Personal/tracespace-xr/PRIVACY.md` 及应用内 `PrivacyScreen` / `TraceCopy.privacyBody` 保持一致，任何功能增删后同步修订。

---

# Part 2　English (Draft Policy Text)

> Evidence-annotated bilingual draft for the PICO Vibe Lab / PICO Space Program store kit. Chinese text above is the primary draft; this English part is its full translation. Placeholders `{{Operator Entity}}` / `{{Contact Email}}` / `{{Privacy Policy URL}}` must be replaced before submission. Sources cited inline are local project files under `~/Developer/Personal/tracespace-xr/` unless a URL is given; the source ledger is at the end of this document.

## 1. Summary

1. TraceSpace runs fully offline: it does not declare the `INTERNET` permission, has no account system, and integrates no analytics, crash-reporting or advertising SDK. The main workflow works in airplane mode (Source: `README.md` Privacy section; `PRIVACY.md` lines 19–28; `app/src/main/AndroidManifest.xml`).
2. We do not request the camera (`CAMERA`), microphone, broad storage or location permission, and the app's own code calls no camera APIs. The color passthrough is composited by the PICO system VST; TraceSpace never reads camera frames (Source: `AndroidManifest.xml` lines 9–15; a 2026-12-04 full-tree search of `app/src/main/kotlin` for `android.hardware.camera`, `CameraManager`, `CameraDevice`, `ImageReader` and `READ_MEDIA` returned no matches).
3. Reference images you import are copied only into the app-private storage on this device and are never uploaded. The APK declares no `INTERNET` permission, so the app process cannot open network connections at the Android framework level; the source contains no networking client calls (Source: `data/ReferenceImporter.kt` lines 22–66; the release merged manifest `app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml` lists only two permissions; searches for `HttpURLConnection`, `OkHttpClient` and `java.net.Socket` in `app/src/main/kotlin` returned no matches).
4. Plane detection and head-pose spatial data are processed on-device only, during calibration sessions, for the 3-point calibration, pose-freshness checks and anchor restore. They are never written to the network, never leave the headset and are never shared with third parties (Source: `docs/RUNTIME_WIRING.md` lines 11–12 and 47–51; `PRIVACY.md` lines 44–54; in-app copy `i18n/TraceCopy.kt` line 677).
5. You can delete imported references in the app, revoke the Spatial Data permission in system settings, or uninstall the app to erase all data. `android:allowBackup="false"` disables system backup (Source: `AndroidManifest.xml` line 18; `PRIVACY.md` lines 39–42 and 69–70).
6. Operator and contact: {{Operator Entity}}; contact email {{Contact Email}}; official policy URL {{Privacy Policy URL}} (placeholders to be filled).

## 2. Operator and Scope

- This policy is issued by {{Operator Entity}} ("we") and applies to TraceSpace (package `io.github.boulea7.tracespace`, version 0.1.0) and its in-app privacy page (Settings → About → Privacy Policy) (Source: `ui/desk/PrivacyScreen.kt` lines 28–34; `README.md` lines 80 and 88).
- It covers images you provide through the system Photos/SAF picker (including USB drives and document providers), the system share sheet (`ACTION_SEND` / `ACTION_VIEW`, `image/*`), and the GazeDrop inbox entry point (Source: `AndroidManifest.xml` lines 53–62; `platform/LaunchActivity.kt` lines 43–48, 153–170 and 257–260).
- The app has no registration or login and no server account. We do not collect your name, phone number, email address or device identifiers. If you contact us through the public repository issue tracker, that platform's own privacy terms apply; please do not paste passwords, tokens or other sensitive information into issues (Source: `PRIVACY.md` lines 72–75; `vibelab.yaml` line 74 note that `contact_email` is intentionally left blank and contact goes through GitHub Issues).
- This policy does not cover the privacy practices of the PICO platform, the Android system or other third-party apps; see Section 8 for the PICO platform terms.

## 3. Camera and Color Passthrough (Key Point)

- TraceSpace does not declare or request `android.permission.CAMERA`; the manifest contains no camera permission. Its comment states: "No camera, microphone, storage-wide, location or INTERNET permission is declared: the color passthrough is composited by the system VST and the app never reads camera frames" (Source: `app/src/main/AndroidManifest.xml` lines 9–15).
- The app source contains no camera capture APIs. Image decoding uses only `android.graphics.BitmapFactory` on the image files you actively choose (Source: `data/ReferenceImporter.kt` lines  4–6 and 69–79).
- In the MR stage, the colored real-world view is the PICO system video-see-through (VST) composite. TraceSpace overlays a semi-transparent reference layer, calibration corner marks and a HUD on top of it. The PICO Spatial SDK plane-tracking and head-pose interfaces deliver plane geometry and head pose, not camera image frames (Source: `README.md` line 7; `docs/RUNTIME_WIRING.md` lines 11–12).
- Boundary note (to be verified): how the PICO system services and the Spatial SDK use camera data to implement passthrough and spatial tracking, and whether any platform-side data is produced, is governed by the PICO official privacy policy: <https://www.picoxr.com/cn/legal/privacy-policy> (Mainland China) and <https://www.picoxr.com/legal/privacy-policy> (Global). Both URLs returned HTTP 200 on 2026-12-04 via `curl -L`; the page body is script-rendered and its camera/spatial clauses were not verbatim reviewed in this draft. The operator should review them in a browser before submission and add a reference in Section 8. TraceSpace itself does not send your images or calibration data through the SDK (Source: `PRIVACY.md` lines 58–60).
- The `android.hardware.vr.headtracking` uses-feature is declared with `android:required="false"`; it is a hardware feature declaration, not a permission request (Source: `AndroidManifest.xml` lines 5–8).

## 4. Reference Images You Import (Key Point)

### 4.1 Where images come from

- **Bundled line art**: 16 original programmatically generated line drawings ship inside the APK under Apache-2.0; they are not your personal images (Source: `README.md` line 3; `THIRD_PARTY_NOTICES.md` line 5; the catalog in `core/Library.kt`, cited at `README.md` line 57).
- **SAF picker**: you choose images through the system document picker (`Intent.ACTION_OPEN_DOCUMENT`, `image/*`), which can browse Photos, USB drives and document providers. The GazeDrop entry only points the picker's initial location at `Download/GazeDrop`; you still confirm the file in the system picker (Source: `platform/LaunchActivity.kt` lines 153–170 and 259–260; `vibelab.yaml` line 40).
- **System share / open**: other apps (gallery, file managers, GazeDrop) can send or view `image/*` content with TraceSpace via `ACTION_SEND` or `ACTION_VIEW`; the Activity copies it into the private library (Source: `AndroidManifest.xml` lines 53–62; `platform/LaunchActivity.kt` lines 48–49).

### 4.2 How and where images are stored

- For each imported image the app reads the content bytes via `ContentResolver.openInputStream` and copies them into the app-private directory `files/tracespace/references/<id>.<extension>` (id is `imp-` plus a random UUID prefix), and writes a PNG thumbnail with long edge at most 320 px to `files/tracespace/cache/thumb/<id>.png` (Source: `data/ReferenceImporter.kt` lines 52–60 and 118–158 and 202–204; root directory defined in `data/TraceAppContainer.kt` line 26 as `File(appContext.filesDir, "tracespace")`).
- Import performs bounds reading and a sampled decode validation at long edge <= 2048 px. Corrupt, truncated or unsupported images fail before entering the library and their half-written copies are cleaned up; the current reference is not replaced (Source: `ReferenceImporter.kt` lines 68–83 and 99–116; `README.md` line 34).
- The private copy exists so the library stays usable after a source URI expires, a USB drive is removed, or the GazeDrop folder is cleaned. The copy lives only in this device's app-private storage (Source: `ReferenceImporter.kt` lines 22–27; `PRIVACY.md` lines 34–36).
- **These images never leave the device**: there is no `INTERNET` permission, no upload code and no third-party image or analytics SDK (Source: Section 1 item 3).
- The A4 calibration sheet PNG (100 mm grid, rendered on-device at 300 dpi) is written to `files/tracespace/cache/calibration/sheet.png` and is shared only when you tap share, via an AndroidX `FileProvider` (authority `io.github.boulea7.tracespace.fileprovider`, `exported="false"`, `grantUriPermissions="true"`) as a `content://` URI to the system share sheet. Whether and with whom to share is entirely your choice (Source: `AndroidManifest.xml` lines 87–95; `res/xml/tracespace_file_paths.xml`; `data/TraceAppContainer.kt` line 98; `README.md` line 31).

### 4.3 Deleting images

- When you delete an imported reference in the library, the app removes both the private copy `references/<id>.*` and the thumbnail `cache/thumb/<id>.png`, together with that reference's calibration profile; the original file on your device is not deleted (Source: `data/TraceAppContainer.kt` lines 88–90; `state/TraceSessionController.kt` lines 223–227 (`deleteProfile` removes the calibration profile when a reference is deleted); `PRIVACY.md` lines 39–40; `README.md` line 56).
- Uninstalling the app erases all data under `files/tracespace/`; `android:allowBackup="false"` excludes it from Android backup (Source: `AndroidManifest.xml` line 18).

## 5. Whether Plane and Head-Tracking Data Leaves the Device (Key Point)

- The only runtime permission, `com.picovr.permission.SPATIAL_DATA`, supports two kinds of on-device spatial data: (a) plane anchors (`PlaneAnchor`), anchor-transform basis vectors and indexed triangle meshes from PICO PlaneTracking subscriptions; and (b) head pose (position/rotation) from `HMDTrackingProvider` callbacks at about 50 ms intervals (Source: `docs/RUNTIME_WIRING.md` lines 11–12; ported implementation under `app/src/main/kotlin/io/github/boulea7/tracespace/spatial/stage/`, with Adapted headers citing the MIT `pico-space-pro-kit examples/tracing-table`, registered in `THIRD_PARTY_NOTICES.md` lines 43–58).
- The data is used strictly for: 3-point calibration picking (head ray cast against plane triangles within 8 m), 300 ms pose-freshness checks, calibration-frame geometry, invalidation when the surface moves more than 1 mm / the three marks leave one plane / pose is stale beyond a 10 s grace window, and cross-session anchor restore (Source: `docs/RUNTIME_WIRING.md` lines 23–51; frozen constants in `README.md` line 49 and `core/Geometry.kt`).
- **Destination: it does not leave the device.** The tracking loop runs inside the app process; samples serve only real-time computation and in-memory state. After calibration, the anchor basis four-vectors, the three marks in anchor-local coordinates, frame dimensions and adjustment parameters are serialized to `profiles.json` in the app-private `files/tracespace/` directory (atomic tmp → fsync → rename with `.bak` rotation) for restore on the next launch; this file also never touches the network (Source: `docs/RUNTIME_WIRING.md` lines 47–51; `README.md` line 56; `PRIVACY.md` lines 37–38 and 46–52).
- Structural guarantee: the APK declares no `INTERNET` permission, so the Android framework denies the app process any network connection; the source has no networking client calls; the release merged manifest contains only the two permissions listed in Section 6 (Source: `app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml`, checked 2026-12-04).
- If the permission is denied or revoked, all non-MR features keep working — the library, bundled line art, SAF/share import, thumbnails, calibration-sheet rendering and sharing, settings and practice stats. Only Start calibration / Enter MR stage is unavailable, with the system permission prompt or an in-app guidance message; the app never offers fake manual-coordinate calibration (Source: `docs/RUNTIME_WIRING.md` lines 55–56; `ui/TraceActions.kt` line 83; `platform/LaunchActivity.kt` lines 115–125).
- To be verified: the PICO system-side handling of `SPATIAL_DATA` is governed by the PICO official privacy policy and permission documentation (URLs in Section 3). This policy describes only TraceSpace's own processing of that data.

## 6. Permission-by-Permission Purpose

| Permission / declaration | Type | Requested? | Purpose | Source |
| --- | --- | --- | --- | --- |
| `com.picovr.permission.SPATIAL_DATA` | PICO runtime permission, requested through the system permission dialog (see `LaunchActivity.kt` lines 115–125) | Yes, the only business permission | On-device plane/mesh detection and head pose for 3-point calibration, freshness checks, invalidation and anchor restore; not used to read camera frames | `AndroidManifest.xml` line 14; `LaunchActivity.kt` lines 115–125 and 258 |
| `io.github.boulea7.tracespace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | Signature-level permission auto-added by AndroidX/AGP | Added in merged manifest, not a business request | Used internally by AndroidX components for dynamic broadcast receivers; the app collects no data through it | Release merged manifest (checked 2026-12-04); `PRIVACY.md` lines 26–28 |
| `android.hardware.vr.headtracking` (`required="false"`) | `<uses-feature>` hardware declaration, not a permission | Declared | Indicates optional head-tracking hardware; the app installs on devices without it and shows a degradation message when tracking is unavailable | `AndroidManifest.xml` lines 5–8 |
| `android.permission.INTERNET` | Network permission | **Not declared** | None; the app is fully offline with no network requests | `AndroidManifest.xml`; merged manifest |
| `android.permission.CAMERA` | Camera permission | **Not declared** | None; passthrough is composited by the PICO system VST and the app never reads camera frames | `AndroidManifest.xml` lines 9–15; source search shows no camera APIs |
| `android.permission.RECORD_AUDIO` | Microphone permission | **Not declared** | None; feedback sounds are locally synthesized or SDK system sounds; no recording | `AndroidManifest.xml`; `THIRD_PARTY_NOTICES.md` lines 74–81 |
| `READ_EXTERNAL_STORAGE` / `READ_MEDIA_IMAGES` etc. | Storage permissions | **Not declared** | No broad storage access; images are read on demand via SAF/share content URIs or located through the GazeDrop picker | `AndroidManifest.xml`; `LaunchActivity.kt` lines 157–170 |
| `ACCESS_FINE_LOCATION` etc. | Location permissions | **Not declared** | No location feature | `AndroidManifest.xml` |

- Components: `LaunchActivity` is exported with MAIN/LAUNCHER and `image/*` SEND/VIEW intent-filters for launch and image receipt; the `FileProvider` is `exported="false"` and grants URI read permission only for a single share (Source: `AndroidManifest.xml` lines 40–62 and 87–95).

## 7. On-Device Data Inventory (app-private `files/tracespace/`)

| Data | File / location | Contents | Contains your images? | Source |
| --- | --- | --- | --- | --- |
| Reference image copies | `references/<id>.<png/jpg/webp/gif>` | Byte copies of images you imported | Yes (images you chose) | `ReferenceImporter.kt` lines 57–59 |
| Thumbnails | `cache/thumb/<id>.png` | PNG thumbnails, long edge <= 320 px | Yes (derived) | `ReferenceImporter.kt` lines 60 and 124–150 |
| Calibration sheet | `cache/calibration/sheet.png` | Locally rendered A4 grid PNG | No (procedurally generated) | `TraceAppContainer.kt` line 98; `res/xml/tracespace_file_paths.xml` |
| Library index | `library.json` via `TraceStore` | Reference ids, display names, source channel, dimensions, timestamps, stored relative paths | May contain the original file name from the picker | `README.md` line 56; `ReferenceItem` in `core/CoreModel.kt` |
| Settings | `settings.json` | Language, opacity/color/enhancement defaults and preferences, feedback toggles | No | `README.md` line 56 |
| Calibration profiles | `profiles.json` (with `.bak` and `.corrupt-*` isolation) | Anchor UUID, basis four-vectors, three local marks, frame size, adjustments, timestamps and invalidation flags | No (geometry only, no images) | `docs/RUNTIME_WIRING.md` lines 49–51; `README.md` line 56 |
| Practice records | `practice.json` | Pause-aware practice timer, cross-day calendar and stats (today / last 7 days / streak) | No | `README.md` lines 53 and 56 |

- Storage mechanics: `JsonFileStore` writes `*.tmp` → fsync → atomic rename, keeps `.bak` rotation, recovers primary → backup → default, and isolates unreadable files as `*.corrupt-<timestamp>`; everything is in app-private storage inaccessible to other apps on non-rooted devices (Source: `README.md` line 56).
- Backup: `android:allowBackup="false"` means this data is not exported via Android cloud backup or device migration (Source: `AndroidManifest.xml` line 18).

## 8. Third-Party Components, Licenses and Data Behavior

- **PICO Spatial SDK 6.3.4** (Maven coordinates `com.pico.spatial:*`, BOM `6.3.4`) provides runtime platform capabilities: window containers, Stage / immersive MR, PlaneTracking, HMD head pose, Spatial Compose design components and system sounds. It is PICO-proprietary licensed; SDK binaries are not committed to the repository and are fetched at build time from the configured PICO artifact mirror; PICO license and device terms apply (Source: `THIRD_PARTY_NOTICES.md` lines 101–109; `vibelab.yaml` line 111; `app/build.gradle.kts` dependencies).
- TraceSpace does not send your images or calibration data through the SDK. The SDK / PICO system services' own network and data behavior is governed by the PICO official privacy policy: <https://www.picoxr.com/cn/legal/privacy-policy> (Mainland China) and <https://www.picoxr.com/legal/privacy-policy> (Global; both returned HTTP 200 on 2026-12-04; clause text to be verified by the operator) (Source: `PRIVACY.md` lines 58–60).
- **MIT reference kernel**: the calibration math and tracking-loop semantics align with the same author's public kit `pico-space-pro-kit` examples `tracing-table` and `spatial-measure`, upstream snapshot commit `564f960658dfb8496219bfaf56e196412d5e2b40`, vendored as an MIT snapshot under `third_party/tracing-kernel/` (not compiled by Gradle). Tracking/geometry/reticle/scene/bitmap semantics were ported into the `app` source set with Adapted headers (Source: `THIRD_PARTY_NOTICES.md` lines 9–64; `docs/RUNTIME_WIRING.md` line 5). The MIT license text is at `third_party/tracing-kernel/LICENSE-MIT`.
- **App license**: product code and the 16 bundled original line drawings are released under Apache License 2.0 (root `LICENSE`). In-app icons are hand-drawn Compose vectors; launcher/poster/detail images are generated offline by repository Python scripts with Pillow and ship under Apache-2.0 (Source: `LICENSE`; `THIRD_PARTY_NOTICES.md` lines 1–5 and 83–99).
- **Fonts and audio**: `tools/fonts/NotoSansSC-VF.ttf` (Noto Sans SC, SIL OFL 1.1) is used only by development-time poster/icon scripts and is **not packaged into the APK**. The commit cue `app/src/main/assets/audio/spatial_commit_cue.wav` is synthesized by a project script and contributed under CC0-1.0; feedback also uses the PICO SDK's built-in system sounds (runtime SDK capability under its EULA; no audio file redistributed) (Source: `THIRD_PARTY_NOTICES.md` lines 66–81; `ASSET_CREDITS.md`).
- **Build/test dependencies** (AndroidX, Kotlin 2.1.20, AGP 8.13.2, JUnit 4.13.2, org.json, Robolectric/Roborazzi) are used at development/build/test time only and collect no data from the app; their licenses are Apache-2.0 / MIT / EPL etc. (Source: `app/build.gradle.kts`; `THIRD_PARTY_NOTICES.md` lines 107–109; `README.md` line 5).
- **No third-party data SDKs**: the dependency list contains no analytics, crash reporting, push, advertising, statistics or hot-fix SDK (Source: full dependencies block of `app/build.gradle.kts`, checked 2026-12-04).

## 9. Your Rights and Data Control

- Access and deletion: your images and data reside only in this device's private directory. You can delete any self-imported reference in the library (removing its thumbnail and calibration profile); settings and practice records can be erased in one action by uninstalling the app (Source: Sections 4.3 and 7; `PRIVACY.md` lines 69–70).
- Permission withdrawal: revoke the Spatial Data permission in PICO system Settings → Apps; MR calibration then becomes unavailable while all other features keep working, and re-granting restores it (Source: `docs/RUNTIME_WIRING.md` line 55).
- Uninstall: uninstalling TraceSpace deletes all app-private data; with `allowBackup="false"` there is no cloud-backup residue (Source: `AndroidManifest.xml` line 18).
- We hold no server-side copy of your data, so there is no server data access/correction/deletion request path to us; for questions or complaints about this policy, use Section 11.

## 10. Children

- TraceSpace is an education and creation tool with no account, no age or identity collection, and no social or UGC publishing features; bundled art and imported images are processed on-device. If you are a minor, please use the device and import images under a guardian's guidance. This policy imposes no additional data collection directed at children (Source: `vibelab.yaml` line 48 education tag; `README.md` line 3 positioning).

## 11. Policy Updates and Contact

- This policy may be updated as features change; the updated version will be published at {{Privacy Policy URL}} and mirrored in the in-app Privacy page (Settings → About → Privacy Policy) (Source: `ui/desk/PrivacyScreen.kt`; the current bilingual policy at `~/Developer/Personal/tracespace-xr/PRIVACY.md`).
- Operator: {{Operator Entity}} (before submission, fill in the full entity name certified for the PICO developer account; it must match the entity shown on the hosted policy page).
- Contact email: {{Contact Email}} (fill in a monitored privacy contact mailbox before submission).
- The project's current public contact channel is the repository issue tracker: <https://github.com/Boulea7/tracespace-xr/issues> (repository URL from `vibelab.yaml` line 79 `repo_url`; `vibelab.yaml` line 74 notes the contact email is intentionally omitted and contact runs through GitHub Issues). If the store form requires an email, supply {{Contact Email}} instead or in addition.

## 12. Pre-Submission Verification Items (Draft Status)

1. Replace all placeholders: {{发行主体}} / {{Operator Entity}}, {{联系邮箱}} / {{Contact Email}}, {{隐私政策网址}} / {{Privacy Policy URL}}; submit the Chinese URL to the PICO China console and the English URL to the Global console (Source: `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/wordspace.md` lines 24–29, citing PICO's official Edit App Information – Privacy Policy).
2. The operator should review the PICO official privacy policy clauses on camera / spatial data / SDK in a browser (the "to be verified" notes in Sections 3 and 8) and decide whether to add a PICO data-processing summary link.
3. Before the contest freeze, re-check the merged manifest permissions and dependency tree with the final signed release package. The facts in this draft are based on the 2026-12-04 local source and the unsigned release build output; `README.md` lines 37–38 record that real-device MR acceptance is still pending. The public repository was pushed and verified reachable on 2026-12-04 (see the source ledger), but the full 40-character frozen commit SHA still has to be locked per `vibelab.yaml` lines 16–18.
4. This is the store-kit evidence-annotated draft; the final store text must stay consistent with `~/Developer/Personal/tracespace-xr/PRIVACY.md` and the in-app `PrivacyScreen` / `TraceCopy.privacyBody`, and be revised whenever features change.

---

## 来源台账 / Source Ledger（核查日期 2026-12-04）

本机项目 `~/Developer/Personal/tracespace-xr/`（下文路径均相对该根）：

1. `README.md` — 产品定位、离线 / 无 INTERNET、权限口径、进度与许可总览（第 3–7、34、37–40、49、53、56–57、80、86–92 行）。
2. `app/src/main/AndroidManifest.xml` — 全部权限 / 特性声明、SEND/VIEW intent-filter、FileProvider、`allowBackup=false`。
3. `vibelab.yaml` — 商店清单、标签、版本、`repo_url`、contact_email 说明、SDK 版本（第 30–122 行）。
4. `docs/RUNTIME_WIRING.md` — 跟踪闭环数据流、50 ms 头姿循环、3.5 s 快照、profile 落盘与恢复、权限 / 跟踪降级（第 11–12、23–61 行）。
5. `PRIVACY.md` — 项目现行中英双语隐私政策（2026-12-04）。
6. `THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md` — MIT 内核快照与移植、Apache-2.0 产品 / 线稿、OFL 字体、CC0 音效、PICO SDK 许可。
7. `app/src/main/kotlin/io/github/boulea7/tracespace/data/ReferenceImporter.kt`、`TraceAppContainer.kt` — 导入复制、缩略图、校验、删除与存储根目录。
8. `app/src/main/kotlin/io/github/boulea7/tracespace/platform/LaunchActivity.kt` — SAF / GazeDrop 初始目录、SPATIAL_DATA 运行时请求、分享接收。
9. `app/src/main/kotlin/io/github/boulea7/tracespace/ui/desk/PrivacyScreen.kt`、`ui/TraceActions.kt`、`i18n/TraceCopy.kt` — 应用内隐私页与双语隐私文案。
10. `app/build.gradle.kts`、`gradle/libs.versions.toml`、`app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml`、`app/src/main/res/xml/tracespace_file_paths.xml` — 依赖清单、合并权限、FileProvider 路径。
11. 看板仓库内 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/wordspace.md` — PICO 控制台中英文隐私 URL 与主体一致性要求的已核核查摘录。

公开网页（2026-12-04 实测可达；正文条款待发行方核对）：

- PICO 中国隐私政策：<https://www.picoxr.com/cn/legal/privacy-policy>（HTTP 200）
- PICO 全球隐私政策：<https://www.picoxr.com/legal/privacy-policy>（HTTP 200）
- PICO 开发者文档《编辑应用信息》：<https://developer-cn.picoxr.com/document/distribute/edit-app-information/>（URL 收录于看板合规核查材料）
- TraceSpace 公开仓库 <https://github.com/Boulea7/tracespace-xr> 与 Issues 页 <https://github.com/Boulea7/tracespace-xr/issues>：2026-12-04 经 `curl -L` 实测均返回 HTTP 200，并经已登录 `gh repo view Boulea7/tracespace-xr` 确认 `visibility=PUBLIC`、仓库描述与 TraceSpace 一致、`pushedAt=2026-12-04T05:04:13Z`；本机 `~/Developer/Personal/tracespace-xr` 已配置 `origin` 指向该 URL，HEAD 为 `c9bacca chore: remove machine-specific paths before publishing`。注意 `README.md` 第 40 行未勾选清单仍写于推送前（「全部仅在本地、无 remote」），冻结时仍需锁定完整 40 位 commit SHA。
