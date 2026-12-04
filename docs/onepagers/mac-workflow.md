# Mac 协同：三屏/串流、Apple Watch 解锁、护麦、防锁屏、键鼠、性能与清晰度

> 整理日期：2026-12-05。现场数据核验于 2026-12-04（macOS 27.0.1、PICO Connect 20.6.7、PICO OS 6.3.0），官方链接于 2026-12-05 复核。本页是操作摘要，每条结论随文附来源；完整脚本、决策树和实测数据见文末「深入阅读」。`spacepro` 是本仓库自带 CLI，未安装时用 `adb`、`system_profiler` 和系统设置替代。

## 一、先看结论

### 1. 最少要求（缺一项就会卡在识别或权限）

| 项 | 最低要求 | 来源 |
| --- | --- | --- |
| Mac | 一台 Mac；官网提供 `darwin-universal` 通用安装包（Intel/Apple Silicon 均可），现场基线为 Apple Silicon M5 Max Mac Studio；本页 sudo 方案要求 macOS 14 及以上 | [PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect)、[排障手册 §1](../MAC_CONNECTION_TROUBLESHOOTING.md)、[Watch 指南 §4](../MAC_WATCH_1PASSWORD_UNLOCK.md) |
| 线缆 | 全功能 USB-C/雷雳数据线（USB 3.x，协商 5/10 Gb/s）；纯充电线在 USB 树里不出现设备 | [排障手册 §5.1](../MAC_CONNECTION_TROUBLESHOOTING.md) |
| 软件版本 | Mac 端 PICO Connect 与头显端互联同属 20.6.7.x 轨道（官网 Space Pro 分支 20.6.7，2026-12-02 发布，要求 PICO OS 6.3.0+）；只从 picoxr.com 官方域名下载 | [PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect)、[排障手册 §1](../MAC_CONNECTION_TROUBLESHOOTING.md) |
| 系统权限 | 屏幕录制、麦克风、辅助功能、本地网络四项全部允许 PICO Connect；防火墙放行其传入连接 | [排障手册 §6](../MAC_CONNECTION_TROUBLESHOOTING.md) |
| 头显 | PICO Space Pro（型号 B3110）；要用 adb 或诊断命令时，开启开发者模式与 USB 调试并在头显内授权 | [排障手册 §5.1](../MAC_CONNECTION_TROUBLESHOOTING.md)、[Space Pro 规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 认证（强烈建议） | Apple Watch 已设密码并开启手腕检测，与 Mac 登录同一 Apple 账户、开启双重认证，两台设备同开 Wi-Fi 和蓝牙 | [Watch/1Password 指南 §2](../MAC_WATCH_1PASSWORD_UNLOCK.md) |

### 2. 推荐配置（三屏长时间办公的实测基线）

| 环节 | 推荐做法 | 实测结果 | 来源 |
| --- | --- | --- | --- |
| 主机与端口 | 视频和高速数据一律插 Mac 后置雷雳 5 / HDMI 2.1 口；Mac Studio 前置两个 USB-C 仅 10 Gb/s 数据、不支持外接显示器 | 后置口 USB 协商 10 Gb/s；M5 Max Mac Studio 最多接 5 台显示器 | [排障手册 §2.4](../MAC_CONNECTION_TROUBLESHOOTING.md)、[Apple 支持 148405](https://support.apple.com/zh-cn/148405) |
| 接线拓扑 | 优先官方「PICO 互联扩展坞」：Mac 后置雷雳用 USB-C 数据线接坞 C 口跑 Connect；要原生画面再加 HDMI 或 DP 视频线。官方定位三路输入：DP 接电脑、HDMI 接主机、USB-C 接掌机，实体键切换 | 坞 USB-C 档稳定枚举三块 3840×2160@90 虚拟屏；坞 HDMI 档为一块 4K30 物理屏加两块 4K90 虚拟屏 | [三屏现场记录](../MAC_THREE_DISPLAY_FIELD_REPORT.md)、[Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro/) |
| 清晰度 | 虚拟屏默认 3840×2160@90（macOS 逻辑尺寸「看起来像 1920×1080」）；HDMI 物理屏 4K 只列 25/30 Hz，要顺滑改 2560×1440@60 或 1920×1080@60/100/120 | HDMI 档 EDID 呈 4K30 上限画像（首选 4K29.999 Hz，TMDS 时钟 340 MHz，FRL=0） | [三屏现场记录](../MAC_THREE_DISPLAY_FIELD_REPORT.md)、[显示检查说明](../MAC_DISPLAY_CHECK.md)、[Apple HDMI 说明 108928](https://support.apple.com/zh-cn/108928) |
| 网络 | Mac 走有线以太网；头显连同一路由器的 5 GHz Wi-Fi（Wi-Fi 7 协商速率 1.4–2.4 Gb/s）；路由器不要双频合一把设备踢到 2.4 GHz | 现场 Mac 10 Gb/s 有线、头显连 5 GHz 信道 44，三路串流正常 | [三屏现场记录](../MAC_THREE_DISPLAY_FIELD_REPORT.md)、[无线网络文档](../WIRELESS_AND_NETWORKING.md) |
| 认证与凭据 | Apple Watch 解锁 Mac 和批准系统授权；1Password 开 Watch 解锁、CLI 集成与 SSH Agent；sudo 启用 Apple 原生 Touch ID 模块 | 头显遮挡面部不影响 Watch 近距解锁；`op` 授权可手表双击批准 | [Watch/1Password 指南](../MAC_WATCH_1PASSWORD_UNLOCK.md) |
| 防锁屏 | 保活只绑定头显「佩戴且唤醒」状态，用短 TTL `caffeinate` 续期；摘下头显立即恢复常规锁屏 | 头显 `dumpsys power` 的 `mWakefulness` 与 `mProximityPositive` 两个只读状态可判定 | [Watch 指南 §5](../MAC_WATCH_1PASSWORD_UNLOCK.md) |
| 麦克风 | 外接 USB 麦配合 `audio-guard` 守护；关闭 Connect「自动切换默认麦克风」 | 已证实 Connect 会在重连/唤醒后把默认输入切到 PICO 虚拟麦，并对外部 USB 麦写入硬件静音 | [排障手册 §5.5](../MAC_CONNECTION_TROUBLESHOOTING.md)、[缺陷库 §1.1](../PITFALLS_AND_HARDWARE_BUGS.md) |
| 手机验证码 | 用 macOS「iPhone 镜像」在虚拟屏里看通知、短信和验证器码；实体 iPhone 全程保持锁屏 | 同 Apple 账户近距即可；亲手拿起解锁实体手机时镜像自动断开 | [Watch 指南 §6](../MAC_WATCH_1PASSWORD_UNLOCK.md) |

### 3. 别踩的坑

| # | 坑 | 后果 | 正确做法 | 来源 |
| --- | --- | --- | --- | --- |
| 1 | 用纯充电线或低价数据线 | USB 树完全无设备，或只协商 480 Mb/s（回落 USB 2.0） | 换确认能传数据的全功能线；C 头旋转 180° 重插；用后置口 | [排障手册 §5.1](../MAC_CONNECTION_TROUBLESHOOTING.md) |
| 2 | 坞上切换输入档后马上反复拔插 | 切档后 46–48 秒显示列表曾为空，三屏在 116–235 秒才重建 | 切档后等满 3 分钟再判定失败，重建中途不要拔线 | [排障手册 §2.2](../MAC_CONNECTION_TROUBLESHOOTING.md) |
| 3 | 三屏已分配还点「添加屏幕」 | 实际申请第四块虚拟屏，约 2 秒后创建返回 -1；官方上限就是 3 个桌面模拟屏 | 三屏齐了不要再点添加；需要重分配就完整重启 Connect | [排障手册 §5.4](../MAC_CONNECTION_TROUBLESHOOTING.md)、[PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect) |
| 4 | 重连后头显里只剩两块屏 | 已登记缺陷 BUG-2026-001（已外发待回复）：被停止的 Display 0 不会被自动重新订阅 | `Cmd+Q` 退出 Connect 后按标准序列重连；切坞 USB-C 档复测；不要重复发送同一主题反馈 | [缺陷登记册](../BUG_REPORTS.md)、[排障手册 §5.4](../MAC_CONNECTION_TROUBLESHOOTING.md) |
| 5 | 指望坞 HDMI 输入出 4K60 | 实测 EDID 只提供 4K25/30；4K60/90 最可能走 DP 档（Mac 雷雳转 DP 接坞 DP IN），该路径尚未实测 | 先用 1440p60/1080p120 保流畅；DP 路径按现场 QA 清单单测 | [三屏现场记录](../MAC_THREE_DISPLAY_FIELD_REPORT.md) |
| 6 | 放任 Connect 管理默认麦克风 | 每次 USB 重插、无线重连、休眠唤醒或会话重建，默认输入被切到 PICO 虚拟麦，外接 USB 麦被静音 | Connect 内关闭「自动切换默认麦克风」，或安装 audio-guard 自动恢复 | [缺陷库 §1.1](../PITFALLS_AND_HARDWARE_BUGS.md) |
| 7 | 同时运行 PICO Developer Center、scrcpy、PicoCast | 争抢同一 `ps_server` 句柄导致断连；不带 `--no-audio` 的 scrcpy 还会把头显音频路由切坏 | 排障时彻底退出互斥软件；所有 scrcpy 加 `--no-audio` | [缺陷库 §3.5/§1.2](../PITFALLS_AND_HARDWARE_BUGS.md)、[工具链文档](../TOOLCHAIN_AND_WORKFLOWS.md) |
| 8 | 把 Mac 锁屏/息屏设成「永不」 | 摘下头显离开工位后 Mac 仍处于解锁态 | 用佩戴联动保活：短 TTL 断言，摘下即释放，恢复原锁屏策略 | [Watch 指南 §5](../MAC_WATCH_1PASSWORD_UNLOCK.md) |
| 9 | 以为 Apple Watch 能完成所有认证 | 重启后 FileVault 首次解密必须输 Mac 密码；Apple Pay、App Store 购买、银行类和 iOS 端 Face ID 保护项不能用手表代签 | 重启后先输一次 Mac 密码；敏感手机操作摘头显刷脸或改用 Mac 端 1Password | [Watch 指南 §2/§6](../MAC_WATCH_1PASSWORD_UNLOCK.md) |
| 10 | 无线模式找不到设备 | 本地网络权限缺失、防火墙拦 UDP、代理 TUN、路由器 AP 隔离、双频合一 | 按第 3 步权限表和第三节命令逐项排查；急用先插 USB | [排障手册 §5.3/§6](../MAC_CONNECTION_TROUBLESHOOTING.md) |

## 二、上手步骤

### 1. 装软件并对齐版本
只从 [PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect) 下载 Space Pro 轨道的 macOS universal DMG（2026-12-05 页面文件名为 `PICOConnect-v20.6.7.6-darwin-universal-CN.dmg`；本机留存安装包为 20.6.7.8，完整四段版本以 App 内「关于」为准）。安装时按提示装内置 PICO Streaming Service（独立版本轨道，现场为 2.5.6.7，不要误当成 20.6.7.x）。Mac 端与头显端互联都应为 20.6.7.x；头显端可用下面的只读命令核对（方法见[排障手册 §1](../MAC_CONNECTION_TROUBLESHOOTING.md)）：

```sh
adb devices -l
adb -s <serial> shell dumpsys package com.picovr.picostreamassistant | grep versionName
```

### 2. 接线（直连或经官方扩展坞）
- **直连拓扑**：Mac 后置雷雳/USB-C 口 → 全功能数据线 → Space Pro 外置计算盒 USB-C 口。头显与计算盒之间是出厂固定的聚合光纤线（标称 100 Gbps），不要弯折或拔插头显侧线根。
- **扩展坞拓扑**：Mac 后置雷雳 → USB-C 数据线 → 坞 USB-C 输入（承载 Connect USB 通道，实测协商 10 Gb/s）；需要 Mac 原生画面进头显时，再加 Mac HDMI → 坞 HDMI IN，或 Mac 雷雳转 DisplayPort → 坞 DP IN。坞供电口接电源，坞专用连接线接计算盒，用坞上实体键切换三路输入。
- 不要拔坞到计算盒的专用线；不要在串流负载中插拔坞供电口（廉价坞 PD 断电会导致总线复位）。官方线材要求见 [PICO 互联线材页](https://www.picoxr.com/cn/software/pico-connect/wire)；接线拓扑与现场数据见[排障手册 §2](../MAC_CONNECTION_TROUBLESHOOTING.md)和[三屏现场记录](../MAC_THREE_DISPLAY_FIELD_REPORT.md)。

### 3. 授予四项权限并检查防火墙
打开系统设置 → 隐私与安全性（防火墙在「网络」设置），按下表核对：

| 设置项 | 位置 | 缺失或异常表现 |
| --- | --- | --- |
| 屏幕录制 | 隐私与安全性 → 屏幕录制 → PICO Connect | 虚拟屏黑屏/无画面；App 更新后开关可能失效，可关再开或移除后重启 App |
| 麦克风 | 隐私与安全性 → 麦克风 → PICO Connect | 头显麦克风无输入；与第 7 步的抢麦缺陷无关 |
| 辅助功能 | 隐私与安全性 → 辅助功能 → PICO Connect | 头显内无法用 Mac 键鼠操作桌面 |
| 本地网络 | 隐私与安全性 → 本地网络 → PICO Connect | 无线模式找不到设备；USB 模式下 LAN 通道不可用但 USB 通道通常仍工作 |

只读检查防火墙：`/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate` 看开关，`/usr/libexec/ApplicationFirewall/socketfilterfw --listapps | grep -i -A1 pico` 看 PICO 项。防火墙开启且 PICO 相关项为拒绝时，在图形界面把 `PICO Connect.app` 与 PICO Streaming Service 下的 `ps_server` 设为允许传入连接（命令行改规则需要管理员权限，不在本页自动执行）。来源：[排障手册 §6](../MAC_CONNECTION_TROUBLESHOOTING.md)。

### 4. 摆三屏、选清晰度、做验收
1. 在 Mac「系统设置 → 显示器」把每块 `PICO Streaming Display` 设为**扩展桌面**（不要镜像或关闭），按头显中的物理排列拖动对齐；排列顺序决定鼠标跨屏方向。
2. 刚切换坞输入档时先等满 3 分钟，再运行检查（输出读法见[显示检查说明](../MAC_DISPLAY_CHECK.md)）：

```sh
spacepro mac display-check --json                    # 屏数、输出像素、逻辑尺寸、刷新率
spacepro mac display-check --stream-status --json    # 每屏启停请求与近 30 秒编码区间
```

3. 清晰度按第一节推荐表选择：三屏办公用默认 4K90 虚拟屏；HDMI 物理屏觉得 30 Hz 不顺，就降到 2560×1440@60 或 1920×1080@120 试。桌面静止时编码帧率自动降低、码率很小（现场三路静态办公按时长加权平均仅 0.24–2.6 Mb/s，且记录 0 编码丢帧），这是正常行为，不等于卡顿。官方码率上限为有线 1000 Mb/s、无线 600 Mb/s（[PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect) 2026-12-05 复核），实际码率随画面运动变化，办公场景远低于上限，不必追求跑满。
4. 严格验收用仓库[离线三屏测试卡](../../examples/display-cadence/index.html)：在 GitHub 文件页选 **Download raw file**，用浏览器把 HTML 打开为三个独立窗口，分别拖到三块桌面并依次选择屏幕 1、2、3；在头显内确认三个标签、帧号持续递增、鼠标能按排列次序跨屏。遇到 1–2 秒停顿时点「标记刚才的卡顿」，记录本地时间和受影响的屏。完整复测清单见[三屏现场记录 QA 清单](../MAC_THREE_DISPLAY_FIELD_REPORT.md)。

### 5. 键鼠与跨屏
辅助功能权限开启后，头显内可直接用 Mac 键盘鼠标操作三块桌面，Connect 窗口提供连接设备、分辨率、键盘、断开等控件，官方支持「PC 键鼠双端控制」和键盘自动透出。若 `adb devices` 同时列出 USB、环回和局域网多个 transport，脚本中指定设备必须显式 `-s <serial>`，否则报 `more than one device/emulator`。来源：[排障手册 §5.2/§6](../MAC_CONNECTION_TROUBLESHOOTING.md)、[Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro/)。

### 6. Apple Watch 解锁与凭据打通
1. 前提：Mac 与 Apple Watch 登录同一 Apple 账户并开启双重认证；两台设备都开 Wi-Fi 和蓝牙；Watch 设密码并在 Watch App → 密码 → 手腕检测中开启；Mac 不要开启「互联网共享」（会与手表近距解锁冲突）。
2. 开启路径：系统设置 → 触控 ID 与密码 → Apple Watch → 打开当前手表的开关「使用 Apple Watch 解锁你的 App 和 Mac」。日常唤醒自动解锁；解锁系统设置、查看密码、安装 App、批准 1Password 等请求时，在手表上震动提示后**双击侧边按钮**批准。硬边界：重启或冷开机后 FileVault 解密前必须输 Mac 密码；退出登录后的首次登录也要密码。
3. 1Password：Settings → Security 勾选 **Unlock using Apple Watch**（保留 Touch ID 备用）；Settings → Developer 开启 **Integrate with 1Password CLI** 和 **Use the SSH Agent**。CLI 会话三条官方规则：单终端 10 分钟无活动过期、持续活跃满 12 小时强制失效、1Password 桌面端一旦锁定所有 CLI 会话立即吊销。SSH 私钥留在 1Password agent socket 后，用 `ssh-add -l` 能列出公钥即正常；Git 提交签名可走 1Password 的 `op-ssh-sign`，签名时手表双击批准。
4. sudo（可选）：macOS 14 起 `/etc/pam.d/sudo` 内置 `include sudo_local`，把配置写在 `/etc/pam.d/sudo_local` 可跨升级保留。启用 Apple 原生 Touch ID 模块：

```sh
sudo cp /etc/pam.d/sudo_local.template /etc/pam.d/sudo_local
sudo sed -i '' 's/^#auth/auth/' /etc/pam.d/sudo_local
sudo -k && sudo -v
```

改 PAM 前先在另一个独立终端执行 `sudo -s` 保留一个 root 回滚窗口，新标签验证无误后再关闭。`tmux`/`screen` 内 sudo 脱离 GUI 会话，不弹 Touch ID/Watch，会回退密码；SSH 远程登录同样安全回退密码。无 Touch ID 的 Mac mini/Mac Studio 可审查源码后自行编译开源 `pam-watchid` 模块。完整 SSH config、Git 签名、pam-watchid 与排障见 [Watch/1Password 指南](../MAC_WATCH_1PASSWORD_UNLOCK.md)。配完可用仓库 CLI 做一次只读体检：`spacepro mac watch-check` 逐项核对 Watch 自动解锁状态、1Password Watch/CLI/SSH Agent、`sudo_local` 与 iPhone 镜像安全边界，全程不改设置（命令清单见 [能力地图](../CAPABILITY_MAP.md)）。

### 7. 护麦：虚拟设备与外接麦互不抢占
1. 在 Mac「系统设置 → 声音」查看输入/输出列表，应包含 `PICO 虚拟扬声器` 和 `PICO 虚拟麦克风`（两个 HAL 驱动，48 kHz/2ch，随 Streaming Service 安装）。列表里完全没有时，按第 9 步重装 Connect 并重启 Mac。
2. 只读审计（把麦名换成你实际的 USB 麦）：`spacepro mac audio-guard audit --prefer-mic "你的 USB 麦名称"`，读取默认输入与静音状态。
3. 若默认输入被切走或外接麦无声：在 PICO Connect 界面关闭「自动切换默认麦克风」；或退出 Connect 后把配置中的 `changeDefaultMic` 改为 `false`（软件更新/重置可能还原）。需要兜底就安装事件守护：`spacepro mac audio-guard install --prefer-mic "你的 USB 麦名称" --fix-pico-settings --confirm`，随后用 `spacepro mac audio-guard status` 确认。
4. 蓝牙耳机（AirPods 等）在任意 App 打开蓝牙麦克风时会退化为 16 kHz 单声道：把系统输入锁定为独立 USB 麦或 Mac 本机麦，蓝牙只作 A2DP 输出。若用过不带 `--no-audio` 的 scrcpy 导致头显外放无声，运行 `spacepro system audio-doctor` 修复路由。依据见[排障手册 §5.5](../MAC_CONNECTION_TROUBLESHOOTING.md)与[缺陷库 §1.1/§1.2](../PITFALLS_AND_HARDWARE_BUGS.md)。

### 8. 防锁屏：把保活绑在佩戴状态上
不要直接把息屏锁屏设为「永不」。正确做法是用 adb 只读头显电源状态：仅当 `mWakefulness=Awake`（头显唤醒）且 `mProximityPositive=true`（距离传感器确认佩戴）同时成立时，每 20 秒续一次短 TTL 断言 `caffeinate -diu -t 35`（`-d` 防显示器休眠、`-i` 防系统空闲休眠、`-u` 声明用户活跃）；摘下头显、头显休眠或断开后不再续期，断言约 35 秒内自动清空，Mac 按原有安全策略锁屏并锁定 1Password。守护用当前用户级 LaunchAgent 托管（`~/Library/LaunchAgents/` 下的 plist），无需提权，注销即停止。核验命令 `pmset -g assertions | grep -i caffeinate`：佩戴约 20 秒后应看到 caffeinate 持有电源断言，摘下约 35 秒后应无输出。完整零硬编码探测脚本、LaunchAgent plist 和加载命令见 [Watch/1Password 指南第五节](../MAC_WATCH_1PASSWORD_UNLOCK.md)。不想手写脚本时，仓库 CLI 已封装同一守护：`spacepro mac keepawake install --confirm` 安装同名用户级 LaunchAgent `local.spacepro.wear-guard`（默认 20 秒轮询、断言 TTL 45 秒，可用 `--interval-sec`、`--hold-sec` 调整），`spacepro mac keepawake status` 查状态、`spacepro mac keepawake uninstall` 移除；CLI 默认 TTL 比手写脚本的 35 秒略长，摘下后最多约 45 秒释放（命令清单见 [能力地图](../CAPABILITY_MAP.md)）。

### 9. 标准拔插恢复序列与重装边界
所有识别故障先按同一序列处理：`Cmd+Q` 退出 PICO Connect（只关窗口不算退出，可用 `pgrep -fl "PICO Connect.app|/ps_server"` 确认）→ 拔 Mac 端数据线 → 等 5–10 秒让总线复位 → 检查线缆和后置端口（有单面导通史就把 C 头转 180°）→ 重插并戴上头显，弹窗时勾选「一律允许使用这台计算机进行调试」→ 打开 Connect，首次枚举后等 30–60 秒让虚拟屏重建（刚切坞档延长到 3 分钟）→ 验收三件套：

```sh
adb devices -l
spacepro mac display-check --json
system_profiler SPUSBDataType
```

同一序列连续 3 次失败，再按[排障手册](../MAC_CONNECTION_TROUBLESHOOTING.md)第 4–7 节分诊；需要重装时只从官网下载 DMG 覆盖安装并重装 Streaming Service，重置设置前把配置目录改名备份（`~/Library/Application Support/PICO Connect TMP`），不要直接删除。

## 三、常用检查命令速查

| 目的 | 命令 | 正常 / 异常判读 |
| --- | --- | --- |
| USB 设备树 | `system_profiler SPUSBDataType` | 见 Pico/Space Pro（官方 VID `0x2d40`），协商 10/5 Gb/s；只有 480 Mb/s 说明线或口降级 |
| ADB 设备 | `adb devices -l` | 序列号脱敏写作 `PB3110****` 且状态 `device`；`unauthorized` 需在头显内确认调试授权 |
| 显示器模式 | `spacepro mac display-check --json` | `data.status=ok`；屏数与所选拓扑一致（USB-C 档目标三块 4K90） |
| 串流遥测 | `spacepro mac display-check --stream-status --json` | 近 30 秒各屏有编码区间；三块区间重叠才标记 `three_overlapping_encoder_intervals_observed` |
| 无线链路 | `spacepro wireless status --wifi-only --json` | 头显在 5/6 GHz 且协商速率正常；6 GHz 可用性受当地法规和机型版本限制 |
| 音频审计 | `spacepro mac audio-guard audit --prefer-mic "<麦名>"` | 默认输入是目标 USB 麦且静音状态为关 |
| 电源断言 | `pmset -g assertions` | 佩戴联动运行时有 caffeinate 断言；摘下后干净释放 |
| 防火墙状态 | `/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate` | 防火墙开启时 PICO Connect 与 ps_server 必须允许传入 |

命令语义与出处：[排障手册 §9.1](../MAC_CONNECTION_TROUBLESHOOTING.md)、[MAC_DISPLAY_CHECK.md](../MAC_DISPLAY_CHECK.md)、[三屏现场记录](../MAC_THREE_DISPLAY_FIELD_REPORT.md)。

## 深入阅读

- [Mac 与 PICO Space Pro 连接故障排查指南](../MAC_CONNECTION_TROUBLESHOOTING.md)：版本基线、两种接线拓扑能力矩阵、识别失败决策树、权限与防火墙、重装步骤、6 次拔插演练记录表。
- [Mac 三屏桌面现场记录](../MAC_THREE_DISPLAY_FIELD_REPORT.md)：2026-12-04 坞 HDMI/USB-C 两档实测数据、1–2 秒停顿复现方法、QA 复测清单、提给 PICO 的四条反馈。
- [Mac 桌面分辨率与刷新率检查](../MAC_DISPLAY_CHECK.md)：`display-check` 输出列语义与 `--stream-status` 遥测读法。
- [Mac × Apple Watch × 1Password 无感安全工作流](../MAC_WATCH_1PASSWORD_UNLOCK.md)：Watch 解锁边界、op 会话规则、SSH Agent 与 Git 签名、sudo PAM、佩戴联动守护完整脚本。
- [Pitfalls and Hardware Bugs（缺陷库）](../PITFALLS_AND_HARDWARE_BUGS.md)：抢麦静音、本地网络隐私墙、扩展坞与线材、PICO Connect 与 PDC 互斥等已登记问题。
- [无线与网络](../WIRELESS_AND_NETWORKING.md)：Wi-Fi 频段、双频合一、macOS AWDL 周期卡顿与降速排查。
- [Agent 上手 Playbook](../AGENT_ONBOARDING_PLAYBOOK.md)：开发者模式、USB 调试、全功能线、同网 Wi-Fi 新手四步。
- [缺陷登记册](../BUG_REPORTS.md)：BUG-2026-001（三屏订阅只剩两块）等统一台账与反馈状态。
- [离线三屏测试卡](../../examples/display-cadence/index.html)：三屏独立动态计数与卡顿标记页面，验收用。
