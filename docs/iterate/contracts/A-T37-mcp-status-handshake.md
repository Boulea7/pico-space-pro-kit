# 交接单 A-T37：`mcp status` 挂载审计、握手冒烟与官方 agent-tool 接缝

- 任务：T37（P1，A 区，parity A2；Agent 挂载闭环）。
- 本轮在 A worktree（分支 `claude/kit-A`）完成 `mcp install` 之后的状态闭环：新增只读 `spacepro mcp status` 与可注入的 stdio 握手探针；`mcp install` 既有六类 Agent 合并/备份/确认门/幂等测试保持全绿。
- 本单同时给出 T36（B 区 `internal/picocli` 官方 pico-cli 适配层）接入 `mcp status` 的精确接缝；该接缝本轮以可选接口 + 假实现测试落地，默认装配不启用。

## 一、新增用户能力

### `spacepro mcp status`（只读、CLI-only，不暴露为 MCP 工具）

- 默认审计全部 7 个配置面：`claude-code`（`~/.claude.json` 顶层 `mcpServers`）、`project`（当前目录 `.mcp.json`）、`cursor`、`claude-desktop`（按 GOOS 取 macOS/Windows/Linux 路径）、`codex`（TOML `[mcp_servers.spacepro]`）、`antigravity`、`gemini`。
- 支持 `--target a,b`（含 `all`，此处 `all` 指全部 7 面；与 `mcp install --target all` 的写入安全子集 4 面刻意不同）、`--config <path>`（JSON 或按扩展名识别 TOML）、`--name`（默认 `spacepro`，复用 `serverNameRe` 校验）、`--binary`（漂移比对，默认走与 install 相同的 `resolveInstallBinary` 优先级）。
- 每个面输出：`config_exists`、`registered`、`command`、`args`、`mode`（`readonly`/`allow-write`/`custom`；裸 `mcp serve` 按服务端默认只读判为 readonly）、`matches_current_binary`（绝对路径清洗比对；裸命令经 `CommandRunner.LookPath` 解析后比对）。
- `--probe`：对每个已注册条目用 `OSHandshakeProber` 真实拉起注册命令，依次完成 `initialize` → `ping` → `tools/list`，返回 `healthy`、`probe_report`（protocolVersion/serverName/serverVersion/toolCount）或 `probe_error`；`--probe-timeout` 接受 Go duration 或裸秒，默认 5s。探针子进程 stderr 截断到 4KiB，超时/失败不影响 status 命令退出码（诊断结果落在 JSON 字段）。
- 配置不可读/JSON 或 TOML 解析失败是逐目标诊断（`read_error`/`parse_error`），命令仍退出 0；非法 `--target`/`--name`/`--probe-timeout` 返回确定性校验错误（退出码 2，`INVALID_STATUS_TARGET` / `INVALID_MCP_SERVER_NAME`）。
- 人类视图为状态表（STATUS/TARGET/MODE/BINARY/HANDSHAKE/CONFIG PATH）+ 漂移/解析/握手告警 + 下一步提示；JSON 走统一 Envelope（SchemaVersion 1.0.0）。
- 命令带 `AnnotateReadOnly` + `AnnotateNoMCP`：不进入 MCP 工具目录，T05 计数台账（只读 52 / 总 91 一档，以 `make mcp-counts` 实测为准）不变；`cmd/spacepro` 黄金计数门通过。

### 代码位置（均在 A 区范围内）

- `internal/mcp/status.go`：结果类型、目标解析、JSON/TOML 条目读取、漂移比对、`newStatusCmd`、人类渲染、`AgentToolInspector` 接缝。
- `internal/mcp/handshake.go`：`HandshakeProber` 接口、`OSHandshakeProber`（os/exec + 管道 + 超时 + 限量 stderr）、`handshakeExchange`（可对任意 io 流测试的协议交换）。
- `internal/mcp/install.go`：`InstallHooks` 增加 `Probe HandshakeProber`、`ProbeTimeout time.Duration`、`AgentTools AgentToolInspector`；`withDefaults` 把 Probe 解析为 `OSHandshakeProber{}`、超时默认 `DefaultHandshakeTimeout=5s`。
- `internal/mcp/server.go`：`mcp` 组注册 `newStatusCmd`。
- `internal/mcp/status_test.go`：11 个新测试（全表面缺失、JSON/TOML/模式/漂移、假探针成功与失败、非法参数、损坏配置、自定义 TOML、schema 边界、内存假对端握手成功/拒绝/超时、对仓内 `bin/spacepro` 的真实子进程握手、install→status 四目标闭环、agent-tool 接缝）。

## 二、本机验证证据（A worktree，2026-12-04）

- `go vet ./internal/mcp/...` 通过；`go test -race -count=1 ./internal/mcp/...` 全 ok；`go test -count=1 ./cmd/spacepro/` 全 ok（含 T05 黄金计数门）。
- 新测试中 `TestOSHandshakeProberAgainstBuiltBinary` 与闭环测试用真实构建二进制验证：`initialize` 回 `serverInfo.name=spacepro`、版本 0.3.0、`tools/list` 只读目录 52 个工具。
- 隔离临时 HOME 端到端冒烟（不触碰真实用户配置）：`spacepro mcp install --target all --binary <worktree>/bin/spacepro --confirm --json` 写入 4 个目标（claude-code/cursor/claude-desktop/codex）；`spacepro mcp status --json` 报 registered=4 drift=0；`spacepro mcp status --probe --probe-timeout 15s --json` 报 probed=4 healthy=4 unhealthy=0，四个面均回 `spacepro 0.3.0 tools=52`。
- 本轮 T55 另跑 `go test -race -count=20 ./internal/mcp/...` 连续 20 轮全 ok（约 74s），并发运行时无 race、无抖动失败。
- 本单按 `scripts/zero-leak-audit.sh` 规则自检：无 IP、序列号、凭据、本机绝对路径；临时 HOME 与二进制路径均以占位描述。

## 三、给 B 区（T36）的官方 agent-tool 接缝

T37 标题中的「衔接官方 agent-tool」在 A 区以接口预留 + 测试固化，不越界创建 `internal/picocli`（B 区目录）。B 区落地 T36 时：

1. 在 `internal/picocli/` 实现官方 `pico-cli setup --agent-tool` 的探测/版本/挂载面解析，提供：
   ```go
   // 满足 internal/mcp.AgentToolInspector
   func (a *AgentToolInspector) InspectAgentTools(ctx context.Context) ([]mcp.AgentToolMount, error)
   ```
   返回的 `AgentToolMount{Agent, ConfigPath, Registered, Detail}` 对应官方四家 Agent 挂载结果；检测必须离线可测（FakeRunner + fixture 输出），不得在 status 路径里真的触发写操作。
2. A 区在 `cmd/spacepro/main.go` 的 `mcp.RegisterMCPCommands(...)` 装配处改为 `mcp.RegisterMCPCommandsWithHooks(root, app, buildRoot, mcp.InstallHooks{AgentTools: picocli.NewAgentToolInspector(app.Runner, ...)})`（该行属 A 区装配，由 A 在 T36 交付后集成；B 区只需在交接单写明构造函数与预期命令名）。
3. 未接线前 `mcp status` 的 JSON 不含 `agent_tools` 字段、人类视图不显示该段；接线后自动出现「Official pico-cli agent-tool mounts」段，检测错误只进 `agent_tool_error`/告警，不改变退出码。
4. 若官方 agent-tool 写入的配置键与 kit `mcp install` 的 `mcpServers.spacepro` 不同键，status 的两套视图会并列展示，便于用户发现重复挂载；是否在 install 中吸收官方挂载能力属 T36/T37 后续产品决策，不在本轮。

## 四、给 E 区的文档建议

- 在 Agent 上手 Playbook 与 `skills/spacepro/SKILL.md` 的 MCP 章节补一句闭环：`spacepro mcp install --dry-run` → `--confirm` → `spacepro mcp status`（必要时 `--probe`）；数字仍引用 T05/T62 的 `make mcp-counts` 真值（本轮实测只读 52）。
- README 工具数统一归 T06；`mcp status` 是新增 CLI 子命令但不是 MCP 工具，不改变工具计数。

## 五、仍待闭环

- 无真机依赖（本任务纯主机配置与 stdio 握手）。
- 官方 pico-cli 已安装环境下的 agent-tool 并列视图手工对照，待 T36（B 区）与本机 pico-cli 实测；Windows 上 `mcp status --probe` 的进程拉起路径随 T17/U7 的 Windows 宿主验证一并抽验。
