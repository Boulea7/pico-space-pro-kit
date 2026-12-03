# 离线流式语音识别 + 说话人分离 + 离线翻译，与"字幕出现在说话人下方"空间交互深度调研（PICO Space Pro / ARM Android）

> 调研日期：2026-12-04。检索方式：WebSearch、GitHub API/`gh`、Hacker News Algolia API、arXiv/Crossref API、Hugging Face API、厂商官网与 Wayback 存档、YouTube oEmbed。共检索 20 余组查询、精读 28 个以上不同来源（清单见文末来源表）。
> 证据分级：**【官方】** 厂商官网/官方博客/模型卡/许可证；**【媒体】** 媒体测评与报道；**【社区】** 开源仓库、HN/Reddit 讨论与第三方目录；**【学术】** 论文；**【综合】** 本报告基于证据给出的工程判断。
> 与既有文档的分工：本仓库 [`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 与 [`../../SM8850P_OFFLINE_BENCHMARKS.md`](../../SM8850P_OFFLINE_BENCHMARKS.md) 已核验 HoloVoice 的模型字节数、SHA、SIGILL 修复与内存红线；`holovoice-xr` 仓库 `docs/OFFLINE_MODELS_AND_LATENCY.md` 已记录锚定数学与聚类参数。**本报告只补充四件新信息**：① 2026 年底 AR 字幕产品的完整竞品坐标系与交互设计教训；② 各 ASR/分离/翻译方案的最新版本、许可证与 ARM/Android 适配事实；③ "说话人下方字幕"所需的声学定位（DOA）+ 视听融合技术路径与可引用论文/开源件；④ 面向 kit CLI、HoloVoice 及其他在研项目的可落地点子。模型哈希、线程数、One-Euro 公式等不重复抄写。
> 检索局限：Reddit JSON 在本机网络返回 403（未取得 r/PicoXR 用户帖，社区经验以 HN 长讨论与媒体测评替代）；`xrai.glass` 直连 TLS 被重置（2026-12-04 核查复现 `SSL_ERROR_SYSCALL`）、WebFetch 两次失败，XRAI 官网内容取自 Wayback 精确快照并已逐页比对数字：首页 2026-10-08、AR2 页 2026-05-09、定价页 2025-10-25、平台页 2025-09-06（文中引用 URL 已改为实际核验的快照时间戳）；本轮 WebSearch 共享额度多次被同会话其他 agent 耗尽，部分发现改由公开 API 与直接抓取完成。

---

## 结论速览

1. **"AR 字幕眼镜"在 2025–2026 已从概念进入商品化混战，但没有任何一家解决"多人鸡尾酒会 + 字幕精确贴在说话人身上"。** 第一梯队产品价格带从 $399（Hearview Lite）、$499–699（AirCaps/Captify/LEION/XRAI AR2）到 $799（Meta Ray-Ban Display）、$2,999–5,000（Xander 独立离线机）；商业模式普遍是"免费基础字幕 + $15–20/月 Pro（多语言/说话人 ID/会议 AI）"。HN 上 XRAI 创始人 Dan Scarfe 在 289 分热帖下亲口承认多人同时说话的鸡尾酒会问题"仍是 WIP，非常难"【社区：[HN 35151340](https://news.ycombinator.com/item?id=35151340)】。这正是 HoloVoice 在 Space Pro（4 麦阵列 + VST 相机 + 眼动）上做"声学方位 + 人脸/唇动融合锚定"的差异化空位。

2. **Space Pro 的官方音频硬件是"4 个麦克风，支持空间音频录制"**，另有 6 个单色鱼眼追踪相机（带红外照明）、眼动对焦 RGB 相机、dToF 深度传感器、4 个红外眼动相机与"眼动与表情模拟"能力【官方：[PICO Space Pro 规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)】。这意味着 DOA（声源定位）与视觉说话人关联在硬件上有基础；但第三方 App 能否通过 Android `AudioRecord` 拿到 4 麦原始多声道 PCM、通道几何如何，**未找到公开来源，必须真机探测**（见待验证）。

3. **我们锁定的 sherpa-onnx 栈在 2026-11-22 发布了 v2.0.3**（GitHub 16,415★，Apache-2.0，2026-12-03 仍在推送），与仓库已验证的 `sherpa-onnx-static-link-onnxruntime-2.0.3.aar` 完全同版【官方：[sherpa-onnx v2.0.3 Release](https://github.com/k2-fsa/sherpa-onnx/releases/tag/v2.0.3)】。更关键的新发现：sherpa 官方 QNN（高通 NPU/HTP）流式 ASR APK 索引里**已有专门面向 `SM8850` 的 `zh_en-SM8850_x_asr_streaming_zipformer_transducer_punct_2026_06_05_chunk_480ms` 包**，且 QNN 页面明确要求"SM8350 或更强"并点名 SM8850【官方：[sherpa QNN 流式 ASR APK](https://k2-fsa.github.io/sherpa/onnx/android/apk-qnn-asr-streaming.html)】。这为 Space Pro 的 Hexagon NPU 加速提供了上游现成参照（但锁机固件 FastRPC/签名限制下能否在我们自己的 APK 内集成 QNN EP 仍需 spike）。

4. **SenseVoice 生态在 2026 年发生组织迁移与边缘强化**：主仓库已迁至 `QwenAudio/SenseVoice`（9,866★，MIT，2026-12-02 仍提交）；SenseVoiceSmall 为 **234M 参数非自回归模型**，支持中/粤/英/日/韩 5 语 + 情感 + 音频事件，官方称同参数量下比 Whisper-Small 快 5 倍以上、比 Whisper-Large 快 15 倍以上；2026 年新增官方 **GGUF / llama.cpp 边缘运行时与预编译二进制**【官方：[SenseVoice README](https://github.com/QwenAudio/SenseVoice)、[论文 arXiv:2407.04051](https://arxiv.org/abs/2407.04051)】。我们"流式 Zipformer 出初稿 + SenseVoice 句尾精修"的两遍架构与上游方向一致。

5. **说话人分离的轻量选择 CAM++ 有硬指标背书**：3D-Speaker（3,231★，Apache-2.0）README 基准表显示 CAM++ 仅 **7.2M 参数**，VoxCeleb1-O EER **0.65%**、CNCeleb 6.78%、3D-Speaker 7.75%，在 20 万标注说话人上训练；其 diarization 管线在 Aishell-4/Meeting-CN 等集上 DER 优于 pyannote.audio【官方：[modelscope/3D-Speaker README](https://github.com/modelscope/3D-Speaker)】。HoloVoice 已用其 192 维 ONNX 做在线余弦聚类，路线正确；下一步可引入 `pyannote-segmentation-3-0` / `reverb-diarization-v1` 分段模型处理重叠语音【官方：[sherpa 说话人分离文档](https://k2-fsa.github.io/sherpa/onnx/speaker-diarization/index.html)】。

6. **离线翻译的许可证是商业化上架的第一道闸门，当前 HoloVoice 推荐的 HY-MT1.5-1.8B 不能无限制用于全球商店**：它采用 **Tencent HY Community License（2025-12-30）**，授权地域为"全球除欧盟、英国、韩国"，分发须附许可证与 Notice、鼓励标注 "Powered by Tencent HY"，且月活超 1 亿需另行授权【官方：[HY-MT License.txt](https://github.com/Tencent-Hunyuan/HY-MT/blob/main/License.txt)】。而任务点名的 **NLLB-200-distilled-600M 是 CC-BY-NC-4.0（禁商用）**【官方：[HF 模型卡 API](https://huggingface.co/facebook/nllb-200-distilled-600M)】；**Opus-MT（Helsinki-NLP/opus-mt-zh-en）为 CC-BY-4.0（可商用、需署名）**【官方：[HF 模型页](https://huggingface.co/Helsinki-NLP/opus-mt-zh-en)】，配合 MIT 的 [Argos Translate](https://github.com/argosopentech/argos-translate)（6,710★，2026-11-28 活跃）/Marian/CTranslate2 是最稳妥的全球商业离线翻译包；中国区可继续用 HY-MT 并履行许可义务。

7. **"字幕出现在说话人下方"在学术与开源界已有可直接复用的技术拼图**：ODAS（MIT，1,104★，2026-10 仍推送）是面向低成本嵌入式硬件的 C 语言声源定位/跟踪/分离库，配套轻量 SVD-PHAT 定位方法论文【社区：[introlab/odas](https://github.com/introlab/odas)；[Frontiers 2022 论文](https://www.frontiersin.org/article/10.3389/frobt.2022.854444)；[arXiv:1812.00115](https://arxiv.org/abs/1812.00115)】；`SVD-PHAT + 多项式回归`可把麦克风阵列声学图像标定投影到相机图像上【学术：[arXiv:2002.01440](https://arxiv.org/abs/2002.01440)】；Google 系的在线视听会议转写系统已示范"人脸跟踪/识别 + 声源定位 + 声纹 + 重叠语音分离"的融合架构【学术：[arXiv:1912.04979](https://arxiv.org/abs/1912.04979)】。HoloVoice 现有的 `jawOpen ↔ VAD` 互相关锁定是这套融合的轻量版，升级方向明确。

8. **交互设计上，竞品与学术研究给出了一致的经验法则**：字幕应锚定在说话人刚性头部/胸上位置而非随下颌跳动（HoloVoice 已实现）；提供多档位置与字号（Hearview App 提供"6 位置 × 3 字号"【官方：[Hearview](https://www.hearview.ai/)】，Xander App 可调位置/字号/亮度【媒体：[HearingTracker 横评](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses)】）；双目显示可读性优于单目右镜绿色字（AirCaps/Meta 为单目）；DHH 用户参与的 UCD 研究中 24 名 DHH 参与者对定制 AR 字幕界面偏好率达 87.5%【学术：[arXiv:2501.02233](https://arxiv.org/abs/2501.02233)】；透明显示双侧字幕设计用于在 ASR 出错时维持非语言交流【学术：[arXiv:2101.11326](https://arxiv.org/abs/2101.11326)】；2026 年最新研究提醒 AR 字幕会"重新分配无障碍劳动"并造成注意力分裂，设计需考虑翻译员/字幕员/教师角色【学术：[arXiv:2607.21289](https://arxiv.org/abs/2607.21289)】。

9. **市场验证正在从消费端蔓延到机构端**：XRAI 2025-08 宣布在达拉斯沃斯堡国际机场试点实时字幕与翻译、2026-07 在布里斯托尔 Temple Meads 车站演示 AI 多语广播字幕、2025-07 在荷兰艺术节部署外部 AI 眼镜字幕【官方（存档）：[XRAI 首页新闻列表](https://web.archive.org/web/20261008114631/https://xrai.glass/)】；XanderGlasses 已通过美国 VA 采购、退伍军人可免费获得【媒体：[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses)】。这为 HoloVoice 的 B2B（机场/车站/展馆/高校/企业会议）与参赛叙事提供了真实需求锚点。

10. **时间窗口与我们的位置**：PICO Space Pro 2026-12-02 发布、中国区大赛提交截止 2026-12-19、全球 Devpost 截止 2027-02-01（见同目录 [`pico-contests.md`](pico-contests.md)）。竞品全部是"手机 + 外挂眼镜"或"昂贵独立眼镜"形态，**尚无一款把"MR 头显本身的透视相机 + 阵列麦 + 眼动 + 空间合成"用于面对面说话人锚定字幕的成熟产品**；HoloVoice 的"100% 端侧离线 + 多模型 + 声纹 + 视听锚定"在 PICO 生态内是独占叙事，应在 12/19 中国区提交前补齐"多说话人方位 Demo + 合规翻译包说明 + 真机基准"三件套。

---

## 详细发现

### 1. AR 字幕产品谱系（2022–2026）：谁在做、怎么做、卖多少钱、被怎么评价

#### 1.1 起点：Google 2022 I/O 眼镜字幕原型

- 2022-05-11 Google 在 I/O 展示 AR 眼镜原型，演示实时翻译与字幕，CNBC 当日报道标题即"Google smart glasses prototype translates languages in real time"【媒体：[CNBC, 2022-05-11](https://www.cnbc.com/2022/05/11/google-smart-glasses-prototype-translates-languages-in-real-time.html)】。
- 2022-07-19 Google 官方博客《Building and testing helpful AR experiences》（作者 Juston Payne）确认：原型"puts real-time translation and transcription directly in your line of sight"，硬件含"in-lens displays, microphones and cameras"；2022 年 8 月起在公共场景小范围测试，参与者为"a few dozen Googlers and select trusted testers"；并明确"our AR prototypes don't support photography and videography"，强调隐私与克制发布【官方：[Google Blog, 2022-07-19](https://blog.google/products-and-platforms/products/google-ar-vr/building-and-testing-helpful-ar-experiences/)】。
- 对我们的含义：Google 原型验证了"视线内字幕 + 翻译"的产品范式，但至今未产品化；2025–2026 Google/Android XR 路线转向与三星合作的平台化（Galaxy XR 等），字幕能力仍依赖系统/第三方。**未找到 Google 在 2026 年推出自有字幕眼镜商用产品的公开来源。**

#### 1.2 XRAI Glass：软件先行、自有 AR2 硬件 + 企业部署

XRAI 是本主题最直接的对标，也是 HN 2023-03 那条 289 分、176 评论的 SCMP 视频《Live-caption glasses let deaf people read conversations using augmented reality》的主角（视频为南华早报频道，[YouTube](https://www.youtube.com/watch?v=LauvOTnZMZg)；HN 讨论 [35151340](https://news.ycombinator.com/item?id=35151340)）。

**产品与商业模式（取自 Wayback 存档精确快照：首页 2026-10-08、AR2 页 2026-05-09、定价页 2025-10-25、平台页 2025-09-06；官网直连在本环境失败，2026-12-04 核查已逐页比对表中数字）**：

| 项 | 事实 | 来源 |
| --- | --- | --- |
| 旗舰硬件 XRAI AR2 | 自有字幕眼镜，**$699 买断、"No subscriptions"**，随附 3,600 pro minutes；宣称 98%+ 准确率、300+ 语言双向翻译、8 小时以上续航；充电盒可补 12 次、总计 96 小时；镜片亮度 2500 nits（对比竞品 1500 nits，自称亮 60%+）；支持离线模式（"Offline mode Works without an internet connection"）；页面评分 4.5（124） | 【官方存档】[XRAI AR2 页（Wayback 快照 2026-05-09）](https://web.archive.org/web/20260509165524/https://xrai.glass/ar2/) |
| App 订阅（欧元区标价） | Free Essentials：无限分钟、**由离线字幕引擎驱动**、准确率低于 pro、含 20 语言；Premium **€15/月（年付）或 €20/月（月付）**：含 600 转录 pro 分钟 + 300 翻译 pro 分钟、223 语言；Ultimate **€30/月（年付）/€40（月付）**：1800 + 1200 分钟；另有 600/1800/3600/108000 分钟充值包；单次会话 60 分钟上限 | 【官方存档】[XRAI Pricing（Wayback 快照 2025-10-25）](https://web.archive.org/web/20251025053645/https://xrai.glass/pricing/) |
| 软件能力 | 高准确率字幕（自称接入"best subtitling engines"）、300+ 语言实时翻译（首页口径；定价页为 223；平台页旧文案为 140+——**不同页面/日期口径不一，引用时需注明**）、AI 助手（会话摘要/提问）、Speaker ID、Language Detector（同时转写最多 10 种语言）、Auto-Reverse 双向对话、XRAI Stream 局域网多设备推送、Dante 音频设备集成、Microsoft Teams 集成、Windows/iOS/Android App、Azure/AWS Marketplace 企业部署 | 【官方存档】[首页（快照 2026-10-08）](https://web.archive.org/web/20261008114631/https://xrai.glass/)、[Platforms（快照 2025-09-06）](https://web.archive.org/web/20250906043150/https://xrai.glass/platforms/) |
| 兼容眼镜 | 早期以 App + Nreal Air（USB-C）形态成名；HearingTracker 实测横评称其兼容 XREAL Air 2/Air 2 Pro 等；AR2 为自有硬件（横评称其三麦克风 360° 采集、约 49g，页面叙述又有"under 40g"矛盾） | 【媒体】[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses)；【社区】[VisionXO 2026 横评](https://visionxo.com/articles/best-caption-glasses) |
| 机构落地 | 2025-08-04 达拉斯沃斯堡国际机场试点实时字幕/翻译；2025-07-09 荷兰艺术节"External AI Glasses With Real-Time Subtitles"首秀；2026-07-30 布里斯托尔 Temple Meads 车站首次公开演示 AI 多语列车广播字幕；企业线覆盖 Work/Theatres/Sports/Events/Audiology/Resellers | 【官方存档】[XRAI 新闻列表](https://web.archive.org/web/20261008114631/https://xrai.glass/) |
| 公司 | XRAI Inc.，美国特拉华州注册（No. 7078137），©2025；CEO Dan Scarfe；AR2 页面称创始团队来自 Microsoft/Amazon/Google；名人背书含听障橄榄球运动员 Jodie Ounsley、歌手 Justin Osmond、Love Island 的 Tasha Ghouri | 【官方存档】[Platforms 页脚（快照 2025-09-06，特拉华注册号）](https://web.archive.org/web/20250906043150/https://xrai.glass/platforms/)、[AR2 页（快照 2026-05-09，"创始团队来自 Microsoft/Amazon/Google"表述）](https://web.archive.org/web/20260509165524/https://xrai.glass/ar2/)、[首页（快照 2026-10-08，名人背书与 ©2026 页脚）](https://web.archive.org/web/20261008114631/https://xrai.glass/) |

**社区真实反馈（高价值交互教训）**：

- HN 热帖中，一位自称做过该方向研究生研究的用户指出视频未回答的关键问题：多说话人同时说话时，"按顺序显示各说话人的词"在群体场景会崩溃【社区：[HN 35151340](https://news.ycombinator.com/item?id=35151340)】。Dan Scarfe 亲自回复四点：① 鸡尾酒会问题仍是 WIP；② **XRAI 眼镜是 3DOF 眼镜，支持在 3D 空间中移动和钉住字幕（moving and pinning the subtitles in 3D space）**，不是普通"观影眼镜"；③ 目标用户从 DHH/HOH 扩展到广泛人群；④ 没有眼镜也能在 Android 12+ 手机上试用。
- 同帖的听障视角提醒：书面英语对母语手语者是"第二语言"，字幕有固有局限；并警告不要把不成熟字幕当作移除影院/剧场/公共交通无障碍基础设施的借口【社区：[HN 35151340](https://news.ycombinator.com/item?id=35151340)】。
- 2022-08 XRAI 早期 HN 讨论帖（[32320003](https://news.ycombinator.com/item?id=32320003)，2022-08-02 提交，8 分）下已有用户质疑公司仅成立一个月、使用廉价虚拟地址（评论原话："company is only one month old with foreign 100% shareholder and uses a common ultra cheap virtual address"）【社区：[HN 32320003](https://news.ycombinator.com/item?id=32320003)】——说明该赛道早期公司信任成本高，开源/本地/隐私叙事是我们的差异化。
- VisionXO 2026-10 横评指出 XRAI 的说话人归属会增加延迟，且噪声/多人/重叠语音下字幕滞后与错误增多；旧 Nreal 方案会在约 2 小时耗尽连接手机电量，眼镜麦克风有效距离约 4 英尺（约 1.2 米）【媒体：[VisionXO](https://visionxo.com/articles/best-caption-glasses)】。

#### 1.3 TranscribeGlass → AirCaps：YC 系轻量单目路线

- `transcribeglass.com` 现挂品牌变更公告：**"TranscribeGlass is now AirCaps"**，使命仍是"bring real-life subtitles to people with hearing loss"，并扩展实时翻译、会议摘要、对话洞察，导流至 aircaps.com【官方：[TranscribeGlass 公告](https://www.transcribeglass.com/)】。
- AirCaps 官网（2026-12-04 抓取）：硬件 **49g、续航最长 8 小时、4 麦克风波束成形阵列、双目私有镜片显示（页面称显示泄漏 <2%）**；宣称字幕 **97% 准确率、300ms 延迟**，翻译 **60+ 语言、95% 准确率**；硬件 **$659 起**；无订阅档含 **9 种语言无限字幕**，Pro **$20/月**（每月 5 小时免费 Pro 额度，解锁 60+ 语言/翻译/会议 AI）；HSA/FSA 可支付；美国免邮、7–14 个工作日送达、15 天无理由退货；自称 5,000+ 客户、4.9/5，获 WIRED/New Yorker/Forbes/Fast Company/Smithsonian/Scientific American 报道（New Yorker 链接路径含 2025/04/28）；创始人 Madhav Lavakare 与 Nirbhay Narang，称 13 岁起做 Google Glass 应用，**Y Combinator 支持**【官方：[aircaps.com](https://www.aircaps.com/)】。
- HearingTracker 横评补充：AirCaps 硬件基于 **Vuzix Ultralite**，36g、**右镜单目绿色字幕**；基础 9 语言为英/西/中/法/德/意/日/韩/葡；说话人功能最细——说话人编号、可注册朋友声纹显示名字、可注册并隐藏佩戴者自己的语音（仍标实验性）；合规叙事含 GDPR/SOC 2 Type 2/HIPAA 预期；横评中价格表（$499/$699）与正文（$599 起）及平台（正文双平台 vs 表格 iOS only）存在矛盾【媒体：[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses)】。**价格与平台以官网实时页为准，报告引用时保留区间与矛盾标注。**

#### 1.4 Hearview：白牌零售 + 中文 OEM App 包名暴露的产业结构

- Hearview（hearview.ai）是 Shopify 站群式无障碍品牌，页脚 ©2026，卖字幕眼镜、助听设备、振动闹钟/门铃等 20+ 产品【官方：[Hearview](https://www.hearview.ai/)】。
- 旗舰 **Hearview Lite Subtitle Glasses**：圣诞价 **$399 限时、一次性购买无订阅**，宣称"Starting at ~28g"、**140+ 语言**、"≈90% Less Green Glow"，有经典/猫眼款；配套 Hearview App：iOS App Store ID `6502384670`、Android 包名 **`com.xiaoi.android.smartglasses`**；功能含实时语音转写、**眼镜端 6 个位置 × 3 档字号**、Face-to-Face 双向模式（用户打字朗读 + 对方语音转文字）、手机视频悬浮字幕、对话历史/重命名、**群体对话说话人分段**、阿拉伯语等 RTL 显示。
- 站内同时转售 **MYVU Air Subtitle Glasses**（双目 2000 nits、43g、30+ 语言，标价 $419，划线 $599）及 MYVU 配镜片 $119、墨镜夹 $89、供电颈挂 $89 起、骨传导耳机 $399 等；站点素材文件名显示 Hearview Lite 上市弹窗资产日期为 2026-10-10、圣诞横幅 2026-12-01。
- **综合判断**：Hearview 自身不披露 ASR 架构/供应商/准确率，Android 包名 `xiaoi` 与在售 MYVU（魅族系 AR 眼镜硬件）表明西方 DHH 品牌大量采用**中国 OEM 眼镜 + 白牌 App + 云端 ASR** 的组合。这对我们的启示是：硬件形态不是壁垒，**"端侧隐私 + 空间锚定 + 多说话人"的软件体验才是**；同时也说明中国供应链（含 PICO 生态外的 AR 眼镜）成熟，HoloVoice 的引擎未来可向多硬件移植。

#### 1.5 其他必须入表的竞品

| 产品 | 价格/形态 | 架构与关键事实 | 来源 |
| --- | --- | --- | --- |
| **XanderGlasses / Xander II** | 初代 $4,999–5,000；II $2,999；基于 Vuzix Shield，130g | **唯一真正独立离线**：内置离线 STT，无需手机；26 语言离线、Wi-Fi 下 140 语言+翻译；续航 2.5–3h（睡眠模式约 4h）；厂商称离线准确率 85–95%、Wi-Fi 最高 97%；通过美国 VA 审批，合格退伍军人可免费；HearingTracker 编辑 Karl Strom 与听力学专家 Matthew Allsop 在 CES 2025 嘈杂混响展厅实测印象良好；App 可调位置/字号/亮度，规划阅读障碍字体 | 【媒体】[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses)、[VisionXO](https://visionxo.com/articles/best-caption-glasses) |
| **LEION Hey2**（北京亮亮视野 LLVision） | **$549**，49g | 蓝牙连手机 HEY App，**必须联网、无离线模式**；480×640 镜片；4 麦降噪阵列；245mAh、宣称 8h + 充电盒 12 次；11 基础语言/100+ Pro，Pro 分钟包 $9.90/120 分钟、$49.90/1200、$199.90/6000；宣称 <0.5s 延迟、98% 准确率；推荐拾音距离安静 10m/嘈杂 3m；**无前摄无扬声器**（主打隐私与续航）；含双向 Free Talk、提词器、AI 摘要 | 【媒体】[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses) |
| **Captify Myvu / Captify Pro** | Myvu $499（43g 双目、双麦、13 语言免费、4h）；Pro $699 促销售价（标价 $849，配镜可达 $1,399）；Premium $15/月 | 蓝牙连手机 App；Pro 为双目衍射光波导、30° FoV、640×480、1500 nits、双波束成形麦、IPX4、双目 4h/单目 6h；Premium 加说话人区分、摘要、自定义词、云备份、Ask AI；**环境声识别可标注掌声/笑声/音乐/警报**；2025 CES 亮相，联创 Tom Pritsky、Jason Gui | 【媒体】[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses)、[VisionXO](https://visionxo.com/articles/best-caption-glasses) |
| **Even Realities G2** | $599 起，单光配镜 +$159；36g，宣称续航最长 2 天 | 无相机设计；35 语言翻译、Conversate AI 摘要；VisionXO 引 Wired 称 G2 **无订阅计划、字幕等功能随硬件包含**，但**离线能力弱、大量功能走云**（VisionXO 另列 Captify 为 $15/月订阅，勿与 G2 混淆）；HN 2025-11 有 G2 讨论主帖 [45917752](https://news.ycombinator.com/item?id=45917752)（2025-11-13，38 分/68 评；原引 45978241 是该帖内一条评论） | 【媒体】[VisionXO](https://visionxo.com/articles/best-caption-glasses)；【社区】[HN 45917752](https://news.ycombinator.com/item?id=45917752) |
| **Meta Ray-Ban Display** | **$799**，处方镜片 +$200（约 $999）；约 69–70g | 2025-09 发布，右镜全彩私有显示 + EMG Neural Band 腕带（[Meta 官方公告](https://about.fb.com/news/2025/09/meta-ray-ban-display-ai-glasses-emg-wristband/amp/)）；2026-05 Meta 无障碍文章确认**近期已为 Ray-Ban Display 推出电话字幕**（手机通话与 WhatsApp/Messenger/Instagram 语音通话），字幕在镜内显示，**目前仅英语、是转写不是翻译**；可"Hey Meta, start captions"启动、需在 Meta AI App 下载字幕语言包；依赖手机/账号/云；混合续航 6h、充电盒 +24h、Neural Band 18h | 【官方】[Meta Newsroom 2026-05](https://about.fb.com/news/2026/05/meta-ai-wearables-changing-the-game-for-disabled-people/amp/)、[2025-09 公告](https://about.fb.com/news/2025/09/meta-ray-ban-display-ai-glasses-emg-wristband/amp/)；【媒体】[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses) |
| **MentraOS / Mentra 眼镜** | 开源 OS；Mentra 眼镜 2026 上半年推出 | [Mentra-Community/MentraOS](https://github.com/Mentra-Community/MentraOS) Show HN 206 分（[45140381](https://news.ycombinator.com/item?id=45140381)，2025-09-05）；HN 评论明确"显示 + 麦克风是关键，字幕/翻译/笔记都受益；Even Realities G1 已是这种形态；Mentra 2026 上半年出同款"；2026-01-16 官方新闻稿称发布"首款带 App Store 的智能眼镜"（[HN 46643709](https://news.ycombinator.com/item?id=46643709)） | 【社区】GitHub/HN |
| **中国 AR 翻译眼镜群** | INMO GO2 海外电商常见价档（Alibaba/Suning 等 listing 宣称离线同传）；**INMO GO3** 已有 ASCII.jp 实机评测（同时通译 + AI 搜索，2026 年） | 影目 INMO、雷鸟 RayNeo、Rokid、魅族 MYVU 等在 2025–2026 密集推出带翻译/字幕的 AR 眼镜；VisionXO 页面关键词含 Rokid/RayNeo/XREAL/VITURE 但无独立条目 | 【媒体】[ASCII.jp INMO GO3 评测](https://ascii.jp/elem/000/004/430/4430801/)；【社区】[VisionXO](https://visionxo.com/articles/best-caption-glasses) |

**竞品交互设计的横向结论（综合）**：

1. **架构分三档**：① 眼镜端独立离线（仅 Xander，贵且重、续航短）；② 眼镜显示 + 手机 App 处理，App 内可选离线引擎（XRAI 免费档、Hearview/Captify 未明确、AirCaps 未明确）；③ 手机/云为主（LEION、Meta、Even G2）。**"端侧离线 + 免费无限基础字幕"已是获客标配叙事，但真正多语言/说话人/高精度仍锁订阅或 pro 分钟。**
2. **显示形态**：双目波导/微显（XRAI AR2、Xander、Captify Pro/Myvu、LEION、MYVU Air）可读性与沉浸感更好；单目右镜（AirCaps 绿字、Meta 全彩）更轻更便宜但字幕偏一侧、与"说话人下方"的空间锚定天然冲突。
3. **位置控制是高频功能**：Hearview 的 6 位置 × 3 字号、Xander 的位置/字号/亮度调节、XRAI 的 3D 钉字幕，说明用户对"字幕放哪、多大、多亮"有强个性化需求；但**没有一家公开实现"自动把字幕放到当前说话人面部下方并随人移动"的完整闭环**——XRAI 的 3D 钉是手动/固定锚，自动说话人归属仍有延迟与错误。
4. **准确率数字全部是厂商或受控测试口径**（97%/98%/95%/85–95%），唯一独立编辑实测是 Xander 在 CES 展厅的定性好评；我们在参赛/商店材料中应只引用自己真机回归的 CER/WER 与延迟，不引用厂商数字做对比承诺。
5. **伦理与定位**：所有负责任的横评都强调字幕眼镜是沟通辅助，不能替代助听器、人工耳蜗、CART 实时字幕与助听系统；面向 DHH 的产品最好有 DHH 用户参与设计（学术证据见 3.4）。

### 2. ARM/Android 离线语音全栈：方案现状与选型矩阵

> 本节只列与本主题直接相关的新版本/新事实；HoloVoice 已锁定的精确模型文件、尺寸、校验和、推送脚本与内存预算见 [`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 第三节与 `holovoice-xr/docs/OFFLINE_MODELS_AND_LATENCY.md`，此处不重复。

#### 2.1 运行时：sherpa-onnx v2.0.3 与 NPU 路径

- sherpa-onnx 最新 Release **v2.0.3 发布于 2026-11-22**，提供 `sherpa-onnx-2.0.3.aar`（49MB）、`sherpa-onnx-static-link-onnxruntime-2.0.3.aar`（38MB，HoloVoice 锁定件）、`sherpa-onnx-2.0.3-rknn.aar`（26MB，瑞芯微 NPU）以及 linux-aarch64/osx-arm64/win-arm64 原生 jar；仓库 16,415★、Apache-2.0、2026-12-03 推送【官方：[Release v2.0.3](https://github.com/k2-fsa/sherpa-onnx/releases/tag/v2.0.3)、[仓库](https://github.com/k2-fsa/sherpa-onnx)】。
- **高通 QNN NPU 路线已有 SM8850 专用模型包**：官方文档《Qualcomm NPU (QNN): APKs for streaming speech recognition》列出 2.0.2/2.0.1 的 QNN HTP APK，硬件要求"Qualcomm SM8350 chips or more powerful"，举例 SM8450/SM8475/SM8550/SM8650/SM8750/**SM8850**；模型含我们在用的 `zh_en-x_asr_streaming_zipformer_transducer_punct_2026_06_05_chunk_480ms`，且有 **`zh_en-SM8850_x_asr_streaming_..._chunk_480ms` 专用变体**（带/不带 punct 各一），APK 托管在 HuggingFace `csukuangfj2/sherpa-onnx-apk`，中国用户走 hf-mirror【官方：[QNN 流式 ASR 文档](https://k2-fsa.github.io/sherpa/onnx/android/apk-qnn-asr-streaming.html)】。
  - 工程含义：上游已经为 SM8850 做过 QNN 编译与模型适配，证明 Hexagon HTP 跑该 Zipformer 可行；但这些是**独立演示 APK**。我们要在 HoloVoice 自己的 APK 内走 NPU，需要么集成带 QNN EP 的 ONNX Runtime + QNN 运行库（注意本仓库文档记录的 Android Linker Namespace/unsigned PD 限制，见 [`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 2.2），要么继续 CPU int8（当前 RTF 目标 <0.3，预算见 [`../../SM8850P_OFFLINE_BENCHMARKS.md`](../../SM8850P_OFFLINE_BENCHMARKS.md) 第 5 节）。**QNN 集成的实际收益（RTF/功耗/发热）必须在真机用 Perfetto/功耗计对比，不能直接引用 APK 页面（该页无任何 RTF 数字）。**
- 官方流式 APK 索引（2.0.2 块含 29 个去重模型配置 × 4 ABI）显示可选模型族：Zipformer（中/英/韩/法/西/德/俄/中英；含 14M 中文小模型与 20M 英文小模型，官方直言"超快但精度不那么好"）、**Paraformer（zh_en）**、NVIDIA NeMo FastConformer CTC（80/480/1040ms 窗，仅用 CTC 分支）、**NVIDIA Nemotron Speech Streaming 0.6B int8（2026-01-14 及 2026-04-25 的 80/160/560/1120ms 窗变体）**、T-One 俄语 CTC、Vosk 孟加拉语【官方：[流式 APK 索引](https://k2-fsa.github.io/sherpa/onnx/android/apk.html)】。文档同时警告：sherpa 代码 Apache-2.0，但**各模型许可证来自不同框架，需逐个核对**。

#### 2.2 ASR 模型选型：流式初稿 + 非自回归精修仍是最优组合

| 方案 | 规模/形态 | 语言与特点 | ARM/Android 事实 | 许可证 | 来源 |
| --- | --- | --- | --- | --- | --- |
| **X-ASR 480ms Streaming Zipformer Transducer int8**（HoloVoice 1st pass） | encoder int8 约 148MB，480ms 帧块 | 中英混合 + 标点，低延迟流式 | sherpa 官方 Android AAR/APK 全支持；QNN 有 SM8850 专用包 | 随模型发布页，需核对 | [模型发布](https://github.com/k2-fsa/sherpa-onnx/releases/tag/asr-models)、[QNN 文档](https://k2-fsa.github.io/sherpa/onnx/android/apk-qnn-asr-streaming.html) |
| **SenseVoiceSmall int8**（2nd pass） | **234M 参数**，非自回归 NAR；sherpa int8 包 158MB 下载/226MB 解压 | 中/粤/英/日/韩 + 语种 ID + 情感 + 音频事件；研究版训练 40 万小时、50+ 语言，但开源 Small 仅 5 语 | sherpa-onnx 有现成 ONNX；2026 年新增官方 **GGUF + llama.cpp 边缘运行时与预编译二进制**（HF `FunAudioLLM/SenseVoiceSmall-GGUF`）；FunASR 文档给出 CPU 部署配方 | 代码 MIT（QwenAudio/SenseVoice 仓库 LICENSE）；SenseVoiceSmall **权重**适用 FunASR Model Open Source License（HF 卡 license=model-license；官方 issue 澄清允许商用但须履行署名/模型名要求，见仓库 README 许可说明），sherpa int8/GGUF 等第三方转换包需逐包核对 | [SenseVoice](https://github.com/QwenAudio/SenseVoice)、[FunASR](https://github.com/modelscope/FunASR)、[论文](https://arxiv.org/abs/2407.04051) |
| **Paraformer-zh / Paraformer-zh-streaming** | 均约 **220M**；离线版带时间戳，流式版为 online chunk + 缓存 | 中文/英文；离线版配 FSMN-VAD + ct-punc + CAM++ 是 FunASR 经典工业管线；流式版需按块喂音频、用 per-session cache | FunASR（21,210★，MIT，2026-12-02 活跃）提供 Streaming SDK/WebSocket；sherpa 流式 APK 索引含 `zh_en-paraformer` | MIT（代码）；模型许可随 ModelScope/HF 卡 | [FunASR README](https://github.com/modelscope/FunASR) |
| **whisper.cpp** | Whisper tiny–large-v3；C/C++，最新 tag **v1.9.6**；仓库已迁至 `ggml-org/whisper.cpp`（55,839★，MIT） | 多语言、鲁棒性好；**本质是非流式 encoder-decoder**，需 VAD 切段或 `whisper-stream` 麦克风循环 | 官方有 [`examples/whisper.android`](https://github.com/ggml-org/whisper.cpp/tree/master/examples/whisper.android) 与 `whisper.android.java`；README 明确支持 Android、ARM NEON、Vulkan；HoloVoice Mac worker 已通过 mlx-whisper/faster-whisper/whisper.cpp bridge 三后端使用 | MIT | [whisper.cpp](https://github.com/ggml-org/whisper.cpp) |
| **Nemotron Speech Streaming 0.6B int8** | 0.6B int8，80–1120ms 多窗 | 英语流式，2026 年新模型 | sherpa 已有 Android APK | 需核对 NVIDIA 模型许可 | [sherpa APK 索引](https://k2-fsa.github.io/sherpa/onnx/android/apk.html) |

**综合建议（与 HoloVoice 现状一致并补强）**：面对面中英混合场景继续"X-ASR 480ms 出 partial（目标端到端 <500ms）→ 端点后 SenseVoiceSmall 句尾精修（含标点/语种/情感）→ CAM++ 绑定说话人"。Paraformer-streaming 可作为中文单语高准确率对照后端加入 A/B 基准；whisper.cpp 定位为 Mac Tier2 与多语言兜底（其 Android 示例证明可端侧，但 220M–1.5B 级模型在 Shared Space 4.25GB 预算内与字幕栈并跑偏紧，适合 Full Space 或 Mac 卸载）。**所有"快 X 倍"数字均来自模型方在特定 GPU/CPU 基准，不能替代 B3110 真机 RTF 测量。**

#### 2.3 说话人分离：CAM++ 在线聚类 + 分段模型 + 视听绑定

- **CAM++ 指标**（3D-Speaker 官方基准表）：7.2M 参数；VoxCeleb1-O EER 0.65%、CNCeleb 6.78%、3D-Speaker 7.75%；CAM++ 在 20 万标注说话人上训练（`iic/speech_campplus_sv_zh-cn_16k-common`）；3D-Speaker diarization 管线 DER：Aishell-4 10.30%（pyannote 12.2%）、Alimeeting 19.73%（pyannote 24.4%）、Meeting-CN_ZH-1 18.91%、Meeting-CN_ZH-2 12.78%【官方：[3D-Speaker README](https://github.com/modelscope/3D-Speaker)】。
- **sherpa-onnx 的分离能力矩阵**：分段模型 `sherpa-onnx-pyannote-segmentation-3-0` 与 `sherpa-onnx-reverb-diarization-v1`；嵌入后端可选 3D-Speaker（CAM++，`model.onnx`/`model.int8.onnx`）或 NVIDIA NeMo；提供 Python/C++/Java/Kotlin/C#/Go/Swift/JS/Dart/Rust 示例、Android 分离 APK 与 HF Space【官方：[sherpa 说话人分离文档](https://k2-fsa.github.io/sherpa/onnx/speaker-diarization/index.html)】。
- **HoloVoice 现状**（`holovoice-xr/docs/OFFLINE_MODELS_AND_LATENCY.md` 第 6 节）：192 维 L2 归一化 CAM++ 向量、≥2.5s VAD 门控佩戴者注册、余弦阈值 0.52 + 近场 +0.08 偏置、 interlocutor EMA α=0.15 质心更新、≥1s 干净语段才变异、400ms 翻转迟滞；Android Kotlin 与 Go daemon 共用同一嵌入空间。这是**在线、低算力、防抖动**的工程化聚类，适合字幕流；其短板是：① 不处理重叠语音（两人同时说时嵌入被污染）；② 没有利用空间方位；③ 匿名簇与物理人脸的绑定仅靠 `jawOpen↔VAD` 互相关（ρ≥0.55）。
- **升级路径**：在句级/会议级离线精修通道引入 pyannote 分段（或 sherpa reverb-diarization）做重叠语音切分与更稳的簇数估计；在线通道保留现有聚类；新增 DOA 方位作为第三路绑定信号（见第 3 节）。学术上，活跃说话人检测（Active Speaker Detection）可作为唇动关联的更强替代：TalkNet 式端到端 ASD【学术：[arXiv:2203.14250](https://arxiv.org/abs/2203.14250)】、轻量 ASD【[arXiv:2303.04439](https://arxiv.org/abs/2303.04439)】、WASD 野外数据集【[arXiv:2303.05321](https://arxiv.org/abs/2303.05321)】、噪声鲁棒 ASD【[arXiv:2403.19002](https://arxiv.org/abs/2403.19002)】；但这些多为 GPU 模型，端侧需蒸馏/量化，短期用 MediaPipe 面部关键点 + 能量相关已足够。

#### 2.4 离线翻译：许可证矩阵决定上架形态

| 方案 | 体积/形态 | 语言 | 许可证（关键！） | Android/ARM 落地 | 来源 |
| --- | --- | --- | --- | --- | --- |
| **Helsinki-NLP/Opus-MT**（如 `opus-mt-zh-en`） | Marian 小模型，单语对通常数十–数百 MB | 上千语对（OPUS） | **CC-BY-4.0（可商用，需署名）**；HF 该模型下载 116k+ | Marian（MIT）/CTranslate2（MIT）/ONNX Runtime 均可跑；Argos Translate 即用此生态 | [HF 模型](https://huggingface.co/Helsinki-NLP/opus-mt-zh-en)、[Argos](https://github.com/argosopentech/argos-translate) |
| **Argos Translate** | 6,710★，MIT 代码，2026-11-28 活跃；基于 OpenNMT/CTranslate2 + Opus-MT 模型包 | 多语包，可离线下载 | 代码 MIT；**模型包许可证随包标注，商用前逐个核对** | Python/CLI/库；有 Android 集成先例（CTranslate2 支持 arm64） | [GitHub](https://github.com/argosopentech/argos-translate) |
| **Meta NLLB-200-distilled-600M** | 600M 蒸馏；另有 1.3B/3.3B | 200 语言 | **CC-BY-NC-4.0（禁商用）**；HF 下载 62 万 | 可转 ONNX/CT2 跑 ARM，但**不能进付费/商业商店包**，只能研究或免费非商业演示 | [HF 模型卡 API](https://huggingface.co/facebook/nllb-200-distilled-600M) |
| **Tencent HY-MT1.5-1.8B**（HoloVoice 当前推荐） | 1.8B，GGUF Q4 约 1.1GB；另有 FP8/GPTQ-Int4 与 7B | 33+ 语种（含繁中、粤语、藏语、维语、蒙古语、哈萨克语等） | **Tencent HY Community License**：免版税但地域排除 **EU/UK/韩国**；分发须附许可证全文+Notice、建议标 "Powered by Tencent HY"、须披露服务实际提供者且不得暗示腾讯背书；>1 亿 MAU 需另授权；不得用其输出改进其他 AI 模型；香港法管辖 | llama.cpp GGUF（HoloVoice 已接 `127.0.0.1:8080`）；ARMv9 CPU/Vulkan 可行 | [HF](https://huggingface.co/tencent/HY-MT1.5-1.8B)、[License](https://github.com/Tencent-Hunyuan/HY-MT/blob/main/License.txt)、[仓库 850★](https://github.com/Tencent-Hunyuan/HY-MT) |
| **Marian / OpenNMT 自研小模型** | 几十–几百 MB | 自选语对 | 框架 MIT；自训模型自有 | 最可控的商业路线；可用内部/开源平行语料微调 | [Marian](https://marian-nmt.github.io/)、[CTranslate2](https://github.com/OpenNMT/CTranslate2) |
| **端侧 LLM 翻译**（Qwen2.5-3B 等） | Q4 约 1.9GB | 多语 | 各模型许可证不同（Qwen 多为 Apache-2.0 类，需核对具体版本） | llama.cpp/LiteRT-LM；内存预算见既有文档 | 本仓库 [`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 2.3 |

**综合建议**：做一个**双翻译后端 + 许可证清单**设计——中国区商店默认 HY-MT（履行 Notice/署名/地域条款，且其藏/维/粤等语种对国内场景是独特优势）；海外区（尤其 EU/UK）默认 Opus-MT/Argos 或 Apache 许可的小 LLM，HY-MT 在海外包中不打包、不提供下载入口（许可证明确禁止 Territory 外使用）。翻译交互沿用已实现的 ClausePrefixTranslator（子句前缀提交、尾部节流），这是降低译文闪跳的正确产品决策。

### 3. "字幕出现在说话人下方"：空间锚定的技术路径与交互规范

#### 3.1 为什么这是 Space Pro 相对所有字幕眼镜的代差机会

竞品的空间能力受限于硬件：外挂字幕眼镜要么是固定 HUD（AirCaps/Meta 单目右镜、LEION/Captify 固定镜片），要么靠手机 App 做 2D 字幕；XRAI 的 3D 钉字幕需要用户手动把字幕"钉"在空间中，且其输入是手机麦克风（有效距离约 1.2 米、单/双麦为主）【媒体：[VisionXO](https://visionxo.com/articles/best-caption-glasses)】、【社区：[HN 35151340](https://news.ycombinator.com/item?id=35151340)】。Space Pro 同时拥有：① 4 麦空间音频录制阵列【官方：[规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)】；② 6 个鱼眼 VST/追踪相机 + RGB 透视 + dToF；③ 眼动追踪与表情模拟；④ 90Hz 空间合成器与 Spatial Compose/WorldAnchor；⑤ 端侧 NPU/CPU 算力。**"自动识别谁在说话 → 估计其方位/面部位置 → 把双语字幕卡片锚定在其胸上位置并随动"在 Space Pro 上是系统级能力，而在眼镜竞品上只是 App 级补丁。**

#### 3.2 三路信号融合架构（建议的目标管线）

```
音频路（4麦 PCM）                视觉路（VST Camera2/SpatialML）
  ├─ VAD（ten-vad）                ├─ 人脸/颅骨检测 + 关键点（眼/嘴）
  ├─ ASR 流式/精修                 ├─ jawOpen/表情能量
  ├─ CAM++ 声纹簇（Speaker ID）     └─ 人脸 TrackID + 曝光时刻 6DoF 位姿
  └─ DOA：GCC-PHAT/SRP-PHAT/SVD-PHAT
        │  方位角 θ_a(t)、置信度、混响/重叠标志
        ▼                            ▼
   时空关联层：声纹簇 ↔ DOA 方位 ↔ FaceTrackID
   （时间互相关 + AV 标定投影 + 匈牙利/贪心匹配 + 迟滞）
        ▼
   锚定层：颅骨刚性点 − 胸上 0.32m → 世界坐标
   （StagePoseHistory.atCapture + 3D One-Euro + 2cm 死区）
        ▼
   渲染层：高对比深底双语字幕卡（内容层）+ 说话人色签/名字（浮签）
   离 FOV → 边缘方向 Chevron；相机不可用 → 注视钉/环形座位图/HUD 兜底
```

**各组件的公开技术依据与可选实现**：

1. **声学定位（DOA）**：
   - ODAS（Open embeddeD Audition System）是 C 语言开源库，专做声源定位、跟踪、分离与后滤波，"optimized to run easily on low-cost embedded hardware"，MIT 许可，2026-10-26 仍推送；配套论文给出面向开闭阵列的轻量实时 SSL/跟踪方法【社区：[introlab/odas](https://github.com/introlab/odas)；[Grondin et al., Frontiers in Robotics and AI 2022](https://www.frontiersin.org/article/10.3389/frobt.2022.854444)；[arXiv:1812.00115](https://arxiv.org/abs/1812.00115)】。ODAS 原生面向 8/16 通道 USB 阵列，但其 GCC-PHAT/SRP-PHAT/SVD-PHAT 算法可移植为 Kotlin/Go 实现或通过 JNI 交叉编译 arm64。
   - **SVD-PHAT + 多项式回归视听标定**正是"把麦克风阵列听觉场与相机视觉场空间校准、在光学图像上叠加声学图像"的低成本方法，能处理相机非线性畸变【学术：[arXiv:2002.01440](https://arxiv.org/abs/2002.01440)】。我们可以用它做一次性/周期性的"麦阵方位 ↔ VST 相机像素方位"标定（头显上麦与相机的相对几何固定，理论上出厂参数 + 一次标定即可）。
   - Android 侧：`AudioRecord` 可通过 `AudioFormat` 的 channel mask 请求多声道采集，但**设备 HAL 是否向第三方应用暴露 4 麦原始通道、UNPROCESSED 源下通道映射如何，取决于厂商实现**；HoloVoice 目前只验证了单声道与 USB 立体声 L/R 拆分（`classifyStereoSplit`）。这是本主题最大的真机未知项（见待验证）。若系统只给单声道混音，则 DOA 退化为"利用头显已知波束/空间音频元数据 + 视觉路主导"，或引导用户使用 USB-C 外接多通道麦（拓展坞支持全功能 USB-C）。
2. **视觉说话人定位**：HoloVoice 已实现 Camera2 + SpatialML 人脸/颅骨跟踪、`SENSOR_TIMESTAMP` 对齐曝光时刻 HMD 位姿、FOV 86°H/62°V 反投影、眼距估距（钳制 0.95–3.6m）、颅骨中心 + 上 35% 兜底、胸上 −0.32m 垂直偏移、3D One-Euro（fcmin 1.1Hz/β0.35）与 2cm 死区（详见 `holovoice-xr/docs/OFFLINE_MODELS_AND_LATENCY.md` 第 7 节）。**关键纪律已被竞品/学术间接验证：绝不能锚在下颌 landmark 152**（说话时下颌以 3–6Hz 上下振荡 2–4cm，字幕会随音节弹跳致视疲劳）。
3. **跨模态绑定**：现有 `LipMotionVadCorrelator` 在 1.8s 滑窗内把每说话人 VAD 能量与最近人脸 jawOpen 样本（|dt|≤160ms）做归一化互相关，ρ≥0.55 且 ≥3 样本即锁定 SpeakerID↔FaceTrackID。这与 Google 在线视听会议转写系统的思路一致——后者用麦克风阵列 + 360° 相机，融合**人脸跟踪与识别、声源定位、说话人识别**与先验信息，并以连续语音分离处理重叠语音【学术：[arXiv:1912.04979](https://arxiv.org/abs/1912.04979)】。我们的增量是加入 DOA 方位相关性（即使没有唇动信号——例如说话人侧脸/遮挡嘴部——也能靠方位 + 声纹绑定）。
4. **重叠语音与多人**：短期用"声纹簇 + 方位 + 唇动"投票；中期在句级精修通道接 pyannote 分段/连续语音分离；产品上对无法唯一绑定的句子显示为"群聊"样式（多色堆叠或最近方位卡片），而不是乱贴。HN 上 XRAI 创始人承认的鸡尾酒会难题，我们不应在 Demo 中过度承诺，而应把"3 人以内、1.5–3m、安静/普通室内"作为验收场景并公开测试条件。

#### 3.3 字幕交互规范（从竞品与论文提炼的可执行清单）

| 维度 | 规范建议 | 证据 |
| --- | --- | --- |
| 锚点 | 刚性颅骨/头部中心，卡片位于胸上（约 −0.32m）；禁止锚下颌/嘴；距离钳制 0.95–3.6m | HoloVoice 已实现；【综合】 |
| 防抖 | 2cm 死区 + 自适应 One-Euro；锚定位姿用相机曝光时刻的 HMD 位姿插值，不用当前位姿 | `holovoice-xr` 文档 §7.2/7.3；Casiez et al. CHI 2012（One-Euro 原始论文，经 HoloVoice 引用） |
| 位置/字号 | 提供至少 3 档字号与 6 个位置预设（胸上/胸前/侧边/底部 HUD 等），设置持久化；支持阅读障碍友好字体（竞品已规划） | [Hearview](https://www.hearview.ai/)、[HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses) |
| 视觉材质 | 字幕内容层用高对比深底/实底条 + 白字，不用纯白玻璃承托双语（VST 亮背景对比不足 + VAC 风险）；控制件用 WhiteGlass 胶囊；说话人标签用小浮签 ≥17dp | 同目录 [`avp-design-porting.md`](avp-design-porting.md) 第 4 节 |
| 时序 | partial 首字 <500ms（目标 180–480ms）；final + 说话人在端点后 300–800ms；锚定投影与 ASR 解耦、90Hz 运行；译文子句前缀提交防闪跳 | `holovoice-xr` 文档 §4 |
| 离屏处理 | 说话人在 ±32° 半 FOV 外时显示边缘方向 Chevron + 实时角度，1 次转头聚焦；佩戴者 "ME" 固定底部边缘 | HoloVoice `PERIPHERAL_HUD` 模式 |
| 多说话人表达 | 每说话人固定颜色 + 名字/编号；当前发言者卡片高亮；历史句在独立转写窗（HoloVoiceTranscriptWindow）保留；环境声（掌声/笑声/警报）可作标签（Captify 已验证为卖点） | [HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses) |
| 可读性研究依据 | DHH 用户 UCD：定制 AR 字幕界面在 24 名 DHH 参与者中偏好率 87.5%，需求包括位置/字号/内容定制；透明显示双侧字幕可在 ASR 错误时让对话双方仍通过肢体语言沟通；AR 字幕会改变教师/口译员/字幕员的劳动分工，产品应考虑多人协作场景 | [arXiv:2501.02233](https://arxiv.org/abs/2501.02233)、[arXiv:2101.11326](https://arxiv.org/abs/2101.11326)、[arXiv:2607.21289](https://arxiv.org/abs/2607.21289) |
| 隐私与信任 | 全链路端侧、模型本地 UFS、录音指示与前台服务通知；相机/麦克风权限分级与用途说明；公开隐私政策写明数据不出设备（国行无 GMS 反而是卖点）；竞品中 Xander 以"不存储对话 + SOC 2"、AirCaps 以 GDPR/HIPAA 叙事建立信任 | [HearingTracker](https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses)、[AirCaps](https://www.aircaps.com/) |

### 4. 对现有项目的启示

#### 4.1 `pico-space-pro-kit` CLI（本仓库）

- **新增 `spacepro captions bench`**：在 B3110 上一键跑标准测试音频集（建议自备中英多人对话 + 噪声/距离梯度），分别测 ten-vad、X-ASR 480ms、SenseVoiceSmall int8、CAM++ 的 RTF、首字延迟、端点延迟、CER/WER、RSS、峰值温度与 90Hz 掉帧；输出 JSON + Markdown 报告。现有 [`SM8850P_OFFLINE_BENCHMARKS.md`](../../SM8850P_OFFLINE_BENCHMARKS.md) 第 6 节只有压测命令骨架与"RTF<0.3 目标"，这个子命令把目标变成可回归的实测基线，也是参赛材料中"真机实测"的证据来源。
- **新增 `spacepro captions models`（许可证感知模型清单）**：维护一份模型 manifest（文件名、版本、字节、SHA、许可证、商用/地域限制、来源 URL），区分"中国区包（可含 HY-MT）"与"全球包（Opus-MT/Argos + Apache/MIT ASR）"；`push-offline-models.sh` 按 `--region cn|global` 选择翻译后端。直接回应本报告第 2.4 节的许可证闸门。
- **新增 `spacepro captions doa-probe`**：通过 `adb shell` + 一个最小 Android 探针 APK（或 `dumpsys media.audio_flinger`/`AudioManager` 日志）枚举 `AudioRecord` 支持的 channel mask、`UNPROCESSED/CAMCORDER` 源下实际通道数与采样率，并录制多通道样本供 GCC-PHAT 离线验证；把"4 麦是否可多通道访问"从待验证变成文档化结论。
- **新增 `spacepro captions av-calibrate`（可选）**：实现 SVD-PHAT/多项式标定的主机侧工具，输入多通道录音与 VST 相机帧，输出麦阵方位→相机方位的标定参数，供 HoloVoice 运行时使用。
- CLI 文档可新增 `docs/CAPTIONS_OFFLINE_STACK.md`（或直接以本报告为调研入口），把本报告的选型矩阵固化为 `spacepro` 命令的帮助文本与模板。

#### 4.2 HoloVoice XR（旗舰项目，本报告的主要受益方）

1. **多说话人方位锚定 2.0（最高优先级，M）**：按第 3.2 节实现 DOA 通道（先做探针确认多通道；若不可得则实现"声纹簇 + 唇动 + 人脸位置"的更强融合，并预留 ODAS/JNI 接口）；把 `LipMotionVadCorrelator` 升级为 `SpeakerFaceBinder`，融合 DOA 方位似然、唇动相关、声纹质心距离三路证据，输出带置信度的绑定；低置信时走现有四级兜底。验收场景：3 人圆桌、1.5–3m、中英混合、普通室内噪声，录 30 分钟 soak。
2. **NPU 加速 spike（M）**：以官方 [SM8850 QNN APK](https://k2-fsa.github.io/sherpa/onnx/android/apk-qnn-asr-streaming.html) 为参照（只作性能/可行性参照，不拷 APK），评估在 HoloVoice APK 内集成 ONNX Runtime QNN EP 或 sherpa QNN 构建的可行性；对照 CPU int8 的 RTF/功耗/温度；若锁机签名限制阻断 FastRPC，则维持 CPU 双线程串行管线（已验证稳定）并在文档写明。
3. **商业合规翻译双后端（S）**：接入 Opus-MT/Argos（或 CTranslate2 + Opus 模型）作为全球默认；HY-MT 保留为中国区可选并在 App"关于/开源许可"中加入 Tencent HY Community License 全文与 Notice；商店隐私政策与版权页同步。这一步直接解除海外上架与参赛（Devpost 全球赛）的合规隐患。
4. **产品化交互补齐（S–M）**：位置预设 × 字号档位、说话人颜色/名字、环境声标签、字幕卡高对比材质（按 [`avp-design-porting.md`](avp-design-porting.md) 规范）、独立转写窗的导出（TXT/SRT/JSON，含说话人时间戳）；增加"无障碍模式"（更大字号、更高对比、关闭装饰动画、字幕常驻底部）。
5. **参赛包升级（S，赶 12/19）**：录 <3 分钟真实实录时用"3 人圆桌 + 中英切换 + 说话人走动 + 离 FOV 箭头"脚本，展示自动锚定与离线冷启动；README 写明测试条件（模型一键推送、测试音频集、实测 RTF）；准备中英文两版；叙事主线"全球第一个在 MR 头显上把离线双语字幕自动锚定到说话人身上的开源应用"，对标 XRAI/AirCaps 但强调端侧隐私与空间锚定代差。
6. **中长期：空间字幕 SDK 化（L）**：把锚定/融合/渲染层抽成独立 Kotlin 库（Apache-2.0），供 Persona、OpenLark 会议场景与第三方无障碍应用调用；参考 MentraOS 的开源眼镜 OS 生态打法，建立技术品牌。

#### 4.3 GazeDrop XR

- GazeDrop 已有眼动注视 + 捏合的交互底座；HoloVoice 的 `GAZE_PIN` 模式与 GazeDrop 的 gaze ray 可共用同一套 `EyeTrackingProvider`/射线工具。可增加"**注视字幕卡 → 捏合固定/放大/复制**"与"**注视某说话人 → 字幕焦点加权到该说话人**"；GazeDrop 的文件/内容投递能力可把会议字幕导出文件投递给其他窗口/设备。两者在参赛演示中可组成"看到字幕 → 捏合钉住 → GazeDrop 分享转写"的闭环。

#### 4.4 NetSight MR

- NetSight 的局域网设备发现与网络雷达可用于：① 发现同一 LAN 内的 HoloVoice 手机伴侣/daemon 与多设备字幕流（XRAI Stream 式多设备推送在我们栈里已有 WS 基础）；② 在网络雷达中增加"音频端点/麦克风通道"视图，辅助 `doa-probe` 与 USB-C 声卡麦诊断；③ B2B 方案中把"字幕节点 + 网络状态"打包给展馆/企业运维。关联度中等，建议作为集成演示而非独立功能。

#### 4.5 Neon Coaster 与空间小游戏

- 为 Neon Coaster 增加**无障碍字幕/旁白模式**：把游戏内语音、过山车安全提示、环境事件转成空间字幕（可用 HoloVoice 引擎或预录字幕），并把关键音效（弯道、加速、奖励）做成视觉/触觉双通道提示——这正好契合 PICO 大赛历届获奖母题中的无障碍方向（见 [`pico-contests.md`](pico-contests.md)）。
- 可孵化一个与语音强相关的空间小游戏（见点子 6），复用 VAD/ASR/声纹与空间锚定。

#### 4.6 Persona / Buffin / OpenLark 客户端

- **Persona**：其空间 Avatar 可订阅 HoloVoice 的说话人状态与字幕事件，实现"谁说话、哪个 Avatar 口型/表情响应"；`jawOpen` 能量与字幕时间戳可驱动 Avatar 口型（SystemAnimator 的 MediaPipe 管线参考见 [`github-xr-repos.md`](github-xr-repos.md)，注意其 CC BY-NC-SA 限制只参考不拷码）。
- **Buffin**：可消费 HoloVoice 的实时转写流做会议摘要/待办/翻译编排（端侧 LLM 走既有 HY-MT/Qwen 或 Mac 卸载），形成"字幕 → Agent 纪要"闭环。
- **OpenLark 客户端**：会议场景可把飞书会议音频经 HoloVoice 做离线/本地字幕与说话人分离，再由 olk 能力写入纪要；但按 [`pico-contests.md`](pico-contests.md) 的合规判断，OpenLark/飞书品牌与真实登录态不适合作为独立参赛或商店主推，只在 HoloVoice/Persona 的**脱敏集成场景**中出现。

### 5. 可落地的点子（按价值排序）

>  effort：S ≈ 1 周内；M ≈ 2–6 周；L ≈ 2–3 个月以上。

1. **HoloVoice 空间说话人字幕 2.0：4 麦 DOA + 视听融合自动锚定（M，最高价值）**
   - 做法：先写 `doa-probe` 确认多通道；Kotlin/Go 实现 GCC-PHAT/SRP-PHAT（或 JNI 移植 ODAS 算法子集）输出方位；用 SVD-PHAT + 多项式标定把方位映射到 VST 相机坐标；把现有唇动互相关升级为"声纹簇 + DOA + 人脸 Track"三证据绑定；字幕卡自动落在说话人胸上；低置信兜底四级模式。建 3 人圆桌测试集与回归脚本。
   - 所需能力：Android AudioRecord/AudioFlinger 通道知识、信号处理（PHAT/波束）、Camera2/SpatialML、Kotlin Coroutines、sherpa-onnx JNI、真机 Perfetto 调试。
   - 目标项目：HoloVoice XR、pico-space-pro-kit CLI。
   - 价值：直接形成对 XRAI/AirCaps 的代差叙事，服务 12/19 中国区与 2027-02-01 全球赛，也是 B2B 方案核心。

2. **许可证合规的全球离线翻译包 + CLI 模型清单（S）**
   - 做法：接入 Argos/Opus-MT（CC-BY-4.0）或 CTranslate2 Marian 小模型作为海外默认；HY-MT 按地域分包并加许可证/Notice；`spacepro captions models --region` 生成 manifest 与推送脚本；App 内开源许可页自动列出模型许可证。
   - 所需能力：HuggingFace/ModelScope 模型转换（ONNX/CT2）、Gradle  flavors/资源分包、开源合规常识。
   - 目标项目：HoloVoice XR、pico-space-pro-kit CLI。
   - 价值：解除全球商店与 Devpost 参赛的合规风险，成本极低。

3. **`spacepro captions bench` 真机基准与公开评测集（S–M）**
   - 做法：编写可复现基准（测试音频 + 指标 + 报告），在 B3110 上产出 CPU int8 / QNN（若可行）/Mac 卸载三档 RTF、延迟、CER、功耗、温度数据；录制并开源一个"中英多人 + 方位标注 + 噪声梯度"的小型字幕评测集（注意隐私与授权）。
   - 所需能力：Python 评测脚本、sherpa-onnx API、adb/Perfetto、音频标注。
   - 目标项目：pico-space-pro-kit CLI、HoloVoice XR。
   - 价值：参赛材料的硬证据；建立技术品牌；后续论文/社区传播素材。

4. **"空间字幕 SDK"开源组件（M–L）**
   - 做法：把锚定数学、One-Euro、人脸/唇动关联、DOA 融合、字幕渲染规范抽成 `spatial-caption-kit`（Kotlin/Android，Apache-2.0），含 Compose 字幕卡组件与 WebSpatial 版本；写接入文档与 Demo。
   - 所需能力：库设计、Kotlin Multiplatform/Android Library、文档与示例维护。
   - 目标项目：HoloVoice XR、Persona、未来第三方应用。
   - 价值：对标 MentraOS/AugmentOS 的生态位，B2B 授权与咨询入口（与 [`monetization.md`](monetization.md) 的"空间字幕 SDK"产品化判断一致）。

5. **听障无障碍参赛包 + DHH 用户共创测试（M）**
   - 做法：按 arXiv:2501.02233 的 UCD 方法，找 3–8 名 DHH/HOH 用户（可通过国内聋人协会/高校无障碍中心或线上社区）做任务测试（餐厅、课堂、会议、车站模拟），记录偏好与问题；产出 <3 分钟真实实录 + 用户证言（获授权、脱敏）；材料强调离线隐私与空间锚定。
   - 所需能力：用户研究、无障碍设计、视频剪辑、中英双语材料。
   - 目标项目：HoloVoice XR。
   - 价值：历届 PICO 大赛无障碍/听障是获奖母题（见 [`pico-contests.md`](pico-contests.md)）；真实用户证据显著提升评分与媒体故事性。

6. **"回声花园 / 字幕侦探"语音空间小游戏（M）**
   - 做法：两个方向选一：① 把既有"回声花园"（听一句再回奏）升级为 VAD/ASR 评分的语音节奏游戏，字幕与视觉脉冲双通道，天然无障碍；② "字幕侦探"——多人在真实/虚拟空间对话，玩家靠空间字幕与声源方位找出"谁在说谎/谁是 NPC"，复用 HoloVoice 分离与锚定。
   - 所需能力：Three.js/WebXR 或 Spatial Compose、游戏设计、sherpa 管线集成。
   - 目标项目：Neon Coaster 团队/新空间小游戏、HoloVoice。
   - 价值：把语音能力变成可传播的游戏 Demo，冲 Most Viral 与游戏类奖项。

7. **文旅/交通/展馆"空间字幕导览" B2B 方案（L，商务驱动）**
   - 做法：参照 XRAI 在 DFW 机场、Bristol 车站、荷兰艺术节的机构落地路径，面向国内博物馆/展馆/高铁站/高校，提供"Space Pro + HoloVoice 离线多语字幕 + 空间锚定 + 转写后台"的成套方案（离线合规、数据不出场）；先做 1 个免费试点换案例。
   - 所需能力：方案打包、商务、部署运维、企业隐私协议；可与 [`monetization.md`](monetization.md) 的 ¥8–50 万报价锚点衔接。
   - 目标项目：HoloVoice XR、NetSight MR、pico-space-pro-kit。
   - 价值：验证付费意愿，形成企业商店版本与稳定收入。

8. **多端字幕分发漏斗：HoloVoice Web 字幕页 / 手机伴侣增强（S）**
   - 做法：把现有手机伴侣页扩展为"任意浏览器打开即字幕"的 WebRTC/AudioWorklet 客户端（已有 `/companion` 与 WS），并提供 WebXR 字幕场景页，使没有 Space Pro 的用户也能用手机/普通 AR 眼镜体验引擎，为商店与开源项目引流；对标 XRAI"无眼镜也能 Android 试用"的获客策略。
   - 所需能力：Web Audio、WebSocket、PWA、WebXR 基础。
   - 目标项目：HoloVoice XR（web/）。
   - 价值：扩大用户漏斗与参赛 Demo 可访问性（评委无设备时可用手机体验）。

### 6. 待验证（诚实清单）

1. **Space Pro 4 麦的多通道可访问性**：第三方 App 在 `AudioSource.UNPROCESSED/CAMCORDER` 下能否打开 2/4 通道 PCM、通道与物理麦位的映射、采样率与增益；需 `doa-probe` 真机实测并录音验证。官方规格页只确认"4 个麦克风，支持空间音频录制"【官方：[规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)】，未公开阵列几何与 HAL 通道策略——**未找到公开来源**。
2. **QNN/NPU 集成可行性与收益**：官方 SM8850 QNN APK 证明模型可在 HTP 运行，但 HoloVoice 自有 APK 内集成 QNN EP/库是否受 Android 16 Linker Namespace、SELinux 与锁机 FastRPC 签名限制（本仓库文档记录过 unsigned PD 启动失败），以及 NPU vs CPU int8 的 RTF/功耗/温度差异，均需 spike 与 Perfetto 实测；sherpa QNN 文档未提供任何基准数字。
3. **真机性能数字**：本报告引用的 RTF<0.3、延迟区间、RSS 区间多为仓库工程预算/目标或模型方口径；B3110 热态、Shared Space 多窗并跑、30 分钟以上长时会议的实际表现需 `captions bench` 与 soak 测试。
4. **模型权重许可证明细**：`x-asr-480ms-...-2026-06-05`、`3dspeaker_..._advanced.onnx`（sherpa release 的 `speaker-recongition-models` 拼写）、SenseVoice int8 包的具体商用条款需逐文件核对（sherpa 文档明确模型许可各异）；CAM++ 代码 Apache-2.0 不等于权重自动可商用。
5. **HY-MT 许可证的地域与分发实操**：Tencent HY Community License 排除 EU/UK/韩国且有分发义务与 AUP（含公开场景 AI 生成内容标识要求）；海外商店包是否完全不包含模型、是否允许从中国区服务下载，需结合商店地区与法务确认；月活 1 亿阈值对我们当前不适用但条款需知悉。
6. **PICO 感知 API 开放度**：SpatialML 人脸/表情（cranium/jawOpen）对第三方应用的授权方式、`SecureMR` 沙箱与 `RelaxMR` readback 的实际可用范围、相机数据是否可在 Full Space 外使用，需按 PICO 最新 Spatial SDK 文档与真机验证（同目录 [`pico-official-dev.md`](pico-official-dev.md) 已列计划）。
7. **竞品价格/功能时效性**：AirCaps/Hearview/Captify/LEION 的价格与套餐在 2026-12 处于促销期（Black Friday/圣诞），且第三方横评自身存在价格/平台矛盾；本报告已标注矛盾，正式商业分析时应以各官网下单页实时信息为准。XRAI 官网在本调研环境直连失败（2026-12-04 核查复现 TLS 重置），引用的是 Wayback 精确快照（首页 2026-10-08、AR2 页 2026-05-09、定价页 2025-10-25、平台页 2025-09-06；表中数字已逐页核对），2026-12 最新页面可能已有变化。
8. **Reddit 用户经验缺失**：reddit.com JSON 在本机返回 403，未获取 r/PicoXR、r/deaf、r/HearingAids 的最新用户帖；建议后续用已授权的浏览器会话或 ego-browser 补采真实用户对 XRAI/AirCaps/字幕眼镜的长期使用反馈（尤其续航、佩戴、噪声场景）。
9. **PICO 第一方字幕/无障碍能力**：未找到 PICO OS 6 自带系统级实时字幕或 PICO 商店内成熟字幕应用的公开权威来源；需在真机设置与 PICO 商店内核查（这既可能是竞争，也可能是官方合作接口）。
10. **学术方案端侧化**：Active Speaker Detection 模型（TalkNet 等）与重叠语音分离模型在 SM8850 上的量化/蒸馏可行性未实测；短期以几何+能量融合为主，ASD 作为研究预研。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| PICO Space Pro 官方规格页 | https://www.picoxr.com/cn/products/pico-space-pro/specs | 访问 2026-12-04 | 4 麦克风+空间音频录制；6 单色鱼眼+IR；眼动 RGB+ dToF；4 IR 眼动相机；眼动与表情模拟；骁龙至尊空间计算处理器 |
| Google Blog — Building and testing helpful AR experiences | https://blog.google/products-and-platforms/products/google-ar-vr/building-and-testing-helpful-ar-experiences/ | 2022-07-19 | Google AR 原型实时翻译+转写字幕；含镜显/麦/相机；不支持拍照录像；2022-08 数十名 Googler+可信测试者公共场景测试 |
| CNBC — Google smart glasses prototype translates languages in real time | https://www.cnbc.com/2022/05/11/google-smart-glasses-prototype-translates-languages-in-real-time.html | 2022-05-11 | I/O 2022 发布字幕/翻译眼镜原型的当日报道 |
| TechRadar — Google blows our minds at I/O with live-translation glasses | https://www.techradar.com/news/google-blows-our-minds-with-live-translation-glasses | 2022-05 | I/O 现场演示报道（正文抓取受限，仅作线索） |
| XRAI Glass 官网（Wayback 快照） | https://web.archive.org/web/20261008114631/https://xrai.glass/ | 快照 2026-10-08 | 产品矩阵、300+ 语言、Speaker ID、AI 助手、企业线；DFW 机场(2025-08-04)、荷兰艺术节(2025-07-09)、Bristol 车站(2026-07-30)新闻；名人背书 |
| XRAI Pricing（Wayback） | https://web.archive.org/web/20251025053645/https://xrai.glass/pricing/ | 快照 2025-10-25 | Free Essentials 离线引擎、无限分钟、20 语言；Premium €15/月（年付 25% off）或 €20/月付，600 转写+300 翻译 pro 分钟、223 语言；Ultimate €30 年付/€40 月付，1800+1200；充值包 600/1800/3600/108000 分钟；60 分钟会话上限 |
| XRAI AR2 产品页（Wayback） | https://web.archive.org/web/20260509165524/https://xrai.glass/ar2/ | 快照 2026-05-09 | $699 买断、No subscriptions、含 3600 pro 分钟；98%+（安静一对一离线口径）、300+ 语言、8h+、盒充 12 次/96h、2500nits 对 1500、离线模式；49g/3 麦 360°；4.5(124)；创始团队来自 Microsoft/Amazon/Google |
| XRAI Platforms（Wayback） | https://web.archive.org/web/20250906043150/https://xrai.glass/platforms/ | 快照 2025-09-06 | iOS/Android/Windows、Teams、Dante、XRAI Stream/TV、Azure/AWS Marketplace；页脚 XRAI Inc. 特拉华注册 No. 7078137（©2025） |
| TranscribeGlass 品牌变更公告 | https://www.transcribeglass.com/ | 访问 2026-12-04 | TranscribeGlass 更名 AirCaps，扩展翻译/会议摘要 |
| AirCaps 官网 | https://www.aircaps.com/ | 访问 2026-12-04（页脚 ©2025） | $659 起；Pro $20/月；9 语言免费；60+ Pro；97%/300ms 宣称；49g/8h/4 麦波束；YC；创始人；5000+ 客户；HSA/FSA |
| Hearview 官网 | https://www.hearview.ai/ | 访问 2026-12-04（©2026，素材 2026-10/12） | Hearview Lite $399/约28g/140+语言/无订阅；App ID 6502384670、包名 com.xiaoi.android.smartglasses；6 位置×3 字号；说话人分段；MYVU Air $419 |
| HearingTracker — AR Live Captioning Glasses Review: Real-time AI Transcriptions（URL slug 仍为 five-ar-live-captioning-glasses） | https://www.hearingtracker.com/hearing-glasses/hear-with-your-eyes-five-ar-live-captioning-glasses | 原文 2023-08-01，页面更新 2026-06-08（Carly Sygrove；2026-12-04 核查） | XRAI/Xander/LEION/AirCaps/Captify + Meta Ray-Ban Display 六款横评：价格、架构、续航、显示、说话人功能、CES 实测；Xander VA 免费引述联创 Alex Westner；LEION Hey2 无前摄/扬声器；Meta 电话字幕当时仅英语 |
| VisionXO — Best Caption Glasses (2026) | https://visionxo.com/articles/best-caption-glasses | 2026-10-17 | G2 $599、Captify Pro $699/$849、Ray-Ban Display $799、XRAI AR2 $699、Xander II $2,999、AirCaps $659；离线/云与说话人归属对比 |
| Meta Newsroom — AI Wearables Changing the Game for Disabled People | https://about.fb.com/news/2026/05/meta-ai-wearables-changing-the-game-for-disabled-people/amp/ | 2026-05 | Ray-Ban Display 已推电话/IM 字幕（英语）；Be My Eyes 集成；DAT 工具包；2026-05-21 NYC 活动 |
| Meta Newsroom — Meta Ray-Ban Display with EMG Wristband | https://about.fb.com/news/2025/09/meta-ray-ban-display-ai-glasses-emg-wristband/amp/ | 2025-09 | Ray-Ban Display 与 Neural Band 发布 |
| HN 讨论 35151340（SCMP 字幕眼镜视频） | https://news.ycombinator.com/item?id=35151340 | 2023-03-14 | 289 分/176 评；XRAI 创始人 Dan Scarfe 承认鸡尾酒会问题 WIP、3DOF 可钉字幕、Android 12+ 可免眼镜试用；听障视角讨论 |
| SCMP YouTube 视频 | https://www.youtube.com/watch?v=LauvOTnZMZg | 2023-03 | 《Live-caption glasses let deaf people read conversations using augmented reality》，South China Morning Post |
| HN 讨论 32320003（XRAI 早期） | https://news.ycombinator.com/item?id=32320003 | 2022-08-02（8 分） | 以 xrai.glass 为链接的早期 HN 讨论帖；社区质疑公司仅成立一个月、使用廉价虚拟地址（评论原话已核对） |
| MentraOS GitHub | https://github.com/Mentra-Community/MentraOS | 2025-09 起 | 开源智能眼镜 OS；Show HN 206 分 https://news.ycombinator.com/item?id=45140381 |
| HN — Mentra 首款带 App Store 眼镜新闻稿 | https://news.ycombinator.com/item?id=46643709 | 2026-01-16 | Mentra 眼镜 2026 上半年/应用商店叙事 |
| HN — Even Realities Smart Glasses: G2（讨论主帖） | https://news.ycombinator.com/item?id=45917752 | 2025-11-13（38 分/68 评） | G2 社区讨论主帖；原引用的 45978241 是该帖内 2025-11-19 一条评论（chrischen），链接仍有效 |
| ASCII.jp — INMO GO3 实机评测 | https://ascii.jp/elem/000/004/430/4430801/ | 2026 | INMO GO3 同时通译+AI 搜索实机评测 |
| sherpa-onnx GitHub | https://github.com/k2-fsa/sherpa-onnx | 2026-12-03 推送 | 16,415★、Apache-2.0；STT/TTS/分离/增强/分离/VAD |
| sherpa-onnx v2.0.3 Release | https://github.com/k2-fsa/sherpa-onnx/releases/tag/v2.0.3 | 2026-11-22 | 静态 ORT AAR 38MB、QNN/RKNN AAR、多平台原生 jar |
| sherpa 文档 — Speaker Diarization | https://k2-fsa.github.io/sherpa/onnx/speaker-diarization/index.html | 文档版 sherpa 1.3（访问 2026-12-04） | pyannote-segmentation-3-0/reverb-diarization-v1 + 3D-Speaker/NeMo 嵌入；全语言 API 与 Android APK |
| sherpa 文档 — Qualcomm NPU QNN 流式 ASR APK | https://k2-fsa.github.io/sherpa/onnx/android/apk-qnn-asr-streaming.html | 访问 2026-12-04 | QNN HTP；SM8350+ 点名 SM8850；SM8850 专用 x-asr-480ms APK；HF 下载 |
| sherpa 文档 — 流式 ASR APK 索引 | https://k2-fsa.github.io/sherpa/onnx/android/apk.html | 访问 2026-12-04 | 29 模型配置；Zipformer/Paraformer/NeMo CTC/Nemotron 0.6B/T-One/Vosk；模型许可需自查 |
| QwenAudio/SenseVoice | https://github.com/QwenAudio/SenseVoice | 2026-12-02 推送 | 9,866★ MIT；SenseVoiceSmall 234M、5 语+情感+事件；比 Whisper-Small 快 5x/Whisper-Large 15x；GGUF/llama.cpp 边缘运行时 |
| modelscope/FunASR | https://github.com/modelscope/FunASR | 2026-12-02 推送 | 21,210★ MIT；Paraformer-zh/streaming 各 220M；SenseVoice+FSMN-VAD+CAM++ 管线；CPU/边缘配方 |
| modelscope/3D-Speaker | https://github.com/modelscope/3D-Speaker | 2025-12-08 推送 | 3,231★ Apache-2.0；CAM++ 7.2M、VoxCeleb EER 0.65%、20 万说话人；DER 基准优于 pyannote 若干集 |
| ggml-org/whisper.cpp | https://github.com/ggml-org/whisper.cpp | v1.9.6；2026-12-01 推送 | 55,839★ MIT；官方 Android 示例；ARM NEON/Vulkan |
| introlab/odas | https://github.com/introlab/odas | 2026-10-26 推送 | 1,104★ MIT；嵌入式声源定位/跟踪/分离 C 库 |
| ODAS 论文（Frontiers in Robotics and AI） | https://www.frontiersin.org/article/10.3389/frobt.2022.854444 | 2022 | ODAS 系统论文 |
| Lightweight SSL Methods（SVD-PHAT 等） | https://arxiv.org/abs/1812.00115 | 2019 | 开闭阵列轻量实时声源定位与跟踪 |
| Audio-Visual Calibration with SVD-PHAT | https://arxiv.org/abs/2002.01440 | 2020-02-04 | 多项式回归标定麦阵听觉场与相机视觉场、声学图像叠加 |
| Advances in Online Audio-Visual Meeting Transcription | https://arxiv.org/abs/1912.04979 | 2019-12-10 | 麦阵+360 相机；人脸跟踪/识别+SSL+声纹融合在线分离；重叠语音 |
| See-Through Captions | https://arxiv.org/abs/2101.11326 | 2021-01-27 | 透明显示双侧字幕，维持肢体语言并应对 ASR 错误 |
| Tailored Real-time AR Captioning for DHH Students | https://arxiv.org/abs/2501.02233 | 2025-01-04 | UCD（8 DHH 学生+2 教师）；24 人研究 87.5% 偏好 |
| Reimagining the AR Accessibility Ecosystem for Deaf Students (ARRAE) | https://arxiv.org/abs/2607.21289 | 2026-07-23 | AR 字幕对教师/口译员/字幕员劳动与注意力分裂的影响 |
| End-to-End Active Speaker Detection | https://arxiv.org/abs/2203.14250 | 2022-03-27 | 端到端 ASD（TalkNet 路线） |
| A Light Weight Model for Active Speaker Detection | https://arxiv.org/abs/2303.04439 | 2023-03-08 | 轻量 ASD，端侧候选 |
| WASD: Wilder Active Speaker Detection Dataset | https://arxiv.org/abs/2303.05321 | 2023-03-09 | 野外 ASD 数据集 |
| Robust Active Speaker Detection in Noisy Environments | https://arxiv.org/abs/2403.19002 | 2024-03-27 | 噪声鲁棒活跃说话人检测（正文 2.3 引用，原来源表漏列，核查补入） |
| FunAudioLLM 论文（SenseVoice/CosyVoice） | https://arxiv.org/abs/2407.04051 | 2024-07-04 | SenseVoice-Small 5 语低延迟；Large 50+ 语 |
| HF — facebook/nllb-200-distilled-600M | https://huggingface.co/facebook/nllb-200-distilled-600M | 访问 2026-12-04 | 600M 蒸馏、200 语；许可证 CC-BY-NC-4.0（禁商用） |
| HF — Helsinki-NLP/opus-mt-zh-en | https://huggingface.co/Helsinki-NLP/opus-mt-zh-en | 访问 2026-12-04 | Opus-MT 中英模型；CC-BY-4.0；下载 11.6 万 |
| Tencent HY-MT1.5-1.8B | https://huggingface.co/tencent/HY-MT1.5-1.8B | 模型发布 2025-12-30 | 1.8B 翻译模型、33+ 语种、GGUF/Int4/FP8 |
| Tencent HY Community License | https://github.com/Tencent-Hunyuan/HY-MT/blob/main/License.txt | 2025-12-30 | 地域排除 EU/UK/韩国；分发义务；1 亿 MAU 条款；AUP |
| argosopentech/argos-translate | https://github.com/argosopentech/argos-translate | 2026-11-28 推送 | 6,710★ MIT；离线翻译库/CLI，Opus-MT 模型生态 |
| 本仓库 — 离线 AI 与 Air-Gap 工作流 | ../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md | 仓库当前版本 | HoloVoice 栈架构、模型清单、内存红线、采集源铁律 |
| 本仓库 — SM8850P 离线基准 | ../../SM8850P_OFFLINE_BENCHMARKS.md | 仓库当前版本 | 模型字节/SHA、SIGILL #3490、压测命令与 RTF 目标 |
| holovoice-xr — 离线模型与延迟规范 | https://github.com/Boulea7/holovoice-xr/blob/main/docs/OFFLINE_MODELS_AND_LATENCY.md | 2026-12 提交 | 五级延迟表、CAM++ 聚类数学、颅骨锚定/One-Euro/唇动关联/四级兜底 |
| 同目录 — avp-design-porting.md | avp-design-porting.md | 2026-12-04 | 字幕双材质规范与 visionOS 设计参考 |
| 同目录 — pico-contests.md | pico-contests.md | 2026-12-04 | 大赛时间窗、获奖母题、HoloVoice 参赛定位 |
| 同目录 — monetization.md | monetization.md | 2026-12-04 | 定价与 B2B 方案包锚点 |

---

*本报告为 `pico-space-pro-kit` 公开仓库调研文档，所有外部事实均附来源；标注"未找到公开来源"的条目不得在对外材料中当作已验证结论引用。涉及真机性能与权限的结论以 `spacepro captions bench/doa-probe` 实测为准。*
