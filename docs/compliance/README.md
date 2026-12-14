# PICO 上架合规索引 / Store Compliance Index

> 任务 T34（分区 E）：把泳道合规包（`docs/compliance/` 总览与 5 份逐应用工作底稿，2026-12-04 快照）去重脱敏后归并为主干索引。本文是**公开的合规要点与状态索引**，不是法律意见，也不代表已向 PICO 或任何平台提交材料。
> 平台规则摘要核对时点为 2026-12-04（当日抓取 PICO 开发者文档）；提审前以控制台现行规则与 PICO 书面答复为准。逐应用的七节工作底稿（核对表、权限说明、中英隐私草案、商店文案、素材清单、签名打包步骤、风险待办）仍在泳道分支 `claude/takeover-board` 的 `docs/compliance/*.md`，含 `<operator-entity>`/`<contact-email>`/`<effective-date>` 占位；T29 隐私政策正式稿阻塞于用户提供发行主体/隐私邮箱/生效日/适龄渠道（迭代事项 U4），定稿后由 E 区迁入 `docs/store/` 或本目录。

## 1. 分发通道与平台硬要求（摘要）

| 主题 | 现行口径（2026-12-04 核对） | 仓内对应文档 |
| --- | --- | --- |
| 商店分区 | 中国大陆区（`developer-cn.picoxr.com`，手机号注册，主体为 PICO 中国运营实体）与全球区（`developer.picoxr.com`，邮箱注册，Pico Immersive Pte. Ltd.）物理分流、分别注册；分区决定商店、结算与内容标准 | [`DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)、[`CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) |
| 通道 | 正式 PICO Store（CN/Global，审核约 5–7 个工作日，含应用信息/内容/功能 PXRC 三块）；旧 PICO Lab 已并入 Store 的 **Early Access** 早期测试标签（帧率门槛 60 FPS，正式游戏 72 FPS）；中国区 **Vibe Lab** 创作者极速通道仅 CN，提交 GitHub 仓库 + 完整 40 位 Commit，平台云打包统一签名，不接受直接 APK；测试渠道每渠道最多 300 人；企业商店为 B2B；Web App/PWA 免 APK 走 URL 人工审核 | [`DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md) |
| 账号与主体 | CN 个人凭身份证可认证并可全流程自助分发付费内容（2025-04 起）；企业需统一社会信用代码/营业执照 + 对公验证；组织资质锁定不可改。付费应用必须开启 Entitlement Check 且内购走 PICO IAP（PXRC P2001），不得用密钥/外链/二维码解锁 | [`CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) |
| 包体架构 | 仅 `arm64-v8a`（R1002 强制；2025-10-20 起首次提交与更新均须 64 位）；`abiFilters` 仅 arm64；每个 arm64 `.so` 的 LOAD 段对齐 ≥ `0x4000`（16 KB），zipalign 须在 apksigner 之前 | [`DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)、[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)（`spacepro offline sideload` 预检） |
| 包名 | applicationId 跨版本/渠道永久一致，首次上传后不可变；禁止模板保留前缀（`com.unity.*`、`com.DefaultCompany.*`、`com.test.*`、`com.vr.*`、`com.xr.*` 等）；`versionCode` 必须严格递增 | [`DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)、T63（示例正式包名/签名） |
| 图标与素材 | PXRC-R1001 分层图标（1024×1024 三层 + SDF 掩码）；商店详情图 2560×1440、JPG 单图 ≤ 5 MB（本仓 `store/` 台账按更严的 < 4 MB 执行）；宽幅/方海报与视频规格见 [`store/README.md`](../../store/README.md) 命名约定 | [`store/README.md`](../../store/README.md)、`store/validate-store-assets.mjs` |
| 权限与隐私 | 危险权限按需动态申请并说明用途；隐私政策须托管为公开 HTTPS URL，列明主体、联系方式、数据类型与流向；中国区资质字段（软件版权/应用备案/游戏版号/特殊行业）必填口径以控制台与工单书面答复为准；游戏版号申请主体通常为企业 | [`BUG_REPORT_TEMPLATE.md`](../BUG_REPORT_TEMPLATE.md) 的脱敏清单、[`DEVICE_ACCEPTANCE_SPEC.md`](../DEVICE_ACCEPTANCE_SPEC.md) |
| 年龄分级 | 按 IARC/平台分级问卷；适龄渠道与分级结果影响商店展示；正式稿需用户确认 | T29/U4 |
| 审核常见拒审 | 审核环境无法复现核心功能（如模型仅能 ADB 推送、bridge/测试设备缺失）、debug 签名/`debuggable=true`、权限与实现不符、素材含第三方 IP 或合成图未标注、隐私 URL 缺失、minSdk 与上传设备矩阵冲突 | [`BUG_REPORTS.md`](../BUG_REPORTS.md)、[`IP_RENAME_MAP.md`](../IP_RENAME_MAP.md) |

官方入口（公开）：PICO 开发者中国站 <https://developer-cn.picoxr.com/>、全球站 <https://developer.picoxr.com/>、PICO 互联与软件页 <https://www.picoxr.com/cn/software/pico-connect>。

## 2. 各应用合规姿态摘要（2026-12-04 只读审计）

> 以下对象多为 README 生态表中的独立公开仓（不在本仓 `examples/` 内）；状态为审计时点快照，代码与发布物持续变化，以各仓当前状态与控制台要求为准。本机绝对路径、本地 HEAD SHA 与私有备料位置不入公开文档（见私有笔记）。

| 应用（公开仓） | 包名（审计时点） | 数据流向 | 共同/关键阻断项 | 与本仓任务的关系 |
| --- | --- | --- | --- | --- |
| **GazeDrop XR**（`Boulea7/gazedrop-xr`） | `dev.gazedrop.xr` | 无开发者云端；文件/文字仅经局域网或环回隧道发给配对同伴；mDNS 广播同伴卡片；传输 v1 有配对认证与完整性校验但载荷明文（隐私政策须如实披露） | release 复用 debug 签名；隐私政策未托管、主体占位；缺真机 PXRC 截图/视频；CN 资质口径待工单；`minSdk=32` 与设备矩阵；品牌词清理（见 [`IP_RENAME_MAP.md`](../IP_RENAME_MAP.md)） | 本仓 `store/gazedrop/` 14 件干净玻璃皮肤素材已入库并过台账（T28）；配对符号重做 T26（仓外）；隐私正式稿 T29 |
| **HoloVoice XR**（`Boulea7/holovoice-xr`） | `dev.holovoice.xr`（debug 变体 `.debug`） | 默认端侧离线（sherpa-onnx + HY-MT）；可选局域网 daemon、手机麦克风、用户自配云 API；无开发者服务器/统计 SDK | 无 release 签名；五个 ONNX 模型不随包且审核环境只能 ADB 推送，核心离线功能审核不可复现（最高风险）；隐私未托管；局域网 WS 令牌与明文存储；开源许可署名与模型许可地域限制；权限最小化 | 离线模型推送流程见 [`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) §3.2 与 [`SM8850P_OFFLINE_BENCHMARKS.md`](../SM8850P_OFFLINE_BENCHMARKS.md)；真机字幕验收 U3 |
| **Neon Coaster / Rainline City**（`Boulea7/neon-coaster-xr`） | `dev.neoncoaster.xr` | 运行时零外部网络；游戏资源随包；内置 HTTP 仅监听回环；跨应用动作仅把回环 URL 交给 PICO Browser | release 指向 debug 证书且合并清单 `debuggable=true`；中国区游戏版号主体门槛（建议 Global/IARC 先行 + CN Vibe Lab 创意验证）；隐私未托管；未用权限清理；真机 72 FPS/MR 安全项；旧 2077 品牌媒体与 Release 资产重建 | IP 改名契约与像素重建清单见 [`IP_RENAME_MAP.md`](../IP_RENAME_MAP.md)（T30 已在本仓 README 移位标注）；双目帧率真机待验 |
| **NetSight MR**（`Boulea7/netsight-mr`） | `dev.netsight.mr` | 无作者云端端点；数据发往用户配对的桥接地址（环回隧道或自填 LAN/HTTPS）；bridge 访问用户自有局域网设备；手/眼数据仅内存 | Release APK 同为 debug 签名；主体/隐私 URL/资质待办；三层图标与真机素材缺；**审核员需可复现的 bridge + 隧道 + 测试设备环境与审核备注**；多播锁未声明权限；Vibe Lab 与正式商店同包名签名链需工单 | 本仓 `spacepro netdeck` 编排与 [`TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)；第三屏/多屏缺陷 BUG-2026-001 跟进中 |
| **WordSpace**（`wordspace-xr`，独立仓） | 目标 `io.github.boulea7.wordspace`；审计时点实际为模板包名 `com.example.spacepro` | 规划零权限、完全本地（ECDICT 词卡 MIT 随包、系统 TTS、SM-2 本地存储） | 审计时点产品尚未实现（计数器模板）；包名迁移未做；无签名/素材/隐私；`minSdk=35` 与上传矩阵冲突；Spatial SDK 专有许可与拟公开 Apache-2.0 的张力、词库署名 | 属 2027 届候选，不赶 12-19；其合规底稿留泳道 |

> 另有 Meme Museum（`meme-museum-xr`）为 Web 核心 M1（43 个 node:test、公有领域名画 + CC0 资产台账），尚无 Android 包与商店材料；Persona/Buffin/OpenLark 为协作仓，合规状态见泳道 `docs/handoff/reviews/` 与 GAPS 分册（归并索引见 [`../handoff/KIT_GAPS_REGISTER.md`](../handoff/KIT_GAPS_REGISTER.md)）。

## 3. 通用上架顺序（五应用共用）

1. 注册双区账号、完成组织与实名（最先做）；2. 签协议、开收款/商业化开关；3. 工单先行闭环未决口径（资质字段、IAP、签名链、minSdk 矩阵）；4. 生成永久 Release Keystore 并改造签名（keystore 不入库，环境变量/本地属性读取；T63 提供模板）；5. 按平台基线出包（arm64-only、16 KB 对齐、R1001 图标、zipalign/apksigner 顺序）并跑 `spacepro system verify-apk` 与 spatial-lint；6. 定稿并托管中英隐私政策/用户协议（T29，U4 信息齐备后）；7. 软著/备案/版号判断与办理；8. 制作商店素材并完成真机 PXRC 自检留证（[`DEVICE_ACCEPTANCE_SPEC.md`](../DEVICE_ACCEPTANCE_SPEC.md)）；9. 年龄分级、本地化与文案定稿（T12 等 i18n）；10. 提交、测试渠道与发布窗口。

签名自检期望：`apksigner verify --verbose` 显示 v2/v3 scheme verified 且 Signer 证书 SHA-256 为新 release 证书而非 debug 指纹；本仓不提供也不接收任何 keystore/密码。

## 4. 本仓已有的合规工程资产

- 素材命名/尺寸/哈希台账与校验器：[`../../store/README.md`](../../store/README.md)、[`../../store/LEDGER.json`](../../store/LEDGER.json)、[`../../store/validate-store-assets.mjs`](../../store/validate-store-assets.mjs)（含 6 个单元/集成测试）。
- 分发与打包技术指南（WebRouterActivity、arm64-v8a + 16 KB、R1001 分层图标、Vibe Lab `pico-release-cli-cn`、CE-001–CE-016）：[`DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)。
- 缺陷/官方渠道台账与双语报告模板（含 8 项脱敏自检）：[`BUG_REPORTS.md`](../BUG_REPORTS.md)、[`BUG_REPORT_TEMPLATE.md`](../BUG_REPORT_TEMPLATE.md)。
- 质量门与 PR 勾选清单：[`DOD_QUALITY_GATE.md`](../DOD_QUALITY_GATE.md)。
- IP/商标清理映射与原创命名契约：[`IP_RENAME_MAP.md`](../IP_RENAME_MAP.md)。
- 零泄漏硬门禁：[`../../scripts/zero-leak-audit.sh`](../../scripts/zero-leak-audit.sh)（文本模式；图片像素/OCR 审计为后续 F/A 任务，见 T34 交接单）。

## 5. 待办与边界

- **用户本人事项（不可代理）**：发行主体与实名、隐私邮箱/生效日/适龄渠道（U4）、keystore 保管与签名路线（U4/T63）、账号与提交点击（U2/U8）、真机 PXRC 与佩戴验收时间窗（U3）、IP 命名与素材口径拍板（U9）。
- **E 区后续**：U4 信息齐备后把泳道 9 份隐私草案去占位、脱敏、双语化迁入 `docs/store/privacy/`（T29）；把逐应用合规分册中仍有长期价值的平台规则增量并入本索引；图片 OCR/元数据审计脚本归 F 区、CI 接线归 A 区。
- 本索引与泳道底稿如有冲突，以 2026-12-04 之后的官方现行规则和各仓最新状态为准，并回写本文。
