# Apple Vision Pro 商店热门/付费实用工具与「薄包装」应用模式调研：PICO Space Pro 复刻与超越候选清单

> 调研日期：2026-12-04。调研范围：Apple Vision Pro（visionOS）App Store 中热门、付费、高口碑的实用工具与轻量「薄包装」应用，覆盖空间照片/视频转换、深度与测量、桌面小组件、Mac 虚拟屏增强、白噪音/环境、屏幕录制/直播，以及相邻的沉浸式环境内容与个人影院品类。
>
> 证据分级约定：**【官方】** Apple/平台官方文档或新闻稿；**【媒体】** 媒体/评测站报道；**【开发者】** 应用官网或开发者本人陈述；**【目录/API】** 第三方目录站（avp.directory）与 Apple iTunes API 的 2026-12-04 快照统计；**【社区】** Hacker News 等公开讨论。每条关键事实以 `[n]` 对应文末来源表。
>
> 与本目录姊妹报告的分工：`avp-design-porting.md` 解决「怎么设计/UIUX 评审」，`pico-dev-account.md` 解决「账号/收款/分成/资质」，`pico-contests.md` 解决「比赛打法」，`pico-official-dev.md` 汇总官方开发资源；本报告只回答一个问题——**AVP 商店里哪些实用工具模式被验证过、赚不赚钱、PICO Space Pro 该复刻哪些、怎么超越**。
>
> **事实核查记录（2026-12-04）：** 对来源表各条 URL 逐一做了可达性检查并深度核对 30 余个来源页面（Apple Newsroom/支持/开发者文档、9to5Mac、Spatial Insider、Explore POV、Selig/MacRumors/Engadget/TechCrunch、新浪/IT之家、SpatialAppHub、Counterpoint、Reality Atlas、Listicle、HN Algolia、UploadVR、PICO Store 等）；用 iTunes API 复核约 40 个 App 的价格/卖家/评分/日期；重抓 avp.directory 七个分类页独立复算——去重卡片 **1,470**、显性价格 **358**、价格带 **134/136/67/15/6**、付费零评分 **247**、widget 簇 **34** 均与原文逐项一致。核查中更正 3 处汇总/归属误差（分类归属次数 2,063→2,172、VidHub 卖家与评分误记、Status Monitor「零评分」表述），并补核 Apple 官方 2026 获奖稿、Things 3 实时价格、AnExplorer 专业版价格；未发现死链，未发现手机号/住址/密码或用户身份/雇主信息。正文与来源表中以「2026-12-04 核查/复核」标注改动处。

---

## 结论速览

1. **市场小但单位价值高，适合精品不适合赌规模。** 截至 2026 年 2 月（发售两周年），App Store 中约有 **3,000 款原生 visionOS 应用**，两年硬件销售额约 **30 亿美元**（媒体转述 Appleinsider 统计）[14]；Counterpoint 季度追踪显示 Apple 在全球 XR 出货份额从首发季 2024Q1 的 **16%** 跌至 2024Q4 的 **1%**，2025 年各季约 4%，2025Q3 起已退出品牌榜单列（并入 Others），同期 PICO 约占 4–5%、Meta 约 58–72% [24]。AVP 存量小，但用户付费力与 Apple 编辑/奖项杠杆极强，单人/小团队作品反复拿下年度大奖。
2. **评分最高的实用工具几乎都是「成熟 iOS 工具的空间化/兼容运行」。** 对 avp.directory 七个分类页去重得到 **1,470 个** AVP 可用 App 卡片，按卡片附带的 App Store 聚合评分排序，实用类头部是 Widgetsmith（约 78.4 万评分）、Tape Measure™（约 9.0 万）、CARROT Weather（约 8.8 万）、Duet Display（约 4.9 万）、Polycam（约 4.4 万）、Sticky Widgets（约 3.0 万）[1][4][8]。**先在手机市场验证需求、再做空间原生重做**，是风险最低的路径。
3. **「薄包装」长尾极度拥挤且绝大多数没有分发。** 1,470 张卡片中仅 **358 张**标出显性价格；价格带集中在 **≤$1.99（134 个）与 $2–4.99（136 个）**，$5–9.99 有 67 个，$10–29.99 仅 15 个，≥$30 仅 6 个；**247 个付费卡片在美区 iTunes 聚合评分计数为 0**（多为 visionOS 原生新上架的时钟/计算器/电池/番茄/小组件）[1][8]。$0.99 僵尸矩阵是陷阱，不是机会。
4. **七大品类均已出现可对标标的，且需求证据扎实：**
   - 空间影像转换：**Spatial Media Toolkit**（免费+内购，开发者官网称 Vision Pro 端 4.7 分/802 评分、获 Apple 精选）[22]、**Spatialify**（$2.99，中国开发者，功能覆盖拍摄/转换/多格式导出，2026-11 仍在更新）[28]、**Spatial Converter**（$4.99）、**ScopeVR**、**Spatial 3D Media Converter**（2026-07 新入局）[8]；
   - 测量/扫描：**Tape Measure™**（免费+订阅，描述明示已上 Vision Pro，自称 1,000 万+用户）[29]、**Polycam**、**AR Plan 3D**、**Surface Ruler / HandsRuler / Level Headed（$1.99）**[1]；
   - 空间小组件：visionOS 26 起第三方可用 **WidgetKit** 做立体 Spatial Widgets 并常驻空间 [21][30]；目录中 widget 命名应用约 34 个，价格 $0.99–14.99，头部是 Widgetsmith/Sticky Widgets/Clockology [1][4]；
   - Mac 虚拟屏增强：官方 Mac Virtual Display 限**单台 Mac、单主显示器镜像**，最高 5K（16:9）/ 21:9（3,360×1,440 点）/ 32:9（5,120×1,440 点）[23]；第三方 **Immersed** 免费 1 屏、付费 **$9.99/月起最多 5 屏**[15]，另有 Screens 5、Xany VNC（$9.99）、Universal Desktop（$9.99）、Bezel 手机镜像（$5）[1][8]；
   - 白噪音/环境：移动端巨头 Endel（美区约 3.4 万评分、订阅制）、Calm/BetterSleep 等兼容运行；AVP 原生垂直供给稀薄（Nuits 仅 17 评分、Nap Noise $9.99 仅 2 评分），但有 Pure Nature（约 2,977 评分/4.84）、Naturespace（约 4,969/4.85）、Portal - Escape Into Nature（约 1.05 万/4.77）与 Apple 自带 **Mindfulness** 沉浸式环境 [8][25]；
   - 录屏/直播：系统级截图（Digital Crown+顶部按钮）与控制中心录屏只产出 **2D** 素材；开发者 App 内录制走 ReplayKit 且只能录自身内容 [9]；**Camo Studio**（Reincubate）获 **2025 Apple Vision Pro App of the Year 最终提名**[11]；截图美化/框选工具 Shareshot、Shotbot 是细分小品类 [2]；
   - 沉浸式环境/内容（相邻高价值品类）：**Explore POV** 获 **2025 年度 Vision Pro App**（单人开发者 James Hustler，$9.99/月、224 部最高 16K 影片，同一订阅已覆盖 **PICO**/Quest/Galaxy XR）[10][16][17]；**Museas** 获 **2026 年度 Vision Pro App**（个人开发者，房间变美术馆，免费+展览内购，需 visionOS 27）[12][13]。
5. **变现模式谱系清晰，且「买断精品」在 AVP 依然被官方奖励。** 单功能工具主流成交带 **$2.99–6.99 买断**；AI/内容/云服务走 **免费+订阅 $4.99–9.99/月**；专业工具可到 **$39.99（IP Scanner Ultra）、$199.99（Portal 终身）、$249.99（Sky Guide 终身 / Screens for Organizations）、$299/年（Shapr3D）**[1][18][25]。2026 年 Vision Pro 游戏提名中 Cueva de las Manos 仅 **$2.99**、Spatial Ops **$9.99**，App 类提名全部免费+IAP [13]。
6. **Apple 连续两年把 Vision Pro 最高荣誉给「空间原生 + 房间感知 + 文化/自然叙事」的小团队。** 2025 年获奖者 Explore POV（旅行沉浸影像）与 Porta Nubi（空间谜题）；2026 年获奖者 Museas（虚拟美术馆）与 Cueva de las Manos（用手影与房间互动的岩画谜题，作者 Philipp Stollenmayer 是知名独立开发者）[10][12][13]。这与 PICO Space Program 等比赛的评审偏好高度同构（见 `pico-contests.md`）。
7. **分发杠杆排序：官方奖项/编辑精选 > 目录与榜单 > 社区首发（Show HN/Reddit/YouTube）> 商店自然搜索。** Spatial Media Toolkit 作者在 2024-02/03 两次以 Show HN 形式发布，并最终拿到 Apple「The Best of Spatial Computing」精选徽章 [22][27]；Explore POV 把获奖徽章直接放在定价页转化 [16]。薄包装产品必须自带**可传播的结果物**（转换前后对比、空间照片、30 秒录屏）。
8. **「套壳大平台」有下架风险。** 第三方 YouTube 客户端 **Juno**（Apollo 开发者 Christian Selig 作品，本质是改 CSS 的 WebView）在 2024-10-01 被下架，开发者称 YouTube 投诉其修改网站、使用商标，Apple 执行移除；已安装用户在网站改版后也可能失效 [19][20]。PICO 上架与长期运营应优先自有内容、官方 API、开源协议友好的数据与自研流水线。
9. **跨平台/跨设备是赢家共性，而 PICO Space Pro 的硬件开放度反超 AVP 消费版。** Spatial Media Toolkit 不做 Quest App，而是导出 SBS/红蓝格式让用户拷到 Quest 播放 [22]；Explore POV 用浏览器覆盖 PICO/Quest [16]。PICO Space Pro 是 Android 16 + WebSpatial Chromium M138 + 全功能 USB-C Host + 官方拓展坞 DP/HDMI 输入 + 多虚拟屏（PICO Connect），侧载与 Early Access 均支持付费/IAP（见 `DISTRIBUTION_AND_STORE.md`、`pico-dev-account.md`），在 UVC 采集、有线外设、多屏混排上没有 AVP 消费版的接口封锁。
10. **对本仓库的直接行动结论：** 第一梯队做四个「AVP 已验证、PICO 供给空白、与现有项目协同」的产品——**① 空间影像转换/怀旧库（接 GazeDrop 传输入口与 NAS 播放）；② 空间测量工具箱（仓库已有 `examples/spatial-measure` 与传感器基线）；③ 由 kit 守护进程驱动的空间 Widget 墙（NetSight/GazeDrop/HoloVoice 状态上墙，差异化于时钟僵尸）；④ 多屏+采集工作台（PICO Connect 多屏 + Moonlight/ALVR + UVC/DP 混排产品化，对标 Immersed 走买断）**。第二梯队做**空间声景环境 App**与**沉浸式中国文化/自然内容播放器**（参赛+订阅），以及服务开发者的**空间录屏/商店素材工坊**（同时强化我们自己的上架流水线）。

---

## 详细发现

### 1. 市场底盘：AVP 生态规模、份额与「小而高 ARPU」结构

- **原生应用约 3,000 款（2026-02）。** 新浪科技转载 IT之家对 Appleinsider 两周年分析的报道称：App Store 中原生 Vision Pro 应用「仅有约 3000 款」，两年硬件销售额约 30 亿美元（约 208.92 亿元人民币，媒体换算）；文章同时指出新 M5 机型外观与初代一致、仍不支持多用户模式，生态陷入「存量不足→缺杀手应用→销量不足」的循环 [14]。此为**媒体统计/评论**，Apple 未公布官方原生 App 计数。
- **出货份额持续边缘化。** Counterpoint《Global XR (VR & AR) Headset Market Share》季度追踪（2026-09-09 更新）给出的品牌份额表：Apple 2024Q1 为 16%（首发季）、2024Q2 3%、2024Q3 8%、2024Q4 1%；2025Q1/Q2 均为 4%（Q2 出货小幅下滑）；2025Q3、2025Q4、2026Q1 榜单已不再单列 Apple，归入 Others。同期 Meta 份额 2026Q1 为 58%，PICO 为 5%（2025 年各季 4–5%），Sony 7%，RayNeo 6%，VITURE 升至 5%；2026Q1 VR 同比 −17%、AR 智能眼镜同比 +136% [24]。**【媒体/研究机构估算】**
- **硬件规格仍在迭代。** Apple 官方 Vision Pro 规格页（2026-12-04 访问）现行机型搭载 **M5 + R1**、16GB 统一内存、2,300 万像素 Micro-OLED（7.5μm 像素间距、92% DCI-P3、90/96/100/120Hz），相机系统含 2 颗高分辨率主摄（18mm ƒ/2.0、6.5 stereo MP）、6 颗世界追踪相机、4 颗眼动相机、1 颗 TrueDepth 与 **1 颗 LiDAR Scanner**，另有 4 颗 IMU、闪烁传感器与环境光传感器 [26]。这意味着测量/深度类应用在硬件上有传感器基础，但第三方对原始相机/深度帧的访问仍受 visionOS 权限与框架约束（本仓库 `VISIONOS_MIGRATION_AND_PITFALLS.md` 第四节已有记录）。
- **对 PICO 的含义：** AVP 证明了「空间计算工具愿意付费」的人群存在，但也证明单一高端头显存量不足以支撑大规模广告/免费模式；PICO Space Pro 面对的是字节系全球渠道 + 中国区付费榜（播放器/影院类长期居付费榜前列，见 `TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`）与比赛资源，**以买断精品 + 比赛/编辑推荐冷启动**是与 AVP  indie 成功案例一致的打法。

### 2. 商店供给结构与长尾统计（基于 avp.directory 全分类卡片的原创统计）

avp.directory 是目前最完整的 AVP 应用目录（其前身 vision.directory 曾在 HN 发布「I made a comprehensive list of Apple Vision Pro apps」[27]）。2026-12-04 抓取其 Utilities / Photo & Video / Lifestyle / Productivity / Entertainment / Graphics & Design / Education 七个分类页，解析去重后得到 **1,470 个 App 卡片**（同一 App 跨分类只计一次），卡片文本含名称、App Store 聚合评分人数与显性价格。统计结果：

| 指标 | 数值 | 说明 |
| :--- | ---: | :--- |
| 去重 App 卡片总数 | 1,470 | 七分类页面卡片合计 2,172 次分类归属（各分类唯一卡片数 593/166/261/464/360/130/198；2026-12-04 事实核查重抓复算，原稿「2,063」为解析汇总误差，已更正）[1–7] |
| 卡片标出显性价格 | 358 | 其余为免费（含免费+IAP/订阅，卡片不展示） |
| 价格 ≤ $1.99 | 134 | 典型：$0.29–1.99 的时钟/计数器/小工具 |
| 价格 $2–4.99 | 136 | 最密集的精品买断带 |
| 价格 $5–9.99 | 67 | 工具/播放器/游戏主力带 |
| 价格 $10–29.99 | 15 | 专业工具/精品游戏 |
| 价格 ≥ $30 | 6 | 含 IP Scanner Ultra $39.99、Screens for Organizations $249.99 等 [1] |
| 付费卡片中聚合评分计数为 0 | 247 | 绝大多数为 visionOS 原生新 App，无 iOS 存量评分 |
| 名称含 clock/time/timer/pomodoro/calendar/date | 133 | 最大同质化主题簇 |
| 名称含 spatial/3D/depth/convert/photo/video/player | 201 | 空间媒体簇（含大量播放器/转换器） |
| 名称含 widget | 34 | 小组件簇 |
| 名称含 remote/vnc/display/mirror/desktop/stream/capture/screen | 52 | 远程/显示/采集簇 |
| 名称含 noise/sleep/sound/meditat/calm/fire/ambient | 29 | 声景/健康簇 |
| 名称含 measure/ruler/tape/scan/lidar/level | 21 | 测量/扫描簇 |
| 名称含 note/task/todo/reminder/sticky | 69 | 笔记任务簇 |

**解读（【目录/API】+ 本报告分析）：**

1. **评分头部被兼容运行的 iOS 成熟工具占据。** 聚合评分人数前 10 的实用相关 App 为 MLB（约 95.9 万）、Paramount+（约 95.2 万）、Microsoft Authenticator（约 86.9 万）、Apple Passwords（约 82.1 万）、Widgetsmith（约 78.4 万）、Notes（约 67.7 万）、PowerPoint（约 59.6 万）、Night Sky（约 50.0 万）、Freeform（约 45.3 万）、Sky Guide（约 38.2 万）；工具类随后是 Tape Measure™ 9.0 万、CARROT Weather 8.8 万、Athan Pro 8.2 万、djay 7.8 万、AdBlock Pro 7.5 万、Clockology 5.8 万、Duet Display 4.9 万、Polycam 4.4 万 [1][8]。注意：**这些评分是 App Store 全平台（主要是 iOS）聚合值，不等于 Vision Pro 端销量/评分**；但它准确指示了「哪些工具需求被真实世界验证过」。
2. **原生长尾的典型形态是「$0.99 空间化小玩意」。** 目录中大量 App 为个人开发者上架的单功能空间件：`Big Ben Spatial $0.99`、`Spatial Menu Bar $0.99`、`Battery Vision $0.99`、`Vision Pomodoro Timer $2.99`、`Spatial Calculator $2.99`、`Widget Box - Vision Widgets $2.99`、`Vision Widgets $4.99`、`Overboard - Web Widgets $6.99`、`MIDI Widgets $14.99`、`spatial fields $24.99` 等，多数评分计数为 0 [1]。这说明 AVP 早期存在「抢注品类关键词」的淘金潮，但**没有分发能力的薄包装无法获得反馈循环**。
3. **真正跑出来的薄包装都有「AI/格式/硬件」的技术含量或「内容/情感」的稀缺供给**，而不是把一个 2D 小工具贴进空间。下文逐类拆解。

### 3. 七大品类候选清单（对标 App、模式、证据与 PICO 机会）

#### 3.1 空间照片/视频转换与空间媒体流水线 —— 证据最强、与我们最协同

这是 AVP 商店里「薄包装」商业模式最完整的品类：输入 2D 照片/视频 → 单目深度估计 → 生成左右眼/空间格式，或在 Apple 空间格式、SBS、上下格式、红蓝、wiggle 之间互转。

| App | 开发者/价格（2026-12-04 美区 API/目录） | 核心做法与证据 |
| :--- | :--- | :--- |
| **Spatial Media Toolkit** | Strange Mesa LLC；免费下载+内购；2024-02-16 上架；美区聚合 4.58/166 评分；官网称 **Vision Pro 端 4.7/802 评分**、Apple 精选「The Best of Spatial Computing」【开发者】[8][22] | 端上 AI 深度估计（照片逐帧）、深度滑块、wiggle 动图、视频裁剪、批量/相册队列、转 Spatial HEIC/MV-HEVC、SBS/红蓝互转；支持 iPhone/iPad/Mac（Apple silicon）/Vision Pro（需 visionOS 26，含 Spatial Scenes 浏览与空间视频剪辑）；**不做 Quest App，而是导出 SBS 供 Quest 播放**；官网用户评论集中在「翻出几十年老照片」的情感价值 [22]。作者 2024-02、2024-03 两次在 HN Show HN 发布（标题即「Convert 2D to Spatial Photos on Vision Pro」「with monocular depth-estimation」）[27]。 |
| **Spatialify** | 卖家「天 吴」（个人开发者）；**$2.99 买断**；2023-12-08 上架，2026-11-27 仍更新；美区 4.0/65 评分 [28] | 定位「空间媒体 utility」：iPhone 15 Pro+ 拍摄 4K HDR 空间视频/Apple Log ProRes 立体视频/12MP 空间照片；手机端平行/_anaglyph_/wiggle/Cardboard 回放；媒体参数面板；连接 AR 眼镜/大屏浏览；**把空间媒体转成通用 3D 格式分享社交平台或其他 VR 设备**，也能用其他 3D 格式创建空间内容 [28]。是「拍摄+转换+播放+导出」全链路薄工具的代表，且开发者为中文个人——证明中国独立开发者可在该品类立足。 |
| **Spatial Converter** | Byungil Park；**$4.99**；2024-03 上架 [8] | 早期纯转换付费工具（美区评分样本极少）。 |
| **ScopeVR - 2D to Spatial 3D AI** | Abhinandan Chakraborty；免费；2024-05 上架；同开发者还有 **Spatially - 3D Video Maker**（免费，38 评分/4.16）[8] | AI 2D→空间 3D；同一开发者双产品矩阵。 |
| **Spatial 3D Media Converter** | Veasna Youphon；免费；**2026-07-29 新上架**，4 评分/4.75 [8] | 说明到 2026 年下半年仍有新进入者，品类未固化。 |
| **Spatial 3D Studio / Spatial Video Studio** | SPATIAL AI LABS LTD；免费；2024–2025 持续更新 [8] | 工作室化套件路线。 |
| **360inSpatial** | JUNJI IKEDA；**$6.99**；2024-01 上架 [8] | 360 内容转空间。 |
| **CineVision 3D / Moon Player / Reality Player / PhotoDome / SKYBOX / Aurora Player** | $8.99–$24.99 不等买断播放器 [8] | 3D/SBS/空间视频播放与影院环境；SKYBOX（Source Technology，$9.99）是跨 Quest/PC/AVP 的老牌播放器；Aurora Player $24.99 为高定价环境播放器。 |
| **CosmiCut: Spatial Video Editor** | Cloverfield Technologies；免费；2025-02 上架，6 评分/5.0 [8] | 跨 iPhone/iPad/Mac/Vision Pro 的空间视频剪辑，可无头显预览 3D 效果（JustSpatial 指南推荐）[来源见检索]。 |
| **Apple Immersive Video Utility** | Apple Inc.；免费；2025-04-07 上架 [8] | Apple 官方沉浸式视频工具链存在，说明格式生态在被官方持续推动。 |

**PICO 机会与超越点：** ① PICO Space Pro 的 SM8850P/NPU 与离线 AI 能力（本仓库 `SM8850P_OFFLINE_BENCHMARKS.md`、`examples/spatialml-litert`）可做**端上深度估计**，隐私与速度叙事强；② Android 16 + 自由文件系统 + SMB/NAS + GazeDrop 接收链路，可做「手机/相机老照片 → GazeDrop 投递 → 端上转换 → 空间相册/NAS 影院」闭环，这是 AVP 沙盒内工具做不到的；③ 输出格式除 SBS/MV-HEVC 外可直接对接 PICO 播放器、WebSpatial 画廊与 3DGS；④ 中国市场「老照片/老视频立体怀旧 + 家庭记忆」情感诉求与 Spatial Media Toolkit 评论区一致，适合短视频传播与比赛文化赛道；⑤ 定价建议 **¥18–38 买断 + 批量/AI 增强 Pro 订阅（¥12–18/月或 ¥68 终身）**，避开 $0.99 僵尸带。

#### 3.2 深度、3D 扫描与空间测量 —— 硬件能力 + 专业付费意愿

| App | 价格/规模 | 模式 |
| :--- | :--- | :--- |
| **Tape Measure™**（Level Labs） | 免费+订阅（周/月/年，3 天试用）；美区 9.0 万评分/4.43；描述自称「Join 10M+ people」，明确写 **「New - Tape Measure is available on Apple Vision Pro!」**[29] | 工具矩阵：卷尺、直尺、高度、水平仪、2D/3D 平面图、3D 扫描、面积、电视尺寸、表面水平、手电筒、截图、Snap & Chain；3D 平面图需 LiDAR 设备；Pro 去广告+全工具 [29]。**这是「手机验证过的工具品牌 → Vision Pro 版 → 订阅变现」的标准范本。** |
| **Polycam 3D Scanner, LiDAR, 360** | 免费+订阅；美区 4.44 万评分/4.64 [8] | 摄影测量/LiDAR 扫描龙头，AVP 目录收录；空间扫描结果可在头显内查看。 |
| **AR Plan 3D: Home Measure App**（Grymala） | 免费；2024-04 上架 AVP [8] | AR 卷尺/面积/户型，欧洲开发者的成熟 AR 工具移植。 |
| **RoomVector / LiDAR Toolkit / Scan Export-3d Lidar Mesh Map / UGScan / Sapling 3D Scanner / KIRI Engine / Qlone** | 免费或付费 [1] | 扫描/网格导出工具群；`Magic Room: LiDAR Environment`（Infy Labs，**$14.99**）把 LiDAR 扫描的房间变成娱乐环境 [8]。 |
| **Surface Ruler / HandsRuler / Level Headed: Line Tool（$1.99）/ AR WiFi&5G（23 评分）** | 低价/免费 [1] | 原生空间测量小工具，多为个人开发者，评分极低——**说明「能测」不构成壁垒，体验与精度/工作流才是**。 |

**PICO 机会：** 仓库已有 `examples/spatial-measure` 示例与 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` 等真机基线；PICO Space Pro 具备彩透相机、ETAF 眼动跟焦与（按官方/文档）空间感知能力。可产品化一个**「Space Measure 空间工具箱」**：卷尺/直尺/角度/面积/体积/水平/挂画定位/电视与家具尺寸/2D 户型导出（PDF/DXF/图片），并利用拓展坞与 USB-C 外接？（测量本身用 VST 相机）。差异化：① 眼动瞄准 + 捏合落点 + 手柄激光三种测量方式与 60dp 大目标；② 测量结果直接锚定在真实空间并可导出给 NetSight 智能家居/装修场景；③ 面向中国装修/租房/家具电商场景（「量房」「买家具前量尺寸」）做内容传播；④ 定价 **¥12–30 买断**或免费+Pro 户型导出。专业版可对标 IP Scanner 式高定价，但需先验证 PICO 空间 API 的深度/平面精度（见待验证）。

#### 3.3 空间小组件（Spatial Widgets）与常驻时钟/信息墙 —— visionOS 26 官方新开的品类

- **官方能力【官方】：** visionOS 26（2025-06-08 预览）推出立体 Spatial Widgets，「每次戴上 Apple Vision Pro 时都会显示」，可调整边框尺寸/颜色/深度，新增时钟、天气、音乐、照片等小组件，可用全景图、空间照片、表盘装饰空间；第三方开发者通过 **WidgetKit** 开发；WWDC25 有专场「Design widgets for visionOS」（Session 255）[21][30]。Apple 支持文档有「Use widgets on Apple Vision Pro」用户指南 [31]。
- **商店供给【目录/API】：** 头部仍是手机 widget 品牌兼容/扩展：**Widgetsmith**（Cross Forward，免费+订阅，美区 78.4 万评分）、**Sticky Widgets**（1881 Digital，2.98 万）、**Handy - Live Widget Wallpaper**（FAT，2.56 万）、**Clockology**（5.79 万 + Custom Widgets 2.0K）[8]。原生 visionOS widget 则是大量 $0.99–14.99 的个人作品：MD Widgets、Widget Box（$2.99）、Vision Widgets（$4.99）、Overboard - Web Widgets（$6.99，网页 widget）、∞Browser - Spatial Web Widgets（$4.99）、Status Bar Builder: Widget Kit（$4.99）、Panels: Floating Widgets、Moon Portal: Spaces & Widgets（$4.99）、MIDI Widgets（$14.99）、TeamZone World Clock Widget、Motorsports/F1/Race Widgets（垂直粉丝向，112–176 评分）等 [1][4]。
- **模式洞察：** widget 是「低开发成本、高常驻曝光、适合付费包/主题包」的品类，但纯时钟/电池/日历已同质化；**垂直信息 widget（F1、赛车、祈祷时间、体育比分）与「网页即 widget」（Overboard/∞Browser）是两个有差异化的方向**；2026 年获奖的 Museas 本质也是「把房间变成常驻艺术墙」的 widget/环境混合体 [13]。
- **PICO 机会（我们的独特护城河）：** PICO OS 6 有 294 项系统 App Functions 与空间窗口/锚定能力（见 `APP_FUNCTIONS_CATALOG.md`），但第三方「常驻空间 widget」的具体 API 与持久锚定机制需按官方文档/真机核验（待验证）。若可行，做**「Space Deck 空间 Widget 墙」**：把本仓库自有守护进程的数据变成可上墙的大字号组件——NetSight 的 LAN 设备/智能家居状态与扫描结果、GazeDrop 的配对设备/传输进度、HoloVoice 的字幕语言/模型状态、`spacepro` 的隧道/电量/网络状态，外加世界时钟、天气、番茄、日程（可接 OpenLark 日历只读）。**「极客工作台状态墙」在 AVP 目录里没有对应物**（最接近的是 Status Monitor（目录聚合约 158 评分）、LifeHUD、Activity Monitor 等低评分/无评分小工具；2026-12-04 核查）。定价：基础时钟/天气免费引流，极客状态包 **¥12–25** 或并入 kit 开源生态免费（作为开源项目的演示与引流）。

#### 3.4 Mac/PC 虚拟屏增强与远程桌面 —— 官方留缺口，第三方订阅赚钱

- **官方边界【官方】：** Apple 支持文档（2026-12-04 访问）明确 Mac Virtual Display 要求 macOS 14+；超宽/高分辨率/音频转发需 Apple 芯片 Mac + macOS 15.2 + visionOS 2.2+；**一次只能连接一台 Mac，且只镜像该 Mac 的主显示器**（接多显示器时副屏不显示）；三档比例：标准 16:9 最高 5120×2880（5K，Intel Mac 约 3K）、宽 21:9 最高 3,360×1,440 点（6,720×2,880 像素）、超宽 32:9 最高 5,120×1,440 点（10,240×2,880 像素），曲面环绕；支持 Mac 蓝牙键盘/触控板/鼠标并可反向控制 visionOS 窗口；可开「保持连接」[23]。
- **第三方补位【媒体/目录/API】：**
  - **Immersed**：AVP 上免费 App + 电脑端 companion agent，扫码配对；免费层 1 块虚拟屏（外加物理显示器），付费 **$9.99/月起**解锁最多 **5 块**可在 3D 空间自由摆放的虚拟屏与高级环境；SpatialAppHub 2026-01 评测给 3.8/5，肯定多屏/远程办公价值，批评网络依赖、企业防火墙配置、连接掉线、**AVP 手势不能直接操作虚拟窗（主要靠物理键鼠透传）**[15]；UploadVR 报道其为 AVP 提供「virtual extra monitors」[32]。
  - **Screens 5: VNC Remote Desktop**（Edovia，免费下载，美区 670 评分/4.50；另有 **Screens for Organizations $249.99**）[8][1]；**Xany VNC $9.99**（个人开发者）；**UTM Remote Virtual Machines**（52 评分）；**Universal Desktop $9.99**（Adrian Jagielak）；**Bezel: Spatial Phone Mirroring $5.00**（Nonstrict，把 iPhone 镜像进空间）；**Splitscreen - Multi Display**；**Duet Display**（Duet Inc.，美区 4.89 万评分/4.44，多屏扩展老牌）[1][8]。
  - **HDMI/采集监控小众群：** Castaway: Spatial HDMI Monitor（Finn Voorhees，免费，4 评分/4.5）、UVC Capture - HDMI Monitor（Kenneth Kao，免费，15 评分/3.93）、QTAKE Monitor、QTAKE 类专业监看、`UVC Capture` 等 [2][8]——需求真实但受 AVP 消费版数据口限制（本仓库 `PLAYSTATION_AND_BEYOND_VISION.md` 已记录 AVP Developer Strap 与通用 UVC 的限制）。
  - 云/企业串流：Hololight Stream、Alibaba Cloud Workspace、VisionLink for Windows、Portal: Remote Play（见 3.7）。
- **PICO 机会（我们的差异化最大）：** PICO Space Pro 官方拓展坞带 DP/HDMI/全功能 USB-C，内核已验证 `CONFIG_USB_VIDEO_CLASS=y`、MIDI、HID（见 `PLAYSTATION_AND_BEYOND_VISION.md`、`PITFALLS_AND_HARDWARE_BUGS.md`），PICO Connect 支持多虚拟屏（`pico_connect.add_screen`）。可做**「Space Desk 空间工作台」**：一个空间编排壳，统一调度 ① PICO Connect 多虚拟屏（Mac/PC）、② Moonlight/ALVR 高码率串流（kit 已内置安装审计）、③ UVC/HDMI 采集卡零延迟画面（PS5/Switch/相机）、④ 本地 WebSpatial 面板与 widget；提供窗口布局持久化、一键场景（写代码/看盘/监看/游戏）、物理键盘追踪与防锁屏联动（`spacepro` 已有 stay-awake 思路）。商业模式：**免费基础单屏 + ¥68–128 买断 Pro（多屏布局/采集混排/场景同步）**，或对标 Immersed 的 ¥?/月但强调「一次买断 + 硬件直连无云依赖」。所需能力：Android 前台服务/媒体会话、PICO Connect 与串流生态集成、UVC（UVCCamera/libuvc）、空间窗口管理、Go CLI 编排（现有 `internal/cast`、`internal/mac`、`internal/wireless`）。

#### 3.5 白噪音、环境声景与冥想 —— 移动巨头统治、空间原生供给稀薄

- **移动端验证过的巨大需求【API】：** 美区 App Store 聚合评分：Calm 约 199.8 万（4.77）、BetterSleep 约 39.1 万（4.74）、White Noise Deep Sleep Sounds（Slumber）约 21.2 万、Bedtime Fan 约 20.6 万、TMSOFT **White Noise $0.99** 约 4.65 万（4.84）、Endel 约 3.4 万（4.64，免费+Premium 订阅，AI 个性化声景，含 9 色噪声）[8]。这些 iOS App 可在 AVP 兼容运行，但没有为空间音频/透视环境重做。
- **AVP 原生/空间化标的：**
  - **Apple Mindfulness**（系统自带，免费）：提供极光、海洋、几何等动画环境 + 呼吸练习 + 空间音频，是第一方环境基准 [25]；
  - **Endel** 已在 AVP 目录 Lifestyle 类 [3]；
  - **Pure Nature: Immersive Sounds**（Lang Elliott，免费，约 2,977 评分/4.84）：自然录音大师的沉浸式自然声 [8]；**Naturespace Holographic Audio**（约 4,969/4.85）：全息 3D 音频声景 [8]；**Portal - Escape Into Nature**（Portal Labs，免费，约 1.05 万/4.77）：「窗户通往自然」的环境 App，与 AVP 环境模式天然契合 [8]；
  - 原生小团队：**Nuits: White Noise Soundscapes**（nada studio，免费，95+ 声音、风景画面、定时器，AVP 目录 17 评分/4.94）[8]、**Nap Noise**（Hugo Pinon，**$9.99**，2 评分）、**FireVision: Virtual Fireplace**（$0.99）、**Campfire Space**（$1.99，2025-04 上架）、**Fire Staring**、**ParticleVision 3D Environment Screensaver**（$0.99）、**ScreenVision 3D**（$0.99）、**Meditation Infinity ∞ Spatial**（$0.99）、**Center Meditation Timer**（788 评分）、**Healium Biofeedback**（68 评分）[1][3]。
- **模式洞察：** 该品类在 AVP 上「有需求、无王者」——移动巨头只做兼容，原生作品多为 $0.99 小品且评分样本极小；赢家要素是**高质量空间音频（头部相关传输/按窗口方位）+ 可凝视的动态环境（壁炉/雨/森林/海浪）+ 混音器与睡眠定时 + 与透视/全沉浸的渐进切换**。Explore POV 的获奖也证明「放松/减压」是空间内容的核心情绪价值 [18]。
- **PICO 机会：** 做**「声境 SoundScape」**：中文声景库（春雨、竹林、茶馆、夜市、篝火、海浪、白/粉/棕噪声）+ 3D 空间音频 + 可锚定的动态环境窗（或 Full Space 渐进沉浸）+ 多轨混音/定时/呼吸引导；支持离线（契合 kit 的离线叙事与 SM8850P）；定价 **¥12–25 买断**或免费+声景包 IAP；可作为 PICO 比赛「体验/叙事」赛道作品，也可作为其他 App（专注计时器、Neon Coaster 大厅、HoloVoice 等待态）的环境音频组件。注意音频路由红线（本仓库 `BUILTIN_TOOLS_AND_ARCHITECTURE.md`/`PITFALLS` 已记录 STREAM_MUSIC 抢占与回声问题）。

#### 3.6 屏幕录制、截图与直播工具链 —— 系统能力有边界，创作者工具获官方提名

- **平台机制【官方】：** Vision Pro 用户截图按 **Digital Crown + 顶部按钮**，录屏从**控制中心**启动，产物存入照片库，且都是**普通 2D** 图/视频（不保留立体/深度元数据）；系统捕获的是最终合成画面（可含透视合成），DRM 保护内容可能黑屏。开发者侧：静态图可用 `UIScreen.captureSnapshot`/SwiftUI `ImageRenderer`；视频用 **ReplayKit `RPScreenRecorder`**（App 内录制 + `RPPreviewViewController` 预览裁剪分享），广播扩展走 `RPSystemBroadcastPickerView`；**ReplayKit 只能捕获本 App 渲染内容，不能自动拿到系统透视帧或其他 App 画面**；App 可监听 `UIScreen.isCaptured` 隐藏敏感内容 [9]。
- **商店标的：**
  - **Camo Studio – Stream & Record**（Reincubate，免费，美区 2,755 评分/4.54）：**2025 Apple Vision Pro App of the Year 最终提名**（Apple 评语：为创作者提供更灵活的直播与视频制作工具）[11][8]；其当前 App Store 描述以 iPhone/iPad 采集为核心（连麦克风/相机、iPad 接采集卡串主机游戏到 Twitch/YouTube/Kick、多场景/PiP、StreamElements/Streamlabs web overlay）[8]——代表「成熟创作者工具向空间平台延伸」。
  - **截图/素材框细分：** Frame Screenshots: Shareshot（97 评分）、Shotbot - Framed Screenshots（14 评分）、PopFrame – Mockup Creator [2]；
  - **录制/转写相邻：** Noted: Record Audio & Notes（3,753 评分）、AI Note Taker VoicePen、Live transcribe Voicerly、CC: AI Transcribe & Translate、Navi - Subtitles & Translation [1]；
  - **直播：** Live Now - Live Stream（3.9K 评分）、Sparkl - Spatial Live Stream、BigScrubber for YouTube（2024-12 Show HN）[2][27]；
  - 开发者小工具：FFmpeg Command Generator、RequestLab（REST/GraphQL）、API Orbit、WebA11Y、RevenueCat Sales RCReporting（$9.99）等 [1]。
- **PICO 机会（双重用途）：** ① **自用/服务开发者的「Space Capture Studio」**：基于 Android 录屏/媒体编码能力与 PDC 投屏，做空间 App 的**高清录屏 + 空间截图 + 设备/房间 mockup 框 + 商店素材（分层图标、截图、15–30 秒预告）一键生成**，直接并入 `pico-space-pro-kit` 的发布流水线（与 `pico-dev-account.md` 的「上架预检+素材生成」点子协同），开源免费引流 + 高级模板/批量 Pro；② 面向消费者的**「空间截图美化/分享」**（对标 Shareshot）：把头显截图自动套入 Space Pro/眼镜/房间场景模板、加标注与品牌边框，供社区传播；③ 直播/采集侧与 3.4 的工作台合并（UVC 采集 + 推流）。**待验证 PICO OS 6 第三方录屏/投屏 API 与系统级录制的权限边界**（AVP 的教训是第三方拿不到系统合成流，PICO 作为 Android 可能有 MediaProjection/厂商 API，需真机核验）。

#### 3.7 沉浸式环境/旅行内容与个人影院 —— 年度大奖的真正赢家品类

- **Explore POV（2025 年度 Vision Pro App）【官方获奖 + 开发者定价页】：** 单人开发者 **James Hustler**（页脚 © 2026 Explore Immersive，链接 jameshustler.com）；用 Apple Immersive Video / VR180 拍摄全球 20 个目的地、**224 部影片**（新西兰 45、挪威 17、意大利 16 等），最高宣称 **16K**；定价 **$9.99/月、$24.99/3 个月（$8.33/月）、$44.99/6 个月（$7.50/月）**；免登录可看预告片+3 部，免费账号再解锁 116 部（浏览器端），Premium 解锁全部 224 部与新片；**原生 App 支持 Apple Vision Pro（可离线下载），浏览器目录覆盖 Meta Quest、PICO、Galaxy XR（220 部）**，一账号跨平台；定价页显著展示「Apple Vision Pro App of the Year 2025」与 Apple Spatial Gallery 收录 [10][16][17][18]。
- **Museas（2026 年度 Vision Pro App）【媒体】：** 开发者 **Miguel Garcia Gonzalez**；把用户房间变成个人艺术画廊，免费下载 + 额外展览内购，需 **visionOS 27**，同时上 Apple TV；获 2026 年度奖 [12][13]。2026 提名还有 **Adobe Premiere**（空间剪辑工作台，免费+IAP，visionOS 26+）、**MLB**（本垒后方视角直播，免费+IAP）；游戏类 **Cueva de las Manos**（Philipp Stollenmayer，**$2.99**，手影与房间家具互动生成岩画）、**Ping Pong Club**（Vitalii Ampilogov，免费，房间乒乓球）、**Spatial Ops: Campaign Edition**（Resolution Games，**$9.99**，需 PSVR2 Sense 手柄）[13]。
- **文化/叙事提名谱系：** 2025 提名 **D-Day: The Camera Soldier**（$8.99，沉浸式二战叙事）；Reality Atlas 推荐 **Cree: An Indigenous Story**（与长老/知识持有者合作的原住民文化空间叙事）、**Inviewer**（高精度 3D 人体）[11][25]。
- **个人影院/播放器付费带：** Infuse（Firecore，免费+Pro，美区 2.88 万评分，NAS/本地/云、4K HDR、IMAX Enhanced）、SKYBOX $9.99、Aurora Player $24.99、Live Vibes Lite $9.99、Moon Player $8.99、Reality Player $8.99、CMSPlayer $2.99、Conflux、KSPlayer、VidHub（Nanjing Oumi Software Development 出品，美区约 3,089 评分/4.57）、SenPlayer（杭州悦森 Hangzhou Yuesen Vision Technology，约 1,300 评分/4.68）等 [8][25]（2026-12-04 经 iTunes API 复核：原稿把 VidHub 的卖家与评分误记成与 SenPlayer 相同的「杭州语森/1,298」，已按 API 更正）；本仓库 `TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 已把「SpatialMP4 / reality-nas-player」列为高价值蓝图（定价 ¥45–68 买断）。
- **PICO 机会：** ① **中国文化/自然沉浸式内容**是 AVP 奖项谱系（岩画、原住民故事、战争叙事、美术馆）在 PICO 赛区的天然映射——敦煌/故宫/非遗/国家公园/红色叙事，适合与内容方合作或做 UGC 创作者工具；② 做**跨平台空间影像播放器 + 创作者订阅平台**，但正面硬刚 Explore POV 的海外内容库不明智，应做「中国内容 + 3DGS 实景 + 手机 VR180/空间视频导入」的差异化；③ 个人影院按既有蓝图推进并叠加 3.1 的转换流水线与 HoloVoice 字幕能力。

### 4. 变现与定价模式谱系（按模式归类的实证价格）

| 变现模式 | 代表标的与实证价格（美区，2026-12-04 前后核对） | 适用品类 | 对 PICO 的定价启示 |
| :--- | :--- | :--- | :--- |
| 超低价买断（$0.29–1.99） | 大量原生时钟/计数器/小工具；TMSOFT White Noise $0.99（4.65 万评分）；FireVision $0.99；Cueva de las Manos $2.99（获奖）[1][8][13] | 单功能小工具、精品小游戏 | 仅适合作为矩阵引流/比赛作品；无分发时零评分 |
| 主流精品买断（$2.99–9.99） | Spatialify $2.99、Spatial Converter $4.99、Widget Box $2.99、Vision Widgets $4.99、Bezel $5、Xany VNC $9.99、Universal Desktop $9.99、SKYBOX $9.99、Pickle Pro $7.99、Blackbox 早鸟 $9.99 [8][18] | 转换/测量/widget/远程/播放器/休闲游戏 | 中国区对应 **¥12–68**；工具类 ¥18–38 最稳 |
| 高价专业买断/组织版 | IP Scanner Ultra $39.99；Slugline $19.99；SailCount-Pro $19.99；CAN Studio $59.99；Live Home 3D Pro $129.99；Screens for Organizations $249.99 [1] | 网络/工程/CAD/专业监看 | NetSight 类极客专业工具可 **¥68–198** |
| 免费+订阅（月/年） | Endel Premium；Immersed $9.99/月；Fantastical $6.99/月或 $56.99/年（另一指南报 $4.99/月，口径随套餐）；Craft Pro $4.99/月；Spatial Pro $20/用户/月；Gravity Sketch Pro $49/月；Shapr3D $299/年；Tape Measure Pro 周/月/年+试用；Portal Remote Play $5.99/月、$59.99/年、**$199.99 终身**；Sky Guide Plus/Pro 至 **$249.99 终身** [15][18][25][29] | AI、内容、云串流、专业生产力 | AI 转换/声景/多屏工作台可用「免费试用 + ¥12–30/月或 ¥68–128 终身」；PICO Early Access 已支持 IAP（见 `DISTRIBUTION_AND_STORE.md`） |
| 免费+内容 IAP | Explore POV 订阅制（$9.99/月等）；Museas 展览付费；Puzzling Places 谜题包 $3.99；Blackbox 完整版 $14.99；djay PRO 内购档 $6.99/$29.99/$49.99；Disney+/Crunchyroll 订阅 [10][13][18] | 内容库、游戏关卡、音乐 | 内容型 App 用「免费首集/首包 + 包内购买」，配合比赛与编辑推荐 |
| 硬件/生态捆绑 | Immersed 需电脑端 agent；Camo 配合相机/采集卡；Portal 配合主机；Spatial Ops 需 PSVR2 Sense [13][15] | 工作流工具 | 我们的 kit + 守护进程 + 拓展坞/采集卡可做软硬协同叙事 |

**关键观察：** AVP 商店同时奖励「$2.99 单人精品」（年度游戏）与「$299/年专业工具」（Shapr3D），**中间的 $0.99 无差异长尾最危险**；定价必须与「可感知的结果/效率/内容量」匹配，并在商店页用获奖/精选/评分徽章做信任状（Explore POV 定价页即范例 [16]）。

### 5. 分发、奖项与平台风险

- **Apple 奖项是 indie 最强杠杆。** 2025 年度奖 45 个入围、17 个获奖（2025-12-05 公布），Vision Pro App 年度为 Explore POV、游戏年度为 Porta Nubi；Vision Pro App 提名 Camo Studio / D-Day: The Camera Soldier / Explore POV，游戏提名 Fishing Haven / Gears & Goo / Porta Nubi [10][11]。2026 年度奖 2026-12-03 公布（本报告调研前一天），Vision Pro App 年度 Museas、游戏年度 Cueva de las Manos；提名名单见 3.7 [12][13]。连续两年的获奖画像 = **空间原生（非 iPad 搬运）+ 房间/身体感知 + 强内容或文化叙事 + 小团队可完成的体量**。
- **社区首发有效但量级有限。** Spatial Media Toolkit 两次 Show HN（2024-02-20、2024-03-05）[27]；Juno 起源于 TechCrunch 报道「YouTube 不做 Vision Pro App，Apollo 开发者做了一个」（2024-02-01）[33]；HN 上 AVP 相关高讨论集中在发布期与「缺失 App」（Stratechery《The Apple Vision Pro's missing apps》458 评论）[27]。对 PICO 而言，对应杠杆是 PICO Store 编辑推荐/上新榜、PICO Space Program 等比赛（截止与规则见 `pico-contests.md`）、Vibe Lab 创作者通道、B 站/知乎/V2EX/掘金与 Reddit r/PicoXR（本环境 Reddit JSON 被拦截，一手帖子待补，见待验证）。
- **平台下架风险案例。** Juno 作为「just a web view」的 YouTube 空间客户端，在 Google 投诉后于 2024-10-01 被 Apple 下架；开发者 Selig 选择不申诉、不再更新，已装用户在 YouTube 改版后可能失效 [19][20]；Engadget/MacRumors/9to5Mac 等均报道 Google 被指施压 [20]。**教训：薄包装若依赖未授权的大平台网页/商标/API，生命周期不由自己掌握；PICO 审核与中国区资质（版号/软著等，见 `pico-dev-account.md`）同样要求合规前置。**
- **官方能力开放节奏创造窗口。** visionOS 26（2025-06）才开放第三方 Spatial Widgets、Spatial Scenes API、180/360 原生播放与 PSVR2 Sense 支持 [21]；visionOS 27（2026）成为 2026 获奖作品的新门槛 [13]。平台能力每开放一批，就出现一批新品类赢家——PICO OS 6 的 WebSpatial/App Functions/Spatial Compose 正处于类似的早期窗口。

### 6. 可复制的五条成功模式与五条反模式

**成功模式：**
1. **成熟工具品牌的空间原生重做**（Tape Measure、Widgetsmith、Duet、Polycam、Endel）：需求已被评分验证，重做时按空间交互规范（见 `avp-design-porting.md` 与 `VISIONOS_MIGRATION_AND_PITFALLS.md`）放大热区/字号、利用锚定与空间音频。
2. **格式/能力流水线薄工具**（Spatial Media Toolkit、Spatialify）：核心资产是「输入格式 × 输出格式 × 端上 AI 深度 × 批量」的矩阵与可传播结果物，UI 反而简单。
3. **补齐系统缺口的增强层**（Immersed 多屏、Screens/VNC、Bezel 镜像、Camo 采集）：官方只给 1 屏/2D 捕获/单设备时，第三方用网络串流与协议兼容补位，并以订阅/买断收费。
4. **空间环境与内容订阅**（Explore POV、Museas、Endel、Portal）：卖的是「可常驻的氛围/可进入的世界」，靠内容库深度与更新留存，获奖与跨平台是增长引擎。
5. **创作者/开发者工具链**（Camo、Shareshot、FFmpeg Generator、RCReporting）：用户付费能力强、社区传播精准，且与开源/CLI 生态协同。

**反模式：**
1. 无差异的 $0.99 时钟/计算器/电池/widget 矩阵（247 个零评分付费卡片的坟场）[1]；
2. 把密集 2D 桌面/iPad UI 直接搬上头显（设计灾难清单见 `VISIONOS_MIGRATION_AND_PITFALLS.md` 第二节与 `avp-design-porting.md`）；
3. 未授权套壳大平台（Juno 下架）[19]；
4. 只做「能跑的 Demo」，没有转换结果/录屏/对比图等可传播产物，错过社区与编辑分发；
5. 忽视佩戴时长与人体工学（重量、视距、抬手疲劳、眼干），导致单次停留短、口碑差——设计硬指标已在既有文档量化。

---

## 来源表

| # | 标题 | URL | 日期 | 要点 |
| :-- | :--- | :--- | :--- | :--- |
| 1 | avp.directory — Utilities 分类（593 卡片，含价格/评分） | https://www.avp.directory/categories/utilities | 2026-12-04 抓取 | 工具类全量目录；Tape Measure、Widgetsmith、IP Scanner Ultra $39.99、Screens for Orgs $249.99、大量 $0.99–9.99 原生小工具 |
| 2 | avp.directory — Photo & Video 分类 | https://www.avp.directory/categories/photo-video | 2026-12-04 抓取 | 转换器/播放器/截图工具：Spatial Media Toolkit、Camo、Shareshot、Castaway、UVC Capture、SKYBOX 等 |
| 3 | avp.directory — Lifestyle 分类 | https://www.avp.directory/categories/lifestyle | 2026-12-04 抓取 | Endel、Nuits、Nap Noise、FireVision、Campfire Space、冥想/环境类 |
| 4 | avp.directory — Productivity 分类 | https://www.avp.directory/categories/productivity | 2026-12-04 抓取 | Widgetsmith、Sticky Widgets、Screens 5、Duet、Bezel、Universal Desktop、widget 簇 |
| 5 | avp.directory — Entertainment 分类 | https://www.avp.directory/categories/entertainment | 2026-12-04 抓取 | Portal Remote Play、FireVision、ParticleVision、Roller Coaster VR 等 |
| 6 | avp.directory — Graphics & Design 分类 | https://www.avp.directory/categories/graphics-design | 2026-12-04 抓取 | Handy Widget Wallpaper、Clockology、Shapr3D、Gravity Sketch、Widget Box 等 |
| 7 | avp.directory — Education 分类 | https://www.avp.directory/categories/education | 2026-12-04 抓取 | Sky Guide、solAR、Inviewer 等 |
| 8 | Apple iTunes Search/Lookup API（美区，价格/评分/卖家/版本快照；关键 App 页如 Spatialify https://apps.apple.com/us/app/spatialify/id6471922894 、Spatial Media Toolkit https://apps.apple.com/us/app/spatial-media-toolkit/id6477903679 、Tape Measure https://apps.apple.com/us/app/tape-measure/id1271546805 、Endel https://apps.apple.com/us/app/endel-focus-sleep-sounds/id1346247457 、Nuits https://apps.apple.com/us/app/nuits-white-noise-soundscapes/id1667217062 、Camo https://apps.apple.com/us/app/camo-studio-stream-record/id6450313385 、Polycam https://apps.apple.com/us/app/polycam-3d-scanner-lidar-360/id1532482376 ） | https://itunes.apple.com/lookup?id=6471922894&country=us | 2026-12-04 查询 | 约 60 个标的的价格、卖家、评分计数、上架/更新日期与描述；评分主要为 iOS 全平台聚合 |
| 9 | Apple Developer — Capturing screenshots and video from your Apple Vision Pro for 2D viewing | https://developer.apple.com/documentation/visionos/capturing-screenshots-and-video-from-your-apple-vision-pro-for-2d-viewing | 2026-12-04 访问 | 系统截图/录屏操作与 2D 产物；ReplayKit/UIScreen 捕获边界；DRM 黑屏；不能自动取透视流 |
| 10 | Apple Newsroom — Apple unveils the winners of the 2025 App Store Awards | https://www.apple.com/au/newsroom/2025/12/apple-unveils-the-winners-of-the-2025-app-store-awards/ | 2025-12-05 | 2025 Vision Pro App 年度 Explore POV（James Hustler）、游戏年度 Porta Nubi（Michael Temper）；45 入围 |
| 11 | Apple Newsroom — Apple announces finalists for the 2025 App Store Awards | https://www.apple.com/au/newsroom/2025/11/apple-announces-finalists-for-the-2025-app-store-awards/ | 2025-11-20 | Vision Pro App 提名 Camo Studio、D-Day: The Camera Soldier、Explore POV；游戏 Fishing Haven、Gears & Goo、Porta Nubi |
| 12 | 9to5Mac — Here are the winners of the 2026 App Store Awards；Apple 官方新闻稿 Apple reveals the winners of the 2026 App Store Awards | https://9to5mac.com/2026/12/03/2026-app-store-awards-winners/ ；https://www.apple.com/au/newsroom/2026/12/apple-reveals-the-winners-of-the-2026-app-store-awards/ | 2026-12-03（Apple 新闻稿 AU 页标注 2026-12-04） | 2026 Vision Pro App 年度 Museas（Miguel Garcia Gonzalez，虚拟美术馆）、游戏年度 Cueva de las Manos（Philipp Stollenmayer，手影岩画）；Mac 年度 Things 3；2026-12-04 事实核查已逐字核对 Apple 官方稿与 iTunes 元数据 |
| 13 | Spatial Insider — Apple Names the 2026 Apple Vision Pro App and Game of the Year Finalists | https://spatialinsiders.com/stories/apple-vision-pro-app-store-award-finalists-2026 | 2026-11-18 | 提名细节/价格/系统要求：Museas（Miguel Garcia Gonzalez，免费+IAP，visionOS 27）、Adobe Premiere、MLB；Cueva $2.99、Ping Pong Club 免费、Spatial Ops $9.99 需 PSVR2 Sense |
| 14 | 新浪科技/IT之家（转 Appleinsider）— 苹果 Vision Pro 头显发售 2 周年现状 | https://finance.sina.com.cn/tech/digi/2026-02-03/doc-inhknttq7500860.shtml | 2026-02-03 | 约 3,000 款原生应用；两年硬件销售额约 30 亿美元；M5 新机；缺多用户；生态循环困境 |
| 15 | SpatialAppHub — Immersed on Apple Vision Pro Review | https://spatialapphub.com/reviews/vision-pro-immersed/ | 2026-01-28 | 评分 3.8/5；免费 1 屏、$9.99/月起最多 5 屏；QR 配对 agent；网络/防火墙依赖；手势不能直接操作虚拟窗 |
| 16 | Explore POV — Pricing | https://explorepov.com/pricing/ | 2026-12-04 访问 | $9.99/月、$24.99/3 月、$44.99/6 月；224 部影片、最高 16K；免费 3 部+账号 116 部；覆盖 Vision Pro/Quest/PICO/Galaxy XR；©2026 Explore Immersive，Made by James Hustler |
| 17 | Explore POV 官网 | https://explorepov.com/ | 2026-12-04 访问 | VR180 旅行影片、最高 16K、跨平台；2025 年度奖徽章 |
| 18 | Listicle — Best Apple Vision Pro Apps (2026) | https://www.listicle.xyz/lists/best-apple-vision-pro-apps-2026 | 价格核对 2026-10-14 | 15 款排名与价格：Things 3 for Vision $29.99（需 visionOS 27）、Sky Guide 终身 $249.99、Portal Remote Play $199.99 终身+ML 2D→3D、Blackbox $9.99/$14.99、Pickle Pro $7.99、YouTube 官方 visionOS 版 2026-02-12 发布 |
| 19 | Christian Selig 博客 — Juno for YouTube has been removed from the App Store | https://christianselig.com/2024/10/juno-removed/ | 2024-10-01 | Juno 被下架经过；「just a web view」改 CSS；YouTube 投诉商标/修改网站；开发者不申诉 |
| 20 | MacRumors — Juno YouTube App for Vision Pro Removed From App Store | https://www.macrumors.com/2024/10/01/juno-vision-pro-removed-app-store/ | 2024-10-01 | 下架事件报道；Engadget 同题报道称 Google 被指施压 https://www.engadget.com/ar-vr/google-allegedly-got-the-juno-youtube-app-removed-from-the-vision-pro-app-store-232155656.html |
| 21 | Apple 中国 Newsroom — visionOS 26 为 Apple Vision Pro 带来全新强大空间体验 | https://www.apple.com.cn/newsroom/2025/06/visionos-26-introduces-powerful-new-spatial-experiences-for-apple-vision-pro/ | 2025-06-08 | Spatial Widgets + WidgetKit；Spatial Scenes API（生成式景深）；原生播放 GoPro/Insta360/佳能 180/360；PSVR2 Sense 与 Logitech Muse；内容保护 API；Look to Scroll |
| 22 | Spatial Media Toolkit 官网 | https://www.spatialmediatoolkit.com/ | 2026-12-04 访问（指南更新至 2026-11） | Strange Mesa LLC；端上 AI 深度；格式矩阵；Vision Pro 需 visionOS 26；官网称 4.7/802 Vision Pro 评分与 Apple 精选；导出 SBS 给 Quest；用户评论 |
| 23 | Apple 支持 — 将 Mac 与 Apple Vision Pro 搭配使用（Mac Virtual Display） | https://support.apple.com/zh-cn/118521 | 2026-12-04 访问 | 单 Mac/单主显示器；5K/21:9 3360×1440 点/32:9 5120×1440 点；需 Apple 芯片+macOS 15.2+visionOS 2.2；键鼠透传；保持连接 |
| 24 | Counterpoint Research — Global XR (VR & AR) Headset Market Share Quarterly | https://counterpointresearch.com/ko/insights/global-xr-ar-vr-headsets-market-share-quarterly | 2026-09-09 | Apple 份额 16%(2024Q1)→1%(2024Q4)→4%(2025H1)→退出单列；Meta 58%(2026Q1)；PICO 5%；Q1 2026 VR 同比 −17%、AR 眼镜 +136% |
| 25 | Reality Atlas — Best Apple Vision Pro Apps 2026 | https://www.reality-atlas.com/blog/best-apple-vision-pro-apps | 2026-07-15 | 11 款指南：Apple Mindfulness 免费环境；Infuse $9.99 档；Shapr3D $299/年；Gravity Sketch $49/月；Craft $4.99/月；Fantastical $4.99/月；Things 3 $49.99 口径 |
| 26 | Apple — Apple Vision Pro Specifications | https://www.apple.com/apple-vision-pro/specs/ | 2026-12-04 访问并逐项核对 | 现行 M5+R1、16GB 统一内存；2,300 万像素 Micro-OLED（7.5μm 像素间距、92% DCI-P3、90/96/100/120Hz）；2 颗高分辨率主摄（18mm ƒ/2.0、6.5 stereo MP）+6 颗世界追踪+4 颗眼动+1 颗 TrueDepth 共 13 颗相机，另含 1 颗 LiDAR Scanner；4 颗 IMU、闪烁传感器与环境光传感器 |
| 27 | Hacker News Algolia 检索（Vision Pro app / spatial photo / widgets 等查询；含 Spatial Media Toolkit Show HN 2024-02-20、2024-03-05，Stratechery missing apps 讨论 2024-01-29 458 评论） | https://hn.algolia.com/api/v1/search?query=Vision%20Pro%20spatial%20photo | 2026-12-04 查询 | 社区首发与讨论信号；目录站 vision.directory 的 HN 发布帖 |
| 28 | App Store — Spatialify（id6471922894） | https://apps.apple.com/us/app/spatialify/id6471922894 | 上架 2023-12-08；更新 2026-11-27 | $2.99；卖家「天 吴」；4.0/65 美区评分；空间拍摄/转换/多格式导出/AR 眼镜连接全链路 |
| 29 | App Store — Tape Measure™（id1271546805） | https://apps.apple.com/us/app/tape-measure/id1271546805 | 2017 上架；2026-12-04 查询 | Level Labs；免费+订阅；9.0 万评分；描述明示 Vision Pro 版与 10M+ 用户；工具矩阵与 LiDAR 户型 |
| 30 | Apple Developer — WWDC25 Session 255: Design widgets for visionOS | https://developer.apple.com/videos/play/wwdc2025/255/ | 2025-06 | visionOS 小组件设计官方专场 |
| 31 | Apple Support — Use widgets on Apple Vision Pro | https://support.apple.com/en-gb/124816 | 2026-12-04 检索 | Vision Pro 小组件使用官方指南 |
| 32 | UploadVR — Immersed For Vision Pro Gives You Virtual Extra Monitors | https://www.uploadvr.com/immersed-for-apple-vision-pro-virtual-extra-mac-monitors/ | 2024-05-09（David Heaney；2026-12-04 复核页面日期） | Immersed 登陆 Vision Pro、虚拟额外 Mac/Windows/Linux 显示器的早期报道 |
| 33 | TechCrunch — YouTube is not building a Vision Pro app, so Apollo for Reddit dev made one | https://techcrunch.com/2024/02/01/youtube-is-not-building-a-vision-pro-app-so-apollo-for-reddit-dev-made-one/ | 2024-02-01 | Juno 起源；第三方填补官方空白的典型 |
| 34 | PICO Store — 再度光年（手机上传图片/PDF/视频同步头显资料库） | https://store.picoxr.com/cn/detail/1/7533525830631358464 | 2026-12-04 核验 HTTP 200；引自仓库 `docs/OS6_APP_EXPLORATIONS.md` | PICO 中国区已有「手机→头显媒体同步」品类，与 GazeDrop/转换流水线同赛道 |
| 35 | PICO Store — AnExplorer VR 文件管理器（普通版免费含内购；专业版为独立商品页，正文标价 CNY 99.9、原价 CNY 198.9、5.1 折） | 普通版 https://store.picoxr.com/cn/detail/1/7293748670124703750 ；专业版 https://store.picoxr.com/cn/detail/1/7576377778292031541 | 2026-12-04 两页均核验 HTTP 200，专业版价格在页面正文复现；原始线索引自仓库 `docs/OS6_APP_EXPLORATIONS.md` | PICO 工具类付费定价实证（文件管理/专业版近百元） |

---

## 可落地的点子（按价值排序，写清做法与所需能力）

### 点子 1：「Space Memory 空间影像转换与怀旧库」—— 复刻并超越 Spatial Media Toolkit/Spatialify（价值最高，工作量 M–L）

- **对标与依据：** Spatial Media Toolkit 验证了「2D 老照片/视频 → 空间 3D」的强情感需求与 Apple 精选/奖项级口碑 [22]；Spatialify 证明个人开发者 $2.99 全链路可行且持续更新 [28]；PICO 中国区已有媒体同步类应用但无 AI 深度转换标杆 [34]。
- **做法：**
  1. 核心流水线：Android/Kotlin 或 WebSpatial 前端 + 端上单目深度模型（复用 `examples/spatialml-litert`/LiteRT 与 SM8850P NPU 基线），输入 JPEG/HEIC/MP4/MV-HEVC/SBS，输出空间照片（SBS/类 MV-HEVC 容器或 PICO 播放器友好格式）、wiggle 动图、深度视差视频；深度滑块 + 交叉眼/wiggle/深度图预览（抄 Spatial Media Toolkit 的交互但用 Cloud Crystal 重做）。
  2. 闭环入口：系统分享 → GazeDrop 接收（`gazedropd :9499`）→ 转换队列；支持 SMB/NAS 批量与 `reality-nas-player` 播放；导出 SBS/红蓝供其他头显（跨平台叙事）。
  3. 内容运营：「把家里老照片变成可以走进去的空间」短视频模板（转换前后对比 + 真机透视录屏），投 B 站/小红书/抖音与 PICO 社区；准备 PICO Space Program 文化/体验赛道材料（与 `pico-contests.md` 对齐）。
  4. 定价：免费转换带水印/限张数；**¥18 买断标准版**（无限转换+wiggle）；**¥68 终身 Pro**（批量、视频逐帧深度、4K、NAS、未来 3DGS）；不做月订阅以契合中国用户买断偏好与 PICO Early Access 付费能力。
- **所需能力：** Android 媒体编解码（MediaCodec/MediaMuxer）、LiteRT/TFLite 深度模型部署、FFmpeg（仓库已有 FFmpeg 相关脚本经验）、WebSpatial 或 Spatial Compose UI、真机性能/热稳定验证；可与 GazeDrop 团队（同一仓库群）并行开发。
- **风险：** 端上深度质量与功耗；PICO 空间照片/视频容器格式支持需实测（待验证）。

### 点子 2：「Space Measure 空间测量工具箱」—— 产品化仓库已有示例（价值高，工作量 S–M）

- **对标：** Tape Measure™ 用订阅把 1,000 万用户工具搬上 AVP [29]；AR Plan 3D/Polycam 验证测量扫描品类 [8]；AVP 原生测量小工具普遍零评分，说明体验/工作流未被做好 [1]。
- **做法：** 把 `examples/spatial-measure` 升级为正式 App：卷尺（眼动落点+捏合/手柄激光双模式）、直尺、角度、面积/体积、水平仪、挂画/家具定位、电视尺寸、2D 户型图导出（PNG/PDF/DXF）；测量锚点持久化在真实空间；结果卡片用 WhiteGlass 大字号（遵循 `avp-design-porting.md` 60dp/17dp 规范）；中国场景预设（国标家具/门洞/床宽、装修量房清单）。
- **定价：** 免费单工具引流；**¥12–30 买断全工具**；户型导出/3D 扫描 Pro ¥68。
- **所需能力：** PICO 空间/AR 感知 API（平面检测、锚点、深度）调研与真机精度标定；Spatial Compose；导出格式；可先做「卷尺+面积」两个最高频功能 4 周内上架 Early Access。
- **协同：** 测量数据可喂给 NetSight 智能家居/装修控制与未来的空间布局功能。

### 点子 3：「Space Deck 极客空间 Widget 墙」—— 用自有守护进程做 AVP 没有的 widget（价值高，工作量 S–M）

- **对标：** visionOS 26 WidgetKit 空间小组件官方化 [21]；目录 widget 簇 34 个但全是时钟/电池/主题同质化 [1]；垂直状态 widget（F1/比分）证明细分常驻件有受众。
- **做法：** 定义一组可持久锚定的空间组件（大字号远距可读 + 近看详情）：NetSight 设备/HA 状态卡（:9477 数据）、GazeDrop 对端与传输进度（:9499）、HoloVoice 字幕状态/语言（:9488）、kit 隧道与网络/电量、世界时钟/团队时钟、天气、番茄专注、OpenLark 日历/未读只读摘要（经本地 open-lark 后端，不碰凭据）。提供「Widget 布局模板」与一键上墙；WebSpatial manifest 组件优先（免 APK 直拉），复杂原生件走 Spatial Compose。
- **商业模式：** 开源组件免费（作为 kit 生态门面与比赛演示）；高级主题包/垂直包 **¥6–18** 或并入未来「Space Pro Toolbox」合集。
- **所需能力：** 先核验 PICO OS 6 第三方 widget/常驻锚定 API（待验证第 2 项）；各 daemon 已有本地 HTTP API；WebSpatial 组件开发；`spatial-lint` 可加 widget 可读性规则。

### 点子 4：「Space Desk 多屏采集工作台」—— 对标 Immersed 但硬件直连+买断（价值高，工作量 M–L）

- **对标：** 官方 Mac VD 单屏/单主显示器限制留下明确缺口 [23]；Immersed $9.99/月最多 5 屏且依赖网络/agent [15]；PICO 的 USB-C/DP/UVC 与 PICO Connect 多屏是 AVP 消费版没有的硬件牌（仓库已验证内核能力）。
- **做法：** 做空间工作台编排 App/CLI 插件：场景模式（编码三屏 / 交易看盘 / 主机游戏+采集监看 / 会议）；每块「屏」可选源：PICO Connect 虚拟屏、Moonlight/ALVR（kit 已能安装审计）、UVC/HDMI 采集（MS2130 等，仓库已有 YUY2/MJPEG 检查）、WebSpatial 面板；布局持久化与一键恢复（解决 AVP 用户「重启后布局丢失」痛点，见 `VISIONOS_MIGRATION` 踩坑 6）；物理键盘追踪 + `caffeinate`/stay-awake 联动；网络隧道复用 `spacepro offline tunnel`。
- **定价：** 免费单屏+基础布局；**¥98–168 买断 Pro**（多屏/采集混排/场景云同步可选）；面向极客与创作者，GitHub 开源核心 + 商店付费完整版（参考仓库既有开源+付费思路）。
- **所需能力：** Android 多窗口/空间窗口 API、UVC 与采集卡兼容性矩阵、串流客户端集成、Go CLI 编排、真机多设备验收（Mac/PC/PS5/Switch）。

### 点子 5：「声境 SoundScape 中文空间声景」—— 低工作量参赛/引流产品（价值中高，工作量 S）

- **对标：** Endel/Calm 移动端巨大需求 [8]；AVP 原生声景供给薄（Nuits 17 评分）[3]；Apple Mindfulness 与 Explore POV 证明环境/放松是空间核心情绪 [25][18]。
- **做法：** 30+ 中文声景（雨/竹林/茶馆/夜市/篝火/海浪/白噪）+ 多轨混音 + 空间音频方位 + 动态环境窗（可 Full Space）+ 睡眠定时 + 呼吸引导；全部离线；提供「专注模式」与 Neon Coaster 大厅/其他 App 的音频组件接口；做 3 个免费声景 + 声景包 IAP（¥6–12/包或 ¥25 全解锁）。
- **所需能力：** 音频素材版权（自制/CC0/授权）、Android Spatial Audio/OpenSL 或 Web Audio、简单 shader 环境；2–4 周可出参赛版。

### 点子 6：「Space Capture Studio 空间录屏与商店素材工坊」—— 自用 + 卖给 PICO 开发者（价值中，工作量 S–M）

- **对标：** AVP 系统录屏只有 2D 且 ReplayKit 限本 App [9]；Camo 凭创作者工具获年度提名 [11]；Shareshot/Shotbot 做截图框 [2]；PICO 上架强制分层图标与素材规范（`DISTRIBUTION_AND_STORE.md`）。
- **做法：** ① CLI 子命令 `spacepro capture`：调用设备录屏/投屏采集，自动裁剪、生成 1080p 预告、抽取截图；② 素材模板：PICO 分层图标辅助、商店截图（手机/头显/房间 mockup + WhiteGlass 边框 + 文案位）、比赛提交视频规格检查；③ 可选消费者版「空间截图美化」分享。开源 CLI 免费，模板/批量/品牌套件 Pro。
- **所需能力：** adb/设备媒体 API、FFmpeg、无头浏览器截图（ego-qa）、PICO 素材规范（仓库已有图标工具链记录）。

### 点子 7：「华夏沉浸空间」文化/自然内容播放器 + 创作者工具（价值中高但周期长，工作量 L）

- **对标：** 2025/2026 连续两年 Vision Pro 年度奖给文化/地点沉浸内容（Explore POV、Museas、Cueva、D-Day、Cree）[10][12][13][25]；Explore POV 已上 PICO 验证跨平台需求 [16]。
- **做法：** 先做播放器 + 精选内容包（与博物馆/景区/非遗创作者合作或采购 VR180/空间视频/3DGS 内容），支持自有空间视频导入与转换（复用点子 1）；订阅 ¥18/月或 ¥128/年，或单部 ¥6–18 买断；同步准备 PICO Space Program 文化赛道与金陀螺奖（见 `pico-contests.md`）。
- **所需能力：** 内容合作/版权、播放器（复用 reality-nas-player 蓝图）、3DGS/VR180 解码、商务；建议作为第二梯队，先以 3–5 部自制/合作短片验证。

### 点子 8：「Space Pro Toolbox 精品工具合集 + 统一品牌」—— 用矩阵替代僵尸长尾（价值中，工作量 M）

- **做法：** 不做 100 个 $0.99 小 App，而是把 3–5 个高频小工具（空间番茄专注、世界时钟/团队时钟、空间计算器/单位换算、电池/网络状态、快捷启动面板）做成一个统一 WhiteGlass 品牌的「Toolbox」，一次买断 ¥30 或免费+Pro；每个工具都有一个与 kit 生态/数据联动的差异化点；合集内交叉引流。
- **依据：** 目录统计显示单功能僵尸 App 零评分 [1]，而品牌化合集（如 PCalc $9.99、Calculator₊ 170 万评分、Streaks $5.99 2.74 万评分）有持续口碑 [1]。
- **所需能力：** 统一设计系统（`avp-design-porting.md` 的 WhiteGlass 令牌）、WebSpatial/Compose、商店运营。

### 点子 9：把 Neon Coaster 升级为「房间感知 MR 过山车」并按获奖范式定价（价值中，工作量 M）

- **对标：** AVP 获奖游戏全部强调房间/身体感知（Cueva 手影、Ping Pong Club 房间球台、Spatial Ops 家居战斗）[13]；过山车品类在移动端/VR 有 2.8 万评分的 Roller Coaster VR 等大众标的 [8]。
- **做法：** Neon Coaster XR 增加 MR 轨道模式（轨道锚定真实房间/桌面，尺度可调）、裸手/手柄双输入、眩晕友好（平稳镜头/可选隧道视野）、菜单 WhiteGlass 化；定价 **¥18–30 买断**或免费+赛道包；录制「在自家客厅过山车」的传播视频参赛。
- **所需能力：** 现有 WebXR 栈、空间锚定、帧率守护（72–90Hz）、reduced-motion。

### 点子 10：建立「AVP 模式 → PICO」的持续情报与上架实验流水线（价值基础，工作量 S）

- **做法：** 在 `docs/research/claude-sweep/` 保留本报告的候选清单与来源表，每月用 avp.directory/iTunes API/HN API 快照对比新上榜/新获奖 App；在 kit CLI 加 `spacepro store-scan`（拉取目录/API 生成候选 diff）；每个候选按「需求证据强度 × PICO 能力匹配 × 与自有项目协同 × 定价空间」打分，驱动季度产品排期。
- **所需能力：** 现有 Go CLI 结构 + 定时任务（用户级 LaunchAgent 思路见全局规则）；数据存仓库 docs 或内部目录。

---

## 对现有项目的启示

- **`pico-space-pro-kit` CLI / 仓库：** 本报告是 `avp-design-porting.md`（设计）与 `pico-dev-account.md`（账号变现）的**商业模式姊妹篇**。建议：① 新增 `spacepro capture`（点子 6）与 `spacepro store-scan`（点子 10）子命令；② 在 `examples/` 下把 `spatial-measure` 标记为可产品化种子（点子 2），新增 `spatial-convert`（深度转换流水线 PoC，点子 1）与 `spatial-widget`（点子 3）示例；③ CLI 的各 daemon 端口（9477/9488/9499）天然是「空间 widget/工作台」的数据源，应在 README 的项目地图中把「可被空间 App 消费的本地 API」作为一等能力文档化；④ 所有对外产品的定价/上架动作复用 `DISTRIBUTION_AND_STORE.md` 的 Early Access（支持付费/IAP）与 Entitlement Check 要求。
- **GazeDrop XR：** AVP 商店中「传输/剪贴板/手机镜像」是稳定小品类（PastePal、Clipster、OneTap Copy、Bezel $5、Spatial Stash 等）[1][4]，但没有「注视锁定 + 同意门控 + Agent 上下文胶囊」的交互——GazeDrop 的 gaze-lock 投递本身就是可传播的差异化结果物。建议：① 把 GazeDrop 从开发者工具包装为可上架的「空间隔空投递」消费工具（免费+Pro 批量/历史/大文件）；② 成为点子 1 转换流水线的默认 ingress（收到照片/视频后一键转换）；③ 商店素材重点录「注视设备→捏合→文件落盘」的 15 秒闭环。
- **HoloVoice XR：** 字幕/转写品类在 AVP 有 Noted（3.8K 评分）、Voicerly、CC Transcribe、Navi Subtitles 等 [1]，但均为 2D 转写；HoloVoice 的**离线、3D 说话人锚定双语字幕**在 AVP 生态没有同构物（AVP 受限于相机/音频与模型端侧能力）。建议：① 产品化时提供「字幕状态 widget」（点子 3）与会议场景的空间字幕窗；② 把字幕管线能力开放给点子 7 内容播放器（双语字幕）与点子 6 录屏工坊（自动字幕）；③ 上架叙事强调「全离线、隐私、骁龙 NPU」，契合 PICO 海外 Build with AI 赛道（见 `pico-contests.md`）。
- **NetSight MR：** 网络扫描/智能家居/Stream Deck 在 AVP 对应 IP Scanner Ultra（$39.99 仍有 75 评分）、AR WiFi&5G、HomeUI（$9.99）、SmartDisplay X、Utility Radar 等 [1]，证明极客网络工具的高定价阻力小。建议：① 按 `avp-design-porting.md` 点子 5 做卡片密度重构后，以 **¥68–128 专业买断**上架 Early Access；② 其设备状态卡是 Space Deck widget 墙的旗舰组件；③ 「MR 里扫描并控制全屋设备」的录屏是极强的社区/比赛素材。
- **Neon Coaster XR：** 按点子 9 增加房间锚定 MR 模式与获奖范式的定价/包装；菜单与 HUD 遵循 WhiteGlass 规范；比赛演示优先录制 MR 房间版而非纯 VR 版（2026 获奖游戏全部强调房间感知 [13]）。
- **Persona / Buffin / OpenLark 头显客户端：** AVP 沟通/身份类标的包括 Zoom/Teams/Slack 原生空间窗、Persona Webcam（虚拟摄像头）、Persona Studio/Booth、Bezel 手机镜像等 [1][4]；对这三个自有客户端的启示不是直接变现，而是：① 统一接入 WhiteGlass/Cloud Crystal 设计基线（姊妹报告点子 2）；② OpenLark 可做「日历/未读空间 widget」与语音优先操作（App Functions），但只动本地表现层，不触碰账号与数据逻辑；③ Persona/Buffin 的化身/配对/设置页可借鉴 Museas/Explore POV 的「环境即界面」叙事做精致化；④ 三者作为 kit v0.3.0 已打包门面，其商店截图与演示视频应按点子 6 的素材工坊统一生产。
- **空间小游戏：** 用 `avp-design-porting.md` 点子 7 的三态 UI 模板批量起步；选题优先「房间感知 + 身体/手影 + 短局」（Cueva/Ping Pong Club 范式 [13]），定价测试 $2.99/¥12 买断与免费+IAP 两种；每个游戏都产出可传播的 MR 录屏作为分发资产。
- **组合策略：** 第一波（未来 2–6 周）用点子 2（测量）+ 点子 5（声景）+ 点子 6（素材工坊）三个 S/M 作品冲 PICO Space Program 12/19 节点与 Early Access；第二波（1–3 月）推点子 1（转换库）与点子 3（Widget 墙）形成品牌矩阵；第三波（季度级）做点子 4（Space Desk）与点子 7（文化内容）建立壁垒。所有作品共享 WhiteGlass 设计系统、`spacepro` CLI 编排与统一的社区/素材流水线。

---

## 待验证

1. **一手社区声音缺失：** 本次调研环境中 Reddit `.json`/搜索接口返回 HTML 挑战页、WebFetch 无法抓取 reddit.com，WebSearch 共享预算被并行 Agent 耗尽；用户真实推荐帖（r/VisionPro「what apps are worth paying for」类长帖）未一手读取。建议后续用 `ego-browser`/`ego-qa` 登录态或无头实例补采 r/VisionPro、r/PicoXR 高赞帖，并与本报告目录统计交叉验证。
2. **评分口径：** avp.directory 卡片与 iTunes API 的评分计数是 App Store 全平台（主要 iOS）聚合值，**不是 Vision Pro 端销量/评分**；Spatial Media Toolkit 官网「802 Vision Pro ratings / 4.7」为开发者自述【开发者】，未能在 Apple 官方页面独立复核；AVP 各 App 的真实下载量/收入无公开数据，appfigures/Sensor Tower 报告为付费墙，本报告未引用其具体估算数字。
3. **价格时效与区差：** 价格为 2026-12-04 美区 iTunes API 与目录快照；中国区 App Store 价格（如 Spatialify 国区 ¥?）未逐一用 `country=cn` 复核；Things 3 for Vision 价格在两份指南间不一致（Listicle 2026-10 核对为 **$29.99** 且称需 visionOS 27、独立 App [18]；Reality Atlas 2026-07 报 **$49.99** [25]），上架对标前应以美区 App Store 实时页面为准。**2026-12-04 事实核查已复核：** iTunes API（id6475688586，Cultured Code）与 avp.directory 卡片均显示 Things 3 for Vision 当前美区 **$29.99**、`minimumOsVersion=27.0`、2026-11-19 更新，与 Listicle 一致；Reality Atlas 的 $49.99 应为 2026-07 旧价或误报，引用按 $29.99 口径。
4. **PICO OS 6 第三方空间 Widget/常驻锚定 API：** 本报告点子 3 依赖 PICO 是否向第三方开放类似 WidgetKit 的常驻空间组件与跨重启锚定；需查 PICO 官方文档（`webspatial-docs`/PICO Developer）并在 Space Pro 真机验证；若不开放，退化为「WebSpatial 常驻 manifest 窗 + 用户手动摆位」方案。
5. **PICO 第三方录屏/系统捕获权限：** 点子 6 需验证 Android 16/PICO OS 6 上 MediaProjection、厂商录屏 API 与 PDC 投屏的能力边界（能否录制空间合成画面、音频路由、是否需前台服务/用户授权）；AVP 的 ReplayKit 限制 [9] 提示各平台对系统合成流均有管控。
6. **空间测量精度与深度 API：** PICO Space Pro 的 VST 相机/深度/平面检测对卷尺、面积、户型导出的实际精度（与 Tape Measure/AR Plan 3D 在 AVP+LiDAR 上的表现对比）需真机标定；Apple 现行规格页列有 LiDAR Scanner [26]，但初代 2024 机型传感器配置与第三方深度帧访问权限需另行核对（本仓库既有文档称原始 LiDAR 深度图对消费级 App 封锁）。
7. **空间媒体容器格式：** 端上转换产物在 PICO 相册/播放器/WebSpatial 中的最佳格式（SBS MP4、MV-HEVC 等价物、PICO 空间视频格式）与编码兼容性需实测；SM8850P 上深度模型（如 Depth Anything 轻量版/MiDaS tiny）的帧率、功耗与精度需跑基准（可结合 `SM8850P_OFFLINE_BENCHMARKS.md`）。
8. **Camo Studio 的 Vision Pro 原生形态：** Apple 2025 提名页将 Camo Studio 列为 Vision Pro App 提名 [11]，但 iTunes 元数据描述以 iPhone/iPad 采集为主 [8]；其 visionOS 版本是原生 App、兼容运行还是通用购买，需在真机 App Store 或 Reincubate 官网确认。
9. **PICO Store 品类价格基准：** 本报告引用的 PICO 付费实证仅两条（再度光年免费、AnExplorer 专业版 ¥99.90，HTTP 200 可访问，内容引自仓库 `OS6_APP_EXPLORATIONS.md`）[34][35]；建议后续直接批量抓取 store.picoxr.com 工具/影音/付费榜，建立中国区定价分布，与本报告美区价格带对照。
10. **2026 年度奖信息时效（2026-12-04 事实核查已闭环）：** 2026 App Store Awards 于 2026-12-03（美区）公布，Apple 官方 Newsroom 稿 `https://www.apple.com/au/newsroom/2026/12/apple-reveals-the-winners-of-the-2026-app-store-awards/`（AU 页日期 2026-12-04）已可访问，逐字确认 Vision Pro App 年度 Museas（Miguel Garcia Gonzalez）、游戏年度 Cueva de las Manos（Philipp Stollenmayer），共 45 个入围；iTunes API 另核 Cueva **$2.99**（id6777099953，2026-08-12 上架）、Museas 免费且要求 visionOS 27（id6496682427）、Ping Pong Club 免费（id6739363110，Vitalii Ampilogov）、Spatial Ops: Campaign Edition **$9.99**（id6742558471，Resolution Games，需 visionOS 26 + PSVR2 Sense），与 [12][13] 全部一致。
