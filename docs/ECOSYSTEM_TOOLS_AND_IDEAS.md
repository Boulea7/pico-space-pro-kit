# PICO Space Pro 开源生态工具目录与未实现生态空白（Tools & Unbuilt Ideas）

> **收录基线**：`2026-12-15`（首发两周内 GitHub 公开仓库已超过 310 个）  
> **两部分结构**：  
> 1. **第一部分（已上线公开工具与开源项目目录）**：精选 **30+ 个**经社区实测或官方维护的公开工具、APK 与开发仓库，直接补齐 OS 6 首发缺口；  
> 2. **第二部分（高价值未实现生态空白与机会清单）**：明确标出截至 `2026-12-15` 在 PICO Space Pro 上**尚无成熟成品**的高频刚需方向，供独立开发者、开源社区与 **PICO Space Program / Vibe Lab** 参赛选题参考。
>
> **标签说明**：`[官方口径 / Official]` · `[社区实测 / Community]` · `[本仓库实测 / Field Verified]` · `[公测中 / Beta]` · `[规划中 / Planned]`。

---

## 第一部分：公开开源工具、侧载应用与开发仓库目录（30+ 精选）

### 1.1 影院、NAS 与空间媒体播放器

| 工具 / 仓库 | 公开地址 / 渠道 | 权威标签 | 解决的核心痛点 | 已知局限 / 注意事项 |
| :--- | :--- | :---: | :--- | :--- |
| **Reality NAS Player** | [github.com/jason-jm/reality-nas-player](https://github.com/jason-jm/reality-nas-player) · PICO Store | `[社区实测 / Community]` | 支持 SMB / WebDAV / NFS / FTP / SFTP / DLNA 与直连 **Jellyfin / Emby / Plex**，免 API Key 自动刮削（AniList/Bangumi），内置 4 套影院环境，支持 ASS/SSA/PGS/VobSub 字幕、DTS/TrueHD 与 VR180/360 3D 及未加密蓝光原盘。 | 部分版本底部控制条偶发遮挡字幕，等待迭代优化。 |
| **Astra Player** | [github.com/Erizeez/astra-player](https://github.com/Erizeez/astra-player) | `[社区实测 / Community]` | 原生 SpatialUI 双容器架构（窗口 + 沉浸舞台），支持原生 MV-HEVC、SMB2/3 + WebDAV + DLNA（16 MB 环形预读适配 20 GB+ 大文件）、180°–220° 鱼眼与**流畅 32K 360° 注视点播放**，并提供 AES-256-GCM 加密缓存与 PIN 隐私保险库。 | 活跃开发中，建议跟踪主干/双 OpenXR 分支发布包。 |
| **FNTV-PSP（飞牛 NAS 空间客户端）** | [github.com/mingxuanzi/FNTV-PSP](https://github.com/mingxuanzi/FNTV-PSP) | `[社区实测 / Community]` | 专为 Space Pro 打造的空间化飞牛影视（`fntv`）客户端，支持 2D/3D/VR 媒体库直连。 | 仅面向飞牛 NAS 生态。 |
| **HGHUB（黄果）** | [github.com/Minireel/HGhub](https://github.com/Minireel/HGhub) · Vibe Lab / PICO Store | `[社区实测 / Community]` | 支持插件源扩展的轻量媒体聚合客户端（`arm64` 版修正无导航栏设备底部间距）。 | 需自行配置合规插件清单。 |
| **Thru3D** | PICO Store（付费） | `[社区实测 / Community]` | 面向 3D/空间视频的高画质本地与局域网播放器。 | 截至 12-14 反馈存在 AV1 8K 偶发卡顿、WebDAV 卡死与暂缺眼动交互。 |
| **MoonPlayer / MOONVR** | PICO Store / 侧载 | `[社区实测 / Community]` | 成熟多格式 VR 影院播放器，兼容大量本地与局域网片源。 | 截至 12-14 反馈暂缺原生眼手交互，12K 极高码率视频兼容待提升。 |
| **4XVR** | PICO Store / 侧载 | `[社区实测 / Community]` | 高码率 3D 蓝光 ISO / MVC 与外置存储播放口碑标杆。 | 截至 12-14 仅支持手势射线模拟手柄点击，暂缺原生眼手交互，且部分外置 USB SSD 挂载偶发失败。 |

### 1.2 桌面串流、Linux、HDR 与 PCVR 增强

| 工具 / 仓库 | 公开地址 / 渠道 | 权威标签 | 解决的核心痛点 | 已知局限 / 注意事项 |
| :--- | :--- | :---: | :--- | :--- |
| **pico-connect-linux** | [github.com/xkeyC/pico-connect-linux](https://github.com/xkeyC/pico-connect-linux) | `[社区实测 / Community]` | 开源 **Linux 版 PICO Connect**（适配 `v20.6.7` Swan 协议），支持 **DP-VR Direct Mode**、SteamVR、Wayland 虚拟显示器、裸手追踪与 VRCFaceTracking 输出。 | Linux 发行版与 Wayland 合成器配置需具备一定动手能力。 |
| **ImmersiveVR** | [github.com/xkeyC/ImmersiveVR](https://github.com/xkeyC/ImmersiveVR) | `[社区实测 / Community]` | 社区开源 **3D HDR 桌面串流**实验客户端，探索高动态范围与立体桌面呈现。 | 早期版本，功能迭代快。 |
| **PICO-Desktop-HDR-Fix** | [github.com/wliked69/PICO-Desktop-HDR-Fix](https://github.com/wliked69/PICO-Desktop-HDR-Fix) | `[社区实测 / Community]` | 修复 Windows 开启系统 HDR 后经 PICO Connect 桌面串流出现画面发灰或严重过曝的问题。 | 官方正式桌面 HDR 串流上线前（预计下个大版本）的最佳临时补丁。 |
| **pico-connect-enhancements** | [github.com/doxtor6/pico-connect-enhancements](https://github.com/doxtor6/pico-connect-enhancements) | `[社区实测 / Community]` | `v1.6.0` 已适配 Space Pro 新版 Swan PICO Connect，提供进阶画质与参数微调能力。 | 属第三方增强补丁，官方客户端升级后需确认版本匹配。 |
| **FaceGaze Bridge** | [github.com/Aqamoe/FaceGaze-Bridge](https://github.com/Aqamoe/FaceGaze-Bridge) | `[社区实测 / Community]` | 封装官方 VRCFT 面捕 DLL 并提供**逐通道校准与增益曲线**，解决出厂默认面捕“睁不开眼、闭不上嘴”问题。 | 注意不要与原版 VRCFT 同时监听同一端口造成冲突；OS `6.4.0` 与未来原生 OSC 直连将进一步改善基线。 |
| **PicoStreamingMicrophoneKeeper** | [github.com/Kill11/PicoStreamingMicrophoneKeeper](https://github.com/Kill11/PicoStreamingMicrophoneKeeper) | `[社区实测 / Community]` | 持续保活 `PicoStreamingMicrophone` 采集流，缓解 VRChat/SteamVR 过场切图后头显麦克风延迟阶梯式累积至 1–5 秒的音频 Sink 缓冲缺陷。 | 桌面办公更建议改用独立 USB 麦 + `spacepro mac audio-guard`。 |
| **Pico-Vr-Chat** | [github.com/owomushi/Pico-Vr-Chat](https://github.com/owomushi/Pico-Vr-Chat) | `[社区实测 / Community]` | 面向国行设备的独立 VRChat 跨区安装辅助工具。 | 需遵循账号合规与网络连通前提。 |

### 1.3 文件互传、远程输入、手机投屏与桌面辅助

| 工具 / 仓库 | 公开地址 / 渠道 | 权威标签 | 解决的核心痛点 | 已知局限 / 注意事项 |
| :--- | :--- | :---: | :--- | :--- |
| **TypeRemote** | [github.com/fengxiaochuang/type-remote](https://github.com/fengxiaochuang/type-remote) | `[社区实测 / Community]` | 将安卓手机变为面向 Space Pro 轻办公的蓝牙键盘（巧妙利用 Space Pro 透视自动抠出手机屏幕的特性）。 | 面向 Android 手机；iPhone 用户可用 Mac 串流或通用剪贴板桥接。 |
| **PocketWebDAV** | [github.com/hellmonky/PocketWebDAV/releases](https://github.com/hellmonky/PocketWebDAV/releases) | `[社区实测 / Community]` | 仅 ~70 KB 的开源手机端轻量 WebDAV 服务器，开热点即可把手机目录挂载给头显播放器。 | 仅限局域网/热点环境，注意设好访问凭据。 |
| **Reality File Transfer** | [jason-jm.github.io/reality-file-transfer](https://jason-jm.github.io/reality-file-transfer/) | `[社区实测 / Community]` | 面向 Space Pro / Mac / Windows 的三端局域网快传工具。 | 需保证三端处于同一无 AP 隔离的局域网。 |
| **pico-phone-mirror-android** | [github.com/popomen/pico-phone-mirror-android](https://github.com/popomen/pico-phone-mirror-android) | `[社区实测 / Community]` | 零服务端依赖的原生空间安卓手机投屏客户端（纯 Java ADB + `scrcpy-server` + `MediaCodec`），解决透视看手机验证码/消息发糊痛点。 | 仅支持 Android 手机（需开启无线调试）；iPhone 生态空白见第二部分。 |
| **Crisp（Mac 虚拟屏工具）** | [github.com/didriksg/Crisp](https://github.com/didriksg/Crisp) | `[社区实测 / Community]` | 在 macOS 上自定义高分/定制比例虚拟显示器，配合无头 Mac mini/Studio 或定制串流窗口。 | 需授予 macOS 相关显示权限。 |
| **LocalSend** | [localsend.org](https://localsend.org/) | `[社区实测 / Community]` + `[本仓库实测 / Field Verified]` | 跨 Mac / Windows / iOS / Android / Space Pro 的开源局域网零配置快传。 | 若头显入站端口受限（见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)），请以头显作为主动拉取端或借助本仓库回环隧道。 |
| **Syncthing** | [syncthing.net](https://syncthing.net/) | `[社区实测 / Community]` | 去中心化持续文件同步，适合在头显、NAS 与开发机间自动同步文档、离线电影与截屏。 | 需配合 `spacepro system phantom-fix --confirm` 防止后台进程被 Android 16 幽灵进程机制强杀。 |

### 1.4 跨区商店、GMS/Google Play 与空间网络代理

| 工具 / 仓库 | 公开地址 / 渠道 | 权威标签 | 解决的核心痛点 | 已知局限 / 注意事项 |
| :--- | :--- | :---: | :--- | :--- |
| **GStoreCN + 补丁版 `microG`** | [github.com/CashewTeam/GStore](https://github.com/CashewTeam/GStore) | `[社区实测 / Community]` | 国行 OS 6（GMS-Free）运行 Chrome、Gmail、YouTube VR、X 与 ChatGPT 的当前最稳实测方案：先开海外网络 → 装 `GStoreCN` → 在其内部安装自带补丁版 `microG` 与 `microG Companion` 并固定至任务栏。 | **严禁安装 GBox**（会在 `SpatialRuntimeService` 无限卡死），勿装上游未打补丁的独立 microG；ChatGPT 必须走**邮箱+密码+OTP**登录（Google SSO 不可用）。 |
| **PICO Store Lab** | [github.com/nkanf-dev/pico-store-lab](https://github.com/nkanf-dev/pico-store-lab) · [github.com/lumia1998/pico-store-lab](https://github.com/lumia1998/pico-store-lab) | `[社区实测 / Community]` | 无需刷机，在国行 Space Pro 上用海外区账号浏览并下载国际区 PICO Store 应用与游戏。 | 依赖个人海外账号与合规网络环境，部分付费应用仍受区域版权校验约束。 |
| **picoclash** | [github.com/Dikui/picoclash](https://github.com/Dikui/picoclash) | `[社区实测 / Community]` | 面向 Space Pro 定制的空间化 Mihomo / Clash.Meta 代理客户端与 3D 伴生交互界面。 | 受 Android 单一 `VpnService` 限制，不可与其他 TUN VPN 同时开启；注意后台内存压力下被系统回收风险。 |

### 1.5 原生移植、端侧空间创作、基准测试与官方 SDK

| 工具 / 仓库 | 公开地址 / 渠道 | 权威标签 | 解决的核心痛点 | 已知局限 / 注意事项 |
| :--- | :--- | :---: | :--- | :--- |
| **Qualyx / PLyx（原生 ARM64 *Half-Life: Alyx*）** | [github.com/tinsarfal/Qualyx](https://github.com/tinsarfal/Qualyx)（社区亦发布 Space Pro 专属 MIT 开源运行时 `PLyx`） | `[社区实测 / Community]` | 利用 SM8850P / Adreno 840 硬件 ETFR 与 Mesa `ir3` 补丁，在计算盒端侧脱离 Windows 原生跑通 *Half-Life: Alyx*（实测 64% 渲染缩放 + 2× MSAA 稳 **70–72 fps**）。 | 需合法自备游戏资产并预留约 **90 GB** 本地 UFS 空间（512 GB 机型优势明显）。 |
| **ovrport（Quest 应用空间移植）** | 社区开源移植工具链 `ovrport` + MBF + BeatSaver | `[社区实测 / Community]` | 将 Meta Quest 端原生 VR 应用（如 *Beat Saber* `v1.45.3`）离线适配并运行于 Space Pro。 | 不同游戏版本存在双目重叠率/API 差异，依赖具体游戏社区补丁。 |
| **PinchDrop_PSP** | [github.com/UnrealXu/PinchDrop_PSP](https://github.com/UnrealXu/PinchDrop_PSP) · Vibe Lab | `[社区实测 / Community]` | 透视看手机照片 + 裸手捏合拖出，直接将 2D 照片转为 3D 高斯泼溅（3DGS）空间场景。 | 高质量 3DGS 生成依赖端侧/局域网算力配比。 |
| **pico-photo-portal（《拾景》）** | [github.com/Boulea7/pico-photo-portal](https://github.com/Boulea7/pico-photo-portal) | `[本仓库实测 / Field Verified]` | 开源可分发权重（端侧 MiDaS 约 119k Gaussians / 1.75 s + Mac Depth Anything V2 Small 约 180k Gaussians）实现照片到 3DGS 空间拾取，规避非商用模型许可限制。 | 持续完善裸手捏合手感与视角视差调优。 |
| **riba2534/pico-apps** | [github.com/riba2534/pico-apps](https://github.com/riba2534/pico-apps) | `[社区实测 / Community]` | 基于 Spatial SDK `6.3.4` / Kotlin 的 10 个开源空间计算与全沉浸 3D 应用参考集。 | 适合作为 Spatial Compose 多窗与 3D 场景工程范例学习。 |
| **VST-Visual-Perception-Benchmark** | [zixzaxlad.github.io/VST-Visual-Perception-Benchmark](https://zixzaxlad.github.io/VST-Visual-Perception-Benchmark/) | `[社区实测 / Community]` | 网页版定量 LogMAR 视力表，客观测量头显 VST 透视分辨率、对比度与不同光照/镜片下的可读性。 | 测距与环境照度需保持一致以便横向对比。 |
| **webspatial/webspatial-sdk** | [github.com/webspatial/webspatial-sdk](https://github.com/webspatial/webspatial-sdk) | `[官方口径 / Official]` | PICO 开源的跨平台 HTML/CSS/React 空间 Web 框架（`@webspatial/react-sdk@2.0.0`），一套代码同时覆盖 visionOS 与 PICO OS 6。 | 需注意 Z 偏移防遮挡与 Radix Portal 空间上下文问题（见避坑库）。 |
| **Pico-Developer/SpatialMP4 & SpatialML** | [github.com/Pico-Developer/SpatialMP4](https://github.com/Pico-Developer/SpatialMP4) · [Sample-SpatialML](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialML) | `[官方口径 / Official]` | 官方空间视频（RGB+深度+位姿+音频+立体）C++/Python 工具包，以及端侧 SpatialML（超分、人脸关键点、姿态估计）Kotlin 官方样例。 | 样例当前 `compileSdk/targetSdk = 35`，注意 SDK `6.3.4` 实验性 API 开关。 |
| **Boulea7/pico-space-pro-kit & 伴随空间矩阵** | [github.com/Boulea7/pico-space-pro-kit](https://github.com/Boulea7/pico-space-pro-kit)（含 `netsight-mr` / `holovoice-xr` / `gazedrop-xr` / `neon-coaster-xr`） | `[本仓库实测 / Field Verified]` | 免 Root 超级 CLI (`spacepro`) + stdio MCP 服务 + 四层无线桥接 + macOS CoreAudio 护麦守护 + 30 条 `spatial-lint` 规则 + 20 个开源伴随空间应用。 | 面向零售锁机版 B3110，持续跟进 OS `6.4.0` 与官方扩展坞适配。 |

---

## 第二部分：高价值未实现生态空白与机会清单（UNBUILT Market Gaps）

> **明确界定**：以下方向均在首发两周社区高频呼声与跨平台（visionOS / Android XR / Horizon OS）对比中反复出现，但截至 **`2026-12-15` 在 PICO Space Pro 上尚无成熟、稳定、公开发布的成品方案**。按 **需求强度 × 实现可行性** 归类，极具开源与参赛价值。

### 2.1 空间生产力与系统级效率工具（P0 最高优先级）

1. **多窗口工作区布局快照与一键恢复（Workspace Layout Snapshots）** — `[尚无成熟成品]`
   - **痛点**：几乎所有办公用户的头号日常折磨——每次重连或重启后，必须手动重新打开并重新摆放 2–3 块虚拟屏、IM、浏览器与文档窗口。
   - **机会**：基于无障碍窗口树 / Spatial Window API / 本地配置模板，实现“办公 / 观影 / 编码 / 摸鱼”多套空间布局一键保存与恢复（官方豆包整理与窗口组仍在规划期）。
2. **多宿主并发空间驾驶舱（Simultaneous Multi-Host Cockpit）** — `[尚无成熟成品]`
   - **痛点**：同时拥有企业隔离笔记本 + 个人 Mac + 手机的工程师，希望在同一空间内 **有线 DP/USB 接主机 A + 无线串流主机 B + 旁挂手机镜像**；当前 PICO Connect 在接入有线 DP 时会限制同时无线串流第二台电脑。
   - **机会**：开源多宿主空间聚合客户端（如在独立空间窗口内组合 Sunshine/Moonlight/RustDesk/WebRTC 通道 + 统一键鼠焦点路由）。
3. **原生矢量渲染空间终端与代码作战室（Crisp Native Vector Spatial Terminal & Code War-Room）** — `[尚无成熟成品]`
   - **痛点**：视频串流压码率与暗色模式文字微闪是电商平台头号退货原因。
   - **机会**：用 Kotlin Spatial Compose 在头显本地原生矢量渲染多窗口 SSH / `tmux` / `mosh` 终端、PR Diff、CI 日志与实时预览帧（彻底零视频压缩涂抹！），结合 PICO OS 6 实体键盘透视成为程序员最清晰的代码工作台。
4. **空间浮动常驻小组件套件（时钟/番茄钟 + 分应用音量混音器 + 环境白噪音 + 暗黑模式/自定义天空盒）** — `[尚无成熟成品]`
   - **痛点**：沉浸观影/办公极易忘记时间；串流时无法保留自然雨声环境音或单独调节各窗口音量；Cloud Crystal 亮白系统界面在夜间刺眼；窗口缺乏 Z 轴俯仰角（躺姿倾斜）与自定义 VR 天空盒导入。
   - **机会**：轻量 Shared Space 常驻悬浮小组件（时钟、系统电量/计算盒温度、分应用音量条、自定义 360° HDRI/天空盒加载器）。

### 2.2 Apple 生态与跨设备连续性桥接（P0 巨大空白）

- **现状**：Android 手机已有 `pico-phone-mirror-android` 开源投屏，但 **Mac + iPhone + Apple Watch 用户在 PICO OS 6 上几乎没有任何原生 Continuity 体验**，导致戴头显时收手机验证码、复剪贴板、控专注模式、扫二维码、录心率全靠摘头显。
- **机会（严格不越狱、不绕过 Apple 安全边界）**：围绕 Mac 伴随守护进程构建开源桥接套件（详细可行性边界、Apple TN3135 / `CBPeripheralManager` 限制与参考架构见 [`APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md`](APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md)）：
  - **Apple Watch 快捷遥控与双指互点（Double Tap）空间指令**：Watch Shortcuts Webhook / 独立 watchOS App（`URLSession` + `.handGestureShortcut` + 数码表冠）远程触发切透视、截图、重置视角、寻机响铃；
  - **Apple Watch 实时心率与运动 HUD**：经 `HKWorkoutSession` → Mac/iPhone 桥接推送至 Space Pro 悬浮小窗或 VRChat OSC（绕过 watchOS 禁 BLE 外设与禁原始 UDP 的平台限制）；
  - **双向通用剪贴板 + iOS 共享表单（AirDrop 式快传）+ Focus/锁屏联动**：自动同步 iPhone/Mac 文本与链接（严格过滤 `ConcealedType` 防 1Password 密码泄露）、一键推送照片/APK/MV-HEVC 空间视频至头显，并与 macOS 专注模式/锁屏状态双向联动。

### 2.3 AI Agent 原生空间工作流（P1 极高辨识度）

1. **眼动注视 + 语音多 Agent 空间调度台（Eye-Gaze + Voice Multi-Agent Dispatch）** — `[尚无成熟成品]`
   - **愿景**：在视野四周铺开多个编程/研究 Agent 空间窗口（Claude Code / Codex / Antigravity / CI 面板），**目光看向某个窗口即自动锁定焦点，直接开口下达指令或确认审批**，把物理多屏升级为“意念级多 Agent 指挥中心”。
2. **可插拔大模型的常驻空间 HUD 助手（Pluggable LLM Spatial HUD）** — `[尚无成熟成品]`
   - **痛点**：内置豆包采用端侧轻量化语音模型且不支持开放第三方 `AppFunction` 或切换自定义模型端点（如 Gemini / Claude / 本地 Ollama）。
   - **机会**：开源 Shared Space 悬浮助手 HUD，支持自定义 OpenAI/Anthropic/Gemini/本地端侧 API、手势截屏上下文提问（Vision QA）与低延迟全双工语音对话。
3. **无人值守夜间 Agent 自动化设备农场（Unattended Overnight Agent CI/CD Rig）** — `[尚无成熟成品]`
   - **机会**：整合 36 W 桌面稳压供电 + 无线 ADB/SSH 断线自愈 + 设备互斥锁 + `@picoxr/pico-cli` + `spacepro` MCP，实现“睡前下达需求，Agent 夜间自动编译 → 装包 → 录屏验收 → 早上看真机证据画廊”的完整流水线。

### 2.4 原生社交、影音与深度阅读（P1 强留存锚点）

1. **中式棋牌桌游社交空间 + 跨平台多人一起看影院** — `[尚无成熟成品]`
   - **痛点**：旧款 PICO 多人影院缺位，首发原生社交留存几乎为空白。
   - **机会**：原生支持眼手交互与面捕表情的**空间麻将 / 掼蛋 / 桌游房**，以及支持 Bilibili / NAS / 弹幕同步的多人空间放映厅。
2. **Infuse 级全能通用空间影院（Plex / Jellyfin / Emby + iCloud 空间相册 + 空间环境光）** — `[尚无成熟成品]`
   - **痛点**：现有开源播放器仍偏早期极客向，缺少全自动刮削 + 杜比视界 Profile 5 无报错解码 + 苹果空间相册云同步 + 影院环境实时联动光效的一站式成熟标杆。
3. **眼动自动滚屏的空间学术/长文阅读器（PDF / EPUB / Markdown / Zotero）** — `[尚无成熟成品]`
   - **痛点**：Space Pro 拥有 45.5 PPD 文字清晰度与 264 g 轻盈重量，硬件首次具备“舒适读论文与电子书 2 小时”的条件，但目前缺乏原生空间阅读与多文献平铺批注工具。
   - **机会**：利用眼动追踪实现读到页尾自动平滑滚屏、语音高亮批注、多篇 PDF 环绕对比与 Zotero/Obsidian 双向同步。
4. **大众化 VR 3D 雕刻/建模创作工具 & 透明多窗空间推理游戏** — `[尚无成熟成品]`
   - **机会**：面向普通创作者的“VR 版剪映 / Procreate”轻量 3D 捏塑与空间摆件工坊；以及充分利用 45.5 PPD 密字可读性、透明多窗叠层与 dToF 房间扫描的**空间桌面侦探 / 现实入侵式 Meta 叙事游戏**。

### 2.5 智能家居、护眼健康与软硬件工具空白（P1–P2 实用刚需）

| 空白领域 | 具体构想 | 为何值得做 |
| :--- | :--- | :--- |
| **dToF 房间锚定智能家居 3D 中控** | 利用 Space Pro 实时 dToF 房间网格 + 空间锚点，将 Home Assistant / Matter / 米家开关、空调温控与摄像头画面永久悬浮锚定在真实家电上方（注视 3 秒自动唤起控制浮层）。 | 真正发挥 MR 空间锚定与 45 PPD 清晰度价值，且已有 `netsight-mr` 协议底座可借鉴。 |
| **20-20-20 护眼与防眼干管家** | 针对两周头号佩戴瓶颈“眼干视疲劳”，提供 Shared Space 无打扰 20-20-20 远眺提醒、用眼计时与亮度/低电量降频预警（并向官方争取 Shared Space 合法眨眼频率隐私回调 API）。 | 直击高频长时用户的生理舒适极限。 |
| **自定义物体透视抠像（HOTAS / 方向盘 / 水杯）** | 像官方键盘透视一样，允许模拟飞行/赛车玩家与办公用户划定空间区域或识别水杯、摇杆、方向盘，在全沉浸 VR 中保留局部彩色透视窗口。 | 社区模拟玩家与办公用户呼声极高的差异化功能。 |
| **一键光学 / 坏点 / Mura / VAC 验机 App** | 收货 7 天无理由窗口内一键检测坏点、纯白 Mura 均匀性、ACC 边缘色偏、72 Hz vs 90 Hz 闪烁、LogMAR VST 清晰度与 VAC 录屏对照自测，输出标准验机报告。 | 极高刚需流量入口，避免用户把残胶或 VAC 误判为硬件故障。 |
| **硬件配件空白** | (1) **导流防吹眼透气布艺/乳胶面罩**（彻底根治遮光罩吹眼与硅胶闷热）；(2) **口袋级 36 W+ PD + DP-In/HDMI-In 双向便携小坞**；(3) **>4.50 D 高度散光定制磁吸镜片通道**；(4) **1:1 紧凑硬壳包（同时容纳头显+计算盒+手柄+Smartype）**。 | 首发两周已验证的明确硬件市场真空。 |
