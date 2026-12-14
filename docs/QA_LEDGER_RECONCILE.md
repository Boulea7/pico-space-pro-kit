# QA 声明—证据台账与三态对账 (`spacepro qa ledger/reconcile/matrix`)

> 一句话英文：The append-only QA ledger turns every “done” claim into a hashed, tiered evidence record and `qa reconcile` fails closed when wording runs ahead of proof.

## 1. 这个工具解决什么问题

PICO Space Pro 的 QA 信息分散在 PICO Developer Center 文档、`pico-cli` 输出、设备截图、接收端回读、主机测试、浏览器夹具、离线 DSP 产物和进程探针里。常见的元失效（meta-failure）有三类：

1. **完成式措辞先于证据**：报告里写了“已验证 / verified”，但对应的截图、日志或测试产物还没落盘，或者事后才补。
2. **用脚本就地改写证据 JSON**：证据的哈希、字节数被内联 Python 或手工编辑“修正”，台账不再是事实源。
3. **提示词与验收单元没有单一事实源**：上百条 prompt / acceptance 散落在不同文档和 Agent 会话里，哪些已经被声明覆盖、哪些还没人认领，无法对账。

`spacepro qa` 用一个 **append-only JSONL 台账** 作为唯一事实源：

- 每条 `claim` 事件在写入时对证据文件计算 **SHA-256 + 字节数**，并标注六类一手证据 tier；
- `qa reconcile` 重建物化声明，逐条把证据链接重新哈希、检查存在性、tier、路径策略、HEAD 漂移和矩阵覆盖率；
- `qa report` 只从台账字段和对账结果经固定 Go 模板渲染 Markdown，**不存在字符串补丁改事实的路径**；
- Agent（Claude Code / Codex / Antigravity 等）在每个 QA 单元结束时，按 [`qa/README.md`](qa/README.md) 与 [`../skills/spacepro/SKILL.md`](../skills/spacepro/SKILL.md) 的结构化 FINAL 格式写台账，让人、Agent 和 CI 看到同一份账。

## 2. 核心概念

### 2.1 台账事件（`docs/qa/ledger.jsonl`，默认）

每行一个 JSON 事件，只追加、不改写。事件类型：

| type | 作用 | 关键字段 |
| --- | --- | --- |
| `claim` | 一条自包含声明（含证据哈希），同 `id` 再次出现是完整重述（last-write-wins） | `id, prompt_ref, round, head_sha, status, tier, claim_text, evidence[], reviewer, verified_at, source_command` |
| `verify` | 复核事件，把物化声明提升为 `verified` | `id, reviewer, reason, verified_at` |
| `waive` | 豁免事件，记录经评审的例外（不是证据） | `id, reviewer, reason` |
| `note` | 备注，只进事件流，不改声明状态 | `id?, note` |

`claim` 的三态：

- `verified`：已完成且必须挂 **≥1 条一手证据**；
- `warn`：有保留通过（例如主机测试通过但设备侧确认待补）；`--strict` 下 warn 计失败；
- `unverified`：已登记但尚未验证，不触发完成规则。

### 2.2 六类一手证据 tier（封闭集合）

| tier | 含义 | 典型产物 |
| --- | --- | --- |
| `device-capture` | 真机截图 / 录屏 / 日志 | `docs/qa/evidence/*.png`、`*.log`、抓屏 JSON |
| `receiver-confirm` | 设备侧回读 / 安装 / 哈希确认 | `adb` 回读、`pm list`、文件 hash 输出 |
| `host-jvm` | 主机 JVM / Go / 单测执行产物 | `go test` 输出、JUnit/JSON 报告 |
| `browser-fixture` | 无头浏览器 / Ego 夹具捕获 | 截图、HAR、DOM 快照 |
| `offline-dsp` | 离线 DSP / 模型推理证据 | 推理输出张量、benchmark JSON |
| `process-liveness` | 进程存活 / 端口监听探针 | `lsof`、`launchctl`、端口探测结果 |

二手陈述（聊天记录、口头结论、未哈希的转述）不能作为 `verified` 的 primary evidence；证据条目自带的 `tier` 必须属于上述六类，否则报 `bad_tier`。

### 2.3 对账规则与问题码

`qa reconcile` 对每条声明产出 `checks[].issues`，对每条证据产出 `links[]`：

| issue code | 触发条件 | 是否硬失败（verdict=contradiction, exit 1） |
| --- | --- | --- |
| `missing_evidence` | `verified` 声明没有任何证据条目 | 是（同时记 `done_without_primary_evidence`） |
| `done_without_primary_evidence` | `verified` 没有 ≥1 个存在、哈希一致、tier 合法的一手证据 | 是 |
| `file_missing` | 证据路径在磁盘上不存在 | 是（任何状态的声明都会记录；verified 计硬失败） |
| `hash_mismatch` | 重新计算的 SHA-256 与台账记录不一致（字节被篡改/替换） | 是 |
| `bad_tier` | 声明或证据 tier 不在六类之内 | verified 声明的 tier 非法时是 |
| `volatile_path` | 证据路径是易失/机器特定形态（见 2.4） | verified 声明挂该路径时是 |
| `head_sha_drift` | 记录的 `head_sha` 与当前 checkout HEAD 不一致（支持短前缀） | 否，仅提示（证据可能早于最新提交） |
| `strict_warn_failure` | `--strict` 下出现 `warn` 声明 | 是 |

退出码契约（与仓库 `cli` 框架一致）：

| exit | 含义 |
| --- | --- |
| `0` | `reconciled`：无硬失败 |
| `1` | `contradiction`：verified 无一手证据 / 哈希不符 / 链接失效 / strict 下 warn |
| `2` | 台账 schema 损坏或命令参数错（含非法 status/tier、证据文件不存在） |
| `3` | 台账 / 证据根不可读（路径是文件的子路径、权限、缺失台账等） |

### 2.4 证据路径策略（可移植性）

证据路径**优先使用仓库相对路径**，例如 `docs/qa/evidence/shot-001.png`：写入时按当前工作目录解析并哈希，台账里保存原始相对字符串，clone 到任何机器都能复核。

以下形态被判定为 `volatile`，不得为 `verified` 背书：

- `/tmp/...` 与 `/private/tmp/...`（macOS `/tmp` 是符号链接）；
- `/var/folders/...` 与 `/private/var/folders/...`（macOS 每用户临时目录，`t.TempDir()` 也在这里）；
- `~/Downloads/...`；
- `/Users/<name>/...` 任何本机绝对 home 路径。

经评审确需引用的易失路径，用 `qa reconcile --allow-volatile-path <前缀>` 加白名单（可重复或逗号分隔）。白名单只影响对账判定，不改变台账记录。

> 测试夹具一律用 `t.TempDir()` 运行时目录 + **相对路径**记录；需要专门验证 `/tmp` 策略时才在 `/tmp` 下创建测试目录并在测试结束清理。仓库内不得提交本机绝对路径、邮箱、序列号或私网 IP（CI 的 `scripts/zero-leak-audit.sh` 会拦截）。

## 3. 快速开始

在 kit 仓库根目录（或任意包含 `docs/qa/` 的工作区）构建：

```bash
go build -o bin/spacepro ./cmd/spacepro
# 或直接：go run ./cmd/spacepro qa --help
```

### 3.1 登记一条已验证声明

先把证据放进仓库的持久目录，再写台账（**证据先于声明**）：

```bash
mkdir -p docs/qa/evidence
# 例如：真机截图、go test 输出、设备回读文本……
cp /path/to/capture.png docs/qa/evidence/launch-flow-001.png
go test ./internal/qa/... -count=1 | tee docs/qa/evidence/qa-ledger-test.txt

spacepro qa claim add \
  --id QA-KIT-001 \
  --prompt-ref P-017 \
  --round 3 \
  --head-sha "$(git rev-parse HEAD)" \
  --status verified \
  --tier device-capture \
  --evidence docs/qa/evidence/launch-flow-001.png,docs/qa/evidence/qa-ledger-test.txt \
  --reviewer claude-code-agent \
  --claim-text "PICO OS 6 启动流截图正常渲染，且 qa 台账包全部单测通过" \
  --json
```

`--evidence` 支持逗号分隔或重复传入；每个文件在写入时计算 `sha256` 与 `bytes`，证据条目继承 `--tier`（也可在库 API 中逐条指定 tier）。所有命令都支持全局 `--json`（Envelope：`{ok, schema_version, command, data, error}`）、`--dry-run`（只预览不写）、`--confirm/--yes` 与 `--no-color`。

预览而不落盘：

```bash
spacepro qa claim add ... --dry-run --json
```

### 3.2 导入提示词矩阵

把分散的 prompts 汇总成单一矩阵。输入可以是 JSONL（每行 `{id, prompt, acceptance:[...], round}`）、JSON 数组、`{"prompts":[...]}` 包装，或一个目录（递归读取 `*.jsonl/*.ndjson/*.json`，按 id 去重，后读入的源覆盖重复项）：

```bash
spacepro qa matrix import prompts.jsonl --out docs/qa/matrix.json --json
spacepro qa matrix import docs/prompts-campaign-dir --out docs/qa/matrix.json --json
```

矩阵里的 `id` 或 `ref` 都可以被声明的 `--prompt-ref` 命中（别名覆盖）。

### 3.3 三态对账

```bash
spacepro qa reconcile --json                 # 默认 --ledger docs/qa/ledger.jsonl --matrix docs/qa/matrix.json
spacepro qa reconcile --strict --json        # warn 也计失败
spacepro qa reconcile --allow-volatile-path /srv/qa-reviewed-tmp --json
```

JSON `data` 的形状（稳定机器契约）：

```json
{
  "ledger_path": "docs/qa/ledger.jsonl",
  "events": 12,
  "claims_total": 9,
  "by_status": {"verified": 6, "warn": 2, "unverified": 1},
  "by_tier": {"device-capture": 4, "host-jvm": 3, "receiver-confirm": 2},
  "checks": [
    {"claim_id": "QA-KIT-001", "ok": true, "issues": []}
  ],
  "links": [
    {"ref": "QA-KIT-001", "target": "docs/qa/evidence/launch-flow-001.png",
     "exists": true, "sha_match": true, "volatile": false}
  ],
  "matrix": {"prompts": 115, "covered": 80, "unmapped": 35,
             "unmapped_refs": ["P-101"], "orphan_refs": ["P-999"]},
  "verdict": "reconciled"
}
```

CI 中直接用退出码做门禁：

```bash
spacepro qa reconcile --strict --json > qa-reconcile.json
# 0 = reconciled；1 = contradiction；2 = schema/参数；3 = 不可读
```

### 3.4 生成 Markdown 报告

```bash
spacepro qa report --out docs/qa/REPORT.md --json
```

报告由固定模板渲染：三态统计、tier 分布、矩阵覆盖（含未覆盖 prompt 与台账孤儿 ref）、每条声明的字段与证据表（exists / sha_match / volatile）、硬失败清单。对账矛盾时报告仍会写出（便于留档），但命令以 exit 1 返回。

### 3.5 生命周期事件

```bash
# 复核后把已有声明提升为 verified（仍受 reconcile 证据门禁约束）
spacepro qa verify --id QA-KIT-002 --reviewer codex-agent --reason "设备回读一致" --json

# 经评审的豁免（必须给 reviewer 与 reason；豁免不是证据）
spacepro qa waive --id QA-KIT-003 --reviewer qa-lead \
  --reason "已知 PICO Connect 麦克风缺陷，跟踪 PITFALLS 条目" --json

# 备注（不改状态）
spacepro qa note --id QA-KIT-001 --note "下一轮补 receiver-confirm 证据" --json
```

## 4. 台账文件格式（schema `qa-ledger/v1`）

一行一个事件，例如：

```json
{"ts":"2026-12-05T08:00:00Z","type":"claim","id":"QA-KIT-001","prompt_ref":"P-017","round":3,"head_sha":"0123456789abcdef0123456789abcdef01234567","status":"verified","tier":"device-capture","claim_text":"……","evidence":[{"path":"docs/qa/evidence/launch-flow-001.png","sha256":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855","bytes":0,"tier":"device-capture"}],"reviewer":"qa-agent","verified_at":"2026-12-05T08:00:00Z","source_command":"spacepro qa claim add"}
```

- 时间一律 RFC3339 UTC；
- `sha256` 为小写十六进制；`bytes` 为写入时文件大小；
- 台账通过进程内 mutex + POSIX `flock` + 单次 `O_APPEND` 单行写保证并发追加不交错（见 `internal/qa/ledger.go`）；
- 损坏行在 `LoadLedger` 时返回带行号的 `SchemaError`（CLI exit 2），**不要手工把 JSON 改回“好看”**：应从版本控制恢复或追加纠正事件。

目录约定见 [`qa/README.md`](qa/README.md)。

## 5. 给 Agent 的工作流要求

所有 Agent（Claude Code / Codex / Antigravity / Ego QA worker）在完成一个 QA 单元后，必须把结构化 FINAL 结果落台账，而不是只在对话里宣布完成。完整规则见 [`qa/README.md`](qa/README.md) 与 [`../skills/spacepro/SKILL.md`](../skills/spacepro/SKILL.md)。要点：

1. 先产出并保存证据文件到 `docs/qa/evidence/`（仓库相对路径），再运行 `qa claim add`；
2. `--status` 必须与证据强度一致：没有一手证据只能写 `unverified` 或 `warn`；
3. 每个会话结束前运行 `spacepro qa reconcile --strict --json`，exit 非 0 时先修账/补证据，再交付；
4. 不得用脚本改写台账或证据哈希；纠正只能追加新事件（同 `id` 的 claim 重述，或 verify/waive/note）。

## 6. 测试与开发

```bash
go build ./...
go vet ./...
go test ./internal/qa/... -v
go test -race ./internal/qa/...
go test ./...
```

`internal/qa` 的单测不连真设备：用 `t.TempDir()` 构造台账与夹具证据，覆盖正常通过、篡改字节（`hash_mismatch`）、删文件（`file_missing`）、verified 无证据（`done_without_primary_evidence`）、`/tmp` 易失路径（`volatile_path` + 白名单）、strict warn、HEAD 漂移、矩阵合成覆盖率、报告 golden 与“报告字符串只来自台账”、24 goroutine × 40 事件并发追加原子性，以及经 `cli.Execute` 的 CLI 退出码 0/1/2/3 全链路。Golden 报告在 `internal/qa/testdata/report_golden.md`；模板有意变更时用 `QA_UPDATE_GOLDEN=1 go test ./internal/qa/ -run TestReportGolden` 重新生成并人工审阅 diff。

相关文档：[`TOOLCHAIN_AND_WORKFLOWS.md`](TOOLCHAIN_AND_WORKFLOWS.md)、[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)、[`../README.md`](../README.md)。
