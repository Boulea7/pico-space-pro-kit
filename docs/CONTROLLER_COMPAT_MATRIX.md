# PICO Space Pro 手柄与追踪器兼容性矩阵

> 适用设备：**PICO Space Pro（机型代号 B3110 / swan / SM8850P）**，PICO OS `6.3.0`（OTA 标签 `6.3.0-202611281415-RELEASE-user-swan-b19009`），Android 16（SDK 36），内核 `6.12.58-android16`。
> 文档建立日期：**2026-12-04**。本文所有「真机核验」结论均来自当天对在线头显的只读 adb 命令（`getevent`、`dumpsys input`、keylayout 目录列举、`dumpsys bluetooth_manager`），未做任何写操作。
> 配套脚本：[`scripts/controller-matrix-check.sh`](../scripts/controller-matrix-check.sh)（只读，自动解析输入设备并匹配已知 VID:PID，输出表格 / JSON，支持 `ADB_SERIAL`）。
> 上游背景文档：[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md)（PICO 官方手柄与追踪器规格、OpenXR 绑定、Day-1 Runbook）、[`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md)（内核 HID 驱动、keylayout、Remote Play / UVC 路径）、[`handoff/GAPS_ideas-ecosystem.md`](./handoff/GAPS_ideas-ecosystem.md) M8/M9、[`handoff/MASTER_BACKLOG.md`](./handoff/MASTER_BACKLOG.md) T28。

---

## 0. 证据分级与状态口径

本矩阵把每一格结论分成四级，**不把「内核里有驱动」写成「手柄实测可用」**：

| 标记 | 含义 |
| :--- | :--- |
| **内置已核验** | 头显固件中存在对应内核驱动 / keylayout 文件 / 系统服务，已经只读命令或既有真机文档确认（来源可查）。 |
| **节点已实测** | 当天 `getevent -lp` / `dumpsys input` 真实看到该设备节点、名称、Identifier 或能力位。 |
| **待实测** | 硬件不在场或未配对，按键 / 摇杆 / 扳机 / 震动 / 陀螺仪 / 延迟 / 游戏闭环尚未在 B3110 上验证；硬件专场按第 5 节清单逐项回填。 |
| **不适用** | 设备物理上没有该能力（如 Xbox 手柄无陀螺仪、追踪器无按键马达）。 |

隐私口径：设备序列号一律写作 `PB3110****`；不记录蓝牙 MAC、私网 IP（用 `<private-ip>` 占位）、Wi-Fi 名称 / 密码、真实姓名。归档命令输出前过 [`scripts/zero-leak-audit.sh`](../scripts/zero-leak-audit.sh)。

**当前总判断（2026-12-04）**：B3110 固件对 PS5 / PS4 / Switch Pro / Xbox 手柄的内核 HID 驱动与原生 keylayout 支持有扎实的真机文件证据（第 2 节）；PICO 双 6DoF 手柄的虚拟输入节点当天在线（第 2.1 节）。但用户实际拥有的 **2 台 PS5、2 台 Switch、1 台 Xbox 及全部手柄从未在头显上完成物理连接验收**（来源：[`handoff/GAPS_ideas-ecosystem.md`](./handoff/GAPS_ideas-ecosystem.md) M8「缺口 1」、[`handoff/MASTER_BACKLOG.md`](./handoff/MASTER_BACKLOG.md) T28）。因此第 1 节总矩阵中，除固件连接支持与 PICO 官方手柄节点外，行为列均为**预填预期 + 待实测**。

---

## 1. 兼容性总矩阵

列含义：「识别」指 Android InputReader / EventHub 是否出现该设备（`dumpsys input` 的 Identifier 与 KeyLayoutFile）；「延迟」在本机无测量数据前一律待实测，测量方法见第 4 节。

| 设备（VID:PID） | 连接方式 | Android 输入识别 | 按键 | 摇杆 | 扳机 | 震动 | 陀螺仪 | 延迟 | PS Remote Play 支持 | 备注与来源 |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **PS5 DualSense** `054c:0ce6`（另有 `0ce6_fallback.kl`） | 头显蓝牙 HID；USB-C OTG 有线（计算盒全功能 USB-C Host，`android.hardware.usb.host` 已核验） | **内置已核验**：`CONFIG_HID_PLAYSTATION=y`、`CONFIG_PLAYSTATION_FF=y`、`Vendor_054c_Product_0ce6.kl` 真机存在（2026-12-04 列举）。连接后节点 / 名称 **待实测** | 预期全键：ABXY（Cross/Circle/Square/Triangle）、L1/R1、L2/R2、Share/Options、PS、触控板按压、麦克风静音、L3/R3、方向键；逐键事件 **待实测** | 左右模拟摇杆（预期 `ABS_X/Y`、`ABS_RX/RY`）；中心值 / 量程 / 漂移 **待实测** | L2/R2 模拟量（预期 `ABS_Z/ABS_RZ`）；**自适应扳机**需驱动力反馈 + 客户端支持，PXPlay 注释称 USB OTG 下完整支持（[`install-gaming-apks.sh`](../scripts/install-gaming-apks.sh) 头注）；Chiaki 支持度 **待实测** | 双马达 + `PLAYSTATION_FF`，节点预期带 `FF_RUMBLE`；强度 / 波形 **待实测**；USB 连接可能劫持音频（见第 6 节） | 硬件 6 轴 IMU；`hid-playstation` 驱动可暴露运动轴，Android / 客户端是否可读 **待实测** | **待实测**：`getevent -lt` 时间戳 + 录屏 / 秒表；无本机基线 | 三条路径均已在仓内文档 / 脚本备好：Chiaki（`--chiaki`）、chiaki-ng 扩展（`--chiaki-ng`）、商业 PXPlay（DualSense 适配最全）；官方 PS Remote Play 对外设校验较严（[`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.2 方案 A）。端到端「戴头显看 Remote Play + 手柄」**待实测**（GAPS M8 缺口 3） | 内核 / kl：[`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.1；ID 上游：[`hid-playstation.c`](https://github.com/torvalds/linux/blob/master/drivers/hid/hid-playstation.c)、[AOSP keyboards](https://android.googlesource.com/platform/frameworks/base/+/refs/heads/main/data/keyboards/)；本脚本目录 |
| **PS5 DualSense Edge** `054c:0df2`（另有 `0df2_fallback.kl`） | 同 DualSense（蓝牙 / USB-C OTG） | **内置已核验**：`Vendor_054c_Product_0df2.kl` 真机存在；连接识别 **待实测** | 同 DualSense；额外背键 / 可换摇杆模块可能上报 `BTN_TRIGGER_HAPPY*` 或不被标准 kl 覆盖，**待实测** | 同 DualSense；可换摇杆模块量程 **待实测** | 同 DualSense（含自适应扳机预期） | 同 DualSense | 同 DualSense | **待实测** | 同 DualSense；PXPlay / Chiaki-ng 对 Edge 的适配 **待实测** | [`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.1 ID 表；2026-12-04 keylayout 列举 |
| **PS4 DualShock 4** v1 `054c:05c4`、v2 `054c:09cc`、USB 接收器 `054c:0ba0`、PS3 `054c:0268`（`05c4`/`09cc`/`0268` 各有 `_Version_8000/8100/8111` 三个变体 kl；接收器 `0ba0` 仅有 `_Version_8111`；2026-12-04 列举） | 蓝牙；USB-C 有线；DS4 USB 无线接收器需 OTG | **内置已核验**：本组 4 个 PID（`05c4`/`09cc`/`0ba0`/`0268`）共 14 个 kl 文件（基础文件 + `_Version_*` 变体，第 2.2 节；2026-12-04 列举）；`hid-playstation` / `hid-sony` 驱动注册活跃；连接识别 **待实测** | 标准 DS4 键位预期完整；触控板按压 / 灯条 /  Share/Options 逐键 **待实测**；灯条无标准 Android 接口，预期不可控 | 双模拟摇杆，量程 **待实测** | L2/R2 模拟量 **待实测** | 双马达震动（`PLAYSTATION_FF`）**待实测** | DS4 内置 6 轴；Android / 模拟器可读性 **待实测**；灯条不影响输入 | **待实测** | DS4 是 PS Remote Play 官方原生手柄；Chiaki 对 DS4 支持成熟；Space Pro 上 Chiaki / 官方 App 实测 **待实测** | [`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.1；kl 版本后缀对应设备 `Identifier version`（如 `0x8111`） |
| **Nintendo Switch Pro Controller** `057e:2009` | 蓝牙（长按配对键）；USB-C 有线 | **内置已核验**：`/sys/bus/hid/drivers/nintendo` 活跃（既有真机文档）；`Vendor_057e_Product_2009.kl` 2026-12-04 列举存在；连接识别 **待实测** | 预期 A/B/X/Y（任天堂布局与 Xbox 相反，kl 按 Android 标准映射）、L/R、ZL/ZR、+/−、Home、截图、双摇杆按压；截图键可能映射 `KEY_CAMERA` 或无映射，**待实测** | 双模拟摇杆（`ABS_X/Y`、`ABS_RX/RY` 类），量程 **待实测** | ZL/ZR 为模拟扳机（HID 报告含模拟量），Android 轴映射 **待实测** | **HD Rumble**（协议不同于标准双马达 FF）；Android 振动 API / `FF_RUMBLE` 表现 **待实测** | 内置 IMU；`hid-nintendo` 可暴露运动轴；Android 可读性 / Dolphin 等模拟器自读 **待实测** | 有一条已编码风险：开启 Android 无障碍服务时，蓝牙 SSR（Sniff Subrating）可造成 **100–300 ms 周期性输入卡顿**；[`internal/gaming/gaming.go`](../internal/gaming/gaming.go) 的 `controller-check` 内置该检测。本机未实测 | 非 Sony 手柄，不用于官方 PS Remote Play；在 Chiaki / Moonlight 等通用 Android 手柄客户端中可作为标准 gamepad 映射到 PS / PC 游戏，**待实测** | [`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.1；[`internal/gaming/gaming.go`](../internal/gaming/gaming.go) `parseControllerCheck`；上游 [`hid-nintendo.c`](https://github.com/torvalds/linux/blob/master/drivers/hid/hid-nintendo.c) |
| **Nintendo Joy-Con（左 / 右）** `057e:2006` / `057e:2007` | 左右分别蓝牙配对（两个独立 HID 节点）；可插握把 / 充电握把（USB） | **部分内置**：内核 `nintendo` 驱动支持该 ID 族，但本机 keylayout 清单中**只有 `Vendor_057e_Product_2009.kl`，没有 2006 / 2007 专用 kl**（2026-12-04 复核）；预计走 `Generic.kl` + 驱动默认映射；节点与键位 **待实测** | 单柄键位不完整且左右布局不同（左：方向键 / − / 截图 / SL/SR / ZL / 左摇杆；右：ABXY / + / Home / SL/SR / ZR / 右摇杆）；逐键 **待实测** | 每柄一个摇杆 **待实测** | 每柄一个 ZL/ZR 模拟键 **待实测** | 各带 HD Rumble，分体震动表现 **待实测** | 每柄各带 6 轴 IMU **待实测** | 双蓝牙链路 + 分体，断连 / 延迟 **待实测** | 同 Switch Pro：仅通用 HID 映射路径；官方 PS Remote Play 不识别 | 2026-12-04 keylayout 清单（无 2006/2007）；上游 ID 见 [`hid-nintendo.c`](https://github.com/torvalds/linux/blob/master/drivers/hid/hid-nintendo.c)；合并方案属 GAPS M8 映射入库任务 |
| **Xbox Series X/S 控制器** `045e:0b12`（本机 kl 为 USB profile；蓝牙实际 PID 以连接时 `dumpsys` 为准，目录另含 `045e:02ea/02fd` 等） | USB-C 有线（`0b12.kl` 在机）；Xbox 无线蓝牙（固件版本影响协议与 PID） | **内置已核验**：`CONFIG_JOYSTICK_XPAD=y`（有线 / 适配器）；`045e` 共 10 个 kl 文件真机存在（第 2.2 节）；蓝牙 HID 走通用 HID + kl；连接识别 **待实测** | 标准 Xbox 键位预期完整：ABXY、View/Menu、Guide（Mode）、LS/RS、LB/RB、LT/RT；Guide 键可能被系统保留，**待实测** | 双摇杆（典型 `ABS_X/Y` + `ABS_RX/RY`），量程 / 漂移 **待实测** | LT/RT 模拟量（典型 `ABS_Z/ABS_RZ`）**待实测** | `xpad` 提供 `FF_RUMBLE`；Xbox 四马达与扳机脉冲震动在 Android 上的支持 **待实测** | **不适用**：Xbox Series 控制器无陀螺仪（上游 `xpad` 不为其暴露运动轴，见 [`xpad.c`](https://github.com/torvalds/linux/blob/master/drivers/input/joystick/xpad.c)） | **待实测**；建议先用 Xbox Accessories（Windows / 手机）更新手柄固件并记录版本 | 非 Sony 手柄：PS Remote Play 仅能经 Chiaki 等通用映射（**待实测**）；Xbox 自有路径为 [`install-gaming-apks.sh`](../scripts/install-gaming-apks.sh) `--better-xcloud`（Xbox Cloud Gaming + Xbox Remote Play）与 Moonlight / Artemis 串 PC | [`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.1；[`install-gaming-apks.sh`](../scripts/install-gaming-apks.sh) 目标目录；[`xpad.c`](https://github.com/torvalds/linux/blob/master/drivers/input/joystick/xpad.c) |
| **Xbox One / 360 族** `045e:02d1/02dd/02e3/02ea/02fd/02e0/02a1/028e/028f` | 有线 USB；蓝牙（One S 及以后）；Xbox 360 无线接收器经 OTG | **内置已核验**：本行 9 个 PID 的 kl 文件全部在机（2026-12-04 列举）；连同上一行 Series 的 `0b12`，`045e` 共 10 个 kl 文件；`028e`=360 有线、`028f`=360 无线接收器、`02e3`=Elite、`02ea/02fd`=One S 蓝牙 profile 为上游常见对应；`02a1/02e0` 具体型号以连接时脚本输出为准 | 同 Xbox Series；Elite 背键可能走额外按键码 **待实测** | 同 Xbox 族 | 同 Xbox 族 | 同 Xbox 族；360 接收器震动 **待实测** | **不适用**（Xbox One / 360 手柄均无陀螺仪） | **待实测**；360 无线接收器需 OTG 供电与配对 | 同 Xbox Series 行（better-xcloud / Moonlight / Chiaki 通用映射） | 2026-12-04 keylayout 清单；[`xpad.c`](https://github.com/torvalds/linux/blob/master/drivers/input/joystick/xpad.c) |
| **PICO 官方 6DoF 空间手柄（Space Controller，左右一对）** | 蓝牙 + PICO 私有配对 / 运行时栈；不是标准主机 HID gamepad 路径 | **节点已实测**（2026-12-04）：`getevent` 见 `/dev/input/event6` `pico-virtual-input-1-5574`、`/dev/input/event5` `pico-virtual-input-1-5566`；`dumpsys input` EventHub Identifier 为 `bus=0x0006 vendor=0xffff product=0x0001`，EventHub Classes 为 `KEYBOARD/TOUCH/CURSOR/TOUCH_MT`（dumpsys 原文用竖线分隔多个 Class），InputReader Sources 为 `KEYBOARD/TOUCHSCREEN/MOUSE`（**非 GAMEPAD class**）。另有 `/dev/input/event7` `pvr-virtual-input-0`，Classes 含 `DPAD/GAMEPAD`、ControllerNumber=1 | 物理键 X/Y/A/B、摇杆按压、Trigger、Grip、Menu、System/Capture、Home 由 PICO 运行时经 OpenXR `XR_BD_controller_interaction` / `XR_BD_ultra_controller_interaction` 与 Spatial SDK 暴露；**Y（左）/ B（右）默认映射系统 Back**，应用须用 `OnBackInvokedCallback` 拦截（[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) §1.1、§2）。逐键 / harness 全事件 **待硬件窗口实测**（T28 / M9） | 摇杆带按压与电容触摸；SDK 暴露二维轴；内核节点可见 `ABS_Z`（max 100000）与多点触摸轴；中心 / 范围 **待实测** | 模拟 Trigger（0–1）+ 触摸；模拟侧握 Grip；harness 用 0.45 / 0.75 滞回验证（[`examples/controller-tracker-harness/`](../examples/controller-tracker-harness/)） | **HyperSense 宽频线性马达 50–500 Hz**，经 `xrApplyHapticFeedback` / `PXR_Input.SendHapticImpulse` / Spatial haptic；系统触觉节点 `/dev/input/event3` `qcom-hv-haptics` 带 `FF_RUMBLE/PERIODIC/CONSTANT/CUSTOM/GAIN`（当天 getevent 实测）；75/170/300/450 Hz 脉冲与扫频 **待 harness 归档** | 手柄内置 IMU + 约 20 颗红外 LED，与头显 6 颗 6DoF 相机 / Luna 协处理器融合定位（Centaur）；这是 6DoF 位姿，不是 Android 传感器轴 | 官方规格未给手柄端到端延迟数值；T28 要求记录延迟 / 断连，**待实测** | **不适用**于 PS Remote Play：Remote Play 是 2D 面板应用，可用手柄射线 / 眼手操作 UI，游戏内手柄输入应接 DualSense / Xbox 等主机手柄（见 [`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.3） | 规格与接入：[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) §1.1/§2/§4/§7；验收台：[`examples/controller-tracker-harness/`](../examples/controller-tracker-harness/)（包 `dev.spacepro.trackerharness`，已装机，来源 GAPS M9）；当天节点证据见本文第 2.1 节 |
| **PICO Motion Tracker 体感追踪器（脚踝双装 + 腰部版）** | **2.4 GHz 私有低延迟协议**（非标准蓝牙 HID），经系统「PICO 体感追踪器」App 配对 | 预期**不作为 Android 标准输入设备**：2026-12-04 `getevent` / `dumpsys input` 的 8 个 EventHub 节点中无 tracker；配对后是否出现节点 **待实测**。数据通路为 `XR_EXT_body_tracking`、`XR_BD_body_tracking`、`XR_PICO_body_tracking2`、`XR_BD_motion_tracker` 与 Unity `PXR_MotionTracking`（[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) §2） | 无游戏按键（本体仅 IMU + 12 颗主动红外 LED + USB-C 充电） | 无摇杆 | 无扳机 | 无马达（官方规格未列触觉）→ **不适用** | **9 轴 IMU**（加速度 + 陀螺 + 地磁），`200 Hz` 回传；红外光学实时归零 | 官方参数：全身追踪端到端约 **20 ms**；平均位置偏差 `<5 cm`、角度约 `~6°`（静态光学约 `0.9°`）；迈步识别 `>98%–99%`（[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) §1.2，官方公开规格，截至 2026-12-03）；本机 5 秒校准 / 漂移 / 延迟 **待实测** | **不适用**；可经 PICO Connect 把全身数据透传 SteamVR（VRChat 等） | 规格 / 校准 / 漂移治理：[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) §1.2/§5；验收清单：同文 §7 与 GAPS M9；任务台账 T28 |

### 1.1 常被问到但不在本次验收清单内：PSVR2 Sense 手柄

PSVR2 Sense 的 6DoF 依赖头显摄像头追踪手柄红外光环与专用算法授权；在通用 Android 上直接蓝牙配对只能识别基础按键，**无法在 Space Pro 上开箱得到 6DoF 空间追踪**（来源：[`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.3）。Space Pro 的 VR 交互应使用原生双 6DoF 手柄 + Motion Tracker，桌面主机游戏用 DualSense / Edge。

---

## 2. 2026-12-04 只读基线快照（无外部主机手柄连接）

采集时间：2026-12-04 04:14–04:18 CST；目标 transport：`127.0.0.1:15555`（tailcat 环回 ADB，等价无线通道；USB transport 序列号脱敏为 `PB3110****`，另有 LAN transport `<private-ip>:5555`）。三条 transport 同时在线时脚本要求显式 `ADB_SERIAL`。

### 2.1 `dumpsys input` Event Hub 设备表（脚本 `[1]` 表的真实输出摘要）

| EventHub ID | 节点 | 名称 | Classes（EventHub） | Identifier（bus/vendor/product） | KeyLayoutFile | 脚本匹配 |
| ---: | :--- | :--- | :--- | :--- | :--- | :--- |
| 7 | `/dev/input/event7` | `pvr-virtual-input-0` | KEYBOARD \| TOUCH \| TOUCH_MT \| DPAD \| GAMEPAD | `bus=0x0006 vendor=0x0000 product=0x0000` | `/system/usr/keylayout/Generic.kl` | PICO 官方虚拟输入节点（名称匹配） |
| 6 | `/dev/input/event6` | `pico-virtual-input-1-5574` | KEYBOARD \| TOUCH \| CURSOR \| TOUCH_MT | `bus=0x0006 vendor=0xffff product=0x0001` | `Generic.kl` | PICO 官方 6DoF 手柄虚拟节点（名称匹配） |
| 5 | `/dev/input/event5` | `pico-virtual-input-1-5566` | KEYBOARD \| TOUCH \| CURSOR \| TOUCH_MT | `bus=0x0006 vendor=0xffff product=0x0001` | `Generic.kl` | PICO 官方 6DoF 手柄虚拟节点（名称匹配） |
| 1 | `/dev/input/event4` | `angle_sensor` | KEYBOARD \| ROTARY_ENCODER | `0x0000/0x0000/0x0000` | `angle_sensor.kl` | 机身传感器节点 |
| — | `/dev/input/event3` | `qcom-hv-haptics` | （仅 FF 能力，不进 InputReader 设备表） | — | — | 高通触觉 HAL：`FF_RUMBLE/PERIODIC/CONSTANT/CUSTOM/GAIN`（`getevent -lp` 实测） |
| 2 | `/dev/input/event2` | `pmic_resin` | KEYBOARD | `0x0000/0x0000/0x0000` | `pmic_resin.kl` | 机身电源键节点 |
| 3 | `/dev/input/event1` | `pmic_pwrkey` | KEYBOARD | `0x0000/0x0000/0x0000` | `pmic_pwrkey.kl` | 机身电源键节点 |
| 4 | `/dev/input/event0` | `gpio-keys` | KEYBOARD | `bus=0x0019 vendor=0x0001 product=0x0001` | `gpio-keys.kl` | 机身 GPIO 按键 |
| -1 | `<virtual>` | `Virtual` | KEYBOARD \| ALPHAKEY \| DPAD \| VIRTUAL | `0x0000/0x0000/0x0000` | `Generic.kl`（KeyCharacterMap 为 `Virtual.kcm`） | 系统虚拟键盘 |

脚本摘要输出：`匹配到的已知主机手柄节点 : 0`、`PICO 官方虚拟输入节点 : 3`、`未登记输入设备节点 : 1`（Virtual）。与 [`handoff/GAPS_ideas-ecosystem.md`](./handoff/GAPS_ideas-ecosystem.md) M8 记录的 2026-12-04 04:01 基线一致：当时 `getevent` 列出 8 个输入设备，未见任何外部蓝牙 / USB 主机手柄。

**固件读取权限实测（影响命令选择；2026-12-04 04:21 独立复核结果一致）**：shell 用户执行 `cat /proc/bus/input/devices` 返回 `Permission denied`；`/sys/class/input/input*/name` 读取返回 `Permission denied`；`/sys/class/input/input*/id/` 目录存在，其内文件名为 `bustype`/`vendor`/`product`/`version`（注意不是 `bus`，且 `inputN/device/id/` 路径不存在），`vendor`/`product`/`version` 读取均返回 `Permission denied`（SELinux / 权限限制）。因此本矩阵与脚本以 `dumpsys input` Event Hub 块的 `Identifier:` 行作为 VID:PID 权威来源，以 `getevent -lp` 取能力位；经典的 `/proc/bus/input/devices` 命令在其他 Android 设备上仍可用，但在 B3110 量产 user 固件上不要依赖。

### 2.2 本机 keylayout 中主机手柄 ID 全清单（2026-12-04 只读列举）

命令：

```bash
adb shell 'find /system/usr/keylayout /vendor/usr/keylayout /product/usr/keylayout \
  -type f \( -iname "Vendor_054c_*" -o -iname "Vendor_045e_*" -o -iname "Vendor_057e_*" \) 2>/dev/null'
```

> 目录实测（2026-12-04 04:21 复核）：B3110 量产固件上仅 `/system/usr/keylayout` 存在（该目录共 179 个 `Vendor_*` 文件）；`/vendor/usr/keylayout` 与 `/product/usr/keylayout` 均不存在。命令保留三个路径以兼容其他 Android 设备，并在设备侧丢弃 stderr（否则会出现两条 toybox `find` 的路径报错，不影响结果）。下表 29 个文件全部位于 `/system/usr/keylayout`。

| 厂商 VID | 机型（按上游 ID 表与文档对应） | 机上 kl 文件 |
| :--- | :--- | :--- |
| `054c` Sony | DualSense（PS5） | `Vendor_054c_Product_0ce6.kl`、`Vendor_054c_Product_0ce6_fallback.kl` |
| `054c` Sony | DualSense Edge（PS5） | `Vendor_054c_Product_0df2.kl`、`Vendor_054c_Product_0df2_fallback.kl` |
| `054c` Sony | DualShock 4 v1 `05c4` | `Vendor_054c_Product_05c4.kl` + `_Version_8000/8100/8111` 三个变体 |
| `054c` Sony | DualShock 4 v2 `09cc` | `Vendor_054c_Product_09cc.kl` + `_Version_8000/8100/8111` 三个变体 |
| `054c` Sony | DS4 USB 无线接收器 `0ba0` | `Vendor_054c_Product_0ba0.kl`、`Vendor_054c_Product_0ba0_Version_8111.kl` |
| `054c` Sony | DualShock 3 `0268` | `Vendor_054c_Product_0268.kl` + `_Version_8000/8100/8111` 三个变体 |
| `045e` Microsoft | Xbox Series X/S `0b12` | `Vendor_045e_Product_0b12.kl` |
| `045e` Microsoft | Xbox One S 蓝牙 `02ea` / 新固件 `02fd` | `Vendor_045e_Product_02ea.kl`、`Vendor_045e_Product_02fd.kl` |
| `045e` Microsoft | Xbox One `02d1` / `02dd` / Elite `02e3` / `02e0` / `02a1` | 对应 `Vendor_045e_Product_02d1.kl`、`02dd.kl`、`02e3.kl`、`02e0.kl`、`02a1.kl` 共 5 个 |
| `045e` Microsoft | Xbox 360 有线 `028e` / 无线接收器 `028f` | `Vendor_045e_Product_028e.kl`、`Vendor_045e_Product_028f.kl` |
| `057e` Nintendo | Switch Pro Controller `2009` | `Vendor_057e_Product_2009.kl` |
| `057e` Nintendo | Joy-Con 左 `2006` / 右 `2007` | **无专用 kl**（待实测走 Generic 映射） |

内核配置与活跃驱动的既有真机证据见 [`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md) §1.1（`/proc/config.gz`：`HID_PLAYSTATION=y`、`PLAYSTATION_FF=y`、`HID_SONY=y`、`JOYSTICK_XPAD=y`、`BT_HIDP=m`；`/sys/bus/hid/drivers` 下 `playstation`、`sony`、`nintendo` 等注册活跃）。可用 `./scripts/install-gaming-apks.sh --list` 随时复查；2026-12-04 04:21 直接复核 `/proc/config.gz` 与 `--list --serial 127.0.0.1:15555`，上述配置与驱动均在（另确认 `CONFIG_HID_NINTENDO=y`、`CONFIG_USB_VIDEO_CLASS=y`）。注意多 transport 在线时 `--list` 必须带 `--serial <transport>` 或设 `ADB_SERIAL`，否则设备探针会静默跳过、只输出 APK 目录。

---

## 3. 脚本 `controller-matrix-check.sh` 使用说明

脚本路径：[`scripts/controller-matrix-check.sh`](../scripts/controller-matrix-check.sh)（已加可执行权限；`bash -n` 通过）。**纯只读**：只调用 `adb devices`、`adb get-state`、`adb shell getevent -lp`、`adb shell dumpsys input` 与 keylayout `find` 列举，不安装、不 `settings put`、不写设备、不重启。

### 3.1 运行

```bash
# 单 transport 在线时可直接运行
./scripts/controller-matrix-check.sh

# 多 transport（USB + 无线环回 + LAN）时必须指定目标
ADB_SERIAL=127.0.0.1:15555 ./scripts/controller-matrix-check.sh
./scripts/controller-matrix-check.sh --serial PB3110****          # 归档/文档中用脱敏序列号
./scripts/controller-matrix-check.sh --serial <真实序列号或transport> --json > controller-matrix-$(date +%F).json
./scripts/controller-matrix-check.sh --verbose                    # 表格后附原始 getevent -lp
```

参数：`--serial/-s`（覆盖环境变量 `ADB_SERIAL`）、`--json`、`--verbose/-v`、`--help`。退出码：`0` 采集完成；`1` adb 目标不可达；`2` 参数错误或多 transport 未指定；`127` 找不到 adb。

### 3.2 输出内容

- **`[1]` 设备表**：每个 EventHub 设备一行——event 节点、名称、Android Classes、Bus（`0x0003`=USB / `0x0005`=Bluetooth / `0x0006`=virtual 等）、`VID:PID`、目录匹配结果（`[ID]` 精确命中内置 19 条 ID 目录；`[名称]` 名称兜底；未登记）、从 `getevent -lp` 提取的按键 / 轴 / 力反馈能力摘要。
- **`[2]` 目录 × keylayout 覆盖表**：内置的全部已知手柄 ID（含 Joy-Con 2006/2007）与本机是否存在对应 `Vendor_xxxx_Product_yyyy.kl`。
- **`[3]` 判定摘要**：已知主机手柄节点数、PICO 官方节点数、未登记节点数；未发现外部手柄时给出配对提示。
- **`[4]` 下一步命令**：按当前目标 serial 生成逐键采集命令。
- **`--json`**：结构化 `devices[]`（含 `capabilities[]`、`keylayout`、`match_by`、`family/model/catalog_note`）与 `known_catalog_keylayout[]`，可直接作为 T28 矩阵行的证据附件。

脚本的 VID:PID 解析在 2026-12-04 用在线真机（8 个真实节点）与本地伪造 adb 夹具（模拟 `054c:0ce6` DualSense 蓝牙节点、`057e:2009` Switch Pro 节点）双向验证：真实设备上 PICO 三节点与 keylayout 覆盖判定正确；模拟手柄上 `vid:pid` 精确匹配、能力词提取与 JSON 合法。

### 3.3 与 kit CLI 的关系

主仓 Go CLI 已有等价审计能力（v0.3.0 起在 `origin/main`，本 worktree 亦含源码 [`internal/gaming/gaming.go`](../internal/gaming/gaming.go)）：

- `spacepro gaming audit`：内核 HID / keylayout / UVC 审计；
- `spacepro gaming controller-check --json`：DualSense USB 音频劫持、Switch Pro + 无障碍 SSR 卡顿等专项诊断；
- `spacepro gaming uvc-check`：MS2130 采集卡 USB 速率 / 格式分类；
- `./scripts/install-gaming-apks.sh --list`：上述只读审计的 shell 版 + 游戏 APK 目录。

本脚本是不依赖 Go 构建、可在任意装有 adb 的机器上直接跑的矩阵采集器；后续 GAPS M8 计划中的 `spacepro gaming matrix` 子命令可消费本脚本的 JSON 输出汇总矩阵行。

---

## 4. 精确只读验证命令手册

以下命令全部只读，可在硬件专场反复执行；建议每台手柄连接后先跑第 1、2 条建档，再做第 3 条逐键采集。

```bash
# 0) 确认 transport（多设备时选一个；记录时序列号脱敏 PB3110****）
adb devices -l

# 1) 一键矩阵（推荐先跑，输出表格或 JSON）
ADB_SERIAL=<serial> ./scripts/controller-matrix-check.sh --json

# 2) 全量输入设备能力：设备名、节点、KEY/ABS/FF 码与轴量程
adb -s <serial> shell getevent -lp

# 3) 逐键实时事件：按下/松开每个键、把摇杆推到四角、扣动扳机；
#    -t 带时间戳，-l 显示键名；核对事件码与 min/max 量程
adb -s <serial> shell getevent -lt /dev/input/eventN

# 4) Android InputReader 视角：Classes/Sources、Identifier(bus/vendor/product)、
#    解析到的 KeyLayoutFile、Motion Ranges（摇杆范围）、KeyState
adb -s <serial> shell dumpsys input

# 5) 主机手柄 keylayout 覆盖（VID/PID 文件名即映射 profile）
adb -s <serial> shell 'find /system/usr/keylayout /vendor/usr/keylayout /product/usr/keylayout -type f \( -iname "Vendor_054c_*" -o -iname "Vendor_045e_*" -o -iname "Vendor_057e_*" \) 2>/dev/null'

# 6) 内核 HID / 力反馈 / UVC 配置与活跃驱动（多 transport 时必须带目标，否则探针静默跳过）
ADB_SERIAL=<serial> ./scripts/install-gaming-apks.sh --list

# 7) 蓝牙配对 / 连接状态（输出可能含蓝牙地址，归档前必须脱敏）
adb -s <serial> shell dumpsys bluetooth_manager | grep -E "Bonded devices|Name:|ConnectionState|state:"

# 8) PICO 官方手柄 / 追踪器专用只读自检（手柄需唤醒；严禁带 enable/inject 参数）
adb -s <serial> shell /system_ext/bin/pvrtracking_inject status
adb -s <serial> shell /system_ext/bin/pvrtracking_inject get-controller
```

> 经典命令 `adb shell cat /proc/bus/input/devices`（输出 `I: Bus=… Vendor=… Product=…` 块）在 B3110 量产固件上对 shell 返回 Permission denied（2026-12-04 实测）；在其他设备或 root 环境可用，其 `Bus=0003` 表示 USB、`Bus=0005` 表示蓝牙。

### 4.1 逐键事件码对照表（Linux input-event-codes，来源 [`input-event-codes.h`](https://github.com/torvalds/linux/blob/master/include/uapi/linux/input-event-codes.h)）

`getevent -lt` 输出的十六进制码按下表核对；不同驱动的轴分配可能不同，**以 `getevent -lp` 打印的 min/max 为准**。

| 事件码 | 十六进制 | 通用含义 | PlayStation 常见键 | Xbox / Switch 常见键 |
| :--- | :---: | :--- | :--- | :--- |
| `BTN_SOUTH` | `0x130` | 主动作键（下） | Cross（×） | A（Xbox）/ B（Switch 右下） |
| `BTN_EAST` | `0x131` | 主动作键（右） | Circle（○） | B / A |
| `BTN_WEST` | `0x134` | 主动作键（左） | Square（□） | X / Y |
| `BTN_NORTH` | `0x133` | 主动作键（上） | Triangle（△） | Y / X |
| `BTN_TL` / `BTN_TR` | `0x136` / `0x137` | 左肩 / 右肩 | L1 / R1 | LB / RB；L / R |
| `BTN_TL2` / `BTN_TR2` | `0x138` / `0x139` | 左扳机 / 右扳机（数字键位） | L2 / R2 按下 | LT / RT；ZL / ZR |
| `BTN_SELECT` / `BTN_START` | `0x13a` / `0x13b` | 选择 / 开始 | Share / Options（DS4 为 Share/Options；DualSense 为 Create/Options） | View / Menu；− / + |
| `BTN_MODE` | `0x13c` | 中央模式键 | PS 键 | Guide / Home |
| `BTN_THUMBL` / `BTN_THUMBR` | `0x13d` / `0x13e` | 左 / 右摇杆按压 | L3 / R3 | LS / RS；摇杆按压 |
| `ABS_X` / `ABS_Y` | `0x00` / `0x01` | 左摇杆 X / Y | 左摇杆 | 左摇杆 |
| `ABS_RX` / `ABS_RY` | `0x03` / `0x04` | 右摇杆 X / Y | 右摇杆 | 右摇杆 |
| `ABS_Z` / `ABS_RZ` | `0x02` / `0x05` | 常见为左 / 右模拟扳机 | L2 / R2 模拟量 | LT / RT（部分驱动 Z/RZ） |
| `ABS_HAT0X` / `ABS_HAT0Y` | `0x10` / `0x11` | 方向键十字轴 | D-pad | D-pad |

DualSense / DS4 经 `hid-playstation` 还可能出现触控板的 `ABS_MT_*` 与陀螺仪独立输入节点；Switch Pro 的 HD Rumble 与 IMU 走厂商报告，不一定表现为标准 `FF_RUMBLE` / 标准轴。这些差异全部列入待实测。

---

## 5. 硬件专场 Day-1 测试清单（每台设备一份）

建议与 [`handoff/GAPS_ideas-ecosystem.md`](./handoff/GAPS_ideas-ecosystem.md) M8/M9、[`handoff/MASTER_BACKLOG.md`](./handoff/MASTER_BACKLOG.md) T28 的「外设验收专场」合并为一次窗口：用户提供 2×PS5、2×Switch、1×Xbox 与全部手柄并现场配对，Agent 只跑只读采集与已授权的应用操作，录屏可见手柄输入与画面响应。每台设备先填第 5.8 节记录模板，再执行对应清单；所有产物（命令输出 JSON、日志、录屏、截图）放脱敏证据目录，结论回填第 1 节与本文日期列。

### 5.1 PS5 DualSense / DualSense Edge（每只各跑一遍）

- [ ] 头显「设置 → 蓝牙」配对（或 USB-C OTG 直连计算盒 C 口；记录线材 / 是否经扩展坞 / 供电方式）。
- [ ] 运行 `controller-matrix-check.sh --json`：确认 `054c:0ce6` / `054c:0df2` 行 `match_by=vid:pid`、Bus=`Bluetooth` 或 `USB`、`keylayout` 指向对应 `Vendor_054c_*` 文件；保存 JSON。
- [ ] `getevent -lt` 逐键：Cross/Circle/Square/Triangle、L1/R1、L2/R2（含半扣连续值）、Create/Options、PS、触控板按压、麦克风静音、L3/R3、D-pad；记录每个事件码与有无漏键。
- [ ] 摇杆：静止 30 s 记录中心值与抖动；推到四角记录 min/max；松手回中记录漂移量。
- [ ] 扳机：L2/R2 从 0 到满程记录模拟量级数（预期 0–255 或驱动量程）；Edge 额外背键与可换摇杆模块逐键 / 量程。
- [ ] 震动：在 Chiaki / PXPlay 或任意触发震动的测试中验证双马达；`getevent -lp` 确认 `FF_RUMBLE`；记录主观强度与左右差异；Edge 同测。
- [ ] 陀螺仪：在支持体感的客户端（Chiaki-ng / PXPlay / 模拟器）验证六轴；记录 Android 是否暴露传感器或仅客户端 HID 直读。
- [ ] 音频路由：USB 连接后 `adb shell dumpsys audio | grep -A6 '^- STREAM_MUSIC:'`，确认未被手柄耳机孔 / USB 音频劫持；若劫持，跑 [`scripts/spacepro-audio-doctor.sh`](../scripts/spacepro-audio-doctor.sh) 或在设置中切回头显扬声器并记录。
- [ ] Remote Play 闭环：用 [`install-gaming-apks.sh`](../scripts/install-gaming-apks.sh) 装 Chiaki / chiaki-ng（或 PXPlay），连一台 PS5 进游戏 ≥10 分钟；记录分辨率 / 帧率 / 码率 / 主观延迟 / 断连；录屏同时拍到按键与画面。
- [ ] 蓝牙稳定性：连续 15 分钟，记录断连次数、重连耗时、`getevent -lt` 按键时间戳到画面响应的粗略延迟（录屏逐帧）。
- [ ] 归档并回填矩阵（含手柄固件版本、头显 OS 版本、日期、操作者代号）。

### 5.2 PS4 DualShock 4（v1 / v2 / 接收器）

- [ ] 蓝牙配对或 USB 有线；接收器经 OTG 时确认供电与配对模式。
- [ ] 脚本确认 `054c:05c4` / `09cc` / `0ba0` 命中及实际解析的 kl（注意 `_Version_*` 变体与设备 `version` 字段对应）。
- [ ] 逐键 / 摇杆 / 扳机 / 震动同 5.1 第 3–6 项；额外验证触控板按压与滑动、Share/Options、灯条状态（预期灯条不可控，记录实际表现）、陀螺仪。
- [ ] Remote Play：Chiaki 连 PS4/PS5 各一次；如有官方 PS Remote Play APK 对照记录外设识别情况。
- [ ] 15 分钟稳定性与延迟记录；归档回填。

### 5.3 Nintendo Switch Pro Controller

- [ ] 长按手柄配对键，在头显蓝牙设置配对；USB-C 有线对照一次。
- [ ] 脚本确认 `057e:2009`、`KeyLayoutFile=Vendor_057e_Product_2009.kl`；保存能力摘要（重点看 `ABS_Z/ABS_RZ/HAT` 与 `FF_RUMBLE` 有无）。
- [ ] 逐键（含 Home、截图、+ / −）；记录任天堂 / Xbox 布局在 Android 下的实际键位映射是否符合预期（必要时在游戏内改键）。
- [ ] ZL/ZR 模拟量、双摇杆量程、HD Rumble 实际表现（标准振动 API 是否生效）、陀螺仪在 Dolphin / 支持应用中的可用性。
- [ ] 跑 `spacepro gaming controller-check --json`（或对照 [`internal/gaming/gaming.go`](../internal/gaming/gaming.go) 的检测项）：记录已启用无障碍服务列表与 SSR 卡顿风险判定；在关闭非必要无障碍服务前后各做 5 分钟周期卡顿观察（可配合 `getevent -lt` 时间戳与录屏）。
- [ ] 真实游戏闭环 ≥10 分钟（头显 Android 游戏 / 模拟器；或 Moonlight 串 PC），录屏可见输入响应。
- [ ] 15 分钟蓝牙稳定性、断连与延迟；归档回填。

### 5.4 Nintendo Joy-Con（左 / 右分体）

- [ ] 左右分别进入配对并在头显蓝牙中配对；脚本应出现两个节点，记录各自名称 / `VID:PID=057e:2006/2007`（若 Identifier 为全零则以名称 + `getevent` 节点为准）。
- [ ] 确认 Android 是否把两只识别为两个独立 InputDevice（预期是）；记录 `dumpsys input` 中两个 Device 块的 Classes / Sources。
- [ ] 分柄逐键：左柄方向键 / − / 截图 / L / ZL / SL / SR / 左摇杆；右柄 ABXY / + / Home / R / ZR / SL / SR / 右摇杆；记录缺失或错映射（无专用 kl 的影响）。
- [ ] 分别验证摇杆、HD Rumble、陀螺仪；双柄同时操作 10 分钟，记录双链路断连 / 不同步。
- [ ] 合并方案试验：Joy-Con 握持配件（有线 / 蓝牙握把）、Android 键位映射工具或应用内双设备合并；记录可行方案与配置（映射配置入库是 GAPS M8 任务 2）。
- [ ] 归档回填；若分体不可用，在矩阵结论列写「部分可用 + 替代方案」，不夸大。

### 5.5 Xbox Series X/S 与 Xbox One / 360 族

- [ ] 验收前用 Windows / 手机 Xbox Accessories 更新手柄固件，记录固件版本（蓝牙协议行为与固件强相关）。
- [ ] USB-C 有线直连：脚本确认 `045e:0b12`（Series）或对应 PID；再蓝牙配对，记录连接方式下实际 `VID:PID`、Bus 与解析 kl（Series 蓝牙可能不是 `0b12`，以实测为准）。
- [ ] 360 手柄 + 无线接收器：OTG 接接收器，确认供电；`028e/028f` 识别与配对。
- [ ] 逐键含 Guide（记录是否被系统拦截 / 呼出什么）、View/Menu、LS/RS、LB/RB；LT/RT 模拟量程；震动（含扳机脉冲震动若有）与 Elite 背键。
- [ ] 闭环 A：`--better-xcloud` 装 better-xcloud，登录 Xbox 云游戏 / 远程 Play 做 ≥10 分钟（账号授权由用户完成）。
- [ ] 闭环 B：Moonlight / Artemis 串 PC（Sunshine/Apollo）验证标准 gamepad。
- [ ] 闭环 C（对照）：Chiaki 中用 Xbox 手柄映射操作 PS Remote Play，记录键位映射与延迟。
- [ ] 15 分钟稳定性；归档回填。

### 5.6 PICO 官方 Space Controller（双 6DoF 手柄）

- [ ] 系统设置确认左右手柄已配对、电量、固件版本；记录零售批次供电形式（AA 电池 / 内置充电）与单柄重量（[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) §1.1 列为待复核）。
- [ ] 启动已装机的验收台 `dev.spacepro.trackerharness`（源码 [`examples/controller-tracker-harness/`](../examples/controller-tracker-harness/)；若 APK 与源码 HEAD 不一致，按该目录 README / 既有流程重建安装，安装属写操作需授权窗口）。
- [ ] ControllersPanel：左右手 6DoF 位姿 / 四元数、按键快照、Trigger/Grip 模拟值与 0.45/0.75 滞回、摇杆靶面、X/Y/A/B 触摸、电量；逐项操作并记录。
- [ ] 只读自检（手柄唤醒后）：`adb shell /system_ext/bin/pvrtracking_inject status` 与 `get-controller`；若 `gtestSwan` 需跑结构体基线，按 [`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) 第七节命令（手柄未唤醒时勿直接跑 ControllerStatus）。
- [ ] HapticsPanel：75 / 170 / 300 / 450 Hz 单脉冲、50–500 Hz 扫频、阻尼波形、急停；逐档主观记录（清脆 / 厚重 / 解析度）与是否双柄一致。
- [ ] BackGuardPanel：按左 Y / 右 B，确认 `OnBackInvokedCallback` 计数增加且不退出应用；记录系统级 Back 行为。
- [ ] 射线与追踪：静止 / 快速挥动的指向稳定、贴胸遮挡后 IMU 预测与恢复、放下手柄 3 秒回退眼手捏合；记录丢帧 / 漂移 / 断连。
- [ ] 同步录屏 + `adb logcat`（过滤 harness / Controller / BodyTracking / Haptic）与应用内 NDJSON；归档回填第 1 节 PICO 行与 T28。

### 5.7 PICO Motion Tracker（2 脚踝 + 1 腰部）

- [ ] 在系统「PICO 体感追踪器」App 确认 3 颗追踪器经 2.4 GHz 配对、电量、固件；记录左右脚踝与腰部编号 / 佩戴朝向。
- [ ] 启动 harness BodyTrackersPanel：确认 24 关节骨架与腰 `#0` / 左踝 `#7` / 右踝 `#8` 三点数据；执行 5 秒看脚校准并计时（记录实际耗时）。
- [ ] 模式对照：仅 2 脚踝（14 / 24 关节基础全身）vs 2 脚踝 + 腰部（3 点）；腰部前向（腹部，坐姿 / 办公）与后向（后腰，舞蹈 / 深蹲）各测一组。
- [ ] 漂移采样：静止 5 / 10 分钟记录骨盆 / 脚踝偏航；久坐桌后遮挡 10 分钟后微侧身的光学归零时间；磁铁干扰（音箱 / 皮带扣）下 `>28°` 跳变预警是否触发。
- [ ] 动作识别：迈步 / 抬脚准确率主观计数（对照官方 `>98%–99%` 口径）；弯腰 / 扭胯 / 盘腿 / 坐姿稳定性。
- [ ] 跑 `controller-matrix-check.sh` 与 `getevent -lp`，确认追踪器是否产生任何 Input 节点（预期无）；记录数据通路以 OpenXR / PXR API 为准。
- [ ] 可选：PICO Connect 透传全身到 SteamVR（VRChat）验证。
- [ ] 归档 `metrics.json` + 录屏 + 校准耗时，回填 [`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) 第七节与 T28。

### 5.8 每台设备的统一记录模板（建议存为 `docs/media/controller-day1/<日期>-<设备>/matrix-row.json`）

| 字段 | 填写说明 |
| :--- | :--- |
| 日期 / 操作者代号 | 如 `2026-12-xx / qa-<topic>`；不写真实姓名 |
| 头显基线 | 型号 `B3110`、PICO OS 版本、固件 incremental、内核（可由 `getprop ro.pui.build.version` 等只读获取） |
| 设备型号 / 固件 | 手柄商品名、硬件批次、手柄自身固件版本（Xbox Accessories / 主机 / 系统设置可见项） |
| 连接方式 | 头显蓝牙 / 头显 USB-C OTG / 官方坞 / 伴随 Mac 蓝牙或 USB（本矩阵只验收头显侧；Mac 侧另记） |
| ADB 目标 | transport 或脱敏序列号 `PB3110****` |
| EventHub 节点 | `/dev/input/eventN`、`name` 原文、Bus、`VID:PID`、`KeyLayoutFile` |
| 脚本输出 | `controller-matrix-check.sh --json` 原始文件路径 |
| 按键结果 | 逐键 `事件码=通过/失败/无映射` 列表 |
| 摇杆 | 中心值、min/max、30 s 漂移 |
| 扳机 | 模拟量级数与滞回 |
| 震动 | FF 能力、触发方式、主观档位、异常 |
| 陀螺仪 | 是否可见 / 哪个客户端验证 / 结果 |
| 延迟与断连 | `getevent -lt` 时间戳分析、15 min 断连次数、录屏逐帧延迟估计 |
| 应用闭环 | 客户端 / 游戏名、版本、时长、分辨率帧率、录屏路径 |
| 结论 | `可用 / 部分可用 / 不可用` + 替代方案 |
| 证据路径 | 脱敏日志 / JSON / 截图 / 录屏的仓库内相对路径或证据目录 manifest |

---

## 6. 已知坑与排障（均有仓库内来源）

1. **多 ADB transport 导致 `more than one device`**：当天头显同时有 USB（`PB3110****`）、tailcat 环回 `127.0.0.1:15555`、LAN `<private-ip>:5555` 三个 transport。任何脚本 / CLI 调用都显式 `-s` 或设 `ADB_SERIAL`；本脚本在未指定且 transport 数 ≠ 1 时直接退出并列出目标。来源：2026-12-04 `adb devices` 实测；[`handoff/GAPS_connectivity.md`](./handoff/GAPS_connectivity.md) OK-1。
2. **shell 读不到 `/proc/bus/input/devices` 与 sysfs ID**：量产 `user` 固件 + SELinux 限制（2026-12-04 实测 Permission denied / 空）。用 `dumpsys input` 的 `Identifier:` 取 VID:PID；这是本脚本的主解析路径。
3. **DualSense USB-C 音频劫持**：DualSense 自带 3.5 mm 耳机孔与 USB 音频接口，OTG 直连后 Android 可能把 `STREAM_MUSIC` 路由到手柄音频端点，头显扬声器无声。检测与修复见 [`scripts/spacepro-audio-doctor.sh`](../scripts/spacepro-audio-doctor.sh)（内含 DualSense / `054c` 路由判断）与 [`internal/gaming/gaming.go`](../internal/gaming/gaming.go) `DualSenseAudioHijack`；手动路径：设置 → 声音 → 选头显内置扬声器，或开发者选项关闭「禁用 USB 音频路由」的反向操作（以实际选项文案为准，待实测记录）。
4. **Switch Pro 蓝牙周期性卡顿**：Android 无障碍服务 + 蓝牙 SSR 嗅探子速率可致 100–300 ms 周期输入延迟尖峰；`spacepro gaming controller-check` 会列出已启用无障碍服务并提示。验收时记录无障碍列表并做 A/B。来源：[`internal/gaming/gaming.go`](../internal/gaming/gaming.go) `controller-check` 实现。
5. **Joy-Con 分体是两个节点且无专用 kl**：不要假设系统会合并成一个手柄；合并 / 键位重映射需要应用层或映射工具，验收结论按两个 InputDevice 记录。
6. **PICO 手柄 Y/B 默认 Back**：Full Space 应用必须注册 `OnBackInvokedCallback` 拦截，否则按 Y/B 会退出面板 / 应用；验收台 BackGuardPanel 专门验证。来源：[`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) §1.1、§3.1。
7. **蓝牙配对可能需要佩戴 / 头显 UI 触点**：只读 adb 不能代替系统蓝牙配对确认；硬件专场由用户在头显内完成配对，Agent 随后只读采集。
8. **证据脱敏**：`dumpsys bluetooth_manager` 可能含蓝牙地址，`adb devices` 含序列号，网络命令可能含私网 IP；归档前用 [`scripts/zero-leak-audit.sh`](../scripts/zero-leak-audit.sh) 与扩展正则检查，序列号统一 `PB3110****`。
9. **不要把调研结论当实测签收**：本文第 1 节的驱动 / kl 支持是真机文件证据，但「按键 / 震动 / 陀螺仪 / 延迟 / Remote Play 闭环」在 T28 完成前一律保持 `待实测`；回填时必须带日期与证据路径。

---

## 7. 来源与复核记录

### 7.1 仓库内来源（相对链接）

- [`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md)：Space Controller 规格 / 按键 / HyperSense 50–500 Hz / OpenXR Action 表 / Motion Tracker 规格与校准 / Day-1 Runbook。
- [`PLAYSTATION_AND_BEYOND_VISION.md`](./PLAYSTATION_AND_BEYOND_VISION.md)：B3110 内核 HID 配置、`/sys/bus/hid/drivers`、054c / 045e / 057e keylayout 表、Remote Play 三方案（Chiaki / PXPlay / 官方）、UVC 采集卡与官方 Dock、PSVR2 Sense 边界。
- [`handoff/GAPS_ideas-ecosystem.md`](./handoff/GAPS_ideas-ecosystem.md)：M8（本矩阵与脚本的任务定义、用户手柄存量、2026-12-04 04:01 设备只读现状）、M9（官方手柄 / 追踪器验收与 harness）。
- [`handoff/MASTER_BACKLOG.md`](./handoff/MASTER_BACKLOG.md)：T28（P0 设备 QA：DualSense `054c:0ce6` / Switch Pro `057e:2009` / Xbox `045e:02ea` 蓝牙 / OTG 实测、harness 触觉 75–450 Hz、24 关节 + 5 秒校准、延迟断连、视频 + JSON 回写）。
- [`handoff/GAPS_connectivity.md`](./handoff/GAPS_connectivity.md)：多 transport / 无线 ADB 现状与只读核查边界。
- [`scripts/controller-matrix-check.sh`](../scripts/controller-matrix-check.sh)：本矩阵配套只读采集脚本（本文交付物之一）。
- [`scripts/install-gaming-apks.sh`](../scripts/install-gaming-apks.sh)：`--list` 内核 / keylayout 审计与 8 个游戏 / 串流 APK 目录（Chiaki、chiaki-ng、PXPlay 说明、better-xcloud、Moonlight 系、ALVR、WiVRn）。
- [`scripts/spacepro-audio-doctor.sh`](../scripts/spacepro-audio-doctor.sh)：DualSense 音频路由劫持诊断。
- [`internal/gaming/gaming.go`](../internal/gaming/gaming.go)：`gaming audit / controller-check / uvc-check` 的检测逻辑（DualSense 音频劫持、Switch Pro SSR 卡顿、USB 设备 ID 枚举）。
- [`examples/controller-tracker-harness/`](../examples/controller-tracker-harness/)：首日硬件验收台源码（`dev.spacepro.trackerharness`）。
- [`scripts/zero-leak-audit.sh`](../scripts/zero-leak-audit.sh)：公开仓库脱敏门禁。

### 7.2 上游公开来源（VID/PID 与事件码的权威对照）

- Linux Sony PlayStation HID 驱动（DualSense / Edge / DS4 / DS3、力反馈）：<https://github.com/torvalds/linux/blob/master/drivers/hid/hid-playstation.c>
- Linux Microsoft Xbox `xpad` 驱动（045e 各 PID、FF）：<https://github.com/torvalds/linux/blob/master/drivers/input/joystick/xpad.c>
- Linux Nintendo HID 驱动（Switch Pro `2009`、Joy-Con `2006/2007`、HD Rumble / IMU）：<https://github.com/torvalds/linux/blob/master/drivers/hid/hid-nintendo.c>
- Linux 输入事件码（`BTN_*` / `ABS_*`）：<https://github.com/torvalds/linux/blob/master/include/uapi/linux/input-event-codes.h>
- AOSP 原生 keylayout 目录（`Vendor_xxxx_Product_yyyy.kl` 命名与上游 profile）：<https://android.googlesource.com/platform/frameworks/base/+/refs/heads/main/data/keyboards/>
- Chiaki（开源 PS Remote Play 客户端）：<https://github.com/thestr4ng3r/chiaki>；chiaki-ng 扩展：`SalamiTheMan/chiaki-ng-android-extended`（经 [`install-gaming-apks.sh`](../scripts/install-gaming-apks.sh) 的 Release API 解析）。

### 7.3 本文采集的只读命令记录（2026-12-04）

| 命令（目标 `127.0.0.1:15555`） | 结果用途 |
| :--- | :--- |
| `adb devices -l` | 3 个 device transport（USB 序列号脱敏 `PB3110****`、环回、LAN `<private-ip>:5555`） |
| `adb shell` 列举三个 keylayout 目录并按 VID `054c`/`045e`/`057e` 过滤（完整命令见第 2.2 节代码块） | 第 2.2 节 29 个 kl 文件清单 |
| `adb shell dumpsys input` | 第 2.1 节 EventHub 设备块、Identifier、Classes、KeyLayoutFile |
| `adb shell getevent -lp` | 8 个输入节点的按键 / 轴 / FF 能力（含 `qcom-hv-haptics`） |
| `adb shell cat /proc/bus/input/devices` | `Permission denied`（固件权限边界，已记入第 2.1 节） |
| `adb shell dumpsys bluetooth_manager`（再过滤 Bonded devices / Name / ConnectionState） | 蓝牙 ON、Bonded devices 为空（当时无已配对外设） |
| `./scripts/controller-matrix-check.sh`（真机 + `--json`） | 脚本输出与本文第 2 节一致；JSON 通过 `python3 -m json.tool` 校验 |

### 7.4 怀疑论复核记录（2026-12-04 04:21 CST，独立只读复跑）

本文成稿后由独立事实核查按引用来源逐项复跑（目标 transport `127.0.0.1:15555`，全程只读，未做任何写操作）：

| 复核项 | 复核命令 / 来源 | 结果 |
| :--- | :--- | :--- |
| 文首设备身份（B3110/swan/SM8850P、PICO OS 6.3.0、OTA 标签、Android 16 SDK 36、内核） | `getprop ro.product.model/device`、`ro.soc.model`、`ro.pui.build.version`、`persist.sys.monitor.ota`、`ro.build.version.sdk`、`uname -r` | 全部一致；OTA 标签 `6.3.0-202611281415-RELEASE-user-swan-b19009` 与文首逐字相同；内核完整串为 `6.12.58-android16-6-maybe-dirty-4k`，文首取基础版本 `6.12.58-android16` |
| 第 2.2 节 29 个 kl 清单 | 第 2.2 节 find 命令 | 29 个文件 basename 与表逐行一致：`054c` 18 个、`045e` 10 个、`057e` 1 个；无 `2006/2007` 专用 kl；全部位于 `/system/usr/keylayout` |
| 内核配置与 USB Host | `zcat /proc/config.gz`；`pm list features`；`install-gaming-apks.sh --list --serial …` | `HID_PLAYSTATION=y`、`PLAYSTATION_FF=y`、`HID_SONY=y`、`JOYSTICK_XPAD=y`、`BT_HIDP=m`、`HID_NINTENDO=y`、`USB_VIDEO_CLASS=y`；特性含 `android.hardware.usb.host`；活跃驱动含 `playstation/sony/nintendo` |
| 第 2.1 节 EventHub 快照 | `dumpsys input` | 8 个 EventHub 块的 ID / 节点 / 名称 / Classes / Identifier / KeyLayoutFile 与表完全一致；两个 `pico-virtual-input-1-5574/5566` 的 InputReader Sources 确为 `KEYBOARD \| TOUCHSCREEN \| MOUSE`（非 GAMEPAD）；`pvr-virtual-input-0` 为 `ControllerNum: 1`、Sources 含 `DPAD/GAMEPAD` |
| 触觉与轴能力 | `getevent -lp` | 恰 8 个 `add device`（event0–event7）；`qcom-hv-haptics` 带 `FF_RUMBLE/FF_PERIODIC/FF_CONSTANT/FF_CUSTOM/FF_GAIN`；两个 pico 节点 `ABS_Z min 0 max 100000` 及 `ABS_MT_POSITION_X/Y` 轴与本文一致 |
| 权限边界 | `cat /proc/bus/input/devices`；读 `/sys/class/input/input*/name` 与 `id/*` | proc 返回 `Permission denied`；sysfs name 与 `id/vendor\|product\|version` 均 `Permission denied`；已据此把第 2.1 节路径表述改为实测路径 |
| 脚本行为与退出码 | 真机表格 / `--json`；无 serial 三 transport；坏 serial；坏参数；`bash -n`；`python3 -m json.tool` | 摘要计数 `0 / 3 / 1` 与第 2.1 节一致；JSON 合法，目录 19 条、kl 覆盖 17/19（仅 Joy-Con 2006/2007 无专用）；无 serial 退出 2、坏 serial 退出 1、坏参数退出 2；脚本有可执行位 |
| 模拟手柄夹具 | 临时 fake adb（位于 `/tmp`，不入库）喂入 `054c:0ce6` 蓝牙 DualSense 与 `057e:2009` Switch Pro 的 dumpsys/getevent/find 夹具 | 两者均 `match_by=vid:pid` 精确命中、能力词提取与 kl 关联正确、JSON 合法；复现了第 3.2 节所述夹具验证 |
| 仓库内引用来源 | 通读 `CONTROLLERS_AND_TRACKERS.md`、`PLAYSTATION_AND_BEYOND_VISION.md`、`handoff/GAPS_ideas-ecosystem.md` M8/M9、`handoff/MASTER_BACKLOG.md` T28、`handoff/GAPS_connectivity.md` OK-1、`internal/gaming/gaming.go`、`scripts/install-gaming-apks.sh`、`scripts/spacepro-audio-doctor.sh`、`examples/controller-tracker-harness/`；只读 `pm list packages` 与 `/system_ext/bin` 列举 | 手柄存量 2×PS5 / 2×Switch / 1×Xbox 与未验收结论、M8 的 04:01 八节点基线、T28 验收口径、SSR 100–300 ms 编码提示（`gaming.go` controller-check）、PXPlay USB OTG 头注、HyperSense 50–500 Hz 与 harness 75/170/300/450 Hz 预设及 0.45/0.75 滞回、包 `dev.spacepro.trackerharness` 已装机、`pvrtracking_inject`/`gtestSwan` 路径均与来源一致 |
| 链接与脱敏 | 脚本化解析全部相对链接；外部 URL 逐个请求；运行 `scripts/zero-leak-audit.sh` | 62 个相对链接全部解析；7 个外部 URL 均返回 HTTP 200；本文与 `scripts/controller-matrix-check.sh` 不含序列号 / 私网 IP / 令牌等审计正则命中 |

本次复核修正 6 处表述：DS4/PS3 行识别列「6 个 kl 文件」的错误计数（本组 4 个 PID 实为 14 个 kl 文件）、DS4 接收器 `0ba0` 的 kl 变体数量（仅 `_Version_8111`，非三种版本齐全）、Xbox 族「10 个 `045e` kl」的计数口径（本行 9 个 + 上一行 `0b12`）、sysfs 权限路径与报错原文、两处 keylayout `find` 命令补设备侧 `2>/dev/null` 并注明 B3110 仅 `/system/usr/keylayout` 存在、`install-gaming-apks.sh --list` 在多 transport 下需显式 serial（否则探针静默跳过）。第 1 节全部行为列（逐键 / 摇杆量程 / 扳机模拟量 / 震动波形 / 陀螺仪可读性 / 延迟 / Remote Play 闭环）在硬件专场完成前继续保持 `待实测`，本次文件与固件证据复核不升级任何行为结论。

---

## 8. 回填与维护规则

1. 每次硬件专场后，把第 1 节对应行的 `待实测` 改为 `实测通过 / 部分通过 / 不通过`，并在备注列追加日期与证据路径；同步更新 [`CONTROLLERS_AND_TRACKERS.md`](./CONTROLLERS_AND_TRACKERS.md) 第七节与 [`handoff/MASTER_BACKLOG.md`](./handoff/MASTER_BACKLOG.md) T28 状态。
2. 新增手柄型号时，在 [`scripts/controller-matrix-check.sh`](../scripts/controller-matrix-check.sh) 的 `KNOWN_CATALOG` 增加 `vid|pid|厂商|型号|说明` 行（含名称兜底规则），并用 `bash -n` 与一次 `--json` 自检。
3. 任何结论变更必须带证据（命令输出 / JSON / 录屏），区分「内核支持」「节点识别」「应用闭环」三个层级；无法验证的格子保留 `待实测`，不得用公开资料替代本机验收。
4. 本文与脚本进入公开仓库前过 `./scripts/zero-leak-audit.sh`；CI 的文档链接检查覆盖 `docs/*.md` 中的相对链接，新增链接须确保目标存在。
