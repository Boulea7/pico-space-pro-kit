# PICO Space Pro 系列 PR 评审索引（`docs/handoff/reviews/`）

本目录收录 7 份 PR 合并评审报告。每份报告由 correctness、UI/UX、security、intent 四份独立评审去重合并而成，合并者对照 exact head 代码、PR 元数据/CI 与证据物料抽查 Top 主张，条目带【已核实】/【待核实】标记，并记录了对原评审说法的更正或剔除。本 README 是索引与跨仓归纳：先给逐 PR 一行表，再归纳跨仓库反复出现的模式，最后给出共享设计系统、CI 门禁与实机证据模板的建议。

- 整理日期：2026-12-04
- 范围：本目录 8 个评审文件（含 `neon-1.md`，`Boulea7/neon-coaster-xr#1`，head `a82d811bd22b…`，计数 4/8/26；该文件最初误写到主检出，已移回本目录）。下表列出其中 7 份，neon 的模式已并入下文跨 PR 分析。
- 计数口径：各报告去重后的「阻断 / 主要 / 次要」条数。本目录 7 份合计 **阻断 22、主要 61、次要 252**；连同 neon 共 8 份为 26 / 69 / 278。
- 总体判断：7 份结论全部是「需修改后合并（或再合并）」，**没有一份要求重做**；多数 head CI 全绿、无密钥泄露。合并阻力集中在两类门禁：head 真机证据缺失，以及各仓自建环回伴侣通道的安全边界不一致；其余是局部状态机、中文/i18n 与 PICO 交互基线问题。

## 逐 PR 索引

| PR | head | 结论 | 阻断/主要/次要 | 最该先修的一件事 |
| --- | --- | --- | --- | --- |
| [Boulea7/pico-space-pro-kit#1](https://github.com/Boulea7/pico-space-pro-kit/pull/1)《feat(examples): simplify spatial starters and compare frosted materials》（[kit-1.md](kit-1.md)） | `564f960658df` | 需修改后合并：Go/CLI 与安全姿态扎实、CI 全绿、无密钥泄露、无安全阻断；修复 2 个真实功能缺陷、补齐 i18n/交互/CI 与实机证据后可合并，无需重做 | 1 / 8 / 38 | **M2 Echo Garden 存档清零**：`examples/echo-garden/web/app.mjs:162` 在缺/非法 `?stage=` 时回退 checkpoint 并 clamp、补测试（改动最小、数据丢失最直接，报告修复顺序第 1 步）；唯一阻断 B1（零实机截图/视频）按证据清单并行补 |
| [Boulea7/gazedrop-xr#1](https://github.com/Boulea7/gazedrop-xr/pull/1)《feat(sharing): show byte progress and recipient decisions on PICO and desktop》（[gazedrop-1.md](gazedrop-1.md)） | `2693df6aede9` | 需修改后合并：四份评审无已证实崩溃/数据丢失，CI 四个主 job 全绿；4 项合并门禁（G1–G4）闭环或 owner 接受后可合并 | 4 / 8 / 36 | **G2 `senderLabel` 截断非幂等**：截断后 TrimSpace 加非空回退并补边界表测试（已独立 Go 复现：128 rune 切在空格产生尾空格，二次校验失败、上传完成后收据报错并删暂存）；第 0 批同收 G3 环回控制面 CORS 反射/无 token/`beam/file` 任意文件外发的最小集 |
| [Boulea7/holovoice-xr#1](https://github.com/Boulea7/holovoice-xr/pull/1)《feat(android): simplify live captions and add headset-local translation》（[holovoice-1.md](holovoice-1.md)） | `4b3400c1f9f0` | 需修改后再合并：工程底子生产级（无 mock 链路、CI 全绿、导出测试真实），无需重做；2 个阻断关门后按阶段顺序修复即可 | 2 / 10 / 53 | **B1 daemon 本地边界对浏览器全开**（`engine/internal/api/server.go:602-613` CORS `*`、回环免 token、WS `CheckOrigin:true`）：改显式 Origin 白名单、带 `Origin`/`Sec-Fetch-*` 的浏览器请求要求 token、WS 校验 Origin/Host 并加 Host 白名单，补跨域测试；阶段 0 真机证据与 B2 零电脑首装路径并行 |
| [Boulea7/netsight-mr#1](https://github.com/Boulea7/netsight-mr/pull/1)《feat(panel): show read-only status for a paired computer》（[netsight-1.md](netsight-1.md)） | `c0b3339cde37` | 需修改：B1–B6 闭环且测试/CI 绿后可合并面板线；head CI 全绿；自动发现/舰队缺口归本仓 T40 路线决策（B/C），不阻塞缺陷修复 | 6 / 10 / 34 | **B1 403 误判过期清配对**：Android `ComputerPanel.kt:81-140` 与 Web `ComputerPanel.tsx:157-166` 把 401/403 都映射为「配对过期」并 `store.clear()`/`forgetHostSession`；先加红测试（403 保留会话、不跳 Pair），再做 401/403 分流；紧接 B2 scopes 校验与全权限 token 落盘、B3 revoke 链路 |
| [nwverse/open-lark#4304](https://github.com/nwverse/open-lark/pull/4304)《feat(spacepro): PICO 空间工作台、账号连接与头显会话》（[openlark-4304.md](openlark-4304.md)） | `483a1ea5a732` | 需修改后合并：5 个阻断且 head Linux 质量门为红（run `47179835531`，7 文件 20 单测 + 1 文件 2 浏览器失败，多为 main 基线漂移）；工程底座可靠，不需要重做 | 5 / 8 / 33 | 阶段 0 先确认红项归属并 rebase 最新 main；随后把 **B1 总线导航绕过同源校验 + B2 回环总线无鉴权** 作为同一信任边界一起修：新增集中可信 URL 解析统一所有导航入口（先写外域/lookalike/协议相对失败测试），Bus 加每安装 token、精确 Origin 白名单与 WS 校验；B4 生产包内置假数据 Demo 必须删除并加产物断言 |
| [nwverse/persona#21972](https://github.com/nwverse/persona/pull/21972)《feat(spacepro): open the paired Persona Web workspace on PICO》，Draft，关联 issue #21938（[persona-21972.md](persona-21972.md)） | `e8c195298173` | 需修改后再合并：安全架构无 Blocker/Major，网关鉴权、凭据隔离、草稿加密抽查可靠，无需重做；但 PR 为 Draft、0 CI checks，两个合并闸门未过 | 2 / 7 / 30 | **第 0 步真机闸门 + owner 决策**：在目标 PICO（序列号脱敏 `PB3110****`，Android 16）装 head 同树 APK，按 #21938 跑 zh-Hans 浅/深全路径录屏，并在 VPN 开/关下复测 `*.persona.localhost` 解析（B2，合并者只读探测已见解析进 fake-IP）；B2 环回方案、M4 release 剥离 Demo、M5 自动发现是否纳入需 owner 先拍板 |
| [buffin-ai/buffin#569](https://github.com/buffin-ai/buffin/pull/569)《feat(spatial): add a paired PICO Space Pro client》（[buffin-569.md](buffin-569.md)） | `4dad1a83e157` | 需修改后再合并：架构真实、核心密码与 WebView 边界扎实、JS 侧 CI 全绿，不需要重做；2 个阻断修复并补测后可达合并标准 | 2 / 10 / 28 | **Z1 `buffin://pair` 深链与导出 Intent 无确认静默配对**（三份评审交叉、完整调用链已核实）：第 0 步先补 `ACTION_VIEW` + `buffin://pair` 红测试，第 1 步加待确认配对卡（展示 daemon 名、脱敏主机、SPKI SHA-256 指纹，用户确认后才 `pairWithInput`）；Z2 NSC 全局禁明文致 LAN/Tailscale `ws://` 真机必被 OkHttp 拒绝（字节码核实）紧随其后并做四路径真机验收 |

> head 列为完整 SHA 的前 12 位；完整 40 位 SHA、base SHA、文件规模与 CI run 见各报告标题/元信息。各报告文末均有给 Codex 的分步修复顺序与合并判据；本表「最该先修的一件事」取自各报告自己排序的首项或其第 0 批门禁。

## 跨 PR 共性问题（模式）

8 份评审（含 neon）覆盖 7 个不同仓库、同一套 PICO Space Pro 比赛与交付语境。去重后反复出现的不是孤立 bug，而是 8 类模式；其中 P1–P3 与 P2 的安全簇是跨仓合并门禁的主因。

### P1. 真机证据普遍缺失或不诚实（8/8 份报告均有证据闸门/主要项）

- 证据为零或只有渲染/桌面捕获：kit-B1（`docs/media/` 13 张新 WebP 等全部是 Compose 离屏渲染或桌面 Chromium 截图，PR 正文自认 "renders"）；holovoice-B2（PR body 自述 SAF 选择器与真机链路未测）；gazedrop-G4（PR 原文 "Calibration, anchor alignment and controller selection still need a wearer to verify them on a headset"）；neon-B4（新路线与新 3D HUD 无 head 证据）。
- 旧图冒充新 head：netsight-B6（三张头显图在 head `c0b3339` 与旧提交 `2c43f2f` 的 blob 哈希完全相同，早于新页面提交；评审引用的构建回执 SHA 在对象库查无）；buffin-M9（只有 protocol-7 英文旧截图，无 head 中文证据/视频）。
- 证据物料本身带隐私：netsight 4.6（`docs/media/preview.webp` 残留真实人名/设备名，报告已脱敏为 `<姓名>`）；persona-S9a（`pr-assets` 分支提交在 head 树删除后对象仍公开可下载）。
- 最极端是 persona-B1：Draft PR 0 checks，issue #21938 要求的真机验收从未发生，合并者只能对在线设备做只读 DNS 探测。
- 直接后果：玻璃透明度（kit-M7）、底部 inset 碰撞（openlark-M6）、眼动命中率（neon-Z3、gazedrop 空间确认 4 秒静止硬门）、触控误触等【待核实】项无法靠读码闭环，却被 PR 媒体暗示「已验」。

### P2. 自建环回伴侣通道的安全边界系统性薄弱（7/8 涉及；persona 网关是少见的正面例外）

每个 PR 都新增「Go daemon/bridge 或 Node 总线 + 环回 HTTP/WS + Android Compose/Web 客户端」形态的伴侣通道，但安全默认值各自重造，且默认值偏向演示能跑通：

- 浏览器跨站可达本地控制面：holovoice-B1（CORS `*` + 回环免 token + WS Origin 不校验；核心代码早于本 PR，但本 PR 的 companion 主路径依赖它）；gazedrop-G3（`requireLocalControl` 只查 RemoteAddr/Host 为环回，CORS 反射任意环回 Origin，`control-token` flag 被 `_ =` 静默丢弃，`/api/v1/beam/file` 的 `file_path` 可外发任意文件，无 session 时 owner SAS 自动确认）；openlark-B2（总线无鉴权、CORS 前缀匹配、text/plain CSRF、WS Origin 绕过）；kit-H 簇（两个 Kotlin 回环服务器缺 Host 白名单、头部上限、CSP 与写超时）。
- 配对与令牌生命周期缺失：netsight-B2（客户端不校验响应 scopes，旧 v0.2 伴侣的全权限 token 静默持久化）、B3（无 revoke 路由、`RevokeToken` 零调用、Unpair 只清本地）、M5（配对码全局限流/无轮换/明文日志）；holovoice-M5（配对码无爆破限制 + 单一永久 token）；openlark-B3 与 buffin-Z1（pair/provision 深链或导出 Intent 无确认即应用配置，openlark 还经 extra 直传 Cookie/token；buffin 的 `buffin://pair` 可被网页导航或第三方 Intent 静默登记到攻击者 daemon）。
- 监听与传输默认值：holovoice-M6/M10（`:9490` 无认证、默认全网卡、全链路明文无 TLS）；netsight-M1（bridge 默认 `:9477` 全网卡明文，且 `-listen` flag 非空默认值静默覆盖配置文件）；gazedrop-M6/M7/M8（X25519 SharedSecret 只用于 SAS 证明、业务通道无应用加密；默认全网卡无限流；默认广播主机名）；buffin-Z2 是反向配置事故——NSC 全局禁明文使 LAN/Tailscale `ws://` 在真机必被 OkHttp 拒绝（配置 + 路由链 + okhttp-4.12.0 字节码三重核实），说明网络策略与路由默认值从未在真机一起验收。
- 正面基线同样存在：persona 的 HubWebGateway 鉴权/中继/草稿加密经抽查可靠；openlark 用 AndroidKeyStore AES-GCM、PKCE 与 Cookie 源隔离；netsight 用 EncryptedSharedPreferences 且 `host:read` 路由层强制有回归测试；各仓 Zero-Leak/GitGuardian 全绿。问题不在密码学能力，而在「环回即可信」的假设和浏览器攻击面没有统一基线。

### P3. 中文默认与 i18n 契约不统一（7/8）

- 默认语言非确定性或三端不一致：kit-M3（Point Ruler/Tracing/Parallax 三个旗舰原生 app 三种默认策略）；persona-M3（中文非确定性默认、原生语言切换不联动 WebView、ephemeral origin 丢偏好）；buffin-M3/A8（中文界面直出英文状态枚举、`strings.xml` 默认英文）；openlark-M2（WebSpatial 全英文）；gazedrop 次要项（通知与 reject reason 英文、双 i18n 死代码）；neon（招牌字形简繁策略、vibelab 中文文案缺口）。
- 可复制的正面做法：holovoice zh/en key parity 163/163、netsight 中文默认且 i18n 完整。i18n 不是翻译问题，是缺统一 locale 解析顺序与 parity CI。

### P4. CI 门禁覆盖不齐、exact-head 回执缺失

- Android/Kotlin 与浏览器门禁缺口：kit-M8（CI 无 Gradle/Android 与 React Playwright）；buffin-M7（Android/Kotlin 栈无 CI 门禁，JS 侧全绿）；persona-M7（workflow 仅 `workflow_call`/`workflow_dispatch`，PR 上 0 checks，且不覆盖 npm 资产与两个 harness）。
- 红门与发布签名：openlark-M1（head CI 20+2 红但 PR 叙述过期）；neon-Z8、netsight-M7（分发 APK 为 debug 签名且 debuggable、release 复用 debug 密钥、无 R8、版本未 bump）。
- 已较完整的模板：gazedrop（Go race/vet/build + Web typecheck/test/build + Android test/lint/16KB APK + Zero-Leak/GitGuardian）、holovoice（Go/Python + PICO Compose APK + WebSpatial React）、netsight（Go race/交叉编译 + Android test/lint/双 APK + Web）、neon（Web + Android test/lint/assembleDebug + 16KB）。
- 工具链共性摩擦：大 PR 的 `gh pr diff` 普遍 HTTP 406 too_large（kit 365 文件；gazedrop、openlark、buffin 超 GitHub 2 万行上限），各合并者都改用本地 exact-head `git diff <merge-base>..<head>` 并核对文件数/增删统计与 PR 元数据一致。评审与修复脚本应内置这条路径。

### P5. PICO 平台交互基线（触控尺寸、Back、gaze、无障碍、inset）各仓各写

- 触控目标低于标准：persona-M1（Web 44px vs 60dp 目标）、buffin-M6（会话设置 44px 低于 56/60 标准）、gazedrop 次17（要求 60–64dp、Web ≥48px）、openlark-S17（按钮 `heightIn(min=60dp)`）、neon 第 5 批（CSS 60px 目标）；holovoice `HoloVoiceTokens.HitMin ≥ 60dp` 是正面参照。
- Back 导航缺失或不成栈：netsight-B4（新面板无 `BackHandler`，PICO 手柄 Y/B 在子页面直接退出应用）；persona-S2b、buffin-A2、openlark-S6、gazedrop 次14、neon（Kotlin Back 协议测试）都在补同一类映射。
- 眼动/gaze 与可见态：netsight-M4（文字按钮 gaze hover 不可见，代码已核实/设备待验）；neon-Z3（宣称「凝视+捏合」实际沿手部/控制器射线选择、HUD 命中无容差）；gazedrop 空间确认有 4 秒静止硬门且无落点预览。
- 无障碍与布局：kit-D4（TabBar 无障碍双重播报，待真机树确认）；openlark-M6（底部 inset 碰撞待真机）；多仓存在对比度、focus ring、liveRegion 次要项。

### P6. 跨端状态机、幂等与失败分支是正确性缺陷高发区

- 消息/回执幂等与时钟：buffin-M1/M2（建任务首消息与 composer 每次发送都生成新 messageId，ack 丢失会重复入队）；gazedrop-G2（label 幂等）、G1（收据 HMAC 查找被 `TokenUntil` 围栏 + Android 过期裁剪删除 receipts，形成约 15 分钟决定悬崖）；holovoice-M3（utteranceId 不匹配致旧 partial 永驻，与 main 对比确认是回归）。
- 状态恢复与失败假成功：kit-M1（Stereo Viewer 播放期解码器永久错误后 Play 不可恢复）、kit-M2（无 stage 参数进 XR 清零 checkpoint）；holovoice-M1（可选 daemon 断开拖死 :9490 手机会话）、M4（Stop 排空覆盖保留行丢翻译）；neon-B1（键盘快捷键被 paused 守卫吞掉）、B2（XR 内奖励/称号横幅无通道）、B3（`mr_cockpit` 不再驱动透视、`forcesMrPassthrough` 无运行时消费者）、Z2（PICO 浏览器拉起失败仍报告成功）；openlark-B5（总线协程只捕 IOException，畸形/超大消息可崩 accept 拖垮进程）、M3（审批 ID 覆盖/无界/过期不执行）；gazedrop-M1（选文件读取失败只弹横幅、残留旧载荷仍可发给旧 peer）、M2（anchor 删除集合累积满 12 后永久楔形）、M3（传输不可取消）；persona-M2（Web→原生窗口交接静默丢弃）。
- 共性根因：跨进程契约（消息 ID、收据、导航/横幅通道、状态枚举）缺幂等键与代际（generation）校验；失败分支只更新横幅或返回假成功；缺时钟、生命周期与断网的端到端测试。

### P7. 设计 token 与视觉契约漂移

kit-M5（Tracing 用 10/8dp 间距违反自家 16dp 标准）、kit-M7（玻璃 token `GlassSurface=0xFFF1F2EF` 全不透明却承诺 "zero opaque slabs"）；gazedrop 次20/次18（色彩令牌不统一、同意按钮间距）；openlark-S13/M5（色彩/CTA token 不统一、Echo-Guard 假开关配风险色）；buffin-A9（玻璃描边）；neon（间距/对比度边框统一）；persona-M1/S7d（命中地板与 focus ring）。kit 已有 `tools/spatial-lint`，但规则未跨仓共享，也拦不住「不透明色命名为 Glass」这类语义级契约矛盾。

### P8. 发布卫生、零电脑首跑与文档叙述失真

- 调试面/假数据进入生产包：openlark-B4（生产包内置绕过登录、可达的假数据 Demo）；persona-M4（Demo 轨道随 release 导出）；neon-Z8、netsight-M7（debug 签名/debuggable APK 分发）。
- 零电脑首跑断裂：holovoice-B2（无 assets/模型，文案要求用户跑 `scripts/push-offline-models.sh`）；netsight-B5（手输裸环回被强制升级 `https://` 致明文握手失败、首跑隧道无引导）；openlark-M8（首跑引导死路）；gazedrop-M4（首跑/USB 编排门槛高、companion 记住入口不可达）；persona-M5（扫码配对埋藏且文案 Mac 中心化、无 LAN 发现）；buffin-M4/M5（错误文案指向 QA 脚本 `scripts/spacepro-auto-pair.sh`、配对卡缺 `buffin pair` 步骤）。
- 文档与 head 不一致：netsight-M8（README 折叠与文档过期）；openlark-M1/G5（CI 红但叙述过期、绿门与叙述需一致）；kit 文档计数/措辞/拼写小批；neon README 与 CONTEST_SUBMISSION_KIT 时间码。比赛物料普遍依赖开发者本机脚本与旧截图，评审者/普通用户无法复现。

## 建议一：共享设计系统（token 与组件契约建一次，各仓引用）

1. **共享 token 包**（建议落在 pico-space-pro-kit 的 `packages/spatial-tokens` 或等价版本化位置）：
   - 间距刻度以 16dp 为基准（4/8/12/16/24/32），业务代码禁止刻度外的 10dp 等值；可点目标地板 48dp，PICO 主控件统一 56–60dp（对齐 holovoice `HitMin`、openlark 60dp、persona/buffin 的修复目标）。
   - 玻璃材质 token 必须带真实 alpha 与模糊语义（如 alpha `0xCC–0xE6` + SDK blur），禁止 `0xFF…` 不透明色使用 Glass 命名，并加 token alpha 单测（防 kit-M7 类矛盾）。
   - 统一颜色/风险色/focus ring/对比度（正文 AA 4.5:1）、底部 inset 与安全区、明暗双主题。
2. **Compose 与 React 双端共享组件规范和参考实现**：破坏性操作的 `ConfirmDialog`/armed 二次确认（重置、清零、Unpair、导出覆盖；对齐 kit-M4 中 React 已有 dialog 而 Compose 缺失）；`BackStack` + `BackHandler` 页面映射（PICO Y/B 不得直接退出应用）；`SpatialButton`（60dp、gaze/hover 可见态、loading/aria-busy）；`LiveRegion` 单一播报源（修 kit-D4 双重播报）；`InsetScaffold`；`PairingCard`（展示 daemon 名、主机、SPKI 指纹与确认门，覆盖 buffin-Z1/openlark-B3）。
3. **i18n 契约**：统一 locale 解析顺序「应用持久化偏好 → 原生 `SpatialLocale`/系统语言 → 默认 zh-CN」，Web `lang` 与原生联动并持久化（persona-M3）；所有用户可见字符串走 key，禁止硬编码 `Me`/`Speaker 1` 与英文状态枚举直出（buffin-M3、holovoice-M7）；CI 跑 zh/en key parity 与 CJK 覆盖检查（复用 holovoice 163/163 的 parity 做法）。
4. **把 `tools/spatial-lint` 升级为跨仓可引用的共享规则集**：刻度外间距、小于 48dp 触控目标、Glass 命名配不透明值、硬编码用户字符串、新面板缺 BackHandler、`docs/media` 图片元数据/PII 扫描。

## 建议二：共享 CI 门禁模板（reusable workflow + 必需检查）

建议在 pico-space-pro-kit 维护一份 `spacepro-ci` reusable workflow（或各仓复制同一模板），至少包含：

1. **Go**：`go vet ./...` + `go test -race -count=1 ./...` + 交叉编译（daemon/bridge/MCP）。
2. **Python**：ASR/脚本单测 + 离线模型/供应链校验（holovoice 的脚本校验可作参考）。
3. **Web/React**：typecheck、lint、vitest、build、Playwright 浏览器套件（补 kit-M8、persona-M7 缺口）。
4. **Android/Kotlin**：JDK 21 + 目标 SDK 37/36，`testDebugUnitTest`、`lintDebug`（0 error）、`assembleDebug`、`assembleRelease`、`apksigner verify`、`zipalign -c -P 16`、16KB 检查（gazedrop/openlark/netsight 的 job 可直接抄）。
5. **发布门禁**：release keystore 仅从 CI secrets 注入；断言 release 包非 debuggable、签名非 debug key、R8/minify 开启、版本号已 bump（neon-Z8、netsight-M7）；构建产物断言不含 Demo 路由/假数据（如 `/spatial-demo`、Demo 轨道，openlark-B4/persona-M4）。
6. **安全与卫生**：保留已验证有效的 Zero-Leak、GitGuardian、cubic；新增环回安全基线测试（CORS 白名单与反射拒绝、无 token 浏览器请求拒绝、WS Origin 校验、配对码限流、revoke 路由）、NSC 与路由一致性测试（buffin-Z2）、图片 PII/元数据扫描（netsight `preview.webp` 类）。
7. **触发与回执**：workflow 必须在 PR 与 exact head SHA 上触发并回写 check（persona 的仅 `workflow_call` 导致 0 checks）；Draft 可先跑轻量门，但转 Ready 前必须有 exact-head 全绿回执；红 CI 不得合并，main 基线漂移需先合 main 修复 PR 并附书面 waiver（openlark-M1）。
8. **大 diff 评审路径**：CI/评审脚本在 `gh pr diff` 返回 406 时自动改用本地或临时检出的 `git diff <merge-base>..<headRefOid>`，并核对文件数与增删统计——本次 7 份报告的 Top 主张全部以此方式完成核对。

## 建议三：统一实机证据模板（每个 PR 一份证据包）

要求各仓在 `docs/device-evidence/<pr号>-<head短sha>/`（或 PR 描述固定分区）提交证据包，模板字段与规则：

- **元数据**：PR 号与完整 head SHA、base SHA、APK 文件名与 SHA-256、构建类型（debug/release）、设备型号（序列号脱敏）、PICO OS/Android 版本、Chromium WebView 版本、日期、执行者。
- **证据分区**：【实机】与【渲染/桌面】严格分开；每张图/视频标注来源 commit 与构建 SHA，禁止复用旧 head 图片（netsight-B6 的 blob 溯源应成为常规检查，而非合并者临时发现）。
- **必录流程清单**（按 app 裁剪）：安装与首跑（含零电脑路径或开发者脚本的真实步骤）；权限授予（麦克风/通知/SAF）与拒绝后恢复；配对全链路（深链/扫码/手输，含确认门与指纹展示）；每个头条功能一段 10–30 秒交互录屏；PICO 输入（手柄 Y/B Back、眼动+捏合、gaze hover）；中文默认与语言切换；明暗主题；断网/失败/取消分支；安全验证（跨站 CORS 拒绝、LAN/Tailscale/环回路径）；fps/99 分位与内存。
- **配套材料**：关键帧截图、脱敏 logcat、CI run 链接，以及该报告全部【待核实】项的逐条闭环表。
- **闸门规则**：head 无实机证据的空间/视觉头条功能不得在 PR 描述声称「已验收」；设备确实不可用时，必须显式声明「代码与测试交付，真机验收待补」、开跟进 issue 并给功能加实验门（gazedrop-G4 方案 B），由 owner 书面接受；Draft PR 转 Ready 前需 exact-head CI 回执加证据包（persona 模式）。

## 建议四：跨仓统一环回安全默认值（与 CI 模板配套）

P2 是跨仓最值得抽共享参考实现的模式，建议在共享工具仓维护「SpacePro 伴侣通道安全基线」代码与测试夹具：

- 默认绑定 `127.0.0.1`；LAN/Tailscale 监听必须显式 opt-in，并在 UI/文档给出风险与 TLS 路径（holovoice-M6、netsight-M1、gazedrop-M7）。
- 控制面必须有每安装随机 token（Android Keystore 或 0600 私有文件）；按 `Origin`/`Sec-Fetch-*` 区分浏览器与原生客户端；CORS 用精确白名单，禁止 `*` 与任意环回 Origin 反射；WS 校验 Origin/Host，设读限与超时。
- 配对码按 IP 限流、失败锁定/退避、定期轮换，禁止明文日志；token 携带 scopes 且服务端可撤销，Unpair 先调 revoke 再清本地（netsight-B2/B3、holovoice-M5）。
- 所有 pair/provision 深链与导出 Intent 走「解析 → 展示完整 origin/指纹 → 用户确认 → 提交」两阶段；禁止 extra 直传 Cookie/token、禁止无确认静默配对（buffin-Z1、openlark-B3）。
- 业务通道加密或明确依赖可信隧道，并让协议文档、NSC 配置与路由默认值三者一致（gazedrop-M6、holovoice-M10、buffin-Z2）。

## 建议的跨仓推进顺序

1. 先落三个共享件：实机证据模板（建议三）、`spacepro-ci` 模板（建议二）、spatial token/组件包与 lint 规则（建议一）；新 PR 立即套用，存量 PR 按各自报告文末顺序修复。
2. 安全批次跨仓并行但遵守共享文件单一写入者原则；各仓 Codex 按报告顺序先关阻断：kit（M2→M1）、gazedrop（第 0 批 G2/G3/G1）、holovoice（阶段 1 B1）、netsight（第 1–4 步 B1–B5）、openlark（阶段 0 基线 + 阶段 1 B1–B3）、persona（第 0 步闸门与决策）、buffin（第 0 步红测试 + 第 1 步 Z1）；环回安全修复复用建议四的参考实现与测试。
3. 集中安排一次 PICO Space Pro 真机窗口，按证据模板为 7 个 head（含目录外 neon `a82d811`）各出证据包；无法上设备的 PR 走实验门 + owner 书面接受。
4. 先修 openlark head 红 CI 基线与 persona 的 PR 触发 CI，使所有 PR 都有 exact-head 绿门。
5. 合并判据以各报告文末清单为准：7 份均无需重做，阻断闭环、对应测试绿、证据/owner 决策到位后逐仓合并。

## 附：方法与边界

- 本 README 只做索引与归纳，不替代各报告；每条发现的代码锚点、行号、【已核实】/【待核实】标记与修复步骤以对应 `*.md` 为准。
- 7 份报告均成稿于 2026-12-04，Top 主张经合并者对照 exact head 抽查；多份报告记录了对原评审说法的更正或剔除（如 kit 的 Parallax 并非「纯中文」实为 Kotlin 中英双语 + locale 回退；holovoice `sessionGeneration` 在 head 已是 `@Volatile`；persona 明暗标签经看图证伪；buffin 中 vibelab 仓库实为 PRIVATE 且 NSC/OkHttp 结论经字节码确认；neon 的 MR 场景经降级保留三条断裂路径）。引用具体结论时以报告正文为准。
- 各报告已做 PII 脱敏：非回环 IP 写作 `<private-ip>`、设备序列号脱敏、不转录人名/主机名/凭据；`127.0.0.1`/`::1`/`localhost` 作为协议常量与修复规格保留。本 README 不新增敏感信息。
- 本目录文件清单：`buffin-569.md`、`gazedrop-1.md`、`holovoice-1.md`、`kit-1.md`、`netsight-1.md`、`openlark-4304.md`、`persona-21972.md`；目录外同批报告：`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/handoff/reviews/neon-1.md`。
