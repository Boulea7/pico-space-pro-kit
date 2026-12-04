# 协作看板 · Claude 泳道

> 维护者：Claude Code（调度）＋ haiku/sonnet 子代理。Codex 会话并行进行，主工作树 `pico-space-pro-kit` 归 Codex；Claude 在独立 worktree `pico-space-pro-kit-claude`（分支 `claude/takeover-board`）工作，只新增文件或在独立分支修改，避免与 Codex 同时写同一文件。
>
> 状态图例：⏳ 进行中 · ✅ 完成并验证 · 🧪 已完成待实机 · 🔁 交叉评审中 · ⛔ 阻塞（需用户）

## 当前工作流

最后更新：2026-12-04 04:40 CST（自动落库：每 5 分钟审计后提交推送 `docs/`）

| # | 工作流 | 模型 | 状态 | 产出位置 |
|---|---|---|---|---|
| W1 | 深读两段会话 + 审计全部项目仓库与设备（只读） | haiku | ✅ 66 项主待办 | `docs/handoff/MASTER_BACKLOG.md` |
| W2 | 全网调研 27 主题 + 逐篇事实核查 | haiku | ✅ 28 篇已落库并逐篇核查（含补跑的 B 站、赛博朋克/梗素材、NetSight 协议 3 篇）；目录 README 正在补入新增 2 篇 | `docs/research/claude-sweep/` |
| W3 | 三段会话全部用户提示词的抽象与拆分（意图地图） | haiku→opus | ⏳ | 私有笔记；脱敏版进看板 |
| W4 | OpenLark 只读回扫（近 4 天 + 指定文档） | haiku | ✅ | 私有笔记 + 可公开经验 |
| W5 | 两段 trace 复盘 + 115 条提示词逐条验收 + 自我改进手册 | haiku | ✅ 复盘 23/29 段、验收 98/115（均分 7.6），漏掉的补跑中；手册含 25 条硬规则、30 项评审清单、25 项重做清单 | `docs/handoff/TRACE_CRITIQUE.md` `PROMPT_FULFILLMENT.md` `AGENT_LESSONS.md` `SOURCES_FROM_TRACES.md` `AGENT_PLAYBOOK.md` |
| W6 | 交付物视觉评审（94 组截图/视频 + 7 个 PR） | haiku | ✅ 94/94 组（首轮 74 组均分 6.1，补评 20 组均分 6.9）；含拍摄规范、白色玻璃规范 v0、9 条新共性问题 | `docs/handoff/VISUAL_REVIEW.md` |
| W7 | 头脑风暴 ×12 领域（每领域 24 画像×6 点子→去重→三维评审） | haiku | ✅ 12/12，组合排名进行中 | `docs/research/claude-brainstorm/` |
| W8 | OpenLark 热门群聊发现与排序（只读） | haiku | ⏳ | 私有笔记 |
| W9 | 从 trace 挖掘重复手工操作 → spacepro CLI 新命令方案 | haiku | ✅ 25 项，Top 15 有完整规格 | `docs/handoff/CLI_PROPOSALS.md` |
| W10 | 免费素材库（Poly Haven/Kenney/Quaternius/ambientCG/Khronos/音效/字体/图标） | haiku | ✅ 约 3.7G，97% CC0，含逐文件清单与署名 | 本机 `pico-asset-library/`（含许可清单） |
| W11 | 白色液态玻璃设计系统：4 队竞争 → 评委 → 嫁接 v1 | haiku | ✅ v1 完成：tokens.css/glass.css/demo、`GlassTokens.kt`（已编译验证）、`glass-tokens.mjs`、4 张截图；评审轮修掉一张过期截图 | `pico-design-lab/glass/v1/` + `docs/design/GLASS_DESIGN_SYSTEM.md` |
| W12 | GazeDrop 图标：6 位设计师竞争 → 两轮迭代 → 导出 | haiku | ✅ d5 胜出，全尺寸导出待用户选定 | `pico-design-lab/gazedrop-icon/` |
| W13 | 头脑风暴 +5 领域（沟通社交 ✅、开发者工具 ✅、游戏与梗 ✅、AI 原生 XR 重跑中、健康学习无障碍/重度用户进行中） | haiku | ⏳ | `docs/research/claude-brainstorm/` |
| W14 | FlClash 同步失败原因与免泄露同步方案（只读分析；头显操作由 Codex 执行） | haiku | ✅ | `docs/handoff/FLCLASH_SYNC_ANALYSIS.md` |
| W15–W20 | 未完成/没做好核查 ×6 主题（连接网络、Agent 客户端、自研应用、游戏与复刻、Kit/CLI/文档、点子与生态）：双提取→逐项对照真实状态→怀疑论者复核“已完成” | haiku | ✅ 5/6（Agent 客户端进行中） | `docs/handoff/GAPS_*.md` |
| W21 | 内置创作平台调研（Vibe Lab / Story / 其他渠道）→ 作品清单与首批 8 个 | haiku | ✅ | `docs/research/claude-sweep/creator-platforms.md` |
| W22 | OpenLark 热门群深读：兴趣、惊叹点、FAQ、痛点、愿望、好点子（只读） | haiku | ✅ | 私有笔记 + `docs/community/COMMUNITY_PULSE.md` |
| W23 | CLI：`spacepro app` 生命周期 + `app accept` 一键验收 | haiku | 🔁 草稿 PR #4 | `claude/cli-app-lifecycle-v2` |
| W24 | CLI：`spacepro mcp install`（六类 Agent 配置自动注册；status/uninstall/策略待下一 PR） | haiku | 🔁 草稿 PR #2 | `claude/cli-mcp-install-v2` |
| W25 | CLI：`spacepro device snapshot/diff` 只读巡检 + 健康结论 | haiku | 🔁 草稿 PR #3 | `claude/cli-device-snapshot-v2` |
| W26 | MCP 运行时：并发、超时、取消、写操作串行、图片返回 | haiku | 🔁 草稿 PR #5 | `claude/cli-mcp-concurrency-v2` |
| W27 | 开源复刻 · 空间单词卡 WordSpace：词库（ECDICT MIT）→ SDK 用法笔记 → 规格 → SM-2 核心+单测 → 空间界面 → 导入与设置 | haiku | 🔁 第二轮完成：五视角评审 64 条去重后分核心/界面两批修复，玻璃令牌落地，上架物料齐备；99 个测试通过，JDK21/JDK17 构建通过，Vibe Lab 检查器 25 PASS / 0 FAIL，无网络权限。独立验证发现评分后下一张卡的答案会闪现约 0.1 秒，已修复（`b83c353`：换卡时重置翻转状态，加 220ms 入场动画，105 个测试通过）。提交前要按最新提交重打 release APK，检查器读取的是固定路径下已有的 APK | 新仓 `wordspace-xr`（本机，评审后再发布） |
| W28 | 8 个在途 PR 最新 head 四视角独立评审（正确性/UIUX/安全隐私/用户意图），交 Codex 修 | haiku | ✅ 8 份，全部“需修改后合并”，无需重做 | `docs/handoff/reviews/` |
| W29 | 上架合规包：平台要求核对、每应用权限说明、隐私政策中英草案、商店文案、签名清单（不提交） | haiku | ✅ | `docs/compliance/` |
| W30 | 收费应用干净室分析（Depthray、播放器、AnExplorer、描图类、其他工具）→ Top10 评分 → 前三规格 | haiku | ✅ 排名 + 三份规格：TraceSpace（833 行）、FocusSpace（701 行，结论：与云息分开做，复制云息的呼吸核心，呼吸只作番茄休息的可选环节）、SpatialFiles（565 行）。后两份改为分块写入后补齐，并各经一轮评审修正 11~12 处（章节引用、前后矛盾、版本号）。FocusSpace 已开工 | `docs/clones/` |
| W31 | FlClash 进沉浸模式被系统停止：只读日志取证 + 保活方案 + 官方反馈草稿（执行归 Codex） | haiku | ✅ 根因：空间容器关闭强停整包 | `docs/handoff/FLCLASH_KEEPALIVE.md` |
| W32 | 公开发布事实（101 条逐条附公开 URL）+ 早期用户主题（去标识） | haiku | ✅ | `docs/official/LAUNCH_PUBLIC_FACTS.md` `docs/community/EARLY_USER_THEMES.md` |
| W33 | Codex 负责项的方案备忘（OpenLark 1:1 矩阵、Agent 直连闭环审计、Buffin 协议双轨、NetSight 与 GazeDrop 方向），每篇附第二审复核 | haiku | ✅ | `docs/handoff/*.md` |
| W34 | PICO 相关域名直连清单（45 条后缀 + 私网规则，附证据等级） | haiku | ✅ | `docs/handoff/PICO_DOMAINS_DIRECT.md` |
| W35 | 抽象名画馆·黄团修复师（原创梗解谜游戏，Vibe Lab 候选） | haiku | 🔁 第 1 轮完成：Web 核心可玩（六幅公有领域名画、三类谜题、证书），44 个 PD/CC0 素材登记，GDD 1076 行；第 2 轮完成（3 个提交）：离线 Android 宿主（WebViewAssetLoader + 只暴露 4 个方法的 JS 桥、生命周期转发、手柄震动）、自托管 Noto Serif SC 子集 247KB、首 60 秒零文字引导、评审 20 条已处理；Web 109 + JVM 24 个测试通过，检查器 27 PASS / 0 FAIL，海报已用真实截图。图标与海报已修（`64ec537`：移植模板的单卡片图标，青色卡片；海报截图改为完整缩放、不再裁边）。小问题：横向卡片让方形主体显得偏小，模板下一轮改为按主体比例选卡片形状 | 新仓 `meme-museum-xr`（本机） |
| W36 | VibeLab Starter 模板仓（云构建规则、vibelab.yaml、图标海报脚本、提交前自检、Agent 技能） | haiku | ✅ 4 个提交；自检 PASS 18 / WARN 3（2 条模板占位 + 本机 APK 早于最新提交）/ FAIL 0；规则文档 568 行，含 13 条未证实规则。新增「APK 构建时效」检查（`26a969d`，44 个测试）；图标模板改为「圆底 + 一张玻璃卡片 + 主体」并自动缩放留白，`make_icon.py --check` 在任一边留白低于 8% 时判 FAIL（`3c212da`）；默认生成真实界面截图（`7d96d7b`）；海报徽章自动保证对比度、中文按词断行、图标卡片按主体比例选形状（`0221967`）；检查器 1.2.3（`684d5f5` → `611bf75` → `8d1bfcf`）：APK 时效只看构建输入文件的修改时间，纯文档提交、变基、只改测试、先构建后提交都不再误报；海报中文断行加避头尾；124 个测试通过 | 新仓 `vibelab-starter`（本机，未推送） |
| W37 | CLI：`apk audit/compare`、`repo audit/redact`、戴头显自动解锁修复 | haiku | 🔁 草稿 PR #6 #8 #7 | 分支 `claude/cli-apk-audit` `claude/cli-repo-audit` `claude/cli-wear-guard-fix` |
| W38 | 缺口文档 ×8（拓展坞、有线无线对照、bug 台账、Mac 连接排障、手柄矩阵、比赛台账、商标改名、变现计划） | haiku | ✅ 每篇经事实核查 | `docs/*.md` |
| W39 | 12 领域点子组合排名 → 下一批开工 | haiku | ✅ 45 个方向，Top 6 已排 | `docs/research/claude-brainstorm/PORTFOLIO.md` |
| W40 | 缺口文档第二批（能力地图、素材许可制度 + 扫描脚本、质量门、真机验收规范、游戏矩阵、Depthray 对比） | haiku | ✅ 6 篇 + `scripts/license-audit.sh`；每篇经事实核查（能力地图 10/10 主张核实、修 7 处；许可制度修 19 处） | `docs/*.md` `docs/clones/` `scripts/license-audit.sh` |
| W41 | 激光派对 Laser Party（组合排名第 4）：手机扫码零安装当操作员 + 头显激光穿越 + 热座计分 | haiku | 🔁 第 1 轮完成（5 个提交，99 个 Node 测试 + Go 中继测试通过）：GDD 1190 行、Go 房间中继（加入令牌、二维码、默认只监听本机）、手机零安装操作员 PWA、WebXR 激光网格（16 种图案、公平性校验、热座计分）。主线程看图发现：得分飘字互相堆叠看不清、激光是平的红色表格线没有光感、手机端底栏和能量/护盾用了 emoji 当图标。第 2 轮完成（共 8 个提交，107 个 Node 测试 + Go 竞态测试通过）：飘字改为最多 3 行并合并同类、激光改为 5 层发光光束（预警为琥珀虚线）、图标全部换成 SVG。宿主调研结论 A+C（把握中等）：先用浏览器 WebXR 跑通真机（约半天），Vibe Lab 版需在 Android 壳内用 Kotlin 移植中继（10~16 人日）；WebView 内 XR 会话可能不可用。详见仓库 `docs/ARCHITECTURE_HOST.md` | 新仓 `laser-party-xr`（本机，未推送） |
| W42 | 云息 Cloudbreath（Wave 1 第 4 件，第二个在架作品）：发光云团呼吸练习 + CC0 音景 + 第二窗口打卡日历 | haiku | ✅ 7 个提交；93 个 JVM 测试通过；JDK21/JDK17 构建通过；Vibe Lab 检查器 20 PASS / 0 FAIL；评审 25 条（必改 10）已处理。图标已重画（`b49d7bd`：去掉多余圆环，云团占卡片宽 69%、四边留白约 15%）；详情图目前是示意界面，真机截图要等可以装机时补 | 新仓 `cloudbreath-xr`（本机，未推送） |
| W43 | PICO Story 创作包：5 个系列（房间变世界 5 期、雨廊 3、云鲸 3、老照片 3、山海经 5）、Story Studio 十分钟出片节点模板、发布清单（发布需本人登录） | haiku | ✅ 19 期中英提示词 + 镜头表 + 文案；合规与 IP 评审 6 条已修（不出现任何第三方 IP 名称）；首发建议 12-06 房间变世界 EP01 | `docs/creator/story/` |
| W44 | 眼神退退退 Gaze Repel（Wave 1 第 2 件）：注视蓄力 + 捏合击退的 60~90 秒小游戏，结算分享卡，第二窗口排行榜 | haiku | ✅ 6 个提交；76 个 JVM 测试通过；检查器 20 PASS / 0 FAIL；评审 32 条（必改 16）已处理。图标与海报已修（`aef8995`：团子放进一张陶土色玻璃卡片，占卡宽 68.5%，去掉海报里的三角辅助线）。待办：真机 30 局稳定性待装机后验收 | 新仓 `gaze-repel-xr`（本机，未推送） |
| W45 | 灯下回信 Letters Under the Lamp（Wave 1 第 5 件）：暖灯书桌、注视启封、写给未来的信、三窗口 | haiku | ✅ 7 个提交；106 个 JVM 测试通过；检查器 22 PASS / 0 FAIL；评审 30 条（必改 14）已处理。示例信只用已进入公有领域的书信。试点成功（`9bc5631`）：用 Roborazzi + Robolectric 在 JVM 上渲染真实 Compose 界面（5 张），商店图已换成真实界面。真实界面暴露 5 个问题（第三张信封卡被硬切、滑杆轨道几乎看不见、台灯被卡片挡住、主按钮近黑、页眉图标与商店图标不一致），正在修 | 新仓 `lamp-letters-xr`（本机，未推送） |
| W46 | CLI 第三批：`toolchain resolve` + `app build`、`docs check-links` + `qa gallery`、`docs search` + `recipe` | haiku | 🔁 草稿 PR #9（recipe + docs search）、#10（qa gallery + docs check-links，两者共用 `docs` 组，已试合并验证）、#11（toolchain resolve + app build，与 #4 共用 `app` 组，试合并后测试通过，合并计数只读 42 / 总数 79） | 分支 `claude/cli-app-build` `claude/cli-qa-gallery` `claude/cli-recipe` |
| W47 | 补跑：视觉评审 20 批、trace 复盘 6 段与 17 条验收、Agent 客户端缺口文档、调研 3 个主题与 13 篇核查 | haiku | ✅ 视觉/trace/缺口文档已完成（提示词验收 115/115）；调研 3 个主题与 13 篇核查全部完成（19 个代理 0 失败） | `VISUAL_REVIEW.md` `TRACE_CRITIQUE.md` `PROMPT_FULFILLMENT.md` `GAPS_agent-clients.md` `docs/research/claude-sweep/` |
| W48 | 公开媒体隐私普查：5 个公开仓 + 2 个外部 PR，共 282 个图片/视频（动图逐帧、视频首帧与关键帧、OCR） | haiku + 主线程复核 | ✅ 无 P0；P1 两处（同一仓库的动图首帧与发布版视频前 2 帧），修复文件已备好未上传；P2 两处待你确认；一处疑似内部群名经只读核对为虚构演示名 | 私有笔记 |
| W49 | 真实界面截图推广：灯下回信、云息、眼神退退退、WordSpace 接入 JVM 截图 → 真实界面评审 → 修 UI → 商店图换真图；模板默认内置 | haiku | ✅ 四个应用的商店图都已换成真实界面，评审出的 UI 问题已改在应用代码里（如灯下回信：主按钮改陶土色、滑杆轨道可见、台灯不再被挡、第三张卡渐隐；云息：开关与滑杆去掉系统默认蓝改品牌色）；模板 `7d96d7b` 默认生成真实截图。第二批完成：专注舱、临摹台走完同一流程；四个应用的徽章底色加深到白字 ≥4.5:1；WordSpace 找到深灰内缘的根因（PIL 在 RGBA 上画半透明线不混合，转 RGB 后变成不透明深灰）并修复；模板 `0221967` 加入自动对比度、中文断行与按主体比例选图标卡片 | 四个应用仓 + `vibelab-starter` |
| W50 | 临摹台 TraceSpace（复刻排名第 1，对标收费描图/墙绘投影应用）与专注舱 FocusSpace（复刻排名第 2，复用云息呼吸核心） | haiku | ✅ 两款都已完成构建、评审修复、真实界面截图与商店图：专注舱 11 个提交、104 个测试，海报主图换成以木鱼为主体的真实界面，图标已移植单卡片模板；临摹台 8 个提交、96 个测试，图库缩略图为真实线稿，详情图 1 是标注「示意 · 合成演示，非真机截图」的纸面叠图。检查器均 0 FAIL | 新仓 `tracespace-xr` `focusspace-xr`（本机，未推送） |
| W51 | 提交就绪度总表：12 个作品（Claude 8 + Codex 4）逐项核查赛道、测试、检查器、真实截图、推送、真机、IP；Codex 的 kit 示例 / Neon Coaster / Buffin 另表；临摹台与 Codex 描图台对比取舍 | haiku | ✅ 总表 630 行（第一版因提示词截断只评了 3 个，已按作品拆分重写，见自查第 19 条）。结论：WordSpace、专注舱、云息、眼神退退退、灯下回信 5 款代码与检查器无 FAIL，只差 GitHub 推送和真机 30 分钟验收；其余 7 款「差较多」（GazeDrop/NetSight 卡 IP 清理与隐私政策，HoloVoice 卡隐私与模型，Persona 卡检查器与素材，临摹台卡 MR 运行时未接线，抽象名画馆与激光派对卡真机与赛道归属）。建议主推 WordSpace、专注舱、眼神退退退、云息，灯下回信替补。对比结论：只有描图台已接通真实跟踪闭环，建议以它为参赛底版、临摹台转为功能供体（另见 W53）。机械收尾已做：7 款 Claude 应用的 README / vibelab.yaml 里过时的测试数、提交数和状态改为实测（各一个文档提交），release APK 全部重建，检查器复跑全部 0 FAIL（6 款 0 WARN；WordSpace 1 WARN 是本机 `local.properties`，已被 .gitignore 忽略）；测试数 WordSpace 112、云息 98、眼神退退退 83、临摹台 102，全绿 | `docs/SUBMISSION_READINESS.md` `docs/SUBMISSION_READINESS_CODEX_EXAMPLES.md` `docs/reviews/TRACING_APPS_COMPARE.md` |
| W52 | 空间文件柜 SpatialFiles（复刻排名第 3，对标 AnExplorer VR Pro）：双窗文件柜、SAF 与 USB 存储、ZIP、图片/PDF/文本预览、接收 GazeDrop 文件；SMB 视时间放 v1.1 | haiku | ✅ v1.0：9 个提交，161 个测试全绿，检查器 0 FAIL。双窗文件柜、SAF 授权持久化与增删改查、U 盘入口、GazeDrop 收件箱、ZIP/图片/PDF/文本预览、中英双语，不申请网络权限和「所有文件」权限。SMB 因离线构建拿不到 smbj 依赖，按规格的回退闸门顺延 v1.1（表单代码与测试保留，商店页不展示）。主线程两轮看图后已修：文件卡片「…」改为角落小按钮、标题下空白减半、SMB 表单图标与占位文字、海报改成用户价值文案、详情图 1 → 4 张（ZIP 图重拍为完整目录树）、海报正文行首标点（顺带修了模板的中文避头尾，见 W36） | 新仓 `spatialfiles-xr`（本地） |
| W53 | 临摹台接通 MR 运行时（与「以描图台为底」并行的另一选项）：在独立分支把描图台已验证的 MIT 跟踪内核（平面跟踪、头姿、3 秒三点取点、米制投影纸面、准星）接进临摹台 Stage，保留临摹台的 16 张线稿、中英双语、第二窗口控制台、锁定/五色/增强 | haiku | ✅ 分支 `claude/wire-mr-runtime`（工作树 `tracespace-xr-runtime`，已变基到最新 main）6 个提交：接线方案、PICO 跟踪适配层（PlaneTrackingManager 订阅与快照、HMDTrackingProvider 头姿）、头部射线准星 + 米制纸面 + 3 秒三点取点、控制台调节实时作用到纸面 + 标定档案保存与恢复、评审修复（18 条，必改 8 条全处理）、状态文档。185 个测试全绿（主分支 102），release 构建通过，检查器 27 PASS / 0 FAIL。真机标定精度、30 分钟稳定性都还没验收（README 复选框未勾）。主分支未动，合并与否等你选方案 | `tracespace-xr` 分支 |
| W54 | Codex 工作记录增量复盘（03:00 之后，40 段会话含子代理，8 批） | haiku + 主线程复核 | ✅ 合并为 19 条（P0 1、P1 12、P2 6）。P0：头显共享存储里带凭据的 FlClash 配置仍在（主线程 07:20 只读复核属实），却先对你报了「安全送达」。反复出现的问题：网络验收只做到传输层；同一提示词被 4 个顶层会话重复启动；13 款 APK 批量写入头显，超出「在线了，你继续」的授权范围；HoloVoice 宣称「已修好」，被同一窗口的独立尾审推翻；固定超时盲等。也有进步：系统授权不代点，13 个安装包做了哈希回读与回滚 | `docs/handoff/TRACE_CRITIQUE_DELTA_20261204.md` |
| W55 | 商店图逐张扫描与修复：8 款 Claude 应用的海报、方海报和全部详情图，查行首标点、开括号行尾、文字裁切 | haiku + 主线程看图 | ✅ 4 款无问题（WordSpace、云息、眼神退退退、专注舱）。已修 4 款：空间文件柜（行首「；」、ZIP 图截断，`5564cc5`）；临摹台（海报与详情图 2 行首「，」，移植模板避头尾，`3395a02`）；灯下回信（信匣第 3 张卡片硬切半个字，改为 64dp 渐隐遮罩，`ac10a09`）；抽象名画馆（结局分享卡在 1280×720 被裁，CSS 改为按 4:5 等比缩放，是真实界面缺陷，`6344382`）。主线程逐张复看通过，检查器全部 0 FAIL / 0 WARN。另记：临摹台海报角标写着「PICO SPACE PROGRAM」，放在商店页可能被理解为官方背书；主分支海报宣传的 MR 描图要等运行时合并后才成立（见 W53） | 各应用仓 `store/` |
| W56 | 主推 4 款冲分：WordSpace、专注舱、眼神退退退、云息各由 3 位模拟评委按官方评分表打分（创新+功能 / 视觉+交互 / 完成度+路演），挑 3 条不需要真机、评委一眼可见的改进来实施，重拍真实截图并核验 | haiku | ✅ 基线均分（满分 90，未计路演）：眼神退退退 70.2、云息 70.0、专注舱 68.5、WordSpace 67.6，四款都是交互最弱（10~11/15）。每款实施 3 条并重拍截图。主线程看图又发现两处缺陷并已修：WordSpace 卡栈背景卡的文字透过半透明主卡（`7781ad0`，背景卡改为空白玻璃面）；专注舱 W1 首屏番茄配置和木鱼音效行被底栏切掉、锁定芯片白字浅底、海报说明写了 W2 但图里只有 W1（`d84c30a`：锁定时显示一行摘要、底部渐隐、芯片对比度约 6:1、说明改为「计时与木鱼同屏」）。右栏音色芯片仍露出半截，正在收尾 | 各应用仓 |
| W57 | 冲分第二轮（交互与路演）：WordSpace 音标西里尔形近字归一 + SAF 导出学习数据；云息首屏收回提示音开关与音量 + 打卡窗「实时呼吸伴侣条」（两窗口共享同一次呼吸）；眼神退退退音效按团子位置立体声像 + 每日挑战（日期种子）；三款各写 3 分钟路演包 `docs/ROADSHOW.md`。专注舱待 W1 收尾后加入 | haiku | 🔁 进行中 | 各应用仓 |
| W58 | 推送前清理：10 个仓库去掉全部联名尾注（备份包在 `_backup-pre-rewrite-20261204`）、清除本机绝对路径、敏感信息扫描（密钥、手机号、邮箱、内网地址均为 0），发布脚本干跑 10/10 后正式推送 | haiku + 主线程 | ✅ 10 个仓库已公开，远端 main 与本地 SHA 一致 | `docs/PUBLISHED_REPOS.md` |
| W59 | 8 个应用的「调研 + 待办清单」：Persona 50 项、Buffin 39 项、OpenLark XR 44 项、HoloVoice 34 项、NetSight 37 项、Kit 66 项（GazeDrop、Neon Coaster 在途），每份分成 6 个互不重叠的工作分区 | haiku | ✅ 6 份已出 | `docs/iterate/*_BACKLOG.md` |
| W60 | 按待办开工（每项目 6 个分区各一个 worktree，循环推进，再由集成代理合并和核验）：OpenLark XR 已开跑，其余错开启动 | haiku | 🔁 进行中 | 各项目 `_wt/` 下的 worktree 分支 |
| W61 | 用户意图地图跨项目对账（A 到 J，共 16 节，逐条核实真实状态，排出执行队列） | haiku | ✅ 114 条：完成 45、部分 62、未做 7；执行队列 Q01 到 Q40 | `docs/handoff/INTENT_GAPS_20261204.md` |
| W62 | 比赛站点只读调研：Space Program 报名与提交流程、金陀螺奖 | haiku | ✅ 结论：报名和 Vibe Lab 上传须本人用 PICO 账号登录（手机验证码或密码）；金陀螺 12-06 截止，表单在文章二维码后 | `docs/handoff/CONTEST_SUBMISSION_FLOW.md` |
| W63 | 近 7 天公开网络增量调研（6 个方向） | haiku | ✅ 268 行 | `docs/research/claude-sweep/DELTA_20261204_PM.md` |
| W64 | 8 款应用的比赛申报稿（Space Program 字段 + 金陀螺类目与要素） | haiku | ✅ 8 份，177 到 225 行 | `docs/submission/*.md` |
| W65 | 8 款应用中英隐私政策草稿与商店上架文案包 + 开发者账号与上架手册（每任务配核对代理，共 34 个代理） | haiku | ✅ 核对代理共改正几十处行号和事实 | `docs/store-kit/`、`docs/playbooks/DEV_ACCOUNT_AND_LISTING_PLAYBOOK.md` |
| W66 | 发布日历（12-05 到 01-10）、官方案例投递包、8 款应用社媒与短视频内容包；麦克风与拓展坞英文反馈包、拓展坞验证矩阵、Windows 验收手册、无线优化报告 | haiku | 🔁 内容类 ✅，反馈与手册类收尾中 | `docs/marketing/`、`docs/feedback/`、`docs/playbooks/` |
| W67 | 第二批复刻规格（PhotoSpace、OpenStereo v0.1 与 AI 版、FitCounter、SpatialPuzzle、SpatialTerm、MusicSpace） | haiku | ✅ 7 份，430 到 949 行 | `docs/clones/*-SPEC.md` |
| W68 | 8 款应用的三视角 UI/UX 评审（视觉、空间交互、首次使用），共 24 份，每份配核对代理 | haiku | ✅ 视觉 11 到 12/15，空间交互 10 到 12.5/15，首次使用 7 到 7.8/10，无阻断问题 | `docs/reviews/uiux_r3/INDEX.md` |
| W69 | 群消息增量分析（08:55 到 13:12，342 条）：私有笔记新增第 12 节，公开抽象版 80 行 | haiku | ✅ | `docs/community/PULSE_DELTA_20261204_PM.md` |
| W70 | 第四轮：把 24 份评审的 P1 和 S/M 级问题分诊成修复清单，每款单一写入者分块实现，改后重录截图和海报，再核验 | haiku | ⏳ 等第三轮收尾后启动（脚本已备） | 各仓库提交 |
| W71 | Persona 实现（6 分区 + 集成 + B 区补做）：A 10 项、B 16 项（含补做的 T14 品牌状态、T19 玻璃通知条、T24 语音路由、T25 眼手输入）、C 3 项、D 4 项、E 2 项、F 5 项，全部并入集成分支 `claude/persona-xr-iterate`（Android 307 个测试，兼容标识守卫 14 项通过，PR 双语说明在 `docs/iterate/PR_DESCRIPTION.zh-en.md`）；T26 Demo 口径、T11/T13/T36 真机项待你决策或真机。**未推送，向 `nwverse/persona` 开 PR 需你批准** | haiku | ✅ | `_wt/persona/integrate` 提交 2ced3b34 |
| W78 | Buffin 实现（6 分区 + 集成）：A 4 项（协议单点守卫、发布签名与 CI、长运行 teardown、系统通知通道）、B 3 项（配对闭环、多宿主、通知中心）、C 6 项、D 3 项、E 7 项、F 4 项，集成分支 `claude/buffin-xr-iterate`（47 个提交无联名尾注；Android 36 个测试、spatial 默认层 342、真实 Chromium 层 26、scripts 层 1645 全过）；协议 7/32 路线（U1）待你决策；**未推送，向 `buffin-ai/buffin` 开 PR 需你批准** | haiku | ✅ 核验通过（文档里的本机路径已改成相对路径） | `_wt/buffin/integrate` 提交 9e83ce78 |
| W79 | 新应用建造续：FitCounter ✅ 已发布；SpatialPuzzle ✅ 已发布（打磨后 268 个测试，14 张差异明显的原创图，隐私联系方式改 GitHub Issues）；MusicSpace ✅ 已发布（223 个测试，复核后修了统计窗口被截断的音符条、近黑主按钮改深青、应用内隐私联系方式）；OpenStereo v0.1 ✅ 已发布（199 个测试，复核后主按钮改深青蓝、分隔线改浅色）；SpatialTerm 需要 SSH 库与网络权限，暂缓 | haiku | 🔁 | 新仓 `spatialpuzzle-xr`、`musicspace-xr`、`openstereo-xr` |
| W80 | HoloVoice 实现（A–E 五分区 + 集成）：在 `_wt/holovoice` 的独立 worktree 里做，不碰 Codex 正在写的主检出目录；分区 F 在套件仓库，本轮不做 | haiku | ✅ 集成分支 `claude/hv-xr-iterate` @ `cec5e70`（45 个提交，无尾注，工作区干净，未推送）。A 区 12 项（头显 159 例）、B 区 4 项（Go race 测试 + 62 例）、C 区 2 项（模型下载与端侧语种/热词）、D 区 3 项（隐私政策与商店草案）、E 区真机验收清单与采样脚本；独立复核 PASS。T06 真机验收、T08 详情图、PR #1 回复与合并等待你本人 | `_wt/holovoice/integrate` `docs/iterate/PR_DESCRIPTION.zh-en.md` |
| W81 | NetSight 实现（A–E 五分区 + 集成）：`_wt/netsight` 独立 worktree，不碰主检出目录；T07 默认路线 B（旧栈删除，本地 `archive/legacy-hud` 可回退）、T08 按 IP 改名表（命名待你确认），均为本地提交 | haiku | ✅ 集成分支 `claude/ns-xr-iterate` @ `6621330`（52 个提交，无尾注，工作区干净，未推送）。Go 11 包 race 全绿、Web 62/62、Android 73/73、lint 0 error、双 APK 构建与 16KB 对齐检查过、`make audit` 退出 0、vibelab_check PASS 20 / FAIL 3（仅缺真机详情图）。独立复核发现 31 行本机绝对路径，已替换并给审计脚本加了 `/Users/` 规则。T06/T32/T33 真机、U1–U9（路线、命名、签名、账号、商店）等你本人 | `_wt/netsight/integrate` `docs/iterate/PR_DESCRIPTION.zh-en.md` |
| W82 | Neon Coaster 实现（A–E 五分区 + 集成）：`_wt/neoncoaster` 独立 worktree，从 Codex 已推进的分支头 `31eaca1` 切出；不碰主检出目录，只做本地提交 | haiku | ✅ 集成分支 `claude/nc-xr-iterate` @ `809281e`（51 个提交，无尾注，工作区干净，未推送）。Web 198 个用例、Android 22 个、typecheck 与 vite build 全过，lint 0 error，视觉基线 9 套 213 条断言像素 diff 0。落地：vibelab.yaml 按官方契约重写（检查器 16 FAIL → 0 FAIL）、云打包根入口与离线资产、release 签名开关（只改 Gradle，无真实 keystore）、Manifest 权限最小化（去掉未用的眼动/手部/空间数据权限）、深链 id 归一、明信片与拍照导出、射线可点的空间排行榜面板。独立复核 PASS。T07 真机验收、U2 正式 keystore、PR #1 的 33 条线程回复等你 | `_wt/neoncoaster/integrate` `docs/iterate/PR_DESCRIPTION.zh-en.md` |
| W83 | GazeDrop 实现（A、B、C、D、F 五分区 + 集成）：`_wt/gazedrop` 独立 worktree；T05 品牌改名要等你定名后单独成组，本轮跳过 E 区；T08 只改签名开关，不碰真实 keystore | haiku | ✅ 集成分支 `claude/gd-xr-iterate` @ `e0a8834`（53 个提交，无尾注，工作区干净，未推送）。Go 10 包 race 全绿（259 个测试事件）、Web 9 文件 81 测试、Android 38 类 133 测试、`run-all-checks.sh` 七阶段全过、zero-leak 334 文件 0 泄漏。落地：回执在配对过期后保留 24h（T03）、Agent 上下文胶囊 Bundle v2（T43，含 Web 卡片、CLI、MCP 六工具与脱敏）、上传取消（T37/T38/T39）、信任库钉扎（T14）、容量预算（T40）。独立复核 PASS。T05 改名、T12 真机、T44 对外写操作等你 | `_wt/gazedrop/integrate` `docs/iterate/PR_DESCRIPTION.zh-en.md` |
| W84 | Kit 实现（A、B、E 三分区 + 集成）：`_wt/kit` 独立 worktree；只做 CLI/MCP 内核、Go 设备域和文档，示例（C、D）与设备脚本（F）不碰，因为 Codex 正在改；T01 合并轨只做本地合并，不推送、不动 GitHub PR | haiku | ✅ 集成分支 `claude/kit-iterate` @ `097e4ab`（82 个提交含 11 个 PR 本地合并，无尾注，工作区干净，未推送）。`make test` 退出 0：Go 29 包 race 全绿、spatial-lint 34/34、链接 583 条全解析、MCP 工具计数终值 70 只读 / 62 写 / 共 132。落地：MCP 并发与大输出限流（T55/T56）、只读门禁、Motion Tracker / PICO Connect / EDID / 锚点台账等设备域、README 与知识库合并。独立复核 PASS。剩余：B 区 T45/T48/T49/T53、E 区 T29 隐私正式稿卡在你的发行主体信息；零泄漏门禁仅剩 D 区 `examples/orbit-courier` 一条基线负例夹具（Codex 的目录，未动） | `_wt/kit/integrate` `docs/iterate/PR_DESCRIPTION.zh-en.md` |
| W85 | SlideSpace 空间课件 ✅ 已发布：规格 `docs/clones/slidespace-SPEC.md`（15 章 623 行）→ 10 个工作包建造，P0 十二项全部交付（PDF 导入哈希去重、四通道翻页、三色激光/聚光灯、W2 备注计时缩略图、中英双语、零权限无 INTERNET），243 个测试含 45 分钟种子化 soak 模拟，vibelab 检查 FAIL 0；复核修了图标灰带与矩形阴影（图标生成脚本高光层透明黑底被模糊）、CI 门禁作业全新检出缺 `app/build` 目录；P1 六项（图片幻灯/白纱/书签/最近库/三步引导/字幕条）与真机 30 分钟 soak 未做 | haiku | ✅ | 新仓 `slidespace-xr`（首次 CI 修复后五作业全绿） |
| W86 | SlideSpace 评委评审 + P1 迭代 ✅ 已发布：3 位评委迭代前预估合计 74/76/77，均值约 76/100（创新 17–18、功能 19–20、视觉 11–12、交互 11–12、完成度 8、路演 8）；实现 4 项：商店帧改用真实 11 页双语样片（夹具 12→11）、S10 白纱（B 键 + 首次风险卡）、S11 书签（K 键 + 面板 + 缩略图角标）、S13 最近库首页 + GoHome + 删除确认；271 个测试、vibelab FAIL 0；我复验时发现书签面板半透明导致备注文字透出，改成实底后重渲染；剩 S02 图片幻灯、S15 三步引导、S17 字幕条未做 | haiku | ✅ | 仓库 `slidespace-xr` main `44d16e2`，CI 五作业全绿 |
| W87 | 发行密钥备份到 1Password（回读核对通过）；8 条集成分支推送：自有 5 仓开叠加 PR（HoloVoice #2、NetSight #2、GazeDrop #2、Neon Coaster #2、套件 #12），OpenLark 叠加 PR #4321；Persona、Buffin 按上游规则整理后再提 | 主线程 + haiku/sonnet | 🔁 6 个 PR 已开；Persona/Buffin 整理中 | 各仓 PR |
| W88 | 第三方 IP 改名按改名表默认主名执行（光鉴 OptiScan、接力 Relay、赛博光学、都市霜白、雨线城），GazeDrop/NetSight/Neon/HoloVoice/套件五处 | haiku | 🔁 | `_wt/*/integrate` |
| W89 | 信息大汇总：飞书全量采集（会话+文档，私有完整版 + 公开脱敏版）、外部社区与媒体调研 12 路、PICO 开发者中心全站与隐藏信息源、Codex/Antigravity/Claude 242 段轨迹复盘、一页纸 10 篇 | haiku | 🔁 | `docs/community/lark-insights` `docs/research/community-sweep-20261205` `docs/official/devcenter` `docs/retrospective` `docs/onepagers` |
| W90 | 质量与交互：16 个应用眼手优先改造（独立 worktree）、Neon Coaster 素材与眼手设计（本机素材库 + CC0 + Blender 建模）、质量标尺与全应用严审（含 Codex 应用）及重设计竞争、坑转工具（前三名双方案竞争）、15 个应用交互演示视频 | haiku | 🔁 | `docs/quality` `docs/neon` `_assets/` |
| W91 | 提交准备：15 个应用 release 包重建并用发行密钥签名（`_release/`）；Vibe Lab 控制台实测字段（云端构建签名，只收仓库与 Commit ID）；19 个应用 Vibe Lab 提交包与云构建兼容检查；金陀螺奖表单已找到（腾讯文档，需本人登录）与申报包 | haiku/sonnet | 🔁 头显离线，安装冒烟等设备上线自动执行 | `docs/submission/` |
| W92 | 竞争与发散：SpatialTerm 两版竞争（Claude 工作流 vs Codex）；Codex 另做套件示例眼手打磨、OpenStereo AI；点子锦标赛 12 个人群出 5 份新规格；套件仓库按热门开源标准重整（README、图示、社区文件、多级文档） | haiku + Codex | 🔁 | `spatialterm-xr` `spatialterm-xr-codex` `docs/clones/next` `_wt/kit/geek` |
| W72 | 套件仓库 10 个草稿 PR（#2 到 #11）清理联名痕迹：只改写各分支自己带尾注的 1 到 4 个提交（共享基础提交不动，文件内容逐分支核对一致），带租约强推；PR 正文去掉「Generated with」一行；备份包在 `_backup-pre-rewrite-20261204/kit-pr-branches.bundle` | 主线程 | ✅ | 套件仓库 `claude/cli-*` 分支 |
| W73 | 空间文件补做 45 分钟稳定性模拟（第三轮 B 批时被漏掉）：SoakSimulationTest 4 例、传输历史上限、复制并发闸、检查清单 | haiku | ✅ 185 个测试全绿，验证通过 | `spatialfiles-xr` 提交 62d6fd8 |
| W74 | 第四轮：把 24 份评审的问题分诊并修复（WordSpace、专注舱、眼神退退退、临摹台、灯下回信、抽象名画馆先行；云息、空间文件随后） | haiku | 🔁 WordSpace、专注舱、眼神退退退、临摹台、抽象名画馆已核验并推送；灯下回信在修商店图的两处画面问题；空间文件已核验并推送（222 个测试）；云息已核验并推送（163 个测试） | 各仓库提交 |
| W75 | 描图台独立成仓（`tracing-table-xr`，取自套件仓库示例目录的当前提交，Codex 原目录只读不动）：独立构建、LICENSE/PRIVACY/vibelab.yaml/CI、商店素材、SPEC/ROADSHOW/SOAK_CHECKLIST、核验 | haiku | ✅ 13 个提交，27 个测试全绿，检查器 PASS 25 · WARN 1 · FAIL 0，已公开发布 `Boulea7/tracing-table-xr`（含第二窗口 W2 控制台） | `~/Developer/Personal/tracing-table-xr` |
| W76 | OpenLark XR 实现（6 分区 + 集成）：P0/P1 全部完成（分区 A 11 项、B 8 项、C 7 项、D 2 项含空间 CLI/MCP/TS SDK 与总线 token、E 4 项、F 商店包与证据采集），集成分支 `claude/olk-xr-iterate` 共 64 个提交无联名尾注，Android 171 个测试、lint 0 error，全量 Node 套件失败项逐个归因（环境差异或基线既有）；PR 双语说明在集成分支 `docs/iterate/PR_DESCRIPTION.zh-en.md`。**未推送，PR 待你批准**；真机项（通知深链、首启配对、眼手跟踪、多窗撕离）归 T08 | haiku | ✅ 核验 PASS | `_wt/openlark/integrate` 提交 db8f1048f |
| W77 | 新应用建造：写好 `build-new-app-from-spec` 工作流（规划→分块实现→商店素材与文档→核验，每仓单一写入者），先建 PhotoSpace（空间相册，Apache-2.0），随后按负载依次建 SpatialPuzzle、FitCounter、MusicSpace、SpatialTerm、OpenStereo v0.1 | haiku | PhotoSpace ✅ 已公开发布（229 个测试，检查器 FAIL 0，已从深画廊改为白色液态玻璃）；FitCounter ✅ 已公开发布（236 个测试，检查器 FAIL 0）；SpatialPuzzle 进行中 | 新仓 `photospace-xr` 等 |
| W87 | 全应用深度打磨（每应用一个工作流：输入方式/做工与素材/流程/视觉文案/对标 五视角评审 → 规划 → 三段串行实现 → 独立核验）：wordspace、cloudbreath、gaze-repel、lamp-letters、meme-museum、focusspace、tracespace、spatialfiles、tracing-table、photospace、fitcounter、spatialpuzzle、musicspace、openstereo、slidespace（补 S02/S15/S17）、laser-party（补 Spatial 宿主壳）。各仓在 `polish/20261205` 分支提交，不直接动 main | haiku | 🔁 进行中 | 各应用仓 `polish/20261205` 分支 |
| W88 | 开发者中心全站整理：国内站、国际站、官方开源仓库与 npm 包、面向消费者的官方信息源，写入 `docs/official-docs/`（含一页纸配件清单） | haiku | 🔁 进行中 | `docs/official-docs/` |
| W89 | 质量标准研究（视觉、手感、音频、触觉、眼手输入、首次引导、AI 味清单等 28 个主题）→ `docs/QUALITY_BAR.md` 分级清单；AVP→PICO 迁移速查（30 个主题） | haiku | 🔁 进行中 | `docs/QUALITY_BAR.md` `docs/research/avp-to-pico/` |
| W90 | 素材采集二期（CC0 优先，记录署名）与 Neon Coaster 素材锻造（Blender 5.3 建车厢、轨道、站台、三路线场景件，音频与 PBR/HDRI 筛选处理）：`pico-asset-library/harvest-20261205`、`_stage/neon-assets` | haiku/sonnet | 🔁 进行中 | 本机素材库 |
| W91 | 踩坑转工具：从 Codex/AGY/Claude 会话的坑里提炼 20+ 个脚本工具（`_wt/kit/tools`，含离线自测）；Codex 同步在 `_wt/kit/cli` 把最痛的几个做成 Go 子命令（wake-shot、smoke、soak-report、apk preflight、wireless watch） | haiku + Codex | 🔁 进行中 | `claude/kit-tools`、`claude/kit-cli` |
| W92 | 套件仓库 README 以中文为首选，并提供英文、繁体中文、日文三个版本；加横幅、Mermaid 图、CONTRIBUTING、Issue 表单、安全策略、多级文档索引、findings 提交模板（`_wt/kit/readme`） | sonnet/haiku | 🔁 进行中（中文稿与社区文件先行，三语翻译随后） | `claude/kit-readme` |
| W93 | 飞书全量只读扫描（PICO / Vision Pro 相关的全部私聊、群聊、文档）→ 私有完整版 + 脱敏公开版；外部社区与媒体扫描（B 站、知乎、小红书、Reddit、YouTube、科技媒体）；Codex/AGY/Claude 轨迹 242 块复盘 | haiku | 🔁 进行中 | `docs/community/lark-insights/`、`docs/research/community-sweep-20261205/`、`docs/retrospective/` |
| W94 | nwverse/contribution（奶蛙宇宙贡献度看板）PICO 空间立体版：Blender 建奶蛙、荷叶、池塘星球，WebXR 眼手版 `universe3d.html`，提 PR | haiku/sonnet | 🔁 进行中 | `_wt/contribution/pico3d` |
| W95 | 七个 Codex 来源应用的输入方式审计（眼手 / 手柄 / 键鼠覆盖矩阵，Neon Coaster 重点）；选题锦标赛（12 个视角各 10 个点子 → 七维加权 → 前 8 名各写 SPEC）；SpatialTerm 建造 | haiku | 🔁 进行中 | `docs/reviews/input/`、`docs/ideas/20261205/`、`spatialterm-xr` |
| W96 | IP 改名落地：GazeDrop、NetSight、Neon Coaster、HoloVoice、套件仓库代码层命中清零，迁移与测试全过；烤进宣传图里的旧词（GazeDrop 横幅/海报、NetSight 预览动图、Neon 六张宣传图、套件生态预览）要头显重拍后替换 | haiku | ✅ 代码层完成，🔁 素材待重拍 | 五个集成分支已推送，PR 已更新 |

## 已落库

- `docs/research/claude-sweep/`：15 篇已核查调研（比赛、开发者账号与上架、变现、官方能力、GitHub 仓库、游戏灵感、visionOS 设计迁移、AVP 踩坑/愿望/商店模式、B 站、YouTube、极客湾、商店收费应用复刻候选、Quest 自制生态）
- `docs/research/claude-brainstorm/iot-hack.md`：IoT/设备 hack 领域 Top 10（GhostHand、LensWard、HomeBreach…）
- `docs/community/EARLY_USER_THEMES.md`：早期用户关心的主题（去标识化）
- `docs/official/LAUNCH_PUBLIC_FACTS.md`：发布会与官网公开事实，101 条逐条附来源
- `docs/handoff/MASTER_BACKLOG.md`：66 项主待办（P0/P1/P2、是否需设备/用户、验收标准、与 Codex 的冲突说明）
- `docs/research/claude-brainstorm/`：12 个领域各 Top 10 方案（IoT、MR 游戏、生产力、跨设备、沟通社交、开发者工具、游戏与梗、复刻赚钱、影音、极客系统、AI 原生、健康学习无障碍）
- `docs/community/COMMUNITY_PULSE.md`：社区脉搏（十条判断、热度地图、惊叹点、19 条 FAQ、痛点与本仓应对）
- `docs/handoff/`：FlClash 同步分析、PICO 直连域名、CLI 提案、未完成核查（连接网络、点子与生态）、五篇方案备忘

## 用户意图地图（摘要，完整版在本机私有笔记）

**北极星**：① 成为全球最强的 PICO Space Pro 使用者和开发者 ② 把开放能力做成社区生态，作为相对 Vision Pro 的卖点并反哺官方 ③ 大厂热门产品水准，不做玩具 ④ 自动接入用户的电脑与 Agent ⑤ 经验全部入库，任何 Agent 读完即可上手 ⑥ 回本：参赛、上架、复刻收费应用

**最在意的 Top 15（状态）**：并行拉满不丢方向（仍不满）· 生产级无 AI 味（仍不满）· 开源 kit 一键 CLI + 坑库（部分）· 自动接入本机 Agent 会话（部分）· 拓展坞 4K60 + 三屏 / 30Hz / 第三屏问题（仍不满）· 真实数据登录、无演示模式（部分）· 纯白 liquid glass、复用自带 icon（部分）· 麦克风不被抢、不外放（仍不满）· 真机视觉验收 + 截图视频（部分）· 无线对齐有线（部分）· 回扫提示词并重做（部分）· 点子应用做到极致（仍不满）· OpenLark XR 对齐主分支（仍不满）· 商业闭环：比赛报名截止 12-19（未做）· 投屏流畅清晰（部分）

**反面清单（用户明确否定过）**：玩具感；模拟数据或要用户再登录；演示模式；AI 味 UI；毛玻璃黑边；自己画已有项目的 icon；堆按钮；简洁过头导致功能缩水；进去不会用、要手动配对；连不上本机 Agent；不做视觉验收；没摸清核心就开工；重复造轮子；Agent 开得少；只盯一个方向；慢；等用户；平庸的 todo 式进度；PR 难看；光流补帧；外放自己声音、抢麦；投屏卡顿/模糊/镜像；4K30。

## 下一批（意图地图与审计完成后启动）

- 头脑风暴：数百个 haiku 以不同用户画像/视角发散，评审团打分收敛
- 各应用多视角评审（UI/UX、交互逻辑、首次上手、无障碍、性能、真实设备），问题回流修复，必要时推翻重构
- 商店收费应用开源复刻（以 Depthray 为首）
- 游戏：基于成熟 CC0 素材的高质量空间游戏
- CLI 提效工具与 Agent 技能
- 知识沉淀：踩坑与自行探索得到的知识同步到 `docs/`
- 开发者账号、上架与比赛路线

## 用户已决定（2026-12-04 午后，全部由 Claude 直接执行）

- **建仓推送**：已授权并执行。10 个仓库以个人账号公开发布，只推 `main`，推送前对本地历史去掉全部 Co-Authored-By 尾注、清理本机绝对路径并做敏感信息扫描；提交 ID 见 `docs/PUBLISHED_REPOS.md`。看板分支同日也重写过历史。本机 Claude Code 的提交与 PR 署名已置空。
- **参赛**：直接参赛，参赛越多越好。临摹类两款都报：临摹台（含 MR 运行时，已合入 main）和描图台（Codex 版，要拆出独立仓库）。金陀螺奖也报。站点流程调研见 `docs/handoff/CONTEST_SUBMISSION_FLOW.md`（遇到登录或实名步骤再叫你）。
- **安全 P0（降级）**：头显上残留的代理配置文件，用户表示无所谓，不再等授权；Codex 或我下次处理设备时顺手删掉即可，凭据轮换为低优先级。
- **分工**：不再等 Codex。Persona、Buffin、OpenLark 的 PICO 版、HoloVoice、GazeDrop、NetSight、Neon Coaster 以及之前派给 Antigravity 和 Codex 的待办，Claude 在自己的 worktree 分支里一起推进，待办清单见 `docs/iterate/`。涉及第三方组织仓库的 PR（Buffin 上游、`nwverse` 下的 Persona 和 OpenLark）12-05 起由 Claude 直接提交。

## 用户已决定（2026-12-05 凌晨）

- **发行密钥备份**：release 密钥库文件和口令已备份到 1Password 个人保险库，条目名「PICO release keystore (boulea7-release)」，附别名、证书 SHA-256、本机路径和钥匙串服务名。已从 1Password 回读核对：文件哈希与口令都和本机一致。
- **全自动**：推送、开 PR（含 `nwverse/persona`、`nwverse/open-lark`、`buffin-ai/buffin` 这三个第三方组织仓库）、真机安装与测试、录屏截图，都由 Claude 直接做，不再等用户点头。推送前照旧做敏感信息扫描、去掉联名尾注。
- **账号与设备**：用户已在 Ego 里登录 PICO SSO，Vibe Lab 控制台可由 Claude 操作；头显已接 USB（12-05 实测 USB 随后掉线，无线 ADB `127.0.0.1:15555` 可用）。
- **未佩戴限制**：头显没戴时距离传感器会关屏，`screencap` 只返回失败文本，`setprop` 改传感器属性被系统拒绝。要无人值守截图、录屏或跑 30 分钟 soak，需要戴上头显，或在两镜片之间的距离传感器上贴一小块不透光胶布。

## 待用户决定或授权（仍然开着的）

> 按日期排好的「你本人要做的事」一页清单：`docs/handoff/USER_ACTION_CALENDAR.md`（12-19 09:00 提交截止，12-26 北京决赛路演）。

- **隐私（优先）**：一个已公开仓库的 README 动图首帧、以及同一仓库发布版演示视频的前 2 帧，含未打码的局域网设备名。替换文件都已备好（动图在本地分支，视频在私有目录）；推送、替换 Release 附件、是否清洗 Git 历史与重打 tag，需要你决定。另有一个仓库的宣传图底部露出少量真实房间画面（低风险）。具体位置见本机私有笔记。
- 一个公开 PR 的工作台截图里有一项用量统计可能来自真实账户（会话标题已核实是演示数据），是否替换截图并更正正文措辞由你决定。
- **第三方 IP 名称（阻塞参赛与上架）**：GazeDrop（161 处）和 NetSight（142 处）把 Kiroshi/歧路司、ctOS、智子/面壁者等名称用在产品副标题、功能名、界面文字、商店横幅和公开 Release 标题里（GazeDrop v0.1.0 的 Release 标题已核实）。CDPR 粉丝准则不允许商用，也明确不允许做基于其游戏的 App。建议 12-12 前定下原创名并授权 Codex 改名、重做素材；类型化的视觉风格（切角面板、扫描线、黄青红配色、OFL 字体）可以保留。详见 `docs/handoff/IP_NAMING_RISK.md` 与 `docs/IP_RENAME_MAP.md`。

- 草稿 PR #2–#8 是否转为正式评审（#3、#6、#8 都把 MCP 只读工具数从 39 改到 41，后合入的要顺延计数）；GazeDrop 新图标 d5 是否采用。
- `wear-guard` 修复（#7）需要你在场做一次真机验收：执行 `keepawake install`、戴上头显确认 Mac 不锁屏、拔 USB 后仍有效。
- 参赛形态（主线程已核对赛事官网与官方规则 PDF，2026-12-04）：规则设三条赛道（Spatial 空间应用创作、Unity 空间应用创作、沉浸内容创作），作品类型分四种（Android 空间应用＝用 Android Spatial SDK 开发、Unity 空间应用、Unity XR、Unreal XR）；规则和官网都没有提到 WebXR 或网页应用。我们的 Kotlin Spatial Compose 应用（WordSpace、云息、眼神退退退、灯下回信、专注舱、临摹台）属于 Spatial 赛道；抽象名画馆的宿主也是用 Spatial SDK 写的（Spatial 面板里放 WebView），按定义可算 Android 空间应用，规则写明「技术栈或应用形态存在交叉时，由主办方在正式评审前确认赛道归属」；激光派对目前是浏览器 WebXR，不在作品类型内。「最佳创意创作者」是跨赛道奖项，官网写明技术实现是加分项而非硬性门槛。同一作品只能报一条赛道，每份作品须独立满足要求。报名与提交 12-19 09:00 同时截止，截止前可更新作品。12-04 至 12-18 每周五到周日，北京/上海/广州字节办公室开放线下真机调试（每天 3 个时段、每时段最多 3 组，官网「真机预约」入口，先约先得）。激光派对是否投入 10~16 人日做 Vibe Lab 版，由你决定。
  - 旧文档里「四赛道」的说法已按官方口径改为「三条赛道、四种作品类型」：8 个本地仓库各一个文档提交（vibelab-starter `99611b4`，meme-museum `bf24791`，cloudbreath `fe38fa4`，gaze-repel `25847c2`，lamp-letters `4506f70`，focusspace `8a863b5`，tracespace `8700aca`，laser-party `77cc4bb`），看板仓库 5 篇文档随自动同步提交；复查 grep 0 处残留。

## 与 Codex 的分工约定

- Codex 正在改：`examples/orbit-courier`、`examples/stereo-viewer`、`examples/tracing-table`、`examples/perspective-postcards`、`examples/echo-garden`、各应用仓库当前 PR 分支。Claude 不直接改这些工作树，评审意见以文档形式交付。
- 给 Codex 的参赛与上架待办已汇总在 `docs/handoff/CODEX_SUBMISSION_TODO.md`（GazeDrop 商店名与包内名不一致、隐私草案漏报眼动权限与深链、审核员拿不到 macOS 伴侣；描图台审核备注是写给提交人的；Neon Coaster 有 16 个清单格式 FAIL 等）。国区商店材料评审见 `docs/reviews/CODEX_STORE_PREP_REVIEW.md`：两款的媒体硬规格全部通过，但都不建议原样提交。
- Codex 增量复盘给出三条建议：安全与设备写操作做成硬门禁，汇报措辞与证据状态绑定；「完成」以真机一步一证据为准，终验产物冻结；用一份台账加事件驱动等待替代多会话盲轮询。见 `docs/handoff/TRACE_CRITIQUE_DELTA_20261204.md` 第 5 节。
- 头显的安装、启动应用、测试、录屏截图 12-05 起由 Claude 直接做；用户戴着头显用三屏时避免抢前台。
