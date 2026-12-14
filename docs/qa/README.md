# `docs/qa/` — QA 台账与证据目录

本目录是 PICO Space Pro kit 所有 QA 活动的**单一事实源**，由 `spacepro qa` 工具管理。使用说明见上级文档 [`../QA_LEDGER_RECONCILE.md`](../QA_LEDGER_RECONCILE.md)，Agent 操作规范见 [`../../skills/qa-ledger-reconcile/SKILL.md`](../../skills/qa-ledger-reconcile/SKILL.md)。

## 目录内容

| 路径 | 说明 | 是否提交 |
| --- | --- | --- |
| `ledger.jsonl` | append-only 声明—证据事件台账（`qa-ledger/v1`），由 `spacepro qa claim add/verify/waive/note` 追加 | 是（团队 QA 记录） |
| `matrix.json` | `spacepro qa matrix import` 生成的规范化提示词/验收矩阵 | 是（由源 prompts 重新生成） |
| `REPORT.md` | `spacepro qa report` 由模板渲染的对账报告 | 是（每次 campaign 刷新） |
| `evidence/` | 一手证据产物：截图、录屏、设备回读、测试输出、浏览器夹具、DSP 输出、进程探针 | 是（小体积文本/夹具；大媒体走仓库既有 media 约定） |

## 铁律

1. **证据先于声明**：证据文件先落入 `evidence/` 并可哈希，再写 `claim` 事件。
2. **路径可移植**：台账只存仓库相对路径；禁止 `/tmp`、`/var/folders`、`~/Downloads`、`/Users/<name>` 形态（对账报 `volatile_path`）。
3. **只追加，不改写**：台账损坏用版本控制恢复或追加纠正事件；禁止用脚本就地修改事件 JSON 或哈希。
4. **verified 必须有一手证据**：六类 tier（`device-capture` / `receiver-confirm` / `host-jvm` / `browser-fixture` / `offline-dsp` / `process-liveness`）至少一条存在且 SHA-256 一致。
5. **交付前对账**：`spacepro qa reconcile --strict --json` 退出码必须为 0。

## 最小流程

```bash
spacepro qa matrix import <prompts.jsonl|dir> --out docs/qa/matrix.json
spacepro qa claim add --id QA-001 --prompt-ref P-001 --round 1 \
  --head-sha "$(git rev-parse HEAD)" --status verified --tier device-capture \
  --evidence docs/qa/evidence/shot.png --reviewer <agent-or-human> \
  --claim-text "与证据一致的事实陈述" --json
spacepro qa reconcile --strict --json
spacepro qa report --out docs/qa/REPORT.md --json
```

English: `docs/qa/` is the append-only claim–evidence ledger root; run `spacepro qa reconcile --strict` before treating any QA campaign as done.
