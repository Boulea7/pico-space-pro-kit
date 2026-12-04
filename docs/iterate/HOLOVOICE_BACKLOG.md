# HOLOVOICE_BACKLOG — HoloVoice XR 可直接开工待办清单

- 生成日期：2026-12-04。合并来源：同次只读侦察四份报告 `arch.md`（架构与构建现状）、`ux.md`（界面交互与 20 条建议）、`parity.md`（需求对齐与空间能力 32 条）、`release.md`（发布就绪度 24 条与本人待办 7 项）。
- 本文为公开可发布工作文档：不含网络地址、设备序列号、签名指纹、内部主机名或群名、人名、令牌；代码路径一律使用仓库内相对路径，仓库别名见下；内部设备与合规记录只写「见私有笔记」。
- 仓库别名：`HV` = HoloVoice XR 主仓（Go 守护 + Python 离线 ASR/CAM++ worker + Kotlin Compose 头显应用 + React Web 客户端 + Go 内嵌手机伴侣页，公开 MIT）；`KIT` = pico-space-pro-kit 工具仓（Go CLI/MCP）。两仓本机路径见私有笔记。
- 编号规则：T01 起顺序编号；P0 = 阻断核心承诺验收与 2026-12-19 交付窗口的关键路径；P1 = 上架与日用可用性关键；P2 = 增强与生态。工作量 S（≤0.5 天）/ M（1–2 天）/ L（3 天以上或跨多文件）。
- 并行方式：A–F 六个分区的文件范围互不重叠（见第三节）；A–E 在 `HV` 各自 git worktree 开工，F 在 `KIT` worktree 开工；跨区接口先定契约，由集成阶段合流。

## 一、现状一页纸

### 1. 已经做到（底座成熟，勿重造）

1. 工程骨架与门禁成熟：三进程三前端（Go 守护、Python 离线 ASR worker、Kotlin Compose 头显应用、React WebSpatial 客户端、Go 内嵌手机伴侣页）。本机实跑四条最快测试线全绿：Go 8 个包测试通过且 `go vet` 干净；Python 7 例单测通过；Web 24 例 Vitest 通过、`tsc --noEmit` 退出 0；Android JVM 48 例（8 个测试类）0 失败 0 跳过。`make audit` 硬件序列号/私网地址/令牌/私钥/内部域名正则审计通过；CI 四个 job 全绿，含 APK 仅 arm64-v8a、native 库 16KB 对齐与 STORED、三层 1024 图标像素校验。
2. 四级算力路由与可插拔后端真实落地：Tier1 端侧离线（sherpa-onnx 静态 AAR + VAD + 中英 ASR + 192 维 CAM++ 声纹）；Tier2 Mac/LAN 守护（HTTP/WS + mDNS 发现 + Bearer 配对）；Tier3 手机 QR 伴侣作麦克风与双语镜像；Tier4 云端实时三家 provider。provider 接口四实现、翻译 8 种后端，运行时热切换并 Close 旧实例；demo provider 启动即 Fatal，CI 禁止演示参数、演示人名与本机路径。
3. 统一线协议覆盖 JSON 事件 + PCM16 二进制 WS + SSE + REST + `--ndjson` 无头输出；转录 REST 支持 SRT/Markdown；Android 导出 SRT/VTT/Markdown 并走系统文档选择器，已有 Android 15 模拟器真实保存/取消/失败回读验收与「末句定稿前等待」修复的新旧对照（SRT 0→51 字节）。`KIT` 的 `spacepro captions run/status/speakers/enroll/stream` 命令已存在且带测试。
4. 头显空间链路代码齐全：Camera2 人脸追踪 + PICO 追踪桥 + One-Euro 锚定防抖 + 唇动/VAD 关联；四种定位模式（人脸追踪/注视钉选/径向座次/底部跟随）；三容器（主窗 Cloud Crystal HUD、可分离转录窗、Full Space MR Stage）；注视射线与手柄扳机 pin、离 FoV 箭头、自身底部 Dock 与 RMS 电平表。galgame 视图已有打字机、说话人色徽、双语行、金句收藏与历史 backlog。
5. 安全与麦克风边界清晰：默认 auth-mode=lan，loopback 可信、LAN 需六位配对码单次换 token；云密钥只走环境变量/私有存储；`android:allowBackup="false"`；采集源级联 UNPROCESSED→CAMCORDER→MIC 以避免通信波束消掉面前对话者，代码明确零合成音频回退；手机接收端永不打开头显 AudioRecord，enrollment 与字幕互斥，前台服务类型 microphone 且启动前校验权限。
6. 视觉底座在起点屏与手机伴侣页已达标：浅色 Cloud Crystal 令牌（白玻璃 + 深色主钮 + 克制描边）、分段控件与齿轮；手机伴侣 390px 浅色卡片圆角/阴影/留白统一合格，配对、断线恢复、中英双语三格式导出有隔离验收。

### 2. 哪里不行（按阻断程度排序）

1. **核心承诺没有真机证据（最致命）**：「真人走到面前、字幕实时落在该人下方的 galgame 双语框」从未在真机真人多人场景验收。全部头显画面是空态/聆听占位/旧深色面板；QA 输入为合成音频 + Android 模拟器 + 390px 手机视口；既有回执明确多人真声源、远场与说话位置追踪、自然会话回声与近眼清晰度、佩戴听感均需现场确认。意图地图 B4.1 状态仍是「用户仍不满：还是太拉了」。
2. **galgame 演出与空间锚定是两套未合流的零件**：galgame 框固定在面板底部、说话人形象仅姓名首字母圆章、打字机只在定稿后播放（流式整段显示加光标）；Full Stage 锚定卡没有打字机/角色演出；人脸跟踪只更新当前活跃说话人锚点，Full Stage 只渲染最后说话人一张卡；默认「字幕」Tab 是窗内卡片行，真正 Full Space MR 藏在齿轮→选项深层。
3. **对外主视觉过时，与当前浅色代码矛盾**：README 首屏与商店横幅仍是 12-03 旧深色密集面板（一屏约 15 个控件、纯黑圆形 X、深蓝卡加 1px 蓝描边、弹窗金描边、底部 Dock 最右钮被裁出），正是反面清单 X5/I2 否定的黑蓝边框与「浓浓 AI 味」；浅色重构只有一张空态截图；仓库唯一 2560×1440 图是旧 UI 横幅而非商店要求的 4–7 张不同内容详情图；启动图标蓝环/青条/字幕泡发虚、文字线有毛刺。
4. **发布四类硬缺口**：已验收/已装机包均为 debug 签名（包名带 debug 后缀、debuggable），release 构建无 signingConfig、CI 只产 unsigned APK，仓库无 keystore；版本号漂移（APK versionName 0.1.0/versionCode 1，守护 Version 0.2.0，README/文档称 v0.2.0）；全仓无隐私政策/条款文件、无隐私 URL，而应用采集麦克风、相机并存储 192 维声纹 embedding；PR #1 开放可合并、CI 全绿但零人工评审，数十条自动评审线程未解决，GitHub Release v0.2.0 资产停在 PR 基线、早于特性分支八个提交。
5. **链路与长运行韧性缺口**：mDNS 发现结果构造局域网明文 HTTP 地址，而网络安全配置全局 `cleartextTrafficPermitted="false"`、仅放行 loopback/localhost，头显直接选 LAN 地址的 Tier2 可能被平台策略拒绝且无真机证据；配对 QR 由回环 daemonUrl 直接拼码，截图中手机地址为回环端口，扫码不可达；Go WS 读循环无 SetReadDeadline/Ping/Pong，WiFi 切换/头显休眠造成半开连接时 reader goroutine 与 hub 订阅可能滞留；Mac 守护与 Python worker 均为当前用户手工后台进程，无 LaunchAgent 注册，重启/登出不自启、崩溃无拉起。
6. **首用体验与商店分发矛盾**：约 315MB 模型与 38MB AAR 不入库方向正确，但端侧模型需脚本下载并经 ADB 推到应用外部目录，应用内无下载/模型管理入口，模型就位前显示缺失态并引导回电脑跑脚本；普通商店用户没有电脑+adb 无法获得「断网可用」，与 B4.3 产品预期和上架分发冲突；首启只有单个 CTA，相机权限入口藏在设置行，权限被拒无恢复引导。
7. **成熟字幕产品标配缺失**：字幕段不可编辑纠错；说话人仅支持重命名与协议层合并，UI 无合并入口、无头像、无颜色自定义；无热词/术语表/专名偏置；无识别语种手动选择（只有翻译目标语言）；SenseVoice 情绪已解析进协议但 UI 不渲染，也无笑声/掌声/音乐事件标签；字号/透明度/背景浓度/对比度/配色/行距零用户可调且字号硬编码；Android 端转录历史仅内存限量、杀进程即丢（只有 Mac SQLite 持久化）；「会议纪要」模式只有实时流/搜索/过滤/导出，无摘要、待办、章节、关键词与回放同步；导出无 galgame 剧本格式与系统分享入口；无系统音频捕获入口。
8. **生态位与多端一致性未闭合**：HV 仓自身无 CLI（只有模型推送/翻译脚本）；KIT captions 命令无文本注入子命令；守护路由无外部文本注入帧，Agent 或第三方程序不能把任意台词推进 XR 空间字幕卡（B4.4/N4/B3.2）；三套前端共享协议但各自演进，Web 端残留方位角度数与 emotion/confidence 徽章、书签仅内存且取消书签弹出异常通知；手机伴侣页标题过重、主钮下细轨道语义不明、禁用态对比偏低。
9. **稳定性与空间特性证据不足**：比赛硬要求多窗口、30 分钟无崩溃（截止 2026-12-19 09:00），无同版实测记录；无 androidInstrumented/真机测试，音频 HAL、相机、空间锚定只能靠 QA 脚本与人工现场；手势追踪权限已声明但代码未接 HandJoint；世界锚点协议字段已有但端侧无持久化恢复；空间网格、Shared Space 常驻条、方位音频、多端共享字幕房均未实现。

### 3. 用户明确不满意的点（意图地图编号映射）

| 用户诉求/反馈 | 意图编号 | 对应任务 |
|---|---|---|
| 「还是太拉了」：核心贴人 galgame 字幕不行 | B4.1、I5、X7 | T01、T02、T06 |
| 字幕要在说话人下方、galgame 对话框风格、品牌要达到建模渲染质感 | B4.1、I2 | T01、T18、T08 |
| 第一次进入就会用、进去知道干什么 | X9、B4.3 | T09、T23 |
| 麦克风不能被禁用或抢占、自己声音不外放 | E2、E2.1、E2.3 | T14、T06 |
| 眼手优先、界面简洁、不堆按钮 | I5、B0.3、X7 | T10、T12、T20 |
| 字号/对比/配色可个性化、无障碍 | I1 | T11 |
| 底层能力暴露给 Agent、头显与电脑生态融合 | B4.4、B3.2、N4 | T25、T31、T33 |
| 多窗口、30 分钟无崩溃的比赛硬门槛 | DoD 第 8 条、参赛要求 | T04、T06、T26 |
| PR 说明详细、清理评审线程、按 DoD 收口 | J7、DoD 第 9 条 | T29、T30 |
| 不要演示味、不得用合成夹具句冒充真实体验 | X3、B4.5 | T07、T08、T29 |

## 二、待办表

说明：文件列均为仓库相对路径，`HV/`、`KIT/` 为第一节定义的仓库别名；测试列指 `testDebugUnitTest`、`go test`、`vitest` 等既有门禁；「真机」列标注该任务验收是否必须实体头显/手机。依赖关系写在标题或验收格中。

| 编号 | 标题 | 优先级 | 工作量 | 需求编号 | 涉及的目录或文件 | 分区 | 验收方式（测试或截图） | 真机 |
|---|---|---|---|---|---|---|---|---|
| T01 | galgame 演出与空间锚定融合：把打字机、说话人色名牌、双语行、历史 backlog 搬到 Full Stage 人物锚定卡；流式改为逐字显示、定稿打字机保留；空间字幕升为默认主路径 | P0 | L | B4.1、I2、I5 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/GalgameNovelModeView.kt`、`ui/SpatialMrCaptionsView.kt`、`spatial/SpatialAnchorEngine.kt`、`state/CaptionStateMachine.kt` 及对应测试 | A | 新增/更新 JVM 单测（演出状态机、打字机时序、双语保留）；CI Android 48+ 例全绿；产出「人物+其下方双语 galgame 卡」截图与录屏 | 是（最终证据随 T06） |
| T02 | 多人说话人到锚点映射与多卡同屏：人脸跟踪按 speaker 维护锚点，每个活跃说话人一张锚定卡（上限 3–4），复用离 FoV 箭头与径向座次布局 | P0 | M | B4.1 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/spatial/SpatialAnchoringCoordinator.kt`、`spatial/SpatialAnchorEngine.kt`、`ui/SpatialMrCaptionsView.kt`、`diarize/SpeakerClusteringEngine.kt` 及测试 | A | 单测覆盖映射建立、淘汰、上限与活跃切换；真机多人中英对话截图/视频（并入 T06） | 是 |
| T03 | 局域网直连修复：mDNS 发现地址构造与网络安全配置对齐（放行发现的局域网明文或改安全方案），客户端基址解析修正；新增「本机局域网可达地址」探测供配对 QR 使用 | P0 | M | B4.2、B4.4 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/network/MdnsDaemonDiscovery.kt`、`network/HoloVoiceDaemonClient.kt`、`HV/android/app/src/main/res/xml/network_security_config.xml`、network 包测试 | B | 单测覆盖 URL 构造、策略放行与地址探测；`make audit` 通过；真机头显选 mDNS 地址连守护并出字幕（T06 执行） | 是 |
| T04 | Go WebSocket 读截止/心跳与半开回收：serveWS 加 SetReadDeadline、Ping/Pong 与写超时，关闭联动 hub 订阅注销和 writer goroutine | P0 | M | DoD 第 8 条 | `HV/engine/internal/api/server.go`、`HV/engine/internal/hub/hub.go` 及 api/hub 测试 | B | `go test -race ./...` 全绿；新增半开连接/心跳超时测试；长连观察无 goroutine 与订阅滞留（随 T06 30 分钟） | 否（长连观察随 T06） |
| T05 | 发布签名与版本统一：release 接 signingConfig（keystore 与口令走环境变量、不入库，附 properties 示例）；versionName/versionCode 与对外版本对齐并定递增规则；CI 增加签名 release 构建与产物校验 | P0 | M | 发布硬缺口、版本漂移 | `HV/android/app/build.gradle.kts`、`HV/.github/workflows/ci.yml`、`HV/release/SIGNING.md`（新建）、`HV/android/keystore.properties.example`（新建） | E | 用测试 keystore 本地 `assembleRelease` 成功且签名方案校验通过；CI 绿；只读核对守护 Version 常量与 README 版本字符串一致 | 否（签名链真机验证随 T30） |
| T06 | 真机真人验收闭环：约头显执行多人真声源/远场贴人、真人中英识别与翻译可懂度、手柄操作文档选择器、麦克风共存不被抢占、30 分钟多窗口无崩溃与热状态采样；证据回写 PR | P0 | L | B4.1、E2.3、DoD 第 8 条、参赛要求 | 无仓内代码改动；验收清单与结果写入 PR 评论及私有 QA 笔记（见私有笔记）；缺陷回流 T01–T34 | E | 逐项验收记录（视频/截图/日志摘要）；同版 30 分钟无崩溃；PR 验证节更新为真机结论 | 是（必须） |
| T07 | 中英双语隐私政策与商店合规字段：新增隐私政策（数据类别、麦克风/相机/空间权限、端侧/局域网/云路径、声纹查看与删除、模型许可、导出与清理），新建 `HV/store/` 双语商店字段草案，README 加隐私章节链接位 | P0 | M | B4.5、上架合规 | `HV/docs/PRIVACY.md`（新建）、`HV/store/`（新建）、`HV/README.md` | D | 文档链接与双语键校验通过；`make audit` 无泄漏；本人与合规审阅；托管 URL 后链接可打开 | 否 |
| T08 | 当前版本对外视觉资产：制作 6 张 2560×1440 真实界面详情图（配对、分人锚定、双语 galgame、导出、离线、设置）与四类截图（空态/直播字幕/galgame/全空间）；替换 README 首屏旧深色三图及 PR/比赛包媒体，旧图归档移出 `docs/media/` | P0 | L | B4.1、I2、商店素材 | `HV/android/assets/`、`HV/docs/media/`、`HV/README.md`、`HV/docs/CONTEST_SUBMISSION_KIT.md` | D | 图片尺寸/数量脚本校验；CI 文档审计通过；人工核对画面为当前浅色 UI 且字幕为真实对话或明确标注的演练数据；README 链接全部有效 | 是（随 T06 拍摄） |
| T09 | 首启三步引导与权限预期：麦克风→相机/人脸锚定（说明用途、可跳过）→开始；权限被拒后欢迎页显示显眼恢复卡；模型缺失态接入 T23 状态并给应用内引导 | P1 | M | X9、B4.3 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/SpatialMrCaptionsView.kt`、`ui/HoloVoiceMainWindow.kt`、`state/HoloVoiceController.kt`、`HV/android/app/src/main/res/values/strings.xml`、`res/values-zh-rCN/strings.xml` | A | JVM 测试覆盖引导步骤、跳过与拒绝态；模拟器截图三步骤与拒绝卡；真机权限流程随 T06 | 是 |
| T10 | 设置入口分组重构：齿轮弹层改为分组设置页（音源/后端、字幕与翻译、声纹、手机伴侣、窗口与全空间、权限与隐私）；双语等开关用真正 Switch 并传 selected 态；加隐私政策入口；gaze hover 常态焦点环；横向滚动行改换行或溢出菜单；命中区不小于 60dp | P1 | L | I1、I5、B0.3、X7 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/HoloVoiceMainWindow.kt`、`ui/HoloVoiceTheme.kt`、`ui/VoiceprintAndProviderModals.kt`、`res/values/strings.xml`、`res/values-zh-rCN/strings.xml` | A | 组件/状态单测；`testDebugUnitTest` 全绿；六个分组截图（浅色与高对比）；焦点导航走查 | 否（gaze 走查随 T20/T06） |
| T11 | 字幕外观与无障碍设置：字号、背景透明度/浓度、对比度、配色、行距滑块并持久化；高对比、减弱动效、色觉友好说话人色预设 | P1 | M | I1、无障碍诉求 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/SpatialMrCaptionsView.kt`、`ui/GalgameNovelModeView.kt`、`ui/HoloVoiceTheme.kt`、`state/HoloVoiceController.kt` | A | 单测覆盖设置持久化与字号映射；默认/大字号/高对比截图对比 | 否 |
| T12 | 清除残留深色与描边语言：纯黑圆形 X、深蓝卡蓝描边、弹窗金描边统一为浅色 spatialGlass 白色 rim 体系；删除彩色 1px 边框；复核已装机最新包确为浅色主题 | P1 | M | I2、X5 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/HoloVoiceTheme.kt`、`ui/` 下全部弹窗与视图、`HV/android/app/src/main/res/` 颜色样式资源 | A | Android 测试全绿；按截图走查清单确认无纯黑按钮/无彩色描边；真机浅色复核随 T06 | 是（随 T06） |
| T13 | 配对 QR 弹窗可信度改造：使用 T03 提供的局域网可达基址生成 QR，展示「手机需同一网络」提示与可达性状态；六位配对码保持主路径；消除回环地址 QR | P1 | S | B4.2、首用体验 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/VoiceprintAndProviderModals.kt`、`state/HoloVoiceController.kt`（QR 拼装）、`res/values/strings.xml`、`res/values-zh-rCN/strings.xml` | A | 单测覆盖 QR 内容选择与不可达兜底；弹窗可达/不可达两态截图；真机手机扫码配对随 T06 | 是（随 T06） |
| T14 | 麦克风常驻状态与共存闭环：主 chrome 加麦克风状态胶囊（输入设备+电平+占用状态）与路由/不外放入口；补 AudioFocus 请求与被抢占/恢复处理；复用现有 acquire/release 互斥边界 | P1 | M | E2、E2.1、E2.3 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/audio/PcmAudioStreamer.kt`、`audio/HoloVoiceAudioService.kt`、`audio/HeadsetMicrophone.kt`、`ui/` 状态胶囊、`state/HoloVoiceController.kt` | A | JVM 单测覆盖焦点/抢占状态机；真机与互联/会议并存不抢麦、自己声音不外放人工确认（T06） | 是 |
| T15 | 字幕编辑与说话人管理：字幕段文本编辑纠错入口；说话人合并 UI（复用协议/守护层合并能力）、重命名、颜色自定义、头像/照片占位、未知说话人人工聚类合并 | P1 | L | 成熟产品对齐、B4.1 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/`（字幕列表与说话人面板）、`state/HoloVoiceController.kt`、`diarize/VoiceprintStore.kt` | A | 新增状态/ViewModel 单测；编辑后导出内容正确的往返测试；管理面板截图 | 否 |
| T16 | 演出框精简与书签持久化：galgame 框移除算力档位、流式/锁定、置信度、语言对、方位角、emotion/confidence 等遥测（收进设置或长按元数据）；书签写入 controller 状态并可随导出保留 | P1 | S | I2、UX 建议 12/13 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/GalgameNovelModeView.kt`、`state/HoloVoiceController.kt` | A | 单测覆盖书签增删与持久化；截图确认演出框只剩说话人名+台词+译文 | 否 |
| T17 | 字幕能力批次：热词/术语表管理入口与存储（引擎接口由 T24 提供）、识别语种手动选择、情绪与笑声/掌声/音乐事件标签上屏、Android 端转录历史持久化（杀进程可恢复）、导出增加剧本/台词本格式与系统分享入口 | P1 | L | 成熟产品对齐、B4.1 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/`、`state/CaptionStateMachine.kt`、`state/HoloVoiceController.kt`、`diarize/`、`export/TranscriptFormatter.kt`、`export/TranscriptDocument.kt` | A | 状态与格式化单测（新格式快照）；历史持久化往返测试；情绪标签/热词设置/剧本导出截图 | 否（真机识别质量随 T06） |
| T18 | 启动图标品牌重做：矢量重绘主图标（字幕泡与雷达元素去毛刺），补齐 48/96/192/512 密度与自适应前景；核对 manifest 已声明的 3D/SDF 图层数组并做 PackageManager 回读 | P1 | M | I2、商店素材 | `HV/android/app/src/main/res/mipmap-*`、`res/drawable*`、`res/values/arrays.xml`（icon_3d_list/icon_sdf_list） | A | CI 图标像素/安全圆校验扩展到多密度；PackageManager 回读三层图标截图；与商店 1024 图一致 | 否（回读随 T06 真机） |
| T19 | 控制器与 Activity 生命周期清理：两个 CoroutineScope 可取消并在适当时机 shutdown；LaunchActivity 销毁路径释放控制器资源、停止 mDNS 发现；保持 AudioRecord/Camera/sherpa 既有 release 链 | P2 | S | 技术债 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/state/HoloVoiceController.kt`、`platform/LaunchActivity.kt` | A | 现有 Android 测试全绿；新增作用域取消测试；真机反复进出应用无泄漏日志（T06 观察） | 否 |
| T20 | OS6 空间交互增强：接入手部关节追踪（权限已声明），实现捏合拖拽、双手缩放、捏合钉卡；眼动 dwell 放大/展开译文/收藏与滚动 backlog；补射线落点与锚点脉冲视觉反馈 | P2 | L | B0.3、N4、I5 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/spatial/PicoSpatialTrackingBridge.kt`、`spatial/SpatialAnchoringCoordinator.kt`、`ui/SpatialMrCaptionsView.kt`、`ui/HoloVoiceMainWindow.kt` | A | 手势/dwell 状态机单测；真机交互录屏（T06 后专项验收） | 是 |
| T21 | 空间锚定与常驻能力：世界锚点 UUID 持久化与跨会话重载还原；空间网格/表面命中与扫描过期状态；Shared Space 常驻轻量字幕条与 Full Stage 英雄舞台分层；视野外说话人默认关闭的方位提示音/箭头（只提示不回放语音） | P2 | L | E1、空间能力 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/spatial/`、`ui/SpatialMrCaptionsView.kt`、`audio/`（方位提示）、`state/` | A | 锚点序列化/恢复单测；真机标定-重启还原录屏；方位音默认关闭与 E2.1 合规检查 | 是 |
| T22 | 会议纪要视图增强：在现有实时流/搜索/全部或仅自己过滤/导出之上加 AI 摘要、待办、章节、关键词与回放定位入口（生成接口由 T27 提供），导出含摘要与章节 | P2 | M | 对标妙记/会议字幕 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/ui/FeishuCalmTranscriptView.kt` 及纪要相关视图、`export/`、`state/` | A | 视图状态单测；摘要渲染与导出快照测试；界面截图 | 否 |
| T23 | 应用内模型供给：模型清单与下载源配置、下载进度/断点续传/校验和、许可确认、解压到应用外部 files 目录；离线翻译模型同流程；提供自包含 ModelSetupScreen 公开 Composable 供 A 区引导与设置接入；保留 adb 脚本为高级路径 | P1 | L | B4.3、X9、分发 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/models/OfflineModelRegistry.kt`、`models/` 新增下载/校验/管理类与 `ModelSetupScreen.kt`、models 包测试；`HV/scripts/push-offline-models.sh` | C | 下载状态机/校验/断点单测（mock HTTP）；全新安装模拟器走下载-校验-就位截图；与 T09/T10 联调 | 否（端侧推理回归随 T06） |
| T24 | 端侧 ASR 能力扩展：OnDeviceSpeechEngine 暴露热词/术语偏置接口、显式识别语种参数（中英以外可控）、情绪与非语音事件输出补齐并对齐协议字段 | P1 | M | B4.1、功能对齐 | `HV/android/app/src/main/kotlin/dev/holovoice/xr/asr/OnDeviceSpeechEngine.kt`、asr 包测试 | C | JVM 单测覆盖参数映射与词表生效（mock）；现有 OnDeviceAndTranslation 测试全绿；真机准确率抽测随 T06 | 是（准确率抽测） |
| T25 | 守护字幕注入生态接口：新增 `POST /api/v1/captions` 入站路由与 caption.push 协议帧，接收外部台词/译文/Agent 回复并进入 hub 字幕流与空间卡；鉴权复用配对 token；补路由测试 | P1 | M | B4.4、N4、B3.2 | `HV/engine/internal/api/server.go`、`HV/engine/internal/hub/hub.go`、`HV/engine/internal/api` 测试 | B | `go test -race ./...` 绿；端到端脚本验证注入句出现在 WS/SSE 订阅流；与 T31 联调 | 否（头显显示随 T06/T31） |
| T26 | Mac 服务进程守护：新增用户级 LaunchAgent plist（守护进程，worker 依赖说明）与安装/卸载脚本，登录自启、崩溃拉起、日志落盘；先核对在跑进程与端口，避免影响在用会话 | P1 | S | 生产长运行、本机协作规则 | `HV/deploy/holovoice-daemon.plist`（新建）、`HV/scripts/install-launchagent.sh`（新建） | B | `plutil -lint` 通过；隔离环境 `launchctl` 加载/卸载验证；杀进程后自动拉起；状态读取核对 | 否（Mac 本机验证） |
| T27 | 会议纪要摘要生成 API：可插拔摘要后端（复用 translator/provider 配置，支持本地与云），输出摘要/待办/章节；REST 路由与契约测试；不伪造结果 | P2 | M | 会议产品对齐 | `HV/engine/internal/`（新增 summary 包或 api 路由）、engine 测试 | B | Go 单测（mock provider）与 API 契约测试；`go test -race ./...` 绿 | 否 |
| T28 | 文档与漂移校对：修正仓内文档链接与命令漂移；README/skill 媒体引用随 T08 更新；`skills/holovoice/SKILL.md` 收录麦克风共存检查与 KIT audio-guard 步骤、LaunchAgent 用法、应用内模型获取路径；核对比赛套件文档媒体清单 | P1 | S | 文档一致性、E2 闭环 | `HV/README.md`、`HV/docs/`（除 `OFFLINE_MODELS_AND_LATENCY.md`）、`HV/skills/holovoice/SKILL.md`、`HV/docs/CONTEST_SUBMISSION_KIT.md` | D | CI 文档链接审计通过；按 SKILL 步骤在隔离环境走查一遍；中英术语一致 | 否 |
| T29 | PR #1 收口治理：分类处理未解决自动评审线程（修复或逐条回复）、把 T06 真机证据与 T08 素材补进 PR 正文、新增 PR 模板与检查清单；人工评审与合并由本人决策（见第四节） | P1 | M | J7、DoD 第 9 条 | `HV/.github/PULL_REQUEST_TEMPLATE.md`（新建）；GitHub PR 线程与评论状态（外部写操作需本人授权） | E | PR 未解决线程清零或逐条有结论；CI 全绿；PR 正文含真机验收小节；合并决策留痕 | 否 |
| T30 | 正式 Release 重建：PR 合并后用 T05 签名配置构建 release APK（arm64、16KB 对齐），打新 tag 并更新 GitHub Release（替换停滞的旧 v0.2.0 资产：旧 unsigned/debug 包下架或显著标注），附校验和与发布说明 | P1 | M | 发布硬缺口、交付 | `HV/.github/workflows/ci.yml`（release job）、`HV/release/`、GitHub Release 资产（外部写需授权） | E | Release 资产下载后签名/包名/versionCode 读回校验；CI release job 绿；头显升级安装验证签名链 | 是（升级安装验证） |
| T31 | KIT captions 注入工具链：在 `KIT/internal/captions` 增加 `captions push`（读取文本或 NDJSON 调 T25 注入路由）及测试；核验当前分支 MCP 命令自省是否已暴露 captions 工具（现有命令清单测试已期待 `spacepro_captions_*`），确保 push 经 MCP 可用并补 MCP 测试 | P1 | M | B4.4、N4 | `KIT/internal/captions/captions.go`、`KIT/internal/captions/captions_test.go`、`KIT/internal/mcp/server.go`（如需）、`KIT/cmd/spacepro/main_test.go` | F | `go test ./...` 全绿；`spacepro captions push` 对本机守护端到端成功；`spacepro mcp serve` 工具列表含 captions push | 否（头显端到端随 T25/T06） |
| T32 | Web 客户端对齐与打磨：移除 GalgameMode 调试徽章、方位角度数与 emotion/confidence 徽章；书签改持久化存储并修复取消书签的异常通知；手机伴侣页收紧字阶、细轨道换真实电平条或移除、提高禁用态对比、字幕区成为首屏主角；与 Android 新功能面交叉同步 | P1 | M | 三前端一致性、UX 建议 9/12/13 | `HV/web/src/components/GalgameMode.tsx`、`HV/web/src/App.tsx`、`HV/web/src/test/` 及相关样式 | F | `npx vitest run` 全绿、`npm run typecheck` 0 错；390px 与桌面截图走查；清理 React act 警告 | 否 |
| T33 | HoloVoice 自有 CLI：在 `HV/cmd/holovoice` 新增薄客户端（status/transcript/speakers/push，复用统一协议与配对令牌），与 KIT CLI 的分工写入文档；含单测 | P2 | M | B4.4 | `HV/cmd/holovoice/**`（新建）；`HV/engine` 协议包只读引用 | F | `go build ./...`、`go test ./cmd/...`；对本机守护跑通 status 与 push | 否 |
| T34 | 多端共享字幕房/大屏模式：基于现有多 WS/SSE 订阅与 snapshot，Web 增加房间订阅与演示布局（第二头显/网页/大屏同流），用于展会路演与听障协作；与 T25 注入流兼容 | P2 | M | 空间生态、N4 | `HV/web/src/`（新增房间/大屏视图与测试） | F | Vitest 新增用例；双浏览器加手机同流截图；注入句多端同步显示 | 否（多设备真机可选） |

表间依赖与顺序：T01/T02 是 T08 截图与 T06 验收的前置；T03 是 T13 的前置；T24 是 T17 热词/语种部分的引擎前置；T23 的 Composable 契约先定、T09/T10 后接线；T25 与 T31 可并行（先定 HTTP 契约）；T05 是 T30 前置；T06 发现的缺陷按文件归属回流各分区。


## 三、工作分区说明（A–F，文件范围互不重叠，可六 worktree 并行）

总原则：每个文件只有一个分区拥有写入权；跨区需要的接口（Composable 签名、HTTP 路由、引擎参数、协议字段）先在任务卡中定契约，消费方只引用不改动对方文件。A–E 在 `HV` 仓库各开一个 git worktree（建议从 PR #1 特性分支侦察时点 head 切出，或等 PR 合并后从 main 切；基点选择见第五节），F 在 `KIT` 仓库开 worktree。本清单文件本身位于 `KIT/docs/iterate/HOLOVOICE_BACKLOG.md`，是规划产物，不属于任何分区的改动范围。

### 分区 A — 头显应用体验与空间演出（任务 T01、T02、T09–T22）

- 目录范围（`HV` 仓内）：
  - `android/app/src/main/kotlin/dev/holovoice/xr/ui/`（全部 Compose 视图、主题、弹窗）
  - `android/app/src/main/kotlin/dev/holovoice/xr/spatial/`（锚定、追踪桥、协调器）
  - `android/app/src/main/kotlin/dev/holovoice/xr/state/`（状态机、控制器单例）
  - `android/app/src/main/kotlin/dev/holovoice/xr/audio/`（采集、前台服务、麦克风边界）
  - `android/app/src/main/kotlin/dev/holovoice/xr/diarize/`（聚类、声纹存储）
  - `android/app/src/main/kotlin/dev/holovoice/xr/export/`（文档与格式化）
  - `android/app/src/main/kotlin/dev/holovoice/xr/platform/`（Activity 等平台入口）
  - `android/app/src/main/res/`（strings 中英、主题颜色、mipmap/drawable 图标、arrays），唯一例外 `res/xml/network_security_config.xml` 归 B
  - 对应 `android/app/src/test/kotlin/dev/holovoice/xr/` 下与上述包同名的测试目录
- 不拥有：`android/app/build.gradle.kts` 与 `AndroidManifest.xml`（E）、`network/` 与 `protocol/` 包（B）、`models/` 与 `asr/` 包（C）。
- 交付重点：B4.1 核心承诺（T01/T02）、首用引导与设置/无障碍（T09–T11）、主题收口与图标（T12/T18）、麦克风共存（T14）、字幕产品能力（T15–T17、T22）、OS6 空间增强（T20/T21）、生命周期（T19）。
- 验收主命令：`./gradlew :app:testDebugUnitTest --no-daemon`（需 JDK 21 与本机 Android SDK）；截图走查；真机项汇入 T06。

### 分区 B — 服务端、协议与网络韧性（任务 T03、T04、T25–T27）

- 目录范围（`HV` 仓内）：
  - `engine/` 全部（Go 守护、`engine/local_asr/` Python worker、测试）
  - `android/app/src/main/kotlin/dev/holovoice/xr/network/` 与 `protocol/` 包及对应测试
  - `android/app/src/main/res/xml/network_security_config.xml`
  - 新建 `HV/deploy/`（LaunchAgent plist）与 `HV/scripts/install-launchagent.sh`
- 不拥有：Android UI/状态/资源（A）、模型与 ASR 引擎包（C）、`.github/` 与 gradle（E）、`docs/`（D，协议文档的文字更新由 T28 在 D 区完成，B 提供变更说明）。
- 交付重点：LAN 明文策略与可达地址探测（T03）、WS 心跳（T04）、字幕注入路由（T25）、LaunchAgent（T26）、摘要 API（T27）。
- 验收主命令：`go vet ./...`、`go test -race -count=1 ./...`、Python `unittest discover`；网络改动做离线配置校验与本机端到端脚本。

### 分区 C — 端侧模型与离线供给（任务 T23、T24）

- 目录范围（`HV` 仓内）：
  - `android/app/src/main/kotlin/dev/holovoice/xr/models/`（含新增下载/校验/管理类与自包含 `ModelSetupScreen.kt`）及测试
  - `android/app/src/main/kotlin/dev/holovoice/xr/asr/`（OnDeviceSpeechEngine 等）及测试
  - `scripts/push-offline-models.sh`、`scripts/spacepro-offline-translator.py`
  - `docs/OFFLINE_MODELS_AND_LATENCY.md`
- 不拥有：任何 `ui/`、`state/` 文件（C 的设置屏放在 `models/` 包内并以公开 Composable 暴露，导航接线由 A 的 T09/T10 完成）；其余 `docs/`（D）。
- 交付重点：应用内模型下载/校验/许可/进度（T23）、热词与语种/情绪引擎接口（T24）。
- 验收主命令：Android JVM 单测（mock HTTP 与引擎）、`py_compile` 与 Python 单测；全新安装模拟器走通模型流程截图；端侧推理真机回归随 T06。

### 分区 D — 文档、合规文案与对外素材（任务 T07、T08、T28）

- 目录范围（`HV` 仓内）：
  - `README.md`
  - `docs/` 全部，除 `docs/OFFLINE_MODELS_AND_LATENCY.md`（C）
  - `android/assets/`（商店横幅、详情图源文件）
  - `docs/media/`（截图与归档）
  - `skills/holovoice/`（SKILL 与配套）
  - 新建 `store/`（中英商店字段、素材清单、隐私政策托管说明）
  - 新建 `docs/PRIVACY.md`
- 不拥有：任何代码与 CI 配置；图片中需要的界面改动由 A 交付、拍摄由 T06 真机窗口统一完成，D 负责制作/裁切/替换与链接校验。
- 交付重点：隐私政策与商店字段（T07）、2560×1440 详情图组与主视觉替换（T08）、文档漂移与 runbook 收口（T28）。
- 验收主命令：`make audit`、CI 文档审计与链接校验；图片尺寸脚本；人工公开前脱敏复核（不得含地址、序列号、人名、令牌）。

### 分区 E — 发布工程、CI 与验收收口（任务 T05、T06、T29、T30）

- 目录范围（`HV` 仓内）：
  - `android/app/build.gradle.kts`、`android/gradle.properties`、`android/gradle/libs.versions.toml`（如存在）
  - `android/app/src/main/AndroidManifest.xml`
  - `.github/`（workflows、新建 PR 模板）
  - `Makefile`
  - 新建 `release/`（签名说明、发布清单）与 `android/keystore.properties.example`
- 非文件工作：T06 真机验收组织与证据回写（记录入 PR 评论与私有 QA 笔记）；T29 的 PR 线程/评审状态操作；T30 的 tag 与 GitHub Release 资产操作。后两类属外部写操作，执行前需本人明确授权（第四节）。
- 不拥有：`res/` 与 Kotlin 源码（A/C/B）、`docs/` 与素材（D）、`scripts/` 中 C/B 已占用的三个脚本（E 仅在需要时新增独立发布脚本并放在 `release/`）。
- 验收主命令：CI 四 job 全绿、`./gradlew :app:assembleRelease`（测试签名）、签名读回；真机验收清单逐项闭环。

### 分区 F — 跨端 Web 与工具链生态（任务 T31–T34）

- 目录范围：
  - `HV/web/` 全部（React 客户端、测试、样式、i18n）
  - 新建 `HV/cmd/holovoice/`（HoloVoice 自有 CLI）
  - `KIT/internal/captions/`、`KIT/internal/mcp/`、`KIT/cmd/spacepro/`、`KIT/skills/` 中 captions 相关、`KIT/docs/` 中 captions 相关文档
- 不拥有：`HV/engine/`（B，T25 路由契约先定）；`KIT/docs/iterate/HOLOVOICE_BACKLOG.md`（本清单）；HV Android 任何文件。
- 交付重点：KIT `captions push` 与 MCP 暴露核验（T31）、Web 对齐打磨（T32）、HV 自有 CLI（T33）、共享字幕房（T34）。
- 验收主命令：`go test ./...`（KIT）、`npx vitest run` 与 `npm run typecheck`（HV/web）；CLI 对本机守护端到端。

### 合流与并行节奏建议

1. 第 0 步（集成者）：确认 worktree 基点与跨区契约（T03 地址探测 API、T23 ModelSetupScreen 签名、T25 HTTP 契约、T10 设置页分区插槽）。
2. 第 1 波：A 的 T01/T02 与 B 的 T03/T04/T25、C 的 T23/T24、D 的 T07、E 的 T05 同时开工；F 的 T31 按 T25 契约并行。
3. 第 2 波：A 其余任务依赖第 1 波的状态/主题接口；D 的 T08 等 T01/T02 出可拍版本；T06 真机窗口集中拍摄与验收，缺陷按分区回流。
4. 第 3 波：T29/T30 在 PR 评审与合并后执行；P2 任务按剩余产能插入。每个分区独立跑本区验收命令，合流后由集成者跑全量门禁（Go/Py/Web/Android + `make audit` + CI）。


## 四、必须由用户本人做的事项

以下事项涉及账户、签名密钥、外部提交或本人设备与身份，代理只做准备与草稿，执行需用户本人操作或明确授权；内部细节与记录位置见私有笔记。

1. **开发者账号与上架主体**：注册/登录 PICO 国区开发者账号（手机号实名），创建 HoloVoice 应用条目，确认包名占用、销售地区与主体资质；比赛报名与商店提交属外部账户操作，需本人明确授权。
2. **发布签名密钥**：生成并长期私存独立发布 keystore（不得复用本机 Android debug 键），配置签名口令与 CI 密钥；口令、keystore 与任何凭据不得入库、不得出现在对话或日志中；换签名后同包名不能原位覆盖 debug 包，头显上的配对与本地数据需重建，升级链需在真机验证（T05/T30）。
3. **隐私政策主体信息与托管**：确定运营主体法定名称与隐私联系邮箱；T07 产出中英双语草案后由本人审阅定稿，并托管为可公开打开的 URL（国区审核要求可访问链接）；如使用云服务商，需确认数据处理协议与密钥管理。
4. **约头显真机验收时间**：当前头显有其他用途，需本人释放设备并在场配合 T06：多人真人对话与位置锚定、远场可懂度、佩戴与听感、手柄操作 SAF 保存窗、麦克风与互联/会议共存、30 分钟多窗口稳定性；验收窗口内同步拍摄 T08 所需 6 张详情图与演示视频。
5. **合规核查与参赛/上架决策**：完成雇主利益冲突等合规核查后再决定比赛报名（截止 2026-12-19 09:00）与收费上架；报名、提交、对外发布材料均需本人授权。
6. **PR 与 Release 决策**：T29 完成线程清理与证据补充后，由本人安排人工评审并决定 PR #1 合并；合并后授权 T30 构建签名包、打 tag、更新 GitHub Release（替换停滞的旧资产）。
7. **海外发行许可**：离线翻译模型的许可对部分地区有限制（具体地区清单以模型许可原文为准），若计划海外商店，需先处理许可地区限制与全球商店 SDK 版本要求；国区发行不受此限制。
8. **私有笔记维护**：意图地图中引用的两份文档名在 HV 仓不存在（实际文档名见 T28 校对范围），私有意图地图的引用修正由本人在私有笔记中处理。

## 五、不确定与待核

1. **KIT MCP captions 暴露现状**：早期侦察快照显示 KIT 的 MCP server 无 captions 引用，但当前工作分支的命令清单测试已期待 `spacepro_captions_status/speakers` 等 MCP 工具（MCP 经命令自省动态生成工具列表）。T31 第一步先跑 `spacepro mcp serve` 工具列表与 `go test ./...` 核实，再决定是否需要改 `internal/mcp/server.go`；`captions push` 确认不存在、需新增。
2. **mDNS 明文被 NSC 拒绝的实际表现**：源码层面全局禁明文且仅放行 loopback，与发现结果的局域网明文地址冲突，但尚无头显 logcat/网络实测；T03 的修复方案（NSC 定向放行 vs 其他方案）需在 T06 真机上验证连通性与平台行为，不同 PICO OS 版本可能有差异。
3. **头显已装包的主题版本**：QA 留存的最终验收 APK 对应 PR head 且已在实体头显后台安装读回，但前台佩戴验收未登记；T06 开场先核对设备上包的版本、签名与浅色主题（T12 复核项），避免在旧深色包上做验收。
4. **核心体验精度未知**：多人连续交谈的锚定精度、自然回声/混响下的中英识别与翻译可懂度、近眼清晰度、方位追踪在真实光照与房间布局下的表现，官方文档亦自认需实机测量；T01/T02 的实现效果必须以 T06 真机结论为准，若精度不达标需回到锚定策略与 VAD 关联调参。
5. **PR 线程与状态随时间变化**：侦察时点 PR 有 50 个 review 线程、37 个未解决（其中自动线程约 20 条，且统计随新提交变化）；T29 开工时以 GitHub 实时状态为准，先拉取最新线程再分类。
6. **版本号目标未定**：APK 当前 0.1.0/versionCode 1，守护与文档为 0.2.0，GitHub Release v0.2.0 指向 PR 基线；T05 需本人确定本次发布版本号（统一为 0.2.0 还是随 PR 合并升 0.3.0）与 versionCode 递增规则。
7. **模型分发源与校验和**：T23 的应用内下载需要确定模型托管位置、URL、校验和与许可确认流程；约 315MB 模型与 38MB AAR 的分发带宽/合规由本人确认，CI 目前从 sherpa-onnx release 拉取 AAR 的方式可参考但模型源需另行落实。
8. **worktree 基点策略**：A–E 分区改动都在 HV 仓，若 PR #1 尚未合并，建议各 worktree 从 PR 特性分支切出以包含最新 UI 与修复；若 T29 先合并，则从 main 切出并先 rebase。六区并行期间共享文件虽已按分区隔离，但 `strings.xml` 由 A 独占、其他分区新增文案需通过 A 的任务卡附带键值，集成时统一合并。
9. **侦察边界**：本清单基于 2026-12-04 只读侦察（未运行 adb、未安装、未推送、未改 HV 仓）；所有真机相关结论均来自既有 QA 记录与源码推断，未在本次任务中重新验证；QA 目录与私有意图地图中的内部细节按公开文档要求仅以「见私有笔记」指代。
10. **跨仓 CLI 分工**：KIT 的 `spacepro captions` 与 T33 拟新增的 HV 自有 CLI 功能重叠，需在 T31/T33 开工前确认分工（KIT 面向 Space Pro 工具链与 Agent/MCP 生态，HV CLI 面向 HoloVoice 独立仓库用户），避免两套命令行为漂移。

---

本清单由四份只读侦察报告合并去重而成，共 34 项任务（P0 八项、P1 十九项、P2 七项）与六个互不重叠的工作分区；P0 中 T06 真机验收是所有核心体验结论与对外素材的总闸门，建议最先约设备时间。
