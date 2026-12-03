# WordSpace 空间单词卡 — PICO 上架合规文档

- 编制日期：2026-12-04
- 适用产品：WordSpace（空间单词卡 / WordSpace Spatial Flashcards）
- 工程仓库（审计对象）：`/Users/ln/Developer/Personal/wordspace-xr`
- 目标包名（SPEC 既定，尚未落地）：`io.github.boulea7.wordspace`
- 审计时点实际包名：`com.example.spacepro`（PICO Spatial Compose 计数器模板，应用名仍为「空间练习 / Spatial practice」）
- 事实基线：本文全部事实仅来自两份已完成核查的审计材料——① 2026-12-04 对 PICO 中国区/全球官方文档逐页抓取的《PICO 官方发布要求核查清单》（平台要求，标注 [已核]/[未核]）；② 同日约 04:02 对 `wordspace-xr` 的只读隐私/安全审计（含 APK、Manifest、Gradle、依赖 AAR、资产、签名实测）。本文不引入审计之外的能力或规格。
- 状态约定：`✅` = 审计事实已满足；`❌` = 缺口或阻断项，提审前必须处理；`待定` = 需控制台/工单/真机/法务确认或尚未执行的验证。
- 关键时间约束：审计确认现有 debug APK 必须在 **2026-12-19 比赛提交**前具备 release 签名；PICO Store 审核时长 5–7 个工作日。

> **重要事实边界**：审计时点 WordSpace 产品层（SM-2 存储、词卡 UI、TTS 发音、SAF 导入、5 标签页）在 Kotlin 代码中**尚未实现**，`assets/decks/` 下 2,100 张词卡已就位但无任何 Kotlin 读取；磁盘上的 APK 是模板计数器。本文第 3、4 节的隐私政策与商店文案是为**目标 WordSpace 提交版本**准备的草案，其功能描述全部来自 `docs/SPEC.md` 既定范围（审计已摘录），**提交前必须用最终 release 包逐项核对**：实际未实现的功能句必须删除或改写，隐私政策必须与最终 Manifest/APK 一致。

---

## 1. 上架前核对表

平台要求引用以 PICO 官方文档与 PXRC 检查项编号为准（来源清单见文末「依据来源」）。

### 1.1 账号、主体与协议

| # | 核对项 | 状态 | 平台要求与审计依据 | 动作 |
|---|---|---|---|---|
| A1 | 中国区开发者账号（`developer-cn.picoxr.com`，手机号注册，主体海南创见未来科技有限公司） | 待定 | 《注册开发者帐号（CN）》[已核]：CN/Global 双区物理分流，第一步选区域，选定后商店分区、结算、内容标准随之确定。审计未记录账号注册状态 | 确认 CN 账号是否已注册；未注册则先注册 |
| A2 | 全球开发者账号（`developer.picoxr.com`，邮箱注册，主体 Pico Immersive Pte. Ltd.） | 待定 | 《Create a developer account（Global）》[已核]。本文件已备英文隐私政策与英文商店文案，对应 Global 渠道 | 若计划上非中国大陆区，注册 Global 账号 |
| A3 | 创建组织并完成主体资质认证 | 待定 | 《管理组织》[已核]：注册后必须创建组织并认证（约 1 个工作日）；中国区个人凭身份证即可（无需对公验证），企业需统一社会信用代码/营业执照+对公验证；通过后开发者类型/姓名/企业全称/资质编号锁定不可改。**隐私政策主体必须与该运营主体一致**（《应用信息审核标准-隐私政策》[已核]） | 完成个人组织认证；记录认证主体全称，填入第 3 节 `<operator-entity>` |
| A4 | 签署分发协议 | 待定 | 《签署分发协议》《应用分发概览》[已核]：中国区自 2025-04 起个人开发者可全流程自助并分发付费内容，个人付费时在线签付费应用分发协议；企业发消费者商店须在「电子牵」签《PICO 开发者产品分发协议》。全球适用《Pico App Developer Terms》（2024-12-12 版，新加坡法、SIAC 仲裁） | 首版若免费，仍需在提审流程中接受平台条款；若做付费再签付费协议 |
| A5 | 收款信息 | 待定（首版免费则不适用） | 《Complete payment information》[已核]：CN 个人填抖音 UID（抖音钱包已开通+实名银行卡），PICO 代扣个税；CN 企业对公+CNAPS+发票；海外电汇，跨境收入预提 10% 新加坡预提税 | 商业模式决策：建议首版免费（见 G7），暂不配置收款 |
| A6 | 上线区域决策（CN / Global / 双区） | 待定 | 《编辑应用信息-隐私政策》[已核]：控制台「隐私政策」页签分两个 URL 字段——中国大陆渠道填**中文**隐私政策 URL，非中国大陆渠道填**英文**隐私政策 URL；另有「使用协议（用户协议）」URL 必填。本地化要求：发布中国大陆、日本、韩国必须至少提供中/日/韩资产；全球（除中国大陆）名称须与当地语言一致或至少英语 | 建议首版 CN（简中）+ Global（英语）双区，不选日韩；据此托管两个政策 URL |

### 1.2 安装包技术硬性要求

| # | 核对项 | 状态 | 平台要求与审计依据 | 动作 |
|---|---|---|---|---|
| B1 | 仅 64 位 `arm64-v8a` | ✅ | PXRC **R1002** 强制 √；《上传版本》[已核]：2025-07-01 起首次提交须 64 位，2025-10-20 起首次提交和更新均须 64 位；Vibe Lab 不支持多架构。审计实测：APK 原生代码仅 `arm64-v8a`，唯一 `.so` 为 `libandroidx.graphics.path.so`；Gradle 配置 ABI 为 arm64-v8a | 保持 `abiFilters` 仅 `arm64-v8a`，每次出包用 `aapt2 dump badging` 复核 |
| B2 | `targetSdkVersion >= 23` | ✅ | PXRC **R5002** 强制 √；隐私准则页重复同一要求。审计：`compileSdk=35 / minSdk=35 / targetSdk=35`（`app/build.gradle.kts:9,13-14`） | 无需动作；升级 AGP/SDK 时不回退 |
| B3 | `minSdk` 与上传表单设备矩阵一致 | ❌ | 《上传版本》[已核] 原文矩阵：消费者商店勾选含 **PICO 4 或 PICO Neo3 → `minSdkVersion=29`**；仅选 **PICO 4 Ultra → `minSdkVersion <= 34`**。审计现状 `minSdk=35`，高于两条口径。另：上传页设备列表今日仅列 PICO 4 Ultra/4 Pro/4/Neo3，**未列 PICO Space Pro**（R1001 与商店详情页已含 Space Pro，控制台选项状态 [未核]）。Vibe Lab 口径为 minSdk ≤35、targetSdk 35/36，现状满足 | Store 通道：将 `minSdk` 下调至 29（或 34），用 release 包验证 PICO Spatial SDK 6.3.4（AAR manifest 最低 minSdk 24）、PICO 分叉 Compose 2.2.3、AndroidX 兼容性；或在控制台核对 Space Pro 设备条目并开工单确认 minSdk 口径 |
| B4 | 包名跨版本、跨渠道完全一致；禁用模板/厂商保留前缀 | ❌ | 《上传版本-重要提示》[已核]：包名是打包时填写的包名而非文件名；禁止 `com.epicgames.*`、`com.unity.*`、`com.UnityTechnologies.*`、`com.DefaultCompany.*`、`com.test.*`、`com.vr.*`、`com.xr.*` 等保留前缀。审计：现状 `namespace`/`applicationId = com.example.spacepro`（`app/build.gradle.kts:8,12`），内置 APK badging 同为 `com.example.spacepro`；SPEC 既定目标包名 `io.github.boulea7.wordspace`（`docs/SPEC.md:6` 等）**尚未应用**。`com.example` 虽不在点名黑名单，但属模板占位包名；包名首次上传后不可变更 | 首次提审前完成改名：Gradle `namespace`/`applicationId`、Kotlin 源码目录 `kotlin/com/example/spacepro/`、Manifest、自动生成权限名、`SharedPreferences` 路径引用全部统一为 `io.github.boulea7.wordspace`；改名后先出包实测再提审 |
| B5 | 应用名称为 WordSpace 且与各语言元数据一致 | ❌ | 《应用信息审核标准》[已核]：名称 ≤50 字符，不得通用/商标化/含「免费、XX 元」等价格诱导词，平台查重，恶意占用可申诉 `pico-devcenter@bytedance.com`；名称随系统语言变化；应用内支持语言须与元数据一致否则拒审。审计：`res/values/strings.xml:3` 应用名「空间练习」、`res/values-en/strings.xml:3` 为「Spatial practice」，APK label 同为模板名 | 改为中文「WordSpace 空间单词卡」、英文「WordSpace」（或第 4 节选定标题）；提审时做平台名称查重 |
| B6 | `versionCode` 严格高于所有渠道已存在版本；`versionName` 同步递增；更新填 Release Note | ✅（首版） | 《上传版本》[已核]。审计现状 `versionCode=1, versionName="1.0"` | 首版即 1/1.0；后续策略见第 6 节 |
| B7 | 包体与资源数量 | ✅ | 《应用信息审核标准》[已核]：APK ≤4GB、资源文件单个 ≤4GB、数量 ≤10；《上传版本》[已核]：上传 APK ≤3GB、1 个 OBB ≤4GB、资源区文件总数 ≤30（两处口径差异按 APK ≤3GB、资源分批准备）。审计：debug APK 31,577,555 B（约 30 MiB）；资产为 3 个 TSV + `index.json` + 1 个 23KB WAV + 图标 | release 包预计同量级，远低于限制；无需 OBB |
| B8 | 安全与代码合规（无病毒木马/暗中监控/窃取数据/改其他应用数据；无未公开 API；第三方 SDK 不得含热修复/可执行代码加载；不频繁静默联网；不强制启动蓝牙/摄像头） | ✅ | 《应用信息审核标准-应用安全》[已核]。审计：全部 Kotlin 无网络/反射加载/热修复代码；依赖仅 PICO Spatial SDK 6.3.4、PICO 分叉 Compose 2.2.3、AndroidX、Kotlin 协程/序列化；无 ML 模型、无 3D 模型、无热修复 SDK；APK 内无 `INTERNET` 权限（进程层面无法联网） | 保持依赖清单最小化；新增 SDK 前重跑审计并更新第 3 节 SDK 清单 |
| B9 | 不依赖其他厂商服务导致中断型逻辑；CN 账号/配套服务境内可访问；CN 游戏服务器在大陆且数据不互通 | ✅（当前形态） | PXRC **R9002**（点名 Firebase、Cloud Messaging、OneSignal）、**R9001/R9004**、**R10002** 强制 √ [已核]。审计：无 Firebase/Umeng/Bugly/Sentry/OneSignal 等任何分析/推送/云服务依赖；无后端、无 socket、无 URL 调用（DEX 中仅两条 AndroidX 惰性反馈链接字符串） | WordSpace 保持纯离线架构即天然满足；若未来加云功能需单独评估 CN 服务器与数据隔离 |
| B10 | 不得简单打包网站/套模板/内容聚合/罗列链接/换皮；不得提交隐藏违规或热更 | ❌ | 《应用信息审核标准-基本内容要求》[已核]；官方常见拒因含「低质套壳」。审计结论：**当前仓库是未改动的 PICO Spatial Compose 计数器 starter**（`Main.kt` 为 counter demo，仅有一个 `opaqueSurfaces` 布尔偏好与模板提示音），WordSpace 产品层未实现 | 按 `docs/SPEC.md` 完成词卡/复习/存储/TTS/导入/5 标签页核心闭环并真机走通后再提审；本文件第 4 节文案只能描述最终包内真实存在的功能 |
| B11 | 16 KB 页对齐（每个 `arm64-v8a` `.so` 的所有 `PT_LOAD` 段 `p_align ≥ 0x4000`；`zipalign -c -P 16`） | 待定 | 《Vibe Lab 提交要求-硬性规则 6》[已核]：判据只看 ELF LOAD 对齐；现役 PICO 设备实测 `PAGE_SIZE=4096`，策略 `warn` 仅警告，`enforce` 下硬失败；Android 官方要求 AGP≥8.5.1+NDK r28+ 默认对齐，r27 及以下加 `-Wl,-z,max-page-size=16384`；注意 GNU_RELRO 段尾边界。PICO Store PXRC **未列 16KB 项（是否强制 [未核]）**；Google Play 对 targetSdk35+ 要求 2027-02-01 起支持。本仓姊妹工具 `pico-space-pro-kit/internal/system/preflight.go` 已把 `p_align < 0x4000` 设为发布闸门。审计：`useLegacyPackaging=false`（so 不压缩），唯一打包 so 为 `libandroidx.graphics.path.so`（约 10KB），但未实测 ELF 对齐 | 按第 6.4 节命令对 release APK 实测；若 `<0x4000` 则升级 AndroidX graphics-path/NDK 或加链接参数后重验 |
| B12 | 备份与数据安全配置 | ✅ | 平台隐私准则要求传输与存储加密或去标识化（本应用无传输）。审计：`AndroidManifest.xml:14` `android:allowBackup="false"`；学习数据位于应用私有目录 | 保持 `allowBackup=false`；注意卸载即清除全部学习数据，属隐私最小化的预期行为 |

### 1.3 签名

| # | 核对项 | 状态 | 平台要求与审计依据 | 动作 |
|---|---|---|---|---|
| C1 | Release 数字签名 keystore（强密码、建议有效期 ≥25 年、离线备份、证书永久一致） | ❌ | 《关于应用签名》[已核]：所有开发者必须对 release 版本数字签名；Unity/Unreal 出包前须指定自建 keystore；所有更新必须用同一证书，不可抗力换签名须联系 PICO 支持（Freshdesk 工单）。审计：项目**无 `signingConfig`、无 `buildTypes { release }`、无 keystore/`key.properties`**；现有 `app-debug.apk`（2026-12-04 03:38 构建）由 `~/.android/debug.keystore`（alias `androiddebugkey`，`CN=Android Debug`）签名，证书 SHA-256 `98:B0:04:5E:58:36:87:0D:63:01:11:A2:90:63:2E:A4:AC:45:B9:B1:94:1E:27:E5:61:D8:69:8A:70:18:06:B5`；当前签名配置 `{V1:false,V2:true,V3:false,V4:false}`，merged manifest `debuggable=true`；今日出 release 将是未签名包 | 按第 6.1–6.3 节生成永久 release keystore 并配置；debug 证书绝不能用于上架；keystore 与密码离线双备份 |
| C2 | 签名方案 v2/v3 | 待定 | PICO 签名文档未点名 v2/v3（[未核] 是否强制），链接 Android/apksigner；Android 官方建议 v1→v2→v3 全签（v2 自 Android 7.0、v3 自 Android 9）。本项目 minSdk=35（若按 B3 下调至 29 仍为 Android 10），v1 可不开 | release 显式启用 v2+v3，`apksigner verify --verbose` 确认（第 6.3 节） |
| C3 | 禁止 `android:sharedUserId` | ✅ | 《关于应用签名-安全建议》[已核]：发现 `sharedUserId` 会提示数据泄露风险（Android 13 起废弃）。审计：源 Manifest 无该属性 | 保持 |
| C4 | 平台统一签名 / 应用加固的影响认知 | 待定 | 《关于应用签名-平台签名》《About app hardening》[已核]：上传后 PICO 对所有应用做统一平台签名；开启「应用加固」会解包→加固 `.so`→重打包并**变更应用签名**，加固开关一旦开启不可更改，已自行加固须关闭该开关；加固约 +1–2MB 包体、+5MB 内存。加固后是否影响绑定签名指纹的 OIDC/Entitlement/社交服务 [未核]（审计未决项 4） | WordSpace 无登录/OIDC/IAP/社交/第三方签名校验，受影响面小；首版建议**不开启加固**（无自研 native 敏感逻辑，唯一 so 为 AndroidX）；如要开启先开工单确认 |

### 1.4 功能、性能与系统能力（PXRC 必达项，真机自检）

| # | 核对项 | 状态 | 平台要求 | 动作 |
|---|---|---|---|---|
| D1 | 帧率：游戏/交互应用稳定 ≥72 FPS；媒体类 ≥60；Early Access ≥60（45 分钟或核心流程取短；AppSW 按目标帧率一半，R3001） | 待定 | PXRC **R3001** [已核]；正式游戏门槛 72FPS、Early Access 60FPS | 在 PICO Space Pro / PICO 4 Ultra（PICO OS 6）真机用核心学习流程实测帧率并记录 |
| D2 | 热/电：满电连续运行 Neo3/PICO 4 系列 45 分钟、**PICO Space Pro 60 分钟**不触发低电/过热警告（R3002） | 待定 | PXRC **R3002** 强制 | 真机满电长跑，记录温度/电量/警告 |
| D3 | 连续 45 分钟无崩溃/卡死/花屏/无响应（R3003）；冷启动 5 秒内出 VR/Loading 画面、10 秒内进主菜单（R3004） | 待定 | PXRC R3003/R3004 | release 包真机计时与稳定性长跑 |
| D4 | 系统能力：Home 键暂停返回保进度（R4001）、摘头显继续下载（R4002）、截屏/录屏不阻断（R4003）、双击右侧面板快速透视（R4005）、长按 Home 重置视角（R4006）、菜单键呼出应用菜单（R7001） | 待定 | PXRC R4001–R4006、R7001 [已核] | 逐项真机验收；R4002（下载续传）本应用无下载功能，提审备注说明不适用；学习进度需在 Home 暂停后保留（依赖本地 JSON 持久化实现） |
| D5 | 默认语言匹配系统；CN 需完整简体字库与汉化；海外至少英语（R9007）；PICO 4+ 渲染分辨率建议 2160×2160（R9010 建议） | 待定 | PXRC R9007/R9010；控制台支持 16 种语言、可机器翻译后人工校对 | 完成 WordSpace 简中/英文全量文案；真机切换系统语言验证；按建议分辨率检查 UI 清晰度 |
| D6 | 特性支持勾选与安全模式一致 | 待定 | 《上传版本-特性支持》[已核]：系统自动识别特性并可人工修改；安全模式（Spatial 默认 0.5m 透出/1m 半透/1.5m 全透、VR 边界、MR 障碍物+速度检测）；勾选安全区大小须与应用内推荐值一致（S1008） | WordSpace 为空间面板式学习应用，使用系统视线悬停+捏合/手柄高层事件；提审时核对自动识别结果，按实际勾选「支持手柄」等特性，不勾选未使用的眼动/手追/面部/MR 捕捉 |
| D7 | 多人语音可应用内开关并明确提示、蓝牙断连正常（R10003） | 不适用 | PXRC R10003 | 本应用无麦克风、无语音通话；TTS 为本地朗读播放，建议在 UI 提供发音播放/停止控制 |
| D8 | 手势 H1001–H1005、MR M1001–M1006、MR 安全 M2001–M2003、Avatar A1001–A1007、体感 S1001–S1009 | 待定（按实际使用项） | PXRC 各系列 [已核] | 首版仅用手柄/高层捏合与视线，不接入底层手追/眼动/MR 网格/Avatar/体感；若后续启用对应能力再按清单验收 |

### 1.5 商店素材与文案

| # | 核对项 | 状态 | 平台要求 | 动作 |
|---|---|---|---|---|
| E1 | 基础应用图标 1 张：JPG/JPEG/PNG，1024×1024；控制台表单要求 ≤2MB、1:1、最小宽 380px、推荐 JPEG；不得用通用认知图形/误导元素/排名暗示/其他品牌标识 | ❌ | 《应用信息审核标准-资产表》《编辑应用信息-图片视频表》[已核] | 设计 WordSpace 自有 1024² 图标并压到 ≤2MB；现有 `res/mipmap-xxxhdpi/ic_spatial_launcher.png` 为模板图 |
| E2 | **发布 PICO Space Pro 必须提供分层图标**（PXRC **R1001** 强制 √）：2–3 层 1024×1024 PNG——`icon_bg.png`（必传，≤4MB，内容在方形内切圆内，**切圆内禁止任何透明/半透明像素**，推荐 Display P3）、`icon_fg2.png`（必传，主体在切圆内，**边缘锐利、不得有半透明过渡/半透明阴影/倒影/高光**）、`icon_fg3.png`（可选）；系统自动 Z 轴浮起并生成高光阴影，**禁止手工画阴影/高光**；按 `mesh.svg` 三区构图；包内图标与平台信息对应且至多一个 | ❌（结构已就绪、美术与许可缺失） | PXRC R1001；《应用图标与分层设计》CN/EN [已核]；《使用 App Identity Configurator》[已核] | 仓库已有 `res/drawable/icon_3d_layer_0..2.png`、`icon_3d_sdf_0..2.png` 并经 `res/values/drawables_3d.xml` 接线（模板 PICO 美术，无许可文件）；替换为 WordSpace 品牌分层图，用 Android Studio PICO > Tools > App Identity Configurator 生成 SDF 与合成图标，或手动上传三层 |
| E3 | 宽幅海报 1 张：2560×1440（16:9）；审核页 ≤5MB，控制台表单必传且 ≤2MB、最小宽 978px | ❌ | 同上两页 [已核]（两处大小口径按 ≤2MB 交付最稳） | 按第 5 节镜头制作 |
| E4 | 方形海报 1 张：1024×1024（1:1）；表单必传 ≤2MB、最小宽 978px | ❌ | 同上 | 制作 |
| E5 | 详情截图 4–7 张（至少 4 张不同内容）：2560×1440、16:9、JPG/JPEG/PNG；表单 ≤2MB、最小宽 1680px（审核页 ≤5MB）；画面不得有浮于画面的 LOGO/水印/文字；主体居中上、清晰 | ❌ | 《应用信息审核标准》《编辑应用信息》[已核] | WordSpace 界面实现后真机截取（第 5 节 S1–S7），导出 2560×1440 并压至 ≤2MB |
| E6 | 详情视频最多 3 个：MP4，1080p/1440p，16:9，Store 单个 ≤100MB（Vibe Lab ≤500MB）；封面 2560×1440 ≤5MB | ❌ | 同上；Vibe 口径见《Vibe Lab 发布指南》[已核] | 真机录制（第 5 节 V1–V6），剪辑后转码 |
| E7 | 文案：名称 ≤50 字符；一句话简介 ≤60 字符（Vibe ≤80）；详细描述/应用简介（Vibe ≤1000，支持受限 Markdown）；版本说明 ≤8000 字符（Vibe ≤1000）且与实际更新一致、不含链接/误导 | ✅（草案） | 《编辑应用信息》《Vibe Lab 提交要求》[已核] | 使用第 4 节草案；提交前按最终构建核对功能句 |
| E8 | 多语言资产 | 待定 | 见 A6 | 首版简中 + 英语；控制台可用 16 语言机器翻译后人工校对 |

### 1.6 隐私、数据与中国区合规

| # | 核对项 | 状态 | 平台要求与审计依据 | 动作 |
|---|---|---|---|---|
| F1 | 隐私政策链接始终可访问、与应用信息一致、**必须说明数据存储地点**、**政策主体与应用运营主体一致**、展示在商店详情页；CN/Global 分别填中文/英文 URL；另需用户协议 URL | ❌（草案已备） | 《应用信息审核标准-隐私政策》《编辑应用信息-隐私政策》[已核]；常见拒因含「隐私链接不可访问/缺中文/未写存储地点/主体不一致」 | 用第 3 节中英全文替换占位符后托管（建议两个独立 URL），自测可访问；准备用户协议（可基于同一离线承诺简版） |
| F2 | 中国大陆隐私政策内容 8 项清单 + 法律依据 | ✅（草案覆盖，待占位替换与复核） | 《中国大陆应用内容准则-用户隐私与数据保护》[已核]：须覆盖 PIPL/数安法/网安法/认定方法/儿童规定/App 信息服务规定；内容含①目的方式范围②敏感权限逐项说明③第三方共享与 SDK 清单④查询更正删除撤回授权途径⑤个性化推荐单独说明与关闭⑥账号注销方法⑦投诉举报渠道⑧敏感信息单独同意；2023-04-03 后无中文隐私协议直接拒发中国商店 | 第 3.1 节中文全文逐条对应；上线前法务/本人复核 |
| F3 | 全球隐私最低要求 | ✅（草案覆盖） | 《非中国大陆应用内容准则-用户隐私》[已核]：范围/目的/方法/存储位置/数据主体权利；随时撤回同意且无额外费用；最小化；**「从 XR SDK 收集的数据不得用于营销、广告或用户画像」**；未成年人数据遵守当地法律并披露 | 第 3.2 节 English full text |
| F4 | 权限最小化（R5001）；只申请 PICO 头显支持的权限（存储空间、位置、麦克风、电话、通讯录、相机为平台列举项）；使用对应功能时才弹窗；不得申请无关权限 | ✅ | PXRC **R5001** 强制 √ [已核]；CN 准则红线「未使用对应功能前不得提前弹窗索权」 | 现状源 Manifest 零 `<uses-permission>`，APK 实测仅 AndroidX 自动生成的签名级权限；保持零运行时权限架构 |
| F5 | 控制台「模块 6：政策合规」字段：隐私政策链接、软件版权、应用备案、游戏版号、IARC 内容分级、特殊行业资质、应用安全评估报告 | 待定（关键未决） | 字段存在于现行控制台文案字典 [已核]；但各字段是否必填、适用类目公开文档未说明（审计未决项 1）。PICO 平台自身资质（琼ICP备2022001280 等）不等于开发者资质 | 提工单（控制台我的工单 / `picodevsupport.freshdesk.com`）或邮件 `pico-devcenter@bytedance.com` 取得**书面口径**：个人开发者、离线教育工具、免费、无 UGC/支付时，软件版权/备案/版号/安全评估哪些必传 |
| F6 | 中国区资质基线：App/ICP 备案、软件著作权、游戏版号 | 待定 | 工信部 2023-08《关于开展移动互联网应用程序备案工作的通知》[监管文件已核]：从事互联网信息服务的 App 须备案，通过分发平台/接入服务商办理；若自带网站/后端域名在大陆提供服务，隐私政策链接域名应完成备案。软著在中国版权保护中心（`register.ccopyright.com.cn`）登记，是「软件版权」字段与多数市场材料基础。游戏版号申请主体须企业、自然人/个体工商户无法直接申请、行业口径周期约 6–10 个月（NPPA 入口已核） | ① 尽早申请软件著作权（个人可登记）；② 隐私政策托管域名若用大陆主机/对象存储则先办备案，或选用境外托管并在工单中确认；③ WordSpace 定位「应用-教育」而非游戏，初步判断不涉及版号/实名防沉迷，但以 F5 书面答复为准 |
| F7 | 未成年人保护、实名认证与防沉迷 | 待定（初步不适用） | CN 内容准则 [已核]：游戏类应用上架前须接入实名+防沉迷；面向未成年人收集信息须专门规则+监护人同意；非儿童类应用名称/介绍/图标/元数据**不得含「适合幼儿」「适合儿童」**等暗示不满 14 周岁儿童的词语 | 文案已规避儿童导向措辞；政策含未成年人条款；若平台将类目判为游戏则需补实名防沉迷（重大范围变更，需提前决策） |
| F8 | UGC 管控与内容检测 | 不适用（当前形态） | CN 准则 [已核]：含昵称/简介/评论/上传文本图片须有过滤、记录、举报响应、封号能力并接入内容检测服务，缺失将拒发/下架 | WordSpace 无账号、无公开发布、无 UGC；SAF 导入的词表仅本地解析。若未来加社区/上传，必须先建内容检测与举报链路 |
| F9 | 广告与抽奖 | ✅ | CN 准则 [已核]：游戏不得含广告（书面约定除外）；非游戏广告须标「广告」、有关闭；抽奖须公示概率 | 无任何广告 SDK/广告位/抽奖；首版免费无内购 |
| F10 | 年龄分级 | 待定 | CN：无需问卷，PICO 按内容给 8+/12+/16+（《应用信息审核标准-应用分级》[已核]）；Global：所有应用必须走 **IARC 问卷（免费）**，控制台填邮箱→申请问卷→提交→回平台校验证书 ID；内容更新影响分级须重填；虚假回答可致移除/封停 | CN 预期 8+（无社交/暴力/恐怖/消费，满足 8+「不得与陌生人自由交流」）；Global 提审前完成 IARC 问卷，按第 4.6 节建议如实作答 |

### 1.7 渠道、流程与时间窗

| # | 核对项 | 状态 | 平台要求 | 动作 |
|---|---|---|---|---|
| G1 | 十步提交流程：注册→组织资质→创建应用（名称查重）→收款（收费必需）→签协议→上传版本→测试渠道（可选）→编辑七类应用信息→提交审核→按月结算 | 待定 | 《应用分发概览》[已核] | 按 A 组完成账号主体后走流程 |
| G2 | 测试渠道（Alpha/Beta/RC）：每渠道最多 300 测试用户（未接受也占名额）；CN 账号填手机号、海外/企业填邮箱；CN 开发者只能邀 CN 用户；区域隔离 | 待定 | 《使用测试渠道》《渠道类型》[已核] | 提审前建 Beta 渠道加真机验收人员（含本人 Space Pro），用于 D 组性能与素材验收 |
| G3 | 审核测试账号：需登录/资产的应用须提供空白成年实名账号 1 个 + 高级账号 1 个；审核备注写清设置与测试案例；附件尽量给全量文案美术 | 不适用 | 《发布正式应用》[已核] | WordSpace 无账号体系；审核备注明确「纯离线应用、无登录、无服务器、无测试账号」，并附操作路径说明 |
| G4 | 审核节奏：5–7 个工作日；工单 1–3 工作日响应；每版本出审核报告；审核通过前不能创建新正式版本；频繁撤回降低优先级 | 流程须知 | 《发布正式应用》[已核] | 材料一次备齐再提交，避免反复撤回 |
| G5 | 发布窗口：PICO 商店每周四（UTC+8）批量标准发布；「审核通过后尽快发布」或定期发布；**中国大陆消费者商店首次发布只能选某个周四 10:00（UTC+8）**；企业商店首次只能尽快发布 | 流程须知 | 《发布正式应用》[已核] | 倒排期：考虑 5–7 工作日审核 + 周四窗口；若目标含 2026-12-19 比赛节点，优先评估 G6 快速通道或测试渠道 |
| G6 | Vibe Lab（创作者极速通道，**仅中国大陆**）：GitHub 仓库地址 + 完整 40 位 Commit ID（`git rev-parse HEAD`），平台云打包、**不接受 APK 直传、平台统一签名**；一个仓库一个应用、根即工程根；私有库配 Deploy Key；单文件 <100MB；Android Spatial 走自动打包审核；工具链硬口径：Gradle wrapper 8.13 / AGP 8.13.x / 云端 JDK 17（Java/Kotlin target ≤17）/ compileSdk 与 targetSdk 35 或 36 / minSdk ≤35 / 仅一个 Application module / 只产 APK；不得提交 `local.properties`、keystore、密码、token；表单必填 AI IDE 与主要 AI 模型、特性标签至少 1 项；标签 ≤10 个每个 ≤10 字符；约 24 小时可见 | 待定（通道决策） | 《Vibe Lab 发布指南》《Vibe Lab 提交与开发要求 v1.0》[已核] | 现状仓库 `main` 分支**零提交、全部 untracked、无 remote**（审计实测），计划仓库 `https://github.com/Boulea7/wordspace-xr` 仅存在于文档。若走 Vibe：建 GitHub 仓库→首次提交（不含 keystore/`local.properties`）→确认仅 `app` 一个 Application module→让 release 构建在无签名配置时成功（平台签名）→填表单（AI IDE/模型如实填写） |
| G7 | 付费与 IAP：付费应用必须开启 Entitlement Check 且解锁必须走 PICO IAP，不得用许可证密钥/外部链接/二维码/短信自有解锁（P2001 强制）；免费应用建议开启；CN IAP/DLC 开放口径文档冲突（审核标准页称暂不支持 vs IAP 文档/落地页宣传）[未核] | 待定（建议首版免费） | 《发布正式应用》、PXRC **P2001**、《IAP 简介》[已核] | 首版免费、无内购、无 Entitlement，规避未决口径；未来付费须走 PICO IAP 并先工单确认 CN 个人类目能力 |
| G8 | 比赛提交节点 2026-12-19 | 硬约束 | 审计签名章节明确「required before the 2026-12-19 contest submission」 | 倒排：功能实现→真机验收→素材→签名打包→（Store 审核或 Vibe/比赛通道） |

### 1.8 核对结论（当前阻断项）

1. **B10 + B4 + B5（产品与身份缺口）**：没有 WordSpace 实现，且包名/应用名仍是模板。
2. **C1（无 release 签名）**：12-19 前必须完成 keystore 与 release 配置。
3. **F1 + F5/F6（隐私托管与中国区资质口径）**：政策草案已备但未托管、主体占位未填；软著/备案/版号必填口径需工单书面闭环。
4. **E1–E6（全部商店素材未制作）**：且截图/视频依赖 WordSpace 真机界面。
5. **B3（minSdk=35 与 Store 设备矩阵冲突）**：Store 通道需调 minSdk 或取得控制台/工单确认。

---

## 2. 权限说明

总原则（PXRC **R5001** [已核]）：按需要申请**最小**安卓权限，不得申请 PICO 头显不支持的权限；权限必须与实际功能相关；结合中国区隐私准则，**未使用对应功能前不得提前弹窗索权、索权频率不得超过必要限度**。

### 2.1 本应用实际声明/合并的权限（审计实测基线）

| 权限 / 特性 | 现状 | 用途 | 触发时机 | 拒绝后的降级 |
|---|---|---|---|---|
| `com.example.spacepro.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（改名后自动变为 `io.github.boulea7.wordspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`） | 已合并进 Manifest 与 APK（`aapt2 dump permissions` 实测可见） | **signature 级**权限，由 `androidx.core:core:1.16.0` 的 Manifest merger 自动生成，用于保护运行时注册、带 `RECEIVER_NOT_EXPORTED` 标志的广播接收器；应用代码不直接使用 | 安装时由系统按签名级权限自动授予，**不弹运行时授权框、用户不可见** | 无拒绝路径；不涉及任何用户数据 |
| `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false" android:version="1"/>`（`AndroidManifest.xml:4-7`） | 已声明；这是**硬件特性声明，不是权限** | 表明应用使用 VR 头部追踪能力；`required="false"` 表示不以此特性作为安装过滤条件 | 系统/商店用于设备兼容性判断；PICO 头显原生具备 | 无授权弹窗；在不支持该特性的设备上仍可安装（本应用目标设备均为 PICO VR 头显） |
| `android.permission.DUMP` | **不是本应用申请的权限** | 它是 `androidx.profileinstaller.ProfileInstallReceiver` 上的 `android:permission="android.permission.DUMP"` 保护属性，限制谁能向该接收器发命令 | 系统级 | 无 |

源 `AndroidManifest.xml` 中**没有任何 `<uses-permission>`**；Manifest 第 9–10 行仅有一段注释，列出未来启用 SensePack/TrackingPack 时才需声明并运行时请求的 `com.picovr.permission.SPATIAL_DATA / HAND_TRACKING / EYE_TRACKING / ETFR`。审计对全部 Kotlin 代码检索 `requestPermissions`、`SPATIAL_DATA`、`HAND_TRACKING`、`EYE_TRACKING`、`SensePack`、`TrackingPack`、`EyeTrack`、`HandTrack`：**无任何命中**；应用代码不 import `com.pico.spatial.sense` / `com.pico.spatial.tracking`（尽管 Gradle 声明了这两个依赖）。PICO 6.3.4 各 AAR 的 Manifest 也均未声明 uses-permission。

### 2.2 经核查「不申请」的平台权限逐项说明

WordSpace 的目标交互（SPEC 与 `docs/dev/SPATIAL_API_NOTES.md` 结论）是：系统**视线悬停（gaze hover）+ 捏合（pinch）/手柄点击**的高层输入事件，经 PICO Spatial Compose 分发给按钮/卡片；触觉反馈经 `LocalHandControllerHaptic`；提示音经 PICO 系统音效与 `AudioResource.load(... FROM_ASSETS)` 播放内置 WAV。该路径**不需要**应用声明眼动/手追/空间数据运行时权限（审计引用 SPATIAL_API_NOTES.md:227-228,843,1156）。

| 权限（平台口径） | 平台用途与要求 | WordSpace 现状 | 若未来版本启用该能力的触发时机 | 拒绝后的降级 |
|---|---|---|---|---|
| `android.permission.INTERNET` / `ACCESS_NETWORK_STATE` / `ACCESS_WIFI_STATE` | 标准网络权限；PICO R5001 列举的可申请权限中未单列网络，但联网功能需声明 | **未声明**；无任何网络代码，APK 无 INTERNET 权限，应用进程在平台层面无法打开 socket；SPEC 明确「no INTERNET, no login, no collection, fully offline」 | 仅当未来新增联网功能（如云同步）时，在该功能首次使用前声明并说明，且须更新隐私政策 | 不适用（当前无网络功能）；未来若拒绝网络，离线词卡/复习主流程必须仍可用 |
| `android.permission.CAMERA` | 相机/彩透原始帧（`XR_PICO_camera_image`/`PXR_CameraImage`），仅 PICO 4 Ultra（系统 5.15+）与 Project Swan/PICO OS 6；需声明并动态申请（《Camera image data management (Unity)》[已核]） | **未声明、无相机 API、无相机资产** | 仅当未来使用相机图像/MR 相机功能时，在进入该功能时运行时弹窗 | 拒绝后相机相关功能不可用；词卡学习、复习、TTS、导入等主流程不受影响 |
| `android.permission.RECORD_AUDIO` | 麦克风/语音采集（R5001 列举「麦克风」）；多人语音须应用内开关并明确提示（R10003） | **未声明**；仅有音频**播放**（内置 `spatial_commit_cue.wav`，23,084 B PCM 单声道 48kHz 约 0.24 秒；以及系统离线 TextToSpeech 朗读）；全仓无 `AudioRecord` | 仅当未来加入语音输入/跟读评测时，在用户首次点击录音按钮时请求 | 拒绝后录音类功能不可用；单词发音播放（TTS）与提示音不需要麦克风权限，照常可用 |
| `com.picovr.permission.EYE_TRACKING` | PICO 运行时权限，动态 `requestPermissions`，用户明确授权后才可读 gaze；仅 Full Space；未捏合确认前注视不应触发交互（官方隐私设计规则） | **未声明、未请求、无眼动 API 调用**；使用的是 Spatial Compose 高层悬停/点击事件 | 仅当未来改用底层眼动数据（如注视点驱动的特殊交互）时，进入眼动功能时弹窗 | 拒绝后改用手柄射线 + 视线悬停的高层点击/捏合路径，核心学习流程不受影响 |
| `com.picovr.permission.HAND_TRACKING` | PICO 运行时权限，动态申请；双手各 26 关节 + pinch/aim；须支持手柄/手势流畅切换（H1001）；仅 Full Space | **未声明、未请求、无手部关节 API**；pinch 作为系统高层点击事件由 Compose 接收 | 仅当未来启用裸手手势追踪时，进入手势功能时弹窗 | 拒绝后全程使用手柄操作（射线/按键/触觉），满足 H1001 切换要求 |
| `com.picovr.permission.SPATIAL_DATA` | PICO 运行时权限；空间网格顶点/索引/逐顶点语义、场景理解、锚点（每应用 ≤1024、私有）；仅 Full Space | **未声明、未请求**；无 Spatial Mesh/锚点/场景理解代码 | 仅当未来加入空间扫描/MR 网格布局时，进入该功能时弹窗 | 拒绝后使用应用自带的固定空间面板布局与系统安全模式，不影响学习 |
| 存储权限（`READ/WRITE_EXTERNAL_STORAGE` 等，R5001 列举「存储空间」） | 运行时权限；targetSdk 35/36 下旧 `WRITE_EXTERNAL_STORAGE` 不再授予，应走 scoped storage / SAF | **未声明**；学习数据写入应用私有 `context.filesDir/wordspace/`（无需权限）；用户词表导入走 SAF `ACTION_OPEN_DOCUMENT`（系统文件选择器，无需存储权限；SPEC 上限 5MB / 20,000 行） | 仅当未来需要直接读写公共目录文件时再按 scoped storage/SAF 申请 | 用户在 SAF 中不选择文件或拒绝授权时，导入功能不可用；内置 2,100 词卡与手动学习流程不受影响 |
| 位置信息（`ACCESS_FINE_LOCATION` 等） | R5001 列举「位置信息」，须与功能相关 | **未声明**；无 `LocationManager` 等任何位置 API | 无此功能计划；如未来新增须先更新政策并按需弹窗 | 不适用 |
| 电话（`READ_PHONE_STATE` 等）/ 通讯录（`READ_CONTACTS`） | R5001 列举；无关申请可能不过 QA | **未声明**；无 `TelephonyManager`/`ContactsContract` | 无此功能计划 | 不适用 |
| PICO 账号登录 / Avatar 授权 | PICO 账号 + Avatar 服务授权弹窗（A1001），获授权后方可用 Avatar 形象 | **无账号、无登录、无 Avatar**（SPEC 明确 no login） | 无此计划 | 不适用 |
| 面部追踪 / 体感追踪（PICO Motion Tracker） | 无独立权限字符串；上传表单「特性支持」自动识别勾选；体感需配对校准（S1001–S1009） | 不使用 | 若未来接入再按 PXRC S 系列验收并在表单勾选 | 不适用 |

### 2.3 权限与隐私政策的对应

- 第 3 节隐私政策中文草案「二、权限说明」与英文政策 "Permissions" 章节按上表同一基线撰写：**本应用不申请任何运行时权限**。
- 最终提审前必须重跑 `aapt2 dump permissions app-release.apk` 与 Manifest merger 报告，确认实现过程中没有经依赖或代码意外引入权限；若引入新权限，必须同步更新本节、隐私政策、商店审核备注，并遵循「用时才弹、可拒绝、拒绝后降级」。

---

## 3. 隐私政策草案

> 使用说明：以下中文全文与 English full text 为可直接托管的政策草案。所有 `<...>` 占位符（`<operator-entity>` 运营主体全称、`<contact-email>` 联系邮箱、`<effective-date>` 生效日期）必须替换；运营主体必须与 PICO 开发者组织认证主体完全一致（平台硬性要求）。建议分别托管为两个 URL，填入控制台「中国大陆渠道隐私政策 URL」与「非中国大陆渠道隐私政策 URL」两个字段；另需准备用户协议 URL。政策内容须与最终提交 APK 的实际行为一致（当前审计基线：零运行时权限、无网络、本地存储、仅音频播放）。

### 3.1 中文隐私政策（中国大陆渠道）

# WordSpace 隐私政策

**生效日期：`<effective-date>`**
**更新日期：`<effective-date>`**
**运营主体：`<operator-entity>`（以下简称「我们」）**
**联系邮箱：`<contact-email>`**

WordSpace（空间单词卡，以下简称「本应用」）是一款在 PICO 头显空间界面中使用的英语单词学习工具。本应用按「离线优先、数据最小化」设计：**本应用不提供账号注册与登录，不连接服务器，不收集您的个人信息，所有学习数据仅保存在您的设备本地。** 本政策说明我们处理信息的情况、您的权利以及联系方式。请您在使用本应用前仔细阅读本政策。

本政策依据《中华人民共和国个人信息保护法》《中华人民共和国数据安全法》《中华人民共和国网络安全法》《App 违法违规收集使用个人信息行为认定方法》《儿童个人信息网络保护规定》《移动互联网应用程序信息服务管理规定》等法律法规制定，遵循合法、正当、必要和诚信原则。

## 一、我们处理的信息及其目的、方式、范围

### 1.1 学习数据（仅存储于您的设备）

为提供词卡学习、间隔复习与进度记录功能，本应用在您的设备应用私有目录中保存以下数据：

- 词卡学习状态与复习进度；
- 按 SM-2 间隔重复算法生成的复习状态、复习记录与学习会话统计；
- 应用设置（例如界面外观开关）。

上述数据的存储位置为设备上本应用的私有存储目录（目标实现为 `context.filesDir/wordspace/wordspace.json`，并使用临时文件、备份文件与损坏恢复文件保证写入安全；当前模板版本的外观偏好保存在私有 `SharedPreferences` 中）。这些数据**仅保存在您的设备上，不会上传到任何服务器**。

存储期限：上述数据在您使用本应用期间持续保存在本地；当您在应用内清除数据、删除对应学习记录，或卸载本应用时，数据将被删除。本应用设置 `android:allowBackup="false"`，学习数据不参与系统云备份。

### 1.2 内置词库内容（非您的个人信息）

本应用随安装包内置三个词表共 2,100 张词卡：四级核心 1,000 词、六级核心 800 词、日常 300 词，每张卡片包含单词、音标、词性和中文释义。词库数据来源于开源词典项目 ECDICT（作者 skywind3000 / Linwei，MIT 许可），属于公开词典数据，不是您的个人信息。

### 1.3 您主动导入的词表文件（仅本地读取）

您可以通过 Android 系统文件选择器（SAF，`ACTION_OPEN_DOCUMENT`）主动选择自己的 CSV、TSV 或 Anki 词表文件导入本应用（单文件不超过 5MB、不超过 20,000 行）。本应用仅在您的设备上读取和解析该文件，并将词表内容写入本地学习库；**我们不会读取您选择的其他文件，不会上传导入文件或其内容**。您删除导入的词表或清除应用数据后，相关内容即从设备删除。

### 1.4 语音相关处理（不录音）

本应用的单词发音功能调用 PICO/Android 系统提供的**离线文字转语音（TextToSpeech）**引擎，在设备本地合成语音并播放；本应用内置一个约 0.24 秒的界面提示音用于操作反馈。本应用**不申请麦克风权限、不进行任何录音、不收集您的语音**。

### 1.5 我们不收集的信息

本应用不收集、不生成、不上传以下信息：设备标识符（如 IMEI、MAC 地址、序列号、ANDROID_ID、OAID 广告标识符）、位置信息、通讯录、电话状态、相机画面、麦克风音频、眼动数据、手部关节数据、空间网格/场景数据、账号信息、密码、支付信息；本应用不包含数据分析、崩溃上报、广告或推送 SDK，不进行用户画像或个性化推荐。

## 二、权限说明（逐项）

本应用在安装包清单中**不声明任何 Android 运行时权限**（`<uses-permission>` 为空）。安装包中仅存在一个由 AndroidX 组件自动生成的签名级权限 `...DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，用于应用内部广播接收器的安全保护，不涉及您的个人数据，也不会向您弹出授权请求。

针对 PICO 平台常见敏感能力，本应用的使用情况如下：

- **相机**：不申请 `android.permission.CAMERA`，不使用相机或彩透原始帧。
- **麦克风**：不申请 `android.permission.RECORD_AUDIO`，不录音；仅播放发音与提示音。
- **眼动追踪**：不申请 `com.picovr.permission.EYE_TRACKING`，不读取眼动原始数据；您看到的视线悬停是 PICO 系统运行时分发给应用的高层交互事件。
- **手部追踪**：不申请 `com.picovr.permission.HAND_TRACKING`，不读取手部关节数据；捏合与手柄点击均为系统高层输入事件。
- **空间数据**：不申请 `com.picovr.permission.SPATIAL_DATA`，不进行空间网格扫描或场景理解。
- **存储**：不申请外部存储权限；学习数据写入应用私有目录，导入文件通过系统文件选择器授权访问。
- **网络**：不申请 `android.permission.INTERNET`，应用不含网络请求代码，在系统层面无法访问网络。
- **位置、电话、通讯录**：均不申请，本应用无相关功能。

本应用声明了 `android.hardware.vr.headtracking` 硬件特性且设置为非必需（`required="false"`），这不是权限申请。

如未来版本新增需要上述权限的功能，我们将在该功能使用前更新本政策，并在您首次使用对应功能时才弹出授权请求；您可以拒绝，拒绝后仅该功能不可用，词卡学习等核心功能不受影响。您也可以随时在系统「设置 - 应用 - WordSpace - 权限」中查看和关闭已授予的权限。

## 三、信息是否离开设备

**本应用运行时不发起任何网络连接，不设置后端服务器，您的学习数据、导入文件和设置不会离开您的设备。** 本应用安装包不包含网络权限，从系统层面保证应用进程无法建立网络连接。

在应用开发与构建阶段，开发机曾访问公开 Maven 仓库（Google、Maven Central、PICO 制品镜像）、Gradle 发行版地址以及 ECDICT 开源数据仓库以下载依赖和生成词库；这些活动与最终用户及其设备无关，生成的词库数据以静态文件形式随安装包分发。

## 四、第三方组件与数据共享

我们不会向任何第三方出售、出租或共享您的个人信息，也不存在为商业目的向第三方提供数据的情形。本应用使用的开源/平台组件均在您的设备本地运行，清单如下：

| 组件 | 提供方 | 许可 | 在本应用中的用途 | 数据相关说明 |
|---|---|---|---|---|
| PICO Spatial SDK 6.3.4（core、foundation、ui:platform、ui:foundation、ui:design、sense、tracking 等） | PICO Immersive Pte. Ltd. | 专有许可，适用《PICO SDK License Terms》（https://developer.picoxr.com/document/distribute/sdk-license-terms/ ），AAR 内许可文本声明 AS-IS | PICO 空间界面、Compose 空间 UI、与 PICO 系统运行时的本地交互 | 以本地 Binder/IPC 与 PICO 系统服务通信；本应用不通过该 SDK 收集或上传个人信息；PICO 系统服务自身的数据处理请参阅 PICO 官方隐私政策 |
| PICO 分叉 Jetpack Compose 2.2.3（`com.pico.spatial.ui:*`，包名仍为 `androidx.compose.*`） | PICO / Jetpack Compose 社区 | Apache License 2.0 | 空间 UI 框架 | 本地运行，无数据收集 |
| AndroidX（core-ktx 1.13.0 / core 1.16.0、appcompat 1.6.1、annotation 1.7.0 及 lifecycle、activity、fragment 等传递依赖） | Android Open Source Project / AndroidX | Apache License 2.0 | 基础兼容与 UI 支持 | 本地运行；其中 `androidx.graphics.path` 提供唯一打包原生库 `libandroidx.graphics.path.so` |
| Kotlin 2.1.20、kotlinx-coroutines、kotlinx-serialization | JetBrains / Kotlin 社区 | Apache License 2.0 | 语言与协程、序列化 | 本地运行 |
| ECDICT 词库数据（cet4-core、cet6-core、daily-300 三个 TSV 及 index.json） | skywind3000（Linwei）及 ECDICT 贡献者 | MIT License（许可全文见应用仓库 `third_party/ECDICT/LICENSE`） | 内置 2,100 张词卡的单词、音标、词性、释义数据 | 公开词典数据，非个人信息；按 MIT 要求保留版权与许可声明 |

除上述随包组件外，本应用不集成任何广告、统计分析、崩溃监控、推送或社交 SDK。我们不会将从 XR SDK 或本应用获得的任何数据用于营销、广告或用户画像。

## 五、您的权利

由于本应用不收集、不上传您的个人信息，您的权利可通过以下方式直接行使：

- **查询与更正**：您可以在应用内查看词卡与复习记录，并可编辑/管理学习内容；
- **删除**：您可以在应用内删除词表、学习记录或清除应用数据，也可以卸载本应用；卸载后应用私有目录中的全部数据将被删除；
- **撤回授权**：本应用当前不申请任何运行时权限，因此无需撤回授权；若未来版本申请权限，您可随时在系统设置中关闭，关闭不影响已存储在本地的数据；
- **账号注销**：本应用无账号体系，不涉及账号注销；
- **投诉与举报**：如您对本政策或个人信息处理有任何疑问、意见或投诉，可通过 `<contact-email>` 联系我们，我们将在法律法规规定的期限内核实并处理。您也可以通过 PICO 平台渠道反馈：PICO 头显内「设置 - 通用 - 问题反馈 - 投诉举报」、邮箱 `service@picoxr.com`、客服电话 400-1006-822（服务时间 09:00–21:00）。

## 六、未成年人保护

本应用是面向普通英语学习者的通用学习工具，**不专门面向不满 14 周岁的儿童设计**，不提供账号注册、社交交流、用户内容公开发布或付费功能，也不主动收集未成年人的个人信息。若未成年人在监护人指导下使用本应用，其学习数据同样仅保存在本地设备。若监护人发现我们在未取得有效监护人同意的情况下处理了未成年人的个人信息，可通过 `<contact-email>` 联系我们删除。

## 七、个性化推荐与广告

本应用不提供个性化推荐、不投放广告、不进行用户画像，因此不存在个性化推荐关闭开关；本应用也不包含任何广告标识符（OAID）采集。

## 八、政策更新

我们可能适时修订本政策。当处理目的、方式、范围发生重大变更时，我们将更新本政策并在应用内以弹窗等显著方式提醒您，同时更新商店详情页与托管页面。政策更新后，生效日期以页面载明为准。

## 九、联系我们

- 运营主体：`<operator-entity>`
- 联系邮箱：`<contact-email>`
- 政策生效日期：`<effective-date>`

---

### 3.2 English Privacy Policy (Non-Mainland China channel)

# WordSpace Privacy Policy

**Effective date:** `<effective-date>`
**Last updated:** `<effective-date>`
**Operator / Data controller:** `<operator-entity>`
**Contact email:** `<contact-email>`

WordSpace ("the App", "we", "us") is an English vocabulary learning tool that runs inside the spatial interface of PICO headsets. The App is designed around an offline-first, data-minimization principle: **it has no account registration or login, it does not connect to any server, it does not collect your personal information, and all study data is stored only on your device.** This policy describes what information is handled, how it is handled, your rights, and how to contact us.

This policy is provided to meet the privacy requirements of the PICO Store for non-mainland-China regions, including clear disclosure of the scope, purpose, method, storage location of personal data and the ways to exercise data subject rights. We process information in accordance with applicable data protection laws and the principles of lawfulness, fairness, transparency, purpose limitation and data minimization.

## 1. Information we process, and the purposes

### 1.1 Study data (stored on your device only)

To provide flashcard learning, spaced repetition and progress tracking, the App stores the following data in the App's private storage on your device:

- flashcard learning state and progress;
- spaced-repetition (SM-2) review state, review logs and study session statistics;
- application settings (for example, an interface appearance toggle).

This data is stored in the App's private directory on the device (the target implementation uses `context.filesDir/wordspace/wordspace.json`, with temporary, backup and corruption-recovery files for safe writes; the current template build stores one appearance preference in private `SharedPreferences`). **The data remains on your device and is never uploaded to any server.**

Retention: study data remains on the device for as long as you use the App. It is deleted when you clear app data, delete study records inside the App, or uninstall the App. The App sets `android:allowBackup="false"`, so study data is not included in system cloud backups.

### 1.2 Built-in vocabulary content (not personal data)

The App ships with three word decks containing 2,100 flashcards in total: 1,000 CET-4 core words, 800 CET-6 core words and 300 daily words. Each card contains a word, phonetic transcription, part of speech and Chinese meaning. The vocabulary data comes from the open-source ECDICT dictionary project (author skywind3000 / Linwei, MIT License) and is public dictionary content, not your personal information.

### 1.3 Word lists you import (read locally only)

You may actively select your own CSV, TSV or Anki word-list files through the Android Storage Access Framework (`ACTION_OPEN_DOCUMENT`). The App reads and parses the selected file only on your device (single file up to 5 MB and 20,000 rows) and writes the word list into the local study library. **We do not read any other files you may have, and we do not upload imported files or their contents.** Imported content is removed from the device when you delete the imported deck or clear app data.

### 1.4 Voice handling (no recording)

The pronunciation feature uses the **on-device, offline Text-to-Speech engine** provided by PICO/Android to synthesize and play word pronunciation locally. The App also plays one bundled interface cue sound (about 0.24 seconds) for operation feedback. The App **does not request the microphone permission, does not record audio, and does not collect your voice.**

### 1.5 Information we do not collect

The App does not collect, generate or upload: device identifiers (such as IMEI, MAC address, serial number, ANDROID_ID or OAID advertising identifiers), location, contacts, phone state, camera frames, microphone audio, eye-tracking data, hand-joint data, spatial mesh or scene data, account credentials, passwords or payment information. The App contains no analytics, crash-reporting, advertising or push SDK, and it performs no user profiling or personalized recommendation.

## 2. Permissions

The App's manifest declares **no Android runtime permissions** (the `<uses-permission>` list is empty). The only permission present in the packaged manifest is a signature-level `...DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` automatically generated by the AndroidX core library to protect internal broadcast receivers; it does not concern personal data and no authorization prompt is shown.

For the sensitive capabilities commonly available on PICO devices:

- **Camera:** `android.permission.CAMERA` is not requested; the App does not use the camera or raw passthrough frames.
- **Microphone:** `android.permission.RECORD_AUDIO` is not requested; the App only plays audio (pronunciation and cue sounds) and never records.
- **Eye tracking:** `com.picovr.permission.EYE_TRACKING` is not requested and no raw gaze data is read; gaze hover used by the interface is a high-level input event delivered by the PICO system runtime.
- **Hand tracking:** `com.picovr.permission.HAND_TRACKING` is not requested and no hand-joint data is read; pinch and controller clicks are delivered as high-level system input events.
- **Spatial data:** `com.picovr.permission.SPATIAL_DATA` is not requested; no spatial mesh scanning or scene understanding is performed.
- **Storage:** no external-storage permission is requested; study data is written to the App-private directory and imported files are accessed through the system file picker.
- **Network:** `android.permission.INTERNET` is not requested and the App contains no networking code; the application process cannot open network connections at the platform level.
- **Location, phone and contacts:** none are requested; the App has no such features.

The App declares the `android.hardware.vr.headtracking` hardware feature with `required="false"`; this is a feature declaration, not a permission request.

If a future version adds a feature requiring any permission above, we will update this policy first and request the permission only when you first use that feature. You may decline; only that feature will be unavailable, while core flashcard learning remains fully functional. You can also review and revoke granted permissions at any time in the system Settings under Apps > WordSpace > Permissions.

## 3. Does data leave the device?

**At runtime the App makes no network connections and operates no backend server. Your study data, imported files and settings never leave your device.** Because the APK does not hold the Internet permission, the application process is prevented from opening sockets at the platform level.

During development and build, the development machine accessed public Maven repositories (Google, Maven Central, the PICO artifact mirror), the Gradle distribution and the public ECDICT data repository to download dependencies and generate the word decks. These activities do not involve end users or their devices; the generated vocabulary is shipped as static files inside the installation package.

## 4. Third-party components and data sharing

We do not sell, rent or share your personal information with any third party, and we do not provide data to third parties for commercial purposes. The components used by the App run locally on your device:

| Component | Provider | License | Purpose | Data note |
|---|---|---|---|---|
| PICO Spatial SDK 6.3.4 (core, foundation, ui:platform, ui:foundation, ui:design, sense, tracking) | PICO Immersive Pte. Ltd. | Proprietary, governed by the PICO SDK License Terms (https://developer.picoxr.com/document/distribute/sdk-license-terms/ ); AAR license text states AS-IS | PICO spatial UI, spatial Compose UI and local interaction with the PICO runtime | Interacts with PICO system services via local Binder/IPC; the App does not collect or upload personal information through it; PICO system services' own data handling is governed by PICO's privacy policy |
| PICO-forked Jetpack Compose 2.2.3 (`com.pico.spatial.ui:*`, keeping `androidx.compose.*` package names) | PICO / Jetpack Compose community | Apache License 2.0 | Spatial UI framework | Runs locally; no data collection |
| AndroidX (core-ktx 1.13.0 / core 1.16.0, appcompat 1.6.1, annotation 1.7.0 and transitive lifecycle, activity, fragment, etc.) | Android Open Source Project / AndroidX | Apache License 2.0 | Compatibility and UI support | Runs locally; `androidx.graphics.path` provides the only packaged native library, `libandroidx.graphics.path.so` |
| Kotlin 2.1.20, kotlinx-coroutines, kotlinx-serialization | JetBrains / Kotlin community | Apache License 2.0 | Language, coroutines and serialization | Runs locally |
| ECDICT vocabulary data (cet4-core, cet6-core, daily-300 TSVs and index.json) | skywind3000 (Linwei) and ECDICT contributors | MIT License (full text in `third_party/ECDICT/LICENSE` in the source repository) | The 2,100 built-in cards' words, phonetics, parts of speech and meanings | Public dictionary data, not personal information; copyright and license notices are retained as required by MIT |

The App integrates no advertising, analytics, crash-reporting, push or social SDK. Data collected from XR SDKs or through the App is not used for marketing, advertising or user profiling.

## 5. Your rights

Because the App does not collect or upload your personal information, you can exercise your rights directly:

- **Access and correction:** view and manage cards and review records inside the App and edit your learning content.
- **Deletion:** delete decks or study records inside the App, clear app data, or uninstall the App; uninstalling removes all data in the App's private directory.
- **Withdrawal of consent:** the App currently requests no runtime permissions, so there is no consent to withdraw; if a future version requests permissions, you can disable them in system settings at any time. Withdrawing permission does not delete data already stored locally.
- **Account deletion:** the App has no account system, so account deletion is not applicable.
- **Complaints:** for any question, concern or complaint about this policy or personal-data handling, contact `<contact-email>`; we will respond and handle it within the time limits required by applicable law. You may also use PICO's channels: in-headset Settings > General > Feedback > Report, email `service@picoxr.com`, or phone 400-1006-822 (09:00–21:00, China time).

## 6. Children's privacy

The App is a general-purpose learning tool for ordinary English learners and is **not designed specifically for children under 14**. It offers no account registration, social communication, public content posting or paid features, and it does not actively collect personal information from minors. If a minor uses the App under a guardian's guidance, their study data remains stored only on the local device. If a guardian believes the App has processed a minor's personal information without valid guardian consent, contact `<contact-email>` and we will delete it.

## 7. Personalized recommendations and advertising

The App provides no personalized recommendations, displays no advertising and builds no user profiles; accordingly there is no recommendation toggle. The App does not collect advertising identifiers.

## 8. Changes to this policy

We may revise this policy from time to time. Where the purpose, method or scope of processing changes materially, we will update this policy and notify you prominently (for example, with an in-app prompt), and update the store listing and hosted page. The effective date shown above governs the current version.

## 9. Contact

- Operator / data controller: `<operator-entity>`
- Email: `<contact-email>`
- Effective date: `<effective-date>`

---

## 4. 商店页文案草案

> 上线闸门：以下文案对应 SPEC 定义的 WordSpace 目标范围（离线词卡、SM-2、系统离线 TTS、SAF 导入、2,100 张 ECDICT 词卡）。审计时点这些 Kotlin 功能尚未实现；**提交前必须逐项对照最终 APK，凡未落地的句子一律删除或改为已实现表述**。文案遵循朴实、不夸张原则，不含「最」「第一」「AI 智能」等审计无依据的宣称，不含价格诱导词与链接。

### 4.1 标题（≤30 字；PICO 名称上限 50 字符）

**主选：`WordSpace 空间单词卡`**（共 16 个字符位：WordSpace 9 个字母 + 1 空格 + 6 个汉字）

备选：
- `WordSpace 单词卡`（更短，若平台查重发现「WordSpace」被占用时使用）
- `空间单词卡 WordSpace`

注意：提审时须在控制台做名称查重；若与现有应用重名且确为我方品牌，可按平台渠道申诉 `pico-devcenter@bytedance.com`。

### 4.2 一句话卖点（≤60 字符，PICO 一句话简介字段）

**`在 PICO 空间里离线背单词：词卡、间隔复习与发音，数据只存本机。`**

（实测 34 字符，满足 PICO 一句话简介 ≤60；Vibe Lab 字段上限 80 同样满足。）

### 4.3 详细描述（中文，≤500 字）

```
WordSpace 是一款在 PICO 空间界面中使用的英语单词学习工具，适合利用碎片时间记忆词卡。

内置三个词表共 2100 张卡片：四级核心 1000 词、六级核心 800 词、日常 300 词。每张卡片包含单词、音标、词性和中文释义，词库来自开源词典项目 ECDICT（MIT 许可）。

主要功能：
1. 词卡浏览与翻转，查看中文释义；
2. 按 SM-2 间隔重复算法安排复习，记录每张卡片的复习状态；
3. 调用系统离线语音合成朗读单词，不录音；
4. 通过系统文件选择器导入 CSV/TSV/Anki 词表（单文件不超过 5MB、20000 行）。

学习记录、复习状态和设置仅保存在设备应用私有目录。应用无账号、不联网、不申请相机/麦克风/眼动/手势/存储等权限，不收集个人信息。

操作支持手柄射线、视线悬停与捏合/按键点击，并提供轻微触觉反馈。界面以简体中文为主，同时提供英文界面。
```

（上述描述正文实测 390 字符（含标点、不含换行），满足任务要求 ≤500 字与 PICO 描述字段；若最终实现缺少某功能，删除对应条目后仍须保持上限内。）

### 4.4 关键词（以控制台实际关键词字段长度限制为准——审计未给出关键词规格，标待定）

中文建议词：`单词`、`背单词`、`英语`、`词卡`、`学习`、`记忆`、`间隔重复`、`SM-2`、`离线`、`教育`、`四级`、`六级`、`ECDICT`、`WordSpace`

英文建议词（Global 渠道）：`vocabulary`、`flashcards`、`english`、`spaced repetition`、`SM-2`、`offline`、`learning`、`CET-4`、`CET-6`、`WordSpace`、`PICO`

### 4.5 分类建议

- 中国区 / Global：**应用 → 教育（学习）类**（Vibe Lab 表单二选一为「应用 / 游戏」，选「应用」）。
- 理由：WordSpace 是工具型学习应用，无游戏化对抗、无虚拟货币、无抽奖、无社交；选教育/应用类目可避免游戏类目触发的版号、实名防沉迷等要求（最终类目树以控制台为准，待定）。
- 上传表单「特性支持」按实际勾选：支持手柄、视线（高层悬停/捏合）；不勾选眼动追踪、手势追踪、MR、Avatar、体感、面部追踪（与第 2 节权限基线一致）。

### 4.6 年龄分级建议

- **中国大陆**：无需开发者填问卷，由 PICO 评定 8+ / 12+ / 16+。按当前内容（词卡学习、无暴力/血腥/恐怖/性暗示/赌博、无陌生人交流、无 UGC、无消费），**预期评定为 8+**。注意 8+ 标准明确「不得出现与陌生人一对一/一对多的自由交流互动（含文字/语音/图片）」——本应用无任何交流功能，满足；文案与图标不得出现「适合幼儿/儿童」字样。最终以平台「应用分级」页结果为准（待定）。
- **非中国大陆**：必须完成 **IARC 国际年龄评级问卷（免费）**。问卷如实作答：无暴力、无色情、无恐怖、无赌博、无用户间通信、无用户生成内容公开、无广告、无内购、无个人数据共享 → 预期落入 IARC 最低评级档（具体图标与等级以 IARC 证书为准，不得自行使用分级图标）。内容更新影响分级时须重新填报。

### 4.7 Global 渠道英文文案草案

- Title（≤50 字符，实测 37）：**`WordSpace: Offline Spatial Flashcards`**
- Tagline（≤60 字符，实测 55）：**`Spatial word cards, SM-2 review, offline pronunciation.`**
- Description（与中文描述对应；精简版正文实测 ≤1000 字符，可兼容 Vibe 应用简介 ≤1000 字符口径）：

```
WordSpace is an English vocabulary tool for PICO headsets, built for short flashcard sessions.

It ships with three decks totaling 2,100 cards: 1,000 CET-4 core words, 800 CET-6 core words and 300 daily words. Each card shows word, phonetic, part of speech and Chinese meaning. Vocabulary comes from the open-source ECDICT project (MIT License).

Features:
- Browse and flip cards to see meanings;
- SM-2 spaced-repetition review with per-card state;
- Pronunciation via the system offline TTS engine (no recording);
- Import CSV/TSV/Anki lists via the system file picker (up to 5 MB and 20,000 rows per file).

Study records and settings are stored only in the app-private directory. No account, no network access, and no camera, microphone, eye-tracking, hand-tracking or storage permissions; the app collects no personal information.

Supports controller rays, gaze hover and pinch/button clicks with haptic feedback. UI in Simplified Chinese and English.
```

---

## 5. 素材清单与拍摄/录制建议

规格依据《应用信息审核标准》《编辑应用信息》《应用图标与分层设计》《Vibe Lab 发布指南》[已核]。交付统一按「审核页最大规格 + 表单 ≤2MB」取交集：**位图交付 2560×1440 或 1024²，单张压到 ≤2MB**（分层 bg 例外，≤4MB）。

### 5.1 资产清单

| 资产 | 数量 | 规格（平台硬口径） | 现状（审计） | 状态 |
|---|---|---|---|---|
| 基础图标 | 1 | JPG/JPEG/PNG，1024×1024；表单 ≤2MB、1:1、最小宽 380px | `res/mipmap-xxxhdpi/ic_spatial_launcher.png` 为模板图标 | ❌ 需 WordSpace 品牌图 |
| Space Pro 分层图标 | 2–3 层 | `icon_bg.png` 必传 1024² PNG ≤4MB（切圆内全不透明、推荐 Display P3）；`icon_fg2.png` 必传 1024²（边缘锐利、无半透明/阴影/高光/倒影）；`icon_fg3.png` 可选；禁止手绘光影；用 App Identity Configurator 生成 SDF | `res/drawable/icon_3d_layer_0..2.png` + `icon_3d_sdf_0..2.png` 已存在并经 `res/values/drawables_3d.xml` 接线，但是 PICO 模板美术、无许可 | ❌ 替换美术；结构接线可复用 |
| 宽幅海报 | 1 | 2560×1440，16:9；表单必传 ≤2MB、最小宽 978px（审核页 ≤5MB） | 无 | ❌ |
| 方形海报 | 1 | 1024×1024，1:1；表单必传 ≤2MB、最小宽 978px（审核页 ≤5MB） | 无 | ❌ |
| 详情截图 | 4–7 张（至少 4 张不同内容） | 2560×1440，16:9；表单 ≤2MB、最小宽 1680px（审核页 ≤5MB）；JPG/PNG；画面无浮层 LOGO/水印/文字 | 无 WordSpace 界面可截（功能未实现） | ❌ 依赖实现与真机 |
| 详情视频 | 0–3 个 | MP4，1080p/1440p，16:9；Store 单个 ≤100MB；Vibe ≤500MB；封面 2560×1440 ≤5MB | 无 | ❌ 必须真机录制 |
| 视频封面 | 随视频 | 2560×1440 ≤5MB（Vibe 明确；Store 可自动取首帧，建议自备） | 无 | ❌ |
| 文案资产 | 中/英各一套 | 名称 ≤50 字符、一句话 ≤60、描述按本文件第 4 节 | 本文件草案 | ✅ 草案待核对 |
| 隐私政策/用户协议 URL | 各 1（政策分 CN/EN 两个 URL） | 始终可访问、主体一致、写明存储地点 | 无托管、无仓库 PRIVACY 文件 | ❌ |

### 5.2 截图建议镜头（S1–S7，全部须来自真机运行的 release 画面）

截图必须在 PICO 真机（目标设备 PICO Space Pro；备选 PICO 4 Ultra，PICO OS 6）上运行**最终 release 包**截取，使用头显系统截屏或 PDC/`pico-cli`/姊妹工具 `pico-space-pro-kit-claude/tools/spatial-cast/spatial_cast.swift` 等本机抓取手段导出，再统一缩放/裁切到 2560×1440、压缩 ≤2MB。**不得用设计稿、模拟器画面或模板计数器画面冒充**（审核要求素材与应用实际一致，且截图方向/规格不符是常见拒因）。每张图只呈现一个核心内容，主体居中偏上、清晰，避免虚化与眩晕处理；图片上不要叠加浮于画面的 LOGO、水印或文字（平台视觉规则）。

| 编号 | 镜头 | 画面内容（以最终实现为准） | 验收要点 |
|---|---|---|---|
| S1 | 词卡正面主界面 | 空间中悬浮的 WordSpace 词卡：单词、音标、词性；手柄射线或视线悬停高亮态 | 16:9 构图；文字清晰；体现空间悬浮质感 |
| S2 | 翻卡看释义 | 捏合/手柄点击翻转后的卡片背面：中文释义 | 翻转交互真实画面；释义完整可读 |
| S3 | 复习流程 | SM-2 复习队列与评分操作界面、下一张卡片 | 展示间隔复习核心循环；按钮为实际实现文案 |
| S4 | 词表选择 | 三个内置词表（四级核心 1000 / 六级核心 800 / 日常 300）列表与词数 | 与实际资产行数一致（审计实测 TSV 行数） |
| S5 | 导入词表 | 系统 SAF 文件选择器选中 CSV/TSV 的画面 + 导入结果/词表出现 | 必须是系统选择器真实界面；若导入功能未完成则不拍此张 |
| S6 | 进度/设置 | 复习记录、学习统计或设置页（含外观开关等真实控件） | 只拍已实现页面；不虚构统计图表 |
| S7 | 空间全景 | Full Space 中词卡/面板在房间空间内的布局全景 | 体现 PICO 空间应用形态；安全边界内无遮挡 |

至少交付 S1–S4 四张不同内容（平台下限），建议 6–7 张覆盖 S1–S7；若某功能在提审版本中被裁剪，对应镜头一并删除，不要保留与包内功能不符的截图。

### 5.3 视频建议分镜（V1–V6，必须真机录制）

**视频必须使用真机录制**（头显系统录屏或 PDC/pico-cli 录屏），不得用模拟器、设计动画或外部宣传片素材替代；录制前安装 release 包（`debuggable=false`）、关闭调试浮层、确认帧率稳定（目标 ≥72FPS）、光线与空间边界正常。成片 MP4、1080p 或 1440p、16:9、Store 渠道 ≤100MB（若走 Vibe Lab 可到 ≤500MB）；建议时长 30–60 秒（时长为制作建议，平台未规定上限），可配简洁字幕但不要在画面上压常驻 LOGO/水印。

| 镜头 | 时长建议 | 内容 | 必须真机 |
|---|---|---|---|
| V1 开场进入 | 0–6s | 头显内启动 WordSpace，空间中词卡面板出现，主界面全貌 | 是 |
| V2 核心交互 | 6–18s | 视线悬停卡片→捏合/手柄点击翻转→显示释义；手柄射线移动与触觉反馈（可后期标注） | 是 |
| V3 发音 | 18–26s | 点击朗读，系统离线 TTS 播放单词发音（建议录制系统音频或后期配字幕说明「离线发音」） | 是 |
| V4 复习循环 | 26–38s | 评分→SM-2 调度→下一张→进度变化，展示连续学习 | 是 |
| V5 词表与导入 | 38–50s | 切换三个内置词表；演示 SAF 导入本地词表（若实现） | 是 |
| V6 收尾 | 50–60s | 回到主界面/图标在系统库中的显示，落 WordSpace 名称 | 是 |

视频封面取 V1 或 V6 的 2560×1440 清晰帧（≤5MB）。录制同时可采集 D1–D4 性能验收所需的帧率/温度/稳定性证据。

### 5.4 图标制作注意

- 按官方 `mesh.svg` 模板三区（中心主图形、扩充辅助元素、缓冲留白优先）构图；避免角标/横幅，如必须用装饰则放底部且不得覆盖图标顶部。
- 分层图中**不要**手工绘制阴影、高光、倒影或半透明边缘——系统在 Hover/注视时自动生成 Z 轴浮起、高光与阴影/视差；`icon_fg2` 边缘必须锐利。
- 背景层切圆内不得有任何透明/半透明像素，避免纯黑/深黑背景。
- 推荐走 App Identity Configurator（Android Studio 的 PICO > Tools）手动多图层模式并生成 SDF；AI Split 模式质量不保证，需人工检查。
- 包内图标须与商店中/英文信息分别对应，系统各处至多显示一个图标。

---

## 6. 签名与打包

### 6.1 现状（审计实测）

- 项目无 `signingConfig`、无 `buildTypes { release }`、无 keystore 或 `key.properties`（全仓检索 + `find` 确认）。
- 现有 `app/build/outputs/apk/debug/app-debug.apk`（31,577,555 B，2026-12-04 03:38）由本机 `~/.android/debug.keystore`（alias `androiddebugkey`，`CN=Android Debug`）签名；apksigner 证书 SHA-256：
  `98:B0:04:5E:58:36:87:0D:63:01:11:A2:90:63:2E:A4:AC:45:B9:B1:94:1E:27:E5:61:D8:69:8A:70:18:06:B5`
- debug 签名版本配置为 `{V1:false, V2:true, V3:false, V4:false}`；merged manifest 含 `android:debuggable="true"`。
- 结论：**今天直接出 release 包将是未签名包**，无法上传商店；debug 证书仅用于本机调试，绝不能用于上架，且 release 证书一旦用于首次上传即须永久一致。

### 6.2 生成 release keystore（占位路径示例）

以下路径 `/Users/ln/Developer/Personal/wordspace-xr/keystore/wordspace-release.jks` 为**占位示例路径**，实际位置由开发者决定；建议放在仓库外，或放在仓库内但确保 `keystore/`、`key.properties` 已加入 `.gitignore`（Vibe Lab 通道明确禁止提交 keystore/签名密码）。密码不要写进命令历史以外的任何文件，建议交互式输入或用环境变量。

```bash
# 使用 JDK 17+ 的 keytool（Android Studio 自带 JBR 亦可）
keytool -genkeypair -v \
  -keystore /Users/ln/Developer/Personal/wordspace-xr/keystore/wordspace-release.jks \
  -alias wordspace-release \
  -keyalg RSA -keysize 2048 \
  -validity 10950 \
  -storepass '<强密码-占位>' -keypass '<强密码-占位>' \
  -dname "CN=<operator-entity>, OU=Dev, O=<operator-entity>, L=<城市>, ST=<省份>, C=CN"
# -validity 10950 天 = 30 年，满足 PICO 文档指向的 Android 官方「建议有效期 ≥25 年」
```

生成后立即：

1. 用 `keytool -list -v -keystore <占位路径>` 记录证书 SHA-256/SHA-1 与别名，存入密码管理器/离线记录；
2. 将 keystore 文件与密码做**至少两份离线加密备份**（如加密 U 盘/个人密码库附件）；keystore 丢失后无法对同一应用更新签名，只能联系 PICO 支持（Freshdesk 工单）走换签名流程；
3. 确认 `.gitignore` 包含 `keystore/`、`key.properties`、`*.jks`、`*.keystore`。

### 6.3 配置 Gradle 并显式启用 v2/v3 签名

新建 `/Users/ln/Developer/Personal/wordspace-xr/key.properties`（不入库）：

```properties
storeFile=/Users/ln/Developer/Personal/wordspace-xr/keystore/wordspace-release.jks
storePassword=<强密码-占位>
keyAlias=wordspace-release
keyPassword=<强密码-占位>
```

在 `app/build.gradle.kts` 中增加（片段为需新增的配置；现状文件只有 debug 相关默认配置）：

```kotlin
import java.util.Properties
import java.io.FileInputStream

val keystoreProperties = Properties().apply {
    val f = rootProject.file("key.properties")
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
                enableV1Signing = false
                enableV2Signing = true
                enableV3Signing = true
            }
        }
    }
    buildTypes {
        release {
            isMinifyEnabled = false // 按当前工程实际；若开启混淆需补 keep 规则并复测
            signingConfig = signingConfigs.findByName("release")
            // 无 key.properties 时（如 Vibe Lab 云打包）回退为不配置签名，
            // 由平台统一签名；保证 keystore 缺失时 release 构建仍成功
        }
    }
}
```

出包：

```bash
cd /Users/ln/Developer/Personal/wordspace-xr
./gradlew clean assembleRelease
# 产物：app/build/outputs/apk/release/app-release.apk（若 Gradle 已配置签名则已签名）
```

若采用手动签名未签名产物（或复核签名），使用 Android SDK build-tools 的 `apksigner`（路径中版本号以本机安装为准，compileSdk 35 对应 build-tools 35.x）：

```bash
APKSIGNER="$HOME/Library/Android/sdk/build-tools/35.0.0/apksigner"   # 占位版本路径
APK=/Users/ln/Developer/Personal/wordspace-xr/app/build/outputs/apk/release/app-release.apk

# 手动显式 v2+v3 签名（对未签名/需重签产物）
"$APKSIGNER" sign \
  --ks /Users/ln/Developer/Personal/wordspace-xr/keystore/wordspace-release.jks \
  --ks-key-alias wordspace-release \
  --v1-signing-enabled false \
  --v2-signing-enabled true \
  --v3-signing-enabled true \
  "$APK"

# 验证签名方案与证书
"$APKSIGNER" verify --verbose --print-certs "$APK"
# 期望看到：Verified using v2 scheme (APK Signature Scheme v2): true
#          Verified using v3 scheme (APK Signature Scheme v3): true
# 证书 SHA-256 必须与 6.2 记录的 release 证书一致（不是 debug 的 98:B0:04:...:06:B5）
```

说明：PICO 签名文档只要求数字签名与证书一致性，**未点名强制 v2/v3（[未核]）**；但本项目 minSdk ≥29（Android 10），v2 已覆盖全部目标设备，显式开启 v3 可支持密钥轮换，按 Android 官方基线执行最稳。

### 6.4 16 KB 对齐校验命令

PICO Vibe Lab 判据（[已核]）：APK 内**每个** `arm64-v8a` `.so` 的所有 `PT_LOAD` 段对齐必须 ≥ `0x4000`（16384；`0x10000` 等更大值合法）；另跑 `zipalign -c -P 16 -v 4`。注意 `useLegacyPackaging=true`（so 压缩）时 zipalign 只报 `OK - compressed`、不提供对齐信息，**判据只看 ELF LOAD 对齐**；本工程已设 `useLegacyPackaging=false`（未压缩），配置方向正确。

```bash
APK=/Users/ln/Developer/Personal/wordspace-xr/app/build/outputs/apk/release/app-release.apk
WORK=/tmp/wordspace-16k-check
rm -rf "$WORK" && mkdir -p "$WORK"
unzip -o -q "$APK" 'lib/arm64-v8a/*' -d "$WORK"

# 1) 逐个 so 检查 ELF PT_LOAD 对齐（p_align 必须 >= 0x4000）
READelf="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/darwin-x86_64/bin/llvm-readelf"
[ -x "$READelf" ] || READelf=llvm-readelf
for so in "$WORK"/lib/arm64-v8a/*.so; do
  echo "== $so"
  "$READelf" -Wl "$so" | grep -E 'LOAD|Type:'
done
# 重点核对：每个 LOAD 行末尾 Align 为 0x4000 或更大；GNU_RELRO 段尾也须落在 16KB 边界

# 2) zipalign 16KB 校验
ZIPALIGN="$HOME/Library/Android/sdk/build-tools/35.0.0/zipalign"   # 占位版本路径
"$ZIPALIGN" -c -P 16 -v 4 "$APK" | tail -n 20
"$ZIPALIGN" -c -P 16 4 "$APK" && echo "ZIPALIGN_16K_OK"
```

审计已知唯一打包原生库是 `lib/arm64-v8a/libandroidx.graphics.path.so`（约 10 KB，来自 AndroidX）；若实测其 LOAD 对齐 `<0x4000`，处理手段（Android 官方 [已核]）：升级 AGP 至 ≥8.5.1 与 NDK r28+（默认 16KB 对齐），或对自有 native 构建加链接参数 `-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384`；预编译 AAR 内 so 不满足时升级对应 AndroidX 版本或改用 `packagingOptions.jniLibs.useLegacyPackaging=true` 压缩存放（但会改变 zipalign 判读方式，需以 ELF 判据为准）。姊妹仓库的发布闸门 `/Users/ln/Developer/Personal/pico-space-pro-kit/internal/system/preflight.go` 已实现 `p_align < 0x4000` 拦截，可作为判据参考。

### 6.5 出包后身份与权限复核

```bash
AAPT2="$HOME/Library/Android/sdk/build-tools/35.0.0/aapt2"   # 占位版本路径
"$AAPT2" dump badging "$APK" | grep -E "^package|native-code|application-label"
# 期望：package: name='io.github.boulea7.wordspace' versionCode='1' versionName='1.0'
#       native-code: 'arm64-v8a'；application-label 为 WordSpace 中文名
"$AAPT2" dump permissions "$APK"
# 期望：仅 io.github.boulea7.wordspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION（签名级）
#       不得出现 INTERNET / CAMERA / RECORD_AUDIO / 存储 / com.picovr.permission.*
# 确认 release 包不可调试：
"$AAPT2" dump xmltree --file AndroidManifest.xml "$APK" | grep -i debuggable || echo "no debuggable flag"
```

### 6.6 版本号策略

- `versionCode`（整数）：**同一应用在所有渠道（CN/Global、Store/Vibe、各测试渠道）已存在版本中必须严格最高**。首版提交用 `versionCode=1`（与现状一致）；此后**每次上传新构建 +1**（即使是被拒后重提也建议递增，避免与已上传构建冲突）。
- `versionName`：首版 `1.0`（现状）；之后采用 `MAJOR.MINOR.PATCH`：新增功能（如导入增强、新词表）升 MINOR（1.1、1.2），缺陷修复升 PATCH（1.0.1）；Vibe Lab 更新要求版本名称与上一版不同且仓库 Commit ID 或仓库内容至少一项变更。
- 每个正式版本必须填写 Release Note（Store ≤8000 字符、Vibe ≤1000 字符），内容与实际变更一致、不含链接与误导用语；建议维护 `CHANGELOG.md` 作为来源。
- 包名、签名证书在首次上传后永久不变；渠道差异只通过 PICO 控制台的构建渠道/区域配置实现，不另建 applicationId。

### 6.7 两条通道的打包差异

- **PICO Store 正式提审**：使用 6.2 的自有 release keystore 签名（v2+v3），上传单个 APK（≤3GB）；按 B3 先解决 minSdk 矩阵。
- **Vibe Lab（仅中国大陆极速通道）**：不接受 APK 直传，由平台云打包并**统一签名**；仓库中**不得**包含 keystore、签名密码、`local.properties`、token、部署私钥；Android Spatial 工程的 release 构建脚本不得硬配 release 签名（按 6.3 的「无 `key.properties` 回退」写法即可在云端成功产出唯一一个 release APK）；工具链须满足 Gradle wrapper 8.13 / AGP 8.13.x / 云端 JDK 17（本工程 Java/Kotlin target 11，满足 ≤17）/ compileSdk 与 targetSdk 35 或 36（现状 35 满足）/ minSdk ≤35（现状 35 满足）/ 仅一个 Application module / 单文件 <100MB。提交时填 GitHub 仓库 URL 与 `git rev-parse HEAD` 的完整 40 位 Commit ID。

---

## 7. 风险与待办

### 7.1 阻断级风险（按优先级）

1. **产品实现缺口（最高）**：审计时点 `/Users/ln/Developer/Personal/wordspace-xr` 仍是 PICO Spatial Compose 计数器 starter（包名 `com.example.spacepro`、应用名「空间练习」、`Main.kt` 为 counter demo）；WordSpace 的词卡 UI、SM-2 存储（`filesDir/wordspace/wordspace.json` 原子写/恢复）、系统离线 TTS、SAF 导入、5 标签页均未在 Kotlin 实现；`assets/decks/` 的 2,100 张 MIT 词卡无代码读取。距 2026-12-19 比赛提交约 15 天（自 2026-12-04 计）。**待办**：按 `docs/SPEC.md` 完成最小可提审闭环（内置词卡浏览/翻转 + SM-2 复习 + 本地持久化 + TTS + 词表选择；导入可作为紧随其后的版本，但文案/素材须与实际范围一致），并在真机走通。
2. **包名与品牌迁移未完成**：`com.example.spacepro` → `io.github.boulea7.wordspace` 仅存在于 SPEC/文档；应用名仍为模板「空间练习」。包名首次上传后不可变，名称需平台查重。**待办**：提审前一次性完成改名、改资源名、全仓检索残留，并出包复核（6.5）。
3. **Release 签名缺失**：当前只有本机 debug key（证书指纹见 6.1），无 release 构建配置；12-19 节点前必须生成永久 keystore、配置 v2/v3、离线备份。keystore 丢失即无法更新。
4. **中国区资质与隐私托管未闭环**：隐私政策中英草案已在本文就绪，但 `<operator-entity>`/`<contact-email>`/`<effective-date>` 为占位，尚无托管 URL 与用户协议 URL；控制台「软件版权/应用备案/游戏版号/特殊行业资质/安全评估报告」字段的必填口径公开文档未说明（审计未决项 1）。**待办**：① 确定运营主体（个人组织认证）与联系邮箱并托管政策；② 尽早登记软件著作权（`register.ccopyright.com.cn`）；③ 就个人开发者+离线教育免费应用的资质要求提工单取得书面答复（`picodevsupport.freshdesk.com` / `pico-devcenter@bytedance.com`）；④ 若政策域名使用大陆主机，按工信部 2023-08 通知办理 App/ICP 备案。

### 7.2 许可与开源合规冲突

5. **PICO Spatial SDK 专有许可与 Apache-2.0 开源计划的张力**：SPEC 计划将应用以 Apache-2.0 开源并发布到 `https://github.com/Boulea7/wordspace-xr`（该仓库目前仅存在于文档；本地仓库零提交、无 remote、无根 LICENSE）。审计实测 PICO Spatial SDK 6.3.4 各 AAR 自带 LICENSE.txt 声明「Copyright © PICO Immersive Pte. Ltd. … confidential and only available for and licensed to developers having entered into Mutual Non-Disclosure Agreement … subject to PICO SDK License Terms … AS-IS」，POM 无 licenses 块，制品经 `https://artifact.bytedance.com/repository/Volcengine` Maven 镜像分发。**风险点**：以 Gradle 依赖方式引用公开 Maven 制品通常不等于把 AAR 源码再分发，但公开应用源码仓库、公开依赖配置、以及 Vibe Lab 云打包拉取该依赖是否被 SDK License Terms 允许、是否要求署名/声明，审计未给出条款全文结论。**待办**：阅读 `https://developer.picoxr.com/document/distribute/sdk-license-terms/` 全文或开工单确认；公开仓库中**不要**提交 PICO AAR、`build/` 产物、模板图标与音频；在应用「开源许可/关于」页与隐私政策 SDK 清单中保留 PICO SDK 名称与许可链接。
6. **ECDICT（MIT）署名义务已部分履行、包内声明待补**：`third_party/ECDICT/LICENSE` 已存在且 SHA-256 与 `third_party/README.md` 记录一致（`f8552dd2…49ed0f`），provenance（上游 commit `39cfb96…`、源 CSV 哈希、过滤规则）文档完整，`index.json` 每张词表标注 `"source": "ECDICT (MIT)"`。**待办**：在应用内「开源许可」页（或 APK 内 `assets` 许可汇总）包含 MIT 许可全文与版权声明（skywind3000/Linwei）；商店描述中保留 ECDICT 署名（第 4 节已含）。
7. **Apache-2.0 组件的 NOTICE/许可汇总**：PICO 分叉 Compose 2.2.3、AndroidX、Kotlin、kotlinx-coroutines/serialization、Gradle wrapper 均为 Apache-2.0；发布包应随附 LICENSE/NOTICE 汇总（Apache-2.0 要求保留许可声明）。
8. **模板素材无许可来源**：`app/src/main/res/drawable/icon_3d_layer_0..2.png`、`icon_3d_sdf_0..2.png`、`res/mipmap-xxxhdpi/ic_spatial_launcher.png`（PICO 模板图标美术）与 `app/src/main/assets/audio/spatial_commit_cue.wav`（模板提示音）在仓库中无 license/provenance 说明。**待办**：上架前替换为自有或可商用素材（图标按第 5.4 节自制分层图；提示音替换为自有/CC0 音频并记录来源），不得把模板美术用于商店品牌资产或公开仓库。
9. **仓库治理**：`wordspace-xr` 当前 `main` 零提交、所有路径 untracked、无 remote、无根 `LICENSE`/`PRIVACY`。**待办**：首次提交前确认 `.gitignore` 排除 `build/`、`.gradle/`、`local.properties`（含本机 SDK 路径）、`keystore/`、`key.properties`；若走 Vibe Lab 需建 GitHub 仓库并取得 40 位 Commit ID；若计划开源，添加 Apache-2.0 LICENSE 并确认全部自有代码的著作权归属（个人项目即本人）。

### 7.3 平台未核项与技术验证

10. **minSdk 矩阵冲突（见 B3）**：现状 minSdk=35 不满足上传页「PICO 4/Neo3 → 29、仅 PICO 4 Ultra → ≤34」的文档口径；而 Vibe Lab 允许 ≤35。需在控制台实测设备选项或工单确认 PICO Space Pro（OS 6 / Android 16）对应的 minSdk 条目，再决定下调 minSdk 还是按目标设备限定。
11. **签名方案/16KB 是否为 PICO Store 强制**：公开 PXRC 与签名文档均未列 v2/v3 强制与 16KB 条目（审计未决项 2）；本文按 Android 16 基线主动满足（v2+v3、ELF ≥0x4000），并以第 6.4 节命令留证。
12. **平台加固/重签名影响**：本应用无签名指纹绑定服务（无 OIDC/Entitlement/社交/第三方签名校验），风险低；首版建议不开加固。
13. **真机质量验收全部未做**：72FPS、Space Pro 60 分钟热稳定、45 分钟稳定性、冷启动 5s/10s、Home/截屏/透视/重置视角等系统能力（D1–D4）均需在真机执行；素材录制（第 5 节）与性能验收可同一次真机会话完成。团队本地调研已有 B3110 / PICO OS 6.3.0 真机探针记录（见审计引用的 `docs/research/claude-sweep/pico-official-dev.md`），可复用该设备。
14. **TTS 离线引擎确认**：SPEC 要求系统离线 TextToSpeech；实现后须在真机**断网**状态验证单词发音（应用虽无 INTERNET 权限，但 TTS 由系统服务承载，需确认设备默认引擎为离线引擎），并在 UI 提供发音控制。
15. **工具链小缺陷**：`/Users/ln/Developer/Personal/wordspace-xr/README.md:13` 的 lint 命令 `node ../../tools/spatial-lint/cli.mjs --strict .` 从仓库根解析到不存在的 `/Users/ln/Developer/tools/spatial-lint/cli.mjs`；实际零依赖静态检查器在 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/cli.mjs`（`@pico-space-pro-kit/spatial-lint` v1.0.0，MIT，PICO CE-001..016/人体工学检查）。**待办**：修正 README 命令为正确相对路径或直接调用该绝对路径，提审前跑一次 `--strict`。
16. **通道与排期决策**：Store 正式审核 5–7 工作日且 CN 首次发布只能选周四 10:00（UTC+8）；若 12-19 比赛节点无法覆盖 Store 审核，可并行准备 Vibe Lab（仅 CN、约 24 小时、需 GitHub+Commit、平台签名、表单需填 AI IDE 与主要 AI 模型——本项目为 AI 辅助开发，应如实填写）或先用测试渠道（≤300 人）收集真机反馈。两条通道的包身份（包名/版本）策略须统一。
17. **未来商业化口径**：首版建议免费且无 IAP；若后续加入付费解锁，必须接入 PICO IAP 与 Entitlement Check（P2001），不得使用自有许可证/密钥/二维码解锁，并先工单确认中国区个人开发者 IAP/DLC 当前开放范围（审核标准页「暂不支持 IAP、DLC」与 IAP 文档/落地页宣传存在冲突，审计未决项 3）。

### 7.4 建议的最小行动顺序（2026-12-04 → 2026-12-19）

1. 立即：确定通道（Store 双区 / Vibe CN / 比赛提交形式）；提交资质与资质口径工单；注册/确认 PICO 账号与组织认证；启动软著登记。
2. 第 1 周：完成 WordSpace 核心闭环实现与包名/应用名迁移；生成 release keystore 并配置签名；跑通 release 构建、v2/v3 验证、16KB 校验、权限复核。
3. 第 2 周：真机性能与系统能力验收；录制/截取第 5 节素材；制作分层图标与海报；托管中英隐私政策与用户协议、替换全部占位符。
4. 节点前：跑 spatial-lint；测试渠道内测；按通道提交（Store 预留 5–7 工作日与周四窗口；Vibe 准备 GitHub 仓库与 40 位 Commit）；准备审核备注（纯离线、无账号、无测试账号）。

---

## 依据来源（均为 2026-12-04 审计实际抓取/只读核对的材料）

PICO 官方文档（CN）：`developer-cn.picoxr.com/document/distribute/` 下 `app-information-review/`（应用信息审核标准）、`functional-requirement-checklist-for-official-apps/`（PXRC R/H/M/A/S/P 全量项）、`app-review-overview/`、`content-review-for-mainland-china/`、`content-review-for-non-mainland-china/`、`upload-a-build/`、`sign-your-app/`、`edit-app-information/`、`formal-app/`、`use-the-testing-channel/`、`channel-types/`、`upload-to-vibelab/`、`pico-vibelab-requirements/`、`app-distribution-overview/`、`create-a-developer-account/`、`create-organization/`、`sign-the-pico-developer-product-distribution-agreement/`、`iap-intro/`；`developer-cn.picoxr.com/document/spatial-design/app-icon/`、`/spatial-toolkit/manage-app-icon/`、`/spatial-sdk/eye-tracking/`、`/hand-tracking/`、`/spatial-mesh/`、`/spatial-design/security-protection/`。

PICO 官方文档（Global/EN）：`developer.picoxr.com/document/distribute/` 下 `app-information-review/`、`upload-a-build/`、`sign-your-app/`、`about-app-hardening/`、`complete-payment-information/`、`automatic-settlement-and-payment/`；`/document/spatial-design/app-icon/`、`/document/unity/camera-image-data-management/`；`https://developer.picoxr.com/terms/`；Self-Publishing 博客。

监管与平台基线：工信部 App 备案通知（miit.gov.cn 2023-08）、中国政府网版本、NPPA 游戏审批查询与事项页、Android 16 KB page sizes、Android APK 签名方案与 apksigner 文档。

本地审计依据（只读）：`/Users/ln/Developer/Personal/wordspace-xr`（`app/build.gradle.kts`、`app/src/main/AndroidManifest.xml`、`app/src/main/kotlin/com/example/spacepro/**`、`app/src/main/assets/decks/**`、`app/src/main/res/**`、`gradle/libs.versions.toml`、`settings.gradle.kts`、`docs/SPEC.md`、`docs/dev/SPATIAL_API_NOTES.md`、`third_party/README.md`、`third_party/ECDICT/LICENSE`、`tools/build_decks.py`、构建产物与合并 Manifest）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-dev-account.md`、`monetization.md`、`pico-official-dev.md`；`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/DISTRIBUTION_AND_STORE.md`；`/Users/ln/Developer/Personal/pico-space-pro-kit/internal/system/preflight.go`；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/cli.mjs`。
