# 第十一届金陀螺奖申报包 · HoloVoice XR

> 本文件为可直接粘贴的申报材料，只备料、不打开/不填写/不提交任何表单。
> 企业名称统一填团队名 **Boulea7**；联系人姓名、联系方式两栏留空，由申报人本人填写，本材料不含任何真实姓名、手机号、微信或邮箱。
> 备料日期：2026-12-05。产品事实来自公开仓库 <https://github.com/Boulea7/holovoice-xr> 的 README、`docs/OFFLINE_MODELS_AND_LATENCY.md`、架构图与 Release v0.2.0 资产；所选视频链接为该 Release 中无 IP 问题的干净展示片。

---

## 一、表单字段对照（按题号顺序）

| 题号 | 字段 | 粘贴内容 |
| --- | --- | --- |
| 01 | 企业名称* | `Boulea7` |
| 02 | 参评奖项-游戏类（多选≤2） | 不勾选 |
| 03 | 参评奖项-XR类（多选≤2） | ☑ 年度最佳AI 3D应用　☑ 年度最佳XR技术创新 |
| 04 | 参评作品名称*（50字内） | `HoloVoice XR：PICO Space Pro 端侧离线语音字幕与 3D 锚定双语字幕` |
| 05 | 参评作品版号 | ☑ 无版号 |
| 06 | 宣传视频链接（选填） | `https://github.com/Boulea7/holovoice-xr/releases/download/v0.2.0/holovoice-xr-showcase.mp4`（1920×1080@30fps，Release v0.2.0 公开资产；画面为干净的空间字幕 HUD 与隐私脱敏的手机伴侣 QR 弹窗，已抽帧核验无第三方 IP 文字） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 3 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

HoloVoice XR 是面向 PICO Space Pro（PICO OS 6）的实时语音字幕与空间双语翻译应用，核心目标是让语音识别、说话人区分和字幕空间定位尽可能在头显端离线完成。项目采用 MIT 协议开源，仓库地址 https://github.com/Boulea7/holovoice-xr ，包含 PICO Spatial Compose 6.3.4 原生 Android 客户端、WebSpatial React 19 空间网页端、Go 1.24 编写的 holovoice-daemon 实时中枢（mDNS `_holovoice._tcp`、6 位 Bearer 配对、SQLite 声纹库、SSE/WS/NDJSON）和 Python 本地 ASR worker；GitHub Release v0.2.0 提供预编译 APK 与 darwin/linux arm64/amd64 守护进程二进制。

技术创新的第一层是在骁龙 8 至尊版（SM8850P）与 Android 16 上稳定运行的端侧离线语音栈：项目固定使用 sherpa-onnx v2.0.3 静态 AAR 并捆绑 ONNX Runtime 1.24.4 以上版本，以规避该平台上的 SIGILL 崩溃（对应上游 issue k2-fsa/sherpa-onnx#3490），只编译 arm64-v8a，关闭 legacy packaging 并通过 16KB（0x4000）ELF 页对齐。识别链路为 TEN-VAD/Silero 语音端点检测、X-ASR 480ms 低延迟模型与 SenseVoiceSmall；说话人区分使用 192 维 CAM++ 声纹向量，注册时采集不少于 2500ms 的 VAD 确认语音（rms≥0.015），取三个窗口做 L2 归一化质心，配合不少于 1.0 秒干净语音聚类门控和 400ms 抗抖动迟滞，避免短语句导致「说话人 N」反复跳变；声纹在头显存 JSON、在 Mac 端存 SQLite。音频采集刻意使用 `MediaRecorder.AudioSource.UNPROCESSED` 16kHz PCM16，因为系统默认的 VOICE_COMMUNICATION 会把站在佩戴者正前方的说话人声音当作回声/噪声激进消除；代码在 Android 16 前台麦克风服务（FOREGROUND_SERVICE_MICROPHONE）内实现 UNPROCESSED→CAMCORDER→MIC 逐级回退，并保留 1 秒 PCM 回放环在连接丢失后短缓冲重放。模型 URL、校验字节数、约 4.25GB Shared Space 内存纪律、RAM/热预算与四级延迟表都记录在 `docs/OFFLINE_MODELS_AND_LATENCY.md`，`scripts/push-offline-models.sh` 可一键下载约 315MB 的五个 GMS-free ONNX 模型与 38.15MiB AAR 并经 ADB 推送到头显。

第二层是 AI 翻译与四级算力路由：Tier 1 为头显全离线，翻译可选用本地 HY-MT1.5-1.8B GGUF 模型在 127.0.0.1:8080 提供 OpenAI 兼容接口（首次下载需阅读并确认腾讯 HY 社区许可，该许可排除欧盟、英国与韩国，安装流程会明确提示）；Tier 2 把识别与声纹卸载到 Mac/PC 局域网 worker（sherpa-onnx、mlx-whisper、faster-whisper、whisper.cpp 加 CAM++ `/v1/embed`），适合长会议与 whisper-large-v3-turbo 精度；Tier 3 是手机扫码零安装伴侣麦——手机浏览器打开受信任 HTTPS 伴侣页即可把手机放在桌面拾取对面说话人，音频标记为 interlocutor_mic 并在手机同步显示双语字幕，适合嘈杂展会与餐厅；Tier 4 接入云端实时服务（OpenAI Realtime gpt-4o-transcribe、字节豆包 SAUC v3、Deepgram Nova-3），密钥只从环境变量或 Android 私有存储读取、绝不硬编码或经 HTTP 回显；翻译器与 ASR 解耦，支持 local/Ollama/MLX/OpenAI/豆包/DeepL 等后端。

第三层也是最贴合「AI 3D 应用」的部分，是字幕的空间锚定：相机路径用 Camera2 结果估计面部位置，并在有地标时把嘴部运动与语音活动关联；Full Space 视图中，当前发言者的双语字幕卡按头部位姿与所选说话人位置投影在其胸前上方（锚点取颅顶下方 0.32 米，配合 One-Euro 滤波、2cm 死区与 Lip-VAD 防跳动），提供人脸追踪、注视钉选、径向座次、底部跟随四种摆放，也可手动指定方向或固定底部 HUD；用户可在字幕、对话、会议纪要三个视图间切换，纪要可搜索并导出 SRT、WebVTT 或 Markdown。

产品体验上，应用打开后点「开始字幕」、授权麦克风即进入「正在聆听周围真实人声」状态，暂停会关闭麦克风输入；选项中可更换识别来源、目标语言、声纹注册、手机输入、独立纪要窗与全空间视图，界面跟随系统语言提供完整简体中文与 English 资源。所有公开发布的实机截图与视频都做了隐私脱敏（配对 QR、临时局域网 IP、6 位配对码模糊），仓库还提供 AI Agent Skill 让 Claude Code/Codex 等一条命令完成模型 provisioning、构建安装与排障。

应用价值上，HoloVoice XR 面向跨语言会议、国际展会、课堂教学与听障辅助：在飞行模式或涉密环境下，识别、声纹与字幕完全留在头显端；手机伴侣麦解决多人围桌与嘈杂环境的拾音问题；云端档位覆盖多口音全球实时房间。它把端侧大模型语音识别、说话人分离、机器翻译与 MR 三维锚定四件事在一台消费级空间计算设备上做成可构建、可测试、可复现的完整闭环，而不是概念演示。作品以 Boulea7 团队名义独立开发，MIT 开源，无游戏版号，按「无版号」填报；不使用任何第三方作品的专有名称或素材。

---

## 三、参选素材清单（副本位于 `assets/`，已用指定 venv 的 Pillow 检查尺寸/大小并逐张 Read 目视核验）

| 上传顺序建议 | 素材文件 | 规格（实测） | 内容与核验结论 |
| --- | --- | --- | --- |
| 1（主视觉/横版 logo 级） | `assets/holovoice-1-banner-wide.png` | 2560×1440 PNG，约 3.2 MB | Release 宽幅横幅：左侧 HoloVoice XR 原创蓝色声波图标与「100% 端侧离线空间人声实时字幕 / CAM++ 192 维声纹 × 双语实时翻译」字样，右侧为干净的空间字幕 HUD 实机画面；无旧 IP 文字、无黑边、无未脱敏隐私（QR/IP 已模糊）；来自 `android/assets/banner-wide-2560x1440.png` |
| 2 | `assets/holovoice-2-caption-start.jpg` | 2480×1520 JPG，约 83 KB | 应用窗口起始页：HoloVoice XR 标识、字幕/对话/会议纪要页签、麦克风图标与「实时字幕 / 把身边的谈话转成文字 / 开始字幕」；源图四角黑色圆角边框已清理为浅色满幅并全尺寸复验，无黑边、无房间画面 |
| 3（icon） | `assets/holovoice-3-banner-square.png` | 1024×1024 PNG，约 877 KB | 方形 Release 横幅：原创图标 + 产品名 + 核心能力文案 + 字幕 HUD，满足 icon ≥500×500；内容干净无 IP |

视频链接（第 06 题）已填 Release v0.2.0 的 `holovoice-xr-showcase.mp4`；已下载抽帧核验：5.7 秒片内为空间字幕 HUD 与手机伴侣 QR 弹窗（QR/地址模糊），无第三方 IP 文字。

---

## 四、备料备注（不粘贴，供申报人本人提交前确认）

1. 表单需本人登录腾讯文档后填写；本包未提交。截止 2026-12-06。
2. 简介中「72–90 FPS」类未在本稿出现；空间定位精度在 README 中如实标注「多人连续交谈时的定位精度需要实机测量」，本稿只陈述已实现的锚定算法与四种摆放模式，未承诺实测精度。
3. 离线翻译模型 HY-MT1.5-1.8B 的许可地域限制（排除欧盟/英国/韩国）已在正文如实保留一句；若评审面向国内场景可保留。
4. 联系人两项留空由本人填写；COI/雇主政策与提交授权由本人确认。
