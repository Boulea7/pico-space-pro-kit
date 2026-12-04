# 无线开发一页纸：无线 ADB、免 Root SSH、反向隧道、断线重连与休眠/距离传感器

> 核实日期：2026-12-05（北京时间）。基线设备：零售量产**锁机版** PICO Space Pro（机型 `B3110` / 代号 `swan` / 高通 `SM8850P` / Android 16 / PICO OS 6.3.0）；2026-12-02 中国大陆开售，16+256GB 定价 ¥15,999（首发 ¥13,499）、16+512GB ¥17,499（首发 ¥14,999）[网][官]。
> 来源标记：`[网]` `docs/WIRELESS_AND_NETWORKING.md`；`[对]` `docs/WIRED_VS_WIRELESS_PARITY.md`；`[坑]` `docs/PITFALLS_AND_HARDWARE_BUGS.md`；`[感]` `docs/MAC_WATCH_1PASSWORD_UNLOCK.md`；`[社]` `docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`；`[官]` 官方网页（链接见文末）。地址一律用 `<headset-ip>`、`<jump-host>` 占位，不写真实网络标识。

## 1. 先给结论

**最少要求（缺一项就只能插线）**

| # | 要求 | 要点 | 来源 |
| --- | --- | --- | --- |
| 1 | 开发者模式 + USB 调试 | 戴上头显：设置 → 通用 → 关于本机，连点软件版本号 7 次；回开发者选项开 USB 调试；用**全功能数据线**（非纯充电线）连计算盒，头显弹窗勾「一律允许使用这台计算机」 | [坑] |
| 2 | 一次 USB 引导（约 3 秒） | 锁机固件 `ro.debuggable=0`，`setprop persist.adb.tcp.port` 被 SELinux 拒绝，无线 5555 不能跨重启持久化；首次必须插线跑 `adb tcpip 5555` 或仓库一键脚本 | [网][对] |
| 3 | 电脑与头显在同一可信 Wi-Fi | 优先 5/6 GHz；路由器关闭 AP/客户端隔离；mDNS 自动发现需网段放行 UDP 5353 | [网][坑] |
| 4 | 解除幽灵进程查杀 | Android 12–16 默认最多 32 个后台派生进程，超限直接 SIGKILL；不解除则 sshd、tailcat、隧道、Termux 几分钟后闪退 | [网][坑] |

**推荐做法（日常主线）**

- 插线跑一次 `make wireless-bootstrap`（等价 `spacepro wireless bridge-install --confirm && spacepro wireless up --confirm`），一次性部署 TCP ADB、免 Root SSH（`:2222`）、tailcat 用户态 WireGuard 回环桥和 8 个伴侣反向端口；拔线后电脑端统一访问 `127.0.0.1:15555`（ADB）、`127.0.0.1:12222`（SSH，别名 `spacepro`）、`127.0.0.1:13342`（4K 投屏）[网][对][坑]。
- 临时局域网直连：`adb connect <headset-ip>:5555` 后 `pico-cli device connect <headset-ip>:5555`；官方命令参考的示例语法就是 `pico-cli device connect 192.168.x.x:5555` [网][官]。
- 跨 Wi-Fi/NAT 或酒店、企业 AP 隔离网：用头显**出站** `ssh -R` 反向隧道回自己的跳板机，只要允许出站 TCP 就能穿 [网]。
- 交互式长会话用 `tmux`；头显端可用 mosh（moshVR 或 Termux mosh）+ tmux，摘下休眠半小时再戴回，光标和分屏毫秒级续接 [社]。

**别踩的坑（按杀伤力排序）**

1. **双 transport 时别对 USB 串口绑 `adb reverse`**：同端口隧道的底层句柄会被静默覆盖成 `UsbFfs`，一拔 USB 线，所有反向隧道瞬间清空。无线模式只对 `127.0.0.1:15555` 绑 reverse；`adb -s 127.0.0.1:15555 reverse --list` 里出现 `UsbFfs` 就是警报；根治改用支持 `tcpip-forward` 的 `spacepro-sshd` 跑 `ssh -R` [坑][对]。
2. **整机重启后 `:5555` 复位**（拔线和休眠唤醒期间仍有效）：重启后插线 3 秒重跑 bootstrap，或走第 3 节 TLS 配对免线恢复 [网]。
3. **休眠态操作会得到假成功**：头显休眠时 `adb exec-out screencap -p` 只返回 50 字节文本 `Failed to take take screenshot. Capturing failed.`，而 CLI 仍可能报 `ok:true`。先 `input keyevent KEYCODE_WAKEUP`，确认 `dumpsys power` 为 `Awake`，落盘后校验 PNG 魔数 [对]。
4. **距离传感器决定息屏**：`dumpsys power` 中 `mProximityPositive=true` 表示戴在头上；头显放桌上会判为未佩戴并息屏，Doze 可能冻结后台网络，长时间休眠还会断开 USB 枚举。长任务用 `pico-cli app-function system screen-timeout off --device <serial>` 关自动熄屏，并把守护进程加电池白名单 [感][网][官]。
5. **Wi-Fi 环境三坑**：双频合一（Band Steering）会把链路从 5 GHz（协商可达 2401 Mbps）静默踢到 2.4 GHz（137–258 Mbps）；DFS 信道 52–144 遇雷达脉冲强制静默 60 秒；macOS AWDL 每约 60 秒切到信道 149/44 扫描造成周期卡顿。解法：路由器拆独立 5G/6G SSID 并让头显只记它、锁非 DFS 信道（36–48 或 149–161）、Mac 路由器同锁 149/44 [坑]。
6. **macOS 本地网络隐私墙**：未签名或 Electron/IDE 子进程连局域网 IP 可能被静默拒绝（`No route to host`），且进程不出现在授权列表里；走 `127.0.0.1` 回环桥免疫。OBS 还要在「系统设置 → 隐私与安全性 → 本地网络」单独放行并重启 [坑][网]。
7. **FlClash TUN 与官方 Tailscale Android 不能同时开**：Android 同一时刻只允许一个 `VpnService`；要共存就用纯用户态 WireGuard、不占 `VpnService` 的 tailcat [网]。
8. **非交互 SSH 卡死**：Mac 上 1Password 全局 `IdentityAgent` 会让脚本/Agent 的 `ssh spacepro` 卡在授权弹窗；命令行显式加 `-o IdentityAgent=none`，或用 kit 生成的 `~/.ssh/config.d/spacepro.conf`（注意 Include 顺序，`Host *` 先匹配会覆盖）[坑][对]。
9. **安全边界**：不要在公共 Wi-Fi 裸暴露头显 `:2222`；跳板机反向隧道只绑 `127.0.0.1`（`GatewayPorts no`），专用密钥加 `restrict,port-forwarding,permitlisten=...` 前缀；`tailcat.addr` 是 bearer 秘密（权限 600），禁止提交仓库 [网]。
10. **多设备选错目标**：ADB/kit CLI 在多 transport 时确定性优先选 USB；无线脚本必须显式 `-s 127.0.0.1:15555`（或 `<headset-ip>:5555`）[对]。

## 2. 四条无线通道对比

| 层 | 通道与端口 | 电脑侧入口 | 首次引导 | 跨 Wi-Fi/NAT | 整机重启后 | 适用场景 | 来源 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| L1 | 明文 TCP ADB `:5555` | `adb connect <headset-ip>:5555` | USB 3 秒 `adb tcpip 5555` | 否，仅同 LAN | 复位，重跑引导 | 最快拔线入口、pico-cli | [网] |
| L2 | Android 11+ TLS 无线调试（配对码 + 动态高位端口 + mDNS） | `adb pair <ip>:<pair-port>` → `adb connect <ip>:<tls-port>` | 可纯头显 UI 配对 | 否，仅同 LAN | 配对密钥持久，重开开关并查 `service.adb.tls.port` | 无 USB 时备选；PICO OS 6 折叠入口，2026-12-04 一次探针未闭环，需现场验证 | [网][对] |
| L3 | 免 Root `spacepro-sshd` `:2222`（静态 Go、Ed25519 仅公钥、持久主机密钥） | `ssh -p 2222 shell@<ip>` 或 `ssh spacepro`（回环 12222） | 首次经 ADB 推送：`make bootstrap-ssh` | 需配 L4 | 二进制与密钥常驻 `/data/local/tmp`，一行拉起 | 稳定 shell、`-L/-R` 转发、跨网隧道 | [网][对] |
| L4 | tailcat 用户态 WireGuard + 出站 `ssh -R` | `127.0.0.1:15555/12222/13342` | 首次经 ADB 推送：`make bootstrap-tailcat` | 是：P2P、NAT 穿透、严格防火墙反连 | 密钥常驻，LaunchAgent/守护循环拉起 | 日常主线、跨网、免疫本地网络墙、与 FlClash 共存 | [网][坑] |

实测参照：tailcat 同 LAN UDP P2P 往返约 **6.96 ms**；头显同网段 ICMP 5 包平均 **3.44 ms**；PicoCast 4K 流实测 `3840×2160 @ 29.94–30.12 fps、约 15.1–15.3 Mbps` [坑][对][网]。

## 3. 上手步骤

```bash
# 0) 头显内完成开发者模式、USB 调试、首次 RSA 授权（见第 1 节要求 1）
# 1) USB 连接外置计算盒（全功能数据线），一键引导四层无线栈
#    等价分步：spacepro wireless bridge-install --confirm && spacepro wireless up --confirm
make wireless-bootstrap

# 2) 手动等价排查：读头显 wlan0 地址，开 TCP ADB
adb -s <serial> shell ip -4 -o addr show wlan0     # 取 inet 后的 <headset-ip>
adb -s <serial> tcpip 5555

# 3) 拔掉 USB，改走 Wi-Fi（kit 回环桥则 adb connect 127.0.0.1:15555 && ssh spacepro）
adb connect "<headset-ip>:5555"
pico-cli device connect "<headset-ip>:5555"         # 官方 CLI 语法，见文末命令参考 [官]

# 4) 解除幽灵进程上限 + Doze 电池白名单（防息屏冻结网络；白名单按已装包选择）
spacepro system phantom-fix --confirm
adb shell "dumpsys deviceidle whitelist +com.termux; dumpsys deviceidle whitelist +com.follow.clash"

# 5) 长任务防息屏 / 先唤醒再操作
pico-cli app-function system screen-timeout off --device 127.0.0.1:15555   # 官方命令 [官]
adb -s 127.0.0.1:15555 shell input keyevent KEYCODE_WAKEUP
adb -s 127.0.0.1:15555 shell dumpsys power | grep -E 'mWakefulness|mProximityPositive'
```

**纯无线、没有 USB 时的备选（L2）**：运行 `spacepro wireless probe-settings --launch`，或直接用 Intent 唤起被折叠的 AOSP 无线调试页：

```bash
adb shell am start -n com.android.settings/.SubSettings \
  -e :settings:show_fragment com.android.settings.development.wireless.WirelessDebuggingFragment
# 头显点「使用配对码配对设备」，记下 <pair-port> 和 6 位码
adb pair <headset-ip>:<pair-port>
adb shell settings put global adb_wifi_enabled 1
adb shell getprop service.adb.tls.port          # 动态端口，通常 30000–49999
adb mdns services                               # 或用 mDNS 发现 _adb-tls-connect._tcp
adb connect <headset-ip>:<tls-port>
```

若 Intent 无响应或 TLS 端口为空（2026-12-04 探针遇到过 Action 无 Activity），不要反复试，回到 USB 引导 [网][对]。

**反向隧道（严格隔离网络；在头显端用 Termux/静态 SSH 客户端跑，放进守护循环）**：

```bash
while true; do
  ssh -NT \
    -i /data/local/tmp/.spacepro-ssh/tunnel_ed25519 \
    -o BatchMode=yes -o ExitOnForwardFailure=yes \
    -o ServerAliveInterval=30 -o ServerAliveCountMax=3 \
    -R 127.0.0.1:22220:127.0.0.1:2222 \
    -R 127.0.0.1:15555:127.0.0.1:5555 \
    tunnel@<jump-host>
  sleep 10        # 断线后 10 秒重连；长链路可改指数退避
done
```

跳板机加固：`sshd_config` 保持 `GatewayPorts no`；在 `~/.ssh/authorized_keys` 给该密钥加 `restrict,port-forwarding,permitlisten="127.0.0.1:22220",permitlisten="127.0.0.1:15555"`，禁止它在跳板机开 Shell [网]。

## 4. 休眠、距离传感器与断线重连对照

| 现象 | 根因 | 处理与检查 | 来源 |
| --- | --- | --- | --- |
| 头显放桌上几分钟后链路无响应 | 距离传感器报未佩戴（`mProximityPositive=false`）→ 息屏/Doze；长时间休眠断 USB 枚举 | 长任务 `screen-timeout off` 或保持佩戴；白名单 + phantom-fix；唤醒后重连 | [感][坑][对] |
| 截图只有 50 字节、CLI 却报成功 | 休眠态裸 screencap 失败文本被写进 `.png` | `KEYCODE_WAKEUP` → `dumpsys power` 见 `Awake`；`file shot.png` 或校验魔数 `89 50 4E 47` | [对] |
| 普通 SSH 频繁 `Broken pipe` | 摘下休眠、Wi-Fi 漫游切 AP；后台进程被查杀 | SSH 加 `ServerAliveInterval/CountMax` + 重连循环；phantom-fix；交互终端改 mosh + tmux | [社][网][坑] |
| 后台守护数分钟被 SIGKILL | Phantom Process Killer 32 子进程上限 | `spacepro system phantom-fix --confirm`；系统大版本 OTA 后重跑复核 | [坑][网] |
| 拔 USB 后所有反向端口失效 | `adb reverse` 传输被覆盖为 UsbFfs | 只在无线 transport 绑 reverse；`reverse --list` 查 `UsbFfs`；根治用 `ssh -R` | [坑] |
| 重启后头显无线 ADB 消失 | 锁机固件不能持久化 `persist.adb.tcp.port` | USB 3 秒重跑 `make wireless-bootstrap`，或 L2 配对恢复 | [网] |
| Mac 侧脚本/Agent 调 `ssh spacepro` 卡死 | 1Password 全局 IdentityAgent 弹窗 | 命令行 `-o IdentityAgent=none`；或修正 `~/.ssh/config.d/spacepro.conf` 的 Include 顺序 | [坑][对] |

**佩戴联动保活（可选）**：轮询 `dumpsys power`，仅当 `mWakefulness=Awake` 且 `mProximityPositive=true` 时给 Mac 续一个短 TTL 断言 `caffeinate -diu -t 35`；摘下头显约 35 秒后断言自动清空，Mac 按原策略锁屏。完整零硬编码脚本与用户级 LaunchAgent 见 [MAC_WATCH_1PASSWORD_UNLOCK.md](../MAC_WATCH_1PASSWORD_UNLOCK.md) 第 5 节 [感]。

## 5. 验收与断线恢复检查清单

```bash
adb devices -l                                                 # 应见 127.0.0.1:15555；多设备时命令显式 -s
adb -s 127.0.0.1:15555 shell 'id; getprop ro.product.model'     # 期望 uid=2000(shell)、B3110、Android 16
adb -s 127.0.0.1:15555 reverse --list                          # 应为 host-<N> tcp:...；出现 UsbFfs 即违规
ssh -o BatchMode=yes -o IdentityAgent=none spacepro 'id'      # 期望 uid=2000(shell)
spacepro wireless doctor                                       # 桥接/SSH 配置/隧道/phantom 一站式体检
spacepro wireless status --wifi-only --json                    # 看 band_source 与 ACTIVE MLO 链路速率，确认没被踢到 2.4G
adb shell "device_config get activity_manager max_phantom_processes"  # 期望 2147483647
adb shell dumpsys power | grep -E 'mWakefulness|mProximityPositive'
ping -c 20 <headset-ip>                                       # LAN RTT/丢包；tailcat 路径用 tailcat ping <peer-addr>
```

断线恢复演练：关 Wi-Fi、切 AP 或用网络条件器限速丢包，记录 `spacepro wireless up` 幂等恢复与反向隧道循环的重连时间；重启头显后按第 3 节恢复并逐项重跑本清单。吞吐/安装耗时等成套数据仓库仍标【待实测】，不要把单次成功当成对等结论 [对]。

## 来源与官方链接（2026-12-05 复核可访问）

- PICO CLI 快速开始（安装 `npm install -g @picoxr/pico-cli`、`pico-cli setup --agent-tool ... --region cn`）：<https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/>
- PICO CLI 命令参考（含 `pico-cli device connect <ip>:5555`、`app-function system screen-timeout off`）：<https://developer-cn.picoxr.com/document/pico-cli/command-reference/>
- PICO Developer Center（PDC）概览与 ADB 命令调试：<https://developer-cn.picoxr.com/document/unreal/pdc-tool/> · <https://developer-cn.picoxr.com/document/unreal/create-and-debug-adb-commands/>
- Space Pro 官方规格页：<https://www.picoxr.com/cn/products/pico-space-pro/specs>；PICO Connect 下载：<https://www.picoxr.com/cn/software/pico-connect>
- 官方 GitHub 组织 <https://github.com/Pico-Developer>；开发者社区 BBS <https://bbs.picoxr.com/>；tailcat 上游 <https://github.com/tailscale/tailcat>

## 深入阅读（仓库详细文档）

- [无线四层持久化架构、网络调优与全部命令](../WIRELESS_AND_NETWORKING.md)
- [有线 vs 无线四路径对等矩阵与 30–45 分钟验收 Runbook](../WIRED_VS_WIRELESS_PARITY.md)
- [网络核心坑点全集：UsbFfs 覆盖、macOS 本地网络墙、幽灵进程、SSH Agent、DFS/AWDL](../PITFALLS_AND_HARDWARE_BUGS.md)
- [佩戴状态 `mProximityPositive` 联动 Mac 防休眠守护](../MAC_WATCH_1PASSWORD_UNLOCK.md)
- [社区抗断连终端 mosh + tmux 与端侧 Linux 工作流](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md)
- 引导脚本：[`../../scripts/bootstrap-wireless-kit.sh`](../../scripts/bootstrap-wireless-kit.sh)、[`../../scripts/bootstrap-ssh.sh`](../../scripts/bootstrap-ssh.sh)、[`../../scripts/bootstrap-tailcat.sh`](../../scripts/bootstrap-tailcat.sh)（仓库根对应 `make wireless-bootstrap` / `make bootstrap-ssh` / `make bootstrap-tailcat`）
