# PICO Space Pro 空间手柄（6DoF）与体感追踪器（含腰部版）开发与人体工学指南

> 核验截止时间：**2026-12-03**。  
> 本文档面向 **PICO Space Pro（`B3110` / PICO OS 6.3.x）** 的 6DoF 空间手柄（PICO Space Controller / XR Controllers）与 **PICO 体感追踪器（PICO Motion Tracker 脚踝双装 + 腰部版 Waist Version）**，系统整理硬件规格、OpenXR 扩展与 Action Bindings、三大开发栈（Kotlin Spatial Compose / Unity OpenXR / WebSpatial）接入代码、HyperSense 宽频触觉调校、校准与抗漂移工程实践、多模态输入降级人体工学，以及**硬件到货首日只读验收清单**。

> **证据边界说明**：
> - **官方公开规格与 SDK 文档**：涵盖 PICO Space Pro 发布信息、PICO 6DoF 触感手柄生态规格、PICO Motion Tracker（含腰部版）硬件与 24 关节点文档、PICO Spatial SDK `6.3.4` 与 Unity SDK `6.3.2` API；
> - **真机 `B3110` 已实测核验项**：`libpxrruntime.so` 170 项 OpenXR 扩展中的身体/手势/眼动/鼠标扩展集、`SensorTest getcaminfo` 6DoF 视觉相机拓扑（4× `OG0VE1B` + 2× `OG01A1B`）、`pvrtracking_inject` 与 `gtestSwan` 系统自检接口（详见 [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)）；
> - **待实机外设到货复测项**：在文末第七节单独列出（包括国行首发版 Space Controller 具体配重/供电细节、与 PICO 4 Ultra 手柄跨代配对兼容性、以及 Space Pro 上 3 点体感追踪器 5 秒校准实测延迟）。

---

## 一、硬件规格与生态定位总览

### 1. PICO 6DoF 空间手柄（Space Controller / XR Controllers）

PICO Space Pro 在交互范式上默认以 **眼动追踪 + 裸手捏合（InteractionKit 多模态融合）** 为空间生产力主入口；当进入精密 3D 操纵、高频射线编辑、原生 VR/MR 游戏或 PCVR 串流时，系统无缝衔接 **双 6DoF 空间手柄**：

| 维度 | 公开规格与生态基线（截至 2026-12-03） | 工程开发注意点 |
| :--- | :--- | :--- |
| **配售策略** | 国行首发提供不同套装组合：标准单机主打眼手自然交互，一对 6DoF 空间手柄官方单独定价 **¥699**（部分首发活动/套装随箱附赠或包含）。 | **绝对不可假设所有 Space Pro 用户开机都握着手柄**；应用必须无手柄可启动、可完整交互，手柄接入后自动增强精度与触觉。 |
| **形态与追踪** | 无灯环（Ring-Free）人体工学紧凑设计；融合手柄红外光学阵列（典型 20 颗红外 LED）+ 高精度 IMU，与头显 `PICO Luna` 协处理器及 6 颗 6DoF 视觉相机（4× `OG0VE1B` + 2× `OG01A1B`）协同实现低时延 6DoF 定位（Centaur 多模态追踪算法）。 | 无灯环设计显著降低双手近距操作碰撞概率，但在贴胸或完全遮挡时依赖 IMU 预测；UI 交互热区保持宽松容差。 |
| **物理按键布局** | 左右各含：1× 摇杆（Thumbstick，支持按压与电容触摸）、1× 模拟扳机（Trigger，支持触摸）、1× 模拟侧握键（Grip / Squeeze）、功能键（左手 **X / Y** + Menu、右手 **A / B** + Capture/System）及 Home 键。 | **关键系统行为**：在 PICO OS 6 中，即便进入 Full Space，**Y 键（左）与 B 键（右）默认映射为系统 `Back` 返回事件**；如需重映射为应用内功能，须在宿主 Activity 通过 Android `OnBackInvokedCallback` 显式拦截。 |
| **触觉马达** | **HyperSense 宽频线性谐振马达（Broadband LRA）**，频响范围 **`50 – 500 Hz`**，支持单脉冲（频率/振幅/时长）与 PCM / `.phf` 音频流缓冲触觉。 | 严禁对随意射线悬停施加持续震动（详见第四节防疲劳规范）。 |
| **连接与供电** | 蓝牙无线配对头显；PICO 标准无环 6DoF 手柄生态典型采用单柄 2× 1.5V AA 电池（待实机开箱复核 Space Pro 专属批次电池与重量细节）。 | 需优雅处理手柄休眠断连与拿起瞬时重连，避免界面焦点丢失。 |

> 若需接入 **PS5 DualSense / Xbox / Switch Pro** 等传统游戏手柄或 USB-C UVC 采集卡，请参见 [`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md)（已核验内核 `CONFIG_HID_PLAYSTATION=y`、`CONFIG_PLAYSTATION_FF=y` 与原生 keylayout 映射）。

---

### 2. PICO 体感追踪器（脚踝双装 + 腰部版 / PICO Motion Tracker & Waist Version）

| 规格维度 | 官方参数（脚踝双装 + 2025.04 发布的腰部版 Waist Version） |
| :--- | :--- |
| **主机尺寸与重量** | 直径 **`38.5 mm` × 厚 `15.2 mm`**；单颗追踪器主体（含底座）重约 **`27 g`**（腰部绑带套装整重随缓冲垫款式约 `39 g – 118 g`） |
| **传感器融合** | **9 轴 IMU**（加速度计 + 陀螺仪 + 地磁计）+ **12 颗主动式红外 LED**；结合 AI 全身骨骼估计算法（视场内红外光学实时归零消除漂移，遮挡时高频 IMU 接管） |
| **无线链路与采样** | **2.4 GHz 私有低延迟协议**，**`200 Hz`** 动作数据回传 |
| **端到端精度与时延** | 全身追踪模式端到端时延约 **`20 ms`**；平均位置偏差 **`< 5 cm`**，角度偏差低至 **`~6°`**（静态光学条件下约 `0.9°`），迈步/抬脚识别准确率 **`> 98%–99%`** |
| **供电与续航** | 额定 **`220 mAh`** 锂电池，**USB Type-C** 充电；连续活跃使用 **`25 小时+`**，摘下头显支持自动休眠 |
| **三种工作模式** | 1. **半身追踪（14 关节，Index 0–13）** + 踏步事件；<br>2. **全身追踪（24 关节，Index 0–23）**：双脚踝即可基础全身；叠加 **腰部版（3 点追踪）** 后显著提升弯腰、扭胯、盘腿、坐姿与躺姿稳定性；<br>3. **独立物体追踪模式（Object Tracking）**：支持单独将 1–3 颗追踪器固定在物理道具、球拍、相机或工作台面上读取独立 6DoF 位姿 |
| **生态与串流兼容** | 原生支持 PICO 一体机 / Space Pro（PICO OS `5.13.0+` / PICO OS 6），并可通过 **PICO Connect** 将全身追踪数据透传至 SteamVR（如 VRChat 等 PCVR 应用） |

---

## 二、OpenXR 运行时扩展与 Action Bindings 实战参考

### 1. Space Pro (`B3110`) 实机 OpenXR 扩展基线

经真机 `make openxr-probe` 提取 `XRRuntime.apk` 内 `libpxrruntime.so`（共 `170` 项导出扩展），输入与追踪相关的核心扩展分布如下：

| 能力域 | Space Pro 真机已确认扩展字符串 | 备注与权限要求 |
| :--- | :--- | :--- |
| **全身 / 体感追踪** | `XR_EXT_body_tracking`, `XR_BD_body_tracking`, `XR_PICO_body_tracking2` | `XR_BD_body_tracking` 提供 `xrCreateBodyTrackerBD` / `xrLocateBodyJointsBD`；独立物体追踪在 PICO OpenXR 生态对应 `XR_BD_motion_tracker`（硬件配对后通过 `examples/openxr-native/openxr_probe.cpp` 运行时复核实例扩展列表） |
| **裸手追踪与自然交互** | `XR_KHR_hand_tracking`, `XR_EXT_hand_tracking`, `XR_EXT_hand_interaction` | 需 `dangerous` 运行时权限 `com.picovr.permission.HAND_TRACKING`（26 关节） |
| **眼动交互与注视渲染** | `XR_EXT_eye_gaze_interaction`, `XR_PICO_eye_tracking`, `XR_PICO_eye_tracker`, `XR_META_foveation_eye_tracked` | 需 `com.picovr.permission.EYE_TRACKING` / `com.pico.xrpermission.ETFR`；Shared Space 由系统 `InteractionKit` 自动隔离注视隐私 |
| **手柄与外部键鼠** | `XR_BD_controller_interaction` / `XR_BD_ultra_controller_interaction`（OpenXR 1.1 / PICO 控制器 Profile），`XR_ANDROID_mouse_interaction` | 搭配系统标准 `XR_KHR_generic_controller` / `khr/simple_controller` 作为兜底交互配置 |

### 2. OpenXR 手柄 Interaction Profiles 与完整 Action 路径速查表

在原生 OpenXR C++ 或 Unity/Unreal OpenXR 配置中，建议按「**PICO 专用 Profile 优先 → 标准兜底 Profile 兜底**」顺序提交 `xrSuggestInteractionProfileBindings`：

1. **首选 PICO 空间/无环手柄 Profile**：
   - `/interaction_profiles/bytedance/pico_ultra_controller_bd`（需启用 `XR_BD_ultra_controller_interaction`）
   - `/interaction_profiles/bytedance/pico4_controller`（`XR_BD_controller_interaction` / OpenXR 1.1 标准内置）
2. **自然手势交互 Profile**：
   - `/interaction_profiles/ext/hand_interaction_ext`（`XR_EXT_hand_interaction`）
3. **跨头显通用兜底 Profile**：
   - `/interaction_profiles/khr/simple_controller`

#### 左右手标准组件 Subpath 映射表（基路径 `/user/hand/left` 或 `/user/hand/right`）

| 逻辑功能 | Action 类型 | 左手路径 (`/user/hand/left/...`) | 右手路径 (`/user/hand/right/...`) | 备注 |
| :--- | :--- | :--- | :--- | :--- |
| **射线瞄准位姿** | `POSE_INPUT` | `.../input/aim/pose` | `.../input/aim/pose` | UI 指向、远距激光束、`NetSight MR` 锁定射线 |
| **握持空间位姿** | `POSE_INPUT` | `.../input/grip/pose` | `.../input/grip/pose` | 绑定 3D 工具模型与虚拟手柄锚点 |
| **食指扳机模拟值** | `FLOAT_INPUT` | `.../input/trigger/value` | `.../input/trigger/value` | `0.0 – 1.0`；确认选择建议滞回阈值 `>0.75` 按下 / `<0.45` 释放 |
| **食指扳机点击/触摸** | `BOOLEAN_INPUT` | `.../input/trigger/click`<br>`.../input/trigger/touch` | `.../input/trigger/click`<br>`.../input/trigger/touch` | 触摸态适合手指姿态动画，不建议触发功能弹窗 |
| **侧握抓取模拟/点击** | `FLOAT_INPUT` / `BOOLEAN_INPUT` | `.../input/squeeze/value`<br>`.../input/squeeze/click` | `.../input/squeeze/value`<br>`.../input/squeeze/click` | 抓取空间窗口、缩放/拖拽 3D 模型 |
| **摇杆二维轴与按压** | `VECTOR2F_INPUT` / `BOOLEAN_INPUT` | `.../input/thumbstick`<br>`.../input/thumbstick/click`<br>`.../input/thumbstick/touch` | `.../input/thumbstick`<br>`.../input/thumbstick/click`<br>`.../input/thumbstick/touch` | 二维滚动、列表翻页、视距推拉（部分旧运行时直接暴露 `/input/thumbstick` 为 Vec2） |
| **正面动作键（主/副）** | `BOOLEAN_INPUT` | `.../input/x/click` (`touch`)<br>`.../input/y/click` (`touch`) | `.../input/a/click` (`touch`)<br>`.../input/b/click` (`touch`) | **注意**：Y / B 默认触发系统 Back，需应用侧拦截 |
| **菜单 / 系统键** | `BOOLEAN_INPUT` | `.../input/menu/click`<br>`.../input/system/click` | `.../input/system/click` | `system/click` 常由运行时保留给系统叠加层 |
| **宽频触觉输出** | `VIBRATION_OUTPUT` | `.../output/haptic` | `.../output/haptic` | 通过 `xrApplyHapticFeedback` 驱动 `50–500 Hz` 线性马达 |

### 3. Native OpenXR C++ 绑定与触觉最小参考片段

```cpp
// 建议同时绑定 PICO Profile 与通用兜底 Profile，避免在 Emulator 或不同固件批次上失效
auto suggestBindings = [&](const char* profilePath, const std::vector<XrActionSuggestedBinding>& bindings) {
    XrPath profile = XR_NULL_PATH;
    if (XR_SUCCEEDED(xrStringToPath(instance, profilePath, &profile))) {
        XrInteractionProfileSuggestedBinding suggested{XR_TYPE_INTERACTION_PROFILE_SUGGESTED_BINDING};
        suggested.interactionProfile = profile;
        suggested.countSuggestedBindings = static_cast<uint32_t>(bindings.size());
        suggested.suggestedBindings = bindings.data();
        xrSuggestInteractionProfileBindings(instance, &suggested);
    }
};

// 触发一次克制的 18ms、170Hz 确认脉冲（仅在明确锁定/提交时调用）
XrHapticVibration pulse{XR_TYPE_HAPTIC_VIBRATION};
pulse.duration = 18 * 1000 * 1000;  // 18 ms (nanoseconds)
pulse.frequency = 170.0f;           // 50..500 Hz broadband LRA
pulse.amplitude = 0.45f;            // 0.0..1.0

XrHapticActionInfo hapticInfo{XR_TYPE_HAPTIC_ACTION_INFO};
hapticInfo.action = hapticAction;
hapticInfo.subactionPath = rightHandPath;
xrApplyHapticFeedback(session, &hapticInfo, reinterpret_cast<const XrHapticBaseHeader*>(&pulse));
```

---

## 三、三大开发栈接入模式（Kotlin / Unity / WebSpatial）

### 1. Spatial Compose（Kotlin 6.3.4）

- **Shared Space（Planar / Volumetric）**：无需申请任何追踪权限，系统 `InteractionKit` 自动将眼动捏合、裸手射线、6DoF 手柄射线和鼠标映射为标准 Compose 点击/拖拽事件；触觉反馈通过 `rememberSpatialHapticFeedback()` 触发。
- **Full Space（`Stage`，`@RequiredFullSpace`）**：引入 `com.pico.spatial.tracking:tracking`（BOM `com.pico.spatial:bom:6.3.4`），使用 `ControllerTrackingProvider` 读取左右手实时 6DoF 位姿与按键快照：

```kotlin
import com.pico.spatial.tracking.ControllerTrackingProvider
import com.pico.spatial.tracking.ControllerTrackingProvider.ControllerActionListener

val controllerProvider = ControllerTrackingProvider()

// 1. 先检查支持状态，手柄未连接时优雅回退眼动/裸手
val supportState = controllerProvider.supportState

// 2. 在协程中消费实时 6DoF 位姿流（驱动空间射线 / 3D 工具）
lifecycleScope.launch {
    controllerProvider.dataFlow.collectLatest { trackingData ->
        val rightPose = trackingData.right  // null 表示右手柄休眠或未连接
        // 更新射线起点与朝向；若 left/right 均为空，自动切换回头部/眼动射线
    }
}

// 3. 注册轻量按键回调（切勿在回调线程做阻塞 I/O）
controllerProvider.addControllerActionListener(ControllerActionListener { actionData ->
    val trigger = actionData.right?.triggerValue ?: 0f
    if (trigger > 0.75f) {
        // 触发确认或锁定动作
    }
})

// 4. 在 Compose UI 内触发系统规范触觉反馈
val haptic = rememberSpatialHapticFeedback()
Button(onClick = { haptic.controllerHapticFeedback(amplitude = 0.5f) }) {
    Text("Confirm Action")
}
```

> **拦截 Y/B 返回键**：在 Full Space `ComponentActivity` 中注册 Android `onBackInvokedDispatcher.registerOnBackInvokedCallback(...)`，防止用户按 `Y`/`B` 取消面板或退出锁定态时意外关闭整个应用。

---

### 2. Unity（`com.bytedance.pico.xr` 6.3.2 + OpenXR / Spatial Adapter 6.3.0）

#### A. Shared Space vs Full Space 输入分层

- **PICO Spatial 模式（Shared Space）**：使用 XR Interaction Toolkit (`>=2.5.4`) + **`XRSpatialPointerInteractor`**，一套交互逻辑同时承接眼动捏合、手势射线与 6DoF 手柄。
- **PICO XR / Unity OpenXR 模式（Full Space）**：
  1. 在 `Edit > Project Settings > XR Plug-in Management > OpenXR` 中勾选 **PICO Body Tracking** 特性组（并在 `XR Origin` 的 `PXR_Manager` 面板开启 **Body Tracking**）；
  2. 可直接拖入官方 Building Blocks 预制体 **`PICO Body Tracking Debug`** 在场景中可视化全部关节方块以快速验证重定向骨骼。

#### B. `PXR_MotionTracking` 全身追踪与独立物体追踪生命周期（C#）

```csharp
using Unity.XR.PXR;

// 1. 检查硬件支持与追踪器配对/校准状态
bool supported = false;
PXR_MotionTracking.GetBodyTrackingSupported(ref supported);

BodyTrackingStatus status = new BodyTrackingStatus();
PXR_MotionTracking.GetBodyTrackingState(ref isTracking, ref status);

// 若未校准或数量不匹配，拉起系统 5 秒看脚校准界面
// PXR_MotionTracking.StartMotionTrackerCalibApp();

// 2. 启动全身追踪（24 关节；仅需上半身/基础 14 关节时选半身枚举）
BodyTrackingBoneLength boneLength = new BodyTrackingBoneLength();
int ret = PXR_MotionTracking.StartBodyTracking(
    BodyJointSet.BODY_JOINT_SET_BODY_FULL_START, boneLength);

// 3. 在 Update() 逐帧读取关节位姿（或物体模式下调用 GetMotionTrackerLocation）
BodyTrackingGetDataInfo info = new BodyTrackingGetDataInfo();
BodyTrackingData data = new BodyTrackingData();
if (PXR_MotionTracking.GetBodyTrackingData(ref info, ref data) == 0)
{
    // data.roleDatas[0..23] 对应下方 24 关节点索引表
}

// 4. 场景销毁时务必释放追踪会话
PXR_MotionTracking.StopBodyTracking();
```

> **API 弃用提醒**：新版 PICO Unity SDK 已将旧版 `GetMotionTrackerLocations` 替换为 **`GetMotionTrackerLocation`**，并将 `CheckMotionTrackerModeAndNumber` 收敛为 `CheckMotionTrackerNumber` 等新接口；编写新代码时请以 `com.bytedance.pico.xr` `6.3.2` 头文件为准。

#### C. PICO Body Tracking 24 关节点标准索引表（`BodyTrackerRole` / `XR_BD_body_tracking`）

| Index | `BodyTrackerRole`（C#） | 解剖部位 / 说明 | 模式覆盖 |
| :---: | :--- | :--- | :---: |
| **`0`** | `Pelvis` (`XR_BODY_JOINT_PELVIS_BD`) | 骨盆 / 根节点（叠加腰部版追踪器后精度提升最显著） | 半身 / 全身 |
| **`1`** | `LEFT_HIP` (`XR_BODY_JOINT_LEFT_HIP_BD`) | 左髋 | 半身 / 全身 |
| **`2`** | `RIGHT_HIP` | 右髋 | 半身 / 全身 |
| **`3`** | `SPINE1` | 脊柱下段 | 半身 / 全身 |
| **`4`** | `LEFT_KNEE` | 左膝 | 半身 / 全身 |
| **`5`** | `RIGHT_KNEE` | 右膝 | 半身 / 全身 |
| **`6`** | `SPINE2` | 脊柱中段 | 半身 / 全身 |
| **`7`** | `LEFT_ANKLE` | 左踝（脚踝追踪器直接锚定区） | 半身 / 全身 |
| **`8`** | `RIGHT_ANKLE` | 右踝（脚踝追踪器直接锚定区） | 半身 / 全身 |
| **`9`** | `SPINE3` | 脊柱上段 / 胸廓 | 半身 / 全身 |
| **`10`** | `LEFT_FOOT` | 左脚掌（含迈步检测数据） | 半身 / 全身 |
| **`11`** | `RIGHT_FOOT` | 右脚掌（含迈步检测数据） | 半身 / 全身 |
| **`12`** | `NECK` | 颈部 | 半身 / 全身 |
| **`13`** | `LEFT_COLLAR` | 左锁骨 | 半身 / 全身 |
| **`14`** | `RIGHT_COLLAR` | 右锁骨 | 仅全身（24 关节） |
| **`15`** | `HEAD` | 头部（由 HMD 6DoF 直接驱动） | 仅全身（24 关节） |
| **`16`** | `LEFT_SHOULDER` | 左肩 | 仅全身（24 关节） |
| **`17`** | `RIGHT_SHOULDER` | 右肩 | 仅全身（24 关节） |
| **`18`** | `LEFT_ELBOW` | 左肘 | 仅全身（24 关节） |
| **`19`** | `RIGHT_ELBOW` | 右肘 | 仅全身（24 关节） |
| **`20`** | `LEFT_WRIST` | 左腕 | 仅全身（24 关节） |
| **`21`** | `RIGHT_WRIST` | 右腕 | 仅全身（24 关节） |
| **`22`** | `LEFT_HAND` | 左手（由手柄或裸手追踪驱动） | 仅全身（24 关节） |
| **`23`** | `RIGHT_HAND` | 右手（由手柄或裸手追踪驱动） | 仅全身（24 关节） |

---

### 3. WebSpatial React 2.0 与 WebXR（Chromium M138）

- **WebSpatial（Shared Space）**：通过标准 DOM / Pointer 事件统一承接眼手捏合、6DoF 手柄射线与鼠标输入；系统严格保障注视隐私——用户未捏合/扣动扳机前不触发 `:hover` 与 JS 事件，扣动瞬时同步派发 `pointerover/enter/down`。
- **WebXR（Full Space）**：支持标准 `XRInputSource`（控制器按键/摇杆/Gamepad `hapticActuators` 与 `hand-tracking`）；注意截至 PICO OS `6.3.0`，WebXR 眼手 `transient-pointer` 与浏览器级全身追踪计划通过后续 OTA 补齐（详见 [`SPATIAL_DEV_ROUTES.md`](SPATIAL_DEV_ROUTES.md)）。

---

## 四、HyperSense 宽频触觉反馈（50–500 Hz）调校与防疲劳规范

### 1. API 参数与物理特性

- **Unity 单脉冲接口**：
  ```csharp
  // amplitude: 0.0..1.0 | duration: 0..65535 ms | frequency: 50..500 Hz (默认 150 Hz)
  PXR_Input.SendHapticImpulse(PXR_Input.VibrateType.RightController, 0.45f, 18, 170);

  // 立即中断当前震动：振幅与时长同时传 0
  PXR_Input.SendHapticImpulse(PXR_Input.VibrateType.RightController, 0f, 0, 150);
  ```
- **Unity 流式/波形缓冲接口**：`PXR_Input.SendHapticBuffer` / `UpdateHapticBuffer` 支持加载 `.phf`（PICO Haptic File）或 PCM 音频字节数组，用于节奏游戏、机械旋钮棘轮与自定义纹理。
- **OpenXR / Kotlin**：分别使用 `xrApplyHapticFeedback`（路径 `/user/hand/{left,right}/output/haptic`）与 `rememberSpatialHapticFeedback()`。

### 2. 频段手感推荐表

| 频率区间 | 主观触感特征 | 推荐空间交互场景 | 建议脉宽与振幅 |
| :---: | :--- | :--- | :--- |
| **`50 – 100 Hz`** | 沉重、厚实、弹性缓冲感 | 物理大物体吸附、软体碰撞、高危操作长按倒计时心跳 | `30 – 80 ms`，振幅 `0.4 – 0.7` |
| **`150 – 180 Hz`** | 清脆、利落、微机械确认感 | UI 主按钮确认、`NetSight MR` 目标锁定、锚点钉住 | `12 – 25 ms`，振幅 `0.3 – 0.5` |
| **`260 – 350 Hz`** | 紧致、刚性、高解析度轻敲 | 滑块刻度棘轮（Detent）、窗口边缘磁吸对齐、轻量通知 | `8 – 15 ms`，振幅 `0.2 – 0.35` |

### 3. 空间触觉与音频四条红线

1. **零悬停震动（Zero Hover Buzz）**：绝不在射线扫过按钮或卡片时触发震动或音效；高频微震动在 10 分钟内即可导致手部麻木与焦虑。
2. **仅在状态跃迁提交时触发**：只在「锁定成功 / 执行提交 / 磁吸落位 / 拒绝错误」等离散事件上给出单次短脉冲。
3. **全局静音/弱震开关**：在设置面板提供显式 Haptics 开关，尊重系统低电量与无障碍设置。
4. **不抢占头显音频焦点**：触觉波形回放严禁改动系统 `STREAM_MUSIC` 静音或路由状态。

---

## 五、体感追踪器校准、佩戴方式与抗漂移工程实践

### 1. 5 秒极速校准流程（Single-Glance Calibration）

1. 在系统「PICO 体感追踪器」App（或应用内调用 `PXR_MotionTracking.StartMotionTrackerCalibApp()`）确认追踪器已通过 2.4 GHz 配对且电量充足；
2. 用户站立于 Guardian 安全边界内，身体自然直立，**低头看一眼脚踝与腰部追踪器**，让头显 6DoF 视觉相机捕获每颗追踪器上的 12 颗主动式红外 LED；
3. 点击校准，约 **5 秒** 即可建立绝对 6DoF 初始基准；应用内应将用户身高或 `BodyTrackingBoneLength` 参数传入 `StartBodyTracking()` 以避免虚拟脚掌悬空或穿地。

### 2. 腰部追踪器正反佩戴策略

| 佩戴朝向 | 适用场景 | 光学视野与人体工学权衡 |
| :--- | :--- | :--- |
| **前向佩戴（腹部正中）** | 办公、坐姿会议、半躺观影、桌面 MR 交互 | 下俯视觉相机（`SIXDOF_BL` / `BR`）最易持续看到红外 LED，坐姿/躺姿不会压到机身，漂移归零最快。 |
| **后向佩戴（后腰正中）** | 舞蹈、健身、大幅度弯腰与挥臂游戏 | 避免双手在胸前大幅交叉时遮挡前腹 LED，同时防止俯身运动时顶到腹部。 |

### 3. 长时间使用的漂移治理清单

- **桌面遮挡恢复**：用户久坐于实木/金属桌后超过 10 分钟时，脚踝追踪器可能长期处于光学盲区而累积微弱 IMU 偏航漂移；**切勿要求重启应用**，应在应用快捷栏提供一个「1 键快速重校准」入口调用 `StartMotionTrackerCalibApp()`，或提示用户微侧身露出追踪器 1 秒即可自动光学归零。
- **地磁干扰规避**：9 轴 IMU 内含磁力计，尽量避免将腰部追踪器紧贴大功率音箱磁铁、金属皮带扣或外置计算主机强磁部位。
- **低电与休眠重连**：订阅 `GetBodyTrackingState()` 状态变更；检测到任意单颗追踪器断连时，优雅降级为「头部 + 手柄/裸手 + 上半身 IK 估算」，在非侵扰底部胶囊显示轻量提示，切勿中断当前会话或报错闪退。

---

## 六、多模态输入降级与人体工学矩阵（Fallback Ergonomics）

PICO Space Pro 是多模态空间计算机：用户会频繁在「纯眼手轻办公」「拿起 6DoF 手柄精操作」「接键盘鼠标写代码」之间自由切换。所有应用应采用统一的 **五层渐进降级输入模型**：

```mermaid
flowchart LR
    T1["1. Eye + Pinch (Space Pro Default)"] --> T2["2. Direct Hand (26-Joint Near Touch)"]
    T2 --> T3["3. 6DoF Space Controller (Ray + 50-500Hz Haptics)"]
    T3 --> T4["4. Keyboard / Mouse / Gamepad (Productivity + Gaming)"]
    T4 --> T5["5. Voice + 1-Tap Chips (Hands-Free Loop)"]
```

### 输入模式能力与人体工学规范对照

| 输入层级 | 最佳使用姿态 | 空间布局与热区规范 | 对本项目矩阵的落地映射 |
| :--- | :--- | :--- | :--- |
| **Eye + Pinch（默认）** | 双手自然搭在扶手/大腿上，无需举臂 | 热区 `>=60 dp`，间距 `>=16 dp`，高危操作间隔 `>=24 dp` + 长按确认；注视时不产生 hover 噪音 | **全部 5 款应用默认主模式**（`Persona` / `Buffin` / `OpenLark` / `HoloVoice XR` / `NetSight MR`） |
| **Direct Hand（近距手触）** | 面板拉近至 `0.45 – 0.65 m` 臂长范围内 | 按钮具备清晰 Z 轴按压回弹与高亮反馈；避免超出自然肩宽的大幅度举手（防「大猩猩手臂」疲劳） | `Buffin` `<Reality>` 3D 雕塑近距捏合、`HoloVoice XR` 拖拽钉住说话人字幕牌 |
| **6DoF Space Controller** | 坐姿或站姿，手腕轻转指向 | 射线优先使用 `aim/pose`（非 `grip/pose`）并做轻量低通滤波防手抖；摇杆支持平滑滚动与缩放；扳机加滞回阈值 | `NetSight MR` 精准锁定物理设备 + 170Hz 锁定触觉；`HoloVoice XR` 远距指派说话人锚点 |
| **Keyboard / Mouse / Gamepad** | 桌面混合办公 / 串流游戏 | 禁止弹窗 `autoFocus` 强弹虚拟键盘打断外接键盘焦点；鼠标悬停态柔和克制 | `OpenLark` / `Persona` 长文本编辑与多窗办公；PS5/PC 串流游戏 |
| **Voice + 1-Tap Chips** | 全天候免抬手 | 常用回复/审批/工作区切换全部浓缩为 1 步语音指令或单点胶囊芯片 | `Persona` 审批芯片、`OpenLark` 快捷回复、`spacepro workspace` 语音/CLI 切换 |

> **坐姿 vs 站姿人体工学铁律**：主窗体默认置于 **`1.75 m` 左右、水平 `±33.5° × 垂直 ±20°`** 舒适视锥内，中心略低于平视线 `5°–8°`；绝不把高频按钮放在头顶或侧后方迫使用户高频大幅扭颈，超出视野的事件（如 `HoloVoice XR` 场外发言人）统一使用底弧轻量方向指示箭头提示。

---

## 七、硬件到货首日只读验收清单（Day-1 Hardware Arrival Runbook）

当实体 **PICO Space Controller（6DoF 空间手柄）** 与 **PICO Motion Tracker（含腰部版）** 明日到货配对后，按以下非破坏性步骤完成真机基线建档（切勿向公共文档写入真实设备序列号或局域网 IP）：

1. **配对并确认硬件基础信息**：
   - 在头显系统设置完成左右 6DoF 手柄与 2 脚踝 + 1 腰部体感追踪器配对；
   - 记录实际零售批次手柄的供电形式（AA 电池 / 内置充电）、单柄实测重量、固件版本号，以及是否支持与既有 PICO 4 Ultra 手柄跨代配对。
2. **只读复核 OpenXR 扩展与跟踪数据通路**：
   ```bash
   # 1. 复查 OpenXR 运行时扩展（确认配对后实例枚举列表）
   make openxr-probe

   # 2. 只读查看追踪注入标志与手柄实时位姿（严禁调用 enable / inject-controller！）
   adb shell /system_ext/bin/pvrtracking_inject status
   adb shell /system_ext/bin/pvrtracking_inject get-controller

   # 3. 安全查询协处理器结构体基线（注意：手柄未唤醒时勿直接跑 ControllerStatus 以防析构段错误）
   adb shell /system_ext/bin/gtestSwan --gtest_filter=CoproTransferService.PrintSize
   ```
3. **验证核心应用输入、触觉与 Y/B 键拦截**：
   - 在 **`NetSight MR`** 中测试「眼手捏合 → 拿起右手柄自动切 6DoF 射线锁定 → 放下手柄 3 秒无缝回退眼手」，核查 `170 Hz / 18 ms` 锁定触觉脉冲与 `Y/B` 键退出 Deck 不误杀 App；
   - 在 **`HoloVoice XR`** 中测试坐姿/站姿下使用手柄扳机快速重钉说话人 3D 锚点，验证 `dumpsys audio` 中 `STREAM_MUSIC` 保持 `Muted: false`。
4. **体感追踪器 5 秒校准与漂移实测**：
   - 分别测试 **2 脚踝模式** 与 **2 脚踝 + 1 腰部版模式** 的 5 秒看脚校准耗时；
   - 对比前向佩戴（坐姿办公 15 分钟）与后向佩戴（站姿转身/深蹲）下的骨盆扭转稳定度与回视野瞬时光学纠偏速度，将脱敏后的实测结论回补至本文档。

---

## 参考延伸阅读

- 真机 170 项 OpenXR 扩展、`SensorTest` 12+1 相机拓扑与内置自检二进制：[`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)
- Unity / Kotlin Spatial Compose / WebSpatial / Native OpenXR 全栈代码路线：[`docs/SPATIAL_DEV_ROUTES.md`](SPATIAL_DEV_ROUTES.md)
- PS5 DualSense / Xbox / Switch Pro 手柄 HID 映射与 USB-C UVC 采集方案：[`docs/PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md)
- PICO Space Program 竞赛规则与 100/100 获奖评审准则：[`docs/CONTESTS_AND_AWARDS.md`](CONTESTS_AND_AWARDS.md)
