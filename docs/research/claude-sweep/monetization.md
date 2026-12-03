# PICO Space Pro 开发者赚钱路线图：商店分成、赛事奖金、内容变现、赞助与外包的现实组合

> 调研日期：**2026-12-04（北京时间）**。本报告是 `docs/research/claude-sweep/` 多 Agent  sweep 中**只负责"商业化/赚钱"主题**的补充报告，不重复账号注册、打包上架、评分细则等内容：账号主体、收款资料、税务与"商店之外 7 条通道"的操作细节见同目录 [`pico-dev-account.md`](pico-dev-account.md)；双赛区赛程、奖金表、100 分评分体系与满分工程清单见 [`../../CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md) 与 [`pico-contests.md`](pico-contests.md)；上架技术流程见 [`../../DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md)。
>
> 证据分级：**【官方】** PICO/Meta/B站/GitHub 官方文档、协议、官网与平台 API 数据；**【媒体/数据】** 媒体报道、第三方数据机构与行业整理；**【个人经验】** 开发者本人博客/社媒自述。所有关键数字附来源 URL；官方未公开的数字（如 PICO 固定分成比例、最低打款门槛）一律标注"未找到公开来源"，不以行业传闻冒充条款。

---

## 结论速览

1. **时间窗口是真实的，但"靠商店销量暴富"在任何早期 XR 平台都是小概率事件。** PICO Space Pro 2026-12-02 开售（16+256GB 定价 ¥15,999；首发前五日优惠价 ¥13,499、每日限量 1,000 台，VR 陀螺发布会报道原文如此），首发两天内头部评测在 B 站已拿到 62.5 万（影视飓风）与 39.8 万（极客湾）播放【官方平台数据，B 站 API 2026-12-04 抓取；价格条款经 VR 陀螺 546605 复核】；同期 PICO 用 ¥462,400+ 中国区奖金池、$50,000 全球赛、Vibe Lab 极速通道和 2025 年 4 月起个人开发者付费自助上架重建生态。这是 2023 年收缩后 PICO 最需要标杆作品的 6–18 个月，**参赛、拿推荐、建立官方关系的议价能力处于峰值**。
2. **PICO 商店的钱怎么结，官方文档已可核实大半，但固定分成比例未公开。** 付费应用必须开启 Entitlement Check；审核 5–7 个工作日；每月 15 日前出结算单、20 日自动打款（需累计达到未公开的最低门槛）；中国大陆个人开发者走**抖音 UID/抖音钱包**、PICO 代扣个税；海外收入统一预提 **10% 新加坡预提税**（可凭税收居民证明申请协定优惠）。结算单按订单列示"Sharing ratio（分成比例）"，但公开文档与协议页没有写固定百分比；第三方 Wiki 称"typically 70/30"但未给方向与引用，**只能按"开发者侧约 70% 量级、以签署的《PICO 开发者产品分发协议》为准"做规划假设**。【官方】[结算文档](https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/) · [分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [EndlessWiki](https://www.endlesswiki.com/wiki/Pico_Store)
3. **PICO 的 IAP 能力齐全**：IAP Pack 支持消耗型、非消耗型、自动续期订阅三类商品与系统收银台，Add-on 可同时在应用内和 PICO 商店出售。但同仓账号调研读到《应用信息审核标准》中有"中国区暂不支持 IAP/DLC"的表述，与 IAP 文档并存，**中国区 IAP 对个人/游戏类目的实际开放范围需开工单向平台核实（见"待验证"）**；海外区与付费买断路径是确定可用的。【官方】[IAP 简介](https://developer-cn.picoxr.com/document/platform_service/iap-intro/)
4. **赛事是未来 15 天 ROI 最高的动作，没有之一。** 中国区 Space Program 提交 **2026-12-19 09:00（UTC+8）截止**，现金奖 ¥10,000–60,000/组、10 个现金奖项名额加 6 台 Space Pro，且规则 PDF 允许同一团队提交多份不同作品；海外 Devpost "Build with AI" 奖池 **$50,000、单项最高 $10,000**、截止 **2027-02-01 12:00 PT**、无需实体头显（模拟器评审），本次调研直接抓取官网确认奖池与日期条款；参与者计数为实时值，首次抓取显示 646 名、2026-12-04 复核时为 651 名。另有第十一届金陀螺奖报名据同仓赛事调研**截止 2026-12-06**（本次核查已直接打开倒计时文确认原文"报名通道截止至 12 月 6 日"），需今天就核查是否还能补报。【官方】[中国区官网](https://spaceprogram-cn.picoxr.com/) · [Devpost](https://pico-space-program.devpost.com/) · [金陀螺倒计时](https://www.vrtuoluo.net/546549.html)
5. **Vision Pro 第一年的独立开发者数据给出了清晰的收入结构镜鉴**：Vision Pro 独占应用中 **52% 是付费下载**（全 App Store 仅约 5%），平均定价 **$5.67**，多数 ≤$9.99；早期个案中 Christian Selig 的两周作品 Juno 上线数天即自称"赚回了 Vision Pro 的 $3,499 购机款"，Michael Sayman 的 News Ticker 数天内冲到新闻类第一、数千下载。但一年后平台应用数从 2,500 降到 1,900（-24%），首年销量目标被从 80 万台下修到 45 万台——**早期高付费意愿红利真实存在，但装机量小、发现机制弱、留存差，纯商店收入不足以支撑全职团队**。【媒体/数据】[TechCrunch/Appfigures 2024-02-12](https://techcrunch.com/2024/02/12/over-half-of-vision-pro-only-apps-are-paid-downloads-far-more-than-wider-app-store/) · [Daily Upside/CNBC 2025-02](https://www.thedailyupside.com/technology/big-tech/apples-vision-pro-headset-loses-25-of-app-developers/)
6. **最可复制的"个人开发者 XR 年收入"基准不是爆款神话，而是差异化小品类**：日本独立开发者 kan.kikuchi 公开账目显示，2020-08 至 2021-08 其全部 VR 游戏/DLC 销售额 **¥5,913,887 日元（约 4 万美元量级）**，扣除 Steam 分成与退款后利润 **¥4,490,828 日元（约 3.3 万美元）**，其中 80%+ 来自一款"几乎没有同类"的怪趣小游戏《Chupa Chupa VR》。他的方法论（先做 Steam 页面测愿望单、做难以被横向比较的核心钩子、回归熟悉市场）直接适用于我们的小矩阵。【个人经验】[kanのメモ帳 2021-08-23](https://kan-kikuchi.hatenablog.com/entry/VR_2021_Profit)
7. **内容平台广告分成对 XR 开发者是"零花钱+获客杠杆"，不是主收入**：B 站创作激励基础单价约 **¥1–5/千播放**（第三方整理，官方未公布统一单价）；官方《视频创作激励年度计划 Q&A（2024版）》Q4 明确**视频基础激励每月最高 ¥2,000**（广告分成、活动激励不计入该上限；2026-12-04 无头浏览器渲染核验原文），"2024-03-18 起封顶"的生效日期与单价系数仍来自第三方整理，需在创作者中心核对；B 站"充电"官方协议规定平台抽 **30% 服务费**（UP 主名义到手 70%、税前）。YouTube 长视频广告创作者分 **55%**，科技/效率类 RPM 约 **$3–12**（百万播放约 $3,000–12,000），但 YPP 广告门槛 2026 年为 1,000 订阅+4,000 小时观看，2027-02 起升至 8,000 小时。XR 内容的真正变现是**商单/花火、赞助、为商店和外包引流**——首发期一条 PICO 评测的播放量证明题材流量充足，而开发者视角的"造机/开发日志"仍是供给空白。【官方/媒体】[B 站充电协议](https://www.bilibili.com/html/charge_plan_user_information.html) · [YouTube 变现门槛 2026](https://influencermarketinghub.com/youtube-monetization/) · [RPM 基准 2025 表](https://www.serpwizard.com/how-much-does-youtube-pay-creators-in-2026/) · [B 站费率整理](https://ytmoneycalculator.com/blog/bilibili-pay-per-1000-views/)
8. **直接赞助是利润率最高、最契合开源项目的一层**：爱发电综合抽成 **6%**（5% 平台服务费+1% 支付通道费，创作者到手 94%、税前；每月 1 日后可提现到支付宝，多月赞助按月结算）；GitHub Sponsors 对**个人账号发起的赞助不收平台费（100% 到开发者）**，组织账号赞助最高收 6%（3% 卡组织+3% GitHub 服务费）。pico-space-pro-kit 与四个开源 XR 项目应在 README 和演示视频中同时挂这两个入口。【官方/平台规则】[GitHub Docs](https://docs.github.com/en/sponsors/getting-started-with-github-sponsors/about-github-sponsors) · [CreatorCut 爱发电数据（引官方 FAQ 2025-12）](https://meltflake.com/creatorcut/platform/afdian/) · [奶牛关：爱发电创始人撰文 2019](https://cowlevel.net/article/2059760)
9. **未来 12 个月现金流的压舱石是 B2B/外包，不是 C 端商店**：中国 AR/MR 定制项目公开报价区间为——基础 AR（识别图+简单 3D）"几万块起步"、中等交互 AR **¥8–15 万**、含空间追踪/SLAM/多场景/后端的大型项目 **¥20–50 万甚至更高**（北京服务商 2026-11-20 文章）；低端模板类 MR 开发挂牌价低至 **¥5,000/份起**。需求侧，PICO 官方称已服务 **1.3 万家企业客户**、2026 年具身智能相关业务量同比约 **10 倍**、合作具身智能企业超 160 家，并设有 PICO 企业商店与 LBE 大空间发行平台。我们的项目矩阵就是现成的能力作品集，应把"参赛获奖+开源套件+演示视频"转化为 2–3 个可报价的行业方案。【媒体/行业】[每经 2026-12-04](http://www.nbd.com.cn/articles/2026-12-03/4667529.html) · [北京光影魔炫报价文 2026-11-20](https://www.via1688.cn/article/1418.html) · [八方资源网 MR 报价挂牌](https://info.b2b168.com/s168-320652039.html) · [PICO LBE 平台](https://lbe.picoxr.com/distribution)
10. **推荐的收入组合（按确定性排序）**：赛事奖金/官方资助（一次性、高杠杆）→ B2B 定制与企业/LBE 发行（单笔 ¥8 万–50 万，现金流主力）→ 商店付费矩阵+IAP（长尾、期权）→ 内容商单与流量（杠杆与获客）→ 爱发电/GitHub Sponsors（高毛利补充与社区指标）。对我们这个已有 7 个成型项目、且持有首批真机的团队，**现实的 12 个月目标区间是现金收入 ¥10 万–60 万，其中外包/企业项目应占一半以上；若出现商店小爆款或官方资助/大单，上看 ¥100 万+**。这是规划推演而非承诺，依据见"路线图"一节的单价与转化率假设。

---

## 详细发现

### 一、PICO 商店变现的真实条款：能卖什么、怎么收钱、税怎么扣

#### 1. 个人开发者付费分发的时间线（容易被旧资料误导）

- PICO 官方英文博客《PICO Now Supports Self-Publishing and Paid App Distribution for Individual Developers》宣布个人开发者可全程在线自助发布应用并分发付费内容，博客页面内嵌文档时间戳为 **2023-06**（PICO 4 时代的全球政策），文中引用了 First Person Tennis、Visit Madeira/Faroe Islands、SwordTrip、VRzomOL、GoGoFight 等独立开发者证言，强调"公平推荐机制"与 launch 期优质内容可获额外推荐位和促销资源。【官方】[博客原文](https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/)
- 中国区的关键里程碑在分发概览文档中明确写明：**"自 2025 年 4 月起，个人开发者也可以线上自助完成应用上架过程，也可以分发付费内容。"** 个人可以个人或企业名义创建组织（资质审核约 1 个工作日），一个账号可建多个组织；个人分发付费内容时可在线直接签署付费应用分发协议（企业发布消费者商店则须在"电子牵"系统签署《PICO 开发者产品分发协议》，签署人姓名/身份证/手机号须同一人）。【官方】[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [签署协议文档](https://developer-cn.picoxr.com/document/distribute/sign-the-pico-developer-product-distribution-agreement/)
- 实操节奏：提交审核后 **5–7 个工作日**出结果；PICO 商店**每周四（UTC+8）为标准发布日**批量上新，中国大陆消费者商店首次发布只能选择某个周四 10:00 定时上线；频繁撤回会降低审核优先级。付费应用**必须开启用户权限校验（Entitlement Check）否则无法过审**，免费应用也建议开启以保护版权。【官方】[发布正式应用](https://developer-cn.picoxr.com/document/distribute/formal-app/)

#### 2. 变现形态：买断、IAP、订阅都有官方 API

PICO IAP Pack 提供系统级支付收银台，商品分三类：**消耗型**（金币，履约后须调用消耗接口才能复购）、**非消耗型**（永久解锁关卡/高级功能）、**自动续期订阅**（连续包月会员等）；商品在开发者平台配置，SKU 是 Add-on 的唯一标识，Add-on 可在应用内和 PICO 应用商店出售。这与 Vision Pro 早期"52% 独占应用靠付费买断、13% 靠订阅"的结构相比，PICO 的工具链对三种模式都开放。【官方】[IAP 简介](https://developer-cn.picoxr.com/document/platform_service/iap-intro/)

定价参考系：Meta Horizon Store 公开的价格工具上限可作为 XR 商店定价带宽的旁证——应用与 Add-on 最低 MSRP $0.99、应用最高 $299.99、Add-on 最高 $99.99；订阅最低 $0.99/月、最高 $39.99/月，调价每 90 天一次且涨幅受限。PICO 文档未公开统一价格档位表，实际定价在控制台按币种设置。【官方】[Meta Pricing 文档（页面更新 2026-03-30）](https://developers.meta.com/horizon/resources/monetization-pricing/)

#### 3. 分成比例：官方未公开固定数字，结算单逐单披露

这是本次调研最重要的"诚实边界"：

- PICO《Automatic settlement and payment》文档详细规定了结算流程，但**没有出现任何分成百分比**；结算明细（Monthly Remittance Report）按订单维度包含"Order transaction amount and currency、Applicable exchange rate and transaction tax、**Sharing ratio and final sharing amount**、Breakdown of activity costs"——即分成比例是逐单/按协议体现在结算单里的。【官方】[结算文档](https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/)
- 全球《Pico App Developer Terms》（2024-12-12 版，Pico Immersive Pte. Ltd.，新加坡法/SIAC 仲裁）规定 PICO 收取终端用户全部付款，付费/订阅需另行签署协议；同仓账号调研确认旧的 Developer Program 入口已 404。【官方】[PICO Terms](https://developer.picoxr.com/terms/)
- 第三方百科 EndlessWiki 的 Pico Store 条目称 "Revenue share with developers, typically 70/30 split"，但未说明谁拿 70、未给引用。【第三方】[EndlessWiki](https://www.endlesswiki.com/wiki/Pico_Store)
- 对照：Apple App Store 佣金为 15%–30%（小型企业计划年收入低于 100 万美元为 15%），TechCrunch 2024-02 报道明确提及该区间。【媒体】[TechCrunch](https://techcrunch.com/2024/02/12/over-half-of-vision-pro-only-apps-are-paid-downloads-far-more-than-wider-app-store/)

**规划含义**：财务模型按"开发者到手 70%（扣渠道/税之前）"做中性假设，同时做 50%（含税费与活动成本）的保守敏感性；签约后以结算单首月真实 Sharing ratio 校准。

#### 4. 打款节奏、门槛与税务（直接影响现金流设计）

| 事项 | 中国大陆商店收入 | 非中国大陆商店收入 |
| :--- | :--- | :--- |
| 报表 | 每月 15 日前发送上月财务报告（结算确认函+按订单明细）至财务邮箱，控制台可查 | 同左；中国区与海外区**独立报表、独立结算、到账时间可能不同** |
| 付款触发 | 每月 **20 日**系统自动发起；收款信息完整 + 累计收入达到**最低付款门槛**（未达自动结转；**门槛金额公开文档未给出**）；个人无需发票，企业须提交合规发票且发票审核通过后才付款 | 同左；个人/企业均无需发票 |
| 税务 | **个人开发者：PICO 依法代扣个人所得税**；收款必须填**抖音 UID**，该抖音账号须开通抖音钱包并用中国大陆银行卡实名验证。企业：自行开票、自行申报 | 跨境结算金额**统一预提 10% 新加坡预提税**，适用所有个人与企业；若所在国与新加坡有双重征税协定（DTA），可在控制台 Tax Information 上传税收居民证明（COR）申请优惠税率，5 个工作日审核，每年 1 月须重新提交当年 COR 否则恢复 10% |
| 异常/支持 | 结算问题邮箱 `pico_revinfo@bytedance.com`（邮件标题注明 [Payment Exception] + Organization ID / 结算单号），或控制台工单 | 同左 |

以上全部来自 PICO 官方结算文档原文。【官方】[Automatic settlement and payment](https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/) · [Complete payment information](https://developer.picoxr.com/document/distribute/complete-payment-information/)

#### 5. 商店需求侧的真实体量与 PICO 官方收入叙事

- PICO 在 2023-09-25 首届 XR 开发者挑战赛发布会上披露：下载量超 10 万的应用 **50 款**、收入超 10 万元的应用 **180+ 款**、**部分头部开发者在 PICO 年收入超 800 万元**；商店应用数从 2021-10 加入字节时的 98 款增至 2023-09-23 的 536 款，中国团队作品 100+，约 70% 为游戏；付费下载是主模式，IAP/订阅/打赏/DLC 在增长；当时海外商店收入曾连续 4 个月超过国内。【媒体/官方发布会转述】[VR 陀螺 2023-09-25](https://www.vrtuoluo.cn/537783.html) · [量子位/智源社区 2023-09-29](https://hub.baai.ac.cn/view/31206)
- 注意时间背景：这是 PICO 收缩前（2023 年底周宏伟宣布重组裁员）的峰值叙事，且"800 万"未点名开发者、未说明是流水还是净收入。2025 年中国消费级 XR 市场全年销量 **64.5 万台（+13%）**，其中 AR 终端 48.4 万台（+71%）、**VR 仅 16.1 万台创历史新低**（CINNO Research，经每经 2026-12-04 报道引用）。Space Pro 定价 ¥15,999 定位高端 MR，首批用户是高消费力极客与企业——这与 Vision Pro"小而富、愿付费"的早期结构同构，但中国 VR 基本盘更小。【媒体/数据】[每日经济新闻 2026-12-04](http://www.nbd.com.cn/articles/2026-12-03/4667529.html)
- 需求热度的最新一手信号是 B 站首发评测数据（本调研 2026-12-04 通过 B 站官方 view API 抓取，视频发布仅 2 天）：

| 视频 | UP 主 | 发布 | 播放 | 点赞 | 投币 | 收藏 | 转发 |
| :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: |
| [PICO Space Pro 上手体验：VR头显的终极答案？](https://www.bilibili.com/video/BV1KJkvzvEfP) | 极客湾Geekerwan | 2026-12-02 | 398,175 | 16,932 | 2,136 | 2,914 | 3,221 |
| [超越苹果的MR头显，会是它吗？PICO Space Pro上手](https://www.bilibili.com/video/BV1Sv1CzTEX6) | 影视飓风 | 2026-12-02 | 625,125 | 41,221 | 11,786 | 7,113 | 8,246 |
| [10 秒售罄！国产MR头显站起来了｜详细体验](https://www.bilibili.com/video/BV17DkrzBEfH) | 科技美学 | 2026-12-03 | 75,916 | 5,308 | 1,007 | — | — |
| [PICO Space Pro 首发评测｜"中体西用"最成功的一集](https://www.bilibili.com/video/BV1e312znEML) | 幽小荔 | 2026-12-02 | 44,153 | 697 | 150 | — | — |

  解读：头部媒体两条视频两天合计超 100 万播放、互动率极高（影视飓风点赞率约 6.6%、投币率约 1.9%），说明"PICO Space Pro"是当下数码圈顶级流量词；但流量集中在头部评测，**开发者视角的内容（教程、开发日志、应用实录）几乎没有竞品**——相关视频中个人创作者作品仅 7,000 播放量级，这正是我们的内容空位。视频标题中的"10 秒售罄"为媒体/UP 主说法，未见官方销量数字，列为媒体口径。

### 二、奖金、资助与官方扶持：把赛事当作"带现金的发行与关系入口"

#### 1. 2026–2027 两个大赛的现金 ROI（本报告直接核验部分）

- **中国区 PICO Space Program 2026**：总奖池口径 ¥462,400+（现金奖项合计 ¥300,000，其余为 6 台 Space Pro 与资源），最佳 PICO Spatial（Kotlin）2 组各 ¥60,000+设备、最佳 Unity Spatial 2 组各 ¥20,000+设备、最佳沉浸内容（OpenXR/Unreal）2 组各 ¥20,000+设备、优秀 Spatial 5 组各 ¥10,000、最佳创意创作者 5 组各 ¥10,000；**提交截止 2026-12-19 09:00 UTC+8**，12-26 北京大钟寺线下决赛；奖金由 PICO 代扣个税、每位获奖者须提供姓名身份证号；获奖作品须以真实信息在 Vibe Lab 发布并保持可下载，否则可被追回奖金。规则 PDF 允许同一团队提交多份不同作品。完整评分权重与材料规格见 [`../../CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md) 与 [`pico-contests.md`](pico-contests.md)。【官方】[赛事官网](https://spaceprogram-cn.picoxr.com/) · [规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)
- **海外 "Build with AI"（Devpost）**：本次用 curl 直接抓取官网确认：页面标注 **"$50,000 in cash"、"top prize of $10,000"、"Deadline: Feb 1, 2027 @ 12:00pm PST"、"Submissions are open from November 18, 2026 to February 1, 2027"、Participants 计数（首次抓取 646、2026-12-04 复核 651，实时变动）、Ages 18+、"All countries/territories, excluding standard exceptions"**；Most Viral on Social 为互动最高的 4 个帖子各奖 $500（页面 Prizes/Rules 原文）；由德国 XR Bootcamp GmbH（波茨坦）作为唯一赞助方与主办方发奖，Pico Immersive Pte. Ltd. 为品牌与硬件/软件合作方（VR.org 2026-11-21 报道与 Devpost Rules 一致）；设 Android（Kotlin Spatial）与 Unity 两赛道及 Frontier Models、Agentic Workflow、Mobile App Port、XR App Port、Most Viral on Social（4×$500）等专项，共 32 个奖项；**无需实体头显，PICO Emulator 评审**。资格地区以规则页为准（本次复核 Devpost 原文：美/加（魁北克除外）/EU-EEA/英/瑞士/土耳其等，中国大陆不在现金资格地区，团队代表须符合资格）。【官方】[Devpost 赛事页](https://pico-space-program.devpost.com/) · [VR.org 报道](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026)
- **相邻行业奖**：第十一届金陀螺奖（VR 陀螺/游戏陀螺主办，14 个 XR 细分奖项）据同仓赛事调研 **2026-12-06 报名截止**，Neon Coaster 可冲"年度最佳 VR/AR 新游"、工具类项目可冲技术创新/AI 应用类目；时间极紧，应在今天核查补报可能。【媒体】[金陀螺倒计时](https://www.vrtuoluo.net/546549.html) · [启动文](https://www.vrtuoluo.cn/546329.html)

**赛事的真实经济账**：以中国区为例，10 个 ¥10,000 档位名额 + 6 个 ¥20,000–60,000 档位，单人/小队税前奖金期望取决于作品质量，但即使只拿优秀档，税后（劳务/偶然所得代扣）仍有数千元至万元级现金，且**参赛强制产出的 <3 分钟真实实录视频、GitHub 仓库、APK、商店页正是后续所有变现通道的共用资产**；获奖带来的官方推荐位、BD 关系、媒体报道与"PICO 官方获奖作品"背书，对商店转化和外包投标的价值远超奖金本身。

#### 2. 平台直接资助的传统与当前入口

- **2022 年 Pico Developer Incentive Program**：字节设立 **1,200 万美元**基金支持 PICO Store 开发者，**单个内容最高可获 200 万美元**资助（含资金、开发支持与硬件）；明确"只面向有经验的 B2C VR 开发者，不是新手计划"，2022-10-08 开放申请、每周审核，已上线游戏走 PICO BD 对接。【媒体】[The Ghost Howls 2022-10-13](https://skarredghost.com/2022/10/13/pico-developer-incentive-program/)
- **当前状态**：旧 `developer-global.pico-interactive.com/developer-program` 入口已 404；现行对接路径是开发者控制台/分发落地页的"合作伙伴/行业方案"表单、工单与开发者关系社群（Discord/ Mentor）。Space Program 中国区决赛与线下真机日（12/4–12/18 京沪广）是面对面建立 BD 联系的最近窗口。【官方】[PICO 分发落地页](https://developer-cn.picoxr.com/distribute/)
- **创作者资助类小项目**：PICO TV × DeoVR "Create Beyond" 创作者征集（2026 周期）为每个入选沉浸式视频项目提供**最高 1,000 美元制作支持**（≤20 个项目，要求 8K+/≥30fps/≥3 分钟，交付后付款；**资助对象须为能签合同、能开发票的经营主体，个人无法开票不符合**；2026 提案截止 8-20 已过，按年/滚动举办需盯 2027 周期）。【媒体/官方公告转述】[Maidev XR 报道](https://www.maidevxr.com/vrmr/picoxr/6605/) · [DeoVR Blog 257](https://deovr.com/blog/257-deovr-x-pico-create-beyond-creator-call-with-up-to-1000-production-support)
- **PICO × 抖音「VR 全景创作计划」**（2023）：达标作品奖 500 Dou+、优秀 1,000 Dou+ 与流量扶持，TOP10 获 **5,000–50,000 元现金**及 Insta360 相机，第一名 5 万元；抖音全景视频可分发至 PICO 视频。证明"抖音创作平台→PICO 视频"的跨端通道真实存在，可作为空间视频内容的持续运营位。【媒体】[极客公园 2023-02-21](https://www.geekpark.net/news/315156)
- **机构发行通道**：PICO LBE 大空间内容发行平台（`lbe.picoxr.com/distribution`）面向线下体验店、景区、展馆；PICO 企业商店与消费者商店并列；Avatar 资产平台允许个人创作者默认获得"个人创作空间"上传 Avatar/骨架/动画（是否可直接付费未公开）。详见同仓 [`pico-dev-account.md`](pico-dev-account.md) 第八节。【官方】[LBE 发行](https://lbe.picoxr.com/distribution) · [LBE 文档](https://lbe.picoxr.com/docs/lbe/desc) · [Avatar 平台](https://developer-cn.picoxr.com/document/avatar-asset-platform/get-started-with-avatar-asset-platform/)

### 三、Vision Pro 早期独立开发者收入案例：哪些可复制，哪些是陷阱

#### 1. 平台早期的付费结构（与 PICO Space Pro 最可比的先行样本）

Appfigures 2024-02 报告（TechCrunch、9to5Mac 同日报道）：发布约两周时，700+ 款 Vision Pro 优化应用中，**Vision Pro 独占应用 52% 为付费下载**（全 App Store 仅约 5%），35% 不通过 App Store 变现，13% 提供订阅；**平均定价 $5.67**，最高价 $98（Lively Elements 元素周期表），多数定价 ≤$9.99；把所有付费应用买一遍总价 $1,089.07，仍低于头显 $3,499 起售价。加入"已适配 Vision 的 iOS 应用"后结构反转：17% 付费、**58% 靠订阅**——即**原生空间新品靠买断，跨平台成熟产品靠订阅**。【媒体/数据】[TechCrunch](https://techcrunch.com/2024/02/12/over-half-of-vision-pro-only-apps-are-paid-downloads-far-more-than-wider-app-store/) · [Appfigures 原文](https://appfigures.com/resources/insights/20240209/2-how-are-app-developers-making-money-on-the-vision-pro) · [9to5Mac](https://9to5mac.com/2024/02/12/vision-pro-app-store-paid-upfront-apps/)

RevenueCat 的 Charlie Chapman（自己做了 visionOS 环境音应用 Spatial Noise，对照 iOS 版 Dark Noise）2024-04 的复盘补充：Vision Pro 用户是高收入、早采纳、价格不敏感、主动寻找新奇体验的人群，他的 Spatial Noise 付费转化率高于 Dark Noise，多位开发者观察到同样现象；但 Benedict Evans 也记录了"买了 $10 游戏、30 秒就删掉"的低留存现实。他的建议是：**做多个小型、硬件特性专属的体验而非一个大应用；默认付费买断或一次性 IAP；定价可以先高后测；把精力投在短视频演示上**（Vision Pro 内容即使观众没有设备也有传播力）。【个人经验/行业】[RevenueCat 博客 2024-04-10](https://www.revenuecat.com/blog/growth/how-to-make-money-on-the-visionos-app-store)

#### 2. 三个有名字的早期个案

- **Christian Selig / Juno**（Apollo for Reddit 作者）：用**两周**做出 Vision Pro 第三方 YouTube 客户端 Juno，上线后进入 Photo & Video 分类前十；他在 X 称 **"Juno has officially paid for the price of my Vision Pro"**（即数天内收入覆盖 $3,499 购机成本，未披露具体金额与定价）。2026-11 的访谈摘要补充：他的 Pixel Pals 收入比 Juno 高"一个数量级"，而 Juno 这类第三方 API 客户端后来因 YouTube 政策问题被下架/争议（Techie Mag 报道）。**可复制的是"知名开发者+两周快做+强演示"的速度与社媒杠杆；不可复制的是他已有的百万级用户基数，且第三方平台 API 客户端有政策风险——我们应做自有内容/自有交互，不做依赖他人封闭 API 的客户端。**【个人经验/媒体】[TechCrunch 引述](https://techcrunch.com/2024/02/12/over-half-of-vision-pro-only-apps-are-paid-downloads-far-more-than-wider-app-store/) · [访谈摘要](https://gist.ly/youtube-summarizer/christian-selig-building-apollo-and-the-power-of-indie) · [下架报道](https://techiemag.co.uk/christian-seligs-unofficial-youtube-app-for-the-vision-pro-just-got-taken-down/)
- **Michael Sayman / News Ticker**：前 Meta 工程师的 Vision Pro 新闻滚动应用，数天内冲到 iPhone+Vision Pro 付费新闻榜第 3、随后新闻类第 1，获得数千下载；但他随后表示在 Apple 改善搜索与发现机制前暂停 Vision Pro 投入，名言 **"The window of opportunity here is nuts"**。**教训：早期榜单红利真实但发现机制脆弱，不能把首发流量当作可持续渠道。**【媒体】[TechCrunch](https://techcrunch.com/2024/02/12/over-half-of-vision-pro-only-apps-are-paid-downloads-far-more-than-wider-app-store/)
- **kan.kikuchi / Chupa Chupa VR**（日本个人开发者，跨 Steam/Quest）：完整年度账目（2020-08-14–2021-08-13）全部 VR 游戏与 DLC 销售额 **5,913,887 日元**（按月均汇率折美元约 4 万），利润（销售额−Steam 手续费−退款）**4,490,828 日元**（约 3.3 万美元）；80%+ 收入来自一款核心钩子极强、市场上几乎无同类的怪趣小游戏；他复盘失败作 SLASH OF BULLET 时指出：用熟悉的"未来都市+机器人+剑"题材就会被拿来和大量同类正面比较，商店页没有差异化就卖不动；正确做法是开发前用 Steam 商店页测愿望单、做"难以被比较"的核心玩法、回归自己最懂的日本市场与动漫审美、设计 DLC 与更高定价的完整作品。**这是与我们资源结构最接近的基准：一个人+差异化小品类，年净收入 3 万美元量级可以覆盖基本生活，但不构成暴富。**【个人经验】[原始账目博客](https://kan-kikuchi.hatenablog.com/entry/VR_2021_Profit)

#### 3. 一年后的退潮与对 PICO 的映射

- 2025-02 CNBC 援引 Appfigures：Vision Pro 应用数从 Apple 2024-08 宣称的 2,500 款降至 **1,900 款（-24%）**；郭明錤称首年销量目标从 80 万台下修至 45 万台；The Information 报道 Apple 大幅减产并暂停下一代头显研发。【媒体/数据】[Daily Upside 2025-02-23](https://www.thedailyupside.com/technology/big-tech/apples-vision-pro-headset-loses-25-of-app-developers/)
- 2026 年的游戏开发者复盘（GamineAI）结论与上述数据一致：Vision Pro 是"高价、低量"平台，适合**高定价小众作品、短空间体验、工具/创意应用、健身/移动类 MR，以及客户项目、品牌合作、装置、资助与咨询**； solo 开发者把商店销售作为唯一回本手段风险很高；建议"一个月微体验原型→第二个月作品集→再决定是否产品化"的三阶段节奏。【行业分析】[GamineAI 2026](https://www.gamineai.com/blog/apple-vision-pro-year-one-review-game-developers-2026)

**对 PICO Space Pro 的映射判断**：PICO 与 Vision Pro 的早期结构高度相似（高价旗舰、极客首批用户、应用稀缺、官方重金补生态），但有三个不同变量：① PICO 有中国 VR 存量用户与 ¥3,000–6,000 价位的 PICO 4 Ultra 基本盘，商店可触达的不只是 Space Pro 新机用户；② PICO 官方正处于"重建生态、急需标杆"的强激励期（赛事+Vibe Lab+BD 资助传统），开发者拿到官方资源的概率高于 Vision Pro 早期（Apple 几乎不做开发者现金扶持）；③ 中国 B2B/企业 MR 需求（1.3 万企业客户、具身智能 10 倍增长）是 Vision Pro 生态没有的现金流层。因此我们的策略应是"**用 Vision Pro 式的付费小矩阵吃早期 C 端红利，用 PICO 特有的赛事/官方/B2B 通道拿确定性收入**"。

### 四、内容变现：B 站、YouTube 与"开发者 IP"的真实单价

#### 1. B 站：广告分成是零钱，充电/商单/直播才是收入

- **创作激励计划**：2018 年 1 月上线，第三方费率整理（ytmoneycalculator，2026-08-27 更新）称国内计划基础单价约 **¥1–5/千播放**，再乘品类系数（知识类约 1.3x、娱乐约 0.8x）与"三连"互动系数；该来源并称**自 2024-03-18 起视频基础激励设单创作者每月 ¥2,000（约 $278）封顶**。本次核查用无头浏览器渲染了 B 站官方《视频创作激励年度计划 Q&A（2024版）》，其 Q4 原文为"UP主的创作激励收入含视频基础激励、广告分成收入、活动激励。其中，视频基础激励每月最高可获2000元，广告分成收入、活动激励不受基础激励月收入上限的影响"——即 **¥2,000/月上限已获官方原文确认，但口径仅为"视频基础激励"，广告分成与活动激励不在封顶范围内**；"2024-03-18"生效日期、¥1–5 单价与品类系数仍仅见第三方整理，**建议在 B 站创作者中心-创作激励内核对 2026 现行规则**。同来源称 2025 年 B 站通过各变现产品向近 300 万创作者分出超 **¥80 亿（约 $11 亿）**。【官方/第三方整理】[官方 Q&A（2024版，2026-12-04 渲染核验）](https://www.bilibili.com/blackboard/activity-N13czQtWTg.html) · [B 站费率分析 2026-08](https://ytmoneycalculator.com/blog/bilibili-pay-per-1000-views/)
- **充电（粉丝赞助）**：官方《充电计划用户协议》明确 UP 主授权 B 站代收赞助，**B 站收取费用总额的 30% 作为服务费**，UP 主名义所得为 70%（再扣税费）；按月结算上月"电能"对应金额，提现至实名银行账户；个人参与者须满 16 周岁并完成实名；协议不保证任何收入。iOS/安卓渠道内购买可能另有渠道费（协议未列明）。【官方】[充电计划用户协议](https://www.bilibili.com/html/charge_plan_user_information.html)
- **其他 B 站收入层**：花火商单平台（品牌广告撮合）、直播礼物、包月充电专属视频（2023 年推出后媒体报道反响偏冷，适合核心粉丝而非大众变现）、课堂/课程、工房带货。对我们而言，B 站的首要 KPI 不是激励金而是**粉丝资产与商单/外包线索**：一条 10 万播放的 PICO 开发视频，按行业商单基准（见 YouTube 节同类报价）可对应数千至数万元的品牌合作或项目咨询线索。
- **爱发电与 B 站的配合**：爱发电创始人 2019 年撰文专门建议游戏开发者开通爱发电，给出的实操路径是：注册→申请创作者→把爱发电链接挂到微博/B 站简介/Steam 商店页并向官方账号 `@afdian` 验证→设置月度发电档位（鸣谢、冠名、早期群、专属更新、Steam Key 自动回复发货、实体奖励）；文中列出《兰岛物语》《拣爱》《HAAK》《斩妖 Raksasi》等十余个国产独立游戏团队在用。【个人经验/平台创始人】[奶牛关文章](https://cowlevel.net/article/2059760)

#### 2. YouTube：门槛、分成与科技类 RPM

- **YPP 门槛（2026 现行，2027-02 上调）**：早期权限（会员、Super 系列、Shopping）需 **500 订阅**+90 天内 3 条公开上传+过去 12 个月 3,000 有效观看小时（或 90 天 300 万 Shorts 观看）；广告+Premium 需 **1,000 订阅**+4,000 小时（或 90 天 1,000 万 Shorts）；**2027-02-01 起新申请广告权限升至 8,000 小时或 2,000 万 Shorts**（已在计划内者不受影响）。【媒体/规则整理】[Influencer Marketing Hub 2026-10-13](https://influencermarketinghub.com/youtube-monetization/)
- **分成比例**：长视频/直播观看页广告创作者分 **55%**；Shorts 广告收入入池后按有效播放分配、创作者分池内 **45%**；频道会员与 Super 系列创作者分 **70%**（扣除销售税与 iOS 渠道费后）。
- **单价基准（2025 年表，2026-03 更新）**：科技与效率类 CPM **$8–30**、RPM **$3–12**（即百万播放约 $3,000–12,000）；游戏类 RPM 仅 $0.5–3；Shorts 创作者平均约 **$30–200/百万播放**。同来源的赞助报价基准：单条视频 1–2.5 万播放 $300–1,000、2.5–10 万 $1,000–5,000、10–50 万 $5,000–15,000、50 万+ $15,000+。【媒体/行业数据】[SERP Wizard 2026-03](https://www.serpwizard.com/how-much-does-youtube-pay-creators-in-2026/)
- **对我们的含义**：PICO 全球赛（Devpost）强制要求 <3 分钟 YouTube 真实实录视频且社媒奖要求在 X/LinkedIn/Instagram/TikTok/YouTube 带 `#PICOSpaceProgram` 发帖——**内容资产是参赛的硬交付物，不是额外负担**。建议 B 站与 YouTube 双发（B 站吃国内首发流量与充电/商单，YouTube 吃全球赛评审、海外开发者与 2027 年 PICO 海外上市后的流量），视频形式固定为"15 秒空间奇观+开发过程+真实运行+架构/数据"的开发者日志。

### 五、直接赞助与开源商业化：爱发电、GitHub Sponsors 与"开源加分"的变现闭环

| 通道 | 平台抽成 | 创作者到手 | 结算/门槛 | 适合的内容 | 来源 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **爱发电** | 合计 **6%**（订阅场景含 1% 支付通道费+5% 平台服务费；CreatorCut 引官方 Creator FAQ 2025-12） | **94%（税前）** | 每月 1 日后可提此前全部收入；填支付宝账号；多月赞助按月分摊结算；创作者自定档位 | 开源套件赞助、游戏众筹式支持、专属更新/Key/冠名 | [CreatorCut](https://meltflake.com/creatorcut/platform/afdian/) · [奶牛关/创始人文](https://cowlevel.net/article/2059760) |
| **GitHub Sponsors（个人赞助者）** | **GitHub 不收平台费** | **100%** 到被赞助开发者/组织 | 收款人须在 GitHub 支持的地区；税务表单按地区处理（中国大陆收款路径需在开通时实测，列待验证） | pico-space-pro-kit、四个 XR 开源仓库的 Maintainer 赞助 | [GitHub Docs](https://docs.github.com/en/sponsors/getting-started-with-github-sponsors/about-github-sponsors) |
| **GitHub Sponsors（组织赞助者）** | 最高 **6%**（3% 信用卡处理+3% GitHub 服务费）；改用发票账单可省 3% 卡费 | 约 94%+ | 同上 | 企业赞助开源工具/定制支持 | 同上 |
| **B 站充电** | **30%** 服务费 | 70%（税前，渠道费另计可能） | 月结、实名银行卡、满 16 岁 | B 站粉丝直接支持 | [官方协议](https://www.bilibili.com/html/charge_plan_user_information.html) |

闭环设计：开源仓库 README 顶部放"如果这个工具帮到你：GitHub Sponsors / 爱发电"，赞助档位对应**非商业化的荣誉与轻权益**（赞助者名单、优先 Issue 响应、专属插件示例、Early Access 测试 Key）；**核心工具保持 MIT/Apache 免费**（这是中国区大赛"开源可二次开发额外加分"和全球赛 Best Agentic Workflow 的评分点），把收费放在**企业支持、定制插件、托管服务与行业方案**上——赞助是社区健康度指标与高毛利零钱，真正的商业化在 B2B。

### 六、外包与 B2B 定制：确定性最高的现金流层

#### 1. 中国 XR/MR 定制市场的价格锚点

- 北京 AR 服务商 2026-11-20 的报价科普：基础 AR（图像识别+简单旋转 3D 模型）**"几万块能起步"**；中等交互 AR（按钮、动画序列、多识别图）**"八到十五万上下"**；大型/高级 AR（空间追踪、SLAM、多场景联动、定制 UI 与后端）**"二十万到五十万甚至更高都正常"**；价格受视觉/交互复杂度、是否含策划/建模/动画/测试/部署/维护、模型精度、目标平台（iOS/安卓/微信小程序/AR 眼镜）、测试设备数量、北京人力成本、商用音乐/扫描/现场调试、后续维护与版权归属影响。【行业/服务商】[光影魔炫 via1688 2026-11-20](https://www.via1688.cn/article/1418.html)
- B2B 平台挂牌的低端 MR 交互开发有 **¥5,000/份起**的模板化报价（八方资源网供应商页），说明市场存在"模板 demo 几千元、定制项目几十万"的巨大分层；猪八戒网有 AR/MR 外包专区与大量服务商。【行业平台】[八方资源网](https://info.b2b168.com/s168-320652039.html) · [猪八戒 AR/MR 外包](https://www.zbj.com/dp/vrdc/u1/)
- 国际市场 AR/VR 企业应用开发报价普遍为数万至数十万美元级（Kanopy Labs、Cubix 等 2026 成本指南），若通过海外 Devpost 曝光与 GitHub 获客，可承接海外远程项目，报价显著高于国内。【行业】[Kanopy Labs 2026 成本指南](https://kanopylabs.com/blog/how-much-does-it-cost-to-build-an-ar-vr-enterprise-app)

#### 2. PICO 生态内的 B2B 需求证据

- 每经 2026-12-04 现场报道：PICO 官方称已服务 **1.3 万家企业客户**；2026 年具身智能相关业务量同比增长约 **10 倍**；具身智能合作企业超 **160 家**，场景包括具身智能遥操作与第一人称数据采集；Space Pro 企业版与消费版同日发售，B 端被定位为"第二增长曲线"；产品负责人马杰思强调企业版为核心应用方向。【媒体】[每日经济新闻](http://www.nbd.com.cn/articles/2026-12-03/4667529.html)
- 官方渠道承接：PICO **企业商店**（与消费者商店双区构建，企业应用若上消费者商店会被拒）、**LBE 大空间发行平台**（线下场馆内容发行）、合作伙伴/行业方案表单。【官方】[渠道类型](https://developer-cn.picoxr.com/document/distribute/channel-types/) · [LBE](https://lbe.picoxr.com/distribution)
- 对我们的现实打法：不需要成立公司才能接小单（个人可签技术服务合同、按劳务报酬纳税；大额/企业客户通常要求对公与发票，届时注册个体工商户或有限公司即可，同仓账号报告整理了游戏版号与主体资质路径）。先用"参赛获奖作品+开源套件+真机演示视频"做作品集，瞄准四类预算明确的客户：**文旅/展馆的 MR 导览与大空间体验**（对应 ¥20–50 万档）、**企业培训/无障碍/会议空间化**（HoloVoice/OpenLark 方向，¥8–15 万档）、**品牌营销 MR 小应用**（GazeDrop/互动小品方向，¥3–10 万档）、**具身智能遥操作/数据采集的空间客户端**（NetSight/Persona 方向，赛道增速最快）。

### 七、现实可行的 12 个月路线图（含收入组合假设）

> 以下金额为基于上述公开单价与案例的**规划推演**，不是收益承诺；转化率假设需用前 90 天真实数据校准。

**阶段 0｜冲刺期（2026-12-04 → 12-19，约 2 周）：把奖金与交付物一次性做齐**

1. 今天核查金陀螺奖（12-06 截止）能否补报；完成中国区 Space Program 报名与组队（1–4 人），按"2 主攻+1 梯队"提交：主攻建议 NetSight MR（真 MR 多窗口+网络雷达，创新/技术分）与 HoloVoice XR（离线空间字幕+无障碍，评审甜区），梯队 GazeDrop XR（视觉奇观最强、视频传播性最好）；Neon Coaster 按规则字面可能不属于三条 SDK 赛道（WebXR 薄壳），先在社群确认参赛形态，同时备投金陀螺游戏类。
2. 每个作品补齐：锁定 Commit ID、R1001 分层图标与规定海报、30 分钟 soak 记录、<3 分钟真实实录视频（前 15 秒痛点+空间奇观）、零后端 Demo 模式、MIT/Apache 许可证与 README 一键复现。
3. 同步注册海外 Devpost 账号与 PICO 海外区开发者账号（两个区域账号互不冲突），把同一批作品按英文材料投 2027-02-01 截止的全球赛（无设备可用模拟器），重点勾 Best Agentic Workflow / Frontier Models 专项。
4. 收入预期：奖金为彩票型（¥0–14 万/队量级），但交付物资产与官方曝光是确定收益。

**阶段 1｜上架与内容冷启动（2026-12 下旬 → 2027-02，约 2 个月）**

1. 完成中国区个人组织认证+抖音 UID 收款、海外区组织+银行/税务资料；签付费分发协议；用 Vibe Lab 走极速通道发布免费体验版，再以 PICO Store Early Access 标签提交付费版（周四发布日节奏）。
2. 定价实验（参考 Vision Pro 均价 $5.67 与 PICO 中国消费力）：小工具/小品中国区 **¥12–30**、海外 **$4.99–9.99** 买断；Neon Coaster 完整游戏 **¥18–38 / $9.99–14.99**；先定中高价位，用促销/折扣测试弹性；HoloVoice 若有持续模型/云成本，上非消耗 Pro 解锁或月度订阅（海外区先行）。
3. 开通爱发电与 GitHub Sponsors，README/视频简介挂链接；建立 B 站+YouTube 双频道"PICO Space Pro 开发者日志"，每周 1 条：参赛实录、CLI 打包/16KB 对齐/R1001 图标等硬核教程（这类内容竞争极少且精准吸引开发者与官方）、作品演示。
4. 收入预期：商店首月以验证转化为主（个位数到数千元）；赞助月入 ¥0–2,000；内容激励可忽略（B 站封顶 ¥2,000/月）。

**阶段 2｜B2B 变现与官方关系（2027-03 → 2027-06，约 4 个月）**

1. 把 7 个项目重组为 3 个可报价方案包：①"空间协作与无障碍套件"（HoloVoice+OpenLark 客户端+NetSight，面向企业培训/会议/无障碍）；②"MR 品牌互动与文旅体验"（GazeDrop+空间小游戏+环境模板，面向品牌/展馆）；③"空间游戏与大空间发行"（Neon Coaster+LBE 对接）。制作中英双语能力页、3 分钟 demo、报价单模板（参考 ¥8–15 万中档、¥20–50 万高档锚点，首单可让利换案例与授权）。
2. 通过 Space Program 决赛/社群/工单对接 PICO BD，申请 Developer Program 资助或合作伙伴资源；盯 2027 年 DeoVR×PICO 创作者征集（若要拿 $1,000 资助需准备经营主体/发票）；向 LBE 平台提交 Neon Coaster 与 2–3 个场馆方案。
3. 内容频道冲到 B 站 1–5 万粉/YouTube 1,000 订阅（开 YPP），开始接花火/品牌商单与 XR 工具赞助；把外包案例做成复盘视频反哺获客。
4. 收入预期：签下 1–2 个 ¥8–30 万项目即覆盖全年投入；商店矩阵累计 ¥1–10 万；内容+赞助 ¥1–5 万。

**阶段 3｜产品化与主体化（2027-07 → 2027-12）**

1. 把验证过的付费产品持续迭代（订阅/IAP、多语言、年度更新），形成"免费引流版+付费 Pro"矩阵；中国区商业化游戏若要正规发行，注册有限公司、办软著并对接有版号的出版单位/PICO 发行合作（流程约 6–10 个月，见同仓账号报告），或先以海外区为主市场。
2. 若 B2B 需求稳定，把定制中沉淀的通用能力产品化（如 pico-space-pro-kit 的企业版 CLI/CI 插件、空间字幕 SDK、MR 雷达组件），按企业授权/支持合同收费。
3. 参加 2027 年新一届 PICO Space Program 与金陀螺，用已上线数据（销量、评分、企业案例）冲击更高奖项与官方年度评选。
4. 全年现实目标：**现金收入 ¥10 万–60 万**（B2B 占一半以上），乐观情形（商店爆款/官方资助/大单）**¥100 万+**；参照系是 kan.kikuchi 单人 VR 年净收入约 3.3 万美元、PICO 官方称 180+ 应用年收入超 10 万元（2023 口径）——我们的组合（多项目+真机+AI 工作流+B2B）上限应高于单一独立开发者。

---

## 值得对标与复刻的变现样本（Clone Candidates）

| 样本 | 是什么 / 可复刻点 | 变现与价格（已核实部分） | 用到的能力/API | 来源 |
| :--- | :--- | :--- | :--- | :--- |
| **Juno（Christian Selig）** | Vision Pro 第三方 YouTube 客户端；两周开发、强社媒发布，数天赚回头显钱；教训是勿依赖他人封闭 API | 上线初期付费/定价未在报道中列明；开发者自称收入覆盖 $3,499 头显 | YouTube Data API（非官方，后遭政策风险）、visionOS | [TechCrunch](https://techcrunch.com/2024/02/12/over-half-of-vision-pro-only-apps-are-paid-downloads-far-more-than-wider-app-store/) |
| **News Ticker（Michael Sayman）** | Vision Pro 空间新闻滚动应用；借榜单红利数天到新闻类第 1、数千下载；验证"小而美+快发布+社媒" | 数千下载；定价未找到公开来源 | 新闻数据源、SwiftUI/RealityKit | 同上 |
| **Spatial Noise（Charlie Chapman）** | 把 iOS 环境音应用 Dark Noise 空间化；付费转化率高于手机版；"多个小应用+高定价+短视频"策略范本 | 付费买断（具体价未核实）；Appfigures 同期 VP 应用均价 $5.67 | visionOS、音频引擎 | [RevenueCat](https://www.revenuecat.com/blog/growth/how-to-make-money-on-the-visionos-app-store) |
| **Chupa Chupa VR（kan.kikuchi）** | 日本单人开发者的差异化怪趣 VR 小游戏；年度流水 ¥591 万日元、净利 ¥449 万；愿望单验证+难比较的核心钩子 | Steam 买断（具体单价在来源图片中未提取）；80%+ 收入来自该作 | Unity、Steam 分发、DLC | [账目博客](https://kan-kikuchi.hatenablog.com/entry/VR_2021_Profit) |
| **Penthouse at Stellacropolis City** | PICO Store 上的"可售卖虚拟环境"应用，明确支持 PICO Space Pro；证明环境/壁纸类可做成完整付费 App | **$4.99**（商店详情页，2025-05-19 更新） | PICO Store、空间环境/双大屏观影 | [PICO 全球商店页](https://store-global.picoxr.com/en/detail/3/7428142646092365860)（经同仓 pico-dev-account 核验） |
| **heyVR.io** | 首个以 Web App/PWA 形态上架 PICO Store 的应用（WebXR 游戏门户，2024-07）；免 APK 通道的成功样本 | 平台型/免费+游戏分发 | WebXR、PWA、WebSpatial | [PICO 官方博客](https://developer.picoxr.com/zh/blog/oru5hv2u/)（经同仓报告核验） |
| **超燃一刻（上海星为棋）** | PICO 免费榜 TOP1 的健身/运动 VR 应用；善用 PICO 提供的抖音热歌与官方课程资源；社区用户 5 个月减重 20kg 的传播故事 | 免费榜（变现模式未披露） | PICO SDK、抖音音乐资源、健身内容 | [量子位/智源](https://hub.baai.ac.cn/view/31206) |
| **First Person Tennis / SwordTrip / GoGoFight 等 PICO 独立开发者证言群** | PICO 官方博客集中展示的 indie 成功案例：移植后性能反超、公平推荐、国内+海外双市场、线下网球赛事合作 | 未披露具体收入 | Unity/Unreal 移植、PICO Store | [PICO 官方博客](https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/) |

---

## 可落地的点子（按价值排序，含做法与所需能力）

### 1. 12/19 前完成中国区大赛"2+1"投稿包并同步投全球赛（价值：奖金+背书+流量，确定性最高）

- **做法**：按阶段 0 清单把 NetSight、HoloVoice、GazeDrop 做成带 Commit ID、30 分钟 soak、<3 分钟实录视频、零后端 Demo 的参赛包；Neon Coaster 先确认赛道归属；英文材料投 Devpost（2/1 截止，模拟器可评审），社媒帖带 `#PICOSpaceProgram` 冲 Most Viral 奖。
- **所需能力**：Kotlin Spatial Compose / WebSpatial 打包与 R1001 素材合规（仓库 `pico-space-pro-kit` 已有预检脚本）、录屏剪辑、英文文案、赛事规则核对。
- ** effort：M**（2 周高强度）｜**目标项目**：NetSight MR、HoloVoice XR、GazeDrop XR、Neon Coaster XR、pico-space-pro-kit CLI

### 2. "PICO 开发者赚钱/开发日志"双频道内容矩阵（价值：流量杠杆+商单+外包线索+参赛交付物）

- **做法**：B 站+YouTube 每周 1 更，固定栏目：①《用 AI Agent 给 PICO Space Pro 写空间应用》（CLI/pico-cli 实战）；②《Space Pro 真机踩坑》（16KB 对齐、R1001 图标、眼手交互）；③项目实录与收入复盘（学 kan.kikuchi 公开账目，建立信任）。首发期蹭"PICO Space Pro"搜索流量（头部视频百万播放证明词热），开发者向内容空位明显。
- **所需能力**：录屏/投屏（PDC）、剪辑、字幕（可用 HoloVoice 自身做字幕）、选题与持续更新；不需要露脸。
- **effort：M**（持续）｜**目标项目**：pico-space-pro-kit CLI 及全部项目

### 3. 付费小应用矩阵 + Early Access 定价实验（价值：C 端长尾期权，Vision Pro 式早期红利）

- **做法**：把 GazeDrop（免费+一次性 Pro 解锁：多设备/大文件/中继）、HoloVoice（免费本地字幕+Pro 多语言/云端模型/会议纪要导出，海外订阅）、NetSight（免费雷达+Pro 协议导出/企业版）、Neon Coaster（买断 ¥18–38/$9.99）、空间环境/壁纸包（$4.99 档，对标 Penthouse）按"多小应用、先高定价、促销测弹性"上架；中国区先走 Vibe Lab→Early Access，海外区同步正式商店。
- **所需能力**：PICO IAP/Entitlement 接入、定价与促销、商店素材与本地化、退款与客服流程。
- **effort：M**｜**目标项目**：GazeDrop、HoloVoice、NetSight、Neon Coaster、新环境包

### 4. 开源赞助层：GitHub Sponsors + 爱发电双入口与赞助权益设计（价值：高毛利社区收入+开源加分闭环）

- **做法**：所有仓库 README 加赞助徽章与爱发电链接；设计 ¥10/30/100 月档权益（名单、Key、优先支持、插件示例）；用 `pico-space-pro-kit` 的 MIT 工具链吸引开发者用户，把赞助与"企业支持/定制"咨询入口分开；每月公开一次赞助与收入复盘。
- **所需能力**：GitHub Sponsors 开通（收款地区实测）、爱发电创作者认证（需把主页链接挂到外部页面验证）、权益自动化（Key 自动回复）。
- **effort：S**（1–2 天搭建，长期运营）｜**目标项目**：pico-space-pro-kit CLI

### 5. 三个 B2B 方案包 + 主动投标（价值：现金流主力，单笔 ¥8 万–50 万）

- **做法**：包装"空间协作与无障碍套件""MR 品牌互动/文旅方案""空间游戏 LBE 发行"三个能力页与报价单；通过 PICO 合作伙伴表单、Space Program 决赛 BD、LBE 平台、猪八戒/行业社群获客；首单以合理低价换标杆案例与可公开授权；同步准备个体工商户/公司主体与发票能力。
- **所需能力**：方案撰写、客户沟通、项目交付管理、跨 Kotlin/Unity/WebSpatial 的全栈 XR 交付、合同与税务基础。
- **effort：L**｜**目标项目**：Persona、Buffin、OpenLark 客户端、NetSight、HoloVoice、GazeDrop、Neon Coaster

### 6. Neon Coaster 的 LBE/街机化与行业奖冲刺（价值：机构发行+赛事+游戏品类背书）

- **做法**：把 90fps 过山车做成可部署到线下体验店/景区的版本（多人排队、计费、手柄/体感、运维后台），提交 LBE 发行平台与金陀螺游戏类；同时上架商店买断；准备 30 分钟稳定性与性能数据作为商务材料。
- **所需能力**：性能优化、线下部署与计费、商务对接。
- **effort：M**｜**目标项目**：Neon Coaster XR

### 7. 面向具身智能/企业的空间数据与遥操作客户端（价值：踩中 PICO 官方 10 倍增速赛道）

- **做法**：基于 NetSight 的局域网设备发现与 HoloVoice 的空间音频/字幕能力，做"Space Pro 第一人称遥操作/数据采集"参考客户端（多窗口监控、低时延串流、标注工具），对接 160+ 家具身智能合作企业的需求；先以开源参考实现建立技术品牌，再接定制。
- **所需能力**：低时延视频串流（DP/ALVR/Moonlight 经验在仓库已有文档）、网络协议、企业级稳定性。
- **effort：L**｜**目标项目**：NetSight、HoloVoice、pico-space-pro-kit

### 8. 空间 UI/图标/环境模板的资产化（价值：边际成本低的被动收入与获客）

- **做法**：把参赛打磨出的 R1001 分层图标生成流程、Cloud Crystal 空间 UI 组件、Space Pro 适配的虚拟环境做成模板/资产，通过 PICO Avatar/资产通道（若开放付费）、GitHub+爱发电、或商店"环境 App"形态（$4.99）分发；同时作为 CLI 的 `spacepro icon`/lint 能力吸引开发者。
- **所需能力**：设计系统、PICO Spatial Plugin、资产打包。
- **effort：S–M**｜**目标项目**：pico-space-pro-kit CLI、新资产包

---

## 对现有项目的启示

- **pico-space-pro-kit CLI（开源工具链）**：它是整个矩阵的"信任入口"和赛事开源加分载体，应坚持 MIT 免费、把 `doctor/preflight`、16KB 对齐校验、R1001 图标生成、soak 测试、零泄漏审计做成可一条命令复现的流水线；商业化不放在工具本身，而放在 GitHub Sponsors/爱发电、企业 CI 插件与定制支持、以及"用 kit 交付的外包项目"。内容上，"我用自研 CLI 带上千 Agent 开发 PICO 应用"的工作流叙事直接对应全球赛 Best Agentic Workflow 专项奖与开发者频道选题。
- **GazeDrop XR（注视互传）**：核心钩子天然具备"难以被横向比较"的差异化（对标 kan.kikuchi 方法论）和极强的视频表现力（四符文注视传输），是冲创新分与社媒奖的首选；变现用免费+一次性 Pro（更大文件/中继/多端），并可包装为品牌活动的 MR 互动小品承接外包；注意眼动交互必须遵守"未捏合不触发"的官方隐私规范，避免审核与体验风险。
- **HoloVoice XR（离线空间字幕/语音）**：落在历届获奖甜区"无障碍/听障"与 AI 模拟/教育训练交叉点，赛事评分与媒体故事性兼备；离线模型是隐私与无后端 Demo 的优势；变现路径最适合订阅（多语言、云端大模型、会议纪要）与 B2B（企业会议、无障碍合规、培训），也是"空间协作套件"方案包的核心组件；可作为我们自己视频的字幕工具形成自举内容。
- **NetSight MR（局域网多协议雷达）**：技术深度与"真 MR 多窗口"最符合中国区空间应用赛道的多窗口红线与创新权重；开发者/极客受众与 B 站数码流量高度重合，是内容频道的明星项目；变现走免费 Pro 升级+企业版（协议导出、资产台账、具身智能设备发现），并直接作为具身智能/企业方案的技术底座。
- **Neon Coaster XR（90fps 过山车）**：最像 kan.kikuchi 式"小而美差异化游戏"的 C 端买断候选，定价 ¥18–38/$9.99 档；但需先解决两个合规/赛道问题：①它是 Three.js/WebXR+薄 Android 壳，按中国区官方规则 PDF（2026-12-04 核对）的三条赛道/四种作品类型字面，可能不属于 Kotlin Spatial/Unity Spatial/Unity XR/Unreal XR 任一作品类型，需向官方确认 WebXR 作品参评路径；②中国区商业化游戏涉及版号资质（自然人无法申请），短期以海外区为主市场、中国区走 Vibe Lab/Early Access 创意验证或与有资质发行方合作；中期对接 LBE 平台做线下发行是比商店更大的收入层。
- **Persona / Buffin / OpenLark 客户端**：这三个是 B2B 方案包的"成品证据"。Persona 类 AI 陪伴/人格应用有持续模型成本，适合订阅/IAP（海外先行）与情感/教育垂直定制；Buffin 的设备联动（自动配对、E2EE）适合"硬件+软件"捆绑或智能硬件厂商合作；OpenLark 空间客户端直接对应企业飞书/Lark 协作场景，是企业培训/会议/无障碍方案的敲门砖——对外材料中只描述通用"企业协作空间客户端"能力，不涉及任何内部信息。三者都应补齐零后端 Demo 模式与 <3 分钟实录，作为赛事与外包投标共用资产。
- **空间小游戏矩阵**：按 RevenueCat/Chapman 的"多个小应用"策略，把每次 hackathon/Agent 发散的小品沉淀为可上架的付费小体验（每个 1–2 周工作量、$4.99 档），用组合覆盖不同关键词与推荐位；每个小品都强制产出一条演示视频，形成内容流水线；用商店 Bundle 打包提升客单价。
- **跨项目共用的变现基础设施**：统一的商店主体与收款（中国区个人+抖音 UID、海外区银行+税号）、统一的爱发电/GitHub Sponsors 入口、统一的 B 站/YouTube 频道与视频模板、统一的报价单与方案页、统一的"收入复盘"公开内容——这些是把七个项目从"作品集合"变成"收入组合"的粘合剂。

---

## 待验证

1. **PICO 商店固定分成比例**：官方公开文档与协议页未写百分比，结算单含逐单 Sharing ratio；需在签约/首单结算后用真实数字校准 70% 假设，或开工单询问 `pico_revinfo@bytedance.com` / 开发者支持。
2. **中国区 IAP/DLC 对个人开发者与游戏类目的实际开放范围**：IAP Pack 文档完整存在，但同仓调研读到《应用信息审核标准》有"CN 暂不支持 IAP/DLC"表述；需提工单或在控制台 Add-Ons 页面实测。
3. **最低付款门槛金额**：结算文档只说"达到最低支付门槛自动结转"，未给数字；需在收款信息页或工单确认。
4. **GitHub Sponsors 对中国大陆收款人的支持路径**（Stripe/PayPal/银行）与税务表单（W-8BEN 等）实操；爱发电提现到支付宝的当前规则与税费代扣细节以创作者后台为准。
5. **B 站创作激励单价（¥1–5/千播放）、品类系数与 2024-03-18 生效日期**仍来自第三方整理站；¥2,000/月"视频基础激励"上限已经官方《视频创作激励年度计划 Q&A（2024版）》Q4 原文核验（2026-12-04 无头浏览器渲染抓取；广告分成/活动激励不受该上限约束）；2026 现行规则与具体生效日期仍需在 B 站创作者中心核对。
6. **金陀螺奖第十一届报名是否仍可补报/延期**（同仓调研称 2026-12-06 截止）：今天内查官网或联系组委会。
7. **Neon Coaster（WebXR/Three.js 薄壳）能否报名中国区 Space Program 三条 SDK 赛道**，还是只能以 Vibe Lab 作品/创意创作者赛道或海外 Devpost（Android Track 要求 Kotlin Spatial SDK、Unity Track 要求 Unity——WebXR 形态同样需要向官方确认）参评。
8. **中国区商业化游戏的版号/资质执行口径**：PICO 提审表单是否强制版号、个人付费游戏与企业游戏的材料差异，需以 PICO 审核工单回复为准；游戏合规流程参考同仓 `pico-dev-account.md` 引用的游企帮指南。
9. **PICO 当前 Developer Program/资助计划入口与额度**：2022 年 $12M 计划旧链接已 404，现行资助需通过合作伙伴表单/BD/社群确认；DeoVR×PICO 2027 周期的时间与主体要求需盯 DeoVR 博客。
10. **PICO Space Pro 实际销量/售罄数据**："10 秒售罄"仅为 UP 主视频标题口径，官方与 CINNO/IDC 尚未发布 Space Pro 销量；本报告所有市场规模判断基于 2025 年中国 XR 整体数据与首发内容热度。
11. **Reddit/论坛一手开发者收入帖**：本次调研环境对 Reddit JSON（403）与 PICO 论坛 React 壳抓取受限，未取得 r/VisionPro、r/PicoXR 上的一手收入自述；建议后续用 ego-browser 登录态人工补充 10–20 个开发者收入帖作为中位数校准。
12. **COI/参赛合规**：若团队成员与赛事主办方、平台方或其关联实体存在雇佣/关联关系，报名现金奖项前须完成所在机构的外部参赛与领奖合规审批；中国区奖金涉及实名与个税代扣，海外 Devpost 现金奖有合格地区限制。

---

## 来源表

| 标题 | URL | 日期/版本 | 要点 |
| :--- | :--- | :--- | :--- |
| PICO Now Supports Self-Publishing and Paid App Distribution for Individual Developers（官方博客） | https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/ | 页面内嵌时间戳 2023-06；2026-12-04 抓取 | 个人开发者全线上自助发布与付费分发；indie 证言；优质内容推荐/促销资源 |
| Automatic settlement and payment（PICO 官方文档） | https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/ | 2026-12-04 抓取 | 月报 15 日前、20 日打款；门槛未公开；CN 个人代扣个税+抖音 UID；海外 10% 新加坡 WHT+COR 协定；pico_revinfo@bytedance.com |
| Complete payment information（PICO 官方文档） | https://developer.picoxr.com/document/distribute/complete-payment-information/ | 2026-12-04 经同仓报告核验 | 抖音钱包/实名银行卡；海外 SWIFT/IBAN；税务信息 |
| 应用分发概览（PICO 中国文档） | https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/ | 含"自 2025 年 4 月起个人可自助上架并分发付费内容" | 十步流程；组织审核约 1 工作日；审核 5–7 工作日；按月结算 |
| 简介：应用内购买服务 IAP Pack（PICO 中国文档） | https://developer-cn.picoxr.com/document/platform_service/iap-intro/ | 2026-12-04 抓取 | 消耗型/非消耗型/自动续期订阅；SKU/Add-on；系统收银台 |
| 发布正式应用（PICO 中国文档） | https://developer-cn.picoxr.com/document/distribute/formal-app/ | 2026-12-04 抓取 | 付费应用强制 Entitlement Check；周四发布日；首次 CN 发布限周四 10:00；审核 5–7 工作日 |
| 自主签署《PICO 开发者产品分发协议》 | https://developer-cn.picoxr.com/document/distribute/sign-the-pico-developer-product-distribution-agreement/ | 2026-12-04 抓取 | 电子牵签署；企业消费者商店必需；个人付费可在线签；实名一致 |
| PICO 开发者平台服务协议/条款 | https://developer-cn.picoxr.com/terms/ ；全球版 https://developer.picoxr.com/terms/ | 全球 Terms 2024-12-12 版 | 平台服务边界、审核与退款划扣；付费分成另签协议；无公开固定比例 |
| PICO 发布 OS 6 重构空间架构 / Project Swan 预告（官方博客） | https://developer-cn.picoxr.com/blog/pico-developer-special-event-2026/ | 2026-03 预告 | OS6/Spatial Engine/WebSpatial/Spatial SDK；全球先锋体验计划 |
| PICO Space Program 2026 中国区官网 | https://spaceprogram-cn.picoxr.com/ | 2026-12 赛程 | ¥462,400+ 奖池；12-19 截止；12-26 北京决赛 |
| PICO Space Program 规则 PDF | https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf | 2026-12 经同仓报告核验 | 赛道定义、材料规格、Commit ID、30 分钟门槛、奖金税务与发布义务 |
| Build with AI — PICO Space Program（Devpost） | https://pico-space-program.devpost.com/ | 2026-12-04 curl 核验、同日复核 | $50,000 奖池、最高 $10,000；2026-11-18–2027-02-01 12:00 PST；参与者计数 646→651（实时）；32 个奖项、Most Viral 4×$500；18+；无需头显 |
| 第十一届金陀螺奖倒计时（VR 陀螺） | https://www.vrtuoluo.net/546549.html ；启动 https://www.vrtuoluo.cn/546329.html | 2026-11/12 | 报名截止 2026-12-06；14 个 XR 奖项 |
| PICO Developer Incentive Program 报道（The Ghost Howls） | https://skarredghost.com/2022/10/13/pico-developer-incentive-program/ | 2022-10-13 | $12M 基金；单内容最高 $2M；仅资深 B2C 开发者；每周审核 |
| DeoVR × PICO Create Beyond 创作者征集 | https://deovr.com/blog/257-deovr-x-pico-create-beyond-creator-call-with-up-to-1000-production-support ；报道 https://www.maidevxr.com/vrmr/picoxr/6605/ | 2026-08 | 每项目最高 $1,000 制作支持；≤20 项；需经营主体开票；8K/30fps/≥3 分钟 |
| PICO×抖音 VR 全景创作计划（极客公园） | https://www.geekpark.net/news/315156 | 2023-02-21 | TOP10 奖 5,000–50,000 元+相机；Dou+ 流量；抖音→PICO 视频分发 |
| PICO LBE 大空间发行平台 | https://lbe.picoxr.com/distribution ；文档 https://lbe.picoxr.com/docs/lbe/desc | 2026-12-04 访问 | 线下场馆/景区/展馆内容发行 B2B 通道 |
| Avatar 资产平台快速开始 | https://developer-cn.picoxr.com/document/avatar-asset-platform/get-started-with-avatar-asset-platform/ | 2026-12 访问 | 个人创作者默认个人创作空间；Avatar/骨架/动画上传 |
| 每日经济新闻：PICO Space Pro 现场报道 | http://www.nbd.com.cn/articles/2026-12-03/4667529.html | 2026-12-04 | ¥15,999；1.3 万企业客户；具身智能业务 10 倍/160+ 伙伴；CINNO 2025 XR 销量 64.5 万（VR 16.1 万）；组织变动时间线 |
| 炸场！PICO Space Pro 登场，13499 元起（VR 陀螺深度评测） | https://www.vrtuoluo.cn/546605.html | 2026-12-03 | 16+256GB 标准版 ¥15,999；首发前五日每日限量 1,000 台享 ¥13,499 优惠价+888 元配件礼包；发布会当日 17 点全渠道开售；2027 年登陆海外 |
| VR 陀螺：PICO 180+ 应用收入超 10 万、头部年入超 800 万 | https://www.vrtuoluo.cn/537783.html | 2023-09-25 | 50 款 10 万下载；180+ 款收入超 10 万；536 款应用；首届挑战赛奖金 |
| 量子位：中国平台 XR 开发者最高年入 800 万（智源转载） | https://hub.baai.ac.cn/view/31206 | 2023-09-29 | 郭文山发言；超燃一刻案例；PICO 资源（抖音热歌/课程） |
| TechCrunch：Over half of Vision Pro-only apps are paid | https://techcrunch.com/2024/02/12/over-half-of-vision-pro-only-apps-are-paid-downloads-far-more-than-wider-app-store/ | 2024-02-12 | 52% 独占应用付费；均价 $5.67；Juno/News Ticker 个案；Apple 佣金 15–30% |
| Appfigures：How Are App Developers Making Money on the Vision Pro | https://appfigures.com/resources/insights/20240209/2-how-are-app-developers-making-money-on-the-vision-pro | 2024-02-09 | 700+ 应用；付费/订阅结构；估算口径说明 |
| 9to5Mac：Vision Pro App Store marks return to paid upfront | https://9to5mac.com/2024/02/12/vision-pro-app-store-paid-upfront-apps/ | 2024-02-12 | 53% 付费；$5.67 均价；历史付费模式演变 |
| RevenueCat：How to make money on the visionOS App Store | https://www.revenuecat.com/blog/growth/how-to-make-money-on-the-visionos-app-store | 2024-04-10 | 四种变现模型对比；Spatial Noise 转化观察；多小应用/高定价/短视频策略；Appfigures 2024-03 结构 |
| The Daily Upside：Apple Vision Pro Loses 25% of App Developers | https://www.thedailyupside.com/technology/big-tech/apples-vision-pro-headset-loses-25-of-app-developers/ | 2025-02-23 | Appfigures/CNBC：2,500→1,900 款（-24%）；销量目标 80 万→45 万 |
| GamineAI：Apple Vision Pro Year-One Review for Game Developers | https://www.gamineai.com/blog/apple-vision-pro-year-one-review-game-developers-2026 | 2026 | 高定价小众+客户项目/资助/咨询组合；三阶段节奏；会话时长与性能建议 |
| kan.kikuchi：个人 VR 游戏年间销售额约 591 万日元 | https://kan-kikuchi.hatenablog.com/entry/VR_2021_Profit | 2021-08-23 | 年流水 ¥5,913,887、利润 ¥4,490,828；80%+ 来自 Chupa Chupa VR；差异化与愿望单方法论 |
| Christian Selig 访谈摘要（Juno/Apollo） | https://gist.ly/youtube-summarizer/christian-selig-building-apollo-and-the-power-of-indie | 2026-11-21 | Juno 两周建成；Pixel Pals 收入高一个数量级；Apollo 商业模式 |
| Techie Mag：Juno 被下架报道 | https://techiemag.co.uk/christian-seligs-unofficial-youtube-app-for-the-vision-pro-just-got-taken-down/ | 2024 | 第三方 API 客户端政策风险 |
| B 站视频统计 API（本报告抓取的 4 条视频页） | https://www.bilibili.com/video/BV1Sv1CzTEX6/ ；https://www.bilibili.com/video/BV1KJkvzvEfP/ ；https://www.bilibili.com/video/BV17DkrzBEfH ；https://www.bilibili.com/video/BV1e312znEML | 数据抓取于 2026-12-04 | 首发两天播放/点赞/投币/收藏/转发真实数据 |
| B 站充电计划用户协议（官方） | https://www.bilibili.com/html/charge_plan_user_information.html | 现行协议 | B 站抽 30% 服务费；UP 主 70% 税前；月结；实名银行；16 岁 |
| Bilibili Pay Per 1,000 Views 费率整理 | https://ytmoneycalculator.com/blog/bilibili-pay-per-1000-views/ | 2026-08-27 更新 | 创作激励 ¥1–5/千播放；2024-03-18 起月封顶 ¥2,000；2025 年分出 ¥80 亿/300 万创作者；国际版 $0.70 传闻 |
| 视频创作激励年度计划 Q&A（2024版，官方页） | https://www.bilibili.com/blackboard/activity-N13czQtWTg.html | 2024；2026-12-04 无头浏览器渲染核验 | Q4 原文：视频基础激励每月最高 2,000 元；广告分成、活动激励不受该上限 |
| YouTube Monetization in 2026（Influencer Marketing Hub） | https://influencermarketinghub.com/youtube-monetization/ | 2026-10-13 | YPP 500/1000 门槛与 2027-02 上调；55%/45%/70% 分成 |
| How Much Does YouTube Pay Creators in 2026（SERP Wizard） | https://www.serpwizard.com/how-much-does-youtube-pay-creators-in-2026/ | 2026-03-30 更新 | 科技类 RPM $3–12；Shorts $30–200/百万；商单报价基准 |
| GitHub Docs：About GitHub Sponsors | https://docs.github.com/en/sponsors/getting-started-with-github-sponsors/about-github-sponsors | 2026-12-04 抓取 | 个人赞助 0 平台费；组织赞助最高 6%（3%+3%）；支持地区限制 |
| CreatorCut：爱发电分成数据库 | https://meltflake.com/creatorcut/platform/afdian/ | 2026-02-19 更新（引官方 FAQ 2025-12） | 爱发电综合 6%（5% 服务费+1% 支付）；创作者 94% 税前 |
| 奶牛关：为什么每个游戏开发者都应该开个爱发电的主页 | https://cowlevel.net/article/2059760 | 2019（爱发电创始人撰文） | 94/1/5 分成；每月 1 日后支付宝提现；档位与 Key 自动发货；国产 indie 案例群 |
| 在北京制作一套 AR 的费用是多少（光影魔炫） | https://www.via1688.cn/article/1418.html | 2026-11-20 | 基础 AR 几万起；中等 ¥8–15 万；大型 SLAM/多场景 ¥20–50 万+ |
| 湾流畅游 MR 交互开发多少钱（八方资源网） | https://info.b2b168.com/s168-320652039.html | 2026 访问 | MR 开发挂牌 ¥5,000/份起；价格影响因素 |
| 猪八戒网 AR/MR 外包服务专区 | https://www.zbj.com/dp/vrdc/u1/ | 2026-12-04 访问 | 国内 XR 外包服务商市场 |
| Meta Horizon Store Pricing 文档 | https://developers.meta.com/horizon/resources/monetization-pricing/ | 页面更新 2026-03-30 | 应用 $0.99–$299.99；Add-on ≤$99.99；订阅价格带与调价规则 |
| Meta Horizon Store Monetization overview | https://developers.meta.com/horizon/resources/monetization/ | 2026-12-04 抓取 | 买断/F2P/预购/Early Access/DLC/IAP/订阅/Bundle/促销工具 |
| EndlessWiki：Pico Store | https://www.endlesswiki.com/wiki/Pico_Store | 未标注 | "typically 70/30 split"（无方向无引用，仅作线索） |
| 同仓调研报告（仓库内相对路径） | `docs/research/claude-sweep/pico-dev-account.md`、`docs/research/claude-sweep/pico-contests.md` | 2026-12-04 | 账号/收款/资质全流程、非商店通道、金陀螺与赛事细则、项目成熟度核验 |

---

*本报告为公开仓库调研文档，所有收入数字均标注来源与证据等级；涉及奖金、税务、分成与资质的具体执行，以 PICO/赛事官方最新规则与专业税务/法务意见为准。*
