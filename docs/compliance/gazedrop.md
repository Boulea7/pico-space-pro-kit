# GazeDrop XR · PICO 上架合规文档

> 本文档为 GazeDrop XR（PICO 头显应用，包名 `dev.gazedrop.xr`）的上架工作底稿，包含：上架前核对表、权限说明、隐私政策中英草案、商店页文案草案、素材清单、签名与打包步骤、风险与待办。
>
> **事实依据**：① 2026-12-04 对 PICO 中国区/全球开发者文档逐页核查的平台要求清单（标注 `[平台]`）；② 同日对 `/Users/ln/Developer/Personal/gazedrop-xr`（git HEAD `2693df6`，分支 `ux/consent-first-sharing`）的只读隐私/安全审计（标注 `[审计]`）；③ 编写本文时对该仓库图标、素材、Gradle/Manifest/资源文件的直接复核（标注 `[复核]`）。本文不写入任何审计与仓库中不存在的功能；未核实项一律标 **待定**。
>
> **状态图例**：✅ 已有证据满足；❌ 阻断项/尚未完成；待定 需决策、工单确认或真机验证。
>
> **占位符**：`<contact-email>`（开发者联系邮箱）、`<effective-date>`（政策生效日期）、`<operator-entity>`（PICO 组织认证主体全称，须与隐私政策主体一致）、`<keystore-path>`（本机 release keystore 占位路径）。

## 发布前三大阻断项（先看这里）

1. **❌ Release 包当前是 debug 签名**：`android/app/build.gradle.kts` 的 release 构建显式使用 `signingConfigs.getByName("debug")`，磁盘上的 `app-release.apk` 由本机 Android Debug 证书签名（SHA-256 `98:b0:04:5e:58:36:87:0d:63:01:11:a2:90:63:2e:a4:ac:45:b9:b1:94:1e:27:e5:61:d8:69:8a:70:18:06:b5`），仓库内无任何 release keystore。PICO 要求所有 release 版本用开发者自有证书签名且永久一致（《关于应用签名》）。不完成第 6 节签名改造，无法提 Store 正式审核。
2. **❌ 隐私政策与托管 URL 尚未就绪**：PICO 强制商店详情页展示隐私政策，中国大陆渠道必须为简体中文 URL、非中国大陆渠道必须为英文 URL，且政策主体必须与运营主体一致、必须写明数据存储地点（《应用信息审核标准·隐私政策》《编辑应用信息》）。第 3 节草案可直接定稿，但 `<contact-email>`/`<operator-entity>`/`<effective-date>` 待填、页面待托管；控制台另需必填的"用户协议"URL 也尚未准备。
3. **❌ 商店素材与真机 PXRC 验证未完成**：缺 4–7 张 2560×1440 真机截图与详情视频（现有 `docs/media` 头显图尺寸不符、`vibelab.yaml` 中 `videos: []`）；帧率（交互应用 ≥72 FPS）、Space Pro 60 分钟热/电、45 分钟稳定性、冷启动与系统键行为均未在真机按 PXRC 自检。另需工单闭环"软著/备案/版号对个人工具类应用是否强制"这一中国区关键未决项（见第 7 节 R2）。

---

## 1. 上架前核对表

### 1.1 账号、主体与协议

| 状态 | 核对项（平台要求） | GazeDrop 现状与证据 | 上线前动作 |
|---|---|---|---|
| 待定 | 中国区账号 `developer-cn.picoxr.com`（手机号注册，主体海南创见未来科技有限公司）与全球账号 `developer.picoxr.com`（邮箱注册，主体 Pico Immersive Pte. Ltd.）**双区物理分流**，第一步选区域即决定商店分区/结算/内容标准 `[平台]`《注册开发者帐号》 | 审计与仓库未包含 PICO 控制台账号信息；仓库远端为公开 GitHub `github.com/Boulea7/gazedrop-xr` `[审计]` | 确认已有哪个区账号；建议先以**中国区**为主渠道（本文中文文案/中文政策按 CN 渠道准备），全球渠道后续用英文政策+IARC 开通 |
| 待定 | 注册后必须创建**组织**并完成主体资质认证（约 1 个工作日）；中国区个人凭身份证即可，企业需统一社会信用代码/营业执照+对公验证；认证后开发者类型/姓名/主体全称等锁定不可改 `[平台]`《管理组织》 | 未知 | 提交前完成个人组织认证；记录 `<operator-entity>` 准确全称，供隐私政策、keystore DN、控制台三处保持一致 |
| 待定 | 签署分发协议：中国区个人自 2025-04 起可全流程自助并分发付费内容，个人付费时在线签《付费应用分发协议》；企业发消费者商店须在"电子牵"签《PICO 开发者产品分发协议》；全球需接受《Pico App Developer Terms》（2024-12-12 版）`[平台]`《应用分发概览》《签署分发协议》 | 本应用当前版本**免费、无 IAP、无付费代码** `[审计]` | 登录控制台确认协议签署状态；免费应用通常仍需接受开发者主协议；若未来加付费，必须接 PICO IAP 并开启 Entitlement Check（PXRC P2001 强制），不得用许可证密钥/外链/二维码解锁 |
| ✅ | 收款信息仅收费应用必需 `[平台]`《Complete payment information》 | 当前无付费、无 IAP、无价格配置 `[审计]` | 首版可不填收款；未来付费前再按 CN 个人抖音 UID/海外银行电汇流程配置 |
| 待定 | 通道决策：**PICO Store 正式商店**（CN/Global 两构建渠道，审核 5–7 工作日）；Store 内 **Early Access** 标签（旧 PICO Lab 已下线并入；Early Access 帧率门槛 60 FPS，正式游戏 72 FPS）；中国区 **Vibe Lab** 云打包极速通道（仅中国大陆、GitHub+40 位 commit、平台统一签名、不收 APK）；**测试渠道**每渠道 ≤300 测试用户 `[平台]`《应用分发概览》《发布正式应用》《使用测试渠道》《Vibe Lab 发布指南》 | 仓库含 `android/vibelab.yaml`（`tech_stack: android_spatial`、`repo_url` 公开仓库、发布命令 `./gradlew assembleRelease`、`page_size_kb: 16`），说明已按 Vibe Lab 口径准备 `[复核]` | 建议路径：**Store 正式提审为主**（自有 keystore，见第 6 节）；Vibe Lab 可作为中国区快速曝光/验证备选（注意其平台签名与 Store 签名是两套流程）；提审前可用测试渠道加 ≤300 名测试用户 |

### 1.2 安装包技术硬性要求

| 状态 | 核对项（平台要求） | GazeDrop 现状与证据 | 上线前动作 |
|---|---|---|---|
| ✅ | 仅支持 64 位 `arm64-v8a`（PXRC R1002 强制）；2025-10-20 起首次提交与更新都必须 64 位 `[平台]`《PXRC 清单 R1002》《上传版本》 | `build.gradle.kts` `abiFilters.add("arm64-v8a")`；审计核验现有 release APK 仅含 `lib/arm64-v8a/libandroidx.graphics.path.so`；CI 校验 arm64-only `[审计][复核]` | 保持；出包后用第 6.6 节命令复核 `lib/` 下无其他 ABI |
| ✅ | 包名（applicationId）跨版本、跨渠道完全一致；禁止模板/厂商保留前缀（`com.epicgames.*`、`com.unity.*`、`com.DefaultCompany.*`、`com.test.*`、`com.vr.*`、`com.xr.*` 等）`[平台]`《上传版本》 | applicationId/namespace 均为 `dev.gazedrop.xr`，启动 Activity `dev.gazedrop.xr/.platform.LaunchActivity`；`dev.` 前缀不命中任何保留前缀（黑名单为 `com.xr.*` 等）`[审计][复核]` | 永久固定 `dev.gazedrop.xr`，不得因渠道改名 |
| 待定 | `versionCode` 必须严格高于该应用在**所有渠道**已存在的版本号；versionName 同步递增；更新必须填 Release Note `[平台]`《上传版本》 | 当前 `versionCode = 1`、`versionName = "0.1.0"`；`vibelab.yaml` 中版本名写作 `V0.1.0` `[复核]` | 首次 Store 提审可用 code 1 / name `0.1.0`；版本策略见第 6.7 节；CN/Global/Vibe Lab 共用同一版本号序列 |
| ❌ | 所有 release 版本必须数字签名；签名证书**永久一致**，换证书须工单联系 PICO 支持；keystore 建议有效期 ≥25 年、强密码、离线备份 `[平台]`《关于应用签名》（指向 Android 签名文档） | release 构建显式使用 debug 签名；现有 release APK 为 Debug 证书且仅 v2 方案；全仓库无 `*.jks/*.keystore/keystore.properties`（已 find 核实）；`.gitignore` 忽略 `*.jks/*.keystore` 但**未忽略 `keystore.properties`** `[审计][复核]` | 按第 6.2–6.4 节生成永久 keystore、接入 Gradle、把 `keystore.properties` 加入 `.gitignore`、离线备份；完成前不得提审 |
| ❌/待定 | 签名方案：PICO 文档未点名 v2/v3，只要求签名与证书一致并链接 Android/apksigner；Android 官方建议 v1→v2→v3 全签；PICO OS 6 真机为 Android 16 基线，实践应显式启用 **v2+v3**（minSdk 29+ 可不开 v1）`[平台]`《关于应用签名》+ Android 签名文档 | 审计实测现有 release APK **仅 APK Signature Scheme v2**；Gradle 未配置 `enableV2/V3Signing`（AGP 默认随 minSdk 启用部分方案）`[审计]` | 在 release signingConfig 显式 `enableV2Signing = true`、`enableV3Signing = true`、`enableV1Signing = false`（minSdk 32）；用 `apksigner verify --verbose` 复核（第 6.5 节）。PICO 是否强制 v2/v3 属未核项，按 Android 16 基线主动满足 |
| ✅ | 禁止 `android:sharedUserId`（PICO 上架前检查 Manifest，提示数据泄露风险）`[平台]`《关于应用签名·安全建议》 | 唯一源 Manifest（`android/app/src/main/AndroidManifest.xml`）无 `sharedUserId`；合并 Manifest 仅多出 AndroidX 自动生成的 `dev.gazedrop.xr.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` 签名级权限 `[审计][复核]` | 保持 |
| ✅ | `targetSdkVersion >= 23`（PXRC R5002 强制；隐私准则页重复）`[平台]` R5002 | `compileSdk = 35`、`targetSdk = 35`、`minSdk = 32` `[复核]` | 保持 35（同时满足 Vibe Lab 要求 targetSdk 35/36） |
| 待定 | 上传表单按所选设备限定 minSdk：消费者商店勾选含 **PICO 4 / PICO Neo3 → minSdkVersion=29**；仅选 **PICO 4 Ultra → minSdkVersion ≤34**；企业商店含 PICO 4E/Neo3 Pro/Neo3 Eye 为 29，仅 PICO 4 Ultra E 为 ≤34 `[平台]`《上传版本》 | 当前 `minSdk = 32`：满足"仅 PICO 4 Ultra 系列 ≤34"；**若勾选 PICO 4/Neo3 则不满足 29 口径**（API 32 > 29）`[复核]` | 建应用时先定支持设备矩阵：① 若首版只面向 PICO 4 Ultra / PICO Space Pro 类新设备，minSdk 32 可过；② 若要覆盖 PICO 4/Neo3，需把 minSdk 降到 29 并回归（本应用文件保存走 MediaStore/SAF，API 29 可用，但需编译+真机验证）；③ 上传页设备列表今日仍未列 PICO Space Pro（未核项），以控制台当日选项为准并开工单确认 |
| ✅（待命令复核） | 16 KB 页对齐：APK 内每个 `arm64-v8a` `.so` 的所有 `PT_LOAD` 段对齐 ≥ `0x4000`；另跑 `zipalign -c -P 16 -v 4`；PICO Vibe Lab 文档内置 `warn` 策略（现役设备 PAGE_SIZE=4096，不中止），但报告不得宣称"16KB 兼容"；Google Play 要求 targetSdk 35+ 64 位应用 2027-02-01 起支持 16KB `[平台]`《Vibe Lab 提交要求·硬性规则 6》+ Android 16KB 文档 | CI 已校验 16KB ELF 对齐与 arm64-only；`packaging.jniLibs.useLegacyPackaging = false`（so 不压缩、按页对齐存放）；业务 native 库仅 `libandroidx.graphics.path.so`；本仓 `internal/system/preflight.go` 已把 `p_align < 0x4000` 作为发布闸门 `[审计][平台调研]` | 每次出包按第 6.6 节用 `llvm-readelf` + `zipalign` 复核并留存输出；PICO Store 是否强制 16KB 未核，按闸门执行 |
| ✅ | 包体：审核标准页 APK ≤4GB、资源单文件 ≤4GB/数量 ≤10；上传入口 APK ≤3GB、1 个 OBB ≤4GB、资源区总数 ≤30（两处口径差异，实操按 ≤3GB）`[平台]`《应用信息审核标准》《上传版本》 | 应用为轻量原生包：唯一 native 库为 AndroidX 图形路径库；`android/assets/` 仅两张商店 banner PNG（1.04MB/3.38MB，不打进 APK 的 assets 业务资源）；无捆绑模型/大资源（树内无 `.onnx/.gguf/.tflite/.glb` 等）`[审计][复核]` | 无包体风险；注意 `android/assets/banner-wide-2560x1440.png`（3.38MB）是素材源文件而非 APK 内资源，勿误打包 |
| ✅ | 安全红线：不得含病毒木马/暗中监控/窃取数据/修改其他应用数据；不得调用非公开 API；**第三方 SDK 不得含热修复/可执行代码加载**；不得频繁静默联网；不得未经授权强制开启蓝牙/摄像头等 `[平台]`《应用信息审核标准·应用安全》 | 依赖仅 AndroidX、Kotlin、OkHttp/Okio、PICO Spatial SDK 6.3.4（经系统运行时提供追踪能力）；无热修复/插件化/动态加载框架；release 未开混淆但无动态代码；无摄像头/麦克风 API 调用 `[审计]` | 保持依赖清单；若开启 R8 混淆需补 PICO/模型类 keep（现有 `proguard-rules.pro` 已 keep `dev.gazedrop.xr.model.**` 与 `com.pico.spatial.**`，但 release 当前 `isMinifyEnabled = false`） |
| ✅ | 不得依赖其他厂商服务导致中断型逻辑（点名 Firebase/Cloud Messaging/OneSignal，PXRC R9002 强制）；中国区账号系统/配套 PC 端须大陆可访问（R9001/R9004）；中国商店游戏服务器须在大陆、CN 用户数据不得与海外互通（R10002）`[平台]` | 头显 APK 内无 Firebase/FCM/OneSignal 等；所有网络目标经 `LanHostGuard` 白名单（仅环回、RFC1918 私网、链路本地/ULA IPv6、合法 `*.local`），公网 IP 与伪造后缀一律拒绝；OkHttp 强制 `Proxy.NO_PROXY`、禁重定向；**APK 无任何互联网服务器端点** `[审计]` | 无需大陆服务器；审核备注中说明"应用仅在局域网/环回通信，无云端账号与服务器" |
| ✅ | 不得简单打包网站/套模板/内容聚合/罗列链接/广告推广；不得单一图片/页面；不得多换皮；不得提审隐藏违规或热更 `[平台]`《应用信息审核标准·基本内容要求》 | 原生 Kotlin + PICO Spatial SDK 的 Full Space 舞台/空间面板应用，核心为真实的局域网传输与空间选择流程；Web 伴侣是独立的环回 React 程序（由桌面 daemon 提供），不是 APK 内网站壳 `[审计]` | 提审备注强调原生空间交互与配对同意流程 |
| ✅ | `android:allowBackup` 等数据安全配置 `[平台]` 签名/隐私建议 | Manifest 显式 `android:allowBackup="false"`；`networkSecurityConfig` 指向严格配置（全局 `cleartextTrafficPermitted="false"`，仅为局域网 IP 的合成别名开唯一明文例外）`[审计][复核]` | 保持；第 7 节 R4 记录局域网明文协议的信任模型风险 |

### 1.3 隐私、权限与中国区合规

| 状态 | 核对项（平台要求） | GazeDrop 现状与证据 | 上线前动作 |
|---|---|---|---|
| ❌ | 上线必须提供隐私政策：链接始终可访问、与应用信息一致、**必须说明数据存储地点**、**政策主体与应用运营主体一致**、展示在商店详情页；控制台分两个 URL 字段：**CN 渠道填中文政策 URL，非 CN 渠道填英文政策 URL**；"使用协议（用户协议）"URL 必填 `[平台]`《应用信息审核标准·隐私政策》《编辑应用信息·隐私政策》 | 第 3 节已完成中英草案（含存储位置/期限/离开设备/第三方/权利）；仓库内未见已托管的隐私政策页面；`<contact-email>`/`<operator-entity>`/`<effective-date>` 为占位 | 定稿草案 → 托管为可公开访问 URL（CN 需国内可稳定访问，见 R3）→ 控制台分别填入中文/英文 URL；另起草并托管《用户协议》 |
| ✅（草案） | 中国大陆隐私政策必备 8 项：①处理目的/方式/范围；②敏感权限逐项说明（相机/麦克风/眼动/手追/空间数据/存储等）；③第三方共享说明含 SDK 清单；④查询/更正/删除/撤回授权途径；⑤个性化推荐单独说明+关闭途径；⑥账号注销方法；⑦投诉举报渠道；⑧敏感个人信息处理前单独同意；并覆盖 PIPL/数安法/网安法/认定方法/儿童规定/App 规定 `[平台]`《中国大陆内容准则·用户隐私与数据保护》 | 第 3.1 节中文全文已逐项覆盖：本应用无账号（无需注销）、无个性化推荐（明确声明）、眼动/空间权限为运行时按需申请（系统授权弹窗即单独同意机制）、删除与撤回路径具体到 Android 设置与文件位置、投诉渠道含开发者邮箱与 PICO 官方渠道 | 填占位后请法务/主体负责人复核；政策变更时按平台要求更新并在应用内显著提示 |
| ✅（草案） | 非中国大陆最低要求：范围/目的/方法/存储位置/数据主体权利；实体一致；可随时免费撤回同意；最小化；**XR SDK 收集的数据不得用于营销、广告或用户画像**；儿童数据遵守当地法 `[平台]`《非中国大陆内容准则·用户隐私》 | 第 3.2 节 English full text 为完整对应版本，明确 no marketing/advertising/profiling、no account、no analytics | 与中文政策同步定稿；全球渠道提审前完成 IARC（见 1.4） |
| ✅ | 权限最小化（PXRC R5001 强制）：只申请与功能相关的最小安卓权限，不得申请头显不支持的权限；PICO 明确列举可申请：存储空间、位置、麦克风、电话、通讯录、相机；使用对应功能时才弹窗 `[平台]` R5001 | 源 Manifest 仅 5 个权限：`INTERNET`、`ACCESS_NETWORK_STATE`、`CHANGE_WIFI_MULTICAST_STATE`、`com.picovr.permission.SPATIAL_DATA`、`com.picovr.permission.EYE_TRACKING`；**未声明** CAMERA/RECORD_AUDIO/存储/位置/通讯录/电话/`HAND_TRACKING`；文件访问走系统 SAF/分享选择器与 MediaStore（minSdk 32 无需存储权限）`[审计][复核]` | 见第 2 节权限说明；提审时确保控制台权限说明与 Manifest 逐字对应 |
| ✅ | 不得未使用功能前提前索权、不得频繁索权；后台/静默不得采集 `[平台]` 大陆隐私准则 | 审计代码路径：SPATIAL_DATA 在进入空间舞台（`GazeDropSophonStageScreen`）发起 Place/Align/Look 流程时才请求；EYE_TRACKING 仅在可选眼动选择流程与 SPATIAL_DATA 一起请求；权限回调拒绝即回到名称列表并提示 `[审计][复核]`（`GazeDropSophonStageScreen.kt:70,123-153,201-214`） | 保持"功能触发才申请"；真机录屏保留授权时机证据（素材 V3 镜头） |
| 待定 | 游戏类应用上架前须接入**实名认证+防沉迷**；中国区游戏版号申请主体须为企业（自然人不可）；PICO 控制台模块 6 含"软件版权、应用备案、游戏版号、IARC、特殊行业资质、应用安全评估报告"字段，**各字段必填条件/适用类目公开文档未说明** `[平台]` 大陆内容准则·未成年人 + 控制台字段核查；监管依据见工信部 App 备案通知、NPPA 版号事项 | GazeDrop 是**工具/效率类应用**（`vibelab.yaml` `category: application`，tags 为 productivity/utilities），无游戏玩法、无账号、无付费、无未成年人定向；仓库为个人 MIT 项目（GitHub `Boulea7`）`[审计][复核]` | **首要工单事项（R2）**：向 PICO 工单（Freshdesk）或 `pico-devcenter@bytedance.com` 书面确认：个人开发者的免费工具类应用在中国区提审时，"软件版权/应用备案/游戏版号/安全评估"哪些必填。建议同步启动软件著作权登记；若被归类为游戏则触发版号/实名防沉迷，需改走企业主体或调整渠道策略 |
| ✅ | UGC（昵称/简介/评论/上传文本图片）须有过滤机制、记录保存、投诉响应、违规账号处置、内容检测服务接入；缺失将拒发/下架中国商店 `[平台]` 大陆内容准则 | 当前版本**无公开 UGC**：无昵称编辑/评论/公开发布；文件与文字仅在用户核对 4 位符号配对后点对点传输，接收方逐次明确同意；显示名默认设备型号（`PICO Space Pro`/`Space Pro (<Build.MODEL>)`）`[审计]` | 提审备注说明"无公开 UGC、无社交广场"；若后续版本加入昵称/备注/留言等，必须先接内容检测与举报通道（R9） |
| ✅ | 游戏不得含广告（与 PICO 书面约定除外）；非游戏广告须标"广告"并有跳过/关闭；不得抽奖/概率运营/现金奖励 `[平台]` 大陆内容准则 | APK 与配套程序均无广告 SDK、无广告位、无抽奖/付费运营 `[审计]` | 保持无广告 |
| ✅ | 非儿童类应用名称/介绍/图标/元数据不得含"适合幼儿/适合儿童"等暗示不满 14 周岁的词语 `[平台]` 大陆内容准则 | 第 4 节文案无此类表述；产品定位为开发者/效率工具 | 后续所有商店文案保持该边界 |
| 待定 | App/ICP 备案：从事互联网信息服务的 App 须按工信部 2023-08 通知完成备案（通过分发平台/接入服务商办理）；若应用自带网站/后端域名在大陆提供服务，隐私政策链接域名应完成备案 `[平台调研]` 工信部通知原文 | 头显应用无自有后端/域名；隐私政策托管 URL 尚未选定；仓库文档链接均为 GitHub/PICO 官方域名 `[审计]` | 确定隐私政策托管方案后评估备案：优先用可稳定访问的托管；若使用大陆域名+大陆托管则需 ICP 备案；同时在工单中确认 PICO 是否统一办理 App 备案 |

### 1.4 图标、素材与文案

| 状态 | 核对项（平台要求） | GazeDrop 现状与证据 | 上线前动作 |
|---|---|---|---|
| ✅（待像素复核） | 商店基础图标 1 张 JPG/PNG **1024×1024**；控制台表单另要求 ≤2MB、1:1、最小宽 380px、推荐 JPEG；不得用通用认知图形/误导元素/排名暗示/他牌品牌 `[平台]`《应用信息审核标准·资产表》《编辑应用信息·图片视频表》 | 已有 `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`（实测 1024×1024、约 53KB）与自适应图标 XML（v26/v33，含背景/前景/单色层）；`vibelab.yaml` icon 指向该文件 `[复核]` | 导出商店用 1024² PNG/JPG（≤2MB）；核对图形原创性与小尺寸辨识度；勿含价格/排名/他牌元素 |
| ✅（待像素复核） | **支持 PICO Space Pro 必须提供分层图标**（PXRC R1001 强制）：`icon_bg.png`（必传，1024² PNG ≤4MB，内切圆内禁止任何透明/半透明，避免纯黑背景）、`icon_fg2.png`（必传，主体切圆内、边缘锐利、**不得有半透明过渡/阴影/倒影/高光**）、`icon_fg3.png`（可选，同规格）；禁止手工画光影，系统自动生成高光阴影与 Z 轴视差；可用 App Identity Configurator 生成 SDF `[平台]`《应用图标与分层设计》 | 仓库已内置 3 层 `drawable/icon_3d_layer_0/1/2.png`（均实测 1024×1024）与 3 个 `icon_3d_sdf_0/1/2.png`（1024²），并通过 Manifest `meta-data icon.3d.list/icon.sdf.list`（`values/drawables_3d.xml`，数组顺序 layer_2→layer_1→layer_0）接入 PICO 分层机制 `[复核]` | 用本仓 `preflight` 的 R1001 不透明像素检查或像素脚本复核：背景层内切圆全不透明、前景层无半透明边缘/手绘光影；按平台命名导出 `icon_bg/icon_fg2/icon_fg3` 用于控制台手动上传；在 App Identity Configurator/真机预览 Hover 浮起效果；包内图标与商店图标至多一个且各处一致 |
| ✅（需压缩） | 宽幅海报 1 张：审核页 2560×1440 JPG ≤5MB；控制台表单必传、≤2MB、16:9、最小宽 978px `[平台]` 两页口径 | 已有 `android/assets/banner-wide-2560x1440.png`（实测 2560×1440、**3.38MB**，超表单 2MB 但在审核页 5MB 内）`[复核]`；`docs/media/gazedrop-xr-poster.png` 为 1920×1080（不合规） | 将宽幅海报压到 ≤2MB（保留 2560×1440，可转 JPEG 或优化 PNG）后上传 |
| ✅ | 方形海报 1 张：1024×1024（审核页 ≤5MB；表单 ≤2MB、最小宽 978px） | 已有 `android/assets/banner-square-1024x1024.png`（实测 1024²、1.04MB）`[复核]` | 直接可用；目检画面与品牌一致性 |
| ❌ | 详情截图 **4–7 张**（至少 4 张不同内容）：JPG/PNG 2560×1440、16:9、单张 ≤2MB（表单；审核页 ≤5MB、最小宽 1680px）、方向正确；画面清晰、无浮于画面的 LOGO/水印/文字 `[平台]` | 无符合规格的头显真机截图：`docs/media/paired-file-headset.png` 为 2480×1520、`file-preview-headset.png` 为 1233×521；`web/.capture-out/` 下均为 Web 伴侣/桌面截图（如 `gazedrop-companion-*.jpg`、`gazedrop-web-*.png`），非头显商店截图 `[复核]` | 按第 5.2 节镜头清单在**真机 PICO Space Pro/4 Ultra** 截取 4–7 张并导出 2560×1440、≤2MB |
| ❌ | 详情视频最多 3 个：MP4、1080p/1440p、单个 ≤100MB（Store 表单；Vibe Lab ≤500MB）、16:9；Vibe Lab 需封面 2560×1440 ≤5MB `[平台]`《编辑应用信息》《Vibe Lab 发布指南》 | `vibelab.yaml` `videos: []`；仓库根 `.gitignore` 忽略 `*.mp4/*.mov`，未发现成片 `[复核]` | 按第 5.3 节分镜真机录制 1 支 60–90 秒视频（建议 1440p、≤100MB），自备 2560×1440 封面 |
| ✅（草案） | 文案长度：应用名称 ≤50 字符（不得含价格诱导词、不得与现有应用重名）；一句话简介 ≤60 字符（Vibe Lab ≤80）；更新日志 ≤8000 字符且与实际一致；Vibe Lab 应用简介 ≤1000 字符（受限 Markdown）、标签 ≤10 个每个 ≤10 字符 `[平台]` | 第 4 节草案标题/卖点/描述均按限制撰写；`vibelab.yaml` 已有英文 slogan/description/notes 可作 Global/Vibe Lab 英文底稿 `[复核]` | 定稿后做字符数校验；提交前在控制台查重名（占用可申诉 `pico-devcenter@bytedance.com`） |
| ❌/待定 | 本地化：上线中国大陆/日本/韩国必须至少提供中/日/韩对应名称、截图、视频、介绍；CN 渠道填简中资产；非 CN 渠道需管理语言（控制台支持 16 种语言）；**应用内支持语言须与元数据一致，否则审核不通过**；CN 需完整简体中文（R9007）`[平台]`《编辑应用信息》《PXRC R9007》 | `res/values-zh-rCN/strings.xml` 仅含 `app_name=GazeDrop` 一条；应用界面文案主要为 Compose 内硬编码英文（审计所见屏幕/状态字符串均为英文）；商店中文文案草案尚未进入仓库 `[复核][审计]` | CN 渠道前：① 盘点并翻译核心流程 UI 字符串为简中（至少权限、配对、接收确认、发送、错误提示），或评估以英文元数据+英文界面申报全球渠道；② 中文截图/视频/介绍按第 4–5 节备齐；③ 确保商店声明语言与应用实际语言一致 |
| 待定 | 年龄分级：**中国大陆**由 PICO 按内容评定 8+/12+/16+（8+ 禁止与陌生人自由文字/语音/图片交流；12+ 起涉及语音社交等）；**非中国大陆必须走 IARC 问卷（免费）**，内容更新影响分级须重填，虚假回答可致移除 `[平台]`《应用信息审核标准·应用分级》《编辑应用信息·应用分级》 | 工具类、无暴力/色情/恐怖/赌博、无公开社交；存在配对后点对点文字/文件传输（需 4 位符号核对+接收同意）`[审计]` | CN 提交后等待 PICO 评级，审核备注说明配对信任模型；Global 渠道在控制台填邮箱走 IARC 问卷，建议按 Utility 如实填写（建议见 4.6） |

### 1.5 质量与 PXRC 功能自检（提审前真机必测）

| 状态 | 核对项（平台要求） | 现状 | 动作 |
|---|---|---|---|
| 待定 | 帧率：游戏/交互应用稳定 **≥72 FPS**（取 45 分钟或核心流程短者）；媒体类 ≥60；Early Access ≥60；AppSW 渲染只需目标帧率一半（R3001）`[平台]` | 无真机帧率数据；CI 仅有静态对齐/ABI 校验 `[审计]` | 在 PICO Space Pro 真机用 PICO 性能工具/录屏帧统计测核心流程（发现→配对→舞台选择→收发文件），留存报告；不达标先降面板复杂度/分辨率 |
| 待定 | 热/电：满电连续运行 Neo3/PICO 4 系列 45 分钟、**PICO Space Pro 60 分钟**不触发低电/过热警告（R3002）；连续 45 分钟无崩溃/卡死/花屏/无响应（R3003）；冷启动 5 秒内出 VR/Loading、10 秒内进主菜单（R3004）`[平台]` | 无实测记录 | 按 R3002/R3003/R3004 做真机 endurance 与冷启动计时，记录机型/系统版本（审计探针环境为 B3110 / OS 6.3.0） |
| 待定 | 系统能力：Home 键暂停返回保进度（R4001）、摘头显继续下载（R4002）、截屏/录屏不阻断（R4003）、双击右侧面板快速透视（R4005）、长按 Home 重置视角（R4006）、菜单键呼出应用菜单（R7001）`[平台]` | 代码有生命周期处理（ON_PAUSE/ON_STOP 时舞台回到 Names 并取消追踪 Job，`GazeDropSophonStageScreen.kt:108-122`），但未做 PXRC 逐项真机验证 `[复核]` | 逐项真机走查并录像；确认传输在 Home/摘戴后的状态保持与恢复 |
| 待定 | 追踪/空间专项：手势 H1001–H1005、MR M1001–M1006、MR 安全防护 M2001–M2003、Avatar A1001–A1007、体感 S1001–S1009；使用 MR 安全防护须全程透视、无长时间大范围虚拟遮挡、无跑动激烈交互 `[平台]` PXRC 全文 | Manifest 仅声明 SPATIAL_DATA/EYE_TRACKING；审计确认消费的是控制器位姿/按键、世界锚点与可选眼动；**未发现 `HAND_TRACKING` 权限或手势 API 消费**；但 `vibelab.yaml` 的 `features` 勾选了 `hand_tracking`、`eye_tracking`、`mixed_reality`、`controller_support`，Manifest 另有 `pico.spatial.windowcontainer.style=1`（注释含 "Full Space MR Stage promotion"）与 stage 容器 `GazeDropSophonStage`（style: mixed）`[审计][复核]` | **核对特性声明与实际实现一致**：若不使用手势追踪，控制台特性不要勾 hand_tracking（或补实现+权限+ H 系列自检）；若使用 MR/透视，按 M/M2 系列配置安全模式（Spatial 默认安全模式/VR 边界/MR 障碍物检测）并真机验证；上传表单自动识别的特性可人工修改，勾选的安全区大小须与应用内推荐一致（S1008） |
| 待定 | 渲染分辨率建议 PICO 4+ 2160×2160（R9010 建议项）；默认语言匹配系统（R9007）`[平台]` | 未核查渲染分辨率配置；简中 UI 缺失见 1.4 | 真机检查清晰度；补中文（见 1.4） |
| 待定 | 审核测试配合：需登录/资产的应用提供空白账号 1 个（成年实名、未建角色）+高级账号 1 个；审核备注写清特殊设置与主要测试案例；审核附件尽量给全量文案/美术 `[平台]`《发布正式应用》 | 本应用**无账号体系**，无需测试账号；但核心功能需要"同伴"（另一台头显或运行 gazedropd 的电脑）`[审计]` | 审核备注写明两种测试拓扑：① 两台 PICO 头显同局域网互装本应用互传；② 头显 + Mac 运行开源 `gazedropd`（仓库 README 有启动与 ADB 隧道说明）；附配对符号核对步骤与测试附件包 |
| 待定 | 发布节奏：审核 5–7 工作日、工单 1–3 工作日；每版本都审核；审核通过后才能建下一正式版本；频繁撤回降低优先级；PICO 商店**每周四（UTC+8）批量发布**；CN 消费者商店首次发布只能选某个周四 10:00（UTC+8）；企业商店首次只能尽快发布 `[平台]`《发布正式应用》 | 未提交 | 倒排计划：素材/签名/政策就绪后留 5–7 工作日审核；首次发布预约周四 10:00；避免反复撤回 |

### 1.6 Vibe Lab 通道附加核对（若走中国区极速通道）

| 状态 | 核对项（平台要求） | 现状 | 动作 |
|---|---|---|---|
| ✅/待定 | 账号登录 `developer-cn.picoxr.com/vibelab/myapp`；发布地区固定中国大陆；GitHub 仓库 URL + **完整 40 位 Commit ID**（`git rev-parse HEAD`）；一个仓库只放一个应用、仓库根即工程根；私有库配 Deploy Key；单文件 <100MB（>50MB 警告）`[平台]`《Vibe Lab 发布指南》《提交要求》 | 仓库公开 `github.com/Boulea7/gazedrop-xr`，含 `vibelab.yaml`；当前审计 HEAD `2693df6`；Gradle wrapper 8.13、AGP 8.13.2、compile/targetSdk 35、minSdk 32、Java/Kotlin target 11（≤17）、单 Application module、仅 arm64、只产 APK 配置 `[审计][复核]`，与 Android Spatial 云打包工具链口径基本吻合 | 提交时填当日完整 commit；确认根目录 release 构建产出唯一一个 release APK；不要提交 `local.properties`/keystore/密码/token（`.gitignore` 已忽略 `android/local.properties`、`*.jks/*.keystore`） |
| ✅ | Vibe Lab 签名：**平台统一签名**，仓库不得含 keystore/密码；Android Spatial 构建脚本不配 release 签名（或 keystore 缺失时仍构建成功）；Unity 保持 debug signingConfig、关 Custom Keystore `[平台]` | 当前 release 显式用 debug signingConfig，无 keystore——在 Vibe Lab 云打包下可构建并由平台重签 `[审计][复核]` | 第 6.3 节的 Gradle 改造采用"有 `keystore.properties` 用 release 证书、缺失回退 debug"，同时满足 Store 自有签名与 Vibe Lab 云打包 |
| 待定 | 表单字段：作品名称 ≤50；一句话简介 ≤80；应用简介 ≤1000（受限 Markdown）；内容标签 ≤10 个每个 ≤10 字符；分类 应用/游戏；特性标签至少 1 项；版本名称 ≤50；版本说明 ≤1000；**AI IDE 与主要 AI 模型必填且面向用户展示**；队友 ≤3 `[平台]` | `vibelab.yaml` 已填 `ai_tool: Antigravity`、`ai_model: gemini-4-neon-xhigh`、`teammates: []`、tags 两个 productivity/utilities `[复核]` | 提交网页表单时如实核对 AI 工具/模型字段（与实际构建所用工具一致）；中文简介可用第 4 节描述压缩到 1000 字符内；版本更新须仓库或 commit 至少一项变更且版本名不同 |
| 待定 | 素材口径：图标选填 jpg/jpeg ≤4MB 1024²；海报必填 16:9 2560×1440 ≤5MB；截图必填 1–7 张 2560×1440 ≤5MB；视频选填 ≤3 个 MP4 ≤500MB 1080p/1440p + 封面 `[平台]` | 方形/宽幅海报源文件已备（宽幅需压到表单口径）；截图/视频缺（见 1.4/第 5 节） | 与 Store 素材共用一套真机素材，按各通道体积上限分别导出 |

---

## 2. 权限说明（Manifest + 运行时 + 隐私政策对应）

总原则（PXRC R5001）：只申请与功能直接相关的最小权限；PICO 支持的权限枚举为存储空间、位置、麦克风、电话、通讯录、相机；权限在使用对应功能时弹窗，功能未使用前不得提前索权。GazeDrop XR 源 Manifest 仅声明下表 5 项，另有 AndroidX 自动生成的签名级权限（无需用户授权）。

| 权限 | 级别 | 用途（代码事实） | 触发时机 | 拒绝后的降级 |
|---|---|---|---|---|
| `android.permission.INTERNET` | 普通权限（安装时授予，无运行时弹窗） | 全部网络能力：OkHttp 客户端、头显入站 HTTP 服务（TCP 9498）、mDNS/NSD 发现、与同伴的 HTTP/WS 传输；所有出站目标经 `LanHostGuard` 限定为环回/RFC1918/链路本地/ULA/`*.local` `[审计]` | 应用安装即具备；启动网络/发现功能时实际使用 | 普通权限用户无法在运行时拒绝；若系统/网络策略禁止联网，则发现与传输不可用，应用本地界面仍可打开 |
| `android.permission.ACCESS_NETWORK_STATE` | 普通权限 | 网络/NSD 运行所需声明；应用 Kotlin 源码中无直接 `ConnectivityManager/NetworkCallback` 调用，仅在控制器中枚举 `NetworkInterface` 获取本机局域网 IPv4 用于自卡片 `[审计]` | 安装时授予；生成同伴自卡片时读取网卡地址 | 无运行时拒绝路径；若不可用，自卡片中的地址字段可能缺失，不影响已建立连接的传输 |
| `android.permission.CHANGE_WIFI_MULTICAST_STATE` | 普通权限 | 获取 `WifiManager.MulticastLock`（锁名 `gazedrop-nsd-lock`）以接收 mDNS 多播（UDP `224.0.0.251:5353`，服务类型 `_gazedrop._tcp.local.`）；发现停止时 `release()` 释放锁 `[审计]`（`NsdPeerDiscovery.kt:24,39-43,225-227`） | 用户进入同伴发现/舞台流程开始浏览时加锁，停止时释放 | 若多播接收受限导致自动发现失败：仍可通过 **USB/ADB 环回隧道**（头显 `127.0.0.1:24998` → 9498；伴侣 `127.0.0.1:9499`，中继 `24997→9499`）或 `gazedrop://beam?peer=…&host=…&port=…` 深链指定已知同伴地址连接（这些路径在仓库脚本/解析器中存在）`[审计]` |
| `com.picovr.permission.SPATIAL_DATA` | PICO 运行时权限，需动态 `requestPermissions` | Full Space 舞台的 `WorldTrackingManager` 锚点、控制器位姿/按键与空间标记（`StageReceiverMarks`/`StageTracking`），用于把同伴卡片摆放到空间中、手柄射线瞄准与本地对齐 `[审计]` | 进入 `GazeDropSophonStageScreen` 后，用户发起"放置标记（Picker.Place，仅需本权限）"或"对齐/注视选择（Picker.Align/Look，同时申请本权限+眼动）"时，经 `RequestMultiplePermissions` 弹窗；已授权则不弹 `[复核]` | 权限回调中任一必需权限未授予即 `names(SpatialProblem.PERMISSION)` 回到**名称列表选择器（Picker.Names，默认模式）**并显示权限提示；运行中抛 `SecurityException` 同样回退名称列表。即空间摆放/空间瞄准不可用，但按名称选择同伴的核心路径保留 `[复核]`（`GazeDropSophonStageScreen.kt:96-105,123-153,201-214,286`） |
| `com.picovr.permission.EYE_TRACKING` | PICO 运行时权限，需动态申请 | 可选的眼动注视设备选择：`EyeTrackingProvider` 读取注视位姿，仅用于本地高亮/确认同伴 `[审计]`（`StageTracking.kt:104-169`） | **仅**在用户主动选择眼动/对齐流程时与 SPATIAL_DATA 一起申请；不进入该流程则永不请求 | 拒绝后眼动选择流程不可用，自动回到名称列表选择；用户仍可用手柄射线/名称列表完成同伴选择（审计明确记录"Falls back to name selection if denied"）`[审计][复核]` |
| `dev.gazedrop.xr.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | signature 级（AndroidX 自动合并生成） | 保护 AndroidX `ProfileInstallReceiver` 等非导出接收器 | 安装时自动生成 | 无需用户操作，无隐私影响 |

**明确未声明、未使用的敏感权限/能力**（审计 grep 与 Manifest 双重确认）：`android.permission.CAMERA`（无相机/彩透原始帧调用，未使用 `XR_PICO_camera_image`）、`android.permission.RECORD_AUDIO`（无 `AudioRecord`/语音）、`READ/WRITE_EXTERNAL_STORAGE` 与 `READ_MEDIA_*`（文件经 `ActivityResultContracts.OpenDocument()` 系统选择器与一次性 `ACTION_SEND` content URI 访问，保存经 `MediaStore.Downloads` 写入 `Downloads/GazeDrop/`，minSdk 32 无需存储权限）、`ACCESS_FINE/COARSE_LOCATION`（无 `LocationManager`）、`READ_CONTACTS`、`READ_PHONE_STATE`、`com.picovr.permission.HAND_TRACKING`（无手势追踪 API 消费；当前输入为控制器+可选眼动）。`[审计]`

**权限与商店表单一致性待办**：上传版本时系统会自动识别特性并勾选、可人工修改。`android/vibelab.yaml` 的 `features` 列了 `hand_tracking / eye_tracking / mixed_reality / controller_support`，其中 `hand_tracking`、`mixed_reality` 与 Manifest/代码实际能力需在提审前核对一致（见 1.5 与 R6）；控制台"权限说明"文案应与上表一致，避免"申请了未用权限/声明与功能不符"的拒审点。

---

## 3. 隐私政策草案

> 以下中文全文与 English full text 为可直接托管的政策草案。定稿前替换全部占位符：`<operator-entity>`（与 PICO 组织认证一致的主体全称）、`<contact-email>`（真实可收信邮箱）、`<effective-date>`（生效日期，建议与首次提审/上线日一致）。若托管为独立页面，建议在页脚同时标注版本号与更新日期。

### 3.1 简体中文隐私政策（中文全文）

# GazeDrop XR 隐私政策

**版本**：草案 v0.1（待定稿）
**生效日期**：`<effective-date>`
**运营主体**：`<operator-entity>`（以下简称"我们"）
**联系邮箱**：`<contact-email>`

本政策说明 GazeDrop XR（PICO 头显应用，包名 `dev.gazedrop.xr`，以下简称"头显应用"）以及与它配合使用的开源桌面配套程序 GazeDrop（`gazedropd` 守护进程、`gazedrop` 命令行、网页伴侣与 MCP 服务，以下简称"桌面配套"）如何处理信息。头显应用是一款局域网文件与文字互传工具：它不提供账号注册，不运营云端服务器，不包含广告或统计分析 SDK。请在使用前仔细阅读本政策。

我们遵循《中华人民共和国个人信息保护法》《中华人民共和国数据安全法》《中华人民共和国网络安全法》《App 违法违规收集使用个人信息行为认定方法》《儿童个人信息网络保护规定》《移动互联网应用程序信息服务管理规定》的要求，按照合法、正当、必要和诚信原则处理信息。

#### 一、我们处理的信息、目的与方式

1. **随机设备标识与偏好设置**。首次运行时，头显应用在应用私有存储（Android `MODE_PRIVATE`，文件 `gazedrop_xr_prefs`）中生成一个随机安装标识（形如 `spacepro-xxxxxxxx`），并保存你的语言偏好，以及你主动使用过的 USB/环回隧道的同伴连接配置（仅指向 `127.0.0.1` 本机环回地址）。该标识是应用随机生成的，不是 IMEI、MAC、序列号等永久设备标识。目的：在局域网同伴列表中区分本设备、记住你的语言与隧道选择。保存期限：直至你清除应用数据或卸载应用。

2. **局域网同伴发现信息**。为在同一局域网内发现运行 GazeDrop 的电脑或另一台头显，应用通过 mDNS/DNS-SD（服务类型 `_gazedrop._tcp.local.`，UDP 多播 `224.0.0.251:5353`）广播并浏览同伴卡片，卡片内容包括：随机同伴标识、显示名称（默认为 `PICO Space Pro` 或 `Space Pro（设备型号）`）、设备类型、能力标记，以及本设备的私有局域网 IP 地址与端口。这些信息仅发送到你所在局域网的多播组与局域网内的解析者，**不经过互联网**。目的：设备发现与建立连接。

3. **你主动选择传输的文件与文字**。你可以通过系统文件选择器或系统分享菜单选择任意类型的文件，或发送不超过 4 KiB 的文字摘录。传输时会处理文件的显示名、大小、MIME 类型与 SHA-256 校验值以及文件内容字节，用于在你选定的、经配对核对的同伴之间完成传输与完整性校验。
   - **接收侧（头显）**：收到的文件先写入应用私有缓存目录 `cacheDir/gazedrop_pending/incoming-<uuid>.part`（单文件上限 2 GiB、最多 64 个暂存项；孤立暂存文件 24 小时后清理），并在界面弹出接收确认。**只有你点击"接受并保存"后**，文件才会通过系统 MediaStore 保存到公共下载目录 `Downloads/GazeDrop/`；你选择拒绝时，暂存文件立即删除。
   - 已接受的文字摘录以 UTF-8 文本保存于应用私有目录 `/data/data/dev.gazedrop.xr/files/gazedrop_inbox/excerpts/hd-<uuid>.txt`。待处理的文字仅保存在内存中（待决定项 24 小时、已决定项 1 小时后清除）。
   - 你选择的图片在发送/预览前仅在内存中生成边长不超过 1536 像素的缩小预览，不做其他处理。
   - 保存到 `Downloads/GazeDrop/` 的文件属于你设备上的公共文件，可通过系统文件管理器查看、移动或删除；应用私有目录中的数据可通过系统"清除存储/清除数据"或卸载删除。

4. **空间、眼动与控制器数据（仅在设备本地使用）**。当你使用 Full Space 空间舞台时，PICO 系统 SDK 向应用提供注视位姿、控制器位姿与按键事件、世界锚点变换。这些数据仅用于在本机完成空间定位、射线瞄准、同伴卡片摆放与眼动选择。应用**不存储眼动或位姿数据**（代码中明确不持久化 pose/eye 数据）；唯一的持久化内容是一组待由 PICO 原生层清理的锚点 UUID 字符串集合（`stage_anchor_cleanup`）。离开设备的只有"你最终选中了哪个同伴"这一选择结果，且该结果在你按下发送后才随传输流程发出。

5. **配对与会话凭据（仅内存）**。配对过程使用临时 X25519 密钥、随机数、4 位符号核对码与Bearer 会话令牌。这些凭据仅保存在内存中，会话令牌不会被序列化写入磁盘；应用重启或重新打开后需重新配对（环回隧道记忆除外，且仅指向本机）。

6. **桌面配套程序的本地数据（如你使用）**。桌面配套在你的电脑上保存：已接收文件于 `~/Downloads/GazeDrop/`；传输暂存与回执于 `~/.gazedrop/staging/`（含持久同伴标识 `companion-id`、回执与撤销记录，24 小时清理与进程锁）；已接受的上下文胶囊、交接文件与文字摘录于 `~/.gazedrop/inbox/`；仅当通过仓库脚本启动时写日志 `~/Library/Logs/gazedrop-xr/gazedropd.log`。桌面配套还会探测本机 `127.0.0.1` 上的 OpenLark/Persona/Buffin 等本地代理端口（仅 120 毫秒存在性探测），并在你使用上下文打包时读取本机 agent 的显示名称、Git 仓库目录名与分支名（不保留进程命令行等其他信息，且这些元数据不会出现在局域网 `/self` 响应与 mDNS 广播中）；胶囊内容经过密钥脱敏与路径越界校验。桌面端的 macOS 通知与剪贴板读取仅用于通知与（显式开启 `--sync-clipboard` 时）剪贴板同步。

7. **我们不收集的信息**。我们不要求注册账号，因此不收集姓名、手机号、邮箱、密码；不申请位置、通讯录、相机、麦克风、电话状态权限；不采集 IMEI、MAC、序列号等永久设备标识；不使用广告标识符（OAID）；不集成数据分析、崩溃上报、广告或推送 SDK；应用内没有任何遥测、更新检查或埋点。

#### 二、权限说明（逐项）

| 权限 | 用途 | 何时申请 | 拒绝的影响 |
|---|---|---|---|
| `INTERNET` / `ACCESS_NETWORK_STATE` / `CHANGE_WIFI_MULTICAST_STATE` | 局域网通信与 mDNS 发现所需的普通权限 | 安装时授予；多播锁在发现期间获取、停止时释放 | 无运行时拒绝弹窗；多播发现受限时可改用 USB/ADB 环回隧道或深链指定地址 |
| `com.picovr.permission.SPATIAL_DATA` | Full Space 空间舞台、锚点与控制器位姿 | 你主动进入空间放置/对齐流程时弹出系统授权 | 空间摆放与空间瞄准不可用，自动回到名称列表选择同伴，文件传输的网络与同意流程不受该权限控制 |
| `com.picovr.permission.EYE_TRACKING` | 可选的眼动注视选择同伴 | 仅在你选择眼动流程时与空间权限一起申请 | 眼动选择不可用，可改用手柄射线或名称列表选择 |

我们不会在你使用对应功能之前弹出权限请求，也不会频繁索权。你可以随时在系统"设置 → 应用 → GazeDrop XR → 权限"中关闭上述权限。

#### 三、数据存储位置与保存期限

| 数据 | 存储位置 | 期限 |
|---|---|---|
| 随机安装标识、语言、环回隧道记忆 | 头显应用私有 SharedPreferences `gazedrop_xr_prefs` | 至清除数据/卸载 |
| 接收中的文件暂存 | 头显应用私有 `cacheDir/gazedrop_pending/` | 等待你决定；孤立文件 24 小时清理；拒绝即删除 |
| 已接受文件 | 头显公共目录 `Downloads/GazeDrop/`（MediaStore） | 直至你手动删除 |
| 已接受文字摘录 | 头显应用私有 `files/gazedrop_inbox/excerpts/` | 直至清除数据/卸载 |
| 配对密钥/会话令牌/待决文字 | 内存 | 进程结束/超时（文字待决 24h、已决 1h） |
| 桌面端接收文件 | 电脑 `~/Downloads/GazeDrop/` | 直至你手动删除 |
| 桌面端暂存/回执/收件箱 | 电脑 `~/.gazedrop/staging/`、`~/.gazedrop/inbox/` | 暂存/回执 24 小时清理机制；收件箱内容直至你删除 |
| 桌面日志 | `~/Library/Logs/gazedrop-xr/gazedropd.log`（仅脚本启动时） | 由你管理 |

所有数据均存储在你自己的设备上；我们没有用于接收这些数据的云端服务器。

#### 四、数据是否离开设备、如何传输

- 头显应用的全部网络通信限于**局域网或本机环回**：mDNS 多播发现、头显入站接收服务（默认 TCP 9498，端口被占用时使用临时端口）、与同伴的 HTTP/WebSocket 传输（桌面配套默认 TCP 9499）。代码层面的 `LanHostGuard` 只允许环回地址、RFC1918 私有地址、链路本地/IPv6 ULA 与合法 `*.local` 名称，公网地址一律拒绝；HTTP 客户端禁用代理与重定向。
- 离开头显设备的数据仅有两类：(1) 你主动选择并完成配对的同伴所接收的文件/文字字节及其元数据；(2) 局域网发现广播中的同伴卡片信息（标识、名称、类型、能力、私有地址/端口）。这些数据的接收方是你指定的同局域网同伴设备，不是我们或任何云端服务。
- **传输安全说明**：当前传输协议（协议 v1）使用临时 X25519 密钥进行配对认证、通过带外 4 位符号核对防止错连、使用会话令牌鉴权并以 SHA-256 校验文件完整性，但**协议本身不对传输载荷加密**（明文 HTTP）。链路保密性依赖你所在网络的可信程度。请仅在可信局域网中传输敏感文件，或使用 ADB/加密隧道等受保护通道；不要在不可信公共网络中使用。
- 桌面配套的**可选图像扫描功能**（`gazedrop scan`、MCP 工具或本地 API 触发；头显商店应用的界面当前没有该功能入口）默认在本机进行像素/元数据检查，或优先探测本机 `127.0.0.1:11434` 的 Ollama/MLX 本地模型。仅当你显式配置了云端模型的 API 密钥并主动发起扫描时，图片（不超过 16 MiB，Base64）才会发送到你选定的后端：OpenAI（`api.openai.com`）、Google Generative Language（`generativelanguage.googleapis.com`）、火山引擎方舟（`ark.cn-beijing.volces.com`）或你自定义的 OpenAI 兼容端点；相关密钥仅从你的环境变量读取，扫描输出会经过密钥脱敏。该功能不属于头显应用的默认数据流程。

#### 五、第三方与 SDK 清单

头显应用集成的第三方组件如下（均不用于广告、分析或用户画像）：

| 组件 | 提供方 | 许可证 | 用途与数据 |
|---|---|---|---|
| PICO Spatial SDK 6.3.4（`com.pico.spatial:bom/core/foundation/ui/sense/tracking`） | 字节跳动/PICO | 专有 SDK，其使用受 PICO 开发者协议与 SDK 许可条款约束 | 空间面板、WorldAnchor、控制器与眼动追踪能力；空间/位姿/眼动数据经 PICO 系统运行时在本机处理，不向我们传输 |
| AndroidX core-ktx 1.13.0、appcompat 1.6.1、annotation 1.7.0 | Android Open Source Project/Google | Apache License 2.0 | 基础兼容库 |
| Kotlin 2.1.20、kotlinx-coroutines 1.9.0、kotlinx-serialization-json 1.7.3 | JetBrains | Apache License 2.0 | 语言与协程/序列化 |
| OkHttp/Okio 4.12.0 | Square | Apache License 2.0 | HTTP/WebSocket 客户端 |
| Feather Icons 4.29.2 | Feather Icons 贡献者 | MIT | 矢量图标（许可声明已随包置于 `assets/notices/Feather.txt`） |
| JUnit 4.13.2 | JUnit 项目 | Eclipse Public License 1.0 | 仅单元测试依赖，不打包进发布 APK |

桌面配套另使用 Go 生态组件（`gorilla/websocket` BSD-2-Clause、`miekg/dns` BSD-3-Clause、`golang.org/x/net|sys|sync` BSD-3-Clause 及 Go 标准库 BSD 风格许可）与 Web 组件（React 19 MIT、lucide-react ISC 含 Feather MIT 部分、Vite MIT、`@webspatial/*` MIT——当前受版本控制的 Web 源码未引用 WebSpatial 包，发布前将重建网页产物）。完整许可文本见开源仓库 `daemon/internal/notices/LICENSES.txt`、`web/public/third-party-LICENSE.txt` 与 `web/public/lucide-LICENSE.txt`。

我们不与任何第三方共享你的文件、文字或空间数据用于商业目的；除上述你主动选择的局域网同伴与（桌面可选扫描中）你自行配置的模型后端外，不存在其他数据接收方。

#### 六、你的权利

1. **查询与更正**：本应用无服务器账号与个人档案，你的数据保存在本机。你可以直接在设备上查看 `Downloads/GazeDrop/` 中的文件与应用收件箱内容；如需我们协助处理，可通过 `<contact-email>` 联系。
2. **删除**：删除 `Downloads/GazeDrop/` 中的文件可使用系统文件管理器；删除应用私有数据与随机标识可在系统"设置 → 应用 → GazeDrop XR → 存储"中选择"清除数据/清除缓存"，或直接卸载应用。桌面端可删除 `~/Downloads/GazeDrop/` 与 `~/.gazedrop/` 目录。
3. **撤回授权**：在系统权限设置中关闭 SPATIAL_DATA/EYE_TRACKING 即可撤回；撤回不影响此前已保存的文件，也不影响名称列表选择与文件传输。
4. **注销账号**：本应用没有账号注册与登录，因此无账号注销流程；卸载即删除全部本地身份与应用数据。
5. **个性化推荐**：本应用不提供个性化推荐、不进行用户画像、不投放广告，因此没有推荐关闭开关。
6. **投诉与举报**：如对本政策或数据处理有疑问、投诉或举报，可发送邮件至 `<contact-email>`。你也可以通过 PICO 平台渠道反馈：头显内"设置 → 通用 → 问题反馈 → 投诉举报"、邮箱 `service@picoxr.com`、客服电话 400-1006-822（09:00–21:00）。

#### 七、未成年人保护

本应用是面向一般用户的效率工具，不专门面向不满 14 周岁的儿童设计，不收集儿童个人信息，不含游戏玩法与付费。若你是未成年人，请在监护人指导下使用；若监护人发现我们在未取得有效同意的情况下收集了儿童个人信息，可通过 `<contact-email>` 联系我们删除。

#### 八、政策更新

我们可能适时更新本政策。当处理目的、方式或范围发生重大变更时，我们会更新本页面并在应用内以显著方式提示；更新后的政策自标注的生效日期起适用。

---

### 3.2 English Privacy Policy (full text)

# GazeDrop XR Privacy Policy

**Version**: Draft v0.1 (pending finalization)
**Effective date**: `<effective-date>`
**Operator / Legal entity**: `<operator-entity>` (the same entity as the PICO developer organization)
**Contact email**: `<contact-email>`

This Privacy Policy describes how **GazeDrop XR** (the PICO headset application, package name `dev.gazedrop.xr`, the "Headset App") and its optional open-source desktop companion **GazeDrop** (the `gazedropd` daemon, the `gazedrop` CLI, the web companion and the MCP server, the "Desktop Companion") process information. GazeDrop XR is a local-area-network file and text transfer tool. It has no account registration, operates no cloud server, and contains no advertising or analytics SDK.

#### 1. Information we process, purposes and legal basis

1. **Random device identifier and preferences.** On first launch the Headset App generates a random install identifier (form `spacepro-xxxxxxxx`) stored in app-private SharedPreferences (`gazedrop_xr_prefs`, `MODE_PRIVATE`), together with your language preference and any USB/loopback tunnel configuration you explicitly used (pointing only at `127.0.0.1`). This identifier is randomly generated by the app and is not an IMEI, MAC address or serial number. Purpose: distinguish this device on the local peer list and remember language/tunnel choices. Retention: until you clear app data or uninstall the app.

2. **LAN discovery information.** To discover computers or other headsets running GazeDrop on the same local network, the app advertises and browses mDNS/DNS-SD service `_gazedrop._tcp.local.` (UDP multicast `224.0.0.251:5353`). Peer cards contain a random peer id, a display name (default `PICO Space Pro` or `Space Pro (<device model>)`), device kind, capability flags, and the device's private LAN IP addresses and ports. This information is sent only to the local multicast group and resolvers on your LAN; it never traverses the Internet. Purpose: peer discovery and connection setup.

3. **Files and text you choose to transfer.** You may select files of any type through the system document picker or the system share sheet, and send text excerpts of at most 4 KiB. We process file display name, size, MIME type, SHA-256 checksum and file bytes to transfer them between the peer you selected after code verification and to verify integrity.
   - **Receiving on the headset:** incoming files are first written to app-private cache `cacheDir/gazedrop_pending/incoming-<uuid>.part` (up to 2 GiB per file, at most 64 staged items; orphaned staging files are removed after 24 hours) and a consent dialog is shown. A file is saved to the public `Downloads/GazeDrop/` folder via MediaStore **only after you tap "Accept and save"**; if you decline, the staging file is deleted immediately.
   - Accepted text excerpts are stored as UTF-8 at `/data/data/dev.gazedrop.xr/files/gazedrop_inbox/excerpts/hd-<uuid>.txt`. Pending text lives in memory only (pruned after 24 hours while pending and 1 hour after a decision).
   - Picked images are decoded only into an in-memory downscaled preview (long edge at most 1536 px).
   - Files saved under `Downloads/GazeDrop/` are public files on your device that you can inspect, move or delete with the system file manager; data in app-private storage can be removed via system "Clear storage / Clear data" or uninstall.

4. **Spatial, eye and controller data (on-device only).** In the Full Space stage, the PICO system SDK provides eye gaze poses, controller poses and button events, and world-anchor transforms. These are used solely on the device for local positioning, ray aiming, placing peer marks and optional eye-based selection. The app does **not** store pose or eye data; the only persisted spatial data is a string set of PICO anchor UUIDs (`stage_anchor_cleanup`) awaiting native removal. The only result that leaves the device is which peer you selected, and it is sent only after you press send.

5. **Pairing and session credentials (memory only).** Pairing uses ephemeral X25519 keys, nonces, a four-symbol out-of-band verification code and a bearer session token. These credentials exist only in memory; the session token is never serialized to disk. Re-pairing is required after restart (except remembered loopback tunnel settings, which point only at localhost).

6. **Desktop Companion local data (if used).** The Desktop Companion stores received files in `~/Downloads/GazeDrop/`; transfer spool and receipt recovery data in `~/.gazedrop/staging/` (including a persistent companion id, receipts and revocation files, 24-hour cleanup and a process lock); accepted context capsules, handoff files and excerpts in `~/.gazedrop/inbox/`; and, when launched via the repository script, a log at `~/Library/Logs/gazedrop-xr/gazedropd.log`. It probes local ports `127.0.0.1:3333` (OpenLark), `18660` (Persona) and `19514` (Buffin) with 120 ms presence checks. Context packing reads only local agent display names, Git repository basenames and branch names (no process command lines; these metadata are stripped from non-loopback `/self` responses and omitted from mDNS TXT records); capsule content passes secret redaction and path-containment checks. macOS notifications and clipboard reading are used for notifications and, only with explicit `--sync-clipboard`, clipboard synchronization.

7. **What we do not collect.** There is no account registration, so we do not collect names, phone numbers, email addresses or passwords. We do not request location, contacts, camera, microphone or phone-state permissions. We do not collect IMEI, MAC addresses or serial numbers. We do not use advertising identifiers (OAID), and we integrate no analytics, crash reporting, advertising or push SDK. The app contains no telemetry, update checks or tracking beacons.

#### 2. Permissions

| Permission | Purpose | When requested | Effect of denial |
|---|---|---|---|
| `INTERNET`, `ACCESS_NETWORK_STATE`, `CHANGE_WIFI_MULTICAST_STATE` | Ordinary permissions required for LAN communication and mDNS discovery; the multicast lock is acquired during discovery and released on stop | Granted at install | No runtime denial prompt; if multicast discovery is unavailable, you can use the USB/ADB loopback tunnel or a `gazedrop://beam` deep link with an explicit host/port |
| `com.picovr.permission.SPATIAL_DATA` | Full Space stage, world anchors and controller poses | System runtime prompt when you start a spatial place/align flow | Spatial placement and aiming are unavailable; the app falls back to the name-list peer picker; the transfer and consent flows do not depend on this permission |
| `com.picovr.permission.EYE_TRACKING` | Optional eye-gaze peer selection | Requested together with SPATIAL_DATA only when you choose the eye flow | Eye selection is unavailable; you can use controller ray or the name list |

We never request a permission before the corresponding feature is used and never prompt repeatedly. You can revoke permissions at any time in system Settings → Apps → GazeDrop XR → Permissions.

#### 3. Storage locations and retention

| Data | Location | Retention |
|---|---|---|
| Random install id, language, loopback tunnel memory | App-private SharedPreferences `gazedrop_xr_prefs` | Until clear data / uninstall |
| Incoming staged files | App-private `cacheDir/gazedrop_pending/` | Until your decision; orphan cleanup after 24 h; deleted on decline |
| Accepted files | Public `Downloads/GazeDrop/` via MediaStore | Until you delete them |
| Accepted text excerpts | App-private `files/gazedrop_inbox/excerpts/` | Until clear data / uninstall |
| Pairing keys, session tokens, pending text | Memory | Process end; pending text pruned at 24 h / decided at 1 h |
| Desktop received files | `~/Downloads/GazeDrop/` | Until you delete them |
| Desktop spool/receipts/inbox | `~/.gazedrop/staging/`, `~/.gazedrop/inbox/` | 24 h cleanup for spool/receipts; inbox items until deleted |
| Desktop log | `~/Library/Logs/gazedrop-xr/gazedropd.log` (script launch only) | Managed by you |

All data resides on your own devices. We operate no cloud server that receives this data.

#### 4. Data leaving the device and transmission

- All Headset App network communication is confined to the **LAN or loopback**: mDNS discovery, the headset inbound HTTP receiver (default TCP 9498, ephemeral fallback), and HTTP/WebSocket transfers with peers (Desktop Companion default TCP 9499). The `LanHostGuard` code allows only loopback addresses, RFC 1918 private addresses, link-local/IPv6 ULA addresses and valid `*.local` names; public IPs are rejected. The HTTP client uses no proxy and disables redirects.
- The only data leaving the headset is (1) file/text bytes and metadata you actively send to a paired, code-verified peer, and (2) peer-card information (id, name, kind, capabilities, private address/port) in LAN discovery broadcasts. The recipient is the peer device you selected on your local network — not us and not any cloud service.
- **Transmission security note:** protocol v1 authenticates pairing with ephemeral X25519 keys, an out-of-band four-symbol comparison, and bearer session tokens, and verifies file integrity with SHA-256, but it does **not encrypt the payload** (cleartext HTTP). Confidentiality depends on the trustworthiness of your network. Use GazeDrop only on trusted LANs or over ADB/encrypted tunnels; do not transfer sensitive files on untrusted public networks.
- The Desktop Companion's **optional image-scan feature** (`gazedrop scan`, the MCP tool or the local API; there is no entry point in the shipped Headset App UI) performs local pixel/metadata inspection by default or probes a local Ollama/MLX endpoint at `127.0.0.1:11434` first. Only when you explicitly configure a cloud model API key and invoke a scan may images (up to 16 MiB, Base64) be sent to a backend you select: OpenAI (`api.openai.com`), Google Generative Language (`generativelanguage.googleapis.com`), Volcengine Ark (`ark.cn-beijing.volces.com`), or your own OpenAI-compatible endpoint. Keys are read from your environment variables only, and scan output passes secret redaction. This is not part of the Headset App's default data flow.

#### 5. Third parties and SDKs

| Component | Provider | License | Purpose / data |
|---|---|---|---|
| PICO Spatial SDK 6.3.4 (`com.pico.spatial:*`) | ByteDance / PICO | Proprietary; governed by the PICO developer agreement and SDK license terms | Spatial panels, WorldAnchor, controller and eye tracking; spatial/pose/eye data is processed on-device through the PICO system runtime and is not transmitted to us |
| AndroidX core-ktx 1.13.0, appcompat 1.6.1, annotation 1.7.0 | AOSP / Google | Apache-2.0 | Compatibility libraries |
| Kotlin 2.1.20, kotlinx-coroutines 1.9.0, kotlinx-serialization-json 1.7.3 | JetBrains | Apache-2.0 | Language, coroutines, serialization |
| OkHttp/Okio 4.12.0 | Square | Apache-2.0 | HTTP/WebSocket client |
| Feather Icons 4.29.2 | Feather contributors | MIT | Vector icons (notice bundled at `assets/notices/Feather.txt`) |
| JUnit 4.13.2 | JUnit | EPL-1.0 | Unit-test dependency only; not packaged in the release APK |

The Desktop Companion additionally uses Go components (`gorilla/websocket` BSD-2-Clause, `miekg/dns` BSD-3-Clause, `golang.org/x/net|sys|sync` BSD-3-Clause, BSD-style Go standard library) and web components (React 19 MIT, lucide-react ISC including Feather MIT portions, Vite MIT, `@webspatial/*` MIT — the current tracked web source does not import WebSpatial packages and the web bundle will be rebuilt before distribution). Full notices are in `daemon/internal/notices/LICENSES.txt`, `web/public/third-party-LICENSE.txt` and `web/public/lucide-LICENSE.txt`.

We do not share your files, text or spatial data with any third party for marketing, advertising or profiling. Apart from the LAN peer you explicitly select and, in the optional desktop scan, the model backend you configure, there are no other data recipients. Data collected from XR SDKs is not used for marketing, advertising or user profiling.

#### 6. Your rights

1. **Access and correction:** there is no server-side account or profile; your data is stored on your devices. You can inspect files in `Downloads/GazeDrop/` and the in-app inbox directly. For assistance, contact `<contact-email>`.
2. **Deletion:** delete files in `Downloads/GazeDrop/` with the system file manager; remove app-private data and the random identifier via system Settings → Apps → GazeDrop XR → Storage → Clear data/Clear cache, or uninstall the app. On desktop, delete `~/Downloads/GazeDrop/` and `~/.gazedrop/`.
3. **Withdrawal of consent:** disable SPATIAL_DATA or EYE_TRACKING in system permission settings at any time. Withdrawal does not affect previously saved files or the name-list transfer flow.
4. **Account cancellation:** the app has no account registration or login, so no account cancellation procedure applies; uninstalling removes all local identity and app data.
5. **Personalized recommendations:** the app provides no personalized recommendations, profiling or advertising, so no opt-out toggle is required.
6. **Complaints:** contact `<contact-email>`. You may also use PICO channels: in-headset Settings → General → Feedback → Report, email `service@picoxr.com`, or phone 400-1006-822 (09:00–21:00, UTC+8).

#### 7. Children

GazeDrop XR is a general-purpose productivity tool not directed at children under 14. It does not collect children's personal information, contains no gameplay and no payments. If a guardian believes we have collected a child's personal information without valid consent, contact `<contact-email>` for deletion.

#### 8. Changes

We may update this policy. Material changes to purposes, methods or scope will be reflected on this page and prominently notified in the app. Updated policy takes effect on the date stated above.

---

## 4. 商店页文案草案（简体中文，中国区渠道）

> 文风要求：朴实、只写审计/仓库中已实现的能力；不写云同步、端到端加密、投屏、语音、相机扫描等当前头显 APK 不存在或 UI 不可达的功能。字符数按平台限制预留余量。

### 4.1 标题（应用名称 / 短标题）

- **商店应用名称（控制台"应用名称"字段，≤50 字符）**：`GazeDrop XR`（与 `android/vibelab.yaml` 的 `app.name` 及商店 listing 一致；11 个字符）。
- **列表短标题/推广标题（≤30 字，本草案任务约束）**：`GazeDrop XR 头显电脑文件互传`（共 20 个字符，含空格与拉丁字母）。
- 备选：`GazeDrop XR 局域网快传`（16 字符）。名称中不含"免费/特价"等价格诱导词，不含他人商标。

### 4.2 一句话卖点（控制台"一句话简介"，≤60 字符）

> 同一局域网内，把文件和文字在 PICO 头显与电脑之间配对互传；每次接收都需你确认。

（约 42 个字符，满足 ≤60；Vibe Lab ≤80 亦满足。）

### 4.3 详细描述（≤500 字）

> GazeDrop XR 是一款运行在 PICO 头显上的局域网文件互传工具，用于在头显与同一网络中的电脑或另一台头显之间传输文件和文字。
>
> 使用流程：
> 1. 在电脑上运行开源的 GazeDrop 配套程序，或在另一台 PICO 头显上打开本应用；
> 2. 应用自动发现局域网内的同伴，核对屏幕上的 4 位配对符号后建立连接；
> 3. 接收文件时先进入待接收区，只有你点击"接受并保存"，文件才会保存到"下载/GazeDrop"；选择拒绝则立即删除暂存文件；
> 4. 发送文件可通过系统文件选择器或系统分享菜单选择任意类型文件，界面显示传输状态；文字摘录也可点对点传递。
>
> 在 Full Space 空间舞台中，可用手柄射线选择同伴；也可使用可选的眼动注视选择，拒绝眼动授权时可改用名称列表选择。空间锚点与位姿数据仅在本机用于定位和瞄准。
>
> 本应用不注册账号、不连接云端服务器、不含广告与统计 SDK。通信仅限你的局域网或本机环回地址，配对采用符号核对与会话令牌，文件校验 SHA-256 完整性。当前局域网传输不加密载荷，请在可信网络或 ADB/加密隧道中使用。
>
> 电脑端配套程序以 MIT 许可证开源，提供网页界面、命令行与 MCP 接口。

（定稿前用字符统计复核 ≤500 字；若控制台"应用简介"字段支持更长文本，可补充第 5 节素材对应的功能点，但不得新增未实现能力。）

### 4.4 关键词

`PICO`、`PICO Space Pro`、`PICO 4 Ultra`、`头显`、`VR`、`文件传输`、`局域网互传`、`无线传文件`、`配对传输`、`开发者工具`、`素材传输`、`GazeDrop`

（关键词均与实际功能/设备相关；不堆砌竞品商标词。）

### 4.5 分类

- 控制台分类：**应用（非游戏）→ 工具/效率（实用工具 / 文件管理）**。
- Vibe Lab 表单"分类"二选一：**应用（application）**（与 `vibelab.yaml` `category: application` 一致）；内容标签建议 `效率`、`工具`（yaml 中为平台标签 `vibelab_server_vibe_app_tag_productivity`、`..._utilities`，网页表单按可选标签选择 ≤10 个、每个 ≤10 字符）。

### 4.6 年龄分级建议

- **中国大陆**：无需开发者填问卷，由 PICO 按内容评定 8+/12+/16+。本应用无暴力、血腥、色情、恐怖、赌博、管制物品内容；无广告、无付费、无抽奖；无公开 UGC/社交广场；设备间文字与文件传输发生在**经 4 位符号配对核对的同局域网可信同伴**之间，且接收方逐次同意，不属于 8+ 标准所禁止的"与陌生人一对一自由交流"。**建议按工具类如实申报，预期 PICO 评定为 8+ 档；若审核认为点对点文字传输构成交流互动，可能上调至 12+，以 PICO 评定为准。** 提审备注中写明配对码+接收同意机制。
- **非中国大陆（全球）**：所有应用必须完成免费 **IARC 问卷**。建议问卷按 Utility/Productivity 如实填写：无暴力/性/毒品/赌博内容、无用户生成内容公开发布、无内置社交聊天、无广告与内购；预期最低分级档（如 IARC 3+/PEGI 3 一类），**最终以 IARC 证书与各司法辖区（如澳大利亚）额外要求为准**；内容更新若改变分级须重新填写。

### 4.7 全球渠道英文文案底稿（供非 CN 渠道，不替代英文隐私政策）

仓库 `android/vibelab.yaml` 已有可直接改写的英文底稿（`[复核]`）：

- Name: `GazeDrop XR`
- Slogan（≤60 字符口径需压缩）：`Share files between PICO Space Pro and your Mac.`（51 字符，可用于 Vibe Lab ≤80 字段；Store 一句话简介 ≤60 亦满足）
- Description 要点（yaml 原文）：Send a photo or document from a PICO headset to a nearby Mac, or send one back from the Mac companion; pick the receiving device and compare the four symbols on both screens; the recipient reviews file name and size in Inbox, then saves to `Downloads/GazeDrop` or declines.
- 全球渠道上架前需将详细描述扩写为与第 4.3 节中文等义的英文版本，并补齐英文截图/视频（平台要求非 CN 渠道至少英语资产）。

---

## 5. 素材清单

### 5.1 资产规格与现状总表

| 资产 | 平台规格（`[平台]`） | 数量 | 仓库现状（`[复核]`） | 采集/制作方式 |
|---|---|---|---|---|
| 商店基础图标 | 1024×1024 JPG/PNG；控制台 ≤2MB、1:1、最小宽 380px | 1 | `res/mipmap-xxxhdpi/ic_spatial_launcher.png` 1024²/约 53KB；自适应图标 XML 已配 | 由现有图标导出商店用 PNG/JPG；设计稿可在电脑制作，**图标本身不需真机录制**，但需在真机 Launcher/dock 目检 |
| Space Pro 分层图标 | `icon_bg.png`（必传）/`icon_fg2.png`（必传）/`icon_fg3.png`（可选），均 1024² PNG ≤4MB；背景内切圆内全不透明；前景边缘锐利、无半透明/阴影/高光；系统自动加光影 | 2–3 层 | `res/drawable/icon_3d_layer_0/1/2.png` + `icon_3d_sdf_0/1/2.png` 均 1024²，已通过 `icon.3d.list/icon.sdf.list` 接入 | 用预检脚本做像素合规复核后按平台命名导出；推荐用 Android Studio PICO > Tools > **App Identity Configurator** 导入多层、生成/校验 SDF 并预览 2D+3D 浮起效果 |
| 宽幅海报 | 2560×1440 16:9；审核页 ≤5MB；控制台表单 ≤2MB、最小宽 978px | 1 | `android/assets/banner-wide-2560x1440.png` 2560×1440/3.38MB | 压缩到 ≤2MB（保分辨率）；以真机舞台画面为底，文字最少、不做悬浮水印 |
| 方形海报 | 1024×1024；表单 ≤2MB、最小宽 978px | 1 | `android/assets/banner-square-1024x1024.png` 1024²/1.04MB | 直接可用，目检 |
| 详情截图 | 2560×1440 16:9；4–7 张不同内容；单张 ≤2MB（表单）/≤5MB（审核页）；最小宽 1680px | 4–7 | 无合规真机截图（现有 `docs/media/*headset*` 尺寸 2480×1520、1233×521 等不符；`web/.capture-out/` 为伴侣/Web 截图） | **必须真机录制/截屏**（见 5.2），导出 2560×1440 并压到 ≤2MB |
| 详情视频 | MP4 1080p/1440p 16:9；Store ≤3 个、单个 ≤100MB；Vibe Lab ≤3 个、≤500MB；封面 2560×1440 ≤5MB | 建议 1（最多 3） | `vibelab.yaml: videos: []`；无成片（`*.mp4` 被 gitignore） | **必须真机录制**（见 5.3），电脑伴侣画面可单独屏录后剪辑 |
| 审核附件 | 全量文案与美术资源（图片/文本/视频） | 1 包 | 文案草案在本文；素材待产出 | 提审时打包上传；附测试拓扑说明 |

素材通用红线（平台视觉建议）：主体居中偏上、突出；画质清晰，避免虚化/眩晕/处理痕迹；图片上不得有浮于画面的 LOGO、水印或文字（节日特例除外）；截图方向必须为 16:9 横版；所有图片在控制台表单口径下压到 ≤2MB 但保留 2560×1440 分辨率。

### 5.2 截图镜头清单（全部必须在真实 PICO Space Pro 或 PICO 4 Ultra 上截取，不得用设计稿/模拟器画面冒充）

建议产出 7 张，从中选 4–7 张提交（每张内容不同）：

| 编号 | 画面 | 建议镜头/操作 | 对应卖点/合规点 |
|---|---|---|---|
| S1 | 空间舞台主界面 | 真机进入 GazeDrop XR Full Space 舞台，同伴卡片列表可见（电脑/另一头显在线），手柄射线悬停一张卡片 | 核心发现与空间选择；真实空间面板质感 |
| S2 | 4 位配对符号核对 | 触发配对后截取头显上的 4 符号界面（符号与电脑/Web 伴侣屏幕一致的流程可在视频中表现） | 配对认证、防错连 |
| S3 | 系统权限弹窗 | 首次进入空间流程时的 PICO `SPATIAL_DATA` 系统授权弹窗（真实系统弹窗） | 按需索权、权限透明 |
| S4 | 眼动选择/名称降级（二选一或各一张） | 眼动注视高亮同伴的画面；或拒绝眼动后名称列表选择画面 | 可选眼动+拒绝降级路径 |
| S5 | 接收确认弹窗（核心画面） | 电脑向头显发送一个图片/文档后，头显弹出文件名/大小与"接受并保存/拒绝" | 同意优先（consent-first）、隐私控制 |
| S6 | 保存结果 | 接受后在头显文件管理器/下载目录看到 `Downloads/GazeDrop/` 中的文件，或应用内成功状态 | 保存位置明确 |
| S7 | 发送流程 | 通过系统分享菜单/SAF 选择器选择文件（保留真实系统选择器画面），随后发送状态界面 | 任意类型文件、系统选择器、发送状态 |
| S8（可选） | 文字摘录收件 | 接收一条 ≤4KiB 文字摘录并查看 | 文字互传 |

采集方式建议：优先用 PICO 系统截屏/录屏能力（PXRC R4003 要求截屏录屏不阻断应用）或 PICO 开发者工具抓取真机画面；若系统截屏分辨率不是 2560×1440，用真机原始帧按 16:9 导出，不得拉伸变形；截图后仅做压缩/裁切，不做合成造假。

### 5.3 视频分镜脚本（建议 60–90 秒，必须真机录制头显部分）

| 时间 | 镜头 | 录制方式 |
|---|---|---|
| 0:00–0:08 | 佩戴头显、启动 GazeDrop XR，进入空间舞台，展示空间面板与房间环境 | **真机录屏/真机拍摄**（PICO Space Pro） |
| 0:08–0:20 | 电脑端启动开源 `gazedropd`（可切电脑屏幕录制终端/网页伴侣），头显舞台出现电脑同伴卡片 | 头显部分真机；电脑部分可屏录剪辑 |
| 0:20–0:35 | 双方核对 4 位配对符号，配对成功 | 头显真机画面为主 |
| 0:35–0:55 | 电脑→头显发送一张照片：头显弹出接收确认 → 点击"接受并保存" → 打开 `Downloads/GazeDrop` 查看照片 | **必须真机录制**，完整保留同意动作 |
| 0:55–1:10 | 头显→电脑：从系统分享菜单选择文件发送，电脑网页伴侣/收件箱显示收到 | 头显真机 + 电脑屏录 |
| 1:10–1:25 | 手柄射线选择同伴（可选眼动镜头）、一条文字摘录传递；结尾定格 GazeDrop XR 图标与名称 | 真机录制 |

录制要求：MP4、1440p（或 1080p）、16:9、码率控制后单文件 ≤100MB（Store）；画面不得出现崩溃/卡顿/权限异常；视频中不出现未实现功能的字幕或特效；另导出 2560×1440 封面帧（≤5MB）。原始高码率素材按仓库约定放 GitHub Releases（仓库 `.gitignore` 忽略 `captures/` 与 `*.mp4/*.mov`），商店上传用压缩版。

### 5.4 素材制作待办

1. 用 App Identity Configurator 复核/重新生成分层图标 SDF 并真机预览（R1001）。
2. 压缩宽幅海报至 ≤2MB；核对两张海报与图标视觉统一。
3. 搭好双端测试环境（一台 Mac 跑 `gazedropd` + 至少一台 PICO Space Pro；如有第二台头显更佳），按 5.2/5.3 采集。
4. 截图/视频中的 UI 语言：若 CN 渠道前完成中文汉化（见 1.4），素材应使用中文界面重新采集；否则中文商店素材与英文界面的一致性需在工单/备注中说明。

---

## 6. 签名与打包

### 6.1 现状（审计+复核确认）

- `android/app/build.gradle.kts`：`compileSdk/minSdk/targetSdk = 35/32/35`，`versionCode=1`、`versionName="0.1.0"`，`abiFilters=["arm64-v8a"]`，Java/Kotlin target 11，`packaging.jniLibs.useLegacyPackaging = false`。
- release 块当前为 `isMinifyEnabled = false` 且 **`signingConfig = signingConfigs.getByName("debug")`**（`build.gradle.kts:31-38`）；仓库无 release keystore、无 `keystore.properties`；`.gitignore` 忽略 `*.jks/*.keystore` 但**未忽略 `keystore.properties`**。
- 已构建的 `android/app/build/outputs/apk/release/app-release.apk` 由 `~/.android/debug.keystore` 的 `CN=US, O=Android, CN=Android Debug` 证书签名，SHA-256 指纹 `98:b0:04:5e:58:36:87:0d:63:01:11:a2:90:63:2e:a4:ac:45:b9:b1:94:1e:27:e5:61:d8:69:8a:70:18:06:b5`，签名方案仅 v2。
- CI（`.github/workflows/ci.yml`）Android 任务只跑 `assembleDebug`，并校验 16KB ELF 对齐与 arm64-only。
- `android/vibelab.yaml` 声明发布命令 `./gradlew assembleRelease` → `app/build/outputs/apk/release/app-release.apk`；Vibe Lab 由平台统一签名。
- Gradle wrapper 为 8.13；AGP 8.13.2（版本目录），与 Vibe Lab Android Spatial 云打包要求（Gradle 8.13 / AGP 8.13.x / JDK 17 / targetSdk 35 或 36）吻合。

### 6.2 生成永久 Release Keystore（占位路径）

在仓库**之外**的保密目录生成（示例路径为占位，请替换为真实本机路径；不要放在 `gazedrop-xr` 仓库内）：

```bash
# 占位路径 <keystore-path>，例如 /Users/<your-username>/secrets/gazedrop-release.jks
mkdir -p /Users/<your-username>/secrets
keytool -genkeypair -v \
  -keystore /Users/<your-username>/secrets/gazedrop-release.jks \
  -alias gazedrop-release \
  -keyalg RSA -keysize 2048 \
  -validity 9125 \
  -storepass '<替换为强密码>' \
  -keypass '<替换为强密码>' \
  -dname 'CN=<operator-entity>, OU=Dev, O=<operator-entity>, L=<城市>, ST=<省份>, C=CN'
```

要点：

- `-validity 9125` 约 25 年（Android 官方建议 keystore 有效期 ≥25 年；PICO 文档指向 Android 签名文档）。
- 密码使用强密码并存入密码管理器；keystore 文件**至少两份离线备份**（如加密 U 盘/个人密码库附件）。证书一旦用于 Store 首版，所有后续更新必须用同一证书；丢失/泄露需换签名只能提交 PICO Freshdesk 工单处理。
- `CN/O` 主体填写与 PICO 组织认证、隐私政策主体完全一致的 `<operator-entity>`。
- 严禁把 keystore、密码、`keystore.properties` 提交到 GitHub（仓库为公开仓库）。

### 6.3 配置 Gradle 读取本地签名（含 Vibe Lab/CI 回退）

先把签名属性文件加入忽略（当前 `.gitignore` 没有该条目）：

```bash
echo "android/keystore.properties" >> /Users/ln/Developer/Personal/gazedrop-xr/.gitignore
```

创建 `/Users/ln/Developer/Personal/gazedrop-xr/android/keystore.properties`（不入库）：

```properties
storeFile=/Users/<your-username>/secrets/gazedrop-release.jks
storePassword=<强密码>
keyAlias=gazedrop-release
keyPassword=<强密码>
```

将 `android/app/build.gradle.kts` 顶部改为读取属性，并把 release 签名改为"有 keystore 用 release、缺失回退 debug"（保证 Vibe Lab 云打包与 CI 在无密钥环境仍可构建，且 Vibe Lab 平台统一签名不受影响）：

```kotlin
import java.util.Properties

// ... 现有 plugins {} 保持不变 ...

val keystoreProperties = Properties()
val keystorePropertiesFile = rootProject.file("keystore.properties")
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(keystorePropertiesFile.inputStream())
}

android {
    namespace = "dev.gazedrop.xr"
    compileSdk = 35
    // ... defaultConfig 保持不变 ...

    signingConfigs {
        create("release") {
            if (keystorePropertiesFile.exists()) {
                storeFile = file(keystoreProperties["storeFile"] as String)
                storePassword = keystoreProperties["storePassword"] as String
                keyAlias = keystoreProperties["keyAlias"] as String
                keyPassword = keystoreProperties["keyPassword"] as String
            }
            // minSdk 32 (Android 12)，v1 无需启用；显式启用 v2+v3 满足 Android 16 基线
            enableV1Signing = false
            enableV2Signing = true
            enableV3Signing = true
        }
    }

    buildTypes {
        debug {
            isMinifyEnabled = false
        }
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
            )
            signingConfig = if (keystorePropertiesFile.exists()) {
                signingConfigs.getByName("release")
            } else {
                signingConfigs.getByName("debug")
            }
        }
    }
    // ... packaging/compileOptions/buildFeatures 等保持不变 ...
}
```

> 注意：`storeFile` 使用绝对路径；若改用相对路径，`file()` 相对于 `android/app` 模块目录解析。改造后本地 `./gradlew assembleRelease` 产物应为新 release 证书；在没有 `keystore.properties` 的 Vibe Lab/CI 环境自动回退 debug 签名供平台重签。

### 6.4 构建 Release APK

```bash
cd /Users/ln/Developer/Personal/gazedrop-xr/android
./gradlew clean assembleRelease
# 产物：/Users/ln/Developer/Personal/gazedrop-xr/android/app/build/outputs/apk/release/app-release.apk
```

建议同时在 CI 增加"存在 keystore 时校验 release 签名方案"的可选作业；本地出包后先做 6.5/6.6 校验再上传。

### 6.5 签名校验（v2/v3 + 证书指纹）

```bash
# apksigner 位于 Android SDK build-tools，例如：
APKSIGNER="$ANDROID_HOME/build-tools/35.0.0/apksigner"
[ -x "$APKSIGNER" ] || APKSIGNER=$(command -v apksigner)

"$APKSIGNER" verify --verbose --print-certs \
  /Users/ln/Developer/Personal/gazedrop-xr/android/app/build/outputs/apk/release/app-release.apk
```

期望输出包含：

- `Verified using v2 scheme (APK Signature Scheme v2): true`
- `Verified using v3 scheme (APK Signature Scheme v3): true`
- 证书 SHA-256 为**新生成的 release 证书指纹**，不再是 `98:b0:04:...:06:b5`（Debug 证书）。

如需对已对齐的未签名包手动签名（一般 AGP 已自动完成）：

```bash
ZIPALIGN="$ANDROID_HOME/build-tools/35.0.0/zipalign"
"$ZIPALIGN" -P 16 -f 4 app-unsigned.apk app-aligned.apk
"$APKSIGNER" sign \
  --ks /Users/<your-username>/secrets/gazedrop-release.jks \
  --ks-key-alias gazedrop-release \
  --v1-signing-enabled false \
  --v2-signing-enabled true \
  --v3-signing-enabled true \
  app-aligned.apk
```

顺序：先 `zipalign` 后 `apksigner`（签名后不要重新对齐）。

### 6.6 16 KB 对齐与 ABI 校验命令

```bash
APK=/Users/ln/Developer/Personal/gazedrop-xr/android/app/build/outputs/apk/release/app-release.apk
BT="$ANDROID_HOME/build-tools/35.0.0"
READELF="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/darwin-x86_64/bin/llvm-readelf"
[ -x "$READELF" ] || READELF=llvm-readelf

# 1) ABI 唯一性：应只出现 lib/arm64-v8a/
unzip -l "$APK" | grep 'lib/'

# 2) 每个 arm64 .so 的所有 PT_LOAD 段对齐必须 >= 0x4000 (16384)
rm -rf /tmp/gazedrop-so-check && mkdir -p /tmp/gazedrop-so-check
unzip -o -q "$APK" 'lib/arm64-v8a/*.so' -d /tmp/gazedrop-so-check
for so in /tmp/gazedrop-so-check/lib/arm64-v8a/*.so; do
  echo "== $so"
  "$READELF" -Wl "$so" | grep -E 'LOAD'
done
# 人工/脚本确认每行 LOAD 的 Align 列 >= 0x4000（0x10000 等更大值合法）；
# 另注意 GNU_RELRO 段尾也应落在 16KB 边界，否则 16KB 页设备可能 SIGSEGV。

# 3) zip 对齐校验（PICO Vibe Lab 判据之一）
"$BT/zipalign" -c -P 16 -v 4 "$APK" >/dev/null && echo "zipalign -P 16 OK"
```

本应用当前唯一业务 native 库为 `lib/arm64-v8a/libandroidx.graphics.path.so`，且 CI 已有同款闸门；每次出包留存上述输出作为提审附件/自检记录。PICO Store 公开 PXRC 清单未列 16KB 强制项（未核），但按本仓 `preflight` 发布闸门与 Android 趋势主动满足。

### 6.7 版本号策略

- **首版**：`versionCode = 1`、`versionName = "0.1.0"`（与仓库 `gradle`、`vibelab.yaml` 版本线一致；`vibelab.yaml` 的 `V0.1.0` 仅为表单版本名写法）。若希望商店首版展示正式号，可在首次提审前改为 `versionCode = 1`、`versionName = "1.0.0"` 并打 git tag `v1.0.0`；**一旦某 versionCode 上传过，不可复用**。
- **后续更新**：每次提审（含 Store CN/Global、测试渠道）`versionCode` 严格 +1——PICO 要求高于该应用在所有渠道已存在的版本号；`versionName` 采用语义化 `MAJOR.MINOR.PATCH`（修复 `0.1.1`、功能 `0.2.0`、正式 `1.0.0`），并与 git tag 对应。
- 每次更新必须填写 Release Note（Store ≤8000 字符，与实际变更一致、不含链接/误导用语；Vibe Lab 版本说明 ≤1000 字符，且要求仓库 commit 或版本名至少一项变化）。
- 包名 `dev.gazedrop.xr` 与 release 证书永久不变；CN/Global 两个商店构建渠道共用同一包名与版本序列。
- 建议 CI 在打 tag 时校验 `versionName` 与 tag 一致，并把 `apksigner verify`、16KB 检查、ABI 检查作为 release 产物的必过步骤（当前 CI 仅 `assembleDebug`，需补 release 签名作业或本地人工闸门）。

### 6.8 平台签名与加固决策

- 上传 Store 后 PICO 会对所有应用做统一平台签名（"只用于平台应用分发标识"）；开发者上传侧 keystore 仍须保持一致以通过上传/更新校验。
- 若开启"应用加固"，平台解包→加固 `.so`→重打包会**变更应用签名**，且加固开关一旦开启不可更改；已自行加固的应用必须关闭该开关；加固约 +1–2MB 包体、+5MB 内存。本应用无自有业务 `.so`（仅 AndroidX 图形库）、无热更、无 OIDC/Entitlement/第三方签名指纹绑定服务（无 PICO 登录、无 IAP），**建议首版不开启加固**；如计划开启，先开工单确认加固重签名对平台服务/审核的影响（平台调研未核项 4）。
- Vibe Lab 通道由平台统一签名，与 Store 自有证书互不冲突；不要把 Store 的 keystore 或密码放进 Vibe Lab 提交的仓库。

---

## 7. 风险与待办

| 编号 | 优先级 | 风险/待办 | 事实依据 | 动作与闭环标准 |
|---|---|---|---|---|
| R1 | 阻断 | Release 包 debug 签名，无法通过 Store 上传/更新签名校验 | 审计实测 + `build.gradle.kts:37` | 按第 6 节生成永久 keystore、接入 `keystore.properties`（并加入 `.gitignore`）、v2+v3、`apksigner verify` 显示新证书；keystore 离线备份完成 |
| R2 | 阻断/关键未决 | 中国区提审对"软件版权/应用备案/游戏版号/特殊行业资质/安全评估报告"的必填条件不明；公开文档只有原则条款，控制台字段存在 | `[平台]` 控制台模块 6 字段核查 + 本地调研 | 提 PICO Freshdesk 工单或邮件 `pico-devcenter@bytedance.com` 取得**书面口径**（个人开发者+免费工具类）；同步注册 CN 账号与个人组织认证；建议尽早申请软件著作权（中国版权保护中心）；确认 App 备案是否由 PICO 平台统一办理。闭环标准：工单回复归档 + 控制台字段按答复准备 |
| R3 | 阻断 | 隐私政策/用户协议未托管、占位信息未填；CN 要求中文 URL 可访问、主体一致、写明存储地点；链接不可访问/缺中文/主体不一致是官方常见拒审点 | `[平台]`《应用信息审核标准》《编辑应用信息》 | 定稿第 3 节中英政策（填 `<contact-email>`/`<operator-entity>`/`<effective-date>`）；准备《用户协议》；选择 CN 可稳定访问的托管（自有域名+备案优先，或可靠静态托管并实测国内访问）；控制台两个隐私 URL 字段分别填中文/英文 |
| R4 | 高 | 局域网传输协议 v1 为明文 HTTP（X25519 仅用于配对认证、SHA-256 仅完整性，无载荷加密）；CN 隐私准则要求传输与存储加密或去标识化，审核/安全问询可能关注 | `[审计]` PROTOCOL/README 威胁模型；`LocalPeerReceiverServer` 等 | 政策中已如实披露信任模型并建议可信网络/隧道；提审备注主动说明"局域网配对+符号核对+完整性校验，无公网传输"；中期评估基于现有 X25519 会话派生载荷加密（**属未来功能，本版文案不得宣称已加密**） |
| R5 | 高 | 商店素材缺失且 PXRC 真机性能/系统项未验证 | 第 5 节现状；PXRC R3001–R3004/R4001 等 | 按第 5 节真机采集 4–7 截图+1 视频；完成 72FPS、Space Pro 60 分钟热/电、45 分钟稳定性、冷启动、Home/透视/重置视角等走查并留记录 |
| R6 | 高 | minSdk 32 与设备矩阵口径冲突：勾选 PICO 4/Neo3 要求 minSdk 29；PICO Space Pro 未出现在上传页设备列表（R1001 却要求其分层图标） | `[平台]`《上传版本》+ `[复核]` gradle | 建应用时核对控制台设备选项；决定首版设备范围；若覆盖老机型则降 minSdk 29 并回归；Space Pro 选项与 minSdk 矩阵开工单确认 |
| R7 | 中 | 应用内简体中文缺失（`values-zh-rCN/strings.xml` 仅 app_name，UI 为硬编码英文），与 CN 商店中文元数据/语言一致性要求存在拒审风险 | `[复核]` | 盘点 Compose 文案并补简中资源（核心流程全覆盖），或调整首版渠道/元数据语言策略；中文素材用中文界面重采 |
| R8 | 中 | 特性声明与实现需对齐：`vibelab.yaml` 勾选 `hand_tracking`/`mixed_reality`，但 Manifest 无 HAND_TRACKING、审计未见手势 API；MR 安全检查项可能适用 | `[审计][复核]` | 逐项核对控制台特性勾选与实际代码；不用的特性取消勾选；若保留 MR/手势则补权限、实现与 H/M/M2 系列真机自检及安全模式配置 |
| R9 | 中 | 开源许可与第三方合规：项目 MIT，但 PICO Spatial SDK 6.3.4 为专有且仓库未附其许可文本；Android 包内仅附 Feather MIT notice，缺 AndroidX/Kotlin/OkHttp(Apache-2.0) 等声明页；Web 端 `@webspatial/*` 未被源码引用但 stale `dist` 含其引导 | `[审计]` 第 5 节 | 核对 PICO SDK/开发者协议对分发与署名的要求；在应用内"开源许可"页或 `assets/notices/` 补齐全部随包组件许可（Apache-2.0 需含 NOTICE）；发布桌面前重建 `web/dist` 或移除未用依赖；JUnit EPL 仅测试不随包，无需在商店声明但保留依赖许可记录。MIT/Apache/BSD/ISC 之间无许可证冲突，履行署名义务即可 |
| R10 | 中 | 审核测试可达性：审核员可能只有单台设备，核心功能依赖同伴 | `[审计]` 架构 | 审核备注写清两种测试拓扑与步骤（双头显互传 / 头显+Mac `gazedropd`，附 GitHub 仓库与启动命令、4 位符号核对方法）；审核附件含完整文案与素材；无账号故不提供测试账号，在备注说明 |
| R11 | 低 | Vibe Lab 表单 AI IDE/AI 模型字段必填且面向用户展示；素材/字段口径与 Store 不同 | `[平台]`《Vibe Lab 提交要求》+ `vibelab.yaml` | 提交时如实填写（yaml 现填 Antigravity / gemini-4-neon-xhigh，需与实际一致）；准备 ≤1000 字中文简介、≤10 个标签；提交用完整 40 位 commit |
| R12 | 低 | 隐私政策覆盖了桌面端可选云 VLM 扫描路径（OpenAI/Google/火山方舟），但该路径不在头显 UI 可达；若未来在头显启用扫描，数据流向与同意机制需重新评估 | `[审计]` scan/analyzer + Android 无调用方 | 保持头显 UI 不接入该能力直至完成专项隐私评估；若启用，需在功能前单独同意、提供本地优先选项，并按 CN/Global 分别评估后端可达性与合规 |
| R13 | 信息 | 中国区 IAP/DLC 口径公开文档冲突（审核标准页称暂不支持，IAP 文档/落地页宣传能力）；本应用首版免费无 IAP，不受影响 | `[平台]` 未核项 3 | 未来商业化前开工单确认个人/工具类 IAP 开放范围；付费必须走 PICO IAP+Entitlement（P2001），禁止自有解锁机制 |
| R14 | 信息 | 平台加固/重签名对签名指纹绑定服务的影响未核；本应用当前无此类绑定，风险低 | `[平台]` 未核项 4 | 首版不加固（见 6.8）；如改主意先工单确认 |
| R15 | 信息 | 结算门槛/个税明细、Early Access 付费能力、一手拒审经验等未核项与首版免费发布无关 | `[平台]` 未核项汇总 | 商业化或走 Early Access 前再闭环 |

### 7.1 建议执行顺序（本周可启动）

1. 当天：提交 PICO 工单（R2/R6/R14 合并提问）；注册/登录 CN 开发者账号并启动个人组织认证。
2. 1–2 天：生成 release keystore 并完成 Gradle 改造与签名/对齐校验（R1，第 6 节）；定稿隐私政策与用户协议、选定托管（R3）。
3. 3–5 天：补简中 UI（R7）；搭真机测试环境，按第 5 节采集截图/视频并跑 PXRC 性能与系统项（R5/R8）；完成图标像素复核与海报压缩。
4. 提审前：按第 1 节核对表逐项打勾；准备审核备注与测试拓扑说明；先可走测试渠道加内部测试用户，再提交 Store 正式审核，预约周四 10:00 发布窗口。
5. 备选：若 Store 材料/资质周期长，可先用 Vibe Lab（GitHub commit + 平台签名）做中国区创意验证，但 Store 正式包仍按本文自有签名路径准备。

---

## 附：事实来源与边界

- 平台要求：2026-12-04 从 `developer-cn.picoxr.com` / `developer.picoxr.com` 官方文档现行页面提取的核查清单（含 PXRC 编号、素材/文案规格、隐私与分级要求、签名/16KB/设备矩阵、Vibe Lab 口径、提交流程），以及工信部 App 备案通知、NPPA 审批事项、Android 签名与 16KB 官方文档。
- 应用事实：对 `/Users/ln/Developer/Personal/gazedrop-xr` HEAD `2693df6` 的只读审计（Manifest、Gradle、Kotlin 网络/空间/状态代码、Go daemon、Web、依赖与许可证、构建产物签名），以及编写本文时对 `AndroidManifest.xml`、`build.gradle.kts`、`res/` 图标与字符串、`android/assets/`、`vibelab.yaml`、`.gitignore`、`gradle-wrapper.properties`、`docs/media/`、`web/.capture-out/` 的直接复核。
- 本文不包含任何未经上述来源证实的功能或数据行为；标注"待定/未核"的事项不得以本文草案视为已满足平台要求。
