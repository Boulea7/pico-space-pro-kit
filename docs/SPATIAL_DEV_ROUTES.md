# PICO OS 6 / PICO Space Pro 全栈空间开发路线指南

> 核验基线：**2026-12-02**（PICO Unity SDK `6.3.2`、PICO Spatial SDK `6.3.4`、`@picoxr/pico-cli@1.0.0`、`@webspatial/react-sdk@2.0.0`）。  
> 核心运行模型：**Shared Space**（多窗口/多立体应用共存，由系统 PICO Spatial Engine 统一渲染）与 **Full Space**（单应用独占全空间；涉及手势骨骼、眼动、网格/平面感知、VST 相机及裸 OpenXR 时使用）。

| 开发路线 | 语言 / 框架 | 主力 SDK 与版本 | 空间模式 | 适用场景与特点 |
| :--- | :--- | :--- | :--- | :--- |
| **Unity 3D / XR** | C# | `com.bytedance.pico.xr` `6.3.2` + `com.bytedance.pico.spatialadapter` `6.3.0` | Shared Space (`PICO Spatial`) + Full Space (`PICO XR` / `OpenXR`) | 3D/MR 游戏、数字孪生、XRI/XR Hands/AR Foundation、Play-to-PICO 热串流 |
| **Spatial Compose** | Kotlin / Jetpack Compose | `com.pico.spatial:bom:6.3.4` | Shared Space (`planar`/`volumetric`) + Full Space (`stage`) | 原生空间应用首选，Cloud Crystal 设计系统，内置 SensePack / TrackingPack |
| **WebSpatial + React + DOM** | JS / TS + CSS + React | `@webspatial/react-sdk@2.0.0` + `@webspatial/core-sdk@2.0.0` | Shared Space（多空间窗口 + 3D `<Model>`/`<Reality>`） | **极低开发门槛**，零原生打包，Manifest 直跑内置 Chromium M138 Web App Runtime |
| **WebXR & Native OpenXR** | JS WebGL/WebGPU / C++ NDK | Chrome M138 WebXR / `libopenxr_forwardloader.so` (170 runtime extensions) | Full Space 沉浸渲染 | 标准跨平台 WebXR Demo、底层 C++/Vulkan 传感与 VST/DToF 实验 |

---

## 1. Unity (C#) 开发路线

原 `com.unity.xr.picoxr` 与 `com.unity.xr.openxr.picoxr` 已合并为统一包 **[PICO Unity SDK](https://github.com/Pico-Developer/PICO-Unity-SDK)**：

- **UPM 安装地址**：`https://github.com/Pico-Developer/PICO-Unity-SDK.git?path=/XR#main`（`com.bytedance.pico.xr` `6.3.2`）。
- **macOS 首次导入去隔离**：若弹出 `libPicoAmbisonicDecoder.dylib` 或 `libSpatialAdapterClient.dylib` 拦截提示，执行：
  ```bash
  sudo xattr -r -d com.apple.quarantine "/path/to/PICO Unity SDK"
  ```

### 三种开发模式对照（通过 `PICO > Portal` 切换）

| 能力 | **PICO XR 模式** | **Unity OpenXR 模式** | **PICO Spatial 模式（Shared Space）** |
| :--- | :--- | :--- | :--- |
| **Unity 版本** | `2022.3.15f1+` | `2022.3.15f1+` | **`Unity 6000.0 (Unity 6 LTS) / 6000.3`**（推荐 URP） |
| **核心包与宏** | `com.bytedance.pico.xr` (`ENABLE_PICO_XR_SDK`) | `com.bytedance.pico.xr` + Unity OpenXR | `+ com.bytedance.pico.spatialadapter` `6.3.0` (`PICO_MS_SDK`) |
| **C# 命名空间** | `ByteDance.PICO.XR` / `SecureMR` / `Input` | `ByteDance.PICO.OpenXR` | `ByteDance.PICO.Spatial` |
| **渲染机制** | 独立渲染（支持 ETFR、AppSW、PTW、Keyboard Passthrough） | 独立渲染（标准 OpenXR + ETFR/FFR） | **`SpatialCamera`**（无传统 MainCamera；系统统一渲染；Shader Graph 转系统材质） |
| **交互与追踪** | XRI (`2.3.0–2.6.2`/`3.x`)、手/眼/脸/全身 | XRI、OpenXR Hand Tracking、Haptics | XRI (`>=2.5.4`) + **`XRSpatialPointerInteractor`**；`XR Hands` 仅 Full Space |
| **环境感知 / AR Foundation** | VST+特效、Anchor/Shared Anchor、Scene Capture、Mesh、Plane、Depth | `Passthrough Layer Feature`、Anchor、Mesh | 原生 PICO MR API 不可用；仅 **Full Space** 下支持 **AR Foundation 6.0** (`Session`/`Camera`/`Anchor`/`Mesh`) |
| **实时调试** | Live Preview (Windows)、RenderDoc | XR Profiling Toolkit、RenderDoc | **Play-to-PICO** 双向热同步（`SpatialAdapterServer.apk`，支持 ADB 有线或无线） |

- **Unity 示例工程参考**：参见 [`examples/unity-spatial/`](../examples/unity-spatial/)（含 UPM `manifest.json`、`SpatialAdapterPlayerActivity` Manifest 与 C# 能力/LiteRT 探针）。

### SpatialML / LiteRT 端侧推理（C#）
- **首选模型格式**：**`.tflite`（LiteRT）**（由系统调度高通 NPU/QNN 运行时 JIT 编译；SDK `6.3.2` 已明确弃用离线 QNN context binary 流程）。
- **核心模式**：
  - `ModelOperatorConfiguration` 传入 `TextAsset.bytes`，指定 `SecureMRModelType.LiteRtModel` 与 `LiteRtModelConfiguration(SecureMRModelTarget.Npu, ...)`（所属命名空间为 `ByteDance.PICO.SecureMR`）；
  - **Secure Mode**：相机帧与张量全程不出沙箱；
  - **Readback Mode**：通过 `ByteDance.PICO.SecureMR.Readback`（`RequestBuffer`/`RequestTexture`）或 Kotlin `readbackContentSuspend()` 回读推理结果张量；
  - 可用 `pico-cli spatialml pipeline install <picoxr/repo>` 从 Pipeline Zoo 拉取预置管线；本地校验脚本见 [`examples/spatialml-litert/`](../examples/spatialml-litert/)。

---

## 2. Spatial Compose (Kotlin) 原生开发路线

针对 PICO OS 6 从零构建原生 2D/3D 混合与空间应用的主力 Kotlin/Compose 技术栈，当前 BOM 版本为 **`6.3.4`**。

### Gradle 仓库与核心模块
- **Maven 仓库**：`https://artifact.bytedance.com/repository/Volcengine`（`compileSdk = 35`、`targetSdk = 35`；`pico-cli` 6.3.4 新建模板使用 `agp = "8.13.2"`、`kotlin = "2.1.20"`、`minSdk = 35`，兼容参考示例 `WelcomeSpace` 使用 `minSdk = 26`；BOM：`com.pico.spatial:bom:6.3.4`）。
- **Compose 冲突排除（必填）**：`app/build.gradle.kts` 的 `configurations.all` 需排除上游 `androidx.compose.ui:{ui,ui-graphics,ui-text}` 与 `androidx.compose.foundation:foundation`，避免与 Spatial UI 冲突（完整示例见 [`examples/spatial-compose-kotlin/`](../examples/spatial-compose-kotlin/)）。
- **模块划分**：
  - **Foundation / Core**：`com.pico.spatial.foundation:foundation`、`com.pico.spatial.core:core`（ECS：`Entity`、`TransformComponent`、`ModelComponent`、`CollisionComponent`、`SceneCaptureComponent`、`DynamicShadowComponent`、glTF/USD/FBX/3DGS 支持）
  - **Spatial UI（Cloud Crystal 设计语言）**：`com.pico.spatial.ui:foundation`、`platform`、`design`（提供 `PicoTheme`、`TitleBar`、`SideNavigation`、`TabBar`、`Subwindow`、`AttachmentPanel`、`SpatialView`、`SpatialModelView` 及 `Modifier.backgroundMaterial(...)`）
  - **Sense Pack（`@RequiredFullSpace`，权限 `com.picovr.permission.SPATIAL_DATA`）**：`com.pico.spatial.sense:sense` — `WorldTrackingManager`（本地每应用最多 1024 个锚点）、`MeshTrackingManager`、`PlaneTrackingManager`、`PICOKeyboardTrackingManager`
  - **Tracking Pack**：`com.pico.spatial.tracking:tracking` — `HMDTrackingProvider`、`ControllerTrackingProvider`、`HandTrackingProvider`（26 关节，`com.picovr.permission.HAND_TRACKING`）、`EyeTrackingProvider`（`com.picovr.permission.EYE_TRACKING`）
  - **SpatialML**：`com.pico.spatial.ml:securemr`、`readback`
  - **资产打包插件**：`id("com.pico.spatial.tools")` v`6.3.0`（将 `.usda` 打包至 `assets/*.bundle`，对 `.bundle`/`.glb`/`.ktx`/`.usdz` 配置 `noCompress`）。

> 注意：自 **6.3.4** 起，使用实验性 API 除了 Kotlin Opt-In，必须在 `AndroidManifest.xml` `<application>` 内添加 `<meta-data android:name="pico.spatial.use_experimental_api" android:value="1" />`，否则运行时检查直接异常退出。

### 三种空间容器入口模板（`Launch(::mainApp)`）
1. **`planar`（平面窗，Shared Space）**：`Form.Planar`（`pico.spatial.windowcontainer.style = "1"`），默认用户前方约 1.75m 生成，适合快速迁移与 2D/2.5D UI。
2. **`volumetric`（体积盒，Shared Space）**：`Form.Volumetric`（`style = "2"`），声明三维 `WindowContainerSize(width, height, depth)`，超界自动裁剪，常与 `SpatialView` + `AttachmentPanel` 联用。
3. **`stage`（全空间，Full Space）**：`DefaultStage` / `Stage`（`style`：`1` Mixed、`2` Progressive、`3` Full），无边界独占空间，右手系米制（原点在用户脚底）。SensePack 与 TrackingPack 核心 API 均要求在 `Stage` 内调用。

### Android Studio PICO Spatial Plugin & Emulator
- **IDE**：Android Studio `2025.1.x+`（推荐 `2026.1.4`）+ Android SDK 35 + **PICO Spatial (CN / Global)** 插件 v`6.3.0`（主副版本须与 Emulator/SDK 严格对齐）。
- **Emulator 宿主机要求**：macOS 需 **Apple Silicon M1 Pro+**（16GB+ 内存，**不支持 Intel Mac**）；Windows 需 NVIDIA GTX 1060 8GB+ 独显与 16GB+ 内存。
- **内置 **Scene Inspector**（`adb reverse` + JVMTI Agent，Debug 包需声明 `android.permission.INTERNET`）：支持实时检视/修改运行中 `Entity`/`Component` 并导出 `.usdz` 子树。

---

## 3. WebSpatial + React + DOM 开发路线

PICO OS 6 的 Web App Runtime、PICO Browser 和原生应用内的 WebView 共享 Chromium（均支持自然眼手与手柄输入），可随系统或独立更新；其中 **WebSpatial API 与系统级 3D 统一空间渲染仅由独立的 Web App Runtime 提供**，PICO Browser 与普通 WebView 默认渲染 2D 平面面板。[PICO Web 运行环境说明](https://developer.picoxr.com/document/web/)

### 已有 Web 应用如何接入

| 想在头显完成的操作 | 实现入口 | 真机核验 |
| --- | --- | --- |
| 继续电脑上的对话、任务或文件操作 | 在平面窗口载入同一份正式 Web 工作区，沿用原路由、会话协议和权限。在窄窗提供能重新打开的导航。 | 从列表打开已有任务，收起导航、调整窗口，再从详情返回。两端核对同一任务的结果。 |
| 在处理任务时将终端、字幕或差异单独摆在旁边 | APK 由原生宿主注册第二个 `WindowContainer`，携带当前任务标识打开。独立 Web App 可在自己的运行时用 WebSpatial scene 打开新窗。 | 同时观察主窗和副窗，从副窗关闭后在主窗继续同一项任务。[原生双窗示例](../examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/Main.kt) · [WebSpatial 场景](https://webspatial.dev/docs/introduction/getting-started) |
| 从系统文件选择器加附件，或从其他应用分享进草稿 | Android WebView 宿主将页面的文件选择回调接到系统选择器。系统分享由应用接收 intent，交给正式编辑器处理，由用户选择目标并确认发送。 | 分别实际选取一个文件、取消选择、分享一段文字。检查附件名、已有草稿与收件人，并在发送前退出。[Android WebChromeClient](https://developer.android.com/reference/android/webkit/WebChromeClient#onShowFileChooser(android.webkit.WebView,android.webkit.ValueCallback,android.webkit.WebChromeClient.FileChooserParams)) · [接收分享](https://developer.android.com/training/sharing/receive) |

### 快速工程配置
```bash
npm install @webspatial/react-sdk@2.0.0 @webspatial/core-sdk@2.0.0
# 或脚手架初始化：npx @webspatial/starter create my-spatial-app
```
1. `tsconfig.json` 设置 `"jsx": "react-jsx"` 与 `"jsxImportSource": "@webspatial/react-sdk"`（`@webspatial/react-sdk@2.0.0` 已采用懒加载入口与运行时检测，不再强制依赖 `@webspatial/vite-plugin`）；
2. 入口使用 `<SpatialBoot onError={...}>` 包裹，通过 `useSpatialReady()` 判断运行态（普通浏览器自动优雅降级为 2D 页面）；
3. **JSX + 空间 CSS 扩展**：
   - 给 DOM 元素加 `enable-xr`（内部位移动画需加 `enable-xr-monitor`；Three.js 等外部 Canvas 通过 `onSpatialContentReady={(ctx) => ...}` 绑定）；
   - CSS 属性：`--xr-back`（无单位数值或 `px`，Z 轴抬升）、`--xr-background-material: thin | translucent | transparent | none`、`--xr-depth`（控制 `<Model>`/`<Reality>` 深度）；
   - 多空间窗口：`initScene("panel", cfg => ...)` 配合 `window.open(url, "panel")`；
   - 3D 容器组件：**`<Model enable-xr>`**（支持 `.glb` / `.usdz`）与声明式 ECS **`<Reality>`**（`<UnlitMaterial>`、`<SceneGraph>`、`<Entity>`、`<BoxEntity>` 等；完整可编译 Vite 2.0 示例见 [`examples/webspatial-react/`](../examples/webspatial-react/)）。

### WebApp Manifest 与真机直拉（无需原生打包）
在 `<head>` 引入 `<link rel="manifest" href="/manifest.webmanifest" />`（键名必须使用 `snake_case`）：
```json
{
  "name": "My Spatial WebApp",
  "start_url": "/",
  "display": "standalone",
  "icons": [{ "src": "/icon-512.png", "sizes": "512x512", "type": "image/png" }],
  "xr_main_scene": {
    "type": "volume",
    "default_size": { "width": 100, "height": 100, "depth": "1m" },
    "world_scaling": "dynamic",
    "world_alignment": "gravityAligned"
  }
}
```
在宿主启动测试服务（如仓库内置 `./scripts/serve-webxr-demo.sh --launch`）后，通过 `pico-cli` 一键拉起 **`com.picoxr.webappservice.feature.router.ui.WebRouterActivity`**：
```bash
pico-cli url launch --manifest-url http://localhost:8765/manifest.json
```
使用桌面 Chrome DevTools (`chrome://inspect`) 即可直接断点调试空间 DOM 与 Console。

---

## 4. 标准 WebXR 与原生 OpenXR C++ 路线

- **WebXR（Chromium M138）**：
  - 官方文档明确支持：`immersive-vr`、`immersive-ar`、`alpha-blend` / `additive` 透视、`hand-tracking`、`plane-detection`、`hit-test`、`anchors`、`layers` 与控制器 Profile；
  - 需注意的能力边界：`depth-sensing` 在官方文档已实现模块清单中未列出；WebXR 眼手自然输入（`transient-pointer`）与全身追踪规划通过后续 OTA 补齐；WebXR 会话内暂不支持 WebGPU。
  - 直接试用仓库可运行示例：[examples/webxr-webspatial/](../examples/webxr-webspatial/)。
- **原生 OpenXR C++（NDK）**：
  - 设备加载器为 `/vendor/etc/openxr/1/active_runtime.json` -> `libopenxr_forwardloader.so` -> `XRRuntime.apk`（`libpxrruntime.so`）。
  - 实测扩展探测脚本：`make openxr-probe`；C++ 最小初始化/扩展枚举示例见 [examples/openxr-native/](../examples/openxr-native/)。
