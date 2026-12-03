# B 站 PICO Space Pro 视频生态普查：测评格局、无线串流/码率实践、官方拓展坞与 PC 互联、技巧与吐槽

> **调研主题**：B 站（bilibili.com）上与 PICO Space Pro（机型 B3110 / 代号 swan / SM8850P / PICO OS 6）相关的视频——测评、无线串流（Wi-Fi 7 / 6GHz、600Mbps 码率实践）、官方拓展坞 DP/HDMI/USB-C 用法、PC 互联、技巧与吐槽；记录 UP 主、播放量与关键结论。
> **数据快照**：2026-12-04（北京时间）。播放/点赞/评论/弹幕均为当日通过 B 站公开视频接口（`/x/web-interface/view`）与搜索页 SSR 数据抓取的快照；新品发布仅两天，数字增长很快，读者看到时会更高。
> **证据分级**：【官方】= PICO 官方稿/官方账号/商城与开发者文档口径；【媒体】= 科技媒体或有商单性质的头部测评；【UP】= 创作者个人实测/口播/字幕（AI 字幕存在同音错字，关键数字已尽量与视频参数页、官方稿和多个来源交叉）；【评论】= 视频热评/观众经验。本报告只使用公开来源，不包含任何非公开材料。
> **方法与覆盖**：围绕「PICO Space Pro」「串流」「无线串流」「拓展坞」「DP 直连」「HDMI」「教程」「技巧」「吐槽」「缺点」「电脑串流」「WiFi7」「Virtual Desktop」「路由器」「无线（按播放排序）」「PICO 互联 Dock」等 20 组关键词抓取 B 站搜索页，合并去重得到 260+ 候选视频；对 220+ 个 BV 号拉取权威统计；对 60 余个重点视频下载/阅读了 AI 中文字幕或人工字幕，并抓取 42 个重点视频的热评。
>
> **第二轮补充（2026-12-04 05:15 CST）**：本文件「七、第二轮补充普查」为同一主题的增量 sweep——距首版快照约 2.5 小时后用 43 组关键词（搜索 SSR 按发布时间排序 + WBI 搜索接口）重新普查，合并候选池 654 个 BV（579 个未在首版 82 个被引 BV 中），对 579 个新候选全部拉取公开统计，精读 5 支首版遗漏视频的字幕（全文或关键段）并抓取 34 支新视频热评。新增百里浪（5.7 万播放）、Dannie_e（4.9 万）、钱韦德（4.0 万）、LoadingVR、一大碗云吞、路遇兔买家差评等关键信源；复核官方产品页规格；核销 PicoStreamingSet 链接失效；记录浏览器 2D→3D、边充边用功率、DP 转 C 线等新矛盾。首版第一至六节与来源表保留原快照口径，增量事实统一在第七节。

---

## 一、结论速览（10 条）

1. **发布两天，B 站已形成三层内容生态**：头部综合测评（影视飓风 62.5 万播放、极客湾 39.9 万、胜利文绉绉 30.0 万、硬件茶谈 27.7 万）、中腰部硬核实测（VR胖大海 17.0 万、李大锤 16.1 万、小白测评 9.7 万、笔吧评测室 8.8 万、科技美学 7.6 万、潮玩VR 7.7 万、大神评测室 6.2 万）、以及大量 UGC 开箱/教程/垂直玩法。截至 12-04 尚无百万播放视频，但头部增速极快（影视飓风两天 62 万+、点赞 4.1 万）。
2. **价格是舆论第一焦点，也是最大转化门槛**。官方定价 16+256GB ¥15,999、16+512GB ¥17,499；12 月 2–6 日每天限量 1000 台、256GB 到手 ¥13,499（减 ¥2,500），并赠价值 ¥888 配件礼包（手柄+佩戴组件+多款应用）【官方，[人民邮电报/中国信息产业网稿](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)；该稿仅列 256G 定价，512G ¥17,499（首销 ¥14,999）另经[新浪科技 12-02 发布稿](http://finance.sina.cn/2026-12-02/detail-inkatrph9393714.d.html)复核】。硬件茶谈视频最高赞评论是「省流：13499」（285 赞），胜利文绉绉视频高赞「省流：15999，首发13499」（88 赞）；UP 主「亦心丶EX」完整记录了自己两次下单冲动后因价格/PC 升级预算放弃的过程（8,421 播放、212 评论）。
3. **DP 直连 + 官方「PICO 互联扩展坞」是本轮测评最一致的差异化亮点**。官方口径：选配扩展坞支持 **DP / HDMI / USB-C 三路视频输入一键切换**，可把电脑、游戏主机、支持视频输出的掌机画面变成 4K 空间大屏【官方，[cnii 稿](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)】。影视飓风实测三路（PC/PS5/Switch）同接、实体键切换、DP 直连延迟几乎不可感（[BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6)）；潮玩VR 称坞还能同时给 Space Pro 和主机充电、PS5 经坞可拉满 4K（PS5 官方远程串流仅 1080P）、DualSense 自适应扳机可用（[BV1Wg1ezYEuf](https://www.bilibili.com/video/BV1Wg1ezYEuf)）。
4. **DP-PCVR 直连在发布日处于「可用但仍在推进」的状态**：老邓玩数码称 9 月时 DP 只能把 PS5/Switch 当大屏输入，发布时「整个 DP 直连功能已经全部完善」，他用的是早期 3D 打印简易三接口盒（[BV1xj16zXEwx](https://www.bilibili.com/video/BV1xj16zXEwx)）；潮玩VR 引述官方称 DP-PCVR 直连最高输入规格 4K@90Hz、**上市当天启动众测、可去 PICO 论坛报名**（[BV1Wg1ezYEuf](https://www.bilibili.com/video/BV1Wg1ezYEuf)）；企业版长测 UP 主 martinelee 在评论区更新「明年年初会增加 DP 直连功能，通过一个 DP 盒子转接」（[BV11B1rz4EUT](https://www.bilibili.com/video/BV11B1rz4EUT)）。三方口径存在时间差，需以零售机最新固件复验（见「待验证」）。
5. **无线串流码率实践基线清晰：官方 H.264 无线最高 600Mbps、USB3 有线最高 1000Mbps；HEVC/AV1 上限各 UP 实测口径不一（400–600Mbps）**。DanFang 硬件篇引 OpenXR 探针给出 DP 直连单眼渲染目标最高 5600×5176、串流最高 5184×5184，H.264 无线 600/有线 1000，HEVC/AV1 可达 400（[BV1Cj14zLEMj](https://www.bilibili.com/video/BV1Cj14zLEMj)）；Lousik 实测旧版 PICO Connect 下 H.264 可到 1000、H.265/AV1 为 600（[BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4)）；大神评测室实测 **300Mbps HEVC 无线总延迟约 22ms、解码约 5ms**，同场景 PICO 4 Ultra 约 27ms/6–7ms，Space Pro 约 20ms/1–2ms（[BV1ci1vzvEH1](https://www.bilibili.com/video/BV1ci1vzvEH1)）。
6. **高码率「解锁」与 Wi-Fi 7 实践已经出现，但 6GHz 专门实测仍是空白**。社区工具 PicoStreamingSet（UP「彪_-」，视频简介给出 [github.com/LRB1230/PicoStreamingSet](https://github.com/LRB1230/PicoStreamingSet)）可解除 PICO Connect 对 H.265/AV1 的 150Mbps 旧上限并修复 VRChat 切世界麦克风延迟累积（[BV1u818zPEvg](https://www.bilibili.com/video/BV1u818zPEvg)、[BV1Mh1TzNEr4](https://www.bilibili.com/video/BV1Mh1TzNEr4)）；硬核玩家 Lousik 用电脑端补丁把 H.264 拉到 **1950Mbps**，屏摄对比 DP「已经很难分辨」，但其无线方案用的是 **5GHz/160MHz**，并口述「6GHz 频宽余量很紧、优先 Wi-Fi 7」（[BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4)）。科技美学在 Wi-Fi 7 网络下测 Steam Link 10 分钟平均码率约 220Mbps、PICO 互联约 300Mbps（[BV17DkrzBEfH](https://www.bilibili.com/video/BV17DkrzBEfH)）。**未找到专门测试 Space Pro 在 6GHz 频段/Wi-Fi 7 路由器下码率与延迟的 B 站视频**。
7. **PC 互联 + 空间办公是第二大高频验证场景，且暴露了真实缺口**。PICO 互联支持 Windows/macOS、最多 3 块自由排布虚拟屏+虚拟显示器、鼠标跨虚拟/物理屏穿越、键鼠跨端、剪贴板同步（幽小荔 [BV1e312znEML](https://www.bilibili.com/video/BV1e312znEML)、映像同好会 [BV1LW1Cz1EpA](https://www.bilibili.com/video/BV1LW1Cz1EpA)、沈奕辰 [BV16i1vzeEf3](https://www.bilibili.com/video/BV16i1vzeEf3)）。万小时 VR 办公用户宁宁酱明确指出 **PICO 互联远程不支持公网/NAT 穿透，只有 IP 可互通的网络才能连**，校园大内网场景需自建虚拟局域网（[BV15616zTE1o](https://www.bilibili.com/video/BV15616zTE1o)）；7000 小时 Quest Pro 办公用户皮卡丘发现 Space Pro 手追不能直接唤出/关闭 SteamVR 界面、PICO 互联无线比 VD「慢一拍」、手骨追踪质量不如 Quest Pro（[BV1H1kCzSES6](https://www.bilibili.com/video/BV1H1kCzSES6)）。
8. **内容与开发者生态在 B 站侧快速成形，Vibe Lab 是值得高度关注的分发渠道**。UP「XR老关」历时两个多月、全程 vibe coding（Agent 写代码、控制 3D 大模型生成并优化 Blender 模型、图片/视频模型出素材）做出首款 MR 游戏《平面事务局》，已上线 **Vibe Lab**，Vision Pro 版同步开发（[BV1Tik1zeEy6](https://www.bilibili.com/video/BV1Tik1zeEy6)）；「世界空灵」的新手推荐视频展示 Vibe Lab（形似烧杯的应用入口）里大量免费创意 MR 小游戏/小程序（牵线木偶对战、房间扫描城堡炮台、沙丘蠕虫坦克联机等，[BV1Sfkqz1ERC](https://www.bilibili.com/video/BV1Sfkqz1ERC)）。AOLEI 播放器配合第三方 PiliPlus 可在头显里看 B 站、弹幕空间化、2D 转 3D（[BV1cUkCzUEW4](https://www.bilibili.com/video/BV1cUkCzUEW4)、[BV1QRkqzEEyH](https://www.bilibili.com/video/BV1QRkqzEEyH)）；MateSoul（AI 少女「冷月」MR 陪伴，[BV1DPkkzZEUK](https://www.bilibili.com/video/BV1DPkkzZEUK)）、Glow（Volume/全沉浸实时切换，[BV1fGkCzGEHB](https://www.bilibili.com/video/BV1fGkCzGEHB)）、AI 猫娘（[BV199kzzoEaF](https://www.bilibili.com/video/BV199kzzoEaF)，5,942 播放）等原生 MR 应用涌现。
9. **硬件与系统吐槽集中且具体**：外置主机发热/携带矛盾（裤兜散热差久了会关机、官方不建议放兜、桌面易被线拽落，黑毛警长 [BV13m16zaEsw](https://www.bilibili.com/video/BV13m16zaEsw)、martinelee [BV11B1rz4EUT](https://www.bilibili.com/video/BV11B1rz4EUT)）；头显与计算盒间光纤线**焊死不可拆卸、损坏只能返厂**（无双评测 [BV1Gm1kzgEwx](https://www.bilibili.com/video/BV1Gm1kzgEwx)）；手柄沿用可充电五号电池、未换 Type-C（烟橙w [BV1jx1izcE2i](https://www.bilibili.com/video/BV1jx1izcE2i)）；面捕摄像头与手追共用、垂直朝下角度刁钻，表情还原因人而异（世界空灵 [BV14Rkkz9EYS](https://www.bilibili.com/video/BV14Rkkz9EYS)）；OS 6 原生应用仍少、部分安卓应用适配别扭（抖音需横滑、扫码登录、窗口堆叠难选，笔吧 [BV15Y1izxEHD](https://www.bilibili.com/video/BV15Y1izxEHD)）；全黑环境悬浮窗轻微抖动（小白测评 [BV1eA1kzgESG](https://www.bilibili.com/video/BV1eA1kzgESG)）；个别机器纯白画面可见轻微 MURA、系统 UI 抗锯齿一般（老白养眼 [BV1viyRzGENp](https://www.bilibili.com/video/BV1viyRzGENp)）。
10. **B 站本身是最好的需求与分发雷达**。中腰部硬核 UP（老邓玩数码、DanFang玩VR、LousikAEy、烟橙w、映像同好会、世界空灵、洛奈Hayes、彪_-、小事儿爹、赤峰飞人乔尔特）的内容深度与实操细节超过多数商单，其评论区是未被满足需求的富矿（串流新手教程、DP 接线、VRCFT 模块、办公多屏、B 站播放、配件价格）。头部视频评论区还出现明显的「商单信任分化」：老邓视频高赞评论直言「pico 买的那些大商单，什么影视飓风笔吧测评小白测评硬件茶谈那些都讲的什么有的没的……这个视频从硬件参数到显示效果到游戏和视频生态都讲到了」（[BV1xj16zXEwx](https://www.bilibili.com/video/BV1xj16zXEwx) 热评）。

---

## 二、详细发现

### 2.1 视频格局普查：谁在讲、讲什么、数据如何

本次普查以 B 站搜索页 SSR 数据 + 视频公开统计接口为准（2026-12-04 快照）。下表收录与 PICO Space Pro 直接相关、且信息密度较高的视频；播放量为接口快照，互动为「赞/评论」。

#### A. 头部综合测评与媒体向内容（播放 2 万+）

| UP 主 | 视频 / BV | 发布 | 时长 | 播放 | 赞/评 | 定位与关键结论 |
| :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| 影视飓风 | [超越苹果的MR头显，会是它吗？PICO Space Pro上手](https://www.bilibili.com/video/BV1Sv1CzTEX6) `BV1Sv1CzTEX6` | 12-02 | 11:47 | 625,380 | 41,236 / 3,931 | 全网播放最高。264g 佩戴、ETAF、USB-C 直连电影机/导播台监看（焦点员烈日跟焦场景）、官方坞三路信号切换 + DP 直连 PCVR（《战争雷霆》《DCS》）延迟几乎无感、豆包与 Seedance；片尾「1000 份礼物送 1000 段真实生活」活动 |
| 极客湾Geekerwan | [PICO Space Pro上手体验：VR头显的终极答案？](https://www.bilibili.com/video/BV1KJkvzvEfP) `BV1KJkvzvEfP` | 12-02 | 9:52 | 398,523 | 16,937 / 3,432 | 架构纠偏（SM8850P 骁龙至尊空间计算处理器 + PICO Luna）；**极客湾自研 CyberDeck MR 应用**（PICO Spatial SDK + Kotlin，眼动看向办公室电脑/摄像头即弹出黑客风菜单，MR 中串流 PC、远程控制、看监控）；盛赞 PICO-CLI 与空间网页 App 原生运行；明确定位「不是给普通 VR 玩家准备的」 |
| 胜利文绉绉 | [头显本体264g，比AirPods Max还轻100g？PICO Space Pro 体验](https://www.bilibili.com/video/BV1r31Cz9Eeu) `BV1r31Cz9Eeu` | 12-02 | 9:39 | 300,153 | 7,547 / 618 | 轻量化工程解读；评论区价格梗最集中（高赞「省流：15999，首发13499」88 赞） |
| 硬件茶谈 | [轻量化设计的 PICO Space Pro，能让 VR 不再吃灰吗？](https://www.bilibili.com/video/BV1GP1kzBE6X) `BV1GP1kzBE6X` | 12-02 | 9:52 | 276,904 | 9,991 / 633 | 从「戴不住、没东西看」两大 VR 吃灰痛点切入的硬件设计叙事；收藏 5,673（收藏率极高）；无 AI 字幕，结论以标题/简介/热评为准 |
| VR胖大海 | [PICO Space Pro首发实测！体验如何？](https://www.bilibili.com/video/BV1wk1Dz2ESh) `BV1wk1Dz2ESh` | 12-02 | 18:39 | 169,739 | 1,949 / 343 | 长测综合；同 UP 3 月预测视频 [BV1vZPLzeEUP](https://www.bilibili.com/video/BV1vZPLzeEUP)（132,741 播放）在发布前已积累大量关注 |
| 李大锤同学 | [PICO Space Pro 超详细体验！264g 的头显体验到底怎么样？](https://www.bilibili.com/video/BV1YK1kzMExH) `BV1YK1kzMExH` | 12-02 | 23:51 | 161,178 | 1,308 / 307 | 超详细体验；提及机身疑似 DP 口形态、发热、串流与安卓应用/电脑串流 |
| 小白测评 | [治好了VR最大的痛点？PICO Space Pro体验](https://www.bilibili.com/video/BV1eA1kzgESG) `BV1eA1kzgESG` | 12-02 | 14:45 | 96,945 | 8,133 / 540 | 重量痛点、100Gbps 聚合光纤、54.32Wh 续航（一部 2 小时电影无压力）、手眼交互、全局注视点渲染；**指出早期固件全黑环境悬浮窗轻微抖动** |
| 笔吧评测室 | [我也要创作吗？PICO Space Pro给了我造梦的能力？](https://www.bilibili.com/video/BV15Y1izxEHD) `BV15Y1izxEHD` | 12-02 | 10:33 | 88,217 | 4,369 / 691 | 有人工字幕。CPU 2×4.6+6×3.62GHz、单眼 3840×3553；可连手机/PC/PS5/NS，同局域网 PICO 互联无线、直连电脑大屏扩展、**经 dock 多设备快速切换（实体键）**；试玩 GTA6；续航一体机约 2 小时；吐槽 Seedance 门槛/Token、抖音横滑适配、扫码登录、窗口堆叠难选；评论区呼吁接入红果短剧创作者 |
| 潮玩VR（XR硬件体验） | [【全球首发】PICO Space Pro 完整体验：AI 真的改变 VR 了？](https://www.bilibili.com/video/BV1Wg1ezYEuf) `BV1Wg1ezYEuf` | 12-02 | 22:31 | 76,657 | 561 / 243 | **串流/坞信息密度最高的头部视频之一**：PICO 互联支持有线与 Wi-Fi 7 无线；官方 DP-PCVR 最高 4K@90、上市当天众测；PICO 互联扩展坞未公开发售先测，三路输入+双设备供电+PS5 4K 透传+手柄反馈；Half-Life:Alyx 经社区移植可原生运行；延期原因是融入 AI |
| 科技美学 | [10 秒售罄！国产MR头显站起来了｜PICO Space Pro详细体验](https://www.bilibili.com/video/BV17DkrzBEfH) `BV17DkrzBEfH` | 12-03 | 15:19 | 76,004 | 5,310 / 479 | 标题给出「10 秒售罄」口径；**Wi-Fi 7 串流实测**（PICO 4 Ultra 起支持 Wi-Fi 7；同 Wi-Fi7 同分辨率跑 10 分钟 Steam Link 平均 220Mbps，PICO 互联约 300Mbps）；对比热门头显；指出横向 FOV 相比纯游戏 VR 偏小、原装额垫压头发 |
| 大神评测室 | [真正的全能型VR？PICO Space Pro深度评测！](https://www.bilibili.com/video/BV1ci1vzvEH1) `BV1ci1vzvEH1` | 12-02 | 18:45 | 61,546 | 904 / 847 | **延迟/解码实测最具体**：HEVC/AV1 高码率上限 150→600Mbps；300Mbps HEVC 无线总延迟 ~22ms/解码 ~5ms；对比 PICO 4 Ultra；主机实测 400g、两侧出风口；支持 DP IN；评论区有体验店用户反馈「AI 生成 8K 影片细节糊、涂抹感重、影片偏少」 |
| 朴雨夏树 | [PICO新头显264g！戴5小时不压脸｜深度体验](https://www.bilibili.com/video/BV15y1kzGENA) `BV15y1kzGENA` | 12-02 | 9:39 | 60,501 | 520 / 114 | 长时佩戴舒适向 |
| 黑毛警长008 | [VR的十字路口：PICO Space Pro深度解析](https://www.bilibili.com/video/BV13m16zaEsw) `BV13m16zaEsw` | 12-02 | 17:46 | 55,600 | 152 / 15 | 工程向解析：光铜合一线 100Gbps/4.2mm/两端光电转换/<10µs；VP 盒 325g vs PICO 主机 395g；**裤兜散热会关机、官方不建议放兜**；VST 传感器面积大 3 倍+TLens 1ms 对焦；P2P 延迟 VP 12ms vs Luna 10ms；大屏视频续航 VP ~3h / PSP ~2.5h；Seedance 剧集超 3000 分钟、每日至少新增 1 小时；4DGS；应用宝装飞书/钉钉/微信/WPS/百度网盘；PICO 互联 Win/Mac、WiFi/USB/DP |
| 幽小荔 | [PICO Space Pro 首发评测｜"中体西用"最成功的一集](https://www.bilibili.com/video/BV1e312znEML) `BV1e312znEML` | 12-02 | 13:06 | 44,167 | 697 / 407 | **办公多屏+串流+DP 全流程**：PICO 互联无线 WiFi/USB3.0、最多 3 块自由屏、鼠标无边界穿越虚拟/物理屏并可操作头显设置；RTX 4080 无线串流射击默认超高清保 90 帧、远景略糊、码率可拉高；DP 需额外拓展坞、是飞行/赛车「毕业」方案；连续佩戴 3 小时；定价机制复述；结论「核心价值是游戏和 AI」 |
| 无双评测_Charles | [硬件全面升级，国产VR头显新标杆？！](https://www.bilibili.com/video/BV1Gm1kzgEwx) `BV1Gm1kzgEwx` | 12-02 | 10:55 | 31,259 | 127 / 30 | 内测一个多月、每天 3–4 小时；**指出光纤线焊死头显不可拆卸、损坏返厂，养宠家庭注意**；缺点为主机重量与线材收纳 |
| PICO-VR官方 | [PICO Space Pro｜开启全新空间体验](https://www.bilibili.com/video/BV1Ry1kzGE7U) `BV1Ry1kzGE7U` | 12-02 | 2:22 | 31,107 | 495 / 422 | 官方品牌片 |
| 老白养眼 | [PICO Space Pro 首发：提前用了半年，新鲜劲过了还香吗？](https://www.bilibili.com/video/BV1viyRzGENp) `BV1viyRzGENp` | 12-02 | 16:34 | 23,776 | 457 / 454 | **五个月工程机长测**（Vision Pro 首发用户）：日常已完全替代 VP；电影/办公/游戏三场景；纯白屏轻微 MURA、UI 锯齿；2D 转 3D 仅限 PICO TV/自带播放器；缺 PICO4 多人观影房；续航 2h+；主机发热/摆放/拽线；无线串流接近 PICO 互联自联、与小派纯 DP 在高速动态仍有差距；「听说官方在做专属 DP 外设、完整直连打磨中」；综合推荐给影迷/高信息办公/模拟器玩家，劝尝鲜者慎重 |
| DanFang玩VR | 深度评测①静态赏析 [BV1TT14zpEm6](https://www.bilibili.com/video/BV1TT14zpEm6)（18,932）/ ②硬件参数篇+游戏佬福音 [BV1Cj14zLEMj](https://www.bilibili.com/video/BV1Cj14zLEMj)（5,836）/ ③黑科技探索篇 [BV1Xc1bzPENa](https://www.bilibili.com/video/BV1Xc1bzPENa)（4,536） | 12-02 | 6–20 分钟 | 合计 ~29k | — | **参数与双模架构最系统**：「一抬头显三种玩法」（一体机/PCVR/主机投屏），经互联 Dock 一键切换；完整规格表（3840×3552、45.82 中心 PPD、8000nit 峰值/入眼 120–150nit、10bit、>95% DCI-P3、105°×85°）；探针分辨率与码率；**DP 直连超低延迟下可同时原生运行头显端 App（如 DCS 座舱里刷抖音/剪片），无线串流时开主菜单会退出当前画面**（评论区 UP 与观众问答确认）；评论区给出首发优惠到 12-06、每天 1000 台、京东自营链接与磁吸镜片链接 |
| DanFang玩VR | [PICO Space Pro 抢先体验｜DCS 混合现实座舱](https://www.bilibili.com/video/BV12csw62Ean) `BV12csw62Ean` | 11-16 | 6:28 | 18,535 | 161 / 137 | 发布前抢先体验 DCS MR 座舱；简介提到所用软件 **AeriPane**（微软商城审核中，1.3.0 透视未上线、1.3.5 计划支持透视）；同类海外工具为 PassthroughForge（[passthroughforge.com](https://www.passthroughforge.com/)） |

#### B. 串流 / DP / 拓展坞 / PC 互联实操向（本主题核心）

| UP 主 | 视频 / BV | 发布 | 时长 | 播放 | 关键实操结论 |
| :--- | :--- | :--- | ---: | ---: | :--- |
| 老邓玩数码 | [带DP直连的一体机 PICO Space Pro首发评测](https://www.bilibili.com/video/BV1xj16zXEwx) `BV1xj16zXEwx` | 12-02 | 18:10 | 19,605 | **DP/串流实践最完整的测评之一**：视力表测试 Quest3/PICO4 约 24 行、Space Pro 40 行+（3000 分辨率也近 40 行，5000+ 可达 40–50 行）；DP 直连清晰度与小派 Dream Air 平手；DP 实测 FOV 105×86 与官方一致，VD 的 unstoppable 档 95×87（重合度更高）；早期 3D 打印坞盒有 Type-C/DP/HDMI 三口+灯切换，三口视频输入均可进头显；PICO 互联新增「DP 直连模式」（开启后部分串流功能不可用，但带宽更大、更清晰、延迟更低）；VD 已适配 Space Pro（godlike/monster/rampage/unstoppable 档，带宽 600）；PICO 互联无线 600、USB3 有线 1000，新增抠像（绿/蓝）功能 |
| 烟橙w（英雄） | [PICO Space Pro完整配件FOV首发评测——DP 直连的完美体验！](https://www.bilibili.com/video/BV1jx1izcE2i) `BV1jx1izcE2i` | 12-02 | 22:35 | 5,583 | **官方 DP 直连盒子接线全流程**：盒子带风扇（两侧进/出风勿堵）、迷你 DP 接头连头显、USB-C 供电（官方 65W 头+编织线）、开机键+4 格电量灯；接线复杂——眼镜图标口连计算盒（附赠 USB-C 转 C 线，称雷电协议传画面）、闪电口供电、USB-C 数据线连 PC（须数据线非纯充电线）、DP/HDMI 口连显卡（HDMI 可用但他未测，常用 DP）；按键切换输入（测试时 DP 灯亮）；送测沟通中坞到计算盒线材 1–3m、坞到 PC 的 USB-C 数据线尽量短以降延迟；自测 FOV 横 106/纵 88/对角 113；手柄与 PICO 4 Ultra 同款、仍用充电电池给差评；附赠 PICO 原生键盘 |
| LousikAEy | [空间计算机？更是综合最强VR游戏机｜PICO Space Pro 首发实测](https://www.bilibili.com/video/BV1nH1BzrEM4) `BV1nH1BzrEM4` | 12-02 | 19:25 | 12,439 | **码率/DP 技术最深**（AI 字幕含混，数字需回看核对）：电量计 7317mAh，透视待机约 5h、游戏/串流 2–3h；DP 时 PD 快充插坞边充边玩；官方码率 H.264 1000、H.265/AV1 600；他用电脑端补丁解限、H.264 1950 档可进游戏；无线用 5GHz/160MHz，称 6GHz 余量紧、优先 Wi-Fi 7；HEVC/AV1 超 700Mbps 见 30+ms 解码延迟；1950 串流屏摄与 DP 难分辨，但 DP 色阶/抗色带占优；注视点编码+周边稀疏采样（PC 渲染 5184、送显约 2176）；DP 档渲染目标 5600×5176、支持 HDR；官方 DP 路径为 DP1.4+DSC；DP 信号可作为系统平面窗口（HDMI 设备需 HDMI→DP 转接，类似采集卡，窗口比互联桌面串流略慢）；内测版互联 HDR 过曝、群友补丁可修；综合 9.6/10，称 2026 综合最强 MR 一体机 |
| 映像同好会 | [舒适 配置 DP IN我全都要！PICO Space Pro 硬件测评](https://www.bilibili.com/video/BV1LW1Cz1EpA) `BV1LW1Cz1EpA` | 12-02 | 7:26 | 2,358 | 声明内测非商单（与青坂雪同行）。**官方互联 Dock 支持 DP/HDMI/USB-C 视频输入并可给头显和 Type-C 设备供电，不压缩、不走网络**；无坞时 C-to-C 直连手机/平板/掌机，实测 iPhone/iPad/三星 DeX 可用；遗憾主机没有两个 C 口、不通过坞无法边充边连；新 PICO 互联最多 3 屏+虚拟显示器+自由排列+键鼠随空间位置自动切换+剪贴板同步+Mac 快捷键适配；面捕经 PICO 互联或第三方串流在 VRC 使用，PICO 体感追踪器最多 5 点；实测浏览器看 B 站约 1.5h；结论「全能水桶机、无硬伤，短板是 OS6 原生应用少、APK 可随便装」 |
| 小事儿爹 | [PICO Space pro 电脑互联办公场景应用](https://www.bilibili.com/video/BV11e1zzHE47) `BV11e1zzHE47` | 12-02 | 1:57 | 715 | 电脑互联办公场景演示；评论区问能否像 Vision Pro 拉 32:9 超宽带鱼屏 |
| 免费老婆 | [PICO Space Pro 串流](https://www.bilibili.com/video/BV1Lc19z3Eh1) `BV1Lc19z3Eh1` | 12-02 | 1:24 | 2,718 | 短串流演示；评论区有大量串流新手求教程（「PSP 是我第一个 PICO，之前一直 PCVR，求教程：需要哪些软件、怎么设置」）；同 UP 还有 [透视以及性能](https://www.bilibili.com/video/BV1Lc19z3EhC)、[VRC](https://www.bilibili.com/video/BV1Lc19z3E9C)、[佩戴以及拓展](https://www.bilibili.com/video/BV1Lc19z3E91)、[PICO互联 叠加层透明解决办法](https://www.bilibili.com/video/BV16ckzzPEYM)（12-03，345 播放，最新技巧） |
| 穷穷叶CoCo | [pico space pro pcvrdp直连vrchat](https://www.bilibili.com/video/BV1KF1CzwEum) `BV1KF1CzwEum` | 12-02 | 0:13 | 887 | 13 秒 DP 直连 VRChat 实拍；评论区有观众问「客服说 DP 直连还没开，你咋搞的」「十二人公开房能否 40 帧以上」——反映发布初期 DP 功能开通状态的信息混乱 |
| KudoAlbus_空间绘画 | [PICO Space Pro性能有多强？VR画师说画大图可以不用电脑串流了](https://www.bilibili.com/video/BV12e1zzHEYL) `BV12e1zzHEYL` | 12-02 | 3:08 | 804 | 原生空间绘画大图不再依赖 PC 串流；评论希望移植 Quill/Dream |
| 彪_- | [【开源神器】PICO 串流画质救星！一键解除 150Mbps 码率上限](https://www.bilibili.com/video/BV1u818zPEvg) `BV1u818zPEvg`（2026-11-27，914 播放）/ [串流救星！修复麦克风延迟…](https://www.bilibili.com/video/BV1Mh1TzNEr4) `BV1Mh1TzNEr4`（11-28，313 播放） | 11-27/28 | 7:27/2:25 | 1,227 合计 | 工具 **PicoStreamingSet**：针对 PICO Connect 1.0.6.6，以服务进程方式强制改 H.265/AV1 码率（推荐 H.265 设 300–500；AV1 在 PICO 4 Ultra 的 XR2+ Gen2 上解码上限约 350–400，350 时解码延迟 40+ms、300 时十几 ms）；修复 VRChat 切世界麦克风延迟累积到近 1 秒；一次安装长期生效；简介给 GitHub 与 QQ 群。评论区 LousikAEy 留言「下周就有新互联震撼发布，我会发新互联的 1950m 码率解锁，不过应该只有新机才能用」【评论，创作者预告】 |
| StellarCal | [买不到满意的拓展坞？那就自己造一个！【星火计划】](https://www.bilibili.com/video/BV18m17zPEfV) `BV18m17zPEfV` | 11-26 | 11:00 | 3,033 | 与 PICO 无直接关系的开源 DIY 高性能笔记本坞 **SuperHUB**（立创开源 [oshwhub.com/terrant/project_rdsmrzkh](https://oshwhub.com/terrant/project_rdsmrzkh)）：2×USB-A/2×USB-C 10Gbps、2.5GbE、HDMI 2.1（4K144/8K30）、100W PD、SD/microSD、3.5mm、LCD 功率监测+智能风扇；USB 共享 10Gbps 上行、视频走 CS5466 独立通道。代表 B 站硬件 maker 对「高性能坞」的需求与开源能力，可作为 PICO 坞生态的相邻参考 |
| 阿西西的日常 | [不止是游戏串流！StarCore × 月光/星光，远程功能再升级！](https://www.bilibili.com/video/BV1oP1vzxEoN) `BV1oP1vzxEoN` | 12-01 | 3:21 | 10,547 | 第三方串流工具链：StarCore 星核（被控端，axixi.top/products/starcore）+ 月光/星光 Moonlight 控制端；同 UP 的[虚拟显示器教程](https://www.bilibili.com/video/BV1ysSKY9EsZ)（2024-11，110,818 播放）讲 moonlight/sunshine/HDR/自定义分辨率/parsec-vdd，是空间多屏的常用配套 |
| 管管在台灣 | [【VRChat】PICO最新有線1000碼率對比無線串流300](https://www.bilibili.com/video/BV15T421a7z2) `BV15T421a7z2` | 2024-06-21 | 2:00 | 10,893 | 历史基线：PICO 有线 1000Mbps 码率 2024 年 6 月上线时的对比；说明 1000 有线/300 无线的实践认知在 PICO 用户群已有两年积累 |
| 沈奕辰 | [最高1000Mbps！PICO互联这下能打败VD了吗？](https://www.bilibili.com/video/BV1ky411z7Aq) `BV1ky411z7Aq` | 2024-06-24 | 4:20 | 51,500 | 1000Mbps 里程碑测评（同一 UP 2026 年发布 Space Pro 轻量体验 [BV16i1vzeEf3](https://www.bilibili.com/video/BV16i1vzeEf3)，76,564 播放，盛赞 OS6 重构多屏光标跨屏逻辑、键鼠跨端、沉浸模式键盘抠像，并指出配套手柄未附赠、价格难走量） |
| 夜空was | [PICO互联1000码流很清楚，但代价是帧数和延迟](https://www.bilibili.com/video/BV1Gx4y1W73n) `BV1Gx4y1W73n` | 2024-05-16 | 0:17 | 9,603 | 高码率 trade-off 的早期用户经验 |

#### C. 垂直社区、技巧、开发者与 UGC（精选）

| UP 主 | 视频 / BV | 发布 | 播放 | 关键内容 |
| :--- | :--- | :--- | ---: | :--- |
| 擅长上上下下の宁宁酱 | [VR办公上万小时？全球最资深的VR办公用户带你认识PICO Space Pro！](https://www.bilibili.com/video/BV15616zTE1o) `BV15616zTE1o` | 12-02 | 10,929 | 29:51 长视频。PICO 4 串流办公 1 万+小时（办公占 3–4 千）；建议二/三模键鼠蓝牙连头显、**买二合一串流线或官方扩展坞边 USB 串流边充电**；续航 2–3h、办公边充边用；问题：互联小字号密集横笔画闪烁（软件可修）、**互联不支持公网/NAT 穿透**（校园 10 段内网案例，需虚拟局域网）、计算盒贴近金属机箱影响蓝牙；结论 Space Pro 是 Vision Pro 的「几乎完全上位」、价格见仁见智 |
| 皮卡丘Lv10 | [vr办公7000小时，meta quest pro和PICO Space Pro的对比评测](https://www.bilibili.com/video/BV1H1kCzSES6) `BV1H1kCzSES6` | 12-03 | 9,039 | 第一个抢到正式开售版名额的办公用户。轻量救脖子但原装小额垫不够、需最大额垫+支架；轻但不稳、后脑不自觉发力、**头顶绑带必须装**；**手追不能互通 SteamVR 系统界面**（无法左手捏出三杠菜单）、手骨模型偏瘦不稳；PICO 互联无线比 VD 慢一拍；自带鼠标控制功能会让 PC 鼠标变慢；眼动点击按钮体验极佳；文字清晰度远胜 Quest Pro；主机风扇安静 |
| martinelee（大眼） | [PICO Space Pro Enterprise深度体验：用了5个月，聊聊实力与局限](https://www.bilibili.com/video/BV11B1rz4EUT) `BV11B1rz4EUT` | 12-02 | 2,415 | 企业版 ¥24,999 首发价；企业版头显约 280g、电池 7050mAh、实测约 2.5h；专用光纤接口不可拔；头部凝视交互大幅缩短 LBE 多人轮换标定时间；暗工程现场定位稳；航空训练/LBE 高质量内容场景「可闭眼入手」，普通消费者与低票价铺量 LBE 不建议；评论区更新 Luna 芯片原名 VIVAN、延迟降至 10ms、DP 直连明年初经 DP 盒支持 |
| 洛奈Hayes | [VRChat玩家首发测评](https://www.bilibili.com/video/BV1cvkvzsEcG) `BV1cvkvzsEcG`（4,168）/ [在vrchat开启面捕教学及最新版FT包下载](https://www.bilibili.com/video/BV173krzNENy) `BV173krzNENy`（907） | 12-02/03 | — | VRC 玩家视角：轻到「摘 Q3 像摘钢盔戴帽子」、VST 接近 VP、SlimeVR 精度高但不如 PICO 追踪器方便；**面捕路径**：官网下最新 PICO 互联 → 设置-游戏-表情模拟改「兼容 VRCFT 模式」→ 重启 → Steam 装免费 VRCFaceTracking（建议与互联都装 C 盘）→ 安装 UP 提供的 PICO Space Pro FTT 1.0.0 模块包（官方模块库当时未放出）→ 勾选启动；评论有人觉得效果不如第三方面捕 |
| 世界空灵 | [pico space pro面捕效果如何？vrchat效果及技术分析](https://www.bilibili.com/video/BV14Rkkz9EYS) `BV14Rkkz9EYS` | 12-03 | 955 | 面捕实测：伸舌头/眨眼 OK，舌头不能转动、鼓腮不能左右独立；**硬件妥协：面部摄像头垂直朝下且与手追共用，嘴巴角度刁钻，表情还原因人而异**，不如 Quest Pro 专用嘴部摄像头；但比 Quest3 外挂方案方便 |
| 世界空灵 | [pico space pro隐藏选项，希望你至少能够知道](https://www.bilibili.com/video/BV1VR1vzpENK) `BV1VR1vzpENK` | 12-02 | 2,860 | 技巧：官方磁吸镜片 vs 第三方镜片与延保政策（UP 称用官方镜片仅一年延保、自选第三方低度数镜片可两年延保——【UP】政策说法待官方核实）；PSP 镜片默认离眼极近、无需第三方加厚面罩，眼动打字光标定位他自评优于 VP；评论称官方镜片 599 元 |
| 赤峰飞人乔尔特 | [PICO Space Pro生产力实测｜键鼠+WPS，轻度办公能否换掉轻薄本](https://www.bilibili.com/video/BV1CWkyzXEt3) `BV1CWkyzXEt3` | 12-03 | 1,332 | 便宜蓝牙键盘+接收器鼠标可用；**键盘抠像/透视识别对第三方键盘同样生效**（不限于官方 Smartype）；商店 WPS 是安卓手机版，他侧载 WPS for Pad（PC 级、宽屏模式）后表格/Word/PPT 公式可用、清晰度持平电脑；处理器性能约骁龙 8 至尊版 Gen5 级别；外出码字可替代轻薄本，非适配版有字体/边框裁切 |
| 波波茶VR | [玩家吐槽新品太贵？为什么不是PICO5？提前为它正名！【VR杂谈】](https://www.bilibili.com/video/BV1PN1RztEUS) `BV1PN1RztEUS` | 12-01 | 7,636 | 发布前玩家群价格/游戏荒情绪梳理：PICO 4 Ultra 游戏性能已对标 Quest3，出 PICO5 对 90/120fps 游戏无实质区别；国内发行游戏需独立服务器、与国际服不互通；建议游戏玩家走串流/转区；VR 要主流化必须兼顾轻巧与游戏外日常场景（办公/飞书/钉钉/网课）。热评有 PICO4 Ultra 办公致干眼症的个人健康经验 |
| 亦心丶EX | [为什么我没买pico space pro](https://www.bilibili.com/video/BV1wFkrzCEAL) `BV1wFkrzCEAL` | 12-03 | 8,421 | 真实购买决策 vlog：批评发布会换人频繁、「草台班子」感；12 期免息约 ¥1,100/月；首发减 2500 还送手柄配件（其 PICO4 Ultra 手柄通用）；最终以 ¥13,000+ 升级 PC（内存/SSD/主板/显卡）更划算、P4U 都没吃满、担心 PC 带不动高画质为由放弃；两次下单页都仍可抢购 |
| Paanndaa | [【真实体验分享】能吊打苹果Vision Pro吗？豆包有什么不一样？AI一句话做视频狂烧Token？](https://www.bilibili.com/video/BV1xBkCzsEsi) `BV1xBkCzsEsi` | 12-03 | 1,932 | 36 分钟线下体验店 50 分钟实录（现场无 PC、坞未到，未测 PCVR）：WPS 文字办公清晰、多窗口「摸鱼神器」；**Seedance 最大问题是 Token 成本与权益**，AI 视频仅 30/60fps；2D 转 3D 对本地片可用、B 站 App 内不行；心理价位 1 万以内 |
| 好玩的unity菌 | [言出法随！国产MR头显超过了苹果..吗？Pico Space Pro开测！](https://www.bilibili.com/video/BV1Tuk6zmEKU) `BV1Tuk6zmEKU` | 12-03 | 2,160 | Unity/XR 开发者做空间定位偏移测试：运动中面板过程偏移明显（距标记 7–8m 后退时偏约 50cm，双眼立体下明显，休闲无感、医疗/精密工业需改进，Quest3 过程偏移更优）；**回到原点结果偏移约等于 0**；推测与 VST 双眼基线/缩放有关，期待 OTA；豆包语音开 PICO TV 播《大话西游》并 3D 化；他在 PICO 商店上架过游戏 Easy Running |
| VRAR星球 | [PICO Space Pro深度体验！从刷抖音到刷沉浸式内容，还有多远？](https://www.bilibili.com/video/BV159kzzZE2s) `BV159kzzZE2s` | 12-03 | 1,952 | 内容供给视角：PICO TV 沉浸内容仍不够天天看；对比 Steam Frame 靠 Steam 库、苹果靠长周期大制作 |
| 墨游VR万事屋 | [黑天鹅破晓展翅 PICO Space Pro试用与简介（含6款MR头显参数对比）](https://www.bilibili.com/video/BV1uY1CzzEZ5) `BV1uY1CzzEZ5` | 12-02 | 1,923 | 6 款 MR 头显参数横评 |
| 伟叔Jack | [国产MR终于来了个能打的！首发沉浸式开箱体验](https://www.bilibili.com/video/BV1WV1izuEko) `BV1WV1izuEko` | 12-02 | 6,344 | 34 分钟开箱 |
| 骨灰级游戏玩家_杨老头 | [92岁的杨老头如愿玩上VR产品，替大家体验PICO Space Pro](https://www.bilibili.com/video/BV1o9krzvE7m) `BV1o9krzvE7m` | 12-03 | 5,785 | 高龄用户体验，传播向 |
| 汤姆爱数码 | [PICO Space Pro 把字幕变清楚了，玩体感游戏却未必值得换](https://www.bilibili.com/video/BV1vYk6zcEXq) `BV1vYk6zcEXq` | 12-03 | 841 | 冷静向：264g 不含线、390g 主机仍需随身；起身喝水要连主机带线；挥拍转身时主机放置是前置问题；单眼 2160→3840×3552 让字幕笔画更清晰，但低清老片已糊的字补不回；**手柄需另选**（老款包装含一对运动手柄）；常规使用 2–2.5h、高负载 1.5–2h；含京东红包优惠券引流 |
| XR老关 | [我的第一款MR游戏《平面事务局》上线Pico Space Pro了！](https://www.bilibili.com/video/BV1Tik1zeEy6) `BV1Tik1zeEy6` | 12-04 | 51 | 开发者案例（见结论 8）；同 UP [在Pico上看汉密尔顿音乐剧？vibehub初体验](https://www.bilibili.com/video/BV1Mik1zeE9R) 实为路遇兔发布（统计接口归属），简介吐槽 Vibehub 无手柄难退出、靠呼叫豆包退出 |
| Ao_Lei | [AOLEI播放器Pro易用性再次跃升！](https://www.bilibili.com/video/BV1cUkCzUEW4) `BV1cUkCzUEW4` | 12-03 | 889 | AOLEI 播放器 + 第三方 B 站客户端 PiliPlus 实现 B 站 VR 观看；支持夸克网盘、OS6 模拟器实测可用；部分 Pro 功能为充电 5B 币粉丝专属 |
| 世界空灵 | [pico space pro看b站最强神器推荐！](https://www.bilibili.com/video/BV1QRkqzEEyH) `BV1QRkqzEEyH` | 12-03 | 4,233 | 推荐 AOLEI（原 Quest3 适配免费版，B 站可 2D 转 3D、弹幕浮出/环绕、可调 3D 强度）+ 外播版 Pro（作者 VIP 约 5 元），他做了 PSP 适配版；多影院环境（透视氛围光/纯黑虚空/家庭影院/巨幕） |
| 淬月星辉 | [PICO Space MR游戏-MateSoul 实机演示](https://www.bilibili.com/video/BV1DPkkzZEUK) `BV1DPkkzZEUK` | 12-03 | 641 | AI MR 陪伴游戏 MateSoul：实时扫描房间生成几何网格、AI 少女「冷月」感知现实并执行复杂指令（捡苹果/吃/睡觉/跳舞/对话）、高自由度物品交互与 IK 全身动作 |
| 木耳他大爷 | [Pico Space Pro原生空间应用【Glow】](https://www.bilibili.com/video/BV1fGkCzGEHB) `BV1fGkCzGEHB` | 12-03 | 88 | Glow 演示：Volume 形式应用与全沉浸应用可实时切换（简介点名 2m28s 处） |
| PICO-VR官方 | [PICO Space Pro 新品发布会回放（94 分钟）](https://www.bilibili.com/video/BV1d9krzvEfB) `BV1d9krzvEfB`（3,277）/ [14 秒预告](https://www.bilibili.com/video/BV1ChyBzrEyN) `BV1ChyBzrEyN`（86,318）/ [开箱指南](https://www.bilibili.com/video/BV1ynkyzREdh) `BV1ynkyzREdh`（4,239） | 11-25/12-02/12-03 | — | 官方一手信源；发布会串流/码率口径片段见本仓库 [docs/MAC_THREE_DISPLAY_FIELD_REPORT.md](../../MAC_THREE_DISPLAY_FIELD_REPORT.md) 引用的 `BV1d9krzvEfB?t=4074` |

此外，搜索中还出现大量与 Space Pro 无关的噪声视频（XREAL 1 Pro+ 横评 [BV181nm6zE78](https://www.bilibili.com/video/BV181nm6zE78) 42.7 万播放、WHYLAB 7 款 AR 眼镜横评 [BV1QPsg62EiX](https://www.bilibili.com/video/BV1QPsg62EiX) 9.7 万、小派 Dream Air 评测、各类阿卡西斯/派威拓展坞带货、手机投屏教程等），已在普查中剔除；它们说明「拓展坞/串流」关键词下 B 站流量混杂，做内容或工具时要注意关键词竞争与 SEO。

### 2.2 无线串流与码率实践：把 UP 主实测口径对齐

**官方基线（多源一致）**：PICO Connect（PICO 互联）在 Space Pro 上无线 H.264 最高 600Mbps、USB 有线最高 1000Mbps，支持眼动 DFR/Quad Views；设备 Wi-Fi 6E/7（2×2 MIMO）【官方规格，见本仓库 [docs/WIRELESS_AND_NETWORKING.md](../../WIRELESS_AND_NETWORKING.md) 与 [PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect)】。

**UP 主实测增量**：

- **编码与延迟**：大神评测室给出最完整的对照——新芯片解码能力相比六年原地踏步的一体机解码有代差；HEVC/AV1 支持 10bit、色带更少、编码效率约 H.264 的 1.5 倍（300Mbps HEVC ≈ 450–500Mbps H.264 画质且网络负载更低）；Space Pro + 300Mbps HEVC 无线总延迟 ~22ms、解码 ~5ms，高负载 40–50 帧场景总延迟 ~40ms；同场景 PICO 4 Ultra H.264 总延迟 ~27ms/解码 6–7ms，Space Pro ~20ms/1–2ms（[BV1ci1vzvEH1](https://www.bilibili.com/video/BV1ci1vzvEH1)）。
- **码率上限口径差异**：DanFang② 称 HEVC/AV1 可达 400Mbps（[BV1Cj14zLEMj](https://www.bilibili.com/video/BV1Cj14zLEMj)）；Lousik 称其测试版本 H.265/AV1 为 600、H.264 官方可到 1000（[BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4)）；彪_- 的旧工具视频显示 PICO Connect 1.0.6.6 上 AV1/H.265 滑块最高仅 150（这是 PICO 4 Ultra 时代旧版/旧策略）。差异可能来自固件版本、编码、是否新机新互联、测试方法；报告中应按「官方标称上限 + 个人实测档位」分别引用。
- **网络实践**：科技美学在 Wi-Fi 7 路由器、同分辨率、码率不设限条件下，Steam Link 跑 10 分钟平均码率 220Mbps（解码时间图显示新 GPU 解码更短），换 PICO 互联「只要电脑顶得住」约 300Mbps（[BV17DkrzBEfH](https://www.bilibili.com/video/BV17DkrzBEfH)）。Lousik 的高码率方案明确选 5GHz 160MHz 频宽，并口述 6GHz 同频宽余量紧张、优先 Wi-Fi 7 路由；无 Wi-Fi 7 路由时用 AV1 500–600Mbps 也「比以前用过的一体机串流好得多」（[BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4)）。**6GHz 专用实测缺失**是本次调研最明确的空白点。
- **第三方解限生态**：PicoStreamingSet（[视频](https://www.bilibili.com/video/BV1u818zPEvg)）代表社区对「官方保守码率 + 麦克风 bug」的快速响应；同类需求在 2024–2025 年已有大量 PICO 互联工具视频（麽一嗷[麦克风延迟软件](https://www.bilibili.com/video/BV1YiMA69EHj) 5,231 播放、[SteamVR 未响应一分钟解决](https://www.bilibili.com/video/BV1DP4R6GEeu) 5,253、免费老婆[渲染延迟高解决](https://www.bilibili.com/video/BV19oRkB1Ehz)、Null_0xe9[有线串流幽默](https://www.bilibili.com/video/BV1ELmABdEae) 8,237 等），说明 PICO 互联的故障排查与增强是长期内容富矿。
- **VD 适配**：老邓在内测期已在 Virtual Desktop 中看到 PICO Space Pro 专属档位（godlike/monster/rampage/unstoppable），带宽可开 600（[BV1xj16zXEwx](https://www.bilibili.com/video/BV1xj16zXEwx)）；皮卡丘以 Quest Pro + VD 为基准，认为 PICO 互联无线速度「慢一拍」（[BV1H1kCzSES6](https://www.bilibili.com/video/BV1H1kCzSES6)）；阿帆_ArFan 的 [VD Streamer 强制更新教程](https://www.bilibili.com/video/BV1pExZ6iE1F)（14,188 播放、274 评论，2026-11-05）说明 VD 侧版本管理也是痛点。

### 2.3 官方拓展坞与 DP/HDMI/USB-C 用法：接线、模式与边界

综合官方稿与五个以上实操视频，当前 B 站可还原的坞/接口使用图景如下（具体以零售包装与最新说明书为准）：

1. **产品形态**：官方「PICO 互联扩展坞」是独立小盒，带主动风扇（烟橙视频展示两侧进/出风贴纸、开机风扇运转）、一个比标准 DP 小一圈的专用迷你 DP 口连头显/计算盒、USB-C 供电口（官方配 65W 充电头与编织线）、电源键与电量灯、以及 DP/HDMI/USB-C 三路视频输入和一个连 PC 的 USB-C 数据线口、一个带眼镜图标的连计算盒口（附赠 USB-C 转 C 线，UP 称雷电协议）（[烟橙w BV1jx1izcE2i](https://www.bilibili.com/video/BV1jx1izcE2i)）。潮玩VR 称该配件 12-02 时「还没公开发售」（[BV1Wg1ezYEuf](https://www.bilibili.com/video/BV1Wg1ezYEuf)）。**事实核查修订（2026-12-04）**：首版所引商城链接（spu_id=7220354025936404535）经商城页面 SSR 数据复核，该 spu 实际对应「PICO 4 Pro 8+512G 主机版」（售价 ¥3,799、库存为 0），**并非 PICO 互联扩展坞商品页**；扩展坞自身的商城 SKU、售价与供货状态仍**未能核实**（官方产品页配件区「了解更多」指向京东蔡司镜片页，商城仅链到首页 `mall.picoxr.com`），与 7.6 第 1 条核销一致。
2. **官方功能口径**：三路视频输入一键切换，把电脑/主机/掌机变成 4K 空间大屏；工作场景多窗口自由排布（[cnii 官方稿](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)）。映像同好会补充：坞还能给头显和 Type-C 设备供电，视频不经过编码压缩与网络（[BV1LW1Cz1EpA](https://www.bilibili.com/video/BV1LW1Cz1EpA)）。
3. **两种 DP 用法要区分**：
   - **DP/HDMI 作为外部视频输入（空间显示器/采集式大屏）**：PS5/Switch/相机/导播台/PC 画面经坞进头显，影视飓风的电影机监看、潮玩的 PS5 4K 透传、Lousik 说的「DP 信号显示成系统平面窗口（HDMI 设备需 HDMI→DP 转接，类似采集卡，窗口略慢于互联桌面串流）」都属此类；DanFang③ 展示的 DCS 座舱 + 原生 App 同屏也依赖 DP 直连的低延迟通路（[BV1Xc1bzPENa](https://www.bilibili.com/video/BV1Xc1bzPENa)）。
   - **DP-PCVR 直连（显卡渲染的 SteamVR/OpenXR 游戏直接进头显）**：在 PICO 互联 PC 端打开「DP 直连模式」开关后，SteamVR 优先走 DP 出画面（Lousik [BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4)、老邓 [BV1xj16zXEwx](https://www.bilibili.com/video/BV1xj16zXEwx)）；开启该模式后部分串流功能不可用（老邓）。官方称最高输入规格 4K@90Hz、发布日启动众测（潮玩引述）；Lousik 技术分析称官方路径为 **DP 1.4 + DSC 显示压缩**即可带动双眼近 4K@90，探针读到 DP 档单眼渲染目标 5600×5176。
4. **无坞的直连玩法**：映像同好会实测计算盒的 USB-C 口用 C-to-C 线可直连 iPhone/iPad/三星 DeX/手机/平板/掌机当大屏（[BV1LW1Cz1EpA](https://www.bilibili.com/video/BV1LW1Cz1EpA)）；但主机只有一个 C 口（UP 称「没有两个 C 口」），不通过坞时无法同时充电与连接。本仓库同日（2026-12-04）的 [docs/MAC_THREE_DISPLAY_FIELD_REPORT.md](../../MAC_THREE_DISPLAY_FIELD_REPORT.md) 记录了 Mac Studio 经两根线接 PICO 互联扩展坞的现场结果：选 HDMI 时 Mac 枚举一块 3840×2160@30 物理屏 + 两块 4K90 互联虚拟屏；切 USB-C 后读到三块 3840×2160@90 虚拟屏、USB 以 10Gb/s 工作、未枚举原生 DP 显示器——与 B 站 UP 主「HDMI/USB-C 输入行为不同」的观察可互相印证。
5. **接线实践建议（从视频归纳）**：坞到 PC 的数据线尽量短、必须是数据线；坞到计算盒的聚合/视频线可 1–3m；DP 线优先 DP1.4 及以上；高负载场景给坞/计算盒插 PD 供电；勿遮挡坞与计算盒散热口；切换输入用实体键或说明书/客服路径。发布初期存在「客服说 DP 直连还没开」与 UP 已演示的矛盾（穷穷叶视频评论），说明灰度/固件/批次差异真实存在。

### 2.4 PC 互联与空间办公：需求被验证，缺口也被记录

- **多屏与跨端交互是 OS 6 最受好评的办公能力**：PICO 互联最多 3 块虚拟屏、可加虚拟显示器、自由排列；沈奕辰指出 OS 6 重构了光标跨屏逻辑——虚拟屏重排后鼠标方向与空间位置一致、跨屏拖窗适配，解决了 Windows 屏幕排列限制下「屏在右边却要向左滑」的老问题；键鼠无论接电脑还是头显都能跨端穿梭，沉浸模式下物理键盘被抠像出来（[BV16i1vzeEf3](https://www.bilibili.com/video/BV16i1vzeEf3)）。幽小荔演示左 GPT/中文档/右剪辑的三联工位与鼠标无边界穿越（[BV1e312znEML](https://www.bilibili.com/video/BV1e312znEML)）。
- **真实办公人群画像与场景**：宁宁酱（万小时 VR 办公、长视频 29:51）、皮卡丘（7000 小时 Quest Pro 办公、直播/交易/多屏）、评论区职业投资者（「看行情、交易软件、AI 客户端、研究报告，多屏是刚需……换酒店收拾便携屏很麻烦」，[BV15616zTE1o](https://www.bilibili.com/video/BV15616zTE1o) 热评 11 赞）、赤峰飞人（WPS/Office 侧载 Pad 版）、martinelee（企业 LBE/训练）。官方稿也点名兼容 WPS、飞书，PICO Smartype 折叠键盘带大触控板、20+ 手势与虚拟按键（[cnii](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)）；笔吧实测第三方蓝牙键盘+接收器鼠标可用、键盘抠像不限于官方键盘。
- **记录在案的办公痛点（即产品机会）**：
  1. PICO 互联远程仅限可互通 IP、无公网/NAT 穿透（宁宁酱）——与本仓库四层无线持久化（tailcat WireGuard + ssh -R）解决的问题完全同构；
  2. 互联虚拟屏密集小字闪烁（软件可修，原生应用不闪）；
  3. 手追与 SteamVR 系统 UI 未打通、手骨追踪精度弱于 Quest Pro（皮卡丘）；
  4. PICO 互联无线延迟/手感略逊 VD（皮卡丘），HDR 过曝需补丁（Lousik/战地六案例）；
  5. 全黑环境追踪抖动（小白）、蓝牙受金属主机遮挡（宁宁）；
  6. 健康风险：波波茶视频热评有 PICO 4 Ultra 全天办公后确诊干眼症、因忘记眨眼而停用的个人经验【评论】——长时间办公需要时长/眨眼/休息提醒。

### 2.5 技巧、教程与创作者工具链

- **VRChat 面捕/全身**：官方路径（PICO 互联「表情模拟→兼容 VRCFT」+ Steam VRCFaceTracking + PICO Space Pro FTT 模块）已由洛奈做成保姆级教程（[BV173krzNENy](https://www.bilibili.com/video/BV173krzNENy)）；PICO 体感追踪器最多 5 点+自动视觉校准（映像同好会）；SlimeVR 可作为替代但便利性差（洛奈）；极客湾之外，世界空灵的技术分析指出摄像头共用/角度的硬件上限。
- **看 B 站/观影**：AOLEI 播放器 Pro + PiliPlus 是当前 B 站 VR 观影的事实方案（Ao_Lei 本人视频 [BV1cUkCzUEW4](https://www.bilibili.com/video/BV1cUkCzUEW4)；世界空灵适配推荐 [BV1QRkqzEEyH](https://www.bilibili.com/video/BV1QRkqzEEyH)），能力含 B 站播放、弹幕空间化（浮出/环绕）、2D→3D 强度调节、多影院环境/氛围光、夸克网盘、模拟器 OS6 可用；付费 Pro 部分功能 5B 币粉丝专属。系统侧 PICO TV/自带播放器支持本地与 NAS、Dolby Vision/HDR10、2D→3D 边看边转（黑毛、老白、潮玩均确认），但**浏览器与第三方 App 内的 2D→3D 不可用**（老白、Paanndaa）。
- **新手内容入口**：官方[开箱指南](https://www.bilibili.com/video/BV1ynkyzREdh)、世界空灵[必玩免费应用](https://www.bilibili.com/video/BV1Wdk6zLEfL)与[Vibe Lab 推荐](https://www.bilibili.com/video/BV1Sfkqz1ERC)、VR胖大海[开箱指南](https://www.bilibili.com/video/BV1ynkyzREdh)（注：该 BV 统计归属 PICO-VR官方）等；大量「不知道下载什么」的评论说明新手引导与应用发现仍是短板。
- **开发者生态信号**：极客湾 CyberDeck（Kotlin + PICO Spatial SDK + PICO-CLI）是头部创作者亲自下场做空间应用的标杆（[BV1KJkvzvEfP](https://www.bilibili.com/video/BV1KJkvzvEfP)）；XR老关的 Vibe Lab 上线案例证明「单人 + Agent + 生成式 3D/素材」可在两个月内完成 MR 游戏；笔吧实机视频提到 PICO 内置应用大赛与奖金（[BV1Rp1CzLEeb](https://www.bilibili.com/video/BV1Rp1CzLEeb)，统计归属 VR胖大海）；unity菌作为上架过 PICO 商店游戏的 Unity 开发者给出定位精度实测与 Spatial Editor 等工具提及。

### 2.6 吐槽、风险与商业化信号

- **价格与促销机制**：¥15,999/¥17,499 定价；12/2–12/6 每天前 1000 台 ¥13,499（256G）+ ¥888 礼包（手柄、佩戴组件、应用）【官方稿】；DanFang 评论补充京东自营链接与磁吸镜片传送门、优惠 12-06 结束；科技美学标题称「10 秒售罄」【媒体标题，未见官方销量数字】；评论区普遍质疑「1w5 设备需求量这么大还得抢首发」（皮卡丘视频热评 15 赞）与「大部分是牛和商单」。
- **配件与包装争议**：汤姆、沈奕辰均提到手柄需另购/未附赠（与首发礼包含手柄的官方口径并存——差异可能在首发促销 SKU 与常规包装）；官方蔡司磁吸镜片京东有专用商品页（[京东 10238802000353](https://item.m.jd.com/product/10238802000353.html)，支持度数定制，价格动态加载未取到；观众评论称 599 元）；PICO Smartype 键盘为单独配件（宁宁酱称「这个要单独购买，但真的好用」）。
- **商单与内容信任**：多条视频带京东联盟/回收广告/粉丝充电（汤姆的京东红包口令、VR胖大海实机视频的二手回收赞助、Ao_Lei 的 5B 币 Pro）；观众对「大商单讲得浅」已有明确逆反，硬核参数/实测向 UP 的评论互动质量更高（老邓视频 618 评论、大神 847 评论、Lousik 490 评论）。
- **行业情绪**：波波茶、martinelee、黑毛（引用彭博称苹果暂停下一代 Vision Pro）、洛奈（「看完评测再看自己的 Steam Frame 越看越气」）等内容共同指向「2026 年 MR 行业回暖、PICO Space Pro 是强心剂」的叙事；同时小派（Pimax）在多条视频评论区被反复「处刑」（老邓视频高赞「小派是谁啊真不熟」26 赞、DanFang 评论「小派直接倒闭吧」），反映 PCVR 老用户对 DP 直连新机的迁移预期。

---

## 三、来源表（标题 | URL | 日期 | 要点）

| # | 标题 | URL | 日期 | 要点 |
|--:| :--- | :--- | :--- | :--- |
| 1 | PICO 发布全新MR旗舰产品PICO Space Pro 构建全新空间智能体验（人民邮电报/中国信息产业网） | https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html | 2026-12-03 | 【官方稿】互联扩展坞 DP/HDMI/USB-C 三路输入一键切换、4K 空间大屏；900+ 一体机游戏应用；¥15,999/¥17,499；前五日每天 1000 台 ¥13,499 + ¥888 礼包；17 点全渠道开售；2027 海外；Smartype 键盘；PICO 互联 Win/Mac |
| 2 | 影视飓风《超越苹果的MR头显，会是它吗？PICO Space Pro上手》 | https://www.bilibili.com/video/BV1Sv1CzTEX6 | 2026-12-02 | 62.5 万播放；USB-C 相机监看；官方坞三路切换；DP 直连低延迟；DCS/战争雷霆 |
| 3 | 极客湾《PICO Space Pro上手体验：VR头显的终极答案？》 | https://www.bilibili.com/video/BV1KJkvzvEfP | 2026-12-02 | 39.9 万；双芯架构；自研 CyberDeck；PICO-CLI/Spatial SDK；定价机制 |
| 4 | 胜利文绉绉《头显本体264g，比AirPods Max还轻100g？》 | https://www.bilibili.com/video/BV1r31Cz9Eeu | 2026-12-02 | 30.0 万；轻量化与价格讨论 |
| 5 | 硬件茶谈《轻量化设计的 PICO Space Pro，能让 VR 不再吃灰吗？》 | https://www.bilibili.com/video/BV1GP1kzBE6X | 2026-12-02 | 27.7 万；佩戴/内容两大痛点；高收藏；热评价格梗 |
| 6 | VR胖大海《PICO Space Pro首发实测！体验如何？》 | https://www.bilibili.com/video/BV1wk1Dz2ESh | 2026-12-02 | 17.0 万；综合长测 |
| 7 | 李大锤同学《PICO Space Pro 超详细体验！》 | https://www.bilibili.com/video/BV1YK1kzMExH | 2026-12-02 | 16.1 万；细节体验/串流/发热 |
| 8 | 小白测评《治好了VR最大的痛点？PICO Space Pro体验》 | https://www.bilibili.com/video/BV1eA1kzgESG | 2026-12-02 | 9.7 万；重量/续航/全黑抖动 |
| 9 | 笔吧评测室《我也要创作吗？PICO Space Pro给了我造梦的能力？》 | https://www.bilibili.com/video/BV15Y1izxEHD | 2026-12-02 | 8.8 万；人工字幕；dock 多设备切换；缺点清单 |
| 10 | 潮玩VR《【全球首发】PICO Space Pro 完整体验：AI 真的改变 VR 了？》 | https://www.bilibili.com/video/BV1Wg1ezYEuf | 2026-12-02 | 7.7 万；Wi-Fi7 串流；DP 4K90 众测；扩展坞 PS5 4K 透传/双供电 |
| 11 | 科技美学《10 秒售罄！国产MR头显站起来了｜详细体验》 | https://www.bilibili.com/video/BV17DkrzBEfH | 2026-12-03 | 7.6 万；Wi-Fi7 码率实测 220/300Mbps；售罄标题 |
| 12 | 大神评测室《真正的全能型VR？PICO Space Pro深度评测！》 | https://www.bilibili.com/video/BV1ci1vzvEH1 | 2026-12-02 | 6.2 万；300Mbps HEVC 延迟 22ms；解码对比；DP IN |
| 13 | 朴雨夏树《PICO新头显264g！戴5小时不压脸》 | https://www.bilibili.com/video/BV15y1kzGENA | 2026-12-02 | 6.05 万；长时佩戴 |
| 14 | 黑毛警长008《VR的十字路口：PICO Space Pro深度解析》 | https://www.bilibili.com/video/BV13m16zaEsw | 2026-12-02 | 5.56 万；光纤/散热/续航/VST/Seedance/4DGS/办公 App |
| 15 | 幽小荔《首发评测｜"中体西用"最成功的一集》 | https://www.bilibili.com/video/BV1e312znEML | 2026-12-02 | 4.4 万；三屏办公；无线串流射击；DP 坞；定价 |
| 16 | 无双评测_Charles《硬件全面升级，国产VR头显新标杆？》 | https://www.bilibili.com/video/BV1Gm1kzgEwx | 2026-12-02 | 3.1 万；月余长测；光纤线焊死不可换 |
| 17 | PICO-VR官方《PICO Space Pro｜开启全新空间体验》 | https://www.bilibili.com/video/BV1Ry1kzGE7U | 2026-12-02 | 3.1 万；官方品牌片 |
| 18 | 老白养眼《提前用了半年，新鲜劲过了还香吗？》 | https://www.bilibili.com/video/BV1viyRzGENp | 2026-12-02 | 2.38 万；五个月长测；MURA/2D转3D 限制/续航/DP 外设传闻 |
| 19 | DanFang玩VR 深度评测①静态赏析 | https://www.bilibili.com/video/BV1TT14zpEm6 | 2026-12-02 | 1.89 万；静态/佩戴/屏幕 |
| 20 | DanFang玩VR 深度评测②硬件参数篇+游戏佬的福音 | https://www.bilibili.com/video/BV1Cj14zLEMj | 2026-12-02 | 5,836；规格表；探针分辨率；600/1000/400 码率；三模式 |
| 21 | DanFang玩VR 深度评测③黑科技探索篇 | https://www.bilibili.com/video/BV1Xc1bzPENa | 2026-12-02 | 4,536；DP 直连与原生 App 同屏 |
| 22 | DanFang玩VR《抢先体验｜DCS 混合现实座舱》 | https://www.bilibili.com/video/BV12csw62Ean | 2026-11-16 | 1.85 万；AeriPane 软件；DCS MR |
| 23 | 老邓玩数码《带DP直连的一体机 PICO Space Pro首发评测》 | https://www.bilibili.com/video/BV1xj16zXEwx | 2026-12-02 | 1.96 万；视力表/FOV；3D 打印坞；DP 模式；VD 适配；600/1000；抠像 |
| 24 | 烟橙w《完整配件FOV首发评测——DP 直连的完美体验！》 | https://www.bilibili.com/video/BV1jx1izcE2i | 2026-12-02 | 5,583；官方 DP 盒接线全流程；FOV 实测；手柄电池吐槽 |
| 25 | LousikAEy《空间计算机？更是综合最强VR游戏机》 | https://www.bilibili.com/video/BV1nH1BzrEM4 | 2026-12-02 | 1.24 万；1950Mbps 实验；DP1.4+DSC；延迟/色阶；9.6 分 |
| 26 | 映像同好会《舒适 配置 DP IN我全都要！硬件测评》 | https://www.bilibili.com/video/BV1LW1Cz1EpA | 2026-12-02 | 2,358；坞三路输入+供电；C-to-C 直连；三屏/跨端；非商单内测 |
| 27 | 擅长上上下下の宁宁酱《VR办公上万小时…认识PICO Space Pro》 | https://www.bilibili.com/video/BV15616zTE1o | 2026-12-02 | 1.09 万；办公实践；互联无公网穿透；小字闪烁；蓝牙/金属 |
| 28 | 皮卡丘Lv10《vr办公7000小时，Quest Pro和PSP对比》 | https://www.bilibili.com/video/BV1H1kCzSES6 | 2026-12-03 | 9,039；佩戴/手追 SteamVR 缺口/互联比 VD 慢 |
| 29 | martinelee《PICO Space Pro Enterprise深度体验：用了5个月》 | https://www.bilibili.com/video/BV11B1rz4EUT | 2026-12-02 | 2,415；企业版 ¥24,999；LBE/训练；DP 明年初评论更新 |
| 30 | 洛奈Hayes《VRChat玩家首发测评》 | https://www.bilibili.com/video/BV1cvkvzsEcG | 2026-12-02 | 4,168；VRC/面捕/全身/VST |
| 31 | 洛奈Hayes《VRChat开启面捕教学及最新版FT包下载》 | https://www.bilibili.com/video/BV173krzNENy | 2026-12-03 | 907；VRCFT+PSP FTT 模块路径 |
| 32 | 世界空灵《pico space pro面捕效果如何？vrchat效果及技术分析》 | https://www.bilibili.com/video/BV14Rkkz9EYS | 2026-12-03 | 955；面捕摄像头角度妥协 |
| 33 | 世界空灵《pico space pro隐藏选项》 | https://www.bilibili.com/video/BV1VR1vzpENK | 2026-12-02 | 2,860；镜片/延保/眼动 |
| 34 | 赤峰飞人乔尔特《生产力实测｜键鼠+WPS》 | https://www.bilibili.com/video/BV1CWkyzXEt3 | 2026-12-03 | 1,332；第三方键盘抠像；WPS Pad 侧载 |
| 35 | 波波茶VR《玩家吐槽新品太贵？为什么不是PICO5？》 | https://www.bilibili.com/video/BV1PN1RztEUS | 2026-12-01 | 7,636；价格/游戏荒/国服政策/办公健康评论 |
| 36 | 亦心丶EX《为什么我没买pico space pro》 | https://www.bilibili.com/video/BV1wFkrzCEAL | 2026-12-03 | 8,421；价格决策/发布会吐槽/PC 升级替代 |
| 37 | Paanndaa《真实体验分享…AI一句话做视频狂烧Token？》 | https://www.bilibili.com/video/BV1xBkCzsEsi | 2026-12-03 | 1,932；线下体验；Token 成本；2D转3D 边界 |
| 38 | 好玩的unity菌《言出法随！Pico Space Pro开测！》 | https://www.bilibili.com/video/BV1Tuk6zmEKU | 2026-12-03 | 2,160；定位过程/结果偏移测试；开发者视角 |
| 39 | 彪_-《一键解除150Mbps码率上限，H.265/AV1直接拉满》 | https://www.bilibili.com/video/BV1u818zPEvg | 2026-11-27 | 914；PicoStreamingSet 工具与码率/解码建议 |
| 40 | 彪_-《PICO串流救星！修复麦克风延迟…》 | https://www.bilibili.com/video/BV1Mh1TzNEr4 | 2026-11-28 | 313；麦克风延迟修复；GitHub 链接 |
| 41 | PicoStreamingSet 代码仓库（视频简介给出） | https://github.com/LRB1230/PicoStreamingSet | 2026-11（视频） | 2026-12-04 调研时 GitHub API/gh 返回 404，仓库可能改名/删除/转私有，待核实 |
| 42 | StellarCal《买不到满意的拓展坞？那就自己造一个！》 | https://www.bilibili.com/video/BV18m17zPEfV | 2026-11-26 | 3,033；开源 SuperHUB 坞（立创开源链接见视频简介） |
| 43 | 阿西西的日常《StarCore × 月光/星光，远程功能再升级》 | https://www.bilibili.com/video/BV1oP1vzxEoN | 2026-12-01 | 10,547；第三方串流工具链 |
| 44 | 管管在台灣《PICO最新有線1000碼率對比無線串流300》 | https://www.bilibili.com/video/BV15T421a7z2 | 2024-06-21 | 10,893；1000/300 码率历史基线 |
| 45 | 沈奕辰《最高1000Mbps！PICO互联这下能打败VD了吗？》 | https://www.bilibili.com/video/BV1ky411z7Aq | 2024-06-24 | 51,500；1000Mbps 里程碑 |
| 46 | 夜空was《PICO互联1000码流很清楚，但代价是帧数和延迟》 | https://www.bilibili.com/video/BV1Gx4y1W73n | 2024-05-16 | 9,603；高码率 trade-off |
| 47 | XR老关《我的第一款MR游戏〈平面事务局〉上线Pico Space Pro了！》 | https://www.bilibili.com/video/BV1Tik1zeEy6 | 2026-12-04（00:39 发布） | 51（新发布快照；核查时 67）；vibe coding 两月；Vibe Lab 上线；VP 版开发中 |
| 48 | Ao_Lei《AOLEI播放器Pro易用性再次跃升！》 | https://www.bilibili.com/video/BV1cUkCzUEW4 | 2026-12-03 | 889；AOLEI+PiliPlus 看 B 站 |
| 49 | 世界空灵《pico space pro看b站最强神器推荐！》 | https://www.bilibili.com/video/BV1QRkqzEEyH | 2026-12-03 | 4,233；AOLEI 适配/弹幕/2D转3D/影院 |
| 50 | 世界空灵《Pico Space Pro 刚拿到手，不知道下载什么可以试试这个》 | https://www.bilibili.com/video/BV1Sfkqz1ERC | 2026-12-03 | 5,131；Vibe Lab 创意小游戏推荐 |
| 51 | 淬月星辉《PICO Space MR游戏-MateSoul 实机演示》 | https://www.bilibili.com/video/BV1DPkkzZEUK | 2026-12-03 | 641；AI MR 陪伴游戏 |
| 52 | 木耳他大爷《Pico Space Pro原生空间应用【Glow】》 | https://www.bilibili.com/video/BV1fGkCzGEHB | 2026-12-03 | 88；Volume/全沉浸切换 |
| 53 | 汤姆爱数码《把字幕变清楚了，玩体感游戏却未必值得换》 | https://www.bilibili.com/video/BV1vYk6zcEXq | 2026-12-03 | 841；冷静取舍/手柄另购/续航 |
| 54 | PICO-VR官方《PICO Space Pro 新品发布会回放》 | https://www.bilibili.com/video/BV1d9krzvEfB | 2026-12-03（回放上传；发布会为 12-02） | 3,277；94 分钟官方回放（接口时长 94:06） |
| 55 | （原标注为）PICO 官方商城 PICO 互联扩展坞商品页（spu_id=7220354025936404535） | https://mall.picoxr.com/cn/pc/product/pico?spu_id=7220354025936404535&channel=OfficalWebsite | 复核于 2026-12-04 | **链接内容与标注不符**：商城 SSR 数据显示该 spu 为「PICO 4 Pro 8+512G 主机版」（¥3,799、stock=0），不是扩展坞；扩展坞商城 SKU/价格**未能核实**，本链接不得作为坞商品页引用 |
| 56 | 京东 蔡司（ZEISS）磁吸近视镜片 PICO Space Pro 专用 | https://item.m.jd.com/product/10238802000353.html | 访问于 2026-12-04 | 商品存在、支持度数定制；价格动态加载未获取 |
| 57 | PICO 互联官网 | https://www.picoxr.com/cn/software/pico-connect | 访问于 2026-12-04 | 官方串流软件与规格入口 |
| 58 | PassthroughForge（DCS/MSFS MR 透视工具，AeriPane 同类参照） | https://www.passthroughforge.com/ | 访问于 2026-12-04 | 海外 DCS 混合现实座舱工具生态 |

> 数据接口与方法来源：B 站公开视频统计接口 `https://api.bilibili.com/x/web-interface/view?bvid=<BV>`、搜索页 `https://search.bilibili.com/all?keyword=...`（SSR 内嵌结果）、视频 AI 字幕（经公开视频页字幕轨）。所有播放量为 2026-12-04 快照。

---

## 四、可落地的点子（按价值排序，写清做法与所需能力）

### 点子 1（S，最快见效）：给 pico-space-pro-kit CLI 增加 `spacepro stream-doctor` 串流/坞/码率一键诊断

- **做法**：新增子命令，通过 adb 只读采集并输出一份「B 站 UP 主实测基线对照报告」：① 头显 Wi-Fi 链路（`dumpsys wifi`/`ip` 取频段、频宽、RSSI、链接速率，识别 5GHz/160MHz vs 6GHz/Wi-Fi7）；② PICO Connect 版本与编码/码率设置（H.264/HEVC/AV1、滑块档位）；③ DP 输入通路状态（`DP_IN0/DP_IN1`、`dumpsys display` 模式、坞连接事件）；④ 网络可达性（PC 与头显同网段/能否互通，直接判定宁宁酱遇到的「互联无 NAT 穿透」场景）；⑤ 输出推荐档位：均衡档 HEVC 300Mbps（对应大神实测 22ms 延迟）、画质档 H.264 600 无线/1000 有线、实验档 1950（明确风险：需第三方补丁、可能违反客户端稳定性预期、解码/发热风险）；⑥ 生成可分享的测评数据卡（JSON/Markdown），供 UP 主与用户晒图。
- **所需能力**：Go CLI 扩展（仓库已有 64 工具 MCP 框架与 `spacepro-probe.sh`/`spacepro-openxr-probe.sh`）、adb 只读解析、Wi-Fi/显示 dumpsys 字段适配、文档撰写。**不修改官方客户端、不分发破解二进制**，只做诊断与设置指引。
- **依据**：[BV1ci1vzvEH1](https://www.bilibili.com/video/BV1ci1vzvEH1)、[BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4)、[BV17DkrzBEfH](https://www.bilibili.com/video/BV17DkrzBEfH)、[BV15616zTE1o](https://www.bilibili.com/video/BV15616zTE1o)。
- **目标项目**：pico-space-pro-kit CLI / MCP。

### 点子 2（S）：把「PICO 互联远程无公网穿透」做成一键虚拟局域网办公模式 + B 站教程

- **做法**：利用仓库已验证的四层无线桥接（tailcat WireGuard 零 VpnService 回环 + `spacepro-sshd`），新增 `spacepro remote-office` 引导：在 PC 与头显间建立同一 WireGuard 虚拟网（或指引 Tailscale/ZeroTier），让 PICO Connect 在「IP 可互通」条件下跨网连接；附带校园大内网（10 段）场景的拓扑说明与验证脚本（ping/端口/互联发现）。同步产出一支 5–8 分钟 B 站教程（标题对标「PICO Space Pro 远程办公/跨网串流」），评论区承接宁宁酱/皮卡丘类需求。
- **所需能力**：已有 tailcat/ssh 底座与 `bootstrap-wireless-kit.sh`；补一个场景化脚本、网络验证与视频脚本/录制（可用头显录屏+CLI 输出）。
- **依据**：宁宁酱明确痛点 [BV15616zTE1o](https://www.bilibili.com/video/BV15616zTE1o)；仓库 [docs/WIRELESS_AND_NETWORKING.md](../../WIRELESS_AND_NETWORKING.md) 四层架构。
- **目标项目**：pico-space-pro-kit + NetSight MR（网络扫描/拓扑可视化）。

### 点子 3（M）：开源维护「PICO Space Pro VRCFT 面捕模块 + 一键安装器」

- **做法**：洛奈教程中的 `PICO Space Pro FTT 1.0.0` 模块由 UP 主简介分发、官方模块库当时未上架，存在链接失效/安全/停更风险。可在 kit 生态下建 `pico-space-pro-vrcft`（README 索引中已出现该名）：实现/打包 VRCFaceTracking 模块，对接 PICO Connect「表情模拟兼容 VRCFT」通路；提供 `spacepro vrcft setup` 自动检测 PICO Connect 版本、引导切换兼容模式、安装 VRCFT 与模块、输出「面捕不加载」排查清单（C 盘路径、重启顺序、模块勾选）；文档中诚实说明摄像头朝下/与手追共用导致的表情上限，并提供校准/表情映射建议。
- **所需能力**：C#/.NET（VRCFT 模块 SDK）或对现有模块的逆向适配验证、adb/文件推送、Windows 端脚本、VRChat 社区运营。
- **依据**：[BV173krzNENy](https://www.bilibili.com/video/BV173krzNENy)、[BV14Rkkz9EYS](https://www.bilibili.com/video/BV14Rkkz9EYS)、[BV1cvkvzsEcG](https://www.bilibili.com/video/BV1cvkvzsEcG)。
- **目标项目**：pico-space-pro-kit 新 companion 仓库 + CLI 子命令。

### 点子 4（M/L）：做开源的「B 站空间观影 + 弹幕 + 2D→3D」客户端，差异化对接 HoloVoice

- **做法**：AOLEI+PiliPlus 已验证需求但闭源/部分付费、且依赖第三方 B 站客户端。可做一个开源 Android/WebSpatial 客户端：B 站搜索/播放（走公开 API 与 PiliPlus 类开源实现）、弹幕空间化（浮出/环绕/锚定屏幕）、可调 2D→3D 深度、影院/透视氛围环境、本地与网盘源、播放历史；与 HoloVoice 的 3D 锚定双语字幕联动（看外语片/直播时字幕锚定在屏幕或空间中），与 GazeDrop 做「看到好片一键投给同空间好友/传片段」。先以 WebSpatial/安卓 APK 侧载验证，再投 PICO 商店/Vibe Lab 与「Build with AI」赛事。
- **所需能力**：Android/Kotlin 或 WebSpatial（仓库已有 WebSpatial M138/Spatial Compose 经验）、B 站 API 合规使用、弹幕解析、着色器 2D→3D、空间 UI（过 spatial-lint 30 条规则）。
- **依据**：[BV1cUkCzUEW4](https://www.bilibili.com/video/BV1cUkCzUEW4)、[BV1QRkqzEEyH](https://www.bilibili.com/video/BV1QRkqzEEyH)、[BV1Sfkqz1ERC](https://www.bilibili.com/video/BV1Sfkqz1ERC)；HoloVoice 项目定位见仓库 README。
- **目标项目**：新空间客户端 + HoloVoice XR + GazeDrop XR。

### 点子 5（M）：NetSight 扩展「多信号源空间控制台」——把坞的三路输入与 DP_IN 变成可管理的 MR 面板

- **做法**：利用头显 `DP_IN0/DP_IN1` 通路与官方坞三路输入，在 NetSight MR 中做一个信号源面板：列出 PC/PS5/Switch/相机/采集卡信号、当前输入、分辨率/刷新率、切换动作（配合坞实体键或 Intent）、设备在线状态；面向两类高价值场景——影视/直播监看（影视飓风焦点员场景、多机位）与模拟器/主机玩家（潮玩 PS5 4K 透传、DanFang DCS 座舱）。进一步可把 NetSight 的 LAN 扫描与「哪台 PC 在跑 SteamVR/串流」结合，一键切换串流/DP。
- **所需能力**：Android 系统 API/DisplayManager 只读、DP 输入 HAL 探索（仓库 BUILTIN_TOOLS 已记录虚流节点）、NetSight 现有 MR 面板框架、与坞交互的实测。
- **依据**：[BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6)、[BV1Wg1ezYEuf](https://www.bilibili.com/video/BV1Wg1ezYEuf)、[BV1jx1izcE2i](https://www.bilibili.com/video/BV1jx1izcE2i)、仓库 [docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md](../../BUILTIN_TOOLS_AND_ARCHITECTURE.md)。
- **目标项目**：NetSight MR。

### 点子 6（M）：「空间工位」配置器 + OpenLark/Persona/Buffin 办公客户端的多屏与健康增强

- **做法**：做一个办公场景预设/配置工具：3 屏布局模板（行情/文档/会议）、虚拟显示器分辨率、键鼠跨端与键盘抠像指引、WPS/飞书/OpenLark 会议窗口布局、HDR 过曝与小字闪烁的规避设置；在 OpenLark 客户端中强化飞书会议/文档的空间窗口与字幕（联动 HoloVoice）；Persona/Buffin 加入「长时间佩戴提醒 + 眨眼/休息」（针对干眼症评论）与办公专注模式。配合 B 站办公 UP（宁宁酱、皮卡丘、赤峰飞人）做实测合作。
- **所需能力**：PICO 互联/多屏能力调研、Android 窗口管理、OpenLark 本地数据接入（只读优先）、空间 UI、健康提醒服务。
- **依据**：[BV15616zTE1o](https://www.bilibili.com/video/BV15616zTE1o)、[BV1H1kCzSES6](https://www.bilibili.com/video/BV1H1kCzSES6)、[BV1CWkyzXEt3](https://www.bilibili.com/video/BV1CWkyzXEt3)、[BV16i1vzeEf3](https://www.bilibili.com/video/BV16i1vzeEf3)、[BV1PN1RztEUS](https://www.bilibili.com/video/BV1PN1RztEUS) 热评。
- **目标项目**：OpenLark / Persona / Buffin 头显客户端 + kit。

### 点子 7（M）：Vibe Lab 空间小游戏矩阵 + 参赛 + B 站开发日志系列

- **做法**：复刻 XR老关路径（Agent 写码 + 生成式 3D/素材 + Blender 优化），把 Neon Coaster 等现有 WebXR/MR 作品改造为 Vibe Lab 小程序形态（短会话、手势/手柄双支持、房间扫描 MR），优先做 B 站已验证的品类：MR 房间炮台/城堡防守、牵线木偶对战、轻量坦克联机、MR 过山车/座舱（Neon Coaster 天然契合 DanFang DCS/座舱热度）。同步报名 PICO Space Program 2026 与全球 Build with AI 赛事（仓库 [docs/CONTESTS_AND_AWARDS.md](../../CONTESTS_AND_AWARDS.md) 已有路线），并在 B 站发「一个人 + Agent 做 MR 游戏上线 Vibe Lab」开发日志，对标 XR老关/unity菌的内容形态引流。
- **所需能力**：Unity/WebSpatial/Spatial SDK、Vibe Lab 上架流程、AI 资产生成管线、B 站内容运营。
- **依据**：[BV1Tik1zeEy6](https://www.bilibili.com/video/BV1Tik1zeEy6)、[BV1Sfkqz1ERC](https://www.bilibili.com/video/BV1Sfkqz1ERC)、[BV1Tuk6zmEKU](https://www.bilibili.com/video/BV1Tuk6zmEKU)、[BV1Rp1CzLEeb](https://www.bilibili.com/video/BV1Rp1CzLEeb)（大赛奖金提及）。
- **目标项目**：Neon Coaster XR + 空间小游戏矩阵。

### 点子 8（S）：把本次 B 站普查脚本产品化为 `bili-sweep` 持续情报工具

- **做法**：将本次用的 WBI/搜索 SSR 解析、批量统计、字幕下载、热评抓取脚本整理为 kit 的 `tools/bili-sweep`（或独立 CLI）：关键词矩阵配置、BV 去重、播放/互动快照、字幕归档、UP 主更新监控、周报 Markdown 生成；用于持续跟踪 Space Pro 测评/教程/吐槽、发现高互动未满足需求、监测竞品（小派/XREAL/Quest）内容与对接 UP 主。注意仅做只读公开数据采集、控制频率、遵守平台条款。
- **所需能力**：Python/Go、B 站接口与 WBI 签名、数据存储与报告模板（本次脚本在 /tmp 调研目录，可产品化）。
- **依据**：本次调研全过程；任务要求的深度多 Agent 情报闭环。
- **目标项目**：pico-space-pro-kit 工具链 / 研究流水线。

### 点子 9（S）：面向硬核 UP 的「一键实测数据卡」合作计划

- **做法**：把 `spacepro probe`/`stream-doctor`/OpenXR 探针输出做成 UP 主友好的测评数据卡（芯片平台、显示模式、PPD/FOV、码率/延迟、DP 通路、网络），免费提供给老邓、DanFang、Lousik、烟橙、映像同好会、世界空灵、洛奈、彪_- 等中腰部硬核创作者，换取真机实测反馈与署名/链接；相比头部商单，这批 UP 的内容信任度与实操深度更高（老邓视频热评已证明观众用脚投票）。
- **所需能力**：数据卡模板、CLI JSON 输出、社区沟通。
- **目标项目**：pico-space-pro-kit 生态/分发。

---

## 五、对现有项目的启示

- **pico-space-pro-kit CLI（含 64 工具 MCP）**：
  - 新增 `stream-doctor`（点子 1）与 `vrcft setup`（点子 3）两个高需求子命令，把 B 站实测基线固化为可执行检查；
  - 现有 `spacepro-audio-doctor`（macOS CoreAudio 护麦）与社区 PicoStreamingMicrophoneKeeper 索引，正好对应彪_- 视频的「PICO 互联麦克风延迟累积」痛点，可在 Space Pro 新互联上复验并补充 Windows 侧麦克风/切世界延迟的诊断指引；
  - 四层无线桥接（tailcat/sshd）应在文档中明确标注「解决 PICO Connect 无公网/NAT 穿透」这一 B 站办公用户实测痛点（宁宁酱案例），并补跨网办公拓扑；
  - `spatial-lint` 30 条规则可新增交互适配检查项：安卓手机版 App 的手势方向（抖音横滑 vs 竖滑习惯）、扫码登录流程、多窗口堆叠选择成本、全黑环境追踪稳定性提示、第三方键盘抠像兼容性；
  - 文档侧建议新增一份《B 站实测设置基线》（码率/编码/网络/DP 模式/坞接线），与本报告交叉引用，避免仓库现有「DP 推进适配中」的表述停留在 12-03 口径——B 站 12-02 已有大量可用演示，但需标注固件/灰度差异。
- **GazeDrop XR**：影视飓风与老白都把「跨设备传文件/上下文」列为系统短板；Lousik 提到 PICO 互联下键鼠跨端与「理论上文件可在两系统流转」。GazeDrop 的凝视锁定投递应与 PICO 互联剪贴板/虚拟屏场景结合（例如在 DP/串流桌面与头显原生窗口之间投递文件与 Agent 上下文胶囊），并把 B 站硬核 UP/VR 办公群作为种子渠道；「本视频所有收益用于买 Pico Space Pro」类 UGC（[BV1CxkyzHEau](https://www.bilibili.com/video/BV1CxkyzHEau)）说明社区有强烈的设备共创情绪，适合早期用户运营。
- **HoloVoice XR**：汤姆指出新屏让字幕笔画显著更清晰，HoloVoice 的 3D 锚定双语字幕可直接受益于 3840×3552 面板；建议增加「B 站/串流/DP 画面字幕叠加」模式与办公会议（OpenLark）场景，并利用 HoloVoice 离线 ARM64 能力与 Space Pro 端侧 AI 叙事呼应；面捕/语音社区（洛奈、世界空灵）是联动对象。
- **NetSight MR**：DP_IN 多路信号 + 坞三路切换 + LAN 扫描可合并为「空间信号与网络控制台」（点子 5）；其 Kiroshi 扫描器定位与宁宁/皮卡丘的网络/蓝牙摆放问题、kit 的网络层天然互补。
- **Neon Coaster XR / 空间小游戏**：Vibe Lab 的免费小游戏热度（木偶/坦克/城堡）与 XR老关案例证明轻量 MR 小游戏在 B 站有传播力；Neon Coaster 应优先做 Vibe Lab 打包、手势+手柄双操作、房间扫描 MR 模式，并拍开发日志；DanFang DCS/AeriPane/PassthroughForge 提示「载具座舱 + 真实操控外设透视」是高粘性细分，可考虑 Neon Coaster 的座舱 MR 变体。
- **Persona / Buffin / OpenLark 客户端**：MateSoul、AI 猫娘、Kre 魔王「女儿」、豆包助手视频（[BV199kzzoEaF](https://www.bilibili.com/video/BV199kzzoEaF) 5,942 播放、[BV1QukyzAEKm](https://www.bilibili.com/video/BV1QukyzAEKm)）验证 AI 陪伴/角色是 B 站高互动题材；Persona/Buffin 应差异化主打「真实房间几何感知 + 复杂指令 + IK 交互 + 长期记忆」（对标 MateSoul 简介能力），并注意 Token 成本吐槽（Paanndaa）——优先端侧/自有模型与额度设计；OpenLark 客户端应锚定办公多屏/飞书会议/WPS 场景，加入健康提醒与跨端窗口布局。
- **内容与上架策略**：B 站是中文 XR 决策者的核心信息源，建议建立「测评 UP 分层清单」（头部商单看声量、中腰部硬核看细节、垂直 UP 看场景），在产品上架/比赛节点定向提供实测机与数据卡；官方大赛（PICO Space Program 2026、Vibe Lab、Build with AI）与 B 站开发日志/测评联动，形成「工具开源 → UP 实测 → 视频引流 → 商店/比赛转化」闭环。

---

## 六、待验证

1. **Wi-Fi 7 / 6GHz 专项实测空白**：未找到专门测试 Space Pro 在 6GHz 频段、160MHz 频宽、Wi-Fi 7 路由器下无线串流码率/延迟/稳定性的 B 站视频；Lousik 关于「6GHz 余量紧、优先 Wi-Fi 7」与 1950Mbps 的口述来自 AI 字幕，存在同音错字，需回看原片（[BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4)）或在自有零售机上用 `stream-doctor` 实测。
2. **官方互联扩展坞的价格、正式发售时间与完整规格**：商城商品页为 JS 渲染，本次未取得价格；潮玩 12-02 称「还没公开发售」，烟橙/老邓使用的是送测/早期盒或第三方三合一线；需在 PICO 商城/京东核实 SKU、售价、DP 版本（1.4/2.1）、DSC、最大分辨率刷新率与供电功率。
3. **DP-PCVR 直连的固件节奏与模式边界**：官方众测（PICO 论坛报名，潮玩引述）、martinelee 评论「明年年初」、老邓/烟橙/Lousik 12-02 已演示可用三者存在时间/灰度差异；需在零售量产机 + 最新 PICO Connect 上复验：DP 直连开关位置、SteamVR 优先 DP、单眼渲染目标（5600×5176 探针值）、4K@90 输入、HDR 过曝是否已修、与无线串流/原生 App 同屏的条件。
4. **码率上限的版本相关口径**：400（DanFang）/600（Lousik、官方无线 H.264 口径下 HEVC/AV1）/150（旧版 1.0.6.6 工具视频）/1950（第三方补丁实验）需在同一固件与同一 PC 配置下对照；第三方解限工具的安全性、条款风险与对续航/发热/解码延迟的影响需实测。
5. **PicoStreamingSet 仓库去向**：视频简介链接 `github.com/LRB1230/PicoStreamingSet` 在 2026-12-04 通过 `gh api` 与 GitHub API 均返回 404（未认证 API 另有速率限制提示），可能改名、删除或转私有；其 QQ 群与新版本（Lousik 预告的新互联 1950 解锁）需另行核实，报告不把该工具视为当前可下载的可靠依赖。
6. **包装与配件清单/价格**：首发 ¥13,499 套餐含 ¥888 礼包（手柄+佩戴组件+应用）为官方稿口径；汤姆/沈奕辰「手柄需另购/未附赠」可能指常规 SKU 或评测机；蔡司磁吸镜片价格（观众评论 ¥599）未从京东动态页证实；PICO Smartype 键盘售价未取得。
7. **销量口径**：「10 秒售罄」为科技美学视频标题/媒体表述，未找到 PICO 官方销量数据；「每天 1000 台×5 天」有限量机制有官方稿与多个 UP 交叉，但实际抢购/库存情况（亦心两次下单仍可下单）说明区域/渠道/时段差异。
8. **面捕模块与效果**：PICO Space Pro FTT 1.0.0 模块来自 UP 主简介而非官方模块库，其来源、签名、隐私与维护状态待查；官方面捕在不同模型/脸型上的效果差异（世界空灵 vs 洛奈评论）需更多样本。
9. **数据覆盖边界**：本次以 B 站搜索/公开接口/字幕/热评为主，匿名评论接口对部分视频仅返回约 3 条热评，未系统抓取楼中楼、弹幕全文（弹幕 XML 为压缩流）、直播回放与 UP 主粉丝群/私域；播放量为单日快照，发布初期排名与数据变化快；AI 字幕对专业名词（骁龙型号、面板厂、VRCFT、DP/DSC、软件名 AeriPane 等）可能误写，引用关键参数时已优先与官方稿/视频参数页交叉，仍建议在正式对外内容中回看原片时间点核对。

---

## 七、第二轮补充普查（2026-12-04 05:15 CST）：遗漏视频、数据刷新与待验证核销

> 本节是同一报告的第二次 sweep 增量，不重复第一至六节已收录内容。取证时间为 2026-12-04 04:52–05:15（北京时间），距首版快照（约 02:40–02:50）约 2.5 小时，且覆盖凌晨低流量时段；白天数据会继续快速变化。方法：对 43 组关键词（在首版 20 组基础上新增「6GHz」「WiFi7 路由器」「B3110」「手机互联」「码率」「延迟测试」「路由器设置」「12月4日」等）按发布时间排序抓取 B 站搜索 SSR 页，并用 WBI 签名搜索接口交叉；合并去重得到 **654 个 BV**（含搜索推荐位与历史/噪声视频），其中 **579 个未出现在首版引用的 82 个 BV 中**；对 579 个新候选 BV 全部调用 `/x/web-interface/view` 取权威统计（5 个为搜索页混入的非视频 ID，接口返回 -400），与首版 82 个 BV 的刷新结果合并后，筛出 2026-11-25 后发布且标题直接相关的 **188 支**；对首版未入表但已下载字幕的 5 支高价值视频精读全文/关键段，对 34 支新重点视频抓取热评与置顶。证据分级沿用首版：【官方】【媒体】【UP】【评论】；AI 字幕错字已在文中标注。

### 7.1 首版遗漏的高价值视频（新增信源）

下表按「信息密度 × 互动质量」排序；播放/赞/评为 05:00–05:15 接口快照。

| UP 主 | 视频 / BV | 发布 | 时长 | 播放 | 赞/评 | 第二轮新增的关键结论 |
| :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| 百里浪丶 | [这才是 AI 时代 VR 空间设备｜PICO Space Pro 深度实测](https://www.bilibili.com/video/BV1NS1izyEUd) `BV1NS1izyEUd` | 12-02 | 12:53 | 57,213 | 441 / 30 | 首版普查下载了字幕但未入表，本轮精读全文。以《微软模拟飞行 2024》全程头显飞行开场，按「戴不戴得住/清晰度/跟不跟手/像不像真/进不进得去/够不够聪明/能干什么/有没有内容」八维评测。复述并实测官方规格：双 1.35 英寸 Micro-OLED（其 AI 字幕误写为 "micro led"）、单眼 3840×3552、约 3875 PPI、中心 45.8 PPD；光纤 4.2mm/100Gbps/链路延迟 <10µs；Luna 协处理器透视延迟常规约 8ms、最暗约 10ms；54.32Wh、65W 快充约 75 分钟充满、沉浸使用约 2.5h；无线 H.264 最高 600Mbps、支持 Wi-Fi 7/6E（其口述「DP 直连 90Hz」被 AI 字幕写成 PD）。内容侧给出首版未记录的合作细节：Seedance Space 首发 3000+ 分钟、每日至少新增 1 小时，与**红果短剧头部创作者**共创 180° 沉浸短剧、与**《黑镜》（Black Mirror）签约**做沉浸视频；NAS 场景明确演示**绿联 NAS + 绿联云海报墙**（与 7.1 绿联官方号视频互证，疑似品牌共创）。还提到 PICO 做过两个轻量化原型：100g 眼镜形态因压力集中鼻梁/耳朵被否、260g 头显形态靠额头+后脑分担胜出【UP】 |
| Dannie_e | [又轻又好玩！苹果快来学学！【PICO Space Pro 首发体验】](https://www.bilibili.com/video/BV1ki1vzeEav) `BV1ki1vzeEav` | 12-02 | 14:51 | 48,883 | 224 / 61 | 头显区头部创作者（评论称「头显区视频质量 T0」）。置顶为 `b23.tv` 官方商城活动链接，PICO-VR 官方账号在评论区互动（「手工妮终于不用自己 DIY 头显配件了」），观众高赞评论「时隔多月，头显区 UP 终于接到活了」——是本轮可确认的**头部商单/共创样本**，其内容结论偏正面但实操细节密度低于中腰部硬核 UP【UP+评论】 |
| 钱韦德 | [什么叫你把电影院戴头上了？PICO Space Pro 体验](https://www.bilibili.com/video/BV1he1azuE8B) `BV1he1azuE8B` | 12-02 | 12:06 | 39,625 | 284 / 37 | 影院向体验；置顶链接文案完整复述价格机制（256G 原价 15999、12.2–12.6 每天前 1000 台到手 13499）。最高赞评论「省流：15999」27 赞；热评「有头有脸儿的硬件 UP 们在同一天做同一款头戴产品的评测，搞得我一时不知道改看谁的」8 赞——商单同题饱和的观众侧证据【评论】 |
| 顾与有双小长腿 | [这是今年让我"惊艳"的数码产品——PICO Space Pro](https://www.bilibili.com/video/BV1ZV1XzVEzD) `BV1ZV1XzVEzD` | 12-02 | 8:58 | 35,747 | 96 / 26 | 泛数码向正面体验，播放量进入新发现视频前列但评论互动低，代表「头部商单/泛测评」的声量层 |
| 我是阿皮啊- | [把 IMAX 影院戴在头上？PICO Space Pro 深度体验](https://www.bilibili.com/video/BV1HD1RzdE3o) `BV1HD1RzdE3o` | 12-02 | 13:33 | 30,099 | 185 / 57 | 私人影院场景长测，与钱韦德、Million赵（[BV1Rw1hz3EcS](https://www.bilibili.com/video/BV1Rw1hz3EcS)，23,150 播放）、Kevin 屏摄对比（[BV1Uv1rzbE8B](https://www.bilibili.com/video/BV1Uv1rzbE8B)，6,322 播放，Space Pro vs Vision Pro 观影屏摄）共同构成「观影第一场景」内容群 |
| 叫我杰克大王 | [PICO Space Pro 首发实测：VR 的下一个时代，真的来了](https://www.bilibili.com/video/BV1ey1kzGEc4) `BV1ey1kzGEc4` | 12-02 | 8:29 | 20,631 | 657 / 148（藏 591） | 赞藏比高；评论区把购机决策放进 Quest 4 推迟、Steam Frame 高价的行业背景：高赞长评回顾「等 Quest4→玩完 Q3 游戏出掉→Q4 推迟→Steam Frame 配置不咋地价格上天→PSP 心动但价格冷静」；「四倍的价格，2 倍的体验，坐等降价 1 万左右」13 赞/21 回复，反方「VP 一半价格、九成功能、还支持有线连接」10 赞【评论】 |
| 一大碗云吞 | [PICOSpacePro——VRChat 玩家真正追求的超级水桶机](https://www.bilibili.com/video/BV1Gq1izXEjb) `BV1Gq1izXEjb` | 12-02 | 9:00 | 15,845 | 282 / **367** | 本轮新发现中**评论密度最高**的硬核 VRChat 测评（同 UP 的 Sophina 面捕演示有 7.4 万播放）。UP 置顶声明「**已严肃自费购买**，这次真的挺不错的，我带头先冲了」（52 赞）。评论区是 DP 直连冲击 PCVR 老品牌的情绪现场：「一体机还有 DP 直连，小派还有活路吗」12 赞、UP 回复「是的，剑指小派」；「小派死了喵」23 赞，楼中楼称小派 9 月曾准备卖 1.8 万后紧急撤回压价【评论，未经证实】；66 赞高赞「省流：1.3 万，你可以用这钱去买一套 tk」，UP 回复「是可以，以前大家伙都是这么做的，但总会有人觉得没有一个完美无缺的头显……这次出来了一个最接近的」；另有评论算账「P4U+Paper 面捕套装+一套基站和这头显价格差不多」 |
| 会弹钢琴的疯疯 | [我目前最满意的 VR 设备！PICO Space Pro 详细体验](https://www.bilibili.com/video/BV17f1RznE6a) `BV17f1RznE6a` | 12-02 | 10:50 | 15,003 | 441 / 243 | 该 UP 的 XREAL 1 Pro+ 横评有 42.7 万播放（首版已列为噪声参照），本条是其 Space Pro 长测。热评出现本轮最值得注意的**隐私叙事**：「这个豆包是败笔。你看片，豆包也跟着看，太愧疚了」32 赞/9 回复，UP 本人互动；价格讨论中「普通国企牛马负担不起，过两年闲鱼见」27 赞，楼内争论万元设备保值率（「再保值后面也会降 20–30%」）【评论】 |
| 风一样的缘来如此 | [PICO Space Pro 沉浸空间，红果一秒入戏](https://www.bilibili.com/video/BV1gQ1kzqEAy) `BV1gQ1kzqEAy` | 12-02 | 26:39 | 12,942 | 98 / 83 | 首版未收的**最长章节式全功能体验之一**，UP 置顶时间轴可直接作为功能地图：00:00 硬件开箱 / 03:13 豆包演示 / 08:23 全新 PICO TV 3D 版抖音 / 10:58 Seedance Space 红果一秒入戏 / 16:10 PICO TV 电影沉浸场景 / 18:00 自带播放器实时转 3D / 20:57 Glow 小黄鱼演示 / 23:17 VibeLab 社区 / 26:02 体感追踪器支持 5 点。评论区围绕「红果/黄果」玩梗（35 赞），反映 AI 短剧内容在 B 站的传播钩子 |
| UGREEN 绿联（品牌官方号） | [把一整座私人影院戴在头上，到底有多爽？｜绿联 NAS × PICO Space Pro](https://www.bilibili.com/video/BV1tL1kzwEXC) `BV1tL1kzwEXC` | 12-02 | 2:35 | 10,055 | 70 / 13 | **配件/存储品牌已开始借新机做联合内容**：绿联官方号以 NAS 片库+Space Pro 巨幕为主题发短片；与百里浪视频中的绿联云演示、加勒比考斯 40TB NAS 视频（[BV1w819zHEUP](https://www.bilibili.com/video/BV1w819zHEUP)，5,611 播放/587 赞，赞播比约 10%，置顶官方链接，UP 称 Seedance「做了几个，非常快非常爽」）共同证明「NAS 3D 片库」是本轮观影场景的最强配套叙事之一 |
| LoadingVR 载入圈 | [许愿池式的硬件升级：PICO Space Pro 确实是 MR 全能水桶机！](https://www.bilibili.com/video/BV1pN1CzZEUe) `BV1pN1CzZEUe` | 12-02 | 19:14 | 4,251 | 150 / **211** | 首版已下载字幕但未入表，本轮精读全文，是**系统/AI/交互细节密度最高的新信源**（UP 称测过测试机与量产机）。增量事实见 7.3 |
| 石山TV | [PICO Space Pro 详细评测！全球最佳 MR 头显终于来了！五款 MR 一体机横评](https://www.bilibili.com/video/BV1F51CzQESs) `BV1F51CzQESs` | 12-02 | 15:07 | 3,900 | 130 / 133 | 五款 MR 横评（含 Vision Pro、三星等）；置顶促销口径「12.6 日前首发价减 2500，仅 13499（送手柄），每日限量 1000 台，零点京东或官网补货，**今日半小时内售罄**」并附 `b23.tv/mall` 链接；评论区有观众主动推荐 Lousik 长测 [BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4) 为「长时间使用比较详细」 |
| 只是一只 HK36 | [PICO Space Pro 深度体验：几乎完美的 VRChat 毕业设备！](https://www.bilibili.com/video/BV1u21BzsEeo) `BV1u21BzsEeo` | 12-02 | **48:09** | 4,466 | 87 / 102 | 本轮最长 VRChat 专项；UP 置顶「已经严肃付费购买，正在前往 PICO 北京店碰运气，看看能不能拿点优惠」；评论区仍有「还是落后的 90 帧」的 FOV/刷新率异议 |
| 青坂雪 | [最尊重 AI 的空间计算设备？PICO Space Pro 体验评测](https://www.bilibili.com/video/BV1u21BzsE6p) `BV1u21BzsE6p` | 12-02 | 15:35 | 2,908 | 52 / 52 | 首版硬件篇 [BV1LW1Cz1EpA](https://www.bilibili.com/video/BV1LW1Cz1EpA) 中「与青坂雪同行」的内测者本人长评；评论区 Vision Pro 用户「VP 乱七八糟花了 5 万，想卖了都」5 赞，UP 回复「习惯苹果生态 VP 还是更舒服点」；对近视观众的关键答复：**用眼动交互需要定制磁吸镜片（视频 37 秒展示），改用射线/手柄则不需要**。同 UP 另有三个月前开发测试原生 3D 渲染 demo 的短片 [BV1W2k1zoEdj](https://www.bilibili.com/video/BV1W2k1zoEdj)（602 播放） |
| 映像同好会 | [一个好用的 XR 系统应该是什么样？PICO OS6 系统体验](https://www.bilibili.com/video/BV1LW1Cz1EjL) `BV1LW1Cz1EjL` | 12-02 | 7:10 | 1,759 | 57 / 12 | 首版只收了同 UP 硬件篇 `BV1LW1Cz1EpA`；本篇是 OS6 系统专篇，新增多个工具/能力信号（见 7.3） |
| ONE-VR | [【PICO Space Pro】头显和配件全家桶开箱测评！摄屏显示效果实拍对比](https://www.bilibili.com/video/BV19C19zrErK) `BV19C19zrErK` | 12-02 | 19:30 | 4,211 | 558 / 105 | 零售版全家桶开箱+摄屏横评。确认零售机身银灰色（钛合金质感）、计算盒实测约 396g、包装含 65W 充电头与 C-to-C 数据线、硅胶面罩、增厚额托；计算盒侧面散热口、电源键、**中间为定制规格光纤 DP 线接口、旁边一个 USB-C 口**；出镜配件含 PICO Smartype 折叠键盘（下半部触控板、仿皮材质）与官方仿皮收纳包。关键实操说法：**「实测我们购买第三方的全功能 DP 转 C 口的转接线也是能用的」实现 DP 直连**，官方 DP 转接盒效果更低延迟/更高画质【UP 单源，需复验】 |
| Kevin 玩 VR | [PICO Space Pro，世界上最好用 MR 神器](https://www.bilibili.com/video/BV1HK1rzJE94) `BV1HK1rzJE94` | 12-02 | 5:26 | 1,286 | 17 / 14 | 资深 PICO 教程 UP（其 2026-03 的 PICO 互联串流教学有 16.8 万播放）。称实测高码率 8K 双视大片稳定 90 帧、**社区移植的一体机版《Half-Life: Alyx》靠 Space Pro 自身性能稳定 72 帧**（与潮玩 VR 视频互证，属社区移植非官方）；称开发机上 4DGS 仅体验版；录制时其机器尚不能体验 DP 直连/世界模型，承诺 OTA 后补测 |
| 路遇兔 | [Pico Space Pro 第一手开箱](https://www.bilibili.com/video/BV19Bk6zoEFz) `BV19Bk6zoEFz` | 12-03 | 6:23 | 2,095 | 18 / **91** | **本轮最有价值的真实买家差评信源**，UP 在置顶长评中给出逐条缺陷（见 7.3-D），评论区 91 条多为下单/品控讨论 |
| 软糖我爱吃 | [PICO Space Pro VS META Quest 3｜4K 屏摄对比多游戏场景](https://www.bilibili.com/video/BV15Wk1zkEr9) `BV15Wk1zkEr9` | **12-04 00:10** | 6:11 | 2,227 | 27 / 82 | 第二轮普查时最新的对比视频（发布约 5 小时）；评论区发货/库存投诉集中（见 7.3-E），高赞共识「普通玩家 Q3、高端玩家 PSP，看需求和钱包」，UP 认同 |
| PICO-VR 官方 | [PICO Space Pro｜清晰、舒适、强大](https://www.bilibili.com/video/BV1mQkkzdEQY) `BV1mQkkzdEQY` | 12-03 22:03 | 1:01 | 3,083 | 95 / 118 | 官方第二条短视频（首版只收品牌片与发布会/开箱指南）；评论区成为抢购舆情现场（见 7.3-E） |
| tutugreen | [【PICO Space Pro】在头显里打电话（DroidCall 手机互联）](https://www.bilibili.com/video/BV1VtkmzmEj2) `BV1VtkmzmEj2` | **12-04 03:26** | 2:46 | 36 | 1 / 1 | 普查时点最新的小众玩法视频：DroidCall 实现头显内打电话/手机互联；置顶评论指向 DroidCenter/DroidRouter 生态（[酷安 feed 70123693](https://www.coolapk.com/feed/70123693)、[V2EX t/1191322](https://www.v2ex.com/t/1191322)，并附 DroidCenter 测试 QQ 群号；群号为第三方公开社群联系方式，本报告不转写）。其 V2EX 主帖介绍 DroidCenter 是「安卓×软路由×三频满血热点×虚拟机 AIO 管理平台」，实测手机 5GHz/160MHz 热点 >2.2Gbps、**6GHz/320MHz >3.6Gbps**（测试机 Ace5Pro、小米 K40Pro+）——虽非 Space Pro 实测，但为头显网络/手机互联提供了相邻工具生态 |
| Rido 下班了 | [开发你的第一个 Pico Space Pro 应用](https://www.bilibili.com/video/BV1dckvzmEkq) `BV1dckvzmEkq` | 12-02 | 3:22 | 269 | 13 / 3 | 少有的**开发者向入门短视频**（同 UP 还有 1:29「XR 从业技术美术怎么看 Pico Space Pro」[BV15AkvzjE4j](https://www.bilibili.com/video/BV15AkvzjE4j)，143 播放）；评论区有用户问 OLED 屏幕寿命/烧屏——长期使用顾虑的早期信号 |
| Ao_Lei | [PICO Space Pro 可用！在木星前观看星际穿越，新的无缝切换虚拟场景来了](https://www.bilibili.com/video/BV12z1rzoEmj) `BV12z1rzoEmj` | 12-02 | 0:40 | 2,204 | 39 / 30 | AOLEI 播放器 Pro 新增虚拟场景无缝切换（木星影院）；UP 在评论区称红果/抖音适配「目前还在研究……实现可能有难度」——第三方 B 站/短剧客户端适配仍在早期 |
| 小水 genius | [【沉浸式开箱】PICO Space Pro｜轻量分体+MR 传送门+实时转 3D 全实测](https://www.bilibili.com/video/BV1iX1qzhE7f) `BV1iX1qzhE7f` | 12-02 | 6:17 | 1,217 | 15 / 75 | 评论区确认 **OS 6 保留开发者选项与 USB 调试**（连点版本号开启，与 PICO 4U 一致）——对 kit/adb 工作流是好消息 |

此外，本轮还记录到一批千级播放的补充信源（不逐一展开）：Million赵观影 [BV1Rw1hz3EcS](https://www.bilibili.com/video/BV1Rw1hz3EcS)（23,150）、赤峰飞人「首发上手全流程」21:19 [BV1gi1ez1EZ6](https://www.bilibili.com/video/BV1gi1ez1EZ6)（9,147）与「一体机游戏清晰度」[BV1AtkvzFEB8](https://www.bilibili.com/video/BV1AtkvzFEB8)（3,023）、王瑨 Artist 艺术家开箱 21:43 [BV1p51izBEwq](https://www.bilibili.com/video/BV1p51izBEwq)（3,296，空间绘画潜在用户）、宅不住的 AI [BV1to1kzPE58](https://www.bilibili.com/video/BV1to1kzPE58)（3,281/337 赞）、朴一个白板 Ellキョ 体验 [BV1u31hzKEkn](https://www.bilibili.com/video/BV1u31hzKEkn)（1,632/43 评）与「合法广播」[BV1hS1hzuE7G](https://www.bilibili.com/video/BV1hS1hzuE7G)、Cool灬浩 23 分钟真机体验（上）[BV1mZkvzBE4u](https://www.bilibili.com/video/BV1mZkvzBE4u)（1,620，字幕已存档）、HANsoA-KevinO「Vision Pro 有个 Air 版」[BV18G1kzPE3E](https://www.bilibili.com/video/BV18G1kzPE3E)（1,572）、几句牛奶实测 [BV1XR1vzHE1j](https://www.bilibili.com/video/BV1XR1vzHE1j)（1,412/46 评）、bili 萌萌萌新一分钟省流 [BV1w1kCzSE9g](https://www.bilibili.com/video/BV1w1kCzSE9g)（1,918/46 评，评论称初版面捕「挺拉胯」、官方在完善并接入 VRCFT）、UnrealXu UE5 卧室拆车/雪山 [BV1Z71CzUEeh](https://www.bilibili.com/video/BV1Z71CzUEeh)（1,472）、胖查理宝典「5 点抢 5 点 20 送到家门口」[BV14JkvzvEcN](https://www.bilibili.com/video/BV14JkvzvEcN)（1,994，京东/同城极速配送样本）、21 世纪经济报道 8 秒快讯 [BV1KF1CzwEdo](https://www.bilibili.com/video/BV1KF1CzwEdo)（738）、京东电器渠道号 [BV1WJkkzUE83](https://www.bilibili.com/video/BV1WJkkzUE83)（190）、独立开发者 recutita「曳尔沐 demo」[BV1MEkvzKEvy](https://www.bilibili.com/video/BV1MEkvzKEvy)（556）、钓鱼佬初体验 [BV1fmkrzzEmC](https://www.bilibili.com/video/BV1fmkrzzEmC)（1,078/15 评）、躺与卷个人玩家 [BV1o71CzUEQ3](https://www.bilibili.com/video/BV1o71CzUEQ3)（5,236/37 评）。12-04 凌晨新发布的视频截至 05:15 尚无万播级作品，内容高峰预计在 12-04 白天。

### 7.2 头部视频播放量刷新（首版快照 → 05:15）

| 视频 | 首版播放（约 02:45） | 05:15 播放 | 增量 | 备注 |
| :--- | ---: | ---: | ---: | :--- |
| 影视飓风 [BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6) | 625,380 | 628,229 | +2,849 | 赞 41,352；凌晨低流量时段仍在增长 |
| 极客湾 [BV1KJkvzvEfP](https://www.bilibili.com/video/BV1KJkvzvEfP) | 398,523 | **402,606** | +4,083 | 突破 40 万；评 3,439 |
| 胜利文绉绉 [BV1r31Cz9Eeu](https://www.bilibili.com/video/BV1r31Cz9Eeu) | 300,153 | 300,384 | +231 | 稳在 30 万 |
| 硬件茶谈 [BV1GP1kzBE6X](https://www.bilibili.com/video/BV1GP1kzBE6X) | 276,904 | 278,728 | +1,824 | 点赞突破 1 万（10,000），收藏 5,673 仍为头部最高收藏率之一 |
| VR 胖大海 [BV1wk1Dz2ESh](https://www.bilibili.com/video/BV1wk1Dz2ESh) | 169,739 | 169,820 | +81 | |
| 李大锤 [BV1YK1kzMExH](https://www.bilibili.com/video/BV1YK1kzMExH) | 161,178 | 161,293 | +115 | |
| 小白测评 [BV1eA1kzgESG](https://www.bilibili.com/video/BV1eA1kzgESG) | 96,945 | **99,930** | +2,985 | 逼近 10 万 |
| 笔吧评测室 [BV15Y1izxEHD](https://www.bilibili.com/video/BV15Y1izxEHD) | 88,217 | **90,101** | +1,884 | 突破 9 万 |
| 科技美学 [BV17DkrzBEfH](https://www.bilibili.com/video/BV17DkrzBEfH) | 76,004 | 77,193 | +1,189 | 评 504 |
| 潮玩 VR [BV1Wg1ezYEuf](https://www.bilibili.com/video/BV1Wg1ezYEuf) | 76,657 | 76,725 | +68 | |
| 大神评测室 [BV1ci1vzvEH1](https://www.bilibili.com/video/BV1ci1vzvEH1) | 61,546 | 61,673 | +127 | 评 849，硬核区评论量最高之一 |
| 老白养眼 [BV1viyRzGENp](https://www.bilibili.com/video/BV1viyRzGENp) | 23,776 | 24,028 | +252 | |
| 老邓玩数码 [BV1xj16zXEwx](https://www.bilibili.com/video/BV1xj16zXEwx) | 19,605 | 19,715 | +110 | 评 622 |
| LousikAEy [BV1nH1BzrEM4](https://www.bilibili.com/video/BV1nH1BzrEM4) | 12,439 | 12,541 | +102 | 评 496 |

凌晨 2.5 小时头部合计新增约 2 万播放；按发布后 36 小时内的增速曲线，12-04 白天（周五）将迎来第二波峰值，首版「尚无百万播放」的判断在 05:15 仍成立，但影视飓风按当前增速有望在 12-04 内冲击 70 万+。

### 7.3 第二轮新确认的事实、工具信号与新矛盾

**A. 官方规格经产品页复核（本轮重新拉取 [PICO Space Pro 官方产品页](https://www.picoxr.com/cn/products/pico-space-pro)，HTTP 200；首版调研时已存档 HTML）。** 与 B 站 UP 实测交叉后可锁定的官方口径：

- 显示：双眼 8K 级**定制 Micro-OLED**，单眼 3840×3552、**3875 PPI**、中心清晰度 >45 PPD；2 片式曲面贴合 Pancake + 高折射率 EP4500 树脂，每台独立光学校准；眼动可变焦单次对焦 **1ms**【官方】。这纠正了百里浪 AI 字幕「micro led」的误写，也与 LoadingVR 字幕「双 1.35 英寸 MCOLED」、墨游简介「两块 1.35 英寸 Micro-OLED」一致。
- 感知：官方明确 13 路传感器接入 Luna——**DoF（6DoF 追踪）摄像头 ×4、彩色透视摄像头 ×2、面部追踪 DoF 摄像头 ×2（垂直向下）、眼动追踪摄像头 ×4、dToF 激光雷达 ×1**；端到端透视延迟 <10ms【官方】。与仓库 [docs/WIRELESS_AND_NETWORKING.md](../../WIRELESS_AND_NETWORKING.md) 的真机 `SensorTest getcaminfo` 读数（4× OG0VE1B + 2× OG01A1B + 4× OV02C1B + 2× RGB + Sony IMX611 dToF）完全互证。
- 链路与算力：特制聚合光纤 100Gbps、延迟 <0.01ms、线径 4.2mm；3nm 骁龙至尊空间计算处理器（SM8850P）CPU 2×4.6GHz + 6×3.62GHz；自研 PICO Luna；头显 264g，SGS 人因认证舒适佩戴可超 2 小时、得分 95（证书号 SH-CERT260807324-01）【官方】。
- 串流/DP：官方页写明「支持最高单眼 5K+ 渲染分辨率与 **600Mbps 无线串流码率**」、动态注视点串流；「**DP 直连 PCVR（Beta）**……提前报名体验」，支持电脑/主机/掌机、最高 **4K@90Hz、P3 广色域、10-bit、HDR10**；PICO 互联扩展坞「3 路输入：电脑接 DP、游戏主机接 HDMI、掌机接 USB-C，实体键切换，有线串流同时为 PICO 主机充电」【官方】。这把首版中「潮玩引述众测」的媒体口径升级为官方页面原文。

**B. 「6GHz 专项实测空白」有了结构性解释。** 截至 05:15，用「PICO Space Pro 6GHz」「WiFi7 路由器」「路由器设置」等 19 组新关键词按发布时间复查，仍未发现任何 Space Pro 在 6GHz 频段下的码率/延迟实测视频；新出现的相关视频只是搜索页推荐位噪声。仓库现场记录 [docs/WIRELESS_AND_NETWORKING.md](../../WIRELESS_AND_NETWORKING.md) 明确：Space Pro 支持 Wi-Fi 6E/7 与 2×2 MIMO、MLO 下各链路可显示不同频段，但**中国大陆家庭实测 Wi-Fi 7 工作在 5GHz 信道 44**（文档 FAQ 专门列「Wi-Fi 7 现在是否跑在 6 GHz？核实两端硬件、固件、实际工作频段和所在地规则」）。叠加 Lousik 的高码率方案也选 5GHz/160MHz 并口述「6GHz 余量紧」，可判断：**大陆监管/路由/终端条件下 6GHz Wi-Fi  尚未成为可用实测场景，B 站空白是真实的生态阶段空白，而非调研遗漏**。当前最有价值的可复现基准应改为「5GHz/160MHz + Wi-Fi 7 MLO + 600Mbps/解限档位」对照（科技美学 220/300Mbps、大神 300Mbps HEVC 22ms、Lousik 1950 实验已构成起点）。

**C. 串流工具生态新增两个名字，一个链接确认死亡。**

- **Simon Streamer**：映像同好会 OS6 篇实测「基于 ALVR 魔改的 simon streamer」在 Space Pro 上可兼容，支持面部/动骨画面自定义、注视点串流与调试选项，「非常推荐大家尝试，当然因为是第三方软件，bug 会比官方多一点」[BV1LW1Cz1EjL](https://www.bilibili.com/video/BV1LW1Cz1EjL)【UP】。本轮 Web/GitHub 检索未定位到其公开仓库或发布页（可能在 QQ 群/私域分发），列为待核实工具，kit 可做兼容矩阵与配置指引但不应直接分发。
- **GStore**：同一视频推荐的无 GMS 解决方案（开源谷歌服务+应用打补丁），可让 YouTube 等海外应用原生运行【UP】；与仓库 Quest/Homebrew 与双区账号文档的侧载路线相关。
- **PicoStreamingSet 确认失效**：首版待验证第 5 项的 `github.com/LRB1230/PicoStreamingSet`，本轮用 `gh api repos/LRB1230/PicoStreamingSet` 与 `gh api users/LRB1230` 均返回 404（**作者账号本身已不存在**），GitHub 仓库搜索未找到同名 fork；社区仍存活的同类工具是 [Kill11/PicoStreamingMicrophoneKeeper](https://github.com/Kill11/PicoStreamingMicrophoneKeeper)（13 stars，2026-11-28 更新，正对应彪_- 视频的麦克风延迟修复主题）。结论：报告不再把 PicoStreamingSet 视为可下载依赖，彪_- 两支视频（[BV1u818zPEvg](https://www.bilibili.com/video/BV1u818zPEvg)、[BV1Mh1TzNEr4](https://www.bilibili.com/video/BV1Mh1TzNEr4)）保留为「需求存在与工具思路」的证据，其 GitHub 链接应标注失效。

**D. 新记录的矛盾与个体缺陷（均需自有零售机复验）。**

1. **浏览器 2D→3D 能力冲突**：LoadingVR 字幕称「转 3D 原生播放器最高 4K30；**浏览器里也能转，上限 1440P45、深度三级可调**」[BV1pN1CzZEUe](https://www.bilibili.com/video/BV1pN1CzZEUe)；而首版老白（五个月工程机）与 Paanndaa（体验店）称浏览器/第三方 App 内 2D→3D 不可用，仅 PICO TV/自带播放器可用。可能差异来自系统浏览器版本、固件灰度或入口不同——这直接影响 Parallax/观影类产品的能力边界判断。
2. **充电功率冲突**：官方/百里口径为 65W 快充约 75 分钟充满 [BV1NS1izyEUd](https://www.bilibili.com/video/BV1NS1izyEUd)；零售买家路遇兔置顶长评称「充电功率太低，充电两小时、用两小时，**边用边充只能不掉电**」[BV19Bk6zoEFz](https://www.bilibili.com/video/BV19Bk6zoEFz)。差异可能来自边用边充的整机功耗、附赠线材/充电头档位、高温降功率；建议 `stream-doctor` 增加充电电流/功率与边充净速率采集。
3. **低电量调光/频闪**：路遇兔称低电量提醒后「频闪很严重，没有告知降低了屏幕调光频率和刷新率，肉眼可见调光黑条」；同视频评论有观众将其「微弱光斑」解释为 Pancake 鬼影【UP+评论】。这与小白测评记录的「全黑环境悬浮窗轻微抖动」、老白记录的纯白屏轻微 MURA 同属显示个体/固件问题群，应进入验收清单。
4. **品控与包装**：路遇兔称到手机器「多了个标签、针织部分勾丝」；ONE-VR 开箱时手心汗印留在包装纸（正常）；无双评测的光纤线焊死不可换（首版已录）。
5. **眼动/手追 UI 反馈缺口**：LoadingVR 指出眼动悬停选中态不明显、用户会「多漂两下」、抠手边缘快动作跟不上且低光变差、点虚拟按钮触觉反馈弱；路遇兔指出 B 站清晰度选择、进度条等场景不显示眼追位置、手追射线表现不佳；皮卡丘（首版）指出手追不能唤出 SteamVR 系统 UI。这些是 WhiteGlass/交互门禁最直接的真机反例。
6. **DP 通路的「第三条线」**：ONE-VR 称第三方全功能 DP→USB-C 线可直连 DP 直连 [BV19C19zrErK](https://www.bilibili.com/video/BV19C19zrErK)；首版映像同好会记录无坞时 C-to-C 可连手机/掌机大屏但主机只有一个 C 口、不能同时充电。若 DP  Alt/DP 输入经计算盒 C 口成立，则官方坞并非 DP-PCVR 的唯一入口（坞的价值在三路切换+供电+主动散热），但该说法目前仅单一 UP 字幕来源，且与本仓 [docs/MAC_THREE_DISPLAY_FIELD_REPORT.md](../../MAC_THREE_DISPLAY_FIELD_REPORT.md) 记录的「坞 USB-C 输入枚举虚拟屏、未枚举原生 DP 显示器」需要在同一台机器上对照。

**E. 发货与抢购舆情在 12-03 晚升温。** 软糖 Quest3 对比视频评论区，「pico 耍猴有一手，货都没有就已经卖出去几千件了……首发下单到现在显示采购中」13 赞/25 回复，另有用户称「第一时间抢到结果还没发货，关键它不是现货吗」[BV15Wk1zkEr9](https://www.bilibili.com/video/BV15Wk1zkEr9)；路遇兔评论区也有下单后等待讨论；官方新短片评论区高赞集中在「限购 1000 台是给黄牛赚钱」「客服只会让蹲每天放货」「留资预留库存」（9/5/6 赞），但也有观众称「淘宝有手就行，今天 5 分钟那会还有 512 库存」[BV1mQkkzdEQY](https://www.bilibili.com/video/BV1mQkkzdEQY)；石山TV 置顶称京东/官网每日零点补货、当日半小时售罄 [BV1F51CzQESs](https://www.bilibili.com/video/BV1F51CzQESs)；胖查理视频记录「下午 5 点开抢、5 点 20 送到家门口」的同城极速配送样本 [BV14JkvzvEcN](https://www.bilibili.com/video/BV14JkvzvEcN)。「10 秒/半小时售罄」的媒体标题与「采购中/未发货」的买家体验并存，说明分渠道、分时段、分 SKU 的库存与履约差异真实存在；销量仍无官方数字。

**F. 商单结构与信任分层进一步清晰。** 本轮新确认带官方商城链接/官方账号互动的视频至少包括 Dannie_e、钱韦德、加勒比考斯、石山TV、百里浪（绿联共创）、Ao_Lei（Pro 粉丝付费体系）等；中腰部自费/内测向（云吞、HK36、路遇兔、LoadingVR、青坂雪、映像同好会、老邓、Lousik、烟橙）的评论质量与实操密度继续显著高于泛测评。首版结论 10（观众用脚投票给硬核 UP）在第二轮样本中再次成立：石山TV 评论区主动把观众引向 Lousik，云吞视频热评直接对比「大商单讲有的没的」。

### 7.4 对落地项目的增量启示（在第四节点子基础上追加）

1. **`spacepro stream-doctor` 检查项扩充（pico-space-pro-kit CLI，S/M）**：在首版点子 1 基础上增加——① 充电状态采集（`dumpsys battery` 的 current/voltage/charge counter 与充电类型，输出「边用边充净速率」，对照路遇兔投诉与 65W/75 分钟官方口径）；② Wi-Fi MLO 分链频段/信道解析（复用仓库四层无线文档的 dumpsys 经验），基准档位按大陆现实改为「5GHz/160MHz + Wi-Fi 7 MLO」而非追 6GHz；③ 显示与调光只读项（亮度/刷新率/低电量策略、MURA 无法软件检测但可引导拍屏）；④ 浏览器与系统播放器的 2D→3D 能力/版本探测清单；⑤ DP 通路检查同时覆盖「官方坞 DP/HDMI/USB-C」与「第三方 DP→C 线」两条路径，并记录 `DP_IN0/DP_IN1` 状态。
2. **新增 `spacepro verify-buy` 开箱验机清单工具/内容（CLI + B 站图文/视频，S）**：把路遇兔、无双、小白、老白、ONE-VR 等记录的个体问题固化为开箱 30 分钟验收脚本——外观/标签/针织件、光纤线接口、纯白画面 MURA/鬼影、全黑环境抖动、低电量频闪黑条、充电速率、眼动悬停反馈、B 站等第三方 App 眼动位置、DP 开关与串流档位；输出可分享验机卡。这是新买家在 12-04 起集中收货时的强需求内容，也直接服务本仓 DEVICE_ACCEPTANCE_SPEC。
3. **Simon Streamer / ALVR 兼容矩阵与配置指引（kit 文档 + 诊断，M）**：针对映像同好会记录的 ALVR 魔改新工具，建立「官方 PICO Connect / VD / ALVR(Simon) / StarCore」四方案在 Space Pro 上的编码、码率、延迟、面捕/动捕、稳定性对照（只做只读诊断与配置文档，不分发第三方二进制、不绕过任何限制）；与 `stream-bench` 点子合并。
4. **NAS 3D 片库场景与 Parallax/GazeDrop 联动（Parallax Cinema + GazeDrop，M）**：绿联官方号已入场、加勒比考斯 40TB NAS 视频赞播比极高、百里浪演示绿联云海报墙——NAS 海报墙/ SMB/网盘是 Space Pro 观影的第一配套场景；Parallax 应把「SMB/NAS 高码率原文件 + 海报墙 + 2D→3D 档位 + 字幕在线匹配」作为首发闭环，并可与绿联等品牌的内容合作保持中立（工具不绑定单一 NAS 厂商）。
5. **手机互联/通话方向调研（cross-device 主题 + Persona/Buffin，S 调研）**：DroidCall/DroidCenter（酷安/V2EX/QQ 群生态）证明「头显内打电话、手机能力复用」有民间需求与现成技术社区；结合仓库 cross-device-unlock 报告与 OpenLark 客户端场景，可评估「头显内手机通知/通话/短信」的合规实现路径（Android 通知监听/蓝牙 HFP），优先做只读通知与通话提醒，不做隐私敏感的通讯录上传。
6. **内容节奏建议**：12-05 与 12-06（首发优惠最后一天）各做一次 `bili-sweep` 快照，重点抓取：零售买家长测中的 DP/串流复测、官方坞价格与开售（本轮商城静态页仍未取到价格，见 7.5）、DP Beta 众测报名反馈、12-06 优惠截止前的抢购/退货舆情、6GHz 实测是否出现；并把本报告 7.1 的 20+ 支新 UP 纳入「硬核 UP 分层清单」与数据卡合作计划（首版点子 9）。

### 7.5 第二轮来源表（新增/复核）

| # | 标题 | URL | 日期 | 要点 |
|--:| :--- | :--- | :--- | :--- |
| 59 | PICO Space Pro 官方产品页（产品概览/技术参数） | https://www.picoxr.com/cn/products/pico-space-pro | 访问于 2026-12-04（HTTP 200 复核） | 【官方】Micro-OLED 3840×3552/3875PPI/>45PPD；1ms 变焦；12 摄+1 dToF 传感器清单；Luna <10ms；光纤 100Gbps/<0.01ms/4.2mm；600Mbps+单眼 5K+；DP PCVR Beta 4K90/P3/10bit/HDR10；坞三路定义+充电；SGS 95 分 |
| 60 | 百里浪丶《这才是 AI 时代 VR 空间设备｜PICO Space Pro 深度实测》 | https://www.bilibili.com/video/BV1NS1izyEUd | 2026-12-02 | 5.7 万播放；八维长评；MSFS2024 全程；65W/75 分钟/2.5h；Seedance 3000 分钟+红果+黑镜；绿联 NAS；双原型 |
| 61 | Dannie_e《又轻又好玩！苹果快来学学！》 | https://www.bilibili.com/video/BV1ki1vzeEav | 2026-12-02 | 4.9 万；官方商城链接+官方评论；头部商单样本 |
| 62 | 钱韦德《什么叫你把电影院戴头上了？》 | https://www.bilibili.com/video/BV1he1azuE8B | 2026-12-02 | 4.0 万；置顶价格机制；商单同题饱和评论 |
| 63 | 顾与有双小长腿《今年让我"惊艳"的数码产品》 | https://www.bilibili.com/video/BV1ZV1XzVEzD | 2026-12-02 | 3.57 万；泛测评声量层 |
| 64 | 我是阿皮啊-《把 IMAX 影院戴在头上？深度体验》 | https://www.bilibili.com/video/BV1HD1RzdE3o | 2026-12-02 | 3.0 万；影院场景 |
| 65 | 叫我杰克大王《首发实测：VR 的下一个时代》 | https://www.bilibili.com/video/BV1ey1kzGEc4 | 2026-12-02 | 2.06 万/657 赞；Quest4/Steam Frame 决策背景；价格预期评论 |
| 66 | 一大碗云吞《VRChat 玩家真正追求的超级水桶机》 | https://www.bilibili.com/video/BV1Gq1izXEjb | 2026-12-02 | 1.58 万/367 评；UP 自费；DP 冲击小派情绪；价格替代 PC 讨论 |
| 67 | 会弹钢琴的疯疯《我目前最满意的 VR 设备》 | https://www.bilibili.com/video/BV17f1RznE6a | 2026-12-02 | 1.5 万/243 评；豆包隐私梗；价格/保值讨论 |
| 68 | 风一样的缘来如此《沉浸空间，红果一秒入戏》 | https://www.bilibili.com/video/BV1gQ1kzqEAy | 2026-12-02 | 1.29 万/26 分钟；章节时间轴；红果/抖音 3D；VibeLab；5 点追踪 |
| 69 | UGREEN 绿联《绿联 NAS × PICO Space Pro》 | https://www.bilibili.com/video/BV1tL1kzwEXC | 2026-12-02 | 1.0 万；NAS 品牌联合内容 |
| 70 | 加勒比考斯《NAS 里存了 40TB 的 3D 电影》 | https://www.bilibili.com/video/BV1w819zHEUP | 2026-12-02 | 5,611/587 赞；NAS 3D 片库；Seedance 快速体验 |
| 71 | LoadingVR 载入圈《许愿池式的硬件升级…全能水桶机》 | https://www.bilibili.com/video/BV1pN1CzZEUe | 2026-12-02 | 4,251/211 评；OS6 统一渲染/UI 重绘；浏览器 2D→3D 1440P45；Seedance 16K/14400×7200；四家 3D 生成；52 维表情；抠手/眼动反馈缺陷；散热与裤兜警告 |
| 72 | 石山TV《五款 MR 一体机横评》 | https://www.bilibili.com/video/BV1F51CzQESs | 2026-12-02 | 3,900/133 评；促销/补货口径；横评 |
| 73 | 只是一只 HK36《几乎完美的 VRChat 毕业设备》 | https://www.bilibili.com/video/BV1u21BzsEeo | 2026-12-02 | 4,466/48 分钟；自费赴店；90 帧异议 |
| 74 | 青坂雪《最尊重 AI 的空间计算设备？》 | https://www.bilibili.com/video/BV1u21BzsE6p | 2026-12-02 | 2,908/52 评；磁吸镜片与眼动关系；VP 用户迁移情绪 |
| 75 | 映像同好会《一个好用的 XR 系统应该是什么样？PICO OS6 系统体验》 | https://www.bilibili.com/video/BV1LW1Cz1EjL | 2026-12-02 | 1,759；AV1 600/原生 OpenXR；Simon Streamer(ALVR 魔改)；GStore；插帧耗性能；浏览器杜比；Linux 子系统开发中；PICO CLI |
| 76 | ONE-VR《头显和配件全家桶开箱测评+摄屏对比》 | https://www.bilibili.com/video/BV19C19zrErK | 2026-12-02 | 4,211/558 赞；零售配件清单；计算盒 396g；第三方 DP→C 线可用说法 |
| 77 | Kevin 玩 VR《世界上最好用 MR 神器》 | https://www.bilibili.com/video/BV1HK1rzJE94 | 2026-12-02 | 1,286；8K 双视 90fps；社区移植 Alyx 72fps；DP 待 OTA |
| 78 | 路遇兔《Pico Space Pro 第一手开箱》 | https://www.bilibili.com/video/BV19Bk6zoEFz | 2026-12-03 | 2,095/91 评；买家缺陷清单：品控标签/勾丝、应用宝确认慢、充电慢、低电量频闪黑条、眼动 UI 缺失 |
| 79 | 软糖我爱吃《PICO Space Pro VS META Quest 3 4K 屏摄对比》 | https://www.bilibili.com/video/BV15Wk1zkEr9 | 2026-12-04 | 2,227/82 评；发货投诉；Q3/PSP 分层共识 |
| 80 | PICO-VR 官方《PICO Space Pro｜清晰、舒适、强大》 | https://www.bilibili.com/video/BV1mQkkzdEQY | 2026-12-03 | 3,083/118 评；抢购/黄牛/库存舆情 |
| 81 | tutugreen《在头显里打电话（DroidCall 手机互联）》 | https://www.bilibili.com/video/BV1VtkmzmEj2 | 2026-12-04 | 36 播放；DroidCall/DroidCenter 生态入口 |
| 82 | DroidCenter/DroidRouter AIO 管理平台介绍（V2EX） | https://www.v2ex.com/t/1191322 | 2026（帖子） | 访问于 2026-12-04 | 安卓×软路由×三频热点×虚拟机；手机 6GHz/320MHz 热点 >3.6Gbps；DroidCall 同开发者生态 |
| 83 | tutugreen DroidRoute/DroidCenter 酷安动态 | https://www.coolapk.com/feed/70123693 | 2026 | 访问于 2026-12-04 | DroidCenter 系列分发与测试群入口（页面为 JS/反爬，仅取到标题与作者） |
| 84 | GitHub `LRB1230/PicoStreamingSet` 与用户 `LRB1230` 复核 | https://github.com/LRB1230/PicoStreamingSet | 复核于 2026-12-04 | `gh api` 对仓库与用户均返回 404；无同名 fork；首版来源 #41 链接失效核销 |
| 85 | Kill11/PicoStreamingMicrophoneKeeper | https://github.com/Kill11/PicoStreamingMicrophoneKeeper | 2026-11-28 更新 | 13 stars；PICO 互联麦克风延迟修复的存活开源工具，与彪_- 视频同主题 |
| 86 | 小水 genius《沉浸式开箱…实时转 3D 全实测》 | https://www.bilibili.com/video/BV1iX1qzhE7f | 2026-12-02 | 1,217/75 评；评论确认开发者选项/USB 调试保留 |
| 87 | Rido 下班了《开发你的第一个 Pico Space Pro 应用》 | https://www.bilibili.com/video/BV1dckvzmEkq | 2026-12-02 | 269；开发者入门内容稀缺信号；OLED 寿命疑问 |
| 88 | Ao_Lei《在木星前观看星际穿越，新的无缝切换虚拟场景》 | https://www.bilibili.com/video/BV12z1rzoEmj | 2026-12-02 | 2,204；AOLEI Pro 场景切换；红果/抖音适配有难度 |

> 第二轮方法留痕：统计接口 `https://api.bilibili.com/x/web-interface/view?bvid=<BV>`（05:00–05:15 快照）；搜索页 `https://search.bilibili.com/all?keyword=...&order=pubdate` SSR 与 WBI 签名 `/x/web-interface/wbi/search/type`；热评 `/x/v2/reply/main` 与 `/x/v2/reply?sort=2`（匿名/ buvid3 条件下多数视频仅返回 3 条热评+置顶，楼中楼未系统抓取）；字幕复用首版 `uvx yt-dlp --write-auto-subs --sub-langs ai-zh` 存档（`/tmp/claude-takeover/research-dl/bili/txt/`），本轮对 34 支新视频重跑字幕批处理时多数新视频尚无 AI 字幕轨（yt-dlp 返回 no subtitles），其结论以字幕存档、视频简介、热评与官方页交叉为准。

### 7.6 第二轮后仍待验证（在首版第六节基础上更新）

1. **官方互联扩展坞价格与开售时间仍未取得**：本轮 Web 搜索只返回商城首页，商城商品页为 JS 渲染、猜测的 `/api/product/detail` 路由返回「未知的路由」；首版存档的 `mall-dock.html` 经核为 PICO 4 Pro 商品数据（¥3,799 是 PICO 4 Pro 8+512G，**与扩展坞无关，不得引用为坞价**）。事实核查（2026-12-04）进一步确认：spu_id=7220354025936404535 的商城 SSR 商品数据就是 PICO 4 Pro 8+512G（¥3,799、缺货），该 spu 并非扩展坞，不应再作为坞商品页核实；扩展坞的真实商城 spu/SKU、售价、DP 版本与供货状态仍需用渲染浏览器或商城 App 另行核实。潮玩 12-02「未公开发售」与 12-04 多条视频已把坞作为实测配件之间仍有时间差。
2. **浏览器 2D→3D 能力矩阵**：LoadingVR 的 1440P45/三档说法需在零售机最新固件上区分系统浏览器/第三方浏览器/自带播放器分别复验。
3. **边充边用功率与充电策略**：路遇兔「只能不掉电」vs 官方 65W/75 分钟，需用功率计或 adb 电流读数在息屏/观影/游戏三负载下对照。
4. **第三方 DP→C 线直连**：ONE-VR 单源说法需在自有机器验证线材规格（全功能 DP 转 C 是否含 DP Alt/输入方向）、与官方坞路径的画质/延迟差异、能否同时充电。
5. **Simon Streamer 来源与安全性**：未定位公开仓库；在确认来源、签名与许可证前，kit 只做索引与风险提示，不内置下载。
6. **12-04 白天–12-06 的内容与舆情峰值**：零售买家长测、DP Beta 众测、优惠截止与库存/退货数据需第三轮快照；本报告所有播放量均为凌晨快照，对外引用前应重新拉取。
7. **6GHz 实测**：在大陆 6GHz Wi-Fi 监管/设备条件明确前，建议把该空白重新定义为「5GHz/160MHz + Wi-Fi 7 MLO 高码率基准」；若后续有 UP 在海外/合规 6GHz 环境发布实测，应优先补录。
