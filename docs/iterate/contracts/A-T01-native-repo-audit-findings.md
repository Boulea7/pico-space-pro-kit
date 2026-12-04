# 交接单 A-T01：原生 repo audit 在合并树测试夹具中的 13 项发现（致 B 区 / F 区）

- 背景：T01 合并完成后，在 A 区 worktree 内执行 `./scripts/zero-leak-audit.sh`。该脚本在存在 `bin/spacepro` 时会追加运行 PR #8 引入的原生门禁 `spacepro repo audit --allowlist scripts/repo-audit-allowlist.txt`（五条 grep 核心规则始终先跑）。
- 两道门禁当前结果：
  1. grep 核心门禁：仅 1 项既有红灯，即 `examples/orbit-courier/test/logbook.test.cjs:125` 的负向夹具私网字面量，处置见 `A-T01-zero-leak-fixture.md`（归 D/F）。
  2. 原生 repo audit：14 项发现中 1 项来自我方交接单自身转写的示例邮箱（已修正措辞，复跑应消失）；其余 **13 项全部位于 T01 合入的 PR 测试文件**，清单如下（片段已由审计脱敏，本单不转写任何命中字面量）。

| 文件:行 | 规则 | 性质 | 建议处置 | 责任区 |
|---|---|---|---|---|
| `internal/toolchain/resolve_test.go:126` | personal_path | **真实本机用户名路径**：硬编码了开发机真实用户目录下的 Android SDK 根（与本轮构建环境 `ANDROID_HOME` 同路径），属公开仓不应出现的本机绝对路径（具体字面量不在本单转写） | 改为虚构家目录夹具或改用 `t.TempDir()`/环境注入；同文件 133、136 行的导出断言字符串同步修改 | B（internal/toolchain，PR #11） |
| `internal/toolchain/resolve_test.go:76,77,80` | personal_path | 合成 mise/JDK 路径，家目录用户名段为虚构占位 `x` | 可保留（虚构夹具）；建议加入 allowlist 或改用表驱动临时路径 | B + F（allowlist） |
| `internal/toolchain/resolve_test.go:126,133,136` | personal_path | 同上真实路径（见首行） | 同首行 | B |
| `internal/mac/keepawake_service_test.go:38` | personal_path | 合成日志路径，家目录用户名段为虚构 `tester` | 加入 `scripts/repo-audit-allowlist.txt` 的测试夹具条目，或改用 `t.TempDir()` | B（internal/mac，PR #7）+ F |
| `internal/mac/watch_check_test.go:27,104,143` | personal_path | `HomeDir` 钩子返回指向虚构用户目录的路径（用户名段为 `tester`） | 同上；PR #8 allowlist 已含 `internal/mac/mac_test.go`，需补这两个新测试文件或改为目录通配 `internal/mac/*_test.go`（需 F 确认通配口径） | B + F |
| `internal/system/apk_inspect_test.go:233` | ipv6_private | 假 `apksigner` 输出中的证书 SHA-256 冒号十六进制序列被 IPv6 规则误判 | 调整该夹具 digest 形态或在原生审计规则中对证书摘要上下文豁免；亦可加入 allowlist | B（internal/system，PR #6）+ F |

- 影响面与 CI 现状：
  - 当前 `.github/workflows/ci.yml` 的 docs 审计作业在构建 Go 二进制**之前**运行 `./scripts/zero-leak-audit.sh`，CI 上没有 `bin/spacepro`，因此只跑五条 grep 规则——CI 审计步骤的唯一红灯是上表之外的 orbit-courier 夹具（见另一交接单）。
  - 但 PR #8 的原生门禁是发布脱敏基线的一部分（`spacepro repo audit` 与 Envelope 脱敏同规则集）；T62 重建发布产物、T34 归并文档、以及任何在本地先 `make build` 再跑审计的验收都会触发这 13 项。建议在集成分支上由 B/F 在各自 worktree 修复后，经 T01 同一集成轨串行合入。
- A 区边界说明：`internal/mac`、`internal/system`、`internal/toolchain` 属 B 区目录，`scripts/repo-audit-allowlist.txt` 属 F 区；T01 只做 PR 原样集成与冲突解法，未修改上述测试文件与 allowlist。A 区已在 T05 把计数门禁接入 CI（`make mcp-counts-check`），T04 扩展了触发器；CI 的零泄漏步骤未被弱化或绕过。
- 复现：仓库根执行 `make build && ./scripts/zero-leak-audit.sh`（输出仅 file:line 与脱敏片段）。
