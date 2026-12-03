# NetSight MR — PICO 上架合规与发布文档

- 文档日期：2026-12-04
- 适用产品：NetSight MR（Android 头显应用 `dev.netsight.mr` + 桌面桥接 `netdeck-bridge` + 可选 Web 客户端）
- 代码基线：`/Users/ln/Developer/Personal/netsight-mr`，Git 提交 `c0b3339`（工作树干净），公开仓库 `https://github.com/Boulea7/netsight-mr`
- 事实来源（仅使用以下两份审计材料，未补充任何未核实能力）：
  1. 《PICO 官方发布要求核查清单（中国区 + 全球，2026-12-04 现行）》——官方文档逐页抓取核实，下文以 `[平台]` 标注并引用 PXRC 编号或文档名；
  2. 《NetSight MR Read-only Audit》——对仓库 Manifest、Gradle、源码、构建产物、网络端点、存储、SDK/许可、签名的只读审计。
- 状态标记：**✅** 已满足或已由审计核实；**❌** 缺口或发布阻断；**待定** 需账号/控制台/工单/真机或运营主体决策后闭环。
- 本文档只产出合规文本与操作步骤；除本文件外未改动仓库任何代码或配置。

---

## 1. 上架前核对表

### 1.1 账号、主体与协议

| 状态 | 核对项 | 平台要求（引用） | NetSight 现状与动作 |
|---|---|---|---|
| 待定 | PICO 开发者账号双区注册 | 中国区 `developer-cn.picoxr.com`（手机号注册，主体海南创见未来科技有限公司）与全球 `developer.picoxr.com`（邮箱注册，主体 Pico Immersive Pte. Ltd.）分别注册，第一步选区域，商店分区/结算/内容标准随之确定 `[平台] 注册开发者帐号(CN)/Create a developer account(Global)` | 审计未包含 PICO 账号状态。需先确认是否已有 CN/Global 账号；建议双区都注册，首发至少完成 CN（Vibe Lab/正式商店）与 Global（IARC）两条线 |
| 待定 | 创建组织并完成主体资质认证 | 注册后必须创建 Organization 并认证（约 1 个工作日）；中国区个人凭身份证即可、无需对公验证；企业需统一社会信用代码/营业执照+对公验证；认证后开发者类型/姓名/企业全称/资质编号锁定不可改 `[平台] 管理组织` | 需确定上架主体：个人（GitHub 身份 `Boulea7`、仓库 MIT 版权行 `Copyright (c) 2026 NetSight MR Contributors`）还是公司。**隐私政策运营主体必须与该认证主体一致**（见第 3、7 节） |
| 待定 | 签署分发协议 | CN 个人自 2025-04 起可全流程自助并分发付费内容，个人付费时在线签《付费应用分发协议》；企业须在"电子牵"签《PICO 开发者产品分发协议》；Global 适用《Pico App Developer Terms》（2024-12-12 版，新加坡法/SIAC 仲裁）`[平台] 应用分发概览/签署分发协议/Terms` | 本应用无支付/IAP 代码（审计第 3、6 节无支付端点、无 PICO IAP 依赖），按**免费应用**准备；仍需签署免费分发所需协议 |
| ✅ | 付费校验与 IAP 强制项 | 付费应用必须开启 Entitlement Check；应用内解锁必须走 PICO IAP，不得用许可证密钥/外部链接/二维码/短信等自有机制（PXRC P2001 强制）`[平台] 发布正式应用/PXRC P2001/IAP 简介` | 当前不收费、无内购，P2001 不触发。**约束**：未来若收费或卖 DLC，必须接入 PICO IAP 并开启 Entitlement；中国区 IAP/DLC 对个人与游戏类目的当前开放口径存在文档冲突（审核标准页仍写"中国大陆暂不支持 IAP、DLC"），上线前需工单确认 |
| 待定 | 收款信息 | CN 个人填抖音 UID（抖音钱包+实名银行卡），PICO 代扣个税；CN 企业对公+CNAPS+发票；海外银行电汇、预提 10% 新加坡预提税 `[平台] Complete payment information` | 免费应用可不填；若未来付费再办 |

### 1.2 安装包硬性技术要求

| 状态 | 核对项 | 平台要求（引用） | NetSight 现状与动作 |
|---|---|---|---|
| ✅ | 仅 64 位 `arm64-v8a` | PXRC R1002 强制；2025-07-01 起首次提交须 64 位，2025-10-20 起首次提交与更新均须 64 位；`abiFilters` 仅 `arm64-v8a`；Vibe Lab 不支持多架构 `[平台] PXRC R1002/上传版本/Vibe Lab 提交要求` | `android/app/build.gradle.kts:20` `abiFilters.add("arm64-v8a")`；审计确认 release APK 仅含 `lib/arm64-v8a/libandroidx.graphics.path.so` |
| ✅ | 包名合规且跨版本一致 | applicationId 跨版本、跨渠道完全一致；禁止模板/厂商保留前缀：`com.epicgames.*`、`com.unity.*`、`com.UnityTechnologies.*`、`com.DefaultCompany.*`、`com.test.*`、`com.vr.*`、`com.xr.*` 等 `[平台] 上传版本-重要提示/应用信息审核标准` | `applicationId = namespace = "dev.netsight.mr"`（build.gradle.kts:9,13），不在黑名单；包名是打包字段而非文件名 |
| ✅ | 单 Application module | Vibe Lab 要求工程内仅一个 Application module、根目录 release 构建产出唯一一个 release APK `[平台] Vibe Lab 提交要求` | `settings.gradle.kts` 仅 `:app` 单模块；构建命令 `./gradlew assembleRelease`，产物 `app/build/outputs/apk/release/app-release.apk`（与 `android/vibelab.yaml` 一致） |
| ✅ | SDK/API 等级 | `targetSdkVersion >= 23`（PXRC R5002 强制）；Vibe Lab Android Spatial 要求 compileSdk/targetSdk 为 35 或 36、minSdk ≤35、AGP 8.13.x、Gradle wrapper 8.13、云端 JDK 17（Java/Kotlin target ≤17）`[平台] PXRC R5002/Vibe Lab 提交要求` | `minSdk = 32`、`targetSdk = 35`、`compileSdk = 35`（build.gradle.kts:10,14-15）；AGP 8.13.2、Kotlin 2.1.20、Java/Kotlin target 11（≤17）；CI 用 JDK 21 运行、字节码目标 11，满足云打包 JDK 17 口径 |
| 待定 | minSdk 与勾选设备矩阵匹配 | 上传版本页：消费者商店勾选含 **PICO 4 或 PICO Neo3 → `minSdkVersion=29`**；仅选 **PICO 4 Ultra → `minSdkVersion <= 34`**；企业商店对应 PICO 4E/Neo3 Pro/Neo3 Eye 为 29、仅 PICO 4 Ultra E 为 ≤34 `[平台] 上传版本` | 当前 minSdk 32：满足"仅 PICO 4 Ultra（≤34）"路径；若要勾选 PICO 4/Neo3，需在控制台实测表单是否要求 minSdk=29/≤29，或把 minSdk 降到 29 并回归 PICO Spatial SDK 6.3.4、`security-crypto 1.1.0-alpha06` 在 API 29 的行为。**首发设备范围需先决策** |
| 待定 | PICO Space Pro 设备条目与分层图标 | 上传页"支持设备"今日仅列 PICO 4 Ultra/4 Pro/4/Neo3，未列 PICO Space Pro（文档滞后）；但 PXRC R1001 与图标规范明确"支持 PICO Space Pro 的应用满足分层图标设计"，商店详情页已把 Space Pro 列入 Supported Platforms `[平台] PXRC R1001/应用图标与分层设计/上传版本` | 仓库打包资产仅 `android/assets/` 启动图/banner PNG 与 res 图标（审计第 6 节），**未见 `icon_bg.png/icon_fg2.png/icon_fg3.png` 分层资源或 SDF**。若首发勾选/宣称支持 Space Pro，分层图标为强制项（见第 5 节），当前 ❌ 缺口 |
| ✅ | 16 KB 页对齐 | PICO Vibe Lab 判据：APK 内每个 `arm64-v8a` `.so` 的所有 ELF `PT_LOAD` 段对齐 ≥ `0x4000`，并跑 `zipalign -c -P 16 -v 4`；现役设备实测 PAGE_SIZE=4096，`page_size_policy: warn` 下不足仅警告；Android 官方要求 NDK r28+/AGP 8.5.1+ 默认对齐或加 `-Wl,-z,max-page-size=16384`；Google Play 2027-02-01 起 targetSdk 35+ 64 位应用强制 `[平台] Vibe Lab 硬性规则 6/Android 16 KB page sizes`；PICO Store PXRC 未列 16KB 强制项 | 仓库 `Makefile` 的 `build-android` 已对 debug/release APK 执行 `zipalign -c -P 16 4`（Makefile:47-51），CI 有对齐闸门；`useLegacyPackaging=false`（so 不压缩）；唯一 native 库为 AndroidX `libandroidx.graphics.path.so`。**动作**：换 release 签名后按第 6 节命令复跑 ELF LOAD 对齐与 zipalign 留证 |
| ❌ | Release 签名身份（头号阻断） | 所有开发者必须对 release 版本数字签名；Unity/Unreal 出包前须指定自建 keystore；签名证书跨版本永久一致，换签须工单；keystore 建议有效期 ≥25 年、强密码、离线备份 `[平台] 关于应用签名/Android app signing` | 审计实测：`android/app/build.gradle.kts:37-39` release 块显式 `signingConfig = signingConfigs.getByName("debug")`；已构建的 `app-release.apk` 与 GitHub Release v0.2.0 APK 均为 Android debug 证书 V2 签名（`CN=US, O=Android, CN=Android Debug`，SHA-256 `98b0045e5836870d630111a290632ea4ac45b9b1941e27e561d8698a701806b5`，匹配 `~/.android/debug.keystore`）；仓库无任何 `.jks/.keystore/keystore.properties`。**必须按第 6 节建立专属 release keystore** |
| 待定 | 签名方案 v2/v3 | PICO 签名文档未点名 v2/v3，只要求数字签名与证书一致并链接 Android/apksigner；Android 官方建议 v1→v2→v3 全签；PICO OS 6 真机为 Android 16 基线 `[平台] 关于应用签名/Android APK 签名方案/apksigner` | 现产物仅验证到 V2；minSdk 32（≥29）可不开 v1。需在 release 配置显式启用 v2+v3 并用 `apksigner verify --verbose` 留证（命令见第 6 节）。PICO 是否强制 v2/v3：**未核**，按 Android 16 基线主动满足 |
| ✅ | 禁止 `android:sharedUserId` | PICO 上架前检查 Manifest，发现 `android:sharedUserId` 提示数据泄露风险，建议 ContentProvider 等 IPC `[平台] 关于应用签名-安全建议` | 唯一源码 Manifest（`android/app/src/main/AndroidManifest.xml`）无 `sharedUserId`；审计全量 Manifest/合并 APK 核对 |
| ✅ | 包体/资源规模 | 审核标准页：APK ≤4GB、资源单文件 ≤4GB 且 ≤10 个；上传入口：APK ≤3GB、1 个 OBB ≤4GB、资源区文件总数 ≤30（两处口径差异，实操按 APK ≤3GB、资源分批）`[平台] 应用信息审核标准/上传版本` | 应用无模型/大资源（无 `.tflite/.onnx/.pt/.bundle/.glb/.ktx/.usdz`），仅图标/启动图 PNG 与一个 AndroidX native 库；体积远低于上限。上传前以实际 APK 字节数复核 |
| ✅ | 安全与代码合规 | 不得含病毒木马/暗中监控/窃取数据/改其他应用数据；不得调用非公开 API；第三方 SDK 不得含热修复/可执行代码加载；不得频繁静默联网；不得未经授权强制启动蓝牙/摄像头 `[平台] 应用信息审核标准-应用安全` | 审计负向 grep：无 analytics/crash/SDK 遥测（Sentry/Firebase/PostHog/Mixpanel 均无）；无热修复框架；运行时无作者云端点；摄像头检测器为显式 no-op 空实现（`SpatialTrackingController.kt:54-65`） |
| ✅ | 不依赖其他厂商服务 | PXRC R9002 强制：不得依赖 Firebase、Cloud Messaging、OneSignal 等导致中断型逻辑；CN 账号/配套端须大陆可访问（R9001/R9004）；CN 游戏服务器须在大陆、CN 用户数据不得与海外互通（R10002）`[平台] PXRC R9002/R10002` | 无 FCM/Firebase/OneSignal；网络只连用户自配 bridge 与用户局域网设备；无自有服务器，不存在 CN/海外数据互通。审核备注需写明该架构 |
| ✅ | 非套壳/非聚合/非换皮 | 不得简单打包网站/套模板/内容聚合/罗列链接/广告推广；不得单一图片/页面；不得多换皮；不得提审隐藏违规或上架热更；不得做应用商店/游戏中心；不得强制捆绑下载 `[平台] 应用信息审核标准-基本内容要求` | 原生 Kotlin + PICO Spatial SDK 应用（单 Activity + 运行时 Spatial DSL 窗口/MR 舞台）+ Go bridge + React Web 客户端，功能真实且有 CI/测试与开源仓库；跨应用跳转 GazeDrop 为可选联动而非捆绑 |

### 1.3 权限与隐私合规

| 状态 | 核对项 | 平台要求（引用） | NetSight 现状与动作 |
|---|---|---|---|
| ✅ | 最小权限、不申请头显不支持的权限 | PXRC R5001 强制：按需要申请最小安卓权限；PICO 明确列举可申请权限为存储空间、位置、麦克风、电话、通讯录、相机；使用对应功能时才弹窗 `[平台] PXRC R5001` | 源码 Manifest 仅声明 `android.permission.INTERNET`；合并产物新增 `ACCESS_NETWORK_STATE`（media3 AAR）与 AndroidX 内部 `dev.netsight.mr.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；**未声明** CAMERA/RECORD_AUDIO/定位/通讯录/存储/蓝牙/前台服务/通知/QUERY_ALL_PACKAGES；无任何 `requestPermissions` 运行时申请代码 |
| 待定 | PICO 运行时传感器权限（手追/眼动） | `com.picovr.permission.HAND_TRACKING`、`com.picovr.permission.EYE_TRACKING`、`com.picovr.permission.SPATIAL_DATA` 为 PICO 运行时权限，须动态申请、用户授权后才可读；手追/眼动/空间网格仅 Full Space；未捏合确认前注视不应触发交互 `[平台] 眼动追踪/Hand Tracking/Spatial Mesh 文档` | 眼/手/头/控制器数据经 PICO Spatial SDK providers 读取并以 `runCatching` 保护（`SpatialTrackingController.kt:355-358`），用于射线与 1.5 秒 Hold-to-Breach 门；审计未发现应用自身的权限申请代码，**需真机确认**：Spatial SDK 是否内部完成授权弹窗、Manifest 是否需显式声明 `com.picovr.permission.HAND_TRACKING/EYE_TRACKING`。本应用不使用空间网格/场景理解，预计不需要 `SPATIAL_DATA` |
| ❌ | 隐私政策文本与托管 | 上线必须提供隐私政策，链接始终可访问、与应用信息一致、**必须说明数据存储地点**、**政策主体与应用运营主体一致**、展示在商店详情页；控制台分两个 URL 字段：CN 渠道填中文政策 URL、非 CN 渠道填英文政策 URL；用户协议 URL 必填 `[平台] 应用信息审核标准-隐私政策/编辑应用信息-隐私政策` | 本文第 3 节提供中英双版草案；**待办**：确定运营主体与 `<contact-email>`、`<effective-date>`，托管为稳定可访问 URL（CN 链接需大陆可稳定访问），并另备用户协议（可基于 MIT 开源许可 + 本地工具免责说明起草） |
| ✅ | CN 隐私内容清单覆盖 | CN 准则要求政策含：处理目的方式范围、敏感权限逐项说明、第三方共享/SDK 清单、查询更正删除与撤回授权途径、个性化推荐说明与关闭、账号注销方法、投诉举报渠道、敏感信息单独同意；法律依据覆盖 PIPL/数安法/网安法/认定方法/儿童规定/App 规定 `[平台] 中国大陆内容准则-用户隐私与数据保护` | 第 3 节中文草案按 8 项清单逐条覆盖；本应用无个性化推荐、无账号体系、无 UGC，均如实写明 |
| ✅ | 全球隐私底线 | 非 CN 准则要求列明范围/目的/方法/存储位置/数据主体权利行使方式；实体一致；可随时免费撤回同意；最小化；**"从 XR SDK 收集的数据不得用于营销、广告或用户画像"**；未成年人数据合规披露 `[平台] 非中国大陆内容准则-用户隐私` | 第 3 节 English full text 已含同等内容与 XR SDK 数据禁营销/广告/画像声明；架构上眼手数据不出设备、无广告/分析 SDK |
| ✅ | 行为红线 | 后台/静默不得采集；不得收集未声明信息或调用未声明权限；未用功能前不得提前索权；传输存储加密或去标识化；下架须告知并停止处理、删除/匿名化；OAID 限制 `[平台] 中国大陆内容准则` | 无后台采集（无前台服务/后台任务）；无 OAID/广告标识符；头显凭据 EncryptedSharedPreferences（AES256-GCM）、`allowBackup="false"`；bridge 状态目录 0700/文件 0600 原子写；网络默认拒绝明文、仅 loopback 允许 cleartext（`network_security_config.xml`） |
| 待定 | UGC / 内容检测 / 实名防沉迷 | 游戏类上架前须接入实名认证+防沉迷；含昵称/简介/评论/上传文本图片等 UGC 须有过滤、记录、举报响应、封号能力并接入内容检测；非儿童类应用名称/介绍/图标不得含"适合幼儿/儿童"；游戏不得含广告 `[平台] 中国大陆内容准则` | NetSight MR 为工具类、非游戏；无账号、无公开 UGC/社交；锚点标签、设备名等仅存于用户自有头显与 bridge，不向其他用户发布。**若后续加入任何共享文本/图片/社区功能，本项立即变为强制阻断**；当前文案不得出现儿童向暗示 |

### 1.4 素材、文案、分级与发布流程

| 状态 | 核对项 | 平台要求（引用） | NetSight 现状与动作 |
|---|---|---|---|
| ❌ | 图标与分层图标 | 基础图标 1 张 1024×1024（JPG/PNG）；控制台表单要求 ≤2MB、1:1、最小宽 380px、推荐 JPEG；支持 Space Pro 须 2–3 层 1024² PNG：`icon_bg.png`（必传，切圆内无任何透明/半透明）、`icon_fg2.png`（必传，边缘锐利、无半透明阴影/倒影/高光）、`icon_fg3.png`（可选）；禁止手绘阴影高光，系统自动生成；用 App Identity Configurator 生成 SDF `[平台] 应用信息审核标准/编辑应用信息/应用图标与分层设计/manage-app-icon` | 现有 `android/assets/` 启动/banner PNG 与 res 图标需按规格重制；分层三件套与 SDF 未制作（详见第 5 节） |
| ❌ | 海报与详情截图/视频 | 宽幅海报 1 张 2560×1440 16:9（表单 ≤2MB、最小宽 978px；审核页 ≤5MB）；方形海报 1 张 1024×1024（≤2MB）；详情截图 4–7 张、2560×1440 16:9、≤2MB（审核页 ≤5MB、最小宽 1680）；详情视频 ≤3 个 MP4 1080p/1440p、单个 ≤100MB、封面 2560×1440 ≤5MB `[平台] 应用信息审核标准/编辑应用信息` | 素材未制作；第 5 节给出镜头清单，MR 画面必须真机录制/截图 |
| ✅ | 文案长度与语言 | 应用名称 ≤50 字符且不得含价格诱导词/不得重名；一句话简介 ≤60 字符（Vibe ≤80）；更新日志 ≤8000 字符；CN 渠道至少简中资产，发布中国大陆/日本/韩国须至少中/日/韩资产；控制台支持 16 语言；应用内语言须与元数据一致 `[平台] 编辑应用信息/应用信息审核标准` | 第 4 节提供符合长度的中文标题/卖点/描述草案与英文要点；**待真机核实应用内简中翻译完整性与默认语言跟随系统（R9007）** |
| 待定 | 年龄分级 | CN 无需问卷，PICO 按内容给 8+/12+/16+（8+ 禁止与陌生人自由文字/语音/图片交流）；非 CN 所有应用必须走 IARC 问卷（免费），内容更新影响分级须重填，虚假回答可致移除/封停 `[平台] 编辑应用信息-应用分级/应用信息审核标准-应用分级` | 本应用无暴力/色情/恐怖/社交/UGC，建议 CN 预期 **8+**、Global IARC 如实填写预期最低档；最终以 PICO 评定与 IARC 证书为准 |
| 待定 | 真机质量指标（PXRC） | 游戏/交互应用稳定 ≥72 FPS（媒体类 ≥60、Early Access ≥60；AppSW 渲染取目标一半，R3001）；满电连续运行 Neo3/PICO 4 系列 45 分钟、Space Pro 60 分钟不触发低电/过热（R3002）；45 分钟无崩溃/卡死/花屏（R3003）；冷启动 5 秒内出 VR/Loading、10 秒内进主菜单（R3004）；Home 暂停保进度 R4001、摘头显 R4002、截屏录屏不阻断 R4003、双击右面板快速透视 R4005、长按 Home 重置视角 R4006、菜单键 R7001；手柄/手势流畅切换 H1001；MR 安全防护 M2001–M2003 `[平台] PXRC 全量清单/PXRC 指南` | 审计只有静态与构建证据，**无真机性能/稳定性数据**。需在 PICO 4 Ultra / Space Pro（OS 6）真机完成帧率、热、冷启动、系统键与 45 分钟稳定性测试并留记录 |
| 待定 | 审核测试环境与备注 | 需登录/资产的应用须提供空白账号 1 个（成年实名、未建角色）+ 高级账号 1 个；审核备注写清特殊设置与主要测试案例；审核附件尽量提供全量文案与美术资源 `[平台] 发布正式应用` | NetSight 无 PICO 账号，但**核心功能依赖审核员无法自行搭建的电脑端 bridge + 反向隧道 + 局域网设备**。必须在审核备注/附件中给出：bridge 获取与运行命令、`adb reverse tcp:9477 tcp:9477`（或 `ssh -N -R 9477:127.0.0.1:9477`）、配对码获取方式、可用的测试 RTSP/HLS 源或 Home Assistant 演示实例、主要测试路径；否则极易因"功能不可用/崩溃"被拒 |
| 待定 | 提交流程与发布窗口 | 十步流程；审核 5–7 工作日，工单 1–3 工作日；每版本都审核；提交后须等该版本通过才能建下一正式版本；频繁撤回降低优先级；PICO 商店每周四（UTC+8）批量发布；CN 消费者商店首次发布只能选某个周四 10:00；企业商店首次只能尽快发布 `[平台] 应用分发概览/发布正式应用` | 纳入排期：材料齐备后预留 5–7 工作日审核 + 周四窗口；首次 CN 发布选周四 10:00 或"审核通过后尽快发布"（按渠道） |
| 待定 | 通道选择 | 正式商店（CN+Global，自有签名 APK + PICO 平台统一签名）；Store 内 Early Access 标签（旧 PICO Lab 已并入，门槛 60FPS）；测试渠道 Alpha/Beta/RC 每渠道 ≤300 用户、区域隔离、CN 开发者只能邀 CN 用户；Vibe Lab 仅中国大陆（GitHub 仓库+完整 40 位 Commit ID、平台云打包、平台统一签名、不接受 APK、约 24 小时可见）；Web App 通道（URL 人工审核）`[平台] 分发全景各页/Vibe Lab 指南/测试渠道` | 建议路径：**先测试渠道（≤300 人）真机验证 → 正式商店双区提审**；CN 可并行评估 Vibe Lab 创意验证，但 Vibe Lab 平台签名与正式商店自有 keystore 的应用记录/签名链关系须先工单确认（见第 7 节）；Web 客户端本期不作为主通道 |

### 1.5 中国区资质专项（唯一关键未决项）

| 状态 | 核对项 | 平台/监管要求（引用） | NetSight 动作 |
|---|---|---|---|
| 待定 | 控制台"模块 6：政策合规"字段 | 现行提审表单含：**隐私政策链接、软件版权、应用备案、游戏版号、IARC 内容分级、特殊行业资质、应用安全评估报告**；字段是否必填/适用类目公开文档未说明 `[平台] 编辑应用信息（控制台文案字典）`；PICO 内容准则仅原则要求"按政策法规办理对应资质证书" `[平台] 中国大陆内容准则-应用资质` | 提工单（控制台我的工单 / `picodevsupport.freshdesk.com`）或邮件 `pico-devcenter@bytedance.com`，取得 NetSight（工具类、个人/开源、免费）所需材料的**书面口径** |
| 待定 | 软件著作权 | 中国版权保护中心登记（`register.ccopyright.com.cn`），是多数应用市场资质材料基础；PICO 表单有"软件版权"字段；PICO 是否强制上传未核 | 建议以确定的上架主体尽早申请软著（代码基线 c0b3339 可作材料），不阻塞隐私/素材准备 |
| 待定 | App/ICP 备案 | 工信部 2023-08《关于开展移动互联网应用程序备案工作的通知》：从事互联网信息服务的 App 须完成备案（通过分发平台/接入服务商办理）；若应用自带网站/后端域名在大陆提供服务，隐私政策链接域名应完成备案 `[平台] 工信部通知/中国政府网版本` | 本应用无自有后端；隐私政策为静态页面，建议托管在大陆可稳定访问、已备案的域名/对象存储+CDN；提审时按 PICO 指引办理 App 备案 |
| 待定 | 游戏版号 | 国产网络游戏审批主体须为企业，需网文证/ICP/EDI 并与持网络出版服务许可证出版单位合作；自然人/个体工商户无法直接申请；周期行业口径约 6–10 个月 `[平台] NPPA 审批事项/结果查询` | NetSight MR 定位**工具/应用而非游戏**（无玩法、无关卡、无虚拟货币、无游戏内广告），版号预计不适用；但须以 PICO 书面口径为准，避免按游戏类目误报 |

---

## 2. 权限说明（逐项：用途 / 触发时机 / 拒绝后降级）

> 总原则对应 PXRC R5001：只申请与功能直接相关的最小权限，不在使用功能前提前索权。NetSight MR 头显 APK **没有任何 Android 运行时权限弹窗代码**；下表区分"Manifest 声明权限""库合并权限""PICO 系统中介的传感器能力"和"明确不申请的权限"。

### 2.1 Android 声明/合并权限

| 权限 / 能力 | 来源 | 用途（审计事实） | 触发时机 | 拒绝 / 不可用后的降级 |
|---|---|---|---|---|
| `android.permission.INTERNET` | 源码 Manifest 第 3 行显式声明（唯一源码权限） | 全部网络 I/O：OkHttp REST + WebSocket 连接用户配对的 bridge（默认 `http://127.0.0.1:9477`，`NetDeckBridgeClient.kt:557`）；`NsdManager` mDNS 局域网雷达（`LanRadarDiscovery.kt`）；Media3 RTSP/HLS（`HardwareVideoPlayer.kt`）；MJPEG 帧解码（`MjpegFrameDecoder.kt`） | 应用运行期间的网络功能；属 Android 普通权限，安装时授予，无运行时弹窗 | 该权限无法由用户运行时撤销；若设备无网络或 bridge 不可达：连接状态显示错误、设备列表/视频/遥测不可用；已保存的空间锚点与本地偏好仍可查看，应用与 MR 界面正常启动不崩溃 |
| `android.permission.ACCESS_NETWORK_STATE` | `androidx.media3:media3-common/media3-exoplayer:1.5.1` AAR Manifest 合并进入 APK | ExoPlayer 感知网络状态，用于 RTSP/HLS 播放策略 | 打开视频流时由 Media3 使用；普通权限，安装时自动授予 | 播放器按默认网络策略尝试连接，不影响其他功能 |
| `dev.netsight.mr.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | AndroidX 自动生成的签名级内部权限 | 保护 AndroidX 动态注册的广播接收器 | 系统/库内部使用 | 非用户权限、不弹窗、不涉及数据；无需在隐私政策中作为用户权限说明（可在 SDK 清单中体现 AndroidX） |
| `android.hardware.vr.headtracking`（uses-feature，`required="false"`） | Manifest 第 4–7 行 | 声明使用头部追踪/6DoF 位姿以构建 MR 舞台与空间窗口；`required=false` 表示不支持该特性的设备也可安装 | 应用启动、创建 Spatial 窗口/MR 阶段时由 PICO 系统服务提供位姿 | 位姿提供者调用均在 `runCatching` 保护内；取不到位姿时空间交互降级，不阻止启动 |

### 2.2 PICO 系统中介的传感器与交互能力（无 Android 运行时权限字符串出现在源码 Manifest）

| 能力 | 对应 PICO 权限（平台文档） | 用途（审计事实） | 触发时机 | 拒绝 / 不可用后的降级 |
|---|---|---|---|---|
| 头部/6DoF 位姿 | PICO OS 系统服务（VR 头显基础能力） | HMD 位姿用于 MR 舞台、窗口与锚点坐标 | 进入 MR 空间即由系统提供 | 同上，`runCatching` 兜底 |
| 手部/手势追踪 | `com.picovr.permission.HAND_TRACKING`（PICO 运行时权限，动态申请） | 双手 26 关节、pinch/aim 强度等仅保存在内存 `StateFlow`，用于射线指向与 1.5 秒 Hold-to-Breach 确认门（`SpatialTrackingController.kt:67-89,420-499`）；**不序列化、不日志、不传输** | 用户进入手势交互时，按 PICO 授权流程取得同意后读取（应用内未发现 `requestPermissions` 代码，疑由 PICO Spatial SDK 内部发起，**真机核实**） | 授权拒绝或数据不可用时：手势射线/捏合不可用；**手柄射线与扳机/按键数据仍经同一 providers 可用**，可完整操作（商店元数据已声明 `controller_support`，满足 H1001 手柄/手势切换要求）；不会崩溃 |
| 眼动/注视 | `com.picovr.permission.EYE_TRACKING`（PICO 运行时权限） | gaze ray 用于界面指向；所有破坏性动作需 Hold 确认，符合平台"未捏合确认前注视不应触发交互"的隐私设计规则 | 用户使用注视指向时经 PICO 系统授权 | 拒绝后回退到手部/手柄射线；注视不触发任何动作 |
| 控制器 | 无独立权限字符串（PICO 系统） | trigger 数值、按键、射线；元数据 `android/vibelab.yaml` 声明 `controller_support` | 手柄连接时 | 手柄不可用时可改用已授权的手势 |
| 空间锚点坐标（应用自存） | 不使用 `SPATIAL_DATA` 网格/场景理解权限 | 锚点的世界/视口坐标、标签、UUID 以 JSON 存于头显 `MODE_PRIVATE` SharedPreferences `netsight_device_anchors`（`SpatialTrackingController.kt:209-319`），仅派生坐标/标签同步给用户自有 bridge 的 `anchors.json` | 用户在空间中放置/删除面板锚点时 | 用户可在应用内删除锚点；清除应用数据或卸载即删除；不依赖系统空间网格 |
| 局域网多播锁（MulticastLock） | 对应 `android.permission.CHANGE_WIFI_MULTICAST_STATE`（**当前未声明**） | `LanRadarDiscovery.kt:224-229` 获取 WifiManager MulticastLock 以辅助 mDNS 接收 | 打开头显局域网雷达时 | 获取锁失败被 `runCatching` 吞掉，NSD 浏览 9 类 mDNS 服务仍正常工作。**待办**：补声明该普通权限或移除 MulticastLock，消除 Manifest/代码不一致 |

### 2.3 明确不申请、不使用的权限与数据

审计对全部 Manifest、源码与合并 APK 做了 grep，以下权限/能力**均不存在**，隐私政策按"不收集"如实声明：

- `android.permission.CAMERA`：头显相机/彩透原始帧从未使用；`XR_PICO_camera_image` 类相机接口未调用；代码中的"相机设备检测"是返回 `emptyList()` 的 no-op 桩（`SpatialTrackingController.kt:54-65`）。所有视频来自用户局域网的 RTSP/HLS/MJPEG/WHEP/ONVIF 流或 bridge 采集的电脑屏幕。
- `android.permission.RECORD_AUDIO`：无 `AudioRecord`/麦克风采集；应用音效是 `TacticalSfxEngine` 用 `AudioTrack` 合成的 PCM16 提示音（输出）；bridge 只读取电脑音量/静音与活动应用/媒体**元数据**。
- 位置（ACCESS_FINE/COARSE_LOCATION）、通讯录（READ_CONTACTS）、电话（READ_PHONE_STATE）、存储/媒体（READ/WRITE_EXTERNAL_STORAGE、MANAGE_EXTERNAL_STORAGE）、蓝牙、`FOREGROUND_SERVICE`、`POST_NOTIFICATIONS`、`QUERY_ALL_PACKAGES`：均未声明。
- 无 PICO 账号登录、Avatar、IAP、推送、广告标识符（OAID）、统计/崩溃 SDK。

### 2.4 桌面桥接组件（netdeck-bridge）侧的本地系统能力

桥接程序是用户在自己电脑（macOS/Linux/Windows）上手动运行的无头 CLI/HTTP+WS 服务（无 Electron/GUI、无内置 launchd/systemd/安装器），不属于 PICO APK 权限矩阵，但隐私政策需说明其能力与数据：

- 局域网发现与协议访问：mDNS/UDP 5353、SSDP/UDP 1900、ONVIF WS-Discovery/UDP 3702、ARP/OUI 与受限 TCP 探测（端口 22/80/443/554/3000/3001/5555/6466/8001/8002/8009/8123/8554/5900，280ms 超时、最多 48 主机）；
- 设备适配：Home Assistant HTTP/WS、Matter WS:5580、Mi Home miIO UDP 54321（加密）、ONVIF（WS-Security digest）、RTSP/RTSPS/HLS、LG webOS、三星 Tizen、Chromecast CastV2、AirPlay、SSH（`golang.org/x/crypto/ssh`，使用 `SSH_AUTH_SOCK` agent 与 `known_hosts`，**不存储 SSH 密码**）、ADB、Wake-on-LAN；
- 屏幕采集（仅在使用电脑画面源时）：ffmpeg AVFoundation 输入 `Capture screen 0:none`（仅视频、含光标、15fps、MJPEG 管道）或 `screencapture -x` 生成临时 `netsight-screen-*.jpg` 并立即删除；
- 可选主机集成：`m1ddc`/`ddcutil`（显示器亮度）、`adb`；
- 监听默认 `:9477`（所有接口）与 UDP 5353；所有数据/动作路由要求 Bearer/`?token=` 会话令牌（按 scope 鉴权），`/api/v1/pair/auto` 仅接受 loopback 对端与 loopback/空 Origin，6 位配对码认领接口有失败限速；`/api/v1/health` 无鉴权（仅返回 hostname、bridge_id、设备计数）。

---

## 3. 隐私政策草案

> 使用说明：以下为可直接托管的草案。所有 `<...>` 占位符必须替换；运营主体名称必须与 PICO 开发者组织认证主体完全一致（平台硬性要求）。建议 CN 渠道托管简体中文版 URL、Global 渠道托管 English URL，两个 URL 分别填入控制台"隐私政策"两个字段；另需准备"用户协议"URL（必填项）。草案内容严格对应审计事实，未写入任何未实现功能。

### 3.1 简体中文隐私政策（全文）

# NetSight MR 隐私政策

生效日期：`<effective-date>`
运营主体：`<operator-entity>`（与 PICO 开发者平台组织认证主体一致）
联系邮箱：`<contact-email>`

NetSight MR（以下简称"本应用"）是一款在 PICO 头显的混合现实环境中，帮助您查看和管理**您自己的局域网设备、摄像头视频画面与电脑运行状态**的工具软件。本应用由三部分组成：PICO 头显 Android 应用（包名 `dev.netsight.mr`）、您在自己电脑上自行运行的桌面桥接程序 netdeck-bridge（以下简称"桥接程序"），以及可选的 Web 客户端。

我们的设计原则是：**不运营云端服务、不注册账号、不内置广告或数据分析 SDK、不使用头显相机和麦克风；眼动与手部数据只在头显内存中用于交互，不离开设备。** 请您在使用前仔细阅读本政策。

## 一、我们处理的信息、目的、方式与范围

我们仅处理实现您主动使用的功能所必需的信息，具体如下：

1. **头显交互传感器数据（敏感个人信息）**：包括头部姿态、眼动/注视射线、手部关节与捏合强度、控制器扳机与按键状态。这些数据由 PICO 系统通过 PICO Spatial SDK 在您的头显本地读取，仅保存在应用内存中，用于射线指向、界面选择和"按住确认"交互；我们不序列化、不写日志、不传输这些原始数据，应用关闭或停止交互后即清除。眼动与手部追踪属于敏感个人信息，仅在 PICO 系统向您展示权限授权并取得您的单独同意后读取；您可以随时在 PICO 系统设置中撤回授权，撤回后可改用手柄操作。
2. **空间锚点记录**：您在混合现实中放置的设备面板锚点，包含世界/视口坐标、自定义标签和随机 UUID。该记录保存在头显应用私有存储（`netsight_device_anchors`，Android 私有 SharedPreferences）中，并仅将派生的坐标与标签同步到您自己运行的桥接程序（`anchors.json`），用于在固定位置还原面板。您可以在应用内删除锚点，或通过桥接程序接口删除，也可以卸载应用清除。
3. **桥接连接凭据与会话令牌**：您填写的桥接基础地址、配对后获得的会话令牌、令牌 ID 与过期时间，保存在头显的 AndroidX EncryptedSharedPreferences 中（AES256-GCM 加密、Android Keystore 主密钥），且应用设置 `allowBackup="false"` 不参与系统备份。这些信息仅用于头显与您的桥接程序之间的身份鉴权。解除配对、清除应用数据或卸载应用即删除。
4. **局域网设备清单**：设备名称、主机名、IP 地址、MAC 地址、OUI 厂商、型号、开放端口、mDNS 服务属性（如投屏设备型号）等。这些信息由您的头显局域网雷达和桥接程序在您的局域网内发现，用于设备列表与状态展示。头显侧仅在内存与界面中使用；桥接程序侧将快照写入您电脑上的 `~/.config/netsight-bridge/discovered.json`（目录权限 0700、文件权限 0600），下次扫描时更新。您可以随时删除该文件或整个状态目录。
5. **电脑主机遥测信息**：主机名、型号、操作系统、CPU/负载、内存、GPU、温度、当前前台应用名称、正在播放的媒体标题、播放状态、音量与静音状态、显示器亮度与显示器列表、运行时长。这些数据由桥接程序每秒采集一次，通过**已鉴权**的 WebSocket 发送到您的头显用于看板显示；桥接程序不持久化这些遥测数据，仅在配对会话期间存在于内存。
6. **您主动配置的设备凭据（仅桥接程序侧）**：当您添加 Home Assistant、Matter、米家（Mi Home）、ONVIF 摄像头、LG webOS、三星 Tizen、Chromecast、AirPlay、SSH/ADB/Wake-on-LAN 等设备或集线器时，桥接程序会保存相应的 URL、长期令牌、32 位 MiIO 令牌、摄像头用户名/密码/RTSP 地址、电视客户端密钥/令牌/MAC、SSH/ADB/WOL 主机用户名与 MAC 等，存储于 `~/.config/netsight-bridge/credentials.json`（文件权限 0600，原子写入）。桥接程序的集线器查询接口对密钥做脱敏返回。SSH 连接使用您本机的 `SSH_AUTH_SOCK` 代理与 `known_hosts`，不保存 SSH 密码。您删除对应集线器或状态目录后这些凭据即删除。
7. **视频与画面帧**：本应用**从不调用头显相机**。您看到的视频来自您局域网内的 RTSP/RTSPS/HLS/MJPEG/WHEP/ONVIF 视频源，或桥接程序采集的您电脑屏幕画面（仅视频、含光标、15fps、MJPEG 内存管道；或使用系统截图生成临时 JPEG 并立即删除）。视频帧仅在内存中解码并经鉴权连接转发到您的头显，我们不录制、不保存任何视频或图片。
8. **偏好设置与 Web 客户端数据**：语言、透明度等开关保存在头显私有 SharedPreferences（`computer_panel`）。若您使用 Web 客户端，其浏览器 `localStorage` 仅保存桥接地址、桥接令牌与会话键（`netsight_bridge_url`、`netsight_bridge_token`、`netsight_host_session_v1`），清除浏览器数据即可删除。
9. **配对码与日志**：6 位本地配对码用于头显与桥接程序的配对，配对失败有频率限制；配对码会打印在您电脑上桥接程序的标准输出日志中。本应用与桥接程序均不包含 HTTP 请求日志中间件，我们不收集您的使用日志、崩溃日志或性能数据（代码中不存在任何统计、崩溃上报或遥测 SDK）。

## 二、权限说明

- `android.permission.INTERNET`：用于头显与您的桥接程序通信、局域网设备发现和视频流播放。该权限为安装时授予的普通权限，不弹出运行时授权窗口；无网络或桥接不可达时，相关网络功能显示错误，本地锚点与设置仍可用。
- `android.permission.ACCESS_NETWORK_STATE`：由视频播放库 Media3 自动合并声明，用于播放器感知网络状态；不用于其他目的。
- PICO 手部追踪（`com.picovr.permission.HAND_TRACKING`）与眼动追踪（`com.picovr.permission.EYE_TRACKING`）：在您使用手势/注视交互时由 PICO 系统弹出授权；授权后相关数据仅在本机内存用于交互。拒绝授权后，您可以使用 PICO 手柄完成全部操作。
- 头部追踪为 PICO 头显基础能力（应用声明 `required="false"`），用于空间定位与窗口布局。
- 本应用**不申请**相机、麦克风、位置、通讯录、电话、存储、蓝牙、通知等权限；不读取您的联系人或文件；不使用广告标识符（OAID）。

## 三、数据是否离开设备、流向何处

- 头显中的数据仅发送到**您主动配对的桥接程序地址**：默认是您通过 `adb reverse tcp:9477 tcp:9477` 或 `ssh -N -R 9477:127.0.0.1:9477` 在自己电脑上建立的反向隧道入口 `127.0.0.1:9477`；也可以是您手动填写的局域网或 HTTPS 地址。通信携带会话令牌以及设备清单、锚点坐标和您确认执行的动作数据。
- 桥接程序收到数据后，仅向**您自己局域网内的设备和您显式添加的集线器**发起连接（智能家居、摄像头、电视、电脑主机等）。
- 数据不会发送给开发者，也不存在开发者运营的云端接收端；本应用运行时代码中没有任何作者控制的网络端点。
- 唯一的跨应用数据传递是：当您使用"联动 GazeDrop"功能时，本应用通过 `gazedrop://` 隐式链接把局域网主机名/地址/端口传给同一头显上您自行安装的 GazeDrop XR 应用；该应用的数据处理适用其自身隐私政策。
- 本项目源代码托管于公开 GitHub 仓库（`Boulea7/netsight-mr`），仓库仅包含源代码、构建脚本与发布素材，不包含任何用户数据；项目自带泄漏扫描脚本，禁止提交内网 IP、序列号、令牌、私钥与媒体文件。

## 四、第三方 SDK 与数据共享

我们不会向任何第三方出售、出租或共享您的个人信息。应用依赖的第三方组件如下（均为构建期依赖或本地运行库，除 PICO 系统服务外不产生数据上报）：

| 组件 | 版本 | 许可 / 提供方 | 用途 |
|---|---|---|---|
| PICO Spatial SDK（`com.pico.spatial:bom` 及 core/foundation/ui/sense/tracking 等） | 6.3.4 | PICO/字节跳动专有许可，经 ByteDance Volcengine Maven 分发 | PICO 空间界面、追踪与 MR 能力；传感器数据由 PICO OS 中介，本应用不转发 |
| AndroidX（core-ktx、appcompat、security-crypto、media3、coroutines、serialization-json 等） | 见仓库版本目录（core-ktx 1.13.0、appcompat 1.6.1、security-crypto 1.1.0-alpha06、media3 1.5.1、coroutines 1.9.0、serialization-json 1.7.3） | Apache License 2.0 | 基础组件、加密存储、视频播放、异步与序列化 |
| OkHttp | 4.12.0 | Apache License 2.0 | HTTP/WebSocket 客户端 |
| Lucide 图标 | 随仓库版本 | ISC（含 Feather MIT 声明） | 界面图标 |
| Go 依赖 `golang.org/x/crypto`、`golang.org/x/sys` | v0.59.0 / v0.50.0 | BSD-3-Clause | 桥接程序 SSH 与系统调用；WebSocket、mDNS、SSDP、ONVIF、Cast、miIO 等协议为项目内手写实现 |
| React、`@webspatial/core-sdk`、`@webspatial/react-sdk` | React 19 / WebSpatial SDK 2.0.0 | MIT | 可选 Web 客户端 |

构建过程会访问 Google Maven、Maven Central、Gradle 插件门户与 PICO 的 Volcengine Maven 仓库以下载依赖；这些访问仅发生在构建时，与您的使用数据无关。本应用不集成广告、统计、崩溃上报、推送或用户画像 SDK；从 XR SDK 获取的数据不会用于营销、广告或用户画像。PICO 平台自身的账号、商店等服务适用 PICO 的隐私政策；本应用不调用 PICO 账号登录或 PICO 支付。

## 五、存储位置与保存期限

- **头显端**：加密凭据存于应用私有加密偏好；锚点与偏好存于应用私有 SharedPreferences。保存至您主动删除、解除配对、清除应用数据或卸载应用为止。
- **电脑端**：桥接程序状态目录默认为 `~/.config/netsight-bridge`（可用 `--state-dir` 或 `NETSIGHT_STATE_DIR` 更改），目录权限 0700、JSON 文件权限 0600。设备凭据、锚点、会话与设备快照分别保存在 `credentials.json`、`anchors.json`、`sessions.json`、`discovered.json` 中；会话令牌设有过期时间。您删除对应数据或整个目录即彻底删除。
- **内存数据**：眼动/手部/头部原始数据、主机遥测、视频帧仅存在于内存，会话结束或应用关闭后清除；电脑屏幕临时截图立即删除。
- **开发者侧**：我们不运营服务器、不持有您的任何个人数据，因此不存在开发者服务器上的留存期限；公开代码仓库与 GitHub Release 中不含用户数据。

## 六、您的权利（查询、更正、删除、撤回授权、注销）

- **查询与更正**：您可以在应用界面查看已保存的锚点与连接状态；桥接程序状态目录中的 JSON 文件可由您直接查看；设备名称、标签等可在应用/桥接功能中修改。
- **删除**：在应用内删除单个锚点；通过桥接程序接口删除锚点（`DELETE /api/v1/anchors/:id`）或集线器（`DELETE /api/v1/hubs/:kind`）；删除 `~/.config/netsight-bridge` 下的对应文件或整个目录；在头显系统设置中清除本应用数据或卸载应用，可删除全部头显侧数据；清除浏览器 localStorage 可删除 Web 客户端数据。
- **撤回同意**：在 PICO 系统设置中关闭本应用的手部/眼动权限；在应用内解除与桥接程序的配对（删除会话令牌）；停止运行桥接程序。撤回同意不影响撤回前基于同意已进行处理的效力。
- **账号注销**：本应用没有注册账号体系，不涉及账号注销；本地配对会话可随时删除。
- **个性化推荐**：本应用不提供个性化推荐、不进行用户画像、不投放广告，因此没有推荐关闭开关。
- **行使权利或投诉**：您可以通过 `<contact-email>` 联系运营主体，我们将在核实您的身份后依法及时处理。您也可以通过 PICO 头显内"设置 - 通用 - 问题反馈 - 投诉举报"、PICO 客服邮箱 `service@picoxr.com` 或客服电话 `400-1006-822`（09:00–21:00）反映问题，或向有关监管部门投诉。

## 七、未成年人保护

本应用是面向一般用户的工具类软件，不面向不满 14 周岁的儿童，不主动收集儿童个人信息，也不含面向儿童的内容或设计。若您是未成年人，请在监护人指导下使用；若我们发现在未取得监护人同意的情况下收集了儿童个人信息，将依法及时删除。

## 八、政策更新

当本政策涉及的处理目的、方式、范围发生变更时，我们会更新本政策并在应用内以显著方式（如弹窗或提示）告知您。政策链接保持稳定可访问；历史版本可通过 `<contact-email>` 索取。

## 九、法律依据

本政策依据《中华人民共和国个人信息保护法》《中华人民共和国数据安全法》《中华人民共和国网络安全法》《App 违法违规收集使用个人信息行为认定方法》《儿童个人信息网络保护规定》《移动互联网应用程序信息服务管理规定》等法律法规，遵循合法、正当、必要和诚信原则。

## 十、联系我们

运营主体：`<operator-entity>`
联系邮箱：`<contact-email>`

---

### 3.2 English Privacy Policy (full text, for the non-mainland China channel)

# NetSight MR Privacy Policy

Effective date: `<effective-date>`
Operator: `<operator-entity>` (must match the entity certified in the PICO Developer Organization)
Contact email: `<contact-email>`

NetSight MR ("the App") is a tool that runs on PICO headsets in mixed reality and lets you view and manage **your own local-area-network devices, camera video streams, and your computer's status**. The product consists of a PICO Android app (package name `dev.netsight.mr`), a desktop companion daemon called netdeck-bridge that you run on your own computer (macOS/Linux/Windows), and an optional web client.

Our design principle is simple: **we do not operate a cloud service, we do not create accounts, we include no advertising or analytics SDKs, and we never use the headset camera or microphone. Eye and hand tracking data is processed only in the headset's memory for interaction and never leaves the device.** Please read this policy carefully.

## 1. Information we process, purposes, methods, and scope

We process only the information strictly needed for the features you actively use:

1. **Headset interaction sensor data (sensitive personal data)**: head pose, eye gaze ray, hand joints and pinch strength, and controller trigger/button state. This data is read locally on the headset by PICO OS through the PICO Spatial SDK and is held only in in-memory state for ray targeting, selection, and a deliberate "hold to confirm" interaction gate. We do not serialize, log, or transmit the raw data; it is cleared when the app closes or interaction stops. Eye and hand tracking are sensitive personal data and are read only after the PICO system shows its permission prompt and you give separate consent. You can withdraw consent at any time in PICO system settings; after withdrawal you can use the controllers for every operation.
2. **Spatial anchor records**: for device panels you place in the room, we store world/viewport coordinates, your custom labels, and random UUIDs. Records are kept in the app's private SharedPreferences (`netsight_device_anchors`) on the headset; only derived coordinates and labels are synced to the bridge you run yourself (`anchors.json`) so panels can be restored at fixed positions. You can delete anchors in the app or through the bridge API, or uninstall the app.
3. **Bridge connection credentials and session tokens**: the bridge base URL you enter, the session token, token ID and expiry returned after pairing are stored in AndroidX EncryptedSharedPreferences (AES256-GCM with the Android Keystore master key), and the app sets `allowBackup="false"` so they are not included in system backups. They are used solely to authenticate the headset to your bridge. Unpairing, clearing app data, or uninstalling deletes them.
4. **LAN device inventory**: device names, hostnames, IP addresses, MAC addresses, OUI vendors, models, open ports, and mDNS TXT attributes (for example cast-device model names). These are discovered on your local network by the headset's LAN radar and the bridge and are shown in the device list. On the headset they remain in memory and the UI; the bridge writes a snapshot to `~/.config/netsight-bridge/discovered.json` (directory mode `0700`, file mode `0600`) and refreshes it on each scan. You can delete that file or the whole state directory at any time.
5. **Host telemetry**: hostname, model, operating system, CPU/load, RAM, GPU, temperature, the name of the active foreground application, the title of the currently playing media track, playback state, volume/mute, display brightness and monitor list, and uptime. The bridge collects these once per second and sends them over an **authenticated** WebSocket to the headset dashboard. The bridge does not persist telemetry; it exists only in memory during a paired session.
6. **Device credentials you configure (bridge side only)**: when you add hubs or devices such as Home Assistant, Matter, Mi Home, ONVIF cameras, LG webOS, Samsung Tizen, Chromecast, AirPlay, SSH/ADB/Wake-on-LAN hosts, the bridge stores URLs, long-lived tokens, 32-hex MiIO tokens, ONVIF camera usernames/passwords/RTSP URLs, TV client keys/tokens/MAC addresses, and SSH/ADB/WOL host usernames/MAC addresses in `~/.config/netsight-bridge/credentials.json` (file mode `0600`, atomic writes). Hub secrets are redacted in the `GET /api/v1/hubs` response by design. SSH uses your local `SSH_AUTH_SOCK` agent and `known_hosts`; no SSH passwords are stored. Deleting a hub or the state directory removes these credentials.
7. **Video and frame data**: the App **never uses the headset camera**. Video comes from RTSP/RTSPS/HLS/MJPEG/WHEP/ONVIF sources on your LAN or from the screen of your own computer captured by the bridge (video-only, including cursor, 15 fps, MJPEG in-memory pipe; or a system screenshot written to a temporary `netsight-screen-*.jpg` and deleted immediately). Frames are decoded in memory and relayed over authenticated connections; we do not record or store any video or image.
8. **Preferences and web client data**: language and transparency toggles are stored in the headset's private SharedPreferences (`computer_panel`). If you use the web client, its browser `localStorage` holds only the bridge URL, bridge token, and a session key (`netsight_bridge_url`, `netsight_bridge_token`, `netsight_host_session_v1`); clearing browser data removes them.
9. **Pairing codes and logs**: a 6-digit local pairing code pairs the headset with the bridge, with rate limiting after failed attempts; the code is printed to the bridge's standard-output log on your computer. Neither the App nor the bridge includes an HTTP request-logging middleware, and we collect no usage logs, crash logs, or performance data (there is no analytics, crash-reporting, or telemetry SDK in the code).

## 2. Permissions

- `android.permission.INTERNET` is declared in the app manifest and is used for communication with your bridge, LAN discovery, and video streaming. It is an install-time normal permission with no runtime prompt; if the network or bridge is unavailable, network features show an error while saved anchors and settings remain usable.
- `android.permission.ACCESS_NETWORK_STATE` is merged from the Media3 player library and lets ExoPlayer adapt RTSP/HLS playback to network state.
- PICO hand tracking (`com.picovr.permission.HAND_TRACKING`) and eye tracking (`com.picovr.permission.EYE_TRACKING`) are PICO runtime permissions requested through the PICO system when you use gesture or gaze interaction. Granted data is used only on-device in memory. If you deny them, the PICO controllers provide full operation.
- Head tracking is a baseline PICO capability (the app declares `android.hardware.vr.headtracking` with `required="false"`) used for spatial placement.
- The App does **not** request camera, microphone, location, contacts, phone, storage, Bluetooth, or notification permissions; it does not access your contacts or files; and it uses no advertising identifier (OAID).

## 3. Does data leave the device, and to whom?

- Data from the headset is sent only to the bridge address you pair with: by default the loopback entry `127.0.0.1:9477` reached through the reverse tunnel you create yourself with `adb reverse tcp:9477 tcp:9477` or `ssh -N -R 9477:127.0.0.1:9477` on your computer; alternatively an LAN or HTTPS address you enter manually. Requests carry the session token plus device inventory, anchor coordinates, and action data you confirm.
- The bridge then connects only to devices on **your own LAN** and to hubs you explicitly added (smart-home platforms, cameras, TVs, and host computers).
- No data is sent to the developer, and there is no developer-operated cloud endpoint; the runtime code contains no author-controlled network service.
- The only handoff to another app is the optional GazeDrop integration: the App launches an implicit `gazedrop://` deep link carrying the LAN host/name/port to the separately installed GazeDrop XR app on the same headset; that app's data handling is governed by its own privacy policy.
- The source code is public on GitHub (`Boulea7/netsight-mr`) and contains only source, build scripts, and release media — never user data; the project ships a leak scanner that rejects committed private IPs, PICO serials, tokens, private keys, and binary/media artifacts.

## 4. Third-party SDKs and sharing

We do not sell, rent, or share your personal information with any third party. Components used (build-time dependencies or local libraries; none perform data reporting) are:

| Component | Version | License / provider | Purpose |
|---|---|---|---|
| PICO Spatial SDK (`com.pico.spatial:bom` with core/foundation/ui/sense/tracking) | 6.3.4 | Proprietary PICO/ByteDance license, distributed via the ByteDance Volcengine Maven repository | PICO spatial UI, tracking, and MR capabilities; sensor data is mediated by PICO OS and is not forwarded by the App |
| AndroidX (core-ktx, appcompat, security-crypto, media3, coroutines, serialization-json) | See version catalog (core-ktx 1.13.0, appcompat 1.6.1, security-crypto 1.1.0-alpha06, media3 1.5.1, coroutines 1.9.0, serialization-json 1.7.3) | Apache License 2.0 | Base components, encrypted storage, video playback, concurrency, serialization |
| OkHttp | 4.12.0 | Apache License 2.0 | HTTP/WebSocket client |
| Lucide icons | As vendored | ISC (with Feather MIT notice) | Interface icons |
| Go modules `golang.org/x/crypto`, `golang.org/x/sys` | v0.59.0 / v0.50.0 | BSD-3-Clause | Bridge SSH and system calls; WebSocket, mDNS, SSDP, ONVIF, Cast, and miIO protocols are hand-written in-repo |
| React, `@webspatial/core-sdk`, `@webspatial/react-sdk` | React 19 / WebSpatial SDK 2.0.0 | MIT | Optional web client |

Builds access Google Maven, Maven Central, the Gradle Plugin Portal, and PICO's Volcengine Maven repository to resolve dependencies; this happens at build time and is unrelated to your usage data. The App integrates no advertising, analytics, crash-reporting, push, or profiling SDK. Data collected from XR SDKs is not used for marketing, advertising, or user profiling. PICO's own account and store services are governed by PICO's privacy policy; the App does not use PICO login or PICO payments.

## 5. Storage locations and retention

- **Headset**: encrypted credentials in app-private encrypted preferences; anchors and toggles in app-private SharedPreferences. They remain until you delete them, unpair, clear app data, or uninstall.
- **Computer**: the bridge state directory defaults to `~/.config/netsight-bridge` (overridable with `--state-dir` or `NETSIGHT_STATE_DIR`), with directory mode `0700` and JSON file mode `0600`. Credentials, anchors, sessions, and the device snapshot are stored in `credentials.json`, `anchors.json`, `sessions.json`, and `discovered.json`; session tokens carry expiry times. Deleting the relevant files or the whole directory removes the data.
- **In memory**: raw eye/hand/head data, host telemetry, and video frames exist only in memory and are cleared when the session ends or the app closes; temporary screen screenshots are deleted immediately.
- **Developer side**: we operate no server and hold no personal data, so there is no developer-side retention period; the public repository and GitHub Releases contain no user data.

## 6. Your rights (access, correction, deletion, consent withdrawal, account)

- **Access and correction**: view saved anchors and connection state in the App; inspect the bridge JSON files directly; edit device names and labels through the App/bridge features.
- **Deletion**: delete individual anchors in the App; delete anchors (`DELETE /api/v1/anchors/:id`) or hubs (`DELETE /api/v1/hubs/:kind`) through the bridge API; remove files under `~/.config/netsight-bridge` or the entire directory; clear app data or uninstall the App to remove all headset-side data; clear browser localStorage for the web client.
- **Withdrawing consent**: disable hand/eye permissions for the App in PICO system settings; unpair from the bridge in the App (removing the session token); stop the bridge. Withdrawal does not affect processing already carried out based on consent.
- **Account cancellation**: the App has no registration or account system; local pairing sessions can be deleted at any time.
- **Personalized recommendations**: the App provides no personalized recommendations, profiling, or advertising, so no recommendation toggle is required.
- **Requests and complaints**: contact the operator at `<contact-email>`; we will verify your identity and respond as required by applicable law. You may also use PICO's in-headset feedback channel (Settings - General - Feedback - Report), email `service@picoxr.com`, or phone `400-1006-822` (09:00–21:00), or complain to the competent data-protection authority.

## 7. Children's privacy

The App is a general-purpose tool not directed at children under 14 and does not knowingly collect children's personal information or contain child-oriented content. Minors should use it under guardian guidance; if we learn that children's personal information was collected without verifiable guardian consent, we will delete it promptly.

## 8. Policy updates

If the purposes, methods, or scope of processing change, we will update this policy and notify you prominently in the App (for example via a dialog or notice). The policy URL is kept stable and accessible; previous versions are available on request at `<contact-email>`.

## 9. Governing compliance

This policy follows applicable privacy and data-protection laws and regulations, including the PRC Personal Information Protection Law, Data Security Law, Cybersecurity Law, the Method for Determining Illegal Collection and Use of Personal Information by Apps, the Provisions on the Protection of Children's Personal Information Online, and the Provisions on the Administration of Mobile Internet Application Information Services, under the principles of lawfulness, fairness, necessity, and good faith. For users outside mainland China, this policy also satisfies the minimum privacy requirements of the PICO non-mainland-China content guidelines: scope, purpose, method, storage location, and exercise of data-subject rights are stated above, consent can be withdrawn at any time at no cost, and XR SDK data is not used for marketing, advertising, or profiling.

## 10. Contact

Operator: `<operator-entity>`
Contact email: `<contact-email>`

---

## 4. 商店页文案草案

> 约束：文风朴实、只写审计中已实现的能力；不写云端、账号、AI 助手、语音、相机、游戏化等不存在的功能。所有长度按平台限制自检。

### 4.1 中文（中国大陆渠道）

**应用标题（≤30 字；PICO 名称上限 50 字符）**

`NetSight MR：混合现实设备看板`（共 20 个字符位，含拉丁字母与标点）

备选：`NetSight MR 局域网设备看板`、`NetSight MR｜MR 网络设备巡检`。提交前在控制台做名称查重；若重名可按平台流程申诉 `pico-devcenter@bytedance.com`；名称中不得出现"免费""限时"等价格诱导词（本名称不含）。

**一句话卖点 / 一句话简介（≤60 字符）**

`在 PICO 混合现实中查看局域网设备、摄像头画面与电脑状态。`（约 29 字符）

**详细描述（≤500 字）**

```
NetSight MR 是运行在 PICO 头显上的混合现实局域网工具，需配合您在个人电脑上运行的开源桥接 netdeck-bridge 使用。

功能：
· 局域网发现：经 mDNS/SSDP/ONVIF 与端口探测，列出设备名称、IP、厂商、型号与端口；头显内另有雷达。
· 视频画面：接入 ONVIF/RTSP/HLS/MJPEG/WHEP 摄像头与视频流，在空间窗口观看；也可查看桥接电脑屏幕。
· 设备控制：支持 Home Assistant、Matter、米家、LG webOS、三星 Tizen、Chromecast、AirPlay 及 SSH/ADB 主机、网络唤醒；动作需应用内确认。
· 电脑看板：每秒显示 CPU、内存、GPU、温度、负载、前台应用、播放媒体标题、音量、亮度与显示器。
· 空间锚点：将面板固定在房间中，支持注视/手势射线与按住确认，兼容手柄；可联动 GazeDrop XR。

隐私：不用头显相机与麦克风；眼动、手部数据仅在头显内存用于交互；无账号、广告、统计与云端服务，数据只在头显、电脑与局域网设备间流动。

连接：电脑运行 bridge 后，用 adb reverse 或 SSH 反向隧道映射 9477 端口，输入 6 位配对码即可。
```

（正文按非空白字符计 494 字，满足 ≤500 字；提交时以控制台字符计数为准。）

**关键词（商店搜索/标签用）**

`NetSight MR`、`PICO`、`混合现实`、`MR`、`局域网`、`设备管理`、`智能家居`、`Home Assistant`、`ONVIF`、`RTSP`、`摄像头`、`网络巡检`、`空间看板`、`netdeck-bridge`

**Vibe Lab 内容标签（最多 10 个、每个 ≤10 字符；若走该通道）**

`混合现实`、`局域网`、`智能家居`、`设备管理`、`摄像头`、`网络巡检`、`空间看板`、`MR看板`、`手势`、`手柄`

特性标签（至少 1 项，与 `android/vibelab.yaml` 已声明一致）：勾选 `混合现实（mixed_reality）`、`手势追踪（hand_tracking）`、`支持手柄（controller_support）`。

**分类**：应用 / 工具（效率/网络工具），**不是游戏**。Vibe Lab 表单"分类"选"应用"。

**年龄分级建议**：
- 中国大陆：无需开发者填问卷，由 PICO 评定 8+/12+/16+。本应用无暴力、血腥、恐怖、性暗示、赌博、恋爱系统，无陌生人自由文字/语音/图片交流、无公开 UGC，建议按 **8+** 准备材料；最终以 PICO"应用分级"页结果为准。
- 非中国大陆（全球）：必须在控制台走 **IARC 问卷（免费）**。问卷中"用户间通信/UGC"应如实选"无"（本应用仅与用户自有设备通信，锚点标签不跨用户发布）；预期获得最低档评级（如 IARC 3+/Everyone 类，具体以证书为准）。内容或功能更新影响分级时须重新填写；不得虚假回答。

### 4.2 English store copy (for the non-mainland China channel)

- **Title (≤50 chars per PICO name rule):** `NetSight MR — MR LAN Device Dashboard`
- **Tagline (≤60 chars):** `See your LAN devices, cameras, and PC status in PICO mixed reality.`
- **Short description (plain, feature-accurate):**

```
NetSight MR is a mixed-reality LAN tool for PICO headsets. It works with netdeck-bridge, an open-source companion you run on your own computer (macOS/Linux/Windows).

- Discover LAN devices via mDNS, SSDP, ONVIF and bounded port probes: names, IPs, vendors, models and open ports; the headset also has its own LAN radar.
- Watch live video from ONVIF/RTSP/HLS/MJPEG/WHEP cameras and streams in spatial windows, or view the bridge computer's screen.
- Control Home Assistant, Matter, Mi Home, LG webOS, Samsung Tizen, Chromecast and AirPlay devices, plus SSH/ADB hosts and Wake-on-LAN; actions require in-app confirmation.
- A PC dashboard updates every second with CPU, RAM, GPU, temperature, load, foreground app, playing media title, volume, brightness and monitors.
- Place spatial anchors for panels; use gaze/hand rays with hold-to-confirm or controllers; optional handoff to GazeDrop XR.

Privacy: no headset camera or microphone; eye and hand data stays in headset memory for interaction; no accounts, ads, analytics or cloud service. Data flows only between your headset, your computer and your LAN devices.

Setup: run the bridge, map port 9477 with adb reverse or an SSH reverse tunnel, then enter the 6-digit pairing code.
```

---

## 5. 素材清单（截图 / 视频 / 图标）

> 规格依据 `[平台] 应用信息审核标准` 与 `编辑应用信息` 表单口径；两处尺寸/体积差异按"交付 2560×1440（图标 1024²）并压缩到表单 ≤2MB"的最稳口径准备。所有含 MR 空间画面的截图与视频**必须在真实 PICO 头显上录制/截图**（建议 PICO 4 Ultra 或 PICO Space Pro，PICO OS 6），不得用模拟器或纯渲染图冒充真机素材；画面中的真实 IP、MAC、令牌、设备名、配对码必须脱敏（可复用仓库 `.github/scripts/zero_leak_audit.py` 的禁项思路），测试环境使用虚构设备名与测试流。

### 5.1 图标与分层图标（R1001 / 图标规范）

| 资产 | 数量 | 规格 | 制作要点 | 真机要求 |
|---|---|---|---|---|
| 商店基础图标 | 1 | JPG/JPEG/PNG，1024×1024；表单 ≤2MB、1:1、最小宽 380px（审核页允许 ≤5MB） | 以现有 `android/assets/` 启动图为基础重制；主体居中上、清晰；不得用通用认知图形、误导点击元素、排名/表现暗示、其他设备品牌名称/图标；图片上不得有浮于画面的 LOGO/水印/文字 | 设计稿制作；最终需在真机 dock/管理界面核对显示且全系统至多一个图标 |
| `icon_bg.png` 背景层（Space Pro 必传） | 1 | PNG 1024×1024、≤4MB；推荐 Display P3（sRGB 亦可） | 内容裁剪在 1024² 方形**内切圆**内；**内切圆区域禁止任何透明/半透明像素**；避免纯黑/深黑背景 | 用 App Identity Configurator 预览真机 Hover 浮起效果 |
| `icon_fg2.png` 主体层（必传） | 1 | 同上 | 主体位于切圆内；**边缘清晰锐利，不得用半透明像素过渡、半透明阴影、倒影、高光**；不得纯透明 | 同上 |
| `icon_fg3.png` 第三层（可选） | 0–1 | 同 fg2 | 辅助主体/前景元素，规则同 fg2 | 同上 |
| SDF 与合成图标 | 工具生成 | — | 在 Android Studio 用 PICO > Tools > **App Identity Configurator**（PICO Spatial Plugin）Manual 上传三层，Apply 时自动生成 SDF（高光/边缘发光）、兼容单层合成图标并写入工程；**禁止在分层图里手工画阴影/高光**（系统自动生成每层高光阴影与 Z 轴视差）；也可用 AI Split 但必须人工检查 | 配置后真机查看 2D/3D 与 Hover 效果 |

### 5.2 海报与截图

| 资产 | 数量 | 规格 | 建议镜头（内容） | 录制方式 |
|---|---|---|---|---|
| 宽幅海报 | 1 | JPG/JPEG 2560×1440、16:9、表单 ≤2MB（审核/Vibe ≤5MB）、最小宽 978px | MR 主看板概念构图：空间中设备列表面板 + 视频窗 + 电脑遥测面板，主体居中上、画质清晰 | 真机截图/录屏抽帧后排版 |
| 方形海报 | 1 | JPG/JPEG/PNG 1024×1024、≤2MB、最小宽 978px | 单主体（NetSight 面板 + 空间锚点） | 真机画面裁切 |
| 详情截图 S1 | 1 | 4–7 张，2560×1440、16:9、≤2MB、最小宽 1680px | **MR 主看板全景**：同一空间内 2–4 个面板（设备列表、视频窗、遥测），展示 `NetSightOpticsDeck`  planar 窗口与运行时 MR 舞台 | **必须真机截图**（头显截屏，R4003 截屏不阻断） |
| 详情截图 S2 | 1 | 同上 | **局域网雷达/设备发现**：9 类 mDNS 浏览结果、设备名称/厂商/端口列表 | **必须真机截图** |
| 详情截图 S3 | 1 | 同上 | **摄像头视频窗**：RTSP/MJPEG 实时画面在空间窗口中（使用自建测试流或自有摄像头，画面无隐私信息） | **必须真机截图** |
| 详情截图 S4 | 1 | 同上 | **智能家居控制与确认**：Home Assistant/Matter 设备面板与 `actions/confirm` 确认态 | **必须真机截图** |
| 详情截图 S5 | 1 | 同上 | **电脑遥测面板**：CPU/GPU/温度/前台应用/媒体标题/音量/亮度/显示器 | **必须真机截图** |
| 详情截图 S6 | 1 | 同上 | **空间锚点 + 交互**：手部射线/Hold 进度或手柄射线指向面板（体现 1.5 秒确认门） | **必须真机截图或录屏抽帧** |
| 详情截图 S7（可选） | 1 | 同上 | **配对向导/连接说明**：OnboardingWizard 中 bridge 地址与隧道提示页 | **必须真机截图** |

截图要求：至少 4 张不同内容（本清单 7 张全覆盖）；方向选对（16:9 横图）；避免虚化/眩晕/处理痕迹；图上不得有浮于画面的 LOGO/水印/文字（节日特例除外）；CN 渠道使用简中界面，Global 渠道另出英文界面版本。

### 5.3 详情视频（≤3 个）

| 视频 | 时长建议 | 规格 | 建议镜头脚本 | 录制方式 |
|---|---|---|---|---|
| V1 核心流程片 | 60–90 秒 | MP4，1080p 或 1440p，16:9，Store 单个 ≤100MB（Vibe ≤500MB）；封面 2560×1440 ≤5MB | ① 头显启动进入 NetSight MR；② 配对向导输入 bridge 地址/6 位配对码（隧道命令在审核备注与简介中给出，视频内仅保留简洁安全区字幕）；③ 局域网雷达发现设备；④ MR 看板总览；⑤ 打开一路摄像头视频；⑥ Home Assistant 设备控制 + 确认；⑦ 放置空间锚点；⑧ Home 键暂停/恢复 | **全程必须真机录屏**（PICO 系统录屏，R4003）；电脑端 bridge 终端可另录 Mac 屏幕作为审核附件辅助素材，但商店视频主体必须是头显画面 |
| V2 交互片 | 20–30 秒 | 同上 | 手部追踪：射线指向面板 → 1.5 秒 Hold 进度环 → 动作确认；再切手柄完成同一操作，体现手势/手柄流畅切换（H1001） | **必须真机录制**（手部镜头建议真机录屏 + 必要时外部机位，但画面内容以头显录屏为准） |
| V3 多源设备片（可选） | 20–30 秒 | 同上 | 视频源切换（RTSP/测试流/电脑屏幕采集）与电视/投屏类设备面板；无对应硬件时用测试流与模拟服务，但 App 运行画面仍须真机 | **必须真机录制** |

### 5.4 审核附件与演示环境（非商店素材但决定过审）

- 全量简中/英文文案与美术资源打包为审核附件（平台建议）。
- 审核备注（中文）必须包含：产品形态说明（头显 App + 用户自运行开源 bridge，无云服务）；bridge 获取地址（GitHub Release/源码）与 macOS 运行命令；隧道命令 `adb reverse tcp:9477 tcp:9477` 或 `ssh -N -R 9477:127.0.0.1:9477`；配对码查看位置（bridge stdout）；推荐测试路径（健康检查 → 自动/认领配对 → 扫描 → 设备列表 → 打开测试 RTSP 流 → HA 演示实例 → 锚点 → 控制确认）；测试用视频源/智能家居演示实例的访问方式。
- 建议在提审期间保持一台演示用 bridge 与测试流在线，或在审核附件中提供可复现的本地搭建脚本/录屏。

---

## 6. 签名与打包

### 6.1 当前状态（审计已核实，必须先修复）

- `android/app/build.gradle.kts:37-39`：release 构建复用 `signingConfigs.getByName("debug")`，注释说明是为无 release keystore 时侧载/CI 可装。
- 已构建产物 `android/app/build/outputs/apk/release/app-release.apk` 经 build-tools 37 `apksigner` 验证为 **V2 签名**，证书 `CN=US, O=Android, CN=Android Debug`，SHA-256 `98b0045e5836870d630111a290632ea4ac45b9b1941e27e561d8698a701806b5`，与 `/Users/ln/.android/debug.keystore` 一致。
- GitHub Release `v0.2.0` 附带的 APK 来自同一配置，**也是 debug 签名**；`make release-artifacts` 还会把 `app-release.apk` 复制为 `netsight-mr-<VERSION>-release.apk`。
- 仓库无 release keystore；`.gitignore` 仅忽略 `*.pem`、`*.key`、`android/local.properties`（第 12–13、35 行），**未忽略 `*.jks/*.keystore/keystore.properties`**。

结论：当前包不能作为 PICO 正式商店的永久签名身份；debug 证书是本机共享证书，一旦泄露或换机无法保证一致性。

### 6.2 生成 Release Keystore（占位路径）

在仓库外的安全目录生成（路径中的 `<your-username>` 为占位，请替换为实际用户名；示例路径 `/Users/<your-username>/secure/`）：

```bash
mkdir -p /Users/<your-username>/secure
keytool -genkeypair -v \
  -keystore /Users/<your-username>/secure/netsight-mr-release.jks \
  -alias netsight-mr \
  -keyalg RSA -keysize 2048 \
  -validity 10950 \
  -dname "CN=<operator-name>, OU=Dev, O=<operator-entity>, L=<city>, ST=<province>, C=CN"
```

- `-validity 10950` 天约 30 年，满足 PICO/Android "keystore 有效期建议 ≥25 年"的要求。
- keystore 与 key 均使用 ≥16 位随机强密码；密码存入密码管理器；keystore 文件做离线备份（加密 U 盘/离线副本）。**keystore 丢失且无法恢复时，所有后续更新只能联系 PICO 支持（Freshdesk 工单）换签**。
- 该证书指纹需登记到发布记录，并在每次出包后用 `apksigner verify --print-certs` 核对一致。

### 6.3 配置 Gradle 使用 Release 签名（本地文件，不提交）

新建 `/Users/ln/Developer/Personal/netsight-mr/android/keystore.properties`：

```properties
storeFile=/Users/<your-username>/secure/netsight-mr-release.jks
storePassword=<strong-store-password>
keyAlias=netsight-mr
keyPassword=<strong-key-password>
```

在 `/Users/ln/Developer/Personal/netsight-mr/.gitignore` 增加：

```gitignore
*.jks
*.keystore
keystore.properties
```

将 `android/app/build.gradle.kts` 的 `release` 块改为读取该文件并使用专属签名（示意，实际改动在执行阶段进行；本文档不直接改仓库）：

```kotlin
import java.util.Properties
import java.io.FileInputStream

val keystoreProperties = Properties().apply {
    val f = rootProject.file("keystore.properties")
    if (f.exists()) load(FileInputStream(f))
}

android {
    signingConfigs {
        create("release") {
            if (keystoreProperties.containsKey("storeFile")) {
                storeFile = file(keystoreProperties["storeFile"] as String)
                storePassword = keystoreProperties["storePassword"] as String
                keyAlias = keystoreProperties["keyAlias"] as String
                keyPassword = keystoreProperties["keyPassword"] as String
            }
            enableV1Signing = false   // minSdk 32 (Android 12L)，无需 v1
            enableV2Signing = true
            enableV3Signing = true
        }
    }
    buildTypes {
        debug { isMinifyEnabled = false }
        release {
            isMinifyEnabled = false
            signingConfig = signingConfigs.findByName("release")
                ?: signingConfigs.getByName("debug") // 仅在无 keystore 的 CI/侧载环境回退
        }
    }
}
```

注意：若走 **Vibe Lab** 通道，平台要求仓库不得含 keystore/签名密码，且 Android Spatial 构建脚本"不配 release 签名（保留配置也须在 keystore 缺失时构建成功）"、由平台统一签名。上面的"缺失即回退 debug"写法同时满足两条通道；但**正式商店与 Vibe Lab 是否共用同一应用记录与签名链，须先工单确认**（见第 7 节风险 R1）。

### 6.4 构建 Release APK

```bash
cd /Users/ln/Developer/Personal/netsight-mr/android
./gradlew clean :app:assembleRelease --no-daemon
# 产物：/Users/ln/Developer/Personal/netsight-mr/android/app/build/outputs/apk/release/app-release.apk
```

工具链口径（与平台 Vibe Lab 硬要求兼容）：AGP 8.13.2 / Gradle wrapper 8.13 / Kotlin 2.1.20；运行 Gradle 的 JDK 用 17 或 21（CI 现为 JDK 21）；Java/Kotlin 字节码目标 11 ≤ 云端 JDK 17 上限；`compileSdk/targetSdk = 35`、`minSdk = 32`、`abiFilters = arm64-v8a`。

### 6.5 16 KB 对齐校验（PICO 判据 + Android 官方方法）

仓库 `make build-android` 已内置 zipalign 校验（Makefile:47-51，自动查找 `$ANDROID_HOME/build-tools` 下最新 zipalign，对 debug/release 两个 APK 执行 `zipalign -c -P 16 4`）。换签名产物后需手动留证：

```bash
BT="$ANDROID_HOME/build-tools/37.0.0"   # 审计环境使用 build-tools 37；按本机实际版本替换

# (1) ZIP 对齐校验（-P 16 = 16KB 页对齐；-v 输出明细）
"$BT/zipalign" -c -P 16 -v 4 \
  /Users/ln/Developer/Personal/netsight-mr/android/app/build/outputs/apk/release/app-release.apk

# (2) 检查 APK 内每个 arm64-v8a .so 的 ELF PT_LOAD 段对齐（PICO 硬性判据：所有 LOAD Align >= 0x4000）
rm -rf /tmp/netsight-apk-check && mkdir -p /tmp/netsight-apk-check
unzip -q /Users/ln/Developer/Personal/netsight-mr/android/app/build/outputs/apk/release/app-release.apk \
  'lib/arm64-v8a/*.so' -d /tmp/netsight-apk-check
find /tmp/netsight-apk-check -name '*.so' -print0 | while IFS= read -r -d '' so; do
  echo "== $so"
  llvm-readelf -Wl "$so" | grep -E 'LOAD|Type'
done
# 期望：每个 LOAD 行的 Align 为 0x4000 (16384) 或更大（如 0x10000）；
# 本包当前唯一 native 库为 lib/arm64-v8a/libandroidx.graphics.path.so
```

若发现某 `.so` 的 LOAD 对齐 `< 0x4000`：升级 AGP ≥ 8.5.1 + NDK r28+（默认 16KB 对齐），或在 NDK 链接参数加 `-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384`，并检查 GNU_RELRO 段尾也落在 16KB 边界；也可设置 `packagingOptions.jniLibs.useLegacyPackaging=true` 压缩存放（本项目当前为 `false`，so 未压缩，判据以 ELF LOAD 为准）。注意 PICO Vibe Lab 当前 `warn` 策略下现役 4KB 页设备仅警告不中止，但报告不得宣称"16KB 兼容"；正式商店 PXRC 未列 16KB 强制项，本项目按 Android 16 基线与仓库既有闸门主动达标。

### 6.6 签名校验（v2/v3）

AGP 按 6.3 配置签名后直接验证：

```bash
"$BT/apksigner" verify --verbose --print-certs \
  /Users/ln/Developer/Personal/netsight-mr/android/app/build/outputs/apk/release/app-release.apk
# 期望输出包含：
#   Verified using v2 scheme (APK Signature Scheme v2): true
#   Verified using v3 scheme (APK Signature Scheme v3): true
#   Signer #1 certificate DN: CN=<operator-name>, ...
#   Signer #1 certificate SHA-256 digest: <新 release 证书指纹，登记存档>
```

若采用手动签名（顺序必须是先 zipalign 后 apksigner，因为 v2/v3 签名覆盖对齐后的内容）：

```bash
"$BT/zipalign" -P 16 -f 4 app-release-unsigned.apk app-release-aligned.apk
"$BT/apksigner" sign \
  --ks /Users/<your-username>/secure/netsight-mr-release.jks \
  --ks-key-alias netsight-mr \
  --v1-signing-enabled false \
  --v2-signing-enabled true \
  --v3-signing-enabled true \
  --out netsight-mr-0.2.0-release.apk app-release-aligned.apk
"$BT/apksigner" verify --verbose --print-certs netsight-mr-0.2.0-release.apk
```

### 6.7 包信息与权限终检

```bash
"$BT/aapt2" dump badging app-release.apk | grep -E "^package|application-label:|sdkVersion|targetSdkVersion|native-code"
"$BT/aapt2" dump permissions app-release.apk
```

期望：`package: name='dev.netsight.mr' versionCode='2' versionName='0.2.0'`（或按 6.8 调整）；`sdkVersion:'32'`、`targetSdkVersion:'35'`；`native-code: 'arm64-v8a'`；权限仅 `android.permission.INTERNET`、`android.permission.ACCESS_NETWORK_STATE` 与 AndroidX 内部权限。

### 6.8 版本号策略

- `versionName` 采用语义化版本：当前 `0.2.0`。商店首发建议与 GitHub Release 对齐保留 `0.2.0`（0.x 表示工具仍在迭代）；若团队认为已达正式上架质量，可将 Android `versionName` 改为 `1.0.0`（需同步 `android/vibelab.yaml` 与商店文案；bridge 独立版本 `0.2.0` 不强制同步）。
- `versionCode` 单调递增、**每一次上传 PICO 控制台的构建 +1，绝不复用**。平台规则：versionCode 必须严格高于该应用在所有渠道已存在的版本号。当前仓库为 `versionCode = 2`：
  - 若 `dev.netsight.mr` 从未上传过 PICO 控制台（含 Vibe Lab/测试渠道），首包可使用 `2`；
  - 若已通过任何渠道上传过 versionCode 2，则商店首包必须用 `3` 或更高。
- 每次更新必须填写 Release Note（正式商店 ≤8000 字符且与实际变更一致、不含链接/误导；Vibe Lab ≤1000 字符）；Vibe Lab 更新还要求仓库或 Commit ID 至少一项变更且版本名不同。
- 签名证书永久一致；PICO 上传后会对所有应用做统一平台签名（仅用于平台分发标识）；若开启"应用加固"，平台解包→加固 `.so`→重打包会变更签名且开关开启后不可更改。本应用无 OIDC/Entitlement/社交等绑定开发者签名指纹的服务，加固影响面小，但建议首发**暂不开启加固**以减少变量；如开启，须在加固后完整回归并工单确认对 PICO Spatial SDK 相关服务的影响。
- GitHub Release 侧：修复签名后应重新构建并发布 release 签名 APK（或在 v0.2.0 Release 说明中明确旧 APK 为 debug 签名侧载包），避免公开分发物与商店身份不一致。

---

## 7. 风险与待办（按优先级）

### 7.1 发布阻断项（P0，不闭环不应提审）

1. **Release 签名身份缺失（审计头号阻断）**：当前 `app-release.apk` 与 GitHub v0.2.0 APK 均用本机 Android debug 证书签名（SHA-256 `98b0045e…01806b5`），Gradle release 块硬编码复用 debug signingConfig。必须按第 6 节生成专属 keystore（占位路径、≥25 年有效期、强密码、离线备份）、配置 v2+v3、验证证书指纹并永久保管；同时把 `*.jks/*.keystore/keystore.properties` 加入 `.gitignore`。
2. **合规主体、隐私托管与中国资质口径未闭环**：需完成 CN/Global PICO 账号与组织认证（CN 个人身份证可自助），确定与隐私政策一致的运营主体（个人 vs 公司；注意公开仓库为 MIT、版权行为 "NetSight MR Contributors"、GitHub 用户 `Boulea7`）；托管中英双语隐私政策 URL（CN 链接须大陆可稳定访问并写明存储地点）与用户协议；就控制台"软件版权/应用备案/游戏版号/特殊行业资质/安全评估报告"字段对工具类个人/开源应用的必填条件提交工单或邮件（`picodevsupport.freshdesk.com` / `pico-devcenter@bytedance.com`）取得书面口径；建议同步申请软著、按工信部要求办理 App 备案。
3. **商店素材与真机验收缺失**：Space Pro 三层分层图标（`icon_bg/icon_fg2/icon_fg3` + SDF）、1024 图标、两张海报、4–7 张 2560×1440 截图、≤3 个真机视频均未制作；PXRC 性能/稳定性（≥72FPS、45/60 分钟热稳、冷启动 5s/10s、45 分钟无崩溃、Home/透视/重置/菜单键、手柄手势切换）无真机证据；且审核员需要可复现的 bridge+隧道+测试设备环境与审核备注，否则核心功能不可体验，是最常见拒审点。

### 7.2 通道与签名链决策（P1）

- **R1 正式商店 vs Vibe Lab 签名/应用记录关系未核**：正式商店上传开发者自有签名 APK、PICO 再做平台统一签名；Vibe Lab 不接受 APK、由平台云打包并统一签名（仓库不得含 keystore）。若先经 Vibe Lab 发布同一包名，再向正式商店上传自有 keystore 包，可能触发"签名证书一致"校验。提工单确认：两条通道是否同一应用记录、更新签名如何衔接；在确认前建议**先走测试渠道（300 人）+ 正式商店自有 keystore 主线**，Vibe Lab 作为 CN 创意验证并行但不抢先建立签名链。
- **R2 设备矩阵/minSdk**：minSdk 32 与上传页"含 PICO 4/Neo3 → minSdkVersion=29"口径需在控制台实测；若要覆盖 PICO 4/Neo3 需降 minSdk 至 29 并回归 PICO Spatial SDK 6.3.4 与 security-crypto alpha；Space Pro 在控制台设备选项的正式条目与分层图标要求一并确认。
- **R3 中国区 IAP 口径冲突**（审核标准页"大陆暂不支持 IAP/DLC" vs IAP 文档/落地页宣传）：本应用免费无 IAP，当前不阻断；未来商业化前必须工单确认并走 PICO IAP + Entitlement（P2001），不得用外部解锁机制。

### 7.3 开源许可与第三方合规（P1）

- **PICO Spatial SDK 6.3.4 为专有许可**：AAR 内无 LICENSE 文件，清单内嵌 PICO 保密/版权声明（禁止未经书面许可传播或复制材料）。应用通过官方 Volcengine Maven 依赖并经 PICO 商店分发属于 SDK 的预期使用方式，但需：① 阅读并遵守 PICO Spatial SDK 许可协议中关于分发、署名、再分发的条款；② 在应用内"开源许可/关于"页补充 PICO SDK 声明及全部 Apache-2.0/BSD-3/MIT/ISC 组件清单（当前 `android/app/src/main/assets/licenses/` 仅打包 Lucide 许可）；③ 发布含第三方许可的 NOTICE。项目自身 MIT 许可不覆盖 PICO 专有 SDK，二者不冲突，但 APK 整体分发须同时满足 PICO 条款。
- 测试依赖 JUnit 4.13.2（EPL-1.0）仅在 `test` 配置，不进入 APK，无分发义务；Go 的 `x/crypto`、`x/sys`（BSD-3）、React/WebSpatial（MIT）、Lucide（ISC/Feather MIT）许可文本需随分发保留（Lucide 已在 Android 与 web 两处保留）。
- 若使用 Vibe Lab：表单要求如实填写 **AI IDE 与主要 AI 模型**（面向用户展示）、队友 ≤3、内容标签 ≤10；提交时附完整 40 位 Commit ID（`git rev-parse HEAD`），一个仓库只放一个应用、根即工程根、单文件 <100MB；私有库需配置平台 Deploy Key。

### 7.4 产品安全与体验加固（P2，不阻断提审但建议在审核前处理）

- bridge 默认监听 `0.0.0.0:9477` 且 CORS 为 `*`：数据/动作路由已有 scoped Bearer 令牌、自动配对 loopback 锁定、6 位码限速；但 `/api/v1/health` 无鉴权（泄露 hostname/bridge_id/设备计数），配对码打印到 stdout。建议文档明确"仅在可信网络或反向隧道中使用"，后续版本考虑默认绑定 loopback、health 最小化、配对码日志脱敏。
- Android `network_security_config.xml` 仅允许 `127.0.0.1/localhost/::1` 明文，而配对向导支持手动 `http://<LAN-IP>:9477`——该直连明文路径会被平台配置阻止；受支持路径是 `adb reverse`/SSH 隧道。建议在向导中明确提示，避免审核员按 LAN IP 填写后连接失败（审计观察 3）。
- WebSocket/MJPEG 令牌经 URL query 传递（`?token=`），应用/bridge 无 HTTP 日志中间件，暴露面有限；后续可改为 WS 子协议/头或短期票据。
- bridge `credentials.json` 为明文 JSON（0600 权限）；隐私政策已如实说明存储位置与权限；可在后续版本增加加密。
- `LanRadarDiscovery` 申请 MulticastLock 但未声明 `CHANGE_WIFI_MULTICAST_STATE`（失败被吞、NSD 仍工作）：补权限声明或移除该锁。
- release 未开 R8/minify（`isMinifyEnabled = false`）：不影响审核；若后续开启，需为 kotlinx.serialization 与 PICO SDK 补 keep 规则并全量回归。
- 真机专项：按 PXRC 完成 72FPS 帧率（视频解码 + 多面板 + 1s WS 遥测场景重点测）、Space Pro 60 分钟热/电、冷启动、45 分钟稳定性、系统键与安全模式（Spatial/VR/MR）、简中语言完整性；录屏/截图功能不得被应用阻断（R4003）。

### 7.5 提交执行清单（顺序）

1. 注册 CN + Global PICO 开发者账号，完成组织/个人资质认证（约 1 工作日），确定运营主体与联系邮箱。
2. 托管中英隐私政策与用户协议（替换本文占位符），确认 CN URL 大陆可访问、主体一致。
3. 申请软著；就资质字段与签名/通道关系提工单并留存书面答复。
4. 按第 6 节生成 release keystore、改 Gradle 签名配置、出包、完成 v2/v3 与 16KB 校验、`aapt2` 终检；版本号按 6.8 策略递增。
5. 制作第 5 节全部图标/海报/截图/视频并脱敏；完成真机 PXRC 自检与性能记录。
6. 在控制台创建应用（名称查重 `NetSight MR`），填写七类信息、上传素材与 APK、填隐私 URL（CN/EN 分字段）、Global 走 IARC、CN 等待 PICO 分级。
7. 先加测试用户（每渠道 ≤300）做真机验收；准备审核备注与演示环境后提交正式审核（预留 5–7 工作日）。
8. CN 首次发布选某个周四 10:00（UTC+8）或"审核通过后尽快发布"；被拒后按审核报告逐项修复，避免频繁撤回；发布后核对商店各语言素材与包内图标一致、全系统至多一个图标。

---

## 附：本文档引用的关键本地证据路径

- 应用清单：`/Users/ln/Developer/Personal/netsight-mr/android/app/src/main/AndroidManifest.xml`
- 构建/签名/SDK：`/Users/ln/Developer/Personal/netsight-mr/android/app/build.gradle.kts`（包名 9/13 行、版本 16-17 行、min/target 10/14-15 行、abi 20 行、debug 签名复用 37-39 行、Compose 排除 105-112 行）
- 对齐校验：`/Users/ln/Developer/Personal/netsight-mr/Makefile:47-51`；`.gitignore:12-13,35`
- 网络与权限行为：`.../kotlin/dev/netsight/mr/network/NetDeckBridgeClient.kt`、`LanRadarDiscovery.kt`（MulticastLock 224-229）、`.../ui/HardwareVideoPlayer.kt`、`.../network/MjpegFrameDecoder.kt`、`.../network/SecureBridgeTokenStore.kt`
- 空间/传感器：`.../spatial/SpatialTrackingController.kt`（no-op 相机桩 54-65、锚点 209-319、传感器 runCatching 355-358）
- Bridge：`/Users/ln/Developer/Personal/netsight-mr/bridge/internal/server/server.go`（路由 72-88、health 160-178、pair/auto 196-213、CORS 99-124、鉴权 981-1011）、`bridge/internal/pairing/pairing.go`、`bridge/internal/store/store.go`、`bridge/internal/telemetry/telemetry.go`、`bridge/cmd/netdeck-bridge/main.go`
- 商店通道清单：`/Users/ln/Developer/Personal/netsight-mr/android/vibelab.yaml`
- 平台要求来源 URL 与本地调研：见任务输入《PICO 官方发布要求核查清单》第 12 节主要来源 URL，及 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-dev-account.md`、`monetization.md`、`pico-official-dev.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/DISTRIBUTION_AND_STORE.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit/internal/system/preflight.go`
