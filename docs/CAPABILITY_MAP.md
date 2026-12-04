# PICO Space Pro 能力地图（四层） / Capability Map

> 任务 T34（分区 E）：把泳道高价值能力地图去重脱敏后归并主干，并按本 worktree 基线（分支 `claude/kit-E`，基点 `9e9a46c` + E 区文档提交）重新校准计数与链接。
> 设备基线：零售量产锁机版 **PICO Space Pro**（`B3110` / 高通 `SM8850P` / PICO OS `6.3.0` / Android 16 SDK 36 / 国行 GMS-Free），核对时点 2026-12-04。
> 证据分级：**实测**＝本仓文档、CLI 回执或真机记录在案（私有验收证据包细节见私有笔记）；**代码**＝仓内命令/包/测试存在且离线单测覆盖；**文档**＝官方文档/公开规格/真机导出目录记载、本项目未独立复验；**待真机**＝需用户时间窗佩戴或硬件验收（[`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md)）；**受限**＝锁机固件/OS 6.3 当前不支持或被策略阻断。
> 计数真值：集成分支（合并 A/B/E 三区并装配 B-T36 `pico-cli`、B-T44 `feedback` 命令组后）实测 MCP 工具 **70 只读 / 62 写 / 132 总计**（2026-12-04，`make mcp-counts` 与 `cmd/spacepro/testdata/mcp_counts.json` 黄金台账一致），分组真值表见 [`MCP_TOOL_COUNTS.md`](MCP_TOOL_COUNTS.md)；`spacepro schema --json` 本轮列出 148 个命令条目（含 `mcp`/`schema`/`skill` 元命令与父组）。下文第 3 节分组表已按集成树刷新；历史基点 39/68 与 A 区栈 52/91 见台账变更记录。

---

## 0. 系统基线（所有「已验证」结论的锚点）

| 项 | 基线值 | 仓内证据 |
| --- | --- | --- |
| 系统版本 | PICO OS `6.3.0`（构建标签 `6.3.0-202611281415-RELEASE-user-swan-b19009`） | [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)、[`BUG_REPORTS.md`](BUG_REPORTS.md) |
| Android / 内核 | Android 16（SDK 36）；内核 `6.12.58-android16-6`；SELinux Enforcing；`ro.debuggable=0`；`ro.boot.flash.locked=1` | [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)、[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) |
| 芯片 / 内存 | `SM8850P`（3nm Oryon + Adreno 840 + Hexagon HTP NPU）+ PICO Luna 协处理器；16 GB LPDDR5X，`MemTotal≈15.0 GiB`，Shared Space 实时 `MemAvailable≈4.25 GB`；UFS 可用约 183 GB | [`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md)、[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 区域 / GMS | 中国大陆零售固件无 GMS；`spacepro offline probe --json` 报 GMS 缺失，Google ML Kit 类能力不可用 | [`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)、[`OFFLINE_OS6_MATRIX.md`](OFFLINE_OS6_MATRIX.md) |
| 关键运行时 | OpenXR 运行时 2.2.0（导出 170 项扩展）；Spatial Runtime `6.3.0.0-rls`；PICO Connect 助手 20.6.7（要求 OS ≥ 6.3.0）；原生投屏 PicoCast 1.7.1（HTTP-FLV 端口 3342）；PICO Browser 5.0.0（Chromium M138） | [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)、[`SPATIAL_DEV_ROUTES.md`](SPATIAL_DEV_ROUTES.md) |
| 官方工具版本门槛 | PICO Unity Spatial Plugin 6.3.2 + Spatial Adapter 6.3.0；Spatial SDK BOM `6.3.4`；`@picoxr/pico-cli@1.0.0`；`@webspatial/react-sdk@2.0.0` | [`SPATIAL_DEV_ROUTES.md`](SPATIAL_DEV_ROUTES.md)、[`TOOLCHAIN_AND_WORKFLOWS.md`](TOOLCHAIN_AND_WORKFLOWS.md) |

可复跑的只读复核命令（不修改设备）：

```bash
spacepro offline probe --json      # RAM/UFS/FastRPC/OpenCL/NCM/AX88179/exFAT/UVC/GMS/airgap_ready
spacepro doctor --json             # 设备、传输、守护与工具链状态
spacepro xr openxr-probe           # 170 项 OpenXR 扩展与权限
spacepro system sensors --imu      # 相机拓扑 + 头部 IMU
spacepro mcp tools --json          # 默认只读工具计数（集成树当前 70，以实测为准）
```

---

## 1. 第一层：硬件与传感器

官方公开规格（264 g 头显 / 390 g 计算盒、9000 nit、45 PPD、1 ms ETAF、Luna 13 传感器 <10 ms VST、100 Gbps 4.2 mm 光纤等）汇总在 [`ECOSYSTEM_AND_REVIEWS.md`](ECOSYSTEM_AND_REVIEWS.md)；真机拓扑与工程结论在 [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)；控制器/追踪器在 [`CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md)；坞与三屏在 [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) 与 [`MAC_DISPLAY_CHECK.md`](MAC_DISPLAY_CHECK.md)。

| 能力 | OS 6.3 状态 | 权限 / 门禁 | 本仓使用方 | 缺口 / 证据状态 |
| --- | --- | --- | --- | --- |
| 6DoF 定位相机 ×6（四角全局快门 + 侧向） | 实测拓扑可读（SensorTest/CLI 解析） | 系统定位栈内部；应用经 OpenXR/Spatial 取位姿 | `spacepro system sensors`；[`examples/controller-tracker-harness/`](../examples/controller-tracker-harness/README.md) | 原始相机帧不对第三方开放；长稳漂移待真机 |
| 眼动相机 ×4（红外）+ ETFR 注视点渲染 | 扩展与权限矩阵在案（`XR_PICO_eye_tracking` 等） | `EYE_TRACKING` / `ETFR`（dangerous）；Shared Space 捏合由 InteractionKit 映射 | harness 眼动探针；B 区 T65 `xr eye-probe` 在途 | 眼动校准/精度与 ETFR 真机效果**待真机**（U3） |
| 彩色透视 VST ×2（主通路高分辨率，虚流 FHD/UHD） | 扩展在 170 项内（`XR_PICO_camera_image`、`XR_PICO_light_estimation` 等） | 底层 VST 开关需系统签名；场景/网格需 `SPATIAL_DATA` | `spacepro cast camera`（scrcpy `--video-source=camera`，硬编码 `--no-audio`）；B 区 T48 camera-stream 在途 | Camera2 能否取 VST 人脸关键点无真机证据（T66 口径待裁决） |
| dToF 激光深度 ×1（Sony IMX611）+ 网格/平面语义 | 扩展齐备（`XR_EXT_spatial_mesh/plane_tracking`、`XR_PICO_spatial_scene_capture`） | `SPATIAL_DATA`；每应用本地锚点上限 1024 | [`examples/spatial-measure/`](../examples/spatial-measure/README.md) 平面射线测距；[`examples/tracing-table/`](../examples/tracing-table/README.md) 三点标定 | 深度图/语义网格产品化与尺标误差表待真机；B 区 T45 `xr mesh` 在途 |
| 面部追踪两条路径（平台 `XR_BD_facial_simulation` vs Camera2 人脸统计） | 扩展/权限存在；本仓示例走 Camera2 | `FACE_TRACKING`（dangerous） | [`examples/stereo-viewer/`](../examples/stereo-viewer/README.md) 深度管线；生态 HoloVoice 用 Camera2 `STATISTICS_FACES` | 两路径对照探针为 B 区 T66；结论前宣传不写死 blendshape 能力（V6） |
| 头部 IMU / 双 IMU 标定 | 实测 `SensorTest headimu` 成功 | shell 只读；应用经 HMD 位姿间接消费 | 全部 XR 示例隐式使用 | 高频采样/噪声基线未测 |
| 麦克风 ×4 + 48 kHz 音频路由 | 实测路由；坑库记录 PICO Connect 抢默认麦并硬件静音外接 USB 麦 | `RECORD_AUDIO` + 麦克风前台服务 | `spacepro mac audio-guard`（零轮询 Swift LaunchAgent 护麦）；`spacepro captions` | 20 次重连抢占演练与真人通话验收待用户窗口（GAPS_connectivity） |
| 扬声器 / 空间音频 | 硬件 + Spatial SDK AudioResource | 普通音频无特殊权限 | 各 Web 示例 Web Audio；HoloVoice 字幕音轨 | Ambisonics 产品化未做 |
| 接近/佩戴传感器 | CLI 可读并驱动佩戴守护 | 只读 | `spacepro mac keepawake --follow-wear` + LaunchAgent | 佩戴事件精度未专项实测；#7 wear-guard 拔 USB 复测待 U3 |
| IPD 电动调节（58–72 mm） | 实测标定曲线可读 | `setmotor*` 有副作用，只读巡检禁用 | 无应用直接控制 | 严禁随意执行 IPD 写命令 |
| Wi-Fi 6E/7 三频段 + 蓝牙/BLE + USB-C Host | `wireless status` 实测 MLO 链路；USB 协商 10 Gb/s | 网络权限普通；无线调试需开发者模式 | [`internal/adb`](../internal/adb)、[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) | 国行 6 GHz 射频/地区码限制与 600 Mbps 受控基准待真机（P21） |
| 手柄 / Motion Tracker / 第三方主机手柄 / UVC | 输入节点与内核 keylayout 真机列举；规格见控制器文档 | OpenXR 权限 normal；蓝牙 HID / USB OTG | harness 验收台；`spacepro gaming controller-check/uvc-check`；[`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md) | 手柄全事件/触觉、Tracker 24 关节 200 Hz、PS/Switch/Xbox 配对、MS2130 帧率全部**待真机**（T25/T27/T47，硬件已到货零实测） |
| 拓展坞 DP/HDMI/USB-C 视频输入 | HDMI 实测上限 4K30（EDID 画像受限）；USB-C 档重建三块 4K90 虚拟屏 | 物理接线；DP_IN 由 PICO Connect 助手订阅 | `spacepro xr dock-status`；[`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) | 4K60/EDID/链路训练与第四屏上限闭环待复测与官方结论（T39/T51，BUG-2026-001，U6/U7） |

---

## 2. 第二层：OS / SDK API

开发路线与版本选型见 [`SPATIAL_DEV_ROUTES.md`](SPATIAL_DEV_ROUTES.md)；294 项系统 App Functions（14 个系统包）的脱敏全量目录与安全分级见 [`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md)。

- **PICO Spatial SDK（Kotlin / Spatial Compose BOM 6.3.4）**：空间容器三形态（Planar 平面窗 / Volumetric 体积盒 / Stage Full Space）；Cloud Crystal UI 组件（`PicoTheme`/`TitleBar`/`TabBar`/`Subwindow`/`SpatialView`/`SpatialModelView`/`backgroundMaterial`）；Sense Pack（WorldTracking ≤1024 锚点、Mesh/Plane Tracking、键盘追踪）；Tracking Pack（HMD/Controller/Hand 26 关节/Eye Provider）；SpatialML/SecureMR（`.tflite` 走 NPU、沙箱帧不出域、Readback 张量）；Core ECS 与资产打包（`.usda→bundle`）。已记录两个系统坑：Spatial Compose 内嵌裸 WebView 被置 INVISIBLE 致 0 FPS（`SpatialVisibleWebView` 规避，BUG-2026-005）、WebSpatial manifest 缓存需 force-stop（BUG-2026-009），见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 与 [`BUG_REPORTS.md`](BUG_REPORTS.md)。
- **OpenXR（原生 C++ / Unity）**：运行时导出 170 项扩展（VST/相机、Guardian、dToF/网格/平面、锚点/物体追踪、手/眼/脸/全身、SpatialML、72–90 Hz/SpaceWarp/自适应分辨率/眼动 Foveation）；探测固化在 [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md) 与 [`CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md)；示例 [`examples/openxr-native/`](../examples/openxr-native/README.md) 为扩展清单探针（库目标，不直接产 APK），Unity 路线见 [`examples/unity-spatial/`](../examples/unity-spatial/README.md)。
- **WebXR / WebSpatial（Chromium M138 共享内核）**：WebXR `immersive-vr/ar`、alpha 透视、hand-tracking、plane-detection、hit-test、anchors、layers；截至 OS 6.3.0 眼手 `transient-pointer` 与全身追踪待 OTA，会话内不支持 WebGPU，`depth-sensing` 未在已实现清单。WebSpatial React SDK 2.0.0 提供空间 CSS、`<Model>`/`<Reality>`、多窗 `initScene`、`app.webmanifest` 的 `xr_main_scene`；旗舰示例 [`examples/webspatial-react/`](../examples/webspatial-react/README.md) 含令牌化玻璃材质实验室与 20+ Playwright 断言。四个上游 WebSpatial 缺陷（#1340/#1325/#1286/#1209）有规避记录。
- **Android 平台 API**：Camera2（含 `STATISTICS_FACES`）、MediaCodec/Media3 硬解、AudioRecord/AudioFocus（UNPROCESSED/CAMCORDER 采集铁律）、系统 TextToSpeech（离线语言包待真机）、`VpnService`（单实例互斥，`spacepro doctor` 检查；设备上第三方 VPN 由脚本安装）、NSD/mDNS（多播锁 + AP 隔离风险）、SAF/ Sharesheet/深链（`content://` 授权）、前台服务/通知/EncryptedSharedPreferences、App Functions（294 项，safe/modify/high_risk 分级）、Android 16 Phantom Process Killer（`spacepro system phantom-fix` 缓解，重启持久性待验收）、16 KB ELF 页对齐（`offline sideload` 预检 + spatial-lint `ELF-16K` + CI）。
- **官方工具链**：`@picoxr/pico-cli@1.0.0`（setup/build/url launch/capture/app-function/spatialml/emulator/interact/perf）、PICO Emulator 6.3.0（macOS 需 Apple Silicon）、Spatial Editor、PICO-Intelligent-Plugins（Agent 挂载）。本套件 `spacepro xr` 是其包装与安全护栏层；统一适配层（探测/版本/安装引导/全命令面）为 B 区 T36，Agent 挂载闭环为 A 区 T37。

---

## 3. 第三层：本套件工具（`spacepro` CLI / MCP / 桥 / 投屏 / 质量门）

单个静态 Go 二进制 `spacepro`（模块 `github.com/Boulea7/pico-space-pro-kit`，v0.3.0 已发布四平台资产），三种接口同构于同一 Cobra 处理器：人类 TTY、`--json/--ndjson` Envelope（SchemaVersion 1.0.0，默认 `RedactValue` 深扫脱敏）、薄 stdio MCP（工具目录由 Cobra 树动态派生，`readOnlyHint` 随 Mutating 注解）；确定性退出码 0–6；非交互确认立即退出（exit 4）。

| 命令组 | 集成树实测 MCP 工具（总 / 只读） | 能力映射 | 主要仓内文档/包 |
| --- | --- | --- | --- |
| `xr` | 51 / 25 | OpenXR 探测、截图/录屏、soak、app-function、workspace 三窗编排、connect 多屏/键鼠反控、anchors 锚点台账、tracker 24 关节/磁干扰、display 模式/HDR、dock dp-input 诊断、assistant 104 函数目录、a11y | [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)、[`CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md)、`internal/xr/`、`internal/assistant/` |
| `wireless` | 10 / 4 | 四层无线持久化、MLO 诊断、TLS 调试、sshd/tailcat 回环、反向隧道、proc/net 端口解析 | [`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)、`internal/wireless/` |
| `mac` | 9 / 5 | CoreAudio 护麦、Watch/1Password 审计、display-check、keepawake（serial/PATH 固化 + 拔线故障转移） | [`MAC_DISPLAY_CHECK.md`](MAC_DISPLAY_CHECK.md)、[`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md)、`internal/mac/` |
| `system` | 9 / 7 | doctor、root-check（锁机裁决 exit 6）、sensors、audio-doctor、preflight、verify-apk、phantom-fix、support-bundle、apk-audit/compare、root-plan 安全方案包 | [`DEVELOPER_FIELD_NOTES.md`](DEVELOPER_FIELD_NOTES.md)、[`APK_AUDIT.md`](APK_AUDIT.md)、`internal/system/` |
| `app` | 10 / 2 | 生命周期 9 叶子（list/info 只读 + install/launch/stop/uninstall/clear/grant/accept 写）与 `app build` 可复现构建 | [`APP_LIFECYCLE.md`](APP_LIFECYCLE.md)、`internal/app/`、`internal/build/` |
| `cast` | 5 / 3 | FLV 启停/校验、sample-check、camera、spatial-shot、obs-doctor | [`CAST_SAMPLE_CHECK.md`](CAST_SAMPLE_CHECK.md)、`internal/cast/` |
| `captions` | 4 / 2 | HoloVoice daemon、声纹注册、流式字幕 | [`CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md) 邻接、`internal/captions/` |
| `gaming` | 4 / 3 | HID/UVC 审计、串流 APK 安装（SHA 强校验）、controller-check、demo | [`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md)、[`GAME_PREVIEWS.md`](GAME_PREVIEWS.md)、`internal/gaming/` |
| `gazedrop` | 5 / 2 | GazeDrop daemon 编排、peer、send、tunnel | `internal/gazedrop/`、[`IP_RENAME_MAP.md`](IP_RENAME_MAP.md)、[`store/README.md`](../store/README.md) |
| `netdeck` | 4 / 2 | NetSight bridge 编排、发现、隧道 | `internal/netdeck/` |
| `offline` | 3 / 1 | probe、tunnel（六 profile）、sideload（16KB 预检） | [`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)、[`OFFLINE_OS6_MATRIX.md`](OFFLINE_OS6_MATRIX.md)、`internal/offline/` |
| `pico-cli` | 4 / 3 | 官方 `@picoxr/pico-cli` 适配层：status/surface/guide 只读、run 映射执行（B-T36，已在集成分支装配） | `internal/picocli/` |
| `recipe` | 3 / 2 | 声明式 recipe 序列（list/show 只读、run 写） | [`RECIPES.md`](RECIPES.md)、`recipes/`、`internal/recipe/` |
| `docs` | 2 / 2 | 离线文档搜索与 Markdown 链接/锚点门禁 | [`RECIPES.md`](RECIPES.md)、[`QA_GALLERY.md`](QA_GALLERY.md)、`internal/docssearch/`、`internal/docs/` |
| `feedback` | 2 / 1 | 中英双语缺陷报告预览（只读）与授权后经 pico-cli 提交（写、requires_confirm），对齐 E-T35 模板（B-T44，已装配） | [`BUG_REPORT_TEMPLATE.md`](BUG_REPORT_TEMPLATE.md)、[`BUG_REPORTS.md`](BUG_REPORTS.md)、`internal/feedback/` |
| `device` | 2 / 2 | 只读设备快照与 diff | [`DEVICE_SNAPSHOT.md`](DEVICE_SNAPSHOT.md)、`internal/device/` |
| `toolchain` | 1 / 1 | 宿主工具链发现与可复现环境导出 | [`TOOLCHAIN_AND_WORKFLOWS.md`](TOOLCHAIN_AND_WORKFLOWS.md)、`internal/toolchain/` |
| `repo` / `redact` | 各 1 / 各 1 | 零泄漏 repo audit/ship 计划与流式脱敏 | [`REPO_AUDIT_AND_SHIP.md`](REPO_AUDIT_AND_SHIP.md)、`internal/repo/`、`internal/repoaudit/` |
| `qa` | 1 / 0 | 声明式 QA 证据画廊构建（写） | [`QA_GALLERY.md`](QA_GALLERY.md)、`internal/qa/` |
| `doctor` | 1 / 1 | 全局体检 | `internal/` |
| **合计** | **132 / 70** | 21 个组；另有 `mcp`/`schema`/`skill` 元命令与 `mcp install`/`mcp status`（不派生 MCP 工具）；计数以 `make mcp-counts` 与 [`MCP_TOOL_COUNTS.md`](MCP_TOOL_COUNTS.md) 为准 | [`MCP_TOOL_COUNTS.md`](MCP_TOOL_COUNTS.md)、`cmd/spacepro/testdata/mcp_counts.json` |

- **MCP 现状与在途**：工具命名 `spacepro_<group>_<subcmd>`；默认只读目录 70 个，`--allow-write` 全量 132（70 只读 + 62 写）；只读模式写工具返回 `MCP_READONLY_BLOCKED`。生产运行时已具备并发不互阻、每调用超时/取消/子进程回收、并发上限排队、输出截断、进度心跳与图像 content（A 区 T55/T56 与 PR #5）；T05 动态计数门禁 + 黄金台账消除硬编码断言；T37 落地 `mcp status` 挂载审计与 stdio 握手探针。B-T36 的 `internal/picocli` 命令适配已在集成分支装配；A-T37 预留的 `mcp.AgentToolInspector` 官方 agent-tool 挂载接缝尚未由 picocli 实现，`mcp status` 无该段时行为不变，列为后续跨区项。
- **投屏链路**：PicoCast `:3342` → 回环 `13342` → `cast flv-start` 唤醒 → 4K HTTP-FLV → OBS 媒体源；`cast sample-check` 做画面变化与音频块信号断言；FLV 断流/静帧坑见坑库 §3.8。零依赖 [`tools/spatial-cast/`](../tools/spatial-cast/spatial_cast.swift) 提供 MJPEG 帧广播。
- **质量工程**：[`tools/spatial-lint/`](../tools/spatial-lint/README.md) 零依赖 30 条规则、34 个 node:test；CI strict 扫 examples 156 文件 0 error/0 warning（2026-12-04 集成树实测）。[`scripts/zero-leak-audit.sh`](../scripts/zero-leak-audit.sh) 为硬门禁（当前唯一 grep 命中是 D 区 `examples/orbit-courier` 负向测试夹具，处置契约见 [`iterate/contracts/E-T01-gate-zero-leak-test-fixture.md`](iterate/contracts/E-T01-gate-zero-leak-test-fixture.md)）；CI 四个作业（Go vet/race/跨构建、spatial-lint、Docs/Script/Zero-Leak+Store 门禁、预留 C/D 视觉作业）定义见 [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) 与 [`DOD_QUALITY_GATE.md`](DOD_QUALITY_GATE.md)。通用验收门与阈值见 [`DOD_QUALITY_GATE.md`](DOD_QUALITY_GATE.md)，设备八步验收见 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md)。

---

## 4. 第四层：仓内示例与商店素材

本 worktree 含 14 个示例目录（79 个 .kt、28 个 .kts 及 Web/TSX/Unity/OpenXR）。门面画廊（13 张渲染帧）见 README「Works & Interfaces」；逐项目 README 是权威入口。

| 示例 | 类型 | 关键能力 | 当前证据状态 |
| --- | --- | --- | --- |
| [`examples/webspatial-react/`](../examples/webspatial-react/README.md) | WebSpatial React | 令牌化白玻璃材质实验室、五环境试片、60px 命中、焦点环、reduced-transparency/forced-colors、20+ Playwright 断言 | 桌面断言绿；白/黑对照截图入 README 画廊；CI 视觉套件迁入为 T21（D 区） |
| [`examples/echo-garden/`](../examples/echo-garden/README.md) | Web + Android 壳 | 六植物离线音乐花园、Web Audio、WebXR 射线、花谱码交换、本地存档 | node 测试绿；README hero 帧；无真机 XR 回归（T03 存档缺陷修复在 D 区） |
| [`examples/perspective-postcards/`](../examples/perspective-postcards/README.md) | Web + WebView + PWA | 纸雕投影解谜、自写 WebGL 离轴双眼、PNG 导出 | 模型测试 + androidTest 导出校验；真机 XR 待验 |
| [`examples/tracing-table/`](../examples/tracing-table/README.md) | Spatial Compose Kotlin | PlaneTracking + 三点 PaperFrame 标定、米制叠加、失效语义、银杏母版 | JVM 几何测试 + androidTest 像素测试；布局/引导/权限/i18n 为 C 区 T09–T12；供体对比见 [`reviews/TRACING_APPS_COMPARE.md`](reviews/TRACING_APPS_COMPARE.md) |
| [`examples/stereo-viewer/`](../examples/stereo-viewer/README.md) | Spatial Compose Kotlin | MiDaS Small 256 LiteRT 估深、DIBR、SBS/OU、MediaClock 音频、SAF | JVM + androidTest；音频错误恢复缺陷 T02（C 区，真机佩戴回归）；窄窗裁切 T13/T14 |
| [`examples/spatial-measure/`](../examples/spatial-measure/README.md) | Spatial Compose Kotlin | 平面射线米制测距、SPATIAL_DATA 按需、坐标仅内存 | JVM + androidTest；0.5/1/2 m 尺标精度待 U3；dToF 升级 T45 |
| [`examples/orbit-courier/`](../examples/orbit-courier/README.md) | WebXR + Android 壳 | 引力邮差三重力场、挑战码/logbook、深链 | node 测试套件（含 D 区在修的夹具负例）；真机 WebXR 待验 |
| [`examples/controller-tracker-harness/`](../examples/controller-tracker-harness/README.md) | 原生 Kotlin 验收台 | 双柄/触觉、BodyTracking 24 关节 + Motion Tracker、磁干扰预警、5 秒校准 | 已装机；硬件专场零实测（T27，U3） |
| [`examples/spatial-compose-kotlin/`](../examples/spatial-compose-kotlin/README.md) | 原生 starter | BOM 6.3.4 容器样板、SpatialTokens、中英切换 | 编译基线；截图回归 T15（C 区） |
| [`examples/webxr-webspatial/`](../examples/webxr-webspatial/README.md) | WebXR 探针 | 三级 reference space 回退、contextlost 防护、严格 CSP | 代码审查严谨；无头显证据 |
| [`examples/openxr-native/`](../examples/openxr-native/README.md) | C++ 探针 | 170 扩展清单枚举 | 库目标不产 APK，宜改 snippets |
| [`examples/spatialml-litert/`](../examples/spatialml-litert/README.md) | Python + Kotlin 片段 | LiteRT/SecureMR 管线校验器 `--self-test` | py_compile/自检绿；完整 Gradle 工程与真机 NPU 基准为 T49 |
| [`examples/unity-spatial/`](../examples/unity-spatial/README.md) | Unity 配方 | UPM 6.3.2 + SpatialAdapter 6.3.0、模式表 | 文档配方；本机无 Unity 未构建 |
| [`examples/display-cadence/index.html`](../examples/display-cadence/index.html) | 单文件复测卡 | 三屏 rAF 帧序号/间隔/聚焦归因 | 已用于三屏现场取证（无独立 README） |

商店素材库 [`store/`](../store/README.md) 首批 25 件（GazeDrop 14、Tracing Table 11）含命名约定、`LEDGER.json`、SHA256SUMS 与零依赖校验器（`node --test store/` 6/6）；IP 口径与像素重建待办见 [`IP_RENAME_MAP.md`](IP_RENAME_MAP.md)，合规归并索引见 [`compliance/README.md`](compliance/README.md)。

生态中的六个独立伴侣产品仓（GazeDrop、HoloVoice、NetSight、Neon Coaster/Rainline、WordSpace、Meme Museum）与三个协作仓（Persona、Buffin、OpenLark）不在本仓 `examples/` 内；能力/合规状态的脱敏摘要见 [`compliance/README.md`](compliance/README.md) 与 [`handoff/KIT_GAPS_REGISTER.md`](handoff/KIT_GAPS_REGISTER.md)，品牌清理契约见 [`IP_RENAME_MAP.md`](IP_RENAME_MAP.md)。

---

## 5. 跨层缺口与任务映射

1. **感知闭环证据缺口最大**：眼动/手势/Camera2 人脸/dToF 的官方能力在 OS 6.3 已验证，但本仓示例与生态应用中「拿到数据并消费」的闭环多待真机；对应 T25/T27（C）、T45/T46/T47/T48/T65/T66（B）与 U3 硬件窗口。
2. **硬件专场零真机验收**：手柄全事件/触觉、Motion Tracker、第三方手柄、坞 DP/HDMI/C 口矩阵；对应 T18/T19/T27/T39/T50/T51 与 U3/U7。
3. **深度/SpatialML 未产品化**：dToF 与 170 扩展齐备，产品侧仍以平面射线/单目 MiDaS 为主；对应 T45/T49/T53。
4. **Web 路线头显性能边界**：WebXR 眼手 transient-pointer 待 OTA、无 WebGPU、depth-sensing 未实现；四款 Web 示例缺双目 90 Hz/晕动数据；对应 T20–T24（D）与真机回归。
5. **系统行为与后台**：第三虚拟屏（BUG-2026-001，官方跟进 U6）、VPN 被杀（BUG-2026-003）、Phantom 缓解重启持久性（BUG-2026-006）、scrcpy 音频路由（BUG-2026-010）、WebView 可见性（BUG-2026-005）均有台账与规避，见 [`BUG_REPORTS.md`](BUG_REPORTS.md) 与坑库。
6. **断网能力矩阵已建档**：商店/助手/云数据/投屏/账号/锚点 × S1/S2/S3 的状态与冷测 runbook 见 [`OFFLINE_OS6_MATRIX.md`](OFFLINE_OS6_MATRIX.md)（T54）；三场景冷测待用户窗口。
7. **分发与合规**：示例正式包名/签名（T63）、双语隐私政策法定信息（T29，阻塞于 U4）、IP 改名与像素媒体重建（T30 + [`IP_RENAME_MAP.md`](IP_RENAME_MAP.md)，决策 U9）、PR/Issue 模板与 CI 扩展（T04/T60，A 区）。
8. **工具链在途收口**：T01 串行合并与计数台账、T05 动态计数门禁、T16 install.sh、T17 Windows 矩阵、T37 MCP 挂载、T55/T56 并发与流式输出、T62 发布重建。

---

## 6. 能力 × 本仓示例速查

图例：`●` 代码直接使用且有构建/测试或真机证据；`◐` 代码已接入但真机闭环/打包/权限存在缺口；`○` 未直接使用（经系统默认交互或不涉及）。

| 能力 | webspatial-react | echo-garden | postcards | tracing-table | stereo-viewer | spatial-measure | tracker-harness | orbit-courier |
| --- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| 6DoF 位姿 / HMD | ●（WebXR） | ●（WebXR） | ●（WebGL 离轴） | ●（HMDProvider 50ms） | ●（Media 时钟） | ● | ● | ●（WebXR 星图） |
| 裸手 / 手柄输入 | ●（指针+焦点） | ●（射线/键盘） | ●（指针） | ●（射线+标定） | ◐ | ◐ | ●（双柄+26 关节） | ● |
| 眼动 / 凝视 | ◐（hover 态） | ◐ | ◐ | ◐ | ○ | ○ | ●（ET 探针） | ◐ |
| VST / MR 透视 | ◐（白态舞台） | ◐（场景） | ◐ | ●（Full Space 纸舞台） | ●（双眼舞台） | ●（Full Space） | ● | ◐ |
| 网格 / 平面 / 锚点 | ○ | ○ | ◐（视角对齐） | ●（三点 PaperFrame+锚点失效） | ○ | ●（PlaneTracking） | ●（Body/锚点） | ○ |
| dToF / 深度估计 | ○ | ○ | ○ | ○ | ●（MiDaS LiteRT） | ◐（平面射线） | ○ | ○ |
| 麦克风 / 音频 | ○ | ●（Web Audio） | ● | ○ | ●（音轨/中断恢复 T02） | ○ | ◐（触觉/音频） | ●（合成音频） |
| 触觉 | ○ | ○ | ○ | ◐（规划） | ○ | ○ | ●（50–500Hz 扫频） | ○ |
| 离线 / 本地数据 | ●（IndexedDB） | ●（localStorage） | ●（导出/相册） | ●（SAF+SharedPrefs） | ●（SAF） | ●（内存） | ● | ●（logbook/挑战码） |
| 16KB / 商店门禁 | n/a（Web） | n/a | ●（androidTest 导出） | ●（R1001/16KB 预检） | ● | ● | ● | n/a |

> 本表是 T34 归并时点的静态快照；真机状态以 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md) 验收回执与 [`BUG_REPORTS.md`](BUG_REPORTS.md) 为准，任务进展回写迭代待办清单 `docs/iterate/KIT_BACKLOG.md`（工作流编排文档，由编排者在集成分支维护）与各分区提交。

## 7. 归并来源与维护

本地图由泳道 `claude/takeover-board` 的四层能力地图（2026-12-04 快照）去重、脱敏、按 E 基线重校准后归并：删除了本机绝对路径、私有审计摘要路径、外部兄弟仓行号锚点与泳道协作编号；计数改用 E HEAD 实测；链接全部指向本仓存在的文档/目录。泳道原始 145 篇文档（调研、uiux_r3 评审、克隆 SPEC、营销、创作者故事、看板等）的留存与后续归并建议见 [`iterate/contracts/E-T34-knowledge-merge.md`](iterate/contracts/E-T34-knowledge-merge.md) 与 [`handoff/KIT_GAPS_REGISTER.md`](handoff/KIT_GAPS_REGISTER.md)。
