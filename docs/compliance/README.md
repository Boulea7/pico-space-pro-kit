# PICO 上架合规材料总览（docs/compliance）

> **文档性质：上架合规材料草案，尚未向 PICO 或任何平台提交任何应用、表单或工单。**
>
> - 汇总日期：**2026-12-04**。平台要求摘要来自当日对 `developer-cn.picoxr.com` 与 `developer.picoxr.com` 现行文档逐页抓取并从页面正文提取的核查清单（下文标注 `[已核]` 的规格均为当日官方原文），并交叉核对了本地既有调研与各应用仓库只读审计。
> - 本目录包含 **5 个应用的逐应用上架工作底稿**（`gazedrop.md`、`holovoice.md`、`neon-coaster.md`、`netsight.md`、`wordspace.md`）与本总览。各分册含七节：上架前核对表、权限说明、隐私政策中英草案、商店页文案草案、素材清单、签名与打包步骤、风险与待办。
> - 状态图例沿用各分册：**✅** 已有证据满足；**❌** 阻断/未完成；**待定** 需工单书面口径、真机验收、主体信息或素材制作后判定。
> - 各分册中的 `<operator-entity>`（PICO 组织认证主体全称，须与隐私政策主体一致）、`<contact-email>`、`<effective-date>`、`<keystore-path>` 均为占位符，提审前必须替换。
> - 本文档不构成法律意见；资质与备案以主管部门要求和 PICO 书面答复为准。任何"待定/未核"事项不得视为已满足平台要求。

---

## 一、应用合规总表

| 应用 | 包名 | 敏感权限 | 数据是否出设备 | 上架阻断项（摘要） | 文件链接 |
|---|---|---|---|---|---|
| **GazeDrop XR**<br>局域网文件与文字互传工具（PICO 头显 ↔ 电脑/同伴头显，配开源桌面配套 GazeDrop） | `dev.gazedrop.xr`（applicationId/namespace 一致，不命中平台保留前缀；已落地，须永久锁定） | PICO 运行时权限 `com.picovr.permission.SPATIAL_DATA`、`com.picovr.permission.EYE_TRACKING`（均仅在用户主动进入空间/眼动流程时动态申请，拒绝后回退名称列表选择）；普通权限 `INTERNET`、`ACCESS_NETWORK_STATE`、`CHANGE_WIFI_MULTICAST_STATE`（mDNS 发现）。**未声明** CAMERA/RECORD_AUDIO/存储/位置/通讯录/HAND_TRACKING | **不出公网、无开发者云端服务器**。文件与文字字节仅经局域网或 ADB/SSH 环回隧道发给用户配对核对过的自有同伴；mDNS 广播同伴卡片（标识/名称/私有地址）。注意：传输协议 v1 有配对认证与 SHA-256 完整性校验但**载荷明文**（政策已如实披露，仅限可信网络/隧道）；桌面端可选云 VLM 扫描路径不在头显 UI 可达 | ① Release 构建显式复用 debug 签名（`android/app/build.gradle.kts:37`），仓库无自有 keystore；② 中英隐私政策与用户协议未托管、主体/邮箱/日期占位未填；③ 缺 4–7 张 2560×1440 真机截图与视频，PXRC 真机性能/系统项未验收；④ 中国区"软件版权/备案/版号"字段必填口径待工单；⑤ `minSdk=32` 与上传矩阵（含 PICO 4/Neo3 需 29）冲突；应用内简中 UI 仅 app_name；`vibelab.yaml` 勾选 hand_tracking/mixed_reality 与实际实现不符 | [gazedrop.md](gazedrop.md)（667 行） |
| **HoloVoice XR**<br>实时语音字幕与翻译工具（端侧语音识别/声纹为主，可选局域网伴侣与云端服务） | `dev.holovoice.xr`（debug 变体 `dev.holovoice.xr.debug`；versionCode=1、versionName=0.1.0） | `android.permission.RECORD_AUDIO`（核心，点"开始字幕/注册声纹"时按需申请）、`CAMERA`（仅 Camera2 人脸检测元数据，帧即释放、不存像素、不识别身份，独立按钮触发）；PICO 运行时 `SPATIAL_DATA`、`EYE_TRACKING`、`HAND_TRACKING`（后者已声明但第一方无调用，建议删除）；`POST_NOTIFICATIONS`（已声明但从未运行时申请）、`FOREGROUND_SERVICE` + `FOREGROUND_SERVICE_MICROPHONE`；`INTERNET` 等。未申请存储/位置/电话/通讯录 | **默认不出设备**：Tier 1 端侧离线模式下音频在头显本地推理，无语音网络出口。可选路径：Tier 2 局域网 `holovoice-daemon`（默认 :9488，6 位配对码换 Bearer）；Tier 3 同局域网手机浏览器作麦克风；Tier 4 用户自配 API 密钥直连云端 OpenAI / Deepgram / 火山引擎豆包 / DeepL（TLS/WSS）。无开发者服务器、无账号体系、无广告/统计/崩溃 SDK | ① 无 release signingConfig、仓库无 keystore（产物为 unsigned）；② **五个 ONNX 语音模型不入库、不随包、无应用内下载，审核环境只能 ADB 推送，无法复现默认离线核心功能**（最可能导致功能审核拒审）；③ 隐私/用户协议未托管 + 主体占位 + 资质工单；④ 头显 `:9490` 局域网 WebSocket 接收端无令牌认证、云端密钥/配对令牌明文存 SharedPreferences、深链把 token 放 URI；⑤ 打包排除 META-INF LICENSE/NOTICE，缺开源许可署名；腾讯 HY 翻译模型许可排除 EU/UK/KR；⑥ 素材与真机 PXRC 未完成；权限最小化清理（删 2 个无调用网络权限、确认 HAND_TRACKING、补 POST_NOTIFICATIONS 申请） | [holovoice.md](holovoice.md)（599 行） |
| **Neon Coaster XR / 霓虹过山车 XR**<br>离线 VR/MR 过山车游戏（三条赛道，WebXR 游戏包经内置回环服务由 PICO 浏览器加载） | `dev.neoncoaster.xr`（versionCode=1、versionName=0.1.0；公开仓库 `github.com/Boulea7/neon-coaster-xr`） | PICO 运行时 `com.picovr.permission.SPATIAL_DATA`（空间窗口/容器元数据）、`HAND_TRACKING`（消费 WebXR 标准捏合射线/按键事件，不读 26 关节或生物特征）、`EYE_TRACKING`（Manifest 声明但代码从不读取，**建议移除**）；普通权限 `INTERNET`、`ACCESS_NETWORK_STATE`（无代码引用，建议删）；`<queries>` 声明 `com.picoxr.browser`/`com.pico.browser`。无 CAMERA/RECORD_AUDIO/存储/位置；APK 内无 `.so` | **否，运行时零外部网络连接**：游戏代码、模型、纹理、字体全部随包，无外部 URL；应用内置 HTTP 服务仅监听 `127.0.0.1`，游戏页只从回环加载；唯一跨应用动作是把回环 URL（含赛道/模式参数）交给设备上独立的 PICO 浏览器打开；无后端、无第三方数据收集 SDK | ① Release 构建类型显式指向 Android debug 证书且合并清单 `debuggable=true`；② 游戏类中国区资质口径未闭环（游戏版号申请主体须企业、自然人无法直接申请），建议 Global（IARC 即可）先行 + CN Vibe Lab（个人账号、平台云打包签名）创意验证；③ 中英隐私政策/用户协议未托管、运营主体与联系方式空缺；④ 需移除未用权限并完成真机 PXRC（游戏稳定 ≥72FPS、MR 安全 M2001–M2003、PICO Browser 跨进程访问回环稳定性）与全部素材；宽幅海报现有 2.96MB 需压到 ≤2MB；Space Pro 三层分层图标 + SDF 待制作 | [neon-coaster.md](neon-coaster.md)（842 行） |
| **NetSight MR**<br>混合现实局域网设备/摄像头视频/电脑状态看板（需配合用户自行运行的开源桥接 netdeck-bridge） | `dev.netsight.mr`（applicationId=namespace=`dev.netsight.mr`；GitHub `Boulea7/netsight-mr`；GitHub Release v0.2.0 APK 经核实同为 debug 证书签名） | 源码 Manifest 仅显式声明 `INTERNET`；合并入 `ACCESS_NETWORK_STATE`（Media3）；PICO 系统中介的 `HAND_TRACKING`/`EYE_TRACKING`（关节/gaze 仅存内存 StateFlow，拒绝后手柄可完整操作）；预计不需要 `SPATIAL_DATA`（锚点坐标以 JSON 自存私有 SharedPreferences，不用系统网格）；代码获取 MulticastLock 但未声明 `CHANGE_WIFI_MULTICAST_STATE`（待补声明或移除锁）。无 CAMERA/RECORD_AUDIO/存储/位置/通讯录/电话 | **不发开发者、无作者控制的云端端点**。头显数据仅发送到用户主动配对的桥接地址：默认 `adb reverse`/`ssh -R` 建立的 `127.0.0.1:9477` 隧道，或手动填写的局域网/HTTPS 地址（携带会话令牌与设备清单/锚点/动作）；bridge 再访问用户自有局域网设备（RTSP/ONVIF/HLS/MJPEG、Home Assistant/Matter/米家、LG/三星/Cast/AirPlay、SSH/ADB、屏幕采集）；手/眼原始数据与视频帧仅内存；"联动 GazeDrop"经 `gazedrop://` 隐式深链传递局域网地址 | ① 本地 release APK 与 GitHub Release APK 均为 debug 签名（`android/app/build.gradle.kts:37-39` 硬编码复用 debug signingConfig）；② 运营主体待定（公开仓库为 MIT、版权行为 "NetSight MR Contributors"、GitHub 用户 `Boulea7`），中英隐私 URL 与用户协议未托管，资质字段待工单并建议同步软著/备案；③ Space Pro 三层图标、海报、4–7 截图、视频与真机 PXRC 证据全缺；④ **审核员需要可复现的 bridge + 隧道 + 测试设备（RTSP/HASS 源）环境与审核备注**，否则核心功能不可体验，是最常见拒审点；⑤ `minSdk=32` 与设备矩阵待控制台核实；Vibe Lab 与正式 Store 同包名的签名链/应用记录关系需工单确认（建议测试渠道 + 自有 keystore 主线先行） | [netsight.md](netsight.md)（655 行） |
| **WordSpace 空间单词卡**<br>PICO 空间离线背单词（内置 ECDICT 词卡、SM-2 间隔复习、系统 TTS 发音、词表导入） | **目标包名 `io.github.boulea7.wordspace`（SPEC 既定，尚未落地）**；审计时点实际为 `com.example.spacepro`（PICO Spatial Compose 计数器模板，应用名仍为「空间练习 / Spatial practice」）。包名首次上传后不可变更 | **源 Manifest 零 `uses-permission`**；仅 AndroidX 自动生成的签名级 `dev...DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（系统自动授予、不弹窗）；不申请 EYE_TRACKING/HAND_TRACKING/SPATIAL_DATA（仅用 Compose 高层悬停/点击与系统捏合事件）；无 INTERNET/CAMERA/RECORD_AUDIO/存储权限 | **否，完全本地**。APK 不含网络权限，从系统层面无法建立网络连接；学习数据（SM-2 进度等，规划存 `filesDir/wordspace/wordspace.json` 原子写）与主动导入词表仅存应用私有目录；TTS 使用系统本地语音引擎、不录音；2,100 张 ECDICT 词卡为随包静态数据（MIT） | ① **产品尚未实现**：仓库仍是计数器 starter，WordSpace 词卡浏览/翻转、SM-2 复习、本地持久化、TTS、SAF 导入与 5 标签页均未写，`assets/decks/` 词卡无代码读取；距 2026-12-19 比赛提交约 15 天；② `com.example.spacepro` → `io.github.boulea7.wordspace` 包名/源码目录/应用名迁移未做；③ 无 release 签名配置与 keystore；④ `minSdk=35` 与上传矩阵冲突（含 PICO 4/Neo3 需 29；仅 PICO 4 Ultra 需 ≤34）；⑤ 全部商店素材未制作且依赖真机界面；⑥ 隐私托管/资质工单未闭环；PICO Spatial SDK 6.3.4 专有许可与计划公开的 Apache-2.0 仓库存在张力，ECDICT MIT 署名/NOTICE、模板图标与音频授权待清理 | [wordspace.md](wordspace.md)（739 行） |

### 总表读法

- **五个应用的共同 P0**：release 签名身份缺失或为 debug 证书；中英隐私政策/用户协议仅有草案、未托管且主体占位未填；中国区控制台资质字段（软件版权/应用备案/游戏版号/特殊行业资质/安全评估报告）的必填口径需 PICO 书面答复；合规素材与真机 PXRC 证据全部未完成。详见第四节通用步骤。
- **数据流向的共性**：五个应用均无开发者运营的云端接收端、均无广告/统计/崩溃上报 SDK。GazeDrop、HoloVoice（可选层级）、NetSight 的数据会离开头显，但接收方是用户自己的局域网设备/电脑或用户自配的第三方云服务；Neon Coaster 与 WordSpace 运行时不出设备。隐私政策草案已按各自真实数据流分别撰写，不得互相套用。
- **包名状态**：`dev.gazedrop.xr`、`dev.holovoice.xr`、`dev.neoncoaster.xr`、`dev.netsight.mr` 已在仓库落地且不命中黑名单；WordSpace 必须在首次提审前完成改名（首次上传后包名永久不可变）。

---

## 二、平台要求摘要（2026-12-04 现行；来源 URL 见 2.10）

> 以下为五个分册共同依据的 PICO 平台规则摘要；带 PXRC 编号的为功能检查清单强制/建议项。完整逐条核对表在各分册第 1 节。

### 2.1 分发通道全景

- **PICO Store 正式商店**分「中国大陆」与「非中国大陆」两个构建渠道，统一签名 `arm64-v8a` APK（或 Web App URL）；审核分应用信息、应用内容、应用功能（PXRC）三大块，审核时长 **5–7 个工作日**。
- 旧 **PICO Lab（抢先体验专区）已下线**，入口并入 Store 内 **Early Access（早期测试标签）**：提审时勾选"本次提交的版本为早期测试版本"；Early Access 帧率门槛 **60 FPS**（正式游戏 72 FPS）。
- **PICO Vibe Lab（创作者极速通道）仅中国大陆**：提交 GitHub 仓库地址 + 完整 40 位 Commit ID，平台云打包并统一签名，**不接受直接上传 APK**；Android Spatial / Unity 走自动打包审核 + 人工，UE/Godot/其他仅人工；官方称约 24 小时可见；表单需如实填写 AI IDE 与主要 AI 模型。
- **测试渠道（Alpha/Beta/Release Candidate）**：每渠道最多 **300** 名测试用户（未接受也占名额）；CN 账号填手机号、海外/企业填邮箱；CN 开发者只能邀请 CN 用户；加用户后在 Library 收推送。
- **PICO 企业商店**为 B2B 渠道：主要功能面向企业的应用上消费者商店会被拒或下架；企业商店首次发布只能选"审核通过后尽快发布"。
- **Web App / PWA 通道**免 APK，创建应用时类型选"Web 应用"，提交 URL 人工审核（PICO OS 6 内置 WebSpatial Runtime）。
- 侧载 / ADB / `pico-cli` / PDC 仅用于开发测试，无商店发现。
- 结论：PICO 没有独立的全球 "App Lab" 侧载商店；最接近 App Lab 的自助早期通道是 **Store Early Access 标签 + 300 人测试渠道**，中国区另有 **Vibe Lab**。

### 2.2 账号、主体、协议与收款

- 中国区（`developer-cn.picoxr.com`，手机号注册，主体海南创见未来科技有限公司）与全球区（`developer.picoxr.com`，邮箱注册，主体 Pico Immersive Pte. Ltd.）**物理分流、分别注册**，第一步选定区域后商店分区、结算与内容标准随之确定。
- 注册后必须**创建组织并完成主体资质认证**（约 1 个工作日）：中国区**个人凭身份证即可**，无需对公验证；企业需统一社会信用代码/营业执照 + 对公验证；学校等民办非企业按企业走；资质审核通过后开发者类型、国籍、姓名、企业全称、资质编号锁定不可改。
- 中国区**个人开发者自 2025 年 4 月起可全流程自助并分发付费内容**（个人付费时在线签付费应用分发协议）；企业发消费者商店须在"电子牵"签《PICO 开发者产品分发协议》，签署人姓名/身份证/手机号须同一人。
- 全球主协议为《Pico App Developer Terms》（2024-12-12 版，新加坡法、SIAC 仲裁）；公开文档未写固定分成比例，结算单逐单含 Sharing ratio。
- 收款：CN 个人填抖音 UID（抖音钱包已开通 + 实名银行卡），PICO 代扣个税；CN 企业对公 + CNAPS + 发票；海外银行电汇，跨境收入统一预提 10% 新加坡预提税，可凭 COR 申请协定税率。
- **付费应用必须开启 Entitlement Check（用户权限校验）**；应用内解锁必须走 PICO IAP，**不得**用许可证密钥/外部链接/二维码/短信等自有机制解锁（PXRC **P2001** 强制）；免费应用建议开启。
- [冲突未核] 中国区 IAP/DLC 口径：现行审核标准页（CN 与 Global 英文页）仍写"目前中国大陆地区暂时不支持 IAP、DLC 功能"，但 IAP Pack 文档与分发落地页宣传 IAP/订阅/DLC；提审前以控制台 Add-Ons 可选项或工单书面答复为准。本批五个应用首版均免费，暂不阻断。

### 2.3 安装包硬性技术要求

- **仅支持 64 位 `arm64-v8a`**（PXRC **R1002** 强制）；时间表：2025-07-01 起首次提交必须 64 位，**2025-10-20 起首次提交和更新都必须 64 位**。构建 `abiFilters` 仅 `arm64-v8a`；Vibe Lab 明确不支持多架构工程。
- **包名（applicationId）跨版本、跨渠道完全一致**，以打包字段为准而非文件名；禁止模板/厂商保留前缀：`com.epicgames.*`、`com.unity.*`、`com.UnityTechnologies.*`、`com.Unity-Technologies.*`、`com.DefaultCompany.*`、`com.test.*`、`com.vr.*`、`com.xr.*`。
- **versionCode 必须严格高于该应用在所有渠道已存在的版本号**；versionName 同步递增；更新必须填 Release Note。
- **签名证书永久一致**：所有更新用同一证书；因不可抗力换签名须联系 PICO 支持（Freshdesk 工单）。所有 release 版本必须数字签名；Unity 须在 Player > Publishing Settings 用 "Use Existing Keystore" 指定自建 keystore（默认临时 debug 证书不可用于提审）；keystore 建议有效期 ≥25 年、强密码、离线备份。建议显式启用 **v2 + v3** 签名（PICO 文档未点名签名方案，Android 官方建议 v1→v2→v3 全签；PICO OS 6 真机为 Android 16）。
- 上传后 PICO 对所有应用做**平台统一签名**；开启"应用加固"会解包→加固 `.so`→重打包并**变更应用签名**（加固后检测到非正版包会退出安装），加固开关一旦开启不可更改，已自行加固的应用必须关闭该开关。首版建议不加固；加固后是否影响 OIDC/Entitlement/社交等绑定签名指纹的服务待工单确认。
- **禁止 `android:sharedUserId`**（上架检查会提示数据泄露风险；Android 13 起 shared UID 已废弃）。
- **`targetSdkVersion >= 23`**（PXRC **R5002**）。上传表单 minSdk 设备矩阵：消费者商店勾选含 **PICO 4 或 PICO Neo3 → `minSdkVersion=29`**；仅选 **PICO 4 Ultra → `minSdkVersion <= 34`**；企业商店含 PICO 4E/Neo3 Pro/Neo3 Eye 同 29，仅 PICO 4 Ultra E 为 ≤34。上传页设备列表今日仍未列 PICO Space Pro，但 R1001 与图标规范明确要求支持 Space Pro 的应用满足分层图标，控制台选项以当日为准（待工单）。
- **Vibe Lab 云打包更严口径**：Android Spatial 工程 Gradle wrapper 8.13 / AGP 8.13.x / 云端 JDK 17（Java/Kotlin target ≤17）/ compileSdk 与 targetSdk 为 **35 或 36** / minSdk ≤35；NDK 推荐 `27.2.12479018`、CMake `3.22.1`；依赖仅可从公开 Maven（PICO Spatial SDK 走 `artifact.bytedance.com` Volcengine 仓库）；仅一个 Application module；只产 APK、不支持 AAB/Split；不得提交 `local.properties`、keystore、签名密码、token、部署私钥；根目录 release 构建须产出唯一一个 release APK。Unity 须 Unity 6（6000.x，6000.0 需 ≥6000.0.38f1）+ IL2CPP + 仅 arm64 + targetSdk 35/36 + 关闭 Custom Keystore + IL2CPP 本机预编译（`libil2cpp.so` 随工程提交、单文件 ≤100MB）。
- **16 KB 页对齐**：Vibe Lab 判据为 APK 内每个 `arm64-v8a` `.so` 的所有 ELF `PT_LOAD` 段对齐 **≥ `0x4000`（16384）**，并通过 `zipalign -c -P 16 -v 4`；内置策略 `warn`（现役 PICO 设备实测 PAGE_SIZE=4096，低于阈值仅警告不中止，且报告不得宣称"16KB 兼容"），`enforce` 下硬失败。修复：AGP ≥ 8.5.1 + NDK r28+ 默认对齐；NDK r27 及以下加 `-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384`；注意 GNU_RELRO 段尾也须落在 16KB 边界。Google Play 要求 targetSdk 35+ 的 64 位应用支持 16KB，**2027-02-01 起不支持的更新无法发布**；PICO Store PXRC 清单未列 16KB 项（是否强制未核），但本仓 `internal/system/preflight.go` 已把 `p_align < 0x4000` 作为发布闸门，建议所有 Store 包按此出包。
- **包体与资源（两处口径差异，按更严准备）**：上传入口 APK **≤ 3GB**；审核标准页写 APK ≤ 4GB、资源文件单个 ≤4GB 且数量 ≤10；上传弹窗另称仅 1 个 OBB（≤4GB），其余资源在"资源文件"区上传、文件总数 ≤30。实操按 **APK ≤3GB、资源分批**准备。Vibe Lab 不接受 APK 直传，源码单文件 GitHub 限制 100MB。
- **安全与内容红线**：不得含病毒木马/暗中监控/窃取数据/修改其他应用数据；不得调用非公开 API；第三方 SDK 不得含热修复/可执行代码加载；不得频繁静默联网；不得未经授权强制启动蓝牙/摄像头；**不得依赖 Firebase、Cloud Messaging、OneSignal 等其他厂商服务导致中断型逻辑**（PXRC **R9002** 强制）；中国区账号系统/配套手机 PC 端须在大陆境内可访问（R9001/R9004）；**中国商店游戏服务器必须架设在中国大陆、CN 用户数据不得与海外互通**（R10002 强制）；不得简单打包网站/套模板/内容聚合/罗列链接/广告推广，不得提交换皮相似应用，不得做应用商店/游戏中心类分发应用，不得强制捆绑下载其他应用。

### 2.4 权限与隐私

- **PXRC R5001（强制 √）**：按需要申请**最小**安卓权限，不得申请 PICO 头显不支持的权限；须检查 SDK manifest 合并声明；PICO 明确列举可申请权限为**存储空间、位置信息、麦克风、电话、通讯录、相机**；权限应在使用对应功能时弹窗（功能未使用前不得提前索权、不得频繁索权）；申请权限必须与实际功能相关。
- **PICO 专属运行时权限**（动态 `requestPermissions`，用户授权后才可读，且仅 Full Space）：`com.picovr.permission.EYE_TRACKING`（眼动）、`com.picovr.permission.HAND_TRACKING`（手部/手势，双手 26 关节）、`com.picovr.permission.SPATIAL_DATA`（空间网格/场景理解/锚点）。相机彩透原始帧用标准 `android.permission.CAMERA` + `XR_PICO_camera_image`/`PXR_CameraImage`，仅 PICO 4 Ultra（系统 5.15+）与 Project Swan/PICO OS 6 支持。
- **所有地区隐私通用底线**：上线必须提供隐私政策；链接始终可访问、与应用信息一致；**必须说明数据存储地点**；**隐私政策主体必须与应用运营主体一致**；政策展示在商店详情页。控制台"隐私政策"页签分两个 URL 字段：**中国大陆渠道填简体中文 URL，非中国大陆渠道填英文 URL**；"使用协议（用户协议）"URL 同样必填；政策 URL 由开发者自行创建托管。
- **中国大陆额外强制项**（《中国大陆应用内容准则·用户隐私与数据保护》）：必须有简体中文版隐私政策并在详情页展示；**2023-04-03 之后无中文隐私协议直接拒发中国商店**；法律依据须覆盖《个人信息保护法》《数据安全法》《网络安全法》《App 违法违规收集使用个人信息行为认定方法》《儿童个人信息网络保护规定》《移动互联网应用程序信息服务管理规定》；政策内容必须包括：①处理个人信息的目的/方式/范围；②**逐项说明敏感权限**（相机/麦克风/眼动/手追/空间数据/存储等）；③第三方数据共享与 **SDK 清单**；④用户查询/更正/删除/撤回授权途径；⑤个性化推荐单独说明并提供关闭途径；⑥账号注册的注销方法；⑦投诉举报申诉渠道；⑧处理敏感个人信息前取得**单独同意**。另要求：传输与存储加密或去标识化；OAID 仅用于广告/分析且不得与永久设备标识关联；**UGC（昵称/简介/评论/上传文本图片）必须接入内容检测识别服务**（可选用 PICO 免费服务或自建），缺失将拒发/下架；游戏类须接入账号实名认证 + 防沉迷；非儿童类应用名称/介绍/图标/元数据不得含"适合幼儿/儿童"等暗示。
- **非中国大陆（全球）最低要求**：政策易于访问并展示在详情页；清楚列明个人数据处理的范围、目的、方法、**数据存储位置**、用户行使数据主体权利的方式；政策实体与披露的开发者实体一致；依法取得合法依据与同意并提供免费、随时撤回方式；最小化；**"从 XR SDK 收集的数据不得用于营销、广告或用户画像"**；收集未成年人数据须遵守当地隐私法并披露。

### 2.5 图标、素材与文案规格（按控制台最严口径交付）

| 资产 | 数量 | 规格（交付口径） |
|---|---|---|
| 商店基础图标 | 1 | JPG/JPEG/PNG，**1024×1024**；控制台表单另要求 ≤2MB、1:1、最小宽度 380px、推荐 JPEG；不得用通用认知图形/误导点击元素/排名暗示/他人品牌 |
| Space Pro 分层图标（R1001 强制） | 2–3 层 | `icon_bg.png`（必传）：1024² PNG、≤4MB、推荐 Display P3；内容在方形内切圆内，**内切圆区域禁止任何透明/半透明像素**，避免纯黑背景。`icon_fg2.png`（必传）：同尺寸，主体在切圆内，**边缘清晰锐利，不得用半透明像素过渡、半透明阴影/倒影/高光**。`icon_fg3.png`（可选）同 fg2。系统在 Hover/注视时让各层沿 Z 轴浮起并自动生成高光阴影/视差，**禁止在分层图里手工画阴影/高光**；用 Android Studio PICO > Tools > **App Identity Configurator**（或 Unity/Unreal Icon Configurator）生成多层资源与自动 SDF；构图按官方 `mesh.svg` 三区网格 |
| 宽幅海报 | 1 | 16:9，**2560×1440**；审核页 ≤5MB，控制台表单 ≤2MB、最小宽 978px（按 ≤2MB 交付） |
| 方形海报 | 1 | 1:1，1024×1024；表单 ≤2MB、最小宽 978px |
| 详情截图 | **4–7 张** | 16:9，2560×1440，不同内容；表单 ≤2MB、最小宽 1680px（审核页单张 ≤5MB）；方向选对；必须真机画面 |
| 详情视频 | 最多 3 个 | MP4，1080p/1440p，单个 ≤100MB（Vibe Lab 放宽到 ≤500MB），16:9；封面 2560×1440 ≤5MB |

- 文案长度：应用名称 **≤50 字符**（不得通用/商标化/含"免费、XX 元"等价格诱导；平台查重，恶意占用可申诉 `pico-devcenter@bytedance.com`）；一句话简介 **≤60 字符**（Vibe Lab ≤80）；版本说明 ≤8000 字符且与实际更新一致；Vibe Lab 应用简介 ≤1000 字符（受限 Markdown）、内容标签 ≤10 个每个 ≤10 字符。
- 本地化：控制台支持 16 种语言（简中、繁中、德、俄、日、韩、法、荷、葡、波、乌克兰、西、泰、马来、越南、意）；**发布中国大陆、日本、韩国必须至少提供中/日/韩对应名称与素材**；CN 渠道填简中即可，非 CN 渠道名称须与当地语言一致或至少英语；**应用内支持语言须与商店元数据一致，否则审核不通过**。
- 素材视觉：主体居中突出、清晰避免虚化眩晕；图片上不得有浮于画面的 LOGO/水印/文字（节日特例除外）。

### 2.6 年龄分级

- **中国大陆**：开发者无需填问卷，提交后由 PICO 评定 **8+ / 12+ / 16+** 并显示在"应用分级"页。8+ 要求画面简约、玩法简单，**不得出现与陌生人一对一/一对多的自由交流互动**（含文字/语音/图片）；12+ 对应一定操作/判断难度；16+ 对应写实对抗、恋爱婚恋系统、恐怖氛围等。
- **非中国大陆（含全球）**：所有游戏和应用**必须走 IARC 国际年龄评级联盟问卷（完全免费）**：控制台"应用分级"页填联系邮箱 → 有证书填证书 ID 校验，无证书点"立即申请"填问卷 → IARC 摘要页提交 → 回平台查看；内容更新影响分级须重填；澳大利亚等部分司法辖区可能要求额外分级，由开发者自行取得；虚假回答可致移除/封停。

### 2.7 中国区资质、备案与运营

- PICO 公开内容准则对"应用资质"仅作原则要求：应用应按相关政策法规办理对应资质证书并获审批后方可运营，并按平台要求提供资质证明。现行控制台提审表单"模块 6：政策合规"确实包含字段：**隐私政策链接、软件版权、应用备案、游戏版号、IARC 内容分级、特殊行业资质、应用安全评估报告**（字段存在已核；各字段是否必填/适用类目公开文档未说明 → 工单）。PICO 平台自身持有的 ICP 备案（琼ICP备2022001280号）、增值电信许可、网络文化经营许可证是平台资质，不等于开发者资质。
- **App/ICP 备案**：工信部 2023-08《关于开展移动互联网应用程序备案工作的通知》要求从事互联网信息服务的 App 完成备案（通过分发平台/接入服务商办理），未备案不得从事相关服务；若应用自带网站/后端域名在大陆提供服务，隐私政策链接域名应完成备案。
- **软件著作权（软著）**：中国版权保护中心（`register.ccopyright.com.cn`）登记，是游戏版号与多数应用市场资质材料的基础；PICO 表单有"软件版权"字段；PICO 是否强制上传未核。
- **游戏版号**：按现行监管，申请主体须为企业，运营单位需持《网络文化经营许可证》或 ICP/EDI 等，并与持《网络出版服务许可证》的出版单位合作；**自然人/个体工商户无法直接申请**；行业服务商口径流程约 6–10 个月；审批结果在国家新闻出版署官网查询。
- 运营红线：游戏须实名 + 防沉迷并限制未成年人消费；抽奖/随机抽取须公示概率、保底与金额，不得设计现金奖励；**游戏不得含广告**（与 PICO 书面另行约定除外），非游戏广告须标"广告"并有真实有效的跳过/关闭；内容红线含国旗/地图完整性、政治敏感、赌博、血腥恐怖、色情、封建迷信等。
- 投诉渠道：头显内"设置-通用-问题反馈-投诉举报"、`service@picoxr.com`、客服 400-1006-822（09:00–21:00）。

### 2.8 审核节奏、发布窗口与常见拒审点

- 十步流程：注册 → 组织 + 资质（约 1 工作日）→ 创建应用（名称查重，可选 Web 应用）→ 收款信息（收费必需）→ 签协议 → 上传版本到渠道 → 测试渠道加测试用户（可选）→ 编辑七类应用信息 → 提交审核 → 按月结算。
- 审核 **5–7 个工作日**，工单 1–3 工作日响应；每版本都做功能审核并出具审核报告；须等该版本审核通过才能创建新正式版本；**频繁撤回降低审核优先级**。
- 发布窗口：PICO 商店**每周四（UTC+8）**批量标准发布；发布类型二选一（审核通过后尽快发布 / 定期发布）；**中国大陆消费者商店首次发布只能选某个周四 10:00（UTC+8）**；企业商店首次只能尽快发布。
- 测试账号：需登录/资产的应用须提供**空白账号 1 个**（已完成成年人实名认证、未创建角色）+ **高级账号 1 个**（道具代币充足）；审核备注写清特殊设置与主要测试案例；审核附件尽量提供全量文案与美术资源。本批五个应用均无账号体系，但 HoloVoice/NetSight/GazeDrop 依赖伴侣/bridge/模型，须在审核备注给出可复现拓扑。
- 定价：价格由开发者设定但须 PICO 审核（通常 1–3 工作日），须与其他平台同区价格相当或符合合同；CN 改价须上架满 **60 个自然日**、提前 **30 个自然日**告知用户、通常**每 6 个月一次**；折扣不能自助设置，须联系开发者关系团队；CN 折扣区间原价 10%–90%、两次折扣间隔 ≥28 天、单次 1–14 天。
- 官方列明常见拒审点：素材规格/方向/语言不符、图标违规、截图 <4 张、隐私链接不可访问/缺中文/未写存储地点/主体不一致、缺分级、权限越界或未用先弹、崩溃卡死、性能不达标、热修复 SDK、低质套壳、客群错配（企业向应用走消费者商店）。

### 2.9 需 PICO 书面确认的未决项（统一工单清单）

1. 控制台"软件版权/应用备案/游戏版号/特殊行业资质/应用安全评估报告"各字段对**个人开发者、免费、工具类/开源应用**的必填条件与适用类目（Neon Coaster 作为单机游戏是否触发版号）。
2. PICO Store 上传校验是否强制 APK Signature Scheme v2/v3、是否强制 16KB 对齐（建议主动满足 Android 16 基线）。
3. 中国区 IAP/DLC/订阅对个人与游戏类目的当前开放范围。
4. 开启平台加固/平台重签名后，开发者自有签名指纹相关服务（OIDC、Entitlement、社交、第三方 SDK 签名校验）的影响。
5. PICO Space Pro 在控制台设备选项与 minSdk 矩阵中的正式条目。
6. Vibe Lab（平台云打包签名）与正式 Store（自有 keystore + 平台签名）是否同一应用记录、包名/versionCode/签名链如何衔接。
7. 结算最低付款门槛、CN 个人个税税率明细；Early Access 是否支持付费/IAP 的当前控制台实际能力。

工单渠道：控制台「我的工单」、`https://picodevsupport.freshdesk.com`、邮件 `pico-devcenter@bytedance.com`。建议五个应用合并同类问题一次提问，书面答复归档到本目录并回写各分册。

### 2.10 主要来源 URL（均于 2026-12-04 实际抓取/检索）

PICO 官方文档（中国区）：

- 应用分发概览：https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/
- 注册开发者帐号：https://developer-cn.picoxr.com/document/distribute/create-a-developer-account/
- 管理组织：https://developer-cn.picoxr.com/document/distribute/create-organization/
- 签署分发协议：https://developer-cn.picoxr.com/document/distribute/sign-the-pico-developer-product-distribution-agreement/
- 发布正式应用（流程/Early Access/周四发布/测试账号）：https://developer-cn.picoxr.com/document/distribute/formal-app/
- 上传版本（3GB、64 位时间表、包名黑名单、minSdk 矩阵、加固、OBB）：https://developer-cn.picoxr.com/document/distribute/upload-a-build/
- 关于应用签名：https://developer-cn.picoxr.com/document/distribute/sign-your-app/
- 应用信息审核标准（素材/文案/隐私/分级/包体/定价）：https://developer-cn.picoxr.com/document/distribute/app-information-review/
- 编辑应用信息（表单 ≤2MB 口径、16 语言、IARC、隐私 URL 分区域）：https://developer-cn.picoxr.com/document/distribute/edit-app-information/
- PXRC 功能要求清单（R/H/M/A/S/P 编号）：https://developer-cn.picoxr.com/document/distribute/functional-requirement-checklist-for-official-apps/
- PXRC 指南汇总：https://developer-cn.picoxr.com/document/distribute/app-review-overview/
- 中国大陆内容准则（隐私清单/未成年人/资质/UGC）：https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/
- 非中国大陆内容准则（全球隐私最低要求）：https://developer-cn.picoxr.com/document/distribute/content-review-for-non-mainland-china/
- 使用测试渠道（300 用户/区域隔离）：https://developer-cn.picoxr.com/document/distribute/use-the-testing-channel/
- 渠道类型：https://developer-cn.picoxr.com/document/distribute/channel-types/
- Vibe Lab 发布指南：https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/
- Vibe Lab 提交与开发要求（AGP/SDK/NDK、16KB 策略、签名、Unity）：https://developer-cn.picoxr.com/document/distribute/pico-vibelab-requirements/
- 应用图标与分层设计（三层图标规格 + mesh.svg）：https://developer-cn.picoxr.com/document/spatial-design/app-icon/
- App Identity Configurator（分层图标/SDF）：https://developer-cn.picoxr.com/document/spatial-toolkit/manage-app-icon/
- 眼动追踪权限：https://developer-cn.picoxr.com/document/spatial-sdk/eye-tracking/
- 手部追踪权限：https://developer-cn.picoxr.com/document/spatial-sdk/hand-tracking/
- 空间网格/SPATIAL_DATA：https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/
- 安全防护（三种安全模式）：https://developer-cn.picoxr.com/document/spatial-design/security-protection/
- IAP 简介：https://developer-cn.picoxr.com/document/platform_service/iap-intro/
- 分发落地页：https://developer-cn.picoxr.com/distribute/

PICO 官方文档（全球/英文）：

- Create a developer account：https://developer.picoxr.com/document/distribute/create-a-developer-account/
- App Information Review (EN)：https://developer.picoxr.com/document/distribute/app-information-review/
- Upload a build (EN)：https://developer.picoxr.com/document/distribute/upload-a-build/
- Sign your app (EN)：https://developer.picoxr.com/document/distribute/sign-your-app/
- About app hardening：https://developer.picoxr.com/document/distribute/about-app-hardening/
- App icon and layered design (EN)：https://developer.picoxr.com/document/spatial-design/app-icon/
- Camera image data management（CAMERA + XR_PICO_camera_image 设备要求）：https://developer.picoxr.com/document/unity/camera-image-data-management/
- Complete payment information：https://developer.picoxr.com/document/distribute/complete-payment-information/
- Automatic settlement and payment：https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/
- Pico App Developer Terms：https://developer.picoxr.com/terms/
- Self-Publishing and Paid Distribution 博客：https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/
- heyVR.io 首个 Web App 上架博客：https://developer.picoxr.com/zh/blog/oru5hv2u/

监管与 Android 平台基线：

- 工信部《关于开展移动互联网应用程序备案工作的通知》：https://www.miit.gov.cn/jgsj/xgj/wjfb/art/2023/art_dd783a581c9644a4aee10afa582811db.html
- 中国政府网版本：https://www.gov.cn/zhengce/zhengceku/202308/content_6897341.htm
- 官方解读：https://www.gov.cn/zhengce/202308/content_6897437.htm
- 国家新闻出版署游戏审批结果查询：https://www.nppa.gov.cn/bsfw/jggs/yxspjg/
- NPPA 出版国产网络游戏作品审批事项：https://www.nppa.gov.cn/bsfw/xksx/cbfxl/wlcbfwspsx/202210/t20221013_600725.html
- 中国版权保护中心（软著登记）：https://register.ccopyright.com.cn/
- Android 16 KB page sizes：https://developer.android.com/guide/practices/page-sizes
- Android APK 签名方案（v1/v2/v3）：https://source.android.com/docs/security/features/apksigning
- Android app signing（apksigner/keystore 建议）：https://developer.android.com/tools/publishing/app-signing
- Early Access 替代 PICO Lab 的媒体佐证（映维网 2024-11）：https://view.inews.qq.com/k/20241127A0432E00?no-redirect=1

本地依据（只读）：

- `../research/claude-sweep/pico-dev-account.md`（账号/主体/资质既有调研）
- `../research/claude-sweep/monetization.md`（结算/分成/收款）
- `../research/claude-sweep/pico-official-dev.md`（SDK 权限矩阵与真机探针）
- `../research/claude-sweep/` 下其余 sweep（`pico-store-clones.md`、`reddit-pico.md` 等）
- `../DISTRIBUTION_AND_STORE.md`（分发通道本地调研）
- `../../internal/system/preflight.go`（仓库已实现的 R1001 图标不透明像素与 16KB ELF 对齐预检）
- 各应用仓库只读审计证据路径见对应分册文末「附：关键本地证据路径」。

---

## 三、通用上架步骤（五个应用共用，按顺序执行）

### 步骤 1｜注册双区账号、完成组织与实名（最先做，约 1 个工作日）

1. 分别在 `developer-cn.picoxr.com`（手机号）与 `developer.picoxr.com`（邮箱）注册；注册第一步即选定区域，**不要用同一账号混区**。
2. 登录后创建组织并提交资质认证：
   - **个人主体（本批五个应用的建议起点）**：中国区凭本人身份证完成个人组织认证，无需对公账户；2025-04 起个人可全流程自助，免费应用与付费内容均可（付费时在线签付费应用分发协议，CN 收款填抖音 UID）。全球区按个人开发者流程注册并接受《Pico App Developer Terms》。
   - **企业主体（按需）**：营业执照 + 统一社会信用代码 + 对公验证；企业发消费者商店须在"电子牵"签《PICO 开发者产品分发协议》（签署人姓名/身份证/手机号同一人）；可对公收款、开发票、申请游戏版号与特殊资质、上企业商店。
3. **先完成组织认证、再定稿隐私政策主体名称**：认证通过后开发者类型/国籍/姓名/企业全称/资质编号锁定，隐私政策与用户协议中的 `<operator-entity>` 必须与认证主体逐字一致。
4. 主体决策建议：五个应用均以**个人主体**推进 Global Store（IARC）与中国区个人通道（Store 或 Vibe Lab）；仅当 Neon Coaster 中国区正式 Store 被工单/审核要求游戏版号时，再评估设立企业主体 + 软著 + 出版单位合作，短期用 Global + Vibe Lab 覆盖。

### 步骤 2｜协议、收款与商业化开关

- 免费首版：无需填写收款信息，但建议在控制台开启 Entitlement Check；确认已接受对应区域开发者协议与 PICO Spatial SDK License Terms（五个应用均依赖 PICO Spatial SDK 6.3.4 专有组件，经官方 Maven 依赖、不随仓库提交 AAR 的做法正确）。
- 若后续付费：CN 个人准备抖音钱包（实名银行卡 + 抖音 UID）；Global 准备银行电汇信息并了解 10% 预提税与 COR 协定税率；付费功能必须走 PICO IAP + Entitlement（P2001），禁止任何自有密钥/外链/二维码解锁；CN IAP 开放口径先工单确认。

### 步骤 3｜工单先行，闭环关键未决项（与步骤 1 并行）

- 按第 2.9 节清单合并提交工单（控制台工单 / Freshdesk / `pico-devcenter@bytedance.com`），重点是：资质字段对个人免费工具的必填口径、Space Pro 设备/minSdk 条目、Vibe Lab 与 Store 签名链、v2/v3 与 16KB 是否强制、加固影响。
- 工单书面答复归档到 `docs/compliance/`（可在本 README 追加"工单答复记录"小节），并据此更新各分册的"待定"项；**不要凭论坛/媒体口径替代书面答复**。

### 步骤 4｜生成永久 Release Keystore 并改造签名（五个应用共同 P0）

现状：GazeDrop、HoloVoice（无 signingConfig）、Neon Coaster、NetSight 的 release 产物均由本机 Android Debug 证书签名（指纹 SHA-256 `98:b0:04:5e:58:36:87:0d:63:01:11:a2:90:63:2e:a4:ac:45:b9:b1:94:1e:27:e5:61:d8:69:8a:70:18:06:b5`），WordSpace 尚无 release 构建。Debug 签名包不得提审，且证书一旦用于提审即须永久一致。

1. 在**仓库外**生成 keystore（路径与密码替换为实际值；有效期取 10950 天 ≈ 30 年，满足 ≥25 年建议）：

```bash
keytool -genkeypair -v \
  -keystore /Users/<your-username>/secrets/<app>-release.jks \
  -alias <app>-release -keyalg RSA -keysize 2048 -validity 10950
```

2. 强密码并**立即离线备份** keystore 文件与两个密码（密码管理器 + 加密离线副本）；keystore 丢失将无法提交同一应用更新，换签名须 PICO 工单。
3. 仓库内创建不入库的 `keystore.properties`：

```properties
storeFile=/Users/<your-username>/secrets/<app>-release.jks
storePassword=<strong-password>
keyAlias=<app>-release
keyPassword=<strong-password>
```

4. 在 `android/app/build.gradle.kts` 的 `buildTypes.release` 读取该文件配置 `signingConfig`，**删除 `signingConfigs.getByName("debug")` 复用**；并在 `.gitignore` 增加 `*.jks`、`*.keystore`、`keystore.properties`（GazeDrop/NetSight 等分册已指出该文件当前未被忽略）。
5. 出包后显式校验 v2/v3 与证书指纹：

```bash
apksigner sign --ks /Users/<your-username>/secrets/<app>-release.jks \
  --v2-signing-enabled true --v3-signing-enabled true app-release.apk
apksigner verify --verbose --print-certs app-release.apk
# 期望：Verified using v2/v3 scheme: true；Signer #1 certificate SHA-256 为新 release 证书，不是 debug 指纹
```

6. 同一包名在 CN/Global 两渠道、所有版本共用同一证书与 versionCode 序列；首版不开启平台加固。若走 Vibe Lab：仓库**不得**包含 keystore/密码，构建脚本在 keystore 缺失时仍须构建成功（平台统一签名）；Vibe 与 Store 的签名链衔接以步骤 3 工单答复为准，在确认前建议先走测试渠道 + 正式 Store 自有 keystore 主线。

各分册第 6 节有按应用的完整 Gradle 片段、构建命令与校验脚本。

### 步骤 5｜按平台基线出包并做技术自检

1. **ABI**：`abiFilters` 仅 `arm64-v8a`；用 `aapt2 dump badging` 确认 `native-code: 'arm64-v8a'`，无 32 位。
2. **SDK 等级**：`targetSdk` 按 35/36 口径（Vibe Lab 硬要求；Store R5002 底线 23）；**minSdk 决策**：首版要覆盖 PICO 4/Neo3 设 **29**（GazeDrop、NetSight 当前 32 需下调并回归 Spatial SDK 6.3.4 与 security-crypto；WordSpace 当前 35 必须调整）；若仅面向 PICO 4 Ultra/Space Pro 可 ≤34，并以控制台设备选项/工单确认为准。
3. **包名**：四个已落地包名保持不变；WordSpace 先完成 `com.example.spacepro` → `io.github.boulea7.wordspace` 的 Gradle `namespace`/`applicationId`、Kotlin 源码目录、Manifest、自动权限名、SharedPreferences 路径引用全量迁移，出包用 `aapt2` 复核后再提审。
4. **16KB 对齐**：

```bash
# 每个 arm64 .so 的 LOAD 段 Align 必须 >= 0x4000（0x10000 等更大值合法），GNU_RELRO 段尾也须在 16KB 边界
llvm-readelf -Wl app/src/main/jniLibs/arm64-v8a/*.so | grep -E 'LOAD|RELRO'
# ZIP 16KB 对齐校验（对齐须在 apksigner 之前完成 zipalign）
zipalign -c -P 16 -v 4 app-release.apk
```

不达标时升级 AGP ≥ 8.5.1 + NDK r28+，或对 NDK r27 及以下加 `-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384`。
5. **版本号**：versionCode 从 1 起严格单调递增（跨渠道共用序列），versionName 同步；更新必填 Release Note。
6. **Manifest 终检**：无 `android:sharedUserId`；权限按各分册第 2 节完成最小化清理（删除无调用声明、补齐缺失的运行时申请）；`release` 包 `debuggable=false`；APK ≤3GB。
7. 可复用本仓 `internal/system/preflight.go` 的预检规则（图标不透明像素、16KB ELF 对齐）纳入出包前检查。

### 步骤 6｜定稿并托管隐私政策与用户协议（含托管位置建议）

1. 以各分册第 3 节中英全文为底稿，替换 `<operator-entity>`（与组织认证主体逐字一致）、`<contact-email>`（长期可收信邮箱）、`<effective-date>`（实际上线日）；按最终实现核对事实表述——例如 HoloVoice 凭据加密修复前不得写"加密存储"，GazeDrop 明文局域网传输的信任模型必须保留披露。
2. **托管位置建议（推荐组合）**：
   - **首选 GitHub Pages（零成本、HTTPS、与代码同仓版本化）**：在各应用自己的公开仓库（或统一合规仓库）新建 `docs/privacy/zh-CN.html` 与 `docs/privacy/en.html`（或单页中英分区），仓库 Settings → Pages 选择 `main` 分支 `/docs` 部署，得到形如 `https://boulea7.github.io/<repo>/privacy/zh-CN/` 与 `.../en/` 的稳定 URL；同时放 `terms/` 用户协议页。
   - **中国大陆可访问性加固**：`*.github.io` 在大陆网络的访问稳定性不保证，而 CN 渠道要求链接始终可访问。建议把同一静态页同步部署到 **Cloudflare Pages**（或 Vercel/Netlify）并绑定自定义域名；或使用国内静态托管/对象存储 + CDN。若使用大陆注册域名与大陆服务器/CDN，域名须先完成 ICP 备案（见步骤 7）。
   - 政策页应为无登录墙、移动端可读、字号正常的静态 HTML；政策更新时更新同 URL、更新生效日期，并在应用内以弹窗等显著方式提醒。
3. 提审前分别用**大陆手机网络与海外网络**实测两个 URL 返回 200、内容完整；控制台"隐私政策"页签：**中国大陆渠道填中文 URL，非中国大陆渠道填英文 URL**；"使用协议（用户协议）"URL 两个渠道均必填。
4. 隐私政策中列明的第三方 SDK/开源许可清单须与 APK 实际打包一致，并履行署名义务（HoloVoice/NetSight/WordSpace 分册均指出当前 APK 缺 LICENSE/NOTICE 或应用内许可页，需在提审前补齐）。

### 步骤 7｜软著 / App 备案 / 版号判断与办理

| 事项 | 是否需要 / 适用判断 | 办理要点与时机 |
|---|---|---|
| **软件著作权（软著）** | 五个应用均建议尽早申请；PICO 控制台有"软件版权"字段，虽是否强制上传未核，但软著是应用市场常见基础材料，个人可登记 | 中国版权保护中心 `register.ccopyright.com.cn`；准备源代码（通常前后连续各 30 页）、软件说明书、个人身份证明；周期以登记中心当日口径为准；Neon Coaster 作为游戏优先办理 |
| **App / ICP 备案** | 仅当应用自带网站/后端或隐私政策托管域名使用大陆服务器/大陆域名并在大陆提供互联网信息服务时需要；若政策仅托管在 GitHub Pages/Cloudflare 等境外服务且无大陆服务器/域名，通常不触发 ICP 备案，但必须保证 CN 可访问（步骤 6） | 按工信部 2023-08 通知通过分发平台或接入服务商办理 App 备案；备案主体与 `<operator-entity>` 一致；PICO 平台自身备案不替代开发者备案 |
| **游戏版号** | 仅国产网络游戏运营（联网/付费/运营活动）需要，申请主体须为企业并与持《网络出版服务许可证》的出版单位合作；自然人/个体无法申请。本批仅 **Neon Coaster** 属游戏，且为单机离线、无账号/内购/公开 UGC，是否被 PICO CN 正式 Store 要求以工单书面答复为准 | 若被要求：短期走 Global Store（IARC）+ CN Vibe Lab/Early Access 验证；中长期设企业主体、办软著与网文/ICP 资质、联系出版方或 PICO BD；行业周期约 6–10 个月 |
| **特殊行业资质 / 安全评估** | 工具类应用一般不涉及；若后续加入 UGC 公开内容、社交、金融、医疗等功能再评估 | 控制台对应字段按工单答复与实际类目准备；UGC 内容检测能力（可用 PICO 免费服务）在含公开 UGC 时为拒发红线 |
| **未成年人保护** | Neon Coaster 若以游戏上架中国商店，须落实实名 + 防沉迷（若 PICO 平台统一提供账号体系则按平台要求接入并在备注说明）；其余四个工具类应用均声明不面向不满 14 周岁儿童、无社交/UGC | 隐私政策含儿童条款；非儿童类应用元数据不得出现"适合儿童/幼儿"字样 |

### 步骤 8｜制作商店素材并完成真机 PXRC 自检（留证据）

1. 按各分册第 5 节资产表制作：1024² 图标（目标含 Space Pro 必须备 `icon_bg/icon_fg2/icon_fg3` 三层 PNG 并用 App Identity Configurator 生成 SDF）、16:9 与 1:1 海报（2560×1440/1024²，统一压到 ≤2MB）、4–7 张 2560×1440 截图（≤2MB、最小宽 1680px）、≤3 个 MP4（1080p/1440p、≤100MB）。
2. 所有 VR/MR 截图与视频必须在真实 PICO Space Pro / PICO 4 Ultra（或目标设备）上录制，不得用设计稿或模拟器画面冒充；录制前脱敏内网 IP、令牌、配对码、真实设备名与个人信息。
3. 真机按 PXRC 留档：帧率（游戏/交互稳定 ≥72 FPS；媒体类 ≥60；Early Access ≥60；取 45 分钟或核心流程短者）；满电连续运行 Neo3/PICO 4 系列 45 分钟、**PICO Space Pro 60 分钟**不触发低电/过热警告；连续 45 分钟无崩溃/卡死/花屏/无响应；冷启动 5 秒内出 VR/Loading、10 秒内进主菜单；Home 键暂停保进度、摘头显继续下载、截屏录屏不阻断、双击右侧面板快速透视、长按 Home 重置视角、菜单键呼出应用菜单；按实际特性对照手势 H1001–H1005、MR M1001–M1006、MR 安全 M2001–M2003、Avatar A1001–A1007、体感 S1001–S1009。
4. **审核可达性专项**：HoloVoice 必须先落地模型分发（随包或首启下载）并在干净安装真机验证"开箱即字幕"；NetSight 准备 netdeck-bridge、`adb reverse`/SSH 隧道、配对码与测试 RTSP/HASS 源的完整演示环境；GazeDrop 准备双头显或头显+`gazedropd` 两种拓扑与核对码说明；以上均写入审核备注。

### 步骤 9｜分级、本地化与文案定稿

- Global 渠道提交前完成 **IARC 问卷**（免费），如实填写；CN 渠道等待 PICO 评定 8+/12+/16+，按评定意见调整。
- 语言策略建议首发 **CN 简中 + Global 英语**：CN 渠道需完整简中 UI 与中文素材（GazeDrop 当前 UI 硬编码英文需补 `values-zh-rCN` 核心文案；Neon Coaster 已有中英界面需核对无缺字；HoloVoice 核对简中完整性）；若首发日本/韩国则必须备日/韩资产，否则延后。
- 商店文案以各分册第 4 节草案为基础，字数已按平台限制机检（名称 ≤50、一句话 ≤60、详细描述 ≤500）；**文案只描述最终构建中真实存在的功能**——WordSpace 在核心闭环实现前不得按完整 SPEC 文案提审。

### 步骤 10｜提交、测试渠道与发布窗口

1. 控制台创建应用并做名称查重（`GazeDrop XR`、`HoloVoice XR`、`Neon Coaster XR`/`霓虹过山车 XR`、`NetSight MR`、`WordSpace 空间单词卡`；重名且确为自有品牌可申诉 `pico-devcenter@bytedance.com`）。
2. 填写七类应用信息（基本信息、图片视频、隐私政策、应用分级、价格等），上传签名 APK 与素材，填 CN/EN 隐私 URL 与用户协议 URL；Global 走 IARC，CN 等 PICO 分级。
3. 提审前先建**测试渠道**加内部测试用户（每渠道 ≤300；CN 仅邀 CN 用户）做真机回归。
4. 提交正式审核并预留 **5–7 个工作日**；被拒后按审核报告逐项修复，避免频繁撤回。
5. CN 消费者商店首次发布预约某个**周四 10:00（UTC+8）**或选"审核通过后尽快发布"；发布后核对商店各语言素材与包内图标一致、系统各处至多一个图标。
6. **通道组合建议**：主线为 CN + Global 正式 Store（自有永久 keystore）；中国区创意验证或比赛节点（WordSpace 2026-12-19）可并行 **Vibe Lab**（仅 CN、GitHub 仓库 + 完整 40 位 Commit、平台签名、如实填写 AI IDE/模型、一个仓库一个应用）或先用测试渠道收集反馈；Store 审核周期与周四窗口须倒排，WordSpace 若核心闭环无法在窗口前完成，优先 Vibe Lab/测试渠道。

---

## 四、目录文件与维护说明

| 文件 | 应用 | 审计仓库（只读） | 分册重点 |
|---|---|---|---|
| [gazedrop.md](gazedrop.md) | GazeDrop XR（`dev.gazedrop.xr`） | `/Users/ln/Developer/Personal/gazedrop-xr`（HEAD `2693df6`） | 局域网互传同意流程、明文协议信任披露、minSdk/简中 UI/特性勾选整改 |
| [holovoice.md](holovoice.md) | HoloVoice XR（`dev.holovoice.xr`） | `/Users/ln/Developer/Personal/holovoice-xr` | 四级计算路径与云端端点清单、模型分发 P0、局域网接收端安全、许可署名 |
| [neon-coaster.md](neon-coaster.md) | Neon Coaster XR / 霓虹过山车 XR（`dev.neoncoaster.xr`） | `/Users/ln/Developer/Personal/neon-coaster-xr`（`a82d811`） | 零网络离线游戏、WebXR/PICO Browser 回环、游戏版号路径、72FPS/MR 验收 |
| [netsight.md](netsight.md) | NetSight MR（`dev.netsight.mr`） | `/Users/ln/Developer/Personal/netsight-mr`（`c0b3339`） | bridge/隧道数据流、审核演示环境、主体与签名链决策、局域网安全加固 |
| [wordspace.md](wordspace.md) | WordSpace 空间单词卡（目标 `io.github.boulea7.wordspace`） | `/Users/ln/Developer/Personal/wordspace-xr` | 产品未实现与改名迁移、零权限本地应用、12-19 比赛倒排、SDK/词库许可 |

维护约定：

- 本 README 仅为索引与通用流程；**应用级事实、逐条核对表、隐私政策全文、文案与命令以各分册为准**。
- 工单答复、keystore 指纹、托管 URL、主体名称、真机验收记录产生后，应回写对应分册并更新本总表的阻断项状态；新增应用时在第一节总表与第四节文件表各加一行。
- 本目录所有材料均为草案，**截至 2026-12-04 未在 PICO 控制台创建/提交任何应用，未提交工单，未上传任何 APK 或素材**。
