# PICO Space Pro 社区实战全景、长留存工作流与开源生态指南 (Community Playbook & Ecosystem)

> **综合调研来源**：海外社区 **Reddit**（`r/VisionPro`、`r/PicoXR`、`r/homeassistant`、`r/selfhosted`）、**Hacker News**、**GitHub** 开源生态，以及中文技术/创作者社区（**极客湾 `BV1KJkvzvEfP` 07:20–07:59 深度拆解**、**InfoQ**、**映维网 Nweon**、**少数派 sspai**、**V2EX**、**掘金 Juejin**）。  
> **核心主旨**：剔除「戴五分钟就吃灰」的噱头 Demo，聚焦在真实日常开发、办公、影音、电子维修、智能家居与机器人遥操作中**真正高频留存、且真正超越 Apple Vision Pro 边界**的 PICO Space Pro 旗舰工作流与开源生态。

---

## 一、从 `r/VisionPro`、`r/PicoXR` 与 HN / V2EX 提炼的「真正留存」法则

两年多空间计算真实用户反馈（`r/VisionPro`、`r/PicoXR`、Hacker News、V2EX、少数派）高度收敛出 **3 个决定头显会不会吃灰的胜负手**：

1. **佩戴重量决定一切（264 g 分体式 vs 600+ g 压脸机）**：
   - `r/VisionPro` 最高赞的弃用原因并非画质，而是前部 600–650 g 压迫颧骨与颈椎导致单次佩戴难超 45 分钟。
   - **PICO Space Pro** 采用镁铝合金 + 碳纤维 + 凯夫拉 **264 g 头显本体** + **390 g 外置计算盒**（4.2 mm 100 Gbps 聚合光纤相连，延迟 `<10 µs`），配合 **40 PPD（中心 >45 PPD）Micro-OLED** 与 **Apple Watch + 1Password 免摘机解锁**（见 [`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md)），让连续 **3–6 小时沉浸编程/阅读/写作**真正成为现实。
2. **多屏自由 + 无围墙生态**：
   - 开发者真正天天用的不是花哨的 3D 玩具，而是：**多块无边框高清代码/终端屏** + **免签名自由侧载工具** + **标准 USB-C 外设直插** + **稳定无线控制面**。
3. **端侧开放感知（VST + 眼动 + 深度 + NPU）**：
   - Vision Pro 将主摄帧、原始眼动坐标与 LiDAR 深度严格锁死在企业授权墙后；PICO Space Pro 在标准用户授权下开放 `170` 项 OpenXR 扩展、ETAF 压电变焦、dToF 深度与 `SpatialML`（`SecureMR` / `RelaxMR`），催生了普通开发者能真正写出来并日常使用的 MR 超级工具。

---

## 二、超越 Vision Pro 的九大高粘性实战工作流

### 1. 端侧 Linux / Termux + `moshVR + tmux`（不掉线的空间终端站）
- **社区痛点（HN / V2EX）**：普通 SSH 连接在头显摘下休眠、Wi-Fi 漫游切节点时频繁 `Broken pipe`，极其打断心流。
- **Space Pro 黄金组合**：
  - **网络底座**：免 Root `/data/local/tmp` 静态 **`spacepro-sshd`**（支持 `ssh -R` 反向隧道）+ 用户态 WireGuard **`tailcat`**（与 FlClash TUN 并存）；
  - **端侧容器**：侧载 **Termux + `proot-distro`** 运行本地 Python / Node / Go / `llama.cpp`，配合 `spacepro system phantom-fix --confirm` 解除 Android 16 幽灵进程 32 上限；
  - **抗断连终端**：采用 **`moshVR`（`neyham/moshvr`）或 Termux `mosh` + `tmux`**——基于 UDP 状态同步，摘下头显休眠半小时再戴上，光标和分屏毫秒级无缝续接！
  - **客观边界提示**：虽然硬件自带 Qualcomm Gunyah AVF，但量产锁机固件禁用了 `VmTerminalApp`，且经 Shell 强拉 `--protected` Microdroid 会触发看门狗重启（详见 [`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)），因此 `/data/local/tmp` 静态二进制 + Termux 才是当前零翻车正道。

### 2. USB-C 全功能 Host：YubiKey 硬件密钥、DAC 声卡、MIDI 与零税外设
- **痛点对比**：Apple Vision Pro 机身无开放数据口，即便额外花 $299 买 Developer Strap 仍对通用 USB-C 外设、存储和 UVC 音频设限。
- **Space Pro 实机开放**：计算盒直接暴露全功能 USB-C Host，实机内核确认支持：
  - **YubiKey / FIDO2 硬件安全密钥**：直插完成 WebAuthn / SSH / 密码库硬件触碰认证；
  - **外接 USB-C UVC 采集卡（MS2130）与片场电影机监看（影视飓风 `BV1Sv1CzTEX6` 盛赞）**：零延迟直连 PS5 / Switch / 笔记本，更可直接接入专业电影机/微单 HDMI 输出，把 40 PPD Micro-OLED 变成随身遮光 4K 导演监视器；搭配官方 DisplayPort 直连 PCVR（无压缩低延迟《DCS》《战争雷霆》）更是硬核模拟器玩家神器；
  - **脱离 PC 原生跑 Steam 游戏（`GameNative` + ARM 端侧转译，潮玩VR 实测）**：依托 3nm 高通 `SM8850P`（第三代 8 核 Oryon + Adreno 840）与 16 GB LPDDR5X，社区玩家已实测通过 `GameNative` 等免 Root Android Steam 容器在头显本地直接运行轻量 PC/Steam 独立与 3A 游戏，彻底摆脱主机的束缚；
  - **外置 `RTL9210B` exFAT NVMe 固态硬盘**（`CONFIG_EXFAT_FS=y`）、**ASIX `AX88179` 千兆以太网卡**（`CONFIG_USB_NET_AX88179_178A=m`）；
  - **PlayStation DualSense / Xbox / Switch Pro 手柄**、**Wacom 数位板**、**USB-MIDI 键盘**与 **USB DAC**。

### 3. 桌面多屏与游戏串流终极形态：`Apollo + Artemis + BetterDisplay` 与 `moonlight-android-xr` 实时 3D 立体化
- **Windows PC 极客标配（`r/PicoXR` / `r/selfhosted`）**：
  - 宿主运行 **`ClassicOldSong/Apollo`**（基于 Sunshine 内置 **SudoVDA** 虚拟显示器，连上头显自动创建任意自定义超宽/高刷虚拟屏，断开自动销毁，物理显示器可完全熄屏）；
  - 头显侧载 **`Artemis`**（`ClassicOldSong/moonlight-android` 客户端，低延迟解码 + 原生手柄映射）；一键安装：`spacepro gaming install artemis`。
- **macOS 多虚拟屏标配**：
  - 搭配 **BetterDisplay** 创建 HiDPI 虚拟显示器 + **PICO Connect** 多屏模式（`pico_connect.add_screen`），直接突破 Apple Vision Pro 单虚拟屏限制！
  - 叠加 `spacepro mac audio-guard` 防止重连时 `ps_server` 静音桌面 USB 麦，以及路由器锁定 5 GHz 非 DFS 信道 `149` 消除 macOS AWDL 60 秒微卡顿（见 [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)）。
- **把任意 2D 电脑游戏实时变 3D 立体（`moonlight-android-xr`）**：
  - 开源项目 **`Gilleece/moonlight-android-xr`** 是面向独立 XR 头显的原生 OpenXR Moonlight 分支，可在头显端对串流进来的传统 2D 游戏/影视画面执行**实时 2D-to-3D 立体景深转换**，直接通过 `spacepro gaming install moonlight-xr` 即可一键侧载体验！

### 4. 极客湾 `BV1KJkvzvEfP`（07:20–07:59）赛博朋克/看门狗 MR 实战拆解 -> `HomePanel MR` 与 `NetSight MR`
- **极客湾 `BV1KJkvzvEfP` 07:20–07:59 亮点复盘**：
  - 在 2026-12-02 首发上手视频的 `07:20–07:59` 片段中，极客湾演示了用 AI Coding Agent（`Antigravity` + 终端 CLI）在 PICO OS 6 Spatial Engine 上现场 Vibe Coding 出的「**赛博朋克 2077 / 看门狗 / 贾维斯视角**」MR 应用：戴着头显环顾房间，直接在真实物理设备与外部实时监控摄像头（CCTV）画面旁叠加动态数据连线、状态卡片与实时交互控件。
  - 这瞬间引爆了中文开发社区（掘金 / InfoQ / V2EX）与海外 `r/homeassistant` / `r/selfhosted`（类似 Quest 端 `HomePanel MR` 结合 Home Assistant / Frigate / go2rtc 的空间家居面板）的共同想象。
- **开源旗舰落地：[`Boulea7/netsight-mr`](https://github.com/Boulea7/netsight-mr)**：
  - 将极客湾视频里的概念推进为**零假数据、全协议真实可用的多协议黑客视野空间台**：
    - **真实局域网零配置发现**：双向 mDNS（`_home-assistant._tcp`、`_matter._tcp`、`_miio._udp`、`_airplay._tcp`、`_googlecast._tcp`、`_rtsp._tcp`、`_ssh._tcp`、`_adb-tls-connect._tcp`、`_hap._tcp`）+ SSDP/UPnP + ONVIF WS-Discovery + BSD ARP / 离线 OUI 厂商识别；
    - **全协议真实控制适配器**：Home Assistant（REST/WS + WebRTC 相机）、Matter（`python-matter-server` / `matter.js` `:5580`）、米家本地 `miIO`（UDP `54321` AES-128-CBC）、LG webOS / Samsung Tizen / Chromecast / AirPlay、macOS / DDC-CI 外接显示器、SSH / ADB / Wake-on-LAN；
    - **真实低延迟视频流与安全门禁**：真实 RTSP / ONVIF / WHEP / 桌面采集流直投空间窗口，并对电源、门锁等物理/破坏性操作强制实施 `1.5s` 长按确认门禁。配合 `spacepro netdeck {run,status,discover,tunnel}` 一键托管。

### 5. 面对面实时 3D 说话人锚定双语字幕：`HoloVoice XR`
- **真实刚需**：跨国技术会议、海外出差、嘈杂展厅或无障碍听力辅助场景中，传统「粘在视野底部」的平面字幕无法区分是谁在说话、且挡视线。
- **开源旗舰落地：[`Boulea7/holovoice-xr`](https://github.com/Boulea7/holovoice-xr)**：
  - **「看到谁过来跟我说话，就在他下方直接浮现双语字幕」**：
    - Full Space 下结合 PICO `SpatialML` / `SecureMR` 人脸追踪、`StagePoseHistory` 曝光时刻位姿对齐与嘴部 `jawOpen` 能量 ↔ VAD 语音相关性锁定 `SpeakerID <-> FaceTrackID`；
    - 字幕锚定在**基于颅骨位姿推导的胸上位置**（绝不挂在下巴特征点 152 上，说话张嘴绝不上下狂跳！）+ **One-Euro 滤波器 + 2 cm 死区**防抖；
    - Shared Space 或关闭相机时无缝提供 **Gaze-Pin `WorldAnchor`（看谁捏一下即锁定）**、**10/12/2 点环形座位图** 与 **底部边缘懒跟随 + 视野外方向箭头**；
    - **四级弹性算力路由**：Tier 1 `100% 端侧纯离线`（`sherpa-onnx v2.0.3` + `ten-vad` + `x-asr-480ms` + `SenseVoiceSmall` + `3dspeaker CAM++` + `HY-MT1.5-1.8B`） / Tier 2 `Mac 局域网算力 (:9488)` / Tier 3 `手机伴侣麦` / Tier 4 `云端实时（OpenAI Realtime / 豆包 SAUC v3 / Deepgram）`。

### 6. 三体人「眼神互传」与 AI Agent 上下文意念接力：`GazeDrop XR`
- **核心理念**：「**不戴 PICO Space Pro 的是面壁者，戴上 Space Pro 的是三体人**」——在办公室或黑客松现场，传统跨机传文件/给同事移交一个 Claude Code / Codex / Antigravity 调试上下文需要建群、复制粘贴、打包脱敏、发链接，繁琐无比。
- **开源旗舰落地：[`Boulea7/gazedrop-xr`](https://github.com/Boulea7/gazedrop-xr)**（`dev.gazedrop.xr` + Go `gazedropd :9499` + `gazedrop mcp`）：
  - **Kiroshi / 智子局域网雷达**：通过 `_gazedrop._tcp` 自动发现同网段同事的 Space Pro / Mac / Linux 节点及其正在运行的活跃 Agent 徽章（仅广播仓库名与分支，绝不泄露源码或密钥）；
  - **对视锁定 + 4 符号赛博印记（Cyber-Sigil）**：注视对方 1.0 秒触发 Kiroshi 锁定环，双方交换临时 **X25519 ECDH** 公钥，在彼此视野同时亮出完全一致的 **4 符号验证印记**（如 `◈ ⬡ △ ⌘`），肉眼防中间人；
  - **捏合投送文件与 `.agctx.json` 上下文胶囊**：支持高速流式局域网传文件/截图（SHA-256 校验），更能用 `gazedrop pack` 自动提取当前仓库的脱敏 `git_diff_stat`、关键文件与 `prompt_intent`，一键「意念」投送给对方；
  - **+40dp Z 悬浮全息同意门禁（Consent Gate）**：接收方头显前方浮出醒目的全息审批卡，必须**显式点击 `[保存]` / `[派发给我的 Agent]` / `[拒绝]`** 才会落盘或移交本地 Claude Code / Codex / Antigravity / Persona / Buffin，安全零越权！支持通过 `spacepro gazedrop {run,status,peers,send,tunnel}` 与内置 MCP 驱动。

### 7. 具身智能与机器人遥操作：`XRoboToolkit` × `NVIDIA GR00T` × `LeRobot`
- **为什么 PICO 成为开源机器人遥操作事实标准（GitHub / InfoQ / Nweon）**：
  - 相比封闭的 Vision Pro，PICO 开放低延迟 6DoF 头手/全身姿态流与高性价比双 6DoF 手柄 + 体感追踪器（Motion Tracker），已被全球具身智能实验室广泛采纳。
- **三大主流开源栈**：
  - **`XR-Robotics/XRoboToolkit`**：PICO 官方参与维护的跨平台遥操作套件（含 `XRoboToolkit-Unity-Client`、`XRoboToolkit-Teleop-ROS` ROS2 桥接、`XRoboToolkit-PC-Service-Pybind` 与 Python 采集样例），支持以头显 + 双手柄 / 26 关节手势 + 躯干追踪器高频采集机械臂与人形机器人示教数据；
  - **`NVIDIA Isaac GR00T`**：集成 PICO VR 遥操作采集管线，用于人形机器人全身控制与基础策略微调；
  - **`Hugging Face LeRobot`**：社区已适配 PICO 遥操作插件，低成本打通双臂机械臂数据录制、回放与 ACT / Diffusion Policy 训练闭环。

### 8. ETAF 1 ms 压电微距对焦：硬件工程师的 PCB 焊接与示波器 HUD 工作台
- **痛点终结**：传统定焦 VST 透视头显（固定对焦 ~1.5–2 m）在低头看 30 cm 处的 **0402 贴片电阻、芯片丝印、逻辑分析仪波形或手机小字**时糊成一片，根本没法戴着修板子。
- **Space Pro 独门绝技**：
  - 搭载 **ETAF（Eye-Tracked Auto Focus）TLens 压电镜片**（单次对焦响应 `~1 ms`、端到端链路 `<40 ms`，配合 `<10 ms` VST 延迟），眼睛扫到 25 cm 处的焊盘瞬间合焦清晰，抬头看远端屏幕瞬间切回远焦；
  - 配合悬浮在工作台上方的 PDF 原理图、交互式 BOM/Pinout 面板、以及 `SpatialML` (`RelaxMR`) 端侧芯片丝印 OCR，Space Pro 真正成为硬件/嵌入式工程师的「钢铁侠维修台」。

### 9. 空间多模态数据采集与安全 NPU 视觉：`SpatialMP4` + `SecureMR` / `XR_PICO_readback_tensor`
- **`Pico-Developer/SpatialMP4`**：官方 C++/Python 工具链，用于读写包含**双目立体 RGB + 精确 6DoF 位姿 + Sony `IMX611` dToF 深度 + 相机内外参标定**同步帧的 SpatialMP4 容器，直接赋能 3D Gaussian Splatting（3DGS）、SLAM 评测与具身视觉模型训练。
- **`SecureMR` + `XR_PICO_readback_tensor_{opengles,vulkan}`**：
  - 在保障用户空间隐私前提下，把透视帧直接喂给高通 Hexagon NPU 执行 `.tflite` 推理；
  - 默认 `SecureMR` 沙箱禁止原始像素外泄，需要结构化语义结果（如识别目标坐标、人脸嘴型能量、条码/丝印文本）时，在获得明确授权后通过 `RelaxMR` / `XR_PICO_readback_tensor` 仅回读轻量化结果张量，彻底打通隐私与智能的平衡点。

---

## 三、全生态 AI Agent 空间协作矩阵（与 `pico-space-pro-kit` 一键联动）

通过 `spacepro wireless up`（或离线模式 `spacepro offline tunnel --profile all`）统一打通以下 6 款空间应用的本机回环端口，零手动配对墙、戴上头显直接对话本机真实运行中的 Claude Code / Codex / Antigravity：

| 应用 / 仓库 | 端口（回环映射） | 定位与核心交互 | 配套 Agent 技能 / 自动化入口 |
| :--- | :---: | :--- | :--- |
| **OpenLark Spatial**（`open-lark`） | `:3333` / `:8081` | 1:1 飞书/Lark 空间多窗工作台 + `olk` Agent 空间简报/聚光灯/悬浮审批特效总线 | `scripts/spacepro-provision-local.sh` · `skills/openlark-spacepro/SKILL.md` |
| **Persona Spatial**（`persona`） | `:18660` / `:18662` | 多机 AI Agent 驾驶舱 + 3D 语音球 + 远程桌面独立拆窗，自动同步本机 Claude/Codex/Antigravity 会话 | `scripts/spacepro-auto-pair.sh` · `skills/persona-spacepro/SKILL.md` |
| **Buffin Spatial**（`buffin`） | `:19514` | E2EE TLS-1.3 Agent 编排工作台 + 3D 拓扑体（`BuffinTopologyVolume`）+ 独立代码 Diff 窗 | `scripts/spacepro-auto-pair.sh` · `skills/buffin-spacepro/SKILL.md` |
| **[`Boulea7/netsight-mr`](https://github.com/Boulea7/netsight-mr)** | `:9477` | Kiroshi 黑客视野局域网设备扫描、多协议物联网控制（HA/Matter/米家/TV/ONVIF）与实时视频流窗 | `spacepro netdeck {run,status,discover,tunnel}` |
| **[`Boulea7/holovoice-xr`](https://github.com/Boulea7/holovoice-xr)** | `:9488` | 100% 离线/四级算力 3D 说话人锚定双语 MR 字幕与 CAM++ 声纹识别 | `spacepro captions {run,status,speakers,enroll,stream}` · `push-offline-models.sh` |
| **[`Boulea7/gazedrop-xr`](https://github.com/Boulea7/gazedrop-xr)** | `:9499` | 三体人眼神互传（X25519 4 符号赛博印记）文件快传与 `.agctx.json` Agent 上下文接力 | `spacepro gazedrop {run,status,peers,send,tunnel}` · `gazedrop mcp` |

---

## 四、已核验开源参考索引（Curated Open-Source Reference Index）

### 4.1 PICO 官方与空间开发标准仓库
| 仓库 / 链接 | 用途 |
| :--- | :--- |
| [`Pico-Developer/PICO-Intelligent-Plugins`](https://github.com/Pico-Developer/PICO-Intelligent-Plugins) | 官方空间设计规范与反例检查（`CE-001`–`CE-016`） |
| [`@picoxr/pico-cli`](https://www.npmjs.com/package/@picoxr/pico-cli) | 官方 CLI（`doctor`、`app-function`、`url launch`、`scene-inspector`、`capture`、`emulator`） |
| [`Pico-Developer/PICO-Spatial-SDK-Sample-WelcomeSpace`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-WelcomeSpace) | Kotlin Spatial Compose 多容器（Planar + Volumetric + Full Space）官方范例 |
| [`Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI) | Cloud Crystal 材质与标准控件范例 |
| [`Pico-Developer/pySpatialML`](https://github.com/Pico-Developer/pySpatialML) · [`Pico-Developer/SpatialMP4`](https://github.com/Pico-Developer/SpatialMP4) | SpatialML 端侧 NPU 视觉管线与 SpatialMP4 多模态数据读取工具 |
| [`webspatial/webspatial-sdk`](https://github.com/webspatial/webspatial-sdk) | WebSpatial React 2.0 SDK（免 APK 原生运行于 PICO OS 6 M138） |

### 4.2 本生态开源空间工具与应用（`Boulea7`）
| 仓库 | 用途 |
| :--- | :--- |
| [`Boulea7/pico-space-pro-kit`](https://github.com/Boulea7/pico-space-pro-kit) | Super-CLI (`spacepro`) + MCP + 免 Root 无线 SSH/tailcat + `spatial-lint` + 全量实战手册 |
| [`Boulea7/netsight-mr`](https://github.com/Boulea7/netsight-mr) | 多协议 MR 局域网设备扫描、智能家居控制与实时监控/投屏工作台 |
| [`Boulea7/holovoice-xr`](https://github.com/Boulea7/holovoice-xr) | 100% 离线/四级算力 3D 说话人锚定双语实时 MR 字幕系统 |
| [`Boulea7/gazedrop-xr`](https://github.com/Boulea7/gazedrop-xr) | Kiroshi 对视锁定局域网快传与三体人 AI Agent 上下文胶囊接力 |

### 4.3 串流、游戏、网络与远程终端生态
| 仓库 | 用途 |
| :--- | :--- |
| [`tailscale/tailcat`](https://github.com/tailscale/tailcat) | 纯用户态 WireGuard P2P 转发（免 `VpnService`，与 FlClash TUN 并存，绕过 macOS 本地网络墙） |
| [`ClassicOldSong/Apollo`](https://github.com/ClassicOldSong/Apollo) & [`ClassicOldSong/moonlight-android`](https://github.com/ClassicOldSong/moonlight-android) | 内置 SudoVDA 虚拟屏串流宿主（Apollo）与高帧低延迟客户端（Artemis） |
| [`Gilleece/moonlight-android-xr`](https://github.com/Gilleece/moonlight-android-xr) | 原生 OpenXR Moonlight 分支（端侧实时 2D 转 3D 立体游戏/观影） |
| [`alvr-org/ALVR`](https://github.com/alvr-org/ALVR) & [`WiVRn/WiVRn`](https://github.com/WiVRn/WiVRn) | 开源 PCVR 无线串流（Windows/Linux） |
| [`neyham/moshvr`](https://github.com/neyham/moshvr) | 独立 XR 原生 Mosh/SSH 空间终端（休眠切网不断连） |
| [`utkarshdalal/GameNative`](https://github.com/utkarshdalal/GameNative) | Android 原生 Steam 游戏容器（配合 `SM8850P` 脱离 PC 端侧直跑轻量 Steam 游戏，潮玩VR 实测） |
| [`George-Bai-VDS/pico-space-pro-vrcft`](https://github.com/George-Bai-VDS/pico-space-pro-vrcft) | PICO Space Pro VRChat 眼动与面部追踪（`XR_BD_facial_simulation` / VRCFT）开源桥接模块 |
| [`wliked69/PICO-Desktop-HDR-Fix`](https://github.com/wliked69/PICO-Desktop-HDR-Fix) | 修复 Windows 端 PICO Connect 串流 HDR 桌面发灰/过曝色调映射的开源工具 |
| [`Kill11/PicoStreamingMicrophoneKeeper`](https://github.com/Kill11/PicoStreamingMicrophoneKeeper) | 针对 `fz6m` 100 ms 音频 Sink 根因的麦克风保活工具，防止 PICO Connect 麦延迟累积 |
| [`jason-jm/reality-nas-player`](https://github.com/jason-jm/reality-nas-player) | 开源空间 NAS / SMB / WebDAV 局域网影音播放器参考实现 |

### 4.4 端侧离线 AI、语音与具身机器人生态
| 仓库 / 模型 | 用途 |
| :--- | :--- |
| [`k2-fsa/sherpa-onnx`](https://github.com/k2-fsa/sherpa-onnx)（**务必 `v2.0.3+`**） | 端侧离线 VAD (`ten-vad`) + ASR (`x-asr-480ms`, `SenseVoiceSmall`) + 声纹 (`3dspeaker CAM++`) + TTS (`Piper`/`Kokoro`)；`v2.0.3` 修复 `#3490` Snapdragon 8 Elite `SIGILL` |
| [`ggml-org/llama.cpp`](https://github.com/ggml-org/llama.cpp) & [`qualcomm/fastrpc`](https://github.com/qualcomm/fastrpc) | 端侧离线 LLM 推理（CPU / OpenCL / Vulkan / Hexagon FastRPC） |
| [`google-ai-edge/LiteRT-LM`](https://github.com/google-ai-edge/LiteRT-LM) | Google 开源端侧 LLM 编排与 Function Calling 框架 |
| [`tencent/HY-MT1.5-1.8B`](https://huggingface.co/tencent/HY-MT1.5-1.8B) | 1.8B 轻量级 33 语种 + 方言离线实时翻译模型（GMS-Free） |
| [`XR-Robotics/XRoboToolkit-Teleop-ROS`](https://github.com/XR-Robotics/XRoboToolkit-Teleop-ROS) & [`huggingface/lerobot`](https://github.com/huggingface/lerobot) | PICO XR 具身智能与机器人遥操作采集训练框架 |

### 4.5 深度媒体与创作者首发索引
- **极客湾（Geekerwan）**：[`BV1KJkvzvEfP`《PICO Space Pro上手体验：VR头显的终极答案？》](https://www.bilibili.com/video/BV1KJkvzvEfP)（重点 `07:20–07:59` 赛博朋克/看门狗 Vibe Coding MR 实演）
- **影视飓风（MediaStorm）**：[`BV1Sv1CzTEX6`](https://www.bilibili.com/video/BV1Sv1CzTEX6) / [YouTube](https://www.youtube.com/watch?v=fZbHTdq4LbE)（264 g 分体佩戴、ETAF、USB-C 电影机监看与 DP-PCVR 体验）
- 全球社区高赞 Top 15 空间应用/游戏创意架构蓝图：[`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)
- 6DoF 手柄 + 3 点体感追踪器 Day-1 交互测试工程：[`examples/controller-tracker-harness/`](../examples/controller-tracker-harness/)
- 更多官方参数口径、外媒（Road to VR / UploadVR / MIXED）与 GDC 2026 回放详见 [`docs/ECOSYSTEM_AND_REVIEWS.md`](ECOSYSTEM_AND_REVIEWS.md)。
