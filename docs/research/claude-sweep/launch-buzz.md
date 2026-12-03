# PICO Space Pro 发布期社交舆论普查：X / Hacker News / V2EX / 即刻 / 微博与发布会公开信息

> **调研主题**：2026 年 12 月 2 日 PICO Space Pro（机型 B3110 / 代号 swan / SM8850P 级骁龙至尊空间计算处理器 + 自研 PICO Luna / PICO OS 6）发布前后，X/Twitter、Hacker News、V2EX、即刻、微博五大平台的讨论——规格、价格、与 Apple Vision Pro / Samsung Galaxy XR / Meta Quest 对比、开发者兴奋点与批评——以及发布会公开信息。
> **数据快照**：2026-12-04 03:40（北京时间）。新品发布仅约 34 小时，社交数字增长极快，读者看到本文时互动量会更高。
> **证据分级**：【官方】= PICO 官方新闻稿、官方微博、官方开发者文档口径；【媒体】= 科技媒体报道/测评（含商单性质 KOL）；【用户】= 社交平台普通用户或博主一手帖文/评论；【API 快照】= 平台公开检索接口当日返回。本报告只使用公开网页与公开 API，不含任何非公开材料，不涉及报告作者身份与雇主。
> **方法与覆盖**：WebSearch 10 组查询（第 11 组起本会话共享 WebSearch 预算耗尽，未再使用搜索引擎）；curl/API 直连检索 25 次以上，包括 HN Algolia（标题/全文多组查询）、sov2ex（V2EX 全文搜索，`sort=sumup|created`）、微博移动版访客体系 API（4 个重点帖全文 + 5 组关键词搜索 + 官方账号时间线 + 8 个重点帖热评约 150 条）、Nitter 实例探测、Reddit/Redlib/PullPush 探测、X Guest API 探测、Jike Web/API 探测；深读 9 篇长文（官方稿、Road to VR、The Ghost Howls、爱范儿、每日经济新闻、凤凰网/差评、新浪/IT之家、网易号卡兹克、MindStudio）。B 站视频生态已由同目录 [`bili-space-pro.md`](./bili-space-pro.md) 详查，本报告只在交叉处引用，不重复。

---

## 一、结论速览（10 条）

1. **发布会事实链已完整且多源互证**：2026-12-02 14:30（北京时间）直播发布，当日 17:00 全渠道开售；Slogan「Shape Your Space」。16+256GB 正价 ¥15,999、16+512GB ¥17,499；12 月 2–6 日每天全平台限量 1000 台，256GB 首发到手 ¥13,499（直降 ¥2,500）、512GB 首销 ¥14,999，赠价值 ¥888 礼包（手柄+佩戴组件+多款应用）；海外 2027 年陆续发售【官方，[人民邮电报稿](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)、[@PICO-XR 开售帖](https://m.weibo.cn/detail/5371736176197950)、[小白测评价格帖](https://m.weibo.cn/detail/5371709224126494)】。企业版 256/512GB 据传 ¥25,000/¥26,000，与消费版同步发售，但价格仅见英文媒体与微信群爆料口径【媒体，[Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)、[The Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)；[每经证实企业版同步发售](https://news.qq.com/rain/a/20261204A00UB800)】。

2. **销量叙事是「限量秒空」，但口径有时间差**：官方日报称 12 月 3 日 00:00 批次 1000 台「半小时内售罄」（[官方日报 12-03](https://m.weibo.cn/detail/5371850846898522)），12 月 4 日 00:00 批次「线上平台 10 分钟内售罄」（[官方日报 12-04](https://m.weibo.cn/detail/5372200673608821)）；而科技美学 B 站视频标题与微博 @屏幕美学派 使用「10 秒售罄」说法（[微博](https://m.weibo.cn/detail/5372166963200150)）。「10 秒」与官方「10 分钟/半小时」可能指不同平台/不同场次，需以电商后台与官方后续口径核验。与此同时，官方日报评论区出现发货投诉（用户「真丁塘理」：「首销一千台都发不出货，你们怎么准备的？」），另有用户在测评微博下问「为何要延迟 7 天发货」【用户】。

3. **微博是本次发布中文舆论的第一主场，且情绪结构清晰：KOL 传播量高、普通评论以「贵 + 不知道能干啥」为主**。互动最高的价格帖来自 @小白测评（436 万粉，111 赞/42 评），热评高赞包括「真的有人买这个玩意嘛？」（5 赞）、「是不是都卖给数码博主了」（3 赞）、「这东西，软件适配不到位，极可能成为前者（电子艺术品）」；@影视飓风 微博评论区高赞「15999 吗 那我还是先去买一下三折叠吧」「能弥补……几天新鲜劲过了之后变吃灰神器的格局吗」【用户，[小白帖](https://m.weibo.cn/detail/5371709224126494)、[影视飓风帖](https://m.weibo.cn/detail/5371722888908193)】。

4. **「使用场景/生态怀疑」是跨平台、跨语言的第一批评，而非参数**。微博差评君帖热评「还是没看懂能覆盖什么使用场景」「强如苹果也没把生态做起来，实在想不到什么使用场景」「苹果都放弃了」；V2EX 历史帖甚至有「为啥没有 Vision Pro 的节点呢？」（2026-01，19 回复）；英文评论员 SkarredGhost 的核心保留也是「XR is a solution looking for a problem」、受众只剩「crazy enthusiasts, content creators, and big enterprises」【用户/媒体，[差评君帖](https://m.weibo.cn/detail/5371727552708954)、[SkarredGhost](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)、sov2ex 帖 1187770】。

5. **轻量化（264g 分体）是唯一跨圈层一致的兴奋点**。微博 @胜利文绉绉 拆解帖热评最高赞是「等一个拆解，看看里面是怎么做到减重不缩水的」（60 赞）、「很多 VR 产品为了堆硬件，完全忽略佩戴感受」（33 赞）；@差评君 自掏腰包下单并发布自建面部压力传感器测试（称 Space Pro 面部压力「纯碾压」另外三款）；凤凰网/差评长文记录其 4 采样点压力实验（Vision Pro 某点约 40 vs Space Pro 十几甚至个位数）【用户/媒体，[胜利帖](https://m.weibo.cn/detail/5371727813018586)、[差评君帖](https://m.weibo.cn/detail/5371727552708954)、[凤凰网](https://tech.ifeng.com/c/8yXTZ516hiG)】。

6. **开发者兴奋点集中在「PICO CLI + Agent vibe coding + Vibe Lab + Seedance Space」这条新叙事，且已有可核验的现场案例**。差评/凤凰网报道编辑用 PICO CLI 接 Codex 几句话生成眼动应用「战力显示 Pro Max」；网易号「数字生命卡兹克」（11 年 VR 用户）记录让 Claude 经 PICO CLI + Codex + Tripo MCP 在其 RTX 5080 电脑上 overnight 做出霍格沃茨过山车第一版，并命名「Vibe Worlding」；极客湾在测评中自研 CyberDeck MR 应用（详见同目录 [`geekerwan.md`](./geekerwan.md)）。英文媒体亦把「AI development agent ecosystem compatible with Claude, Codex, Copilot」与 Vibe Lab（「the first XR store for vibecoded apps」）作为核心差异点【媒体，[凤凰网/差评](https://tech.ifeng.com/c/8yXTZ516hiG)、[卡兹克](https://c.m.163.com/news/a/LD781D1G055627NS.html)、[SkarredGhost](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)】。

7. **英文硬核社区出现了一次有价值的「规格纠错」X 讨论链**：X 用户 @Kurosa4995（Kurosaくろさ，XR/芯片观察者）12 月 2 日连发两帖，纠正多家媒体把主芯片写成 Snapdragon Reality Elite（Meta VR Glasses / XREAL Aura 所用）的说法，认为 Space Pro 基于更新的 Oryon 核心、实际应为 **Snapdragon 8 Elite Gen 5 或其变体**；该纠正被 The Ghost Howls 采纳并在文中致谢，中文侧差评/凤凰网编辑与 @差评君 微博也独立给出「骁龙 8 Elite Gen5 级别」口径，形成跨语言互证【用户，[原帖 1](https://x.com/Kurosa4995/status/2128210177228956068)、[原帖 2](https://x.com/Kurosa4995/status/2128221856935383373)（引文经 [SkarredGhost 文章内嵌引用](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)读取）、[差评君微博](https://m.weibo.cn/detail/5371727552708954)】。

8. **Hacker News 与 V2EX 在发布后 34 小时内「零讨论」，是最显著的渠道空白**。HN Algolia 标题检索「PICO Space Pro」命中 0；2026-11-01 以来标题含 Pico 的 66 条故事无一与字节 PICO 相关（全是 Raspberry Pi Pico / Pico CSS / Picofly DMCA 等）；12 月以来「PICO XR」「Pico Space」标题命中 0【API 快照，[HN Algolia](https://hn.algolia.com/api/v1/search?query=PICO%20Space%20Pro&restrictSearchableAttributes=title)】。sov2ex 按时间排序检索「PICO Space Pro」最新命中停在 2026-11-30 且无发布相关帖，「PICO」时间序最新一条为 12-02 凌晨的托盘软件帖，**未发现任何 V2EX 发布讨论主题**【API 快照，[sov2ex](https://www.sov2ex.com/api/search?q=PICO%20Space%20Pro&sort=created)】。这与微博/B 站的高热形成鲜明反差，意味着英文开发者社区与中文程序员社区都还是先发窗口。

9. **X、即刻、Reddit 的一手帖文在本调研环境中未能直接取得，属明确缺口而非「没有讨论」**：Nitter 项目因 X Corp 2026 年 8–9 月两封律师函已于 10 月 10 日公告停摆并寻求法律援助，所有公共实例失效（[nitter.net 公告页](https://nitter.net/)）；X Guest Search API 返回 404、x.com 状态页抓取被付费墙/登录拦截；Reddit 搜索 JSON 对本环境出口返回 403 反爬页，Redlib 实例多为 410/418/502/人机验证，PullPush 对 agent 抓取返回 429；即刻 Web 为 SPA、其 `/1.0/search/integrate` 网关在本环境证书不匹配且 404。相关平台的补采路径见「待验证」。

10. **竞品对比的舆论框架高度统一为「对标 Vision Pro、价格约一半、参数纸面胜出，但生态与打磨仍输苹果」；Galaxy XR 与 Quest 在中文讨论中几乎缺席**。Road to VR 给出价格锚点：Vision Pro 美国起售 $3,700、Samsung Galaxy XR $1,800，Space Pro 中国价约 $2,400–2,600、海外预计 2027 年且「likely over $2,000」【媒体，[Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)】；每经给出 Vision Pro 国行重量 719g vs Space Pro 264g；MindStudio 对比文结论是「纸面硬件 Pico 赢、生态 Apple 赢」，并指出 Space Pro 已过 FCC 备案、美国发售日未定【媒体，[MindStudio](https://www.mindstudio.ai/blog/pico-space-pro-vs-apple-vision-pro)】。爱范儿、差评、卡兹克的中文长文均以「豆包版 Vision Pro」「Vision Pro 没做到的事」为叙事，但没有一篇做同场实测对比。

---

## 二、详细发现

### 2.1 发布会公开信息：时间线、规格、价格与生态宣布

**时间线（均为北京时间）**

- 2026-11-30 12:00、12-01 12:00：@PICO-XR 连发倒计时 2 天/1 天微博，预告「12 月 2 日 14:30」发布会直播，Slogan「Shape Your Space」【官方，[11-30 帖](https://m.weibo.cn/detail/5370922661840984)、[12-01 帖](https://m.weibo.cn/detail/5371285066485131)】。
- 2026-12-02 11:00：官方发布直播提醒帖（12 转/37 评/209 赞，为官方账号当日互动最高的预告帖）【官方，[直播预告](https://m.weibo.cn/detail/5371632325756414)】。
- 2026-12-02 14:30：发布会直播开始。多家媒体与 KOL 同日 16:00 后发稿/发博（IT之家 16:40 快讯、小白测评 16:05 价格帖、微博数码 16:48、差评君 17:18）。
- 2026-12-02 17:00：全渠道正式开售；17:14 官方发布产品主帖，17:52 发布开售与权益帖【官方，[主帖](https://m.weibo.cn/detail/5371726475035842)、[开售帖](https://m.weibo.cn/detail/5371736176197950)】。
- 2026-12-03 01:28：官方首销日报（12-03 批次半小时售罄）；12-03 白天起媒体深度稿与 KOL 视频集中上线；12-04 00:38 第二份日报（12-04 批次 10 分钟售罄 + 线下店名单）。

**规格（官方口径为主，媒体补充）**

| 类别 | 参数 | 来源等级 |
| :--- | :--- | :--- |
| 形态 | 分体式：头显仅保留显示/光学/感知/音频，芯片/存储/电池/散热在随身计算盒；定制聚合光纤线连接，100Gbps（10×10G 通道聚合）、线径 4.2mm、两端光电转换、链路时延 <10µs，可同时传 4K 双目画面与 13 路传感器数据 | 【官方】[cnii 稿](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html) |
| 重量 | 头显本体 264g（不含线）；计算盒约 390g（Road to VR 390g；B 站测评黑毛警长称 395g，见 [`bili-space-pro.md`](./bili-space-pro.md)） | 【官方】+【媒体】[Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/) |
| 主芯片 | 3nm 高通「骁龙至尊空间计算处理器」，第三代 Oryon 8 核（2×4.6GHz 超级核 + 6×3.62GHz 性能核）+ Adreno 840；官方称 CPU 性能较骁龙 8 至尊版提升 20%。**型号命名存在社区纠错**：@Kurosa4995 认为实为 Snapdragon 8 Elite Gen 5 变体而非 Reality Elite；差评编辑称「实际性能达到骁龙 8 Elite Gen5 水平」 | 【官方】cnii/[新浪转IT之家](https://finance.sina.com.cn/tech/digi/2026-12-02/doc-inkatrpa6933492.shtml)；【用户纠错】[Kurosa 链](https://x.com/Kurosa4995/status/2128210177228956068) |
| 协处理器 | 自研 PICO Luna，负责 13 路传感器与透视数据流，目标 VST 端到端 <10ms；PICO 负责人李晓凯称 Luna 现阶段自用、暂无外供计划 | 【官方】cnii；【媒体】[每经](https://news.qq.com/rain/a/20261204A00UB800) |
| 内存/存储 | 16GB LPDDR5X；256GB / 512GB UFS 3.1 | 【官方】cnii、Road to VR |
| 显示 | 双 1.35 英寸定制 Micro-OLED；单眼 3840×3552（双眼约 2700 万像素）；3875 PPI；90Hz；峰值 9000nit；覆盖 >95% DCI-P3（DanFang 探针口径，见 bili 报告）/ IT之家稿称 95% P3；平均 PPD 40、中心 45（约上代 2 倍） | 【官方】cnii、[IT之家](https://finance.sina.com.cn/tech/digi/2026-12-02/doc-inkatrpa6933492.shtml)；【媒体】[爱范儿](https://www.ifanr.com/1697756) |
| 光学 | 自研两片式曲面贴合 Pancake，高折射率树脂，称较三片式减重 30%、光效与通透度更高 | 【官方】cnii |
| FOV | 105°（横）× 85°（纵）；B 站实测 FOV 约 105–106°×86–88°（见 bili 报告） | 【媒体】[Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)、IT之家 |
| 透视/对焦 | ETAF（Eye-Tracking Auto Focus）眼动对焦透视闭环；T-Lens 可变焦镜片单次对焦响应 1ms；dToF 深度；高分辨率彩色透视相机 | 【官方】cnii |
| 传感器 | 共 13 颗摄像头/传感器（IT之家稿称「共 13 颗」；MindStudio 转述官方数字为 13 sensors / 12 cameras + LiDAR，口径不一）：6 颗单色鱼眼+红外照明、RGB 透视相机、dToF、4 颗红外眼追相机（每眼 2），另有面捕相机（52 表情参数，SkarredGhost 整理） | 【官方】IT之家；【媒体】[SkarredGhost](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)、[MindStudio](https://www.mindstudio.ai/blog/pico-space-pro-vs-apple-vision-pro) |
| IPD | 电动连续调节 58–72mm | 【媒体】Road to VR、SkarredGhost |
| 电池/充电 | 7.76V / 7000mAh / 54.32Wh（在计算盒内）；USB-C 最高 100W，附 65W 头；约 40 分钟充 50%、65 分钟 80%、2 小时满；续航常规 2–2.5h、重载 1.5–2h | 【媒体】Road to VR、SkarredGhost（与 B 站小白测评 54.32Wh 一致） |
| 无线/接口 | Wi-Fi 6E/7、2×2 MIMO、2.4/5/6GHz 三频（视地区）；Miracast；PCVR 串流；选配「PICO 互联扩展坞」支持 DP / HDMI / USB-C 三路视频输入一键切换，DP-PCVR 最高 4K@90（上市日启动众测，详见 bili 报告） | 【官方】cnii；【媒体】Road to VR、bili 报告 |
| 系统/交互 | PICO OS 6 + 重写 PICO Spatial Engine；Cloud Crystal「云晶美学」；眼手交互默认（gaze+pinch），支持 Direct Touch、头手交互、可选 6DoF 手柄（宽频震动）、PICO Trackers；眼动数据向第三方开放（VRChat 已用） | 【官方】cnii；【媒体】[凤凰网/差评](https://tech.ifeng.com/c/8yXTZ516hiG) |

**价格与权益（多源交叉，含一处媒体笔误）**

- 消费版：16+256GB ¥15,999；16+512GB ¥17,499【官方稿只写 256 与「256/512GB」存储选项；512 价格由 [小白测评](https://m.weibo.cn/detail/5371709224126494)、[差评君](https://m.weibo.cn/detail/5371727552708954) 价格帖与 Road to VR 一致给出】。
- 首发：12 月 2–6 日共 5 天，每天全平台限量 1000 台；256GB 到手 ¥13,499（直降 ¥2,500），512GB 首销价 ¥14,999【用户/KOL 帖与官方开售帖一致】。
- 权益：付款享价值 ¥888 大礼包，含 PICO Space Pro 手柄及佩戴组件，加赠多款应用；官方帖提及「至高 12 期免……」（移动端正文截断，免息期数待完整核验）【官方，[开售帖](https://m.weibo.cn/detail/5371736176197950)】。@李大锤同学 在自己微博评论区发勘误：「当前首销赠品不包含蔡司镜片。目前官方首销政策为……赠送手柄、佩戴组件及 5 款应用，其中 2 款应用需晒单领取」【用户，[李大锤帖评论](https://m.weibo.cn/detail/5371722893101495)】。
- 注意：[@微博数码](https://m.weibo.cn/detail/5371719894433969) 发布帖把 512GB 正价写成 ¥17,999，与所有其他来源的 ¥17,499 冲突，应为媒体笔误，引用时以 ¥17,499 为准。
- 企业版：Road to VR 给出 256GB ¥25,000（约 $3,750）/ 512GB ¥26,000（约 $3,900）；SkarredGhost 称企业版价格来自微信群截图爆料、起价 ¥25,000（约 $3,700），接近 Vision Pro 美国起售价；每经报道 PICO 产品负责人马杰思确认「Space Pro 企业版与消费版同步发售，具身智能是企业版核心方向之一」，但未给价格【媒体/社区】。
- 渠道：京东预约/开售（[新浪转IT之家](https://finance.sina.com.cn/tech/digi/2026-12-02/doc-inkatrpa6933492.shtml)）；线下官方店少量预订名额：北京合生汇体验店、上海港汇恒隆体验店、南京德基体验店、成都 IFS 体验店、深圳华强电子世界专区【官方，[12-04 日报](https://m.weibo.cn/detail/5372200673608821)】。IT之家微博引消息称整机与光学模组由歌尔股份代工【媒体，[IT之家微博](https://m.weibo.cn/detail/5372181514816759)】；每经稿未提供应链名称。

**AI 与生态宣布（开发者最关心的部分）**

- **Seedance Space**：PICO 称全球首个沉浸视频生成模型，基于字节 Seedance 2.5 视频生成技术，可产出中心约 16K 等效的 180° 立体视频（左右眼各一路）；官方口径称同等时长沉浸影片制作成本降至传统流程约 1/15、周期缩至约 1/5；首发当天上线 >3000 分钟 AI 生成沉浸视频，此后每天新增约 60 分钟，后续开放 UGC【官方，cnii；媒体，[每经](https://news.qq.com/rain/a/20261204A00UB800)、[爱范儿](https://www.ifanr.com/1697756)】。MindStudio 提醒：Seedance Space 产出的是**被动 180° 立体视频**（可环顾、不能实时进入/改布局），并非交互式世界模型【媒体，[MindStudio](https://www.mindstudio.ai/blog/pico-space-pro-vs-apple-vision-pro)】。
- **PICO Story / PICO Story Studio**：C 端一句话生成可置身其中的故事；PC 端专业全流程制作；版权与火山方舟合作。发布会展示了《万妖图录传》《谁让这个文盲修仙的》《风水天师》等 AI 短剧 180° 改造，并邀请短剧创作者升级美术/镜头/剧本【官方 cnii；媒体，[凤凰网/差评](https://tech.ifeng.com/c/8yXTZ516hiG)、[每经](https://news.qq.com/rain/a/20261204A00UB800)】。
- **豆包空间原生助手**：深度合作，支持 300+ 个 PICO 系统快捷指令；开启持续感知后可结合眼前画面问答与操作；底层为 Seed Realtime 音视频全双工大模型；唤醒词「豆包豆包」【官方 cnii；媒体爱范儿】。
- **内容合作**：爱奇艺 XR 为 Space Pro 做专属空间版、移动云 XR；2D 视频实时一键转 3D（本地、无需上传）；支持杜比视界、IMAX Enhanced、4DGS 高斯泼溅；合作 IP 包括三体宇宙《三体·二向箔危机》360° 沉浸视频、《黑镜》空间版、《地球脉动 3》、游戏《Demeo》、《Project Hail Mary（挽救计划）》、《新世纪福音战士 EVA Cross Reflections》、字节 AI 互动游戏《不问凡尘》、首次登陆 XR 的《三国志战略版》【官方 cnii；媒体每经/SkarredGhost/爱范儿】。平台积累 900+ 款一体机游戏及应用【官方 cnii】。
- **开发者工具与分发**：PICO CLI 成熟版 + Vibe Coding，官方叙事为「说一句话，AI 帮你做事、建模、写应用」，可接入 Claude、Codex、Copilot、DeepSeek 等 Agent；3D 生成接入 Meshy、Hyper3D、Tripo AI、Hitem3D；Vibe Lab 作为「首个面向 vibecoded 应用的 XR 商店」单独分发（SkarredGhost 推测优质 Vibe Lab 应用可能进入官方 PICO Store，但明确说这是他的猜测、未见官方说法）；PICO 官方提供 `pico-cli-installation-guide.md`（卡兹克文中给出 tiktokcdn 安装指南链接）【媒体，[卡兹克](https://c.m.163.com/news/a/LD781D1G055627NS.html)、[SkarredGhost](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)】。开发者账号、上架与比赛路线已由同目录 [`pico-dev-account.md`](./pico-dev-account.md)、[`pico-official-dev.md`](./pico-official-dev.md)、[`pico-contests.md`](./pico-contests.md) 详查，本报告不重复。
- **战略背景（每经独家采访层）**：CINNO Research 数据，2025 年中国消费级 XR 总销量 64.5 万台（+13%），其中 AR 48.4 万台（+71%）首次超过 VR 的 16.1 万台（VR 创历史新低）；2023 年创始人周宏伟启动架构调整与缩编；2026 年 7 月周宏伟卸任 PICO 业务负责人、李晓凯接棒；PICO 已服务 1.3 万家企业客户，2026 年具身智能相关业务量同比增长约 10 倍、合作企业超 160 家；李晓凯提出空间计算设备的「5C 问题」（前三个是 Content，其次 Comfort、Cost），并透露内部预研眼镜形态但定位未定【媒体，[每经](https://news.qq.com/rain/a/20261204A00UB800)】。北京商报另有《PICO 不当弃子》一文（[头条镜像](http://m.toutiao.com/group/7714704812172821018/)，正文被反爬拦截，仅核验标题与来源）。

### 2.2 微博：中文舆论主场的结构与情绪（本次新增一手普查）

**样本与方法**：通过微博移动版访客体系 API（先取 visitor tid 换 SUB/SUBP 访客 Cookie）抓取 4 个 WebSearch 命中的重点微博全文与热评、@PICO-XR 官方账号时间线（11 月 30 日–12 月 4 日共 10 条）、5 组关键词移动搜索（每组返回 8 张卡片）、8 个高互动帖的 hotflow 热评（约 150 条，翻页在限流后中断，以首页热评为主）。互动数为 2026-12-04 03:20–03:40 快照。

**传播矩阵与互动量级**

| 账号（粉丝） | 帖子 | 时间 | 转/评/赞（快照） | 性质与关键内容 |
| :--- | :--- | :--- | ---: | :--- |
| @李大锤同学（数码 KOL） | [超详细体验视频微博](https://m.weibo.cn/detail/5371722893101495) | 12-02 17:00 | 15 / 62 / **1201** | 当日 KOL 微博最高赞；评论区有赠品勘误与「评论质量差、点开头像可见水军」质疑 |
| @在下小苏Su（生活方式博主） | [种草长文+视频](https://m.weibo.cn/detail/5371741545170527) | 12-02 18:14 | **130** / 82 / 1129 | 转评最高，文案为典型 campaign 口吻（「这段时间我一直在用」「你们想戴上…」）；热评模板化、疑似投放矩阵；但有真实用户「我靠，才知道 Pico 是字节的！字节赢麻了」 |
| @胜利文绉绉 | [拆解+体验视频](https://m.weibo.cn/detail/5371727813018586) | 12-02 17:19 | **201** / 22 / 803 | 转发最高；评论区轻量化共鸣最强（60 赞「等一个拆解」） |
| @影视飓风MediaStorm（头部媒体） | [上手视频微博](https://m.weibo.cn/detail/5371722888908193) | 12-02 17:00 | 39 / 64 / 390 | 评论区价格/吃灰/近视问题密集 |
| @小白测评（436.4 万粉） | [价格帖](https://m.weibo.cn/detail/5371709224126494) | 12-02 16:05 | 9 / 42 / 111 | 价格信息扩散主帖；评论区质疑最集中 |
| @小白测评 | [发布前投票「大家觉得多少钱会入手？」](https://m.weibo.cn/detail/5371690164947346) | 12-02 14:49 | 3 / 25 / 117 | 发布前价格预期调研；评论已有「家里一台 pico 吃灰」「除了看电影还有别的什么用吗」 |
| @差评君（254.5 万粉） | [自费下单+压力测试长文](https://m.weibo.cn/detail/5371727552708954) | 12-02 17:18 | 0 / 5 / 6 | 互动不高但可信度叙事强：「听说媒体机评测完会回收之后，就光速自费下单」；自建万元压力传感器装置 |
| @UGREEN绿联（品牌） | [×PICO 联名 NAS 观影帖](https://m.weibo.cn/detail/5371979575332358) | 12-03 10:00 | **619** / 442 / 433 | 互动量最大但评论区被易烊千玺粉丝「电影打卡」与抽奖平台占据，真实产品讨论稀薄——品牌联名流量与目标受众错位 |
| @PICO-XR（官方号，约 52 万粉，uid 5605498451，认证主体北京灵境跃动科技有限公司） | [×绿联联名帖](https://m.weibo.cn/detail/5371984797242183) | 12-03 10:20 | 140 / 77 / 58 | 官方号互动远低于头部 KOL |
| @微博数码（792.6 万粉） | [发布快讯](https://m.weibo.cn/detail/5371719894433969) | 12-02 16:48 | 1 / 0 / 1 | 大账号快讯互动极低，且 512 价格写错 |
| @IT之家（616.4 万粉） | [价格快讯](https://m.weibo.cn/detail/5371719059507631) | 12-02 16:44 | 0 / 1 / 1 | 同上，媒体官博在微博的发布期互动有限 |
| @IT之家 | [歌尔代工消息](https://m.weibo.cn/detail/5372181514816759) | 12-03 23:22 | 0 / 2 / 2 | 供应链信息 |
| @肉呆大魔王 | [发布会总结+1200 人调研预告](https://m.weibo.cn/detail/5372083261408900) | 12-03 16:52 | 0 / 1 / 3 | 称参加发布会、做了 1200 人头显用户调研、评测 12 月 10 日见 |
| @Isle海盗船 | [转大神评测室深度评测](https://m.weibo.cn/detail/5372060706013495) | 12-03 15:22 | 0 / 15 / 5 | 评论区技术问题质量高（外接 5090、DP、注视点渲染、延迟发货） |
| 用户 @_阿楠_ | [个人购买反应](https://m.weibo.cn/detail/5372193338036960) | 12-04 00:09 | 0/0/0 | 「心动，但还是有点小贵了……看了下京东已经售罄了」 |

**评论区情绪的六个主题（均为【用户】一手引文，括注帖源）**

1. **价格门槛与身份怀疑**：「真的有人买这个玩意嘛？」（@成都AG_梦泪，5 赞，[小白价格帖](https://m.weibo.cn/detail/5371709224126494)）；「是不是都卖给数码博主了」（@嘿凤梨zzz，3 赞）；「谁家普通人用这个」「人傻钱多会买」「价格这么贵」「傻子才会买这些玩意」；「SPT-STL：存储有这么贵吗？加 256GB 多 1500 元？」；影视飓风评论区「人民群众阿广_Magnus：15999 吗 那我还是先去买一下三折叠吧」（1 赞）、「守村人小小羊：挺好的，就是对自己钱包不好」、「自在极意门大弟子-：只用来玩 GTA6 又太奢侈，先搞个投影仪算了」（[影视帖](https://m.weibo.cn/detail/5371722888908193)）。
2. **场景与生态焦虑（最高频）**：「不不不腰疼：还是没看懂能覆盖什么使用场景」（[差评帖](https://m.weibo.cn/detail/5371727552708954)）；「皮皮胶我们走：强如苹果也没把生态做起来，实在想不到什么使用场景」；「用户7674737920：苹果都放弃了」；小白预热帖「1点点星火：除了看电影，还有别的什么用吗」「虎啸云天ZC：这种产品使用场景是什么啊」「Niu晟云：家里一台 pico 吃灰」「阿衡玩机实验室：还在做迭代吗，感觉凉了啊有点」「先看差评：头戴好像是夕阳产业了，没有掀起泼澜」（[投票帖](https://m.weibo.cn/detail/5371690164947346)）；影视帖「星星小喆：能弥补同款产品几天新鲜劲过了之后变吃灰神器的格局吗」。
3. **苹果对比是默认坐标系**：「AAA插车王哥：这个跟苹果那个比怎么样」「闲机聊：跟苹果的区别在哪里」（小白帖）；「YYFDuer：是我只有这样的感觉吗，和 Vision Pro 有点像」（投票帖）；「煮菩提：显示效果跟 vp 差不多的话就还行」（影视帖）；「广明殿谈反身：VP 那个把照片变成空间环境的功能这个也有吗？还有录空间视频」（[Isle 帖](https://m.weibo.cn/detail/5372060706013495)）；「凤仙Datolite9：对比也得拿同价位的来比，一万六啊」。
4. **真实购买前的技术/适配问题（产品需求富矿）**：近视/散光如何处理在影视帖出现至少 4 条（「近视可以看清吗 tim」「近视眼怎么处理的？双眼能调节焦距吗？」「散光能行吗」）；Isle 帖「菊篱Crucible8：可以外接 5090 吗？」「金铃儿结题：办公和 2K 显示对比怎么样？能有线直连吗？」「回龙观议陶养：最好奇注视点渲染的利好程度，这分辨率显卡压力太大。注视点渲染只针对无线串流和内置游戏？DP 行不行？」「红壳竹农夫1310：为何要延迟 7 天发货？？？」「博斯腾银匠：人走动时主机揣兜里，散热全散裤兜里了吧」；官方日报评论区「真丁塘理：操你的，首销一千台都发不出货，你们怎么准备的？」（[日报](https://m.weibo.cn/detail/5372200673608821)）。
5. **轻量化与 AI 创作是仅有的正向共鸣点**：胜利帖热评「清雅淡然885：等一个拆解，看看里面是怎么做到减重不缩水的」（60 赞）、「靠近暖暖：很多 VR 产品为了堆硬件，完全忽略佩戴感受」（33 赞）、「公羽侠：技术慢慢落地，以后 MR 走进普通人生活越来越近了」（30 赞）；李大锤帖「干煸朝天椒：这个 AI 生成 180 度视频挺有意思的，以后是不是普通人也能自己制作沉浸式内容了？」「书画人生99：AI 生成的 180 度 3D 视频可以自己上传素材制作吗？普通手机拍的照片也可以吗？」；影视帖「吃火锅越吃越有力气：这个赛道卷起来，苹果的并不好用，感觉《头号玩家》要实现了！」。
6. **商单信任与评论质量分化**：李大锤帖评论「Chuck杰杰：你买的评论质量太差了，只要多点开几个头像去看看主页内容和时间就知道了」；小白价格帖高赞「嘿凤梨zzz：是不是都卖给数码博主了」；在下小苏帖热评多为「视频效果真的是太好了」「太帅了」等模板句且评论账号行为可疑。这与 B 站头部商单视频评论区的「商单信任分化」（见 [`bili-space-pro.md`](./bili-space-pro.md) 第 10 条）完全同构：**受众对投放内容的鉴别力已很高，真实自费/硬核内容反而获得信任溢价**（差评君的自费下单叙事即为例证）。

**微博话题与联名**：相关话题标签包括 `#PICO发布新一代旗舰头显#`、`#PICOSpacePro头显发布#`、`#PICOSpacePro#`、`#ShapeYourSpace#`、`#差评说数码#`。话题页阅读量/讨论量接口在访客态未返回统计（cardlistInfo 为空），**话题阅读量未取得公开数字，列入待验证**。绿联联名是发布期最大规模品牌联动（NAS 私有云存 3D 片库场景），但评论区被代言人粉丝打卡主导，说明跨品牌联名的受众转化需要更精准的场景内容而非抽奖+明星话术。

### 2.3 X/Twitter：直接采集受限，但有一条可核验的硬核纠错链

- **可达性事实**：本环境对 X 的一手采集全部失败——`x.com/search` 与状态页经 WebFetch 返回 402/登录拦截；X 公开 Guest Token 激活成功（拿到 guest_token）但 `api.x.com` / `api.twitter.com` 的 `1.1/search/adaptive.json` 均返回 404（访客搜索接口在 2026 年已不可用）；`syndication.twitter.com` 时间线端点返回 429；Nitter 生态已整体死亡：[nitter.net 首页公告](https://nitter.net/)写明「2026 年 8 月 24 日 X Corp. 发出要求永久下架 Nitter 实例与仓库的停止侵权函，9 月 8 日再次发函；10 月 10 日更新称项目目前没有法律顾问、正在寻求资金与法律帮助」；实测 nitter.cz 403、nitter.pufe.org 500、nitter.kavin.rocks 502、其余实例连接失败。WebSearch 对 `x.com`/`twitter.com` 域名限定查询返回「No links found」，且共享搜索预算随后耗尽。
- **已核验的 X 讨论（经文章内嵌引用读取原文）**：@Kurosa4995 的两条推文是本次调研能读到的唯一完整 X 一手讨论链，内容为芯片型号纠错（引文见结论第 7 条），原帖日期 2026-12-02，URL 为 [status/2128210177228956068](https://x.com/Kurosa4995/status/2128210177228956068) 与 [status/2128221856935383373](https://x.com/Kurosa4995/status/2128221856935383373)；The Ghost Howls 文章在正文与更新注中完整引用并致谢（[文章](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)）。该链的意义：英文 XR 硬核圈在发布当天就在做规格交叉核查，且纠错方向（Gen 5 vs Reality Elite）被中文媒体独立印证——**规格准确性是跨语言社区的信任焦点，官方/媒体参数表中的芯片命名需要在开发者文档中给出唯一、可核验的型号表述**。
- **英文媒体评论区**：Road to VR 文章页显示 21 条 Disqus 评论（页面内嵌 `commentCount=21`，2026-12-04 复查与调研快照一致）但评论内容未随页面加载（Disqus 异步），本报告未取得评论正文；SkarredGhost 页面评论区同样未渲染。英文社交的大众讨论量级（转发/点赞/quote）未能量化，列入待验证。
- **阶段性判断**：发布仅 2 天、中国首发、海外 2027，X 上的可见讨论目前以硬核观察者（芯片、规格、爆料跟进者）和英文 XR 媒体账号为主，尚未出现类似中文微博/B 站的大众价格辩论；PICO 官方 X 账号 @PICOXR 的时间线因上述限制未抓取。

### 2.4 Hacker News：零提交、零讨论（重要渠道信号）

通过 HN 官方 Algolia API（`hn.algolia.com`，当日实时索引）多组检索：

- `query="PICO Space Pro"` 标题限定 `restrictSearchableAttributes=title`：**nbHits = 0**；
- 2026-11-01 以来标题含 `Pico` 的故事 66 条，逐条核对无一条属于字节 PICO/XR（包括 2026-11-18 305 分的「Nintendo takes Picofly firmware down from GitHub」、Pico.sh 更新、Raspberry Pi Pico 项目、Pico CSS 等）；
- 12 月以来标题含 `PICO XR`：0；`Pico Space`：0；`Space Pro`：6 条，全部是 SpaceX/ATProto/OpenAI-Grok 等无关内容。

**结论**：截至 2026-12-04 03:40 CST，HN 上没有 PICO Space Pro 的提交或讨论串。考虑到 Road to VR、SkarredGhost 等英文报道 12 月 2 日当天已发布，HN 的缺席说明：(a) 中国首发产品在北美开发者心智中仍属「2027 年才来」的远期消息；(b) 没有开发者把 PICO CLI/Vibe Lab/开源项目带上 HN。对本仓库而言这是明确的**先发窗口**：一个高质量的开源 PICO Space Pro 工具（CLI 增强、串流诊断、空间应用模板）在未来 1–2 周内发 Show HN / 提交英文报道，几乎没有同题竞争。

### 2.5 V2EX：无发布主题帖，程序员社区尚未接棒

- V2EX 站内 `/search?q=` 现 302 跳转至 `/go/search`（「搜索引擎技术研究」节点页），旧版全站搜索路由在本环境不可用；官方 `/api/topics/latest.json` 正常返回最新主题。
- 第三方全文搜索 sov2ex API（其 bundle 中可见 `sort` 仅允许 `sumup|created`）：
  - `q=PICO Space Pro&sort=created`：total 150（分词匹配），最新命中为 2026-11-30 的 TypeFree 输入法帖，**2026 年 12 月无任何 Space Pro 主题**；
  - `q=PICO&sort=created`：最新一条为 2026-12-02 03:01 的「晒出你右下角的托盘软件」（id 1261504，2 回复，与发布无关），其后为 11-28；PICO 相关最新实质帖仍是 2026-04-17 二手收售（id 1206494）与 2026-03-03 收 PICO 4/Ultra（id 1195572）；
  - 相关度排序前 50 条中无 2026-12 帖子；`index.xml` 最新 100 主题标题 grep `pico|space|mr|vision|xr|头显` 无命中。
- 背景信号：sov2ex 收录的 2026-01-23 帖「为啥没有 Vision Pro 的节点呢？」（id 1187770，19 回复）说明 V2EX 长期缺少 XR 专属节点与讨论氛围；2022 年「犹豫 Pico4 还是 Quest 2」（id 891598，16 回复）、2023 年「Pico 凉了？还能购买吗」（id 989625，1 回复，引用 36kr 裁员稿）是该站 PICO 讨论的历史高点——**V2EX 用户对 PICO 的记忆仍停留在 2023 年调整期，本次发布尚未刷新认知**。
- 方法学保留：sov2ex 索引对新帖可能有小时级延迟，且访客态 API 分页/排序行为已验证可用；建议 12 月 5–10 日复查 `sort=created` 与 V2EX `/go/` 相关节点。若届时仍无帖，本身就是「中文程序员社区 XR 话题真空」的证据，适合用一篇硬核技术帖（CLI/逆向/串流实测）破冰。

### 2.6 即刻：一手数据未取得（明确缺口）

- `web.okjike.com` 为 React SPA（473KB 主 bundle），bundle 中搜索接口常量为 `/1.0/search/integrate`，调用参数为 `{keywords: t, limit: 20, loadMoreKey}`（注意是复数 `keywords`），另有 `/1.0/related/keywordTip`、`/1.0/users/topics/search`；但 API 网关 `app.jike.ruguoapp.com`（DNS 解析 47.99.112.78，阿里云）在本环境 TLS 证书主机名不匹配，`-k` 绕过证书后所有 `/1.0/...` 路径均返回 openresty 404（`api.jike.ruguoapp.com` 同样 404，`app.jike.com`/`api.jike.com` 连接失败）；`m.okjike.com/search?keyword=...` 返回 Next.js 404 页（`page: "/_error", statusCode: 404`，buildId `1QSO8PPF_XDshD8IQgc5N`，资源域 `static.codefuture.top/jike-mobile`）。
- WebSearch 对「即刻 okjike PICO Space Pro」的查询只返回 36kr、cnii 等通用报道，无 okjike 域名结果；共享 WebSearch 预算随后耗尽，无法继续用搜索引擎发现即刻帖文。
- **因此本报告不编造即刻讨论**。间接线索：网易号「数字生命卡兹克」（AI/VR 圈高活跃博主，其「Vibe Worlding」叙事与即刻科技圈话语风格高度一致）的长文在网易号评论为 0 跟贴，说明其主阵地互动可能在即刻/微博/B 站；@肉呆大魔王 等 VR 圈博主也在微博活跃。即刻的补采方案见「待验证」（建议用 `ego-qa --worker launch-buzz` 无头实例或已登录 Ego Lite 访问 `web.okjike.com/search`，复用同一实例）。

### 2.7 Reddit 与其他英文社区：反爬拦截，仅能从二手引用侧写

- `www.reddit.com/search.json`、`api.reddit.com/r/PicoXR/search.json` 均返回 403 的 Reddit 新版反爬 HTML（约 190KB theme-beta 页）；`old.reddit.com` 搜索 JSON 302 到登录页（`reason=lor2`）；Redlib 实例探测：`redlib.perennialte.ch` 410、`reddit.rtrace.io` 502、`r.opnxng.com` 200 但正文是「Making sure you're not a bot!」验证页、`redlib.ducks.party` 200 但仅 1.7KB 空壳、`redlib.private.coffee` 418、`r.nf1.lol` 连接失败；PullPush 归档 API 返回 429 并明示「This website does not provide free scraping resources for agents」。这与同目录 [`avp-dev-pitfalls.md`](./avp-dev-pitfalls.md)、[`vr-game-inspo.md`](./vr-game-inspo.md) 记录的 Reddit 采集失败一致。
- 可从搜索结果确认英文社区内容供给已铺开：Road to VR 事实稿（20 条 Disqus 评论待读）、SkarredGhost 评论、MindStudio 对比、VRcompare 参数对比页（[链接](https://vr-compare.com/compare?h1=qmdzGfchi&h2=O7p7PMG2W)）、SiliconSnark 评论《PICO Launched a 264-Gram VR Headset. Your Face Has Been Demoted to a Backpack.》（[链接](https://www.siliconsnark.com/pico-launched-a-264-gram-vr-headset-your-face-has-been-demoted-to-a-backpack/)，分体主机背负的批评性标题）、法国 Réalité Virtuelle 的发布前爆料回顾（[链接](https://www.realite-virtuelle.com/fuite-pico-space-pro-bytedance/)）、KultureGeek 法文稿（[链接](https://kulturegeek.fr/news-365307/pico-space-pro-lancement-chine-rival-lapple-vision-pro-ecrans-4k-9000-nits-puce-snapdragon-3-nm)）、泰国 Maidev XR 给出约 68,800 泰铢的本地价格换算（[链接](https://www.maidevxr.com/vrmr/picoxr/7005/)）、VR.org 资料页（[链接](https://vr.org/pico-space-pro)）。
- 既有报告 [`vr-game-inspo.md`](./vr-game-inspo.md) 已通过 HN Algolia 与 GitHub 检索覆盖部分英文社区信号；Reddit 一手帖（r/PicoXR、r/VisionPro、r/VRGaming）仍需登录态浏览器补采。

### 2.8 媒体叙事与竞品对比框架：三种叙事、一个共识

**中文媒体的三种叙事**

1. **「Vision Pro 挑战者/豆包版 Vision Pro」框架**（爱范儿、新浪/IT之家、腾讯新闻官方稿、快科技「Vision Pro 杀手」）：以重量（264g vs Vision Pro 719g，每经口径；爱范儿比喻「戴一台 VP 相当于两台半 Space Pro」）、分辨率（3840×3552 vs 约 3660×3200）、PPD（40/45）、价格（¥15,999 vs VP 国行更高）为对比支点；爱范儿标题设问「能超越苹果吗」，正文结论克制：硬件与 AI 叙事有差异化，但未做实测、生态待验证，「硬件再好，没有内容也是枉然」。
2. **「逆周期押注 / 字节重做空间计算」框架**（每经、北京商报、36kr）：把发布放进 2025 年中国 VR 销量 16.1 万台历史新低、AR 首超 VR、PICO 2023 调整与 2026 年换帅的背景；强调李晓凯「5C」、企业版/具身智能（1.3 万企业客户、业务 +10 倍）、字节「自研芯片+豆包+Seedance」全链路；36kr《15999 的新 PICO，装得下字节的新「世界」吗？》经 @字母AI 微博摘录的关键判断是「价格涨到了上一代的三倍以上，也是 PICO 迄今最贵的消费级硬件」（[微博转帖](https://m.weibo.cn/detail/5372054234728956)；36kr 正文页有火山引擎安全验证，本环境未读全文，[原文 URL](https://36kr.com/p/4096144036059013)）；36kr 另有《字节放不下硬件》（[URL](https://36kr.com/p/4096260826109577)，仅核验标题）。
3. **「AI 让 VR 再次伟大 / Vibe Worlding」框架**（卡兹克、差评/凤凰网、极客湾 CyberDeck）：把发布解读为用生成式 AI 打破 VR「内容生产力跟不上消费力」的十年死循环；PICO CLI + Agent 让非专业开发者一夜做出空间 demo；卡兹克给出完整 Agent 开发链路（安装 CLI → 开发者模式 → USB/Wi-Fi 连计算盒 → Claude 调 Codex/Tripo MCP/5080 PC），并坦承第一版过山车粗糙、需优化。

**英文媒体的框架**：Road to VR 是最标准的事实稿（价格/规格/2027 海外/市场列表/竞品价格锚点）；SkarredGhost 是最鲜明的评论——「I really can't find a real flaw on paper」「what a Vision Pro Plus could have been」「probably the best you can have as a standalone mixed reality headset」，但四大保留：价格（西方若同价「hard sell」）、眼手交互哲学（「eyes are made to explore and not to interact」）、Doubao 英文竞争力（「DouBao in English can't compete with ChatGPT or Claude」）、UGC 内容质量风险（「a slop fest」）与企业客户价格跳升（Pico 4 Ultra 约 $1,200 → 企业版约 $3,700）；MindStudio 代表 SEO 对比内容的共识结论：纸面参数 Pico 胜、生态成熟度 Apple 胜，Seedance Space 是被动视频而非世界模型。

**竞品覆盖的明显偏斜**：任务要求关注与 Vision Pro / Galaxy XR / Quest 的对比。实测检索结果中，**Vision Pro 是绝对中心**（几乎每篇必比，且 2026 年时间线中 Vision Pro 已搭载 M5、MindStudio 称 Apple 自 2025 年 10 月后无重大更新）；**Samsung Galaxy XR 仅在 Road to VR 中作为价格锚点出现（美国起售 $1,800），中文长文（爱范儿/每经/差评/卡兹克）全部未提三星**；**Meta 侧主要对比对象是 Meta VR Glasses（37 PPD、Snapdragon Reality Elite）而非 Quest**，Quest 3 仅在差评压力测试与卡兹克个人设备史中出现。这说明发布期的真实竞品心智是「Apple Vision Pro（同形态高端 MR）+ Meta VR Glasses（轻量化新形态）」，Galaxy XR 与 Quest 不在中文舆论的对比清单上——对产品定位与营销话术是重要输入。

**开发者兴奋点 vs 批评点汇总**

- 兴奋点（按出现频次）：264g 分体轻量化与佩戴压力；Micro-OLED 清晰度/45 PPD/9000nit；眼动对焦透视 1ms；DP/HDMI/USB-C 三路坞与 DP 直连 PCVR；PICO CLI + 多 Agent 兼容的 vibe coding；Vibe Lab 新分发渠道；Seedance Space 空间视频与 PICO Story；豆包空间助手；900+ 内容存量与 IP 合作；Wi-Fi 7/光纤线/100Gbps 工程指标；歌尔代工等供应链信心；「10 分钟/半小时秒空」的市场信号。
- 批评/疑虑（按频次）：¥15,999/¥13,499 价格与「谁会买」；使用场景不清、生态/内容不足、吃灰史；软件适配与评论区水军/商单信任；发货延迟与限量履约；分体计算盒携带/散热（裤兜关机风险，见 bili 报告）；光纤线焊死不可换（bili 报告）；手柄仍用充电五号电池；眼手交互可靠性与近视/散光适配；FOV 相对纯游戏 VR 偏小；AI 生成内容质量/「slop」风险与 Token 门槛；海外与英文 AI 生态缺位；芯片命名/参数口径混乱；HN/V2EX/Reddit 等开发者社区零声量。

---

## 三、可落地的点子（按价值排序，写清做法与所需能力）

> 排序依据：舆论痛点强度 × 与本仓库现有资产的复用度 × 上架/比赛/变现路径的确定性。每个点子都标注了证据来源与所需能力。

### 点子 1：「30 秒出片」的 PICO CLI 一键空间 Demo 模板集 + 社交分享流水线（最高优先）

- **做法**：在 `pico-space-pro-kit` CLI 中新增 `spacepro demo <template>` 命令，内置 5 个发布会叙事同款模板：① Neon Coaster 式 AI 主题过山车（自然语言改赛道/主题）；② 极客湾 CyberDeck 式「眼动看向设备即弹菜单」MR 驾驶舱/家庭面板；③ 卡兹克式霍格沃茨/科幻场景漫游；④ 180° 空间视频播放器+2D 转 3D 演示壳；⑤ GazeDrop 式注视互传双人 demo。每个模板附带「录屏脚本 + 15 秒微博/B 站/X 文案 + 话题标签（#PICOSpacePro# #ShapeYourSpace#）」生成器，调用头显录屏或 `adb screenrecord` 自动切片。
- **证据**：发布会期间传播力最强的开发者叙事全部是「Agent+CLI 现场出活」（[差评/凤凰网 CLI+Codex demo](https://tech.ifeng.com/c/8yXTZ516hiG)、[卡兹克 overnight 过山车](https://c.m.163.com/news/a/LD781D1G055627NS.html)、[极客湾 CyberDeck](https://www.bilibili.com/video/BV1KJkvzvEfP)）；微博 KOL 高互动内容全是视频；评论区大量「普通人能自己做吗」的提问（[李大锤帖评论](https://m.weibo.cn/detail/5371722893101495)）。
- **所需能力**：现有 CLI/Go 工程与 `examples/` 模板体系；PICO Spatial SDK + Kotlin/Android 构建；ADB/录屏；文案模板；可选 LLM 接入（本地优先，呼应仓库 OFFLINE_AI 文档）。
- **价值**：直接服务「上架 Vibe Lab + 比赛 + 社交分发」三重目标；模板本身可作为仓库 README 的第一屏演示，也是 HN Show 的核心素材（HN 当前零同题竞争）。

### 点子 2：NetSight 升级为「Space Pro 网络/串流/DP 链路体检工具」（评论区刚需）

- **做法**：在 NetSight MR（`dev.netsight.mr`，现有局域网多协议雷达 `netdeck`）中增加：Wi-Fi 频段/信道/信号/协商速率检测（重点标注 6GHz/Wi-Fi 7 能力）、PICO Connect/Steam Link/Virtual Desktop 码率与延迟探针、DP/扩展坞链路状态与分辨率/刷新率读取、USB-C 网卡（AX88179 已验证千兆 <1ms）检测、NAT/公网可达性提示（针对 PICO 互联不支持公网穿透的痛点，见 bili 报告宁宁酱经验）；CLI 侧输出一份「串流配置建议单」（码率/HEVC/AV1/分辨率档位），并生成可分享的诊断卡片。
- **证据**：微博 Isle 帖评论「可以外接 5090 吗」「DP 行不行」「注视点渲染只针对无线串流吗」（[链接](https://m.weibo.cn/detail/5372060706013495)）；B 站报告中串流码率/6GHz/DP 口径混乱是最高频实操主题；老邓/DanFang/Lousik 等硬核 UP 的内容评论区是教程需求富矿。
- **所需能力**：Android 网络 API + 头显系统权限；`dumpsys`/OpenXR 探针；现有 NetSight 雷达与 CLI；对 PICO Connect 配置项的逆向/文档化。
- **价值**：工具型应用天然适合 PICO Store/Vibe Lab 免费获客 + 开源仓库 star + 技术帖在 V2EX/HN/Reddit 破冰；诊断卡片自带传播性。

### 点子 3：GazeDrop 增加「多模态降级 + 屈光适配 + 校准引导」，把眼动交互做成可信任的招牌

- **做法**：为 GazeDrop（X25519 注视互传）与全部 5 款默认 gaze+pinch 应用统一加入：首次启动 30 秒眼动校准与近视/散光/镜片佩戴引导（支持用户输入度数或提示佩戴蔡司/磁吸镜片——注意官方首销赠品不含蔡司镜片，[李大锤勘误](https://m.weibo.cn/detail/5371722893101495)）；凝视热区失败时自动降级为手势/Direct Touch/手柄；注视不产生 hover 噪音（仓库已有 `>=60dp` 热区规范）；提供「眼动可靠性仪表盘」（追踪置信度、丢帧率）。营销上做一条「戴眼镜/散光也能用」的实测短视频，直接回应微博最高频适配问题。
- **证据**：影视飓风微博评论区近视/散光提问至少 4 条；SkarredGhost 明确批评纯眼动交互「eyes are made to explore and not to interact」（[文章](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)）；B 站报告记录手追/面捕角度与个体差异吐槽。
- **所需能力**：PICO 眼动 SDK/权限；UI/UX 评审与真机测试；现有 GazeDrop 胶囊协议；短视频制作。
- **价值**：把行业级交互质疑转化为差异化卖点；无障碍/适配也是比赛评审加分项（参见 [`pico-contests.md`](./pico-contests.md)）。

### 点子 4：「手机照片/视频 → 空间场景」轻量创作小工具，蹭 Seedance Space 好奇流量

- **做法**：做一个 Vibe Lab 小应用：用户用手机拍的照片/普通 2D 视频（或选本地素材），在头显内一键做 2D→3D 深度转换/空间相框/简易 180° 场景化（端侧深度估计 + 可选云端 Seedance/Tripo 接口 BYOK），生成可分享的空间短片；与 Neon Coaster/PICO Story 模板互通。明确标注「非 Seedance Space 官方模型」，避免商标与能力夸大。
- **证据**：李大锤帖热评「AI 生成的 180 度视频可以自己上传素材制作吗？普通手机拍的照片也可以吗？」（[链接](https://m.weibo.cn/detail/5371722893101495)）；官方 2D→3D 仅限 PICO TV/自带播放器（bili 报告老白养眼口径），第三方创作入口有空档；卡兹克指出 AI 内容生产力是行业拐点。
- **所需能力**：端侧深度/视差模型或调用 Depth Anything 3 类 API（字节已有该模型公开叙事）；Android 媒体管线；空间 UI；可选后端。
- **价值**：切中发布期最大的内容好奇点；Vibe Lab 免费分发 + 爱发电/付费模板变现（参考 [`monetization.md`](./monetization.md)）；可参加 AI/创作类赛事。

### 点子 5：HoloVoice 定位「隐私优先的空间字幕/翻译 Agent」，借势豆包但不正面竞争

- **做法**：HoloVoice XR（已规划 100% 离线模型推送、3D 说话人锚定双语字幕）增加：会议/OpenLark 场景的实时字幕与摘要、面对面翻译的空间声源锚定、自定义模型端点（BYOK，可接本地 Qwen/Whisper 与用户自有 API）；做「豆包做通用助手，HoloVoice 做离线/隐私/可审计字幕」的差异化话术，面向企业客户与多语家庭。
- **证据**：每经报道 PICO 企业客户 1.3 万、具身/办公是 B 端主线；仓库已有 OFFLINE_AI 与 OpenLark 客户端矩阵；微博评论对办公多屏/会议有需求（bili 报告宁宁酱/皮卡丘办公长测）。
- **所需能力**：现有离线模型推送脚本；音频空间化；OpenLark 只读/写入边界（严格脱敏、测试账号）；企业版适配（¥25k 档客户）。
- **价值**：B 端付费/比赛/企业合作三条路；离线隐私是公开报告与开源社区都买账的叙事。

### 点子 6：Persona/Buffin/OpenLark 组成「空间办公三件套」，打「飞书/WPS 之外的原生空间协作」

- **做法**：把 Persona Spatial（多机 Agent 驾驶舱、3D 语音球、远程桌面拆窗）、Buffin（办公客户端通知层/会话摘要/多屏健康增强）、OpenLark 客户端整合为一个「Space Office」首发包：空间多窗（聊天/文档/审批/日历）+ 眼动切窗 + 语音摘要 + 佩戴健康提醒（20-20-20、距离/时长）+ 与 pico-kit CLI 的设备状态联动。全部演示用独立测试账号与脱敏数据。
- **证据**：官方稿明确兼容 WPS、飞书与 PICO Smartype；每经强调企业版同步发售与 1.3 万企业客户；微博「办公和 2K 显示对比怎么样」等问题；但官方办公生态仍是安卓应用兼容 + PICO 互联投屏，原生空间协作应用稀缺。
- **所需能力**：现有三个客户端仓库与配对脚本；Spatial UI（WindowContainer/Cloud Crystal 组件）；OpenLark 本地服务（只读优先）；UI/UX 多轮评审。
- **价值**：企业版渠道、办公类赛事、商店付费/订阅；与用户既定的 OpenLark 工作流协同。

### 点子 7：Neon Coaster 做成「可 remix 的空间过山车平台」并冲击 Vibe Lab/比赛

- **做法**：Neon Coaster XR（90fps、零主机端口、16KB ELF 预检）从单一游戏升级为「模板 + 编辑器」：内置 3 条 CC0 素材赛道（霓虹/太空/中式古建——卡兹克霍格沃茨案例证明题材传播力），支持自然语言改配色/障碍/速度、分享赛道码；强制舒适度选项（平稳模式、 teleport、速度缩放、晕动预警）；提交 Vibe Lab 与 [`pico-contests.md`](./pico-contests.md) 中匹配的赛事。
- **证据**：卡兹克的过山车 demo 是发布期最具传播力的 vibe coding 案例之一；微博「戴久了头晕」（影视帖）提示舒适度是刚需；Vibe Lab 已有大量免费 MR 小游戏但质量参差（bili 报告）。
- **所需能力**：现有 Unity/原生渲染工程；CC0 素材库（W10 资产库）；赛道序列化与分享；晕动症设计规范。
- **价值**：游戏是商店与比赛最直接的变现品类；可复制「模板+UGC」飞轮。

### 点子 8：建立「发布舆情雷达 + 多平台分发 SOP」作为仓库配套能力

- **做法**：把本次调研的采集方法沉淀为 `tools/launch-buzz-radar`（微博访客 API、HN Algolia、sov2ex、B 站公开接口的只读脚本与关键词表），并制定分发 SOP：中文技术深度帖发 V2EX（当前空白）、Show HN 发英文开源、Reddit r/PicoXR 用登录态补采、即刻用 Ego Lite、B 站找中腰部硬核 UP（老邓/DanFang/Lousik/世界空灵等）做真机联测而非头部商单；X 上主动与 @Kurosa4995 这类规格观察者互动并提供准确参数。
- **证据**：本报告实测五平台热度极度不均（微博/B 站高热、HN/V2EX 零讨论、X/Reddit/即刻采集受限）；商单信任分化使真实技术内容有溢价。
- **所需能力**：只读脚本（不写入任何平台）；ego-browser/ego-qa 登录态实例；内容制作能力。
- **价值**：这是「把做好的东西上架并赚钱/参赛」的基础设施，且与 W2 调研泳道互补。

---

## 四、对现有项目的启示

- **pico-space-pro-kit CLI（`./bin/spacepro`）**：本次舆情证明「CLI + Agent 现场出活」是发布期最强开发者叙事，且极客湾 CyberDeck、卡兹克、差评编辑三个独立案例都用 PICO CLI 作为主角。建议把 CLI 的第一屏体验从「设备管理命令」扩展为「`spacepro demo` 模板 + `spacepro vibe`（引导 Agent 安装/配对/构建/真机调试）+ `spacepro share`（录屏与文案）」的闭环；同时新增设备/固件版本与 DP 功能口径检测（发布期 DP-PCVR 存在「上市众测/明年初通过 DP 盒子/已完善」三种口径，见 bili 报告），在 CLI 输出兼容矩阵，避免开发者踩固件碎片化。CLI 本身应尽快准备英文 README 与 Show HN 素材——HN 同题讨论为零是时间窗口。
- **GazeDrop XR**：眼动交互的公众质疑（SkarredGhost「眼睛用于探索而非交互」、微博近视/散光高频提问、水军评论中对交互 demo 的怀疑）要求产品把「校准、降级、可靠性、屈光适配」做成一等公民；GazeDrop 的「四符文注视互传」概念适合拍 15 秒「戴散光镜片也能传文件」实测视频，投 B 站中腰部硬核 UP 与微博科技博主评论区。
- **HoloVoice XR**：豆包占据「通用空间助手」心智且官方深度绑定，HoloVoice 应避开正面，主打离线、隐私、可审计、BYOK 模型与 3D 说话人锚定字幕，切会议/多语/企业场景；这与仓库离线 AI 工作流和企业版 1.3 万客户的 B 端主线一致。
- **NetSight MR**：舆情中最具体、最可工程化的未满足需求就是网络/串流/DP 诊断（码率口径混乱、Wi-Fi 7/6GHz 实测空白、公网穿透缺失、DP 接线复杂、发货与链路问题）。NetSight 的 `netdeck` 雷达应扩展为「Space Pro 链路体检」，CLI 与头显 App 双端输出建议单与分享卡片；这是最容易在 V2EX/HN/Reddit 获得技术社区认可的工具型项目。
- **Neon Coaster XR**：过山车被三个独立 vibe coding 案例选为首发题材，验证题材选择正确；下一步应从单游戏走向可 remix 模板平台，补齐晕动舒适度选项与 UGC 赛道分享，优先提交 Vibe Lab 与匹配赛事（见 [`pico-contests.md`](./pico-contests.md)）。
- **Persona Spatial / Buffin / OpenLark 客户端**：官方办公生态停留在「安卓 App 兼容 + PICO 互联三屏」，原生空间协作（多窗、眼动切窗、语音摘要、通知层、健康提醒）仍是空位；三者可打包为 Space Office 首发包打企业版与办公赛事。严格遵守公开报告脱敏红线：OpenLark 演示只用独立测试账号与虚构数据，不写入任何公司内部内容（本报告本身亦不含任何此类信息）。
- **空间小游戏矩阵**：Vibe Lab 已被 B 站普查证实为免费 MR 小游戏/小程序的集中入口（牵线木偶、城堡炮台、蠕虫坦克联机等），且发布期「普通人能否自制 180° 内容」的提问说明创作工具类小游戏有需求；建议以「高完成度 + 舒适设置 + 可分享」差异化于 Vibe Lab 现有粗糙 UGC，并把每个游戏的开发过程做成「Agent 开发日志」内容反哺分发。
- **分发与 Review 流程**：本次多平台普查与同泳道 B 站/商店/账号报告共同指向一个结论——产品评审不能只在仓库内做 UI/UX，必须建立「评论区需求→issue→版本」的回流（微博/B 站评论区已给出大量具体 issue：近视适配、DP 状态、发货、散热、线材、字幕、串流）。建议每个应用发布前完成多视角 Review（新用户首次上手、近视/散光、晕动、无障碍、性能、固件兼容），并把公开舆情雷达作为持续输入。

---

## 五、待验证（按优先级）

1. **X 一手讨论补采**：用 `ego-qa --worker launch-buzz` 无头实例或已登录 Ego Lite 访问 `x.com/search?q=PICO%20Space%20Pro` 与 @PICOXR 时间线，量化 @Kurosa4995 链的转赞评、发现更多开发者帖（关键词 PICO CLI、Vibe Lab、Space Pro review）；Nitter 已不可用，不要再依赖公共实例。
2. **即刻帖文补采**：用 Ego Lite 打开 `web.okjike.com/search?keyword=PICO Space Pro`（登录态或无头），或在浏览器开发者工具中确认 `/1.0/search/integrate` 的真实 API 网关与鉴权头；重点查「数字生命卡兹克」「VR 圈」「AI 硬件」相关即刻动态与话题。
3. **Reddit 一手帖补采**：用登录态浏览器访问 r/PicoXR、r/VisionPro、r/VRGaming 搜索 `Space Pro`（本环境 JSON/Redlib/PullPush 全被风控）；记录帖数、赞评、高赞观点与开发者反应。
4. **销量口径核验**：「10 秒售罄」（科技美学/屏幕美学派）vs 官方「10 分钟/半小时」日报的场次对应关系；京东/天猫具体预约量、首销 GMV、12 月 5–6 日批次是否售罄、发货延迟投诉规模；关注 @PICO-XR 后续日报与京东商品评价。
5. **微博话题数据**：`#PICO发布新一代旗舰头显#` 等话题的阅读量/讨论量/主持人页（访客 API 未返回统计）；@在下小苏Su 等 campaign 帖的投放性质与真实互动比例（可抽样评论账号主页）。
6. **V2EX 复查**：12 月 5–10 日用 sov2ex `sort=created` 与 V2EX 节点页复查是否出现 Space Pro 主题；若出现，抓取全文与回复并入本报告。
7. **英文评论区**：Road to VR 的 20 条 Disqus 评论、SkarredGhost 评论区、YouTube 官方/媒体视频评论（可用 `uvx yt-dlp --write-auto-subs` 思路采字幕与评论接口）；HN 若出现提交，立即抓取讨论串。
8. **企业版价格与渠道**：¥25,000/¥26,000 仅 Road to VR/SkarredGhost（微信群爆料）单源，需以 PICO 企业官网/销售报价或官方新闻稿核验；FCC 备案状态与美国发售计划（MindStudio 单源）需查 FCC ID 数据库。
9. **芯片型号最终口径**：@Kurosa4995 的 Gen 5 推断 vs 官方「骁龙至尊空间计算处理器」营销名 vs 差评编辑「8 Elite Gen5 水平」；以高通官方产品页、PICO 开发者文档设备页（[PICO devices](https://developer.picoxr.com/document/discover/xr-devices/)）与实机 `getprop`/探针为准（仓库已有 SM8850P 基准文档，可交叉）。
10. **36kr/北京商报全文**：36kr 两篇与北京商报稿在本环境被 WAF/JS 挑战拦截，需用 Ego Lite 或已登录浏览器读取，补充「字节放不下硬件」「PICO 不当弃子」的战略细节与可能引用的社交数据。
11. **微博评论翻页**：本次 hotflow 仅取首页（约 20 条/帖），高互动帖（在下小苏 82 评、绿联 442 评、李大锤 62 评）的完整评论树与回复未全量采集；如需做情绪量化，应带访客 Cookie 按 `max_id` 翻页并做去重与水军识别。

---

## 六、来源表

| 标题 | URL | 日期 | 要点 |
| :--- | :--- | :--- | :--- |
| PICO 发布全新MR旗舰产品PICO Space Pro 构建全新空间智能体验（人民邮电报/中国信息产业网，官方新闻稿） | https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html | 2026-12-03（事件 12-02） | 发布会全量官方口径：双芯/264g/光纤线/显示/ETAF/Seedance Space/豆包 300+指令/生态/价格与首发/海外 2027 |
| @PICO-XR 开售帖（全平台开售、权益、12 期免息） | https://m.weibo.cn/detail/5371736176197950 | 2026-12-02 17:52 | 17:00 开售；15999 起；13499 起直降 2500；每日 1000 台；¥888 礼包 |
| @PICO-XR 首销日报（12-03 批次半小时售罄） | https://m.weibo.cn/detail/5371850846898522 | 2026-12-03 01:28 | 每日 0 点批次、次日同步规则 |
| @PICO-XR 首销日报（12-04 批次 10 分钟售罄+线下店） | https://m.weibo.cn/detail/5372200673608821 | 2026-12-04 00:38 | 10 分钟售罄；北京合生汇/上海港汇恒隆/南京德基/成都 IFS/深圳华强电子世界 |
| @PICO-XR 发布会直播预告（14:30） | https://m.weibo.cn/detail/5371632325756414 | 2026-12-02 11:00 | 发布会时间与直播入口 |
| @PICO-XR 产品主帖（Shape Your Space） | https://m.weibo.cn/detail/5371726475035842 | 2026-12-02 17:14 | 官方卖点串讲、Cloud Crystal、豆包 |
| @PICO-XR × UGREEN 绿联联名帖 | https://m.weibo.cn/detail/5371984797242183 | 2026-12-03 10:20 | 品牌联名与 NAS 观影场景 |
| @小白测评 价格帖（111 赞/42 评） | https://m.weibo.cn/detail/5371709224126494 | 2026-12-02 16:05 | 两档价格与首销价；评论区价格/场景质疑样本 |
| @小白测评 发布前价格投票帖 | https://m.weibo.cn/detail/5371690164947346 | 2026-12-02 14:49 | 「多少钱会入手」；吃灰/场景评论 |
| @差评君 自费下单+面部压力测试 | https://m.weibo.cn/detail/5371727552708954 | 2026-12-02 17:18 | 媒体机回收后自费；万元压力装置；Gen5 芯片口径；DP-in/vibecoding |
| @微博数码 发布快讯（含 512 价格笔误 17999） | https://m.weibo.cn/detail/5371719894433969 | 2026-12-02 16:48 | 大媒体官博低互动；价格错误样本 |
| @IT之家 价格快讯（616 万粉） | https://m.weibo.cn/detail/5371719059507631 | 2026-12-02 16:44 | 京东预约、264g、8K Micro-OLED |
| @IT之家 歌尔代工消息 | https://m.weibo.cn/detail/5372181514816759 | 2026-12-03 23:22 | 歌尔股份代工整机组装及光学模组（消息称） |
| @影视飓风MediaStorm 上手视频微博 | https://m.weibo.cn/detail/5371722888908193 | 2026-12-02 17:00 | 390 赞/64 评；价格、近视、吃灰评论 |
| @李大锤同学 超详细体验微博+赠品勘误 | https://m.weibo.cn/detail/5371722893101495 | 2026-12-02 17:00 | 1201 赞；不含蔡司镜片；5 款应用 2 款晒单；水军质疑 |
| @胜利文绉绉 拆解体验微博 | https://m.weibo.cn/detail/5371727813018586 | 2026-12-02 17:19 | 201 转；轻量化共鸣评论 |
| @在下小苏Su 种草帖（130 转/1129 赞） | https://m.weibo.cn/detail/5371741545170527 | 2026-12-02 18:14 | campaign 矩阵样本；模板化评论；「才知道 Pico 是字节的」 |
| @UGREEN绿联 联名帖（619 转/442 评） | https://m.weibo.cn/detail/5371979575332358 | 2026-12-03 10:00 | 联名流量被粉丝打卡主导 |
| @Isle海盗船 转大神评测+技术评论 | https://m.weibo.cn/detail/5372060706013495 | 2026-12-03 15:22 | 外接 5090/DP/注视点渲染/延迟发货问题 |
| @肉呆大魔王 发布会总结（1200 人调研） | https://m.weibo.cn/detail/5372083261408900 | 2026-12-03 16:52 | 12 月 10 日评测；1200 人头显用户调研 |
| 用户 @_阿楠_ 购买反应 | https://m.weibo.cn/detail/5372193338036960 | 2026-12-04 00:09 | 「心动但小贵，京东已售罄」 |
| @屏幕美学派「10 秒售罄」 | https://m.weibo.cn/detail/5372166963200150 | 2026-12-03 22:24 | 「10 秒售罄」口径来源之一 |
| @字母AI 转 36kr《15999 的新PICO…》摘录 | https://m.weibo.cn/detail/5372054234728956 | 2026-12-03 14:56 | 「价格涨到上一代三倍以上、PICO 迄今最贵消费级硬件」 |
| 新浪科技转 IT之家《15999 元：PICO Space Pro 头显发布…》 | https://finance.sina.com.cn/tech/digi/2026-12-02/doc-inkatrpa6933492.shtml （原文 https://www.ithome.com/1/035/779.htm） | 2026-12-02 16:40 | 完整参数：9000nit/3875PPI/95%P3/13 颗摄像头/CPU+20%/3000 分钟内容 |
| Road to VR — Pico's Vision Pro Competitor Launches Outside China Next Year | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ | 2026-12-02（Scott Hayden） | 英文事实稿：中美价格、企业版价格、2027 海外与市场列表、完整规格、VP $3700/Galaxy XR $1800 锚点、21 条 Disqus |
| The Ghost Howls — Pico unveils the Space Pro: a great headset for a $2000+ price | https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/ | 2026-12-02 | 评论+规格整理；Kurosa 纠错推文完整引用；四大保留批评；Vibe Lab/Agent 生态 |
| X @Kurosa4995 芯片纠错帖 1 | https://x.com/Kurosa4995/status/2128210177228956068 | 2026-12-02 | 认为实为 Snapdragon 8 Elite Gen 5 而非 Reality Elite |
| X @Kurosa4995 芯片纠错帖 2 | https://x.com/Kurosa4995/status/2128221856935383373 | 2026-12-02 | 高通命名体系科普（Gen4/Gen5、Oryon） |
| 爱范儿《「豆包版 Vision Pro」发布，能超越苹果吗？》（马扶摇） | https://www.ifanr.com/1697756 | 2026-12-03 09:00 | 中文最完整发布会解读之一；成本 1/15、周期 1/5；Cloud Crystal；克制结论 |
| 每日经济新闻（李宇彤）《对标Vision Pro、压上自研芯片，PICO Space Pro逆周期登场…》（腾讯新闻） | https://news.qq.com/rain/a/20261204A00UB800 | 2026-12-04 00:33 | CINNO 2025 销量数据；周宏伟/李晓凯交接；5C；1.3 万企业客户；具身 +10 倍；内容/游戏名单；高管引语 |
| 凤凰网科技转差评《真正把头戴设备玩明白的，可能是字节旗下的PICO…》（施昂） | https://tech.ifeng.com/c/8yXTZ516hiG | 2026-12-03 | 发布会体验；面部压力实验；PICO CLI+Codex 现场 demo「战力显示 Pro Max」；13 摄像头 vs 7；短剧名单 |
| 网易号 数字生命卡兹克《AI让VR再次伟大。》 | https://c.m.163.com/news/a/LD781D1G055627NS.html | 2026-12-03 08:07 | 11 年 VR 用户长测；Vibe Worlding；CLI 安装链路；Claude  overnight 过山车案例；内容生产力经济学 |
| MindStudio — Pico Space Pro vs Apple Vision Pro | https://www.mindstudio.ai/blog/pico-space-pro-vs-apple-vision-pro | 2026-12-03 | 纸面参数 Pico 胜/生态 Apple 胜；Seedance 是被动视频；FCC 备案；引 36kr Seedance 预算 |
| 36kr《15999的新PICO，装得下字节的新"世界"吗？》 | https://36kr.com/p/4096144036059013 | 2026-12-02/03 | 战略深度稿（正文被 WAF 拦截，经微博摘录与多源交叉） |
| 36kr《字节放不下硬件》 | https://36kr.com/p/4096260826109577 | 2026-12 | 标题核验，正文未读 |
| 北京商报《PICO不当弃子》（头条镜像） | http://m.toutiao.com/group/7714704812172821018/ | 2026-12 | 标题/来源核验，正文反爬未读 |
| 腾讯新闻《PICO 发布旗舰 MR 头显 Space Pro》（官方稿） | http://news.qq.com/rain/a/20261203A07AE900 | 2026-12-03 | 官方通稿分发 |
| 中关村在线《PICO发布旗舰VR头显Space Pro…》 | https://ai.zol.com.cn/1279/12792636.html | 2026-12-02 | 媒体稿 |
| KultureGeek（法文）发布稿 | https://kulturegeek.fr/news-365307/pico-space-pro-lancement-chine-rival-lapple-vision-pro-ecrans-4k-9000-nits-puce-snapdragon-3-nm | 2026-12-02 | 欧洲媒体跟进 |
| Maidev XR（泰文）价格换算 | https://www.maidevxr.com/vrmr/picoxr/7005/ | 2026-12 | 约 68,800 泰铢本地价格 |
| SiliconSnark 评论 | https://www.siliconsnark.com/pico-launched-a-264-gram-vr-headset-your-face-has-been-demoted-to-a-backpack/ | 2026-12 | 分体主机背负的批评性叙事 |
| VRcompare 参数对比 | https://vr-compare.com/compare?h1=qmdzGfchi&h2=O7p7PMG2W | 2026-12 | Vision Pro M5 vs Space Pro 参数页 |
| Nitter 项目关停公告 | https://nitter.net/ | 2026-10-10 更新 | X Corp 律师函与实例/项目停摆，解释 X 一手采集失败 |
| HN Algolia 检索 API（PICO Space Pro 标题 0 命中） | https://hn.algolia.com/api/v1/search?query=PICO%20Space%20Pro&restrictSearchableAttributes=title | 检索于 2026-12-04 | HN 零讨论的 API 证据 |
| sov2ex 搜索 API（V2EX 全文搜索，时间序） | https://www.sov2ex.com/api/search?q=PICO%20Space%20Pro&sort=created | 检索于 2026-12-04 | V2EX 无发布主题帖的 API 证据 |
| PICO Developer — FAQ for Project Swan and PICO OS 6 | https://developer.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/ | 2026-12 | 代号 swan / OS 6 官方开发者 FAQ（检索命中，细节见 pico-official-dev.md） |
| 同仓库姊妹报告：B 站视频生态普查 | ./bili-space-pro.md | 2026-12-04 | B 站 260+ 视频、测评数据、串流/DP/吐槽一手细节 |
| 同仓库姊妹报告：极客湾/CyberDeck 深读 | ./geekerwan.md | 2026-12-04 | CyberDeck 与中文开发者二次传播 |

> 采集到的原始 JSON/HTML 快照存于本机 `/tmp/claude-takeover/launch-buzz/`（Weibo API JSON、HN/sov2ex 响应、文章 HTML、平台探测结果），不在公开仓库内；本报告是唯一写入仓库的文件。
