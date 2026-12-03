# PICO Space Pro (`B3110` / `SM8850P`) 离线 AI 硬件基线、内存预算与推理工程基准

> **实机核验基线**：零售量产锁机版 **PICO Space Pro**（型号 `B3110` / 主板平台 `canoe` / Qualcomm **`SM8850P`** + **PICO Luna** 协处理器 / **Android 16 SDK 36** / Linux **`6.12.58-android16-6-maybe-dirty-4k`** / **PICO OS `6.3.0`** / 中国大陆 GMS-Free 固件）。  
> **配套一键打包与推送工具**：[`scripts/offline-llm-pack.sh`](../scripts/offline-llm-pack.sh)（自动下载、SHA-256 校验、缓存至 `~/.cache/spacepro-offline/`，并在完成剩余 UFS 空间与实时 `MemAvailable` 预检后推送至头显 `/sdcard/Models/`）。  
> **数据诚实声明**：本文严格区分 **① 真机 `B3110` 实测采集事实**（`/proc/meminfo`、`/proc/cpuinfo`、`/proc/config.gz`、`df -k`、`/dev/fastrpc*`、`/vendor/etc/public.libraries.txt`、文件字节数与 SHA-256）与 **② 工程估算预算与可复现基准命令**（第 6 节提供完整 `llama-bench` / `sherpa-onnx` 真机压测命令，不杜撰未经实跑的 tok/s 数字）。

---

## 1. 零售量产 `B3110` (`SM8850P`) 实测硬件与内核基线

以下全部指标均在未解锁 Bootloader 的量产 `B3110` 上通过 `spacepro offline probe` 与只读 ADB 实测确认：

| 类别 | 探针来源 | 量产 `B3110` 实测结果 | 离线 AI 工程含义 |
| :--- | :--- | :--- | :--- |
| **机型 / SoC / 平台** | `ro.product.model` / `ro.soc.model` / `ro.board.platform` | **`B3110`** / **`SM8850P`** / **`canoe`** | 3nm 第三代 8 核 Qualcomm Oryon + Adreno 840 GPU + Hexagon HTP NPU；空间追踪/透视由 **PICO Luna** 分担 |
| **系统与内核** | `ro.build.version.release` / `uname -r` | **Android 16 (SDK 36)** · **PICO OS `6.3.0`** · **`6.12.58-android16-6-maybe-dirty-4k`** | 虽当前镜像内核页为 4 KB，但 Android 16 / Vibe Lab / PICO Store 强校验 `arm64-v8a` ELF `PT_LOAD` **16 KB (`0x4000`)** 对齐 |
| **CPU 拓扑与主频** | `/sys/devices/system/cpu/cpufreq/policy*` | **8 核 Oryon**：`policy0`（CPU `0–5`，最高 **`3.63 GHz`** `3628800 kHz`）+ `policy6`（CPU `6–7`，最高 **`4.61 GHz`** `4608000 kHz`） | `llama.cpp` / ONNX 推理推荐 `-t 4`（最多 `4–6` 线程），务必为 90 Hz 空间合成器与音视频管线留出核心余量 |
| **ARM64 向量指令集** | `/proc/cpuinfo` + `/proc/config.gz` | `asimddp` (`dotprod`), `i8mm`, `bf16`, `sve`, `sve2`, `svei8mm`, `svebf16`, `fphp`, `asimdhp`；内核开启 **`CONFIG_ARM64_SVE=y`** 与 **`CONFIG_ARM64_SME=y`** | `i8mm` + `dotprod` + `sve2` 对 Q4/Int8 矩阵乘极友好；同时 **`CONFIG_ARM64_SME=y` + Android 16** 正是旧版 ONNX Runtime 触发 `SIGILL`（`#3490`）的直接背景（见第 5 节） |
| **物理内存与可用余量** | `/proc/meminfo` | **`MemTotal: 15,770,192 kB` (`15.0 GB` 可用)**；<br>**Shared Space 活跃多窗实测 `MemAvailable: ~4.25 GB`**（轻载桌面空闲约 `~4.80 GB`）；<br>`SwapTotal: 20.0 GB` (zRAM) | 16 GB LPDDR5X 扣除硬件保留后可用 `15.0 GB`；OS 6 合成器 + 感知常驻占 ~10.2–10.75 GB。**严禁**依赖 zRAM 强塞大模型（换页将击穿 90 Hz 帧时间并触发 `lmkd`） |
| **内部 UFS 存储** | `df -h /data /sdcard` | 分区总计 `209 GB`，已用 `26 GB`，**可用 `183 GB`**（256 GB 版）；<br>`/data` 挂载 `/dev/block/dm-58`，`/sdcard` 经 `/dev/fuse` | **分层策略**：`/sdcard/Models/` 适合统一缓存与跨 App 共享 Staging；高频 `mmap` 热权重可进一步放 App 私有 `filesDir` 或 `/data/local/tmp/` 绕开 FUSE 开销 |
| **Hexagon NPU / FastRPC** | `ls -laZ /dev/fastrpc*` + `/vendor/lib64/` | **`/dev/fastrpc-cdsp`**（`crw-rw-r-- system:system`, `u:object_r:vendor_qdsp_device:s0`）+ **`/vendor/lib64/libcdsprpc.so`**（`600 KB`, `same_process_hal_file`）+ `/vendor/lib64/libadsprpc.so` | 节点与用户态 SP-HAL 完整存在；`/vendor/etc/public.libraries.txt` 与 `/system/etc/public.libraries.txt` 均将其标注为 **`libcdsprpc.so nopreload`**（见第 4 节命名空间修复） |
| **GPU 计算后端** | `SurfaceFlinger` / `pm list features` / `/vendor/lib64/` | **Adreno 840** · OpenGL ES `3.2` · **Vulkan `1.4.0`**（`version=4210688` = `0x404000`, `vulkan.compute`, `level=1`）· **`/vendor/lib64/libOpenCL.so`**（已列于 `public.libraries.txt`） | `llama.cpp` 的 **Vulkan 1.4** 与 **Adreno OpenCL (`libOpenCL.so`)** 均可在锁机固件上零越权运行 |
| **无路由 USB-C 组网内核** | `zcat /proc/config.gz` | **`CONFIG_USB_CONFIGFS_NCM=y`**<br>**`CONFIG_USB_NET_AX88179_178A=m`** | 内核原生支持 USB-C NCM 点对点直连与 ASIX `AX88179` 千兆以太网网卡（无 Wi-Fi 涉密/航班场景零射频直连 Mac） |
| **外置视频与高速存储内核** | `zcat /proc/config.gz` | **`CONFIG_USB_VIDEO_CLASS=y`**<br>**`CONFIG_EXFAT_FS=y`** | 免驱接入 MS2130 USB 3.0 UVC 采集卡与 `RTL9210B` exFAT NVMe 冷备模型/离线影音库 |
| **GMS 状态** | `pm list packages com.google.android.gms` | **`0`（国行零售版无 GMS）** | Google ML Kit Translate 等 Play 服务离线必挂；全栈语音、翻译、LLM 必须 100% 开源自包含 |

---

## 2. 安全 XR 内存预算红线（`15.0 GB` 总内存 vs `~4.25 GB` Shared Space）

在普通手机上 16 GB RAM 可以轻松加载 7B/8B 量化模型；但在 **PICO Space Pro（PICO OS 6 Shared Space）** 下，系统需要同时维持双 4K 90 Hz Micro-OLED 合成、6DoF/手势/眼动协同管线、多窗口 Web/Compose 底座以及无线串流/后台守护（`tailcat`、`spacepro-sshd`）。实测在日常 Shared Space 多窗工作状态下，实时 **`MemAvailable` 仅约 `4.25 GB`**（轻载桌面空闲时约 `4.8 GB`）。

```mermaid
flowchart LR
    Total["16 GB LPDDR5X 物理内存\nMemTotal = 15.0 GB (15,770,192 kB)"]
    OS["PICO OS 6 合成器 + 感知 + 多窗底座\n常驻占用 ~10.2 - 10.75 GB"]
    Avail["实时 MemAvailable\nShared Space 活跃 ~4.25 GB\n(轻载空闲 ~4.80 GB)"]
    Safe["安全端侧 AI RSS 红线\nShared Space <= 2.5 - 3.0 GB\n(为系统留 >= 1.2 - 1.5 GB 缓冲)"]
    Danger["危险区 > 3.5 GB RSS\n触发 zRAM 抖动 / 90 Hz 掉帧 / lmkd 强杀守护"]

    Total --> OS
    Total --> Avail
    Avail --> Safe
    Avail -.-> Danger
```

### 2.1 分场景安全内存预算表

| 运行场景 | 实测 / 可用 `MemAvailable` | 单模型 / 组合安全 RSS 上限 | 推荐端侧方案 | 红线提示 |
| :--- | :---: | :---: | :--- | :--- |
| **Shared Space 活跃多窗**<br>（浏览器 + PICO Connect + 空间应用） | **`~4.25 GB`** | **`<= 2.5–3.0 GB`** | **`speech` 全套（~0.55 GB）+ `HY-MT1.5-1.8B Q4_K_M`（~1.5 GB）** 并跑（合计 `~2.1 GB`）；或单独运行 **`Qwen2.5-3B-Instruct Q4_K_M`（~2.5 GB）** | 切勿同时在本地常驻两套 GGUF；务必开启 `--cache-type-k q8_0 --cache-type-v q8_0` 并限制 `-c 2048` / `-c 4096` |
| **Shared Space 轻载 / 单应用** | `~4.8 GB` | `<= 3.2–3.5 GB` | `Qwen2.5-3B-Instruct Q4_K_M` + `speech` 全套，或 `Phi-4-mini-instruct` (3.8B Q4_K_M) | 保留至少 `1.2 GB` 给 90 Hz 合成器与 `adbd`/`tailcat` |
| **独占 Full Space**<br>（清理全部重窗口后） | `~5.5–6.0 GB` | `<= 4.5–5.0 GB` | `Phi-4-mini` (3.8B) 长上下文，或实验性短上下文 7B Q4（`-c 2048`） | 仍需警惕 Android 16 `lmkd` 与外置计算盒 390 g 散热风道 |
| **需要 `7B–70B` / 长代码库推理** | 不占头显 RAM | **`0 GB`（卸载至 Mac）** | `spacepro offline tunnel --ports 11434 --mode adb` 或无线 `ssh -R` 转发 Mac 侧 Ollama / MLX | 航班/高铁无网时用一根 USB-C 线即享 Mac 满血统一内存 |

> **关键细节（zRAM 假象与 `/sdcard` FUSE）**：`B3110` 虽配置了 `20 GB` zRAM Swap，但 LLM 解码对内存带宽极度敏感——一旦总工作集超过 `MemAvailable` 导致活跃权重页反复压缩/换页，解码速度会断崖暴跌并引起 90 Hz 空间画面卡顿。因此 `scripts/offline-llm-pack.sh --push` 严格以 **`/proc/meminfo` 的 `MemAvailable`**（而非 `MemTotal + SwapFree`）作为预检红线。

---

## 3. 已校验 100% 离线 GMS-Free 模型清单（对应 `offline-llm-pack.sh`）

所有资产均来自上游公开 Release / Hugging Face LFS，**精确字节数与 SHA-256 校验值均已实测核验**（全部 100% GMS-Free）：

| Profile | 资产文件 | 精确字节数（下载 / 推送） | 已核验 SHA-256（完整哈希见 `scripts/offline-llm-pack.sh`） | 估算运行期 RSS | 角色与备注 |
| :---: | :--- | :---: | :--- | :---: | :--- |
| `speech` | `ten-vad.onnx` | `332,211 B` (`0.32 MiB`) | `718cb7eef47e...21b486206` | `< 20 MB` | 主力毫秒级 VAD（256-sample hop），静音门控防 ASR 幻觉 |
| `speech` | `silero_vad_v5.onnx` | `2,313,101 B` (`2.21 MiB`) | `6b99cbfd3924...6acc274396` | `< 30 MB` | 备选 VAD（512-sample hop fallback） |
| `speech` | `sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-punct-int8-2026-06-05.tar.bz2` | `133,895,136 B` (`127.7 MiB`) / 解压 `161.5 MiB` | `fa5f63d618e5...fd8160bf74` | `~220 MB` | 1st-Pass 480 ms 流式中英双语 + 标点实时识别（`encoder.int8.onnx` + `decoder.onnx` + `joiner.int8.onnx` + `tokens.txt` + `bpe.model`） |
| `speech` | `sherpa-onnx-sense-voice-zh-en-ja-ko-yue-int8-2025-09-09.tar.bz2` | `165,783,878 B` (`158.1 MiB`) / 解压 `226.4 MiB` | `7305f7905bfc...b2162c8e63` | `~280 MB` | 2nd-Pass 句尾精修 + 中/英/日/韩/粤 5 语种识别（`model.int8.onnx` + `tokens.txt`） |
| `speech` | `3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx` | `28,281,165 B` (`27.0 MiB`) | `53cab20ba8f2...744a4574b` | `~60 MB` | 192 维双语声纹提取与说话人聚类（注意上游 Release Tag 拼写为 `speaker-recongition-models`） |
| `mt` | `HY-MT1.5-1.8B-Q4_K_M.gguf` (`tencent/HY-MT1.5-1.8B-GGUF`) | `1,133,080,512 B` (`1.06 GiB`) | `4383ac0c3c8e...896cc477c7` | **`~1.4–1.8 GB`** | 33 语种 + 方言极速离线翻译，替代国行不可用的 Google ML Kit Translate（与 `speech` 可同跑） |
| `llm-3b` | `qwen2.5-3b-instruct-q4_k_m.gguf` (`Qwen/Qwen2.5-3B-Instruct-GGUF`) | `2,104,932,768 B` (`1.96 GiB`) | `626b4a6678b8...0a9615c62d` | **`~2.3–2.8 GB`** | Shared Space 安全档 3B 离线指令大模型（`-c 4096` + `q8_0` KV） |
| `--with-aar` | `sherpa-onnx-static-link-onnxruntime-2.0.3.aar` (`v2.0.3`) | `39,999,115 B` (`38.1 MiB`) | `7744a3a8f08f...ef3a0b977b4` | — | Android 推理运行时（静态内嵌 ORT `>=1.24.4`，修复 `SIGILL`，16 KB ELF 对齐，仅保留主机 `runtime/` 编译使用） |

### 3.1 一键缓存、校验与推送命令

```bash
# 1. Dry-run 预览全部资产 URL、SHA-256、空间与 RAM 预检阈值（不落盘、不推送）
./scripts/offline-llm-pack.sh --profile all --dry-run --push

# 2. 仅下载并校验语音包（~315 MiB）+ 推送至头显 /sdcard/Models/speech/
./scripts/offline-llm-pack.sh --profile speech --push

# 3. 叠加离线实时翻译模型（HY-MT1.5-1.8B Q4_K_M，~1.06 GiB）
./scripts/offline-llm-pack.sh --profile mt --push

# 4. 叠加 Shared Space 安全档 3B 离线 LLM（Qwen2.5-3B-Instruct Q4_K_M，~1.96 GiB）
./scripts/offline-llm-pack.sh --profile llm-3b --push

# 5. 中国大陆网络可按需切换 Hugging Face 镜像，并强制执行严格 RAM 预检与远端 SHA-256 复验
HF_ENDPOINT=https://hf-mirror.com ./scripts/offline-llm-pack.sh --profile all --push --strict-ram --verify-remote
```

推送后的头显 `/sdcard/Models/` 目录结构清晰隔离：
- `/sdcard/Models/speech/{vad,asr,speaker}/`
- `/sdcard/Models/mt/HY-MT1.5-1.8B-Q4_K_M.gguf`
- `/sdcard/Models/llm-3b/qwen2.5-3b-instruct-q4_k_m.gguf`
- `/sdcard/Models/SHA256SUMS.txt`

---

## 4. `llama.cpp` Android 16 FastRPC Linker Namespace 隔离修复（`SM8850P`）

在量产 `B3110` 上实测可见：
- 设备节点：`/dev/fastrpc-cdsp`（`crw-rw-r-- system:system`, `u:object_r:vendor_qdsp_device:s0`）
- Vendor SP-HAL：`/vendor/lib64/libcdsprpc.so`（`same_process_hal_file`）与 `/vendor/lib64/libOpenCL.so`（`same_process_hal_file`）
- 公共库白名单：`/vendor/etc/public.libraries.txt` 与 `/system/etc/public.libraries.txt` 均显式声明 **`libcdsprpc.so nopreload`**，链接器策略位于 `/linkerconfig/ld.config.txt`。

### 4.1 典型故障现象与根因

在 Android 16（SDK 36）上通过 `ggml-hexagon` 调用 Hexagon HTP NPU 时，常见以下两类崩溃/失败：
1. **错误 A（`LD_LIBRARY_PATH` 污染破坏 `sphal` 命名空间）**：
   - 许多老教程会执行 `export LD_LIBRARY_PATH=/vendor/lib64:...` 试图同时加载 `libOpenCL.so` 与 `libcdsprpc.so`；
   - 在 Android 16 严格 Linker Namespace 隔离下，将 `/vendor/lib64` 全局注入 `LD_LIBRARY_PATH` 会使动态链接器在 `default` 命名空间直接加载 vendor 私有依赖，与 `sphal` 命名空间冲突，直接报：
     - `ggml-hex: FastRPC capability query failed (err 114)`
     - `ggml-hex: failed to open session : error 0x72`
2. **错误 B（APK 绝对路径 `dlopen` 被拦截或 DSP Skel 路径缺失）**：
   - `targetSdk 35/36` APK 直接 `dlopen("/vendor/lib64/libcdsprpc.so")` 会被命名空间规则拒绝（报 `library "/vendor/lib64/libcdsprpc.so" is not accessible for the namespace`），且 Hexagon CDSP 需要能定位匹配的 HTP 骨架库（如 `libggml-htp-v79.so` / `v75`）。

### 4.2 标准修复方案（按部署形态二选一）

#### 方案 A：原生 CLI / Termux / `/data/local/tmp` 洁净命名空间隔离（推荐）
1. **严禁将 `/vendor/lib64` 写入全局 `LD_LIBRARY_PATH`**；让 `libcdsprpc.so` 通过系统 SP-HAL 公共库机制（`dlopen("libcdsprpc.so")`）或独立本地目录解析；
2. 将 `llama.cpp` 自有动态库放在 `/data/local/tmp/llama/lib`，将 Hexagon HTP 骨架库（`libggml-htp-*.so`）放在 `/data/local/tmp/llama/dsp`；
3. 若需完全自包含用户态 FastRPC 桩（或 Termux 命名空间受限），把开源 [`qualcomm/fastrpc`](https://github.com/qualcomm/fastrpc) / QNN SDK 匹配的 `libcdsprpc.so` 放入私有 `lib/` 并隔离环境变量启动：

```bash
# 正确：LD_LIBRARY_PATH 仅包含本地 llama/lib，绝不混入 /vendor/lib64
LD_LIBRARY_PATH="/data/local/tmp/llama/lib" \
ADSP_LIBRARY_PATH="/data/local/tmp/llama/dsp;/vendor/dsp/cdsp;/system/lib/rfsa/adsp" \
CDSP_LIBRARY_PATH="/data/local/tmp/llama/dsp;/vendor/dsp/cdsp" \
GGML_HEXAGON_NDEV=1 \
/data/local/tmp/llama/bin/llama-server \
  -m /data/local/tmp/models/HY-MT1.5-1.8B-Q4_K_M.gguf \
  -dev HTP0 -ngl 99 \
  --host 127.0.0.1 --port 8080 -t 4 -c 2048 \
  --cache-type-k q8_0 --cache-type-v q8_0
```

#### 方案 B：Android APK 内嵌（Kotlin / JNI，`targetSdk 36`）
1. 所有 `.so` 仅打包 `arm64-v8a`，启用 `useLegacyPackaging = false` 并确保全部 `PT_LOAD` 满足 **16 KB (`0x4000`)** 页对齐；
2. 优先按裸 soname `dlopen("libcdsprpc.so", RTLD_NOW)` 命中 `/vendor/etc/public.libraries.txt` 的 SP-HAL 桥接（必要时使用 `android_dlopen_ext`），**不要**硬编码绝对路径 `/vendor/lib64/...`；
3. 将 `ADSP_LIBRARY_PATH` / `CDSP_LIBRARY_PATH` 设为 `applicationInfo.nativeLibraryDir + ";/vendor/dsp/cdsp;/system/lib/rfsa/adsp"`。

#### 方案 C：零售锁机 `/dev/fastrpc-cdsp` 权限/Unsigned PD 兜底（Vulkan 1.4 / OpenCL / Oryon CPU）
实测零售 `B3110` 上 `/dev/fastrpc-cdsp` 权限为 `crw-rw-r-- system:system`（`adb shell` 仅 `uid=2000`），且锁机固件的 SELinux 策略可能拦截未签名 Unsigned PD：
- 若在 `adb shell` 或普通 App 中遇到 `EACCES` / `0x72`，**无需折腾 root**，直接切至以下三条零越权稳定后端：
  1. **Vulkan 1.4 GPU (`ggml-vulkan`)**：`B3110` 原生支持 **Vulkan `1.4.0`** + `vulkan.compute`（Adreno 840），开箱可用且无 linker namespace 冲突；
  2. **Adreno 840 OpenCL (`ggml-opencl`)**：`/vendor/lib64/libOpenCL.so` 已列入系统 `public.libraries.txt`（SP-HAL），通过裸 soname `libOpenCL.so` 直接加载；
  3. **Armv9.2 Oryon CPU（`-t 4` + `i8mm`/`dotprod`/`bf16`）**：对 `1.8B–3B Q4_K_M` 无任何驱动依赖，稳定性最高。

---

## 5. `sherpa-onnx v2.0.3`（ORT `>=1.24.4`）`SIGILL` 崩溃根因与修复

### 5.1 为什么在 `B3110` (`SM8850P`) 上必撞 `SIGILL`

- **实机现象**：任何集成旧版 `sherpa-onnx`（内嵌 ONNX Runtime `<= 1.23.2`）的 Android APK，在 Space Pro 上刚初始化 VAD / ASR / 声纹 / TTS Session 即触发 **`SIGILL`（Signal 4: Illegal Instruction）** 秒退。
- **硬件与系统根因（上游 [`k2-fsa/sherpa-onnx#3490`](https://github.com/k2-fsa/sherpa-onnx/issues/3490)）**：
  1. 我们在实机 `B3110` 的 `/proc/config.gz` 中已直接核验到 **`CONFIG_ARM64_SME=y`** 且 SoC 为第三代 Oryon（`SM8850P` / Snapdragon 8 Elite 家族）；
  2. Android 16 进一步收紧了非特权进程读取底层硬件属性与向量扩展探测的行为，导致旧版 `libonnxruntime.so`（`<= 1.23.2`）在 `SM8850P` 上错误分派了运行时不可用的 SME1/SME2 向量指令路径，直接由 CPU 抛出 `SIGILL`。

### 5.2 已实机验证的唯一稳妥修复方案

1. **锁定运行时版本**：必须使用 **ONNX Runtime `>= 1.24.4`**；对 `sherpa-onnx` 直接采用官方静态链接包 **`sherpa-onnx-static-link-onnxruntime-2.0.3.aar`**（`v2.0.3`）：
   - 文件大小：`39,999,115` 字节（`38.15 MiB`）
   - 已核验 SHA-256：`7744a3a8f08f017d59c2d8ed8d9b700345561f5abe9f4e06dc6eaef3a0b977b4`
   - 可通过 `./scripts/offline-llm-pack.sh --profile speech --with-aar` 一键拉取并自动校验至 `~/.cache/spacepro-offline/runtime/`；
2. **Gradle 强制 16 KB ELF 页对齐与单 ABI**：
   ```kotlin
   android {
       defaultConfig {
           ndk { abiFilters += listOf("arm64-v8a") }
       }
       packaging {
           jniLibs { useLegacyPackaging = false }
       }
   }
   ```
   已实机/字节码核验该 `v2.0.3` AAR 内 `arm64-v8a` `.so` 全部满足 `PT_LOAD = 0x4000`（16 KB 对齐），可通过 `spacepro offline sideload` 与 `zipalign -c -P 16 4` 预检。
3. **面对面双语字幕采集源铁律**：搭配 `AudioRecord` 16 kHz PCM16 时优先选 `AudioSource.UNPROCESSED`（备选 `CAMCORDER`），并在前台服务声明 `FOREGROUND_SERVICE_MICROPHONE`，防止 `VOICE_COMMUNICATION` 波束成形把对面说话者人声当作环境噪声消除。

---

## 6. 可复现真机基准测试指南（`llama-bench` 与存储/热稳检查）

> 为避免把单次冷机峰值误当成可持续吞吐，建议按以下固定脚本在真机 `B3110` 上记录 **冷启动前 30 秒** 与 **5 分钟稳态（带散热风道检查）** 两套指标，并注意 **不要把 390 g 外置计算盒放进密闭口袋**（避免风道受阻触发过热降频）。

### 6.1 `llama-bench` 端侧可复现压测命令（CPU / Vulkan / OpenCL / FastRPC 对照）

```bash
# 1. 将已推送至 /sdcard/Models/ 的热模型复制到 /data/local/tmp/models/（避开 /dev/fuse mmap 开销）
adb shell 'mkdir -p /data/local/tmp/models && cp /sdcard/Models/mt/HY-MT1.5-1.8B-Q4_K_M.gguf /data/local/tmp/models/'

# 2. 记录压测前内存与计算盒温度基线
adb shell 'grep -E "^(MemTotal|MemAvailable|SwapFree):" /proc/meminfo; cat /sys/class/thermal/thermal_zone*/type | head -n 5'

# 3. CPU 后端基准（Oryon 4 线程，保留其余核心给 90 Hz 空间合成）
adb shell 'LD_LIBRARY_PATH=/data/local/tmp/llama/lib \
  /data/local/tmp/llama/bin/llama-bench \
    -m /data/local/tmp/models/HY-MT1.5-1.8B-Q4_K_M.gguf \
    -t 4 -p 256,512 -n 128 -r 3 -ngl 0'

# 4. Vulkan 1.4 / Adreno 840 GPU 后端基准（若编译启用 -DGGML_VULKAN=ON）
adb shell 'LD_LIBRARY_PATH=/data/local/tmp/llama/lib \
  /data/local/tmp/llama/bin/llama-bench \
    -m /data/local/tmp/models/HY-MT1.5-1.8B-Q4_K_M.gguf \
    -t 4 -p 256,512 -n 128 -r 3 -ngl 99'

# 5. FastRPC Hexagon HTP 后端基准（洁净命名空间，切勿把 /vendor/lib64 加入 LD_LIBRARY_PATH）
adb shell 'LD_LIBRARY_PATH=/data/local/tmp/llama/lib \
  ADSP_LIBRARY_PATH="/data/local/tmp/llama/dsp;/vendor/dsp/cdsp;/system/lib/rfsa/adsp" \
  CDSP_LIBRARY_PATH="/data/local/tmp/llama/dsp;/vendor/dsp/cdsp" \
  GGML_HEXAGON_NDEV=1 \
  /data/local/tmp/llama/bin/llama-bench \
    -m /data/local/tmp/models/HY-MT1.5-1.8B-Q4_K_M.gguf \
    -dev HTP0 -ngl 99 -p 256,512 -n 128 -r 3'
```

### 6.2 压测结果记录模板（填入实机采集值）

| 模型 | 后端 | 线程 / `-ngl` | Prompt (`pp512`, tok/s) | Gen (`tg128`, tok/s) | 峰值 RSS (MiB) | 压测中 `MemAvailable` (MiB) | 90 Hz 空间合成掉帧？ |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| `HY-MT1.5-1.8B Q4_K_M` | Oryon CPU | `-t 4 -ngl 0` | _待真机 `llama-bench` 实测_ | _待真机实测_ | 预估 `~1500` | 需 `>= 2200` | — |
| `HY-MT1.5-1.8B Q4_K_M` | Vulkan 1.4 / OpenCL | `-t 4 -ngl 99` | _待真机 `llama-bench` 实测_ | _待真机实测_ | 预估 `~1700` | 需 `>= 2200` | — |
| `Qwen2.5-3B-Instruct Q4_K_M` | Oryon CPU | `-t 4 -ngl 0` | _待真机 `llama-bench` 实测_ | _待真机实测_ | 预估 `~2500` | 需 `>= 3000` | — |
| `Qwen2.5-3B-Instruct Q4_K_M` | Vulkan 1.4 / OpenCL | `-t 4 -ngl 99` | _待真机 `llama-bench` 实测_ | _待真机实测_ | 预估 `~2800` | 需 `>= 3000` | — |
| `sherpa-onnx v2.0.3` 语音全栈 | ORT `>=1.24.4` CPU | `2–4` threads | RTF `< 0.3` 目标（480 ms 帧块） | 实时流式 | 预估 `~550` | 需 `>= 1200` | 无 `SIGILL` |

---

## 延伸阅读

- 纯离线 AI / 无路由传输 / 航班 Travel Mode 全流程：[`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- 硬件/系统/音频/SDK 全量排坑库：[`docs/PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)
- 自动化离线模型下载、校验与推送脚本：[`scripts/offline-llm-pack.sh`](../scripts/offline-llm-pack.sh)
