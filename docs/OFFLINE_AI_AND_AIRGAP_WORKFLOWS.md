# PICO Space Pro 纯离线端侧 AI 与无路由 Air-Gap 工作流指南

> **实机核验基线**：零售量产锁机版 **PICO Space Pro**（`B3110` / `SM8850P` / 16 GB LPDDR5X / Android 16 SDK 36 / Linux `6.12.58` / PICO OS `6.3.0` / 国行无 GMS）。  
> **目标场景**：长途航班、高铁、涉密/无网实验室、现场断网演示——在**零公网、零路由器、零 Google Play Services** 条件下，完整运行端侧大模型、实时双语离线字幕/声纹分离、本地 IDE、离线媒体库与 6 款空间应用。
>
> **系统能力逐项矩阵**：商店、助手/语音、云数据/账号、投屏、锚点/外设在 S1（断外网留 LAN）/ S2（飞行模式断 LAN）/ S3（飞行模式+重启冷测）三场景下的可用/降级/云端依赖/待冷测状态与冒烟 runbook，见 [`OFFLINE_OS6_MATRIX.md`](OFFLINE_OS6_MATRIX.md)（任务 T54）。本文聚焦端侧 AI 与传输/媒体工作流，两文互补。

---

## 一、量产 `B3110` 离线算力、内存与内核硬件基线（实测）

在部署任何端侧模型或无路由通道前，运行 `spacepro offline probe --json`（MCP 工具：`spacepro_offline_probe`）即可核验以下真机能力：

| 维度 | 量产 `B3110` 实测值 | 离线工程含义 |
| :--- | :--- | :--- |
| **主 SoC 与协处理器** | Qualcomm **`SM8850P`**（3nm 第三代 8 核 Oryon `4.6 / 3.62 GHz` + Adreno 840 GPU + Hexagon HTP NPU）+ 自研 **PICO Luna** | 空间追踪/VST 透视卸载至 Luna；主 SoC 腾出更多 CPU/GPU/NPU 算力跑端侧 AI |
| **物理内存与实际可用预算** | 总可用内存 **`15.0 GB`**（16 GB LPDDR5X 扣除硬件保留）；**Shared Space 实测实时 `MemAvailable` ≈ `4.25 GB`** | **最关键红线**：系统合成器 + 感知管线 + 多窗底座常驻占用约 ~10.7 GB，Shared Space 下单模型 RSS **安全上限为 `2.5–3.5 GB`**（独占 Full Space / 清空重窗体后可达 `~5.5 GB`） |
| **机身内置存储** | 256 GB 版实测可用 UFS 空间约 **`183 GB`**（512 GB 版更充裕） | 热路径模型权重（GGUF/ONNX/LiteRT）、SQLite 数据库与离线 APK 务必放内部 UFS，避开外部 FUSE 延迟 |
| **NPU / GPU 加速节点** | **`/dev/fastrpc-cdsp`**（Hexagon CDSP FastRPC）与 **`libOpenCL.so`**（Adreno 840 OpenCL）+ Vulkan | 支持 `llama.cpp`（CPU/OpenCL/Vulkan/Hexagon FastRPC）、`LiteRT-LM` 与 PICO `SpatialML`（`.tflite`） |
| **USB-C 有线网络内核** | **`CONFIG_USB_CONFIGFS_NCM=y`**（USB-C NCM 以太网协议）<br>**`CONFIG_USB_NET_AX88179_178A=m`**（ASIX AX88179 千兆网卡驱动） | 支持免路由 USB-C 直连千兆有线组网，零射频干扰 |
| **外部存储与视频输入** | **`CONFIG_EXFAT_FS=y`**（原生 exFAT 挂载）<br>**`CONFIG_USB_VIDEO_CLASS=y`**（免驱 UVC 采集卡） | 插 `RTL9210B` exFAT NVMe 固态读离线影库/冷备模型，插 MS2130 UVC 零延迟直连主机/笔记本画面 |
| **GMS 状态** | **中国大陆零售版 GMS-Free（无 Google Play Services）** | 严禁依赖 Google ML Kit Translate 等 Play 服务；全部推理与语音必须 100% 离线开源自包含 |

---

## 二、端侧本地大模型（Local LLM）部署与安全内存红线

### 2.1 三条端侧推理路线对比

| 推理框架 | 适用场景 | 硬件后端 | Space Pro 关键适配要点 |
| :--- | :--- | :--- | :--- |
| **`llama.cpp` (`llama-server`)** | 本地 OpenAI 兼容 HTTP API（`127.0.0.1:8080`），供 HoloVoice 翻译、OpenLark/Buffin 离线摘要与终端助手调用 | Armv9 CPU (`i8mm`/`dotprod`) · **OpenCL (`libOpenCL.so`)** · **Vulkan** · **Hexagon FastRPC (`ggml-hexagon`)** | 1. 静态或 Termux 编译 `arm64-v8a`；<br>2. **FastRPC 命名空间隔离修复**（见 2.2）；<br>3. 显式限制上下文与 KV 量化（`-c 2048` / `--cache-type-k q8_0`）防止触碰 Shared Space `4.25 GB` 内存红线 |
| **`LiteRT-LM`** | Google 开源端侧 LLM 编排框架（原生支持 Streaming + Function/Tool Calling） | Adreno GPU (OpenCL/Vulkan) · Qualcomm NPU Delegate | 适合打包进 Android Kotlin 应用内嵌运行 Gemma / Qwen / Phi（`.task` / `.litertlm`），无需额外常驻守护进程 |
| **PICO `SpatialML` (`SecureMR` / `RelaxMR`)** | 透视相机画面直接送入 Hexagon NPU 做目标检测/OCR/VQA | Hexagon NPU（原生 `.tflite`） | `SecureMR` 沙箱零图像泄漏；经用户授权后可通过 `RelaxMR` / `XR_PICO_readback_tensor` 回读张量交给端侧 LLM 语义推理 |

### 2.2 `llama.cpp` FastRPC (`/dev/fastrpc-cdsp`) 命名空间隔离修复要点

在高通 `SM8850P` + Android 16 锁机固件上直接调用 `ggml-hexagon` / `/dev/fastrpc-cdsp` 常见报错 `dlopen failed: library "libcdsprpc.so" is not accessible for the namespace` 或 unsigned PD 启动失败，根因在于 **Android Linker Namespace 隔离**与 DSP 骨架库路径缺失：

1. **绕开 Linker Namespace 限制**：
   - 应用 APK（`targetSdk 35/36`）或 Termux 默认命名空间禁止直接 `dlopen("/vendor/lib64/libcdsprpc.so")`；
   - 将高通官方开源 [`qualcomm/fastrpc`](https://github.com/qualcomm/fastrpc) / QNN SDK 的用户态 `libcdsprpc.so` 与配套 Hexagon Skel（`libggml-htp-v79.so` / `v75`）放入自有可执行目录（如 `/data/local/tmp/llama/lib` 或 APK `jniLibs/arm64-v8a/` 且保持 16 KB 对齐）；
   - 启动前显式导出环境变量指向本地目录（切勿指向被 SELinux 拦截的私有路径）：
     ```bash
     export LD_LIBRARY_PATH="/data/local/tmp/llama/lib"
     export ADSP_LIBRARY_PATH="/data/local/tmp/llama/dsp;/vendor/dsp/cdsp;/system/lib/rfsa/adsp"
     export CDSP_LIBRARY_PATH="/data/local/tmp/llama/dsp;/vendor/dsp/cdsp"
     ```
2. **零折腾稳定备选（Vulkan / OpenCL GPU + Armv9 CPU）**：
   - 在零售锁机 SELinux 策略下，若 unsigned PD 受签名限制，`llama.cpp` 的 **Vulkan / Adreno OpenCL (`libOpenCL.so`)** 与 **Armv9.2 CPU (`-t 4` 绑大核，留出核心给 90 Hz 空间合成器)** 可开箱稳定运行，对 `1.8B–3.8B` Q4 模型即可达到实时流畅输出（20–45+ tok/s 量级，以真机热态为准）。

### 2.3 安全内存与模型选型矩阵（严守 `<= 2.5–5.5 GB` 预算）

> **核心纪律**：在 Shared Space 同时开着桌面串流、浏览器与多窗口时，`MemAvailable` 仅约 **`4.25 GB`**。强行在头显本地加载 `7B/8B` 模型极易触发 Android 16 `lmkd` 强杀后台 `tailcat`/`spacepro-sshd` 或导致 90 Hz 画面掉帧；**需要 `7B–70B` 满血大模型时，请直接经 USB-C 反向隧道调用 Mac 侧 Ollama / MLX（`127.0.0.1:11434`）！**

| 推荐端侧模型 | 推荐量化 | 磁盘占用 | 运行期安全 RSS（含 KV） | 适用运行模式 | 典型用途 |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **`tencent/HY-MT1.5-1.8B`** | `Q4_K_M` / `Int4` | `~1.1 GB` | **`~1.4–1.8 GB`** | Shared Space 常驻（可与 `sherpa-onnx` 并跑） | 33 语种 + 方言极速离线实时翻译（HoloVoice XR 翻译后端） |
| **`Qwen2.5-3B-Instruct`** | `Q4_K_M` | `~1.9 GB` | **`~2.3–2.8 GB`**（`-c 4096`） | Shared Space 日常安全档 | 中英双语离线问答、会议纪要、Shell/代码辅助 |
| **`Phi-4-mini-instruct` (3.8B)** | `Q4_K_M` | `~2.4 GB` | **`~2.8–3.4 GB`**（`-c 4096`） | Shared Space 轻多窗 / Full Space | 强逻辑推理、结构化 JSON 与工具调用 |
| **`Qwen2.5-7B` / `Llama-3.1-8B`** | `Q4_K_M` | `~4.7 GB` | **`~5.4–6.2 GB`** | **不建议 Shared Space 常驻**（仅限清空后台后独占 Full Space 或 offload 到 Mac） | 复杂长文与代码生成（推荐改走 Mac 算力） |

本地启动 `HY-MT1.5-1.8B` 翻译服务示例（供 HoloVoice XR `127.0.0.1:8080` 离线调用）：
```bash
/data/local/tmp/llama/llama-server \
  -m /data/local/tmp/models/HY-MT1.5-1.8B-Q4_K_M.gguf \
  --host 127.0.0.1 --port 8080 \
  -t 4 -c 2048 --cache-type-k q8_0 --cache-type-v q8_0
```

---

## 三、100% 离线 GMS-Free 端侧语音与实时翻译栈（HoloVoice XR 实装架构）

为彻底避开 Snapdragon 8 Elite + Android 16 的 `SIGILL`（`#3490`）以及国行无 GMS 陷阱，本套件与 **`Boulea7/holovoice-xr`** 联合锁定了一套 **100% 离线、零 Google 服务、零云端依赖**的端侧语音全栈：

```mermaid
flowchart LR
    Mic["Space Pro 阵列麦\n16kHz PCM\n(UNPROCESSED / CAMCORDER\n+ FOREGROUND_SERVICE_MICROPHONE)"]
    VAD["1. 端点检测 VAD\nten-vad.onnx (0.3 MB)\n备选 silero_vad_v5.onnx (2.2 MB)"]
    ASR1["2. 流式双语识别 + 标点\nx-asr-480ms Zipformer Int8\n(127.7 MB · ZH/EN 实时出字)"]
    ASR2["3. 二遍精修 + 语种识别\nSenseVoiceSmall Int8\n(158.1 MB · zh/en/ja/ko/yue)"]
    SPK["4. 说话人声纹分离\n3dspeaker CAM++ (27.0 MB)\n192 维余弦聚类 (阈值 0.52)\n+ 佩戴者 'ME' 声纹库"]
    MT["5. 实时离线翻译 (GMS-Free)\ntencent/HY-MT1.5-1.8B\n(本地 127.0.0.1:8080\n子句级前缀提交)"]
    TTS["6. 离线语音播报 (可选)\nPiper VITS Int8 / Kokoro-82M\n(sherpa-onnx 离线 TTS)"]
    HUD["3D 空间说话人锚定字幕\n(胸上锚点 + One-Euro 防抖\n原文 + 译文双语同显)"]

    Mic --> VAD
    VAD --> ASR1 --> MT --> HUD
    VAD --> ASR2 --> MT
    VAD --> SPK --> HUD
    MT -.-> TTS
```

### 3.1 验证无误的离线运行时与模型资产清单

| 组件 | 精确版本 / 模型包名 | 大小 | 关键避坑说明 |
| :--- | :--- | :---: | :--- |
| **Android 推理运行时** | **`sherpa-onnx-static-link-onnxruntime-2.0.3.aar`** (`v2.0.3`) | — | **必选 `>=2.0.3`**：内置 ONNX Runtime `>=1.24.4` 修复 `SM8850P` + Android 16 `SIGILL`（`#3490`），原生 16 KB ELF 对齐，Gradle 仅保留 `arm64-v8a` |
| **VAD（语音活动检测）** | `ten-vad.onnx`（主力）+ `silero_vad_v5.onnx`（备选） | `0.3 MB` / `2.2 MB` | 毫秒级门控静音，防止把环境风噪/键盘声喂给 ASR 产生幻觉字幕 |
| **1st-Pass 流式双语 ASR** | `sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-punct-int8-2026-06-05` | `127.7 MB` | 中英混合 + 标点实时流式输出（~480 ms 帧块），延迟极低 |
| **2nd-Pass 多语种精修** | `sherpa-onnx-sense-voice-zh-en-ja-ko-yue-int8-2025-09-09` | `158.1 MB` | 句尾精修并输出中/英/日/韩/粤 5 语种自动识别（LangID）与情感标签 |
| **192 维双语声纹分离** | `3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx` | `27.0 MB` | 注意上游 Release URL 路径拼写为 `speaker-recongition-models`；佩戴者需录制 `>=2.5s` 真实 VAD 语音注册 `"ME"` 质心，线上聚类需 `>=1.0s` 清晰语段 + 余弦阈值 `0.52` 防短句抖动 |
| **离线实时翻译（GMS-Free）** | `tencent/HY-MT1.5-1.8B`（GGUF Q4_K_M） | `~1.1 GB` | 彻底替代国行不可用的 Google ML Kit Translate；支持子句级前缀提交（Prefix-Commit）降低译文闪跳 |
| **离线语音合成（TTS）** | **Piper**（VITS int8）或 **Kokoro-82M**（`sherpa-onnx`） | `~20–90 MB` | 零网播报 Agent 审批提醒、翻译回读或无障碍语音反馈 |

> **采集源铁律**：面对面对话字幕采集时，优先选用 `AudioSource.UNPROCESSED` 或 `AudioSource.CAMCORDER`（而非默认 `VOICE_COMMUNICATION`），避免头显波束成形降噪算法把**站在你对面说话的人声**误当背景噪音抹除！

### 3.2 提前缓存与一键推入头显（出差/登机前执行）

切勿将百兆级 `.onnx`/`.gguf` 权重提交进 Git；统一缓存在主机 `~/.cache/holovoice-models/`，通过 `holovoice-xr/scripts/push-offline-models.sh` 推至头显内部 UFS `/sdcard/Android/data/dev.holovoice.xr/files/models/`：

```bash
# 在连网的 Mac 上提前下载并推送至 Space Pro 内部 UFS
./holovoice-xr/scripts/push-offline-models.sh

# 核验空间应用、离线节点与可用 UFS 余量
spacepro offline probe --json
```

---

## 四、无路由器 Mac <-> Space Pro 直连传输矩阵

在飞机、高铁、酒店 AP 隔离或涉密离线环境没有路由器时，可按需选择以下 4 种直连传输方案：

| 传输方式 | 硬件需求 | 实测带宽/延迟 | 支持任意 TCP/UDP & mDNS？ | 与 Apple Watch 解锁兼容？ | 最佳适用场景 |
| :--- | :--- | :--- | :---: | :---: | :--- |
| **1. USB-C ADB Forward/Reverse**<br>（`spacepro offline tunnel --mode adb`） | 1 根全功能 USB-C 数据线 | 高速稳定（`~1–2 ms`），且可叠加 PICO Connect USB `1000 Mbps` | 仅声明的 TCP 端口（8 大应用端口 + Ollama + `code-server` + Jellyfin） | **100% 兼容** | **首选方案**：高铁/航班零驱动零配置，直接打通 6 款空间应用与 Mac 本地 Agent |
| **2. USB-C NCM / RNDIS 网络**<br>（`CONFIG_USB_CONFIGFS_NCM=y`） | 1 根全功能 USB-C 数据线 | USB 3.0 级高速 IP 直连 | **是**（原生点对点 IP 子网，支持 UDP/SMB/WebDAV/mDNS） | **100% 兼容** | 需要无端口列举的通用局域网协议（SMB/RTSP/mDNS）且不想带网卡时（注：锁机固件若隐藏 USB 共享 UI，需测试 `svc usb setFunctions ncm` 权限或改走方案 3） |
| **3. 双 USB-C 千兆以太网直连**<br>（`CONFIG_USB_NET_AX88179_178A=m`） | Space Pro 侧 ASIX `AX88179` USB-C 网卡 + Mac 侧以太网口/转接 + 短网线 | **满速 `1000 Mbps` 全双工 `<1 ms`**，零射频 | **是**（完整 L2/L3 广播与组播，GazeDrop/NetSight/ONVIF 全开） | **100% 兼容** | 涉密电磁静音实验室、无 Wi-Fi 现场高可靠多设备演示、4K/8K 局域网无抖动串流 |
| **4. macOS `lo0` `AirgapAP`（纯离线软 AP）** | 零额外线材（纯 Wi-Fi） | 取决于 Mac Wi-Fi 芯片，无线无绳 | **是**（头显直连 Mac 自建 Wi-Fi） | **冲突！会中断 Watch 解锁与 Continuity** | 仅在必须纯无线无绳且现场没有任何路由器/便携路由（如 GL.iNet）时临时应急 |

### 4.1 方案 1 实操：一行命令打通全部 6 大应用离线端口

```bash
# USB 直连状态下，一次性把 Mac 上 6 款空间应用服务映射到头显 127.0.0.1
# 包含：OpenLark (:3333,:8081)、Persona (:18660,:18662)、Buffin (:19514)、
#       NetSight MR (:9477)、HoloVoice XR (:9488)、GazeDrop XR (:9499)
spacepro offline tunnel --profile all --mode adb

# 或按需叠加 Mac 本地 Ollama (:11434)、code-server (:8443)、Jellyfin (:8096)
spacepro offline tunnel --ports 11434,8443,8096 --mode adb

# 查验当前活跃隧道（核对列表无残余冲突）
spacepro offline tunnel --list
```

> **无线切有线提醒**：回到有 Wi-Fi 环境切换回无线模式时，切记避开 `UsbFfs` Reverse 覆盖坑——详见 [`docs/PITFALLS_AND_HARDWARE_BUGS.md#21-usbffs-reverse-覆盖-bug拔掉-usb-线后所有反向隧道瞬间蒸发`](PITFALLS_AND_HARDWARE_BUGS.md#21-usbffs-reverse-覆盖-bug拔掉-usb-线后所有反向隧道瞬间蒸发)。

### 4.2 方案 4 特别警告：macOS `lo0` `AirgapAP` 与 Apple Watch 解锁冲突

- **技巧原理**：macOS 默认的「互联网共享」要求选一个有网络的上行端口；在无外网环境下，可选择回环/虚拟桥接接口（`lo0` 或已配置静态地址的虚拟 VLAN/Bridge）共享至 Wi-Fi，创建一个无公网出口的纯局域网 `AirgapAP`。
- **严重副作用警告**：一旦 macOS 将 Wi-Fi 射频切入 SoftAP 主站模式，**AWDL 与常规客户端模式会被中断**——这会直接导致 **Apple Watch 自动解锁 Mac、1Password Watch 审批、AirDrop、Sidecar 与 iPhone Mirroring 全部失效**！
- **更优替代**：若你重度依赖 Apple Watch 免摘机解锁（见 [`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md)），出差请直接用 **USB-C ADB 隧道**、**双 `AX88179` 千兆以太网**，或花百元随身带一台掌上 5 GHz 便携路由（如 GL.iNet，USB-C 供电即可工作）。

---

## 五、离线应用分发、本地媒体库、离线 IDE 与航旅飞行指南

### 5.1 离线单包与 Split-APK 侧载（含 16 KB ELF 预检）

很多 Android 现代应用以 Split-APK 目录（`base.apk` + `split_config.arm64_v8a.apk` + `split_config.zh.apk`）分发，普通 `adb install` 会失败。使用 `spacepro offline sideload`（MCP：`spacepro_offline_sideload`）可在零网状态下自动识别单 APK 或 Split-APK 目录，并在推送前自动执行 **16 KB ELF 页对齐 (`0x4000`) 预检**：

```bash
# 单 APK 离线安装 + 自动授予运行时权限
spacepro offline sideload ./releases/holovoice-xr-release.apk --grant-permissions

# Split-APK 目录一键离线多包安装（底层调用 adb install-multiple）
spacepro offline sideload ./offline-apks/myapp-splits/
```

### 5.2 离线影音库：为什么选 Jellyfin / WebDAV / SMB 而非 Plex

| 方案 | 纯离线表现 | 原因与配置要点 |
| :--- | :---: | :--- |
| **Plex** | **易翻车** | Plex 默认强依赖 `plex.tv` 云端登录鉴权；若未在登机前把本机子网加入「无需验证的 IP 列表」，断网后客户端会卡在登录墙或拒绝播放 |
| **Jellyfin（推荐）** | **100% 离线可用** | 纯本地账户与元数据，无任何云端强校验；Mac 跑 Jellyfin（`:8096`）经 `spacepro offline tunnel --ports 8096` 直接由头显浏览器/客户端满血解码 |
| **WebDAV / SMB3（最轻）** | **100% 离线可用** | Mac 一行 `rclone serve webdav ~/Movies --addr 127.0.0.1:8088` 或开启 macOS SMB 文件共享，头显用 4XVR / Moon VR / Skybox / VLC 零转码直读 4K HDR / 180° 空间影片 |
| **直插 `RTL9210B` exFAT SSD** | **连 Mac 都不用带** | 利用真机 `CONFIG_EXFAT_FS=y`，直接把装满电影与 3D 空间视频的 `RTL9210B` 固态盒插在 Space Pro 计算盒上即插即看 |

### 5.3 零网离线编码站：`code-server` + `spacepro-sshd` + `tmux`

在万米高空无 Wi-Fi 时，依然可以在 Space Pro 40 PPD 巨幕里拥有完整的 VS Code + 多 Agent 编码空间：

```bash
# 1. Mac 侧启动仅监听本机回环的离线 code-server（无认证或本机密码）
code-server --bind-addr 127.0.0.1:8443 --auth none ~/Developer/Personal

# 2. 通过 USB-C 反向隧道映射进 Space Pro
spacepro offline tunnel --ports 8443 --mode adb

# 3. 头显打开 PICO OS 6 空间浏览器或 WebSpatial 窗口访问 http://127.0.0.1:8443
# 同时配合 PICO Connect USB 有线模式（1000 Mbps）或 Persona/Buffin 操控本地离线模型（Ollama/MLX）
```

### 5.4 航班与高铁 Travel Mode 实战检查清单（登机前 10 分钟必做）

1. **开启旅行模式（Travel Mode）**：在飞机起飞平飞后或高铁发车后开启 PICO **旅行模式**，抑制交通工具加减速与转弯引起的 IMU 漂移，防止你的虚拟多屏随车厢一起向后飘走。
2. **登机前强制执行「断网重启冷测」（Pre-Flight Offline Reboot Check）**：
   - 将 Mac 和 Space Pro **同时切入飞行模式**；
   - **完整重启一次 Space Pro**（检验所有需要重启后拉起的工具是否能在零网状态下自愈！）；
   - 逐项验收：
     - [ ] USB-C 接入 Mac 后 `adb devices` 在线且 `spacepro offline tunnel --profile all --mode adb` 全端口通畅；
     - [ ] `HoloVoice XR` 离线模式加载 `ten-vad` + `x-asr-480ms` + `CAM++` + `HY-MT1.5-1.8B` 正常出双语字幕，无任何云端报错；
     - [ ] `Persona` / `Buffin` / `OpenLark` / `code-server` / `Jellyfin` 均通过回环端口秒开；
     - [ ] 电池容量合规核查：Space Pro 外置计算盒为 **7000 mAh / `54.32 Wh`**（远低于民航随身携带 `100 Wh` 限制，可合规登机，切勿托运）；搭配的 PD 移动电源同样保持 `<= 100 Wh` 并支持 45W+ PD 稳定供电。
3. **暗舱夜间航班神器：迷你 850 nm / 940 nm 红外补光灯（IR Illuminator）**：
   - 红眼航班熄灯后，机舱接近全黑，Space Pro 四角黑白 6DoF SLAM 相机（`OG0VE1B`）与 26 关节裸手追踪会因缺乏可见光纹理而退化或触发「环境过暗」提示。
   - 带一只拇指大小的 **USB-C 850 nm 或 940 nm 迷你红外补光灯**（优先 940 nm 完全无红曝、不打扰邻座休息），插在移动电源或小桌板架上即可为 SLAM 与手势相机照亮视野，全黑机舱内稳如白昼。

---

## 核对已安装的 APK 和启动入口

安装后，从构建输出目录执行这条只读命令。替换包名和 APK，也可用全局 `--device` 指定已授权的头显。

```bash
spacepro system verify-apk org.example.viewer ./viewer.apk --json
```

回执记录本次固定的 Android 用户编号、安装版本、两端的 SHA-256，以及该用户的 `MAIN/LAUNCHER` 实际解析到的组件。整个过程可以在其他应用保持前台时完成。指定另一个本地用户可加 `--user 10`。

| 观察结果 | 怎样解释 |
| --- | --- |
| `base_match`、零个附加 split、`launcher.status=resolved` | 头显的独立 APK 与所给文件逐字节相同，Android 为该用户返回了启动组件。实际打开后的画面和登录状态另测。 |
| `base_match` 且 `unchecked_splits` 大于零 | 匹配的范围是 base APK。附加语言、架构或动态功能 split 仍需与各自的构建制品比对。 |
| 退出码 5 | 不同的字节、核验时应用被更新、缺少所要求的启动入口，或需要 Android 系统选择器。JSON 中的错误码区分具体原因。 |
| 退出码 2 或 4 | 先查看原因。选定用户没有安装该包会得到 `PACKAGE_NOT_INSTALLED`，Android 拒绝访问则返回权限错误。 |

后台服务类 APK 可继续使用 `spacepro system verify-apk --package org.example.service --apk ./service.apk` 只比对文件。两组参数可按顺序重复核对多包，追加 `--launcher` 后每包都要求可解析的入口。文件 SHA-256 相同也覆盖其中的签名字节，回执的 `signature_verification` 为 `not_checked`。如需确认数字签名或发行者，应另行验证 APK 签名并比对受信证书指纹。[Android APK 签名工具](https://developer.android.com/tools/apksigner)

## 延伸阅读

- **PICO OS 6 断网系统能力矩阵（商店/助手/云数据/投屏/账号/锚点 × S1/S2/S3）与冷测 runbook**：[`OFFLINE_OS6_MATRIX.md`](OFFLINE_OS6_MATRIX.md)
- 真机 `SM8850P` 离线基准参数与 `scripts/offline-llm-pack.sh` 一键拉取推送指南：[`docs/SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md)
- 零基础 3 行提示词与 AI Agent 一键配置手册：[`docs/AGENT_ONBOARDING_PLAYBOOK.md`](AGENT_ONBOARDING_PLAYBOOK.md)
- 硬件/音频/无线/SDK 全量排坑库：[`docs/PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)
- 4 层无线持久化与局域网回环桥接：[`docs/WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)
- 社区实战与超越 Vision Pro 生态总览：[`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md)
- Agent 零门槛一键自动化配置指南：[`skills/spacepro-zero-to-hero/SKILL.md`](../skills/spacepro-zero-to-hero/SKILL.md)
