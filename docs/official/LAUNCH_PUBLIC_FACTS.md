# PICO Space Pro 发布会公开事实清单（已逐条核对公开网页）

> 核验日期：2026-12-04。
> 收录范围：PICO Space Pro 硬件规格、PICO OS 6 开放能力、SDK/CLI/Agent 支持清单、PICO 互联扩展坞公开信息、开发者分发与政策入口、官方链接表。
> 核验方式：逐条打开 PICO 官网产品页/规格页/互联页、PICO 开发者站资源页与文档、npm 元数据、PICO 官方 GitHub 组织与仓库、PICO Space Program 官网、PICO 官方 B 站直播间与官方回放，以及人民邮电报、Road to VR、AIBase、The Ghost Howls 等公开报道交叉核对。
> 红线口径：本文件只写能在公开网页复核的事实，每条均附公开 URL；不收录任何内部文档链接、群聊信息、人员姓名、内部代号映射、未公开政策/库存/节奏、内测发放机制或个人信息。价格与功能以 PICO 官方最新页面为准。
> 来源缩写见文末「官方链接表」，正文表格「来源」列使用缩写；媒体交叉佐证链接在正文直接给出。

---

## 1. 发布信息与中国市场价格（公开）

PICO 于 2026 年 12 月 2 日在北京发布分体式空间计算头显 **PICO Space Pro**，官方定位为「全新智能空间计算机」，主题语 **Shape Your Space**；PICO 官方 B 站直播间（房间号 22057116，账号「PICO-VR官方」）直播了发布会，官方随后发布《PICO Space Pro 新品发布会回放》与官方品牌片。来源：[B站发布会直播间](https://live.bilibili.com/22057116)、[官方发布会回放 BV1d9krzvEfB](https://www.bilibili.com/video/BV1d9krzvEfB)、[官方品牌片 BV1Ry1kzGE7U](https://www.bilibili.com/video/BV1Ry1kzGE7U)、[人民邮电报 2026-12-03 报道](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)。

| 存储版本（均为 16 GB 内存） | 中国标准售价 | 首销期价格 | 来源 |
| --- | --- | --- | --- |
| 256 GB | 15,999 元 | 13,499 元 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)、[AIBase](https://news.aibase.com/news/32681)、[Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)、[官方直播](https://live.bilibili.com/22057116) |
| 512 GB | 17,499 元 | 14,999 元 | [Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)、[The Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)、[官方回放](https://www.bilibili.com/video/BV1d9krzvEfB) |

公开核实的销售口径：

- 发布会当日（12 月 2 日）17:00 起全渠道开售；首销促销期为前 5 天（12 月 2 日至 12 月 6 日），每天限量 1,000 台。来源：[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)、[AIBase](https://news.aibase.com/news/32681)、[The Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)、[官方直播](https://live.bilibili.com/22057116)。
- 首销期购买两个规格均赠送价值 888 元的配件礼包，包含 PICO 空间手柄、佩戴组件并加赠多款应用。来源：[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)。
- 线上渠道包括 PICO 官方商城（[mall.picoxr.com](https://mall.picoxr.com/cn/pc)）以及京东、天猫、抖音等电商平台（发布会公布渠道）；线下可通过[官方零售店查询页](https://www.picoxr.com/cn/support/offline-store)与[新品体验预约页](https://booking.picoxr.com)了解体验入口。来源：[官方商城](https://mall.picoxr.com/cn/pc)、[线下零售店](https://www.picoxr.com/cn/support/offline-store)、[体验预约](https://booking.picoxr.com)、[官方直播](https://live.bilibili.com/22057116)。
- 海外市场计划于 2027 年陆续发售，海外定价尚未公布。来源：[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)、[Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)、[The Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)。
- 发布会同期还发布了 Seedance Space 沉浸视频生成模型与 PICO Story 创作工具、PICO TV 沉浸观影能力等内容与服务，官网产品页有完整介绍：[PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro)。

---

## 2. 硬件规格表（以官网技术参数页为准）

下表除注明来源外，全部逐项核对自 PICO 官方技术参数页（[picoxr.com/cn/products/pico-space-pro/specs](https://www.picoxr.com/cn/products/pico-space-pro/specs)，2026-12-04 可正常访问）；产品页营销参数另注 [产品页](https://www.picoxr.com/cn/products/pico-space-pro)，媒体交叉来源随条标注。

| 类别 | 公开规格 | 来源 |
| --- | --- | --- |
| 形态架构 | 全新分体式架构：头显仅保留显示、光学、传感器与音频单元，芯片、存储、电池等放入外置主机（算力盒），两者以特制聚合光纤线连接 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)、[产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 处理器 | 骁龙®至尊空间计算处理器（Snapdragon Elite Spatial Processor），最新一代 3 nm 制程；CPU 为 2×4.6 GHz 超大核 + 6×3.62 GHz 性能核（公开新闻稿称第三代 Qualcomm Oryon 8 核 CPU、Adreno 840 GPU） | [产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html) |
| 自研协处理器 | PICO 首颗自研芯片 **PICO Luna**，负责空间感知，支持 13 路传感器低延时接入，透视端到端延迟小于 10 ms（从摄像头采集到画面显示） | [产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| Luna 感知构成 | DoF 摄像头 ×4、彩色透视摄像头 ×2、面部追踪 DoF 摄像头 ×2、眼动追踪摄像头 ×4、dToF 激光雷达/深度传感器 ×1，合计 13 路 | [产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 内存 | 16 GB LPDDR5X | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 存储 | 256 GB UFS 3.1 / 512 GB UFS 3.1 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 显示屏 | 2 × 1.35 英寸定制 Micro-OLED 显示屏，官方宣传「双眼 8K 级 Micro-OLED」 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)、[产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 分辨率 / 像素密度 | 单眼 3840 × 3552，3875 PPI；双眼合计约 2,700 万像素 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 刷新率 | 默认 90 Hz | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 清晰度 | 中心清晰度超过 45 PPD（产品页原文「中心清晰度超过 45 PPD」；公开新闻稿称平均约 40 PPD、中心 45 PPD） | [产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html) |
| 面板峰值亮度 | 发布会幻灯片公布屏幕峰值亮度 9,000 nit（官网规格页未列该项；公开报道 The Ghost Howls 亦记载 9000 nits 口径） | [The Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)、[官方直播](https://live.bilibili.com/22057116) |
| 光学方案 | 双片式曲面贴合 Pancake 光学镜片，采用高折射率 EP4500 树脂材料，减少鬼影；每台设备独立光学校准 | [产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 视场角 | 105° 水平 × 85° 垂直（双眼） | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 瞳距调节 | 58–72 mm，自动电动连续调节 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 眼动与对焦 | 实时眼动追踪驱动注视点计算显示（动态畸变补偿、色亮度补偿、色散矫正、动态注视点压缩/渲染/串流）；ETAF 眼动对焦透视 + 仿生变焦镜片（T-Lens），单次对焦响应 1 ms | [产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html) |
| 摄像头配置 | 6 个单色鱼眼摄像头（红外照明，用于 6DoF 定位）；1 个眼动对焦 RGB 摄像头；1 个 dToF 深度传感器；4 个红外眼动追踪摄像头（每只眼睛 2 个，红外照明） | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 追踪与感知 | 6DoF 自内向外定位追踪；高清彩色透视；dToF 深度感知与房间三维重建；眼动追踪与面部表情模拟 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)、[产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 交互方式 | 眼手交互（默认模式）、头手交互、Direct Touch；支持 PICO 手柄、PICO 体感追踪器、键鼠等外设 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)、[产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 手柄 | 2 支 6DoF 运动手柄（选配），配备宽频触觉反馈；首销期作为赠品礼包内容 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html) |
| 音频 | 立体声扬声器；4 个麦克风，支持空间音频录制 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 电池 | 7.76 V / 7000 mAh / 54.32 Wh；续航 2–2.5 小时，高负载下 1.5–2 小时（续航随使用方式与应用变化） | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 充电 | USB-C，最高支持 100 W 充电（标配 65 W 适配器），兼容 QC 4.0 / PD 3.1 / BC 1.2；约 2 小时充满，40 分钟充至 50%，65 分钟充至 80%；支持边用边充 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 无线网络 | Wi-Fi 6E/7，2 × 2 MIMO，三频段（2.4/5/6 GHz*），支持 Miracast 与 PCVR 串流；*6 GHz 频段使用需参考地区法规 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 分体连接线 | 特制聚合光纤线：100 Gbps 传输带宽（公开新闻稿称 10 条 10 Gbps 通道聚合），线径 4.2 mm，两端光电转换，链路传输时延小于 0.01 ms（< 10 微秒） | [产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html) |
| 重量 | 头显 264 克（不含线缆）；外置主机 390 克 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 机身材料 | 碳纤维 + 凯夫拉复合材料前盖（航空级材料、仿生网孔减重）；镁铝合金一体化中框 | [产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 佩戴舒适认证 | 经瑞士 SGS 人因测试验证，舒适佩戴可超 2 小时；SGS 佩戴舒适度认证得分 95，证书编号 SH-CERT260807324-01 | [产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 显示色彩与影音 | HDR10、95% DCI-P3、10-bit；支持 Dolby Vision、IMAX Enhanced 认证；端侧 AI 实时 2D 转 3D；支持 2D/3D/全景格式与 MV-HEVC 空间视频；支持本地、USB、NAS 片源 | [产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| 内容规模 | 平台积累 900+ 款 VR/MR 游戏及应用（官网产品页与官方品牌片简介均载） | [产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[官方品牌片](https://www.bilibili.com/video/BV1Ry1kzGE7U) |
| 包装清单（摘要） | 头显 + 专用连接线、主机、遮光罩、备用大号额垫泡棉、额垫支架、顶绑带、适配器、充电线、清洁布、快速入门指南、用户手册、安全与保修指南；后绑带、小号额垫泡棉、前壳保护罩已预装；地区差异以实物为准 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |

官方配件（产品页配件区列出，名称与合作关系可公开核对）：PICO 互联扩展坞、PICO Smartype 折叠键盘（带触控板、20+ 触控板手势、虚拟扩展按键区、一体折叠、可同时连接平板/电脑/手机、一键唤起豆包）、蔡司磁吸光学插片（PICO 与官方光学插片合作伙伴蔡司光学联合定制）、PICO 手柄、PICO 体感追踪器、PICO Space Pro 便携包、PICO 佩戴组件。来源：[产品页](https://www.picoxr.com/cn/products/pico-space-pro)；蔡司插片京东商品页见产品页配件链接 [item.jd.com/10238802000353.html](https://item.jd.com/10238802000353.html)。

---

## 3. PICO OS 6 与系统开放能力

以下能力均来自 PICO 官方产品页、PICO 开发者站与 PICO 互联官网公开文案，或官方发布会直播/回放的公开演示。

- **系统版本**：PICO Space Pro 搭载全新 PICO OS 6（官方品牌片简介明确「搭载全新 PICO OS 6、云晶美学、接入豆包 AI 助手」）；PICO 互联 Space Pro 专用桌面端 20.6.7 要求 **PICO OS V6.3.0 及以上**。来源：[官方品牌片](https://www.bilibili.com/video/BV1Ry1kzGE7U)、[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)。
- **PICO 空间引擎（PICO Spatial Engine）**：统一掌控多个应用的像素渲染、2D/3D 渲染与空间合成，实时动态分配 CPU 和 GPU 资源，确保多个 2D 与 3D 应用在同一空间和谐并行；开发者站将其列为核心技术并提供 [PICO OS 6 概览文档](https://developer.picoxr.com/document/discover/pico-os-6-overview/)。来源：[产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[开发者站](https://developer.picoxr.com/document/discover/pico-os-6-overview/)。
- **空间多任务与窗口**：工作空间支持浏览器、应用多开，多窗口位置、尺寸自由调整；开发者文档提供 Window / Stage 空间容器、Shared Space 与 Full Space 两种空间模式、SpatialCore（容器、ECS、物理、动画、空间音频）等体系。来源：[产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[Spatial SDK 文档](https://developer.picoxr.com/document/spatial-sdk/)、[空间容器文档](https://developer.picoxr.com/document/spatial-sdk/learn-about-spatial-containers-and-space-states/)。
- **Cloud Crystal（云晶）设计语言**：界面视觉结合真实环境变化而变化，可随室内光线调整质感、亮度与色温；开发者站提供 PICO Spatial UI 组件库与 Cloud Crystal 设计规范。来源：[产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[Spatial UI 文档](https://developer.picoxr.com/document/spatial-ui/)。
- **豆包空间助手**：「豆包豆包」语音唤醒，助手以可拖动悬浮球出现；基于 SeedRealtime 原生音视频全双工大模型，具备实时视觉理解能力，可结合眼前画面回答问题；官方称已支持 300+ 条快捷控制指令，覆盖 PICO OS 系统功能与第一方应用（一条语音可同时调整沉浸度、屏幕大小、音量等）。来源：[产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)。
- **眼动/透视开放能力**：眼动追踪、dToF 深度、彩色透视、面部追踪、手势与控制器输入均通过 Spatial SDK / OpenXR 开放给开发者（含眼动追踪、手部追踪、平面检测、空间网格、持久锚点、空间音频、SpatialML 端侧 AI 等 API 文档与样例）。来源：[Spatial SDK 文档](https://developer.picoxr.com/document/spatial-sdk/)、[Pico-Developer GitHub 组织](https://github.com/Pico-Developer)。
- **开放应用形态**：开发者站与官方 FAQ 公开列出的开发路线包括原生空间应用（PICO Spatial SDK，Kotlin + Android Studio / Jetpack Compose）、Android 应用、OpenXR 应用、WebXR / PWA（基于 Chromium 的默认浏览器与 Web App Runtime，支持 WebSpatial）、PC 串流（PICO 互联 / SteamVR）；发布会 Vibe Coding 环节还介绍了 **Linux 子系统**（端侧运行环境）与 **Agent Runtime**（让 AI 代理调用系统能力），并演示用自然语言与手势描述生成空间游戏。来源：[PICO Space Pro & PICO OS 6 常见问题（中文）](https://developer.picoxr.com/zh/document/discover/faqs-for-project-swan-and-pico-os-6/)、[开发者资源页](https://developer.picoxr.com/resources/)、[官方发布会回放](https://www.bilibili.com/video/BV1d9krzvEfB)。
- **Web 空间化路线**：PICO 平台提供基于 Chromium 的默认浏览器和 Web App Runtime，支持 PWA 与 WebXR API；Web 应用可在浏览器即开即用，也可安装为独立应用并上架 PICO 商店；PICO OS 6 的 Web App Runtime 内置 WebSpatial 运行时，官方文档见 [WebSpatial](https://developer.picoxr.com/document/web/webspatial/)，开源 SDK 见 [webspatial/webspatial-sdk（MIT）](https://github.com/webspatial/webspatial-sdk)。来源：[开发者 FAQ 中文页](https://developer.picoxr.com/zh/document/discover/faqs-for-project-swan-and-pico-os-6/)、[Web 文档入口](https://developer.picoxr.com/document/web/)、[WebSpatial GitHub](https://github.com/webspatial/webspatial-sdk)。
- **PICO 互联多屏办公**：PICO 互联桌面端支持最多 3 个电脑桌面模拟屏、PC 键鼠双端控制与鼠标跨屏流转、键盘自动透出，连接方式含无线、有线与 DP 直连；兼容 Windows 与 macOS，并兼容 WPS、飞书等主流办公应用（部分第三方 Android 应用通过应用宝提供）。来源：[PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect)、[产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)。

---

## 4. SDK / CLI / Agent 支持清单

### 4.1 PICO CLI（官方 AI 开发工具链）

- 官方 npm 包：**`@picoxr/pico-cli`**，npm 最新版本 **1.0.0**（发布时间 2026-12-02），可执行命令为 `pico-cli`，包描述为「AI toolchain and multi-agent orchestration framework for spatial computing」，npm 元数据要求 Node.js `>=20`。来源：[npm @picoxr/pico-cli](https://www.npmjs.com/package/@picoxr/pico-cli)（经 npm registry 元数据核对）。
- 官方资源页定位原文（页面 meta 描述）：「PICO CLI is an AI development tool for developers. It gives Claude, Codex and other agents commands, skills and a knowledge base. One command to set up, then build XR spatial apps in natural language.」中文页对应 [developer.picoxr.com/zh/resources](https://developer.picoxr.com/zh/resources/)。来源：[PICO 开发者资源页](https://developer.picoxr.com/resources/)。
- 安装命令：`npm install -g @picoxr/pico-cli`（PICO Space Program 官网与官方插件仓库 README 均给出该命令）；官方资源页说明兼容 **macOS、Windows、Linux**，需要 **Node.js 18 或更高版本**，安装后重启 AI Agent（官方插件安装指南要求 Node.js 20+）。来源：[资源页](https://developer.picoxr.com/resources/)、[PICO Space Program 官网](https://spaceprogram-cn.picoxr.com/)、[PICO-Intelligent-Plugins README](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)。
- 核心流程：`pico-cli setup` 为用户级配置（安装 Agent 插件、知识库与托管工具，支持 `--agent-tool`、`--region cn|row|us` 等参数）；`pico-cli project configure --platform spatial|unity` 按项目安装平台资源；CLI 支持项目创建、构建、校验、打包、设备/模拟器操作、文件管理与上传，官方中文文案为「打包、校验、上传，一键分发到 PICO Store 与 Vibe Lab」。来源：[CLI 快速开始](https://developer.picoxr.com/document/pico-cli/quickstart-common/)、[命令参考](https://developer.picoxr.com/document/pico-cli/command-reference/)、[更新日志](https://developer.picoxr.com/document/pico-cli/release-notes/)、[资源页](https://developer.picoxr.com/resources/)。
- 官方 Agent 插件市场：[Pico-Developer/PICO-Intelligent-Plugins](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)（Apache-2.0，2026-12-02 有更新），是插件市场容器，内含 `pico-general-agentic-tools`（用户级入口，含 `pico-dev-knowledge`、`pico-spatial-editor`、`unity-mcp` 等 MCP 服务与通用 Skills）、`pico-spatial-agentic-tools`（PICO OS 空间开发 Skills）、`pico-unity-agentic-tools`（Unity 开发 Skills）。

### 4.2 Agent 宿主支持名单

- **发布会公开幻灯片展示的 11 个主流 Agent**：Claude Code、Codex、TRAE、Antigravity CLI、Cursor、GitHub Copilot、OpenCode V2、Grok CLI、CodeBuddy Code、Qoder CLI、豆包工作。来源：[官方发布会直播](https://live.bilibili.com/22057116)、[官方发布会回放](https://www.bilibili.com/video/BV1d9krzvEfB)；其中 Claude Code、Codex、Trae、Antigravity、Cursor、GitHub Copilot、OpenCode、Grok、CodeBuddy、Qoder 的名称亦出现在开发者站资源页/FAQ 的「Supported Agents」文案与多语言名称表中（[资源页](https://developer.picoxr.com/resources/)、[FAQ](https://developer.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/)）；[PICO Space Program 官网](https://spaceprogram-cn.picoxr.com/)在 CLI 安装指引中明确写出支持 Claude Code、OpenAI Codex、Cursor、Trae、GitHub Copilot。
- **官方 CLI 插件仓库当前安装指南列出的 13 个可配置 Agent 宿主**（含 `--agent-tool` 标识与所需 CLI）：Claude Code（`claude-code`）、Cursor（`cursor`）、Codex（`codex`）、GitHub Copilot（`copilot`）、Trae CLI（`traecli`）、OpenCode V2（`opencode2`）、CodeBuddy Code（`codebuddy`）、Qwen Code（`qwen-code`）、Qoder CLI（`qoder`）、Antigravity CLI（`antigravity`）、Grok CLI（`grok`）、DeepSeek Harness（`deepseek-harness`）、Kimi Code（`kimi-code`）。来源：[PICO-Intelligent-Plugins 官方 README](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)。
- 发布会现场演示了用中文自然语言指令（如把唱片封面挂成一面墙、点哪张播放哪张）由 Agent 展开处理步骤并输出可交互空间应用；PICO 官方定位为「用 AI 开发空间应用」（开发者专题页标题 *PICO Developer: Use AI to develop spatial apps*，[developer.picoxr.com/pico-os-6](https://developer.picoxr.com/pico-os-6/)）。

### 4.3 SDK 与工具链清单（官方资源页与 GitHub 实测）

| 类别 | 名称 / 版本（2026-12-04 官网当前列出） | 公开入口 |
| --- | --- | --- |
| 原生空间 SDK | PICO Spatial SDK（基于 Android/Kotlin；Spatial UI 基于 Jetpack Compose；含 SpatialCore、SensePack、InteractionKit、SpatialML、Cloud Crystal 组件） | [Spatial SDK 文档](https://developer.picoxr.com/document/spatial-sdk/)、[Release Notes](https://developer.picoxr.com/document/spatial-sdk/release-notes/)、[PICO-Spatial-SDK-Samples](https://github.com/Pico-Developer/PICO-Spatial-SDK-Samples) |
| Spatial SDK 样例 | WelcomeSpace、Animation、Physics、SpatialVideo、SpatialAudio、SpatialMesh、SpatialML、SpatialUI 等官方样例仓库 | [Pico-Developer GitHub 组织](https://github.com/Pico-Developer) |
| Unity 空间插件 | PICO Spatial Plugin v6.3.0（Unity；中国区 `PICOSpatial(CN)-v6.3.0-release.zip`、全球区 `PICOSpatial(Global)-v6.3.0-release.zip`，下载链接在资源页） | [资源页下载区](https://developer.picoxr.com/resources/)、[PICO-Unity-SDK](https://github.com/Pico-Developer/PICO-Unity-SDK) |
| Unity 旧版 SDK | PICO Unity Integration SDK（面向 PICO 4 / Neo3 等旧机型） | [PICO-Unity-Integration-SDK](https://github.com/Pico-Developer/PICO-Unity-Integration-SDK) |
| Unity OpenXR | PICO Unity OpenXR SDK | [PICO-Unity-OpenXR-SDK](https://github.com/Pico-Developer/PICO-Unity-OpenXR-SDK)、[OpenXR Mobile SDK 文档](https://developer.picoxr.com/document/native/openxr-mobile-sdk-overview/) |
| Unreal | PICO Unreal Integration SDK 与 Unreal 文档（含 BasicSample-Unreal、SpatialAudioSample-Unreal 等） | [PICO-Unreal-Integration-SDK](https://github.com/Pico-Developer/PICO-Unreal-Integration-SDK)、[Unreal 文档入口](https://developer.picoxr.com/document/unreal-swan/) |
| OpenXR / 标准 | 官方称对 PICO Spatial、OpenXR、Web 与主流 3D 引擎提供完整支持；Godot 等可经 OpenXR 接入 | [OpenXR 文档](https://developer.picoxr.com/document/native/openxr-mobile-sdk-overview/)、[awesome-webxr-development](https://github.com/Pico-Developer/awesome-webxr-development) |
| Web / WebSpatial | PICO Web 文档、WebSpatial 官方文档与开源 SDK（MIT） | [WebSpatial 文档](https://developer.picoxr.com/document/web/webspatial/)、[webspatial-sdk](https://github.com/webspatial/webspatial-sdk) |
| 模拟器 | PICO Emulator v6.3.0（2026-12-02 构建，提供 macOS / Windows 包，可在 PC/Mac 上模拟 PICO OS 6，无需头显；另有 macOS 0.8.3 包） | [资源页](https://developer.picoxr.com/resources/) |
| 3D 场景编辑器 | PICO Spatial Editor v6.3.8（2026-12-01 构建，macOS / Windows） | [资源页](https://developer.picoxr.com/resources/)、[编辑器文档](https://developer.picoxr.com/document/pico-cli/spatial-editor/) |
| 开发者中心 | PICO Developer Center v1.5.1（Windows 与 macOS Intel/Apple Silicon；设备管理、文件管理、应用上传、性能检测、ADB） | [资源页](https://developer.picoxr.com/resources/) |
| 调试/性能工具 | PICO Spatial Profiler、RenderDoc for PICO、触觉编辑器、Scene Inspector、XR Profiling Toolkit、PICO Splat（Beta）等 | [资源页](https://developer.picoxr.com/resources/)、[XR-Profiling-Toolkit](https://github.com/Pico-Developer/XR-Profiling-Toolkit) |
| 头像体系 | PICO Avatar SDK（Unity）与 Avatar 资产平台 / Avatar Uploader | [PICO-Avatar-SDK-Unity](https://github.com/Pico-Developer/PICO-Avatar-SDK-Unity) |
| AI / MCP 扩展 | PICO-Intelligent-Plugins（Skills + MCP）、Unity-MCP-Extensions、TRAE-Editor-Unity、pySpatialML 等 | [PICO-Intelligent-Plugins](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)、[Unity-MCP-Extensions](https://github.com/Pico-Developer/Unity-MCP-Extensions)、[TRAE-Editor-Unity](https://github.com/Pico-Developer/TRAE-Editor-Unity)、[pySpatialML](https://github.com/Pico-Developer/pySpatialML) |
| 平台服务 | 账号与 Auth、好友、Matchmaking 房间匹配、排行榜、IAP（支付）、订阅/DLC、Avatar 等平台能力（见开发者文档） | [开发者文档总入口](https://developer.picoxr.com/document/) |

---

## 5. PICO 互联与 PICO 互联扩展坞（公开信息）

### 5.1 PICO 互联（PC/Mac 客户端，官网公开）

来源：[PICO 互联官网页](https://www.picoxr.com/cn/software/pico-connect)（2026-12-04 核对）。

- 定位：在 PICO OS 中无缝接入电脑与游戏设备，支持多屏协同、键鼠流转与高画质 PCVR；提供 Windows 与 macOS 桌面端下载。
- **Space Pro 专用版本 20.6.7**（发布日期 2026-12-02）更新说明原文要点：支持使用电脑键鼠控制头显；支持 4K 虚拟显示屏；支持通过 DP 直连将头显用作外接显示器；支持最高 600 Mbps 无线串流码率；支持 PICOXR 运行时；支持自动调节码率。
- PICO 4 系列 / Neo 3 对应版本为 10.6.7（2026-12-02），要求 PICO OS V5.11.2 及以上，部分官网功能不支持。
- 空间办公：开机自动发现电脑并开启键鼠控制；**支持最多开启三个电脑桌面模拟屏**；互联后可直接用电脑键鼠控制 PICO OS 应用，鼠标指针可在电脑桌面与头显系统间穿梭。
- PCVR 性能口径（官网页面）：单目最高渲染分辨率 5K；无线最高码率 600 Mbps；有线最高码率 1000 Mbps；无线网络标注 Wi-Fi 7；产品页另载支持动态注视点串流。
- PC 系统要求（Space Pro 版）：Windows 10 22H2 及以上；Intel Core i5-4590 / AMD FX-8350 或更高；8 GB 以上内存；NVIDIA GTX 1060 6 GB / AMD RX 480 或同等及以上显卡；macOS 提供通用包。

### 5.2 DP 直连与公测入口（官网公开）

- 产品页设有「DP 直连 PCVR（Beta）」卡片：减少传统串流编解码的画质损失与延迟；「DP 直连大屏游戏」支持连接电脑、游戏主机、掌机，**最高接收 4K 90 Hz 信号，支持 P3 广色域、10-bit 色深及 HDR10**，卡片提供「提前报名体验」入口。来源：[产品页](https://www.picoxr.com/cn/products/pico-space-pro)。
- PICO 互联页设有「DisplayPort 支持（公测中）」区块：通过转接器连接游戏主机、掌机、电视棒等外接设备，或畅玩 DP-PCVR 游戏；页面提供「查看线材推荐」与「报名 DP-PCVR 公测」两个公开入口（报名按钮位于 [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect) 页面内）。
- 官方[线材推荐页](https://www.picoxr.com/cn/software/pico-connect/wire)公开了外接设备接线方案：HDMI 转 Type-C 转接器适用于 Xbox、PlayStation、电视盒等 HDMI 设备（另配 HDMI 连接线与 Type-C 供电线，头戴与转接器之间须使用全功能或雷电协议 Type-C 连接线）；Switch 连接线适用于 Nintendo Switch；C2C 连接线适用于 Steam Deck、PC 掌机等设备；页面给出京东/天猫/拼多多线材购买推荐链接。

### 5.3 PICO 互联扩展坞（官方配件）

来源：[产品页配件与 DP 区块](https://www.picoxr.com/cn/products/pico-space-pro)、[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)、[人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)、[官方发布会回放](https://www.bilibili.com/video/BV1d9krzvEfB)。

- 官方名称为 **PICO 互联扩展坞**，定位「稳定串流，畅享沉浸体验」，在产品页配件区列出。
- **3 路视频输入**：电脑接 DP、游戏主机接 HDMI、掌机接 USB-C；按一下实体键即可切换画面，不用反复拔线（产品页原文）。
- 有线串流的同时，可以为 PICO 主机（算力盒）充电；公开新闻稿称其可把电脑、游戏主机和支持视频输出的掌机画面变成 4K 空间大屏。
- 视频规格与 DP 直连一致：最高 4K 90 Hz、P3 广色域、10-bit、HDR10。
- 发布会上官方公布该扩展坞**预计 2027 年初发货**；截至 2026-12-04，PICO 官网产品页尚未公布扩展坞价格、独立规格页、接口版本与供电功率，以官方后续公布为准。
- 本文件不收录任何非公开的样品/内测发放安排；普通第三方扩展坞因视频信号方向与规格兼容性问题不能直接替代官方坞的说法仅见于用户社区讨论，未作为官方规格写入。

---

## 6. 开发者分发与政策入口

### 6.1 开发者平台与上架流程

- 全球开发者平台：[https://developer.picoxr.com/](https://developer.picoxr.com/)；中国大陆开发者平台：[https://developer-cn.picoxr.com/](https://developer-cn.picoxr.com/)；开发者控制台（Developer Console）：[https://developer.picoxr.com/newconsole/](https://developer.picoxr.com/newconsole/)。
- 公开的自助上架路径（分发文档）：注册开发者账号 → 创建组织并完成资质信息 → 创建应用获取 APPID → 选择分发渠道（PICO Store 消费者商店 / 企业商店 / 测试渠道）→ 上传构建并填写应用信息 → 提交审核 → 通过后发布。来源：[应用分发总览](https://developer.picoxr.com/document/distribute/app-distribution-overview/)、[注册开发者账号](https://developer.picoxr.com/document/distribute/create-a-developer-account/)。
- 审核与材料政策入口：[应用审核概览](https://developer.picoxr.com/document/distribute/app-review-overview/)、[发布前准备](https://developer.picoxr.com/document/distribute/)（文档站「分发」栏目）、[Early Access 应用指南](https://developer.picoxr.com/document/distribute/early-access-app/)；官方博客说明 PICO Store Early Access 新流程（[PICO Store Early Access 公告](https://developer.picoxr.com/blog/en_pico-store-early-access/)）。
- 分发落地页：[developer.picoxr.com/distribute](https://developer.picoxr.com/distribute/)，含 **PICO Store** 与 **Vibe Lab** 两个渠道锚点；PICO Store 入口为 [store.picoxr.com](https://store.picoxr.com/cn/)。
- **Vibe Lab** 是面向 AI/vibe-coded 创意应用的新创作者平台：每个提交按五个维度评分并给出改进建议，高潜力作品可获得额外资源与激励；PICO CLI 支持一键分发到 PICO Store 与 Vibe Lab，专门指南见 [向 Vibe Lab 发布](https://developer.picoxr.com/document/distribute/upload-to-vibelab/)。
- 政策与合规入口：[隐私政策](https://www.picoxr.com/cn/legal/privacy-policy)、[使用条款](https://www.picoxr.com/cn/legal/terms-of-service)、[安全中心 / 安全与隐私](https://www.picoxr.com/cn/safety-center/security-privacy)、开发者站 Safety Policies 与 Camera and spatial data permissions 等安全文档（[开发者文档总入口](https://developer.picoxr.com/document/)）。
- 支持与社区：开发者支持工单（Freshdesk）[picodevsupport.freshdesk.com](https://picodevsupport.freshdesk.com/zh-CN/support/tickets/new)、[中国开发者支持页](https://developer-cn.picoxr.com/support/)、[PICO 开发者社区](https://community.picoxr.com/)。

### 6.2 PICO Space Program 2026（官方开发者活动）

来源：[PICO Space Program 2026 官网](https://spaceprogram-cn.picoxr.com/)（2026-12-04 完整核对）与[官方规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)。

- 活动全称 **PICO Space Program 2026**，中文主题「让想法进入空间」，由 PICO Developer Community 主办；官网推荐使用 `npm install -g @picoxr/pico-cli` 与 AI Agent 进行开发。
- 三个赛道：① Spatial 空间应用创作（Android Kotlin Compose + PICO Spatial SDK）；② Unity 空间应用创作（PICO Unity SDK Spatial）；③ 沉浸内容创作（Unity / Unreal + OpenXR SDK）。
- 总奖金池及硬件福利 **￥462,400+**，含各赛道现金奖、PICO Space Pro 设备赠予与 PICO 开发者周边；奖项含最佳 PICO Spatial 空间应用（￥60,000）、最佳 Unity 空间应用（￥20,000）、最佳沉浸内容创作（￥20,000）、优秀 PICO Spatial 空间应用（￥10,000）、最佳创意创作者（￥10,000，学生团队优先）。
- 关键时间（2026 年）：10 月 29 日报名启动；11 月 25 日 09:00 作品提交通道开放；**12 月 19 日 09:00 报名与作品提交同时截止**并锁定评审版本；12 月 19–23 日评审初筛；12 月 24 日公布决赛入围名单；12 月 26 日北京决赛路演。
- 参赛与提交：面向开发者、设计师、产品经理与学生，不要求自有设备（可先用模拟器开发）；每队含组长最多 4 人；所有项目必须关联 GitHub 仓库（`https://github.com/{用户名}/{仓库名}`），提交作品链接与说明文档，截止前可多次更新；私有仓库需按规则提供 Deploy Key；评分维度为创新 25、界面视觉 15、交互体验 15、功能设计 25、完成度 10、路演表现 10；开源与可二次开发在完成度评分中加分。
- 官方中国区博客公告：[PICO Space Program CN is now live](https://developer-cn.picoxr.com/en/blog/pico-space-program-CN-is-now-live/)。

### 6.3 开源与代码入口

- PICO 官方 GitHub 组织：[https://github.com/Pico-Developer](https://github.com/Pico-Developer)（含 Spatial SDK 样例、Unity/Unreal/OpenXR SDK、Avatar SDK、模拟器组件、Profiler、3DGS、机器人遥操 XRoboToolkit 等 60+ 公开仓库）。
- 官方 AI Agent 插件市场：[PICO-Intelligent-Plugins](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)（Apache-2.0）。
- WebSpatial 开源 SDK：[webspatial/webspatial-sdk](https://github.com/webspatial/webspatial-sdk)（MIT）。
- PICO CLI npm 包：[@picoxr/pico-cli](https://www.npmjs.com/package/@picoxr/pico-cli)。

---

## 7. 官方链接表（均为公开 URL，2026-12-04 核验可访问）

### 7.1 产品、规格与购买

| 用途 | URL |
| --- | --- |
| PICO Space Pro 中国产品页 | https://www.picoxr.com/cn/products/pico-space-pro |
| PICO Space Pro 中国技术参数页 | https://www.picoxr.com/cn/products/pico-space-pro/specs |
| PICO Space Pro 全球产品页 | https://www.picoxr.com/products/pico-space-pro |
| PICO 官方商城 | https://mall.picoxr.com/cn/pc |
| PICO 应用商店 | https://store.picoxr.com/cn/ |
| 新品体验预约 | https://booking.picoxr.com |
| 线下零售店查询 | https://www.picoxr.com/cn/support/offline-store |
| 隐私政策 | https://www.picoxr.com/cn/legal/privacy-policy |
| 使用条款 | https://www.picoxr.com/cn/legal/terms-of-service |
| 安全中心 / 安全与隐私 | https://www.picoxr.com/cn/safety-center/security-privacy |
| 官方客服热线（页脚公开） | 400-1006-822（周一至周日 9:00–21:00） |

### 7.2 PICO 互联与配件

| 用途 | URL |
| --- | --- |
| PICO 互联桌面端下载与 DP 公测入口 | https://www.picoxr.com/cn/software/pico-connect |
| DP 外接设备线材推荐 | https://www.picoxr.com/cn/software/pico-connect/wire |
| 蔡司磁吸光学插片京东商品页（产品页配件链接） | https://item.jd.com/10238802000353.html |

### 7.3 开发者平台、文档与工具

| 用途 | URL |
| --- | --- |
| PICO Developer 全球站 | https://developer.picoxr.com/ |
| PICO 开发者平台中国站 | https://developer-cn.picoxr.com/ |
| Developer Console | https://developer.picoxr.com/newconsole/ |
| PICO Space Pro & PICO OS 6 FAQ（英文） | https://developer.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/ |
| PICO Space Pro & PICO OS 6 常见问题（中文） | https://developer.picoxr.com/zh/document/discover/faqs-for-project-swan-and-pico-os-6/ |
| PICO OS 6 概览 | https://developer.picoxr.com/document/discover/pico-os-6-overview/ |
| PICO OS 6 开发者专题 | https://developer.picoxr.com/pico-os-6/ |
| 开发资源 / PICO CLI 页（英文） | https://developer.picoxr.com/resources/ |
| 开发资源 / PICO CLI 页（中文） | https://developer.picoxr.com/zh/resources/ |
| PICO CLI 快速开始 | https://developer.picoxr.com/document/pico-cli/quickstart-common/ |
| PICO CLI 命令参考 | https://developer.picoxr.com/document/pico-cli/command-reference/ |
| PICO CLI 更新日志 | https://developer.picoxr.com/document/pico-cli/release-notes/ |
| PICO Spatial SDK 文档 | https://developer.picoxr.com/document/spatial-sdk/ |
| Spatial SDK 更新日志 | https://developer.picoxr.com/document/spatial-sdk/release-notes/ |
| PICO Spatial UI | https://developer.picoxr.com/document/spatial-ui/ |
| Web / WebSpatial 文档 | https://developer.picoxr.com/document/web/webspatial/ |
| OpenXR Mobile SDK 文档 | https://developer.picoxr.com/document/native/openxr-mobile-sdk-overview/ |
| Unreal 文档入口 | https://developer.picoxr.com/document/unreal-swan/ |
| 分发落地页（PICO Store / Vibe Lab） | https://developer.picoxr.com/distribute/ |
| 应用分发总览 | https://developer.picoxr.com/document/distribute/app-distribution-overview/ |
| 注册开发者账号 | https://developer.picoxr.com/document/distribute/create-a-developer-account/ |
| 应用审核概览 | https://developer.picoxr.com/document/distribute/app-review-overview/ |
| 发布到 Vibe Lab 指南 | https://developer.picoxr.com/document/distribute/upload-to-vibelab/ |
| Early Access 应用指南 | https://developer.picoxr.com/document/distribute/early-access-app/ |
| PICO Store Early Access 公告博客 | https://developer.picoxr.com/blog/en_pico-store-early-access/ |
| 开发者支持工单（Freshdesk） | https://picodevsupport.freshdesk.com/zh-CN/support/tickets/new |
| 中国开发者支持 | https://developer-cn.picoxr.com/support/ |
| 开发者社区 | https://community.picoxr.com/ |
| npm：@picoxr/pico-cli | https://www.npmjs.com/package/@picoxr/pico-cli |
| GitHub：Pico-Developer 组织 | https://github.com/Pico-Developer |
| GitHub：PICO-Intelligent-Plugins（Agent 插件） | https://github.com/Pico-Developer/PICO-Intelligent-Plugins |
| GitHub：PICO-Spatial-SDK-Samples | https://github.com/Pico-Developer/PICO-Spatial-SDK-Samples |
| GitHub：PICO-Unity-SDK | https://github.com/Pico-Developer/PICO-Unity-SDK |
| GitHub：PICO-Unity-Integration-SDK | https://github.com/Pico-Developer/PICO-Unity-Integration-SDK |
| GitHub：PICO-Unity-OpenXR-SDK | https://github.com/Pico-Developer/PICO-Unity-OpenXR-SDK |
| GitHub：PICO-Unreal-Integration-SDK | https://github.com/Pico-Developer/PICO-Unreal-Integration-SDK |
| GitHub：PICO-Avatar-SDK-Unity | https://github.com/Pico-Developer/PICO-Avatar-SDK-Unity |
| GitHub：webspatial/webspatial-sdk | https://github.com/webspatial/webspatial-sdk |
| PICO Space Program 2026 官网 | https://spaceprogram-cn.picoxr.com/ |
| PICO Space Program 规则 PDF | https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf |
| Space Program 中国上线公告（开发者博客） | https://developer-cn.picoxr.com/en/blog/pico-space-program-CN-is-now-live/ |

### 7.4 官方直播与视频

| 用途 | URL |
| --- | --- |
| B 站官方发布会直播间（PICO-VR官方，房间 22057116） | https://live.bilibili.com/22057116 |
| 官方《PICO Space Pro 新品发布会回放》 | https://www.bilibili.com/video/BV1d9krzvEfB |
| 官方品牌片《PICO Space Pro｜开启全新空间体验》 | https://www.bilibili.com/video/BV1Ry1kzGE7U |
| 官方 B 站账号（PICO-VR官方，UID 396895652） | https://space.bilibili.com/396895652/ |

### 7.5 公开报道交叉佐证（非 PICO 官方，用于价格与规格交叉核对）

| 来源 | URL | 核对用途 |
| --- | --- | --- |
| 人民邮电报 / 中国信息产业网（工信部主管行业报，2026-12-03） | https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html | 发布信息、256 GB 价格与首销价、前五日每日 1,000 台、888 元礼包、17 点开售、扩展坞三路输入、海外 2027 |
| Road to VR（2026-12-02，Scott Hayden） | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ | 两档标准价 15,999/17,499 元、完整规格表、海外 2027 |
| AIBase（2026-12-03） | https://news.aibase.com/news/32681 | 256 GB 标准/首销价、前五日限量、SteamVR 与 NAS |
| The Ghost Howls（2026-12-02） | https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/ | 两档首销促销与前 5 天/每日 1,000 台条件、9000 nit、OS 6/Cloud Crystal/豆包、Agent 生态、Connect Dock |

---

## 8. 资料边界

- 本文件仅收录上述六个主题范围内、在 2026-12-04 可经公开网页复核的事实；发布会中的行业客户案例、内容合作细节、成本/周期等演讲口径、社区实测与缺陷反馈、配件单独定价、扩展坞价格与确切上市日期等，未在官方公开页面取得一致记载的，均未写入。
- 官网页面内容可能随产品与软件更新调整；引用时请以 PICO 官方页面最新内容为准。
- 本文件不包含任何非公开资料、内部系统链接、群聊或文档标识、人员姓名与个人信息。
