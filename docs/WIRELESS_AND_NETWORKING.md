# PICO Space Pro 锁机态 4 层无线持久化、网络调优、OBS 4K 无线投屏与硬件规格总览

> **验证基线**：零售量产版 **PICO Space Pro**（机型 `B3110` / 代号 `swan` / 高通 `SM8850P` / Android 16 SDK 36 / Linux `6.12.58` / PICO OS `6.3.0`）。  
> **安全与脱敏说明**：本文全部命令均在官方锁机（`ro.boot.flash.locked=1`、`ro.debuggable=0`、SELinux `Enforcing`）状态下免 Root 运行，所有地址与标识均使用 `<headset-ip>`、`<serial>`、`<jump-host>` 等占位符。

---

## 一、量产锁机边界：为什么不能靠 Root 或 AVF？

通过 `make root-check`（[`scripts/spacepro-root-helper.sh`](../scripts/spacepro-root-helper.sh)）与 `make probe`（[`scripts/spacepro-probe.sh`](../scripts/spacepro-probe.sh)）实机核验，量产零售版 Space Pro 具备以下硬边界：

| 检测项 | 零售真机实测值 | 工程含义 |
| :--- | :--- | :--- |
| Bootloader / Verified Boot | `ro.boot.flash.locked=1`<br>`ro.boot.verifiedbootstate=green`<br>`ro.boot.vbmeta.device_state=locked` | 硬件级锁定，截至 2026-12 无公开解锁 Token；**严禁**尝试 `fastboot flashing unlock` 或刷写未签名 `init_boot` |
| 调试与权限边界 | `ro.debuggable=0`、SELinux `Enforcing` | ADB `shell` 运行在 `UID 2000`，无法写入 `init.rc` 或受限 `persist.adb.tcp.port` 系统属性 |
| Android 16 AVF / Gunyah | `com.android.virtualization.terminal` 出厂被禁用；经 shell 强拉 `--protected` Microdroid 会触发几秒后看门狗重启 | 不能把 AVF Microdroid 当常驻 Linux 容器使用 |
| `/data/local/tmp` 文件系统 | `f2fs` 可写且**允许 `exec` 执行** | **最佳免 Root 底座**：可稳定运行纯静态 `GOOS=linux GOARCH=arm64 CGO_ENABLED=0` Go 网络守护进程 |

---

## 二、4 层锁机无线持久化架构（从局域网到跨网穿透）

拔掉 USB 后，可通过下列四种通道控制已配对的头显。重启、Wi-Fi 切换、接入点隔离和 Android 切换 VPN 都可能影响可达性。2026-12-04 实测，在一次无线断联期间，Mac 本地转发仍接受 TCP 连接，`adb devices` 也曾显示 `device`，但头显没有回答只读命令。连接恢复后，同一台 B3110 完成了两次应用更新。判断当前通道是否可用时，应核实头显实际回答了 `getprop ro.product.model` 等轻量命令。

`spacepro wireless doctor --json` 的 `data.wireless_adb_state` 记录本机 ADB 枚举状态，`data.headset_shell_status` 记录头显实际应答。自动化可在 `data.wireless_adb_online` 为 `true` 后开始设备操作。`data.usbffs_reverse_checked` 表示本次是否成功读取了端口转发列表。

### Mac 能看到 USB 设备，默认 ADB 却列不出头显

先用 `spacepro wireless doctor --list-adb-servers` 列出本机已有的 ADB 服务。12 月 5 日在 Mac 上同时查到 5037 和 5038，物理头显由 5038 持有。在这台机器运行 `spacepro wireless doctor --adb-server-port 5038 --json` 后，已通过目标头显的 USB shell 核实硬件身份。每个服务独立分配 transport ID，后续命令须使用本次输出的主机、服务端口和 transport ID 三项。连接重建后重新查询。也可通过环境变量 `ADB_SERVER_SOCKET=tcp:127.0.0.1:5038` 指定相同的本机服务。

```mermaid
flowchart LR
    Host["macOS / Linux 开发机\n(adb · pico-cli · ssh · tailcat · OBS)"]

    subgraph Device["PICO Space Pro (B3110 · Android 16 · Locked User Build)"]
        L1["Layer 1: TCP ADB (:5555)\nUSB 3 秒一次触发 adb tcpip 5555"]
        L2["Layer 2: Android 16 TLS Wireless ADB\n隐藏 AOSP 设置 Intent + adb_wifi_enabled=1\n+ 动态 service.adb.tls.port + mDNS"]
        L3["Layer 3: Static Go spacepro-sshd (:2222)\n/data/local/tmp · Ed25519 · direct-tcpip"]
        L4["Layer 4: Rootless tailcat (WireGuard P2P)\n+ 出站 ssh -R 反向隧道\n(零 VpnService · 与 FlClash TUN 共存)"]
    end

    Host -->|"同网段直连"| L1
    Host -->|"mDNS 自动发现 / TLS 配对"| L2
    Host -->|"局域网 SSH / adb forward"| L3
    Host <-->|"跨网 WireGuard P2P / 跳板机反连"| L4
    L4 -.->|"本机回环转发 127.0.0.1:2222"| L3
```

### 四层能力与故障恢复矩阵

| 层级 | 核心协议与端口 | 需 USB 首次引导？ | 跨 Wi-Fi/NAT 穿透 | 与 FlClash TUN 共存 | 完整重启后行为与恢复方式 |
| :--- | :--- | :---: | :---: | :---: | :--- |
| **Layer 1** | `adb tcpip 5555`（明文 TCP） | 需要一条已授权的调试连接 | 否（仅同 LAN） | 是 | 完整重启后重新检查监听。可用时走已配对的 TLS 入口，或通过直连 USB 恢复。 |
| **Layer 2** | Android 16 无线调试（TLS + mDNS 动态端口） | 固件提供无线调试页时可直接配对 | 否（仅同 LAN） | 是 | 通过头显显示的连接端口或标准 mDNS 广播恢复，实际 shell 应答后可用 |
| **Layer 3** | `spacepro-sshd`（Ed25519 SSH `:2222`） | 首次经 ADB 推送 | 否（需配合 Layer 4） | 是 | 二进制与主机密钥常驻 `/data/local/tmp`；重启后经 Layer 1/2 一行命令拉起 |
| **Layer 4** | `tailcat`（用户态 WireGuard）+ `ssh -R` 反向隧道 | 首次经 ADB 推送 | **是**（支持 P2P 与严格防火墙反连） | **是**（不占 `VpnService`） | 密钥常驻 `/data/local/tmp/.spacepro-ssh/`；重启后随 `bootstrap-wireless-kit.sh` 或 SSH 一键拉起 |

---

### Layer 1：插线 3 秒一键化（`adb tcpip 5555` + `make wireless-bootstrap`）

日常最快的拔线入口是直接执行仓库内 [`scripts/bootstrap-wireless-kit.sh`](../scripts/bootstrap-wireless-kit.sh)：

```bash
# USB 连接 Space Pro 约 3 秒，一次性打通 TCP ADB + SSH + tailcat + pico-cli Wi-Fi 目标
make wireless-bootstrap

# 同时引导无线服务并暂存脱敏样例，随后在 FlClash 手动导入
./scripts/bootstrap-wireless-kit.sh --flclash-profile /path/to/sanitized-flclash.yaml
```

底层手动等价步骤（便于排查与集成）：

```bash
# 1. 获取头显 wlan0 IPv4 地址
HEADSET_IP="$(adb -s <serial> shell "ip -4 -o addr show wlan0 | awk '{split(\$4,a,\"/\"); print a[1]; exit}'" | tr -d '\r')"

# 2. 开启头显端 TCP ADB (:5555)
adb -s <serial> tcpip 5555
sleep 2

# 3. 拔掉 USB 线，改用 Wi-Fi 连接 ADB 与 pico-cli
adb connect "${HEADSET_IP}:5555"
pico-cli device connect "${HEADSET_IP}:5555"
```

- **锁机与重启限制说明**：在 `ro.debuggable=0` 的零售固件上，`adb shell setprop persist.adb.tcp.port 5555` 会被 SELinux 拒绝。实测中临时端口可在拔线与休眠唤醒期间维持，但整机完整重启后会归零（`service.adb.tcp.port` 为空，`/data/local/tmp` 中 `spacepro-sshd`/`tailcat` 进程也不会自启）；重启或休眠后切回局域网时应先经 USB 重新拉起并确认同一台头显 shell 应答。完整现象、只读检测命令与恢复顺序见缺陷库主表 [`PITFALLS_AND_HARDWARE_BUGS.md` §2.6](PITFALLS_AND_HARDWARE_BUGS.md#pit-reboot-tmp-services)。

---

### Layer 2：隐藏 AOSP 无线调试设置 Intent 探测 + `adb_wifi_enabled=1` + `service.adb.tls.port`

PICO 的空间应用真机指南给出的菜单是「设置 → 通用 → 开发者模式 → USB 调试」。这个页面是否另外提供 Android 的「无线调试」及连接端口，取决于本机固件。菜单中找不到端口时，可用数据线直连计算主机和电脑，等已授权的 USB shell 可用后切换局域网调试。[PICO 真机部署指南](https://developer.picoxr.com/document/pico-cli/quickstart-spatial/)

下列 Activity 检查需要已有可用的 ADB 通道。12 月 5 日在 B3110 实测，通过 USB 写入无线调试开关后，系统在 3 秒及约 1 分钟后均读回 0，TLS 端口为空。随后家庭网收到该头显的 PICO 服务广播，却没有收到 Android 调试端口。核对是否启用时，应读取实际端口并验证同一台头显的 shell 应答。

#### 1. 先做只读 Activity 解析探测（不打断前台界面）

```bash
adb shell cmd package resolve-activity -a android.settings.APPLICATION_DEVELOPMENT_SETTINGS
adb shell cmd package resolve-activity -a android.settings.WIRELESS_DEBUGGING_SETTINGS
adb shell cmd package resolve-activity -n com.android.settings/.Settings\$DevelopmentSettingsDashboardActivity
adb shell cmd package resolve-activity -n com.android.settings/.SubSettings
```

#### 2. 在已连接设备上尝试打开无线调试页

```bash
# 路径 1：直接拉起 AOSP WirelessDebuggingFragment（最精准）
adb shell am start -n com.android.settings/.SubSettings \
  -e :settings:show_fragment com.android.settings.development.wireless.WirelessDebuggingFragment

# 路径 2：尝试标准无线调试 Action（若固件已注册）
adb shell am start -a android.settings.WIRELESS_DEBUGGING_SETTINGS

# 路径 3：回退到开发者选项主页（再手动点击“无线调试”）
adb shell am start -a android.settings.APPLICATION_DEVELOPMENT_SETTINGS
# 或显式组件名：
adb shell am start -n com.android.settings/.Settings\$DevelopmentSettingsDashboardActivity
```

#### 3. 首次配对、开关写入与动态 TLS 端口读取

首次使用无线调试时，在头显页面点击「使用配对码配对设备」，记录临时 `<pair-port>` 与 6 位配对码：

```bash
adb pair <headset-ip>:<pair-port>
```

已配对后，可通过现有 ADB 通道读取开关和实际 TLS 端口。若经使用者同意要临时启用无线调试，先保存原值，写入后再读取一次，并核对监听是否出现。

```bash
# 检查与开启无线调试（ADB shell UID 2000 具备 WRITE_SECURE_SETTINGS）
adb shell settings get global adb_wifi_enabled
adb shell settings put global adb_wifi_enabled 1

# 读取当前动态分配的 TLS 调试端口（通常为 30000–49999 段随机高位端口）
adb shell getprop service.adb.tls.port

# 在开发机侧通过 mDNS 零硬编码自动发现服务（_adb-tls-connect._tcp）
adb mdns services

# 连接发现的动态 TLS 端口
adb connect <headset-ip>:<tls-port>
```

---

### Layer 3：纯静态 Go `spacepro-sshd`（`:2222`）

[`cmd/spacepro-sshd/main.go`](../cmd/spacepro-sshd/main.go) 是专为锁机 Android 16 编写的无 Root Ed25519 SSH 守护进程，由 `make bootstrap-ssh`（[`scripts/bootstrap-ssh.sh`](../scripts/bootstrap-ssh.sh)）交叉编译并部署：

```bash
make bootstrap-ssh
```

核心工程设计：
- **零外部依赖**：`GOOS=linux GOARCH=arm64 CGO_ENABLED=0` 单文件静编至 `/data/local/tmp/spacepro-sshd`，无需任何动态库或 Termux 环境；
- **密钥与安全边界**：仅支持公钥认证（推送宿主 `~/.ssh/*.pub` 至 `/data/local/tmp/.spacepro-ssh/authorized_keys`，权限 `600`），自动生成持久化 Ed25519 主机密钥（`ssh_host_ed25519_key`）避免重启触发 `known_hosts` 告警；
- **Android 16 兼容降级**：默认调用 `/system/bin/sh`，在 `devpts` / SELinux 限制 PTY 分配时自动回退管道模式不中断执行，并原生支持 `direct-tcpip`（`ssh -L`）本地端口转发；
- **多路接入**：
  - 信任局域网直连：`ssh -p 2222 shell@<headset-ip>`
  - USB 环回：`adb forward tcp:2222 tcp:2222 && ssh -p 2222 shell@127.0.0.1`
- **公网安全提醒**：切勿在开放公共 Wi-Fi 上无保护暴露 `:2222`，在非信任网络请仅走 `adb forward` 环回或 Layer 4 的 WireGuard 加密通道。

---

### Layer 4：无 Root `tailcat` + 出站 `ssh -R` 反向隧道 + FlClash 单 `VpnService` 共存

#### 1. 为什么 FlClash 与官方 Tailscale Android 不能同时开？
Android 框架层规定**同一时刻只能有一个活跃的 `VpnService` TUN 接管全局路由**。在 Space Pro 上：
- 若开启 **FlClash**（`com.follow.clash`，`make install-flclash`）的 TUN 模式做规则分流，系统会立即顶掉官方 **Tailscale Android**（`com.tailscale.ipn`，`make install-tailscale`）的 VPN 连接；反之亦然。

#### 2. 完美解法：用户态 WireGuard `tailcat`（零 `VpnService` 占用）
[`scripts/bootstrap-tailcat.sh`](../scripts/bootstrap-tailcat.sh)（`make bootstrap-tailcat`）将 [`github.com/tailscale/tailcat`](https://github.com/tailscale/tailcat) 交叉编译为静态 `linux/arm64` 二进制运行在 `/data/local/tmp/tailcat`。因为它在纯用户态完成 WireGuard P2P 加密与端口转发、**完全不请求 Android `VpnService`**，可与 **FlClash TUN 长期同时在线**。

已内置处理的两个 Android 16 关键坑点：
1. **根文件系统 `/` 只读**：启动 `tailcat` 时必须显式注入 `HOME=/data/local/tmp/.spacepro-ssh` 与 `XDG_CONFIG_HOME=/data/local/tmp/.spacepro-ssh`，否则会因尝试 `mkdir /.config` 直接报错退出；
2. **Android 缺少 `/bin/sh`**：通过 `tailcat serve ... ssh,files,2222` 把本机 `spacepro-sshd`（`127.0.0.1:2222`）转发出去，桌面端执行：

```bash
# macOS 安装客户端：brew install tailcat
# 查看头显对端地址：/data/local/tmp/.spacepro-ssh/tailcat.addr
tailcat forward <peer-addr> 12222:2222
ssh -p 12222 shell@127.0.0.1
```

#### 3. 向 FlClash 交付个人配置并验证实际入站

`spacepro wireless flclash` 只使用这台头显已授权的 USB 或无线 ADB 连接。准备 Android 可用的个人 YAML，检查其中的规则、提供者及桌面专用路径，将原件保存在本人可读的目录。

```bash
spacepro wireless flclash status --json
spacepro wireless flclash stage --profile /private/path/mobile.yaml --dry-run
spacepro wireless flclash stage --profile /private/path/mobile.yaml --confirm
```

如需直接从 FlClash 的系统文件选择器读取同一份私人文件，可使用仓库自带的临时文档提供方。构建并安装本人审核的辅助包后，给 `stage` 增加 `--picker-apk <同一个本地 APK>`。命令核对签名及整包散列，限时提供一个私有文档，并在接收方关闭文件或超时后清理。[构建、导入与清理](../tools/flclash-picker/README.md)

| 用户动作 | 能证实的结果 |
| --- | --- |
| 查状态 | `status` 报告头显是否安装 FlClash、主进程当时是否存在，以及应用专用外部目录是否有 CLI 暂存件。 |
| 私有投递 | `stage` 把同一份私有快照送到 `Android/data/com.follow.clash/files/spacepro-import`，比对两端 SHA-256 后原子改名。相同内容重投会重新核对并返回 `already_verified`。输出仅给核验结果。 |
| 在应用内导入 | 打开「配置 → 添加 → 文件」，选择本人有权访问的文档，等待 FlClash 校验并保存。系统文件选择器限制对 `Android/data` 的访问。如果看不到暂存件，应从私人文档提供方选择原件，或在 FlClash 中输入本人已有的可信订阅地址。[FlClash v0.9.5 文件导入](https://github.com/concord-net/FlClash/blob/deba70d80d2af509171f9c6465de9d14719f0399/lib/providers/actions/profiles.dart#L206) · [Android 文件选择限制](https://developer.android.com/training/data-storage/shared/documents-files#android11-and-higher) |
| 选中并启用 | 确认当前配置、代理模式和混合端口。首次使用 VPN 时由本人处理系统确认。使用 PICO 互联时应另外检查应用排除项和现有连接。 |
| 验证代理入站 | 下方命令经现有 ADB 和头显 `toybox nc` 访问头显回环代理，发送一条带证书验证的 HTTPS HEAD。报告分别列出代理 CONNECT、调用方使用系统信任库的证书校验以及远端 HTTP 应答。另在 FlClash「连接」中查看同一请求匹配的规则与最终出站。 |

```bash
spacepro wireless flclash probe --port 7890 --json
```

将端口换成头显实际的 HTTP 或混合端口。测试站点为 `https://example.com/`，超时十秒。成功的 HTTPS 回包证明该本地端口当时受理了一条代理请求。Android 全局 VPN、节点选择、各目的站和 PICO 互联分别核验。`probe --dry-run` 可在发请求前预览。

**核对 PICO 国区服务。** 可以向 `https://appstore-cn.picoxr.com/api/app/ping` 发出 GET，预期返回 200 和 `{"message":"pong"}`。该端点的 HEAD 返回 404。PICO 互联桌面安装包从官网下载按钮取得完整 URL，用 `Range: bytes=0-0` 核对 206 和总字节数即可。先看 FlClash「连接」中同一主机的规则和最终出站，再对同一 URL 交错测试直连与当前代理。2026 年 12 月 4 日的一次对照中，现有 `GeoSite` 规则已经把国区商店、开发者站、Space Program 以及互联安装程序送往 `DIRECT`。这些端点无需再添加重复的直连规则。跨区登录、共用 CDN 和本地局域网视频各有独立连接。[商店业务探活](https://appstore-cn.picoxr.com/api/app/ping) · [PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect)

**核对普通 Android 应用。** 在有 `INTERNET` 权限的普通应用中，分别用 `InetAddress.getAllByName` 和 `HttpsURLConnection` 访问同一公开主机，记录系统是否提供 HTTP 代理、TLS 验证以及 HTTP 状态。部分应用会采用 VPN 发布的系统代理，域名由代理处理。此时网页可以加载，依赖系统解析的 UDP 或原生客户端仍可能失败。复核 PICO 互联时还应确认应用排除项已保存，并检查原来的接收会话能否继续工作。[Android 网络接口](https://developer.android.com/reference/android/net/Network) · [Android VPN 的 HTTP 代理](https://developer.android.com/reference/android/net/VpnService.Builder#setHttpProxy(android.net.ProxyInfo))

这台头显给后台测试应用的生效限制为 `APP_BACKGROUND`。同一 UID 在后台调用系统 DNS，三个公开域名全部解析失败。显式向 VPN 解析器发 UDP 得到 `EPERM`，TCP 查询仍有应答。随后只启动该应用的标准短时前台服务，生效限制变为 `NONE`，三个域名均解析成功，三条 HTTPS 证书也全部通过。同一商店主机经 VPN 解析器和底层 Wi-Fi 均取得 IPv4 结果。这次对照使用相同的 DNS 和代理配置。复现时可先看目标 UID 的 `dumpsys netpolicy`，并记录取样时应用处于后台、前台服务或前台界面。[Android 短时前台服务](https://developer.android.com/develop/background-work/services/fgs/service-types#short-service)

**空间窗口关闭后恢复 VPN。** 在一台 Space Pro 上观察到 PICO 的空间窗口管理器关闭 FlClash 主窗口，Android 随后以 `STOP APP` 终止了同一个包的进程和 VPN 前台服务，回环代理拒绝连接。日志能确认关窗后的处理顺序，未记录发起者。设备已选好配置且用户已授予 VPN 权限时，可调用 FlClash 0.9.5 自带的 `START` 动作。此次恢复后，头显代理接受 CONNECT，远端 HTTPS 返回 200。[FlClash 官方启动动作](https://github.com/concord-net/FlClash/blob/v0.9.5/README.md#usage) · [Android 停止前台服务应用的行为](https://developer.android.com/develop/background-work/services/fgs/handle-user-stopping)

有线与无线 ADB 同时在线时，在两个命令中指定同一条连接。将 `USB_SERIAL` 换成 `adb devices` 列出的有线序列号。

```bash
adb -s USB_SERIAL shell am start -a com.follow.clash.action.START -p com.follow.clash
spacepro --device USB_SERIAL wireless flclash probe --port 7890 --json
```

同一台设备后来再次掉线，Android 为 FlClash 记下 `LOW_MEMORY`。当时前台在运行沉浸应用。再次抽查时，FlClash 已成为活动 VPN，回环代理返回 CONNECT 200，TLS 校验通过，远端也返回 200。仅凭前台应用的名称无法判断是谁关闭了 VPN。可以先运行下面两条只读命令，按时间对齐进程退出原因和当前 VPN 所有者，再用上面的探针检查实际请求。[Android 进程退出原因](https://developer.android.com/reference/android/app/ApplicationExitInfo#REASON_LOW_MEMORY)

```bash
adb -s USB_SERIAL shell dumpsys activity exit-info com.follow.clash
adb -s USB_SERIAL shell dumpsys vpn_management
```

旧 `spacepro wireless bootstrap --flclash-profile` 和引导脚本仍会设置无线 ADB 等服务，并把**脱敏样例**放入共享 `Download/FlClash-Sync/`。兼容 JSON 字段 `flclash_synced_to` 保留原值，`flclash_state=staged_in_shared_downloads` 表示文件已复制。个人规则与私有订阅使用上面的独立命令。

#### 4. 出站 `ssh -R` 反向隧道（突破严格企业/酒店 AP 隔离与 UDP 封锁）
当身处开启了客户端隔离（Client Isolation）或封锁 UDP 打洞的访客 Wi-Fi 时，只要允许头显主动发起出站 TCP 连接，即可通过反向隧道把头显本地端口安全映射回你自己的跳板机或 Mac（头显端可使用 Termux OpenSSH 客户端或静态 SSH 客户端）：

```bash
# 在头显端运行（建议放进指数退避守护循环，并配合第 3 节关闭幽灵进程查杀）
while true; do
  ssh -NT \
    -i /data/local/tmp/.spacepro-ssh/tunnel_ed25519 \
    -o BatchMode=yes \
    -o ExitOnForwardFailure=yes \
    -o ServerAliveInterval=30 \
    -o ServerAliveCountMax=3 \
    -R 127.0.0.1:22220:127.0.0.1:2222 \
    -R 127.0.0.1:15555:127.0.0.1:5555 \
    tunnel@<jump-host>
  sleep 10
done
```

跳板机侧安全加固要点（`~/.ssh/authorized_keys` 强制收紧专用隧道密钥权限）：
- 严格绑定远端环回地址 `127.0.0.1`（`sshd_config` 保持 `GatewayPorts no`），绝不对公网 `0.0.0.0` 暴露头显 ADB 或 SSH；
- 在跳板机 `authorized_keys` 为该密钥添加限制前缀：`restrict,port-forwarding,permitlisten="127.0.0.1:22220",permitlisten="127.0.0.1:15555"`（禁止该密钥在跳板机上开 Shell）。

---

## 三、Android 16 `max_phantom_processes` 修复（防后台守护进程被强杀）

### 1. 症状与根因
Android 12–16 的 `ActivityManager` 内置 **Phantom Process Killer（幽灵进程查杀机制）**：系统统计全局后台派生子进程总数，一旦超过默认上限 **`32`**，内核会直接向后台子进程下发 **`SIGKILL` (`Signal 9`)**。  
在 PICO Space Pro 上，这会导致 `spacepro-sshd` 的派生会话、`tailcat`、反向隧道以及侧载的 **Termux + `proot-distro` / Node / Python / MCP 服务** 运行几分钟后莫名闪退。

### 2. 一键解除限制命令（免 Root，ADB 执行）

```bash
# 1. 禁止云端 DeviceConfig 同步覆盖本地修改
adb shell "/system/bin/device_config set_sync_disabled_for_tests persistent"

# 2. 将最大幽灵进程数拉高至 INT_MAX（2147483647）
adb shell "/system/bin/device_config put activity_manager max_phantom_processes 2147483647"

# 3. 关闭全局幽灵进程监控开关（等效于开发者选项中的“停用子进程限制”）
adb shell "settings put global settings_enable_monitor_phantom_procs false"
```

### 3. 生效验证与电池优化白名单

```bash
# 核验两项参数已生效
adb shell "device_config get activity_manager max_phantom_processes"
adb shell "dumpsys activity settings | grep -E 'max_phantom_processes|phantom'"
adb shell "settings get global settings_enable_monitor_phantom_procs"

# 若侧载了 Termux 或 FlClash，同时加入 Doze 电池白名单防止息屏冻结网络
adb shell "dumpsys deviceidle whitelist +com.termux"
adb shell "dumpsys deviceidle whitelist +com.follow.clash"
```

> **持久性提示**：上述设置通常可跨常规重启保留，但在系统大版本 OTA 升级后有可能被重置；建议在升级固件后重跑一次核验命令。

---

## 四、识别头显的 Wi-Fi 频段与实际吞吐

PICO Space Pro 支持 Wi-Fi 6E / 7 和 2×2 MIMO。使用多链路操作（MLO）时，Android 的 Wi-Fi 摘要和各条无线链路可能显示不同频段。比如同一次读取中，顶层可以显示 2412 MHz，而活动分链工作在 5 GHz 信道 44。

在已连接头显的电脑上使用只读诊断。`--wifi-only` 只返回无线指标，可用于反馈和重复采样。完整的 `spacepro wireless status` 还会显示本机可见的设备和网络服务。无线指标读取失败时，完整报告保留其他探测结果，在 `data.wifi` 返回 `null`，以 `wifi_error_code` 标明原因。单独指定 `--wifi-only` 时，读取失败返回非零退出码。

```bash
spacepro wireless status --wifi-only
spacepro wireless status --wifi-only --json
```

| 要查什么 | 如何判断 |
| --- | --- |
| 头显实际用哪个频段？ | JSON 的 `data.wifi.band_source` 说明频段来自活动分链（`active_mlo`）、Android 摘要（`reported_frequency`）还是证据不足（`unavailable`）。查看 `affiliated_mlo_links` 中 `ACTIVE` 链路的频段与信道，另看 `reported_frequency_mhz`。同一信道编号可以出现在不同频段。 |
| 头显能否持续接收 600 Mb/s？ | `affiliated_mlo_links` 每一项的 `rx_phy_mbps` 和 `tx_phy_mbps` 是该链路的瞬时接收、发送协商速率，`null` 表示缺测，`0` 是设备当时报告的值。Android 摘要使用 `data.wifi.reported_rx_phy_mbps` 和 `reported_tx_phy_mbps`，缺测时省略相应字段。实际流量需从另一次测试取得。用有线接入的局域网主机向头显产生受控流量，记录接收端有效吞吐、丢包、抖动和时长。桌面或 PCVR 视频码率还应看对应应用的统计。 |
| Wi-Fi 7 现在是否跑在 6 GHz？ | 核实两端硬件、固件、实际工作频段和所在地规则。中国大陆家庭实测使用 5 GHz 信道 44。地区条件、分链读数和三屏复测方法见 [Mac 三屏桌面现场记录](MAC_THREE_DISPLAY_FIELD_REPORT.md)。 |

旧脚本如果读取 `data.wifi.raw` 或 `data.wifi.ssid`，需要改用上面的结构化无线指标。这两个含网络标识的字段已移除。多条活动链路的频率或速率存在歧义时，旧的单值字段会省略，按 `affiliated_mlo_links` 逐条读取即可。

2026-12-04，在一台息屏的 B3110 上，Android 对普通后台应用返回 `activeNetwork == null`。同一应用 UID 通过 `WifiManager` 和监听已连接 Wi-Fi 的网络回调，都在 6 毫秒内取得两条 5 GHz 分链。信道 149 的接收/发送协商为 1,200/1,296 Mbps，信道 44 为 1,921/1,441 Mbps；当时 Android 顶层接收值为 1,200 Mbps。两种读取均未发送网络请求。诊断界面可以在系统不给该应用默认网络时继续显示无线关联，将 DNS、商店应答与下载标为未测。无线分链速率、实际视频码率和内容下载速度应分别测量。[Android 默认网络](https://developer.android.com/reference/android/net/ConnectivityManager#getActiveNetwork()) · [Android Wi-Fi 多链路字段](https://developer.android.com/reference/android/net/wifi/WifiInfo#getAssociatedMloLinks())

如果同一网络上的电脑和头显互相找不到，先核实接入点是否启用了客户端隔离（AP Isolation / Client Isolation），再测试两端能否互相访问。通过 mDNS 发现设备还需要网段允许 UDP `5353`。

---

### NetSight 从头显实际能读到什么

2026-12-05 02:31，NetSight 0.3.2（`versionCode 5`）在息屏的 B3110 上用自身普通应用 UID 读取 `WifiManager`。系统返回以下两条已关联的链路。接收和发送均从头显的角度计。

| 频段与信道 | 接收协商速率 | 发送协商速率 |
| --- | ---: | ---: |
| 5 GHz · 44 | 1,921 Mb/s | 2,401 Mb/s |
| 5 GHz · 149 | 0 Mb/s | 0 Mb/s |

两条链路均标为 `Active`。这里的零是系统给出的数值。该应用当时处于后台，系统没有给它默认网络，DNS、商店应答和下载三个结果均为“未测”。02:33 用 CLI 再读，信道 44 的协商速率已变为接收 1,441、发送 2,593 Mb/s。本次可以确认两个 5 GHz 分链；验证 600 Mb/s 视频仍需记录实际编码码率和头显收帧。

05:08 佩戴时，B3110 的 Android Wi-Fi 摘要显示 802.11be、2412 MHz，接收 258 Mb/s、发送 137 Mb/s。这份记录未取得各条关联链路的速率。Android 的 Wi-Fi API 在 MLO 连接上以信号最强的关联链路报告收发速率。06:02 再从已认证的无线调试通道逐链读取，5 GHz 信道 44 接收 2,161 Mb/s、发送 1,296 Mb/s。另两条活动链路为 2.4 GHz 信道 1 和 5 GHz 信道 149，收发均报 0。确认 6 GHz 需要查看各条活动链路。验证视频码率需要对照编码端和头显的实际收流记录。[Android WifiInfo 收发速率定义](https://developer.android.com/reference/android/net/wifi/WifiInfo#getRxLinkSpeedMbps())

同一轮还遇到无线调试桥显示 `device`，头显 Shell 却已无响应的情况。`spacepro wireless doctor --json` 会同时给出 `wireless_adb_state` 和 `headset_shell_status`。若后者为 `timeout`，应等到同一台已配对头显重新回答后再执行安装。排查桌面画质时可另用 `spacepro mac display-check --stream-status` 取各屏编码记录。

同一台 Mac 可能同时登记 USB、局域网直连和回环桥。以下命令从这些已登记的通道里查找当前能回答的头显。`--serial-file` 指向机主事先通过数据线核对、仅自己可读的硬件序列号文件。

```sh
spacepro wireless doctor --adb-paths --serial-file "$PICO_SERIAL_FILE" --json
```

`data.paths` 逐条报告 ADB 登记状态、Shell 响应和身份比对。某条记录的 `identity_status` 为 `matched` 后，`data.selected_transport_id` 给出可用于 `adb -t` 的当前通道编号。连接断开后重新执行命令取得新编号。返回空列表或没有选中编号时，先查看 `listing_status` 和逐条结果，继续保留现有配对。

回查家庭路由器时，要在同一次终端表响应中核对头显型号和地址。一次宽泛的品牌匹配曾选到另一条记录。连续两次按 B3110 的 `name` 和 `oname` 复核后，得到的地址与此前正常工作的 ADB 地址一致。2026-12-05 的现场，三台 Mac 均能 ping 通该地址，但 5555 和已登记的 SSH 端口均返回连接被拒绝，Bonjour 也没有发现 TLS 调试服务。遇到这种情况，沿用已确认的地址，在头显上检查调试服务及其当前端口。

约 24 分钟后，向同一地址发出的两次 ping 均无回复，先前立即拒绝连接的两个端口也转为超时。随后两次刷新终端表都未找到原头显记录。最后一次还核对了所有终端的地址，原地址已不在表中，其他终端仍在。这时只能记录上次确认的地址。待头显重新接入后，先从路由器核对当前地址，再从无线调试页或 Bonjour 取得连接端口。

## 五、OBS 原生 4K HTTP-FLV 无线投屏（`:3342`）与 macOS / OBS `33.0.3` 避坑

在视频会议、录屏演示或直播场景下，**不要**直接把 `OBS Virtual Camera` 作为普通人像摄像头塞给会议软件（服务端会压缩到 ~360p–540p 并可能叠加镜像）。经实机定型的最高清路径是：**头显原生 4K HTTP-FLV（`3840×2160 @ 30fps`，~`15 Mbps`）→ OBS `ffmpeg_source` → 独立 Retina 投影窗口 → 会议软件「共享窗口（清晰度优先 / SCC）」**。

### 1. 唤醒推流接口（支持 USB 环回与纯 Wi-Fi 局域网直连）

拔掉 USB 线后，`PicoCast`（`com.pvr.picocast`）直接在头显 `wlan0` 网卡 `:3342` 端口提供 HTTP-FLV 服务（单路独占）：

```bash
# 方式 A：纯 Wi-Fi 局域网直连（将 <headset-ip> 替换为头显 5/6GHz IP）
CAST_HOST="<headset-ip>:3342"

# 方式 B：USB 有线环回（免受局域网波动影响）
# adb forward tcp:13342 tcp:3342
# CAST_HOST="127.0.0.1:13342"

# 触发推流会话（成功返回 HTTP 200 {"code":0,"message":"success"}）
curl -sS -X POST "http://${CAST_HOST}/api/cast_initiative" \
  -H "Content-Type: application/json" \
  -d '{"userAgent":"mozilla/5.0","browser":"Chrome","browserVersion":"158.0.0.0","osName":"mac","osVersion":"10.15.7","deviceName":"","platform":"Macintosh","clientHeight":1080,"clientWidth":1920,"isOnLine":true,"language":"zh-CN","timeInterval":16}'

# 实时 FLV 流地址（返回 HTTP 200 video/x-flv，流头为 FLV\x01）：
# http://<CAST_HOST>/test.flv?abr_pts=-800
```

### 2. OBS 原生 4K 媒体源与投影配置
- **画布与输出**：Profile 基础画布与输出分辨率统一设为 **`3840×2160`、`30 fps`**，场景项 Transform 设为 `OBS_BOUNDS_SCALE_INNER`（`3840×2160` 1:1 铺满）；
- **`ffmpeg_source` 参数**：
  - 输入 URL：`http://<headset-ip>:3342/test.flv?abr_pts=-800`（或 USB 环回 `http://127.0.0.1:13342/test.flv?abr_pts=-800`）；
  - `hw_decode: true`、`buffering_mb: 1`、`reconnect_delay_sec: 1`；
  - 对未激活的备用 Wi-Fi 源勾选 **`close_when_inactive: true`**，避免切场景后后台空转重连刷日志；
  - **静音该媒体源**（防止会议回声，人声走独立实体麦克风），可叠加轻量 **`sharpness_filter_v2`（强度 `0.12`）** 提升空间小字边缘锐度；
- **独立投影出流**：使用 OBS 右键或 `obs-websocket` `OpenVideoMixProjector` 打开独立 **`投影 - 预览`** 窗口（推荐显式逻辑尺寸如 `1600×900` 或 `1152×648`），在会议软件选择**共享窗口 → 选中该投影窗口**，关闭「共享音频」与「流畅模式」。

### 3. macOS 本地网络权限（Local Network Permission）必填项
在 macOS 15+ 上，即便终端 `curl` 或 Chrome 浏览器能秒开 `http://<headset-ip>:3342/test.flv`，**OBS Studio 默认仍可能被系统拦截局域网访问**，表现为日志在毫秒级连续报错：

```text
MP: Failed to open media: 'http://<headset-ip>:3342/test.flv?abr_pts=-800'
```

**修复路径**：打开 **系统设置（System Settings）→ 隐私与安全性（Privacy & Security）→ 本地网络（Local Network）**，开启 **`OBS Studio`** 的开关，然后彻底重启 OBS。

### 4. OBS `33.0.3` macOS 严重 Bug 警告（务必避开）

> **高危 Bug #1（禁止调用 `SetVideoSettings`）**：  
> 在 macOS **OBS `33.0.3`** 上，通过 `obs-websocket` 调用 **`SetVideoSettings`** 会触发 Qt 跨线程 **`QBasicTimer::start`** 断言崩溃并直接闪退！  
> **正确改法**：需要变更分辨率或帧率时，先正常退出 OBS，离线编辑对应 Profile 目录下的 `basic.ini` 后再启动。

> **高危 Bug #2（`--disable-shutdown-check` 无效）**：  
> macOS OBS `33.0.3` **不识别** `--disable-shutdown-check` 启动参数。若上次异常退出导致每次启动被安全模式/崩溃恢复弹窗卡死，请先清理残留锁文件再启动：
> ```bash
> rm -f "$HOME/Library/Application Support/obs-studio/.sentinel/run_"*
> ```

### 5. 并发互斥与音频保护规则
- **`PDC 1.5.1` 与 `PICO Connect`（`ps_server`）互斥**：当用户正在使用 `PICO Connect` 无线串流桌面虚拟屏时，**切勿**同时启动 `PICO Developer Center` 的有线/无线投屏接管功能，二者会抢占串流句柄导致断连；
- **`scrcpy` 强制 `--no-audio`**：若使用 `scrcpy` 抓取物理相机（`--video-source=camera --camera-id=0`）或调试画面，**必须始终加 `--no-audio`**，否则 Android `STREAM_MUSIC` 音频路由可能脱离头显扬声器。

---

## 六、2026-12-02 正式发布规格与极客湾（`BV1KJkvzvEfP`）首测核验摘要

为方便网络与性能调优对照，以下汇总截至 **2026-12-03** 已核实的公开硬件参数与首发实测口径（严格区分官方公布、本仓库真机探针与第三方上手视频边界）：

### 1. 核心公开规格（2026-12-02 正式发布 + 真机只读核验）

| 维度 | 2026-12-02 官方发布规格 | 本仓库真机只读探针独立核验补充 |
| :--- | :--- | :--- |
| **形态与重量** | 分体式设计：**头显本体 `264g`**（镁铝合金 + 碳纤维 + 凯夫拉）+ **外置计算主机 `390g`**（内置 `7000mAh` / `54.32Wh` 电池） | 机型标识 `B3110`，代号 `swan` |
| **互联光纤** | 定制 10 芯 10Gbps 聚合光纤线：聚合带宽 **`100Gbps`**，线径 `4.2mm`，链路时延 **`<0.01ms`（10 微秒）** | — |
| **双芯架构** | **3nm 高通骁龙®至尊空间计算处理器**（第 3 代 8 核 Oryon `4.6GHz / 3.62GHz` + Adreno 840 GPU + `16GB LPDDR5X`）+ 自研 **PICO Luna** 协处理器（5 大引擎：感知/建图/像素/色调/成像，接入 12 相机 + 1 dToF） | 实测内核平台为 **`SM8850P`**、Android 16（SDK 36）、Linux `6.12.58`；`SensorTest getcaminfo` 验证 4× `OG0VE1B` + 2× `OG01A1B` + 4× `OV02C1B` + 2× RGB + 1× Sony `IMX611` dToF + `DP_IN0/DP_IN1` |
| **光学与显示** | 双 **`1.35"` Micro-OLED**，单眼 `3840×3552`（`3875 PPI`），默认 `90Hz`；曲面贴合两片式 Pancake（EP4500），**平均 `40 PPD` / 中心 `>45 PPD`**，`105°×85°` FOV；面板峰值 `9000 nits`（入眼默认 `120` / 最高 `150 nits`，`95% DCI-P3`） | `dumpsys display` 实测 `7104×3840 @ 72Hz`、`8320×2176` / `4160×2176 @ 72–90Hz`（1Hz 步进），支持 Dolby Vision / HDR10 / HLG 与 Display P3 |
| **VST 与眼动对焦** | 端到端光子到光子延迟 **`<10ms`**（常规光照约 `8ms`、极暗约 `10ms`）；**ETAF** 眼动跟焦（TLens 压电镜片，单次响应 `~1ms`、全链路 `<40ms`） | `libpxrruntime.so` 实测暴露 **`170` 项 OpenXR 扩展**；`pico-cli app-function` 实测暴露 **14 包共 `294` 项系统函数** |
| **无线与 PCVR** | **Wi-Fi 6E / 7（2×2 MIMO）**；`PICO Connect` 最高单眼 `5184×5184`、H.264 无线最高 `600Mbps` / USB 有线最高 `1000Mbps`、支持眼动 DFR / Quad Views；**DisplayPort 无压缩直连（DP-PCVR）**及选配互联 Dock（DP/HDMI/USB-C 4K HDR10）推进适配中 | 实测支持 `android.hardware.usb.host`、`CONFIG_USB_VIDEO_CLASS=y`、PlayStation/Xbox/Switch HID 及 `DP_IN0`/`DP_IN1` 通路 |
| **售价与发售** | 中国大陆 2026-12-02 开售：`16+256GB` 定价 **¥15,999**（前五日首发价 **¥13,499**），`16+512GB` 定价 **¥17,499**（首发价 **¥14,999**）；企业版 ¥25,000 / ¥26,000；2027 年起登陆海外 | — |

### 2. 极客湾（Geekerwan）首发上手体验摘要（`BV1KJkvzvEfP`）
- **作品信息**：[《PICO Space Pro上手体验：VR头显的终极答案？》](https://www.bilibili.com/video/BV1KJkvzvEfP)（Bilibili，`2026-12-02 22:28`，`9分52秒`，4K）。
- **核心关注点**：
  1. **架构纠偏**：明确指出主 SoC **并非** XR2+ Gen 2，而是 3nm 高通骁龙®至尊空间计算处理器（第 3 代 8 核 Oryon `4.6/3.62GHz` + Adreno 840 + `16GB LPDDR5X`）搭配专职 12 相机 + 1 dToF 的自研 **PICO Luna** 协处理器，通过 10 芯 `100Gbps` 聚合光纤连接 `264g` 轻量化头显与 `390g` 计算主机；
  2. **显示与串流体验**：实拍验证 `40 PPD`（中心 `>45 PPD`）Micro-OLED、`ETFR` 注视点渲染与 `ETAF` 压电跟焦，以及手机大屏游戏、无线/有线串流与 DP 直连 PCVR 效果；
  3. **AI 与 Vibe Coding 空间开发生态**：演示系统级豆包多模态感知、Seedance Space 180° 沉浸内容生成，以及通过终端 CLI 配合 AI 编程工具现场 Vibe Coding 构建跑在 PICO OS 6 Spatial Engine 上的空间混合现实应用（含桌面 3D 沙盒与接入外部实时画面的 MR 交互视图）。
- **客观证据边界**：该期视频定位于**发布日首发上手体验**，**尚未包含**独立的 Geekbench / 3DMark 功耗能效曲线、光学仪表复测或破坏性硬件拆解；后续深度实测仍待第三方跟进。

---

## 相关仓库文档

- 开发者生态、媒体索引与官方仓库汇总：[`docs/ECOSYSTEM_AND_REVIEWS.md`](ECOSYSTEM_AND_REVIEWS.md)
- 工具链、PDC `1.5.1`、`pico-cli` 与脚本速查：[`docs/TOOLCHAIN_AND_WORKFLOWS.md`](TOOLCHAIN_AND_WORKFLOWS.md)
- OpenXR 170 项扩展、内置 ADB 诊断二进制与 AVF 实测：[`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)
- 佩戴期间 Mac × Apple Watch × 1Password 无感解锁与防休眠守护：[`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md)
