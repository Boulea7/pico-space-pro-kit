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
| **低延迟有线/局域网视频导播推流** | 投屏依赖 AirPlay / Mac 屏幕镜像，难以作为标准低成本导播硬件源接入 | 通过 USB `adb forward` 直连头显 **4K 30fps（`3840×2160`、`~15 Mbps`）原生 HTTP-FLV** 喂给 OBS `ffmpeg_source`，零浏览器窗口开销、可直接出 **OBS Virtual Camera** 上会/直播 |
