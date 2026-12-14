# 设备截图假成功防护与 `device ready/wait/reconnect` 守候原语

> English: `spacepro xr capture-shot` now validates every landed screenshot as a real PNG — the 50-byte `screencap` failure sentinel is renamed to `<out>.invalid` and the envelope returns `ok:false` with exit `1` — while `spacepro device ready|wait|reconnect` provide a wear/screen/capture readiness gate, a scriptable online/offline NDJSON watcher, and a confirmed tiered ADB recovery chain.

本文件对应工作流任务 `device-capture-guard`（variant a），记录 2026-12-05 凌晨 PICO Space Pro 批量 QA 事故后落地的四个原语。所有行为均有离线单测（`FakeRunner` + 夹具 + 假时钟），不依赖真设备。

## 1. 事故背景与修复目标

2026-12-05 凌晨，15 个 app 仓库的 probe/install 截图全部是同一个 **50 字节 ASCII 文本**（`internal/capture/testdata/sentinel-50b.png` 为字节一致的真实物证）：

```text
Failed to take take screenshot. Capturing failed.
```

同一轮中无线 ADB 端点 `127.0.0.1:15555` 报 `device offline`，15 个仓库的自动化全部失败；临时 `install_smoke.sh` 用了 1440 次循环硬等。根因有两层：

1. `adb exec-out screencap -p` 在安全/空间显示上退出码为 0，但 stdout 是失败文本；旧 `xr capture-shot` 把这段文本直接 `WriteFile` 成 `.png`，随后 `WriteResult` 仍返回信封 `ok:true` —— 典型的**假成功**。
2. 缺少统一的设备就绪门、在线守候与分级重连原语，脚本只能用超长轮询掩盖掉线。

修复后：截图必须通过 PNG 魔数 + IHDR + 解码/方差校验；失败产物隔离为 `.invalid`；新增 `device ready`（门）、`device wait`（守候）、`device reconnect`（分级恢复）。

## 2. 退出码约定（与全仓 0..6 对齐）

| 码 | 含义 | 本特性中的触发 |
| --- | --- | --- |
| 0 | 成功 | 截图校验通过；`ready` 为 `ready`/`warn`；`wait` 等到上线；`reconnect` 恢复 |
| 1 | 运行/校验失败 | 截图校验失败（`SCREENCAP_INVALID` / `SCREENCAP_SENTINEL`）；`reconnect` 全部分级耗尽仍不可用（`DEVICE_RECONNECT_FAILED`） |
| 2 | 参数错误 | `--transport` 非法、`--timeout-sec`/`--interval-sec` < 1、未知 flag |
| 3 | 设备不可达 | `ready` 解析不到在线设备（`NO_DEVICE`/`DEVICE_OFFLINE`）；`wait` 超时（`WAIT_TIMEOUT`）；`adb` 不存在（`ADB_NOT_FOUND`） |
| 4 | 缺确认 | `device reconnect` 执行写/ADB 状态步骤但未带 `--confirm`/`--yes`（非 TTY 不挂起） |
| 5 / 6 | 冲突 / 锁定零售固件 | 沿用既有分类，本特性未新增 |

关键回归：**哨兵文件必须 `rc=1` 且 JSON `ok:false`**（单测 `TestCaptureShotSentinelFalseSuccessRegression` 与二进制冒烟双重覆盖）。

## 3. `spacepro xr capture-shot` 增强

在原有 `pico-cli capture screenshot --spatial` + `adb exec-out screencap -p` 回退基础上新增：

| Flag | 默认 | 说明 |
| --- | --- | --- |
| `--wake` / `--no-wake` | `--wake` 开 | 捕获前先发 `input keyevent KEYCODE_WAKEUP`，再读 `dumpsys power` 的 `mWakefulness` / `mScreenOn` / `mProximityPositive`。**任何失败只记录到结果字段，不中断捕获**（`wake_ok=false`、`error_code=WAKE_FAILED` 为非致命告警）。 |
| `--validate` / `--no-validate` | `--validate` 开 | 落盘后校验：PNG 魔数 `89 50 4E 47 0D 0A 1A 0A`、IHDR 宽高、`image/png` 完整解码，并计算采样亮度方差。命中哨兵文本或魔数/解码不符时，产物改名 `<out>.invalid`（不留伪装 `.png`），信封 `ok:false`、退出码 1。`--no-validate` 保留旧行为，仅供诊断。 |
| `--fallback-adb` | `true` | pico-cli 缺失/失败时回退原始 `adb exec-out screencap -p`（既有行为）。 |

成功信封 `data` 新增字段（节选）：

```json
{
  "backend": "adb-screencap",
  "out_path": "./shot.png",
  "bytes": 125338,
  "validate_enabled": true,
  "wake_enabled": true,
  "wake_ok": true,
  "power_state": {"wakefulness": "Awake", "screen_on": true, "proximity_positive": true, "parsed": true},
  "valid_png": true,
  "magic_ok": true,
  "decode_ok": true,
  "width": 1920,
  "height": 1080,
  "pixel_variance": 0.048278,
  "error_code": "",
  "remediation": ""
}
```

失败（哨兵）时 `data` 含 `"valid_png": false, "magic_ok": false, "sentinel": true, "error_code": "SCREENCAP_SENTINEL", "invalid_path": "./shot.png.invalid"`，顶层 `error.code` 同为 `SCREENCAP_SENTINEL`。错误码取值域：`SCREENCAP_INVALID`、`SCREENCAP_SENTINEL`（致命，rc=1）与 `WAKE_FAILED`（仅记录）。

```bash
# 默认：先唤醒/读电源，再校验 PNG（推荐所有自动化使用）
spacepro xr capture-shot --out ./qa/shot.png --json

# 怀疑唤醒链路有问题时，只关唤醒、保留校验
spacepro xr capture-shot --no-wake --out ./qa/shot.png --json

# 诊断原始字节时才关闭校验（会保留可能是文本的 .png）
spacepro xr capture-shot --no-validate --no-wake --out ./qa/raw.png
```

## 4. `spacepro device ready [--json]`

只读能力门，依次检查：ADB 传输/设备状态 → `dumpsys power` 佩戴/屏幕状态 → 一次内存中的 `adb exec-out screencap -p` 真实 PNG 探针（不落临时文件）。

`data` 结构：

```json
{
  "device": {"serial": "<REDACTED_SERIAL>", "model": "B3110", "transport": "usb", "state": "device"},
  "power": {"wakefulness": "Awake", "screen_on": true, "proximity_positive": true},
  "probe": {"attempted": true, "valid_png": true, "magic_ok": true, "width": 32, "height": 24, "bytes": 261, "pixel_variance": 0.048278},
  "level": "ready",
  "blockers": [],
  "warnings": [],
  "remediation": []
}
```

判定规则：

- `level=ready`：设备在线、探针是可解码 PNG 且方差非 0、电源 Awake/亮屏/ proximity 为正。退出码 0。
- `level=warn`（仍 rc=0，信封 `ok:true`）：PNG 探针有效，但未佩戴（`mProximityPositive=false`）、熄屏/非 Awake、电源标记缺失，或帧方差为 0（黑屏/冻结帧）。自动化可继续，但应先唤醒/佩戴。
- `level=blocked`：设备不可达（rc=3，`NO_DEVICE`/`DEVICE_OFFLINE`），或截图探针无效（rc=1，`SCREENCAP_SENTINEL`/`SCREENCAP_INVALID`）。`blockers[]` 与 `remediation[]` 给出原因和下一步。

```bash
spacepro device ready --json | jq '.data.level'
```

## 5. `spacepro device wait`

替代 `install_smoke.sh` 式固定 1440 次循环的守候原语。轮询 `adb devices -l`，按 `--transport usb|wifi|any`（默认 `any`；多在线时优先 USB）选择确定性目标，状态翻转时计数。

```bash
spacepro device wait --transport usb --timeout-sec 3600 --interval-sec 10 --ndjson
spacepro device wait --transport wifi --timeout-sec 1800 --interval-sec 5 --json
```

参数校验：`--transport` 非 `usb|wifi|any` → rc=2；`--timeout-sec`、`--interval-sec` < 1 → rc=2。

`--ndjson` 每行一个事件，字段为 `{ts, event, serial?, transport?, attempt}`，事件顺序示例（offline → 重试心跳 → 上线）：

```json
{"ts":"2026-12-05T01:00:00Z","event":"offline","serial":"192.0.2.10:15555","transport":"wifi","attempt":1}
{"ts":"2026-12-05T01:00:10Z","event":"reconnecting","serial":"192.0.2.10:15555","transport":"wifi","attempt":2}
{"ts":"2026-12-05T01:00:20Z","event":"reconnecting","serial":"192.0.2.10:15555","transport":"wifi","attempt":3}
{"ts":"2026-12-05T01:00:20Z","event":"online","serial":"192.0.2.10:15555","transport":"wifi","attempt":3}
```

事件类型域：`online` / `offline` / `reconnecting`（离线期间每次重轮询的心跳，`attempt` 为轮询序号）/ `timeout`。流末尾是标准 Envelope 终态 `data: {waited_sec, transitions, final_state, events[]}`：等到上线 `final_state=online`、rc=0；超时 `final_state=timeout`、`error.code=WAIT_TIMEOUT`、rc=3。`--json` 模式不流式输出，只返回含完整 `events[]` 的单个 Envelope。

## 6. `spacepro device reconnect`

分级恢复链，每一步记录 `{name, cmd, ok, detail}`，每步后探测 `adb devices -l`；**任一级恢复即短路**，不再执行后续级别：

1. `adb reconnect`（`adb-reconnect`）；
2. `adb connect <endpoint>`（`adb-connect`），端点取 `--endpoint` → 环境变量 `SPACEPRO_ADB_ENDPOINT` → 默认 `127.0.0.1:15555`；
3. 可选 `--bootstrap`：追加 `spacepro wireless up --json`（`wireless-up`，复用既有无线桥接编排）。

安全分级：该命令执行 ADB/主机状态写步骤，**必须 `--confirm` 或 `--yes`**；非 TTY 无确认直接 rc=4（`CONFIRMATION_REQUIRED`），且不发起任何子进程。`--dry-run` 只输出有序计划（rc=0，`data.dry_run=true`），不需要确认。`adb` 二进制缺失属于硬环境故障，第一步即短路返回 `ADB_NOT_FOUND`（rc=3）；某一级命令失败但环境可用时记录 `ok:false` 并升级到下一级；全部耗尽仍不可用返回 `DEVICE_RECONNECT_FAILED`（rc=1，`data.recovered=false`）。

```bash
# 先看计划
spacepro device reconnect --dry-run --json

# 确认后执行前两级（默认端点 127.0.0.1:15555）
spacepro device reconnect --confirm --json

# 指定文档/局域网端点，并追加 wireless up 兜底
spacepro device reconnect --confirm --bootstrap --endpoint 192.0.2.10:15555 --json
```

`reconnect` 结果 `data`：`{dry_run?, endpoint, steps:[{name,cmd,ok,detail}], recovered, device:{serial,transport,state}}`。

## 7. 推荐自动化顺序（替代 1440 次循环）

```bash
set -euo pipefail
spacepro device ready --json            # 0=ready/warn 可继续；1=截图能力坏；3=不可达
spacepro device wait --transport any --timeout-sec 3600 --interval-sec 10 --ndjson
# wait rc=3 超时后：
spacepro device reconnect --confirm --json
spacepro device ready --json
spacepro xr capture-shot --out "qa/${APP}.png" --json   # 哨兵/坏图直接 rc=1，产物进 .invalid
```

## 8. 测试与夹具

- 校验器表驱动测试：`internal/capture/capture_test.go`，夹具在 `internal/capture/testdata/`：
  - `sentinel-50b.png`：字节一致的真实 50 字节哨兵（含 ROM 实际的重复 `take` 与结尾换行）；
  - `sentinel-prose-variant.txt`：规范散文变体；
  - `pixel-1x1.png` / `pixel-32x24.png`（渐变，方差 > 0）/ `pixel-1920x1080.png`；
  - `truncated.png`（魔数后截断）、`truncated-after-ihdr.png`（IHDR 完整无 IDAT）、`jpeg-renamed.png`（JPEG 改后缀）。
- `internal/device/*_test.go`：`ParsePowerState`/`SelectTarget` 表测；`RunWait` 用脚本化状态序列 + 假时钟覆盖 offline→online 事件顺序、超时 NDJSON 顺序与 rc=3、立即上线、轮询错误；cobra 层用 `RegisterDeviceCommandsWithHooks` 注入假时钟验证 `--ndjson` 行序与终态；`reconnect` 用脚本化 `FakeRunner` 覆盖 dry-run、缺确认 rc=4、一级短路、升级到 connect、全失败 rc=1、bootstrap 末级恢复、adb 缺失硬短路。
- `internal/xr/capture_guard_test.go`：哨兵回归（rc=1 + `ok:false` + 隔离）、合法 PNG + wake/power 全字段、`--no-validate --no-wake` 逃生口、截断 PNG 隔离、未知 flag rc=2；既有 `TestSceneInspect...` 的 capture-shot 用例改为预置真实 PNG 夹具以匹配默认严格校验。

```bash
go test ./internal/capture/... ./internal/device/... ./internal/xr/...
go vet ./...
go test ./...
```

全部测试离线运行，不连接真设备；夹具与示例端点使用 RFC 5737 文档地址（`192.0.2.x`），输出默认经过 `cli` 脱敏（序列号/私网 IP）。
