# E-T01 门禁交接：基点 `9e9a46c` 的 zero-leak 审计被 D 区测试夹具染红

- 发现时间：2026-12-04，E 区 T06 验证时在 `claude/kit-E` worktree 运行 `./scripts/zero-leak-audit.sh`。
- 现象：审计退出码 1，全树唯一命中为 `examples/orbit-courier/test/logbook.test.cjs:125`（RFC1918 私网 IPv4 模式）。该行是测试负例数组中的一个 `https://192.168/16` 段地址字面量（完整字面量见该文件第 125 行），用于断言 `L.shareLink(address, code)` 对非法/私网地址返回空串。
- 性质：这是**测试夹具中的负向样本，不是真实泄漏**；该行由基点提交 `7f73afc`（Orbit Courier 挑战回放）引入。E 区未触碰 `examples/` 与 `scripts/`；同一仓库的主检出 worktree（分支 `feat/white-spatial-starters`，同 HEAD、审计脚本相同）同样存在。
- 影响：通用验收门与 A 区 T04 的 CI `docs-scripts-and-audit` job 在当前基线上会红；T01 串行合并每步跑门禁时会遇到。
- 建议修复（二选一，均不属 E 区范围）：
  1. **D 区（首选，最小改动）**：把该负例改为 RFC 5737 文档地址（`192.0.2.7` 一类，不在 zero-leak 五类模式内）或其他保留「非法地址」语义的占位主机；本轮审计全树仅此一处私网字面量，改后审计应恢复通过。
  2. **F 区**：为 `scripts/zero-leak-audit.sh` 增加按 `file:line` 或行内标记的测试夹具豁免（分区 F 范围已含 `scripts/publish-leak-allowlist.txt` 约定），豁免必须显式登记且只允许测试目录负例。
- E 区自己新增的文档与 `store/` 资产在提交前均通过同一审计模式的定向扫描；审计脚本对二进制图片按 `grep -I` 跳过，图片脱敏以逐张目视 + SHA256 台账为准（见 T28 提交说明）。
