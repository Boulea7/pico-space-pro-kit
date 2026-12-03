# spacepro CLI/MCP 新命令提案（基于代理真实重复操作的价值排序）

> 文档性质：`pico-space-pro-kit`（v0.3.0，schema v1.0.0，80 个可执行命令规格、默认只读 39 个 MCP 工具 / `--allow-write` 68 个）的下一阶段命令设计提案。
> 证据来源：2026-12-02 至 2026-12-04 多轮 Agent 接管记录中，代理在真实设备与本机环境里反复执行的操作序列（agy / codex 共 20 余个分片、数千次工具调用）。每条提案标注的「出现次数」是对应手工序列在 mined 记录中的 `times_seen` 汇总（同一模式跨分片重复记录，属操作重复次数的下界）。
> 隐私口径：本文为公开仓库内容，所有示例一律使用占位符（`<SERIAL>`、`<LAN_IP>`、`<TAILCAT_ADDR>`、`<MEETING_NO>` 等），不含真实序列号、IP、MAC、人名、会议号、令牌或本机绝对用户名路径。所有新命令必须沿用 `internal/cli/redact.go` 的默认脱敏与 `--no-redact` 反向开关。
> 去重原则：第 0 节先列「v0.3.0 已覆盖、本提案不重复造」的能力；每条提案在「与现有命令关系」中明确标注 **新增 / 合并 / 改进**。

---

## 0. 现状基线与设计契约

### 0.1 v0.3.0 已经产品化、本提案不再重复的能力

下列手工序列在记录后期已被固化为现有命令，本提案只做差距核对与增强，不另起命令：

| 手工原型 | 已落地命令 | 本提案的增量 |
|---|---|---|
| 无线桥接 200 行 compound（phantom→tcpip→sshd→tailcat→LaunchAgent→reverse→验收） | `wireless up` / `wireless bridge-install` / `wireless doctor` / `wireless status` | 补 `pair`、`reconcile`、`watch`、`tailcat` 子组、`ssh --cmd` 选路（提案 P1-16~20） |
| S60 麦克风抢占守护（CoreAudio 事件监听 + LaunchAgent） | `mac audio-guard install/status/audit/uninstall` | 补电平实测+日志溯源+一键修复的 `mac mic-doctor`（Top 12）与 `test-strike` |
| 三套日志 tail/grep、OBS 锁/冲突/TCC 只读诊断 | `cast obs-doctor`、`doctor` | 补 `system logs`、OBS 控制面 `obs` 组（Top 2） |
| 16KB ELF 预检 + 批量 APK 安装 | `offline sideload`、`system verify-apk`、`system preflight` | 补清单台账 `app deploy`（Top 3）、签名/归档 `apk audit`（Top 4）、构建编排 `app build`（Top 5） |
| PicoCast 会话 + adb forward + OBS 配置打印 | `cast flv-start` / `cast flv-check` | 补端到端编排 `cast live`（Top 6）与量化测量 `cast measure`（Top 7） |
| 空间截图（pico-cli 优先、adb 回退） | `xr capture-shot`、`cast spatial-shot` | 补场景驱动采集 `qa capture`（Top 8）、流守护 `cast stream`（P1-21） |
| pico-cli 294 App Functions 护栏调用 | `xr app-function list/run`、`xr interact`、`xr scene-inspect`、`xr a11y-audit` | 作为 `qa capture` / `recipe run` 的底层原语 |
| 综合体检（USB/Wi-Fi 频段、pico-cli、PDC↔PDC Connect、双 VPN） | `doctor` | 补跨通道统一 `device status`（Top 1）、主机资源 `system resources`（P1-24） |
| 零泄漏审计脚本 | `scripts/zero-leak-audit.sh`、`make audit`、`internal/cli/redact.go` | 包成 `repo audit` / `redact`（P1-14） |
| SKILL.md 导出 | `skill export` | 与 `recipe` 联动（Top 15） |

### 0.2 所有新命令必须遵守的 Agent 友好契约

1. **单一 JSON Envelope**：`--json` 输出 `{ok,schema_version,command,device,data,error}`；流式命令用 `--ndjson`，每行一个阶段/事件对象，末行信封。人类 TTY 模式给紧凑表格 + 一行结论，禁止把 `ioreg`/日志/JSON 原文灌给调用方。
2. **字段投影**：所有读命令支持 `--fields a.b,c` 与 `--limit`，默认只返回 Agent 决策所需字段；大产物写文件并在信封里给 `artifact_path`、`sha256`、`bytes`，不把全文塞进 stdout。
3. **确定性退出码**：复用 0..6；验收/断言类失败在 `error.code` 用稳定机器码（如 `QA_ASSERT_FAILED`、`HASH_MISMATCH`、`HUMAN_ACTION_REQUIRED`），退出码优先映射到既有语义：断言/校验失败用 `2`（参数/契约）或 `1`（运行时），设备/工具不可达用 `3`，需授权/确认/人工点击用 `4`，互斥/单槽冲突用 `5`，锁定零售机用 `6`。需要新增的语义（如「探针超时」「工具链缺失」）只在 `error.category` 与 `error.code` 表达，不破坏 0..6 表。
4. **幂等**：所有写/编排命令默认 `--dry-run` 预览；重复执行收敛到同一状态（已存在的 forward/LaunchAgent/场景/台账记录不重复创建）；台账类写操作追加 JSONL 并带 `prior_sha256` 链或幂等键。
5. **确认分层**：`safe` 只读进 MCP 默认只读集；`modify` 命令级不强制确认但 MCP 写集才暴露；`high_risk` 必须 `--confirm/-y` 或 TTY 确认（非 TTY 无 `--confirm` 退出 4）。新增的「需要真人在原生界面点击」建模为成功的中间态 `status:"needs_human"` + `manual_actions[]`（含 `pane_url` 深链与精确步骤），配合 `--wait`/`--resume` 可恢复，**不得返回失败伪装**。
6. **超时与进程清理内置**：Go `context.WithTimeout` + 进程组 kill，替代 macOS 缺失的 GNU `timeout`；长任务支持 `--job` 返回 job id，`job status/log` 可查，不再依赖外部会话轮询。
7. **脱敏默认开**：新命令的 JSON/NDJSON/日志/产物清单全部过 `cli.RedactValue`；OBS 密码、tailcat 地址/密钥、配对码、token 一律不回显（只给指纹/长度）。
8. **MCP 自动派生**：新命令在 `Register*Commands` 加注解后，`schema --json` 与 `mcp tools` 自动收录，工具名按现有规则 `spacepro_` + 路径下划线化；只读工具进默认 39 集，写工具进 `--allow-write` 集；长交互/GUI 命令继续标 `mcp_exposed=false` 并在本文说明。
9. **并发安全**：访问同一台设备的命令共享设备锁（`~/.cache/spacepro/locks/device-<device-key>.lock`，`flock`/Go 文件锁）；Gradle 构建共享工程锁；Ego/浏览器实例按 `--worker` 名注册，避免多 Agent 互抢。

---

## 1. 提案价值排序总表

排序口径：`价值分 ≈ 重复次数 × 失败代价 × 现有缺口 × Agent 杠杆`。次数为 mined 序列 `times_seen` 汇总（约数，标注主要来源）。

| # | 命令（主签名） | 类别 | 累计重复 | 与 v0.3.0 关系 | 优先级 |
|---|---|---|---|---|---|
| 1 | `device status` / `device target` | 设备上下文 | ≈55（16+7+5+6+4+3+…） | 新增顶层 `device` 组，聚合 `doctor`/`wireless status`/`mac display-check` | P0 |
| 2 | `obs` 控制组（`status/scenes/control/vcam/screenshot/verify-motion/provision/up/logs`） | 主机控制面 | ≈55（WS 样板 11+control 11+up 10+vcam 5+…） | 新增 `obs` 组；`cast obs-doctor` 并入 `obs doctor`（保留别名） | P0 |
| 3 | `app deploy --manifest` | 批量安装/台账 | ≈70（qa install 24+35、deploy 5、app deploy 7、ledger 4） | 新增 `app` 组；组合 `offline sideload`+`system verify-apk` | P0 |
| 4 | `apk audit` / `apk freeze` / `apk compare` | APK 核验 | ≈32（audit 8+manifest 3+attest 4+freeze 3+stage 8+…） | 新增 `app audit`；增强 `system verify-apk`（补签名） | P0 |
| 5 | `app build` + `toolchain resolve` | 构建编排 | ≈45（build 6+10+4、toolchain 5+6、self install 2、锁 6） | 新增 `app build`/`toolchain`；`doctor` 增工具链段 | P0 |
| 6 | `cast live`（含 `stage`/`keepalive`） | 端到端编排 | ≈38（stage 8+live 2+session 5+flv-link 3+start 5+web 4+windows 6+setup 2） | 新增编排命令；复用 `cast flv-start`/`obs`/`device` | P0 |
| 7 | `cast measure`（流质量量化） | 量化验收 | ≈28（measure 6+cadence 脚本 7+vcam-shot 2+stream QC 6+…） | 增强 `cast flv-check`/`sample-check`，新增测量子命令 | P0 |
| 8 | `qa capture`（场景驱动真机采集） | QA 采集 | ≈48（capture 16+16、instrument 3、webview 6、chat-check 4、统一 capture 3） | 新增 `qa` 组；编排 `xr capture-shot/interact` | P0 |
| 9 | `qa gallery`（画册/报告流水线） | 证据交付 | ≈52（gallery 12+12+3+3、report 8、report-update 8、links 6） | 新增 `qa gallery`/`docs check-links` | P1 |
| 10 | `qa index`（战役索引/状态/runs/evidence） | 可观测台账 | ≈75（inventory 22+9、status 20+22、runs 6+5、evidence 8+4、ledger 4） | 新增 `qa index/status/runs/evidence` | P0 |
| 11 | `media`（preflight/contact-sheet/package/reel） | 媒体加工 | ≈30（package 8、normalize 11、probe 3、preflight 2、reel 1、sheet 2） | 新增 `media` 组；复用 `cast sample-check` QC 逻辑 | P1 |
| 12 | `mac mic-doctor`（+`audio set-input`/`audio-echo`） | 音频排障 | ≈30（mic-doctor 3、echo 5、audio doctor 6、set-input 5、strike 3、camera-reset 4、cast audio 3） | 改进 `mac audio-guard`/`system audio-doctor`，新增诊断修复层 | P0 |
| 13 | `mac display-watch` / `mac edid` / `mac display-trace` | 显示诊断 | ≈26（watch 6、edid 3、trace 4、probe 4、all-modes 3、轮询 5） | 改进 `mac display-check`（已内嵌模式枚举） | P1 |
| 14 | `repo audit` / `repo redact` / `repo ship` | 公开仓安全 | ≈8（audit 2+leak 2+ship 2+manifest-verify 3 中安全部分） | 包装 `scripts/zero-leak-audit.sh` + `internal/cli/redact` | P0（安全底线） |
| 15 | `recipe list/show/run` + `docs search` | 知识/配方入口 | ≈40（recipe 4+4、docs search 5、survey 22、device brief 2、入口发现性投诉贯穿全部分片） | 新增 `recipe`/`docs`；增强 `skill export` | P1 |
| 16 | `mac window list/detach` | 窗口管理 | ≈21（window 10、cast-window 5、cast windows 6） | 新增 `mac window`；与 Top 2 `obs bind-source` 联动 | P1 |
| 17 | `qa ci`（多仓 PR/CI 看板与等待）+ `dev worktrees/search` | 多仓编排 | ≈50（prs 8+4+6、ci watch 15+5、ci-status 4、sweep 3、worktrees 27、search 39） | 新增 `qa ci`；`dev` 组建议独立工具承载 | P1 |
| 18 | `qa browser`（Ego 实例生命周期 + web-proof） | 浏览器 QA | ≈22（web-proof 6+4、browser start 4、ego 踩坑 2、qa visual 3、gaming verify 3） | 新增 `qa browser`；对接 `ego-qa --worker` 启动器 | P1 |
| 19 | `wireless pair/connect/reconcile/watch/tailcat` | 无线补全 | ≈30（pair 2、reconcile 5、watch 3、status logs 4、ssh cmd 7、tailcat 4、probe 3） | 改进现有 `wireless` 组 | P1 |
| 20 | `system logs/boot-forensics/resources/diag-bins` | 系统取证 | ≈25（logs 7、boot 3、resources 3+4、diag-bins 2、probe 6+3） | 改进 `system`/`doctor`/`offline probe` | P2 |
| 21 | `cast stream` 守护 + `cast camera --sample` + `cast vcam-shot` + `cast pdc-probe/web/keepalive` | 采集链路补全 | ≈35（stream 6+3+4、camera sample 2、vcam-shot 2、pdc-probe 5、web 4、daemon 4） | 合并 `cast spatial-shot --mode stream`；改进 `cast camera` | P1 |
| 22 | `host service`（LaunchAgent 通用管理）+ `inventory` | 主机服务拓扑 | ≈17（service 4、inventory 7、qa services 3、companion-update 3） | 新增 `host` 组；重构 mac/wireless 现有 install 复用 | P2 |
| 23 | `meet`（飞书会议适配器，可选） | 会议编排 | ≈38（join 12、meeting status 7、create 6、start 2、launch 2、RTC 7、chat-evidence 4、doc 3） | 新增可选 `meet`/`lark` 组，shell 到本机 `olk`，不进默认 MCP | P2（宿主域） |
| 24 | `setup tools` / `self install` | 环境与自安装 | ≈8（setup 1、self install 2、toolchain 见 #5） | 新增 `setup`；Makefile 补 `install` | P2 |
| 25 | `win probe/terminal-check`（Windows 同伴机） | 跨机验收 | ≈8（win probe 8） | 新增可选 `win` 组，经既有 SSH 别名 | P2 |

> 排序说明：Top 15 中 #1/#2/#3/#10 是被重复次数最高、且是其余命令底座的「状态与控制面」；#4/#5/#14 是公开仓库与多应用交付的安全/质量闸门；#6/#7/#8/#12 直接对应本项目最高频的「投屏—会议—音频—真机验收」主线；#9/#11/#15 解决证据生产与入口发现的元摩擦。#16 之后为第二批，第 4 节给完整规格。

---

## 2. Top 15 详细提案

### Top 1 — `spacepro device status` / `spacepro device target`：跨通道统一设备上下文

**命令签名**

```bash
spacepro device status [-s <serial|host:port>] [--watch <interval>] [--count N]
  [--probe-ports 5555,2222,3342,13342,15555,12222] [--check-tcc] [--json|--ndjson]
spacepro device target [--use auto|usb|wifi|bridge|lan] [--remember] [--json]
```

**痛点（出现 ≈55 次）**：同一台 B3110/Swan 头显在记录中同时存在三个 ADB 目标——USB 序列号、tailcat 桥回环 `127.0.0.1:15555`、局域网 `<LAN_IP>:5555`；代理在 16 次 `ioreg` 精简查询、7 轮 `adb devices -l`、5 次五信号巡检、6 次 device receipt、4 次双传输对照中反复拼 `adb devices`+`ioreg`+`nc`+`launchctl`+旧 JSON。典型故障：USB 拔出后硬编码 `-s <SERIAL>` 全部 `device not found`；`adb` 报 `Multiple online ADB devices` 后要读 Go 源码才知道有 `--device`；macOS 本地网络 TCC 让 `nc/ping` 假阴性 `No route to host` 而 PICO Connect/Chrome 实际可达；头显休眠时桥端口在听但 ADB 不应答，「进程活着」被误判为「链路正常」。

**行为与输出**：只读 `safe`，默认进 MCP 只读集。一次聚合所有通道为一个信封：

```json
{
  "ok": true,
  "data": {
    "device": {"model": "B3110", "codename": "swan", "android": "16", "serial": "<SERIAL_MASKED>", "vendor_id": "0x2d40", "product_id": "0x00c5"},
    "channels": [
      {"transport": "usb", "present": true, "adb_state": "device", "usb_link_gbps": 10.0, "interfaces": ["CSP/FF:FF", "MTP", "ADB/FF:42:01"], "latency_ms": 0.4},
      {"transport": "bridge", "endpoint": "127.0.0.1:15555", "listening": true, "adb_responded": true, "via": "tailcat"},
      {"transport": "lan-adb", "endpoint": "<LAN_IP>:5555", "reachable": false, "tcc_blocked": true}
    ],
    "port": {"usb_c": "Port-USB-C@4", "dp_lanes": 4, "hpd_asserted": true, "pd_sop_vid": "0x05c6"},
    "wear": {"wakefulness": "Awake", "proximity_positive": true, "screen_state": "ON"},
    "lan_probe": {"<LAN_IP>": {"3342": "open", "2222": "open", "5555": "filtered"}},
    "local_network_privacy": {"subject": "terminal", "has_usage_description": true, "lan_blocked": false},
    "companions": {"pico_connect": {"running": true, "pid": 51874, "link_band": "5GHz"}, "pdc": {"version": "1.5.1", "running": false}},
    "recommended_channel": "usb",
    "blockers": [],
    "next_actions": [{"code": "REPLUG_CABLE", "manual": true, "instruction": "重插 Mac 与计算盒之间的 USB-C 线以恢复 10Gbps 与 ADB 接口"}]
  }
}
```

- 人类模式：一张通道表（USB/桥/LAN/SSH/Cast 各一行 ✓/✗ + 延迟）+ 一行结论（`DEVICE READY via usb · 3 channels` 或 `ALL CHANNELS DOWN — wake headset / replug`）。
- 退出码：0 至少一条受控通道就绪；3 全部离线（信封仍输出已采集的主机侧证据）；4 存在需人工授权项（如 TCC）时不改变主结论，仅在 `blockers` 标注。
- `--watch`/`--ndjson`：每轮一个快照事件，仅变化时输出 `change` 事件（热插拔/链路降速/通道恢复），内置 Go 超时，不依赖 `timeout`。
- `device target --remember`：把选择写入 `~/.config/spacepro/target.json`（0600），后续所有命令的 `-s` 解析默认读取；`auto` 对同一 `device_id` 的多传输确定性优先 USB、其次 bridge、最后 LAN；与现有 `internal/adb.ResolveClient` 合并而非另写解析。

**实现要点**：复用 `internal/adb`（设备枚举/属性）、`internal/wireless`（Wi-Fi/MLO 探测 `cmd wifi status`、`ip addr`）、`internal/mac`（CoreGraphics/显示枚举）；新增 `internal/device/topology.go` 做通道编排：
- USB 树：`ioreg -r -c IOUSBHostDevice -n "Space Pro" -w0 -l`（解析 `UsbLinkSpeed`/`idVendor`/接口类）与 `AppleHPMInterfaceType10` 端口块（DP pin/lane/HPD），用 Go 解析而非内联 python；
- 端口探活：Go `net.DialTimeout("tcp", addr, 2s)`，对 localhost 健康检查使用禁用代理的 `http.Transport`（记录中环境代理会劫持 127.0.0.1）；
- 佩戴/电源：`adb shell dumpsys power` 解析 `mWakefulness`/`mProximityPositive`（`tr -d '\r'`）；
- TCC 推断：`codesign -dvv` + `Info.plist` 的 `NSLocalNetworkUsageDescription` + 统一日志 `log show --predicate 'subsystem=="com.apple.networkextension"'`（用 `/usr/bin/log` 全路径避免 zsh 内建冲突）；
- mDNS：内置 `dns-sd -B` 浏览加 context 超时（替代 `timeout 2 dns-sd`）。

**与现有命令关系**：**新增** `device` 组作为顶层只读聚合入口；`doctor` 与 `wireless status` 的探测层下沉为可复用包，`doctor --json` 增加 `device` 段并在文档中改为「`device status` 是日常快检，`doctor` 是全量体检」。不替换 `wireless doctor`（它诊断 tailcat/LaunchAgent/SSH 配置栈）。

---

### Top 2 — `spacepro obs`：OBS 一等控制面（内置 obs-websocket v5）

**命令签名**

```bash
spacepro obs doctor [--windows] [--logs N] [--crash-reports] [--json]
spacepro obs status [--json]
spacepro obs scenes [--json]
spacepro obs control [--scene <name>] [--stats] [--mute <src>...] [--unmute <src>...]
  [--set-input <src>=<setting-json>] [--refresh-window-items] [--crop <src> WxH+X+Y] [--json]
spacepro obs vcam <on|off|status|doctor> [--repair] [--confirm] [--json]
spacepro obs screenshot [--source <name>|--vcam] [--out <path>] [--check-motion] [--json]
spacepro obs verify-motion [--source <name>|--vcam] [--interval 1.5s] [--frames 2] [--json]
spacepro obs provision --profile <name> --collection <name> --canvas 1920x1080 --fps 60
  --scenes <list> [--bind-chrome-url <url>] [--mic-source <name>] [--launch] [--virtual-cam]
  [--dry-run] [--confirm] [--json]
spacepro obs up --collection <c> --profile <p> --scene <s> --source-url <url> [--vcam] [--shot <p>] [--confirm] [--json]
spacepro obs logs [-n N] [--grep <regex>] [--follow] [--json|--ndjson]
spacepro obs bind-source --collection <c> --source <name> --cg-window <id> --app <bundle-id> [--json]
```

**痛点（出现 ≈55 次）**：约 2KB 的 obs-websocket v5 客户端（读 `plugin_config/obs-websocket/config.json` 密码、WebSocket 握手、`SHA256(salt+password)` 再 `SHA256(challenge+secret)` 双挑战鉴权、掩码帧、requestId 匹配）在 41 分钟内被内联重写 11 次、跨分片 5 次以上；`StartVirtualCam` 首次返回 `result:true` 但 `outputActive:false` 需重试；窗口采集绑定运行时 CGWindowID 硬编码后报 `Invalid target window ID: 0`，需先 `GetInputPropertiesListPropertyItems` 刷新 `SCShareableContent`；OBS 虚拟摄像头扩展 33.0.1/33.0.3 签名冲突（`-67050`/错误码 8）排查五六轮；手写 31KB 场景 JSON 猜 UUID/中文场景名/变换字段；`SetVideoSettings` 在 OBS 33.0.3 触发 Qt 断言崩溃（swarm 规则禁用该调用）；冻结画面靠两张截图 md5 + 肉眼 Read。

**行为与输出**：
- 所有 WS 调用内置连接复用、8s 超时、OBS 错误码翻译为 `error.code`（如 `OBS_WS_AUTH_FAILED`、`OBS_SOURCE_WINDOW_INVALID`）；密码只从 config 或 `OBS_WS_PASSWORD` 读取，**绝不回显**，日志中脱敏。
- `obs status` 信封：`{obs_pid, started_at, version, collection, profile, ws:{port,auth:"ok"}, current_scene, scenes:[...], virtual_cam:{active, extension_state}, sources:[{name,type,active,media_state,fps}], latest_log}`。
- `obs vcam doctor`：聚合 `systemextensionsctl list`（扩展版本/state：`activated enabled` / `activated waiting for user` / `terminated waiting to uninstall on reboot`）、`codesign --verify` 与 designated requirement、`SPCameraDataType`/AVFoundation 设备枚举、sysextd 近期错误、OBS 日志 `OSSystemExtensionErrorCode`；`verdict ∈ ok|skew|rejected|reboot-required|needs-user-toggle`；`--repair --confirm` 只做「退出 OBS→带 `--startvirtualcam` 重启→WS 轮询 outputActive→复检」，不 sudo、不改系统设置；`reboot-required` 明确输出需用户重启，不假装修复。
- `obs verify-motion`：连抓 N 帧落临时目录（默认自动清理），Go 原生解码算 `hashA/hashB`、字节数、平均像素差比例、黑帧比例，并合并 `GetStats` 的 `renderSkippedFrames/outputSkippedFrames/activeFps`；静止/黑帧退出码 1 且 `data.moving=false`。
- `obs provision`：默认只写**新** collection/profile（内置 1080p60 `apple_h264`、码率模板与 5 个标准场景：网页投屏/FLV 直连/scrcpy/隐私遮罩/会议窗口），写前备份、幂等可重跑；**绝不修改用户既有 collection**（记录中 `HomeStudio_Recording` 受保护）；窗口源用 `obs bind-source` 经 WS 刷新窗口项后绑定，不硬编码 CGID。
- 写操作（control 切场景/静音、vcam on、provision、up、bind）标 `modify`/`high_risk`（provision 写配置与启动 OBS 需 `--confirm`），MCP 仅 `--allow-write` 暴露；`doctor/status/scenes/screenshot/verify-motion/logs` 为 `safe` 进只读集（screenshot 写文件但不改状态，归 safe）。

**实现要点**：新增 `internal/obs/`（`ws.go` 纯 Go WebSocket + v5 鉴权、`client.go` 方法集、`scene.go` 场景 JSON 幂等补丁、`vcam.go` 系统扩展取证、`motion.go` 图像 QC）；主机侧系统命令：`systemextensionsctl list`、`codesign -dv/--verify/-dr`、`system_profiler SPCameraDataType -json`、`/usr/bin/log show --predicate 'process=="sysextd"'`、`ls -t ~/Library/Application Support/obs-studio/logs/*.txt`；截图 QC 用 Go `image/png`/`image/jpeg` 解码，必要时调 `ffmpeg` 抽帧。

**与现有命令关系**：**新增** `obs` 顶级组承载控制面；现有 `cast obs-doctor`（`.sentinel` 锁、本地网络权限、33.0.3 崩溃护栏、PDC↔PICO Connect 冲突）的检查逻辑迁入 `obs doctor` 并扩展窗口/日志/VCam 段，`cast obs-doctor` 保留为隐藏别名调用同一 handler（**合并**）。`cast obs-setup`/`cast obs up` 类提案不再单设，统一到本组与 Top 6 编排。

---

### Top 3 — `spacepro app deploy`：声明式多应用清单、哈希台账与配对启动

**命令签名**

```bash
spacepro app deploy [--manifest <apps.toml|apps.json>] [--profile demo|all|ecosystem]
  [--app <name>]... [-s <serial|host:port>] [--grant-permissions] [--pair] [--launch] [--reset]
  [--wait-pid 20s] [--ledger <install.jsonl>] [--receipt <device-verification.json>]
  [--dry-run] [--confirm] [--json|--ndjson]
```

**痛点（出现 ≈70 次，全语料最高频之一）**：QA 战役中 7~8 个应用（OpenLark/Persona/Buffin/HoloVoice/GazeDrop/NetSight/Neon-Coaster）的 APK 分散在 5+ 仓库、五种输出路径与命名（`app-debug.apk`、`spacepro-debug.apk`、`app-release.apk`、内容哈希名、QA 并装变体）；`qa install` 一个序列 `times_seen=24`、另一个安装台账序列 `times_seen=35`；每包要手工算本地 SHA、`pm path` 取设备 base.apk、`sha256sum` 读回、断言双端一致、追加 35 行 `install.jsonl`（含 `prior_sha256` 链）；`install -g` 失败要回退不带 `-g`；子代理边修边重建导致候选哈希 15 分钟内两轮过期；配对入口不统一（`persona-hub pair --android`、`buffin` 仓库 `spacepro-auto-pair.mjs`、其余靠 reverse+自动发现）；每轮采集前要 `KEYCODE_WAKEUP`（记录中近千次）+ force-stop 重置。

**行为与输出**：
- 内置舰队注册表（可用 `~/.config/spacepro/apps.toml` 覆盖）：每项 `{name, package, repo, apk_glob, variant, module, pair_hook, launch_activity, ports[]}`；manifest 可显式给 `path`/`expect_sha256`。
- 逐包阶段事件走 NDJSON：`{ts, app, stage:"hash|badging|elf16k|install|readback|pair|launch", ok, detail}`；末行信封：

```json
{"ok": true, "data": {"device": {"serial": "<SERIAL_MASKED>", "transport": "bridge"},
 "apps": [{"name":"NetSight","package":"dev.netsight.mr","apk_path":".../app-release.apk","sha256":"<H>","version_code":12,
   "signed":true,"elf16k_aligned":true,"install":"success","grant_fallback":false,
   "device_sha256":"<H>","bytes_match":true,"pair":{"hook":"adb-reverse","ok":true},
   "launched":true,"pid":12345,"foreground_activity":"...MainActivity"}],
 "summary": {"installed":7,"failed":0,"hash_matched":7}, "ledger": "<path>/install.jsonl"}}
```

- 台账：以 `umask 077` 追加 JSONL，字段 `{package, sha256, prior_sha256, installed_at(本地ISO), install_succeeded, device_bytes_match, transport}`；重复部署同哈希幂等跳过安装但仍校验设备读回；`--receipt` 汇总生成设备验证 JSON（应用+图片元数据可选）。
- 失败分类码：`INSTALL_SIGNATURE_CONFLICT`/`INSTALL_DOWNGRADE`/`INSTALL_INSUFFICIENT_STORAGE`/`DEVICE_HASH_MISMATCH`/`PAIR_WAITING_APP`；哈希不符退出 4? 不——哈希/契约不一致用退出 1 + `error.code`，设备离线用 3，需确认用 4。
- `--dry-run` 打印将执行的 `adb install`/pair/launch 序列与预检结果，不写台账。

**实现要点**：复用 `internal/offline` 的 16KB ELF 预检与安装逻辑、`internal/system` 的 `verify-apk` 双端哈希、`internal/adb` 设备解析；新增 `internal/deploy/`（manifest 注册表、ledger、pair hooks 注册表）；adb 调用：`getprop ro.product.model` 机型守卫（可 `--allow-model`）、`sha256sum` 设备端读回、`pm path`、`install -r -g`（失败回退 `install -r`）、`input keyevent KEYCODE_WAKEUP`、`am force-stop`、`monkey -p <pkg> 1` 或 `am start`、`pidof` 轮询；pair hook 以子进程调用各仓脚本/hub CLI（超时+脱敏输出），并先确保 `adb reverse` 端口表（与 Top 19 reconcile 共用画像）。

**与现有命令关系**：**新增** `app deploy` 编排层；`offline sideload` 保持「通用 APK/目录 + 16KB 预检」的无清单原语，`app deploy` 在其之上加注册表/台账/配对；`system verify-apk` 成为 `app deploy` 读回阶段调用的库函数（后续补签名，见 Top 4）。MCP：`app deploy` 为写工具进 `--allow-write`，NDJSON 阶段在 MCP 下收敛为最终信封。

---

### Top 4 — `spacepro apk audit` / `apk freeze` / `apk compare`：APK 交付核验与确定性归档

**命令签名**

```bash
spacepro apk audit <apk-or-zip...> [--expect-package <pkg>] [--expect-sha256 <h>]
  [--device <serial>] [--match-installed] [--check-signer] [--out verified-apks.json] [--json]
spacepro apk freeze --project <dir> --artifact <apk> --name <Name> --package <pkg>
  [--test-artifact <apk>] [--assets-prefix assets/<x> --assets-from <dir>] [--out <dir>] [--json]
spacepro apk compare <a.apk> <b.apk> [--prefix assets/spatial-web] [--prefix lib] [--json]
```

**痛点（出现 ≈32 次）**：现有 `system verify-apk` 只比对本地与设备 base.apk 的 SHA-256，明确输出 `APK signatures: Unchecked`；QA 战役中每包都要手工 `aapt2 dump badging`（包名/versionCode/launchable）、`apksigner verify --print-certs`（签名证书摘要与历史 zip 连续性比对 `prior-signers.json`）、`zipalign -c -P 16 4`、检查 `.so` 的 `PT_LOAD p_align=0x4000`、ZipFile 校验、包内 `assets/spatial-web` 与源码 dist 逐字节一致（Buffin 协议 7/32 两包整体哈希不同但 11 个网页文件+2 个 so 必须相同）；交付 zip 要 ZIP_STORED+固定时间戳+`packages.json`+`SHA256SUMS`+原子落盘；硬编码 build-tools 35.0.0 与 mise JDK21，apksigner 在 JDK25 刷 JNA restricted 警告。

**行为与输出**：
- `apk audit` 每包输出 `{file,bytes,sha256,package,versionName,versionCode,minSdk,label,launcherActivity,abis,signer:{schemeV2/V3,certSha256,dn},zipalign16k,elfPageAlign,archiveIntegrity,installedOnDevice:{package,versionCode,sha256,match}}`；对 zip 输出条目级哈希与 `packages.json` 对账；任一不符退出 4（用既有 `ExitConflict`? 不——核验失败属校验类，用退出 2 或 1；建议新增 `error.code=APK_AUDIT_FAILED`，退出码 1）。
- `apk freeze`：哈希校验→zip `testzip`→必需资产断言→16KB/签名→复制为 `<Name>-<sha12>.apk` 内容寻址名→旧规范名硬链接轮转→同目录临时文件+fsync+chmod 0600+原子 replace→写清单 JSON；`--install` 衔接 Top 3。
- `apk compare`：按 zip 前缀逐文件哈希，列出前 4 个差异文件；一致退出 0，不一致退出 4（冲突语义可复用 5? 用 1 + code `APK_CONTENT_MISMATCH`）。
- 工具链路径由 Top 5 `toolchain resolve` 统一提供，不再硬编码。

**实现要点**：Go 标准库 `archive/zip`、`crypto/sha256`；调用 `aapt2 dump badging`、`apksigner verify --verbose --print-certs`（自动选 JDK21 并注入 `JAVA_TOOL_OPTIONS=--enable-native-access=ALL-UNNAMED` 抑制警告）、`zipalign -c -P 16`；ELF 对齐用 Go `debug/elf` 读 `PT_LOAD.Align`（0x4000）；签名证书摘要可解析 apksigner 输出或用 Go 解析 APK Signing Block（v2/v3）。

**与现有命令关系**：**新增** `apk` 命令族（也可挂在 `app audit` 下）；`system verify-apk` 增强为调用同一核验库并新增 `--check-signer`（**改进**）；`system preflight` 的发布物料门（图标/海报/16KB/ABI）保持面向商店门槛，`apk audit` 面向每轮构建/交付。

---

### Top 5 — `spacepro app build` 与 `spacepro toolchain resolve`：可复现构建与工具链发现

**命令签名**

```bash
spacepro toolchain resolve [--json] [--export]
spacepro app build --project <repo-or-dir> [--target android|go|spacepro-cli|daemon]
  [--module :app|:spacepro] [--variant debug|release] [--tasks test,lint,assemble]
  [--rerun] [--jdk 21] [--offline] [--jobs 1] [--nice 12] [--lint strict|off]
  [--log-dir ~/.cache/spacepro/logs] [--audit] [--json|--ndjson]
```

**痛点（出现 ≈45 次）**：每份 worker brief 重复 `JAVA_HOME=.../mise/installs/java/temurin-21` 与 `ANDROID_HOME=~/Library/Android/sdk`（单 chunk JAVA_HOME 出现 5 次）；默认 `java` 落到 Temurin 25 或 macOS stub，Android Studio JBR 路径不存在，Homebrew openjdk glob 在 zsh 无匹配；build-tools 35/36/37 并存；20+ 并行代理时每个构建脚本自抄 `fcntl.flock('/private/tmp/...lock')` + `nice -n 12` + `--max-workers=1`；长构建走外部 session 再手工轮询日志；Go CLI 自身要 `GOFLAGS=-p=3 nice -n 14 make build-spacepro` 后手工备份旧二进制、建 `~/.local/bin` 符号链接、冒烟；`command -v pico-cli` 在非交互 shell 失败（mise shim 不在 PATH），且 `/usr/bin/pico` 是同名文本编辑器撞名。

**行为与输出**：
- `toolchain resolve` 输出 `{adb:{path,version}, android_sdk:{roots,platforms,build_tools}, jdk:{home,version,source}, gradle:{wrapper_version}, scrcpy,ffmpeg,ffprobe,cwebp,magick,inkscape,tailcat,pico_cli:{path,version,resolved_via},ego_qa,node,python}` 与可 `eval` 的 export 行；发现顺序：环境变量 → PATH → mise shims/installs → Homebrew → 标准目录 → 各 QA 日期目录的 `tooling/node_modules/.bin`（仅作为最后兜底并标注）。
- `app build`：自动注入解析出的环境；按工程取锁 `~/.cache/spacepro/locks/build-<hash>.lock`（等待而非自造 `/private/tmp` 锁）；Android 先跑可选 `tools/spatial-lint --strict`，再执行 Gradle，日志落文件并在信封回传尾部路径；解析 JUnit XML/JSON 报告给 `tests:{total,passed,failed,skipped}`、lint 错误/基线警告、APK 产物 `{variant,path,bytes,sha256,package}`；Go 目标固化 `CGO_ENABLED=0 -trimpath -ldflags="-s -w [-X main.version=...]"`；`--audit` 构建后直接调 Top 4。
- 同步执行到结束（Go 子进程 + 流式 NDJSON 阶段行），不再让调用方轮询；退出码：0 成功；1 构建失败（信封带 `log_path` 与失败摘要）；2 参数错误；3 工具链缺失（`error.code=TOOLCHAIN_MISSING` + 安装建议，可衔接 P2 `setup tools`）；4 lint 阻断；5 测试失败。
- `spacepro self install`（P2-24 的一部分）：`go build`→备份当前二进制（时间戳 0600）→原子替换→校正 `~/.local/bin/spacepro` 符号链接→检查 PATH→`version --json` 与三个只读冒烟→失败自动回滚；并给 Makefile 补 `install` 目标。

**实现要点**：`internal/toolchain/`（发现与版本探测，`--version` 带超时）、`internal/build/`（进程执行复用 `internal/cli/runner.go`、锁、日志、Gradle 报告解析）；不引入新依赖即可用 `os/exec` + `encoding/xml`。

**与现有命令关系**：**新增**；`doctor` 的工具链检查段改为调用 `toolchain resolve` 并在 JSON 中给 `fixCommand`（**改进**）；`gaming install` 的下载校验逻辑不受影响。

---

### Top 6 — `spacepro cast live`：一条命令交付「头显视野 → OBS 虚拟摄像头 → 会议」的可降级编排

**命令签名**

```bash
spacepro cast live --mode feishu|bilibili|record|review --topic <text>
  [--transport auto|usb|wifi|bridge|web] [--tier 4k30|1080p60|4k60] [--crop auto]
  [--meeting] [--open-join] [--obs-collection <name>] [--rtmp-url <url>]
  [--keepalive] [--max-duration <d>] [--dry-run] [--confirm] [--json|--ndjson]
```

**痛点（出现 ≈38 次，是整个语料的总装诉求）**：用户多次「想尽一切办法投出去/开会议」，代理每次手工串联 6+ 系统：`device status`（7 轮 ADB/ioreg）→ 截图估裁剪 → 选链路（spatial 2fps 直连 / 3342 网页 4K / USB FLV / scrcpy VST）→ `cast_initiative` 16 字段魔法载荷 → `adb forward 13342:3342` → OBS WS 建源/切场景/VCam → vcam 扩展签名排障 → `olk` 建会（5 分钟过期）→ 浏览器入会三层弹窗 → 音频静音防回声；两次冲刺都在「还差用户在头显/弹窗点一下」收尾；FLV 数分钟自动断、单播放器槽全局唯一（旧标签占槽返回 `code:-4 retry`）、唤醒与 OBS 连接有约 30s 时序竞争、USB 拔出 forward 被 UsbFfs 回收。

**行为与输出**：编排器按阶段调用 Top 1/7/2/12 与可选 Top 23，每阶段产出结构化状态，任一环失败按内置降级树切换并记录 `fallback`：

```
device status → capture-shot --suggest-crop
  → transport 选择：usb(forward 13342) / bridge(127.0.0.1:13342 via tailcat) / wifi(<LAN_IP>:3342) / web(touping 短码)
  → cast session（cast_initiative 模板 + cast_status 轮询 + cast_switch 切档）
  → cast measure（确认有动态帧，否则降级）
  → obs provision/up + obs vcam doctor + obs verify-motion
  → [--meeting] meet start（返回号/链接/过期时间，过期自动重建一次）
  → 输出 handoff：readiness、meeting、obs、headset_steps（必须戴头显完成的动作）、manual_actions、fallback、rtmp
```

信封示例（脱敏）：

```json
{"ok": true, "data": {"readiness": {"adb":"ready","castPath":"usb-flv","obs":"playing","vcam":"active","meeting":"waiting"},
 "cast": {"flv_url":"http://127.0.0.1:13342/test.flv?abr_pts=-800","tier":"4k30","measured_fps":29.9,"dropped":0},
 "obs": {"collection":"<name>","scene":"头显视野 · FLV 直连","vcam":true,"source_id":4},
 "meeting": {"number":"<MEETING_NO>","join_url":"https://.../j/<MEETING_NO>","expires_at":"..."},
 "headset_steps": ["戴上头显","在 PICO 互联/投屏页确认投屏请求","会议中共享 OBS Virtual Camera"],
 "manual_actions": [{"code":"OBS_CAM_EXTENSION","pane_url":"x-apple.systempreferences:...","instruction":"启用 OBS 虚拟摄像头扩展"}],
 "fallbacks": [{"from":"vcam","to":"OBS 投影器 + 飞书共享屏幕","reason":"extension waiting user"}],
 "keepalive": {"enabled":true,"restarts":0}}}
```

- 幂等：重复运行复用已存在的 forward/会话/OBS 源/会议（会议按 `--topic`+时间窗查找未过期会议）；`--dry-run` 输出完整阶段计划与阻断项，不做任何变更。
- `--keepalive`：后台/前台循环监测 FLV cursor 与 OBS media state，断流时按「重新 cast_initiative → 重启媒体源」恢复，间隔与退避内置；可 `--install-launchagent` 托管（复用 Top 22）。
- 退出码：0 全链路就绪（允许存在已显式列出的 `needs_human` 收尾动作）；3 设备/网络不可达且无降级路径；4 缺确认或人工授权；5 互斥（PDC↔PICO Connect、双 VPN、单 cast 槽被占且无法释放）；1 编排内断言失败。
- MCP：编排命令适合作为 Agent 主入口暴露为写工具（`--allow-write`），但默认 MCP 调用带 `--max-duration` 与阶段超时，长 keepalive 不进 MCP。

**实现要点**：新增 `internal/orchestrate/castlive.go`（阶段 DAG + 降级策略 + handoff 模板）；cast API 客户端固化已验证载荷模板（字段可覆盖）与业务码处理（`0` 成功、`-2 DEVICE_BUSY`、`-4 ALREADY_ERROR`→等待 ~1.5s 释放槽位重试）；forward 管理复用 `internal/wireless` 并严格区分 USB serial 与 `127.0.0.1:15555`，避免 UsbFfs 覆盖；会议阶段通过 `internal/meet` 适配器调 `olk`（见 P2-23），未安装 olk 时该阶段跳过并给手工建会指引。

**与现有命令关系**：**新增**编排层，是对 `cast flv-start`（只唤醒+forward+打印 OBS 配置）、`cast camera`、`cast spatial-shot`、`obs`（Top 2）、`device`（Top 1）的总装；不替代任何原语。

---

### Top 7 — `spacepro cast measure`：投屏链路的量化验收（帧率/卡顿/帧差/黑帧/OBS 统计）

**命令签名**

```bash
spacepro cast measure --target <flv-url|local.flv|receiver.mkv> [--transport usb|wifi|bridge|lan]
  [--window 90s] [--cadence] [--motion-diff] [--probe-obs] [--json]
spacepro cast vcam-shot [--device "OBS Virtual Camera"] [--fps 30] [--size 1920x1080]
  [--out <p.jpg>] [--freeze-check] [--json]
```

**痛点（出现 ≈28 次）**：「握手成功」不等于「有动态画面」——记录中多次 POST 200/业务码 0 但 GET `/test.flv` 404、0 视频包；scrcpy 录了 22/22、126/126 解码帧但画面变化 0/21、0/125（静止合成源）；FLV cadence 脚本（tag/H.264 SPS/PTS/关键帧/AAC）、OBS metrics（渲染跳帧 414/2701≈15.3%）、双帧 md5、AVFoundation 抓 VCam（`-frames:v 1` 需 `-update 1`、设备名偶发打开失败）全是 castquality 子代理现写的 7 个脚本 + 20+ JSON；用户主观「卡」需要区分 2fps spatial 上限、2.4GHz 抖动、死 MJPEG socket、OBS 跳帧、Chrome 权限五层。

**行为与输出**：`measure` 输出 `{handshake:{wake_http,biz_code,media_http,error_code}, video:{packets,keyframes,width,height,codec,fps_median,pts_interval_p99_ms,stalls:[{at,gap_ms}],bitrate_kbps}, motion:{decoded_frames,changed_frames,duplicate_ratio,black_ratio,mean_luma}, audio:{track_present,packets}, obs:{render_frames,render_dropped,encode_dropped,active_fps}}`；无视频包退出 2（契约/源问题），测量窗口内全静止退出 1 并给 `verdict: frozen`；`--probe-obs` 复用 Top 2 WS 只读统计（避开 SetVideoSettings 崩溃路径）。`vcam-shot` 自动枚举 AVFoundation 设备索引、正确语法抓帧、`--freeze-check` 连两帧输出 md5/像素差。

**实现要点**：Go 实现 FLV tag 解析（魔数 `FLV\x01`、tag header、H.264 AVCDecoderConfigurationRecord 取 SPS/分辨率、PTS 时间戳）；解码与帧差调 `ffmpeg`（`-f null` 全解码计数、`signalstats`/`framemd5` 或抽帧后 Go 图像算差）；VCam 抓帧 `ffmpeg -f avfoundation -framerate -video_size -i "<index>:<audio-index>" -frames:v 1 -update 1 out.jpg`；设备枚举 `ffmpeg -list_devices true -f avfoundation -i ""` 解析 stderr。

**与现有命令关系**：**改进+新增**：`cast flv-check` 保留「有无完整视频 tag」的快速检查，`cast sample-check` 保留本地片段 motion/audio 分析；`cast measure` 是面向实时链路的超集并把两者的解析逻辑收敛到 `internal/cast/measure.go`；`cast vcam-shot` 为新增（现有 `cast obs-doctor` 不抓 AVFoundation）。

---

### Top 8 — `spacepro qa capture`：声明式、可复现的真机场景采集

**命令签名**

```bash
spacepro qa capture <target> [--flow flow.yaml] [--scenes scenes.yaml]
  [-s <serial>] [--method pico|probe|screencap|auto] [--mode screenshot|record|both]
  [--duration 20s] [--resolution 2560x1440] [--fps 30] [--sheet-frames 12] [--tile 4x3]
  [--flip auto] [--out <dir>] [--review] [--json|--ndjson]
spacepro qa ui click --package <pkg> --text <词>... [--exact] [--json]
spacepro qa instrument --package <pkg> --component <Component> --apk <probe.apk>
  [--expect-sha256 <h>] [--receipt <r.json>] [--timeout 125s] [--uninstall-after] [--json]
spacepro qa webview-probe --package <pkg> --probe raf-rate|pulse|dom-state [--duration 8s]
  [--script <js>] [--emulate-reduced-motion] [--out <r.json>] [--json]
```

**痛点（出现 ≈48 次）**：QA worker 用 `pico-cli interact query/perform` 按中文节点名驱动（实际头显语言英文，要双语候选；匹配 0/多命中时旧脚本只打印 ambiguous 仍继续，导致截错界面/stale frame）；截图 297 次走 `pico-cli capture screenshot --spatial`；标准 `adb shell screenrecord` 对空间层报 `INVALID_LAYER_STACK`，真正可用的是 `com.pico.assistant` 的超长隐藏 App Function 启停录屏（22/24 次），录像靠 `ls -t /sdcard/DCIM/ScreenRecording/*.mp4` 猜最新再 pull/删；空间素材要 `hflip,vflip`；自写 instrumentation 探针 APK 迭代 12 版（手工 javac/d8/aapt2/zipalign/apksigner），`run-as cat` 回传要校验 PNG 魔数；CDP WebView 探针样板（pidof→`adb forward tcp:0 localabstract:webview_devtools_remote_<pid>`→`/json/list`→WS→evaluate→必清理）被 `cdp.mjs` 封装但每场景脚本手写；WAKEUP 近千次。

**行为与输出**：
- `flow.yaml` 步骤原语：`wake | launch <activity> | click-text [候选...] | wait-marker <text> | wait <ms> | instrument-probe <component> | pull-frame | cdp-script <js> | record-start/stop`；每步记录 `{step,ok,detail}`，节点歧义**直接失败**并列出候选（不静默跳过）。
- 产物目录标准布局 `shots/<scene>.png`、`recordings/<app>-raw.mp4`、`sheets/<app>-sheet.jpg`、`posters/`、`manifest.json`（每文件 path/width/height/sha256/method/ticket），原图 0600、目录 0700。
- 录屏自动走系统 App Function（封装 294 函数中已验证的启停名，失败回退 `screenrecord` 并记录 `INVALID_LAYER_STACK`），pull 最新录像后删除远端；ffprobe 校验分辨率/帧率/时长，自动翻转、抽帧 tile 审计表与首尾海报。
- `qa instrument` 归一化 instrumentation 回执（把全字符串字段转 number 并保留 raw），探针 APK 可由 `qa probe build` 用内置工具链构建（替代 12 版 build.sh）；`qa webview-probe` 内置 CDP 生命周期与 raf-rate/pulse/dom-state 探针库，结束必清理 forward。
- 退出码：0 全部场景采集成功；2 流程/匹配错误；3 设备离线；4 需确认（如安装探针包）；7 探针语义断言失败；8 探针超时。

**实现要点**：复用 `internal/xr` 的 interact/capture/App Function 封装与 `internal/adb`；新增 `internal/qa/`（flow 引擎、manifest、recording、probe、cdp）；CDP 用 Go WebSocket 客户端（可复用 Top 2 的 WS 框架）；图像/视频调 ffmpeg/ffprobe；探针构建调 Top 5 工具链。

**与现有命令关系**：**新增** `qa` 组作为采集编排层；`xr capture-shot`/`capture-video`/`interact`/`app-function run` 是其底层单步原语（**复用不重复**）；`xr soak-test` 的 PID/meminfo/logcat 轮询可被 flow 的 `wait`/断言引用。MCP：`qa capture` 为长时写/设备操作，暴露为写工具但要求 `--max-duration`；`qa ui click` 归 modify。

---

### Top 9 — `spacepro qa gallery` 与 `spacepro docs check-links`：声明式证据画册与报告流水线

**命令签名**

```bash
spacepro qa gallery build --manifest <media-choices.json|gallery.yaml> --out <review.html>
  [--workdir <dir>] [--embed-media] [--thumb-width 180] [--normalize] [--verify]
  [--check-links] [--offline-allow <package>] [--json|--ndjson]
spacepro qa gallery verify <html> [--json]
spacepro docs check-links <md-or-dir...> [--root <base>] [--check-images] [--check-anchors] [--json]
spacepro docs report-update <report.md> --anchor <标题|原句> (--insert-file <f>|--text <s>)
  [--position before|after|replace] [--expect 1] [--check-links] [--json]
```

**痛点（出现 ≈52 次）**：每个交付日重写 review-gallery.py/compose-evidence.py/finish-media.py/build_gallery.py/verify-gallery.cjs；每加一张图/一句事实就要用内联 python `s.replace(长锚点,...)` 打补丁（单 chunk 12 次补丁-重跑、15 次 read_text/32 次 write_text、出现 `s.replace('同句','同句')` no-op）；图片归一在 sips（`-Z` 档位凭感觉 750/850/880/1120）/cwebp（<1.8MB 硬约束靠反复试质量）/PIL（系统 python 无 PIL）/ImageMagick（未装）间反复失败；联系表靠临时 Swift comparison 二进制（编译参数踩坑）；HTML 相册要键盘导航/灯箱/ARIA，校验靠 Node VM 手写 DOM stub；Markdown 链接形态多样（`<路径>`、中文空格、URL 编码、`:行号` 锚点），检查器每次重写；报告数字在多个 JSON 间手工回填导致口径漂移。

**行为与输出**：
- `gallery build` 一条流水线：读 manifest（apps/shots/comparisons/films/facts）→ 校验引用存在（缺失时在 asset-root 做 basename/嵌套/中英文模糊匹配给 candidates，`--resolve-missing` 自动改写）→ 图像归一（Go 原生缩放/WebP 可选 cwebp，按目标字节二分质量）→ 联系表（Go draw 带文件名标签，不依赖 Swift/PIL/magick）→ 单文件 HTML（图片/视频 base64 内嵌、无障碍模板：Arrow/Home/End、aria-pressed、dialog 焦点归还、reduced-motion）→ 结构自检（应用数/图片数/对照数/键盘导航/灯箱）→ 链接与内嵌媒体哈希校验 → 信封 `{html,bytes,sha256,applications,images,comparisons,links:{checked,broken},checks:[{name,ok}],normalized:[...]}`；阶段事件 NDJSON，任一断言失败退出 1 并指出阶段与期望/实际。
- `docs check-links`：递归扫 Markdown 链接/图片，兼容 `<...>`、空格、编码、`file:line` 锚点（校验行号 ≤ 行数）、HTML data-URI 媒体与磁盘文件哈希；输出 `{files_checked,links_checked,broken:[{file,line,target,reason}],missing_images,anchors_missing}`，坏链退出 4。
- `docs report-update`：锚点 0/多命中时非零退出并给最接近候选；替换带命中计数断言，杜绝静默 no-op；可选写后自动 check-links。

**实现要点**：纯 Go `html/template` + `image` + `image/jpeg`/`golang.org/x/image/webp`（或调 cwebp/sips/ffmpeg 兜底并探测）；Markdown 链接解析用正则+`net/url`；HTML 自检可在有 Ego 时调 Top 18 做真实浏览器断言，否则内置轻量结构断言。

**与现有命令关系**：**新增** `qa gallery`/`docs` 组；与 `system support-bundle`（脱敏 zip）互补——gallery 是对外展示证据，bundle 是对内诊断包；`skill export` 可引用 gallery 产物规范。

---

### Top 10 — `spacepro qa index`：QA 战役的单一索引、状态与运行账本

**命令签名**

```bash
spacepro qa init --date <YYYY-MM-DD> [--root ~/Downloads] [--json]
spacepro qa index [--root <qa-dir>] [--rebuild] [--find <pattern>] [--kind apk|receipt|shot|doc|log|script|hardware]
  [--tag <t>] [--health] [--json]
spacepro qa status [--dir <qa-dir>] [--ui-dir <ui-dir>] [--watch <interval>] [--json|--ndjson]
spacepro qa runs list [--project <p>] [--roots <dir...>] [--since <iso>] [--json]
spacepro qa runs show <run-id|dir> [--json]
spacepro qa evidence add <file> --qa-dir <d> --kind <k> [--name <n>] [--ledger evidence-ledger.json] [--json]
spacepro qa evidence verify <ledger> [--json]
spacepro qa triage --report <jest|vitest.json> --repo <worktree> [--rerun-failed]
  [--umask-matrix 0o077,0o022] [--workers 1] [--out <r.json>] [--json]
```

**痛点（出现 ≈75 次，频次最高的元摩擦）**：单个 QA 战役目录有 200~600 个文件、55 种 PNG 命名、随机后缀临时目录（`pico-xr-verification.7vct2KwQw8` 在 35~46 个 CALL workdir 中重复）、`final-<hash>`/`release-<hash>`/`<topic>-<hash>` run 目录无 latest 指针；代理用 `ls -lt|head`、`rg --files|rg`、内联 python rglob 找文件 22+22 次；十几种 JSON 回执 schema 不同，每次先 `print(keys)`；3.3 万测试中唯一红灯根因是验证进程 `umask=0077` 把 `0o755` 掩码成 `0o700` 的环境假红，靠专门对照复跑才澄清；子代理进度靠解析 `transcript.jsonl` 尾部与 `manage_subagents list` 巨型截断 JSON。

**行为与输出**：
- `qa init` 创建稳定布局 `PICO-XR-QA-<date>/{shots,receipts,ledger,scripts,runs}` 与 `campaign.json`（应用/包名/PR/APK 映射），替代随机 TMP 目录。
- `qa index` 生成内容寻址缓存 `<root>/.spacepro-qa-index.json`：相对路径、类别、大小、mtime、sha256 前缀，并解析 `install.jsonl`/`verified-apks.json`/`evidence.json`/`SUMMARY.json` 提取包名/传输/验证状态；`--find` 直接返回绝对路径+元数据；`--health` 附磁盘剩余/load/内存压力/高 CPU 进程（复用 Top 20 resources）。
- `qa status` 一次输出本地+UTC 时间、ADB 传输、台账最新匹配、关键服务端口、最新 20 产物按应用/类型分组、磁盘/load；`--watch` 增量 NDJSON。
- `qa runs` 以 `tests-*.json`/`verify-full.log`/`ci-result.json`/`evidence.json` 为标记归一化 run，输出 project/branch/head/起止/状态/测试总数/失败文件/日志路径/相关进程存活。
- `qa evidence add/verify` 统一哈希台账与 0600/0700 权限；`qa triage` 解析测试报告、受控复跑失败用例（可设 umask 矩阵）、判定 `environment|product|flaky`。

**实现要点**：Go `filepath.WalkDir` + 缓存；JSON 多 schema 用宽松 map 提取已知字段；进程存活用 `os.FindProcess`/`ps`；资源采样用 `sysctl`/`vm_stat`/`memory_pressure`/`df`。

**与现有命令关系**：**新增** `qa` 组的台账层，是 Top 3/8/9/11/17 的共同数据底座；不替代 `system support-bundle`（打包导出）。

---

### Top 11 — `spacepro media`：媒体预检、拼版、打包与宣传片剪辑

**命令签名**

```bash
spacepro media preflight <file-or-dir...> [--recursive] [--font zh] [--json]
spacepro media contact-sheet <img...> --out <sheet.jpg> [--tile 3x1] [--cell 200]
  [--require 2560x1440,1024x1024] [--json]
spacepro media package <app|master> --clips <glob|dir> --out <dir>
  [--webp-max-bytes 1800000] [--sheet-frames 12] [--tile 4x3] [--poster-at 2.5]
  [--fps 30] [--resolution 1920x1080] [--scrub] [--qc] [--json]
spacepro media reel build --plan shots.json --out <final.mp4> [--card-w 1280] [--card-h 82]
  [--font "Heiti SC"] [--qa-sheet] [--job] [--json]
spacepro media sheet|webp|concat ...（单步子命令）
```

**痛点（出现 ≈30 次）**：素材预检时损坏 mp4（`moov atom not found`）让 `check_output` 抛 traceback 中断整轮；ffmpeg 滤镜/编码器能力与中文字体（PingFang 在 AssetsV2、fc-list 被淹没）要手工 grep；contact sheet 因无 PIL/magick 两次失败连锁 `view_image unable to locate image`；每应用 showcase 包（MP4 + <1.8MB WebP + 海报 + 审计表）参数漂移；49.8s 七应用总集要统一分辨率/帧率才能 concat；标题卡 SVG→ffmpeg 流水线是一次性 `build_reel.py`。

**行为与输出**：`preflight` 逐文件 `ffprobe`（损坏分类 `truncated_moov` 等，单坏不中断）+ ffmpeg 能力核查 + 中文字体解析；`contact-sheet` 纯 Go 拼版并校验输入规格；`package` 完成归一化/方向校正/抽帧 tile/海报/按目标字节二分 WebP/concat/可选脱敏扫描与黑帧冻结 QC（复用 Top 7 逻辑），输出 manifest；`reel build` 读 shots 计划（src/start/duration/title/subtitle），先 preflight fail-fast 指明 shot 序号，自动标题卡、统一编码、concat、QA 联系表与 manifest；`--job` 返回 job id 配合 `job status`。

**实现要点**：Go 图像库拼版；ffmpeg/ffprobe 子进程（复用 runner 与超时）；WebP 编码优先 `cwebp`（探测）否则 ffmpeg libwebp；字体用 `fc-match`/固定候选路径探测。

**与现有命令关系**：**新增** `media` 组做后处理；采集侧仍归 `xr capture-video`/`qa capture`/`cast measure`；`cast sample-check` 的 QC 算法共享。

---

### Top 12 — `spacepro mac mic-doctor`：麦克风抢占的「枚举—实测—溯源—修复—验证」一键闭环

**命令签名**

```bash
spacepro mac mic-doctor [--input <设备名|AudioDeviceID>] [--measure-seconds 0.6]
  [--trace-minutes 10] [--fix] [--json]
spacepro mac audio set-input --name <name> [--id <id>] [--verify] [--confirm] [--json]
spacepro mac audio status [--json]
spacepro mac audio-echo [--fix] [--meeting-tab <url-substr>] [--json]
spacepro mac audio-guard test-strike [--json] [--audio-guard logs [-n N]]
spacepro mac camera-reset [--app "Google Chrome"] [--dry-run] [--confirm] [--json]
```

**痛点（出现 ≈30 次，且业务严重性最高）**：同一麦克风故障 26 分钟内用户三次报障（03:19/03:24/03:45）；根因是 PICO Connect `settings.json` 的 `audio.changeDefaultMic=true`，ps_server 在 USB 重连/用户关麦时刻把静音与默认输入切换作用到当时默认的 BOYA CastMic S60（统一日志实锤 `AudioObjectSetPropertyData`，usbaudiod 硬件静音，0.6s 采样 maxPeak=0）；每次诊断要重写近百行 Swift CoreAudio（首次还踩 `kAudioHardwarePropertyDefaultSystemInputDevice` 编译错误、macOS 27 `installTap` deprecated 警告）；`system_profiler SPAudioDataType` 缩进难解析、本机无 SwitchAudioSource；OBS 输入 mute 要手写 WS；回声跨 Mac CoreAudio/Chrome WebRTC/OBS monitoring/头显 AudioFlinger 四层；Chrome VideoCaptureService helper 驻留十几天不热插拔新相机，要辨认 PID 角色后 kill 才重新枚举 OBS Virtual Camera。

**行为与输出**：
- `mic-doctor` 只读输出 `{default_input,default_output,devices:[{id,name,kind,channels,mute,volume,running,sample_rate,hog}],live_capture:{sample_rate,frames,max_peak,rms,audible},pico_config:{change_default_mic,...},hijack_evidence:[{time,process,pid,selector,device_uid,mute}],obs_inputs:[{name,muted}],verdict,actions[]}`；`--fix --confirm` 执行：切默认输入到目标物理麦、解除静音、设音量、0.6s AVAudioEngine 实测峰值复验、（可选）确保 `audio-guard` 守护在位；before/after 都入信封。
- `audio status` 一次聚合 CoreAudio + pmset 音频断言占用 PID + OBS WS mute 状态 + ps_server 日志 `Silent`/抖动摘要。
- `audio-echo` 汇总四层回声风险与安全修复项（关 OBS monitoring、经浏览器桥静音会议麦、给切换默认输入步骤）；浏览器侧 RTC 静音走 Top 18 的 CDP/ego 桥，输出前后 `isAudCap/hasLocalTrack` 对比。
- `audio-guard test-strike`：对已安装守护模拟「静音目标麦」与「默认输入切到 PICO 虚拟麦」两种抢占，测量自愈时延并采集电平，输出 `{mute_recovered_ms,default_restored_ms,actions,capture}`。
- `camera-reset`：枚举各浏览器 `VideoCaptureService` utility 子进程（完整命令行辨认角色，只动 helper 不杀主进程），dry-run 列 PID/启动时间，`--confirm` 发 TERM 等自动 respawn，再用 AVFoundation 列相机与 CMIO 扩展状态；无新相机退出 4 并提示系统设置授权。

**实现要点**：新增 `internal/mac/audio.go` + 内嵌 Swift helper（编译到缓存目录，复用 `mac/audio_guard` 已有的 Swift 监听代码与 CoreAudio 属性地址）；`/usr/bin/log show --last ... --predicate '(process=="coreaudiod" OR process=="usbaudiod" OR process=="ps_server") AND eventMessage CONTAINS[c] "mute"'`；读 `~/Library/Application Support/PICO Connect TMP/settings.json`（只读，不改运行中配置）；OBS 状态复用 Top 2；头显侧 `adb shell dumpsys audio` 复用 `system audio-doctor`。

**与现有命令关系**：**改进+新增**：`mac audio-guard` 已解决「持久防抢占」（安装/审计/状态/卸载），本提案补「一次性诊断+实测+修复+打击测试」的医生层（`mic-doctor` 可作为 `audio-guard audit --fix --measure` 的独立命令形态）；`system audio-doctor` 管头显侧，`mac mic-doctor` 管 Mac 侧，`audio-echo` 做跨层编排；`mac camera-reset` 为新增。

---

### Top 13 — `spacepro mac display-watch` / `mac edid` / `mac display-trace`：显示模式、EDID 与三屏时间线

**命令签名**

```bash
spacepro mac display-check [--all-modes] [--group-by-size] [--io-tree] [--dock] [--save <path>] [--json]
spacepro mac display-watch [--interval 2s] [--count 24] [--duration <d>] [--changes-only]
  [--out <events.jsonl>] [--json|--ndjson]
spacepro mac edid [--service <name>] [--raw-out <edid.bin>] [--json]
spacepro mac display-trace [--window 60s] [--interval 1s] [--out-dir <dir>] [--markdown] [--json]
spacepro mac display-set --display <name|CGID> --mode <WxH@Hz> [--revert-after 45s] [--confirm] [--json]
```

**痛点（出现 ≈26 次）**：排查「Mac Studio HDMI→PICO 互联坞→头显只有 4K30、卡顿 1-2 秒」时，`system_profiler` 刷新率埋在 `1920 x 1080 @ 30.00Hz` 字符串且基础/full JSON 字段名不一致；不直接给「同像素尺寸全部刷新率」，代理手写 ObjC `CGDisplayCopyAllDisplayModes` 编译运行并轮询约 45 次；EDID 要手工读 384 字节、三校验块、解析 CTA/DisplayID（结论 HDMI 仅声明 4K25/30，1440p60/1080p120 可用）；ioreg 类名靠猜（`DCPAVServiceProxy`/`DCPDPTXRemotePort`/`AppleCLCD2`）且 `ioreg -a` 喂 plistlib 偶发失败；三屏故障中 Mac 枚举三块 3840×2160@90 PICO 虚拟屏而头显只订阅两路、授权一次「添加屏幕」请求第四块撞上限返回 -1，事件要跨 PICO 日志 390 条统计手工对齐；用户要求只读、切档对比需明确授权。

**行为与输出**：`display-check --all-modes` 输出 `displays:[{cg_id,name_redacted,kind:physical|pico_virtual,current:{pixels,logical,hz},modes_by_size:[{"pixels":"3840x2160","hz":[25,30]},...],connection:{type,io_nodes}}]` 与 `dock_assessment`（内置扩展坞端口映射：电脑→DP、主机→HDMI、掌机→全功能 USB-C，最高 4K90；对照当前连接给换口/换线建议）；`display-watch` 输出 NDJSON 快照/变更/热插拔事件并可写 0600 JSONL；`edid` 输出校验和、详细时序、CTA/DisplayID 模式与 `declared_max_4k_hz`；`display-trace` 对齐显示器枚举与 PICO Connect 日志的 subscribe/stop/add-virtual/error/编码区间，判定 `DISPLAY_CAP_REACHED` 或 `SUBSCRIPTION_SUBSET`，产出 JSONL+信封+可贴报告的 Markdown；`display-set` 是唯一写命令，默认 dry-run，`--confirm` 切换并可定时自动恢复（会黑一下主屏，需显式授权）。

**实现要点**：现有 `internal/mac/display_check.go` 已内嵌 `display_modes.js` 做 CoreGraphics 枚举与脱敏，扩展其模式分组与 watch；EDID 从 IORegistry 显示服务属性读取（Go 调 `ioreg -r -c <class> -a -x` 或内嵌 Swift）；PICO 日志解析复用 `system logs`（P1-20）的路径发现。

**与现有命令关系**：**改进** `mac display-check`（加标志）+ **新增** watch/edid/trace/set；与 `xr dock-status`（DP_IN0/DP_IN1 硬件通道）互补：前者看 Mac 显示栈与坞 EDID，后者看头显侧坞通道。

---

### Top 14 — `spacepro repo audit` / `spacepro redact` / `spacepro repo ship`：公开仓库的零泄漏闸门

**命令签名**

```bash
spacepro repo audit [--path .] [--staged] [--rules <rules.yaml>] [--json]
spacepro redact [FILE|-] [--in-place] [--json]
spacepro repo ship -m <message> [--push] [--create-public-repo --name <n>] [--confirm] [--json]
```

**痛点（出现 ≈8 次但属安全底线）**：仓库公开且作者为 PICO 生态开发者，记录中每次推送前都要跑超长手工正则（设备序列号前缀模式、RFC1918/CGNAT/IPv6、手机号/邮箱/人名、各类 token 前缀、PEM 私钥、ssh 公钥、`/Users/<name>` 路径、tailcat 长地址）；首次审计就在 `scripts/bootstrap-tailcat.sh:52` 命中；审计输出本身回显命中行有二次泄漏面；OBS websocket 密码、FlClash 配置、截图中的账号/二维码靠临时 OCR+遮罩；`repo ship` 还要核对个人 git 身份、暂存区拦截 `bin/`/`authorized_keys`/`ssh_host_*`/`.apk`、跑 `go vet`/`bash -n`/`swiftc -typecheck`/audit 后提交并附规范 attribution。

**行为与输出**：
- `repo audit` 复用 `internal/cli/redact.go` 的模式集并扩展仓库规则（规则文件可覆盖），输出 `{root, scanned_files, hits:[{file,line,rule,severity,redacted_snippet}], summary}`，**只给脱敏片段**；有命中退出 1（CI 友好），`--staged` 只查暂存区；可作为 pre-push 钩子与 `make audit` 的实现。
- `redact` 是流式过滤器：stdin/文件 → 脱敏文本，供任意管道使用（替代临场 `sed -E 's/[A-Za-z0-9_-]{30,}/<REDACTED>/g'`）。
- `repo ship` 串联：audit → 暂存守卫（二进制/密钥/APK 模式拦截）→ `git config user.name/email` 身份核对（区分个人/公司身份）→ `go vet ./...`、`bash -n scripts/*.sh`、`swiftc -typecheck`（可选）→ 变更清单 dry-run → `--confirm` 提交（消息末尾附 `Co-Authored-By: Claude Code <noreply@anthropic.com>`）→ 可选 push/`gh repo create --public`（外部写必须确认并核对账号/可见性）。

**实现要点**：纯 Go 正则+`filepath.WalkDir`（跳过 `.git`/`node_modules`/`build`）；git 操作用 `os/exec`；与现有 `scripts/zero-leak-audit.sh` 共享规则口径，脚本改为调用二进制或保留为薄封装。

**与现有命令关系**：**新增** `repo` 组；`system support-bundle` 的脱敏与本命令共用 redact 库；这是把「安全约束只存在于计划文本」固化为工具级闸门的关键一步。

---

### Top 15 — `spacepro recipe` 与 `spacepro docs search`：把验证过的配方变成 Agent 的默认入口

**命令签名**

```bash
spacepro recipe list [--tag <t>] [--json]
spacepro recipe show <name> [--set key=value]... [--json]
spacepro recipe run <name> [--dry-run] [--confirm] [--set key=value]... [--json|--ndjson]
spacepro docs search <query> [--scope kit-docs|handoff|skills|memories|agent-scratch]
  [--limit 10] [--json]
spacepro device brief [--topic topology|capture|network|audio|preferences|all] [--json]
```

**痛点（出现 ≈40 次且是「已有 CLI 不被使用」的元根因）**：多个 chunk 中 `spacepro` 已在 PATH/仓库 bin 且能力齐全，主代理却零调用，继续手写 adb/obs/python；原因是入口靠猜——要 `rg` 源码、读 `--help`、翻 20+ 份 docs 才知道 `cast camera` 强制 `--no-audio`、`screencap --spatial` 隐藏参数、cast 载荷 16 字段、scrcpy camera-id=0 画面 180° 倒置、`tailcat --key` 全局 flag 必须前置、`launchctl bootstrap` 已加载报 5 要 print-first；`skill export` 只给 <1000 token 清单不含可执行配方；`docs` 目录 20+ 大文档输出被截断；`MEMORY.md` 相关段落靠猜行号 sed 两次读重叠窗口。

**行为与输出**：
- 内置配方库（YAML，随二进制分发，可被 `~/.config/spacepro/recipes/*.yaml` 覆盖），首批配方全部来自本文证据：`post-reboot-triage`、`cast-30fps-web`、`cast-flv-obs-60`、`feishu-cast-echo-free`、`obs-cast-scene`、`post-reboot-restore`、`zero-leak-ship`、`scrcpy-vst-camera`、`spatial-shot-bench`、`wireless-bridge-up`、`mic-s60-recovery`、`qa-seven-apps`、`gallery-showcase`、`icon-pipeline`、`win-dock-probe`。每个配方声明 `{name,title,steps:[{command,args,expect,safety_tier}],params,requires_device,requires_human,verified_at,source_doc}`。
- `recipe show` 打印已解析 serial/路径/安全标志的完整步骤与注意事项（不执行）；`recipe run` 在进程内复用同一 Cobra 树执行对应 handler（不是 shell 拼字符串），逐步 NDJSON 事件、应用全局 `--dry-run/--confirm` 与退出码；配方本身只允许调用已注册命令，杜绝任意 shell。
- `docs search` 索引仓库 `docs/`、`skills/`、`docs/handoff/`（可选 `~/.codex/memories` 与 Agent scratch 的脚本名），输出排序命中 `{path,title,excerpt,last_modified}` 并对可执行脚本给出对应 spacepro 命令映射（如 `scrcpy... → spacepro cast camera`）。
- `device brief` 合并实测（Top 1）与已核对文档/记忆，输出带来源与核对日期的稳定设备上下文（拓扑/采集规格/网络/画质偏好），替代 sed 猜行号。
- `skill export --target claude-code|codex|...` 的输出追加「配方索引 + 『我要做 X → 跑哪个命令』决策表」，让新会话开场即发现入口。

**实现要点**：`internal/recipe/`（嵌入 `recipes/*.yaml` via `go:embed`、参数模板、执行器调用 `cli.Execute` 或直接调注册的 handler）；`internal/docssearch/`（轻量倒排或 `ripgrep` 子进程 + 摘要）。

**与现有命令关系**：**新增** `recipe`/`docs` 组，是 `skill export`（静态清单）的可执行版本；不新增设备能力，只编排与发现现有命令（含 Top 1-14 新命令）。

---

## 3. 跨命令的 MCP 暴露与安全分级建议

| 命令 | 注解 tier | MCP 默认只读集 | `--allow-write` | 备注 |
|---|---|---|---|---|
| `device status/target` | safe / modify(target 写配置) | `device_status` | `device_target` | target 记忆是本机配置写 |
| `obs doctor/status/scenes/screenshot/verify-motion/logs` | safe | 全部暴露 | — | screenshot 落盘但无状态变更 |
| `obs control/vcam on|off/provision/up/bind-source` | modify / high_risk(provision、vcam 修复) | 否 | 是 | high_risk 运行时再要求 confirm |
| `app deploy` | modify | 否 | 是 | NDJSON 在 MCP 收敛信封；长清单建议 CLI |
| `apk audit/compare` | safe | 是 | — | `apk freeze` 写产物归 modify |
| `app build` | modify（跑构建/写缓存） | 否 | 是 | 长任务建议 `--job` |
| `cast live` | modify/high_risk（建会/写 OBS/可能外发） | 否 | 是 | 默认 `--dry-run`? 不，默认执行但写阶段受 confirm 层；MCP 调用方显式 `confirm` |
| `cast measure/vcam-shot` | safe | 是 | — | 只读测量 |
| `qa capture/index/status/runs/evidence verify/triage` | safe | 是（capture 含设备驱动与截图，归 safe-read 但有设备副作用? 截图/点击是 modify） | `qa capture`、`qa ui click`、`qa instrument`、`qa evidence add` | capture 中 interact act 会改设备 UI，标 modify |
| `qa gallery build/docs report-update` | modify（写文件） | 否 | 是 | 只写 `--out` |
| `media preflight/contact-sheet` | safe | 是 | — | package/reel 写文件归 modify |
| `mac mic-doctor`（无 `--fix`）/`audio status`/`audio-guard audit/status` | safe | 是 | — | `--fix`/`audio set-input`/`camera-reset`/`test-strike` 归 modify 或 high_risk |
| `mac display-check/watch/edid/trace` | safe | 是 | — | `display-set` high_risk（改显示模式） |
| `repo audit/redact` | safe | 是 | — | `repo ship` high_risk（提交/推送/建仓） |
| `recipe list/show`/`docs search`/`device brief` | safe | 是 | — | `recipe run` 按所跑命令的最高 tier 动态注解 |
| `mac window list` | safe | 是 | — | `window detach`（JXA 移窗）modify |
| `qa ci`（只读查询） | safe | 是 | — | `--watch` 长连接走 CLI/NDJSON |
| `qa browser` 生命周期 | modify（起浏览器） | 否 | 是 | 浏览器内断言动作经脚本 |
| `wireless pair/reconcile --apply/...` | modify/high_risk | status/watch 只读进集 | 写操作 | 复用现有 wireless 注解口径 |
| `meet`/`lark`/`win`/`dev` | 视子命令 | **不进默认 MCP**（宿主/外部域、含第三方数据） | 独立开关或仅 CLI | 见第 4 节边界说明 |

MCP 服务端对长命令应支持 `arguments.max_duration_ms`，超时返回结构化 `JOB_STARTED`（含 job id）而非挂起 JSON-RPC；与 CLI `--job` 共用 `internal/job`。

---

## 4. 第二批提案（P1/P2，完整规格摘要）

### P1-16 `spacepro mac window list|detach`（窗口命名空间对账与免 AX 移窗）

- **签名**：`mac window list [--app "Google Chrome"] [--json]`；`mac window detach --find-url <substr> [--app Chrome] [--width 1280] [--height 720] [--x 80] [--y 80] [--raise] [--close-other-cast-tabs] [--json]`。
- **痛点（≈21 次）**：Chrome AppleScript window id（大整数被 osascript 转科学计数法导致 bounds -10006）、CoreGraphics CGWindowNumber、OBS `window` 设置值三套 ID 手工对账；AX 权限被拒（`-1719`/`ACCESSIBILITY_DENIED`）使菜单/移窗失败；同一 8KB 「列窗口+激活标签+OBS 刷新」脚本复制 5 份；直接操作用户日常 Chrome（31 标签含敏感页面）扩大暴露面。
- **行为/输出**：`list` 用 CGWindowList 权威枚举 `[{chrome_id,cg_id,bounds,title,tab_count,owner}]`（不依赖 AX）；`detach` 优先 JXA/Chrome 原生 AppleScript 按 URL 定位 tab→新建单标签窗→正确引用 move→activate，输出 `{chromeWindowId,cgWindowId,obsWindowValue,bounds,tabId,url}`；AX 路径被拒时退出 4 并给「系统设置 > 隐私与安全性 > 辅助功能 > 宿主终端」深链；默认不动用户其他标签。
- **实现**：内嵌 Swift（CoreGraphics）+ `osascript -l JavaScript`；与 Top 2 `obs bind-source` 直接对接 `obsWindowValue`。
- **关系**：**新增** `mac window`；服务 Top 6 的 OBS 窗口采集源绑定。

### P1-17 `spacepro qa ci` 与 `dev worktrees/search`（多仓 PR/CI 看板）

- **签名**：`qa ci status [--pr owner/repo#n]... [--registry fleet.json] [--watch --timeout 30m] [--events] [--out pr-states.json] [--json]`；`dev worktrees [--root ~/Developer/Personal] [--pattern 'buffin-pico-*'] [--watch] [--json]`；`dev search <regex> [--where <worktree>] [--glob '*.ts'] [--context N] [--files-only] [--json]`。
- **痛点（≈50 次）**：8~9 个跨组织 PR 的状态脚本是临时目录一次性 Python，`statusCheckRollup` 字段随检查类型漂移、同名 workflow 要按时间去重；`gh` 已提示 `gh event listen` 但代理仍 15 次轮询（单 chunk 17 次 Wait 超时）；`git worktree list --porcelain` 与 6 个日期 worktree 靠 ls 猜（27 次）；`rg` 被 zsh 提前展开 glob 报 no matches（39 次 rg 调用中多次失败）。
- **行为/输出**：`qa ci` 并发 `gh pr view --json` 归一化检查、每 `(workflow,name)` 取最新；`--watch` 优先 `gh event listen`，不支持则退避轮询；退出码 0 全绿/已合并、5 有 failure、3 超时仍 pending；输出可被 `qa gallery`/报告消费。`dev worktrees` 给 branch/head/ahead-behind/dirty/最近提交表；`dev search` 直接把 glob 传给 ripgrep 子进程（不经 shell），默认忽略 build/.gradle/node_modules/dist。
- **实现**：`os/exec` 调 `gh`/`git`/`rg`；并发用 errgroup。
- **关系**：**新增** `qa ci`（属 QA 交付链）；`dev` 组是主机侧多仓编排，建议作为 spacepro 的实验模块或由独立 `agy` 包装器承载，`recipe`/`skill` 只引用其入口（记录中明确这一边界）。

### P1-18 `spacepro qa browser`（Ego 实例注册表与声明式网页验收）

- **签名**：`qa browser start --worker <topic> [--window] [--skill pico-ego-qa|ego-qa] [--json]`；`qa browser run --worker <topic> --script <check.cjs> [--url <u>] [--json]`；`qa browser proof --url <u> --worker <topic> [--viewport 1366x900,390x844] [--click ...] [--eval ...] [--shot ...] [--snapshot] [--metrics] [--json]`；`qa browser list [--json]`；`qa browser stop --worker <topic> [--force]`。
- **痛点（≈22 次）**：代理多次绕过本机规则手拼 `ego lite.app --headless=new --ego-server-name=... --user-data-dir=...`，在 Codex 沙箱内连不上 ego_cli bootstrap（exit 5）且无自动回退；服务名两套约定（`qa-pico-gallery` vs launcher 输出 `pico-qa-headless-<worker>`）要抄 stdout；ego-browser 是 TaskSpace/Page 自定义 API（禁 Playwright locator），内联 `-e` 脚本三层引号反复出错；清理靠 `ps` 双条件匹配断言唯一 PID 后 kill；Chrome 桥 API 名踩坑（`evaluate`→`eval`、`claimTab`）。
- **行为/输出**：按全局规则优先解析 `ego-qa --worker <topic> --project pico` 启动器与 `skills/pico-ego-qa/scripts/launch`，解析其 stdout 的服务名；实例注册表（server/pid/profile/启动时间/worker）；`proof` 用脚本文件代替 `-e` 引号地狱，声明式步骤产出断言/截图（原图+缩略）/a11y snapshot/布局指标；Ego 不可用时结构化报错并可回退 Playwright（记录 fallback 原因）；`stop` 先 `taskSpace.finish({keep:[]})` 再精确回收本命令启动的进程与临时标签。
- **实现**：封装现有 ego-qa/ego-browser CLI；不重新实现浏览器协议。
- **关系**：**新增** `qa browser`；与 Top 9 gallery 自检、Top 6 会议入会、P2-23 meet join 共用。

### P1-19 `wireless` 组补全：pair / connect / reconcile / watch / tailcat / ssh --cmd

- **签名**：`wireless pair --ip <ip:pair-port> --code <6位> [--json]`；`wireless connect [host:port] [--json]`；`wireless reconcile [--preset ecosystem] [--ports 3333:3333,...] [--device 127.0.0.1:15555] [--apply] [--json]`；`wireless watch [--wifi-only] [--interval 3s] [--count 17] [--out <f.jsonl>] [--json|--ndjson]`；`wireless tailcat <deploy|status|ping|ls|ssh|forward|logs> [--addr auto] [--key-name spacepro-client] [--json]`；`wireless ssh [--cmd '<remote>'] [--transport auto|bridge|usb|lan] [--timeout 8s] [--json]`；`wireless down [--json]`。
- **痛点（≈30 次）**：头显设置无「无线调试」入口，配对要头显显示 6 位码（代理无法自取）；8 个 reverse 端口期望集合散落，UsbFfs 拆除会清空全部 reverse，需在 USB/无线两 transport 分别重放（reconcile 序列 5 次、端口对账终检）；Wi-Fi 2.4GHz/258Mbps/ch1 是从 PICO 日志反推，单次快照无波动（17 次采样循环手写）；tailcat 全局 `--key` 位置错误、设备端 `mkdir /.config` 只读根要注入 HOME/XDG、addr 154 字符含 fd7a 要手工 sed 脱敏、`tailcat ssh` 远程命令参数拼接错误；`ssh spacepro` 被 `~/.ssh/config.d/10-1password.conf` 的 `Host * IdentityAgent` 劫持，要 `-vv` 与 `IdentityAgent none` 修复；sshd 正确参数是 `-listen 0.0.0.0:2222` 而非 `-p`。
- **行为/输出**：`pair` 封装 `adb pair` 成功后自动 `adb connect` 并写入 target；`reconcile` 默认 dry-run，输出 `{expected,live,missing,stale,usbFfsHazard}`，`--apply` 补建并按经验校正 transport；`watch` 复用 `internal/adb/wifi.go` 输出 MLO 各链路信道/RSSI/PHY 速率与汇总；`tailcat` 子组自动从设备读 addr、默认脱敏、`ping --until-direct` 区分 DERP/直连、日志脱敏尾部；`ssh --cmd` 执行前预检 ssh config 劫持/公钥归属/agent 密钥并自动加 `IdentityAgent none` 等参数，JSON 返回 `{exit_code,stdout,stderr,transport,latency_ms,auth}`。
- **关系**：全部为对现有 `wireless` 组的**改进/补子命令**；`wireless up` 已覆盖大编排，本批补日常对账与排障。

### P1-20 `system` 取证增强：logs / boot-forensics / resources / diag-bins / probe

- **签名**：`system logs [--component pico-connect|ps-server|sdk|adb] [--grep <re>] [--tail N] [--follow] [--json|--ndjson]`；`system boot-forensics [--since "2h ago"|--at <ts>] [--pull-tombstones <dir>] [--json]`；`system resources [--watch 5s] [--disk-warn-pct 90] [--load-warn-ratio 1.5] [--json]`；`system diag-bins [--list|--run <bin> --args ...] [--json]`；`system probe [--section mem|npu|gpu|usb|display|media|storage|all] [--save <dir>] [--json]`。
- **痛点（≈25 次）**：三套日志路径/命名不一致且 ps_server 被 debug/tracking 超长 JSON 淹没（9 次截断回读）；自动重启根因要跨 getprop bootreason（Unix 秒）、dropbox（`YYYY-MM-DD HH:MM:SS`+tag）、/proc/cmdline、tombstones、另一个会话 transcript 才能对齐；资源采样命令每次拼 `vm_stat`/`sysctl vm.loadavg`/`memory_pressure`/`df`/`ps`（磁盘 100% 仅剩 12Gi 反复出现）；`SensorTest`/`pxrseethroughservicetest`/`gtestSwan` 等诊断二进制无参行为靠试，需 `</dev/null` 与超时防挂；硬件档案（MemTotal 15.7GB、FastRPC 节点、内核 CONFIG_USB_NET/exFAT/UVC、4160x2176@90）每轮重探。
- **行为/输出**：`system logs` 统一路径发现（三个 Application Support 目录 + `ls -t`）、内置去噪过滤器（debug/SendBroadcast/NotifyReceiveData/单行 tracking）、时间归一（UTC/本地/设备）；`boot-forensics` 输出 boot reason/history/drops/tombstones/ramdumps/events 与 `likelyCause,confidence`；`resources` 给结构化内存/负载/磁盘/Top 进程与阈值告警退出码 2，可作构建/扇出门禁；`diag-bins` 对只读子命令做超时+stdin 防护包装；`probe` 与 `offline probe` 合并口径（`offline probe` 偏气隙就绪，`system probe` 偏完整硬件档案），结果写缓存 JSON 供文档/MCP 引用同一计数。
- **关系**：**改进** `system`/`doctor`/`offline`；`support-bundle` 可调用 `system logs` 收集脱敏日志。

### P1-21 采集链路补全：`cast stream` 守护、`cast camera --sample`、`cast pdc-probe`、`cast web`、`cast keepalive`

- **签名**：`cast stream start|stop|restart|status|logs [--port 18999] [--size 1280x720] [--pipeline direct-jpeg|raw-ffmpeg] [--interpolate off] [--pid-file ...] [--json]`；`cast camera [--id 0|1] [--size 1920x1080] [--fps 30] [--duration 3s] [--out <dir>] [--frame] [--rotate 180] [--json]`；`cast pdc-probe [--app "/Applications/PICO Developer Center.app"] [--probe-ports] [--json]`；`cast web --code <短码> [--base-url auto] [--wait 20s] [--obs-scene <name>] [--json]`；`cast keepalive [--interval 20s] [--install-launchagent] [--json]`。
- **痛点（≈35 次）**：三代 spatial 流服务（Python/Swift/FRC）反复重写 HTTP 服务与 health schema；旧 Swift 守护 FD 泄漏到 16305（Pipe 句柄未关、无 autoreleasepool）；光流插帧被用户主观否决（默认必须真实帧、插值仅可选）；`cast camera` 现有 GUI 长驻模式缺非交互采样（要限时录制+ffprobe+抽帧+倒置判定）；PDC 协议埋在 minified app.asar（四轮正则）；touping 短码运行时才跳 `<LAN_IP>:3342/cast`、video readyState=0；FLV 数分钟自动断无保活。
- **行为/输出**：`cast stream` 以 pidfile 托管 `tools/spatial-cast`（编译缓存），status 聚合 /health、PID、FD 数采样告警、real_fps/capture_ms/last_error、头显侧 CPU；离线退避自动恢复；stop 幂等校验退出；明确标注 spatial 直连 ≈2fps 上限与「高帧优先走 FLV/web」的选型建议。`cast camera --sample` 强制注入 `--no-audio`（缺失即拒绝）、Go context 限时（不依赖 timeout）、录制后 ffprobe 实测 fps、抽帧校验与方向提示、结束复核 `dumpsys audio` STREAM_MUSIC。`pdc-probe` 只读扫描 asar 给出事件常量/FLV 模板/端口/原生模块/进程与 PICO Connect 冲突。`cast web` 解析短码跟随跳转、探测 `/api/cast_status` 并驱动建立投屏、轮询 video 尺寸/解码帧率（内置 ffprobe 采样而非依赖浏览器）。
- **关系**：**合并** `cast spatial-shot --mode stream` 到 `cast stream`（shot 模式保留为单次截图）；**改进** `cast camera` 增加采样模式；其余新增；全部与 Top 6/7 共享 cast API 与测量库。

### P1-22 `host service` 通用 LaunchAgent 管理与 `inventory` 拓扑

- **签名**：`host service install --label <l> --plist <path> [--program <p>] [--wait-port host:port,...] [--json]`；`host service status [--label <l>|all] [--json]`；`host service restart <label>`；`host service logs <label> [-n N]`；`host service uninstall <label> [--remove-plist] [--confirm]`；`host inventory [--deep] [--json]`。
- **痛点（≈17 次）**：mic-guard、spacepro-wireless、wear-guard、gazedrop.default 各写一套 `bash -n`/`plutil -lint`/`launchctl print`-first bootstrap/kickstart/端口轮询/日志；`bootstrap` 对已加载 label 报 5 且误导「Try root」；本机拓扑（8 仓库、6+ 服务端口 3333/8081/18660/18662/19514/9477/9488/9499/15555/12222/13342、persona-hub/buffin daemon/olk）每次新会话重新扫。
- **行为/输出**：通用幂等 LaunchAgent 生命周期（print-first、bootstrap、kickstart -k、端口就绪轮询、PID/last exit 解析）；`inventory` 输出仓库注册表（分支/脏态/最近提交）、companion 服务健康（no-proxy health + PID + 端口 + tunnel 映射）、工具链版本、自动配对行动表（`persona-hub pair --android`、`buffin pair --json`、reverse 命令）。
- **关系**：**新增** `host` 组；重构 `mac audio-guard install`、`mac keepawake install`、`wireless bridge-install` 的 LaunchAgent 部分复用同一实现（**改进**）；`inventory` 与 Top 1 `device status`（设备侧）互补为主机侧拓扑。

### P2-23 可选 `meet` / `lark` 适配器（宿主协作域，默认不进 MCP）

- **签名**：`meet start --topic <t> [--open web|client|none] [--join-timeout 240s] [--json]`；`meet status [--meeting <no|historyId|url>] [--json]`；`meet join --meeting <no> [--camera "OBS Virtual Camera"] [--mute-mic] [--browser ego|chrome] [--resume] [--json]`；`meeting rtc-silence --tab-url <id> [--json]`；`lark chat-evidence --peer <name> [--since ...] [--keywords ...] [--out <f>] [--json]`；`lark doc-get <url-or-token> [--check-permission] [--redact] [--out <md>] [--json]`。
- **痛点（≈38 次）**：建会确切入口是 `olk api POST /meetings/launch`（`olk meet launch` 无参返回 `{}`），要翻 skill/routes/wrapper；会议 waiting 5 分钟过期；historyId 与 9 位会议号两套 ID、get 记录 endedAt/重复 participants 误导；网页入会三层弹窗 + 摄像头权限必须真人点允许（建模为可恢复 `needs_human`）；RTC 真实采集状态藏在 `window.debugRtcSdk`；模糊人名消歧（谐音变体、同名账号）与文档权限/导出边界。
- **行为/边界**：所有命令 shell 到本机已登录 `olk`/open-lark，**不存储任何凭据**；读操作强制 `OPEN_LARK_READ_ONLY=1`；写（建会/入会自动化）挂 `--confirm` 且默认只建本人会议、不邀请不发消息；`meet join` 用 Top 18 的 Ego/CDP 桥，遇到相机权限返回 `status:needs_human_permission` + 截图与指引，`--resume` 继续并轮询 `<video>.videoWidth` 验证出画；`lark` 命令输出默认脱敏（人名/ID/URL token）。
- **关系**：**新增**但定位为可选适配器模块（构建标签或独立文档），不进 spacepro 默认 MCP 只读集；Top 6 `cast live --meeting` 调用它；符合「公司材料只在核准企业服务使用、公开仓不含第三方数据」的边界。

### P2-24 `setup tools` 与 `self install`

- **签名**：`setup tools [--only adb,fastboot,scrcpy,openmtp,pico-cli,ffmpeg,cwebp,ego-qa] [--skip-brew|--skip-npm] [--dry-run] [--yes] [--json|--ndjson]`。
- **痛点（≈8 次）**：brew install scrcpy 依赖确认要人工注入 y、长下载后台轮询；platform-tools/scrcpy 5.0.1/pico-cli 1.0.0/OpenMTP 一次性安装后路径与 mise 特殊；OpenMTP/mtp-detect 可能抢占 CSP USB 通道的风险只靠计划文本提醒。
- **行为**：非交互安装（brew `--quiet`、npm `-g`）、版本校验、安装后跑 `toolchain resolve`；输出每工具 `{name,path,version,status}` 与安全提示（串流期间勿启动 OpenMTP、adb start-server 占 5037）；失败可断点重跑（幂等）。
- **关系**：**新增** `setup`；与 Top 5 `toolchain resolve`（只发现不安装）配对；`self install` 见 Top 5。

### P2-25 `win` 跨机 Windows 验收（可选）

- **签名**：`win probe [--host <ssh-alias>] [--checks apps,hardware,display,modes,streams,net] [--out <receipt.json>] [--json]`；`win terminal-check --runtime <dir> [--json]`。
- **痛点（≈8 次）**：到个人 Windows 11 只能 `ssh -T <alias> powershell -EncodedCommand <UTF-16LE base64>`，输出 CLIXML+BOM 要解析；Session 0 `QueryDisplayConfig` 错误 5 只能 NVAPI；跨端测试要手工隔离 BUFFIN_HOME/端口/SSH -L/adb reverse/一次性配对码并清理。
- **行为**：内置 EncodedCommand 编码、CLIXML/BOM 解析、0600 回执与脱敏；`terminal-check` 封装 ConPTY 断言（算术/ANSI/resize/exit）与自动清理。
- **关系**：**新增**可选 `win` 组，经既有 `ssh <alias>` 体系（遵循 fleet-access 规则），不纳入核心 MCP。

### 其他已记录但建议并入上述命令的小提案

- `cast obs-setup` → Top 2 `obs provision` + Top 6；`cast windows`/`obs bind-source` → P1-16 + Top 2；`cast receiver open` → Top 18（默认走 ego-qa 隔离实例，不接管用户 Chrome）。
- `qa ocr/review-shot`（Vision OCR + 非白名单文字框遮盖 + review/safe 双图）→ 并入 Top 8 `qa capture --review` 与 Top 9 媒体管线的 `--scrub`；`qa chat-check` → Top 8 预设探针；`qa review-track`（飞书评审条目→证据绑定）→ P2-23 `lark` + `qa evidence`。
- `gazedrop receipts/verify/service inspect/deploy-companion` → 在现有 `gazedrop` 组下补 `receipts`/`verify`/`deploy-companion`（备份→队列空闲闸门→原子替换→健康/哈希复验→回滚清单），复用 P1-22 service 管理。
- `system support draft`（官方售后反馈草稿+投递回执核验）→ 可作为 `recipe` 配方 + 独立 `support` 小命令，发送仍需用户明确授权。
- `wireless flclash stage` 增强（从 Mac FlClash 配置自动解析/内联/相对化/泄漏扫描/APK 下载校验/push staging）→ 改进现有 `wireless flclash stage`，内置 YAML 解析（不依赖 PyYAML，用 Go yaml）与 `--source <mac-dir> --install-apk`。
- `xr icon create`（SVG 三层 PICO 图标流水线 + pico-cli icon create + 像素基线）→ 新增 `xr icon create|harvest|build|verify`，与 Top 4 `apk audit` 的图标回读联动。
- `dev session/agent`（Antigravity 本地 Connect-RPC 会话/子代理状态回收）→ 明确建议由独立 `agy` 工具实现，spacepro 仅在 `recipe`/`skill` 文档引用，避免把第三方 Agent 编排域塞进设备 CLI。

---

## 5. 摩擦清单与改进（跨切面）

下列摩擦在全部分片反复出现，按「现象 → 代价（证据）→ CLI/MCP 改进」列出，作为上述命令之外的横切改造清单。

| # | 摩擦 | 证据（重复/表现） | 改进落点 |
|---|---|---|---|
| F1 | **工具输出超长被截断，Agent 被迫回读落盘文件分段** | 单 chunk 16~91 次 truncation 警告、83/91/79/48 个 `[+NNN]` 标记；大量 read_file 按 StartLine 回读 `steps/*/output.txt`，且该文件含控制字符被误判 binary | 0.2 契约：默认精简摘要 + `--fields` + 大产物落盘给路径/哈希；MCP 工具默认 `limit`/分页；所有新读命令禁止裸 dump ioreg/日志/JSON |
| F2 | **入口不直接、靠猜；已有 spacepro 不被使用** | 多个 chunk 中 spacepro 零调用，代理 rg 源码/连跑 8 次 `--help` 拼参数；`pico-cli` 埋 QA 目录且与 `/usr/bin/pico` 撞名 | Top 15 `recipe`/`docs search`/`device brief`；`skill export` 加决策表；每个命令 `Long` 带 2~3 个可复制示例；`schema` 支持 `--query` |
| F3 | **设备目标歧义、serial 硬编码、多传输并存** | 硬编码 serial 出现在 15~17 处/ chunk；`Multiple online ADB devices`；USB 拔出即全失效；三 serial 并存 | Top 1 `device status/target` + 全局设备锁；所有命令统一 `ResolveClient`；台账/清单用逻辑设备名而非 serial |
| F4 | **人工/物理卡点没有一等状态，代理只能「汇报待办」或假失败** | 重插线、头显 USB 调试弹窗、TCC 授权、OBS 扩展 toggle、Chrome 相机权限、配对码、用户占用三屏、重启 Mac；多次冲刺在「还差你点一下」收尾 | 统一 `needs_human` 中间态 + `manual_actions[].pane_url` + `--wait/--resume`；退出码 4 配 `requires_user_action`；编排命令把人工步骤写进 handoff |
| F5 | **长任务生命周期靠外部 session + 空字符轮询 + 手工 kill** | 单 chunk 22 次 yield、7~24 次 write_stdin 轮询；后台 task id 与 macOS 进程两套生命周期；守护 FD 泄漏 16305 | 内置 context 超时/进程组清理；`--job`/`job status/log`；守护命令 pidfile+health+FD 采样；NDJSON 阶段事件 |
| F6 | **脱敏靠临场 sed/正则，公开仓与记录泄漏面大** | 序列号/内网 IP/Tailscale 地址/人名/会议号/路由器会话令牌/密码进入 transcript；首次 audit 命中脚本；OBS 密码 config 被内联读取 | Top 14 `repo audit/redact/ship`；所有新输出过 redact 层；证据 OCR 脱敏（Top 8 `--review`）；密钥只给指纹 |
| F7 | **多 Agent 并发争用同一设备/主机，无锁无注册表** | 20+ 子代理并行；Gradle 锁脚本复制 6 份；ADB 单连接/PTY 单连接；多个 Ego 实例与 QA profile；OBS 单 cast 槽 | 设备锁、构建锁内置；`qa browser list/stop` 实例注册；cast 单槽冲突映射退出码 5；`--worker` 隔离 |
| F8 | **工具链路径/版本脆弱、环境差异反复试错** | JDK25 vs 21、Android SDK 两处、build-tools 三版本、mise shim PATH、无 GNU timeout、python 无 PyYAML/PIL、无 magick/tesseract | Top 5 `toolchain resolve` + Top 24 `setup tools`；Go 内置超时/图像/YAML；缺失依赖给精确安装命令 |
| F9 | **验收靠肉眼与弱信号，缺机器判据** | 黑帧 15KB、冻结帧 md5 相同、180° 倒置、stale frame、帧率口径摇摆（70→84）、哈希六处对账；17 张图逐张 Read | Top 7 `cast measure`、Top 11 media QC、Top 8 manifest、Top 4 三方哈希、`qa triage`；视觉模型只看结构化 QC 后的联系表 |
| F10 | **状态与清单碎片化、临时脚本不可复现** | 十几种 JSON schema、随机 TMP 目录、日期目录硬编码、字符串 replace 补丁无命中校验、脚本随会话清理丢失 | Top 10 `qa index/init/runs/evidence`；声明式 manifest + JSONL 台账 + 确定性产物；配方化（Top 15） |
| F11 | **计划审批往返过多，紧急诉求被长 plan 拖慢** | 单 chunk 11 次 enter/exit plan mode；6000+ 字符计划被截断；用户连续催促「快快」 | 命令级 `--dry-run/--confirm` + 幂等让 Agent 直接安全执行；只读诊断全进 MCP；编排命令自带降级与 handoff |
| F12 | **网络/TCC/通道拓扑误判** | 本地网络隐私静默 `No route to host`（自签名 App 在设置列表不可见）；环境代理劫持 localhost；UsbFfs reverse 回收；2.4GHz 跑 4K 抖动 | Top 1 TCC/通道探测；健康检查 no-proxy；P1-19 reconcile/watch；doctor 增频段与 TCC findings |
| F13 | **日志路径/时间戳三套口径** | PICO Connect TMP、PICO Streaming Service/swan、SDK 三目录；UTC 转录 vs +08 日志 vs 设备本地时间；排查时间线反复换算 | P1-20 `system logs` 统一发现/去噪/时间归一；所有信封同时给 `checked_at_utc` 与本地时间 |
| F14 | **多仓多 worktree 与 CI 轮询编排成本高** | 8~9 仓 PR 映射硬编码、PR 号漂移、CI 重复行、worktree 靠 ls；子代理状态不可见 | P1-17 `qa ci`/`dev worktrees/search`；舰队清单 `fleet.json`；优先事件等待 |
| F15 | **人的最终目标与代理动作错位、闭环依赖佩戴/在场** | 投票/问卷严格不许提交、FlClash 导入需手动、头显内加入会议/发起投屏/共享屏幕必须戴机用户完成；多轮任务在最后一公里收尾 | handoff 中显式 `headset_steps`/`manual_actions`；`needs_human` 可恢复；文档明确「Agent 准备到状态、人完成物理/授权动作」的边界 |

---

## 6. 落地路线图建议

| 阶段 | 版本建议 | 内容 | 验收 |
|---|---|---|---|
| P0 底座与闸门 | v0.4.0 | Top 1 `device status/target`；Top 2 `obs` 组（先只读+WS 控制+vcam doctor）；Top 10 `qa index/status/ledger`；Top 14 `repo audit/redact`；0.2 契约（`--fields`、job、锁） | 用本文证据中的 5 个历史场景回放：设备快检、OBS VCam 诊断、七包台账、零泄漏审计、截断输出字段投影；`go test ./...` + `schema --json` 命令数与 MCP 工具数更新 |
| P0 交付主线 | v0.4.1 | Top 3 `app deploy`；Top 4 `apk audit/freeze/compare`；Top 5 `toolchain resolve`+`app build`；Top 7 `cast measure`；Top 12 `mac mic-doctor` | 在真实 B3110 上跑 7 应用清单部署（哈希台账全匹配）、七包 audit、一次 gradle 构建信封、FLV 测量与 S60 麦修复复验 |
| P1 编排与证据 | v0.5.0 | Top 6 `cast live`；Top 8 `qa capture`；Top 9 `qa gallery`；Top 11 `media`；Top 13 display 组；Top 15 recipe/docs；P1-16/17/18/19/20/21/22 | 端到端演练「cast live --mode feishu」（人工卡点正确建模）；QA 战役目录用 `qa init/capture/gallery/index` 重建；recipe run 回放 3 个配方 |
| P2 宿主与扩展域 | v0.6.0+ | P2-23 meet/lark 适配器（独立开关）；P2-24 setup/self install；P2-25 win；flclash/icon/gazedrop 增强；dev 编排建议独立工具 | 可选模块在无 olk/无 Windows 环境下优雅降级；核心 CLI 与 MCP 只读集保持稳定 |

实现纪律：每个新命令按现有 `Register*Commands(root, app)` 模式注册并加 `spacepro.access/mutating/requires_confirm/safety_tier/mcp` 注解；同步更新 `internal/schema` 测试与 `mcp tools` 名册；新增包遵循 `internal/cli` 的 Envelope/退出码/redact/runner 约定；公开提交前跑 `spacepro repo audit`（或 `make audit`）与 `make test`。

---

## 7. Top 15 命令一览（最终排序）

| 排名 | 命令 | 一句话价值 | 累计重复 | 关系 | 优先级 |
|---|---|---|---|---|---|
| 1 | `spacepro device status`（+`device target`） | 一条 JSON 看清 USB/桥/LAN/SSH/Cast 全通道与佩戴/TCC，终结 serial 硬编码 | ≈55 | 新增 device 组，聚合 doctor/wireless | P0 |
| 2 | `spacepro obs`（status/control/vcam/screenshot/verify-motion/provision/up/logs） | 内置 obs-websocket v5 控制面与 VCam 签名冲突诊断，消灭 11 次重写的 WS 客户端 | ≈55 | 新增 obs 组；`cast obs-doctor` 并入 | P0 |
| 3 | `spacepro app deploy --manifest` | 七应用清单化批量安装+双端哈希台账+配对启动，NDJSON 阶段可追 | ≈70 | 新增 app 组，组合 sideload/verify-apk | P0 |
| 4 | `spacepro apk audit`（+freeze/compare） | badging/签名证书/16KB/zipalign/zip 资产/设备对账一次完成 | ≈32 | 新增 apk 族；增强 verify-apk 签名 | P0 |
| 5 | `spacepro app build` + `toolchain resolve` | JDK21/SDK/pico-cli 自动发现、构建锁、日志与测试/APK 信封 | ≈45 | 新增；doctor 工具链段复用 | P0 |
| 6 | `spacepro cast live` | 检测→取流→测量→OBS/VCam→会议 handoff 的可降级端到端编排 | ≈38 | 新增编排，总装 cast/obs/device/meet | P0 |
| 7 | `spacepro cast measure`（+vcam-shot） | FLV cadence/帧差/黑帧/实测 fps/OBS 跳帧的量化验收 | ≈28 | 增强 flv-check/sample-check | P0 |
| 8 | `spacepro qa capture`（+ui click/instrument/webview-probe） | flow.yaml 驱动的真机场景采集、系统录屏、探针与 manifest | ≈48 | 新增 qa 组，编排 xr 原语 | P0 |
| 9 | `spacepro qa gallery build`（+docs check-links/report-update） | 声明式证据画册/报告流水线，内置拼版/归一/校验/链接检查 | ≈52 | 新增 qa gallery/docs | P1 |
| 10 | `spacepro qa index`（+status/runs/evidence/triage） | 数百产物的战役索引、台账与运行账本，替代 ls/rg 考古 | ≈75 | 新增 qa 台账底座 | P0 |
| 11 | `spacepro media`（preflight/contact-sheet/package/reel） | 不依赖 PIL/magick 的媒体预检、拼版、WebP 目标字节与剪辑 | ≈30 | 新增 media 组，共享 QC | P1 |
| 12 | `spacepro mac mic-doctor`（+audio set-input/echo/test-strike/camera-reset） | 麦克风被 PICO 虚拟设备抢占的枚举-实测-溯源-修复-验证闭环 | ≈30 | 改进 audio-guard/system audio-doctor | P0 |
| 13 | `spacepro mac display-watch`（+edid/trace/display-set） | 全刷新率分组、EDID 时序、三屏订阅时间线与可回滚切档 | ≈26 | 改进 mac display-check | P1 |
| 14 | `spacepro repo audit`（+redact/ship） | 公开仓零泄漏闸门与脱敏流过滤器，固化手工正则 | ≈8 | 新增 repo 组，包装 zero-leak-audit | P0 |
| 15 | `spacepro recipe list/show/run`（+docs search/device brief） | 已验证配方的可执行入口与「我要做 X→用哪个命令」发现层 | ≈40 | 新增 recipe/docs，增强 skill export | P1 |

> 配套第二批 10 项（P1-16~P2-25）与 15 条横切摩擦改进见第 4、5 节。所有提案均遵循 v0.3.0 的 Envelope 契约、退出码 0..6、默认脱敏、`--dry-run/--confirm` 与 MCP 注解自动派生机制；落地顺序建议按第 6 节路线图，先补底座与安全闸门，再补主线编排与证据流水线。
