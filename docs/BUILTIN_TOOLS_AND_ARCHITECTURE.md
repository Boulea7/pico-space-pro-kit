# PICO Space Pro 内置工具、OpenXR 运行时与 Spatial OS Architecture 架构说明

> 本文基于对 **PICO Space Pro**（机型标识 `B3110`、代号 `swan`、高通 `SM8850P`、Android 16 SDK 36、Linux `6.12.58`、PICO OS `6.3.0`）的实机只读探索整理，记录了固件内建诊断工具、OpenXR 运行时扩展、系统空间服务与 294 个 App Functions。

---

## 1. OpenXR Loader 与运行时架构

通过 `make openxr-probe`（底层脚本 `scripts/spacepro-openxr-probe.sh`）可实时核验真机 OpenXR 加载链：

- **Loader Manifest**（`/vendor/etc/openxr/1/active_runtime.json`）：指向 `libopenxr_forwardloader.so`（Exposed `xrNegotiateLoaderRuntimeInterface`、`xrInitializeLoaderKHR`）。
- **核心系统包版本（实机 Verified）**：
  - `com.pico.xr.openxr_runtime`：`2.2.0`（`/product/priv-app/XRRuntime/XRRuntime.apk`）
  - `com.pico.spatial.runtime`：`6.3.0.0`
  - `com.pico.mrservice`：`1.2.0`
  - `com.pico.xr.runtime.ext`：`0.0.4`

### 运行时扩展能力分布（提取自 `libpxrruntime.so`）

实机提取自 `XRRuntime.apk` 内 `lib/arm64-v8a/libpxrruntime.so` 的命名扩展字符串按职责可分为 6 大类：

| 类别 | 代表扩展字符串（实机提取） | 底层模块 / 能力说明 |
| :--- | :--- | :--- |
| **VST 彩透 / 视觉相机** | `XR_FB_passthrough`, `XR_PICO_passthrough`, `XR_PICO_passthrough_aligned_location`, `XR_PICO_environment_passthrough_preference`, `XR_PICO_arm_seethrough_effect`, `XR_PICO_keyboard_passthrough_state`, `XR_BD_composition_layer_vst_mask`, `XR_PICO_camera_image`, `XR_PICO_light_estimation`, `XR_PICO_mrc_pose` | 支持透视开关、手腕/手臂遮挡效果、键盘透视区域、环境光照估计及 MRC 外设位姿对齐（注：部分旧名如 `XR_EXT_pico_camera_image` 已标记废弃或不支持） |
| **安全边界 / 守护系统** | `XR_PICO_boundary`, `XR_PICO_virtual_boundary`, `XR_PICO_human_awareness_setting_state` | 对接 `libguardian_plugin.so` / `XRGuardianService`（`3.1.0`），获取安全区几何、状态与防碰撞感知设置 |
| **深度检测 / 网格 / 平面** | `XR_META_environment_depth`, `XR_FB_triangle_mesh`, `XR_KHR_composition_layer_depth`, `XR_EXT_spatial_mesh_tracking`, `XR_EXT_spatial_plane_tracking`, `XR_BD_spatial_mesh`, `XR_BD_spatial_plane`, `XR_BD_spatial_scene`, `XR_BD_spatial_sensing`, `XR_PICO_spatial_mesh`, `XR_PICO_spatial_plane`, `XR_PICO_spatial_sensing`, `XR_PICO_spatial_scene_capture` | 配合 `/system_ext/lib64/libDeskewDToF.pxr.so` 与 `DepthApiManager`，提供 dToF 实时环境深度图、三角网格、平面语义识别与房间扫描 |
| **空间锚点 / 物体追踪** | `XR_EXT_spatial_anchor`, `XR_EXT_spatial_entity`, `XR_EXT_spatial_persistence`, `XR_EXT_spatial_object_tracking`, `XR_BD_spatial_anchor*`, `XR_PICO_spatial_anchor*`, `XR_PICO_spatial_image_tracking`, `XR_PICO_dynamic_object_tracking*` | 支持本地持久化空间锚点、共享锚点与 2D/动态物体追踪 |
| **手势 / 眼动 / 面部 / 全身** | `XR_KHR_hand_tracking`, `XR_EXT_hand_tracking`, `XR_EXT_hand_interaction`, `XR_EXT_eye_gaze_interaction`, `XR_META_foveation_eye_tracked`, `XR_PICO_eye_tracking`, `XR_PICO_ipd`, `XR_BD_facial_simulation`, `XR_PICO_body_tracking2` | 裸手骨骼追踪、眼动追踪与瞳距（IPD）读取、注视点渲染（ETFR）、面部表情与腿部/全身追踪 |
| **端侧 AI (SpatialML) 与渲染调优** | `XR_PICO_secure_mixed_reality`, `XR_PICO_readback_tensor`, `XR_PICO_readback_tensor_opengles`, `XR_PICO_readback_tensor_vulkan`, `XR_FB_display_refresh_rate`, `XR_META_recommended_layer_resolution`, `XR_PICO_adaptive_resolution` | 支持 NPU 沙箱混合现实推理图（SecureMR）、GLES/Vulkan 张量回读、72–90 Hz 动态刷新率切换与自适应分辨率 |

> 注：同一 APK 内的 `libpxrplugin.so` 与 `libpxrcompositor.so` 为跨平台/内部桥接组件，字符串表比 `libpxrruntime.so` 更宽泛，开发探测应以 `libpxrruntime.so` 为主并结合运行时 `xrEnumerateInstanceExtensionProperties` 实测为准（参见 [examples/openxr-native/](../examples/openxr-native/)）。

---

## 2. 固件内置 ADB Shell 诊断工具箱

无需 root，直接通过 `adb shell` 或 `spacepro-sshd`（`UID 2000`）可查验的系统内建可执行程序：

| 工具 / 命令 | 所在层级与用途说明 |
| :--- | :--- |
| `SensorTest` | 传感子系统底层测试与校准检查工具 |
| `pxrseethroughservicetest` | VST 彩色透视服务状态与通路自检 |
| `fte_collect` | 追踪 / 传感帧时间戳采集与现场遥测收集 |
| `pvrtracking_inject` | PVR 6DoF 追踪数据注入调试工具 |
| `pxreyetrackingservice_test` | 眼动追踪服务接口与数据流测试 |
| `ipdclient_test` | 瞳距（IPD）传感器与电动调节客户端测试 |
| `calib_imu_intr_extr` | IMU 内参 / 外参标定检查工具 |
| `pxraikernelservice_test` | PICO AI Kernel 服务与算子链路检测 |
| `pxrcontrollerservice_tools` | 手柄服务状态、配对与传感器诊断 |
| `pxrhmddcscore` | 头显端状态核查工具 |
| `AudioTool` | 音频路由、阵列麦克风与空间音频诊断 |
| `gtestSwan` | `swan`（Space Pro）硬件平台内建自测套件 |

---

## 3. PICO OS 6 核心系统服务与 App Functions 生态

### 系统核心包与运行态服务
- **`SpatialRuntimeService` (`6.3.0.0`)** & **`SpatialComputerControlService`**：负责 PICO Spatial Engine 统一合成渲染、Shared Space 多窗体调度与 Full Space 独占切换。
- **`SSMR_Backend`**：端侧混合现实安全推理引擎后端（SpatialML / SecureMR）。
- **`SpaceWebAppRuntime` (`WebRouterActivity`)**：Chromium M138 空间网页运行时，通过 Intent 挂载独立 WebSpatial 立体/平面窗体。
- **`PicoMirrorCast` (`11.0.0`)**：内置网页投屏与多设备镜像服务（提供局域网 WebRTC 预览，无头显硬件磨损，帧率受系统合成器节拍驱动）。
- **`XRGuardianService` (`3.1.0`)** & **`DeveloperHubService` (`2.3`)**：空间边界管理与开发者工具连接通道。

### App Functions 能力目录（实机统计：14 个系统/预装包共 **294** 个能力）
PICO OS 6 为语音/Agent 自动化与 `pico-cli app-function` 开放了细粒度的结构化 **App Functions** 接口（实机索引统计跨 **14 个应用包共 294 个函数**），覆盖：
- 系统设置与控制（屏幕休眠超时 `screen-timeout`、亮度/音量/IPD、视角回正 `view recenter`、剪贴板等）
- 智能助手服务（`com.pico.assistant` 占 104 项）
- PICO 浏览器操作与多窗体调度（`com.picoxr.browser` 占 77 项）
- 相机/截图、桌面容器、媒体控制与其他预装系统组件。

可通过 `@picoxr/pico-cli` 直接查看真机可用函数并调用：

```bash
pico-cli app-function list --device <serial> --format json
pico-cli app-function system status --device <serial> --format json
```
