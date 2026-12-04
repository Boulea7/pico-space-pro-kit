# 评审与分析文档索引 / Reviews Index

> 任务 T34（分区 E）：归并泳道评审知识库并去重脱敏。本目录收录对本仓代码、示例与上架决策有长期价值的公开评审/对比稿；泳道中针对外部独立仓 PR 的四视角评审、27 篇克隆/组合应用 UIUX 评审等工作底稿仍保留在泳道分支 `claude/takeover-board`（`docs/handoff/reviews/`、`docs/reviews/uiux_r3/`），其高价值结论已在本索引与 [`../handoff/KIT_GAPS_REGISTER.md`](../handoff/KIT_GAPS_REGISTER.md) 登记，后续轮次按需要脱敏迁入。
>
> 所有评审均为只读分析：未修改被评代码、未构建、未运行 adb（除非文中注明）；评审结论的真机项以 [`../DEVICE_ACCEPTANCE_SPEC.md`](../DEVICE_ACCEPTANCE_SPEC.md) 验收回执为准。

## 已迁入主干

| 文档 | 内容 | 与待办的衔接 |
| --- | --- | --- |
| [`TRACING_APPS_COMPARE.md`](TRACING_APPS_COMPARE.md) | 描图台 Tracing Table（本仓 `examples/tracing-table`）与供体 TraceSpace 临摹台的三份只读评审综合取舍：核心 MR 闭环对比、测试/素材/赛道证据、11 项 A→B 可移植清单、共同缺口与用户决策项 | 直接支撑 C 区 T11（权限/文件名/透明度）、T12（完整中英 i18n，供体 `TraceCopy.kt` 857 行双语）、T10（标定引导）、T15（截图回归）；供体代码迁入前必须核对许可证与署名（待核 V5）；真机三点标定精度属 U3 |

## PR #1 四视角评审结论摘要（功能集成分支 → main，head `564f960`）

完整汇总稿在泳道 `docs/handoff/reviews/kit-1.md`（约 50 KB，含按文件分组的 38 条次要问题与行号锚点）；T01 串行合并轨由 A 区按 KIT_BACKLOG 执行，本摘要只保留影响本仓任务分配的结论（2026-12-04 评审时点）：

- **总判：需修改后合并**。Go/CLI 与安全姿态扎实、CI 全绿、无密钥泄露、无安全阻断；计数与文档漂移由 E 区 T06/T30 与 A 区 T05 闭环。
- **阻断 B1：PR 缺少实机截图/交互视频**，新视觉全部是渲染图或桌面浏览器截图。对应 KIT_BACKLOG 通用真机门与 T19 验收脚本、U3 用户时间窗；T33 已把质量门与设备验收规范迁入主干。
- **主要缺陷与任务映射**：
  - **M1（T02，C 区）**：Stereo Viewer 播放期 MediaPlayer 解码器错误后音频永久不可恢复，「重新播放」不能恢复；需新增音频错误/中断恢复测试与佩戴回归（真机待验）。
  - **M2（T03，D 区）**：Echo Garden 无 `?stage=` 参数直接进入 XR 会把存档 checkpoint 覆盖为 0；需 node 测试覆盖无 stage 路径并断言存档不清零。
  - **M3（T12，C 区）**：三个旗舰原生应用默认中文策略不一致（Parallax 有系统 locale 内联回退但无应用内切换；Tracing 7 个 Kotlin 文件硬编码中文、无 values-en）。
  - **M4（C 区）**：Compose starter「重置计数」一键无确认且立即关闭侧窗。
  - **M5（T08/T09，C 区）**：Tracing Table 操作行间距 10/8 dp 违反套件自定 ≥16 dp 眼手间距与 60 dp 热区标准。
  - **M6（T30 已处理门面侧）**：PR 主 Parallax 截图为旧样片 UI 且底部裁切；T30 已用当前 14 张成品帧重建 README 画廊。
  - **M7（T07/T08，D/C 区）**：Compose starter「云晶玻璃」token 实际近不透明，与玻璃契约矛盾；统一 Glass 令牌包为 T07。
  - **M8（T04，A 区）**：CI 不构建/测试 Android/Kotlin，也不跑 React 浏览器回归；T04 扩展 CI 并预留 Gradle/Playwright 作业入口，测试代码由 C/D 提供。
- **安全/正确性簇（摘要，完整行号在泳道稿）**：
  - `internal/wireless` 的 `bootstrap --flclash-profile` 曾把含凭据 YAML 推入共享 Downloads 且措辞称 "sanitized"，而校验不剥离 password/uuid/cipher 字段——与安全 P0（设备残留代理配置处置，U5）同域；T59（F 区 flclash-picker 卫生）与 T41 覆盖链路加固；公开文档不记录任何凭据细节。
  - 三个回环静态服务器（Echo Garden/Postcards/Kotlin 服务器与 Go `gaming demo`）存在头部读取无上限、队列无界、无 Host 校验/安全头的本地 DoS/DNS-rebinding 缺口；`orbit-courier` 的 `LocalGameServer.kt` 已是加固范式（8192 头部上限、有界线程池、soTimeout、Host 白名单、nosniff/CSP），后续统一移植（D/F 区与 A 区 Go demo）。
  - 零泄漏门禁不覆盖图片像素/EXIF/OCR（`grep -I` 跳过二进制）；T28 已对 `store/` 逐张目视 + SHA 台账，图片 OCR/元数据审计脚本归 F 区（见 [`../iterate/contracts/E-T34-knowledge-merge.md`](../iterate/contracts/E-T34-knowledge-merge.md)）。
- **正面结论（已核对无误）**：Go 退出码契约、RedactValue 深扫、MCP 三接口同构、spatial-lint 规则、16 KB 预检、store 台账校验器、多个示例的几何/状态机测试等在评审中被确认扎实。

## 泳道评审语料留存说明

- `docs/reviews/uiux_r3/`（27 篇）：对 9 个组合/克隆应用（Cloudbreath、FocusSpace、Gaze-repel、Lamp-letters、Meme Museum、SpatialFiles、Tracespace、WordSpace 等）的玻璃质感/交互/Onboarding 三视角评审；对象多为仓外独立产品仓，与本 kit 仓的直接代码任务重叠度低，且含大量泳道工作流上下文，本轮不迁入；其通用 UX 结论已沉淀到 [`../DOD_QUALITY_GATE.md`](../DOD_QUALITY_GATE.md) 的九镜头评审锚点与 T07/T08 玻璃令牌任务。
- `docs/handoff/reviews/`（kit-1、netsight-1、holovoice-1、gazedrop-1、openlark-4304、buffin-569、persona-21972）：PR 四视角评审；本仓 PR #1 结论已摘要如上；伴侣仓/协作仓 PR 评审属于各外部仓的集成流程，需要时由对应分区或用户授权流程取用。
- 评审引用的私有 QA 截图、本机路径与设备证据不在公开文档；证据位置见私有笔记，公开口径只保留结论与仓内可复跑命令。
