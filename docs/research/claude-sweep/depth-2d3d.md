# 实时 2D→3D 与单目深度估计调研报告：Depth Anything V2/V3、Video Depth Anything、Depth Pro、ZipDepth 的移动端部署，以及 Depthray 复刻与立体播放器升级路线

> 调研日期：2026-12-04（同日完成第二轮 URL/数据事实核查，修订见文末“事实核查复核记录”）。目标设备：零售量产 PICO Space Pro（型号 `B3110` / `ro.soc.model=SM8850P` / 平台 `canoe` / Android 16 SDK 36 / PICO OS 6），本机通过 adb 只读在线（设备序列号属个人设备标识，已脱敏，不写入公开文档；核查时 adb 仍可见该 B3110 与 `com.woodfordxr.depthray` v1.1.6/versionCode 29）。
> 数据诚实声明：本报告区分 **① 本次联网读取的官方仓库/模型卡/商店页/基准 YAML**、**② 本机 adb 只读核对（设备属性、已装 APK 的文件名/大小/SHA-256/许可证文本，未反编译业务代码）**、**③ 媒体/社区说法**。所有外部事实附 URL；无法核实的写“未找到公开来源”。本报告是公开仓库文档，不含任何凭据或个人信息。

## 结论速览

1. **竞品 Depthray 的端侧 2D→3D 技术栈已被本机 APK 只读核对，与开发者 Sean Gilleece 开源的 `Gilleece/moonlight-android-xr` 同源。** 设备上已安装 `com.woodfordxr.depthray` v1.1.6（versionCode 29，2026-12-02 安装）。从其 565,951,513 字节 `base.apk` 中列出的 4 个深度模型里，有 3 个与 Moonlight XR 仓库 `master` 分支资产**字节级一致**（大小与 SHA-256 前缀完全相同）：`zipdepth_512x288_fp16.tflite`（12,330,168 B，`677c7eec5c8e3b7f…`）、`zipdepth_256_int8dr.tflite`（6,302,104 B，`f372bfabb6629d81…`）、`midas_v21_small_256_fp16.tflite`（33,204,096 B，`79859ed7ad7bef11…`）；另有 `edgepad_512x288_fp16.tflite`（12,341,140 B），其随附许可证写明权重派生自 ZipDepth（Fabio Tosi）并由 **The Nightfall authors** 微调/导出（MIT）。运行时原生库只有 `libtensorflowlite_jni.so`（4.48 MB）与 `libtensorflowlite_gpu_jni.so`（2.59 MB），**没有 QNN/ONNX Runtime/MNN 库**——即 Depthray 商用版的实时转换 = LiteRT/TFLite GPU delegate + ZipDepth/MiDaS + 自研 DIBR 渲染，与我们 `examples/stereo-viewer`（视差放映室 Parallax Studio）当前路线同代同源。[Depthray PICO 商店页](https://store.picoxr.com/cn/detail/1/7687668893993123845) · [Woodford XR 官网功能页](https://www.woodfordxr.com/apps.html) · [moonlight-android-xr](https://github.com/Gilleece/moonlight-android-xr)

2. **Depthray 的商业验证充分但技术已非最强。** 商店页显示：内购“Depthray 解锁” **CNY 59.9**，好评率 **91%**（114 条评论，星级分布 72/12/8/4/4），v1.1.6（2026-11-20），APK 539.7 MB，支持 18 种语言、Space Pro/4 Ultra/4 Pro/4/Neo3、手柄与手势；支持 H.264/HEVC/VP9/AV1 最高 4K120 8/10-bit、HDR10/HDR10+/HLG/杜比视界、自动识别左右/上下/180°/360°、本地/USB/SMB/DLNA/Plex/Emby/Jellyfin、10+ 影院环境、SRT/ASS/WebVTT/PGS/DVB 字幕、AC-3/DTS/TrueHD 等音轨；隐私承诺无账号/无分析/无崩溃报告/无广告。其 APK 内 `libxul.so` 高达 154 MB（GeckoView 内核，用于 YouTube/网页源），影院 atlas 与 HRTF 占了大部分体积。[Depthray 商店页](https://store.picoxr.com/cn/detail/1/7687668893993123845) · [Woodford 首页](https://www.woodfordxr.com/)

3. **我们的 Parallax Studio 选型正确但模型需要换代。** 现用 MiDaS v2.1 small（256×256 FP16 TFLite，33,507,904 B，SHA-256 `bec9bce7…`，LiteRT 1.4.2，GPU delegate→XNNPACK→CPU 三级回退）。MiDaS 上游仓库已于 **2025-08-25 归档只读**；其 v2.1 Small 仅 21M 参数、RTX 3090 上 90 FPS，精度在 2022 年已被 v3.1/Depth Anything 超越。[Parallax Studio MODEL.md](../../../examples/stereo-viewer/MODEL.md) · [isl-org/MiDaS](https://github.com/isl-org/MiDaS) · [litert-community/MiDaS-small](https://huggingface.co/litert-community/MiDaS-small)

4. **首选升级模型是 ZipDepth（6.1M 参数，ECCV 2026），它正是 Depthray/Moonlight 的默认模型，且权重与代码为 MIT。** 它由 Depth Anything V2 Large 伪标签蒸馏、14,069,951 对训练数据/17 个域；官方提供 `zipdepth_base.pth` 与 NPU 友好的 `zipdepth_base_npu.pth`（去掉 `Unfold` 凸上采样）；默认 384 短边（32 倍数，可用 512/768）；RTX 3090 上 384² 融合 FP16 3.2 ms（307 FPS）、TensorRT FP16 0.8 ms（1317 FPS）。Moonlight 把它导出为 **512×288（16:9 不变形、像素量≈384²）FP16 TFLite**，在 Quest 3（XR2 Gen 2）LiteRT GPU 上实测 **约 15 ms/张（空闲）/16 ms（串流负载下）**，MiDaS 约 24 ms；warp 着色器 1080p 仅 1.3 ms/帧、4K 4.7 ms。[ZipDepth](https://github.com/fabiotosi92/ZipDepth) · [ZipDepth arXiv:2607.08771](https://arxiv.org/abs/2607.08771) · [moonlight-android-xr](https://github.com/Gilleece/moonlight-android-xr)

5. **高质量档可选 Depth Anything V2 Small（24.8M，Small 权重 Apache-2.0 可商用；Base/Large 为 CC-BY-NC-4.0）与 Depth Anything 3 的 Apache 变体。** 本次经 HuggingFace API 实测权重体积：DA V2 Small PyTorch `depth_anything_v2_vits.pth` **99.2 MB**；`onnx-community/depth-anything-v2-small` 的 ONNX 分别为 FP32 99.1 MB / FP16 49.6 MB / INT8-UINT8 27.3 MB / Q4 约 26–27 MB / Q4F16 19.1 MB；Apple 官方 CoreML 包提供 F32/F16/INT8/P6/P8 多版本。DA3 于 **2025-11-14** 发布（[arXiv:2511.10647](https://arxiv.org/abs/2511.10647)），其中 `DA3-SMALL`（约 0.08B，HF safetensors 137.2 MB）、`DA3-BASE`（0.12B，541.5 MB）、`DA3METRIC-LARGE`/`DA3MONO-LARGE`（0.35B，1.34 GB）为 **Apache-2.0**；而 Giant/Nested/Large 任意视图系列为 CC BY-NC 4.0，不能直接用于商业商店包。[Depth-Anything-V2](https://github.com/DepthAnything/Depth-Anything-V2) · [Depth-Anything-3](https://github.com/ByteDance-Seed/Depth-Anything-3) · [HF depth-anything 组织](https://huggingface.co/depth-anything)

6. **SM8850P 的 NPU 性能有强代理基准，端侧实时深度在算力上完全成立。** Qualcomm AI Hub 的 `perf.yaml`（本次抓取， profiling 工具 QAIRT `2.51.0.260929181845` + LiteRT 1.4.2）给出官方真机/参考板 NPU 图推理时延：DA V2 Small（518²，24.7M）在 **Galaxy S26（2026 旗舰层级）** 上 TFLite FLOAT 16.0 ms、ONNX W8A16 11.9 ms；Galaxy S25（Snapdragon 8 Elite/SM8750 层级）20.8 ms / 14.5 ms；**Snapdragon XR2 Gen 2（Quest 3/PICO 4 Ultra 同款）** TFLite FLOAT 66.1 ms、ONNX W8A16 33.8 ms。MiDaS-small（256²，16.6M，W8A8 权重 16.9 MB）在 Galaxy S26 上 W8A8 仅 **0.5 ms**、FLOAT 1.2 ms，XR2 Gen 2 上 W8A8 1.4 ms。DA3-small（AI Hub 配方，518²，24.7M/94.3 MB，Apache）在 Galaxy S26 上 FLOAT 27–29 ms、XR2 Gen 2 上 88–99 ms。另有第三方 ZipDepth INT8 QNN 移植在 **Snapdragon 888（SM8350/Hexagon v68，比 SM8850P 老两代以上）** 上：A16W8 384² 约 40 ms、A16W8 320² 约 33 ms、A8W8 256² 10–14 ms。[QAI Hub DA V2](https://aihub.qualcomm.com/mobile/models/depth_anything_v2) · [QAI Hub DA V3](https://aihub.qualcomm.com/mobile/models/depth_anything_v3) · [QAI Hub MiDaS](https://aihub.qualcomm.com/mobile/models/midas) · [ai-hub-models perf.yaml](https://github.com/qualcomm/ai-hub-models/tree/main/src/qai_hub_models/models) · [ZipDepth QNN SM8350 移植](https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350)

7. **视频时序一致性与 DIBR 工程比模型本身更决定观感，Moonlight XR 已给出经过盲测和真机验证的完整参数。** 其管线为：硬解 SurfaceTexture(OES)→降采样读回→独立深度线程异步推理→`xr_depthmap.c` 时域低通+逐像素时间平均+场景切分重置→颜色引导的四分分辨率深度上采样→遮挡感知 gather warp（每眼一次）→双 OpenXR layer。关键经验值：深度默认 **20 张/秒**（约 50 ms 一张），XR2 Gen 1 设备 12 张/秒；深度滞后画面约 50 ms，深度图按当前帧边缘重吸附；默认立体分离仅 **帧宽 0.6%（ZipDepth）/0.5%（MiDaS）**，经盲测选出——更大视差不增加景深感知反而加重眼疲劳与边缘伪影；掉帧时 governor 先把深度率减半、再降显示刷新率，显示下限 72 Hz；已知伪影是高对比背景前剪影涂抹、遮挡区像素拉伸。[moonlight-android-xr](https://github.com/Gilleece/moonlight-android-xr)

8. **格式与工具链生态已齐备，可直接构建“离线转换 + 端侧播放”两条腿。** PC 端开源工具 **iw3（`nagadomi/nunif`）** 的深度后端已包含 Depth Anything V1/V2/V3、Video Depth Anything、Apple Depth Pro、Distill Any Depth、ZoeDepth，输出 Full/Half SBS、Top-Bottom、VR180 等距柱状、交叉眼、红青 anaglyph，支持 NVENC/QSV/AMF/VAAPI 硬编、时域缓冲（前瞻 1–5 秒）、`iw3.desktop` 实时桌面转 3D 串流与 `iw3-player` WebXR；仓库 MIT（但 PyAV 捆绑 FFmpeg 可能使二进制构建落入 GPL）。Apple MV-HEVC 空间视频是 HEVC v2（2014-10）加入的多视图扩展（Multiview Main profile），iPhone 原生空间视频录制限 **1080p30**，转换工具普遍把它解成 **Full SBS 3840×1080（每眼 1920×1080）**；macOS 上已有 `megabars/SpatialConverter` 与 `raydeoliveira/stereoweave`（VideoToolbox 双向 MV-HEVC↔Full-SBS，后者 Pro $29 且带 MCP server）。PICO 官方有 [SpatialVideo 样例](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo)（PICO OS 6，SBS 4K/8K 播放）与 `VideoMaterial` 单视/SBS/多视图布局文档，系统播放器与 Depthray/Thru3D/4XVR 均已支持 MV-HEVC。[iw3 README](https://github.com/nagadomi/nunif/blob/master/iw3/README.md) · [HEVC 维基](https://en.wikipedia.org/wiki/High_Efficiency_Video_Coding) · [MacRumors 空间视频指南](https://www.macrumors.com/guide/spatial-video/) · [SpatialConverter](https://github.com/megabars/SpatialConverter) · [StereoWeave](https://github.com/raydeoliveira/stereoweave) · [PICO VideoMaterial 文档](https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/)

9. **部署运行时必须守住仓库已验证的两条坑。** 其一，SM8850P 内核开启 `CONFIG_ARM64_SME=y` 且 Android 16 收紧向量探测，旧版 ONNX Runtime（≤1.23.2）会在初始化时 `SIGILL` 秒退，必须 **ORT ≥ 1.24.4**（仓库 `SM8850P_OFFLINE_BENCHMARKS.md` 已用 sherpa-onnx 2.0.3 静态 AAR 验证）；其二，Hexagon NPU 走 FastRPC/QNN 时，`targetSdk 35/36` APK 直接 `dlopen("/vendor/lib64/libcdsprpc.so")` 会被命名空间拒绝，QNN context 二进制还与 HTP 架构版本（v68/v73/v75/v79…）绑定，需要把 QAIRT 的 `libQnn*.so` 打进 APK 私有 `jniLibs`（参考 CamDepth 要求 QAIRT `v2.26.2.240911`、ZipDepth QNN 移植用 QNN 2.48 + ORT 1.27 QNN EP）。Adreno 840 支持 Vulkan 1.4.0 与 OpenCL，LiteRT GPU delegate / 自研 Vulkan DIBR 是零越权、最稳的第一阶段路径。[SM8850P 离线基准文档](../../../docs/SM8850P_OFFLINE_BENCHMARKS.md) · [CamDepth](https://github.com/WongJeYi/CamDepth)

10. **机会窗口清晰：** Depthray 证明“头显端实时 2D→3D 播放器”愿意被付费（¥59.9 × 114 评且跨 Quest/PICO 双店；其同源开源项目 moonlight-android-xr 于 2026-08-12 建仓后约七周内高频迭代，最近提交为 2026-10-05、541 stars，2026-12-04 经 GitHub API 复核），但它的模型停在 ZipDepth/MiDaS 一代、APK 臃肿、无 NPU 路径、无开放 CLI/格式工具链。我们可以用“更新的 Apache/MIT 模型 + SM8850P NPU 高分辨率 + 时序一致性 + 全格式（含 MV-HEVC/空间照片）+ 开源 CLI 与 B3110 基准 + 与 GazeDrop/串流/游戏舱联动”做差异化，并直接对接 PICO 商店与黑客松/比赛。

## 详细发现

### 1. 竞品实机核对：Depthray 的技术栈与“同源”证据

Depthray 开发者页面明确写道 “Woodford XR is the trading name of Sean Gilleece”，并在 “Free and open source” 一节列出 `Gilleece/moonlight-android-xr`（“Moonlight for Android as a native OpenXR app… Streams your PC games to the headset and shows them in 3D… Built for Quest 3 and PICO 4 Ultra”）、`Gilleece/CitraVR-Pico`、`Gilleece/OpenEnroth-VR`、`Gilleece/ff7-remake-vr`；GitHub 账号 `Gilleece` 资料为 Sean Gilleece，另有 `depthray-libdsm`（Depthray 的 SMB1 客户端库 libdsm/libtasn1 构建配方，2026-11-18 更新）与 `ZipDepth` fork（2026-09-21）。[Woodford apps 页](https://www.woodfordxr.com/apps.html) · [Gilleece GitHub](https://github.com/Gilleece) · [depthray-libdsm](https://github.com/Gilleece/depthray-libdsm)

本次对设备上 Depthray APK 的只读核对结果（`adb pull` 后用 zipfile 列目录/算哈希，未提取或反编译业务代码）：

| APK 内资产 | 大小（字节） | SHA-256 前 16 位 | 与 moonlight-android-xr `app/src/main/assets/` 公开资产比对 |
|---|---:|---|---|
| `assets/zipdepth_512x288_fp16.tflite` | 12,330,168 | `677c7eec5c8e3b7f` | 完全一致（下载公开资产同尺寸同哈希前缀） |
| `assets/zipdepth_256_int8dr.tflite` | 6,302,104 | `f372bfabb6629d81` | 完全一致 |
| `assets/midas_v21_small_256_fp16.tflite` | 33,204,096 | `79859ed7ad7bef11` | 完全一致 |
| `assets/edgepad_512x288_fp16.tflite` | 12,341,140 | `da5a80eb8661a1da` |  moonlight 仓库无同名文件；许可证标注为 Nightfall 作者微调/导出、派生自 ZipDepth（MIT） |

运行时与配套：`lib/arm64-v8a/` 含 `libtensorflowlite_jni.so`、`libtensorflowlite_gpu_jni.so`（LiteRT GPU delegate）、`libopenxr_loader.so`、`libpxrplatformloader.so`（PICO 平台加载器）、`libxr-renderer.so`、`libxr-audio.so`、`libxr-store.so`、`libdsm.so` + `libxr-smb1.so`（SMB）、`libffmpegJNI.so` 与 `libmozavcodec.so/libmozavutil.so`（FFmpeg）、`libxul.so`（154.13 MB，GeckoView）、`libgkcodecs.so`；`assets/omni.ja`（15.1 MB）与 `assets/gecko/pages/{bridge,pad,picker,video}.js` 对应网页/YouTube 源；`assets/rooms/*.room` + 大量 ASTC atlas 对应 10+ 影院环境；`assets/hrtf/kemar/*.wav` 为 HRTF；`assets/demo/{bridge,cardoor,sintel,spring}.mp4` 为演示片；`assets/licenses/` 含 zipdepth/midas/edgepad（MIT）、litert（Apache-2.0）、ffmpeg（LGPL-2.1）、geckoview（MPL-2.0）、libdsm/libtasn1（LGPL-2.1）、pico_platform_sdk、mrtk3、Space Grotesk/Mono（OFL）等许可证文本。

**工程判断（区分事实与推断）：** 事实是模型文件与运行时库同源；推断是 Depthray 的实时转换管线与 Moonlight XR 文档描述的 ZipDepth+LiteRT GPU+时域滤波+DIBR 架构基本一致（其 `edgepad` 很可能对应 Moonlight README 提到的“把 ZipDepth 学习到的上采样头导出给 LiteRT GPU delegate”的 Nightfall 思路，Nightfall 上游为 [`tB0nE/nightfall`](https://github.com/tB0nE/nightfall)，GPL-3.0，120 stars，最近提交 2026-12-03（2026-12-04 GitHub API 复核））。Depthray 商店页未公开任何模型/技术细节，以上架构结论来自 APK 资产与同源开源仓库的交叉核对，属于“用户/研究者个人逆向核对经验”，不是官方说法。

**许可证红线：** `moonlight-android-xr` 整体是 **GPLv3**（其 README 明确），可以直接侧载/开源使用，但若把它的 Kotlin/C/GL 代码拷进我们计划上架的闭源或商业 APK，会触发 GPL 开源义务；安全做法是：复用 **MIT 的 ZipDepth/MiDaS 权重**、按其文档化的算法思路**独立实现**管线（我们 Parallax Studio 已有自己的 `StereoConverter`/`MonocularDepth`/GL 渲染），或把我们的播放器也以 GPL 开源并遵守相应义务。Depthray 自身把 MIT 模型许可证随 APK 分发，说明这条商用路径在许可证上是通的。

### 2. 模型谱系、尺寸、许可证与权重链接

| 模型 | 参数量 | 权重/资产体积（本次核实） | 权重许可证（商用友好度） | 典型输入 | 速度参考（注明硬件） | 权重/仓库 |
|---|---:|---|---|---|---|---|
| MiDaS v2.1 Small | 21M（QAI Hub 转换配方标 16.6M） | TFLite FP16 33.2 MB（Moonlight/Depthray 版）；我们用 litert-community 版 33,507,904 B；QAI Hub float 63.2 MB / W8A8 16.9 MB | MIT（Intel ISL），可商用 | 256×256 | RTX 3090 90 FPS；OpenVINO 在 i7-1185G7 上 22 FPS（640×480 相机）；Quest 3 LiteRT GPU 约 24 ms/张；QAI NPU XR2 Gen2 W8A8 1.4 ms、S26 0.5 ms | [isl-org/MiDaS](https://github.com/isl-org/MiDaS) · [litert-community/MiDaS-small](https://huggingface.co/litert-community/MiDaS-small) · [QAI Hub](https://aihub.qualcomm.com/mobile/models/midas) |
| MiDaS v3.1 Swin2T-256 | 42M | 见 Release `dpt_swin2_tiny_256.pt`（未核字节数） | MIT | 256² | RTX 3090 64 FPS，零-shot 精度显著优于 v2.1 Small | [MiDaS v3.1 Release](https://github.com/isl-org/MiDaS/releases/tag/v3_1) |
| MiDaS v3.1 LeViT-224 | 51M | `dpt_levit_224.pt` | MIT | 224² | RTX 3090 73 FPS | 同上 |
| MiDaS v3.1 BEiT-Large-512 | 345M | `dpt_beit_large_512.pt` | MIT | 512² | RTX 3090 5.7 FPS（精度最高档，不适合端侧实时） | 同上 |
| **ZipDepth Base（NPU 头）** | **6.1M** | `zipdepth_base.pth`（raw HEAD 实测 27,298,978 B）/ `zipdepth_base_npu.pth`（27,295,474 B；2026-12-04 复核）；导出 TFLite 512×288 FP16 12.33 MB、256² INT8 6.30 MB（公开资产 SHA-256 前缀已独立复算一致） | 代码与权重 MIT（LICENSE 实测 “Copyright (c) 2026 Fabio Tosi”；Depthray APK 内许可证文本可证） | 384 短边（384/512/768，32 对齐）；Moonlight 用 512×288 | RTX 3090 384²：FP32 eager 3.9 ms/255 FPS，融合 FP16 3.2 ms/307，TensorRT FP16 0.8 ms/1317；Quest 3 GPU 15–16 ms；SM8350 QNN A16W8 320² 约 33 ms | [fabiotosi92/ZipDepth](https://github.com/fabiotosi92/ZipDepth) · [权重 raw](https://github.com/fabiotosi92/ZipDepth/raw/main/checkpoints/zipdepth_base_npu.pth) · [QNN 移植](https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350) |
| Depth Anything V2 Small | 24.8M（QAI 配方 24.7M） | `.pth` 99.2 MB；ONNX FP32 99.1 / FP16 49.6 / INT8 27.3 / Q4F16 19.1 MB；QAI float 94.3 MB；CoreML F16/INT8/P6/P8 包 | **Small 权重 Apache-2.0**；Base/Large/Giant 为 CC-BY-NC-4.0 | 官方默认 518；移动端常用 256/512 | QAI NPU：XR2 Gen2 FLOAT 66 ms/W8A16 34 ms；S25 21/14.5 ms；S26 16/12 ms；8 Elite Gen6 QRD W8A16 9.5 ms | [Depth-Anything-V2](https://github.com/DepthAnything/Depth-Anything-V2) · [ONNX 社区](https://github.com/fabio-sim/Depth-Anything-ONNX) · [onnx-community HF](https://huggingface.co/onnx-community/depth-anything-v2-small) · [Apple CoreML](https://huggingface.co/apple/coreml-depth-anything-v2-small) |
| Depth Anything V2 Base | 97.5M | `depth_anything_v2_vitb.pth`（HF 实测 389,961,218 B ≈ 390.0 MB，2026-12-04） | CC-BY-NC-4.0（商用受限） | 518 | 无官方移动端基准 | [HF](https://huggingface.co/depth-anything/Depth-Anything-V2-Base) |
| Depth Anything V2 Large | 335.3M | `depth_anything_v2_vitl.pth`（HF 实测 1,341,395,338 B ≈ 1.34 GB，2026-12-04） | CC-BY-NC-4.0；仅适合 PC 离线预处理/蒸馏教师 | 518 | A100 级；ZipDepth 的蒸馏教师 | [HF](https://huggingface.co/depth-anything/Depth-Anything-V2-Large) |
| Video Depth Anything Small | 28.4M | `video_depth_anything_vits.pth`（HF `depth-anything/Video-Depth-Anything-Small`，2026-12-04 API 实测 116,440,756 B ≈ 116.4 MB） | **Small 权重 Apache-2.0**；Base/Large CC-BY-NC | 518（max_res 1280），32 帧时序块 | A100 1×32×518²：Small FP16 7.5 ms/块（FP32 9.1），VRAM 6.8 GB；流式缓存模式 ScanNet d1 0.926→0.836 | [Video-Depth-Anything](https://github.com/DepthAnything/Video-Depth-Anything) · [arXiv:2501.12375](https://arxiv.org/abs/2501.12375) |
| Depth Anything 3 `DA3-SMALL` | 官方表 0.08B；QAI 配方标 24.7M（疑为不同导出/小变体，待核对） | HF `model.safetensors` 137.2 MB；QAI float 94.3 MB | **Apache-2.0** | 518²（QAI/CamDepth） | QAI NPU FLOAT：S26 27–29 ms、S25 31–37、XR2 Gen2 88–99；8 Elite Extreme Gen6 18–22 | [Depth-Anything-3](https://github.com/ByteDance-Seed/Depth-Anything-3) · [HF DA3-SMALL](https://huggingface.co/depth-anything/DA3-SMALL) · [QAI](https://aihub.qualcomm.com/mobile/models/depth_anything_v3) |
| DA3-BASE / DA3MONO-LARGE / DA3METRIC-LARGE | 0.12B / 0.35B / 0.35B | safetensors 541.5 MB / 1336.7 MB / 未核 | **Apache-2.0**（MONO/METRIC 仅深度+天空分割，无位姿/高斯头） | 518 | 无移动端基准；DA3-Streaming 需 <12 GB 显存（PC） | [HF DA3-BASE](https://huggingface.co/depth-anything/DA3-BASE) · [HF DA3MONO-LARGE](https://huggingface.co/depth-anything/DA3MONO-LARGE) |
| DA3-LARGE / GIANT / NESTED-GIANT-LARGE | 0.35B / 1.15B / 1.40B | 未核 | **CC BY-NC 4.0**（商用受限；Nested 直接输出米制） | 多视图/任意视图 | 无移动端数据 | [Depth-Anything-3](https://github.com/ByteDance-Seed/Depth-Anything-3) |
| Apple Depth Pro | 未在仓库给出参数（权重 1.90 GB FP32，约 4.8 亿级） | `depth_pro.pt` **1,904,446,787 B（约 1.90 GB）**，CDN 最后修改 2024-10-02 | Apple 自定义许可（47 行）：授予个人、非独占的使用/复制/修改/再分发；禁止用 Apple 名义背书；无专利授权条款；**未明确授予商业使用权**，商店商用需法务确认 | 输出 2.25 MP 米制深度+焦距 | 官方：标准 GPU 上 0.3 s 出 2.25 MP 深度图（约 3.3 张/s，未给 GPU 型号） | [apple/ml-depth-pro](https://github.com/apple/ml-depth-pro) · [权重直链](https://ml-site.cdn-apple.com/models/depth-pro/depth_pro.pt) · [VentureBeat 报道（HN 112 分）](https://venturebeat.com/ai/apple-releases-depth-pro-an-ai-model-that-rewrites-the-rules-of-3d-vision/) |

补充候选：`Westlake-AGI-Lab/Distill-Any-Depth` 已被 iw3 集成为后端（轻量蒸馏路线，本次未逐页核实其尺寸/许可，列为待验证）；社区还有 `fabiotosi92/ZipDepth` 的 ComfyUI 节点、Axelera Metis 部署、Rust/WASM ORT 桥等生态。[iw3 README 模型清单](https://github.com/nagadomi/nunif/blob/master/iw3/README.md)

### 3. 移动端部署后端与实测基准

**3.1 LiteRT/TFLite + GPU delegate（第一阶段，与现有代码和 Depthray 同栈）。** 我们 Parallax Studio 已实现“GPU delegate 尝试→XNNPACK CPU→内置 CPU 算子”的同线程创建/调用/释放模式，并记录后端名与推理用时的设备测试钩子。Moonlight 的工程经验是：GPU delegate 对某些算子（大平均池化、`Unfold` 凸上采样、pixel shuffle）支持有缺陷，其 `tools/convert_zipdepth.py` 专门做了三处图改写——mean pool 改 mean reduction、convex head 重述为 delegate 可接受算子、pixel shuffle 写成单个 `DEPTH_TO_SPACE`——保证整图留在 GPU。Qualcomm AI Hub 的 TFLite 资产同样用 LiteRT 1.4.2 编译 profiling。[convert_zipdepth.py](https://github.com/Gilleece/moonlight-android-xr/blob/master/tools/convert_zipdepth.py) · [Parallax MonocularDepth.kt](../../../examples/stereo-viewer/app/src/main/kotlin/dev/spacepro/stereoviewer/MonocularDepth.kt)

**3.2 ONNX Runtime + QNN Execution Provider / QAIRT（第二阶段，吃 NPU）。** 最完整的公开参照是 `meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350`：Camera2→原生 YUV 转换→384² 中心裁剪→ORT 1.27 C API + QNN EP 加载内嵌 QNN context 的 EPContext；七个预编译 SM8350/v68 context 运行时切换；应用代码 0BSD、ZipDepth 模型 MIT、QAIRT 运行时为 Qualcomm AI Stack License（只能随应用以目标码分发、不得单独抽取再分发）。其时延表（`OrtRun`，Sony Xperia 1 III / Snapdragon 888，相机在线、默认 DSP 频率）：

| 变体（激活/权重） | 输入 | 约时延 | 质量评价（作者） |
|---|---:|---:|---|
| BASE A16W8 | 384² | ~40 ms（常见 40–60 ms） | 参考 |
| A16W8 | 320² | ~33 ms | 近参考，实用平衡（再降约 20% 时延） |
| A16W8 | 288² | ~26 ms | 良好 |
| A8W8 | 384² | ~22 ms | 粗糙、逐帧闪烁 |
| A8W8 | 320² | ~23 ms | 差 |
| A8W8 | 288² | ~17 ms | 差 |
| A8W8 | 256² | 10–14 ms | 差，但给出 HTP 全 INT8 速度上限（约基线 4×） |

[ZipDepth QNN SM8350](https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350)

**3.3 直接用 Qualcomm AI Hub 官方资产（最快拿到 NPU 模型）。** `pip install qai-hub-models` 后可 `qai-hub-models fetch Depth-Anything-V2 --runtime tflite --precision float`（也支持 qnn_dlc/onnx 与 W8A16），模型源码在 [`qualcomm/ai-hub-models` 的 `depth_anything_v2`/`depth_anything_v3`/`midas` 目录](https://github.com/qualcomm/ai-hub-models)，含 `manifest.yaml`、`perf.yaml`、`numerics.yaml`、导出脚本与 demo；云端 Workbench 可在真实 Qualcomm 设备上 profile（需 Qualcomm ID 与 API token）。本次解析三份 `perf.yaml` 得到的手机/XR 关键行（单位 ms，纯图推理 `inference_time_milliseconds`，不含前后处理；2026-12-04 抓取）：

| 设备/芯片（QAI 命名） | 模型 | 运行时/精度/单元 | 时延 ms |
|---|---|---|---:|
| Snapdragon XR2 Gen 2（Quest 3/PICO 4 Ultra 同级） | DA V2 Small 518² | TFLite FLOAT/NPU | 66.1 |
| Snapdragon XR2 Gen 2 | DA V2 Small | ONNX W8A16/NPU | 33.8 |
| Galaxy S24（8 Gen 3） | DA V2 Small | TFLite FLOAT | 30.7；ONNX W8A16 19.3 |
| Galaxy S25（8 Elite/SM8750 层级） | DA V2 Small | TFLite FLOAT | 20.8；ONNX W8A16 14.5 |
| Galaxy S26（2026 旗舰层级，最接近 SM8850P 代际） | DA V2 Small | TFLite FLOAT | 16.0；ONNX W8A16 11.9；QNN W8A16 12.4 |
| Snapdragon 8 Elite Gen 6 QRD | DA V2 Small | ONNX W8A16 | 9.5（Extreme Gen6 为 5.3） |
| Snapdragon XR2 Gen 2 | DA3-small 518² | TFLite FLOAT | 98.8（ONNX 88.3） |
| Galaxy S26 | DA3-small | TFLite FLOAT | 29.4（ONNX 27.3） |
| Galaxy S25 | DA3-small | TFLite FLOAT | 36.4 |
| Snapdragon XR2 Gen 2 | MiDaS-small 256² | TFLite FLOAT / W8A8 | 5.0 / 1.4 |
| Galaxy S26 | MiDaS-small | TFLite FLOAT / W8A8 | 1.2 / 0.5 |
| Galaxy S25 | MiDaS-small | TFLite FLOAT / W8A8 | 1.4 / 0.6 |
| SA7255P ADP（CPU 对照） | DA V2 Small | TFLite FLOAT/CPU | 1249.0 |

注意：QAI 网页对 DA V2/V3 同时显示 “This model is currently not supported on any Mobile chipset” 横幅与一长串支持芯片/设备列表（含 8 Gen 1/2/3、888、8 Elite 系列、Galaxy S21–S26），二者矛盾，应以 `perf.yaml` 中实际 Passed 的 profile job 与 `qai-hub-models` CLI 实测为准；DA3 配方的 `24.7M/94.3MB` 与官方 DA3 仓库 `DA3-SMALL 0.08B/137MB safetensors` 不一致，导出的具体 checkpoint 需在 `model.py`/`manifest.yaml` 中核对（列入待验证）。[QAI Hub DA V2](https://aihub.qualcomm.com/mobile/models/depth_anything_v2) · [QAI Hub DA V3](https://aihub.qualcomm.com/mobile/models/depth_anything_v3)

**3.4 其他后端。** NCNN 有 [`FeiGeChuanShu/ncnn-android-depth_anything`](https://github.com/FeiGeChuanShu/ncnn-android-depth_anything)（74 stars，DA V1/V2 Android demo）；ONNX Runtime 直跑有 [`shubham0204/Depth-Anything-Android`](https://github.com/shubham0204/Depth-Anything-Android)（Apache-2.0，V2 Small 的 256/512 输入与 uint8 变体，未配置 EP、无基准）；DA3 的 QNN 原生 Android 尝试 [`WongJeYi/CamDepth`](https://github.com/WongJeYi/CamDepth)（CameraX+JNI+AHardwareBuffer 零拷贝、QAIRT 2.26、MinSDK29、518²，但只声称相机流锁定 60 FPS、未给深度推理 FPS、无 LICENSE 文件、2 stars，只能作工程参考不能直接依赖）。**MNN 路线：本次用 GitHub 搜索未找到高星/官方的 Depth Anything MNN 移动端部署项目或基准（“未找到公开来源”）；MNN 本身支持 CNN 深度模型，但需要自行转换与验证算子。** Apple CoreML 资产对 Android 无直接用途，但 `apple/coreml-depth-anything-v2-small` 的多精度包说明 Small 模型在移动端量化到 INT8/P8 是成熟路径。

**3.5 映射到 B3110 的预期与必须实测项。** 本机 `getprop` 实测 `ro.soc.model=SM8850P`、`ro.board.platform=canoe`、Android 16；仓库实机文档已核验 8 核 Oryon（6×3.63 GHz + 2×4.61 GHz）、Adreno 840 Vulkan 1.4/OpenCL、`/dev/fastrpc-cdsp` 与 `libcdsprpc.so` 存在，但 `/vendor/lib64` 未见 `libQnnHtp*`/`libSNPE`（QNN 运行时需随 APK 自带），HTP 架构代际（v75/v79 或更新）未从只读属性直接确认。SM8850P 与 QAI 基准中 Galaxy S26/8 Elite 代际的对应关系没有官方公开页面直接确认（媒体仅称“骁龙至尊空间计算处理器”、第三代 Oryon、3nm、Hexagon NPU），因此**上表 S26 数字只能作为同代际代理，不能当作 B3110 实测**；建议在设备上用同一模型/同一输入做 `OrtRun`/LiteRT 计时、热稳定性与功耗测试（仓库已有 `DeviceMediaTest` 报告后端与推理用时的钩子和 `SM8850P_OFFLINE_BENCHMARKS.md` 的压测规范）。[VR陀螺芯片稿](https://www.vrtuoluo.cn/546604.html)

### 4. DIBR 立体合成与观感工程（复刻 Depthray 的真正核心）

综合 Moonlight XR 的公开实现文档与我们 Parallax Studio 现有 `StereoConverter`（按深度逐像素重投影、近处覆盖远处、遮挡区向相邻背景取样、最大视差限单眼画宽 2%、照片长边 1024/眼、视频 640、透明 Alpha 保留），建议把管线升级为以下生产级形态：

1. **解码与纹理零拷贝**：MediaCodec 硬解到 `Surface`/`HardwareBuffer`，深度输入用 GL/Vulkan 降采样到模型尺寸（ZipDepth 512×288 或 DA V2 384/518），避免 Bitmap 拷贝；现有 `MediaInput` 走系统文件选择器 `content://` 的路径保留。
2. **异步深度线程 + 速率 governor**：深度与显示解耦，目标深度率 30–60 张/s（NPU 档）或 20 张/s（GPU 档兜底）；维护“最新帧邮箱”，过慢时跳过过时帧（Parallax 已有“处理过慢跳过过时帧”语义）。
3. **时域一致性**：深度图做指数低通 + 逐像素时间平均，场景切分（帧差/直方图）时重置；对深度图做边缘保持滤波（双边/引导滤波）后再上采样到渲染分辨率——Moonlight 用“颜色引导的四分分辨率上采样”，我们可在 Vulkan compute 或 GLSL 实现。
4. **遮挡感知 gather warp**：正向 splat 易出洞，gather 式按视差采样左右眼；对遮挡露出区域从邻近背景采样；左右眼视差方向与眼序必须用已知标记测试片验收（仓库 `OS6_APP_EXPLORATIONS.md` 已计划“同一张带左右眼标记的已知测试片核对眼序”）。
5. **视差参数舒适区间**：默认分离从我们现在的 2% 上限收紧到 Moonlight 盲测值（约帧宽 0.5–0.6%，对应 1080p 眼宽约 10–12 px），提供 舒适/标准/强 三档与“景深强度 + 出屏量（convergence）”两个独立滑块；强度归零必须输出完全相同的原图（现有测试已覆盖）。
6. **边缘与字幕保护**：字幕/UI 层不参与 warp 或单独合成（Depthray/Thru3D 都把字幕作为独立能力；iw3 社区也指出 DA 类模型在前后景边缘产生伪影）；可对高对比边缘做视差衰减。
7. **质量档位与模型热切换**：`极速`（快速色彩估深或 ZipDepth 256 INT8 CPU/NPU）、`均衡`（ZipDepth 512×288 FP16 GPU 或 A16W8 NPU 320）、`高质量`（DA V2 Small 518 W8A16 NPU 或 DA3-SMALL）；会话开始前选定模型（与 Moonlight 一致，避免运行时切换 delegate 状态问题）。
8. **验收指标**：除单元测试的视差方向/翻转一致性/重复误差外，增加真机 `androidTest` 输出每模型后端、P50/P95 推理 ms、深度率、warp GPU ms、丢帧、温度；用公开测试片（沙丘照片、Sintel 片段、自制 SBS 眼序片）做主观评审矩阵（快速横移、前景边缘、字幕、运动模糊）。

### 5. 格式层：SBS、MV-HEVC 与空间照片

- **SBS/上下排列的工程约定**：Half SBS 把每眼压缩到半宽（兼容性最好，老 VR 设备/3D 电视常用，iw3 用 `--half-sbs` 并建议文件名加 `_3dh_`）；Full SBS 保持每眼全分辨率（1080p/眼 = 3840×1080 整帧；4K/眼 = 7680×2160）。iw3 的自动输出后缀 `{名}_LRF_Full_SBS` 被 SKYBOX、DeoVR、Pigasus 等识别；DeoVR 认 `SBS`/`LR`（`LRF` 似乎不识别）。眼序（左/右）必须可手动交换并按文件记忆——Depthray 商店页明确“手动设置会按文件记忆”。[iw3 README](https://github.com/nagadomi/nunif/blob/master/iw3/README.md)
- **MV-HEVC（Apple 空间视频）**：MV-HEVC 是 HEVC 第二版（2014-10）加入的多视图扩展，Multiview Main profile 的基础层兼容普通 HEVC Main；Apple 空间视频用它在一个 MP4/MOV 中携带左右两个视图与空间元数据，iPhone 15 Pro 起原生录制、相机 App 限制 **1080p30**（第三方 Spatialify 可做到 1080p60 HDR / 4K30），iPhone 15 Pro/16 支持空间照片与视频，在 Apple Vision Pro 的照片 App 中观看；Vision Pro 自身的“立体 3D 主相机系统”为 18 mm ƒ/2.00：当前官网规格页（M5/R1 版，2026-12-04 复核）标注 **6.5 stereo megapixels**，2024 年初代 M2 版规格为 5 stereo megapixels；两代均可拍空间照片/视频。[HEVC 维基](https://en.wikipedia.org/wiki/High_Efficiency_Video_Coding) · [MacRumors：Spatialify 与 1080p30 限制](https://www.macrumors.com/2024/03/29/spatialify-iphone-app-better-quality-spatial-video/) · [MacRumors：iPhone 15 Pro/16 空间照片视频指南](https://www.macrumors.com/how-to/iphone-16-capture-spatial-photos-video/) · [Apple Vision Pro 规格](https://www.apple.com/apple-vision-pro/specs/)
- **MV-HEVC ↔ SBS 工具链**：`megabars/SpatialConverter`（macOS 14+/Swift，AVFoundation 主路径 + FFmpeg 回退，Metal/CoreImage 合成，输出 3840×1080 SBS `{name}_SBS_LR.mp4`，H.264/H.265，高/中/紧凑码率 35/20/10 Mbps（H.264）与 20/12/6 Mbps（H.265），音频直通）；`raydeoliveira/stereoweave`（Swift 6 原生、零外部依赖，VideoToolbox 双向转换在 M4 Max 验证，另有 Metal 的 Full/Half SBS、TAB、行/列交错、棋盘格、柱镜、RGB-D DIBR 布局与 MCP server，MV-HEVC 转换为 $29 Pro 功能）。这两个工具说明“MV-HEVC 解包成 SBS”在桌面端已是成熟动作；头显端我们可直接用 MediaCodec 解 MV-HEVC 多视图或先在 CLI/Mac 侧转码。[SpatialConverter](https://github.com/megabars/SpatialConverter) · [StereoWeave](https://github.com/raydeoliveira/stereoweave)
- **PICO 生态格式**：官方 `PICO-Spatial-SDK-Sample-SpatialVideo` 是 PICO OS 6 参考应用，演示 4K/8K SBS 立体播放、平面面板与 360° 球幕双模式、Spatial UI；`VideoMaterial` 支持单视、左右并排与多视图布局（我们 Parallax Studio 现用 Spatial SDK 6.3.4 的 `StereoImage(ImageBitmap, TextureLayout.SideBySide)`）。系统 PICO 本地播放器产品页列出 MV-HEVC 与实时 2D→3D；第三方 Thru3D 兼容空间照片与 MV-HEVC 并可调人物透视；Kandao XR 支持看到科技相机的空间视频/3D 照片；官方科研格式 `Pico-Developer/SpatialMP4` 封装双目 RGB + 6DoF + IMX611 dToF 深度 + 内外参（仓库 #9 蓝图已调研）。[PICO SpatialVideo 样例](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo) · [Depthray/Thru3D/4XVR 商店记录见 OS6_APP_EXPLORATIONS.md](../../../docs/OS6_APP_EXPLORATIONS.md)
- **空间照片的端侧机会**：B3110 有 12 颗摄像头 + 1 颗 dToF 深度传感器与 PICO Luna 协处理器（媒体稿），未来可做“空间照片导入→深度校验/重制→双眼视差微调”；短期先支持读取 Apple 空间照片/普通双目 JPEG（左右排列）并提供眼序与强度控制。[VR陀螺](https://www.vrtuoluo.cn/546604.html)

### 6. 开源转换工具 iw3/nunif：离线生产后端与功能参照

iw3 是 nagadomi/nunif 仓库中的个人 VR 向工具，目标是“把任意 2D 图片/视频转成 SBS 3D”，README 明确列出的深度模型后端（2026-12-04 抓取的 master 版第 13 行）：ZoeDepth、Depth-Anything（V1）、Depth-Anything-V2、Apple Depth Pro、Distill Any Depth、Video-Depth-Anything、Depth Anything 3；立体生成用基于 `grid_sample` 的轻量模型。关键工程细节：

- 命令行 `python -m iw3 -i <输入> -o <输出>`；首次运行下载大模型到 `NUNIF_HOME`；不同深度模型的视差变换公式不同（ZoeD 与 Any_S/B/L 不可共用同一数值）。
- 作者经验：DepthAnything 深度准确，但立体生成在前后景边缘产生伪影（与我们 DIBR 验收重点一致）。
- 视频格式：MP4 高兼容；AVI 无损供自编码；编码器 `libx264`、`h264_nvenc/hevc_nvenc/av1_nvenc`、`h264_qsv/hevc_qsv`、`h264_amf/hevc_amf`、`h264_vaapi`（需自构 PyAV）；解码后端 `cuda`（NVDEC，限 yuv420p/yuv420p10le 与有限滤镜）/`cuda_hwdownload`/软件回退；HDR 10-bit 输出设置；透明通道 WebM/VP9 Alpha 或 MKV/FFV1，否则绿幕兜底。
- 立体布局：Full SBS（默认自动 `_LRF_Full_SBS`）、`--half-sbs`（`_3dh_`）、`--tb/--half-tb`、`--vr180`（VR180 等距柱状，可传 YouTube）、`--cross-eyed`、`--anaglyph`（红青）。
- 时序：前瞻缓冲参数为 `--ema-buffer`（argparse 默认 30；README“Lookahead Buffer Size”：30 = 30 FPS 下 1 秒，150 = 5 秒；2026-12-04 核对 `iw3/utils.py` 参数名，旧稿误写为 `--buffer-size`）；可复用 VideoDepthAnything 的时序状态；默认限 30 FPS，`--max-fps 128` 可放开（60fps 处理时间约翻倍）。
- 生态组件：`iw3.desktop` 捕获 PC 桌面实时转 3D 并经 Wi-Fi 串流（“realtime”）；`iw3-player` 是自托管 WebXR 立体播放器，流式播放 iw3 产物。
- 许可：仓库 MIT；但 Windows 包所用 PyAV wheel 可能捆绑 GPL 版 FFmpeg，分发二进制需注意；工具链 Python 3.12 + CUDA 12.6，另有 ROCm/XPU/macOS/Windows/Ubuntu 安装路径。[iw3 README](https://github.com/nagadomi/nunif/blob/master/iw3/README.md) · [nunif 仓库](https://github.com/nagadomi/nunif)

对我们的用途：① 作为 `spacepro` CLI 的可选离线转换后端（Mac/PC 上批量把片库转 Full SBS，再经 GazeDrop/SMB/NVMe 进头显）；② 作为模型菜单与参数语义的参照（我们端侧模型选择可对齐 iw3 的模型命名与视差公式）；③ 其 `iw3.desktop`+`iw3-player` 证明“PC 实时转换+WebXR 播放”路线，但我们的差异化是**头显端原生 NPU 实时**，不依赖 PC。

### 7. 社区与市场信号（媒体/社区说法，非官方数据）

- Depthray 在 PICO 中国店 91% 好评/114 评、¥59.9 内购，且同时上架 Meta Quest（体验 ID 1343679048826072）与 PICO 全球店，官网称 “Free to try, one purchase unlocks it for good”——一次性买断、跨平台、无订阅是该品类已被接受的商业模式。[PICO 中国店](https://store.picoxr.com/cn/detail/1/7687668893993123845) · [Meta Quest 店](https://www.meta.com/en-gb/experiences/depthray-3d-video-player/1343679048826072/)
- `moonlight-android-xr` 541 stars、最近提交 2026-10-05（2026-12-04 GitHub API 复核；仓库 2026-08-12 建仓后约七周内高频迭代，旧稿“2026-12-03 仍有提交”系与 tB0nE/nightfall 的最新提交日混淆）；其 README 记录的 Quest 3/Pico 4 Ultra 实测与“任意 2D 游戏零 PC 改造变 3D”的定位，是本主题最强的开源社区信号；仓库文档已记录 Reddit `r/MoonlightStreaming`/`r/virtualreality`/`r/PicoXR` 对该项目的热潮（见 `docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` #8）。
- Apple Depth Pro 发布时 VentureBeat 报道在 HN 获 112 分（HN Algolia API 实测 112 分/20 评论，故事日期 2024-10-05）；Depth Anything 3 发布后出现 ROS2 TensorRT（667 stars，最近提交 2026-08-21，2026-12-04 API 复核；旧稿“2026-11-25 更新”未能在仓库提交记录中证实）、DeepStream、QNN Android 等一批快速移植，说明 2025Q4–2026 深度模型部署生态正在向 V3/端侧 NPU 迁移。[HN 检索 API](https://hn.algolia.com/api/v1/search?query=Depth%20Pro%20Apple) · [ros2-depth-anything-v3-trt](https://github.com/ika-rwth-aachen/ros2-depth-anything-v3-trt)
- 本次 Reddit 直连 JSON 被 403 拦截、WebSearch 预算被并行 sweep 代理耗尽，未能新增 Reddit 原帖数据；现有仓库文档已沉淀大量 Reddit/B站信号，本报告不重复。

## 来源表（标题 | URL | 日期 | 要点）

| 标题 | URL | 日期 | 要点 |
|---|---|---|---|
| Depthray 3D 视频播放器（PICO 中国商店） | https://store.picoxr.com/cn/detail/1/7687668893993123845 | v1.1.6 更新 2026-11-20；访问 2026-12-04 | ¥59.9 解锁、91%/114 评、格式/源/字幕/音频/隐私全量功能、兼容机型 |
| Woodford XR 官网（首页/apps） | https://www.woodfordxr.com/apps.html | 版权 2026；访问 2026-12-04 | Woodford=Sean Gilleece；Depthray 上 Quest+PICO；FOSS 项目清单含 moonlight-android-xr |
| Gilleece/moonlight-android-xr | https://github.com/Gilleece/moonlight-android-xr | 最近提交 2026-10-05；541 stars（2026-12-04 API 复核） | 完整端侧 2D→3D 管线、ZipDepth/MiDaS TFLite 资产（三个模型文件大小与 SHA-256 前缀已独立下载复算一致）、Quest3 时延、视差/调度参数、GPLv3 |
| Gilleece/depthray-libdsm | https://github.com/Gilleece/depthray-libdsm | 2026-11-18 更新 | Depthray 的 SMB 客户端库构建配方 |
| tB0nE/nightfall | https://github.com/tB0nE/nightfall | 最近提交 2026-12-03；120 stars（2026-12-04 API 复核） | GPLv3 VR 游戏/桌面串流客户端；Depthray edgepad 模型署名的 Nightfall 作者 |
| fabiotosi92/ZipDepth | https://github.com/fabiotosi92/ZipDepth | ECCV 2026（2026-06 录用，2026-07 发布） | 6.1M、DA V2 Large 蒸馏、14.1M 对数据、双权重、RTX3090 速度、ONNX 导出、MIT |
| ZipDepth 论文 | https://arxiv.org/abs/2607.08771 | 2026-07 | “Bringing Lightweight Zero-Shot Monocular Depth Anywhere, on Any Device” |
| ZipDepth QNN SM8350 移植 | https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350 | 最近提交 2026-07-14（最后推送 2026-07-22；2026-12-04 API 复核，旧稿“2026-09-30 更新”未证实） | SM8350/Hexagon v68 + QNN 2.48 + ORT 1.27 QNN EP；七档量化时延表与 README 逐行一致；0BSD/MIT/Qualcomm 许可 |
| DepthAnything/Depth-Anything-V2 | https://github.com/DepthAnything/Depth-Anything-V2 | 论文 2024-06（NeurIPS 2024） | Small 24.8M Apache；Base/Large/Giant CC-BY-NC；518 输入；CoreML/ONNX/Android 社区链接 |
| DepthAnything/Video-Depth-Anything | https://github.com/DepthAnything/Video-Depth-Anything | 2025-01-21 发布；CVPR 2025 Highlight | 28.4/113.1/381.8M；A100 时延表；流式模式质量下降；Small Apache |
| ByteDance-Seed/Depth-Anything-3 | https://github.com/ByteDance-Seed/Depth-Anything-3 | 2025-11-14 首发；2025-12-11 Streaming | DA3 全系参数/许可/能力；SMALL/BASE/MONO/METRIC Apache；Giant/Nested NC；arXiv:2511.10647 |
| Apple ml-depth-pro | https://github.com/apple/ml-depth-pro | 2024-10 发布 | 米制深度+焦距；0.3 s/2.25 MP（标准 GPU）；Apple 自定义许可 |
| Depth Pro 权重 | https://ml-site.cdn-apple.com/models/depth-pro/depth_pro.pt | CDN last-modified 2024-10-02；HEAD 实测 | 1,904,446,787 字节（约 1.90 GB） |
| isl-org/MiDaS | https://github.com/isl-org/MiDaS | 仓库 2025-08-25 归档；v3.1 为 2022-12 | 全系模型参数/RTX3090 FPS 表；MIT；OpenVINO CPU 22 FPS |
| HuggingFace depth-anything 组织 API | https://huggingface.co/depth-anything | 访问 2026-12-04 | DA V2/DA3/VDA 权重文件与实测字节数、license 元数据 |
| onnx-community/depth-anything-v2-small | https://huggingface.co/onnx-community/depth-anything-v2-small | 访问 2026-12-04 | ONNX FP32/FP16/INT8/Q4 体积 99.1/49.6/27.3/19.1 MB |
| apple/coreml-depth-anything-v2-small | https://huggingface.co/apple/coreml-depth-anything-v2-small | 访问 2026-12-04 | F32/F16/INT8/P6/P8 CoreML 包，Apache-2.0 |
| litert-community/MiDaS-small | https://huggingface.co/litert-community/MiDaS-small | 访问 2026-12-04 | 我们 Parallax 使用的 33.5 MB FP16 TFLite 出处与模型卡 |
| Qualcomm AI Hub Depth-Anything-V2 | https://aihub.qualcomm.com/mobile/models/depth_anything_v2 | 模型配方 tag v0.68.0；perf 工具 QAIRT 2.51（2026-09-29 构建） | 518²/24.7M/94.3MB；全芯片 NPU 基准；W8A16；CLI fetch |
| Qualcomm AI Hub Depth-Anything-V3 | https://aihub.qualcomm.com/mobile/models/depth_anything_v3 | 同上 | da3-small 518²/24.7M/94.3MB/Apache；S26/XR2 基准 |
| Qualcomm AI Hub MiDaS | https://aihub.qualcomm.com/mobile/models/midas | 同上 | MiDaS_small 256²/16.6M；float 63.2/W8A8 16.9 MB；NYU δ1 88.1 |
| qualcomm/ai-hub-models perf.yaml | https://github.com/qualcomm/ai-hub-models/tree/main/src/qai_hub_models/models | 抓取 2026-12-04 | 三份逐设备 profiling 原始 YAML（本报告基准表来源） |
| WongJeYi/CamDepth | https://github.com/WongJeYi/CamDepth | 最近提交 2026-04-16；2 stars（2026-12-04 API 复核，旧稿“2026-10-06 更新”未证实） | DA3 QNN/HTP Android 原生 app；QAIRT v2.26.2.240911、MinSDK29、518²、CameraX+AHardwareBuffer 零拷贝、相机流锁定 60 FPS；无深度 FPS/无 LICENSE |
| shubham0204/Depth-Anything-Android | https://github.com/shubham0204/Depth-Anything-Android | 最近提交 2026-09-07；Apache-2.0（2026-12-04 API 复核，旧稿“2026-11-13 更新”未证实） | ORT 跑 DA V1/V2 Small，256/512 与 uint8 变体，无基准 |
| FeiGeChuanShu/ncnn-android-depth_anything | https://github.com/FeiGeChuanShu/ncnn-android-depth_anything | 访问 2026-12-04；74 stars | ncnn 版 DA V1/V2 Android demo |
| nagadomi/nunif（iw3） | https://github.com/nagadomi/nunif | master README 抓取 2026-12-04；MIT | 2D→SBS 工具；7 类深度后端；全格式/编码器/时域/desktop/player |
| raydeoliveira/stereoweave | https://github.com/raydeoliveira/stereoweave | v0.1.0；访问 2026-12-04 | Apple Silicon MV-HEVC↔Full-SBS VideoToolbox CLI/MCP；$29 Pro；Metal DIBR 布局 |
| megabars/SpatialConverter | https://github.com/megabars/SpatialConverter | 访问 2026-12-04 | MV-HEVC→SBS 3840×1080 macOS app；码率预设；AVFoundation+FFmpeg |
| Wikipedia: High Efficiency Video Coding | https://en.wikipedia.org/wiki/High_Efficiency_Video_Coding | 访问 2026-12-04 | HEVC v2（2014-10）加入 MV-HEVC 多视图扩展与 Multiview Main profile |
| MacRumors 空间视频指南索引 | https://www.macrumors.com/guide/spatial-video/ | 含 2023-09/2024-03/2024-09 文章 | iPhone 原生空间视频 1080p30；iPhone 15 Pro/16 支持空间照片视频；Vision Pro 2024-02 上市 |
| Apple Vision Pro 技术规格 | https://www.apple.com/apple-vision-pro/specs/ | 访问并复核 2026-12-04（当前 M5/R1 版） | 立体 3D 主相机 18mm ƒ/2.00、**6.5 stereo MP**（当前页；初代 M2 版为 5 stereo MP），空间照片/视频采集 |
| Pico-Developer SpatialVideo 样例 | https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo | 访问 2026-12-04 | PICO OS 6 官方 SBS 4K/8K 空间视频播放参考 |
| PICO VideoMaterial 开发指南 | https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/ | Spatial SDK 6.3.4 | 单视/SBS/多视图布局与空间视频播放 |
| VR 陀螺：骁龙至尊空间计算处理器赋能 PICO Space Pro | https://www.vrtuoluo.cn/546604.html | 2026-12-02 | 发布日、3nm/第三代 Oryon/Adreno/Hexagon、MV-HEVC、8K×8K、264g、3840×3552/眼、12 摄+dToF |
| VentureBeat：Apple releases Depth Pro | https://venturebeat.com/ai/apple-releases-depth-pro-an-ai-model-that-rewrites-the-rules-of-3d-vision/ | 文章 2024-10-04 PT（Michael Nuñez）；HN 故事 2024-10-05 | Depth Pro 发布媒体报道（HN Algolia 实测 112 分/20 评论；WebFetch 复核全文可达，“2.25-megapixel maps”“0.3 seconds on a standard GPU”与原文一致） |
| ika-rwth-aachen/ros2-depth-anything-v3-trt | https://github.com/ika-rwth-aachen/ros2-depth-anything-v3-trt | 最近提交 2026-08-21；667 stars（2026-12-04 API 复核，旧稿“2026-11-25 更新”未证实） | DA3 TensorRT ROS2 节点，V3 部署生态信号 |
| 本机设备与 APK 只读核对 | adb `getprop`/`pm path`/`adb pull` + zipfile 哈希；设备 B3110 | 2026-12-04 | SM8850P/Android16；Depthray v1.1.6 模型资产与 Moonlight 字节级同源；运行时为 LiteRT GPU |

## 可落地的点子（按价值排序）

### 点子 1（最高价值，S→M）：把 Parallax Studio 升级为“NPU+GPU 双后端、ZipDepth/DA V2 双模型、时序稳定”的实时立体引擎
- **做法**：① 模型层新增 ZipDepth `zipdepth_base_npu` 导出的 512×288 FP16 TFLite（直接复用 Moonlight 已验证的转换改写思路，用我们自己的导出脚本，权重 MIT 并校验 SHA/随附许可证）与 DA V2 Small INT8/FP16 ONNX；② 推理后端抽象 `DepthBackend`：LiteRT GPU delegate（Adreno 840，第一阶段）→ ONNX Runtime 1.24.4+ QNN EP（第二阶段，自带 QAIRT `libQnn*.so` 与匹配 B3110 HTP 的 context 二进制，先用 QAI Hub `fetch` 资产或在 Mac 上用 QNN converter 编译）→ XNNPACK/CPU 兜底；③ 视频管线加异步深度线程、时域低通+场景切分、颜色引导上采样、遮挡感知 gather warp、深度率 governor（目标 30–60/s，兜底 20/s）；④ 视差默认 0.6% 帧宽、三档舒适预设 + 强度/出屏双滑块 + 眼序交换/记忆；⑤ `androidTest` 输出后端/P50/P95/深度率/warp ms/丢帧。
- **所需能力**：Kotlin/Android、LiteRT 与 ONNX Runtime QNN、NDK/C++、GLSL 或 Vulkan compute DIBR、MediaCodec/HardwareBuffer、模型量化与 QNN 工具链（Mac 上可装 QAIRT/AI Hub CLI）、真机性能调优。
- **验收**：B3110 上 1080p 源、ZipDepth 档稳定 ≥60 深度张/s 或端到端 90 Hz 显示不丢合成帧；DA V2 高质量档 ≥30 深度张/s；主观评审矩阵通过。
- **对应文件**：`examples/stereo-viewer/`（`MonocularDepth.kt`、`StereoConverter.kt`、`StereoSurface.kt`、`ViewerController.kt`、`scripts/prepare_model.py`、`MODEL.md`）。

### 点子 2（高价值，M）：产品化“视差放映室 / Parallax Cinema”——对标并超越 Depthray 的全格式立体播放器
- **做法**：在点子 1 的引擎上补齐播放器产品面：全格式识别与记忆（Full/Half SBS、TB、VR180/360、MV-HEVC）、Media3/MediaCodec 硬解 4K（HDR10/HLG，杜比视界列为待验证）、SMB/DLNA 与 Jellyfin/Plex/Emby（可先做 SMB+本地+USB，复用 `spacepro` 生态与 GazeDrop 投递）、外挂/内嵌字幕（SRT/ASS/WebVTT 先行，PGS/DVB 后做）、多影院环境（可用现有 Compose/Spatial SDK 做轻量环境，不必学 Depthray 塞 200 MB ASTC）、手势+手柄、无账号无分析隐私承诺；免费版（本地+MiDaS/ZipDepth 标准档）+ 一次性解锁（NPU 高质量模型、MV-HEVC、NAS、影院环境，定价参考 ¥30–68 与 Depthray ¥59.9）。
- **差异化卖点**：B3110 NPU 专属高质量档（DA V2/DA3）、开源核心（GitHub 吸星+信任）、CLI/脚本可批量预处理、与 GazeDrop 无缝收片、明确的眼动/舒适度设置与评测报告。
- **所需能力**：Android 媒体栈、网络协议（SMB 可用 jcifs/libdsm 思路）、Spatial Compose 6.3.4、UI/UX 多轮评审、商店上架材料（见同 sweep 的 `pico-dev-account.md`/`pico-official-dev.md`）。
- **变现/比赛**：PICO Store 付费下载 + Early Access；投 PICO 官方比赛与 Global Devpost（“Best Mobile/Web App Port”类）；开源版冲 GitHub。

### 点子 3（高杠杆，S）：给 pico-space-pro-kit CLI 增加 `spacepro depth` / `spacepro stereo` 工具族与 B3110 深度基准榜
- **做法**：新增 `internal/depth` 模块并注册到 `cmd/spacepro/main.go`（与 `gaming`/`cast`/`gazedrop` 同级）：
  - `spacepro depth bench --model zipdepth|dav2small|midas --backend litert-gpu|ort-qnn|cpu`：通过 adb 在已连 B3110 上推送模型与基准 APK/Instrumentation，采集 P50/P95 ms、后端、温度、内存，输出 `--json`；
  - `spacepro depth models list|fetch|verify`：维护模型清单（名称、URL、字节数、SHA-256、许可证、商用标记），校验后放入 `examples/stereo-viewer` 或设备目录；
  - `spacepro stereo convert`：Mac/主机侧封装 iw3（或调用我们自己的 ONNX 管线）把单目片转 Full SBS/MV-HEVC，支持 `--layout full-sbs|half-sbs|tb|vr180`、`--max-fps`、硬件编码；
  - `spacepro stereo verify <file>`：生成/检查眼序测试片与视差标定图（左右标记、棋盘、深度梯度），对接 `xr capture-shot` 截图评审；
  - `spacepro gaming stereo`：在 `internal/gaming` 已有 moonlight-android-xr 条目基础上，增加“一键侧载 moonlight-android-xr / 构建我们的 Clean-room 立体串流管线”的配方与验收清单。
- **所需能力**：Go cobra CLI/MCP 注册（64 工具契约）、adb 自动化、模型清单与校验、可选 Python/uv 脚本封装 iw3；遵守“只写本报告文件”的本次任务边界，实现属于后续任务。
- **价值**：把本次调研的模型/基准/许可证知识固化为仓库可执行资产，也是公开仓库独有的“SM8850P 深度推理基准”内容营销点。

### 点子 4（中高价值，M/L）：端侧实时 2D→3D 游戏舱（#8 蓝图的可执行切片）
- **做法**：第一切片直接侧载/构建 `Gilleece/moonlight-android-xr`（GPLv3，可开源分发）在 B3110 上验证 ZipDepth 512×288 GPU 档与 90/120 Hz 合成，记录我们设备的真实 ms；第二切片用我们 Parallax 引擎做独立 OpenXR/Vulkan 立体串流客户端（Clean-room，MIT 模型），接入 Apollo/Sunshine/Moonlight 流与 MS2130 UVC/DP 信号；内置 DualSense 音频守护（仓库已有 `internal/gaming` 与文档结论）、深度率 governor、视差预设。
- **所需能力**：OpenXR C++/Vulkan、Moonlight 协议/ MediaCodec、低延迟管线、手柄/音频路由、性能 profiling（Perfetto）。
- **与报告关系**：本报告的模型基准与 DIBR 参数直接是该项目的技术选型依据。

### 点子 5（中价值，M）：Spatial Media Kit——MV-HEVC/空间照片导入、转换与校验工作流（联动 GazeDrop）
- **做法**：做一组 CLI + 头显端导入器：Mac 端用 StereoWeave/SpatialConverter/iw3 或自研 FFmpeg+MV-HEVC 解包把 Apple 空间视频/空间照片转成 PICO 友好的 Full SBS/标准格式；通过 GazeDrop（`:9499`，已有系统分享接收与落盘证据）或 SMB/NVMe 投递；头显端 Parallax 播放器识别 MV-HEVC（MediaCodec 多视图或先转 SBS）与双目 JPEG；提供“眼序/视差/舒适度”一键校验与报告。可产出公开测试素材集（自制 SBS 眼序片、深度梯度图、MV-HEVC 样片清单）。
- **所需能力**：FFmpeg/MP4Box/MV-HEVC 概念、macOS VideoToolbox 可选、Android MediaCodec、GazeDrop 协议对接。

### 点子 6（中价值，S/M）：离线高质量“深度预处理服务”（DA3/VDA + 时序）作为播放器 Pro 云/本地增强
- **做法**：在 Mac/PC（或用户的 VPS 不涉及）上用 iw3 的 DA3/Video DA 后端或官方仓库做离线转换，输出时序更稳、边缘更好的 SBS/MV-HEVC；`spacepro stereo convert` 封装；未来可做“头显端实时轻模型 + 主机端高质量重制”的双档。注意 DA3 Large/Giant 与 VDA Base/Large 是 CC-BY-NC，商业产品只能用 Apache 的 Small/Base/MONO 或 ZipDepth/DA V2 Small。
- **所需能力**：PyTorch/CUDA（Mac M 系列 MPS 亦可跑 Small）、视频流水线、许可证合规。

### 点子 7（低成本高传播，S）：发布“PICO Space Pro / SM8850P 单目深度模型基准报告”与开源模型包
- **做法**：用点子 3 的 bench 工具在真机跑 ZipDepth/DA V2 Small/DA3-SMALL/MiDaS 的 LiteRT GPU 与 ORT-QNN 后端，公开 P50/P95、帧率、功耗、热降频、深度图质量样例（同图对比），写成仓库文档 + 中英双语博客/B站/知乎；把转换好的 TFLite/ONNX 资产（MIT/Apache 权重）与校验脚本放进 `examples/stereo-viewer` 或独立 `depth-models` 目录。
- **价值**：填补“SM8850P NPU 深度基准”公开空白（QAI 列表尚无 SM8850P/B3110），吸引 GitHub stars 与比赛评委。

### 点子 8（探索，L）：把单目深度能力反哺空间交互与其他 companion 应用
- **做法**：深度图不仅用于立体播放，还可作为 MR 场景理解信号：NetSight MR 的 live video stream deck 可叠加端侧深度/障碍物层级；Neon Coaster 可把任意 2D 赛道/视频素材实时立体化或用深度做碰撞/遮挡；HoloVoice 的 3D 字幕锚定可参考深度图做“字幕贴在场景深度”而非固定扬声器；Persona/Buffin/OpenLark 客户端中的视频/图片消息可一键“在 Parallax 中立体打开”（通过 `content://`/App Function 联动，仓库已有 294 个 App Functions 与 `xr app-function` 机制）。
- **所需能力**：跨应用 Intent/App Function、共享模型服务（可选）、各项目仓库协作。

## 对现有项目的启示

- **pico-space-pro-kit CLI / MCP（`cmd/spacepro`、`internal/*`、64 个 MCP 工具）**：本报告最直接的落点是新增 `depth`/`stereo` 命令族（点子 3），把模型清单、SHA/许可证校验、真机基准、iw3 封装、眼序校验纳入 CLI 与 MCP 契约；`internal/gaming/gaming.go` 已有 moonlight-android-xr 条目（第 99–104 行），可升级为带本报告参数的立体管线配方；`internal/cast` 的 `spatial-shot`/`camera` 与 `internal/xr` 的 `capture-shot` 可作为深度图/双眼截图验收工具。所有新命令遵循仓库只读优先、`--json/--ndjson`、脱敏与安全护栏约定。
- **examples/stereo-viewer（Parallax Studio / 视差放映室）**：这是本主题的主载体。现状（MiDaS v2.1 small 256 FP16 + LiteRT 1.4.2 GPU/XNNPACK/CPU、自研色彩估深与 DIBR、`StereoImage(SideBySide)`、2% 视差上限、照片 1024/视频 640 长边、设备测试钩子）已经是正确骨架；按第 4 节升级模型（ZipDepth 512×288 首选）、后端（ORT-QNN 第二阶段）、时序与 warp 质量、视差舒适参数与质量档位即可形成对 Depthray 的代际超越。`MODEL.md` 的“权重固定版本+SHA-256+许可证随 APK+离线构建”做法应延续到新模型，并在 `ATTRIBUTION.txt` 中补 ZipDepth（MIT）、DA V2 Small（Apache-2.0）、QNN/QAIRT（Qualcomm 许可）等署名。
- **GazeDrop XR（`:9499`，视线锁定 AirDrop/Agent 上下文胶囊）**：它已验证系统分享接收与落盘（含视频 `content://`），是立体片源/模型包/测试素材进入头显的天然通道；可增加“收到视频后用 Parallax 打开”的联动与大文件（SBS 4K/MV-HEVC、模型包）经无线桥接/USB 的投递建议；`spacepro gazedrop` 命令可加媒体类型校验。
- **HoloVoice XR（`:9488`，离线双语 3D 扬声器锚定字幕，sherpa-onnx/ORT≥1.24.4）**：它已踩过 SM8850P 上 ORT `SIGILL` 的坑，本报告的 ORT≥1.24.4/QNN 经验可直接复用；未来字幕的空间锚定可消费 Parallax 的深度图做深度贴合；两套离线 AI 栈可共享 ORT 运行时与模型推送脚本（`push-offline-models.sh` 模式）。
- **NetSight MR（`:9477`，LAN 扫描/多协议控制/视频流面板）**：其 live video stream deck 可接入 Parallax 深度引擎做“实时 2D 摄像头/流→3D 深度层级”演示；`spacepro netdeck` 隧道体系可承载深度基准服务的回传。
- **Neon Coaster XR（WebXR 过山车）**：可作为“空间小游戏 + 立体深度”的试验场——例如把 2D 视频/轨道素材经端侧深度生成视差，或用深度图增强过山车场景的前后遮挡；WebXR 侧也可参考 iw3-player 的 WebXR SBS 播放思路。
- **Persona / Buffin / OpenLark 头显客户端**：这些客户端中的图片/视频/会议画面可通过 App Function/Intent 调用 Parallax 的“立体打开”；OpenLark 的飞书视频/图片消息在只读合规前提下可作为片源入口（注意公司/第三方数据边界，公开仓库文档不涉及任何内部内容）；Persona/Buffin 的空间 UI 可复用 Parallax 的视差调节交互范式（滑块+即时双眼预览+舒适度归零）。
- **文档与评审流程**：本报告与同 sweep 的 `github-xr-repos.md`、`avp-design-porting.md` 互补（它们未覆盖 Depthray 技术栈与深度模型基准）；建议后续按用户要求对 Parallax Studio 做专门的多角度 Review（UI/UX、交互逻辑、首次上手、无障碍、性能、真机），并把本报告“待验证”项转成可执行的设备测试任务。

## 待验证

1. **B3110/SM8850P 的 Hexagon HTP 架构代际与 QNN 可用性**：需在设备上确认 HTP 版本（尝试 QNN SDK 设备查询、`libcdsprpc`/CDSP 固件字符串或运行 QNN `htp` 示例），据此选择/编译 `v??` context 二进制；验证非 root 下 APK 自带 `libQnnHtp.so`/`libQnnHtpV??Stub.so` 与 FastRPC 命名空间是否正常（仓库已有 llama.cpp Hexagon 命名空间修复记录可参照）。
2. **真机推理基准**：在 B3110 上实测 ZipDepth 512×288（LiteRT GPU 与 ORT-QNN）、DA V2 Small 256/384/518（FP16/INT8/W8A16）、DA3-SMALL、MiDaS 256 的 P50/P95 时延、深度率、warp GPU 时间、端到端帧率、功耗与热降频；QAI 的 Galaxy S26/XR2 Gen2 数字只是代理。
3. **Depthray 实际转换帧率与质量**：本机已装 Depthray，需用已知测试片（眼序标记片、快速横移运动片、字幕/高对比边缘片）在佩戴下实测其转换分辨率、深度率、丢帧、视差档位与眼序；本报告的 APK 静态核对不能替代体验验收（仓库 `OS6_APP_EXPLORATIONS.md` 已列此计划）。
4. **`edgepad_512x288_fp16.tflite` 的图结构与作用**：需用 LiteRT 解释器/`xxd`+模型解析确认它是 ZipDepth 学习上采样头导出还是独立微调深度网络；其许可证文本声称 MIT 且署名 Nightfall，但 Nightfall 上游 GPLv3 与该 MIT 授权的关系需向作者/仓库核实后再复用。
5. **QAI DA3 配方 checkpoint 身份**：`depth_anything_v3` 的 24.7M/94.3MB 与官方 `DA3-SMALL` 0.08B/137MB 不一致，需读 `qualcomm/ai-hub-models/src/qai_hub_models/models/depth_anything_v3/model.py` 与 `external_repos` 确认导出的是哪个权重、量化与精度选项。
6. **MV-HEVC 在 PICO OS 6 / Android 16 上的硬解路径**：MediaCodec 是否直接输出多视图、`com.picoxr.videoplayer` 的 MV-HEVC 实现细节、第三方应用读取 Apple 空间视频 `.mov` 的兼容矩阵；需自制/获取 MV-HEVC 样片真机验证。
7. **Depth Pro 许可证商用边界**：Apple 自定义许可未明确商业授权，上架商店前需法务/Apple 条款确认；在确认前商业产品只用 Apache-2.0/MIT 模型。
8. **MNN/NCNN/NNAPI 后端在 SM8850P 的实际表现**：本次未找到成熟的 MNN Depth Anything 公开基准；NCNN 版仅 DA V1/V2 且无移动端性能数据；NNAPI 在 Android 16 上对这些 ViT/CNN 图的算子覆盖与性能需实测。
9. **Video Depth Anything 移动端可行性**：流式缓存模式在手机 NPU/GPU 上的内存与时延、时序收益是否抵得过质量下降（ScanNet d1 0.926→0.836）；建议先做离线预处理档，不进实时管线。
10. **Parallax Studio 佩戴融合与舒适度**：现有设备测试只验证解码/推理/双眼图差异，佩戴时的双眼融合、视差舒适度、长时间观看疲劳、90 Hz 合成时序仍需真人体验验收（遵循用户的多角度 Review 要求）。
11. **Reddit/社区最新反馈补采**：本次 WebSearch 预算耗尽且 Reddit JSON 直连 403，后续可用 `ego-browser` 或已登录会话补采 r/PicoXR、r/virtualreality 对 Depthray/4XVR/Thru3D/moonlight-android-xr 的最新用户评价与帧率吐槽。

## 事实核查复核记录（2026-12-04 第二轮）

本轮由独立事实核查代理对全文 55 个去重外部 URL 逐一发起 HTTP/API 核验（`curl`、GitHub authenticated API、HuggingFace API、arXiv、HN Algolia API、raw README/源码、Apple CDN HEAD、本机只读 `adb`），其中约 30 个 URL 做了正文/数据级比对。**没有发现死链或编造的 URL**：所有引用地址均真实可达；Meta 商店页对裸 `curl` 返回 400、VentureBeat 返回 429，分别经渲染抓取（页面标题确认为 “Depthray 3D Video Player on Meta Quest”）与全文抓取（标题/日期/0.3 s/2.25 MP 一致）确认，且 Meta 体验 ID 与 Woodford 官网 apps 页的出站链接完全一致。

**逐字/逐数复核通过的高风险内容（举例）：**

- PICO 中国商店页：CNY 59.9、好评率 91%、114 评论、星级分布 72/12/8/4/4、v1.1.6 (2026.11.20)、539.7M、18 种语言、五款兼容机型、格式/HDR/字幕/音频/隐私条款，全部与页面内嵌数据一致；本机 `adb dumpsys` 复核 `com.woodfordxr.depthray` 为 versionName 1.1.6 / versionCode 29 / 首次安装 2026-12-02 20:13。
- 核心“字节级同源”证据独立复算：从 moonlight-android-xr `master` 公开资产重新下载三个 TFLite，大小（12,330,168 / 6,302,104 / 33,204,096 B）与 SHA-256 前 16 位（`677c7eec5c8e3b7f` / `f372bfabb6629d81` / `79859ed7ad7bef11`）与本报告表格完全一致。
- Moonlight README 的 Quest 3 实测（ZipDepth 15 ms 空闲/16 ms 串流、MiDaS 约 24 ms、warp 1.3 ms@1080p/4.7 ms@4K、20 张/s 与 XR2 Gen1 12 张/s、滞后约 50 ms、分离 0.6%/0.5% 盲测、governor 下限 72 Hz、剪影涂抹伪影）逐句命中；`tools/convert_zipdepth.py` 确有 mean reduction、convex head 重述、`DEPTH_TO_SPACE` 三处改写。
- ZipDepth 仓库：6.1M 参数、14,069,951 对/17 域、ECCV 2026（2026-06 录用、arXiv v1 2026-07-09）、RTX 3090 3.9/255、3.2/307、0.8 ms/1317 FPS、双 checkpoint 名称与 MIT “Copyright (c) 2026 Fabio Tosi” 全部一致；两个 `.pth` raw 实测 27,298,978 / 27,295,474 B。
- Depth Anything 3 仓库：2025-11-14 全量发布、2025-12-11 Streaming（<12 GB 显存）、参数表 0.08B/0.12B/0.35B/1.15B/1.40B 与 Apache-2.0/CC BY-NC 4.0 分界一致；arXiv:2511.10647 标题一致。HF 实测 DA3-SMALL 137,248,940 B、DA3-BASE 541,518,028 B、DA3MONO-LARGE 1,336,734,448 B、DA V2 Small pth 99,218,434 B、ONNX 各精度体积、litert MiDaS 33,507,904 B、VDA Small pth 116,440,756 B、DA V2 Base/Large pth 389,961,218 / 1,341,395,338 B，均与正文/表格吻合。
- QAI 三份 `perf.yaml` + `manifest.yaml`：基准表 13 行数字（66.1/33.8/16.0/11.9/12.4/20.8/14.5/30.7/19.3/9.5/5.3/98.8/88.3/29.4/27.3/36.4/5.0/1.4/1.2/0.5/1.4/0.6/1249.0 等）全部可在 YAML Passed job 中复现；QAIRT `2.51.0.260929181845`、LiteRT 1.4.2、24.7M/94.3 MB、MiDaS 16.6M/63.2/16.9 MB/δ1 88.1、配方 tag `v0.68.0`（仓库最新 tag）均属实。
- 其余命中：QNN SM8350 移植七档时延表与 README 逐行一致（QNN 2.48、ORT 1.27、Sony Xperia 1 III、0BSD/Qualcomm 许可）；CamDepth README.rst 的 QAIRT `v2.26.2.240911`/MinSDK29/60 FPS/无 LICENSE/2 stars；StereoWeave 的 $29 Pro、MCP、Swift 6、M4 Max、v0.1.0；SpatialConverter 的 3840×1080、`{name}_SBS_LR.mp4`、35/20/10 与 20/12/6 Mbps；iw3 README 第 13 行七类后端、`_LRF_Full_SBS`/`_3dh_`/`--vr180`/`--cross-eyed`/`--anaglyph`/`--max-fps 128`、buffer 30=1 s/150=5 s；MiDaS 归档横幅 “archived by the owner on Aug 25, 2025” 与 v2.1 Small 21M/90 FPS、v3.1 三档 42M/64、51M/73、345M/5.7、OpenVINO i7-1185G7 640×480 22 FPS；Depth Pro 权重 HEAD `content-length: 1904446787`、`last-modified: Wed, 02 Oct 2024`、LICENSE 恰 47 行；HN Algolia 中 VentureBeat 故事恰 112 分、20 评论、2024-10-05；VR 陀螺 546604 文的 2026-12-02、264 g、3nm、第三代 Oryon、3840×3552/眼、8K×8K、MV-HEVC、12 摄+dToF、PICO Luna 全部命中；Woodford 页面 “Woodford XR is the trading name of Sean Gilleece”、四个 FOSS 仓库链接与 `Gilleece` GitHub 资料姓名一致；HEVC 维基 Version 2（2014-10-29 批准）加入 Multiview Main profile 且基础层兼容 Main。

**本轮已改写的不符内容（旧稿日期/参数错误，均以权威源现值为准）：**

1. 文首记录的本机 adb 设备序列号（硬件唯一标识）属个人设备信息，已从正文删除并改为脱敏表述；全文未发现手机号、住址、密码、邮箱或用户雇主/身份信息；文中出现的 Sean Gilleece/Fabio Tosi 等均为公开项目作者署名，属必要归属。
2. `Gilleece/moonlight-android-xr` 旧稿三处称“2026-12-03 仍有提交/仍更新”，GitHub commits/API 实测最近提交为 **2026-10-05**（541 stars 无误）；2026-12-03 实为 `tB0nE/nightfall` 的最新提交日，系日期混淆，已更正三处。
3. `tB0nE/nightfall` 日期由“2026-12-01 更新”更正为最近提交 **2026-12-03**（120 stars、GPL-3.0 无误）。
4. `meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350` 来源表日期“2026-09-30 更新”不实，更正为最近提交 **2026-07-14**（推送 2026-07-22）。
5. `WongJeYi/CamDepth` 来源表日期“2026-10-06 更新”不实，更正为最近提交 **2026-04-16**（2 stars、无 LICENSE 无误），并补全 QAIRT 精确版本与 MinSDK。
6. `shubham0204/Depth-Anything-Android` 来源表日期“2026-11-13 更新”不实，更正为最近提交 **2026-09-07**（Apache-2.0 无误）。
7. `ika-rwth-aachen/ros2-depth-anything-v3-trt` 两处“2026-11-25 更新”不实，更正为最近提交 **2026-08-21**（667 stars 无误）。
8. Apple Vision Pro 规格：所引当前官网页（M5/R1 版）相机为 **18 mm ƒ/2.00、6.5 stereo megapixels**，旧稿“5 stereo megapixels/5 stereo MP”是 2024 年初代 M2 版数值；正文与来源表均改为“当前 6.5 MP、初代 M2 为 5 MP”。
9. iw3 前瞻缓冲参数名旧稿写作 `--buffer-size`，源码实测为 **`--ema-buffer`**（默认 30），语义数值不变，已更正。
10. VentureBeat 来源表日期细化为文章 **2024-10-04 PT**（HN 故事 2024-10-05、112 分），消除文章日与 HN 日的混用。
11. 补全此前标注“未核字节数”的权重体积：VDA Small pth 116,440,756 B、DA V2 Base 389,961,218 B、DA V2 Large 1,341,395,338 B、ZipDepth 双 checkpoint 约 27.3 MB。

**仍保留的“未能核实/待验证”边界：** PICO VideoMaterial 文档正文为前端渲染，静态抓取仅得标题与内嵌元数据（含 “6.3.4 - 2026-12-2” 版本标记与“平面与立体视频布局”描述），其布局枚举细节以本机 `examples/stereo-viewer` 实际使用的 `StereoImage(..., TextureLayout.SideBySide)` 与官方 API 参考为准；Meta 商店页的开发者/价格细节未能从抓取正文完整提取，但 URL、页面标题与 Woodford 官方出站链接三方互证。报告“待验证”清单 1–11 项（B3110 HTP 代际、真机基准、Depthray 实测帧率、edgepad 图结构与 MIT/GPL 关系、QAI DA3 checkpoint 身份、MV-HEVC 硬解、Depth Pro 商用许可、MNN/NCNN/NNAPI、VDA 移动端、佩戴舒适度、Reddit 补采）维持原样，均属需真机或法务动作的事项，不是链接失效。
