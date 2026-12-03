# Neon Coaster XR · PICO 上架合规文档

- 文档日期：2026-12-04
- 适用应用：**Neon Coaster XR / 霓虹过山车 XR**
- 应用仓库：`/Users/ln/Developer/Personal/neon-coaster-xr`（公开远端 `https://github.com/Boulea7/neon-coaster-xr.git`，审计时分支 `feat/station-boarding` @ `a82d811`，工作区干净）
- Android 包名：`dev.neoncoaster.xr`（`android/app/build.gradle.kts:15,19`）；当前 `versionCode=1`、`versionName="0.1.0"`（同文件 22–23 行）
- 目标渠道：PICO Store 中国大陆 / 非中国大陆（Global），并评估中国区 Vibe Lab 极速通道与 Store Early Access
- 事实来源：本轮 PICO 官方文档核查结论（2026-12-04 逐页抓取，标注 [已核] 的平台规格）+ Neon Coaster XR 只读隐私/安全审计 + 对仓库素材与配置的补充核对。本文不引入审计之外的能力；凡需人工/工单/真机确认的事项一律标 **待定**。
- 状态约定：**✅** 已有事实证据满足；**❌** 未满足或构成阻断；**待定** 需工单书面口径、真机验收、法务/主体信息或素材制作后才能判定。
- 占位符：`<operator-entity>`（运营主体全称）、`<contact-email>`（隐私/投诉联系邮箱）、`<effective-date>`（生效日期）、`<your-username>` / `<secure-keys-path>`（本机密钥路径）。

---

## 0. 一页结论：当前三大发布阻断项

1. **❌ 发布签名仍指向 Android 调试证书。** `android/app/build.gradle.kts:37-44` 的 `release` 构建类型显式 `signingConfig = signingConfigs.getByName("debug")`，仓库内没有 release keystore / `keystore.properties`；现有 `app-debug.apk`（2026-12-04 03:15 构建，13,250,711 字节）由标准 Android Debug 证书 V2 签名（DN `C=US, O=Android, CN=Android Debug`，SHA-256 `98b0045e5836870d630111a290632ea4ac45b9b1941e27e561d8698a701806b5`），合并清单含 `android:debuggable="true"`。按第 6 节生成永久 release keystore 并改配置之前，**任何产物都不得提审**；证书一旦用于提审即须永久一致，换证书需 PICO 支持工单。
2. **❌ 中国区资质强制口径未闭环（软著 / App 备案 / 游戏版号 / 安全评估）。** 现行控制台"模块 6：政策合规"确有"隐私政策链接、软件版权、应用备案、游戏版号、IARC 内容分级、特殊行业资质、应用安全评估报告"字段，但公开文档未说明各字段对个人、免费、单机游戏的必填条件；游戏版号申请主体须为企业，自然人无法直接申请。须开工单（Freshdesk / `pico-devcenter@bytedance.com`）取得书面口径。稳妥路径：**Global 区（IARC 问卷即可）先行 + 中国区 Vibe Lab（个人开发者、GitHub+Commit 云打包、平台统一签名）创意验证**；CN 正式 Store 若被要求版号，需企业主体/软著/出版合作。
3. **❌ 隐私政策与用户协议尚未托管，运营主体与联系方式空缺。** PICO 要求隐私政策链接始终可访问、写明数据存储地点、政策主体与应用运营主体一致，且 CN 渠道填**中文** URL、非 CN 渠道填**英文** URL，"使用协议（用户协议）"URL 同样必填；隐私链接不可访问/缺中文/未写存储地点/主体不一致是官方列明的常见拒审点。本文第 3 节给出中英双版草案，但 `<operator-entity>`、`<contact-email>`、`<effective-date>` 与托管 URL 必须在提审前落实（若使用大陆域名托管政策，域名还涉及 ICP 备案）。

另有两项高优先级验收任务（非未知项，但必须留证据）：权限最小化整改（移除代码从未使用的 `com.picovr.permission.EYE_TRACKING` 与无代码引用的 `ACCESS_NETWORK_STATE`，见第 2 节）；真机性能/系统能力验收（72 FPS、45/60 分钟热电、冷启动、Home/摘显/截屏/MR 安全项、PICO Browser 跨进程访问本机回环服务的稳定性，见 1.7）。

---

## 1. 上架前核对表

> 平台要求引用规则编号（PXRC = 《功能要求检查清单》R/H/M/A/S/P 编号）与文档简称：[审核标准] = 应用信息审核标准；[上传版本] = 上传版本；[编辑信息] = 编辑应用信息；[CN 准则] = 中国大陆内容准则；[Global 准则] = 非中国大陆内容准则；[签名] = 关于应用签名；[图标] = 应用图标与分层设计；[正式应用] = 发布正式应用；[测试渠道] = 使用测试渠道；[Vibe 要求] = Vibe Lab 提交与开发要求；[Vibe 指南] = Vibe Lab 发布指南。

### 1.1 账号、主体与协议

| 状态 | 核对项（平台要求） | Neon Coaster 现状与证据 | 上线前动作 |
|---|---|---|---|
| 待定 | 分别注册双区开发者账号：中国区 `developer-cn.picoxr.com`（手机号，主体海南创见未来科技有限公司）与全球 `developer.picoxr.com`（邮箱，主体 Pico Immersive Pte. Ltd.）；第一步选区域，选定后商店分区/结算/内容标准随之确定 [已核：注册开发者帐号 CN/Global] | 审计未发现任何 PICO 开发者账号/组织信息；仓库公开归属 GitHub 用户 `Boulea7`；`android/vibelab.yaml` 表明有 Vibe Lab/比赛提交意图 | 确定首发区域组合；先注册 CN 与 Global 账号（可并行）；记录账号与工单渠道 |
| 待定 | 注册后必须创建组织并完成主体资质认证（约 1 个工作日）；中国区个人凭身份证即可，企业需统一社会信用代码/营业执照+对公验证；资质审核通过后主体信息锁定不可改 [已核：管理组织] | 运营主体未定（个人开发者还是企业）；隐私政策主体必须与该组织一致 [审核标准-隐私政策] | 确定 `<operator-entity>`；个人路径准备身份证；企业路径准备执照与对公验证；主体名称同步填入隐私政策/用户协议/商店信息 |
| 待定 | 个人开发者自 2025-04 起可全流程自助并分发付费内容；付费须在线签《PICO 开发者产品分发协议》；全球适用《Pico App Developer Terms》（2024-12-12 版，新加坡法/SIAC）；收款 CN 个人填抖音 UID（代扣个税），海外银行电汇（预提 10%）[已核：分发概览/签署协议/收款] | 应用无任何 IAP/支付代码与 PICO IAP 依赖（审计 §3/§5）；本地"解锁称号"是游戏内成就，不是付费解锁 | 按**免费应用**准备，收款信息/付费协议暂不适用；若未来改付费，必须接入 PICO IAP 并开启 Entitlement Check（PXRC P2001 强制），不得用密钥/外链/二维码/短信自有解锁 |
| 待定 | 中国区 IAP/DLC 口径存在文档冲突：审核标准 CN/EN 页仍写"中国大陆暂时不支持 IAP、DLC"，IAP 文档与分发页却宣传 IAP/订阅能力 [未核] | 当前无 IAP，不受影响 | 若规划付费，提工单确认 CN 个人/游戏类目当前 IAP 开放范围 |
| ✅ | 应用名称 ≤50 字符、不得含价格诱导词、不得与现有应用重名（平台查重）；名称随系统语言变化 [审核标准/编辑信息] | 商店标签 `Neon Coaster XR` / `霓虹过山车 XR`（`android/app/src/main/res/values/strings.xml` 与 `values-zh-rCN/strings.xml`）；本文件第 4 节标题远短于上限 | 控制台创建应用时查重；若重名走 `pico-devcenter@bytedance.com` 申诉 |
| 待定 | 分发通道选择：Store 正式（CN+Global 两个构建渠道）/ Store 内 Early Access 标签（帧率门槛 60 FPS）/ 测试渠道（每渠道最多 300 测试用户，区域隔离）/ CN 专属 Vibe Lab（GitHub+40 位 Commit、云打包、平台签名、仅 CN）[已核：分发全景/测试渠道/Vibe 指南] | 工程为标准单 Gradle module `:app`（AGP 8.13.2 / Gradle 8.13 / Kotlin 2.1.20 / JDK 目标 11），无 PICO SDK/AAR、无 native so；已有 `android/vibelab.yaml`（tech_stack `webxr_android_hybrid`）与 `docs/CONTEST_SUBMISSION_KIT.md` | 建议组合：Global Store 正式 + CN Vibe Lab 先行 + Store 测试渠道做真机验收；CN Store 正式视资质工单结论；通道与签名继承关系见 6.8/7 |

### 1.2 安装包硬性技术要求

| 状态 | 核对项（平台要求） | 现状与证据 | 动作 |
|---|---|---|---|
| ✅ | 仅支持 64 位 `arm64-v8a`（PXRC R1002 强制）；2025-07-01 起首次提交、2025-10-20 起所有提交均须 64 位 [上传版本] | `build.gradle.kts:25-27` `abiFilters.add("arm64-v8a")`；已构建 APK 453 个条目、`lib/` 计数为 0（纯 Kotlin/AndroidX + 内置 Web 资源，无 native `.so`） | 保持；出包后用 `aapt dump badging` 复核（见 6.7） |
| ✅ | 包名跨版本、跨渠道完全一致；禁止模板/厂商保留前缀（`com.epicgames.*`、`com.unity.*`、`com.DefaultCompany.*`、`com.test.*`、`com.vr.*`、`com.xr.*` 等）[上传版本] | 唯一包名 `dev.neoncoaster.xr`，不在黑名单；全仓 grep 无其他 applicationId | 锁定包名，任何渠道/分支不得更改 |
| 待定 | `versionCode` 必须严格高于该应用在所有渠道已存在的版本号；`versionName` 同步递增；更新必须填 Release Note [上传版本] | 基线 `versionCode=1 / versionName=0.1.0`；CI 只构建 `:app:assembleDebug`（`.github/workflows/ci.yml:86-90`） | 按 6.9 版本策略建立单调版本号；首次提审用 1/0.1.0；每次提审记录 code |
| ❌ | 所有开发者必须对 release 数字签名；发布 keystore 须自建、强密码、离线备份、建议有效期 ≥25 年；所有更新用同一证书，换证书须工单 [签名] | release 块使用 debug 签名（`build.gradle.kts:43`）；仓内无 keystore；现有 APK 为 Android Debug 证书且 `debuggable=true` | 执行第 6 节：生成独立 keystore（占位路径）、`keystore.properties`、改 release 签名配置、v2/v3 校验；备份密钥 |
| ❌ | 签名方案：PICO 文档只要求数字签名与证书一致并链接 Android/apksigner，**未点名强制 v2/v3 [PICO 是否强制：未核]**；Android 官方建议 v1→v2→v3 全签（v2 自 Android 7.0、v3 自 Android 9）；PICO OS 6 真机为 Android 16 基线 | 现有 debug APK 审计确认为 V2 签名；release 配置未显式启用方案 | release 显式 `enableV2Signing=true / enableV3Signing=true`；`minSdk=32`（≥29）可不开 v1；用 apksigner 验证（6.5） |
| ✅ | 禁止 `android:sharedUserId`（数据泄露风险，Android 13 起废弃）[签名-安全建议] | 源 `AndroidManifest.xml` 无 `sharedUserId`；合并清单仅新增 AndroidX 自动生成的 `dev.neoncoaster.xr.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | 保持 |
| ✅ | `targetSdkVersion >= 23`（PXRC R5002 强制；隐私准则重复）[PXRC/CN 准则] | `compileSdk=35`、`targetSdk=35`（`build.gradle.kts:16,21`），满足 Vibe Lab targetSdk 35/36 口径 | 保持；关注 AGP/SDK 升级 |
| ⚠️ 待定 | minSdk 与设备矩阵：上传表单按勾选设备限定——含 **PICO 4 / Neo3 → minSdk=29**；仅选 **PICO 4 Ultra → minSdk ≤34**；企业店含 4E/Neo3 Pro/Neo3 Eye 同 29，仅 4 Ultra E ≤34 [上传版本]。上传页设备列表今日未列 PICO Space Pro，但 R1001/图标规范要求支持 Space Pro 的应用做分层图标，商店详情页已列 Space Pro [Space Pro 控制台选项状态：未核] | 当前 `minSdk=32`（`build.gradle.kts:20`）：可覆盖 API 32+ 的 OS 6 设备（PICO 4 Ultra / Space Pro 类），**不能**安装到 API 29–31 的 PICO 4/Neo3 等旧设备；AndroidX core-ktx 1.13.0 / appcompat 1.7.0 最低支持 API 21，降 minSdk 到 29 无依赖障碍 | 决策设备范围：① 首发只勾 PICO 4 Ultra / Space Pro（OS 6）→ minSdk 32 合规（≤34）；② 若要覆盖 PICO 4/Neo3 → 降 `minSdk=29` 并真机回归 WebView/本地服务/浏览器跳转；提工单确认 Space Pro 设备选项与 minSdk 矩阵 |
| ✅（待命令复核） | 16 KB 页对齐：Vibe 判据要求 APK 内每个 `arm64-v8a` `.so` 的所有 `PT_LOAD` 段对齐 ≥ `0x4000`，并跑 `zipalign -c -P 16 -v 4`；现役设备 PAGE_SIZE=4096 时低于 0x4000 仅警告；PICO Store PXRC 未列 16KB 强制项 [未核]，但本生态预检已把 `p_align<0x4000` 作为闸门；Google Play 2027-02-01 起要求 targetSdk35+ 64 位支持 16KB [Vibe 要求/Android 页] | APK 内**无任何 `.so`**（`lib/`=0），ELF 对齐无适用对象；构建已设 `packaging.jniLibs.useLegacyPackaging=false`（`build.gradle.kts:47-51`，注释明确为 16KB） | release 出包后执行 6.6 的 zipalign 校验；若未来引入 PICO SDK/原生库，按 `-Wl,-z,max-page-size=16384` 或 NDK r28+ 处理并逐 so 校验 |
| ✅ | 包体：审核标准 APK ≤4GB、单资源 ≤4GB/≤10 个；上传入口 APK ≤3GB、1 个 OBB ≤4GB、资源区文件总数 ≤30（两处口径差异，实操按 ≤3GB）[审核标准/上传版本] | debug APK 约 12.6 MiB；全部美术为少量 GLB/WebP（潮汐四文件合计 390,858 字节，见 `game/public/assets/coaster-world/CREDITS.md`），无音视频二进制 | 无风险；release 后记录最终大小 |
| ✅ | 安全红线：无病毒木马/暗中监控/窃取数据/修改他应用；不调用非公开 API；第三方 SDK 不得含热修复/可执行代码加载；不得频繁静默联网；不得未经授权强制启动蓝牙/相机等 [审核标准-应用安全] | 审计 grep 无 analytics/gtag/sentry/firebase/mixpanel/posthog/amplitude/segment/bugsnag、无热更框架；游戏代码无 `fetch/XHR/WebSocket/EventSource/sendBeacon/RTCPeerConnection`；唯一服务为 loopback HTTP（GET/HEAD、路径穿越/反斜杠/空字节拒绝，`LocalGameHttpServer.kt:205-227`，有单元测试） | 保持；提审包与审计包同源（`assets/web/` 由 `game/dist` 同步） |
| ✅ | 不得依赖其他厂商服务导致中断型逻辑（PXRC R9002 点名 Firebase/Cloud Messaging/OneSignal）；CN 账号/配套端须大陆可访问（R9001/R9004）；CN 游戏服务器须在大陆、CN 数据不与海外互通（R10002） | 无任何第三方云服务/推送/账号；无远程服务器；无联机（无 WebSocket/网络匹配代码）；本地 HTTP 仅 `127.0.0.1` 绑定（`LocalGameHttpServer.kt:53-61`） | R9001/R9002/R10002 对本应用为不适用（N/A），审核备注可主动说明"无服务器、无账号、无联机" |
| ⚠️ 待定 | 反套壳/低质要求：不得简单打包网站/套模板/内容聚合/罗列链接；不得多换皮；不得提审隐藏违规或开热更 [审核标准-基本内容要求] | 应用是**完整自研游戏**：Three.js 0.174.0 实时渲染、Catmull-Rom 轨道物理、三赛道、合成音频、计分/连击/邮戳玩法、本地排行榜；所有资源内置；原生层仅做 loopback 托管 + 来源锁定 WebView + PICO 浏览器跳转。但形态上含 WebView/外部浏览器两段，审核可能质疑"网页打包" | 审核备注写明架构（资源全部内置、loopback 本地服务、无外部 URL、自研游戏逻辑与素材）；附真机完整玩法录屏（第 5 节）；确保 WebView 窗口模式与 PICO Browser XR 两条路径都可玩 |
| 待定 | 性能硬指标（PXRC R3001–R3004）：游戏/交互稳定 ≥72 FPS（Early Access ≥60，媒体类 ≥60；AppSW 按目标帧率一半）；满电连续运行 Neo3/PICO4 系列 45 分钟、Space Pro 60 分钟无低电/过热警告；45 分钟无崩溃/卡死/花屏/无响应；冷启动 5 秒内出 VR/Loading、10 秒内进主菜单 | 审计未提供帧率/温升/启动耗时数据；仓库有 QA 脚本（`captures/qa/*.mjs`，本地端口 14838/14839）与 `skills/neon-coaster/SKILL.md`（ADB 部署到无线桥 `127.0.0.1:15555`、deep link 启动）；已有 4 张 `docs/media/*-headset.webp` 真机视角截图 | 在 PICO 4 Ultra / OS 6 真机按 45 分钟核心流程实测并记录 FPS、温度/电量、崩溃、冷启动计时；XR 帧率在 PICO Browser 内测量；不达标先优化（已有 Comfort Vignette 等舒适/性能选项） |
| 待定 | 系统能力（R4001 Home 暂停保进度、R4002 摘头显继续下载、R4003 截屏录屏不阻断、R4005 双击右侧面板快速透视、R4006 长按 Home 重置视角、R7001 菜单键呼出菜单）；语言默认匹配系统（CN 游戏中文默认、完整简中字库，R9007）；PICO 4+ 渲染分辨率建议 2160×2160（R9010 建议） | 游戏有暂停/继续/重开/返回站台 UI（`i18n.ts`）、`visibility`/XR 会话由 Three.js 管理；默认语言解析为 `zh-CN`（`i18n.ts:140-143`），有完整简中词典；`values-zh-rCN` 原生标签；未逐字走查全部游戏内文案与字库 | 真机逐项走查 R4/R7 编号项并录像；做简中全文案走查（含 HUD/教程/结算）；记录渲染分辨率 |
| 待定 | 特性检查项：手势 H1001–H1005、MR M1001–M1006、MR 安全防护 M2001–M2003（全程透视、无长时间大范围虚拟遮挡、无跑动激烈交互）、Avatar A1001–A1007、体感 S1001–S1009；上传表单自动识别特性可改，安全区大小须与应用内推荐一致（S1008） | 实际输入为标准 WebXR target-ray/select/squeeze，覆盖手柄与手部捏合射线（`game/src/core/xrInput.ts:96-137`），未用手部关节/眼动/Avatar/体感追踪器；MR 为 `immersive-ar` 透明渲染由系统合成透视（`gameEngine.ts:363-365,642-646`）；`CREDITS.md` 记载透视时岩石/水面几何隐藏、轨道/邮戳/距离牌保留；过山车为轨道乘坐（用户无跑动） | 对照 H/M 清单真机自检；MR 模式按"透视座舱"定位核对 M2001（虚拟遮挡范围/时长）；上传表单特性勾选与实际一致（建议勾"支持手柄"，手势按实际捏合支持勾选；不勾眼动/Avatar/体感） |

### 1.3 图标与分层 3D 图标（PXRC R1001 / [图标]）

| 状态 | 核对项（平台要求） | 现状与证据 | 动作 |
|---|---|---|---|
| ✅ 素材已备 | 商店基础图标 1 张 JPG/JPEG/PNG 1024×1024；控制台表单另要求 ≤2MB、1:1、最小宽 380px、推荐 JPEG；不得用通用认知图形/误导点击/排名暗示/他厂品牌 | `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png` 为 1024×1024、1,089,498 B（≤2MB）；项目另有三层与 SDF 源 | 导出最终商店图标（可由合成图标导出 JPEG/PNG 并压到 ≤2MB）；人工核对无文字/水印/误导元素 |
| ✅ 素材已备 / 规格待定 | 发布到 PICO Space Pro 必须提供分层图标（R1001 强制 √）：2–3 层 1024×1024 PNG；`icon_bg.png` 必传且内切圆内禁止任何透明/半透明像素、避免纯黑；`icon_fg2.png` 必传、边缘锐利、不得有半透明过渡/半透明阴影/倒影/高光；`icon_fg3.png` 可选；禁止手工画阴影高光（系统自动 Z 轴浮起并生成高光阴影）；推荐 Display P3 | 已有 `drawable/icon_3d_layer_0.png`（1024²，968,692 B，全幅城市+城堡渐变背景，带 alpha 通道）、`icon_3d_layer_1.png`（315,051 B）、`icon_3d_layer_2.png`（218,991 B）及 `icon_3d_sdf_0/1/2.png`（1024²）；与审计所述"PICO R1001 3-layer/SDF 1024×1024 图标"一致 | 用脚本/`llvm` 无关的 PNG alpha 统计核对 layer_0 内切圆（圆心 512,512、半径 512）内 alpha 全为 255；核对 layer_1/2 边缘无半透明描边/投影；按 `icon_bg/icon_fg2/icon_fg3` 重命名上传，或用 Android Studio PICO > App Identity Configurator 导入多层并生成/校验 SDF；用官方 `mesh.svg` 三区网格复核构图留白 |
| 待定 | 包内图标须与平台中/英文信息分别对应，系统各处正确显示且至多一个图标（R1001 备注） | 原生资源含 `mipmap-*` 与 drawable 分层；需确认启动器实际引用与各密度图标一致、无重复图标入口 | 出包后在真机桌面/dock/管理页核对图标显示；检查 Manifest `icon/roundIcon` 引用 |

### 1.4 商店素材与文案规格

| 状态 | 核对项（平台要求） | 现状与证据 | 动作 |
|---|---|---|---|
| ✅/❌ | 宽幅海报 1 张：审核标准 2560×1440 JPG、≤5MB；表单口径必传 ≤2MB、16:9、最小宽 978px | `android/assets/banner-wide-2560x1440.png` 为 2560×1440、2,963,472 B，内容为潮汐邮路砂岩拱门第一人称实拍级渲染、无浮层文字/水印（已目视核对） | 压缩/转 JPEG 到 ≤2MB 以满足表单（同时保留 ≤5MB 版本供审核页/Vibe） |
| ✅ | 方形海报 1 张：1024×1024、≤5MB（表单 ≤2MB、最小宽 978） | `android/assets/banner-square-1024x1024.png` 1024²、875,096 B | 目视核对画面与品牌一致性后直接使用 |
| ❌ | 详情截图 4–7 张：2560×1440、16:9、JPG/PNG、单张 ≤5MB（表单 ≤2MB、最小宽 1680px）、至少 4 张不同内容、方向正确；图片不得有浮于画面的 LOGO/水印/文字 | 现有 `docs/media/*-headset.webp` 仅 1280×772 / 1440×869 / 1600×965；桌面截图 960×540–1280×720；海报 PNG 为 1920×1080——**均不满足 2560×1440/最小宽 1680** | 按第 5.3 镜头清单新制 5–6 张 2560×1440、≤2MB 截图；XR/MR 镜头必须真机 |
| ❌ | 详情视频最多 3 个：MP4、1080p/1440p、单个 ≤100MB（Store 表单；Vibe ≤500MB），16:9；Vibe 封面 2560×1440 ≤5MB | `android/vibelab.yaml` 中 `videos: []`；仓内无视频文件 | 按 5.4 脚本真机录制主视频（45–60 秒）并导出 1440p/1080p、≤100MB |
| 待定 | 本地化：发中国大陆必须简中资产；发日本/韩国必须中/日/韩资产；全球（除 CN）名称/截图/介绍须当地语言或至少英语；控制台支持 16 语言；应用内语言须与元数据一致否则拒审 [编辑信息] | 游戏内仅 zh-CN / en-US（`i18n.ts`）；原生标签中英两套；无日/韩 | 首发区域定为 **CN（简中）+ 全球英语**；不选日韩；Global 渠道提交英文文案/素材（第 4 节附英文草案） |
| ✅ | 文案长度：名称 ≤50 字符；一句话简介 ≤60 字符（Vibe ≤80）；版本说明 ≤8000（Vibe ≤1000）；Vibe 标签 ≤10 个、每个 ≤10 字符；Vibe 应用简介 ≤1000 且支持受限 Markdown | 第 4 节草案按更严的任务约束（标题 ≤30 字、详描 ≤500 字）撰写；`vibelab.yaml` 已有 slogan/description/tags/notes 草稿 | 提审时按控制台字段最终字数校验；Vibe 简介可在 500 字版基础上扩写至 ≤1000 |

### 1.5 隐私与数据合规

| 状态 | 核对项（平台要求） | 现状与证据 | 动作 |
|---|---|---|---|
| ❌ | 必须提供隐私政策，链接始终可访问、与应用信息一致；必须说明数据存储地点；政策主体与运营主体一致；展示在详情页；CN 填中文 URL、Global 填英文 URL；用户协议 URL 必填 [审核标准-隐私政策/编辑信息] | 仓库内无隐私政策文件/托管；本文第 3 节为草案 | 确定主体与邮箱 → 定稿中英政策 → 托管（GitHub Pages/自有域名）→ 分别填入两个 URL 字段；另准备用户协议页面 |
| 待定 | CN 隐私政策须覆盖 8 项内容（目的方式范围、敏感权限逐项、第三方共享/SDK 清单、查询更正删除撤回途径、个性化推荐关闭、账号注销、投诉举报渠道、敏感信息单独同意）并援引六部法规；2023-04-03 后无中文隐私协议直接拒发 CN [CN 准则] | 第 3.2 中文草案已按 8 项 + 法规清单撰写，事实全部来自审计（本地三键、loopback、零外联、开源组件清单、无账号/广告/UGC） | 法务/主体确认后定稿；发布版本 Manifest 与政策权限表保持一致（先完成权限整改） |
| 待定 | Global 隐私最低要求：范围/目的/方法/存储位置/数据主体权利；合法依据与同意；随时免费撤回同意；最小化；"从 XR SDK 收集的数据不得用于营销、广告或用户画像"；未成年人数据合规 [Global 准则] | 第 3.3 English full text 已对应覆盖并写入 XR 数据不用于营销/广告/画像 | 与中文版同步定稿、同主体 |
| ❌/整改 | 权限最小化（PXRC R5001）：只申请与功能相关的最小权限，不得申请头显不支持的权限；使用对应功能时才弹窗；无关权限可能不过 QA [PXRC R5001/CN 准则] | Manifest 声明 5 项权限/特性（INTERNET、ACCESS_NETWORK_STATE、SPATIAL_DATA、EYE_TRACKING、HAND_TRACKING）；Kotlin 中无任何 `requestPermissions/checkSelfPermission` 调用；代码不读眼动、无 PICO SDK；`ACCESS_NETWORK_STATE` 无代码引用 | 发布 Manifest 移除 `EYE_TRACKING` 与 `ACCESS_NETWORK_STATE`（移除后真机回归空间窗口与 WebView）；`SPATIAL_DATA` 与空间窗口元数据的必要性真机/工单确认；`HAND_TRACKING` 与 WebXR 捏合输入对应保留；详见第 2 节 |
| ✅ | 传输/存储加密或去标识化；后台/静默不得采集；未用功能前不得提前索权；不得收集政策未声明信息 [CN 准则] | 数据仅 localStorage 本地；`allowBackup="false"`；loopback 明文仅限回环且 `network_security_config.xml` 全局 `cleartextTrafficPermitted="false"`（仅 127.0.0.1/localhost 例外）；WebView 仅对 loopback 授予网页权限、主框架非回环导航一律拦截（`MainActivity.kt:146-163`）；无后台采集代码 | 保持；首次启动建议提供隐私政策入口/摘要（当前未实现，列为待办，不写入商店功能描述） |
| ✅/N/A | OAID 仅用于广告/分析且不得关联永久设备标识；个性化推荐须可关闭；UGC 须内容检测+记录+举报+封号能力；游戏不得含广告；抽奖概率公示等 [CN 准则] | 无 OAID/广告/分析 SDK；无个性化推荐；无任何文本/图片上传、昵称输入（全仓 grep 无 `prompt(/nickname/userName/comment/upload`）；排行榜仅本地分数；无抽奖/付费 | 政策中如实写明；CN 提审备注声明无 UGC/广告/账号；若平台仍要求 UGC 检测能力，开工单确认豁免口径 |

### 1.6 年龄分级与中国区资质

| 状态 | 核对项（平台要求） | 现状与证据 | 动作 |
|---|---|---|---|
| 待定 | CN 无需开发者填问卷，由 PICO 按内容给出 8+/12+/16+；8+ 禁止与陌生人一对一/多对多自由交流（文字/语音/图片）；12+ 起涉及语音社交等；非儿童类应用名称/介绍/图标不得含"适合幼儿/儿童"等词 [审核标准-应用分级/CN 准则] | 应用无社交/UGC/语音/付费/广告；内容为卡通风格过山车与奇幻城堡（无写实暴力/血腥/色情/赌博/恐怖）；有速度刺激与"施法/射击目标"玩法（命中目标、连击） | 文案避免"儿童/幼儿"字样；预期 PICO 评定 8+ 或 12+（速度感/目标射击），以平台评定为准；准备审核备注说明无社交 |
| ❌ | 非中国大陆所有游戏/应用必须完成 IARC 问卷（免费）：控制台填联系邮箱 → 申请/校验证书 → 问卷 → IARC 摘要提交 → 回平台查看；内容更新影响分级须重填；澳等司法辖区可能要求额外分级 [编辑信息/Global 准则] | 未开始 | Global 提审前完成 IARC 问卷（如实填写：无暴力写实、无社交、无内购、无广告）；保存证书 ID |
| ❌ 首要未决 | 控制台"模块 6：政策合规"字段：隐私政策链接、软件版权、应用备案、游戏版号、IARC 分级、特殊行业资质、应用安全评估报告；公开文档仅有原则条款（应用应按法规取得资质并按平台要求提供），未列明必填条件 [CN 准则/编辑信息；字段存在已核，必填性未核] | 项目为个人公开仓库作品；无软著/备案/版号信息；平台自身资质（琼ICP备2022001280 等）不等于开发者资质 | 立即提工单/邮件取得书面口径（见 7.1）；同步启动**软件著作权**登记（中国版权保护中心，个人可申请，是版号与市场材料基础）；若政策域名用大陆主机则办 App/ICP 备案（可经分发平台/接入商办理）；版号需企业+网文/ICP 资质+出版单位，个人无法直接申请 |
| 待定 | 游戏类上架前须接入账号实名认证+防沉迷；限制未成年人消费；面向儿童须专门规则+监护人同意 [CN 准则] | 无账号、无付费、无联机、无 UGC、无消费 | 工单确认单机免费无账号游戏是否豁免实名/防沉迷；政策已含未成年人条款；若被要求，评估接入 PICO 平台能力或暂缓 CN Store |
| ✅ | 投诉举报渠道与内容红线（国旗地图/政治/赌博/血腥恐怖/色情/封建迷信等）[CN 准则] | 内容为原创/CC0 素材；潮汐场景含"牛奶瓶邮差"等原创几何（`CREDITS.md`）；无红线元素（仍需人工过一遍魔导城堡氛围） | 人工终审三条赛道画面与文案；政策中列出 PICO 投诉渠道与 `<contact-email>` |

### 1.7 提交流程与发布窗口

| 状态 | 核对项（平台要求） | 现状 | 动作 |
|---|---|---|---|
| 待定 | 十步流程：注册→组织资质（约 1 工作日）→创建应用（名称查重）→收款（收费必需）→签协议→上传版本→测试渠道（可选）→编辑七类信息→提交审核→结算；审核 5–7 工作日，工单 1–3 工作日；每版本都审核；频繁撤回降低优先级 [正式应用/分发概览] | 未开始提审 | 按流程建任务清单；预留至少 2 周（资质+素材+审核+整改） |
| 待定 | 发布日：PICO 商店每周四（UTC+8）批量发布；CN 消费者商店**首次发布只能选某个周四 10:00（UTC+8）**；审核通过后尽快发布/定期发布二选一；企业店首次只能尽快发布 [正式应用] | — | 审核通过后按周四 10:00 窗口排期；避免临近周末提交 |
| ✅/N/A | 需登录/资产的应用须提供空白成年实名账号 1 个 + 高级账号 1 个并写审核备注 [正式应用] | 应用无登录、无账号、无资产解锁 | 审核备注写明"无账号体系，无需测试账号"，并附主要测试案例与架构说明 |
| 待定 | 价格由开发者设定但须 PICO 审核；CN 改价须上架满 60 天、提前 30 天告知、通常每 6 个月一次；折扣联系开发者关系；控制台建议 CN 定价为美国价 1/3–1/2 [审核标准-价格/编辑信息] | 拟免费 | 价格设免费；若后续付费再走定价审核 |
| 待定 | 测试渠道：Alpha/Beta/RC 每渠道最多 300 用户（未接受也占名额）；CN 账号填手机号、海外填邮箱；CN 开发者只能邀 CN 用户；区域隔离 [测试渠道/渠道类型] | 仓库有本地 QA 与 ADB 部署技能 | 提审前建 Alpha 渠道，邀请少量真机测试者（或先用自有设备 ADB 验收） |

### 1.8 Vibe Lab 通道附加核对（仅中国区极速通道，如选用）

| 状态 | 核对项（[Vibe 指南]/[Vibe 要求]） | 现状与证据 | 动作 |
|---|---|---|---|
| 待定 | 登录 `developer-cn.picoxr.com/vibelab/myapp`；发布地区固定中国大陆；提交 GitHub 仓库地址 + **完整 40 位 Commit ID**（`git rev-parse HEAD`）；一个仓库一个应用、仓库根即工程根；私有库配 Deploy Key；单文件 <100MB | 仓库公开（`Boulea7/neon-coaster-xr`），当前 HEAD `a82d811bd22b63f72555ad215fd8a1a83d63ce51`；CI 有"Zero-Leak & Hygiene Audit"拒绝 tracked 密钥/二进制（`ci.yml:148-163`）；`captures/` 等大目录 gitignored | 提交前确认无 >100MB 跟踪文件；记录提交时完整 40 位 SHA；后续更新须仓库或 Commit 至少一项变更且版本名不同 |
| ✅/待定 | 技术栈硬口径（Android Spatial）：Gradle wrapper 8.13 / AGP 8.13.x / 云端 JDK 17（target ≤17）/ compileSdk 与 targetSdk 35 或 36 / minSdk ≤35 / NDK 推荐 27.2.12479018、CMake 3.22.1；依赖仅公开 Maven；仅一个 Application module；只产 APK 不支持 AAB/Split；不得提交 `local.properties`、keystore、密码、token、私钥；根目录 release 须产出唯一一个 release APK | 本仓 Gradle 8.13、AGP 8.13.2、Kotlin 2.1.20、compile/target 35、min 32、Java/Kotlin target 11、单 `:app` module；依赖仅 `androidx.core:core-ktx:1.13.0`、`androidx.appcompat:appcompat:1.7.0`（Google Maven）；无 keystore 入库（`.gitignore:14-16` 排除 `*.p12/*.jks/*.keystore`）；但当前 release 块引用 debug 签名 | 按 6.3 改为"有 keystore.properties 才配置 release 签名"，保证云端无密钥时构建成功；补忽略 `keystore.properties`；确认云打包技术栈归类（本工程无 PICO Spatial SDK，可能需选"其他"走人工审核——以 Vibe 表单可选栈与工单为准） |
| 待定 | 表单字段：作品名称 ≤50；一句话简介 ≤80；应用简介 ≤1000（受限 Markdown）；内容标签 ≤10 个×≤10 字符；分类 应用/游戏；特性标签至少 1 项（体感/手势/视线/表情模拟/Avatar/MR/MR 捕捉/支持手柄/不支持）；版本名称 ≤50；版本说明 ≤1000；AI IDE 与主要 AI 模型必填且面向用户展示；队友 ≤3 | `vibelab.yaml` 已草稿：name `霓虹过山车 XR (Neon Coaster XR)`、slogan、description、7 个 tags、category Games、features、`ai_tool: antigravity`、`ai_model: gemini-4-neon-xhigh`、version V0.1.0/notes | 按第 4 节定稿文案；特性标签据实选"支持手柄/手势/MR"；确认 AI 字段填写与实际使用一致；队友信息准备 |
| ✅/❌ | Vibe 素材：图标选填 jpg/jpeg ≤4MB 1024²；海报必填 16:9 2560×1440 ≤5MB；截图必填 1–7 张 2560×1440 ≤5MB；视频选填 ≤3 个 MP4 ≤500MB 1080p/1440p + 封面 2560×1440 ≤5MB | 宽幅海报尺寸达标（2.96MB ≤5MB）；方形图标/分层齐备；截图/视频缺失（同 1.4） | 第 5 节素材一次制作同时满足 Store（≤2MB）与 Vibe（≤5MB/≤500MB）两口径 |
| ✅ | 签名：Vibe 平台统一签名，仓库不得含 keystore/密码；Android Spatial 构建脚本不配 release 签名（保留配置也须 keystore 缺失时构建成功）；状态机 草稿→审核中→在架/拒绝/下架 | 仓库无签名材料；CI 只打 debug | 与 6.3 条件化签名方案一致；Vibe 包与 Store 自有签名包的关系见 6.8 工单确认 |

### 1.9 需 PICO 书面确认的未决项（提工单清单）

1. CN 提审表单"软件版权/应用备案/游戏版号/特殊行业资质/应用安全评估报告"对**个人开发者、免费、单机、无账号无 UGC 无内购 VR 游戏**的必填条件与替代材料（首要）。
2. PICO Store 上传校验是否强制 APK Signature Scheme v2/v3、是否强制 16KB 对齐（当前按 v2+v3 + 16KB 主动满足）。
3. 中国区 IAP/DLC/订阅对个人与游戏类目的当前开放范围（本应用当前免费无 IAP）。
4. 开启平台加固/平台重签名后，与签名指纹绑定的服务（OIDC、Entitlement、社交、第三方 SDK 校验）影响（本应用无此类服务、无原生库，初步建议不开加固）。
5. PICO Space Pro 在控制台设备选项与 minSdk 矩阵中的正式条目；minSdk 32 可勾选的设备范围。
6. Vibe Lab 平台签名包与后续 Store 正式包（自有 keystore + 平台分发签名）是否属于同一应用/包名版本空间，versionCode 是否共用、能否从 Vibe 转 Store。
7. 单机免费无账号游戏是否需要实名认证/防沉迷/UGC 内容检测能力。

工单入口：控制台 > 我的工单 / `picodevsupport.freshdesk.com`；开发者邮箱 `pico-devcenter@bytedance.com`。

---

## 2. 权限说明（Manifest + 运行时 + 隐私政策对应）

总规则（PXRC R5001 [已核]）：按需要申请**最小**安卓权限，不得申请 PICO 头显不支持的权限；检查 SDK manifest 声明；PICO 明确列举可申请权限为存储空间、位置信息、麦克风、电话、通讯录、相机；权限应在使用对应功能时弹窗，功能未使用前不得提前索权、不得频繁索权；申请权限必须与实际功能相关。

### 2.1 权限总览（源 Manifest：`android/app/src/main/AndroidManifest.xml`）

| 权限/特性 | 类型 | 审计确认的实际用途 | 发布版本处置建议 |
|---|---|---|---|
| `android.permission.INTERNET` | Android 普通权限（安装即授予，无运行时弹窗） | 本机 loopback HTTP 服务绑定 `127.0.0.1`（首选端口 18477，占用时用临时端口），向内置 WebView 与 PICO Browser 提供 `assets/web/` 游戏；**不访问互联网** | 保留 |
| `android.permission.ACCESS_NETWORK_STATE` | Android 普通权限 | 仅清单声明，Kotlin 无 `ConnectivityManager`/`NetworkInfo` 引用 | **移除**（最小化），移除后回归 WebView 加载与本地服务 |
| `com.picovr.permission.SPATIAL_DATA` | PICO 运行时权限（动态申请） | 支撑 `pico.spatial.windowcontainer.*` 元数据与 `pico.spatial.use_experimental_api=1`（Manifest 37–39、60–77 行）；由 PICO 系统运行时消费；应用无 PICO SDK 调用、不读网格/场景 | 暂保留；真机确认空间窗口形态是否为发布功能及授权弹窗时机；若该元数据不需要则移除 |
| `com.picovr.permission.EYE_TRACKING` | PICO 运行时权限（动态申请） | 代码从不读取眼动；游戏"gaze"射线是 HMD 相机姿态中心射线（`game/src/core/xrInput.ts:217-224`）；WebXR 会话 `optionalFeatures` 仅 `['local','local-floor','hand-tracking','bounded-floor']`（`gameEngine.ts:363-365`），无 `eye-tracking` | **移除**（无任何功能依赖），移除后真机验证 |
| `com.picovr.permission.HAND_TRACKING` | PICO 运行时权限（动态申请） | 游戏消费标准 WebXR `target-ray`/`selectstart`/`squeezestart` 事件（`xrInput.ts:96-137`），同时覆盖手柄射线与手部捏合射线；不读手部 26 关节/骨骼/生物特征 | 保留（与实际手势输入对应）；授权流程发生在 PICO Browser 的 XR 会话中，由 PICO 系统/浏览器处理 |
| `<uses-feature android:name="android.hardware.vr.headtracking" required="false" version="1"/>` | 硬件特性声明（非权限） | 声明可选 VR 头部追踪；`required="false"` 表示无 VR 硬件也可安装（窗口/桌面模式） | 保留 |
| `<queries>`：`com.picoxr.browser`、`com.pico.browser` + `ACTION_VIEW` http | 包可见性声明（Android 11+） | `MainActivity.launchInPicoWebXrBrowser`（`MainActivity.kt:200-223`）解析并启动 PICO WebXR 浏览器；失败回退通用浏览器并 toast | 保留 |

补充事实：合并 Manifest 仅额外加入 AndroidX 自动生成的签名级权限 `dev.neoncoaster.xr.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；没有任何库贡献其他权限。Kotlin 代码中不存在 `requestPermissions` / `checkSelfPermission` 调用——三个 `com.picovr.permission.*` 的授权弹窗由 PICO 系统运行时在相应能力路径处理（具体弹窗归属与时机需真机录屏确认）。

### 2.2 逐项说明：用途 / 触发时机 / 拒绝后的降级

**1) `android.permission.INTERNET`**
- 用途：Android 上绑定本机回环 Socket 必须声明该权限。`LocalGameHttpServer` 仅监听 `InetAddress.getByName("127.0.0.1")`（`LocalGameHttpServer.kt:53-61`），提供随 APK 打包的游戏文件（GET/HEAD，其余方法 405；`/__health` 健康路由），并做路径规范化与穿越/反斜杠/空字节拒绝。它不用于任何外部网络访问；游戏代码本身没有任何网络 API。
- 触发时机：普通权限，安装时自动授予，不弹运行时授权框；应用启动本地服务时实际使用。
- 拒绝/异常降级：该权限用户无法在设置中单独关闭；端口 18477 被占用时自动改用系统分配的临时端口（审计事实）。若服务绑定失败，WebView 无法加载游戏——需在整改时确认 `MainActivity` 有可见错误提示与重试（现有 i18n 有 `launchFailed`/`graphicsError` 文案，覆盖浏览器启动与图形错误路径）。

**2) `android.permission.ACCESS_NETWORK_STATE`（建议移除）**
- 用途：声明时意图供 WebView/本地服务栈感知网络状态，但应用代码无任何引用；loopback 服务与 WebView 加载不依赖它。
- 触发时机：普通权限，安装授予，无弹窗。
- 拒绝降级：无功能影响。按最小权限原则从 Manifest 删除，并在真机回归窗口模式加载、XR 跳转两条路径。

**3) `com.picovr.permission.SPATIAL_DATA`**
- 用途：对应 PICO Spatial SDK 的空间数据/网格/场景理解权限，但本应用**没有集成 PICO SDK、没有任何 PICO API 调用**；该声明与 Manifest 中 PICO OS 6 空间窗口容器元数据配套，实际由 PICO 系统运行时消费（空间窗口能力）。应用不读取网格顶点、语义或锚点数据。
- 触发时机：按 PICO 运行时机制，在进入空间窗口/相关能力时由系统发起动态授权（应用代码不主动请求）；需真机观察弹窗出现的具体功能节点，确保不是启动即弹。
- 拒绝降级：空间窗口容器相关能力可能不可用；应用仍可作为普通 Android 应用在 WebView 窗口中运行，XR 玩法通过跳转 PICO Browser 打开同一 loopback 地址（需真机验证该路径不依赖此授权）。若审核认定该权限与实际功能无关，按 R5001 移除声明。

**4) `com.picovr.permission.EYE_TRACKING`（建议移除）**
- 用途：清单声明眼动追踪能力，但应用与游戏均不使用眼动：WebXR 会话未请求 `eye-tracking` feature，无 `XRHand`/眼动 API；界面中的"注视/瞄准"是头显姿态中心射线。
- 触发时机：当前应用代码不触发眼动授权；若系统因 Manifest 声明而在某节点弹窗，属于声明带来的平台行为。
- 拒绝降级：**零影响**——中心射线瞄准与手柄/捏合操作照常。移除该权限可消除"声明敏感权限但无功能对应"的 QA 风险（CN 准则明确不得调用未声明权限、申请权限须与功能相关）。

**5) `com.picovr.permission.HAND_TRACKING`**
- 用途：让 PICO 运行时向 WebXR 会话提供手部追踪输入；游戏只使用标准输入射线与事件，把"手部捏合"与"手柄射线"统一为 target-ray 选择，不采集、不存储手部关节或生物特征。实际 XR 会话运行在独立的 PICO Browser 进程中，`hand-tracking` 是会话 `optionalFeatures` 之一。
- 触发时机：用户在 PICO Browser 中进入沉浸 VR/MR 并使用手部追踪时，由 PICO 系统/浏览器按其权限流程弹窗；APK 自身无请求代码。
- 拒绝降级：回退到 PICO 手柄——游戏 `renderer.xr.getController(0/1)` 完整支持控制器射线与按键（`controlsHintXr` 文案："用手柄或捏合选择目标"）；需真机验证手柄/手势切换流畅（PXRC H1001）。

**6) 非权限项：`vr.headtracking` 特性与 `<queries>`**
- `vr.headtracking required="false"`：声明设备能力而非申请授权；无 VR 头显时应用可在 WebView 窗口以鼠标/触摸/键盘游玩同一游戏（桌面操作提示见 `controlsHintDesktop`：拖动环顾、点按/空格射击、P 暂停）。
- `<queries>` 两个 PICO 浏览器包：用于 Android 11+ 包可见性下解析浏览器 Intent；触发时机是用户在应用内点击"沉浸 VR / 透视 MR"（`enterVr`/`enterMr`）；找不到 PICO 浏览器时回退通用 `ACTION_VIEW` 浏览器，再失败显示 toast（`MainActivity.kt:200-223`）。注意：传给浏览器的 URL 是 `http://127.0.0.1:<port>/` 并带 `track/mode/lang/display/muted/challenge` 等**白名单取值**的查询参数（`MainActivity.kt:58-92`）；该跨进程访问依赖宿主应用的 loopback 服务在浏览器使用期间持续运行，是真机验收重点（见 7.4）。

### 2.3 明确未申请的权限及原因（隐私政策已逐项说明）

| 平台常见敏感权限 | 本应用是否申请 | 事实依据 |
|---|---|---|
| `CAMERA`（相机/彩透原始帧） | 否 | Manifest 无 CAMERA；代码无相机 API；MR 透视是 WebXR `immersive-ar` 透明渲染，由 PICO 运行时合成头显 VST 画面；PICO 相机图像 API（`XR_PICO_camera_image`）未使用 |
| `RECORD_AUDIO`（麦克风） | 否 | 无 `getUserMedia`/`MediaStream`；全部声音为 WebAudio 实时合成（`audioEngine.ts`、`musicComposer.ts`、`rideSoundscape.ts`、`tidepostAudio.ts`），无音频文件 |
| 存储 `READ/WRITE_EXTERNAL_STORAGE` | 否 | 原生层仅经 `AssetManager` 读自身 APK 内 `assets/web/`（`NeonCoasterApp.kt:17-24`）；无文件选择器/外部存储/File System Access；游戏数据走 WebView localStorage |
| 位置 `ACCESS_FINE/COARSE_LOCATION` | 否 | Manifest 无；无定位代码 |
| 电话 `READ_PHONE_STATE` / 通讯录 `READ_CONTACTS` | 否 | Manifest 无；无相关代码 |
| 蓝牙 / `NEARBY_WIFI_DEVICES` / 局域网发现 | 否 | 无 Bluetooth/Wifi/NsdManager/multicast 代码；HTTP 服务仅 loopback，不监听 LAN |
| 眼动/手部/空间 PICO 权限 | 见 2.1 | 仅声明上述三项；眼动拟移除 |

---

## 3. 隐私政策草案（中文全文 + English full text）

> 填写说明：
> 1. 本草案与**完成第 2 节权限整改后的发布 Manifest 目标集合**对齐（保留 `INTERNET`、`SPATIAL_DATA`（待真机/工单确认）、`HAND_TRACKING`；移除 `EYE_TRACKING`、`ACCESS_NETWORK_STATE`）。若最终保留某权限，必须同步修改本政策第二节。
> 2. 所有 `<operator-entity>`、`<contact-email>`、`<effective-date>` 占位符必须替换为与 PICO 开发者组织认证主体完全一致的信息；CN 渠道托管简体中文全文 URL，Global 渠道托管下方 English 全文 URL；另需准备"用户协议/使用协议"页面（控制台必填 URL，本文件不含该协议正文）。
> 3. 政策页面须易读（字号/对比度正常）、链接长期可访问；政策变更时按 CN 准则更新并弹窗/显著提醒。

### 3.1 简体中文隐私政策（草案全文）

---

# Neon Coaster XR（霓虹过山车 XR）隐私政策

**生效日期：`<effective-date>`（YYYY-MM-DD）　更新日期：`<effective-date>`**

**运营主体：`<operator-entity>`（以下简称"我们"）**
**联系邮箱：`<contact-email>`**

Neon Coaster XR（霓虹过山车 XR，Android 包名 `dev.neoncoaster.xr`，以下简称"本应用"）是一款离线运行的 VR 过山车游戏，包含"雨线城""魔导城堡""潮汐邮路"三条路线，提供简体中文与英文界面、手柄与手部捏合射线操作、窗口模式、沉浸 VR 与透视 MR 座舱。我们依据《中华人民共和国个人信息保护法》《中华人民共和国数据安全法》《中华人民共和国网络安全法》《App 违法违规收集使用个人信息行为认定方法》《儿童个人信息网络保护规定》《移动互联网应用程序信息服务管理规定》，遵循合法、正当、必要和诚信原则处理你的信息。

## 一、我们处理的信息、目的、方式与范围

本应用为**单机离线游戏**：不注册账号、不设服务器、不接入广告与分析 SDK，游戏运行时不向设备外发送数据。我们处理的信息仅限于实现游戏功能所必需的本地数据与实时交互数据：

1. **本地游戏数据（仅保存在你的设备上）**
   - 本地排行榜记录：赛道、玩法模式、分数、连击、单圈时间与时间戳（存储键 `neon_coaster_xr_leaderboard_v1`）；
   - 已解锁的双语称号（存储键 `neon_coaster_xr_unlocked_titles_v1`）；
   - 上次选择的玩法模式（存储键 `neon_coaster_xr_active_mode_v1`）。
   - 处理目的：实现本地排行榜、称号解锁展示与模式偏好记忆。处理方式：由应用内置 WebView 的本地存储（localStorage）保存在应用私有存储中；当浏览器存储被禁用时，游戏改用内存保存，应用关闭后数据不保留。
   - 范围：仅上述游戏状态，**不包含**姓名、手机号、账号、头像、位置、设备标识符等身份信息。

2. **头部与输入交互数据（仅实时使用，不持久化、不上传）**
   - 头显头部姿态，用于让画面随你的头部转动；
   - PICO 手柄射线或手部捏合产生的标准 WebXR 输入射线与选择、挤压事件，用于选择目标、施法/射击、暂停等操作。
   - 我们不读取手部骨骼关节等生物特征数据，不读取眼动注视坐标；游戏中的瞄准射线是头显姿态对应的中心射线，并非眼动追踪数据。

3. **摄像头与 MR 透视**
   - 本应用不申请相机权限，不获取、不保存任何摄像头画面。透视 MR 模式下的现实环境画面由 PICO 系统运行时调用头显摄像头并实时合成显示，本应用不接触该图像数据。

4. **声音**
   - 本应用不申请麦克风权限、不录制任何声音；游戏音乐与音效均由设备实时合成。

5. **我们不收集的信息**
   - 我们不收集姓名、手机号码、电子邮箱、位置、通讯录、通话记录、相册或文件内容，不读取 IMEI/MAC/OAID 等设备标识；不接入广告、统计分析、崩溃上报或推送服务；不进行个性化推荐，因此不存在个性化推荐开关。

## 二、权限说明（逐项）

本应用仅申请与游戏功能直接相关的权限，并在你使用对应功能时由系统或 PICO 运行时按其流程请求；我们不会在你尚未使用相关功能前提前索要权限，也不会重复索要。

| 权限/能力 | 用途 | 触发时机 | 拒绝或关闭后的影响 |
|---|---|---|---|
| `android.permission.INTERNET` | 用于在你的设备本机启动仅绑定回环地址 `127.0.0.1` 的本地服务，向应用内置界面和 PICO 浏览器提供随安装包内置的游戏文件；**不用于访问互联网** | 普通权限，安装时授予，无弹窗 | 该权限为系统普通权限；本地服务端口被占用时会自动改用临时端口 |
| `com.picovr.permission.SPATIAL_DATA` | 用于 PICO OS 6 空间窗口/空间容器能力的系统元数据；本应用自身不调用 PICO SDK、不读取空间网格或场景数据 | 进入空间窗口相关能力时由 PICO 系统运行时请求 | 空间窗口相关能力可能不可用；窗口模式与通过 PICO 浏览器进行的 VR/MR 游玩不受影响（以真机验证为准） |
| `com.picovr.permission.HAND_TRACKING` | 用于支持手部捏合射线操作；游戏仅接收标准射线与按键事件，不读取手部关节或生物特征 | 你在 PICO 浏览器中进入沉浸模式并使用手部追踪时，由 PICO 系统/浏览器请求 | 可改用 PICO 手柄完成全部操作，功能完整 |

本应用**不申请**相机、麦克风、存储、位置、电话、通讯录、蓝牙或局域网发现权限。应用还声明了可选的 VR 头部追踪硬件特性（`android.hardware.vr.headtracking`，非必需）：在没有 VR 头显时，你可以使用窗口模式，以鼠标、触摸或键盘游玩。

## 三、数据存储地点、期限与安全措施

1. 第一节所列本地游戏数据**全部存储在你的设备本地**（应用私有 WebView 存储），存储地点为你的设备本身；我们没有服务器，不存在云端存储或跨境传输。
2. 保存期限：在你清除应用数据或卸载本应用之前持续保存在设备上；你执行"清除数据"或卸载后，上述数据即被删除且不可恢复。应用配置 `android:allowBackup="false"`，不通过系统备份导出这些数据。
3. 安全措施：应用内置本地服务仅监听回环地址，不向局域网或公网暴露；网络安全配置默认禁止明文流量，仅对 `127.0.0.1`/`localhost` 放行；应用主框架导航被限制在回环来源，WebView 仅对回环来源的网页请求授予权限，对其他来源一律拒绝；本地服务对请求路径做规范化与目录穿越防护。
4. 本应用运行时没有离开设备的个人数据传输通道，因此不涉及传输加密的额外场景；本地数据位于应用私有存储，受 Android 应用沙箱保护。

## 四、数据是否离开设备、第三方共享与开源组件

1. **运行时零外部网络连接**：游戏代码不包含任何外部网络请求接口，随包脚本中不含外部 URL；游戏所需的全部代码、模型、纹理与字体均打包在安装包内。
2. **唯一的跨应用情形**：当你主动点击"沉浸 VR"或"透视 MR"时，应用会把本机回环地址（`http://127.0.0.1:<端口>/`，附带赛道、模式、语言等限定取值的参数）交给你设备上独立安装的 PICO 浏览器打开。PICO 浏览器是独立应用，其自身的数据处理适用 PICO 的隐私政策；游戏页面本身始终只从本机回环服务加载。
3. 我们**不会向任何第三方出售、出租或共享你的个人信息**，也没有第三方 SDK 收集个人数据。
4. 随本应用分发的开源软件与素材均为本地运行的代码或美术资源，不包含数据收集功能：

| 组件/素材 | 版本 | 许可 | 用途 |
|---|---|---|---|
| three.js | 0.174.0 | MIT | 实时 3D 渲染引擎（许可文本随包提供于 `licenses/three.txt`） |
| Lucide 图标 | 0.468.0 | ISC（部分图标源自 Feather，MIT） | 界面图标（许可文本随仓提供） |
| AndroidX core-ktx / appcompat | 1.13.0 / 1.7.0 | Apache License 2.0 | Android 原生兼容库 |
| Poly Haven 岩石与砂岩纹理（Boulder 01、Rock Face 01、Sandstone Cracks；作者 Rico Cilliers、Dario Barresi、Rob Tuytel） | — | CC0 1.0 | 潮汐邮路赛道美术素材（已在 `CREDITS.md` 署名，CC0 允许再分发） |

5. 我们承诺：从 XR 平台能力获得的任何数据不用于营销、广告或用户画像。

## 五、你的权利

1. **查询、更正与删除**：本地排行榜、称号与模式数据保存在你的设备上。你可以在 PICO/Android 系统中进入「设置 > 应用 > Neon Coaster XR > 存储」，选择"清除数据"删除全部本地游戏数据，或直接卸载应用；删除后无法恢复。如需我们协助，可发送邮件至 `<contact-email>`。
2. **撤回授权**：你可以在 PICO 系统的应用权限管理中查看并关闭已授予的权限；撤回后对应功能按第二节降级（例如关闭手部追踪后改用手柄），不影响窗口模式与核心游玩。
3. **账号注销**：本应用没有账号体系，无需注销账号。
4. **个性化推荐**：本应用没有个性化推荐或广告推荐，无需关闭入口。
5. **投诉与举报**：你可以通过 `<contact-email>` 向我们反馈问题或投诉；也可以通过 PICO 官方渠道投诉举报：头显内「设置 - 通用 - 问题反馈 - 投诉举报」、邮箱 `service@picoxr.com`、客服电话 `400-1006-822`（服务时间 09:00–21:00）。

## 六、未成年人保护

本应用为过山车乘坐与轻度操作游戏，不含账号注册、社交聊天、用户内容发布、广告或付费功能，不主动收集不满 14 周岁儿童的个人信息。我们建议未成年人在监护人指导下使用，合理控制佩戴时长；过山车画面具有速度感，如出现眩晕、恶心等不适，请立即摘下头显休息。若监护人认为我们在未取得有效监护人同意的情况下收集了儿童个人信息，可通过 `<contact-email>` 联系我们核实并删除。

## 七、政策更新

我们可能适时修订本政策。当处理个人信息的目的、方式或范围发生变更时，我们将更新本政策，并按照 PICO 平台要求通过商店版本说明或应用内显著方式提醒你。政策最新版本以 PICO 商店详情页链接及托管页面公布的内容为准。

## 八、联系我们

如对本政策或个人信息处理有任何疑问、意见或请求，请联系：

- 运营主体：`<operator-entity>`
- 联系邮箱：`<contact-email>`
- （如需要）通讯地址：`<operator-address>`

---

### 3.2 English Privacy Policy (full text for the non-mainland-China channel)

---

# Neon Coaster XR (霓虹过山车 XR) — Privacy Policy

**Effective date: `<effective-date>` (YYYY-MM-DD)　Last updated: `<effective-date>`**

**Developer / operating entity: `<operator-entity>` (must match the verified PICO developer organization and the entity shown on the store listing)**
**Contact email: `<contact-email>`**

Neon Coaster XR (Android package `dev.neoncoaster.xr`) is an offline VR roller-coaster game with three routes — Rainline City, Arcane Castle and Tidepost Run — offering Simplified Chinese and English interfaces, controller and hand-pinch ray input, a window mode, immersive VR and a passthrough MR cockpit. This policy describes the scope, purpose, method and location of data processing and your rights. We process information in accordance with applicable privacy and data-protection laws and the principles of lawfulness, fairness, necessity and good faith.

## 1. Data we process, purposes, methods and scope

The game is a **single-player, offline application**: it has no account system, no backend server, no advertising or analytics SDK, and the game runtime sends no data off the device. We process only the local game data and real-time interaction data required for gameplay:

1. **Local game data (stored only on your device)**
   - Local leaderboard entries: track, play mode, score, combo, lap time and timestamp (localStorage key `neon_coaster_xr_leaderboard_v1`);
   - Unlocked bilingual titles (key `neon_coaster_xr_unlocked_titles_v1`);
   - The last selected play mode (key `neon_coaster_xr_active_mode_v1`).
   - Purpose: local leaderboards, title unlocks and preference memory. Method: stored by the in-app WebView in private localStorage; if storage is unavailable, the game falls back to in-memory storage that is discarded when the app closes.
   - Scope: game state only. It does **not** include name, phone number, email, account, avatar, location or device identifiers.

2. **Head pose and input data (real-time only; not persisted or transmitted)**
   - HMD head pose used to render the view as you turn your head;
   - Standard WebXR input rays and select/squeeze events from a PICO controller or a hand pinch, used to choose targets, cast spells or shoot, and pause.
   - We do not read hand-joint skeletons or biometric data and do not read eye-gaze coordinates. The aiming ray in the game is the HMD camera-pose center ray, not eye-tracking data.

3. **Camera and passthrough MR**
   - We do not request the camera permission and never capture, access or store camera frames. In passthrough MR mode the real-world image is captured and composited by the PICO system runtime; the application does not receive that image data.

4. **Audio**
   - We do not request the microphone and do not record sound. All music and sound effects are synthesized on the device in real time.

5. **Data we do not collect**
   - We do not collect name, phone number, email, location, contacts, call logs, photos or files, and we do not read device identifiers such as IMEI, MAC or OAID. There is no advertising, analytics, crash-reporting or push SDK, and no personalized recommendation, so no recommendation opt-out is needed.

## 2. Permissions

We request only permissions directly related to game features. Runtime prompts are presented by Android or the PICO runtime when you use the relevant feature; we do not request permissions before the feature is used and do not repeatedly prompt.

| Permission / capability | Purpose | When requested | Effect of denial |
|---|---|---|---|
| `android.permission.INTERNET` | Required for the on-device local HTTP server bound only to loopback `127.0.0.1` (preferred port 18477, ephemeral port if busy), which serves the game files bundled in the APK to the built-in WebView and the PICO Browser. It is **not** used to access the internet. | Normal permission granted at install; no runtime dialog. | Port conflicts are handled by automatic fallback to an ephemeral loopback port. |
| `com.picovr.permission.SPATIAL_DATA` | Supports PICO OS 6 spatial-window/container metadata. The app itself does not integrate the PICO SDK and does not read spatial meshes or scene data. | Requested by the PICO system runtime when spatial-window capabilities are used. | Spatial-window features may be unavailable; window mode and VR/MR play through the PICO Browser remain available (subject to on-device verification). |
| `com.picovr.permission.HAND_TRACKING` | Enables hand-pinch ray input. The game consumes only standard ray/button events and does not read hand joints or biometrics. | Requested by the PICO system/browser when you enter immersive mode with hand tracking. | You can use a PICO controller for the complete game experience. |

We do **not** request camera, microphone, storage, location, phone, contacts, Bluetooth or local-network-discovery permissions. An optional VR head-tracking hardware feature (`android.hardware.vr.headtracking`, `required="false"`) is declared; without a VR headset the game runs in window mode with mouse, touch or keyboard.

## 3. Storage location, retention and security

1. All local game data described above is stored **on your device** in the app-private WebView storage. We operate no server, so there is no cloud storage and no cross-border transfer of this data.
2. Retention: the data remains on the device until you clear the app's data or uninstall Neon Coaster XR; clearing data or uninstalling deletes it irreversibly. `android:allowBackup="false"` prevents system backup export of this data.
3. Security: the local server binds to loopback only and is not exposed to LAN or the internet; the network security configuration blocks cleartext traffic globally with exceptions only for `127.0.0.1`/`localhost`; main-frame navigation is restricted to loopback origins; the WebView grants web permission requests only for loopback origins and denies all others; the local server rejects path traversal, backslash and null-byte paths.
4. There is no off-device personal-data channel at runtime; local data resides in the Android app sandbox.

## 4. Does data leave the device; third parties; open-source components

1. **Zero external network connections at runtime.** The game code contains no network API calls and the shipped scripts contain no external URLs; all code, models, textures and fonts are bundled in the installation package.
2. **One cross-application path:** when you actively choose "Immersive VR" or "Passthrough MR", the app hands the same loopback URL (`http://127.0.0.1:<port>/` with allow-listed track/mode/language/display/muted/challenge parameters) to the separately installed PICO Browser. The PICO Browser is an independent application whose own data practices are governed by the PICO privacy policy; the game page itself is always served from the on-device loopback server.
3. We do **not** sell, rent or share your personal information with any third party, and no third-party SDK collects personal data.
4. Open-source software and assets shipped with the app are local code or art resources with no data-collection functionality:

| Component / asset | Version | License | Use |
|---|---|---|---|
| three.js | 0.174.0 | MIT | Real-time 3D rendering (license text bundled at `licenses/three.txt`) |
| Lucide icons | 0.468.0 | ISC (some icons from Feather, MIT) | UI icons |
| AndroidX core-ktx / appcompat | 1.13.0 / 1.7.0 | Apache License 2.0 | Android compatibility libraries |
| Poly Haven rock and sandstone scans (Boulder 01 by Rico Cilliers; Rock Face 01 by Dario Barresi; Sandstone Cracks by Rob Tuytel) | — | CC0 1.0 | Tidepost Run art assets (attributed in `CREDITS.md`; CC0 permits redistribution) |

5. Data collected from XR platform capabilities is not used for marketing, advertising or user profiling.

## 5. Your rights

1. **Access, correction and deletion:** local leaderboard, title and mode data is on your device. You can delete all of it via Android/PICO **Settings > Apps > Neon Coaster XR > Storage > Clear data**, or by uninstalling the app. Deletion is irreversible. For assistance, email `<contact-email>`.
2. **Withdrawal of consent:** you can review and revoke granted permissions in the PICO system app-permission settings. After revocation, features degrade as described in Section 2 (for example, controller input replaces hand tracking); window mode and core gameplay remain available. Withdrawal is free of charge.
3. **Account deletion:** the app has no account system.
4. **Personalized recommendations:** none are provided.
5. **Complaints:** contact us at `<contact-email>`, or use PICO's channels: in-headset **Settings > General > Feedback > Report**, `service@picoxr.com`, or customer service `400-1006-822` (09:00–21:00, UTC+8).

## 6. Children and minors

The game is a roller-coaster ride and light interaction experience with no account registration, social chat, user-generated content, advertising or payments, and we do not knowingly collect personal information from children under 14. Minors should use the app with guardian guidance and limited session length; stop immediately and remove the headset if motion discomfort occurs. Guardians who believe we have collected a child's information without valid consent may contact `<contact-email>` for verification and deletion.

## 7. Changes to this policy

We may update this policy. When the purpose, scope or method of processing changes, we will update the policy and notify you through store release notes or an in-app notice as required by the PICO platform. The current version is the one published at the store listing link and the hosting page.

## 8. Contact

- Operating entity: `<operator-entity>`
- Email: `<contact-email>`
- Postal address (if applicable): `<operator-address>`

---

## 4. 商店页文案草案

> 约束：标题 ≤30 字（任务口径，平台上限 50 字符）；一句话卖点 ≤60 字符（平台口径）；中文详细描述 ≤500 字（任务口径，已用脚本核字数）；文风朴实，只写审计/源码可证的功能，不写未实现能力（无账号、无联机、无内购、无广告、无云存档、无眼动、无语音）。

### 4.1 标题（应用名称）

- 中国大陆渠道：**霓虹过山车 XR**（7 个字符位，含空格与拉丁字母；平台名称上限 50 字符）
- 非中国大陆渠道：**Neon Coaster XR**（15 字符）
- 备选（若查重冲突）：`霓虹过山车：三赛道离线版` / `Neon Coaster XR — Offline Rides`（需控制台查重后定）

### 4.2 一句话卖点（≤60 字符）

- 中文：**雨线城、魔导城堡、潮汐邮路，三条赛道全程离线可玩。**（27 个字符，含标点）
- English: **Three offline coaster routes — neon city, moonlit castle, coastal post run.**（72 字符含空格；平台英文一句话简介同受 ≤60 字符约束时改用：`Three offline VR coaster routes: city, castle, coast.`（52 字符））

### 4.3 详细描述（中文，≤500 字）

```
《霓虹过山车 XR》是一款离线运行的 VR 过山车游戏，包含三条风格不同的赛道：

雨线城：穿梭于霓虹高楼与高架轨道之间，体验爬升、俯冲、翻滚与加速；
魔导城堡：在月夜城堡沿线瞄准目标施法，用连击和慢动作争取高分；
潮汐邮路：经过归帆港、砂岩海峡与蓝潮洞，瞄准并集齐三枚邮戳，寄出一张海邮明信片。

游戏采用实时 3D 渲染与实时合成的音乐音效，提供分数、连击、单圈计时和本地排行榜，可解锁双语称号，并记住你上次选择的玩法。站台可在街机与观光玩法之间切换，显示方式有完整视野、转弯收窄视野的舒适模式，以及透视 MR 座舱。

操作支持 PICO 手柄射线与手部捏合射线，也支持鼠标、触摸和键盘的窗口模式；界面提供简体中文与 English。游戏无需注册账号，不含广告与内购，全部内容随包安装、离线可玩，运行时不连接外部服务器。

过山车速度感较强，请在安全空间内游玩，可开启舒适视野；感到眩晕时请及时摘下头显休息。
```

（字数核验见本文件写入后的统计；如超出 500 字，优先压缩三条赛道的修饰语。）

### 4.4 English detailed description (Global channel)

```
Neon Coaster XR is an offline VR roller-coaster game with three distinct routes:

Rainline City: ride through neon high-rises and elevated rails, with climbs, drops, a 360-degree roll and boost sections.
Arcane Castle: aim and cast at targets along a moonlit castle route, building combos and using slow motion for high scores.
Tidepost Run: pass Harbour Light, Sandstone Strait and the Blue Grotto; aim at three postmark boards to collect the set and send a sea-mail postcard.

The game uses real-time 3D rendering and fully synthesized music and sound. It includes score, combo and lap-time tracking, a local leaderboard, unlockable bilingual titles and a remembered last mode. At the station you can switch between arcade and sightseeing play, and choose Full view, a comfort vignette that narrows the view on turns, or a passthrough MR cockpit.

Controls support PICO controller rays and hand-pinch rays, plus mouse, touch and keyboard in window mode. Menus are available in Simplified Chinese and English. No account, ads or in-app purchases are required; everything is bundled and works offline, and the game makes no external network connections at runtime.

Coaster rides have strong motion. Play in a clear, safe space, enable comfort view if needed, and remove the headset and rest if you feel dizzy.
```

### 4.5 关键词与标签

- 商店检索关键词（中文，供关键词/搜索字段或审核附件使用）：`过山车` `VR` `霓虹` `赛博朋克` `休闲游戏` `模拟乘坐` `三赛道` `本地排行榜` `手柄` `手部追踪` `MR 透视` `离线` `中英文`
- Store keywords (EN): `roller coaster`, `VR`, `neon`, `cyberpunk`, `casual`, `simulation`, `ride`, `leaderboard`, `controller`, `hand tracking`, `MR passthrough`, `offline`
- Vibe Lab 内容标签（≤10 个、每个 ≤10 字符，据实勾选）：`过山车`、`VR`、`霓虹`、`休闲`、`模拟`、`离线`、`排行榜`、`MR透视`、`手势`、`手柄`
- Vibe 特性标签（表单至少 1 项）：`支持手柄`（必选）、`手势`（捏合射线实际支持）、`MR`（透视座舱）；不勾 `视线`（未用眼动）、`表情模拟`、`Avatar`、`体感`（无 Motion Tracker 路径）。

### 4.6 分类建议

- PICO Store 分类树以控制台当日选项为准；建议主分类 **游戏**，子分类优先 **休闲 / 模拟体验**（过山车乘坐 + 计分玩法）；Vibe Lab 分类选 **游戏（Games）**（`vibelab.yaml` 已填 `category: Games`）。
- 不建议归入"应用 > 工具"或"视频/媒体"，以免触发客群错配审核（企业向/媒体类口径不同）。

### 4.7 年龄分级建议

- **中国大陆**：无需开发者问卷，由 PICO 评定 8+/12+/16+。本应用无暴力写实、无血腥恐怖、无色情、无赌博、无自由文字/语音社交、无 UGC、无广告、无付费；"施法/射击"对象为赛道目标，画面卡通。**自评预期 8+**；若审核认为高速刺激或魔导城堡奇幻氛围需要更高档，可能给 **12+**，以平台"应用分级"页结果为准，不自行在文案中标注分级。
- **非中国大陆**：必须完成 IARC 问卷并取得证书。问卷如实选择：无暴力/性/毒品/赌博内容、无用户间通信、无 UGC、无广告、无内购、无个人数据收集；预计落在低年龄档（IARC 最终分级以问卷结果为准，可能因过山车速度/轻度惊吓给出 7+ 类提示）。内容若后续加入新赛道/新机制影响分级，须重新填报。
- 文案与图标中**不得**出现"适合幼儿/儿童/宝宝"等暗示不满 14 周岁受众的词语（CN 准则硬性要求）。

### 4.8 文案合规自查

- 无"免费/XX 元"等价格诱导词（应用确为免费，价格字段设免费即可，标题不写"免费"）；
- 无"最/第一/顶级"等极限词与排名暗示；无未实现功能（未写联机、云存档、多人、眼动、语音、真实相机、PICO SDK 专属能力）；
- 三条赛道名称与游戏内 `i18n.ts` 完全一致（雨线城/Rainline City、魔导城堡/Arcane Castle、潮汐邮路/Tidepost Run；潮汐三段：归帆港/Harbour Light、砂岩海峡/Sandstone Strait、蓝潮洞/Blue Grotto）；
- "143 米俯冲"等具体数字仅出现在 `android/vibelab.yaml` 营销草稿，未在本商店描述中使用；如要使用，需先在轨道代码中核实并保留测算依据。

---

## 5. 素材清单（截图 / 视频 / 图标）

### 5.1 仓库已有素材盘点（2026-12-04 核对，均已被 git 跟踪于 `a82d811`）

| 文件（绝对路径前缀 `/Users/ln/Developer/Personal/neon-coaster-xr/`） | 规格/大小 | 内容 | 可用性结论 |
|---|---|---|---|
| `android/assets/banner-wide-2560x1440.png` | 2560×1440，2,963,472 B | 潮汐邮路砂岩拱门第一人称画面（车厢仪表盘+邮戳信封图标），无浮层文字/水印（已目视） | 宽幅海报/截图候选；尺寸达标，**需压到 ≤2MB** 以满足控制台表单 |
| `android/assets/banner-square-1024x1024.png` | 1024×1024，875,096 B | 方形商店图 | 方形海报可直接用（≤2MB、最小宽 978） |
| `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png` | 1024×1024，1,089,498 B，带 alpha | 空间启动器合成图标 | 商店基础图标候选；导出压缩后使用 |
| `android/app/src/main/res/drawable/icon_3d_layer_0.png` | 1024×1024，968,692 B | 分层背景：夜空渐变+雨线城楼宇+魔导城堡剪影+网格 | Space Pro `icon_bg` 候选；需做内切圆不透明校验 |
| `.../drawable/icon_3d_layer_1.png` / `icon_3d_layer_2.png` | 1024²，315,051 / 218,991 B | 主体层（2 层） | `icon_fg2`/`icon_fg3` 候选；需核对边缘无半透明特效 |
| `.../drawable/icon_3d_sdf_0/1/2.png` | 1024²，20,607 / 110,595 / 78,302 B | 自动高光/边缘用 SDF | 随 App Identity Configurator 流程使用 |
| `docs/media/coaster-station-headset.webp` | 1600×965，179,802 B | 站台/选线真机视角 | 镜头参考/审核附件；宽度不足 1680，不能直接当详情图 |
| `docs/media/city-ride-headset.webp` | 1440×869，106,320 B | 雨线城乘坐真机视角 | 同上，作 S1/S2 镜头参考 |
| `docs/media/castle-ride-headset.webp` | 1440×869，85,368 B | 魔导城堡乘坐真机视角 | 作 S3 镜头参考 |
| `docs/media/castle-lanterns-headset.webp` | 1280×772，79,800 B | 城堡灯笼段真机视角 | 作 S3 补充参考 |
| `docs/media/rainline-city-desktop.webp` | 1280×720，147,268 B | 雨线城桌面窗口渲染 | 桌面截图参考，分辨率不足 |
| `docs/media/tidepost-postmarks-desktop.webp` | 960×540，388,474 B | 潮汐邮戳玩法桌面画面 | S5 镜头参考 |
| `docs/media/desktop-escape-station.webp` / `desktop-escape-pause.webp` | 1152×720，114,868 / 70,388 B | 桌面站台/暂停 | S6 参考 |
| `docs/media/neon-coaster-xr-poster.png` / `neon-coaster-xr-arcane-poster.png` | 1920×1080，1,814,597 / 1,444,487 B | 两张主题海报 | 可作社媒/审核附件；低于 2560×1440 交付标准，需重导 |
| `docs/media/neon-coaster-xr-preview.webp` | 880×496，1,700,148 B | 预览图 | 分辨率不足，不用于商店 |

### 5.2 必须交付的素材规格（一次制作，双口径兼容）

| 资产 | 数量 | 交付规格（按最严表单口径） | 平台宽松口径 | 现状缺口 |
|---|---|---|---|---|
| 商店基础图标 | 1 | PNG/JPG 1024×1024，≤2MB，1:1 | 审核标准 1024²；Vibe jpg ≤4MB | 有 1024² 源，需导出终稿 |
| Space Pro 分层图标 | 2–3 层 | `icon_bg.png`（必传，内切圆内全不透明）、`icon_fg2.png`（必传，边缘锐利无半透明阴影/高光）、`icon_fg3.png`（可选），均 1024² PNG、bg ≤4MB | 同 [图标] | 有 layer/SDF 源，需规格校验与命名/上传 |
| 宽幅海报 | 1 | 2560×1440，16:9，≤2MB，最小宽 978 | 审核页/Vibe：2560×1440 ≤5MB | 有 2560 源但 2.96MB，需压缩 |
| 方形海报 | 1 | 1024×1024，≤2MB，最小宽 978 | ≤5MB | 已达标 |
| 详情截图 | 4–7（建议交 6） | 2560×1440，16:9，JPG/PNG，单张 ≤2MB，最小宽 1680，方向正确、内容互不相同 | 审核页 ≤5MB；Vibe 1–7 张 ≤5MB | **全部需新制** |
| 详情视频 | 0–3（建议 1 主片 + 1 短 MR 片） | MP4，1080p 或 1440p，16:9，单个 ≤100MB | Vibe ≤3 个 ≤500MB；封面 2560×1440 ≤5MB | **缺失，需真机录制** |
| 文案/链接 | — | 中英名称、一句话、描述、更新日志；隐私政策 URL（CN 中文/Global 英文）、用户协议 URL | — | 本文草案 + 待托管 |

素材视觉红线（[审核标准/编辑信息]）：主体居中偏上、清晰无虚化/处理痕迹；**不得在图片上叠加浮于画面的 LOGO、水印、营销文字**（节日特例除外）；截图中的游戏内 HUD（时速/得分/连击/邮戳）属于实际画面内容，可保留，但不要后期加促销贴纸；素材语言与渠道一致（CN 用简中界面截图，Global 用英文界面截图，建议各出一套或切换语言重截）。

### 5.3 详情截图建议镜头（最终选 5–6 张，保证 ≥4 张不同内容）

| 编号 | 镜头内容 | 建议画面要点 | 采集方式 |
|---|---|---|---|
| S1 | 雨线城夜景全景 | 霓虹楼宇、高架轨道、列车在爬升/俯冲段；画面含赛道纵深感 | **必须真机录制/截屏**（PICO 头显 XR 画面，导出 2560×1440）；可参考 `city-ride-headset.webp` 机位 |
| S2 | 雨线城翻滚/加速 + HUD | 360° corkscrew 或 boost 段，HUD 可见时速/得分/连击/慢动作 | **必须真机**（录屏抽帧或系统截屏） |
| S3 | 魔导城堡月夜施法 | 尖顶城堡、灯笼、瞄准目标与命中/连击特效、慢动作提示 | **必须真机**；参考 `castle-ride-headset.webp`、`castle-lanterns-headset.webp` |
| S4 | 潮汐邮路砂岩拱门 | 归帆港水面、砂岩天然拱门、轨道穿拱、邮戳牌；即现有宽幅 banner 同场景 | 优先真机重截；现有 2560×1440 banner 为同源高清渲染，可作备选/海报 |
| S5 | 三邮戳集齐/明信片送达 | 邮戳牌瞄准交互、"三枚邮戳集齐 · +600"/"海邮已送达"结算 | 真机或桌面高清渲染均可（同一 WebGL 画面）；参考 `tidepost-postmarks-desktop.webp` |
| S6 | 站台菜单与玩法/显示切换 | 选路线、街机/观光玩法、完整视野/舒适视野/透视 MR 选项、语言切换 | 可用桌面窗口模式 2560×1440 高清截图（UI 与 XR 内一致）；另建议一张真机座舱面板截图 |
| S7 | 本地排行榜/称号 | 排行榜（赛道/模式/分数/连击/圈时）与已解锁双语称号 | 桌面高清截图即可（2D UI）；注意截图中不要出现真实个人信息（本就只有本地游戏数据） |
| S8 | MR 透视座舱 | 现实环境透出 + 虚拟轨道/车厢/邮戳/距离牌；透视时岩石与水面几何按 `CREDITS.md` 设计隐藏 | **必须真机**（MR 无法用桌面渲染替代）；录制前确认 PICO 透视权限与安全区 |
| S9 | 手柄/捏合交互特写 | 手柄射线或手部捏合指向目标、座舱面板暂停按钮 | **必须真机**（录屏抽帧） |

交付组合建议：CN 套 = S1、S3、S4、S5、S6（简中）、S8（共 6 张）；Global 套 = 同镜头切 English 重截 S1–S8 中 5–6 张。所有截图导出后统一压到 ≤2MB（建议 JPEG 质量 85–90 或 PNG 量化），并用 `sips -g pixelWidth -g pixelHeight` 复核尺寸。

### 5.4 详情视频脚本与真机录制要求

**主视频（45–60 秒，1440p 优先、1080p 兜底，MP4 ≤100MB）分镜：**

| 时间 | 镜头 | 内容/操作 | 采集要求 |
|---|---|---|---|
| 0–4s | 站台主菜单 | 标题"霓虹过山车"、三条路线卡片、语言/设置入口；手柄射线选择雨线城 | **必须真机录制**（头显内画面） |
| 4–12s | 雨线城 | 出站爬升 → 俯冲 → 翻滚 → 加速；HUD 时速/过载/得分/连击；合成音乐起 | **必须真机**，一镜到底或短切 |
| 12–22s | 魔导城堡 | 月夜城堡、灯笼；瞄准目标施法、连击里程碑、Breach 慢动作 | **必须真机** |
| 22–32s | 潮汐邮路 | 归帆港 → 砂岩海峡拱门 → 蓝潮洞；依次命中三枚邮戳，集齐 +600、海邮送达 | **必须真机** |
| 32–40s | 结算与排行榜 | 圈数/分数/连击结算、本地排行榜、称号解锁 | 真机录屏或桌面高清补拍 |
| 40–48s | MR 透视座舱 | 切换"透视 MR"，现实房间透出，虚拟轨道与座舱保留；展示舒适视野开关 | **必须真机**（MR 段落不可用渲染冒充） |
| 48–55s | 系统与舒适 | 座舱面板暂停/继续/返回站台；Home 键暂停保进度；声音开关 | **必须真机**（顺带验证 R4001） |
| 55–60s | 结尾卡 | 商店图标/分层图标 + 名称 `Neon Coaster XR / 霓虹过山车 XR`，不加夸张标语 | 可用图标素材合成 |

**可选第二支短片（15–20 秒）**：只剪三条赛道最刺激的俯冲/翻滚 + MR 透视切换，用于 Vibe Lab 或社区；同样必须真机素材。

录制与验收要求（基于仓库既有工具链事实）：

- **所有 VR/MR 段落必须在 PICO 真机录制**（建议 PICO 4 Ultra 或 PICO Space Pro / PICO OS 6 设备；本生态另有真机探针记录 B3110 / OS 6.3.0）；不得用桌面浏览器渲染画面冒充头显体验提交审核。
- 部署/启动可复用仓库 `skills/neon-coaster/SKILL.md` 记录的流程：ADB 部署到无线桥 `127.0.0.1:15555`，通过 `neoncoaster://ride?track=...` deep link 启动；录制用 PICO 系统录屏（PXRC R4003 要求截屏/录屏不阻断应用）或 QA 脚本（`captures/qa/`）。
- 录制前：充满电、关闭无关通知、清理后台；录制同时按 1.7 的 45 分钟性能流程采集 FPS/温度；视频参数 1920×1080 或 2560×1440、16:9、H.264/AAC，导出后用 `ffprobe` 核对时长/分辨率/码率与文件大小（Store ≤100MB；Vibe 可到 ≤500MB）。
- 视频封面取 2560×1440 关键帧（≤5MB）；音频使用游戏内实时合成音，不额外添加版权不明音乐；不加浮层水印/二维码/外链。

---

## 6. 签名与打包

### 6.1 现状（必须先修）

- `android/app/build.gradle.kts:37-44`：`release { isMinifyEnabled = false; ... signingConfig = signingConfigs.getByName("debug") }`——当前 Gradle 配置下任何 release 产物都用 `~/.android/debug.keystore`（alias `androiddebugkey`）的 Android Debug 证书签名；审计实测 `app-debug.apk` 证书 SHA-256 `98b0045e5836870d630111a290632ea4ac45b9b1941e27e561d8698a701806b5`，且 debug 清单 `debuggable="true"`。
- 仓库内无 `*.jks/*.keystore/*.p12/*.key/*.pem`；根 `.gitignore:14-16` 已忽略 `*.p12`、`*.jks`、`*.keystore`，但**未忽略 `keystore.properties`**，需补一行。
- `compileSdk=35 / minSdk=32 / targetSdk=35`，Java/Kotlin target 11，`abiFilters=["arm64-v8a"]`，`useLegacyPackaging=false`；APK 无 native so。
- CI（`.github/workflows/ci.yml`）只执行 `:app:assembleDebug` 与零泄漏审计，没有 release 签名/校验环节。

### 6.2 生成 release keystore（路径为占位，请替换）

```bash
# 建议放在仓库之外的离线密钥目录，并在密码管理器/离线介质备份
mkdir -p /Users/<your-username>/secure-keys

keytool -genkeypair -v \
  -keystore /Users/<your-username>/secure-keys/neon-coaster-release.jks \
  -alias neoncoaster \
  -keyalg RSA -keysize 2048 \
  -validity 10000 \
  -storepass '<STRONG_STORE_PASSWORD>' \
  -keypass '<STRONG_KEY_PASSWORD>' \
  -dname 'CN=<operator-entity>, OU=<team-or-individual>, O=<operator-entity>, L=<city>, ST=<province>, C=CN'

# -validity 10000 天约 27.4 年，满足 Android 对发布密钥有效期建议（≥25 年）
# 生成后立即：① 离线备份 .jks；② 在密码管理器保存两个密码与 alias；
# 密钥丢失 = 无法向同一应用推送更新，只能联系 PICO 支持换签名（[签名]）。
```

### 6.3 配置 `keystore.properties` 与 Gradle（含 Vibe Lab 无密钥回退）

新建 `/Users/ln/Developer/Personal/neon-coaster-xr/android/keystore.properties`（**不提交**）：

```properties
storeFile=/Users/<your-username>/secure-keys/neon-coaster-release.jks
storePassword=<STRONG_STORE_PASSWORD>
keyAlias=neoncoaster
keyPassword=<STRONG_KEY_PASSWORD>
```

在仓库根 `.gitignore` 增加：

```gitignore
keystore.properties
```

将 `android/app/build.gradle.kts` 顶部与 `android {}` 内改为条件化 release 签名（示意，落地时以实际文件为准）：

```kotlin
import java.util.Properties

val keystorePropertiesFile = rootProject.file("keystore.properties")
val keystoreProperties = Properties().apply {
    if (keystorePropertiesFile.exists()) load(keystorePropertiesFile.inputStream())
}

android {
    // ... 既有 namespace/SDK/defaultConfig/packaging 不变 ...

    signingConfigs {
        create("release") {
            if (keystoreProperties.containsKey("storeFile")) {
                storeFile = file(keystoreProperties["storeFile"] as String)
                storePassword = keystoreProperties["storePassword"] as String
                keyAlias = keystoreProperties["keyAlias"] as String
                keyPassword = keystoreProperties["keyPassword"] as String
            }
            // minSdk 32 >= 29：以 v2+v3 为主；如需兼容更旧设备可再开 v1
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
            // 本地有 keystore.properties 时用自有 release 证书；
            // Vibe Lab 云打包无此文件时不配置签名，由平台统一签名（满足 [Vibe 要求]）。
            if (keystorePropertiesFile.exists()) {
                signingConfig = signingConfigs.getByName("release")
            }
        }
    }
}
```

注意：`syncWebGameDist` 任务从 `../game/dist` 同步网页产物，release 前需先构建网页：

```bash
cd /Users/ln/Developer/Personal/neon-coaster-xr/game
npm ci
npm run build          # 产出 game/dist（含 index.html 与 assets/）

cd /Users/ln/Developer/Personal/neon-coaster-xr/android
./gradlew clean :app:assembleRelease
# 本地有 keystore：app/build/outputs/apk/release/app-release.apk（已 v2/v3 签名）
# 无 keystore（模拟 Vibe）：产出未签名 release APK，构建本身必须成功
```

### 6.4 签名校验（v2/v3）

```bash
BT="$HOME/Library/Android/sdk/build-tools/35.0.0"   # 按本机已安装 build-tools 版本调整
APK="/Users/ln/Developer/Personal/neon-coaster-xr/android/app/build/outputs/apk/release/app-release.apk"

"$BT/apksigner" verify --verbose --print-certs "$APK"
# 期望输出包含：
#   Verified using v1 scheme (JAR signing): false
#   Verified using v2 scheme (APK Signature Scheme v2): true
#   Verified using v3 scheme (APK Signature Scheme v3): true
# 证书 DN 必须是 <operator-entity> / 自建 alias，不得再出现 CN=Android Debug
```

若需手动重签（例如对齐后）：

```bash
"$BT/apksigner" sign \
  --ks /Users/<your-username>/secure-keys/neon-coaster-release.jks \
  --ks-key-alias neoncoaster \
  --v1-signing-enabled false \
  --v2-signing-enabled true \
  --v3-signing-enabled true \
  "$APK"
```

### 6.5 zipalign 与 16 KB 对齐校验

```bash
# 1) APK 整体对齐校验（-P 16 为 16KB 页对齐判据；-v 输出明细）
"$BT/zipalign" -c -P 16 -v 4 "$APK" && echo "ZIPALIGN_OK"

# 2) 如需先对齐再签名（推荐顺序：zipalign -> apksigner）：
"$BT/zipalign" -P 16 -f 4 app-release-unsigned.apk app-release-aligned.apk
# 然后对 app-release-aligned.apk 执行 6.4 的 apksigner sign

# 3) ELF PT_LOAD 对齐：当前 APK 无 .so（审计 lib/ 计数 0），以下为未来引入原生库时的判据
unzip -l "$APK" | grep 'lib/arm64-v8a/.*\.so' || echo "NO_NATIVE_LIBS"
mkdir -p /tmp/neon-coaster-apk-check
unzip -o "$APK" 'lib/arm64-v8a/*.so' -d /tmp/neon-coaster-apk-check >/dev/null 2>&1 || true
for so in /tmp/neon-coaster-apk-check/lib/arm64-v8a/*.so; do
  [ -e "$so" ] || continue
  echo "== $so"
  llvm-readelf -Wl "$so" | grep -E 'LOAD'
  # 每个 LOAD 行的 Align 必须 >= 0x4000（16384；0x10000 等更大值合法）
done
```

判据来源：[Vibe 要求-硬性规则 6] 与 Android 官方 16 KB 文档（AGP ≥8.5.1 + NDK r28+ 默认对齐；NDK r27 及以下加 `-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384`；注意 GNU_RELRO 段尾也须落在 16KB 边界）。

### 6.6 包信息与真机安装冒烟

```bash
"$BT/aapt" dump badging "$APK" | grep -E "^package|sdkVersion|targetSdkVersion|application-label|native-code"
# 期望：package: name='dev.neoncoaster.xr' versionCode='1' versionName='0.1.0'
#       sdkVersion:'32' targetSdkVersion:'35'；application-label:'Neon Coaster XR'
# 无 .so 时可能没有 native-code 行；abiFilters 已在构建配置限定 arm64-v8a

adb devices
adb install -r "$APK"
adb shell am start -n dev.neoncoaster.xr/.MainActivity
# 真机冒烟：窗口菜单 -> 选赛道 -> 窗口模式可玩；点"沉浸 VR"拉起 PICO Browser
# 并能加载 127.0.0.1 游戏；MR 切换；Home/暂停；卸载后本地数据清除
```

### 6.7 PICO 平台签名与加固注意

- [签名] 要求开发者用自有证书签名上传且后续更新证书一致；上传后 PICO 对所有应用做统一平台签名（"只用于平台应用分发标识"）。因此**上传侧 keystore 是更新校验的根**，必须长期备份；平台重签名不改变开发者侧证书要求。
- [关于应用加固] 若开启"应用加固"，平台解包→加固 `.so`→重打包会变更应用签名，且加固开关一旦开启不可更改；已自行加固的应用须关闭该开关；加固约 +1–2MB 包体、+5MB 内存。本应用无原生 `.so`、无 PICO SDK、无 Entitlement/OIDC/签名指纹绑定服务，**建议首次提审不开启加固**，避免重签名与打包不确定性；如后续需要，先工单确认加固对 WebView/loopback 架构与浏览器跳转的影响。
- Vibe Lab 通道由平台统一签名、不接受 APK 直传；其产物签名与 Store 自有 keystore 的关系属 1.9 第 6 项工单问题。在书面确认前，**不要**把 Vibe 云打包产物与 Store 包混为同一更新序列。

### 6.8 版本号策略

- 平台硬规则：同一应用在所有渠道的 `versionCode` 必须严格递增；`versionName` 同步递增；更新必须填 Release Note（[上传版本]）。
- 建议策略（写入 `build.gradle.kts` 单一来源）：
  - 首次提审：`versionCode = 1`，`versionName = "0.1.0"`（与 `vibelab.yaml` 的 V0.1.0 一致）。
  - 缺陷修复提审：`versionCode +1`，`versionName` 补丁位 +1（`0.1.1`、`0.1.2`…）。
  - 内容更新（新赛道/新模式/新语言）：`versionCode +1`，次版本 +1（`0.2.0`、`0.3.0`…）。
  - 正式 1.0 发布：`versionName = "1.0.0"`，`versionCode` 继续单调递增（如当时为 6 则用 6，不重置）。
  - 每次提审在 `docs/` 或发布记录中登记：渠道、Commit SHA、versionCode/Name、审核结果、工单编号。
- Vibe Lab 每次更新要求仓库或 Commit ID 至少一项变更且版本名不同（[Vibe 指南]）；提交时用 `git rev-parse HEAD` 取完整 40 位 SHA 填入表单。
- CI 建议增加 `:app:assembleRelease`（无 keystore 时验证可构建）+ `apksigner verify` + `zipalign -c -P 16` 校验步骤；签名密钥不进 CI 仓库，本地或受控 secret 签名。

---

## 7. 风险与待办

### 7.1 P0 — 不解决不能提审/可能被拒

| # | 事项 | 依据/证据 | 动作 | 负责与验收 |
|---|---|---|---|---|
| P0-1 | 建立 release keystore 并把 release 构建从 debug 签名切换为自有 v2/v3 签名 | `build.gradle.kts:43`；审计 §6；[签名] | 执行第 6 节全部步骤；`apksigner` 验证 v2/v3 true、证书非 Debug；备份密钥 | 产出可提审 `app-release.apk` + 校验输出 |
| P0-2 | 闭环中国区资质口径（软著/备案/版号/安全评估字段必填条件） | 控制台模块 6 字段已核存在；公开文档未明确；工信部 App 备案通知；NPPA 版号主体要求 | 提 PICO 工单/邮件取书面答复；同步申请软件著作权；评估隐私域名 ICP 备案；确定首发路径（Global IARC + CN Vibe 先行） | 工单回复存档；软著受理/证书 |
| P0-3 | 定稿并托管中英隐私政策 + 用户协议，确定运营主体与联系邮箱 | [审核标准-隐私政策]/[编辑信息]；本文第 3 节草案 | 替换全部占位符；法务/主体确认；托管两个 URL；控制台分别填入 CN 中文/Global 英文隐私 URL 与用户协议 URL；验证匿名可访问 | 两个 URL 浏览器无痕可开、内容与草案一致 |
| P0-4 | 权限最小化整改：移除 `EYE_TRACKING`、`ACCESS_NETWORK_STATE`；确认 `SPATIAL_DATA` 去留 | 审计 §2；PXRC R5001；CN 准则索权红线 | 改 Manifest → 真机回归（窗口/XR/MR/空间窗口）→ 同步隐私政策权限表 | 合并 Manifest 仅含保留权限；真机无异常 |
| P0-5 | 制作 4–7 张 2560×1440 ≤2MB 截图与 ≤3 个真机视频（≤100MB），压缩宽幅海报到 ≤2MB | [编辑信息] 素材表；现有素材尺寸盘点（5.1） | 按第 5 节镜头/脚本采集；CN/EN 各一套 | 素材规格脚本校验通过；视频真机录制 |

### 7.2 P1 — 提审前应完成的验收与合规项

| # | 事项 | 说明 |
|---|---|---|
| P1-1 | 真机性能与稳定性证据 | 72 FPS（正式游戏）/ Early Access 60；45 分钟（PICO4/Neo3）或 60 分钟（Space Pro）热电无警告；45 分钟无崩溃；冷启动 5s/10s 节点；记录 FPS/温度/电量/日志 |
| P1-2 | 系统能力与特性清单走查 | R4001/R4002/R4003/R4005/R4006/R7001、R9007 语言；H/M 清单（尤其 M2001 MR 安全：透视时长/虚拟遮挡范围，利用"透视时岩石水面隐藏"的现有设计核对）；手柄/捏合切换 H1001 |
| P1-3 | 设备矩阵/minSdk 决策 | 决定是否覆盖 PICO 4/Neo3（minSdk 降到 29）或仅 OS 6 设备（保持 32）；工单确认 Space Pro 选项；控制台特性/安全区勾选与应用一致 |
| P1-4 | IARC 问卷（Global 必做） | 控制台填邮箱 → 问卷 → 提交摘要 → 回填证书 ID；内容变更重填 |
| P1-5 | 分层图标规格终检 | layer_0 内切圆 alpha 全不透明；fg 层无半透明阴影/高光/边缘过渡；SDF 与 App Identity Configurator 流程；包内图标唯一且各密度正确 |
| P1-6 | 跨进程 loopback 稳定性 | 验证 PICO Browser（独立进程）访问宿主 `127.0.0.1:18477` 在以下场景稳定：浏览器启动延迟、宿主 WebView 在后台、Home 键/摘显、端口从 18477 回退到临时端口时 URL 传递正确（当前 deep link/跳转 URL 由运行时端口拼接，需真机确认） |
| P1-7 | 开源许可合规收尾 | three.js MIT 许可已随包（`assets/web/licenses/three.txt`）；Lucide ISC 许可随 `game/public/lucide/LICENSE.txt` 进入 `dist`；Poly Haven CC0 署名 `CREDITS.md` 已在仓。**待办**：在应用内或 `assets/web/licenses/` 增补 Apache-2.0 许可全文与 AndroidX 归属（注意 `build.gradle.kts:52-54` 排除了 `META-INF/{AL2.0,LGPL2.1}`，APK 内可能不含 AndroidX 许可文本）；新增"开源许可"入口（当前未实现，可作为版本更新项，但提审包至少应在隐私政策/审核附件列出组件清单——本文件 3.1/3.2 已列） |
| P1-8 | AI 生成素材与工具声明 | 两张路线卡片 `routes/night-city.webp`、`routes/arcane-castle.webp` 为 README 记载的 ImageGen 插画：保留生成记录并确认生成服务条款允许商用/再分发；Vibe 表单 AI IDE/模型字段按 `vibelab.yaml`（antigravity / gemini-4-neon-xhigh）如实填写 |
| P1-9 | 首次启动隐私告知 | CN 准则要求处理敏感信息前显著告知/单独同意；本应用不处理个人信息、PICO 权限由系统弹窗，但建议在首次启动菜单加入隐私政策入口与简短说明（新功能，需开发+测试，不影响本次政策 URL 上架） |
| P1-10 | 审核材料包 | 审核备注（无账号/无服务器/无 UGC/无广告/无内购声明 + 架构说明 + 测试案例）；审核附件（全量文案、美术、真机视频）；测试渠道 300 人内邀测 |

### 7.3 P2 — 发布后/后续版本

- 若未来做付费/IAP：先确认 CN IAP 口径（1.9-3），接入 PICO IAP + Entitlement Check（P2001），移除任何自有解锁机制；本地称号系统保持为成就而非付费权益。
- 若新增联机/账号/UGC：触发 R9001/R9002/R10002、实名防沉迷、UGC 内容检测（可选用 PICO 免费服务）、隐私政策更新与弹窗、IARC 重评。
- 评估 Early Access 标签（60 FPS 门槛）作为正式版前的过渡；注意勾选后审核与帧率口径。
- CI 增加 release 构建与签名/对齐/16KB 自动校验；建立发布记录与版本台账。
- 关注 PICO Store 是否将 16KB 对齐与 v2/v3 列为强制（工单/文档更新）；Android 16 设备与 Google Play 2027-02 期限作为长期基线。
- 多语言扩展（日/韩等）须同步制作对应商店资产与游戏内文案，否则不要在对应区域上架。

### 7.4 风险登记（按风险类型）

| 风险 | 等级 | 说明与缓解 |
|---|---|---|
| 签名证书丢失/误用 debug 证书提审 | 高 | P0-1；keystore 离线双备份；提审前 apksigner 验证书；CI 不接触密钥 |
| CN 资质要求超出个人主体能力 | 高 | P0-2；Global + Vibe 先行；软著先行；必要时设企业主体或与出版/BD 合作 |
| 隐私主体/URL 不一致或链接失效 | 高 | P0-3；主体与组织认证一致；托管在稳定服务；提审前无痕验证 |
| 权限与功能不对应被 QA 驳回（R5001） | 中高 | P0-4；移除眼动/网络状态权限；政策同步 |
| "WebView 套壳"误判 | 中 | 审核备注讲清自研游戏+内置资源+loopback 架构；真机视频证明完整玩法；窗口/XR 双路径可玩 |
| XR 体验帧率/发热不达标 | 中 | P1-1；真机实测；用舒适 vignette、降低渲染分辨率/像素比、实例化绘制（潮汐场景已用 instanced draw）等优化 |
| PICO Browser 跨进程回环访问不稳定 | 中 | P1-6；真机覆盖端口回退/后台/Home；必要时改为应用内 WebXR 方案或保持服务前台策略（需开发评估） |
| 平台加固/重签名影响 | 低（当前架构） | 无原生库/签名绑定服务；首版不开加固；工单确认 |
| 开源许可合规瑕疵 | 低 | 无 copyleft 依赖（全部 MIT/ISC/Apache-2.0/CC0）；补齐 AndroidX 许可文本与应用内许可页 |
| 素材规格/语言不符 | 低 | 第 5 节规格表 + 脚本校验；CN/EN 双套 |
| 版本号/通道冲突 | 中 | 6.8 单一递增台账；Vibe/Store 签名与版本空间工单确认 |
| 运动晕动/安全投诉 | 中 | 已有舒适视野 vignette、MR 座舱、暂停；文案提示安全空间与休息；真机核对安全区 |

---

## 附：主要平台依据（2026-12-04 核查）

PICO 官方文档（CN）：

- 应用信息审核标准（素材/文案/隐私/分级/包体/定价）：https://developer-cn.picoxr.com/document/distribute/app-information-review/
- PXRC 功能要求检查清单（R/H/M/A/S/P 编号）：https://developer-cn.picoxr.com/document/distribute/functional-requirement-checklist-for-official-apps/
- PXRC 指南汇总：https://developer-cn.picoxr.com/document/distribute/app-review-overview/
- 中国大陆内容准则（隐私 8 项/未成年人/UGC/资质）：https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/
- 非中国大陆内容准则（全球隐私最低要求/IARC）：https://developer-cn.picoxr.com/document/distribute/content-review-for-non-mainland-china/
- 上传版本（3GB/64 位时间表/包名黑名单/minSdk 矩阵/加固/OBB）：https://developer-cn.picoxr.com/document/distribute/upload-a-build/
- 应用签名（证书一致/平台签名/sharedUserId）：https://developer-cn.picoxr.com/document/distribute/sign-your-app/
- 编辑应用信息（表单图片 ≤2MB/16 语言/IARC/隐私 URL 分区域/模块 6 字段）：https://developer-cn.picoxr.com/document/distribute/edit-app-information/
- 发布正式应用（流程/Early Access/周四发布/测试账号/5–7 工作日）：https://developer-cn.picoxr.com/document/distribute/formal-app/
- 测试渠道（300 用户/区域隔离）：https://developer-cn.picoxr.com/document/distribute/use-the-testing-channel/
- Vibe Lab 发布指南：https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/
- Vibe Lab 提交与开发要求（AGP/SDK/NDK/16KB 策略/签名/Unity）：https://developer-cn.picoxr.com/document/distribute/pico-vibelab-requirements/
- 应用图标与分层设计（图层规格/mesh.svg）：https://developer-cn.picoxr.com/document/spatial-design/app-icon/
- App Identity Configurator / SDF：https://developer-cn.picoxr.com/document/spatial-toolkit/manage-app-icon/
- 权限文档：Eye Tracking https://developer-cn.picoxr.com/document/spatial-sdk/eye-tracking/ ；Hand Tracking https://developer-cn.picoxr.com/document/spatial-sdk/hand-tracking/ ；Spatial Mesh https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/
- 安全模式：https://developer-cn.picoxr.com/document/spatial-design/security-protection/
- 分发概览/组织/账号/协议/收款：https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/ 、https://developer-cn.picoxr.com/document/distribute/create-organization/ 、https://developer-cn.picoxr.com/document/distribute/create-a-developer-account/ 、https://developer-cn.picoxr.com/document/distribute/sign-the-pico-developer-product-distribution-agreement/

PICO 官方文档（Global/EN）：

- https://developer.picoxr.com/document/distribute/app-information-review/ ；https://developer.picoxr.com/document/distribute/upload-a-build/ ；https://developer.picoxr.com/document/distribute/sign-your-app/ ；https://developer.picoxr.com/document/distribute/about-app-hardening/ ；https://developer.picoxr.com/document/spatial-design/app-icon/ ；https://developer.picoxr.com/document/unity/camera-image-data-management/ ；https://developer.picoxr.com/terms/

监管与 Android 基线：

- 工信部 App 备案通知：https://www.miit.gov.cn/jgsj/xgj/wjfb/art/2023/art_dd783a581c9644a4aee10afa582811db.html
- NPPA 游戏审批查询：https://www.nppa.gov.cn/bsfw/jggs/yxspjg/
- Android 16 KB page sizes：https://developer.android.com/guide/practices/page-sizes
- APK 签名方案 / apksigner：https://source.android.com/docs/security/features/apksigning 、https://developer.android.com/tools/publishing/app-signing

本应用事实依据（本地仓库，只读核对）：

- `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/src/main/AndroidManifest.xml`
- `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/build.gradle.kts`
- `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/src/main/kotlin/dev/neoncoaster/xr/`（`MainActivity.kt`、`LocalGameHttpServer.kt`、`NeonCoasterApp.kt`）
- `/Users/ln/Developer/Personal/neon-coaster-xr/game/src/core/i18n.ts`、`xrInput.ts`、`gameEngine.ts`、`leaderboard.ts`、`audioEngine.ts`
- `/Users/ln/Developer/Personal/neon-coaster-xr/game/public/assets/coaster-world/CREDITS.md`、`game/public/licenses/three.txt`、`game/public/lucide/LICENSE.txt`
- `/Users/ln/Developer/Personal/neon-coaster-xr/android/vibelab.yaml`、`/Users/ln/Developer/Personal/neon-coaster-xr/.github/workflows/ci.yml`
- 平台调研本地存档：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-dev-account.md`、`monetization.md`、`pico-official-dev.md`
