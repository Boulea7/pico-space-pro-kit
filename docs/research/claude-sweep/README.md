# PICO Space Pro 调研总索引与行动手册

> 主编快照：**2026-12-04（北京时间）**。本文件汇总目录内 **28 份报告**：任务给出的 24 份主报告，以及 `bili-space-pro.md`、`creator-platforms.md`、`cyberpunk-memes.md`、`netsight-protocols.md` 四份补充报告。播放、价格、报名状态、SDK 版本和赛事节点均以各报告取证时间为准；正式提交、签约、付款和对外发布前必须复核官方页面。
>
> 阅读顺序：先看「主编结论」与「Top 40」，执行团队再看「15 天作战表」，上架负责人看「账号与变现」，内容团队看「比赛」和「素材」，合规负责人最后逐项清空「仍待验证的问题」。

## 0. 主编结论

1. **当前最缺的不是点子，而是完整闭环。** 优先把 GazeDrop、NetSight、HoloVoice 和工具链做成「同一 Commit 可构建、30 分钟无崩溃、真机实录、Vibe Lab 可下载、赛事可提交、商店素材可复用」的样板，再扩作品矩阵。
2. **Vibe Lab、Story、Avatar、BBS 和 PICO Store 是不同渠道，不可混为一谈。** Vibe Lab 是交互作品的免费社区与快速分发层；Story 是 AI 沉浸视频与模板社区；二者都不是收银台。直接应用收入仍主要靠 PICO Store / Early Access，内容现金激励走 BBS 与创作者计划，企业收入走企业商店、LBE 和定制项目。
3. **12 月 19 日前建议「2 个主攻 + 1 个梯队 + 1 条工具链 + 1 条内容线」。** 主攻 GazeDrop、NetSight；HoloVoice 作为端侧 AI/无障碍梯队；工具链交付 VibeLab Starter 与 QA/上架门禁；内容线复用真机素材做开发日志、Story 模板和开箱活动。**不再同时启动八个新旗舰。**
4. **Agent Deck、Parallax Cinema 和真实协议版 CyberDeck 是最有平台独占感的三个新方向。** 它们分别利用 PICO 的开放 Agent 工具链、端侧 NPU/Android 开放度、眼动/相机/DP/UVC/局域网能力，不是把手机 UI 搬进头显。
5. **UI/UX 评审必须成为构建门禁，而非最后美化。** 所有候选作品统一过 WhiteGlass/可读性、60dp 热区与 16dp 间距、五态弹窗、眼动只瞄准不提交、手柄降级、坐姿/躺姿、晕动、无障碍、性能/热、30 分钟 soak 和真机截图 Review。内容层字幕不使用低对比白玻璃。
6. **变现按确定性排序，而不是按想象排序。** 近期是 BBS 内容活动与比赛；中期是付费小应用、环境/模板资产和开源赞助；全年现金流主力是 B2B 方案与定制。奖金、榜单和播放激励都不是稳定工资，AVP 早期付费红利也不能直接外推。
7. **复刻只复刻已验证需求，不复制专有代码、素材、商标和内容。** Apache/MIT 上游按许可证复用；GPL 项目只作协议/交互参考或隔离使用；CC-BY-NC、无 LICENSE、平台独占资产不得进入商业闭环。
8. **三个合规闸门必须先于提交：** 全球 Devpost 的合格地区代表与 COI；OpenLark 等涉及雇主/真实工作数据的脱敏和权属；中国区游戏版号、实名防沉迷、UGC 内容检测、IAP 开放范围。任何一项不清楚，就换渠道或降级为免费公开 Demo，不硬闯。

---

## 1. 报告索引

质量分为**主编 10 分制**，综合来源可靠性、交叉核验深度、证据边界和可执行性，不是原报告自评分，也不代表其中每条社区说法都是事实。

| 文件 | 主题 | 质量分 | 一句话 |
| --- | --- | ---: | --- |
| [`agent-xr.md`](./agent-xr.md) | XR 多 Agent 驾驶舱、终端与语音编程 | 9.4 | JarVS、Multiplex、Desklings 等证明需求成立，PICO 尚缺自动发现本机会话的空间 Agent Deck。 |
| [`airdrop-lan-share.md`](./airdrop-lan-share.md) | LocalSend/KDE/PairDrop/AirDrop/Quick Share 协议 | 9.3 | GazeDrop 可用 LocalSend v2.2 和浏览器投递页打开十万星级互传生态，同时保留更强同意门禁。 |
| [`avp-design-porting.md`](./avp-design-porting.md) | visionOS HIG、Liquid Glass 与空间迁移 | 9.1 | 把 60pt 热区、16pt 间距、玻璃功能层等原则转成 PICO WhiteGlass 双栈设计系统，而非照抄 Apple 外观。 |
| [`avp-dev-pitfalls.md`](./avp-dev-pitfalls.md) | visionOS 性能、热、眼动隐私与审核踩坑 | 9.2 | Apple 的量化预算和真机教训可转成 `perf-gate`、`qa-matrix` 与多 Agent 评审规则包。 |
| [`avp-store-patterns.md`](./avp-store-patterns.md) | AVP 付费工具、定价与年度获奖模式 | 8.9 | 空间媒体转换、测量、多屏、声景、文化内容有需求证据，但大量零评分小工具警告我们不要量产僵尸应用。 |
| [`avp-wishlist.md`](./avp-wishlist.md) | AVP 用户愿望与平台限制 | 9.0 | 逐 App 窗口串流、相机视觉、自动化、家庭交接、游戏舱都是 PICO 可以开放实现的机会。 |
| [`bili-space-pro.md`](./bili-space-pro.md) | B 站 260+ 视频与串流/DP/办公实测 | 9.5 | 中腰部硬核 UP 比头部商单提供更细需求，串流诊断、VRCFT、办公多屏和开发日志是内容与产品双空位。 |
| [`captions-offline.md`](./captions-offline.md) | 离线 ASR、说话人分离、翻译与字幕眼镜 | 9.4 | HoloVoice 可用 4 麦 DOA + 声纹 + 人脸融合做出 XRAI/AirCaps 尚未解决的自动说话人空间锚定。 |
| [`cn-social.md`](./cn-social.md) | 中文社区首发舆情与真实痛点 | 8.8 | 生态、面捕、续航、手势误触和购买链路比参数更影响口碑，适合转成验收工具和 UI 重构清单。 |
| [`creator-platforms.md`](./creator-platforms.md) | Vibe Lab/Story/Avatar/BBS/Store 全渠道 | 9.5 | 补齐「创作平台不是商店」的渠道地图、96 个点子去重、现金活动与当前仓库交件差距。 |
| [`cross-device-unlock.md`](./cross-device-unlock.md) | Mac/手机协同、主机串流与蓝牙输入 | 8.9 | 最大价值是双端体检和安全工作流；同时发现 kit 的 chiaki-ng 下载源存在供应链风险，需立即治理。 |
| [`cyberpunk-memes.md`](./cyberpunk-memes.md) | 赛博朋克 HUD 开源套件、设计令牌与奶龙/奶蛙梗合规 | — | 切角面板、L 括号、扫描线与黄青红配色是可拆解复用的类型语法，Rajdhani/Orbitron 等 OFL 字体和 MIT 组件可借鉴；但 Cyberpunk/Kiroshi/ctOS/奶龙/奶蛙等名称与形象受权利保护，CDPR 粉丝准则基线禁商用且禁做衍生 App，GPL 与无 LICENSE 仓库只能参考，须原创命名并做许可分流。 |
| [`depth-2d3d.md`](./depth-2d3d.md) | 端侧 2D→3D 模型、部署与 Depthray 取证 | 9.6 | ZipDepth/DA V2 Small + NPU/GPU 双后端路线明确，Depthray 模型与性能证据让 Parallax 可科学对标。 |
| [`free-3d-assets.md`](./free-3d-assets.md) | CC0 模型、音效、字体与图标 | 9.5 | Poly Haven、Kenney、ambientCG 等足以支撑全 CC0 作品，但必须用素材台账和许可 CI 防止混源污染。 |
| [`geekerwan.md`](./geekerwan.md) | 极客湾视频与 CyberDeck 逐帧取证 | 9.4 | CyberDeck 未开源且只演示 PC/摄像头，NetSight 可用真实协议、更多设备和可复现教程实现超越。 |
| [`github-xr-repos.md`](./github-xr-repos.md) | 可移植 XR 开源仓库与许可 | 9.3 | xrblocks、swan-lake、open-brush、spark、three-live 是高质量底座，MPL/GPL/NC/无许可项目需分流。 |
| [`launch-buzz.md`](./launch-buzz.md) | 发布会、微博、X、HN、V2EX 舆情 | 9.0 | 英文开发者社区讨论接近空白，CLI 现场出活、开源实测和 Show HN 有先发窗口。 |
| [`monetization.md`](./monetization.md) | 商店、赛事、内容、赞助与 B2B 变现 | 9.0 | 现实组合是「小应用买断 + 内容 + 赞助 + B2B」，不是赌一个爆款或把分成比例当确定事实。 |
| [`netsight-protocols.md`](./netsight-protocols.md) | 局域网 IoT 协议纵深、开源适配器地图与视觉对位 | — | 协议层无不可逾越障碍：NetSight 桥已有五个发现引擎和十二个适配器，Home Assistant 应作统一控制面；待补 DLNA SOAP 控制、Matter 服务器换代实测、AirPlay/Cast 接收 sidecar 与 VNC/RDP；视觉认设备的近期可靠闭环是标记/Mesh 锚定加一次人工确认，端侧任意识别只做候选增强。 |
| [`pico-contests.md`](./pico-contests.md) | Space Program 规则、奖项与历届谱系 | 9.7 | 一手规则明确多作品、Commit、30 分钟、Vibe Lab 义务和资格限制，可据此设计双赛区组合。 |
| [`pico-dev-account.md`](./pico-dev-account.md) | 双区账号、组织、收款、审核与全渠道上架 | 9.7 | 个人开发者已可自助付费上架；账号免费，真正成本在主体资料、合规、素材、测试和收款配置。 |
| [`pico-official-dev.md`](./pico-official-dev.md) | PICO OS 6、SDK、CLI、样例与权限 | 9.7 | Shared/Full Space、眼手、Mesh、Anchor、相机、SpatialML 和官方 Agent 插件构成全部工程的官方底座。 |
| [`pico-store-clones.md`](./pico-store-clones.md) | PICO 付费应用与差评驱动复刻 | 9.5 | 播放器、文件管理、临摹、背词、测量等候选都有真实价格与差评，差异化应直接来自差评验收项。 |
| [`quest-homebrew.md`](./quest-homebrew.md) | SideQuest、启动器、模组、串流与 Minecraft | 9.4 | `spacepro hub` 和社区索引可抢占生态入口；模组仅限兼容适配，不做破解和授权绕过。 |
| [`reddit-pico.md`](./reddit-pico.md) | Reddit 发布周需求与隐私叙事 | 8.9 | DP、海外上手、本地隐私和兼容矩阵最吸引人；英文社区运营要用实测数据而非宣传稿。 |
| [`streaming-display.md`](./streaming-display.md) | 串流、Mac、扩展坞与 EDID 实测 | 9.6 | 本仓已定位官坞 HDMI 输入当前呈 4K30 档画像，适合做 EDID/码率/三屏延迟公开基准。 |
| [`vr-game-inspo.md`](./vr-game-inspo.md) | 高口碑 MR/VR 玩法与舒适度 | 9.2 | 手影、激光穿越、桌面塔防、照片拼图和眼动微游戏都以小体量验证过传播力，适合原创本土化。 |
| [`yt-space-pro.md`](./yt-space-pro.md) | YouTube 首发测评与开发者叙事 | 9.1 | Boxtree 证明常规 OpenXR 移植与 OS6 volume 都能快速上架，英文硬核实测和眼动 demo 仍空缺。 |

---

## 2. Top 40 可落地点子

排序综合考虑**惊艳度、现有代码/能力带来的可行性、对比赛/上架/社区的影响力**；同档优先能在 2026-12-19 前形成真实闭环、且能被其他项目复用的工作。工作量为一名熟悉现有仓库的工程师配多 Agent 的粗略级别：**S = 1–5 人日，M = 1–3 周，L = 4 周以上**；涉及内容拍摄、外部合作和合规的时间另计。

| 排名 | 点子与最小可交付版本 | 为什么值得做 / 如何做出差异 | 落地项目 | 工作量 | 主要来源 |
| ---: | --- | --- | --- | --- | --- |
| 1 | **GazeDrop「Universal LAN Drop for XR」旗舰版**：凝视瞄准、捏合确认、空间锚点收件、LocalSend v2.2 适配、QR 浏览器零安装投递、五幕进度与三级回执 | 已有协议和同意门禁，最接近完整参赛件；既解决相册/文件跨端短板，又能用「看一眼就传到另一台设备」做 15 秒高辨识度演示 | GazeDrop XR + kit | M（参赛切片可 S/M） | `airdrop-lan-share`、`pico-official-dev`、`geekerwan` |
| 2 | **VibeLab Starter + Release Gate**：最小可云构建模板、R1001 素材、SPDX 台账、16KB/arm64、隐私/签名/版本检查、CI、30 分钟 soak、提交清单 | 是全矩阵产能乘数，也直接命中赛期开发者刚需和开源加分；先让别的开发者 10 分钟得到可提交工程，再谈上千个点子 | pico-space-pro-kit CLI | S | `creator-platforms`、`pico-dev-account`、`free-3d-assets` |
| 3 | **Agent Deck for PICO**：本机 Claude/Codex 会话发现桥、一会话一空间面板、waiting 橙色审批、diff/终端侧窗、离线语音输入与高风险二次确认 | PICO 尚无 JarVS/Multiplex 同类；「五个 Agent 在客厅并行工作，头显里凝视审批」兼具实用性和发布会级画面 | kit `agent bridge` + Persona/Buffin Spatial | M；L 做完整终端墙 | `agent-xr`、`pico-official-dev` |
| 4 | **NetSight 真实协议 CyberDeck + 信号源控制台**：mDNS/SSDP/ONVIF/Home Assistant/Matter、RTSP、PC/摄像头设备卡，叠加 DP/UVC/主机/网络状态 | 不只复刻极客湾视觉，而是用真实设备发现、低延迟画面和可操作菜单超越演示；可兼做串流/DP 体检，目标最高奖档 | NetSight MR + kit | M/L | `geekerwan`、`bili-space-pro`、`cross-device-unlock` |
| 5 | **HoloVoice 空间说话人字幕 2.0**：4 麦 DOA + CAM++ 声纹 + 人脸/唇动融合，字幕自动落在说话人胸上；双区域合规离线翻译包 | 自动多人锚定是 XRAI/AirCaps 都承认困难的能力；端侧离线、听障共创和空间音频形成技术、无障碍、企业三重叙事 | HoloVoice XR + kit captions bench | M/L | `captions-offline`、`avp-wishlist` |
| 6 | **Parallax Cinema / OpenStereoPlayer**：ZipDepth + DA V2 Small，GPU/NPU 后端，时序稳定与遮挡 warp；SBS/OU/VR180/MV-HEVC、NAS、字幕和崩溃恢复 | Depthray/4XVR/MOON 已证明付费，开源 Depth Player 与模型基准证明可行；以 NAS 零门槛、中文输入、眼序记忆和公开 SM8850P 基准形成代差 | `examples/stereo-viewer` 产品化 + kit depth/stereo | M；NPU 完整旗舰 L | `depth-2d3d`、`pico-store-clones` |
| 7 | **多 Agent 空间 QA 与 WhiteGlass 流水线**：设计令牌、React/Kotlin 组件、60dp/16dp/字号静态检查、无头截图、无障碍、交互五态、90fps/热/内存和 soak 四报告 | 把用户要求的代码、UIUX、交互逻辑多角度 Review 固化成每次 RC 必过门禁；设计系统本身也可开源传播与参赛 | kit + 全部客户端 | M | `avp-design-porting`、`avp-dev-pitfalls`、`pico-official-dev` |
| 8 | **Neon Coaster MR 舒适参赛/商业版**：三条 CC0 轨道、真实房间锚定、第三人称 MR/第一人称 VR、眼动锁定、手柄回退、暗角/速度/坐姿和一键退出 | 已有项目且题材被多个 vibe coding 案例验证；以「客厅变霓虹轨道」做传播，以 Epic Roller Coasters 的舒适和 DLC 运营做商业化 | Neon Coaster XR | M | `vr-game-inspo`、`free-3d-assets`、`avp-dev-pitfalls` |
| 9 | **`spacepro hub` + PICO Homebrew Index**：签名/SHA/维护状态、B3110 实测矩阵、一键安装更新、无线配对阵列和公开落地页 | 谁先给出可信的 Space Pro 兼容表，谁就成为新用户入口；同时修复 chiaki 等低星 debug fork 的供应链问题 | kit `internal/hub` + 文档索引 | M | `quest-homebrew`、`reddit-pico`、`cross-device-unlock` |
| 10 | **TraceSpace 空间临摹台**：校准格三点标定、透明度/旋转/镜像/网格、多图层、锚点保存、GazeDrop 投图、PNG/SVG 导出 | 三款 ¥29.9–69.9 的付费绘画辅助均新上架且 0 评分，能力薄而需求直观；开源免费版可快速收星并验证付费 Pro | 新 TraceSpace + GazeDrop | S/M | `pico-store-clones` |
| 11 | **SpaceMeasure / InkSpace 空间纸面工作台**：射线测距、面积、房间轮廓、PDF 手写批注、DXF/SVG/GLB/PLY 导出 | 复用 TraceSpace 标定框架；用卷尺实测和正确眼高建立可信度，覆盖量房、装修、教育和办公 | kit `spatial-measure` + TraceSpace | M | `pico-store-clones`、`avp-store-patterns` |
| 12 | **`stream-bench` + `hdmi-edid` + 三屏 cadence**：码率阶梯、丢包抖动、Wi-Fi 7 链路、EDID 档位、编码/网络/呈现时间轴 | 官方 600Mbps、不同 UP 的 300/400/600/1950Mbps 和 DP 口径混乱；可复现报告既是工具，也是最容易被硬核媒体引用的内容 | kit + NetSight | M | `streaming-display`、`bili-space-pro` |
| 13 | **《手影洞窟·山海经》**：绕石扫描房间，26 关节手形投出九尾狐/烛龙影子，与原创壁画匹配，支持双人协作 | Cueva 以 $3 获 AVP 年度游戏验证「手影 + 房间 + 文化」最小惊艳公式；山海经原创视觉可形成中国叙事，不复制其关卡 | 新 Unity/WebXR 项目 | M/L | `vr-game-inspo` |
| 14 | **《注视即魔法 / 眼神退退退！》**：眼动蓄力、裸手补刀、90 秒波次、连击结算和分享卡，手柄射线兜底 | 眼动原生内容在 Vibe Lab 仍稀缺；梗版负责传播，魔法版负责完整玩法，二者共用一个引擎而非做两套 | 新 MR 小游戏 + GazeDrop 输入组件 | S/M | `creator-platforms`、`vr-game-inspo` |
| 15 | **《桌面山海塔防》**：茶几微缩岛、注视选单位、捏合布阵、激光落点预览、战报副窗 | Gears & Goo/Little Critters 验证 gaze-pinch 塔防；多窗口和真实桌面天然适配 Kotlin Spatial 高奖赛道 | 新 Kotlin Spatial 项目 | L | `vr-game-inspo`、`pico-contests` |
| 16 | **EyePlay 视线游乐场**：凝视射击、视线迷宫、注视显形等 5 个一分钟微游戏，眼动不可用自动降级 | 免费眼动能力演示盘，可给所有项目做输入试验场和校准入口，制作小、演示强、适合创意奖 | 新眼动合集 | S/M | `vr-game-inspo`、`launch-buzz` |
| 17 | **激光穿越派对**：房间扫描后生成激光网，裸手穿越计时，眼动布置节点，手机/TV 围观计分 | Laser Dance 证明任意房间、60 秒学会和围观传播；加博物馆防盗主题与合作关卡形成原创差异 | 新 WebXR/MR 小游戏 | S/M | `vr-game-inspo` |
| 18 | **照片拼图夜**：本地照片生成有厚度 3D 拼图，近抓远递、手柄精确操作、局域网协作；GazeDrop 收图一键开玩 | 把工具流量变成游戏入口，家庭与社交演示天然；全程本地处理可延续隐私叙事 | GazeDrop + 新拼图游戏 | M | `vr-game-inspo` |
| 19 | **SpatialFiles 空间文件管理器**：Apache-2.0 AnExplorer 上游、SMB 自动发现、USB/WebDAV/DLNA、中文输入、连接诊断、多窗拖拽 | 直接打整个播放器品类最高频 NAS 差评，并为 GazeDrop、Parallax、TraceSpace 提供统一文件底座 | 新 SpatialFiles + NetSight/GazeDrop | M | `pico-store-clones` |
| 20 | **WordSpace 空间单词卡**：CSV/Anki 导入、SM-2、离线 TTS、双面空间卡、错词本，可选低门槛节奏玩法 | 不停留在「砍单词」噱头，补齐 ¥59.9 停更竞品缺失的学习闭环；适合学生/创意奖 | 空间小游戏矩阵 | S/M | `pico-store-clones` |
| 21 | **OpenStreetView 合规空间街景**：Mapillary/KartaView/Wikimedia、1.6m 眼高、地面吸附、瓦片缓存、连续移动和历史时间轴 | 解决付费全景「人吊半空」与加载卡死，同时避开未授权直连百度/腾讯街景的风险 | 新 OpenStreetView | M | `pico-store-clones` |
| 22 | **Space Memory 老照片/视频空间化**：端侧深度、强度/眼高、SBS/MV-HEVC、批量转换、GazeDrop 投递与 NAS 怀旧库 | Spatial Media Toolkit/Spatialify 已验证付费；「走进老照片」有跨年龄层情绪传播力，且能与 Story 模板互相导流 | Parallax + GazeDrop + Story | M/L | `avp-store-patterns`、`depth-2d3d`、`creator-platforms` |
| 23 | **Peel-XR 逐 App 窗口多主机串流**：Mac/Windows 按窗口捕获，每 App 独立空间窗、布局记忆、键鼠注入 | 比整屏镜像更像原生空间桌面；官方 PICO 互联三屏与 Peel 原型证明需求，先做 Mac 三窗 MVP | kit `internal/cast` + 新 peel-xr | L | `avp-wishlist`、`agent-xr` |
| 24 | **SpaceAutomator 空间自动化**：眼动停留/语音/佩戴/时间/设备事件触发 Android Intent、App Functions 与 MCP，提供大热区编排 | AVP 快捷指令缺失的能力可在 Android 开放环境实现； Agent 可直接调用，适合 Agentic Workflow 叙事 | kit MCP + NetSight + HoloVoice | M | `avp-wishlist` |
| 25 | **Space Comfort + Family Handover**：色温、每窗音量、布局预设、交接锁定私人会话、访客影院/小游戏、归还恢复 | 都是 AVP 高赞愿望且可用应用层先做；比抽象「元宇宙办公」更能提升每日佩戴时长 | kit + 新 comfort 应用 | S/M | `avp-wishlist`、`cn-social` |
| 26 | **Space Deck 极客状态墙**：NetSight 设备、GazeDrop 传输、HoloVoice 字幕、Agent waiting、时钟天气等可锚定卡片 | 不做同质化时钟，而把自己生态的实时状态变成空间 widget；系统常驻能力未明时退化为 WebSpatial 面板 | NetSight/GazeDrop/HoloVoice/Agent Deck | M | `avp-store-patterns`、`agent-xr` |
| 27 | **《云息 / 声境》中文空间声景**：呼吸发光云、雨/竹林/茶馆/篝火、空间音频、混音与定时、全离线 | 制作轻、睡前高频、适合躺姿；既能快速上 Vibe Lab 收星，也能验证声景包或 ¥12–25 买断 | 新 Cloudbreath/SoundScape | S | `creator-platforms`、`avp-store-patterns` |
| 28 | **SpatialTerm 空间多窗 SSH/终端**：宽松许可终端引擎、密钥库、tmux 分屏、物理键盘/中文输入、NetSight 诊断 | 为 Agent Deck 和开发者生态提供底座；先做多会话与可读性，再考虑 Mosh，避免 GPL 和供应链污染 | 新 SpatialTerm + kit | M | `pico-store-clones`、`agent-xr` |
| 29 | **Open Brush 最新上游正式移植**：眼手输入、16KB、R1001、性能预算、Vibe Lab/Store 合规 | 空间绘画品类已被验证，上游 Apache-2.0 且活跃；是团队级长期旗舰，短期用 a-painter 验证而非仓促移植 | 新 Open Brush PICO 分支 | L | `github-xr-repos` |
| 30 | **3DGS「走进照片」MR 展厅**：WebGL2 spark 播放 .splat/.spz、supersplat 编辑、真实房间锚定与采集闭环 | 比平面全景更有空间独占感，适合文旅、遗产和作品集；先开放格式查看器，不承诺实时高质量采集 | 新 3DGS viewer + NetSight | M/L | `github-xr-repos` |
| 31 | **WebSpatial / PWA 免 APK 上架试点**：GazeDrop 或轻量工具做 HTTPS + manifest + 中英隐私政策，普通浏览器 2D 降级 | heyVR 已验证 Web App 可进 PICO Store；更新快、无 16KB/签名维护，适合验证需求和海外分发，但不替代需要感知权限的原生版 | GazeDrop/HoloVoice Web 面 | S/M | `pico-dev-account`、`pico-official-dev` |
| 32 | **Story《我家变魔法世界 / 可以走进去的回忆》**：透视参考图或老照片生成 180° 世界，开放参数模板和做同款 | 前后对比和亲情记忆都是短视频强钩子；Story 负责传播与模板网络效应，收入通过 BBS、创作者计划和导流而非站内分成 | PICO Story/Story Studio | S（首条），系列 M | `creator-platforms`、`launch-buzz` |
| 33 | **Story Studio + AI3D Workflow**：提示词、参考图、首尾帧、生成档位、模型管理、空间摆放、剪辑回灌和 CLI 模板 | 官方生成慢且新手成品不稳定；模板/教程可成为创作入口，也服务比赛视频和资产生产 | kit `ai3d/story` + Story Studio | M | `yt-space-pro`、`creator-platforms` |
| 34 | **Space Capture Studio 与素材工厂**：真机高质量截图/录屏、分层图标、海报、mockup、商店视频、运动/隐私标签和申诉包 | 一次建设，所有作品共享；既减少返工，又能以开源 CLI + 模板 Pro 服务其他开发者 | kit `capture/store-assets` | S/M | `avp-store-patterns`、`avp-dev-pitfalls` |
| 35 | **双语可复现硬件基准与拆解向内容**：SM8850P 深度/ASR/NPU、热/功耗/续航、FOV/PPD/灰阶、串流/DP、非破坏模块化拆解 | 英文真机深评和独立基准仍缺；数据卡同时服务 QA、UP 合作、Show HN、Reddit 和 Most Viral 证据 | kit 探针 + 文档/视频 | M | `yt-space-pro`、`reddit-pico`、`depth-2d3d` |
| 36 | **Build in Public 内容矩阵 + BBS 现金活动**：周更开发日志、整活开箱、知乎/贴吧/NGA 长测、B 站/YouTube/Reddit 英文版 | 内容既是交付物、获客渠道和商店素材，又有月度激励与开箱活动现金；必须标注送测/自购/工程机，避免水军观感 | 全项目内容线 | S 启动，持续运营 | `creator-platforms`、`monetization`、`bili-space-pro` |
| 37 | **CC0 空间环境 + UI/Avatar 资产包**：赛博雨夜、云端花园、轨道空间站等完整环境 App，配套图标/组件/Avatar | Penthouse $4.99 证明环境可作为 App 收费；资产必须嵌入成品，不得把 CC0/受限素材原包转售，Avatar 是否可付费待核 | Neon 衍生 + Persona/Buffin | M | `free-3d-assets`、`monetization`、`creator-platforms` |
| 38 | **Homebrew 体验包：SpaceLauncher + Space Tuner + SpaceCraft**：分组/搜索/网站即应用、逐应用 profile、QuestCraft/Amethyst 兼容指南 | Lightning Launcher 和 QuestCraft 已有大量下载；以兼容与性能实测吸引高阶用户，但不替换默认 Home、不附带 Minecraft 数据、不做破解 | kit + 新 launcher/gaming recipe | M/L | `quest-homebrew` |
| 39 | **Space Office 三件套空间化**：Persona/Buffin/OpenLark 的聊天、文档、审批、日程、Agent 状态拆多窗，WhiteGlass 与健康提醒 | 原生空间协作仍是空位；但 OpenLark 只用脱敏测试账号和公开协议，先解决权属/COI，未清场前只做通用 Demo 或企业渠道 | Persona/Buffin/OpenLark | L | `launch-buzz`、`agent-xr`、`avp-design-porting` |
| 40 | **Local-First Spatial Suite B2B 方案**：离线字幕/导览、设备巡检 HUD、具身遥操作数采、空间协作，企业商店与 LBE 发行 | 比消费者小应用更可能形成全年现金流；以 100% 端侧、数据不出场、开源底座和真实试点换案例，再报价定制 | HoloVoice/NetSight/GazeDrop/kit | L | `monetization`、`captions-offline`、`pico-contests` |

### 明确降级或否决的做法

- **不在 12 月 19 日前同时做八个新旗舰。** 新小游戏只保留一个复用 GazeDrop 输入/构建管线的轻量创意件，其余转全球赛或 2027。
- **不把纯 WebXR 的 Neon Coaster 硬塞进中国区不适用的 SDK 赛道。** 先向官方确认；未确认就走 Vibe Lab、商店、行业奖和 Meta 2027 等更匹配渠道。
- **不做 Juno 式依赖他人封闭 API 的短期搬运，不量产 $0.99 零差异工具。** 选择有 PICO 独占能力、真实差评证据或自有生态协同的产品。
- **不从不明网盘、低星 AI fork 或失效仓库安装串流/面捕包。** 先核签名、SHA、维护状态和源码；必要时从上游 CI 自建。
- **不把 GPL 代码拷进闭源商业产品，不把 NC 模型/素材用于商业闭环。** 无 LICENSE 一律视为不可复用。
- **不把海外参赛资格、雇主合规或收款资料当成代理可以代办的事项。** 这些由本人阅读条款、确认并操作。

---

## 3. 商店收费应用复刻候选清单

下表的「现售价」是报告取证值，「我们的建议价」是待实验的编辑建议，不是市场承诺。复刻顺序优先考虑：**已有底座 > 差评可转成验收项 > PICO 独有能力 > 可形成跨应用协同**。所有专有应用均 clean-room；开源上游按许可证保留 NOTICE、署名和必要的源码义务。

| 付费参照（已核价） | 我们的候选与超越点 | 建议商业形态 | 主要风险 / 前置条件 |
| --- | --- | --- | --- |
| **Depthray**：国区免费 + ¥59.9 解锁；Quest/全球 PICO $9.99 | **Parallax Cinema**：更新深度模型、NPU/GPU 双后端、NAS 自动发现、中文输入、眼序按文件记忆、公开帧率/热基准 | 开源核心；商店买断或 Pro 解锁建议 ¥30–68 | 中国区 IAP 范围待核；不得复制 GPL moonlight 代码；需真机画质与延迟盲测 |
| **4XVR**：免费 + 完整版 IAP ¥98.9 | **Parallax / SpaceCinema**：SMB/WebDAV/DLNA、移动硬盘、字幕、设置持久化、连播恢复，把 1–2 星差评全做回归 | 基础免费，完整版建议 ¥45–68 或一次性 Pro | 高码率 8K、NTFS/exFAT、偏色/3D 格式兼容要逐机验收；IAP 不可自动退款，购买前必须明确确认 |
| **MOON VR**：¥49.9 + 影院 DLC ¥27.9/¥39.9 | **SpaceCinema 环境包**：播放器与影院环境解耦，支持任意视频源和字幕 | 播放器买断 + 原创环境包；环境可单独 ¥6–18 实验 | DLC/IAP 国区开放范围与退款提示；避免只做环境换皮 |
| **Thru3D**：¥19.9 | **Parallax 转换工具**：离线高质量 DA3/iw3 转换、眼序/视差校验、可复现测试片 | Mac 转换 Pro 或随播放器解锁 | 只用 MIT/Apache 权重；签名/版权校验与 USB 兼容性须真实改善 |
| **AnExplorer VR Pro**：¥99.9（原价 ¥198.9） | **SpatialFiles**：Apache 上游、空间多窗、SMB 自动发现、中文填写引导、诊断与 GazeDrop/播放器互通 | 免费开源建立口碑；高级批量/云同步可后议 | 遵守 Apache-2.0 NOTICE；SAF/USB/SMB 全矩阵测试 |
| **金冉画板 ¥69.9 / 墙绘投影 ¥29.9 / 铅笔 ¥34.9** | **TraceSpace**：三点标定、多图层、镜像网格、锚点、投图与导出；先用开源版形成代差 | 免费核心；Pro 建议 ¥12–28，或完全开源作比赛/导流 | 校准精度与遮挡是核心，不可只做贴图；参考图版权由用户负责并提示 |
| **VR 单词斩**：¥59.9，2025-02 停更 | **WordSpace**：SM-2、Anki/CSV、离线 TTS、错词本和可选节奏玩法 | 建议 ¥12–30 买断或免费 + 词包 | 词表与音频许可；节奏判定不得影响学习闭环 |
| **漫步地球**：¥21.9（原价 ¥39.9） | **OpenStreetView**：开放数据、正确眼高、连续移动、缓存和历史影像 | 免费核心 + 原创内容包；或 ¥12–21 买断 | 数据署名/ShareAlike、加载性能、街景授权，禁止照搬未授权百度/腾讯数据 |
| **高空冒险 Moon Portal**：¥24.9，停更 | **Neon Coaster 舒适版**：摇杆/瞬移、坐姿、可调轨道、三原创路线、90fps 与 30 分钟稳定 | 建议 ¥18–38；Vibe Lab 免费 Demo + 商店完整版 | 晕动测试、赛道归属、版号/实名防沉迷和付费渠道合规 |
| **Penthouse at Stellacropolis City**：$4.99 | **CC0 空间环境 App**：赛博雨夜、花园、空间站、城堡，加入空间音频与光照切换 | 海外 $2.99–4.99；国区建议 ¥12–28 | CC0 可嵌入成品销售，不可把素材包本身转售；Quaternius/Sonniss 另有再分发限制 |
| **Spatial Media Toolkit**：免费 + IAP；**Spatialify**：$2.99 | **Space Memory**：老照片/视频端侧转空间 3D、批量、SBS/MV-HEVC、NAS 与 GazeDrop | 建议 ¥18 基础买断 + ¥68 终身 Pro 的 A/B 实验 | 模型许可、人物肖像与隐私、输出格式兼容；不承诺 AI 转换质量 |
| **Tape Measure**：免费 + 订阅 | **SpaceMeasure**：卷尺/面积/水平/户型导出，中国装修量房预设 | 建议 ¥12–30 买断，避免订阅反感 | 必须用实体卷尺做多距离误差报告；Mesh 权限和 Full Space 限制 |
| **Immersed**：免费 1 屏；付费 $9.99/月起最多 5 屏 | **Peel-XR / Space Desk**：逐 App 窗、多主机、DP/UVC 混排、布局持久化 | 免费单主机；Pro 建议 ¥98–168 买断，企业部署另议 | 编码延迟、键鼠注入、主机睡眠和网络安全；先做三窗 MVP 不承诺五屏 |
| **JarVS**：$8.99 / 国区 ¥58；**Multiplex**：免费 + Pro | **Agent Deck**：自动发现本机 Agent、空间状态、语音与凝视审批、diff/终端 | bridge 开源；头显端建议 ¥38–58 买断 | 发键/审批即代码执行安全边界；TLS/配对、权限确认和审计必须先做 |
| **Track Craft**：$19.99 | **Neon Coaster Builder**：MR 第三人称轨道编辑、社区预设与排行榜 | 游戏买断 + 原创轨道包 | UGC 内容检测和账号合规；首版只放官方预设避免 UGC 门槛 |
| **Cueva de las Manos**：$3 | **手影洞窟·山海经**：只借鉴手影/房间范式，全部原创神话视觉和谜题 | 建议 ¥18–30 或海外 $2.99–4.99 | 不复制关卡、壁画、代码与品牌；手形识别舒适和双人实测 |
| **Explore POV**：$9.99/月等订阅 | **华夏沉浸空间**：原创中国文化/自然 VR180、创作者导入工具 | 先单部买断或 3–5 部合作验证，订阅后置 | 内容成本、版权、持续更新是主要壁垒，不应作为 12 月快速复刻 |

**免费但值得对标的作品**：AirScan（量房导出）、空间笔记（PDF 批注）、空间术语（多终端）、XR-PPT Player（课件演示）、heyVR（PWA 上架）、GamePort/QuestCraft（兼容与社区流量）。这些更适合做开源生态、作品集和渠道卡位，不应虚构付费对标。

---

## 4. 开发者账号、上架与变现路线

### 4.1 账号与主体：本人一次配齐，代理只做只读核对

1. **中国区开发者账号**：在 [developer-cn.picoxr.com](https://developer-cn.picoxr.com/) 用手机号实名注册；注册第一步选择中国大陆。创建个人组织，用身份证完成主体认证，官方口径约 1 个工作日。账号免费，未找到注册费或保证金依据。
2. **海外区开发者账号**：在 [developer.picoxr.com](https://developer.picoxr.com/) 用邮箱注册并选择其他地区，另建个人组织。中国区与海外区账号、测试用户和内容区域隔离，不能当作一个后台。
3. **中国区收款**：准备与实名一致的抖音 UID、已开通并绑定实名银行卡的抖音钱包；按平台要求提交身份证、手持照和 90 天内地址证明。PICO 代扣个税。敏感材料只在官方页面由本人提交，不进入仓库、日志或 Agent 上下文。
4. **海外收款与税务**：配置收款账户；非中国大陆收入统一预提 10% 新加坡税，可按要求用税收居民证明申请协定税率。具体银行、税务和门槛以控制台及协议为准。
5. **协议与主体不可变项**：组织审核后，开发者类型、国籍、姓名、企业全称、资质编号等不可随意修改。企业发布消费者商店需电子签分发协议，个人付费分发在线签署相应协议。代理不得代接受条款。
6. **COI 与雇主边界**：涉及公司雇主、ByteDance/PICO 关联关系、OpenLark 真实接口或内部界面的项目，本人先确认是否可参赛、是否可公开、是否可收费；未清场前只使用公开协议、脱敏测试账号和虚构数据。

详见 [`pico-dev-account.md`](./pico-dev-account.md)、[`creator-platforms.md`](./creator-platforms.md)。

### 4.2 渠道选择矩阵

| 渠道 | 适合什么 | 成本/审核 | 是否直接赚钱 | 我们的用法 |
| --- | --- | --- | --- | --- |
| **Vibe Lab** | Kotlin Spatial、Unity、可云打包交互作品 | 开发者账号 + GitHub 完整 Commit；官方称个人可免组织认证，云打包 + 人工审核 | **否**，无站内分成 | GazeDrop 首单跑通；轻量创意件收 Star；中国区获奖作品必须在架 |
| **PICO Story / Story Studio** | AI 180° 视频、互动叙事、可复用模板 | PICO 账号、创作点/会员与内容审核；模板发布权限待实测 | **站内无分成** | 房间改造、老照片、雨廊/云鲸系列；用「做同款」和教程导流 |
| **PICO Store / Early Access** | 完整应用、付费买断、IAP/订阅 | 组织认证、协议、5–7 工作日审核、每周四发布；Early Access 仍可搜索推荐 | **是** | 成熟版 Parallax、Agent Deck、Neon、工具 Pro；先测试渠道再正式上架 |
| **Web App / PWA** | 无需原生感知能力的 WebSpatial 工具 | HTTPS + manifest + URL，人工审核；无 APK/16KB | 可走商店，具体支付能力按应用类型核验 | GazeDrop/HoloVoice Web 面小步试验，heyVR 为先例 |
| **测试渠道 / Early Access** | 真实用户验证、付费前迭代 | 每渠道最多 300 人，区域隔离；旧 PICO Lab 已并入 Early Access | Early Access 可付费 | 招募 VR 办公、DHH、NAS、VRChat 等垂直种子用户，保留日志和反馈 |
| **Avatar / 轻世界 / WebXR 目录** | 形象、UGC 场景、零安装网页作品 | 各自工具与内容规则 | 大多未证实直接分成 | 作为传播、作品展示和社交身份层，不计入近期收入 |
| **BBS + 抖音/B站/小红书/视频号** | 教程、实测、开发日志、开箱 | 按活动规则投稿与申报 | **是，活动现金/播放阶梯** | 近期确定性最高的内容现金；每月 1–7 日申报，保留原始数据截图 |
| **企业商店 / LBE** | 企业工具、文旅导览、线下体验、遥操作 | 企业主体/合作与商务流程；主要面向企业的应用不应硬上消费者商店 | **是，项目/授权/部署** | HoloVoice、NetSight、Neon LBE；OpenLark 清场后只走合适渠道 |

### 4.3 上架硬门槛与发布门禁

- **构建**：arm64、16KB 对齐、包名/签名/versionCode 不变量、安装包 ≤4GB；付费应用启用 Entitlement Check。
- **素材**：图标 1024×1024；Space Pro 用 2–3 层 PNG 分层图标；宽海报 2560×1440 ≤5MB、方图 1024×1024；详情截图 4–7 张 2560×1440、单张 ≤5MB；视频最多 3 个、1080p/1440p、单个 ≤100MB。Vibe Lab 的图标 ≤4MB、截图 1–7 张、视频规则略有不同，分别校验，不混用模板。
- **文案**：名称 ≤50 字符、一句话简介 ≤60 字符、更新日志 ≤8000；中国大陆/日/韩资产提供当地语言。
- **合规**：中文隐私政策写清数据存储地点且主体一致；游戏接入实名与防沉迷；UGC 具备内容检测能力；游戏广告限制按官方规则；提供空白成年实名测试号与高级号。
- **质量**：同版 APK 连续 30 分钟无崩溃/卡死/数据丢失；核心功能真实可用；10 秒内可进入高光；零后端或演示数据模式；记录帧时间、温度、内存、电量与佩戴舒适度。
- **UX**：眼动只负责瞄准，捏合/语音/明确按钮才提交；高危操作长按或二次确认；眼动失效可降级手势/手柄；字幕与正文至少 17dp Medium、高对比；60dp 热区、16dp 间距；坐姿/站姿与 reduced-motion。
- **审核节奏**：提审后官方口径 5–7 个工作日，工单 1–3 个工作日；中国区消费者商店首次发布选周四 10:00。不要频繁撤回，预留一次拒审修复。

### 4.4 变现组合与建议价格

| 收入线 | 推荐项目与定价实验 | 现实判断 |
| --- | --- | --- |
| **近期内容现金** | BBS 月度帖子激励、Space Pro 花样开箱、四平台播放阶梯；一条真机视频拆主片、短切、教程和论坛帖 | 当前相对确定，但金额小且依赖当期规则；先核官方帖、版块和申报表 |
| **赛事奖金** | 中国区 GazeDrop/NetSight 主攻，HoloVoice 梯队；全球赛复用英文材料 | 奖金是彩票，真正可复用资产是仓库、视频、测试报告、官方关系和商店页 |
| **付费小应用** | Neon ¥18–38；TraceSpace Pro ¥12–28；SpaceMeasure ¥12–30；Agent Deck ¥38–58；Parallax ¥30–68；Space Desk ¥98–168 | 均为建议实验价。优先买断或免费 + 明确 Pro，不盲目订阅；先高后低 A/B，保留退款和 IAP 提示 |
| **环境/模板资产** | CC0 环境 App $2.99–4.99 或 ¥12–28；WhiteGlass/图标/Story 模板用赞助或 Pro 包 | 边际成本低，但只能卖完整成品/服务，不能把第三方素材原包转售 |
| **开源赞助** | GitHub Sponsors + 爱发电，¥10/30/100 档；权益为致谢、优先支持、模板示例和企业咨询 | 核心工具保持 MIT/Apache 以收星和拿开源加分；报告口径个人 GitHub Sponsors 0 平台费、爱发电综合约 6%，启用前复核 |
| **内容频道** | B 站 + YouTube 开发日志、实测、公开收入复盘；充电/商单/线索，YouTube 面向全球赛与 2027 海外上市 | 播放分成不应高估；更重要的是获客、信任和参赛素材复用 |
| **B2B 方案** | 空间字幕/无障碍 ¥8–15 万方案包；MR 品牌/文旅 ¥3–10 万；Neon LBE ¥20–50 万；具身遥操作按试点报价 | 这些是市场锚点而非已获订单。先做一个免费/低价试点换授权案例，再签范围、验收、隐私和售后条款 |

**分成与结算不要写死**：公开文档未给固定分成比例；第三方 70/30 只能作为规划假设，以签署协议和首月结算单为准。月报次月 15 日前、达到未公开门槛后每月 20 日自动付款。中国区个人由 PICO 代扣个税，海外收入有 10% 新加坡预提税及可能的协定优惠。

### 4.5 15 天作战表（2026-12-04 → 12-19）

| 时间 | 必须完成 | 不做 |
| --- | --- | --- |
| 12/04–12/05 | 本人启动双区账号/个人组织与收款资料；确认 COI；锁定 GazeDrop + NetSight 主攻和 HoloVoice 梯队；向官方确认 Neon 赛道、国区 IAP、金陀螺补报；修复 chiaki 下载源 | 不开新旗舰；不提交真实工作数据；不代签协议 |
| 12/06–12/08 | 发布 VibeLab Starter；GazeDrop 单应用仓与 Vibe Lab 首次云打包；统一素材、许可台账、隐私政策和测试账号；约线下调试 | 不追求八件作品同时云打包 |
| 12/09–12/12 | 主攻核心闭环、WhiteGlass/交互评审、眼动/手柄降级、零后端 Demo；跑首轮 30 分钟 soak 和性能/热报告；轻量创意件最多一个 | 不在最后一周重做架构，除非门禁证明必须重构 |
| 12/13–12/15 | 冻结功能；拍 <3 分钟真实实录、B 站/英文切片；锁 Commit、Release APK 和 SHA；测试渠道种子用户验收；Story/开箱素材同步生产 | 不用概念片冒充实录，不临时加入未测模型 |
| 12/16–12/17 | RC 冻结；重跑构建、许可、隐私、UI、30 分钟、安装/启动/退出、多窗、素材六套门禁；准备路演和故障备份 | 不再加需求；发现阻断问题就砍功能保闭环 |
| 12/18 | 只修阻断；备份仓库、APK、视频、海报、Commit ID、Deploy Key 和表单；提前提交 | 不把最后一天当首次云打包日 |
| 12/19 09:00 前 | 本人检查回执并提交；保存截图与回执；随后转入 12/26 路演、2027-01-04 开箱和 2027-02-01 全球赛准备 | 不在无回执情况下宣称已上架或已参赛 |

---

## 5. 比赛与参赛建议

| 比赛 / 活动 | 截止与奖励（取证口径） | 推荐投递 | 主编建议 |
| --- | --- | --- | --- |
| **PICO Space Program 2026 中国区** | **2026-12-19 09:00（UTC+8）**；池 ¥462,400+；最佳 Spatial 2 组各 ¥60,000 + Space Pro；Unity/OpenXR 最佳各 ¥20,000 + 设备；优秀/创意各 ¥10,000；12/26 北京决赛 | GazeDrop、NetSight 主攻；HoloVoice 梯队；轻量眼动 MR 冲创意 | 允许同队多作品，但质量优先。GitHub + 完整 Commit、30 分钟、真实实录、多窗口和 Vibe Lab 发布义务缺一不可 |
| **Build with AI – PICO Space Program（Devpost）** | **2027-02-01 12:00 PT**；$50,000 / 32 奖；Android 头奖 $10,000；Frontier Models/Agentic Workflow 等专项；模拟器可评审 | HoloVoice → Frontier Models；Agent Deck/GazeDrop/kit → Agentic Workflow；NetSight → Mobile Port；英文社媒 → Most Viral | 中国大陆不是合格代表地区；团队代表、ByteDance/PICO 关联员工及亲属现金奖限制和本人 COI 先核。未解决资格就定位英文作品集，不虚构代表 |
| **第十一届金陀螺奖** | 报名 **2026-12-06**；行业背书 | Neon 新游、NetSight 技术创新、HoloVoice AI 3D | 立即邮件确认补报/延期；用现成材料，低成本尝试，不为它重做作品 |
| **Space Pro 花样开箱第 1 期** | 投稿 **2027-01-04 12:00**；报告口径 ¥100 保底 + ¥200 加精 + 四平台阶梯，官方示例最高 ¥6800 | ≥3 分钟「整活开箱 + 多作品真实演示 + 家人/室友反应」 | 一支主片同时服务活动、Vibe Lab、商店和路演；先复核官方帖、指定版块、标签与表单 |
| **BBS 月度社区帖子激励** | 每月 1–7 日申报；报告口径 ¥10 保底/稿（月限 2）+ 四平台 30 日播放阶梯 ¥30–5000/平台 | 串流诊断、开发日志、UI 重构、字幕/面捕教程 | 建数据台账和原始截图，不把保底当月薪；金额与规则以当月官方帖为准 |
| **PICO 视频创作者计划 / PICO×DeoVR** | 长期或按届；资金/设备/流量/发行，DeoVR 往届有现金奖 | Story 互动剧、山海经、雨廊/云鲸、Neon VR180 宣传片 | 先做 3–5 部高质量样片与统一母版；机构开票、内容版权和 8K/时长要求逐届核验 |
| **Meta VR Start 2027（备战）** | 2026 届已截止；2026 届 $1M、Web 栈占 34.6% | Neon、WebSpatial 小游戏 | WebXR 是一等公民，与中国区 SDK 赛道互补；现在做 Quest hands-only 兼容和英文页 |
| **Qualcomm XR 创新应用挑战赛 / 火山杯等** | 届次与奖金待核 | NPU 深度、端侧 ASR、多 Agent 编排 | 只投主题高度匹配的现成作品，不为每个比赛另起一套代码 |

### 参赛作品的统一交付包

1. 公开 GitHub 或按规则配置只读 Deploy Key；完整 Commit ID、Release APK、SHA-256、构建说明和许可证。
2. 真实实录 <3 分钟，前 10 秒展示核心高光；另备 30 秒竖切和英文旁白/字幕。
3. 同一 Commit 的 30 分钟 soak、帧时间/热/内存报告、安装/退出/异常恢复记录。
4. 1024 分层图标、2560×1440 与 1024×1024 海报、详情图、隐私政策、测试账号、运动/无障碍说明。
5. 零后端 Demo、假数据模式和离线兜底；评委没有你的 Mac、NAS、手机或企业账号也能体验。
6. 一页「为什么只有 Space Pro 能做」：眼动、26 关节手、Mesh/dToF、端侧 NPU、DP/UVC、Agent CLI 至少真实使用一项，不为标签而调用。
7. 开源二次开发说明、插件接口和素材致谢；开源加分是差异化，不把私有凭据和公司材料带进仓库。

---

## 6. 素材来源短名单

### 6.1 首选来源

| 类型 | 来源与许可 | 最适合 | 使用提醒 |
| --- | --- | --- | --- |
| 写实模型/HDRI/PBR | [Poly Haven](https://polyhaven.com/)，**CC0**；模型 glTF/Blend/FBX/USD，API 免 key | 空间环境、光照、写实道具 | 记录 slug、版本和 SHA；优先 1k/2k 与 KTX2 |
| 模块化低模 | [Kenney](https://kenney.nl/assets)，**CC0**；Coaster Kit 已核 183 个 GLB 轨道段 | Neon、城堡、城市、自然、UI 音 | 可直接进公开仓与成品；仍保留来源台账 |
| PBR 材质 | [ambientCG](https://ambientcg.com/)，**CC0** | 地面、墙面、桌面、环境 | 用 1K/2K 起步，避免 8K 纹理打爆内存 |
| 风格化套件 | [Quaternius](https://quaternius.com/)，新站许可允许商用免署名；部分经典页仍标 CC0 | 赛博城、太空、角色原型 | **按下载页逐包记录**；新许可禁止把素材本身作为资产包再分发 |
| 单点低模 | [Poly Pizza](https://poly.pizza/)，逐模型 CC；Poly by Google 遗产常见 CC BY 3.0 | 摩天轮、道具补缺 | 必须署名；API key 不进仓库 |
| CC 模型 | [Sketchfab Downloadable](https://sketchfab.com/) / [OpenGameArt](https://opengameart.org/) | 特殊模型与 2D/音频 | 逐文件检查 CC0/BY/SA/NC/Editorial；NC 不进商业项目 |
| 音效 | [Sonniss GDC 2026](https://gdc.sonniss.com/)，License v2.0 可商用免署名；[Freesound](https://freesound.org/) 按 CC0/CC BY 过滤 | 风噪、城市、自然、太空、UI | Sonniss 禁止素材库再分发和 AI/ML 训练；Freesound 排除 CC BY-NC/Sampling+ |
| 图标 | Lucide **ISC**、Material Symbols **Apache-2.0**、Phosphor/Tabler **MIT**、game-icons **CC BY 3.0** | WhiteGlass、Android/WebSpatial、游戏道具 | 统一线宽/字重；game-icons 按格式署名；**SF Symbols 不得打包进 Android/PICO** |
| 字体 | Noto Sans SC、Orbitron，已核 **SIL OFL 1.1** | 中文正文、赛博标题 | 中文子集化；其他字体逐一核 OFL 与嵌入条款 |
| 开放街景 | Mapillary **CC BY-SA**、KartaView **ODbL**、Wikimedia 逐文件许可、自拍 360 | OpenStreetView、文化内容原型 | 署名、ShareAlike/数据库义务与隐私模糊处理；不直连未授权商业街景 |

### 6.2 开源技术底座

- **PICO 官方**：Spatial SDK Samples（WelcomeSpace/SpatialUI/SpatialMesh/SpatialML/SpatialVideo/Physics）、PICO-Intelligent-Plugins（Apache-2.0）、Unity SDK、WebSpatial（MIT）。
- **XR/图形**：google/xrblocks（Apache-2.0）、AgileLens/swan-lake-xr（MIT）、icosa-foundation/open-brush（Apache-2.0）、spark/supersplat（MIT）、google/three-live（Apache-2.0）。
- **端侧 AI**：ZipDepth（MIT）、Depth Anything V2 Small（Apache-2.0）、sherpa-onnx（Apache-2.0）、SenseVoice（MIT）、3D-Speaker/CAM++（Apache-2.0）、Argos Translate（MIT）+ opus-mt-zh-en（CC BY 4.0）。
- **传输与终端**：LocalSend（Apache-2.0）及宽松许可 Go 实现、JediTerm（Apache-2.0）、AnExplorer（Apache-2.0）。

### 6.3 资产许可红线与自动化

每个资产在 manifest 记录：**来源 URL、作者、SPDX、下载日期、SHA-256、原始许可文本、署名文本、是否允许商用/再分发/AI 训练**。CI 自动完成：

- 拦截未登记二进制、无 LICENSE、CC-BY-NC、Editorial、平台独占素材和不明网盘文件。
- 生成 `THIRD_PARTY_NOTICES` 与应用内「素材致谢」；Apache-2.0 保留 NOTICE，CC BY/SA 正确署名。
- GLB 统一经 glTF-Transform/gltfpack、KTX2 和 glTF-Validator；记录压缩前后性能。
- **DA V2 Base/Large/Giant、NLLB-200-distilled-600M 等 NC 权重不得用于商业产品；HY-MT1.5 有地域限制（不含 EU/UK/韩国）和 Notice 要求，海外默认改用可商用 Opus/Argos 包。**
- **Apple Depth Pro 自定义许可、Mixamo 中国可用性、Quaternius 原始包再分发、Sonniss AI 训练禁令，都不能靠「网上免费」推定可用。**

---

## 7. 仍待验证的问题

### P0：12 月 19 日提交前必须关闭

- [ ] 中国区 Space Program 当前官网、报名手机号、团队成员、提交表单和回执是否一致；GazeDrop/NetSight/HoloVoice 各自是否符合赛道 SDK 形态。
- [ ] Neon Coaster 的 WebXR/薄 Android 壳能否参评中国区；未得到明确答复前不把它计入三条赛道的提交数量。
- [ ] Vibe Lab 单应用仓云打包的真实成功率、审核时长、私有库 Deploy Key、Commit 锁定和在架回执；「约 24 小时」只能当官方目标。
- [ ] 同版 APK 是否真实通过 30 分钟、4–5 多窗渲染压力、眼动/手势/手柄降级、安装/退出、零后端 Demo；性能/热是否导致降频。
- [ ] Spatial SDK 6.3.4 实验 API 是否在 Manifest 声明 `pico.spatial.use_experimental_api=1`；眼/手/Mesh/Anchor 权限是否都在需要的 Full Space 模式运行。
- [ ] 素材、字体、模型、词表、音乐和开源依赖的许可台账是否干净；公开仓是否含内部主机名、路径、账号、真实聊天/文档或凭据。
- [ ] 本人及团队是否满足中国区条款、全球赛代表资格与雇主 COI；OpenLark 是否完成权属和脱敏清场。
- [ ] 金陀螺能否补报；BBS 两条现金活动的当期官方帖、指定版块、标签、表单与金额是否仍有效。

### P1：收费、全球发布或对外宣传前关闭

- [ ] 中国区 IAP/DLC 对个人开发者、游戏和工具类目的实际开放范围；IAP 文档与「中国区暂不支持」表述矛盾，必须工单确认。
- [ ] 商店实际分成、最低结算门槛、海外收款与税收居民证明流程；不得把第三方 70/30 写成官方比例。
- [ ] 中国区付费游戏的版号/发行、实名防沉迷、UGC 内容检测和广告限制如何适用于各作品；个人免费创意版与商业游戏分开决策。
- [ ] 付费应用的 Entitlement Check、退款标注和购买确认是否有效；内购/DLC/捆绑包不支持自动退款要在支付前显著告知。
- [ ] HY-MT 地域与 Notice、翻译准确率、ASR CER/WER、DOA 多人重叠语音、DHH 用户真实场景是否达标；海外默认模型是否完全可商用。
- [ ] SM8850P 上 ZipDepth/DA V2 Small 的 NPU 后端、P50/P95、深度率、warp、闪烁、热与功耗是否达到宣称；没有数据就不写「90Hz 实时 AI」。
- [ ] Story Studio 模板发布权限、互动分支实际能力、创作点价格与失败返还；Avatar 是否有付费/分成，轻世界有偿 UGC 是否已开放。
- [ ] 全球商店各区域隐私政策、内容分级、模型分发和摄像头/麦克风权限是否满足当地规则。

### P2：硬件、生态和长期产品假设

- [ ] 官坞正式售价、发货时间、DP 版本/DSC/供电；当前 HDMI 输入 4K30 EDID 画像是否会随固件改变；DP-PCVR 众测与零售机功能边界。
- [ ] 6GHz 地区法规、Wi-Fi 7/MLO 实链、300/600/1000Mbps 各编码档的延迟/尖峰/热；第三方 1950Mbps 解限工具的条款与安全风险。
- [ ] 原始相机、DP_IN/UVC HAL、第三方常驻 widget、系统多用户、CATEGORY_HOME、逐应用性能旋钮在 PICO OS 6 的真实开放程度。
- [ ] VRCFT 模块来源、签名、维护和面捕效果；快速转头拖影、低光透视、白场 MURA/烧屏报告是否为个体/固件问题。
- [ ] PICO OS 6 计算单元本地运行 Claude/Codex 的 exec、seccomp、16KB、后台冻结和麦克风限制；不可行就坚持 Mac/PC host bridge。
- [ ] Vibe Lab Star 与搜索/推荐关系、后台曝光数据、Story 做同款与模板推荐机制；不要假定收星必然带来收入。
- [ ] AVP/PICO 早期付费榜能否转化为持续销量；以 30/60/90 日留存、退款、评分和支持成本复盘，而不是只看首周下载。

---

## 8. 最终执行原则

**先用一个作品证明团队能稳定交付，再用工具链复制这种交付能力。** 每个作品都必须回答四个问题：没有宣传视频，核心功能是否仍真实可用？没有你的电脑和账号，评委是否能体验？没有眼动或手柄，是否仍有可理解的降级路径？没有获奖，这次投入是否仍留下可上架、可复用、可获客或可售卖的资产？答不上来，就缩小范围、推翻交互或重构，而不是继续堆功能。
