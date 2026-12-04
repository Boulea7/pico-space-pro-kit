# 抽象名画馆 Meme Museum — 中英双语隐私政策草稿

**产品名称 / Product**：抽象名画馆 · 黄团修复师（Meme Museum: Blob Restorer）
**Android 包名 / Package**：`io.github.boulea7.mememuseum`（applicationId 与 namespace 一致）
**版本 / Version**：`0.1.0`（versionCode 1）
**草稿日期 / Draft date**：2026-12-04
**文档性质**：供 PICO Vibe Lab / Store 提交与托管前定稿的中英双语隐私政策草稿；中文在前、English 在后。本文件只写可从本机项目文件或公开网页核实的事实，关键结论后以〔源：…〕标注出处；定稿前必须替换全部占位符。

**定稿前必须替换的占位符 / Placeholders**：

- `{{发行主体}}`：PICO 开发者组织认证主体全称，须与隐私政策主体、商店信息一致（来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md` 第 8 行占位符约定）。
- `{{联系邮箱}}`：隐私与投诉联系邮箱；源项目 `vibelab.yaml` 第 59 行明确「contact_email 暂不填写……提交表单时由创作者本人提供」。
- `{{隐私政策网址}}`：政策托管后的公开 URL（PICO 要求链接始终可访问；CN 渠道填中文 URL、非 CN 渠道填英文 URL，来源：`docs/compliance/neon-coaster.md` 第 18 行引述的平台审核标准）。
- `{{生效日期}}`：政策定稿生效日期（草稿核验日为 2026-12-04）。

**来源简称对照 / Source legend**（下文〔源：Sx〕对应）：

- **S1** = `/Users/ln/Developer/Personal/meme-museum-xr/README.md`（重点：「隐私与离线」第 212–222 行；Android 宿主第 132–180 行；素材许可第 274–290 行）
- **S2** = `/Users/ln/Developer/Personal/meme-museum-xr/app/src/main/AndroidManifest.xml`（全文 74 行）
- **S3** = `/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml`（清单底稿，第 22–96 行）
- **S4** = `/Users/ln/Developer/Personal/meme-museum-xr/docs/TECH_NOTES.md`（架构技术笔记）
- **S5** = `/Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md`（项目自带中英隐私政策，2026-12-04）
- **S6** = 源码核验：`app/build.gradle.kts`、`app/src/main/kotlin/io/github/boulea7/mememuseum/` 下 `web/MemeMuseumWebView.kt`、`web/HostDownloadListener.kt`、`bridge/MemeMuseumHostBridge.kt`；`web/reward.mjs`、`web/share-card.mjs`、`web/download.mjs`、`web/state.mjs`、`web/config.mjs`、`web/catalog.mjs`、`web/scene.mjs`
- **S7** = `/Users/ln/Developer/Personal/meme-museum-xr/ASSET_CREDITS.md` 与 `web/art/CREDITS.json`（素材台账，46 条记录）

---

# 简体中文隐私政策（草稿）

《抽象名画馆 · 黄团修复师》（以下简称「本游戏」）是一款完全离线运行的平静系空间解谜游戏，由 `{{发行主体}}` 开发并运营。我们不注册账号，不收集、不上传任何个人信息。本政策说明本游戏的数据处理方式、设备权限、文件保存与素材许可。〔源：S5 第 14 行；S1 第 212–215 行〕

## 1. 适用范围

本政策适用于：（1）通过 PICO Vibe Lab / Store 分发的 Android 空间宿主版本（PICO Spatial Compose 平面面板内的 WebView，包名 `io.github.boulea7.mememuseum`，版本 0.1.0）；（2）同一游戏核心的桌面与移动浏览器版本（原生 ES Modules + vendored three.js，可由任意静态文件服务器或静态托管运行）。两个版本共用同一份 `web/` 游戏代码与同一套本地存档结构。〔源：S1 第 8–13 行、第 132–137 行；S3 第 22–27、54–58 行；S6 `app/build.gradle.kts` 第 8–18 行〕

## 2. 我们收集的信息

- **不收集任何个人信息**：本游戏没有账号、登录、昵称、头像、手机号、邮箱、位置、通讯录、相机、麦克风、相册读取或设备标识符采集功能；代码与清单中不存在统计分析、广告、崩溃上报或任何数据收集 SDK（对 `web/` 与 `app/src/main/kotlin/` 的 `analytics/firebase/crashlytics/umeng/sentry` 等关键词检索无命中）。〔源：S1 第 214–215 行；S5 第 14、19 行；S6 检索核验〕
- **游戏数据仅在设备本地生成与保存**：游戏进度、六幅画作修复状态、星级、提示使用次数、错误次数统计、证书（画名、作者、年份、星级、日期、用时）、语言偏好（简体中文默认 / English）、文字档位（1 / 1.15 / 1.3）、音量与减弱动效设置。这些数据是游戏运行记录，不含姓名、联系方式或可识别个人身份的信息。〔源：S1 第 30–37、73–85 行；S6 `web/state.mjs` 第 39–44、275–276 行、`web/config.mjs` SETTINGS_DEFAULTS〕
- 本游戏**没有开发者服务器、没有云端存档、没有多人联机、没有用户生成内容上传**；路线图中的云存档 / 账号属于未来版本，当前 0.1.0 版本不存在。〔源：S1 第 317–318 行〕

## 3. 设备权限

Android 版本的 `AndroidManifest.xml` 仅声明一项权限：

| 权限 | 级别 | 用途 | 数据访问 |
|---|---|---|---|
| `android.permission.VIBRATE` | 普通权限（安装时自动授予，无运行时弹窗） | 三类谜题的本地短震动反馈；生产路径优先经 PICO Spatial `LocalHandControllerHaptic` 向右手柄发送自定义脉冲，平台能力缺失或失败时回退系统 `Vibrator`；JS 桥震动时长钳制在 0–100 ms | 不采集任何数据 |

〔源：S2 第 4–8 行；S1 第 155–161 行；S6 `bridge/MemeMuseumHostBridge.kt` 第 57–58 行、`bridge/HapticCuePolicy.kt`〕

- **未申请 `android.permission.INTERNET`**：Manifest 中无任何网络权限声明，应用在系统层面不具备建立网络连接的能力；仓库另有 Kotlin 单测 `ManifestPermissionTest` 断言 `VIBRATE` 已声明且无 `INTERNET`。〔源：S2 全文；S1 第 121–125、149 行；S5 第 16 行〕
- **未声明 PICO 空间 / 追踪类运行时权限**：Manifest 仅含 `android.hardware.vr.headtracking` 的 `<uses-feature required="false">`（硬件特性声明，非权限）；文件注释明确说明只有在未来启用 SensePack / TrackingPack 全空间能力时才需运行时声明 `com.picovr.permission.SPATIAL_DATA`、`HAND_TRACKING`、`EYE_TRACKING`、`ETFR`，当前版本不调用眼动 / 手部关节 / 空间数据接口，提交清单的 features 仅如实勾选 `controller_support`。〔源：S2 第 10–16 行；S3 第 71–74 行；S1 第 150–154 行〕
- `android:allowBackup="false"`：已关闭 Android 系统备份，游戏数据不会进入系统云备份。〔源：S2 第 20 行；S5 第 17 行〕

## 4. WebView 内容来源与是否联网

**Android 版本的页面全部来自安装包内置资源，运行时不访问网络。**

- 构建时 Gradle 的 `syncWebAssets` 任务把仓库 `web/` 目录（排除 `*.test.*`、source map、`.DS_Store`）同步进 `app/build/generated/web-assets/` 并合并为 APK assets；APK 内不保存第二份 Web 副本，云构建不需要 Node。〔源：S1 第 134–137 行；S6 `app/build.gradle.kts` syncWebAssets 任务〕
- 宿主 WebView 通过 `androidx.webkit.WebViewAssetLoader` 以虚拟源 `https://appassets.androidplatform.net/index.html` 加载页面，根路径 handler 映射到 APK assets 根（`addPathHandler("/", AssetsPathHandler(context))`）。该域名是 WebViewAssetLoader 的本地虚拟源，不对应任何真实服务器。〔源：S1 第 145–149 行；S6 `web/MemeMuseumWebView.kt` 第 35–36、108–112 行〕
- 安全策略：`allowFileAccess = false`、`allowContentAccess = false`、`allowFileAccessFromFileURLs = false`、`setSupportMultipleWindows(false)`；`shouldOverrideUrlLoading` 只放行 `appassets.androidplatform.net` 这一虚拟源，其余导航一律拦截忽略。〔源：S1 第 147–149 行；S6 `web/MemeMuseumWebView.kt` 第 169–214 行〕
- 游戏运行所需的六幅画作图片（`./art/paintings/*.jpg`）、GLB 模型（`./art/models/*.glb`，由 `web/scene.mjs` 以相对路径 `fetch` 加载）、HDRI / 贴图 / 音频 / 字体 / three.js（`web/vendor/`，r174 本地 vendored）全部是随包相对路径资源；对 `web/` 源码的网络调用检索仅发现这些本地相对路径 `fetch` 与图片 `src` 赋值，无任何外部 URL 请求。素材的网络下载只发生在开发期采集脚本（`tools/fetch_paintings.py` 等），不进入游戏运行链路。〔源：S6 `web/catalog.mjs` 第 28–157 行、`web/scene.mjs` 第 388–412 行、`web/glb.mjs` 第 79 行；S7 第 19–31 行；S1 第 274–290 行〕
- 因 Manifest 不申请 `INTERNET` 权限，即使代码尝试联网也会被 Android 系统拒绝；Vibe Lab 自检器与 Kotlin 单测对清单权限有断言。〔源：S2 全文；S1 第 121–125 行〕

**浏览器版本的说明**：Web 核心是零运行时依赖的静态 ES Module 站点，本地开发用 `python3 -m http.server 8080 --bind localhost --directory web`（`--bind` 限定仅监听本机回环地址；与 S1 第 93 行记录的源命令等价）。若创作者将 `web/` 部署到公网静态托管以提供网页试玩，页面会从该托管源加载，但游戏本身不向任何第三方发送数据、不含统计 / 广告脚本；托管服务商可能按其自身政策记录访问日志（如 IP 地址），该行为属于托管服务而非本游戏的数据收集，具体托管方与政策 URL 为 `{{隐私政策网址}}`（待创作者确定后填写，标「待核」）。〔源：S1 第 87–101 行（命令在第 93 行）、第 341–345 行；S4 第 7 行；占位符约定见文首〕

## 5. 本地数据存储

- **Android 宿主**：Web 侧特性检测到 `globalThis.MemeMuseumHost` 桥后，存档经 `saveGet` / `savePut` 写入应用私有 `SharedPreferences`。桥有严格边界：键必须以 `meme-museum:` 开头、字符集受限且长度 ≤ 128；UTF-8 载荷 ≤ 256 KiB；空串表示删除。桥仅暴露四个方法：`getLocale()`、`saveGet(key)`、`savePut(key, json)`、`vibrate(ms)`，不暴露任何网络或文件系统能力。〔源：S1 第 80–84、150–154 行；S6 `bridge/MemeMuseumHostBridge.kt` 第 24–58 行、`bridge/BridgePolicy.kt`；S4 第 512–526 行〕
- **浏览器环境**：使用 `localStorage`，存档键为 `meme-museum:v1`（schemaVersion 1）；存档损坏时自动备份为 `meme-museum:v1:corrupt-*` 并回退新档；桥缺失时 Android 内也自动回退 localStorage。〔源：S1 第 77–82 行；S6 `web/config.mjs` SAVE_KEY、`web/state.mjs`；S4 第 490–510 行〕
- 存储位置均为应用 / 浏览器私有空间，不上传任何服务器；`android:allowBackup="false"` 关闭系统备份。清除方式见第 8 节。〔源：S5 第 17 行；S2 第 20 行〕

## 6. 分享图生成与文件保存

- **分享卡完全在设备本地由 Canvas 绘制**：六幅画作全部修复后进入终章，可生成 1080×1350 像素 PNG 分享卡（界面预览为 540×675 画布，导出时用离屏画布按完整 1080×1350 重绘并 `toBlob('image/png')`）。卡面内容仅包括：游戏标题、原创黄团形象、六幅公有领域画作缩略图、总星数（满分 18）、累计修复用时与完成日期。**卡面不含玩家姓名、账号、头像、联系方式或设备标识**；生成过程不调用网络。〔源：S1 第 30–32 行；S6 `web/reward.mjs` 第 126–165 行、`web/share-card.mjs` 第 21–33、100–138 行〕
- **保存位置（Android）**：Web 侧把 PNG 字节构造为带 `filename` / `mmtoken` 元数据的 `data:` URL，由 `HostDownloadListener` 在单线程守护执行器中经 `MediaStore.Downloads` 写入公共下载目录的 `Download/MemeMuseum/`（`RELATIVE_PATH = Environment.DIRECTORY_DOWNLOADS + "/MemeMuseum"`，`IS_PENDING` 事务，失败删除并回传错误）；minSdk 32 下经 MediaStore 写入下载目录**无需申请存储权限**。保存文件名固定为 `meme-museum-restorer-share.png`（文件名经 `HostDownloadPolicy` 消毒，并有 JVM 单测覆盖）。写入完成后宿主回调 `window.__mmDownloadResult(...)`，Web 仅在收到 `ok:true` 时提示成功。〔源：S1 第 167–175 行；S6 `web/HostDownloadListener.kt` 第 14–15、65–74 行、`web/HostDownloadPolicy.kt`、`web/download.mjs` 第 59–61、134–146 行〕
- **保存位置（浏览器）**：经标准 Blob / `anchor[download]` 触发浏览器下载，文件进入浏览器默认下载目录（通常为 `~/Downloads`），文件名同上。〔源：S6 `web/download.mjs` 第 75–77、104–113 行；S5 第 18 行〕
- **存档导出 / 导入**：导出存档 JSON 与分享卡走同一套下载链路，写入 `Download/MemeMuseum/`；导入存档仅通过系统文件选择器（`WebChromeClient.onShowFileChooser` + Activity Result）读取用户主动选择的 JSON 文件，应用不扫描、不读取其他文件。所有文件写入均由用户点击「保存 / 导出」主动触发。〔源：S1 第 167–175 行；S5 第 18 行；S6 `platform/LaunchActivity.kt` 文件选择器接线〕

## 7. 第三方共享、SDK 与素材许可

- **不与任何第三方共享数据**：本游戏不含统计分析、广告、归因、崩溃上报或数据收集 SDK，不存在向开发者服务器或任何第三方传输游戏数据的链路；第 4 节已说明 Android 版本无 `INTERNET` 权限。〔源：S5 第 19 行；S1 第 214 行；S6 关键词检索无命中〕
- **PICO 平台组件**：Android 宿主基于 PICO Spatial Compose / Spatial SDK（清单记录 `com.pico.spatial:bom:6.3.4`）构建空间面板与手柄震动链路，并使用 AndroidX WebKit 的 `WebViewAssetLoader`。这些是本地运行的平台 / 开源组件；本应用不通过它们采集或上传个人数据，也未调用眼动、手部追踪、空间数据等 SensePack 接口（Manifest 未声明对应权限）。PICO 系统服务自身的数据处理适用 PICO 官方隐私政策（具体政策 URL 待核，定稿时由创作者补充）。〔源：S3 第 90–93 行；S2 第 15–16、29–32 行；S1 第 156–161 行〕
- **素材与开源许可**（运行时全部随包内置，完整台账见源仓库 `ASSET_CREDITS.md` 与 `web/art/CREDITS.json`，实测 46 条记录）：
  - 游戏代码以 **MIT** 许可发布（`LICENSE`，Copyright (c) 2026 Meme Museum: Blob Restorer contributors）；〔源：S1 第 276 行；S7 第 11 行〕
  - **three.js r174** 以 vendored 方式置于 `web/vendor/`，许可为 MIT（`web/vendor/LICENSE-three.txt`）；〔源：S1 第 277–279 行〕
  - 六幅名画（蒙娜丽莎、星月夜、呐喊、戴珍珠耳环的少女、神奈川冲浪里、维纳斯的诞生）为**公有领域 / PD-Art** 扫描件，来自 Wikimedia Commons 逐文件页核验（六个文件页均标注 Public domain / PD-Art；「作者去世均超过 100 年」系源 README 的笼统表述，对《呐喊》作者并不成立，本草稿不沿用该理由，许可结论以逐页标签与 S7 台账为准），采集元数据记录于 `tools/paintings_metadata.json`；本游戏仅对扫描件做缩放 / 重编码 / 色彩管理，meme 涂鸦层为运行时程序化叠加；〔源：S1 第 21–23、280–281 行；S7 第 28–33 行六个 Commons 文件页表〕
  - 环境贴图、HDRI、3D 模型来自 **Poly Haven、Kenney** 的 CC0 1.0 素材；音频来自 **OpenGameArt、Freesound、Kenney** 的 CC0 条目及 Web Audio 程序化合成音效；CC0 不要求署名，项目仍在台账中自愿致谢；〔源：S1 第 282–283 行；S7 第 15–17、33–60 行；CC0 法律文本 https://creativecommons.org/publicdomain/zero/1.0/legalcode ；Poly Haven 许可 https://polyhaven.com/license ；Kenney 许可 https://kenney.nl/pages/license （该 URL 于 2026-12-04 核验返回 404，标「待核」；Kenney 素材 CC0 以 S7 台账与各资产页许可标注为准）〕
  - 自托管中文字体子集（思源宋体 / Noto Serif SC）按 **SIL Open Font License 1.1** 使用，OFL 文本与字体记录在 `CREDITS.json`；〔源：S5 第 19 行；S1 第 314–315 行；S7 台账〕
  - 吉祥物「黄团」及全部商店原创图标 / 海报为项目原创，未使用任何第三方游戏或影视角色的名称、角色或美术。〔源：S1 第 19–20、204–208、284 行；S3 第 14–19 行〕

## 8. 你的权利：查询、更正与删除

- 本游戏不保存可识别个人身份的信息，也没有服务端账户，因此不存在服务端查询 / 更正 / 注销账户的对象；你的全部游戏数据都在设备本地。
- **删除进度**：在应用内「设置 → 清除全部进度」经两次确认即可删除全部游戏进度与设置（Web 侧走存档删除约定，Android 桥以空载荷删除 SharedPreferences 键）。〔源：S1 第 219–220 行；S5 第 20 行；S6 `bridge/MemeMuseumHostBridge.kt` savePut 空串删除约定〕
- **卸载**：卸载应用会清除全部应用私有数据（含 SharedPreferences 与 APK 内 WebView 数据）；`allowBackup="false"` 意味着没有系统备份副本。〔源：S5 第 20 行；S2 第 20 行〕
- **备份与迁移**：你可以用「导出存档」生成 JSON 文件保存到 `Download/MemeMuseum/` 或自行转移，再用「导入存档」在同一设备或另一设备恢复；导入文件由你主动选择。〔源：S1 第 167–175 行；S5 第 20 行〕
- 浏览器版本可通过清除浏览器站点数据删除 `localStorage` 中的 `meme-museum:v1` 存档。〔源：S1 第 77–79 行〕

## 9. 未成年人保护

本游戏为面向大众的平静系休闲解谜作品，不收集任何个人信息、不含账号与社交功能、不含广告与内购（0.1.0 版本）。若未来版本引入联网、账号、排行榜或用户生成内容，我们将更新本政策并按适用法律要求处理未成年人数据（包括监护人同意机制）。〔源：S1 第 317–318 行（v1 不做多人、UGC、云存档）；S3 第 73–74 行仅勾选 controller_support〕

## 10. 政策更新

本政策可能随版本功能变化而更新（例如未来新增联网功能时）。更新后的政策将在应用内「素材与许可 → 隐私政策」入口及 `{{隐私政策网址}}` 公布，并更新文首日期；涉及数据处理方式重大变化时，将在应用内以显著方式提示。应用内隐私入口与设置入口在 0.1.0 版本已可直接查看项目自带的中英双语 `PRIVACY.md` 文本。〔源：S1 第 218–222 行；S5 第 6–8 行〕

## 11. 联系我们

如对本政策或数据处理有任何疑问、意见或投诉，可通过以下方式联系：

- 运营 / 发行主体：`{{发行主体}}`（提审前须与 PICO 开发者组织认证主体一致）
- 隐私与投诉邮箱：`{{联系邮箱}}`（PICO 提交表单所需联系邮箱由创作者本人提供，源仓库不记录真实邮箱）
- 隐私政策托管地址：`{{隐私政策网址}}`
- 项目公开仓库 Issues（仅用于技术与政策反馈）：https://github.com/Boulea7/meme-museum-xr/issues （仓库地址见 `vibelab.yaml` 第 64 行 `repo_url` 与 README 第 221 行；该仓库为公开仓库，仓库内不写真实邮箱 / 姓名 / 序列号 / 内网地址）〔源：S1 第 220–222 行；S5 第 21、32 行；S3 第 59、64 行〕

---

# English Privacy Policy (Draft)

**Product**: Meme Museum: Blob Restorer（抽象名画馆 · 黄团修复师）
**Android package**: `io.github.boulea7.mememuseum` (applicationId equals namespace)
**Version**: `0.1.0` (versionCode 1)
**Draft date**: 2026-12-04
**Status**: bilingual draft for the PICO Vibe Lab / Store submission and policy hosting. Replace every placeholder before submission: `{{发行主体}}` (legal/operating entity, must match the PICO developer organization), `{{联系邮箱}}` (privacy/contact email), `{{隐私政策网址}}` (hosted policy URL; the CN channel requires a Chinese URL and the non-CN channel an English URL), `{{生效日期}}` (effective date). Source tags `[S1]`–`[S7]` refer to the source legend at the top of this document (local files under `/Users/ln/Developer/Personal/meme-museum-xr/` and verified source code).

Meme Museum: Blob Restorer (the "Game") is a fully offline, calm spatial puzzle game developed and operated by `{{发行主体}}`. It has no accounts and does not collect or upload any personal information. This policy describes data handling, device permissions, file saving and asset licenses. [S5 line 14; S1 "Privacy and offline" lines 212–215]

## 1. Scope

This policy covers (1) the Android spatial host distributed via PICO Vibe Lab / Store (the same web core running in a WebView inside a PICO Spatial Compose planar panel; package `io.github.boulea7.mememuseum`, version 0.1.0), and (2) the desktop/mobile browser build of the same zero-dependency ES-module game core (vendored three.js r174), served by any static file server or static host. Both builds share one `web/` codebase and the same local save structure. [S1 lines 8–13, 132–137; S3 lines 22–27, 54–58; S6 `app/build.gradle.kts` lines 8–18]

## 2. Information we collect

- **No personal information is collected.** The Game has no account, login, nickname, avatar, phone number, email, location, contacts, camera, microphone, photo-library access or device-identifier collection. A keyword search of `web/` and `app/src/main/kotlin/` for analytics/firebase/crashlytics/umeng/sentry found no analytics, advertising, crash-reporting or data-collection SDK. [S1 lines 214–215; S5 lines 14, 19; S6 verification]
- **Game data is generated and stored only on the device**: restoration progress, the six paintings' restored state, star ratings, hint counts, wrong-attempt statistics, certificates (painting title, author, year, stars, date, elapsed time), language preference (Simplified Chinese default / English), text scale (1 / 1.15 / 1.3), volume and reduced-motion settings. These are gameplay records and contain no name, contact detail or other personally identifiable information. [S1 lines 30–37, 73–85; S6 `web/state.mjs` lines 39–44, 275–276; `web/config.mjs` SETTINGS_DEFAULTS]
- There is **no developer server, no cloud save, no multiplayer and no user-generated-content upload**; cloud saves/accounts are roadmap items for a later version and do not exist in 0.1.0. [S1 lines 317–318]

## 3. Device permissions

The Android `AndroidManifest.xml` declares exactly one permission:

| Permission | Level | Purpose | Data access |
|---|---|---|---|
| `android.permission.VIBRATE` | Normal permission, granted at install with no runtime prompt | Short local haptic cues for the three puzzle types; production haptics prefer the PICO Spatial `LocalHandControllerHaptic` controller pulse and fall back to the system `Vibrator`; the JS bridge clamps vibration duration to 0–100 ms | None |

[S2 lines 4–8; S1 lines 155–161; S6 `bridge/MemeMuseumHostBridge.kt` lines 57–58, `bridge/HapticCuePolicy.kt`]

- **`android.permission.INTERNET` is not requested**: the manifest contains no network permission, so the app cannot establish network connections at the system level. A Kotlin unit test (`ManifestPermissionTest`) asserts that `VIBRATE` is declared and `INTERNET` is absent. [S2 full file; S1 lines 121–125, 149; S5 line 16]
- **No PICO spatial/tracking runtime permissions are declared.** The manifest only includes `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false">` (a hardware-feature declaration, not a permission). A manifest comment states that `com.picovr.permission.SPATIAL_DATA`, `HAND_TRACKING`, `EYE_TRACKING` or `ETFR` would only be declared and requested at runtime if SensePack/TrackingPack full-space features are enabled in future; the current version never calls eye-tracking, hand-joint or spatial-data APIs, and the submission manifest honestly lists only `controller_support`. [S2 lines 10–16; S3 lines 71–74; S1 lines 150–154]
- `android:allowBackup="false"` disables Android system backup of app data. [S2 line 20; S5 line 17]

## 4. WebView content source and networking

**In the Android build, every page and asset is bundled in the installation package and the game never accesses the network at runtime.**

- At build time the Gradle `syncWebAssets` task copies `web/` (excluding `*.test.*`, source maps and `.DS_Store`) into `app/build/generated/web-assets/` and merges it into the APK assets; there is no second Web copy in git and cloud builds need no Node. [S1 lines 134–137; S6 `app/build.gradle.kts` syncWebAssets]
- The host WebView loads the page through `androidx.webkit.WebViewAssetLoader` at the virtual origin `https://appassets.androidplatform.net/index.html`, with the root path handler mapped to the APK assets root (`addPathHandler("/", AssetsPathHandler(context))`). This host is a local WebViewAssetLoader virtual origin, not a real server. [S1 lines 145–149; S6 `web/MemeMuseumWebView.kt` lines 35–36, 108–112]
- Hardening: `allowFileAccess = false`, `allowContentAccess = false`, `allowFileAccessFromFileURLs = false`, `setSupportMultipleWindows(false)`; `shouldOverrideUrlLoading` allows only the `appassets.androidplatform.net` virtual origin and blocks/ignores every other navigation. [S1 lines 147–149; S6 `web/MemeMuseumWebView.kt` lines 169–214]
- All runtime resources use bundled relative paths: the six painting images (`./art/paintings/*.jpg`), GLB models (`./art/models/*.glb`, loaded via relative `fetch` in `web/scene.mjs`), HDRI/textures/audio/fonts and the locally vendored three.js r174 (`web/vendor/`). A source search of `web/` finds network calls only for these local relative `fetch`/image assignments and no external URL requests. Asset downloading over the network happens only in development-time sourcing scripts (`tools/fetch_paintings.py` etc.), never in the running game. [S6 `web/catalog.mjs` lines 28–157; `web/scene.mjs` lines 388–412; `web/glb.mjs` line 79; S7 lines 19–31; S1 lines 274–290]
- Because the manifest omits `INTERNET`, any attempted network access would be rejected by Android; the Vibe Lab checker and Kotlin tests assert the permission set. [S2; S1 lines 121–125]

**Browser build note**: the web core is a static ES-module site with zero runtime dependencies; local development serves it with `python3 -m http.server 8080 --bind localhost --directory web` (`--bind` restricts it to the local loopback; equivalent to the numeric loopback command recorded at [S1 line 93]). If the creator later deploys `web/` to a public static host for browser play, the page loads from that hosting origin but the game itself sends no data to any third party and includes no analytics/advertising scripts; the hosting provider may keep access logs (e.g. IP addresses) under its own policy — that is the host's practice, not data collection by the Game. The hosting provider and policy URL are `{{隐私政策网址}}` (to be confirmed by the creator; marked 待核 / to be verified). [S1 lines 87–101 (command at line 93), 341–345; S4 line 7]

## 5. Local data storage

- **Android host**: after feature-detecting `globalThis.MemeMuseumHost`, the web core persists saves through `saveGet` / `savePut` into app-private `SharedPreferences`. The bridge enforces strict boundaries: keys must start with `meme-museum:`, use a restricted character set and be at most 128 characters; UTF-8 payloads are capped at 256 KiB; an empty string deletes the key. The bridge exposes only four methods — `getLocale()`, `saveGet(key)`, `savePut(key, json)`, `vibrate(ms)` — with no network or filesystem capability. [S1 lines 80–84, 150–154; S6 `bridge/MemeMuseumHostBridge.kt` lines 24–58, `bridge/BridgePolicy.kt`; S4 lines 512–526]
- **Browser**: `localStorage` is used under the save key `meme-museum:v1` (schemaVersion 1); a corrupt save is backed up as `meme-museum:v1:corrupt-*` and replaced with a fresh save; inside Android the web core also falls back to localStorage when the bridge is absent. [S1 lines 77–82; S6 `web/config.mjs` SAVE_KEY, `web/state.mjs`; S4 lines 490–510]
- All storage is private to the app/browser on the device and is never uploaded; Android system backup is disabled (`allowBackup="false"`). Deletion is described in section 8. [S5 line 17; S2 line 20]

## 6. Share-card generation and file saving

- **The share card is drawn entirely on-device with Canvas.** After all six paintings are restored, the finale generates a 1080×1350 PNG share card (the on-screen preview uses a 540×675 canvas; export renders the full 1080×1350 card to an offscreen canvas and calls `toBlob('image/png')`). The card contains only the game title, the original yellow-blob mascot, thumbnails of the six public-domain paintings, the total star count (out of 18), total restored play time and the completion date. **It contains no player name, account, avatar, contact detail or device identifier**, and generation uses no network. [S1 lines 30–32; S6 `web/reward.mjs` lines 126–165; `web/share-card.mjs` lines 21–33, 100–138]
- **Save location (Android)**: the web side builds a `data:` URL carrying the PNG bytes plus `filename` / `mmtoken` metadata; `HostDownloadListener` writes it on a single-thread daemon executor via `MediaStore.Downloads` into the public `Download/MemeMuseum/` folder (`RELATIVE_PATH = Environment.DIRECTORY_DOWNLOADS + "/MemeMuseum"`, `IS_PENDING` transaction; on failure the partial item is deleted and the error is reported back). On minSdk 32, writing to Downloads through MediaStore requires **no storage permission**. The fixed file name is `meme-museum-restorer-share.png` (file names are sanitized by `HostDownloadPolicy`, covered by JVM unit tests). The host then calls `window.__mmDownloadResult(...)`; the UI shows success only when `ok:true` is received. [S1 lines 167–175; S6 `web/HostDownloadListener.kt` lines 14–15, 65–74; `web/HostDownloadPolicy.kt`; `web/download.mjs` lines 59–61, 134–146]
- **Save location (browser)**: a standard Blob / `anchor[download]` download is triggered, so the file lands in the browser's default download directory (typically `~/Downloads`) with the same file name. [S6 `web/download.mjs` lines 75–77, 104–113; S5 line 18]
- **Save export/import**: exporting the save JSON uses the same download path and writes to `Download/MemeMuseum/`; importing a save reads only a JSON file the user explicitly selects through the system file picker (`WebChromeClient.onShowFileChooser` + Activity Result). The app never scans or reads other files. Every write is initiated by the user tapping Save/Export. [S1 lines 167–175; S5 line 18; S6 `platform/LaunchActivity.kt` file-chooser wiring]

## 7. Third parties, SDKs and asset licenses

- **No data is shared with any third party.** The Game includes no analytics, advertising, attribution, crash-reporting or data-collection SDK and has no link that transmits game data to a developer server or any third party; section 4 establishes that the Android build has no `INTERNET` permission. [S5 line 19; S1 line 214; S6 keyword search]
- **PICO platform components**: the Android host is built on PICO Spatial Compose / the Spatial SDK (the submission manifest records `com.pico.spatial:bom:6.3.4`) for the planar panel and controller haptics, and uses AndroidX WebKit `WebViewAssetLoader`. These are locally running platform/open-source components; the app does not use them to collect or upload personal data and does not call eye-tracking, hand-joint or spatial-data SensePack APIs (no corresponding permissions are declared). The PICO system services' own data practices are governed by PICO's official privacy policy (URL to be verified and added by the creator). [S3 lines 90–93; S2 lines 15–16, 29–32; S1 lines 156–161]
- **Assets and open-source licenses** (all bundled at runtime; the full ledger is the source repository's `ASSET_CREDITS.md` and `web/art/CREDITS.json`, 46 records):
  - Game code is released under the **MIT** License (`LICENSE`, Copyright (c) 2026 Meme Museum: Blob Restorer contributors). [S1 line 276; S7 license overview]
  - **three.js r174** is vendored under `web/vendor/` under the MIT License (`web/vendor/LICENSE-three.txt`); both `three.module.min.js` and `three.core.min.js` are required. [S1 lines 277–279]
  - The six paintings (Mona Lisa, The Starry Night, The Scream, Girl with a Pearl Earring, The Great Wave off Kanagawa, The Birth of Venus) are **Public Domain / PD-Art** scans from Wikimedia Commons, verified on each Commons file page (each file page is tagged Public domain / PD-Art; the source README's blanket claim that all artists died more than 100 years ago is not accurate for The Scream's artist and is not relied on here); sourcing metadata is recorded in `tools/paintings_metadata.json`. The project only resizes/re-encodes/color-manages the scans; the meme graffiti layer is a separate runtime procedural overlay. [S1 lines 21–23, 280–281; S7 lines 28–33 table with the six Commons file-page URLs]
  - Environment textures, HDRIs and 3D models are **CC0 1.0** assets from **Poly Haven and Kenney**; audio is **CC0** material from **OpenGameArt, Freesound and Kenney** plus Web Audio synthesized cues. CC0 requires no attribution; the project credits all sources voluntarily. [S1 lines 282–283; S7 sections 1, 3–5; CC0 legal code https://creativecommons.org/publicdomain/zero/1.0/legalcode ; Poly Haven license https://polyhaven.com/license ; Kenney license https://kenney.nl/pages/license (this URL returned 404 on 2026-12-04 and is marked 待核/to verify; the Kenney CC0 terms rest on the S7 ledger and the live asset pages)]
  - The self-hosted Chinese serif font subset (Noto Serif SC / Source Han Serif) is used under the **SIL Open Font License 1.1**, with the OFL text and font record in `CREDITS.json`. [S5 line 19; S1 lines 314–315; S7 ledger]
  - The yellow-blob mascot 黄团 and all original store icons/posters are original to this project; no third-party game or film IP names, characters or artwork are used. [S1 lines 19–20, 204–208, 284; S3 lines 14–19]

## 8. Your rights: access, correction and deletion

Because the Game stores no personally identifiable information and has no server-side account, there is no server-side account to query, correct or delete; all game data resides on your device.

- **Delete progress**: use Settings → Clear all progress and confirm twice to erase all game progress and settings (on Android the web delete convention sends an empty payload that removes the SharedPreferences key). [S1 lines 219–220; S5 line 20; S6 `bridge/MemeMuseumHostBridge.kt`]
- **Uninstall**: uninstalling the app removes all app-private data (SharedPreferences and the WebView data); `allowBackup="false"` means no system backup copy exists. [S5 line 20; S2 line 20]
- **Backup and migration**: Export Save creates a JSON file in `Download/MemeMuseum/` (or a location you move it to); Import Save restores it on the same or another device from a file you explicitly choose. [S1 lines 167–175; S5 line 20]
- In the browser build, clear the site data for the hosting origin to remove the `meme-museum:v1` localStorage save. [S1 lines 77–79]

## 9. Children's privacy

The Game is a calm, family-friendly casual puzzle with no data collection, no accounts, no social features and no ads or in-app purchases in version 0.1.0. If a future version introduces networking, accounts, leaderboards or user-generated content, we will update this policy and handle children's data in accordance with applicable law, including parental consent mechanisms where required. [S1 lines 317–318; S3 lines 73–74]

## 10. Policy updates

This policy may change as features evolve (for example if networking is added). The updated policy will be published in the in-app entry Credits & Licenses → Privacy Policy and at `{{隐私政策网址}}`, with the date at the top revised; material changes to data handling will be highlighted in the app. The 0.1.0 build already ships the project's bilingual `PRIVACY.md` text reachable from the in-app credits modal and settings. [S1 lines 218–222; S5 lines 6–8]

## 11. Contact

For questions, feedback or complaints about this policy or data handling:

- Operating/legal entity: `{{发行主体}}` (must match the PICO developer organization at submission)
- Privacy/contact email: `{{联系邮箱}}` (the submission contact email is provided by the creator; the source repository deliberately records no real email)
- Hosted policy URL: `{{隐私政策网址}}`
- Public project repository Issues (technical and policy feedback only): https://github.com/Boulea7/meme-museum-xr/issues (the repository URL is `repo_url` in `vibelab.yaml` line 64 and README line 221; the public repository contains no real email, name, serial number or intranet address). [S1 lines 220–222; S5 lines 21, 32; S3 lines 59, 64]

---

# 附：定稿核对与事实来源（工作底稿，不随商店提交）

## A. 已逐项核实的事实与出处

1. 离线 / 无 INTERNET / 仅 VIBRATE：`meme-museum-xr/app/src/main/AndroidManifest.xml` 第 8 行（唯一 uses-permission）、第 20 行 `allowBackup="false"`、全文无 INTERNET；README 第 212–222 行「隐私与离线」；项目自带 `PRIVACY.md`（2026-12-04）六条。
2. WebView 来源与拦截：`app/src/main/kotlin/io/github/boulea7/mememuseum/web/MemeMuseumWebView.kt` 第 35–36 行虚拟源常量、第 108–112 行 AssetLoader 根 handler、第 169–214 行安全设置与 URL 拦截；README 第 145–149 行。
3. 桥四方法与边界：`bridge/MemeMuseumHostBridge.kt` 第 24–58 行（getLocale/saveGet/savePut/vibrate）；README 第 150–154 行（键前缀、128 字符、256 KiB、震动 100 ms）。
4. 分享卡：`web/reward.mjs` 第 141–165 行（1080×1350 离屏画布、PNG blob、文件名 `meme-museum-restorer-share.png`）；`web/share-card.mjs` 第 21–33、100–138 行（卡面字段：标题、星数 x/18、用时、日期、缩略图）；保存链路 `web/download.mjs` 与 `web/HostDownloadListener.kt` 第 65–74 行（RELATIVE_PATH 写入 `Downloads/MemeMuseum`、IS_PENDING 事务）。
5. 存档字段与键：`web/config.mjs` SAVE_KEY=`meme-museum:v1`、SETTINGS_DEFAULTS；`web/state.mjs` 第 39–46 行（textScale 枚举 1/1.15/1.3、四个音量、reducedMotion）、第 57 与 326 行（language 默认与存档解析）；README 第 77–85 行（损坏备份键 `meme-museum:v1:corrupt-*`）。
6. 无第三方 SDK / 无外联：对 `web/`、`app/src/main/kotlin/` 的 analytics/firebase/crashlytics/umeng/sentry 检索无命中；`web/` 内 `fetch` 仅 `web/glb.mjs` 第 79 行加载 `web/scene.mjs` 第 388–412 行的相对路径 GLB；图片均为 `web/catalog.mjs` 第 28–157 行 `./art/...` 相对路径。
7. 素材许可：`ASSET_CREDITS.md` 许可总览表与六画 Commons 文件页表；`web/art/CREDITS.json`（entry_count 46）；README 第 274–290 行；LICENSE（MIT, Copyright (c) 2026 Meme Museum: Blob Restorer contributors）；`web/vendor/LICENSE-three.txt`（MIT）。
8. 清单与主体缺口：`vibelab.yaml` 第 26 行应用名、第 54–58 行版本 0.1.0/notes、第 59 行 contact_email 暂不填写、第 64 行 repo_url、第 91 行 Spatial SDK 6.3.4、第 73–74 行 features 仅 controller_support；`app/build.gradle.kts` 第 8–18 行包名与 SDK 口径。

## B. 定稿前待办（标「待核」项）

- 替换 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{生效日期}}`；主体须与 PICO 组织认证及商店信息一致（依据 `docs/compliance/README.md` 与 `docs/compliance/neon-coaster.md` 第 18 行引述的平台审核标准）。
- 确定政策托管方式并验证匿名可访问；若使用大陆域名托管需评估 ICP 备案（同 compliance 分册 P0-3）。
- PICO 官方隐私政策 URL 与 Spatial SDK 数据条款需在提交前从 PICO 官方页面核实后补入第 7/11 节（本草稿未抓取该页面，不编造 URL）。
- 浏览器版若实际部署公网静态托管，需在第 4 节补托管方名称及其隐私政策；当前仅本地回环运行与仓库静态文件，无托管事实。
- 真机手柄震动 / 安装验收尚未执行（源 README 第 160–161、209–210 行记载任务约束未运行 adb）；该项不影响本政策的数据事实，但影响商店审核备注。
- 本草稿为政策文本抽象，不构成法律意见；中国区资质（软著 / 备案 / 版号）口径仍需按 `docs/compliance/` 既有结论向 PICO 工单核实。
