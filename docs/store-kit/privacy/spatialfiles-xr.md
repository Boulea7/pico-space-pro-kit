# SpatialFiles 空间文件柜 · 中英双语隐私政策草稿（商店上架用）

> 文档性质：PICO 商店 / Vibe Lab 上架所需隐私政策的**中英双语草稿**，简体中文在前、English 在后。文中〔来源〕标注供工作流逐项核对；正式发布版可删除全部来源标注与文末附录，使用干净政策文本。
> 适用应用：空间文件柜（SpatialFiles），包名 `io.github.boulea7.spatialfiles`，版本 `1.0.0`（versionCode 1），面向 PICO Space Pro / PICO Spatial SDK 6.3.4（来源：`/Users/ln/Developer/Personal/spatialfiles-xr/README.md` 第 3 行；`/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml` 第 16-21、47-48、90-91 行；`app/build.gradle.kts` applicationId/versionName）。
> 核对日期：2026-12-04。事实来自本机源码仓 `/Users/ln/Developer/Personal/spatialfiles-xr` 与公开仓库 <https://github.com/Boulea7/spatialfiles-xr>；关键结论后标注来源，无法从文件核实处标「待核」。
> 待发行方填写占位符：`{{发行主体}}`（运营/发行主体全称）、`{{联系邮箱}}`（隐私联系邮箱）、`{{隐私政策网址}}`（政策正式托管 URL）。本稿不含姓名、手机号、住址等个人信息。
> 现有公开反馈渠道：仓库 GitHub Issues <https://github.com/Boulea7/spatialfiles-xr/issues>（来源：`docs/PRIVACY.md` 第 6、65 行；`vibelab.yaml` 第 59 行注明公开仓库不放置个人邮箱）。
> 平台要求：PICO PXRC App Information Review 要求提交本地化名称、简介与隐私政策（来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DISTRIBUTION_AND_STORE.md` 第 131-135 行）；各表单具体字段与审核口径以提交时官方页面为准（待核）。

---

# 第一部分 · 简体中文隐私政策

**隐私政策（草稿 v1.0.0）**

- 应用名称：空间文件柜（SpatialFiles）
- 适用版本：1.0.0
- 发行主体：{{发行主体}}
- 联系邮箱：{{联系邮箱}}
- 政策发布地址：{{隐私政策网址}}
- 最近更新：2026-12-04（草稿日期，正式发布时更新）

空间文件柜是一款**纯本地运行**的空间文件管理应用。核心承诺：你的文件只在你的 PICO 设备与你明确授权的存储位置之间被访问和处理；v1.0 不声明网络权限，应用在系统层面无法发起网络连接，因此不会把任何文件内容或个人数据发送到网络。（来源：`app/src/main/AndroidManifest.xml` 全文无网络 `<uses-permission>`，第 14-18 行注释说明 v1.0 不声明 INTERNET；合并清单核验见附录 A 第 10 项）

## 1. 文件访问方式：系统文件选择器（SAF），不是存储权限

- 应用通过 Android 系统**存储访问框架（Storage Access Framework，SAF）的目录选择器**（`OpenDocumentTree`）获取文件夹访问权：由你在系统选择器中亲手选择要管理的文件夹（例如「下载 / Download」、任意目录或 U 盘卷），应用只能访问该授权目录树及其子内容。（来源：`app/src/main/kotlin/io/github/boulea7/spatialfiles/platform/LaunchActivity.kt` 第 38-52、101-110 行；`README.md` 第 11 行）
- 选中后应用立即调用 `takePersistableUriPermission` 建立**读 + 写持久授权**，重启应用后仍可访问；授权以系统授予的 tree URI（不透明引用）形式存入应用私有目录 `sources.json`，记录来源类型、显示标题与卷 id，**不包含任何文件内容**。（来源：`LaunchActivity.kt` 第 44-49 行；`README.md` 第 11 行；`docs/PRIVACY.md` 第 32 行）
- 应用**不申请**「所有文件访问」（`MANAGE_EXTERNAL_STORAGE`），也**不申请**传统存储权限 `READ_EXTERNAL_STORAGE` / `WRITE_EXTERNAL_STORAGE`；源清单中没有任何存储类 `<uses-permission>`。（来源：`app/src/main/AndroidManifest.xml` 第 2-115 行全文；合并清单仅含 AndroidX 自动生成的 `io.github.boulea7.spatialfiles.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，见附录 A；`vibelab.yaml` 第 32 行）
- 你可随时在系统设置撤销授权（设置 → 应用 → 空间文件柜 → 权限），或在应用内重新选择文件夹替换来源；卸载应用或清除存储数据后，本地来源记录与授权一并移除，再次使用需重新授权。（来源：`docs/PRIVACY.md` 第 20、63-64 行；`docs/SPEC.md` 第 170 行）
- **U 盘 / 外接存储**：U 盘同样经系统 StorageProvider（ExternalStorageProvider）目录树授权访问，应用不直接打开 USB 设备；`android.hardware.usb.host` 仅为 `required="false"` 的硬件特性声明，不是运行时权限。（来源：`AndroidManifest.xml` 第 9-12 行；`README.md` 第 11 行；`docs/PRIVACY.md` 第 22 行）
- **GazeDrop 收件箱与系统分享**：约定收件箱为已授权 Download 树下的 `Download/GazeDrop/` 子目录。其他应用或系统分享面板经 `ACTION_VIEW` / `ACTION_SEND` 把单个文件的 `content://` / `file://` URI（图片、PDF、ZIP、文本或 `*/*`）交给本应用时，应用仅获得该 URI 的**临时读授权**，并通过系统查询读取显示名与大小用于预览，不复制、不上传。（来源：`AndroidManifest.xml` 第 69-92 行；`LaunchActivity.kt` 第 113-140 行；`README.md` 第 12 行）

## 2. 网络权限与 SMB / NAS（推迟至 v1.1）

- **v1.0 没有 `INTERNET` 权限**：源清单未声明 `android.permission.INTERNET`；对本机 Debug 与 Release 合并清单的核验显示，唯一 `<uses-permission>` 是 AndroidX 自动生成的 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，`INTERNET` 字样仅存在于说明性注释（合并清单第 27、29 行）。（来源：`AndroidManifest.xml` 第 14-18 行；`app/build/intermediates/merged_manifest/debug/processDebugMainManifest/AndroidManifest.xml` 与 `.../release/processReleaseMainManifest/AndroidManifest.xml`，2026-12-04 本机构建产物；`README.md` 第 15 行；`vibelab.yaml` 第 32、58 行）
- v1.0 依赖中没有任何网络客户端库（无 OkHttp / Retrofit / smbj），也没有图片加载库（无 Coil / Glide / Picasso）；主源码检索未见 Socket / HTTP 连接实现，唯一 `java.net` 引用是 `URLDecoder`（URI 解码）。（来源：`app/build.gradle.kts` 第 85-109 行依赖块（运行时直接依赖第 86-97 行、测试依赖第 104-108 行）；对 `app/src/main/kotlin` 的全量检索，2026-12-04）
- **SMB / NAS 真实连接按规格闸门顺延 v1.1**：v1.0 离线构建缓存不含 smbj，生产导航已移除 SMB 入口与默认 NAS 来源；保留的 SMB 表单、全角校验、诊断建议、已保存服务器与 `ServerStore` / `CredentialCipher` 是离线基础代码，不产生任何连接。（来源：`README.md` 第 15 行；`vibelab.yaml` 第 33、58 行；`docs/SPEC.md` §4.2 的 2026-12-04 执行记录）
- 未来 v1.1 若提供 SMB，将：声明 `INTERNET` 并在本政策与商店描述写明用途（仅连接你主动填写的局域网主机 / 端口）；使用 smbj 类纯客户端库；密码经 Android Keystore（AES-256-GCM）加密存入私有 `servers.json`，明文仅连接时在内存使用；不加入遥测或自动外联。此为设计承诺，以 v1.1 发布时更新的政策为准。（来源：`docs/PRIVACY.md` 第 50-59 行；`docs/SPEC.md` 第 167、170 行；`vibelab.yaml` 第 33 行）

## 3. 本地存储、缓存与缩略图

所有应用数据位于应用私有目录（`files/spatialfiles/` 与系统 `cache/` 之下，其他应用无法访问），清单设置 `android:allowBackup="false"`，不参与系统云备份。（来源：`AndroidManifest.xml` 第 25 行；`app/src/main/kotlin/io/github/boulea7/spatialfiles/platform/SpatialApplication.kt` 第 18、34、64 行；`docs/PRIVACY.md` 第 29 行）

- `settings.json`：语言（简体中文 / English）、降低透明度、字号三档、减弱动效、触觉 / 音效开关、上次来源等偏好。（来源：`docs/PRIVACY.md` 第 31 行；`docs/SPEC.md` 第 166 行；`vibelab.yaml` 第 56 行）
- `sources.json`：授权来源记录（类型、稳定 id、显示标题、tree URI、U 盘卷 id），不含文件内容；写入采用临时文件 + fsync + 原子 rename + `.bak` 备份，损坏 JSON 隔离为 `*.corrupt-<时间戳>` 并以默认状态启动，不崩溃、不上传。（来源：`README.md` 第 11 行；`docs/PRIVACY.md` 第 32、36 行）
- `files/spatialfiles/transfers/`：复制 / 移动任务的目标文件与 `*.part` 临时名，完成后原子改名。（来源：`app/src/main/res/xml/file_paths.xml` 第 12-14 行；`docs/SPEC.md` 第 168 行；`README.md` 第 13 行）
- `cache/shared/`：经 FileProvider 向外部应用交出文件的桥接目录（映射系统 `cacheDir/shared/`），仅用于临时分享桥接。（来源：`app/src/main/res/xml/file_paths.xml` 第 9-11 行；`AndroidManifest.xml` 第 47-48 行）
- **缩略图现状（据实核对）**：v1.0 的文件网格与列表**不生成、不缓存真实图片缩略图**；每个文件显示按类型绘制的原创线性矢量图标或扩展名徽标——目录 / 图片 / 视频 / 音频 / 文本用线性图标，PDF / ZIP 与其他文档用「PDF」「ZIP」或扩展名文字徽标。主源码中不存在 `ThumbnailUtils`、`BitmapFactory`、`loadThumbnail`、`ImageDecoder` 等缩略图 / 位图采样调用，依赖中也没有图片加载库。（来源：`app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/FilesKit.kt` 第 358-405 行 `FileTypeTile` 注释与实现；对 `app/src/main/kotlin`、`app/build.gradle.kts` 的检索，2026-12-04；`README.md` 第 25 行「文件网格与类型磁贴」）
- 规格文档曾规划 `cache/thumb/`（最多 64 张、320px 缩略图）与 `cache/zip/<id>/`（ZIP 解压条目缓存），但二者属于设计预留，1.0.0 源码中没有对应写入实现。若后续版本启用缩略图或解压缓存，它们只在应用私有缓存目录内于本机生成与读取，不上传，并可通过清除应用数据删除；后续版本实际行为以发布时更新的政策为准（待核）。（来源：`docs/SPEC.md` 第 168 行；对主源码的检索未发现 `cache/thumb` 或缩略图缓存代码）
- 预览图片 / PDF / ZIP / 文本时，文件内容经 SAF 流在本机读取与解析，解码数据仅用于屏幕显示（内存中处理），不写入云端、不发送网络。v1.0 图片预览层当前呈现类型大图标与手势变换，真实位图采样为后续接入点。（来源：`docs/SPEC.md` 第 158 行 `FileSource.openRead`；`README.md` 第 13 行；`app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/PreviewWindow.kt` 第 253 行注释）

## 4. 文件分享与「用其他应用打开」

- 内置 FileProvider（authority `io.github.boulea7.spatialfiles.fileprovider`）`exported="false"`、`grantUriPermissions="true"`；路径配置**只暴露** `cache/shared/` 与 `files/spatialfiles/transfers/` 两个子目录，不暴露 filesDir 根、cache 根或任何 SAF 授权树。（来源：`AndroidManifest.xml` 第 49-57 行；`app/src/main/res/xml/file_paths.xml` 第 1-15 行）
- 「用其他应用打开」以 `ACTION_VIEW` + `FLAG_GRANT_READ_URI_PERMISSION` 发起并经系统选择器选择目标应用，临时读授权仅针对本次选定的应用与单个 URI。（来源：`app/src/main/kotlin/io/github/boulea7/spatialfiles/Main.kt` 第 172-190 行；`docs/PRIVACY.md` 第 40-41 行）

## 5. 我们不收集、不使用的数据

- 无账号、无登录、无云同步、无云端文件索引；不收集姓名、手机号、邮箱、位置、设备标识符等个人信息。（来源：`vibelab.yaml` 第 32 行；`docs/PRIVACY.md` 第 45 行；第 2 节已核验无 INTERNET 权限）
- 无统计分析、无崩溃上报、无广告、无广告标识符，未集成第三方数据收集 / 追踪 SDK；v1.0 直接运行时依赖仅为 AndroidX core-ktx / annotation / appcompat / documentfile 与 PICO Spatial SDK 6.3.4 平台组件，其余为测试库。（来源：`app/build.gradle.kts` 第 85-109 行；`docs/PRIVACY.md` 第 46-47 行；`vibelab.yaml` 第 32 行）
- PICO Spatial SDK 是 PICO 平台提供的空间 UI / 运行时依赖（BOM 6.3.4，平台专有 EULA），其自身数据处理受 PICO 平台条款与隐私政策约束；本应用不通过该 SDK 或任何其他通道发送你的文件数据。（来源：`vibelab.yaml` 第 90-91 行；`README.md` 第 106 行；`docs/PRIVACY.md` 第 47 行）
- 商店截图、海报与演示界面中的主机名（如 `nas.demo`、`nas-office.demo`）、文件名与尺寸均为离线确定性测试夹具，不对应真实设备、服务器或个人信息。（来源：`README.md` 第 49 行；`app/src/main/kotlin/io/github/boulea7/spatialfiles/state/CabinetFixtures.kt`）

## 6. 你的权利与数据删除

- 撤销授权：在系统设置中撤销 SAF / 存储授权，或在应用内重新选择文件夹替换来源。
- 删除数据：卸载应用，或在系统设置中清除存储 / 清除数据；因 `allowBackup="false"`，数据不进入云备份，卸载后本地数据不可恢复。（来源：`docs/PRIVACY.md` 第 63-64 行；`AndroidManifest.xml` 第 25 行）
- 联系与请求：隐私问题、投诉或数据相关请求请联系 {{发行主体}} 隐私邮箱 {{联系邮箱}}；也可通过公开仓库 Issues 反馈：<https://github.com/Boulea7/spatialfiles-xr/issues>。（来源：`docs/PRIVACY.md` 第 6、65 行；邮箱与主体为发行方填写占位符）

## 7. 政策变更与适用范围

- 功能或权限变化时（例如 v1.1 引入 SMB 网络连接或缩略图缓存），本政策与应用内「设置 → 隐私说明」卡片 / 弹窗同步更新，并在版本说明中记录。（来源：`app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/SettingsScreen.kt` 第 155-181、243 行；`app/src/main/kotlin/io/github/boulea7/spatialfiles/i18n/FilesCopy.kt` 第 508-514 行中文弹窗文案、第 773 行起英文文案；`docs/PRIVACY.md` 第 69 行）
- 本草稿中英双语；正式发布时如两种文本存在歧义，以 {{隐私政策网址}} 上的中文正式版本为准。
- 年龄分级与适用地区（中国大陆版 / 海外全球版）以 PICO 商店提交时的官方分级与审核结果为准（待核）。

---

# Part 2 · English Privacy Policy

**Privacy Policy (draft v1.0.0)**

- App: SpatialFiles (空间文件柜)
- Version: 1.0.0
- Publisher / legal entity: {{发行主体}}
- Contact email: {{联系邮箱}}
- This policy is published at: {{隐私政策网址}}
- Last updated: 2026-12-04 (draft date; update at release)

SpatialFiles is a **fully on-device** spatial file manager. Our core commitment: your files are accessed and processed only on your PICO device and in the storage locations you explicitly authorize. The v1.0 release does not declare the network permission, so the app has no platform-level ability to open network connections and cannot send any file content or personal data over the network. (Sources: `app/src/main/AndroidManifest.xml` contains no network `<uses-permission>`; its comment at lines 14-18 states v1.0 declares no INTERNET; merged-manifest verification is item 10 in Appendix A.)

## 1. How we access files: the system file picker (SAF), not storage permissions

- The app obtains folder access through the Android **Storage Access Framework (SAF) directory picker** (`OpenDocumentTree`). You personally choose each folder to manage in the system picker (for example Downloads, any directory, or a USB volume); the app can access only the authorized directory tree and its contents. (Sources: `app/src/main/kotlin/io/github/boulea7/spatialfiles/platform/LaunchActivity.kt` lines 38-52 and 101-110; `README.md` line 11.)
- After selection the app immediately calls `takePersistableUriPermission` for **persistent read and write grants**, so access survives app restarts. The grant is stored as an opaque system tree URI in the private `sources.json`, together with the source type, display title and volume id; **no file contents are stored**. (Sources: `LaunchActivity.kt` lines 44-49; `README.md` line 11; `docs/PRIVACY.md` line 32.)
- The app does **not** request "All files access" (`MANAGE_EXTERNAL_STORAGE`) and does not request legacy `READ_EXTERNAL_STORAGE` / `WRITE_EXTERNAL_STORAGE`; the source manifest contains no storage `<uses-permission>` entries. (Sources: full `app/src/main/AndroidManifest.xml` lines 2-115; the merged manifest contains only the AndroidX auto-generated `io.github.boulea7.spatialfiles.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`, see Appendix A; `vibelab.yaml` line 32.)
- You can revoke a grant at any time in system Settings (Apps → SpatialFiles → Permissions), or re-pick a source inside the app. Uninstalling the app or clearing storage removes the local source records and grants; re-authorization is required on next use. (Sources: `docs/PRIVACY.md` lines 20 and 63-64; `docs/SPEC.md` line 170.)
- **USB drives:** USB volumes are authorized through the same system StorageProvider (ExternalStorageProvider) tree picker; the app never opens USB devices directly. `android.hardware.usb.host` is declared only as a non-required (`required="false"`) hardware feature, not a runtime permission. (Sources: `AndroidManifest.xml` lines 9-12; `README.md` line 11; `docs/PRIVACY.md` line 22.)
- **GazeDrop inbox and system sharing:** the fixed convention is a `Download/GazeDrop/` subdirectory inside an authorized Download tree. When another app or the system share sheet hands the app a single file via `ACTION_VIEW` / `ACTION_SEND` (`content://` / `file://` URI; images, PDF, ZIP, text or `*/*`), the app receives a **temporary read grant** for that URI only and queries the system for display name and size for preview; it never copies or uploads the file. (Sources: `AndroidManifest.xml` lines 69-92; `LaunchActivity.kt` lines 113-140; `README.md` line 12.)

## 2. Network permission and SMB / NAS (deferred to v1.1)

- **v1.0 has no `INTERNET` permission:** the source manifest does not declare `android.permission.INTERNET`. Verification of the local Debug and Release merged manifests shows the only `<uses-permission>` is the AndroidX auto-generated `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`; the string "INTERNET" appears only in an explanatory comment (merged-manifest lines 27 and 29). (Sources: `AndroidManifest.xml` lines 14-18; `app/build/intermediates/merged_manifest/debug/processDebugMainManifest/AndroidManifest.xml` and the release counterpart, local build artifacts checked on 2026-12-04; `README.md` line 15; `vibelab.yaml` lines 32 and 58.)
- The v1.0 dependency list contains no networking client (no OkHttp / Retrofit / smbj) and no image-loading library (no Coil / Glide / Picasso); a search of the main sources finds no Socket / HTTP implementation, and the only `java.net` reference is `URLDecoder` for URI decoding. (Sources: `app/build.gradle.kts` lines 85-109 (dependencies block; runtime direct deps lines 86-97, test deps lines 104-108); full search of `app/src/main/kotlin` on 2026-12-04.)
- **Real SMB / NAS connections are deferred to v1.1** under the scope gate in `docs/SPEC.md` §4.2: the offline build cache has no smbj, the production navigation removes the SMB entry and default NAS sources, and the retained SMB form, full-width validation, diagnostics advice, saved servers and `ServerStore` / `CredentialCipher` are offline groundwork that performs no connection. (Sources: `README.md` line 15; `vibelab.yaml` lines 33 and 58; the 2026-12-04 execution record in `docs/SPEC.md` §4.2.)
- If SMB ships in a future v1.1, we will: declare `INTERNET` and explain its use in this policy and the store description (connecting only to LAN hosts/ports you enter); use a pure client library such as smbj; encrypt passwords with Android Keystore AES-256-GCM in private `servers.json`, keeping plaintext in memory only during connection; and add no telemetry or automatic outbound connections. This is a design commitment; the policy will be updated when v1.1 is released. (Sources: `docs/PRIVACY.md` lines 50-59; `docs/SPEC.md` lines 167 and 170; `vibelab.yaml` line 33.)

## 3. Local storage, cache and thumbnails

All app data is kept in private storage (under `files/spatialfiles/` and the system `cache/` directory, inaccessible to other apps), and the manifest sets `android:allowBackup="false"`, so data is excluded from system cloud backup. (Sources: `AndroidManifest.xml` line 25; `app/src/main/kotlin/io/github/boulea7/spatialfiles/platform/SpatialApplication.kt` lines 18, 34 and 64; `docs/PRIVACY.md` line 29.)

- `settings.json`: language (Simplified Chinese / English), reduce-transparency, three font-size steps, reduce-motion, haptics/audio toggles, last source and similar preferences. (Sources: `docs/PRIVACY.md` line 31; `docs/SPEC.md` line 166; `vibelab.yaml` line 56.)
- `sources.json`: authorized source records (kind, stable id, display title, tree URI, USB volume id); no file contents. Writes use temp file + fsync + atomic rename + `.bak` backup; a corrupted JSON store is quarantined as `*.corrupt-<timestamp>` and the app starts with defaults instead of crashing or uploading. (Sources: `README.md` line 11; `docs/PRIVACY.md` lines 32 and 36.)
- `files/spatialfiles/transfers/`: destination files and `*.part` temporary names for copy/move tasks, renamed atomically on completion. (Sources: `app/src/main/res/xml/file_paths.xml` lines 12-14; `docs/SPEC.md` line 168; `README.md` line 13.)
- `cache/shared/`: bridge directory for files handed to external apps through the FileProvider (mapped to the system `cacheDir/shared/`), used only as a temporary sharing bridge. (Sources: `app/src/main/res/xml/file_paths.xml` lines 9-11; `AndroidManifest.xml` lines 47-48.)
- **Thumbnails — verified current behavior:** the v1.0 grid and list do **not** generate or cache real image thumbnails. Each file shows a type-based original linear vector icon or an extension badge: linear icons for folders/images/video/audio/text, and text badges such as "PDF" / "ZIP" or the uppercase extension for other document types. The main sources contain no `ThumbnailUtils`, `BitmapFactory`, `loadThumbnail` or `ImageDecoder` thumbnail/bitmap sampling calls, and no image-loading library is a dependency. (Sources: `app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/FilesKit.kt` lines 358-405 (`FileTypeTile` doc comment and implementation); searches of `app/src/main/kotlin` and `app/build.gradle.kts` on 2026-12-04; `README.md` line 25 "file grid and type tiles".)
- The specification reserves `cache/thumb/` (up to 64 thumbnails at 320 px) and `cache/zip/<id>/` (ZIP extraction cache), but these are design reservations with no write implementation in the 1.0.0 sources. If thumbnail or extraction caching is enabled in a later version, it will be generated and read locally inside the app-private cache only, never uploaded, and can be removed by clearing app data; actual behavior of later releases is subject to the updated policy at release time (to be verified). (Sources: `docs/SPEC.md` line 168; source search found no `cache/thumb` or thumbnail-cache code.)
- When previewing images, PDFs, ZIP archives or text, file content is read and parsed locally through SAF streams; decoded data is used for on-screen display only (in-memory) and is never written to the cloud or sent over the network. The v1.0 image stage currently renders the large type icon with gesture transforms; real bitmap sampling is a later integration point. (Sources: `docs/SPEC.md` line 158 `FileSource.openRead`; `README.md` line 13; `app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/PreviewWindow.kt` line 253 comment.)

## 4. File sharing and "Open with other apps"

- The built-in FileProvider (authority `io.github.boulea7.spatialfiles.fileprovider`) is `exported="false"` with `grantUriPermissions="true"`; its path configuration exposes **only** the two subdirectories `cache/shared/` and `files/spatialfiles/transfers/` — never the filesDir root, the cache root, or any authorized SAF tree. (Sources: `AndroidManifest.xml` lines 49-57; `app/src/main/res/xml/file_paths.xml` lines 1-15.)
- "Open with other apps" issues `ACTION_VIEW` with `FLAG_GRANT_READ_URI_PERMISSION` through the system chooser; the temporary read grant is scoped to the target app selected for that action and to the single URI. (Sources: `app/src/main/kotlin/io/github/boulea7/spatialfiles/Main.kt` lines 172-190; `docs/PRIVACY.md` lines 40-41.)

## 5. Data we do not collect or use

- No accounts, login, cloud sync or cloud file index; we do not collect name, phone number, email, location, device identifiers or other personal information. (Sources: `vibelab.yaml` line 32; `docs/PRIVACY.md` line 45; Section 2 verifies the absence of the INTERNET permission.)
- No analytics, crash reporting, advertising or advertising identifiers, and no third-party data-collection/tracking SDK is integrated; v1.0 direct runtime dependencies are only the AndroidX core-ktx, annotation, appcompat and documentfile libraries and the PICO Spatial SDK 6.3.4 platform components, plus test libraries. (Sources: `app/build.gradle.kts` lines 85-109; `docs/PRIVACY.md` lines 46-47; `vibelab.yaml` line 32.)
- The PICO Spatial SDK is the PICO platform spatial UI/runtime dependency (BOM 6.3.4, proprietary platform EULA); its own data handling is governed by the PICO platform terms and privacy policy. This app does not send your file data through that SDK or any other channel. (Sources: `vibelab.yaml` lines 90-91; `README.md` line 106; `docs/PRIVACY.md` line 47.)
- Host names (such as `nas.demo`, `nas-office.demo`), file names and sizes in store screenshots, posters and demo screens are offline deterministic test fixtures and do not correspond to real devices, servers or personal information. (Sources: `README.md` line 49; `app/src/main/kotlin/io/github/boulea7/spatialfiles/state/CabinetFixtures.kt`.)

## 6. Your rights and data deletion

- Revoke grants: revoke SAF/storage authorization in system Settings, or re-pick a source inside the app.
- Delete local data: uninstall the app or clear storage/data in system Settings; with `allowBackup="false"` nothing enters cloud backup and local data cannot be recovered after uninstall. (Sources: `docs/PRIVACY.md` lines 63-64; `AndroidManifest.xml` line 25.)
- Contact and requests: for privacy questions, complaints or data requests, contact {{发行主体}} at {{联系邮箱}}; you may also use the public repository Issues: <https://github.com/Boulea7/spatialfiles-xr/issues>. (Sources: `docs/PRIVACY.md` lines 6 and 65; entity and email are placeholders to be filled by the publisher.)

## 7. Policy changes and scope

- When features or permissions change (for example SMB networking or thumbnail caching in v1.1), this policy and the in-app Settings → Privacy card/dialog are updated together and noted in release notes. (Sources: `app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/SettingsScreen.kt` lines 155-181 and 243; `app/src/main/kotlin/io/github/boulea7/spatialfiles/i18n/FilesCopy.kt` lines 508-514 (Chinese dialog copy) and from line 773 (English); `docs/PRIVACY.md` line 69.)
- This draft is bilingual; if the published Chinese and English texts differ, the Chinese version at {{隐私政策网址}} prevails.
- Age rating and available regions (China mainland edition vs. overseas global edition) are subject to the official PICO store rating and review at submission (to be verified).

---

# 附录 A · 事实来源清单（核对用，正式发布版可删除）

本机源码仓根：`/Users/ln/Developer/Personal/spatialfiles-xr`；公开仓库：<https://github.com/Boulea7/spatialfiles-xr>（产品代码 Apache-2.0，见该仓 `LICENSE`）。

1. `README.md`：第 3 行（应用身份、包名、versionName 1.0.0、PICO Spatial SDK 6.3.4、中英双语）；第 11 行（SAF `OpenDocumentTree`、`takePersistableUriPermission(READ|WRITE)`、`SafFileSource`、`sources.json` 原子写 / `.bak` / 损坏隔离、启动恢复）；第 12 行（GazeDrop `Download/GazeDrop`、VIEW/SEND、FileProvider 仅暴露 `cache/shared/` 与 `files/spatialfiles/transfers/`）；第 13 行（双窗预览与五态传输）；第 15 行（SMB 顺延 v1.1、v1.0 不声明 INTERNET 且合并清单已核验、生产导航移除 SMB 入口）；第 25 行（网格为类型磁贴）；第 49 行（演示夹具仅用 `nas.demo` 等公开占位）；第 106 行（许可与 v1.0 不含 smbj / Commons Compress）。
2. `app/src/main/AndroidManifest.xml`：第 4-7 行（`vr.headtracking` 特性 `required="false"`）；第 9-12 行（`usb.host` 特性 `required="false"` 与 U 盘经 StorageProvider + SAF 的注释）；第 14-18 行（v1.0 不声明 INTERNET 的说明）；第 25 行（`allowBackup="false"`）；第 49-57 行（FileProvider 声明）；第 59-113 行（LaunchActivity 与 MAIN/LAUNCHER、VIEW、SEND intent-filter）。
3. `vibelab.yaml`：第 16-21 行（`app.name: "空间文件柜"` 与 slogan）；第 24-33 行（商店描述，含第 32 行隐私优先条目与第 33 行 SMB 顺延）；第 47-58 行（version.name 1.0.0 与版本说明第 58 行「本版本不申请网络权限」）；第 59 行（contact_email 刻意不填、反馈走 GitHub Issues）；第 63 行（`repo_url`）；第 85-91 行（min_sdk 32 / compile_sdk 35 / target_sdk 35 / Spatial BOM 6.3.4）。
4. `app/src/main/kotlin/io/github/boulea7/spatialfiles/platform/LaunchActivity.kt`：第 38-52 行（SAF `OpenDocumentTree` launcher 与持久读写授权）；第 101-110 行（来源授权专用入口 `launchSourceTreePicker`，含 KDoc）；第 113-140 行（VIEW/SEND 解析与 `OpenableColumns.DISPLAY_NAME` / `SIZE` 查询）。
5. `app/src/main/res/xml/file_paths.xml`：第 8-15 行（仅 `cache-path shared/` 与 `files-path spatialfiles/transfers/`）。
6. `app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/FilesKit.kt`：第 358-405 行（`FileTypeTile`：矢量线性图标 + PDF/ZIP/扩展名徽标，无真实位图缩略图）。
7. `app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/PreviewWindow.kt`：第 253 行（图片内容层当前为类型大图标，真实位图经 ImageDecoder 采样为后续接入）；第 332 行（尺寸元信息取自 `entry.widthPx/heightPx`）。
8. `app/src/main/kotlin/io/github/boulea7/spatialfiles/platform/SpatialApplication.kt`：第 18 行（IO 线程加载 `filesDir/spatialfiles/` 下 settings.json 与 sources.json）；第 34、64 行（私有数据根 `filesDir/spatialfiles`）。
9. `app/build.gradle.kts`：第 11-18 行（defaultConfig；applicationId 在第 12 行、versionCode 1 与 versionName `1.0.0` 在第 17-18 行）；第 85-109 行（dependencies 块：直接依赖仅 AndroidX core-ktx / annotation / appcompat / documentfile 与 PICO Spatial BOM 6.3.4 平台组件，第 104-108 行为测试库；无网络 / 图片 / SMB 库）。
10. 合并清单核验（2026-12-04 本机已构建产物）：`app/build/intermediates/merged_manifest/debug/processDebugMainManifest/AndroidManifest.xml` 与 `app/build/intermediates/merged_manifest/release/processReleaseMainManifest/AndroidManifest.xml` 中唯一 `<uses-permission>` 为 `io.github.boulea7.spatialfiles.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；`INTERNET` 仅出现在第 27、29 行保留注释。
11. `docs/PRIVACY.md`（源仓既有中英双语政策，128 行，日期 2026-12-04）：第 20-25 行（SAF / 不申请所有文件访问 / U 盘 / GazeDrop / 无 INTERNET / 无追踪权限）；第 29-36 行（本地存储与原子写）；第 40-41 行（FileProvider 暴露面与临时授权）；第 45-48 行（无账号 / 统计 / 崩溃 / 广告）；第 50-59 行（SMB v1.1 四项承诺）；第 63-65 行（删除与 Issues 联系）。
12. `docs/SPEC.md`：第 158 行（`FileSource.openRead`）；第 166-172 行（持久化文件布局、`cache/thumb/` 规划、Keystore AES-256-GCM、`allowBackup=false`、清数据需重授权）；第 217 行（隐私与数据流向总表，含发布 GitHub Pages 供商店问卷填写的计划）；§4.2（SMB 回退闸门与 2026-12-04 执行记录）。
13. 看板仓库流程依据：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DISTRIBUTION_AND_STORE.md` 第 131-135 行（PXRC App Information Review 含隐私政策要求）。

# 附录 B · 发布前填写与复核清单（待办）

- [ ] 以 PICO 开发者认证主体全称替换 `{{发行主体}}`（须与开发者账号 / 分发协议主体一致；用户才知道，本稿不编造）。
- [ ] 填入真实隐私联系邮箱替换 `{{联系邮箱}}`；若沿用公开仓库渠道，可保留 <https://github.com/Boulea7/spatialfiles-xr/issues> 作为补充。
- [ ] 将干净版政策发布到可公开访问 URL（源仓 SPEC 第 217 行计划用 GitHub Pages 发布 `docs/PRIVACY.md`），替换 `{{隐私政策网址}}` 并填入 PICO / Vibe Lab 表单；发布后复核公开可访问性（待核）。
- [ ] 云端 Release APK 产出后重新核验合并清单仍无 `android.permission.INTERNET` 与存储权限（本稿已核验本机 Debug/Release 中间产物；云端 CLI 产物待核）。
- [ ] v1.1 若启用 SMB 真实连接或真实缩略图缓存，按本稿第 2、3 节承诺更新政策与应用内弹窗，并同步商店描述。
- [ ] 年龄分级、中国大陆版 / 海外版适用地区以 PICO 官方审核结果为准（待核）。
- [ ] 正式对外文本删除全部〔来源〕标注与附录 A/B；本文件作为看板工作稿保留在 `docs/store-kit/privacy/spatialfiles-xr.md`。
