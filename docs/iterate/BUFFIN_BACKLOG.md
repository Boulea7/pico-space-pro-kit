# BUFFIN_BACKLOG — Buffin × PICO Space Pro 可直接开工待办清单

- 生成日期：2026-12-04。合并来源：同次只读侦察四份报告 `arch.md`（架构与构建现状）、`ux.md`（界面交互评审与 20 条建议）、`parity.md`（功能对齐 15+8+1 条）、`release.md`（发布就绪度 24 条）。
- 本文为公开可发布工作文档：不含网络地址、设备序列号、签名指纹、内部主机名或群名、人名、令牌；代码路径一律使用 Buffin 单仓内相对路径；内部合规与设备记录只写「见私有笔记」。
- 编号规则：T01 起顺序编号；P0 为阻断「直接可用」与交付窗口的关键路径，P1 为核心体验/功能对齐，P2 为增强与打磨；工作量 S（≤0.5 天）/ M（1–2 天）/ L（3 天以上或跨多文件）。
- 并行方式：A–F 六个分区的文件范围互不重叠（见第三节），可各开一个 git worktree 同时开工；T02/T04/T31 与跨区接缝由集成阶段统一处理。

## 一、现状一页纸

### 1. 已经做到的（底座可复用，勿重造）

1. **工程骨架完整、上游 CI 全绿**：Buffin 是 bun workspaces 单仓（TypeScript 5.7、Vitest、Vite、ESLint+Biome）；头显端含 React 19 + WebSpatial 的 `apps/spatial`（约 7.8k 行）与原生 `apps/pico-apk`（22 个 Kotlin 主文件约 6.7k 行，AGP 8.13 / Gradle 8.13 / JDK 21 / targetSdk 35 / arm64-v8a）。上游 PR #569（185 文件、+29,558/-293）15 项检查全绿、状态 MERGEABLE/CLEAN，尚无人工评审；合并时机由仓库 owner 本人决定。
2. **最快验证层本机可跑通**：定向 Vitest 42/42 通过（自动配对脚本 22 项 + spatial 四个测试文件 20 项）、fast ESLint 零输出、`tsc --noEmit` 通过；Android `testDebugUnitTest` 本次在 integrate 树实跑 6 个测试类 17 项全过（构建日志为 27 个 Gradle task 全部执行；交付记录称协议 7/32 两线各 27 项 JVM 测试通过；需显式 JDK 21 与 Android SDK 35、build-tools 35）；上游全量复核 33,421 通过 / 201 跳过 / 1 项失败，唯一失败是 umask 077 下夹具脚本权限与断言不符的环境问题，umask 022 复测通过。
3. **安全配对与传输底座扎实**：原生 E2EE 为 TLS1.3 + leaf SPKI 固定 + AndroidKeyStore 保险库；`network_security_config` 全局禁明文、仅 loopback 放行；连接层做 LAN/中继/隧道等多路由竞速并缓存胜出路由；配对并发锁、原子登记与隧道集合跟踪齐备；TS 侧 abort/unsubscribe、事件移除与 `dispose()` 清理成体系。
4. **自动配对脚本与 runbook 已入库且带测试**：`scripts/spacepro-auto-pair.mjs` 与 shell 包装实现 daemon 握手核对、经 ADB 向 debug APK 私有目录一次性投递配对 offer、按工作区导入本机 Agent 会话（每运行时默认限 3 条）、dry-run/serial/port/import-limit；22 个单测全过；`skills/buffin-spacepro/SKILL.md` 覆盖前置条件、配对与路由故障转移。
5. **真实 Agent 往返有验收证据**：Codex 在协议 7/32 两代隔离宿主上首答约 9.2 秒，Mac 进程与原生转录的工作目录三方核对一致；Claude Code 在协议 7 正确进入所选目录，但首答受本机个人模型通路 502/429 阻塞（客户端无责，修复见 U8）。
6. **实体头显历史证据存在**：旧版包曾在实体 PICO Space Pro 完成配对恢复、收发消息并收到回复、冷启后同会话可见、独立 diff 窗开合、显式接管临时 PTY、12 轮/120 条历史加载；三张脱敏公开截图已登记为可分享证据。
7. **七个专项分支的核心修复多数已进入 PR 线**：配对归属与已验证配对复用、会话时间线与原生会话扫描、共享 `packages/terminal-view` xterm 终端、`apps/spatial/src/spatial/panels.ts` 场景与 detached 注册、Web 文档宿主策略、大体积拓扑节点层级、听写投递到请求输入/文档与审批送达回执、真实 git checkout 测试等，多以同主题重写提交进入 PR #569。
8. **品牌资产与 i18n 底座达标**：Android 启动器、自适应图标、PICO 三层 3D 与 SDF 图层、Web manifest 图标全部取自桌面海鹦原图，像素一致性与安全圆校验通过、PackageManager 回读三层彩色与三层 SDF；默认简体中文、中英键对齐测试完备；`scripts/check-doc-sync.mjs` 强制用户文档中英同步。

### 2. 哪里不行（按阻断程度排序）

1. **协议世代分裂——「直接不可用」最可能的架构根因**：在役日用 daemon 与头显已装包是协议 7（daemon 已连续运行约 12 天），而 PR 线与七个专项分支源码全部硬编码协议 32：`packages/api/src/hello.ts` 协议常量为 32；`apps/pico-apk/app/build.gradle.kts` 有 `check(daemonProtocol == 32)` 构建硬校验；原生握手版本不符即抛 VERSION_MISMATCH；`apps/daemon/src/protocol-gate.ts` 精确门禁、不协商。当前代码树直接构建的 APK 无法配对在役宿主。协议 7 源码只存于旧 lineage 提交与主克隆特性分支 tip；协议 32 tip 是双父 merge、合并结果取 32。仓库文档已明确记载该分裂与「daemon 与头显包一起升级」策略。**路线裁决是开工第一前置（T01、U1）。**
2. **当前 PR-head 日用包缺佩戴端到端验收**：最新日用包的真机记录止于后台安装、SHA 读回、签名/UID/首装时间保留与启动项解析，回执明确未发生头显 UI 启动与物理输入；手柄点选进首页、在真实宿主发起首条消息、两种空间窗口与独立终端接管、断线重连、冷启恢复、同版 30 分钟多窗口无崩溃与帧时/热状态采样均无证据。Space Program 线下真机测试期为 2026-12-04 至 12-18，作品提交截止 2026-12-19 09:00。
3. **视觉仍是「浅色 Web 后台」，与目标差距明显**：全部可见证据均为 macOS Chromium 离屏/CDP 截图；玻璃退化为约 97% 白平卡加通用投影，遮罩通过整个 shell `opacity:.62` 降级导致玻璃发灰、背景成均匀灰板；大面积死白、层级稀疏、深度平面不可见；Agent 身份是灰底字母方块，内置 Claude Code/Codex 未显示真实品牌图标，另有一套扁平深色变体；空会话只有纯文本与灰气泡、发送钮浅灰禁用，整体像线框；设置弹窗「保存更改」呈 42% 透明中灰实心、像不可点，且文案称含权限设置而画面只有模型/推理两项。对标产品基准的信息密度与品牌质感约为四成。玻璃折射、打光、边缘与透视效果必须真机复验。
4. **功能对齐桌面产品存在系统性缺口**：composer 仅纯文本、语音听写、停止（提交体只有 text），缺 `/` 命令、`@` 文件/文件夹引用、`$` 技能、自定义模板、图片附件、会话引用、随消息评论、按会话草稿持久化与未送达退回；权限四级（只读/工作区写/Auto/Full）运行中切换、审批持久化范围与拒绝理由缺失，且玻璃主线树没有会话设置/启动面板组件、建任务只透传标题+provider+首文本；会话阅读缺搜索、消息定位跳转、完整输出/换行/复制、子代理下钻、后台任务树与单独停止、上下文窗口百分比条；项目/任务看板、状态过滤、置顶归档、标签、优先级、任务编号、多仓库与 Spaces 不可用，官方头显文档明确「换阶段请在 Mac 看板操作」；diff 只读且每工作树最多取 16 个文本文件，无行级评论/批注/交付，也没有独立文件浏览与编辑面；工作流（发起/阶段/各 agent 状态/日志/预算/停止恢复）零入口、locale 无键；技能管理缺失；Android 侧无 NotificationChannel/NotificationManager，审批等待无法主动召回佩戴者；mutation 失败统一显示通用错误、丢弃 tRPC 错误码与 Agent 原话；无 Agent 安装/登录/版本检查、通知偏好、空闲进程策略与资源用量页。
5. **终端两套实现且有已知缺陷**：玻璃主线内嵌的 `components/TerminalPaneView.tsx` 是字符串拼 `<pre>` 加独立命令框的假终端，`apps/spatial/package.json` 未依赖仓内已有的 `@buffin/terminal-view`；PR 线共享 xterm 已实测多终端、独立窗、Take over、断线保留旧输出快照与 Shell 局部变量，但接管确认弹层 `.terminal-choice` 缺 `display:flex;flex-direction:column`，造成终端名与提示文字粘连、按钮 inline 漂浮；空任务不显示独立终端入口、用过终端切回空任务后入口仍隐藏；全部终端交互只在桌面 Chromium 验收，佩戴手柄/物理键盘/输入法未验；390px 窄窗下终端固定 220px 侧栏挤压控制台。
6. **八条工作线未合流**：PR 线加七个专项分支从同一基点平行开发，共同修改 `model/types.ts`、`model/use-workbench.ts`、`spatial/pico-host.ts`、`tests/spatial-scenes.test.ts` 与两张文档截图，并非堆叠关系；七个专项分支 tip 仅存本地、无 upstream/PR/独立 CI，`git cherry` 显示 pair/sync/terminal/webtrust/windows 等多个 tip 补丁与 PR 内版本 patch-id 不等价，存在重做或丢失风险。
7. **发布四类硬缺口**：头显现装包是 Android Debug 签名的 debuggable 包，同批七个侧载包共用同一台机器的调试键；仓库 release 块无 signingConfig、各工作树无 keystore；全仓没有 Buffin 中英隐私政策与可打开 URL、没有商店文案（上架准备目录目前只有其他产品的草案）；没有当前版本成套商店图（4–7 张 2560×1440 详情图、1024 图标与透明图层、横竖海报、演示视频），PR 仅嵌 2 张更早轮次的旧截图，现有中文截图含测试夹具项目名、空首页与脱敏抹块，不能当商店图；`apps/pico-apk/vibelab.yaml` 是空草稿且 `repo_visibility: private` 与实际公开仓库不符。换正式签名后 Android 拒绝同包名原位覆盖，头显 AndroidKeyStore 内配对与设备登记需重建。
8. **原生长运行/线程模型有隐患**：进程级单例持有三个 `SupervisorJob + Dispatchers.IO` 作用域与两个阻塞 `while(true)` 循环（本地桥 accept、隧道读帧）；teardown 路径齐备但只接到 `Application.onTerminate()`（真机通常不回调），`LaunchActivity.onDestroy` 仅注销权限请求器；连接池与本地服务随进程存活、靠进程回收。30 分钟无崩溃与佩戴点选首条消息仍无实测回执。
9. **自动配对的发布边界与端到端编排未闭环**：ADB 向 APK 私有存储投递一次性 offer 的链路只支持 debuggable 包；未来商店 release 包不能 run-as，只能在头显配对屏打开 Mac 上 `buffin pair` 生成的链接。kit 的零到英雄上手手册已有 Buffin 段，但其中关于自动同步第三家 Agent 会话的表述没有真实往返证据；「Agent 在安装部署时自动完成配对并导入已有配置」的编排、手册封装与验收证据尚未在新线验证。

### 3. 用户明确不满意或点名的点（对应意图地图编号）

- **B2.1 / X9（首用曾「直接不可用」）**：旧路径新建项目/任务后启动被宿主以工作目录缺失拒绝、零模型请求，是「能看到项目却无法真正使用」的根因。12-04 已补 Mac 目录选择/绑定组件，但佩戴手柄点选加首条消息的验收仍未做。
- **B2.2 / B2.3**：安装期自动配对必须闭环；配对指引要装进通用 Agent 技能目录与 kit 上手手册，让 Agent 读完仓库即可编排，而不是只存在于 Buffin 仓内。
- **B2.4 / N4**：目标是「连上即自动发现、进入就能用任一 Agent」；目前真实往返只覆盖两家内置运行时，点名的第三家运行时无接入与回执，菜单中第三个自定义运行时也无真实往返证据。
- **J1 / J11**：多 Agent 并行编排（工作流视图、各 agent 状态、日志、预算、停止/恢复）是用户反复强调的核心诉求，头显端当前零入口，属最大功能缺口之一。
- **I1 / I2 / I5 与反面清单 X 系列**：要求大厂产品质感、纯白液态玻璃、无黑边、有打光、真实品牌图标与克制动效；现状被直接评价为「不知道干什么、太丑、按钮无意义、直接不可用」。
- **X8 / DoD4**：composer 能力不得相对桌面产品大幅缩水。
- **J7 / DoD9 / DoD8 / H1 / C4 / S8**：PR 说明与媒体要完整；交付需多窗口加 30 分钟无崩溃、双眼帧时/热状态采样、带 VR 实机感视频与真机截图；比赛窗口与截止时间见上。
- **Top14 / R3 / R9 / R7 / C5**：正式签名、开发者账号与发行主体、隐私合规、参赛与雇主合规核查、约真机时间等均为本人决策或账户操作（见第四节；内部细节见私有笔记）。

## 二、待办表

> 「分区」列对应第三节 A–F；标「集成」的任务在六区并行完成后由集成代理执行。「真机」列：是 = 必须佩戴/实体设备留证；随 T04 = 代码与单测先行、真机证据并入 T04 验收战役；否 = 单测/浏览器截图即可。

| 编号 | 标题 | 优先级 | 工作量 | 需求编号 | 涉及目录或文件（Buffin 仓相对路径；注明 kit 者为本仓库） | 分区 | 验收方式（测试或截图） | 需真机 |
|---|---|---|---|---|---|---|---|---|
| T01 | 协议 7/32 路线裁决对照与基线协议常量统一 | P0 | M | B2.2；架构首要风险 A2-A6 | `packages/api/src/hello.ts`；`apps/daemon/src/protocol-gate.ts`；`apps/pico-apk/app/build.gradle.kts`；`apps/pico-apk/.../e2ee/BuffinPairingClient.kt`；`scripts/spacepro-auto-pair.mjs`、`scripts/spacepro-auto-pair.test.mjs`；裁决记录写入 kit 仓 `docs/iterate/` | A | 协议版本单点真相 grep 一致；auto-pair 22 测试、Android JVM 单测、spatial `tsc --noEmit` 全绿；握手版本不符路径有测试 | 是（握手终验） |
| T02 | 八条工作线收敛核对与不等价补丁移植 | P0 | L | J7；D1；arch21 | 七个专项工作树 tip 与 PR #569 head 的 `git cherry`/diff 核对；产出 kit 仓 `docs/iterate/convergence-checklist.md`；确认需移植的补丁按分区落入对应文件 | 集成（A 牵头） | 每个专项 tip 补丁有「已等价进入 PR / 需移植 / 丢弃」书面结论；移植后定向测试与 PR CI 全绿；扩展版 skill 差异比对结论 | 否 |
| T03 | 正式发布签名配置与 release 构建/CI 链路 | P0 | L | Top14；R9；release 二 | `apps/pico-apk/app/build.gradle.kts`（signingConfig 从环境变量/不入库的 keystore.properties 读取）；`apps/pico-apk/README.md`；`.github/workflows/` 发布作业；`scripts/check-secrets.mjs` | A | 先构建 spatial web（过 `verifyReleaseSpatialWeb`）再 `:app:assembleRelease`；用临时 keystore 验证签名与 `apksigner verify`；密钥扫描通过；正式 keystore 由 U3 生成 | 是（新签名包安装回归） |
| T04 | 当前候选包佩戴端到端与 30 分钟稳定性验收战役 | P0 | L | B2.1；B2.2；J7；DoD8/9；H1；C4；S8 | kit 仓 `docs/iterate/device-acceptance-checklist.md`（新建）；验收记录回填 `docs/user/pico-space-pro.md`；发现缺陷按分区开修复任务 | 集成（A 牵头，各区修缺陷） | 清单逐项留证：手柄/眼手点选首页、Mac 目录绑定、Codex 首条消息、主窗+diff/终端窗+拓扑、终端接管、断线重连、冷启恢复、Windows 宿主配对、30 分钟多窗无崩溃、帧时/热状态采样；截图与视频归档（脱敏后可公开） | 是（必须） |
| T05 | 纯白液态玻璃材质体系重做与三档截图/真机闭环 | P0 | L | I1；I2；I5；ux1/2/19；S3 | `apps/spatial/src/styles/tokens.css`（玻璃透明度、138° 高光、内反光、方向投影 token）；`apps/spatial/src/styles/workbench.css`（scrim blur+saturate、移除 shell `opacity:.62` 降级、弹窗材质）；新增 `apps/spatial/tests/visual/` 截图基线；原生 WebView 透明背景接缝归 A（`ui/BuffinSpatialWebView.kt`） | D | 浏览器 390×460、1280×800、WebSpatial 三档前后对比截图；材质/遮罩有视觉回归或布局断言；reduced-motion 不回归；T04 真机实拍复验玻璃与打光 | 是（玻璃真机复验） |
| T06 | 中英双语隐私政策与商店字段草案 | P0 | M | 上架硬缺口；R3；release 三 | 新增 `docs/legal/privacy-policy.zh.md`、`docs/legal/privacy-policy.en.md`；`docs/store/listing-zh.md`、`docs/store/listing-en.md`、`docs/store/review-notes.md`；可参照 kit 仓 `docs/compliance/` 既有草案结构 | F | 中英条款对齐；权限/数据去向与 `AndroidManifest.xml` 三项权限及「文件/会话/终端不出 Mac、无分析 SDK」事实逐条一致；发行主体与客服邮箱留占位待 U4 | 否 |
| T07 | 自动配对 UI 内闭环：首屏状态机、重新探测主按钮、高级手动链接、成功后选项目向导 | P1 | M | B2.2；ux6；parity2 | `apps/spatial/src/components/EmptyConnectCard.tsx`；`components/ConnectionSheet.tsx`；新增 `apps/spatial/src/features/hosts/`；文案片段 `apps/spatial/src/locales-fragments/B.zh.json`、`B.en.json` | B | 组件测试覆盖自动回环探测/重试/链接输入/配对成功跳转；390×460 截图；与 `spacepro-auto-pair` dry-run 参数联调一致 | 随 T04 |
| T08 | kit 零到英雄手册 Buffin 段重写与安装期编排演练 | P1 | M | B2.2；B2.3；parity2/22/23 | kit 仓 `skills/spacepro-zero-to-hero/SKILL.md`（Buffin 段）、`skills/spacepro/SKILL.md`；kit 仓 `docs/iterate/` 编排验收模板 | F | 手册命令与脚本实际参数/`--help` 一致；隔离目录 dry-run 走查；`scripts/zero-leak-audit.sh` 通过；删除无证据的第三方 runtime 自动同步承诺或标注待验 | 随 T04 |
| T09 | 多宿主/Hub 探测、配对后常用项目选择编排与导入回执 | P1 | L | B2.2；B2.4；N4；parity3/14；S7 | 新增 `apps/spatial/src/features/hosts/`；`components/CreateOrImportSheet.tsx`；`model/use-native-sessions.ts`；`tests/connection-ownership.test.tsx`；`tests/model-sync-store.test.ts` | B | 两家已验证 runtime 导入回归；导入有计数与回执；多宿主探测/选择单测；第三家 runtime 以真实往返证据决定接入或如实标注未验证 | 是（第二宿主/Windows） |
| T10 | Agent 真实品牌图标与白色玻璃品牌锁版 | P1 | M | I5；ux3/4；parity 四 | `components/ProviderIdentity.tsx`；`components/provider-identity.css`；`components/ProviderIdentity.sources.md`；`components/BuffinBrand.tsx`；`tests/provider-identity.test.tsx`、`tests/provider-art.test.ts`；`apps/spatial/public/icons/**` 与新增 `public/brand/**`；APK 内 provider 资源打包接缝归 A | D | 扩展 provider 身份测试：内置 runtime 显示真实品牌、自定义 runtime 统一玻璃头像；删除扁平深色变体；启动屏/连接卡/侧栏锁版截图 | 否 |
| T11 | 会话页信息密度与排版对标产品基准 | P1 | M | I5；ux5；parity7 | `components/SessionFoldView.tsx`；`SessionStepCard.tsx`；`ApprovalCard.tsx`；组件同目录新增 CSS；会话渲染相关测试 | E | 默认渲染 runtime 头像/模型/目录/时间/工具步骤/审批卡；消息列 760–820px 居中；390 与 1280 截图对比；fold/分页测试不回归 | 否 |
| T12 | 以共享 xterm 终端替换主线假终端并接入 workspace 包 | P1 | L | parity10；ux8；D1 | `apps/spatial/package.json`（依赖 `@buffin/terminal-view`）；`components/TerminalPaneView.tsx`；`components/spatial-terminal-theme.ts`；`packages/terminal-view/src/**`；`tests/terminal-pane.browser.test.tsx`；`vitest.config.browser.ts`；`scripts/test-tiers.mjs` | C | 浏览器终端测试全过；`scripts/check-boundaries.mjs` 与 workspace 门禁通过；桌面 Chromium 真实 PTY 冒烟；删除字符串拼 `<pre>` 实现 | 随 T04 |
| T13 | 终端接管确认布局修复、断开文案消歧、空任务入口逻辑 | P1 | S | ux9/10；parity10 | `styles/terminal-pane.css`（`.terminal-choice` 补纵向 flex+gap）；`components/TerminalPaneView.tsx`；`tests/terminal-pane.browser.test.tsx`；新文案交 F 合入 `locales/*/common.json` | C | 新增浏览器布局断言（名称与提示不粘连、按钮不漂浮）；空任务/切回空任务终端入口可见性测试；中英新文案「接管终端（其他窗口将断开，进程继续运行）」 | 随 T04 |
| T14 | 3D Topology 入口落地或就绪前移除，并升级为空间导航中枢 | P1 | L | ux11；S4；parity 一/空间 | `components/TopologyStage.tsx`；`TopologyPane.tsx`；`model/topology.ts`；`spatial/scenes.ts`；`spatial/panels.ts`；`App.tsx`；`styles/topology.css`；`tests/detached-topology.test.ts`、`tests/spatial-scenes.test.ts`；`apps/spatial/public/models/**`；原生体积节点增强（`ui/BuffinTopologyVolume.kt` 等）归 A | C | 菜单项有真实路由与组件落地（或移除）；节点选择联动主窗任务测试；凝视状态气泡/按项目分区为增量；浏览器与真机拓扑截图 | 是（眼动/捏合） |
| T15 | 空间多窗一键布局、位置记忆与真实纵深材质 | P1 | L | ux15；S2；S3 | `spatial/runtime.ts`（五个 Z 平面与 `--xr-back`）；`spatial/scenes.ts`；新增 `features/layout/`；`App.tsx`；本区组件样式（材质 token 由 D 提供） | C | 一键铺排会话主窗+终端/变更副窗+拓扑体积；布局持久化测试；坚持共享窗口模式（不触发独占 Stage）；真机多窗截图 | 是 |
| T16 | 眼手输入深化：凝视悬停焦点、dwell 进度、pinch 按压反馈、射线状态 | P1 | M | S1；ux16；Ergonomics | 新增 `spatial/gaze-input.ts`；`components/TopologyStage.tsx`；`components/LeftWingNav.tsx`；审批/提问整卡可点在 `components/InputRequestCard.tsx`（E 区接缝）；原生 Hover/Interactable 已接 PICO SDK | C | Web 单测覆盖 dwell/焦点态；主 CTA 有按压反馈；目标 ≥60px、字号 ≥17px 与 ergonomics JVM 规格测试保持绿；真机眼动验收 | 是 |
| T17 | 克制动效体系（spring/时长 token、sheet/seg/流式/detach） | P2 | S | ux14 | `styles/tokens.css`（动效 token）；`styles/workbench.css`（关键帧与过渡）；各组件只消费 token | D | 200–320ms 动效规范落地；`prefers-reduced-motion` 降级有测试/截图；CSS keyframes/transition 扫描符合规范 | 否 |
| T18 | 原生长运行生命周期与线程/连接 teardown 加固 | P1 | L | arch22；DoD8；H1 | `apps/pico-apk/.../platform/SpatialApplication.kt`；`platform/LaunchActivity.kt`；`state/SpatialSessionState.kt`；`e2ee/BuffinConnectionManager.kt`；`e2ee/BuffinE2eeTunnel.kt`；`e2ee/BuffinLocalBridgeServer.kt` | A | 扩展 JVM 单测覆盖 teardown 幂等与作用域取消；连接/线程计数采样无泄漏；支撑 T04 的 30 分钟无崩溃与内存曲线 | 是 |
| T19 | 原生系统通知通道与审批/事件转发（含通知权限） | P1 | M | parity13；S6 | `apps/pico-apk/app/src/main/java/dev/buffin/spatial/` 下新增通知控制器；`bridge/BuffinPicoHostBridge.kt`；`AndroidManifest.xml`（按 targetSdk 35 评估通知运行时权限）；对应 JVM 测试 | A | 通道创建与 agent.signals 事件映射单测；真机制造审批等待时系统通知出现且可点回应用 | 是 |
| T20 | Web 通知状态、窗口角标与待办推窗联动 | P1 | M | parity13；S6 | 新增 `apps/spatial/src/features/notifications/`；`model/use-live-subscriptions.ts`；`spatial/pico-host.ts`；通知角标为特性自带组件 | B | 信号→通知列表/角标状态单测；审批等待条目可跳转；与 T19 原生通道联调 | 随 T04 |
| T21 | composer 能力对齐桌面：命令/引用/技能/模板/附件/草稿/退回 | P1 | L | X8；DoD4；parity5；ux 语音条 | `components/AgentComposer.tsx`；新增 `features/composer/`；`model/use-workbench-mutations.ts`；提交体经 `model/daemon-adapter.ts`（E 主责，跨区新方法走集成接缝）；语音 mic pill 改图标+状态（与 T34 原生语音衔接）；文案片段 E | E | 单测覆盖 `/`、`@` 引用、`$` 技能菜单、图片 ≤8 张/单张 10MiB 校验、按会话草稿持久化、未送达退回；浏览器交互测试全过 | 否（语音随 T04） |
| T22 | 权限四级与模型/设置面板两线合一、审批拒绝理由 | P1 | L | B0.4；parity6；ux13 | `components/SessionSettingsPanel.tsx`；`components/session-settings.css`；`components/AgentLaunchPanel.tsx`；`components/agent-launch.css`；新增 `features/settings/`；`model/use-workbench-mutations.ts`；`components/InputRequestCard.tsx`（拒绝理由输入）；`tests/session-settings-panel.test.tsx`、`agent-launch-panel.test.tsx`、`daemon-approvals.test.ts` | E | 按 provider 能力矩阵测试（如 Claude 模型/字段数、Codex 模型/字段数）；权限运行中切换与拒绝理由提交测试；390×460 内字段可见或可滚动且与文案一致截图 | 否 |
| T23 | 全局按钮/控件状态与设置弹层视觉修正 | P1 | S | ux13；ux16 焦点 | `styles/workbench.css`（无改动保存钮用描边/低强调，取消 42% 透明灰实心）；`styles/tokens.css`（焦点环、禁用态 token） | D | 组件截图对比；禁用/无改动/可提交三态断言；焦点环在凝视与键盘下可见 | 否 |
| T24 | 导航与入口层级精简（语言进设置、刷新进视图、设置显式入口、Ellipsis 收敛） | P1 | S | ux12；ux11 | `components/LeftWingNav.tsx`；`components/PrimaryDeck.tsx`；`App.tsx`；`tests/action-surfaces.test.tsx`、`workbench-panels.test.ts`；新设置入口经 panels 自动发现注册（C 的注册表接缝） | C | 动作面测试更新且每个 Ellipsis 项均有真实落地；语言切换在设置内可用；390 截图 | 否 |
| T25 | 会话阅读深度：搜索、消息定位、完整输出复制、子代理下钻、上下文百分比 | P1 | L | parity7 | `components/SessionFoldView.tsx`；`SessionStepCard.tsx`；新增 `features/reading/`；会话渲染与折叠相关测试；`packages/session-fold/` 如需扩展 | E | 搜索/按消息跳转/输出复制/上下文占用条单测；长历史分页与 B 区历史测试不回归 | 否 |
| T26 | 项目/任务只读浏览与状态过滤（列表、待我/未读/运行中、搜索） | P1 | M | parity8 | 新增 `apps/spatial/src/features/projects/`（面板+状态+测试+文案片段）；`model/daemon-adapter.ts`（E 主责）；`tests/project-git-status.test.ts`；面板经 C 区 panels 自动发现注册挂入，不改 `App.tsx`/`panels.ts` | E | 列表/过滤/搜索单测与截图；数据来自主仓 tRPC，不新造后端 | 否 |
| T27 | 评审/评论与文件浏览面（文件树、文本阅读、行级评论、批量交付回执） | P1 | L | parity9；writes 增量 | `components/DiffReviewView.tsx`；`spatial/document-host.ts`；`tests/diff-review.test.ts`、`document-host.test.ts`、`daemon-checkout.real-git.test.ts`；新增 `features/review/`、`features/files/`；diff 16 文件截断提示保留并提供加载更多 | E | 真实 git checkout 测试；行级评论与交付回执单测；文件树/阅读浏览器测试；与原生 `SpatialDocumentHost` 策略（A 已在 PR 线）联调 | 否 |
| T28 | 工作流入口与空间视图（发起、阶段、agent 状态、日志、预算、停止/恢复、审批） | P1 | L | J1；J11；parity11 | 新增 `features/workflows/`（组件+状态+测试+文案片段 E）；经 panels 自动发现注册；复用主仓 workflows tRPC 契约 | E | 工作流列表/详情/停止恢复/审批应答单测与浏览器测试；中英键经片段合入；390 与 1280 截图 | 否 |
| T29 | 当前版本商店成套素材与 PR #569 媒体补齐 | P1 | L | J7；DoD9；release 四/五 | 合格图入库 `docs/assets/pico-space-pro/**`（F 拥有）；素材规格与导出脚本放 kit 仓 `docs/iterate/` 或 `scripts/`；截图生产依赖 T05 视觉基线与 T04 真机 | F | 4–7 张 2560×1440 中文详情图、1024 图标与 2–3 透明图层、横竖海报、1080p 视频及封面；无脱敏灰块/测试夹具名/抹块；泄漏审计通过；PR 正文更新需 U7 授权 | 是（最终签名包真机） |
| T30 | 文档与 i18n 同步、用户可见串扫描、AGENTS 布局清单补全 | P1 | M | release10；arch11；ux18 | `docs/user/pico-space-pro.md`；`docs/zh-Hans/user/pico-space-pro.md`；`apps/spatial/src/locales/en/common.json`、`zh-Hans/common.json`；`apps/spatial/src/i18n/index.tsx`（片段合并）；`apps/spatial/tests/i18n.test.ts`；根 `AGENTS.md`；`scripts/check-doc-sync.mjs` | F | 中英文档同步门禁绿；i18n 键对齐测试绿；新增「用户可见串必须经 t()」扫描；AGENTS 布局补 `packages/e2ee`、`packages/terminal-view`、`apps/pico-apk` | 否 |
| T31 | 合流后全量门禁与分层测试验证 | P1 | M | arch16/21；AGENTS Verification | 集成阶段运行根 `bun run check`（边界/CJK/i18n/视觉 token/CSP/密钥等）、`scripts/check-boundaries.mjs`、`scripts/check-secrets.mjs`、Vitest 默认层+浏览器层+集成 tiers、Android 单测；按 `.githooks`/verify:push 流程 | 集成 | 全量结果留档；已知 umask 项以 umask 022 复跑；CI 全绿后方可合并 | 否 |
| T32 | 终端窄窗几何：<760px 顶部标签/抽屉与断点标定 | P2 | S | ux20；parity10 | `styles/terminal-pane.css`（去掉固定 220px 挤压）；`components/TerminalPaneView.tsx`；终端浏览器布局测试 | C | 390px 宽截图无挤压；断点按 PICO 物理窗口 dp（主座舱/Diff/Topology 几何见原生 `Main.kt`，归 A 参考）而非仅 CSS px | 否 |
| T33 | 壳层响应式与超大空间窗 padding/最大宽度标定 | P2 | S | ux20 | `styles/tokens.css`；`styles/workbench.css`（shell 10px padding、内容列最大宽度居中） | D | 390/1280/空间窗三档截图；无横向溢出 | 否 |
| T34 | 空间音频与统一语音链路（提示音、TTS/语音指令、麦克风状态） | P2 | M | S5；ux17；E2.3 | `apps/pico-apk/.../bridge/VoiceDictationController.kt` 及新增音频/语音指令控制器；`apps/pico-apk/.../AndroidManifest.xml` 麦克风权限；TS 侧 composer 语音状态接线并入 T21 | A | 无 RecognitionService 时仍如实返回 `speech_service_unavailable`；提示音可静音且不抢占麦克风；JVM 单测；真机语音审批演练 | 是 |
| T35 | 技能管理面与 composer `$` 技能选择 | P2 | M | parity12 | 新增 `features/skills/`（个人/项目/插件层列表、开关、安装更新删除入口）；`components/AgentComposer.tsx` 的 `$` 菜单（与 T21 同文件，由 E 同区顺序完成）；复用主仓 skills tRPC | E | 技能列表/开关/选择单测；无技能时空态；浏览器截图 | 否 |
| T36 | 类型化错误展示与设置深度（Agent 原话、运行时安装/登录/版本、通知偏好、资源用量） | P2 | M | parity15 | `model/use-workbench-mutations.ts`；新增 `features/settings/` 扩展；错误展示组件；复用主仓错误码契约 | E | mutation 失败展示 tRPC 错误码与 Agent 解释的测试；设置项与 daemon 能力一致 | 否 |
| T37 | 看板阶段操作与项目体系深化（卡片阶段、归档恢复、标签、优先级、任务编号、多仓库） | P2 | L | parity8 | 新增 `features/projects/` 深化；`model/daemon-adapter.ts`；`DiffReviewView.tsx` 的 fast-forward/完成动作保留 | E | 阶段移动/归档/标签单测；与 Mac 看板数据一致；头显不替代复杂看板操作的边界有文案说明 | 否 |
| T38 | Windows 宿主配对端到端与双宿主空间并排 | P2 | M | parity14；S7；N4 | `features/hosts/`（B 区）；`ConnectionSheet.tsx`；原生路由竞速已支持；Windows ConPTY 已过协议 32 实测 | B | 头显配对 Windows 宿主、发消息、终端端到端留证；Mac+Windows 双宿主会话/终端并排截图 | 是 |
| T39 | 比赛交件清单与授权/合规材料核对 | P1 | S | J7；release 六-6；Top14 | kit 仓 `docs/iterate/contest-checklist.md`（新建）；`docs/store/` 材料；核对 Apache-2.0 依赖、海鹦品牌与第三方图标授权、独立参赛范围；雇主合规核查结论见私有笔记 | F | 交件清单逐项有责任人/状态；提交截止前完成 U6 决策；任何对外提交需本人授权 | 否 |

### 任务与来源覆盖对照

- `ux.md` 20 条建议：1→T05；2→T05；3→T10；4→T10；5→T11；6→T07；7→T24（空工作台主 CTA 并入导航精简）；8→T12；9→T13；10→T13；11→T14/T24；12→T24；13→T22/T23；14→T17；15→T15；16→T16；17→T34/T21；18→T30；19→T05/T29；20→T32/T33。
- `parity.md` 15 条缺口：1→T04/T07/T22；2→T07/T08；3→T09；4→T09；5→T21；6→T22；7→T25；8→T26/T37；9→T27；10→T12/T13/T32/T04；11→T28；12→T35；13→T19/T20；14→T09/T38；15→T36。空间能力 S1–S8：S1→T16；S2→T15；S3→T05/T15；S4→T14；S5→T34；S6→T19/T20；S7→T09/T38；S8→T04/T29。D1→T02/T31。
- `release.md` 24 条结论：PR/CI/拓扑→T02/T31；签名/版本→T03/U2/U3；隐私文案→T06/U4；测试与真机→T04/T18；素材/PR 媒体→T29；skill 边界→T01/T08；比赛路线→T39/U6/U7/U8。
- `arch.md` 风险：协议分裂→T01/U1；共享文件冲突→第三节接缝规则与 T02；线程模型→T18；工具链漂移→T03/T31 与第五节；并行写入协调→U9。

## 三、工作分区说明（A–F，文件范围互不重叠）

六个分区对应六个可并行的 git worktree。建议都从 PR #569 head（功能最全、CI 绿）切基线分支；T01 的协议裁决结果由 A 区在自己分支落地，集成阶段统一合入。每个代理只改本区清单内文件；新功能一律放在本区 `features/<name>/` 新目录，自带组件、样式、测试与文案片段。

### A 区｜协议基线 · 原生壳 · 签名发布（任务 T01、T03、T18、T19、T34）

目录与文件范围（Buffin 仓）：

- `packages/api/src/hello.ts`；`apps/daemon/src/protocol-gate.ts`（仅协议门禁相关）。
- `apps/pico-apk/` 全目录：`app/build.gradle.kts`、`app/README.md`、`vibelab.yaml`、`src/main/AndroidManifest.xml`、`src/main/res/**`、全部 Kotlin（`e2ee/**`、`platform/**`、`state/**`、`bridge/**`、`ui/**`、`Main.kt`）与 `src/test/**`。
- `scripts/spacepro-auto-pair.mjs`、`scripts/spacepro-auto-pair.sh`、`scripts/spacepro-auto-pair.test.mjs`；`skills/buffin-spacepro/**`。
- `.github/workflows/` 中 APK/签名/发布作业；`scripts/check-secrets.mjs`。

边界说明：原生拓扑容器、WebView、语音、通知的 Kotlin 改动全部归 A；C/E 区任务需要的原生接缝（拓扑节点增强、透明 WebView、通知通道、语音指令）在任务卡中注明，由 A 区同批或集成阶段提供，C/E 不直接改 Kotlin。

### B 区｜配对连接 · 宿主同步 · 宿主生态（任务 T07、T09、T20、T38）

目录与文件范围（Buffin 仓 `apps/spatial/`）：

- `src/model/use-connection.ts`、`src/model/use-live-subscriptions.ts`、`src/model/use-native-sessions.ts`、`src/model/session-timeline.ts`。
- `src/spatial/pico-host.ts`、`src/spatial/sync-channel.ts`。
- `src/components/ConnectionSheet.tsx`、`EmptyConnectCard.tsx`、`CreateOrImportSheet.tsx`、`PairingLinkField.tsx`。
- `tests/connection-ownership.test.tsx`、`model-sync-store.test.ts`、`daemon-history.test.ts`、`standalone-connection.test.ts`。
- 新目录 `src/features/hosts/`、`src/features/notifications/` 与本区文案片段 `src/locales-fragments/B.zh.json`、`B.en.json`。

边界说明：`daemon-adapter.ts` 与 `model/types.ts` 归 E 区；B 需要的新适配方法/类型字段以接口清单形式交集成阶段合并，B 不在并行期改这两个文件。

### C 区｜终端 · 拓扑 · 空间外壳与多窗（任务 T12、T13、T14、T15、T16、T24、T32）

目录与文件范围（Buffin 仓）：

- `packages/terminal-view/**`（共享 xterm 视图包）。
- `apps/spatial/src/components/TerminalPaneView.tsx`、`TopologyStage.tsx`、`TopologyPane.tsx`、`LeftWingNav.tsx`、`PrimaryDeck.tsx`、`spatial-terminal-theme.ts`。
- `apps/spatial/src/model/topology.ts`；`apps/spatial/src/spatial/scenes.ts`、`runtime.ts`、`panels.ts`、新增 `gaze-input.ts`；`apps/spatial/src/App.tsx`。
- `apps/spatial/src/styles/terminal-pane.css`、`styles/topology.css`。
- `apps/spatial/package.json`（workspace 依赖）；`vitest.config.browser.ts`；`scripts/test-tiers.mjs`。
- `apps/spatial/tests/terminal-pane.browser.test.tsx`、`detached-topology.test.ts`、`spatial-scenes.test.ts`、`workbench-panels.test.ts`、`action-surfaces.test.tsx`。
- 新目录 `apps/spatial/src/features/layout/` 与文案片段 `src/locales-fragments/C.zh.json`、`C.en.json`。

边界说明：C 区负责把 `spatial/panels.ts` 改成 `import.meta.glob('./features/**/register.tsx')` 自动发现注册；此后 B/E/F 的新面板只在各自 feature 目录加 register 文件，不再改 `panels.ts` 与 `App.tsx`。全局 `tokens.css`/`workbench.css` 归 D，C 只写终端/拓扑/布局专属样式。

### D 区｜视觉玻璃 · 品牌 · 设计系统（任务 T05、T10、T17、T23、T33）

目录与文件范围（Buffin 仓 `apps/spatial/`）：

- `src/styles/tokens.css`、`src/styles/workbench.css`。
- `src/components/ProviderIdentity.tsx`、`src/components/provider-identity.css`、`src/components/ProviderIdentity.sources.md`、`src/components/BuffinBrand.tsx`。
- `public/icons/**`、新增 `public/brand/**`；`public/models/**` 归 C（拓扑 3D 资产）。
- `tests/provider-identity.test.tsx`、`tests/provider-art.test.ts`；新增 `tests/visual/` 截图基线脚本与基线图（基线图不进商店素材目录）。
- 文案片段 `src/locales-fragments/D.zh.json`、`D.en.json`。

边界说明：D 只改全局材质/ token 与品牌身份组件；各业务组件的布局与专属 CSS 归对应功能区（E 的会话/设置/评审样式随 E，C 的终端/拓扑样式随 C）。

### E 区｜会话工作台 · Agent 能力 · 功能对齐（任务 T11、T21、T22、T25、T26、T27、T28、T35、T36、T37）

目录与文件范围（Buffin 仓 `apps/spatial/`）：

- `src/model/types.ts`、`daemon-adapter.ts`、`use-workbench.ts`、`use-workbench-mutations.ts`、`use-voice-dictation.ts`。
- `src/components/AgentComposer.tsx`、`InputRequestCard.tsx`、`ApprovalCard.tsx`、`SessionFoldView.tsx`、`SessionStepCard.tsx`、`SessionSettingsPanel.tsx`、`session-settings.css`、`AgentLaunchPanel.tsx`、`agent-launch.css`、`DiffReviewView.tsx`。
- `src/spatial/document-host.ts`；`packages/session-fold/**`。
- `tests/` 中会话/设置/启动/审批/diff/文档宿主/git checkout/项目状态相关文件：`session-fixture.ts`、`local-daemon-fixture.ts`（共享夹具，他区只读引用）、`session-settings-panel.test.tsx`、`agent-launch-daemon.test.ts`、`agent-launch-panel.test.tsx`、`daemon-approvals.test.ts`、`daemon-checkout.real-git.test.ts`、`diff-review.test.ts`、`document-host.test.ts`、`project-git-status.test.ts`。
- 新目录 `src/features/composer/`、`reading/`、`settings/`、`projects/`、`review/`、`files/`、`workflows/`、`skills/`；文案片段 `src/locales-fragments/E.zh.json`、`E.en.json`。

边界说明：E 是工作台核心与数据适配层 owner；B/C 需要的 adapter 新方法与 types 新字段在任务卡中列接口，集成阶段由 E 分支统一合入。`AgentComposer.tsx` 内 T21 与 T35 同区顺序完成，避免两区同改。

### F 区｜文档 · i18n · 素材 · kit 编排（任务 T06、T08、T29、T30、T39）

目录与文件范围（跨两个仓库，与 A–E 零重叠）：

- Buffin 仓：`docs/**` 全部（含 `docs/user/pico-space-pro.md`、`docs/zh-Hans/user/pico-space-pro.md`、`docs/assets/pico-space-pro/**`、新增 `docs/legal/**`、`docs/store/**`）；`apps/spatial/src/locales/en/common.json`、`apps/spatial/src/locales/zh-Hans/common.json`、`apps/spatial/src/i18n/index.tsx`（片段合并）、`apps/spatial/tests/i18n.test.ts`；根 `AGENTS.md`；`scripts/check-doc-sync.mjs`。
- kit 仓（当前仓库 `pico-space-pro-kit`）：`skills/spacepro/SKILL.md`、`skills/spacepro-zero-to-hero/SKILL.md`、`docs/iterate/**`（本清单、`convergence-checklist.md`、`device-acceptance-checklist.md`、`contest-checklist.md` 等过程文档）。

边界说明：F 是唯一合并各分区文案片段到 `common.json` 的角色，并负责把合格截图/视频入库；PR 正文与商店提交等外部写操作只准备草稿，执行需 U7/U2/U6 授权。

### 集成阶段（不由六个并行代理承担）

- T02 收敛核对与补丁移植、T04 真机验收战役、T31 全量门禁。
- 接缝合并顺序建议：T01 协议基线（A）→ T02 收敛补丁 → C 的 panels 自动发现 → 各 feature 注册 → F 合并文案 → E 合并 adapter/types 接口 → T31 全量验证 → T04 真机。
- worktree 建立示意（在 Buffin 主仓 gitdir 下，基线替换为裁决后锁定的提交）：

```bash
git worktree add ../buffin-wt-A -b iterate/A-protocol-release <base>
git worktree add ../buffin-wt-B -b iterate/B-connection-hosts <base>
git worktree add ../buffin-wt-C -b iterate/C-terminal-topology-shell <base>
git worktree add ../buffin-wt-D -b iterate/D-glass-brand <base>
git worktree add ../buffin-wt-E -b iterate/E-session-parity <base>
git worktree add ../buffin-wt-F -b iterate/F-docs-i18n-assets <base>
# F 区的 kit 仓文件（skills/ 与 docs/iterate/）在本 kit 仓自己的工作树中作业
```

## 四、必须由用户本人做的事项

以下均为账户、授权、硬件在场或商业决策，代理只能准备材料与草稿，不能代行；涉及的内部记录位置见私有笔记。

1. **U1 协议路线裁决（T01 前置）**：二选一——(a) 把七条新切片与 PR 线功能移植到协议 7 旧 lineage 出包，继续匹配在役日用 daemon 与现装包；(b) 把日用 daemon 升级到协议 32 并同步更换头显包、重建配对。需同时确认日常使用连续性与回滚安排。
2. **U2 开发者账号与应用创建**：登录/注册 PICO 国区开发者账号，完成个人或组织实名与资质认证；在控制台创建 Buffin 应用，核对包名 `dev.buffin.spatial` 占用、应用类型与 Space Pro 设备/后台权限（包名与类型创建后不可改）。注册、认证、提交均需本人操作。
3. **U3 发布签名密钥**：生成并离线长期保管独立发布 keystore（替换本机共享调试键），配置 release signing 与 CI 密钥；密钥、口令不得入库或出现在对话/日志。新键签名后头显上的 debug 包不能原位覆盖，需卸载后安装 release 包并重新配对；旧版回滚 APK 的存放位置见私有笔记。
4. **U4 发行主体与隐私合规**：确定法定发行主体名称与公开客服邮箱；确认中英隐私政策托管为可打开 URL（覆盖配对与设备凭据、E2EE 传输、麦克风听写、文件/会话/终端始终在 Mac、无第三方分析 SDK、数据清理）；产出中英文商店字段与审核备注；按控制台要求准备软件版权证明与备案口径。
5. **U5 约真机时间并在场配合 T04**：头显当前用于其他用途，佩戴验收需预约整块时间；本人或授权操作者在场完成手柄/眼手点选、权限弹窗与 30 分钟稳定性观察；验收期间避免并行改写/备份活动干扰（见 U9）。
6. **U6 商业与比赛决策**：按私有笔记中的合规条目完成雇主利益冲突/外部参赛核查后，决定 Buffin 是否报名 2026-12-19 截止的 Space Program、是否走 Vibe Lab 或消费者商店；报名、商店提交、对外发送素材均需本人明确授权。
7. **U7 PR #569 合并与发布决策**：是否先把七个专项分支的独有补丁与扩展版 skill 收敛进 PR、补齐媒体，再按仓库 Conventional Commits/squash 规则合并（当前 CI 绿、账号有仓库管理权限）；合并后须先构建 spatial web 再出正式签名 release；PR 正文/媒体的对外更新需本人确认。
8. **U8 本机模型通路修复**：Claude Code 首答失败定位为本机个人转发器/模型通路的 502/429（Codex 通路两代协议均验证通过）；若对外演示需要 Claude 通路，由本人检查并修复转发器或模型配置，代理可在授权后做只读诊断。
9. **U9 并行写入协调**：六个 worktree 开工前确认集成写入者单一、备份与回滚位置就绪；侦察期间观察到本机存在并行备份/改写活动，多会话并发时共享 git stash 与工作树需按 worktree 规则隔离，避免互相覆盖。

## 五、不确定与待核

1. **协议路线工作量未定**：若选协议 7 路线，PR 线其后 65 个提交中依赖协议 32 契约大改（上游 #556）与大文件分片（#571）、桌面 tab 稳定性（#570）的部分需要逐项反向移植评估；协议 32 tip 的双父 merge 本身无文件 diff，但历史拓扑复杂，T02 需先出对照。
2. **专项补丁等价性需人工核对**：`git cherry` 对多个专项 tip 给出不等价信号，但 patch-id 不等价不代表功能缺失（可能是重写）；pair/sync/terminal/webtrust/windows 的 tip 补丁与扩展版 skill（两版字节数不同）需 T02 逐子系统比对。
3. **真机视觉结论未知**：玻璃材质、打光、折射、无黑边与彩色透视效果目前只有 Chromium 截图证据；原生 WebView 纯白背景与 Translucent 主题在真机上的实际表现、玻璃透明度对帧率/热状态的影响，必须由 T05+T04 真机复验后才能锁定视觉参数。
4. **第三家 Agent 运行时状态未知**：点名的 Antigravity 会话无接入与回执；运行时菜单中第三个自定义运行时无真实往返证据；T09 以实测结果决定接入、适配或在 UI/手册中如实标注「未验证」，不得保留无证据承诺。
5. **Windows 与双宿主未端到端**：Windows 协议 32 ConPTY 已在真实环境通过，但头显连接 Windows 宿主的配对、聊天与终端端到端未测；Mac+Windows 双宿主并排依赖该结果与路由实测（T38）。
6. **平台规则与截止时间需复核**：国区开发者认证周期、软件版权证明与备案口径、商店素材规格、Space Program 截止与真机测试期均来自 2026-12-04 侦察记录（私有意图地图与验收目录）；开工/提交前以官方控制台与活动页面当日信息为准。
7. **签名迁移的配对重建影响**：发布键与调试键不同，换签后设备凭据（AndroidKeyStore）与配对关系必须重建；若选择先继续侧载演示，需明确 debug 包与 release 包两条线的设备安排，避免验收证据混淆签名版本。
8. **工具链版本漂移**：仓库 pin bun 1.3.14 而本机 shim 为 1.4.5；默认 Java 为 Temurin 25 而 Gradle 8.13/AGP 8.13.2 需 JDK 17/21（本机 temurin-21 与 Android platform-35、build-tools 35.0.0、Gradle 8.13 缓存就绪）；T03/T31 需把 JDK21 与 bun 版本固化到构建说明或工具链配置。
9. **测试环境项**：上游全量唯一失败用例与 umask 相关，需在标准 umask 下复跑确认；浏览器层另有一个桌面 tooltip 超时用例单独重跑通过；合并门禁以远端 CI 与 T31 本地全量结果为准。
10. **证据时效**：本清单基于 2026-12-04 13:05 前的只读侦察；PR head、CI 状态、远端分支与设备状态可能已变化，T02/T31 开工前先做只读 `git fetch` 与 `gh pr view 569` 复核，再锁定 worktree 基线。
11. **公开文档边界**：本清单已剔除地址、序列号、指纹、内部主机/群名、人名与凭据；后续任务卡若需引用验收证据或合规结论，统一写「见私有笔记」或引用仓库内相对路径，不把私有目录内容复制进公开文档。

---

*本清单由四份只读侦察报告合并生成，供六个并行分区与集成阶段直接开工；任务状态、验收证据与合并记录建议回写本文件或 `docs/iterate/` 下的过程文档。*
