# PICO Space Pro 头脑风暴组合排名（PORTFOLIO）

> 成文日期：2026-12-04（周五）
> 输入：本目录 12 份领域头脑风暴文档（`./<领域>.md`，每份含 Top 10 详案与候选附表）、跨域合并工作流产出的 45 个方向簇评分、`../../CONTEST_LEDGER.md` 与 `../../CONTESTS_AND_AWARDS.md` 的赛事事实。
> 用途：决定 12-19 赛事前的开工顺序、共用底座投入和放弃清单。本文只做组合决策，点子级流程与工程案在各领域原文。
> 写作口径：事实与评分来自上述文档；不确定的事项标「待实测/待官方确认」，不写成已完成。

---

## 1. 说明：12 个领域、120 个 Top 点子、45 个方向、三维评分

### 1.1 数量关系

- **12 个领域**：`social-comm`（社交沟通）、`clones-money`（成熟品类复刻与变现）、`media`（影音娱乐）、`mr-games`（MR 游戏与派对）、`vr-games-memes`（VR 游戏与中文梗）、`cross-device`（跨设备）、`iot-hack`（IoT 与硬件 hack）、`productivity`（生产力）、`devtools-cli`（开发者工具与 CLI）、`ai-native`（AI 原生）、`power-user`（系统级极客玩法）、`health-learning-a11y`（健康、学习与无障碍）。
- **120 个 Top 点子**：每份领域文档给出 10 个带评分、眼手流程和 1–3 天 MVP 工程案的详案，12 × 10 = 120。各文末附表另有约 170 个候选（每领域 10–16 个），只做储备。
- **合并成 45 个方向（k1–k45）**：把跨领域重复、同一产品壳或同一内核的点子合并为可独立立项的方向簇。例如 k32「巴别字幕与 3D 声源字幕层」合并了 social-comm 的实时字幕、media 的 CaptionDepth 字随人走和 clones-money 的无障碍产品化；k23「霓虹过山车家族」合并了 mr-games 的眼锁竞速、vr-games-memes 的梗巡游和舒适商业版。每个簇含 2–4 个成员产品，表中「建议仓库」给出主仓与成员仓。

### 1.2 三维评分方法

领域文档内部对每个点子用 **wow（奇观/传播）、feasible（3 天可行性）、value（用户/生态价值）各 0–10，总分 30**。本排名是方向簇级的组合评分，改用三个与 12-19 决策直接相关的维度，**各 0–9 分，总分 27**：

| 维度 | 打分内容 |
| :--- | :--- |
| **赛事**（contest 就绪度） | 到 2026-12-19 09:00 能交出合规可评包的确定性：现有仓库/分支/APK/真机证据、原生多窗口、30 分钟无崩溃 soak、Vibe Lab 格式（`vibelab.yaml`、R1001 不透明图标、1024×1024 与 2560×1440 海报、arm64-v8a、16 KB ELF 对齐、JDK17/AGP 8.13 云构建）、剩余工作量、真机与外部硬件依赖。 |
| **影响**（impact） | 第一帧奇观与 15–60 秒成片的传播力、中文互联网梗/情感钩子、真实人群频次与痛点强度、无障碍/文化/教育奖项相、社区星标与付费路径。 |
| **杠杆**（leverage） | 复用已在 PICO 真机验证资产的程度（`pico-space-pro-kit` 的 cast/MCP/QA 桥、HoloVoice 离线 ASR/翻译、GazeDrop 配对与眼锁、Neon Coaster、`examples/stereo-viewer` 深度管线、`examples/tracing-table` 三点标定、`examples/spatial-measure`），以及组件被其他方向共用的次数。杠杆越高，赛期风险越低、赛后乘数越大。 |

**总分 = 赛事 + 影响 + 杠杆。** 第 2 节按总分降序排列；同分按工作流综合顺序（证据成熟度与组合价值）。两套评分口径不同（点子级 30 分制 vs 方向簇 27 分制），不要直接换算。

### 1.3 评分已计入的硬约束（也是所有开工方向的验收线）

- 中国区提交截止 **2026-12-19 09:00（UTC+8）**；官方线下真机调试开放日为 12/4–12/18 的周五/六/日共 7 个半天（京/沪/穗字节办公室，需预约）。本机已有一台 PICO Space Pro 可做日常验收，但**佩戴测试、安装写入和报名提交都需要用户本人**。
- **多窗口是基本要求**；参赛包须过 **30 分钟无崩溃**；开源与可二次开发有额外加分；经 Vibe Lab 提审须带前缀 `【PICO Space Program 参赛作品】`，且 Vibe Lab 只收 Android Spatial/Unity GitHub 仓库。WebXR 薄壳能否走赛道仍待官方书面口径（影响 k23、k29、k17）。
- 产品底线（所有者要求，不单独计分但不达标不立项）：**中文默认、生产质量、真实数据**（不做假数据 demo；无后端时用本地真实协议数据或明确标注的合成语料）、每个方向必须能产出可传播成片。
- **权限闸门**：报名、表单提交、Vibe Lab 发布、公开 Release、社媒发布、真实推流开播均由用户本人执行或逐项授权，Agent 不代提交。用户是 PICO/字节关联体系在职员工，参赛资格与奖金的 COI 书面口径未落地前，所有提交节点冻结（见 `../../CONTEST_LEDGER.md` 第 2 节）；第十一届金陀螺报名 **2026-12-06 截止**，也需用户本人决定。
- 生产方式：大量廉价 haiku 代理做扇出编码与自测，sonnet 只用于关键渲染/协议/评审；Agent 优先用单元测试、模拟器、浏览器 PWA 自测、Gradle 云构建和 Mac 侧链路验证，把稀缺真机时长留给佩戴验收。

---

## 2. 总排名表（45 个方向簇）

「赛事/影响/杠杆」列为三项得分（各 0–9，总分 27）。「来源领域」用第 6 节的文件名 slug。「建议仓库」中不带 `Boulea7/` 前缀的为建议新仓或工作名；括号内是已验证的代码母体。

| rank | 方向 | 总分 | 赛事/影响/杠杆 | 一句话 | 来源领域 | 建议仓库 |
|---:|---|---:|:---:|---|---|---|
| 1 | 巴别字幕与 3D 声源字幕层 | 27 | 9/9/9 | 一人戴机即成同传室，离线双语字幕钉在角色嘴边并随镜飞行；手机扫码得母语大字。 | social-comm、clones-money、media | Boulea7/holovoice-xr；caption-depth-xr |
| 2 | 霓虹过山车家族 | 26 | 8/9/9 | 眼锁无人机捏合开火的眼锁竞速，三条轨道变中文梗巡游；舒适商业版按晕动差评重做。 | mr-games、vr-games-memes、clones-money | Boulea7/neon-coaster-xr |
| 3 | MR 一人直播导播驾驶舱 | 25 | 8/9/8 | 凝视切镜、MR 借景推流 OBS/B 站，Watch 一键开播；设备绿红环巡检，摘镜切真人脸。 | iot-hack、media、power-user、cross-device | Boulea7/eyecut-xr 直播族（kit cast/OBS 桥） |
| 4 | 扫码手机派对与激光穿越 | 24 | 7/9/8 | 手机扫码零安装当指挥台、私有手牌或体感手柄；客厅拉起激光网裸身穿越，热座接力。 | cross-device、mr-games | phonepads-arena；cardtable；laser-party（手机伴侣层） |
| 5 | 开源立体影院与同步放映 | 24 | 8/8/8 | 立体片秒开、单目实时转 3D，NAS 自动发现；PICO 当局域网影院，手机扫码同帧看片弹幕。 | clones-money、media | openstereo；stereolens；spatial-lounge（演进 examples/stereo-viewer） |
| 6 | 借景微缩与破屏摘物剧场 | 24 | 8/8/8 | 任意图端侧深度分层，30 秒长成茶几微缩剧场；凝视摘出画面人或物，拼借景邮票并录梗片。 | mr-games、media | Boulea7/diorama-xr（perspective-postcards 已在 kit feat 分支） |
| 7 | 空间演讲与 HDMI 会议 Lens | 24 | 8/8/8 | 直接打开 PPTX/PDF/GLB，视线激光、批注、模型爆炸与双语字幕；HDMI 源贴墙巨幕并回流飞书。 | social-comm、clones-money | Boulea7/dockportal-xr；slidespace-xr |
| 8 | 单词卡与字灵识字私教 | 24 | 8/8/8 | SM-2 间隔重复、错词本与离线发音，学累砍词巩固；金手纠正田字格笔顺，绘本角色站起朗读评分。 | clones-money、health-learning-a11y | Boulea7/wordspace-xr；charactersprout-xr |
| 9 | GhostHand 隔屏代理手 | 23 | 7/8/8 | ADB/scrcpy 接管安卓大屏与办公 App，Agent 用 3D 手操作，真人可捏合接管。 | iot-hack、productivity、devtools-cli、cross-device | Boulea7/ghosthand-xr；pico-space-pro-kit |
| 10 | Forge 一句话造空间 App | 23 | 6/8/9 | 说需求即生成并侧载空间应用，截图日志自检自修；白板草图长成可跑仓库并同步架构。 | productivity、ai-native | forgeloop-xr；forge-xr；board-alchemy-xr（vibelab-starter + kit 工厂链） |
| 11 | 抽象梗画馆与黄团嘴替 | 23 | 5/9/9 | 凝视找梗修复被黄团恶搞的名画，结算梗卡；黄色萌物离线 ASR/LLM 接梗并陪玩模仿考试。 | vr-games-memes | Boulea7/meme-museum-xr；huangtuan-xr |
| 12 | Spellbook 离线咒语与机关工坊 | 23 | 7/6/10 | 自定义咒语离线操控 PICO，高危凝视审批；把凝视、走位、手势、SSID 与温度事件连成可 git diff 的 YAML。 | power-user | Boulea7/pico-space-pro-kit（Spellbook 壳 + PicoFlow 二期） |
| 13 | 多 Agent 编排与会话接力 | 22 | 7/7/8 | 任务拆成工位泳道，红节点看日志续跑；租约单写者账本回滚，会话胶囊跨设备断点接力。 | productivity、devtools-cli、ai-native | swarm-orchestra；swarm-deck；gazedrop（Persona/Buffin + journal） |
| 14 | 全屋量房与实体空间孪生 | 22 | 7/8/7 | 走一圈生成 1:1 户型与尺寸图，NPU 认电器并绑定 HA/Matter 实体，笔迹对齐 SLAM。 | iot-hack、clones-money | geobind-xr；spacemeasure-xr；floorink-xr（examples/spatial-measure） |
| 15 | 墙面画猜与墙绘大战 | 22 | 8/8/6 | 真实白墙变发光画布，眼手作画、手机抢答；手势喷霓虹颜料对战或协作，锚点保存出卡。 | mr-games | Boulea7/drawspace-xr + mrplay-kit（tracing-table 标定框架） |
| 16 | 影子 AI 答辩委员会 | 22 | 7/8/7 | 五个读过真实论文与飞书文档的 AI 委员专问统计假设，卡壳与眼神回避生成热力图和题库。 | productivity、social-comm | defense-arena；Boulea7/shadow-defense-xr（bupt-thesis-topics 真实材料） |
| 17 | 空间临摹与涂色工坊 | 22 | 9/6/7 | 三点标定把参考图毫米级钉在真实纸面墙面照描；裸手给线稿低模填色，导出 PNG/GLB 与素材包。 | clones-money | Boulea7/tracespace-xr；colorspace-xr（examples/tracing-table） |
| 18 | 授权签名、在场联锁与眼神金库 | 21 | 7/6/8 | Agent 高危动作变 diff 契约卡，凝视捏合加 Watch/Face ID 副签；目光填充密码，摘镜即锁。 | productivity、cross-device | gaze-sign；consent-broker；aegis-ring（GazeDrop 同意流） |
| 19 | 弹幕银河与 MR 应援舞台 | 21 | 8/8/5 | 十年弹幕成可漫步银河并钉星图；直播弹幕化纸飞机穿房，粉丝道具审批锚成应援长廊。 | media、social-comm | Boulea7/danmaku-galaxy-xr；gazestage-xr |
| 20 | 空间音乐合奏与分轨乐队 | 21 | 9/6/6 | 茶几植物唱出乐句、手机各控一株长成五声音阶；一首歌拆四轨光雕塑，抓拖走位混音。 | mr-games、media | Boulea7/echo-garden-xr；stem-room-xr（echo-garden 已在 kit feat 分支） |
| 21 | SpatialFiles 空间文件柜 | 21 | 8/7/6 | 头显原生多窗文件柜，本地、U盘、NAS、WebDAV、DLNA 一柜收纳，NAS 零门槛向导与诊断。 | clones-money | Boulea7/spatialfiles-xr |
| 22 | 眼动 VTuber 分身动捕棚 | 20 | 5/8/7 | PICO 60Hz 视线驱动 Live2D/VRM 眼球，Watch 心率给情绪；眼手头加旧手机经 VMC 零成本开播。 | cross-device、media | EyeAvatar-xr；Boulea7/eye-vmc-xr |
| 23 | 裸手节奏舞池与霓虹斩击 | 20 | 6/8/6 | 裸手劈飞来的节拍方块，八小节进科目三摇手舞段；双光刃按颜色方向斩 synthwave 方块。 | vr-games-memes | Boulea7/meme-beat-xr；neon-slash-xr |
| 24 | 会议哨兵与通知星群 | 20 | 7/7/6 | 被点名才递原句，看说点头即以本人回飞书；微信飞书通知按联系人锚成星群，捏合回复。 | social-comm | meeting-sentinel；notify-nebula（olk + HoloVoice 字幕流） |
| 25 | 眼控 KVM 舰队与专注结界 | 19 | 5/7/7 | 视线跃迁 Mac/Windows/手机窗口，凝视点击拖拽；MR 擦除干扰源并联动静默通知。 | productivity、cross-device、health-learning-a11y | airpointer-agent；windowfleet；gazeos-xr |
| 26 | Agent 空间之眼与硬件诊断 | 19 | 6/5/8 | MCP 返回彩帧、dToF 深度与 3D 场景树；HDMI/UVC、串口 SSH 三路对齐验收接线。 | devtools-cli、ai-native、power-user | pico-space-pro-kit + argus-eye-xr（camera/scene-inspect/spatialml） |
| 27 | 山海经 MR 桌游宇宙 | 19 | 5/8/6 | 茶几微缩岛与洞窟：手影对齐壁画活化神兽，凝视选塔布阵，AI 城主主持山海剧本。 | mr-games | Boulea7/shanhai-defense-xr |
| 28 | 真实白板 MR 共写画布 | 19 | 5/7/7 | 马克笔照常写，头显矫正矢量化钉回原墙；远程红圈精确粘回不漂移，散会变飞书文档。 | productivity、social-comm | board-canvas；Boulea7/peelboard-xr |
| 29 | 记忆坐标与时光锚点 | 19 | 4/8/7 | 老照片、胶片、方言与家人声音钉进老房子真实坐标，走到即听 HRTF 原声；深度重建请亲人回沙发。 | health-learning-a11y、media | Boulea7/memoryweave-xr；time-anchor-xr（Parallax/k29 深度管线） |
| 30 | GazeCode 眼动编程与 PR 评审 | 18 | 5/5/8 | 盯报错行即光标，口述改码、凝视批 Diff；多 Agent 在 3D 代码墙对抗审 PR，视线裁决。 | productivity、ai-native | gaze-review / gazecode / review-court（Persona/Buffin + gh） |
| 31 | SpacePro 真机 QA 验收工厂 | 18 | 2/7/9 | 真 PICO 7×24 自动装包跑眼手剧本，磁带回放、热力门禁、黑匣子与廉价蜂群分诊。 | devtools-cli、ai-native、power-user | Boulea7/pico-space-pro-kit（soak/spatial-lint/verify-all-repos + QA worktrees） |
| 32 | RadioMap 信号显形测绘 | 18 | 4/7/7 | Wi-Fi/BLE/Zigbee/Thread 场化作光雾与 mesh 藤，沿链路定位截断中继与尾随 AirTag。 | iot-hack、power-user | Boulea7/radiomap-xr（NetSight 扫描器） |
| 33 | SoundSight 声源定位雷达 | 18 | 5/7/6 | 离线识别烟感、蜂鸣、玻璃碎与婴儿哭，融合位姿把声源钉成坐标光符并触觉提醒。 | iot-hack、health-learning-a11y、media | Boulea7/earhouse-xr；soundsight-xr（sherpa + spatialml-litert） |
| 34 | 甩屏总线与三主机 AI 台 | 18 | 5/6/7 | Mac 虚拟屏、HDMI、UVC 与电视统一甩动路由；认出三主机自动唤醒切源，NPU 给游戏解法。 | iot-hack、cross-device、power-user | flickdeck-xr；console-atrium-xr；gamesage（cast/UVC + llama.cpp） |
| 35 | 回声杖与明眸助视镜 | 18 | 6/7/5 | dToF 障碍译成 HRTF 空间声与触觉，真杖夹追踪器、家人远程钉路标；暗点重映射增强并朗读药盒。 | health-learning-a11y | Boulea7/echocane-xr；clearsight-xr（spatial-measure 求交 + 空间音频） |
| 36 | 新霓城赛博飞行与黑客 | 18 | 7/5/6 | 反重力摩托限时送货，视线控向压弯；netrunner 凝视锁端口、捏合接线破解四类逻辑门。 | vr-games-memes | neon-courier-xr；night-city-protocol（orbit-courier 示例） |
| 37 | 会议地层与在场纪要桥 | 18 | 5/6/7 | 飞书妙记编译成可行走档案馆，凝视回放、跨会 RAG 连线并写回待办；离线转写声纹路由出纪要。 | social-comm、ai-native | meeting-strata-xr；holovoice-xr；olk（OpenLark） |
| 38 | iPhone 随身伴侣与幻影读屏 | 18 | 7/6/5 | iPhone 扫码 PWA 随视线变手柄、批准键或键盘；倒扣锁屏手机重绘成空间分身，端侧 OCR 读码。 | cross-device | pocket-deck；phantom-iphone-xr（并入 k19 手机伴侣层） |
| 39 | IoT 安全攻防与流量审计 | 17 | 6/6/5 | 摄像头视锥与针孔对账、授权红队攻击链沙盘；真实连接成河流，可改道并出零泄漏报告。 | iot-hack、power-user | lensward-xr；homebreach-xr；packet-rivers（NetSight + kit net 原语） |
| 40 | 雾堡魔法学院三部曲 | 17 | 5/7/5 | 骑扫帚倾身领航画咒飞行毕业；图书馆符文解谜；地下决斗眼锁蓄力、画咒格挡出谱卡。 | vr-games-memes | Boulea7/broom-academy-xr |
| 41 | 童眸剧场与桌前小龙 | 17 | 6/7/4 | 60Hz 眼动量化自闭儿童眼神接触，家长附身 NPC；dToF 量眼书距、眼动估疲劳，催坐直远眺。 | health-learning-a11y | Boulea7/littleeye-xr；deskdragon-xr |
| 42 | 异地同席与飞书圆桌 | 15 | 3/6/6 | HDMI 主机变百寸幕，队友分身坐进真实沙发空位；飞书九宫格变有桌沿方位声的等身圆桌。 | social-comm | sofa-seat-xr；feishu-roundtable（olk + UVC + k18 Avatar） |
| 43 | 银发平衡道与影子教练 | 14 | 4/6/4 | 追踪器量化 Otago/TUG 防跌并推子女，戏曲节拍解帕金森冻结；旧手机相机拼全身动捕逐关节纠错。 | health-learning-a11y | Boulea7/silverbalance-xr；shadowcoach-xr |
| 44 | 腰带 Linux 工作站与无根地牢 | 12 | 3/4/5 | 390g 腰盒跑 Termux/proot ARM Linux、Claude Code 与 MCP；真实系统状态通关地牢。 | productivity、power-user | belt-agent；beltrack；rootless-dungeon |
| 45 | 时光回廊与开放街景漫游 | 12 | 3/6/3 | 多路摄像头与 HA 事件拖轴重演，跨镜连轨迹；开放街景按真实眼高行走并看年代变迁。 | iot-hack、clones-money | Boulea7/braindance-xr；openstreetview-xr |

**读表要点**：前 8 名（24 分以上）全部有已存在的仓库、分支或已真机验证的示例代码，赛期工作是「产品化 + 多窗 + soak + 成片」，不是从零研究。9–12 名杠杆高但各有一个硬不确定性（k1 缺目标安卓设备、k5 生成环稳定性、k24 从零且台账排 2027、k45 缺 Vibe Lab 壳）。31 名 k8 是工具链不是参赛应用，但它是所有包的验收底座。

---

## 3. 推荐下一批开工：Top 6

Top 6 即总排名前六：**k32、k23、k16、k19、k28、k29**。六个方向都能在 12-19 前交出可评包，但分两条线：**赛事交付线**（六个全部按 12-19 包倒排，其中五个是高确定性原生/近原生包）和**长期旗舰线**（k5、k24、k45、k4、k8 不在本批开工，只留薄种子，见 3.3）。

### 3.1 Top 6 总览与第一周交付

| 序 | 方向（id） | 总分 | 本批定位 | 主仓 | 第一周（12/04–12/10）交付 |
|---:|---|---:|---|---|---|
| 1 | 巴别字幕与 3D 声源字幕层（k32） | 27 | 12-19 主攻，Spatial Kotlin 赛道 + 无障碍奖相 | Boulea7/holovoice-xr + caption-depth-xr | 现有 feat 分支合 main 出可装包；真机预置离线模型并完成声纹注册；字幕流接 3D 声源锚定切片；手机母语大字页可用；录 60 秒钩子片 |
| 2 | 霓虹过山车家族（k23） | 26 | 12-19 主攻，游戏/创意 + 病毒视频 | Boulea7/neon-coaster-xr | 分支合 main 出 Release APK 并过 lint/spatial-lint/R1001；眼锁 dwell+捏合开火最短赛道可玩；舒适开关三项真机 A/B；拿到 WebXR 口径或补原生多窗壳 |
| 3 | MR 一人直播导播驾驶舱（k16） | 25 | 12-19 主攻，Spatial Kotlin + Agentic/社媒加分 | Boulea7/eyecut-xr + media-bridge | 新仓骨架 + 四源导播多窗；cast 4K FLV→OBS 本地链路冒烟（不接真实直播）；凝视切镜+捏合确认；录 45 秒导播演示 |
| 4 | 扫码手机派对与激光穿越（k19） | 24 | 12-19 单玩法切片，派对爆款相 | phonepads-arena + laser-party + phone-companion | 手机伴侣 PWA（扫码入房、WS 中继、按键/体感）浏览器与手机自测通过；Laser Grid 单场景判定+热座计分可玩；固定平面锚定，多人标定留二期 |
| 5 | 开源立体影院与同步放映（k28） | 24 | 12-19 主攻，Spatial 工具 + 开源星标 | openstereo-xr（抽 examples/stereo-viewer） | 可装包：本地/USB 列表 + Media3 + SBS 立体 + 字幕 + 两部 CC0 样片；MiDaS 2D→3D 开关真机跑通并测帧率与晕动；片库窗+播放窗双窗 |
| 6 | 借景微缩与破屏摘物剧场（k29） | 24 | 12-19 主攻，创意创作者 + UGC 传播 | Boulea7/diorama-xr（抽 perspective-postcards） | 三景纸雕抽独立仓出包过 30 分钟 soak；任意图三层深度分层锚茶几切片 + 明信片导出；凝视摘物 15 秒原型；WebView 口径与 k23 合并问询 |

### 3.2 逐个方向：为什么、谁做、第一周、设备时点、项目关系

#### 1）k32 巴别字幕与 3D 声源字幕层（27 分，9/9/9）

**为什么先做**：holovoice-xr 是现有资产中功能最完整的原生旗舰，今天仍在提交（本机 HEAD `4b3400c Finish the last headset utterance before saving captions`，分支 `feat/headset-caption-controls`）。端侧离线 sherpa ASR、HY-MT 双语翻译、CAM++ 声纹和 Transcript 独立副窗都已在 PICO 上验证可跑。剩余事项——签名 Release、模型预置脚本、6 场景佩戴验收、soak、成片——正是台账 12 天计划的主线，落地确定性全表最高。一人戴机即成离线同传室，对听障和跨语言交流是每天可用的价值，无障碍演示自带情感传播和奖项相。

**谁做**：主泳道 A 拆三个 haiku 代理——A1 做 CaptionDepth 空间字幕层（订阅 `:9488` 的 `/ws/captions`，字幕卡按声源锚点定位、切镜沿 3D 路径飞行，One-Euro 滤波，Gaze-Pin/环形座位图兜底）；A2 做模型预置脚本（`push-offline-models.sh` 固化）、Release 签名配置与 Vibe Lab 素材；A3 做手机伴侣母语大字页（扩展现成 `/companion` QR 页，加大字号与语言切换）。一个 sonnet 审音频线程、锚定几何和渲染性能。QA 泳道用 `spacepro xr soak-test` 跑 30 分钟。

**第一周交付**：① `feat/headset-caption-controls` 合 main，`./gradlew test lint assembleRelease` 全绿，出可装 Release；② 真机把 SenseVoiceSmall/CAM++/HY-MT 模型推到 UFS 并完成不少于 2.5 秒佩戴者「ME」声纹注册；③ 「字幕钉在角色嘴边」切片：固定视频源 + 3D 字幕卡 + 深度锚定 + 飞行过渡；④ 手机扫码大字页在手机浏览器可用；⑤ 12/6 前产出 60 秒主钩子片（先给旁观者看双语字幕钉脸，再揭晓离线同传）。

**需要用户/设备的时点**：12/5–12/6 周末窗口请用户佩戴做 6 场景验收（安静对话、多人交谈、电视声、走动、摘戴恢复、30 分钟 soak 启动）；模型推送和 APK 安装可由 Agent 经已连接的 adb 执行，但签名 keystore 与密码由用户提供或确认用本机既有签名（凭据不入库）；COI 结论与 Vibe Lab 提交由用户本人完成。

**与在建项目的关系**：直接扩展已发布真机版 HoloVoice v0.2.0，不是新仓起步。字幕层是 k16 导播、k31 课件演讲、k34 会议地层、k43 记忆锚点的共用组件；与 k34 共用转写/声纹引擎。

#### 2）k23 霓虹过山车家族（26 分，8/9/9）

**为什么先做**：neon-coaster-xr 是唯一有公开仓、活跃提交、APK、`vibelab.yaml` 和真实长片的高卖相游戏（本机 HEAD `a82d811`，分支 `feat/station-boarding`，最近提交在修「XR 被遮挡时暂停乘车并静音」）。眼锁竞速、中文梗巡游、舒适商业版都是现成增量。过山车是 VR 最强的本能 wow 和反应视频素材，三条轨道变中文梗巡游提供本土病毒钩子，舒适化正面解决晕动差评这一商业化生死线。

**谁做**：游戏泳道 B——B1 合分支、改名分支合并（当前「rename the city and rider title」提交未合 main）、出 Release 并过 R1001/16KB/spatial-lint；B2 做 Neon Gaze Rally 眼锁竞速（复用 GazeDrop 眼锁/dwell，无人机目标 + 捏合开火，一条最短赛道）；B3 做 Coaster Comfort 舒适版（稳定地平线、速度线/FOV 收敛、起步缓速、遮挡自动暂停已有）；B4 做第一条中文梗轨道内容，只用原创和 CC0 素材，走 Meme Museum 的 `ASSET_CREDITS.md` 许可流程。sonnet 调 90fps 帧时间与眼锁判定阈值。

**第一周交付**：① 可装 Release APK + vibelab.yaml 无占位符；② 眼锁竞速单赛道可玩（眼动与手柄射线双输入）；③ 舒适开关三项在真机做 A/B 晕动记录；④ 梗轨道替换占位素材并附许可清单；⑤ 60 秒反应视频初剪；⑥ 第一周内由用户向 PICO 开发者关系确认 WebXR/WebSpatial 薄壳的赛道资格（或决定补原生 Spatial 多窗壳：站台/排行榜独立副窗）。

**需要用户/设备的时点**：12/5–12/6 或 12/11–12/13 请用户佩戴做三轮以上晕动量表（有条件找 5 名新手）和 90fps 实测（Perfetto 帧时间）；眼动精度与捏合判定要佩戴调参；APK 安装需用户确认。

**与在建项目的关系**：扩族已发布 v0.1.0 的 neon-coaster-xr（verify-all-repos 八仓之一）。眼锁复用 GazeDrop；梗素材与信用流程复用本地在建的 meme-museum-xr（`web/`、`tools/`、`ASSET_CREDITS.md`）；载具舒适代码外溢 k26 扫帚飞行、k27 赛博快递。梗图坚持原创/公版/CC0，IP 风险低。

#### 3）k16 MR 一人直播导播驾驶舱（25 分，8/9/8）

**为什么先做**：EyeCut 导播墙是标准 Spatial Compose 多监视器加 WS 切台；Mac 侧 cast FLV 到 OBS 的链路有字段报告且本机 OBS 33.0.3 已装，可用本地 RTMP 验证而不必开直播。多窗就是产品本体，QA 可脚本化，12 天足够打磨。凝视切镜、MR 借景推流、设备绿红环巡检直接服务庞大的一人主播群体，工具会在直播中自我传播，创作者付费意愿强，wow、病毒、收入三者最齐。

**谁做**：导播泳道 C——C1 用 `/Users/ln/Developer/Personal/vibelab-starter`（JDK17/AGP 8.13、`vibelab.yaml`）建 `Boulea7/eyecut-xr` 仓和 Spatial Compose 多窗导播墙（源窗 ≥4：头显 VST 相机、cast 4K FLV、MS2130 UVC、弹幕/评论）；C2 做最小 `media-bridge`（Go 单二进制，源注册表 + OBS WebSocket 客户端 + WS 事件信封，端口建议 `:9620`）；C3 接 `spacepro cast flv-start/flv-check/obs-doctor` 与 `cast camera`；C4 把 GazeDrop 的凝视 dwell 抽成切镜交互，切台走捏合确认。sonnet 处理 OBS 33.0.3 `SetVideoSettings` 崩溃 guard 和 Local Network 体检。

**第一周交付**：① 新仓云构建出 APK，导播墙四窗布局在模拟器/真机可见；② Mac 侧 `cast flv-start`（`wlan0:3342` 4K FLV）→ OBS 媒体源 → 本地 RTMP/录制全链路冒烟通过（用 OBS 录制或本地 rtmp 服务，**不接 B 站真实账号**）；③ 凝视 dwell 切镜 + 捏合确认在头显可用（手柄射线降级）；④ 设备绿红环巡检面板读 `spacepro doctor`/bridge 状态；⑤ 45 秒演示片（导播墙、眼神切台、OBS 画面同框）。

**需要用户/设备的时点**：12/6 或 12/11 真机窗口验多窗布局、凝视切镜精度和 VST 借景合成；Mac/OBS 链路 Agent 可自测；真实 B 站推流与弹幕桥放第二周，且必须用用户自己的测试直播间、由用户授权开播；「Watch 一键开播」依赖苹果端配套，本周只做接口占位和模拟，不承诺。

**与在建项目的关系**：几乎是 pico-space-pro-kit 的 cast/OBS/FLV/录屏与 CoreAudio 护麦能力的空间导播壳，不重复造桥。叠加 k32 HoloVoice 字幕、GazeDrop 凝视、kit 设备巡检。导演台组件复用于 k17 弹幕舞台、k18 EyeVMC、k31 HDMI Lens；`media-bridge` 是第 4 节平台件。

#### 4）k19 扫码手机派对与激光穿越（24 分，7/9/8）

**为什么先做**：手机扫码 PWA 用浏览器即可由 Agent 自测，Go 中继复用 kit 无线桥；Laser Grid 裸手穿网机制简单、内容程序化，是派对王牌里机制风险最低的。手机零安装当指挥台/私有手牌/体感手柄把参与门槛降到零，客厅激光网和热座接力天然产出聚会短视频，复玩和传播闭环最强，具 Vibe Lab 派对爆款相。扣分在多人 MR 坐标标定契约和多手机联调需要若干真机多机窗口。

**范围砍法（关键）**：12-19 包只做 **Laser Grid Party 单玩法 + PhonePads 指挥台**（一个头显 + 1–2 部手机）；Spatial Card Night 牌桌和多人共享战场列赛后。坐标用「头显前方固定 2 米平面」的最简锚定，不做多人 WorldAnchor 对齐。若 12/13 前裸手判定不稳，提交包降级为手柄 + 手机按键版，玩法仍成立。

**谁做**：派对泳道 D——D1 做共享 `phone-companion` PWA（扫码/房间码入房、WS 中继、按键与陀螺仪消息、零安装）；D2 做 Go 房间中继（复用 kit wireless/tailcat 桥与 GazeDrop 的 mDNS/配对/peer 同步代码）；D3 做 Laser Grid（程序化激光束网格、裸手/手柄穿越与触碰判定、三档难度、热座接力、计分卡独立副窗）；D4 做词库/关卡数据与派对 UI。sonnet 定手机—头显坐标与消息契约。

**第一周交付**：① PWA 在 Mac 浏览器和用户手机 Safari 打开、扫码入房、按键/体感消息到达头显（或模拟器）；② Laser Grid 单场景可玩：激光网、判定、失败/通过、热座接力与计分；③ 头显端固定平面锚定与多窗（游戏窗 + 计分/房间窗）；④ 30 秒聚会短视频脚本与录制方案。

**需要用户/设备的时点**：12/11–12/13 或 12/18 周末需要用户 + 至少 1 部手机做联调；多手机/多人实测最好安排朋友在场（2–3 部手机）；裸手追踪精度和激光判定要佩戴调参。这是 Top 6 中设备/多人依赖最重的，排期上给它两个周末窗口。

**与在建项目的关系**：手机伴侣层是 k20 画猜抢答、k22 手机控株、k28 扫码同厅、k37 Pocket Deck 的共同底座（k37 明确并入本层，不另起仓）；配对与同步扩展 GazeDrop；MR 平面/穿透 API 风险低。

#### 5）k28 开源立体影院与同步放映（24 分，8/8/8）

**为什么先做**：`examples/stereo-viewer` 的 MiDaS 端侧估深切片已在真机验证（v2.1 small 256×256、权重 SHA-256 固定校验、MIT/Apache、DIBR 重投影、`StereoImage` SBS 双眼输出），最难内核已去风险。v0.1 只需 Media3 播放加 SBS/单目模式、字幕、SAF/USB 和内置 CC0 样片；片库墙与播放窗天然多窗。打中国庞大 NAS 影迷的日常刚需，单目实时转 3D 是硬核 wow，开源星标与 Pro/Runtime 变现路径成立。内容走用户自有 NAS、不分发，法律风险低。

**谁做**：影院泳道 E——E1 建 `openstereo-xr`（vibelab-starter），做 Media3 播放、本地/USB（SAF）文件列表、字幕轨、SBS/单目切换；E2 把 stereo-viewer 的深度+DIBR 抽成 `dibr-core` 库并接播放管线（先文件后流），加景深强度调节；E3 从 3.3G CC0 资产库选 2 部样片预置；E4 做片库墙窗 + 播放窗布局。Spatial Lounge 手机同厅本周只做同步播放最小切片或明确列 v0.2（复用 D 泳道 phone-companion）。

**第一周交付**：① 可装包离线播放预置 CC0 样片和用户 U 盘视频；② SBS 立体模式与单目 2D→3D 开关在真机跑通，记录 MiDaS FPS/NPU/内存与热降频（对照 `docs/SM8850P_OFFLINE_BENCHMARKS.md`）；③ 字幕与播放控制可用；④ 双窗（片库 + 播放）满足多窗；⑤ 60 秒「普通片 → 实时 3D」对比片。NAS/SMB 自动发现列第二周（用 Mac 文件共享或 mock 测 smbj 逻辑）。

**需要用户/设备的时点**：12/6–12/8 真机验编码兼容（HEVC/码率）、深度推理帧率和景深舒适度（5 档景深做 0–10 晕动记录）；需要用户提供一个 U 盘或本地视频做兼容测试；安装确认由用户执行。

**与在建项目的关系**：直接长在 kit 的 Parallax/stereo-viewer 深度示例和 cast/FLV 媒体链上；`dibr-core` 与 k29 共用，深度分层/影院原语外溢 k31、k43；手机扫码同厅复用 GazeDrop 配对与 k19 伴侣层。

#### 6）k29 借景微缩与破屏摘物剧场（24 分，8/8/8）

**为什么先做**：kit 仓 `feat/white-spatial-starters` 分支上的 `examples/perspective-postcards` 已是完整离线应用：三景纸雕、视差构图、1600×1000 明信片导出、Service Worker 缓存、零权限，并带 Android 包——几乎就是 Living Stamps 成品。补原生空间多窗和茶几 DIBR 锚定即可参赛。任意图端侧深度分层、30 秒长成茶几微缩剧场，生成时刻极具 wow，成品天然可分享，UGC 模板可滚社区。

**谁做**：微缩泳道 F——F1 把 perspective-postcards 从 examples 抽成独立仓 `Boulea7/diorama-xr`，补 `vibelab.yaml`、R1001 图标、海报、Release 签名与 README 构建指南；F2 做原生 Spatial 多窗（选图/模板窗、茶几微缩窗、导出卡窗）和茶几锚定（复用 tracing-table 三点标定框架）；F3 接 `dibr-core` 做任意图三层深度分层；F4 做明信片导出与 9:16 梗片录制（用 kit capture）；F5 用 1 天做 ScreenWalker 凝视摘物原型（GazeDrop 眼锁选主体 + 深度 alpha 分层摘到茶几）。

**第一周交付**：① 独立仓 APK 可装，现有三景纸雕流程过 30 分钟 soak（SW 缓存保证离线）；② 5 张 CC0/自有图跑通「导入 → 深度分层 → 茶几微缩锚定 → 缩放绕行」；③ 1600×1000 明信片导出和一段 9:16 视差短片可生成；④ 凝视摘物 15 秒原型片；⑤ 素材与模型许可清单随仓。

**需要用户/设备的时点**：12/5–12/6 真机验茶几锚定稳定性和深度分层质量（三点标定需要真实桌面/茶几环境）；请用户提供 2–3 张自有照片或确认用 CC0 图；导出图/视频回手机和分享由用户操作；WebView/离线应用形态的参赛口径与 k23 合并成一个问题第一周问官方。

**与在建项目的关系**：深度分层复用 Parallax/stereo-viewer 管线（与 k28 共 `dibr-core`）；凝视摘物复用 GazeDrop 眼锁；导出用 kit capture。图像→茶几微缩管线直接供给 k43 记忆重建和 k10 空间孪生；与 k39 临摹共用标定框架。

### 3.3 两条线分开：12-19 赛事交付 vs 长期旗舰

**A. 12-19 赛事交付线（本批 Top 6，全部按提交包倒排）**

| 提交包 | 建议赛道 | 12-19 包的明确范围（砍后） | 主要风险闸 |
|---|---|---|---|
| k32 HoloVoice + CaptionDepth | PICO Spatial Kotlin（¥60,000）+ 最佳创意创作者 | HoloVoice 现有完整功能 + 3D 声源字幕 + 手机大字；6 场景用预置模型与样例音视频 | 签名 Release、6 场景佩戴验收、soak |
| k16 EyeCut 导播台 | PICO Spatial Kotlin + Agentic/社媒叙事 | 四源导播墙 + 凝视切镜 + OBS 本地链路 + 巡检；B 站推流为增量 | 多窗打磨、OBS 链路、真实推流凭据（用户） |
| k29 Diorama 借景邮票 | 最佳创意创作者 / PICO Spatial | 三景纸雕产品化 + 任意图分层锚茶几 + 明信片/梗片导出 | WebView 口径、茶几锚定、深度质量 |
| k28 OpenStereo 影院 | PICO Spatial Kotlin + 开源加分 | 本地/USB 播放 + SBS + 2D→3D + CC0 样片 + 双窗 | 真机帧率/舒适度、编码兼容 |
| k23 Neon Coaster 家族 | Unity/OpenXR 或 Spatial（按口径）+ 创意 | 现有过山车 + 眼锁竞速单赛道 + 舒适开关 + 一条原创梗轨道 | WebXR 资格、原生多窗、90fps 实测 |
| k19 Laser Grid + PhonePads | 最佳创意创作者（派对） | Laser Grid 单玩法 + 手机指挥台 + 固定平面锚定 | 多机联调、裸手判定；不稳则降级手柄版 |

真机排期建议：7 个开放日半天中，12/4–12/6 优先给 k32、k23、k29（已有真机基础但渲染/锚定改动风险高）；12/11–12/13 给 k16、k28、k19 的联调与 soak；12/18 留作六个包的最终回归和录片。周中 Agent 全部走单测、模拟器、PWA 自测、云构建和 Mac 链路。每个包至少占两个佩戴时段；设备时间冲突时按上表顺序保 k32 > k16/k29 > k28/k23 > k19。

**B. 长期旗舰线（赛后排期，赛期只留薄种子，不抢真机）**

- **k5 Forge 一句话造空间 App（23 分，杠杆 9）**：它是其余 44 簇的应用工厂乘数，底座就是 vibelab-starter + kit 的 scaffold/install/sideload/capture/verify-apk/soak-test。赛期只做一件事：把「haiku 造簇流程」写成可复现的 README 和模板流水线（不做产品 UI、不做截图自修闭环），赛后产品化为 ForgeLoop。最大不确定性是生成环稳定性和截图自检争抢真机。
- **k24 抽象梗画馆与黄团嘴替（23 分，影响 9/杠杆 9）**：GDD 与原创黄团 IP 策略完整、meme-museum-xr 有 web 骨架和 ASSET_CREDITS，但本机无 git 仓、无 Android 工程，名画改造美术管线和谜题要从零生产，台账已排到 2027 届。赛期只让 k23/k29 复用其素材信用流程和梗内容库，不立参赛包。
- **k45 Spellbook 咒语与机关工坊（23 分，杠杆 10）**：家目录就是 pico-space-pro-kit 本体，YAML 咒语封装成熟 CLI/MCP 是最低风险路径；但执行引擎在 Mac/桥侧，评委模拟器无 kit 生态，必须内置 Sim 结果模式，且缺一个符合 Vibe Lab 格式的 Spatial 控制台壳。赛期由一个 haiku 代理做 YAML schema + Sim 模式 + 壳原型（不占真机），赛后提交。
- **k4 多 Agent 编排台（22 分）**：本机 workflow NDJSON/journal 是真实数据源，v0.1 做只读 DAG 泳道监控 + dry-run 续跑，租约账本和跨设备胶囊是后端重活，赛后做。
- **k8 SpacePro QA 工厂（18 分）**：不是参赛应用（CLI/CI 不符合 Vibe Lab App 形态），但它是六个参赛包 30 分钟稳定和提审格式的共用验收工厂，赛期持续使用并把新包纳入 `verify-all-repos`，本身作为开源工具链长期维护。

---

## 4. 平台型共用组件：先做哪些

原则：**平台件只在第二个方向要用时才抽包，每个库必须有第一个真实使用方；先在应用里写，第二次复用再抽，不做无主底座。** 下列组件按「本周必须 / 本周抽薄包 / 第二周按需」排序。

| 组件（建议包/服务） | 共用方向 | 已有基础（真机验证过的资产） | 赛期做法与顺序 |
|---|---|---|---|
| **统一工程与验收流水线**：`vibelab-starter` 模板 + `spacepro` QA（soak-test、spatial-lint 30 条、verify-apk、perfetto、openxr-probe、zero-leak-audit、verify-all-repos） | 全部 45 簇，Top 6 全部 | `/Users/ln/Developer/Personal/vibelab-starter`（`vibelab.yaml`，JDK17/AGP 8.13）；kit 的 `tools/spatial-lint`、`scripts/zero-leak-audit.sh`、七个 pico-kit-claude QA worktree 积累 | **第 0 位，今天就做**：六个新仓/续作仓全部套模板，CI 跑 `test lint assembleRelease` + spatial-lint + 16KB/R1001 检查；每个包提交前过 `soak-test --duration 1800`。不占真机的部分 Agent 立即完成。 |
| **手机伴侣中继层 `phone-companion`**（Go 网关 + 扫码 PWA） | k19（首用）、k28、k22、k20、k37、k16 的 Watch 替代 | kit 无线桥/tailcat 回环/ADB input/app-function；GazeDrop mDNS `_gazedrop._tcp`、X25519 配对、peer 同步与 `/companion` QR（HoloVoice 已有手机麦页） | **本周随 k19 落地最小房间协议**（扫码入房、WS 信封、按键/陀螺仪消息）；PWA 用浏览器和手机自测，不占头显。k37 并入本层，不另建。 |
| **凝视交互库 `gaze-kit`**（Kotlin Spatial 库） | k16 切镜、k23 眼锁、k29 摘物、k20/k21/k27 玩法、k3 审批、k6 评审 | GazeDrop 已合入的 1.0s 对视锁定、dwell、`+40dp Z` 同意门禁；InteractionKit 眼动+裸手捏合+手柄射线统一点击；OpenXR `XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking` | **本周先写 Day0 眼动探针**（权限 `com.picovr.permission.EYE_TRACKING`、暴露路径、频率、精度），再抽 gaze target/dwell 进度环/捏合确认/射线降级组件。探针不通则全部降级头部指向+手柄射线，产品卖点不塌。 |
| **深度分层内核 `dibr-core`**（Kotlin/原生库 + 模型预置） | k28（首用）、k29（共用）、k43、k10 | `examples/stereo-viewer`：MiDaS v2.1 small 256、33,507,904 字节权重 SHA-256 校验、浮点逆深度、DIBR 补边、`StereoImage` SBS；`examples/perspective-postcards` 三层纸雕 | **本周中抽取**，因为 k28、k29 两条泳道都等它；随库带模型许可（MIT/Apache）与预置脚本；在 SM8850P 上测 Int8 FPS/热。 |
| **媒体桥 `media-bridge`**（Go `:9620`）+ `spatial-media-kit`（Spatial 渲染组件） | k16（首用）、k32 字幕流、k17 弹幕、k28 同厅、k22 音频 | kit `cast flv-start`（4K FLV `:3342`/回环 `:13342`）、`obs-doctor`（OBS 33.0.3 guard）、`capture-video`；media.md 第 4 节已有完整设计；HoloVoice `/ws/captions` | **本周只做 k16 最小子集**：源注册表、OBS WS 安全请求、PTS 时钟、切台事件信封；弹幕 WS、切片队列、手机导播 PWA 列第二周。`spatial-media-kit` 的深度车道 3D 文字/评论卡随 k17/k32 需要再抽。 |
| **MR 标定与派对库 `mrplay-kit`** | k20（首用）、k19、k39、k10、k35 | `examples/tracing-table`（12 个 Kotlin 文件、三点标定、100mm 打印格、准星纸角对齐，多轮真机修复与截图证据）；`examples/spatial-measure` 射线-网格测距 | **第二周随 k19/k20 开工抽取**标定框架（三点非共线、表面跟踪、贴墙轨迹、锚点保存）和回合/计分/抢答协议；不要提前做完整平台。 |
| **授权契约层 `consent-kit`**（diff 契约卡 + 凝视审批 + 审计） | k3、k1、k4、k45、k33，以及所有 MCP 写操作 | kit MCP 64 工具/36 只读分级、`--readonly`/`--allow-write`/`--confirm` dry-run；GazeDrop 同意流；Persona 审批会话 | 赛期**作为交互模式嵌入** k16/k45/k1 的写操作（高危动作卡片 + 捏合确认 + 本地审计）；k3 独立 Spatial 应用赛后排。Watch/Face ID 副签与密码填充不做。 |
| **Agent 桥与会话层**（spacepro MCP + Persona/Buffin + Context Capsule） | k4、k5、k6、k36 及全部 haiku 泳道 | 薄 MCP（CLI schema 自动导出）、Persona/Buffin 会话客户端、GazeDrop `.agctx.json` 胶囊、workflow `journal.jsonl` 续跑与租约模式 | **不新建总线**。本周把 Top 6 的设备操作（装包、soak、截图、切台、模型推送）注册/核对为 MCP 工具并走确认闸；k4 编排台赛后产品化。 |

**建议投入顺序**：① 今天接好模板+QA 流水线（零设备、全簇受益）；② 本周并行起 `phone-companion`（k19 泳道）和 `gaze-kit` 探针（决定所有眼动卖点口径）；③ 本周中抽 `dibr-core`（k28/k29 共同阻塞）；④ 本周做 `media-bridge` 最小集（k16 阻塞）；⑤ 第二周抽 `mrplay-kit`（k20/k19 标定）；⑥ 授权契约随写操作落地。平台代码总量控制在每个库「一个使用方 + 薄接口」，赛期不投入独立平台产品。

---

## 5. 暂缓 / 不做的方向与理由

下列方向本届（12-19）不立参赛包，或只保留最窄切片。理由分三类：法律/IP、隐私/安全责任、设备 API/硬件/工期。排名靠后不等于永远不做，多数进入赛后路线图或 2027 届。

### 5.1 法律与 IP 风险（改名、换素材或不做）

| 方向（id） | 处置 | 理由 |
|---|---|---|
| k14 时光回廊 Braindance / OpenStreetView（45 名，12 分） | 本届不做 | 「Braindance」是 CD Projekt《赛博朋克 2077》的注册商标与设定，公开发布冲奖的 IP 风险全表最直接；开放街景年代数据依赖 Mapillary/OSM 授权或自采隐私 footage；多路摄像头 + HA 事件 + 私人影像素材是数据硬件密集工程，12 天只能做 CC0 概念切片。 |
| k26 雾堡魔法学院三部曲（40 名，17 分） | 三部曲砍除；最多做彻底原创命名的「画咒解谜」单切片 | 扫帚学院、雾堡图书馆、咒符决斗是哈利·波特魔法学院的换皮，商标与版权风险；飞行晕动、符文识别、眼锁决斗三个硬点加大量美术，两周做不完。 |
| k27 夜城协议 / Night City（36 名，18 分） | 改名去 IP 后只保留凝视锁端口+接线逻辑门谜题 | 「Night City / netrunner」明显呼应赛博朋克 2077 注册商标与设定；命名和美术必须去 IP 化。Neon Courier 载具切片可并入 k23 家族复用驾驶代码。 |
| k17 弹幕银河（19 名，21 分） | 可做，但收窄数据边界 | 十年弹幕核心数据靠爬取 B 站，涉及平台条款、用户内容与隐私。只拉公开历史 XML 与公开实时弹幕、本地短期缓存，不搭建受版权内容再分发库、不碰登录态；粉丝道具审批系统不做；协议冒烟失败则改为用户导入弹幕文件。 |
| k34 会议地层 / k30 飞书圆桌 / k33 飞书代写（37/42/24 名） | 赛期不做真实飞书数据闭环；k33 只做 PICO 自身通知的只读星群 | 飞书品牌、OAuth/应用权限、妙记与通知私有数据均未落实，叠加用户 COI 闸门；公开包必须换脱敏合成语料或独立 OAuth 本地桥。「看说点头即以本人回飞书」是高风险代写动作，必须接 k3 授权闸且默认人工确认；微信接入脆弱且有合规风险。 |
| k18 EyeVMC 眼动分身（22 名，20 分） | 只做标准 VMC/OSC 输出，不内置授权不明皮套 | Live2D/VRM 模型与素材有各自授权条款；核心卖点依赖外部 VTube Studio，评委环境看不到；眼动 API 未知（见 5.3）。 |
| k25 节奏舞池 / k22 分轨乐队（23/20 名） | 只用 CC0/自制音频 | 科目三等梗曲和商业 synthwave 曲目无授权；本机 3.8G CC0 音频库与自制五声音阶可支撑内容；节拍谱不内置版权曲。 |
| k39 临摹涂色（17 名，22 分） | 素材限定公版/CC0/用户自有 | 参考图与线稿版权是主要约束；素材包必须带许可清单。 |
| k43 记忆坐标（29 名，19 分） | 只做单组样片照片的锚点画廊，不做亲人声音克隆/深度重建公开包 | 亲人声音与影像涉及授权和深度伪造敏感；家庭影像属隐私不能进公开参赛包；招牌 NeRF 级重建是研究功能。 |
| 全部报名/提交/发布动作 | 用户本人 + COI 书面口径 | 用户为 PICO/字节在职员工：中国区参赛资格与奖金需雇主合规/官方书面答复；全球 Devpost 规则明确排除 ByteDance 关联实体员工的现金奖；金陀螺 12-06 截止需用户决定申报主体。结论落地前 Agent 只把材料做到「可提交」。 |

### 5.2 隐私与安全责任

| 方向（id） | 处置 | 理由 |
|---|---|---|
| k42 童眸剧场 / 桌前小龙（41 名，17 分） | 本届暂缓；最多做无诊断表述的找星游戏原型且不采集数据 | 60Hz 眼动量化自闭儿童眼神接触带医疗评估色彩；眼动属生物识别数据，低龄儿童受 PIPL 与未成年人合规约束；Agent 无法做儿童真机验证，临床有效性无法在赛期证明。 |
| k44 银发平衡道 / 影子教练（43 名，14 分） | 暂缓 | Otago/TUG 防跌、帕金森冻结涉及健康/防跌声明与医疗器械、广告合规；老人不会戴 PICO，真正产品落在手机教练；Motion Tracker 刚到货未配对，旧手机全身动捕是独立 CV 管线；戏曲录音有版权。 |
| k41 回声杖 / 明眸助视镜（35 名，18 分） | 只做合成平面模拟器上的障碍→HRTF 切片，不进主参赛包 | 视障导航是安全关键场景，误障有责任；dToF 障碍 API 对三方可用性未知；真杖夹追踪器是额外硬件；视障人群极少持有 PICO，市场极小且无收入。无障碍奖项可由 k32 字幕承担。 |
| k12 SoundSight 声源雷达（33 名，18 分） | 砍到声事件分类雷达 + 人工确认方位 | 烟感/玻璃碎/婴儿哭模型需数据训练，识别错误带安全责任；多通道原始麦克风 DOA 权限与阵列条件不具备；头显无法常驻监听。 |
| k13 IoT 安全攻防（39 名，17 分） | 只保留 Packet Rivers 只读流量可视化 + 零泄漏报告 | HomeBreach 授权红队攻击链和「可改道流量」接近 MITM/攻击工具，触及 Vibe Lab 审核与法律红线及 VPN/抓包权限；LensWard 视锥对账依赖 ONVIF/HA 摄像头标定。收缩为只读审计才值得做。 |
| k11 RadioMap 信号测绘（32 名，18 分） | 只做 Wi-Fi/BLE 显形 | AirTag 尾随定位涉隐私；Android Wi-Fi 扫描与定位/BLE 权限持续收紧；Zigbee/Thread 场需要 dongle 或 HA 硬件和步行测绘。 |
| k3 眼神金库 / KeyFill（18 名，21 分） | 赛期只做 diff 契约审批卡 | 凭据存储、目光填充密码、Watch/Face ID 副签涉及跨端生物识别权限与安全边界，不能在赛期验证；GazeSign 审批流随 k16/k45 使用。 |
| k1 GhostHand（9 名，23 分） | 可做但演示限定专用测试设备与账号 | Agent 操作真实办公账号有风险；当前在线的局域网设备实为同一台 PICO，目标安卓大屏/办公 App 与登录态需另备；靠真人捏合接管、写确认和不存凭据兜底。 |

### 5.3 设备 API、硬件与工期不可得

| 方向/依赖 | 处置 | 理由 |
|---|---|---|
| 三方眼动 API（k18、k2、k42，及 `gaze-kit` 全部眼动卖点） | 第一周 Day0 探针；不通即降级 | PICO 三方眼动权限与 60Hz 注视精度在目标固件上是文档自列的未知项；降级为头部指向 + 手柄射线后，k16/k23/k29 的核心交互仍成立。 |
| dToF/深度/场景树/原始帧（k41、k10、k9、k42） | Day0 spike；k10 砍到量房工具参赛 | 深度、原始相机帧、3D 场景树对三方应用或 MCP 的权限未知。k10 参赛只交 SpaceMeasure 两点尺/房间多边形/DXF 导出（`examples/spatial-measure` 射线-网格内核已验证，纯本地真实数据）；GeoBind 的 NPU 认电器 + HA/Matter 绑定和全屋孪生列赛后。 |
| k31 DockPortal HDMI 会议 Lens（7 名簇内一半） | 砍到 SlideSpace 课件台单应用 | UVC/MS2130 采集链路已验，但 HDMI 巨幕 + HoloVoice 字幕流需 MS2130 硬件现场验证；PPTX/PDF/GLB 打开、激光批注、导出是纯本地标准 Android 能力，课件台多窗即可在窗口内交付。 |
| k15 三主机回廊（34 名，18 分） | 本届不做 | 三主机识别唤醒、HDMI/UVC 采集、CEC 切源依赖 MS2130 等硬件和三台真机的实验室窗口；甩屏路由与 k1/k31/k16 能力重叠。 |
| k16 Watch 一键开播 | 列二期/模拟 | 需要 Apple Watch/iPhone 配套与跨端能力；赛期用手机 PWA 和头显面板替代。 |
| k7 腰带 Linux 工作站（44 名，12 分） | 硬件簇不做；Rootless Dungeon 可作小切片 | 390g 腰盒需采购组装，12 天无法交付；Termux/proot ARM Linux 与 Claude Code 环境均为新建；仅读取 PICO 自身系统状态的地牢小游戏可救成 demo，但撑不起整个簇，且不是标准 Spatial 参赛仓形态。 |
| k30 异地同席（42 名，15 分） | 本届不做 | 依赖实时多人网络、分身方位声、飞书九宫格数据和多台头显多用户验收；叠加飞书 OAuth 与 COI；12 天少设备时间下做不到稳定 polished；冷启动要求对方也有 PICO。 |
| k24 梗画馆/黄团（11 名，23 分） | 排 2027 届 | 本地无 git 仓、无 Android 工程；名画改造美术管线、谜题、黄团接梗内容从零生产；台账已明确排到 2027 届，12 天出 polished 多窗包风险高。 |
| k8 QA 工厂（31 名，18 分） | 作为底座持续用，不作为参赛作品 | `spacepro qa/soak/spatial-lint` 是 CLI/CI 工具链，台账明确不能作为应用参赛；它服务全部方向的稳定性硬指标。 |
| 大范围簇 k2（五产品三端）、k26（三部曲）、k21（山海经宇宙）、k6（三子系统）、k4（租约后端） | 每簇只做最窄闭环 | k2 只做 GazeOS 凝视光标 + Mac KVM 单切片；k26 只做图书馆符文解谜；k21 只做茶几塔防 + 凝视选塔（手影 CV 与 AI 城主不做）；k6 只做真实 gh 数据的 Diff 墙/PR 卡片；k4 v0.1 只做只读监控 + dry-run 续跑。 |
| k5 Forge 造 App（10 名，23 分） | 赛期只做模板流水线文档化 | 代码生成环稳定性和 LLM 后端依赖是最大不确定性；评委无 Mac/密钥也要跑通一句话生成的要求在 12 天内不可靠；赛后作为应用工厂旗舰。 |

---

## 6. 各领域原文链接

12 份领域文档是本排名的点子级证据与工程案来源，均在本目录，使用相对链接 `./<slug>.md`。括号内是该领域贡献到第 2 节排名的方向 id。

1. [社交与沟通领域头脑风暴](./social-comm.md) —— 飞书会议与投屏、实时字幕翻译、眼神传文件、Agent 上下文共享与同空间协作。贡献：k32、k31、k36、k17、k33、k35、k34、k30。
2. [商店收费应用复刻与赚钱领域头脑风暴](./clones-money.md) —— Depthray 类开源平替、可上架变现的空间工具矩阵与 12·19 冲奖清单。贡献：k32、k23、k28、k31、k40、k10、k39、k38、k14。
3. [影音娱乐领域头脑风暴](./media.md) —— 空间视频与照片、实时 2D 转 3D、私人影院、B 站/直播、音乐可视化、头显视野直播与录制。贡献：k32、k16、k28、k29、k17、k22、k18、k43、k12。
4. [MR 游戏领域头脑风暴](./mr-games.md) —— 把房间、深度、桌面/墙面、眼动与手势变成游戏场。贡献：k23、k19、k29、k20、k22、k21。
5. [沉浸式 VR 游戏与互联网梗/IP 同人领域头脑风暴](./vr-games-memes.md) —— 热梗、类型片与身体表演搬进 PICO Space Pro。贡献：k23、k24、k25、k27、k26。
6. [跨设备生态领域头脑风暴](./cross-device.md) —— iPhone/Mac/Apple Watch 联动、扫码伴侣、眼动分身、KVM 与甩屏。贡献：k16、k19、k1、k3、k18、k2、k15、k37。
7. [IoT Hack 领域头脑风暴](./iot-hack.md) —— 智能家居、IoT 扫描、量房孪生、设备声音与安全攻防。贡献：k16、k1、k10、k11、k12、k15、k13、k14。
8. [生产力与办公领域头脑风暴](./productivity.md) —— Mac/Windows 虚拟多屏、空间 AI 编程协作、会议文档、白板与专注。贡献：k1、k5、k4、k36、k3、k2、k35、k6、k7。
9. [开发者工具与 CLI 领域头脑风暴](./devtools-cli.md) —— spacepro CLI/MCP 新命令、无线调试、性能剖析、截图录屏自动验收与真机 QA。贡献：k1、k4、k9、k8。
10. [AI 原生 XR 领域头脑风暴](./ai-native.md) —— 端侧小模型、看见你所见的视觉 Agent、语音操控、一句话造 App 与多 Agent 编排。贡献：k5、k4、k9、k6、k8、k34。
11. [系统级玩法与极客领域头脑风暴](./power-user.md) —— 免 root 系统调优、空间分流、离线 AI Runtime、Spellbook 咒语与腰带 Linux。贡献：k16、k45、k9、k8、k11、k15、k13、k7。
12. [健康、学习与无障碍领域头脑风暴](./health-learning-a11y.md) —— 听障字幕与手语、语言学习、专注与人体工学、健身康复、儿童与老人、视障辅助。贡献：k40、k2、k12、k41、k43、k42、k44。

> 配套事实文档：赛事规则与评分见 `../../CONTESTS_AND_AWARDS.md`；12-04 → 12-19 逐日台账、COI 闸门与就绪矩阵见 `../../CONTEST_LEDGER.md`；工具链与真机验证手册见 `../../` 下 `docs/` 各文档与 `examples/`。
