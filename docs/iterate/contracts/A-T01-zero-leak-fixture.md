# 交接单 A-T01：零泄漏审计在合并基线上的既有红灯（致 F 区维护者 / D 区）

- 现象：在 A 区集成分支 `claude/kit-A`（T01 合并完成后）运行 `./scripts/zero-leak-audit.sh`，退出码 1，唯一 finding：
  - 规则：`RFC1918 private IPv4`（grep 核心规则，工作树扫描）
  - 位置：`examples/orbit-courier/test/logbook.test.cjs` 第 125 行
  - 该行是链接消毒负向测试夹具：数组中包含一个合成的私网地址字面量，用于断言 `shareLink` 拒绝私网/本地 URL（同组还有 localhost、test.localhost 与一个示例邮箱字面量等负例；具体字面量不在本交接单转写，以免被审计规则二次命中）。
- 归属与成因：该夹具由基点 13 个当日提交中的 `7f73afc`（Orbit Courier 挑战回放，2026-12-04 13:50）引入，晚于待办清单侦察时的 13:00–13:10 全绿基线；A 区已验证基点 `9e9a46c` 上同一行、同一审计脚本核心规则即会命中，**不是 T01 合并 PR #2–#11 引入的回归**。PR #8 对 `scripts/zero-leak-audit.sh` 的改动仅新增「存在 `bin/spacepro` 时追加原生 `repo audit` 超集门禁」，五条 grep 规则与扫描范围未变。
- 分区边界：`scripts/zero-leak-audit.sh` 归 F 区维护（A 区只调用不修改）；`examples/orbit-courier/` 归 D 区（本轮 C/D 不做，Codex 正在改示例）。A 区未改动该脚本与该测试文件。
- 建议处置（任选其一，由 F/D 决定，A 区不代改）：
  1. F 区给 grep 门禁增加与 `scripts/repo-audit-allowlist.txt` 同风格的、针对**测试夹具负例**的精确白名单（按 `文件:行` 或测试目录 + 规则 id），并在脚本注释说明白名单只覆盖「断言拒绝该字面量」的负向夹具；
  2. D 区把该负例地址改为片段拼接（如把四段拆开字符串拼接）或改用文档保留地址/不触发 RFC1918 正则的写法，保持测试断言语义不变；
  3. 若 F 区认为测试目录应整体豁免核心 grep，需同时保证原生 `spacepro repo audit` 的规则与白名单覆盖一致，避免两道门禁口径漂移。
- 影响：T04 扩展 CI 触发器后，docs-scripts-and-audit job 的 Zero-leak security audit 步骤会在功能分支上红；A 区 T04 只改 `.github/workflows/ci.yml`，不会绕过或弱化该审计步骤。在 F/D 处置前，A 区本轮所有 Go/Node/链接门禁证据均为绿，仅此审计项按本单标注为既有问题。
- 备注：本机复现命令（在仓库根）：`./scripts/zero-leak-audit.sh; echo $?`（输出只含 file:line，不回显命中行内容，符合审计脚本保密设计）。
