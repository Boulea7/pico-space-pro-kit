# PICO Space Pro 能力地图（四层）

> 生成日期：2026-12-04（CST）。
> 范围：PICO Space Pro（机型 `B3110` / 代号 `swan` / 高通 `SM8850P` / PICO OS `6.3.0` / Android 16 SDK 36 / 国行 GMS-Free 量产锁机固件）的四层能力盘点：① 硬件与传感器；② OS/SDK API；③ 本套件工具；④ 自研应用与示例。
> 用途：给任意接手 Agent 一张「能力—可用性—权限—使用方—缺口」的单一入口地图；每条结论尽量挂证据（仓内路径:行、命令、公开 URL）。
> 证据分级：**已验证**＝本机只读命令实测或本仓构建/测试/真机记录在案；**仅文档**＝PICO 官方文档/规格页/公开报道或 SDK 文档记载、本项目未在真机独立复验；**待实测**＝硬件不在场、窗口未排或闭环未验收；**受限**＝国行固件/OS 6.3 当前不支持或被权限/策略阻断。
> 引用约定：`docs/...`、`internal/...`、`examples/...`、`scripts/...` 均相对本仓（`pico-space-pro-kit-claude`，分支 `claude/takeover-board`）根目录；六个应用仓以仓库名（如 `gazedrop-xr/...`）为根，是与 kit 同目录的兄弟只读审计对象；`DIGEST_repos.md:63`、`DIGEST_antigravity.md:377` 指工作流审计摘要 `/tmp/claude-takeover/understand/DIGEST_*.md`（快照窗口 2026-12-04 02:35–02:44 CST）。
> 脱敏：全文不写设备序列号、私网 IP、真实姓名/邮箱/电话、令牌与本机用户目录绝对路径；设备标识一律 `B3110`，网络地址用 `<private-ip>` 占位。
> 怀疑论复核（2026-12-04 CST，独立只读复跑，未改设备/仓库代码）：§0 锚点经在线头显重验全部一致——`ro.pui.build.version=6.3.0`、OTA 标签 `6.3.0-202611281415-RELEASE-user-swan-b19009`、SDK 36、内核 `6.12.58-android16-6-maybe-dirty-4k`、`ro.debuggable=0`、`ro.boot.flash.locked=1`、SELinux `Enforcing`、`MemTotal≈15.0 GiB`；关键包 versionName 与 §0 表逐项相符（openxr_runtime 2.2.0、spatial.runtime `6.3.0.0-rls.2026112601`、mrservice 1.2.0、guardian 3.1.0、picostreamassistant 20.6.7、picocast 1.7.1、browser 5.0.0、FlClash 0.9.5、Tailscale 1.104.7）；`SensorTest getcaminfo` 实测 OG0VE1B/OG01A1B/OV02C1B/IMX611(TOF1)/DP_IN0-1 拓扑且 `RET:0`；`scripts/controller-matrix-check.sh` 复跑节点表与 §1.2 一致；§4.1 六应用仓分支/HEAD 逐一核对相符（NetSight PR 分支 Manifest 仅 INTERNET、main `67267ef` 含 EYE/HAND/SPATIAL_DATA 权限回归属实）；本仓 `go vet` 0、16 包 `go test` 全绿、spatial-lint 30 规则与 34 测试全绿、strict 扫 examples 0 error/0 warning、`scripts/zero-leak-audit.sh` exit 0。计数口径差异（已按来源保留，不覆盖审计记录）：`DIGEST_repos.md:63` 的 76 叶子命令/87 Test 函数出自 02:38 审计二进制（`/tmp/claude-takeover/spacepro-probe` 复跑 `schema --json` 仍为 76、MCP 36/64）；本 `claude/takeover-board` worktree 现行构建为 75 条 schema 叶子（缺 Codex 分支 `gaming demo`）、MCP 仍 36/64（28 写，已用新构建复跑）、静态 `func Test` 86 个；§4.2 示例测试计数（如 stereo-viewer 23 JVM）对应 Codex 审计分支快照，本 worktree 快照计数较小（如 stereo-viewer 12 JVM）。合入后按 §5.7 以本仓 `spacepro schema --json` 重新校准。

---

## 0. 系统基线（所有「已验证」结论的锚点）

| 项 | 基线值 | 证据 |
| --- | --- | --- |
| 系统版本 | PICO OS `6.3.0`；`ro.pui.build.version=6.3.0`；OTA 标签 `6.3.0-202611281415-RELEASE-user-swan-b19009`；`ro.build.display.id=6.3.0` | `docs/CONTROLLER_COMPAT_MATRIX.md:3-5`、`docs/BUG_REPORTS.md:16-19`（2026-12-04 只读 `getprop` 复核） |
| Android / 内核 | Android 16（SDK 36）；内核 `6.12.58-android16-6-maybe-dirty-4k`；SELinux Enforcing；`ro.debuggable=0`；`ro.boot.flash.locked=1` | `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:3`、`docs/CONTROLLER_COMPAT_MATRIX.md:363` |
| 芯片 / 内存 | `ro.soc.model=SM8850P`（骁龙至尊空间处理器，3nm，Oryon + Adreno 840，Vulkan 1.4）+ 自研 PICO Luna 协处理器；16 GB LPDDR5X（`MemTotal≈15.0 GiB`） | `docs/SM8850P_OFFLINE_BENCHMARKS.md:3-16`、`docs/official/LAUNCH_PUBLIC_FACTS.md:37-40` |
| 区域 / GMS | 中国大陆零售固件无 GMS（`spacepro offline probe --json` 报 `gms=false`）；ML Kit/Play 服务类能力静默失败 | `docs/BUG_REPORTS.md:65`（BUG-2026-017）、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md:3` |
| 关键运行时包 | `com.pico.xr.openxr_runtime` 2.2.0；`com.pico.spatial.runtime` `6.3.0.0-rls.2026112601`（APEX）；`com.pico.mrservice` 1.2.0；`com.pico.guardian` 3.1.0；WebSpatial 运行时 `com.picoxr.webapp.runtime`（Chromium M138）；PICO Connect 助手 `com.picovr.picostreamassistant` 20.6.7；原生投屏 `com.pvr.picocast` 1.7.1（端口 3342） | `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:32-37,128-132`、`docs/BUG_REPORTS.md:19` |
| 官方配套版本门槛 | PICO 互联 Space Pro 桌面端 20.6.7 要求 **PICO OS V6.3.0 及以上**；PICO Unity Spatial Plugin v6.3.0、Spatial SDK BOM `6.3.4`、`@picoxr/pico-cli@1.0.0`、`@webspatial/react-sdk@2.0.0` | `docs/official/LAUNCH_PUBLIC_FACTS.md:75,109-116`、`docs/SPATIAL_DEV_ROUTES.md:3-10,51` |

可复跑的只读复核命令（均在仓文档中有输出记录）：

```bash
adb shell getprop ro.pui.build.version          # 期望 6.3.0
adb shell /system_ext/bin/SensorTest getcaminfo # 12 相机 + 1 dToF + DP_IN 拓扑
spacepro xr openxr-probe                        # 170 项运行时扩展与权限
spacepro system sensors --imu                   # 相机拓扑 + 1 秒头部 IMU
bash scripts/controller-matrix-check.sh          # 输入节点与 VID:PID 匹配（只读）
spacepro mcp tools --allow-write                # 64 个 MCP 工具；默认仅 36 个只读
```

---

## 1. 第一层：硬件与传感器

官方公开规格总表见 `docs/official/LAUNCH_PUBLIC_FACTS.md:34-67`（逐条附官网 URL，核验日 2026-12-04）；真机拓扑与权限实测见 `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`。

### 1.1 传感器总拓扑（官方 13 路口径 × 真机 SensorTest 实测）

| 能力 | OS 6.3 可用性 | 权限 / 门禁 | 我们的使用（路径） | 缺口 |
| --- | --- | --- | --- | --- |
| 6DoF 定位相机 ×6（四角 OmniVision `OG0VE1B` 640×480 全局快门 + 侧向 `OG01A1B` 1280×1024 ×2） | **已验证**：`SensorTest getcaminfo` 逐模块读出 moduleId/型号/分辨率，`RET:0` | 系统定位栈内部使用；应用经 OpenXR/Spatial Tracking 取位姿，不直接开相机 | `spacepro system sensors` 解析同一输出（`internal/system/root_sensors.go:179-233`）；`examples/controller-tracker-harness/` 消费 6DoF 位姿 | 相机原始帧不对第三方开放；定位质量/漂移无长稳数据，**待实测** |
| 眼动追踪相机 ×4（OmniVision `OV02C1B`，左右眼各 2，640×480/672×600，红外） | **已验证**（硬件节点 + 扩展 + 权限矩阵）：`ET_TL/TR/BL/BR` 四逻辑 key；运行时导出 `XR_PICO_eye_tracking`、`XR_PICO_eye_tracker`、`XR_EXT_eye_gaze_interaction`、`XR_META_foveation_eye_tracked` | `com.picovr.permission.EYE_TRACKING`（`dangerous`）；注视点渲染另需 `com.pico.xrpermission.ETFR`（`dangerous`）；Shared Space 由系统 InteractionKit 自动映射眼手捏合、免申请 | HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/spatial/PicoSpatialTrackingBridge.kt:15,93,205-221`（`EyeTrackingProvider` 真实启动）；NetSight `netsight-mr/android/app/src/main/kotlin/dev/netsight/mr/spatial/SpatialTrackingController.kt:12,356`；GazeDrop `gazedrop-xr/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/StageTracking.kt:104-111`（`confirmedByEyes` 定义于 :104、眼动 Provider 调用在 :111）；Neon Manifest 声明 `EYE_TRACKING`（`neon-coaster-xr/android/app/src/main/AndroidManifest.xml`） | 眼动数据在自研应用里的真实消费闭环未验收：NetSight 当前 PR 分支 Manifest 被删权限后 `runCatching` 静默降级头射线（`docs/handoff/GAPS_own-apps.md:64`，OA-02）；HoloVoice 凝视钉锚算出但渲染未接线（同册 OA-15，`docs/handoff/GAPS_own-apps.md:250-262`）；眼动校准/精度**待实测** |
| 彩色透视相机 ×2（`RGB_LEFT/RIGHT`，主通路 2720×3056，虚流 FHD/UHD 至 8192×6144） | **已验证**（相机流与 VST 扩展）：`XR_FB_passthrough`、`XR_PICO_passthrough`、`XR_PICO_camera_image`、`XR_PICO_light_estimation` 等在 170 项扩展内；服务 `pxrseethroughservice` + `com.pico.mrservice` 1.2.0 | 直接控制 VST 底层开关需 `com.pico.mrservice.CONTROL_VST`（`signature`，仅系统签名）；场景/网格数据需 `com.picovr.permission.SPATIAL_DATA`（`dangerous`） | Neon Coaster MR 座舱用 WebXR `immersive-ar` + alpha 透明清屏实现透视模式（`neon-coaster-xr/game/src/core/gameEngine.ts`，Digest 记录见 `DIGEST_repos.md:180`）；HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/spatial/CameraFaceTrackSession.kt:58-128` 走 Camera2 选人脸检测相机；kit `cast camera` 以 scrcpy `--video-source=camera` 取 VST 物理相机（`internal/cast/cast.go:414-440`） | 第三方 Camera2 能否在 VST 相机上拿到 `STATISTICS_FACES` 关键点/精度无真机证据（T39，`docs/handoff/MASTER_BACKLOG.md:45`）；NetSight 旗舰 MR 透视舞台在当前 PR 分支成死代码（OA-02）；`XR_ANDROID_passthrough_camera_state` 不在导出列表（`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:45`） |
| dToF 激光深度 ×1（Sony `IMX611`，`TOF1`，672×1200/672×600，配 `libDeskewDToF.pxr.so`） | **已验证**（硬件 + 扩展字符串）：`XR_META_environment_depth`、`XR_FB_triangle_mesh`、`XR_EXT_spatial_mesh_tracking`、`XR_EXT_spatial_plane_tracking`、`XR_PICO_spatial_mesh/plane/sensing/scene_capture` | `SPATIAL_DATA`（`dangerous`）；Sense Pack `MeshTrackingManager`/`PlaneTrackingManager`/`WorldTrackingManager`（每应用本地最多 1024 锚点，`docs/SPATIAL_DEV_ROUTES.md:59`） | `examples/spatial-measure/`（包 `dev.spacepro.measure`）用 `PlaneTrackingManager` + 射线-索引三角形求交做米制测距，JVM 18 测试 + androidTest 合成平面通过、真机后台 runner 有 1m 平面输出记录（`DIGEST_repos.md:97`）；HoloVoice `PicoWorldAnchorBridge` 调 `WorldTrackingManager.createAnchor`（`DIGEST_repos.md:135`） | 没有任何产品应用直接消费 dToF 深度图/置信度；点尺当前仅平面射线，OA-21 要求升级官方深度（SpatialML `getDepthMap` 128×160）+ 实物标尺误差表，**待实测**（`docs/handoff/GAPS_own-apps.md:332-345`） |
| 面部追踪（官方 2 路面部 DoF 相机 + `XR_BD_facial_simulation`，非 `XR_FB_face_tracking2`） | **已验证**（扩展与权限存在）：`XR_BD_facial_simulation`；权限 `com.picovr.permission.FACE_TRACKING`（`dangerous`） | `FACE_TRACKING` | 无应用调用 XR 面部模拟；HoloVoice 实际用 Camera2 `STATISTICS_FACES`（bounds + 左右眼/嘴，`holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/spatial/CameraFaceTrackSession.kt:174`）+ 自研 `LipMotionVadCorrelator` | 宣传材料（`holovoice-xr/README.md:55,61` 架构图）曾称 Camera2/SpatialML Cranium + jawOpen blendshape，实际代码为 Camera2 `STATISTICS_FACES` + 自研 `LipMotionVadCorrelator`、未调用 SpatialML，需按 T39 真机核实或改口径（`docs/handoff/GAPS_own-apps.md:253,257` OA-15、`docs/handoff/MASTER_BACKLOG.md:45` T39） |
| 头部 IMU（双 IMU 标定程序 `calib_imu_intr_extr` 佐证双 IMU 内外参） | **已验证**：`/system_ext/bin/SensorTest headimu 1` 输出 `testHeadImu success`（`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:77`）；输入节点另有 `angle_sensor`（`/dev/input/event4`，`docs/CONTROLLER_COMPAT_MATRIX.md:60`） | shell 只读可用；应用经 HMD 位姿间接消费 | HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/spatial/PicoSpatialTrackingBridge.kt:177` `HMDTrackingProvider` + `SpatialAnchorEngine` 按 `SENSOR_TIMESTAMP` 插值；NetSight `netsight-mr/android/app/src/main/kotlin/dev/netsight/mr/spatial/SpatialTrackingController.kt:355`；所有 OpenXR/WebXR 应用隐式使用 | 无应用直接读 Android `SensorManager` 原始 IMU；高频采样率/噪声基线未测 |
| 麦克风 ×4（官方规格「4 个麦克风，支持空间音频录制」）；音频 48 kHz 双声道，`STREAM_MUSIC` Max=15，路由含 speaker/`digital_dock`/`remote_submix` | **已验证**（规格 + `dumpsys audio` 路由）；官方规格见 `docs/official/LAUNCH_PUBLIC_FACTS.md:55`；路由实测见 `DIGEST_antigravity.md:378` | 运行时 `android.permission.RECORD_AUDIO`（dangerous）+ 前台服务 `FOREGROUND_SERVICE_MICROPHONE`；HoloVoice Manifest 已声明且设备快照显示权限 granted（`docs/handoff/GAPS_own-apps.md:260`） | HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/audio/PcmAudioStreamer.kt:8`（`AudioRecord`）、`holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/audio/HoloVoiceAudioService.kt`（麦克风前台服务），AudioRecord 按 UNPROCESSED→CAMCORDER→MIC 级联（`DIGEST_repos.md:137`）；`spacepro captions enroll --capture-mic` 可实时采声纹（MCP 工具描述，2026-12-04 复跑 `spacepro mcp tools --allow-write`） | PICO Connect 重连会抢默认麦克风并硬件静音外接 USB 麦（ps_server `changeDefaultMic` 实证，`docs/PITFALLS_AND_HARDWARE_BUGS.md` §1.2）；抢麦长稳与真人通话验收未闭环（OA-18/T34）；scrcpy 音频转发残留会致外放无声（BUG-2026-010，`docs/BUG_REPORTS.md:58`） |
| 扬声器 / 空间音频输出（立体声扬声器；系统 Spatial Audio ECS） | **已验证**（硬件 + SDK API 与示例） | 普通音频无需特殊权限；空间音频经 Spatial SDK `AudioResource`/`AmbisonicsType` | WordSpace `wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/spatial/SpatialAudioCuePlayer.kt:1-40`（`AudioResource.load` + `LocalAudioEffectPlayer`，失败回退系统音）；WordSpace 单词发音走系统 TTS（见 §2）；Neon/Meme 全程序化 Web Audio；HoloVoice/NetSight 有音效与触觉 | 空间音频（Ambisonics）在自研产品中仅 WordSpace 提示音用到 `AmbisonicsType.NONE`；官方 SpatialAudio 样例未产品化 |
| 接近/佩戴传感器（`mProximityPositive`） | **已验证**（CLI 读取并驱动佩戴守护） | 只读 | `spacepro mac keepawake --follow-wear` 轮询头显佩戴态并 hold `caffeinate`/管理 LaunchAgent `local.spacepro.wear-guard`（`README.md:140`、`internal/mac/keepawake_service.go`） | 佩戴事件精度/延迟未做专项实测 |
| IPD 电动调节（58–72 mm 自动连续；实测标定曲线 ~56.89–73.73 mm） | **已验证**：`ipdclient_test getcalidata` 输出 `Device is calibrated!` 与 18 组 ADC↔POSITION 映射（`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:78`） | `setmotor*` 类命令有副作用，只读巡检禁用 | 无应用直接控制；眼动对焦/ETFR 依赖该标定 | 应用层无 IPD API 需求；严禁随意执行 `setipdtestmode` 等 |
| Wi-Fi（Wi-Fi 6E/7，2×2 MIMO，三频段 2.4/5/6 GHz，6 GHz 受地区法规）；蓝牙（含 BLE channel sounding）；USB-C（计算盒 100 W 充电、USB Host OTG） | **已验证**（`wireless status` 解析 MLO 频段/PHY；USB 协商 10 Gb/s；`android.hardware.usb.host` 已核验） | 网络权限普通；无线调试需开发者模式 | `internal/adb/wifi.go`（MLO 解析）、`scripts/install-tailscale-apk.sh`、`scripts/install-flclash-apk.sh`；游戏外设 OTG 见 §1.3 | 现 AP 无 6 GHz、主链路曾落 2.4G/ch149 零吞吐（T31）；WiFi7 6GHz 串流基准**待实测** |

### 1.2 控制器与追踪器

| 能力 | OS 6.3 可用性 | 权限 / 门禁 | 我们的使用（路径） | 缺口 |
| --- | --- | --- | --- | --- |
| PICO 空间手柄（无灯环 6DoF，单只 ¥699，非标配假设） | **已验证节点**（2026-12-04 04:14–04:18 只读 `getevent`/`dumpsys input`）：`/dev/input/event5`、`event6` 两个 `pico-virtual-input-1-*`（`bus=0x0006 vendor=0xffff product=0x0001`，Classes `KEYBOARD/TOUCH/CURSOR/TOUCH_MT`，**非 GAMEPAD**）；`event7` `pvr-virtual-input-0` 含 `DPAD/GAMEPAD`；触觉节点 `event3 qcom-hv-haptics` 带 `FF_RUMBLE/PERIODIC/CONSTANT/CUSTOM/GAIN`（`docs/CONTROLLER_COMPAT_MATRIX.md:40,57-59,367`） | 经 OpenXR/Spatial Tracking 访问，无需 Android 危险权限；OpenXR Loader 权限 `org.khronos.openxr.permission.OPENXR`（`normal`，`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:56`） | 最深验收台 `examples/controller-tracker-harness/`（包 `dev.spacepro.trackerharness`，约 4,300 行 Kotlin：位姿/按键/模拟量滞回/电量/五层输入降级，已装机）；HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/spatial/PicoSpatialTrackingBridge.kt:12-14,223-245`；NetSight `netsight-mr/android/app/src/main/kotlin/dev/netsight/mr/spatial/SpatialTrackingController.kt:11,376`；GazeDrop `gazedrop-xr/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/StageTracking.kt:6-7,34-52`；WordSpace `wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/spatial/SpatialHapticFeedback.kt`（捏合脉冲 18ms/180Hz 等三档）；Neon `neon-coaster-xr/game/src/core/xrInput.ts`（双控制器射线、select/squeeze） | 手柄物理配对后的逐键/摇杆/扳机/触觉 75–450Hz/延迟/断连**全部待硬件窗口实测**（T28；矩阵行为列均为预填预期，`docs/CONTROLLER_COMPAT_MATRIX.md:14-18,40`）；Y/B 默认系统 Back，须 `OnBackInvokedCallback` 拦截（`docs/CONTROLLERS_AND_TRACKERS.md:23,80`） |
| HyperSense 宽频 LRA 触觉（官方口径 50–500 Hz，支持 PCM/.phf） | **文档 + 节点已验证**：频率规格见 `docs/CONTROLLERS_AND_TRACKERS.md:24,237-260`；系统触觉节点能力位当天实测（上表） | `xrApplyHapticFeedback` / `SpatialHandControllerHaptic` | harness 触觉台（75/170/300/450 预设 + 扫频 + 急停 + ZeroHoverBuzz 锁）；WordSpace 三档刻意脉冲；NetSight `audio/TacticalSfxEngine.kt` + 触觉（`DIGEST_repos.md:161`） | Neon 全仓无 `hapticActuators` 调用（`DIGEST_repos.md:192`）；Meme 仅规划 `haptics.mjs`（`meme-museum-xr/docs/TECH_NOTES.md:301`）；真实手感/频段归档**待实测** |
| PICO 体感追踪器 Motion Tracker（脚踝双装 + 腰部版；9 轴 IMU + 12 IR LED；2.4 GHz 私有协议 200 Hz；14/24 关节；官方称端到端 ~20 ms、偏差 <5 cm） | **仅文档**（官方规格，`docs/CONTROLLERS_AND_TRACKERS.md:31-41`）＋扩展字符串已验证（`XR_EXT_body_tracking`、`XR_BD_body_tracking`、`XR_PICO_body_tracking2`、`XR_BD_motion_tracker`，`docs/CONTROLLERS_AND_TRACKERS.md:53`）；2026-12-04 输入节点表 8 个 EventHub 中无 tracker | 经 PICO 体感追踪器 App 配对；OpenXR body tracking 扩展；非标准 Android HID | `examples/controller-tracker-harness/` 含 BodyTracking 24 关节 + MotionTracker 3 节点 HUD、跳变/磁干扰预警、5 秒校准（`DIGEST_repos.md:99`）；`spacepro xr input-probe` 包装探测 | 硬件 12-04 到货但真机零实测：配对、5 秒校准、漂移、200Hz、腰部 3 点、SteamVR 透传均**待实测**（T28，`docs/handoff/MASTER_BACKLOG.md:34`） |
| 第三方主机手柄：PS5 DualSense `054c:0ce6`/Edge `054c:0df2`、PS4 族、Switch Pro `057e:2009`、Joy-Con `057e:2006/2007`、Xbox 族 `045e:02ea/0b12` 等 | **固件内置已核验**（内核 config + keylayout 文件真机列举：`CONFIG_HID_PLAYSTATION=y`、`CONFIG_PLAYSTATION_FF=y`、`CONFIG_JOYSTICK_XPAD=y`；`Vendor_054c_Product_0ce6.kl`、`Vendor_057e_Product_2009.kl`、`045e` 共 10 个 kl 等）；**物理连接行为待实测** | 蓝牙 HID 或 USB-C OTG（`android.hardware.usb.host` 已核验）；标准 Android InputDevice / 游戏客户端 | `spacepro gaming controller-check`（HID/音频劫持/Switch SSR 卡顿检测，`internal/gaming/gaming.go`）；`scripts/install-gaming-apks.sh` 装 Chiaki/chiaki-ng/Artemis/Moonlight/better-xcloud/ALVR/WiVRn 并校验 SHA；`docs/PLAYSTATION_AND_BEYOND_VISION.md` | 用户自有 2×PS5、2×Switch、1×Xbox 从未在头显完成物理配对验收（`docs/CONTROLLER_COMPAT_MATRIX.md:16-18`）；DualSense 自适应扳机/陀螺仪、Switch HD Rumble/IMU、Xbox 震动均**待实测**；PSVR2 Sense 无法在通用 Android 上得到 6DoF（同册 §1.1） |
| UVC 采集（MS2130 等 USB 视频采集卡；USB3 YUY2 vs USB2 MJPEG） | **工具检测已实现**，设备侧 UVC 能力在 `offline probe` 清单 | USB Host；UVC 设备 | `spacepro gaming uvc-check`；`spacepro offline probe` 探 UVC/AX88179/NCM | 采集卡真机帧率/色彩**待实测**（`docs/PITFALLS_AND_HARDWARE_BUGS.md` MS2130 坑节） |

### 1.3 拓展坞与外接视频输入

两条路径必须分开（`docs/DOCK_AND_DISPLAY_GUIDE.md:10-19`）：路径 A 坞外部视频输入（DP/HDMI/全功能 C → 系统相机 HAL 的 `DP_IN0`/`DP_IN1` 虚流，`SensorTest getcaminfo` 实测列出 `2880×1080` 至 `11520×2160` 模式，`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:97`）；路径 B PICO 互联桌面虚拟屏（编码后经 USB/Wi-Fi 到 `RemoteDisplay`）。

| 接口 / 能力 | OS 6.3 可用性 | 权限 / 门禁 | 我们的使用（路径） | 缺口 |
| --- | --- | --- | --- | --- |
| 官方 PICO 互联扩展坞：DP IN / HDMI IN / USB-C IN 三路 + 实体切换，官方口径最高 4K90、P3、10-bit、HDR10，可给计算盒充电 | **仅文档**（官方产品页/互联页/发布会；坞预计 2027 年初发货，价格/规格页未公布，`docs/official/LAUNCH_PUBLIC_FACTS.md:144-153`、`docs/DOCK_AND_DISPLAY_GUIDE.md:23-28`） | 物理接线；`DP_IN*` 由 `com.picovr.picostreamassistant` 订阅 | `spacepro xr dock-status` 读 DP_IN0/DP_IN1（MCP 工具 `spacepro_xr_dock_status`）；`docs/DOCK_AND_DISPLAY_GUIDE.md` 含接线矩阵与诊断命令 | 本机已有一台坞并完成只读测量，但 DP IN 与 USB-C 原生 DP Alt 视频**待实测**（矩阵 B4/B5/B9/B11，`docs/DOCK_AND_DISPLAY_GUIDE.md:84-86`、T30） |
| HDMI IN 实测上限 | **已验证（受限）**：Mac HDMI 2.1 → 坞 HDMI，macOS 读到 3840×2160@29.999 Hz/HDR；4K 仅 25/30 Hz；EDID 标示 TMDS 340 MHz（HDMI 1.4 画像）、无 FRL；4K60 未达成 | — | 证据台账 `docs/DOCK_AND_DISPLAY_GUIDE.md:99-112`、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` | 不能据此判定坞硬件就是 HDMI 1.4（EDID 透传/线/源设置未闭环）；PS5 等 HDMI 2.1 源对照**待实测** |
| USB-C 档 | **已验证（与预期不同）**：切到 USB-C 档后 USB 协商 10 Gb/s，重建三块 3840×2160@90 `PICO Streaming Display`（路径 B）；Mac 无 DP EDID、HPD 低、活动通道 0——本次未走原生 DP Alt 视频（`docs/DOCK_AND_DISPLAY_GUIDE.md:114-128`） | — | `spacepro mac display-check --stream-status` 关联显示器与编码器日志（`README.md:139`） | 原生 C 口视频能力、USB 数据与 DP 视频是否互斥**待实测**；官方反馈问题已列 |
| PICO 互联虚拟屏（最多 3 个电脑桌面、4K 虚拟显示、键鼠跨屏；无线码率官方最高 600 Mbps、有线 1000 Mbps） | **已验证但有缺陷**：三块 4K90 虚拟屏可枚举；第三屏编码/订阅异常，「添加屏幕」第四屏约 2s 返回 `-1`（BUG-2026-001，`docs/BUG_REPORTS.md:49,87`）；实测一路 67.8 fps/144 主动丢帧、另一路 2.51 fps（`docs/DOCK_AND_DISPLAY_GUIDE.md:130-140`） | PICO Connect 20.6.7（要求 OS ≥6.3.0）；macOS 本地网络 TCC | cast/OBS 链路消费 3342 FLV（§3.4）；`scripts/` 三屏复测卡 `examples/display-cadence/index.html` | 第三虚拟屏根因（硬配额 vs 缺陷）未闭环，已发售后待回复（T32）；60fps PDC HubService 路线试验待授权窗口（T29） |

---

## 2. 第二层：OS / SDK API

开发路线总览（版本与选型）见 `docs/SPATIAL_DEV_ROUTES.md:6-11`；官方 SDK/工具清单与 URL 见 `docs/official/LAUNCH_PUBLIC_FACTS.md:103-121`。

### 2.1 PICO Spatial SDK（Kotlin / Spatial Compose，BOM 6.3.4）

| API 域 | OS 6.3 可用性 | 权限 / 门禁 | 我们的使用（路径） | 缺口 |
| --- | --- | --- | --- | --- |
| 空间容器三形态：`Form.Planar`（平面窗 style=1）、`Form.Volumetric`（体积盒 style=2，声明宽高深）、`Stage`（Full Space，style 1 Mixed/2 Progressive/3 Full，米制原点在脚底） | **已验证**（SDK 文档 + 多应用编译/装机）：模板与全部自研 Kotlin 应用 Manifest 均声明 `pico.spatial.windowcontainer.*` 元数据；6.3.4 起实验 API 必须加 `<meta-data android:name="pico.spatial.use_experimental_api" android:value="1"/>`（`docs/SPATIAL_DEV_ROUTES.md:64-69`） | Shared Space 平面/体积窗无需追踪权限；Sense/Tracking 核心 API 要求在 `Stage` 内（`@RequiredFullSpace`） | 五款 Kotlin 应用全部使用：GazeDrop（`gazedrop-xr/android/app/src/main/AndroidManifest.xml` 容器元数据 + `gazedrop-xr/android/app/src/main/kotlin/dev/gazedrop/xr/GazeDropSpatialApp.kt:50` 注册 Sophon Stage）；HoloVoice 三容器（主 HUD/纪要窗/MR Stage，`DIGEST_repos.md:138`）；NetSight main 三容器（HUD 940×620、视频窗 720×460、`NetSightMRStage`，`DIGEST_repos.md:161`）；WordSpace 主窗+单词详情窗+统计板窗+Subwindow（`wordspace-xr/app/src/main/kotlin/.../ui/`）；Neon 壳 1360×820dp 容器（`DIGEST_repos.md:184`）；示例 `examples/spatial-compose-kotlin/` | 真机空间合成器有两个已记录坑：Spatial Compose 内嵌裸 WebView 被置 `INVISIBLE` 致 0 FPS 黑屏（BUG-2026-005，`docs/BUG_REPORTS.md:53`，模板 `SpatialVisibleWebView` 见 `docs/PITFALLS_AND_HARDWARE_BUGS.md` §3.6）；WebSpatial manifest 缓存需 force-stop 运行时（BUG-2026-009，`docs/BUG_REPORTS.md:57`） |
| Spatial UI / Cloud Crystal（`com.pico.spatial.ui:foundation/platform/design`：`PicoTheme`、`TitleBar`、`TabBar`、`Subwindow`、`SpatialView`、`SpatialModelView`、`Modifier.backgroundMaterial`） | **已验证**（编译 + 多应用 UI 测试/截图） | 无 | `examples/spatial-compose-kotlin/app/src/main/kotlin/.../SpatialTokens.kt`（111 行令牌源头：60dp 热区/16dp 间距/同心圆角/近白玻璃）；WordSpace 复用同一令牌体系（`wordspace-xr/README.md`、`wordspace-xr/docs/SPEC.md:8-10`）；HoloVoice PR 浅色主题 `ui/HoloVoiceTheme.kt`（`DIGEST_repos.md:138`）；NetSight 双主题 | 统一白色 liquid-glass 设计系统尚未跨仓落地（T14/W11）；已发布 APK 多为旧深色态 |
| Sense Pack（任务所称 SenseKit）：`com.pico.spatial.sense:sense` — `WorldTrackingManager`（≤1024 锚点）、`MeshTrackingManager`、`PlaneTrackingManager`、`PICOKeyboardTrackingManager` | **已验证（SDK + 部分真机）**：模块坐标与 API 见 `docs/SPATIAL_DEV_ROUTES.md:59`；平面测距示例真机跑通（§1.1） | `SPATIAL_DATA`（dangerous）+ Full Space | `examples/spatial-measure/`（平面）；HoloVoice `spatial/PicoWorldAnchorBridge`（锚点创建）；NetSight `spatial/SpatialTrackingController.kt`（WorldAnchor 采集）；`examples/tracing-table/`（三点标定 + 锚点失效条件，`DIGEST_repos.md:98`） | HoloVoice 锚点 UUID 只存 state、UI 不绑定（OA-15，`docs/handoff/GAPS_own-apps.md:253`）；NetSight 世界锚点仅采集、Stage 未渲染世界标记/锚定视频，PR 分支三容器成死代码（`docs/handoff/MASTER_BACKLOG.md:47` T41、`docs/handoff/GAPS_own-apps.md:60-64` OA-02）；Mesh 语义/键盘追踪无产品使用 |
| Tracking Pack（任务所称 TrackingKit）：`com.pico.spatial.tracking:tracking` — `HMDTrackingProvider`、`ControllerTrackingProvider`、`HandTrackingProvider`（26 关节）、`EyeTrackingProvider` | **已验证（SDK + 扩展 + 权限矩阵）**：`docs/SPATIAL_DEV_ROUTES.md:60`、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:58-60` | 分别需 `HAND_TRACKING`/`EYE_TRACKING`（dangerous）；Shared Space 普通点击交互由 InteractionKit 兜底免权限（`docs/CONTROLLERS_AND_TRACKERS.md:117`） | 见 §1.1/§1.2 各路径；`examples/controller-tracker-harness/` 是最全消费方；WordSpace 仅用 `LocalHandControllerHaptic` 与系统捏合 | 权限声明与 Provider 引用不一致会静默降级（NetSight PR 分支，OA-02 补做方案要求加 CI 规则）；眼/手数据真机精度未验收 |
| SpatialML / SecureMR（`com.pico.spatial.ml:securemr`、`readback`；`.tflite` LiteRT 走 NPU/QNN；Secure Mode 沙箱帧不出域；Readback 张量回读） | **文档 + 探针/示例级验证**：路线与 C#/Kotlin 用法见 `docs/SPATIAL_DEV_ROUTES.md:39-45,61`；运行时扩展 `XR_PICO_secure_mixed_reality`/`XR_PICO_readback_tensor_*` 在 170 项内（`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:50`）；`spacepro xr spatialml` 包装 `pico-cli spatialml doctor/model/pipeline/onboard/setup` | 相机/张量沙箱权限随 Spatial SDK；`pico-cli spatialml pipeline install` 拉 Pipeline Zoo | `examples/spatialml-litert/`（Python 管线校验器 114 行 `--self-test` 绿 + Kotlin 片段，非完整 Gradle 工程，`DIGEST_repos.md:102`）；`examples/stereo-viewer/` 用 LiteRT 1.4.2 跑 MiDaS Small 256（权重 SHA-256 钉死）做单目估深并真机测帧（`DIGEST_repos.md:93`）；`spacepro xr spatialml` | 六个产品应用**均未真正调用 SpatialML 视觉**：HoloVoice 用 Camera2+自研算法（OA-15/T39），NetSight 检测 hook 是空 stub（`netsight-mr/android/app/src/main/kotlin/dev/netsight/mr/spatial/SpatialTrackingController.kt:60-64`）；示例缺完整编译/真机证据；NPU 基准结果模板待实测（`docs/SM8850P_OFFLINE_BENCHMARKS.md`） |
| 资产/渲染：Core ECS（Entity/Transform/Model/Collision/SceneCapture/DynamicShadow；glTF/USD/FBX/3DGS）、资产打包插件 `com.pico.spatial.tools` 6.3.0（`.usda→*.bundle`） | **文档 + 示例构建验证** | 无 | `examples/spatial-compose-kotlin/`、`examples/unity-spatial/`（配方）；Neon 用 Web 端 Three.js 而非原生 ECS；Meme 自带极简 GLB 加载器 | 全仓无跟踪 `.blend` 源、无共享材质/灯光库（T19/T48） |

### 2.2 OpenXR（原生 C++ / Unity）

| 能力 | OS 6.3 可用性 | 权限 / 门禁 | 我们的使用（路径） | 缺口 |
| --- | --- | --- | --- | --- |
| OpenXR Loader 与运行时 | **已验证**：`/vendor/etc/openxr/1/active_runtime.json` → `libopenxr_forwardloader.so` → `XRRuntime.apk`（`libpxrruntime.so` 提取 **170** 项扩展；`libpxrplugin.so` 82、`libpxrcompositor.so` 217） | `org.khronos.openxr.permission.OPENXR`（normal） | `scripts/spacepro-openxr-probe.sh`、`examples/openxr-native/openxr_probe.cpp`（77 行扩展清单）、`spacepro xr openxr-probe`；Unity 路线 `examples/unity-spatial/`（PICO Unity SDK `com.bytedance.pico.xr` 6.3.2 + SpatialAdapter 6.3.0，`docs/SPATIAL_DEV_ROUTES.md:8,17-19`） | `openxr-native` 示例把带 `main()` 的程序编成 SHARED 库、无 NDK loader/Activity，不能直接产 APK（`DIGEST_repos.md:102`）；Unity 工程本机无 Unity 环境未构建 |
| 扩展六类覆盖 | **已验证字符串清单**：VST 彩透/相机、Guardian 边界、dToF/网格/平面、锚点/物体追踪、手/眼/脸/全身、SpatialML/渲染调优（72–90Hz、SpaceWarp、自适应分辨率、眼动 Foveation） | 各类对应 dangerous 权限（见 §1） | 探测输出固化在 `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:43-50` 与 `docs/CONTROLLERS_AND_TRACKERS.md:49-56` | 扩展字符串存在 ≠ 所有入口在零售运行时可成功调用；需按 `xrEnumerateInstanceExtensionProperties` 与真机会话逐项复核（harness 待硬件窗口） |
| 安全边界 Guardian | **已验证**：`XR_PICO_boundary`/`XR_PICO_virtual_boundary` 等 + `XRGuardianService` 3.1.0 + `libsafetyareadetect.pxr.so`/`libguardian_mesh_provider.so` | `SPATIAL_DATA` | 无应用直接调边界 API；harness 做输入降级 | 边界/网格安全数据未进产品 |

### 2.3 WebXR / WebSpatial（Chromium M138 共享内核）

| 能力 | OS 6.3 可用性 | 权限 / 门禁 | 我们的使用（路径） | 缺口 |
| --- | --- | --- | --- | --- |
| WebXR `immersive-vr`、`immersive-ar`、alpha/additive 透视、`hand-tracking`、`plane-detection`、`hit-test`、`anchors`、`layers`、控制器 Profile | **仅文档（官方文档清单）+ 桌面/构建验证**：`docs/SPATIAL_DEV_ROUTES.md:129-131` 引官方 Web 文档；内核版本与运行时包已实测（§0） | 浏览器会话权限模型；眼手 `transient-pointer` 与全身追踪**规划后续 OTA 补齐**（截至 6.3.0，`docs/CONTROLLERS_AND_TRACKERS.md:233`）；WebXR 会话内暂不支持 WebGPU；`depth-sensing` 未在官方已实现模块清单 | Neon Coaster `game/src/core/gameEngine.ts`（session optionalFeatures 含 hand-tracking、VR/AR 切换、MR 透明清屏）+ `xrInput.ts`；Meme `meme-museum-xr/web/scene.mjs:145,761-762`（`requestSession('immersive-vr',{optionalFeatures:['hand-tracking']})`，行号对应 pinned commit `ecc4a46`；工作树有并行未提交改动，调用已移至 :952）与 `meme-museum-xr/web/app.mjs:640-656`（XR 按钮/Android 桥 handoff，同对 `ecc4a46`）；示例 `examples/webxr-webspatial/`（三级 reference space 回退）、`examples/orbit-courier/`（WebXR 星图）、Codex 新示例 `examples/echo-garden/`、`examples/perspective-postcards/` | 所有 WebXR 作品均无双目 90Hz 头显帧时间证据（Neon 仅桌面 60fps 与普通窗口 84 回调/s，`DIGEST_repos.md:190,185`）；Neon 沉浸 VR 实际靠 WebView 壳跳 PICO Browser 访问 loopback，二次授权脆弱（`DIGEST_repos.md:193`）；Meme 仅 M1 Web 核心，Android/WebXR 打包在后续里程碑（`meme-museum-xr/README.md:8-14`） |
| WebSpatial 运行时 + `@webspatial/react-sdk@2.0.0`（空间 CSS `--xr-back`/`--xr-background-material`、`<Model>`/`<Reality>`、多窗口 `initScene`、`app.webmanifest` 的 `xr_main_scene`） | **已验证（运行时包 + Playwright 4/4 + 真机直拉记录）**：`examples/webspatial-react/` Playwright 4 测试绿（多窗口 IndexedDB 等，`DIGEST_repos.md:101`）；`pico-cli url launch --manifest-url` 真机拉起路径见 `docs/SPATIAL_DEV_ROUTES.md:119-123`；BUG-2026-009 记录 manifest 缓存行为 | 无特殊 Android 权限；manifest 键必须 snake_case | `examples/webspatial-react/`（liquid-glass 旗舰 starter）；HoloVoice `web/src/components/SpatialStage.tsx`（Reality/Entity 3D 信标）；GazeDrop Web 伴侣 PWA manifest 含 `xr_main_scene`（`DIGEST_repos.md:123`）；Neon/Meme 复用 Three.js 但未用 WebSpatial 组件 | WebSpatial 四个上游公开缺陷（#1340/#1325/#1286/#1209）有规避模板（BUG-2026-016，`docs/BUG_REPORTS.md:64`）；无头显实测记录的 starter 仍缺设备证据 |
| PICO Browser / 系统 WebView / Web App Runtime 三共享 Chromium | **已验证**：`com.picoxr.browser` v5.0.0、WebView 为系统 Chromium；三者可独立更新（`docs/SPATIAL_DEV_ROUTES.md:80`、`DIGEST_antigravity.md:379`） | WebView 中 WebXR 能力不全，需 handoff 到 PICO Browser（`meme-museum-xr/docs/TECH_NOTES.md:17`） | Neon/Meme/EchoGarden 的 Android 壳均按 `com.picoxr.browser`/`com.pico.browser`/`com.pvr.picobrowser` 解析跳转；`examples/echo-garden` WebView 壳有 smoke 输出 `ECHO_GARDEN_WEBVIEW_OK`（`DIGEST_repos.md:95`） | Spatial 容器内 WebView 可见性 bug（BUG-005）需 `SpatialVisibleWebView` 子类；`examples/spatial-compose-kotlin` 尚无对照 Demo（`docs/BUG_REPORTS.md:53`） |

### 2.4 Android 平台 API（任务点名项）

| API | OS 6.3 可用性 | 权限 / 门禁 | 我们的使用（路径） | 缺口 |
| --- | --- | --- | --- | --- |
| Camera2（`CameraManager`/`CameraDevice`/`CameraCaptureSession`/`CaptureResult.STATISTICS_FACES`） | **已验证 API 存在 + 应用真实调用**；第三方对 VST 相机人脸数据的可用性/精度**待实测** | `android.permission.CAMERA`（dangerous） | HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/spatial/CameraFaceTrackSession.kt:9-15,58-128,174`（选最佳人脸检测相机、`STATISTICS_FACE_DETECT_MODE`、读 `STATISTICS_FACES`）；`holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/spatial/PicoSpatialTrackingBridge.kt:6-7,140-164` 做相机能力探测 | GazeDrop v0.1.0 曾有完整相机扫描链（声明 CAMERA），PR 分支 `f6f2bf7` 删除相机权限与调用（OA-03，`docs/handoff/GAPS_own-apps.md:83`）；NetSight 检测 hook 为空 stub（`netsight-mr/android/app/src/main/kotlin/dev/netsight/mr/spatial/SpatialTrackingController.kt:60-64`）；T39 要求真机验证 Camera2 FACES 后再决定宣传口径 |
| MediaCodec / Media3 硬解（RTSP/HLS） | **已验证（代码 + 依赖）**：NetSight 用 Media3 1.5.1 ExoPlayer `RtspMediaSource`（`setForceUseRtpTcp`）/`HlsMediaSource` 绑 `TextureView`（透明适配空间窗），失败回退 MJPEG（`netsight-mr/android/app/src/main/kotlin/dev/netsight/mr/ui/HardwareVideoPlayer.kt:45-47,65-122,286`，`setForceUseRtpTcp(true)` 在 :286）；桥侧 ffmpeg 拉 RTSP/FLV 转 MJPEG（`DIGEST_repos.md:159`） | 网络权限；RTSP 源为 LAN | NetSight 视频闭环；`examples/stereo-viewer/` 用 Android Media 时钟解码视频（`MovieAudio` 342 行，`DIGEST_repos.md:93`） | 真实电视/摄像头源零出画（OA-07）；硬解在空间透明 Surface 上的帧率/功耗**待实测**；无应用直接调 `MediaCodec` |
| AudioRecord / AudioFocus | **已验证**（HoloVoice 真机模型与服务在跑；权限 granted） | `RECORD_AUDIO` + 麦克风前台服务 | HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/audio/PcmAudioStreamer.kt:8`、`holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/audio/HoloVoiceAudioService.kt`；kit `captions enroll` | 真人多说话人 WER/延迟评测未做（T37/OA-16）；抢麦问题见 §1.1 |
| Android `TextToSpeech`（系统离线 TTS） | **已验证（代码 + 编译）**：WordSpace 单例封装、`Locale.US` 单词发音、中文释义回退、`QUEUE_FLUSH`、不可用态降级（`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/speech/SpeechPlayer.kt:4-60`） | 无危险权限；依赖系统 TTS 引擎/语言包（国行固件语言数据**待实测**） | WordSpace 单词卡发音（`wordspace-xr/docs/SPEC.md:17` 明确用系统离线 TTS、零音频资源） | 头显 TTS 英文音质/离线语言包未真机验收；无应用做 TTS 中文朗读其他内容 |
| `VpnService` | **可用但有 ROM 行为风险**：设备已装 FlClash 0.9.5（TUN/fake-ip/DoH 实测上线）与 Tailscale 1.104.7；同一时刻单 VpnService 互斥由 `spacepro doctor` 检查（`README.md` doctor 行、`DIGEST_repos.md:77`） | 用户授权 VPN；FlClash 需导入配置 | **六个自研应用均不使用 VpnService**；由 kit 脚本安装第三方 VPN：`scripts/install-flclash-apk.sh`、`scripts/install-tailscale-apk.sh`；分析见 `docs/handoff/FLCLASH_SYNC_ANALYSIS.md` | FlClash 进沉浸/关窗被 `STOP APP` 杀进程致 TUN 断（BUG-2026-003，`docs/BUG_REPORTS.md:51`）；Always-on 重启持久性**待实测**；Tailscale 登录/分流验收挂 T35 |
| NSD / mDNS（`NsdManager`、DNS-SD） | **已验证（代码 + 真机 LAN 发现截图）**：NetSight 桥 mDNS 浏览 10 类服务（`_home-assistant._tcp`/`_matter`/`_miio`/`_airplay`/`_googlecast`/`_rtsp`/`_ssh`/`_adb-tls-connect`/`_hap` 等，`DIGEST_repos.md:157`）；Android 侧三个应用真实注册/发现 | `INTERNET` + `CHANGE_WIFI_MULTICAST_STATE`（多播锁）；GazeDrop/HoloVoice Manifest 已声明多播 | GazeDrop `gazedrop-xr/android/app/src/main/kotlin/dev/gazedrop/xr/network/NsdPeerDiscovery.kt:4-5,14,80,86-115`（`_gazedrop._tcp` 浏览+注册）；HoloVoice `holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/network/MdnsDaemonDiscovery.kt:4-5`（`_holovoice._tcp`）；NetSight `netsight-mr/android/app/src/main/kotlin/dev/netsight/mr/network/LanRadarDiscovery.kt:4-5,32,40,217-286`（`_netsight._tcp`/`_gazedrop._tcp`）；Go daemon 各自 mDNS | Persona/Buffin 正式 APK 无 NSD 客户端（免配对闭环缺口 T13）；多播在 AP 隔离/2.4G 下的可靠性未测 |
| SAF 文件选择 / Sharesheet / 深链 | **已验证（多应用真机往返）**：GazeDrop SAF 选择 + `SEND */*` + `gazedrop://beam` 深链，真机 41,556 字节照片 SHA 双端一致（`DIGEST_repos.md:117`）；系统文件 App 公布新窗口/最近文件动作（`docs/OS6_APP_EXPLORATIONS.md:28`） | 无存储权限（SAF 授权 URI）；Android 16 分区存储 | GazeDrop、`examples/stereo-viewer/`（ACTION_OPEN_DOCUMENT content URI）、`examples/tracing-table/`（参考图送入 + 持久授权）、Persona 文件桥（外部仓） | 跨 App 原生拖拽传文件首发固件不支持（BUG-2026-018，社区报告未独立复现）；OpenLark WebView `onShowFileChooser` 缺口见 T08 |
| 前台服务 / 通知 / 加密存储 | **已验证（代码 + 装机）**：HoloVoice 麦克风前台服务 + `POST_NOTIFICATIONS`；NetSight `SecureBridgeTokenStore` 用 EncryptedSharedPreferences AES256-GCM（`DIGEST_repos.md:160`）；Buffin 用 AndroidKeyStore（外部仓） | 通知运行时权限；前台服务类型 | HoloVoice Manifest；NetSight 配对令牌存储 | GazeDrop 无前台服务/通知，Android 收件不跨重启（OA-12）；全部应用仍 debug 签名（OA-04） |
| App Functions（系统应用动作目录，294 项 / 14 包） | **已验证（真机导出）**：`pico-cli app-function list --format json` 导出 `AppFunctionStaticMetadata` 全量脱敏目录（`docs/APP_FUNCTIONS_CATALOG.md:3`；14 包含豆包助手 104、浏览器 77、商店 31、PICO TV 18、文件 17 等，`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:135-139`） | 按安全级 safe/modify/high_risk；高危 `RequireConfirm` | `spacepro xr app-function list/run`（`internal/xr/app_function.go`）；`spacepro xr workspace` 包装 `worldspace.set_window_*` 预设；Persona 声明 7 个 `persona.*` 函数（外部仓，`DIGEST_repos.md:209`） | 自研应用自身的 App Functions 仅 Persona 有；CLI 动作级写注解下沉在 T24 |
| Android 16 后台/进程策略（Phantom Process Killer） | **已验证并已缓解**：默认 `max_phantom_processes=32` 会 SIGKILL 后台 sshd/tailcat（BUG-2026-006）；`spacepro system phantom-fix --confirm` 写 `2147483647`，12-04 核查守护长时在线 | 写 `device_config`/settings 需 adb/ shell 或确认执行 | `internal/system/` phantom-fix；`scripts/one-click-setup.sh` 六阶段之一 | 重启/OTA 后标志是否重置**待验收**；ROM 策略未官方放宽 |
| 16 KB ELF 页对齐（`PT_LOAD 0x4000`） | **已验证（CI/脚本强校验）**：当前镜像内核页为 4 KB，但 Android 16 / Vibe Lab / PICO Store 强校验 16 KB 对齐（`docs/SM8850P_OFFLINE_BENCHMARKS.md:16`） | 上架/安装门禁 | `spacepro offline sideload` 安装前 16KB 预检；`scripts/verify-all-repos.sh` 内置 Python 校验器；spatial-lint `ELF-16K` 规则；各应用 CI zipalign `-P 16` | 无 |

### 2.5 官方 AI 工具链与模拟器（平台侧工具 API）

- `@picoxr/pico-cli@1.0.0`（2026-12-02 发布，Node ≥20）：`setup`、`project configure/build`、`url launch`、`capture screenshot --spatial`、`app-function`、`spatialml`、`emulator`、`interact`、`perf trace`、设备连接；官方文档与命令参考见 `docs/official/LAUNCH_PUBLIC_FACTS.md:89-95`（含 npm/文档 URL）。本套件 `spacepro xr` 组是其包装与安全护栏层（`README.md:145`）。
- PICO Emulator v6.3.0（2026-12-02 构建，macOS/Windows；macOS 需 Apple Silicon M1 Pro+，不支持 Intel）与 PICO Spatial Editor v6.3.8、Developer Center v1.5.1：`docs/SPATIAL_DEV_ROUTES.md:71-74`、`docs/official/LAUNCH_PUBLIC_FACTS.md:115-117`。本仓 `spacepro xr emulator` 包装 `pico-cli emulator`（MCP 工具 `spacepro_xr_emulator`）。
- 官方 Agent 插件市场 `Pico-Developer/PICO-Intelligent-Plugins`（13 个 Agent 宿主）与 Space Program 规则：`docs/official/LAUNCH_PUBLIC_FACTS.md:97-101,169-178`。

---

## 3. 第三层：本套件工具（`spacepro` CLI / MCP / 桥 / 投屏 / 编排）

套件是单个静态 Go 二进制（`cmd/spacepro/main.go:30` 版本 `0.3.0`；模块 `github.com/Boulea7/pico-space-pro-kit`），三种接口：人类 TTY、`--json/--ndjson` 信封、stdio MCP + Skill 导出（`cmd/spacepro/main.go:1-4`）。审计实测：`go vet` 0、`go test ./...` 16 包 87 测试、`-race` 全绿；`schema --json` 列出 **76 个叶子命令**；MCP 握手成功，默认 readonly **36 工具**、`mcp tools --allow-write` **64 工具**（28 写）（`DIGEST_repos.md:63`；2026-12-04 用审计构建二进制复跑 `spacepro mcp tools` 计数一致）。退出码契约 0–6（`README.md:114`）。

### 3.1 CLI 命令组与能力映射

| 命令组 | 代表子命令 | 覆盖的能力层 | 证据 |
| --- | --- | --- | --- |
| `system` | `doctor`、`root-check`、`sensors [--imu]`、`audio-doctor`、`preflight`、`support-bundle`、`verify-apk`、`phantom-fix` | 设备基线/传感器/音频/锁机与 AVF/上架门禁（16KB+R1001+海报）/APK SHA 对账/脱敏支持包 | `README.md:146-148`；`internal/system/doctor.go`、`internal/system/root_sensors.go:176-233`；MCP 工具表（2026-12-04 复跑） |
| `wireless` | `bridge-install`、`up`、`doctor`、`bootstrap`、`status [--wifi-only]`、`probe-settings`、`tls-enable`、`ssh`、`tailcat-shell`、`reverse-tunnel` | 四层无线持久化：adb tcpip 5555 → Android 16 TLS 无线调试 → rootless `spacepro-sshd`（:2222，真实 SSH 服务器，`cmd/spacepro-sshd/main.go` 710 行）→ 用户态 tailcat 回环（Mac `127.0.0.1:15555→设备 5555`、`12222→2222`、`13342→3342`）+ 8 个伴侣端口 `ssh -R`；严格规避 `UsbFfs` 覆写 | `README.md:131-136`；`DIGEST_repos.md:67-72`；`internal/wireless/bridge.go`（1007 行） |
| `xr`（19 命令） | `scene-inspect`、`a11y-audit`、`capture-shot`、`capture-video`、`input-probe`、`soak-test`、`openxr-probe`、`app-function`、`webspatial-dev`、`perfetto`、`workspace`、`dock-status`、`interact`、`spatialml`、`scaffold`、`emulator` | OpenXR 扩展探测、空间截图/4K FLV 录屏、6DoF/追踪器只读探针、30 分钟 soak（PID/PSS/FATAL/ANR）、294 App Functions 安全分级、WebSpatial 本地服务+`pico-cli url launch`、窗口预设、DP_IN 坞状态、pico-cli 全家桶包装 | `README.md:144-145`；`DIGEST_repos.md:78`；`internal/xr/`（约 4,500 行） |
| `cast` | `flv-start`、`flv-check`、`camera`、`spatial-shot`、`obs-doctor` | PicoCast HTTP-FLV（设备 3342，经 forward 13342）唤醒 `/api/cast_initiative` 并产出 OBS 4K 媒体源配置（3840×2160@30、静音防回声）；FLV 包校验；scrcpy VST 相机硬编码 `--no-audio` 并拦截一切音频 flag（单测）；空间截图；OBS 33.0.3 `.sentinel`/本地网络/PDC 冲突诊断 | `README.md:149`；`internal/cast/cast.go:394-484`；`DIGEST_repos.md:75` |
| `mac` | `audio-guard status/audit/install/uninstall`、`watch-check`、`display-check [--stream-status]`、`keepawake status/install/uninstall` | macOS 侧护麦 LaunchAgent（零轮询 Swift CoreAudio，修 PICO Connect 抢外接 USB 麦）；Apple Watch/1Password/PAM 只读审计；显示器模式与 PICO 编码日志关联；佩戴联动 `caffeinate` | `README.md:137-140`；`DIGEST_repos.md:76`；`internal/mac/audio_guard.go`、`display_check.go`、`keepawake_service.go` |
| `offline` | `probe`、`tunnel`、`sideload` | 离线基线探针（RAM/UFS/FastRPC/OpenCL/NCM/AX88179/exFAT/UVC/GMS）；声明式 Air-gap 反向端口档（all/openlark/persona/buffin/netsight/holovoice/gazedrop）；单 APK 与 split（`install-multiple`）+ 16KB 预检 | `README.md:141-143`；`DIGEST_repos.md:80` |
| `gaming` | `audit`、`install`、`controller-check`、`uvc-check`、`demo` | HID/UVC 审计；8 个开源串流/云游戏 APK（Artemis、Moonlight、Moonlight-XR、better-xcloud、chiaki-ng、chiaki、ALVR、WiVRn）GitHub Release 解析 + SHA-256 强校验 + `adb install` | `README.md:150`；`internal/gaming/gaming.go`（1004 行）；`scripts/install-gaming-apks.sh` |
| `netdeck` | `run`、`status`、`discover`、`tunnel` | 编排 NetSight `netdeck-bridge`（`:9477`）：健康轮询、LAN 发现查询、回环隧道 | `README.md:151`；`internal/netdeck/netdeck.go` |
| `captions` | `run`、`status`、`speakers`、`enroll`、`stream` | 编排 HoloVoice `holovoice-daemon`（`:9488`，默认 `--provider local`）；声纹注册需真实 PCM；WS/SSE/NDJSON 流式 | `README.md:152`；`internal/captions/`（含 wsclient） |
| `gazedrop` | `run`、`status`、`peers`、`send`、`tunnel` | 编排 GazeDrop `gazedropd`（`:9499`）：peer 发现、文件/`.agctx.json` 胶囊投送、隧道 | `README.md:153`；`internal/gazedrop/gazedrop.go`（858 行） |
| `schema` / `skill` / `mcp` | `schema --json`；`skill export --target antigravity/claude-code/codex/cursor/all`；`mcp serve [--readonly]`、`mcp tools [--allow-write]` | 自描述契约；四种 Agent SKILL.md 导出（硬护栏：禁停 PICO Connect 流、scrcpy 必须 `--no-audio`、禁 OBS `SetVideoSettings`、单 VpnService）；手写 JSON-RPC 2.0 MCP（换行 + LSP Content-Length 双帧），工具由 Cobra 树实时 introspect 生成 | `README.md:19,112`；`internal/mcp/server.go`（497 行）；`skills/spacepro/SKILL.md` |

### 3.2 MCP 服务现状与缺口

- 工具命名 `spacepro_<group>_<subcmd>`，每工具带 JSON Schema 与 `readOnlyHint/destructiveHint/idempotentHint`；readonly 模式下写工具返回 `MCP_READONLY_BLOCKED`（`DIGEST_repos.md:66`）。
- 2026-12-04 复跑清单：64 工具中 36 个 `read`、28 个 `write`（如 `spacepro_wireless_up`、`spacepro_xr_capture_video`、`spacepro_captions_run`、`spacepro_gaming_install` 等）。
- 缺口（在途工作）：`mcp install/status` 四家 Agent 注册器未收口（W24/T21，分支 `claude/cli-mcp-install`）；并发/超时/取消/进度/设备写锁未做（W26/T23）；动作级只读注解下沉（T24）；`spacepro app` 生命周期与 `app accept` 流水线在另一 worktree 实现（W23/T20）；`device snapshot` 只读巡检在途（W25/T22）。

### 3.3 投屏 / 直播 / 媒体工具链

- 可行链路（现场实测）：头显 PicoCast `:3342` → tailcat 回环 `127.0.0.1:13342` → `spacepro cast flv-start` 唤醒 → 4K HTTP-FLV（3840×2160@30）→ OBS 33.0.3 媒体源（实测 30fps、渲染 6.6ms、CPU ~1%、0 丢帧）→ OBS 投影/虚拟摄像头 → 飞书共享窗口（`DIGEST_repos.md:75`）。
- `tools/spatial-cast/spatial_cast.swift`（348 行，零依赖）：`adb exec-out screencap --spatial -j` 抓帧 + JPEG 广播，`/frame.jpg`、`/stream.mjpg`、`/health`，默认绑 `127.0.0.1:18999`（`DIGEST_repos.md:108`）。
- 配套：`scripts/spacepro-audio-doctor.sh`、`scripts/serve-webxr-demo.sh`、`scripts/spacepro-probe.sh`、`scripts/spacepro-openxr-probe.sh`、`scripts/spacepro-workspace.sh`。
- 缺口：网页 FLV 固定 30fps，PDC SwanHubService 60fps 路线未试验（T29）；OBS 推 B 站/飞书真人验收挂 T33；`stream doctor/bench` 待做（T27）。

### 3.4 质量与工程工具

- `tools/spatial-lint/`：零依赖 Node ESM，**30 条规则**（CE 反例、SP-ERG 人体工学、Manifest、Android、WebSpatial、PXRC-R1001 图标 1024 三层+SDF、Vibe Lab、ELF-16K），34 个 node:test 全绿，CI strict 扫 examples 150 文件 0 error/0 warning（`README.md:5`、`DIGEST_repos.md:107`）。
- `scripts/zero-leak-audit.sh`（脱敏扫描，审计实跑 exit 0）、`scripts/verify-all-repos.sh`（8 仓构建/测试/lint/16KB/零泄漏矩阵）、`scripts/controller-matrix-check.sh`（只读输入设备矩阵，输出表格/JSON）、`scripts/one-click-setup.sh`（746 行六阶段）、`scripts/offline-llm-pack.sh`（8 个离线模型钉字节+SHA256）。
- CI `.github/workflows/ci.yml` 三 job（Go vet+race+跨编译+MCP 冒烟；spatial-lint+Web 测试；docs/scripts 链接/脱敏）；缺口：CI 不跑 Gradle/Android 与 Playwright；无 release 流水线/签名公证/Homebrew（T25）。

---

## 4. 第四层：我们的应用与示例

### 4.1 六个产品应用（2026-12-04 只读核对分支/包名/权限）

| 应用（仓库） | 包名 / 分支（核对日） | 栈与形态 | 已用关键能力（路径见 §1–2） | 真机/证据状态 | 主要缺口 |
| --- | --- | --- | --- | --- | --- |
| **GazeDrop** 对视锁定局域网快传 + Agent 上下文胶囊 | `dev.gazedrop.xr`；`gazedrop-xr` 分支 `ux/consent-first-sharing` @ `2693df6` | Kotlin Spatial Compose 6.3.4 原生空间窗（1240×760dp、双栏）+ Go `gazedropd`（:9499，HTTP/WS/mDNS/MCP 6 工具）+ React 19 伴侣 | NSD 注册/发现（`NsdPeerDiscovery.kt`）；X25519 四符号配对；SAF/ Sharesheet/深链；EYE_TRACKING+SPATIAL_DATA 权限与 Sophon Stage 眼/柄确认（`gazedrop-xr/android/app/src/main/kotlin/dev/gazedrop/xr/GazeDropSpatialApp.kt:50`、`StageTracking.kt`）；daemon 胶囊打包/脱敏/VLM 扫描级联 | 文件传输闭环有零售 B3110↔Mac 真机 SHA 一致与 21MB 录屏；Release v0.1.0 已发；设备装 `dev.gazedrop.xr` | PR 相对 v0.1.0 净删胶囊接收/Agent 派发/相机扫描链（OA-03，`docs/handoff/GAPS_own-apps.md:74-93`）；载荷明文、信任 TTL、debug 签名、Mac 伴侣在仓库外（T45）；双人 E2E 待第二设备（T46） |
| **HoloVoice** 离线分人字幕 + 翻译 | `dev.holovoice.xr`（debug 后缀 `.debug`）；`holovoice-xr` 分支 `feat/headset-caption-controls` @ `4b3400c` | Kotlin Spatial Compose 三容器 + sherpa-onnx v2.0.3 端侧 ASR（TEN/Silero VAD、X-ASR/SenseVoice、CAM++ 声纹）+ HY-MT1.5-1.8B（llama.cpp :8080）+ Go daemon :9488 + Python worker + React WebSpatial | RECORD_AUDIO/麦克风前台服务；Camera2 FACES（`CameraFaceTrackSession.kt`）；Eye/Controller/HMD Provider（`PicoSpatialTrackingBridge.kt`）；WorldAnchor 桥；NSD 发现 daemon；TTS 无（输出字幕）；四级算力路由 | 5 模型约 315MB 已 ADB 推到设备并核验；一句中译英 895ms（合成语料）；CI 四 job 绿；设备 debug 包权限 granted | 锚定坐标无渲染消费、Full Stage 只渲染一张 2D 卡、多人绑定单人（OA-15）；无真人 WER/延迟/热功耗（T37）；模型只能 ADB 推（T38）；人脸源宣传与代码不符（T39）；抢麦硬件问题（OA-18） |
| **NetSight MR** LAN 设备雷达 + 智能家居控制 + 视频甲板 | `dev.netsight.mr`；`netsight-mr` 分支 `feat/paired-computer-panel` @ `c0b3339`（main `67267ef` = v0.2.0 完整 MR） | Kotlin Spatial Compose（main 三容器）+ Go `netdeck-bridge` :9477（mDNS/SSDP/WS-Discovery/ARP + 12 协议适配器 + MJPEG/RTSP 中继）+ React Web HUD/面板 | NSD 雷达（`LanRadarDiscovery.kt`）；Eye/Hand/Controller/HMD Provider（`SpatialTrackingController.kt`，当前分支 Manifest 仅 INTERNET）；Media3 硬解 RTSP/HLS（`HardwareVideoPlayer.kt`）；EncryptedSharedPreferences；AGSL shader；动作 Hold-to-Breach 护栏 | 桥协议 32 Go 测试 + 25 Android 测试；Windows 伴侣采样真机对账；商店截图有真实 LAN 设备（IP 已模糊）；v0.2.0 已发 | 物理检测是空 stub、世界标记/锚定视频未渲染（OA-07/OA-10/T41）；PR 把入口收窄成电脑面板、MR 三容器成死代码且权限回归（OA-02，P0）；DLNA 只能发现不能控、AirPlay2/Matter 未闭环（OA-08/T42）；令牌撤销/scope/监听面安全（T43） |
| **Neon Coaster（Rainline）** 三路线 WebXR 过山车 | `dev.neoncoaster.xr`；`neon-coaster-xr` 分支 `feat/station-boarding` @ `a82d811` | TypeScript + Three.js 0.174 WebXR（38 vitest + tsc 绿）+ Kotlin WebView 壳 + 127.0.0.1:18477 loopback HTTP | WebXR VR/AR 会话 + hand-tracking optional；双控制器射线/select/squeeze + 凝视中心回退（`neon-coaster-xr/game/src/core/xrInput.ts`）；MR 透明座舱；舒适暗角；合成音频；Manifest 声明 EYE/HAND/SPATIAL_DATA | 桌面三路线几何/物理/测试实测；APK 约 13MB 装机（0.1.0）；普通窗口 84 回调/s | 双目 90fps/晕动/手柄震动/长稳真人验收缺失（T50）；无阴影/Bloom/IBL 的 3A 差距（T48）；排行榜 UI 零引用、计分两套（T49）；IP 改名扫净与发布物重建在途（T47）；无触觉 |
| **WordSpace 空间单词卡** | `io.github.boulea7.wordspace`；`wordspace-xr` main（**尚无 commit，全部文件未跟踪**，2026-12-04 新建 Claude 泳道 W27） | Kotlin Spatial Compose 6.3.4 原生多窗 + SM-2 调度 + 内置 520 卡词库 + CSV/Anki 导入；无任何 `uses-permission`（仅 `vr.headtracking` feature） | 系统 TTS 发音（`SpeechPlayer.kt`）；Spatial ECS 提示音（`SpatialAudioCuePlayer.kt`）；`LocalHandControllerHaptic` 三档脉冲（`SpatialHapticFeedback.kt`）；主窗/详情窗/统计窗/Subwindow；眼手捏合走 InteractionKit 免权限 | `:app:compileDebugKotlin` 与 `assembleDebug` 成功（`wordspace-xr/docs/dev/SPATIAL_API_NOTES.md:11-24`）；7 个 JVM 测试类（Stats/Store/Scheduler/StudyEngine/Queue/Mistakes/DeckParser）；spatial-lint strict 0 错 | 未装机、无真机空间体验证据（README 自陈「空间体验需要佩戴设备验证」）；仓库未提交/未发布；TTS 引擎语言包待真机 |
| **Meme Museum 抽象名画馆·黄团修复师** | 暂无 Android 包（`meme-museum-xr` main @ `ecc4a46`，仅 1 commit） | 零依赖原生 ES modules +  vendored Three.js r174 的 Web 游戏核心 M1（圆形 3D 画廊、六幅公有领域名画、三类谜题、43 node:test、中英 i18n、CC0 音频） | 统一 pointer/键盘 + 凝视 dwell 环（`web/dwell.mjs`、`web/input.mjs`）；WebXR enter 接缝（`meme-museum-xr/web/scene.mjs:761`）与控制器射线/hand-tracking optional；自研 GLB/HDRI 加载器 | 43 测试绿；纯逻辑与资产接线有测试；桌面浏览器可跑 | README 明确 Android/WebXR 打包在后续里程碑（`meme-museum-xr/README.md:12-14`）；无 APK/Manifest/真机证据；眼动凝视在 PICO 上需 WebXR transient-pointer（6.3.0 待 OTA）或降级指针 dwell |

> 另有三个协作仓不在本图六应用矩阵内但同属生态：`nwverse/persona`（PICO Web 工作台 PR #21972，包 `com.example.persona.spacepro`）、`buffin-ai/buffin`（PR #569，包 `dev.buffin.spatial`）、`nwverse/open-lark`（PR #4304，包 `com.nwverse.openlark.spacepro`）；能力与缺口见 `docs/handoff/MASTER_BACKLOG.md` T05–T13 与 `DIGEST_repos.md:20-21,195-219`（Buffin/OpenLark 审计表在 :20-21，Persona 深录在 :195-219）。

### 4.2 kit 示例（14 个：本 worktree 快照含 11 个；Codex 检出 `pico-space-pro-kit` 的 `feat/white-spatial-starters` 另有 echo-garden / perspective-postcards / tracing-table）

| 示例（路径 / 包名） | 类型 | 关键能力 | 验证状态与缺口 |
| --- | --- | --- | --- |
| `examples/controller-tracker-harness/`（`dev.spacepro.trackerharness`） | 原生 Kotlin 验收台 | 双柄 6DoF/按键/触觉 50–500Hz、BodyTracking 24 关节 + MotionTracker 3 节点、五层输入降级、OnBack 拦截、中英 | 8 JVM 测试绿、已装机；硬件专场全事件**待实测**（T28）；无 androidTest/截图/浅色主题 |
| `examples/spatial-measure/`（`dev.spacepro.measure`） | 原生 Kotlin 工具 | PlaneTracking + 射线三角形求交测距、SPATIAL_DATA 按需、坐标仅内存 | 18 JVM + androidTest 绿、真机合成平面有输出；未接 dToF、无实物误差表（OA-21） |
| `examples/stereo-viewer/`（`dev.spacepro.stereoviewer`） | 原生 Kotlin 影院 | MiDaS Small 256 LiteRT 估深 + DIBR 重投影 + `StereoImage(SideBySide)` + 视频 MediaClock 音频 + SAF | 23 JVM + 5 androidTest；真机后台测 22.75fps/帧间隔中位 43ms；双眼融合/音频延迟视频待补；产品化对标 Depthray（OA-19/T51） |
| `examples/orbit-courier/`（`dev.spacepro.orbitcourier`） | WebXR + Android 壳 | 零依赖 Canvas/Three?（原生 JS+Canvas 2D + Blender 烘焙图集）、WebXR 96cm 星图、120Hz 积分、挑战码/ logbook v2、深链 | node 测试多数 CI 33 例；工程严谨度第一；无真机 WebXR 验收；内容少；候选独立发布（T53） |
| `examples/spatial-compose-kotlin/`（`com.example.spacepro`） | 原生 starter | BOM 6.3.4 最小完整样板、TabBar/Subwindow/Volumetric、SpatialTokens、中英切换、减少透明度持久化 | 编译/测试基线；无测试、README 16 行；WordSpace 即从它演化 |
| `examples/webspatial-react/` | WebSpatial React | react-sdk 2.0、liquid-glass `styles.css`、多窗 IndexedDB、`<Model>`/`<Reality>`、材质五环境、a11y | Playwright 4/4（本机 Chromium）；CI 不跑；无头显记录 |
| `examples/webxr-webspatial/` | WebXR 探针 | 最小立方体、三级 reference space 回退、contextlost/stale session 防护、严格 CSP | 代码审查严谨；无头显证据；仅六面立方体 |
| `examples/openxr-native/` | C++ 探针 | 170 扩展清单提取/枚举 | 不能产 APK（库目标/无 loader），应改 snippets（`DIGEST_repos.md:102`） |
| `examples/spatialml-litert/` | Python + Kotlin 片段 | LiteRT/SecureMR 管线校验、`--self-test` | 自检绿；无 Gradle 工程、样例 tflite 缺失、Kotlin 未编译 |
| `examples/unity-spatial/` | Unity 配方 | UPM 6.3.2 + SpatialAdapter 6.3.0、模式表、LiteRT C# 片段 | 仅文档配方；依赖 git 浮动；Manifest 残留无效存储权限 |
| `examples/display-cadence/index.html` | 单文件复测卡 | 三屏 rAF 帧序号/最大间隔/聚焦归因/aria-live | 已用于三屏现场取证；无 README/测试 |
| `examples/echo-garden/`（`dev.picospace.echogarden`，仅 Codex 新分支） | Web + WebView 壳 | Three r174 花园音乐游戏、WebXR 射线+可选 Hand Input、Web Audio HRTF、JS 桥白名单、smoke 模块 | CI 33 Web 测试；smoke 输出真实 WebView 版本；仅中文、无头显证据、无触觉 |
| `examples/perspective-postcards/`（`dev.picospace.postcards`，仅 Codex 新分支） | Web + WebView 壳 + PWA | 纸雕投影解谜、自写 WebGL 每眼离轴、PNG 导出、SW、androidTest 导出校验 | 5 model 测试 + 121 行 androidTest；仅中文、无真机 XR 证据 |
| `examples/tracing-table/`（`dev.spacepro.tracing`，仅 Codex 新分支） | 原生 Kotlin 描图台 | 参考图透纸描线、三点标定、锚点失效条件、透明度/旋转、SAF | 14 JVM + androidTest、0.1.1 像素验证；真机毫米精度数据缺；文案硬编码中文 |

---

## 5. 跨层缺口汇总（按对能力地图的影响排序）

1. **感知闭环证据缺口最大**：眼动/手势/Camera2 人脸/dToF 在我们应用中要么是代码接入未消费（HoloVoice 锚定渲染）、要么权限被分支摘除静默降级（NetSight PR）、要么是空 stub（NetSight detector）；官方能力本身在 OS 6.3.0 已验证存在，但「我们的应用真的拿到并使用数据」多数**待实测**（OA-02/03/15、T39/T41）。
2. **硬件专场零真机验收**：PICO 手柄全事件/触觉、Motion Tracker 24 关节、PS/Switch/Xbox 手柄配对、官方坞 DP/HDMI/C 口矩阵均在 2026-12-04 文档中明确标 `待实测`（T28/T30；`docs/CONTROLLER_COMPAT_MATRIX.md:16-18`）。
3. **深度/SpatialML 未产品化**：dToF 硬件与 170 扩展齐备，但产品应用只用平面射线或单目 MiDaS；SpatialML 视觉无产品调用（OA-21、T51 Depthray 复刻线）。
4. **Web 路线的头显性能与能力边界**：WebXR `depth-sensing` 未列、眼手 `transient-pointer` 待 OTA、无 WebGPU（`docs/SPATIAL_DEV_ROUTES.md:131`）；Neon/Meme/EchoGarden 缺双目 90fps 与晕动数据（T50）。
5. **系统行为与后台**：第三虚拟屏缺陷（BUG-001）、FlClash 沉浸被杀（BUG-003）、Phantom 缓解待重启持久性（BUG-006）、scrcpy 音频路由（BUG-010）、Spatial WebView 可见性（BUG-005）均有台账与规避，部分待复验/外发工单。
6. **分发与合规**：六个应用全部 debug 签名或未签名、版本漂移、无隐私政策/备案/分级材料（OA-04、T58/T59）；国行无 GMS 决定全离线栈，海外版需另备 row/us 设备（BUG-017）。
7. **工具链在途收口**：MCP 注册/并发安全（W24/W26）、app 生命周期与 accept（W23）、device snapshot（W25）、release 流水线（T25）；本地图的命令/计数以 2026-12-04 本仓 `0.3.0` 快照与审计二进制为准，合入后需按 `spacepro schema --json` 重新校准。

---

## 6. 能力 × 应用矩阵

图例：`●` 代码直接使用且有构建/测试或真机证据（路径见 §4 与 §1–2）；`◐` 代码已接入但真机闭环/权限/入口/打包存在缺口（多为 `待实测` 或在途回归）；`○` 未直接使用（经系统默认交互、仅输出或不涉及）。矩阵时点 2026-12-04；应用分支状态见 §4.1。

**矩阵读法**：`●/◐` 的路径级证据集中在 §4.1 表与 §1–2 各表；所有 `◐` 与标 `待实测` 的格子构成 2026-12-04 之后的真机验收队列（对应 `docs/handoff/MASTER_BACKLOG.md` T17/T28/T30/T37/T41/T50/T57）。本图只登记能力与证据状态，不替代各 GAPS 分册的修复方案。

| 能力 ＼ 应用 | GazeDrop | HoloVoice | NetSight | Neon Coaster | WordSpace | Meme Museum |
| --- | :---: | :---: | :---: | :---: | :---: | :---: |
| 眼动追踪（ET Provider / OpenXR） | ◐ | ◐ | ◐ | ◐ | ●（InteractionKit 免权限） | ◐（设计目标，WebXR 接缝） |
| 裸手追踪（26 关节 / WebXR hand） | ○（系统捏合） | ◐（Manifest 声明） | ◐（Provider 已启动，PR 权限回归） | ◐（optionalFeatures） | ○（系统捏合） | ◐（接缝+规划） |
| 彩色透视 VST / MR 透视 | ○ | ◐（Camera2 人脸相机） | ◐（main 舞台；PR 面板化） | ●（immersive-ar 座舱，仅静态真机图） | ○（不透明阅读面） | ○（M1 仅 VR 场景） |
| dToF / 网格 / 平面 / 空间锚点 | ◐（SPATIAL_DATA+Stage 标记） | ◐（WorldAnchor 已建未绑 UI） | ◐（合成弧坐标，无世界渲染） | ○ | ○（无 SPATIAL_DATA） | ○ |
| 头部 6DoF 位姿 / IMU | ●（Spatial Stage） | ●（HMDTrackingProvider） | ●（HMDTrackingProvider） | ●（WebXR 相机） | ●（空间窗跟随） | ◐（WebXR 接缝） |
| 麦克风采集 / ASR | ○ | ●（AudioRecord+前台服务+离线模型） | ○（仅 Mac 桥采集） | ○（无录音） | ○（仅 TTS 输出） | ○（仅音频输出） |
| 音频播放 / 空间音频 | ○ | ●（路由+字幕音轨） | ●（音效引擎） | ●（Web Audio 合成/速度响应） | ●（ECS 提示音+系统 TTS） | ●（CC0+合成，HRTF 规划） |
| PICO 6DoF 手柄 | ●（位姿/按键确认） | ●（ControllerTrackingProvider） | ●（射线/扳机/Hold） | ●（双控制器射线） | ●（扳机+触觉配置） | ◐（scene.mjs 控制器射线） |
| 手柄宽频触觉 | ◐ | ○ | ●（触觉引擎） | ○（未实现 haptics） | ●（三档刻意脉冲） | ◐（规划 wrapper） |
| Motion Tracker / 全身追踪 | ○ | ○ | ○ | ○ | ○ | ○（仅 kit harness 示例消费） |
| 第三方主机手柄（PS/Xbox/Switch HID） | ○ | ○ | ○ | ◐（Web gamepad 标准路径，未验） | ○（物理键盘等价） | ○（键盘/指针） |
| 坞 DP/HDMI/USB-C 视频输入 | ○ | ○ | ○ | ○ | ○ | ○（仅 `spacepro xr dock-status` 工具侧） |
| Spatial Compose 容器 / Stage / Subwindow | ● | ●（三容器） | ◐（main 三容器；PR 单面板） | ●（Android 壳容器） | ●（主/详情/统计/侧窗） | ○（无 Android 包） |
| TrackingPack（眼/手/柄/HMD） | ●（眼+柄） | ●（眼+柄+HMD） | ●（四 Provider，权限待补） | ◐（WebXR 等价） | ●（系统 InteractionKit+触觉） | ◐（WebXR 等价） |
| SensePack（锚点/平面/网格） | ◐ | ◐ | ◐ | ○ | ○ | ○ |
| SpatialML / LiteRT 端侧推理 | ○（daemon 侧 VLM 走 Mac/Ollama） | ○（sherpa/llama.cpp 非 SpatialML） | ○（检测 stub） | ○ | ○ | ○ |
| 原生 OpenXR / NDK | ○ | ○ | ○ | ○（WebXR 而非原生） | ○ | ○ |
| WebXR（VR/AR） | ◐（Web 伴侣 PWA manifest） | ◐（Web SpatialStage 客户端） | ◐（Web MR HUD，PR 入口改面板） | ●（完整游戏，真机帧率待验） | ○ | ◐（enter 接缝，M1） |
| WebSpatial / React SDK | ◐（manifest 含 xr_main_scene） | ●（React 19 客户端） | ●（React Web 代码在仓） | ○（Three 直跑浏览器） | ○ | ○（Three 直跑） |
| Camera2 通用相机 | ◐（v0.1.0 扫描链已删） | ●（FACES 真实调用，第三方可用性待验） | ◐（stub 检测器） | ○ | ○ | ○ |
| MediaCodec / Media3 硬解视频 | ○ | ○ | ●（ExoPlayer RTSP/HLS+MJPEG 回退） | ○（WebGL） | ○ | ○ |
| Android TTS | ○ | ○（翻译文本，不朗读） | ○ | ○ | ●（系统离线 TTS） | ○ |
| NSD / mDNS 局域网发现 | ●（`_gazedrop._tcp` 注册+发现） | ●（`_holovoice._tcp`） | ●（`_netsight`/`_gazedrop`） | ○（仅 loopback 18477） | ○（无网络权限） | ○（静态托管） |
| VpnService | ○（由 kit 脚本装 FlClash/Tailscale） | ○ | ○ | ○ | ○ | ○ |
| SAF 文件选择 / 分享 / 深链 | ●（SAF+Sharesheet+beam 深链） | ◐（导出 SRT/MD，文件桥在外部） | ◐（配置/凭据存储） | ◐（APK 同步 web dist） | ●（CSV/Anki 导入） | ○（构建期资产工具） |
| 前台服务 / 通知 | ◐（缺前台服务，OA-12） | ●（麦克风 FGS+通知） | ●（桥会话/令牌存储） | ◐（常亮/本地服务） | ○ | ○ |
| WebView 混合 / 浏览器 handoff | ●（原生为主） | ●（原生为主，Web 客户端独立） | ●（Web+原生） | ●（WebView 壳+浏览器跳转） | ○（纯原生 Compose） | ◐（规划 Android 壳） |
| 伴侣 daemon + `spacepro` 编排端口 | ●（:9499 + `spacepro gazedrop`/MCP） | ●（:9488 + `spacepro captions`） | ●（:9477 + `spacepro netdeck`） | ◐（APK 内 :18477，无 daemon 编排） | ○（无伴侣） | ○（无伴侣） |
| 无线桥 / adb reverse / 15555 通道 | ●（隧道命令+线上 LaunchAgent） | ●（模型推送/隧道） | ●（隧道+真机调试） | ●（无线安装/日志） | ◐（仅构建验证，未装机） | ○（未打包） |
| 投屏 / FLV / OBS 证据链 | ◐（demo 录屏经同一采集链） | ◐（showcase 素材待重拍） | ◐（showcase 约 1MB） | ●（Release 含 1080p30 展示 MP4） | ○ | ○ |

