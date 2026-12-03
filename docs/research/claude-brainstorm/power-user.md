# 系统级玩法与极客领域头脑风暴：免 root 系统调优、空间分流、离线 AI Runtime、Termux Linux 腰盒、眼手自动化、热管理与多源录屏推流

> 领域：**系统级玩法与极客 —— 免 root 系统调优、启动器与自动化、网络分流与零泄漏审计、端侧离线 AI、Linux 子系统、Agent Runtime、开机自启服务、性能与热管理、录屏推流**
> 目标设备：**PICO Space Pro（B3110 / 代号 swan / Qualcomm SM8850P / PICO OS 6.3 / Android 16 SDK 36 / Linux 6.12.58；计算单元 + 眼镜分体；眼手交互为主，手柄与腰带配件）**
> 成文日期：2026-12-04（PICO Space Program 线下真机测期 12-04 至 12-18 的第一天；作品提交截止 2026-12-19 09:00 UTC+8）
> 资料边界：仅基于公开仓库 `Boulea7/pico-space-pro-kit`（`cmd/`、`internal/`、`scripts/`、`examples/`、`tools/`、`skills/`、`docs/`）、`Boulea7/netsight-mr`、`Boulea7/holovoice-xr`、`Boulea7/gazedrop-xr` 等公开仓库，以及 PICO 官方公开开发者文档与公开开源协议；不含任何个人信息、内网主机名、地址、设备序列号或凭据。
> 评分来源：本领域 25 个候选（Top 10 详案 + 15 个其余候选）经 PICO 系统工程师、硬核极客/安全研究员、重度 Claude Code/Codex 程序员、独立游戏开发者、B 站科技区头部 UP 主、主播/虚拟主播、听障用户、智能家居发烧友、老师/教育工作者、应用商店编辑、PICO 开发者大赛评委、开源项目维护者等多类角色加权评审后的融合排序；Top 10 中 c3 合并 13 条导播/直播/合成变体、c1 合并 24 条网络分流变体、c10 合并 16 条腰带 Linux 机房变体、c6 合并 12 条自动化变体。

---

## 0. 领域洞察：这台分体计算盒是一台「锁了 root 但没锁想象力」的 ARM 工作站，极客玩法的胜负手是把系统层真实状态变成眼手可达的空间界面

**消费级 XR 第一次把旗舰级手机 SoC、一整套感知传感器和分体式供电散热塞进一副眼镜的计算单元。** PICO Space Pro 的硬件账本已经在本仓库真机文档中核验：SM8850P 上的 8 核 Oryon（`policy0` 为 CPU 0–5、最高 3.63 GHz，`policy6` 为 CPU 6–7、最高 4.61 GHz）、Adreno 840（Vulkan 1.4.0、`libOpenCL.so` 列入 `public.libraries.txt`）、Hexagon CDSP FastRPC（`/dev/fastrpc-cdsp`）NPU、16 GB LPDDR5X（`MemTotal 15,770,192 kB`）与 20 GB zRAM；同时有四路红外眼动相机、26 关节手追、彩色透视、IMX611 级 dToF 与空间网格、12+1 麦克风阵列、官方拓展坞 DP/HDMI/全功能 USB-C 输入和腰带电池。PICO OS 6 是 Android 16，零售固件锁 root，但 ADB shell 保留了宽阔的系统调优面（`settings`、`device_config`、`pm`、`appops`、`dumpsys`、`cmd wifi`、`getevent`、`logcat`），侧载 APK 自由，OpenXR/Spatial SDK/WebSpatial/Unity 四条开发路线全开。

**更关键的是，「免 root 极客栈」的地基已经被 `pico-space-pro-kit` 打穿并逐项真机验证，本领域的 Top 10 几乎全部是在这套地基上做空间化与产品化：**

- **连接与自启地基**：静态 Go 单二进制 `spacepro`（主机 macOS/Linux）与头显侧 `spacepro-sshd` arm64 静态二进制，统一 JSON 信封与 `0 ok / 1 runtime / 2 validation / 3 offline / 4 auth-confirm / 5 conflict / 6 locked-retail` 退出码；`wireless up` 维护四层无线桥——WireGuard 回环 `127.0.0.1:15555` 无线 ADB、`spacepro-sshd :2222`（支持 `ssh -R`）、USB 反向、NCM/双千兆；`scripts/bootstrap-tailcat.sh` 把 `tailscale/tailcat` 交叉编译为静态 arm64 跑在 `/data/local/tmp/tailcat`，纯用户态 WireGuard、**不请求 `VpnService`**，因此能与 FlClash（包名 `com.follow.clash`，mihomo 内核，`scripts/install-flclash-apk.sh`）的单 VpnService TUN 长期共存；Mac 侧 `wireless bridge-install` 用用户级 LaunchAgent 保活。
- **免 root 调优已落地**：`spacepro system phantom-fix --confirm` 把 Android 16 Phantom Process Killer 的 `max_phantom_processes` 设为 `2147483647` 并关闭监控（默认上限 32 个子进程，否则 sshd/tailcat/Termux 几分钟内收 `SIGKILL`）；`system audio-doctor` 诊断 STREAM_MUSIC 卡死、USB-C 音频劫持与头显麦回声分裂；`system doctor` 做连通性/Wi-Fi 频段/工具链/冲突综合体检；`scripts/spacepro-stay-awake.sh` 轮询 `dumpsys power` 的 `mProximityPositive` 佩戴态，只在佩戴时保活。
- **Linux 正道已有实测边界**：设备存在 `/dev/gunyah`、`/dev/vhost-vsock`、`/dev/vfio/vfio` 但**不存在 `/dev/kvm`**；`com.android.virtualization.terminal` 出厂禁用，经 shell 强拉 `--protected` Microdroid 约数秒触发看门狗复位重启（`ro.boot.bootreason=autoboot,charger`）。因此零翻车路径是 **Termux + proot-distro Ubuntu/Debian arm64 + `/data/local/tmp` 静态 Go 工具链 + Termux:Boot/runit/supervisord + phantom-fix + Doze 白名单 + `termux-wake-lock`**。
- **离线 AI 栈有完整模型账本**：`ten-vad.onnx`（0.32 MiB）/`silero_vad_v5.onnx`（2.21 MiB）做毫秒级门控；sherpa-onnx 流式中英 zipformer（127.7 MiB，480 ms 帧块）与 SenseVoice 精修（158.1 MiB）已在 HoloVoice 真机跑通；`sherpa-onnx-static-link-onnxruntime-2.0.3.aar` 内置 ORT ≥ 1.24.4，修复 SM8850P + Android 16 的 `SIGILL` 并满足 16 KB ELF 对齐；`Qwen2.5-3B-Instruct Q4_K_M`（1.96 GiB，`-c 4096 --cache-type-k/q q8_0`）约占 2.3–2.8 GB，是 Shared Space 安全档；llama.cpp 的 Vulkan 1.4 / Adreno OpenCL / Armv9 CPU（`-t 4` 绑大核、留核给 90 Hz 合成）在锁机固件上零越权稳定运行，FastRPC 命名空间隔离修复见 `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`。内存红线是 `MemAvailable ~4.25 GB`（活跃多窗）而非 `MemTotal`，严禁依赖 20 GB zRAM 强塞大模型。
- **采集推流骨干现成**：`PicoCast`（`com.pvr.picocast`）在头显 `wlan0:3342` 提供 **3840×2160@30、约 15 Mbps 的 HTTP-FLV**（`/test.flv?abr_pts=-800`，流头 `FLV\x01`），USB `adb forward tcp:13342 tcp:3342` 或 tailcat 回环可绕开 macOS 本地网络权限与 Wi-Fi 波动；`spacepro cast flv-start/flv-check/obs-doctor/camera`（scrcpy 取 VST 物理相机帧，强制 `--no-audio` 守卫）、`xr capture-video` 齐备；官方拓展坞 DP/HDMI 输入与 MS2130 UVC 的 HDCP/PD/插拔顺序坑已在 `docs/PLAYSTATION_AND_BEYOND_VISION.md` 定型；PICO 互联可把 Mac/Windows 投为最多 3 块虚拟屏。
- **生态挂点与契约**：HoloVoice XR 守护 `:9488`（16 kHz PCM、`/ws/captions`、`/api/v1/events`、CAM++ 声纹）、NetSight MR 的 netdeck-bridge `:9477`（mDNS `_netsight._tcp`、锚点/配对/scope/actions）、GazeDrop `:9499`（mDNS `_gazedrop._tcp`、X25519 配对、`gazedrop://beam` 深链）；`spacepro mcp serve` 的工具目录由 Cobra 命令 schema 反射自动生成，当前工作树 `mcp tools --allow-write` 实测 **64 个工具**（只读默认 36 个），新增带 `MCPExposed` 标注的命令即自动成为 Claude Code/Codex 可调用的 MCP 工具；`docs/APP_FUNCTIONS_CATALOG.md` 真机实测索引 **14 个系统/预装包共 294 项 App Functions**。

**但零件不等于玩法。** 把 25 个候选融合排序后，本领域的五个结构性缺口非常清楚：

1. **系统能力仍是命令行的，极客需要「看得见、手势改、能审计」的空间控制台。** Clash 连接、`/proc/net` inode→UID 归属、热区频率、Linux 进程与端口、服务自愈状态都还停留在终端；空间化不是给 CLI 套个 3D 皮肤，而是把真实状态流变成可凝视读数、可捏合改道、可步行进入的对象（Packet Rivers 的河流、BeltRack 的机架、Thermal Reactor 的反应堆）。
2. **所有系统级玩法的可信度必须来自真实状态判定。** Rootless Dungeon 的通关条件是真实 `ss`/`curl`/进程/服务状态，CableWizard 的诊断来自真实 battery/usb/thermal 遥测，PicoFlow 的成功靠回读断言；任何脚本分支式假判定都会在大赛评委与 B 站观众的真机面前穿帮。
3. **常驻与模型的资源纪律是硬约束。** 90 Hz 合成器与感知常驻占约 10 GB，Shared Space 活跃余量只有 ~4.25 GB；常驻进程只配放 VAD/KWS/DS-CNN 级分类器，3B LLM 必须按需加载、空闲卸载，重推理经 offline tunnel 卸载到 Mac，推理线程 `-t 4` 为合成留核；热预算与帧时间必须闭环（Thermal Reactor）。
4. **写操作的安全契约是本领域的生死线。** 改 VPN 规则、热写 settings、侧载 APK、起停服务、重启设备都是高危动作；必须贯彻 `--dry-run/--confirm`、退出码 4（auth-confirm）、凝视+捏合审批（GazeGate）、只追加审计、超时拒绝与 fail-closed；公开仓库还要过 `scripts/zero-leak-audit.sh` 的序列号/私钥/IP 泄密扫描（注意该脚本扫的是仓库内容；网络出口零泄漏审计是本领域要新建的 `net audit` 能力）。
5. **分发现实决定形态。** VPN 分流、热写系统设置、开机自启类应用难以进入 PICO 商店，本领域主力形态是**侧载 APK + 开源仓库 + spacepro 工具链 + 引导脚本**，用大赛现场演示、B 站传播和开源影响力取胜；每个作品都应能在 3 天内录出 15–60 秒「先给旁观者看成品、再揭晓系统机制」的钩子片。

**由此确立本领域的四条排序判据**：

- **真实数据面优先于炫酷渲染**：Top 10 中 9 个的核心机制都直接消费已真机验证的数据源（Clash API/`/proc`、FLV/UVC/DP、sherpa/ORT、ADB 遥测、proot 真实 shell、App Functions），渲染与游戏化是增量层；3 天 MVP 必须先打通真实数据闭环。
- **眼手交互是系统控制台的新输入范式**：凝视 dwell 读数/预监、pinch 拖拽改道/切镜/审批、手柄和弦与射线、眼动聚焦终端、走位触发 mesh 区域——所有流程按眼手书写，而不是把手机式列表搬上头显。
- **底座复用优先于新仓库**：c10 BeltRack 是 Linux/服务底座，c7 Spellbook 是语音入口，c6 PicoFlow 是自动化中枢，c1 Packet Rivers 是网络面，c3 Director Deck 是输出与传播王牌，c22 SoundSight 是无障碍价值高点；REST 中的 HostD/PicoRack（自启服务星座）、PicoMind/BootGhost（Agent Runtime）、RoomOS（启动器）、GazeGate（审批闸）、Thermal Reactor（热闭环）、Neural Bus（模型分时）应作为 Top 方案的内部依赖或后续插件，而不是平行重复造轮子。
- **成本与内存分层**：规则/状态判定零模型成本；端侧 NPU/CPU 小模型（VAD/KWS/YAMNet/DS-CNN/OCR/模板）常驻或按需；Qwen2.5-3B Q4 仅在歧义/复杂任务时加载；强 VLM/长上下文经 offline tunnel 到 Mac；任何模型调用都要记账并受 `MemAvailable` 与热阈值闸门保护。

一个贯穿性判断：**`pico-space-pro-kit` 是本领域所有点子的共同宿主**——它的 CLI/MCP 契约、无线桥、phantom-fix、cast/captions/netdeck 原语与 spatial-lint 规则已经把「免 root 系统操作」变成了可组合工具；本文件的 Top 10 应尽量以 `spacepro <group>` 新命令 + 薄 Spatial Compose/ WebSpatial 前端的形式落地，让每一个极客玩法同时是 Claude Code/Codex 可调用的 MCP 能力。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、跨圈传播力、评委记忆点（如「念咒语让头显自己切网络起服务」「每条连接变成房间里的发光河流」「通关地牢时真的搭好一台 Linux 服务器」） |
| **feasible（1–3 天可行性）** | 对 `pico-space-pro-kit` 既有包/命令/脚本/示例的复用度、API/SDK/协议成熟度、是否需要新原生 APK 或未验证通路（如第三方多通道阵列麦、`XR_PICO_camera_image` 授权、Termux 现场安装）、硬件在场要求 |
| **value（用户/生态价值）** | 目标人群频次与痛点强度、付费/获奖/开源杠杆、对大赛 30 分钟无崩溃/多窗口/开源加分的覆盖、与既有项目（HoloVoice/NetSight/GazeDrop/Buffin）的协同或重复度 |

下文 Top 10 按总分降序。c3 与 c7 同分 25.5，按本领域主轴（系统级录屏推流与多源合成的现场完整度、c3 合并 13 变体的体量与创作者人群付费意愿）将 c3 列前；c6 与 c24 同 24.7，按自动化枢纽的生态杠杆列 c6 前。每个点子给出评分明细、一句话卖点、目标用户、眼手交互流程、具体技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

---

## 2. Top 10 点子详案

### Top 1 · Spatial Director Deck 空间导播车：眼神切镜的多源 MR 直播台

**编号 c3（合并 13 条导播、直播与合成变体）｜ 总分 25.5/30（wow 9.0 · feasible 8.0 · value 8.5）**

- **一句话卖点**：一副 PICO 就是一支直播团队——MR 4K 合成流、彩色透视、HDMI/UVC 主机、三块 Mac 虚拟屏、相机和离线字幕都是悬浮机位；凝视预监、捏合切 Program，端侧硬编推流并把深度遮挡、视线环、弹幕和字幕混进成片。
- **目标用户**：B 站科技区头部 UP 主与主播/虚拟主播（有付费意愿、传播力最强）、PICO 系统工程师、天天开会的互联网打工人（会议多机位录制）、重度 Claude Code/Codex 程序员（Agent 控台直播）、听障用户（SilentStage 无障碍字幕与声音图标）、智能家居发烧友、老师/教育工作者（课程多机位）、音乐人、PICO 开发者大赛评委、应用商店编辑、开源项目维护者、安全研究员。

**核心体验流程（眼手交互）**

1. **开播前布机位**：戴上头显进入 Director Deck 空间导播墙，源注册表自动发现并以悬浮监视器排列——`:13342` 的 PicoCast 4K FLV（头显自身 MR 合成候选）、`spacepro cast camera` 的 Camera2/scrcpy VST 彩色透视帧、MS2130 UVC 广角机位、官坞 DP_IN 的主机画面（`spacepro xr dock-status` 回读源状态）、PICO Connect 三块 Mac 虚拟屏（各为独立源）、HoloVoice 字幕轨与麦克风电平；每面监视器角标实时显示分辨率、码率、延迟与电平。
2. **凝视预监与链路巡检**：gaze dwell 某面监视器约 400 ms 将其放大为 Preview 预监，边缘画电平条与码率曲线；`spacepro system audio-doctor` 的 UNPROCESSED 麦链路与护麦状态以图标呈现，削波/静音/劫持红色告警；gaze 视线环本身作为可叠加图层。
3. **捏合切 Program**：裸手 pinch 或手柄扳机把预监源切到 Program（可选 200 ms 交叉淡化）；也可用手柄射线点导播台按钮、手柄和弦快捷键（如 A 切 VST、B 切 DP、肩键切三屏）；每次切镜带设备单调时钟时间戳写入导播日志。
4. **空间合成与包装**：Spatial Compose/Vulkan 合成层把 HoloVoice 离线双语字幕（消费 `:9488` `/ws/captions`）、DepthCast 深度遮挡（OpenXR 深度/空间网格让弹幕与卡片被真实家具遮挡）、gaze/26 关节骨架 overlay（复用 `examples/controller-tracker-harness` 的 `HardwareTelemetryBridge`）、弹幕空间墙（复用 NetSight `:9477` 桥与 AGSL/Kiroshi 着色器）、SoundSight 式声音事件图标与手柄触觉提醒叠进 MR 成片；弹幕经局域网手机/浏览器 PWA 投递。
5. **推流与输出**：MVP 把 Program 经 ffmpeg 送到 Mac OBS，由 OBS WebSocket 反向控制场景与切镜（`cast obs-doctor` 已防 OBS 33.0.3 `SetVideoSettings` 崩溃、`.sentinel` 锁与 macOS 本地网络拦截），OBS 负责 RTMP/SRT 推 B 站/抖音与本地录制；v2 做端侧 MediaCodec H.265 硬编 + RTMP/SRT 直推、WebRTC/WHIP 到 CastMesh 局域网多屏与 NAS；GhostInput 模式锁死设备 HDMI 旁路，让外部导播直接吃 Dock DP_IN。
6. **Agent 控台与复盘**：导播状态暴露为 `director_*` MCP 工具，Claude Code/Codex 可经事件/语音触发切镜，并联动 c6 PicoFlow 热档（温度越线自动降码率或切源）；下播自动产出多轨录制、切镜日志与高光切片，经 GazeDrop 回传手机生成发布草稿。

**技术方案**

- **源接入**：`internal/cast`（FLV 拉流 `:3342`/USB 回环 `:13342`、ffmpeg、`cast camera` scrcpy VST 且强制 `--no-audio`）；`internal/gaming` 的 UVC/HID 与 MS2130 枚举；Dock DP/HDMI-IN 状态读取（知识库含 HDCP、PD 协商、无 Fast Role Swap 插拔 VBUS 断电黑屏、先接 PD 再接信号）；PICO Connect 三屏在 Mac 侧为三个虚拟显示器，经 OBS 显示器采集或 `internal/mac` 枚举。
- **导播墙 UI**：Spatial Compose（Kotlin）多面板 + `EyeTrackingProvider`/`HandTrackingProvider`/`HMDTrackingProvider`；凝视命中用 gaze ray 与面板 AABB，dwell 计时 + pinch 确认；状态用快照模型 + WS/NDJSON 推送（参考 controller-tracker-harness），`SpatialHapticBridge` 给切镜/告警触觉。
- **合成**：MVP 合成在 Mac/OBS 侧完成（ffmpeg 叠加字幕/图层），头显只做导播 UI 与源聚合；v2 端侧 Vulkan 合成，深度遮挡走 `XR_META_environment_depth` 与 `XR_PICO_spatial_mesh`；字幕接 HoloVoice；弹幕墙接 NetSight；gaze/骨架 overlay 复用 harness 数据结构。
- **编码推流**：MVP 不碰端侧硬编推流——新增 `internal/director` 的 OBS WebSocket 客户端（`GetSceneList`/`SetCurrentProgramScene`/`GetInputSettings`/`ToggleStream`），Program 流走 `127.0.0.1:13342` 回环或 tailcat；v2 用 MediaCodec H.265 + ffmpeg/自研 RTMP/SRT mux，WebRTC/WHIP 用轻量栈，CastMesh 局域网分发可用 mDNS 发现 + HTTP-FLV/WebRTC。
- **无障碍**：SilentStage 字幕轨 + 声音事件图标（与 Top 4 SoundSight 共享事件总线）+ 手柄 50–500 Hz 波形码。
- **契约与安全**：新增 `spacepro director status|sources|cut|overlay|stream` 与 `spacepro_director_*` MCP（schema 反射自动注册）；切镜写审计；开始公网推流属 `[W!]`，需 `--confirm` 或 GazeGate 式凝视审批；OBS WebSocket token 存钥匙串/环境变量，不入仓。

**MVP 范围（1–3 天）**

- Day 1：Mac 主链路跑通——`cast flv-start` → OBS ffmpeg 源收 `http://127.0.0.1:13342/test.flv?abr_pts=-800`（`hw_decode:true`、`buffering_mb:1`、重连 1 s、静音源）→ OBS 推本地 RTMP 或测试直播间；新增 `spacepro director` 最小命令与一个手机/桌面导播页（源列表、状态、OBS WS 切场景、电平/码率/延迟轮询）。
- Day 2：Spatial Compose 导播墙 APK——4–6 面监视器、gaze dwell 预监、pinch/手柄切 Program、电平角标与切镜日志；切镜经 WS/MCP 调 Mac OBS；HoloVoice 字幕作为 OBS 文本/ffmpeg 字幕源进成片。
- Day 3：弹幕空间墙或 gaze 环 overlay 二选一打磨 + 录制 60 秒「一副 PICO 就是一支直播团队」钩子片（先给成片效果、再揭晓眼神切镜机制）+ README 与演示脚本；端侧直推/SRT/WHIP 写入 v2 工单。

**惊艳点**：「一副 PICO 就是一支直播团队」精准命中主播与 UP 主人群；MR 导播墙 + 眼神切镜的现场演示在大赛与 B 站都极具冲击，切镜动作本身可被翻拍模仿；深度遮挡的弹幕与离线字幕让「MR 直播」交付的是成片而非概念，创作者会自发做教程与二创。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 端侧 MediaCodec H.265 + RTMP/SRT 硬编推流是最大工期坑 | MVP 把 Program 输出交给 Mac OBS WebSocket 高质量交付；端侧只做导播 UI/源聚合；直推与 WHIP 列 v2，先用 ffmpeg 主机编码 |
| 多源同时解码（4K FLV + VST + UVC）导致热/内存压力 | 非预监/非 Program 源只取缩略低帧率；源数量上限；热阈值联动 Thermal Reactor/PicoFlow 降档；`xr perfetto` + thermal 监控 |
| Dock DP_IN 取流遇 HDCP/PD/插拔黑屏坑 | 严格按知识库引导「先接 PD 再接信号」；DP 源先做状态回读与外部机位；HDCP 内容不强行采集，用 MS2130 UVC 作主采集 |
| OBS 33 macOS 本地网络拦截与崩溃 | 主路径走 `127.0.0.1:13342` USB/tailcat 回环；用 `cast obs-doctor` 做 `.sentinel` 清理与 Local Network 体检；给出授权步骤 |
| 误开播/公网推流合规风险 | 开始推流显式确认或凝视审批；默认只录本地或推测试直播间；审计日志记录每次开播/切镜 |
| 手机弹幕/导播接入的局域网安全 | 仅局域网 + 配对 token + 只读事件；mDNS 发现；不暴露公网；token 不入库 |

**挂靠项目 / 新仓库名建议**：主体并入 **`pico-space-pro-kit`**（新增 `internal/director`、`cmd/spacepro` 的 `director` 命令组、`spacepro_director_*` MCP、`examples/spatial-director` Spatial Compose 导播墙、`docs/SPATIAL_DIRECTOR_DECK.md`）；字幕挂 **`holovoice-xr`**、弹幕/着色器与设备图层挂 **`netsight-mr`**、文件回传挂 **`gazedrop-xr`**、审批复用 GazeGate（REST）。若做成创作者品牌独立产品，可新仓 **`spatial-director-deck`**，但 MVP 阶段必须留在 kit 内复用全部采集与契约原语。

---

### Top 2 · Spellbook 咒语书：飞行模式也能施法的离线语音系统 Runtime

**编号 c7 ｜ 总分 25.5/30（wow 9.5 · feasible 9.0 · value 7.0）**

- **一句话卖点**：不念云端助手，念一句自定义咒语就能让 PICO 切出口、起 sshd、开录屏、摆三屏、锁 90 Hz；常驻只有 VAD/KWS，歧义时才加载 3B 本地模型，咒语可示范录制并编成可扫码分享的卡牌。
- **目标用户**：独立游戏开发者（最强表述来源）、硬核极客/黑客、重度 Claude Code/Codex 程序员、B 站科技区 UP 主、玩梗 Z 世代、开源项目维护者；魔法包装面向泛用户破圈。

**核心体验流程（眼手交互）**

1. **唤醒与念咒**：佩戴态（`mProximityPositive`）或手柄按键唤醒咒语书；常驻 `ten-vad` 门控 + 自定义关键词唤醒（sherpa KWS 或 ASR 关键词），用户念「开启机房」「切直连」「开始录屏」，流式中英 zipformer 出文本。
2. **意图路由**：简单咒语走规则/意图表（精确触发词 + 槽位，如「把帧率锁到 90」「开三屏」「切 WARP」），直接映射 spacepro 写工具并遵守 `--confirm`/退出码 4 契约；歧义或复杂自然语言才按需加载 `Qwen2.5-3B Q4_K_M`（llama.cpp Vulkan、`-t 4`、`-c 4096` + q8_0 KV）做意图分类与参数抽取，用完空闲卸载；热/内存红线时经 offline tunnel 把推理卸到 Mac Ollama/MLX。
3. **凝视审批高危动作**：咒语命中写操作（改 VPN、`phantom-fix`、侧载 APK、起停服务、重启）时，空间浮出咒语卡与 diff 摘要，gaze dwell 约 400 ms + pinch 或念「确认」放行；移开视线、超时或未佩戴即拒绝，全部写入只追加审计。
4. **施法执行与反馈**：动作层调用 spacepro 64 个 MCP 工具/CLI、294 项 App Functions、ADB shell/settings/am/pm/appops、轻量 AccessibilityService/Intent/broadcast、本机 sshd/ADB 回环与 c6 PicoFlow 仪式序列；结果以咒语卡翻面呈现（成功/失败 + 退出码 + remediation），并用 Piper/Kokoro 离线 TTS 小声反馈。
5. **示范编咒**：「示范一遍」模式融合语音、眼手射线与系统事件（`uiautomator` 树 + `xr interact` 节点事件）归纳触发词、动作序列与成功断言（如 `ss -tlnp` 见端口、`curl` 返回 200），生成咒语 YAML 草稿。
6. **卡牌分享**：咒语卡带稀有度（普通/稀有/史诗，按动作风险与复杂度）、用量与成功率；导出卡牌图 + 二维码（内容为咒语 YAML 包的哈希与载荷），经 GazeDrop/局域网/二维码分享；朋友扫码导入时先展示 diff，高危咒语重新走审批。

**技术方案**

- **语音栈**：直接复用 HoloVoice 已在真机跑通的 sherpa-onnx 链路（`ten-vad.onnx` 0.3 MB + `x-asr-480ms-streaming-zipformer-zh-en-punct-int8` 127.7 MB + `sherpa-onnx-static-link-onnxruntime-2.0.3.aar`，ORT ≥ 1.24.4 SIGILL 修复）；自定义 KWS 用 sherpa-onnx keyword-spotter 或在 ASR 文本上做关键词/多触发词匹配；模型包经 `scripts/offline-llm-pack.sh` 推送并做 SHA-256 与 `MemAvailable` 预检。
- **意图 Runtime**：新增 `internal/spellbook`（主机编排 + 设备端薄服务/APK）；咒语格式 `spell.yaml`（`triggers`、`slots`、`steps`（引用 spacepro 命令/MCP 工具/App Function/ADB/HTTP/SSH）、`assert`、`risk`、`confirm`）；路由适配器接口化：`RuleIntent`（零成本）/`OnDeviceQwen3B`（spawn `llama-server 127.0.0.1:8080` OpenAI 兼容，空闲超时退出）/`MacTunnel`（offline tunnel）；加载前读 `/proc/meminfo MemAvailable` 与 thermal，不满足则降级规则或 tunnel。
- **动作层**：经 spacepro MCP（stdio/HTTP）与 `internal/adb`；App Functions 按 `docs/APP_FUNCTIONS_CATALOG.md` 生成适配器；Accessibility 动作由自研轻量 APK 提供；本机/ Mac 动作走 `spacepro-sshd :2222` 与 `ssh -R`。
- **安全**：动作分级 `[R]/[W]/[W!]`；W! 强制凝视审批 + JSONL 审计（咒语 id、时间、触发原文哈希、动作、参数哈希、批准方式、结果退出码）；默认 dry-run 预览；非 TTY 不挂起。
- **卡牌 UI 与分享**：Spatial Compose 卡牌（稀有度边框/翻面动效/用量统计）；二维码用 Go `skip2/go-qrcode` 或设备端 ZXing；分享走 GazeDrop `gazedrop://beam` 与局域网 HTTP；咒语包导入即 lint + diff 预览，不自动执行。

**MVP 范围（1–3 天）**

- Day 1：咒语 YAML + 规则意图引擎 + 5 条内置咒语（开无线桥 `wireless up`、`phantom-fix`、`cast flv-start`、开始/停止 `xr capture-video`、锁刷新率 settings）跑通「语音 → ASR 文本 → spacepro 命令 → 卡牌结果」；ASR 优先复用 HoloVoice `:9488` 或 kit `captions` 客户端。
- Day 2：Spatial Compose 咒语书 UI（咒语列表、施法卡牌、结果翻面、审计历史）+ 高危凝视审批卡 + JSONL 审计；最小自定义唤醒（ASR 关键词）与手柄按键唤醒。
- Day 3：「示范编咒」最小版（录制 ADB/spacepro 命令序列 + 语音触发词 → YAML + 断言模板）+ 卡牌二维码导出/导入 + 3 分钟演示片；Qwen3B 意图路由作为可选开关（模型包已在机时接入 llama-server）。

**惊艳点**：念咒语施法 + 稀有度咒语卡 + 二维码分享是天生的模因传播闭环；飞行模式离线施法的反差极强；魔法包装让一个系统 Runtime 破圈到泛用户，「念一句让 PICO 切出口、起 sshd、开录屏」对极客与评委双重命中（wow 9.5 为全场最高一档）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 语音动作层与 HoloVoice、Neural Bus 明显重叠 | Spellbook 只做「咒语/意图/卡牌」产品层；VAD/ASR/模型总线复用 HoloVoice 与 REST Neural Bus，不重造语音栈 |
| 语音误触发/误执行高危动作 | 规则白名单 + 短唤醒会话窗 + W! 凝视审批 + 超时拒绝 + 审计；默认只执行只读/低危；支持「咒语冷却」 |
| 3B 模型加载触发内存红线/掉帧/发热 | 按需加载、空闲卸载、`MemAvailable` 闸门、`-t 4`、q8_0 KV、`-c 4096`；MVP 以规则为主、LLM 为可选 |
| 自定义 KWS 在噪声/方言下不准 | 先用流式 ASR 文本关键词 + 多触发词；KWS 模型后置；麦克风链路用 `audio-doctor` 护麦 |
| 卡牌分享带来恶意咒语供应链风险 | 导入只展示 diff 与风险分级、默认不执行、高危重新审批；咒语包内容哈希；社区卡牌经仓库 review |
| 商店对语音控制设置类应用敏感 | 侧载 + 开源定位，分发走仓库与大赛，不依赖商店审核 |

**挂靠项目 / 新仓库名建议**：主机编排并入 **`pico-space-pro-kit`**（`internal/spellbook`、`spacepro spell list|cast|record|card`、`spacepro_spell_*` MCP、`examples/spellbook`）；设备端卡牌 APK 可独立新仓 **`spellbook-xr`**；语音复用 **`holovoice-xr`**，投递/二维码深链复用 **`gazedrop-xr`**，审批闸与 Top 6 PicoFlow/GazeGate 共用。

---

### Top 3 · Packet Rivers 流量长河：可手势改道的空间分流与零泄漏审计

**编号 c1（合并 24 条网络分流与空间可视化变体）｜ 总分 25.2/30（wow 9.2 · feasible 8.0 · value 8.0）**

- **一句话卖点**：把整机每条真实连接变成锚在房间里的发光河流；凝视看命中规则，捏合把流拖进直连、WARP、tailcat、局域网或黑洞，规则秒级生效，代理中断即熔断，通关审计就是真实零泄漏报告。
- **目标用户**：硬核极客/黑客、安全研究员、PICO 系统工程师、重度程序员、B 站科技区 UP 主、智能家居发烧友、大学生、赛博朋克 2077 粉丝、玩梗 Z 世代、开源项目维护者，以及有真实网络运维需求的作者本人。

**核心体验流程（眼手交互）**

1. **进入河流空间**：戴上头显启动 Packet Rivers，采集层以 1–2 Hz 聚合轮询 Clash/mihomo `GET /connections`（连接链、命中规则、策略组、上下行）、`/proc/net/tcp{,6}` inode 与 `/proc/<pid>/fd` 归属、`ss -tunp`、`dumpsys netstats`；每条活跃连接生成一条从应用锚点流向出口航道的发光贝塞尔河流——颜色编码出口（DIRECT 绿、代理/WARP 蓝紫、tailcat 青、LAN 黄、黑洞红），宽度/流速编码带宽，粒子密度编码包率；NetSight mDNS 设备表把对端映射为真实设备名。
2. **凝视读流**：gaze 某条河或节点弹出读数卡——应用/UID、目标域名或 IP、命中规则与策略组、chain、实时速率、连接时长；可展开历史与进程信息。
3. **捏合改道**：pinch 抓住河流拖到出口航道（直连/WARP/tailcat/局域网/黑洞），或在规则卡上切换策略组；写操作经 Clash API（`PUT /proxies/<group>`、`PUT /configs`）热生效，或热写 profile 规则后 reload；支持场景 profile（在家/出差/赛期直播）、Wi-Fi MLO、USB-C 千兆、`ssh -R` 多出口与故障切换。
4. **熔断与审计**：数据面持续比对「策略应走出口 vs 实际出口」；Clash/TUN 中断或出口健康检查失败时 fail-closed——受管流切黑洞/阻断并红色告警，绝不静默 DIRECT 回退；所有改道、规则变更、熔断写只追加审计。
5. **关卡化审计（Packet Fleet）**：泄漏流（未按策略走代理的连接）做成红色敌舰沿河流逆行；gaze + pinch 拦截/改道即「歼灭」，通关后生成真实零泄漏报告（连接清单、规则命中、出口证据、可选 PCAP 摘要），导出 Markdown/JSON 与可转发海报。
6. **联动**：与 Top 7 RF Cartographer 共享空间图层（弱信号区与串流丢帧关联），与 Top 6 PicoFlow 联动（进入书房锚点且 RSSI 低于阈值 → 降 PICO Connect 码率或切 USB-C 有线）；MCP 暴露 `net.connections/net.reroute/net.audit` 供 Agent 运维。

**技术方案**

- **采集与归属**：新增 `internal/netriver`；Clash RESTful API（端口与 secret 从 FlClash/mihomo 配置发现，MVP 支持用户显式配置 `CLASH_API`/token，token 存本地不入仓）；连接归属用 `/proc/net/tcp` inode + `/proc/*/fd`（shell 可读范围）+ `dumpsys netstats` UID 统计 + mihomo 连接 metadata 的 process 路径多源交叉，不确定标「未知」；`ss` 用系统 toybox 或静态二进制。
- **策略知识库**：默认规则集直接采用 `docs/handoff/PICO_DOMAINS_DIRECT.md` 的真机结论——`picoxr.com`/`picovr.com`/`dlpicoxr.com` 国行端点与私网段（`10/8`、`172.16/12`、`192.168/16`、`100.64/10`、链路本地、多播）必须 DIRECT 且置于 TUN 劫持之前；共享字节系后缀不做粗粒度直连。
- **数据面共存**：FlClash 单 VpnService（mihomo TUN）+ tailcat 用户态 WireGuard 已验证共存；河流的出口航道与 `internal/wireless`、`internal/netdeck` 复用同一套桥状态。
- **空间渲染**：Spatial Compose 或 WebSpatial（React + Three.js/WebXR）做粒子河流（曲线 + additive shader + 深度遮挡）；出口航道用 Spatial Anchor 钉在房间固定方位；聚合数据经 WS 推送；设备标注复用 NetSight `:9477` mDNS。
- **控制与熔断**：Clash API 切组/热 reload；`spacepro net reroute --flow <id> --exit <group>` 走 JSON 信封与确认契约；出口健康检查（HTTP 探测 + 延迟/丢包）驱动状态机；fail-closed 动作可配置（默认告警 + 切安全 profile，阻断需显式开启）；审计 JSONL。
- **报告/抓包**：`spacepro net audit --format md|json|poster`；可选静态 `tcpdump` PCAP 或 Clash 日志作证据；报告只含五元组/域名/规则/出口，不含 payload 与凭据。

**MVP 范围（1–3 天）**

- Day 1：CLI 数据面——`spacepro net rivers --json` 轮询 Clash `/connections` + `/proc` 归属 + netstats，输出归一化流 JSON；`spacepro net audit` 按策略对照生成零泄漏报告与泄漏清单；在机上 FlClash 真机验证。
- Day 2：WebSpatial/Spatial Compose 河流只读面板（20–50 条流、出口着色、流速编码、gaze 读数卡、NetSight 设备名）。
- Day 3：gaze+pinch 改道（2–3 个固定策略组）+ 熔断开关与审计日志 + 红色泄漏敌舰最小关卡 + 报告导出；多出口自动故障切换、PCAP、24 变体全量列为 v2。

**惊艳点**：每条真实连接化作锚在房间的发光河流、泄漏流做成红色敌舰、凝视捏合即可改道——画面是天然 B 站封面镜头；通关审计还是可转发的真实零泄漏报告，把网络运维变成可玩关卡与安全社区货币，现场演示与传播力极强。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| Clash API 端口/鉴权发现与 FlClash 私有配置读取受限 | MVP 让用户配置 API 地址与 secret（本地存储）；只读 `/connections` 先行；提供 mihomo `external-controller` 配置指引；不尝试越权读 App 私有目录 |
| `/proc` 连接→UID/包名在 Android 16 受限 | 多源交叉（netstats/ss/mihomo process metadata）；归属不确定显式标「未知」，不臆测 |
| VPN/热写规则难进商店、易被安全软件关注 | 侧载 + 开源；默认只读可视化，改道显式触发；所有写操作 dry-run/确认/审计 |
| 24 变体合并后范围过大 | 严格取核心切片：河流可视化 + 读数 + 捏合切组 + 审计；PCAP/多出口切换/敌舰游戏化只做最小 |
| fail-closed 熔断可能断掉用户自己的网络 | 熔断动作可配置（默认仅告警/切回直连安全 profile）；提供一键恢复；熔断状态空间强提示 |
| 高频轮询 + 粒子渲染增加热/电 | 1–2 Hz 聚合、视距外降帧、粒子数上限；与热管理联动 |

**挂靠项目 / 新仓库名建议**：主体并入 **`pico-space-pro-kit`**（`internal/netriver`、`spacepro net rivers|audit|reroute`、`spacepro_net_*` MCP；FlClash 探测复用现有 flclash 代码与 `scripts/install-flclash-apk.sh`；规则引用 `docs/handoff/PICO_DOMAINS_DIRECT.md`）；空间图层挂 **`netsight-mr`**；独立空间 APK/关卡可新仓 **`packet-rivers`**，MVP 留 kit。

---

### Top 4 · SoundSight 声形雷达：把世界的声音钉在真实声源上的触觉总线

**编号 c22 ｜ 总分 25.0/30（wow 9.0 · feasible 7.0 · value 9.0）**

- **一句话卖点**：HoloVoice 管人声，SoundSight 管门铃、敲门、烟感、婴儿哭、水壶哨和车笛：麦克风阵列离线分类并估向，在真实位置炸开空间光符，同时用手柄节奏震给听障用户；烟感联动摄像头和全屋闪灯。
- **目标用户**：听障用户（高频刚需、社会价值最强）、听障家属、智能家居发烧友、安全研究员、老师/教育工作者、音乐人、大赛评委与应用商店编辑、主播（SilentStage 无障碍切片）。

**核心体验流程（眼手交互）**

1. **佩戴启动雷达**：进入 SoundSight 空间模式，低功耗声音事件引擎常驻——麦克风 PCM 经 VAD 门控后送 DS-CNN/YAMNet 级小模型（LiteRT/ONNX，NPU/CPU）分类门铃、敲门、烟感/CO 警报、婴儿哭、水壶哨、车笛、狗叫、玻璃破碎等 12+ 类；可接入 HoloVoice PCM、Mac CoreAudio 守护、手机/LAN 麦克风节点作为补充源。
2. **事件显形**：命中事件后用波束成形（GCC-PHAT/IPD）或 MVP 的左右声道能量差估方位，结合 SLAM 位姿与深度场景，用 Spatial Anchor 把 glyph（类别图标 + 置信度 + 次数 + 频谱环）钉到物理声源方向/位置；glyph 参与深度遮挡，视野边缘同时有类别文字与颜色编码。
3. **触觉转译**：事件总线把类别映射为 HyperSense 手柄波形码（50–500 Hz 的不同节奏：门铃双短振、烟感连续强振、婴儿哭三长），双手柄与腰带马达协同，并转发 LAN 手机/手表震动。
4. **系统声音补抓**：`NotificationListenerService` 捕获通知音与智能家居/门铃 App 通知，`AudioPlaybackCapture` 补抓媒体与系统音；30 秒声音黑匣子环形缓存（PCM + 事件 + 时间戳），「回放刚才」可看频谱、可听、可导出。
5. **高危联动**：烟感/CO/玻璃破碎等高危事件经 NetSight 拉起 ONVIF 摄像头画面锚到墙边、触发 Home Assistant/Matter 闪灯并通知家属；语音段自动交 HoloVoice 出字幕，组成「人声 + 环境声」完整无障碍套件。
6. **校准与统计**：用户凝视某 glyph 标记「这是我家门铃」，用本地样本做小样本校准/模板（不上云）；事件统计日报（今日门铃 3 次、烟感测试 1 次）可导出。

**技术方案**

- **音频通路（核心风险点）**：优先复用 HoloVoice 已验证的阵麦 PCM 守护与 `spacepro captions` 链路（16 kHz PCM、UNPROCESSED、护麦）；第三方 App 大概率拿不到 12+1 阵列原始多通道，MVP 用自有/HoloVoice 麦克风权限的可用通道（通常单/双声道），估向降级为「声道能量差 + 头姿」的粗方位锥（约 ±30–45°），精确波束成形锚定真实声源列为依赖官方感知通路/合作的 v2。
- **分类模型**：YAMNet（AudioSet 521 类，tflite 约 3 MB）或 DS-CNN（声音事件/关键词，<1 MB）经 `examples/spatialml-litert` 同款 LiteRT/SpatialML 在 Hexagon NPU 或 CPU 跑；12 个目标类用 ESC-50/AudioSet 公开片段微调 DS-CNN；也可复用 sherpa-onnx ORT 栈的声音事件模型。
- **空间锚定**：`EyeTrackingProvider`/`HMDTrackingProvider` 6DoF + `XR_PICO_spatial_mesh`/深度 + `XR_EXT_spatial_anchor`；方位射线与 mesh 求交得锚点；Spatial Compose 渲染矢量 glyph 与频谱。
- **触觉**：PICO 手柄 haptics API + `SpatialHapticBridge` 基础，自定义振幅/频率/节奏 pattern；LAN 转发经 NetSight 式 WS/mDNS 到手机 PWA。
- **系统捕获与联动**：`NotificationListenerService`（用户授权通知访问）、`AudioPlaybackCaptureConfiguration`（合规范围内）；事件总线与 HoloVoice `:9488` 对接；ONVIF 发现/RTSP 拉流、Home Assistant REST/Matter 经 NetSight `:9477` actions 与 c6 PicoFlow 规则。
- **黑匣子**：30 s 16 kHz mono PCM（约 0.5 MB）环形缓冲 + 事件日志；导出仅本地、脱敏。

**MVP 范围（1–3 天）**

- Day 1：音频采集 + YAMNet/DS-CNN 12 类推理（设备端 LiteRT 或主机）+ 事件 JSON 流；用手机播放门铃/烟感/婴儿哭公开样本完成真机分类演示；`spacepro sound events` CLI 输出。
- Day 2：Spatial Compose 雷达模式——glyph 按粗方位（声道差 + 头姿）锚定 + 类别/置信度/频谱 + 手柄 pattern 震动；NotificationListener 通知事件最小版。
- Day 3：30 秒黑匣子回放 + 与 HoloVoice 字幕同屏 + 一个高危联动（HA 闪灯或 ONVIF 拉流卡片二选一）+ 听障叙事演示片。

**惊艳点**：把门铃、烟感、婴儿哭的声音在真实方位炸成光符并配触觉节奏——听障故事自带泪点与转发欲，「声音显形」的 AR 画面又是硬科技奇观；与 HoloVoice 组成完整无障碍套件，是获奖与口碑最强候选之一（value 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 第三方拿不到 12+1 阵列原始多通道，波束估向钉真实声源缺数据通路 | MVP 诚实交付「事件分类 + 粗锚点 + 触觉」；精确方位用双声道/头姿锥并在 UI 标注精度；长期走 PICO 官方感知 API 或合作通路 |
| 分类误报/漏报（电视、雨声混淆） | 置信度门控 + 多模型/阈值 + 用户校准样本；高危事件宁可多报，联动前二次确认 |
| 麦克风常驻的隐私与电量 | 全本地推理、音频不出设备；VAD 门控 + 小模型 + 佩戴态激活；热/电监控 |
| 触觉 pattern 与其他 App 冲突 | 仅在本 App 空间模式触发；强度可调/可关 |
| 无障碍功能的审核与预期管理 | 侧载 + 开源；明确不替代专业告警设备，烟感等以提醒/联动为主 |

**挂靠项目 / 新仓库名建议**：新仓 **`soundsight-xr`**（独立无障碍品牌与 APK）；音频守护/ASR 复用 **`holovoice-xr`** 与 kit `internal/captions`、`system/audio-doctor`；设备图层与 ONVIF/HA 联动挂 **`netsight-mr`**；自动化规则挂 Top 6 PicoFlow；可作为 HoloVoice 套件的「环境声模块」合并发布。

---

### Top 5 · BeltRack / PicoBox 腰上机房：Termux+proot 的 7×24 ARM Linux 服务器

**编号 c10（合并 16 条腰带 Linux 机房变体）｜ 总分 24.9/30（wow 8.9 · feasible 7.0 · value 9.0）**

- **一句话卖点**：390 g 分体计算盒就是一台 8 核 Oryon/16 GB/NPU 服务器：apt、tmux、code-server、Claude Code、llama.cpp、MCP 和全套守护住在 proot Ubuntu 里，眼镜是 4K 空间终端；重启自愈、可快照、多台 Mac 可 SSH，摘镜继续跑。
- **目标用户**：重度 Claude Code/Codex 程序员（正中作者日常工作流）、PICO 系统工程师、开源项目维护者、安全研究员、智能家居发烧友、独立游戏开发者、赛博朋克粉丝、B 站科技 UP 主、大赛评委。

**核心体验流程（眼手交互）**

1. **首引装机（一次性）**：USB 连 Mac，`spacepro` 一键引导——侧载 Termux、推送 `bootstrap-wireless-kit.sh` 与静态工具、执行 `system phantom-fix --confirm`、配置 Doze 白名单与电池不优化；Termux 内 `pkg install proot-distro && proot-distro install ubuntu`（arm64），装 tmux/openssh/python3/go/node，`/data/local/tmp` 放静态 Go 工具链与 spacepro-sshd。
2. **自启值班**：Termux:Boot + runit/supervisord 按依赖点亮 sshd（:2222）、tailcat、MCP 服务、FlClash（Android 侧）、NetSight/HoloVoice 伴生桥与离线模型守护；phantom-fix 解除 32 子进程上限，`termux-wake-lock` 保活；空间机架面板显示每个服务的 PID/端口/重启次数/日志尾。
3. **戴上眼镜进机房**：Spatial Compose/WebSpatial 多终端窗（ttyd/code-server 指向 localhost）+ 锚定腰盒的机架面板（每个服务一个机架单元，绿/红状态灯、CPU/内存/热/频率迷你图）；蓝牙/USB 键盘为主、眼动聚焦窗口、手柄/触控切换；真实 PTY-over-WS 终端（Persona/Buffin 已真机验证）。
4. **自控闭环**：USB 首引后 `adb tcpip 5555` + `adb connect 127.0.0.1:5555` 经端口转发实现 ADB 自举自控；Linux 内服务经 tailcat/`ssh -R`/USB-C NCM/AX88179 千兆接入多台 Mac；Mac 上 Claude Code/Codex 经 SSH/MCP 在腰盒内跑任务；sensor-bridge 把 gaze、手、mesh/dToF、麦克风以 WebSocket NDJSON 喂给 Linux Agent。
5. **坞站/移动双态**：坞站态接官方拓展坞（先 PD 后信号；注意 Mac 口约 15 W 而高负载约 22 W 的供电错配坑）+ 千兆 + exFAT NVMe 当家庭服务器；移动态靠腰带电池继续值班，摘镜后服务不停（stay-awake 只控屏幕/唤醒）。
6. **快照与克隆**：`spacepro belt snapshot` 打包 proot 根文件系统 + 服务配置 + 模型清单为状态卡（与 REST Pico Cartridge 同源），可回滚、可克隆给另一台 PICO；当众 reboot 后 Termux:Boot 约 60 秒按依赖自愈，Mac 侧 Agent 自动重连。

**技术方案**

- **运行时**：Termux + proot-distro Ubuntu/Debian arm64（零 root、零内核修改；proot ptrace 路径适合 CLI/服务/Agent，不跑重 GPU/容器）；明确避开 AVF Protected Microdroid（数秒看门狗重启、无 `/dev/kvm`）。
- **保活组合**：Termux:Boot、runit/supervisord、`max_phantom_processes=2147483647` + `settings_enable_monitor_phantom_procs false`（kit 已有 phantom-fix）、`dumpsys deviceidle whitelist`、`termux-wake-lock`；Mac 侧 LaunchAgent 保活桥。
- **终端与桌面**：ttyd + tmux、code-server；Spatial Compose/WebSpatial WebView 指向 localhost（network security config 放行 cleartext localhost；规避 `SpatialVisibleWebView` DecorView=INVISIBLE 0FPS 坑与 spatial-lint cleartext 规则）；PTY-over-WS 参考 Buffin 真机方案。
- **网络**：tailcat 静态 arm64（必须注入 `HOME=/data/local/tmp/.spacepro-ssh`、`XDG_CONFIG_HOME`，否则尝试 `mkdir /.config` 退出）、spacepro-sshd :2222、`ssh -R`、USB-C NCM、AX88179 USB 千兆（兼容性现场实测）、Wi-Fi MLO；复用 `wireless up` 四层桥。
- **Agent/AI**：proot 内跑 arm64 静态 spacepro + MCP、Claude Code（Node）；模型推理优先用 Android/Termux 原生 llama-server（Vulkan/CPU）而非 proot 内访问 FastRPC；sensor-bridge 复用 controller-tracker-harness 的 gaze/26 关节/HMD 快照结构。
- **可观测**：机架数据来自 `ss -tlnp`、`ps`、`/proc`、`/sys/class/thermal`、cpufreq policy 与 `spacepro system status`；日志轮转。

**MVP 范围（1–3 天）**

- Day 1：真机安装 Termux + proot Ubuntu（机上尚未安装则现场侧载引导），跑通 apt 装 tmux/openssh/curl/python 并起 sshd，从 Mac `ssh -p 2222` 进入真实 shell；新增 `spacepro belt status` 读 proot 服务/端口/进程。
- Day 2：ttyd + 空间终端窗跑真实 shell；机架状态面板（3–5 个服务灯 + CPU/内存）；Termux:Boot + runit 最小自启 + phantom-fix + wake-lock，reboot 验证自愈。
- Day 3：proot 内跑通一个真实 Agent 任务（如 spacepro arm64 交叉编译或 `mcp serve`）+ sensor-bridge 最小 WS（gaze 数据进 Linux）+ 快照脚本（tar rootfs + 配置/模型清单）+ 「腰盒机房」3 分钟演示片。

**惊艳点**：「390 g 腰盒变成 8 核 Linux 服务器、眼镜当 4K 终端、摘镜继续跑」是科技区爆款标题级设定；腰上机架面板 + 真机 apt/Claude Code 演示猎奇与可信兼备；当众 reboot 后 60 秒自愈的现场演示对评委是硬核加分（value 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 实测机尚未安装 Termux，Ubuntu/code-server/模型全套与 7×24 保活是绿地硬化 | MVP 只承诺「proot 真 shell + ttyd 空间终端 + 机架面板 + 一次 reboot 自愈」可信切片；全量愿景分阶段，引导脚本入 kit |
| proot 性能/兼容性（ptrace 开销、Docker/部分系统调用不可用） | 定位 CLI/服务/Agent 宿主，不跑容器与重编译；重活卸 Mac 或 Android 原生侧 |
| 后台被杀/Doze/phantom | phantom-fix + Termux:Boot + runit + wake-lock + 白名单组合；把「reboot 后自愈」写成 spacepro qa 验收剧本 |
| 长时间满载降频/发热 | 联动 Thermal Reactor 热预算（限频/降画质/迁推理到 Mac）；坞站供电坑知识库（15 W/22 W、先 PD 后信号） |
| USB 千兆/AX88179/NCM 兼容性未全部验证 | 主路径 Wi-Fi/tailcat/ssh -R；有线增强项现场实测并记录 |
| Linux 服务暴露面 | 只绑 localhost/tailcat 内网；sshd 仅密钥；不暴露公网；MCP 写闸与审计 |

**挂靠项目 / 新仓库名建议**：作为本领域底座并入 **`pico-space-pro-kit`**（新增 `internal/belt`、`spacepro belt init|status|snapshot|restore|boot-check`、`scripts/belt-*.sh`、`docs/BELTRACK_LINUX_RACK.md`）；终端方案参考 Persona/Buffin；与 Top 9 Rootless Dungeon 共用真实 Linux 判定；REST HostD/PicoRack 是其服务星座化、Pico Cartridge 是其快照克隆、Thermal Reactor 是其热闭环。独立仓建议 **`beltrack`**（Termux 引导 + 机架 APK），MVP 脚本与文档入 kit。

---

### Top 6 · PicoFlow 空间机关工坊：凝视、走位和手势驱动的系统自动化

**编号 c6（合并 12 条自动化与场景引擎变体）｜ 总分 24.7/30（wow 8.2 · feasible 8.0 · value 8.5）**

- **一句话卖点**：把「看一眼钥匙盘锚点、戴上头显、连上指定 Wi-Fi、温度越线或 LAN 事件」连成真实执行的房间机关；示范一遍即可录制，节点图是可 git diff、可被 Agent 改写、可经 MCP 调用的 YAML。
- **目标用户**：智能家居发烧友、天天开会的互联网打工人、重度 Claude Code/Codex 程序员、开源项目维护者、独立游戏开发者、大厂产品经理、安全研究员、老师/教育工作者、大赛评委。

**核心体验流程（眼手交互）**

1. **编排规则**：在空间工坊或 Mac 上编写 PicoFlow 剧本——触发器包括佩戴态 `mProximityPositive`、gaze dwell 命中持久锚点/图像标记、26 关节手势与手柄和弦、mesh 区域进出（走进书房锚点）、前台 App、SSID/MLO 变化、时间/日历、热/电阈值、NetSight/HA/GazeDrop webhook；动作调用 294 项 App Functions、spacepro 64 MCP 工具、ADB shell/settings/am/pm/appops、Accessibility/VUI、局域网 HTTP 与 tailcat/ssh 到 Mac 舰队。
2. **空间布防**：把触发器锚点钉在真实房间（钥匙盘位置放 gaze 标记、书房地面画 mesh 区域）；规则卡显示条件与动作链，MVP 用表单 + YAML，v2 提供可拖拽 DAG 节点图与只读可视化。
3. **dry-run 预览**：`picoflow run --dry-run` 逐节点打印将执行的动作与影响面（不写），空间里以幽灵预览展示将打开的面板/将切换的源；高危节点标红。
4. **真实触发执行**：事件总线匹配触发器 → 图编译为 DAG 按依赖执行；每步成功断言（`settings get` 回读、端口 `curl 200`、前台包名）、失败按补偿动作回滚、超时终止；空间中节点依次点亮。
5. **示范录制**：「示范一遍」融合无障碍事件、眼手射线与 uiautomator 树反推流程，自动生成触发器候选 + 动作序列 + 成功断言的 YAML 草稿，人确认入库。
6. **审计分享**：每次运行写审计账本（触发源、节点、结果、回滚）；YAML 入 git 可 diff、可被 Claude Code/Codex 经 MCP 改写（`picoflow lint/run`）、可经 GazeDrop/二维码分享；高危动作交 GazeGate 凝视审批。

**技术方案**

- **运行时**：新增 `internal/picoflow`（Go 主机侧 + 设备端轻量 agent）；YAML schema 含 `trigger`（类型枚举与参数）、`action`（引用 spacepro 命令/MCP 工具/App Function/ADB/HTTP/SSH）、`assert`、`rollback`、`on_failure`、`risk`；图编译为 DAG（拓扑排序、并行分支）；事件总线用设备端 WS/本地 NDJSON。
- **触发器采集**：佩戴态复用 stay-awake 的 `dumpsys power mProximityPositive` 轮询；gaze 命中复用 `xr interact`/gaze ray；mesh 区域用 Spatial SDK mesh/anchor + 点在多边形判定；网络用 `cmd wifi`/ConnectivityManager；热用 thermal_zone/cpufreq；webhook 起本地 HTTP（NetSight/HA/GazeDrop 已有 webhook 生态）。
- **动作层**：直接调用 kit 现有命令库与 MCP（schema 反射保证参数一致）；App Functions 按目录生成适配器并做包/版本探测；ADB 走 `internal/adb`；Accessibility 由轻量 APK 提供；LAN/SSH 用 Go 标准库与 `golang.org/x/crypto/ssh`。
- **安全契约**：动作分级、`--dry-run/--confirm`、退出码、JSONL 审计、高危审批接口（对接 GazeGate）；`picoflow lint` 检查危险动作、缺失断言/回滚。
- **空间 UI 与 MCP**：Spatial Compose 规则卡/场景列表/锚点管理；`picoflow_list|validate|run|runs|record` MCP 工具供 Agent 自然语言生成与修改规则。

**MVP 范围（1–3 天）**

- Day 1：YAML DAG 引擎 + 10 个动作适配器（settings/adb shell/spacepro 命令/HTTP/webhook/延迟/断言）+ dry-run/审计；3 条示例规则（佩戴→stay-awake；SSID 切换→切 Clash profile；热阈值→降刷新率/通知）。
- Day 2：设备端触发器服务（佩戴、SSID、热、webhook、gaze 锚点命中轮询）+ Spatial Compose 规则面板（列表/开关/运行历史/节点状态）。
- Day 3：成功断言 + 回滚 + 示范录制最小版（uiautomator + ADB 事件 → YAML 草稿）+ MCP 工具 + 「我家被头显接管了」实景演示（凝视钥匙盘锚点 → 触发灯光/切网络/摆三屏）。

**惊艳点**：把房间变成可录制的机关、示范一遍即生成可 git diff 的自动化；实景联动的 Rube Goldberg 式演示适合拍「我家被头显接管了」；YAML 可被 Agent 改写、可分享，是生态杠杆最高的枢纽之一（value 8.5）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| VR 节点图编辑器与无障碍示范录制是重件 | MVP 用表单 + YAML + 只读 DAG 可视化；录制先做 ADB/uiautomator 归纳；节点编辑器后置 |
| 触发器误报导致误动作 | 条件组合 + 冷却时间 + dry-run + 高危审批；默认规则只含低危动作 |
| 294 App Functions 权限/可用性因包版本而异 | 适配器运行时探测，不可用返回 remediation；不假设全部可调用 |
| 与 Home Assistant/NetSight 功能重叠 | PicoFlow 定位 PICO 本机眼手/系统事件 + spacepro 动作的编排层；HA/NetSight 是触发器与动作之一 |
| 长期运行稳定性/耗电 | 事件驱动优先、轮询间隔可配、佩戴态激活；服务走 phantom-fix/Termux:Boot 自启体系 |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/picoflow`、`spacepro flow`、`spacepro_flow_*` MCP、`examples/picoflow/` 规则库、`docs/PICOFLOW.md`）；触发器/设备图层复用 **`netsight-mr`**，投递复用 **`gazedrop-xr`**，审批复用 GazeGate，Linux 动作复用 Top 5 BeltRack；独立仓 **`picoflow`** 可选。

---

### Top 7 · Spatial RF Cartographer 信号显形：全屋 Wi-Fi/蓝牙体积热图测绘仪

**编号 c24 ｜ 总分 24.7/30（wow 9.2 · feasible 8.0 · value 7.5）**

- **一句话卖点**：戴眼镜走一圈，Wi-Fi RSSI 融合 6DoF 位姿和深度网格长成能穿过的彩色光雾；凝视任意位置读 dBm、信道、BSSID 和速率，挪路由器后再走一遍做差分，直接判断 mesh 节点位置和 PICO 互联卡顿根因。
- **目标用户**：网络/智能家居爱好者、硬核极客、PICO 串流用户（人人都有卡顿痛点）、B 站科技区 UP 主、安全研究员（无线测绘）、应用商店编辑、老师/教育工作者。

**核心体验流程（眼手交互）**

1. **开始测绘**：戴头显在房间行走，App 前台约 10 Hz 读 `WifiManager` 当前 RSSI/协商速率/链路频率，周期 `getScanResults` 记录 BSSID、SSID、2.4/5/6 GHz、信道与能力；经 ADB `cmd wifi list-scan-results`/`dumpsys wifi` 补全（已实测直接给出 BSSID/频段/信道/RSSI，含 5745 MHz 等 5/6 GHz AP）；BLE 6 channel sounding 对标签/同伴机测距列为 v2。
2. **位姿融合**：每个样本带时间戳，消费 OpenXR 6DoF（`HMDTrackingProvider`）位姿与 Spatial SDK 网格/平面/锚点，把 RF 样本投到房间体素场（如 0.25 m 体素，IDW/高斯核加权插值）。
3. **热雾显形**：additive 体积热雾渲染（颜色编码 RSSI 分级、透明度编码样本密度/置信度），支持深度遮挡与可穿行；弱信号偏红、强信号偏青金；叠加 NetSight 真实设备图层（AP/mesh 节点）。
4. **凝视读数**：gaze 任意体素弹出读数卡——RSSI dBm、协商速率、频段/信道、BSSID、采样数、时间；可切换 RSSI/速率/信道干扰/漫游视图。
5. **A/B 差分诊断**：挪路由器或加 mesh 节点后再测绘一次，两次体素场对齐到同一持久锚点坐标系做差分（改善绿/恶化红）；把弱信号区与 PICO Connect/FLV 串流丢帧、`xr capture-video` 卡顿时间戳关联，生成根因报告与 PicoFlow 规则（进入书房锚点且 RSSI < 阈值 → 降码率或切 USB-C 有线）。
6. **导出与 MCP**：热图/报告导出 PNG/GLB/JSON/Markdown；`rf query --at <anchor>` 供 Agent 查询；测绘卡经二维码/GazeDrop 分享。

**技术方案**

- **数据采集**：Android `WifiManager.ConnectionInfo`（rssi/linkSpeed/frequency）与 `ScanResult`（BSSID/SSID/frequency/channelWidth/capabilities）；Android 16 扫描限流与定位/附近设备权限（侧载授予）；ADB 侧封装 `spacepro rf scan` 调 `cmd wifi list-scan-results` 与 `dumpsys wifi`；样本 NDJSON 带单调时钟。
- **空间坐标**：OpenXR 头部位姿（设备坐标→世界锚点）+ `XR_PICO_spatial_mesh`；采样时刻与位姿插值对齐；体素化在设备端 Kotlin 或主机 Go。
- **渲染**：MVP 用 WebSpatial + Three.js Points/additive shader 点雾或 Spatial Compose 自定义渲染；深度遮挡依赖 MR 透视合成与 mesh；主机侧可生成 2D/3D 热图。
- **差分/报告**：两次测绘用持久 Spatial Anchor 或 mesh 配准对齐；体素差分统计；串流关联读 cast/Perfetto/FLV 丢帧日志。
- **MCP**：`rf survey start|stop|query|diff|export`。

**MVP 范围（1–3 天）**

- Day 1：`spacepro rf scan` 封装 `cmd wifi list-scan-results` + 设备端前台 RSSI 采样器（或 ADB 轮询）输出带时间戳 JSON；主机体素化并按头部位姿轨迹生成 2D 热图验证闭环。
- Day 2：WebSpatial/Spatial Compose 3D 体积热雾（点云体素 + additive + 深度遮挡）+ gaze 读数卡 + 视图切换。
- Day 3：A/B 差分 + 报告导出 + 与串流丢帧时间关联的最小诊断 + MCP 查询 + 挪路由器前后对比演示片；BLE channel sounding 砍掉。

**惊艳点**：走一圈把 Wi-Fi 信号长成可穿过的彩色光雾、挪路由器前后差分——视觉直觉又惊艳，直击人人都有的卡顿痛点；科技区与生活区都愿意转发；把 NetSight 图层升级为空间测绘仪，对定位 PICO 串流卡顿根因有真实工具价值。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| Wi-Fi 扫描限流/权限/后台限制 | 前台服务 + 运行时权限 + ADB 补全；当前连接 RSSI 10 Hz 为主、扫描 2–5 s 一次 |
| 位姿与 RF 样本时间对齐漂移 | 单调时钟 + 位姿插值；慢走、每点停留 |
| 体积热雾渲染打磨量大/性能 | 点精灵 + 体素上限 + LOD；MVP 先 WebXR 点雾 |
| 两次测绘坐标系不对齐 | 用持久锚点或 mesh 配准；MVP 要求同一锚点启动两次 |
| 受众偏偶发 | 定位 NetSight/kit 的测绘插件与传播单品，不做常驻 |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/rf`、`spacepro rf scan|survey|diff|export`、`spacepro_rf_*`）；空间图层与 **`netsight-mr`** 设备图层合并；与 Top 3 Packet Rivers 共享网络数据模型；新仓 **`spatial-rf-cartographer`** 可选。

---

### Top 8 · GameSage 离线军师：NPU 看懂三主机画面的端侧 AI 游戏陪玩

**编号 c19 ｜ 总分 24.6/30（wow 9.1 · feasible 7.0 · value 8.5）**

- **一句话卖点**：玩 PS5/Switch/Xbox 空间巨幕时，它实时识别 Boss 阶段、血条、死亡和弹窗，用离线 3B RAG 给出当前解法，把策略卡精准锚在血条旁并小声讲解；飞行模式可用，游戏画面一帧都不出局域网。
- **目标用户**：有 PS5/Switch/Xbox 的主机玩家（受众最大、付费意愿最明确）、游戏主播/虚拟主播、独立游戏开发者、B 站游戏区 UP 主、大赛评委。

**核心体验流程（眼手交互）**

1. **接入主机画面**：选择源——MS2130 UVC 采集棒（`internal/gaming` 已验证 UVC/HID）、官坞 Dock DP_IN（按 `docs/PLAYSTATION_AND_BEYOND_VISION.md` 核取流）、或 Chiaki/Moonlight 串流；画面以自有 Spatial Compose 空间巨幕呈现（面板 UV 坐标已知）。
2. **感知游戏状态**：2–5 Hz 低频抓帧送端侧 LiteRT/SpatialML（Hexagon NPU）跑轻量检测/OCR/状态分类——模板匹配 + 颜色分类识别 Boss 血条位置与长度、死亡结算画面、奖杯弹窗、小地图、加载界面；OCR 读血条数字/弹窗文字；游戏名先由用户选择或画面识别。
3. **语音玩家意图**：UVC 音轨/头显麦经 sherpa 识别玩家与队友语音（「这 Boss 怎么打」）作为 RAG 查询补充；Piper 离线 TTS 小声提示并对游戏音 ducking，不抢麦。
4. **RAG 攻略**：Qwen2.5-3B Q4（llama.cpp Vulkan `-t 4` 留核给 90 Hz 合成）+ 提前推送的游戏 wiki/攻略/个人笔记向量库（MVP 用 BM25/关键词检索）生成当前阶段解法；重 VLM/长上下文经 offline tunnel 调 Mac Ollama/MLX，移动态降级端侧小模型。
5. **策略卡锚定**：建议卡用 dToF/锚点钉到巨幕对应 UI 坐标（血条旁），参与真实手部遮挡；卡片随血条归一化位置移动；gaze 卡片展开完整攻略/视频时间戳。
6. **复盘与 MCP**：死亡事件打时间戳生成卡关地图（死亡点/Boss 阶段分布），喂 BlackBox/ReelAgent 切片；暴露 `sage.observe/advise` MCP 供 Agent 与直播联动。

**技术方案**

- **采集**：复用 `internal/gaming`（UVC 枚举/HID/controller-check）与 `internal/cast` ffmpeg 抓帧；DP_IN 取流需另核（HDCP/权限），MVP 以 MS2130 UVC 为主路径；帧时间戳对齐。
- **视觉**：`examples/spatialml-litert` 的 SpatialML securemr/readback + LiteRT/QNN 管线；MVP 用模板/颜色 + OCR（端侧轻量 OCR 或主机）做低频状态机（加载→玩法→Boss→死亡→结算）；v2 自标注少量血条/死亡帧微调 YOLO/MobileNet。
- **RAG**：Go 侧 BM25 倒排 + 攻略 Markdown 打包；v2 加 sqlite-vec 与 bge-small 级 ONNX embedding；LLM 走 llama-server `:8080` Qwen3B（内存红线内）或 Mac tunnel；提示词约束仅基于检索内容。
- **空间锚定**：自有巨幕面板的局部 UV → 世界坐标；检测到的血条归一化坐标映射到面板；深度遮挡用 mesh/depth。
- **音频/MCP**：sherpa ASR（HoloVoice 栈）+ Piper TTS；注意 `audio-doctor` 的麦克风劫持坑；`sage_observe|advise|deaths` 工具。

**MVP 范围（1–3 天）**

- Day 1：MS2130 UVC 接主机或演示视频，ffmpeg 抓帧 + OCR/模板识别血条与死亡画面（选 1 个演示游戏做深），输出状态 JSON 与时间戳。
- Day 2：Spatial Compose 巨幕 + 锚定策略卡（血条旁）+ BM25 攻略检索 + LLM/模板生成一句建议 + 离线 TTS 小声播报。
- Day 3：死亡卡关时间线 + `sage.*` MCP + Boss 血条旁出卡演示片；自研检测模型标注列 v2。

**惊艳点**：对着 PS5/Switch/Xbox 巨幕实时识别 Boss 血条并把攻略卡锚在血条旁——游戏区观众一眼看懂、录屏素材现成；离线军师兼具实用与梗；「游戏画面一帧不出局域网」对主机玩家是强隐私叙事（value 8.5）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 实时 Boss 血条/死亡/弹窗检测需自研模型与标注 | MVP 做 OCR+模板/颜色分类的 2 Hz 低频切片，选 1 个游戏做深；LiteRT 微调列 v2 |
| Dock DP-IN 取流需另核 | 主路径 MS2130 UVC（已验证）；DP_IN 先做源状态 |
| 3B RAG 质量/内存竞争 | MVP BM25 + 模板建议为主，LLM 可选；重推理 tunnel Mac；`-t 4` |
| 攻略版权/商店政策 | 攻略库用户自备或公开许可 wiki；不内置盗版；侧载/开源演示 |
| 建议延迟滞后 | 低频状态 + 预取当前 Boss 攻略；卡片锚定优先于实时生成 |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/gamesage`、`spacepro sage`、`spacepro_sage_*`，复用 `internal/gaming`/`internal/cast`/`internal/captions` 与 `examples/spatialml-litert`）；新仓 **`gamesage-xr`**（状态模型与攻略包）；与 Top 9 Rootless Dungeon 同属游戏线但定位独立。

---

### Top 9 · Rootless Dungeon 无根地牢：通关条件是真实 Linux 系统状态

**编号 c15 ｜ 总分 24.1/30（wow 9.6 · feasible 7.0 · value 7.5）**

- **一句话卖点**：一款没有假终端的地牢闯关：每层任务都在 PICO 计算盒的真实 Termux/proot Linux 里执行，生成密钥、起服务、写开机自启、部署 MCP、跑离线模型；判定只读真实系统状态，通关时你已经搭好一台随身服务器。
- **目标用户**：独立游戏开发者（最强表述来源）、黑客教学/编程初学者、硬核极客、学生与老师/教育工作者、速通与挑战二创玩家、B 站科技/游戏区 UP 主、大赛评委。

**核心体验流程（眼手交互）**

1. **进入地牢**：戴上头显，Spatial Compose 地牢地图（Kenney CC0 低多边形素材与真实房间透视混合）；玩家是「无根者」，每层一个终端祭坛（真实 PTY 窗，蓝牙键盘为主、手柄虚拟键盘/语音填入兜底，眼动聚焦）。
2. **第一层·密钥之门**：在 proot Debian 生成 SSH 密钥对、配置 authorized_keys、启动 sshd；判定引擎只读真实状态——`ss -tlnp` 见 :2222 监听且免密登录成功（spacepro doctor 同款检查），门开。
3. **第二层·服务之火**：安装 nginx 或 Python http.server 并写页面；判定 `ss -tlnp` + `curl -s -o /dev/null -w '%{http_code}' 127.0.0.1:80` 返回 200，火焰点亮。
4. **第三层·不死契约**：配置 runit/supervisord 与 Termux:Boot（Android 侧配合 phantom-fix）；杀掉服务进程后判定 PID 重生与端口恢复；可选当众 reboot 验证。
5. **第四层·总线召唤**：部署 spacepro MCP 并经 tailcat/ssh -R 暴露给 Mac 舰队；判定 Mac 侧经隧道 `spacepro mcp tools` 列出工具。
6. **Boss 层·模型之龙**：在 Termux/Linux 跑 sherpa/llama.cpp 小模型完成一次真实推理（离线识别一句语音或回答一个问题）；通关导出可并入 kit `scripts/` 的 setup 脚本与状态卡，游戏进度与 Top 5 真实服务双向绑定；速通计时 + 二维码战绩分享。

**技术方案**

- **判定引擎**：新增 `internal/dungeon`（Go），关卡 `Check` 接口：`PortListening`、`HttpStatus`、`ProcessRunning`、`FileExists/Contains`、`ServiceRestartsAfterKill`、`SshLoginOk`、`McpToolsListed`、`ModelInferenceOk`；判定经 ADB/sshd 在真实 proot 内执行只读命令（复用 `spacepro system doctor`、`ss`、`curl`），**绝不读游戏内脚本分支**。
- **终端**：复用 Buffin 真机验证的 PTY-over-WS 与 ttyd；Spatial Compose 终端窗 + `EyeTrackingProvider` 聚焦 + 蓝牙 HID 键盘 + 手柄虚拟键盘；命令提示可一键填入。
- **地牢 UI**：Spatial Compose + Kenney CC0 素材；地图节点即关卡，锚定房间/腰盒方位；通关动画、卡牌、本地/局域网计时排行榜。
- **环境与重置**：依赖 Top 5 BeltRack 的 Termux+proot 引导（`scripts/belt-*`）；关卡脚本幂等，每关有 reset（proot 内快照/重建），不破坏宿主；Android 侧写操作（phantom-fix）单独确认。
- **导出/分享**：通关生成 `dungeon-completed-setup.sh`（把玩家实际配置固化为 kit 风格脚本）+ 状态卡；战绩卡二维码/GazeDrop；速通录像走 `xr capture-video`/BlackBox。

**MVP 范围（1–3 天）**

- Day 1：2–3 关垂直切片——密钥登录（sshd + 免密）→ nginx/python 返回 200 → runit/Termux:Boot 自启；判定引擎 + 真实 PTY 终端窗（ttyd 或最小 PTY-over-WS）。
- Day 2：地牢地图 UI（3 个房间节点 + 祭坛终端 + 通关门/火焰动画 + 计时）+ 眼动聚焦/键盘输入 + 凝视 NPC 给命令提示。
- Day 3：第三关自愈判定（杀进程/reboot 验证）+ 通关导出 setup 脚本 + 战绩二维码 + 演示片；MCP/模型 Boss 列为后续关卡。

**惊艳点**：没有假终端的地牢，通关条件就是真实 Linux 系统状态，「通关即搭好随身服务器」把游戏、黑客教学和成果导出焊死；天然催生速通与挑战二创，全场最具刷屏相（wow 9.6 为 Top 10 最高）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 依赖尚未安装的 Termux/proot 绿地 | 与 Top 5 共用 Day 1 引导；MVP 切片在已装环境或现场引导；关卡数克制 |
| 玩家误操作搞坏设备环境 | 关卡在 proot 容器内（可整体删除重建）+ 每关快照/reset；Android 侧写操作单独确认 |
| 游戏打磨量与 3 天冲突 | CC0 素材 + 极简节点地图 + 终端即主角；玩法深度靠真实判定 |
| 本质一次性学习游戏，复玩/付费有限 | 定位大赛作品 + 开源教学 + kit 引导脚本的游戏化入口，价值在传播与生态反哺 |
| VR 内终端输入效率低 | 蓝牙键盘为主 + 手柄虚拟键盘/Spellbook 语音填入 |

**挂靠项目 / 新仓库名建议**：新仓 **`rootless-dungeon`**（游戏 APK + 关卡包）；判定与环境脚本并入 **`pico-space-pro-kit`**（`internal/dungeon`、`spacepro dungeon check|export`、`scripts/dungeon/`）；环境底座挂 Top 5 BeltRack；终端方案参考 Persona/Buffin；素材用 Kenney CC0。

---

### Top 10 · CableWizard 接线巫师：看得见线缆也读得到内核的 AR 装机医生

**编号 c16 ｜ 总分 23.6/30（wow 8.6 · feasible 7.0 · value 8.0）**

- **一句话卖点**：戴上头显看一眼充电器、线材和扩展坞，视觉识别 USB-C/PD/DP/MS2130/进风口，融合 ADB 读到的电压电流与热遥测，当场指出「这个口只供 15 W、高负载要 22 W，所以插电还掉电」，并把换线换口箭头钉在真实硬件上。
- **目标用户**：PICO 坞站/拓展坞用户（真实高频坑）、数码发烧友、B 站数码区 UP 主、装机/智能家居爱好者、开源社区支持者、大赛评委。

**核心体验流程（眼手交互）**

1. **对准硬件**：戴上头显对准桌面的充电器、USB-C 线、扩展坞、MS2130 采集棒、DP/HDMI 线与进风口；视觉层经 Camera2/`XR_PICO_camera_image` 双目彩透帧（或 MVP 用 `spacepro cast camera` 的 scrcpy VST 帧）识别类别与位姿；MVP 用颜色/形状/ArUco 标签 + 几何启发式，YOLO 级识别后置。
2. **锚定诊断箭头**：融合 dToF/空间网格把端口/线缆位姿投到真实 3D，诊断箭头与标签钉在对应端口（「此口约 15 W 档」「坞站 PD_IN 应先接」），支持真实手部遮挡。
3. **读内核遥测**：后端经无线 ADB/sshd 只读拉 `dumpsys battery`（电压/电流/充电状态/功率）、`dumpsys usb`（端口/角色/PD 协商）、`dumpsys power`、`dumpsys thermalservice`、`/sys/class/thermal/thermal_zone*`、cpufreq policy 频率与 `spacepro system status`；计算协商功率与串流/多屏/外设功耗差及电量曲线。
4. **知识库比对**：把仓库真机坑结构化为规则——Mac 口约 15 W 而高负载约 22 W（插电还掉电）、无 Fast Role Swap 坞插拔 VBUS 断电黑屏、先接 PD 再接信号、DFS 雷达迁移、进风口遮挡降频、100 W PD 档位、MS2130 带宽/HDCP；命中即出诊断卡。
5. **前后遥测验证**：按建议换线/换口/调整顺序后重采样 30–60 秒，对比充电功率/壳温/频率/掉帧，诊断卡显示「修复前 14.8 W / 41 °C / 降频 → 修复后高功率 / 温度稳定」。
6. **报告与反哺**：生成带前后遥测的诊断卡（导出/分享），问题包一键进 `spacepro system support-bundle` 与 doctor 知识库；MCP 暴露 `cable diagnose`；典型案例反哺 `docs/PITFALLS_AND_HARDWARE_BUGS.md`。

**技术方案**

- **视觉**：原生路径用 OpenXR `XR_PICO_camera_image` / PICO RelaxMR 相机扩展（扩展已导出但自有 App 尚未接线、可能需授权——风险项）；MVP 兜底用 `cast camera`（scrcpy 取 VST 物理相机帧）到主机做 OpenCV 颜色/轮廓/ArUco 识别；v2 用 SpatialML/LiteRT 跑 YOLO/MobileNet 线缆/端口检测（`examples/spatialml-litert` 管线）。
- **空间**：dToF/spatial mesh 给端口 3D 位姿；Spatial Anchor 钉箭头；Spatial Compose 叠加诊断卡。
- **遥测**：`internal/system` 扩展 `cable` 子命令封装 adb dumpsys/thermal/cpufreq 解析与功率计算；复用 `system doctor` 框架；采样与视觉帧时间对齐。
- **知识库**：`cable-kb.yaml` 从 `docs/PITFALLS_AND_HARDWARE_BUGS.md` 与 `docs/PLAYSTATION_AND_BEYOND_VISION.md` 结构化（症状/规则/建议/证据）。
- **报告/MCP**：Go 生成 Markdown/JSON 与诊断卡图；support-bundle 脱敏打包；`cable_scan|diagnose|verify|report` 工具。

**MVP 范围（1–3 天）**

- Day 1：ADB 遥测采集器（battery/usb/thermal/cpufreq 轮询 + 功率 + 电量曲线）+ `spacepro cable diagnose` 规则引擎（编码 6–8 条真机坑），CLI 出诊断卡。
- Day 2：VST 帧 + OpenCV 启发式/ArUco 识别坞/线/端口 + Spatial Compose AR 箭头锚定（先用透视面板叠加，不强依赖原生相机扩展）。
- Day 3：前后 A/B 遥测对比 + 报告导出 + support-bundle 联动 + 「15 W 供不动 22 W」演示片。

**惊艳点**：人人都被充电器线材坑过；AR 把诊断箭头钉在真实端口并读出功率错配真相，数码区实测视频的「原来如此」密度极高；知识库直接来自真机踩坑，演示直观且契合相机 + dToF 能力，具备工具类商店潜力。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| `XR_PICO_camera_image`/RelaxMR 接线与授权未验证 | MVP 用 scrcpy VST 帧 + 主机识别 + 空间面板叠加；原生相机通路后置并先做授权探针 |
| YOLO 线缆识别 3 天内不现实 | 颜色/几何/ArUco 启发式足以高质量演示；模型 v2 |
| 无线桥断时 ADB 遥测不可用 | 复用 `wireless up` 桥与 USB 兜底；只读命令安全 |
| 识别精度/角度依赖 | 结论以遥测 + 知识库为主、视觉箭头为引导；不确定时提示对准端口 |
| 使用偏偶发 | 作为 doctor/support-bundle 的 AR 插件与传播单品，不做常驻 |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/cable`、`spacepro cable`、`spacepro_cable_*`、`cable-kb.yaml`、扩展 `system doctor`/`support-bundle`）；视觉管线参考 `examples/spatialml-litert` 与 `internal/gaming`；新仓 **`cablewizard-xr`** 可选。

---

## 3. 其余候选一览表（15 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| Thermal Reactor 热核驾驶舱：锚在计算盒上的热预算闭环 | 23.5 | 低头看见腰盒 120+ 热区、频率和帧时间凝成全息反应堆；它在撞温度墙前自动切刷新率、注视点渲染和分辨率，收缩模型并把重推理迁到 Mac，守住 90Hz，还产出可分享、可回滚的调校卡。 |
| PicoMind/BootGhost：住在头显里、能给自己做手术的离线 Agent Runtime | 23.3 | 它像 sshd 一样开机自启、崩溃自愈，握着 64 个 MCP 工具、294 个系统函数和 ADB 回环；你说“后台老被杀，自己修”，它诊断 Phantom Killer、执行 phantom-fix、重启 sshd，再把结果卡递到眼前。 |
| RoomMemory 房间记忆体：常驻 NPU 的离线空间物体数据库 | 23.2 | 12 颗相机、IMX611 dToF 和 Hexagon NPU 持续识别并锚定房间物体，建成所有空间 App 与 Agent 可查的 SQLite+向量记忆；问“我把固态盒放哪了”，它让你转头看发光锚点并显示最后见到时间，重启不丢、不上云。 |
| Gaze Cue 视线场记：戴在头上的电影眼动仪 | 23.1 | 用 PICO 四路红外眼动相机高频记录看片时的注视射线，对齐影片时间码和银幕 UV，生成镜头级热力图、scanpath 与“导演意图 vs 观众注意”偏差；回放时把视线热层叠在空间银幕上。 |
| SpaceKVM 万屏总线：Mac 三屏、DP 主机、头显 Linux 与 Android 的统一工位 | 22.5 | 眼神扫到哪台机器，手就控制哪台：PICO 互联三块 Mac 屏、Dock DP/HDMI 输入的主机、腰带盒里的 Linux 桌面和任意 Android App 焊在同一房间，一套眼手输入和剪贴板贯穿所有源。 |
| Pico Cartridge/Clone：可分享、可快照、可批量克隆的整机状态卡 | 22.5 | 把 APK、权限、settings、HOME、锚点布局、剧本、分流 profile、服务版本和模型清单打成签名状态卡；朋友捏一下复刻同一环境，黄金机一条命令克隆给父母机和整间教室，漂移可检测、一键修复。 |
| EyeOperator 眼神操作员：端侧离线 VLM 驱动的全局 RPA Agent | 22.3 | 一个住在 NPU 里的头戴 Computer Use：小 VLM 看屏、眼动指元素、Accessibility/Shizuku 动手，能操作任何没有语义节点的系统设置和老 2D App；断网也能逐个完成“关闭所有后台权限”，截图不出计算盒。 |
| GazeGate 瞳闸：视线加捏合的零信任系统动作闸门 | 22.1 | Mac 上的 Agent、自动化脚本或本机 Runtime 每要装 APK、改 VPN、写设置、重启设备，都在空间里举起全息传票；你注视约 400ms 并捏合才放行，移开或未佩戴即拒绝，所有批准写入只追加审计。 |
| HostD/PicoRack 不死服务舱：锁机 PICO 的免 root PID 1 与服务星座 | 22.1 | 一个极小侧载管家把 Go supervisor 打包成原生库，开机约 60 秒按依赖点亮 sshd、tailcat、MCP、FlClash、离线模型和伴生服务；崩溃自愈、端口体检、日志轮转，当众 reboot 后 Mac 上的 Agent 自动重连。 |
| Spatial Blackbox 空间黑匣子：永远在录的多轨 XR 飞行记录仪 | 21.7 | 环形缓存最近 30–60 分钟的 MR 画面、眼动、手位、头姿、深度锚点、命令和热状态；一句“保存刚才”或自动高光就导出带预卷的多轨母带，事后能在房间里逐秒回放并自动剪成切片。 |
| ReelAgent 离线拉片导演：住在计算盒里的端侧影视 Agent | 21.7 | 丢进一部电影，它自动切镜头、抽帧、识别景别、运镜、主色、字幕和台词，生成环绕房间的 3D 镜头时间线；沿镜头墙走读、凝视重播，还能译字幕、提亮暗场和做修复，片源不出家门并可被 Mac Agent 编排。 |
| Neural Bus 神经总线：全头显共享的离线 NPU 模型分时服务 | 21.4 | 字幕、ASR、翻译、视觉检测、VLM、embedding 和 Agent 工具调用不再各载一份模型；一个 localhost OpenAI/MCP 总线统一调度 NPU/GPU/CPU，权重只存一份、按热和内存排队，插上电还变成全屋局域网 AI 端点。 |
| Pose Puppet 提线头显：手机驾驶你的视角，幽灵重演你的机位 | 20.5 | 借固件 pvrtracking_inject 调试通道或自有 OpenXR 回放，把 75–450Hz 头、手柄和 26 关节轨迹交给局域网手机遥控；朋友能导演佩戴者视线，昨天的轨迹能变成透明幽灵自动重演，宣传片和 QA 获得可复现摄影机。 |
| RoomOS 房间即启动器：一条 set-home-activity 换掉 PICO 桌面 | 20.3 | 把 App、系统开关、MCP 工具、服务卡片和场景布局钉在真实房间坐标；眼动高亮、捏合启动、离线语音呼出命令面板，重启后锚点和三屏工位原位复原，且一条命令可切回官方桌面。 |
| BeltBox × BandMate：腰上的离线 Linux 录音棚与 AI 乐手 | 19.3 | USB-C 直插声卡、调音台和 MIDI 键盘，390g 计算盒变成开机自启的 ARM 无头音频服务器；Demucs 分轨、和弦/BPM 检测、音频转 MIDI、伴奏生成全部离线，并以 MCP 被 Mac 上的 Claude 和 Persona 调用。 |

> 备注：REST 中 **HostD/PicoRack（22.1）** 是 Top 5 BeltRack 的服务星座化与「免 root PID 1」管家，应优先作为 c10/c6/c7 的共同保活层；**GazeGate（22.1）** 是 Top 2 咒语审批、Top 6 高危动作与 Top 1 开播确认的统一空间授权闸；**Thermal Reactor（23.5）** 为 Top 1/Top 5/Top 8 提供热预算闭环与调校卡；**Neural Bus（21.4）** 是 Spellbook/SoundSight/GameSage 的模型分时底座，避免各 App 各载一份权重；**PicoMind/BootGhost（23.3）** 与 kit 的 Agent Onboarding Playbook 同源，是「头显自我手术」叙事的总装；**RoomOS（20.3）** 是 PicoFlow 空间布局的启动器出口；**Pico Cartridge/Clone（22.5）** 与 BeltRack 快照共用状态卡格式；**Spatial Blackbox（21.7）** 为所有作品提供「保存刚才」的演示素材与事故复盘；**SpaceKVM（22.5）** 是 Director Deck 源注册表的输入统一层；**EyeOperator（22.3）** 是 PicoFlow 示范录制与无节点 App 操作的视觉兜底；**RoomMemory（23.2）** 为 SoundSight/GameSage/RF Cartographer 提供空间物体记忆；**Gaze Cue（23.1）**、**ReelAgent（21.7）**、**Pose Puppet（20.5）**、**BeltBox × BandMate（19.3）** 分别是眼动研究、影视 Agent、轨迹回放与音频服务器的垂直扩展。

---

## 4. 组合与落地路线建议（赛期视角，2026-12-04 → 12-19）

1. **第 0 步（半天，安全与契约地基）**：所有新命令遵循 JSON 信封、`[R]/[W]/[W!]` 分级、redaction、`--dry-run/--confirm` 与退出码 0–6；先落最小 **GazeGate 审批卡 + JSONL 审计**（gaze dwell 400 ms + pinch、超时拒绝），让 c7/c6/c3 的高危动作共用；公开内容过 `scripts/zero-leak-audit.sh`，文档不含序列号/IP/主机名/凭据。
2. **底座先行（Day 1–2）**：**c10 BeltRack** 出可信切片——现场侧载 Termux + proot Ubuntu、真 sshd、ttyd 空间终端、机架状态面板、phantom-fix + Termux:Boot 一次 reboot 自愈；它是 c15 地牢、c6 Linux 动作、c7 施法目标的共同宿主。
3. **网络面（Day 2–4）**：**c1 Packet Rivers** 先交 `net rivers --json` + 零泄漏审计报告（数据面现成、风险最低、传播最强），再做 WebSpatial 河流只读与 gaze 读数，最后加 pinch 切 Clash 策略组；规则集直接采用 `PICO_DOMAINS_DIRECT.md`。
4. **自动化中枢（Day 3–5）**：**c6 PicoFlow** YAML DAG + 3 条真机规则（佩戴保活、SSID 切 profile、热阈值降档）+ Spatial Compose 面板；它把 NetSight/GazeDrop/HA/spacepro/BeltRack 串成房间机关，是生态杠杆。
5. **传播王牌（可并行，Day 1–3 切片）**：**c3 Spatial Director Deck** MVP 走「`:13342` FLV + Mac OBS WebSocket + Spatial Compose 导播墙 + HoloVoice 字幕」，3 天内录出钩子片；端侧硬编推流不进 MVP。
6. **无障碍高点（Day 4–6）**：**c22 SoundSight** 交 YAMNet/DS-CNN 12 类 + 粗锚点 + 手柄触觉 + HoloVoice 同屏；听障叙事片作为获奖主线之一。
7. **四个垂直切片（各 1–2 天，按现场硬件在场情况排）**：**c24 RF Cartographer**（Wi-Fi 热雾，纯软件确定性高）、**c16 CableWizard**（ADB 遥测 + 知识库 + VST 箭头，依赖坞站/线材在场）、**c19 GameSage**（MS2130 UVC + OCR/模板 + 锚定卡，依赖主机/采集棒）、**c15 Rootless Dungeon**（与 c10 共用环境，2–3 关切片）。
8. **语音入口与模型纪律**：**c7 Spellbook** 复用 HoloVoice ASR 与 offline-llm-pack，规则咒语先行、3B 意图可选；全领域统一资源分层——

| 层级 | 承担工作 | 资源/成本 |
| :--- | :--- | :--- |
| L0 规则/契约 | 状态判定、DAG 断言、退出码、审计、Clash/ADB 轮询、热阈值 | 零模型、低 CPU |
| L1 端侧常驻小模型 | ten-vad/silero KWS、YAMNet/DS-CNN 声音事件、OCR/模板、LiteRT 检测 | NPU/CPU 小核，<数百 MB，离线 |
| L2 端侧按需 3B | Qwen2.5-3B Q4 意图/RAG/复杂咒语，llama.cpp Vulkan `-t 4`，空闲卸载 | ~2.3–2.8 GB，受 MemAvailable 4.25 GB 红线与热闸门保护 |
| L3 Mac tunnel | 7B+ VLM/长上下文/重 RAG、Ollama/MLX、OBS 编码推流 | 局域网/隧道，不占头显内存 |

9. **统一叙事与开源卫生**：赛期视频统一主线「腰盒里的 Linux 服务器（c10）→ 念咒语施法（c7）→ 眼神改道流量河（c1）→ 导播车切镜开播（c3）」，SoundSight 作为情感支线、Rootless Dungeon 作为刷屏梗；每个新命令配 `spacepro schema`/MCP 工具、README 示例与至少一个测试；所有作品侧载分发并在仓库公开脚本与模型校验和，避免商店与合规风险。

---

## 5. 主要公开依据（仓库、API 与协议）

- `Boulea7/pico-space-pro-kit`：`README.md`、`skills/spacepro/SKILL.md`（CLI/MCP 契约、退出码、安全铁律）、`internal/cli`（信封/退出码/redaction/TTY 确认）、`internal/schema`（Cobra→MCP 反射，实测 `mcp tools --allow-write` 64 项、只读默认 36）、`internal/mcp`、`internal/adb`、`internal/wireless`（四层桥、tailcat 共存）、`internal/offline`（sideload/16 KB 对齐/probe）、`internal/cast`（FLV `:3342`/`13342`、obs-doctor、scrcpy `--no-audio`）、`internal/xr`（interact/capture-shot/capture-video/soak-test/a11y-audit/perfetto/dock-status）、`internal/gaming`（UVC/HID/MS2130/controller-check）、`internal/captions`、`internal/netdeck`（NetSight `:9477`）、`internal/gazedrop`、`internal/system`（doctor、phantom-fix、audio-doctor）、`tools/spatial-lint`（30 条规则）、`examples/controller-tracker-harness`（Eye/Hand 26 关节/HMD/Controller/Body Provider 与 `SpatialHapticBridge`）、`examples/spatialml-litert`（SpatialML securemr/readback + LiteRT/QNN）、`examples/webspatial-react`、`scripts/bootstrap-tailcat.sh`、`scripts/bootstrap-wireless-kit.sh`、`scripts/install-flclash-apk.sh`、`scripts/offline-llm-pack.sh`、`scripts/spacepro-stay-awake.sh`（`mProximityPositive`）、`scripts/spacepro-audio-doctor.sh`、`scripts/zero-leak-audit.sh`（仓库泄密扫描）、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（B3110/swan、OS 6.3、Android 16、Linux 6.12.58、AVF/Gunyah 边界、无 `/dev/kvm`、Microdroid 看门狗重启）、`docs/SM8850P_OFFLINE_BENCHMARKS.md`（CPU 拓扑/频率、MemTotal 15.0 GB、MemAvailable ~4.25 GB、Vulkan 1.4/OpenCL、模型 SHA-256 账本）、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`（sherpa/ORT 2.0.3 SIGILL 修复、Qwen2.5-3B 内存档、llama.cpp 后端与 FastRPC 隔离）、`docs/PITFALLS_AND_HARDWARE_BUGS.md`（Phantom Killer 与 phantom-fix、DecorView=INVISIBLE 0FPS、UsbFfs 覆写、麦克风劫持、供电/坞站坑）、`docs/WIRELESS_AND_NETWORKING.md`（`:3342` FLV 定型、tailcat 与 FlClash 共存、HOME 注入）、`docs/handoff/PICO_DOMAINS_DIRECT.md`（picoxr/picovr/dlpicoxr 与私网直连规则）、`docs/APP_FUNCTIONS_CATALOG.md`（14 包 294 项）、`docs/PLAYSTATION_AND_BEYOND_VISION.md`（DP/HDMI-IN、MS2130 UVC、HDCP/PD/翻转）、`docs/CONTESTS_AND_AWARDS.md`（赛期 12-04→12-18、截止 12-19 09:00 UTC+8、30 分钟无崩溃、多窗口、开源加分）。
- `Boulea7/holovoice-xr`（`:9488`，sherpa-onnx 离线双语字幕/说话人锚定/麦克风守护）、`Boulea7/netsight-mr`（`:9477`，mDNS `_netsight._tcp`、netdeck-bridge、锚点/设备图层/着色器/actions）、`Boulea7/gazedrop-xr`（`:9499`，mDNS `_gazedrop._tcp`、X25519 配对、`gazedrop://beam`）。
- PICO 官方公开资料：PICO Space Pro / PICO OS 6 / Android 16；PICO Spatial SDK / Spatial Compose（`EyeTrackingProvider`、`HandTrackingProvider` 26 关节、`HMDTrackingProvider`、tracking/anchor/scene/mesh）；OpenXR 扩展 `XR_EXT_eye_gaze_interaction`、`XR_PICO_eye_tracking`、`XR_PICO_camera_image`/RelaxMR、`XR_META_environment_depth`、`XR_PICO_spatial_mesh`/平面、`XR_EXT_spatial_anchor`；SpatialML（`com.pico.spatial.ml:securemr`/readback）与 LiteRT/QNN（Hexagon FastRPC）；PICO Connect 三虚拟屏；官方拓展坞 DP/HDMI/全功能 USB-C 输入；`@picoxr/pico-cli`。
- 公开协议与开源组件：Android Debug Bridge（无线配对、`adb forward/reverse/connect`、`cmd wifi list-scan-results`、`dumpsys`、`settings/device_config`、`pm/appops`、`uiautomator dump`、`getevent`、`logcat`）、Termux + proot-distro、Termux:Boot/runit/supervisord、Tailscale tailcat（用户态 WireGuard）、FlClash/mihomo Clash API、OpenSSH `ssh -R`、MCP（stdio/HTTP/SSE）、sherpa-onnx/ONNX Runtime、ten-vad/silero、YAMNet/DS-CNN、LiteRT/TensorFlow Lite、llama.cpp（Vulkan/OpenCL/FastRPC、OpenAI 兼容 server）、Qwen2.5、Piper/Kokoro TTS、FFmpeg（FLV/V4L2/编码/字幕）、MediaCodec、RTMP/SRT/WebRTC/WHIP、OBS WebSocket、scrcpy、MS2130 UVC、ONVIF、Home Assistant/Matter、mDNS/DNS-SD、WebSpatial/React Three.js/WebXR、Spatial Compose、Kenney CC0 素材。

---

## 6. Top 10 速览清单（标题｜总分｜挂靠项目｜MVP 一句话）

1. **Spatial Director Deck 空间导播车：眼神切镜的多源 MR 直播台｜25.5｜`pico-space-pro-kit`（新增 `internal/director` + `spacepro director`/`spacepro_director_*` + `examples/spatial-director`；挂 `holovoice-xr`/`netsight-mr`/`gazedrop-xr`；可选新仓 `spatial-director-deck`）｜Day1 打通 `:13342` 4K FLV→Mac OBS（WS 切镜 + obs-doctor）与源状态页，Day2 交 Spatial Compose 导播墙（凝视预监+pinch 切 Program+电平角标+HoloVoice 字幕），Day3 加弹幕/视线 overlay 并录钩子片；端侧硬编推流留 v2。**
2. **Spellbook 咒语书：飞行模式也能施法的离线语音系统 Runtime｜25.5｜`pico-space-pro-kit`（`internal/spellbook` + `spacepro spell`/`spacepro_spell_*`；设备卡牌 APK 可新仓 `spellbook-xr`；复用 `holovoice-xr`）｜规则咒语 YAML + sherpa ASR 映射 5 条 spacepro 写工具，Spatial Compose 卡牌 UI + 凝视审批 + 审计，二维码卡牌分享；Qwen3B 歧义路由按需加载。**
3. **Packet Rivers 流量长河：可手势改道的空间分流与零泄漏审计｜25.2｜`pico-space-pro-kit`（`internal/netriver` + `spacepro net rivers/audit/reroute`；图层挂 `netsight-mr`；可选新仓 `packet-rivers`）｜CLI 轮询 Clash `/connections`+`/proc` 归属+netstats 出流 JSON 与零泄漏报告，WebSpatial 粒子河只读 + gaze 读数，pinch 切策略组 + fail-closed 熔断 + 红色泄漏敌舰关卡。**
4. **SoundSight 声形雷达：把世界的声音钉在真实声源上的触觉总线｜25.0｜新仓 `soundsight-xr`，音频/字幕复用 `holovoice-xr` 与 kit `internal/captions`，联动 `netsight-mr`/PicoFlow｜YAMNet/DS-CNN 12 类离线事件 + 粗方位（声道差+头姿）Spatial Anchor glyph + 手柄波形触觉 + NotificationListener，30 秒黑匣子与 HoloVoice 同屏，一个 HA/ONVIF 高危联动。**
5. **BeltRack/PicoBox 腰上机房：Termux+proot 的 7×24 ARM Linux 服务器｜24.9｜`pico-space-pro-kit`（`internal/belt` + `spacepro belt` + `scripts/belt-*` + `docs/BELTRACK_LINUX_RACK.md`；可选新仓 `beltrack`）｜现场装 Termux+proot Ubuntu 跑真 sshd，ttyd 空间终端 + 机架状态面板，phantom-fix+Termux:Boot+runit+wake-lock 验证 reboot 自愈，proot 内跑通一个 Agent/MCP 任务并出快照脚本。**
6. **PicoFlow 空间机关工坊：凝视、走位和手势驱动的系统自动化｜24.7｜`pico-space-pro-kit`（`internal/picoflow` + `spacepro flow`/`spacepro_flow_*` + `examples/picoflow`）｜YAML DAG 引擎 + 10 动作适配器 + dry-run/断言/回滚/审计，设备端触发器（佩戴/SSID/热/webhook/gaze 锚点）+ Spatial Compose 规则面板，示范录制最小版与 3 条真机房间规则。**
7. **Spatial RF Cartographer 信号显形：全屋 Wi-Fi/蓝牙体积热图测绘仪｜24.7｜`pico-space-pro-kit`（`internal/rf` + `spacepro rf scan/survey/diff/export`；图层合并 `netsight-mr`）｜封装 `cmd wifi list-scan-results` + 10 Hz RSSI 采样带 6DoF 时间戳，主机体素化，WebSpatial additive 体积热雾 + gaze 读数卡，A/B 差分报告与串流丢帧关联 + MCP。**
8. **GameSage 离线军师：NPU 看懂三主机画面的端侧 AI 游戏陪玩｜24.6｜`pico-space-pro-kit`（`internal/gamesage` + `spacepro sage`/`spacepro_sage_*`，复用 `internal/gaming` / `cast` / `spatialml-litert`；可选新仓 `gamesage-xr`）｜MS2130 UVC 抓帧 + OCR/模板识别血条/死亡（单游戏做深），Spatial 巨幕血条旁锚定 BM25+3B 策略卡与离线 TTS，死亡卡关时间线 + `sage.observe/advise` MCP。**
9. **Rootless Dungeon 无根地牢：通关条件是真实 Linux 系统状态｜24.1｜新仓 `rootless-dungeon`（游戏 APK），判定/脚本并入 `pico-space-pro-kit`（`internal/dungeon` + `spacepro dungeon` + `scripts/dungeon/`），环境挂 BeltRack｜3 关垂直切片：真实 sshd 免密 → nginx/curl 200 → runit/Termux:Boot 杀进程自愈；真实 PTY 终端 + Kenney 地牢地图 + 只读系统状态判定 + 通关导出 setup 脚本与战绩二维码。**
10. **CableWizard 接线巫师：看得见线缆也读得到内核的 AR 装机医生｜23.6｜`pico-space-pro-kit`（`internal/cable` + `spacepro cable`/`spacepro_cable_*` + `cable-kb.yaml`，扩展 doctor/support-bundle；可选新仓 `cablewizard-xr`）｜ADB 只读 battery/usb/thermal/cpufreq 遥测 + 6–8 条真机供电/坞站坑规则出诊断卡，scrcpy VST 帧 + OpenCV/ArUco 识别端口并在 Spatial Compose 钉锚定箭头，前后遥测 A/B 对比与报告导出。**
