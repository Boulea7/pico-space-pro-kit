# NetSight MR 方向决策备忘录：恢复「看真实设备」旗舰，还是诚实收敛

- 日期：2026-12-04
- 对应看板项：`docs/handoff/MASTER_BACKLOG.md:46`（T40），下游 T41（真实检测闭环）、T42（协议补齐）、T43（安全批次）
- 决策对象：`/Users/ln/Developer/Personal/netsight-mr`（GitHub `Boulea7/netsight-mr`），PR #1 `feat/paired-computer-panel`
- 证据基线：PR head `c0b3339`（本地分支 HEAD，`git status` 干净；`gh pr view 1` 显示 headRefOid 同为 `c0b3339cde3754e792aab252f9dd496b7291354d`，状态 OPEN、MERGEABLE）；main 为 `67267ef`（v0.2.0 发布点）
- 本次取证方式：只读代码、`git show/diff/log/grep`、`gh` 只读查询、在 `bridge/` 下运行 `go test -count=1 ./...`（只写 Go 构建缓存，不写仓库）。未运行 Gradle/npm 构建（任务要求仓库只读），未接触头显，未在 GitHub 发任何评论或改动。
- 路径缩写：`NS/` = `/Users/ln/Developer/Personal/netsight-mr/`；`KIT/` = `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/`。

---

## 0. 结论（先给决策）

**推荐路线 C：保留 PR #1 的「配对电脑面板」作为应用首页和稳定底座，但不把它作为唯一入口；在 2 周内把 main 版 MR 旗舰的物理闭环做成真的——用「QR/AprilTag 标记 + dToF Mesh 射线锚定 + 用户一次确认绑定」替代当前的空检测 stub 和合成坐标。** 营销文案立即降级到代码能兑现的口径。

三个选项：

| 选项 | 内容 | 裁决 |
| --- | --- | --- |
| A. 原样恢复 main 旗舰 | 合并 main 的三容器 MR 界面，保留现有凝视逻辑 | 否决。物理检测仍是空 stub，凝视命中的是围绕用户 1.65m 的合成弧坐标（见 §1.1–1.2），恢复入口等于恢复虚假演示 |
| B. 诚实收敛为电脑面板 + LAN 雷达 | 按 PR #1 现状合并，MR 代码归档，营销全部改成面板/扫描器 | 作为兜底。产品真实但差异化弱，浪费已验证的 1.2 万行桥协议栈和比赛创新分 |
| C. 双入口 + 真实空间锚定闭环（推荐） | 面板做首页；恢复 MR 三容器为「MR 透视」模式；物理定位改用标记/Mesh 锚点；检测模型只做候选 | 采用。3 天可出一个设备的真实闭环切片，2 周可对齐 12-19 截稿；风险集中在相机通路，Day 1 即可消除 |

**C 的核心判断**：2077 式体验被观众记住的不是「AI 认出设备」，而是「全息画面和菜单长在房间里那台真实设备上，捏合后真的控制了它」。这个闭环不需要端侧目标检测：标记和 Mesh 锚点能给出确定性的真实 6DoF 位置，而发现、协议、视频、动作安全闸门在仓库里已经是真的。SpatialML 识别是增强项，不是 2 周计划的依赖。

**硬性闸门**：Day 3 结束时，若头显上相机帧通路（Camera2 / OpenXR `XR_PICO_camera_image` / SpatialML 三选一）全部失败，且 Spatial Compose 的 Mesh 射线求交无法拿到真实表面点，则停止 C，执行 B：合并面板线，把 MR 代码打到 `archive/mr-flagship-v0.2` 分支，重写参赛材料。

---

## 1. 代码事实核查（对照任务的四个问题）

### 1.1 物理设备检测是 stub，且没有任何调用方

- 唯一的检测接口和实现是 `NS/android/app/src/main/kotlin/dev/netsight/mr/spatial/SpatialTrackingController.kt:54-65`：
  - `SpatialDeviceDetectorHook.pollDetections()`（`:57`）；
  - `SpatialMlRelaxMrStubDetector` 的 `isHardwareBacked = false`（`:62`），`pollDetections() = emptyList()`（`:64`）。类注释自称「Extensible SpatialML / Camera2 physical device detector hook」（`:51-53`），但没有接任何相机或 SpatialML。
- 该 stub 在 `SpatialTrackingController.kt:333` 被实例化为 `detectorHook`，之后只读取它的 `providerName` 字符串做遥测状态（`:336`、`:370`，显示 `"SpatialML Hook (Ready)"`，见 `:61`、`:78`）。
- 全仓搜索 `pollDetections`（命令 `grep -rn "pollDetections" NS --include="*.kt"`）只有接口声明（`:57`）和 stub 实现（`:64`）两处，**没有任何调用点**。也就是说检测循环从未运行，`SpatialMlDetection` 数据类（`:42-49`）没有生产者。
- 对比：同一控制器里眼动/手势/手柄/HMD 四个 Provider 是真实启动的（`SpatialTrackingController.kt:11-14` 导入，`:355-358` 在 `runCatching` 中 `start()`），射线位姿真实采集（`:400`、`:426`、`:455` 做旋转计算）。**输入是真的，「物理设备在哪」这一环是空的。**

### 1.2 凝视定位的真相：平面卡片 hover 为主，Full Space 射线命中合成坐标

PR head 上 MR 代码虽不在入口（见 §1.3），但仍编译、仍有测试，main 版产品行为可从当前代码完整确认：

- **主 HUD 的「凝视」实际是 2D 卡片指针悬停**。设备卡片的 `pointerInput` 监听 `PointerEventType.Enter/Exit`，直接调 `onHover(device.id)` / `onHover(null)`：`NS/android/app/src/main/kotlin/dev/netsight/mr/ui/NetSightHudScreen.kt:629-640`。该回调在 `:204` 接到 `controller::onPointerHover`；`NetSightViewModel.kt:612-613` 的 `onPointerHover` 只是给字段 `hoveredDeviceId`（声明于 `NetSightViewModel.kt:176`）赋值。这是 Compose 指针事件，不是眼动射线。
- **Full Space 模式确实用真实眼/手/手柄射线做命中**，但命中目标是 `effectiveAnchorsForCurrentDevices()` 返回的锚点（`NetSightViewModel.kt:488` 和 `:498` 调 `SpatialRayMath.findRayHitDeviceId`；非 POINTER 源的射线结果在 `:500-502` 覆盖 `hoveredDeviceId`）。
- **未钉选设备的锚点坐标是按索引在用户周围画弧合成的**：`NetSightViewModel.kt:1418-1439`，其中 `worldX = sin(angleRad) * 1.65`（`:1432`）、`worldZ = -cos(angleRad) * 1.65`（`:1434`），距离固定 1.65m，角度由视口槽位换算（`:1424-1425`）。卡片缺省锚点同样写死 `worldX=0f, worldY=1.25f, worldZ=-1.65f`（`NetSightHudScreen.kt:603-612`）。
- **手动钉锚也不代表真实深度**：`pinWorldAnchorForDevice` 沿当前射线在固定距离 1.65m 投影（`NetSightViewModel.kt:840-844`，`SpatialRayMath.projectAnchorPoint(ray, distanceMeters = 1.65f)`）；没有与 Mesh/深度求交。
- **Stage 不渲染任何世界空间设备标记或锚定视频**。`NS/android/app/src/main/kotlin/dev/netsight/mr/ui/NetSightStageScreen.kt` 全文 215 行，主体是一个居中的 Hold-to-Breach 确认卡（`:61-100`）和底部一排 `PIN <设备名>` 按钮（`:179-208`，点击调 `controller.pinWorldAnchorForDevice`，`:198`）。没有 Canvas/3D 标记层、没有按世界坐标摆放的设备标签、没有锚定视频。
- 结论：实际交互是「射线/悬停选中 2D 网格卡片 → 卡片内或分离窗出视频 → 右侧动作面板」。它是一个做得很完整的平面/浮窗设备控制台，不是「看向房间里的真实设备，全息内容从设备位置长出来」。

### 1.3 PR #1 做了什么、删了什么、什么变成死代码

PR 相对 main（merge-base 即 `67267ef`，命令 `git diff --stat main...HEAD`）共 67 文件、+2713/-292。PR 描述（`gh pr view 1` body）明确把产品重新定义为「NetSight now opens on one computer」的只读电脑状态面板，并有真机 Windows 采样对账（CPU 7.4%/4.8%/4.6%、内存 59.4%）。

**PR 的真实新增（有测试、有 CI、有真机截图）：**

- 原生面板 `NS/android/app/src/main/kotlin/dev/netsight/mr/ui/ComputerPanel.kt`（568 行，含 Home/Settings/Pair/History 四页，`:77`）、`network/HostMonitor.kt`（136 行，OkHttp 异步轮询）、`network/HostSample.kt`、测试 `HostMonitorTest.kt`/`HostSampleTest.kt`。
- Web 面板 `NS/web/src/ComputerPanel.tsx`（312 行）、`web/src/bridge/host.ts`（156 行）、`ComputerPanel.test.tsx`（198 行）、`web/src/styles/computer.css`。
- 桥的 Windows 主机采样：`bridge/internal/telemetry/compute_windows.go`（GetSystemTimes/GlobalMemoryStatusEx、多处理器组降级）、`cpu_times.go`、`compute_nonwindows.go`；新端点 `GET /api/v1/host` 要求 `host:read` scope（`bridge/internal/server/server.go:77`），面板会话由 `ClaimForPanel(..., hostOnly=true)` 签发（`bridge/internal/pairing/pairing.go:28`、`:186-205`），scope 校验在 `server.go:126-151`（无 token 返 401 `:131`，scope 不足返 403 `:141`；并保留旧 v0.2 会话 `telemetry:read` 兼容 `:139`）。
- 真机证据：`docs/media/paired-computer-headset.webp`、`host-metrics-headset.webp`、`windows-samples-decimal.webp` 等 5 张新图（`ls NS/docs/media/`），PR 描述引用 12-03/12-04 头显截图与 Windows 三次实测值。

**PR 移除或切断的旗舰入口（`git diff main...HEAD` 可逐行复核）：**

- `NS/android/app/src/main/kotlin/dev/netsight/mr/NetSightApp.kt:11-15`：入口只注册一个 `DefaultWindowContainer { PicoTheme { ComputerPanel() } }`。main 版同文件注册三个容器——`DefaultWindowContainer { NetSightHudScreen }`、`WindowContainer(id = "NetSightVideoStream", 720×460dp) { VideoStreamWindowScreen }`、`Stage(id = "NetSightMRStage", Immersion(0,0,100)) { NetSightStageScreen }`（`git show main:android/app/src/main/kotlin/dev/netsight/mr/NetSightApp.kt`）。当前文件里 `VIDEO_STREAM_WINDOW_ID`/`NETSIGHT_MR_STAGE_ID` 常量（`:8-9`）已无使用方；`SpatialApplication.kt:10` 仍调 `netSightMainApp(this)`，签名简化后只渲染面板。
- `NS/android/app/src/main/kotlin/dev/netsight/mr/platform/LaunchActivity.kt:1-5` 退化为空 `class LaunchActivity : SpatialLaunchActivity()`。main 版有完整 Android 13 `OnBackInvokedCallback` + API32 `onBackPressed` 分发到 `NetSightController.handleBackPress()`，Y/B 返回可逐级关闭闸门/面板/视频窗而不 finish（diff 中删除的 53 行）。当前 Manifest 仍开 `android:enableOnBackInvokedCallback="true"`（`AndroidManifest.xml:10`）但没有注册回调。
- `NS/android/app/src/main/AndroidManifest.xml` 相比 main 删除了 `ACCESS_NETWORK_STATE`（main `:5`）、`CHANGE_WIFI_MULTICAST_STATE`（main `:6`）、`com.picovr.permission.SPATIAL_DATA`（main `:8`）、`EYE_TRACKING`（main `:9`）、`HAND_TRACKING`（main `:10`）；当前 Manifest 只剩 `INTERNET`（`AndroidManifest.xml:3`）。多播锁、眼动、手势、空间数据权限在 PR 包中都不再声明。
- Web 入口从 MR 应用切到面板：`NS/web/src/main.tsx:4` 改 import `./ComputerPanel`、`:18` 渲染 `<ComputerPanel />`（diff 显示原 `import { App } from './App'`）；`web/index.html:6-7` 标题改「NetSight · 我的电脑」、描述改「已配对电脑的只读状态面板」。
- **死代码规模**：`web/src/App.tsx`（28,163 字节，旧 MR Web 主应用）仍在，但全仓 grep 生产代码无任何 `import App`；唯一引用是测试 `web/src/components/__tests__/App.test.tsx:12`（`import { App } from '../../App'`）。Android 侧 `NetSightHudScreen.kt`（1708 行）、`NetSightStageScreen.kt`（215 行）、`VideoStreamWindowScreen.kt`（214 行）除自身和测试外无生产调用方（grep 仅命中 `NetSightViewModel.kt:157-159` 的注释和 `NetSightApp.kt:8-9` 的常量）。这些代码仍被 tsc/vitest 和 Android 单测/CI 覆盖，所以 CI 全绿不代表入口可达。
- 发布配置已改口径：`NS/android/vibelab.yaml:5-6` name 仍为 NetSight MR，但 slogan 是「A shared-space system monitor for your paired computer」；`:16` `videos: []`；`:47-49` containers 只剩 `NetSightOpticsDeck` 且 `form: "planar"`；但 `:39-41` features 仍列 `hand_tracking`、`mixed_reality`、`controller_support`，与实际入口（纯平面面板）不一致。
- README 处于「半收敛」状态：当前 `NS/README.md:1-15` 顶层是诚实的电脑面板中文说明；`:17-18` 用 `<details><summary>v0.2.0 已发布版本、旧版截图和 Web 客户端历史资料 · Earlier release</summary>` 把全部旗舰内容折起，`:375` 闭合。方向正确，但折叠区内仍保留全部夸大表述（见 §5）。
- `NS/docs/CONTEST_SUBMISSION_KIT.md` 不在 PR 改动文件列表中，仍是 main 版参赛脚本，继续承诺物理凝视镜头（见 §5.1）。

**PR 治理状态**：`gh pr view 1`（本次运行）显示 PR OPEN、MERGEABLE；head `c0b3339` 的 CI run `47178747294` 四个必需 job（Go vet/race/交叉编译、Web tsc/vitest/build、Android test/lint/双 APK/16KB/R1001、Zero-Leak）全部 SUCCESS（2026-12-03T18:52–18:56Z），GitGuardian SUCCESS，cubic 评审 SUCCESS，CodeRabbit/Sourcery 因仓库 <10 star 跳过。

### 1.4 真正能用、有证据的部分

以下能力是真代码、真测试，且大部分有真机/真网证据：

1. **五引擎 LAN 发现**（`NS/bridge/internal/discovery/`，共约 2,500 行）：
   - `mdns_browser.go`（825 行，零依赖 mDNS/DNS-SD，浏览 `_home-assistant._tcp`、`_matter._tcp`/`_matterc._udp`、`_miio._udp`、`_airplay._tcp`、`_googlecast._tcp`、`_rtsp._tcp`、`_ssh._tcp`、`_adb-tls-connect._tcp`、`_hap._tcp` 等）；
   - `ssdp.go`（256 行，M-SEARCH 239.255.255.250:1900 + LOCATION XML 解析 friendlyName/manufacturer/modelName/UDN）；
   - `onvif_disc.go`（215 行，WS-Discovery 3702 SOAP Probe）；
   - `arp_probe.go`（221 行）+ `oui.go`（215 行，ARP 归一化 MAC + OUI 厂商）；
   - `scanner.go`（982 行）：有界 TCP 端口探测（260ms 超时，`:162`）、端口→协议映射 `protocolFromPort`（`:630-642`，含 8123 HA、8009 CastV2、554/8554 RTSP 等）、CastV2 8009 免 PIN 直连注释（`:526`）、多源合并与 onboarding 分类。
   - Android 侧 `network/LanRadarDiscovery.kt`（331 行）用 `NsdManager` 扫 `_netsight._tcp`/`_gazedrop._tcp`。
   - 真机截图 `NS/docs/media/optics-hud.png`（1.2MB，仓库已人工模糊设备名/IP）显示真实扫描结果：本机 CPU/GPU 读数、一台 Q990H 标 CHROMECAST 实时就绪、一台 SSH 实时就绪、客厅电视与多个 AIRPLAY 待配对（该图为 main v0.2.0 素材，本次未逐像素复核）。
2. **12 个协议适配器**（`NS/bridge/internal/adapters/`，约 4,900 行），关键实现可核对：
   - 米家 `miio.go`：真实 miIO 加密——16 字节 token 校验（`:86-87`）、`DeriveMiIOKeyIV` AES-128 key=MD5(token)/IV=MD5(key||token)（`:84-94`）、`EncodeMiIOPacket` AES-128-CBC + MD5 校验和（`:100-102`）、MIoT-Spec-V2 RPC（`:42` 注释）；
   - Home Assistant `homeassistant.go`（791 行）：REST + `/api/websocket`（auth、get_states、area registry、`state_changed` 订阅，`:22-26`）、REST `/api/services/<domain>/<service>` 真实服务调用（`:250`）、Bearer 校验 `/api/`（`:310-314`）、camera proxy/stream URL（`:159-168`）；
   - Matter `matter.go`（426 行）：python-matter-server/matter.js 的 `ws://<host>:5580/ws`（`start_listening`/`device_command`/`read_attribute`，`:19-22`、`:40-43`）；
   - 另有 ONVIF（486 行，含 PTZ）、Chromecast/CastV2（490）、webOS（310）、Tizen（236）、AirPlay（159）、macOS Host（296）、compute（402）、统一适配器框架 `adapter.go`（587）。
   - **DLNA/UPnP 控制不存在**：`find . -iname "*dlna*" -o -iname "*upnp*"` 在 bridge 下无结果。SSDP 只做发现，没有 SOAP AVTransport/RenderingControl 控制（对应 T42）。
3. **真实视频链路且拒绝假帧**：`NS/bridge/internal/stream/stream.go`（774 行）实现 multipart/x-mixed-replace MJPEG、JPEG snapshot、ffmpeg 拉 RTSP（TCP）/HTTP-FLV 转 MJPEG、上游 MJPEG 透传、macOS AVFoundation 采集；在提交 200 multipart 头之前先取首帧，无源时返回 404 `no_video_source` / 503 `video_source_unavailable` JSON（`stream.go:284-313`）。测试 `stream_test.go:39-72` `TestNonVideoDeviceReturnsHonestErrorNotProceduralFakeJPEG` 钉死「绝不返回程序化假 JPEG」。Android 侧 `ui/HardwareVideoPlayer.kt`（409 行）用 Media3 1.5.1 ExoPlayer 硬解 RTSP（强制 RTP/TCP）/HLS 绑 TextureView，失败 RTSP→HLS→MJPEG 回退；`MjpegFrameDecoder.kt` 独立解码。
4. **动作安全框架是真的**：`NS/bridge/internal/actions/engine.go`（1112 行）+ `engine_test.go`（317 行）；HTTP 路由 `/api/v1/actions/confirm` 与 `/api/v1/actions/execute` 都要求 `actions:execute` scope（`server.go:85-86`）；客户端有纯 JVM 的 1.5s Hold-to-Breach 状态机（`SpatialTrackingController.kt:104-159`，`HoldToBreachTracker`，有 `HoldToBreachAndSpatialTest.kt`）。
5. **配对与 scope 体系**：6 位配对码 10 分钟有效（`pairing.go:96-97`）、会话 7 天（`:99-100`）、confirm token 30 秒（`:102-103`）、loopback 一键配对（`:209-213`、`IsLoopbackRequest` `:352-361`）；PR 新增 host-only 会话且服务端拒绝该 scope 枚举设备（PR 描述与 `server.go:77-79` 路由）。
6. **测试与发布物**：本次我在 `NS/bridge` 运行 `go test -count=1 ./...`，11 个包全部 `ok`（actions 0.117s、adapters 0.652s、discovery 0.109s、server 2.261s、stream 0.184s、telemetry 0.875s 等；命令时间 2026-12-04）。`gh release view v0.2.0` 确认发布于 2026-12-03T05:46:17Z，资产含 `netsight-mr-v0.2.0-showcase.mp4`（1,329,506B）、debug APK（45,416,134B）、release APK（36,524,454B，debug 签名）、四平台桥二进制 tar.gz、SHA256SUMS。
7. **工程卫生**：CI 含 zero-leak 审计（`.github/scripts/zero_leak_audit.py`）、16KB ELF 与 R1001 图标断言；`docs/PROTOCOL.md`（21KB）协议规范；`skills/netsight/SKILL.md` 运维手册。

**证据边界（如实说明）**：HA/米家/Matter 的真实凭据端到端控制在仓库内没有录屏或测试证据（适配器有单测和协议实现，但 `adapters_test.go` 多为本地 mock）；本次未跑 Android Gradle 与 web vitest（只读约束），其当前 head 状态以 GitHub CI 绿为准；v0.2.0 发布 APK/showcase 对应 main `67267ef`，不是 PR head。

### 1.5 安全与治理缺口（影响能否公开发布/比赛演示）

- 桥默认监听全网卡 `:9477`：`bridge/cmd/netdeck-bridge/main.go:30` flag 默认 `":9477"`，`bridge/internal/config/config.go:139` 配置默认 `Listen: ":9477"`（`:184` 同样回填）。同网段任何设备可尝试配对/访问。
- CORS 默认 `Access-Control-Allow-Origin: *`：`server.go:100-103`（可由 `Server.CORSAllowOrigin` 覆盖，`:101-102`）。
- 令牌撤销方法存在但**没有接线**：`pairing.go:294-295` 定义 `RevokeToken`，全仓 grep 除定义外无调用方，`server.go` 路由表（`:72-88`）没有 revoke/sessions 端点。PR 面板 UI 有「解除配对」，但服务端会话在 7 天 TTL 内仍有效（`pairing.go:100`）。
- 发布工程：release APK 为 debug 签名（Release 资产名 `netsight-mr-v0.2.0-release.apk` 36.5MB，digest 记录 release 用 debug 签名）、无 R8、versionCode 1；无隐私政策/权限用途说明（要申请相机、眼动、手势、多播、局域网凭据存储）。
- PR 上有 25 条 NetSight 未解决自动评审线程（看板快照，`KIT/docs/handoff/MASTER_BACKLOG.md` 与 digest 一致；本次未拉取线程明细）。

---

## 2. PICO OS 6（Space Pro）上可行的真实实现路径

设备实测档案（此前只读取证，记录于 `/tmp/claude-takeover/understand/DIGEST_antigravity.md:55-56,378`；本次按任务要求未再接触头显）：PICO Space Pro 为分体形态，计算盒 SM8850P（canoe）/Adreno 840、16GB、Android 16（SDK36）、PICO OS 6.3.0 b19009；相机清单为 4× OmniVision OG0VE1B 角部 6DoF、2× OG01A1B 侧部、4× OV02C1B 眼动、**2 路 RGB VST 彩透**、1× Sony IMX611 dToF（`:56`）。Camera2 枚举到 2 个 RGB：camera-id=0 后置彩透 1920×1080@30、camera-id=1 前置；scrcpy `--video-source=camera` 实测 28.67fps、画面旋转 180°（`DIGEST_antigravity.md:55`、`:273`）。OpenXR 运行时 `libpxrruntime.so` 字符串枚举 171/172 个厂商扩展，含 `XR_PICO_camera_image`、`XR_PICO_image_tracking`、`XR_PICO_spatial_mesh/plane/anchor(_sharing)/sensing/room_tracking`、`XR_PICO_secure_mixed_reality`、`XR_PICO_readback_tensor_{opengl,vulkan}`、`XR_META_environment_depth`、眼动/手/控制器全套（`DIGEST_antigravity.md:56`）。设备特性含 `android.hardware.bluetooth_le.channel_sounding`（BLE 信道探测），**不含 UWB**：我对 `/tmp/claude-takeover` 全目录 grep `android.hardware.uwb`/`uwb` 无任何硬件命中（唯一「超宽带」命中是一篇 B 站视频标题里的「超宽带鱼屏」，`KIT/docs/research/claude-sweep/bili-space-pro.md:63`，与 UWB 无线电无关）。

### 2.1 相机透视帧能否给第三方 App 用

有三条路径，确定性不同：

1. **OpenXR 原始相机帧（官方支持、最正规）**：官方文档《Camera image data management》（本机已抓取 `/tmp/claude-takeover/research-pico-dev/doc-camera.txt`）说明 `PXR_CameraImage` 封装 `XR_PICO_camera_image` + `XR_EXT_future` 异步，可枚举相机（含 color perspective camera）、查分辨率/帧率/内外参、循环 Acquire/Release 原始帧；系统要求 PICO 4 Ultra 5.15+ 或 **Project Swan + PICO OS 6**；前置条件是 Manifest 声明 `android.permission.CAMERA` 并运行时申请（`doc-camera.txt:17-20`、`:98`）。真机运行时已枚举该扩展（`DIGEST_antigravity.md:56`）。Kit 的官方调研同样记录该矩阵，并注明 Unity 侧 `PXR_CameraImage` 明确支持 Project Swan + OS 6（`KIT/docs/research/claude-sweep/pico-official-dev.md:12`、`:59`）。Kotlin/Spatial Compose 侧 6.3.4 Dokka 模块清单为 `foundation/core/ui/.../sense(base/world/mesh/plane/keyboard)/tracking(...)/ml(securemr/readback)`，**没有独立 camera 包**；Spatial Compose 应用能否直接拿彩色相机帧（不走 SpatialML 或 OpenXR/Unity）当时标注【待验证】（`pico-official-dev.md:204`、模块清单 `:235`）。Kit 仓有 `examples/openxr-native/openxr_probe.cpp` 探针但尚未 NDK 编译。
2. **SpatialML SecureMR / Readback（Kotlin 原生路径）**：依赖 `com.pico.spatial.ml:securemr`（相机帧与张量不出沙箱）和 `:readback`（`readbackContentSuspend()` 回读结果张量），首选 `.tflite`（LiteRT，系统调度高通 NPU/QNN）；官方有 `PICO-Spatial-SDK-Sample-SpatialML`（2026-11-24 更新，含检测/识别/数字识别）和 `pico-cli spatialml pipeline`（`pico-official-dev.md:60`、`:120`；能力对比另见 `KIT/docs/PLAYSTATION_AND_BEYOND_VISION.md:75-76`）。对标记检测而言，它适合跑学习模型；若要在帧上跑 OpenCV/AprilTag，需要确认 readback 能否拿到可用的 YUV/RGB 帧。
3. **普通 Android Camera2**：设备 Camera2 服务确实暴露两路 RGB 且能出 1080p30（`DIGEST_antigravity.md:55`），但 scrcpy 取流走的是 adb shell 身份；普通侧载 Spatial Compose App 持 `CAMERA` 运行时权限能否打开 VST 相机，PICO 是否另有 `com.picovr.permission.*` 相机权限，尚无本机结论（`pico-official-dev.md:59` 明确列【待验证】）。这是 Day 1 探针的第一项。

**结论**：相机帧对应用可用有官方依据（OpenXR 路径最硬），但 Kotlin 纯 Spatial Compose 直取相机帧未验证。3 天计划把「相机通路探针」作为第一优先级，且准备了不依赖相机的 Mesh 锚定兜底。

### 2.2 SpatialML / OpenXR 场景理解

- 场景几何是现成能力：Spatial Mesh（顶点/索引/逐顶点 16 类语义）、平面检测、dToF 深度与虚实遮挡、本地持久空间锚点（每应用最多 1024 个、召回半径 5m、应用私有）（`pico-official-dev.md:12`）；OpenXR 扩展含 scene_capture/semi_auto/auto、spatial_mesh/plane/anchor(_sharing)、`XR_META_environment_depth`（`DIGEST_antigravity.md:56`）。Spatial Compose 6.3.4 有 `com.pico.spatial.sense.mesh/plane` 模块（`pico-official-dev.md:235`）。
- 端侧识别算力真实：SM8850P 有 FastRPC NPU 节点 nsp1000 + libcdsprpc/OpenCL（`DIGEST_antigravity.md:56`），SpatialML/LiteRT 通路有官方样例。但「自训/微调一个家庭设备检测器并在 2 周内达到演示可靠」风险高；COCO 预训练类只有 tv/laptop/cell phone 等粗类，认不出「Q990H 电视」「米家摄像头」这类具体设备。
- OpenXR 还枚举了 `XR_PICO_image_tracking`（`DIGEST_antigravity.md:56`），这是系统级图像追踪（类似 AR 参考图），可作为标记/图片定位的备选，但它面向参考图、未必支持 AprilTag 字典与单码 6DoF 位姿，需要查官方文档与真机验证。

### 2.3 QR / AprilTag 标记（推荐的物理 grounding 主力）

- 做法：在目标设备上贴一张打印的 AprilTag（tag36h11，建议 5–8cm）或 QR 码（也可直接用手机/设备屏幕显示）。头显相机帧经 §2.1 任一路径取得后，用 ZXing（QR，纯 Kotlin/Java，集成最快）或 OpenCV `aruco`/AprilTag（角点 + `solvePnP`，已知标记物理尺寸和相机内参即得 6DoF 位姿）检测；标记位姿结合 HMD 位姿与相机外参变换到世界坐标，驱动/更新 PICO WorldAnchor。
- 标记与设备的绑定两种方式：(a) 码内容编码绑定令牌（如 `NSBIND:<bridge-device-id>`，由桥的 anchors API 生成），扫到即自动对应；(b) 码只提供位置，App 把当前发现列表里的候选设备做成凝视确认卡，用户捏合确认一次。**推荐 (b) 为主、(a) 为辅**：同型号设备多、IP 会变，人工一次确认最稳，也符合「低置信度不自动绑定」。
- 优点：确定性、可测试（位姿/绑定纯逻辑可 JVM 单测）、演示可复现、不依赖模型精度；标记本身就是「用户放置一次的房间锚点」的可视化。缺点：需要贴码（比赛演示和 home-lab 可接受；产品化可演进为 Mesh 锚定 + ML）。
- 隐私：相机帧只在端侧用于标记检测，不上传；需要权限用途说明。

### 2.4 BLE / mDNS / SSDP 邻近与「用户放置一次」的房间锚点

- **身份发现已经真实**：mDNS/DNS-SD、SSDP/UPnP、ONVIF、ARP/OUI、TCP 扫描五引擎（§1.4），设备有 IP/MAC/厂商/服务宣告/型号。这些回答「网络上有什么设备、是什么」。
- **空间位置由锚点注册表回答**：桥已有 `/api/v1/anchors` 路由（`server.go:83-84`，GET 根路由、DELETE 需 `config:write`），Android 端有 `anchorRepo`、`syncRemoteAnchors`（`NetSightViewModel.kt:1314`）和 WorldAnchor 创建（`:845-850`）。C 路径把它升级为「空间锚点 ↔ 发现设备 ↔ 协议实体」的绑定注册表（即兄弟调研里的 GeoBind-lite，`KIT/docs/research/claude-brainstorm/iot-hack.md:37,403-421`）：每条绑定存 `worldAnchorUuid`、标记 id/类型、Mesh 交点、设备 id、来源证据（mdns/ssdp/onvif/arp/ble）、置信度、`confirmedByUser`、房间。持久化用 PICO WorldAnchor + 桥 JSON 双写，重启恢复。
- **Mesh 射线锚定（零标记兜底/主力之一）**：Full Space 中凝视/手柄射线与 Spatial Mesh/Plane 求交，命中真实设备表面（电视边框、摄像头机身、插座面板），捏合确认即把锚点放在真实交点。这替换 `NetSightViewModel.kt:841` 的固定 1.65m 投影。dToF + Mesh 提供真实深度和遮挡（`pico-official-dev.md:12`）。
- **BLE 邻近增强**：Android `BluetoothLeScanner` 可在头显端采集周边 BLE 广播/RSSI（需 Android 12+ `BLUETOOTH_SCAN`/`BLUETOOTH_CONNECT` 运行时权限），用于在多个同型设备间做粗粒度就近排序和「你附近的设备」提示；桥侧可融合 HA BLE 代理。RSSI 只能粗定位，不做精确坐标。设备有 BLE Channel Sounding 特性（`DIGEST_antigravity.md:56`），理论上可做米级测距，但第三方 App 调用 API 与 PICO OS 6 开放情况未验证，只列实验项。
- **mDNS/SSDP 与空间锚点的关系**：协议发现负责「设备身份和控制通道」，锚点负责「它在房间哪里」；两者通过用户确认绑定，而不是靠网络信号猜位置。

### 2.5 UWB

本机取证的特性清单没有 UWB（§2 开头 grep 证据）。PICO Space Pro 公开规格与系统特性均未见 UWB 无线电。**计划和文案不得出现 UWB 定位/测距承诺**；若未来外接 UWB 标签/ dongle（USB-C 或 BLE 网关），只能作为独立配件实验，不进 2 周范围。

### 2.6 平台可行性总评

| 能力 | 状态 | 对 C 路径的意义 |
| --- | --- | --- |
| 眼动/手势/手柄射线 | 真机 Provider 已在代码启动（`SpatialTrackingController.kt:355-358`），权限 main Manifest 曾声明 | 交互输入可用；PR 分支需恢复权限声明+运行时申请 |
| Spatial Mesh/Plane/dToF | 真机扩展与 SDK 模块齐备，Kit 调研确认 | Mesh 射线锚定可做真实深度，是零标记主路径 |
| 持久 WorldAnchor | 代码已用 `createWorldAnchor`，桥有 anchors API | 绑定持久化骨架已存在，需扩展为注册表 |
| 相机原始帧 | OpenXR `XR_PICO_camera_image` 官方支持 Swan/OS6 + CAMERA；运行时扩展已枚举；Kotlin 直取路径待验证 | 标记检测的前提；Day 1 探针消险 |
| SpatialML/LiteRT NPU | 依赖与官方样例齐备 | 仅用于候选检测增强，不做关键依赖 |
| QR/AprilTag | 纯软件，ZXing/OpenCV 成熟 | 3 天闭环的定位主力 |
| mDNS/SSDP/ONVIF/ARP | 五引擎已实现且测试全绿 | 设备身份与控制，直接复用 |
| BLE 扫描/RSSI | Android 标准 API，硬件支持 BLE | 邻近排序增强 |
| BLE Channel Sounding | 硬件特性存在，App API 未验证 | 实验项 |
| UWB | 设备无此特性 | 不承诺 |

---

## 3. 推荐路径 C 的目标形态与最小闭环

**产品形态（一个 APK，两个入口）**：

1. 启动仍进 `ComputerPanel()`（PR 线的稳定首页：配对电脑 CPU/内存/GPU、最近采样、配对设置），保留 PR 的 host-only 安全会话和真机对账成果。
2. 面板内新增「进入 MR 空间雷达」入口（或深链/导航项），恢复 main 的 `NetSightHudScreen`（940×620dp 主 HUD）、`VideoStreamWindowScreen`（720×460dp 独立视频窗）、`NetSightStageScreen`（Full Space Stage）三容器注册；`NetSightApp.kt:11-15` 改为按入口/导航组合，而不是二选一。
3. 恢复 `LaunchActivity` 的 Back 分发（main 版 OnBackInvoked 逻辑）和 Manifest 权限（眼动/手势/SPATIAL_DATA/多播/网络状态 + 新增 CAMERA），全部改为运行时按需申请，拒绝时给可见降级（当前 `SpatialTrackingController.kt:355-358` 的 `runCatching{}.getOrNull()` 会静默失败，遥测里 `eyeTrackingActive` 等字段已有，要接到 UI 状态）。
4. 新的物理定位层（替换 stub 与合成坐标）：
   - `MarkerDetector`（QR 先行）消费相机帧，输出 `(markerId, poseWorld, confidence)`；
   - `MeshAnchorResolver` 用射线-Mesh 求交输出真实表面点；
   - 两者都实现/替换 `SpatialDeviceDetectorHook` 或新增 `SpatialAnchorSource`，结果进入 `effectiveAnchorsForCurrentDevices()` 的优先来源（用户绑定锚点 > 标记/Mesh 真实锚点 > 合成弧兜底，且合成弧只用于平面 HUD 卡片布局，不再用于 Full Space 命中）；
   - 绑定注册表扩展 `/api/v1/anchors`（`server.go:83-84`）持久化 `anchor↔device`。
5. 闭环演示（一台设备即可成立）：戴上头显进 Full Space → 引导「把码贴在设备上，或凝视设备表面捏合放置锚点」→ 真实位置出现设备标记/卡片（深度遮挡）→ 凝视 0.42s/2.0s dwell 锁定（现有 `GazeOpticsFsm` 与 `NetSightHudScreen.kt:424` 的 `onGazeTick`）→ 锚点旁拉出真实视频窗（现有 Media3/桥 MJPEG/RTSP）→ 对真实设备执行一个动作（HA 灯/开关、ONVIF 快照或 PTZ、Cast、或电脑指标），高危动作走现有 1.5s Hold-to-Breach → 执行后有回执/回验。

**演示环境（避免在评审现场碰家人设备）**：docker-compose 起 Home Assistant + matter-server + 模拟 ONVIF/RTSP/DLNA/Cast（T42 已规划）；外加一台真实 RTSP 摄像头或 Mac 桥 `--capture-input` 屏幕采集（`stream.go` 已有该模式）作为「真实视频」主力；用户真实 HA/米家环境在授权后做一次只读+最小写验收并录屏。

---

## 4. 计划

### 4.1 三天计划（2026-12-04 ～ 12-06，目标：一个真实设备的空间闭环切片 + 路线闸门）

分支与协作：实施 lane 从 PR head `c0b3339` 切 `claude/mr-gaze-real`（`MASTER_BACKLOG.md:47` T41 已命名该分支）。Codex 正在 `feat/paired-computer-panel` 上活跃提交，Claude lane 不写该分支、不碰其工作区；合并时机由单一写入者协调。所有改动在新分支/新 PR，仓库当前对本备忘录任务只读。

**Day 1（12-04）：相机通路探针 + 入口恢复**

- 相机探针（最高风险，半天内出结论）：写一个最小 Spatial Compose/Android 探针（可放 `NS/android` 新 debug source 或 kit 的 examples，由实施 lane 决定；不在本任务内构建），按顺序验证：
  1. 普通 Camera2 打开 camera-id=0，ImageReader YUV→ZXing 解屏幕上显示的 QR；记录是否有权限/设备限制、分辨率、帧率、旋转（预期 180°，见 `DIGEST_antigravity.md:273`）；
  2. 若 Camera2 被限，用 NDK/JNI 走 `XR_PICO_camera_image`（参考 `/tmp/claude-takeover/research-pico-dev/doc-camera.txt` 与 `KIT/examples/openxr-native/`），验证 Acquire 帧与内外参；
  3. 若前两条不通，接 SpatialML `:readback` 验证帧张量可读。
  - 验收证据：真机日志/录屏证明某条路径拿到帧并解码出 QR；把结论写入 `KIT/docs/DEVELOPER_FIELD_NOTES.md` 或 NetSight `docs/`（实施 lane）。
- 入口恢复：`NetSightApp.kt` 双入口组合；恢复 `LaunchActivity` Back 分发（从 main `git show main:...LaunchActivity.kt` 取回）；Manifest 权限加回并接运行时申请；面板首页保留。
- 验收：Android CI 等价的 `testDebugUnitTest/lintDebug/assembleDebug` 本地或 CI 绿；现有 `HoldToBreachAndSpatialTest` 等不回归。

**Day 2（12-05）：真实锚定 + 单设备闭环**

- `MeshAnchorResolver`：Spatial Compose sense mesh/plane 射线求交，替换 `NetSightViewModel.kt:841` 固定 1.65m；无 Mesh 命中时明确提示「请对准设备表面」，不再伪造坐标。
- `MarkerDetector`（QR+ZXing）：帧→角点→位姿→世界坐标；先做「扫到码→在码位置放锚点→弹候选设备确认卡」。
- Stage 加世界空间标记层（改 `NetSightStageScreen.kt:61-215` 的纯控制条结构），标记/卡片按锚点世界坐标渲染。
- 接一台设备：Mac 桥屏幕采集或一路 RTSP → `VideoStreamWindowScreen` 真实出画；dwell 锁定 → Hold-to-Breach → 一个真实动作（建议 HA 一盏灯的开关或 ONVIF 快照，选现场最稳的一条）。
- 验收：60 秒真机录屏，画面中能看到锚点/标记与真实设备重合、视频窗在设备旁、动作有真实回执。

**Day 3（12-06）：测试固化 + 闸门评审 + 文案对齐**

- 为位姿变换、绑定融合、锚点优先级写 JVM 单测；`go test -count=1 ./...` 保持全绿（今天基线已验证 11 包全 ok）；Android 单测全绿；跑一次 30 分钟粗 soak。
- 闸门决策：相机三路径全失败且 Mesh 求交不可用 → 启动 B 方案（§0）；否则继续 2 周计划。
- 把 `docs/CONTEST_SUBMISSION_KIT.md` 的镜头脚本改成 Day 2 实际机制（§5.1），未验证镜头标「计划」。

### 4.2 两周计划（12-07 ～ 12-18，对齐 12-19 09:00 截稿；12-04–12-18 是 Swan 线下真机测期，`KIT/docs/CONTESTS_AND_AWARDS.md:15`）

| 时间 | 工作 | 验收 |
| --- | --- | --- |
| D4–D5（12-07/08） | 绑定注册表 GeoBind-lite：扩展 `/api/v1/anchors` 与 store（0600）、Android AnchorRepo 双写、绑定融合打分（OUI/型号/IP/标记码/RSSI/房间）、低置信度凝视消歧、锚点导入导出 | 绑定持久化单测；重启头显锚点恢复 |
| D6–D7（12-09/10） | Stage 世界渲染完善：深度遮挡标签、锚定视频窗跟随、视野外边缘提示、平面 HUD↔Full Space 切换；权限运行时流程与拒绝可见状态；BLE 扫描邻近排序（可选） | 真机走查 3 台设备；权限拒绝不黑屏不静默 |
| D8–D9（12-11/12） | 协议补齐：新增 `bridge/internal/dlna.go`（复用 `ssdp.go` 发现，补 SOAP AVTransport/RenderingControl）；docker-compose 靶场（HA+matter-server+模拟 ONVIF/RTSP/DLNA/Cast）；米家 token 获取指引；真实 HA/米家授权 E2E 至少一条写链路 | `go test` 新适配器测试；靶场一键起；真实环境录屏 |
| D10（12-13） | 主演示录制：3 设备脚本（摄像头/电视 + HA 灯或插座 + Mac 屏），每台贴码或一次锚定；90 秒主片 + 30 分钟 soak（`spacepro xr soak-test` 或等价）；zero-leak 脱敏 | 成片无 IP/序列号/人名；soak 无崩溃 |
| D11（12-14） | 安全批次（T43）：接线 `POST /api/v1/sessions/revoke`→`RevokeToken`；默认监听改 `127.0.0.1` 或首启显式 LAN 选择+警告；CORS 默认收紧到 loopback/配置源；补 revoke/scope 测试；写隐私政策与权限用途说明 | 安全测试通过；默认 `:9477` 不再暴露全网卡 |
| D12（12-15） | 商店/比赛材料：`vibelab.yaml` 补真实视频与截图、containers/features 与实际入口一致；README 顶层口径定稿；Release 工程说明（签名现状、构建命令）；中英 i18n 键 parity | 材料与 APK 行为逐项对照 |
| D13（12-16） | 全量验证：`KIT/scripts/verify-all-repos.sh` 对 netsight-mr 跑 Go race/交叉、web tsc/vitest/build、Android test/lint/assembleRelease/16KB/R1001、zero-leak；清理 PR 自动评论线程（只 triage，不 resolve 不回复，按看板规则） | 全绿证据存档 |
| D14（12-17） | 提交 Vibe Lab/比赛包（标题前缀 `【PICO Space Program 参赛作品】`，`CONTESTS_AND_AWARDS.md:15`），比 12-19 09:00 截止留 2 天缓冲 | 提交回执 |
| 12-18 | Swan 测期最后一天：真机复测提交包、录制备用素材 | 30 分钟 soak 终验 |
| 12-26 | 北京线下决赛路演脚本与 demo 备份（靶场 + 录屏双保险） | 路演流程彩排 |

评分对齐（`CONTESTS_AND_AWARDS.md:40,49,111`）：创新 25 分看重空间原生价值，多窗口是基本要求，30 分钟无崩溃是红线。C 路径同时满足「真实 WorldAnchor 实景锚定 + 独立视频窗多窗口 + 真实协议控制」，比 B 路径的单平面面板更贴评分表第 1 条（`:111` 明确反对「把平面手机页塞进单块悬浮框」）。

---

## 5. 营销文案现在必须改什么（今天就改，不等代码）

原则：**只描述已交付或已录屏验证的能力；把「看一眼任意真实设备自动识别」改成「贴码/一次锚定后，设备位置真实对齐」；历史 v0.2.0 材料必须标注演示边界。**

1. **`NS/docs/CONTEST_SUBMISSION_KIT.md`（最紧急）**
   - `:3` 参赛标题前缀下的产品名仍为「NetSight MR — 混合现实多协议局域网雷达与实时视频空间工作台」，可保留，但 `:37` 的 `0:00–0:15` 镜头脚本现在无法由 PR head 构建产出：原文「Gaze at a real LAN workstation/camera -> circular iris reticle … snaps on -> 2.0s dwell ring fills -> animated Bézier tether pulls out a crisp floating NetSightVideoStream window」。
   - 改为与 C 切片一致的脚本：「首次进入引导：在目标设备上贴 AprilTag/QR（或凝视设备表面捏合放置 Mesh 锚点，一次并持久保存）；看向该设备，锁定环在真实标记/表面位置闭合，2.0s dwell 后锚点旁拉出真实 RTSP/屏幕视频窗」。在 Day 2 录屏完成前，该镜头在 kit 中标 `[待真机验证]`，不得放进已完成素材清单。
   - `:50`  checklist 声称已有 `netsight-mr-v0.2.0-showcase.mp4`——资产确实存在（§1.4），但它是 main v0.2.0 的 Kiroshi 雷达网格 + 真实扫描数据展示，不是物理凝视闭环；kit 应把它标注为「LAN 扫描/HUD 证据」，另列 C 路径新片为「空间锚定闭环证据」。
2. **`NS/README.md`**
   - 顶层 `:1-15` 的面板口径已经诚实，保持。
   - 折叠区（`:17-375`）内的现在时旗舰承诺必须加边界声明，至少在 `<summary>` 后第一段加：「以下为 v0.2.0（main `67267ef`）历史描述。该版本的设备定位是卡片悬停与围绕用户的合成弧坐标，物理设备检测为未接线 stub；『凝视真实设备出画』的真实锚定闭环在 v0.3 路线中实现，决策与计划见 `pico-space-pro-kit-claude/docs/handoff/NETSIGHT_DIRECTION.md`。」重点修正句：`:307`「凝视摄像头 2 秒即可凌空拉出第三人称实时监控画面与设备 HUD」、`:60`/`:293` 把产品定义为「physical-device command deck」、`:74`/`:307` 对极客湾视频 `BV1KJkvzvEfP 07:20–07:46` 的复刻暗示、`:26` 的「PICO Space Program 2026 Ready」徽章链接到未修正的 CONTEST_KIT。更干净的做法是把折叠区整体移到 `docs/archive/README-v0.2.0.md`，README 只留当前产品。
3. **`NS/android/vibelab.yaml`**
   - 走 C：`videos: []`（`:16`）替换为 Day 10 真实切片；containers（`:47-49`）补回 Stage/视频窗容器；features（`:39-41`）保留 hand_tracking/mixed_reality 但要与实际权限/功能一致；description（`:7-15`）从「only computer readings」扩为面板 + MR 雷达的真实双入口描述。
   - 走 B：删除 `hand_tracking`、`mixed_reality` feature，slogan/description 维持电脑面板 + LAN 发现，containers 保持单个 planar；不要提交含 MR 承诺的商店页。
4. **GitHub 仓库元数据与 Release**
   - 仓库 description/topics 若仍写「2077 式设备透视」类口号，改为「PICO Space Pro 上的局域网多协议设备雷达与配对电脑状态面板」。
   - v0.2.0 Release 说明（资产已核验）补充一句能力边界：showcase 展示真实 LAN 扫描与协议栈，物理空间锚定在后续版本；不要在 Release  notes 或置顶 README 把 showcase 描述成「凝视真实摄像头闭环」。
   - PR #1 描述本身是诚实的（面板定位 + 真机采样），合并决策应与 C 路线绑定：建议先合面板线（或作为 C 分支的基底），再开 MR 恢复 PR；不要让 PR #1 以「NetSight 只剩电脑面板」的形态成为比赛提交的唯一代码，同时仓库文档还在卖 MR 旗舰。
5. **对外演示口径（路演/视频/社媒/评委问答）统一三句**：
   - 「网络发现和协议控制是真的：五个发现引擎、12 个适配器、Go 测试全绿、真机扫描截图和 Windows 采样对账。」
   - 「空间对齐在 v0.3 用标记或 Mesh 锚点做到设备级真实位置，锚点用户确认一次、持久恢复；我们不宣称端侧 AI 能自动认出任意设备。」
   - 「所有写操作有白名单、scope、1.5 秒长按确认和审计；演示用自建靶场和授权设备。」
6. **合规文案**：在提交前补隐私政策与权限用途说明（CAMERA 仅用于端侧标记检测、EYE/HAND_TRACKING 仅用于交互、多播用于 LAN 发现、LAN 凭据本地 0600 存储）；这也是 Vibe Lab/商店审核和零泄漏门禁的要求。

---

## 6. 决策建议给看板/编排方

1. 采纳路线 C，把 T41 的验收标准从「实现真实 DetectorHook（Camera2/SpatialML 输出世界坐标）替换空 stub」细化为「**标记/Mesh 锚定闭环优先，SpatialML 检测为候选增强**」，并把 Day 1 相机通路探针设为 T41 的第一个子任务和 C/B 闸门。
2. PR #1 不按现状直接合并为最终比赛形态；它的面板代码和 host-only scope 是 C 的底座。实施 lane 从 `c0b3339` 开 `claude/mr-gaze-real`，与 Codex 的面板分支保持单一写入者协调。
3. T42（DLNA/协议 E2E）、T43（安全批次）按 §4.2 排进 D8–D11；T43 中「sessions/revoke 接线 RevokeToken」「默认 127.0.0.1」「CORS 收紧」三项是低成本高收益，应在录屏前完成，避免演示机暴露在同网段。
4. 文案修正（§5 第 1、2 项）今天就可以由文档 lane 在 netsight-mr 之外的协调流程中准备补丁建议；本备忘录按任务约束只创建了本文件，未改 netsight-mr 任何文件。
5. 若 Day 3 闸门触发 B：保留 PR #1 面板线作为 v0.3 发布，MR 三容器与 Web App 打归档分支，CONTEST_KIT 改写为「多协议 LAN 雷达 + 配对电脑面板」参赛叙事——该叙事仍有 25 分创新项所需的真实多协议深度和多窗口（面板 + 桥 Web/视频）基础，但必须放弃「2077 物理凝视」传播钩子，传播预期同步下调。

---

## 附录 A：本次运行的验证命令与结果

- `git -C /Users/ln/Developer/Personal/netsight-mr status` / `git log --oneline -15`：分支 `feat/paired-computer-panel`，HEAD `c0b3339`，工作区干净；近期提交为 Windows 宿主采样与面板修复（`acd7bd9`、`c726c01`、`4130f06`、`c0b3339`）。
- `git diff --stat main...HEAD` / `git diff main...HEAD -- <file>`：67 文件 +2713/-292；逐行核对 NetSightApp.kt、LaunchActivity.kt、AndroidManifest.xml、web/main.tsx、README.md、vibelab.yaml 的增删。
- `grep -rn "pollDetections" NS --include="*.kt"`：仅 `SpatialTrackingController.kt:57,64`（声明+空实现），无调用方。
- `grep -rn "RevokeToken" NS/bridge --include="*.go"`：仅 `pairing.go:294-295` 定义，无调用方、无 HTTP 路由。
- `find NS/bridge -iname "*dlna*" -o -iname "*upnp*"`：无 DLNA 控制代码。
- `cd NS/bridge && go test -count=1 ./...`（2026-12-04）：11 个包全部 `ok`，无失败。
- `gh pr view 1 --repo Boulea7/netsight-mr --json ...`：OPEN/MERGEABLE，head `c0b3339`，CI run `47178747294` 四 job SUCCESS。
- `gh release view v0.2.0 --repo Boulea7/netsight-mr`：发布 2026-12-03T05:46:17Z，9 个资产（showcase.mp4 1,329,506B、双 APK、四桥二进制、SHA256SUMS、双 banner）。
- `grep -rn "android.hardware.uwb" /tmp/claude-takeover`：无命中；UWB 不存在于已取证设备特性。
- 平台事实引用：`KIT/docs/research/claude-sweep/pico-official-dev.md:12,59,60,120,204,235`、`KIT/docs/PLAYSTATION_AND_BEYOND_VISION.md:62,75-76`、`KIT/docs/CONTESTS_AND_AWARDS.md:15,40,49,111`、`KIT/docs/handoff/MASTER_BACKLOG.md:46-49`、`/tmp/claude-takeover/understand/DIGEST_antigravity.md:55-56,273,378`、`/tmp/claude-takeover/research-pico-dev/doc-camera.txt:17-20,98`。

## 附录 B：关键文件索引（NetSight 仓）

- 假检测接缝：`android/app/src/main/kotlin/dev/netsight/mr/spatial/SpatialTrackingController.kt:54-65,333-370`
- 合成锚点：`android/app/src/main/kotlin/dev/netsight/mr/ui/NetSightViewModel.kt:176,482-506,612-613,836-883,1418-1452`
- 卡片 hover：`android/app/src/main/kotlin/dev/netsight/mr/ui/NetSightHudScreen.kt:204,603-640`
- 空 Stage：`android/app/src/main/kotlin/dev/netsight/mr/ui/NetSightStageScreen.kt:61-215`
- PR 入口：`android/app/src/main/kotlin/dev/netsight/mr/NetSightApp.kt:8-15`、`platform/LaunchActivity.kt:1-5`、`AndroidManifest.xml:3-48`
- 新面板：`android/app/src/main/kotlin/dev/netsight/mr/ui/ComputerPanel.kt`、`network/HostMonitor.kt`；`web/src/ComputerPanel.tsx`、`web/src/main.tsx`、`web/index.html:6-7`
- 桥路由/鉴权/CORS：`bridge/internal/server/server.go:72-88,100-151`
- 配对/撤销/TTL：`bridge/internal/pairing/pairing.go:28,96-103,186-213,294-295,352-361`
- 默认监听：`bridge/cmd/netdeck-bridge/main.go:30`、`bridge/internal/config/config.go:139,184`
- 发现/适配器/流：`bridge/internal/discovery/`（mdns_browser.go、ssdp.go、onvif_disc.go、arp_probe.go、oui.go、scanner.go）、`bridge/internal/adapters/`（miio.go、homeassistant.go、matter.go、onvif.go、chromecast.go、webos.go、tizen.go、airplay.go）、`bridge/internal/stream/stream.go:284-313` 与 `stream_test.go:39-72`
- 待修文案：`docs/CONTEST_SUBMISSION_KIT.md:3,37,50`、`README.md:1-18,26,74,307,375`、`android/vibelab.yaml:5-16,39-49`

---

## 复核（第二审）

- 复核时间：2026-12-04。复核身份：独立第二审（只读）。方法：本人重跑 `git status/log/diff/show/grep`、`gh pr view/run view/release view/api` 只读查询，并在 `NS/bridge` 重跑 `go test -count=1 ./...`（仅写 Go 构建缓存；复核结束后 `git status --short` 仍为空，未向 NS 仓写入任何文件）。未跑 Gradle/npm，未接触头显，未在 GitHub 发评论。
- 基线漂移检查：复核时刻 `NS` 仍在 `feat/paired-computer-panel`，HEAD 恰为 `c0b3339cde3754e792aab252f9dd496b7291354d`，工作区干净；`main` 仍为 `67267ef12a5e2be0d7f77d8125a53719ba798502`。备忘录引用的代码行号在当前代码上逐条可复现。
- 总评：选取 8 条最承重的事实主张独立复核，结果 **✅ 属实 6 条、⚠️ 部分属实 2 条、❌ 不符 0 条**。备忘录的事实主干（空检测 stub、合成 1.65m 坐标、PR 入口替换与权限删除、安全缺口、真实协议/视频栈、设备平台事实）全部被代码或只读 API 证实；发现的问题集中在次要计数与个别行号/路径引用，无一推翻路线 C 的论证基础。

### 主张 1（§1.1）：物理设备检测是空 stub，`pollDetections` 全仓无调用方，检测循环从未运行 —— ✅ 属实

- `grep -rn "pollDetections" android --include="*.kt"` 仅命中两处：`spatial/SpatialTrackingController.kt:57`（接口声明 `fun pollDetections(): List<SpatialMlDetection>`）与 `:64`（`SpatialMlRelaxMrStubDetector.pollDetections() = emptyList()`）。
- 逐行读 `SpatialTrackingController.kt:42-65`：`SpatialMlDetection` 数据类在 `:42-49`；接口 `:54-58`；stub 类 `:60-65`，`providerName = "SpatialML Hook (Ready)"`（`:61`）、`isHardwareBacked = false`（`:62`）；类注释「Extensible SpatialML / Camera2 physical device detector hook」在 `:51-53`，确无任何相机/SpatialML 接入。
- stub 仅在 `:333` 作为构造默认参数实例化；对 `detectorHook` 的全部使用是 `:336` 与 `:370` 读取 `providerName` 填入遥测（默认 `detectorStatus` 同字符串见 `:78`），没有任何轮询调用。
- 同控制器四个真实 Provider 在 `:355-358` 的 `runCatching { ...start() }.getOrNull()` 中启动，与备忘录一致。结论「输入是真的、物理设备定位环是空的」成立。

### 主张 2（§1.2）：主 HUD「凝视」是 Compose 卡片 hover；Full Space 射线命中的是围绕用户固定 1.65m 的合成弧坐标；手动钉锚也固定 1.65m、无 Mesh 求交；Stage 无世界标记层 —— ✅ 属实

- 合成弧逐字核对：`ui/NetSightViewModel.kt:1418` `fun effectiveAnchorsForCurrentDevices()`；`:1425` `val angleRad = ((vx - 0.5f) * 1.3f).toDouble()`；`:1432` `worldX = (sin(angleRad) * 1.65).toFloat()`；`:1434` `worldZ = (-cos(angleRad) * 1.65).toFloat()`，距离常量确为 1.65m。
- 钉锚：`pinWorldAnchorForDevice`（`:837` 起）在 `:841` 调 `SpatialRayMath.projectAnchorPoint(ray, distanceMeters = 1.65f)`；无射线时回退 `Triple(existing?.worldX ?: 0f, existing?.worldY ?: 1.25f, existing?.worldZ ?: -1.65f)`（`:843`）。全 `android/app/src/main/kotlin` 树 grep `Mesh|Raycast|Plane`（与 mesh 变量名无关的模式）**零命中**，即不存在任何 Mesh/深度求交代码；`createWorldAnchor`（`SpatialTrackingController.kt:503`）直接接收 x/y/z。
- 卡片缺省锚点：`ui/NetSightHudScreen.kt:603-612` 的 `SpatialDeviceAnchor(... worldX = 0f, worldY = 1.25f, worldZ = -1.65f)`（三行在 `:609-611`）。
- 2D hover 链路：`NetSightHudScreen.kt:623-634` 的 `pointerInput` 内 `PointerEventType.Enter -> onHover(device.id)`（`:629`）、`Exit -> onHover(null)`（`:630`）；`:204` 接线 `onHover = controller::onPointerHover`；`NetSightViewModel.kt:612-614` 的 `onPointerHover` 仅赋值 `hoveredDeviceId`（字段声明 `:176`）。
- Full Space 射线：`NetSightViewModel.kt:488` 与 `:496-498` 两处调 `SpatialRayMath.findRayHitDeviceId(it, effectiveAnchorsForCurrentDevices())`；非 POINTER 源在 `:500-502` 用射线结果覆盖 `hoveredDeviceId`。dwell 常量 `FAST_DWELL_MS = 420L`、`GEEKERWAN_DWELL_MS = 2000L` 在 companion 中属实；`fsm.onGazeTick(...)` 调用点在 **`NetSightViewModel.kt:424`**（`GazeOpticsFsm.kt:89` 定义）——备忘录 §3 写的「`NetSightHudScreen.kt:424` 的 `onGazeTick`」文件引用有误（Hud `:424` 是参数列表中的 `onRequestMjpegFallback`），但 dwell 机制本身真实存在。
- Stage：`NetSightStageScreen.kt` 确为 215 行；grep 无 `Canvas`/3D 标记层；主体是居中 Hold-to-Breach 确认卡（`:61-100`，`HoldToBreachRing` 在 `:87`）与底部 PIN 按钮行，点击在 `:198` 调 `controller.pinWorldAnchorForDevice(device)`。备忘录对 Stage 的定性准确。

### 主张 3（§1.3）：PR 相对 main 为 67 文件 +2713/-292；当前入口只注册 `ComputerPanel()` 单容器；main 版注册 HUD/视频窗/Stage 三容器；`LaunchActivity` 退化为空类；Manifest 删除五项权限且 back 回调标志残留 —— ✅ 属实

- `git diff --stat main...HEAD` 末行原文：`67 files changed, 2713 insertions(+), 292 deletions(-)`；`git diff --name-only main...HEAD | wc -l` = 67；merge-base 即 `67267ef`。
- 当前 `NetSightApp.kt` 全文 15 行：`:8-9` 保留 `VIDEO_STREAM_WINDOW_ID`/`NETSIGHT_MR_STAGE_ID` 常量；`:11-15` 仅 `DefaultWindowContainer { PicoTheme { ComputerPanel() } }`。`platform/SpatialApplication.kt:10`（备忘录只写 `SpatialApplication.kt:10`，实际路径在 `platform/` 下）仍调 `launch { netSightMainApp(this) }`，签名已简化为单参数。
- `git show main:android/app/src/main/kotlin/dev/netsight/mr/NetSightApp.kt`（59 行）确有三容器：`DefaultWindowContainer { NetSightHudScreen(...) }`（`:32-36`）、`WindowContainer(id = VIDEO_STREAM_WINDOW_ID, defaultSize = WindowContainerSize(720.dp, 460.dp, ...))`（`:38-49`）、`Stage(id = NETSIGHT_MR_STAGE_ID, immersion = Immersion(0, 0, 100))`（`:51-58`），与备忘录引用一致。
- 当前 `platform/LaunchActivity.kt` 全文 5 行，仅 `class LaunchActivity : SpatialLaunchActivity()`；main 版 53 行（含 OnBackInvoked/API32 分发），`git diff main...HEAD -- LaunchActivity.kt` 为 59 行 diff。
- 权限逐项核对：当前 `AndroidManifest.xml:3` 只剩 `android.permission.INTERNET`，`android:enableOnBackInvokedCallback="true"` 在 `:10`（无对应回调注册）；`git show main:...AndroidManifest.xml` 中 `ACCESS_NETWORK_STATE` 在 `:5`、`CHANGE_WIFI_MULTICAST_STATE` 在 `:6`、`com.picovr.permission.SPATIAL_DATA` 在 `:8`、`com.picovr.permission.EYE_TRACKING` 在 `:9`、`com.picovr.permission.HAND_TRACKING` 在 `:10`，行号全部精确。

### 主张 4（§1.3、§5）：MR 旧代码成死代码、README 半收敛、CONTEST_KIT 仍是 main 版夸大脚本、vibelab 口径与入口不一致 —— ⚠️ 部分属实（核心结论成立，多处行号/路径引用有误）

- 死代码主体证实且比备忘录更强：`web/src/App.tsx` 实测 **28,163 字节**（与备忘录一致）、846 行；在 `web/src` 生产代码中 grep 不到任何 `import App`；唯一引用是测试 `web/src/components/__tests__/App.test.tsx`，但 import 在 **`:3`**（`import { App } from '../../App'`），备忘录写的 `:12` 是该测试内 mock WebSocket 的代码行，引用行号错误。
- Android 三个屏幕行数精确：`NetSightHudScreen.kt` 1708、`NetSightStageScreen.kt` 215、`VideoStreamWindowScreen.kt` 214。对三个类名在整个 `android/app/src`（含 test/androidTest）做排除自身文件的 grep，**零命中**——即不仅无生产调用方，也没有任何 Android 测试按类名引用它们（备忘录「除自身和测试外无生产调用方」的措辞暗示有测试覆盖这三个屏幕，实际未见；CI 的 Android 测试覆盖的是控制器/FSM 等）。备忘录所称「grep 仅命中 `NetSightViewModel.kt:157-159` 的注释和 `NetSightApp.kt:8-9` 的常量」中，VM `:155-160` 注释提到的是三个**容器 ID**（`NetSightOpticsDeck`/`NetSightVideoStream`/`NetSightMRStage`）而非屏幕类名；且两个常量并非「已无使用方」——它们仍被死屏幕自身引用（`VideoStreamWindowScreen.kt:37,65,130`、`NetSightHudScreen.kt:76-77,138,151-152,268`）。准确表述是：常量与屏幕只在不可达的旧 MR 代码簇内部互相引用，从 `NetSightApp` 入口不可达。
- 新面板文件规模全部核对无误：`ui/ComputerPanel.kt` 568 行且 `:77` `private enum class PanelPage { Home, Settings, Pair, History }`；`network/HostMonitor.kt` 136 行；`web/src/ComputerPanel.tsx` 312 行；`web/src/bridge/host.ts` 156 行；`ComputerPanel.test.tsx` 198 行但实际路径是 **`web/src/components/__tests__/ComputerPanel.test.tsx`**（备忘录路径列表写成 `web/src/ComputerPanel.test.tsx`）。PR 新增 5 张 `docs/media/*.webp`（`git diff --name-only` 列出 paired-computer-headset、paired-computer-opaque、host-metrics-headset、windows-recent-samples、windows-samples-decimal），与「5 张新图」一致；`docs/media/optics-hud.png` 实测 1,236,834 字节（≈1.2MB）。
- README 半收敛证实：`:1-15` 为诚实中文面板说明（含 Windows 三次采样 7.4%/4.8%/4.6%、内存 59.4%，与 PR body 中数字一致——`gh pr view 1 --json body` grep 到全部四个数值）；`:17` `<details>`、`:18` `<summary>`、`:375` `</details>` 行号精确；折叠区内被点名的夸大句逐字命中：`:60` 英文「physical-device command deck」、`:74` 极客湾 `BV1KJkvzvEfP 07:20–07:46` 复刻暗示、`:293` 中文「多协议物理设备指令舱」、`:307`「凝视摄像头 2 秒即可凌空拉出第三人称实时监控画面与设备 HUD」。一处行号错误：「PICO Space Program 2026 Ready」徽章链接 `docs/CONTEST_SUBMISSION_KIT.md` 实际在 **`README.md:30`**（`:26` 是 PICO OS 6 徽章）；但徽章确实位于折叠区内且链接未修正的 CONTEST_KIT，实质判断成立。
- `docs/CONTEST_SUBMISSION_KIT.md` 确不在 PR 改动文件列表中（`git diff --name-only main...HEAD | grep -i contest` 无结果）；`:3` 参赛标题前缀与产品名、`:37` 的 `0:00–0:15` 镜头脚本（「Gaze at a real LAN workstation/camera -> circular iris reticle … 2.0s dwell … Bézier tether pulls out … NetSightVideoStream」）、`:50` checklist 声称已有 `netsight-mr-v0.2.0-showcase.mp4` 均逐字核对无误。
- `android/vibelab.yaml` 核对：`:5` name `NetSight MR`、`:6` slogan「A shared-space system monitor for your paired computer.」、`:16` `videos: []`、`:39-42` features 仍列 `hand_tracking`/`mixed_reality`/`controller_support`、`:47-49` containers 只剩 `NetSightOpticsDeck` 且 `form: "planar"`——与纯面板入口不一致的判断成立。

### 主张 5（§1.5）：桥默认监听 `:9477`、CORS 默认 `*`、`RevokeToken` 已定义但无调用方且无撤销路由 —— ✅ 属实

- `bridge/cmd/netdeck-bridge/main.go:30`：`flag.String("listen", ":9477", ...)`；`bridge/internal/config/config.go:139` `Listen: ":9477"`（同块 `:140` `CORSAllowOrigin: "*"`），`ApplyDefaults` 回填在 `:182-186`（Listen 赋值 `:183`、CORS 赋值 `:185`；备忘录引 `:184` 为回填位置，差 1–2 行）。
- `bridge/internal/server/server.go`：`withCORS` 中 `allowOrigin := "*"`（`:100`），可由 `Config.Server.CORSAllowOrigin` 覆盖（`:101-102`），通配时写 `Access-Control-Allow-Origin: *`（`:107`）。
- 路由表 `:72-88`：`/api/v1/host` 用 `pairing.HostReadScope`（`:77`，`HostReadScope = "host:read"` 定义于 `pairing.go:28`）；`/api/v1/anchors` 为 `s.handleAnchorsRoot`（`:83`）、`/api/v1/anchors/`  DELETE 要求 `config:write`（`:84`）；`/api/v1/actions/confirm|execute` 均要求 `actions:execute`（`:85-86`）；**没有** sessions/revoke 路由。`requireAuth` 在 `:126`，无 token 返 401 在 `:131`，旧 `telemetry:read` 兼容 host scope 在 `:139`，scope 不足返 403 在 `:141`，与备忘录引用一致。
- `grep -rn "RevokeToken" bridge --include="*.go"` 仅命中 `pairing.go:294-295` 的注释与方法定义，全桥无调用方。配对参数：CodeTTL 10 分钟（`pairing.go:98-99`）、SessionTTL 7 天（`:100-101`）、ConfirmTTL 30 秒（`:102-103`）；`ClaimForPanel(..., hostOnly bool)` 在 `:187`，host-only 会话 scopes 被裁为 `[]string{HostReadScope}`（`:232-233`）；`IsLoopbackRequest` 在 `:352-353`。
- 补充（实时治理状态，备忘录已声明未拉线程明细）：本次用 GraphQL 查 PR #1 reviewThreads 为 **42 条线程、38 条未解决**，按作者：`cubic-dev-ai` 34 条/30 未解决、`sourcery-ai` 7/7、`chatgpt-codex-connector` 1/1。备忘录引用看板快照的「25 条未解决」在当前时刻已不可复现且明显偏小（线程随 Codex 持续推送与机器人复审增长）；定性「大量未解决自动评审线程」成立且更严重。另注意备忘录 §1.3 称「CodeRabbit/Sourcery 因 <10 star 跳过」指 CI check 状态，而 Sourcery 实际留有 7 条评审线程，两者不矛盾但引用时宜区分。

### 主张 6（§1.4）：五引擎发现、12 个协议适配器、miIO 加密、拒绝假帧的视频链路与 DLNA 缺失等「真能力」细节 —— ✅ 属实

- 发现引擎行数与引用值**逐一精确**：`mdns_browser.go` 825、`ssdp.go` 256、`onvif_disc.go` 215、`arp_probe.go` 221、`oui.go` 215、`scanner.go` 982（六文件合计 2714 行，备忘录「约 2,500 行」偏保守但可接受）。`scanner.go:162` 有界探测超时 `260*time.Millisecond`；`:526` 注释「CastV2 on port 8009 works directly over local LAN without a pairing PIN!」；`protocolFromPort` 在 `:630`，`case 8123`（HA）`:632`、`case 8009`（CastV2）`:636`。Android `network/LanRadarDiscovery.kt` 331 行，`_netsight._tcp.`（`:32`）与 `_gazedrop._tcp.`（`:40`）属实。
- 适配器数量核对：`bridge/internal/adapters/` 非测试 Go 文件 11 个、目录含测试共 5,088 行（非测试 4,557 行，「约 4,900 行」为约数）；`cmd/netdeck-bridge/main.go:93-111` 实际构造并在 `:114` 注册 **12 个 Adapter 实例**：homeassistant、matter、miio、onvif、webos、tizen、chromecast、airplay、local_host（macos_host.go）、ssh、adb、wol（后三个同在 `compute.go`）。备忘录「12 个协议适配器」按接线实例计数正确；其点名文件行数全部精确：homeassistant.go 791、matter.go 426、onvif.go 486、chromecast.go 490、webos.go 310、tizen.go 236、airplay.go 159、macos_host.go 296、compute.go 402、adapter.go 587。
- miIO 加密核对：`miio.go:86-87` 强制 token 16 字节；`DeriveMiIOKeyIV`（`:84-97`）为 key=MD5(token)、IV=MD5(key||token)；`EncodeMiIOPacket` 注释（`:99-101`）明确 AES-128-CBC + MD5 校验和。
- 视频诚实错误：`stream/stream.go` 774 行；快照/MJPEG 两条路径在 `:283-287` 与 `:309-313` 分别返回 503 `video_source_unavailable` / 404 `no_video_source` JSON；`stream_test.go:39` 测试名确为 `TestNonVideoDeviceReturnsHonestErrorNotProceduralFakeJPEG`，`:39-72` 断言非视频设备快照与 MJPEG 均 404 且 body `error=no_video_source`、绝不返回程序化假 JPEG。Android `ui/HardwareVideoPlayer.kt` 409 行、`actions/engine.go` 1112 行、`engine_test.go` 317 行均与引用一致；`.github/scripts/zero_leak_audit.py` 存在。
- DLNA/UPnP 控制不存在：`find bridge -iname "*dlna*" -o -iname "*upnp*"` 无文件；全桥 grep `AVTransport|RenderingControl` 零命中；`upnp` 字样仅出现在 `ssdp.go` 的 M-SEARCH/设备描述 XML 解析（发现层），与 T42 待补判断一致。

### 主张 7（§1.4 第 6 条、附录 A）：`go test` 全绿基线、PR/CI/Release 状态与资产清单 —— ⚠️ 部分属实（主结论与元数据精确，两处计数错误）

- 本人在同一 HEAD `c0b3339` 重跑 `go test -count=1 ./...`：**无失败**；输出 10 个 `ok` 包（actions 0.319s、adapters 0.787s、config 0.684s、discovery 0.314s、mdns 0.668s、pairing 0.314s、server 2.111s、store 0.284s、stream 0.788s、telemetry 0.955s）加 2 个 `[no test files]`（`cmd/netdeck-bridge`、`internal/wsclient`），共 12 个包目标。备忘录「11 个包全部 ok」的计数与 `go test` 实际输出不符（既不是 11 个包，也不是 11 个 ok；但「测试全绿」的实质结论成立）。
- `gh pr view 1` 实时返回：state `OPEN`、mergeable `MERGEABLE`、headRefOid `c0b3339cde3754e792aab252f9dd496b7291354d`，与备忘录完全一致。
- CI run `47178747294`（headSha `c0b3339`，createdAt `2026-12-03T18:52:46Z`）经 `gh run view` 确认 4 个 job 全部 `success`：「Go Bridge (vet, race tests, cross-compile)」「Android Spatial Compose (test, lint, Debug/Release APK, 16KB ELF & R1001)」「Zero-Leak, Skill & Docs Hygiene Audit」「WebSpatial Client (typecheck, test, build)」，与备忘录的四 job 描述一致。
- `gh release view v0.2.0`：publishedAt `2026-12-03T05:46:17Z` 精确；9 个资产；`netsight-mr-v0.2.0-showcase.mp4` 1,329,506B、`debug.apk` 45,416,134B、`release.apk` 36,524,454B 全部精确；`SHA256SUMS.txt` 内容与资产对应。
- **计数错误（建议勘误）**：备忘录两处称 Release 含「四平台桥二进制 tar.gz」（§1.4 第 6 条与附录 A；`DIGEST_repos.md:41` 同样写法），但 Release 资产与 SHA256SUMS 中桥二进制只有 **3 个 tar.gz**：`netdeck-bridge-v0.2.0-darwin-arm64`（3,619,973B）、`linux-amd64`（3,848,633B）、`linux-arm64`（3,459,657B）。`.github/workflows/ci.yml:32-37` 的交叉编译矩阵确实构建 4 个目标（含 `GOOS=windows GOARCH=amd64` 的 `.exe` 与 Windows 测试二进制），但 Windows 桥未作为 v0.2.0 Release 资产上传。备忘录自己的资产计数「9 个资产」（2 APK + 3 桥 + mp4 + 2 banner + SHA）也与「四桥」矛盾。

### 主张 8（§2、§2.5、附录 A）：PICO Space Pro 设备/平台事实（无 UWB、双 RGB 相机 1080p30 与 180° 旋转、OpenXR 厂商扩展清单、KIT 调研与看板行号） —— ✅ 属实

- 复读 `/tmp/claude-takeover/understand/DIGEST_antigravity.md:55-56` 及 `:273` 附近：相机清单（4× OG0VE1B 角部 6DoF、2× OG01A1B 侧部、4× OV02C1B 眼动、2 路 RGB VST、1× Sony IMX611 dToF）、Camera2 仅 2 个 RGB（camera-id=0 后置 1920×1080@30、camera-id=1 前置）、scrcpy `--video-source=camera` 28.67fps 且画面旋转 180°、特性含 `android.hardware.bluetooth_le.channel_sounding` 与 FastRPC nsp1000、`libpxrruntime.so` 171/172 厂商扩展枚举含 `XR_PICO_camera_image`、`XR_PICO_image_tracking`、`XR_PICO_spatial_mesh/plane/anchor(_sharing)/sensing/room_tracking`、`XR_PICO_secure_mixed_reality`、`XR_PICO_readback_tensor_{opengl,vulkan}`、`XR_META_environment_depth` 及眼动/手/控制器全套——均与备忘录引用一致。
- UWB 独立核查：`grep -rn "android.hardware.uwb" /tmp/claude-takeover` 无任何命中；在 `*.md/*.txt` 证据中大写 `UWB`（排除 research-lan 抓取的 HTML 转储）无硬件相关命中；唯一「超宽带」命中确为 `KIT/docs/research/claude-sweep/bili-space-pro.md:63` 的 B 站视频标题「评论区问能否像 Vision Pro 拉 32:9 超宽带鱼屏」，与 UWB 无线电无关。注意：不加过滤的大小写不敏感 `grep -i uwb` 会在 minified HTML/CSS 转储中产生大量子串噪声，备忘录的 grep 结论需以硬件特性字符串/大写词边界口径理解，但「设备无 UWB」的实质结论有 DIGEST 特性清单与本次精确 grep 双重支持。
- KIT 侧引用抽查全部命中：`docs/research/claude-sweep/pico-official-dev.md:12`（感知矩阵：1024 锚点/召回 5m/应用私有、dToF、原始相机帧）、`:59`（6.3.4 Dokka 无独立 camera 包、`PXR_CameraImage` 路径）、`:60`（SpatialML securemr/readback 与 LiteRT）、`:120`（SpatialML Sample 2026-11-24 更新）、`:204`（Kotlin 直取相机帧【待验证】）、`:235`（模块清单 sense/base/world/mesh/plane/keyboard + tracking + ml）；`docs/CONTESTS_AND_AWARDS.md:15`（截稿 2026-12-19 09:00、Swan 测期 12-04–12-18）、`:40`（创新 25 分）、`:49`（30 分钟无崩溃红线）、`:111`（评分表第 1 条反对「把平面手机页塞进单块悬浮框」）；`docs/handoff/MASTER_BACKLOG.md:46-49` 即 T40–T43，T41（`:47`）确已命名分支 `claude/mr-gaze-real` 并要求从 `67267ef` 开工。

### 复核发现的重要遗漏与勘误汇总

1. **Release 桥二进制平台数**：「四平台 tar.gz」应为 **3 个**（darwin-arm64、linux-amd64、linux-arm64）；Windows 仅在 CI 矩阵交叉编译，未发布资产。
2. **`go test` 计数**：本次重跑为 12 个包目标、10 个 `ok`、2 个无测试文件、0 失败；备忘录「11 个包全部 ok」数字不准，但全绿结论可复现。
3. **PR 未解决线程数已漂移**：看板快照「25 条」→ 复核时刻 GraphQL 实测 42 线程/38 未解决（cubic 30、Sourcery 7、codex-connector 1）。备忘录已声明未拉明细，建议后续以实时 API 为准。
4. **行号/路径勘误**（不影响结论）：`App.test.tsx` 的 import 在 `:3` 非 `:12`；`onGazeTick` 调用在 `NetSightViewModel.kt:424` 非 `NetSightHudScreen.kt:424`；「PICO Space Program 2026 Ready」徽章在 `README.md:30` 非 `:26`；`ComputerPanel.test.tsx` 位于 `web/src/components/__tests__/`；config 回填行 `:183-185`（备忘录引 `:184`）；`SpatialApplication.kt` 实际在 `platform/` 子目录。
5. **死代码证据比备忘录所述更强**：三个 MR 屏幕类名在整个 Android 源码树（含测试）中除自身文件外零引用；两个窗口 ID 常量仅被这些不可达屏幕自身引用。「CI 全绿不代表入口可达」成立。
6. **未复核边界**：按任务只读约束未运行 Android Gradle 与 web vitest/tsc（其当前 head 状态以本次确认的 CI run 47178747294 四 job 全绿为准）；未做 Release APK 签名核验（备忘录称 debug 签名来自 digest 记录，本次未下载 36MB APK 验签）；未接触头显，设备事实以既有取证 digest 与 KIT 调研文档的交叉核对为限。
7. 本复核只验证事实主张，不裁决路线 A/B/C 的策略选择；但备忘录对「当前代码不能兑现物理凝视闭环」的核心诊断经独立验证无误，且其推荐路径所依赖的复用件（五引擎、12 适配器、视频链路、动作闸门、配对 scope、anchors 路由、WorldAnchor 骨架）均真实存在。

**第二审计计数：✅ 属实 6 条（主张 1、2、3、5、6、8）；⚠️ 部分属实 2 条（主张 4、7）；❌ 不符 0 条。**
