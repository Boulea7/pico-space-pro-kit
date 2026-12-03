# MR/VR 游戏灵感调研：Quest / AVP / Steam 高口碑创意玩法、过山车舒适度设计与 PICO Space Pro 的 20 个游戏概念

> 调研日期：2026-12-04。主题：MR/VR 游戏灵感（含独立游戏）、过山车类 VR 的舒适度与爽感设计、适合眼手交互的"惊艳"玩法。
> 证据分级：**【官方】** 厂商/奖项/开发者官方页面；**【媒体】** UploadVR / Road to VR / GamesBeat / Variety / 9to5Mac / TapSmart 等媒体报道或评测；**【学术】** 论文题录或摘要；**【社区/API】** HN Algolia、GitHub、商店页检索；**【本仓库】** 本仓库已有的实测文档。
> 本报告只补充 `docs/SPATIAL_GAME_STUDIES.md`、`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 等文档未覆盖的新信息，重点是 2025 下半年至 2026 年 12 月的最新榜单、获奖信号与可直接转化的玩法模式。
>
> 事实核查（2026-12-04，两轮独立核查）：首轮已对全文 URL 做可达性检查，并对 30 余个高风险来源（奖项名单、价格、日期、量化参数、DOI 题录、商店 ID）做内容级核对，修正 2 处引用年份/会议错误，2 个失效链接改指 Wayback 存档。第二轮对全文 49 个唯一 URL 逐一做可达性探测，并对 30 余个来源做内容级复核（9to5Mac、Apple Newsroom、TapSmart、Apple Developer、UploadVR 四篇、Road to VR 及奖项徽章图、Meta 指南、exoa.dev、VR News Today、Variety、Crossref 题录、arXiv、PICO 官网与规则 PDF、PICO 商店、GitHub、Petricore、GamesBeat、Steam 等）：奖项、价格、日期、量化参数、引文与商店 ID 绝大多数逐字相符。本轮另修正：① UploadVR 2025 榜对《Gears & Goo》的奖项名应为 “Best New Apple Vision Pro Game（最佳新 Apple Vision Pro 游戏）”，而非“Apple Vision Pro 年度游戏”（正文 1.2、来源表、优先级表共 3 处）；② Meta 舒适指南的 15/30/45/90/180° 角度档原文位于“限制移动轴/角度”条目，并非 Snap Turn 专属预设（结论速览、2.1、来源表共 3 处改写）；③ 来源表 arXiv:2207.06346 的“SeGAH 2020”更正为 SeGAH 2022（DOI 10.1109/SEGAH54908.2022.9978552 与 Crossref 一致）；④ VRScout 马德里事件原链接已 404，改指 Wayback 2024-01 存档并核实全文；⑤ 开发者姓名按权威拼写更正为 Philipp Stollenmayer（TapSmart 页面误拼 Stollenmeyer，德语媒体与 AVP 应用目录均作 Stollenmayer）。VRToday 链接在核查环境直连 TLS 失败，但经搜索索引与 Petricore 官方新闻列表佐证存在，Hero Bootcamp 核心事实以 Petricore 官网与 GamesPress 新闻稿（2025-12-05）为准；ACM 全文 403、PICO 全球商店页为 JS 渲染等残留限制见文末“待验证”第 8、10 条。

## 结论速览

1. **"手影/光影解谜"在 2026-12-03 刚被苹果加冕为 Vision Pro 年度游戏**：独立开发者 Philipp Stollenmayer 的《Cueva de las Manos》（$3/£3；TapSmart 页面将其姓名误拼为 Stollenmeyer）让玩家用真实手影与洞穴壁画互动、把真实房间扫描成石器时代洞穴，拿下 2026 App Store Awards 的 **Apple Vision Pro Game of the Year**【官方/媒体】。这与本仓库已有的《影子裁缝》提案和社区爆红的 WebXR 原型《Cover》同属一条被最高奖项验证的路线，是我们最该立刻加码的方向。来源：[9to5Mac 获奖名单](https://9to5mac.com/2026/12/03/2026-app-store-awards-winners/)、[TapSmart 评测式介绍](https://www.tapsmart.com/games/cueva-de-las-manos/)。
2. **"眼动锁定 + 捏合/手势"正在成为空间游戏的标准输入范式**：Resolution Games 的《Gears & Goo》（Apple Arcade，2025 Apple Design Award 创新提名、UploadVR 2025 年度榜"最佳新 Apple Vision Pro 游戏"）全程只用"注视 + 捏合"完成塔防/RTS；Petricore 与 Meta 合作的免费眼动小游戏合集《Hero Bootcamp》2025 年 12 月 surprise launch，把"只用视线玩游戏"做成合集【官方/媒体】。PICO Space Pro 具备 `XR_EXT_eye_gaze_interaction`、`XR_PICO_eye_tracking` 等扩展且系统默认 InteractionKit 就是"眼动 + 裸手捏合"【本仓库 `docs/CONTROLLERS_AND_TRACKERS.md`】，我们在这条范式上有原生优势。
3. **MR 游戏的获奖密码是"适应任意真实房间"而非"大虚拟世界"**：Road to VR 2025 年度 **MR Design** 给了《Laser Dance》（裸手穿越真实房间里的激光网，60 秒学会、适合投屏围观）；UploadVR 2025 手势/MR 榜的最佳手势游戏是《Jigsaw Night》（用玩家自己照片做 3D 拼图、可双人传递），最佳 MR 游戏是《Little Critters》（房间里的微缩塔防）【媒体】。
4. **过山车品类的舒适度已有成熟工程清单**：Meta 官方舒适指南给出量化规则（行走 1.4 m/s、跑步 2.8 m/s、移动角度限制档 15/30/45/90/180°（原文属“限制移动轴/角度”条目，非 Snap Turn 专属档位）、传送后不得意外改朝向、运动时动态暗角）；实践指南给出暗角默认参数（强度 0.6、半径随速度 1.0→0.4）和"至少 5 名无 VR 经验测试者、0–10 分晕动量表、5/15/30 分钟采样、5 分钟时 ≥4 分即实现缺陷"的验收协议【官方/媒体】。
5. **头部过山车产品的经验是"视觉参照 + 90 FPS + 暗角/MR 双保险 + 社区共创内容"**：巴西 B4T Games 的《Epic Roller Coasters》（5 条免费 + 40+ 付费轨道、Quest/PCVR）在 2026-11 访谈中明确把"必须把高度和速度演给玩家看"、90 FPS、隧道视野暗角、MR 模式列为核心；其双人射击模式直接来自玩家建议【媒体】。
6. **"第三人称 MR 桌面轨道"是被验证的舒适爆款形态**：《Track Craft》（Brainz Gamify，2024-08-28 同日登陆 Quest 与 **PICO**，$19.99，UploadVR 4/5）把 Slot Car/Hot Wheels 式轨道放在真实客厅，默认第三人称 MR"应当舒适"，自带轨道编辑器、社区赛道与排行榜；第一人称/全 VR 模式可选但可能致晕【媒体】。这直接支撑 Neon Coaster 的"MR 座舱 + 桌面轨道"双形态。
7. **裸手全身摆动玩法在 MR 平台化上跑出标杆**：《Jungle Man》（Megaverse 开发、Fun Train 发行，2025-07，Quest 3/3S 独占）**仅支持裸手**，用手控制小人抓藤荡跃，房间扫描后客厅变丛林，推荐 3×4 m 空间，被 UploadVR 称为"MR 平台游戏新标准"；主要痛点是手势追踪偶发粘滞【媒体】。
8. **PICO 商店的 MR 品类已经有一批中文/全球作品占位**：PICO Store 可见《银河交通管制》（Galactic Traffic Control，亦入选 UploadVR 2025 早期 MR 榜）、《MR 坦克大战》、《Flappy XR》、《保持稳定》（Make It Stable）、《MR Halloween》、《My RC Plane: Mixed Reality》、《Tiny Siege》、《Airspace Defender》等；2026 年还有明星配音 MR 黑色叙事《Coltrane》在中国 PICO 上线的 Variety 报道【商店/媒体】。赛道已被教育，但"眼动原生 + 强玩法深度 + UGC"的作品仍稀缺。
9. **时间窗口极紧**：PICO Space Program 2026 中国区提交窗口为 **2026-11-25 至 2026-12-19 09:00（UTC+8）**，Space Pro 线下真机测期 12-04 至 12-18，12-26 北京决赛；总奖金池超 ¥462,400 + 6 台 Space Pro，其中"最佳沉浸体验内容（OpenXR）"¥20,000、"最佳 Unity 空间应用"¥20,000、"最佳 PICO Spatial 空间应用"¥60,000，跨赛道"最佳创意创作者"¥10,000【官方，见本仓库 `docs/CONTESTS_AND_AWARDS.md` 引赛事官网】。本报告的概念按"15 天内可出可录 Demo"优先排序。
10. **我们的差异化不在"再做一个过山车"，而在"眼动原生交互 + 真实房间网格 + 开源生态联动 + 舒适工程化"**：Neon Coaster 已有双世界 1163/1066 米轨道、能量守恒样条、三重防晕、眼手/手柄三模输入和参赛提审包（`Boulea7/neon-coaster-xr`）；本报告给出 20 个概念，其中 6 个可在现有代码/仓库资产上增量演进，其余以 WebXR 程序化原型快速验证。

## 详细发现

### 一、2025–2026 最高口碑的 MR / 手势 / 眼动玩法版图

#### 1.1 最新、最硬的奖项信号：2026 App Store Awards（2026-12-03 揭晓）

苹果 2026-11-18 公布的 Vision Pro 年度游戏三个提名是：**《Cueva de las Manos》**（"以光影谜题设计见长"）、**《Ping Pong Club》**（乒乓球）、**《Spatial Ops》**（"在你家中展开的第一人称战斗"）【官方：[Apple Newsroom 提名页](https://images.apple.com/bw/newsroom/2026/11/meet-the-2026-app-store-award-finalists/)】。12 月 3 日揭晓的获奖名单中，**《Cueva de las Manos》获得 Apple Vision Pro Game of the Year**，Vision Pro App of the Year 是虚拟博物馆《Museas》【媒体：[9to5Mac](https://9to5mac.com/2026/12/03/2026-app-store-awards-winners/)】。

《Cueva de las Manos》的具体做法（TapSmart 2026-08-14 报道、2026-10-26 更新）【媒体：[TapSmart](https://www.tapsmart.com/games/cueva-de-las-manos/)】：

- 开发者是德国独立设计师 **Philipp Stollenmayer**（此前作品《Supertype》《Zip Zap》《Sticky Terms》；TapSmart 报道页面将其姓名误拼为 “Stollenmeyer”，德语媒体与 AVP 应用目录均作 Stollenmayer，本报告从权威拼写），售价 **$3/£3**（GetAVP 列美区 $2.99）；主题取自阿根廷圣克鲁斯约一万年（岩画手模实测约 9,000 年）历史的“手洞”（Cueva de las Manos）岩画。
- 开局玩家绕着一个虚拟岩石走一圈——开发者明说这"看似萨满仪式，实际是从各个角度扫描世界"；扫描后**真实房间被重映射成石器时代洞穴**：椅子、植物变得像笨重岩石，墙上出现岩画。
- 核心谜题是**摆出特定手形、用手影与壁画互动**，匹配手形解开谜题。报道未提及眼动，核心输入是手部识别。
- 开发者谈 Vision Pro 平台"没有既定设计标准"，鼓励冒险。

对我们的直接含义：**"手影 + 墙面 + 房间扫描仪式感"是被年度大奖验证的最小可行惊艳公式**，且 $3 低价、单人独立开发、无手柄依赖——与我们 WebXR + 裸手 + 程序化投影的技术栈完全同构。本仓库 `docs/SPATIAL_GAME_STUDIES.md` 中的《影子裁缝》（两块互成直角的投影面、一次移动同时满足两幅影子）正是同一方向的工程化提案，应升级为旗舰概念（见概念 C5）。

#### 1.2 眼动 + 捏合的范式标杆：《Gears & Goo》

Apple Developer 2026-06-23 长篇专访（Resolution Games，CEO Tommy Palm；该作是其首个从零为 Vision Pro 打造的游戏，通过 Apple Arcade 发行，获 2025 Apple Design Award 创新提名）【官方：[Apple Developer](https://developer.apple.com/news/?id=dbunm29q)】：

- 玩法：漂浮在玩家房间里的故事书小岛，玩家用**注视选中 Sodarian 小人、捏合抓起、放到树/岩石/战术位**，采集木材铁矿、建造蒸汽朋克炮塔与时钟坦克，抵御粉色史莱姆、Oozer 与小 UFO；三星评价按通关速度与损失单位数。
- 交互打磨细节极有参考价值：早期原型只有脚下阴影表示落点，团队后来加了**激光指针效果，精确显示松手后单位落在哪里**；战斗中反复打磨抓取/放置的手感。
- **空间布局决策**：早期把世界直接锚定在真实桌面上，但真实桌子总有文件、电脑、杂物；最终改为**把小岛悬浮升起并略微上仰**，既避开桌面 clutter，又改善俯视角度与颈部姿态。
- Palm 原话要点："看着某样东西然后把它拿起来，非常简单"；眼手菜单的速度迫使团队"重新学习 2D 界面标准"。
- 通关后有 sandbox 模式可生成角色、摆 diorama、截图录屏——**"压力为零的桌面活世界"**。

UploadVR 2025 年度盘点把它列为 **Best New Apple Vision Pro Game（最佳新 Apple Vision Pro 游戏）**——注意该榜给 Gears & Goo 的奖项是“最佳新 AVP 游戏”而非“AVP 年度游戏”（同榜 AVP 板块还提到 Apple 自家年度选择的解谜作 Porta Nubi）；该文称其把塔防适配到 Apple 的注视+捏合接口、有 “challenging multi-hour campaign”（数小时、有挑战的战役），其评测标题即以 “Hand & Eye Tracking” 为关键词【媒体：[UploadVR 2025 最爱](https://www.uploadvr.com/best-quest-pcvr-psvr2-apple-vision-pro-games-2025/)】。

#### 1.3 眼动专属玩法的探索：《Hero Bootcamp》与学术原型

- **《Hero Bootcamp》**（Petricore 与 Meta 合作，2025-12-05 随 UploadVR Winter Showcase surprise launch，免费；新闻稿 dateline 2025-12-05）：Unity 制作的眼动聚焦迷你游戏合集（激光眼、念力、X 光视觉、时间冻结等超能力小游戏与 SHAT 测试），目标是“把眼动作为核心玩法机制展示”；眼动功能**仅 Meta Quest Pro 支持**，Quest 2/3/3S 可在无眼动情况下完整游玩（Petricore 官网称作品首发面向 Quest Pro、后续扩展支持 Quest 2/3）【官方/媒体：[Petricore 作品页](https://petricoregames.com/portfolio/hero-bootcamp/)、[GamesPress 新闻稿原文](https://www.gamespress.com/zh-CN/Eye-vengers-Assemble-Hero-Bootcamp-Petricores-Free-Vision-Focused-VR-M)、[VR Today](https://vrtodaymagazine.com/free-vr-mini-game-hero-bootcamp-on-meta-quest/)（本核查环境直连 TLS 失败，URL 经搜索索引与 Petricore 官方新闻列表佐证）、[Capsule Computers](http://www.capsulecomputers.com.au/2025/12/eye-vengers-assemble-hero-bootcamp-petricores-free-vision-focused-vr-mini-game-collection-surprise-launches-today-on-meta-quest/)（同一新闻稿转载，站点对自动化抓取返回 403）】。
- 学术侧已有更激进的眼动机制：CHI 2024 扩展摘要《Eye Ball: Gazing as a Dilemma in a Competitive Virtual Reality Game》把"注视"本身做成竞争博弈中的两难选择【学术：[ACM](https://dl.acm.org/doi/10.1145/3613905.3650876)】；FDG 2025 论文《Is the Jedi Force Pull Method Effective? Evaluating Eye-Tracked Object Grabbing in VR》评估眼动抓取（"绝地拉物"）的可用性【学术：[ACM](https://dl.acm.org/doi/full/10.1145/3723498.3723695)】；华盛顿大学课程项目《To Look or Not To Look》做了"利用眼动的 VR 恐怖体验"【学术：[报告 PDF](https://courses.cs.washington.edu/courses/cse493v/23sp/public/report_15.pdf)】；GitHub 上有 Unity 6 眼动游戏《Red Light, Green Light》探索"眼动作为自然输入"【社区：[JJ-Kira/red-light-green-light](https://github.com/JJ-Kira/red-light-green-light)】。

**模式提炼**：眼动在游戏里至少有五种用法——(a) 注视即光标/选中（Gears & Goo）；(b) 注视蓄力/充能/显形；(c) 视线方向即瞄准（高速过山车射击尤其有价值）；(d) 注视作为博弈/社交信号（对视、不能看）；(e) 眨眼/凝视时长作为离散输入。PICO Space Pro 的眼动扩展齐备，但**游戏级眼动玩法在 PICO 生态里几乎还是空白**，这是占位机会。

#### 1.4 2025 年度榜单中的 MR / 手势 / 舒适设计 winners

Road to VR 2025 年度奖（2025-12-23，资格线 2025-12-19 前发售）【媒体：[Road to VR](https://www.roadtovr.com/best-vr-games-2025-awards-quest-3-pc-psvr-2)】：

| 奖项 | 作品 | 平台 | 对我们有用的设计点 |
| --- | --- | --- | --- |
| Game of the Year（PC VR） | **Ghost Town**（Fireproof，《The Room》团队） | Quest/PCVR/PSVR2 | 观察 + 实验式谜题，PC 版光影最佳 |
| Quest 年度 | **Marvel's Deadpool VR**（Twisted Pixel） | Quest 3/3S | 多小时、高制作密度的 VR 叙事动作标杆 |
| PSVR2 年度 | **Arken Age**（VitruviusVR） | 全平台 | "高度 diegetic"的物理升级/合成：实体工作站、漏斗收材料 |
| **Mixed Reality Design** | **Laser Dance**（Thomas Van Bouwel） | Quest 3/3S | **纯裸手追踪**；在任意房间里从 A 点穿越激光网格到 B 点，触激光重置；60 秒学会；适配任意房间；适合投屏围观 |
| **Locomotion Design** | **Reach**（nDreams） | 全平台 | 跳跃=按住 A + 向上挥臂；盾牌射入磁槽成抓手、箭硬化成攀爬点、钩索保留摆荡动量；"相当舒适" |
| Indie | **Quantum Void**（Tactical Nounours，单人） | Quest/Steam | 单人 Early Access 做出完整度极高的太空探索 sim |
| Immersion | **Cave Crave**（3R Games） | 全平台 | 洞穴攀爬 + 真实洞穴更新，与救援顾问合作 |

UploadVR 2025 手势/MR 专项榜（2025-12-23，Ian Hamilton / Henry Stockdale）【媒体：[UploadVR](https://www.uploadvr.com/best-2025-hand-tracking-mixed-reality-early-access-games/)】：

- **最佳手势游戏：《Jigsaw Night》**（独立开发者 Steve Lukas）：拼图块可近抓远递、可传给朋友；手柄可做远距离精确操作；支持 LIV、colocation（同空间共玩）、**用玩家自己的照片生成拼图**；被评"交互设计大师课"。
- **最佳 Early Access MR：《Laser Dance》**："第一款必备 MR 游戏"。
- **最佳 MR 游戏：《Little Critters》**（Purple Yonder，《Little Cities》团队）：把塔防直接放进玩家战斗位置的 MR，"疯狂、易上手"。
- **最佳 MR App：《Figmin XR》**（Javier Davalos）：空间创作沙盒，支持 Quest/AVP colocation 与 iPhone 客户端（手机拖动物体进入同一虚拟房间），连续两年获奖。
- 其他值得记录的 MR/手势作品：**《Dimensional Double Shift》**（Job Simulator 式多人任务喜剧，脱离 beta）、**《Loop One: Done》**（用无人机/机器人"录制循环"的 MR 自动化游戏）、**《Super RC》**、**《Galactic Traffic Control》**（PICO 商店中文名《银河交通管制》）、**《Healer》**（MR roguelite）、**《Banners & Bastions》** 与 **《Table Troopers》**（桌面式 MR）、**《Pocket Lands》**（Minecraft 式世界建造）、**《Stay: Forever Home》**（养毛绒伙伴）、**《Star Wars: Beyond Victory》**（Quest 3）。

UploadVR 2024-10 的 Quest MR 长榜（25 款）还提供了品类全景【媒体：[UploadVR MR 榜](https://www.uploadvr.com/best-mixed-reality-experiences/)】：Track Craft（桌面轨道赛车+赛道分享+同室 co-location）、Sky Runner（空间网格变战场的无人机）、Puzzling Places（照片级 3D 拼图）、Drop Dead: The Cabin（家变成僵尸攻击的小屋，门窗被 targeting）、Spacefolk City（浮空城市建造）、Starship Home（客厅变飞船）、Airspace Defender（**裸手手势发射导弹/激光的 Missile Command**）、Angry Birds: Isle of Pigs（房间当弹弓场）、Guardian of Realms（客厅战场、躲砍保护水晶）、Cubism（裸手积木谜题 90 关）、Pianovision（真实电钢琴上方落音符）、Pencil（戴头显用真铅笔学画）等。

#### 1.5 裸手动作与魔法的两个标杆

- **《Jungle Man》**（Megaverse / Fun Train，2025-07-16 UploadVR 上手）【媒体：[UploadVR](https://www.uploadvr.com/jungle-man-mixed-reality-impressions/)】：房间扫描后藤蔓、石阵、墙上门户"完美填满整个扫描区域"；**仅裸手、不支持手柄**，双手控制小人攀爬/抓藤/荡跃/跳；三生物群系（丛林/沼泽/火山）、程序生成、20 关门控；推荐 **3×4 m** 活动区；主要问题是 Meta 手势追踪偶发粘滞与死亡动画重复。
- **《Waltz of the Wizard》**（Aldin）：MR 魔导施法沙盒的长期标杆，2025 年成为**首款更新支持 PS VR2 手势追踪的游戏**，UploadVR 上手标题称手势更新带来"自然魔法"【媒体：[UploadVR 上手](https://www.uploadvr.com/waltz-of-the-wizard-psvr2-natural-magic/)、[GamesBeat](https://gamesbeat.com/waltz-of-the-wizard-hand-tracking-hands-on-magic-in-your-hands/)、[VR 陀螺中文报道](https://prod.vrtuoluo.cn/542025.html)】。我们 Neon Coaster 的魔导分支与 C6《魔导画符沙盒》应对标其"手势即咒语"的反馈密度。

#### 1.6 PICO 平台上已经存在的 MR 游戏信号

PICO 全球/中国商店检索到的相关条目（2026-12-04 检索）【商店：[PICO Store 全球](https://store-global.picoxr.com/global/detail/1/7575518007993221154)、[PICO 中国《银河交通管制》](https://store.picoxr.com/cn/m/detail/1/7596840486392823813?site_redirect=1)、[《MR坦克大战》](https://store.picoxr.com/cn/m/detail/1/7663405236786151460?site_redirect=1)、[《Flappy XR》](https://store.picoxr.com/cn/m/detail/1/7557866009441353781?site_redirect=1)、[《保持稳定》](https://store.picoxr.com/cn/m/detail/1/7581815196054847541?site_redirect=1)、[Tiny Siege](https://store-global.picoxr.com/global/detail/1/7701255615481528335)、[MR Halloween](https://store-global.picoxr.com/global/detail/1/7699672352007061509)】：

- 《My RC Plane: Mixed Reality》（遥控飞机 MR）、《Tiny Siege》（微缩攻城）、《Make It Stable》（保持稳定，物理平衡类）、《MR Halloween》、《Airspace Defender》、《Motion Soccer PRO》、《Tactical Archer 2.0》。
- Variety 2026-12-01 独家报道（Naman Ramachandran）：**香港背景五集 MR 侦探黑色剧《Coltrane》（主演 AACTA 奖得主 Diana Glenn）2026-12-02 在中国 PICO 上线，是 PICO Space Pro 中国发售日的官方首发作品之一**；由澳大利亚 New Canvas 与 Jacaranda Productions 联合 PICO（字节跳动旗下）制作，第 1 集免费、第 2–5 集打包售卖【媒体：[Variety](https://variety.com/2026/digital/news/mixed-reality-noir-coltrane-diana-glenn-china-pico-1236962926/)；2026-12-04 复查可读取正文，标题/日期/平台/主演/集数均核实】。这说明 PICO 中国区已有 MR 叙事作品的发行先例。
- Resolution Games 的 **《Spatial Ops》最初于 2024 年登陆 Meta Quest 与 PICO 头显**，2026-04-21 才推出 Vision Pro《Campaign Edition》（$9.99，需空间手柄，举例支持 PS VR2 Sense）；其 MR 做法是把敌方传送门放进玩家真实环境【媒体：[GamesBeat](https://gamesbeat.com/resolution-games-launches-spatial-ops-on-apple-vision-pro/)、[Resolution 官网](https://www.resolutiongames.com/spatialops)】。**这证明 PICO 是国际 MR 厂商的常规首发平台之一**，也说明"MR 射击 + 真实房间"在 PICO 上有商业先例。

### 二、过山车类 VR：舒适度与爽感设计最佳实践

#### 2.1 晕动症的工程共识（官方指南 + 实践协议 + 学术框架）

**Meta 官方《Locomotion Comfort & Usability》（页面更新于 2025-12-17）**【官方：[Meta for Developers](https://developers.meta.com/horizon/design/locomotion-comfort-usability/)】的可执行规则：

- 必须提供移动方式备选与**坐姿默认**；坐姿高度用系统报告的玩家身高并允许自定义，不能只由头显离地高度推导；给坐姿用户同等移动范围与人工转向。
- 传送要保留朝向：传送后意外改变朝向是明确的致晕原因；若改朝向必须有意、可预测，并用眨眼/ warp / 空间音频辅助重定向。
- 平滑移动最小化加速度：使用**量化速度**（停/走/跑固定档即时切换）与**步进式平移**（短距离快速传送步）；速度匹配真人——步行约 **1.4 m/s（3 mph）**、跑步约 **2.8 m/s（6 mph）**；相机碰撞要提前减速而非瞬间归零；相机高度相对地面稳定。
- 角度限制用固定可预测档位：Meta 指南在“限制移动轴（Restrict movement axes）”条目中给出“限制到特定轴或角度（如 **15° / 30° / 45° / 90° / 180°**）”的示例（该页未把这组数字明确标为 Snap Turn 预设，Snap Turn 在页内仅作通用舒适技术提及；30–45° 步进+黑场的具体建议来自下文 exoa 实践指南）；最保守配置只允许前后移动、靠身体真实转向。
- 运动时用暗角遮蔽屏幕边缘，高级暗角应选择性遮蔽最强运动 cue 区域；用**自然遮挡物（车厢、座舱、头盔）**与不透明外围几何降低外周光流；随速度动态降低纹理细节。
- 可使用 **IVB（独立视觉背景）**：稳定的、跟随头部的环境让世界看起来绕用户运动，但行为反常需谨慎。
- 保持稳定帧率；ATW 不能替代真实渲染性能；虚拟相机必须与物理头部位姿对齐。

**实践指南（exoa.dev）**【媒体/技术博客：[原文](https://exoa.dev/blog/vr-locomotion-without-motion-sickness)】补充了可直接抄进我们引擎的参数与验收方法：

- 动态暗角是摇杆移动"最有效的单一工具"；Unity 样例默认强度 `0.6`、速度参考 `5 units/s`、半径从零速 `1.0` 收到最大速 `0.4`，默认参数下半径约 `0.64`；强度与半径都应玩家可调。
- 加减速用缓动曲线而非线性；**突然停止与突然启动同样危险**；撞墙应沿表面滑动并渐减速。
- 头部旋转直接喂相机、零延迟、不平滑不滤波、"绝不覆盖玩家头部旋转"；Snap Turn 用 30–45° 并加短暂黑场/闪烁。
- 高速/飞行内容三招（以《Eagle Flight》为例）：给玩家**可见身体/鸟模型作为座舱等价稳定参照**；调校输入与视觉速度的关系避免"感觉过快"；把视觉压弯与身体倾斜/手柄输入耦合，给前庭一个运动预测。
- 删除头部摆动、呼吸模拟、闲置摇晃等振荡相机效果；不要把 FOV 拉超过物理屏幕；注意 strafe 动画引入的相机 roll。
- **新手测试协议**：至少 5 名没有"VR 腿"的测试者（不要只用开发者/老手）；0–10 晕动量表，在 **5、15、30 分钟**及突发不适时采样；在最低规格目标设备上测；**若有人在 5 分钟时给 ≥4 分（即使是传送场景），视为相机/加速度/帧率/实现缺陷**；新玩家约 20 分钟应鼓励休息。

**学术框架**：Porcino 等的指南论文（arXiv:2207.06346，正式发表于 SeGAH 2022，DOI 10.1109/SEGAH54908.2022.9978552）把致晕因素归为九类：locomotion、acceleration、field of view、depth of field、degree of freedom、exposition use time（暴露时长）、latency-lag、static rest frame、camera rotation【学术：[arXiv 摘要](https://arxiv.org/abs/2207.06346)】。2025 年 ACM VRST 论文《The Impact of Sensory Levels on Presence and Cybersickness in VR》与 SIGGRAPH 2025 课程《VR That Doesn't Make You Sick》代表最新研究线【学术：[VRST 2025](https://dl.acm.org/doi/full/10.1145/3756884.3766030)、[SIGGRAPH Course](https://dl.acm.org/doi/full/10.1145/3721241.3733992)】；arXiv:2502.15227 提出"外周传送"作为移动中的静止参考帧设计【学术：[arXiv](https://arxiv.org/html/2502.15227)】；高通有公开的晕动症缓解电子书《Reducing Cybersickness in Virtual Reality》【官方/厂商：[Qualcomm PDF（Wayback 存档，9 页）](https://web.archive.org/web/20230811023054/https://developer.qualcomm.com/system/files/ebook_cybersickness_qdn_vfinal2.pdf)；原 developer.qualcomm.com 链接 2026-12-04 核查已 301 跳转至 Qualcomm Developer 首页，存档 PDF 核实为 Qualcomm 官方电子书】。

**过山车专属实证**：EACE 2025 论文《Analyzing the Effects of Upper Body Movement and Environment Size on VR Sickness Using a Mine Cart Rollercoaster Game》用矿车过山车游戏实验**上半身运动与环境尺寸对晕动/存在感的影响**【学术：[ACM DOI](https://dl.acm.org/doi/10.1145/3746175.3746198)，全文抓取被 403 拦截，仅核实题录】；CHI 2019 论文《Abstract Machines: Overlaying Virtual Worlds on Physical Rides》研究在实体骑乘设施上叠加虚拟世界【学术：[PDF](http://library.usc.edu.ph/ACM/CHI2019/1proc/paper581.pdf)】。行业侧的反面案例是 2017 年马德里 VR 过山车碰撞致伤事件（2017-07-16 马德里 Parque de Atracciones 主题公园 “Tren de la Mina” 过山车两节车厢相撞，33 人受伤、含 6 名 10 岁以下儿童，27 人送医； ride 配 Gear VR 头显，报道认为戴头显大概率不是事故原因但加剧了意外感）【媒体：[VRScout 2017-07-17 报道（Wayback 2024-01 存档）](https://web.archive.org/web/20240121162114/https://vrscout.com/news/vr-roller-coasters-collide-madrid/)；原 vrscout.com 链接 2026-12-04 核查返回 404，存档全文已核实】，提醒“VR 过山车 + 实体运动/多人”场景的安全边界设计。

#### 2.2 头部过山车产品的爽感与舒适设计（Epic Roller Coasters 访谈）

VR News Today 2026-11-25 对 B4T Games（巴西，2017 年成立，创始人 Fernanda Bailer / Lennon Bisolo，团队有实体过山车模拟器公司 Rilix 背景）的专访【媒体：[访谈原文（德语）](https://vrnewstoday.com/de/b4t-games-epic-roller-coasters-exclusive-interview/)】要点：

- **"不能只告诉玩家他在高处，必须演给他看"**：高度用视觉参照（轨道下方的地面、建筑、参照物）表达；速度用视觉运动 + 声音 + 手柄触觉共同传达；在没有物理运动的情况下用多通道制造速度与高度感。
- **90 FPS 是最大工程挑战**：物理、写实画面、音频、触觉必须协同。
- 舒适手段明确点名：**隧道视野式暗角（"Helm mit Tunnelblick"）** 与 **MR 模式**（引入真实世界降低迷失）；并关注触觉背心、运动座椅等外部硬件。
- 轨道设计 = 真实过山车原理 + 不可能场景（太空、恐龙、魔法、极光）；每条轨道用**短叙事节拍/动画布景**补充上下文（轨道时长不足以承载长故事）。
- 内容运营：**5 条免费轨道 + 40 多条付费轨道**；主题合作包括 Winx Club（三章剧情）、Dinosaur Hunt、The Clown Show（废弃恐怖游乐园）、Aurora（北欧神话极光）。
- **玩家共创机制**：射击模式源于玩家"建议双持武器"，团队加入后保留；不受欢迎的更新会回滚或保留旧版本入口。
- 跨平台（Quest + PCVR/Steam）最大挑战是内存/存储导致的内容体量约束；眼动/MR/手势/触觉等平台特性需要额外组织代码避免平台 bug。
- 文中"超过 1,000 Millionen Spieler"的数字疑似翻译/格式问题，本报告不采用具体玩家数。

#### 2.3 对过山车设计的综合清单（我们的 Neon Coaster 应对照验收）

把上述证据与 Neon Coaster 现状（`Boulea7/neon-coaster-xr` README 已实现：720 点 Catmull-Rom 样条、能量守恒速度 `v=clamp(sqrt(v0²+2gΔh),vmin,vmax)`、平行传输标架、`atan(v²k/g)` 侧倾、时速/G 值遥测、全沉浸/动态暗角/MR 座舱三模式、4 模式、眼动+捏合+手柄+鼠标四输入、程序化 WebAudio、72–90 FPS）对照，研究给出的**增量设计规则**：

1. **速度曲线优先于峰值**：持续恒定高速比频繁加减速舒适；俯冲段用缓入缓出，链条爬升段提供"慢而稳"的预期；G 值/速度遥测应在 HUD 可见并可设上限（Meta 量化速度思路）。
2. **暗角与 G/速度绑定而非仅速度**：现有 shader 已"高速俯冲与大 G 侧倾自动收窄"，应再加玩家可调强度（默认 0.6 档）与"关闭/弱/强"三档，并在设置里写明 Comfortable/Moderate/Intense 预设。
3. **座舱参照帧要"实"**：车厢前杠、仪表盘、扶手是稳定 IVB；MR 模式下车厢本身悬浮在真实房间中，应保证车厢几何在视野下方/周边持续可见且不被 shader 过度透明化。
4. **高度与速度的"演出"**：每个俯冲前给 1–2 秒参照物（塔顶、悬崖边、轨道端点），俯冲中用粒子/雨/光流强化速度；声音随车速合成（已有），可再加随 G 值的低频体感映射到 HyperSense（50–500 Hz 线性震动做风速/碰撞微震）。
5. **交互密度服务于节奏**：射击/施法目标应放在轨道前进方向的自然视野内，眼动锁定 + 捏合/扳机发射可降低高速下手柄瞄准负担（概念 C1）；连击与子弹时间是"爽感放大器"，但子弹时间的速度突变要做平滑过渡（现有 0.56× 变慢应有 ramp）。
6. **新手分级**：scenic 0.82× 已有观光档；应再做"舒适学院"引导（静态车厢 → 低速 30 秒 → 标准档），首次启动强制 30 秒舒适说明与晕动自评入口；按 exoa 协议做 5 名新手 5/15/30 分钟测试并记录。
7. **时长与休息**：单圈约 1–2 分钟、模式循环；连续游玩 20 分钟提示休息；Demo/展会场景做"90 秒精华圈"（俯冲 + 一次战斗 + MR 切换），正好对应赛事 3 分钟实录的前 15 秒钩子。
8. **MR 座舱的安全与对齐**：MR 模式隐藏天空盒/远景是对的；应在开局做房间边界提示（类似 Jungle Man 的 3×4 m 建议），并提供"座舱固定在安全坐姿区"的锚定选项，避免玩家在 MR 中以为轨道可站立走动。
9. **UGC 与社区**：Track Craft 的编辑器 + 排行榜 + 社区赛道、Epic 的 40+ 付费主题轨道证明"轨道编辑器/主题 DLC"是长期商业模型；Neon Coaster 已有称号/排行榜，下一步做**轨道卡片分享（种子 + 布局 JSON + 挑战参数）**与轻量编辑器（概念 C3/C4）。
10. **性能红线**：B4T 把 90 FPS 视为最大挑战；我们应在 Space Pro 真机用 `spacepro xr perfetto` / `soak-test` 验证复杂 MR + 粒子场景的帧时间，而不是只看浏览器帧率。

### 三、适合眼手交互的"惊艳"玩法模式（可复用模式库）

从上述案例抽象出 8 个可直接套用的模式，每个都标注验证作品与 PICO 适配点：

1. **注视选择 + 捏合操纵（Gaze-Pinch Manipulation）**：眼动做光标/选中，捏合做抓取/放置，落点必须有明确预览（激光/阴影/轮廓）。PICO Shared Space 的 InteractionKit 已把眼手捏合映射为标准点击/拖拽，热区 ≥60 dp【本仓库 `docs/CONTROLLERS_AND_TRACKERS.md`】。适合：塔防、拼图、桌面建造、菜单。
2. **手影/手形作为谜题语言（Hand-Shadow Language）**：用 26 关节手部姿态 + 投影解析匹配符号；Cueva 年度获奖验证。适合：光影谜题、叙事、亲子/展会。
3. **空中画符/手势咒语（Gesture Spellcasting）**：轨迹模板识别（$1 Recognizer / 自定义方向序列）+ 手势语义 + 震动/音效反馈；Waltz of the Wizard 验证。适合：动作沙盒、过山车战斗、派对。
4. **裸手全身摆动 locomotion（Hand-Only Kinesthetic Movement）**：抓握/挥臂驱动角色移动，身体动作提供运动预测、降低晕动；Jungle Man / Reach 验证。必须做空间边界与安全提示。
5. **真实房间即关卡（Room-as-Level）**：用空间网格/锚点把玩法绑定到真实墙、地、家具；激光网、僵尸小屋、桌面轨道、房间塔防都是此模式。PICO `<10 ms` VST + 空间网格能力是核心卖点。
6. **桌面微缩剧场（Tabletop Diorama）**：世界悬浮/锚定在茶几高度并略上仰，玩家伸手进入；避开桌面 clutter（Gears & Goo 的教训）；适合策略、桌游、叙事、AI 跑团。
7. **自拍照片/玩家内容驱动（Personal-Content Puzzle）**：玩家照片 → 3D 拼图/关卡；Jigsaw Night 获奖；天然适合社交传播与 GazeDrop 传图联动。
8. **围观友好 + 投屏 + 同空间共玩（Spectator & Colocation）**：Laser Dance/Jigsaw Night/Track Craft 都强调 TV cast 与旁观者；PICO 有 `spacepro cast`（HTTP-FLV :3342 / scrcpy）与录屏能力，展会与家庭场景刚需。

### 四、20 个适合我们做的游戏概念

> 每个概念给出：一句话卖点 / 核心机制 / 所需素材与能力。优先级与排期见第五节。概念编号 C1–C20。

**A. 过山车与轨道（延续 Neon Coaster，吃赛事窗口）**

- **C1 《霓虹眼锁：Coaster Gaze-Lock》**
  - 一句话卖点：过山车上不用抬手柄瞄准——眼睛盯住无人机，捏合/扳机即发射，视线越稳连击越高。
  - 核心机制：用 `XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking` 做注视锁定（目标高亮 + 锁定环 +  dwell 0.15s 确认），捏合或手柄扳机开火；高速段眼动瞄准、低速/菜单段眼动选择；手柄射线作为无眼动设备/追踪丢失时的完整回退；眼动命中率进入评分与称号。
  - 所需素材：复用 Neon Coaster 双轨道与无人机/幽灵；新增 gaze ray 锁定层、锁定 UI shader、眼动数据调试面板；HyperSense 命中震动；真机眼动精度实测。
- **C2 《客厅轨道师：Room Rail》**
  - 一句话卖点：把磁悬浮轨道沿着你家茶几、墙壁和书架盘旋，用真实家具当弯道障碍。
  - 核心机制：MR 模式下用空间网格/锚点在真实房间生成闭合样条轨道（桌面段 → 沿墙爬升 → 穿过门框），玩家可在网格上放轨道节点与加速门；小车自动跑，玩家在轨道边用手势放机关/射击；第三人称 MR 视角保证舒适（Track Craft 模式）。
  - 所需素材：PICO Spatial Mesh/AR Foundation 网格查询、Catmull-Rom 样条生成器、Kenney Furniture/Marble Kit（CC0）、轨道部件吸附系统、边界安全检测。
- **C3 《轨道卡片：Coaster Cards》**
  - 一句话卖点：每一条轨道都是一张可分享的"赛道明信片"，朋友用同一串种子复现并挑战你的成绩。
  - 核心机制：轨道布局（控制点 + 主题 + 机关 + 速度档）序列化为短 JSON/种子码；本地排行榜 + 异步幽灵车；分享卡片含关卡号、轨迹缩略图与挑战参数（延续《引力邮差》轨迹卡设计）；支持扫码/局域网/GazeDrop 投递卡片。
  - 所需素材：确定性随机/样条序列化、幽灵回放、卡片渲染图（`spacepro xr capture-shot`）、GazeDrop 文件通道。
- **C4 《舒适过山车学院：Comfort Coaster Coach》**
  - 一句话卖点：全球第一款把"防晕训练"做成游戏关卡的过山车——从静态车厢到 143 米俯冲，逐级解锁。
  - 核心机制：分级课程（坐姿静态 → 低速观光 → 标准 → 极速），实时显示速度/G 值/暗角强度；内置 0–10 晕动自评与 5/15/30 分钟提醒；动态暗角参数可调并记忆；完成"舒适毕业"后解锁极速轨道；同时产出匿名化的舒适遥测报告供我们迭代。
  - 所需素材：Neon Coaster 舒适系统改造、自评 UI、本地遥测日志、新手测试协议脚本（可并入 `spacepro xr` 工具）。

**B. 手影与手势（押注年度大奖验证的新范式）**

- **C5 《手影洞窟·山海经》（Hand-Shadow Cave）**
  - 一句话卖点：用你的双手在真实墙面上投出神兽影子，解开一万年（和五千年）的光影谜题——2026 年度 AVP 游戏玩法的中国神话版 + 双人协作。
  - 核心机制：开局"绕石扫描"仪式完成房间网格；墙面/虚拟壁画出现《山海经》神兽轮廓（九尾狐、烛龙、精卫）；玩家用 26 关节手摆出对应手形，系统解析手影轮廓与目标的 IoU/特征匹配，正确则壁画"活化"（动画 + 空间音效）；支持双人各控一面墙/合作拼合；MR 中用虚拟光源 + 手部深度生成投影；含"影子裁缝"式双投影面互锁谜题。
  - 所需素材：PICO 手部关节数据、手形/轮廓匹配算法（模板 + 几何特征）、投影 shader、原创山海经剪影与壁画美术（可用程序化几何 + CC0 纹理，避免直接临摹文物图像的版权问题）、空间音频、双人局域网（复用 GazeDrop mDNS/Go 桥）。
- **C6 《魔导画符沙盒：Gesture Grimoire》**
  - 一句话卖点：在空中画一个圆放出护盾、画一道折线劈下闪电——裸手就是魔杖，沙盒里想怎么施法就怎么施法。
  - 核心机制：手势轨迹识别（$1  recognizer + 方向/曲率特征）映射符文（圆=盾、Z=闪电、三角=火、捏合拖拽=抓取/念力）；关卡为"用指定符文组合解开机关/击退暗影"，沙盒模式自由施法 + 可摆放靶子；施法有粒子、空间音与 HyperSense 震动；手柄可作为"法杖"替代输入。
  - 所需素材：手势识别库（可参考 A-Painter MIT 代码的笔划交互）、GLSL 粒子/VFX、Kenney 魔法/自然素材、程序化 WebAudio 施法音。
- **C7 《光影遮罩：Cover Room》**
  - 一句话卖点：用你的手、杯子或书本挡住虚拟光，在真实房间里投出正确的影子通路。
  - 核心机制：MR 透视 + 深度遮挡：虚拟光源照射，真实物体（经网格/手部深度）与虚拟物体共同投影；玩家移动真实物件或手，让影子落在目标机关上；关卡设计成"移动一次同时改变两处影子"的双目标谜题（继承《影子裁缝》）。
  - 所需素材：Passthrough 深度/网格、实时阴影与遮挡 shader、少量自制几何道具、谜题关卡数据。
- **C8 《手势派对工坊：Gesture Party》**
  - 一句话卖点：6 个只用手和眼睛的 60 秒小游戏，聚会时传给任何人、投屏看谁手速快。
  - 核心机制：合集含手影猜物、空中打地鼠（手势拍）、眼动盯靶、眨眼冲刺、手势节奏、双人手型对战；每局 30–90 秒、本地多人轮流/同屏、TV 投屏计分；免费 + 内购主题包，作为生态引流入口（对标 Hero Bootcamp + Laser Dance 的传播结构）。
  - 所需素材：迷你游戏框架、手势/眼动输入抽象层（与 C1/C5/C9 共用）、派对 UI、投屏录制。

**C. 眼动独创机制（PICO 生态空白点）**

- **C9 《视线游乐场：EyePlay》**
  - 一句话卖点：一款"只用眼睛就能通关"的免费迷你游戏合集——盯住靶心蓄力、用视线移动光标、眨眼触发。
  - 核心机制：6–8 个 gaze-only 微游戏（凝视射击、视线迷宫、对视反应、眨眼连击、注视显形）；眼动不可用时自动降级为手柄/触摸；每游戏 1 分钟、排行榜；作为 PICO 眼动能力的"演示盘"，也是赛事"最佳创意创作者"的轻量参赛作。
  - 所需素材：`XR_PICO_eye_tracking`/`XR_EXT_eye_gaze_interaction` 接入（WebXR 与 Unity 两条路各验一次）、gaze dwell/眨眼检测、极简程序化美术。
- **C10 《别盯着它：Don't Look MR》**
  - 一句话卖点：MR 恐怖游戏里，怪物只在你不看它时移动——而它就在你家客厅。
  - 核心机制：眼动驱动"凝视冻结"规则：玩家注视怪物时它静止/后退，视线移开（或转头看别处）时它逼近；利用 MR 房间网格让怪物从真实门/走廊出现；加入"余光"提示音与心跳空间音频；提供舒适开关（降低跳吓、暗角、无突发巨响）。
  - 所需素材：眼动视线射线与敌人 AI 状态机、MR 锚点、恐怖程序化音效、舒适选项；注意恐怖品类的年龄/商店分级。
- **C11 《对视博弈：Eye Contact Duel》**
  - 一句话卖点：和朋友（或 AI）隔着空间对视——你的眼神往哪看，决定你是说谎者还是猎手。
  - 核心机制：本地双机/同头显轮流或局域网 1v1 社交博弈：每回合玩家可选择"直视对方眼睛（建立信任/锁定）"或"看向线索（搜集信息）"，眼动数据作为博弈信号；AI 对手用模拟视线行为；复用 GazeDrop 的 mDNS 发现与加密通道做联机。
  - 所需素材：眼动数据采集与表情/视线可视化、局域网同步（Go 桥已有）、轻量卡牌/博弈规则、空间化角色。

**D. MR 房间与桌面玩法（商业验证最充分）**

- **C12 《激光穿越派对：Laser Grid Party》**
  - 一句话卖点：在你家客厅拉起间谍片激光网，裸手/身体穿越、触网重置，60 秒学会、投屏围观。
  - 核心机制：系统扫描房间后在两点间生成多层激光网格（直线/移动/闪烁），玩家从 A 到 B；支持单人计时、双人合作/竞速、自定义网格编辑器（用眼动+捏合放置激光节点）；旁观者通过 `spacepro cast` 看投屏与实时计分。差异化于 Laser Dance：加眼动放置、合作模式与中文场景主题（如"博物馆防盗"）。
  - 所需素材：MR 网格/边界、激光 shader、裸手与身体追踪（可用头显 6DoF + 手部，必要时 Motion Tracker）、派对计分与投屏。
- **C13 《桌面山海塔防：Tabletop Shanhai Defense》**
  - 一句话卖点：茶几上浮起一座山海经微缩岛，你用眼神调兵、捏合布阵，指挥神兽军团守住你的桌面。
  - 核心机制：Gears & Goo 式 gaze-pinch 单位调度 + Little Critters 式直接参战；悬浮微缩岛略上仰避开桌面杂物；资源（灵石/木材）由小人采集，塔/神兽布防，波次进攻；三星评价 + 沙盒摆拍；眼动选单位、捏合放置带激光落点预览。
  - 所需素材：Kotlin Spatial Compose 或 Unity Spatial 桌面锚定、程序化低模神兽/塔（Kenney 基础包 + 原创改色/Shader）、波次系统、HyperSense、多窗口战报副窗（满足赛事多窗口要求）。
- **C14 《客厅荡藤：Living Room Vine》**
  - 一句话卖点：戴上头显，你家客厅长出丛林，用真手抓住藤蔓荡过沼泽与火山。
  - 核心机制：Jungle Man 式裸手抓藤摆荡（抓握检测 + 摆动物理 + 松手惯性），程序生成关卡；开局扫描并标注 3×4 m 安全区，越界时虚拟藤蔓引导回中心/触发安全暂停；三生物群系 + 20 关门控 + 失败快速重开（跳过死亡动画）。
  - 所需素材：手部抓握/手势、藤蔓摆动物理、MR 房间适配、安全边界 UI、Kenney Nature Kit（CC0）。
- **C15 《房间空中交通管制：Room ATC》**
  - 一句话卖点：你是客厅上空的交通管制员，用眼动锁定、手势放行，让微型无人机和小车在家具之间安全起降。
  - 核心机制：在真实房间网格上生成多层航线（桌面车流、空中无人机、沿墙轨道），玩家调度放行/等待/改航，冲突预警；潮汐式流量变化；同一布局种子可复现并分享（与《潮汐灯塔》同源）；眼动锁定航班 + 捏合指令，手柄回退。
  - 所需素材：样条航线 + 冲突检测、MR 网格、Kenney 车辆/飞机包、调度 UI、种子分享。
- **C16 《你的房间密室：Your Room Escape》**
  - 一句话卖点：密室不在游戏里——谜题机关藏在你自己家的书桌、书架和门缝中。
  - 核心机制：房间扫描后把真实家具映射为机关载体（抽屉位置、书架顺序、桌面物品），玩家通过眼动观察热点、捏合操作虚拟道具与真实锚点；叙事为原创短篇（如"失踪的钟表匠"）；提供"手动摆放景台"兜底（扫描失败也能玩）；Ghost Town/The Room 式观察解谜节奏。
  - 所需素材：空间网格/锚点查询、热点交互框架、谜题脚本系统、少量原创叙事与美术。
- **C17 《照片拼图夜：Photo Jigsaw Night》**
  - 一句话卖点：把手机里的旅行照片（或 GazeDrop 刚收到的图）变成全家可拼的 3D 立体拼图，异地朋友也能递块。
  - 核心机制：任意照片自动切分为带厚度的 3D 拼块（边缘形状程序化），裸手近抓/远递、手柄精确操作；支持同空间 colocation 与局域网异地协作；拼图完成后照片以立体相框留在空间并可截图分享；GazeDrop 收到图片后一键"做成拼图"。
  - 所需素材：图像切分/拼图几何生成、手部+手柄双输入、多人同步（Go 桥/mDNS）、照片本地处理（隐私：不上云）。

**E. 社交 / AI / 生态联动（我们的独有护城河）**

- **C18 《AI 空间跑团：Spatial DM》**
  - 一句话卖点：一个住在你客厅里的 AI 地下城主，用空间语音和字幕主持桌游，你捏着微缩角色在真实茶几上冒险。
  - 核心机制：桌面微缩战场 + LLM 主持（端侧 HY-MT/llama 或用户自带云端 API）生成剧情/怪物/谜题；HoloVoice 提供实时双语字幕与说话人锚定（DM 语音固定在"主持水晶"位置）；Persona/Buffin 式 Agent 编排负责掷骰、状态、战斗结算；支持 1–4 人；战报可经 GazeDrop 分享。
  - 所需素材：LLM 桥接（复用 `persona-hub`/Go daemon）、HoloVoice 字幕/音频管线、桌面棋盘与程序化棋子、空间音频、规则引擎（先做一个原创轻量规则集避免 IP）。
- **C19 《空间桌游之夜：Spatial Board Game Night》**
  - 一句话卖点：把卡牌、骰子、棋盘铺在真实茶几上，朋友在各自 PICO/手机上加入，旁观者能投屏看全场。
  - 核心机制：原创/开源规则的 3–4 款轻桌游（卡牌谈判、骰子竞速、合作解谜），桌面为共享空间；局域网房间码加入（复用 tailcat/mDNS 桥）；手机可作手牌副屏（Figmin iPhone 客户端模式）；OpenLark/飞书机器人可选发送战报卡片（公开仓库版本不绑定任何个人账号）。
  - 所需素材：桌游规则与 UI、多人状态同步、手机 Web 副屏（WebSpatial/响应式 Web）、投屏。
- **C20 《手势节奏健身：Gesture Rhythm Fit》**
  - 一句话卖点：不用手柄——用双手划击空中音符、用眼神选择轨道，配合 Motion Tracker 全身动作的 MR 节奏训练。
  - 核心机制：节奏音符沿轨道/空间飞来，手型/挥击方向匹配（直拳、上挑、划圈），眼动用于菜单与目标锁定；Motion Tracker 捕捉躯干/深蹲；程序化生成音乐或 CC0 音乐库；强度分级与时长提醒；排行榜与周挑战。
  - 所需素材：节奏判定系统、手部轨迹识别、Motion Tracker 数据接入、音频时钟同步、Kenney/CC0 音乐或程序化配乐。

## 来源表

| 标题 | URL | 日期 | 要点 / 证据级别 |
| --- | --- | --- | --- |
| Apple reveals the winners of the 2026 App Store Awards（9to5Mac 汇总） | https://9to5mac.com/2026/12/03/2026-app-store-awards-winners/ | 2026-12-03 | 《Cueva de las Manos》获 AVP 年度游戏，"用手影与洞穴壁画互动"；Museas 获 AVP App 年度【媒体】 |
| Meet the 2026 App Store Award finalists（Apple Newsroom） | https://images.apple.com/bw/newsroom/2026/11/meet-the-2026-app-store-award-finalists/ | 2026-11-18 | AVP 游戏提名：Cueva de las Manos / Ping Pong Club / Spatial Ops【官方】 |
| Cueva de las Manos turns your living room into a stone-age cave（TapSmart） | https://www.tapsmart.com/games/cueva-de-las-manos/ | 2026-08-14（10-26 更新；JSON-LD 日期核实） | 开发者 Philipp Stollenmayer（TapSmart 页面误拼 Stollenmeyer，权威拼写经德语媒体/GetAVP 核实）；$3/£3（GetAVP $2.99）；绕石扫描仪式；手形手影解壁画谜题；房间变洞穴【媒体】 |
| The gelatinous grandeur of Gears & Goo（Apple Developer） | https://developer.apple.com/news/?id=dbunm29q | 2026-06-23 | Resolution Games；Apple Arcade；注视+捏合塔防；激光落点预览；悬浮上仰岛避开桌面 clutter；2025 ADA 创新提名【官方】 |
| Best 2025 Hand Tracking And Mixed Reality Games On Meta Quest & Apple Vision Pro（UploadVR） | https://www.uploadvr.com/best-2025-hand-tracking-mixed-reality-early-access-games/ | 2025-12-23 | Jigsaw Night 最佳手势；Laser Dance 最佳 EA MR；Little Critters 最佳 MR；Figmin XR；十余款 MR 作品名单【媒体】 |
| The Best VR Games of 2025 – Game of the Year Picks（Road to VR） | https://www.roadtovr.com/best-vr-games-2025-awards-quest-3-pc-psvr-2 | 2025-12-23 | Laser Dance 获 MR Design；Reach 获 Locomotion Design；Ghost Town/Deadpool VR/Arken Age/Cave Crave/Quantum Void【媒体】 |
| Our Favorite Quest, PC VR, PSVR2 & Apple Vision Pro Games Of 2025（UploadVR） | https://www.uploadvr.com/best-quest-pcvr-psvr2-apple-vision-pro-games-2025/ | 2025-12-23 | Gears & Goo 获 **Best New Apple Vision Pro Game**（非 AVP 年度游戏）；Ghost Town Quest 年度；Roboquest VR PCVR 年度；Arken Age PSVR2 年度【媒体】 |
| Best Mixed Reality Games & Experiences（UploadVR） | https://www.uploadvr.com/best-mixed-reality-experiences/ | 2024-10-26 | 25 款 MR 全景：Track Craft、Airspace Defender、Puzzling Places、Drop Dead: The Cabin、Cubism、Angry Birds 等机制与房间适配【媒体】 |
| Track Craft Review: Take This Out For A Drive（UploadVR） | https://www.uploadvr.com/trackcraft-review/ | 2024-08-28 | Brainz Gamify；Quest+Pico 同日；$19.99；MR 桌面 Slot Car + 轨道编辑器/分享/排行榜；默认第三人称舒适；4/5【媒体】 |
| Jungle Man Mixed Reality Impressions（UploadVR） | https://www.uploadvr.com/jungle-man-mixed-reality-impressions/ | 2025-07-16 | Megaverse/Fun Train；Quest 3/3S 独占；仅裸手抓藤荡跃；3×4 m；三群系 20 关；手势粘滞问题【媒体】 |
| Hero Bootcamp（Petricore 官方作品页） | https://petricoregames.com/portfolio/hero-bootcamp/ | 2025-12 | 与 Meta 合作；眼动核心机制迷你游戏合集；免费；Quest Pro 原生眼动，Quest 2/3 适配【官方】 |
| Petricore Unleashes Free Vision-Powered VR Mini-Game “Hero Bootcamp” on Meta Quest（VR Today） | https://vrtodaymagazine.com/free-vr-mini-game-hero-bootcamp-on-meta-quest/ | 2025-12-04 | 上线报道与定位；本核查环境直连 TLS 失败（curl/WebFetch 均不可达、无 Wayback 快照），URL 经搜索索引与 Petricore 官方新闻列表佐证存在，事实以 Petricore 官网与 GamesPress 新闻稿为准【媒体，链接待换网络复核】 |
| Hands-On: Waltz Of The Wizard's Hand Tracking Update Brings Natural Magic To PlayStation VR2（UploadVR） | https://www.uploadvr.com/waltz-of-the-wizard-psvr2-natural-magic/ | 2025 | 首款 PSVR2 手势追踪游戏更新；手势魔法【媒体，仅检索摘要】 |
| Resolution Games launches Spatial Ops on Apple Vision Pro（GamesBeat） | https://gamesbeat.com/resolution-games-launches-spatial-ops-on-apple-vision-pro/ | 2026-04-21 | Spatial Ops Campaign Edition $9.99；需空间手柄（PSVR2 Sense 为例）；原作 2024 年登陆 Quest 与 Pico；MR 传送门进真实房间【媒体】 |
| Spatial Ops 官方页（Resolution Games） | https://www.resolutiongames.com/spatialops | 2026 | MR 多人射击产品页【官方】 |
| Hong Kong-Set Mixed Reality Noir ‘Coltrane,’ Starring Diana Glenn, Launches in China as Pico Space Pro Launch Title（Variety） | https://variety.com/2026/digital/news/mixed-reality-noir-coltrane-diana-glenn-china-pico-1236962926/ | 2026-12-01 | 五集香港背景 MR 侦探剧；Diana Glenn 主演；2026-12-02 作为 PICO Space Pro 中国首发日作品上线；2026-12-04 复查正文可读，题录与细节核实【媒体】 |
| Locomotion Comfort & Usability（Meta Horizon Developers） | https://developers.meta.com/horizon/design/locomotion-comfort-usability/ | 页面更新 2025-12-17（WebFetch 核实；curl 直连被 400 拦截） | 量化速度 1.4/2.8 m/s；角度限制档 15/30/45/90/180°（原文在“限制移动轴”条目，非 Snap Turn 预设）；传送朝向；暗角/IVB/座舱；坐姿默认【官方】 |
| Designing VR Locomotion Without Motion Sickness: A Practical Guide（exoa.dev） | https://exoa.dev/blog/vr-locomotion-without-motion-sickness | 2025/2026 | 暗角参数默认 0.6/半径 1.0→0.4；缓动；30–45° snap；5 名新手 5/15/30 分钟 0–10 量表；≥4 分即缺陷【技术博客】 |
| A guideline proposal for minimizing cybersickness in VR-based serious games and applications（arXiv:2207.06346） | https://arxiv.org/abs/2207.06346 | 2022-07-13 提交；SeGAH 2022 正式发表（DOI 10.1109/SEGAH54908.2022.9978552，Crossref 核实） | 九类致晕因素框架：locomotion / acceleration / field of view / depth of field / degree of freedom / exposition use time / latency-lag / static rest frame / camera rotation【学术摘要+DOI 题录】 |
| Analyzing the Effects of Upper Body Movement and Environment Size on VR Sickness Using a Mine Cart Rollercoaster Game（ACM EACE） | https://dl.acm.org/doi/10.1145/3746175.3746198 | 2025 | 矿车过山车实验：上半身运动与环境尺寸对晕动/存在感影响【学术题录，全文 403】 |
| The Impact of Sensory Levels on Presence and Cybersickness in VR（ACM VRST 2025） | https://dl.acm.org/doi/full/10.1145/3756884.3766030 | 2025 | 感官水平对存在感与晕动影响【学术题录】 |
| VR That Doesn't Make You Sick（SIGGRAPH 2025 Course） | https://dl.acm.org/doi/full/10.1145/3721241.3733992 | 2025 | 晕动理解与缓解课程【学术题录】 |
| Peripheral Teleportation: A Rest Frame Design to Mitigate Cybersickness（arXiv:2502.15227） | https://arxiv.org/html/2502.15227 | 2025-02 | 外周传送/静止参考帧设计【学术题录】 |
| Reducing Cybersickness in Virtual Reality（Qualcomm 官方电子书，9 页） | https://web.archive.org/web/20230811023054/https://developer.qualcomm.com/system/files/ebook_cybersickness_qdn_vfinal2.pdf | Wayback 存档 2023-08-11 | 厂商晕动缓解电子书；原 developer.qualcomm.com PDF 链接 2026-12-04 核查已 301 跳转至 Qualcomm Developer 落地页，存档 PDF 经 pypdf 提取核实为 Qualcomm 官方电子书（9 页）【官方/厂商/存档】 |
| B4T Games Exclusive Interview: Epic Roller Coasters（VR News Today） | https://vrnewstoday.com/de/b4t-games-epic-roller-coasters-exclusive-interview/ | 2026-11-25 | 视觉参照演高度速度；90FPS；隧道暗角+MR 模式；5 免费+40 付费轨道；射击模式来自玩家建议【媒体访谈】 |
| Epic Roller Coasters（Steam 商店页） | https://store.steampowered.com/app/787790/Epic_Roller_Coasters/ | 在售 | 产品与 DLC（Neon Rider 等）【商店】 |
| Eye Ball: Gazing as a Dilemma in a Competitive VR Game（ACM CHI EA 2024） | https://dl.acm.org/doi/10.1145/3613905.3650876 | 2024 | 注视作为竞争博弈两难机制【学术题录】 |
| Is the Jedi Force Pull Method Effective? Eye-Tracked Object Grabbing in VR（ACM FDG 2025） | https://dl.acm.org/doi/full/10.1145/3723498.3723695 | 2025 | 眼动抓取可用性评估【学术题录】 |
| To Look or Not To Look: A VR Horror Experience that utilizes Eye-Tracking（UW CSE493v） | https://courses.cs.washington.edu/courses/cse493v/23sp/public/report_15.pdf | 2023 | 眼动恐怖原型报告【学术课程项目】 |
| JJ-Kira/red-light-green-light（GitHub） | https://github.com/JJ-Kira/red-light-green-light | 2025/2026 | Unity 6 眼动游戏探索眼动自然输入【社区/开源】 |
| lvela/roller_coaster_vr（GitHub） | https://github.com/lvela/roller_coaster_vr | — | Skyfall Tower Drop：Three.js WebXR Quest 过山车参考实现【社区/开源】 |
| PICO Store：My RC Plane: Mixed Reality | https://store-global.picoxr.com/global/detail/1/7575518007993221154 | 2026 检索 | PICO MR 游戏在售条目【商店】 |
| PICO 中国：银河交通管制 | https://store.picoxr.com/cn/m/detail/1/7596840486392823813?site_redirect=1 | 2026 检索 | Galactic Traffic Control 中文商店页【商店】 |
| PICO 中国：MR坦克大战 | https://store.picoxr.com/cn/m/detail/1/7663405236786151460?site_redirect=1 | 2026 检索 | PICO MR 坦克游戏【商店】 |
| PICO 中国：Flappy XR | https://store.picoxr.com/cn/m/detail/1/7557866009441353781?site_redirect=1 | 2026 检索 | 手势/眼动休闲 XR【商店】 |
| PICO 中国：保持稳定 Make It Stable | https://store.picoxr.com/cn/m/detail/1/7581815196054847541?site_redirect=1 | 2026 检索 | MR 物理平衡游戏【商店】 |
| PICO Store：Tiny Siege | https://store-global.picoxr.com/global/detail/1/7701255615481528335 | 2026 检索 | 微缩攻城 MR【商店】 |
| PICO Space Program 2026 官网 | https://spaceprogram-cn.picoxr.com/ | 2026 | 提交 11-25–12-19；决赛 12-26 北京；奖金池 ¥462,400【官方，细节经本仓库 `docs/CONTESTS_AND_AWARDS.md` 整理】 |
| PICO Space Program 规则 PDF | https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf | 2026 | 赛道与赛规【官方】 |
| PICO Web 交互文档 | https://developer.picoxr.com/document/web/interaction/ | 持续更新 | 眼手选择与手部关节数据的官方区分【官方】 |
| Boulea7/neon-coaster-xr（本生态开源项目） | https://github.com/Boulea7/neon-coaster-xr | v0.1.0（2026） | 双世界 WebXR MR 过山车现状：轨道参数、三重防晕、四模式、眼手/手柄输入、参赛包【本仓库/开源】 |
| HN Algolia API 检索（VR coaster / MR games / hand tracking / eye tracking） | https://hn.algolia.com/api/v1/search?query=VR%20roller%20coaster | 2026-12-04 检索 | HN 讨论以 2015–2022 旧帖为主，近期游戏设计讨论稀少【API/社区】 |

> 许可与合规：本报告引用的游戏名称、奖项与报道版权归原作者/媒体所有；概念描述为本仓库原创提案。落地素材继续优先使用 Kenney（CC0）、Poly Haven（CC0）与 MIT/Apache 代码并保留许可文本（见 `docs/SPATIAL_GAME_STUDIES.md` 的素材许可节）。报告不含任何个人信息、凭据或内部资料。

---

## 可落地的点子（按价值排序，写清做法与所需能力）

| 排序 | 点子 | 为什么现在做 | 做法（最小闭环） | 所需能力/栈 |  effort | 主攻目标 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | **C1 Neon Coaster 眼动锁定战斗 + C4 舒适学院**（在现有仓库增量） | 赛事提交截止 **2026-12-19**，Neon Coaster 已有提审包、双轨道、90fps 基础；眼动战斗是 PICO 生态空白且与"最佳沉浸体验内容（OpenXR）¥20,000"直接匹配 | ① 接入 eye gaze 扩展做锁定环 + dwell/捏合开火，手柄全回退；② 暗角强度三档 + 速度/G 上限 + 新手分级；③ 加 90 秒展会精华圈与 3 分钟实录（前 15 秒 MR 座舱切换 + 眼锁击毁无人机）；④ 真机跑 `spacepro xr soak-test` 30 分钟与帧时间 | WebXR/Three.js 或 Unity OpenXR；PICO eye tracking 权限；`spacepro xr perfetto/capture-video`；HyperSense | M（1–2 周增量） | PICO Space Program OpenXR 赛道 + 最佳创意；PICO Store EA |
| 2 | **C5 手影洞窟·山海经** | Cueva de las Manos 两天前（12-03）刚获 AVP 年度游戏，证明手影谜题的奖项与商业潜力；我们已有《影子裁缝》设计与投影解析思路；$3 级低价、单人可做、无手柄依赖 | 先做 WebXR 垂直切片：一个房间扫描仪式 + 3 个手影谜题（九尾狐/烛龙/鲸）+ 投影匹配；用 Kenney/程序化美术；录"手影→壁画活化"15 秒钩子；参赛跨赛道"最佳创意创作者 ¥10,000"并冲 OpenXR/Spatial 赛道 | WebXR 手部关节 + 自定义手形匹配 + 投影 shader；PICO VST；中文原创美术 | M（2–4 周） | 最佳创意创作者 + OpenXR；PICO Store 买断 ¥18–30；社交传播 |
| 3 | **C12 激光穿越派对** | Laser Dance 是 Road to VR 2025 MR Design 得主且被称"第一款必备 MR 游戏"；玩法极简、60 秒学会、天然适合展会与投屏；WebXR 原型最快 | 两周内做 WebXR 版：房间网格 + 两层激光 + 计时 + 投屏；加眼动放置节点的编辑器作为差异化；用 `spacepro cast` 录围观画面 | WebXR immersive-ar + 网格/命中测试；裸手/头显位姿；WebAudio | S（1–2 周） | 赛事创意奖；SideQuest/PICO 免费引流 + 付费关卡包 |
| 4 | **C13 桌面山海塔防** | Gears & Goo（UploadVR 2025 最佳新 AVP 游戏）与 Little Critters（UploadVR 最佳 MR）双重验证 gaze-pinch 桌面塔防；PICO Spatial Kotlin 赛道奖金最高（¥60,000）且要求多窗口 | 用 Kotlin Spatial Compose 做 Shared Space 悬浮岛 + gaze-pinch 单位；先 1 张图、3 种塔、10 波；独立战报副窗满足多窗口；主题用山海经差异化 | Spatial Compose 6.3.4 + InteractionKit；AGSL；多 Subwindow；`spatial-lint` | L（4–8 周） | 最佳 PICO Spatial 应用 ¥60,000；PICO Store 买断 |
| 5 | **C17 照片拼图夜** | Jigsaw Night 获 UploadVR 最佳手势游戏；"自己照片"是最强传播点；与 GazeDrop 生态联动形成独有故事 | WebXR/Unity 做照片→3D 拼块 + 单人拼图；GazeDrop 收到图片的导入入口；先做单机，联机放 v2 | 图像切分、手部/手柄交互；本地图片隐私；GazeDrop 协议 | M（3–5 周） | 最佳手势/MR 口碑；GazeDrop 联动演示；家庭场景 |
| 6 | **C18 AI 空间跑团** | 把 HoloVoice（字幕/语音）+ Persona/Buffin（Agent 编排）+ GazeDrop（分享）三个已有项目串成一个游戏，是"生态级"差异化，契合 Global Devpost Best Agentic Workflow / Frontier Models | 先做规则最小的原创合作桌游 + LLM DM（端侧模型兜底）+ 空间字幕；桌面棋子用程序化低模；录"AI 主持生成剧情"Demo | Go daemon 桥、sherpa/LLM、WebSpatial/Spatial Compose、空间音频 | L（6–10 周） | Global 赛事 Agentic/Frontier 奖；订阅/买断 |
| 7 | **C9 视线游乐场**（低成本占位） | Hero Bootcamp 验证眼动合集的传播；PICO 眼动游戏稀缺；可作为 C1/C5 的输入技术试验场 | 5 个 gaze 微游戏 + 手柄降级；先在 WebXR 验证 gaze 事件可用性 | WebXR eye gaze / PICO 扩展 | S（1–2 周） | 创意奖；免费引流 |
| 8 | **C2 客厅轨道师 / C3 轨道卡片** | Track Craft 在 PICO 同日发售且 4/5；UGC 轨道是长期留存；与 Neon Coaster 共用样条引擎 | 先做"房间网格 + 一段轨道 + 卡片分享"垂直切片 | 网格、样条、序列化、GazeDrop | M | PICO Store EA + UGC |

**不建议优先**：C10 眼动恐怖（机制新但恐怖品类审核/分级与晕动风险高，适合作为 C9 技术验证后的独立实验）、C20 节奏健身（赛道拥挤且依赖 Motion Tracker 到货实测）、C19 桌游之夜（多人同步工作量大，可作为 C18 的副产品）。

## 对现有项目的启示

**`pico-space-pro-kit` CLI / MCP（工程底座）**

- 新增 `spacepro xr gaze-probe`：枚举并实测 `XR_EXT_eye_gaze_interaction`、`XR_PICO_eye_tracking`、`XR_PICO_eye_tracker`、`XR_META_foveation_eye_tracked` 的可用性、权限（`com.picovr.permission.EYE_TRACKING` / `ETFR`）、注视射线频率与精度，输出 JSON 报告——这是 C1/C5/C9/C10/C11 的前置验收，也补全 `input-probe` 目前以手柄/手势为主的盲区。
- 新增 `spacepro xr comfort-test`：内置晕动测试协议（5/15/30 分钟 0–10 分采样模板、帧时间/掉帧/加速度突变日志、暗角状态记录），把 exoa/Meta 的验收方法工具化；Neon Coaster 与所有高速游戏可直接产出合规报告。
- `spacepro xr scaffold --template shadow-cave|laser-party|gaze-minigame|coaster`：生成 WebXR + Three.js 或 Spatial Compose 的最小可跑骨架（含眼手输入抽象层、舒适暗角、投屏录制配置、R1001/16KB 检查钩子），让 20 个概念的原型成本降到"填玩法"。
- 赛事窗口提醒：可在 `spacepro system preflight` 中加入 Space Program 截止日（2026-12-19）与提审清单（前缀 `【PICO Space Program 参赛作品】`、vibelab.yaml、海报尺寸、30 分钟 soak）的倒计时检查；`xr capture-video` 的 3 分钟模板可固化"15 秒奇观钩子"分镜。

**Neon Coaster（最直接的演进对象）**

- 玩法层：落地 C1 眼动锁定战斗（眼锁 + 捏合/扳机 + 手柄回退）与 C4 舒适学院（分级课程、暗角强度、G/速度上限、自评）；把 C6 画符施法从"瞄准释放"升级为"空中画符"。
- 形态层：增加 C2 房间网格轨道与 C3 轨道卡片分享；MR 座舱模式增加安全区提示与坐姿锚定。
- 验收层：按本报告 2.3 的 10 条清单做一次舒适审计，并用 5 名新手协议实测；真机 Perfetto 验证 MR + 粒子 90 FPS；更新 `docs/CONTEST_SUBMISSION_KIT.md` 的评分映射，突出"眼动原生 + 防晕体系 + 真实房间 MR"三个差异化。
- 注意现有 README 称项目"由 Gemini 4 Neon XHigh 完整打造"，后续人工/多 Agent 迭代时保持 MIT 许可与第三方素材许可清单。

**GazeDrop XR**

- 从"眼神锁定传文件"扩展为**游戏的眼动输入与联机基础设施**：`gazedropd` 可增加 gaze 事件/房间信令通道，支撑 C11 对视博弈、C17 拼图协作、C19 桌游房间码；mDNS `_gazedrop._tcp` 广播可复用为游戏大厅发现。
- 与 C17 的联动故事最顺：GazeDrop 收到的照片/截图在接收端浮出"做成拼图"按钮，直接拉起 Photo Jigsaw；这给 GazeDrop 一个非传输类的高频使用场景。
- 保持现有隐私红线：广播只含昵称/设备类型，不广播路径与 Token；游戏眼动数据默认不出局域网。

**HoloVoice XR**

- 空间字幕能力可直接成为游戏的**无障碍层**：《回声花园》已验证"静音通关"（可见脉冲 + 编号），可把 HoloVoice 的 3D 锚定字幕做成所有自研游戏的可选"语音字幕/旁白字幕"，覆盖听障与嘈杂展会环境（2026 App Store 文化影响奖《Hearing Buddy》正是端侧实时字幕方向，说明该价值被奖项认可）。
- C18 AI 空间跑团中，HoloVoice 的阵麦 + 声纹 + 端侧翻译可承担"DM 语音 → 空间字幕/多语言"，与 Persona 的 Agent 编排形成闭环。

**NetSight MR**

- 短期：NetSight 的 `netdeck-bridge` 与真机雷达/多协议控制可作为**游戏启动器与外设仪表盘**（手柄电量、帧率、控制器连接、UVC/串流状态），与 `spacepro gaming` 能力互补。
- 中期：C15《房间空中交通管制》可把 NetSight 发现的真实局域网设备（智能灯、摄像头、NAS）抽象为"房间里的真实地标/航班目的地"，但游戏默认使用纯虚拟目标，真实设备联动作为可选彩蛋且只读。
- NetSight 自身的"黑客视野"美学（AGSL 准星、贝塞尔连线）可反哺 C1/C9 的眼动锁定 UI 语言，保持生态视觉统一。

**Persona / Buffin / OpenLark 客户端**

- Persona 是 C18 AI 跑团的天然 DM 后端：多 Agent 驾驶舱可扩展"游戏主持人 Agent"（剧情、规则、NPC），3D 语音球与审批胶囊可复用为 DM 状态与玩家行动确认。
- Buffin 的 3D 拓扑体可用于游戏的"关卡/技能树/战绩拓扑"可视化与 Mod/状态审阅；E2EE 通道可承载多人游戏状态同步。
- OpenLark 客户端可做**战报/邀请卡片**的可选分享出口（飞书群发送拼图成绩、赛道卡片、跑团战报）；公开报告与开源版本中不绑定任何个人账号或企业数据，提交外部赛事前按 `docs/CONTESTS_AND_AWARDS.md` 的 COI 条款完成合规核查。

**空间小游戏矩阵（`examples/` 与 `docs/SPATIAL_GAME_STUDIES.md` 的七个提案）**

- 《影子裁缝》→ 升级为旗舰 C5《手影洞窟·山海经》，优先做可参赛垂直切片；其双投影面解析可复用为 C7。
- 《借景邮票》→ 与 C5/C17 共享"视点/构图判定"与照片输出；可增加"真实相机取景"模式（用 VST 画面做借景）。
- 《引力邮差》→ 演进 C3 轨道卡片与异步竞速；眼动瞄准可作为 C1 gaze-lock 的最小试验场（桌面轨道、低风险）。
- 《回声花园》→ 接入 HoloVoice 字幕/无障碍；其"种子一致的乐句"模式可扩展为 C8 派对合集的音乐小游戏。
- 《潮汐灯塔》→ 直接对应 C15 Room ATC，把两船调度扩成多层航线。
- 《弹珠补桥》→ 对应 C2/C3 的轨道搭建与部件吸附。
- 《微缩侦探》→ 对应 C16 房间密室的"前后演出对比"机制。
- 所有原型继续遵循文档既定原则：一次动作看得见变化、一局结束留下可带走的内容（轨迹卡/短谱/邮票/拼图），素材只用 Kenney CC0、Poly Haven CC0 与 MIT/Apache 代码并保留许可。

**商店与变现节奏**

- PICO Store 已有 Track Craft（$19.99）、Tiny Siege 等付费 MR 先例；建议组合：**免费引流合集（C8/C9）+ 买断精品（C5 ¥18–30、C13 ¥28–45）+ Neon Coaster EA（¥28–45）+ 轨道/主题 DLC**；UGC 卡片分享免费以拉留存。
- 赛事：12-19 前以 Neon Coaster v2（C1+C4）冲中国区 OpenXR/Unity 赛道；C5/C12 作为"最佳创意创作者"跨赛道作品；赛后再投 Global Devpost 等（见 `docs/CONTESTS_AND_AWARDS.md` 的赛事表与 COI 提示）。
- 传播素材按"先给旁观者看成品，再揭晓机制"的结构录制：手影活化、MR 座舱穿墙轨道、眼锁击毁无人机、激光网穿越四个 15 秒钩子最适合短视频与展会循环。

## 待验证

1. **PICO Space Pro 眼动在 WebXR（Chromium M138）与原生 OpenXR 两条路径下的实际暴露与精度**：仓库已核验 170 项 OpenXR 扩展含眼动扩展与权限名【本仓库 `docs/CONTROLLERS_AND_TRACKERS.md`】，但游戏级 gaze 射线频率、延迟、佩戴校准流程、WebXR 是否暴露 `eye-tracking` 特性尚未在本主题调研中实测；需用新增的 `spacepro xr gaze-probe` 在真机验证。
2. **裸手 26 关节在快速挥动、手影定格、抓藤摆荡下的追踪稳定性**：Jungle Man 的评测明确报告 Quest 手势追踪偶发粘滞【媒体】；PICO 的手部追踪在 MR 透视、暗光、手脸交叉场景的表现需自建测试集（含 5 名新手）量化。
3. **手影玩法的技术可行性与观感**：Passthrough 是彩色摄像头画面而非真实光学透视，虚拟光源/投影与真实房间光照的融合、手部深度质量、手影轮廓匹配的鲁棒性（不同肤色/光照/背景）需要垂直切片验证；Cueva de las Manos 的具体技术实现未找到公开访谈或 GDC 分享。
4. **MR 网格质量与房间适配**：Laser Dance/Track Craft/Jungle Man 都依赖稳定的房间扫描与物体锚定；PICO Spatial SDK 的网格精度、多房间/动态物体（宠物、人走过）处理、扫描失败兜底需实测。
5. **性能**：Neon Coaster 自述 72–90 FPS（Draw Call 114–123），但 C1 眼动锁定 UI、C5 投影 shader、C13 多单位同屏会增加负载；需在 Space Pro 真机用 Perfetto/`soak-test` 验证 30 分钟无崩溃与帧时间分布，赛事硬性要求 30 分钟稳定运行。
6. **商店与赛事规则细节**：WebXR 原型参加 PICO Space Program 的赛道归属、纯 WebXR APK 与 Unity/Spatial 赛道的边界、眼动权限审核、UGC/分享功能的内容审核要求，需以赛事官网最新规则与 PICO 开发者支持答复为准（规则 PDF：[spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)；官网 [spaceprogram-cn.picoxr.com](https://spaceprogram-cn.picoxr.com/)）。
7. **社区一手讨论未充分获取**：本环境中 Reddit JSON/RSS 与 WebFetch 对 reddit.com 均被拦截（403/工具限制），社区信号主要来自媒体评测、榜单、HN Algolia 与 GitHub 检索；后续可用已登录浏览器（ego-browser）或在本机网络下补采 `r/OculusQuest`、`r/VRGaming`、`r/PicoXR` 的过山车晕动与 MR 游戏长帖。
8. **部分来源仅核实题录/摘要或存在访问限制**：5 个 ACM DOI（Eye Ball CHI EA 2024、矿车过山车 EACE 2025、VRST 2025 感官 levels、SIGGRAPH 2025 课程、FDG 2025 绝地拉物）的标题/会议/年份/作者已通过 Crossref 逐一核实且与正文引用一致，但 ACM 全文对本核查环境返回 403，引用其具体结论前应再读全文；Capsule Computers 对自动化抓取返回 403、VR Today 与 wirtschaftsmacher 在本核查网络 TLS 握手失败（Hero Bootcamp 事实已由 Petricore 官网与 GamesPress 新闻稿交叉核实，Stollenmayer 拼写经德语媒体 WebFetch 与 GetAVP 核实）；Epic Roller Coasters 访谈的“1,000 Millionen Spieler”原文疑似翻译/格式错误，本报告未采用该玩家数；PICO 三个全球商店详情页为 JS 渲染，静态抓取仅能确认路由可达，ID 与游戏名的对应以四个中国区同构页面（已逐一核实标题）与搜索结果为旁证。
9. **价格与日期时效**：报告中的价格（Cueva $3/£3、Spatial Ops Campaign $9.99、Track Craft $19.99、Gears & Goo 含于 Apple Arcade）与奖项日期均来自 2026 年 8–12 月报道；上架策略制定前应以 PICO Store / App Store 实时页面为准。
10. **第二轮核查（2026-12-04）处置记录**：VRScout 马德里事件原链接 404，已改指 Wayback 2024-01 存档并核实全文（33 人受伤等细节）；Qualcomm 电子书来源表链接已改指已核实的 Wayback 9 页 PDF；Meta 指南角度档归属、UploadVR 对 Gears & Goo 的奖项名称、arXiv 指南的 SeGAH 年份、开发者姓名拼写四处内容偏差已在正文与来源表改写更正；VRToday 等少数小站在本环境不可直连但来源真实存在，已在来源表标注“待换网络复核”，未据此删除任何结论。
