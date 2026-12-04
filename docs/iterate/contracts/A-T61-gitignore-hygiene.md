# 交接单 A-T61：.gitignore 卫生、根二进制防误提交门禁与零泄漏跨区清单

- 任务：T61（P1，A 区，arch 第 11 条 / release F25⑥）。
- 本轮在 A worktree（分支 `claude/kit-A`）完成 A 区范围内的忽略规则加固与可执行门禁；任务表中点名的主检出未跟踪项（根 `spacepro-sshd` 产物、根 `AGENTS.md`、`skills/ego-qa/`、`skills/pico-ego-qa/`）按 T61 行与第四节 U10 归 E/用户决策，A 不触碰主检出目录。
- 另记录本轮实测 `scripts/zero-leak-audit.sh` 的跨区夹具命中：A 区新代码零命中，但门禁当前被 D/B/F 区的测试夹具阻断，需对应分区按本单处理（A 按分区规则不改 `examples/`、`scripts/` 与 B 区包）。

## 一、A 区已落地

1. `.gitignore` 新增锚定根目录的产物规则（`/` 前缀只匹配仓库根，不影响 `internal/build/` 等已跟踪源码包）：
   - `/spacepro`：根目录 `go build -o spacepro` 产物。
   - `/spacepro-*`：根目录 `spacepro-sshd`、`spacepro-sshd-arm64`、`spacepro-linux-amd64`、`spacepro-darwin-arm64`、`spacepro-windows-amd64.exe` 等全部根级 spacepro 产物（既有 `*-arm64`、`bin/`、`dist/` 规则继续生效）。
   - `*.test`、`coverage.out`、`coverage.txt`、`coverage.html`：`go test -c` 与覆盖率产物。
2. `Makefile` 新增 `git-hygiene` 目标并加入 `.PHONY`：
   - 对 13 个代表性产物路径（根二进制、`bin/`、`dist/`、`*.test`、coverage）断言 `git check-ignore` 命中；
   - 对 10 个受跟踪源/装配路径（Makefile、README、install.sh、go.mod/sum、.gitignore、assets.go、`internal/cli/runner.go`、`internal/mcp/server.go`、`cmd/spacepro/main.go`、`.github/workflows/ci.yml`）断言不被忽略；
   - `git add -A --dry-run` 输出不得含 `.exe/.zip/.test` 产物行；
   - 任一断言失败即非零退出。
3. `.github/workflows/ci.yml` 的 `go-test-and-build` 作业在 T17 Windows 交叉构建/`dist-windows` 步骤之后新增「Git ignore hygiene and artifact staging dry-run (T61)」步骤执行 `make git-hygiene`。该步骤运行时 `bin/` 与 `dist/` 已有真实产物，等于在 CI 上用真实工件验证忽略规则。YAML 经 Ruby YAML 解析通过，五个 job 结构不变。

## 二、本机验证证据（A worktree，2026-12-04）

- `make git-hygiene` 退出 0，输出 `git-hygiene OK ...`。
- 负向演练：在仓库根临时创建 `spacepro`、`spacepro-sshd`、`spacepro-windows-amd64.exe` 三个假产物，`git check-ignore` 全部命中，`git add -A --dry-run` 不列出它们；演练后已用普通 `rm` 删除这三个本任务创建的临时文件，`git status` 只剩 T61 自身的三个受控改动。
- `make -n git-hygiene` 解析正常；`go build ./...` 与 `go vet ./...` 不受 .gitignore/Makefile 改动影响。
- A 区新增/修改文件（`.gitignore`、`Makefile`、`.github/workflows/ci.yml`、本单）不含 IP、序列号、凭据或本机绝对路径；`spacepro repo audit` 对 `internal/mcp/status.go`、`handshake.go`、`stress_test.go`、`internal/cli/runner.go`、`runner_capture_test.go` 等本轮新代码无命中。

## 三、零泄漏门禁的跨区阻断清单（需 D/B/F 处理，A 不改）

`./scripts/zero-leak-audit.sh` 在本 worktree 当前退出 1。其前五条 grep 硬规则（CI `docs-scripts-and-audit` 作业实际执行的部分；该作业在构建 `bin/spacepro` 之前跑审计，故原生超集门不在 CI 审计步骤内）只有一个工作树命中：

1. **D 区（阻断 CI grep 门）**：`examples/orbit-courier/test/logbook.test.cjs:125` 的夹具数组含一个 RFC1918 私网段的合成 URL 字面量（`192.168` 段、末两段为数字，完整字面量以源文件第 125 行为准），用于断言 `L.shareLink` 拒绝私网地址。建议按仓内既有片段拼接约定（见 `internal/mcp/runtime_test.go` 中 `testCanonicalWiFi` 的片段拼接写法，把 `192.168.` 前缀与后续八段位分两个字符串）在运行时拼接，使公开源码中不出现连续的四段数字字面量；断言意图（私网地址返回空）保持不变。该文件属 `examples/`，本轮 D 区由另一会话迭代，A 按指令不触碰。修复后 grep 门即绿。

原生超集门（本机存在 `bin/spacepro` 时脚本追加执行 `spacepro repo audit --allowlist scripts/repo-audit-allowlist.txt`）另报 12 条 medium/high，全部在测试夹具，且均为既有代码、非本轮 A 改动引入：

2. **B 区测试夹具的 personal_path / ipv6 规则**：
   - `internal/mac/watch_check_test.go:27,104,143` 与 `internal/mac/keepawake_service_test.go:38`：夹具使用 macOS 用户目录形态的绝对路径，用户名为虚构的 `tester`（即根目录段 `/Users/` 后接 `tester` 的字面量），仍命中 personal_path 规则。
   - `internal/toolchain/resolve_test.go:76,77,80,126,133,136`：`/Users/` 后接虚构用户名 `x` 的 mise/JDK 路径，以及 Android SDK 路径夹具。
   - `internal/system/apk_inspect_test.go:233`：证书 SHA-256 摘要文本中一段冒号分隔十六进制被 ipv6_private 规则误判。
   - 建议 B 区把这类夹具改为 `t.TempDir()` 派生路径或不含 `/Users/<name>` 形态的中性路径；证书摘要样本可对疑似 IPv6 段做片段拆分。`internal/mac/` 虽在 T17 由 A 做过最小平台拆分，但这些测试文案属 B 区日常维护范围。
3. **F 区（allowlist 属主）**：若 B/D 认为这些是有意的合成夹具，可在 `scripts/repo-audit-allowlist.txt` 按现有 glob 约定增补 `internal/mac/watch_check_test.go`、`internal/mac/keepawake_service_test.go`、`internal/toolchain/resolve_test.go`、`internal/system/apk_inspect_test.go`、`examples/orbit-courier/test/logbook.test.cjs`（注意：allowlist 只影响原生 `repo audit`，不影响脚本前五条 grep；第 1 条的 grep 命中仍须 D 改源码或由 F 调整 grep 规则，而 grep 规则脚本归 F 维护，A 只调用不修改）。

## 四、主检出与 U10 边界

- 任务简报记载主检出目录存在未跟踪的根 `spacepro-sshd` 本机编译产物（约 6.6MB）以及 `AGENTS.md`、`skills/ego-qa/`、`skills/pico-ego-qa/`（含另一会话的未提交改动）。A 本轮全程只在 `_wt/kit/A` 工作，未读取/修改主检出的这些文件，也未使用共享 stash。
- 根二进制的处置（删除或移入被忽略的 `bin/`，删除需用户授权、禁用 `rm -rf`）与 `AGENTS.md`/两个 QA skill 目录入库还是留仓外，按 KIT_BACKLOG 第四节 U10 由用户与 E 区决定。本单的 `.gitignore` 加固保证：无论最终如何处置主检出文件，从该分支切出的任何 worktree 中，根级 spacepro 二进制都不会被 `git add .` 误提交。

## 五、结论

T61 的 A 区验收项（`git status` 干净或逐项忽略、`git add .` 预演不含二进制、`make git-hygiene` 与 CI 接线、零泄漏审计中 A 代码零命中）已完成并提交。整条 `scripts/zero-leak-audit.sh` 转绿依赖第三节第 1 条 D 区一行夹具修复（同时是 T04 CI docs 作业转绿的前置）与第 2/3 条 B/F 夹具或 allowlist 处置，已按跨区契约流程交接，不计入 A 区未完成任务。
