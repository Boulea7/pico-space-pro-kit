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
| 04 | 参评作品名称*（50字内） | `HoloVoice XR：PICO Space Pro 端侧离线字幕与 3D 锚定双语字幕` |
| 05 | 参评作品版号 | ☑ 无版号 |
| 06 | 宣传视频链接（选填） | `https://github.com/Boulea7/holovoice-xr/releases/download/v0.2.0/holovoice-xr-showcase.mp4`（1920×1080@30fps，Release v0.2.0 公开资产；画面为干净的空间字幕 HUD 与隐私脱敏的手机伴侣 QR 弹窗，已抽帧核验无第三方 IP 文字） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 3 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

HoloVoice XR 是面向 PICO Space Pro（PICO OS 6）的实时语音字幕与空间双语翻译应用，让识别、说话人区分与字幕定位尽可能在头显端离线完成，MIT 开源，仓库 https://github.com/Boulea7/holovoice-xr 。项目含 Spatial Compose 6.3.4 原生 APK、WebSpatial React 19 网页端、Go 1.24 holovoice-daemon（mDNS、6 位 Bearer 配对、SQLite 声纹库、SSE/WS）与 Python ASR worker；Release v0.2.0 提供 APK 和多平台守护进程二进制，并有 1920×1080 干净展示片。

技术创新：一是骁龙 8 至尊版与 Android 16 上稳定的端侧离线语音栈——固定 sherpa-onnx v2.0.3 静态 AAR 并捆绑 ONNX Runtime 1.24.4 以上以规避 SIGILL 崩溃，arm64-v8a、16KB ELF 对齐；链路为 TEN-VAD 端点检测、X-ASR 480ms 低延迟模型与 SenseVoiceSmall；说话人区分用 192 维 CAM++ 声纹，注册需不少于 2500ms 的 VAD 确认语音、三窗口 L2 质心，加 1 秒干净语音门控与 400ms 抗抖动，声纹离线存储。采集默认 AudioSource.UNPROCESSED 16kHz PCM16，避免系统通信音源把正前方说话人当回声消除，并在前台麦克风服务内逐级回退；保留 1 秒 PCM 缓冲环应对短暂断连。模型 URL、字节数、约 4.25GB 内存纪律与四级延迟表见 docs/OFFLINE_MODELS_AND_LATENCY.md，脚本可一键推送约 315MB 模型到机头。二是 AI 翻译四级算力路由：Tier1 头显全离线，可选本地 HY-MT1.5-1.8B 模型（首次下载需确认许可，该许可排除欧盟、英国与韩国，流程明确提示）；Tier2 Mac/PC 局域网 worker（sherpa-onnx、mlx-whisper、faster-whisper、whisper.cpp 加 CAM++）；Tier3 手机扫码零安装伴侣麦，手机放桌面拾取对面说话人并同步双语字幕；Tier4 云端实时（OpenAI Realtime、豆包 SAUC v3、Deepgram Nova-3），密钥只走环境变量。翻译器与 ASR 解耦，支持本地、Ollama、MLX 与多家云后端。三是 AI 3D 空间锚定字幕：Camera2 估计面部位置并关联嘴部运动与语音，Full Space 中按头位姿与说话人位置把双语字幕卡投影在发言者胸前上方（颅顶下 0.32 米、One-Euro 滤波、2cm 死区、Lip-VAD 防跳），提供人脸追踪、注视钉选、径向座次、底部跟随与手动定位；字幕、对话、会议纪要三视图，纪要可搜索并导出 SRT、WebVTT、Markdown。

产品体验：点「开始字幕」授权麦克风即进入「正在聆听周围真实人声」，暂停即关麦；选项含识别来源、目标语言、声纹注册、手机输入、独立纪要窗与全空间视图；完整中英双语。所有公开实机素材均隐私脱敏（配对 QR、局域网 IP、配对码模糊）；内置 AI Agent Skill 支持一条命令完成模型 provisioning 与部署。

应用价值：面向跨语言会议、国际展会、课堂与听障辅助——飞行模式或涉密环境下识别、声纹与字幕完全不出头显；手机伴侣麦解决嘈杂围桌拾音；云端档位覆盖多口音实时房间。作品把端侧大模型 ASR、声纹分离、机器翻译与 MR 三维锚定在一台消费级头显上做成可构建、可测试、可复现的闭环。以 Boulea7 团队独立开发，MIT，无版号，按「无版号」填报；不使用第三方作品专有名称或素材。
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
