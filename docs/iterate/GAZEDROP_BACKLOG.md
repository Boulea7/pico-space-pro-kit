# GAZEDROP_BACKLOG — GazeDrop XR「看一眼即投送」可直接开工待办清单

> 合并自四份只读侦察：`arch.md`（架构/构建/线程/风险，29 条）、`ux.md`（界面真实质量复核与 20 条建议）、`parity.md`（对标 AirDrop/NameDrop 与 Space Pro 空间机会，25 条）、`release.md`（发布与验收就绪度，23 条）。
> 基线：GazeDrop 三端 monorepo 分支 `ux/consent-first-sharing`，HEAD `2693df6`（与远端同步、工作树干净）；开放 PR #1 状态可合并，当前 head 六个自有 CI 作业全绿。
> 路径约定：表中 `GD/` 前缀 = GazeDrop 代码仓库根（A–F 六个 worktree 所在仓）；无前缀的 `docs/...` = 本看板仓（pico-space-pro-kit-claude）；`仓外素材/QA` = 本机 Downloads 下的 UI/QA 证据目录，具体路径见私有笔记。
> 证据锚点：`docs/handoff/reviews/gazedrop-1.md`（四份合并评审，G1–G4 与 8 Major+36 Minor）、`docs/IP_RENAME_MAP.md`、`docs/handoff/CODEX_SUBMISSION_TODO.md`、`docs/reviews/CODEX_STORE_PREP_REVIEW.md`、`docs/handoff/USER_ACTION_CALENDAR.md`。意图地图编号（B5.x / I / X / R / J / DoD / C）对应私有笔记 `INTENT_MAP`，本文只引用编号。
> 时间锚点：Space Program 作品提交截止 2026-12-19 09:00（可重复提交、以最后有效版为准；12-19 至 23 初筛、12-24 入围、12-26 决赛路演）；商店审核通常约 7 个工作日，商店提审须显著早于赛事截止。

## 一、现状一页纸

### 1. 已经做到（底座扎实，勿重造）

- 三端 monorepo 分层清楚：Android 头显端 Kotlin + PICO Spatial Compose（minSdk 32 / compile·target 35 / 仅 arm64-v8a；Manifest 仅 5 个权限、眼动运行时按需申请、`allowBackup=false`）；Go 守护进程 + CLI + MCP（server / transfer / capsule / handshake / discovery / mcp / scan / events 边界清楚）；React 19 + Vite 6 + TypeScript 5 Web 伴侣。
- 测试与 CI 纪律属参赛项目上游：侦察当日本机复跑 Go `go vet` 无输出、`go test -count=1 ./...` 全 ok（CI 另跑 `-race`）；Web vitest 33 用例通过、`tsc --noEmit` 通过；Android 强制重跑 17 个 JUnit XML 共 51 tests / 0 failures；CI 同 head 覆盖 Android 单测+lint+assembleDebug+16KB ELF 对齐+图标脚本、Web typecheck+test+build、Go 四目标交叉编译；零泄漏审计 193 文件 0 命中。
- 安全骨架正确：Go 路由分公开 LAN 面与 owner 环回控制面，`requireLocalControl` 同时校验 TCP 对端与 Host 均为环回；Android 网络配置默认禁明文，仅合成标签与环回放行；纯 Kotlin 自实现 RFC7748 X25519（拒绝低阶公钥）+ Go 临时 ECDH/HMAC-SHA256 派生四符号比对材料与 confirm proof；落盘有文件名净化、原子硬链接优先/跨卷复制/重名避让，Android 经 MediaStore IS_PENDING 事务发布；未发现路径穿越落盘。
- 可靠性强项有证据链：Mac 侧 HMAC 收据 journal + 24h 重启恢复在途传输；独立 QA 用两个身份/下载目录 + 正式 React 网页完成双端真实收发（约 14.9MB 中文 ZIP 落盘 SHA-256 一致；晚决定 503/404、同名同长双任务、上传中断 502、零字节文件、与旧基线伴侣互通）；更早的物理头显与 Mac 双向传 41,556 字节照片 SHA 一致；系统文件长按分享→GazeDrop 入口真实走通并回显真实图片。
- 品牌与 i18n 新底座：原创三层「收件槽」图标已落地并配 CI 像素测试；中文默认、中英双端文案与中文文件名实测可用；Web 顶栏有真实 backdrop blur，新白色共享窗方向正确且无黑边。
- PR #1 说明为高质量累计日志（功能、验证矩阵、多轮真机记录、APK 校验和、演示媒体），符合意图 J7「交付以 PR 为准 + 详细说明」；README 90 行与代码流程一致且复扫无第三方 IP 词。

### 2. 哪里不行（按阻断程度排序）

- 六个发布 P0 未闭环（release 总判定：材料工程与证据链质量高，但不建议原样提交）：① release buildType 复用 debug 签名、全仓无正式 keystore 配置，候选包证书为 Android Debug；② 隐私政策仅中文占位草案，仍含主体/邮箱/日期占位，漏报眼动权限 `com.picovr.permission.EYE_TRACKING`、深链 `gazedrop://beam?peer=` 与数据存储地点，无英文版、无公开 HTTPS 页；③ 商店展示名与详情图抬头为「GazeDrop XR」，包内 `app_name` 与海报锁字为「GazeDrop」，PWA manifest 又漂移；④ 审核员拿不到与 PR head 兼容的 macOS 伴侣公开下载与安装步骤（本地移交包对应更早基线、旧 Release 对应旧 tag 且带旧品牌），核心流程不可复现；⑤ 旧第三方 IP 词汇在 HEAD 仍有约 161 命中行/29 文件（另一口径约 190 处/28 文件），原创替换名待用户拍板，旧 Release 标题与资产仍带旧词；⑥ 含文字摘录的最新构建只做后台校验、`foregroundApplicationTested:false`，最终签名包同版真机全流程与赛规要求的 30 分钟连续运行均未验收。
- 三个已逐锚点复核的代码门禁：G1 收据查询同时要求配对 TTL（上限 900s）未过与 24h 保留且 HMAC 匹配，Android 接收会话过期即移除 session 并删除该会话全部 receipts，但过期后批准仍正常写 MediaStore——接收方慢决策超过约 15 分钟时「文件已保存、发送端永久未知」，直接削弱本分支同意回执承诺（T02/T03）；G2 `senderLabel` 先 TrimSpace 再按 128 rune 截断、截断后不再 trim，第 128 rune 为空格时返回尾空格标签，自洽校验二次截断必失败，上传完成后确定性回错（T01）；G3 owner 控制面无凭据（`--control-token` 解析后被丢弃）、CORS 对任意环回 Origin 反射放行并允许全部自定义头、`POST /api/v1/beam/file` 可接受调用方给定 file_path/target_url 且无会话时自动握手（T04）。
- 核心承诺退化：对标 AirDrop/NameDrop 的「对视/靠近即配对」未端到端实现——当前主流程是手动选设备 → 两端核对四符号 → 点「配对码一致」；眼动射线+稳定 dwell 与 3D 锚点真实接线，但只用于「已配对后按标记位置视线选设备」，全仓无相互凝视/眼接触检测，旧「凝视 1s 自动锁定」是零调用死代码且文案夸大（T13/T14）。
- UX 与素材差距：原生「玻璃」实为不透明 Paper 底 + 静态渐变卡，离屏帧像浅灰平板，缺模糊/折射/方向性打光；四符号池含 5 种近似菱形且允许重复，稀有码位靠系统字体回退、无双端矢量确定性；待决定卡误显 100% 满进度轨（waiting 无配色），断线/拒绝态满灰条配「SHA-256 已核对」读起来像已完成；窄窗英文按钮折两行；失败卡文案引导重试但卡内无按钮；无效系统分享会取消配对并清空已选草稿；双端主色/进度色/单位进制（1024 vs 1000）不一致，次要文字白底约 3.4:1 不达 AA；Android 上传 Job 与 Web XHR 句柄均未保存、两端无法取消；第二个 CapsuleWindow 已注册但全源无打开入口且内容只是收件箱壳；空间标记是半径 1.8cm 无光照小球、无光环/标签/落点预览；全 Android 源无音频/触感调用；详情图 01–04 烤入「macOS」字样、05 烤入 API/渲染注记、06 按钮低清放大发虚；旧霓虹海报/旧准星截图与当前白窗 APK 不是同一套 UI。
- 其他已核实风险：业务载荷（文件字节、文字摘录、Bearer）在 LAN/隧道明文，X25519 密钥仅用于符号与 HMAC（T53，需裁决）；daemon 默认绑定所有网卡、握手每次 keygen 且无限流、非环回可取 health/self；设备显示名默认取 OS 主机名并经 mDNS TXT 广播，可能把真实姓名/组织烤进截图或广播（T41）；`StageReceiverMarks` 删除集合累积满 12 个 UUID 即永久锁死空间流程（M2，T33）；头显无前台服务/通知权限，收件不跨重启（T35）；PR 上仍有数十条未解决自动评论线程、无人工 approve（T44）。

### 3. 用户明确不满意或点名的点（编号对应私有笔记意图地图）

- **B5.1【点名】**「看一眼即投送」：对视/靠近完成配对并互传，含两台头显互传形态；当前未端到端，眼动凝视选择从未佩戴验证（T12/T13）。
- **B5.5【明确不满】**图标与品牌：旧准星/霓虹 IP 皮肤是用户否定的「AI 味、黑边霓虹、IP 皮肤」；新收件槽图标方向正确但 32px 小尺寸纸/槽糊成蓝块（T05/T46/T47）。
- **B5.4 / X19 / I7【点名】**「一个优雅进度条贯穿配对-发送-送达-接收」：Android 仅 7dp 扁平条、PREPARING/VERIFYING 无条，全流程拆成三 Tab + 配对弹窗（T24/T29）。
- **B5.6 / I4【点名】**「炫酷」记忆点：预算投到白玻璃材质、空间光束/标记、音频触感与动效，而不是恢复霓虹皮肤或保留死 UI（T26/T29/T34）。
- **B5.7 / I9 / X11【点名】**真机验收：本 PR 文字摘录端到端、空间标记/眼动选设备只有 JVM 几何测试与离屏渲染；用户近期头显用于三屏，真机验收已推迟（T12）。
- **B5.2【点名】**共享 Agent 上下文、乃至指挥对方 Agent：Mac 侧胶囊打包/脱敏/状态机/MCP 六工具/CLI 成体系，但胶囊无真实会话消息、头显无胶囊一等 UI 与派发入口（T43/T49）。
- **J7 / DoD8 / C4 / R8 / R7**：PR 为交付准绳且说明要详细；真机端到端与 30 分钟无崩溃是参赛硬门槛；第三方 IP 与素材授权受约束；参赛/上架前的利益冲突与身份合规只能本人核查（见第四节 U1–U11）。

## 二、待办表

> 优先级：P0 = 提交/合并/提审前必须闭环；P1 = 本迭代内完成的质量与对标差距；P2 = 时间允许的差异化/加固，可带风险裁决延后。工作量：S ≤ 0.5 人日、M 1–2 人日、L ≥ 2 人日（含测试与截图）。「需真机」列：是 = 必须佩戴头显或实体设备留证；随 T12 = 代码与单测先行、真机证据并入 T12 验收战役；否 = 单测/浏览器或离屏截图即可。跨层修复已拆成单分区行，契约见第三节接缝规则。

| 编号 | 标题 | 优先级 | 工作量 | 对应需求编号 | 涉及目录或文件 | 分区 | 验收方式（测试或截图） | 需真机 |
|---|---|---|---|---|---|---|---|---|
| T01 | 修复 G2：senderLabel 截断非幂等导致上传完成后确定性失败 | P0 | S | G2；arch20；release5 | `GD/daemon/internal/transfer/receipt_store.go`（截断与自洽校验锚点 103-115、265）；新增 `GD/daemon/internal/transfer/receipt_label_test.go` | C | 回归用例覆盖第 128 rune 为空格等边界：两次截断结果一致、自洽校验通过；`go vet ./...` 与 `go test -race -count=1 ./internal/transfer/...` 绿 | 否 |
| T02 | 修复 G1（Go 侧）：接收决定/回执持久化与配对 TTL 解耦 | P0 | M | G1；arch20；parity8；release4-5 | `GD/daemon/internal/handshake/handshake.go`（TTL 上限与 clamp 语义 30、172-183）；`GD/daemon/internal/transfer/receipt_store.go`（收据查询 488-491）；`GD/daemon/internal/transfer/` 测试 | C | 新增边界测试：超过配对 TTL 但在 24h 保留期内、HMAC 匹配的决定仍可查询；慢决策回执语义与 T03 契约一致；race 全绿 | 否 |
| T03 | 修复 G1（Android 侧）：会话过期保留已决回执，慢决策可复查 | P0 | M | G1；arch20；parity8 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/network/LocalPeerReceiverServer.kt`（会话过期删 receipts 510-546；过期批准落盘 128-136、609-624）；`GD/android/app/src/test/kotlin/dev/gazedrop/xr/network/` 对应测试 | B | JVM 单测：会话过期后 receipts 不被连带删除、过期批准仍写 MediaStore 且决定可查；Android 全量 51+ 单测 0 失败 | 随 T12 |
| T04 | 加固 G3：环回控制面鉴权、CORS 收紧、beam/file 收敛 | P0 | M | G3；arch21；parity9；M7 | `GD/daemon/cmd/gazedropd/main.go`（control-token 41）；`GD/daemon/internal/server/server.go`（环回校验 287-295、CORS 1197-1225、beam 749-770、815-852）；`GD/daemon/internal/server/` 测试 | C | 负例测试：无凭据/非环回 Host 拒绝；任意环回 Origin 不再反射放行；beam/file 不接受调用方任意 file_path 且无会话不自动握手；`go test ./internal/server/...` 绿；curl 负例输出留档（脱敏） | 否 |
| T05 | 第三方 IP 词汇全仓改名 Wave 0（用户定名后执行，独立提交组） | P0 | L | B5.5；R8；arch26；ux20；parity11；release8-10 | 全仓机械替换与文件/类/资源改名（`GD/android/`、`GD/daemon/`、`GD/web/`、`GD/proto/`、`GD/skills/`、`GD/brand/`、`GD/docs/`、`GD/README.md`、`GD/android/vibelab.yaml`）；JSON 键、HTTP 路径、proto 字段编号保持不变；映射以 `docs/IP_RENAME_MAP.md` 为准 | E | 旧词表代码/文案/配置/文档复扫 0 命中；Go/Web/Android 全量测试与 CI 全绿；零泄漏审计通过；改名提交单独成组、不混功能改动；旧 Release 加取代说明由 U9 处理 | 否 |
| T06 | 统一 Android 包内商店名与展示名 | P0 | S | release8；ux3；parity12 | `GD/android/app/src/main/res/values/strings.xml`；`GD/android/app/src/main/res/values-zh-rCN/strings.xml`；`GD/android/app/src/main/AndroidManifest.xml`（label 引用） | A | 构建后 aapt2  label 与商店字段一致、中文无漂移；`testDebugUnitTest`+`lintDebug` 绿；启动器与设置页截图 | 否（安装回归随 T08/T12） |
| T07 | 统一 Web/PWA 名称并锁版页眉品牌标 | P0 | S | release8；ux1；parity12 | `GD/web/public/app.webmanifest`（2-3）；`GD/web/index.html`；`GD/web/src/App.tsx` 页眉；`GD/web/src/styles/app.css` | D | vitest/typecheck/build 全绿；manifest name/short_name 与选定名一致；1280 宽浏览器截图页眉为新收件槽标 | 否 |
| T08 | 正式发行签名与 release 构建链路 | P0 | M | release11；商店评审 P0-3 | `GD/android/app/build.gradle.kts`（release 31-38 改读 `keystore.properties`/环境变量，密钥文件不入库）；新增 `GD/android/keystore.properties.example`；`.github/workflows/ci.yml` 发布作业；`GD/scripts/` 签名校验脚本 | F | `:app:assembleRelease` 成功；`apksigner verify --print-certs` 证书为正式主体而非 Android Debug；密钥扫描与零泄漏通过；正式 keystore 由 U3 本人生成保管 | 是（新签名包安装，并入 T12） |
| T09 | 隐私政策补齐三项硬内容并出中英公开页草案 | P0 | M | release12；商店评审 P0-2 | 新建 `GD/docs/legal/privacy-policy.zh.md`、`GD/docs/legal/privacy-policy.en.md`；仓外商店素材目录内隐私草案占位替换（路径见私有笔记） | E | 逐条覆盖眼动权限、深链 `gazedrop://beam?peer=`、数据存储地点；方括号占位 0；中英条款对齐；与 Manifest 权限和网络配置事实逐条一致；HTTPS 发布由 U5 执行 | 否 |
| T10 | 当前版 macOS 伴侣打包与审核员复现通道 | P0 | L | release16；arch16-17；parity3；商店评审 P0-4 | 新增 `GD/packaging/macos/`（版本化 daemon+web 产物、tar/.app 打包、SHA256SUMS、安装/卸载说明）；`GD/scripts/gazedrop-up.sh` 与部署布局对齐；新建 `kit/docs/iterate/gazedrop-review-notes.md`（≤1000 字五步复现） | F | 隔离目录按说明从零安装并回环探针通过；用正式网页完成一次真实收发；校验和重算一致；公开下载地址发布属对外写，由 U9 授权 | 否（Mac 侧） |
| T11 | 商店详情图/海报/视频去他牌字样并重做模糊帧 | P0 | L | release15；ux2；parity12；P1-1/2/3 | 仓外素材目录 `详情图/01-06.jpg`、宽幅/方形海报、1920×1080 MP4 与封面；新截图源入 `GD/docs/media/store/`；最终真头显画面依赖 T08/T12 | E | 逐张目视无「macOS」等他牌品牌字样、无 QA 脚注/内部批注、06 按钮不发虚；2560×1440、体积与数量符合硬规格；交付清单 SHA/字节重算一致；最终版随 T12 补录 | 是（最终签名包真头显补录） |
| T12 | 最终签名包同版真机端到端与 30 分钟稳定性验收战役 | P0 | L | B5.7；I9；X11；DoD8；C4；release17-20 | 新建 `kit/docs/iterate/gazedrop-device-acceptance.md`（清单+记录模板，F 牵头）；缺陷按分区回流 A/B/C/D；证据归档 QA 目录并脱敏 | 集成（F 牵头，A-D 修缺陷） | 逐项留证：发现/配对/四符号/发送/保存/拒绝/系统分享入口/头显回执/眼动选择/冷启恢复；30 分钟连续无崩溃卡死数据丢失，附帧时/内存/句柄采样；双头显互传视第二台设备可用性列入可选项 | 是（必须，需 U8 约机） |
| T13 | 真「看一眼即配对」：眼动凝视锁定环 + dwell/捏合发起配对 | P1 | L | B5.1 点名；parity1/16；ux4/18 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/SpatialReceiverAim.kt`；`spatial/StageMarkScene.kt`；`ui/GazeDropSophonStageScreen.kt`；新增凝视进度环组件（`ui/`） | A | 几何求交与 140ms 稳定判定 JVM 测试保持绿；离屏帧含锁定环与 dwell 环形进度截图；佩戴验证并入 T12；配对状态机入口契约由 T14 提供 | 是（T12） |
| T14 | 持久信任库与公钥钉扎、重启后已记住对端可复用 | P1 | M | B5.1；parity2；评审 M4 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/state/GazeDropController.kt`（记住连接 298-311）；新增 `GD/android/app/src/main/kotlin/dev/gazedrop/xr/crypto/TrustStore.kt` 及测试 | B | 单测：信任写入/读取/篡改检测、重启后钉扎对端行为符合选定信任模型；与 T15 入口联调 | 随 T12 |
| T15 | 设备列与操作脱节修复：离线已记住设备也渲染行、「忘记本机连接」收进菜单、「记住此电脑」入口可达、无设备走 EmptyPane | P1 | S | ux5；parity2；M4 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/GazeDropHudScreen.kt`（设备遍历 242-281、记住入口 267-269） | A | 三态截图（发现列表/含离线记住设备/空列表）；设备行菜单测试；主 CTA 与次级操作不漂浮 | 否 |
| T16 | 配对符号矢量化与高区分度（原生）：符号池去重、剔除近似菱形、同一套 SVG/Vector 瓦片 + 形状/颜色双编码 | P1 | M | M5；ux6；parity15 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/HolographicConsentGate.kt`（135-147）；新增 `GD/android/app/src/main/res/drawable/` 符号矢量与 `ui/PairingSymbolTiles.kt` | A | 符号池无重复/无近似形的单测；Robolectric 截图 28-32dp 跨端可辨；ContentDescription 朗读名保留 | 随 T12 |
| T17 | Web 配对符号矢量化并与原生同一符号池 | P1 | S | M5；ux6 | `GD/web/src/PairingCode.tsx`（符号池 6-23、渲染 59）；新增 SVG 符号组件；`GD/web/src/__tests__/` | D | vitest 渲染/快照测试；浏览器截图与 T16 同次会话符号逐码比对 | 否 |
| T18 | 待决定/拒绝/未知状态条语义修复（原生）：待决定卡无 100% 满轨，拒绝/未知用图标+文案 | P1 | M | ux8；arch20 截图证据 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/TransferReceiptCard.kt`；`ui/GazeDropHudScreen.kt`（待决定卡）；`ui/theme/GazeDropTheme.kt` 状态色 | A | waiting/rejected/unknown 三态离屏截图；进度条仅在真实传输阶段填充的 Compose 测试 | 否 |
| T19 | Web 进度状态语义修复并补 waiting 配色 | P1 | S | ux8 | `GD/web/src/TransferProgress.tsx`（28）；`GD/web/src/styles/app.css`（117-120） | D | 组件测试：waiting/rejected/unknown 不渲染 filled=100；三态浏览器截图 | 否 |
| T20 | 失败卡内嵌「重试发送 / 查询回执」主按钮 | P1 | S | ux9；parity7 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/TransferReceiptCard.kt`（失败态卡内）；`ui/GazeDropHudScreen.kt`（卡外 FlowRow 195-203） | A | 布局断言按钮位于卡内且可点击；接线既有 controller 重试/回执查询；selection-smoke 场景截图 | 否 |
| T21 | 系统分享支持多选批量（ACTION_SEND_MULTIPLE）并完善入口 | P1 | M | parity4；评审 M1；ux10 | `GD/android/app/src/main/AndroidManifest.xml`（44-48 加 MULTIPLE）；`GD/android/app/src/main/kotlin/dev/gazedrop/xr/platform/ExplicitShare.kt`（15-16 多 EXTRA_STREAM）；`platform/LaunchActivity.kt` | A | 单文件/多文件/非文件三类分享入口测试；多选队列进入发送流程；Manifest 合并与 lint 绿 | 随 T12 |
| T22 | 无效/系统分享进入时保留已选文件、接收方与配对草稿 | P1 | S | M1；ux10 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/state/GazeDropController.kt`（systemShare 取消配对并重置 336-367） | B | 单测：非文件分享或取消后 selectedFiles/peer/pairing 不变，仅提示；既有分享测试更新 | 否 |
| T23 | 窄窗英文按钮折行修复与 fontScale 回归 | P1 | S | ux7 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/HolographicConsentGate.kt`（FileAction maxLines 80-81）；`GD/android/app/src/main/res/values/strings.xml`、`values-zh-rCN/strings.xml`（短文案） | A | 390dp 与 fontScale 1.2 离屏截图：英文长文案单行省略或短文案不折两行；窄宽按钮等宽铺满 | 否 |
| T24 | 双端设计令牌统一与文字对比度 AA（原生侧） | P1 | M | B5.4；parity10；ux11 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/theme/GazeDropTheme.kt`（21、30-48）；`ui/TransferReceiptCard.kt`（进度色 154）；新增 `ui/theme/Tokens.kt` | A | 令牌单点定义、主 CTA 深蓝实底白字；弱文字对比度计算 ≥4.5:1；截图基线更新；与 T25 令牌命名对齐 | 否 |
| T25 | Web 设计令牌、窄栏响应式与大小单位进制统一 | P1 | M | B5.4；parity10；ux 逐图 | `GD/web/src/styles/app.css`（25-38、46、51、90-120）；`GD/web/src/App.tsx`（窄栏布局 271）；单位格式化工具与测试 | D | 390/1280/1920 三档截图：内容居中、不再挤左 480px 且下方无大片空白；1024/1000 进制双端一致单测；对比度断言 | 否 |
| T26 | 原生玻璃材质与方向性打光升级（半透明+模糊+顶部高光+柔和投影+反光渐变边） | P1 | L | ux 总体/12；I5 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/theme/GazeDropTheme.kt`（35-48）；`ui/GazeDropHudScreen.kt`（窗口根不透明 Paper 110） | A | 离屏帧前后对比；窗口根改 PICO 透明材质后在彩色透视下不发灰、无黑边（真机复验并入 T12）；视觉回归 | 是（T12） |
| T27 | 眼手防误触：命中区 ≥60-64dp、同意/拒绝间距 ≥20dp 或拒绝降为低强调独立行、补 gaze hover 态 | P1 | S | parity15；ux13 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/theme/GazeDropTheme.kt`（命中尺寸 15）；`ui/HolographicConsentGate.kt`（FileAction 焦点 57-69、按钮间距 126-130） | A | 尺寸/间距规格 JVM 断言；gaze hover 态 Compose 测试与截图；拒绝即时生效语义不变 | 随 T12 |
| T28 | 刷新按钮接扫描态：扫描中图标旋转+禁用，设备列表加微动效/骨架 | P1 | S | ux14；parity15 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/GazeDropHudScreen.kt`（静态 IconControl 300-305）；设备列表项组件 | A | 消费既有 `nsdScanning` 状态的 Compose 测试；扫描/空闲两态截图 | 否 |
| T29 | 单条优雅进度升级：不确定流光/环形、SHA 阶段动画、补间光泽与 ETA，并把旧光束着色器去 IP 化复用为 3D 光束叙事 | P1 | L | B5.4；B5.6；X19；I7；ux15；parity10/17 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/TransferReceiptCard.kt`（TransferMeter 97-156）；新增进度动画组件；`GD/android/app/src/main/kotlin/dev/gazedrop/xr/graphics/`（Wave 0 改名后的旧 AGSL 光束文件） | A | PREPARING/VERIFYING 有不确定动画、高频字节回调不跳变的动画测试；坚持单条进度叙事、不恢复被否定的四步 todo；光束离屏帧截图；触觉联动接 T34 | 随 T12 |
| T30 | 列表与计数样式统一：摘录改标准列表行+chevron+展开区；收件计数统一圆形 badge 并纳入 semantics | P1 | M | ux16；parity6 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/SavedExcerpts.kt`（57-81）；`ui/GazeDropHudScreen.kt`（内联计数 120） | A | 展开/折叠与语义节点测试；badge 截图；与 T25 Web badge 视觉一致 | 否 |
| T31 | 兑现多窗口：CapsuleWindow 加工具栏入口与差异化内容（传输详情/摘录阅读），或在比赛包移除该注册 | P1 | L | 参赛多窗口硬指标；ux17；parity20 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/GazeDropSpatialApp.kt`（CapsuleWindow 32-43）；`ui/GazeDropCapsuleInspectorWindow.kt`（11-14）；`ui/GazeDropHudScreen.kt`（openStage 77） | A | Capsule 窗有真实 openWindow 入口与差异化内容的测试/截图；离屏多窗帧 + T12 真机多窗截图；若移除则删注册并在 PR 说明记录 | 是（T12） |
| T32 | 空间标记回报强化：脉冲光环+设备名 Billboard+落点预览+dwell 环形进度，四步引导压缩并保留按名称选择兜底 | P1 | M | ux18；parity18；arch28 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/StageMarkScene.kt`（小球 68-75）；`spatial/SpatialReceiverAim.kt`（dwell 64-65）；`ui/GazeDropSophonStageScreen.kt`（240-255） | A | 光环/Billboard/落点/dwell 环离屏截图；引导状态机测试；名称兜底路径不回归 | 是（T12） |
| T33 | 修复 M2：锚点删除集合累积满 12 个 UUID 永久锁死空间流程 | P1 | S | M2；parity25 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/StageReceiverMarks.kt`（33-57） | A | 单测：删除超过 12 个 UUID 后集合正确回收、空间流程不锁死；锚点持久化往返测试 | 否 |
| T34 | 空间音频与触感反馈闭环（配对成功/送达/同意请求的方位轻柔音效+轻震，可静音、不外放语音、不占麦克风） | P1 | M | ux19；parity19；B5.6 | 新增 `GD/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/FeedbackCue.kt` 或 `platform/HapticFeedback.kt`；在既有状态事件接线 | A | cue 选择/静音开关 JVM 测试与编译通过；真机方位音效+触感留证并入 T12 | 是（T12） |
| T35 | 头显前台服务与最小化通知（仅「有文件等待」、可关闭、不暴露文件名；补通知权限） | P1 | L | parity24/15；CAPABILITY 缺口 | 新增 `GD/android/app/src/main/kotlin/dev/gazedrop/xr/platform/ReceiverForegroundService.kt`；`AndroidManifest.xml`；通知控制器；与 B 区接收服务生命周期接缝 | A | 服务启停/通知渠道单测；制造等待事件出现最小通知且无文件名；真机后台/重启后接收留证（T12） | 是（T12） |
| T36 | 同意门接收内容预览：图片缩略图、文件类型图标与内容摘要 | P1 | M | parity5；评审次25 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/HolographicConsentGate.kt`（121-130）；`ui/FilePresentation.kt`；缩略图经 B 区暂存接口读取 | A | 图片/其他类型 Compose 测试与截图；缩略图解码在 IO、不阻塞主线程 | 随 T12 |
| T37 | 传输可取消（Android）：保存上传 Job 句柄、取消协程并回收到可重试状态 | P1 | M | M3；arch19；parity7 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/state/GazeDropController.kt`（应用级 scope 143、Job 字段 159-161、上传 launch 458-520） | B | 单测：上传中取消立即终止、连接关闭、无 Job/作用域泄漏、状态可重试；与 T38 UI 联调 | 随 T12 |
| T38 | 传输中停止按钮与取消交互（原生 HUD） | P1 | S | M3；arch19 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/GazeDropHudScreen.kt`（上传区 194-209）；`ui/TransferReceiptCard.kt` | A | 上传中出现停止动作、点击调用 T37；取消后卡态与 T20 重试衔接；截图 | 否 |
| T39 | Web 上传取消与超时句柄（XHR abort） | P1 | S | M3；arch19 | `GD/web/src/api/client.ts`（127-139）；`GD/web/src/useCompanion.ts` 与调用组件 | D | vitest：abort 后请求终止、无未处理 rejection、UI 可重试 | 否 |
| T40 | 未决入站文件回收与容量预算（64 条/2GiB 耗尽返回 507 的治理） | P1 | M | 评审次13；parity8 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/network/LocalPeerReceiverServer.kt`（私有 cache 63、accept 91-118）；`network/IncomingFileStaging*` | B | 单测：超预算触发最旧回收或明确 507；过期暂存清理；预算常量可测 | 否 |
| T41 | 握手限流与设备名隐私收敛（默认显示名脱敏、health/self 信息最小化） | P1 | M | M7；M8；arch23 | `GD/daemon/internal/handshake/`（rate limiter）；`GD/daemon/internal/discovery/mdns.go`（TXT 广播名 126-132、260-264）；`GD/daemon/internal/server/server.go`（health/self 297-312） | C | 限流单测（突发 keygen/握手被拒）；含真实姓名/组织的默认主机名脱敏测试；同网段枚举行为留脱敏档 | 否 |
| T42 | macOS 原生通知本地化与最小信息（随默认中文、拒绝原因本地化、不硬编码英文） | P1 | S | 评审次9/23；ux19 | `GD/daemon/internal/notify/` 与 `GD/daemon/internal/notices/` 模板 | C | 通知模板中英测试；通知不泄露完整文件名的策略断言 | 否 |
| T43 | Agent 上下文胶囊 Bundle v2：真实会话最近消息+改动文件+git 状态+脱敏报告 | P1 | L | B5.2；parity14/22 | `GD/daemon/internal/capsule/`（bundle、redact、inbox 286-323/543-593）；`GD/daemon/internal/mcp/`；`GD/skills/gazedrop/SKILL.md` 文案由 E 区同步 | C | Bundle 结构与 12 类密钥脱敏回归单测；dispatch 默认 staged/20s 超时语义不变；MCP 六工具测试绿 | 否 |
| T44 | PR #1 收尾：未决评论线程逐条处置、测试计数按当前 head 统一、标题/正文覆盖摘录同意流程 | P1 | M | J7；arch12/29；release2 | PR 元数据（标题/正文/评论，属对外写）；需代码修复的线程回流 A-D 对应任务 | 集成（F 协调） | 数十条机器人线程每条有「已修/解释/忽略」结论；PR 正文测试计数与 T48 复跑一致；更新后 checks 全绿；编辑/回复需 U10 授权 | 否 |
| T45 | 工具链钉版与一键门禁脚本（显式 JDK 21、Go/Node 版本核对、聚合各端测试与泄漏审计） | P1 | S | arch6/11；release6 | `GD/Makefile`（4-7、26、70）；`GD/.github/workflows/ci.yml`；新增 `GD/scripts/check-toolchain.sh` 与 `GD/scripts/run-all-checks.sh` | F | 干净 shell 下脚本正确检出 JDK21/Go/Node/Android SDK；聚合门禁一次跑通且与 CI 同命令；脚本参数与文档一致 | 否 |
| T46 | 品牌唯一源：收件槽图标 32px 小尺寸重绘与多尺寸导出源；README 首图/旧截图重拍、旧霓虹海报移历史或删引用 | P1 | M | B5.5；ux1/20；parity11 | `GD/brand/gazedrop.svg` 与新增多尺寸源/导出脚本（`GD/brand/`）；`GD/README.md`（首图引用 7/9）；`GD/docs/media/`（旧海报、paired-file-companion 空徽章图） | E | 16/32/48/1024 预览目视小尺寸可辨；新 README 首图来自当前白窗 head（依赖 T18/T29 后重拍）；旧 IP 海报无引用且复扫干净 | 否（重拍截图随 T12 素材） |
| T47 | 原生页眉品牌标与启动器图标锁版（页眉从纯文字改为收件槽标） | P1 | S | ux1；parity11 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/GazeDropHudScreen.kt`（页眉 142）；`GD/android/app/src/main/res/drawable-xxxhdpi/gazedrop_launcher_foreground.png`（由 T46 源导出）；`GD/android/app/src/test/kotlin/dev/gazedrop/xr/brand/LauncherIconTest.kt` | A | 页眉截图含新标；LauncherIconTest 与图标像素 CI 绿；32px  launcher 目视不糊 | 否 |
| T48 | 六区合流全量门禁与集成验证 | P1 | M | 全部 P0/P1；arch 全量 | 集成分支合并 A-F；运行 T45 聚合门禁与 CI；冲突按第三节接缝规则处理 | 集成（F 牵头） | 合并 head 上 Go（含 race）、Web 33+、Android 51+、lint、assembleDebug、Python 脚本测试、零泄漏审计、CI 全绿；集成记录归档 kit `docs/iterate/` | 否 |
| T49 | 头显胶囊空间卡与凝视+捏合同意派发 UI | P2 | L | B5.2；parity14/22 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/GazeDropCapsuleInspectorWindow.kt`（改造为胶囊卡）；新增 `ui/capsule/` 组件 | A | 胶囊列表/详情/同意派发 Compose 测试与截图；与 T43 契约联调；真机演示随 T12 之后补验 | 是 |
| T50 | 投送后空间内预览消费：图片缩放、PDF 顺序翻页断点续读、SBS/3D 视频播放 | P2 | L | parity6/21；OS6 探索 | 新增 `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/viewer/`（图片/PdfRenderer/VideoMaterial）；`ui/SavedExcerpts.kt` 扩展 | A | 三类查看器构建与 JVM/离屏测试；大文件分页与断点；真机预览留证 | 是 |
| T51 | 已存摘录删除与管理 | P2 | S | 评审次24；parity6 | `GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/SavedExcerpts.kt`；删除接口由 B 区 `state/GazeDropController.kt` 提供（接缝） | A | 删除确认/列表刷新测试；与摘录存储一致；B 侧接口有单测 | 否 |
| T52 | 手部追踪拖拽投送：捏起文件卡拖向空间接收槽、松手投送 | P2 | L | parity23 | 新增 `GD/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/HandDragTransfer.kt`（HandTracking/InteractionKit）；`spatial/StageMarkScene.kt` 槽位 | A | 编译与命中几何单测；真机捏合拖拽投送留证（依赖头显手部追踪能力与预约） | 是 |
| T53 | 数据面载荷加密（先裁决是否在参赛窗口做，再按契约跨层实现） | P2 | L | M6；arch22；parity9 | `GD/proto/gazedrop.proto`；`GD/daemon/internal/transfer/`、`GD/daemon/internal/handshake/`（复用 X25519 会话密钥）；`GD/android/.../network/FileTransferWire.kt`、`LanTransport.kt`；`GD/web/src/api/` | C（契约与 Go 主责；B/D 按契约后续波次） | 加密往返/篡改检测单测；与四符号 SAS 的关系写入协议文档；若不做则由用户书面接受「可信本地链路 + 加密隧道」威胁模型并在 README/隐私口径如实说明 | 否 |

### 来源覆盖对照（证明四份侦察无遗漏）

- `arch.md` 29 条：1-5 架构/测试/安全骨架 → 第一节现状；6-11 构建测试基线 → T45/T48；12-13 PR 与提交脉络 → 第一节/T44；14 独立验收证据 → 第一节/T12；15-18 生命周期与清理强项、仓外 LaunchAgent/分发缺口 → 现状保留 + T10 + 第五节；19 取消缺口 → T37/T38/T39；20 G1/G2 → T01/T02/T03；21 G3 → T04；22 明文 → T53；23 监听/限流/设备名 → T41；24 落盘安全 → 现状强项（T48 守回归）；25 权限/隐私/名称 → T06/T09；26 IP 改名 → T05；27 签名/素材 → T08/T11；28 真机缺口与图标缺陷 → T12/T13/T33/T46/T47；29 总判断与评论线程 → T44/T48。
- `ux.md` 20 条建议：1→T46/T47/T07；2→T11；3→T06；4→T13/T32；5→T15；6→T16/T17；7→T23；8→T18/T19；9→T20；10→T21/T22；11→T24/T25；12→T26；13→T27；14→T28；15→T29（单位进制归 T25）；16→T30；17→T31；18→T32；19→T34/T42；20→T05/T43。
- `parity.md` 25 条：A1→T13；A2→T14/T15；A3→T10；A4→T21；A5→T36；A6→T50/T51；A7→T37/T38/T39；A8→T02/T03/T40；A9→T04/T41/T53；A10→T24/T25/T29；A11→T05/T46；A12→T06/T07/T08/T11；A13→T12/T13；A14→T43/T49；A15→T16/T27/T35/T42；B16→T13；B17→T29/T34；B18→T32/T26；B19→T27/T35/T13；B20→T31；B21→T50；B22→T43/T49；B23→T52；B24→T35/T21；B25→T33/T12（双头显互传列为 T12 可选验收项）。
- `release.md` 23 条：1-2 PR/测试计数 → T44/T48；3 README/审核复现 → T10；4-5 四个合并门禁 → T01-T04；6 测试厚度 → T48；7 旧 Release → T05/T10 与 U9；8 名称不一致 → T06/T07；9-10 IP 改名与定名 → T05 与 U1；11 签名 → T08 与 U3；12 隐私 → T09 与 U5；13 控制台主体字段 → 第四节 U4/U6/U7；14 媒体硬规格已过 → T11 保留规格核对；15 素材必改 → T11；16 伴侣通道 → T10 与 U9；17-20 真机基线与 30 分钟 → T12；21 关键日期 → 文首时间锚点与第四节；22 用户本人事项 → 第四节 U1-U11；23 建议闭环顺序 → 第三节波次。

## 三、工作分区说明（A–F，文件范围互不重叠）

六个分区对应六个代理在各自 git worktree 并行开工。所有路径相对于 GazeDrop 代码仓库根（即 PR #1 所在仓，分支基线 `2693df6`）；本看板仓（pico-space-pro-kit-claude）内只新增 `docs/iterate/gazedrop-*` 清单文件，由 F 区统一写入，避免与兄弟主题 backlog 冲突。

- **A 区 — Android 原生 UI / 空间交互 / 资源**：`android/app/src/main/kotlin/dev/gazedrop/xr/ui/**`、`spatial/**`、`platform/**`、`graphics/**`、根文件 `GazeDropSpatialApp.kt`；`android/app/src/main/res/**` 与 `android/app/src/main/AndroidManifest.xml`；测试 `android/app/src/test/kotlin/dev/gazedrop/xr/{ui,spatial,platform,graphics,brand}/**`。负责任务：T06、T13、T15、T16、T18、T20、T21、T23、T24、T26–T36、T38、T47、T49–T52。
- **B 区 — Android 传输核心 / 状态 / 密码 / 模型**：`android/app/src/main/kotlin/dev/gazedrop/xr/network/**`、`state/**`、`crypto/**`、`model/**`；测试 `android/app/src/test/kotlin/dev/gazedrop/xr/{network,state,crypto,model}/**`。负责任务：T03、T14、T22、T37、T40，以及 T51 所需的删除接口（在 `state/` 内新增方法，不改 A 区文件）。
- **C 区 — Go 守护进程 / 协议 / MCP**：`daemon/**`（含 `cmd/`、`internal/` 全部包与 `go.mod`）与 `proto/**`。负责任务：T01、T02、T04、T41、T42、T43、T53（契约与 Go 主责）。
- **D 区 — Web 伴侣**：`web/**`（`src/`、`public/`、配置与测试；不提交 `dist/`、`.capture-out/` 产物）。负责任务：T07、T17、T19、T25、T39。
- **E 区 — 品牌改名 / 文档 / 素材 / 隐私文案**：并行期独占 `brand/**`、`docs/**`（GazeDrop 仓内）、`README.md`、`skills/**`、`android/app/src/main/kotlin/dev/gazedrop/xr/i18n/**`（零引用旧文案死文件）；仓外商店素材目录（详情图/海报/视频/隐私草案，路径见私有笔记）的重做与替换。负责任务：T05（Wave 0，见下）、T09、T11、T46。
- **F 区 — 发布工程 / 签名 / 打包 / CI / 脚本 / 验收编排**：`Makefile`、`.github/**`、`scripts/**`、`android/app/build.gradle.kts`、`android/vibelab.yaml`、新增 `android/keystore.properties.example` 与 `packaging/**`；本看板仓 `docs/iterate/gazedrop-review-notes.md`、`gazedrop-device-acceptance.md`。负责任务：T08、T10、T45，并牵头 T12、T44、T48 三个集成任务。

**并行与接缝规则**

1. **Wave 0 改名先行（T05）**：T05 是跨层机械改名，由 E 区在集成分支上单独成组执行（文件/类/资源改名 + 旧词替换，JSON 键、HTTP 路径、proto 字段编号不变），跑完全量门禁后，A–F 六个 worktree 一律从改名后的基线切出。并行波次中 E 不再改动 A–D 范围内的代码文件，因此六区改动文件零重叠。
2. **跨层契约先行**：T02/T03 的回执语义以本清单描述为准（决定持久化独立于配对 TTL、保留期 24h、HMAC 校验不变），C 与 B 可并行；T14 的信任库接口在 B 区，T15 只调用既有/约定方法；T37 提供取消句柄，T38 只接 UI；T43 的胶囊 Bundle 结构先定字段，T49 按契约渲染；T53 若启动，C 先落协议与 Go 实现，B/D 在后续波次按同一契约改。
3. **资源交接**：T46/E 产出的图标 SVG 与多尺寸 PNG 源放在 `brand/`，T47/A 负责导出到 `android/app/src/main/res/` 并维护像素测试；F 的 `scripts/test_icon.py` 只读校验 A 区资源，不产生冲突。
4. **集成阶段**：T12/T44/T48 不是第七个分区，由 F 牵头在集成分支合并；冲突只允许在接缝契约内解决，任何跨区文件修改回流原分区代理。每个分区完成标准：本区定向测试/截图通过 + 对应 CI 作业命令本地复跑留痕。
5. **建议波次**：第 0 波等 U1 定名后立即做 T05；第 1 波六区并行 P0 代码门禁（T01–T04、T06–T10）与 U2–U10 用户事项并行；第 2 波 P1 体验/可靠性（T13–T47）；第 3 波 T12 真机战役暴露的缺陷按分区快速回流，同时 E 用最终签名包画面完成 T11；T48 全量门禁后由用户执行 U11 对外提交。按 12-19 截止倒排，商店提审材料（T09/T10/T11 + U4/U5/U7）应在 12-13 前就绪，给 7 个工作日审核留余量。

## 四、必须由用户本人做的事项

以下事项涉及身份、凭据、对外提交或拍板，代理只能准备材料与草稿，不能代行（对应 release 侦察第 22 条与意图 R3/R7）：

- **U1 定名与改名授权**：拍板原创替换名——扫描层候选「光鉴 / OptiScan」（备选「瞳鉴 / PupilScope」，第 9 类商标需检索），接力层/产品副标题候选「接力 / Relay」「对视快传 / RelayLink」（备选「心递 / MindRelay」）；授权 T05 全仓改名与 T11/T46 像素素材重做。看板排期要求 12-12 前定名。
- **U2 参赛合规核查**：以主办方关联方员工身份参赛/上架前的利益冲突（COI）与外部参赛合规核查，决定以个人身份还是主体身份参赛。
- **U3 发行签名 keystore**：生成并离线保管长期发行密钥库与密码（含备份），供 T08 写入不入库的 `keystore.properties`；注意包名首次上传后不可改、后续更新必须同签名且 versionCode 递增。
- **U4 开发者控制台主体**：完成 PICO 开发者组织认证；确定开发者名称与发行商名称（各 ≤50 字符）；准备验证码绑定的客服/隐私邮箱、开发者网站。
- **U5 隐私政策定稿与上线**：填实法定运营主体名称、隐私邮箱、生效日期、SDK 清单、适龄政策、通知渠道等占位；补眼动权限、深链、数据存储地点；发布公开可访问的 HTTPS 中文页（海外另备英文与 IARC 材料）。
- **U6 平台口径确认**：向受理方确认纯局域网 P2P 应用的备案口径（能否选「单机应用」）、国区分级（8+/12+/16+ 待评定）、应用轨道与版权字段（实际使用 Spatial SDK 且 Manifest 含 3D 图标声明时，软件版权选填、详情图默认横屏、Space Pro/Swan 分层图标必填）。
- **U7 赛事报名**：提交真实姓名、报名手机号、微信、邮箱、团队信息并接受条款与使用许可；当前无任何报名回执；截止 2026-12-19 09:00。
- **U8 约真机时间**：约出头显调试时间（近期设备用于三屏；12-04 至 12-18 的周五至周日有可选真机调试预约），在场完成 T12 同版端到端与 30 分钟验收，并补录 T11 所需最终签名包真头显画面。
- **U9 对外发布通道**：授权并执行当前版 macOS 伴侣的公开下载（新 Release 或个人下载页，含版本与安装步骤）、旧 Release 加取代说明；决定本地 Vibe Lab 导出 bundle（仅存本地 git bundle、未推任何评审可读仓库、未正式提交）的推送与发布路径。
- **U10 对外写授权**：授权 T44 的 PR 标题/正文更新与机器人评论回复，以及控制台上传、重名校验、分层图标预览、赛事/商店最终提交等一切对外动作。
- **U11 素材授权确认**：确认海报所用公共领域沙丘照片的发行权凭证；T34 新增音效/触感音频须使用可商用素材或自合成。

## 五、不确定与待核

1. **改名新名与商标**：U1 未定前 T05 不能开工；候选名的第 9 类商标检索、与现有产品重名情况待核（映射方案见 `docs/IP_RENAME_MAP.md`）。
2. **第二台头显**：双头显互传与空间互见接收槽（B5.1 双头显形态、Flow 4）从未双机验证；T12 已将其列为可选验收，需 U8 约机时确认可用设备数量。
3. **仓外安装器来源**：本机已有真实长驻伴侣以三个用户级 LaunchAgent + 版本化 Releases/Backups/Logs/State 布局运行，这套打包/安装器不在 GazeDrop 仓内，仓内 `scripts/gazedrop-up.sh` 布局与之不同；其源码与构建位置待核（见私有笔记），T10 需先决定复用该布局还是在 `GD/packaging/macos/` 新建可复现打包。
4. **G1 产品口径**：代码锚点与逻辑已经逐行复核，T01 的 G2 评审含独立复现；本清单写作代理未重跑动态复现，T01 回归测试可兜底。G1 修复后是否仍允许「会话过期后的批准写盘」需产品确认：T02/T03 按「决定与回执持久可查」实现，若要求过期即拒绝，需在 T03 增加拒绝路径与文案。
5. **加密范围裁决**：T53 数据面载荷加密工作量跨三端且临近截止；当前威胁模型声明可信本地链路并建议使用已加密隧道。是否在参赛前实现，需用户裁决；若延后，须在 README 与隐私口径中如实说明链路保护方式。
6. **平台依赖项**：备案口径、分级、主体认证、隐私页域名均依赖平台受理与用户材料（U4-U6），代理无法闭环；商店审核约 7 个工作日，时间上是关键路径。
7. **测试计数口径**：PR 正文测试数（Android 30/33/51、Go 120/147/155、Web 18/21/33）对应不同 revision 的追加段；以 T48 在最终合并 head 的复跑为准（侦察当日本机基线：Android 51 tests、Web 33 用例、Go 77 个 Test 函数且 CI 跑 `-race`）。
8. **进度风险**：距截止约 15 天，T05/T08/T10/T11/T12 均为 L 且 T12 依赖约机；建议 12-13 前备齐商店材料先提审/按赛事可重复提交机制占坑，以最后有效版为准。
9. **基线漂移**：本清单基于 2026-12-04 四份侦察与 HEAD `2693df6`；各代理开工前先核对 PR head 与 `docs/handoff/reviews/gazedrop-1.md` 对应版本，若基线前进则先 rebase 并复跑定向门禁。
10. **素材许可**：除 U11 照片外，T16/T29 新增矢量符号、T34 音效、T11 重做图中使用的字体/音乐/图标均需核对许可并纳入零泄漏与资产许可审计。
11. **脱敏声明**：本文件为公开可发布版本，不含网络 IP 地址、设备序列号、凭据/令牌值、内部主机名或群名、人名；侦察中的绝对路径、证书/APK 摘要前缀与内部协作细节保留在私有侦察材料与私有笔记中，需要时按「见私有笔记」处理。基线代码里残留的第三方 IP 派生词仅出现在个别当前文件名锚点中（T13/T32 引用的 Stage 屏幕文件），它们正是 T05 的改名对象；Wave 0 完成后，本清单与各 worktree 一律以改名后的路径为准。

---

本清单由写作代理合并 `arch.md`、`ux.md`、`parity.md`、`release.md` 四份只读侦察生成；所有任务均可在 GazeDrop 仓库按第三节分区直接开工，验收命令与证据锚点已在表内给出。
