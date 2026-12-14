# EXAMPLE-001 · macOS 本地网络权限静默拦截未签名工具的局域网连接

> 这是一份**填写示例**，不是新发现：内容是对仓内已验证条目
> [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](../docs/PITFALLS_AND_HARDWARE_BUGS.md) §2.2
> （开头总览表第 3 条）与 [`docs/WIRELESS_AND_NETWORKING.md`](../docs/WIRELESS_AND_NETWORKING.md) §3
> 的结构化改写，用来演示 [`TEMPLATE.md`](TEMPLATE.md) 九节怎么填。
> 证据等级：仓内文档记录的真机 / 实测条目（含同局域网延迟测量）；本文件未新增实验。

## 标题

macOS 本地网络隐私墙静默拦截未签名或 IDE 子进程工具直连头显，报 `No route to host` 且授权列表里看不到该 App。

## 设备 / 系统版本

- 设备型号：PICO Space Pro（机型 `B3110`，网络对端）
- PICO OS / 固件：PICO OS 6.3.0 / Android 16 SDK 36（仓内基线）
- 宿主系统：macOS Sequoia（15）/ Tahoe（26）及更新版本；仓内三屏现场记录使用 macOS 27.0.1
- 工具版本：`spacepro` v0.3.0 及以上（`wireless bridge-install` / `wireless up` 命令）；对照工具为系统 `adb` 与 Electron / IDE 子进程
- 核对日期：2026-12-05（结构化整理日期；原始条目核对时点为 2026-12-04）

## 类别

网络 / 无线桥接（宿主 macOS 隐私权限）。

## 现象

在 Mac 上用未签名、二次签名，或从 Electron 应用 / IDE / 沙盒终端里启动的工具，直接连接头显的局域网地址 `<headset-ip>`（RFC 1918 私网）时，连接被内核静默拒绝：

```text
$ adb connect <headset-ip>:5555
cannot connect to <headset-ip>:5555: No route to host
# 等价 errno：EHOSTUNREACH
```

反直觉的两点：

1. 网络本身正常——同一台 Mac 上的浏览器或已授权 App 可以访问头显；
2. 打开「系统设置 → 隐私与安全性 → 本地网络」，**列表里根本没有这个进程**，因此没有开关可以手动放行。

## 原因 / 证据

- **已验证（仓内条目）**：较新 macOS 的 Local Network 隐私机制要求进程的 `Info.plist` 包含 `NSLocalNetworkUsageDescription`；缺少该声明的未签名 / 二次签名进程发起局域网连接时，被隐私墙在内核层静默丢弃，表现为 `No route to host`（`EHOSTUNREACH`），且不注册到本地网络授权列表。
- **已验证（仓内实测）**：改用纯用户态 WireGuard（`tailcat`）P2P 回环后，所有工具统一访问 `127.0.0.1` 回环端口；同局域网下 `tailcat` 自动走 UDP P2P 直连，往返延迟约 `6.96 ms`，跨网段自动穿透 NAT，不经过 macOS 本地网络授权路径。
- **旁证**：[`docs/BUG_REPORTS.md`](../docs/BUG_REPORTS.md) 的兼容性行登记了同一现象（「macOS 本地网络隐私墙静默 `No route to host`（未签名进程不出现于授权列表）」，指向 PITFALLS §2.2 与 tailcat 回环方案）；OBS 被同一权限拦截的日志案例见 [`docs/WIRELESS_AND_NETWORKING.md`](../docs/WIRELESS_AND_NETWORKING.md) OBS 段。
- **推测（未在本示例复现）**：不同 macOS 小版本对「IDE 子进程继承哪个 App 的权限」的判定可能有差异；遇到新表现应按「验证方法」重新取证。

## 绕过办法

**方案 A（推荐，套件已固化）：走 `tailcat` 回环，彻底绕开本地网络权限。** macOS 始终放行 `127.0.0.1`，桥接把三个常用端口映射到头显：

| Mac 回环地址 | 头显端口 | 用途 |
| :--- | :--- | :--- |
| `127.0.0.1:15555` | `5555` | 无线 TCP ADB（`adb connect 127.0.0.1:15555`） |
| `127.0.0.1:12222` | `2222` | 静态 Ed25519 `spacepro-sshd` |
| `127.0.0.1:13342` | `3342` | 原生 4K HTTP-FLV 投屏接口 |

```bash
spacepro wireless bridge-install --dry-run   # 先看计划
spacepro wireless bridge-install --confirm   # 装 Mac 端 LaunchAgent 与 SSH 配置
spacepro wireless up --confirm              # 部署头显端 sshd 并建立回环/反连
spacepro wireless doctor                     # 验收：头显必须应答轻量命令
```

`tailcat` 是用户态 WireGuard，不占用 Android `VpnService`，可与 FlClash TUN 同时在线。真实 `tailcat.addr` 只保存在 `~/.config/spacepro/tailcat.addr`（权限 `600`），**不得提交进仓库**。

**方案 B（仅对有签名的 GUI App，如 OBS Studio）：** 打开「系统设置 → 隐私与安全性 → 本地网络」，开启对应 App 的开关，然后**彻底退出并重启该 App**；OBS 也可以直接改用回环源 `http://127.0.0.1:13342/test.flv`。

## 验证方法

1. 复现拦截（可选，用于确认是同一问题）：在出问题的终端 / IDE 子进程里执行 `adb connect <headset-ip>:5555`，记录 `No route to host`；到「本地网络」列表确认该进程不在列表中。
2. 安装并启动回环桥：依次执行上面的 `bridge-install --dry-run`、`bridge-install --confirm`、`wireless up --confirm`。
3. 验证回环通道真的通（不能只看 `adb devices`）：

   ```bash
   adb connect 127.0.0.1:15555
   adb -s 127.0.0.1:15555 shell getprop ro.product.model
   # 预期输出机型标识（B3110 对应值以真机 getprop 为准）
   spacepro wireless doctor --json
   ```

4. 让原先失败的工具改连回环地址（如 `pico-cli --device 127.0.0.1:15555`、OBS 填 `http://127.0.0.1:13342/...`），确认不再报 `No route to host`。
5. （可选）对比延迟：在桥接状态下对回环 / P2P 通道做多次轻量命令计时，与仓内记录的约 `6.96 ms` 同量级即可；网络环境不同数字会变。

可复现性：稳定复现（在缺少 `NSLocalNetworkUsageDescription` 的未签名进程 + 较新 macOS 上，直连私网地址必现；走回环后稳定绕过）。

## 是否脱敏

是。本文件不含设备序列号、真实局域网 / Tailscale IP、手机号、邮箱、令牌、私钥或含系统用户名的本机绝对路径；对端地址统一用 `<headset-ip>` 占位，`127.0.0.1` 作为协议常量保留，配置路径用 `~` 表示。

## 来源

- 仓内文档：[`docs/PITFALLS_AND_HARDWARE_BUGS.md`](../docs/PITFALLS_AND_HARDWARE_BUGS.md) §2.2「macOS Local Network 隐私墙静默拦截（`No route to host`）与 `tailcat` 回环架构」及开头总览表第 3 条
- 仓内文档：[`docs/WIRELESS_AND_NETWORKING.md`](../docs/WIRELESS_AND_NETWORKING.md)「macOS 本地网络权限（Local Network Permission）必填项」与 OBS 段
- 仓内台账：[`docs/BUG_REPORTS.md`](../docs/BUG_REPORTS.md) macOS 本地网络兼容性行
- 提交同类新发现：[`../docs/community/SUBMIT_YOUR_FINDINGS.md`](../docs/community/SUBMIT_YOUR_FINDINGS.md)；空白模板：[`TEMPLATE.md`](TEMPLATE.md)
