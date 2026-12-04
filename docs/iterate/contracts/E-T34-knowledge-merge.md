# E-T34 交接单：泳道知识库 curated 归并已落地，剩余 145 篇语料的处置建议

- 任务：E 区 T34（泳道高价值知识库归并主干：评审/GAPS/合规/能力地图，去重脱敏），提交分支 `claude/kit-E`（第二轮）。
- 来源分支：`claude/takeover-board`（HEAD `0dd45b7`，含「docs: land N Claude-lane research and review files」系列归并提交与每 5 分钟 docs 自动提交进程）。E 区只通过 `git show claude/takeover-board:<path>` 只读取源，未写入泳道工作树，也未触碰主检出工作树（两个工作树的本机绝对路径不入本文件）。

## 本轮已迁入 `claude/kit-E` 的内容（一个 T34 提交）

1. **`docs/CAPABILITY_MAP.md`（新写，非拷贝）**：四层能力地图（系统基线 / 硬件传感器 / OS·SDK·API / 本套件工具 / 仓内示例），按 E HEAD 重新实测计数（MCP 39/68、schema 80 命令条目），所有链接指向 E 树存在的文件；删除泳道稿的本机用户目录绝对路径、私有临时审计目录引用、外部兄弟仓行号锚点与 OA/W 泳道编号；新增「能力 × 本仓示例」速查表与 KIT_BACKLOG 任务映射。
2. **`docs/reviews/TRACING_APPS_COMPARE.md`（脱敏迁入）**：TraceSpace vs 描图台 122 行三视角评审综合稿；机械替换全部本机绝对路径为 `<...>` 占位，改写多代理分工句为分区贡献流程，补 T34 归并说明与 V5 许可证核对提示；技术表格与 11 项移植清单原样保留。
3. **`docs/reviews/README.md`（新索引）**：评审目录入口；含 PR #1 四视角评审的脱敏结论摘要（B1 实机证据阻断、M1–M8 → T02/T03/T12/T04/T07/T08/T09/T15/T30 映射、安全簇与加固范式），并说明 uiux_r3 27 篇与 handoff/reviews 六个外部 PR 评审的留存位置。
4. **`docs/compliance/README.md`（新索引）**：PICO 上架合规要点（双区通道、Vibe Lab/Early Access/测试渠道、主体账号、arm64-only/16KB/包名/R1001/素材规格/隐私资质）、五应用合规姿态摘要表（去本地路径与 SHA）、通用十步上架顺序、本仓合规工程资产与 U4/U2/U8/U9 边界。
5. **`docs/handoff/KIT_GAPS_REGISTER.md`（新登记册）**：六册 GAPS + INTENT_GAPS Q36–Q40 的去重归并，按连接链路/CLI 内核/平台能力/示例 UX/IP 合规/跨仓 PR 六域映射到 KIT_BACKLOG 任务与 E 区已完成文档，状态分「已入库/在途/用户窗口/阻塞」。
6. **README 文档索引**登记上述四篇入口；本交接单存档于 `docs/iterate/contracts/`。
7. 证据：Chrome headless 渲染检查（T30/T54 截图在 `docs/iterate/evidence/`）；T34 以链接检查与零泄漏审计为门。

## 为什么是 curated 而非全量拷贝

泳道 `docs/` 共约 145 篇 Markdown，其中大量内容不属于 kit 公开仓的发布知识：`docs/BOARD.md` 与 W1–W84 看板、`docs/iterate/*_BACKLOG.md` 工作流清单、`docs/marketing/posts/*` 与 `docs/creator/story/*`（仓外组合产品营销/故事）、`docs/clones/*-SPEC.md` 与 `docs/reviews/uiux_r3/*`（9 个仓外克隆/组合应用的规格与评审）、`docs/store-kit/` 与 `docs/submission/`（9 个仓外应用的商店文案/隐私草案，含 `{{发行主体}}` 占位与本机路径）、`docs/official/LAUNCH_PUBLIC_FACTS.md` 等。全量拷贝会把泳道协作上下文、本机路径与未脱敏快照带入公开主干，违反 E 区「公开稿零内部细节」约束，且会产生大量指向不存在文件的链接。curated 归并保留了对 kit 任务最有长期价值的结论与契约，原始语料在泳道分支可随时取用。

## 给 A 区 T01 集成轨与后续 E 轮的建议

1. **T01 合并时**：E 分支（`claude/kit-E`）的文档提交与 PR #2–#11 对 `README.md`、`skills/`、`docs/` 的改动可能在 README 索引、`docs/PITFALLS...`、`docs/MCP_TOOL_COUNTS.md` 等处冲突；E 区计数口径钉在基点实测 39/68，合并后按 `spacepro mcp tools --json` 真值回写（见 `E-T06-counts-handoff.md`）。
2. **T29 续做（阻塞 U4）**：用户提供法定主体/隐私邮箱/生效日/适龄渠道后，从泳道 `docs/store-kit/privacy/*.md` 与 `docs/compliance/*.md` 的隐私草案去占位、脱敏、双语化，迁入 `docs/store/privacy/` 或 `docs/compliance/privacy/`，并跑占位符清零扫描；部署公开 URL 属用户操作。
3. **后续 E 轮可选迁移**（按价值排序）：(a) `docs/handoff/reviews/kit-1.md` 全文脱敏迁入 `docs/reviews/PR1-FOUR-VIEW-REVIEW.md`（T01 合并后行号可能漂移，按符号定位）；(b) `docs/compliance/gazedrop.md` 等五份分册中与本仓 `store/` 素材直接相关的段落；(c) `docs/research/claude-sweep/` 中 `pico-official-dev.md`、`pico-contests.md`、`streaming-display.md`、`depth-2d3d.md` 等平台事实核查篇（去泳道元数据后可作为 docs 延伸阅读）；(d) 图片 OCR/元数据审计脚本需求转 F 区（T? 媒体审计），CI 接线转 A 区 T04。
4. **零泄漏基线**：本轮新增文本全部通过五类模式定向扫描；全树 `scripts/zero-leak-audit.sh` 唯一失败仍是基点既有的 `examples/orbit-courier/test/logbook.test.cjs:125` 测试负例（D 区夹具，修复建议见 `E-T01-gate-zero-leak-test-fixture.md`），T34 迁入的评审/合规文本未引入新命中。注意泳道稿 `docs/handoff/GAZEDROP_AGENT_CONTEXT_DIRECTION.md` 自身含 `sk-` 形态示例串，若未来全量迁移需先掩码。
5. E 区本轮未改任何 Go/脚本/`.github/`/`examples/`/`scripts/` 文件；T34 为纯文档提交，无需跑 Go race。
