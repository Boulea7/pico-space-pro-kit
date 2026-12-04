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

- 真机后台 instrumentation（B3110）：480×270@24fps 原创运动样片，2.681 s 发布 62 帧（61 帧内容不同），相邻发布间隔中位 43.11 ms / P95 58.73 ms，按 61 个间隔计约 22.75 发布帧/s；每眼 384×216（余两帧 320×180）（DC:33、DC:92、DC:278；原始真机记录见 `examples/stereo-viewer/README.md`，其行号随 PS 0.3.0 改版漂移，DC:278 注明该组数据采自 0.2.1 控制器版 README）。
- 已实现并带测试：MiDaS v2.1 Small 256×256 FP16（权重 33,507,904 B，SHA-256 `bec9bce704789e50…` 固定校验）；LiteRT 1.4.2 GPU delegate → XNNPACK CPU → 内置 CPU 算子三级回退；自研 DIBR（逐像素重投影、z-buffer 近处覆盖、逆采样亚像素、遮挡空洞向相邻背景延伸、premultiplied-alpha）；最大视差硬限单眼画宽 2%（`amplitude = strength × width × 0.01`），强度 0 输出与原图逐像素相同（有单测）；`StereoImage(ImageBitmap, TextureLayout.SideBySide)` 系统分眼（`examples/stereo-viewer/MODEL.md:3-9`；DC:89-95）。
- 已记录缺口（v0.2 的工作清单）：CPU IntArray 逐像素 warp，无 GPU/时序；MiDaS 256 演示级精度且上游仓库 2025-08-25 归档；设备测试钩子记录 MiDaS GPU 单次推理 108–166 ms（口径含何阶段待统一复核）；未测合成器与佩戴融合；无 DataStore 持久化、无 Release/CI、无 30 分钟 soak（DC:92、DC:278-279；`examples/stereo-viewer/MODEL.md:12`）。

### 2.3 竞品技术栈的只读核对（干净室边界内）

- 对机上 Depthray APK 仅做 `adb pull` + zipfile 列目录/哈希/许可证文本核对，**未反编译业务代码**：4 个深度模型中 3 个与公开 GPL 同源仓 `Gilleece/moonlight-android-xr` 公开资产大小与 SHA-256 前缀完全一致——`zipdepth_512x288_fp16.tflite`（12,330,168 B，前缀 `677c7eec5c8e3b7f`）、`zipdepth_256_int8dr.tflite`（6,302,104 B，`f372bfabb6629d81`）、`midas_v21_small_256_fp16.tflite`（33,204,096 B，`79859ed7ad7bef11`）；运行时原生库只有 `libtensorflowlite_jni.so`（约 4.48 MB）与 `libtensorflowlite_gpu_jni.so`（约 2.59 MB）（D2D:8、36-43）。
- 工程判断：「LiteRT GPU + ZipDepth/MiDaS + 自研 DIBR」路线在同代 XR 设备上已被商业产品验证可行，v0.2 不需要赌未知技术；但 GPL 同源仓代码与着色器一行不拷，我们复用 MIT 权重、按 D2D §4 与 DC §2.4 记录的公开参数独立实现（D2D:47；DC:192）。
- Moonlight 公开的盲测/真机参数是重要设计输入（属文档化思路，非代码复制）：ZipDepth 512×288 在 Quest 3（XR2 Gen 2）LiteRT GPU 约 15 ms/张（空闲）/16 ms（串流负载），MiDaS 约 24 ms；warp 着色器 1080p 约 1.3 ms/帧、4K 约 4.7 ms；深度默认 20 张/s（XR2 Gen 1 为 12 张/s）、深度滞后画面约 50 ms；默认分离帧宽 0.6%（ZipDepth）/0.5%（MiDaS）为盲测选出；掉帧 governor 先减半深度率、再降显示刷新率，显示下限 72 Hz（D2D:14、20、273）。

### 2.4 目标设备硬件与内存基线（本机实测，BM/OAW）

- 算力：SM8850P 为 3nm 第三代 8 核 Oryon（CPU policy0 六核最高 3.63 GHz、policy6 两核最高 4.61 GHz）+ Adreno 840（OpenGL ES 3.2、Vulkan 1.4.0 `vulkan.compute`、`/vendor/lib64/libOpenCL.so` 在公共库白名单）+ Hexagon HTP NPU（`/dev/fastrpc-cdsp` 与 `libcdsprpc.so` 存在，权限 `crw-rw-r-- system:system`）；空间追踪/VST 由 PICO Luna 协处理器分担（BM:15、17、21-22；OAW:14）。
- 内存红线：`MemTotal = 15,770,192 kB`（15.0 GB）；Shared Space 活跃多窗实测 `MemAvailable` 约 4.25 GB（轻载桌面约 4.8 GB；独占 Full Space 清窗后约 5.5–6.0 GB）；安全 RSS 上限 Shared Space 单应用 2.5–3.0 GB、Full Space 4.5–5.0 GB；20 GB zRAM 不得作为强塞模型的依赖（换页会击穿 90 Hz 帧时间并触发 lmkd）（BM:19、31-56）。
- 存储：256 GB 版 UFS 总计 209 GB、可用约 183 GB；高频 mmap 热权重放 App 私有 `filesDir` 或内部 UFS，避开 `/sdcard` FUSE 开销（BM:20）。
- 两个已验证的工具链坑：① 内核 `CONFIG_ARM64_SME=y` 且 Android 16 收紧向量探测，ONNX Runtime ≤ 1.23.2 在本机初始化即 `SIGILL`，必须 ORT ≥ 1.24.4（HoloVoice 已用 sherpa-onnx 2.0.3 静态 AAR 验证，AAR 39,999,115 B、SHA-256 `7744a3a8f08f017d…`、内 `.so` 全部 16 KB 对齐）（BM:154-181）；② targetSdk 35/36 APK 直接 `dlopen("/vendor/lib64/libcdsprpc.so")` 被 linker namespace 拒绝，QNN context 二进制与 HTP 架构代际（v68/v73/v75/v79 或更新）绑定，而本机 HTP 代际未从只读属性确认（BM:117-143；D2D:253）。

---

## 3. 设备端更高质量深度模型：候选、许可、体积与预算

> 本节所有体积/许可/速度数字来自 D2D 第 2–3 节（2026-12-04 经 GitHub/HuggingFace API、QAI `perf.yaml`、本机 APK 哈希复算核验）；**SM8850P 本机推理数字尚不存在，代理基准一律不得当作验收值**（D2D:109、D2D:254）。

### 3.1 候选模型清单（按 v0.2 档位排序）

| 模型 | 参数 | 权重/资产体积（已核） | 许可（商用分发） | 典型输入 | 公开速度参考（硬件，非 B3110） | v0.2 角色 |
| --- | --- | --- | --- | --- | --- | --- |
| **ZipDepth Base**（含 NPU 友好头 `zipdepth_base_npu.pth`，去掉 `Unfold` 凸上采样） | **6.1M** | `zipdepth_base.pth` 27,298,978 B；`zipdepth_base_npu.pth` 27,295,474 B；公开导出 TFLite 512×288 FP16 **12,330,168 B**、256² INT8 **6,302,104 B**（SHA 前缀已独立复算） | **MIT**（代码+权重，官方 LICENSE 版权行 2026、作者署名以仓库 LICENSE 原文为准；Depthray APK 内许可证文本可证） | 384 短边（32 对齐，可用 512/768）；移动端导出 512×288（16:9，像素量≈384²） | RTX 3090 384² 融合 FP16 3.2 ms（307 FPS）；Quest 3 LiteRT GPU 约 15 ms 空闲/16 ms 串流负载；SM8350 QNN A16W8 320² 约 33 ms、288² 约 26 ms、A8W8 256² 10–14 ms（质量差、闪烁） | **均衡档首选 + Alpha 唯一模型**；与竞品同代但我们用自导出、自校验、独立管线 |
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

---

## 5. 与 v0.1 的接口契约（v0.2 不另起 App）

### 5.1 仓库模块划分（在 `Boulea7/openstereo-xr` 单仓内按 Gradle 模块隔离）

| 模块 | 归属版本 | 职责 | 关键基线/来源 |
| --- | --- | --- | --- |
| `os-app` | v0.1 | Application、Spatial Compose 多窗壳、导航、i18n、R1001/16KB/CI/签名 | WordSpace/TraceSpace SPEC 的 SpacePanel 壳范式；kit 工具链 |
| `os-player` | v0.1 | Media3/MediaCodec 硬解、Surface、音频时钟/焦点、TrackSelector、倍速/seek/列表 | DC 第 6 节 `os-player` 行；PS `MovieAudio.kt` 经验 |
| `os-layout` | v0.1 | `LayoutMode{MONO,SBS_HALF,SBS_FULL,TB,OU,PANO_180,PANO_360,MVHEVC}` 识别、按文件记忆、SBS/OU 拆半直显 | DC:81；官方 SpatialVideo 样例 Apache-2.0 |
| `os-persistence` | v0.1 | DataStore + 按 URI 的 `MediaProfile`、持久化 URI 授权、进度记忆 | DC:105 |
| `os-subtitle` / `os-cinema` / `os-source-*` | v0.1 | 字幕层（不 warp）、原创影院、SMB/WebDAV/DLNA/Jellyfin/GazeDrop 集成 | DC 第 6 节 |
| **`os-ai-api`** | **v0.2** | 接口与数据契约：`DepthEstimator`、`MonoToStereoPipeline`、`StereoParams`、`AiPipelineStats`、模型清单 | 本文 §5.2 |
| **`os-ai-depth-litert`** | **v0.2** | LiteRT 后端、ZipDepth/MiDaS/DA-Small TFLite 加载、三级回退、模型 manifest/SHA 校验 | vendoring PS `MonocularDepth.kt`（MIT） |
| **`os-ai-depth-qnn`** | **v0.2（可选模块）** | ORT ≥1.24.4 + QNN EP、QAIRT `.so`、HTP context、量化模型 | BM §4–5；D2D §3.2 |
| **`os-ai-dibr`** | **v0.2** | 时域滤波/切镜重置、引导上采样、遮挡感知 gather warp（GLSL→Vulkan compute）、视差参数 | 独立实现；参数参考 D2D §4 公开经验 |
| **`os-ai-pipeline`** | **v0.2** | 帧 tap、异步深度线程、最新帧邮箱、governor、编排与性能回执 | PS `ViewerController` 节拍/丢帧语义 |
| **`os-bench`** | **v0.2** | androidTest 基准钩子、JSON 报告（后端/P50/P95/深度率/warp ms/丢帧/温度） | PS `DeviceMediaTest.kt` 钩子；BM §6 模板 |

依赖方向单向：`os-app → os-player/os-layout/os-persistence`（v0.1 内核）与 `os-app → os-ai-pipeline → os-ai-api`；`os-ai-depth-litert`/`os-ai-depth-qnn`/`os-ai-dibr` 只依赖 `os-ai-api`。**v0.1 模块不允许反向 import v0.2 实现**；AI 能力通过 `os-ai-api` 的接口在应用组装层注入，缺模块/模型/后端时 v0.1 行为与今天完全一致（AI 开关默认关）。

### 5.2 核心契约（Kotlin 草案，实现时以代码评审为准）

```kotlin
// os-ai-api：v0.1 播放内核与 v0.2 AI 引擎之间的唯一契约面
enum class AiModelId {
    ZIPDEPTH_512X288_FP16, ZIPDEPTH_256_INT8, MIDAS_SMALL_256_FP16,
    DAV2_SMALL_518_FP16, DAV2_SMALL_518_W8A16, DA3_SMALL_518 // DA3 待 G1 后启用
}
enum class DepthBackend { LITERT_GPU, LITERT_CPU_XNNPACK, ORT_QNN_HTP, SPATIALML_NPU, CPU }
enum class QualityTier { QUICK, BALANCED, HIGH }

data class DepthMap(
    val width: Int, val height: Int,
    val relativeInverseDepth: FloatArray, // 相对逆深度，不承诺米制；每模型独立标定系数
    val ptsNs: Long, val producedAtNs: Long,
    val model: AiModelId, val backend: DepthBackend, val inferMs: Long)

interface DepthEstimator : AutoCloseable {
    val model: AiModelId; val backend: DepthBackend
    suspend fun warmup()
    /** 输入已由管线降采样/归一化到模型尺寸；推理器同线程创建/调用/释放（PS 经验） */
    fun estimate(input: DepthInputFrame): DepthMap
}

data class StereoParams(
    val enabled: Boolean = false,          // 默认 false：v0.1 原行为
    val tier: QualityTier = QualityTier.BALANCED,
    val model: AiModelId = AiModelId.ZIPDEPTH_512X288_FP16,
    val separationFraction: Float = 0.0055f, // 默认帧宽 0.55%（盲测区间 0.5–0.6%，D2D:20）
    val convergence: Float = 0.5f,           // 出屏量独立滑块（与景深强度分离）
    val eyeSwap: Boolean = false,            // 与 v0.1 眼序交换同一语义、按文件记忆
    val temporalSmooth: Boolean = true)

data class AiPipelineStats(
    val depthFps: Double, val inferP50Ms: Long, val inferP95Ms: Long,
    val warpMs: Double, val droppedFrames: Long, val backend: DepthBackend,
    val model: AiModelId, val thermalZoneCelsius: Int?)

interface MonoToStereoPipeline {
    /** v0.1 os-player 把解码帧 tap 到这里；返回供同一渲染 sink 使用的左右眼纹理/帧 */
    fun attachFrameTap(): Surface
    fun setParams(p: StereoParams)
    fun stats(): kotlinx.coroutines.flow.Flow<AiPipelineStats>
    suspend fun shutdown()
}
```

**与 v0.1 渲染 sink 的对接规则**：v0.1 的渲染层只消费统一的 `StereoFrame(left, right, layout)`；布局直通路径由 `os-layout` 把 SBS/OU 拆半后产出该类型，AI 路径由 `MonoToStereoPipeline` warp 后产出同一类型——渲染、眼序交换、`StereoImage`/OpenXR layer、控制栏完全不感知帧来源。两条渲染适配器分阶段：R1（M1–M3）warp 结果经 `ImageReader`/`ImageBitmap` 送 Spatial SDK `StereoImage(TextureLayout.SideBySide)`，与 PS 同路径，先验证正确性与性能；R2（M4+）评估 `examples/openxr-native` 的原生 OpenXR/Vulkan per-eye layer 零拷贝路径（获得真正 6DoF 运动视差），作为可选升级，不阻塞 Alpha（DC:96）。

### 5.3 持久化、UI 与特性开关接口

- **按文件 profile 扩展（向后兼容）**：v0.1 的 `MediaProfile`（`layout / eyeSwap / strength / position / muted`，DataStore 按 content URI 键控）增加可空字段 `ai: StereoParams?`；`null` 或 `enabled=false` 时走 v0.1 直通路径。AI 参数（档位/模型/视差/出屏/眼序/时序）与布局参数同属一个 URI profile，换片不串设置；全局默认（默认保守视差 0.55%、BALANCED）存全局设置。PS 当前「无 DataStore、进程死亡设置全丢」的缺口在 v0.1 已补，v0.2 只加字段不改存储格式（DC:105、DC:219）。
- **UI 接口**：v0.1 设置副窗已有「立体布局 / 眼序 / 强度」一节；v0.2 在其下新增「AI 2D→3D」分组：开关、三档选择、模型/后端只读回执、「景深强度」与「出屏量」两个独立滑块（60 dp 热区、实时预览、归零=原图）、时序稳定开关、性能回执行（深度率/P95/后端/温度）。AI 面板是 `os-app` 内的独立 Composable，通过 `os-ai-api` 接口取状态；AI 模块未打包或模型缺失时整组隐藏或显示「模型未就绪 + 获取指引」，**不得出现点了无反应的死控件**（TraceSpace SPEC 的状态完整性原则）。
- **能力探测与降级**：启动/会话前 `AiCapabilityProbe` 依次检查：后端可用性（LiteRT GPU delegate 首帧 dispatch 失败可运行时降级，PS 已有此语义）、模型资产 SHA 校验、内存余量（读 `/proc/meminfo` MemAvailable，低于 §4.4 预算阈值则禁用 HIGH）、热状态（thermal zone 可读时）。探测结果写入 `AiPipelineStats.backend` 与设置页；会话开始前选定模型（与 Moonlight 一致，避免运行时切换 delegate 状态，D2D:121）。
- **字幕/UI 分层契约**：v0.1 字幕由独立 Compose/原生字幕层合成，**不进入 AI warp 纹理**；AI 管线只处理视频帧。对高对比边缘可在 warp 着色器内做视差衰减（§6 质量项），但字幕可读性由 v0.1 字幕层保证（D2D:120；DC:80）。

### 5.4 模型资产分发与离线契约

- 模型清单 `model-manifest.json`（随 `os-ai-api` 或 `os-bench` 维护）：每项含 `id / 官方来源 URL / 版本或 Commit / 字节数 / SHA-256 / 许可证 / 商用标记 / 输入尺寸 / 视差标定系数 / 推荐后端`；构建期与运行期双重校验，沿用 PS `prepare_model.py` 的固定版本 + 哈希做法（`examples/stereo-viewer/MODEL.md:7`）。
- 分发三通道（全部离线可用，不做运行时云下载依赖）：① 基础档 ZipDepth FP16+INT8（约 18.6 MB）随 APK `assets/models/`（`noCompress` 配置参照 PS `examples/stereo-viewer/app/build.gradle.kts:20` 的 `androidResources { noCompress += listOf("webm", "tflite") }`）；② 高质量档经 `spacepro depth models fetch/verify`（主机侧下载校验）+ `spacepro depth models push`（adb/USB 或 GazeDrop 投递）到 `/sdcard/Models/depth/`，App 经 SAF/固定路径读取并复验 SHA；③ GazeDrop 收到模型包（自定义 `application/x-spacepro-model` 或约定目录）后一键导入。
- 所有模型运行期零网络；APK 内 `model-licenses/` 附每个模型的 LICENSE 原文与署名、LiteRT/ORT/QNN 运行时声明与（QNN 的）源码/替换说明；未来若上架商店，发行主体、联系邮箱、隐私政策网址使用占位符 **{{发行主体}}**、**{{联系邮箱}}**、**{{隐私政策网址}}**，由用户在发布决策门提供，本文不编造。

### 5.5 与矩阵和 kit CLI 的接口

- **kit CLI 新命令族**（D2D 点子 3，属本路线配套但可提前到 M1 并行）：`spacepro depth bench --model <id> --backend <litert-gpu|ort-qnn|cpu> --json`（经 adb 推送基准 APK/Instrumentation，采集 P50/P95、后端、温度、内存）；`spacepro depth models list|fetch|verify|push`；`spacepro stereo convert`（Mac/主机侧封装 iw3/nunif，MIT 仓；注意其 PyAV wheel 可能捆绑 GPL 版 FFmpeg，只在主机独立环境调用，不进 APK、不进我们的分发物，D2D:142）；`spacepro stereo verify <file>`（生成/检查左右眼标记片与视差标定图，对接 `xr capture-shot` 截图评审）。
- **GazeDrop XR（MIT）**：投影片、字幕、模型包、测试片到 `Downloads/GazeDrop`；v0.1 已规划文档化 `content://`/深链协议（文件/位置/列表/图片，与 `gazedrop://beam` 对齐，DC:68）；v0.2 增加「收到单目视频 → 用 OpenStereo AI 模式打开」的 URI 参数（如 `?ai=balanced&model=zipdepth`），参数经同一 `MediaProfile` 落盘。
- **HoloVoice XR（MIT，ORT≥1.24.4 经验同源）**：v0.1 做字幕/翻译副窗与音频焦点共存；v0.2 保持字幕层独立；v0.3+ 再评估字幕按深度图做空间锚定（D2D:245、D2D 点子 8），本路线不承诺。
- **PhotoSpace（第 4 名，共用深度内核）**：`os-core-depth`/`os-core-dibr` 的模型清单、DIBR 几何与视差参数同时服务 PhotoSpace 的 2D 照片转立体（PS 已验证照片长边 1024/眼路径）；跨仓只走复制 MIT 快照或未来抽公共库，不产生构建依赖（RK:96；DC:184）。
- **NetSight MR（MIT）**：与 AI 管线无直接接口；NAS 片源诊断在 v0.1 已集成。`spacepro` 基准回传可复用 NetSight/隧道体系，但基准报告以本地 JSON + 公开文档为准。

---

## 6. 质量规格与验收门

### 6.1 观感工程规格（决定口碑的核心，优先于模型参数）

综合 D2D §4 八条升级建议与 DC §2.4 的舒适参数：

1. **默认视差收紧**：默认分离 = 帧宽约 0.55%（ZipDepth 盲测值 0.6%、MiDaS 0.5% 区间，D2D:20）；1080p 眼宽对应约 10–12 px。PS 现 2% 硬限保留为**不可突破的安全上限**，滑块范围 0–2%，默认值远低于上限。
2. **双独立滑块**：「景深强度」（视差幅度）与「出屏量 convergence」（零视差面位置）分离；提供 舒适/标准/强 三档预设（分别约 0.4%/0.55%/0.8% 帧宽，数值为规划初值，经佩戴评审调整）。
3. **归零正确性**：强度归零（或 AI 关闭）时输出必须与输入原图逐像素一致——延续 PS 已有单测并扩展到 GPU warp 路径（D2D:119；DC:94）。
4. **时域一致性**：深度图指数低通 + 逐像素时间平均；帧差/直方图切镜检测触发重置；深度图经边缘保持（双边/引导）滤波后做颜色引导四分分辨率上采样，避免放大锯齿与边缘漂移。
5. **遮挡感知 gather warp**：按视差从左右眼采样而非正向 splat；遮挡露出区域从邻近背景取像素，禁止把前景剪影拉伸涂抹；高对比边缘做视差衰减。
6. **字幕与 UI 保护**：字幕层独立合成不 warp；进度条/控制栏在 v0.1 渲染层，不进入深度管线。
7. **眼序正确性**：交付自制「左右异字样 + 深度梯度 + 棋盘」测试片，佩戴 A/B 验收左右方向；眼序交换按文件记忆并纳入回归（DC:82；D2D:118）。
8. **不夸大宣传**：商店/文档文案区分「AI 估算深度」与真实 3D 拍摄；样片集公开原始片与转换片，接受社区复现。

### 6.2 测试片集与主观评审矩阵（素材全部自有/CC0/自制）

- 基础集：仓内两段原创运动样片（PS `res/raw/sample_motion.webm`、`sample_sync.mp4`，MIT 仓内原创资产）；自制眼序标记片与深度梯度标定片（`spacepro stereo verify` 生成）；自制合成夹具覆盖快速横移、前景高对比边缘（人物/门框）、字幕叠加、运动模糊、低照度、大面积文字/纹理。
- 补充集：选型时从 CC0/公共领域素材库（如 Blender 基金会开放电影的 CC-BY 片段，逐件核许可并署名）选取 6–10 个场景；**不使用任何商业影片片段或第三方游戏/影视 IP 素材**（公共规则与 RK §5.3 红线）。
- 评审维度与记录：深度层次正确性、边缘涂抹/剪影、遮挡空洞拉伸、时序闪烁/切镜跳变、视差舒适度与疲劳、字幕可读性、眼序正确；方法为同片 A/B（AI 关 / QUICK / BALANCED / HIGH）+ 佩戴结构化评分（建议沿用 SSQ 简化项与自定义 5 分制），评审人数、设备、时长与原始评分在执行时如实记录；样本小则结论标「主观初评」，不冒充统计结论。竞品对照（如已购可退的 Depthray）仅作内部验收基准，其任何资产/输出不回流仓库（RK:226）。

### 6.3 自动化与真机测试

- JVM 单测：视差方向、左右翻转相关、强度归零同图、透明 Alpha、遮挡补洞几何、参数边界、profile 编解码向后兼容（延续 PS 6 个几何单测与 `check_model.py` 的层次/重复/翻转校验，DC:90）。
- 设备 androidTest（`os-bench`）：不启动空间窗口的 QuietTestRunner 模式（PS `TracingDeviceTest`/`DeviceMediaTest` 范式），输出每模型/后端的 warmup、P50/P95 推理 ms、深度率、warp ms、丢帧数、后端名、峰值 RSS、thermal zone；结果写 JSON 并可被 `spacepro depth bench` 汇总。
- CI（新仓 Day1）：JDK21 `testDebugUnitTest` + `assembleDebug` + 模型校验脚本 + `verify-licenses.sh` + `zipalign -c -P 16`；模型权重不进 Git，CI 用固定 SHA 的小模型或 mock（DC:107、DC:213）。
- 长稳：`spacepro xr soak-test` 30 分钟无崩溃/卡死/数据丢失（大赛硬门槛延续）；v0.2 追加 90–120 分钟长片热稳，记录温度曲线与 governor 降级事件；内存用 `dumpsys meminfo`/`/proc/meminfo` 采样，验证不触碰 BM §2 红线。

### 6.4 阶段闸门（Gate）

| 闸门 | 时点（规划） | 通过标准（全部满足才进入下一阶段） | 不通过的回退 |
| --- | --- | --- | --- |
| **G0 立项门** | 2027-02 上旬 | 用户授权建仓/公开；仓名商标初查；v0.1 Slice-0 骨架已合入；设备窗口与基准脚本就绪 | 只做文档与 CLI 基准，不建产品仓 |
| **G1 技术验证门** | M1 末（启动后 4–8 周） | B3110 实测：ZipDepth 512×288 LiteRT GPU P50 ≤ 25 ms 且能产出正确层次（`check_model` 式校验 + 眼序片正确）；首轮四模型双后端基准报告发布；HTP 代际与 QNN 可行性有结论 | 性能不足则降输入 320/256 或仅保 MiDaS 档；QNN 不通则放弃 NPU 模块、专注 GPU |
| **G2 Alpha 门** | M2 末 | 480p/24–30fps 端到端 ≥24 发布帧/s、深度率 ≥20/s；30 min soak 绿；归零/眼序测试绿；与 v0.1 接口合入 | 管线拆分回 PS 式演示，先作为 PhotoSpace/CLI 能力 |
| **G3 Beta 质量门** | M3 末 | 1080p/30 不丢合成帧；主观矩阵无阻断性伪影（边缘/时序/字幕）；佩戴初评无显著眩晕投诉；热稳 30 min | 默认锁 720p + 保守视差；质量档延后 |
| **G4 发布门** | M5 末 | NPU 档（若做）实测达 §4.3 目标且量化偏差可接受；90–120 min 热稳；许可/零泄漏/16KB/soak 全绿；基准报告与样片集公开；{{发行主体}} 等合规信息齐备 | v0.2.0 仅发布 GPU 三档 + 离线转换腿；NPU 档留 v0.2.1 |

---

## 7. 工期分解与排期（赛后路线）

### 7.1 与既有赛程/版本线的对齐

| 时间（规划） | 主线事件（已在 RK/CA/DC 登记） | OpenStereo AI 路线动作 |
| --- | --- | --- |
| 2026-12-05 → 12-19 | 中国区冲刺：WordSpace/TraceSpace/FocusSpace/Neon Coaster 提交（`docs/CONTESTS_AND_AWARDS.md:15`） | **冻结**：不建仓、不写产品代码；仅可写本规格与基准脚本设计 |
| 2026-12 下旬 → 2027-02-01 | OpenStereoPlayer v0.1 Slice-0 → v0.1 全源，提交全球 Devpost（截止 2027-02-01 12:00 PT，`docs/CONTESTS_AND_AWARDS.md:16`；`RK:207`） | 不投入人力；本规格随看板归档；`spacepro depth bench` 可在 kit CLI 内先行（不依赖产品仓） |
| 2027-02 上中旬 | Devpost 评审期（02-01→02-15）、获奖公布约 02-25 | **G0 决策门**：建 `openstereo-xr` 仓、许可/CI、模型清单；启动 M1 |
| 2027-02 中 → 04 中（4–8 周） | v0.1 Vibe Lab/Early Access 运营、差评台账迭代 | **M1 技术验证**（G1） |
| 2027-04 → 06（4–6 周） | v0.1 商店级打磨与评论运营 | **M2 Alpha + M3 质量工程**（M3 与 M2 尾段并行） |
| 2027-05 → 07（6–10 周） | — | **M4 NPU 后端**（与 M3 并行，2 人时可并行） |
| 2027-07 → 08（3–4 周） | — | **M5 产品化与 v0.2.0 Early Access**（G4）；公开 B3110 基准报告 |

总量锚定 RK 的「完整实时 3–6 月（2 人），技术验证切片 4–8 周」（`RK:147`）与 DC 里程碑表 P2-v02 各行估算（DC:235-240）。上表日历约 5–6 个月（含闸门等待与并行），与该估算同量级；**G1 若不过，后续日历全部重估**。

### 7.2 工作分解（人日 pd 为干净室规划估算，1 人日 = 1 名熟练开发者 1 个工作日）

| 阶段 | 任务 | 估算 | 主要产出/验收 |
| --- | --- | --- | --- |
| **P0/G0** | 建仓、Apache-2.0/MIT LICENSE、THIRD_PARTY_NOTICES、JDK21 CI（单测+assemble+模型校验+许可扫描+16KB 预检）、release 签名 workflow、zero-leak 接入 | 3–5 pd | 新仓 Day1 骨架绿（DC:213） |
| P0/G0 | `model-manifest` 与自写 `prepare_depth_models.py`（ZipDepth/DA-Small/MiDaS：下载、字节/SHA、许可落盘）；`spacepro depth bench` 骨架与基准 APK/Instrumentation | 5–8 pd | 模型清单可复现；bench 出 JSON |
| P0/G0 | B3110 HTP 代际确认、QNN 可行性探针（设备查询/固件字符串/最小 QNN 示例）；SpatialML 视频帧通路探针 | 3–5 pd | §9 待核 1、11 有结论 |
| **M1** | ZipDepth 512×288 FP16 / 256 INT8 自导出 TFLite（独立实现图改写思路）；`os-ai-depth-litert` 接入与三级回退；设备计时钩子 | 8–12 pd | G1 性能/正确性数据 |
| M1 | 首轮基准：ZipDepth/DA-Small/MiDaS/DA3（若资产就绪）× LiteRT GPU/CPU ×（QNN 若通）P50/P95、温度、RSS；公开基准报告初稿 | 5–8 pd | B3110 基准表（替换代理数字） |
| M1 | 最小竖切：样片 → 深度 → PS 式 DIBR → `StereoImage` 双眼；眼序标记片核对 | 6–10 pd | 480p 可看的 AI 转 3D 切片 |
| **M2** | `os-player` 帧 tap（Surface/HardwareBuffer）+ GL 降采样/归一化零拷贝；`os-ai-pipeline` 异步深度线程、最新帧邮箱、过时帧丢弃 | 8–12 pd | 深度与显示解耦 |
| M2 | GLSL gather warp（双眼、亚像素、Alpha）替换 CPU 逐像素；视差参数接入 `StereoParams` | 8–12 pd | warp ms 实测；几何单测迁移 |
| M2 | governor（深度率减半→降档→刷新率下限 72）+ 性能回执 Flow | 4–6 pd | 掉帧场景降级可观测 |
| M2 | v0.1 接口合入：`MediaProfile.ai`、AI 设置分组 UI、能力探测、按文件记忆 | 6–8 pd | 与 v0.1 同仓可演示 |
| M2 | Alpha 验收：480p/30 目标、30 min soak、回归测试 | 6–10 pd | G2 |
| **M3** | 时域 EMA/逐像素平均 + 切镜重置 + 边缘保持/颜色引导四分上采样（GLSL/Vulkan compute） | 8–12 pd | 闪烁/锯齿主观改善 |
| M3 | 遮挡感知 gather + 空洞背景延伸 + 高对比边缘视差衰减 | 6–10 pd | 边缘伪影矩阵通过 |
| M3 | 舒适参数调优（三档+双滑块）、测试片集与主观评审组织、佩戴 SSQ | 8–12 pd | G3 主观门 |
| M3 | 测试矩阵自动化扩充（androidTest 基准、眼序片、6 场景夹具）+ 缺陷修复 | 6–10 pd | 回归台账 |
| **M4** | ORT ≥1.24.4 接入；DA V2 Small ONNX（FP16/INT8/W8A16）与 ZipDepth ONNX 导出/校验 | 8–12 pd | ORT 后端在 B3110 无 SIGILL |
| M4 | QNN EP/QAIRT 集成：私有 `.so`、命名空间、16KB、HTP context、量化精度对比 | 10–15 pd | NPU 档计时/数值报告 |
| M4 | 热稳/功耗采样（冷启 30 s + 5 min 稳态 + 90 min 长片，BM §6 方法）；governor 热联动 | 6–10 pd | G4 热门数据 |
| M4 | SpatialML 探针结论（若视频帧通路可行则加后端适配器） | 3–6 pd | 可行/不可行书面结论 |
| **M5** | v0.2.0 产品化：引导、i18n（中英基线）、About/许可页、模型获取指引、发布物料与公开基准报告/样片集 | 8–12 pd | 发布候选 |
| M5 | 真机矩阵与发布验收（Space Pro 主；4 Ultra/4 Pro/4/Neo3 按设备可得性，无设备标待核）、soak、zero-leak、签名 Release | 8–12 pd | G4 + Release APK/SHA |
| **合计** | 关键路径估算约 **150–230 pd**（不含 v0.1 本体；M3/M4 并行可压缩日历） | 2 人约 **4–6 个月**日历 | 与 RK 3–6 月估算一致 |

执行泳道建议（与看板分工约定一致）：核心管线、QNN/真机调优、主观评审由主力开发者负责并做关键评审；测试夹具、基准报告整理、i18n、许可台账、文档与 CLI 机械扩展可扇出给轻量子代理，产出经主力复核；所有真机操作遵守「不运行 adb 写操作之外的未授权动作」边界，本规格写作阶段不运行 adb。

---

## 8. 风险登记册与对策

| # | 风险 | 证据/来源 | 影响 | 对策与闸门 |
| --- | --- | --- | --- | --- |
| R1 | **SM8850P NPU 工具链不可外推**：QAI 代理基准来自 Galaxy S26/XR2 Gen 2，HTP 代际未确认，QNN context 与架构绑定 | D2D:109、D2D:253；BM:21 | 高：M4 可能返工 | G1 先以 LiteRT GPU 零越权路径拿到可用 Alpha；QNN 阶段自带 QAIRT `.so` 与匹配 context；代理数字只作预期；G1/G4 实测不过则砍 NPU 档 |
| R2 | **ORT 在 SM8850P 必撞 SIGILL**（≤1.23.2 + SME + Android 16） | BM §5；D2D:24；HoloVoice 已验证 ORT≥1.24.4 | 高：NPU/ONNX 路线秒退 | 锁定 ORT ≥1.24.4（或 sherpa-onnx 2.0.3 静态 AAR 同版本线）；CI 加设备冒烟；全部 `.so` 16 KB 对齐 |
| R3 | **FastRPC/Linker 命名空间与 SELinux**：APK dlopen vendor 库被拒、unsigned PD 可能被拦 | BM §4；OAW §2.2 | 中高：QNN 不可用 | 裸 soname 走 SP-HAL；私有 `libcdsprpc.so`/QNN 库入 jniLibs；`ADSP_LIBRARY_PATH` 指 nativeLibraryDir；失败切 Vulkan/OpenCL/CPU 三兜底（BM 方案 C） |
| R4 | **画质追平需大量主观调优**：竞品有单人 5 周 6 版与盲测参数积累；PS 仅演示级 | DC:267；RK:147；DC C6 | 高：口碑风险 | v0.1 先交付零算法风险的现成立体片；v0.2 默认保守视差 + 测试片矩阵 + 真人评审门 G3；宣传不夸大；公开样片接受复现 |
| R5 | **时序闪烁/切镜错位/边缘伪影**是深度转 3D 的主要观感缺陷 | D2D:111-122、137；PS 现状（MODEL.md:5） | 中高 | 时域 EMA + 切镜重置 + 引导上采样 + gather warp + 边缘衰减；governor；主观矩阵含快速横移/字幕/运动模糊 |
| R6 | **长片热降频与内存压力**：390 g 计算盒散热、Shared Space 仅 4.25 GB 可用 | BM:19、187；OAW:15 | 中高：30 分钟后掉帧/被杀 | §4.4 RSS 预算与探测；热联动 governor；90–120 min 热稳门；模型权重放内部 UFS；不依赖 zRAM |
| R7 | **许可传染/模型许可误用**：GPL 同源仓、CC-BY-NC 大模型、高通专有运行时 | RK §5.1；DC §5；D2D:47、59-65 | 高（法律/分发） | §3.3 分轨 + CI 许可扫描 + 模型 manifest 商用标记；NC 模型仅 PC 研究；QNN 独立模块声明；不拷 moonlight/nightfall/immivio 代码与 edgepad 权重 |
| R8 | **LiteRT GPU delegate 算子兼容**（mean pool/Unfold/pixel shuffle） | D2D:71 | 中：整图无法留 GPU | 自写导出图改写（独立实现思路）；首帧 dispatch 失败运行时降级 XNNPACK/CPU；M1 验证每算子 |
| R9 | **与 v0.1 接口漂移/依赖顺序**：`openstereo-xr` 仓尚未建、v0.1 代码未成型 | DC:273；DC:282 | 中：返工 | 本文 §5 契约先行；`os-ai-api` 独立模块与 mock；AI 默认关、可选注入；G0 确认 v0.1 Slice-0 骨架后再动 |
| R10 | **建仓/发布/真机窗口需用户授权**：仓不存在、签名上架与佩戴验收需决策 | DC:273；DC:282（7.3-6） | 中：排期不可控 | G0 决策门一次性确认：建仓、公开、设备窗口、是否购买对照应用；本规格不假设授权 |
| R11 | **名称/商标与商店政策**：「OpenStereo」名称可用性未查；对标名称受保护；AI 功能/模型分发政策待核 | DC:272、282；RK:258-262 | 中：改名/下架风险 | 发布前做商标与 GitHub 同名核查（待核）；文案用描述性「for PICO Space Pro」；不蹭 Depthray 等名；不做未授权源；AI 相关商店声明按当时平台规则 |
| R12 | **人力与赛程冲突**：12-19 前第一波四作品优先；Devpost v0.1 优先于 v0.2 | RK §4；本文 §1.3 | 中：启动延迟 | 严格赛后启动；M1 可由独立泳道在 v0.1 提交后开始；CLI bench 可提前但不占产品人力 |
| R13 | **SpatialML 视频帧通路未知**：SecureMR 面向 VST 相机 pipeline | SML:3-40 | 低中：探索项落空 | 仅作 M4 并行探针，不进关键路径；主路径 LiteRT/ORT 不依赖它 |
| R14 | **APK 膨胀与离线分发摩擦**：模型 + 多后端 + QNN `.so` 可能把包推到数百 MB | DC:53、131（Depthray 540 MB 教训） | 中 | 基础档 ≤ ~20 MB 随包；高质量模型按需推送；QNN 模块可按 flavor 拆分；目标发布 APK（不含可选模型）< 120 MB（规划值，待构建验证） |
| R15 | **数据/评测样本偏差**：主观评审人数少、测试片不代表全部片源 | 本文 §6.2 | 中：质量误判 | 公开基准与样片集；建立「评论/实测 → issue → 回归用例」台账（DC 第 4 节 C6）；上线后按真实反馈迭代 |

---

## 9. 待核清单（数据不足，不在本文推测填充）

1. **B3110/SM8850P 真机深度基准**：ZipDepth 512×288 FP16 与 256 INT8、MiDaS 256 FP16/W8A8、DA V2 Small 256/384/518（FP16/INT8/W8A16）、DA3-SMALL 在 LiteRT GPU/CPU 与 ORT-QNN 下的 P50/P95 推理 ms、深度率、warp ms、端到端帧率、峰值 RSS、功耗与热降频曲线（D2D:254；DC:279）。
2. **Hexagon HTP 架构代际**（v68/v73/v75/v79 或更新）与非 root APK 内自带 QNN `.so` + context 的 FastRPC 可用性、SELinux Unsigned PD 策略（BM:145-147；D2D:253）。
3. **SM8850P 与 QAI 基准芯片代际对应**：媒体称「骁龙至尊空间计算处理器」、第三代 Oryon、3nm、Hexagon NPU，但无官方页面把它与 Galaxy S26/8 Elite 系列 perf.yaml 直接对应（D2D:109；VR 陀螺稿 https://www.vrtuoluo.cn/546604.html 为媒体稿）。
4. **QAI DA3 配方 checkpoint 身份**：`depth_anything_v3` 配方标 24.7M/94.3 MB，与官方 DA3-SMALL 0.08B/137.2 MB safetensors 不一致，需读 `qualcomm/ai-hub-models` 的 `model.py`/`manifest.yaml` 确认（D2D:105、257）。
5. **SpatialML SecureMR 消费解码视频帧（非 VST）的通路**：`com.pico.spatial.ml:securemr` + readback 的 SharedMemory 输入是否接受 MediaCodec/HardwareBuffer 帧、是否受 SecureMR 沙箱图像来源限制（SML 全文；OAW:32）。
6. **自导出 ZipDepth TFLite 在目标 LiteRT 版本的算子支持与数值一致性**：图改写后与官方 PyTorch 输出的深度图误差、GPU delegate 整图驻留验证（D2D:71）。
7. **PS 记录的 MiDaS GPU 108–166 ms 口径**：统一基准后复核（是否含首次编译、预处理、深度复用）（DC:92）。
8. **佩戴融合与舒适度真人数据**：双眼融合、0.5–0.6% 默认视差的主观接受度、90 Hz 合成时序、长时观看疲劳/SSQ（D2D:262；DC:278）。
9. **Depthray 在 B3110 的真实转换表现**（同片 A/B：转换分辨率、深度率、丢帧、档位、眼序）——需用户授权的真机对照窗口；仅作内部验收（D2D:255）。
10. **`edgepad` 模型 MIT 授权与 Nightfall GPL 上游的关系**：在向作者/仓库核实前不使用（D2D:256）。
11. **ONNX Runtime 当前版本 LICENSE 与 QNN/QAIRT 分发条款细节**、各 QNN `.so` 的 16 KB 对齐现状（立项时逐文件 `zipalign -c -P 16` 与许可复核）。
12. **仓名/商标**：`OpenStereo` / `openstereo-xr` 在 GitHub 与中国/美国商标库的可用性；`Boulea7/openstereo-xr` 建仓与 WordSpace 根 LICENSE 补件等仓库卫生事项（DC:282；DC:185）。
13. **PICO 商店对端侧 AI 转换功能、模型权重分发、AI 生成内容标注的现行政策**（2027 年上架前以开发者平台当时规则为准）。
14. **发行合规信息**：{{发行主体}}（商店开发者主体）、{{联系邮箱}}（许可/隐私联系）、{{隐私政策网址}}——只有用户能提供；本文与公开仓库不出现任何个人姓名、联系方式、设备序列号或网络地址。

---

## 10. 与 12-19 窗口及其他路线的关系（结论复述）

- 本文件是 **v0.1 之后的赛后路线规格**：12-19 中国区提交的四个条目（WordSpace/TraceSpace/FocusSpace/Neon Coaster）与 2027-02-01 Devpost 的 OpenStereoPlayer v0.1 都不以本规格为交付内容；本规格的任何任务不得修改第一波仓库或挤占其设备窗口（`RK:192-216`）。
- 启动顺序硬依赖：**v0.1 Slice-0/ v0.1 骨架与接口契约先立**（§5），G0 授权门通过后才进入 M1；技术验证 4–8 周是整个 v0.2 的最大不确定性闸门，G1 不过则路线收缩为「ZipDepth GPU Alpha + 离线转换腿 + 公开基准」，不硬推 NPU/高质量档。
- 本路线与 PhotoSpace 共用深度/DIBR 内核、与 kit CLI `depth/stereo` 命令族互为表里、为矩阵提供「端侧 AI 2D→3D」旗舰能力与 SM8850P 公开基准这一生态资产（D2D 点子 7；DC:259）。

---

## 11. 证据来源

### 11.1 本仓文档与代码（2026-12-04 读取）

| 路径 | 本文使用内容 |
| --- | --- |
| `docs/clones/RANKING.md` | 第 10 名 `openstereo-ai` 评分与处置（:47、:143-149）；v0.1/v0.2 排程（:108-117、:204-216）；模型/代码许可红线表（:224-256）；商标禁用（:258-264）；自有干净资产（:274-278） |
| `docs/clones/DEPTHRAY_COMPARISON.md` | 三方对照与 v0.2 映射（§2.4 性能/质量、§5 许可积木、§6 P2-v02 行 :235-240、§7 风险与待实测 :263-282） |
| `docs/research/claude-sweep/depth-2d3d.md` | 模型谱系/体积/许可表（§2）、QAI 与 SM8350 基准（§3）、DIBR 八条（§4）、工具链（§5-6）、待验证 11 项（:251-263）、事实核查记录 |
| `docs/SM8850P_OFFLINE_BENCHMARKS.md` | B3110 硬件/内存实测基线（§1-2）、RSS 红线、ORT SIGILL 修复（§5）、FastRPC 命名空间方案（§4）、压测模板（§6） |
| `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md` | 离线/无 GMS 原则、内存预算、模型推送与 air-gap 传输（§一-三） |
| `docs/CONTESTS_AND_AWARDS.md` | 12-19 中国区与 2027-02-01 Devpost 赛程日期（:15-16） |
| `examples/stereo-viewer/MODEL.md`、`app/src/main/assets/model-licenses/ATTRIBUTION.txt`、`README.md` | PS 模型固定 SHA/许可/三级回退（MODEL.md、ATTRIBUTION.txt）；真机 22.75 fps 数据由 DC:33/92/278 引 PS README 真机记录（README 行号随 0.3.0 改版漂移） |
| `examples/spatialml-litert/README.md` | SpatialML SecureMR `.tflite` NPU JIT 与 readback 通路（待核视频帧输入） |
| `docs/clones/tracespace-SPEC.md`、`docs/clones/focusspace-SPEC.md`、`docs/clones/spatialfiles-SPEC.md` | 同粒度 SPEC 范式、Apache/MIT vendoring 与依赖许可表惯例 |

### 11.2 关键外部来源（URL，访问/复核 2026-12-04；完整来源表见 D2D 与 DC 第 8 节）

- ZipDepth（MIT，6.1M，ECCV 2026）：https://github.com/fabiotosi92/ZipDepth ；论文 https://arxiv.org/abs/2607.08771
- Depth Anything V2（Small Apache-2.0 / Base-Large-Giant CC-BY-NC）：https://github.com/DepthAnything/Depth-Anything-V2
- Depth Anything 3（Apache 变体与 NC 变体）：https://github.com/ByteDance-Seed/Depth-Anything-3
- MiDaS（MIT，已归档）：https://github.com/isl-org/MiDaS ；PS 权重出处 https://huggingface.co/litert-community/MiDaS-small
- Video Depth Anything（Small Apache）：https://github.com/DepthAnything/Video-Depth-Anything
- Qualcomm AI Hub 深度模型基准：https://aihub.qualcomm.com/mobile/models/depth_anything_v2 、https://aihub.qualcomm.com/mobile/models/depth_anything_v3 、https://aihub.qualcomm.com/mobile/models/midas ；原始 perf YAML https://github.com/qualcomm/ai-hub-models/tree/main/src/qai_hub_models/models
- ZipDepth QNN/SM8350 量化参考（应用代码 0BSD、模型 MIT、QAIRT 专有）：https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350
- 同源 OpenXR 深度串流项目（GPL-3.0，仅思路参考、禁拷代码）：https://github.com/Gilleece/moonlight-android-xr
- iw3/nunif 离线 2D→SBS 工具（MIT）：https://github.com/nagadomi/nunif/blob/master/iw3/README.md
- PICO 官方 SpatialVideo 样例（Apache-2.0）：https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo ；VideoMaterial 文档 https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/
- Depthray PICO 商店页（需求/口碑事实）：https://store.picoxr.com/cn/detail/1/7687668893993123845
- 芯片与设备媒体稿（代际对应仅作媒体说法）：https://www.vrtuoluo.cn/546604.html

### 11.3 方法学与免责

本文是赛后路线的工程规格与规划估算，不是性能报告：所有 SM8850P 帧率/时延/功耗目标均为待 G1/G4 实测校准的验收门；所有工期为人日级干净室估算；模型许可以各官方仓库 LICENSE 原文与分发时复核为准。本文不构成对任何商业产品的法律或质量结论，不包含任何个人信息、设备序列号、网络地址或凭据；涉及建仓、公开、签名上架、真机购买对照与商标/法务动作的事项，以用户授权后的执行与专业核查为准。

> 下一步（不在本次任务范围）：本规格经评审后，可在 12-19 冲刺结束、v0.1 Slice-0 启动后，按 §7 的 P0/G0 任务建立 `openstereo-xr` 仓与 `spacepro depth bench` 基准骨架；在此之前，本文件仅作为 W30 看板第 10 名候选的路线存档。
