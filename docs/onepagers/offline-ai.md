# 离线 AI 与断网工作流：端侧模型、语音、飞机上能做什么

> 一页纸指南 · 整理日期 2026-12-05
> 设备基线：PICO Space Pro（型号 `B3110` / 高通 `SM8850P` / 16 GB 内存 / Android 16 / PICO OS 6.3 / 中国大陆零售版无 Google 服务）。
> 给所有人：不懂模型也能用——照第 3 节跑脚本、照第 5 节打勾即可；程序员再看各表的版本、内存与后端细节。
> 每条事实标注来源：[工作流](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 指《纯离线端侧 AI 与无路由 Air-Gap 工作流指南》，[基准](../SM8850P_OFFLINE_BENCHMARKS.md) 指《SM8850P 离线基准与推理工程》，均为本仓库实机核验文档。

## 一、先给结论

**最少要求：飞机上能跑离线双语字幕。** 一台 Space Pro、一台联网的 Mac、一根全功能 USB-C 数据线；登机前在 Mac 上跑一次 `scripts/offline-llm-pack.sh --profile speech --push`，下载并校验约 315 MiB 语音包（VAD + 中英流式识别 + 声纹）并推送到头显；登机前做一次「双飞行模式 + 重启头显」冷测。来源：[基准 §3](../SM8850P_OFFLINE_BENCHMARKS.md)、[工作流 §5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)。

**推荐配置：字幕 + 翻译 + 问答全覆盖。**

| 层 | 装什么 | 磁盘 / 运行内存 | 来源 |
| --- | --- | --- | --- |
| 语音 | sherpa-onnx v2.0.3 全栈（VAD、中英流式 ASR、5 语种精修、声纹、可选 TTS） | 下载 ≈315 MiB / RSS ≈0.55 GB | [基准 §3/§5](../SM8850P_OFFLINE_BENCHMARKS.md) |
| 翻译 | `HY-MT1.5-1.8B Q4_K_M`（[腾讯开源，33 语种](https://huggingface.co/tencent/HY-MT1.5-1.8B-GGUF)） | 1.06 GiB / RSS 1.4–1.8 GB，可与语音并跑（合计 ≈2.1 GB） | [工作流 §2.3](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 问答 | `Qwen2.5-3B-Instruct Q4_K_M`（[官方 GGUF](https://huggingface.co/Qwen/Qwen2.5-3B-Instruct-GGUF)） | 1.96 GiB / RSS 2.3–2.8 GB | [基准 §3](../SM8850P_OFFLINE_BENCHMARKS.md) |
| 大模型 | 7B–70B 不装头显，USB-C 隧道调用 Mac 侧 Ollama/MLX（端口 11434） | 占 Mac 内存 | [工作流 §2.3/§4.1](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 配件 | AX88179 千兆 USB-C 网卡、RTL9210B exFAT 硬盘盒、850/940 nm 红外补光灯、≤100 Wh PD 充电宝 | 头显计算盒电池 7000 mAh / 54.32 Wh，可随身登机、不可托运 | [工作流 §1/§5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |

**别踩的坑（均有实机记录）：**

1. 国行无 Google Play 服务，Google 翻译等依赖 Play 的功能断网必挂；语音、翻译、LLM 必须全部开源自包含。[工作流 §1/§3](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
2. 旧版 sherpa-onnx（内嵌 ONNX Runtime ≤1.23.2）在 `SM8850P` + Android 16 上一初始化语音就 `SIGILL` 闪退（[上游 issue #3490](https://github.com/k2-fsa/sherpa-onnx/issues/3490)）；必须用 sherpa-onnx v2.0.3 静态包（ORT ≥1.24.4），只打 `arm64-v8a` 并满足 16 KB 页对齐。[基准 §5](../SM8850P_OFFLINE_BENCHMARKS.md)
3. Shared Space 多窗时实时可用内存只有约 4.25 GB；不要在头显本地常驻 7B/8B，也不要迷信 20 GB zRAM——换页会让推理断崖变慢、90 Hz 画面掉帧、进程被系统强杀。[基准 §2](../SM8850P_OFFLINE_BENCHMARKS.md)
4. 不要把 `/vendor/lib64` 写进 `LD_LIBRARY_PATH`，会破坏 Android 16 链接器命名空间（FastRPC 报错 114 / 0x72）；锁机版 NPU 若被 SELinux 拦截，直接用 Vulkan 1.4 / OpenCL / Oryon CPU 后端，不需要 root。[基准 §4](../SM8850P_OFFLINE_BENCHMARKS.md)
5. 面对面字幕的麦克风源选 `UNPROCESSED` 或 `CAMCORDER`；默认 `VOICE_COMMUNICATION` 的波束成形会把对面说话的人当环境噪声消除。[基准 §5.2](../SM8850P_OFFLINE_BENCHMARKS.md)
6. 用 Mac 自建 Wi-Fi 软热点（AirgapAP）会中断 AWDL，Apple Watch 解锁、1Password 审批、AirDrop 全部失效；优先 USB-C 隧道，或带一个百元级 USB-C 供电便携路由。[工作流 §4.2](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
7. Plex 断网会卡在 `plex.tv` 登录墙；离线影音改用 Jellyfin、WebDAV/SMB 或 exFAT 硬盘直插。[工作流 §5.2](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
8. 390 g 外置计算盒不要放进密闭口袋，风道受阻会过热降频。[基准 §6](../SM8850P_OFFLINE_BENCHMARKS.md)

## 二、硬件底牌（实测值，不是宣传参数）

| 项目 | 量产 B3110 实测 | 对离线 AI 的意义 | 来源 |
| --- | --- | --- | --- |
| 算力 | SM8850P：3nm 三代 8 核 Oryon（大核最高 4.61 GHz）+ Adreno 840（Vulkan 1.4）+ Hexagon HTP NPU；PICO Luna 协处理器分担空间追踪 | CPU 支持 `i8mm/dotprod/SVE2`，Q4/Int8 友好；CPU/GPU/NPU 后端均可零越权使用 | [基准 §1](../SM8850P_OFFLINE_BENCHMARKS.md) |
| 内存 | 总可用 15.0 GB；Shared Space 活跃多窗 `MemAvailable` ≈ 4.25 GB，轻载 ≈ 4.8 GB；zRAM 20 GB | RSS 红线：多窗 ≤2.5–3.0 GB，轻载 ≤3.2–3.5 GB，独占 Full Space ≤4.5–5.0 GB | [基准 §2](../SM8850P_OFFLINE_BENCHMARKS.md) |
| 存储 | 256 GB 版可用 UFS ≈ 183 GB | 模型放内部 UFS；高频热权重可放 `/data/local/tmp` 绕开 FUSE 开销 | [基准 §1](../SM8850P_OFFLINE_BENCHMARKS.md) |
| 有线与外接 | 内核支持 USB-C NCM 点对点组网、AX88179 千兆网卡、exFAT、UVC 采集卡 | 无路由器、零射频直连 Mac、千兆网卡、离线硬盘、采集卡 | [基准 §1](../SM8850P_OFFLINE_BENCHMARKS.md) |
| 系统 | Android 16 SDK 36 / PICO OS 6.3 / 无 GMS；强校验 arm64 ELF 16 KB 对齐 | 旧推理运行时可能 SIGILL；APK 需单 ABI + 16 KB 对齐 | [基准 §1/§5](../SM8850P_OFFLINE_BENCHMARKS.md) |

## 三、登机前步骤（联网时一次做完）

```bash
# 1. 预览全部资产 URL、SHA-256、磁盘与内存预检阈值（不落盘、不推送）
./scripts/offline-llm-pack.sh --profile all --dry-run --push

# 2. 下载 + SHA-256 校验 + 推送语音包（约 315 MiB）
./scripts/offline-llm-pack.sh --profile speech --push

# 3. 叠加翻译模型（1.06 GiB）与 3B 离线模型（1.96 GiB）
./scripts/offline-llm-pack.sh --profile mt --push
./scripts/offline-llm-pack.sh --profile llm-3b --push

# 国内网络可切换 Hugging Face 镜像，并开启严格内存预检与远端复验
HF_ENDPOINT=https://hf-mirror.com ./scripts/offline-llm-pack.sh --profile all --push --strict-ram --verify-remote
```

脚本预检剩余 UFS 空间与实时 `MemAvailable`，推送至头显 `/sdcard/Models/`，并生成 `SHA256SUMS.txt`。[基准 §3.1](../SM8850P_OFFLINE_BENCHMARKS.md)

USB-C 连上 Mac 后建立直连隧道：

```bash
spacepro offline probe --json                               # 核验真机能力、内存与节点
spacepro offline tunnel --profile all --mode adb            # 打通 6 款空间应用端口
spacepro offline tunnel --ports 11434,8443,8096 --mode adb # Mac Ollama / code-server / Jellyfin
spacepro offline tunnel --list                              # 核对活跃隧道、无残余冲突
```

离线安装 APK（单包或 Split-APK 目录，推送前自动做 16 KB 对齐预检）：`spacepro offline sideload ./offline-apks/myapp-splits/ --grant-permissions`。[工作流 §5.1](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)

本地模型启动纪律：`-t 4`（为 90 Hz 空间合成留核心）、`-c 2048` 或 `4096`、`--cache-type-k q8_0 --cache-type-v q8_0`；完整 `llama-server` / `llama-bench` 命令与 FastRPC 环境变量见[基准 §4/§6](../SM8850P_OFFLINE_BENCHMARKS.md)。

## 四、飞机/高铁上能做什么，以及怎么确认它真的离线可用

| 想做的事 | 断网方案 | 验收方法 | 来源 |
| --- | --- | --- | --- |
| 面对面中英双语字幕与翻译 | HoloVoice XR：VAD → 流式 ASR → 声纹 → HY-MT 子句翻译 → 空间锚定字幕 | 飞行模式 + 重启后说话即出双语字幕，无云端报错、无 SIGILL | [工作流 §3/§5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 离线问答、会议纪要、代码辅助 | 头显本地 Qwen2.5-3B，llama-server 监听 `127.0.0.1:8080` | 应用/浏览器调本地端口有回复；压测时 `MemAvailable` 仍高于模型 RSS 加 1.2 GB | [基准 §6.2](../SM8850P_OFFLINE_BENCHMARKS.md) |
| 7B–70B 模型、大型代码库 | Mac 跑 Ollama/MLX，USB-C 反向隧道映射 11434 | 头显访问 `127.0.0.1:11434` 能列出模型并对话 | [工作流 §2.3/§4.1](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 完整 VS Code 与多 Agent 编码 | Mac 跑 `code-server --bind-addr 127.0.0.1:8443 <项目目录>` + 隧道，头显空间浏览器打开 | 页面秒开、终端可用；配合 tmux/sshd 保活 | [工作流 §5.3](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 离线电影与 4K/空间视频 | Jellyfin（:8096 隧道）、WebDAV/SMB，或 exFAT SSD 直插头显 | 断网可播放、无登录墙；直插硬盘即读 | [工作流 §5.2](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 6 款空间应用与本地 Agent 服务 | `tunnel --profile all`：OpenLark、Persona、Buffin、NetSight MR、HoloVoice XR、GazeDrop XR | `tunnel --list` 端口齐全；各应用回环地址秒开 | [工作流 §4.1](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 全黑机舱内手势与 6DoF 追踪 | 拇指大 USB-C 850/940 nm 红外补光灯（940 nm 无红曝）照亮相机 | 「环境过暗」提示消失，裸手追踪恢复 | [工作流 §5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |

入座后先开 PICO **旅行模式**：抑制交通工具加减速/转弯的 IMU 漂移，防止虚拟多屏随车厢或机身漂移。[工作流 §5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)

## 五、没有路由器时，Mac 与头显直连的四种方式

| 方式 | 硬件 | 特点 | 注意事项 | 来源 |
| --- | --- | --- | --- | --- |
| USB-C ADB 隧道（首选） | 一根全功能数据线 | 约 1–2 ms 稳定，端口映射，与 Apple Watch 解锁 100% 兼容 | 只转发声明端口；拔线可能触发 USBFs Reverse 覆盖坑，见[排坑库](../PITFALLS_AND_HARDWARE_BUGS.md) | [工作流 §4.1](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| USB-C NCM/RNDIS 网络 | 一根全功能数据线 | 原生点对点 IP，支持 UDP/SMB/WebDAV/mDNS | 锁机固件可能隐藏 USB 共享开关，需实测 | [工作流 §4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 双 AX88179 千兆以太网 | 头显侧网卡 + Mac 侧转接 + 短网线 | 满速 1000 Mbps、<1 ms、零射频、完整组播 | 适合涉密/电磁静音现场与多设备演示 | [工作流 §4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| macOS 软 AP（AirgapAP） | 无额外线材 | 纯无线无绳 | 中断 Watch 解锁与 AirDrop；仅应急，优先用便携路由替代 | [工作流 §4.2](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |

## 六、登机前验收清单（逐项打勾，不过不登机）

- [ ] Mac 与头显同时开飞行模式，**完整重启头显**，确认重启后工具零网自愈。[工作流 §5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- [ ] `adb devices` 在线；`spacepro offline tunnel --profile all --mode adb` 后 `--list` 无残余冲突。[工作流 §4.1](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- [ ] HoloVoice 离线字幕全链路出字；Persona/Buffin/OpenLark/code-server/Jellyfin 回环秒开。[工作流 §3/§5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- [ ] 头显 `/sdcard/Models/SHA256SUMS.txt` 存在，文件字节数与脚本核验记录一致。[基准 §3](../SM8850P_OFFLINE_BENCHMARKS.md)
- [ ] 内存余量：`adb shell 'grep -E "^(MemTotal|MemAvailable|SwapFree):" /proc/meminfo'`；跑模型时 `MemAvailable` 至少留出模型 RSS 加 1.2 GB 缓冲。[基准 §2/§6](../SM8850P_OFFLINE_BENCHMARKS.md)
- [ ] 开发者 APK 仅含 `arm64-v8a`，`zipalign -c -P 16 4 app.apk` 通过；语音运行时 ≥ sherpa-onnx 2.0.3 / ONNX Runtime 1.24.4。[基准 §5](../SM8850P_OFFLINE_BENCHMARKS.md)
- [ ] 计算盒与充电宝均 ≤ 100 Wh、支持 45W+ PD；计算盒不塞密闭口袋。[工作流 §5.4](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)

## 深入阅读

仓库详细文档（本页是摘要，完整命令、报错与基准脚本以它们为准）：

- [离线 AI 与无路由 Air-Gap 工作流（完整版）](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- [SM8850P 离线硬件基准、内存预算与推理工程](../SM8850P_OFFLINE_BENCHMARKS.md)
- [硬件 / 音频 / 无线 / SDK 全量排坑库](../PITFALLS_AND_HARDWARE_BUGS.md)
- [零基础 Agent 一键配置手册](../AGENT_ONBOARDING_PLAYBOOK.md)
- [无线与网络持久化指南](../WIRELESS_AND_NETWORKING.md)
- [Mac 与 Apple Watch 解锁备忘](../MAC_WATCH_1PASSWORD_UNLOCK.md)
- [离线模型一键下载、校验与推送脚本](../../scripts/offline-llm-pack.sh)

上游项目与官方资料（链接于 2026-12-05 整理）：

- [sherpa-onnx 仓库](https://github.com/k2-fsa/sherpa-onnx) · [SM8850P SIGILL 问题 #3490](https://github.com/k2-fsa/sherpa-onnx/issues/3490)
- [llama.cpp](https://github.com/ggml-org/llama.cpp) · [Qualcomm FastRPC](https://github.com/qualcomm/fastrpc)
- [Ollama](https://ollama.com) · [Jellyfin](https://jellyfin.org) · [Piper TTS](https://github.com/rhasspy/piper) · [Kokoro TTS](https://github.com/hexgrad/kokoro)
- [PICO 开发者平台：安装并初始化 PICO CLI](https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/)
