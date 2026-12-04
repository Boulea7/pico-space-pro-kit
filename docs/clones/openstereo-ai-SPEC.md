# OpenStereo AI — OpenStereoPlayer v0.2 端侧实时 2D→3D 赛后路线规格（ROADMAP SPEC）

> 版本：v0.1-roadmap（2026-12-04）
> 状态：**赛后路线规格**。本文规划 v0.1 稳定之后的 OpenStereoPlayer v0.2（设备端更高质量深度模型 + 端侧实时 2D→3D）。它**不是 2026-12-19 中国区参赛交付物**，不进入 12-19 提交包，不占用第一波（WordSpace / TraceSpace / FocusSpace / Neon Coaster）冲刺人力。
> 归属：看板 W30 排名第 10 候选 `openstereo-ai`（`docs/clones/RANKING.md:47`，加权 3.60；D=5、X=5、L=5、P=5、E=1）；它是第 6 名 `openstereo-v01`（OpenStereoPlayer v0.1 全源立体片播放器，4.05，`RANKING.md:43`）的后续版本，**不是独立 App**。
> 目标平台：PICO Space Pro（型号 B3110 / SoC SM8850P / 平台 canoe / Android 16 SDK 36 / PICO OS 6.3.0），仅 arm64-v8a，全部原生库满足 16 KB（`0x4000`）ELF 对齐；PICO Spatial SDK 6.3.4。
> 规划仓库：`Boulea7/openstereo-xr`（**尚未建仓**；建仓、公开与签名发布需用户授权；仓名与「OpenStereo」名称的商标/同名核查列为 G0 决策门，见 §9）。看板内部代号 `depthray-open` 仅用于任务登记，不用于任何发布物。
> 许可基线：产品代码 Apache-2.0（或 MIT，建仓时定）；深度模型只进入 MIT / Apache-2.0 权重；GPL/AGPL/CC-BY-NC 代码与权重不进分发物；Qualcomm QNN/QAIRT 专有运行时以独立模块 + 目标码 + 许可声明方式隔离（§3.4）。
> 引用简写：`RK` = `docs/clones/RANKING.md`；`DC` = `docs/clones/DEPTHRAY_COMPARISON.md`；`D2D` = `docs/research/claude-sweep/depth-2d3d.md`；`BM` = `docs/SM8850P_OFFLINE_BENCHMARKS.md`；`OAW` = `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`；`PS` = `examples/stereo-viewer/`（视差放映室 Parallax Studio 0.3.0，kit MIT 示例）；`SML` = `examples/spatialml-litert/README.md`。外部 URL 访问/复核日期均为 2026-12-04，完整来源表见 D2D 与 DC 第 8 节。
> 数据纪律：凡未在本机 B3110 实跑的 SM8850P 性能数字，一律标「代理基准」或「待实测」；工期为干净室规划估算，以 §6 闸门实测校准；本文不编造帧率、功耗、温度数字。

---

## 1. 定位、边界与时间声明

### 1.1 一句话

OpenStereoPlayer v0.2 是 v0.1 全源立体播放器的**端侧 AI 转换引擎升级**：对普通单目 2D 视频/图片，在头显本地用宽松许可的轻量单目深度模型（首选 ZipDepth（MIT），高质量档 Depth Anything V2 Small / Depth Anything 3 Small（Apache-2.0））估计相对逆深度，经时域稳定与遮挡感知 DIBR 合成左右眼，以保守舒适视差送入 v0.1 同一播放、渲染、多窗与持久化体系；全程离线、无账号、无云端推理，并公开 SM8850P 深度基准与样片集。

### 1.2 与 v0.1 的版本边界

- **v0.1 不做 AI**：交付「现成立体片」全源播放——Media3 硬解、SBS/OU/TB/180/360/MV-HEVC 布局识别与拆半直显、字幕、SMB/WebDAV/DLNA/Jellyfin 源、NAS 向导、原创影院、多窗与差评验收（`RK:108-117`；DC 第 6 节映射表）。节奏：2026-12 下旬 Slice-0（2–3 周）→ 2027-02-01 前 v0.1 提交全球 Devpost → 随后 Vibe Lab / Early Access（`RK:207`；`docs/CONTESTS_AND_AWARDS.md:16`）。
- **v0.2 是 v0.1 内 `LayoutMode.MONO` 内容的可选「AI 转立体」策略**，复用 v0.1 的源、解码、音频、控制、字幕、按文件记忆、多窗壳、影院与发布工程；已是立体的布局（SBS/OU/TB/全景/MV-HEVC）**直通显示，绝不二次重投影**。PS 当前固定 `SideBySide` 会把真实 SBS 整片当单目再次重投影，是已记录的正确性隐患，v0.1 `os-layout` 已修，v0.2 不得回退（DC:81-82、DC:92）。
- **内核复用清单**：PS 的 `MonocularDepth.kt`（LiteRT GPU→XNNPACK→CPU 三级回退、同线程创建/调用/释放、设备测试记录后端与用时）、`StereoConverter.kt`（逐像素 DIBR、近处覆盖、遮挡补洞、Alpha 混合、2% 视差硬限、强度 0 归零同图测试）、`FrameDepth.kt`（帧缓存复用雏形）以 MIT 冻结快照 vendoring 进新仓 `os-core-depth` / `os-core-dibr`，保留版权声明；模型准备延续 `scripts/prepare_model.py` 的固定版本 + SHA-256 + 许可证随 APK + 离线构建做法（`examples/stereo-viewer/MODEL.md:7-9`；DC:90）。

### 1.3 时间声明（本文件最重要的边界）

- 今天 2026-12-04，距 PICO 中国区提交截止 **2026-12-19 09:00（UTC+8）** 还有 15 天（`docs/CONTESTS_AND_AWARDS.md:15`；`RK:190`）。**本路线全部产品工作在 12-19 之后启动**；12-19 前最多允许不占主力的基准脚本/文档准备，不建产品仓、不写产品代码、不安排挤占第一波的设备窗口。
- 全球 Devpost「Build with AI」赛区截止 **2027-02-01 12:00 PT**，v0.1 以该节点为目标（`docs/CONTESTS_AND_AWARDS.md:16`）。v0.2 的 4–8 周 SM8850P 技术验证最早在 v0.1 提交后（2027-02 起）启动，与 RK 第三波排程一致（`RK:215`）。
- §7 的 2027 Q2–Q3 里程碑是**规划估算而非承诺**；每个阶段设量化闸门（§6），闸门不过即降级、缩范围或重排。

### 1.4 非目标（v0.2 明确不做）

1. 不做云端/服务器深度推理，不依赖任何需网络或账号的 AI 服务（OAW 全离线原则；DC:55 隐私承诺）。
2. 不拷入 GPL-3.0 的 `Gilleece/moonlight-android-xr`、`NorthBoundWisdom/immivio`、`tB0nE/nightfall` 的任何 Kotlin/C/C++/GLSL 代码或着色器，不使用其派生权重；只按公开文档化的算法思路独立实现（`RK:232-234`；D2D:47）。
3. 不把 CC-BY-NC-4.0 的 Depth Anything V2 Base/Large/Giant、DA3 Large/Giant/Nested 权重放入可分发产品；不使用商用授权未明确的 Apple Depth Pro 权重（D2D:59-65；`RK:250`）。
4. 不把 PC 端 iw3 实时链路作为头显运行依赖；`spacepro stereo convert` 离线预处理是独立的第二条腿（§5.4）。
5. 不做 AI 游戏串流/2D 游戏实时立体化（另案「立体串流舱」，D2D 点子 4）；不做深度图驱动的 MR 场景理解反哺（D2D 点子 8，列 v0.3+ 探索）。
6. 不承诺 4K/120fps 端侧 AI 转换；高分辨率高质量需求走离线转换腿或后续硬件代际。

---

## 2. 证据基线：路线为什么成立

### 2.1 需求与竞品事实

- 榜单定位：`openstereo-ai` 为 RANKING 第 10（3.60），需求 D=5、差异化 X=5、许可 L=5、潜力 P=5，而 12-19 窗口把握 E=1、可行性 F=3；RANKING 给的处置是「L 级 3–6 月；先 4–8 周技术验证；v0.1 之后」（`RK:47`、`RK:143-149`）。
- AI 2D→3D 已是品类标配卖点：Depthray 以端侧转换为核心付费功能（PICO 中国区免费本体 + 解锁 CNY 59.9、114 评、推荐率 91%）；4XVR v2.1.4 首条更新即「增加 AI 3D 功能」；NEX Quest v1.8「Instant 3D」含浏览器视频实时转换；Thru3D 以 ¥19.9 主打转换；Depthray 110 条评论中 3D 质量主题约 31 条（`RK:145`；DC:31；D2D:148）。
- 质量标杆与空位：Depthray 转换口碑高于 ¥19.9 一档，但其模型停在 ZipDepth/MiDaS 一代、运行时仅 LiteRT GPU delegate（无 QNN/ORT/MNN）、APK 约 540 MB（其中 GeckoView `libxul.so` 约 154 MB、影院 atlas/HRTF 占大头）（DC:129-131；D2D:8、10、43）。开源侧最直接竞品 immivio 为 GPL-3.0、约 8★（`RK:146`、`RK:233`）。
- 可辩护差异不在「算法更神」，而在：干净许可 + 当代宽松模型可选 + SM8850P 公开基准 + 时序/遮挡工程 + 与 v0.1 一体的产品面 + 开放 CLI/离线工具链 + GazeDrop/NetSight/HoloVoice/PhotoSpace 矩阵联动（DC:254-261）。

### 2.2 自有骨架已验证的事实（PS 0.3.0）

- 真机后台 instrumentation（B3110）：480×270@24fps 原创运动样片，2.681 s 发布 62 帧（61 帧内容不同），相邻发布间隔中位 43.11 ms / P95 58.73 ms，按 61 个间隔计约 22.75 发布帧/s；每眼 384×216（余两帧 320×180）（DC:33、DC:92；`examples/stereo-viewer/README.md:45`）。
- 已实现并带测试：MiDaS v2.1 Small 256×256 FP16（权重 33,507,904 B，SHA-256 `bec9bce704789e50…` 固定校验）；LiteRT 1.4.2 GPU delegate → XNNPACK CPU → 内置 CPU 算子三级回退；自研 DIBR（逐像素重投影、z-buffer 近处覆盖、逆采样亚像素、遮挡空洞向相邻背景延伸、premultiplied-alpha）；最大视差硬限单眼画宽 2%（`amplitude = strength × width × 0.01`），强度 0 输出与原图逐像素相同（有单测）；`StereoImage(ImageBitmap, TextureLayout.SideBySide)` 系统分眼（`examples/stereo-viewer/MODEL.md:3-9`；DC:89-95）。
- 已记录缺口（v0.2 的工作清单）：CPU IntArray 逐像素 warp，无 GPU/时序；MiDaS 256 演示级精度且上游仓库 2025-08-25 归档；设备测试钩子记录 MiDaS GPU 单次推理 108–166 ms（口径含何阶段待统一复核）；未测合成器与佩戴融合；无 DataStore 持久化、无 Release/CI、无 30 分钟 soak（DC:92、DC:278-279；`examples/stereo-viewer/MODEL.md:12`）。

### 2.3 竞品技术栈的只读核对（干净室边界内）

- 对机上 Depthray APK 仅做 `adb pull` + zipfile 列目录/哈希/许可证文本核对，**未反编译业务代码**：4 个深度模型中 3 个与公开 GPL 同源仓 `Gilleece/moonlight-android-xr` 公开资产大小与 SHA-256 前缀完全一致——`zipdepth_512x288_fp16.tflite`（12,330,168 B，前缀 `677c7eec5c8e3b7f`）、`zipdepth_256_int8dr.tflite`（6,302,104 B，`f372bfabb6629d81`）、`midas_v21_small_256_fp16.tflite`（33,204,096 B，`79859ed7ad7bef11`）；运行时原生库只有 `libtensorflowlite_jni.so`（约 4.48 MB）与 `libtensorflowlite_gpu_jni.so`（约 2.59 MB）（D2D:8、36-43）。
- 工程判断：「LiteRT GPU + ZipDepth/MiDaS + 自研 DIBR」路线在同代 XR 设备上已被商业产品验证可行，v0.2 不需要赌未知技术；但 GPL 同源仓代码与着色器一行不拷，我们复用 MIT 权重、按 D2D §4 与 DC §2.4 记录的公开参数独立实现（D2D:47；DC:192）。
- Moonlight 公开的盲测/真机参数是重要设计输入（属文档化思路，非代码复制）：ZipDepth 512×288 在 Quest 3（XR2 Gen 2）LiteRT GPU 约 15 ms/张（空闲）/16 ms（串流负载），MiDaS 约 24 ms；warp 着色器 1080p 约 1.3 ms/帧、4K 约 4.7 ms；深度默认 20 张/s（XR2 Gen 1 为 12 张/s）、深度滞后画面约 50 ms；默认分离帧宽 0.6%（ZipDepth）/0.5%（MiDaS）为盲测选出；掉帧 governor 先减半深度率、再降显示刷新率，显示下限 72 Hz（D2D:14、20、273）。

### 2.4 目标设备硬件与内存基线（本机实测，BM/OAW）

- 算力：SM8850P 为 3nm 第三代 8 核 Oryon（CPU policy0 六核最高 3.63 GHz、policy6 两核最高 4.61 GHz）+ Adreno 840（OpenGL ES 3.2、Vulkan 1.4.0 `vulkan.compute`、`/vendor/lib64/libOpenCL.so` 在公共库白名单）+ Hexagon HTP NPU（`/dev/fastrpc-cdsp` 与 `libcdsprpc.so` 存在，权限 `crw-rw-r-- system:system`）；空间追踪/VST 由 PICO Luna 协处理器分担（BM:15、21-22；OAW:14）。
- 内存红线：`MemTotal = 15,770,192 kB`（15.0 GB）；Shared Space 活跃多窗实测 `MemAvailable` 约 4.25 GB（轻载桌面约 4.8 GB；独占 Full Space 清窗后约 5.5–6.0 GB）；安全 RSS 上限 Shared Space 单应用 2.5–3.0 GB、Full Space 4.5–5.0 GB；20 GB zRAM 不得作为强塞模型的依赖（换页会击穿 90 Hz 帧时间并触发 lmkd）（BM:19、31-56）。
- 存储：256 GB 版 UFS 总计 209 GB、可用约 183 GB；高频 mmap 热权重放 App 私有 `filesDir` 或内部 UFS，避开 `/sdcard` FUSE 开销（BM:20）。
- 两个已验证的工具链坑：① 内核 `CONFIG_ARM64_SME=y` 且 Android 16 收紧向量探测，ONNX Runtime ≤ 1.23.2 在本机初始化即 `SIGILL`，必须 ORT ≥ 1.24.4（HoloVoice 已用 sherpa-onnx 2.0.3 静态 AAR 验证，AAR 39,999,115 B、SHA-256 `7744a3a8f08f017d…`、内 `.so` 全部 16 KB 对齐）（BM:154-181）；② targetSdk 35/36 APK 直接 `dlopen("/vendor/lib64/libcdsprpc.so")` 被 linker namespace 拒绝，QNN context 二进制与 HTP 架构代际（v68/v73/v75/v79 或更新）绑定，而本机 HTP 代际未从只读属性确认（BM:117-143；D2D:253）。

---

## 3. 设备端更高质量深度模型：候选、许可、体积与预算

> 本节所有体积/许可/速度数字来自 D2D 第 2–3 节（2026-12-04 经 GitHub/HuggingFace API、QAI `perf.yaml`、本机 APK 哈希复算核验）；**SM8850P 本机推理数字尚不存在，代理基准一律不得当作验收值**（D2D:109、D2D:254）。

### 3.1 候选模型清单（按 v0.2 档位排序）

| 模型 | 参数 | 权重/资产体积（已核） | 许可（商用分发） | 典型输入 | 公开速度参考（硬件，非 B3110） | v0.2 角色 |
| --- | --- | --- | --- | --- | --- | --- |
| **ZipDepth Base**（含 NPU 友好头 `zipdepth_base_npu.pth`，去掉 `Unfold` 凸上采样） | **6.1M** | `zipdepth_base.pth` 27,298,978 B；`zipdepth_base_npu.pth` 27,295,474 B；公开导出 TFLite 512×288 FP16 **12,330,168 B**、256² INT8 **6,302,104 B**（SHA 前缀已独立复算） | **MIT**（代码+权重，官方 LICENSE 版权行 2026 Fabio Tosi；Depthray APK 内许可证文本可证） | 384 短边（32 对齐，可用 512/768）；移动端导出 512×288（16:9，像素量≈384²） | RTX 3090 384² 融合 FP16 3.2 ms（307 FPS）；Quest 3 LiteRT GPU 约 15 ms 空闲/16 ms 串流负载；SM8350 QNN A16W8 320² 约 33 ms、288² 约 26 ms、A8W8 256² 10–14 ms（质量差、闪烁） | **均衡档首选 + Alpha 唯一模型**；与竞品同代但我们用自导出、自校验、独立管线 |
| **MiDaS v2.1 Small** | 21M（QAI 配方标 16.6M） | TFLite FP16 33,204,096 B（Moonlight/Depthray 版）；PS 现用 litert-community 版 33,507,904 B（SHA `bec9bce7…`）；QAI float 63.2 MB / W8A8 权重 16.9 MB | **MIT**（Intel ISL）；EfficientNet-Lite3 主干 Apache-2.0；上游仓库 2025-08-25 归档但许可不变 | 256×256 | Quest 3 LiteRT GPU 约 24 ms；QAI NPU：XR2 Gen 2 FLOAT 5.0 ms / W8A8 1.4 ms；Galaxy S26 W8A8 0.5 ms | **极速/兜底档**与回退基线；PS 已跑通，保证任何后端失败时有可用质量 |
| **Depth Anything V2 Small** | 24.8M（QAI 配方 24.7M） | 官方 `.pth` 99,218,434 B（99.2 MB）；ONNX FP32 99.1 / FP16 49.6 / INT8-UINT8 27.3 / Q4F16 19.1 MB；QAI float 94.3 MB | **Small 代码与权重 Apache-2.0**；Base/Large/Giant 为 **CC-BY-NC-4.0**（禁止进分发物） | 官方 518；移动端常用 256/384/512 | QAI NPU 纯推理：Galaxy S26（最接近 SM8850P 代际的代理）TFLite FLOAT 16.0 ms / ONNX W8A16 11.9 ms / QNN W8A16 12.4 ms；Galaxy S25（SM8750 层级）20.8/14.5 ms；XR2 Gen 2 66.1/33.8 ms；8 Elite Gen6 QRD W8A16 9.5 ms | **高质量档首选**（NPU/W8A16）；GPU FP16 作无 NPU 时的高质量回退 |
| **Depth Anything 3 `DA3-SMALL`** | 官方表 0.08B；QAI 配方标 24.7M/94.3 MB（**身份不一致，待核**） | HF `model.safetensors` 137,248,940 B（137.2 MB） | **Apache-2.0**（SMALL/BASE/MONO/METRIC 系列；Large/Giant/Nested 为 CC-BY-NC） | 518² | QAI NPU：Galaxy S26 FLOAT 29.4 ms / ONNX 27.3 ms；S25 36.4 ms；XR2 Gen 2 98.8/88.3 ms | v0.2 后期高质量候选/对比项；M1 不接入，先核 checkpoint 身份与算子 |
| **Video Depth Anything Small** | 28.4M | `video_depth_anything_vits.pth` 116,440,756 B（116.4 MB） | **Small Apache-2.0**；Base/Large CC-BY-NC | 518（max_res 1280），32 帧时序块 | A100 1×32×518² Small FP16 7.5 ms/块（VRAM 6.8 GB）；流式缓存模式 ScanNet d1 0.926→0.836（质量下降） | **不进实时管线**；仅 `spacepro stereo convert` 离线时序预处理候选（§5.4） |
| 排除：DA V2 Base/Large/Giant、DA3 Large/Giant/Nested | 97.5M / 335.3M / 1.15B+ | DA V2 Base pth 389,961,218 B；Large 1,341,395,338 B；Depth Pro 权重 1,904,446,787 B | DA/DA3 大模型 **CC-BY-NC-4.0**；Apple Depth Pro 为 Apple 自定义许可、未明确授予商业使用权 | 518 / 2.25 MP | 仅 PC 级 | 只能在 Mac/PC 研究或离线转换（且 NC 权重产物不得进入开源/商业分发）；Depth Pro 商用前需法务确认（D2D:59-65、259） |
| 观察：`tB0nE/nightfall` 的 `edgepad` 上采样模型 | 约 12.3 MB TFLite | `edgepad_512x288_fp16.tflite` 12,341,140 B（Depthray APK 内，许可证文本称 MIT、派生自 ZipDepth） | 上游项目为 **GPL-3.0**；该模型 MIT 授权与 GPL 上游的关系**待核**（D2D:256） | 512×288 | 无独立基准 | **v0.2 不使用该权重**；颜色引导上采样我们自研 GLSL/Vulkan 实现（§4.3） |

来源：ZipDepth https://github.com/fabiotosi92/ZipDepth （论文 https://arxiv.org/abs/2607.08771 ）；DA V2 https://github.com/DepthAnything/Depth-Anything-V2 ；DA3 https://github.com/ByteDance-Seed/Depth-Anything-3 ；MiDaS https://github.com/isl-org/MiDaS ；QAI 基准 https://aihub.qualcomm.com/mobile/models/depth_anything_v2 、https://aihub.qualcomm.com/mobile/models/depth_anything_v3 、https://aihub.qualcomm.com/mobile/models/midas 与 `qualcomm/ai-hub-models` 的 `perf.yaml`；SM8350 QNN 移植 https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350 。

### 3.2 三档质量策略（会话前选模型，不做运行时热切换 delegate）

| 档位 | 模型/精度 | 首选后端 | 目标输入/输出 | 适用与降级 |
| --- | --- | --- | --- | --- |
| **极速 QUICK** | 自研色彩/纹理/位置快速估深（PS 已有无模型算法）或 MiDaS 256 INT8/CPU | CPU/XNNPACK 或 LiteRT CPU | 源降采样 ≤ 320 短边；深度率跟随显示 | 低电量/热态/无 GPU delegate 时的保底；不承诺电影质量 |
| **均衡 BALANCED**（默认） | ZipDepth 512×288 FP16（GPU）或 A16W8 320²（NPU） | LiteRT GPU 一阶段；ORT-QNN 二阶段 | 512×288 深度 → 渲染分辨率 warp | 对标/超越 Depthray 默认档（其默认即 ZipDepth 512×288 GPU）；Alpha/Beta 验收档 |
| **高质量 HIGH** | DA V2 Small 518 FP16（GPU）或 W8A16（NPU）；DA3-SMALL 待 G1 后评估 | ORT ≥1.24.4 + QNN EP 优先；LiteRT GPU 回退 | 518² 深度；1080p 源 warp | v0.2.0 差异化档；NPU 实测达标才开放；GPU 档若 P95 超预算则限制为「图片/暂停帧」或离线腿 |

设计约束（来自 D2D §4 与 DC §2.4）：深度模型输出是**相对逆深度**，不承诺米制；不同模型的视差变换公式与数值尺度不同（iw3 经验：ZoeD 与 Any-S 不可共用同一数值，D2D:136），因此每个模型在 `model-manifest` 中携带独立的视差标定系数与默认分离比例，不共用一套滑块映射。

### 3.3 许可与分发分轨（CI 门禁）

1. **主仓 `os-ai-api` / `os-ai-dibr` / `os-ai-pipeline` / `os-ai-depth-litert`**：自有 Kotlin/GLSL/Vulkan 代码 Apache-2.0；依赖 LiteRT（Apache-2.0）、AndroidX/Kotlin/Compose（Apache-2.0）、Media3（Apache-2.0）。
2. **模型资产与代码许可分开审计**：ZipDepth（MIT 代码+权重）、MiDaS（MIT）+ EfficientNet-Lite3（Apache-2.0）、DA V2 Small / DA3-SMALL / VDA Small（Apache-2.0）可随分发；每个模型在 `app/src/main/assets/model-licenses/` 放原始 LICENSE、出处 URL、版本/Commit、字节数与 SHA-256（延续 PS `ATTRIBUTION.txt` 范式，DC:164-170）。
3. **`os-ai-depth-qnn` 独立 Gradle 模块**：ONNX Runtime（MIT，立项时复核具体版本 LICENSE）+ Qualcomm QNN/QAIRT 运行时（Qualcomm AI Stack 专有许可：只能随应用以目标码分发、不得单独抽取再分发，`RK:251`）；`libQnn*.so` 打进该模块 `jniLibs/arm64-v8a` 并在 About/NOTICE 声明；若 G1 证明 APK 内 QNN 在锁机固件不可用，则该模块不进发布包，NPU 路线改评估 SML（§4.5）。
4. **禁止项**：GPL/AGPL 代码（moonlight-android-xr、nightfall、immivio、Alist 等）、CC-BY-NC 权重、Apple Depth Pro 权重、未核实授权的 edgepad；CI 增加 `verify-licenses.sh` 扫描依赖与 assets 清单，模型 SHA 与 manifest 不符即构建失败（DC:213、DC:271）。

---

## 4. SM8850P 推理预算与实时性目标

### 4.1 预算分解原则

端到端一帧的预算由五段组成，目标是**在 90 Hz 显示节拍（11.1 ms）内完成显示侧工作，同时让深度推理以独立速率异步运行**（深度不必与显示同帧，Moonlight 即深度 20 张/s、滞后约 50 ms 并按当前帧边缘重吸附，D2D:20）：

1. 解码：MediaCodec 硬解到 Surface/HardwareBuffer（v0.1 已有，AI 不增加解码负担）；
2. 帧降采样/归一化：GL/Vulkan 把解码纹理缩到模型输入（512×288 / 256² / 518²），零 Bitmap 拷贝；
3. 深度推理：GPU delegate 或 NPU EP，异步深度线程；
4. 后处理：时域低通 + 切镜重置 + 边缘保持/颜色引导上采样到渲染分辨率；
5. 双眼 gather warp + 合成：GLSL/Vulkan compute，输出左右眼纹理给渲染 sink。

### 4.2 代理基准与 B3110 预期（明确不是实测）

- 最接近 SM8850P 代际的公开代理是 QAI `perf.yaml` 的 Galaxy S26（2026 旗舰层级）与 Snapdragon 8 Elite 系列：DA V2 Small 518² NPU 纯推理 11.9–16.0 ms（W8A16/FLOAT）；但 SM8850P 与该代际的对应关系**无官方公开页面直接确认**，QAI 列表也尚无 SM8850P/B3110 条目（D2D:18、109；D2D 点子 7）。
- 同代 XR 设备代理（XR2 Gen 2 = Quest 3 / PICO 4 Ultra 同级）：ZipDepth 512×288 LiteRT GPU 15–16 ms；DA V2 Small 518 NPU 33.8 ms（W8A16）/66.1 ms（FLOAT）；MiDaS 256 W8A8 1.4 ms（D2D:14、18）。
- 老两代以上的 SM8350（Hexagon v68）ZipDepth QNN 量化表：A16W8 320² 约 33 ms、288² 约 26 ms；A8W8 虽 10–14 ms 但作者评价逐帧闪烁、质量差，**不采用 A8W8 作为默认档**（D2D:73-85）。
- PS 在 B3110 上的唯一本机深度计时钩子值为 MiDaS GPU 单次 108–166 ms，但口径（是否含首帧编译/预处理/复用）待统一复核，不能用于预算结论（DC:92；D2D:279）。
- 因此 §4.3 的目标值是**工程验收门**，不是性能承诺；M1 的第一件事就是用统一基准口径把代理数字替换为 B3110 实测 P50/P95。

### 4.3 实时性目标（分阶段闸门值）

| 阶段 | 源分辨率/帧率 | 模型档/后端 | 推理与深度率目标（规划值） | 端到端与渲染目标 | 稳定性门 |
| --- | --- | --- | --- | --- | --- |
| **M1 验证切片** | 480×270 / 24fps 样片 | ZipDepth 512×288 FP16 / LiteRT GPU | 单帧推理 P50 ≤ 25 ms（代理预期 15–16 ms）；输出完整深度图与计时 JSON | 能把深度接到 PS 式 `StereoImage` 出双眼；不要求实时 | 模型 SHA/许可台账齐；`spacepro depth bench` 首轮报告 |
| **M2 Alpha** | 480p / 24–30fps | ZipDepth 均衡 / LiteRT GPU | 深度率 ≥ 20 张/s（对齐 Moonlight 默认）；推理 P95 ≤ 50 ms | 端到端发布 ≥ 24 帧/s（PS 现状 22.75 发布帧/s 需提升）；warp 先 CPU/GL 口径记录 | 30 分钟 soak 无崩溃；强度归零同图单测通过 |
| **M3 Beta** | **1080p 源 / 30fps** | ZipDepth 512×288 / LiteRT GPU + GLSL gather warp | 深度率 20–30 张/s；warp 双眼合计 ≤ 3 ms@1080p（代理 1.3 ms/帧口径，待实测） | 播放显示节拍不丢合成帧；90 Hz 合成器无掉帧（governor 显示下限 72 Hz） | 主观评审矩阵 6 场景通过；30 min soak + 温度记录 |
| **M4 NPU** | 1080p / 30fps | ZipDepth A16W8 320–384² 或 DA V2 Small W8A16 518 / ORT-QNN | ZipDepth 深度率 30–60 张/s；DA-Small ≥ 30 张/s（代理 S26 11.9–16 ms 支持该目标，待实测） | 同 M3；NPU 与 GPU 档可会话前切换 | 量化 vs FP 数值偏差报告；60–120 min 热稳无降频掉帧 |
| **v0.2.0** | 1080p/30 主档；720p 兜底；4K 仅离线腿 | 三档 + 自动降级 | 均衡档全程 ≥ 20 深度张/s 且 P95 不触发 governor；高质量档 ≥ 30 张/s（NPU 达标才默认开放） | 30 分钟竞赛级 soak 零崩溃 + 长片（≥ 90 min）热测；佩戴 SSQ/舒适度评审 | 公开 B3110 基准报告 + 样片集；许可/零泄漏/16KB 门禁全绿 |

Governor 策略（独立于模型）：运行时统计深度帧间隔与端到端帧时间；掉帧时按 Moonlight 公开经验顺序降级——先把深度率目标减半（如 30→20→12 张/s），再把模型档从 HIGH 降 BALANCED/QUICK，最后才降显示刷新率且**下限 72 Hz**；任何降级在性能回执与 UI 状态中可见，不静默改变画质（D2D:20；DC:94）。

### 4.4 内存与体积预算（工程估算，待实测填值）

依据 BM §2 的红线（Shared Space 可用约 4.25 GB、安全 RSS 2.5–3.0 GB；Full Space 约 5.5–6.0 GB、安全 4.5–5.0 GB）：

| 项 | 磁盘/包体积（已核） | 运行期增量 RSS 预算（规划，待 androidTest 实测） |
| --- | --- | --- |
| ZipDepth FP16 512×288 | 12.33 MB（TFLite） | 权重 + GPU 委托缓冲，引擎增量目标 ≤ 300–500 MB |
| ZipDepth INT8 256 | 6.30 MB | ≤ 200–350 MB |
| MiDaS Small FP16 | 33.5 MB（PS 现包内） | ≤ 400 MB（含 LiteRT） |
| DA V2 Small ONNX FP16/INT8 | 49.6 / 27.3 MB | ORT + 激活，引擎增量目标 ≤ 600–900 MB |
| LiteRT 运行时 `.so` | DR APK 内 jni 库约 4.48 MB + GPU 2.59 MB（D2D:43） | 计入引擎预算 |
| ORT + QNN 运行时 | sherpa 静态 ORT AAR 38.1 MiB（含语音栈口径）；QNN `libQnn*.so` 体积待核 | `os-ai-depth-qnn` 模块总增量目标 ≤ 1.2 GB |
| 播放/合成/影院（v0.1）+ AI 引擎合计 | 模型默认内置基础档约 19 MB（ZipDepth 两版） | Shared Space 合计 RSS ≤ 2.5–3.0 GB；Full Space ≤ 4.5–5.0 GB；超限即禁止 HIGH 档并提示 |

APK 体积纪律（对标 Depthray 约 540 MB 的臃肿教训，DC:131）：基础档（ZipDepth FP16+INT8 ≈ 18.6 MB + MiDaS 已有 33.5 MB 视情况）随 APK 或首启校验；高质量 DA-Small/DA3 权重不进 APK，走模型清单校验 + GazeDrop/`spacepro depth models push` 推送到内部 UFS `/sdcard/Models/depth/`（参照 `scripts/offline-llm-pack.sh` 的 SHA 校验与 MemAvailable 预检模式，BM:77-99；OAW:107-117）。**权重绝不提交 Git**。

### 4.5 后端路线与取舍

1. **阶段一：LiteRT 1.4.x/2.x + GPU delegate（Adreno 840）**——与 PS、Depthray 同栈，零越权、无命名空间问题；风险是 GPU delegate 对 ZipDepth 图中 mean pool、`Unfold` 凸上采样、pixel shuffle 的算子支持缺陷，需用**我们自己的导出脚本**做图改写（mean pool→mean reduction、convex head 重述、pixel shuffle→单个 `DEPTH_TO_SPACE`）；Moonlight 的 `convert_zipdepth.py` 只作思路参考，不拷其 GPL 代码（D2D:71；DC:91）。
2. **阶段二：ONNX Runtime ≥ 1.24.4 + QNN EP/QAIRT**——复用 HoloVoice/sherpa-onnx 已验证的 ORT 版本与 16 KB 对齐经验（BM §5）；QAIRT `.so` 打进 APK 私有 `jniLibs`，按裸 soname `dlopen("libcdsprpc.so")` 走 SP-HAL 公共库，不硬编码 `/vendor/lib64` 绝对路径，设置 `ADSP_LIBRARY_PATH` 含 `nativeLibraryDir`（BM:140-143）；先在设备上确认 HTP 代际再编译/选择 context 二进制（D2D:253）。
3. **阶段三（探索，不承诺）：PICO SpatialML / SecureMR（`.tflite` + NPU QNN JIT）**——`examples/spatialml-litert/README.md:3` 记载 PICO OS 6 上 SpatialML 直接执行 `.tflite`、离线 QNN context 转换已弃用，并有 `com.pico.spatial.ml:securemr` / `readback` 的 `SharedMemory` 回读片段；但该通路文档面向透视相机 pipeline（SecureMR 沙箱），**能否消费 MediaCodec 解码的视频帧（非 VST 相机帧）待核**，列为 M4 的并行探针，不进入关键路径。
4. **兜底：XNNPACK/CPU 与 PS 三级回退**；Adreno OpenCL（`libOpenCL.so` 公共库）与 Vulkan 1.4 compute 作为 warp/后处理与潜在推理后端（BM:22、145-150）。
