# Mac 连接决策树分诊与拔插演练记录（mac-connect-doctor / mac-replug-drill）

> 适用对象：macOS（已在 macOS 27.0.1 / arm64 只读核验）与 PICO Space Pro（机型 B3110 / 代号 swan，USB VID `0x2d40`）。
> 知识来源：`docs/MAC_CONNECTION_TROUBLESHOOTING.md`（434 行排障手册）§1 版本基线、§3 九步拔插序列、§4 七类症状表、§5 决策树 B1–B7、§6 权限与防火墙、§8.1 十三列演练记录表、§9 诊断命令表。
> 安全边界：两个子命令**全程只读**，不执行拔插、不运行 `adb kill-server`/`pkill`、不改防火墙或 TCC；所有变更动作只出现在输出的 `next_steps` 中，由操作者本人执行。

English one-liner: `spacepro mac connect-doctor` is a read-only, fixture-tested macOS decision-tree triage for the PICO Space Pro USB/version/adb/firewall/TCC planes, and `spacepro mac replug-drill` guides and records the nine-step replug drill into a JSONL timeline plus a cumulative 13-column Markdown table.

---

## 1. 命令一览

| 命令 | 作用 | 交互 | 写文件 |
| --- | --- | --- | --- |
| `spacepro mac connect-doctor` | 一键采集全部只读证据，映射 §4 七类症状分支 B1–B7，给出结论级别、证据与下一步 | 无（一次性） | 仅在 `--out <dir>` 时写报告 |
| `spacepro mac replug-drill` | 按 §3 九步序列引导拔插演练，在四个检查点快照 USB/adb/显示/音频，生成 §8.1 十三列记录 | TTY 逐步计时引导；非 TTY（Agent/CI）按序列自动快照 | 仅在 `--out <dir>` 时追加 JSONL 与 Markdown 表 |

构建本仓库 CLI：

```sh
make build-spacepro          # 产物 bin/spacepro
# 或直接运行：
go run ./cmd/spacepro mac connect-doctor --json
```

## 2. `mac connect-doctor` 分诊

### 2.1 用法

```sh
# 人类可读终端报告（命中 fail 分支时退出码为 1）
spacepro mac connect-doctor

# 机器可读 JSON Envelope（推荐 Agent / 脚本使用）
spacepro mac connect-doctor --json

# 跳过 adb 采集（无 adb 或只想看 Mac 侧平面时）
spacepro mac connect-doctor --json --no-adb

# 把脱敏后的 JSON 报告 + Markdown 报告写入目录（文件名带时间戳）
spacepro mac connect-doctor --json --out ./connect-doctor-evidence
```

参数：

| 参数 | 说明 |
| --- | --- |
| `--json` | 输出标准 JSON Envelope（`ok` / `data` / `error`）；不加则输出中文终端报告 |
| `--no-adb` | 跳过 `adb devices -l` 与头显 `com.picovr.picostreamassistant` 版本采集，C05/C06 标记 `skipped` |
| `--out <dir>` | 写入 `connect-doctor-<时间戳>.json` 与 `connect-doctor-<时间戳>.md`（内容经仓库统一脱敏） |

### 2.2 采集平面（13 项检查 C01–C13）

| ID | 检查 | 采集命令 / 来源 |
| --- | --- | --- |
| C01 | 主机基线 macOS 版本 / 架构 | `sw_vers -productVersion`、`uname -m` |
| C02 | USB 树 PICO VID/PID/速率/拓扑/接口 | `system_profiler SPUSBDataType -json`；macOS 27 可能返回空树，自动回退 `ioreg -p IOUSB -l -w0` |
| C03 | 雷雳/USB4 端口与连接 | `system_profiler SPThunderboltDataType -json` |
| C04 | Mac 三端版本轨道 | `mdfind` 定位后 `defaults read .../Info.plist CFBundleShortVersionString`（失败回退解析 plist）：PICO Connect 应对齐 `20.6.x`、PICO Streaming Service（ps_server）走独立 `2.5.x` 轨道、PICO Developer Center 为互斥软件 |
| C05 | 头显端互联版本 | `adb -s <serial> shell dumpsys package com.picovr.picostreamassistant` 取 `versionName/versionCode`，应对齐 `20.6.x` |
| C06 | adb 五状态与多 transport | `adb devices -l`（空 / unauthorized / offline / device / mixed；识别 USB 与环回/LAN 多 transport） |
| C07 | 防火墙全局态与 PICO 规则 | `/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate`、`--listapps` |
| C08 | 关键进程与互斥 | `pgrep -fl "PICO Connect.app|/ps_server"`、`pgrep -fl "PICO Developer Center"` |
| C09 | 代码签名主体 | `codesign -dv "/Applications/PICO Connect.app"`，核对 TeamID `Y3N9MZ2AHY` 与 Bundle ID |
| C10 | TCC 四项权限清单 | 只读查询 `~/Library/Application Support/com.apple.TCC/TCC.db`；不可读（SIP/隐私保护）时四项全部标 `manual`，输出系统设置人工核对路径，不直接改 TCC 库 |
| C11 | 聚合显示快照 | 子进程调用 `spacepro mac display-check --json`，统计 `PICO Streaming Display` 数量/模式 |
| C12 | 聚合音频审计 | 子进程调用 `spacepro mac audio-guard audit --json`，识别 PICO 虚拟音频缺失与 `changeDefaultMic` 抢麦 |
| C13 | 聚合无线链路 | 子进程调用 `spacepro wireless status --json`，识别 2.4 GHz 误档与频段告警 |

聚合子命令通过当前可执行文件（`os.Executable()`，PATH 回退 `spacepro`）以 `--json` 调用；任一聚合不可用只把对应检查标为 `unknown`，不影响其余分诊。

### 2.3 分支映射 B1–B7（对应手册 §4/§5）

| 分支 | 症状（§4 表行） | 典型硬性证据 | 级别 |
| --- | --- | --- | --- |
| B1 | USB 树完全没有 Pico/Space Pro，或链路停在 480 Mb/s（USB 2.0 误档） | C02 无 VID `0x2d40`；或速率 tier=`high480` | fail |
| B2 | USB 有 Pico，但 adb 为空 / unauthorized / offline | C06 USB transport 状态异常；USB 见 PICO 而 adb 空 | fail |
| B3 | adb 可见但 Connect 连不上：版本错轨、防火墙拦截、TCC 拒绝、PDC 互斥、进程异常 | C04/C05 轨道不一致、C07 block、C10 denied、C08 PDC 并发 | fail/warn |
| B4 | Connect 能连但只有 1–2 块 PICO Streaming Display | C11 `PICOCount` 为 1–2（目标 3） | warn |
| B5 | 缺 PICO 虚拟扬声器/麦克风，或外接 USB 麦被静音 | C12 audio-guard `fail/warn` | fail/warn |
| B6 | 无线模式找不到设备而 USB 正常（2.4 GHz / 本地网络 / 防火墙 / TUN / AP 隔离） | C13 band=`2.4GHz` 或频段告警 | warn |
| B7 | 切坞输入档后短暂黑屏/显示列表空（重建期正常） | C11 `no_displays` 或 partial 且 0 块虚拟屏 | info（verdict 记 warn，不产生退出码 1） |

JSON `data` 主结构：

```json
{
  "generated_at": "2026-12-05T01:02:03Z",
  "tool": "mac-connect-doctor",
  "doc_ref": "docs/MAC_CONNECTION_TROUBLESHOOTING.md ...",
  "host": {"macos_version": "27.0.1", "arch": "arm64"},
  "checks": [{"id": "C02", "title": "...", "status": "fail", "command": "...", "evidence_summary": "...", "branch_id": "B1", "next_steps": [{"cmd": "...", "why": "...", "risk": "read-only|reversible|manual"}]}],
  "branches": [{"id": "B1", "symptom": "...", "matched": true, "confidence": "high", "severity": "fail", "doc_ref": "...", "reasons": ["..."], "next_steps": []}],
  "verdict": {"level": "fail", "matched_branches": ["B1"], "collector_health": "full|partial|unavailable", "summary": "..."},
  "remediation": [{"priority": 1, "branch_id": "B1", "action": "...", "cmd": "...", "risk": "manual", "doc_ref": "..."}]
}
```

### 2.4 退出码

| 码 | 含义 |
| --- | --- |
| `0` | 无 fail 分支（可能有 warn/info 与人工核对项） |
| `1` | 命中 fail 分支（480M 误档、版本错轨、防火墙拦截、adb offline/unauthorized、TCC 拒绝、音频硬故障等）；JSON Envelope `error.code=CONNECT_DOCTOR_FAIL_BRANCH` |
| `2` | 参数错误（本命令当前无自定义参数校验失败路径；全局 flag 错误由 CLI 统一映射为 2） |
| `3` | 采集器整体不可用（非 macOS 或系统命令全部缺失，`collector_health=unavailable`）；仍输出 13 项检查的 JSON，`error.code=CONNECT_DOCTOR_COLLECTORS_UNAVAILABLE` |

部分采集成功时始终输出完整 JSON，并按实际命中分支决定 0/1。

## 3. `mac replug-drill` 拔插演练

### 3.1 用法

```sh
# TTY 交互：逐步骤引导、按回车计时、四个检查点自动快照（推荐真人演练）
spacepro mac replug-drill --topology dock-usbc --rounds 2 --out ./drill-records

# 非 TTY（Agent / CI / 脚本）：按九步序列自动走查并快照，第 5 步等待 8 秒
spacepro mac replug-drill --topology A-direct --rounds 1 --out ./drill-records --json

# 四种拓扑（必填其一）
spacepro mac replug-drill --topology A-direct          # 拓扑 A：Mac 雷雳5/USB-C 直连计算盒
spacepro mac replug-drill --topology dock-usbc         # 拓扑 B：官方坞 USB-C 档
spacepro mac replug-drill --topology dock-hdmi         # 拓扑 B：官方坞 HDMI 档（HDMI 视频线 + C 数据线）
spacepro mac replug-drill --topology cold              # 冷恢复：重启 Mac 或计算盒后的首次识别
```

参数：`--topology`（必填，四选一，非法值退出码 2 `INVALID_TOPOLOGY`）、`--rounds N`（1–50，默认 1，越界退出码 2 `INVALID_ROUNDS`）、`--out <dir>`（产物目录）、`--json`。

### 3.2 九步序列与检查点

内置步骤与手册 §3 完全一致：1 确认头显在线（baseline 快照）→ 2 退出 PICO Connect → 3 可选重置 adb（仅提示命令，不自动执行）→ 4 拔线（after_unplug 快照）→ 5 等待 5–10 秒总线复位（自动模式注入 8 秒等待，测试中可注入 no-op sleep）→ 6 检查线缆/后置端口/480M 时旋转 C 头 → 7 重插并授权（after_replug 快照）→ 8 启动 Connect 并等待重建（TTY 对本步计时）→ 9 验收三件套（acceptance 快照）。

每个检查点采集四类快照：`usb`（复用 connect-doctor 的 USB/ioreg 解析）、`adb`（`adb devices -l` 状态）、`display`（聚合 display-check Envelope）、`audio`（聚合 audio-guard Envelope）。

TTY 模式下还会询问线缆端口备注、触发场景、关键恢复动作与证据文件；直接回车采用拓扑默认口径。提示输出在 `--json` 时写到 stderr，保证 stdout 是纯 JSON Envelope。

### 3.3 产物（`--out`）

- `replug-drill.jsonl`：**追加**写入的事件时间线，每行一个 JSON 事件，类型为 `run_start` / `step`（含 `elapsed_ms`、`auto`、`snapshots`）/ `row`（含完整 13 列行数据与结构化计时）/ `run_end`。重复运行同一 `--out` 目录会继续追加，不覆盖历史。
- `replug-drill-records.md`：累计的 **13 列 Markdown 主表**，列与手册 §8.1 一一对应：`#`、日期时间、拓扑/坞输入档、线缆与 Mac 端口、触发场景、USB 树结果（VID/PID/速率）、adb devices 结果、Connect 识别（是/否；约耗时）、虚拟屏（数量；分辨率@刷新率）、音频设备、关键恢复动作、恢复总耗时、备注/证据文件。首次运行写标题+表头+分隔行+本轮行；后续运行只追加新行，并按已有数据行数连续编号。

建议按手册 §8 完成至少 6 次演练：A 直连 2 次（含 1 次换线/换口）、B-USB-C 2 次、B-HDMI 1 次、冷恢复 1 次。

### 3.4 JSON 报告要点

`data` 含 `topology`、`rounds`、`tty`、`jsonl_path`、`markdown_path`、`rows[]`（13 列文本单元格 + `connect_identified`/`connect_elapsed_ms`/`total_elapsed_ms` 结构化字段）、`events[]`、`summary{rounds_completed,rows_written,jsonl_events}`。

`replug-drill` 本身不设 fail 退出码：演练是记录与引导工具，采集到的异常原样进入行与快照；参数错误为退出码 2，运行期写文件失败为退出码 1。

## 4. 测试与无设备验证

全部测试不连接真设备，使用 `internal/mac/testdata/connectdoctor/` 下固化的真实输出夹具与 `cli.FakeRunner` 注入：

- 三种 PID/速率 USB JSON（`pid00c5_10g`、`pid00c1_10g`、`pid00c5_480m`）、空树与无 PICO 树；
- 两份 ioreg 文本（含 macOS 27 管道前缀/深缩进格式的回归夹具 `ioreg_io_usb_macos27_format.txt`）；
- adb 五状态与多 transport/残留环回；
- 三份 Info.plist（Connect 20.6.7、Streaming 2.5.6.7、PDC 1.5.1）；
- 防火墙全局开/关与 PICO allow/block 列表、pgrep、codesign、TCC、dumpsys、Thunderbolt；
- display/audio/wireless 聚合 Envelope 夹具（IP 一律使用 RFC 5737 文档地址 `192.0.2.x`，序列号写作 `PB3110****`）。

覆盖内容：解析器表驱动断言、B1–B7 全分支映射与结论级别/退出码、`FakeRunner` 调用断言（含“绝不调用 kill-server/pkill/--confirm”的只读断言）、`--no-adb`、采集器全不可用退出码 3、`--out` 产物；replug 的 JSONL 事件计数与追加、跨运行累计编号、13 列 Markdown golden（`internal/mac/testdata/replug/record_table_golden.md`，可用 `UPDATE_GOLDEN=1 go test ./internal/mac/ -run TestRenderRecordTableGolden` 重新生成并人工核对）、TTY 交互路径。

```sh
go test ./internal/mac/...
go build ./... && go test ./...
bash scripts/zero-leak-audit.sh   # 公开提交前脱敏自检
```

## 5. 隐私与安全口径

- 工具只读取系统状态与 App 元数据；建议的修复动作（授权弹窗、防火墙放行、`pkill`、重装、`audio-guard install --confirm`）均由用户本人执行。
- JSON/Markdown/JSONL 产物经 `cli.RedactValue`/`cli.RedactString` 统一脱敏：PICO 序列号 `PB3110...`、RFC1918/Tailscale IP、令牌、私钥等会被替换；夹具与本文档不包含本机绝对路径、邮箱、真实序列号或私网地址。
- 外发证据包前仍按手册 §9.2 人工过一遍：序列号只写 `PB3110****`、IP 只写 `<headset-ip>`/文档地址、不含 Wi-Fi 名称密码。
