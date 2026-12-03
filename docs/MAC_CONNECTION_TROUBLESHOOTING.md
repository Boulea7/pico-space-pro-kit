# Mac 与 PICO Space Pro 连接故障排查指南

> 文档性质：Mac ↔ PICO Space Pro（机型 `B3110` / 代号 `swan`）连接专题排障手册，覆盖两种接线拓扑、版本基线、识别失败决策树、权限与防火墙、Connect 修复、拔插恢复演练记录表。
> 核验日期：2026-12-04（CST）。本机环境为 macOS 27.0.1（Build 26A434）+ M5 Max Mac Studio；所有版本号均在当日只读复核。
> 隐私口径：本文不含设备完整序列号（统一写作 `PB3110****`）、局域网私有地址（统一写作 `<headset-ip>`）、Wi-Fi 名称/密码、令牌、个人邮箱与 `/Users/<用户名>` 绝对路径；配置路径一律用 `~` 开头。
> 证据约定：每条事实标注来源。仓库内文档用相对链接；本机命令核验标注命令与日期；公开资料附 URL。标 **待实测** 的条目表示截至 2026-12-04 没有取得真机闭环证据，不要当作已验证结论。

## 关联文档

- [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)：2026-12-04 三屏现场记录、坞 HDMI/USB-C 两档实测数据、QA 复测清单、给 PICO 的四条反馈。
- [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)：`spacepro mac display-check` 输出语义与 `--stream-status` 遥测读法。
- [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md)：缺陷库，重点 §1.1 抢麦静音、§2.2 本地网络隐私墙、§3.1 开发者模式/ADB、§3.4 扩展坞与线材、§3.5 PICO Connect 与 PDC 互斥。
- [WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md)：无线链路、本地网络权限、网络降速因素。
- [AGENT_ONBOARDING_PLAYBOOK.md](AGENT_ONBOARDING_PLAYBOOK.md)：新手四步（开发者模式、USB 调试、全功能线、同网 Wi-Fi）。
- [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md)：连接主题缺口核查（P07 坞矩阵、P08 第三屏、P11 拓扑排障、U-6 坞 DP 待测格）。
- [research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md)：2026-12-04 公开来源横向调研（版本包名、坞三路输入、HDMI 带宽分层、来源表）。

---

## 1. 版本基线（排障前先对齐）

PICO Connect 是「Mac 端 App + 内置 Streaming Service（`ps_server`）+ 头显端互联应用」三段结构：Mac 端 App 与头显端互联应用同属 **20.6.7.x** 轨道（2026-12-04 两端均核到 20.6.7）；内置 Streaming Service 走独立版本号轨道（本次为 **2.5.6.7**，随 Mac App 安装，不与 20.6.7 对齐，排障对齐时不要把它误当成 20.6.7.x）。2026-12-04 只读核验结果：

| 组件 | 已核验版本 | 核验方式（来源） |
| --- | --- | --- |
| Mac 端 PICO Connect（`/Applications/PICO Connect.app`，Bundle ID `com.bytedance.picoconnectpcswan.desktop`，Electron） | Info.plist 版本号 **20.6.7** | `defaults read "/Applications/PICO Connect.app/Contents/Info.plist" CFBundleShortVersionString`，2026-12-04 本机只读执行 |
| Mac 留存的官方安装包 | `PICOConnect-v20.6.7.8-darwin-universal-CN.dmg`（约 414 MB，2026-12-02 下载） | `ls -lh ~/Downloads/PICOConnect-*.dmg`，2026-12-04 只读执行；安装记录见交接摘要 DIGEST_antigravity §1（DMG 过 EULA、`codesign --verify --deep --strict` 通过） |
| 官网页面调研时的 macOS 包名 | `PICOConnect-v20.6.7.6-darwin-universal-CN.dmg`（页面口径，可能随发布滚动） | [research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 来源表与第 17 行 |
| Mac 端 PICO Streaming Service（`ps_server`，pkg id `com.picoxr.streaming.swan.service`，装于 `/Library/Application Support/PICO Streaming Service.app`，含两个 PICO HAL 虚拟音频驱动） | **2.5.6.7** | `defaults read "/Library/Application Support/PICO Streaming Service.app/Contents/Info.plist" CFBundleShortVersionString`，2026-12-04 只读执行；安装记录见 DIGEST_antigravity §2.1 |
| 头显端 PICO 互联（包名 `com.picovr.picostreamassistant`） | versionName **20.6.7**（versionCode `2006007000`） | 2026-12-04 只读执行 `adb shell dumpsys package com.picovr.picostreamassistant`，在输出中查 `versionName` |
| 头显系统 / 机型 | PICO OS **6.3.0**（`ro.pui.build.version=6.3.0`）/ 型号 `B3110`（代号 swan，SM8850P，Android 16） | 2026-12-04 只读 `adb shell getprop`；基线见 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) 文头 |
| Mac 系统 / adb | macOS **27.0.1**（26A434）；Android Platform-Tools **37.0.3**（adb 1.0.41，`/opt/homebrew/bin/adb`） | `sw_vers`、`adb version`，2026-12-04 只读执行 |
| 可能冲突的串流软件 | PICO Developer Center **1.5.1**（`/Applications/PICO Developer Center.app`） | 本机 `/Applications` 列表与 DIGEST_antigravity §2.1；互斥规则见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.5 |

说明：App 内「关于」面板显示的完整四段 build（20.6.7.6 / 20.6.7.8 等）以你机器上的实际显示为准，建议把核对结果填进第 8 节演练表。官方下载页：[PICO 互联（PICO Connect）](https://www.picoxr.com/cn/software/pico-connect)。

---

## 2. 两种接线拓扑与各自支持的能力

先明确物理结构：Space Pro 是分体设计，**头显本体（约 264 g）与外置计算盒（约 390 g，型号 B3110）之间是出厂固定的 10 芯聚合光纤线（标称 100 Gbps，头显侧不可插拔）**；用户需要接线的是 **Mac 到外置计算盒**这一段（来源：[WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md) 第六节规格表、[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4.5）。

### 2.1 拓扑 A：Mac 雷雳 5 / USB-C 直连计算盒

```text
Mac（优先后置雷雳 5 / USB-C 口）
  │  全功能 USB-C 或雷雳数据线（支持 USB 3.x 数据，协商 5/10 Gb/s；
  │  不能用纯充电线；视频路径需支持 DP Alt Mode / 雷雳）
  ▼
PICO Space Pro 外置计算盒（B3110 / swan，USB-C 口）
  │  出厂固定聚合光纤线（用户不要弯折、拉扯头显侧线根）
  ▼
PICO Space Pro 头显
```

已验证事实：

- 2026-12-02 首发日即按此拓扑完成取证与首连：Mac 后置第 4 个雷雳/USB4 口（AppleT8142 USBXHCI），USB 初接协商 **10 Gb/s**；USB 设备厂商 ID `0x2d40`（PICO 官方 VID），产品 ID 初为 `0x00c1`，两次重插雷雳线后变为 `0x00c5` 并出现 ADB 接口（`ff/42/01`），`adb devices` 显示已授权（来源：2026-12-02 `ioreg`/`system_profiler`/`adb` 取证，交接摘要 DIGEST_antigravity §1 时间线与 §2.1）。
- 同一取证中 USB 树可见三个接口：PICO 私有 CSP 通道（class `ff/ff/00`）、MTP（`06/01/01`）、ADB（`ff/42/01`）；PICO Connect 的 `ps_server` 经 **USB CSP + 局域网 TCP 双通道**连上头显，首批建立两路 `PICO Streaming Display`（2560×1440@90 H.265）（来源：DIGEST_antigravity §1，agy_00）。
- DP Alt Mode 在该直连链路上出现过 2-lane 预协商、端口 HPD 断言，但 DP 子节点始终 `No Link / SinkCount=0`，即**原生 DP 视频直连当时未训练成功**（来源：DIGEST_antigravity §2.1）。这与官方把 DP 直连/扩展坞作为公测路径的现状一致（[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第五节）。

### 2.2 拓扑 B：经官方 PICO 互联扩展坞

2026-12-04 现场使用的接线（来源：[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 开头与 QA 表）：

```text
【2026-12-04 现场实际接线】
Mac Studio 后置 HDMI 2.1 ──HDMI 线──────────▶ 官方扩展坞 HDMI 输入（HDMI IN）
Mac 后置雷雳 5 ──USB-C 数据线────────────────▶ 官方扩展坞 USB-C 输入（承载 Connect USB 通道）
Windows 主机 DP ─────────────────────────────▶ 坞 DP 输入（DP IN，现场已插线、未选用）
官方坞供电口 ──PD 电源（现场由充电口供电）
官方坞专用连接线 ──▶ Space Pro 外置计算盒 ──固定光纤──▶ 头显
坞上实体键：HDMI / DP / USB-C 三路视频输入一键切换

【Mac 单测 DP 档的推荐接法（未测，待硬件窗口）】DP IN 同一口不能同时插两根线，
测试时先换下现场的 Windows DP 线，再改接：
Mac 后置雷雳 5 ──USB-C/雷雳转 DisplayPort 线──▶ 坞 DP 输入（DP IN）
```

关键事实与边界：

- 官方坞提供 **DP、HDMI、USB-C 三路视频输入 + 实体键切换**，定位是把电脑/主机/掌机画面变成头显内 4K 空间大屏（官方通稿 2026-12-03，转引于 [research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第 24、97 行；官方页 [PICO 互联](https://www.picoxr.com/cn/software/pico-connect)）。
- Space Pro 计算盒的相机/接收 HAL 暴露 `DP_IN0`/`DP_IN1` 专用有线视频接收通路，是面向**官方坞**的专有 Rx 管线；普通笔记本 USB-C/HDMI 扩展坞是 Host Tx → Sink 单向输出，把 Mac/主机的 HDMI 反向插进普通坞不会出画面（来源：[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4.4）。
- **HDMI 档实测**：Mac 内置 HDMI 2.1 → 坞 HDMI 输入，Mac 枚举到一块 `3840×2160 @ 29.999 Hz` 物理屏（HDR 开，逻辑「看起来像 1920×1080」）加两块 `PICO Streaming Display`（3840×2160@90）。从坞 HDMI 对端读到的 EDID：首选 4K29.999 Hz，CTA 4K 仅 VIC 94/95（25/30 Hz），最大 TMDS 时钟 340 MHz、FRL=0，呈 HDMI 1.4 档（4K30 上限）画像；EDID 名称字符串为 `AORUS FO32U2P`。Mac 侧 4K 只列 25/30 Hz，但 2560×1440 有 60 Hz、1920×1080 有 60/100/120 Hz（来源：[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 16–18 行 EDID/模式表；EDID 名称另见该文第 65 行「提给 PICO 的反馈」第 1 条）。
- **USB-C 档实测**：按坞实体键切到 USB-C 并等待桌面重建后，Mac 两种显示查询均读到**三块 3840×2160@90 互联虚拟屏**；同一 C 口 USB 链路协商 **10 Gb/s**；系统记录 DP 引脚预留但 HPD 为低、活动通道与接收端数量均为 0，Mac 未枚举到原生 DP 显示器（来源：[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 29–34 行）。即该档当前承载的是 **USB 数据 + PICO Connect 虚拟屏**，不是原生 DP Alt Mode 视频输入；坞 C 口何时协商 DP Alt Mode、USB 数据与 DP 视频是否互斥，**待实测**（[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P07、U-6）。
- **DP 档（Mac → 坞 DP IN）未测**：现场坞 DP 口接的是一台 Windows 主机且未选用；Mac 单测 DP 路径的推荐接法是 Mac 后置雷雳口 → USB-C/雷雳转 DisplayPort 线 → 坞 DP 输入（来源：[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) QA 表第 83 行；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P09/U-7）。调研推断 DP 是获得 4K60/4K90 原生输入最可能的路径（4K90 非标准 HDMI CTA 时序，官方「DP 直连最高 4K 90 Hz」口径强烈指向 DP），但在实测前标 **待实测**（[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第 112 行）。
- **切档有明显重建时间**：现场切到 USB-C 后 46–48 秒显示列表一度为空，约 48 秒出现一块无名 1080p60 临时虚拟屏（存续约 51 秒），116 秒三块 `PICO Streaming Display` 重建（编号 1 一度为 2560×1440@90），235–362 秒复查稳定为三块 4K90；SDK 另记录一次设备断开后约 0.60 秒重开，桌面流随后单独停止并重建（来源：[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 24–36 行）。**切坞输入档后至少等待 3 分钟再判定失败，不要在重建中途反复拔插。**

### 2.3 拓扑 × 能力对照矩阵

状态含义：✅ 本机已实测验证；⚠️ 有限制或仅部分验证；❓ 未实测/待窗口。脚注对应表后来源编号。

| 能力 | A：雷雳5/USB-C 直连计算盒 | B：坞 · USB-C 档（Mac→坞 C 数据线） | B：坞 · HDMI 档（HDMI 视频线 + C 数据线） | B：坞 · DP 档（Mac→坞 DP 线） |
| --- | --- | --- | --- | --- |
| PICO Connect 识别与连接 | ✅ 12-02 首连成功，USB CSP + LAN 双通道 [1] | ✅ 12-04 稳定枚举，USB 10 Gb/s [2] | ✅ 依赖另接的 Mac→坞 USB-C 数据线 [2] | ❓ DP 线是否同时承载 Connect 数据待实测 [4] |
| ADB / 开发者调试 | ✅ PID `0x00c5`、授权后 `adb devices` 可见 [1][5] | ✅ 同一 USB 数据通道；2026-12-04 核查 USB 传输稳定 [3-GAPS] | ✅ 依赖另接的 C 数据线 | ❓ 待实测 |
| PICO Connect 虚拟桌面屏（Mac 桌面进头显） | ✅ 首批两路 90 Hz H.265 [1]；直连下三屏 4K90 未单独留证 ❓（协议与坞 C 档相同） | ✅ 三块 3840×2160@90 [2] | ✅ 现场两块 4K90 虚拟屏 + 一块物理 HDMI 屏 [2]；为何只订阅两块见 §5.4 | ❓ 待实测 |
| 外部视频输入（Mac 原生画面作为头显外接显示） | ⚠️ DP Alt Mode 预协商但链路未训练成功 [1]；官方支持路径以坞/公测线材为准 [6] | ⚠️ 现场无原生 DP 枚举（HPD 低、通道 0），实际走 USB+虚拟屏 [2] | ✅ 出画，但 EDID 锁 4K25/30（HDMI 1.4 画像）；1440p60/1080p 可选 [2] | ❓ 未测；预期 4K60/90 最佳路径 [4][6] |
| 有线串流码率上限口径 | 官方 USB 有线最高 1000 Mbps [6]；实际编码码率随画面变化（静态办公三路平均仅 0.24–2.6 Mb/s）[2] | 同左 | 同左 | 同左 |
| 无线（Wi-Fi/局域网）通道 | 与接线无关，可作为补充/备用通道；官方无线 H.264 上限 600 Mbps [6] | 同左 | 同左 | 同左 |
| 供电 | ⚠️ 计算盒支持 100W USB-C PD 充电（官方规格页 [7]）；Mac 雷雳口供电能否满足长时高负载待实测 | ✅ 坞供电口统一供电（现场配置）[2] | ✅ 同左 | ✅ 同左 |

来源编号：

- [1] 2026-12-02 首发日 USB/DP/安装取证（`ioreg`、`system_profiler`、`adb`、安装记录），交接摘要 DIGEST_antigravity §1、§2.1（任务指定只读材料 `/tmp/claude-takeover/understand/DIGEST_antigravity.md`）。
- [2] [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)（2026-12-04 现场实测）。
- [3-GAPS] [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P11、OK-1（2026-12-04 多轮只读核查）。
- [4] [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P07/P09、U-6/U-7（坞 DP 与 Windows 路径待硬件窗口）。
- [5] [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.1（开发者模式与 USB 调试四步）。
- [6] [research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第 13、44、97–114 行及来源表（官方 PICO 互联页、发布会、CNII 通稿）。
- [7] [PICO Space Pro 规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)（100W USB-C 充电、Wi-Fi 6E/7）。

### 2.4 Mac 端口选择（以本机 M5 Max Mac Studio 为例）

Apple 现行规格：M5 Max Mac Studio 显示输出在**后置 HDMI 2.1 与四个后置雷雳 5（120 Gb/s、原生 DP 2.1）**；**正面两个 USB-C 为 10 Gb/s 数据口，不支持外接显示器**；最多 5 台显示器（来源：[Apple 支持 148405](https://support.apple.com/zh-cn/148405)、[Mac Studio 技术规格](https://www.apple.com/mac-studio/specs/)，转引于 [research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第 132 行）。

对本指南的含义：

- 只跑 PICO Connect USB 数据/虚拟屏时，前、后 C 口都可能工作（现场坞 C 档协商 10 Gb/s）；但**涉及原生视频（DP/HDMI 输入路径）一律用后置高带宽口**，不要把视频线接到前侧 C 口。
- 其他 Mac 机型端口能力不同（例如部分 MacBook Pro 的雷雳口支持视频，老款 Mac Studio HDMI 仅 4K60 档），按 [Apple 支持 108928](https://support.apple.com/zh-cn/108928) 与 [Apple 支持 102501](https://support.apple.com/zh-cn/102501) 核对；Apple 明确最高分辨率/刷新率模式不支持转接器、hub 场景应先直连排查。

### 2.5 无线通道（不是第三种接线，但常与识别问题相关）

PICO Connect 支持无线串流：Mac 与头显连同一局域网即可，现场 Mac 走 10 Gb/s 有线以太网、头显连同一台路由器的 5 GHz Wi-Fi 也正常工作（来源：[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 12 行）。无线链路的频段/信道/降速排查见 [WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md) 与 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.5（双频合一、DFS、macOS AWDL 60 秒周期卡顿）。无线模式下 macOS 本地网络权限是必填项（见 §6）。

---

## 3. 标准拔插恢复序列（所有决策树分支共用）

按顺序操作；每一步的等待时间不要省略。该序列也是第 8 节演练表的标准动作。

1. **确认头显侧在线**：计算盒开机、头显唤醒（戴上或靠近触发佩戴传感器；长时间休眠会断开枚举）。电量过低时先接供电（低电量可能出现降刷/条纹，来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4.5）。
2. **退出 Mac 端 PICO Connect**：在 PICO Connect 窗口按 `Cmd+Q`（只关窗口不算退出）。可选确认服务进程：`pgrep -fl "PICO Connect.app|/ps_server"`。
3. **（可选）重置 adb**：`adb kill-server`（排查 ADB 识别时做；不影响 PICO Connect 自身通道）。
4. **拔线**：拓扑 A 拔 Mac 端 C 线；拓扑 B 拔 Mac 到坞的 USB-C 数据线（HDMI/DP 视频线按需保留或一起重插）。不要拔坞到计算盒的专用连接线，不要在串流负载中插拔坞供电口（廉价坞 PD Fast Role Swap 断电会导致总线复位，来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4.1；官方坞仍建议保持供电稳定）。
5. **等待 5–10 秒**让 USB 总线复位。
6. **检查线缆与端口**：确认是全功能数据线；把 C 头插入 Mac **后置雷雳 5** 口；若该线/端子有单面导通史（协商停在 USB 2.0 `480 Mb/s`），把 USB-C 插头旋转 180° 重插（同类物理规律见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4.2）。
7. **重插并授权**：插好后戴上头显；若弹出「允许 USB 调试吗？」，勾选「一律允许使用这台计算机进行调试」并确定（开发者模式/USB 调试开启步骤见 [AGENT_ONBOARDING_PLAYBOOK.md](AGENT_ONBOARDING_PLAYBOOK.md) 第 2 节）。
8. **启动 PICO Connect**：打开 App，等待设备列表出现；首次枚举后再等 30–60 秒让虚拟屏重建。若刚在坞上切换过输入档，**总等待延长到 3 分钟**（现场重建实测 116–235 秒，见 §2.2）。
9. **验收三件套**：
   ```sh
   adb devices -l                      # 应见 PB3110**** 状态 device（USB 或无线 transport）
   spacepro mac display-check --json  # 枚举 PICO Streaming Display 数量/模式
   system_profiler SPUSBDataType      # USB 树见 Pico/Space Pro 与协商速率
   ```
   （`spacepro` 为本仓库 CLI；未安装时可先只用 `adb` 与系统报告。命令语义见 [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)。）

恢复后把结果记入第 8 节表格。若同一序列连续 3 次失败，进入 §5 对应分支并考虑 §7 重装。

---

## 4. 症状快速分诊表

| 你看到的现象 | 先做的第一件事 | 跳到 |
| --- | --- | --- |
| Mac「系统信息 → USB」树里完全没有 Pico/Space Pro | 换全功能线 + 换后置端口，按 §3 序列重插 | §5.1 |
| USB 树有 Pico，但 `adb devices` 为空 / `unauthorized` / `offline` | 头显内完成 USB 调试授权；`adb kill-server && adb start-server` | §5.2 |
| `adb` 能看到头显，但 PICO Connect 设备列表为空/连不上 | 重启 PICO Connect 与 `ps_server`，核对 §6 四项权限与本地网络/防火墙 | §5.3 |
| PICO Connect 能连，但 Mac 只有 1–2 块 `PICO Streaming Display`，头显里屏数不对 | 跑 `spacepro mac display-check --stream-status --json`；区分坞档位；完整重连重置三屏分配 | §5.4 |
| 「系统设置 → 声音」里没有 PICO 虚拟扬声器/麦克风，或外接 USB 麦突然无声 | 跑 `spacepro mac audio-guard audit`；缺失则重装 Connect helper | §5.5 |
| 无线模式下 Connect 找不到设备，USB 正常 | 查同网段/5 GHz、本地网络权限、防火墙、代理 TUN、AP 隔离 | §5.3、§6 |
| 切坞输入档后短暂黑屏/显示列表空 | 等待满 3 分钟（重建期正常现象） | §2.2、§3 第 8 步 |

---

## 5. 分步决策树

### 5.1 分支一：Mac 完全识别不到头显（USB 树无 Pico）

**判断点 1：USB 树里有没有设备。**

打开方式二选一：

- 图形界面：按住 **Option** 键点左上角苹果菜单 → **系统信息** → 左侧选 **USB**；
- 终端：
  ```sh
  system_profiler SPUSBDataType
  # 快速过滤（名称可能随固件变化，过滤不到时看完整树）：
  system_profiler SPUSBDataType | grep -i -B2 -A12 "pico\|space pro"
  ```

正常应看到 `Pico` / `Space Pro` 设备。2026-12-02 取证的预期标识（来源：当日 `ioreg`/`system_profiler` 记录，DIGEST_antigravity §2.1）：

| 项目 | 取证值 | 说明 |
| --- | --- | --- |
| Vendor ID | `0x2d40` | PICO（青岛小鸟看看）官方 USB VID |
| Product ID | `0x00c1` → 重插/ADB 后 `0x00c5` | 模式不同 PID 不同；固件更新后可能变化 |
| USB 版本 | `bcdUSB 0x0320`（USB 3.2） | 初接链路 10 Gb/s |
| 接口 | CSP `ff/ff/00`、MTP `06/01/01`、ADB `ff/42/01` | ADB 接口在开启 USB 调试并授权后出现 |
| 链路速率 | `10 Gb/s` / `5 Gb/s` / 异常时 `480 Mb/s` | 480 Mb/s 表示回落到 USB 2.0 |

**按以下顺序排除：**

1. **线**：必须是支持数据的全功能 USB-C 线（USB 3.x / 雷电），纯充电线在 USB 树里不会出现设备（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.1 第 3 步、[AGENT_ONBOARDING_PLAYBOOK.md](AGENT_ONBOARDING_PLAYBOOK.md) 第 2 节）。优先换一根确认能传数据的线；低价线常见 SuperSpeed 差分对单面导通，表现为只协商 `480 Mb/s` 或时有时无——把 C 头旋转 180° 重插、或换线（同类实测见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4.2）。
2. **口**：Mac Studio 用后置雷雳 5 口；MacBook 用机身雷雳/USB-C 口；避免经过无源 Hub、扩展坞串接或前置低带宽口（前置 C 口仅 10 Gb/s 数据且无显示能力，见 §2.4）。
3. **拓扑隔离**：直连完全无枚举时，改走拓扑 B（坞 USB-C 档）再看；坞拓扑下确认 Mac→坞数据线、坞→计算盒专用线、坞供电三者都插牢。反之亦然。
4. **头显侧设置**：确认已开启开发者模式与 USB 调试（设置 → 通用 → 关于本机 → 连点软件版本号 7 次；设置 → 通用 → 开发者选项 → USB 调试），首次连接在头显内允许调试（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.1）。
5. **供电与重启**：确认计算盒/坞供电正常；仍无枚举时重启头显计算盒与 Mac 后再按 §3 序列操作。
6. **交叉验证线材/端口**：把同一根线接到另一台电脑或用该线接一个已知 USB 3 设备，区分线坏还是口/设备问题。

### 5.2 分支二：USB 树有设备，但 adb 或 PICO Connect 不认

```sh
adb devices -l
```

（`adb` 不存在时：`brew install android-platform-tools`，来源 [AGENT_ONBOARDING_PLAYBOOK.md](AGENT_ONBOARDING_PLAYBOOK.md) Step 1。本机已装 37.0.3。）

| `adb devices` 表现 | 含义与处理 |
| --- | --- |
| 列表为空 | 先 `adb kill-server && adb start-server` 再查；确认没有 OpenMTP 等其他工具独占 USB（首发排查时 OpenMTP 刻意未启动以避免与 `ps_server` 争 USB，来源 DIGEST_antigravity §2.1）；回到 §5.1 查 ADB 接口是否存在 |
| `unauthorized` | 头显内有「允许 USB 调试」弹窗未确认：戴上头显勾选「一律允许」并确定；弹窗消失可在开发者选项里「撤销 USB 调试授权」后重插 |
| `offline` | 拔插一次并重启 adb server；换线/换口；仍 offline 重启头显 |
| 序列号 `PB3110****` + `device` | ADB 链路正常。若 PICO Connect 仍看不到，转 §5.3 |
| 同时出现 USB 与 `127.0.0.1:15555`、`<headset-ip>:5555` | 无线 transport 也在线，属正常多 transport；脚本里指定设备要显式 `-s <serial>`，避免多设备歧义（来源 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) OK-1「三 transport 同机」、W01 缺口⑤；2026-12-04 本机 `adb devices -l` 只读复核正是 USB + 环回 `127.0.0.1:15555` + LAN `:5555` 三条） |

USB 树只有 CSP/MTP、没有 ADB 接口时，实测规律是：重插数据线 + 头显完成授权后，PID 从 `0x00c1` 变为 `0x00c5`、ADB 接口出现（2026-12-02 两次重插后恢复，来源 DIGEST_antigravity §1 agy_01）。若反复不出现，关开一次头显「USB 调试」开关再重插。

### 5.3 分支三：PICO Connect 看不到设备 / 连不上

按从易到难顺序：

1. **对齐版本**：Mac App 与头显端互联应用都应是 20.6.7.x 轨道（§1）。头显端版本只读核对（USB 与无线 transport 同时在线时必须显式 `-s`，否则报 `adb: more than one device/emulator`；`<serial>` 取 `adb devices` 第一列——本机为 `PB3110` 开头的完整序列号，本文脱敏写作 `PB3110****`——也可直接用 `127.0.0.1:15555`）：
   ```sh
   adb -s <serial> shell dumpsys package com.picovr.picostreamassistant | grep -E "versionName|versionCode"
   ```
2. **重启 Connect 会话**：`Cmd+Q` 退出 PICO Connect；确认后台服务：
   ```sh
   pgrep -fl "PICO Connect.app|/ps_server"
   # 必要时停止内置服务（可逆，重开 App 会重新拉起）：
   pkill -f "PICO Streaming Service"
   ```
   然后重新打开 PICO Connect，确认登录的是你的 PICO 账号（首发时账号登录为 GUI 手动完成，来源 DIGEST_antigravity §1）。
3. **执行 §3 完整拔插序列**（坞切档后等 3 分钟）。
4. **核对 macOS 四项权限与防火墙**：见 §6 清单。权限缺失是「App 能开但看不到/采不到」的常见静默原因。
5. **网络通道排查（无线或 USB 双通道中的 LAN 部分）**：
   - Mac 与头显在同一局域网二层；Mac 用以太网、头显连同一路由器 Wi-Fi 可以（现场即此配置，[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 12 行）。
   - 头显优先连 5 GHz/6 GHz 且信号稳定；路由器双频合一可能把设备踢到 2.4 GHz（协商速率跌到 137–258 Mb/s），处理见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.5。
   - 从 Mac 终端做只读连通性测试：`ping <headset-ip>`。若终端报 `No route to host` 且系统设置「本地网络」里找不到该终端 App，是 macOS 本地网络隐私墙对未签名/缺描述进程的静默拦截（[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.2）；PICO Connect 本身是签名 App，不受此影响。
   - 若 Mac 正在运行代理/VPN（含 TUN 模式，例如 FlClash），先临时关闭 TUN 或确认局域网网段走直连再试发现；VPN/防火墙拦截 UDP 是串流发现失败的常见因素（[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第 79 行）。
   - 路由器开启了 AP/客户端隔离会阻止设备互访；关闭隔离或改用 USB 连接。
6. **排除互斥软件**：彻底退出 PICO Developer Center 1.5.1；不要同时运行 PDC 投屏、PicoCast 网页投屏会话或 `scrcpy`。PICO Connect 与 PDC 底层争抢同一 `ps_server` 句柄，并发会导致断连（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.5.3、[TOOLCHAIN_AND_WORKFLOWS.md](TOOLCHAIN_AND_WORKFLOWS.md) 第 1 节）。
7. **看诊断遥测**：
   ```sh
   spacepro mac display-check --stream-status --json
   ```
   它读取 PICO Connect 用户级日志尾部（当前与上一份轮转，每份最多读尾部 16 MiB），对齐屏幕清单、启停请求与近 30 秒编码区间；字段读法见 [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)。PICO Connect 配置与日志在 `~/Library/Application Support/PICO Connect TMP/`（`settings.json` 与 `logs/pico_connect_sdk.*.log` SDK 桌面遥测日志；2026-12-04 只读 `ls -lhS` 见单份轮转约 20 MB、10 份轮转加当前文件合计约 200 MB，与 DIGEST_antigravity §0「ps_server 轮转日志约 200 MB」一致）。
8. **仍失败则重装 Connect helper**：按 §7 操作。

### 5.4 分支四：只有两块屏 / 第三块虚拟屏开不出

先区分故障层：**Mac 是否枚举到三块 `PICO Streaming Display`**，还是 Mac 有三块但头显里只显示两块。

```sh
spacepro mac display-check --json
spacepro mac display-check --stream-status --json
```

读法（来源 [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)）：

- `data.status` 为 `ok` 且列出三块 `PICO Streaming Display`（现场稳定值 3840×2160@90，逻辑 1920×1080）说明 Mac 侧虚拟屏已建立；`no_displays`/`partial` 说明枚举层就没齐。
- `--stream-status` 第二张表显示每块屏最近的 start/accept/fail/stop 请求与编码区间；若第三屏上次记录为停止请求、或创建失败且同一待处理请求期内有「三屏分配上限」标记，可直接定位。

已知规则与现象（来源 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)「三块桌面已分配，头显只用两块」、[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第七节）：

1. **官方上限是最多三个电脑桌面模拟屏**（[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect) 文案）。三屏已分配后再点 PICO Connect 窗口的「添加屏幕」，会申请第四块虚拟显示器：头显确认、Mac 收到新建 90 Hz 虚拟屏请求，SDK 记录三屏达分配上限，约 2 秒后创建返回 `-1`。**已有三屏时不要反复点「添加屏幕」。**
2. **重连后订阅可能只剩两块**：现场三屏曾全部枚举，但一次会话重建后只重新申请了 Display 1 和 Display 2，被停止的 Display 0 没有被重新请求；当前 Connect 窗口的可访问控件（连接设备、分辨率、键盘、断开、添加屏幕）里没有选择已分配桌面的入口。
3. **拓扑/档位影响屏数组合**：HDMI 档现场是「1 块物理 4K30 屏 + 2 块互联虚拟 4K90」；USB-C 档稳定后是「3 块互联虚拟 4K90」。若你在 HDMI 档只看到两块虚拟屏，先用坞实体键切到 USB-C 档并等满 3 分钟重建，再数屏（切档操作见 §2.2）。HDMI 档是否固定只出两块虚拟屏，**待复测**。

处理步骤：

1. 在 Mac「系统设置 → 显示器」确认 PICO Streaming Display 都设为**扩展桌面**而非镜像/关闭，并按实际排列拖动对齐（决定鼠标跨屏方向）。
2. 完全退出 PICO Connect（`Cmd+Q`，必要时 `pkill -f "PICO Streaming Service"`），按 §3 重连，让三块屏重新分配；重连后屏幕编号可能变化，以 `display-check` 当次输出为准。
3. 切到坞 USB-C 档复测三屏；每块屏打开独立的动态计数卡（可下载 [离线三屏测试卡](../examples/display-cadence/index.html)，三个窗口分别拖到三块桌面），在头显内确认三个标签、帧号递增、鼠标可按排列跨屏（验收方法见 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) QA 清单）。
4. 若「三屏枚举但头显只显示两块」稳定复现，这是已登记的疑似产品缺陷：[BUG_REPORTS.md](BUG_REPORTS.md) BUG-2026-001（状态「已外发·待回复」）。第三屏首报邮件已发 PICO 官方售后，截至 2026-12-04 未收到回复/工单编号。发送时间两处记录相差一天：[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) OK-11 记为 2026-12-03 01:55 CST，而投递回执 UTC 时间戳 `2026-12-03T17:55:46Z` 换算为 2026-12-04 01:55 CST（见 [BUG_REPORTS.md](BUG_REPORTS.md) BUG-2026-001 备注）；**确切发送日期待本人以 Gmail 已发件核对（待实测/待核对）**。处理方式是按 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P08 的补做方案重建带证据的复现包（`display-check --stream-status` + 三屏动态卡 + 连接方式/版本），先查官方回复，**不要重复发送同一主题邮件**；统一缺陷登记见 [BUG_REPORTS.md](BUG_REPORTS.md)（2026-12-04 建册，BUG-2026-001 至 018）。

### 5.5 分支五：音频设备缺失或音频异常

**第一步：区分「设备不存在」与「设备被抢占/静音」。**

在 Mac「系统设置 → 声音」查看输出/输入列表，应包含 `PICO 虚拟扬声器` 与 `PICO 虚拟麦克风`（两个 HAL 驱动 `PicoVirtualSpeaker.driver`/`PicoVirtualMicrophone.driver`，48 kHz/2ch，随 Streaming Service 安装，2026-12-02 20:24 安装记录，来源 DIGEST_antigravity §2.1）。

只读审计（把设备名换成你实际的 USB 麦）：

```sh
spacepro mac audio-guard audit --prefer-mic "BOYA"
```

该命令读取 PICO Connect `settings.json` 的音频选项与 CoreAudio 默认输入/静音状态（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1）。

**情况 A：声音列表里完全没有 PICO 虚拟音频设备。**

说明 Streaming Service 内置 HAL 驱动未装好或更新后未加载：按 §7 重装 PICO Connect（安装流程会重装 `PICOStreamingService.pkg` 与两个音频驱动），然后**重启 Mac** 再复查（HAL 驱动与用户级 SMAppService 守护需要重新加载；现场 `ps_server` 是用户级守护、无 LaunchDaemon，来源 DIGEST_antigravity §2.1）。

**情况 B：有 PICO 设备，但外接 USB 麦没声 / 默认输入被切走。**

这是已确认的官方级缺陷，不是接线问题：PICO Connect 配置 `~/Library/Application Support/PICO Connect TMP/settings.json` 中即使 `audio.mic=false`，残留的 `audio.changeDefaultMic=true` 仍会在每次 USB 重插、无线重连、休眠唤醒或 `ps_server` 会话重建时，把 macOS 默认输入切到「PICO 虚拟麦克风」，并对外部 USB 麦（实测机型 BOYA CastMic S60）写入硬件静音 `kAudioDevicePropertyMute=1`（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1，含配置实证与受控恢复数据）。

修复（二选一或叠加）：

1. 在 PICO Connect 界面关闭「自动切换默认麦克风」；或退出 PICO Connect 后把 `settings.json` 中 `"changeDefaultMic"` 改为 `false`（软件更新/重置设置可能还原）。
2. 安装事件驱动守护兜底：
   ```sh
   spacepro mac audio-guard install --prefer-mic "BOYA CastMic S60" --fix-pico-settings --confirm
   spacepro mac audio-guard status
   ```
   守护检测到默认输入被切或目标麦被静音会自动恢复；2026-12-03 受控测试恢复后回读 `mute=0`、录音峰值 0.013605（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1）。长稳与 20 次重连演练数据仍待补（[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P01）。

**情况 C：头显扬声器无声或音频路由异常。**

- 检查 PICO Connect 音频设置（现场配置 `audio.output="hmd"`、`latency=30`，见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1）与 macOS 声音输出选择。
- 若此前运行过不带 `--no-audio` 的 `scrcpy`，其音频转发可能把头显 `STREAM_MUSIC` 路由切到 `remote_submix` 且异常断开未释放，导致头显外放无声（音量条正常）。处理：`spacepro system audio-doctor`，或 `adb -s <serial> shell dumpsys audio | grep -A15 "STREAM_MUSIC"` 查路由与 Muted（多 transport 时同样要加 `-s`）；以后所有 scrcpy 必须带 `--no-audio`（仓库 `spacepro cast camera` 已硬编码）（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.2 第 3 条）。
- 蓝牙耳机（AirPods 等）在任意 App 打开蓝牙麦克风时会退化为 16 kHz HFP 单声道：把系统输入锁定为独立 USB 麦或 Mac 本机麦，蓝牙仅作 A2DP 输出（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.2 第 2 条）。
- PICO Connect 麦克风回传延迟在场景切换后累积到 1–5 秒时，重启 Connect 音频通道或重连即可清零；社区保活工具见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.2 第 1 条。

---

## 6. macOS 权限、本地网络与防火墙清单

PICO Connect 是签名 App（首发安装时 `codesign --verify --deep --strict` 通过；2026-12-04 本机 `codesign -dv` 复核签名主体为 `Developer ID Application: Beijing Pico Technology Co., Ltd. (Y3N9MZ2AHY)`，即 PICO 运营主体；安装与校验记录来源 DIGEST_antigravity §1、§2.1），首次启动需要的授权在 2026-12-02 已逐一授予（屏幕录制、麦克风、辅助功能；同记录）。排障时按下表核对：

| 系统设置项（macOS 27 路径） | 具体位置 | PICO Connect 为什么需要 | 缺失/异常表现 |
| --- | --- | --- | --- |
| 屏幕录制 | 系统设置 → 隐私与安全性 → 屏幕录制 → `PICO Connect` 打开 | 采集 Mac 桌面以生成 `PICO Streaming Display` 虚拟屏 | 虚拟屏黑屏/无画面、录屏类功能失败；App 更新后开关可能失效，可关再开或移除后重启 App 重新触发 |
| 麦克风 | 系统设置 → 隐私与安全性 → 麦克风 → `PICO Connect` | 头显麦克风回传/语音 | 头显麦无输入；注意 §5.5-B 的抢麦缺陷与本权限无关 |
| 辅助功能 | 系统设置 → 隐私与安全性 → 辅助功能 → `PICO Connect` | 键鼠反向控制、跨屏输入 | 头显内无法用 Mac 键鼠操作桌面 |
| 本地网络 | 系统设置 → 隐私与安全性 → 本地网络 → `PICO Connect` 打开 | 局域网设备发现与 LAN TCP 通道（`ps_server` 现场走 USB CSP + LAN TCP 双通道） | 无线模式找不到设备；USB 模式下 LAN 通道不可用但 USB 通道通常仍可工作 |
| 防火墙 | 系统设置 → 网络 → 防火墙（旧版 macOS 在「隐私与安全性」） | 允许 `PICO Connect` 与 `ps_server` 的传入连接 | 防火墙开启且首次弹窗被拒绝后，局域网连接被拦 |

防火墙只读检查（不需要改设置）：

```sh
/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate   # 防火墙开关状态
/usr/libexec/ApplicationFirewall/socketfilterfw --listapps | grep -i -A1 pico
```

若防火墙为开启状态且列表中 PICO 相关项为拒绝，在防火墙选项里把 `PICO Connect.app` 与 `/Library/Application Support/PICO Streaming Service.app` 下的 `ps_server` 设为允许传入连接（图形界面操作；命令行增删规则需要管理员权限，不在本指南自动执行）。若防火墙本来关闭，跳过此项。

本地网络权限的两个补充事实：

- 若「本地网络」列表里根本没有 PICO Connect：先正常启动 App 并发起一次无线连接以触发系统授权弹窗；签名 App 应出现在列表中。不要直接改 TCC 数据库。
- 未签名或缺少 `NSLocalNetworkUsageDescription` 的进程（例如某些二次签名的 Electron/IDE 子进程、部分终端工具）访问局域网会被静默拒绝并报 `No route to host`，且不出现在本地网络列表；这是 macOS 隐私墙行为，仓库已用 tailcat 回环 `127.0.0.1:{15555,12222,13342}` 架构绕过（来源 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.2、[WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md) 第五节第 3 小节）。排查命令行连通性时遇到该错误，不代表 PICO Connect 本身故障。

---

## 7. 重装 PICO Connect 与内置 Streaming Service

当 §5.3 的重启/权限/网络步骤都无效，或 §5.5-A 缺少虚拟音频设备时，按本节修复。重装是可逆操作（配置目录先备份），但会中断当前串流与三屏会话，建议在专门的排障窗口执行。

1. 记录当前版本与接线（§1 表格、第 8 节演练表）。
2. 退出 PICO Connect（`Cmd+Q`），确认进程结束：
   ```sh
   pgrep -fl "PICO Connect.app|/ps_server"
   pkill -f "PICO Streaming Service"   # 若 ps_server 仍在
   ```
3. 从官方页 [PICO 互联](https://www.picoxr.com/cn/software/pico-connect) 下载 **Space Pro（Swan）轨道的 macOS universal DMG**（20.6.7.x；本机 2026-12-02 下载的是 `PICOConnect-v20.6.7.8-darwin-universal-CN.dmg`，约 414 MB；调研时官网文件名曾为 20.6.7.6，版本号以页面当前提供为准）。只从 `picoxr.com` 官方域名下载。
4. 挂载 DMG，把 `PICO Connect.app` 拖入「应用程序」覆盖旧版；启动 App，按界面提示安装内置 **PICO Streaming Service**（现场为 2.5.6.7，pkg id `com.picoxr.streaming.swan.service`），它负责 `ps_server`、USB/局域网通道与两个 PICO HAL 音频驱动（安装构成来源 DIGEST_antigravity §2.1）。
5. 首次启动后登录 PICO 账号，重新授予 §6 的四项权限；戴上头显确认头显端 PICO 互联为 20.6.7 并处于前台/唤醒。
6. 按 §3 标准序列重连，用 `spacepro mac display-check --json` 与声音设置验收。
7. 需要干净重置设置时：先退出 App，把配置目录备份改名而不是直接删除：
   ```sh
   mv ~/Library/Application\ Support/PICO\ Connect\ TMP ~/Library/Application\ Support/PICO\ Connect\ TMP.bak-$(date +%Y%m%d)
   ```
   该目录含 `settings.json`（音频/串流选项）与日志；重置后音频相关选项回到默认，若使用外部 USB 麦需重新按 §5.5-B 配置或重装 audio-guard。`~/Library/Application Support/PICO Connect/` 主要是崩溃报告目录。
8. 重装后仍异常时重启一次 Mac（让 HAL 音频驱动与用户级服务干净加载）。
9. 待实测项：官方 DMG/Streaming Service 是否提供独立卸载器、彻底卸载的官方步骤，本次在只读沙箱中未能挂载 DMG 核实；覆盖安装通常即可修复损坏的 helper。若覆盖安装无效，通过 [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect) 的官方客服/反馈渠道提交日志（取证清单见 §9）。

---

## 8. 拔插恢复演练记录表（请用户填写）

用途：把 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P11 要求的「多次拔插/重启后可重新识别」验收留证。建议至少完成 **6 次演练**：拓扑 A 直连 2 次（含 1 次换线/换口）、拓扑 B 坞 USB-C 档 2 次、坞 HDMI 档 1 次、一次 Mac 或头显重启后的冷恢复；每次都按 §3 标准序列操作并记录。填写纪律：序列号只写 `PB3110****`，IP 只写 `<headset-ip>`，不写 Wi-Fi 名称/密码。

### 8.1 演练主表（空白行可复制扩展）

| # | 日期时间 | 拓扑/坞输入档（A直连 / B-USB-C / B-HDMI / B-DP） | 线缆与 Mac 端口（线类型、速率、后置/前置） | 触发场景（例行演练 / 故障恢复 / 重启后） | USB 树结果（是否见 Pico；VID/PID；协商速率） | `adb devices` 结果 | Connect 识别（是/否；约耗时） | 虚拟屏（数量；分辨率@刷新率） | 音频设备（PICO 输出/输入是否齐全；外接麦状态） | 关键恢复动作 | 恢复总耗时 | 备注/证据文件 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 |  |  |  |  |  |  |  |  |  |  |  |  |
| 2 |  |  |  |  |  |  |  |  |  |  |  |  |
| 3 |  |  |  |  |  |  |  |  |  |  |  |  |
| 4 |  |  |  |  |  |  |  |  |  |  |  |  |
| 5 |  |  |  |  |  |  |  |  |  |  |  |  |
| 6 |  |  |  |  |  |  |  |  |  |  |  |  |

### 8.2 已测示例行（2026-12-04 现场，脱敏，供对照填写口径）

| # | 日期时间 | 拓扑/档位 | 线缆与端口 | 触发场景 | USB 树 | adb | Connect 识别 | 虚拟屏 | 音频 | 恢复动作 | 耗时 | 证据 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 示例 | 2026-12-04 凌晨 | B 坞：HDMI 档 → 实体键切 USB-C 档 | Mac 后置 HDMI 2.1 接坞 HDMI IN；Mac 后置雷雳 5 经 USB-C 线接坞 C 口 | 三屏现场复测中的切档 | 切后 USB 见 10 Gb/s PICO Space Pro；无原生 DP EDID，HPD 低、通道 0 | USB transport 在线（序列号 `PB3110****`），另有无线 transport | 是；SDK 记录设备断开后 0.60 s 重开，桌面流随后单独重建 | 切档过渡：46–48 s 列表空 → 约 48 s 无名 1080p60 临时屏（存续约 51 s）→ 116 s 三屏重建（编号 1 一度 1440p90）→ 235–362 s 稳定三块 3840×2160@90 | 未在本次记录中核对，待补 | 不换线，等待桌面重建 | 约 2–4 分钟 | [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 24–36 行 |

### 8.3 演练通过标准

- 6 次演练中，除明确的硬件/软件缺陷（第三屏配额、坞 HDMI 4K30 等已登记项）外，**不重装 PICO Connect** 即可按 §3 序列恢复识别。
- 每次 `spacepro mac display-check --json` 的屏数与所选拓扑预期一致：A/B-USB-C 目标 3 块 4K90（直连三屏待演练确认）；B-HDMI 为 1 块物理屏 + 互联虚拟屏（现场为 2 块，目标组合待复测）。
- 每次记录权限状态无回退；若做过重装，登记 Connect/Streaming Service/头显端三个版本号。
- 演练中产生的 JSON/日志证据脱敏后可存入仓库 `docs/evidence/` 或随反馈提交（脱敏要求见 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) §5 卫生收尾）。

---

## 9. 仍未解决：证据收集与反馈

### 9.1 常用只读诊断命令

| 目的 | 命令 | 来源 |
| --- | --- | --- |
| macOS 版本 | `sw_vers` | 本机核验 |
| USB 设备树 | `system_profiler SPUSBDataType` | 本文 §5.1 |
| 显示器清单/模式 | `spacepro mac display-check --json` | [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md) |
| 屏启停与编码遥测 | `spacepro mac display-check --stream-status --json` | [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md) |
| 无线链路快照 | `spacepro wireless status --wifi-only --json` | [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) QA 表 |
| ADB 设备 | `adb devices -l` | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.1 |
| 头显互联版本 | `adb -s <serial> shell dumpsys package com.picovr.picostreamassistant`（多 transport 时加 `-s`；输出中查 `versionName`） | 本文 §1 |
| 音频审计 | `spacepro mac audio-guard audit --prefer-mic "<麦名>"` | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1 |
| 防火墙状态 | `/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate` | 本文 §6 |
| 仓库脱敏自检 | `bash scripts/zero-leak-audit.sh`（在 kit 仓库根） | [scripts/zero-leak-audit.sh](../scripts/zero-leak-audit.sh) |

### 9.2 故障证据包建议

遇到秒级停顿、第三屏不显示、识别失败等问题时，按 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)「复现 1–2 秒停顿」与 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P17 的口径收集：记录精确时间窗、拓扑/坞档位、三端版本、线缆端口、操作序列；保存 `display-check --stream-status --json`、Connect 日志尾部、`adb` 只读查询输出；三屏各放独立动态编号卡（[离线三屏测试卡](../examples/display-cadence/index.html)）并在停顿时标记本地时间与受影响屏。所有材料先过脱敏（序列号 `PB3110****`、IP `<headset-ip>`、无 SSID/凭据）。

### 9.3 官方渠道与已提交反馈

- PICO 互联官方下载与功能说明：[https://www.picoxr.com/cn/software/pico-connect](https://www.picoxr.com/cn/software/pico-connect)（页面底部有扩展坞/DP-PCVR 公测入口，问卷绑定个人账号，需本人填写，勿公开转发个人链接）。
- 官方线材推荐页：[https://www.picoxr.com/cn/software/pico-connect/wire](https://www.picoxr.com/cn/software/pico-connect/wire)（强调全功能/雷电 Type-C 线与供电；无坞各端口时序表）。
- 已整理的四条坞/三屏问题（HDMI 各模式时序、USB-C 档 DP Alt Mode 条件、三屏逐屏指标、停顿诊断方法）见 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)「提给 PICO 的反馈」；第三屏邮件状态与后续反馈包编排见 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P08/P16/P17。外发任何反馈前先预览内容并取得明确授权，禁止重复发送已有主题。

---

## 10. 本文依据的主要来源

1. 仓库文档：[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)、[MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)、[PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md)、[WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md)、[AGENT_ONBOARDING_PLAYBOOK.md](AGENT_ONBOARDING_PLAYBOOK.md)、[TOOLCHAIN_AND_WORKFLOWS.md](TOOLCHAIN_AND_WORKFLOWS.md)、[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md)、[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md)。
2. 工作流只读交接摘要：`/tmp/claude-takeover/understand/DIGEST_antigravity.md`（2026-12-02 至 12-04 设备取证、软件安装与版本记录）。
3. 2026-12-04 本机只读命令核验：`sw_vers`、`adb version`、`adb devices -l`、`adb shell dumpsys package com.picovr.picostreamassistant`、`getprop`、`defaults read`（两个 App 的 Info.plist）、`ls -lh ~/Downloads/PICOConnect-*.dmg`、`pgrep`。
4. 公开资料：[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)、[PICO 互联线材页](https://www.picoxr.com/cn/software/pico-connect/wire)、[PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro/)、[PICO Space Pro 规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)、[Apple 支持 148405](https://support.apple.com/zh-cn/148405)、[Apple 支持 108928](https://support.apple.com/zh-cn/108928)、[Apple 支持 102501](https://support.apple.com/zh-cn/102501)、[Mac Studio 技术规格](https://www.apple.com/mac-studio/specs/)。
