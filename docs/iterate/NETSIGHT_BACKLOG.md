# NETSIGHT_BACKLOG — NetSight（PICO 空间「配对电脑指标小窗」）可直接开工待办清单

- 生成日期：2026-12-04。合并来源：同次只读侦察 `arch.md`（架构与构建现状 30 条）、`ux.md`（界面与交互 20 条建议）、`release.md`（发布与验收就绪度 29 条）、`android-test.log`（Android JVM 测试复跑成功日志）；并回读核对了看板仓 `docs/handoff/reviews/netsight-1.md`（四份评审合并报告：阻断 B1–B6、主要 M1–M10）与 `docs/handoff/MASTER_BACKLOG.md`（T40–T43）。
- 源文件缺口：任务指定的 `parity.md` 在侦察目录 `recon/netsight/` 下不存在（同批其他应用目录有 `parity.md`，但均未涉及 NetSight）。跨端对齐维度已从三份报告与合并评审补入（三端文案源漂移、授权 scope 契约不对等、图标资源双源、设置页行为差异、测试覆盖不对等）；若日后补出 NetSight parity 报告，按第五节「待核」增量复核。
- 公开可发布：本文不含 IP 地址、设备序列号、内部主机名或群名、人名、令牌；代码路径一律使用 NetSight 单仓（公开仓库 PR #1 所在仓）内相对路径；内部 QA 证据树与私有修复素材位置只写「见私有笔记」。
- 编号规则：T01 起顺序编号；P0 = 合并/提交阻断或关键路径（安全、合规、媒体隐私、签名、真机证据、路线决策）；P1 = 核心体验与工程收口；P2 = 增强与空间能力远期项。工作量：S ≤ 0.5 天；M 1–2 天；L ≥ 3 天或跨多文件。
- 并行方式：A–F 六个分区文件范围互不重叠（见第三节），可各开一个 git worktree 同时开工；跨区契约（撤销路由、403 错误体、版本常量、文案 key）在任务卡中约定，集成阶段统一合并。

## 一、现状一页纸

### 1. 做到哪（底座可用，勿重造）

1. **三端一桥 monorepo 工程成熟、CI 在 PR 头全绿**：`android/`（Kotlin + Compose + PICO Spatial BOM 6.3.4，Gradle 8.13/AGP 8.13/JDK21，minSdk 32/target 35，仅 arm64-v8a，versionCode 2/0.2.0）、`bridge/`（Go 1.26 模块、约 1.68 万行含测试、12 个 internal 包、启动注册 12 类适配器）、`web/`（React 19 + Vite 6 + TS 5.7 + Vitest 3 + WebSpatial 2.0）；`Makefile` 统一 test/build/release/lint/audit。CI 四作业（Go vet + `-race` + 四平台交叉编译、Web typecheck/vitest/build、Android test/lint/双 APK/16KB 对齐/ABI/图标闸门、Zero-Leak 与技能卫生审计）在 PR #1 头均 SUCCESS。
2. **本机复跑证据一致**：Go `vet`/`test -count=1` 12 包全 ok、`build` 成功；Web 6 个测试文件 32/32 通过、`tsc --noEmit` 0 错；Android `testDebugUnitTest` BUILD SUCCESSFUL（6 类 25 测试 0 失败，含本次 `android-test.log`）；`zero_leak_audit.py` 187 文件通过。工具链（Go、Node、JDK21、Android SDK 35、Gradle 缓存）齐备。
3. **产品主线已收敛为「只读配对电脑小窗」且数据为真**：应用根只挂浅色 sage/森林绿面板——原生 `android/app/src/main/kotlin/dev/netsight/mr/ui/ComputerPanel.kt`（约 568 行）、Web `web/src/ComputerPanel.tsx`（约 312 行）+ `web/src/bridge/host.ts`（156 行）+ `web/src/styles/computer.css`（158 行）；桥新增 `GET /api/v1/host` 并强制 `host:read` scope；Android `HostMonitor` 7s 超时、禁重定向、取消即 `call.cancel()`。QA 在 Windows 11 上的三笔读数与系统独立计数器吻合（对照表与回放截图见私有笔记），非 mock 路径。
4. **安全底座有实处**：配对 token 走 EncryptedSharedPreferences（AES256-GCM），纯 JVM 测试回退内存、`toString()` 脱敏；`network_security_config.xml` 全局禁明文、仅放行环回主机名；桥凭据目录 0700/文件 0600；业务路由除 health/pair 外均需 Bearer；环回自动配对有 loopback+Origin 双校验；claim 有失败限流；桥信号 context + 5s 优雅退出、WS 三选退出、扫描四探针 12s 封顶等并发生命周期规范。
5. **面板达到可用工具下限**：中英双语、按钮 56/60dp 命中、焦点管理、reduced-motion/forced-colors 处理、配对/断线/迟到回执 12 个 Web 组件测试；图标三层 1024² 与 SDF 资产在仓并接入启动器；PR #1 正文质量高（真实采样对照、测试数、APK 哈希前缀、6 张媒体、完整 Verification），PR 状态 OPEN/MERGEABLE。

### 2. 哪里不行（按阻断程度排序）

1. **合并评审 6 个阻断项在 PR 头仍在**：B1 把 403 误判「配对过期」并清会话跳配对页（双端）；B2 客户端不校验响应 scopes，旧版伴侣签发的 7 天全权限 token 被静默落盘；B3「解除配对」只清本地、桥无撤销路由、token 最长 7 天有效；B4 新面板无 `BackHandler`，头显手柄 Y/B/系统返回在子页面直接退出应用；B5 首跑链路三方不一致（裸环回被强制 HTTPS、LAN 明文被策略拦截、主 CTA 硬编码环回地址依赖未说明的反向隧道、零设备引导缺失）；B6 PR 头无对应头显实测，三张面板截图与更早提交字节相同、不代表当前 head。
2. **安全暴露面未收口**：桥默认监听全网卡明文 HTTP 且非空 `-listen` 默认值静默覆盖配置文件；CORS 默认 `*`；mDNS 默认广播；6 位配对码明文进启动日志；媒体/WS 接受 `?token=` 查询参数；公开 health 返回主机名；响应缺安全头；Windows 状态文件只有 Chmod 只读位、无 ACL/DPAPI；配对限流为全局桶、配对码无轮换。
3. **IP 合规 P0 未执行**：按看板词表在 PR 头复扫，第三方派生品牌词命中约 161 行/31 文件（含中文异体、CSS 主题 id、测试断言、README 双语标题、参赛 KIT、Release 标题）；新面板四文件 0 命中，命中集中在不可达旧 HUD 与公开文案。原创改名映射与候选名已就绪但仓内无改名提交。
4. **公开媒体与隐私资产有在线泄露**：README 首图动图首帧含未打码的真实人名设备名（同一 blob 在 PR 头、main 与历史 tag 中）；v0.2 Release 演示视频前两帧含同样设备名且仍公开可下载；备好的打码动图提交与干净视频仅存于本地私有分支/私有笔记，未推送未替换；Git 历史/tag/缓存中的泄露需用户决策是否改写。仓内无 `PRIVACY.md`，双语隐私政策草案只在看板仓且主体/邮箱为占位符；旧 PNG/横幅烤入旧品牌像素，二进制无 OCR 审计闸门。
5. **发布工程不达提交标准**：release 块硬编码复用 Android Debug 签名、debug/release 均未开 R8；仓内无 keystore 配置；现有 APK 与 QA 固定包均为 Debug 证书；`android/vibelab.yaml` tags 为复数非法预设键、缺商店详情字段，检查器 PASS 2/WARN 4/FAIL 5（四项结构 FAIL 疑似检查路径应传 `android/`，待重跑）；缺 4–7 张 2560×1440 详情截图与真机商店视频，宽横幅 3.39MB 需压缩。
6. **两代 UI 并存、产品叙事分裂**：旧 v0.2 全功能 HUD（`NetSightHudScreen.kt` 约 1708 行、`NetSightViewModel.kt` 约 1464 行、`OnboardingWizardView.kt` 约 1246 行及 Web `App.tsx` 等约 6.5k 行）无任何调用点但仍编译、测试、打进 APK，并承载大部分品牌词与共享 token store；README 主体与参赛材料仍主推旧深色赛博 HUD，用户装到的浅色小窗与宣传完全是两套世界。路线决策（看板 T40：B 诚实收敛为电脑面板+LAN 雷达并归档旧码 / C 面板底座+MR 双入口）悬置，直接决定 PR 合并范围。
7. **新面板 UX 粗糙且空间能力零接线**：标题字重失控与窄窗孤字换行；字阶单一、近黑超粗；同一百分比两套仪表、表格迷你条退化为下划线；断线提示是泥红长句、无 alert 角色与具体动作；连接页动作层级混乱、「取消」行为不符、大片空白；nav 地标错标、语言切换无图标；窄窗头部换行、sticky 缝隙穿字、粗滚动条；历史表一屏仅 4–5 行；设置页裸露主机地址、玻璃开关语义反向、破坏性操作同级；旧 HUD 是描边平涂调试风而非液态玻璃；多窗口/眼手输入/空间音频/深度锚点四大空间能力均在不可达旧栈中。
8. **真机与性能证据缺口**：当前 head 无头显实测回执（QA 固定侧载包停在更早提交且 `physicalPicoTestForThisBuild=false`，设备回执 `deviceUIStarted=false`）；PXRC 帧率/热稳/45 分钟无崩溃/冷启动/系统键无数据；手眼追踪权限是否需 Manifest 显式声明待真机确认；M3 采样锁最坏约秒级队头阻塞为测算值待压测。
9. **时间窗紧**：Space Program 提交截止 2026-12-19 09:00，线下真机测试窗 12-04 至 12-18；侦察日距截止约 15 天，且有雇主利益冲突核查、开发者账号、签名身份等多项本人授权门。

### 3. 用户明确不满意或点名的点（对应意图地图/评审编号）

- **「装到的和宣传的不是一个产品」**：README/参赛主视觉是不可达的深色战术 HUD，实际入口是浅色小窗——对应 `ux.md` 建议 1、看板 T40/T44 同类路线裁决、评审第 5 节。
- **「AI 味/同人 cosplay」、第三方 IP 派生命名**：旧品牌词与字形自相矛盾，是用户否定的风格来源，且比赛/上架有合规风险——对应意图地图 C4（第三方素材仅限非商用学习）、R8（参赛/上架须原创或可商用）、看板 W51、`IP_RENAME_MAP.md` P0。
- **「进去不知道干什么」（X9）**：零设备首屏约 10 个可交互元素、技术串（环回地址、服务类型）直接暴露、主 CTA 依赖未说明的隧道——对应评审 B5、`ux.md` 建议 7/17。
- **「黑线条边框、不打光」（X5）**：旧 HUD 彩色描边+平涂深蓝，缺液态玻璃/折射/高光——对应 `ux.md` 建议 12、意图 I1/I2/I5（大厂产品、纯白液态玻璃、无黑边、打光）、REQ6（liquid glass 统一）。
- **「无意义按钮全暴露」（X7）**：底栏四个不同层级开关等权平铺、状态靠边框颜色猜——对应 `ux.md` 建议 13、REQ1（三客户端生产级水准）。
- **地址/主机信息裸露与截图泄露（DoD14）**：设置页直接渲染主机地址、公开 health 回传主机名、对外图含真实设备名——对应评审 M10、`ux.md` 建议 11/16、意图 R3（外部发送前需预览授权）。
- **连接状态机不可靠、失败误清配对（REQ14「连接状态机与禁 Demo 回退」的 NetSight 形态）**：403 误判过期、scope 不校验、解除不撤销——对应评审 B1/B2/B3、看板 T43。
- **真机窗口 E2E 与截图视频证据（REQ2/REQ34/REQ44/REQ48）**：要求原生安装包上真机、多窗口+长稳、双语截图视频——对应评审 B6、release 第 20 条、意图 H1（截止窗口）、C5（头显多用途需约时间）。
- **参赛与雇主合规（R7）**：用户为平台方员工，带奖项赛事报名前必须完成雇主利益冲突核查——见第四节 U4。

## 二、待办表

> 「分区」对应第三节 A–F；跨分区任务在同一行列出分区，各分区只改本区文件。「真机」列：否 = 单测/构建/无头截图即可；是（PICO）/是（Windows）= 需对应实体留证，统一排入 T06/T32/T33 验收战役。所有外部写操作（推送、合并、发 Release、商店提交、PR 评论回复）均需第四节授权。

| 编号 | 标题 | 优先级 | 工作量 | 对应需求编号 | 涉及的目录或文件（NetSight 仓相对路径） | 分区 | 验收方式（测试或截图） | 是否需要真机 |
|---|---|---|---|---|---|---|---|---|
| T01 | 桥端会话撤销路由与配对生命周期收口：新增 `POST /api/v1/pair/revoke` 接 `RevokeToken`；重复认领按 client_name+平台作废旧会话；auto-pair 畸形 JSON 返回 400 且 `host_only` 默认 true（修 fail-open 全 scope） | P0 | M | 评审 B2/B3；看板 T43；REQ14 | `bridge/internal/server/server.go`（路由表、handlePairAuto）；`bridge/internal/pairing/pairing.go`（RevokeToken、claim 幂等、ExtractToken）；`bridge/internal/store/store.go`；`bridge/internal/server/server_test.go`；`bridge/internal/pairing/pairing_test.go` | A | `go vet ./...` 与 `go test -race ./...` 全绿；新增 revoke 后 token 失效、重复认领旧会话作废、畸形 body 400、auto 默认 host-only 用例；本地 curl 走查 | 否 |
| T02 | Android 面板安全状态机修复：仅 401 走「失效→清除→重配」，403 `insufficient_scope` 走独立「版本/权限不匹配」态并保留会话；解析响应 scopes，缺 `host:read` 标记 legacy 宽权限；解除配对前 best-effort 调 revoke；存储会话 origin 校验；轮询加代际标记、更换电脑表单打开时暂停旧 poller 且不覆盖编辑中地址 | P0 | L | 评审 B1/B2/B3/M6/M9；看板 T43；REQ14 | `android/app/src/main/kotlin/dev/netsight/mr/ui/ComputerPanel.kt`；`network/HostMonitor.kt`（新增 HostScopeMismatch 类型）；`model/NetSightModels.kt`（scope 模型校验）；`network/SecureBridgeTokenStore.kt`；`android/app/src/test/kotlin/dev/netsight/mr/network/HostMonitorTest.kt`；新增 `src/test/kotlin/dev/netsight/mr/ui/ComputerPanelStateTest.kt` | B | `:app:testDebugUnitTest` 全绿；新增 403 保留会话不跳 Pair、401 清除用例保留、宽 scope 标记/拒绝、revoke 失败不阻塞本地清除、无效 origin 不抛裸异常用例 | 否（真机终验并入 T06） |
| T03 | Web 面板同构安全状态机：401/403 分流与专用文案；pair 响应校验 scopes（无 scopes 按 legacy 处理，改掉「无 scopes 也接受」断言）；forget 前调 revoke；token 存储加固（sessionStorage/内存态+迁移时校验 scope）；stale 测试用 waitFor/多轮 flush 并做删守卫变异验证；补 Web 403 组件用例 | P0 | L | 评审 B1/B2/B3/M6/M9；看板 T43；REQ14 | `web/src/ComputerPanel.tsx`；`web/src/bridge/host.ts`；`web/src/components/__tests__/ComputerPanel.test.tsx`；新增 `web/src/bridge/__tests__/host.test.ts` | C | `npm test`（32+ 新用例）与 `npx tsc --noEmit` 全绿；mock 首读 403 断言会话仍在、页面不跳 Pair；401 清除用例保留；变异测试确认 stale 守卫有效 | 否 |
| T04 | Android 平台返回导航：`ComputerPanel` 加 Compose `BackHandler`，按页面/会话分发（History→Home；Settings→来源页；有会话的 Pair→Settings/Home；仅 Home 与无会话 Pair 允许退出）；Web 补 Settings/Pair 的 Escape 回退 | P0 | M | 评审 B4；REQ34 | `android/app/src/main/kotlin/dev/netsight/mr/ui/ComputerPanel.kt`；`web/src/ComputerPanel.tsx`（Escape 分支）；对应面板测试 | B、C | JVM/Web 测试覆盖各页面返回目标；代码核对 Manifest `enableOnBackInvokedCallback` 与 Compose BackHandler 一致；头显手柄 Y/B 逐级返回留证并入 T06 | 是（T06 统一执行） |
| T05 | 首跑连接链路修复：无 scheme 输入按主机类型补 scheme（环回主机名补 http、其余 https）；主 CTA 前 1.5–2s 探 `/api/v1/health`，失败显示「未检测到头显到电脑的通道」并给三条可复制路径（隧道工具/adb 反向/SSH 反向）；LAN 明文给出明确产品决策并落地网络安全配置或 TLS 选项；未配对时「连接设置」改名中性「设置」或按会话门控；首跑加「如何连接」帮助入口 | P0 | L | 评审 B5；`ux.md` 建议 7/17；REQ16；X9 | `android/.../network/HostMonitor.kt` 与 `HostMonitorTest.kt`（scheme 表驱动）；`android/.../ui/ComputerPanel.kt`；`android/app/src/main/res/xml/network_security_config.xml`；`res/values/host_panel.xml`、`res/values-zh-rCN/host_panel.xml`；`web/src/bridge/host.ts`、`web/src/ComputerPanel.tsx`（同构） | B、C | 裸环回/裸远程/显式 http/带端口表驱动测试双端全绿；连接拒绝专用态与帮助入口无头截图；文案中的隧道命令与 T26 文档一致；真机隧道链路并入 T06 | 是（T06 验证） |
| T06 | head 修复版真机验收战役（B6 证据门）：对 T01–T05 修复后候选包在实体 PICO Space Pro 走查首跑配对（中文）、Home 三指标与 GPU 缺测态、最近采样 12 条、Settings 透明/不透明两态、控制器 Y/B 逐级返回、文字按钮 gaze hover、头显↔Windows 直连读数；产出脱敏截图/录屏/JSON 回执与 `docs/DEVICE_ACCEPTANCE.md`，更新 PR 验证段草稿 | P0 | L | 评审 B6；release 第 20 条；REQ2/REQ34/REQ43 | 新增 `acceptance/runbook.md`、`acceptance/checklist.md`、`acceptance/evidence/**`（截图、录屏、回执）；新增 `docs/DEVICE_ACCEPTANCE.md`（本文件唯一归 F 的 docs 路径）；缺陷按分区回流 T02/T04/T20 等 | F | 清单逐项有证据文件与日期（设备型号/系统版本脱敏）；明确区分 head 真机、无头浏览器回放、旧构建截图三类证据；PR 描述更新为草稿，发送需授权 | 是（PICO + Windows，需用户预约头显） |
| T07 | T40 路线决策执行：按用户拍板结果处置旧栈——路线 B：把不可达旧 HUD/旧 Web 壳归档到独立分支或删除，恢复/接入 LAN 雷达发现入口（桥与 `LanRadarDiscovery` 代码仍在），统一营销与参赛口径，加「打包入口必须是 ComputerPanel」CI 守卫；路线 C：保留旧栈并按 T36 接为第二空间层 | P0 | L | 看板 T40；评审第 5 节；`ux.md` 建议 1/15；看板 W51 | D 区全部 legacy 文件（见第三节）；入口 `android/app/src/main/kotlin/dev/netsight/mr/NetSightApp.kt`、`web/src/main.tsx`；CI 守卫脚本需求提给 T27（`.github/` 归 E） | D | 路线 B：Android 25 测试、Web 32+ 测试、Go 全绿，APK 中旧类不再被入口可达（引用图核对），README/素材口径与入口一致；路线 C：T36 验收通过 | 路线 C 需要真机 |
| T08 | 第三方派生品牌词全量原创化改名：按看板仓 `docs/IP_RENAME_MAP.md` 映射一次性替换显示名（旧词表 → 原创「赛博光学/Cyber Optics」「都市霜白/Metro Frost」「光鉴/OptiScan」），覆盖 Kotlin 文案与标识符、中英 strings、Web i18n、CSS 主题 id、测试断言、演示脚本；补异体字扫描；跨区文件（`model/NetSightModels.kt`、`host_panel.xml`、README/docs）由属主分区按同一映射执行，D 负责全仓复扫 | P0 | L | `IP_RENAME_MAP` 1.1/1.3；意图 C4/R8；看板 W51；release 第 14-15 条 | D 区代码与 i18n/测试/脚本；B 区 `android/.../model/NetSightModels.kt`、`res/values*/host_panel.xml` 命中词；C 区面板内联 strings 若命中；E 区 README/docs/vibelab/素材随 T26/T28 | D（B/C/E 按映射改本区文件） | 词表（含异体字）全仓复扫 0 命中并留扫描输出；Go/Web/Android 测试与 tsc 全绿；改名前后截图对照；命名候选需用户确认（第四节 U3） | 否（画面内文字重建归 T28/T33） |
| T09 | 公开媒体隐私泄露处置：把已备好的打码 `docs/media/preview.webp` 修复合入 PR #1/main（本地修复提交在独立 redact 工作树，推送/合入需授权）；用备好的干净重编码视频替换 v0.2 Release 演示附件（前两帧含真实人名设备名）；对 `docs/media/` 全部图片与视频抽帧做 OCR/PII 复查，烤入旧品牌像素的 PNG/横幅重建或移除；把二进制视觉扫描纳入审计 | P0 | L | release 第 9-13 条；评审 4.5；DoD14；arch 第 28 条 | `docs/media/preview.webp`、`docs/media/optics-hud.png`、`docs/media/onboarding-stage0.png` 等；`README.md` 媒体引用；`android/assets/banner-wide-2560x1440.png`；新增 `acceptance/scripts/ocr_media_audit.py`（F）与 CI 接线（T27）；Release 资产为外部操作 | E（OCR 脚本归 F） | 全部图片/视频抽帧 OCR 对人名设备名与旧品牌词 0 命中；`zero_leak_audit` 与新二进制扫描通过；替换后公开 URL 与 Release 附件复核；历史改写决策见 U2 | 否 |
| T10 | 中英双语隐私政策入仓并完成托管对接：把看板仓 `docs/compliance/netsight.md` 中的双语草案落成 NetSight 仓根 `PRIVACY.md`（中文十节+英文全文），运营主体与联系邮箱占位由用户提供后替换；README 增加隐私章节与链接；核对条款与实际数据流（仅局域网/USB 与用户自有电脑伴侣通信、不收集个人数据、截图设备名打码）及 Manifest 仅 INTERNET 权限一致 | P0 | M | release 第 7-8 条；SUBMISSION_READINESS；PICO 隐私 URL 要求 | 新增 `PRIVACY.md`；`README.md`；`docs/` 合规说明；看板仓草案为只读来源 | E | 中英条款逐条对齐；隐私 URL 在大陆可稳定访问且主体与开发者认证一致（用户托管，第四节 U6）；提交表单 URL 字段可填 | 否 |
| T11 | Release 正式签名与构建收尾：release 块改为 `-Pvibelab.localDebugSigning` 开关条件启用 debug、默认 `assembleRelease` 产出 unsigned；支持从不入库的 `keystore.properties`/环境变量读正式 keystore；`.gitignore` 忽略 keystore；显式 v2/v3 签名并留 `apksigner verify` 证据；开启 R8 并补 PICO SDK/序列化 keep 规则（或随 T07 删除旧栈后开启）；Android versionCode 递增、versionName 升 0.3.0 | P0 | L | 评审 M7；release 第 18 条；合规 1.2 头号阻断 | `android/app/build.gradle.kts`；`android/app/proguard-rules.pro`（新增）；`.gitignore`；`android/gradle.properties`；`.github/workflows/ci.yml` 签名/构建作业；桥版本常量见 T19 | E | 本地 `:app:assembleRelease` 成功；临时 keystore 验证 v2/v3 签名与 `apksigner verify --verbose`；R8 后 Android 单测与 CI 绿；密钥与密码只能用户本人持有（U5） | 是（新签名包安装回归并入 T06） |
| T12 | `android/vibelab.yaml` 清单契约与商店字段修复：tags 改为恰好 1 个合法官方预设键；description 首行加参赛前缀；`ai_tool` 缩到 ≤10 字符；补 landscape/detail_images/`videos: []` 等商店字段；features/containers 口径与纯平面面板入口一致（或随 T07 路线调整）；以 `android/` 为工程根重跑 vibelab_check 清零结构类 FAIL | P0 | M | release 第 19 条；合规/vibelab 检查 PASS2/WARN4/FAIL5 | `android/vibelab.yaml` | E | 对 `android/` 目录重跑检查器，四项路径类 FAIL 确认消除、契约项 PASS；YAML 解析与字段长度脚本校验；结果留档 | 否 |
| T13 | 桥传输与响应安全硬化：`?token=` 查询参数仅限无法设头的 WS/MJPEG 端点并改短期一次性 ticket，`/api/v1/host` 等业务 API 拒绝 query token；所有 JSON 响应加 `X-Content-Type-Options: nosniff`、`Referrer-Policy: no-referrer`；公开 health 去掉 `hostname`/`bridge_id`（主机名只在认证 `/host` 返回或允许用户自设显示名） | P1 | M | 评审 M10；arch 第 22 条 | `bridge/internal/pairing/pairing.go`（ExtractToken）；`bridge/internal/server/server.go`（auth 中间件、writeJSON、handleHealth、WS/MJPEG 鉴权）；对应 server/pairing 测试 | A | 新增测试：host API 带 query token 被拒、WS ticket 一次性且短 TTL、安全头存在、health 无主机名字段；`go test -race` 全绿 | 否 |
| T14 | 监听面默认值加固：默认监听环回地址与默认端口；用 `flag.Visit` 判断 `-listen` 是否显式设置，未设置时尊重配置文件（修复 flag 默认值静默覆盖）；暴露 LAN 需显式监听参数或配置并打印醒目警告；CORS 不再默认 `*`，改为配置白名单（保留环回自动配对双校验）；mDNS 仅在监听非环回时广播；启动日志配对码掩码 | P1 | M | 评审 M1；看板 T43；arch 第 23 条 | `bridge/cmd/netdeck-bridge/main.go`；`bridge/internal/config/config.go`；`bridge/internal/server/server.go`（CORS）；配置示例与 `docs/PROTOCOL.md` 说明（文档改动归 T26） | A | 本地起服务核对：默认仅环回可达、配置文件 listen 生效、显式 LAN 有警告、CORS 白名单外被拒、日志无明文码；新增配置/flag 测试 | 否（LAN 真机路径随 T05/T06） |
| T15 | 缺测指标不得伪造：CPU/内存采样 `Available=false` 时省略键或写 null，不再把 0/100 自信写入 engine device node 与 `/api/v1/devices`、WS 帧；Linux 缺 `MemAvailable` 时返回零值且不计算 100% | P1 | S | 评审 M2；仓库「NEVER fabricate」契约 | `bridge/internal/telemetry/telemetry.go`；`compute_windows.go`；`compute_nonwindows.go`；`bridge/internal/actions/engine.go`（指标映射）；telemetry/engine 测试 | A | 新增单测断言缺测时 device node 无 `cpu_percent=0`/`ram_percent=100`、面板 `available=false` 路径不变；Go 全量测试绿；Windows 真实读数回归随 T06 | 否（Windows 读数 T06 复核） |
| T16 | 采样锁粒度收窄：`Collector.mu` 只保护缓存读写与 TTL；CPU 区间状态用独立锁或 singleflight；`system_profiler`/子进程采样移到锁外；`lastSample` 在采样完成时盖戳；补并发采样测试与基准 | P1 | M | 评审 M3；arch 第 30 条 | `bridge/internal/telemetry/telemetry.go` | A | `go test -race` 新增并发 SampleHost 用例；基准给出缓存未命中并发 p50/p95，确认不再跨整段扇出持锁；最坏阻塞实测数据写入验收记录 | 否 |
| T17 | 配对限流与码生命周期：失败计数按源 IP 分桶并保留较小全局上限（修复全局桶可被 LAN 对端压满）；配对码到期前自动 `RotateCode` 并输出新码或提供本地查看方式；核实显式 `--pair-code` 固定码是否受 TTL 拦截并补测试；日志掩码 | P1 | M | 评审 M5 | `bridge/internal/pairing/pairing.go`；`bridge/cmd/netdeck-bridge/main.go`；pairing 测试 | A | 测试：单源 12 次错码不再锁死其他源、分桶窗口恢复、到期轮换触发；429 演练脚本留输出 | 否 |
| T18 | Windows 状态文件保护：会话/凭据文件在 Windows 上用限定当前用户的 DACL 或 DPAPI 保护（Go Chmod 在 Windows 只切只读位）；文档写明状态目录含凭据、勿同步/备份到云盘 | P1 | M | 评审 M10；arch 第 22 条 | `bridge/internal/store/store.go`；新增 `bridge/internal/store/store_windows.go`、`store_other.go`（构建标签）；store 测试；文档句交 T26 | A | macOS 下 store 测试全绿；Windows 交叉编译通过；在 Windows 伴侣机核对 sessions/credentials ACL 仅当前用户可读并留截图（见 T06  Windows 环节） | 是（Windows 伴侣机） |
| T19 | Bridge 服务版本常量与 Android 版本对齐到 0.3.0（本 PR 新增 `host:read` scope 与 `/api/v1/host` 协议面，旧客户端需可区分） | P1 | S | 评审 M7 | `bridge/internal/server/server.go`（`ServiceVersion`） | A | `go build`/测试通过；版本字符串与 T11 的 Android versionName 一致；`/health` 或版本端点返回新值 | 否 |
| T20 | Android 面板视觉与状态呈现打磨：建立字阶（标题 22-26/600、区块 17/600、正文 15-16/400-500、数值 30-34/600 tabular）；主色用深墨绿而非满压近黑；统一双端颜色 token（次级文字、字段底、分段绿）；百分比统一为带轨道细进度、去掉表格内「下划线」迷你条；历史行高压到 44-48dp；表头改用本地化 CPU/GPU 字符串；时间统一 `HH:mm:ss`；错误 Alert 加 `liveRegion=Assertive`；输入框加 1px 边框与强对比处理；非主按钮 hover 改为可见浅绿底+常驻淡 pill（修 M4 不可见 hover）；配对中加 indeterminate 进度；Settings 地址显示 host:port；打开 Settings 清 pairingError | P1 | L | `ux.md` 建议 3/4/5/6/10/19；评审 M4/4.1；REQ1/REQ9 | `android/app/src/main/kotlin/dev/netsight/mr/ui/ComputerPanel.kt`；新增面板 token 文件（如 `ui/PanelTokens.kt`）；`res/values/host_panel.xml`、`res/values-zh-rCN/host_panel.xml`；面板测试 | B | JVM 全绿；`android/app/build/visual/` 夹具在 320/348/360dp 前后截图对比（标题不孤字、仪表语义清晰、行密度提升）；hover 颜色对比度断言；gaze hover 真机效果并入 T06 | 是（gaze hover 终验 T06） |
| T21 | Android 连接页/设置页信息架构：只留一个主 CTA + 带 chevron 的次级「使用配对码」；修正「取消」行为（回 Home 而非打开设置）；零设备空状态加三步说明/连接示意图；nav 地标改通用「面板操作」；语言钮加 Globe 图标且缩为「EN/中」；头部 ≤360dp 时设置收纯图标；设置中主机地址脱敏（只显系统名或掩码，保留端口区分）；透明度开关改标「液态玻璃」且 checked=玻璃语义；「完成/更换电脑/解除配对」分组并落实 `DestructiveGap` 破坏性间距与视觉降级 | P1 | L | `ux.md` 建议 7/8/9/11；评审 4.1；X7/X9/DoD14 | `android/.../ui/ComputerPanel.kt`；`res/values*/host_panel.xml`；新增 `res/drawable/panel_globe.xml` 等面板图标；面板测试 | B | 交互测试覆盖取消回 Home、开关 aria-checked 语义、地址脱敏；连接页/设置页/窄窗截图；56/60dp 命中不回退；真机走查并入 T06 | 否（真机 T06） |
| T22 | Web 面板测试加固与细节修复：stale 响应用例 waitFor/多轮 flush 并变异验证；补 403 组件用例（与 T03 协同）；历史行 key 改用时间戳唯一值；表头用 i18n 的 cpu/gpu；透明度 switch 删除覆盖性 `aria-label` 改 `aria-labelledby`；按钮/输入最小尺寸提到 60px；`forced-colors` 下历史进度条加 outline/CanvasText；输入框加边框与聚焦环；核对生产 bundle 不含旧动作路径 | P1 | M | 评审 M9/4.2；REQ9 | `web/src/ComputerPanel.tsx`；`web/src/styles/computer.css`；`web/src/components/__tests__/ComputerPanel.test.tsx` | C | vitest 全绿且关键守卫有变异测试；`tsc` 0 错；forced-colors 与 320/348/940px 截图；`vite build` 产物 grep 旧 client 动作路径结论 | 否 |
| T23 | Web 面板排版、窄窗断点、统一仪表与紧凑历史：H1 窄断点降到 24-26px 并 `text-wrap:balance`；设备名两行均衡；状态列 nowrap+省略；建立与 Android 对齐的字阶/颜色 token；首页分段块与表格迷你条统一为带轨道连续细进度并保留 progress 语义；历史行高 44-48px、数值 15-16px tabular，或改 sparkline+紧凑列表；≤360px 头部图标化、头卡单行；细滚动条；消除 sticky 头顶部缝隙穿字 | P1 | L | `ux.md` 建议 3/4/5/9/10；REQ1 | `web/src/styles/computer.css`；`web/src/ComputerPanel.tsx`；ComputerPanel 测试 | C | Vitest+tsc 绿；320/348/360/940px 无头截图基线（可用 ego-browser/Playwright 夹具）前后对比；scrollY 到第 12 行的滚动高度显著下降；无横向溢出 | 否 |
| T24 | Web 连接页/设置页 IA 与断线 alert 卡：主 CTA+chevron 次级配对码、修正「取消」、空状态三步说明；nav 通用标签、语言钮 Globe 图标（复用 `components/Icons.tsx` 或 SpatialRail 既有 Globe）；地址脱敏+端口；玻璃开关语义修正；破坏性操作分组；断线提示改为带图标、浅告警底的 alert 卡（`role="alert"`），文案给具体下一步（打开电脑伴侣/检查通道），重试按钮置于卡内；术语去内部化 | P1 | L | `ux.md` 建议 6/7/8/11；X9/DoD14 | `web/src/ComputerPanel.tsx`；`web/src/styles/computer.css`；`web/src/components/__tests__/ComputerPanel.test.tsx` | C | 组件测试断言 alert role、具体行动文案、重试在卡内、取消行为、开关语义；连接/设置/断线保留读数三态截图（对照 QA 04 场景）；中英双语 | 否 |
| T25 | 旧 Android/Web 媒体与 WS 客户端的 query-token 路径处置：`NetDeckBridgeClient` 的 `buildAuthedMediaUrl` 与 WS URL 拼装、Web 旧 `bridge/client.ts` 随 T07 路线处理——路线 B 删除旧栈时本任务随删除关闭；路线 C 保留时改为 T13 的短期一次性 ticket 并补测试 | P1 | S | 评审 M10；arch 第 22 条 | `android/app/src/main/kotlin/dev/netsight/mr/network/NetDeckBridgeClient.kt`；`web/src/bridge/client.ts`；旧流/视频相关文件 | D | 路线 B：引用图确认无生产调用；路线 C：URL 不再带长期 token 的测试与协议解析测试绿 | 否 |
| T26 | 文档与技能叙事回归：README 首屏只放当前入口真实截图，把 Quick Start/构建/验证/Windows 运行段移出 `<details>` 折叠（折叠只留历史资料）；写明 5s 成功/10s 失败两档轮询、隧道命令、`-discovery=false` 真实语义；`docs/PROTOCOL.md` flag 表补 `--discovery`、补 `/api/v1/host`、`host:read`、`/api/v1/pair/revoke` 与 403 scope 语义；更新 `skills/netsight/SKILL.md` 的自动探测/一键配对过期叙述（保留仍有效的隧道与 403 排障段）；更新 `docs/CONTEST_SUBMISSION_KIT.md` 口径 | P1 | L | 评审 M8/B5；`ux.md` 建议 1/18；arch 第 30 条 | `README.md`；`docs/PROTOCOL.md`；`docs/CONTEST_SUBMISSION_KIT.md`；`skills/netsight/SKILL.md` | E | 文档内命令与 `--help`/实际参数一致（可脚本核对）；CI 技能卫生与 zero-leak 闸门绿；Markdown 链接检查；新契约与 T01/T05/T13 实现一致 | 否 |
| T27 | CI 与审计门禁加固、PR #1 讨论线程 triage：zero-leak 审计扩展第三方词表扫描与二进制/OCR 视觉闸门（对接 F 的 `ocr_media_audit.py`）；Windows 目标补 `-ldflags="-s -w"`；CI 增加 `windows-latest` 跑 telemetry 测试或把步骤如实改名 compile-only；补 Web 403/Android 面板测试到 CI 计数对账；对 PR #1 的 30 条 inline 评论与 3 条 issue 评论按当前 head 逐条 triage，产出 `docs/pr1-triage.md` 与回复草稿 | P1 | M | release 第 5/13 条；评审 M7/M9；arch 第 11 条 | `.github/workflows/ci.yml`；`.github/scripts/zero_leak_audit.py`；`Makefile`；新增 `.github/scripts/ip_word_audit.py`（或复用看板仓映射词表）；`docs/pr1-triage.md`（新） | E | CI 全绿；词表/图片闸门经故意植入样本验证能红；Windows 步骤语义与实际一致；每条评论标注 已修/本批修/不做/转 issue；回复发送需授权 | 否 |
| T28 | 成套商店素材与图标资产：生产 4–7 张 2560×1440 详情截图（来自 T33 真机/新面板画面，不得用渲染图冒充）与商店视频封面；宽幅横幅转 JPG 并压到单图 ≤2MB/5MB 规格；核对 Space Pro 分层图标（icon_bg/fg 等）资源缺口并补齐；面板内单色品牌 mark 由 B/C 自用新资源，启动器/商店沿用高质量 3D 分层图标 | P1 | L | release 第 19 条；`ux.md` 建议 16/19；合规 1.2 图标项 | `android/assets/**`（横幅）；`android/app/src/main/res/mipmap-**`、`drawable/icon_3d_layer_*`、`drawable/icon_3d_sdf_*`、`values/drawables_3d.xml`；`docs/media/` 合格入库图；`android/vibelab.yaml` 图片路径字段（与 T12 同区顺序） | E | 尺寸/体积/格式脚本校验通过；逐张目视+OCR 无旧品牌词与人名设备名；图标安全圆与分层校验；素材来源清单标注截图 SHA/日期 | 是（素材由 T33 真机拍摄） |
| T29 | v0.3.0 发布备料：全量干净构建（Android 双 APK、bridge 四平台含 Windows 二进制）、生成 SHA256 清单与双语 release notes（含安全修复、新契约、真机验收结论）；准备 GitHub Release 草稿与资产替换清单（含 T09 干净视频）；不执行发布 | P1 | M | 评审 M7；release 第 11/14 条 | `Makefile`；`docs/release-notes-v0.3.0.zh.md`、`.en.md`（新）；本地 `release/` 产物与校验清单 | E | 全新构建+全量测试留档；校验和可复算；release notes 每条对应 T 编号；Release 创建/附件替换/标题改名均需 U2/U3 授权 | 否 |
| T30 | 商店提交字段包与账号资质流程清单：产出中英商店描述、关键词、分类、IARC 说明、审核备注与可复现演示环境说明；列出 CN/Global PICO 开发者账号、组织认证、分发协议、运营主体、软著/App 备案、隐私 URL 的办理步骤与所需用户输入 | P1 | S | release 第 21/29 条；合规 | 新增 `docs/STORE_SUBMISSION_PACK.md`；与 `android/vibelab.yaml`、`PRIVACY.md` 交叉一致 | E | 字段与清单逐项有状态/责任人；所有账号操作标注「本人执行」；Agent 备料可直接粘贴 | 否 |
| T31 | 三端面板文案 key 对照表与一致性校验：以一份 key 表对齐 Web `ComputerPanel.tsx` 内联 strings、Android `res/values/host_panel.xml` 与 `values-zh-rCN/host_panel.xml`（旧 `NetSightI18n.kt` 随 T07/T08 处置）；英文单独调字号/断行；禁用主按钮旁补地址格式/6 位码内联校验提示；新增 i18n 一致性脚本/测试 | P1 | S | `ux.md` 建议 20；REQ9 | 新增 `docs/I18N_KEYS.md` 或 `scripts/i18n_check.py`；B 区 `host_panel.xml`、C 区 `ComputerPanel.tsx` 按表改字符串（属主分区执行） | E（表与脚本）；B、C 改各自文案 | 脚本断言三端 key 集合一致；Web i18n/面板测试绿；英文窄窗断行截图 | 否 |
| T32 | 真机性能、热稳与权限基线：在 T06 同窗口采集 PXRC 帧率/帧时间 p50/p95、温度曲线、45 分钟无崩溃、冷启动耗时、系统键行为；确认手/眼追踪权限是否需 Manifest 显式声明；补设备矩阵与型号/系统版本脱敏记录 | P1 | M | release 第 20 条；合规 PXRC 项；REQ48 | 新增 `acceptance/perf-baseline.md`、`acceptance/scripts/` 采样脚本、`acceptance/evidence/perf/**`；Manifest 权限结论若需改动提给 D（`AndroidManifest.xml` 归 D） | F | 输出含原始采样的基线报告；45 分钟 soak 无崩溃；权限结论有真机/文档依据；数据脱敏 | 是（PICO） |
| T33 | 商店真机截图与演示视频拍摄、脱敏导出流水线：按 shotlist 拍新面板小窗与空间悬挂画面；按一条故事线录 ≤3 分钟视频（打开→自动恢复配对→三项指标→最近采样→断线保留上次读数→重试恢复）；建立导出前脱敏/OCR 清单与脚本，产出可公开素材交 T28 入库 | P1 | L | `ux.md` 建议 16/18；REQ44；H1 | 新增 `acceptance/shotlist.md`、`acceptance/scripts/ocr_media_audit.py`、`acceptance/evidence/shots/**`、`acceptance/evidence/video/**` | F | 每张图/每段视频过 OCR 与人工双检（无 IP 地址、序列号、人名设备名、旧品牌像素）；故事线六段齐全；素材规格满足商店表单 | 是（PICO + Windows） |
| T34 | 验收证据归档与 PR 验证段更新草稿：汇总 T06/T32/T33 证据索引（每条含对应提交、日期、验收人角色、脱敏状态）；起草 PR #1 Verification 更新段，区分 head 真机证据、无头浏览器回放图、Dec-3 旧构建截图与 CI 结果；若设备窗口不可得，起草「head 原生 UI 未做设备验收」的显式声明 | P1 | S | 评审 B6；release 第 4 条 | 新增 `acceptance/INDEX.md`、`acceptance/pr-verification-draft.md`；`docs/DEVICE_ACCEPTANCE.md`（与 T06 同文件，F 区内顺序完成） | F | 证据索引可逐条打开；PR 草稿与证据一一对应；PR 更新/评论发送需授权 | 否 |
| T35 | 旧 HUD 液态玻璃材质与 Dock/Rail 层级收敛（仅 T07 选路线 C 时执行）：把 `ToolbarSurface` 的 PICO Thin 材质+渐变 facet+glint 推广到 HUD 卡片（描边改内高光、填充改半透明材质、投影分层）；底栏只留上下文主操作+「更多」，主题/音效收进图标工具区并统一 `aria-pressed`；Rail 统一 60dp 图标钮与真实品牌 mark；空白区补设备详情/分级指令 | P2 | L | `ux.md` 建议 12/13/14；REQ6；X5/X7 | `android/.../ui/NetSightHudScreen.kt`、`ui/theme/NetSightTheme.kt`、`ui/ToolbarSurface.kt`；`web/src/App.tsx`、`web/src/styles/tokens.css`、`web/src/styles/app.css`、`web/src/components/SpatialRail.tsx` 等 D 区文件；消费 T20/T23 建立的面板 token | D | 材质前后截图（含真机）；底栏动作面测试更新（每个入口有真实落地）；图标/状态色一致性检查 | 是（PICO 材质复验） |
| T36 | 空间能力接回主路径（路线 C 增量，对应比赛空间能力评分）：注册并接线多窗口（指标常驻玻璃窗 + 视频窗，复用 `VideoStreamWindowScreen` 与窗口 id）；把凝视/手势/手柄输入从旧 ViewModel 接到面板（0.42s/2.0s 凝视、1.5s 捏合破译参数复用）；空间音频要么把 `TacticalSfxEngine` 空间化要么默认关闭并明确为 UI 音；深度锚点绑定接回舞台；真机录屏兑现「注视设备→展开指标/画面」 | P2 | L | 看板 T41；`ux.md` 建议 15；赛道评分；REQ5/REQ15/REQ49 | `android/app/src/main/AndroidManifest.xml`；`ui/VideoStreamWindowScreen.kt`；`spatial/SpatialTrackingController.kt`；`audio/TacticalSfxEngine.kt`；`NetSightApp.kt`；`platform/**`；Web 旧空间壳接线文件（D 区） | D | 至少指标窗+视频窗多窗口真机录屏；凝视/捏合交互 JVM/组件测试；音频默认态与权限说明；T32 性能基线不劣化 | 是（PICO） |
| T37 | 协议生态补齐与 home-lab E2E（用户点名 HA/米家/Matter 方向）：新增 DLNA SOAP AVTransport/RenderingControl；AirPlay2 走 HAP 或文档化经 Home Assistant；docker-compose 起 HA + matter-server + 模拟 ONVIF/RTSP/DLNA/Cast 的 E2E；米家 token 工具与凭据处理；真实家庭设备联调需用户授权凭据与环境 | P2 | L | 看板 T42；arch 第 3 条适配器面 | `bridge/internal/adapters/**`（新增 dlna 等）；`bridge/internal/discovery/**` 如需；新增 `bridge/testdata/homelab/**`（compose 与夹具）；bridge 测试 | A | `go test -race` 与 compose E2E 全绿；协议解析/控制有夹具测试；真实 HA/米家跑通录屏（凭据不入仓、不进文档） | 是（Windows/Mac + 真实设备，需授权） |

### 任务与来源覆盖对照

- `arch.md` 30 条：模块/栈/CI/复跑（1-12）→ 现状一节与 T27；Git/PR 状态（13-15）→ T07/T09 与第四节；关键判断（16-20）→ 现状与 T01-T03/T20；风险 21→T01-T05；22→T01/T13/T25；23→T14；24→T04/T07；25→T11；26→T12/T28；27→T08；28→T09/T10/T28；29→T06；30→T26/T16；侦察边界（F）→ 第五节。
- `ux.md` 20 条：1→T07/T26；2→T08；3→T20/T23；4→T20/T23；5→T20/T23；6→T20/T24；7→T05/T21/T24；8→T21/T24；9→T20/T23；10→T20/T23；11→T21/T24；12→T35；13→T35；14→T35；15→T36；16→T06/T28/T33；17→T05/T07；18→T23/T33；19→T20/T28；20→T31。
- `release.md` 29 条：PR/CI/测试（1-5）→ 现状、T27；路线 T40（6）→ T07/U1；隐私政策（7-8）→ T10/U6；媒体泄露与修复（9-13）→ T09/U2；IP 改名（14-15）→ T08/U3；合规口径（16）→ U4；包名契约（17）→ 现状；签名（18）→ T11/U5；商店素材（19）→ T12/T28/T30；真机（20）→ T06/T32；账号资质（21）→ T30/U6；用户事项（22-29）→ 第四节 U1-U9；侦察边界（三）→ 第五节。
- 合并评审 `netsight-1.md`：B1→T02/T03；B2→T01/T02/T03；B3→T01/T02/T03；B4→T04；B5→T05/T26；B6→T06/T34；M1→T14；M2→T15；M3→T16；M4→T20；M5→T17；M6→T02/T03；M7→T11/T19/T27；M8→T26；M9→T03/T22；M10→T13/T18/T25；4.1/4.2 细节→T20/T21/T22/T23/T24；4.5 图片→T09/T33。
- 缺失的 `parity.md`：跨端对齐缺口已由 T02/T03（契约对等）、T04（返回对等）、T31（文案源统一）、T20/T23（视觉对等）、T21/T24（IA 对等）覆盖；补报告后需复核是否有遗漏条目。

## 三、工作分区说明（A–F，文件范围互不重叠）

六个分区对应六个可并行的 git worktree，基线统一为 NetSight 公开仓库 PR #1 当前头（侦察日 2026-12-04 核查工作树干净、特性分支与远端同 SHA；T07 路线决策若产生新基线，由集成代理统一重定基）。每个代理只改本区清单内文件；需要他区提供的接缝（接口、token、资源）在任务卡中写明，并行期不跨区改文件，集成阶段统一合并。所有路径均为 NetSight 单仓相对路径。

### A 区｜Bridge 后端安全 · 契约 · 遥测（任务 T01、T13–T19、T37）

目录与文件范围：

- `bridge/` 全目录：`cmd/netdeck-bridge/main.go`；`internal/server/**`（含 `server.go`、`server_test.go`）；`internal/pairing/**`；`internal/config/**`；`internal/store/**`（含新增 Windows/其他平台文件）；`internal/telemetry/**`（含 `telemetry.go`、`compute_windows.go`、`compute_nonwindows.go`）；`internal/actions/**`；`internal/adapters/**`、`internal/discovery/**` 及全部 `*_test.go`；`bridge/go.mod`/`go.sum`。
- 新增 `bridge/testdata/homelab/**`（T37 的 compose 与夹具）。

边界说明：A 区拥有全部服务端契约。T01 新增的 `POST /api/v1/pair/revoke` 与 403 `insufficient_scope` 错误体是 B/C 区 T02/T03 的对接契约，A 区先在任务卡中固定请求/响应 JSON；T19 的版本常量是 T11（E 区 Gradle）的对齐基准。`Makefile` 归 E 区，A 区需要的构建目标改动以接口清单交 E。

### B 区｜Android 新面板（Compose 客户端）（任务 T02、T04 的 Android 部分、T05 的 Android 部分、T20、T21）

目录与文件范围（精确到文件，`android/app/src/main/kotlin/dev/netsight/mr/` 下其余 Kotlin 归 D 区）：

- `ui/ComputerPanel.kt`；新增 `ui/PanelTokens.kt`（或同目录面板专属文件）与 `ui/ComputerPanel*Test` 所需的可测控制器。
- `model/NetSightModels.kt`（面板会话与 host 数据模型；其中若有旧品牌词，B 区按 T08 映射就地替换）。
- `network/HostMonitor.kt`、`network/HostSample.kt`、`network/SecureBridgeTokenStore.kt`。
- `android/app/src/main/res/values/host_panel.xml`、`android/app/src/main/res/values-zh-rCN/host_panel.xml`；`android/app/src/main/res/xml/network_security_config.xml`；新增 `android/app/src/main/res/drawable/panel_*`、`drawable-nodpi/panel_*` 面板专属图标/单色 mark。
- 测试：`android/app/src/test/kotlin/dev/netsight/mr/network/HostMonitorTest.kt`、`HostSampleTest.kt`；新增 `src/test/kotlin/dev/netsight/mr/ui/**`。

边界说明：B 区不碰旧 HUD 与旧 `NetSightI18n.kt`（D 区）、不碰 Gradle/Manifest/vibelab（E/D 区）。T04/T05 的 Web 同构改动在 C 区，双端行为以本清单任务卡的同一规格为准；T31 的 key 对照表由 E 区维护，B 区按表改 `host_panel.xml`。

### C 区｜Web 新面板（React 客户端）（任务 T03、T04 的 Web 部分、T05 的 Web 部分、T22、T23、T24）

目录与文件范围（`web/` 下旧应用与构建配置归 D/E 区）：

- `web/src/ComputerPanel.tsx`；`web/src/bridge/host.ts`；`web/src/styles/computer.css`。
- 测试：`web/src/components/__tests__/ComputerPanel.test.tsx`；新增 `web/src/bridge/__tests__/host.test.ts` 及面板相关截图/布局夹具（如 `web/src/components/__tests__/visual/**`）。
- 面板专用新资源（如 `web/public/panel/**`）。

边界说明：C 区不碰 `web/src/App.tsx`、旧 `components/**`（除 `ComputerPanel.test.tsx`）、`web/src/i18n/index.ts`、`web/src/styles/tokens.css` 与 `app.css`、`web/src/engine/**`、`web/src/bridge/client.ts`（均 D 区）；`web/index.html`、`package.json`、`vite/tsconfig/vitest` 配置归 E 区（CSP、依赖、测试分层需求提给 E）。T24 如需 Globe 图标，优先在 `ComputerPanel.tsx` 内联或新增面板专属图标文件，不改 D 区的 `components/Icons.tsx`/`SpatialRail.tsx`。
### D 区｜IP 原创化与旧栈处置（双端 legacy）（任务 T07、T08 的主体、T25、T35、T36）

目录与文件范围：

- Android legacy：`android/app/src/main/kotlin/dev/netsight/mr/NetSightApp.kt`（入口接线）；`ui/NetSightHudScreen.kt`、`ui/NetSightStageScreen.kt`、`ui/VideoStreamWindowScreen.kt`、`ui/HardwareVideoPlayer.kt`、`ui/NetSightViewModel.kt`、`ui/OnboardingWizardView.kt`、`ui/i18n/NetSightI18n.kt`、`ui/theme/NetSightTheme.kt`、`ui/ToolbarSurface.kt`；`graphics/OpticsShaders.kt`；`core/**`；`spatial/SpatialTrackingController.kt`；`audio/TacticalSfxEngine.kt`；`plugin/SignalAdapter.kt`；`platform/LaunchActivity.kt`、`platform/SpatialApplication.kt`；`network/NetDeckBridgeClient.kt`、`network/LanRadarDiscovery.kt`、`network/MjpegFrameDecoder.kt`、`network/NetDeckProtocolParser.kt`；`android/app/src/main/AndroidManifest.xml`；`android/app/src/main/res/values/strings.xml`、`values-zh-rCN/strings.xml`、`values/styles.xml`；legacy 测试 `src/test/kotlin/dev/netsight/mr/core/**`、`network/NetDeckProtocolAndMjpegTest.kt`。
- Web legacy：`web/src/App.tsx`、`web/src/main.tsx`；`web/src/components/**`（除 `__tests__/ComputerPanel.test.tsx`）与 `components/__tests__/App.test.tsx`；`web/src/i18n/index.ts`；`web/src/styles/app.css`、`web/src/styles/tokens.css`；`web/src/audio/**`；`web/src/engine/**`；`web/src/protocol/**`；`web/src/bridge/client.ts` 与 `bridge/__tests__/client.test.ts`；`web/src/test/setup.ts`；`web/scripts/**`。

边界说明：D 区是 T08 品牌词复扫与旧栈删除/接线的唯一 owner。T07 选路线 B 时，D 区产出删除提交或归档分支（归档建议用 `archive/legacy-hud` 分支保留历史，不在主线留死代码）；CI「入口守卫」脚本本身归 E 区 T27，D 区提供入口引用图结论。T35/T36 依赖 B/C 区 T20/T23 的 token 与规格，并行期先按任务卡约定的 token 名开发，集成时对齐。

### E 区｜文档 · 合规 · 素材 · 发布工程 · CI（任务 T09 的工程部分、T10、T11、T12、T26–T31）

目录与文件范围：

- 仓库根：`README.md`、`PRIVACY.md`（新增）、`Makefile`、`.gitignore`。
- `.github/**`（workflows 与 `scripts/zero_leak_audit.py`、新增词表/扫描脚本）；`scripts/**`、`tools/**`。
- `docs/**` 全部（`README` 引用的 `docs/PROTOCOL.md`、`CONTEST_SUBMISSION_KIT.md`、`APP_ICON.md`、`IP_RENAME_MAP` 实施副本、`docs/media/**` 二进制与图片、新增 `docs/STORE_SUBMISSION_PACK.md`、`docs/I18N_KEYS.md`、`docs/release-notes-v0.3.0.*`、`docs/pr1-triage.md`）；唯一例外 `docs/DEVICE_ACCEPTANCE.md` 归 F 区。
- `skills/netsight/**`。
- Android 构建与清单：`android/vibelab.yaml`；`android/build.gradle.kts`、`android/settings.gradle.kts`、`android/gradle.properties`、`android/gradle/**`；`android/app/build.gradle.kts`、`android/app/proguard-rules.pro`（新增）；`android/assets/**`；启动器/图标资源 `android/app/src/main/res/mipmap-**`、`drawable/icon_3d_*`、`drawable-nodpi/netsight_mark.png` 等品牌位图、`values/drawables_3d.xml`。
- Web 工程配置：`web/package.json`、`web/package-lock.json`、`web/vite.config.ts`、`web/tsconfig.json`、`web/vitest.config.ts`、`web/index.html`（CSP）、`web/public/**`。

边界说明：E 区是唯一改构建/CI/文档/素材入库的分区。T09 的 OCR 脚本由 F 区在 `acceptance/scripts/` 编写，E 区 T27 负责把它接入 CI 与审计；T28 入库的合格截图/视频由 F 区 T33 生产。外部写操作（推送、合并、Release、商店、PR 回复）E 区只准备草稿与命令，执行需第四节授权。

### F 区｜真机验收 · 证据工程 · 截图视频（任务 T06、T32、T33、T34）

目录与文件范围（新增顶层目录，与 A–E 零重叠）：

- 新增 `acceptance/**`：`runbook.md`、`checklist.md`、`shotlist.md`、`perf-baseline.md`、`INDEX.md`、`pr-verification-draft.md`；`scripts/ocr_media_audit.py` 等脱敏/采样脚本；`evidence/{pair,home,history,settings,back,hover,perf,shots,video}/**`（截图、录屏、JSON 回执，全部脱敏后入库）。
- `docs/DEVICE_ACCEPTANCE.md`（F 区唯一拥有的 `docs/` 文件）。

边界说明：F 区不改产品代码；验收发现的缺陷按任务编号回流给 A–E 对应分区在各自 worktree 修复，F 区只复验。F 区的真机窗口需用户预约（第四节 U7）；设备不可得时按 T34 产出显式未验收声明，不得用旧截图冒充 head 证据。

### 集成阶段（不由六个并行代理承担）

- 建议合并顺序：A 的契约（T01/T13/T14）→ B/C 客户端对接（T02/T03/T04/T05）→ D 路线处置与改名（T07/T08）→ E 签名/清单/文档/CI（T11/T12/T26/T27）→ 全量门禁（Go `-race`、Web 32+ 测试、Android 25+ 测试、tsc、vibelab_check、zero-leak+视觉扫描）→ F 在候选包上跑 T06/T32/T33 → 更新 PR 证据 → 用户授权后合并/发布。
- worktree 建立示意（在 NetSight 主仓执行；`<base>` 为 PR #1 当前头或 T07 决策后锁定提交）：

```bash
git worktree add ../netsight-wt-A -b iterate/A-bridge-security <base>
git worktree add ../netsight-wt-B -b iterate/B-android-panel <base>
git worktree add ../netsight-wt-C -b iterate/C-web-panel <base>
git worktree add ../netsight-wt-D -b iterate/D-ip-legacy <base>
git worktree add ../netsight-wt-E -b iterate/E-docs-release <base>
git worktree add ../netsight-wt-F -b iterate/F-device-acceptance <base>
```

- 本清单文件本身位于看板仓 `docs/iterate/NETSIGHT_BACKLOG.md`，与 NetSight 仓六个 worktree 不冲突；过程中新增的核对表（如 `docs/iterate/netsight-*.md`）由编排代理在看板仓维护。

## 四、必须由用户本人做的事项

以下事项涉及身份、账户、密钥、外部写操作或实体设备，代理只能备料、起草与在授权后执行机械步骤；每项对应待办表中的任务。

- **U1 路线拍板（对应 T07，看板 T40，P0 前置）**：在路线 B（诚实收敛为「只读电脑面板 + LAN 雷达」为主体、归档旧 HUD 死代码、统一 README/参赛/Release 口径）与路线 C（面板作底座、另开双入口把旧 MR 透视/锚定接回，工作量约两周、紧接截稿）之间做决定；该决定锁定 PR #1 合并范围与参赛叙事。
- **U2 媒体泄露处置授权（对应 T09）**：授权把本地已备好的打码动图修复推送并合入 PR #1/main；授权用已备好的干净视频替换 v0.2 Release 演示附件；是否授权改写 Git 历史、强推、重打 tag 并影响已发布下载链接（不可逆）需单独明确选择；泄露素材的具体修复位置见私有笔记。
- **U3 IP 改名决策与发布物处置（对应 T08/T29）**：确认原创命名候选（赛博光学/Cyber Optics、都市霜白/Metro Frost、光鉴/OptiScan）或给出替代名；授权在 PR 分支执行全量改名与含字媒体重建；决定 v0.2 Release 标题/资产是否重发或随 v0.3.0 覆盖。
- **U4 参赛与合规核查（对应 T30）**：完成雇主利益冲突（COI）/外部参赛合规核查；决定赛道与是否报名 2026-12-19 09:00 截止的 Space Program；对 PR 合并、分支推送、Release 发布、Vibe Lab/商店提交等外部写操作逐项授权（遵循「发出前给预览」规则）。
- **U5 正式签名身份（对应 T11）**：本人创建并离线保管 release keystore（强密码、长有效期、加密备份），确定上架运营主体与联系邮箱；Gradle 签名开关可由代理改，密钥与密码只能本人持有；决定使用 Vibe Lab 云签名还是自有 keystore。
- **U6 开发者账号与隐私托管（对应 T10/T30）**：注册 CN/Global PICO 开发者账号并完成组织/个人认证、签署分发协议；就软件著作权与 App 备案/资质字段取平台书面口径并决定办理项；提供运营主体与联系邮箱占位信息；托管大陆可稳定访问、主体一致的中英双语隐私 URL（代理可把 `PRIVACY.md` 放入公开仓，但 URL 与账号归属需本人）。
- **U7 真机时间窗口（对应 T06/T32/T33）**：头显当前为多用途共用，需预约并让出约 1–2 个验收窗口（建议 12-18 前），配合安装候选包、佩戴走查、手柄返回、gaze hover、头显↔Windows 直连、性能长稳与商店素材拍摄；Windows 伴侣机也需可配合一次 ACL 与真实读数复核（T18/T15）。
- **U8 真实家庭设备与凭据（对应 T37）**：若推进协议生态补齐，需授权在隔离 home-lab 或真实环境跑 HA/Matter/米家/ONVIF 联调，并提供/操作真实凭据；凭据不得入仓、不得写入本文档。
- **U9 商店终局操作（对应 T28/T30）**：在开发者控制台建应用、填写中英字段与隐私 URL、上传素材/APK、IARC 分级、审核备注与可复现演示环境、测试渠道邀请与发布窗口，均需本人账号操作；代理完成全部备料、校验与提交前检查。

## 五、不确定与待核

1. **`parity.md` 源文件缺失**：`recon/netsight/` 下只有 `arch.md`、`ux.md`、`release.md`、`android-test.log`；同批其他应用的 `parity.md` 均未提及 NetSight。本清单已用评审与三份报告补齐跨端对齐任务（T02/T03/T04/T31 等），若编排侧另有 NetSight parity 材料，需做一次增量差异核对。
2. **B5 首跑可达性含推断成分**：裸环回被强制 HTTPS、LAN 明文被策略拦截、主 CTA 依赖反向隧道的代码事实已核实，但「非技术用户实际卡住」的可达性结论待 T06 真机/用户走查确认；隧道工具在头显侧的实际可用性需在验收窗口验证。
3. **M3 锁阻塞数值为测算**：最坏约 1.6s 队头阻塞来自评审测算（display 子进程 1200ms 超时 + 七个采样器约 400-450ms），需 T16 压测给出实测 p50/p95。
4. **M4 gaze hover 真机驱动待证**：`collectIsHoveredAsState()` 在 PICO  gaze+pinch 下对文字按钮是否生效，代码与截图只能证明 hover 颜色不可见，需 T06 真机确认。
5. **M5 固定配对码 TTL 行为未读接线**：显式 `--pair-code` 的固定码是否同样被 600s 到期判定拦截，侦察未读该分支；T17 需先核实再补轮换策略。
6. **M10 Windows ACL 效果为平台分析**：Go `Chmod` 在 Windows 不设 ACL，实际保护取决于用户配置文件继承与 OneDrive/已知文件夹同步；需 T18 在 Windows 机验证。
7. **PR 讨论线程状态需按当前 head 复核**：30 条 inline 评论与 3 条 issue 评论的 triage（T27）尚未逐条核对；QA 状态文档的 NetSight 行停在更早提交（`946cc49`），其「25 条自动评论未解决」结论不能直接套用到 PR 头。
8. **团队构建回执位置未找到**：评审 B6 引用的设备构建回执（含 debug 包哈希前缀与 `physicalPicoTestForThisBuild: false`）在本次可访问的三个本地检出与 QA 证据树根目录未定位到对应文件；T06 启动前需向 QA 证据树核对（内部位置见私有笔记，本文不转写路径与哈希）。
9. **vibelab_check FAIL 归因待重跑**：五项 FAIL 中四项为「根缺 Gradle 结构/wrapper、AGP/SDK 未识别、根目录未找到 vibelab.yaml」，很可能是检查器传入了仓库根而非 `android/` 工程根；清单 tags 契约问题真实存在（T12），重跑后才能确认 PASS/WARN/FAIL 基线。
10. **权限声明待真机确认**：Manifest 仅声明 INTERNET（外加 headtracking required=false）；PICO 手/眼追踪是否需要显式权限或由 Spatial SDK 自动声明，需在 T32 结合真机与官方文档确认。
11. **`docs/PROTOCOL.md` 收录范围待核**：22KB 的协议文档是否已收录 `/api/v1/host` 与 `host:read` 契约，侦察标注「需确认」；T26 开工时先核对再补 revoke/403/`--discovery`。
12. **Web 生产 bundle 树摇范围待核**：入口已不引用 `App.tsx`，但 CI build 产物是否仍打包旧 action/stream 客户端路径（与 B2 宽 token 爆炸半径相关）需在 T22 用构建产物核对；若仍包含，随 T07 删旧栈或在构建配置中排除。
13. **媒体修复素材的可复用性**：本地 redact 分支的打码动图提交与私有笔记中的干净视频已目视确认干净，但编码参数（帧数、循环、体积、格式）是否满足商店/README 规格需 T09/T33 复校；历史泄露 blob 仍在 Git 历史与 tag 中，彻底召回方案属 U2 决策。
14. **测试基线数字以复跑日为准**：本文引用 Web 32、Android 25、Go 全包通过与 Zero-Leak 187 文件，均为 2026-12-04 本机复跑结果；各分区开工后若新增测试，验收以当次全量结果为准并回写本清单。

---

*本清单为写作代理基于只读侦察材料合并整理的开工文档；所有代码事实可按文中路径回到 NetSight 仓 PR #1 当前头复核。任务执行中的授权、设备排窗与外部写操作按第四节办理。*
