# E-T35 交接单：BUG 台账与双语模板已迁入主干，供 B 区 T44 反馈命令链消费

- E 区 T35 已在 `claude/kit-E` 分支交付：
  - `docs/BUG_REPORTS.md`：公开脱敏的硬件/系统/官方客户端缺陷台账，`BUG-2026-001`–`018` 主表（含状态、证据链接、规避、下一步）、基线环境、官方渠道表（售后邮箱 / 互联开发者邮箱 / Freshdesk / 客户端表单 / 社区）、外发登记与防重规则、新缺陷登记流程；
  - `docs/BUG_REPORT_TEMPLATE.md`：中英双语报告模板，字段含标题、环境表（设备/OS/CLI 版本/transport，序列号占位 `PB3110****`）、现象、复现步骤、证据与量化指标、规避记录、优先级、8 项脱敏自检；
  - README 文档索引已登记两篇。
- 迁移时已把泳道独有路径（`docs/handoff/*`、`docs/research/*`、`docs/BOARD.md`、`/tmp/...`、本机 QA 绝对路径、泳道分支/会话名）改为仓内可解析链接或「本机验收证据包（私有）」表述；CI 同款链接检查通过，零泄漏审计对新增文本无命中（全树唯一既有命中仍是 `examples/orbit-courier/test/logbook.test.cjs:125`，见 `E-T01-gate-zero-leak-test-fixture.md`）。

## 给 B 区 T44（官方反馈/工单命令链）的接口约定

1. `internal/feedback/`（或 xr 内域）的报告渲染建议直接对齐 `BUG_REPORT_TEMPLATE.md` 的字段集（environment / symptom / repro / evidence / workaround / priority / redaction checklist），中英文双模板；模板中的占位符与脱敏清单应与 CLI 现有 `RedactValue` 深扫规则一致（序列号、RFC1918/CGNAT、token 前缀、私钥、内部域名）。
2. 默认行为只生成预览（Markdown/JSON），不落任何发送；真实发送需显式 `--yes` 且非 TTY 立即 exit 4（沿用仓库确认门契约），交互 TTY 给预览摘要与确认。
3. 发送成功后应产出可回填 `docs/BUG_REPORTS.md` §2.2 外发登记表的机器可读记录（日期 CST、关联 `BUG-2026-NNN`、渠道、收件人、回执/工单号、防重标记）；T44 与 T35 台账的联动格式可由 B 区定义 JSON schema，E 区第二轮把 schema 写进台账说明。
4. `BUG-2026-001`（第三虚拟屏）已有一封首报，T44 的反馈链必须支持「跟进/补充」线程语义与防重提示，不得生成重复首报；`BUG-2026-004`/`002` 的草稿素材分别在 `PITFALLS §1.1` 与 `MAC_THREE_DISPLAY_FIELD_REPORT.md`。
5. 真实发送由用户本人点击/授权（U2/U6），Agent 只准备预览；本交接不要求 E 区改任何 Go 代码。
