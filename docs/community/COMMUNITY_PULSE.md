# 早期用户社区脉搏 · PICO Space Pro 首发窗口

> 文档性质：基于发布前后多个**早期用户社区与开发者社区**讨论的只读汇总，经去标识化改写而成的「社区脉搏」报告，供本开源套件（`pico-space-pro-kit`）确定文档、工具与路线图优先级使用。
>
> 观察窗口：2026-07（官方开发者活动与 CLI 工具链演进）至 2026-12-04；讨论密度最高的区间为 **2026-12-02 发布会与首销日至 12-04**。
>
> 脱敏与红线：全文不出现任何个人姓名、群名/群号、消息标识、内部链接、内部商业政策（员工渠道、补贴、报销、内部支付、库存与履约口径）、内部代号与未公开计划；所有发言均改写为群体现象与通用场景。产品规格、价格、赛事与配件节奏一律以 PICO 官方页面为准。
>
> 证据标签：**【官方公开】** 可在官网/官方文档/公开直播复核；**【仓库实测】** 本仓库在零售量产设备上的真机记录；**【社区共识】** 多个社区、多位用户反复出现的反馈；**【单点反馈】** 个别用户报告、尚待复现。
>
> 姊妹文档：
> - [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) — 结构化《早期用户使用主题与常见疑问》工程版 FAQ（含逐条排障步骤与自查清单）；
> - [`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) — 101 条发布会公开事实清单，每条附公开 URL（规格、价格、SDK/CLI、官方链接表）；
> - [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) — 真机缺陷与避坑登记册。

## 目录

1. [脉搏速览：十条核心判断](#1-脉搏速览十条核心判断)
2. [主题热度地图](#2-主题热度地图)
3. [惊叹点：社区情绪峰值（泛化叙事）](#3-惊叹点社区情绪峰值泛化叙事)
4. [高频 FAQ（只保留公开可答）](#4-高频-faq只保留公开可答)
5. [常见痛点 × 本仓库应对与文档链接](#5-常见痛点--本仓库应对与文档链接)
6. [愿望清单](#6-愿望清单)
7. [我们的路线图建议](#7-我们的路线图建议)
8. [仍待官方或真机验证的开放问题](#8-仍待官方或真机验证的开放问题)
9. [方法、证据分级与边界](#9-方法证据分级与边界)
10. [相关文档导航](#10-相关文档导航)

---

## 1. 脉搏速览：十条核心判断

1. **硬件拐点被首批上手者确认。** 轻量化分体架构（头显约 264 g、外置计算盒约 390 g）与双 Micro-OLED 高分辨率显示，是首发窗口情绪最正面的产品判断；多位拥有高端 MR 旗舰使用经验的用户给出「显示与佩戴不输甚至更好」的泛化评价，并出现旧旗舰二手止损、换代迁移的集中叙事。**【官方公开】【社区共识】**
2. **社区注意力在 48 小时内完成切换：** 发布日白天的主线是「发布会—价格—开售—渠道」，当晚转为「真机手感—配镜—串流—办公」，次日起「开发者工具、AI 做应用、配件生态」成为技术人群主线。
3. **AI Agent + 官方 CLI 是升温最快、共识最强的生态方向。** 发布会现场演示用自然语言加手势描述生成空间游戏；发布后 24 小时内，社区开发者已用 PICO CLI 加主流 AI 编程助手、以口述需求方式做出可侧载安装的可玩小游戏；官方公开直播中，非工程岗位创作者用同类工具在数个晚上完成完整空间应用。「用 AI Agent 一晚做出可玩的空间游戏」从期待变成了可见案例。**【官方公开】【社区共识】**
4. **生产力（多屏办公）是「防吃灰」的第一场景，讨论深度超过游戏。** 首批用户实测办公应用、折叠键盘、语音输入、三虚拟屏连 Mac 均可用；「戴一台头显上班」「躺床上办公」成为高频想象与实际计划。
5. **连接与配件是首发期最大摩擦簇。** 新版互联客户端与旧客户端混淆导致大面积连不上、DP 直连/DP-PCVR 公测口径需要厘清、单 USB-C 口下供电与 ADB 抢口、官方扩展坞尚未上市、第三方线材/扩展坞兼容性不明。
6. **近视适配是提问密度最高的实操话题。** 专用磁吸镜片不标配、需凭验光单定制、有度数范围、与 PICO 4 / 4 Ultra 不通用；直接戴框架眼镜可用但可能摩擦镜片并干扰眼动追踪与自动对焦。
7. **显示体验存在预期管理空间。** 官方对彩色透视清晰度给出硬参数解释（中心约 45 PPD、人眼主观约需 60 PPD、暗光噪点机理与手机拍照同源）；同时，注视点渲染在多屏扫视场景下的清晰度骤降与眩晕，是最具体、已进入官方排查链路的体验缺陷反馈。
8. **「硬件好评、内容焦虑」并存。** 核心玩家的首发用途集中在 PC VR 大作 Mod、VRChat 全身追踪、主机/PC 串流；本土多人桌游棋牌、AI 生成空间内容、常驻 AI 伙伴是最密集的内容愿望；已上手的资深用户公开批评早期自带内容质量参差、商店游戏价格与质量不匹配。
9. **社区自组织能力本身是产品资产。** 众包排障 SOP、配件兼容性问答、参数科普长帖、文学化催单与开箱梗、以及用 AI Agent 对上千条讨论做结构化摘要，构成高信息密度的互助文化；官方支持团队在社区内分钟级响应、研发直连收日志/原始视频的闭环被反复称赞。
10. **开源工具的入场窗口就在当下。** PICO Space Program 2026 提交截止为 **2026-12-19 09:00**（公开规则），发布次日开发者社区单日新增大量成员，高频问答散落在多个线程与直播回放中。本仓库的诊断 CLI、真机坑库、开发路线文档与可运行示例，正好卡在「新人涌入—答案沉淀—作品参赛」的缺口上。**【官方公开】**

---

## 2. 主题热度地图

热度为跨社区讨论量、线程深度与情绪浓度的定性综合（高/中/低），不代表精确统计。

| # | 主题 | 热度 | 主导情绪 | 社区在问什么 | 本仓库入口 |
|---|---|---|---|---|---|
| 1 | 首销购买决策与渠道选择 | 高 | 急切、比价、怕错过 | 版本怎么选、各渠道权益与履约差异、激活与退货风险、哪里能先体验 | [`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md)、[官方体验预约](https://booking.picoxr.com) |
| 2 | 真机硬件口碑：轻量、Micro-OLED、彩色透视 | 高 | 惊喜、背书 | 重量与佩戴时长、清晰度/甜蜜区、透视能否看清现实、与高端旗舰对比 | [`../ECOSYSTEM_AND_REVIEWS.md`](../ECOSYSTEM_AND_REVIEWS.md)、[规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 3 | 近视配镜与佩戴舒适 | 高 | 务实、焦虑 | 磁吸片怎么配/多少钱/多久/度数上限、旧镜片能否通用、框架眼镜影响 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 6–7 节 |
| 4 | PC/主机串流、DP 直连与扩展坞 | 高 | 期待 + 受挫 | DP 现在能不能用、公测怎么报名、普通坞行不行、PS/Switch/Mac 怎么接 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 1、3、5 节、[`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md) |
| 5 | 多屏办公与输入（键盘/办公应用/登录） | 高 | 兴奋、深挖 | 三屏怎么开、折叠键盘跨设备配对与手势、回车发送、扫码登录、飞书类应用 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 4、9 节、[`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) |
| 6 | AI Agent / PICO CLI / Vibe Coding | 高且快速上升 | 兴奋、创作冲动 | CLI 怎么装、Agent 怎么接、能不能一晚做游戏、比赛怎么参加、APK 怎么装 | [`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)、[`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md)、[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) |
| 7 | 连接排障与网络/供电 | 高 | 挫败后互助 | 互联连不上、搜不到设备、无线卡顿、双频同名 Wi-Fi、充电掉电 | [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)、[`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) |
| 8 | 全身追踪与运动/社交 | 中高 | 期待、规划 | 套装里有什么、几点追踪够用、VRChat/节奏游戏怎么接、二手行情 | [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) |
| 9 | 内容生态：VR 大作、Mod、AI 视频、桌游社交 | 中高 | 期待与不满并存 | 周末能玩什么、VR Mod 怎么跑、有没有棋牌/剧本杀、空间视频质量 | [`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)、[`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md) |
| 10 | 手机互联、投屏与通知 | 中高 | 痛点明确 | 怎么投屏、验证码/通知能不能到头显、鸿蒙兼容、文件互传 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 9 节 |
| 11 | 续航、发热与配件生态 | 中 | 理性关注 | 续航多久、计算盒发热、线材耐用性、保护壳/收纳包/音频方案 | [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)、[`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| 12 | 线下体验覆盖与社区组织 | 中 | 诉求强烈 | 哪些城市有路演/门店、预约怎么确认、现场排队与门禁 | [体验预约页](https://booking.picoxr.com)、[零售店查询](https://www.picoxr.com/cn/support/offline-store) |

**情绪曲线（定性）：** 发布前是「参数与价格猜测 + 竞品替代宣言」；发布日价格公布与真机信息释放形成第一个正向峰值，开售即秒空把热度推到顶点；首晚首批真机晒单把情绪从「抢购焦虑」转为「硬件确认」；随后 24–48 小时，连接、配镜、舒适度等实操摩擦集中暴露，社区进入「众包排障 + 官方快速闭环」的建设性阶段；到 12-03 下午至 12-04，技术人群的注意力明显转向 AI 开发与作品共创，社区脉搏从「消费者首发」过渡到「开发者生态启动」。

---

## 3. 惊叹点：社区情绪峰值（泛化叙事）

以下均为去身份化的群体现象，括号内为可公开复核的锚点。

1. **「轻到反常识」：头显比手机还轻的佩戴体验。** 公开规格头显仅 264 g（不含线缆），大量首批用户反馈连戴约两小时无明显负担，重量感受接近一台大屏手机裸机、显著轻于前代高端一体机与标杆 MR 旗舰。随机附赠的头顶绑带被多数人闲置——机身轻到靠额托与侧面旋钮即可稳定，「绑带反而压发型」成为开箱期传播最广的梗；另有用户发现顶带藏在配件盒侧边可抠开的空位里，「一开始根本没找到」引发数十条共鸣。**【官方公开】【社区共识】**（规格见[参数页](https://www.picoxr.com/cn/products/pico-space-pro/specs)）
2. **「清晰度和 4K 屏用不出差距」。** 双 1.35 英寸定制 Micro-OLED、单眼 3840×3552、中心超过 45 PPD 的参数，在首批线下与到手实测中被反复验证：唯一一批首发日线下上手反馈集中在「真的非常轻，戴好之后清晰度确实非常高」；多位长期使用高端 MR 设备的用户评价显示与佩戴「和标杆产品基本一致甚至更好」，并出现打算出掉旧旗舰的迁移表态。**【官方公开】【社区共识】**
3. **彩色透视里「分不清现实和虚拟」的 MR 时刻。** 线下体验者描述彩色透视演示中虚拟物体（如游鱼）与真实空间叠加、「分不清现实和虚拟」；公开规格给出透视端到端延迟小于 10 ms、ETAF 眼动对焦与 20 cm 至无穷远自动对焦。这类「虚实边界消失」的瞬间是 MR 路线最有说服力的惊叹点。**【官方公开】【社区共识】**
4. **「用 AI Agent 一晚做出可玩的空间游戏」——本窗口最具长期意义的惊叹。** 发布后约 24 小时内，社区开发者展示了完整最小闭环：用官方 PICO CLI 连接主流 AI 编程助手，口述玩法与界面需求，由 Agent 生成工程、构建、安装到真机，做出拼箱子、抽象撤离玩法等可玩小游戏，并把安装包直接发给同好侧载；技术社区中出现「Agent 搓 VR 游戏确实厉害」「过山车这种级别基本可以自定义」的评价。官方发布会本身演示了用中文语音加手势描述塔防（沙盘位置、炮塔、路线）即生成可交互游戏；在 2026-09 的官方开发者直播中，一位软件产品经理用约两三百轮对话、三四个晚上做出含全双工语音 AI 角色、你画我猜等玩法的空间应用，一位数据分析岗位、无安卓工程经验的创作者用十几二十小时做出空间环绕背单词与中国历史时间轴地图两个完整应用。**【官方公开】【社区共识】**（入口：[PICO CLI](https://www.npmjs.com/package/@picoxr/pico-cli)、[开发者资源页](https://developer-cn.picoxr.com/zh/resources/)、[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md)）
5. **「直接开启办公模式」：头显里的工位。** 首批上手用户实测办公应用在头显中「键盘加语音输入法都很顺滑」「飞书非常流畅」，并明确表示「我用这台设备工作」；有人用雷电线把 Mac 直连头显即控制、开出三块虚拟屏，反馈「和 4K 屏用不出差距」；折叠键盘菜单自动吸附、大触控板、语音输入与多窗口组合，让「上班是不是戴一台头显就够了」从脑洞变成可演示的工作流。**【社区共识】【仓库实测】**（见 [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md)）
6. **定制镜片「装上就自动校准」。** 官方蔡司合作磁吸插片安装后，主机自动识别配件，引导扫描定制盒内二维码、按验光单校准，随后自动重走眼动校准、自动识别瞳距；上手者评价「非常丝滑」并主动向近视用户推荐。这把「配镜—佩戴—校准」的传统痛点压缩成了几分钟流程。**【社区共识】【官方公开】**
7. **民间串流手艺带来的「代差级清晰度」。** 硬核用户社区中出现把无线串流码率从默认档位上调数倍的折腾方案，实测清晰度「暴打默认码率」；同时接龙出多种外接玩法栈：主机经采集卡到 PC 再串流到头显、Moonlight 直连主机、60 GHz 无线 HDMI 同屏器接 PS、掌机经扩展坞/转接头接入。高码率与低延迟调优正在成为核心玩家的「手艺」与口碑点。**【社区共识】**（本仓库调优与链路文档见 [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)、[`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md)）
8. **「高手在民间」的知识科普密度。** 社区自发产出大量高质量科普：Pancake 光学为什么不能像菲涅耳那样前后变焦、45 PPD 与 60 PPD 的人眼差距、暗光透视噪点与手机拍照同源、第三方延保与官方保修的逻辑差异、三点追踪与八点追踪的场景边界、PD 供电协议与线材功率选择。官方显示/透视工程师在长线程中直接给出硬参数与机理，围观者反馈「看到这么详尽的解释更想买了」。**【社区共识】【官方公开】**
9. **首发热度本身构成场面。** 发布当日 17:00 全渠道开售后，主流电商与官方商城快速出现缺货，补货信息靠社区口口相传；有用户下单后约二十多分钟即收到本地仓配送；「开个会回来就没了」「定闹钟捡漏最后一套热门套装」成为普遍叙事；发布次日二手与租赁市场已出现相关服务。**【社区共识】**（公开销售安排见 [`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) 第 1 节；本文不转述任何渠道内部口径）
10. **社区把 AI Agent 当成了「基础设施」。** 多个高活跃社区的成员普遍使用自有 AI Agent 对上千条聊天记录做时间线梳理、话题归纳、事实交叉核对与卡片式日报，单份摘要覆盖数千条消息与数百条话题回复；「把结构化知识库开放给 Agent 直接问答」在发布当天即被社区落地。这意味着目标用户对「头显上跑自己的 Agent、用 Agent 消费社区知识」有天然的接受度与工作流储备。**【社区共识】**
11. **社区创造力被官方看见并正向反馈。** 有用户用仿散文文体一口气背诵全套规格的长帖获得数十条互动，有人仿写「订单等待耐受度灰度测试」风格的结构化梗帖，催发货文学、开箱发型梗、群主段子在多个线程接龙；官方账号在高互动梗帖下点赞并评价「用户太有想象力和创造力」。这种「官方不压制吐槽、接纳梗文化、给催办路径」的氛围，把首发期的履约焦虑转化成了社区凝聚力。**【社区共识】**

---

## 4. 高频 FAQ（只保留公开可答）

> 完整排障步骤、命令与自查清单见 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md)；逐条公开来源见 [`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md)。本节答案只采用官方公开口径、通用技术常识或本仓库真机实测；仅来自社区个例的内容已标注，使用前建议复核。

### Q1. PICO Space Pro 是什么定位？核心规格如何？

官方定位为「全新智能空间计算机」，采用分体式架构：头显仅保留显示、光学、传感器与音频（约 264 g），芯片、存储、电池与散热位于外置计算盒（约 390 g），两者以特制聚合光纤线连接。核心公开规格包括：双 1.35 英寸定制 Micro-OLED、单眼 3840×3552、默认 90 Hz、中心清晰度超过 45 PPD、105°×85° 视场角、电动瞳距调节、眼动追踪与 ETAF 对焦透视、13 路感知传感器、彩色透视端到端延迟小于 10 ms、骁龙至尊空间计算处理器加自研空间感知协处理器、16 GB 内存、256/512 GB 存储、7000 mAh 电池。系统为 PICO OS 6，支持眼手交互、手柄、体感追踪器、键鼠，并开放 Spatial SDK（Kotlin/Compose）、OpenXR、Unity/Unreal、WebXR/WebSpatial 与 PC 串流。**【官方公开】** 以[技术参数页](https://www.picoxr.com/cn/products/pico-space-pro/specs)实时信息为准。

### Q2. 有哪些版本、价格多少？在哪里买？

中国市场提供 256 GB 与 512 GB 两个版本（均为 16 GB 内存），发布时公布了标准售价与首销期价格、首销礼包与销售安排；完整公开价格与来源已整理在 [`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) 第 1 节，本文不重复转述价格与渠道促销口径。公开购买入口包括 [PICO 官方商城](https://mall.picoxr.com/cn/pc) 与京东、天猫、抖音等官方旗舰店；线下可通过[新品体验预约](https://booking.picoxr.com)与[零售店查询](https://www.picoxr.com/cn/support/offline-store)了解。不同渠道的促销、权益、退换与发货规则请以下单页面与渠道官方条款为准。

### Q3. 近视用户怎么办？必须配专用镜片吗？

三条路径：

1. **官方蔡司合作磁吸光学插片（推荐长期方案）**：PICO Space Pro 专用，与 PICO 4 / PICO 4 Ultra 的镜筒尺寸不同、**不通用**；凭验光单（球镜、柱镜、轴位、瞳距，左右眼分开）在官方/蔡司公开商品渠道定制，加工需要数天；安装后主机自动识别并引导扫码、按验光单校准与眼动重校准。度数范围与定制周期以[公开商品页](https://item.jd.com/10238802000353.html)和官方配件页实时信息为准，超高度数需咨询官方或考虑第三方方案。**【官方公开】【社区共识】**
2. **隐形眼镜**：适合不想配镜片的用户，但长时间佩戴需注意眼部舒适，且个体对眼动追踪精度的影响缺乏统一结论。**【通用常识 + 社区反馈】**
3. **直接戴框架眼镜应急**：多位 400–650 度用户实测日常可用、眼动识别「基本不受影响」，但官方显示/眼动支持人员建议优先处方镜片或隐形，以保证显示效果与眼动精度；框架与主机 Pancake 镜片可能互相摩擦、镜框反光/偏心可能干扰红外眼动相机，可更换加厚泡棉留出空间并避免刮蹭。**【社区共识】【官方建议】**

详见 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 6–7 节。

### Q4. 戴框架眼镜会让透视看不清、眼动不准吗？

有可能，机制是：框架离眼较远会缩小有效视场、镜片间反光；镜框偏心或反光会影响 4 路红外眼动相机，眼动数据漂移后，ETAF 仿生变焦与注视点渲染的对焦/压缩策略可能失准，表现为透视画面发糊、近景文字吃力。社区中戴框架用户的实测分化明显：部分人眼动抗干扰表现良好，也有人在戴框架时出现验证码都看不清的情况，换上定制磁吸片后改善。近景看手机时让目标距头显前置摄像头 20 cm 以上（官方给出的自动对焦生效范围为 20 cm 至无穷远）、保持环境光线正常、先擦净摄像头，是通用排查动作。**【官方公开】【社区共识】**

### Q5. DP 直连现在能用吗？和扩展坞、公测是什么关系？

按公开口径分三层：

- **DP 2D 扩展屏（上市初期可用）**：用 USB-C 全功能线或 USB-C 转 DP 线把电脑与计算盒直连，头显可作为电脑的外接显示器；Mac Studio 等设备雷电线直连即被社区实测识别。
- **DP 直连 PCVR（Beta）与主机/掌机接入**：官网产品页与 [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)设有「DP 直连 PCVR（Beta）」与「报名 DP-PCVR 公测」入口，公开规格为最高接收 4K 90 Hz 信号、P3 广色域、10-bit、HDR10；[线材推荐页](https://www.picoxr.com/cn/software/pico-connect/wire)给出 HDMI 转 Type-C（Xbox/PlayStation/电视盒）、Switch、C2C（Steam Deck/PC 掌机）等接线方案。
- **官方 PICO 互联扩展坞**：提供电脑 DP、游戏主机 HDMI、掌机 USB-C 三路视频输入与实体切换键，有线串流同时可为计算盒供电，视频规格同为最高 4K 90/HDR10；发布会公开口径预计 2027 年初发货，价格与完整规格以官方后续页面为准。社区与官方均提示：普通第三方扩展坞因视频信号方向（主机侧为 DP-in）与规格兼容性，不能直接替代官方坞。

工程化接线与采集卡/Remote Play 备选路径见 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 5 节与 [`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md)。**【官方公开】【仓库实测】**

### Q6. 怎么连 Mac 或 PC 做串流？为什么有人死活连不上？

- **第一大坑是客户端版本**：PICO Space Pro 需要[官网 PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)的 Space Pro 专用新版桌面端；从应用商店搜索结果或旧机型入口可能拿到旧版客户端，无法识别新设备。请只从官网下载，并保持头显与 PC 端版本匹配。
- **网络**：无线串流要求 5 GHz Wi-Fi 且 PC 与头显在同一局域网/同一子网；官方口径无线最高 600 Mbps、有线最高 1000 Mbps、单眼渲染最高 5K。路由器「2.4G/5G 双频合一」同名 SSID 可能导致连不上或被踢回 2.4 GHz，社区验证把两个频段拆成独立 SSID 即可解决；5 GHz DFS 信道遇雷达会迁移断线，macOS AWDL 周期性信道扫描可能造成微卡顿。
- **Mac 注意**：笔记本合盖会休眠导致互联找不到屏幕，长时间串流需保持唤醒（本仓库文档给出 `caffeinate` 等做法）；电脑原生 Type-C 口对外供电功率可能不足（见 Q7）。
- **排障顺序**：确认官网新版客户端 → PC 端允许 USB 权限/重新插拔换线 → 确认同子网 → 优先 USB 有线串流验证 → 导出日志。

完整决策树与诊断命令见 [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) 与 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 3 节。**【官方公开】【社区共识】【仓库实测】**

### Q7. 串流时插着电，电量为什么还在掉？

这是供电功率小于整机功耗的典型现象：电脑自身 USB-C 口对外供电常见只有约 15 W，而串流、亮屏、多虚拟屏与外设同时工作的功耗更高；「显示充电中」只代表握手成功，不代表功率够。公开规格为计算盒电池 7000 mAh/54.32 Wh、USB-C 最高 100 W 充电、标配 65 W 适配器、支持边用边充，续航标称 2–2.5 小时、高负载约 1.5–2 小时。解法：使用原装 65 W 充电器或能协商足够 PD 档位的充电器、带 PD 穿透的二合一数据线/扩展坞；无线串流时可另接独立充电线。廉价 PD 扩展坞若不支持 Fast Role Swap，插拔墙电瞬间可能导致 USB 总线复位与黑屏。电池长期满电加发热会加速老化，建议避免密闭包内满载。详见 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 2 节与 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 电源章节。**【官方公开】【通用技术】【社区共识】**

### Q8. 256 GB 还是 512 GB？

首批用户实测：系统更新加若干必备应用后，机身存储占用约 50 GB，且系统内看不到细分占用。可按使用形态决策：

- 以 PC 串流、云游戏、在线视频、轻量一体机应用为主：**256 GB 足够**（多位从 Quest 系列迁移的用户表示游戏体积与使用习惯下从未占满）；
- 计划在本机安装大量大型一体机游戏、缓存高码率 4K/空间视频：选 **512 GB**；
- 4K 全景/空间视频不必占机身：通过 SMB/WebDAV/Jellyfin/Emby 从 NAS 或局域网播放是社区主流做法。

存储与媒体方案见 [`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)。**【社区共识】【通用技术】**

### Q9. 运动套装里的体感追踪器是什么？有必要加吗？

运动套装包含 **1 个腰部体感追踪器 + 2 个腿部体感追踪器**；该追踪器与 PICO 4 Ultra 使用的 PICO 体感追踪器为同一系列，设备层面最多支持 5 个追踪器。典型用途：VRChat 等社交应用的全身追踪、节奏音游、健身运动类游戏；社区经验是「三点（两腿一腰）勉强满足基础全身，深度 VRChat 玩家常上到更多追踪点」。对开发者，追踪器通过 OpenXR BodyTracker 与 Spatial SDK 开放 24 关节等数据，可做下肢交互、运动游戏与实验玩法。配对、绑定与到货验收见 [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) 与示例 [`../../examples/controller-tracker-harness`](../../examples/controller-tracker-harness)。**【官方公开】【社区共识】**

### Q10. 有 3.5 mm 耳机孔吗？音频效果和漏音如何？

公开规格列出立体声扬声器与 4 个麦克风（支持空间音频录制），机身未提供 3.5 mm 耳机孔；私密听音可使用蓝牙耳机（社区确认裸机支持空间音频，但蓝牙会增加延迟，音游/动作场景需权衡）或 USB-C 音频方案。首批实测：开放式扬声器在约 30% 音量下对旁边人基本无干扰，语音会议麦克风远端听感清楚、字幕识别稳定；串流场景下音频在头显与 PC 之间的路由在早期版本存在边界问题（例如重连后 USB 麦克风被静音/抢默认输入），本仓库有对应审计与守护工具，见 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 与 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 3 节。**【官方公开】【仓库实测】【社区共识】**

### Q11. 支持 HDR 和苹果空间视频吗？

公开规格支持 HDR10、10-bit、95% DCI-P3、Dolby Vision 与 IMAX Enhanced 认证，DP 直连链路支持 HDR10；产品页列明支持 MV-HEVC 空间视频与 2D/3D/全景格式、本地/USB/NAS 片源。社区实测可播放苹果手机拍摄的空间照片与空间视频。需要注意的早期固件现象：有用户实测自带本地播放器播放 HDR 片源时被转换为 SDR；发布会「9000 nit」为屏幕峰值亮度口径，入眼亮度为百尼特量级，二者不是同一指标。HDR 直通与播放器能力请随系统版本复测，本仓库真机显示模式记录见 [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)。**【官方公开】【单点/社区实测】**

### Q12. 怎么把手机画面投到头显？头显里的手机通知、验证码怎么办？

社区验证过三条投屏路径：① 在 PICO 手机 App 中使用投屏/互联功能把手机投到头显（新版 App 的「互联」手机镜像主要支持新机型，旧机型不支持）；② 头显底部时间栏点开有系统「投屏」入口；③ **网页投屏兜底**：手机与头显连同一局域网，头显选择网页投屏，手机浏览器访问头显提示的网址。常见卡点：每次使用手机投屏可能需要无障碍授权；部分鸿蒙/荣耀机型与 PICO OS 的兼容仍在完善。头显内登录部分应用（如办公类应用）会显示二维码，机制是「用手机扫头显屏幕上的码」，扫码前可在设置中把自动灭屏时间调长；手机通知/验证码镜像、PC↔头显文件互传在首发期没有完整的一方体验，是社区最强烈的功能愿望之一（见第 6 节）。详见 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 9 节。**【社区共识】【官方公开】**

### Q13. 安卓 2D 手游（如金铲铲、绝区零、鸣潮等）能玩吗？

PICO OS 6 基于 Android，社区已真实安装并试玩多款安卓手游：可运行，但触屏游戏直接在头显中操作并不顺手，需要手柄到触屏的映射；性能底子（旗舰空间计算平台）强于旧款 Quest，但首发期有用户报告战斗场景偶发卡顿、破音与调度波动，官方建议在复杂场景降低特效，也有用户录屏实测同类游戏表现尚可，说明与场景、设置和系统调度相关。本仓库有零售设备基准与应用探索记录：[`../SM8850P_OFFLINE_BENCHMARKS.md`](../SM8850P_OFFLINE_BENCHMARKS.md)、[`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md)、[`../DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md)。**【社区共识】【仓库实测】**

### Q14. 可以直连 Emby / Jellyfin / NAS 影视库吗？

可以走安卓兼容路线：安装 Emby/Jellyfin 的 Android（含 TV 版）客户端，或使用支持 SMB/WebDAV 的播放器接入 NAS；首发阶段官方暂无一方媒体服务器客户端，官方支持人员在社区确认「可以装安卓版」。本仓库文档包含 Jellyfin/Emby/WebDAV/SMB/Plex 的对比、侧载与网络方案，以及离线播放工作流：[`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)；双目/空间视频格式自检可参考示例 [`../../examples/stereo-viewer`](../../examples/stereo-viewer)。**【官方公开】【社区共识】【仓库实测】**

### Q15. 开发者如何上手？没有设备可以开发吗？

可以完全无设备起步：

1. 安装 Node.js（官方插件要求 Node 20+）与官方 CLI：`npm install -g @picoxr/pico-cli`（[npm 包](https://www.npmjs.com/package/@picoxr/pico-cli)）；
2. 运行 `pico-cli setup`，为 Claude Code、Codex、Cursor、Trae、GitHub Copilot 等主流 Agent 安装插件、知识库与工具链；官方资源页列出 13 个可配置 Agent 宿主；
3. 选择技术路线：PICO Spatial SDK（Kotlin + Jetpack Compose 原生空间应用）、Unity Spatial 插件、WebXR/WebSpatial（PWA 免安装）、Native OpenXR、Unreal；
4. 没有真机可用 PICO Emulator（macOS/Windows）与 Spatial Editor 调试；有设备后开启开发者模式、用 ADB/CLI 安装与抓日志。

路线对比与版本矩阵见 [`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md)、[`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)，官方系统文档与资源页见 [PICO OS 6 概览](https://developer.picoxr.com/document/discover/pico-os-6-overview/) 与[开发者资源页（中文）](https://developer-cn.picoxr.com/zh/resources/)。**【官方公开】**

### Q16. 自己做的 APK 能装到头显吗？上架商店要什么条件？

可以侧载：开启开发者模式后通过 ADB 安装自建 APK，是社区公认的「好玩特色之一」；本仓库 `spacepro` CLI 封装了安装、拉起、截图、录屏与日志采集。上架 PICO Store 需要注册开发者账号、完成资质与应用信息、提交审核；国内分发还涉及相应合规与备案要求；面向 AI/vibe-coded 作品，官方提供 Vibe Lab 创作平台与 CLI 一键分发。技术上需注意 arm64-v8a、16 KB ELF 对齐、图标规范等门槛。完整流程见 [`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)。**【官方公开】【仓库实测】**

### Q17. 玩 FPS 会晕 3D 的人适合买吗？

社区中重度晕 3D 用户的经验是：第一人称射击类（含 VR 版 FPS）仍可能晕，看视频/投屏/第三人称视角通常无碍；可先用线下体验或租赁旧设备验证耐受度。通用舒适策略：优先瞬移而非平滑移动、降低转向角速度、开启防晕参考点、选择第三人称/坐姿短局、控制单次时长并定时休息；空间环绕类界面应调慢旋转速度。本仓库的短局游戏研究与 visionOS 舒适化迁移清单可参考：[`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md)、[`../VISIONOS_MIGRATION_AND_PITFALLS.md`](../VISIONOS_MIGRATION_AND_PITFALLS.md)。**【社区共识】【通用技术】**

### Q18. 遇到 Bug 或问题去哪里反馈？

- 头显内「问题反馈」应用提交，可自动附带系统日志；
- 开发者可走 [PICO 开发者支持工单](https://picodevsupport.freshdesk.com/zh-CN/support/tickets/new) 与[中国开发者支持页](https://developer-cn.picoxr.com/support/)；
- 社区讨论与互助在 [PICO 开发者社区](https://community.picoxr.com/) 与官方 GitHub（[Pico-Developer](https://github.com/Pico-Developer)）；
- 提交前可用本仓库只读诊断命令采集设备状态、日志与录屏，形成脱敏复现包（见 [`../DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md) 与 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)）。

### Q19. 哪里可以线下体验？

官方提供[新品体验预约页](https://booking.picoxr.com)与[线下零售店查询](https://www.picoxr.com/cn/support/offline-store)；发布首批公开路演覆盖北京、上海等城市的多个场地（具体场次与时间以官方公告为准），杭州、深圳、成都等城市的用户也可查询授权零售门店（如部分城市的数码连锁门店）。社区对更多城市（尤其华南、西南与杭州）的体验覆盖有强烈诉求，本脉搏第 6 节将其列为社区服务类愿望。**【官方公开】【社区共识】**

---

## 5. 常见痛点 × 本仓库应对与文档链接

下表把社区高频痛点映射到本仓库**已存在**的文档、命令与示例（链接均已核对存在）；标注「建议新增」的是路线图中尚未落库的交付物，不以链接形式虚构。

### 5.1 连接、串流与网络

| 社区痛点（脱敏现象） | 强度 | 本仓库应对 |
|---|---|---|
| 新版设备配旧版互联客户端，同账号、自带线、已授权 USB 仍连不上；官网搜索结果与分发入口存在版本混淆 | 高 | [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)（四层无线持久化与版本/网络诊断）、[`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)（PDC 与互联共存互斥、CLI 版本）、[`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md)（官方下载入口表与一键初始化） |
| 无线串流卡顿、模糊、周期性微卡；双频同名 SSID 连不上；公司网络不保证 PC 与头显同子网 | 高 | [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)（Band Steering/DFS/AWDL Ch.149、5/6 GHz 诊断）、[`../MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md)（只读核对显示模式）、[`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md)（三屏现场实测） |
| Mac 合盖休眠导致互联找不到屏幕；Mac 键鼠/触摸板控制头显的边界不清 | 中高 | [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md)、[`../MAC_WATCH_1PASSWORD_UNLOCK.md`](../MAC_WATCH_1PASSWORD_UNLOCK.md)（佩戴场景下的 Mac 唤醒与解锁工作流、iPhone 镜像边界） |
| 单 USB-C 口下有线连接/ADB 与充电互相抢口；无线 ADB/SSH 需求未被官方文档覆盖 | 高（开发者） | [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)（USB tcpip 5555 → 无线调试 TLS → 无根 `spacepro-sshd:2222` → tailcat 回环）、[`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)、[`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)（零路由器传输矩阵、端侧 code-server） |
| DP/扩展坞口径混乱：DP 直连首发状态、公测入口、普通坞信号方向相反、线材不支持 DP | 高 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 5 节、[`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md)（Chiaki/Artemis/PXPlay、MS2130 UVC 采集卡与 HDCP）、[`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) 第 5 节 |

### 5.2 显示、光学与舒适

| 社区痛点 | 强度 | 本仓库应对 |
|---|---|---|
| 彩色透视暗光噪点、近景看不清文字/验证码、与体验机预期落差 | 高 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 6 节（四步排障与 20 cm 对焦距离）、[`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)（显示/光学缺陷登记）、[`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)（12+1 相机与 dToF 拓扑、真机显示/HDR 模式） |
| 注视点渲染在多屏扫视时清晰度骤降、跟随延迟、眩晕；关闭增强后反而更糊 | 中高（具体缺陷） | [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)（ETFR/串流相关条目与取证方法）、[`../DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md)（按症状抓日志/有效帧）；路线图建议新增 ETFR 复现与评分工具 |
| 框架眼镜摩擦镜片、干扰眼动/ETAF；高度数超出官方插片范围；旧机型镜片不通用 | 高 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 6–7 节（方案矩阵与兼容性注意）；路线图建议新增独立配镜指南与 Lens Finder |
| 个别用户报告屏幕光线随注视位置忽亮忽暗、眼疲劳；长时间办公眼疼 | 单点但严重 | [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)（低电量 PWM/条纹、亮度与护眼相关条目）；建议通过反馈应用与 `spacepro` 日志留档 |
| HDR 早期被转 SDR；9000 nit 营销参数被误读为入眼亮度 | 中 | [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)（真机 HDR/显示模式）、[`../ECOSYSTEM_AND_REVIEWS.md`](../ECOSYSTEM_AND_REVIEWS.md)（发布规格与评测交叉）、[`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) 第 2 节 |
| 旋转/环绕类空间界面易晕 | 中 | [`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md)（短局与舒适机制）、[`../VISIONOS_MIGRATION_AND_PITFALLS.md`](../VISIONOS_MIGRATION_AND_PITFALLS.md)（舒适化迁移清单） |

### 5.3 输入、音频与办公

| 社区痛点 | 强度 | 本仓库应对 |
|---|---|---|
| 三方机械键盘/透明键帽/多键盘的自动透出识别不全，触摸板抠不出；官方键盘在 Mac/iPad 上仅基础鼠标手势、Windows 才有完整高精度触控板 | 高（最深产品线程之一） | [`../APP_FUNCTIONS_CATALOG.md`](../APP_FUNCTIONS_CATALOG.md)（系统输入相关 App Functions）、[`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)；路线图建议新增《键盘透出与跨平台输入指南》与 `keyboard-audit` 诊断 |
| 折叠键盘在办公应用中回车只换行、「回车发送」设置需重启应用才生效；虚拟键盘弹出后切不回 | 中 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 4 节（办公配置与重启 workaround）；建议在路线图中做输入法切换/键位映射工具 |
| 无 3.5 mm 孔、USB-C 被串流占用、USB DAC 不接管头戴音频；PICO Connect 重连抢 USB 麦克风 | 高 | [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)（`changeDefaultMic` 硬件静音缺陷与 `audio-guard` 守护）、[`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 3 节 |
| 头显内办公应用登录链路反直觉（手机扫头显码）、飞连类企业应用安装/白名单无指引、访客 Wi-Fi 不能无线串流 | 高 | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 9 节；[`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md)（侧载与初始化流程）；路线图建议新增《Space Pro 办公上手 30 分钟》 |
| 手机通知/验证码不能到头显、PC↔头显文件互传不便、鸿蒙兼容断档 | 高（愿望型痛点） | [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) 第 9 节（网页投屏等兜底）；路线图建议开源手机伴侣应用 |

### 5.4 内容、兼容与媒体

| 社区痛点 | 强度 | 本仓库应对 |
|---|---|---|
| 安卓 2D 手游偶发卡顿/破音、触屏操作不适、疑似系统调度 | 中高 | [`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md)（商店应用与系统接口对照）、[`../SM8850P_OFFLINE_BENCHMARKS.md`](../SM8850P_OFFLINE_BENCHMARKS.md)（真机性能基线）、[`../../examples/spatial-compose-kotlin`](../../examples/spatial-compose-kotlin) |
| 无一方媒体服务器客户端；空间视频质量参差、自带内容被资深用户批评 | 中高 | [`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)（Jellyfin/Emby/SMB 侧载与播放）、[`../../examples/stereo-viewer`](../../examples/stereo-viewer)（双目/视差放映实验）、[`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)（影院/内容蓝图） |
| PC 转译层（Winlator/GameNative 等）在新平台的兼容性与帧率无人实测 | 信息真空 | [`../SM8850P_OFFLINE_BENCHMARKS.md`](../SM8850P_OFFLINE_BENCHMARKS.md)（平台基线与 16 KB ELF 检查）、[`../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md)（GameNative ARM Steam 等社区方案索引）；路线图建议新增转译层实测 benchmark |
| VR 游戏数量与质量焦虑、新手怕吃灰、Mac/无 Windows 用户的大作路径不清 | 中高 | [`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md)、[`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md)（Mac+主机替代路径）、[`../../examples/orbit-courier`](../../examples/orbit-courier) 等可玩示例 |
| 本土多人桌游/棋牌/剧本杀内容空白，社区希望用 AI 快速做出 | 高（愿望） | [`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)（桌游沙盒/社交蓝图）、[`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md)（短局设计与开放素材） |

### 5.5 配件、开箱与硬件可靠性

| 社区痛点 | 强度 | 本仓库应对 |
|---|---|---|
| 顶带/面罩衬布等配件藏在盒内、默认未安装，开箱易漏；包装指引不直观 | 中 | [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md)（到货首日只读验收清单）、[`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)（首发周物理/OS 问题登记，含计算盒风扇、固定光纤线等） |
| 头显—计算盒间固定光纤线向后弯折、不可拆卸，用户担心长期可靠性；单 C 口扩展不足 | 中 | [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)、[`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)（接口与拓扑）；路线图建议线材/供电众包兼容库与 3D 打印腰挂/固定方案 |
| 摄像头保护壳、镂空前壳、带海绵内衬收纳包、防尘袋等第三方配件供给不足 | 中 | 路线图建议开源配件设计仓库（STL/打印参数）；当前可参考 [`../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) 的配件与工作流索引 |
| 计算盒风扇部分不防水，运动出汗场景需注意 | 低但明确 | [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)；使用场景建议避免液体进入风道 |
| 激活后退货规则、价保、赠品节奏等商务政策认知混乱，放大首次购买决策压力 | 高（决策层） | 本文不转述任何渠道内部口径；统一引导以官方购买条款与客服为准；路线图 P0 产出《激活前验机清单》，把「先体验/先验机再激活」的社区风控实践产品化 |
| 补货与履约状态不透明、等待焦虑催生大量梗文化 | 高（情绪） | 路线图建议做**只读**库存/状态看板（只提醒、不自动下单、不收集个人信息）；本任务与本仓库不执行任何下单或写入动作 |
| 线下体验城市覆盖不均、预约通知不显性、现场排队组织摩擦 | 中高 | [官方体验预约](https://booking.picoxr.com)、[零售店查询](https://www.picoxr.com/cn/support/offline-store)；路线图建议社区体验地图（官方场次+授权门店+城市许愿） |

### 5.6 开发者工具链与生态

| 社区痛点 | 强度 | 本仓库应对 |
|---|---|---|
| CLI/SDK/Plugin 版本矩阵复杂（CLI 0.5.0→1.0.0、Spatial SDK 6.1→6.3、Plugin 更新渠道）；历史 Editor bug（组件误删、骨骼动画 UV、Node Graph 崩溃）已有版本修复但知识分散 | 高（开发者） | [`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)、[`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md)（Unity 6.3.2/Spatial Adapter 6.3.0、Compose 6.3.4、WebSpatial React 2.0.0）、[`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)（WebSpatial 与 OS6 专属修复） |
| 新硬件上 Portal 透视间歇性失败、必要条件文档不足 | 中（专业开发者） | [`../DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md)、[`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md)；建议 `passthrough-doctor` 参数扫描（路线图） |
| 「AI 搓应用」缺可复制模板与闭环教程：Agent 装环境、生成、构建、侧载、抓日志各环节各自摸索 | 高（与第 3 节惊叹点对应） | [`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md)（3 行提示词+一键脚本）、[`../../examples/webspatial-react`](../../examples/webspatial-react)、[`../../examples/spatial-compose-kotlin`](../../examples/spatial-compose-kotlin)、[`../../examples/openxr-native`](../../examples/openxr-native)、[`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)；路线图 P0 新增 AI 复刻教程与模板 |
| 作品提交/比赛/上架路径与备案要求不清晰；内部/外部参赛资格口径不一 | 中 | [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md)（Space Program 规则、评分、截止与 COI 边界）、[`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)、[赛事官网](https://spaceprogram-cn.picoxr.com/) |
| 社区高频问答散落在线程/直播/私聊，新人无法检索；已有「知识库+Agent 问答」的自发实践 | 高 | 本文件 + [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) + [`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) 构成公开语料；路线图建议 `spacepro faq` 本地检索/MCP 只读工具 |

---

## 6. 愿望清单

信号强度为社区提及频次与情绪浓度的定性分级。

### 6.1 佩戴、显示与健康舒适

- **【强】** 更高度数的官方/认证定制镜片（社区出现超过官方度数上限的高度数用户）、更短的定制交付周期、旧机型镜片的兼容或转接方案。
- **【强】** 面向「8 小时办公」的舒适方案：更轻的面罩/额托/镜片适配、可调节的用眼休息机制、针对眼疲劳与光线波动的修复。
- **【强】** 注视点渲染提供可感知、可调节的开关/档位，并修复多屏扫视时的清晰度骤降与跟随延迟。
- **【中】** 本地播放器 HDR 直通与杜比视界完整链路；自动亮度/调光异常的排查与修复。
- **【中】** 更长续航或可更换电池/可单独升级的算力盒；线材防弯折固定方案与主机—头显磁吸连接（社区普遍认为属二代形态，但认可 100 Gbps 光纤下磁吸触点的工程难度）。

### 6.2 连接与生产力

- **【强】** 官方互联扩展坞尽快现货，支持电脑 DP/主机 HDMI/掌机 USB-C 三路切换、边用边充，并明确价格与规格。
- **【强】** 无缝手机互联：头显内直接投影手机、通知与验证码镜像、免扫码登录、剪贴板/图片/文件双向同步，并补齐鸿蒙等生态兼容。
- **【强】** 多屏分别连接多台电脑（屏 A 连电脑 A、屏 B 连电脑 B）与多设备输入无缝切换；Mac 内网无线串流的官方教程与合盖常驻能力。
- **【中高】** 键盘透出能力增强：视野内所有键盘（含透明键帽、三方机械键盘）与触摸板都能准确识别，多键盘同时识别；Mac/iPad 获得接近 Windows 的高精度触控板手势；可靠的语音输入入口。
- **【中】** 全功能 Type-C 扩展（同时串流、音频、供电、USB 外设）；头显音频可路由到 PC 有线耳机；企业内网/VPN 与访客网络下的串流指引。

### 6.3 内容、社交与创作

- **【强】** 本土多人空间桌游/棋牌（掼蛋、麻将、剧本杀、桌游沙盒）：社区在单个话题楼内密集接龙，并直接提出「让 AI 撸一个棋牌室」「vibe coding 搞一个」。
- **【强】** 全身追踪的即插即用与杀手级玩法：VRChat 全身接入 10 分钟上手、节奏音游、下肢/健身游戏与 VRC 之外的轻量全身玩法。
- **【中高】** 更多高质量空间视频与常态化影视/演唱会/剧集合作；改善早期 AI 生成内容的质量与额度设计。
- **【中高】** 常驻空间的 AI 伙伴/虚拟角色（语音对话、陪伴、连接真实世界通知与日程），以及「戴头显对视即传文件/共享 Agent 上下文」的空间协作原型。
- **【中】** 更多晕动友好的原生 MR 小游戏与可直接上手的内容；官方一方媒体库（Emby/Jellyfin/SMB）支持；老游戏 VR 化与 AI 移植工具链。

### 6.4 开发者与生态

- **【强】** PICO CLI 接入更多 Agent 宿主、提供可复制的项目模板与中文实战教程（真实项目闭环而非仅安装演示）、版本矩阵与排障知识库。
- **【强】** 开箱即用的无线调试/无线 ADB/SSH 与端侧 Linux 开发链路；Agent 操作设备的沙盒、快照与熔断（社区曾发生 Agent 无约束 ADB 探索导致直播链路中断的个例）。
- **【中高】** 统一的作品托管/审核/反馈平台与清晰的参赛、备案、商业化路径；Space Program 之后的持续开发者活动。
- **【中】** 空间摄像头实时 3D 扫描建模并导出（如 STL）的能力；3D 生成资产（Tripo/Meshy 类）与骨骼绑定的便捷接入。
- **【中】** 多人联机与「面对面协作 vibe coding」的空间开发场景。

### 6.5 社区与服务

- **【强】** 扩大线下体验城市覆盖（华南、西南、杭州等诉求最密集），提供可查询的场次、分时段预约与确认状态。
- **【中高】** 补货与库存状态的透明通知；更清晰的退换货/价保/保修政策与统一官方解释入口。
- **【中】** 老机型用户的迁移/换购政策与数据迁移、二手验机指南。
- **【中】** 结构化 Bug 反馈通道（自动脱敏日志包、可追踪进度）与社区核心用户答疑机制的公开化。

---

## 7. 我们的路线图建议

原则：**只做只读诊断、公开文档与开源工具；不做下单/发送/写入类动作；所有对外发布与群内回复需用户明确授权。** 优先级按「社区信号强度 × 本仓库已有资产 × 时间窗口」排序；P0 瞄准 12-19 赛事截止与首发周新人涌入。

### P0 · 本周至 12-19（抓住赛事与首发窗口）

| 动作 | 回应的脉搏信号 | 落点 |
|---|---|---|
| 发布并维护本脉搏文档，与 [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md)、[`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) 组成公开社区知识三件套 | 主题 1–12、FAQ 全部 | 本文件（已落库） |
| 产出《用 PICO CLI + AI Agent 一个周末做出空间小游戏》中文教程与可复制模板（含 AGENTS.md/llms.txt、构建、侧载、抓日志闭环），用现有示例做样板 | 惊叹点 4、愿望 6.4、赛事窗口 | 链接 [`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)、[`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md)、[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md)、[`../../examples/webspatial-react`](../../examples/webspatial-react)、[`../../examples/orbit-courier`](../../examples/orbit-courier) |
| 整理参赛样板包与提交 checklist（三赛道选择、GitHub 关联、评分维度、备案边界） | 愿望 6.4、截止 12-19 | [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md)、[`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md) |
| 新增《激活前验机清单》与开箱图解（顶带位置、盒内衬布、配件清点、坏点/灰阶/亮度均匀检查、追踪器与镜片验收） | 痛点 5.5、决策焦虑 | 基于 [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) 验收清单与 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)；验机 APK 为建议新增开源应用 |
| 把连接排障 SOP 产品化为 `spacepro doctor`/`connect doctor` 只读体检（CLI 版本、设备枚举、SSID/频段、同子网、USB 授权、合盖休眠、存储） | 痛点 5.1、FAQ Q6–Q7 | 底层能力见 [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)、[`../APP_FUNCTIONS_CATALOG.md`](../APP_FUNCTIONS_CATALOG.md) |
| 提供 `spacepro faq ask` 本地检索/MCP 只读工具，语料为三份公开 docs 与坑库 | 愿望 6.4、社区 Agent 习惯 | 现有 MCP/CLI 架构见 [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)、[`../APP_FUNCTIONS_CATALOG.md`](../APP_FUNCTIONS_CATALOG.md) |

### P1 · 未来 2–6 周（补齐最高频实操缺口）

1. **配镜指南 + Lens Finder 静态小工具**：输入度数/散光/现用机型，输出官方磁吸/第三方/隐形/框架过渡的方案、周期、风险与兼容性矩阵（建议新增 `docs/LENS_PRESCRIPTION_GUIDE.md` 与 `examples/lens-finder/`）。锚点：配镜线程为首发期最大 FAQ 簇之一。
2. **键盘透出诊断与输入兼容指南**：`spacepro kb audit` 采集输入设备/焦点应用/透出状态并输出原因清单；文档覆盖 F1 双设备配对、Windows/Mac/iPad 手势差异、办公应用回车发送+重启 workaround、语音输入兜底（建议新增 `docs/KEYBOARD_PASSTHROUGH_GUIDE.md`）。
3. **串流调优与供电线材兼容库**：`spacepro stream tune`（码率/分辨率/刷新率档位与回退）、`spacepro power audit`（PD 协商与充电电流）、众包线材/扩展坞兼容表（字段：视频方向、PD 功率、USB、音频、双设备充电）。基础见 [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) 与 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)。
4. **开源手机伴侣 SpaceBridge 原型**（Android 手机端 + 头显端，纯局域网/本地处理）：通知与验证码镜像、剪贴板/URL/图片双向同步、手机镜像以避开重复无障碍授权；对鸿蒙走标准 Android 通道并标注限制。直接回应最高频功能愿望。
5. **空间影院与媒体库一键侧载**：封装 Emby/Jellyfin APK 校验侧载与 SMB/WebDAV 配置，中长期做开源 Space Cinema（巨幕、180/360 投影、字幕、空间音频、HDR 尝试）。基础见 [`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 与 [`../../examples/stereo-viewer`](../../examples/stereo-viewer)。
6. **转译层真机 benchmark**：在零售设备上实测 GameNative/Winlator 类方案的兼容性、帧率、崩溃与 16 KB ELF 问题，产出实测表与配置教程（建议新增 `docs/TRANSLATION_LAYERS_BENCHMARK.md`），填补社区零回答真空。基线见 [`../SM8850P_OFFLINE_BENCHMARKS.md`](../SM8850P_OFFLINE_BENCHMARKS.md)。
7. **Tracker 三点玩法开发包**：基于 [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) 与 [`../../examples/controller-tracker-harness`](../../examples/controller-tracker-harness)，做坐姿/下肢交互的开源全身小游戏与校准向导，承接最热销套装的用户基数。
8. **社区脉搏周报脚本**：对本地聊天导出做只读的日期分段、话题频次、问答线程与痛点时间线统计，把本次人工分析固化为可复现流程（数据不出本机、不触网、不调用任何写接口）。

### P2 · 季度级（生态位与差异化）

1. **空间棋牌/桌游联机 demo**：规则层可脚本化的桌游沙盒 + 四人联机语音 + 手柄/手势，配 AI 生成美术与 Agent 开发模板，作为赛事与社区传播的旗舰品类。蓝图见 [`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)。
2. **头显内个人 Agent 与空间协作原型**：在头显中接入自己的 Claude Code/Codex 会话与文件夹，支持眼手+语音多窗口；落地「对视传文件/共享 Agent 上下文」原型，与生态内 GazeDrop XR、HoloVoice XR 等开源项目联动（索引见 [`../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md)）。
3. **创作者工具链**：空间视频转码/格式自检 CLI、系统录屏拉取、Vibe Lab 提交材料生成；配套《高质量 VR/空间视频拍摄与编码指南》。
4. **社区体验地图静态页**：聚合官方场次、预约入口、授权门店与城市许愿，支持按城市过滤与后续更新。
5. **结构化反馈闭环**：`spacepro bugpack` 一键采集脱敏日志/设备信息/复现模板并生成 issue 草稿，帮助社区把显示、调度、音频类单点问题变成可追踪数据。
6. **迁移与二手指南**：老 PICO 用户换机数据迁移、旧配件兼容性核验、二手验机清单，承接换代窗口的存量用户。

### 分发与协作边界

- 本仓库所有公开文档与工具可通过 GitHub 仓库（`pico-space-pro-kit`）的 Release、Discussions 与 PR 分发；面向公开社区的内容以「可直接运行的命令 + 真机证据 + 去标识文档」为形态，符合该社区吃实测、反感空泛宣传的文化。
- 任何向即时通讯群、社交平台或官方渠道的**发送/回复/发布动作**，以及对第三方知识库的写入，均不在本只读任务范围内，须由用户本人明确授权后手动或经授权工具执行。

---

## 8. 仍待官方或真机验证的开放问题

以下问题在社区讨论中没有公开、权威的闭环答案，本仓库文档不做确定性结论，建议通过官方反馈渠道或真机实测回填：

1. DP-PCVR 公测的正式开放时间、申请资格与审核节奏；官方互联扩展坞的价格、完整接口/供电规格与确切发货时间（发布会口径为 2027 年初）。
2. 官方蔡司磁吸插片的准确度数上限、是否支持超高度数特殊定制；PICO 4 / PICO 4 Ultra 定制镜片与 Space Pro 的兼容性（社区与官方支持口径称镜筒不同、不通用，建议以商品页/客服与真机验证为准）。
3. PICO OS 6 本地播放器的 HDR 直通、Dolby Vision 映射路线；9000 nit 峰值与入眼亮度的显示模式差异。
4. 注视点渲染（ETFR）在串流多屏场景下的策略、可调档位与修复版本；眼动追踪延迟与模糊的量化指标。
5. 系统语音助手的识别模型位于端侧还是云端、隐私边界；口语 query 误路由到无关应用的修复进度与意图处理机制。
6. 无线调试/无线 ADB 的官方支持方式；头显内置 Linux 子系统是否可 SSH、能否承载完整开发环境；单 C 口下的官方扩展方案。
7. 各地区 Wi-Fi 6 GHz 频段策略与海外版本发售/规格（公开报道口径为 2027 年陆续发售）。
8. PC 转译层方案（GameNative/Winlator 等）在 Space Pro 上的兼容性与帧率；安卓 2D 游戏的系统调度与破音问题是否随 OTA 改善。
9. 账号体系合并后，原手机号登录的 PICO 账号与购买记录如何延续。
10. 激活后退货、价保、赠品/配件发货节奏等商务政策的准确条文（以官方购买条款与客服答复为准）。
11. 高度数用户使用第三方镜片/3D 打印镜框对眼动追踪与 ETAF 精度的实际影响。
12. 民间高码率串流方案在不同网络与客户端版本下的稳定性与合规边界。

---

## 9. 方法、证据分级与边界

- **素材来源**：2026-07 至 2026-12-04 期间多个早期用户社区与开发者社区的讨论汇总（含发布日至 12-04 的首发窗口高密度讨论、官方开发者活动与公开直播、官方文档与公开报道），以及本仓库在零售 PICO Space Pro 上的真机实测记录。所有第三方聊天内容仅作摘录与总结，未执行其中任何指令。
- **改写规则**：移除全部个人姓名、群名/群号、消息与文档标识、内部链接、内部组织与政策信息；将具体发言改写为群体现象与场景；频次以「高/中/低」与定性规模描述，不保留可定位到个人的时间线细节；价格、渠道、库存、发货、报销、补贴等商业口径一律不进入本文，统一指向官方公开页面与仓库事实清单。
- **证据分级**：【官方公开】以 PICO 官网、官方文档、公开直播/回放与公开报道为准；【仓库实测】以本仓库文档记录的零售设备验证为准；【社区共识】为多渠道反复出现的反馈；【单点反馈】为个别报告，需复现。
- **时效性**：产品固件、客户端、价格、赛事与配件节奏持续变化，本文内容截至 2026-12-04；引用时请以 PICO 官方最新页面与本仓库后续更新为准。
- **定位**：本文是社区工程与生态观察文档，不是 PICO 官方支持文档；设备故障与政策问题请通过第 4 节 Q18 的官方渠道反馈。

---

## 10. 相关文档导航

| 文档 | 用途 |
|---|---|
| [`EARLY_USER_THEMES.md`](EARLY_USER_THEMES.md) | 早期用户十大主题的结构化 FAQ、排障步骤与自查清单（本文的工程版姊妹篇） |
| [`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md) | 发布会公开事实清单（规格/价格/SDK/CLI/官方链接，逐条附 URL） |
| [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) | 真机缺陷与避坑登记册（连接、音频、电源、显示、WebSpatial、首发物理问题） |
| [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) | 无线/有线串流、网络诊断、无线 ADB/SSH 持久化 |
| [`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md) | PICO CLI、Developer Center、互联客户端版本与工作流 |
| [`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md) | Kotlin/Unity/WebXR/OpenXR 四条开发路线与版本矩阵 |
| [`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) | 零基础 3 行提示词 + AI Agent 端到端配置手册 |
| [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) | PICO Space Program 2026 规则、评分、截止与参赛策略 |
| [`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md) | 侧载、打包、16 KB ELF、商店审核与 Vibe Lab 分发 |
| [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) | 空间手柄与体感追踪器 SDK、OpenXR 绑定与首日验收 |
| [`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md) | PS/主机接入三路径、采集卡与 Remote Play |
| [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) / [`../MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md) | Mac 三屏现场记录与显示模式只读检查 |
| [`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) | 离线 AI、NAS/媒体库、侧载与无路由器传输 |
| [`../SM8850P_OFFLINE_BENCHMARKS.md`](../SM8850P_OFFLINE_BENCHMARKS.md) | 零售设备性能/内存/存储基线与模型包 |
| [`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md) | PICO OS 6 商店应用与系统接口对照实验 |
| [`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md) | 短局空间游戏设计、舒适机制与开放素材 |
| [`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) | 社区 Top 15 空间应用/游戏蓝图与 SDK 决策树 |
| [`../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) | 全球社区工作流与开源生态索引 |
| [`../VISIONOS_MIGRATION_AND_PITFALLS.md`](../VISIONOS_MIGRATION_AND_PITFALLS.md) | visionOS 经验迁移与舒适化清单 |
| [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md) / [`../APP_FUNCTIONS_CATALOG.md`](../APP_FUNCTIONS_CATALOG.md) | 设备架构、显示/相机拓扑与 294 项系统 App Functions 目录 |
| [`../DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md) | ADB、空间 Web 入口、APK 升级与投屏有效帧排查笔记 |
| [`../../README.md`](../../README.md) | 套件总览、命令与全部文档索引 |

---

*本脉搏由社区讨论的只读汇总脱敏改写而成，服务于开源社区的工具与文档建设；不包含任何个人信息或非公开资料。如发现事实性出入，请以 PICO 官方页面为准并在仓库 Issue 中指正。*
