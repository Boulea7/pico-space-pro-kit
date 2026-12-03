# 赛博朋克/看门狗风格开源 HUD 套件、Kiroshi 扫描 UI 复刻与中文热梗（奶龙/奶蛙）合规使用调研

> 调研日期：2026-12-04（北京时间）。调研人：claude-sweep 子任务。
> 任务边界：只补充 `docs/` 既有报告未覆盖的**外部开源套件盘点、设计令牌取证、音效方案、奶龙/奶蛙梗事实核验与法律使用边界**；项目内部现状引用本仓 `docs/research/claude-brainstorm/vr-games-memes.md`、`docs/research/claude-sweep/geekerwan.md`、`docs/research/claude-sweep/free-3d-assets.md`、`docs/IP_RENAME_MAP.md`、`docs/ASSET_LICENSE_POLICY.md`，不重复其内容。
> 证据分级：【官方】= 权利方/政府/平台官方页面或 API 元数据；【媒体】= 新闻报道；【社区】= GitHub 仓库/README、百科、论坛等用户产出；【本仓】= 本仓库既有调研与代码。所有 GitHub star/许可为 2026-12-04 通过 GitHub API 读取的快照。
> 本文是公开仓库内容，不含任何个人信息；不构成法律意见。
> 事实核查修订（2026-12-04，事实核查轮）：对全文 60 余个 URL/API 端点做了抽查与正文比对——CDPR 准则原文、人民日报/千龙网/中新网/人民网法律稿、Kenney/DaFont/Curio/I Love Hue/designmd、25 个 GitHub 仓库 API 与 LICENSE/README、维基百科、央视网/广东法院网案件报道、FontSpace、企查查/阿里云商标题录、HN Algolia 等；高风险的价格/日期/数字/原话引用全部与来源一致。据核验结果补正了金庸案审级与和解细节、Hacked 字体许可、奶龙商标 84596170 类别状态、Watch Dogs 旧链接跳转链、千龙网/中新网署名、极客湾弹幕时段、Curio 谱系引用范围，标注 TrafficVision.live 已停运，并把本机绝对路径改为仓间相对指代；gengtu、Nexus Mods、企查查移动页、头条正文仍被反爬拦截，维持"未能核实/待验证"标注。

---

## 结论速览

1. **"赛博朋克 HUD"是一套可拆解的类型语言，不是某个受保护的具体界面。** 切角面板、L 形角括号、收缩锁定环、扫描线、glitch 切片、黄/青/绯红三色、窄体大写字体属于科幻 UI 的通用语法（其谱系可追溯到《Metropolis》（1927，[BFI 条目](https://www.bfi.org.uk/film/bda6ff8a-ed7e-5942-980d-c2910c0120ec/metropolis)）、《银翼杀手》（1982）、《阿基拉》（1982 漫画/1988 动画）、《攻壳机动队》（1995）与 Microgramma（1952）/Eurostile（1962）字体；后一组影片与字体由 [Curio 设计分析](https://designbycurio.com/learn/cyberpunk-2077-screen) 梳理，该页正文未提及《Metropolis》，故 Metropolis 一条另以 BFI 为据）；但"Cyberpunk 2077""Kiroshi/歧路司""Night City/夜之城""Arasaka/荒坂"、游戏内具体美术与 Logo、原声、角色形象是 CD PROJEKT RED 的权利，"Watch Dogs""ctOS""DedSec"是 Ubisoft 的权利。**学语法、造原创世界，不搬名字和资产。**
2. **CDPR 官方粉丝内容准则是本主题最关键的一手合规依据**（[CD PROJEKT RED Fan Content Guideline](https://www.cdprojektred.com/en/fan-content)，页面标注 Last updated 2020-12-10，2026-12-04 仍可访问）：允许几乎所有合理粉丝内容（视频、同人画、截图、社区站、配套工具、符合 EULA 的 Mod），但**基线是"No commercial usage"**；明确要求标注"This is an unofficial fan work and is not approved/endorsed by CD PROJEKT RED"；**明确禁止制作"uses, is related to, or is based on our games"的视频游戏或移动 App**，独立产品需事先邮件 `legal@cdprojektred.com` 获批；社区域名不得含游戏/公司商标（举的反例就是 `Cyberpunk2078.com`）；**任何情况下不允许 remix 其音乐**；粉丝内容还自动授予 CDPR 永久、不可撤销、可再许可的免费使用许可。
3. **社区开源套件数量多但许可分层严重，不能见代码就抄。** 本次实测盘点 20 余个仓库：宽松许可且可直接借鉴令牌/组件的有 `alddesign/cyberpunk-css`（87★，MIT）、`riagoncalves/cyberdeck-ui`（MIT，56 个零依赖组件）、`leoafarias/vizor`（54★，MIT Flutter，2020 年后停更）、`yuzushi-dev/relic-interface-system`（LICENSE 为 MIT，含 Web + Jetpack Compose 双栈与"眼镜光学模拟器"，另有 RIS Pro 商业版）、`songth1ef/watchdogs-motion`（代码 MIT，逐镜头复刻 Watch Dogs 预告片的学习工程）；**GPL-3.0 的 `TSM-061/ctOS`（320★，ctOS FUI 桌面）与 `gwannon/Cyberpunk-2077-theme-css`（278★）只能作视觉/交互参考或隔离使用，代码不能拷进 MIT/Apache 应用**；`govizlora/optical-breacher`（606★，突破协议 OCR 解谜 PWA）、`hi-godot/cyberpunk-hud-demo`（25★，Godot 4）、`WorldlineChanger/kiroshi_crowd_scanner_CHS` 等**无 LICENSE 文件，默认保留所有权利**，只能看不能抄。
4. **配色已有跨项目共识的社区提取值**：`#FCEE0A`（Cyberpunk 黄/Chrome yellow）、`#00F0FF`（霓虹青）、`#FF003C`（电光绯红）、底 `#0A0A0A` 或更深，60/30/10 分配（[I Love Hue 配色指南](https://ilovehue.co/palette/3-color/cyberpunk-2077/)）；2026 年新主题 `Tommy00748/dsh-theme-cyberpunk2077` 用的是 `#FCE300` 黄 + `#00F0FF` 青（[仓库 README](https://github.com/Tommy00748/dsh-theme-cyberpunk2077)）；一份 MIT 的 DESIGN.md 令牌库给出 `#05010d/#0d0221/#00fff5/#ff003c/#ff00e6/#faff00` 全套 token 与扫描线/glow CSS（[designmd.app Cyberpunk](https://designmd.app.br/library/cyberpunk/)，上游 `ara-mkr/claude-artisan` MIT）。**CDPR 从未发布官方品牌 hex，这些都是社区取色，项目应把它们当作"风格参考令牌"并在台账中标注来源。**
5. **字体有一条完全合规的"形似"路线**：第三方设计分析指认 Rajdhani 是游戏菜单/HUD 主字体、Orbitron 为次要显示字体（[Curio](https://designbycurio.com/learn/cyberpunk-2077-screen)，【社区/媒体分析】非官方确认）；本次已在 Google Fonts 官方仓库核验 **Rajdhani、Orbitron、Share Tech Mono、Chakra Petch 四个字体目录均含 `OFL.txt`（SIL Open Font License）**（[google/fonts ofl/rajdhani](https://github.com/google/fonts/tree/main/ofl/rajdhani) 等），可自由嵌入 APK/网页并随开源项目分发。而名字最直接的粉丝字体 **"Cyberpunk Is Not Dead"（作者 Mihajlo Vitezović，DaFont 首次收录 2011-01-18，47,775 下载，标"100% Free"但无商用许可文本）**（[DaFont 页面](https://www.dafont.com/cyberpunk-is-not-dead.font)）许可口径模糊，只适合本仓 `ASSET_LICENSE_POLICY.md` 定义的"轨道 B 非商业学习轨"，不进参赛/上架包。
6. **音效的最优工程实践是"合成优先、CC0 兜底"**：`dsh-theme-cyberpunk2077` 明确"零音频资源——所有声音都是 Web Audio 实时合成，不下载一个字节的音频文件"，并把动画/音效/干扰全部做成可关开关（[README](https://github.com/Tommy00748/dsh-theme-cyberpunk2077)）；CC0 短音可用 Kenney Interface Sounds / Impact Sounds / Sci-fi Sounds（本次核验 [Sci-fi Sounds](https://kenney.nl/assets/sci-fi-sounds) 页面标 CC0、70 assets、2020-10-11 发布）与本仓 `free-3d-assets.md` 已取证的 Sonniss GDC 大包（许可 v2.0 禁 AI 训练、禁把音效本身再分发）。**严禁从游戏提取音频或使用官方原声**——CDPR 准则明确禁止 remix，且 Cyberpunk 电台曲多有第三方唱片公司版权。
7. **奶龙是权利清晰、正在积极维权的成熟商业 IP**：运营方第七印象文化传媒（深圳）有限公司 2017 年由谢承恩团队成立（官网载成立日期 2017-03-29），2019 年启动奶龙形象构思、经多次尝试后定型，2020-01-22 奶龙短视频在短视频平台正式上线、2020 年初第一条视频走红（[人民日报 2026-01-15《一只"奶龙"背后的创新链》](http://paper.people.com.cn/rmrb/pc/content/202601/15/content_30132851.html)，2026-12-04 正文复核一致）；该报道口径全网粉丝超 3800 万、合作品牌超 200 家、衍生产品超 2000 个、销往 57 个国家和地区，并明确记载公司组建专业法务、在深圳知识产权保护中心与市场监管部门指导下打击未授权商场设施、片段截取与 AI 批量低质内容。2026 年 11 月两篇主流报道的口径为粉丝超 3900 万（[千龙网转中国经营网 2026-11-13](https://ent.qianlong.com/2026/1113/8750750.shtml)、[中新网转南方日报 2026-11-27](http://www.chinanews.com.cn/sh/2026/11-27/10738628.shtml)）。**媒体所说第七印象对奶蛙"以包容心态面对玩梗"是态度表述，不是授权。**
8. **奶蛙是 2026 年 9–11 月爆发的"野生二创梗"，起源有两个可并存的版本**：两篇主流媒体均采用"AI 生成奶龙智能体头像时提示词畸变、把奶龙暖黄圆润母体与青蛙腹部/细肢缝合，网友持续 AI 二创定型"的说法（上述千龙网、中新网链接）；梗图百科词条另有更具体的"2025 年 AI 换脸大笑奶龙梗图（武打视频换脸 + '老水牛变声器'式狂笑）"版本（[梗图百科·奶蛙](https://gengtu.net/memes/origin/nai-wa/)，本次抓取被 Cloudflare 拦截，细节转引本仓 `vr-games-memes.md` 第 6 节已录题录）。形象共识：凸眼、梨形/黄色躯体、绿白与奶油肚皮、深橄榄细肢、隆起腹部、标志性癫狂大笑。传播形态：抖音/B 站/小红书表情包与二创、上百所高校奶蛙立牌打卡接龙、"最美校园奶蛙大评选"、"奶蛙学"教材与期末考试、虚构"奶蛙大学 21 学院 205 专业"、AIGC 奶蛙博物馆（名画恶搞）、"奶式家族"（奶蛋/奶鼠/奶狗/奶猫/奶兔/奶鱼 + 星座/生肖/字母版）、奶蛙版 MBTI 与《戴珍珠耳环的奶蛙》。
9. **"非商业开源"在中国法下不等于当然合理使用。** 《著作权法》第二十四条的合理使用是封闭列举且须署名、不得影响作品正常使用、不得不合理损害权利人权益（[中国政府网著作权法全文](https://www.gov.cn/guoqing/2021-10/29/content_5647633.htm)，2020-11-11 第三次修正）；"为个人学习、研究或者欣赏"限于个人使用，公开发布的开源项目/商店应用难以援引。标志性的**金庸诉江南《此间的少年》同人案**，经央视网转载报道与广东法院网通报复核：2016 年 7 月金庸诉至广州市天河区人民法院，2017 年 4 月开庭；2018 年天河区法院一审认定不构成著作权侵权但构成不正当竞争，判赔经济损失 168 万元（按《此间》历年版税 560 万元的 30% 计）加合理开支 20 万元、合计 188 万元；上诉后广州知识产权法院 2023-04-23 二审改判构成著作权侵权和不正当竞争、维持 188 万元总额，并允许江南支付按再版版税收入 30% 计算的补偿后再版；2025-09-19 经广东省高级人民法院调解达成全面和解（赔偿已履行、不再原样再版，原一、二审判决签收调解书后失效）（[央视网 2023-05-16](https://news.cctv.com/2023/05/16/ARTIXJ7kWCfagNDyabUFfs4R230516.shtml)、[央视网 2023-05-26](http://big5.cctv.com/gate/big5/news.cctv.com/2023/05/26/ARTI2RxDtJ5VyhzNq1GRNriG230526.shtml)、[广东法院网 2025-09-19](https://www.gdcourts.gov.cn/xwzx/fayuanxinmeiti/content/post_1843458.html)；[维基百科·此间的少年](https://zh.wikipedia.org/wiki/此间的少年) 旧版亦载"广州知识产权法院二审……188 万元"但该句无角标）；判决前的权威法律分析（[人民网转中国知识产权报 2016-11-01](http://ip.people.com.cn/n1/2016/1101/c136655-28825142.html)，上海二中院法官袁博、编剧余飞，2026-12-04 原文复核一致）已区分"仅用姓名/静态要素"与"借用人物关系/情节"两类风险，并指出营销中混淆、搭便车可单独构成不正当竞争。
10. **对本仓的总策略与既有三层策略一致并可细化为工程闸门**：主体作品全部原创同构（原创都市"新霓城 NEO-NEON"、原创黄团角色），只复用不受保护的类型语言与宽松许可代码/字体/音效；玩家自有梗图/音频只经 GazeDrop 本地导入、不建公开 UGC 服务器；官方授权（CDPR/Ubisoft/第七印象）列为赛后商务路线。公开仓库与参赛包中**不得出现** `Kiroshi/歧路司/岐路司/ctOS/DedSec/Cyberpunk 2077/Watch Dogs/夜之城/奶龙/奶蛙` 等品牌词作为标识符、产品名、包名、资源名或文案（本仓 `IP_RENAME_MAP.md` 已把 netsight-mr、gazedrop-xr、neon-coaster-xr 列为 P0 清理对象，本报告提供的是"清理后用什么令牌和组件补回视觉表现力"的答案）。

---

## 详细发现

### 1. 需求侧：为什么这个主题对 PICO Space Pro 特别成立

- **中文社区的情绪引爆点已被本仓取证**：极客湾 2026-12-02 发布的 PICO Space Pro 首发视频（B 站 `BV1KJkvzvEfP`）片尾内部 MR 演示 `CyberDeck`（演示主体位于 07:14–07:57）在 07:29–08:00 段弹幕密度全片最高（与 [geekerwan.md](./geekerwan.md) 第 1、5 节时间轴一致，本轮已核对），弹幕关键词为"看门狗""赛博朋克 2077""歧路司光学义眼""贾维斯""接入米家就能看向设备隔空控制"；该演示未开源，可见源码为 Kotlin（`CyberDeckController.kt`、`QuickhackMenuPanel.kt`、`KiroshiTargetState` 等），视觉是暗色 + 青色 + 切角面板 + 凝视虹膜环 + 长按进度 + 独立视频副窗（【本仓】[geekerwan.md](./geekerwan.md) 第 1–9 节，含逐帧取证与复现命令）。
- **英文社区同样在持续产出该风格的开源作品**：本次 GitHub API 检索 `cyberpunk HUD`、`kiroshi`、`ctOS`、`watchdogs` 等词，2026 年仍有新仓库（如 `cdmorozov/kiroshi-shell` 最近 push 2026-12-01、`riagoncalves/cyberdeck-ui` push 2026-11-06、`TSM-061/ctOS` push 2026-11-01、`Doomeec/discord-quest-hud` 2026-11-14 更新；以上星标/许可本轮经 GitHub API 复核与表中快照一致）；HN Algolia 检索到 Show HN "A cyberpunk HUD overlay for Discord in pure Vanilla JavaScript"（2026-10-07 发帖，[github.com/Doomeec/discord-quest-hud](https://github.com/Doomeec/discord-quest-hud)）与 "Show HN: TrafficVision.live – Watch public cameras with a cyberpunk HUD"（2025-12-25 发帖，[trafficvision.live](https://trafficvision.live/)）等项目。**事实核查注记（2026-12-04）**：TrafficVision.live 现返回停运公告页，称站点运营仅一年余即关闭、付费订阅已取消退款、账号与保存数据将于 2026-12-22 永久删除，并声明与 Omnibond Systems LLC 的 TrafficVision 产品无关；故该链接只能作为 HN 题录与题材热度证据，不能再当作在营项目或可访问 Demo 引用。
- **PICO Space Pro 的硬件能力与该 UI 语言天然匹配**：眼动追踪可做"凝视锁定"（Kiroshi 扫描的核心动作）、裸手/手柄可做捏合确认与空中菜单、彩透 MR 可把 HUD 锚定在真实设备/房间上、分体计算单元 + Android 16 支持 AGSL `RuntimeShader`（API 33+）做实时扫描着色。本仓 `netsight-mr` 已有原创实现（见第 4 节）。
- **结论**：需求真实、时间窗好（赛期 2026-12-19 截止前）、工程底座齐备；风险不在技术而在 **IP 清洁与许可合规**，这正是本报告的重点。

### 2. 开源 UI/HUD 套件与复刻项目盘点（2026-12-04 GitHub API 快照）

下表按"对本仓的可借鉴度"排序。许可列以 GitHub API `license.key` 与仓库实际 LICENSE 文件交叉核对；**API 显示 none 但 README 徽章声称 MIT 的，已单独标注风险**。

| 仓库 | 星 | 许可（实测） | 技术栈/形态 | 可复用什么 | 风险与注意 |
| --- | ---: | --- | --- | --- | --- |
| [TSM-061/ctOS](https://github.com/TSM-061/ctOS) | 320 | GPL-3.0 | QML，Linux rice：ctOS 风格登录 greeter/锁屏、菜单栏（重写 Quickshell）、kitty 主题、fastfetch DeadSec ASCII | **交互与布局参考**：模块化 FUI 组件拆分、红/青 ctOS 配色、登录转场；其 README 有标准 Legal 免责声明范本 | GPL 传染性：代码不可拷入 MIT/Apache 应用；仓库自述"non-commercial, fan-made tribute"，ctOS 名称/品牌/Logo 归 Ubisoft |
| [gwannon/Cyberpunk-2077-theme-css](https://github.com/gwannon/Cyberpunk-2077-theme-css) | 278 | GPL-3.0 | CSS3 主题 + 9 个 CodePen 示例（按钮/表单/滚动条/图框/标题/树/全元素） | 纯 CSS 切角按钮、图框、表单的实现思路与 CodePen 调参 | GPL-3.0；README 推荐字体为 Advent Pro/Barlow/Tomorrow/Oxanium（均 Google Fonts，需各自核 OFL/Apache）；名称直接含游戏名 |
| [govizlora/optical-breacher](https://github.com/govizlora/optical-breacher) | 606 | **无 LICENSE** | TypeScript PWA：摄像头 + OCR 解 Cyberpunk 突破协议小游戏，暴力+剪枝求解，可离线安装，[在线 Demo](https://govizlora.github.io/optical-breacher/) | "摄像头识别矩阵 → 求解"的产品形态与算法思路（本仓 NetSight/眼动小游戏可参考玩法） | 无许可 = 保留所有权利，**不得复制代码/资源**；主题直接基于游戏 minigame，CDPR 准则下独立 App 属需批准情形 |
| [alddesign/cyberpunk-css](https://github.com/alddesign/cyberpunk-css) | 87 | MIT | 纯 CSS 组件库 + [在线 Demo](https://alddesign.github.io/cyberpunk-css/demo/)，2025-01 后未更新 | 可直接 vendored 的 MIT CSS 组件（按 MIT 保留版权声明） | 库名/文案含 Cyberpunk 2077；复用代码可以，但发布产品仍须原创命名与免责 |
| [Stevee87/Tactical-Radar-System-ESP32-P4-elcrow-Display](https://github.com/Stevee87/Tactical-Radar-System-ESP32-P4-elcrow-Display) | 231 | MIT | ESP32-P4 + LiDAR + 24GHz mmWave 融合，360° 房间映射 + cyberpunk HUD 显示 | 与 NetSight"真实传感器 + 雷达 HUD"路线高度同构，硬件协议/融合思路可参考 | 硬件项目，与 PICO 无直接代码复用；描述含 cyberpunk HUD 风格词 |
| [leoafarias/vizor](https://github.com/leoafarias/vizor) | 54 | MIT | Flutter Sci-Fi/Cyberpunk UI Kit（CyberContainer 切角框、CyberButton 多层渐变、打字效果、Sound Provider 规划） | 切角容器/按钮的组件 API 设计；若未来有 Flutter 客户端可直接依赖 | 最后 push 2020-10，组件不全（解码效果/主题 Provider 未完成）；PICO 原生主栈是 Kotlin/Spatial 与 Web，仅作设计参考 |
| [cdmorozov/kiroshi-shell](https://github.com/cdmorozov/kiroshi-shell) | 15 | MIT | Hyprland + Quickshell（QML/Lua）Fedora 桌面：顶栏遥测、编号启动器、kanji 标签、RADIOPORT 媒体卡、桌面诊断 HUD、锁屏；一键安装且备份/可回滚 | **HUD 信息架构与"可回滚安装器"工程范式**；克制的 muted navy/teal 而非 loud neon 的配色路线 | 名称含 Kiroshi；MIT 代码可借鉴但品牌词必须替换；Linux 桌面栈不能直接移植 Android |
| [Tommy00748/dsh-theme-cyberpunk2077](https://github.com/Tommy00748/dsh-theme-cyberpunk2077) | 42 | **npm 元数据 MIT；GitHub 根目录无 LICENSE 文件**（2026-12-04 实测 contents 仅 README/assets/lib/package.json 等） | DeepSeek Harness Web UI 主题：NC 黄 `#FCE300` × 霓虹青 `#00F0FF`、45° 切角、CRT 扫描线、Kiroshi 式悬停锁定、战斗 HUD、**Web Audio 全合成音效**、彩蛋、逐特效开关、`prefers-reduced-motion` 收敛；npm 包 `dsh-theme-cyberpunk2077`（`npm view` 显示 license=MIT、version 0.1.3） | **最贴近本仓 Web 栈的完整参考**：令牌取值、锁定交互、合成音效架构、可访问性收敛、控制面板 | 许可一致性存疑（仓库缺 LICENSE 文件，虽 package.json/npm 声明 MIT）——复用前应向作者确认或只学架构；品牌词与"夜之城"文案不可搬 |
| [riagoncalves/cyberdeck-ui](https://github.com/riagoncalves/cyberdeck-ui) | 2 | MIT | 56 个组件/9 类：霓虹/描边/故障/括号按钮、Glitch Text、Decrypt/Typewriter/Ticker、HUD Card、Radial Gauge、Command Palette、Cyber Grid/Scanlines/Digital Rain/HUD Frame；纯 HTML/CSS + 原生 JS 与 React TSX 双格式、零依赖、原生 `<dialog>/<details>`、键盘支持、尊重 reduced-motion；[文档站](https://cyberdeck-ui.riagoncalves.dev/) | **首选的组件级参考/可复制源**：MIT 且工程质量（可访问性、无依赖、双栈）与本仓 WhiteGlass/设计令牌门禁一致 | 星少、2026-11 新仓，需自行做安全/质量审查；组件视觉是通用 cyber 语言，仍应换原创令牌与命名 |
| [yuzushi-dev/relic-interface-system](https://github.com/yuzushi-dev/relic-interface-system) | 1 | 核心 MIT（LICENSE 实测为 MIT，Copyright 2026）；另有 "RIS Pro" Figma+Next.js 商业版 | Brutalist 战术 HUD/遥测设计系统：Web/React/Tailwind + **Android Jetpack Compose** 双栈、WCAG 2.2 AA、60fps zero-reflow、[Eyewear HUD Optical Simulator](https://yuzushi-dev.github.io/relic-interface-system/eyewear.html) | **与 PICO Kotlin Spatial 栈最对口**：Compose 版 HUD 组件与"眼镜光学模拟"可直接评估移植；其"免费核心 + Pro 商业"双轨也是开源变现参考 | API 许可字段标 other（因双轨），引用具体 Compose 代码前核对仓库 LICENSE 与 Pro 边界；项目极新、星少 |
| [songth1ef/watchdogs-motion](https://github.com/songth1ef/watchdogs-motion) | 13 | 代码 MIT；捆绑数据各有许可（OpenStreetMap ODbL、NASA、Natural Earth） | 用 Canvas 2D + three.js **逐镜头复刻两支 Watch Dogs 预告片**（E3 介绍 + WD2 ctOS 介绍），每帧是时间纯函数、可 scrub/逐帧导出、Blender 解相机、并排/洋葱皮/差分 + SSIM 评分；不含原片 | "用代码逐帧研究 FUI 动效"的方法论与时间轴动画工程；其 README Legal 声明是粉丝学习项目范本 | 明确 fan-made non-commercial study；Watch Dogs/ctOS/DedSec 商标归 Ubisoft；参考视频需自备，不随仓分发 |
| [DavidLibeau/WatchDogsFont.com](https://github.com/DavidLibeau/WatchDogsFont.com) | 18 | CC-BY-4.0（README 声明；仓库根目录无 LICENSE 文件，GitHub API 许可字段为 none） | A-Frame 单页"关于一款字体"，指向 FontSpace 的 **"Hacked"** 字体（[fontspace.com/hacked-font-f28425](https://www.fontspace.com/hacked-font-f28425)），并引用 Ubisoft 官方 DedSec design kits 页面（2026-12-04 实测：旧 `watchdogs.ubisoft.com` 先 301 到 https 同域，再 301 至 `redirection.ubisoft.com/site/entrance?entrance=watchdogs.com/`；[watchdogs.com](https://watchdogs.com/) 本身也 301 至该重定向入口，跟随到底落在 Watch Dogs: Legion 官方页；原 DedSec kit 页已失效） | 找到 Watch Dogs 风格字体线索（Hacked）与"官方曾发布 DedSec 设计工具包"的史实 | CC-BY-4.0 要求署名；Hacked 字体许可本轮已在 FontSpace 页面核实为 CC-BY（可商用、须署名字体名 "Hacked" 与作者 David Libeau），但该字体是 Watch Dogs Logo 的复刻，商标风险不因字体许可消除；官方 kit 链接腐烂，许可不可考 |
| [Doomeec/discord-quest-hud](https://github.com/Doomeec/discord-quest-hud) | 3 | MIT | 纯 Vanilla JS 的 Discord 任务面板 HUD 油猴脚本：10 种布局（Classic/Vertical/Ribbon/Slant/Blob/Cascade/Cube/**Holo 色差扫描**/**Pip-Boy/CRT 单色**/Mecha Hexagon）、雷达/菱形几何、Web Speech 语音 | HUD 布局变体库与 CRT/Holo 两种滤镜参数参考 | 含 Discord 自动化/自动领奖等灰色功能，本仓只参考视觉层，不碰自动化 |
| [albint3r/cyber-punk-tool-kit-ui](https://github.com/albint3r/cyber-punk-tool-kit-ui) | 2 | MIT | Flutter 包 `cyber_punk_tool_kit_ui 0.0.1`：CyberContainerOne/Two 斜切框、SingleDiagonalContainer、CyberButton 多层渐变 | 与本仓 `vr-games-memes.md` 第 6 节引用的 `AlbertoOrtizAscencio/cyber-punk-tool-kit-ui` 同名；**原作者账号 `AlbertoOrtizAscencio` 与仓库本次 API 均 404**，现仅见此同名仓（2023-08 后未更新），引用链接需更新并核对是否同一代码 | 包名/描述直接挂靠 Cyberpunk 2077；Flutter 栈与本仓主栈不符 |
| [hi-godot/cyberpunk-hud-demo](https://github.com/hi-godot/cyberpunk-hud-demo) | 25 | **无 LICENSE** | Godot 4 赛博 HUD demo（用 godot-ai MCP + Claude Code 构建） | Godot 路线（若未来用 Godot for Android/XR）的视觉 demo 参考 | 无许可；AI 生成代码的权属与训练来源也需留意 |
| [WorldlineChanger/kiroshi_crowd_scanner_CHS](https://github.com/WorldlineChanger/kiroshi_crowd_scanner_CHS) | 2 | **无 LICENSE** | Nexus Mods `Kiroshi Opticals - Crowd Scanner`（[mods/1654](https://www.nexusmods.com/cyberpunk2077/mods/1654)，需 [redscript](https://www.nexusmods.com/cyberpunk2077/mods/1511)）的简体中文汉化，替换 `texts.reds`；扫描 NPC 可获生平轶事/童年/网络痕迹 | **Kiroshi 扫描"信息层"的产品设计参考**：扫描结果不是参数表而是人物故事卡——本仓 NetSight 扫描真实设备时可借鉴"设备档案卡"叙事 | 汉化仓无许可；MOD 本体受 CDPR EULA/Mod 政策与 Nexus 规则约束；Nexus 页面本次 WebFetch 403 未取正文 |
| [MrXiaoM/KiroshiOptics](https://github.com/MrXiaoM/KiroshiOptics) | 0 | AGPL-3.0 | "（制作中）Cyberpunk 2077 歧路司光学义眼在 Minecraft 服务端的实现" | 说明 Kiroshi 扫描玩法跨引擎移植的社区热情 | AGPL 强传染 + 直接使用品牌名；仅作需求证据 |
| [ClearanceClarence/Kiroshi-Deep-Scan-Protocol](https://github.com/ClearanceClarence/Kiroshi-Deep-Scan-Protocol) / [Moonie8t7/KiroshiTargetingProtocol](https://github.com/Moonie8t7/KiroshiTargetingProtocol) | 0 | MIT | 两个 CP2077 Mod：扩展 Kiroshi 揭示 NPC 犯罪记录/义体登记/财务；智能武器阵营感知锁定 | 扫描信息架构（深扫字段、锁定协议）参考 | 游戏 Mod，受 CDPR Mod 条款约束；品牌词不可进入本仓 |
| [Kurogrid/neondeck-extension](https://github.com/Kurogrid/neondeck-extension)（3★ MIT，Firefox/Chrome 新标签 HUD 仪表盘）、[echelong/cobalt-cockpit](https://github.com/echelong/cobalt-cockpit)（9★ MIT，Claude Code 任务控制赛博 HUD）、[Zaid2044/project-chimera](https://github.com/Zaid2044/project-chimera)（9★ 无许可，MediaPipe 手势 + Gemini 语音 Pygame HUD）、[IBahaaaldin/navbar-cyber-hud](https://github.com/IBahaaaldin/navbar-cyber-hud)（无许可，Canvas 雷达 + CRT 终端 + Web Audio） | — | 混合 | 浏览器扩展/桌面/手势 HUD 小项目群 | 证明"赛博 HUD + 真实数据/手势/语音"是 2026 年 vibe coding 高频题材，可作为交互细节的横向参考 | 多数无许可或个人项目，只看思路 |
| [kiroshi-optics.com](https://kiroshi-optics.com/) | — | 网站未声明许可/运营者 | 双语（英/日）**沉浸式虚构公司站**：Kiroshi MK.3/Cockatrice/Clairvoyant/Professional 四条产品线、规格、升级模块、隐私、安装、企业销售、服务中心；全 in-universe 叙事（Night City、NCPD、ripperdocs、Arasaka），页脚 `KIROSHI OPTICS © 2077`，Cloudflare 邮箱混淆；**无 CDPR 归属、无粉丝免责声明、无源码/下载** | 这是"ARG 式世界观包装"的高水平范例：用虚构产品页给 HUD 项目做世界观入口 | **反面合规样本**：刻意不声明非官方、直接使用 Arasaka 等设定且无免责，公开仓库不应模仿这种"冒充官方/模糊归属"的做法（本仓 `cn-social.md` 也记录过冒充官号被发律师函的社区教训） |

**Nexus Mods 侧的生态事实**：`Kiroshi Opticals - Crowd Scanner` 是该题材最知名的 Mod 之一（mods/1654，另有波兰语版 mods/23540 等多语言版本，见 [Nexus 搜索结果题录](https://www.nexusmods.com/cyberpunk2077/mods/23540?tab=images)）；CDPR 对 Mod 的官方态度是允许符合游戏 EULA 的 Mod（[CDPR 粉丝准则](https://www.cdprojektred.com/en/fan-content)明确 "Mods that comply with the relevant game's EULA"，并提供官方 REDmod EULA），但**为其他游戏制作或作为独立产品分发的 Mod/游戏需事先批准**。

### 3. 设计令牌取证：颜色、字体、几何、动效与可访问性

#### 3.1 颜色（社区提取值，非官方规范）

- [I Love Hue《Cyberpunk 2077 3-Color Combination》](https://ilovehue.co/palette/3-color/cyberpunk-2077/)（【社区/设计指南】，页脚 © 2026）给出最常被引用的一组：基色 `#fcee0a`（Chrome yellow，标题/主标签，约 60%）、`#00f0ff`（Neon cyan，交互/数据，约 30%）、`#ff003c`（Electric crimson，告警/紧急，约 10%）、背景 `#0a0a0a` 或更深；并提示黄-青对比仅约 1.16:1、黄-绯红约 3.26:1，**霓虹色不可用于正文小字组合**，三色同框主要留给主视觉。
- [Curio 设计分析](https://designbycurio.com/learn/cyberpunk-2077-screen)（【社区分析】，页面标注 Updated 2026-05-18）描述游戏内语义角色：荧光黄=任务标记/黑客目标/关键信息与品牌主色（CDPR 美术刻意选择"加州风格"黄以区别于俗套红蓝赛博）；蓝/冷青=装备/数据碎片/选中子菜单；红/热品红=默认 HUD 文字、装饰框与"不可执行"反馈——并批评红色被同时用于装饰与错误态导致语义冲突。**这条教训直接适用于本仓：绯红只留给危险/审批/错误，不要拿红色做普通装饰文字。**
- [designmd.app 的 Cyberpunk DESIGN.md](https://designmd.app.br/library/cyberpunk/)（MIT，导入自 [ara-mkr/claude-artisan](https://github.com/ara-mkr/claude-artisan) commit `ae6d3ad`，2026-08-30）给出可直接转成 CSS/Kotlin token 的完整值：背景 `#05010d`、表面 `#0d0221`/`#160a2b`、正文 `#e8f9ff`、弱文本 `#7a8fa6`、主青 `#00fff5`、红 `#ff003c`、品红 `#ff00e6`、黄 `#faff00`；glow `0 0 6px #00fff5, 0 0 18px rgba(0,255,245,.6)`；扫描线 `repeating-linear-gradient(0deg, rgba(0,255,245,.05) 0 1px, transparent 1px 3px)`；圆角 0/2/4px；动效缓动 `steps(3,end)` 与 `steps(2,jump-none)`；并内置 WCAG AA、可见焦点、键盘导航与 `prefers-reduced-motion` 检查清单。
- 2026 年最新中文社区主题 `dsh-theme-cyberpunk2077` 的取值为 NC 黄 `#FCE300` / 霓虹青 `#00F0FF` / 玫红 / 近黑夜蓝底（[README](https://github.com/Tommy00748/dsh-theme-cyberpunk2077)），与 `#FCEE0A` 略有差异——说明"赛博黄"是一个色族而非唯一值，本仓应定义自己的令牌（建议以 `#F5C518` 类原创琥珀黄或直接采用 `#FCEE0A` 作为"风格参考色"并在 CREDITS 注明取色来源，产品名与品牌仍原创）。

#### 3.2 字体（合规路径已核验）

- 第三方指认的游戏字体搭配：**Rajdhani**（印度 Type Foundry，2014，窄体、平切竖边、切角、紧凑字宽，适合密集数值列）为主；**Orbitron**（Matt McInerney 设计的几何无衬线，Eurostile/Bank Gothic 的免费替代）为次要显示字；官网用 Refinery、Blender；谱系上接 Microgramma（1952）/Eurostile（1962）（[Curio](https://designbycurio.com/learn/cyberpunk-2077-screen)）。
- 本次在 [google/fonts](https://github.com/google/fonts) 官方仓库逐一核验：[`ofl/rajdhani/OFL.txt`](https://github.com/google/fonts/tree/main/ofl/rajdhani)（含 Regular–Bold 五个字重 TTF）、[`ofl/orbitron/OFL.txt`](https://github.com/google/fonts/tree/main/ofl/orbitron)（可变字重）、[`ofl/sharetechmono/OFL.txt`](https://github.com/google/fonts/tree/main/ofl/sharetechmono)、[`ofl/chakrapetch/`](https://github.com/google/fonts/tree/main/ofl/chakrapetch)（含 Bold 与斜体）均为 SIL OFL 1.1。**OFL 允许商用、嵌入 APK、随开源仓库再分发，唯一限制是不能单独售卖字体本身、改名后不得继续用原名**——这是本仓赛博主题的首选字体栈：显示 `Orbitron`/`Rajdhani 700` 大写加字距，密集数据 `Rajdhani/Chakra Petch`，数值/日志 `Share Tech Mono`。
- 风险字体：[DaFont "Cyberpunk Is Not Dead"](https://www.dafont.com/cyberpunk-is-not-dead.font)（Mihajlo Vitezović，2011-01-18 首次收录，`CIND.otf` 233 字形，47,775 下载，分类 Techno > Sci-fi，页面标"100% Free"但**无商用许可条款、未声明与 CDPR 关联**）。它早于游戏 9 年，是类型字体而非游戏字体，但许可口径不足以进入商业/参赛包；按本仓 `ASSET_LICENSE_POLICY.md` 第 2 节"轨道 B（非商业学习轨）"管理，或干脆用 OFL 栈替代。Watch Dogs 风格的 "Hacked" 字体见 [FontSpace 条目](https://www.fontspace.com/hacked-font-f28425)（经 [WatchDogsFont.com 仓库](https://github.com/DavidLibeau/WatchDogsFont.com) 引用）；本轮（2026-12-04）已在 FontSpace 页面逐字核实其许可原文："This font is a recreation of the Watch Dogs (Ubisoft game) logo but you can use it for any purpose. The licence is Creative Commons Attribution : commercial use is ok, you have to credit the font \"Hacked\" and its author \"David Libeau\"."——即 CC-BY、可商用、须署名（页面统计该字体创建于 2014-03-26、下载 439,091 次）。字体许可本身清晰，但它复刻的是 Ubisoft 游戏 Logo 字形，进入赛博 HUD 时仍须避开 Watch Dogs/ctOS 品牌语境。
- 工程提示：PICO Android 包内字体走 `assets/fonts/` + 字体台账（`ASSET_LICENSE_POLICY.md` 5.1/5.2 的 `CREDITS.json` 字段），Web 面用 Google Fonts 自托管或打包 woff2（离线/国内网络考虑，见本仓 `OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`）；中文仍需系统字体或开源中文字体（如思源黑体 OFL），赛博风格中文标题可用"切角/描边/故障"CSS/AGSL 效果弥补字形差异，不要使用来源不明的"赛博朋克中文字体"。

#### 3.3 几何、HUD 结构与动效语言

综合 Curio、designmd、cyberdeck-ui 与本仓 geekerwan 逐帧取证，可复用的**不受保护的语法要素**清单：

- **容器**：纯黑→深炭分层底；直角或 0–4px 微圆角；按钮/卡片/面板用 45° 切角（chamfer）；连续边框只用于表格/表单，容器多用 **L 形四角括号**（military targeting / 卫星叠加感）；活动控件用**外霓虹 glow** 而非投影。
- **扫描/锁定**：目标四角括号随凝视进度向内收缩、分段圆弧锁定环、环内进度/计时；扫描线为极淡水平纹理（建议 alpha ≤ 0.06、1–3px 周期）且 `pointer-events` 穿透；边缘色差/透视畸变只用于"义眼投影"语境且可关。
- **数据密度**：紧网格、窄槽、大写宽字距微标签、坐标/数值/状态行、微标签 + 等宽数字；空留白被当作"未使用带宽"——但在 MR 头显里必须服从本仓 WhiteGlass 可读性门禁（60dp 热区、16dp 间距、对比度），不能照搬桌面高密度。
- **Glitch**：水平切片位移/RGB 撕裂只在 hover 过渡、告警、加载、状态切换的**短瞬**出现；`steps()` 跳变；**禁止持续 glitch 动画**（Curio 明确警告），并在 `prefers-reduced-motion` 与头显低闪烁开关下完全关闭（赛博内容闪烁是晕动/光敏风险点，本仓 `vr-games-memes.md` 4.4 已要求低闪烁开关）。
- **声音**：见第 5 节。

### 4. Kiroshi 扫描 UI 的工程拆解与本仓已有资产

Kiroshi（キロシ光学）是《Cyberpunk 2077》设定中的义眼品牌，其扫描界面是"凝视/扫描 → 目标框选 → 数据卡 → 破解菜单"的交互原型；Watch Dogs 的 ctOS 则提供"城市地图节点 → 摄像头/设备 → 接管菜单"的另一套语言。两者在 PICO MR 里合并为极客湾 CyberDeck 的"看向真实设备 → 虹膜环锁定 → 设备卡 → 视频副窗/控制"范式（【本仓】[geekerwan.md](./geekerwan.md) 第 3、9 节）。

**本仓 NetSight 已有的原创、版权清洁实现**（【本仓代码】本机兄弟仓 `netsight-mr` 中的 `android/app/src/main/kotlin/dev/netsight/mr/graphics/OpticsShaders.kt`，仓库 LICENSE 为 MIT；公开文档不写 `/Users/<用户名>/` 绝对路径以避免泄露本机账号名）：

- 文件头明确写道："Original copyright-clean AGSL RuntimeShaders (Android 13 / API 33+ through Android 16 on Space Pro)"，包含三个着色器：
  1. `RETICLE_OPTICS_AGSL`：Kiroshi-inspired 四角收缩战术括号 + 分段光学锁定环；uniform 含 `uLockProgress`，括号半宽从 `uRadius*1.48` 平滑收到 `uRadius`、臂长 0.36→0.50、线宽 2.2→3.4；
  2. `BEZIER_TETHER_AGSL`：发光二次贝塞尔数据连线 + 沿线运动的遥测数据包；
  3. `HOLO_FEED_SCANLINE_AGSL`：严格叠加在**真实解码视频流**上的淡扫描线。
- 调用面覆盖 `NetSightHudScreen.kt`、`NetSightStageScreen.kt`、`VideoStreamWindowScreen.kt`、`HardwareVideoPlayer.kt`、`NetSightViewModel.kt`、`LanRadarDiscovery.kt`、`SignalAdapter.kt`、`NetSightI18n.kt` 等（grep 实测），但品牌词 `Kiroshi/岐路司/歧路司/ctOS` 仍散布在标识符与中文资源中，属 `IP_RENAME_MAP.md` 定义的 P0 清理项。

**与外部最佳实践对照后，尚缺的四层能力**（也是第 8 节点子的依据）：

1. **扫描信息卡**：外部 Crowd Scanner Mod 的核心是扫描后给出结构化"档案"（生平/痕迹/标签），`dsh-theme` 有 typewriter/decrypt 文本与锁定态；NetSight 目前有设备卡但缺少"扫描扫过 → 逐行解密出协议/IP/在线时长/信号"的编排。
2. **扫描动效编排**：`cyberdeck-ui` 的 Decrypt/Typewriter/Ticker、`relic-interface-system` 的 motion-lab（60fps zero-reflow）可作参数参考；AGSL 已有环与括号，缺扫描线扫过目标卡的时序与 glitch 确认帧。
3. **声音与触觉反馈**：锁定完成的合成音 + 手柄/手部触觉（本仓 `CONTROLLERS_AND_TRACKERS.md` 有输入抽象）。
4. **可访问性/舒适开关**：低闪烁、关闭扫描线、减弱动效、高对比令牌、凝视只瞄准不提交（本仓 README Top40 第 7 条门禁）。

**命名建议（与 IP_RENAME_MAP 衔接）**：内部令牌/组件统一用中性词——`optics-reticle`（原 Kiroshi 环）、`scan-brackets`、`lock-ring`、`data-tether`、`scanline-overlay`、`device-dossier-card`、主题代号 `neo-neon` / `cyber-hud`；包名与产品名用 `dev.netsight.mr` 等既有原创包名，不新增任何品牌词。

### 5. 音效：合成优先的具体方案与 CC0 来源

- **合成范式（推荐，零资产、零许可风险、体积为零）**：参考 `dsh-theme-cyberpunk2077` 的"Web Audio 实时合成、无音频文件"做法（[README](https://github.com/Tommy00748/dsh-theme-cyberpunk2077)）。在 PICO WebXR/WebSpatial 面用 `AudioContext` 前瞻调度（本仓 `SPATIAL_GAME_STUDIES.md` 已有节奏游戏调度经验），在 Kotlin 原生面可用 `AudioTrack`/`SoundPool` 或合成短音。最小音色配方（原创参数，不模仿任何游戏录音）：
  - 凝视锁定开始：两声短促正弦上滑（如 660→990 Hz，各 40–60 ms，增益包络 0.001→0.12→0）；
  - 锁定完成/扫描确认：三音琶音（如 880/1320/1760 Hz，方波占空比低 + 低通，总长 ≤ 250 ms）+ 轻微噪声扫频；
  - 扫描 tick：2 kHz 方波 15–30 ms、增益 ≤ 0.05，按扫描行节流；
  - 错误/拒绝：160 Hz 锯齿 120 ms + 下行；
  - 空间化：HoloVoice/NetSight 用 `PannerNode`/Android `Spatializer` 把提示音锚到目标设备方向。
  - 全部音效必须有全局静音与音量设置，并避免连续高频（光敏/听觉疲劳）。
- **CC0 素材兜底**：[Kenney Interface Sounds](https://kenney.nl/assets/interface-sounds)（CC0 UI 音，本仓 `free-3d-assets.md` 已列）、[Kenney Impact Sounds](https://kenney.nl/assets/impact-sounds)、本次核验的 [Kenney Sci-fi Sounds](https://kenney.nl/assets/sci-fi-sounds)（CC0 1.0，70 assets，2020-10-11，标签 sci-fi/space/engine）；3D/环境音可用 Kenney `digital-audio`/`music-jingles` 与 Sonniss GDC 2026 大包（许可 v2.0：个人/商业免署名、可随游戏销售，但**不得把音效本身作为素材包再分发、禁止 AI/ML 训练**，见 [free-3d-assets.md](./free-3d-assets.md) 第 7 条与 [Sonniss License](https://sonniss.com/gdc-bundle-license/)）。
- **红线**：不提取/不翻录 Cyberpunk 2077、Watch Dogs、Edgerunners 的任何 UI 音、配乐或电台曲；CDPR 准则对音乐 remix 是"in any circumstances"禁止，且明确部分 Cyberpunk 电台音乐由作曲家/厂牌持有第三方权利（[CDPR 粉丝准则](https://www.cdprojektred.com/en/fan-content)）。奶龙/奶蛙相关的"老水牛变声器狂笑"等梗音频涉及表演者/录音制作者权利与真人声音权，只可作为用户本地导入层（轨道 B），不进公开仓库与商店包。

### 6. 中文热梗档案：奶龙与奶蛙到底是什么

#### 6.1 奶龙（Nailoong）：有明确权利人的母体 IP

- **身份与时间线（【官方/党媒】[人民日报 2026-01-15](http://paper.people.com.cn/rmrb/pc/content/202601/15/content_30132851.html)，记者姜晓丹，本轮正文复核一致）**：奶龙是第七印象文化传媒（深圳）有限公司运营的原创动漫 IP；2017 年谢承恩与团队在深圳成立公司（官网载成立日期 2017-03-29）；2019 年开始构思奶龙形象，经多次尝试后确定"圆头圆脑、憨态可掬"的黄色小龙造型（官网时间线载"2019 年底原创奶龙 IP 开始创作"，短视频正式上线日为 2020-01-22）；**2020 年初第一条奶龙短视频上线并迅速走红**；定位亲子家庭与全年龄，核心情感是"治愈、欢乐"。
- **商业体量（两个时间口径并存，引用时注明日期）**：人民日报 2026-01 口径为全网粉丝超 3800 万、全网流量"破千亿"、合作品牌超 200 家、衍生产品超 2000 个、销往 57 个国家和地区、带动全产业链产值过亿元；千龙网转中国经营网 2026-11-13 与中新网转南方日报 2026-11-27 口径均为全网粉丝超 3900 万、合作品牌超 200 家、衍生 SKU 超 2000 个。
- **权利保护姿态（关键风险事实）**：人民日报同文记载，IP 走红后出现未经授权搭建商场游乐设施（且形象失真、有安全隐患）、截取视频片段、用 AI 工具批量生成低质内容等问题；公司组建专业法务团队，在深圳市知识产权保护中心、市场监管部门指导下依托快速维权机制和专项执法行动维权，并开展海外维权。第七印象官网设有 IP 介绍与创意服务/商业授权板块（[nailoong.com/aboutUs](https://www.nailoong.com/aboutUs/)、[IP Star/Nailong](https://www.nailoong.com/ipStar/Nailong/)、[创意服务](https://www.nailoong.com/business/creativeServices/)）；"奶龙"商标申请/注册号 84596170 本轮已通过[阿里云商标详情](https://tm.aliyun.com/detail/f6aa_84596170_9)与[企查查题录](https://m.qcc.com/brandDetail/7fe3be66354b19be6cbe141655c02bba.html)（企查查移动页对 curl 返回反爬状态，以阿里云条目为准）交叉核验：申请人为第七印象文化传媒（深圳）有限公司，第 9 类（科学仪器，类似群 0901/0907/0908/0921），状态"已注册"，申请日 2025-04-09、注册公告 2025-10-14、专用权至 2035-10-13。
- **常见表情包形态**：3D 黄色小龙的呆萌特写、歪头/大笑/委屈等情绪静态图与 GIF、短视频切片、微信/社交贴纸、亲子动画截图、品牌联名物料。其形象是**受著作权保护的美术作品 + 注册商标**，表情包的合理使用空间主要在个人社交与新闻评论语境，任何产品内内置/分发奶龙形象都需要授权。

#### 6.2 奶蛙：2026 年现象级"野生 IP"

- **起源（两个版本，按证据等级区分）**：
  - 版本 A——"AI 头像畸变说"（【媒体】[千龙网转《中国经营网》2026-11-13](https://ent.qianlong.com/2026/1113/8750750.shtml)（页面标注来源中国经营网，千龙网编辑王大治，转载页未显示原报道记者名，本轮正文复核一致）；[中新网转《南方日报》2026-11-27](http://www.chinanews.com.cn/sh/2026/11-27/10738628.shtml)（南方日报记者周妤洁，中新网编辑徐世傲））：报道均以"网络上流传着一种说法/据粉丝考证"表述——有人用 AI 工具制作"奶龙"智能体头像，模型精度不足、理解提示词时发生畸变，把奶龙暖黄皮肤与圆润身体同青蛙隆起腹部、纤细肢体缝合；形象发布后经大量网友 AI 二创逐渐定型。千龙网稿明确这是"粉丝考证"而非 IP 方官方披露。
  - 版本 B——"AI 换脸大笑梗图说"（【社区】[梗图百科·奶蛙词条](https://gengtu.net/memes/origin/nai-wa/)；本次直接抓取返回 Cloudflare "Just a moment" 挑战页（HTTP 200 但仅 5.6KB 验证页），正文未能读取；细节转引本仓 [vr-games-memes.md](../claude-brainstorm/vr-games-memes.md) 第 0、6 节的已录题录（相对路径本轮已修正））：起源于 2025 年"AI 换脸大笑奶龙"梗图——一段武打视频被换成奶龙形象，再配"老水牛变声器"式狂笑音效；网友随后用 AI 把奶龙视觉母体与蛙形缝合，定型为凸眼绿白、奶油肚皮、深橄榄细肢的黄色梨形抽象蛙。
  - 两版本在时间上可衔接（2025 换脸狂笑梗 → 2026 AI 头像畸变与全平台爆发），但**本报告不把任一版本当作已证实的唯一起源**；Neta 奶蛙百科（`neta.art/app/milk-frog-wiki`，本仓既有调研记录页面 v12，2026-09-24 发布/2026-11-08 更新）提供了更细的传播时间线；事实核查轮（2026-12-04）重新抓取该页，其标题与正文仍载明"奶蛙百科……与 94 件名画馆藏""94 件正式馆藏、16 个展厅"及"2025 · AI 换脸奶龙 + 武打视频 + 老水牛变声器"起源叙述，与本仓记录一致（120 件卡包/120 枚集邮册的具体数量未在本次提取正文中逐项复核）。
- **形象共识（两篇主流媒体一致）**：凸眼睛、梨形身材、表情常常十分癫狂（中新网）；青蛙/爬行动物式丑萌体态、隆起腹部、纤细肢体、阴郁质感、标志性癫狂大笑（千龙网）；保留"奶"字命名与奶龙视觉母体，是对奶龙 IP 的民间解构与再编码。
- **传播与参与式形态（2026 年 9–11 月）**：
  - 平台：抖音、B 站、小红书及中文社群评论区；形式含表情包、二创、游戏、App、大量衍生表情包（千龙网）。
  - 线下行为艺术：全国上百所高校学生自发打印/流转奶蛙立牌，"发现—打卡拍照—接龙搬运"；香港中文大学学生发帖"上完课急匆匆赶来就是为了拍一张奶蛙"并配教学楼巨型立牌照片；海外高校华人留学生参与（中新网）。
  - 评选与流量："最美校园奶蛙大评选"；抖音国画博主、苏绣博主奶蛙主题内容分别获约 24.1 万、20.4 万点赞（千龙网）。
  - 伪制度文本梗：粉丝编"奶蛙学"教材、组织"2026–2027 学年度第一学期期末考试"并晒考分；虚构"奶蛙大学"设 21 个学院、205 个专业（千龙网）。
  - 数字展馆：技术爱好者用 AIGC/Web 交互/3D 搭建"奶蛙博物馆/艺术馆"，把奶蛙与《蒙娜丽莎的微笑》《最后的晚餐》《创造亚当》《星空》《呐喊》等名画融合（两篇报道均点名 5 幅）；本仓既有调研记录 Neta 版宣称 94 件名画、16 展厅、120 件卡包、120 枚集邮册（【社区】Neta 页面，非开源、无授权声明，仅作产品结构参考）。
  - 家族化模板："奶蛋/奶鼠/奶狗/奶猫/奶兔/奶鱼"奶式家族，以及十二星座版、十二生肖版、26 字母版；奶蛙版 MBTI、《戴珍珠耳环的奶蛙》（中新网/千龙网）。
  - 受众与情绪：千龙网/中国经营网报道原文即称奶蛙受众"以 05 后和 10 后为主导"，癫狂、丑萌、反规训是年轻人宣泄现实压力的"电子嘴替"（【媒体】表述，本轮复核原文一致；本仓 [vr-games-memes.md](../claude-brainstorm/vr-games-memes.md) 第 6 节亦采此口径）。
- **商标线索（证据不足，列入待验证）**：WebSearch 题录显示头条号"品牌宝"文章《全网刷屏玩梗的"奶蛙"火出圈，却被人抢先注册成了商标？》（[头条链接](http://m.toutiao.com/group/7714955727290303026/)，跳转 `www.toutiao.com/article/7714955727290303026/`）；事实核查轮（2026-12-04）再次 curl 该链接，HTTP 200 但返回无正文的 JS 壳页（页面中无"奶蛙"正文内容），**申请人、类别、申请号、状态仍未获一手核验**。可确认的是"奶龙"商标 84596170 已注册（第 9 类，申请人为第七印象，详见 6.1 节与[阿里云商标详情](https://tm.aliyun.com/detail/f6aa_84596170_9)）。这意味着：即使奶蛙是网友集体创作、无单一权利人，其名称也可能已被第三方申请商标，且其形象与奶龙母体高度关联——**使用"奶蛙"字样或近似形象的风险是双重的（奶龙著作权/商标 + 抢注商标）**。

#### 6.3 可抽象的"梗结构"与不可搬运的"具体表达"

| 梗的层次 | 可安全借鉴（不受保护的结构/情绪/通用母题） | 不可搬运（他人权利的具体表达） |
| --- | --- | --- |
| 奶蛙 | 丑萌、癫狂大笑的情绪符号；"抽象/反规训"气质；名画恶搞的**玩法结构**；校园考试/大学的伪制度梗；家族化/字母/生肖模板化方法；立牌打卡的线下行为 | 奶蛙的具体造型（凸眼黄梨蛙+奶油肚皮+深橄榄细肢的特定组合与 AI 定型图）、"奶蛙/奶龙"名称与 Logo、Neta 博物馆的内容/代码/馆藏图、相关狂笑音频与真人换脸 |
| 奶龙 | "黄色圆龙+治愈陪伴"的通用萌物方向（须做出独立三视图与设定）；短视频表情包传播节奏；亲子/全年龄定位 | 奶龙角色形象、名称、第七印象官方素材、联名品牌物料、官方表情包 |
| 赛博 HUD | 切角/L 括号/扫描线/锁定环/三色令牌/凝视进度/解密文本等类型语法；Kiroshi/ctOS 的**交互范式**（凝视→锁定→档案卡→接管） | "Cyberpunk 2077""Kiroshi/歧路司""ctOS""DedSec""Watch Dogs""Night City/夜之城""Arasaka/荒坂"等名称与标识；游戏 UI 的具体像素布局、Logo、原画、截图、字体（游戏定制字体）、音频/原声；Nexus Mod 的文件与汉化文本 |
| 名画母题 | 《蒙娜丽莎》《呐喊》《星月夜》等**公有领域画作的母题**可原创矢量/色块重绘并标注母题名 | 现代博物馆摄影/高清扫描版本、他人改编图、Neta 奶蛙博物馆的二次创作内容 |

### 7. 法律与许可：非商业开源粉丝项目的合理使用边界

#### 7.1 权利方官方规则（一手）

- **CDPR 粉丝内容准则**（[官方页面](https://www.cdprojektred.com/en/fan-content)，页面标注 Last updated December 10, 2020；2026-12-04 抓取为现行英文页）要点：
  - 允许"nearly any kind of fan content within reason"，列举游戏视频/直播、同人画、Cosplay、截图/壁纸/个人海报、社区站、与游戏配合的 overlay 等配套软件、符合 EULA 的 Mod；
  - **"No commercial usage"为基线**：可接受与作品相关的合理捐赠，但不得收费/付费墙；视频/直播可走 YouTube/Twitch 等平台伙伴计划；CDPR 音乐的翻唱可按视频规则变现，但**"we don't allow remixes in any circumstances – sorry!"**；
  - 必须在粉丝作品中清晰标注非官方、未获 CDPR 批准/背书；不得暗示官方支持；**社区域名不得包含游戏或公司名称/商标**（`Cyberpunk2078.com` 被点名）；
  - 游戏内容（角色、设定、玩法、外观）所有权始终归 CDPR；游戏 footage/过场不得用于与游戏无关的视频（如 MV 背景）；使用游戏中真实品牌/人物形象须自行取得许可；
  - **"Please do not make a video game or any mobile app that uses, is related to, or is based on our games."** 为其他游戏制作的 Mod 或作为独立产品分发的 Mod/游戏需事先邮件批准；
  - 粉丝原创内容归创作者，但授予 CDPR 非独占、永久、不可撤销、全球、可再许可、免版税的使用许可；违规内容（歧视/诽谤/违法等）禁止；准则与 EULA/用户协议冲突时以后者为准；更新发布 30 天后生效；疑问发 `legal@cdprojektred.com`，沉默不构成批准。
  - **对本仓的含义**：我们的作品是"受赛博朋克类型美学启发的原创 MR 应用"，不使用 CDPR 任何资产/名称、不基于其游戏内容，属于准则鼓励的"fan art / 社区创作"精神的**原创同构作品**，而非"based on our games"的衍生游戏；但只要仓库/宣传中出现 Kiroshi/Cyberpunk 2077 品牌词或官方资产，就会从"风格致敬"滑入准则禁止区。文档类调研报告（本报告）属于评论/研究性质的引用，应保留来源与链接、不复制大段官方素材。
- **Ubisoft/Watch Dogs**：本次未能取得 Ubisoft 官方粉丝内容政策原文（旧 DedSec design kits 页面已重定向至 [watchdogs.com](https://watchdogs.com/)），列入待验证。可观察到的社区通行做法是在项目 README 放置标准声明——[TSM-061/ctOS](https://github.com/TSM-061/ctOS)："This project is a non-commercial, fan-made tribute. The ctOS name, branding, and logos are trademarks and/or copyrights of Ubisoft Entertainment. This software is not affiliated with, endorsed by, or supported by Ubisoft. All visual assets inspired by the Watch Dogs universe are used strictly for aesthetic and creative purposes."；[songth1ef/watchdogs-motion](https://github.com/songth1ef/watchdogs-motion)："Fan-made, non-commercial study. Watch Dogs, ctOS and DedSec are trademarks of Ubisoft; this project is not affiliated with or endorsed by Ubisoft. Code: MIT." 这两份声明可作为本仓未来若做"明确致敬页"时的措辞参考，但**声明不能替代授权，也不能洗白商标性使用**。
- **第七印象/奶龙**：官网有授权与创意服务入口（[nailoong.com](https://www.nailoong.com/aboutUs/)）；人民日报报道的积极维权记录表明其对商业化侵权与 AI 批量内容执法明确。媒体对"奶蛙"的包容表态针对的是民间玩梗生态，且报道本身建议 IP 方"在严守商业授权红线的前提下接纳转化"——**开源项目即使非商业，只要在公开仓库/商店中使用奶龙/奶蛙形象或名称，仍可能被认定为未经许可的改编/商标使用；若未来商业化（赛事奖金、商店付费、赞助），风险进一步升高。**

#### 7.2 中国法框架与判例

- **合理使用是法定封闭列举**：《著作权法》（2020-11-11 第十三届全国人大常委会第二十三次会议第三次修正，[中国政府网全文](https://www.gov.cn/guoqing/2021-10/29/content_5647633.htm)；国家法律法规数据库条目 [flk.npc.gov.cn](https://flk.npc.gov.cn/detail?id=ff808081752b7d430175e4766bab1557)）第二十四条规定，在法定情形下使用已发表作品可不经许可、不付报酬，**但应当指明作者姓名/名称、作品名称，并且不得影响该作品的正常使用，也不得不合理地损害著作权人合法权益**；与本主题最相关的是第（一）项"为个人学习、研究或者欣赏"（仅限个人范围）、第（二）项"为介绍、评论某一作品或者说明某一问题，在作品中适当引用"（本调研报告与开发文档的引用应走这一项：短引用、注明出处、不替代原作品）、第（九）项免费表演（与游戏内使用无关）。**公开发布的开源软件/商店应用不属于"个人学习"，也很难把整套 HUD 复刻主张为"适当引用"。**
- **同人第一案的警示**：金庸 2015 年发现《此间的少年》使用其武侠小说人物（郭靖、黄蓉、杨康、令狐冲、乔峰等，二审报道称涉及 60 多个角色组成的人物群像），2016 年 7 月诉至广州市天河区人民法院、索赔 500 万元，2017 年 4 月开庭。事实核查轮依据[央视网转《扬子晚报》2023-05-16 报道](https://news.cctv.com/2023/05/16/ARTIXJ7kWCfagNDyabUFfs4R230516.shtml)、[央视网 2023-05-26 报道](http://big5.cctv.com/gate/big5/news.cctv.com/2023/05/26/ARTI2RxDtJ5VyhzNq1GRNriG230526.shtml)与[广东法院网 2025-09-19 和解通报](https://www.gdcourts.gov.cn/xwzx/fayuanxinmeiti/content/post_1843458.html)，将程序与金额核验如下：**2018 年广州市天河区人民法院一审**认为人物元素脱离情节后仅属抽象相似、不构成著作权实质性相似，故未认定著作权侵权，但认定构成不正当竞争；判令停止出版发行、销毁库存，赔偿经济损失 168 万元（按《此间》历年出版版税 560 万元的 30% 计算）及为制止侵权的合理开支（律师费）20 万元，合计 188 万元，北京联合出版公司、北京精典博维就其中 33 万元承担连带责任。双方上诉后，**广州知识产权法院于 2023-04-23 二审下判**，改判 60 多个人物组成的群像整体体现金庸的选择与安排、属著作权法保护的"表达"，认定被诉行为分别构成著作权侵权和不正当竞争，维持 188 万元赔偿总额；二审未支持停止侵权、销毁库存与赔礼道歉，改为《此间》在支付经济补偿（酌情按再版版税收入的 30%）后可再版。二审后双方均向广东省高级人民法院申请再审，**2025-09-19 经广东高院多次调解达成全面和解**：各方同意不以"剽窃"定性，江南承认创作时未事先取得改编许可并对金庸造成损害、原二审赔偿已履行，同意不再原样再版、未来再版不再使用金庸作品独创人物名称及相关内容；调解书签收后原一、二审判决均不再发生法律效力。[中文维基百科条目](https://zh.wikipedia.org/wiki/此间的少年)（本报告来源表所引 oldid=77236173，2023-05-14 版本）仅以一句无角标的"广州知识产权法院近日二审判决……判江南赔偿人民币 188 万元"概括，与上述权威报道一致但缺少审级与金额构成细节；裁判文书网判决书原文仍建议在合规流程中复核。判决前的权威分析（[人民网转《中国知识产权报》2016-11-01](http://ip.people.com.cn/n1/2016/1101/c136655-28825142.html)，本轮原文复核一致）中，上海市第二中级人民法院法官袁博将同人分两类：①仅用人物姓名、性格等静态要素——姓名难以构成作品、性格属"思想"范畴，著作权法上难认定侵权，**但若营销中不与原作足够区分、导致消费者混淆或搭载他人商誉，可构成不正当竞争**；②使用姓名+性格+复杂人物关系/情节——属演绎作品，易侵犯改编权、修改权、保护作品完整权，且超出"适当引用"。编剧余飞则强调：非盈利、善意、小范围自娱的同人可与原作良性互动；**不经授权并以此谋取名利即属恶意抄袭**。
- **商标与反不正当竞争维度**：即使代码/美术全部原创，把产品命名为"Kiroshi Scanner""奶蛙 VR""Cyberpunk HUD"并在商店/仓库宣传中使用他人商标，可能构成商标侵权或不正当竞争（金庸案二审即同时认定两项）；"奶蛙"商标抢注报道若属实，还存在撞上新注册商标权人的风险。本仓 `IP_RENAME_MAP.md` 的商标词扫描与 `ASSET_LICENSE_POLICY.md` 7.2 的命中分类（triage 口径）正是为此设的工程闸门。
- **开源许可维度的实操要点**：
  - GitHub 上**没有 LICENSE 文件的仓库 = 默认"保留所有权利"**（GitHub 文档：公共仓库可见源码但他人无复用许可）；本次盘点中 optical-breacher、hi-godot demo、kiroshi_crowd_scanner_CHS 等均属此类，只能学习思路；
  - GPL-3.0/LGPL/AGPL 代码与本仓 MIT/Apache 应用存在传染/兼容性约束（`ASSET_LICENSE_POLICY.md` 7.3 已有口径）：`ctOS`、`Cyberpunk-2077-theme-css`（GPL-3.0）、`KiroshiOptics`（AGPL-3.0）**不得拷贝代码**，可作为交互/视觉参考或在隔离的 GPL 学习仓中使用；
  - MIT/Apache/CC0/OFL/CC-BY 可复用但须履行义务：MIT/Apache 保留版权声明与许可文本；CC-BY（如 WatchDogsFont.com）署名；OFL 字体随包分发并保留 OFL.txt；CC0 无需署名但建议在 `CREDITS.json` 致谢；
  - 注意"README 徽章写 MIT 但仓库无 LICENSE 文件"的不一致（dsh-theme），以及"API 许可字段 other 但 LICENSE 文件为 MIT + 另有 Pro 商业版"（relic-interface-system）的双轨情况，复用前以仓库内 LICENSE 原文与作者声明为准。
- **AI 二创素材的特殊风险**：中新网/南方日报报道把奶蛙现象归因于生成式 AI 降低二创门槛，但未给出法律结论；人民日报记载第七印象已把"AI 工具批量生成低质内容"列为维权对象。本仓 `ASSET_LICENSE_POLICY.md` 4.7 已要求 AI 生成图片/音频记录来源并人工二次创作；本主题下还应避免：用官方角色名/截图做提示词生成"赛博朋克 2077 风格 Kiroshi"素材直接入包、把 AI 生成的奶蛙形象放进公开作品、用 AI 克隆真人/角色声音。

#### 7.3 给本仓的合规操作清单（Do / Don't）

**Do（可以做）**

1. 以原创世界观承载风格：沿用 `vr-games-memes.md` 已提出的**新霓城 NEO-NEON**（赛博集群）与**黄团 Huangtuan**（原创暖黄梨形抽象萌物，独立三视图/色板/设定，与奶龙/奶蛙保持可识别差异）；产品名、包名、商店名、域名、深链 scheme 全部原创（如 `dev.neonneon.xr`、`meme-card`）。
2. 只复用类型语法与宽松许可资产：设计令牌自行定义并在 `CREDITS.json` 记录"风格参考：社区取色指南 URL"；字体用 OFL 栈（Rajdhani/Orbitron/Share Tech Mono/Chakra Petch + 思源黑体）；代码从 MIT 上游（cyberdeck-ui、cyberpunk-css、relic Compose 部分、watchdogs-motion 方法论、本仓 NetSight 自有 AGSL）借鉴并保留许可；音效用 Web Audio 合成或 Kenney/Sonniss CC0。
3. 文档与调研中提及 IP/梗名时走"评论/研究适当引用"：保留来源 URL、日期、证据分级；报告类文件可描述"Kiroshi 扫描 UI 的结构"，但不复制官方图片/大段文案；对外发布的开发日志可写"赛博朋克/看门狗风格的原创 MR HUD"，不写"Cyberpunk 2077 同款/官方合作"。
4. 在开源仓库 README/关于页放置原创声明与第三方商标说明，例如："本项目为原创作品，视觉语言受赛博朋克科幻类型启发；'Cyberpunk 2077''Kiroshi'为 CD PROJEKT RED 商标，'Watch Dogs''ctOS''DedSec'为 Ubisoft 商标，'奶龙/Nailoong'为第七印象商标；本项目与上述权利方无关联、未获背书。"（措辞参考 ctOS/watchdogs-motion 的社区范本，但主体是原创作品而非粉丝 tribute。）
5. 玩家梗素材走**本地 UGC 层**：经 GazeDrop/本地导入梗图、音频，应用只做本地渲染与处理；不建公开 UGC 服务器、不做公开分发流；分享卡默认只含原创模板与用户主动选择内容；提供敏感词/真人肖像/政治低俗过滤与分享前预览（`vr-games-memes.md` 4.1/4.4 已定义）。
6. 把许可与商标检查固化进 CI：复用 `scripts/license-audit.sh` 与商标词表（`IP_RENAME_MAP.md` 词表已含 Kiroshi/歧路司/岐路司/ctOS/Watch Dogs/奶龙/奶蛙等），新增本报告发现的 `DedSec`、`Hacked`（字体名按上下文）、`Neta`、`Nailoong`、`Arasaka`、`荒坂`、`Quickhack`、`Edgerunners` 等；APK 解包 strings/字体/资源扫描在发布门禁执行。
7. 赛后若要做官方联名/授权版（CDPR 风格合作、Ubisoft、第七印象），以"已上线、有用户、有传播"的原创作品为筹码走官方渠道：CDPR `legal@cdprojektred.com`、Ubisoft 官方授权入口（待查）、第七印象官网创意服务；授权范围、平台、期限、分成与 AI 条款写入合同后再引入任何官方资产。

**Don't（不要做）**

1. 不在公开仓库/APK/商店素材中放入游戏截图、官方 Logo、原画、概念图、游戏内字体文件、提取音频/原声、Nexus Mod 文件或汉化文本、Neta 奶蛙博物馆的图片/代码。
2. 不把 `Kiroshi/歧路司/岐路司/ctOS/DedSec/Cyberpunk 2077/Watch Dogs/夜之城/奶龙/奶蛙` 用作产品名、包名、应用名、商店标题关键词、域名、Logo、资源文件名或代码标识符（历史标识符按 `IP_RENAME_MAP.md` 分 PR 清理，注意 git 历史与旧 Release 资产）。
3. 不复制 GPL/AGPL/无 LICENSE 仓库的代码；不把 DaFont "100% Free" 但无商用条款的字体打进参赛/上架包；不把 CC-BY 素材放进无法署名的分发物。
4. 不做"官方合作/官方同款"暗示，不申请、不注册任何他人梗名/IP 名商标，不组织刷量/水帖/冒充官号。
5. 不内置奶龙/奶蛙形象或"老水牛狂笑"等真人/角色音频作为默认内容；不抓取任何受反爬保护的平台内容（本次 gengtu/Nexus/头条/Reddit 均 403/挑战，应通过官方 API、授权或人工合规渠道获取）。
6. 不在赛期依赖授权谈判作为 MVP 前提；赛事投稿与 Vibe Lab 提交按 `pico-contests.md` 自查 IP 与内容规则。

---

## 可落地的点子（按价值排序）

> 工作量口径同总索引：S = 1–5 人日，M = 1–3 周，L = 4 周以上。所有点子默认"原创同构 + 宽松许可资产 + 商标词零命中"。

### 1. `spacepro xr theme cyber-neon`：赛博 HUD 设计令牌包 + 双栈组件模板（价值最高，S/M）

- **做法**：在 `pico-space-pro-kit` 新增 `internal/design/tokens/cyber-neon`（JSON + Kotlin Compose `Color/TextStyle` + CSS custom properties 三份生成）：色板以原创命名 `neonYellow #F5C518`（风格参考 `#FCEE0A`，CREDITS 注明社区取色来源）、`opticCyan #00F0FF`、`alertCrimson #FF003C`、`ink #05010D/#0D0221`；字体栈 Orbitron/Rajdhani/Share Tech Mono（OFL，随仓 `assets/fonts/` 附 OFL.txt）+ 思源黑体；几何令牌 radius 0/2/4、chamfer 45°、L 括号臂长比例、glow/scanline 参数、`steps()` glitch 时长；动效全部带 `reducedMotion` 开关与闪烁频率上限。提供 `spacepro xr scaffold --template cyber-hud`（WebXR/React 与 Kotlin Spatial Compose 两骨架，含角框面板、锁定环、扫描线、typewriter、命令面板五个组件）与 `spacepro xr theme-check <dir>` 静态门禁（字号/对比度/圆角/闪烁/商标词）。组件实现参考 MIT 的 [cyberdeck-ui](https://github.com/riagoncalves/cyberdeck-ui)（56 组件、零依赖、a11y）与 [relic-interface-system](https://github.com/yuzushi-dev/relic-interface-system) 的 Compose 版，按 MIT 保留声明。
- **所需能力**：设计令牌工程、Compose AGSL/Canvas、CSS/Tailwind、CI 静态检查；1 名熟悉本仓 CLI 的工程师 3–5 人日可出 S 版令牌 + 3 组件，M 版补全 20+ 组件与截图门禁。
- **目标项目**：pico-space-pro-kit CLI（作为全矩阵产能乘数），并被 NetSight/GazeDrop/HoloVoice/Neon Coaster/Persona 皮肤复用。

### 2. NetSight `OpticsScanner`：原创 Kiroshi 式扫描闭环升级（M）

- **做法**：在现有 `OpticsShaders.kt` 三个 AGSL 着色器基础上做四层增量：①扫描编排——扫描线扫过目标卡时逐行解密设备档案（协议 mDNS/SSDP/ONVIF、IP、型号、在线时长、信号、最近事件，数据全部来自真实 `LanRadarDiscovery`/`SignalAdapter`）；②交互——凝视 1.5–2s 驱动 `uLockProgress` 角括号收缩 + 环填充，完成时合成确认音 + 触觉；捏合展开设备侧窗（复用 `VideoStreamWindowScreen` 低延迟解码）；危险操作（断电/控制）二次长按门禁；③视觉——设备档案卡用 cyber-neon 令牌、typewriter 行、贝塞尔 tether 连到空间锚点；④合规——把 `Kiroshi/岐路司/ctOS` 标识符与中文资源按 `IP_RENAME_MAP.md` 改为 `optics-*`/`扫描镜` 中性命名，主题文案只写"光学扫描 HUD"。可对标并超越未开源的极客湾 CyberDeck（真实协议 + 更多设备 + 可复现）。
- **所需能力**：Kotlin Compose + AGSL、眼动 gaze 状态机、音频合成、mDNS/ONVIF；与现有 NetSight 代码同一人 1–2 周。
- **目标项目**：NetSight MR（赛期最高奖档主力之一）。

### 3. GazeDrop 共享 `gaze-reticle` 凝视组件 + 合成反馈（S/M）

- **做法**：把 NetSight 验证过的收缩括号/锁定环参数抽成 kit 共享组件（Web 与 Compose 双实现），GazeDrop 保留自己的"1.0s 对视 + 四符号印记 + X25519 配对仪式"，仅替换视觉层并加入 Web Audio 锁定/投递成功音；做一组 A/B 录屏基线（朴素环 vs 赛博括号环），用 `capture-video` 出 15 秒钩子素材。
- **所需能力**：眼动输入抽象（本仓已有四输入抽象）、Web Audio；2–4 人日。
- **目标项目**：GazeDrop XR + kit。

### 4. HoloVoice"赛博字幕"皮肤与合成提示音（S）

- **做法**：字幕框改为切角深色面板 + 极淡扫描线底纹 + Rajdhani/思源黑体，说话人锚定卡用 L 括号与颜色区分（沿用 4 麦 DOA/声纹锚定）；识别中/完成/多人切换用第 5 节的合成音；提供"克制模式"（关扫描线/glow、高对比、大字号）作为无障碍默认之一。
- **所需能力**：Compose/Web 样式、Web Audio；2–3 人日。
- **目标项目**：HoloVoice XR。

### 5. Neon Coaster《Neo-Neon Night Run》赛博主题包（M）

- **做法**：在现成 MIT 的 neon-coaster-xr 提审包上增量：CC0 的 [Quaternius Cyberpunk Game Kit](https://quaternius.com/)（本仓 `free-3d-assets.md` 已核验 CC0 镜像包内 License.txt）+ Kenney `city-kit-*`/Sci-fi/Interface 音；原创霓虹雨夜轨道、速度表 HUD、角框结算卡、glitch 结算动效（带低闪烁开关与暗角舒适体系）；巡游彩蛋放原创"黄团"玩偶而非任何奶蛙形象；结算卡接入 `meme-card/v1`。
- **所需能力**：Three.js/WebXR、GLB 管线、WebAudio；1–2 周（确定性最高的 12-19 参赛主力增量）。
- **目标项目**：Neon Coaster XR。

### 6. Persona/Buffin/OpenLark 的 `CyberDeck` Agent 面板皮肤（M）

- **做法**：把 Agent 会话状态墙、waiting 审批卡、diff/终端侧窗套上 cyber-neon 令牌（命令面板、终端字体、状态色：waiting 琥珀、审批危险绯红、运行青）；纯样式层 + 组件库，不改协议与数据层；OpenLark 客户端继续只用脱敏测试账号与公开协议，权属/COI 未清前只做通用 Demo。
- **所需能力**：现有客户端栈（Kotlin/Web）、设计令牌落地；1–3 周。
- **目标项目**：Persona、Buffin、OpenLark 客户端。

### 7. 原创眼动小游戏《OPTIC SCAN / 凝视扫描员》（S/M）

- **做法**：90 秒波次：真实房间扫描后出现原创"信号目标"（可用 NetSight 的发现数据或纯生成目标），玩家用凝视完成角括号锁定、捏合"归档"，连续锁定触发 glitch 结算与梗卡；眼动不可用降级手柄射线；结算生成 `meme-card/v1`（种子、分数、原创黄团/新霓城皮肤）+ 二维码 + `gazedrop://beam`。玩法结构参考 optical-breacher 的"扫描-求解"与 Crowd Scanner 的档案卡，但全部美术/代码原创、零品牌词。
- **所需能力**：复用 OpticsShaders + GazeDrop 深链 + meme-card 契约；1 周内可出参赛切片。
- **目标项目**：空间小游戏矩阵 + kit。

### 8. "黄团 meme-card"原创梗模板工坊与合规素材管线（M）

- **做法**：定义原创角色黄团的三视图、色板（暖黄梨形 + 奶油色肚皮，造型与奶龙/奶蛙做可识别区分，保留"丑萌狂笑"的通用情绪）与 `meme-card/v1` 模板集：名画修复卡（全部公有领域母题原创重绘）、伪考试/大学录取卡、MBTI 人格卡、家族变体生成器（用户选色/配件而非复制现成形象）；模板自带许可声明（代码 MIT、原创美术 CC-BY-SA 或项目自定义开源许可）与"梗文化致敬、非官方"说明；CLI 加 `spacepro xr meme-card inspect` 校验。**不内置任何奶蛙/奶龙图片或音频。**
- **所需能力**：2D 矢量/色块美术或 AI 辅助 + 人工二次创作（记录来源）、卡片渲染、GazeDrop 流转；1–2 周。
- **目标项目**：空间小游戏、GazeDrop、pico-space-pro-kit。

---

## 对现有项目的启示

- **pico-space-pro-kit CLI**：新增 `theme`（令牌生成/校验）、`scaffold --template cyber-hud`、`meme-card inspect` 三个能力；把本报告盘点的许可分流固化为 `spacepro xr asset add --from <repo>` 时的许可证检查（无 LICENSE/GPL/AGPL 直接拦截或提示隔离）；商标词表补 `DedSec/ctOS/Kiroshi 异体/Nailoong/奶蛙/奶龙` 等并接入既有 `scripts/license-audit.sh` 与 APK strings 扫描；在 `docs/ASSET_LICENSE_POLICY.md` 的来源索引可引用本报告的 CDPR 准则与著作权法链接（由维护者决定是否合并，本任务不改动其他文件）。
- **GazeDrop**：凝视锁定是其最高辨识度动作，应把 NetSight 的 AGSL 括号环参数产品化为共享组件并配合成音；GazeDrop 的同意门禁/X25519/三级回执是比"赛博皮"更重要的信任资产，视觉主题只做增量。
- **HoloVoice**：赛博字幕皮肤可直接提升演示辨识度，但必须把"低闪烁/高对比/克制模式"作为无障碍默认；语音梗输入（狂笑/接梗）走本地 ASR 与用户自有音频，不内置受保护梗音频。
- **NetSight**：本报告的核心受益方。已有 `OpticsShaders.kt` 是稀缺的版权清洁 AGSL 资产，应在 IP 改名后把"真实协议设备 + Kiroshi 式扫描编排 + 档案卡 + 合成音"做成对极客湾 CyberDeck 的超越项；注意 geekerwan.md 记录的性能教训（避免 75Hz 全屏 `KiroshiTargetState` 式高频广播），新扫描状态广播应合并/降频。
- **Neon Coaster**：用 CC0 Cyberpunk Game Kit + OFL 字体 + 合成/CC0 音效做主题包是确定性最高的赛期增量；主题化不等于换皮，应把 HUD 速度表/结算卡与现有 720 点样条物理、暗角舒适体系结合。
- **Persona/Buffin/OpenLark 客户端**：CyberDeck 皮肤是"Agent Deck"叙事的视觉统一层，但 OpenLark 涉及雇主/真实数据权属，继续执行脱敏测试账号与 COI 自查；皮肤组件应落在 kit 设计令牌上，避免五个客户端各写一套。
- **空间小游戏矩阵**：《OPTIC SCAN》与黄团 meme-card 是"赛博语法 + 中文梗情绪"的两个低成本切片，共用 `meme-card/v1` 与 GazeDrop 流转，形成"玩→生成卡→扫码进同一玩法"的传播闭环；所有梗内容遵守三层策略与内容分级（全年龄、无真人肖像、无政治低俗、光敏开关）。
- **文档体系**：本报告与 `vr-games-memes.md`（Top10 点子与三层策略）、`geekerwan.md`（CyberDeck 逐帧取证）、`free-3d-assets.md`（CC0 素材全量清单）、`IP_RENAME_MAP.md`（品牌词清理映射）、`ASSET_LICENSE_POLICY.md`（许可审计规程）互补：本报告负责"外部套件/令牌/一手合规依据/梗事实核验"，后续报告不必重复盘点仓库星标与字体许可。

---

## 待验证

1. **奶蛙商标抢注详情（部分已核验）**：头条号"品牌宝"文章正文（`toutiao.com/article/7714955727290303026`）两轮抓取均只得到反爬/JS 壳页；"奶蛙"商标的申请人、类别、申请号、状态仍需通过国家知识产权局商标局中国商标网（sbj.cnipa.gov.cn）或主流媒体原文核验。"奶龙"商标 84596170 已在事实核查轮通过[阿里云商标详情](https://tm.aliyun.com/detail/f6aa_84596170_9)核验：第 9 类、申请人第七印象文化传媒（深圳）有限公司、已注册（2025-10-14 注册公告，专用权至 2035-10-13）；企查查移动页（m.qcc.com）对自动化访问返回 567 反爬状态，仅作题录。
2. **金庸诉江南案判决细节（2026-12-04 已大部分核验并改写正文 7.2）**：已通过央视网转载报道（2023-05-16、2023-05-26）与广东法院网 2025-09-19 和解通报核实完整程序链——2016-07 广州市天河区人民法院受理、2017-04 开庭、2018 年天河区法院一审（仅认定不正当竞争；168 万经济损失+20 万合理开支=188 万；出版社连带 33 万）、广州知识产权法院 2023-04-23 二审（改判著作权侵权+不正当竞争、维持 188 万、改采版税 30% 补偿再版）、2025-09-19 广东高院调解全面和解；剩余建议：以中国裁判文书网判决书原文核对一审具体判决日期、二审案号与和解调解书细节。
3. **Ubisoft 官方粉丝内容政策**：现行 Fan Content Policy 原文、对非商业开源/同人游戏的态度、DedSec design kits 的原始许可与存档（2026-12-04 实测跳转链：`http://watchdogs.ubisoft.com/` → 301 `https://watchdogs.ubisoft.com/` → 301 `https://redirection.ubisoft.com/site/entrance?entrance=watchdogs.com/`；`https://watchdogs.com/` 同样 301 至该入口，跟随最终落到 `ubisoft.com/en-us/games/watch-dogs-legion`，原 DedSec kit 页已不可达；可查 Ubisoft 官网法律页或 Wayback 存档，需在合规流程中由人工复核）。
4. **CDPR 粉丝准则时效**：官网页面标注最后更新 2020-12-10，需确认 2026 年是否有新版（尤其针对 AI 生成内容与独立 App 的条款）；REDmod EULA 与 Cyberpunk 2077 现行 EULA 中 Mod/资产条款需一并复核。
5. **梗百科与 Neta 页面正文（部分已复核）**：`gengtu.net/memes/origin/nai-wa/` 事实核查轮仍返回 403（Cloudflare 拦截），正文未取得；`neta.art/app/milk-frog-wiki` 本轮可直接抓取，标题与正文确认"94 件名画馆藏/16 个展厅"与"2025 AI 换脸奶龙+武打视频+老水牛变声器"起源叙述，与本仓记录一致，但 120 件卡包/120 枚集邮册等数量未逐项复核，`/milk-frog-museum` 交互正文仍建议用浏览器交互或官方 API 二次取证（遵守其服务条款）。
6. **许可一致性疑点**：`Tommy00748/dsh-theme-cyberpunk2077` npm 元数据声明 MIT 但 GitHub 根目录无 LICENSE 文件；`albint3r/cyber-punk-tool-kit-ui` 与已 404 的 `AlbertoOrtizAscencio/cyber-punk-tool-kit-ui` 的关系；`yuzushi-dev/relic-interface-system` 核心 MIT 与 RIS Pro 商业版的边界；各无 LICENSE 仓库（optical-breacher、hi-godot/cyberpunk-hud-demo、kiroshi_crowd_scanner_CHS 等）如需复用须逐一向作者取得授权。
7. **游戏字体指认**：Rajdhani/Orbitron 为第三方设计分析的指认，非 CDPR 官方字体清单；建议找 GDC 2023 CDPR 工程师 Arkadiusz Antonik 的 UI 系统演讲原文/幻灯片或官方制作访谈复核游戏实际用字（本报告的合规字体栈不依赖该指认成立）。
8. **Nexus Mods 页面**：`Kiroshi Opticals - Crowd Scanner`（mods/1654）的作者、更新日期、下载量、Mod 许可/复用条款本次因 403 未读取；如需参考其文本结构应通过 Nexus 官方 API 或登录态合规获取。
9. **GitHub 星标与活跃度快照**：表中数字为 2026-12-04 API 快照，仓库可能快速变化（该题材 2026 年 11–12 月新增密集）；正式引用前重跑 `gh api search/repositories` 复核。
10. **法律适用**：本报告基于公开网页与一般法律常识整理，不构成法律意见；赛事提交、商店上架、任何商业化或官方授权谈判前，按本仓合规流程咨询专业律师并复核各权利方最新条款。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| CD PROJEKT RED Fan Content Guideline（官方） | https://www.cdprojektred.com/en/fan-content | 页面标注 2020-12-10 更新，2026-12-04 抓取 | 允许合理粉丝内容与合规 Mod；基线禁商业；须标注非官方；禁做基于其游戏的游戏/App；域名禁商标；禁音乐 remix；粉丝内容授予 CDPR 许可；legal@cdprojektred.com |
| Cyberpunk 2077 UI Design: Colors, Fonts, HUD & Screen Style（Curio） | https://designbycurio.com/learn/cyberpunk-2077-screen | 页面标注 2026-05-18 更新，2026-12-04 正文复核 | 颜色语义角色；Rajdhani 主字体/Orbitron 次字体；Refinery/Blender 官网用字；L 括号、扫描线、glitch、Kiroshi 投影；GDC 2023 Antonik 称 UI 从零构建；页面未提及 Metropolis |
| Metropolis (1927)（BFI 影片条目） | https://www.bfi.org.uk/film/bda6ff8a-ed7e-5942-980d-c2910c0120ec/metropolis | 2026-12-04 访问 | 《大都会》作为科幻城市视觉谱系源头的独立出处（补 Curio 未覆盖 Metropolis 的引用缺口） |
| Cyberpunk 2077 3-Color Combination: HEX Codes & Design Guide（I Love Hue） | https://ilovehue.co/palette/3-color/cyberpunk-2077/ | 页脚 © 2026，无单独日期 | `#fcee0a/#00f0ff/#ff003c/#0a0a0a`；60/30/10；对比度提示 |
| Cyberpunk — DESIGN.md（designmd.app，上游 ara-mkr/claude-artisan MIT） | https://designmd.app.br/library/cyberpunk/ | 同步 2026-08-30（commit ae6d3ad） | 全套颜色/字体/圆角/间距 token、glow/scanline CSS、steps 缓动、reduced-motion 清单 |
| TSM-061/ctOS（GitHub） | https://github.com/TSM-061/ctOS | 最近 push 2026-11-01；2026-12-04 快照 320★ | Watch Dogs ctOS 风格 QML FUI 桌面组件；GPL-3.0；含 Ubisoft 商标与非商业粉丝声明 |
| gwannon/Cyberpunk-2077-theme-css（GitHub） | https://github.com/gwannon/Cyberpunk-2077-theme-css | 2026-12-04 快照 278★ | CSS3 复刻游戏界面 + 9 个 CodePen；GPL-3.0；推荐 Advent Pro/Barlow/Tomorrow/Oxanium |
| govizlora/optical-breacher（GitHub） | https://github.com/govizlora/optical-breacher | 2026-12-04 快照 606★ | 摄像头+OCR 突破协议解谜 PWA；TypeScript；无 LICENSE；在线 Demo |
| alddesign/cyberpunk-css（GitHub） | https://github.com/alddesign/cyberpunk-css | 最近 push 2025-01-08；87★ | 纯 CSS Cyberpunk 主题组件库；MIT；在线 Demo |
| riagoncalves/cyberdeck-ui（GitHub） | https://github.com/riagoncalves/cyberdeck-ui | 最近 push 2026-11-06；2★ | 56 组件 HTML/CSS+React TSX、零依赖、MIT、a11y/reduced-motion；文档站 |
| yuzushi-dev/relic-interface-system（GitHub） | https://github.com/yuzushi-dev/relic-interface-system | 最近 push 2026-09-11；1★ | Web/React/Tailwind + Jetpack Compose 战术 HUD 设计系统；LICENSE 为 MIT；WCAG 2.2 AA；Eyewear 光学模拟器；RIS Pro 商业双轨 |
| Tommy00748/dsh-theme-cyberpunk2077（GitHub） | https://github.com/Tommy00748/dsh-theme-cyberpunk2077 | 最近 push 2026-08-16；42★ | DSH 赛博主题；`#FCE300/#00F0FF`；Kiroshi 悬停锁定；Web Audio 全合成音效；特效开关；npm 标 MIT 但仓库无 LICENSE 文件 |
| cdmorozov/kiroshi-shell（GitHub） | https://github.com/cdmorozov/kiroshi-shell | 最近 push 2026-12-01；15★ | Hyprland+Quickshell Kiroshi/Edgerunners 风格桌面 HUD；MIT；备份/回滚安装器 |
| leoafarias/vizor（GitHub） | https://github.com/leoafarias/vizor | 最后 push 2020-10-08；54★ | Flutter 赛博 UI Kit；MIT；切角容器/按钮/打字效果 |
| songth1ef/watchdogs-motion（GitHub） | https://github.com/songth1ef/watchdogs-motion | 2026-12-04 检索；13★ | Canvas2D+three.js 逐镜头复刻两支 Watch Dogs 预告片；代码 MIT；粉丝学习声明；OSM ODbL 等数据许可 |
| DavidLibeau/WatchDogsFont.com（GitHub） | https://github.com/DavidLibeau/WatchDogsFont.com | 最后 push 2020-06-26；18★（API 复核一致） | Watch Dogs "Hacked" 字体线索（FontSpace 页面明示 CC-BY、可商用、须署名 David Libeau）；README 声明 CC-BY-4.0 但仓库无 LICENSE 文件；引用 Ubisoft DedSec design kits 旧页（实测跳转 Ubisoft 重定向入口，原页失效） |
| Doomeec/discord-quest-hud（GitHub） | https://github.com/Doomeec/discord-quest-hud | 最近更新 2026-11-14；3★ | 纯 JS HUD 油猴脚本，10 种布局含 Holo/CRT；MIT；HN Show HN 收录 |
| albint3r/cyber-punk-tool-kit-ui（GitHub） | https://github.com/albint3r/cyber-punk-tool-kit-ui | 2023-08-22；2★ | Flutter 赛博组件包 0.0.1；MIT；原 AlbertoOrtizAscencio 同名仓已 404 |
| hi-godot/cyberpunk-hud-demo（GitHub） | https://github.com/hi-godot/cyberpunk-hud-demo | 25★ | Godot 4 赛博 HUD demo（Claude Code + godot-ai）；无 LICENSE |
| WorldlineChanger/kiroshi_crowd_scanner_CHS（GitHub） | https://github.com/WorldlineChanger/kiroshi_crowd_scanner_CHS | 2★ | Nexus 1654 Kiroshi Crowd Scanner 简体汉化（redscript texts.reds）；无 LICENSE |
| Kiroshi Opticals - Crowd Scanner（Nexus Mods） | https://www.nexusmods.com/cyberpunk2077/mods/1654 | 页面 2026-12-04 抓取 403 | 扫描 NPC 生平/痕迹的知名 CP2077 Mod；需 redscript；多语言版本 mods/23540 |
| kiroshi-optics.com | https://kiroshi-optics.com/ | 无真实日期（虚构 ©2077） | 沉浸式 Kiroshi 虚构公司站；无 CDPR 归属与免责声明；无源码 |
| Kenney Sci-fi Sounds | https://kenney.nl/assets/sci-fi-sounds | 2020-10-11 发布 | 70 assets；CC0 1.0；sci-fi/space/engine 标签 |
| Cyberpunk Is Not Dead Font（DaFont） | https://www.dafont.com/cyberpunk-is-not-dead.font | 首次收录 2011-01-18 | 作者 Mihajlo Vitezović；CIND.otf 233 字形；47,775 下载；"100% Free" 但无商用许可文本 |
| Google Fonts 官方仓库 Rajdhani/Orbitron/Share Tech Mono/Chakra Petch | https://github.com/google/fonts/tree/main/ofl/rajdhani | 2026-12-04 核验 | 四字体目录均含 OFL.txt，SIL OFL 可商用嵌入再分发 |
| 从"国民萌宠 IP"到"抽象顶流"奶龙—奶蛙的赛博进化（千龙网转中国经营网） | https://ent.qianlong.com/2026/1113/8750750.shtml | 2026-11-13 | AI 头像畸变起源说；形象；高校立牌/评选；奶蛙学考试/奶蛙大学 21 学院 205 专业；博物馆五名画；奶式家族；奶龙 3900 万粉/200 品牌/2000 SKU；第七印象包容态度 |
| AI 二创 正在重写 IP 规则（中新网转南方日报） | http://www.chinanews.com.cn/sh/2026/11-27/10738628.shtml | 2026-11-27 | 奶蛙野生 IP 定性；港中大立牌；MBTI/戴珍珠耳环；奶式家族；第七印象主航道与包容表态；阿里鱼 2026 IP 白皮书；无法律分析 |
| 一只"奶龙"背后的创新链（人民网/人民日报） | http://paper.people.com.cn/rmrb/pc/content/202601/15/content_30132851.html | 2026-01-15（第 10 版，记者姜晓丹；正文复核一致） | 第七印象 2017 成立（官网载 2017-03-29）/2019 开始构思、多次尝试后定型/2020 初短视频走红（官网载上线日 2020-01-22）；3800 万粉、200+ 品牌、2000+ SKU、57 国；法务维权与 AI 低质内容治理 |
| 全网刷屏玩梗的"奶蛙"火出圈，却被人抢先注册成了商标？（头条号·品牌宝题录） | http://m.toutiao.com/group/7714955727290303026/ | 题录日期未取得 | 奶蛙商标抢注线索；正文反爬未核验，列入待验证 |
| 奶龙商标 申请/注册号 84596170（企查查题录） | https://m.qcc.com/brandDetail/7fe3be66354b19be6cbe141655c02bba.html | 2026-12-04 检索题录；移动页对自动化访问返回 567 | "奶龙"注册商标条目题录；类别/状态以阿里云商标详情交叉核验为准 |
| 奶龙商标 84596170 详情（阿里云商标） | https://tm.aliyun.com/detail/f6aa_84596170_9 | 2026-12-04 核验 | 第 9 类科学仪器；申请人第七印象文化传媒（深圳）有限公司；状态已注册；申请 2025-04-09、注册公告 2025-10-14、专用权至 2035-10-13 |
| 梗图百科·奶蛙词条 | https://gengtu.net/memes/origin/nai-wa/ | 页面日期未取得（Cloudflare 拦截） | "AI 换脸大笑奶龙+武打视频+老水牛变声器"起源版本与传播时间线；细节转引本仓 vr-games-memes.md |
| 维基百科·此间的少年（金庸诉江南案） | https://zh.wikipedia.org/wiki/此间的少年 | 固定版本 oldid=77236173（2023-05-14），2026-12-04 复核 | 2015 发现/2017-04 开庭/索赔 500 万；无角标一句载广州知识产权法院二审认定侵权+不正当竞争、赔 188 万；审级与金额构成已由下列央视网/广东法院网来源补全 |
| 金庸诉江南：同人小说算不算侵权？（人民网转中国知识产权报） | http://ip.people.com.cn/n1/2016/1101/c136655-28825142.html | 2016-11-01，2026-12-04 原文复核 | 袁博法官两类同人分析；余飞观点；合理使用/不正当竞争边界；Kindle Worlds 模式 |
| "同人作品第一案"二审宣判 作家江南赔金庸方 188 万（央视网转扬子晚报） | https://news.cctv.com/2023/05/16/ARTIXJ7kWCfagNDyabUFfs4R230516.shtml | 2023-05-16 | 天河区法院 2018 一审仅认定不正当竞争（168 万经济损失+20 万合理开支；出版社连带 33 万）；广州知识产权法院二审认定著作权侵权+不正当竞争 |
| 金庸小说人物二创案延宕 7 年：终审改判侵权，同人作品可付补偿再版（央视网） | http://big5.cctv.com/gate/big5/news.cctv.com/2023/05/26/ARTI2RxDtJ5VyhzNq1GRNriG230526.shtml | 2023-05-26 | 二审 2023-04-23 下判；188 万构成（历年版税 560 万×30%=168 万+20 万律师费）；维持总额；再版补偿为版税收入 30% |
| "金庸诉江南"著作权及不正当竞争纠纷案在粤达成和解（广东法院网） | https://www.gdcourts.gov.cn/xwzx/fayuanxinmeiti/content/post_1843458.html | 2025-09-19 | 广东高院主持全面和解；2016-07 诉至天河区法院；赔偿已履行；不以"剽窃"定性；不再原样再版；调解书签收后原两审判决失效 |
| 《中华人民共和国著作权法》全文（中国政府网） | https://www.gov.cn/guoqing/2021-10/29/content_5647633.htm | 2020-11-11 第三次修正 | 第二十四条合理使用十三项与署名/不损害权益前提；国家法律法规数据库链接 https://flk.npc.gov.cn/detail?id=ff808081752b7d430175e4766bab1557 |
| Hacked 字体（FontSpace，经 WatchDogsFont.com 引用） | https://www.fontspace.com/hacked-font-f28425 | 2026-12-04 核验页面正文 | 页面明示 CC-BY：可商用，须署名字体 "Hacked" 与作者 David Libeau；字体为 Watch Dogs Logo 复刻（2014-03-26 创建，439,091 下载）；商标风险另计 |
| HN Algolia API 检索（cyberpunk HUD / kiroshi） | https://hn.algolia.com/api/v1/search?query=cyberpunk%20HUD | 2026-12-04 查询并复核命中 | discord-quest-hud Show HN（2026-10-07）、TrafficVision Show HN（2025-12-25）题录均在；TrafficVision.live 同日核验已挂停运公告（数据 2026-12-22 删除） |
| 本仓既有报告与代码 | `docs/research/claude-brainstorm/vr-games-memes.md`、`docs/research/claude-sweep/geekerwan.md`、`docs/research/claude-sweep/free-3d-assets.md`、`docs/IP_RENAME_MAP.md`、`docs/ASSET_LICENSE_POLICY.md`、本机兄弟仓 `netsight-mr` 的 `android/app/src/main/kotlin/dev/netsight/mr/graphics/OpticsShaders.kt`（事实核查轮已去除 `/Users/<用户名>/` 绝对路径） | 2026-12-04 | 三层 IP 策略、CyberDeck 逐帧取证、CC0 素材台账、品牌词清理映射、许可审计规程、原创 AGSL 扫描着色器 |

> 检索与阅读统计：本次执行 WebSearch 5 次成功查询（共享会话预算多次耗尽后改用 GitHub Search API、HN Algolia API、直接 WebFetch/curl 取证）；通过 `gh api`/`gh search` 执行 12 组仓库检索并深读 16 个仓库 README/LICENSE；完整阅读/提取 14 个外部网页或 API 来源；连同本仓 6 份既有文档与 1 个源码文件，实际阅读不同来源 30 个以上。所有无法取得正文的来源均在正文与"待验证"中标注，未编造其内容。
> 事实核查轮统计（2026-12-04）：另以 curl/WebFetch/`gh api` 抽查 60 余个 URL 与 API 端点，其中对 30 余个来源做了正文级比对（价格/日期/数字/原话/许可字段），复核 25 个 GitHub 仓库的 star 与 license 快照；发现并修正/标注 3 类问题——TrafficVision.live 已停运（内容与"在营项目"暗示不符）、Curio 页面不含《Metropolis》（已改挂 BFI 出处）、一处内部相对链接路径错误（`./claude-brainstorm/` → `../claude-brainstorm/`）；另补全金庸案审级/和解、Hacked 字体 CC-BY 条款、奶龙商标 84596170 类别状态、Watch Dogs 跳转链与两篇奶蛙报道署名。未发现编造的 URL 或数字；被反爬拦截的 gengtu/Nexus/企查查/头条来源维持"未能核实"标注。隐私清理：删除正文与来源表中两处含本机用户名的 `/Users/<用户名>/Developer/Personal/netsight-mr/...` 绝对路径，改为仓间相对指代；全文无手机号、住址、密码或用户身份/雇主信息（`legal@cdprojektred.com` 为权利方公开联系邮箱，保留）。
