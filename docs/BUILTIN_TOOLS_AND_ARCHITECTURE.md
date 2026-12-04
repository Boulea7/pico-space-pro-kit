# PICO Space Pro 内置工具、OpenXR 运行时与 Spatial OS Architecture 架构说明

> 本文基于对 **PICO Space Pro**（机型标识 `B3110`、代号 `swan`、高通 `SM8850P`、Android 16 SDK 36、Linux `6.12.58`、PICO OS `6.3.0`）的实机只读探索整理，所有命令参数、权限级别、显示模式、OpenXR 扩展计数与 AVF 边界均经真机实测核验。

---

## 1. 显示子系统、刷新率档位与 HDR / Layer Stack（实测）

通过 `make probe`（`scripts/spacepro-probe.sh`）读取 `dumpsys display` 与 `dumpsys SurfaceFlinger`，头显主屏（`DisplayDeviceInfo{"内置屏幕"}`，`local:4630947051469190803`）实测导出三组原生显示模式：

| 模式组 (`group`) | 合成逻辑分辨率 | 刷新率档位 (`vsyncRate`) | DPI (`x × y`) | 备注 |
| :--- | :--- | :--- | :--- | :--- |
| `group=0` (`modeId=1` / `hwcId=0`) | **`7104 × 3840`** | `72.00 Hz`（默认开机基准模式） | `1961.32 × 2120.35` | 对应双目 `2 × 3552 = 7104`、高 `3840` 的物理面板全像素直出尺度 |
| `group=1` (`hwcId=1..19`) | **`8320 × 2176`** | `72.00 – 90.00 Hz`（`1 Hz` 步进共 19 档） | `2297.04 × 1201.53` | 双目并排空间合成档位 |
| `group=20` (`hwcId=20..38`) | **`4160 × 2176`** | `72.00 – 90.00 Hz`（`1 Hz` 步进共 19 档） | `1148.52 × 1201.53` | Launcher / Shared Space 当前默认激活模式（实测 `hwcId=20`、`90.00 Hz`、`physicalPixelDisplaySizeRatio=0.5`） |

- **广色域与 HDR 能力**：
  - `Device supports wide color: 1`；`supportedColorModes: [0, 9]`（`ColorMode::NATIVE` 与 `DISPLAY_P3`）；
  - `hdrCapabilities`: `mSupportedHdrTypes=[1, 2, 3]`（Android `Display.HdrCapabilities` 对应 Dolby Vision = `1`、HDR10 = `2`、HLG = `3`），`mMaxLuminance=500.0`，`mMaxAverageLuminance=500.0`，`hdrSdrRatio=2.0`。
- **Layer Stack 与虚拟显示**：
  - 主物理屏运行于 `layerStack 0`；
  - 系统原生投屏（`com.pvr.picocast`）会挂载 `ScreenCastThread-display`（虚拟显示 `3840 × 2160 @ 60.00 Hz`、`480 dpi`、`FLAG_PRIVATE | FLAG_PRESENTATION`）；
  - **PICO Connect**（`com.picovr.picostreamassistant/.ui.activity.RemoteDisplayActivity`）在桌面串流时表现为多图层独立 Surface 合成，且系统底层相机 HAL 同时暴露 `DP_IN0` / `DP_IN1`（详见第 3 节 `SensorTest getcaminfo`）。

---

## 2. OpenXR Loader、运行时扩展（170 项）与 XR 权限模型

通过 `make openxr-probe`（`scripts/spacepro-openxr-probe.sh`）实时核验真机 OpenXR 加载链：

- **Loader Manifest**（`/vendor/etc/openxr/1/active_runtime.json`）：指向 `libopenxr_forwardloader.so`（暴露 `xrNegotiateLoaderRuntimeInterface`、`xrInitializeLoaderKHR`）。
- **核心系统包版本（实机核验）**：
  - `com.pico.xr.openxr_runtime`：`2.2.0`（`/product/priv-app/XRRuntime/XRRuntime.apk`）
  - `com.pico.spatial.runtime`：`6.3.0.0-rls.2026112601`（位于 APEX `/apex/com.pico.spatial.runtime_service/priv-app/SpatialRuntimeService`）
  - `com.pico.mrservice`：`1.2.0`（`/product/priv-app/MRService`）
  - `com.pico.xr.runtime.ext`：`0.0.4`（`/system/priv-app/XRRuntimeExtService`）
  - `com.pico.guardian`：`3.1.0`（`/system/priv-app/XRGuardianService`）

### 运行时扩展能力分布（实机提取 `libpxrruntime.so` 共 **170** 项）

实机提取自 `XRRuntime.apk` 内 `lib/arm64-v8a/libpxrruntime.so` 的命名扩展字符串按职责可分为 6 大类（同包内 `libpxrplugin.so` 含 `82` 项、`libpxrcompositor.so` 含 `217` 项，开发探测应以 `libpxrruntime.so` 与运行时 `xrEnumerateInstanceExtensionProperties` 返回为准，参见 [`examples/openxr-native/`](../examples/openxr-native/)）：

| 类别 | 代表扩展字符串（实机提取） | 底层库 / 服务与权限要求 |
| :--- | :--- | :--- |
| **VST 彩透 / 视觉相机** | `XR_FB_passthrough`, `XR_PICO_passthrough`, `XR_PICO_passthrough_aligned_location`, `XR_PICO_environment_passthrough_preference`, `XR_PICO_arm_seethrough_effect`, `XR_PICO_keyboard_passthrough_state`, `XR_PICO_pico_keyboard_passthrough_state`, `XR_BD_composition_layer_vst_mask`, `XR_BD_passthrough_view_alignment`, `XR_PICO_camera_image`, `XR_PICO_light_estimation`, `XR_PICO_mrc_pose` | `pxrseethroughservice` + `com.pico.mrservice`；注：`XR_ANDROID_passthrough_camera_state` 不在 `libpxrruntime.so` 导出列表中；`com.pico.mrservice.CONTROL_VST` 为 `signature` 系统权限 |
| **安全边界 / Guardian** | `XR_PICO_boundary`, `XR_PICO_virtual_boundary`, `XR_PICO_human_awareness_setting_state`, `XR_BD_view_state_stage_pose` | 对接 `/system_ext/lib64/libsafetyareadetect.pxr.so`、`/system_ext/lib64/libguardian_mesh_provider.so` 与 `XRGuardianService`（`3.1.0`），需用户授予 `com.picovr.permission.SPATIAL_DATA`（`dangerous`） |
| **dToF 深度 / 网格 / 平面** | `XR_META_environment_depth`, `XR_FB_triangle_mesh`, `XR_KHR_composition_layer_depth`, `XR_EXT_spatial_mesh_tracking`, `XR_EXT_spatial_plane_tracking`, `XR_EXT_spatial_plane_semantic_label2`, `XR_BD_spatial_mesh`, `XR_BD_spatial_plane`, `XR_BD_spatial_scene`, `XR_BD_spatial_sensing`, `XR_PICO_spatial_mesh`, `XR_PICO_spatial_plane`, `XR_PICO_spatial_sensing`, `XR_PICO_spatial_scene_capture`, `XR_PICO_auto_scene_capture` | 配合 `/system_ext/lib64/libDeskewDToF.pxr.so` 与 Sony `IMX611` dToF 传感器提供环境深度与语义重建；注：当前未使用 `XR_ANDROID_scene_meshing` |
| **空间锚点 / 物体追踪** | `XR_EXT_spatial_anchor`, `XR_EXT_spatial_entity`, `XR_EXT_spatial_entity_archetypes`, `XR_EXT_spatial_persistence`, `XR_EXT_spatial_persistence_operations`, `XR_EXT_spatial_object_tracking`, `XR_BD_spatial_anchor*`, `XR_PICO_spatial_anchor*`, `XR_PICO_spatial_image_tracking`, `XR_PICO_spatial_room_tracking`, `XR_PICO_dynamic_object_tracking*` | 锚点本地持久化与共享、2D 图像追踪及键盘/鼠标动态物体追踪（需 `SPATIAL_DATA`） |
| **手势 / 眼动 / 面部 / 全身** | `XR_KHR_hand_tracking`, `XR_EXT_hand_tracking`, `XR_EXT_hand_interaction`, `XR_EXT_eye_gaze_interaction`, `XR_META_foveation_eye_tracked`, `XR_PICO_eye_tracking`, `XR_PICO_eye_tracker`, `XR_PICO_ipd`, `XR_PICO_view_ipd`, `XR_BD_facial_simulation`, `XR_EXT_body_tracking`, `XR_BD_body_tracking`, `XR_PICO_body_tracking2`, `XR_ANDROID_mouse_interaction` | 对应 `dangerous` 运行时权限：`HAND_TRACKING`、`EYE_TRACKING`、`FACE_TRACKING`、`com.pico.xrpermission.ETFR`；注意采用 `XR_BD_facial_simulation` 而非 `XR_FB_face_tracking2` |
| **端侧 AI (SpatialML) 与渲染调优** | `XR_PICO_secure_mixed_reality`, `XR_PICO_readback_tensor`, `XR_PICO_readback_tensor_opengles`, `XR_PICO_readback_tensor_vulkan`, `XR_FB_display_refresh_rate`, `XR_FB_space_warp`, `XR_PICO_adaptive_resolution`, `XR_FB_foveation_vulkan` | NPU 沙箱推理（SecureMR）、GLES/Vulkan 张量回读、`72–90 Hz` 刷新率切换与空间扭曲插帧 |

### Android 16 真机权限级别实测矩阵（`dumpsys package android` / `pm list permissions`）

| 权限名 | 声明包 | `protectionLevel` | 用途 |
| :--- | :--- | :--- | :--- |
| `org.khronos.openxr.permission.OPENXR` / `OPENXR_SYSTEM` | `com.pico.xr.openxr_runtime` | `normal` | 声明应用可访问系统 OpenXR 运行时 |
| `com.picovr.permission.SPATIAL_DATA` | `android` | **`dangerous`** | 空间网格、平面、锚点、dToF 深度与安全边界访问（SensePack） |
| `com.picovr.permission.HAND_TRACKING` | `android` | **`dangerous`** | 26 关节裸手骨骼追踪 |
| `com.picovr.permission.EYE_TRACKING` | `android` | **`dangerous`** | 眼动追踪数据（EyeTrackingProvider / `XR_PICO_eye_tracking`） |
| `com.pico.xrpermission.ETFR` | `android` | **`dangerous`** | 眼动注视点渲染（`XR_META_foveation_eye_tracked`） |
| `com.picovr.permission.FACE_TRACKING` | `android` | **`dangerous`** | 面部表情追踪（`XR_BD_facial_simulation`） |
| `com.picovr.permission.POWER_SET_VIDEO_REFRESH_RATE` / `POWER_SCENE_CHANGE` | `android` | `normal` | 功耗场景与刷新率切换策略 |
| `com.pico.mrservice.CONTROL_VST` | `com.pico.mrservice` | `signature` | 仅系统签名应用可直接控制 VST 底层开关 |
| `pvr.permission.ACCESS_SCENE` / `READ_SCENE_THUMBS` | `com.picoxr.systemenv` | `signature\|privileged` | 系统级环境场景数据 |
| `com.pico.spatial.permission.APP_FORM_PROXY` | `com.pico.spatial.runtime` | `signature\|privileged` | 系统窗体形态代理 |

---

## 3. 固件内置 ADB Shell 诊断工具箱（非破坏性参数与实测输出）

无需 root，直接通过 `adb shell` 或 `spacepro-sshd`（`UID 2000`）可查验的系统内建可执行程序（实机均已验证帮助文本、权限门禁与只读输出）：

### 3.1 只读可用与安全测试工具

| 工具与路径 | 非破坏性查询参数 | 实测输出格式与注意事项 |
| :--- | :--- | :--- |
| **`SensorTest`**<br>`/system_ext/bin/SensorTest` | `help`<br>`getcaminfo`<br>`headimu <sec>` | • `getcaminfo`：遍历全部 12 相机 + 1 dToF + DP_IN 通路，输出 `info: <moduleId>, <fmt>, <w>, <h>, <rot>, <sensor>, ...` 并以 `RET: 0` 汇总。<br>• `headimu 1`：采集 1 秒头部 IMU，验证高频采样通路 (`testHeadImu success`)。<br>• **避坑**：`camsetpara`、`camsetgain`、`camled`、`camEGF` 会修改传感器状态，只读巡检仅用 `help` / `getcaminfo` / `headimu 1`。 |
| **`ipdclient_test`**<br>`/system_ext/bin/ipdclient_test` | `-h`<br>`getcalidata` | • `getcalidata` 输出出厂标定状态（`Device is calibrated!`）及 18 组 `ADC <-> POSITION` 映射表（实测范围 `1018 -> 5689` 至 `7412 -> 7373`，对应 `~56.89–73.73 mm` 瞳距曲线）。<br>• **副作用提示**：`getcalidata` 会在设备端额外写出 `/sdcard/ipdcalidata.txt`；严禁随意执行 `setmotorcalimode`、`setipdtestmode`、`setmotorstep` 或 `setfanduty`。 |
| **`pvrtracking_inject`**<br>`/system_ext/bin/pvrtracking_inject` | `--help`<br>`status`<br>`get-hmd`<br>`get-controller` | • `status`：`tracking_injection_enabled=0 property=persist.pxr.tracking_inject.enable`。<br>• `get-hmd`：`GetHeadTrackingData ret=0, predictTime=..., pose timestamp ..., rw ..., rx ..., ry ..., rz ..., x ..., y ..., z ..., confidence ..., type ..., error ...`。<br>• **避坑**：`enable` / `inject-hmd` / `inject-controller` 会接管位姿输入，只读检查仅限 `status` / `get-hmd` / `get-controller`。 |
| **`gtestSwan`**<br>`/system_ext/bin/gtestSwan` | `--gtest_list_tests`<br>`--gtest_filter=CoproTransferService.PrintSize` | • `--gtest_list_tests` 安全列出全部套件：`CoproTransferService.{PrintSize, HeadTracking, HandTracking, ControllerTracking, SwiftTracking, KeyboardTracking}`、`EyeTracking.ALL`、`HeadTracking.{ThreeDof, SetParam}`、`ControllerTracking.ControllerStatus`。<br>• `CoproTransferService.PrintSize` 实测输出协处理器通信结构体大小：`sizeof(algo_result_t) = 368`、`sizeof(controller_tracking_data_t) = 736`、`sizeof(HandStateForAlg) = 4904`。<br>• **避坑**：若某项测试失败（如手柄未唤醒时运行 `ControllerTracking.ControllerStatus`），析构阶段可能触发 `Segmentation fault (core dumped)`，请仅精确过滤 `CoproTransferService.PrintSize`。 |
| **`AudioTool`**<br>`/system/bin/AudioTool` | `--help`<br>`getParam "<key>"` | • 支持 `play` / `record` / `getParam` / `setParam`。<br>• `getParam "key..."` 仅做只读查询（输入未知键如 `all` 返回空 `paramValue:`）；音频路由与静音状态核查更推荐 `dumpsys audio`（确认 `STREAM_MUSIC` 保持 `Muted: false`）。<br>• **避坑**：切勿在未确认参数语义时执行 `setParam`。 |
| **`fte_collect`**<br>`/system/bin/fte_collect` | `-h`<br>`--get_device_info` | • `--get_device_info` 输出包含日期、`device`、`rom`、`station` 的一行 JSON（注意含本机设备序列号字段，公开日志时务必脱敏）。<br>• **避坑**：`-g combi` 等状态命令会尝试连接 `127.0.0.1:28529`（`machine_data_collection` 守护进程）；若未以 `-r` 启动后端，`-g` 会无限打印 `Connection refused` 重试循环。 |
| **`pxreyetrackingservice_test`**<br>`/system_ext/bin/pxreyetrackingservice_test` | `-h` | • 支持 `-d <sec>`（默认 10s）、`-t <tracking mode>` 与 `-u hook_ft_calibration -v <expression>`；只读探索请仅加 `-h`。 |
| **`pxraikernelservice_test`**<br>`/system_ext/bin/pxraikernelservice_test` | `-h` | • 用于测试端侧音频/快捷指令 AI Kernel（type `1` = VAD，type `2` = `shortcut_command_recognition`，type `3` = `keyword_spotting`），支持 `-Q` 仅查询模式；只读请加 `-h`。 |

### 3.2 `SensorTest getcaminfo` 实测揭示的 12 相机 + 1 dToF + DP_IN 拓扑

`SensorTest getcaminfo` 直接映射了 PICO Luna 协处理器宣称的「12 相机 + 1 dToF」物理硬件型号与虚拟数据流：

| 逻辑 Key | `moduleId` | 物理传感器型号（实测） | 典型分辨率 / 格式 | 角色说明 |
| :--- | :--- | :--- | :--- | :--- |
| `SIXDOF_TL` / `TR` / `BL` / `BR` | `1`, `2`, `4`, `8`（组合 `15`） | OmniVision **`OG0VE1B`** | `640 × 480`（及 `320×240`、`160×120`、`80×60`） | 四角全局快门 6DoF SLAM / 手势追踪相机 |
| `SIXDOF_ML` / `MR` | `2048`, `4096`（与上述组合 `6159`） | OmniVision **`OG01A1B`** | `1280 × 1024`（及 `640×512` 等） | 侧向高分辨率辅助视觉/环境感知相机 |
| `ET_TL` / `TR` / `BL` / `BR` | `32768`, `65536`, `131072`, `262144`（组合 `491520`） | OmniVision **`OV02C1B`** | `640 × 480` / `672 × 600` | 左右眼 4 路眼动红外追踪相机 |
| `RGB_LEFT` / `RGB_RIGHT`（及 `ET_LEFT`/`RIGHT`、`VIRTUAL_*_RGB_{SD,FHD,UHD}`） | `16`, `32`, `48` 及虚流 `2^24..2^29` | 双目彩色 VST 通路 | `2720 × 3056` / `8192 × 6144` / `3416 × 1920` (FHD) / `5440 × 3056` (UHD) (`rot=90/270`) | 主彩色透视相机与虚流分发（`sensorproviderservice` 实测由 `pxrseethroughservice`、`SpatialRuntime`、`XRRuntimeExt` 订阅） |
| `TOF1` | `256` | Sony **`IMX611`** | `672 × 1200` / `672 × 600` | dToF 激光深度传感器（配合 `libDeskewDToF.pxr.so`） |
| `DP_IN0` / `DP_IN1` | `2097152`, `4194304` | DisplayPort 输入虚流 | `2880×1080`, `3840×1440`, `5760×2160`, `11520×2160` (`rot=270`) | 外部 DP/HDMI 扩展坞与有线视频接入通路（由 `com.picovr.picostreamassistant` 订阅） |

### 3.3 高风险或零售版受限二进制（务必注意边界）

- **`pxrseethroughservicetest`**（`/system_ext/bin/pxrseethroughservicetest`）：CLI 用法为 `set_algos_status <algoIndex> <algoStatus> [value] [prepare]`（内部调用 `libseethroughclient.pxr.so`）。**注意：无参数直接执行会因缺少 `argc` 校验直接触发 `Segmentation fault (core dumped)`！**
- **`calib_imu_intr_extr`**（`/system_ext/bin/calib_imu_intr_extr`）：基于 Ceres Solver + `libyaml-cpp2.so` 的离线双 IMU 内外参标定计算程序，内置默认路径 `/home/pico/data/double_imu/test_code/*.yaml|csv`，并非在线设备查询工具。
- **`ro.debuggable` 门禁工具**：`pxrconfigservicetest`（`-n <key>` / `-j <key>,<val>`）、`pxrcontrollerservice_tools`、`pxrnotificationservice_tools` 在零售 `user` 固件上执行会直接返回 `ro.debuggable is not true, exit.`。
- **`pxrhmddcscore`**（`/system_ext/bin/pxrhmddcscore`）：内部 CDAF（ETAF 眼动自动对焦）温度与 Camera Meta 后台执行体，非面向开发者的交互式 CLI。

---

## 4. Android 16 AVF / `Gunyah` 虚拟化边界与无 Root Linux 方案（实测）

通过 `make probe` 与 `adb shell` 对 PICO Space Pro 的虚拟化能力进行实测验证：

- **内核与 Hypervisor 暴露面**：
  - `ro.boot.hypervisor.version = gunyah`，`ro.boot.hypervisor.protected_vm.supported = true`；
  - 存在 `/dev/gunyah`、` /dev/vhost-vsock`、` /dev/vfio/vfio`（`VFIO-platform is supported`，`Assignable devices: []`），不存在 `/dev/kvm`；
  - `/apex/com.android.virt/bin/vm info` 报告：`Only protected VMs are supported.`、`Available OS list: ["microdroid"]`、`Debug policy: Ok(DebugPolicy { log: false, ramdump: false, adb: false })`；
  - `com.android.virt.multi_tenant`、`remote_attestation`、`upgradable_vm` 均显示 `disabled`。
- **`VmTerminalApp` 状态**：系统内预装了 `com.android.virtualization.terminal`（`versionName=16`），但 `pm list packages -d` 确认其在出厂量产 `user` 版中被明确**禁用**。
- **Shell 启动 Protected Microdroid 实测边界（重要警示）**：
  - `adb shell`（`UID 2000`）在权限上可调用 `/apex/com.android.virt/bin/vm run-microdroid --protected` 并拉起 `CID 2048` 的 `EmptyPayloadApp`（日志可达 `payload started` -> `payload is ready`）；
  - **但实机验证表明**：在零售版 `sv6.3.0_202611281415_swan_b19009_user` 上拉起受保护 Microdroid pVM 约数秒后，设备会触发看门狗复位并重启（`ro.boot.bootreason=autoboot,charger`）。
  - **工程结论**：在未解锁的量产固件上，请勿尝试通过 `vm run-microdroid` 常驻运行 Linux 容器；稳定的无 root Linux 工具链应统一采用运行于可执行 `f2fs` 分区 `/data/local/tmp` 的纯静态 Go 二进制方案（[`spacepro-sshd`](../cmd/spacepro-sshd/main.go) + [`tailcat`](../scripts/bootstrap-tailcat.sh)）。该看门狗复位负例的现象、重启后取证命令与恢复口径已归入缺陷库主表 [`PITFALLS_AND_HARDWARE_BUGS.md` §3.7](PITFALLS_AND_HARDWARE_BUGS.md#pit-microdroid-watchdog)。

---

## 5. PICO OS 6 核心系统服务与 294 项 App Functions 生态

### 系统核心包与运行态服务（`service list` / `ps` 实测）
- **`SpatialRuntimeService` (`6.3.0.0-rls.2026112601`)** & **`com.spatial.system.computercontrol`**：APEX 封装的 PICO Spatial Engine 统一合成、Shared Space 多窗体调度与 Full Space 独占切换。
- **`pxrseethroughservice`** / **`pxreyetrackingservice`** / **`pvrtracking`** / **`sensorproviderservice`** / **`pxrmrsystemservice`**：独立守护进程，分别通过 Binder (`pvrtracking`, `pxreyetrackingservice`, `pxrcaptureservice`, `pxraikernelservice`, `xrtruntime`, `spatial_container`, `screen_capture_service`) 向运行时和系统应用供数。
- **`XRGuardianService` (`com.pico.guardian`, `3.1.0`)**：空间安全边界与防碰撞感知。
- **`SpaceWebAppRuntime` (`com.picoxr.webapp.runtime`)**：Chromium M138 空间网页运行时，承载 WebSpatial 多窗体立体应用。
- **`PicoMirrorCast` (`com.pvr.picocast` / `com.picoxr.mirrorcast`)**：系统原生网页投屏（建立 `ScreenCastThread-display` 虚拟屏，无头显端额外几何磨损）。
- **`DeveloperHubService` (`com.pico.developerhubservice`)**：PICO Developer Center 与 `pico-cli` 设备连接通道。

### App Functions 能力目录（实机全量索引：14 包共 294 项）

通过 `pico-cli app-function list --format json` 实机导出并按安全级别梳理后的完整 294 项函数清单、参数及自动化护栏已独立整理至：

👉 **[`docs/APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md)**（涵盖 `com.pico.assistant` 104 项、`com.picoxr.browser` 77 项、`com.picovr.store` 31 项、`com.ss.android.picotv` 18 项、`com.picoxr.files` 17 项等全部 14 个系统包）。
