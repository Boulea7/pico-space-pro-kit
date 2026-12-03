# Space Pro 6DoF 手柄与 3 点腰/踝体感追踪器首日验收台 (`dev.spacepro.trackerharness`)

面向 **PICO Space Pro（PICO OS 6 / Spatial SDK BOM `6.3.4`）** 的独立可编译 Kotlin Spatial Compose 首日验收应用，专为 **双 6DoF 空间手柄** 与 **3 点体感追踪器（腰部 + 双脚踝）** 到货开箱实测打造。默认简体中文界面，内置一键切换 `中文 / EN` 双语与 Full Space 全空间舞台切换。

> Self-contained, immediately buildable PICO OS 6 Spatial Compose Kotlin harness (`dev.spacepro.trackerharness`, BOM `6.3.4`, `minSdk = 32`, `compileSdk = 35`, `arm64-v8a`, 16 KB ELF aligned) for Day-1 hardware bring-up of **6DoF Space Controllers** and **3-Point Waist + Dual-Ankle Motion Trackers**.

---

## 核心功能模块 / Key Capabilities

1. **6DoF 手柄实时遥测与五层输入降级 (`ControllersPanel`)**
   - 直接接入 `ControllerTrackingProvider`（`dataFlow` 6DoF 位置/四元数/欧拉角 + `ControllerActionListener` 实时按键快照）。
   - 弹簧动画模拟量进度条：**Trigger**（标示 `0.45 / 0.75` 滞回阈值）、**Grip / Squeeze**、**2D 摇杆十字靶面**、正面功能键（`X/Y`、`A/B` 触摸与按压态）、手柄电量探测。
   - **五层渐进输入降级指示器**：实时显示 `Tier 1 眼动+捏合` → `Tier 2 裸手直触` → `Tier 3 6DoF 手柄` → `Tier 4 键鼠/游戏手柄 (InputManager)` → `Tier 5 语音/单点芯片` 当前主控通道。
2. **HyperSense 50–500 Hz 宽频触觉测试台 (`HapticsPanel`)**
   - 提供可复用的 `rememberSpatialHapticFeedback()`，底层绑定 `LocalHandControllerHaptic` 与 `HandControllerHapticType.custom(level, frequency, duration)`。
   - **严格零悬停震动红线（Zero Hover Buzz）**：通过 `CompositionLocalProvider(LocalControllerHapticConfiguration provides ZeroHoverBuzzHapticConfiguration)` 全局锁定 `hover = None`，仅在手动点击/捏合提交时输出离散脉冲。
   - 内置 4 组推荐频段快捷脉冲（`75 Hz` 厚实缓冲、`170 Hz` 清脆确认、`300 Hz` 棘轮刻度、`450 Hz` 高频轻敲）、自定义频/幅/宽步进调节、`50→500 Hz` 扫频、阻尼正弦实时波形示波器与一键紧急停止。
3. **24 关节全身与 3 点腰/踝体感追踪器 HUD (`BodyTrackersPanel`)**
   - 同步接入 `BodyTrackingProvider`（24 关节 `BodyJoint.Index` 0..23 与状态回调）和 `MotionTrackingProvider`（3 节点连接态、电量/充电状态、6DoF 位姿）。
   - 独立放大呈现 **骨盆/腰部 (`#0`)**、**左脚踝 (`#7`)**、**右脚踝 (`#8`)** 实时位置、四元数与欧拉角。
   - 交互式 **2D / 3D 骨骼可视化**（支持 `正视 2D` / `侧视 2D` / `俯视 XZ` / 可旋转 `3D 透视` 与 24 关节全表展开）。
   - **地磁干扰与遮挡漂移实时预警**：结合 SDK 状态、四元数范数、单帧角度跳变（`>28°`）与骨盆-头显偏航夹角给出预警与佩戴建议。
   - **一键 5 秒极速校准**：触发 `BodyTrackingStartInfo(needCalibration = true)` + `StartMotionTrackerCalibApp` 校准入口并附带 5 秒低头看脚引导倒计时。
4. **`OnBackInvokedCallback` 左 Y / 右 B 返回拦截验真 (`BackGuardPanel`)**
   - 在 `AndroidManifest.xml` 启用 `android:enableOnBackInvokedCallback="true"` 并在 `LaunchActivity` 注册 Android 13+ `OnBackInvokedCallback`（含 API 32 回退）。
   - 实时统计并区分 **Left-Y**、**Right-B** 与 **System Back** 拦截次数，提供「分层测试弹窗」验证按 Y/B 仅关闭弹窗而不杀进程，并带安全主动退出入口。
5. **诚实硬件模式 + 可选预览开关**
   - 默认运行在 **实机硬件模式（Live Hardware）**，绝不伪造未连接的硬件数据；同时在底部胶囊提供显式标注的 **信号预览模式（Dry-Run Preview）**，便于在硬件拆箱前预演 24 关节骨骼、模拟量与磁干扰告警界面。

---

## 快速编译与真机安装 / Build & Install

```bash
cd examples/controller-tracker-harness

# 1. 运行单元测试并打包 Debug APK（需 JDK 21 与 Android SDK 35）
./gradlew testDebugUnitTest assembleDebug

# 2. 安装到已通过 ADB 连接的 PICO Space Pro
adb install -r app/build/outputs/apk/debug/app-debug.apk

# 3. 校验 PICO OS 6 空间合规与 16 KB ELF 对齐
node ../../tools/spatial-lint/cli.mjs --strict .
```

## 首日开箱验收动线 / Day-1 Arrival Runbook

1. 在头显系统设置中完成左右 6DoF 手柄与 3 颗体感追踪器（腰部 + 双脚踝）配对。
2. 启动本应用并点击底部 **「进入 Full Space 实时追踪」** 激活全部 `TrackingPack` 硬件数据流。
3. 依次巡检：**6DoF 手柄**（位姿/扳机/摇杆/电量与放手回退）→ **宽频触觉**（75/170/300/450 Hz 脉冲与扫频，确认零悬停震动）→ **腰踝体感**（一键 5 秒校准、24 关节骨骼与磁干扰检测）→ **Y/B 拦截**（打开测试弹窗后连按左 Y / 右 B 确认应用稳健存活）。
