# PICO 开发者账号申请与全渠道上架/变现研究（中国区 + 海外）

> 调研日期：**2026-12-04**。调研对象为 PICO 开发者平台现行公开文档、官方博客/赛事页、商店网页与媒体/行业来源。
> 同日事实核查：对来源表与正文引用的 URL 逐一做可达性检查，并对奖池金额、截止时间、价格、素材规格、税率/结算条款、引用原话等高风险内容回源逐条核对（Space Program 官网与规则 PDF、Devpost、PICO 中英文文档与 Terms、DeoVR/Maidev、映维网/腾讯、极客公园、游企帮、The Ghost Howls、PICO Store 详情内嵌数据等）。核查中修正 1 处商店详情链接错配（MOON VR Video Player 原误链 Penthouse 页面，已改为其真实详情 ID 路由）、1 处 DeoVR 赛道译名偏差，并按隐私要求泛化了涉及雇主/个人身份语境的表述；未发现编造的价格、日期或参数。
> 本报告只补充 `docs/` 现有文档（尤其 [`DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md) 与 [`CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md)）未覆盖的**账号主体、实名认证、协议签署、费用结算、中国区资质与"应用商店之外"的分发渠道**。技术打包、PXRC 检查项、CLI 操作与赛事评分细则已在上述文档中详述，本报告仅在必要处引用。
>
> 证据分级：**【官方】**=PICO 开发者平台/官网/规则 PDF 原文；**【媒体】**=映维网、极客公园、Maidev XR、The Ghost Howls 等报道；**【行业/第三方】**=合规服务商、Wiki 等；**【待验证】**=公开来源未明确或来源间存在冲突。

---

## 结论速览

1. **账号本身免费、分双区注册**：PICO 开发者账号在 `developer-cn.picoxr.com`（中国区，运营主体为海南创见未来科技有限公司）与 `developer.picoxr.com`（海外区，协议主体为新加坡 Pico Immersive Pte. Ltd.）分别注册；注册第一步就要选区域，中国大陆开发者选"中国大陆"，港澳台及其他地区选"其他地区"。**未找到任何注册费/年费/保证金的公开来源，官方文档明确称其为"免费的开发者帐号"**【官方：[注册开发者帐号](https://developer-cn.picoxr.com/document/distribute/create-a-developer-account/)】。
2. **"开发者账号"≠"可上架主体"**：注册账号后必须创建**组织（Organization）**并完成主体资质认证，组织才是商店发行主体；一个账号可建多个组织。中国区**个人开发者**凭**身份证**做主体资质认证即可；**企业开发者**还需**统一社会信用代码/营业执照 + 对公验证**；学校等民办非企业单位必须按企业开发者走【官方：[管理组织](https://developer-cn.picoxr.com/document/distribute/create-organization/)】。组织资质审核约 **1 个工作日**【官方：[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/)】。
3. **个人开发者已可全流程自助上架并分发付费内容**：自 **2025 年 4 月**起，个人开发者可在线完成注册、组织认证、提审与付费分发，无需线下商务；个人内容进入商店的 **"Discover Indies"** 独立开发者专区，表现好可获推荐位与活动资源【官方：[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [官方博客 Self-Publishing](https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/)】。
4. **中国区个人收款走抖音钱包**：中国大陆个人开发者填写**抖音 UID**（抖音账号须开通抖音钱包并绑定实名银行卡），PICO 代扣个人所得税后结算；企业须开发票、自行申报。海外个人/企业走银行电汇，跨境收入统一被预提 **10% 新加坡预提税**，可凭税收居民证明（COR）申请协定优惠税率【官方：[Complete payment information](https://developer.picoxr.com/document/distribute/complete-payment-information/) · [Automatic settlement and payment](https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/)】。
5. **商业上架还要签分发协议**：企业开发者发布到消费者商店须在控制台"电子牵"系统签署《PICO 开发者产品分发协议》，签署人须与财务联系人一致且姓名/身份证/手机号同一人；个人开发者分发付费内容时可在线直接签署付费应用分发协议。全球平台另受《Pico App Developer Terms》（2024-12-12 版，新加坡法、SIAC 仲裁）约束【官方：[签署分发协议](https://developer-cn.picoxr.com/document/distribute/sign-the-pico-developer-product-distribution-agreement/) · [Pico App Developer Terms](https://developer.picoxr.com/terms/)】。**当前公开文档未写明固定分成比例**，结算单中含"Sharing ratio"字段；第三方 Wiki（EndlessWiki，页面声明内容按需自动生成、无引用来源，且含"PICO Store 最初与 Google、Apple 合作开发"等明显可疑表述）称行业通行约 70/30，**未经官方文件证实，仅作线索**【第三方：[EndlessWiki: Pico Store](https://www.endlesswiki.com/wiki/Pico_Store)】。
6. **审核周期 5–7 个工作日**，工单 1–3 个工作日响应；标准发布日为**每周四（UTC+8）**，中国区消费者商店首次发布只能选某个**周四 10:00** 定时上线；频繁撤回会降低审核优先级。提审需备测试账号（空白成年实名号 + 道具充足高级号各 1 个）、审核备注与全量文案/美术附件【官方：[发布正式应用](https://developer-cn.picoxr.com/document/distribute/formal-app/)】。
7. **素材硬规格已明确**：图标 1024×1024（Space Pro 须 2–3 层分层 PNG）；宽幅海报 2560×1440（≤5MB）+ 方形海报 1024×1024；详情截图 4–7 张、2560×1440、单张 ≤5MB；视频最多 3 个、MP4、1080p/1440p、单个 ≤100MB；名称 ≤50 字符、一句话简介 ≤60 字符、更新日志 ≤8000 字符；安装包 ≤4GB【官方：[应用信息审核标准](https://developer-cn.picoxr.com/document/distribute/app-information-review/)】。
8. **中国区合规红线比海外多一层**：必须有**中文隐私政策**（2023-04-03 起无中文隐私协议拒发中国商店，须写明数据存储地点、主体与运营主体一致）；游戏上架前须接入**账号实名认证 + 防沉迷**；含 UGC 的游戏须具备**内容检测识别能力**（平台提供免费服务，现在会审核能力，缺失拒发）；游戏不得含广告（书面约定除外）；面向企业的应用不得上消费者商店，应走**企业商店**【官方：[中国大陆应用内容准则](https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/)】。
9. **版号/软著/ICP 未在 PICO 公开提审清单中逐项列明**：PICO 官方仅原则要求"按政策法规办理对应资质证书并在平台要求时提供"。按中国通行监管（行业合规服务商 2026-06 指南），商业网络游戏的**版号申请主体必须是企业 + 持《网络出版服务许可证》的出版单位**，个人无法直接申请，通常还需软著、ICP/EDI 或文网文，全程约 6–10 个月【行业：[游企帮：个人开发者如何合法取得游戏版号](https://www.youqibang.com/policy/57) · 官方查询：[国家新闻出版署游戏审批结果](https://www.nppa.gov.cn/bsfw/jggs/yxspjg/)】。**PICO 中国区是否在提审时强制收取版号，需以工单/BD 答复为准【待验证】**。
10. **"不止应用商店"至少有 7 条现实通道**：① Store 内 **Early Access 早期测试标签**（承接旧 PICO Lab）；② **Vibe Lab** 创作者极速通道（只需开发者账号、无需组织认证，GitHub+Commit ID 云打包，官方称约 24 小时可见）；③ **Web App/PWA 直提 URL**（heyVR.io 是首个上架 PICO Store 的 Web App，2024-07）；④ **PICO 企业商店**（B2B 双区）；⑤ **Avatar 资产平台**（虚拟形象/骨架/动画资产分发，个人有默认创作空间）；⑥ **视频/空间视频**（PICO TV × DeoVR 创作者资助计划、PICO×抖音 VR 全景创作计划、DeoVR 独立平台）；⑦ **PICO LBE 大空间内容发行平台**（线下场馆 B2B 发行）。主题/壁纸/环境**未找到独立的创作者上传通道**——虚拟环境目前以普通付费 App 形态上架（如 $4.99 的 "Penthouse at Stellacropolis City"，已标注支持 PICO Space Pro）【官方/媒体/商店页见下文】。
11. **当下最值钱的时间窗口**：**PICO Space Program 2026 中国区大赛作品提交 2026-12-19 09:00（UTC+8）截止**，总奖池宣传口径 **¥462,400+** 含现金奖与 6 台 PICO Space Pro，决赛 12-26 北京；规则要求获奖作品在 Vibe Lab 以真实信息发布，奖金由 PICO 代扣个税并需每位获奖人提供姓名+身份证号【官方：[Space Program 官网](https://spaceprogram-cn.picoxr.com/) · [规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)】。海外 Devpost 赛区截止 **2027-02-01**（详见 [`CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md)）。

---

## 详细发现

### 一、两套开发者平台与账号注册（中国区 vs 海外）

PICO 的开发者体系按**账号注册区域**物理分流，注册时一旦选择区域，后续控制台、商店分区、结算币种/税务、测试用户邀请范围、内容审核标准都随之确定，且组织资质中"开发者类型/国籍/企业注册地/企业全称/资质编号"审核通过后**不可修改**【官方：[管理组织](https://developer-cn.picoxr.com/document/distribute/create-organization/)】。

| 维度 | 中国区（中国大陆账号） | 海外区（其他地区账号，含港澳台） |
| :--- | :--- | :--- |
| 开发者平台 | `https://developer-cn.picoxr.com/`，控制台入口 `/newconsole/` | `https://developer.picoxr.com/`（旧域 `developer-global.pico-interactive.com` 仍有跳转/遗留页面） |
| 平台运营/协议主体 | 海南创见未来科技有限公司（页脚版权 2015–2026；备案：琼ICP备2022001280号、告琼B2-20220003、琼网文（2022）2397-127号、琼公网安备 46010602001604号）【官方：[开发者平台隐私政策（2025-05-23）](https://developer-cn.picoxr.com/agreement/)】 | Pico Immersive Pte. Ltd.（新加坡）；《Pico App Developer Terms》适用新加坡法、SIAC 仲裁【官方：[Terms](https://developer.picoxr.com/terms/)】 |
| 注册凭证 | 手机号创建 PICO 账号；隐私政策明确"手机号码是履行国家法律法规关于网络实名制要求的必要信息"【官方：[隐私政策](https://developer-cn.picoxr.com/agreement/)】 | 邮箱注册 + 页面引导；非中国大陆联系人需手机号+邮箱【官方：[Complete payment information](https://developer.picoxr.com/document/distribute/complete-payment-information/)】 |
| 注册步骤 | 前往开发者平台 → 选择区域"中国大陆" → 勾选同意《PICO 开发者平台使用条款》→ 注册 → 按页面完成账号注册（账密登录、忘记密码重置）【官方：[注册开发者帐号](https://developer-cn.picoxr.com/document/distribute/create-a-developer-account/)】 | 同构：选"Other regions" → 同意 PICO Developer Terms → Sign up【官方：[Create a developer account](https://developer.picoxr.com/document/distribute/create-a-developer-account/)】 |
| 账号费用 | **免费**（原文"创建免费的开发者帐号"）；未找到任何收费项 | 同左；未找到注册费 |
| 客服/工单 | 控制台"头像 > 我的工单"，1–3 个工作日处理；Freshdesk 工单 `https://picodevsupport.freshdesk.com/zh-CN/support/tickets/new`；客服热线 400-1006-822（周一至周日 09:00–21:00，商店页脚）；邮箱 service@picoxr.com；名称被占用申诉 pico-devcenter@bytedance.com（3 个中国大陆工作日反馈）【官方：[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [创建应用](https://developer-cn.picoxr.com/document/distribute/create-an-app/)】 | 同套工单系统（英文）；结算问题 pico_revinfo@bytedance.com |

**实操含义**：有中国身份证件/手机号的个人，最顺的路径是注册中国区账号 + 个人组织；若目标是全球市场（且 Space Pro 海外 2027 年才陆续上市，见 [`ECOSYSTEM_AND_REVIEWS.md`](../../ECOSYSTEM_AND_REVIEWS.md)），应**同时**注册海外区账号——两个账号、两套组织、两份收款资料互不冲突；海外区可先上架 PICO 4 Ultra 等已售设备的应用并参加 Devpost 全球赛。

### 二、组织（发行主体）、个人 vs 企业、实名认证材料

组织是"在 PICO 商店发布应用的主体"，组织名称默认作为发行商显示在商店详情页；一个开发者账号可创建多个组织；支持成员管理、所有者转让、退出与删除（仅能删除无任何应用的组织）【官方：[管理组织](https://developer-cn.picoxr.com/document/distribute/create-organization/)】。

**创建与认证流程（两区一致的骨架）**：登录控制台 → 点击"创建组织" → 填写组织基础信息 → 创建后进入"组织详细信息" → 提交主体资质 → 审核（可同时继续管理成员、创建应用）→ 审核通过后资质信息锁定；不通过则"修改认证信息"重提。

**中国区资质字段与证件**【官方：[管理组织](https://developer-cn.picoxr.com/document/distribute/create-organization/)】：

- **个人开发者**：组织名称、组织介绍、国籍、姓、名、主邮箱、财务邮箱、市场邮箱、技术邮箱、联系电话、网站地址；主体资质上传**身份证（Resident Identity Card）**照片，填写证件号码（提交后不可改）。个人**只需主体资质认证**，无需对公验证。
- **企业开发者**：组织名称、组织介绍、企业注册地、企业全称、四类邮箱、电话、网站；上传企业注册证书/税务证书/企业登记证等照片；中国企业资质编号建议为**统一社会信用代码**；除主体资质外还须完成**对公验证**（录入对公账户信息）。
- **特殊主体**：民办非企业单位（例如学校）创建组织时须把开发者类型设为**企业开发者**，并完成主体资质认证 + 对公验证。
- 审核通过后不可修改项：个人的开发者类型、国籍、姓名；企业的开发者类型、企业注册地、企业全称；以及资质编号。

**非中国大陆资质**：个人按国家/地区接受本地证件——例如美国接受护照/驾照/护照卡，英国接受驾照/护照，德国接受德国身份证/护照，日本/韩国等以护照为主，中国香港接受香港永久性居民身份证；企业按地区接受商业登记号/税号（美国 DUNS 或 FTIN、新加坡注册档案号、德国增值税号/公司注册号、日本企业号码等，文档附完整国家表）。非中国大陆个人姓名含中间名（middle name）字段且锁定【官方：[管理组织](https://developer-cn.picoxr.com/document/distribute/create-organization/)】。

**隐私政策侧的印证**：开发者平台隐私政策（2025-05-23 版）说明，成为开发者需提供组织联系信息与组织信息（组织名称、姓名、国籍、公司全称、网站、**营业执照**等）用于主体资质认证；付费应用还需收款账号与联系人信息，**个人开发者需提供抖音 UID 以及与该抖音 UID 实名相关的姓名与身份证信息**用于收费账号认证与对账【官方：[PICO 开发者平台隐私政策](https://developer-cn.picoxr.com/agreement/)】。

> 证据分级说明：以上均为 PICO 官方文档原文。社区中"认证要等几天""个人能不能卖付费"等经验性说法，与官方时间线（组织资质约 1 个工作日、2025-04 起个人可付费自助）一致；本次调研环境对 Reddit 与论坛 JS 站点抓取受限（Reddit JSON 接口返回 403、`bbs.picoxr.com` 为纯 React 壳），**一手用户拒审经历未取得可引用来源**，建议后续用浏览器人工补充（见"待验证"）。

### 三、费用、收款、税务与分成

**1. 注册/入驻费用**：官方文档两处使用"免费的开发者帐号"表述，整个入驻流程（注册、组织认证、创建应用、提审、测试渠道）未列任何费用【官方：[注册开发者帐号](https://developer-cn.picoxr.com/document/distribute/create-a-developer-account/) · [应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/)】。**未找到公开的保证金、年费或审核费来源。**

**2. 收款信息（Financial Information > Payment Information）**【官方：[Complete payment information](https://developer.picoxr.com/document/distribute/complete-payment-information/)】：

- 前置：组织详细信息已审核通过；实体信息审核通过后才能编辑账户信息；已批准的收款/实体信息不可自行修改，需提工单，更新在下一结算周期生效。
- **中国大陆个人开发者**：PICO Store 用**抖音钱包（Douyin Wallet）**结算，直接填入**抖音 UID**（抖音 App 设置中心连点版本号可显示 UID/UserId）；须确保该抖音账号已开通抖音钱包，且结算文档补充要求该抖音账号已用**中国大陆银行卡完成实名验证**。实体信息需填姓名、证件类型/号码、出生日期、职业，上传身份证人像面+国徽面+**手持身份证自拍**，并填居住地址、邮编与**地址证明**（政府证件、90 天内水电/电话账单、90 天内银行对账单、租房/抵押合同之一）。
- **中国大陆企业**：填公司英文全称、证件类型/号码、注册国家/地区、经营地址、邮编、联系人；账户信息含开户行、账号、**CNAPS（中国国家现代化支付系统）行号**等；企业结算须按付款通知提交合规发票，发票审核通过后才触发付款。
- **非中国大陆个人/企业**：填写收款银行国家/地区、银行名、分行名、账单地址、账号、SWIFT、IBAN（如适用）、收款人姓名与联系电话；税务信息含增值税率类型与可选 COR 文件。
- **实名一致性**：中国大陆必须填写已完成实名认证的联系人手机号，且**姓名、身份证号、手机号必须属于同一人**，在签署分发协议时完成核验；非中国大陆核验手机号与邮箱。证件照片要求彩色、无修改变形、无模糊眩光、四角完整。

**3. 结算节奏与税务**【官方：[Automatic settlement and payment](https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/) · [应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/)】：

- 每月 15 日前向财务邮箱发送上月财务报告（结算确认函 + 按订单维度的结算明细，含交易额、汇率、交易税、**分成比例 Sharing ratio**、活动成本）；控制台 Financial Information > Financial Reports（新版控制台在 Account Center > Financial Reports）可查。
- 每月 **20 日**系统自动发起付款，条件：收款信息完整、累计收益达到**最低付款门槛**（未达门槛自动结转；**具体门槛金额公开文档未给出【待验证】**）、（中国区企业）发票已批准。
- 税务：**中国区个人**由 PICO 代扣代缴个人所得税（"Personal income tax withheld and paid by PICO"）；**中国区企业**自行提供合规发票并申报；**海外收入**统一扣 **10% 新加坡预提税**（适用所有个人与企业），若居住国与新加坡有双重征税协定，可在控制台 Tax Information 上传当年有效 **COR 税收居民证明**（税务机关出具、写明适用新-该国协定、姓名/公司名与组织认证完全一致），5 个工作日审核，通过后次月起适用协定税率；COR 每年 1 月需重新提交，否则恢复 10%。
- 中国区与海外区收入**独立结算**，到账时间可能不同；结算支持邮箱 pico_revinfo@bytedance.com。
- 赛事奖金税务另算：PICO Space Program 中国区规则明确 PICO 依法**代扣代缴个人所得税**，需收集获奖创作者姓名与身份证号，多人团队每位成员都要提供【官方：[规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)】。

**4. 分成比例**：现行公开文档与协议页**没有公布固定分成百分比**；全球《Pico App Developer Terms》只规定 PICO 收取终端用户全部付款、付费/订阅需另行签署协议（"The Parties agree to enter into separate agreements"），且 PICO 可从广告/赞助/促销/数据中获益而开发者无权分享（除非另行书面约定）【官方：[Terms](https://developer.picoxr.com/terms/)】。第三方 Wiki 称 Pico Store "typically 70/30 split" 但未给引用与方向【第三方：[EndlessWiki](https://www.endlesswiki.com/wiki/Pico_Store)】。历史上 PICO 在 2022 年 PICO 4 发布时推出过 **1200 万美元 Pico Developer Incentive Program**，单内容最高可获 200 万美元资助，面向有经验的 B2C VR 开发者（"This is not a program for beginner VR developers"），2022-10-08 开放申请、每周审核，已上线游戏走 PICO BD 对接【媒体：[The Ghost Howls, 2022-10-13](https://skarredghost.com/2022/10/13/pico-developer-incentive-program/)】。**当前 Developer Program 的入口与额度在旧链接 `developer-global.pico-interactive.com/developer-program` 已 404，需经新控制台/合作伙伴表单或 BD 确认【待验证】**。

### 四、开发者协议体系

PICO 开发者实际受三层文件约束：

1. **平台使用条款/隐私政策**：注册时勾选《PICO 开发者平台使用条款》（中国区）；中国区平台隐私政策 2025-05-23 版【官方：[隐私政策](https://developer-cn.picoxr.com/agreement/)】。
2. **《Pico App Developer Terms》**（海外平台主协议，Last Updated 2024-12-12，对方 Pico Immersive Pte. Ltd.）：点击接受/使用平台/提交应用即生效；开发者自行负责取得所有法律要求的授权、许可、资质；PICO 可无理由限制/暂停/终止账号；开发者授予 PICO 对 App Content 在发布期内全球、免费、非独占、可转授权的使用/复制/改编/销售/分发许可；争议提交新加坡 SIAC 仲裁、英语、独任仲裁员；开发者须赔偿 PICO【官方：[Terms](https://developer.picoxr.com/terms/)】。
3. **《PICO 开发者产品分发协议》**（商业分发协议）：中国区在"**电子牵**"电子签系统中自助签署。前置条件：开发者类型为**企业开发者**、应用待发**消费者商店**、该应用未在线下/线上签过该协议、已完成组织资质与收款主体信息。签署人取财务主体信息中的联系人，输入其实名认证手机号，保证姓名/身份证/手机号同一人。入口有三处：应用概览顶部提示、应用提交创建版本后的弹窗、Add-Ons 页面；提交审核时若未签也会弹窗引导。已签协议在左侧"法律文件"（新版控制台为"协议中心"）查看【官方：[签署协议](https://developer-cn.picoxr.com/document/distribute/sign-the-pico-developer-product-distribution-agreement/)】。
   - 对**个人开发者**：分发概览明确"对于个人开发者，当分发付费内容时，也可在线上直接签署付费应用分发协议"；2025 年 4 月起个人自助上架+付费分发全链路打通【官方：[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [官方博客](https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/)】。

### 五、后台、提交流程、审核与常见拒审点

**完整十步流程**（官方分发概览）：注册账号 → 创建组织+主体资质（约 1 工作日）→ 创建应用（名称查重，可选"这是一个 Web 应用"）→ 填写收款信息（仅收费内容必需；CN 个人填抖音 UID、海外个人填银行账号）→ 签署分发协议（企业消费者商店必需；个人付费时在线签）→ 上传版本到分发渠道（消费者商店/企业商店，支持版本快捷复制）→ 测试应用（可选，测试渠道加测试用户）→ 编辑七类应用信息 → 提交审核发布（5–7 工作日）→ 按月结算打款【官方：[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/)】。

**渠道类型**：消费者商店（中国大陆 / 非中国大陆两个构建渠道）、企业商店（中国大陆 / 非中国大陆）、测试渠道（Alpha/Beta/Release Candidate 功能相同，仅作版本分类）【官方：[渠道类型](https://developer-cn.picoxr.com/document/distribute/channel-types/)】。

**提交版本要点**【官方：[发布正式应用](https://developer-cn.picoxr.com/document/distribute/formal-app/)】：

- 创建新版本时选提交渠道；若为早期测试版本须勾选"本次提交的版本为早期测试版本"。
- 发布类型：①审核通过后尽快发布（平台给出最佳发布时间；**PICO 商店每周四 UTC+8 为标准发布日批量发布**；企业商店首次发布只能选尽快发布）；②定期发布——**中国区消费者商店首次发布只能选某个周四 10:00（UTC+8）**。
- 付费应用必须开启**用户权限校验（Entitlement Check）**，否则无法过审；免费应用也建议开启以保护版权。
- **测试账号**：需要登录/资产的应用须提供空白账号（已完成成年人实名认证、未创建角色）和高级账号（道具代币充足）各 1 个。
- **审核备注**写清特殊设置与主要测试案例；**审核附件**尽量提供全量文案（主线/人物/道具/任务）与美术资源（立绘/场景/道具图），支持图片/文本/视频。
- 提交后须等该版本审核通过才能创建新正式版本；可"撤回"编辑，但**频繁撤回会导致审核优先级降低**。
- 审核时长 **5–7 个工作日**，邮件/站内信通知；上线后邮件或站内信通知。

**素材与元数据规格（提审清单）**【官方：[应用信息审核标准](https://developer-cn.picoxr.com/document/distribute/app-information-review/)】：

| 资产 | 数量 | 规格 |
| :--- | :--- | :--- |
| 应用图标 | 1 | JPG/JPEG/PNG，**1024×1024 px**；发布到 **PICO Space Pro 须准备分层图标：可内置包体，或手动上传 2–3 层 1024×1024 PNG**（与仓库文档的 PXRC-Package-R1001/SDF 流程一致） |
| 应用海报 | 1 | 宽幅 2560×1440 JPG/JPEG ≤5MB；方形 1024×1024 JPG/JPEG ≤5MB |
| 应用详情截图 | 4–7 张（正文要求至少 4 张不同内容） | JPG/JPEG/PNG，2560×1440，单张 ≤5MB；须选对方向 |
| 应用视频 | 最多 3 个 | MP4，1080p/1440p，单个 ≤100MB |
| 安装包 | 1 | ≤4GB；arm64-v8a 等二进制要求见 [`DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md) |
| 资源文件 | ≤10 个 | 单个 ≤4GB |

文本限制：应用名称 ≤50 字符且不得通用/商标化/含价格诱导词/与现有应用重名（平台查重，恶意占用可申诉）；一句话简介 ≤60 字符；版本说明 ≤8000 字符且须与实际更新一致；名称/截图/介绍须按上线地区本地化——**中国大陆、日本、韩国至少提供中/日/韩对应资产**，全球发布（除中国大陆）名称须与当地语言一致或至少英语。

**审核三大支柱与常见拒审原因**（官方 PXRC 体系 + 内容准则）：

- **应用信息审核**：素材规格/方向/语言不符；图标含通用认知图形、误导点击元素、排名暗示或其他设备品牌标识；截图少于 4 张；隐私政策链接不可访问、与应用不一致、未说明数据存储地点、主体与运营主体不一致；**中国大陆上线必须提供中文隐私协议（2023-04-03 之后无中文协议直接拒发中国商店）**；分级缺失（中国区由 PICO 按 8+/12+/16+ 标准评级；非中国区必须走 **IARC** 国际分级，完全免费）【官方：[应用信息审核标准](https://developer-cn.picoxr.com/document/distribute/app-information-review/) · [PXRC 指南](https://developer-cn.picoxr.com/document/distribute/app-review-overview/) · [功能检查清单](https://developer-cn.picoxr.com/document/distribute/functional-requirement-checklist-for-official-apps/)】。
- **应用内容审核（中国区）**：游戏须落实**账号实名认证与防沉迷**；UGC（昵称/简介/评论/上传文本图片）须有过滤机制、投诉举报、封号能力、联系信息，并**接入内容检测与识别服务**（可选用平台免费提供的服务；官方称即日起审核是否具备该能力，缺失将拒绝发布到中国商店，已上架者面临下架）；抽奖须公示概率与保底；不得设计现金奖励运营、不得用虚拟货币变相收输赢佣金；游戏不得含广告（与 PICO 书面另行约定除外）；内容红线覆盖国旗/地图完整性、政治敏感、赌博（扎金花/梭哈/百家乐/21 点等）、血腥恐怖、色情、封建迷信、未成年人保护等【官方：[中国大陆应用内容准则](https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/)】。
- **应用功能/质量审核**：每个版本都做功能审核并出具审核报告；崩溃/卡死/无响应、冷启动失败、图标重复或不显示、性能/帧率/热耗不达标、权限越界（未用先弹权限、频繁索权）、第三方 SDK 含热修复/可执行代码加载、调用非公开 API、病毒木马/暗中监控/修改其他应用数据等均拒；`targetSdkVersion >= 23`【官方：[PXRC 指南](https://developer-cn.picoxr.com/document/distribute/app-review-overview/) · [中国大陆内容准则](https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/)】。
- **"低质/套壳"拒审（独立开发者最易踩）**：官方明确拒绝"简单打包的网站页面或套用模板、内容聚合、罗列链接、广告推广"，包括单一图片/单一页面/单一图书单行本；实用价值过低、内容过短、无持久娱乐或实用价值可能不批；不得提交多个内容相似应用或针对不同教育阶段/景点/地区的换皮版本；不得提审时隐藏违规内容、上架后热更开启；不得做"以分发为主要目的"的应用（应用商店/游戏中心类）；不得强制捆绑下载其他应用【官方：[应用信息审核标准](https://developer-cn.picoxr.com/document/distribute/app-information-review/)】。
- **客群错配**：消费者商店面向个人终端用户，"如果您的应用或其主要功能主要面向企业用户，您的上线申请将会被拒绝，已经上线的相关应用也可能被下架"——企业向产品应走企业商店【官方：[中国大陆应用内容准则](https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/)】。
- **定价审核（中国区特殊规则）**：价格由开发者设定但须 PICO 审核（通常 1–3 工作日），且须与其他平台同区价格相当或符合合同；**中国大陆改价须在上架 60 个自然日后、提前 30 个自然日告知用户，通常每 6 个月只能改一次**；折扣不能在开发者平台自助设置，须联系开发者关系团队；折扣价不得低于原价 10% 或高于 90%（即折扣力度 1–9 折区间），两次折扣间隔 ≥28 天（平台邀请活动除外），单次折扣 1–14 天【官方：[应用信息审核标准](https://developer-cn.picoxr.com/document/distribute/app-information-review/)】。

### 六、测试渠道与内测分发

- **测试渠道加测试用户**：控制台 我的应用 > 应用测试 > 选择测试渠道 > 编辑 > 测试用户标签；中国大陆账号填**手机号**、非中国大陆账号/企业账号填**邮箱**；支持下载 xlsx 模板批量导入；勾选同意发送邀请后，CN 用户收短信、海外收邮件【官方：[使用测试渠道](https://developer-cn.picoxr.com/document/distribute/use-the-testing-channel/)】。
- **限额与隔离**：每个测试渠道最多 **300 位**测试用户（未接受邀请也占名额）；**区域隔离**——中国区开发者只能邀请中国区测试用户，其他区只能邀请其他区；可随时删除，删除后无法再收该渠道更新。
- **用户侧获取**：点邀请短信/邮件中的订阅链接 → 网页点"立即订阅" → 头显登录同一 PICO 账号 → App 资源库（Library）出现并可收更新。文档所列设备/系统门槛为 PICO Neo3 或更高、系统 4.8.0+、商店 3.2.2+、资源库 2.0.2+（该段文档较早，Space Pro/PICO OS 6 显然在支持范围内，具体以当前商店版本为准）。测试用户购买正式应用后若退款，将无法继续用测试版，需删除并重新邀请。
- **Store 内 Early Access（早期测试）**：2024-11 起 PICO 将旧"抢先体验（PICO Lab）"入口取消、统一并入 PICO Store，提审时可勾选"早期测试"标签，审核标准与正式版"略有不同"，详情页/图标位显示 Early Access 标识，带标签版本同样可被搜索、推荐；原 PICO Lab 在架/审核中应用被批量转为正式应用并自动加早期测试标签【媒体（映维网 Nweon，2024-11-26/27，腾讯新闻转载）：[PICO 现已开放应用商店门槛，早期测试通道上线](https://view.inews.qq.com/k/20241127A0432E00?no-redirect=1)】。官方 2024-07 曾宣布"无门槛开放 PICO 应用商店"，2024-11  Early Access 落地【同上】。旧 PICO Lab 官方博客见 [PICO「抢先体验专区」现已上线](https://developer.picoxr.com/zh/blog/PICOLab/)。
- **Vibe Lab 创作者通道（中国区专属极速通道）**：创作者平台 `https://developer-cn.picoxr.com/vibelab/myapp`，用 PICO 开发者账号登录；作品源码托管 GitHub，提交**仓库地址 + 完整 Commit ID**，私有库须配置平台 Deploy Key（官方规则明确该授权仅用于云打包、**不构成软件著作权转让、不要求开源**）；Android Spatial 与 Unity 类型先经平台拉码云打包的**自动化审核**（失败可看错误日志）再人工审核，其余类型仅人工；素材规格：图标 JPG/JPEG 1024×1024 ≤4MB；海报 16:9 2560×1440 ≤5MB（另建议方形 1024²）；详情截图 1–7 张 2560×1440 ≤5MB；视频最多 3 个 MP4 ≤500MB、1080p/1440p、封面 2560×1440 ≤5MB；结果以站内信通知，拒绝可看原因后重提【官方：[PICO Vibe Lab 发布指南](https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/) · [Space Program 规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)】。官方分发落地页宣称 Vibe Lab"**无需组织认证即可提交，审核快速，作品 24 小时内与用户见面**"，并提供五维度评分与改进建议、Discord 互动、Mentor 带练、Showcase 与分层激励（曝光/荣誉/奖励/技术支持/新品体验）【官方：[分发落地页](https://developer-cn.picoxr.com/distribute/)】。注意：该通道目标发布地区固定为中国大陆，中国区内容合规（实名/防沉迷/内容检测等）同样适用。

### 七、中国区特殊资质：版号、软著、ICP 与平台持证情况

- **PICO 官方文档的口径**：在《中国大陆应用内容准则》"应用资质"一节仅规定"应用应按照相关政策法规要求办理对应的资质证书并获得审批后方可在互联网进行运营；开发者应当按照应用管理平台的要求提供资质证书等信息，证明其已经取得了相应的行政许可"【官方：[中国大陆应用内容准则](https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/)】。在本次检索覆盖的 PICO 公开文档（账号、组织、审核、素材、测试、Vibe Lab、结算、协议）中，**没有找到一份逐项列明"版号/软著/ICP 备案"的提审材料清单**；PICO 开发者平台自身持有 ICP 备案、增值电信业务经营许可（告琼B2-20220003）、网络文化经营许可证（琼网文（2022）2397-127号）与公安备案，这些是**平台方**资质，不等于开发者资质【官方页脚：[开发者平台](https://developer-cn.picoxr.com/distribute/)】。
- **中国通行游戏监管（行业来源，非 PICO 官方）**：据游戏合规服务商游企帮 2026-06-19 指南，游戏版号申请主体必须是具备资质的企业（出版单位与运营单位均为独立法人，运营单位需《网络文化经营许可证》或 ICP/EDI 等增值电信许可）；**自然人/个体工商户无法直接申请版号**；硬性材料包括《计算机软件著作权登记证书》、ICP/EDI/文网文、与持《网络出版服务许可证》出版单位的出版合同；流程顺利约 **6–10 个月**；严禁买卖/套用版号；外资进入游戏出版运营受限【行业：[游企帮](https://www.youqibang.com/policy/57)】。版号审批结果可在国家新闻出版署官网查询【官方：[游戏审批结果](https://www.nppa.gov.cn/bsfw/jggs/yxspjg/)】。
- **对 PICO 上架的推论（需向平台核实）**：PICO 中国商店是持牌平台，商业游戏（尤其付费下载/含内购）在法理上属于需版号的网络游戏范畴；但 PICO 文档把落点放在"平台要求时提供资质"，且 2025-04 起允许个人分发付费内容、Vibe Lab 接受个人创作者作品——说明平台对**个人/免费/轻量创意作品**与**商业化游戏** likely 采用不同材料要求。稳妥策略是：①非游戏工具/生产力应用按隐私+资质原则准备；②游戏先上**海外区**（IARC 分级即可，无版号）；③中国区商业化游戏走"注册有限公司 + 软著 + 资质 + 出版单位/ PICO BD 合作"或与有版号的发行方合作；④Vibe Lab/Early Access 可作为中国区创意验证场，但不要假设其豁免游戏监管。**具体到 PICO 提审表单是否强制上传版号，列为首要待验证项（开工单或问开发者关系）。**
- **App 备案/ICP**：若应用自带网站/后端域名并在中国大陆提供服务，还涉及 ICP 备案（2023 年起 App 也需备案）；PICO 文档要求隐私政策链接可访问且写明数据存储地点，实践中该链接域名应完成合规备案。本次未找到 PICO 对此的专门说明【待验证】。

### 八、"应用商店之外"的分发与变现渠道全景

1. **PICO Store 网页目录（商店的 Web 面）**：中国区 `https://store.picoxr.com/cn`（栏目：精品推荐、放肆玩乐、无手柄专区、**PICO Space Pro** 专区、游戏、应用、免费、心愿单）；全球 `https://store-global.picoxr.com/en`（Featured/Games/Top Apps/Wish List/Browse All，支持 `/gb/`、`/kr/` 等地区路径与 `/detail/<type>/<id>` 详情页）。网页目录与头显商店同源，是外部 SEO、社媒落地与媒体评测引用的主要入口【官方商店：[CN](https://store.picoxr.com/cn) · [Global](https://store-global.picoxr.com/en)】。
2. **Web App / PWA 通道（免 APK 的商店上架）**：创建应用时勾选"这是一个 Web 应用"，通过开发者门户**提交网址**（站点做成 PWA、含 web app manifest、用 WebXR API 集成 XR），PICO 团队逐个人工审核质量与性能，通过后发布到 PICO 应用商店、全球用户可访问并进入推广渠道；**heyVR.io 是 2024-07-30 官宣的首个以 Web App 形式上架 PICO Store 的应用**（WebXR 游戏门户，以 PWA 形态进入应用库）；PICO 早在 2023-10-30 即官宣全面支持 Web Apps 与 Web 开发者【官方博客：[heyVR 案例（2024-07-30）](https://developer.picoxr.com/zh/blog/oru5hv2u/) · [PICO supports Web Apps（2023-10-30）](https://developer.picoxr.com/blog/en_web/)】。PICO OS 6 内置完整 WebSpatial Runtime，技术细节见 [`DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md)。
3. **PICO 企业商店（Enterprise Store）**：与消费者商店并列的官方渠道，分中国大陆/非中国大陆构建；面向企业用户分发，企业商店首次发布只能"审核通过后尽快发布"；主要功能面向企业的应用若上消费者商店会被拒/下架【官方：[渠道类型](https://developer-cn.picoxr.com/document/distribute/channel-types/) · [正式应用](https://developer-cn.picoxr.com/document/distribute/formal-app/) · [内容准则](https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/)】。
4. **Avatar 资产平台 / Unity Avatar Uploader**：用于管理与发布自定义 Avatar、骨架、自定义动画集等资产；用 PICO 开发者账号登录；**个人创作者默认获得"个人创作空间"，无需加入应用**；组织开发者需创建应用或凭 App ID 申请加入。配套有 Unity Avatar Uploader 工具集与官方博客"PICO Avatar 全面升级，向开发者开放 Avatar 资产上传"【官方：[Avatar 资产平台快速开始](https://developer-cn.picoxr.com/document/avatar-asset-platform/get-started-with-avatar-asset-platform/) · [Avatar toolset](https://developer.picoxr.com/document/unity-avatar-uploader/avatar-toolset/) · [官方博客](https://developer-cn.picoxr.com/en/blog/k6vldh41/)】。这是嵌入 PICO 社交/身份层的**内容资产分发位**（是否可直接付费变现，公开文档未说明【待验证】）。
5. **视频 / 空间视频渠道**：
   - **PICO TV × DeoVR "Create Beyond" 创作者征集**（2026 周期，Maidev XR 2026-08-17 报道）：面向全球沉浸式视频创作者，设 Track 1「Vlog」与 Track 2「Open Track」（开放赛道，涵盖纪录、体育、音乐演出、艺术文化、叙事电影、CGI 等方向）两赛道，每赛道最多 10 人、总计 ≤20 个项目；**每个项目制作支持最高 1,000 美元**（按提案与成片评定，完成交付审核后付款）；技术要求 8K+、≥30fps、MP4/MOV、VR180 3D/VR360 2D/3D、时长 ≥3 分钟，优先立体 3D；内容先在**中国大陆 PICO TV** 上线（9 月 2 日），9 月下旬全球 PICO TV + DeoVR 发布；创作者保留版权但授予 INFOMEDIJI/PICO 全球非独占免费长期许可；**资助对象须为能签合同、能向 DeoVR 运营方 INFOMEDIJI 开发票的公司/创业者/经营主体，个人无法开票者不符合资助条件**；2026 周期提案截止 8 月 20 日（已过，通常按年/滚动举办，需盯官方）【媒体：[Maidev XR](https://www.maidevxr.com/vrmr/picoxr/6605/) · 官方公告：[DeoVR Blog 257](https://deovr.com/blog/257-deovr-x-pico-create-beyond-creator-call-with-up-to-1000-production-support) · [Contest Terms](https://deovr.com/contest-terms)】。
   - **PICO × 抖音「VR 全景创作计划」**（2023-02-20 至 04-10，极客公园 2023-02-21 报道）：在抖音搜"picovr 全景创作计划"报名，入选者获抖音首批 VR 全景视频发布资格与 PICO 全景创作者优先测试通道；达标作品奖 500 Dou+、优秀 1000 Dou+ 与流量扶持/PICO 视频重点排播；20 支优秀作品在 PICO 视频展映并由论坛投票，TOP10 获 **5,000–50,000 元现金**及 Insta360 相机，第一名 5 万元 + Pro2 相机；抖音上传的全景视频经审核可分发至 PICO 视频【媒体：[极客公园](https://www.geekpark.net/news/315156)】。这证明"抖音创作服务平台 → PICO 视频"的跨端视频分发通道真实存在，适合空间视频内容持续运营。
   - **DeoVR 平台本身**：独立 VR 视频分发平台，接受创作者上传（[Creator letter](https://deovr.com/blog/254-a-letter-for-new-creators-on-deovr-embark-your-vr-journeys-today/)），PICO 头显上有 DeoVR 客户端（帮助中心有 Pico 4/4 Ultra 适配文档），可作为视频作品的独立发行与变现渠道。
   - 头显内视频播放器本身也是商店品类（PICO 商店数据中 MOON VR Video Player 的类型标签即为 "Media player · Video"，应用 ID `7204807087128379426`，开发方为 InnoVision Inc / RockVR 系；其同包名（`com.rockvr.moonplayer`）的环境应用 Penthouse 详情页明确列明支持 PICO Space Pro。MOON 详情页为前端 JS 渲染，本次自动抓取仅取得商店外壳，类型标签与应用 ID 取自同站详情页内嵌的官方商店数据，完整字段建议用浏览器复核）【官方商店页：[MOON VR Video Player](https://store-global.picoxr.com/en/detail/1/7204807087128379426)】。
6. **主题 / 壁纸 / 虚拟环境**：本次检索**未找到 PICO 官方面向第三方的"主题/壁纸/环境"独立创作者上传平台或分成计划**（搜索结果仅有第三方主题站与无关 Shopify 主题）。现实路径是把环境做成**完整 App/体验**上架商店：例如 "Penthouse at Stellacropolis City"（未来城市公寓环境，含大量自定义、双大屏观影、物理光照，**USD 4.99**，分类 App，更新于 2025-05-19，Supported Platforms 明确含 **PICO Space Pro**）就是"可售卖虚拟环境"的成熟形态【官方商店：[PICO Store - Penthouse at Stellacropolis City](https://store-global.picoxr.com/en/detail/3/7428142646092365860)】。PICO OS 6 的空间环境/壁纸能力与 Spatial Video/Spatial Mesh 等 SDK 能力也让"环境类应用"可以用 Spatial SDK 原生实现。
7. **PICO LBE 大空间内容发行平台（线下场馆/B2B）**：`https://lbe.picoxr.com/distribution` 是 PICO 面向大空间/LBE（Location-Based Entertainment）场景的内容发行与运营解决方案官网，文档站 `https://lbe.picoxr.com/docs/lbe/desc`，面向把 VR/MR 内容铺到线下体验店、景区、展馆的合作方【官方：[LBE 发行平台](https://lbe.picoxr.com/distribution) · [解决方案概述](https://lbe.picoxr.com/docs/lbe/desc)】。这是空间游戏/沉浸内容除个人商店外的**机构发行渠道**，适合 Neon Coaster 这类街机/大空间玩法对接。
8. **社区与创作者阵地（流量与反馈渠道，非交易通道）**：中国区 **PICO 社区论坛** `https://bbs.picoxr.com/`（含开发者版块，如 [category/152](https://bbs.picoxr.com/category/152)）；全球 **PICO Community** `https://community.picoxr.com/`（如 [EU 开发者版块](https://community.picoxr.com/eu/category/7177278566436962310)）；官方 **PICO Developer Community 已升级**（博客公告 "Big Update: PICO Developer Community Is Now Fully Upgraded"，Vibe Lab 落地页明确提到 Discord 互动与 Mentor 带练）【官方博客：[join-discord-community](https://developer.picoxr.com/blog/join-discord-community/) · [分发落地页](https://developer-cn.picoxr.com/distribute/)】；代码与样例在 [github.com/Pico-Developer](https://github.com/Pico-Developer)；活动资讯在开发者博客 `/blog/?tab=events`。
9. **侧载/自分发（自有设备与测试，不提供商店发现）**：`adb install`、`pico-cli app install`、PDC 1.5.1 与 GitHub Releases 直链可用于自有设备、小范围测试与 Demo 分发（操作细节见 [`DEVELOPER_FIELD_NOTES.md`](../../DEVELOPER_FIELD_NOTES.md) 与 [`DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md)）。第三方 APK 市场/侧载商店（如面向中文用户的"快斯特宝箱" `sidequest.cn`、以 Quest 为主的 SideQuest 主站）**不是 PICO 官方渠道**；快斯特宝箱客户端下载页自称支持 PICO Neo3、PICO 4、PICO 4 Ultra（未列 PICO Space Pro），但未找到其与 PICO 官方合作的证据，其 PICO 适配与合规状态仍无法独立核实，不建议作为商业发行主通道【第三方线索：[SideQuest](https://sidequestvr.com/) · [快斯特宝箱](https://www.sidequest.cn/client)】。

### 九、赛事与激励（与账号/上架直接相关的"赚钱"入口）

- **PICO Space Program 2026 中国区**（`spaceprogram-cn.picoxr.com`，规则 PDF 同站）：面向中国区 XR 开发者，三赛道（Spatial Kotlin / Unity Spatial / 沉浸内容 OpenXR-Unreal）+ 跨赛道最佳创意；时间节点：报名 10-29 启动、提交 11-25 开放、**报名与提交均于 2026-12-19 09:00（UTC+8）截止**、12-19–23 初筛、12-24 公布决赛、12-26 北京大钟寺线下路演；12-04–12-18 的周五/六/日在京沪广字节办公室开放真机调试预约（每时段 2 小时、每时段 ≤3 组），参赛者**不需要自有设备**（模拟器可开发）；每队 ≤4 人，学生团队在最佳创意奖优先；须关联 GitHub 仓库 + Commit ID + 可安装包 + 素材；准入门槛含可安装启动、核心流程可用、**连续 30 分钟无崩溃**、无侵权/恶意代码/隐私风险。奖项（官网卡片）：最佳 Spatial ¥60,000×2 组 + 每组 1 台 Space Pro；最佳 Unity Spatial ¥20,000×2 + 设备；最佳沉浸内容 ¥20,000×2 + 设备；优秀 Spatial ¥10,000×5；最佳创意 ¥10,000×5；首页宣传总奖池/硬件福利口径 **¥462,400+**（列明现金奖项合计 ¥300,000，差额应为硬件/周边/其他档位资源，以规则 PDF 与官方通知为准）。获奖义务：**在 Vibe Lab 以真实信息注册并发布获奖作品、保持可下载**，逾期或擅自下架可被追回奖金；PICO 代扣个税并收集每位获奖者身份证号；入选作品授予 PICO 全球免费非独占可转授权的发布/展示/改编许可（至著作权保护期届满），署名权按惯例协商；参赛者对未公开规则/技术信息负保密义务【官方：[官网](https://spaceprogram-cn.picoxr.com/) · [规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)】。
- **海外 "Build with AI" PICO Space Program（Devpost）**：$50,000 奖池、截止 2027-02-01，细节与 COI 边界见 [`CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md)（入口 `https://pico-space-program.devpost.com/`）。
- **历史资助计划**：2022 年 $12M Developer Incentive Program（见第三节），说明 PICO 对优质 B2C 内容有直接资助传统；当前可通过控制台"合作伙伴"表单、工单与开发者关系渠道对接【官方分发页有"合作伙伴/行业方案与合作资源，提交后我们联系你"入口：[分发落地页](https://developer-cn.picoxr.com/distribute/)】。

---

## 来源表

| 标题 | URL | 日期/版本 | 要点 |
| :--- | :--- | :--- | :--- |
| 注册开发者帐号（PICO 中国文档） | https://developer-cn.picoxr.com/document/distribute/create-a-developer-account/ | 2026-12-04 访问 | 免费账号；选区域（中国大陆/其他地区含港澳台）；同意条款；注册步骤 |
| Create a developer account（PICO 全球文档） | https://developer.picoxr.com/document/distribute/create-a-developer-account/ | 2026-12-04 访问 | 同构英文流程；region 选择 |
| 管理组织 / 创建组织（中国文档，含各国证件表） | https://developer-cn.picoxr.com/document/distribute/create-organization/ | 2026-12-04 访问 | 组织=发行主体；个人身份证/企业统一社会信用代码+对公验证；锁定字段；各国证件类型 |
| 应用分发概览（十步流程） | https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/ | 含"自 2025 年 4 月起个人可自助上架并分发付费内容" | 全流程；组织审核约 1 工作日；审核 5–7 工作日；按月结算；协议签署分工 |
| 创建应用 | https://developer-cn.picoxr.com/document/distribute/create-an-app/ | 2026-12-04 访问 | 名称查重；Web 应用勾选；App ID/Secret；名称占用申诉邮箱与 3 工作日 |
| 应用信息审核标准 | https://developer-cn.picoxr.com/document/distribute/app-information-review/ | 2026-12-04 访问 | 全部素材尺寸/数量；文本限制；中文隐私政策；IARC；定价/折扣规则；拒审情形；CN 暂不支持 IAP/DLC 表述 |
| 发布正式应用 | https://developer-cn.picoxr.com/document/distribute/formal-app/ | 2026-12-04 访问 | 提交版本；周四发布日；CN 首发周四 10:00；测试账号要求；审核时长；撤回降权 |
| 使用测试渠道 | https://developer-cn.picoxr.com/document/distribute/use-the-testing-channel/ | 2026-12-04 访问 | 测试用户手机号/邮箱；300 上限；区域隔离；xlsx 批量；Library 订阅获取 |
| 渠道类型 | https://developer-cn.picoxr.com/document/distribute/channel-types/ | 2026-12-04 访问 | 消费者/企业商店 × 中/海外；Alpha/Beta/RC |
| 签署《PICO 开发者产品分发协议》（电子牵） | https://developer-cn.picoxr.com/document/distribute/sign-the-pico-developer-product-distribution-agreement/ | 2026-12-04 访问 | 企业消费者商店前置；签署人实名三要素一致；三个入口；协议中心 |
| 中国大陆应用内容准则 | https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/ | 2026-12-04 访问 | 实名+防沉迷；UGC 内容检测；游戏无广告；资质原则；消费者商店拒企业向；内容红线；投诉渠道 |
| 非中国大陆应用内容准则 | https://developer-cn.picoxr.com/document/distribute/content-review-for-non-mainland-china/ | 2026-12-04 访问 | 海外内容标准 |
| PICO XR 检查（PXRC）指南 | https://developer-cn.picoxr.com/document/distribute/app-review-overview/ | 2026-12-04 访问 | 三大审核支柱；功能审核报告；PXRC 分类 |
| PXRC 官方功能检查清单 | https://developer-cn.picoxr.com/document/distribute/functional-requirement-checklist-for-official-apps/ | 2026-12-04 访问 | 包体/声音/性能/系统/安全/输入/手势/MR 等逐项检查 |
| PICO Vibe Lab 平台作品发布指南（中国区） | https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/ | 2026-12-04 访问 | 创作者平台地址；GitHub+Commit ID+Deploy Key；自动+人工审核；素材规格；状态机 |
| Complete payment information（全球） | https://developer.picoxr.com/document/distribute/complete-payment-information/ | 2026-12-04 访问 | 抖音 UID 结算；身份证手持自拍；地址证明；海外银行/SWIFT/IBAN/税；实名一致 |
| Automatic settlement and payment（全球） | https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/ | 2026-12-04 访问 | 月报 15 日前；20 日付款；门槛结转；10% 新加坡预提税；COR 协定；CN 个税代扣/企业发票；pico_revinfo |
| Pico App Developer Terms | https://developer.picoxr.com/terms/ | Last Updated 2024-12-12 | 海外主协议；Pico Immersive Pte. Ltd.；新加坡法/SIAC；许可与赔偿；付费另签协议 |
| PICO 开发者平台隐私政策 | https://developer-cn.picoxr.com/agreement/ | 2025-05-23 生效 | 手机号实名注册；开发者资料/营业执照；个人付费需抖音 UID+实名姓名身份证；客服渠道 |
| 官方博客：个人开发者自助上架与付费分发 | https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/ | 2025 年（对应 2025-04 政策） | 全线上自助；Discover Indies 专区； indie 开发者证言 |
| 官方博客：heyVR.io 成为首个上架 PICO 商店的 Web App | https://developer.picoxr.com/zh/blog/oru5hv2u/ | 2024-07-30 | PWA/URL 提审流程；Web App 审核与全球发布；生态合作联系 |
| 官方博客：PICO officially supports Web Apps | https://developer.picoxr.com/blog/en_web/ | 2023-10-30 | Web 开发者支持与 PWA 流程 |
| Avatar 资产平台快速开始 | https://developer-cn.picoxr.com/document/avatar-asset-platform/get-started-with-avatar-asset-platform/ | 2026-12-04 访问 | 个人创作空间；资产类型；加入/创建应用 |
| 分发落地页（PICO Store / Vibe Lab 双通道） | https://developer-cn.picoxr.com/distribute/ | 2026-12-04 访问 | Vibe Lab 无需组织认证、24 小时、五维评分、Discord/Mentor；Store 变现能力清单；合作伙伴入口 |
| PICO Space Program 2026 官网 | https://spaceprogram-cn.picoxr.com/ | 2026 年赛事（10-29 启动） | 奖池/奖项/赛程/赛道/评分/FAQ/真机预约 |
| PICO Space Program 规则说明 PDF | https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf | 2026 年 | 准入门槛；材料；税务代扣与身份证；Vibe Lab 发布义务与奖金追回；授权与保密 |
| PICO OS 6 / Project Swan 特别活动博客 | https://developer-cn.picoxr.com/blog/pico-developer-special-event-2026/ | 2026-03（3 月 2 日预告） | OS 6 支持空间应用/OpenXR/WebXR/安卓/Web/串流；Spatial SDK；全球先锋体验计划 |
| PICO Store 中国网页商店 | https://store.picoxr.com/cn | 2026-12-04 访问 | 栏目含无手柄专区、PICO Space Pro 专区、游戏/应用/免费；热线与备案 |
| PICO Store 全球网页商店（含环境类付费 App 实例） | https://store-global.picoxr.com/en/detail/3/7428142646092365860 | 页面更新 2025-05-19 | "Penthouse at Stellacropolis City" $4.99 环境 App，支持 PICO Space Pro；商店分类与详情字段 |
| PICO 社区论坛（中国） | https://bbs.picoxr.com/ | 2026-12-04 访问 | 官方论坛；开发者版块 category/152（JS 站，需浏览器渲染） |
| PICO Community（全球） | https://community.picoxr.com/eu/category/7177278566436962310 | 2026-12-04 访问 | 全球社区与开发者版块 |
| PICO 大空间内容发行平台 LBE | https://lbe.picoxr.com/distribution | 2026-12-04 访问 | 线下大空间内容发行/B2B |
| 映维网（腾讯新闻转载）：Early Access 通道上线 | https://view.inews.qq.com/k/20241127A0432E00?no-redirect=1 | 2024-11-26/27 | 2024-07 无门槛开放宣布；Early Access 落地；旧 PICO Lab 入口取消、存量转正式+早期标签；当时个人仅免费 |
| 极客公园：PICO×抖音 VR 全景创作计划 | https://www.geekpark.net/news/315156 | 2023-02-21 | 抖音报名/上传→PICO 视频分发；Dou+ 与 5k–50k 现金奖；Insta360 合作 |
| Maidev XR：PICO TV × DeoVR Creator Call | https://www.maidevxr.com/vrmr/picoxr/6605/ | 2026-08-17 | 最高 $1000/项目；8K30fps；PICO TV 中国先发；需企业主体开票；赛程 |
| DeoVR 官方征集公告 | https://deovr.com/blog/257-deovr-x-pico-create-beyond-creator-call-with-up-to-1000-production-support | 2026-08 | 同一计划官方口径与条款入口 |
| DeoVR 创作者条款 | https://deovr.com/contest-terms | 2026 年 | 内容许可与参赛条款 |
| DeoVR 创作者信（平台上传通道） | https://deovr.com/blog/254-a-letter-for-new-creators-on-deovr-embark-your-vr-journeys-today/ | 未标注（访问 2026-12-04） | DeoVR 作为独立 VR 视频分发平台 |
| 游企帮：个人开发者如何合法取得游戏版号 | https://www.youqibang.com/policy/57 | 2026-06-19 | 个人不能直接申请版号；企业+软著+ICP/EDI/文网文+出版单位；6–10 个月；行业服务商口径 |
| 国家新闻出版署游戏审批结果 | https://www.nppa.gov.cn/bsfw/jggs/yxspjg/ | 持续更新 | 版号官方查询入口 |
| The Ghost Howls：Pico $12M Developer Incentive Program 申请指南 | https://skarredghost.com/2022/10/13/pico-developer-incentive-program/ | 2022-10-13 | 2022 年 1200 万美元基金、单内容最高 200 万；面向资深 B2C；申请 2022-10-08 开放、周审 |
| EndlessWiki: Pico Store | https://www.endlesswiki.com/wiki/Pico_Store | 无明确日期/引用（2026-12-04 复核可打开） | 第三方称通常 70/30 分成、30+ 国家；站点为按需自动生成 Wiki、无引用且含可疑表述，低权威，仅作线索 |
| SideQuest 主站 / 快斯特宝箱 | https://sidequestvr.com/ · https://www.sidequest.cn/client | 2026-12-04 访问 | 第三方侧载商店线索；SideQuest 以 Quest 为主；快斯特宝箱客户端页自称支持 PICO Neo3/4/4 Ultra，PICO 官方关系未证实 |
| 仓库内文档：DISTRIBUTION_AND_STORE.md | `docs/DISTRIBUTION_AND_STORE.md`（本仓库） | 核验截止 2026-12-03 | 打包/签名/16KB 对齐/R1001 图标/CLI/Vibe Lab 命令/PXRC 技术细节 |
| 仓库内文档：CONTESTS_AND_AWARDS.md | `docs/CONTESTS_AND_AWARDS.md`（本仓库） | 核验截止 2026-12-03 | 双赛区赛事细则、COI 边界、项目矩阵参赛映射 |

---

## 可落地的点子（按价值排序）

### 1. 【本周必做】用最成熟的一个作品冲刺 PICO Space Program 中国区（截止 12-19 09:00）
- **做法**：从现有矩阵选完成度最高、最符合"多窗口 + Spatial SDK/Unity Spatial"的作品（首选 NetSight 或 HoloVoice 的 Spatial Compose 版本），按规则备齐：GitHub 仓库地址 + 完整 Commit ID（私有库配只读 Deploy Key）、可安装 arm64 APK（过 16KB 对齐与 R1001 分层图标）、一句话简介/简介/标签、1024² 图标 + 2560×1440 海报 + ≥1 张详情图、<3 分钟实录演示；在 `spaceprogram-cn.picoxr.com` 报名并提交，同时在 Vibe Lab 创作者平台提交同一作品（获奖义务要求 Vibe Lab 真实发布）；按六维评分补强：创新点叙事、多窗口闭环、30 分钟稳定性、开源仓库 README 与可二次开发接口。
- **收益**：现金 ¥10k–60k/档 + 6 台 Space Pro 之一的可能 + 官方生态推荐 + Vibe Lab/Store 曝光；即使不获奖，也完成了一次官方审核与素材标准化。
- **所需能力**：现有工程能力已具备；需要 1–2 个工作日做素材、演示视频与提交材料；若以团队名义领奖，或作品涉及既有项目/第三方权属，先按 [`CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md) 的 COI 与权属清单完成合规核查；奖金需提供身份证信息并被代扣个税。**努力程度：M（时间紧但材料大半现成）。**

### 2. 【本周可完成】双区开发者账号 + 组织 + 收款资料一次配齐
- **做法**：①中国区：用本人手机号注册 `developer-cn.picoxr.com` → 创建**个人开发者组织** → 上传身份证完成主体资质（约 1 工作日）→ 在财务信息填抖音 UID（先确认抖音钱包已开通、绑定实名银行卡）→ 实体信息按要求准备身份证手持照与 90 天内地址证明；②海外区：用邮箱注册 `developer.picoxr.com`（选 Other regions）→ 创建个人组织、上传护照/驾照 → 财务信息先填银行与税务资料（暂无海外银行可先完成组织认证，收款后补），了解 10% WHT 与 COR 协定流程；③把账号、组织 ID、App ID/Secret、工单邮箱、协议状态记入项目的私密运维文档（**不要写入公开仓库**）。
- **收益**：解锁全部提审通道；2025-04 起个人可直接卖付费内容；为 2027 海外上市与 2027-02-01 截止的 Devpost 全球赛提前占位。
- **所需能力**：本人身份证件、手机号、抖音账号、（海外）银行账户；约半天操作 + 1–3 天审核等待。**努力程度：S。**

### 3. 【2–4 周】把 WebSpatial 作品以 PWA/Web App 通道首批上架，抢"OS 6 原生空间 Web 应用"叙事
- **做法**：选 GazeDrop 或 HoloVoice 的 WebSpatial 版本，补齐生产级 `app.webmanifest`（snake_case 字段、xr_main_scene）、HTTPS 托管、中英文隐私政策（写明数据存储地点）、1024 图标与 2560×1440 截图；在控制台创建应用时勾选"这是一个 Web 应用"，按 heyVR 路径提交 URL 提审；用 `chrome://inspect` 与真机 WebApp Runtime 做验收（参考 [`DEVELOPER_FIELD_NOTES.md`](../../DEVELOPER_FIELD_NOTES.md)）。
- **收益**：免 APK/免 16KB 对齐/免签名证书维护，更新即时；进入 PICO Store 应用库与 Discover Indies；可对外讲"首批 PICO OS 6 WebSpatial 原生应用"。
- **所需能力**：现有 WebSpatial 工程 + 一个 HTTPS 域名/托管 + 隐私政策文案。**努力程度：M。**

### 4. 【1–2 周】在 pico-space-pro-kit CLI 中固化"上架预检 + 素材生成"能力
- **做法**：新增 `pico-cli store assets`（按官方规格校验/生成 1024² 分层图标、2560×1440 海报、截图数量与体积、视频规格）、`pico-cli store preflight`（串联 arm64-v8a、16KB 对齐、包名/签名/versionCode 不变量、targetSdk、R1001 图层、隐私政策 URL、中文协议、测试账号清单、PXRC 关键项自查，输出可勾选报告）、`pico-cli account checklist --region cn|global`（账号/组织/资质/收款/协议/测试用户逐项状态与官方链接），并把 Space Program/Vibe Lab 提交所需 `vibelab.yaml` + Commit ID 流程做成模板命令。
- **收益**：把本次调研的合规知识变成仓库的可复用资产，也是 Space Program 评分中"完成度/开源可二次开发加分"的直接素材；后续每个项目上架成本大幅下降。
- **所需能力**：Go CLI 开发（仓库已有 internal 结构）+ 图像校验（可用 `sips`/ImageMagick/Go image）。**努力程度：M。**

### 5. 【中长期决策】Neon Coaster 的中国区版号路线与"海外先行"
- **做法**：短期（1–2 月）先完成海外区上架：IARC 免费分级、英文/至少英语素材、银行收款，参加 Devpost 全球赛；中国区先以 Vibe Lab 免费创意版 + 接入平台免费内容检测（若有排行榜/UGC）+ 实名/防沉迷方案验证反响。中期若要在中国区做付费商业游戏：注册有限公司、申请软著、办理 ICP/文网文（或与持牌出版单位/发行方合作），预留 6–10 个月；或通过 PICO BD/合作伙伴表单探讨联合发行（2022 年 $12M 激励计划即面向成熟 B2C 团队）。
- **收益**：避免"做完才发现中国区无法商业化"的最大时间风险；海外收入与赛事奖金不受版号约束。
- **所需能力**：法务/合规预算与公司主体（或发行合作方）；工程侧需实现实名/防沉迷/内容检测接口。**努力程度：L。**

### 6. 【持续】空间视频与创作者资助通道：把产品 Demo 变成可发行内容
- **做法**：为 Neon Coaster、HoloVoice 制作 8K/30fps+、≥3 分钟的 VR180/360 或高质量空间视频（用 Spatial Video sample 能力与真机录屏/渲染），关注 DeoVR Blog 与 PICO 社区的下一轮 PICO TV × DeoVR Creator Call（按 2026 周期节奏预计年中/年末征集，资助最高 $1000 且需经营主体开票——可先用个人作品投 DeoVR 常规上传与抖音 VR 全景计划类活动）；视频同时用作商店详情视频（≤3 个、≤100MB、1080p/1440p）与赛事演示。
- **收益**：直接资助 + PICO TV/DeoVR/抖音多端分发 + 商店转化素材 + 社媒传播奖。
- **所需能力**：视频制作/VR 拍摄或引擎渲染、剪辑；若申请资助需个体工商户/公司主体与发票能力。**努力程度：M。**

### 7. 【2–4 周】Avatar 资产与"环境类 App"两条内容资产通道
- **做法**：把 Persona/Buffin 的形象体系做成 PICO Avatar 资产平台资产（个人创作空间即可上传自定义 Avatar/骨架/动画），在 HoloVoice/社交场景中引用；把 Neon Coaster 或自研空间场景打包成"可售卖环境/体验 App"（参照 Stellacropolis 的 $4.99 模式：完整环境 + 自定义 + 大屏观影/交互），走正常 Store 提审并标注支持 Space Pro。
- **收益**：进入 PICO 身份/社交层与环境品类的发现位；资产可被其他应用复用带来生态曝光；环境 App 是个人开发者无需版号压力较小的内容形态（仍需按内容准则审核）。
- **所需能力**：Avatar 工具链（Unity Avatar Uploader）或 Spatial SDK 场景开发；美术资产。**努力程度：M。**

### 8. 【按项目定位】生产力/企业向产品走企业商店 + LBE/行业合作
- **做法**：NetSight（MR 网络可视化）与 HoloVoice（会议字幕/翻译）定位为生产力工具，除消费者商店的免费/付费工具版外，在控制台创建**企业商店（中国大陆/非中国大陆）**渠道版本，准备企业采购所需的稳定签名、批量分发与隐私说明；Neon Coaster 的大空间/街机版本对接 `lbe.picoxr.com` 发行平台与 PICO 合作伙伴表单。
- **收益**：避开"企业向应用上消费者商店被拒/下架"的规则风险；打开 B2B 采购与线下场馆收入。
- **所需能力**：企业版功能（设备管理/批量配置/数据导出）、商务对接；若作品源自既有项目或第三方成果，必须先完成权属与 COI 核查。**努力程度：L。**

### 9. 【持续，低成本】社区与开源运营作为分发杠杆
- **做法**：在 bbs.picoxr.com 开发者版块、global community、官方 Discord 持续发开发日志与 Showcase；把 `pico-space-pro-kit` 与各示例以 MIT/Apache 开源并在 README 标注 PICO Space Pro/OS 6 兼容；全球赛期间在 X/YouTube/LinkedIn 发带 `#PICOSpaceProgram` 的实录帖（Devpost 设 Most Viral 奖）；每个提审版本附审核备注时引用开源仓库与实测数据。
- **收益**：官方推荐/ Mentor/资源倾斜的重要依据；赛事评分"开源加分"；长期 SEO 与招聘/合作机会。**努力程度：S（持续投入）。**

---

## 对现有项目的启示

- **`pico-space-pro-kit` CLI（本仓库）**：本报告的规格与流程应沉淀为 CLI 的 `account`/`store` 子命令与预检规则（见点子 4）。特别注意双区差异要做成 `--region cn|global` profile：中国区发布走 `pico-release-cli-cn` + 抖音 UID 结算 + 中文隐私政策 + 周四 10:00 首发窗口；海外走 `developer.picoxr.com` + 银行/税务 + IARC。报告中发现的官方素材尺寸表、300 测试用户上限、5–7 工作日审核、电子牵签署路径都应进入 `docs/` 与命令帮助，避免每次重新调研。
- **GazeDrop**：眼手交互游戏天然契合 Space Program"交互体验 15 分（眼手/手势自然、多窗口）"与 PXRC 手势追踪项；务必落实仓库已记录的"未捏合不触发 hover"注视隐私规则（CE 避坑），并准备 Web App 通道版本快速上架；若含排行榜/昵称 UGC，中国区需内容检测与实名方案，否则先做无 UGC 版本。
- **HoloVoice**：麦克风/端侧模型/翻译涉及敏感权限与隐私，中文隐私政策必须逐项列明录音、模型存储位置（头显 UFS 本地）、是否联网；作为工具类应用可走消费者商店（非游戏，不适用版号/防沉迷条款，但内容准则与隐私要求同样严格）；会议场景天然适合企业商店；全球 Devpost 的 *Best Use of Frontier Models* 与 *Best Use of Agentic Workflow* 专项奖与它高度匹配；空间视频 Demo 可投 PICO TV×DeoVR。
- **NetSight**：MR 网络可视化是"真正的空间应用 + 多窗口"的最强候选，建议作为 Space Program 中国区 Spatial 赛道主攻作品（¥60,000 档）；其企业/运维属性提示应同步准备企业商店渠道与数据隐私说明（网络拓扑数据可能敏感，公开演示用脱敏拓扑）。
- **Neon Coaster**：对应"沉浸内容创作"赛道（OpenXR/Unity Full Space）与 LBE 大空间发行；中国区商业化受版号路径约束，建议海外先发 + IARC，中国区 Vibe Lab 免费验证；赛道评审要求 30 分钟无崩溃，需把帧率/热耗稳定性作为提交前硬门槛；宣传用空间视频按 8K/30fps 标准制作。
- **Persona / Buffin**：优先接入 Avatar 资产平台获得社交层分发；若含自由文字/语音社交，中国区内容准则对 8+/12+ 分级有明确限制（8+ 不得有陌生人自由交流、自由文字社交系统对应更高分级与内容审核），需在设计期就加入过滤、举报、封号与实名能力，或把社交功能限定为预设互动。
- **办公协作类客户端（含真实企业账号与办公数据的项目）**：此类产品**公开上架前必须独立构建脱敏演示版**（独立测试账号、假数据、无 Cookie/Token/内部域名），并完成权属、品牌/接口合规与利益冲突（COI）核查（参见 [`CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md) 已列边界）；定位上应走企业商店而非消费者商店；在合规核查完成前，不建议提交任何带真实界面的赛事材料或公开截图。
- **空间小游戏矩阵**：最适合"Vibe Lab + Space Program"流水线——用 `pico-cli` 与仓库模板在数天内产出完整闭环小游戏，按统一素材规范批量准备；每个游戏独立应用、避免"多个相似内容"拒审；先以免费 + Early Access 积累评价与数据，再对表现好的作品做付费版与正式商店提审；个人开发者 2025-04 起已可对这些作品直接开付费买断（中国区抖音钱包结算）。

---

## 待验证

1. **PICO 中国区提审是否强制要求游戏版号/软著/ICP 证书**：公开文档只有原则性资质条款，未找到逐项清单；建议提工单（控制台 > 我的工单）或联系开发者关系/pico-devcenter@bytedance.com 取得书面口径，并在 NPPA 官网核对同类 PICO 游戏的版号情况。
2. **中国区 IAP/DLC/订阅当前是否开放**：[应用信息审核标准](https://developer-cn.picoxr.com/document/distribute/app-information-review/) 页面写明"目前中国大陆地区暂时不支持 IAP、DLC 功能"，而 [分发落地页](https://developer-cn.picoxr.com/distribute/) 宣传"付费下载、应用内购、DLC 与订阅等商业化能力"，仓库旧文档称 Early Access 支持 IAP；三者时间点/区域口径可能不同，需以控制台当前可选项与工单答复为准。
3. **结算最低付款门槛的具体金额**与中国区个人抖音钱包结算的到账周期/个税税率明细：官方结算文档只写"minimum payment threshold"未给数字。
4. **PICO Developer Program（资助/样机/专项资源）当前申请入口与额度**：2022 年 $12M 计划为历史信息，旧 program URL 已 404；需在新控制台/合作伙伴表单或通过 BD 获取现行计划。
5. **Vibe Lab"无需组织认证、24 小时上架"的实际执行边界**：官方营销页如此宣称，但发布指南要求 PICO 开发者账号且作品仍过审核；建议用一个最小作品实测从提交到站内信的真实时长与所需账号状态。
6. **《PICO 开发者产品分发协议》完整文本与分成比例**：该协议在"电子牵"/协议中心登录后可见，公开网页只有全球《Pico App Developer Terms》（2024-12-12）；70/30 分成仅见无引用第三方 Wiki，签约前务必逐条阅读结算/分成/违约/数据条款。
7. **一手开发者社区经验**：本次调研环境中 Reddit JSON 接口对脚本返回 403、`bbs.picoxr.com` 与部分 Next.js 页面需浏览器渲染；建议用 Ego Lite 无头浏览器或人工在 `r/Pico`、PICO 论坛开发者版块、知乎/CSDN 检索"PICO 上架 拒审/认证/结算"补充真实案例与时间线。
8. **PICO Space Pro 在全球商店的上架节奏**：全球商店详情页已把 PICO Space Pro 列入 Supported Platforms，但硬件海外销售按现有报道为 2027 年起；海外账号现在可注册并为其他 PICO 设备上架，Space Pro 专属素材（R1001 分层图标）建议提前按规范准备。
9. **第三方渠道（sidequest.cn 等）的性质与 PICO 兼容性**：未找到其与 PICO 官方合作的证据，商业发行不建议依赖。
10. **赛事报名的实际表单与 COI 审查**：Space Program 官网"立即报名"的表单链接在前端 JS 中动态加载，本报告依据官网正文与规则 PDF；报名前以官网当日跳转的正式报名表与规则最新版本为准，并按用户自身情况完成利益冲突核查。
