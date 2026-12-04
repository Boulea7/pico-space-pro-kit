# 描图台 Tracing Table 中英隐私政策草稿与权限 / 数据流核对表（证据版）

- 文档用途：PICO Vibe Lab / PICO Space Program 上架用隐私政策草稿，附「权限与数据流逐项核对表」，归入看板 `docs/store-kit/privacy/` 系列；中文在前，English 在后；结构仿照同目录 `tracespace-xr.md`。
- 草稿日期：2026-12-04；对应应用 versionName `0.1.2`、versionCode 3、包名 `dev.spacepro.tracing`（来源：`~/Developer/Personal/tracing-table-xr/app/build.gradle.kts` 第 8、12、16–17 行；release 合并 Manifest `app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml` 第 3–5 行）。
- 适用产品：描图台 Tracing Table，面向 PICO Space Pro 的离线 MR 空间描图工具——把参考图叠到真实纸面 / 画板 / 墙面上，三点标定后调透明度、大小、旋转照着描（来源：`~/Developer/Personal/tracing-table-xr/README.md` 第 1–3、9–11 行；`vibelab.yaml` 第 28–39 行）。
- 事实基线：关键结论均来自本机项目文件、本地构建产物或 2026-12-04 实测的公开网页，行内标注「来源：…」，文末附来源台账；无法证实者标「待核」，不编造功能、数字或政策。
- 待替换占位符：`{{生效日期}}`、`{{发行主体}}`（须与 PICO 开发者账号认证主体一致）、`{{联系邮箱}}`、`{{隐私政策网址}}`（正式托管 URL）；国区商店适龄分级字段 `{{适龄分级}}` 由发行方核定（与仓库现行 `PRIVACY.md` 第 7、52 行占位口径一致）。
- 内容边界：本稿不含真实姓名、手机号、住址、邮箱、IP 地址、设备序列号、令牌或公司内部信息；不引用任何第三方游戏 / 影视 IP 的名称、角色或美术。
- 路径约定：除特别注明外，下文源码路径均相对本机仓库根 `~/Developer/Personal/tracing-table-xr/`。

> 平台要求背景：PICO 控制台「隐私政策」页签要求分别填写中国大陆渠道的中文隐私政策 URL 与非中国大陆渠道的英文隐私政策 URL，且隐私政策主体须与开发者组织认证主体一致；另需填写「使用协议（用户协议）」URL（来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/wordspace.md` 第 26、29 行，引 PICO 官方《应用信息审核标准-隐私政策》《编辑应用信息-隐私政策》，该核查材料标注 [已核]）。

---

# 第一部分　简体中文（政策文案草稿）

## 1. 政策要点（摘要）

1. 描图台完全离线运行：Manifest 未声明 `INTERNET` 权限；应用源码无任何网络客户端、Socket 或 WebView 加载代码；依赖清单中没有分析、崩溃上报、广告、统计或推送 SDK；无账号系统（来源：`app/src/main/AndroidManifest.xml` 全文；2026-12-04 对 `app/src/main/kotlin` 全量检索 `HttpURLConnection`、`OkHttpClient`、`java.net`、`Socket`、`WebView`、`Firebase`、`analytics`、`Crashlytics`、`Bugly`、`umeng`、`sentry` 均无命中；`app/build.gradle.kts` 第 46–61 行依赖块）。
2. 唯一业务权限是 PICO 空间数据权限 `com.picovr.permission.SPATIAL_DATA`。release / debug 合并 Manifest 与两个 APK 的 `aapt2 dump permissions` 实测，合并后权限只有该项与 AGP/AndroidX 自动生成的签名级 `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（来源：`AndroidManifest.xml` 第 9 行；release 合并 Manifest 第 16、18–22 行；2026-12-04 用 Android SDK build-tools 37.0.0 的 `aapt2` 实测 `app/build/outputs/apk/debug/app-debug.apk` 与 `app/build/outputs/apk/release/app-release-unsigned.apk`，两者输出一致）。
3. 我们不申请相机（`CAMERA`）、麦克风、存储全量访问或位置权限，应用源码不调用任何相机 / 录音 / 传感器采集 API。彩色透视由 PICO 系统 Mixed Stage 合成，应用只消费平面几何与头部姿态数据（来源：`AndroidManifest.xml` 第 4–9 行；2026-12-04 对 `app/src/main` 检索 `android.hardware.camera`、`CameraManager`、`CameraDevice`、`CameraCaptureSession`、`ImageReader`、`SensorManager`、`RECORD_AUDIO`、`MediaRecorder`、`AudioRecord` 均无命中）。
4. 你选择的参考图片只在头显本机内存中解码为位图，用于窗口预览与空间叠加；**应用不把图片字节复制到应用私有存储、不写图片文件、不上传任何服务器**。持久化的用户相关状态只有「上次所选文档」的 `content://` URI 字符串，且仅当文档提供方授予持久读权限时才保存于应用私有 `SharedPreferences("reference")`（来源：`app/src/main/kotlin/dev/spacepro/tracing/ReferenceImage.kt` 第 25、35–57、59–63、130–142 行；全 `app/src/main/kotlin` 仅第 63 行一处 `getSharedPreferences`，检索 `filesDir`、`cacheDir`、`openFileOutput`、`FileOutputStream`、`writeBytes` 均无图片写入命中）。
5. 经系统分享 /「打开方式」送入的图片只在本次运行中使用，应用不申请也不保存其持久授权；更换图片或明确切回内置银杏线稿时，应用释放旧的持久读授权（`releasePersistableUriPermission`）并删除保存的 URI（来源：`ReferenceImage.kt` 第 83–85、93–101、117、130–146 行；`app/src/main/kotlin/dev/spacepro/tracing/TracingApp.kt` 第 89–97 行）。
6. 平面三角形与头部姿态仅在标定 Stage 运行期间存在于进程内存，用于三点取点、姿态新鲜度校验与过期叠加撤销；不写入磁盘、不离开设备、不与第三方共享。透明度 / 大小 / 旋转等调节与标定进度为进程内状态，不跨会话持久化（来源：`app/src/main/kotlin/dev/spacepro/tracing/TraceTracking.kt` 第 103–122、124–212 行；`app/src/main/kotlin/dev/spacepro/tracing/TraceGeometry.kt` 第 20–29 行；`app/src/main/kotlin/dev/spacepro/tracing/TraceSession.kt` 第 95–154 行；`docs/SPEC.md` 第 145 行）。
7. 本应用**未声明、未使用 FileProvider**，也没有「把应用内文件导出 / 分享给其他应用」的功能；合并 Manifest 中仅有的两个 ContentProvider 是 PICO Spatial UI 的 `SpatialUIProvider` 与 AndroidX `InitializationProvider`，均 `exported="false"`（来源：源 `AndroidManifest.xml` 全文无 `<provider>`；release 合并 Manifest 第 98–102、132–145 行；`app/src/main/res/` 下只有 `drawable`、`mipmap-xxxhdpi`、`values`、`values-zh`、`drawable-nodpi` 目录，无 `xml/` 与 file_paths 配置；2026-12-04 全源码检索 `FileProvider` 无命中）。
8. 你可以在系统设置撤销空间数据权限、清除本应用数据或卸载应用；Manifest 设置 `android:allowBackup="false"`，应用数据不进入 Android 备份（来源：`AndroidManifest.xml` 第 13 行；`TracingApp.kt` 第 159–164 行；`PRIVACY.md` 第 35、41 行）。
9. 运营主体与联系方式：{{发行主体}}；隐私联系邮箱 {{联系邮箱}}；政策生效日期 {{生效日期}}；正式政策网址 {{隐私政策网址}}（均为待替换占位符）。项目当前公开反馈渠道为 GitHub Issues：<https://github.com/Boulea7/tracing-table-xr/issues>（2026-12-04 经 `curl -L` 实测返回 HTTP 200；经已登录 `gh repo view Boulea7/tracing-table-xr` 确认 `visibility=PUBLIC`、`pushedAt=2026-12-04T06:35:39Z`）。

## 2. 发行主体与适用范围

- 本政策由 {{发行主体}} 制定，适用于描图台 Tracing Table（包名 `dev.spacepro.tracing`，版本 0.1.2 / versionCode 3）在 PICO 商店分发的全部版本，以及商店隐私政策 URL 所托管的政策页面；仓库现行中英双语政策为 `PRIVACY.md`（来源：`PRIVACY.md` 第 1–8、66–78 行；`app/build.gradle.kts` 第 12、16–17 行）。
- 入口与场景覆盖：① 应用内置原创银杏线稿；② 你通过系统文件选择器（Storage Access Framework，`Intent.ACTION_OPEN_DOCUMENT` / `ActivityResultContracts.OpenDocument`，类型 `image/*`）选择的本机或 U 盘 / 文档提供方图片；③ 其他应用经 Android「打开方式」（`ACTION_VIEW`，`content://` + `image/*`）或「分享」（`ACTION_SEND`，`image/*`）送入的图片（来源：`AndroidManifest.xml` 第 40–54 行；`TracingApp.kt` 第 108–116、89–97 行）。
- 本应用无注册 / 登录、无服务器账户、无支付与社交功能；我们不收集你的姓名、手机号、邮箱或设备标识符。若你通过公开代码仓库 Issue 联系我们，该平台的数据处理适用其自身条款；请勿在 Issue 中粘贴密码、令牌或其他敏感信息（来源：`PRIVACY.md` 第 42、57 行；`vibelab.yaml` 第 69 行注释：不填 contact_email，联系方式走公开 GitHub Issues 与发行方商店字段）。
- 应用内当前没有独立隐私页：2026-12-04 对 `app/src/main/kotlin` 与 `app/src/main/res` 检索「隐私 / privacy / Privacy」均无命中，界面文案仅 `res/values/strings.xml`（应用名 `Tracing Table`）与 `res/values-zh/strings.xml`（应用名 `描图台`）。因此商店托管的隐私政策 URL 是本政策的正式入口；建议提审前在选图窗口或校准窗增加「隐私政策」入口（见第 13 节待办）。
- 本政策不覆盖 PICO 平台、Android 系统或其他第三方应用（含云盘文档提供方、发送图片的相册 / 文件管理器）的隐私实践；PICO 平台侧规则见第 9 节。

## 3. 权限逐项用途与自动合并权限

### 3.1 源 Manifest 声明（`app/src/main/AndroidManifest.xml`，共 77 行）

| 权限 / 声明 | 类型 | 是否申请 | 逐项用途 | 证据行号 |
| --- | --- | --- | --- | --- |
| `com.picovr.permission.SPATIAL_DATA` | PICO 运行时空间数据权限 | 是，唯一业务权限；运行时经系统弹窗请求 | 进入 Mixed 透视 Stage 后获取 `PlaneTrackingManager` 平面几何（带索引三角形）与 `HMDTrackingProvider` 头部姿态，用于三点标定、准星求交、纸面坐标系与叠加失效判定；不用于读取相机帧 | `AndroidManifest.xml` 第 9 行；权限常量 `TracingApp.kt` 第 46 行；请求 `TracingApp.kt` 第 130–136、167 行；已授权判断第 155、187 行；空间消费 `TraceTracking.kt` 第 125、162、175、177–179 行 |
| `android.hardware.vr.headtracking`（`android:required="false"`，`version="1"`） | `<uses-feature>` 硬件特性声明，不是权限 | 声明 | 表明应用可利用头追硬件；设备不支持时仍可安装，跟踪不可用走提示 / 降级 | `AndroidManifest.xml` 第 4–7 行；合并 Manifest 第 11–14 行 |
| `android:allowBackup="false"` | 应用备份标志 | 关闭备份 | 应用私有数据不进入 Android 云备份 / 迁移 | `AndroidManifest.xml` 第 13 行；合并 Manifest 第 26 行 |
| `android.permission.INTERNET` | 网络权限 | **未声明** | 无；应用完全离线，无网络请求 | 源 Manifest 全文无此项；合并 Manifest 与 aapt2 实测均无 |
| `android.permission.CAMERA` | 相机权限 | **未声明** | 无；彩色透视由 PICO 系统 Mixed Stage / VST 合成，应用不调用相机 API | 源 Manifest 全文；源码相机 API 检索无命中（见第 1 节第 3 条） |
| `android.permission.RECORD_AUDIO` / `MediaRecorder` / `AudioRecord` | 麦克风 / 录音 | **未声明** | 无；应用无录音、无音频采集（本应用甚至不含音频资源） | 源 Manifest 全文；`app/src/main/res` 无 `raw/`、无音频文件；源码检索无命中 |
| `READ_EXTERNAL_STORAGE` / `WRITE_EXTERNAL_STORAGE` / `READ_MEDIA_IMAGES` 等 | 存储权限 | **未声明** | 无全量存储访问；图片经 SAF / 分享的单个 `content://` 文档按需读取 | 源 Manifest 全文；`ReferenceImage.kt` 第 47–57 行只读取传入 URI |
| `ACCESS_FINE_LOCATION` / `ACCESS_COARSE_LOCATION` | 位置权限 | **未声明** | 无定位功能 | 源 Manifest 全文 |
| 通讯录、电话、短信、日历、传感器等其他权限 | — | **未声明** | 无对应功能 | 源 Manifest 全文；合并 Manifest 权限清单仅两项（见 3.2） |

### 3.2 合并 Manifest 与 APK 实测的自动合并权限

- release 合并 Manifest（`app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml`）的全部 `<uses-permission>` 只有两项：第 16 行 `com.picovr.permission.SPATIAL_DATA`；第 22 行 `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`。同文件第 18–20 行还声明了同名 `<permission android:protectionLevel="signature" />`——这是 Android Gradle Plugin / AndroidX 为应用内部动态广播接收器自动生成的签名级权限，**不是向用户申请的运行时权限**，应用自身不据此收集任何数据（来源：release 合并 Manifest 第 18–22 行；debug 合并 Manifest 同构；仓库现行政策 `PRIVACY.md` 第 15–17 行）。
- 2026-12-04 实测（本机 Android SDK build-tools 37.0.0 `aapt2 dump permissions`）：
  - `app/build/outputs/apk/debug/app-debug.apk` 输出：`uses-permission: name='com.picovr.permission.SPATIAL_DATA'`、`permission: dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`、`uses-permission: name='dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION'`；
  - `app/build/outputs/apk/release/app-release-unsigned.apk` 输出完全相同（该 release 包为未签名产物，签名由仓库外脚本后续完成，来源：`README.md` 第 65–72 行；`vibelab.yaml` 第 13–15、92 行）。
- 合并 Manifest 中的组件级自动合并项（均非权限申请）：
  - `com.pico.spatial.ui.design.SpatialUIProvider`，authority `dev.spacepro.tracing.com.pico.spatial.ui.design.SpatialUIProvider`，`exported="false"`（合并 Manifest 第 98–102 行）——PICO Spatial UI 设计库的内部 Provider；
  - `androidx.startup.InitializationProvider`，authority `dev.spacepro.tracing.androidx-startup`，`exported="false"`，内含 Emoji2 / Lifecycle / ProfileInstaller 三个初始化器（第 132–145 行）——AndroidX 标准启动初始化；
  - `androidx.profileinstaller.ProfileInstallReceiver`，`exported="true"` 但带 `android:permission="android.permission.DUMP"`（签名 / 特权级保护），仅接收 AndroidX 配置文件安装广播（第 147–165 行）；
  - `com.pico.spatial.ui.platform.stub.SpatialStubActivity`，`exported="false"`（第 104–107 行）；
  - 两个 `<uses-library android:name="androidx.window.extensions/sidecar" android:required="false"/>`（第 125–130 行），为可选窗口库声明。
- 应用自身组件：`TracingActivity`（Manifest 中写作 `.TracingActivity`，合并后为 `dev.spacepro.tracing.TracingActivity`）`android:exported="true"`、`launchMode="singleTask"`，带 MAIN/LAUNCHER（第 40–43 行）、VIEW `content` + `image/*`（第 45–49 行）、SEND `image/*`（第 50–54 行）三个 intent-filter；`TracingApplication` 为 Application 类（第 11–12 行）。

## 4. 参考图、SAF 文档授权与持久授权（重点核对）

### 4.1 图片的三个来源

- **内置银杏线稿**：应用随包内置一张原创银杏矢量线稿 `app/src/main/res/drawable/calibration_leaf.xml`（500×500 viewport，墨色 `#23756a` 等），由物理尺寸 100×100 mm 的 `calibration/ginkgo.svg` 经 `calibration/prepare_reference.py` 离线转换生成；运行时 `bundledReference()` 把该 drawable 绘制为 900×900 ARGB_8888 位图，显示名「银杏校准图」。不选图也可直接使用（来源：`ReferenceImage.kt` 第 27–33 行；`calibration/prepare_reference.py` 第 1–26 行；`calibration/ginkgo.svg`；`PRIVACY.md` 第 23 行；`README.md` 第 32 行）。
- **SAF 系统文件选择器**：选图按钮通过 `rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument())` 注册，启动时传入 `arrayOf("image/*")`；回调拿到 URI 后调用 `library.open(uri, save = true)`。选择器可浏览系统相册、文件、U 盘与云盘文档提供方；若选择器无法打开（如无可用文档应用），界面提示「系统文件选择器未能打开，可以从文件应用分享一张图片」（来源：`TracingApp.kt` 第 108–116 行）。
- **系统分享 / 打开方式**：`TracingActivity` 在 `onCreate`（仅 `savedInstanceState == null` 时）与 `onNewIntent` 中调用 `openSharedImage`：`ACTION_VIEW` 取 `intent.data`；`ACTION_SEND` 取 `EXTRA_STREAM`，回退到 `clipData` 第一项；随后 `library.open(uri, save = false)`（来源：`TracingApp.kt` 第 77–97 行；intent-filter 见 `AndroidManifest.xml` 第 45–54 行）。

### 4.2 ACTION_OPEN_DOCUMENT 的文档授权范围

- SAF `OpenDocument` 返回的是用户在系统选择器中**当场选定的单个** `content://` 文档，并附带本次进程可用的读授权；应用不扫描、不列举任何目录或媒体库，也不申请存储权限。解码入口 `decodeReference` 首先断言 `uri.scheme == "content"`，非 content URI 直接拒绝并提示「请从系统文件中选择图片」（来源：`ReferenceImage.kt` 第 47–48、103–107 行；`PRIVACY.md` 第 24 行）。
- 读取通过 `ContentResolver` + `ImageDecoder.createSource(resolver, uri)` 在 `Dispatchers.IO` 完成；解码参数：按宽高比计算缩放因子使长边 ≤ 2048 px（`minOf(1.0, 2048.0 / max(w,h))`）、`ALLOCATOR_SOFTWARE`、目标色彩空间 sRGB，并要求宽高均为正（来源：`ReferenceImage.kt` 第 35–45、114 行）。
- 显示名通过 `OpenableColumns.DISPLAY_NAME` 查询，去除控制字符、截断至 160 字符并在空白时回退「参考图片」；该名称只保存在内存 `TraceReference.name` 中用于界面展示，不写入任何文件（来源：`ReferenceImage.kt` 第 25、51–56 行）。
- 解码失败（损坏 / 不支持 / 提供方不可读）时不替换当前参考图，按来源给出不同提示：持久恢复失败提示「上次的参考图暂时无法读取。请检查文件位置或接回 U 盘。」，选择 / 分享失败提示「这张图片无法读取。请重新选择本机图片或已连接的 U 盘文件。」（来源：`ReferenceImage.kt` 第 119–127 行）。

### 4.3 持久读授权（takePersistableUriPermission）与释放

- 仅 SAF 选择路径（`Source.Picker`，`save=true`）在解码成功后调用 `rememberDocument(uri)`；分享路径（`Source.Share`，`save=false`）不调用（来源：`ReferenceImage.kt` 第 83–85、117 行）。
- `rememberDocument` 以 `Intent.FLAG_GRANT_READ_URI_PERMISSION` 调用 `resolver.takePersistableUriPermission(uri, read)`，并用 `runCatching` 捕获失败：
  - 成功（提供方支持持久授权，如多数 SAF 文档 / U 盘提供方）：把 URI 字符串写入 `SharedPreferences("reference", Context.MODE_PRIVATE)` 的键 `document`（来源：`ReferenceImage.kt` 第 63、130–138 行）；
  - 失败（提供方只授予单次读取）：删除 `document` 键，仅保留本次会话内的解码位图；代码注释明确「Some document providers allow a single read only. Keep its decoded bitmap for this session.」（第 133–137 行）。
- 启动恢复：`ReferenceLibrary` 初始化即调用 `retryDocument()`；若偏好中存在 `document`，置 `awaitingDocument=true` 并以 `Source.Remembered` 重新解码；成功后直接显示上次图片，失败则进入 `MissingReference` 三按钮界面（重新读取 / 选择图片 / 使用银杏线稿）（来源：`ReferenceImage.kt` 第 75–91 行；`TracingApp.kt` 第 144–149 行）。U 盘重新接回后点「重新读取」即再次走该路径（`README.md` 第 30 行）。
- 授权释放的三条路径：
  1. 明确切回内置线稿：`useBundledReference()` 删除 `document` 键并对旧 URI 调用 `releaseDocument`（`ReferenceImage.kt` 第 93–101 行）；
  2. 更换为新图片：`rememberDocument` 记录 `previous`，当旧 URI 与新 URI 不同、或新授权未保留时，对旧 URI 调用 `releasePersistableUriPermission`（第 135–141 行）；
  3. `releaseDocument` 本身以 `runCatching` 包裹 `ContentResolver.releasePersistableUriPermission(uri, FLAG_GRANT_READ_URI_PERMISSION)`，提供方已失效时不崩溃（第 144–146 行）。
- 持久授权与 URI 字符串由 Android 系统与本应用私有偏好分别管理；清除应用数据 / 卸载会删除 `SharedPreferences` 与应用持有的全部授权记录，但**不会删除用户原始照片、图片或 U 盘文件**（来源：`PRIVACY.md` 第 41 行；`README.md` 第 120 行）。
- 云盘提供方边界：若选择的是云盘文档提供方，文件由该云盘应用按其自身政策提供与传输；描图台只在本机读取你当场选定的文件，不接触云盘账号（来源：`PRIVACY.md` 第 28 行）。

### 4.4 图片是否复制 / 落盘 / 外传（核对结论）

- 本应用与同系列 TraceSpace 不同：**不把导入图片复制到 `filesDir` 或任何私有文件**。全源码唯一持久化 API 是 `ReferenceImage.kt` 第 63 行的 `getSharedPreferences("reference", MODE_PRIVATE)`，且只存 URI 字符串；图片字节经 `ImageDecoder` 解码为内存 `Bitmap`（`TraceReference.bitmap`，第 25 行），渲染时由 `TraceScene` 的 Canvas `drawBitmap` 绘制到空间面板（`app/src/main/kotlin/dev/spacepro/tracing/TraceScene.kt` 第 127–136 行），进程结束即释放。
- 结构保障：APK 未声明 `INTERNET`，Android 框架层不允许应用进程发起网络连接；源码无网络客户端调用；依赖中无图片上传 / 分析 SDK（来源同第 1 节第 1、4 条；`docs/SPEC.md` 第 143–144 行）。
- **FileProvider 核对结论：本应用没有 FileProvider**。源 Manifest 无 `<provider>` 声明，`app/src/main/res/` 下不存在 `xml/` 目录或 `*file_paths*.xml`，源码与依赖使用中也没有 `androidx.core.content.FileProvider`；应用没有「分享校准图 / 导出文件」功能（与 TraceSpace 的校准页分享不同）。合并 Manifest 中的 Provider 仅为 PICO / AndroidX 内部组件（见 3.2），不用于对外暴露用户文件。因此本政策无需描述 FileProvider 分享数据流；若后续版本新增导出 / 分享功能，必须先补 FileProvider 配置并修订本政策。

## 5. 网络与统计核查

- 权限层：源 Manifest 与合并 Manifest、debug / release APK 的 `aapt2 dump permissions` 均无 `INTERNET`（见第 3 节）。
- 代码层：2026-12-04 对 `app/src/main/kotlin` 检索 `HttpURLConnection`、`OkHttpClient`、`okhttp3`、`java.net`（含 `Socket`）、`HttpUrl`、`Retrofit`、`Volley`、`WebView` / `loadUrl`、`io.ktor`、`com.google.firebase` 均无命中；Kotlin 源码中没有任何 `https://` / `http://` 字符串（唯一的 `http://schemas.android.com/...` 是 XML 命名空间声明，见 `AndroidManifest.xml` 第 2 行与 `calibration_leaf.xml` 第 1 行）。
- 依赖层：`app/build.gradle.kts` 第 46–61 行依赖仅 `androidx.core:core-ktx`、`androidx.annotation`、`androidx.activity:activity-compose:1.10.1`、JUnit / AndroidX Test（测试期）与 PICO Spatial BOM 6.3.4 的七个模块（core、foundation、ui.platform、ui.foundation、ui.design、ui.sense、ui.tracking）；`gradle/libs.versions.toml` 同样无任何统计 / 分析 / 崩溃 / 广告 / 推送 / 热修复库（来源：`gradle/libs.versions.toml` 第 1–21 行）。
- 构建期网络：Gradle 仓库配置为 google()、mavenCentral()、gradlePluginPortal() 与 PICO Volcengine Maven 镜像 `https://artifact.bytedance.com/repository/Volcengine`，仅在构建时解析依赖；本机依赖已缓存时可 `--offline` 构建（来源：`settings.gradle.kts` 第 3–23 行；`README.md` 第 53、62–66 行）。这属于开发 / 构建链路，不是应用运行时行为。
- CI：`.github/workflows/ci.yml` 在推送到 `main` / PR 时于 GitHub Ubuntu runner 上运行 Python 脚本语法检查与 `:app:testDebugUnitTest :app:assembleRelease` 并上传产物；这是仓库构建自动化，不打包进 APK、不在用户设备运行。2026-12-04 实测公开仓库最新 CI 运行（run id `47282548710`，对应 HEAD `6ea99bb`）中「Set up Android SDK」步骤失败、Gradle 构建步骤未执行，属 CI 环境 / 工具链步骤问题；本机离线构建与 27 个 JVM 测试通过的记录见 `README.md` 第 78–87 行，提审前应修复 CI 并以最终签名包复核（见第 13 节）。
- 平台 SDK 边界（待核）：PICO Spatial SDK 6.3.4 以二进制 AAR 形式打包进 APK，其内部是否存在网络 / 统计行为无法从本仓库源码审计；本应用自身代码不通过 SDK 发送图片或标定数据。PICO 系统服务与 SDK 的数据处理以 PICO 官方隐私政策为准：<https://www.picoxr.com/cn/legal/privacy-policy>（中国大陆）、<https://www.picoxr.com/legal/privacy-policy>（全球），两个 URL 于 2026-12-04 经 `curl -L` 实测均返回 HTTP 200；页面正文为脚本渲染，相机 / 空间数据 / SDK 条款未逐字核对，提审前应由发行方在浏览器核对（来源：`PRIVACY.md` 第 34、47 行；`THIRD_PARTY_NOTICES.md` 第 57–66 行）。

## 6. 空间定位数据是否离开设备（重点核对）

- 权限门控：只有在选图窗口点「标定纸面」且 `checkSelfPermission("com.picovr.permission.SPATIAL_DATA")` 为已授权时才调用 `navigator.openStage(StageId, StageStyle.Mixed, …)` 打开 `TracePaperStage`（`Immersion(0,0,100)` 彩色混合透视）；首次点击经 `ActivityResultContracts.RequestPermission()` 弹系统授权；曾被拒绝后再次点击直接跳转本应用系统设置页 `Settings.ACTION_APPLICATION_DETAILS_SETTINGS`（来源：`TracingApp.kt` 第 117–136、153–172 行；Stage 装配第 70–72 行）。
- 数据来源与用途：`TraceTracking.collectRoom()` 创建 `HMDTrackingProvider` 并注册 `DataListener<HMDTrackingData>` 缓存最新头姿样本（带 `SystemClock.elapsedRealtime()` 观测时间）；订阅 `PlaneTrackingManager.subscribeAnchorUpdate` 并 `PlaneTrackingManager.start()`，启动时以 3500 ms 超时 `loadAllAnchors()` 做快照；主循环每 50 ms 调用 `updateTarget`：取头部位姿的位置与前 / 右 / 上旋转向量，用 vendored 几何 `nearestSurfaceHit(origin, forward, faces, 8f)` 在 8 m 射线范围内与平面三角形求交，驱动开口准星；倒计时每秒一拍、末拍调用 `tracker.mark()` 依次记录左上 / 右上 / 左下三点，建立米制纸面坐标系（来源：`TraceTracking.kt` 第 124–202、214–242 行；`TracingApp.kt` 第 212–219 行；`TraceGeometry.kt` 第 42 行起 `PaperRegistration`）。
- 失效阈值（均为代码常量，可 grep）：头姿最大年龄 `MaxPoseAgeMs = 300L`（`TraceGeometry.kt` 第 22、24–26 行）；锚点基准变动判定 `surfaceMoved` 对各基向量距离允许区间 `0f..0.001f`（1 mm，第 28 行）；标定点被三角形覆盖判定容差 0.001 m（第 39 行）；两条边长度限制 `MinEdgeM = 0.02f`（2 cm）、`MaxEdgeM = 3f`（3 m）（第 20–21 行；中文文案见 `TraceSession.kt` 第 71–79 行）。
- 去向结论：**不离开设备、不写磁盘**。平面锚点 UUID、变换 basis、顶点 / 索引三角形、头姿样本、三个标定点与 `PaperFrame` 全部是 `TraceTracking` / `TraceSession` 的进程内状态（`TraceTracking.kt` 第 54–57 行 `room`/`faces`/`sampledAt`；`TraceSession.kt` 第 95–117 行）；Stage 生命周期进入 STOPPED / 销毁时 `tracker.reset()` 并在 `run()` 的 finally 中取消订阅、移除头监听、`head.stop()`、`PlaneTrackingManager.stop()` 并清空房间表（`TracingApp.kt` 第 188–195 行；`TraceTracking.kt` 第 77–81、203–211 行）。`TraceSession` 仅把标定进度 / 厘米尺寸镜像给第二窗口与 HUD，同样不持久化（`TraceSession.kt` 第 82–94、139–153 行）。`docs/SPEC.md` 第 145 行明确：「平面三角形与头姿仅在 Stage 运行期间于内存中用于求交与渲染；不写入磁盘、不记录日志外发。」
- 拒绝 / 撤销权限的降级：未授权时 `PaperStage` 不启动跟踪（`LaunchedEffect(active, permitted, …)` 中 `tracker.run()` 仅在 `permitted` 为真时执行，`TracingApp.kt` 第 196–198 行）；Stage 内权限被关显示「空间数据权限已关闭，请退出后重新授权」（第 224 行）；选图窗口在拒绝回调中提示「需要空间数据权限。再次点『标定纸面』可打开系统应用设置。」（第 134 行）。选图、预览、内置线稿、SAF / 分享导入、校准状态窗等非 MR 功能不受影响；应用不提供手动坐标假标定（来源：`PRIVACY.md` 第 35 行；`docs/SPEC.md` 第 46、52 行）。
- 待核：PICO 系统侧空间服务对 `SPATIAL_DATA` 的采集与处理口径以 PICO 官方隐私政策与权限说明为准（URL 见第 5 节）；本政策描述的是描图台应用自身对该数据的处理。PICO 平面检测官方文档 <https://developer.picoxr.com/document/spatial-sdk/plane-detection/> 于 2026-12-04 实测 HTTP 200（来源：`README.md` 第 44 行引用）。

## 7. 权限与数据流核对表（逐项证据）

### 7.1 权限核对表

| # | 核对项 | 核查方法与证据（文件 : 行） | 结论 |
| --- | --- | --- | --- |
| P1 | 源 Manifest 业务权限 | `app/src/main/AndroidManifest.xml:9` 仅 `<uses-permission android:name="com.picovr.permission.SPATIAL_DATA" />` | 仅 1 项业务权限 |
| P2 | 自动合并权限 | release 合并 Manifest `…/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml:18-22` 新增签名级 `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（`<permission protectionLevel="signature">` + `<uses-permission>`） | AGP/AndroidX 自动生成，非用户授权项 |
| P3 | APK 实测权限 | 2026-12-04 `aapt2 dump permissions`（build-tools 37.0.0）对 debug APK 与 release-unsigned APK 输出均仅 P1+P2 | 与源码 / 合并 Manifest 一致 |
| P4 | INTERNET | 源 Manifest 全文无；合并 Manifest 无；aapt2 无；`grep -rn "INTERNET" app/src/main` 仅命中注释 / 无权限声明 | 未声明，应用无法联网 |
| P5 | CAMERA | Manifest 无；对 `android.hardware.camera`、`CameraManager`、`CameraDevice`、`CameraCaptureSession`、`ImageReader` 在 `app/src/main` 检索均无命中 | 未声明、无相机 API |
| P6 | 麦克风 / 录音 | Manifest 无 `RECORD_AUDIO`；检索 `MediaRecorder`、`AudioRecord` 无命中；`res/` 无音频资源 | 未声明、不录音 |
| P7 | 存储权限 | Manifest 无 `READ/WRITE_EXTERNAL_STORAGE`、`READ_MEDIA_*`；图片走 SAF / 分享 content URI | 未声明全量存储访问 |
| P8 | 位置权限 | Manifest 无 `ACCESS_*_LOCATION` | 未声明、无定位 |
| P9 | 头追硬件特性 | `AndroidManifest.xml:4-7` `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false"/>` | 可选特性声明，非权限 |
| P10 | 备份 | `AndroidManifest.xml:13` `android:allowBackup="false"` | 不参与系统备份 |
| P11 | 运行时请求流程 | `TracingApp.kt:130-136`（RequestPermission 回调）、`:155-171`（已授权直接进 Stage / 拒绝后跳设置 / 首次弹窗） | SPATIAL_DATA 经系统弹窗与设置页管理 |
| P12 | 导出组件 | `AndroidManifest.xml:35-54` `TracingActivity exported="true"` + MAIN/LAUNCHER + VIEW/SEND `image/*`；其余合并组件均 `exported="false"`（合并 Manifest :98-107、132-145），ProfileInstallReceiver 受 `android.permission.DUMP` 保护（:147-165） | 仅启动 / 收图入口对外 |
| P13 | FileProvider | 源 Manifest 无 `<provider>`；`app/src/main/res/` 无 `xml/`；grep `FileProvider` 全源码无命中；合并 Manifest 无 `androidx.core.content.FileProvider` | 本应用无 FileProvider、无文件外发分享功能 |

### 7.2 数据流核对表

| # | 核对项 | 核查方法与证据（文件 : 行） | 结论 |
| --- | --- | --- | --- |
| D1 | 选图入口 | `TracingApp.kt:108-116` `ActivityResultContracts.OpenDocument()` + `launch(arrayOf("image/*"))` | 仅系统选择器，无自行浏览 / 列举文件 |
| D2 | 文档 URI 校验 | `ReferenceImage.kt:48` `require(uri.scheme == "content")`；`:104-107` 非 content 拒绝 | 只处理 content 文档 |
| D3 | 文档读取方式 | `ReferenceImage.kt:49-50` `contentResolver` + `ImageDecoder.createSource(resolver, uri)`；`:114` IO 协程解码 | 按需读取当场选定的单个文档 |
| D4 | 解码边界 | `ReferenceImage.kt:35-45` 长边 ≤2048 px、软件分配器、sRGB、宽高 >0 校验 | 本机解码，无尺寸外发 |
| D5 | 文件名处理 | `ReferenceImage.kt:51-56` 查询 `OpenableColumns.DISPLAY_NAME`，去控制字符、截断 160 字符 | 仅内存展示，不落盘 |
| D6 | 持久授权申请 | `ReferenceImage.kt:130-134` `takePersistableUriPermission(uri, FLAG_GRANT_READ_URI_PERMISSION)`，`runCatching` | 仅 SAF 选图路径（`save=true`，`:83-85、117`） |
| D7 | 持久 URI 存储 | `ReferenceImage.kt:63` `getSharedPreferences("reference", MODE_PRIVATE)`；`:88、136-138` 键 `document` 存 URI 字符串；授权失败则 remove | 私有偏好，仅 URI 字符串，不含图片字节 |
| D8 | 启动恢复 | `ReferenceImage.kt:75-77` init `retryDocument()`；`:87-91` 读偏好并以 Remembered 源解码；`TracingApp.kt:144-149` 失败三按钮 | 可「重新读取」上次文档 / U 盘 |
| D9 | 授权释放 | `ReferenceImage.kt:93-101` 切内置线稿删键并释放；`:139-141` 换图释放旧授权；`:144-146` `releasePersistableUriPermission` | 换图 / 切样例即释放旧授权 |
| D10 | 分享入口不持久化 | `TracingApp.kt:89-97` VIEW/SEND → `library.open(uri, save=false)`；`ReferenceImage.kt:84` 映射 `Source.Share`，`:117` 仅 Picker 才 remember | 外部分享 URI 仅本次会话使用 |
| D11 | 图片字节是否写盘 | 全 `app/src/main/kotlin` 检索 `filesDir/cacheDir/openFileOutput/FileOutputStream/writeBytes/File(` 无图片写入；唯一存储 API 为 SharedPreferences（`ReferenceImage.kt:63`）；位图为内存对象（`:25`），渲染 `TraceScene.kt:127-136` `canvas.drawBitmap` | 图片只留在设备内存，不复制、不保存副本 |
| D12 | 图片是否联网 / 上传 | 无 INTERNET 权限（P4）；无网络代码（第 5 节）；无上传 SDK（依赖块 `build.gradle.kts:46-61`） | 不上传、不离开设备 |
| D13 | 网络客户端代码 | grep `HttpURLConnection/OkHttpClient/java.net/Socket/WebView/Retrofit/Volley/ktor` 在 `app/src/main/kotlin` 无 import / 命中；Kotlin 源码无 http(s) 字符串 | 应用自身零网络代码 |
| D14 | 统计 / 广告 / 崩溃 SDK | 依赖清单与 `gradle/libs.versions.toml:1-21` 无 Firebase / analytics / Crashlytics / Bugly / Umeng / Sentry / 广告 / 推送；grep 源码无相关调用 | 无第三方数据 SDK |
| D15 | 空间数据内容 | `TraceTracking.kt:125-129` HMD 头姿回调；`:162-175` 平面订阅与启动；`:258-285` 锚点 basis / 顶点 / 索引三角形；`:227` 8 m 射线求交 | 仅平面几何 + 头部位姿，无相机帧 |
| D16 | 空间数据去向 | 全部为内存状态（`TraceTracking.kt:54-57`；`TraceSession.kt:96-117`）；生命周期结束 reset / stop / clear（`TracingApp.kt:188-195`；`TraceTracking.kt:203-211`）；无文件写入 / 网络调用 | 不写盘、不离开设备 |
| D17 | 失效判定 | `TraceGeometry.kt:20-29、39`（300 ms 头姿、1 mm 基准、1 mm 覆盖容差、2 cm–3 m 边限）；`TraceTracking.kt:244-256、274-283` | 过期 / 丢失即清除叠加 |
| D18 | 权限拒绝降级 | `TracingApp.kt:130-136、159-164、221-225`；`ReferenceImage.kt` 选图链路不依赖 SPATIAL_DATA | 拒绝后选图 / 预览 / 内置线稿可用，标定不启动并引导设置 |
| D19 | 账号 / 服务器 | 源码无登录 / 账号 / 后端 URL；`PRIVACY.md:42` 「没有账号、没有服务器、没有数据导出或同步功能」 | 无账户数据收集 |
| D20 | 备份与清除 | `AndroidManifest.xml:13` allowBackup=false；系统「清除数据」/ 卸载删除 SharedPreferences 与全部私有状态（`PRIVACY.md:41`） | 无备份残留；不删用户原始文件 |
| D21 | 应用内隐私入口 | grep `隐私/privacy` 在 `app/src/main/kotlin`、`app/src/main/res` 无命中；无 PrivacyScreen | 应用内暂无隐私页，商店 URL 为正式入口（待补入口） |
| D22 | 公开仓库 / 政策可达 | `git remote -v` origin=`https://github.com/Boulea7/tracing-table-xr.git`；`git ls-remote origin HEAD` = `6ea99bb28a51880a77f5bd21aff8faca2c2f8892` = 本地 HEAD；`gh repo view` 确认 PUBLIC；curl 仓库与 /issues 均 HTTP 200（2026-12-04） | 源码与 Issue 渠道公开可核验 |

## 8. 本机数据清单

| 数据 | 位置 | 内容 | 是否含个人图片 | 来源 |
| --- | --- | --- | --- | --- |
| 上次文档 URI | `SharedPreferences("reference")`（`MODE_PRIVATE`）键 `document` | 上次 SAF 所选文档的 `content://` URI 字符串；仅在持久授权成功时写入 | 否（URI 引用，非图片字节；可能含提供方编码的文件名路径） | `ReferenceImage.kt:63、88、136-138` |
| 持久读授权 | Android 系统 URI 授权管理（应用持有） | 对该文档的 `FLAG_GRANT_READ_URI_PERMISSION` 持久授权 | — | `ReferenceImage.kt:132-134` |
| 解码参考图 | 进程内存 `TraceReference.bitmap` / `.name` | ImageDecoder 解码位图（sRGB、长边 ≤2048）与清洗后显示名（≤160 字符） | 是（你主动选择的图片，仅内存） | `ReferenceImage.kt:25、35-57` |
| 内置银杏线稿 | `res/drawable/calibration_leaf.xml`（APK 资源）→ 运行时 900×900 位图 | 原创矢量银杏线稿与 100 mm 校准框 | 否（程序 / 原创素材） | `ReferenceImage.kt:27-33`；`calibration/ginkgo.svg` |
| 标定 / 调节状态 | 进程内存 `TraceSession` | 透明度默认 0.62、缩放 1、旋转 0、可见性、三点计数、状态文案、倒计时、纸面宽高（米） | 否（几何 / 偏好） | `TraceSession.kt:27-30、95-154` |
| 跟踪房间状态 | 进程内存 `TraceTracking.room/faces` 等 | 锚点 UUID、basis 四向量、平面三角形、头姿样本、三点 V3、PaperFrame | 否（空间几何） | `TraceTracking.kt:54-57、258-285` |
| 应用私有文件 | 无图片 / 数据文件写入（无 `filesDir` 写入调用） | — | — | 全源码存储 API 检索 |
| 系统备份 | `android:allowBackup="false"` | 上述状态不随备份导出 | — | `AndroidManifest.xml:13` |

## 9. 第三方组件、许可与数据行为

- **应用自身许可**：描图台全部应用代码与原创素材（银杏线稿 `calibration/ginkgo.svg`、`artwork/paper.svg`、铅笔渲染脚本、三层图标源）以 MIT License 发布，Copyright (c) 2026 Boulea7（来源：根 `LICENSE` 第 1–3 行；`THIRD_PARTY_NOTICES.md` 第 52–55 行；`README.md` 第 108 行）。
- **Vendored 几何内核**：`app/src/main/kotlin/dev/spacepro/measure/Geometry.kt` 逐字复制自 `pico-space-pro-kit` 的 `examples/spatial-measure` 同名文件（源提交 `114d087`，MIT，版权人 Boulea7），仅添加许可 / 来源头；`TraceGeometry.kt` 导入其 `V3`、`PlanePatch`、`SurfaceHit`、`distanceMeters`、`nearestSurfaceHit`；原 Gradle 外部 Sync 任务已移除，文件作为普通 in-tree 源码编译（来源：`THIRD_PARTY_NOTICES.md` 第 8–24 行；`README.md` 第 21、109 行；`app/build.gradle.kts` 第 42–44 行注释）。本仓整体是 `pico-space-pro-kit` `examples/tracing-table`（提交 `114d087`）的独立打包（`THIRD_PARTY_NOTICES.md` 第 3–6 行；`vibelab.yaml` 第 10–12 行）。
- **PICO Spatial SDK 6.3.4**：Maven BOM `com.pico.spatial:bom:6.3.4`，使用 `core`、`foundation`、`ui.platform`、`ui.foundation`、`ui.design`、`sense`、`tracking` 模块；提供窗口容器、Mixed Stage、PlaneTracking、HMDTracking 与 Spatial Compose 组件；Manifest 声明 `pico.spatial.use_experimental_api=1`（SDK 6.3.4+ 实验 API 要求），合并 Manifest 记录 `pico.spatial.sdk_version_string=6.3.4`（来源：`gradle/libs.versions.toml` 第 5、14–21 行；`app/build.gradle.kts` 第 53–60 行；`AndroidManifest.xml` 第 22–25 行；合并 Manifest 第 109–123 行）。SDK 为 PICO 专有平台能力，构建时从 PICO Volcengine Maven 镜像拉取，适用 PICO 许可与设备条款；其运行时数据行为以 PICO 隐私政策为准（URL 见第 5 节，条款待发行方核对）。
- **AndroidX / Jetpack Compose / Kotlin / AGP**：`androidx.core:core-ktx:1.13.0`、`androidx.annotation:1.7.0`、`androidx.activity:activity-compose:1.10.1`、Kotlin 2.1.20、AGP 8.13.2、Compose Compiler 插件；测试期 JUnit 4.13.2、AndroidX Test runner 1.7.0 / ext-junit 1.3.0。均为公开开源库（Apache-2.0 / MIT 等），仅提供框架能力，不含数据收集（来源：`app/build.gradle.kts` 第 46–52 行；`gradle/libs.versions.toml` 第 1–12 行；`THIRD_PARTY_NOTICES.md` 第 57–66 行）。
- **无第三方数据 SDK**：依赖树中没有分析、崩溃上报、推送、广告、统计或热修复组件（来源：上述依赖块全文；2026-12-04 核查）。
- **CI 与构建链路**：GitHub Actions（`.github/workflows/ci.yml`）仅在仓库推送 / PR 时运行测试与打包、上传产物；依赖在构建期从 Google Maven / Maven Central / Gradle Plugin Portal / PICO Volcengine 镜像解析；均不构成应用运行时的数据收集。

## 10. 你的权利与数据控制

- 权限管理：可在 PICO 系统设置 → 应用 → 描图台 → 权限中随时关闭「空间数据」；关闭后选图 / 预览 / 内置线稿仍可用，仅标定进入透视不可用；应用内拒绝后再次点「标定纸面」会直接打开本应用系统设置页（来源：`TracingApp.kt` 第 159–164 行；`PRIVACY.md` 第 35 行）。
- 文档授权管理：在应用内换图或点「使用银杏线稿」即释放旧文档的持久读授权并删除保存的 URI；也可在系统设置中清除应用数据，或卸载应用，一次性删除 `SharedPreferences("reference")` 中的 URI 与全部应用状态（来源：`ReferenceImage.kt` 第 93–101、144–146 行；`PRIVACY.md` 第 41 行）。
- 原始文件：你选择的照片 / 图片 / U 盘文件始终由系统文档提供方与你的文件系统管理；本应用不删除、不移动、不修改原始文件（来源：`PRIVACY.md` 第 41、56 行）。
- 我们没有服务器端持有你的数据，因此不存在向我们申请查询 / 更正 / 删除服务器数据的路径；对本政策的疑问或投诉，按第 12 节联系。

## 11. 未成年人保护

- 描图台是通用绘画 / 手工创作工具，没有社区、聊天、公开发布、账号或支付功能，不设年龄 / 身份收集，不针对未成年人收集个人信息；内置内容为原创银杏线稿与通用绘图能力（来源：`PRIVACY.md` 第 51 行；`vibelab.yaml` 第 45–47 行分类标签 `vibelab_server_vibe_app_tag_utility`、category `application`）。
- 若你是未成年人，请在监护人指导下使用头显与选择图片；国区商店适龄分级与监护人渠道以发行方核定并填写的 `{{适龄分级}}` 为准（来源：`PRIVACY.md` 第 52 行）。

## 12. 政策更新与联系方式

- 本政策可能随功能变化更新；更新版本将在 `{{隐私政策网址}}` 发布，仓库现行双语政策 `~/Developer/Personal/tracing-table-xr/PRIVACY.md` 的提交历史记录变更（来源：`PRIVACY.md` 第 60–62 行）。
- 运营主体：{{发行主体}}（提审前须填写为 PICO 开发者账号认证的主体全称，并与商店隐私政策 URL 页面主体一致；平台硬性要求见看板合规核查 `docs/compliance/wordspace.md` 第 26 行）。
- 联系邮箱：{{联系邮箱}}（提审前填写可收信的隐私联系邮箱；仓库 `vibelab.yaml` 第 69 行注明当前不填 contact_email，反馈走 GitHub Issues）。
- 生效日期：{{生效日期}}。
- 公开反馈渠道：<https://github.com/Boulea7/tracing-table-xr/issues>（仓库地址来自 `vibelab.yaml` 第 73 行 `repo_url` 与 git remote；2026-12-04 实测公开可访问）。提交 Issue 时请勿附上个人敏感信息（来源：`PRIVACY.md` 第 57 行）。
- 商店表单需分别提交中文政策 URL（中国大陆渠道）与英文政策 URL（非中国大陆渠道），并另备用户协议 URL（来源：`docs/compliance/wordspace.md` 第 29 行）。

## 13. 提审前待核 / 待办清单（草稿状态）

1. 替换全部占位符：`{{生效日期}}`、`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{适龄分级}}`；中文 URL 填 PICO 中国控制台、英文 URL 填全球控制台（来源：`docs/compliance/wordspace.md` 第 29 行）。
2. 发行方在浏览器逐字核对 PICO 官方隐私政策中相机 / 空间数据 / SDK 条款（第 5、6、9 节标注「待核」处），并决定是否在本政策增加 PICO 数据处理摘要链接。
3. 建议在应用内增加「隐私政策」入口（当前源码与资源无任何隐私页 / 文案，见 D21），或在商店审核说明中给出政策 URL；任何功能增删（尤其若新增 FileProvider / 文件导出 / 网络能力）后同步修订本稿与 `PRIVACY.md`。
4. 修复公开仓库 CI：HEAD `6ea99bb` 的 CI 运行在「Set up Android SDK」步骤失败（run 47282548710，2026-12-04），Gradle 构建未执行；提审前让 CI 全绿，并用最终 release 签名包重新执行 `aapt2 dump permissions` 与依赖树复核。本稿权限事实基于 2026-12-04 本地源码、debug APK 与未签名 release APK 实测；本地 `./gradlew --offline testDebugUnitTest assembleDebug assembleRelease` 通过、27 个 JVM 用例 0 失败（来源：`README.md` 第 78–91 行；`vibelab.yaml` 第 70 行 review_notes）。
5. 真机复验项（不影响本政策的代码事实，但影响商店描述口径）：SPATIAL_DATA 授权流程、真实纸面三点标定精度与漂移、W2 第二窗口真机同屏、U 盘持久授权断开重连；`README.md` 第 89–99 行与 `docs/SOAK_CHECKLIST.md` 已列协议。
6. 冻结提交：本地 HEAD 与 `origin/main` 均为 `6ea99bb28a51880a77f5bd21aff8faca2c2f8892`（2026-12-04 `git ls-remote` 实测一致）；网页表单需按 `vibelab.yaml` 第 75–76 行填写冻结的 40 位 SHA，正式 release 签名与 SHA-256 由仓库外脚本完成。
7. 本稿为 store-kit 看板证据版草稿；正式上架文案应与仓库 `PRIVACY.md`（中英双语）保持一致。

---

# Part 2　English (Draft Policy Text)

> Evidence-annotated bilingual draft for the PICO Vibe Lab / PICO Space Program store kit. Chinese text above is the primary draft; this Part is its full English translation plus the English checklist. Placeholders `{{Effective Date}}` / `{{Operator Entity}}` / `{{Contact Email}}` / `{{Privacy Policy URL}}` / `{{Age Rating}}` must be replaced before submission. Unless noted, source paths are relative to the local repository `~/Developer/Personal/tracing-table-xr/`. The source ledger is at the end of this document.

## 1. Summary

1. Tracing Table runs fully offline: the manifest does not declare `INTERNET`; the app source contains no network client, Socket or WebView loading code; the dependency list contains no analytics, crash-reporting, advertising, statistics or push SDK; there is no account system (Source: full `app/src/main/AndroidManifest.xml`; a 2026-12-04 full-tree search of `app/src/main/kotlin` for `HttpURLConnection`, `OkHttpClient`, `java.net`, `Socket`, `WebView`, `Firebase`, `analytics`, `Crashlytics`, `Bugly`, `umeng` and `sentry` returned no matches; dependencies in `app/build.gradle.kts` lines 46–61).
2. The only business permission is the PICO spatial-data permission `com.picovr.permission.SPATIAL_DATA`. The release/debug merged manifests and `aapt2 dump permissions` on both APKs show only that permission plus the signature-level `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` auto-generated by AGP/AndroidX (Source: `AndroidManifest.xml` line 9; release merged manifest lines 16 and 18–22; on 2026-12-04 build-tools 37.0.0 `aapt2` produced identical output for `app/build/outputs/apk/debug/app-debug.apk` and `app/build/outputs/apk/release/app-release-unsigned.apk`).
3. We do not request camera (`CAMERA`), microphone, broad storage or location permissions, and the app calls no camera/recording/sensor capture APIs. The colored passthrough is composited by the PICO system Mixed Stage; the app consumes only plane geometry and head pose (Source: `AndroidManifest.xml` lines 4–9; a 2026-12-04 search of `app/src/main` for `android.hardware.camera`, `CameraManager`, `CameraDevice`, `CameraCaptureSession`, `ImageReader`, `SensorManager`, `RECORD_AUDIO`, `MediaRecorder` and `AudioRecord` returned no matches).
4. The reference image you choose is decoded on-device into an in-memory bitmap for preview and spatial overlay. **The app never copies image bytes into app-private storage, never writes image files and never uploads them.** The only persisted user-related state is the `content://` URI string of the last selected document, saved in app-private `SharedPreferences("reference")` only when the document provider grants a persistent read grant (Source: `ReferenceImage.kt` lines 25, 35–57 and 59–63 and 130–142; the only `getSharedPreferences` call in `app/src/main/kotlin` is line 63; searches for `filesDir`, `cacheDir`, `openFileOutput`, `FileOutputStream` and `writeBytes` found no image writes).
5. Images delivered through the system share sheet / Open-with (`ACTION_SEND` / `ACTION_VIEW`) are used for this run only; the app neither requests nor stores a persistent grant for them. Replacing the image or explicitly switching back to the bundled ginkgo drawing releases the old persistent read grant (`releasePersistableUriPermission`) and removes the stored URI (Source: `ReferenceImage.kt` lines 83–85, 93–101, 117 and 130–146; `TracingApp.kt` lines 89–97).
6. Plane triangles and head pose exist only in process memory while the calibration Stage is running, used for 3-corner picking, pose-freshness checks and stale-overlay invalidation; they are never written to disk, never leave the device and are never shared. Opacity/scale/rotation adjustments and calibration progress are in-process state and are not persisted across sessions (Source: `TraceTracking.kt` lines 103–122 and 124–212; `TraceGeometry.kt` lines 20–29; `TraceSession.kt` lines 95–154; `docs/SPEC.md` line 145).
7. The app **does not declare or use a FileProvider** and has no export/share-file feature. The only ContentProviders in the merged manifest are the PICO Spatial UI `SpatialUIProvider` and the AndroidX `InitializationProvider`, both `exported="false"` (Source: the source `AndroidManifest.xml` has no `<provider>`; release merged manifest lines 98–102 and 132–145; `app/src/main/res/` contains only `drawable`, `mipmap-xxxhdpi`, `values`, `values-zh` and `drawable-nodpi` — no `xml/` directory or file-paths config; a 2026-12-04 source search for `FileProvider` returned no matches).
8. You can revoke the Spatial Data permission in system settings, clear app data or uninstall the app; `android:allowBackup="false"` excludes app data from Android backup (Source: `AndroidManifest.xml` line 13; `TracingApp.kt` lines 159–164; `PRIVACY.md` lines 35 and 41).
9. Operator and contact: {{Operator Entity}}; privacy contact email {{Contact Email}}; effective date {{Effective Date}}; official policy URL {{Privacy Policy URL}} (placeholders to be filled). The current public feedback channel is the GitHub issue tracker: <https://github.com/Boulea7/tracing-table-xr/issues> (on 2026-12-04 `curl -L` returned HTTP 200; `gh repo view Boulea7/tracing-table-xr` confirms `visibility=PUBLIC` and `pushedAt=2026-12-04T06:35:39Z`).

## 2. Operator and Scope

- This policy is issued by {{Operator Entity}} and applies to Tracing Table (package `dev.spacepro.tracing`, version 0.1.2 / versionCode 3) distributed on the PICO store and to the hosted policy page at {{Privacy Policy URL}}; the current bilingual policy in the repository is `PRIVACY.md` (Source: `PRIVACY.md` lines 1–8 and 66–78; `app/build.gradle.kts` lines 12 and 16–17).
- Covered entry points: (a) the bundled original ginkgo line drawing; (b) images you choose through the system file picker (Storage Access Framework, `Intent.ACTION_OPEN_DOCUMENT` / `ActivityResultContracts.OpenDocument`, type `image/*`) from local storage, USB drives or document providers; (c) images sent by other apps via Android Open-with (`ACTION_VIEW`, `content://` + `image/*`) or Share (`ACTION_SEND`, `image/*`) (Source: `AndroidManifest.xml` lines 40–54; `TracingApp.kt` lines 108–116 and 89–97).
- The app has no registration/login, no server account, no payment and no social features; we do not collect your name, phone number, email address or device identifiers. If you contact us through the public repository issue tracker, that platform's own terms apply; please do not paste passwords, tokens or other sensitive information into issues (Source: `PRIVACY.md` lines 42 and 57; `vibelab.yaml` line 69 note that no contact_email is filled and feedback runs through GitHub Issues).
- The app currently has no in-app privacy page: a 2026-12-04 search for `隐私`/`privacy`/`Privacy` in `app/src/main/kotlin` and `app/src/main/res` returned no matches; resource strings are only the app names `Tracing Table` (`res/values/strings.xml`) and `描图台` (`res/values-zh/strings.xml`). The hosted store privacy URL is therefore the formal entry point; adding an in-app privacy entry is recommended before submission (see Section 13).
- This policy does not cover the privacy practices of the PICO platform, the Android system or other third-party apps (including cloud-drive providers and the gallery/file manager that sends an image); see Section 9 for PICO platform terms.

## 3. Permission-by-Permission Purpose and Auto-Merged Permissions

### 3.1 Declared in the source manifest (`app/src/main/AndroidManifest.xml`, 77 lines)

| Permission / declaration | Type | Requested? | Purpose | Evidence lines |
| --- | --- | --- | --- | --- |
| `com.picovr.permission.SPATIAL_DATA` | PICO runtime spatial-data permission | Yes, the only business permission; requested via the system dialog at runtime | After entering the Mixed passthrough Stage, obtains indexed plane geometry (`PlaneTrackingManager`) and head pose (`HMDTrackingProvider`) for 3-corner calibration, reticle ray hits, paper-frame construction and overlay invalidation; not used to read camera frames | `AndroidManifest.xml:9`; constant `TracingApp.kt:46`; request `TracingApp.kt:130-136,167`; granted checks `:155,187`; consumption `TraceTracking.kt:125,162,175,177-179` |
| `android.hardware.vr.headtracking` (`required="false"`, `version="1"`) | `<uses-feature>` hardware declaration, not a permission | Declared | Indicates optional head-tracking hardware; the app installs on devices without it and shows a degradation message | `AndroidManifest.xml:4-7`; merged manifest lines 11–14 |
| `android:allowBackup="false"` | Backup flag | Backup disabled | App-private data is excluded from Android cloud backup/migration | `AndroidManifest.xml:13`; merged manifest line 26 |
| `android.permission.INTERNET` | Network permission | **Not declared** | None; fully offline with no network requests | Absent from source and merged manifests and aapt2 output |
| `android.permission.CAMERA` | Camera permission | **Not declared** | None; passthrough is composited by the PICO system Mixed Stage; no camera APIs in source | Source manifest; camera-API search no matches (Section 1 item 3) |
| `RECORD_AUDIO` / `MediaRecorder` / `AudioRecord` | Microphone / recording | **Not declared** | None; no recording and no audio resources in `res/` | Source manifest; source search no matches |
| `READ/WRITE_EXTERNAL_STORAGE`, `READ_MEDIA_IMAGES` etc. | Storage permissions | **Not declared** | No broad storage access; images are read on demand via the single SAF/share `content://` document | Source manifest; `ReferenceImage.kt:47-57` |
| `ACCESS_FINE/COARSE_LOCATION` | Location permissions | **Not declared** | No location feature | Source manifest |
| Contacts, phone, SMS, calendar, sensors, etc. | Other permissions | **Not declared** | No corresponding feature | Source manifest; merged permission list has only two entries (3.2) |

### 3.2 Auto-merged permissions and APK verification

- The release merged manifest lists exactly two `<uses-permission>` entries: line 16 `com.picovr.permission.SPATIAL_DATA` and line 22 `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`; lines 18–20 declare the matching `<permission android:protectionLevel="signature" />`. The latter is auto-generated by AGP/AndroidX for the app's internal dynamic broadcast receivers; it is a signature-level permission, not a user-facing runtime grant, and the app collects no data through it (Source: release merged manifest lines 18–22; identical in the debug merged manifest; `PRIVACY.md` lines 15–17).
- On 2026-12-04, `aapt2 dump permissions` (Android SDK build-tools 37.0.0) on both `app/build/outputs/apk/debug/app-debug.apk` and `app/build/outputs/apk/release/app-release-unsigned.apk` printed only the SPATIAL_DATA uses-permission plus the DYNAMIC_RECEIVER permission/uses-permission. The release APK is unsigned; release signing is applied later by a script outside the repository (Source: `README.md` lines 65–72; `vibelab.yaml` lines 13–15 and 92).
- Other merged components (none are permission requests): `com.pico.spatial.ui.design.SpatialUIProvider` (authority `dev.spacepro.tracing.com.pico.spatial.ui.design.SpatialUIProvider`, `exported="false"`, merged lines 98–102); `androidx.startup.InitializationProvider` (`exported="false"`, Emoji2/Lifecycle/ProfileInstaller initializers, lines 132–145); `androidx.profileinstaller.ProfileInstallReceiver` (`exported="true"` but guarded by `android:permission="android.permission.DUMP"`, lines 147–165); `com.pico.spatial.ui.platform.stub.SpatialStubActivity` (`exported="false"`, lines 104–107); optional `<uses-library>` entries for `androidx.window.extensions` and `androidx.window.sidecar` with `required="false"` (lines 125–130).
- The app's own `TracingActivity` (`.TracingActivity` in the source manifest) is `exported="true"` with `launchMode="singleTask"` and three intent-filters: MAIN/LAUNCHER (lines 40–43), VIEW `content` + `image/*` (lines 45–49), SEND `image/*` (lines 50–54); `TracingApplication` is the Application class (lines 11–12).

## 4. Reference Images, SAF Document Grants and Persistent Grants (Key Check)

### 4.1 Three image sources

- **Bundled ginkgo line art**: an original ginkgo vector drawing ships at `app/src/main/res/drawable/calibration_leaf.xml` (500×500 viewport, ink color `#23756a`), generated offline from the physically sized 100×100 mm `calibration/ginkgo.svg` by `calibration/prepare_reference.py`; at runtime `bundledReference()` draws the drawable into a 900×900 ARGB_8888 bitmap named `银杏校准图` ("Ginkgo calibration image"). It works without choosing any image (Source: `ReferenceImage.kt` lines 27–33; `calibration/prepare_reference.py` lines 1–26; `calibration/ginkgo.svg`; `PRIVACY.md` line 23; `README.md` line 32).
- **SAF picker**: the pick button registers `rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument())` and launches with `arrayOf("image/*")`; the callback calls `library.open(uri, save = true)`. The picker can browse Photos, files, USB drives and cloud document providers; if no document app can open the picker, the UI shows "The system file picker could not be opened; you can share an image from the Files app" (Source: `TracingApp.kt` lines 108–116).
- **System share / Open-with**: `TracingActivity.openSharedImage` runs from `onCreate` (only when `savedInstanceState == null`) and `onNewIntent`: `ACTION_VIEW` uses `intent.data`; `ACTION_SEND` uses `EXTRA_STREAM` with a fallback to the first `clipData` item; it then calls `library.open(uri, save = false)` (Source: `TracingApp.kt` lines 77–97; intent-filters at `AndroidManifest.xml` lines 45–54).

### 4.2 Scope of the ACTION_OPEN_DOCUMENT grant

- SAF `OpenDocument` returns the single `content://` document you explicitly selected in the system picker, with a read grant for this process; the app never scans or lists directories or media collections and holds no storage permission. The decode entry `decodeReference` requires `uri.scheme == "content"` and rejects anything else with "Please choose an image from the system files" (Source: `ReferenceImage.kt` lines 47–48 and 103–107; `PRIVACY.md` line 24).
- Reading uses `ContentResolver` + `ImageDecoder.createSource(resolver, uri)` on `Dispatchers.IO`; decode parameters scale so the long edge is at most 2048 px (`minOf(1.0, 2048.0 / max(w,h))`), use `ALLOCATOR_SOFTWARE`, target sRGB and require positive width/height (Source: `ReferenceImage.kt` lines 35–45 and 114).
- The display name is queried via `OpenableColumns.DISPLAY_NAME`, stripped of control characters and truncated to 160 characters, falling back to "参考图片" ("Reference image"); the name lives only in the in-memory `TraceReference.name` for UI display and is never written to a file (Source: `ReferenceImage.kt` lines 25 and 51–56).
- Decode failure (corrupt/unsupported/unreadable provider) keeps the current reference and shows source-specific guidance: a remembered document that cannot be read prompts "The last reference image cannot be read. Check the file location or reconnect the USB drive."; a pick/share failure prompts "This image cannot be read. Please choose another local image or a file on a connected USB drive." (Source: `ReferenceImage.kt` lines 119–127).

### 4.3 Persistable read grants and release

- Only the SAF pick path (`Source.Picker`, `save=true`) calls `rememberDocument(uri)` after a successful decode; the share path (`Source.Share`, `save=false`) does not (Source: `ReferenceImage.kt` lines 83–85 and 117).
- `rememberDocument` calls `resolver.takePersistableUriPermission(uri, Intent.FLAG_GRANT_READ_URI_PERMISSION)` inside `runCatching`: on success (providers supporting persistent grants, including most SAF/USB providers) it stores the URI string in `SharedPreferences("reference", Context.MODE_PRIVATE)` under key `document`; on failure (single-read-only provider) it removes the key and keeps only the session bitmap — the code comment states "Some document providers allow a single read only. Keep its decoded bitmap for this session." (Source: `ReferenceImage.kt` lines 63 and 130–138).
- Startup restore: the `ReferenceLibrary` initializer calls `retryDocument()`; if `document` exists it sets `awaitingDocument=true` and re-decodes as `Source.Remembered`; success shows the last image, failure shows the `MissingReference` screen with Retry / Pick image / Use ginkgo sample buttons (Source: `ReferenceImage.kt` lines 75–91; `TracingApp.kt` lines 144–149). After reconnecting a USB drive, tapping Retry re-runs this path (`README.md` line 30).
- Grant release paths: (1) choosing the bundled sample calls `useBundledReference()`, which removes the `document` key and calls `releaseDocument` on the old URI (`ReferenceImage.kt` lines 93–101); (2) picking a new image records `previous` and releases the old grant when the URI differs or the new grant was not retained (lines 135–141); (3) `releaseDocument` wraps `ContentResolver.releasePersistableUriPermission(uri, FLAG_GRANT_READ_URI_PERMISSION)` in `runCatching` so a dead provider cannot crash (lines 144–146).
- The persistent grant and URI string are managed by the Android system and the app's private preferences respectively; clearing app data or uninstalling deletes the SharedPreferences and all held grant records but never deletes your original photos, images or USB files (Source: `PRIVACY.md` line 41; `README.md` line 120).
- Cloud-provider boundary: if you select a cloud-drive provider, the file is provided and transmitted by that cloud app under its own policy; Tracing Table only reads the selected file locally and never accesses the cloud account (Source: `PRIVACY.md` line 28).

### 4.4 Are images copied, written to disk or transmitted? (Conclusion)

- Unlike the sibling TraceSpace app, Tracing Table **does not copy imported images into `filesDir` or any private file**. The only persistence API in the whole source set is the `SharedPreferences("reference")` call at `ReferenceImage.kt` line 63, storing a URI string only; image bytes are decoded into an in-memory `Bitmap` (`TraceReference.bitmap`, line 25) and drawn by `TraceScene`'s Canvas `drawBitmap` onto the spatial panel (`TraceScene.kt` lines 127–136), then released when the process ends.
- Structural guarantee: the APK declares no `INTERNET` permission, so the Android framework denies the app process any network connection; the source has no networking client calls; dependencies contain no upload or analytics SDK (Source: Sections 1 item 4 and 5; `docs/SPEC.md` lines 143–144).
- **FileProvider check conclusion: there is no FileProvider in this app.** The source manifest declares no `<provider>`, `app/src/main/res/` has no `xml/` directory or `*file_paths*.xml`, the source never references `androidx.core.content.FileProvider`, and the app has no export/share-file feature (unlike TraceSpace's calibration-sheet share). The merged manifest's providers are PICO/AndroidX internal components (Section 3.2) and do not expose user files. If a future version adds export or sharing, a FileProvider configuration and this policy must be added first.

## 5. Network and Analytics Check

- Permission layer: the source manifest, merged manifests and both APKs' `aapt2 dump permissions` output contain no `INTERNET` (Section 3).
- Code layer: a 2026-12-04 search of `app/src/main/kotlin` for `HttpURLConnection`, `OkHttpClient`, `okhttp3`, `java.net` (including `Socket`), `HttpUrl`, `Retrofit`, `Volley`, `WebView`/`loadUrl`, `io.ktor` and `com.google.firebase` found no imports or calls; no Kotlin source contains any `http://`/`https://` string (the only `http://schemas.android.com/...` occurrences are XML namespace declarations in `AndroidManifest.xml` line 2 and `calibration_leaf.xml` line 1).
- Dependency layer: `app/build.gradle.kts` lines 46–61 list only `androidx.core:core-ktx`, `androidx.annotation`, `androidx.activity:activity-compose:1.10.1`, JUnit/AndroidX Test (test scope) and the seven PICO Spatial BOM 6.3.4 modules (core, foundation, ui.platform, ui.foundation, ui.design, ui.sense, ui.tracking); `gradle/libs.versions.toml` lines 1–21 contain no analytics, crash, advertising, push or hot-fix library.
- Build-time networking: Gradle repositories are google(), mavenCentral(), gradlePluginPortal() and the PICO Volcengine Maven mirror `https://artifact.bytedance.com/repository/Volcengine`, used only to resolve dependencies at build time; with cached dependencies the build runs `--offline` (Source: `settings.gradle.kts` lines 3–23; `README.md` lines 53 and 62–66). This is a build-chain activity, not runtime behavior of the app.
- CI: `.github/workflows/ci.yml` runs a Python syntax check and `:app:testDebugUnitTest :app:assembleRelease` on GitHub Ubuntu runners on push to `main`/pull requests and uploads artifacts; it is build automation, is not packaged into the APK and does not run on user devices. On 2026-12-04 the latest public CI run (id `47282548710`, HEAD `6ea99bb`) failed at the "Set up Android SDK" step and the Gradle steps never ran; this is a CI environment/tooling failure. Local offline builds and 27 passing JVM tests are recorded in `README.md` lines 78–87; CI should be greened and the final signed package re-checked before submission (Section 13).
- Platform SDK boundary (to be verified): the PICO Spatial SDK 6.3.4 is packaged as binary AARs; any internal network/telemetry behavior cannot be audited from this repository's source. The app's own code does not send images or calibration data through the SDK. PICO system services and the SDK are governed by the PICO official privacy policy: <https://www.picoxr.com/cn/legal/privacy-policy> (Mainland China) and <https://www.picoxr.com/legal/privacy-policy> (Global); both returned HTTP 200 via `curl -L` on 2026-12-04. The pages are script-rendered and their camera/spatial/SDK clauses were not verbatim reviewed; the operator should review them in a browser before submission (Source: `PRIVACY.md` lines 34 and 47; `THIRD_PARTY_NOTICES.md` lines 57–66).

## 6. Whether Spatial Positioning Data Leaves the Device (Key Check)

- Permission gating: the Mixed Stage `TracePaperStage` (`Immersion(0,0,100)`, `StageStyle.Mixed`) opens only when the Calibrate button finds `checkSelfPermission("com.picovr.permission.SPATIAL_DATA") == PERMISSION_GRANTED`; the first request uses `ActivityResultContracts.RequestPermission()`; after a prior denial the same button opens the app's system settings page via `Settings.ACTION_APPLICATION_DETAILS_SETTINGS` (Source: `TracingApp.kt` lines 117–136 and 153–172; Stage assembly lines 70–72).
- Sources and uses: `TraceTracking.collectRoom()` creates a `HMDTrackingProvider` with a `DataListener<HMDTrackingData>` caching the latest head sample with an `SystemClock.elapsedRealtime()` observation time; subscribes to `PlaneTrackingManager.subscribeAnchorUpdate` and calls `PlaneTrackingManager.start()`, taking an initial `loadAllAnchors()` snapshot with a 3500 ms timeout; the main loop ticks every 50 ms in `updateTarget`, takes the head pose position and forward/right/up rotation vectors and runs the vendored `nearestSurfaceHit(origin, forward, faces, 8f)` ray-triangle intersection within 8 m to drive the open-center reticle; the 1-second countdown's final tick calls `tracker.mark()` to record the paper's top-left, top-right and bottom-left corners and build the metric paper frame (Source: `TraceTracking.kt` lines 124–202 and 214–242; `TracingApp.kt` lines 212–219; `TraceGeometry.kt` `PaperRegistration` from line 42).
- Invalidation constants (grep-able): `MaxPoseAgeMs = 300L` (`TraceGeometry.kt` lines 22 and 24–26); `surfaceMoved` accepts basis-vector distances in `0f..0.001f` (1 mm, line 28); point-coverage tolerance is 0.001 m (line 39); edge lengths are bounded by `MinEdgeM = 0.02f` (2 cm) and `MaxEdgeM = 3f` (3 m) (lines 20–21; Chinese copy in `TraceSession.kt` lines 71–79).
- Destination: **it does not leave the device and is not written to disk.** Anchor UUIDs, transform basis vectors, vertices/index triangles, head samples, the three marks and `PaperFrame` are process-memory state in `TraceTracking` (`TraceTracking.kt` lines 54–57) and `TraceSession` (`TraceSession.kt` lines 95–117). On lifecycle STOPPED/dispose the stage calls `tracker.reset()` and the `run()` finally block cancels subscriptions, removes the head listener, stops the head provider and `PlaneTrackingManager`, and clears the room tables (`TracingApp.kt` lines 188–195; `TraceTracking.kt` lines 77–81 and 203–211). `TraceSession` only mirrors live progress/centimeter sizes to the console window and HUD and is not persisted (`TraceSession.kt` lines 82–94 and 139–153). `docs/SPEC.md` line 145 states plane triangles and head pose are used in memory only for intersection and rendering, never written to disk or logged out.
- Denial/revocation degradation: without permission the Stage effect never runs `tracker.run()` (`TracingApp.kt` lines 196–198); inside the Stage a revoked permission shows "Spatial data permission is off; exit and re-authorize" (line 224); the picker denial callback shows "Spatial data permission is required. Tap Calibrate again to open system app settings." (line 134). Picking/previewing images, the bundled line art, SAF/share import and the calibration console keep working; the app never offers fake manual-coordinate calibration (Source: `PRIVACY.md` line 35; `docs/SPEC.md` lines 46 and 52).
- To be verified: PICO system-side handling of `SPATIAL_DATA` is governed by the PICO official privacy policy and permission documentation (URLs in Section 5). This policy describes only Tracing Table's own processing. The PICO plane-detection documentation <https://developer.picoxr.com/document/spatial-sdk/plane-detection/> returned HTTP 200 on 2026-12-04 (cited at `README.md` line 44).

## 7. Permission and Data-Flow Checklist (Item-by-Item Evidence)

### 7.1 Permission checklist

| # | Check item | Method and evidence (file : line) | Result |
| --- | --- | --- | --- |
| P1 | Source manifest business permission | `app/src/main/AndroidManifest.xml:9` — only `com.picovr.permission.SPATIAL_DATA` | One business permission |
| P2 | Auto-merged permission | Release merged manifest lines 18–22 adds signature-level `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` (`<permission protectionLevel="signature">` + `<uses-permission>`) | AGP/AndroidX-generated, not a user grant |
| P3 | APK permission verification | 2026-12-04 `aapt2 dump permissions` (build-tools 37.0.0) on debug and release-unsigned APKs prints only P1+P2 | Matches source and merged manifest |
| P4 | INTERNET | Absent from source/merged manifests and aapt2 output; grep finds no declaration | Not declared; no network possible |
| P5 | CAMERA | Not in manifest; grep for camera APIs in `app/src/main` no matches | Not declared; no camera API |
| P6 | Microphone/recording | No `RECORD_AUDIO`; searches for `MediaRecorder` and `AudioRecord` no matches; no audio resources | Not declared; no recording |
| P7 | Storage permissions | No `READ/WRITE_EXTERNAL_STORAGE` or `READ_MEDIA_*`; images via SAF/share content URIs | No broad storage access |
| P8 | Location | No `ACCESS_*_LOCATION` | Not declared; no location |
| P9 | Head-tracking feature | `AndroidManifest.xml:4-7` `uses-feature … required="false"` | Optional hardware declaration |
| P10 | Backup | `AndroidManifest.xml:13` `allowBackup="false"` | No system backup |
| P11 | Runtime request flow | `TracingApp.kt:130-136` (permission callback), `:155-171` (granted → Stage; previously denied → settings; first time → dialog) | SPATIAL_DATA managed via system dialog/settings |
| P12 | Exported components | `AndroidManifest.xml:35-54` `TracingActivity exported="true"` with MAIN/LAUNCHER and VIEW/SEND `image/*`; all other merged components `exported="false"` (merged :98-107, 132-145); ProfileInstallReceiver guarded by `android.permission.DUMP` (:147-165) | Only launch/image-receipt entry is external |
| P13 | FileProvider | No `<provider>` in source manifest; no `res/xml/`; grep `FileProvider` no source hits; merged manifest has no `androidx.core.content.FileProvider` | No FileProvider and no file-export/share feature |

### 7.2 Data-flow checklist

| # | Check item | Method and evidence (file : line) | Result |
| --- | --- | --- | --- |
| D1 | Picker entry | `TracingApp.kt:108-116` `OpenDocument()` + `launch(arrayOf("image/*"))` | System picker only; no self-browsing |
| D2 | Document URI validation | `ReferenceImage.kt:48` requires `content` scheme; `:104-107` rejects others | Only content documents handled |
| D3 | Document read | `ReferenceImage.kt:49-50` ContentResolver + `ImageDecoder.createSource`; `:114` IO decode | Reads the single selected document on demand |
| D4 | Decode bounds | `ReferenceImage.kt:35-45` long edge ≤2048, software allocator, sRGB, positive dimensions | On-device decode only |
| D5 | File name handling | `ReferenceImage.kt:51-56` `OpenableColumns.DISPLAY_NAME`, control chars stripped, 160-char cap | In-memory display only |
| D6 | Persistent grant request | `ReferenceImage.kt:130-134` `takePersistableUriPermission(uri, FLAG_GRANT_READ_URI_PERMISSION)` in runCatching | SAF pick path only (`save=true`, `:83-85,117`) |
| D7 | Persistent URI storage | `ReferenceImage.kt:63` `SharedPreferences("reference", MODE_PRIVATE)`; `:88,136-138` key `document`; removed if grant fails | Private prefs hold a URI string only, no image bytes |
| D8 | Startup restore | `ReferenceImage.kt:75-77` init `retryDocument()`; `:87-91` read prefs and re-decode as Remembered; `TracingApp.kt:144-149` retry/pick/sample UI | Last document/USB re-readable |
| D9 | Grant release | `ReferenceImage.kt:93-101` sample switch removes key and releases; `:139-141` new image releases old grant; `:144-146` `releasePersistableUriPermission` | Old grant released on change/sample switch |
| D10 | Share path not persisted | `TracingApp.kt:89-97` VIEW/SEND → `open(uri, save=false)`; `ReferenceImage.kt:84` Source.Share; `:117` only Picker remembers | Shared URI is session-only |
| D11 | Image bytes on disk | No image writes via `filesDir/cacheDir/openFileOutput/FileOutputStream/writeBytes` in `app/src/main/kotlin`; only storage API is SharedPreferences (`ReferenceImage.kt:63`); bitmap is in-memory (`:25`); rendered at `TraceScene.kt:127-136` | Images stay in device memory; no copy |
| D12 | Image network/upload | No INTERNET (P4); no network code (Section 5); no upload SDK (`build.gradle.kts:46-61`) | Never uploaded or leaving device |
| D13 | Network client code | No imports/calls of `HttpURLConnection/OkHttpClient/java.net/Socket/WebView/Retrofit/Volley/ktor`; no http(s) strings in Kotlin | Zero networking code in the app |
| D14 | Analytics/ads/crash SDK | Dependency block and `libs.versions.toml:1-21` contain no Firebase/analytics/Crashlytics/Bugly/Umeng/Sentry/ads/push; source grep none | No third-party data SDK |
| D15 | Spatial data content | `TraceTracking.kt:125-129` HMD pose; `:162-175` plane subscription/start; `:258-285` anchor basis/vertices/indices; `:227` 8 m ray hit | Plane geometry + head pose only, no camera frames |
| D16 | Spatial data destination | In-memory state only (`TraceTracking.kt:54-57`; `TraceSession.kt:96-117`); reset/stop/clear on lifecycle end (`TracingApp.kt:188-195`; `TraceTracking.kt:203-211`); no file/network calls | Not written to disk; never leaves device |
| D17 | Invalidation rules | `TraceGeometry.kt:20-29,39` (300 ms pose, 1 mm baseline, 1 mm coverage, 2 cm–3 m edges); `TraceTracking.kt:244-256,274-283` | Stale/lost tracking clears overlay |
| D18 | Permission denial degradation | `TracingApp.kt:130-136,159-164,221-225`; picker path independent of SPATIAL_DATA | Picking/preview/bundled art work; calibration blocked with guidance |
| D19 | Account/server | No login/account/backend URL in source; `PRIVACY.md:42` no account, server, export or sync | No account data collection |
| D20 | Backup and clearing | `AndroidManifest.xml:13` allowBackup=false; system Clear data/uninstall removes SharedPreferences and all private state (`PRIVACY.md:41`) | No backup residue; original files untouched |
| D21 | In-app privacy entry | Grep `隐私/privacy` in `app/src/main/kotlin` and `res` no hits; no PrivacyScreen | No in-app privacy page yet; hosted URL is the formal entry (to add) |
| D22 | Public repo/policy reachability | `git remote -v` origin = `https://github.com/Boulea7/tracing-table-xr.git`; `git ls-remote origin HEAD` = `6ea99bb28a51880a77f5bd21aff8faca2c2f8892` = local HEAD; `gh repo view` PUBLIC; curl repo and /issues HTTP 200 (2026-12-04) | Source and issue channel publicly verifiable |

## 8. On-Device Data Inventory

| Data | Location | Contents | Contains your images? | Source |
| --- | --- | --- | --- | --- |
| Last document URI | `SharedPreferences("reference")` (`MODE_PRIVATE`), key `document` | The `content://` URI string of the last SAF-selected document; written only when a persistent grant succeeds | No (a URI reference; the provider-encoded path may include a file name) | `ReferenceImage.kt:63,88,136-138` |
| Persistent read grant | Android system URI-grant management held by the app | `FLAG_GRANT_READ_URI_PERMISSION` persistent read grant for that document | — | `ReferenceImage.kt:132-134` |
| Decoded reference | In-process memory `TraceReference.bitmap` / `.name` | ImageDecoder bitmap (sRGB, long edge ≤2048) and sanitized display name (≤160 chars) | Yes (the image you chose, in memory only) | `ReferenceImage.kt:25,35-57` |
| Bundled ginkgo art | `res/drawable/calibration_leaf.xml` (APK resource) → runtime 900×900 bitmap | Original vector ginkgo line art with a 100 mm calibration frame | No (original/procedural asset) | `ReferenceImage.kt:27-33`; `calibration/ginkgo.svg` |
| Calibration/adjustment state | In-process `TraceSession` | Default opacity 0.62, scale 1, rotation 0, visibility, corner count, status text, countdown, frame size in meters | No (geometry/preferences) | `TraceSession.kt:27-30,95-154` |
| Tracking room state | In-process `TraceTracking.room/faces` etc. | Anchor UUIDs, basis vectors, plane triangles, head samples, three marks V3, PaperFrame | No (spatial geometry) | `TraceTracking.kt:54-57,258-285` |
| App-private files | No image/data file writes (no `filesDir` writes) | — | — | Full source storage-API search |
| System backup | `android:allowBackup="false"` | None of the above is exported via backup | — | `AndroidManifest.xml:13` |

## 9. Third-Party Components, Licenses and Data Behavior

- **App license**: all application code and original artwork (the ginkgo line art `calibration/ginkgo.svg`, `artwork/paper.svg`, the pencil render script, the 3-layer icon sources) are released under the MIT License, Copyright (c) 2026 Boulea7 (Source: root `LICENSE` lines 1–3; `THIRD_PARTY_NOTICES.md` lines 52–55; `README.md` line 108).
- **Vendored geometry kernel**: `app/src/main/kotlin/dev/spacepro/measure/Geometry.kt` is a verbatim copy of the same file in `pico-space-pro-kit`'s `examples/spatial-measure` at source commit `114d087` (MIT, Copyright (c) 2026 Boulea7), with only a license/provenance header added; `TraceGeometry.kt` imports its `V3`, `PlanePatch`, `SurfaceHit`, `distanceMeters` and `nearestSurfaceHit`; the former Gradle external Sync task was removed and the file compiles as an in-tree source (Source: `THIRD_PARTY_NOTICES.md` lines 8–24; `README.md` lines 21 and 109; `app/build.gradle.kts` lines 42–44 comment). The repository is the standalone packaging of the `pico-space-pro-kit` `examples/tracing-table` example at commit `114d087` (`THIRD_PARTY_NOTICES.md` lines 3–6; `vibelab.yaml` lines 10–12).
- **PICO Spatial SDK 6.3.4**: Maven BOM `com.pico.spatial:bom:6.3.4` with modules `core`, `foundation`, `ui.platform`, `ui.foundation`, `ui.design`, `sense` and `tracking`; it provides window containers, the Mixed Stage, PlaneTracking, HMD tracking and Spatial Compose components. The manifest declares `pico.spatial.use_experimental_api=1` (required by SDK 6.3.4+ for experimental Spatial UI/SensePack APIs), and the merged manifest records `pico.spatial.sdk_version_string=6.3.4` (Source: `gradle/libs.versions.toml` lines 5 and 14–21; `app/build.gradle.kts` lines 53–60; `AndroidManifest.xml` lines 22–25; merged manifest lines 109–123). The SDK is a PICO-proprietary platform capability fetched at build time from the PICO Volcengine Maven mirror; PICO license and device terms apply, and its runtime data behavior is governed by the PICO privacy policy (URLs in Section 5; clauses to be verified by the operator).
- **AndroidX / Jetpack Compose / Kotlin / AGP**: `androidx.core:core-ktx:1.13.0`, `androidx.annotation:1.7.0`, `androidx.activity:activity-compose:1.10.1`, Kotlin 2.1.20, AGP 8.13.2, the Compose Compiler plugin; test-only JUnit 4.13.2 and AndroidX Test runner 1.7.0 / ext-junit 1.3.0. These are public open-source libraries (Apache-2.0/MIT etc.) providing framework capabilities and collect no app data (Source: `app/build.gradle.kts` lines 46–52; `gradle/libs.versions.toml` lines 1–12; `THIRD_PARTY_NOTICES.md` lines 57–66).
- **No third-party data SDKs**: the dependency tree contains no analytics, crash reporting, push, advertising, statistics or hot-fix component (Source: full dependency blocks above; checked 2026-12-04).
- **CI and build chain**: GitHub Actions (`.github/workflows/ci.yml`) runs tests and packaging and uploads artifacts only on repository push/PR; dependencies resolve at build time from Google Maven / Maven Central / Gradle Plugin Portal / the PICO Volcengine mirror; none of this is runtime data collection by the app.

## 10. Your Rights and Data Control

- Permission management: revoke Spatial Data at any time in PICO system Settings → Apps → Tracing Table → Permissions; after revocation, image picking/preview and the bundled line art keep working while calibration entry is unavailable; after a denial the in-app Calibrate button opens the app's system settings page directly (Source: `TracingApp.kt` lines 159–164; `PRIVACY.md` line 35).
- Document-authorization management: switching images or choosing the ginkgo sample inside the app releases the old document's persistent read grant and removes the stored URI; alternatively Clear app data in system settings or uninstall the app to erase the `SharedPreferences("reference")` URI and all app state in one action (Source: `ReferenceImage.kt` lines 93–101 and 144–146; `PRIVACY.md` line 41).
- Original files: the photos/images/USB files you choose remain managed by your document providers and file system; the app never deletes, moves or modifies original files (Source: `PRIVACY.md` lines 41 and 56).
- We hold no server-side copy of your data, so there is no server data access/correction/deletion request path to us; for questions or complaints about this policy, use Section 12.

## 11. Children

- Tracing Table is a general drawing/craft tool with no community, chat, public publishing, account or payment features and no collection of age or identity information; bundled content is original ginkgo line art and general drawing capability (Source: `PRIVACY.md` line 51; `vibelab.yaml` lines 45–47 tag `vibelab_server_vibe_app_tag_utility`, category `application`).
- If you are a minor, please use the headset and choose images under a guardian's guidance; the store age rating and guardian channel for the China store are the publisher's `{{Age Rating}}` field (Source: `PRIVACY.md` line 52).

## 12. Policy Updates and Contact

- This policy may be updated as features change; the updated version will be published at {{Privacy Policy URL}}, and changes are recorded in the commit history of the repository's bilingual `PRIVACY.md` at `~/Developer/Personal/tracing-table-xr/PRIVACY.md` (Source: `PRIVACY.md` lines 60–62).
- Operator: {{Operator Entity}} (before submission, fill in the full entity name certified for the PICO developer account; it must match the entity shown on the hosted policy page — a platform hard requirement cited in the kanban compliance note `docs/compliance/wordspace.md` line 26).
- Contact email: {{Contact Email}} (fill in a monitored privacy mailbox before submission; `vibelab.yaml` line 69 notes no contact_email is currently filled and feedback runs through GitHub Issues).
- Effective date: {{Effective Date}}.
- Public feedback channel: <https://github.com/Boulea7/tracing-table-xr/issues> (repository URL from `vibelab.yaml` line 73 `repo_url` and the git remote; verified publicly reachable on 2026-12-04). Please do not attach personal sensitive information to issues (Source: `PRIVACY.md` line 57).
- The store form requires separate Chinese-policy URL (Mainland China console) and English-policy URL (non-Mainland console), plus a user agreement URL (Source: `docs/compliance/wordspace.md` line 29).

## 13. Pre-Submission Verification Items (Draft Status)

1. Replace all placeholders: `{{Effective Date}}`, `{{Operator Entity}}`, `{{Contact Email}}`, `{{Privacy Policy URL}}`, `{{Age Rating}}`; submit the Chinese URL to the PICO China console and the English URL to the Global console (Source: `docs/compliance/wordspace.md` line 29).
2. The operator should review the PICO official privacy policy clauses on camera/spatial data/SDK in a browser (the "to be verified" notes in Sections 5, 6 and 9) and decide whether to add a PICO data-processing summary link.
3. Consider adding an in-app privacy entry (the current source/resources contain no privacy page or copy — see D21), or state the policy URL in the store review notes; whenever features change (especially any future FileProvider/file export or networking), revise this draft and `PRIVACY.md` together.
4. Fix the public CI: the CI run for HEAD `6ea99bb` (run 47282548710, 2026-12-04) failed at the "Set up Android SDK" step and the Gradle build never ran; make CI green before submission and re-run `aapt2 dump permissions` and the dependency-tree check on the final signed release package. The permission facts in this draft are based on the 2026-12-04 local source, the debug APK and the unsigned release APK; local offline `./gradlew --offline testDebugUnitTest assembleDebug assembleRelease` succeeded with 27 JVM cases and 0 failures (Source: `README.md` lines 78–91; `vibelab.yaml` line 70 review_notes).
5. Headset verification items (they do not change the code-level privacy facts but affect store copy): the SPATIAL_DATA grant flow on device, real paper three-corner accuracy and drift, W2 second-window on-device coexistence, and USB persistent-grant disconnect/reconnect; protocols are in `README.md` lines 89–99 and `docs/SOAK_CHECKLIST.md`.
6. Frozen commit: local HEAD and `origin/main` are both `6ea99bb28a51880a77f5bd21aff8faca2c2f8892` (verified by `git ls-remote` on 2026-12-04); the web form needs the frozen 40-character SHA per `vibelab.yaml` lines 75–76, and release signing/SHA-256 are handled by a script outside the repository.
7. This is the store-kit evidence-annotated draft; the final store text must stay consistent with the repository's bilingual `PRIVACY.md`.

---

## 来源台账 / Source Ledger（核查日期 2026-12-04）

本机项目 `~/Developer/Personal/tracing-table-xr/`（下文路径均相对该根）：

1. `app/src/main/AndroidManifest.xml`（77 行）— 唯一业务权限 `SPATIAL_DATA`（第 9 行）、headtracking uses-feature（第 4–7 行）、`allowBackup="false"`（第 13 行）、实验 API meta-data（第 22–25 行）、`TracingActivity` 导出与 MAIN/LAUNCHER、VIEW/SEND `image/*` intent-filter（第 35–54 行）、PICO 窗口容器 meta-data（第 56–74 行）；无 `<provider>`、无 INTERNET/CAMERA/存储/位置权限。
2. `app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml` 与 `…/debug/…` — 合并后仅两项 uses-permission（SPATIAL_DATA + 自动生成 DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION，第 16、18–22 行）；合并 Provider/Receiver（SpatialUIProvider 第 98–102 行、InitializationProvider 第 132–145 行、ProfileInstallReceiver 第 147–165 行）；PICO SDK 版本 meta-data（第 109–123 行）。
3. 构建产物实测：`app/build/outputs/apk/debug/app-debug.apk`、`app/build/outputs/apk/release/app-release-unsigned.apk`，2026-12-04 用 `/Users/ln/Library/Android/sdk/build-tools/37.0.0/aapt2 dump permissions` 实测权限输出仅上述两项。
4. `app/src/main/kotlin/dev/spacepro/tracing/ReferenceImage.kt`（147 行）— 内置 900×900 银杏位图（27–33）、ImageDecoder ≤2048/sRGB（35–45）、content URI 解码与文件名清洗（47–57）、`SharedPreferences("reference")`（63）、启动恢复（75–91）、`open(uri, save)` 与 Source 分流（83–128）、`takePersistableUriPermission`（130–142）、`releasePersistableUriPermission`（144–146）。
5. `app/src/main/kotlin/dev/spacepro/tracing/TracingApp.kt`（263 行）— Application 装配主窗口/校准窗/Stage（48–75）、`TracingActivity` 分享接收（77–97）、OpenDocument 选择器（108–116）、Stage 打开与权限请求/设置跳转（117–172）、PaperStage 权限门控与生命周期 reset（176–263）。
6. `app/src/main/kotlin/dev/spacepro/tracing/TraceTracking.kt`（295 行）— HMD/Plane 订阅、50 ms 循环、3500 ms 快照、8 m 求交、锚点三角形与 1 mm 基准判定、资源清理（36–295）。
7. `app/src/main/kotlin/dev/spacepro/tracing/TraceGeometry.kt` — 边限 0.02/3 m（20–21）、300 ms 头姿新鲜度（22–26）、1 mm 移动/覆盖容差（28、39）、`PaperRegistration` 三点标定。
8. `app/src/main/kotlin/dev/spacepro/tracing/TraceSession.kt`（154 行）— 纯进程内调节/进度状态与默认值（27–30、95–154），无持久化。
9. `app/src/main/kotlin/dev/spacepro/tracing/TraceScene.kt` — Canvas `drawBitmap` 本地渲染参考图（127–136）。
10. `app/build.gradle.kts`、`gradle/libs.versions.toml`、`settings.gradle.kts` — 版本 0.1.2/versionCode 3、SDK 35、arm64-v8a（8–20）；依赖块（46–61）；版本目录（1–21）；构建仓库含 PICO Volcengine 镜像（3–23）。
11. `PRIVACY.md`（78 行，中英双语现行政策）、`README.md`（128 行）、`vibelab.yaml`（110 行）、`THIRD_PARTY_NOTICES.md`（66 行）、`docs/SPEC.md`（第 140–146 行「数据与隐私边界」）、`calibration/ginkgo.svg` 与 `calibration/prepare_reference.py`、`app/src/main/res/values/strings.xml` 与 `values-zh/strings.xml`、`.github/workflows/ci.yml`。
12. Git 与公开平台核查（2026-12-04）：本机仓库 `origin` = `https://github.com/Boulea7/tracing-table-xr.git`；本地 HEAD 与 `git ls-remote origin HEAD` 均为 `6ea99bb28a51880a77f5bd21aff8faca2c2f8892`；`gh repo view Boulea7/tracing-table-xr` 返回 `visibility=PUBLIC`、`pushedAt=2026-12-04T06:35:39Z`；`curl -L` 实测仓库页与 `/issues` 均 HTTP 200；CI run `47282548710`（HEAD 6ea99bb）在「Set up Android SDK」步骤失败。
13. 看板仓库内 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/wordspace.md` 第 26、29 行 — PICO 控制台中英文隐私政策 URL 分字段与主体一致性要求的已核摘录。

公开网页（2026-12-04 实测可达；正文条款待发行方浏览器核对）：

- PICO 中国隐私政策：<https://www.picoxr.com/cn/legal/privacy-policy>（HTTP 200）
- PICO 全球隐私政策：<https://www.picoxr.com/legal/privacy-policy>（HTTP 200）
- PICO Spatial SDK 平面检测文档：<https://developer.picoxr.com/document/spatial-sdk/plane-detection/>（HTTP 200）
- 描图台公开仓库 <https://github.com/Boulea7/tracing-table-xr> 与 Issues <https://github.com/Boulea7/tracing-table-xr/issues>（HTTP 200，PUBLIC）；CI 运行页 <https://github.com/Boulea7/tracing-table-xr/actions/runs/47282548710>（失败于 SDK 设置步骤）。
