# `spacepro device` — Read-Only Device Snapshot & Health Verdict

中文叙述 + English 命令。本文记录 `spacepro device snapshot` / `spacepro device diff` 的设计、在量产 PICO Space Pro（`B3110` / PICO OS 6 / Android 16）上**只读核验过**的 `adb` 输出格式、健康判定规则、脱敏与 `--dry-run` 约定，以及它与 `spacepro doctor` 的分工。

> 边界：编写本功能时，用户正在使用的头显（USB 序列号形如 `PB3110…`，本文一律脱敏）只执行了 `getprop`、`pm list`、`dumpsys`、`settings get`、`ls` 等只读命令。本命令组**不包含任何设备写操作**（无 install / am start / force-stop / settings put / reboot）；所有采集与健康逻辑均通过可注入的 `cli.FakeRunner` 与 hooks 做离线单元测试。本地 `--out` / `--markdown-out` 只写 Mac 上的报告文件（权限 `0600`，默认脱敏）。

## 1. 命令总览与安全分级

| 命令 | 分级 | MCP 工具 | 说明 |
| :--- | :---: | :--- | :--- |
| `device snapshot [--watch <pkg>]... [--all-packages] [--anr-window 168h] [--no-host] [--out f.json] [--markdown-out f.md] [--fail-on-unhealthy]` | `[R]` safe | `spacepro_device_snapshot` | 一次性只读巡检：transport / getprop / 包版本 / 前台焦点 / 电池 / 热 / 磁盘 / Wi-Fi MLO / ANR / Mac LaunchAgent 与端口 → 脱敏 JSON Envelope + 健康结论 |
| `device diff <snapshot-a.json> <snapshot-b.json>` | `[R]` safe | `spacepro_device_diff` | 纯本地比较两份快照（原始 JSON 或 `--json` Envelope 均可），输出身份、版本、遥测、ANR、健康状态变化 |

两条叶子命令都标注 `AnnotateReadOnly`（`access=read`、`safety_tier=safe`、`mcp=true`），因此 MCP `--readonly`（默认）即暴露这两个工具，`readOnlyHint=true`、`idempotentHint=true`。全局 `--json` / `--ndjson` / `--no-redact` / `--device` / `--dry-run` 对它们同样生效。

退出码约定与全仓一致：采集成功恒为 `0`（健康问题是**数据**，不是命令失败）；设备无法解析时复用 `internal/adb` 的确定性错误——无设备 `3 NO_DEVICE`、未授权 `4 ADB_UNAUTHORIZED`、多设备且无唯一 USB `2 MULTIPLE_DEVICES`。仅当显式加 `--fail-on-unhealthy` 且总体结论为 `critical` 时，返回 `1 DEVICE_HEALTH_CRITICAL`（Envelope 同时携带完整 `data` 与 `error`），供排队前门禁脚本使用。

## 2. 为什么需要 snapshot，以及与 doctor 的分工

设备基线此前散落在 `doctor`、`wireless status`、`offline probe`、`system sensors`、`app list` 等十多条命令里，缺少一份**带时间戳、可存档、可跨时间对比**的基线，交接与归因只能靠手工拼输出。

| 维度 | `spacepro doctor` | `spacepro device snapshot` |
| :--- | :--- | :--- |
| 定位 | 实时连通性 / 工具链 / 互斥冲突诊断与修复建议 | 版本化设备基线工件 + 健康结论 + 跨快照 diff |
| 输出 | 检查项表格 + remediation，`--fail-on-conflict` 退出 5 | 结构化 `Snapshot`（JSON）+ Markdown 报告 + `device diff` |
| 采集面 | ADB transport、Wi-Fi 频段、pico-cli、PDC/Connect 互斥、FlClash/Tailscale VPN、Mac Watch | transport、getprop 身份、25 个内置关注包版本、焦点、电池、热、磁盘、Wi-Fi/MLO、ANR 证据、Mac 桥接端口 |
| 频率 | 按需排障 | 按需存档（排队前、交接时、每次验收前后各一份）；无后台轮询 |
| 复用 | 自有检查 | 复用 `adb.Client.ResolveClient` 的三 transport 确定性选择（唯一 USB 优先）与 `adb.Client.WiFiStatus` 的 MLO 解析/脱敏 |

两者都是只读、可安全对正在使用的头显运行；`doctor` 回答“现在哪里有冲突、怎么修”，`snapshot` 回答“这台设备此刻的完整基线是什么、和上次比变了什么”。

## 3. 真机只读核验过的输出格式（2026-12，B3110 / PICO OS 6.3.0 / Android 16）

以下片段均在量产固件上以 `adb -s <usb-serial> shell ...` 只读验证；序列号与局域网地址在本文与仓库源码中一律脱敏或拼接，零泄漏审计（`scripts/zero-leak-audit.sh`）覆盖全部 tracked/untracked 文件。

### 3.1 Transport（`adb devices -l`）

同一头显当时有三条 transport：USB 序列号 `PB3110…`（`model:B3110 product:swan transport_id:3`）、回环无线 `127.0.0.1:15555`（id 5）、局域网无线 `<REDACTED_LAN_IP>:5555`（id 4）。`ResolveClient` 在多 transport 时确定性优先唯一 USB；快照的 `transport` 段保留全部设备与计数（`usb_online=1 wifi_online=2 multi_transport_same_headset=true selection=unique-usb-preferred`）。`emulator-*` 序列号计入 `other_online`，不会被误判为 USB 真机。

### 3.2 身份属性（一次 `getprop` 复合往返）

```text
ro.product.model=B3110
ro.product.brand=Pico
ro.product.manufacturer=Pico
ro.product.device=swan
ro.pxr.product.name=PICO Space Pro
ro.build.display.id=6.3.0
ro.build.version.release=16
ro.build.version.sdk=36
ro.build.version.security_patch=2026-11-01
ro.boot.flash.locked=1
ro.debuggable=0
ro.product.cpu.abi=arm64-v8a
ro.build.fingerprint=Pico/swan/swan:16/BQ2A.260122.002-BP2A.250705.008/20261128140327:user/release-keys
```

### 3.3 电池（`dumpsys battery`）

```text
  AC powered: true
  status: 5          # BatteryManager: 5 = FULL
  health: 2           # 2 = GOOD
  present: true
  level: 100
  voltage: 8905       # mV（多电芯原始值）
  temperature: 290    # 十分之一摄氏度 -> 29.0 C
```

### 3.4 热（`dumpsys thermalservice`）

```text
Thermal Status: 0    # 0=NONE, 1=LIGHT, 2=MODERATE, 3=SEVERE, 4=CRITICAL, 5=EMERGENCY, 6=SHUTDOWN
Cached temperatures:
  Temperature{mValue=40.8382, mType=3, mName=skin, mStatus=0}
  Temperature{mValue=37.0,   mType=2, mName=battery, mStatus=0}
  Temperature{mValue=98.9,   mType=0, mName=CPU7, mStatus=0}
  Temperature{mValue=53.2,   mType=1, mName=GPU9, mStatus=0}
```

CPU 核温在高负载时可达 ~99 C 但 `Thermal Status=0`（无节流）；健康判定以系统 thermal status 与 skin 温度为主，CPU/GPU 峰值仅作证据字段。

### 3.5 磁盘（`dumpsys diskstats`）

```text
Data-Free: 186616568K / 219623996K total = 84% free
System-Free: 0K / 9586180K total = 0% free
Metadata-Free: 19356K / 63488K total = 30% free
App Size: 28344356864
```

`device snapshot` 以 Data 分区的精确字节比计算 `data_free_percent`（显示 85.0%），`df` 不是必需项。

### 3.6 Wi-Fi / MLO（复用 `adb.Client.WiFiStatus`）

`cmd wifi status` 的 `MloLink{...}` 块在真机上给出两条 ACTIVE 5 GHz 链路（ch 44 / 5220 MHz，TX PHY 2593 Mbps，RSSI -19；ch 149 / 5745 MHz，第二条瞬时 PHY 0）。解析器复用 `internal/adb/wifi.go` 的 MLO 正则与脱敏（不保留 SSID/MAC）。

### 3.7 前台焦点（`dumpsys activity activities`）

```text
  ResumedActivity: ActivityRecord{96506788 u0 com.android.settings/.Settings$VpnSettingsActivity t441}
```

解析器兼容 `ResumedActivity` / `mFocusedApp=ActivityRecord{...}` / `mCurrentFocus=Window{...}` 三种形态，Activity 允许以 `.` 开头（如 `.Settings$VpnSettingsActivity` 内部类）。采集期间前台曾为 `com.follow.clash/.MainActivity`（FlClash），快照只记录采集瞬间。

### 3.8 ANR 证据（`ls -lt /data/anr` + `grep Subject` + `dumpsys activity exit-info`）

真机 `/data/anr` 有 3 个 trace（2026-12-03 13:15–13:34），Subject 均指向 `com.example.persona.spacepro/persona.spacepro.platform.LaunchActivity` 的输入超时；`dumpsys activity exit-info` 对应记录为 `reason=6 (ANR)`，带时间戳、RSS 与 `trace=/data/system/procexitstore/anr_*.gz`：

```text
timestamp=2026-12-03 13:33:06.933 pid=9606 ...
process=com.example.persona.spacepro reason=6 (ANR) ...
description=bg anr: Input dispatching timed out (... com.example.persona.spacepro/...LaunchActivity is not responding ...).
state=71 bytes trace=/data/system/procexitstore/anr_2026-12-03-13-33-06-181.gz
```

默认关注列表包含 25 个包（`dev.spacepro.*` 全套与 `.test` 变体、`dev.buffin.spatial*`、`com.example.persona.spacepro`、`com.nwverse.openlark.spacepro`、`dev.gazedrop.xr`、`dev.holovoice.xr.debug`、`dev.neoncoaster.xr`、`dev.netsight.mr`、`dev.picospace.*`、`com.follow.clash`、`com.tailscale.ipn`、`com.picovr.picostreamassistant`、`com.woodfordxr.depthray`）。默认 `--anr-window=168h` 内关注包的 ANR 会把总体结论判为 `critical`——本次真机快照即据此报出 2 条近期 persona ANR（其余 8 项检查 ok）。

### 3.9 Mac 侧桥接健康（host）

只读 `launchctl print gui/<uid>/com.boulea7.spacepro-wireless`（真机 `state = running`）并对 `127.0.0.1` 做 1s TCP 拨号：核心桥接端口 `{15555,12222,13342}` 与伴侣端口 `{3333,8081,18660,18662,19514,9477,9488,9499}` 全部 open。核心三端口或 LaunchAgent 异常判 `warn` 并给出 `spacepro wireless bridge-install && spacepro wireless up` 修复建议；伴侣端口仅作证据。非 macOS 或 `--no-host` 时该检查为 `skip`。

## 4. 健康判定规则

| Check ID | ok | warn | critical |
| :--- | :--- | :--- | :--- |
| `transport` | 设备解析成功（USB 优先） | — | 解析失败直接返回 2/3/4，不出快照 |
| `firmware` | 型号 B3110、`debuggable=0`、`flash.locked=1` | 非 B3110 / debuggable=1 / 未锁 bootloader | — |
| `battery` | level ≥ 30 且温度 < 45 C 且 health=good | level < 30；温度 ≥ 45 C；health 异常 | level < 15；温度 ≥ 50 C；health=dead/over-voltage |
| `thermal` | Thermal Status 0 且 skin < 43 C | status 1–2 或 skin ≥ 43 C | status ≥ 3 或 skin ≥ 47 C |
| `storage` | Data 空闲 ≥ 20% | 空闲 < 20% | 空闲 < 10% |
| `wifi` | 已连接且非 2.4 GHz、RSSI ≥ -75 | 无 IPv4 / 2.4 GHz / RSSI ≤ -75 | — |
| `packages` | 关注包已安装（部分缺失仅入 details） | 全部关注包缺失 | — |
| `anr` | 无 ANR 证据 | 窗口外或非关注包 ANR/trace | 窗口内关注包 ANR 事件 |
| `host_bridge` | LaunchAgent running 且核心 3 端口 open | Agent 未运行或核心端口缺失 | — |
| `collection_errors` | 无 | 任一采集段报错（快照仍产出） | — |

总体 `health.status` 取最严重级别；`conclusions` 给出一行总览与每条 warn/critical 的英文结论，Markdown 报告含完整表格。阈值是面向排队前检查的启发式，可按团队标准在后续版本参数化。

## 5. 使用示例

```bash
# 机器可读快照（默认脱敏 Envelope，健康结论在 data.health）
spacepro device snapshot --json

# 先预览采集配方：14 步只读探针，不执行任何 adb/host 调用
spacepro device snapshot --dry-run --json

# 追加关注包、收紧 ANR 窗口、跳过 Mac 侧检查
spacepro device snapshot --watch com.example.myapp --anr-window 72h --no-host --json

# 存档：脱敏 JSON（0600）+ Markdown 报告
spacepro device snapshot --out ./snap-20261204.json --markdown-out ./snap-20261204.md

# 排队前门禁：有关键健康问题时退出 1
spacepro device snapshot --fail-on-unhealthy --json || echo "device not ready"

# 跨时间归因：比较两份快照（原始 JSON 或 --json Envelope 均可）
spacepro device diff ./snap-20261203.json ./snap-20261204.json --json
```

Agent / MCP 用法：`spacepro mcp serve`（默认 `--readonly`）即暴露 `spacepro_device_snapshot` 与 `spacepro_device_diff`；MCP 调用 `spacepro_device_snapshot` 传 `{"dry_run": true}` 可先取配方。

## 6. 测试与可注入性

- `internal/device/parse_test.go`：电池/热/磁盘/焦点/ANR ls+Subject+exit-info/包 dump/包列表/窗口过滤的表驱动解析测试，夹具取自真机格式但使用虚构包名与拼接的 mock 序列号。
- `internal/device/device_test.go`：用 `cli.FakeRunner` 的 Handler 按命令片段路由全部只读探针，覆盖完整采集+健康判定、脱敏标记、`--dry-run` 零调用、无设备(3)/未授权(4)、`--fail-on-unhealthy`(1)、`--out`/`--markdown-out` 落盘与 `0600` 权限、`--no-redact`、diff 命令与文件/参数错误(2)、注解与 MCP 暴露。
- `internal/mcp/device_tools_test.go`：MCP readonly 列表包含两个 device 工具且 `readOnlyHint=true`，经 JSON-RPC 调用 snapshot 返回 OK Envelope 且不泄漏序列号，`dry_run` 经 argv 桥生效且不执行探针。
- `cmd/spacepro/main_test.go`：全树接线回归与 MCP 计数黄金门（`TestFullSpaceproCommandTreeWiring` / `TestMCPCountGoldenGate`）从注册表动态累计只读/总数并比对 `testdata/mcp_counts.json`；本 lane 新增两个只读工具后用 `make mcp-counts-update` 再生成台账，不再手写计数。

运行：`go build ./... && go vet ./... && go test -race ./...`。

## 7. 剩余边界与风险

- 快照是**采集瞬间**状态；焦点、温度、ANR 计数随时间变化，跨次比较请用 `device diff` 并注意 `--anr-window`。
- ANR 解析依赖 AOSP 常见输出格式；PICO 固件若调整 `dumpsys` 文案，解析器会优雅降级（该段为空并产生 `collection_errors`/skip，不影响其余段）。
- 主机端口探测只覆盖本 kit 约定的回环端口；`--launch-agent-label` 可改 Agent 标签。非 macOS 主机跳过 host 段。
- 健康阈值为内置启发式；`--fail-on-unhealthy` 目前只对 `critical` 退出非零，`warn` 不阻断。
- 本命令不做任何设备写操作；若未来需要“按快照恢复 settings”之类写能力，必须另建 `[W!]` 叶子、`--dry-run` 计划、`--confirm` 门禁与 FakeRunner 测试，并在用户授权的设备窗口执行。
