# 有线 vs 无线传输对等性矩阵与 30–45 分钟 Parity 验收 Runbook

> **文档任务**：`docs/handoff/GAPS_connectivity.md` P13 交付物（需求 E3.1/E3.3/E3.4、DoD#8），回答「有线还是无线好」与 CODEX#26 的传输选型问题。
> **设备基线**：零售量产锁机版 PICO Space Pro（机型 `B3110` / 代号 `swan` / 高通 `SM8850P` / Android 16 SDK 36 / Linux 6.12.58 / PICO OS 6.3.0），macOS 开发机。
> **核对日期**：2026-12-04。命令与子命令以主工作树当前源码和 `bin/spacepro`（2026-12-04 03:30 构建）`--help` 只读核对为准；文档证据来自本仓 `docs/` 与接管核查摘要。
> **脱敏约定**：序列号一律写作 `PB3110****`；局域网地址写作 `<headset-ip>` / `<private-ip>`；不写 Wi-Fi 名称、凭据、密钥材料与本机绝对路径。
> **证据等级**：【仓库实测】本仓文档记录的真机观测；【会话记录】2026-12-04 接管核查摘要（DIGEST）中的真机观测，尚未形成仓库验收文档；【官方口径】厂商发布材料；【源码核对】源码/CLI help 核对；【待实测】本 Runbook 窗口采集。

---

## 1. 结论速览

1. **控制面能力四条路径基本对等**：ADB shell、`pm`、`logcat`、`push/pull`、`install`、`forward/reverse` 在 USB、tailcat 回环（`127.0.0.1:15555`）、LAN ADB（`<headset-ip>:5555`）上是同一套 `adbd` 协议；SSH（`spacepro-sshd:2222`）提供同 UID（`shell`，UID 2000）的 exec 与端口转发，但没有 ADB 包服务和 SFTP 子系统。
2. **差异不在「能不能」，在确定性与条件**：USB 带宽与稳定性最确定，且是无线栈的首次引导和重启恢复手段；tailcat 回环把所有工具统一到 `127.0.0.1`，免疫 macOS 本地网络隐私墙、可跨网、可与 FlClash TUN 共存，是日常无线主线；LAN ADB 直连少一层隧道、原生带宽上限最高，但受 AP 隔离、macOS 本地网络权限、2.4 GHz 降频和重启复位影响。
3. **媒体面（4K HTTP-FLV `:3342`）三条 ADB 路径等价**：USB `adb forward`、tailcat `127.0.0.1:13342`、LAN 直连 `<headset-ip>:3342` 拿到的是同一个 PicoCast 流。已测源端为 `3840×2160 @ 29.94–30.12 fps、约 15.1–15.3 Mbps`；生产定型走 tailcat 环回 → OBS 投影窗口共享（AGY#56 已认可，见 [GAPS_connectivity](handoff/GAPS_connectivity.md) P03）。
4. **延迟已有少量实测、吞吐尚无成套数据**：tailcat 同 LAN P2P 往返约 `6.96 ms`（【仓库实测】[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.2）；头显同网段 ICMP 5 包平均 `3.44 ms`（【仓库实测】[GAPS_connectivity](handoff/GAPS_connectivity.md) P20）。各传输的 ADB 文件吞吐、安装耗时、双模式成套哈希验收**均缺**，是本 Runbook 的采集目标。
5. **两个必须知道的不对等陷阱**：① 双 transport 并存时对 USB 串口绑 `adb reverse` 会把无线反向隧道覆盖成 `UsbFfs`，拔线即全部清空（[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.1）；② CLI 多设备时 `ResolveDevice` 确定性优先选 USB，无线脚本必须显式 `-s 127.0.0.1:15555`（【源码核对】`internal/adb/adb.go`）。
6. **`spacepro wireless parity-check` 目前不存在**：源码注册的 `wireless` 子命令为 `bootstrap / bridge-install / up / doctor / status / ssh / tailcat-shell / reverse-tunnel / probe-settings / tls-enable / flclash`（【源码核对】`internal/wireless/wireless.go` 与 CLI help）。[GAPS_connectivity](handoff/GAPS_connectivity.md) P13 设想的 `parity-check --json` 待实现；本文第 8 节 Runbook 就是它的手工等价规格，第 9 节给出命令设计草案。

**一句话选型**：日常 Agent/ADB/SSH/日志与会议投屏以 **tailcat 回环桥**为主线；**USB** 负责首次引导、重启恢复、大文件/安装与弱网兜底；**LAN ADB 直连**作为对照和干净 5 GHz 网络下的高带宽备用；**SSH** 负责稳定 shell、`-L/-R` 隧道与跨网/跳板场景。高码率 PCVR（官方无线 600 Mbps / USB 1000 Mbps 口径）走 PICO Connect 自有通道，不在本矩阵的 kit 四通道内。

---

## 2. 四条传输路径与端口地图

本文矩阵的四列对应任务指定的四条路径。注意 **SSH 是协议入口，不是独立物理链路**：`spacepro-sshd` 可以承载在 USB `adb forward`、tailcat 回环（`127.0.0.1:12222`）或 LAN（`<headset-ip>:2222`）之上；部署常态是 tailcat 承载、Mac SSH 别名 `spacepro` 直连 `127.0.0.1:12222`。

| 路径 | 协议/承载 | Mac 侧入口 | 头显侧端点 | 首次启用 | 跨 Wi-Fi/NAT | 主要外部条件 |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **A. USB 有线 ADB** | USB-C 全功能数据线，ADB transport 类型 `usb`（UsbFfs） | `adb -s PB3110**** ...`（窗口内替换为 `adb devices -l` 读到的真实序列号） | `adbd` USB 接口 | 开发者选项 + USB 调试 + 头显授权一次 | 不涉及 | 全功能数据线（非纯充电线）、USB 口；现场稳定枚举，USB 速率记录有 5 Gbps 与 10 Gb/s 两档口径（见 §5） |
| **B. tailcat 回环桥** | 用户态 WireGuard P2P（`tailcat`，不占 Android `VpnService`）+ Mac LaunchAgent `com.boulea7.spacepro-wireless` 做 `forward --bind=127.0.0.1` | `127.0.0.1:15555`（ADB→设备 5555）<br>`127.0.0.1:12222`（SSH→设备 2222）<br>`127.0.0.1:13342`（FLV→设备 3342） | 设备 `/data/local/tmp/tailcat serve ... ssh,files,perf,2222,5555,3342` + `spacepro-sshd:2222` + `adbd tcpip:5555` + PicoCast `:3342` | 首次需 USB 跑 `spacepro wireless bootstrap` 或 `make wireless-bootstrap` 推送二进制与密钥 | 是：同 LAN 走 UDP P2P 直连；跨网段可 NAT 穿透，中继路径延迟【待实测】 | 设备端守护常驻（phantom 上限已解除）；Mac LaunchAgent 与客户端密钥；与 FlClash TUN 可共存 |
| **C. LAN ADB 直连** | Wi-Fi 上明文 TCP ADB（Layer 1，`adb tcpip 5555`） | `adb connect <headset-ip>:5555` 后 `adb -s <headset-ip>:5555` | `adbd` 监听 `:5555`（`service.adb.tcp.port=5555`） | USB 插 3 秒执行 `adb tcpip 5555`；锁机固件 `setprop persist.adb.tcp.port` 被 SELinux 拒绝，**整机重启后复位** | 否，仅同二层 LAN；AP 客户端隔离会阻断；mDNS 发现需 UDP 5353 | 头显在 5/6 GHz 非降级频段；AP 无隔离；macOS 本地网络权限（部分 App 被静默拦截） |
| **C2. Layer 2 TLS 无线调试**（C 的备选，本固件未闭环） | Android 11+ TLS ADB + 动态高位端口 + mDNS + 6 位配对码 | `adb pair <headset-ip>:<pair-port>` → `adb connect <headset-ip>:<tls-port>` | `service.adb.tls.port`（30000–49999 段动态） | 可纯头显 UI 配对，不需 USB | 否，同 LAN | PICO OS 6 设置页折叠入口；2026-12-04 否定探针：`WIRELESS_DEBUGGING_SETTINGS` Action 无 Activity、`adb_wifi_enabled=0`、TLS 端口空、`adb mdns services` 空（[GAPS_connectivity](handoff/GAPS_connectivity.md) P12/U-4） |
| **D. SSH 通道** | 自研静态 Go `spacepro-sshd`（Ed25519 仅公钥、持久主机密钥、PTY 失败回退管道、`direct-tcpip` 与 `tcpip-forward`） | 常态：`ssh spacepro`（`~/.ssh/config.d/spacepro.conf` → `127.0.0.1:12222`）<br>LAN：`ssh -p 2222 shell@<headset-ip>`<br>USB 环回：`adb forward tcp:2222 tcp:2222` 后 `ssh -p 2222 shell@127.0.0.1` | `/data/local/tmp/spacepro-sshd` 监听 `0.0.0.0:2222`；`/data/local/tmp/.spacepro-ssh/authorized_keys` | 首次经 ADB 推送（`make bootstrap-ssh` / `spacepro wireless bootstrap`） | 随底层：tailcat 可跨网；头显出站 `ssh -R` 反连跳板可穿严格 AP 隔离/UDP 封锁 | 公钥已推送；`~/.ssh/config.d/spacepro.conf` 写有 `IdentitiesOnly yes`、`IdentityAgent none`、`UseKeychain yes`，但本机 `~/.ssh/config` 第 11 行 `Include ~/.ssh/config.d/*` 按字典序先读 `10-1password.conf`（`Host *` + 1Password Agent socket），OpenSSH 对同一参数 first-value-wins，2026-12-04 `ssh -G spacepro` 实测生效的 `identityagent` 仍是 1Password socket，配置段里的 `IdentityAgent none` 并未生效；`spacepro wireless doctor --json` 的 `ssh_config_1password_guard` 只做文件子串匹配仍报 ok（即 [GAPS_connectivity](handoff/GAPS_connectivity.md) W02 所记假绿）。同日实测 `ssh -o BatchMode=yes spacepro 'id'` 退出 0、`uid=2000(shell)`，且命令行显式加 `-o IdentityAgent=none` 也登录成功（显式 `IdentityFile` 可独立认证）；脚本若遇 Agent 弹窗或 `too many authentication failures`，用命令行 `-o IdentityAgent=none` 或调整 Include 顺序（[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.4、GAPS W02） |

Mac 回环端口映射（tailcat 桥常态，【仓库实测】[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.2；【源码核对】`internal/wireless/bridge.go` 默认常量 `defaultADBLocalPort=15555 / defaultSSHLocalPort=12222 / defaultCastLocalPort=13342`）：

| Mac 回环端口 | 设备端口 | 服务 | 典型消费者 |
| :---: | :---: | :--- | :--- |
| `127.0.0.1:15555` | `5555` | 无线 TCP ADB | `adb`、`pico-cli`、所有 Agent/脚本 |
| `127.0.0.1:12222` | `2222` | `spacepro-sshd` | `ssh spacepro`、`spacepro wireless ssh` |
| `127.0.0.1:13342` | `3342` | PicoCast HTTP-FLV | OBS `ffmpeg_source`、ffmpeg、`spacepro cast` |

另有 8 个**伴侣反向端口**默认由 `spacepro wireless up` 在无线 ADB transport（`127.0.0.1:15555`）上绑定 `adb reverse`，或用 `--tunnel-mode ssh-r` 改走 SSH `-R`：`3333/8081`（OpenLark）、`18660/18662`（Persona）、`19514`（Buffin）、`9477`（NetSight）、`9488`（HoloVoice）、`9499`（GazeDrop）（【源码核对】`DefaultCompanionReversePorts`，`internal/wireless/bridge.go`；台账见 [MASTER_BACKLOG](handoff/MASTER_BACKLOG.md) T61）。

---

## 3. 能力对等矩阵总表

状态标签：**实测可用**（有仓库/会话证据）｜**可用·有条件**（能力真实但受条件限制或未成套验收）｜**受限**（协议/实现缺能力）｜**待实测**（本 Runbook 采集）。

| 能力 | A. USB ADB（`PB3110****`） | B. tailcat 回环（`127.0.0.1:15555/12222/13342`） | C. LAN ADB（`<headset-ip>:5555`） | D. SSH（`spacepro-sshd:2222`） |
| :--- | :--- | :--- | :--- | :--- |
| **ADB shell / 命令执行** | 实测可用：`adb -s <usb-serial> shell` 返回 `B3110`/Android 16；多 transport 时 CLI 默认选 USB（`internal/adb/adb.go` `ResolveDevice`） | 实测可用：拔线后 `adb devices` 仅剩 `127.0.0.1:15555`，shell 同输出（[GAPS_connectivity](handoff/GAPS_connectivity.md) OK-1；会话记录 DIGEST_antigravity agy_13） | 实测可用：三 transport 同机时 LAN `:5555` shell 正常；同网段 ICMP 均值 3.44 ms（GAPS P20/OK-1） | 实测可用：`ssh -o BatchMode=yes spacepro` 退出 0，`id` 为 `uid=2000(shell)`（GAPS OK-2/W02）；是 `/system/bin/sh` 而非 adbd shell 服务，命令面相同 |
| **APK 安装** | 实测可用：`adb install -r` 为当前装机主路径（2026-12-04 装机走 USB，GAPS P13）；耗时【待实测】 | 实测可用：7 款 APK 全部经无线安装；其中 57,353,154 B 的 Persona debug 包经 `127.0.0.1:15555` 安装成功（【会话记录】DIGEST_repos/DIGEST_antigravity）；耗时【待实测】 | 可用·有条件：同一 `adbd` 协议，能力等同 B；大 APK 吞吐受 Wi-Fi 链路影响，耗时【待实测】 | 受限（无 ADB 包服务）：不能 `adb install`；可先经 `cat` 管道把 APK 传到 `/data/local/tmp` 再 `pm install -r`，未做成套验收【待实测】 |
| **文件传输 push/pull** | 实测可用：`adb push/pull`；100 MB 计时与哈希【待实测】 | 实测可用（完整性）：两路 ADB pull 同一 pid 文件 MD5 一致（GAPS OK-1）；应用层 GazeDrop 14.9 MB ZIP / 2.9 MB PNG 双向 SHA-256 一致（GAPS P13/OK-12）；吞吐【待实测】 | 实测可用（完整性）：LAN 与 tailcat 双路 pull 同文件 MD5 一致（GAPS P12）；吞吐【待实测】；设备无 iperf，纯 TCP 吞吐从未测（GAPS P20） | 受限：sshd 无 SFTP 子系统、设备无 `scp`（【源码核对】`cmd/spacepro-sshd/main.go` 仅处理 session/direct-tcpip/tcpip-forward）；可用 `ssh ... 'cat >/path'` 管道或 `tar`  over ssh【待实测】；tailcat `files` 服务仅只读暴露 `/data/local/tmp` |
| **截图 / 录屏** | 实测可用：`adb exec-out screencap -p` 二进制安全；`spacepro xr capture-shot` 默认 pico-cli spatial、失败回退裸 screencap（`internal/xr/inspect_capture.go`）；`capture-video` 走 FLV+ffmpeg | 可用·有条件：无线采集产物丰富——历史 37 次空间截图经 `@picoxr/pico-cli` 产出，另有 7 个应用的 1920×1080 PNG 与 8 个 2560×1440@30 MP4 已用于 Release/PR（GAPS W01；37 是截图次数，不等于 37 张 1920×1080 成品）；但 CLI 端到端无真实执行记录，且双 transport 默认选 USB，无线须显式 `-s 127.0.0.1:15555`；2026-12-04 复核 mise shim `~/.local/share/mise/shims/pico-cli` 不存在，pico-cli 缺失时回退整帧 4160×2176 | 可用·有条件：同 B；`spacepro xr capture-shot` 可显式 `-s <headset-ip>:5555`；今日 QA 中 scrcpy 对照曾收到静帧（GAPS P03/W01） | 仅能取帧/拉文件：`ssh spacepro 'screencap -p' > shot.png`（screencap 输出到 stdout）可行但无 CLI 封装；录屏需设备端 `screenrecord` 后经 cat/adb 拉回【待实测】 |
| **屏幕投屏 HTTP-FLV（`:3342`）** | 实测可用：`spacepro cast flv-start --transport usb --local-port <p>` 自动建 `adb forward`；定型观测 4K@29.94–30.12 fps、15.1–15.3 Mbps、RTT≈16 ms（【会话记录】DIGEST_antigravity agy_08；29.94 fps/约 15 Mbps 亦见 [DEVELOPER_FIELD_NOTES](DEVELOPER_FIELD_NOTES.md) 与 [WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五） | 实测可用（生产主线）：`127.0.0.1:13342` 常驻桥；AGY#56 认可「走这个方案就对了」（GAPS P03）；OBS 实测 30.00 fps、单帧渲染 6.63 ms、输出丢帧 0（[PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §3.5） | 实测可用：PicoCast 在 `wlan0:3342` 原生提供 4K FLV（[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五 方式 A）；2026-12-04 凌晨媒体端点曾 404/`DEVICE_BUSY(-2)`/`ALREADY_ERROR(-4)`，系 PICO Connect/三屏会话互斥占用，非传输故障（GAPS P03） | 可借道：`ssh -L 13342:127.0.0.1:3342 spacepro` 把 FLV 端口映射到 Mac（direct-tcpip 已实现）；无专门工具封装，生产不推荐 |
| **SSH 登录与远程命令** | 可用·有条件：经 `adb forward tcp:2222 tcp:2222` + `ssh -p 2222 shell@127.0.0.1`；`spacepro wireless ssh --via usb` 自动建转发（`internal/wireless/connect.go`） | 实测可用：`ssh spacepro`（→127.0.0.1:12222）密钥免密，清环境后仍成功（GAPS OK-2）；`spacepro wireless ssh --json -- <cmd>` 可捕获 JSON 结果 | 实测可用：信任局域网直连 `ssh -p 2222 shell@<headset-ip>`（[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) Layer 3）；非签名进程可能遇 macOS 本地网络墙 | 本行即 D 路径本体：仅公钥认证；PTY 交互与管道回退；支持 `ssh -T`/批量命令；2026-12-04 复核 `ssh -o BatchMode=yes spacepro 'id'` 退出 0、`uid=2000(shell)`；1Password Agent 冲突的配置规避存在顺序陷阱——`spacepro.conf` 的 `IdentityAgent none` 被先匹配的 `10-1password.conf` `Host *` 覆盖（`ssh -G spacepro` 生效值仍为 1Password socket，GAPS W02），非交互脚本建议显式加 `-o IdentityAgent=none`（同日实测成功，[PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.4） |
| **端口正向转发（host→device，`-L`/`adb forward`）** | 实测可用：`adb forward tcp:<local> tcp:<remote>`（如 13343→3342、2222→2222）；`adb forward --list` 可查 | 实测可用：tailcat `forward` 本身即三条常驻正向映射；SSH `-L` 经 sshd direct-tcpip 可用（Runbook 阶段 4 有嵌套 SSH 冒烟） | 实测可用：`adb forward` 同样作用于 LAN transport | 实测能力具备：sshd 处理 `direct-tcpip`（`cmd/spacepro-sshd/main.go`）；`ssh -L` 任意设备侧端口 |
| **端口反向转发（device→host，`-R`/`adb reverse`）** | 可用但有高危坑：USB 上 `adb reverse` 会按远端端口键覆盖无线隧道的传输句柄为 `UsbFfs`，拔线即清空全部反向隧道（[PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.1）；**无线工作模式下禁止对 USB 串口绑 reverse** | 实测可用：`spacepro wireless up` 严格只在 `127.0.0.1:15555` 上绑 8 个伴侣 reverse；`wireless doctor` 扫描 `reverse --list` 中的 `UsbFfs` 并告警（`internal/wireless/bridge.go`） | 实测可用：在 `<headset-ip>:5555` transport 上 `adb reverse`；同样受 UsbFfs 覆盖规则约束（若 USB 也绑同端口） | 实测可用且最稳：sshd 支持 `tcpip-forward`/`cancel-tcpip-forward`，默认 `--gateway-ports=false` 只绑环回；`spacepro wireless up --tunnel-mode ssh-r` 或裸 `ssh -R` 完全绕开 adbd，USB 插拔零影响（[PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.1 铁律二；GAPS OK-2） |
| **麦克风 / 音频路径** | 控制面等价：可 `dumpsys audio`、`settings`、`spacepro system audio-doctor`；`scrcpy` 必须 `--no-audio` 否则劫持 `STREAM_MUSIC` 到 `remote_submix`（[PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §1.2） | 同 ADB 控制面；FLV 音频轨随 13342 流到达（定型方案在 OBS 静音该源，人声走 Mac 独立 USB 麦） | 同 B；FLV 音频随 LAN 流；Wi-Fi 抖动会表现为音频间隙（`sample-check --require-audio` 可量化） | 仅诊断面：可跑 `dumpsys audio`/日志；SSH 不承载实时音频；会议人声不经过本通道 |
| **日志 / 诊断采集** | 实测可用：`adb logcat`、`dumpsys`、`getprop`、`pm list`；shell 可读 logcat 与 `/sdcard`，`/data/data` 拒绝、`run-as` 仅限自装 debug 包（[BUILTIN_TOOLS_AND_ARCHITECTURE](BUILTIN_TOOLS_AND_ARCHITECTURE.md)、GAPS P18） | 同 ADB 协议，完全等价；`spacepro system support-bundle` 经 ADB 打包脱敏诊断 | 同 B | 可用·待实测：SSH 进程同为 shell UID 2000 且由 ADB shell 拉起，理论上具备同样日志组权限；Runbook 做 `logcat -d` 行数对照 |

### 3.1 矩阵读法与边界

- 矩阵只覆盖**开发控制与媒体采集通道**。PICO Connect（PICO 互联）的桌面虚拟屏/PCVR 串流走 `ps_server` 自有通道（现场观测为 USB CSP + LAN TCP 双通道，【会话记录】DIGEST_antigravity agy_00），其码率/帧率/音频不在本矩阵内，数据见 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 与 [research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md)。
- 「实测可用」多为能力底座复证（[GAPS_connectivity](handoff/GAPS_connectivity.md) OK-1–OK-12，2026-12-04 两轮独立只读复核），但**同一组六操作在四条路径上双模式成套留证尚未执行**（GAPS P13 缺口②）；矩阵中所有吞吐/耗时格以 Runbook 实测回填。

---

## 4. 逐能力核对要点与验证命令

### 4.1 ADB shell 与设备身份

四条路径中三条 ADB 路径的命令完全相同，只需替换 `-s` 目标：

```bash
# A. USB（序列号以 adb devices -l 实际输出为准，记录时脱敏为 PB3110****）
adb -s PB3110**** shell 'id; getprop ro.product.model; getprop ro.build.version.release'
# B. tailcat 回环
adb -s 127.0.0.1:15555 shell 'id; getprop ro.product.model; getprop ro.build.version.release'
# C. LAN 直连
adb connect <headset-ip>:5555
adb -s <headset-ip>:5555 shell 'id; getprop ro.product.model; getprop ro.build.version.release'
# D. SSH（常态别名走 tailcat 12222）
ssh -o BatchMode=yes -o ConnectTimeout=5 spacepro 'id; getprop ro.product.model; getprop ro.build.version.release'
# 或经 CLI（JSON Envelope，stdout 内为远程输出）
spacepro wireless ssh --json -- id
```

预期：ADB 三路与 SSH 均返回 `uid=2000(shell)`、`B3110`、Android 16（SDK 36）。`spacepro wireless ssh` 的 `--via` 支持 `auto|usb|lan`：`auto` 下若 Wi-Fi 状态无 IPv4 或当前设备 transport 为 usb，会自动建 `adb forward tcp:2222 tcp:2222` 走 USB 环回，否则走 LAN（【源码核对】`internal/wireless/connect.go`）。

延迟粗测（Mac 侧 Python，20 次 `adb shell true`，输出 min/p50/p95/max）：

```bash
python3 - "$T" <<'PY'
import subprocess, time, sys
t = sys.argv[1]
xs = []
for _ in range(20):
    s = time.perf_counter()
    subprocess.run(['adb', '-s', t, 'shell', 'true'], capture_output=True)
    xs.append((time.perf_counter() - s) * 1000)
xs.sort()
print(f"n={len(xs)} min={xs[0]:.1f} p50={xs[len(xs)//2]:.1f} p95={xs[int(len(xs)*0.95)]:.1f} max={xs[-1]:.1f} ms")
PY
```

网络层 RTT 另用 `ping -c 20 <headset-ip>`（LAN 路径）；tailcat 路径可用 `tailcat ping <peer-addr>`（对端地址在设备 `/data/local/tmp/.spacepro-ssh/tailcat.addr` 与 Mac `~/.config/spacepro/tailcat.addr`，权限 600，**内容是 bearer 秘密，禁止输出/提交**）。

### 4.2 APK 安装

```bash
# 三条 ADB 路径同一命令，仅换 -s；加 time 记录耗时
time adb -s "$T" install -r /path/to/smoke.apk
adb -s "$T" shell pm list packages | grep <smoke.package>
# CLI 侧载预检（16 KB 对齐等）
spacepro system preflight --apk /path/to/smoke.apk
# verify-apk 必须用 --package/--apk 成对参数（bin/spacepro 0.3.0 help 与 internal/system/verify_apk.go 核对；位置参数不是 APK 路径）
spacepro system verify-apk --package <smoke.package> --apk /path/to/smoke.apk --json
```

已有的无线安装强证据：Persona 57,353,154 B APK 经 `127.0.0.1:15555` 安装并完成真机视觉验收（【会话记录】DIGEST_antigravity）；7 款参赛 APK 全部无线安装（【会话记录】DIGEST_repos）。注意 [GAPS_connectivity](handoff/GAPS_connectivity.md) P13 指出装机台账 `install.jsonl` 无 transport 字段、2026-12-04 一次装机实际走 USB——Runbook 要求每次安装显式记录 transport 与耗时。SSH 路径的等价安装：

```bash
cat /path/to/smoke.apk | ssh spacepro 'cat > /data/local/tmp/smoke.apk'
ssh spacepro 'pm install -r /data/local/tmp/smoke.apk'
```

### 4.3 文件传输与完整性

```bash
# 100 MB 标准测试文件（macOS）
mkfile 100m /tmp/parity-100m.bin
shasum -a 256 /tmp/parity-100m.bin
# 推送（计时）→ 设备端哈希 → 拉回（计时）→ Mac 端哈希比对
time adb -s "$T" push /tmp/parity-100m.bin /data/local/tmp/parity-100m.bin
adb -s "$T" shell 'md5sum /data/local/tmp/parity-100m.bin'
time adb -s "$T" pull /data/local/tmp/parity-100m.bin /tmp/parity-pull.bin
md5 -q /tmp/parity-100m.bin && md5 -q /tmp/parity-pull.bin   # macOS；Linux 用 md5sum
```

已测的完整性证据是小文件：双路 ADB pull 同一 pid 文件 MD5 一致（GAPS OK-1/P12）；GazeDrop 应用层 14.9 MB ZIP 与 2.9 MB PNG 双向 SHA-256 一致（GAPS P13）。**100 MB 级吞吐、各路径 MB/s、大文件重传/中断恢复均为【待实测】**。头显无 `iperf3`，`spacepro wireless throughput`（Mac iperf3 服务端 + 设备静态 netbench）在 [GAPS_connectivity](handoff/GAPS_connectivity.md) P20 列为待实现，本 Runbook 用 `adb push/pull` 计时作为可复现的替代口径（注意 ADB 自身有协议开销，不等于纯 TCP 吞吐）。

SSH 无 SFTP 的替代：

```bash
# 上传（字节流）
cat /tmp/parity-100m.bin | ssh spacepro 'cat > /data/local/tmp/parity-ssh.bin'
ssh spacepro 'md5sum /data/local/tmp/parity-ssh.bin'
# 下载
ssh spacepro 'cat /data/local/tmp/parity-100m.bin' > /tmp/parity-ssh-pull.bin
```

### 4.4 截图与录屏

```bash
# 裸 screencap（所有 ADB 路径通用，二进制安全）
adb -s "$T" exec-out screencap -p > shot.png
# Kit CLI（显式无线 serial；pico-cli 缺失时自动回退 adb screencap，输出 backend 需看 JSON）
spacepro -s 127.0.0.1:15555 xr capture-shot --out shot-wireless.png --json
spacepro xr capture-video --duration 30 --out rec.mp4 --json   # FLV 主路径，依赖 13342 有流
# scrcpy 物理 VST 相机（硬性 --no-audio；或直接用封装好的 cast camera）
spacepro cast camera --camera-id 0 --camera-size 1920x1080 --camera-fps 30
```

已知漂移（[GAPS_connectivity](handoff/GAPS_connectivity.md) W01）：历史 37 张空间截图所用 `@picoxr/pico-cli`（mise shim）当前不存在，`capture-shot` 会静默回退裸 `screencap` 整帧（4160×2176）且忽略 `--spatial/--size`，JSON 中需核对后端。`xr capture-video` 当前源码默认 `--flv-url http://127.0.0.1:13342/test.flv?abr_pts=-800` 且 `--wake=true`（抓流前自动 POST `cast_initiative`，【源码核对】`internal/xr/inspect_capture.go` 与 CLI help）；但 2026-12-04 凌晨 QA 中媒体端点 404/会话互斥，且全会话日志无一次该 CLI 的真实端到端执行，窗口验收以 §8 的显式握手加 ffmpeg/sample-check 为准。设备侧残留媒体（2026-12-02 两个录屏约 31 MB、3 张截图）清理需授权。

截图格的产物校验（2026-12-04 只读实测）：头显休眠时 `adb exec-out screencap -p` 不返回图像，而是输出 50 字节文本 `Failed to take take screenshot. Capturing failed.`（设备端原文如此）；此时 `spacepro xr capture-shot --json` 仍返回 `ok:true`、`backend:"adb-screencap"`，并把这段文本写进 `--out` 指定的 `.png`。因此 Runbook 截图格必须先唤醒头显（`adb -s "$T" shell input keyevent KEYCODE_WAKEUP`，确认 `dumpsys power` 为 `Awake`），落盘后用 `file shot.png` 或校验 PNG 魔数 `89 50 4E 47` 与分辨率，不能只看 CLI 退出码/`ok` 字段；FLAG_SECURE 前台（如部分投屏/银行类画面）下裸 screencap 同样会失败，需改用 pico-cli spatial 或设备 `screenrecord` 路径。

### 4.5 屏幕投屏 / FLV（三条媒体路径）

三条路径的流地址与握手：

| 路径 | 握手/启动命令 | 拉流地址 |
| :--- | :--- | :--- |
| A USB | `spacepro cast flv-start --transport usb --local-port 13343 --skip-wake --json`（用 13343 而非默认 13342，避免与 tailcat 常驻 13342 冲突） | `http://127.0.0.1:13343/test.flv?abr_pts=-800` |
| B tailcat | 对 `http://127.0.0.1:13342/api/cast_initiative` 发 POST（body 见 [WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五），或 `spacepro cast flv-start` 后手工把 URL 指向 13342 | `http://127.0.0.1:13342/test.flv?abr_pts=-800` |
| C LAN | `spacepro cast flv-start --transport wifi --host <headset-ip> --skip-wake --json` | `http://<headset-ip>:3342/test.flv?abr_pts=-800` |

```bash
# 握手（成功返回 HTTP 200 {"code":0,"message":"success"}）
curl -sS -X POST "http://127.0.0.1:13342/api/cast_initiative" \
  -H "Content-Type: application/json" \
  -d '{"userAgent":"mozilla/5.0","browser":"Chrome","browserVersion":"158.0.0.0","osName":"mac","osVersion":"10.15.7","deviceName":"","platform":"Macintosh","clientHeight":1080,"clientWidth":1920,"isOnLine":true,"language":"zh-CN","timeInterval":16}'
# 媒体探针（只读，遇到第一个完整视频 tag 即 video_packet；404 返回 http_error）
spacepro cast flv-check --idle-url 'http://127.0.0.1:13342/test.flv?abr_pts=-800' --json
# 录 60 秒并做帧/音频验收（录制期间头显显示 examples/display-cadence 动态计数卡）
ffmpeg -y -i 'http://127.0.0.1:13342/test.flv?abr_pts=-800' -t 60 -c copy rec.mkv
ffprobe -v error -select_streams v:0 -show_entries stream=codec_name,width,height,r_frame_rate,avg_frame_rate,bit_rate -of default=noprint_wrappers=1 rec.mkv
spacepro cast sample-check --sample rec.mkv --min-size 1920x1080 --min-motion-fps 25 --require-audio --json
```

已测基线（【会话记录】DIGEST_antigravity agy_08，2026-12-02 定型会话）：PicoCast 正常态 `resolutionTier=UHD_4K`、编码 `29.94–30.12 fps`、实际码率 `15.1–15.3 Mbps`、RTT≈16 ms、state GOOD；OBS `GetStats` activeFps=30、平均单帧渲染 2.5–8.5 ms（另一次记录 6.63 ms）、CPU 约 1.1–1.3%、`outputSkippedFrames=0`；OBS Virtual Camera 3 秒 88 帧。仓库文档可交叉的数字：设备编码器心跳 `3840×2160 @ 约 29.94 fps`（[DEVELOPER_FIELD_NOTES](DEVELOPER_FIELD_NOTES.md)）、`3840×2160 @ 30fps、约 15 Mbps`（[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五）、OBS 读数 `30.00 fps / 单帧 6.63 ms / 零输出丢帧`（[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.5）。

互斥前提：PicoCast 单路独占；PICO Connect（`ps_server`）或 PDC 1.5.1 会话占用时返回 `code:-2 somebody playing` / `code:-4 retry`（[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五、[GAPS_connectivity](handoff/GAPS_connectivity.md) P03）。窗口开始前必须退出二者；`spacepro cast obs-doctor --strict` 可体检 OBS 锁、本地网络权限、33.0.3 崩溃守卫与互斥状态。macOS 本地网络权限可能只拦 OBS 不拦 curl（[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五.3）。

### 4.6 SSH 与端口转发

```bash
# 三条 SSH 底层选路
ssh -o BatchMode=yes spacepro 'id'                                   # B：tailcat 12222（常态）
ssh -o BatchMode=yes -p 2222 shell@<headset-ip> 'id'                 # C：LAN 直连
adb -s PB3110**** forward tcp:2222 tcp:2222 && \
  ssh -o BatchMode=yes -p 2222 shell@127.0.0.1 'id'                  # A：USB 环回
# SSH -L 冒烟：经 tailcat SSH 把设备自身 2222 映射到 Mac 12223，再嵌套 SSH
ssh -NT -L 12223:127.0.0.1:2222 spacepro &
ssh -p 12223 -o BatchMode=yes -o StrictHostKeyChecking=accept-new shell@127.0.0.1 'echo L_OK'
# SSH -R 冒烟：Mac 起临时 HTTP，经反向隧道在头显环回访问
python3 -m http.server 18080 --directory /tmp/parity-evidence &
ssh -NT -R 127.0.0.1:18080:127.0.0.1:18080 spacepro &
adb -s 127.0.0.1:15555 shell 'curl -s -m 5 http://127.0.0.1:18080/ | head -c 120'
```

> SSH 非交互选路备注（2026-12-04 复核）：本机 `~/.ssh/config.d/10-1password.conf` 的 `Host * IdentityAgent` 随 `Include config.d/*` 字典序先于 `spacepro.conf` 匹配，`ssh -G spacepro` 的生效 `identityagent` 是 1Password socket，`spacepro.conf` 里的 `IdentityAgent none` 不生效；上面的 `ssh -o BatchMode=yes spacepro` 当日实测退出 0。窗口中若遇 Agent 弹窗或 `too many authentication failures`，在 ssh 参数中加 `-o IdentityAgent=none`（已实测可直连）。

反向隧道的生产形态是 8 个伴侣端口或跳板机反连（[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) Layer 4；[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.1）。`spacepro wireless reverse-tunnel` 封装了 `adb reverse` 与出站 `ssh -R` 两种模式；`spacepro wireless up --confirm --tunnel-mode ssh-r` 可把整套伴侣反向端口切到 SSH 通道。

### 4.7 麦克风与音频路径

- **会议人声不经过本矩阵任何传输通道**：定型架构是桌面独立 USB 麦（如 BOYA CastMic S60）→ macOS 默认输入 → 会议软件；头显画面经 FLV→OBS→投影窗口共享，OBS 中**静音 FLV 媒体源**并取消会议「共享音频」，避免回声（[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五.5、[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.5）。
- **FLV 音频轨**随视频同路径传输，可用 `spacepro cast sample-check --require-audio` 检查活跃音频块与最长静音/缺失间隔（阈值：测试音高于 -50 dBFS、无 1 秒以上安静段）。真实双方会议音频签收（可懂度/卡顿/回声）仍未完成，属 [GAPS_connectivity](handoff/GAPS_connectivity.md) P02/U-3 的独立会议窗口。
- **抢麦缺陷与传输无关**：PICO Connect `ps_server` 在 USB 重插、无线重连、休眠唤醒或会话重建时都可能把 CoreAudio 默认输入切到「PICO 虚拟麦克风」并硬件静音外部 USB 麦（[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1）。缓解是 `spacepro mac audio-guard install --prefer-mic "BOYA" --fix-pico-settings --confirm`；一次受控恢复录音峰值 `0.013605`（【仓库实测】[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1）；守护模拟抢占自愈约 `0.35–0.4 s`、截至 2026-12-04 核查日志累计 253 次恢复（【会话记录】DIGEST_antigravity agy_13；这两个计数未写入 PITFALLS §1.1，属会话记录待仓内补证）。
- **scrcpy 音频铁律**：永远加 `--no-audio`（`spacepro cast camera` 已硬编码）；误触发后用 `spacepro system audio-doctor` 或 `adb shell dumpsys audio | grep -A15 STREAM_MUSIC` 检查路由。

### 4.8 日志与诊断

```bash
# 三路 ADB 日志可达性对照（行数应同量级，环形缓冲随时间变化）
for T in PB3110**** 127.0.0.1:15555 <headset-ip>:5555; do
  echo "== $T"; adb -s "$T" shell 'logcat -d -t 200 2>/dev/null | wc -l'
done
# SSH 通道日志可达性（Runbook 需确认与 adb shell 权限一致）
ssh spacepro 'logcat -d -t 200 2>/dev/null | wc -l'
# 一键只读综合体检与脱敏支持包
spacepro doctor --json
spacepro wireless doctor --json
spacepro system support-bundle   # 产物按 CLI 提示路径，注意脱敏后再归档
```

已知 CLI 缺陷：`spacepro wireless status` 的监听端口解析内联使用 gawk 专有 `strtonum`，设备 toybox awk 报 undefined function 且错误被吞，`listening_ports` 可能恒为 `null`（[GAPS_connectivity](handoff/GAPS_connectivity.md) P12；【源码核对】`internal/wireless/tls_status.go` 中 `/proc/net/tcp` 解析段）。2026-12-04 只读复现：设备 awk 对 `strtonum` 确报 `calling undefined function strtonum`，缺陷属实。替代核验：`adb shell 'cat /proc/net/tcp /proc/net/tcp6'` 手工转十六进制端口，或 `adb shell 'ss -ltn 2>/dev/null | grep -E "2222|3342|5555"'`；同日实测设备自带 `/system/bin/ss` 且该命令可列出 `*:2222`、`*:5555`（当时 PicoCast 无会话，`:3342` 未监听，属正常空闲态）。

---

## 5. 已测性能与延迟数据台账

> 口径提醒：Wi-Fi PHY 速率是协商链路速率，不是有效吞吐；RTT 多为小样本；除 FLV 源端心跳外，**没有任何一条传输路径的 ADB 吞吐基准**。下表所有数字在 Runbook 中按同条件复测。

| 指标 | 数值 | 测量条件 | 来源 | 证据等级 |
| :--- | :--- | :--- | :--- | :---: |
| tailcat 桥 LAN P2P 往返延迟 | 约 `6.96 ms` | 同局域网，tailcat 自动 UDP P2P 直连，`tailcat ping` | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.2；DIGEST_antigravity agy_13 | 仓库实测 |
| tailcat 早期中继延迟 | `366 ms` | 早期经 DERP 类中继（relay 区域记录为美西/法兰克福），桥后切 LAN 直连降至 6.96 ms | DIGEST_antigravity（agy_13） | 会话记录，待仓内补证 |
| 头显同网段 ICMP | 5 包平均 `3.44 ms` | 家庭 5 GHz 网络，唯一网络性能数据点 | [GAPS_connectivity](handoff/GAPS_connectivity.md) P20 | 仓库实测 |
| FLV 源端分辨率/帧率/码率 | `3840×2160 @ 29.94–30.12 fps`，`15.1–15.3 Mbps`，RTT≈16 ms | PicoCast 正常态 UHD_4K，2026-12-02 定型会话 | DIGEST_antigravity agy_08；帧率/码率交叉见 [DEVELOPER_FIELD_NOTES](DEVELOPER_FIELD_NOTES.md)、[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §五 | 仓库实测+会话记录 |
| OBS 接收渲染 | 30.00 fps、单帧 6.63 ms、输出丢帧 0；另次单帧 2.5–8.5 ms、CPU 1.1–1.3% | OBS 33.0.3 macOS，ffmpeg_source，`buffering_mb=1` | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.5；DIGEST_antigravity agy_08 | 仓库实测 |
| 官方 PICO Connect 码率上限 | 无线 H.264 最高 `600 Mbps`；USB 有线最高 `1000 Mbps`；单眼最高 `5184×5184` | 20.6.7 更新说明/发布会 1:07:54；上限口径非日常码率 | [WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §六；[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md)；[PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect) | 官方口径 |
| 头显 Wi-Fi 分链协商速率 | ch44(5220 MHz) ACTIVE：RSSI `-19~-23 dBm`，RX PHY `1441–2401`、TX `1297–2593 Mbps`（17 样本）；ch149 ACTIVE 但 RX/TX 恒 0 | 国行小米三频 Mesh、5 GHz 信道 44、MLO；`spacepro wireless status --wifi-only` | [GAPS_connectivity](handoff/GAPS_connectivity.md) P20；[WIRELESS_AND_NETWORKING](WIRELESS_AND_NETWORKING.md) §四 | 仓库实测 |
| 同 AP 其他客户端有效吞吐 | 可持续 `1.0–1.1 Gbps`；Windows MLO 四流 LAN iperf `1007–1042 Mbps`、重传 14.6% | 同 AP 旁证，非头显数据 | [GAPS_connectivity](handoff/GAPS_connectivity.md) P20/P21 | 仓库实测（旁证） |
| 第三方 Space Pro 串流延迟 | 300 Mbps HEVC 无线总延迟约 `22 ms`、解码约 `5 ms`；同视频称 Space Pro 约 `20 ms / 1–2 ms` | B 站「大神评测室」`BV1ci1vzvEH1` 屏摄实测，非本仓复测 | [research/claude-sweep/bili-space-pro.md](research/claude-sweep/bili-space-pro.md) 第 16/45 行 | 第三方视频口径，待复测 |
| USB 链路枚举速率 | ADB 传输稳定枚举记录为 USB `5 Gbps`；三屏 USB-C 档协商 `10 Gb/s`（非原生 DP Alt） | 2026-12-04 核查；三屏现场见 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) | [GAPS_connectivity](handoff/GAPS_connectivity.md) P11/P07 | 仓库实测 |
| USB 无线安装实证 | 57,353,154 B APK 经 `127.0.0.1:15555` 安装成功；7 款 APK 全无线安装 | 2026-12-03/04 QA | DIGEST_antigravity/DIGEST_repos | 会话记录 |
| 文件完整性 | 双路 pull 同文件 MD5 一致；GazeDrop 14.9 MB ZIP/2.9 MB PNG 双向 SHA-256 一致 | 2026-12-04 只读核查 | [GAPS_connectivity](handoff/GAPS_connectivity.md) OK-1/P13/OK-12 | 仓库实测 |
| 三屏桌面流实际编码码率 | 配置 H.265 主屏 49.152 Mb/s@30、两虚拟屏各 147.456 Mb/s@90；静态办公实际产出 2.10/0.24/0.30 Mb/s（降帧）；动态一路 67.8 fps/2.599 Mb/s、主动丢帧 144 | Mac 端 PICO Connect 遥测 | [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)；[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) | 仓库实测 |
| ADB push/pull 吞吐（四路径） | 无数据 | — | — | **待实测（Runbook）** |
| `adb install` 耗时（USB vs 无线） | 无带 transport 字段的计时 | — | [GAPS_connectivity](handoff/GAPS_connectivity.md) P13 | **待实测（Runbook）** |
| SSH 会话延迟/吞吐、SSH 传文件 | 仅登录成功与 uid 证据 | — | GAPS OK-2/W02 | **待实测（Runbook）** |
| 弱网/断连恢复时间、冷重启后守护恢复 | 无记录 | — | [GAPS_connectivity](handoff/GAPS_connectivity.md) P13/P15 | **待实测（扩展窗口）** |

学术与工程参考基准（非本机实测，用于设定判据）：真实 HEVC 4K60 流量仿真中可接受阈值为帧丢失率 ≤1%、视频帧往返 VF-RTT ≤33 ms、运动到光子 <50 ms（arXiv:2601.16950）；ALVR 官方建议起点 30 Mbit/s CBR、PC 有线 + 5 GHz/160 MHz（[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 引 arXiv:2407.05802、ALVR Wiki）。

---

## 6. 已知不对等点与坑位清单

| # | 坑/差异 | 影响路径 | 机理 | 规避与验证 | 来源 |
| :-- | :--- | :--- | :--- | :--- | :--- |
| 1 | UsbFfs reverse 覆盖 | A 与 B/C 并存时 | `adbd` 反向隧道按远端端口为键，USB `reverse` 把同端口句柄覆盖为 UsbFfs；拔线内核关闭描述符，8 个伴侣 reverse 全清 | 无线工作时只对 `127.0.0.1:15555` 绑 reverse；`adb -s 127.0.0.1:15555 reverse --list` 不得含 `UsbFfs`；或用 `--tunnel-mode ssh-r` | [PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.1；GAPS P12 |
| 2 | macOS 本地网络隐私墙 | C（LAN 直连） | 缺 `NSLocalNetworkUsageDescription` 的进程连 RFC1918 地址被静默 `No route to host`，且可能不出现在授权列表 | 改用 B 回环（只连 127.0.0.1，macOS 永远放行）；OBS 需在系统设置→隐私与安全性→本地网络单独授权并重启 | [PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.2；[WIRELESS](WIRELESS_AND_NETWORKING.md) §五.3 |
| 3 | 双 transport 默认选 USB | 全部 CLI 操作 | `ResolveDevice` 在 USB 与 Wi-Fi 同时在线且各一个时确定性返回 USB | 无线脚本显式 `-s 127.0.0.1:15555` 或 `ADB_SERIAL`；多设备时 CLI 报 MULTIPLE_DEVICES 并要求 `-s` | 【源码核对】`internal/adb/adb.go` |
| 4 | 2.4 GHz 降频 / DFS / AWDL 60 秒卡顿 | C 与 B 的底层 Wi-Fi（tailcat 走同一无线链路） | 双频合一踢到 2.4G（观测 137–258 Mbps）；DFS 雷达退避；macOS AWDL 约 60 秒跳 ch149/44 扫描 | 路由器拆独立 5/6G SSID、锁非 DFS 信道（36–48 或 149–161）；`spacepro wireless status --wifi-only` 复核；游戏窗口可临时 `sudo ifconfig awdl0 down`（会断 Watch 解锁/AirDrop，结束恢复） | [PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.5；GAPS P20 |
| 5 | 重启后 Layer 1 复位、设备守护不自启 | B/C/D | 锁机固件拒绝持久化 `persist.adb.tcp.port`；sshd/tailcat 为 setsid/nohup 进程，无 init.rc/guard | 重启后插 USB 3 秒跑 `make wireless-bootstrap` 或 `spacepro wireless up --confirm`；设备 guard/Mac doctor LaunchAgent 为 P15 待实现 | [WIRELESS](WIRELESS_AND_NETWORKING.md) Layer 1/3/4；GAPS P15 |
| 6 | Phantom Process Killer | B/D 设备端守护 | Android 16 默认全局幽灵子进程上限 32，超限 SIGKILL | `spacepro system phantom-fix --confirm`（设 `max_phantom_processes=2147483647` 并关监控）；OTA 后复核 | [PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.3；[WIRELESS](WIRELESS_AND_NETWORKING.md) 第三节 |
| 7 | 1Password SSH Agent 劫持非交互 SSH | D | `config.d/10-1password.conf` 的 `Host *` 全局 `IdentityAgent` 随 `Include config.d/*` 字典序先于 `spacepro.conf` 匹配，OpenSSH first-value-wins 使后者的 `IdentityAgent none` 不生效（2026-12-04 `ssh -G spacepro` 实测生效值仍是 1Password socket）；脚本可能卡弹窗或 `too many authentication failures` | 命令行显式 `ssh -o IdentityAgent=none ...`（2026-12-04 实测 BatchMode 登录成功）；或把 `Host spacepro` 段放到 `~/.ssh/config` 中 `Include config.d/*` 之前、或将文件改名为 `00-spacepro.conf`；`IdentitiesOnly yes`/`UseKeychain yes` 实际生效；`wireless doctor` 的 `ssh_config_1password_guard` 只查文件子串会报假绿，需以 `ssh -G spacepro` 生效值为准 | [PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §2.4；GAPS W02；2026-12-04 `ssh -G`/`ssh` 只读复核 |
| 8 | Layer 2 TLS 无线调试未闭环 | C2 | 本固件设置入口折叠且 Intent 探测无 Activity；配对码需头显 UI | 窗口内按 U-4 走 `probe-settings --launch` + 头显配对 + `adb pair`；在此之前 C 路径只有 Layer 1 明文 5555 | GAPS P12/U-4；[WIRELESS](WIRELESS_AND_NETWORKING.md) Layer 2 |
| 9 | PicoCast/PDC/PICO Connect 互斥 | 媒体三路径 | 同一串流句柄单路独占，占用时 FLV 404/DEVICE_BUSY | 投屏窗口前退出 PICO Connect 与 PDC；`cast obs-doctor --strict` 查互斥 | [WIRELESS](WIRELESS_AND_NETWORKING.md) §五.5；GAPS P03/P04 |
| 10 | `wireless status` 端口列表缺陷 | 诊断 | 设备 toybox awk 无 `strtonum`，`listening_ports` 恒 null 且错误被吞 | 用 `/proc/net/tcp` 手工转换或 `ss`（待实测）；以 `ps -A | grep` 与端口拨号为准 | GAPS P12；【源码核对】`tls_status.go` |
| 11 | 设备 sshd 版本漂移 | D | 真机运行的是旧 v0.2.0 dirty 构建（哈希与 v0.3.0 资产不同、尺寸相同） | 窗口记录 `ssh spacepro` 行为；后续按 W02 重部署并做 SHA 钉扎与 `ssh -T` 验证 | GAPS W02/P15 |
| 12 | GazeDrop 9499 LAN 不可达 | C 上的应用层传输 | 设备 `*:9499` LISTEN 但 Mac 经 LAN IP 连不通（绑定接口/AP 隔离/防火墙未定位） | 应用层传输优先在同桥环境或经其自身 tunnel 命令；排查见 GAPS P25 | GAPS P25 |

---

## 7. 条件推荐：什么场景用哪条路径

| 场景 | 首选 | 备选 | 不推荐/注意 |
| :--- | :--- | :--- | :--- |
| Agent 日常 shell、`pm`、日志、跑探针（头显戴在头上、拔线办公） | **B tailcat 回环**：`-s 127.0.0.1:15555` + `ssh spacepro` | C LAN `:5555`（桥未起时） | 不要在双 transport 下省略 `-s`，CLI 会选 USB |
| 首次接管 / 全新 Mac / 重启后恢复无线 | **A USB 3 秒引导**：`make wireless-bootstrap` 或 `spacepro wireless bridge-install && spacepro wireless up` | 头显 UI 配对 Layer 2（本固件未闭环） | 纯充电线不行；需全功能数据线并在头显点授权 |
| 大文件、APK 批量安装、关键构建产物推送 | **A USB**（确定性、不受 Wi-Fi 波动影响） | B 无线（57 MB APK 有成功实证；100 MB 吞吐待 Runbook 数据） | 弱网/2.4G 环境不要用 C 传大文件 |
| 飞书会议/直播投屏 4K30 | **B**：`127.0.0.1:13342` FLV → OBS 推荐场景 → 共享 OBS 投影窗口 | A USB 环回（Runbook 用 13343）做 A/B 与无线劣化兜底；C LAN 直连用于排查 | 不要用 OBS Virtual Camera 做人像共享（压缩到 360–540p + 镜像）；不要开光流插帧；OBS 33.0.3 禁调 `SetVideoSettings` |
| 高码率 PCVR / 比赛级串流（追求 600/1000 Mbps、60/90 fps） | **PICO Connect 自有通道 + USB 有线**（官方有线 1000 上限）或干净 5 GHz/160 MHz 无线 | 退出三屏后试验 PDC 60 fps profile（T29，与 ps_server 互斥，需窗口） | 本矩阵的 FLV 网页路径固定约 30 fps，不是 PCVR 高码率路径；国行 6 GHz 不可用（[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md)） |
| 跨网、酒店/访客 Wi-Fi（AP 隔离、UDP 封锁） | **B tailcat P2P**（NAT 穿透，零 VpnService，与 FlClash 共存） | D 头显出站 `ssh -R` 反连跳板机（绑定 127.0.0.1、密钥限权） | C LAN ADB 在隔离网络完全不可用；不要在公共 Wi-Fi 裸暴露 `:2222` |
| 伴侣服务端口打通（OpenLark/Persona/Buffin 等 8 端口） | `spacepro wireless up`（adb reverse on 15555） | `spacepro wireless up --tunnel-mode ssh-r`（USB 插拔零影响） | 严禁对 USB serial 重复 `adb reverse`（坑 #1） |
| 会议麦克风 | Mac 独立 USB 麦（S60）+ `spacepro mac audio-guard` | 头显阵列麦（经会议软件直接选） | 不要让蓝牙耳机做输入（HFP 16 kHz 塌陷）；不要用 scrcpy 音频 |
| 截图/录屏取证 | `spacepro xr capture-shot/capture-video` 并核对后端；无线显式 `-s 127.0.0.1:15555` | `adb exec-out screencap -p` + 设备 `screenrecord` 拉回 | pico-cli 缺失时 spatial 参数不生效，不得冒充空间截图（W01） |
| 弱网演练/断网验收 | A USB 作为对照基线 | 路由器限速/断 Wi-Fi 后观察 B/C 恢复 | 网络变更需用户授权与备份（GAPS P20） |
| 有线接 Mac 做三虚拟屏办公 | USB-C 数据档 + PICO Connect（实测三块 3840×2160@90，USB 协商 10 Gb/s） | 官方坞 USB-C 全功能档 | 坞 HDMI 档实测锁 4K25/30（HDMI 1.4 EDID 画像），4K60/DP_IN 矩阵待 P07 窗口；详见 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) |

---

## 8. 30–45 分钟 Parity 验收 Runbook（用户窗口）

> 对应 [GAPS_connectivity](handoff/GAPS_connectivity.md) P13 补做方案③与 U-5。建议由持有设备上下文的执行者（Codex 主会话或授权 QA 泳道）操作，用户提供窗口并在需要头显 UI/授权时在场。所有 mutating 步骤（install、`adb reboot` 不在核心流程、清理）以本窗口授权为限。

### 8.1 窗口前提（约 2 分钟确认）

- 头显空闲、电量 >30% 或接 PD；**退出 PICO Connect 与 PDC 1.5.1**（避免 PicoCast/串流句柄互斥）；截图/录屏格开始前唤醒头显（`adb shell input keyevent KEYCODE_WAKEUP`，`dumpsys power | grep mWakefulness` 为 `Awake`）——休眠态裸 `screencap` 只返回 50 字节失败文本，CLI 仍可能报 `ok:true`（见 §4.4）。
- Mac 与头显在同一 5 GHz Wi-Fi（LAN 阶段需要）；全功能 USB-C 线在手。
- Mac 具备 `adb`、`ffmpeg`、`python3`、`ssh`、`spacepro`（用主工作树 `bin/spacepro` 或已安装 v0.3.0+；先 `spacepro --version`）。
- 头显中准备动态画面：仓库 [`examples/display-cadence/index.html`](../examples/display-cadence/index.html) 经任意静态 HTTP 服务在头显浏览器打开全屏动态计数卡（或播放已知动态视频），供帧率验收。
- 准备一个小体积 debug APK 作为安装冒烟包（记录包名与版本）。

### 8.2 时间轴

| 时间 | 阶段 | 路径 | 核心产出 |
| :--- | :--- | :--- | :--- |
| 0–5 min | 0. 基线与证据目录 | 全部 | doctor/status JSON、`adb devices -l`、100 MB 测试文件与哈希 |
| 5–12 min | 1. USB 六能力探针 | A | shell 延迟分位、push/pull 吞吐+哈希、install 计时、截图、60 s FLV 验收 |
| 12–20 min | 2. tailcat 回环六能力 | B | 同上 + `ssh spacepro` + 13342 FLV |
| 20–28 min | 3. LAN ADB 六能力与网络指标 | C | 同上 + ping、Wi-Fi MLO 快照、LAN 吞吐 |
| 28–35 min | 4. SSH 选路、`-L/-R`、日志/音频对照 | D | 三条 SSH 底层、转发冒烟、logcat 行数、audio 体检 |
| 35–40 min | 5. 物理拔线终验 | B/C | 拔线后 devices/shell/SSH/FLV 冒烟、reverse 无 UsbFfs |
| 40–45 min | 6. 脱敏归档与矩阵回填 | — | parity 报告 + 证据 manifest + zero-leak |

### 8.3 阶段 0：基线（0–5 min）

```bash
SB=spacepro                      # 或 /abs/path/to/pico-space-pro-kit/bin/spacepro
EVD=/tmp/parity-evidence-$(date +%Y%m%d-%H%M); mkdir -p "$EVD"
adb devices -l | tee "$EVD/00-adb-devices.txt"
$SB --version | tee "$EVD/00-version.txt"
$SB doctor --json > "$EVD/01-doctor.json"
$SB wireless doctor --json > "$EVD/02-wireless-doctor.json"
$SB wireless status --wifi-only --json > "$EVD/03-wifi.json"
for p in 15555 12222 13342; do nc -G 2 -z 127.0.0.1 "$p" && echo "loopback $p open"; done | tee "$EVD/04-ports.txt"
mkfile 100m "$EVD/parity-100m.bin"
shasum -a 256 "$EVD/parity-100m.bin" | tee "$EVD/parity-100m.sha256"
```

若 `15555/12222/13342` 未监听：先插 USB 运行 `$SB wireless up --confirm`（已部署环境通常 LaunchAgent 自启；doctor 会指出 LaunchAgent/配置/端口哪一项异常）。记录 `adb devices -l` 中 USB 序列号，后续命令用 `USB_SERIAL` 变量，证据归档时替换为 `PB3110****`。

### 8.4 阶段 1：USB 路径 A（5–12 min）

```bash
T="$USB_SERIAL"
adb -s "$T" shell 'id; getprop ro.product.model; getprop ro.build.version.release' | tee "$EVD/A-shell.txt"
adb -s "$T" shell 'pm list packages | wc -l' | tee "$EVD/A-pm-count.txt"
# 20 次 shell 往返延迟（用 §4.1 的 Python 片段，参数 "$T"）→ 存 A-latency.txt
time adb -s "$T" push "$EVD/parity-100m.bin" /data/local/tmp/parity-100m.bin 2>&1 | tee "$EVD/A-push.txt"
adb -s "$T" shell 'md5sum /data/local/tmp/parity-100m.bin' | tee "$EVD/A-device-md5.txt"
time adb -s "$T" pull /data/local/tmp/parity-100m.bin "$EVD/A-pull.bin" 2>&1 | tee "$EVD/A-pull.txt"
md5 -q "$EVD/parity-100m.bin"; md5 -q "$EVD/A-pull.bin" | tee "$EVD/A-mac-md5.txt"
time adb -s "$T" install -r /path/to/smoke.apk 2>&1 | tee "$EVD/A-install.txt"
adb -s "$T" exec-out screencap -p > "$EVD/A-shot.png"
file "$EVD/A-shot.png"   # 必须识别为 PNG 且分辨率正常；若只有 50 字节 "Capturing failed" 文本，先唤醒头显再重拍（见 §4.4）
$SB -s "$T" cast flv-start --transport usb --local-port 13343 --skip-wake --json | tee "$EVD/A-flv-start.json"
$SB cast flv-check --idle-url 'http://127.0.0.1:13343/test.flv?abr_pts=-800' --json | tee "$EVD/A-flv-check.json"
ffmpeg -y -i 'http://127.0.0.1:13343/test.flv?abr_pts=-800' -t 60 -c copy "$EVD/A-flv-60s.mkv" 2> "$EVD/A-ffmpeg.log"
ffprobe -v error -select_streams v:0 -show_entries stream=codec_name,width,height,r_frame_rate,avg_frame_rate,bit_rate -of default=noprint_wrappers=1 "$EVD/A-flv-60s.mkv" | tee "$EVD/A-ffprobe.txt"
$SB cast sample-check --sample "$EVD/A-flv-60s.mkv" --min-size 1920x1080 --min-motion-fps 25 --json | tee "$EVD/A-sample-check.json"
```

记录 push/pull 有效 MB/s（`100 / 耗时秒`）与哈希一致性。若 `sample-check --require-audio` 因无测试音源失败，去掉 `--require-audio` 先完成视频格，音频格在阶段 4 或会议窗口补。

### 8.5 阶段 2：tailcat 回环路径 B（12–20 min）

```bash
adb connect 127.0.0.1:15555
adb devices -l | tee "$EVD/B-devices.txt"
T=127.0.0.1:15555
# 重复阶段 1 的 shell 身份/pm 计数/延迟/push/pull+哈希/install/截图（截图改用）：
$SB -s "$T" xr capture-shot --out "$EVD/B-shot.png" --json | tee "$EVD/B-shot.json"
file "$EVD/B-shot.png"   # 核对 backend 字段与真实 PNG 分辨率；CLI 在回退失败时仍可能 ok:true（见 §4.4）
# SSH 本体
ssh -o BatchMode=yes -o ConnectTimeout=5 spacepro 'id; getprop ro.product.model' | tee "$EVD/B-ssh.txt"
$SB wireless ssh --json -- id | tee "$EVD/B-wireless-ssh.json"
# FLV 走常驻 13342：握手 → 60 s 抓流 → ffprobe → sample-check（文件名前缀 B-）
curl -sS -X POST "http://127.0.0.1:13342/api/cast_initiative" -H 'Content-Type: application/json' \
  -d '{"userAgent":"mozilla/5.0","browser":"Chrome","browserVersion":"158.0.0.0","osName":"mac","osVersion":"10.15.7","deviceName":"","platform":"Macintosh","clientHeight":1080,"clientWidth":1920,"isOnLine":true,"language":"zh-CN","timeInterval":16}' \
  | tee "$EVD/B-cast-init.json"
```

随后对 `http://127.0.0.1:13342/test.flv?abr_pts=-800` 执行与阶段 1 相同的 ffmpeg/ffprobe/sample-check。若握手返回 `-2/-4`，确认 PICO Connect/PDC 已退出且无其他观看者，等待 10 s 重试一次；仍失败则记录为互斥占用并继续后续阶段（媒体格以 USB/LAN 结果为准）。

### 8.6 阶段 3：LAN ADB 路径 C（20–28 min）

```bash
HIP="$(adb -s 127.0.0.1:15555 shell "ip -4 -o addr show wlan0 | awk '{split(\$4,a,\"/\"); print a[1]; exit}'" | tr -d '\r')"
echo "headset LAN IPv4 recorded (mask in evidence): $HIP"
adb connect "$HIP:5555"
T="$HIP:5555"
ping -c 20 "$HIP" | tee "$EVD/C-ping.txt"
$SB wireless status --wifi-only --json > "$EVD/C-wifi.json"
# 重复 shell/pm/延迟/push/pull+哈希/install/截图（前缀 C-）
# LAN FLV：
$SB -s "$T" cast flv-start --transport wifi --host "$HIP" --skip-wake --json | tee "$EVD/C-flv-start.json"
# 对 http://$HIP:3342/test.flv?abr_pts=-800 做 60 s 抓流与验收（前缀 C-）
```

本阶段重点产出**第一条头显相关的受控无线吞吐数据**：记录 100 MB push/pull 耗时与 MB/s、ping 丢包/RTT 分位、Wi-Fi 频段/信道/PHY/RSSI（`C-wifi.json`）。若 `adb connect` 失败或 ping 不通，按 AP 隔离/macOS 本地网络权限排查，并在报告中记 C 路径为环境阻塞（B 路径不受影响）。

### 8.7 阶段 4：SSH、转发、日志、音频（28–35 min）

```bash
# D 的三条底层选路（命令见 §4.6），输出存 D-ssh-usb.txt / D-ssh-lan.txt / D-ssh-tailcat.txt
# -L 嵌套冒烟、-R + Mac HTTP 冒烟（§4.6），输出存 D-forward-L.txt / D-forward-R.txt
# 隧道清单与 UsbFfs 扫描
adb -s "$USB_SERIAL" forward --list | tee "$EVD/D-forward-list-usb.txt"
adb -s 127.0.0.1:15555 reverse --list | tee "$EVD/D-reverse-tailcat.txt"
adb -s "$HIP:5555" reverse --list | tee "$EVD/D-reverse-lan.txt"
$SB wireless doctor --json > "$EVD/D-wireless-doctor-after.json"
# 日志可达性对照（§4.8）→ D-logcat-*.txt
# 音频路由体检
$SB system audio-doctor | tee "$EVD/D-audio-doctor.txt"
adb -s 127.0.0.1:15555 shell 'dumpsys audio | grep -E "STREAM_MUSIC|Muted" | head -20' | tee "$EVD/D-audio-route.txt"
```

若 `-R` 冒烟中设备无 `curl`，改用 `adb shell 'toybox nc 127.0.0.1 18080'` 或直接以 `ssh -R` 建立成功 + Mac 侧 HTTP 日志看到来自隧道的请求作为通过证据。

### 8.8 阶段 5：物理拔线终验（35–40 min，对应 U-5）

拔掉 USB-C 线，等待约 3 s：

```bash
adb devices -l | tee "$EVD/E-devices-after-unplug.txt"
adb -s 127.0.0.1:15555 shell 'id; getprop ro.product.model' | tee "$EVD/E-shell-b.txt"
ssh -o BatchMode=yes -o ConnectTimeout=5 spacepro 'echo SSH_AFTER_UNPLUG_OK' | tee "$EVD/E-ssh.txt"
curl -sS -X POST "http://127.0.0.1:13342/api/cast_initiative" -H 'Content-Type: application/json' \
  -d '{"userAgent":"mozilla/5.0","browser":"Chrome","browserVersion":"158.0.0.0","osName":"mac","osVersion":"10.15.7","deviceName":"","platform":"Macintosh","clientHeight":1080,"clientWidth":1920,"isOnLine":true,"language":"zh-CN","timeInterval":16}' > "$EVD/E-cast-init.json"
ffmpeg -y -i 'http://127.0.0.1:13342/test.flv?abr_pts=-800' -t 10 -c copy "$EVD/E-flv-10s.mkv" 2> "$EVD/E-ffmpeg.log"
adb -s 127.0.0.1:15555 reverse --list | tee "$EVD/E-reverse-after-unplug.txt"
```

通过标准：`adb devices` 中 USB transport 消失、`127.0.0.1:15555`（和/或 `<headset-ip>:5555`）仍为 `device`；shell、SSH、10 s FLV 抓流三项冒烟成功；`reverse --list` 无 `UsbFfs` 行。这是 [GAPS_connectivity](handoff/GAPS_connectivity.md) P12 缺口⑥「物理拔线终验无仓库留证」的补齐。

### 8.9 阶段 6：归档与回填（40–45 min）

1. 原始输出留在仓库外 `$EVD`；逐文件脱敏：真实序列号 → `PB3110****`、真实 IPv4/100.x → `<headset-ip>`/`<private-ip>`、删除任何密钥/地址文件内容（`tailcat.addr` 不采集内容）。
2. 按下表生成 `parity-report.md`，把本文 §3 矩阵的【待实测】格改为实测值并注明证据文件名；脱敏后的 JSON 摘要与报告可入仓 `docs/evidence/parity-<YYYYMMDD>/`（只放摘要/清单，不放 100 MB 测试文件与视频）。
3. 在 kit 仓运行 `bash scripts/zero-leak-audit.sh`（或对证据目录执行同等正则：`PB3110[A-Z0-9]{6,}`、RFC1918、CGNAT、token、私钥）。
4. 清理设备端测试文件与冒烟包（窗口授权范围内）：`adb -s "$T" shell rm /data/local/tmp/parity-100m.bin`、`adb uninstall <smoke.package>`；Mac 侧临时 HTTP 服务与后台 ssh 进程确认已退出。

**记录模板（每能力一行）**：

| 能力 | 路径 | 结果(PASS/FAIL/BLOCKED) | 关键数值 | 耗时/吞吐 | 哈希一致 | 证据文件 | 备注（命令/错误） |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| shell | A/B/C/D |  | p50/p95 ms、uid、型号 |  | — |  |  |
| install | A/B/C |  | APK 字节数 | 秒 | 包名/版本 |  |  |
| push/pull | A/B/C |  | 100 MB | MB/s | MD5/SHA |  |  |
| 截图 | A/B/C |  | PNG 分辨率/字节 |  | — |  | 后端是 pico-cli 还是 adb 回退 |
| FLV | A/B/C |  | 分辨率/fps/码率 | 抓流时长 | sample-check 结论 |  | motion-fps、音频块 |
| SSH | D（三底层） |  | 退出码/uid |  | — |  |  |
| -L/-R | D |  | 冒烟回显 |  | — |  |  |
| reverse 清单 | A/B/C |  | 是否含 UsbFfs |  | — |  |  |
| logcat | A/B/C/D |  | 行数 |  | — |  | SSH 权限是否一致 |
| 拔线终验 | B/C |  | 四项冒烟 |  | — |  |  |

**整体通过判据**：① 四路径 shell 身份一致；② 三条 ADB 路径 100 MB 双向哈希一致且都有吞吐数值；③ 冒烟 APK 在 USB 与至少一条无线路径安装成功；④ 三条媒体路径均取得 ≥1920×1080、平均帧率 ≥29 的 60 s 录制，动态卡 `sample-check --min-motion-fps 25` 通过；⑤ SSH BatchMode、`-L`、`-R` 冒烟全部成功；⑥ 拔线后无线三项冒烟通过且无 UsbFfs；⑦ 证据通过零泄漏扫描。任一 FAIL/BLOCKED 不阻塞其余项，但必须在报告中保留命令与原始错误，并回流 [GAPS_connectivity](handoff/GAPS_connectivity.md) P13 与 [MASTER_BACKLOG](handoff/MASTER_BACKLOG.md) T27。

### 8.10 可选扩展（需额外窗口或授权）

- **弱网/断连恢复**：用 macOS 网络条件器或路由器限速/丢包、关 Wi-Fi/切 AP，记录 B/C 重连时间与 `spacepro wireless up` 幂等恢复行为（GAPS P13 缺口③）；网络变更先备份路由器配置。
- **冷重启恢复**：授权 `adb reboot`，计时到 `spacepro-sshd`/`tailcat` 进程与三端口恢复，验证无自启缺口与一行拉起 SOP（GAPS P15、U-12 同类流程）。
- **Layer 2 闭环**：头显 UI 打开无线调试、配对码、`adb pair`，回填 C2 列（U-4）。
- **受控吞吐**：实现/运行 `spacepro wireless throughput`（Mac iperf3 服务端 + 设备静态 bench，TCP 单/四流 + 600 Mbps UDP），替换 ADB 计时口径（GAPS P20）。
- **真人会议音频签收**：与 P02/P03 合并的 30–45 分钟会议窗口，第二参会端确认画面/声音/方向（U-1/U-3）。

---

## 9. 待实现命令：`spacepro wireless parity-check` 规格草案

[GAPS_connectivity](handoff/GAPS_connectivity.md) P13 设想的一键探针当前**不存在**（2026-12-04 核对 `internal/wireless/` 命令注册与 CLI help；[CLI_PROPOSALS](handoff/CLI_PROPOSALS.md) P1-16~20 提议的 `pair/reconcile/watch` 也未实现）。本 Runbook 即其手工规格，建议实现时对齐：

- 标志：`--transports usb,tailcat,lan,ssh`（默认全跑）、`--size-mb 64`、`--duration-sec 60`、`--with-install <apk>`（默认不安装，只读+临时文件）、`--out <dir>`、`--json`（Envelope）+ 人类 Markdown 矩阵。
- 设备选择：复用 `adb.ResolveClient`；检测到多 transport 时按目标路径显式 pin serial（USB 序列号 / `127.0.0.1:15555` / `<ip>:5555`），禁止依赖「默认选 USB」。
- 每路径探针：shell 身份与 20 次延迟分位；`pm list packages` 计数；固定大小文件 push→设备哈希→pull→Mac 哈希与计时；可选 install 计时；截图字节数与后端标注；FLV 握手 + 限时抓流 + ffprobe 关键字段 + 调用 `cast sample-check`；SSH BatchMode 与 `-L/-R` 环回冒烟；`reverse --list` 的 UsbFfs 扫描；`logcat -d` 可达性。
- 安全：只读探针默认不做 `install/settings put/reboot`；测试文件放 `/data/local/tmp` 并在结束清理；输出默认走 CLI 既有 redaction（序列号/IP），证据文件再跑 zero-leak。
- 产物：JSON 数据卡（每能力 status/数值/耗时/哈希/错误码）+ Markdown 矩阵，可直接回填本文 §3 与 `docs/evidence/`。

---

## 10. 来源索引

**本仓文档（相对链接）**

- [WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md)：四层无线持久化架构、端口矩阵、Layer 1/2/3/4 命令、OBS 4K FLV 定型、官方规格与 600/1000 Mbps 口径、Wi-Fi MLO 读数。
- [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md)：§1.1 抢麦与 audio-guard、§1.2 音频陷阱与 scrcpy、§2.1 UsbFfs、§2.2 本地网络墙与 6.96 ms、§2.3 Phantom、§2.4 1Password SSH、§2.5 Wi-Fi/DFS/AWDL、§3.5 投屏/OBS/互斥。
- [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md)：P13（本任务来源与补做方案）、P12（Layer 2 否定与 awk 缺陷）、P15（tailcat/LaunchAgent 现状）、P20/P21（Wi-Fi 实测与吞吐缺口）、OK-1–OK-12、U-4/U-5。
- [handoff/MASTER_BACKLOG.md](handoff/MASTER_BACKLOG.md)：T27（stream doctor/bench）、T29（60 fps）、T31（Wi-Fi 7）、T33（会议/直播）、T34（麦克风）、T35（FlClash/Tailscale）、T61（端口契约）。
- [DEVELOPER_FIELD_NOTES.md](DEVELOPER_FIELD_NOTES.md)：FLV 帧级判读、29.94 fps 心跳、framemd5/sample 方法。
- [TOOLCHAIN_AND_WORKFLOWS.md](TOOLCHAIN_AND_WORKFLOWS.md)：pico-cli 1.0.0、三路采集对比（FLV/scrcpy ~29 fps/spatial-cast 1.8–4 fps）、`flv-check` 用法。
- [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)：三虚拟屏 4K90、USB 10 Gb/s、HDMI 4K30、编码器码率与停顿数据。
- [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)：`spacepro mac display-check --stream-status` 编码器遥测口径。
- [BUILTIN_TOOLS_AND_ARCHITECTURE.md](BUILTIN_TOOLS_AND_ARCHITECTURE.md)：权限保护级、shell 数据边界、内置诊断二进制。
- [research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md)：官方码率口径定位、6 GHz 法规、学术延迟/码率基准、串流工具矩阵。
- [research/claude-sweep/bili-space-pro.md](research/claude-sweep/bili-space-pro.md)：第三方 300 Mbps HEVC 约 22 ms 延迟实测（`BV1ci1vzvEH1`）与社区码率实践。
- [handoff/CLI_PROPOSALS.md](handoff/CLI_PROPOSALS.md)：无线 CLI 补全提案（pair/reconcile/watch 等）。
- [`../examples/display-cadence/index.html`](../examples/display-cadence/index.html)：动态帧率计数卡。

**源码与脚本（2026-12-04 只读核对主工作树）**

- `internal/wireless/wireless.go`（命令注册与 `validateFlClashProfile`）、`internal/wireless/bridge.go`（端口常量、`bridge-install/up/doctor`、默认 8 反向端口、LaunchAgent 与 UsbFfs 检查）、`internal/wireless/connect.go`（`wireless ssh --via`、`tailcat-shell`、`reverse-tunnel`）、`internal/wireless/tls_status.go`（`status --wifi-only`、`tls-enable`、awk 兼容缺陷点）、`internal/wireless/bootstrap.go`（`bootstrap` 步骤与标志）。
- `internal/adb/adb.go`（`ResolveDevice` USB 优先、`Forward/Reverse/Push/Pull/Install/TCPIP/Connect`）、`internal/adb/wifi.go`（MLO 解析）。
- `internal/cast/cast.go`（`flv-start --transport usb|wifi`、`camera`、`spatial-shot`、`obs-doctor`）、`internal/cast/flv_check.go`、`internal/cast/sample_check.go`。
- `internal/xr/inspect_capture.go`（`capture-shot/capture-video` 回退逻辑）、`internal/system/doctor.go`、`internal/system/phantom_audio.go`（`phantom-fix/audio-doctor`）。
- `cmd/spacepro-sshd/main.go`（session/PTY、direct-tcpip、tcpip-forward；无 SFTP 子系统；`--gateway-ports` 默认 false）。
- `scripts/bootstrap-wireless-kit.sh`、`scripts/bootstrap-ssh.sh`、`scripts/bootstrap-tailcat.sh`、`scripts/zero-leak-audit.sh`；`Makefile` 目标 `wireless-bootstrap/bootstrap-ssh/bootstrap-tailcat/probe/root-check`。
- CLI help 实测：`bin/spacepro wireless --help`、`wireless ssh --help`、`cast --help`、`xr capture-shot --help`（构建时间 2026-12-04 03:30）。

**外部官方来源**

- PICO 互联（PICO Connect）官方页（600/1000 Mbps、三虚拟屏、macOS/Windows）：<https://www.picoxr.com/cn/software/pico-connect>
- PICO Space Pro 规格页（Wi-Fi 6E/7 2×2 MIMO、6 GHz 地区法规脚注）：<https://www.picoxr.com/cn/products/pico-space-pro/specs>
- tailcat（无控制面用户态 WireGuard）：<https://github.com/tailscale/tailcat>

**未闭合项**：本文所有【待实测】格须在第 8 节窗口后回填；`spacepro wireless parity-check` 实现与设备端 guard/保活属 [GAPS_connectivity](handoff/GAPS_connectivity.md) P12/P13/P15 与 [MASTER_BACKLOG](handoff/MASTER_BACKLOG.md) T27 的后续工作，不在本文档交付范围内。
