# 交给 Codex：FlClash 相关的待取修复与一个安全 P0

> Claude 泳道的 CLI 功能分支在评审时，多次碰到 `internal/wireless/flclash*.go` 的问题。这部分代码由 Codex 负责，所以相关提交没有放进 Claude 的 PR（#2–#5），只留在本地分支，供 Codex 判断是否取用。所有分支都基于 `fd3a70a`，可能需要按 Codex 当前 head 调整。

## 1. 同一台头显多条 transport 时误报 `FLCLASH_SELECT_DEVICE`

- 现象：头显同时有 USB、tailcat 回环 `127.0.0.1:15555`、局域网 `:5555` 三条 transport 时，不带 `--device` 运行 `spacepro wireless flclash status` 会报 `FLCLASH_SELECT_DEVICE`（退出 2）。其他 wireless 命令（如 `bootstrap`）走 `adb.Client.ResolveClient`，会确定性地选 USB。
- 两个子代理独立复现了同一问题，修法一致：`flClashDevice` 改用 `adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)`，保留 `getprop ro.product.model` 的 B3110 校验，`MULTIPLE_DEVICES` / `DEVICE_NOT_FOUND` / `ADB_UNAUTHORIZED` 的退出码原样透传。
- 本地分支：`claude/fix-flclash-device`（`9501e4d`，附 schema `required` 生成与 probe CLI 测试）、`claude/fix-flclash-device-2`（`c5dec84`，只含设备解析与测试）。二选一即可，后者更小。

## 2. `wireless flclash stage` 的 schema 多出一个位置参数

- 现象：`Use: "stage --profile <local.yaml>"` 让 schema 生成器把 `<local.yaml>` 当成位置参数，MCP 客户端会看到一个 `args` 属性，填写后命令因 `cobra.NoArgs` 退出 2。
- PR #5 已从 schema 侧修复：位置参数检测会忽略属于 flag 的占位符，`InputSchema.required` 从 `MarkFlagRequired` 生成。PR #5 合入后，这个问题即使不改 `Use` 也会消失；把 `Use` 简化为 `"stage"` 是可选的额外清理。

## 3. `flclash probe --dry-run` 输出 0 值像是测过

- 现象：dry-run 时没有发请求，但输出里 `proxy_connect_status`、`https_status` 为 0，`verified_tls` 为 `false`，看起来像真的测过并失败了。
- 建议：加 `dry_run: true`，未测时省略 `verified_tls`（改为指针字段），人类输出写“Dry run: no request sent”。实现参考 PR #5 原始提交 `b37271b`（在 `pico-kit-claude-mcp-concurrency` worktree 中）里 `internal/wireless/flclash_probe.go` 的改动。

## 4. 安全 P0：头显共享存储里残留带凭据的 FlClash 配置

- 来自 `docs/handoff/GAPS_kit-cli-docs.md` 的核查：头显 `/sdcard/Download/FlClash-Sync/` 下仍有一份约 28.8 KB 的 YAML，含真实代理密码、UUID 和 controller secret。之前同步脚本的清理 trap 没有生效。
- `/sdcard` 对其他应用可读，这份文件应尽快删除。删除属于设备写操作，需要用户同意后由 Codex 执行：先只读核对文件哈希前缀，再删除文件和空目录，然后用 `wireless flclash probe` 复核分流仍然正常，并在安全台账里登记。
- 同一份核查还提到：头显 `/data/local/tmp/.spacepro-ssh/tailcat.log` 曾明文打印 tailcat 密钥，建议轮换密钥并清理日志。
- 以后的同步流程应保证无论成功失败都清理暂存文件。
