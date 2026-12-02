# PICO Space Pro × PlayStation 生态、外设直连与超越 Vision Pro 的极客玩法指南

> 本文所有硬件、内核与系统特性结论均基于 **PICO Space Pro**（`B3110` / Android 16 / Linux `6.12.58` / PICO OS `6.3.0`）真机只读探测实测。

---

## 一、PlayStation Remote Play 与手柄生态实机核验

### 1. 内核 HID 驱动与手柄原生键值支持

真机查验 `/proc/config.gz`、`/sys/bus/hid/drivers` 与 `/system/usr/keylayout/`，确认系统已内建完整 Sony PlayStation 家族及主流主机手柄支持，支持**蓝牙无线配对**与 **USB-C 有线 OTG 直连**：

- **内核驱动（均已编入 `=y` / `=m`）**：
  - `CONFIG_HID_PLAYSTATION=y` + `CONFIG_PLAYSTATION_FF=y`（PlayStation 官方驱动 + 力反馈震动）
  - `CONFIG_HID_SONY=y`
  - `CONFIG_JOYSTICK_XPAD=y`（Xbox 系列有线/适配器驱动）
  - `CONFIG_BT_HIDP=m`、`CONFIG_INPUT_UINPUT=y`、`CONFIG_UHID=y`
  - `/sys/bus/hid/drivers` 活跃注册：`playstation`、`sony`、`nintendo`、`hid-steam`、`wacom`、`magicmouse`、`apple`、`logitech-hidpp-device`
- **原生按键映射文件（`/system/usr/keylayout/` 实机存在）**：

| 厂商 VID | 产品 PID | 对应手柄 |
| :--- | :--- | :--- |
| `054c` (Sony) | `0ce6`（及 fallback） | **PS5 DualSense** |
| `054c` (Sony) | `0df2`（及 fallback） | **PS5 DualSense Edge** |
| `054c` (Sony) | `05c4` / `09cc` / `0ba0`（含各固件版本） | **PS4 DualShock 4**（v1 / v2 / USB 接收器） |
| `054c` (Sony) | `0268` | **PS3 DualShock 3** |
| `045e` (Microsoft) | `0b12` 等 10 个 profile | **Xbox Series X\|S** / Xbox One 无线/有线手柄 |
| `057e` (Nintendo) | `2009` | **Nintendo Switch Pro Controller** |

> 可通过 `./scripts/install-gaming-apks.sh --list`（或 `make gaming-check`）在你的真机上随时复查上述内核与 keylayout 支持。

---

### 2. 打通 PS5 / PS4 画面与手柄的 3 条实用路径

| 方案 | 接入方式与客户端 | 特点与适用场景 |
| :--- | :--- | :--- |
| **方案 A：局域网 / 公网 Remote Play 串流** | **1. `Chiaki`（开源）**：`thestr4ng3r/chiaki` Android APK（可用 `./scripts/install-gaming-apks.sh --chiaki` 一键侧载）<br>**2. `PXPlay`（原 PSPlay，付费第三方）**：支持 1080p60、HDR 与更完整的 DualSense 按键/触控板适配<br>**3. 官方 `PS Remote Play`**：支持远程唤醒（注意对非 Sony 官方手机外设直连校验较严格，往往更推荐 `Chiaki` / `PXPlay`） | 无需任何额外硬件采集卡；配合头显端已装的 Tailscale / FlClash 或家庭 Wi-Fi 6E/7 随时开大屏玩 PS5。 |
| **方案 B：USB-C UVC HDMI 采集卡零串流延迟直连** | 利用已核验的 **`CONFIG_USB_VIDEO_CLASS=y` + `CONFIG_MEDIA_USB_SUPPORT=y` + `android.hardware.usb.host`**，将 **HDMI -> USB-C UVC 采集卡**（如 MS2130 1080p60 等免驱 USB 3.0 采集棒）直插 Space Pro 计算盒 USB-C 口，配合头显内 UVC 相机/预览 App（如 USB Camera Pro / Noir 等）拉出 2D 空间窗口 | 彻底脱离 Wi-Fi 与 Remote Play 压缩排队，**Switch / PS5 / 笔记本 / 相机通用**，在高铁或离线环境也能当便携随身巨幕显示器。 |
| **方案 C：官方 PICO 互联扩展坞（Dock）** | PICO 官方选配扩展坞直接提供 **DP / HDMI / USB-C（4K / HDR10）** 视频输入切换 | 原生系统级管线输入，画质与延迟表现最佳，可直接切换接入 PS5 / Switch / PC。 |

---

### 3. 关于 PSVR2 Sense 手柄 6DoF 与系统边界的客观说明

- **为什么仅支持普通蓝牙 HID 的手柄≠ 6DoF**：Sony **PSVR2 Sense 手柄** 的 6DoF 空间定位依赖头显摄像头追踪手柄红外 LED 光环与专用算法授权（Apple visionOS 26 获得了 Sony 官方协同驱动适配）；在通用 Android 系统上直接蓝牙配对 PSVR2 Sense 手柄只能识别基础按键，**无法开箱即得 6DoF 红外空间追踪**。
- **Space Pro 侧更好的 VR 游戏路径**：
  - 空间交互与重度 VR 游戏直接使用 **Space Pro 原生双 6DoF 手柄 + PICO 体感追踪器（Motion Tracker）**；
  - 桌面手柄大作 / PS5 Remote Play 使用 **DualSense / DualSense Edge**；
  - 需要把 PCVR 游戏搬进空间，可通过 **PICO Connect**（无线/有线高码率 + 注视点渲染）、开源 **ALVR**（`./scripts/install-gaming-apks.sh --alvr`）或等待官方公测的 **DisplayPort 无压缩直连（DP-PCVR）**。

---

## 二、以前 Apple Vision Pro 做不到、PICO Space Pro 可落地的极客能力清单

| 能力维度 | Apple Vision Pro（受限边界） | PICO Space Pro（实机已核验能力） |
| :--- | :--- | :--- |
| **原生完整 PCVR 串流** | 无官方 PCVR 通路，仅依赖第三方 ALVR 社区移植且无官方手柄 6DoF（visionOS 26 后部分缓解但仍受生态与有线带宽限制） | 官方 **PICO Connect** 支持最高单眼 `5184×5184`、眼动 DFR / Quad Views、有线 USB 1000Mbps；另有开源 **ALVR (`v20.14.1`)** 与正在公测推进的 **DisplayPort 无压缩直连（DP-PCVR）** |
| **自由侧载与网络代理** | 侧载需 Xcode / 7 天重签（或付费签名）；系统级网络与后台常驻受严格沙箱限制 | **免签名 ADB 自由侧载任意 Android arm64 APK**：`Chiaki`（PS Remote）、`Moonlight`（4K Sunshine 游戏串流）、`FlClash`（Clash Meta TUN 全局/分流规则）、`Tailscale`、RetroArch / Dolphin / PPSSPP 多平台模拟器 |
| **USB-C Host 硬件外设生态** | 主机侧不开放通用 USB-C UVC 采集卡、声卡、MIDI 与数位板接入 | 实测启用 `android.hardware.usb.host`、`CONFIG_USB_VIDEO_CLASS=y`、`android.software.midi`、`wacom` HID 驱动与有线手柄直插，可外接 HDMI UVC 采集卡、USB DAC、MIDI 键盘等 |
| **底层系统自动化与免 Root Linux 工具链** | 无设备本地 SSHD / 底层诊断二进制；应用间无法通过命令行触发百余项系统级 UI/设备动作 | `/data/local/tmp` 免 Root 直接跑静态 **Ed25519 SSHD (`:2222`) + WireGuard P2P (`tailcat`)**；内置 `SensorTest`、`pxrseethroughservicetest`、`AudioTool` 等底层自检工具；通过 `pico-cli app-function` 开放 **14 个包共 294 项系统函数** |
| **原始空间感知与端侧 NPU 推理回读** | ARKit 对相机原始图像与透视纹理严格封锁（仅企业授权 Entitlement 可触达部分相机帧） | 提供 `XR_FB_passthrough` / `XR_META_environment_depth` 等 **170 项 OpenXR 扩展**，并支持 **SpatialML（LiteRT `.tflite`）** 在高通 NPU 上安全沙箱执行或显式 `Tensor.Readback` 回读结果张量 |
| **零打包空间网页应用** | WebSpatial 部署到 visionOS 需走 `@webspatial/builder` + Xcode 编译原生壳 | PICO OS 6 原生内置 `WebRouterActivity`（Chromium M138），携带 `xr_main_scene` Manifest 的网页直接通过 **`pico-cli url launch`** 或浏览器即可运行独立空间立体窗 |
| **低延迟有线/局域网视频导播推流** | 投屏依赖 AirPlay / Mac 屏幕镜像，难以作为标准低成本导播硬件源接入 | 通过 USB `adb forward` 或局域网 Wi-Fi `:3342` 直连头显 **4K 30fps（`3840×2160`、`~15 Mbps`）原生 HTTP-FLV** 喂给 OBS `ffmpeg_source`，零浏览器窗口开销、可直接出独立 Retina 投影窗口或虚拟摄像头上会/直播 |

---

## 三、深度对比增量与超越 Vision Pro 的七个核心应用场景

### 1. 深度开放能力补充核验（PICO Space Pro vs Apple Vision Pro / visionOS 26）

- **原始眼动追踪与生物特征权限边界**：
  - *Space Pro（实测确认）*：`EyeTrackingProvider`、`XR_EXT_eye_gaze_interaction`、`XR_PICO_eye_tracking`、`XR_META_foveation_eye_tracked`、`XR_PICO_ipd` 与 `XR_BD_facial_simulation` 在用户授予标准 `dangerous` 权限（`EYE_TRACKING`/`ETFR`/`FACE_TRACKING`）后向常规与侧载 Full Space 应用开放；Shared Space 下由 `InteractionKit` 自动承担眼手高亮与隐私隔离。
  - *Vision Pro*：消费级 App Store 与 Safari/WebXR 严禁应用读取实时原始注视点坐标（仅允许系统代渲染悬停反馈与捏合结果）。
- **端侧 NPU 透视视觉（`SpatialML` `SecureMR` + `RelaxMR`）与原始 dToF 深度**：
  - *Space Pro（实测 + 官方文档确认）*：`libpxrruntime.so` 导出 `170` 项 OpenXR 运行时扩展（含 `XR_PICO_camera_image`、`XR_META_environment_depth` 对应 Sony `IMX611` dToF、`XR_PICO_secure_mixed_reality`、`XR_PICO_readback_tensor_{opengles,vulkan}`）。除零泄漏沙箱模式 `SecureMR` 外，获得用户授权的应用还可通过 **`RelaxMR` / `readbackContentSuspend()`** 在本地 Hexagon NPU 上执行 `.tflite`（LiteRT）推理并回读结果张量，接驳端侧/云端多模态模型（VQA/目标识别）。
  - *Vision Pro*：普通开发者应用无法获取实时主摄视频帧与原始 LiDAR 深度图（`MainCameraAccess` 仅限企业开发者计划与 Apple Business Manager 内部私有分发）。
- **无线无绳控制（Wi-Fi ADB + SSH + `pico-cli` + Termux 容器路线）**：
  - *Space Pro（实测 + 文档确认）*：标准 `adb tcpip` / Android 16 无线调试 + `pico-cli device connect` + 无 root `/data/local/tmp` 静态 SSH/WireGuard (`spacepro-sshd` + `tailcat`) 可跨网段由外部 Agent 全权接管头显测试与 UI 操作；此外 Android 16 可侧载 **Termux + `proot-distro`** 运行端侧 Node/Python/MCP 工具链或 `llama.cpp`（若遇到后台进程被杀，需关闭 Android 16 子进程限制 `max_phantom_processes` 并给 Termux 关掉电池优化；高通 GPU/NPU 加速吞吐需进一步实测）。
  - *Vision Pro*：依赖苹果私有 CoreDevice（`xcrun devicectl`）与同网段 Bonjour 配对，受 Xcode 与 7 天签名限制，不支持任意 SSH 守护进程、Termux 容器或第三方 CLI UI/3D 树自动化。
- **多显示器桌面串流 vs 单屏限制**：
  - *Space Pro*：**PICO Connect** 支持通过 `pico_connect.add_screen` 在空间中同时拉出多块独立虚拟显示器，并兼容 Windows 与 macOS；*Vision Pro* 的原生 Mac Virtual Display 仍严格限制为单一虚拟显示器（仅超宽单流且限 macOS）。
- **USB-C Host 外设与 $299 开发者绑带对比**：
  - *Space Pro*：计算主机直接露出全功能 USB-C Host，免费支持 UVC 采集卡（音视频双通道）、USB DAC、USB MIDI 乐器、Wacom 与 PlayStation/Xbox/Switch 有线手柄；*Vision Pro* 消费版机身无开放数据口，即使购买 **$299 Developer Strap**，在 visionOS 26 下对 UVC 音频直通、外置 U 盘挂载、通用 USB-MIDI 与标准 USB HID 手柄仍存在显著限制。
- **Bootloader / KernelSU 与 AVF 虚拟化的客观真实边界**：
  - *Space Pro（本机实测确认）*：零售版 `user` 固件锁定 Bootloader（`flash.locked=1`，`verifiedbootstate=green`，Android 16 GKI `6.12.58` 含 `init_boot_a/b`）；截至 2026-12，**没有面向 `B3110` 的公开解锁工具或可用 Token**（社区老工具仅支持旧款 Neo 3 / PICO 4），严禁对未解锁槽位刷写镜像或强行 `fastboot flashing unlock`。虽然如果未来官方放开解锁，Android 16 `6.12` 内核理论上适配 Magisk (`init_boot`) 与 KernelSU LKM，且硬件具备 Qualcomm Gunyah AVF，但当前量产固件禁用了 `VmTerminalApp`，且经 Shell 强行启动 `--protected` Microdroid 会触发几秒后看门狗重启——因此稳定方案统一走 `/data/local/tmp` 免 Root 静态方案及 Termux 路线。

### 2. 七个最能发挥 Space Pro 独有优势的“杀手级”空间开发创意

1. **注视感应 AI Agent 多机驾驶舱**（`EyeTrackingProvider` / `InteractionKit` + `worldspace.set_window_*` + `spacepro-sshd`/`tailcat`）：注视某路编码 Agent 卡片时顺滑前突（Z-Elevation），展开可读源代码 Diff 与独立空间音频提示，无需切出即可无线批量编排多台主机。
2. **端侧 NPU「X 光级透视工作台」**（`SpatialML RelaxMR` + `Sony IMX611` dToF + `ETAF` 微距对焦 + 持久空间锚点）：近看物理主板/机柜/乐器时 ETAF 瞬时微距合焦，NPU 本地识别芯片、接口与文本并在物理设备表面精准锚定可被手部真实遮挡的 3D 标注卡片。
3. **1 秒 URL 变立体工作台（Zero-Install WebSpatial Vibe Coding）**（`SpaceWebAppRuntime` M138 + `@webspatial/react-sdk` + `pico-cli url launch`）：开发机 AI 写完 React 组件，头显 1 秒直拉为带真实 Z 轴玻璃分层、`Subwindow` 浮窗与 `<Model>`/`<Reality>` 3D 体的多窗空间应用，免 APK 编译与 Xcode 签名。
4. **免驱 USB-C MIDI / 声卡 + 空间 Ambisonics 混音台**（USB-C Host MIDI/DAC/UVC + 3D 房间遮挡声学 + 裸手 26 关节捏合推子）：外接实体合成器与 USB 采集卡，把各个音轨化作散落在房间里不同位置、随远近与墙体动态衰减混响的发光立体声球。
5. **零串流延迟主机游戏屏 + 多块 macOS/Linux 编程副屏混排**（USB-C MS2130 UVC / 官方 Dock DP-In + DualSense 原生震动 + `PICO Connect` 多屏 + 键盘/真人局部透视）：同时悬浮多块桌面编码屏与一块 4K/HDR 零延迟 PS5/Switch 屏，人走近时自动半透现身。
6. **房间锚定 3D Gaussian Splatting（3DGS）传送门与无线实时调参画廊**（SpatialCore 原生 `ModelComponent` 3DGS + `Form.Volumetric` + `pico-cli scene-inspector`）：在真实桌面和书架摆放 3DGS 立体微缩景箱，捏合走入 Full Space 全屏传送门，并通过 Wi-Fi CLI 热修改光照并导出 `.usdz`。
7. **把头显本身变成“自动驾驶测试/自动化节点”**（294 项 App Functions + `pico-cli interact` 语义动作 + `capture record --camera-orbit` + `mProximityPositive` 佩戴感知）：佩戴即自动联动 Mac 保活、重排视野窗口并拉起工作流；Agent 改完代码无线部署后可自动抓 3D 节点、录环拍视频与 Perfetto Trace 完成零人工介入回归 QA。
