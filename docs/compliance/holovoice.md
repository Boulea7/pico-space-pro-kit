# HoloVoice XR — PICO 上架合规文档

- 文档日期：2026-12-04
- 适用应用：**HoloVoice XR**（PICO 一体机实时语音字幕 / 翻译工具）
- 应用仓库：`/Users/ln/Developer/Personal/holovoice-xr`（审计时 HEAD `4b3400c`，工作区干净；远端 `https://github.com/Boulea7/holovoice-xr`；根 `LICENSE` 为 MIT，Copyright (c) 2026 Boulea7 and HoloVoice XR Contributors）
- Android 包名：`dev.holovoice.xr`（release）；debug 变体为 `dev.holovoice.xr.debug`；当前 `versionCode=1`、`versionName=0.1.0`
- 平台依据：2026-12-04 对 PICO 中国区（`developer-cn.picoxr.com`）与全球站（`developer.picoxr.com`）现行文档的逐页核查（清单中以 `[CN]`/`[EN]` 标注出处，URL 见文末）
- 应用事实依据：同日只读隐私/安全审计（Manifest、Gradle、Kotlin 调用点、网络端点、存储、依赖、签名产物），并对权限调用时机等关键点做了源码复核
- 状态约定：**✅** 已有事实满足；**❌** 未满足或阻断项；**待定** 需人工操作、工单书面确认或真机验证
- 占位符：`<operator-entity>`（运营主体全称，须与 PICO 开发者组织认证主体、隐私政策主体三者一致）、`<contact-email>`（联系邮箱）、`<effective-date>`（政策生效日期）、`<city>`/`<province>` 等在提交前替换
- 边界：本文只陈述审计与仓库中已存在的能力；标注为待办的能力不得写入商店文案或作为隐私政策的既成事实

---

## 1. 上架前核对表

### 1.1 账号、主体与协议

| # | 核对项 | 状态 | HoloVoice 现状（审计事实） | 平台要求与出处 |
|---|---|---|---|---|
| 1 | 中国区开发者账号（手机号注册 `developer-cn.picoxr.com`） | 待定 | 审计未涉及账号注册状态，需人工确认/注册 | 双区物理分流，第一步选区域后商店分区、结算、内容标准随之确定。[CN] 注册开发者帐号 |
| 2 | 全球开发者账号（邮箱注册 `developer.picoxr.com`） | 待定 | 同上 | [EN] Create a developer account |
| 3 | 创建组织并完成主体资质认证（约 1 个工作日） | 待定 | 仓库版权署名 `Boulea7 and HoloVoice XR Contributors`，与认证主体的对应关系待确定；**隐私政策主体必须与运营主体一致** | CN 个人凭身份证即可（无需对公验证）；企业需统一社会信用代码/营业执照+对公验证；资质通过后开发者类型/姓名/主体全称/资质编号锁定不可改。[CN] 管理组织 |
| 4 | 签署开发者协议 | 待定 | 应用为免费开源（MIT），无付费分发；仍需接受平台开发者协议 | CN 个人付费时在线签《PICO 开发者产品分发协议》；全球适用《Pico App Developer Terms》（2024-12-12 版，新加坡法、SIAC 仲裁）。[CN] 签署分发协议；[EN] Terms |
| 5 | 收款信息 | ✅/N/A | 当前无付费应用、无 IAP、无内购 | 仅收费应用需要（CN 个人填抖音 UID+实名银行卡；企业对公；海外电汇）。[CN] 应用分发概览 |
| 6 | 付费校验 Entitlement Check / 禁止自有解锁机制 | ✅/N/A | 无许可证密钥、无外部解锁链接、无 IAP 代码；应用完全免费 | 付费应用必须开启 Entitlement Check（PXRC P2001 强制）；应用内解锁必须走 PICO IAP，不得用密钥/外链/二维码/短信解锁。免费应用建议开启。[CN] 发布正式应用 · PXRC P2001 |
| 7 | 提工单确认中国区资质字段口径 | ❌ 待定 | 控制台"模块 6：政策合规"存在字段：隐私政策链接、软件版权、应用备案、游戏版号、IARC 内容分级、特殊行业资质、应用安全评估报告；各字段必填条件/适用类目公开文档未说明 | PICO 内容准则仅原则要求"按政策法规办理对应资质证书"；公开文档无逐项材料清单。需工单（Freshdesk）或 `pico-devcenter@bytedance.com` 取得书面口径。[CN] 中国大陆内容准则-应用资质 · 编辑应用信息 |

### 1.2 安装包硬性技术要求

| # | 核对项 | 状态 | HoloVoice 现状 | 平台要求与出处 |
|---|---|---|---|---|
| 8 | 仅 64 位 `arm64-v8a` | ✅ | `build.gradle.kts` 中 `ndk.abiFilters += listOf("arm64-v8a")`；审计确认 APK 仅含 `lib/arm64-v8a/`（sherpa JNI 24.9MB + `libandroidx.graphics.path.so`） | PXRC R1002 强制 √；2025-07-01 起首次提交必须 64 位，2025-10-20 起首次提交和更新都必须 64 位。[CN] PXRC · 上传版本 |
| 9 | 包名合法、跨版本跨渠道一致 | ✅ | `dev.holovoice.xr`，不在平台保留前缀黑名单（`com.epicgames.*`、`com.unity.*`、`com.DefaultCompany.*`、`com.test.*`、`com.vr.*`、`com.xr.*` 等）；`.debug` 后缀只在 debug variant | 包名以打包时 applicationId 为准，跨版本/渠道完全一致；禁止模板/厂商保留前缀。[CN] 上传版本-重要提示 |
| 10 | versionCode 严格递增、versionName 同步 | 待定 | 当前 `versionCode=1 / versionName=0.1.0`，从未提交商店；策略见 §6.7 | versionCode 必须高于该应用在所有渠道已存在版本；更新必须填 Release Note。[CN] 上传版本 |
| 11 | Release 签名证书（自有 keystore、永久一致） | ❌ 阻断 | 仓库**无 signingConfig、无 keystore**；`assembleRelease` 产出 `app-release-unsigned.apk`（约 35MB，`apksigner verify` 不通过）；debug 包用 AGP 标准 debug 证书（DN `C=US, O=Android, CN=Android Debug`，SHA-256 `98b0045e…01806b5`），绝不能用于提审；GitHub Release 的签名产物在仓外，无法从树内验证 | 所有开发者必须对 release 数字签名；所有更新必须用同一证书；换签名需联系 PICO 支持。[CN] 关于应用签名 |
| 12 | 签名方案 v2/v3 | 待定（待配置+复验） | 现状 release 未签名；debug 包仅 V2 | PICO 签名文档未点名 v2/v3，只要求签名与证书一致并链接 Android 文档；Android 官方建议 v1→v2→v3 全签；PICO OS 6 真机为 Android 16，实践显式启用 v2+v3（minSdk 32 时 v1 可不开）。PICO 是否强制：未核。[EN] Android APK 签名方案 · apksigner |
| 13 | 禁止 `android:sharedUserId` | ✅ | 唯一源 Manifest（113 行）无 `android:sharedUserId` | PICO 上架前检查 Manifest，发现即提示数据泄露风险。[CN] 关于应用签名-安全建议 |
| 14 | targetSdk ≥ 23 与设备 minSdk 矩阵 | ✅/待定 | `compileSdk=35、targetSdk=35、minSdk=32`，满足 R5002（≥23）；minSdk 32 满足"仅 PICO 4 Ultra → minSdk ≤34"档；若勾选含 PICO 4 / Neo3（页面口径 `minSdkVersion=29`）则当前 minSdk 32 不满足，需降到 29 并回归 PICO Spatial SDK 6.3.4 | 上传表单按所选设备限定 minSdk：含 PICO 4/Neo3 → 29；仅 PICO 4 Ultra → ≤34；企业商店对应 4E/Neo3 Pro/Neo3 Eye 与 4 Ultra E。[CN] 上传版本 |
| 15 | PICO Space Pro 设备条目与分层图标 | 待定 | 已具备三层图标源文件与 SDF（见 §5）；应用定位即面向 Space Pro（README 首行） | R1001 强制：支持 Space Pro 的应用必须满足分层图标设计；但上传页"支持设备"列表今日仍只列 PICO 4 Ultra/4 Pro/4/Neo3，未列 Space Pro（商店详情页已列入 Supported Platforms）。以控制台当日选项为准，必要时工单确认。[CN] PXRC R1001 · 应用图标与分层设计 |
| 16 | 16 KB 页对齐 | 待定（命令复跑留证） | `build.gradle.kts` 设 `packaging.jniLibs.useLegacyPackaging=false`，注释与 README 声称 sherpa-onnx 2.0.3 静态 AAR（含 ONNX Runtime ≥1.24.4）已验证 `0x4000` ELF PT_LOAD 对齐；审计未执行校验；CI 有 zipalign/图标等检查 | Vibe Lab 判据：每个 `arm64-v8a` `.so` 所有 PT_LOAD 对齐 ≥ `0x4000`，另跑 `zipalign -c -P 16`；现役 PICO 设备实测 PAGE_SIZE=4096，低于阈值仅 warn；Store PXRC 未列 16KB 项；本项目既有预检闸门（`/Users/ln/Developer/Personal/pico-space-pro-kit/internal/system/preflight.go`）按 `p_align < 0x4000` 拦截。校验命令见 §6.6。[CN] Vibe Lab 提交要求-硬性规则 6 · Android 16 KB page sizes |
| 17 | 包体与资源大小 | ✅ | release unsigned APK 约 35MB、debug 约 60MB；无 OBB；模型不随包（见 #18） | 审核标准页：APK ≤4GB、单资源 ≤4GB 且 ≤10 个；上传入口：APK ≤3GB、1 个 OBB ≤4GB、资源区总数 ≤30。按 APK ≤3GB 准备。[CN] 应用信息审核标准 · 上传版本 |
| 18 | 语音模型分发（核心功能可用性） | ❌ 阻断 | 五个 ONNX 模型（TEN-VAD、Silero VAD v5、X-ASR 流式中英、SenseVoice 中英日韩粤、CAM++ 声纹）**不入库**（`.gitignore` 含 `*.onnx`，CI 禁止跟踪 `*.onnx/*.aar`）、**不内置 APK**、代码中无应用内下载；现靠 `scripts/push-offline-models.sh` 经 ADB 推送到 `Android/data/dev.holovoice.xr/files/models` 等目录 | 审核员环境无法 ADB 推送模型 → 默认 Tier 1 离线转写/声纹在审核时不可用，可能以"功能不可用/崩溃"拒审。必须在提审前落地：(a) 模型随 APK 打包（`noCompress` 已含 `.onnx`，注意 3GB 上限与资源规则）；或 (b) 应用内首启下载（中国大陆可访问的托管 + 完整性校验）。约 1.1GB 的腾讯 HY-MT1.5 翻译模型为可选，不建议随包 |
| 19 | 安全与代码合规 | ✅/待办 | 无病毒木马/暗中监控/窃取数据；无热修复或可执行代码加载 SDK；依赖为 AndroidX/OkHttp/Kotlin 协程与序列化、PICO Spatial SDK、sherpa-onnx AAR；`network_security_config.xml` 全局 `cleartextTrafficPermitted="false"`，仅 `127.0.0.1/localhost` 放行明文，debug 额外信任用户 CA；`allowBackup="false"` | 不得含恶意代码/非公开 API/热修复 SDK；不得频繁静默联网；不得未授权强制启动系统服务。[CN] 应用信息审核标准-应用安全 |
| 20 | 不依赖其他厂商中断型服务 | ✅/待定 | 无 Firebase/Cloud Messaging/OneSignal；无第一方遥测/分析/崩溃/广告 SDK；云端 ASR/翻译（OpenAI/Deepgram/火山/DeepL）均为用户在设置中自行填写密钥、主动选择的可选层级，无密钥时不发起；默认离线 Tier 1 无语音网络出口 | PXRC R9002 强制 √（点名 Firebase/FCM/OneSignal 等）；CN 账号/配套服务须境内可访问（R9001/R9004）；CN 游戏服务器须在大陆且数据不互通（R10002）。本应用无账号系统、无自建游戏服务器；审核备注需写明"云端为用户自配可选服务"。[CN] PXRC |
| 21 | 非套壳/非模板/非聚合 | ✅ | 原生 Kotlin + Jetpack Compose + PICO Spatial Compose 6.3.4 的完整空间应用，含音频管线、声纹、锚定、导出、深链等自有实现 | 禁止简单打包网站/套模板/内容聚合/罗列链接/换皮；不得提交隐藏违规或上架热更。[CN] 应用信息审核标准-基本内容要求 |
| 22 | 帧率与性能硬指标 | 待定（真机自测留档） | 仓库有 SM8850P 离线基准文档（`docs/SM8850P_OFFLINE_BENCHMARKS.md`），但审计未取得 PXRC 口径的帧率/热/启动数据 | 游戏/交互应用稳定 ≥72 FPS；媒体类 ≥60；Early Access ≥60（R3001）；满电连续运行 Neo3/PICO 4 系列 45 分钟、Space Pro 60 分钟无低电/过热警告（R3002）；45 分钟无崩溃/卡死/花屏（R3003）；冷启动 5 秒内出 VR/Loading、10 秒内进主菜单（R3004）。[CN] PXRC |
| 23 | 系统能力与交互检查项 | 待定（真机逐项过） | README 确认"暂停会关闭麦克风输入"（对应 Home 暂停保进度方向）；未发现截屏/录屏阻断代码；眼动/手势/MR 等特性按实际使用勾选 | R4001 Home 键暂停返回保进度；R4002 摘头显继续；R4003 截屏录屏不阻断；R4005 双击右侧面板快速透视；R4006 长按 Home 重置视角；R7001 菜单键呼出菜单；R9007 默认语言匹配系统且 CN 需完整简体字库。[CN] PXRC |
| 24 | 语言与本地化一致性 | 待定 | 应用以中文为主（界面字符串、README、文档）；审计未验证全量 UI 英文完整性；识别模型覆盖 zh/en/ja/ko/yue 不等于界面本地化 | CN 渠道需简体中文名称/截图/介绍与完整汉化；非 CN 渠道至少英语；应用内支持语言须与元数据一致否则拒审；控制台支持 16 种语言。[CN] 编辑应用信息 · PXRC R9007 |
| 25 | 隐私政策与用户协议 URL | ❌ 待办 | 尚无托管政策；本文 §3 为可定稿草案；表单另有"使用协议（用户协议）"URL 必填项 | 上线必须提供可访问、与应用一致的隐私政策；必须说明数据存储地点；政策主体与运营主体一致；CN 渠道填中文 URL、非 CN 填英文 URL；政策展示在商店详情页。2023-04-03 后无中文隐私协议直接拒发中国商店。[CN] 应用信息审核标准-隐私政策 · 中国大陆内容准则 |
| 26 | 权限最小化（PXRC R5001） | ❌/待办 | Manifest 共 11 条 `uses-permission`；其中 `ACCESS_NETWORK_STATE`、`CHANGE_WIFI_MULTICAST_STATE` 第一方代码无调用；`com.picovr.permission.HAND_TRACKING` 无第一方调用；`POST_NOTIFICATIONS` 已声明但代码从未申请运行时权限（详见 §2） | 只申请最小且与功能相关的权限；不得申请头显不支持的权限；PICO 明确列举可申请：存储空间、位置、麦克风、电话、通讯录、相机；功能使用时才弹窗。[CN] PXRC R5001 · 中国大陆内容准则-用户隐私 |
| 27 | 年龄分级 | 待定 | 无暴力/色情/血腥/恐怖、无社交聊天、无 UGC 公开、无付费、无抽奖；定位效率工具 | CN 无需问卷，PICO 按内容评定 8+/12+/16+（8+ 禁止与陌生人自由交流互动）；全球所有应用必须走 IARC 问卷（免费），内容更新影响分级须重填。[CN] 应用信息审核标准-应用分级 · [EN] App Information Review-Ratings |
| 28 | 中国区资质、未成年人、UGC | 待定 | 无账号注册、无实名体系、无公开 UGC（字幕为本地语音转写与用户自行导出）；应用分类应为"应用/工具"而非游戏 | 游戏类须实名+防沉迷、版号；UGC（昵称/简介/评论/上传）须内容检测与举报能力，缺失拒发中国商店；非儿童类应用名称/素材不得含"适合儿童/幼儿"。工具类是否触发需工单确认（见 #7）。[CN] 中国大陆内容准则 |
| 29 | 商店素材与文案 | 待定/部分就绪 | 已有图标三层源文件、方形/宽幅海报、5 张媒体截图与 1 个 v0.2.0 展示视频（Release 资产）；规格与数量需按 §5 补齐/压缩/重录 | 图标 1024²；宽幅海报 2560×1440；方形海报 1024²；详情截图 4–7 张 2560×1440；视频 ≤3 个 MP4 1080p/1440p ≤100MB；表单图片均 ≤2MB。[CN] 编辑应用信息 · 应用信息审核标准 |
| 30 | 测试渠道与测试账号 | 待定 | 无登录/资产系统，预计无需测试账号；可选用 Alpha/Beta 渠道（每渠道 ≤300 人，区域隔离，CN 开发者只能邀 CN 用户） | 需登录应用须提供空白+高级测试账号；本应用在审核备注中说明"无账号、默认离线可用（模型随包/下载后）"。[CN] 使用测试渠道 · 发布正式应用 |
| 31 | 提交流程与发布窗口 | 待定 | 尚未创建应用 | 审核 5–7 工作日、工单 1–3 工作日；PICO 商店每周四（UTC+8）批量发布；**中国大陆消费者商店首次发布只能选某个周四 10:00（UTC+8）**；提交后须等该版本审核通过才能创建新正式版本；频繁撤回降低优先级。[CN] 发布正式应用 |
| 32 | Vibe Lab 极速通道（可选，仅 CN） | 待定 | 需 GitHub 仓库 + 完整 40 位 Commit ID + 平台云打包统一签名；仓库单文件 <100MB（sherpa AAR 约 40MB ✅）；AGP 8.13.2/Gradle 8.13/JDK17 目标/targetSdk 35/仅 arm64/单 Application module 均符合；但 `*.onnx` 不入库同样导致云包缺模型；仓库不得含 keystore/密码（当前无） | Vibe Lab 不接受 APK 直传、平台统一签名；Android Spatial 走自动打包审核+人工，约 24 小时可见；表单字段与素材口径见 §5/§7。[CN] Vibe Lab 发布指南 · 提交要求 |

### 1.2 核对结论

- **可直接进入准备的技术基线**：单一 arm64、合法包名、SDK 等级、无 sharedUserId、包体、明文流量配置、原生应用形态、权限与功能的对应关系总体清晰。
- **四个阻断项**：#11 release 签名缺失、#18 模型分发缺口、#25 隐私政策/用户协议托管、#7/#28 中国区资质书面口径。
- **两个必须真机闭环的验证项**：#16 16KB 对齐复跑、#22/#23 PXRC 性能与系统能力自测。

---

## 2. 权限说明

唯一源 Manifest：`/Users/ln/Developer/Personal/holovoice-xr/android/app/src/main/AndroidManifest.xml`（113 行）。合并后的 Manifest 未新增任何 `uses-permission`（仅有自动生成的 `dev.holovoice.xr.debug.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`）。`android.permission.DUMP` 只作为 AndroidX `ProfileInstallReceiver` 的 `android:permission` 守卫出现，**不是**本应用申请的权限。`<uses-feature>` 中 `vr.headtracking`、`microphone`、`camera` 均为 `required="false"`。

索权时机已经源码复核：麦克风在用户点击"开始字幕"或"声纹注册"时按需申请（`HoloVoiceMainWindow.kt:77/232/443` → `LaunchActivity.requestMicrophonePermission()`）；相机由界面上独立的"授予相机"按钮触发（`HoloVoiceMainWindow.kt:147` → `requestCameraPermission()`）；`requestAllCorePermissions()`（麦克风+相机合并）**无任何调用方**，不存在启动即双弹权限的路径。

| 权限 | 用途（代码事实） | 触发时机 | 拒绝后的降级 | 合规处理 |
|---|---|---|---|---|
| `android.permission.INTERNET` | 全部网络套接字：OkHttp WebSocket 直连云端 ASR（OpenAI/Deepgram/火山，`DirectCloudAsrClient.kt`）、翻译 HTTP（`ClausePrefixTranslator.kt`）、daemon 客户端（`HoloVoiceDaemonClient.kt`）、头显入站伴侣 WS（`PhoneCompanionReceiver.kt:68`） | 普通权限，安装即授予；实际连接发生在用户选择云端/局域网层级或启动伴侣接收时 | 普通权限无法由用户单独撤销；无网络时默认 Tier 1 端侧离线（模型就绪）与本地功能可用，云端/局域网功能报连接失败；离线引擎就绪时控制器有 1 秒 PCM 重放环做短断连回退（README 架构说明） | 隐私政策列明所有端点域名；不携带 `ANDROID_ID`/IMEI 等设备标识（审计 API 扫描为空） |
| `android.permission.ACCESS_NETWORK_STATE` | Manifest 声明（L5）；第一方 Kotlin 中无 `ConnectivityManager`/`NetworkCallback` 使用 | 不触发弹窗（普通权限） | 无功能依赖 | **建议从 Manifest 删除**以满足 R5001 最小权限；删除后跑一次 release 构建与真机冒烟确认 |
| `android.permission.CHANGE_WIFI_MULTICAST_STATE` | Manifest 声明（L6）；第一方无 `MulticastLock`/`WifiManager` 使用；局域网发现实际用 `android.net.nsd.NsdManager`（`MdnsDaemonDiscovery.kt`，mDNS `_holovoice._tcp.`，走系统 NSD/UDP 5353） | 不触发弹窗 | 无功能依赖 | **建议删除**；NSD 发现不需要该权限 |
| `android.permission.RECORD_AUDIO` | 核心权限：16 kHz 单声道 PCM16 采集（`PcmAudioStreamer.kt`，`UNPROCESSED→CAMCORDER→MIC` 回退）；麦克风类型前台服务 `HoloVoiceAudioService`；声纹注册与 CAM++ 嵌入 | **功能入口按需申请**：点"开始字幕"（`HoloVoiceMainWindow.kt:77/443`）或"注册声纹"（`:232`）时经 `ActivityCompat.requestPermissions` 弹出；不在启动时申请 | 无法采集音频：实时字幕、转写、翻译输入、说话人区分、声纹注册均不可用；界面有授权引导与 `LaunchActivity.openAppSettings()` 跳转系统设置；已生成的字幕历史导出、设置浏览等不依赖麦克风的功能可继续 | 隐私政策逐项说明（CN 准则要求敏感权限逐项说明）；授权弹窗文案需说明用途；拒绝后不得反复弹（代码为按钮触发，符合"不得频繁索权"） |
| `android.permission.CAMERA` | 仅用于 Camera2 **人脸检测元数据**：人脸框、眼/嘴关键点、置信度、传感器时间戳（`CameraFaceTrackSession.kt:53,79-171`），驱动"说话人位置"自动空间定位；320×240 `YUV_420_888` 帧 `acquireLatestImage()?.close()` 后立即释放，**不保存像素、不编码、不上传**；原始相机图像能力仅 PICO 4 Ultra（系统 5.15+）/PICO OS 6 支持 | 用户在主界面点击独立的相机授权按钮（`R.string.perm_grant_camera`，`HoloVoiceMainWindow.kt:147`）启用自动定位时申请；与麦克风分开申请 | 自动人脸方位定位不可用；按 README 功能表，说话人字幕可改用**手动定位**；转写、翻译、声纹、空间锚点（眼动/手柄/头部）等不受影响 | 政策明确"只取人脸位置元数据、不取画面"；提审特性标签与实际勾选一致；非 Ultra/Space Pro 设备上能力检查（`PicoSpatialTrackingBridge.kt:141-161`）应优雅隐藏该入口 |
| `android.permission.FOREGROUND_SERVICE` | 声明 `HoloVoiceAudioService`（`exported="false"`，`foregroundServiceType="microphone"`），字幕采集期间保持进程与录音状态 | 用户开始字幕、控制器启动音频服务时（`HoloVoiceController.kt:724`） | 普通权限；若系统限制后台服务，长时间采集可能受影响（本应用以头显前台使用为主） | 与麦克风权限联动说明 |
| `android.permission.FOREGROUND_SERVICE_MICROPHONE` | Android 14+ 麦克风类型前台服务的类型权限（Manifest L10） | 随安装授予，与 `RECORD_AUDIO` 共同生效 | 缺失则麦克风 FGS 无法启动，效果同麦克风被拒 | 政策权限表中与 `RECORD_AUDIO` 合并说明 |
| `android.permission.POST_NOTIFICATIONS` | 用于麦克风前台服务的通知渠道与常驻通知（`HoloVoiceAudioService.kt:81-102`），向用户提示正在录音 | Manifest 已声明（L11），但**全仓 Kotlin 无 `requestPermissions(POST_NOTIFICATIONS)` 调用**（grep 零命中）；targetSdk 35 下 Android 13+ 需运行时申请，否则通知不显示 | 授权前 FGS 通知可能不可见（用户看不到录音状态/通知栏停止入口）；采集本身是否受影响需真机验证 | **待办（P1）**：在开始字幕启动 FGS 前申请该权限（可与麦克风授权同流程但分开请求）；拒绝时在应用内提供录音状态指示；政策说明通知仅用于录音状态 |
| `com.picovr.permission.SPATIAL_DATA` | PICO 运行时权限：PICO Spatial SDK 6.3.4 的空间容器、Full Stage、WorldAnchor、空间网格/场景理解（`HoloVoiceOsHooks.kt:58-69`、`SpatialAnchorEngine.kt`；Manifest meta `pico.spatial.use_experimental_api=1`） | 进入 Full Space 空间字幕/锚定功能时由 Spatial SDK 能力流程申请；第一方代码未直接调用 `requestPermissions`，**弹窗时机与拒绝回调需真机验证** | 空间锚点、WorldAnchor 持久化、Full Space 空间布局不可用；普通窗口模式字幕是否可用需真机确认 | 政策逐项说明空间数据内容（网格/锚点/位姿）与用途；锚点为应用私有（每应用 ≤1024 为平台文档口径） |
| `com.picovr.permission.HAND_TRACKING` | Manifest 声明（L15）；审计 grep 确认第一方**无 `HandTrackingProvider` 调用**；追踪桥仅使用 HMD/Eye/Controller provider | 若保留，由 PICO 追踪栈在相关能力初始化时申请（待真机确认） | 本版本无第一方手势交互，预期无功能影响 | **优先删除该声明**；若 PICO Spatial SDK `sense/tracking` 模块运行时强制要求，则保留、在政策中如实说明"供 PICO 空间追踪栈使用，本版本未提供手势交互"，并在控制台特性标签中如实勾选 |
| `com.picovr.permission.EYE_TRACKING` | PICO 运行时权限：`EyeTrackingProvider` 读取视线 yaw/pitch，用于 Gaze-Pin 视线锚定字幕（`PicoSpatialTrackingBridge.kt:205-221`） | 用户使用视线锚定放置字幕时申请（SDK 运行时权限）；需确认放置动作有捏合/按钮确认（官方隐私设计：未捏合确认前注视不应触发交互） | 视线锚定不可用；可改用头部/手柄指向与手动放置（代码含 HMD/Controller provider，具体回退路径需真机走查） | 政策说明眼动数据仅在内存中用于锚定、不持久化原始 gaze；提审 H1001–H1005 相关项时按实际实现准备 |

**与 PICO R5001 的对照**：平台明确允许申请的权限为存储空间、位置信息、麦克风、电话、通讯录、相机。本应用实际申请的敏感权限仅麦克风与相机（均在列举内且与功能一一对应）；三个 `com.picovr.permission.*` 为 PICO 空间能力专属运行时权限；**未申请存储、位置、电话、通讯录**——模型从应用专属目录读取、导出走系统 SAF（`ACTION_CREATE_DOCUMENT`），无需存储权限。所有危险权限均由具体功能入口触发，符合"未使用对应功能前不得提前弹窗索权"。

---

## 3. 隐私政策草案

> 说明：以下为可直接托管的草案 v0.1，需由 `<operator-entity>` 审核确认并替换全部占位符后，分别生成简体中文页面（CN 渠道"隐私政策"URL）与英文页面（非 CN 渠道 URL）。两个版本数据条目必须实质一致。政策中"发布版本将使用 Android Keystore 加密凭据"等承诺，对应 §7 中必须完成的安全整改项；若整改未完成，应改为如实描述现状（应用私有沙箱存储），不得写成已加密。

### 3.1 简体中文全文

# HoloVoice XR 隐私政策

**生效日期：`<effective-date>`　版本：v0.1（草案）**

HoloVoice XR（以下简称"本应用"）是一款运行于 PICO 一体机的实时语音字幕与翻译工具，由 **`<operator-entity>`**（以下简称"我们"）开发并运营。我们的联系邮箱为 **`<contact-email>`**。本政策说明我们如何处理您的信息。我们遵循《中华人民共和国个人信息保护法》《中华人民共和国数据安全法》《中华人民共和国网络安全法》《App 违法违规收集使用个人信息行为认定方法》《儿童个人信息网络保护规定》《移动互联网应用程序信息服务管理规定》等法律法规，按照合法、正当、必要和诚信原则处理信息。

**一、我们处理的信息及目的**

1. **麦克风音频**：当您点击"开始字幕"或"注册声纹"后，本应用通过头显麦克风采集 16 kHz 单声道语音 PCM 数据，用于实时语音识别、字幕生成、翻译输入与说话人区分。音频在内存中流式处理；Android 端**不录制、不写入音频文件**。在默认的"端侧离线"模式下，语音识别、声纹提取与说话人区分全部在您的头显本地完成，音频不离开设备。
2. **声纹与说话人信息**：为区分不同说话人，本应用在本地提取 192 维 CAM++ 声纹嵌入向量，并保存您为说话人设置的名称、颜色、角色以及字幕锚点坐标。声纹属于敏感个人信息；我们仅在您主动注册声纹时处理，且仅用于本机说话人分色显示。
3. **相机人脸检测元数据**：当您主动启用"说话人位置"功能并授予相机权限后，本应用仅使用 Camera2 输出的人脸检测元数据（人脸框位置、眼/嘴关键点、置信度、时间戳），用于把字幕投影到发言者所在方位。相机图像帧在获取后立即释放，**我们不保存任何画面像素，不进行人脸身份识别，不上传相机数据**。
4. **眼动、头部与控制器位姿**：为实现空间字幕锚定（包括视线锚定），本应用在内存中使用眼动朝向、头部与 6DoF 控制器位姿数值；除您主动保存的字幕锚点记录外，原始位姿数据不持久化。
5. **字幕文本与翻译内容**：包括识别文本、译文、说话人归属与时间戳。Android 端字幕历史保存在内存中；您可通过系统文件选择器主动导出为 SRT、VTT、Markdown 或 JSON 文件。导出缓存目录中的临时文件在 24 小时后自动清理。
6. **您自行配置的服务凭据**：若您选择使用云端识别/翻译或局域网伴侣，需要在设置中填写 OpenAI、Deepgram、火山引擎（豆包）、DeepL 等服务的 API 密钥，或与本机/局域网的 HoloVoice 伴侣服务配对（配对令牌）。这些凭据仅保存在您设备的应用私有存储中，用于向您指定的服务发起请求；我们不收集、不上传、不代为保管这些密钥。
7. **我们不收集的信息**：本应用**没有账号注册系统**，不收集姓名、手机号、邮箱、通讯录、通话记录、短信、位置信息、设备标识符（如 ANDROID_ID/IMEI/MAC/序列号）、已安装应用列表；不包含任何第一方统计分析、崩溃上报、广告或追踪 SDK；我们没有自己的业务服务器接收您的语音或字幕。

**二、信息的存储位置与期限**

1. 头显端数据存储于应用私有目录 `/data/data/dev.holovoice.xr/`（debug 包为 `dev.holovoice.xr.debug`）：
   - `shared_prefs/holovoice_xr_user_config_v2.xml`：您的配置与云端密钥/配对令牌（应用沙箱私有；发布版本将改用 Android Keystore 支持的加密存储）；
   - `files/holovoice_voiceprints.json`：声纹嵌入、说话人名称/颜色与锚点记录（原子写入）；
   - `cache/pending-transcript-exports/`：导出临时缓存，24 小时自动清理；
   - 语音模型位于应用专属外部目录 `Android/data/dev.holovoice.xr/files/models/` 或 `files/models/`。
   - 应用设置 `android:allowBackup="false"`，不参与系统云备份。
2. 若您使用桌面伴侣程序 `holovoice-daemon`（运行在您自己的 Mac/PC 上），数据存储于 `~/.local/share/holovoice/holovoice.db`（目录权限 0700、数据库文件权限 0600），包含说话人声纹、别名、字幕段落与配对令牌；模型缓存位于 `~/.cache/holovoice-models`。
3. **保存期限**：声纹与说话人记录、配置在您删除前或卸载应用前持续保存；头显字幕历史仅存于内存，退出应用进程后即清除（您主动导出的文件由您自行管理）；导出缓存 24 小时自动删除；桌面数据库由您自行管理，可通过删除数据库文件或卸载伴侣程序清除。
4. 所有数据存储于您的设备或您自己的局域网计算机中；我们不将上述数据存储于我们的服务器。

**三、信息是否离开设备，以及流向何处**

本应用提供四级计算路径，您可以在设置中选择：

1. **Tier 1 端侧离线（默认）**：语音识别（sherpa-onnx + 本地 ONNX 模型）、声纹、说话人区分均在头显本地运行；翻译默认指向本机回环服务 `127.0.0.1:8080`（您自行运行的本地翻译模型）。此层级**没有语音网络出口**。
2. **Tier 2 局域网伴侣**：音频与字幕通过局域网发送到您自己运行的 `holovoice-daemon`（默认端口 9488，mDNS 发现 `_holovoice._tcp`；局域网访问需 6 位一次性配对码换取的 Bearer 令牌，回环地址默认可信）；伴侣程序可按您的配置把音频转发给云端服务商。
3. **Tier 3 手机伴侣**：同一局域网内，您可用手机浏览器打开伴侣页面（由您的伴侣服务提供，页面无外部 CDN），手机麦克风音频送入字幕管线；头显自身另在 `:9490` 提供局域网 WebSocket 接收端点。请仅在可信家庭/办公网络使用。
4. **Tier 4 云端服务（完全可选，需您主动配置密钥）**：头显直接向以下您选定的服务商发送音频（PCM）或字幕文本：
   - OpenAI：`wss://api.openai.com/v1/realtime`（语音识别）、`https://api.openai.com/v1/chat/completions`（翻译）；
   - Deepgram：`wss://api.deepgram.com/v1/listen`（语音识别）；
   - 火山引擎/豆包：`wss://openspeech.bytedance.com/api/v3/sauc/bigmodel_async`（语音识别）、`https://ark.cn-beijing.volces.com/api/v3/chat/completions`（翻译）；
   - DeepL：`https://api.deepl.com/v2/translate` 与 `https://api-free.deepl.com/v2/translate`（翻译）。
   上述服务商作为独立数据处理者，对其接收的数据按其各自隐私政策处理；数据发送范围以您启用的服务为限。您可以随时在设置中清空密钥、切换回离线模式或停止相关功能。

应用网络安全配置禁止全局明文流量，仅允许 `127.0.0.1`/`localhost` 明文回环；与云端的通信使用 TLS/WSS 加密。

**四、第三方 SDK、模型与开源组件**

1. **PICO Spatial SDK 6.3.4**（PICO Immersive Pte. Ltd. 提供，专有软件，受 PICO SDK License Terms 约束）：提供空间容器、追踪、眼动、空间锚点等 XR 能力。通过该 SDK 收集的 XR 数据**不用于营销、广告或用户画像**。
2. **sherpa-onnx 2.0.3（Apache-2.0）与 ONNX Runtime（MIT）**：端侧语音识别与声纹推理原生运行库，随 APK 分发，推理数据不出设备。
3. **本地语音模型**：TEN-VAD、Silero VAD、sherpa-onnx 流式 Zipformer（中英）、SenseVoiceSmall（中/英/日/韩/粤）、3D-Speaker CAM++ 声纹模型，均在本地运行；模型许可随上游分发（FunASR/SenseVoice 与 3D-Speaker/CAM++ 为 Apache-2.0 系列许可，Silero/TEN 条款见 k2-fsa 分发说明）。
4. **可选翻译模型腾讯 HY-MT1.5-1.8B（GGUF）**：采用腾讯 HY Community License，**该许可排除欧盟、英国和韩国**；该模型不随商店 APK 分发，由您通过脚本自行获取。
5. 其他开源组件：AndroidX、OkHttp/Okio、Kotlin 协程与序列化（Apache-2.0）；Go 端 gorilla/websocket（BSD-2）、grandcat/zeroconf（MIT）、modernc.org/sqlite（BSD 风格）；Web 端 React 19（MIT）、WebSpatial SDK（MIT）；Python 端 sherpa-onnx、websockets、numpy 等。完整许可清单见应用内"开源许可"页面（发布版本提供）。
6. 本应用**不含**广告 SDK、数据分析 SDK、崩溃上报 SDK 或任何用于广告标识符（OAID/IDFA）的组件。

**五、权限清单**

本应用申请的权限及用途详见商店详情与应用内权限说明，摘要如下：麦克风（语音字幕/声纹，功能触发时申请，可拒绝）；相机（仅人脸位置元数据，独立按钮触发，可拒绝，拒绝后可手动定位）；眼动追踪、空间数据（PICO 运行时权限，用于视线锚定与空间锚点，可拒绝）；前台服务与麦克风前台服务类型（保证录音期间运行）；通知（录音状态提示，Android 13+ 运行时申请）；网络与网络状态（云端/局域网通信）。本应用不申请存储、位置、电话、通讯录权限。您可以随时在 PICO/Android 系统设置中撤回已授予的权限；撤回后对应功能不可用，但不影响其他功能。

**六、您的权利**

1. **查询与复制**：您可在应用内查看当前字幕与说话人列表，并通过导出功能获取 SRT/VTT/Markdown/JSON 副本。
2. **更正**：您可在说话人管理中修改说话人名称与颜色。
3. **删除**：您可在应用内删除声纹与说话人记录、清空配置；卸载应用将删除头显端全部数据；桌面数据库可由您直接删除。
4. **撤回同意**：在系统设置中关闭麦克风/相机/眼动/空间权限，或在应用设置中删除云端密钥、切换到离线模式，即撤回相应处理；撤回不影响撤回前基于同意的处理。
5. **投诉与举报**：如您认为我们处理个人信息的行为损害了您的权益，可通过 `<contact-email>` 联系我们；也可通过 PICO 头显内"设置-通用-问题反馈-投诉举报"、PICO 客服 `service@picoxr.com` 或 400-1006-822（09:00–21:00）反映。
6. 本应用无账号体系，因此不涉及账号注销；您的全部数据均保存在本地，删除方式如上。

**七、未成年人保护**

本应用是面向普通用户的效率与无障碍工具，**不面向不满 14 周岁的儿童设计**，不提供注册、社交或内容发布功能，不主动收集儿童个人信息。若监护人发现儿童在未经同意的情况下使用并产生了本地数据，可通过卸载应用或联系 `<contact-email>` 删除。

**八、数据安全与政策更新**

我们采取应用沙箱隔离、私有目录权限、`allowBackup=false`、传输加密（TLS/WSS）、禁止全局明文流量等措施保护数据。如本政策的处理目的、方式、范围发生重大变更，我们将更新版本与生效日期，并在应用内以弹窗等显著方式提醒您。本政策链接始终可访问；如应用下架，我们将停止处理并依法删除或匿名化您的本地相关数据（您设备上的数据由您自行删除）。

**九、联系我们**

运营主体：`<operator-entity>`
联系邮箱：`<contact-email>`
（如适用）联系地址：`<address>`


### 3.2 English Full Text

# HoloVoice XR Privacy Policy

**Effective date: `<effective-date>`　Version: 0.1 (draft)**

HoloVoice XR ("the App") is a real-time speech captioning and translation application for PICO headsets, developed and operated by **`<operator-entity>`** ("we", "us"). Contact: **`<contact-email>`**. This policy describes how we handle your information. We process information in accordance with applicable laws, including the PRC Personal Information Protection Law, Data Security Law and Cybersecurity Law for users in mainland China, and applicable data-protection laws (such as the GDPR) for users outside mainland China.

**1. Information we process and why**

1. **Microphone audio.** When you tap "Start captions" or "Enroll voiceprint", the App captures 16 kHz mono PCM speech from the headset microphone for real-time speech recognition, caption generation, translation input and speaker attribution. Audio is processed in memory as a stream; the Android app never records or writes audio files. In the default **on-device offline** mode, speech recognition, voiceprint extraction and speaker diarization run entirely on the headset and audio never leaves the device.
2. **Voiceprints and speaker profiles.** To distinguish speakers, the App extracts a 192-dimensional CAM++ speaker embedding on device and stores the speaker names, colors, roles and caption anchor coordinates that you assign. Voiceprints are sensitive biometric data; they are processed only when you actively enroll a speaker and are used solely for on-device color-coded attribution.
3. **Camera face-detection metadata.** When you voluntarily enable automatic speaker positioning and grant the camera permission, the App uses only Camera2 face-detection metadata (face bounds, eye/mouth landmarks, confidence score, sensor timestamp) to project the current speaker's captions toward their position. Camera frames are acquired and immediately closed; **no image pixels are stored, encoded or uploaded, and no facial recognition is performed**.
4. **Eye, head and controller pose.** For spatial caption anchoring (including gaze-pin anchoring), numeric gaze yaw/pitch, head pose and 6DoF controller pose are used in memory. Raw pose data is not persisted except for anchor records you save.
5. **Caption text and translations.** Recognized text, translations, speaker attribution and timestamps. Android caption history is kept in memory; you may actively export it as SRT, VTT, Markdown or JSON through the system file picker. Temporary export drafts in the cache directory are automatically deleted after 24 hours.
6. **Service credentials you configure.** If you choose cloud recognition/translation or LAN companion features, you enter API keys for OpenAI, Deepgram, ByteDance/Volcano Engine or DeepL, or pair with your own HoloVoice companion service using a pairing token. These credentials are stored only in the App's private storage on your device and are used to call the services you selected. We do not collect, receive or store your keys.
7. **What we do not collect.** The App has **no account system**. We do not collect name, phone number, email, contacts, call logs, SMS, location, device identifiers (ANDROID_ID/IMEI/MAC/serial number), or installed-package lists. The App contains no first-party analytics, crash reporting, advertising or tracking SDK, and we operate no business server that receives your audio or captions.

**2. Where data is stored and for how long**

1. On the headset, data resides in the app-private directory `/data/data/dev.holovoice.xr/` (debug build: `dev.holovoice.xr.debug`):
   - `shared_prefs/holovoice_xr_user_config_v2.xml` — your settings and cloud keys/pairing token (app-sandbox private; the release version will protect credentials with Android Keystore-backed encryption);
   - `files/holovoice_voiceprints.json` — voiceprint embeddings, speaker names/colors and anchor records (atomic writes);
   - `cache/pending-transcript-exports/` — temporary export drafts, auto-deleted after 24 hours;
   - speech models under the app-specific external directory `Android/data/dev.holovoice.xr/files/models/` or `files/models/`.
   - `android:allowBackup="false"` disables system cloud backup of the App.
2. If you run the desktop companion `holovoice-daemon` on your own Mac/PC, data is stored in `~/.local/share/holovoice/holovoice.db` (directory mode 0700, database file mode 0600), containing speaker embeddings, aliases, caption segments and the pairing token; the model cache is at `~/.cache/holovoice-models`.
3. **Retention.** Voiceprints, speaker records and settings persist until you delete them or uninstall the App. Headset caption history lives in memory only and is cleared when the App process ends; exported files are managed by you. Export drafts are deleted after 24 hours. The desktop database is managed by you and can be removed by deleting the file or uninstalling the companion.
4. All data stays on your device or on your own LAN computer; we do not store it on our servers.

**3. Whether data leaves the device and where it goes**

The App offers four compute tiers you can choose in Settings:

1. **Tier 1 — On-device offline (default):** recognition (sherpa-onnx with local ONNX models), voiceprints and diarization run on the headset; translation defaults to a local loopback service at `127.0.0.1:8080` (a translation model you run yourself). This tier makes **no speech network egress**.
2. **Tier 2 — LAN companion:** audio and captions are sent over your LAN to the `holovoice-daemon` you run (default port 9488, mDNS discovery `_holovoice._tcp`; LAN access requires a Bearer token exchanged from a 6-digit single-use pairing code; loopback is trusted by default). The daemon may forward audio to cloud providers according to your configuration.
3. **Tier 3 — Phone companion:** on the same LAN, your phone browser can open the companion page served by your companion service (self-contained page with no external CDN); phone microphone audio feeds the caption pipeline. The headset also exposes a LAN WebSocket receiver on port `:9490`. Use these only on a trusted network.
4. **Tier 4 — Cloud services (optional, requires your own keys):** the headset streams PCM audio or caption text directly to the provider(s) you enable: OpenAI (`wss://api.openai.com/v1/realtime`, `https://api.openai.com/v1/chat/completions`), Deepgram (`wss://api.deepgram.com/v1/listen`), ByteDance/Volcano Engine (`wss://openspeech.bytedance.com/api/v3/sauc/bigmodel_async`, `https://ark.cn-beijing.volces.com/api/v3/chat/completions`), or DeepL (`https://api.deepl.com/v2/translate`, `https://api-free.deepl.com/v2/translate`). Each provider acts as an independent data controller under its own privacy policy. You can clear keys, switch back to offline mode or disable a feature at any time.

The network security configuration blocks cleartext traffic globally except loopback (`127.0.0.1`/`localhost`); cloud traffic uses TLS/WSS encryption.

**4. Third-party SDKs, models and open-source components**

1. **PICO Spatial SDK 6.3.4** (PICO Immersive Pte. Ltd.; proprietary, licensed under the PICO SDK License Terms) provides spatial containers, tracking, eye tracking and spatial anchors. **Data collected from the XR SDK is not used for marketing, advertising or user profiling.**
2. **sherpa-onnx 2.0.3 (Apache-2.0) and ONNX Runtime (MIT)** are bundled native speech runtime libraries; inference stays on device.
3. **On-device speech models** (TEN-VAD, Silero VAD, streaming Zipformer zh-en, SenseVoiceSmall zh/en/ja/ko/yue, 3D-Speaker CAM++ embeddings) run locally under their upstream licenses (FunASR/SenseVoice and 3D-Speaker/CAM++ are Apache-2.0-family; Silero/TEN terms are distributed via k2-fsa).
4. The optional **Tencent HY-MT1.5-1.8B GGUF translation model** is licensed under the Tencent HY Community License, which **excludes the European Union, the United Kingdom and South Korea**; it is not bundled in the store APK and is fetched via scripts by the user.
5. Other open-source components include AndroidX, OkHttp/Okio, Kotlin coroutines and serialization (Apache-2.0); gorilla/websocket (BSD-2), grandcat/zeroconf (MIT), modernc.org/sqlite (BSD-style) on the Go side; React 19 (MIT) and the WebSpatial SDK (MIT) on the web side; sherpa-onnx, websockets and numpy on the Python side. A full license list is provided in the in-app "Open-source licenses" page in the release build.
6. The App contains **no advertising SDK, analytics SDK, crash-reporting SDK, or advertising-identifier (OAID/IDFA) component**.

**5. Permissions**

Microphone (speech captions/voiceprints; requested when the feature starts; deniable); Camera (face-position metadata only; requested via a separate button; deniable, with manual positioning as fallback); Eye tracking and Spatial data (PICO runtime permissions for gaze-pin and spatial anchors; deniable); Foreground service and microphone foreground-service type (keeps capture running); Notifications (recording status on Android 13+; runtime request); Internet and network state (cloud/LAN communication). The App does not request storage, location, phone or contacts permissions. You can withdraw any permission at any time in system settings; the affected feature becomes unavailable while other features remain usable.

**6. Your rights**

1. **Access and copy:** view current captions and speaker list in the App and export copies as SRT/VTT/Markdown/JSON.
2. **Correction:** rename speakers and change their colors in speaker management.
3. **Deletion:** delete voiceprints and speaker records or clear settings in the App; uninstalling the App removes all on-headset data; the desktop database can be deleted directly.
4. **Withdraw consent:** disable microphone/camera/eye/spatial permissions in system settings, or remove cloud keys and switch to offline mode in Settings.
5. **Complaints:** contact `<contact-email>`, or use PICO's in-headset feedback channel (Settings – General – Feedback – Report), `service@picoxr.com`, or PICO support hotline 400-1006-822 (09:00–21:00, UTC+8).
6. The App has no account system, so account cancellation is not applicable; all your data is stored locally and deletable as described above.

**7. Children**

The App is a general-purpose productivity and accessibility tool **not directed at children under 14**, with no registration, social or content-publishing features, and we do not knowingly collect children's personal information. If a guardian believes a child has used the App and generated local data, they may uninstall the App or contact `<contact-email>` for deletion assistance.

**8. Security and policy changes**

We use app sandbox isolation, private directory permissions, `allowBackup=false`, encrypted transport (TLS/WSS) and a global cleartext-traffic block. If the purpose, scope or methods of processing change materially, we will update this policy's version and effective date and notify you with an in-app prompt. This policy URL remains accessible; if the App is discontinued, we will stop processing and delete or anonymize relevant data as required by law (data on your own device is yours to delete).

**9. Contact**

Operator: `<operator-entity>`
Email: `<contact-email>`
Address (if applicable): `<address>`

---

## 4. 商店页文案草案

> 以下文案只描述审计与仓库中已实现的能力。**使用前提**：§1 #18 的模型分发落地（模型随包或应用内下载）后，"端侧离线/默认离线"表述方可保留；若首发包仍需 ADB 推送模型，必须删除离线承诺，改为"可配置端侧识别模型"，并在审核备注中说明模型部署方式。

### 4.1 中国大陆渠道（简体中文）

- **应用名称（≤50 字符，平台规则）**：HoloVoice XR
- **商店标题（本任务要求 ≤30 字）**：`HoloVoice XR 实时字幕与语音翻译`（22 字符）
- **一句话卖点（≤60 字符）**：`在PICO头显上把语音变成空间字幕：实时转写、说话人区分、多语翻译，默认离线运行。`（41 字符）
- **详细描述（≤500 字，实测含换行约 470 字）**：

```
HoloVoice XR 是运行在 PICO 一体机上的实时语音字幕与翻译工具。戴上头显打开字幕并开始，周围语音实时变成眼前文字，并按说话人用不同颜色区分。

主要功能：
· 实时语音转写：基于 sherpa-onnx 端侧语音引擎，支持中文、英文、日文、韩文、粤语等识别模型，音频在本机处理；
· 说话人区分与声纹：注册说话人声纹后，多人对话可分色显示并标注说话人；
· 多语翻译：支持分句翻译，可使用本机运行的翻译模型，也可自行配置 OpenAI、Deepgram、火山引擎、DeepL 等服务与密钥；
· 空间字幕：字幕可放置在三维空间中，支持视线、头部与手柄指向锚定和位置记忆；启用相机后可依据人脸位置元数据将当前说话人字幕投影到对应方位，不保存画面；
· 手机伴侣：同一局域网可用手机浏览器作麦克风，收录对话另一方声音；
· 导出记录：字幕可导出为 SRT、VTT、Markdown、JSON 文件；
· 隐私优先：无账号、无广告、无统计追踪，默认离线模式下语音不出头显。

适用场景：会议记录、跨语言交流、展会与餐厅对话、外语学习、视频观看字幕辅助。
```

- **关键词（供控制台/CSV 元数据与 ASO 使用；控制台是否有关键词字段以当日表单为准）**：实时字幕、语音转文字、语音翻译、同声传译、会议记录、说话人区分、声纹、离线识别、端侧 AI、听障辅助、跨语言交流、外语学习、SRT 导出、PICO、VR 空间字幕、手机麦克风
- **分类**：应用 → 效率工具（Vibe Lab 表单"分类"选**应用**，不选游戏）
- **年龄分级建议**：建议按 **8+** 准备自评材料——无暴力、色情、血腥、恐怖、赌博、付费、抽奖、UGC 公开发布，也不提供任何在线陌生人交流（手机伴侣只是局域网音频输入，不是社交功能）。中国大陆最终分级由 PICO 评定（8+/12+/16+）；若平台认为含语音对话场景需上调，按审核意见调整。

### 4.2 非中国大陆渠道（English，至少英语）

- **App name (≤50 chars)**：HoloVoice XR
- **Tagline / Short intro (≤60 chars)**：`Live VR captions, speaker labels, offline translation.`（54 字符，含句点）
- **Longer marketing tagline（用于海报/宣传，不填入 60 字符简介字段）**：`Live spatial captions and speech translation on PICO — on-device, private, speaker-aware.`
- **Detailed description（英文长描述；Store 表单长度以控制台为准，Vibe Lab 应用简介 ≤1000 字符且支持受限 Markdown，提交前按实际字段计数裁剪）**：

```
HoloVoice XR turns speech into live spatial captions on your PICO headset: nearby speech appears as text in front of you in colors per speaker.

Features:
- On-device speech recognition via sherpa-onnx, with models for Chinese, English, Japanese, Korean and Cantonese;
- Speaker diarization with optional voiceprint enrollment and color-coded labels;
- Clause-by-clause translation with a local model or your own OpenAI, Deepgram, ByteDance/Volcano Engine or DeepL keys;
- Spatial captions anchored in 3D by gaze, head or controller, with persistent anchors; optional camera face metadata positions the active speaker's captions without storing images;
- Phone companion: a phone browser on the same LAN acts as an extra microphone;
- Export transcripts to SRT, VTT, Markdown or JSON;
- Privacy first: no account, ads, analytics or tracking; the default offline tier keeps audio on the headset.

Use cases: meetings, cross-language talk, expos and restaurants, language learning and video captions.
```

- **Keywords**：live captions, speech to text, voice translation, transcription, meeting notes, speaker diarization, voiceprint, offline ASR, on-device AI, accessibility, subtitles, PICO, VR, spatial captions
- **Category**：Apps / Productivity (Tools)
- **Age rating**：Complete the **IARC questionnaire** truthfully (no violence, no social interaction, no user-generated public content, no in-app purchases); expected rating Everyone / 3+ band, subject to IARC and any additional local ratings (e.g., Australia) required by each release territory.


---

## 5. 素材清单

### 5.1 平台规格与现有资产对照（按控制台最严口径准备）

| 资产 | 平台规格（[CN] 编辑应用信息/应用信息审核标准；Vibe Lab 口径） | 仓库现有候选（审计/目录核实） | 待办 |
|---|---|---|---|
| 商店基础图标 | 1 张，JPG/JPEG/PNG，1024×1024；表单要求 ≤2MB、1:1、最小宽 380px、推荐 JPEG；不得含通用认知图形/误导元素/排名暗示/他人品牌 | `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png` 及 `drawable/` 内图标源；CI 强制 R1001 1024×1024 规格 | 导出 1024²、≤2MB 的 JPEG/PNG 终稿；与包内图标一致；平台查重 |
| Space Pro 分层图标 | 必传背景层 `icon_bg.png`（1024² PNG ≤4MB，内切圆内**禁止任何透明/半透明像素**，避免纯黑背景）、主体层 `icon_fg2.png`（同规格，边缘锐利、**不得有半透明过渡/阴影/倒影/高光**）；可选 `icon_fg3.png`；系统自动生成 Z 轴浮起与高光阴影，**禁止手工画阴影高光** | `android/app/src/main/res/drawable/icon_3d_layer_0.png`、`icon_3d_layer_1.png`、`icon_3d_layer_2.png` 与 `icon_3d_sdf_0/1/2.png`（三层 + 自动生成 SDF）；CI 含 R1001 不透明像素预检 | 按官方命名导出三层；用 PICO App Identity Configurator（Android Studio PICO Tools）预览 2D+3D 并确认 SDF 由工具生成；跑 `/Users/ln/Developer/Personal/pico-space-pro-kit/internal/system/preflight.go` 的图标不透明检查留档 |
| 宽幅海报 | 1 张，16:9，2560×1440；表单 ≤2MB、最小宽 978px（审核页文字为 ≤5MB）；Vibe 必填 ≤5MB | `android/assets/banner-wide-2560x1440.png`（2560×1440，**3.24MB**） | 压缩到 **≤2MB**（Store 表单口径）同时保留 2560×1440；画面不得有浮于画面的 LOGO/水印/文字 |
| 方形海报 | 1 张，1:1，1024×1024；表单 ≤2MB、最小宽 978px | `android/assets/banner-square-1024x1024.png`（1024²，898KB） | 已满足大小；复核构图与无文字水印规则 |
| 详情截图 | **4–7 张**（至少 4 张不同内容），JPG/JPEG/PNG，16:9，2560×1440，单张 ≤2MB、最小宽 1680px；方向选对 | `docs/media/caption-controls-headset.png`（870KB）、`holovoice-xr-poster.png`（1.1MB）、`holovoice-xr-qr-poster.png`（1.1MB）、`phone-companion-pairing.png`（120KB）、`holovoice-xr-preview.webp`（webp 不被截图格式接受，需转换） | 现有图多为 1920×1080 级或海报构图，需按 §5.2 补拍/重导为 2560×1440 PNG/JPG 且 ≤2MB；webp 转 PNG；全部脱敏复核 |
| 详情视频 | 最多 3 个，MP4，1080p/1440p，16:9，Store 单个 ≤100MB；封面 2560×1440 ≤5MB（Vibe 视频 ≤500MB） | GitHub Release `v0.2.0` 资产 `holovoice-xr-showcase.mp4`（README 标注 1920×1080 @30fps，仓库因 `*.mp4` gitignore 不入库） | 下载核对时长/体积/内容；按 §5.3 补核心流程新片；压到 ≤100MB；准备 2560×1440 封面 |
| 隐私政策 / 用户协议 | 可公开访问 HTTPS URL；CN 中文、Global 英文；用户协议 URL 必填 | 无 | 用 §3 草案定稿后托管（域名备案见 §7） |
| 文案资产 | 名称 ≤50 字符、一句话 ≤60 字符、描述 ≤500 字（CN）、更新日志 ≤8000 字符 | 本文 §4 草案 | 提交前按控制台实际字符计数定稿；准备中英双语 CSV/各语言条目 |

### 5.2 截图镜头清单（4–7 张，全部必须真机录制/截屏）

> PICO 商店审核要求素材真实、清晰、无虚化眩晕与处理痕迹；VR 应用的空间画面**必须用头显真机截屏或系统录屏抽帧**（PICO 系统截屏/录屏，或 `adb`/pico-cli 屏幕采集），不得用模拟器渲染图或 UI mock 冒充。所有画面沿用仓库 `docs/media` 的脱敏标准：配对二维码、局域网 IP、6 位配对码、API 密钥、真实人名与通知必须模糊或使用测试数据（仓库 `make audit` 零泄漏闸门可复跑）。

| 编号 | 画面 | 建议镜头与内容 | 来源方式 |
|---|---|---|---|
| S1 | 空间字幕主场景（首图） | Full Space 真实房间中 2–3 张字幕卡片，中英双语、说话人分色；镜头从头显视角缓慢转动展示字幕悬浮在空间中 | **必须真机**（PICO 4 Ultra / PICO Space Pro + PICO OS 6）；用预录测试语音或合成音频驱动，避免真实对话 |
| S2 | 实时转写特写 | 字幕逐字上屏、临时结果、"正在聆听"状态与麦克风按钮；展示 16kHz 采集状态 | **必须真机**截屏/录屏抽帧 |
| S3 | 说话人区分与声纹 | 声纹注册流程（录音进度）、说话人列表（命名/颜色）、多人对话分色字幕同框 | **必须真机** |
| S4 | 空间锚定 / 视线锚定 | Gaze-Pin 放置字幕的确认动作、转头后字幕保持在世界位置（WorldAnchor）；可含透视环境 | **必须真机**（MR/Full Space 效果无法替代）；注意拍摄环境隐私 |
| S5 | 相机人脸方位定位 | 两人（或测试人偶/屏幕）对话时，字幕位置随当前发言者方位投影；不展示任何相机画面像素 | **必须真机**（需 PICO 4 Ultra/Space Pro 与相机权限授权状态） |
| S6 | 设置与引擎配置 | "选项 → 语音与翻译"：识别来源（离线引擎/云端）、目标语言、端点列表；API 密钥输入框留空或打码 | 真机截图（Compose 界面）；密钥字段严禁出现真实值 |
| S7 | 导出 | 系统 SAF 保存对话框选择 SRT/VTT/MD/JSON + 导出成功提示 | **必须真机**（SAF 为系统界面） |
| S8 | 手机伴侣 | 头显上的配对二维码/配对码画面（测试环境，码与 IP 打码）+ 手机浏览器伴侣页 + 手机说话后头显出字幕 | 头显画面**必须真机**；手机端可屏幕录制后合成 |

交付：从中选 4–7 张不同内容（建议 S1、S2、S3、S4、S6、S7、S8 共 7 张），统一导出 2560×1440、JPEG/PNG、单张 ≤2MB；另备 16:9 视频封面 2560×1440 ≤5MB。

### 5.3 视频镜头清单（1–3 个，必须真机录制）

| 编号 | 时长建议 | 脚本镜头 | 规格 |
|---|---|---|---|
| V1 核心流程片（主视频） | 45–60 秒 | 启动进入主界面 → 点击"开始字幕"（可拍系统麦克风授权弹窗）→ 播放测试语音，字幕实时出现 → 切换说话人颜色/声纹 → 切换翻译目标语言展示译文 → 转头/移动视角展示空间锚定保持 → 导出 SRT 成功 | **必须真机录屏**；MP4 H.264，1920×1080 或 2560×1440，16:9，≤100MB；无真实隐私信息 |
| V2 跨语言多人场景 | 20–30 秒 | 中文发言 → 英文字幕/译文；第二位说话人用另一颜色；展示多语言模型（中/英/日/韩/粤任选测试语料） | **必须真机**；同上 |
| V3 手机伴侣场景 | 20–30 秒 | 手机扫码/打开伴侣页 → 手机放在桌面收录对话方 → 头显出现对方语音字幕（标注 interlocutor） | 头显**必须真机** + 手机屏幕录制合成 |

录制前置条件：§1 #18 模型分发与 §7 权限/安全修复已完成，确保录制时离线引擎真实可用、不出现报错或空白；现有 `holovoice-xr-showcase.mp4`（v0.2.0，偏设置与待机画面）可作为补充素材，但不能替代 V1 的完整核心流程。

---

## 6. 签名与打包

### 6.1 现状（审计事实）

- `android/app/build.gradle.kts` 的 `buildTypes.release` 仅开启 R8 混淆（`isMinifyEnabled = true`，`proguard-rules.pro` 保留 `com.pico.spatial.**`），**没有 `signingConfig` 块**；仓库内无 `.keystore`/`.jks`；`android/gradle.properties` 无签名密钥；`.github/workflows/ci.yml` 只跑 `assembleDebug`/`assembleRelease` 并做 zipalign/图标等检查，不签名、不上传。
- 当前 release 产物为 `android/app/build/outputs/apk/release/app-release-unsigned.apk`（约 35MB，未签名）；debug APK 用 AGP 默认 debug 证书（SHA-256 `98b0045e5836870d630111a290632ea4ac45b9b1941e27e561d8698a701806b5`，仅 V2）。
- 工具链：AGP 8.13.2、Gradle 8.13、Kotlin 2.1.20、Java/Kotlin target 17（CI 用 JDK 21）、`compileSdk/targetSdk=35`、`minSdk=32`、仅 `arm64-v8a`；`packaging.jniLibs.useLegacyPackaging=false`；`noCompress` 含 `.onnx` 等。
- `.gitignore` 目前忽略 `.env`/`.env.*`/`*.local`、`local.properties`、`*.onnx`、`*.mp4` 等，**未忽略 `keystore.properties`、`*.jks`、`*.keystore`**，配置签名时必须先补忽略规则。

### 6.2 生成 Release Keystore（路径为占位，替换 `<your-name>` 与密码）

```bash
# 1) 准备仓库外的密钥目录（不要放在 holovoice-xr 仓库内）
mkdir -p /Users/<your-name>/secrets/holovoice && chmod 700 /Users/<your-name>/secrets/holovoice

# 2) 生成发布证书；-validity 10950 天 ≈ 30 年（满足 Android/PICO 文档建议的 ≥25 年）
keytool -genkeypair -v \
  -keystore /Users/<your-name>/secrets/holovoice/holovoice-xr-release.jks \
  -alias holovoice-release \
  -keyalg RSA -keysize 2048 \
  -validity 10950 \
  -storepass '<STRONG_STORE_PASSWORD>' \
  -keypass '<STRONG_KEY_PASSWORD>' \
  -dname 'CN=<operator-entity>, OU=HoloVoice XR, O=<operator-entity>, L=<city>, ST=<province>, C=CN'

chmod 600 /Users/<your-name>/secrets/holovoice/holovoice-xr-release.jks

# 3) 立即离线备份 keystore 与两个密码（密码管理器 + 加密离线副本）；
#    keystore 丢失将无法向 PICO 提交同一应用的更新，换签名须工单联系 PICO 支持。
keytool -list -v -keystore /Users/<your-name>/secrets/holovoice/holovoice-xr-release.jks \
  -alias holovoice-release | tee /Users/<your-name>/secrets/holovoice/keystore-cert-info.txt
```

### 6.3 配置 Gradle 签名（密钥文件不入库）

先把忽略规则加入 `/Users/ln/Developer/Personal/holovoice-xr/.gitignore`：

```gitignore
# Release signing (never commit)
android/keystore.properties
*.jks
*.keystore
```

创建 `/Users/ln/Developer/Personal/holovoice-xr/android/keystore.properties`：

```properties
storeFile=/Users/<your-name>/secrets/holovoice/holovoice-xr-release.jks
storePassword=<STRONG_STORE_PASSWORD>
keyAlias=holovoice-release
keyPassword=<STRONG_KEY_PASSWORD>
```

在 `/Users/ln/Developer/Personal/holovoice-xr/android/app/build.gradle.kts` 顶部（plugins 之后）加载：

```kotlin
import java.util.Properties
import java.io.FileInputStream

val keystoreProperties = Properties().apply {
    val f = rootProject.file("keystore.properties")
    if (f.exists()) load(FileInputStream(f))
}
```

在 `android { ... }` 内增加签名配置并挂到 release：

```kotlin
signingConfigs {
    create("release") {
        if (keystoreProperties.containsKey("storeFile")) {
            storeFile = file(keystoreProperties.getProperty("storeFile"))
            storePassword = keystoreProperties.getProperty("storePassword")
            keyAlias = keystoreProperties.getProperty("keyAlias")
            keyPassword = keystoreProperties.getProperty("keyPassword")
            enableV1Signing = true   // minSdk 32 时 v1 非必需；全开兼容性最好
            enableV2Signing = true
            enableV3Signing = true
        }
    }
}

buildTypes {
    release {
        isMinifyEnabled = true
        isShrinkResources = false
        signingConfig = signingConfigs.getByName("release")
        proguardFiles(
            getDefaultProguardFile("proguard-android-optimize.txt"),
            "proguard-rules.pro",
        )
    }
}
```

若在 GitHub Actions 出包：用 GitHub Secrets 保存 keystore 的 base64 与密码，运行时解码到 `$RUNNER_TEMP` 并生成 `keystore.properties`；日志与产物中不得打印密钥。当前 CI 不签名，商店包建议在受控本机或专用 release runner 签名。

### 6.4 构建 Release APK

```bash
cd /Users/ln/Developer/Personal/holovoice-xr/android
./gradlew clean :app:assembleRelease
ls -lh app/build/outputs/apk/release/
# 配置正确时产物为 app-release.apk（已签名）；未配置时仍是 app-release-unsigned.apk
```

### 6.5 签名方案校验（v2/v3）

```bash
BT="$HOME/Library/Android/sdk/build-tools/35.0.0"   # 按本机已安装版本调整

# 若使用手动签名未对齐包：先 zipalign（对齐必须在 apksigner 之前）
"$BT/zipalign" -p -f 4 \
  app/build/outputs/apk/release/app-release-unsigned.apk \
  /tmp/holovoice-aligned.apk

"$BT/apksigner" sign \
  --ks /Users/<your-name>/secrets/holovoice/holovoice-xr-release.jks \
  --ks-key-alias holovoice-release \
  --v1-signing-enabled true \
  --v2-signing-enabled true \
  --v3-signing-enabled true \
  /tmp/holovoice-aligned.apk

# 验证：应看到 v1/v2/v3 scheme verified 与证书 DN（CN=<operator-entity>...）
"$BT/apksigner" verify --verbose --print-certs /tmp/holovoice-aligned.apk
```

要点：

- PICO 签名文档只要求数字签名与证书一致性，**未点名 v2/v3**；Android 官方建议 v1→v2→v3 全签（v2 自 Android 7.0、v3 自 Android 9）。本应用 `minSdk=32`，v2/v3 已覆盖全部可安装设备；保留 v1 仅为最大兼容。
- 记录上传侧证书 SHA-256 指纹并存档。**PICO 上传后会做平台统一签名**；若开启"应用加固"，平台解包→加固 `.so`→重打包会变更分发签名，且加固开关一旦开启不可更改、已自行加固的应用必须关闭平台加固。当前应用没有绑定签名指纹的服务（无 OIDC/Entitlement/社交登录），影响面小，但"加固后是否影响签名相关服务"仍在平台未核清单中，建议开工单确认；**首发建议不开启加固**以减少变量。
- 严禁使用 debug keystore 或任何模板/厂商证书提审。

### 6.6 16 KB 对齐校验命令

```bash
BT="$HOME/Library/Android/sdk/build-tools/35.0.0"
APK=/path/to/holovoice-release.apk   # 替换为最终提审包路径

# (a) zipalign 16KB 页对齐校验（期望结尾 Verification successful）
"$BT/zipalign" -c -P 16 -v 4 "$APK" | tail -5

# (b) APK 内每个 arm64-v8a .so 的 ELF PT_LOAD 段对齐必须 >= 0x4000 (2**14)
rm -rf /tmp/holovoice-so-check && mkdir -p /tmp/holovoice-so-check
unzip -q "$APK" 'lib/arm64-v8a/*.so' -d /tmp/holovoice-so-check
READELF="$HOME/Library/Android/sdk/ndk/<NDK_VERSION>/toolchains/llvm/prebuilt/darwin-arm64/bin/llvm-readelf"
find /tmp/holovoice-so-check -name '*.so' -print0 | while IFS= read -r -d '' so; do
  echo "== ${so##*/}"
  "$READELF" -Wl "$so" | grep -E 'LOAD|RELRO'
done
```

判据与处置：

- 每个 `PT_LOAD` 的 `Align` 必须 ≥ `0x4000`（llvm-readelf 可能显示为 `2**14`；更大如 `0x10000` 合法）；`GNU_RELRO` 段尾也须落在 16KB 边界，否则 16KB 页设备可能 SIGSEGV。
- 需检查的库至少包括 `libsherpa-onnx-jni.so`（约 24.9MB，静态链接 ONNX Runtime）与 `libandroidx.graphics.path.so`。仓库构建注释与 README 声称 sherpa AAR 已按 16KB 对齐且 `useLegacyPackaging=false`，但**提审前必须对最终签名 APK 复跑并保存输出**；若发现 <0x4000：NDK r28+ 默认对齐；NDK r27 及以下链接参数加 `-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384`；对预编译 AAR 无法改链接参数时，向 sherpa-onnx 获取 16KB 构建或从源码构建。
- 注意：`useLegacyPackaging=true`（so 压缩存放）时 `zipalign` 只报 `OK - compressed`、不提供对齐信息，判据只看 ELF LOAD；本项目已设 `false`（未压缩）。
- 平台口径：Vibe Lab 内置 `page_size_policy: warn`，现役 PICO 设备/模拟器 `PAGE_SIZE=4096`，低于阈值当前只警告不中止；PICO Store PXRC 未列 16KB 强制项；但 Google Play 已要求 targetSdk 35+ 的 64 位应用支持 16KB（2027-02-01 起不支持的更新无法发布），且本项目既有预检闸门 `/Users/ln/Developer/Personal/pico-space-pro-kit/internal/system/preflight.go` 已将 `p_align < 0x4000` 作为发布拦截。未实测通过前，报告与商店材料不得宣称"16KB 兼容"。

### 6.7 版本号策略

- 采用 `versionName = MAJOR.MINOR.PATCH`（语义化），`versionCode` 为单调递增整数、**永不复用**；CN 与 Global 两个构建渠道、Early Access、Alpha/Beta/RC 测试渠道共用同一 versionCode 序列（平台要求新版本号严格高于该应用在所有渠道已存在的版本）。
- 当前 `versionCode=1 / versionName=0.1.0` 从未提交商店：若首发走正式商店且功能完整，建议首发设为 `versionCode=1 / versionName="1.0.0"`；若先挂 Store 内 Early Access 验证，可保留 `0.1.0`。首次提审后每次重新提审/更新 `versionCode += 1`，`versionName` 按功能变更递增（修复 PATCH、功能 MINOR、里程碑 MAJOR）。
- debug variant 的 `.debug` 后缀与 `-debug` 版本名只用于本地/测试，不进入提审包。
- 每次更新必须填写 Release Note（Store ≤8000 字符；Vibe Lab ≤1000 字符），内容与实际变更一致、不含链接与误导用语。
- 配套组件版本独立演进（Go daemon `0.2.0`、npm `holovoice-xr-web` `0.1.0`、sherpa-onnx `2.0.3`、模型日期版本），不强制与 Android `versionName` 同步，但审核备注与 Release Note 应写明配套模型/伴侣版本，避免审核员用旧模型目录测试。
- 流程约束：同一版本审核通过前不能创建新正式版本；被拒后按审核报告修改再提交；频繁撤回会降低审核优先级。CN 消费者商店首次发布只能选周四 10:00（UTC+8），倒排期时预留 5–7 个工作日审核 + 工单响应时间。


---

## 7. 风险与待办

### 7.1 P0 阻断项（提审前必须闭环）

1. **Release 签名缺失**：仓库 release 产物为未签名 APK，且无 keystore/签名配置（审计 §6）。按 §6.2–6.5 生成仓库外 keystore、配置 `keystore.properties`（并补 `.gitignore`）、出签名包并验证 v2/v3；keystore 离线备份。
2. **模型分发缺口**：五个 ONNX 模型不入库、不随包、无应用内下载，现仅能 ADB 推送（审计 §4/§5）。审核环境无法复现默认离线核心功能。必须在"模型随 APK 打包"与"应用内首启下载（大陆可访问托管+校验）"之间落地一种，并在真机以干净安装验证"开箱即可字幕"。这是最可能导致功能审核拒审的项。
3. **中国区资质口径未闭环**：控制台有"软件版权/应用备案/游戏版号/特殊行业资质/应用安全评估报告"字段，但公开文档未说明个人免费工具类应用的必填条件（平台核查未核项 #1）。行动：提 PICO 工单（控制台我的工单 / `picodevsupport.freshdesk.com`）或邮件 `pico-devcenter@bytedance.com`，取得书面口径；同步启动**软件著作权登记**（中国版权保护中心 `register.ccopyright.com.cn`，表单有"软件版权"字段）；若隐私政策/官网域名在中国大陆提供服务，按工信部 App 备案通知通过分发平台/接入服务商办理 **App/ICP 备案**，备案主体与 `<operator-entity>` 一致。**游戏版号**仅适用于网络游戏且申请主体须为企业；本应用分类为工具/应用、无游戏运营内容，原则上不触发，但以工单书面答复为准。
4. **隐私政策与用户协议托管**：按 §3 定稿中英双版（替换 `<operator-entity>`、`<contact-email>`、`<effective-date>`），托管为稳定 HTTPS URL；CN 渠道填中文 URL、Global 填英文 URL；另备"使用协议（用户协议）"URL。政策主体必须与开发者组织认证主体一致——先完成组织认证再定稿主体名称。
5. **局域网伴侣接收端无认证**：头显 `PhoneCompanionReceiver` 的 TCP `:9490/ws/companion` 接受任意局域网对端的 WebSocket 连接并注入音频到字幕管线，**无令牌校验**（审计 §8.3）；同网段任何设备可推送音频。商店面向普通消费者家庭网络，建议提审前修复：复用 daemon 的 6 位配对码/Bearer 机制或为 `:9490` 增加配对令牌校验，并在二维码中携带一次性凭据。
6. **凭据明文存储**：云端 API 密钥与 daemon 配对令牌以明文存于应用私有 SharedPreferences `holovoice_xr_user_config_v2.xml`；daemon Bearer 令牌明文存于 SQLite `kv_meta`（文件 0600、目录 0700）。建议 Android 侧迁移到 Android Keystore 支持的 `EncryptedSharedPreferences`；桌面侧保持文件权限并在文档提示。若发布版本未加密，隐私政策不得写"加密存储"（见 §3 草案说明）。
7. **深链令牌暴露面**：`holovoice://connect?url=...&token=...` 深链把配对令牌放在 URI 中（`HoloVoiceOsHooks.kt:30-56`、`LaunchActivity.kt:149-157`），可能进入系统日志/最近任务/分享记录。建议改为深链只传一次性配对码、由应用换取持久令牌。

### 7.2 P1 合规与质量待办

8. **权限最小化清理**：删除第一方未使用的 `ACCESS_NETWORK_STATE`、`CHANGE_WIFI_MULTICAST_STATE`；确认 `com.picovr.permission.HAND_TRACKING` 是否被 PICO Spatial SDK 运行时需要，不需要则删除；为 `POST_NOTIFICATIONS` 增加运行时申请（当前声明但从未请求）；真机录制三类 PICO 运行时权限（SPATIAL_DATA/EYE_TRACKING/HAND_TRACKING）的弹窗时机与拒绝路径。
9. **开源许可署名义务**：`build.gradle.kts` 的 packaging excludes 排除了 `META-INF/LICENSE*`/`NOTICE*`，APK 内不含第三方许可文本（审计 §8.5）。Apache-2.0/MIT 要求分发时保留许可与声明。行动：在应用内新增"开源许可"页面（或在 APK `assets/licenses/` 打包全部 LICENSE/NOTICE），覆盖 sherpa-onnx（Apache-2.0）、ONNX Runtime（MIT）、AndroidX、OkHttp/Okio、Kotlinx、PICO SDK 条款、Go/Python/Web 依赖；根项目 MIT 与这些许可兼容，但署名文件不能缺。
10. **PICO Spatial SDK 专有许可**：该 SDK 为 NDA/confidential 专有组件（AAR 内 LICENSE.txt 指向 PICO SDK License Terms 与 MNDA）。上架 PICO 商店即通过开发者协议接受 SDK 条款；不得把 AAR 或 SDK 源码单独再分发到公开仓库（当前仓库只通过 `artifact.bytedance.com` Maven 依赖、未提交 AAR，做法正确）；确认开发者账号已同意现行 SDK License Terms。
11. **模型许可与地区限制**：随包或分发模型时附上各模型许可文件；**腾讯 HY-MT1.5-1.8B Q4_K_M（HY Community License）排除欧盟、英国、韩国**——该可选模型不随商店包、脚本有许可提示，但全球商店文案/地区策略不得引导 EU/UK/KR 用户使用该模型；Global 渠道若覆盖这些地区，翻译默认路径应使用其他许可兼容的本地模型或用户自配云服务。
12. **本地化完整性**：核对简体中文界面无英文残留/缺字（R9007）；准备至少完整英语 UI 与英文素材；若首发含日本/韩国地区，平台要求中/日/韩资产（模型支持 ja/ko/yue 识别，但 UI 与商店素材需翻译），建议首发仅 CN + Global 英语，JP/KR 作为后续版本。
13. **PXRC 真机自测留档**：按 §1 #22/#23 执行并记录：72 FPS 帧率（交互应用口径，取 45 分钟或核心流程短者）、Space Pro 60 分钟/其他设备 45 分钟热与电、45 分钟稳定性、冷启动 5s/10s 节点、Home/菜单/截屏录屏/双击透视/长按重置视角；手势/眼动/MR 检查项按实际启用特性对照 H1001–H1005、M1001–M1006、M2001–M2003。
14. **16KB 与签名复验**：按 §6.6 对最终签名 APK 复跑 ELF LOAD 对齐与 `zipalign -P 16`；按 §6.5 留存 apksigner 输出与证书指纹。
15. **素材生产**：按 §5 补齐 7 张 2560×1440 ≤2MB 截图、3 个 ≤100MB 视频与封面；宽幅海报压缩到 ≤2MB；分层图标按官方命名与不透明规则复核并经 App Identity Configurator 生成/校验 SDF；所有素材真机录制并脱敏。
16. **全球分级**：Global 提交前完成 IARC 问卷（控制台"应用分级"页），如实填写；注意澳大利亚等司法辖区可能要求额外分级，由开发者自行取得。
17. **供应链与配套分发**：`web/package-lock.json` 217 个 resolved URL 全部指向 `registry.npmmirror.com`，`npm ci` 构建需确认镜像完整性校验策略，关键发布构建建议用官方 registry 复核；GitHub Release 上的 `holovoice-daemon` 二进制为 ad-hoc 签名、无 Team ID/公证（审计 §7），Mac 用户首次运行会被 Gatekeeper 拦截，若继续随 Release 分发需 Developer ID 签名+公证或在 README 写明放行步骤（不影响 PICO 商店包，但属于对外分发风险）。
18. **平台未核项跟踪**：PICO Store 是否强制 v2/v3 与 16KB（建议主动满足）；开启平台加固/重签名对签名指纹服务的影响（本应用当前无此类绑定）；PICO Space Pro 在控制台设备选项与 minSdk 矩阵的正式条目；中国区 IAP/DLC 对个人工具类的开放口径（本应用免费，暂不涉及）。

### 7.3 建议提审顺序（倒排）

1. 第 1–2 天：注册/登录 CN 与 Global 开发者账号，创建组织并提交个人资质认证（约 1 工作日）；同时发工单（资质字段口径 + Space Pro 设备条目 + 加固影响）。
2. 第 3–7 天：完成 release keystore 与 Gradle 签名配置；落地模型分发方案；修复 §7.1 #5–#7 与 §7.2 #8–#9；隐私政策/用户协议中英定稿并托管；提交软著申请。
3. 第 8–12 天：干净安装真机冒烟（模型开箱可用、权限时机、拒绝降级）；跑 PXRC 性能/系统能力自测；按 §5 录制截图与视频；16KB/签名校验留档。
4. 第 13–14 天：控制台创建应用、查重名称、填写七类信息与中英素材、填隐私/协议 URL、Global 提交 IARC；可选建测试渠道加少量测试用户。
5. 第 15 天起：分别提交 CN 与 Global 审核（5–7 工作日）；CN 首次发布预约周四 10:00（UTC+8）；按审核报告修改，避免频繁撤回。

### 7.4 关键事实来源

PICO 官方（2026-12-04 抓取）：

- https://developer-cn.picoxr.com/document/distribute/app-information-review/ （素材/文案/隐私/分级/包体/定价）
- https://developer-cn.picoxr.com/document/distribute/functional-requirement-checklist-for-official-apps/ （PXRC R/H/M/A/S/P 全量项）
- https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/ （CN 隐私 8 项清单、未成年人、UGC、资质）
- https://developer-cn.picoxr.com/document/distribute/content-review-for-non-mainland-china/ （Global 隐私最低要求、XR SDK 数据禁营销）
- https://developer-cn.picoxr.com/document/distribute/upload-a-build/ （3GB、64 位时间表、包名黑名单、minSdk 矩阵、加固）
- https://developer-cn.picoxr.com/document/distribute/sign-your-app/ （签名一致性、平台签名、sharedUserId）
- https://developer-cn.picoxr.com/document/distribute/edit-app-information/ （表单图片 ≤2MB、16 语言、IARC、隐私 URL 分区域）
- https://developer-cn.picoxr.com/document/distribute/formal-app/ （流程、Early Access、周四发布、测试账号、审核时长）
- https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/ · https://developer-cn.picoxr.com/document/distribute/pico-vibelab-requirements/ （Vibe Lab 字段/素材/工程/16KB 策略）
- https://developer-cn.picoxr.com/document/spatial-design/app-icon/ （分层图标规格）· https://developer-cn.picoxr.com/document/spatial-toolkit/manage-app-icon/ （App Identity Configurator/SDF）
- https://developer-cn.picoxr.com/document/spatial-sdk/eye-tracking/ · /hand-tracking/ · /spatial-mesh/ （PICO 运行时权限）
- https://developer.picoxr.com/document/distribute/app-information-review/ · /sign-your-app/ · /about-app-hardening/ · /unity/camera-image-data-management/ · https://developer.picoxr.com/terms/

平台基线与监管：

- https://developer.android.com/guide/practices/page-sizes · https://source.android.com/docs/security/features/apksigning · https://developer.android.com/tools/publishing/app-signing
- https://www.miit.gov.cn/jgsj/xgj/wjfb/art/2023/art_dd783a581c9644a4aee10afa582811db.html （App 备案通知）· https://www.nppa.gov.cn/bsfw/jggs/yxspjg/ （游戏版号查询）

应用侧依据（本地只读）：

- `/Users/ln/Developer/Personal/holovoice-xr/android/app/src/main/AndroidManifest.xml`
- `/Users/ln/Developer/Personal/holovoice-xr/android/app/build.gradle.kts`
- `/Users/ln/Developer/Personal/holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/platform/LaunchActivity.kt`
- `/Users/ln/Developer/Personal/holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/ui/HoloVoiceMainWindow.kt`
- `/Users/ln/Developer/Personal/holovoice-xr/README.md` · `/Users/ln/Developer/Personal/holovoice-xr/LICENSE`
- 同日 HoloVoice XR 只读隐私/安全审计报告（端点、存储、依赖、签名产物、风险观察 8 条）
- `/Users/ln/Developer/Personal/pico-space-pro-kit/internal/system/preflight.go`（R1001 图标不透明像素与 16KB ELF 预检闸门）
- 平台调研本地存档：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-dev-account.md`、`monetization.md`、`pico-official-dev.md`；`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/DISTRIBUTION_AND_STORE.md`

> 本文为合规准备文档，不构成法律意见；资质与分级的最终口径以 PICO 控制台、工单书面答复及主管部门要求为准。
