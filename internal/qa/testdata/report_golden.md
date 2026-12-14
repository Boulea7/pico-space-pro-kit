# QA 声明—证据对账报告 (QA Ledger Reconcile Report)

- 生成时间 (Generated at): 2026-03-04T05:06:07Z
- 台账 (Ledger): `docs/qa/ledger.jsonl`
- 事件数 (Events): 4；声明数 (Claims): 3
- 对账结论 (Verdict): **reconciled**

## 1. 三态统计 (Status)

| 状态 | 数量 |
| --- | --- |
| verified | 1 |
| warn | 1 |
| unverified | 1 |

事件类型分布 (Event types): `claim`=3 `note`=1

## 2. 证据层级分布 (Tier)

| Tier | 声明数 |
| --- | --- |
| browser-fixture | 1 |
| device-capture | 1 |
| host-jvm | 1 |

## 3. 提示词矩阵覆盖 (Prompt Matrix)

- 提示词总数 (prompts): 3
- 已被声明覆盖 (covered): 2
- 未映射 (unmapped): 1
- 矩阵中尚无声明覆盖的 prompt: `P-GOLD-004`
- 台账中存在但矩阵未收录的 prompt_ref: `P-GOLD-003`

## 4. 声明明细 (Claims)

### QA-GOLD-001 — verified

- prompt_ref: `P-GOLD-001`；round: 2；head_sha: `aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa`
- tier: device-capture；reviewer: qa-agent；verified_at: 2026-03-04T05:06:07Z
- source_command: `qa test fixture`
- 声明文本 (claim_text): Golden claim one: the launch-flow headset capture exists and its SHA-256 matches the ledger.
- 对账检查: ok=true；issues: 无
- 证据 (evidence):

| # | path | tier | bytes | sha256(12) | exists | sha_match | volatile |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `docs/qa/evidence/gold-shot-001.bin` | device-capture | 23 | `db9a1dd10bc2` | yes | yes | no |
| 2 | `docs/qa/evidence/gold-receiver-002.txt` | receiver-confirm | 35 | `8dff0de9fbf0` | yes | yes | no |

### QA-GOLD-002 — warn

- prompt_ref: `P-GOLD-002`；round: 1；head_sha: `bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb`
- tier: host-jvm；reviewer: qa-reviewer-b；verified_at: 2026-03-04T05:06:07Z
- source_command: `qa test fixture`
- 声明文本 (claim_text): Golden claim two: host JVM tests pass while device-side confirmation is still pending.
- 对账检查: ok=true；issues: 无
- 证据 (evidence):

| # | path | tier | bytes | sha256(12) | exists | sha_match | volatile |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `docs/qa/evidence/gold-jvm-003.txt` | host-jvm | 27 | `8480ddd1ccba` | yes | yes | no |

### QA-GOLD-003 — unverified

- prompt_ref: `P-GOLD-003`；round: 1；head_sha: `cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc`
- tier: browser-fixture；reviewer: qa-agent；verified_at: 2026-03-04T05:06:07Z
- source_command: `qa test fixture`
- 声明文本 (claim_text): Golden claim three: the browser fixture capture is planned but no artifact is attached yet.
- 对账检查: ok=true；issues: 无
- 证据 (evidence):

| # | path | tier | bytes | sha256(12) | exists | sha_match | volatile |
| --- | --- | --- | --- | --- | --- | --- | --- |
| - | (无证据) | - | 0 | - | - | - | - |



## 5. 硬失败清单 (Hard Failures)

无。所有 verified 声明均挂有存在且哈希一致的一手证据。


---

本报告由 `spacepro qa report` 依据台账事件与对账结果经模板渲染生成；禁止用字符串补丁改写事实。
This report is generated from the append-only QA ledger by `spacepro qa report`; facts come only from ledger events and reconcile checks.
