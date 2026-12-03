# 极客湾 PICO Space Pro 视频深度取证：测试内容、SDK 能力与「CyberDeck」赛博朋克演示真相

> 调研对象：极客湾 Geekerwan 首发上手视频《PICO Space Pro上手体验：VR头显的终极答案？》
> B 站：<https://www.bilibili.com/video/BV1KJkvzvEfP>（`BV1KJkvzvEfP`，UP 主「极客湾Geekerwan」mid `25876945`，2026-12-02 22:28:22 北京时间发布（view API `pubdate=1796221702` 核验一致），时长 592 秒即 9 分 52 秒（view API `duration=592` 与 YouTube 镜像 `lengthSeconds=592` 一致；原稿「9 分 51 秒」为取整误差，事实核查已更正），4K 3840×2160）
> YouTube 镜像：<https://www.youtube.com/watch?v=4eVDZTVZDI4>（频道 `@Geekerwaan`，2026-12-03 上传，含中文原音轨与英文 AI 配音双音轨；非极客湾官方频道）
> 调研时间：2026-12-04（北京时间凌晨）。本报告只补充 `docs/` 既有文档未核实的细节，所有结论按「官方说法 / 媒体测评 / 用户经验 / 本报告视频取证」分级。

## 结论速览

1. **视频性质是发布日首发上手体验，不是芯片实测或拆解**：全片没有 Geekbench/3DMark 跑分、没有帧率曲线、没有功耗能效曲线、没有破坏性拆解。性能相关内容只有官方规格复述、一张「VST 透视延迟 PICO Space Pro 10ms vs Apple Vision Pro 12ms」的官方风格对比图，以及开发屏幕里一闪而过的 Debug 包 GPU 温度（62.7°C / 53.2°C）。
2. **片尾「赛博朋克 2077 / 看门狗」演示确有其物，应用名叫 `CyberDeck`**，是极客湾团队自研的内部 MR 演示项目（Antigravity 工作区名 `PicoCode`，会话名「Pico MR Cyberpunk Software Planning」，Android 模块 `pico-mr-app`，包名 `com.cyberdeck.mr`）。它不是视频里「现场一行行写出来」的直播 coding，而是一段制作精良的开发流程蒙太奇：屏幕录像显示 AI Agent 在分析、优化一个已经存在的工程。
3. **CyberDeck 的实现栈可从 1080p 画面逐帧读出**：旁白称「用 PICO 的 Spatial SDK、用 C++ 开发」；但屏幕上实际可见的源码是 **Kotlin**（`CyberDeckController.kt`、`QuickhackMenuPanel.kt`、`VideoStreamWindow.kt`、`SpatialWindowManager.kt`、`com.cyberdeck.mr.media.LowLatencyCamDecoder.kt`，后者用 Android `MediaCodec` 做低延迟摄像头解码、带 IDR 恢复与 FPS 统计），配套 `web_ui.py` 与 `simulate_rtmp_camera.ps1`；性能面板还出现 `KiroshiTargetState`（赛博朋克「歧路司/Kiroshi 光学义眼」命名）广播优化项。
4. **开发工具链是官方 `PICO CLI` + MCP + AI Agent**：视频中的官方幻灯片写明「PICO CLI｜仅需一行指令｜用任意 Agent 开发空间应用」，终端显示 `pico-cli 0.7.0`；实操屏幕是 Google **Antigravity**（Orchestrator Gemini 模型）通过 `pico-cli` MCP 工具执行 `pico-cli perf target inspect`、分析源码、做性能优化。npm registry 证实官方包为 [`@picoxr/pico-cli`](https://www.npmjs.com/package/@picoxr/pico-cli)，视频当天（2026-12-02）恰好发布 **1.0.0**（registry 时间戳 09:17:53 UTC 核验一致）；CLI 本体以 npm 包分发、`package.json` 无仓库/许可证字段（1.0.0 tarball 内为 PICO SDK License 专有许可，定性见 3.3），但其 Agent 插件与 Skills 仓库 [`Pico-Developer/PICO-Intelligent-Plugins`](https://github.com/Pico-Developer/PICO-Intelligent-Plugins) 以 **Apache-2.0** 开源（GitHub API 与 README 核验），官方支持 13 个 Agent 主机（README 与官方 quickstart 表格逐条一致，含 Claude Code、Codex、Cursor、Antigravity CLI `agy`、DeepSeek Harness `dsh` 等）。
5. **CyberDeck 未开源**：截至 2026-12-04，GitHub 仓库与代码搜索均找不到 `CyberDeckMR`、`CyberDeckController`、`QuickhackMenuPanel`、`KiroshiTargetState` 等唯一标识；视频简介也没有仓库链接。可公开复现的是它依赖的开源底座：MC 移植起点是开源项目 **QuestCraft**（画面标题卡明确写 `QUESTCRAFT / POJLIB X VIVECRAFT`，即 [QuestCraftPlusPlus/QuestCraft](https://github.com/QuestCraftPlusPlus/QuestCraft)，PojLib + Vivecraft，官方 README 声明已支持 Pico Neo 3 / 4 / 4U），以及 PICO 官方开源的 Spatial SDK 样例与智能插件。
6. **交互范式被弹幕和社区迅速命名为「真正的空间计算」**：07:29–08:00 演示段弹幕密度全片最高，关键词是「看门狗」「赛博朋克2077」「歧路司光学义眼」「贾维斯」「接入米家就能看向设备隔空控制」；时间轴弹幕（1200 条）与高赞评论显示观众注意力集中在「AI 开发能力人人可复制」「价格劝退」「工业/医疗场景」三点。
7. **视频对硬件的核心纠偏与既有文档一致但口播型号有歧义**：明确主 SoC 不是 XR2+ Gen 2，而是「高通骁龙®至尊空间计算处理器」+ 自研 `PICO Luna` 协处理器双芯；中文旁白在芯片定位处的发音经两次 ASR 复听分别得到「815 的类似物」「8E5 类似物」，英文 AI 配音作「analog to the 8 Gen 2」，三者都不足以精确还原口播型号；视频画面的拆解动画只标注营销名，未给主频/核心/Adreno 型号。真机平台 `SM8850P` 与 4.6/3.62GHz Oryon + Adreno 840 + 16GB 的说法来自官方发布资料与本仓库真机探针（见 `docs/WIRELESS_AND_NETWORKING.md`），不应记在该视频名下。
8. **该视频是 PICO 发布日全网宣发矩阵的一环**：弹幕大量「商单」「暗号收到」「打开首页全是这玩意的商单」（时间轴弹幕 00:00–01:00 多条核验一致）；同期 VR 陀螺、InfoQ 发布日稿件经本次核查正文与规格数据全部对得上，36 氪链接存活但正文被火山引擎 WAF 拦截（原稿已声明不作为事实依据）；凤凰网、网易等其他稿件及掘金/V2EX/知乎外溢帖子未取得可核验 URL，按「未能逐条核实」列入待验证 6。极客湾这期的差异化价值是「开发者视角 + 可运行的 AI 开发 demo」，而非硬件评测深度。
9. **对本仓库项目最直接的行动项**：把 `pico-space-pro-kit` 的 CLI 封装对齐真实 `@picoxr/pico-cli` 命令面（`setup/doctor/perf/capture/camera/accessibility/interact/project/release`），并接入 Apache-2.0 的 PICO 智能插件 Skills 体系；CyberDeck 的「凝视虹膜环 + 长按进度 + 设备卡 + 独立视频副窗」是 NetSight/GazeDrop 应直接对标并超越的交互基线；`pico-cli release` → **PICO Vibe Lab** 是一条此前文档未充分展开的官方上架/比赛通道。
10. **海外同步尚未发生**：2026-12-04 事实核查复核，极客湾官方 YouTube 频道 [`@geekerwan1024`](https://www.youtube.com/@geekerwan1024/videos)（频道 ID `UCeUJO1H3TEXu2syfAAPjYKQ`，频道简介为中文「欢迎来到极客湾的官方频道」，是以中文内容为主的官方频道，并非英文专属频道；原稿「官方英文频道」措辞已更正）的 RSS 最新 15 条停在 2026-11-26《极客湾手机影像大横评：哪家手机拍照强？》，其中没有这期 PICO 内容——若 12-02/03 已发布必为最新条目，故官方频道截至核查时确未同步；YouTube 上唯一完整版本是第三方频道 `@Geekerwaan`（oEmbed 核验频道名 Geekerwan、约 884 订阅）的 AI 英配搬运，视频 `4eVDZTVZDI4` 核验时长 592 秒、2026-12-03 上传，核查当时播放量仍为 **9**（与调研记录一致）。

## 详细发现

### 1. 作品与传播数据（官方平台 API 取证）

- B 站视频元数据（`x/web-interface/view`，2026-12-04 读取）：aid `117717151514909`，cid `44111496322`，单 P，时长 592 秒，标签 `PICOSpacePro / VR / PICO`；简介为「今天我们拿到了PICO新推出的空间计算头显——PICO Space Pro。这么多年Vision Pro终于有了个称职的对手！但PICO并不满足于只做到VP的水平，Space Pro不仅轻得多，也要『AI』得多……」。
- 调研时点互动量：播放 **397,870**、点赞 **16,921**、评论 **3,429**（API `all_count` 3431）、弹幕 **1,456**（可下载时间轴弹幕 1200 条）、收藏 **2,915**、投币 **2,136**、分享 **3,221**。来源：<https://api.bilibili.com/x/web-interface/view?bvid=BV1KJkvzvEfP>、弹幕 <https://comment.bilibili.com/44111496322.xml>。
- B 站播放器字幕接口（`x/player/v2`）返回 `subtitles: []`，即**该视频没有官方 CC 字幕**（极客湾惯例是烧录硬字幕）。本报告的中文逐字稿由 B 站原始音轨（181kbps m4a）经本地 `mlx-whisper large-v3-turbo` 转写、再用 1080p 关键帧与 YouTube 英文配音自动字幕交叉校正得到；英文完整字幕来自 YouTube 镜像的 ASR 轨道（292 段）。
- 评论区高赞（未登录接口仅返回热评前 3 与时间序若干，完整分页/置顶评论待登录核验）：最高赞 `-anson-`（232 赞）「除了看片不知道有啥用」；`命若琴弦Alyosha`（188 赞）的玩梗评论；时间序评论有「能不能支持 solidworks」「13999，告辞了」「臭打游戏的还是等等 steam 的新头显了」。来源：<https://api.bilibili.com/x/v2/reply/main?type=1&oid=117717151514909&mode=3>。
- 弹幕时间轴是还原「观众在哪个画面被击中」的一手证据：07:35「哦，牛逼，看门狗来了」、07:41「赛博朋克2077」、07:44/07:51 两次「歧路司光学义眼」、07:39「监控画面都调出来了」、07:51「要是接入米家，不就能实现看向哪个智能家居就能直接隔空控制了」、07:32「请注意这是极客湾的开发能力」、07:40「前面的，这是AI的开发能力，所有人都可以有」、08:09–08:11「都说是 mcp 了，dsh 和 pi 都能接」「得，DSH接口还得自己魔改」（DSH 即官方支持列表里的 **DeepSeek Harness**，别名 `dsh`，见 <https://github.com/Pico-Developer/PICO-Intelligent-Plugins>）。

### 2. 全片结构与测试内容整理（按时间轴）

| 时间 | 段落 | 内容与取证 |
| --- | --- | --- |
| 00:00–01:09 | 开场定位 | 主持人云飞（片尾署名「我是极客湾的云飞」）手持真机开场；认为 Space Pro 是 PICO 第一次做空间计算头显，形态与系统都「比外观更像 Vision Pro」；强调字节强项在内容消费、AI、软件能力。 |
| 01:09–02:35 | 分体形态与双芯 | 计算单元全部外置到「底下盒子」，头显仅负责显示；**头显 264g，不到 Vision Pro 600+g 的一半**，单头带也能支撑；计算盒内 **54Wh 电池**（画面电池标签）；双芯片架构：SoC 为「高通骁龙®至尊空间计算处理器」（口播芯片定位有歧义，见结论 7），搭配自研 **PICO Luna Processor**，负责 12 路摄像头 + dToF 数据处理、空间感知（SLAM/定位）与视频透视成像，为 SoC GPU 减负；连接用 **10 根高带宽光纤，线材延迟 < 10 微秒**。片中官方风格动画给出对比图：**VST 透视延迟 PICO Space Pro 10ms / Apple Vision Pro 12ms**（1080p 帧 `hd/vst40.jpg` 取证）。 |
| 02:54–03:38 | 光学与显示 | 双 **1.35 英寸 Micro-OLED，单眼 3840×3552，90Hz**，两片式 Pancake；称 PPD 清晰度高于 Vision Pro；具备眼动追踪、面部追踪，支持「看哪点哪」与社交 App 表情实时传达；**眼动追踪自动对焦（ETAF）**，「看哪哪清晰」，隔头显看手机屏幕文字也清楚（未给 1ms/<40ms 数字，该数字来自同期媒体稿）。 |
| 03:38–04:30 | 系统与娱乐 | 眼看手捏、3D 空间 UI/UX 已接近 VP；沉浸式观影、移动办公、原生 VR 游戏生态齐全；可本地跑安卓游戏（英文配音明确举例 **Genshin Impact/原神**，中文 ASR 此处失真），用手柄操作；串流 PC 上 SteamVR 「没有任何问题」。 |
| 04:30–05:47 | AI 能力 | ① 系统级**豆包**多模态助手可长驻待命，语音唤醒后根据「眼前看到的东西和屏幕里显示的东西」回应，演示中让它识别画面中的人物（旁白出现「这是极客湾的云飞」），响应快；举例做饭/烘焙建议、博物馆展品讲解。② **AI 短剧生态**：大量针对 VR 适配的 AI 短剧，主持人称「稍不留神又浪费了一个小时」。③ **PICO Story** 应用鼓励用 **Seedance Space** 生成 180° 3D 沉浸视频并观看他人作品，称 Seedance「简直天降神兵」。 |
| 05:47–06:24 | 开发工具总览 | 除安卓各种应用框架外支持业界标准 **OpenXR**，开发者可直接获得「内向外深度检测、安全区、彩透画面」，不用 PICO 自有 SDK 也能完成很多开发；画面幻灯片列出「Android 应用框架：深度检测/安全区/彩透画面」与 OpenXR logo，以及 **PICO Spatial SDK / PICO OpenXR SDK** 标识。 |
| 06:24–06:47 | MR 版 Minecraft（QuestCraft 移植） | 「直接用 OpenXR 移植了一款 MR 版 Minecraft，移植起点是开源的 **QuestCraft**，借助通用 OpenXR 扩展实现基于深度信息的环境遮挡与天空彩透」，在 Space Pro 上跑起来、「玩起来也很流畅」。画面标题卡（1080p 取证）为绿色方块 Q 形 logo + **`QUESTCRAFT`** + 副标题 **`POJLIB X VIVECRAFT`**，紫色 `OpenXR` 箭头指向带 `MR` 角标的 Minecraft 草方块与 `MINECRAFT` 字样；实机画面中像素猪/方块草地与极客湾真实办公室透视融合，虚拟方块被真实桌椅遮挡关系成立。 |
| 06:47–07:14 | PICO Developer Center | PDC 内置图形化 SDK 下载与性能监测；Unreal、Unity、原生 OpenXR、WebXR 都有可用 SDK/参考代码；旁白称「光这一点就比 Vision Pro 强太多，Vision Pro 到现在都没法在 WebXR 里跑沉浸式 AR」。画面录屏为官网资源页 `developer-cn.picoxr.com/resources/?platform=web`（Native/Unity/Unreal/Web 四个平台页，列 PICO OpenXR SDK、PICO Unity/Unreal Integration SDK、PICO Spatial SDK、PICO Spatial Plugin、Web App Runtime、WebSpatial SDK、WebXR API、PICO Emulator）与 PDC 1.5.1 的 SDK 勾选界面。 |
| 07:14–07:57 | **CyberDeck 演示（全片高潮）** | 详见第 3 节。 |
| 07:57–08:25 | **PICO CLI / AI Coding Host** | 旁白称 PICO 开发有「AI 时代的杀手锏」**PICO CLI**：「可以对接几乎所有主流 Harness/IDE 工具的 AI Coding Host，通过 MCP 与 Agent 连接」，让 Agent 方便地查文档、调试 UI、自动点击、性能诊断、自定义测试相机路径，「在业界都算非常先进的 AI 基础设施」。画面为官方幻灯片 + Antigravity 实操（详见第 4 节）。 |
| 08:25–09:03 | 空间 UI 开发路线 / WebSpatial | 传统 Unity 方案笨重、在 3D 场景搭 UI 对 LLM 不友好；PICO 除 **Spatial Compose + Kotlin 原生**外推出 **WebSpatial** 框架，「让 AI 直接写 ReactDOM 就可以创造出有空间感的 UI」，配合系统自带运行时，空间网页 App 可以原生应用形态运行，降低门槛且不损失体验。画面幻灯片《空间UI开发路线｜编程语言》三行：**Unity / C#；Spatial Compose / Kotlin；WebSpatial + React / JavaScript、TypeScript**，第三行被极客湾自己加了「开发难度低 👍」贴纸。 |
| 09:03–09:52 | 价格与收尾 | 256GB 首发定价 **15,999 元**；**12 月 2 日–12 月 6 日每天前 1000 台 13,499 元**；明确「显然不是面向普通休闲 VR 玩家」，潜力要靠用户自己探索，PICO 在 AI 开发上投入很大；想象工业领域快速定制软件的价值；求点赞收藏转发；「我是极客湾的云飞，我们下次再见」。结尾产品全家福画面含 Space Pro 主机、头显、绑带、手柄与配件。 |

### 3. 核心问题：片尾「看向电子设备就调出画面与菜单」的演示到底是什么、怎么实现、是否开源

#### 3.1 它是什么

- 它是极客湾团队自研的 MR 应用 **CyberDeck**（旁白原文：「我们也用 Pico 的 Spatial SDK，用 C++ 开发了一款叫 Cyber Deck 的混合现实软件」）。定位是把《赛博朋克 2077》的黑客破解界面与《看门狗》的城市监控/设备接管体验搬进真实办公室：佩戴头显、结合系统眼动追踪，在彩透画面中看向办公室里的电脑或监控摄像头，目标上出现青色圆形虹膜瞄准环与凝视进度，凝视后弹出快捷菜单，可「在混合现实中串流 PC、远程控制、查看电脑信息，或者连接到这些监控摄像头」。
- 1080p 画面逐帧取证到的具体演出元素：
  - 凝视目标之一是办公室墙上大屏电视前的**圆形黑色设备/圆盘区域**，锁定后浮出切角青色 HUD 卡：卡片左上为设备名 **`YUNFEIPC`**（云飞的办公 PC 主机名，公开视频中可见），右上有青色状态标签；左侧是环形凝视进度（环内有计时/确认符号），下方是两行青色状态/提示文字（分辨率有限，疑似实时系统信息与操作提示，**具体文字待 4K 原片或团队说明核验**）。
  - 凝视办公室 Windows PC 后，空中拆出独立的 **Windows 桌面实时窗口**（Windows 11 蓝色 Bloom 壁纸与桌面图标清晰可辨），即 PC 屏幕串流/镜像。
  - 凝视监控摄像头后，浮出 **CCTV 俯视实时画面窗口**（黑白/低饱和的办公室顶视角），主持人旁白「我现在就在这个头显里，看着摄像头里的我走来走去」；画面中确实能看到一个穿浅色衣服的人在工位间走动。
  - 窗口下方有青色进度条/连线，整体为暗色 + 青色（cyan）+ 切角面板的 Kiroshi/ctOS 美学；弹幕称之为「歧路司光学义眼」「看门狗」「贾维斯」。
  - 实拍 B-roll 中，云飞戴头显坐在堆满线缆与 HKC 显示器的工位前，显示器上同时是 CyberDeck 运行画面与代码/Agent 界面。
- 注意时间线：这段演示位于 **07:14–07:57**，而不是视频最后 10 秒；08:00 之后是开发工具链段落，09:03 后是价格与结尾。任务描述中「视频末尾的演示」对应全片后 1/3 的高潮段。

#### 3.2 如何实现（视频内屏幕证据 + 官方工具链交叉验证）

视频 07:58–08:25 的 Antigravity 屏幕录像把工程结构直接暴露了出来（1080p 关键帧存于调研临时目录，本报告只记录结论）：

- **IDE / Agent**：窗口标题为 `Antigravity Workspace`，工作区名 **`PicoCode`**，当前会话标题 **`PicoCode / Pico MR Cyberpunk Software Planning`**（4 分钟前）；左侧项目列表还可见 `Pico Space Pro WebXR A…（12h）`、`Apple Vision Pro WebXR …（13h/17h）`、`GeekerwanSoftware…`、`Intranet App Store UI Re…`、`geekerTeleprompter`、`Teleprompter Bug Fixes`、`AgentVR`、`VR Agent Harness Feasibili…（7d）` 等极客湾内部项目。底部模型选择器为 **`Orchestrator Gemini 4 Neon High`** 与 Turbo 开关（Antigravity 的 Agent 编排界面）。
- **工程坐标**：编辑器标签与面包屑显示工程为 **`CyberDeckMR > pico-mr-app > app > src > main > java > com > cyberdeck > mr > media > LowLatencyCamDecoder.kt`**；打开的标签还有 `Swarm`、`Review`、`simulate_rtmp_camera.ps1`、`web_ui.py`、`SpatialWindowManager.kt`、`LowLatencyCamDecoder.kt`。
- **可见源码能力**：`LowLatencyCamDecoder.kt`（约 250 行）是 Kotlin + Android `MediaCodec` 的低延迟视频解码管线：处理 `BUFFER_FLAG_CODEC_CONFIG / BUFFER_FLAG_KEY_FRAME`、`dequeueInputBuffer/queueInputBuffer`、`dequeueOutputBuffer/releaseOutputBuffer`、`INFO_OUTPUT_FORMAT_CHANGED` 后读取 `KEY_WIDTH/KEY_HEIGHT`、异常时 `Log.w(TAG, "Decode error, recovering: ${e.message}")` + `releaseCodec()` + `getFirstKeyFrame=false` + `requestIdr()` 恢复；并用 `framesInWindow * 1000f / (now - lastStatsMs)` 计算 FPS，回调 `setStats(fps, "LIVE $w x $h FPS", framePts)`；文件尾部有 `private fun configureCodec(width: String)`。这正是 CCTV/RTMP 类低延迟摄像头画面进空间窗口的解码侧实现；`simulate_rtmp_camera.ps1` 用于在没有真实摄像头时模拟 RTMP 源，`web_ui.py`  likely 是设备/流管理的本地 Web 面板。
- **Agent 分析的类**：会话记录显示 Agent 依次 `Analyzed LowLatencyCamDecoder.kt#L1-250`、`CyberDeckController.kt#L400-505`、`QuickhackMenuPanel.kt#L1-180`、`VideoStreamWindow.kt#L1-200`；用户指令气泡为「借助 pico-cli，帮我优化一下这个 MR 应用的性能，如果有缺失依赖就安装好」。
- **PICO CLI 实操命令**：Agent 运行了 `pico-cli perf target inspect --help`，帮助文本显示用法 `$ pico-cli perf target inspect [options]`，选项含 `--port <port>`（Daemon port，默认 `9600`）、`--config <path>`（Target selection JSON）、`--sdk-platform <sdk-platform>`（`android|mr|web`）、`--device <serial>`、`--package <packageName>`、`--sdk-path <path>`（Path to adb executable）、`--output-dir <path>`（默认 `artifacts/pico-target-<时间戳>`）。同屏性能面板标题含「GPU 温度高度」与读数 **62.7°C / 53.2°C / 降温 1.5°C**，并注明「两次性能均为 Debug 包（`Debuggable: true`）在空载启动后的 12 秒测得；`pico-cli perf live run` 对 SPF … 每秒采样……会标记为 `diagnosis: FAIL`」；优化清单第二条为「移除 75Hz 全屏 `KiroshiTargetState` 广播与 `Compos…` 关闭组」（即凝视目标状态广播的性能优化）。
- **官方幻灯片中的安装与生态**：08:01 前后官方风格幻灯片标题 **「PICO CLI｜仅需一行指令｜用任意 Agent 开发空间应用」**，页签「AI Agent 安装」，安装条文字 `Install PICO CLI: https://lf3-static.bytednsd…`（后半被终端弹窗遮挡，完整路径未取到；该域名为字节静态资源域 `lf3-static.bytednsdoc.com` 同族）；终端弹窗显示 ASCII PICO logo、版本徽章 **`pico-cli 0.7.0`**、`Prepare your PICO development environment`、`Install the PICO general plugin for your AI age[nt]`；底部一排 Agent logo 为 **Claude Code、OpenAI Codex、Cursor、Trae、GitHub Copilot**；页脚「安装完成后请重启你的 Agent｜使用指南」「选择你的开发平台，下载 SDK」。随后的 MCP 示意图为「PICO 头显 → MCP → 两列 Agent CLI 图标网格」，1080p 帧可辨认的图标标签包括 Claude Code、Gemini CLI、Cline 类工具、**Antigravity CLI**（彩色 A 标）、Cursor、Qwen CLI 类六边形标、GitHub Copilot、**CodeBuddy Code**、**Trae CLI**（绿色终端标）、**OpenCode**；头显两个「镜片」里甚至印着示例 Agent 指令：`Use the pico-cli MCP tools. Inspect the current UI. Find the Start button. Click it once. … wait up to 3s for the …`，以及 `… mcp add pico …`、`… url Serv…PICO_MCP…`、`codex mcp list` 等配置片段。
- **平台侧公开事实交叉验证**：npm registry 中 [`@picoxr/pico-cli`](https://www.npmjs.com/package/@picoxr/pico-cli) 描述为「AI toolchain and multi-agent orchestration framework for spatial computing」，bin 为 `pico-cli`，要求 Node ≥20；版本时间线：0.5.0（2026-09-10，对应官方博客《PICO CLI 0.5.0 正式发布》）、0.7.0（2026-11-11，即视频中版本）、**1.0.0（2026-12-02 09:17 UTC，Space Pro 发布当天）**；包元数据无 `repository/license/author` 字段。官方文档安装路径为 `npm install -g @picoxr/pico-cli` → `pico-cli --version` → `pico-cli setup`（TUI 选择开发平台与 Agent），setup 为所选 Agent 安装插件（Skills + 开发知识库），SDK 随项目模板按需拉取，模拟器/Editor 按需下载，无需 Android Studio 与手动环境变量（<https://developer-cn.picoxr.com/blog/pico-cli-is-now-live/>、<https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/>）。
- **开源的插件层**：[`Pico-Developer/PICO-Intelligent-Plugins`](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)（Apache-2.0，2026-06-09 创建、2026-12-02 更新）是 PICO CLI 的插件市场容器，含 `pico-general-agentic-tools`（用户级入口，拥有 `pico-dev-knowledge`、`pico-spatial-editor`、`unity-mcp` 三个 MCP server）、`pico-spatial-agentic-tools`（Spatial SDK 项目指引与 Skills）、`pico-unity-agentic-tools`；README 列出与视频网格一致的 13 个主机及 CLI 映射：Claude Code(`claude`)、Cursor、Codex(`codex`)、GitHub Copilot、Trae CLI(`traecli`)、OpenCode V2、CodeBuddy Code、Qwen Code(`qwen`)、Qoder CLI、**Antigravity CLI(`agy`)**、Grok CLI、**DeepSeek Harness(`dsh`)**、Kimi Code；并给出 `pico-cli setup --agent-tool claude-code --region cn --yes` 与 `pico-cli project configure --platform spatial` 等非交互命令。
- **MC 移植底座**：标题卡的 QuestCraft 是真实开源项目 [`QuestCraftPlusPlus/QuestCraft`](https://github.com/QuestCraftPlusPlus/QuestCraft)（GitHub API 核验 947 stars、2022-01-21 创建，与原稿一致；仓库 `updated_at` 为 2026-12-03，但最近一次代码提交/push 停在 2025-08-08「Small updates to clean up the readme」，即发布日前后并无代码活跃更新，原稿「2026-12-03 仍有更新」应理解为仓库元数据变动），自我描述为「A port of Minecraft: Java Edition to the Meta Quest Platform. With the power of Pojlib」，README 明确「utilizing Vivecraft and Pojlib」「Quest 2 and 3 Native!」「**Pico Neo 3, 4, 4u Support along with other headsets!**」。极客湾的增量是在 Space Pro（PICO OS 6 / 新 Spatial 运行时）上用通用 OpenXR 扩展做深度遮挡与天空彩透，并把它作为「OpenXR 开放标准也能干活」的例证。

#### 3.3 是否开源

- **CyberDeck / PicoCode / CyberDeckMR 本身：未找到任何公开仓库或下载**。2026-12-04 通过 `gh search repos/code` 检索 `CyberDeckMR`、`QuickhackMenuPanel`、`CyberDeckController`、`KiroshiTargetState`、`com.cyberdeck.mr` 均无对应项目（`CyberdeckController` 的命中均为无关 Unity 游戏 jam 项目）；B 站视频简介与（未完整获取的）评论区未见链接；视频中 Antigravity 侧栏把它列为本地内部项目。
- **工具链与底座大多公开**：QuestCraft（开源，仓库未声明 SPDX 许可证，许可证以仓库为准）、PICO 官方 GitHub 组织 [`Pico-Developer`](https://github.com/Pico-Developer) 在 2026-12-02 发布日当天对 `PICO-Spatial-SDK-Sample-SpatialUI/SpatialML/SpatialMesh/SpatialAudio/SpatialVideo/Physics/Animation/WelcomeSpace`（当日 08:27–08:29 UTC 批量 push）、`PICO-Unity-SDK`（当日 03:22 UTC push）、[`PICO-Intelligent-Plugins`](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)（当日 09:19 UTC push）等做了批量更新；但 GitHub 创建时间显示这些仓库**并非发布日当天才首次开源**：Spatial SDK 八个样例仓库均建于 2026-08-04、[`Unity-MCP-Extensions`](https://github.com/Pico-Developer/Unity-MCP-Extensions) 建于 2026-06-25（最近 push 2026-11-04，其自述「PICO XR feature construction APIs for Unity MCP agents」核验一致）、`PICO-Unity-SDK-Skills` 建于 2026-04-21、`Unity-Spatial-Samples-ForProjectSwan` 建于 2026-03-02（Project Swan 即 B3110/Space Pro 代号）、[`libcppmcp`](https://github.com/Pico-Developer/libcppmcp) 建于 2026-10-22（12-01 push）、`PICO-Unity-SDK` 与 `PICO-Intelligent-Plugins` 均建于 2026-06。原稿「2026-12-02 当天批量上架」应更正为「发布日当天批量推送/更新」。PICO CLI 的 Agent 插件/Skills 为 Apache-2.0（GitHub API 与 README LICENSE 核验一致）。**`@picoxr/pico-cli` 命令行本体在 npm 元数据中确无 `license/repository/author` 字段；2026-12-04 下载 1.0.0 npm tarball（约 31MB）核验，包内 `LICENSE` 为「Copyright © 2026 PICO Immersive Pte. Ltd. and its affiliates. All rights reserved. … subject to the PICO SDK License Terms … AS-IS」专有条款，并附 `ThirdPartyNoticeText.txt`——故应定性为按 PICO SDK 许可分发的专有（闭源）工具，而非开源包**；tarball 内 MCP 相关文件仅见于 Spatial Editor 工作流自带的 3 个 editor-mcp 模块，面向 Agent 的 MCP server 主要在 Apache-2.0 的插件仓库中。
- 结论措辞：**CyberDeck 是极客湾为首发视频制作的内部技术演示，截至调研日没有开源或放出教程的公开证据**；它演示的「能力组合」（眼动凝视 + 设备发现 + 视频流 + 菜单 + AI 开发工具链）全部由公开/可获得的官方组件与开源底座支撑，第三方完全可以复现同类体验。

### 4. 视频涉及的 SDK / 能力清单（按片中口径 + 官方文档核验）

- **开放标准层**：Android 应用框架（可直接跑安卓 APK，如原神）；**OpenXR**（片中称可获深度检测、安全区、彩透画面；本仓库真机探针记录 `libpxrruntime.so` 暴露 170 项 OpenXR 扩展，见 `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`）；**WebXR**（旁白称 PICO 已提供可用 WebXR SDK/参考，且对比 VP 不能在 WebXR 跑沉浸式 AR）。
- **PICO 自有 SDK 层**：**PICO Spatial SDK**（Kotlin，配合 **Spatial Compose**；官方样例覆盖 SpatialUI 多窗口/导航、SpatialML 端侧推理/超分/风格迁移/人脸关键点/姿态/数字识别、SpatialMesh 环境网格与物理、SpatialAudio、SpatialVideo、Physics、Animation、WelcomeSpace）；**PICO Unity SDK / Unreal Integration SDK**（含 Live Preview Plugin、Camera Pack、Avatar SDK、SecureMR 样例、Unity MCP Extensions 与 Unity Skills）；**WebSpatial + React**（JS/TS，AI 直写 ReactDOM 生成空间 UI，系统运行时以原生形态运行空间网页 App）。
- **AI 开发基础设施 PICO CLI**（0.7.0 出镜，1.0.0 于发布日上线）：据官方命令参考与更新说明，命令面包括 `setup`（用户级，`--agent-tool`、`--region cn|row|us`）、`doctor`、`knowledge list/use`（开发知识库版本）、`project create/detect/configure/compat/icon`（Spatial 模板 `planar|volumetric|stage`；Unity 模板 `picoxr|openxr|picospatial`）、`emulator start/config/input`、`editor`（PICO Spatial Editor v6.3.8，2026-12-01 构建）、`capture screenshot/record`、`camera`（不截图即可移动/观察/追踪/重置场景相机）、`perf live run/trace stop/target inspect`（依赖 `PICO_HOME` 与 PICO Spatial Profiler）、`app-function`（294 项系统函数，与本仓库 `pico-cli app-function` 实测一致）、`scene-inspector`、`accessibility`（把应用公开给 AI 的对象/动作生成操作说明）、`interact`（查询当前界面节点、执行动作、按能力图跨界面导航）、`workflow intervention`、`tool exec` 管理四个受管 CLI：**PICO Auth**（登录）、**PICO Release**（把应用发布到 **PICO Vibe Lab**、草稿/审核/构建进度）、**PICO SGS**（文生 3D/图生 3D/图像，接入 Meshy 等，积分制）、**PICO APS**（积分账单）；另有 Agent Skills（`spatial-app-dev-workflow`、`threejs-to-spatial`、`capture-camera`、`pico-unity-buildingblocks` 的 Play-to-PICO 等）与 `spatial-quality-review`、`pico-openusd-mesh` 等质量/资产工具。来源：<https://developer-cn.picoxr.com/document/pico-cli/command-reference/>、<https://developer-cn.picoxr.com/document/pico-cli/release-notes/>。
- **系统/设备能力（片中演示或复述）**：眼动追踪与注视点交互、面部追踪与表情、ETAF 眼动自动对焦、彩色 VST 透视（10ms 级）、12 相机 + dToF 感知、空间网格/深度（OpenXR 扩展）、安全区、多窗口空间 UI、豆包多模态（Seed Realtime 全双工音视频，可操作 300+ 系统功能——此数字来自 InfoQ/VR 陀螺同期稿）、Seedance Space 180° 立体视频生成（中心约 16K 等效）、PICO Story / Story Studio、串流（SteamVR/PC）与 DP 直连（片中提及串流体验，DP/Dock 细节以本仓库 `docs/WIRELESS_AND_NETWORKING.md` 为准）。

### 5. 性能数据的边界（重要：不要把媒体稿数据记到视频头上）

- **视频内可直接引用的量化数据**：头显 264g；计算盒电池 54Wh（画面标签；VR 陀螺稿作 54.70Wh 典型值）；双 1.35" Micro-OLED、单眼 3840×3552、90Hz；10 根光纤、链路延迟 <10μs、聚合 100Gbps（旁白+画面）；VST 延迟 10ms（PICO 图对比 AVP 12ms）；12 路摄像头 + dToF；CyberDeck 开发屏 Debug 包空载 12 秒采样的 GPU 温度 62.7°C / 53.2°C（非标准化测试）；MC MR「流畅」（主观）。
- **视频未提供、但同期官方/媒体稿给出的规格**（交叉来源，非视频实测）：3nm 骁龙®至尊空间计算处理器、第三代 8 核 Oryon（4.6/3.62GHz）、Adreno 840、16GB LPDDR5X、真机平台 `SM8850P`（本仓库探针）；中心 PPD 45.82（VR 陀螺）/ 官方「>45」；面板峰值亮度有 8000nit（VR 陀螺）与 9000nit（本仓库既有文档引官方）两种口径，入眼默认 120/最高 150nit；FOV 105°×85°；眼动注视输出 90Hz、平均误差 <0.5°；ETAF 镜头响应 ~1ms、全链路 <40ms；高通平台对比骁龙 8 至尊版 CPU 单核/GPU/NPU 提升约 20%/23%/37%（厂商口径）；续航约 2 小时（弹幕引官方页面，视频未讲）。
- **结论**：该视频不能作为性能实测来源；任何「极客湾测出 XX 跑分/温度/续航」的说法在 2026-12-04 都没有公开视频依据。极客湾以芯片实测见长（其频道有大量手机芯片能效视频），这期是商单首发体验，后续是否出 SM8850P 深度实测需持续跟踪其 B 站空间与 YouTube 官方频道。

### 6. 社区反响与传播路径（用户经验层）

- B 站站内：发布约 4 小时（截至调研）近 40 万播放、1.7 万赞、3400+ 评论、1200+ 时间轴弹幕；弹幕情绪曲线在 07:29–08:00 CyberDeck 段达到峰值，09:08 价格段出现第二波「告辞/打扰了」刷屏。
- 弹幕中的典型解读（一手用户语言）：把演示对标《Hololens 都没实现》（06:31）、《钢铁侠/贾维斯》（07:40）、《歧路司光学义眼》（07:44/07:51）、《看门狗》（07:35/07:46）；同时有理性声音「这是 AI 的开发能力，所有人都可以有」（07:40）、「给你 AI 你也不会写」（07:44）、「6D 信息在狂飘，底层还是差一点」（07:43）、「很难吗」（07:49）。
- 既有仓库文档记录的外溢：掘金 / InfoQ / V2EX / 知乎 / 微博在发布日前后出现讨论（本报告检索时 WebSearch 预算耗尽且掘金搜索 API 未返回该视频专属帖，**未能逐条核验外溢帖子 URL，列入待验证**）；同期媒体稿（InfoQ 2026-12-02 陈姚戈、VR 陀螺约 2026-12-03 Wickey、36 氪《15999的新PICO，装得下字节的新"世界"吗？》等）覆盖发布会与开发者栈，但**均未把 CyberDeck 作为独立案例报道**——说明该演示的传播主要发生在视频弹幕/评论与中文开发者社群的二次解读中，尚无权威图文复盘。
- 海外：HN Algolia API 检索 `PICO Space Pro`，精确短语 `"PICO Space Pro"` 命中数为 **0**（不加引号的模糊查询返回 153 条但均为 PICO-8/Raspberry Pi Pico 等无关结果），无相关新帖；Reddit JSON 在本次核查网络环境下仍返回反爬 HTML 页，**未能核验 `r/PicoXR` 讨论**（列入待验证）；YouTube 官方频道（`@geekerwan1024`，中文主频道）RSS 最新 15 条止于 2026-11-26、未同步这期，第三方英配搬运播放量核查时仍为 9。**海外社区对该视频/CyberDeck 的讨论基本尚未发生**，这对本仓库的英文内容与开源项目是时间窗口。

## 来源表

| # | 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- | --- |
| S1 | B 站视频《PICO Space Pro上手体验：VR头显的终极答案？》 | https://www.bilibili.com/video/BV1KJkvzvEfP | 2026-12-02 | 主研究对象；时长 592 秒=9:52（API 复核，原稿 9:51 已更正）；无官方字幕（player/v2 `subtitles:[]` 复核）；调研时 397,870 播放/16,921 赞/3,429 评论（2026-12-04 复核已增至 402,357/17,016/3,439，快照值保留） |
| S2 | B 站 view API（视频元数据/统计） | https://api.bilibili.com/x/web-interface/view?bvid=BV1KJkvzvEfP | 2026-12-04 读取 | aid/cid/标签/实时统计/简介 |
| S3 | B 站弹幕 XML（cid 44111496322） | https://comment.bilibili.com/44111496322.xml | 2026-12-02 起 | 解压得 1200 条时间轴弹幕，还原高潮段观众反应 |
| S4 | B 站评论 main API | https://api.bilibili.com/x/v2/reply/main?type=1&oid=117717151514909&mode=3&ps=30 | 2026-12-04 读取 | 高赞评论与 all_count=3431；未登录仅返回少量 |
| S5 | YouTube 镜像（@Geekerwaan，英配+中文原音） | https://www.youtube.com/watch?v=4eVDZTVZDI4 | 2026-12-03 上传（watch 页 `publishDate=2026-12-03T08:42:10-08:00`） | oEmbed 核验标题/作者频道 `@Geekerwaan`；`lengthSeconds=592` 同剪；英文 ASR 字幕 292 段用于交叉校正旁白（本次 timedtext 签名接口返回空，未重新取到字幕）；2026-12-04 复核 `viewCount=9`，与调研记录一致 |
| S6 | 极客湾官方 YouTube 频道视频列表/RSS（`@geekerwan1024`，频道 ID `UCeUJO1H3TEXu2syfAAPjYKQ`） | https://www.youtube.com/@geekerwan1024/videos | 2026-12-04 复核 | 该频道为中文内容为主的官方频道（非英文专属，原稿措辞已更正）；RSS 最新 15 条止于 2026-11-26，未见 PICO Space Pro 这期，官方频道未同步 |
| S7 | PICO CLI 官方文档《安装并初始化 PICO CLI》 | https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/ | 2026-12 访问 | `npm install -g @picoxr/pico-cli`、`pico-cli setup`；13 个 Agent 主机与链接；Windows Path 提示 |
| S8 | PICO CLI 命令参考 | https://developer-cn.picoxr.com/document/pico-cli/command-reference/ | 2026-12 访问 | perf trace/setup/PICO_HOME 等命令细节 |
| S9 | PICO CLI 更新说明（release notes） | https://developer-cn.picoxr.com/document/pico-cli/release-notes/ | 2026-12 访问 | knowledge/app-function/scene-inspector/emulator/project/accessibility/interact/camera/capture、四个受管 CLI、Vibe Lab 发布、Skills |
| S10 | 官方博客《PICO CLI 0.5.0 正式发布：用一句话，开发你的第一个空间应用》 | https://developer-cn.picoxr.com/blog/pico-cli-is-now-live/ | 2026-09（npm 0.5.0 时间 2026-09-10） | Agent 安装命令与手动 npm 安装；setup 只装插件/Skills/知识库；SDK 随模板；按需下载模拟器/Editor |
| S11 | npm registry：`@picoxr/pico-cli`（npmjs.com 网页对 curl 返回 403，改用 registry API 与 tarball 核验） | https://www.npmjs.com/package/@picoxr/pico-cli | 1.0.0 发布于 2026-12-02 09:17:53 UTC | 版本时间线核验一致（0.5.0=2026-09-10、0.7.0=2026-11-11）；bin `pico-cli`、Node≥20、描述逐字一致；元数据无 license/repository/author；1.0.0 tarball 内 LICENSE 为 PICO SDK License 专有条款 |
| S12 | GitHub：Pico-Developer/PICO-Intelligent-Plugins | https://github.com/Pico-Developer/PICO-Intelligent-Plugins | 2026-06-09 创建/2026-12-02 09:19 UTC push | GitHub API 核验许可证 Apache-2.0；README 13 主机及 CLI 映射逐条一致（claude/codex/cursor/copilot/traecli/opencode2/codebuddy/qwen/qoder/agy/grok/dsh/kimi）；含 AI Agent 安装指南与 MCP servers |
| S13 | GitHub：QuestCraftPlusPlus/QuestCraft | https://github.com/QuestCraftPlusPlus/QuestCraft | 2022-01-21 创建；元数据 2026-12-03 变动；最近代码提交 2025-08-08 | 视频 MC 移植起点；README 原文 Pojlib × Vivecraft、Quest 2/3 Native、Pico Neo3/4/4u Support；947 stars 核验一致；仓库无 SPDX 许可证字段 |
| S14 | GitHub 组织：Pico-Developer | https://github.com/Pico-Developer | 2026-12-02 批量更新 | Spatial SDK 全套样例、PICO-Unity-SDK、Unity-MCP-Extensions、libcppmcp、ProjectSwan 样例 |
| S15 | GitHub 代码搜索 `QuickhackMenuPanel`（及 CyberDeckController/KiroshiTargetState/CyberDeckMR） | https://github.com/search?q=QuickhackMenuPanel&type=code | 2026-12-04 检索 | 无 CyberDeck 对应公开代码，佐证未开源 |
| S16 | InfoQ《PICO Space Pro 让我相信，MR 设备终于等到了一个好时代》（陈姚戈） | https://www.infoq.cn/article/lNHez5vSzc08P5Nu9NwL | 2026-12-02 | 发布会一手体验；PICO OS 6/Spatial Engine、Linux 子系统、Agent Runtime、PICO CLI、兼容 Agent 列表、Seed Realtime/Seedance Space、行业案例；未提极客湾/CyberDeck |
| S17 | VR 陀螺《炸场！PICO Space Pro 登场，13499 元起……深度评测》（Wickey） | https://www.vrtuoluo.cn/546605.html | 约 2026-12-03 | 完整规格交叉核对（Oryon 三代 8 核/Adreno 840/16GB/45.82 PPD/8000nit 峰值/54.70Wh/100Gbps）；PICO CLI 0.7.0 + Linux 子系统；无独立跑分 |
| S18 | Hacker News Algolia API 检索 `PICO Space Pro` | https://hn.algolia.com/api/v1/search?query=PICO%20Space%20Pro&tags=story | 2026-12-04 复核 | 精确短语 `"PICO Space Pro"` 命中 0；模糊查询 153 条均为 PICO-8/RPi Pico 等无关结果，无相关新讨论帖 |
| S19 | PyPI `pico-cli`（同名无关 Python agent 包） | https://pypi.org/project/pico-cli/ | 0.1.2 | 名称碰撞提醒：`pip install pico-cli` 不是 PICO 官方 CLI |
| S20 | 36 氪《15999的新PICO，装得下字节的新"世界"吗？》 | https://36kr.com/p/4096144036059013 | 2026-12；2026-12-04 复核 | URL 存活（HTTP 200）但返回「火山引擎 正在进行安全检测」反爬页，两次核查均未取得正文；标题与存在性来自检索结果，正文不作为事实依据 |

> 视频取证方法补充：除字幕/API 外，还下载了 B 站官方 storyboard 雪碧图（120 帧、480×270 瓦片，<https://api.bilibili.com/x/player/videoshot?bvid=BV1KJkvzvEfP&cid=44111496322>）并对 06:15–09:10 与 01:40–02:25 两个关键区段下载 1080p 片段逐帧提取（仅用于读屏取证，未传播视频本体）。

## 可落地的点子（按价值排序，写清做法与所需能力）

1. **【最高优先】把 CyberDeck 交互语法做成 NetSight 的「凝视渐进披露」标准组件并对齐官方 PICO CLI 工作流**
   - 做法：复刻并超越视频中的三段式——① 平时仅保留暗色角标点；② 凝视目标设备弹出青色虹膜环 + `HOLD GAZE` 进度环（建议 1.5–2s，配触觉/音效）；③ 触发后在设备侧方拆出独立 `Subwindow`（实时视频/桌面流/控制卡），破坏性操作（断电、门锁）再加长按确认。设备卡显示主机名/在线状态/实时指标（对标 `YUNFEIPC` 卡）。NetSight 已有真实 mDNS/SSDP/ONVIF/协议适配器，把视频里「只串流 PC + 一个摄像头」的演示升级为真实控制闭环。
   - 所需能力：Kotlin + PICO Spatial SDK/Spatial Compose（或 WebSpatial+React）；MediaCodec/RTSP/WebRTC 低延迟解码（参考 `LowLatencyCamDecoder` 的 IDR 恢复与 FPS 统计模式）；眼动/凝视 API 与世界锚点；`pico-cli setup --agent-tool claude-code --region cn` + `pico-cli project configure --platform spatial`，让 Claude Code 通过 PICO MCP 的 `accessibility/interact/perf` 工具参与开发与自检。
   - 价值：直接承接视频带来的用户想象与弹幕需求（「接入米家就能控制」），且与本仓库 NetSight 路线完全重合，差异化是「零假数据 + 全协议」。

2. **【上架基础设施】让 `pico-space-pro-kit` CLI 成为官方 `@picoxr/pico-cli` 的中文增强封装与一键引导器**
   - 做法：新增 `spacepro pico-cli bootstrap`（检测 Node≥20 → `npm install -g @picoxr/pico-cli` → `pico-cli setup --agent-tool claude-code --region cn` → `pico-cli project configure --platform spatial`）；新增 `spacepro pico-cli doctor` 包装 `pico-cli doctor` 与 `PICO_HOME` 检查；新增 `spacepro perf inspect --package <pkg>` 封装 `pico-cli perf target inspect/live run` 并把 `artifacts/pico-target-*` 报告解析成中文门禁（帧率/温度/`diagnosis: FAIL`）；新增 `spacepro vibe-lab publish` 走 `pico-cli release` 把 APK/素材提交到 **PICO Vibe Lab** 并查询审核/构建状态。注意不要误用 PyPI 同名包 `pico-cli`（那是无关 Python agent）。
   - 所需能力：Node/npm 生态、Shell、对官方命令面的真机验证（视频为 0.7.0，npm 最新 1.0.0，需在真机跑一遍差异）；文档中给出 Claude Code 作为 `--agent-tool claude-code` 的完整配置。
   - 价值：把「申请开发者账号 → 装 SDK → Agent 开发 → 性能诊断 → 发布 Vibe Lab/商店」整条链路脚本化，是用户「各种东西上架 + 参赛」目标的公共底座。

3. **【比赛/流量】产出中文《用 Claude Code + PICO CLI 在 Space Pro 上做 CyberDeck 式 MR 应用》实战教程与开源 Skill**
   - 做法：对照 [`PICO-Intelligent-Plugins`](https://github.com/Pico-Developer/PICO-Intelligent-Plugins) 的 Skills 格式（Apache-2.0），为 Claude Code 写一套中文 `pico-spatial-cyberdeck` Skill：凝视交互组件模板、MediaCodec 低延迟窗、设备卡、`pico-cli` 诊断闭环；配一篇带时间戳引用极客湾视频的复盘文（明确区分「视频演示了什么」与「我们实现了什么」），发掘金/知乎/V2EX/B 站专栏并投 PICO 开发者社区与赛事（Best Agentic Workflow / 最佳 PICO Spatial 应用类赛道，见 `docs/CONTESTS_AND_AWARDS.md`）。
   - 所需能力：技术写作、Claude Code Skills/MCP、真机录屏（用 `pico-cli capture screenshot/record`）、开源仓库维护。
   - 价值：视频热度窗口约 2–6 周，中文世界尚无权威技术复盘；「用 Claude Code 复刻极客湾演示」本身就是传播点与比赛叙事。

4. **【产品化】CyberDeck 式「空间设备台」独立产品（HomePanel/NetSight 合一）**
   - 做法：以「看向任何屏幕/摄像头/智能设备 → 调出其实时画面与操作菜单」为核心交互，先支持三类高价值源：① Mac/Windows 桌面（PICO Connect/自研桥）；② RTSP/ONVIF 摄像头（Go `netdeck-bridge` + Kotlin 解码）；③ Home Assistant/Matter/米家设备控制。做「凝视渐进披露 + 1.5s 危险操作门禁 + 多窗口贝塞尔连线」的 Kiroshi/ctOS 美学，但提供可关闭的「克制模式」避免视觉噪音。
   - 所需能力：同点子 1，外加家居协议适配与安全模型；可复用本仓库 NetSight MR（`netsight-mr`）已有设计。
   - 价值：视频证明该交互有大众认知基础；海外对标 Quest 端 HomePanel MR + Frigate/go2rtc 生态，可同时投中英文社区与 Hackathon。

5. **【小游戏】基于 QuestCraft 思路或官方 Spatial 样例做「办公室体素入侵」MR 小游戏**
   - 做法：两条路线——A. 研究 [QuestCraft](https://github.com/QuestCraftPlusPlus/QuestCraft)（PojLib×Vivecraft，已支持 Pico 4 系）在 Space Pro/PICO OS 6 上的适配补丁，用 OpenXR 深度扩展做真实环境遮挡与天空彩透，做一个「像素怪物入侵真实办公室」的短局游戏（弹幕对 MR 版 MC 反应最热烈，且「被骷髅射中有没有现实击退」这类梗自带传播）；B. 直接用官方 `PICO-Spatial-SDK-Sample-WelcomeSpace/Physics/SpatialMesh` + Spatial Compose 做原创体素 MR 小游戏，规避 Minecraft 版权与 QuestCraft 许可证复杂性。
   - 所需能力：OpenXR/深度 API、Kotlin 或 Unity、空间网格、游戏设计；路线 A 还需 Java/Android 移植与 Vivecraft 熟悉度。
   - 价值：空间小游戏是 PICO 商店与比赛的热门品类；视频为「MR 版 MC 流畅可玩」做了官方级背书。

6. **【质量门禁】把 `pico-cli perf` 接入所有在研项目的发布前 soak 流程**
   - 做法：为 Neon Coaster（目标 90fps 双世界 WebXR）、NetSight、HoloVoice、GazeDrop 建立 `spacepro soak`：Debug/Release 双包、空载启动 12s 基线 + 30 分钟场景 soak，解析 `pico-cli perf live run` 的 FPS/温度/`diagnosis`，对「75Hz 全屏广播」类问题（视频中 `KiroshiTargetState` 案例）建立静态检查（避免全屏高频状态广播、合并 Compositor 组）。
   - 所需能力：ADB、pico-cli perf、报告脚本；本仓库已有 `spacepro xr soak-test` 基础。
   - 价值：视频里 Agent 自动性能优化的桥段说明这正是 PICO 官方鼓励的 Agent 工作流，比赛评审与商店审核都看重稳定性。

7. **【客户端生态】为个人办公/AI 客户端类项目增加「空间 Agent MCP」入口**
   - 做法（公开层面只写通用能力）：把消息/文档/日程/会议纪要等只读能力封装成 MCP server 或 PICO CLI Skill，让 Space Pro 上的 Claude Code/Codex/Antigravity 能在空间会话中检索上下文、生成空间卡片与字幕；与 HoloVoice 的说话人锚定字幕、GazeDrop 的上下文胶囊联动。涉及真实办公或雇主数据的集成只在本机/脱敏测试环境进行；公开仓库与报告中不出现内部系统名称、雇主或任何个人信息。
   - 所需能力：MCP 开发、Kotlin/WebSpatial 客户端、本地桥接服务；遵守只读优先与写入授权规则。
   - 价值：视频弹幕已有「lark-cli 提供技术支持」「基于 lark-cli 吗」的玩梗，说明中文观众对「CLI + Agent + 办公」组合有亲切感；差异化在于真实办公数据流而非演示假数据。

## 对现有项目的启示

- **`pico-space-pro-kit`（CLI 与文档体系）**：既有文档把 `pico-cli` 当作本仓库自研/真机探针工具名使用，本次取证确认**官方确有同名 `@picoxr/pico-cli`** 且能力面远大于 `app-function`；应在 CLI 文档中明确区分「kit 自带 `spacepro` 命令」与「官方 `pico-cli`」，并新增引导/封装层（点子 2）。同时修正一处叙事强度：`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 与 `docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md` 中「极客湾现场用 Antigravity + CLI 现场 Vibe Coding 写出 CyberDeck」的表述，应改为「视频展示了极客湾团队用 Antigravity + 官方 PICO CLI（MCP）开发/优化自研 CyberDeck 工程的流程蒙太奇；工程未开源」。这不是否定 AI 开发叙事，而是避免在公开仓库中把剪辑过的开发展示误记为直播现场编程。
- **GazeDrop**：CyberDeck 的凝视环 + 进度是「注视锁定」UX 的公开标杆，GazeDrop 的 1.0s 对视 + 4 符号印记在防中间人/仪式感上更强；建议把锁定反馈的视觉参数（虹膜环、进度环、触发后卡片拆出动画）做成可对比的 A/B 基线，并评估用 `pico-cli accessibility/interact` 读取对方设备上 Agent/应用的公开 UI 节点来辅助上下文交接。
- **HoloVoice**：官方 `PICO-Spatial-SDK-Sample-SpatialML` 已含人脸关键点/姿态追踪 Kotlin 样例，`SecureMR` 样例与 `PICO-Avatar-SDK` 可支撑说话人锚定；视频证明眼动/面部追踪与 ETAF 近距清晰度是 Space Pro 的公开卖点，HoloVoice 的「胸上锚定 + One-Euro 防抖」应补充与 SpatialML 人脸/姿态管线的对照实验数据。
- **NetSight**：本次取证为 NetSight 提供了最直接的「对标对象源码级画像」——`LowLatencyCamDecoder`（MediaCodec 低延迟解码 + IDR 恢复 + FPS 回调）、`QuickhackMenuPanel`（快捷菜单）、`VideoStreamWindow`（视频副窗）、`CyberDeckController`（主控）、`SpatialWindowManager`（多窗管理）的类职责划分可作为架构参照（只参考公开画面中可见的设计，不涉及任何代码复制）；NetSight 的真实协议广度与安全门禁已超越 CyberDeck 演示，建议在 README 中用「与极客湾 CyberDeck 演示的能力对照表」强化传播，并按点子 1/4 落地组件。
- **Neon Coaster**：视频官方路线图把 WebSpatial+React 标为「开发难度低」的推荐路线，且 PICO CLI 对 Web 平台有 `--sdk-platform web` 与 WebSpatial SDK/运行时；建议 Neon Coaster 在现有 WebXR 版本外评估 WebSpatial 容器化（原生形态运行、空间窗口/合成收益），并用 `pico-cli perf` 验证 90fps 双世界目标；MR 版 MC 的深度遮挡效果说明 OpenXR 深度扩展在 Space Pro 上可用，可用于过山车场景与真实房间的融合。
- **个人办公/AI 客户端**：PICO CLI 官方支持的 13 个 Agent 主机中没有飞书/Lark 类办公生态；这既是空白也是机会——以 MCP/Skill 方式把个人办公上下文接入 Space Pro 的 Agent 工作流（点子 7），但涉及雇主/真实工作数据的部分只在本机与脱敏环境验证，公开产物只保留通用协议与脱敏示例，不出现内部系统名称。
- **空间小游戏**：QuestCraft 已证明「开源 Java 版 MC + Vivecraft + PICO 头显」路线在 PICO 设备上可行且有社区基础；本仓库的空间小游戏选题可优先做「短局、强 MR 融合、自带录像传播点」的体素/街机品类，并通过 PICO CLI 的 `project create --template stage` 与模拟器（`pico-cli emulator`，无需真机即可迭代）降低开发门槛。
- **上架与参赛**：新增两条此前文档较弱的官方通道事实——① **PICO Vibe Lab** 可由 `pico-cli release` 直接发布 AI/空间应用并跟踪审核构建（release notes 1.0.0/0.7.0 均有 `PICO Release CLI` 条目核验）；② 官方在发布日前后集中更新/补齐了全套 Spatial SDK 样例与 Unity MCP/Skills（GitHub 创建时间显示多数仓库 2026 年 3–8 月已公开，2026-12-02 为批量推送），比赛作品应基于这些官方模板以提高兼容性与评审好感。开发者账号申请、商店与赛事的完整流程仍以 `docs/DISTRIBUTION_AND_STORE.md`、`docs/CONTESTS_AND_AWARDS.md` 为准，本报告补充的是「视频里实际出现的工具链版本与命令」。

## 待验证

1. **CyberDeck 是否会开源/出教程**：截至 2026-12-04 GitHub 无任何唯一标识命中；需持续查极客湾 B 站动态（`x/polymer/web-dynamic/v1/feed/space?host_mid=25876945`，本次未登录风控未取到正文）、微博 @极客湾Geekerwan、视频置顶评论与后续视频；若团队放出 `PicoCode`/CyberDeck 仓库，应立即更新本报告与 NetSight 对标。
2. **芯片口播型号**：中文旁白「这是一个 815/8E5 的类似物」经两次 Whisper 复听仍不确定，英文 AI 配音作「8 Gen 2」但该英配来自第三方搬运频道、可能是脚本误译；需以 B 站 4K 原片硬字幕/极客湾后续芯片实测视频为准。官方规格与本仓库真机探针（SM8850P）目前是更可靠的型号来源。
3. **视频幻灯片中安装 URL 完整路径**：画面仅见 `https://lf3-static.bytednsd…`（被终端弹窗遮挡）；官方可验证安装方式是 npm `@picoxr/pico-cli` 与 GitHub 安装指南 <https://github.com/Pico-Developer/PICO-Intelligent-Plugins/blob/main/docs/pico-cli-installation-guide.md>；那条 bytednsd 链接可能是资源页给 Agent 的一键安装脚本，需在 `developer-cn.picoxr.com/resources/` 页面或真机抓包确认。
4. **`@picoxr/pico-cli` 1.0.0 与视频中 0.7.0 的差异**：release notes 已读到 1.0.0 变更（新增 Qwen Code、DeepSeek Harness、WorkBuddy（复用 CodeBuddy 配置）、Kimi Code 支持，`knowledge list/use`、`app-function`、`scene-inspector`、`emulator config/input`、`project compat/icon`、`workflow intervention`，以及 `pico-openusd-mesh`、`spatial-quality-review` 等 Skill；Unity 模板参数改为 `--template picoxr|openxr|picospatial --sdk-type unity`）。2026-12-04 已下载 1.0.0 tarball 核验：package.json 无 license/repository 字段，包内 `LICENSE` 为 PICO SDK License 专有条款（闭源分发定性成立），Agent 向 MCP server 主要由 `PICO-Intelligent-Plugins` 插件层提供，tarball 内仅见 Spatial Editor 工作流自带的 3 个 editor-mcp 文件。1.0.0 相对视频中 0.7.0 的完整命令行为差异仍建议在真机跑 `pico-cli --version` 与 `pico-cli doctor` 复核。
5. **QuestCraft 在 PICO Space Pro / PICO OS 6 上的实际兼容性**：QuestCraft README 仅声明 Pico Neo 3/4/4U；视频证明极客湾团队改造后可运行 MR 版，但未公开补丁/分支；需验证其 OpenXR 深度扩展与 Space Pro 的 170 项扩展、Android 16 的兼容性。
6. **中文社区外溢帖子的具体 URL**：本次 WebSearch 共享预算耗尽、掘金搜索 API 未返回该视频专属文章、V2EX/知乎未能直接检索；既有文档提到的掘金/InfoQ/V2EX/知乎刷屏需在下一轮用站点内 API 或浏览器复核并补来源。
7. **海外社区反应**：2026-12-04 复核 HN 精确短语 0 命中、官方 YouTube 频道 RSS 无这期（见结论 10）；Reddit JSON 直连仍返回反爬 HTML，`r/PicoXR`、`r/VisionPro` 讨论未能核验，建议用 ego-browser 或登录态复核。
8. **评论区完整内容**：未登录 B 站 reply 接口仅返回 3 条热评/3 条时间序评论（`all_count≈3431`），置顶评论（可能含团队说明或链接）与楼中楼需登录态或浏览器核验。
9. **视频中 HUD 卡片小字**（`YUNFEIPC` 卡上的状态/指标行）与 MCP 网格中个别工具标签（Gemini CLI/Cline 类）受 storyboard/1080p 码率限制未能 100% 确认；如有 4K 片源或团队素材可进一步 OCR。
