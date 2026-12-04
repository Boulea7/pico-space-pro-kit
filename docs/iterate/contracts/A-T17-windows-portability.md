# 交接单 A-T17：Windows x64 交叉构建、发布资产目标与 macOS 专属命令隔离

- 任务：T17（P0，A 区，parity A5，用户 12-04 当面追加的「有线与 Windows」回扫项）。
- 本单记录 T17 的落地内容、一处跨 B 区目录的最小可移植性改动、验证证据，以及待用户机器与发布授权的剩余项。

## 验收对照

1. 全模块 Windows 交叉构建：`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` 通过（本机 Go 1.27.4 工具链验证；`go.mod` 声明 go 1.24）。
2. CI 接线：`.github/workflows/ci.yml` 的 `go-test-and-build` 作业在 T05 计数门禁之后新增步骤「Windows x64 cross-build, test compilation and macOS-only guard (T17)」，依次执行 `make build-windows`、对 `internal/build/...` 与 `internal/mac/...` 的 Windows `go vet`、两个包的 `GOOS=windows go test -c` 测试交叉编译、断言 Windows exe 非空且内含 `MACOS_ONLY` 字符串、再执行 `make dist-windows` 并断言 zip 与 sha256 sidecar 存在。
3. Makefile 资产目标：
   - `build-windows`：交叉编译 `bin/spacepro-windows-amd64.exe`（PE32+ console x86-64，`-trimpath`，带版本 ldflags）。
   - `dist-windows`（依赖 `build-windows`）：`zip -j` 生成 `dist/spacepro-windows-amd64.zip`（exe 位于归档根），并在 `dist/` 内生成 `spacepro-windows-amd64.zip.sha256`，格式为 `<sha256>  spacepro-windows-amd64.zip`，与 `install.sh` 清单校验同一约定；本机 `shasum -a 256 -c` 校验 OK。
   - `.PHONY` 与 `clean` 已同步；`bin/`、`dist/` 本就在 `.gitignore`，产物不入库。
4. macOS 专属命令明确报错：新增 `internal/mac/platform.go`，定义稳定错误码常量 `MacOnlyErrorCode = "MACOS_ONLY"` 与组级 `PersistentPreRunE` 安装函数 `installMacPlatformGuard`，在 `RegisterMacCommandsWithHooks` 创建 `mac` 组时挂载。守卫覆盖全部叶子能力：`mac display-check`、`mac watch-check`、`mac keepawake <status|install|uninstall>`、`mac audio-guard <status|audit|install|uninstall>`。CLI 人类输出、`--json` Envelope 与 stdio MCP（同一 root 经 `SetArgs` + `cli.Execute`）走同一守卫。非 darwin 时返回 `cli.RuntimeError("MACOS_ONLY", ...)`：退出码 1、`error.category=runtime`、消息明确点名 macOS 与受影响子系统，并带 remediation（改用 device/wireless/cast/xr 跨平台组或在 Mac 上运行）。
5. 路由边界：守卫对 `cmd == macCmd`（组命令本身、`mac --help`、`mac typo` 这类落到 `cli.GroupRunE` 的调用）直接放行，因此未知子命令仍返回既有 `UNKNOWN_COMMAND` / 退出码 2；该行为由 `TestMacGroupUnknownSubcommandKeepsValidationError` 与既有 `TestMacUnknownSubcommandReturnsValidationError` 双重钉住。
6. 测试与契约更新：
   - 新增 `internal/mac/platform_test.go`：`TestMacGroupNonDarwinReturnsMacOSOnly` 对 windows/linux 两个平台 × 4 个叶子 argv 共 8 组，断言退出码 1、Envelope `ok=false`、`error.code=MACOS_ONLY`、category、消息含 macOS、remediation 非空、`FakeRunner.Calls()==0`（守卫先于任何探针）；`TestMacGroupDarwinGuardAllowsDryRun` 证明 darwin 注入路径放行且 dry_run 报告不变；`TestMacGroupUnknownSubcommandKeepsValidationError` 钉住路由边界。
   - `internal/mac/display_check_test.go` 的 `TestDisplayCheckNoProbeAndNoDisplays` 原表包含 linux/windows 期望 `status=unavailable`（退出 0 的软降级）。T17 的新契约是整组在非 macOS 上明确报错，故这两行改由 `platform_test.go` 的 MACOS_ONLY 断言覆盖；表中保留 darwin `dry_run` 行。`display_check.go` 内 `Platform != "darwin"` 的 `unavailable` 报告分支保留，作为直接调用 RunE 时的防御层。
   - `internal/build/lock_test.go` 夹具里硬编码的本机真实用户目录字面量已改为虚构用户名段（与 `internal/mac` 既有 `tester` 夹具同口径），顺带消除一处 personal_path 审计命中。

## 跨 B 区目录的最小改动（需 B 区知悉）

- T17 验收门是「整个模块」Windows 构建通过，而合并树中唯一编译阻断位于 B 区包 `internal/build`：T01 合入的 PR #11 文件锁 `lock.go` 直接使用 Unix 专用的 `syscall.Flock / LOCK_EX / LOCK_NB / LOCK_UN`，Windows 下未定义。A 区按 T17 验收要求做了最小、行为保持的平台拆分：
  - `internal/build/lock.go`：移除 `syscall` 导入，`AcquireLock/TryAcquireLock/Release` 改调平台助手 `flockExclusive(f, nonBlocking)` 与 `flockUnlock(f)`；错误包装文案（`acquire build lock %s: %w`、`lock busy: %w`）与 `FileLock` 行为不变。
  - 新增 `internal/build/lock_unix.go`（`//go:build !windows`）：原 `syscall.Flock` 实现。
  - 新增 `internal/build/lock_windows.go`（`//go:build windows`）：用已在 `go.mod` 的 `golang.org/x/sys/windows` 的 `LockFileEx/UnlockFileEx` 对首字节做范围锁；非阻塞加 `LOCKFILE_FAIL_IMMEDIATELY`，与 Unix `LOCK_NB` 语义对应；OVERLAPPED 布局加解锁一致。
  - `internal/build/lock_test.go` 既有互斥/释放测试在 darwin `-race` 下通过；Windows 测试二进制经 `go test -c` 交叉编译通过（Windows 宿主上的实际锁竞争行为列入 U7 抽验）。
- 请 B 区后续在 `internal/build` 迭代时保留 `flockExclusive/flockUnlock` 平台接缝；若重构锁实现，请同步更新本单与 CI 的 T17 步骤。
- `internal/mac/` 按 T17 任务表明确划归 A 区本轮修改（文件列含 `internal/mac/（构建标签/降级）`），该包日常归属 B 区。请 B 区后续新增 mac 叶子能力时依赖组守卫，不必重复平台判断；若未来要让某个 mac 组命令在 Windows 真正可用（V8 的产品决策选项），需先与编排/A 区确认是移出 `mac` 组还是调整守卫。`MACOS_ONLY` 是公开 Envelope/MCP 错误码，重命名需走 schema 版本与计数/契约流程。
- 文档侧（E 区）建议在 Windows/安装相关文档与 FAQ 中补一句边界说明：Windows x64 资产提供完整跨平台命令集；`spacepro mac *` 在 Windows/Linux 返回 `MACOS_ONLY` 明确错误；本轮不提供 CoreAudio/launchd/共享审计的 Windows 等价实现（对应待办第五节 V8 的产品决策）。

## 本机验证证据（A worktree，2026-12-04）

- `go test -count=1 -race ./internal/build/... ./internal/mac/...`：两个包均 ok。
- `go test -count=1 ./...`：26 个包全部 ok（无失败）。
- `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...`：退出 0。
- `GOOS=windows ... go vet ./internal/build/... ./internal/mac/...`：通过；两个包 `go test -c` 产出 PE32+ 测试二进制。
- `make build-windows && make dist-windows`：exe 为 PE32+ x86-64；zip 含单个 exe；sha256 sidecar 自校验 OK；`grep -a MACOS_ONLY` 命中 Windows exe。
- 本机 darwin 宿主二进制冒烟：`spacepro mac display-check --dry-run --json` 返回 ok/dry_run；`spacepro mac typo --json` 返回 `UNKNOWN_COMMAND` 且退出码 2（守卫未劫持组路由）。
- 新交接单本身按 `scripts/zero-leak-audit.sh` 的五条 grep 规则自检，不含 IP、邮箱、本机绝对路径、序列号或凭据。

## 仍需用户/后续任务闭环

- U7（Windows 宿主实测，Agent 不可代做）：在真实 Windows x64 机器解压 zip、校验 sha256 sidecar（Windows 自带 `certutil -hashfile` 或等价工具）、运行 `spacepro-windows-amd64.exe mac watch-check --json` 确认 `MACOS_ONLY` 提示可读、并验证 `install.sh` 在 Git-Bash/MINGW 下的 ZIP 指引分支。
- U2/T62：`dist-windows` 产物与 sidecar 需并入 T62 的多平台 `SHA256SUMS` 重建矩阵与 Release 发布作业；创建/上传 GitHub Release 资产属外部写操作，须用户授权后点击，A 区本轮不推送分支、不建 Release、不加远程。
