# 社交与协作 · 选题发散 10 案

> 批次：idea-tournament 工作流 `social` 任务产出（12 个领域并行发散，总评审统一七维打分并选前 8 落 SPEC）
> 日期：2026-12-05
> 领域：社交与协作——空间白板协作、异地同看、远程协助、空间名片、剪贴板/文件隔空传递（GazeDrop 已覆盖 1:1 凝视投递）、会议助手。
> 证据底座：
> - 上一轮同域长稿 [`../../research/claude-brainstorm/social-comm.md`](../../research/claude-brainstorm/social-comm.md)（24 案详案与候选表、公开依据，下称「上轮社交稿」）；
> - [`../../clones/RANKING.md`](../../clones/RANKING.md)（七维加权模型 D/G/F/E/X/L/P 与已评分队列，本稿取舍按同一模型自检）；
> - [`../../handoff/MATURE_APPS_CATALOG.md`](../../handoff/MATURE_APPS_CATALOG.md)（2026-12-04 成熟应用清单、商店条目与 OS 6 兼容证据）；
> - [`../../IP_RENAME_MAP.md`](../../IP_RENAME_MAP.md)、[`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)；
> - 仓内已有应用与组件：`gazedrop-xr`（凝视投递协议 `:9499`、mDNS + 6 位配对码 + WS/TLS + SHA-256 + 24 小时收件箱）、`holovoice-xr`（端侧字幕、CAM++ 声纹说话人分离、字幕 WS/SSE `:9488`、说话人空间定位）、`laser-party-xr`（一人戴头显 + 手机扫码 PWA 嘉宾 + 单 Go 二进制房间中继 + 4 位房间码，MIT，已真机/真浏览器验证）、`focusspace-xr`（番茄钟/呼吸/CC0 声景/木鱼）、`netsight-mr`（`netdeck-bridge :9477` 配对/审计桥框架）、`photospace-xr` 与 `openstereo-xr`（空间照片与立体播放内核）、`slidespace-xr`（空间课件播放）；
> - 本机素材库 `pico-asset-library/CATALOG.md`（23,791 条台账、76,670 个文件，CC0 家族占 97.2%）。
>
> 证据标记：**【仓内】** 本仓库或本机已有代码/文档/实测记录；**【官方】** PICO 或厂商公开口径；**【开源】** 公开开源项目的通用事实（许可证以各仓库当前 LICENSE 为准，本稿未逐个复核）；**【市场】** 仓内既有商店调研与评论语料（RANKING、MATURE_APPS_CATALOG、上轮社交稿）；**【推测】** 我们的设计判断或待真机验证项，不写成事实。
>
> 联网说明：本稿写作时，并行工作流共享的 WebSearch 额度已被其他任务耗尽，仅完成一组 VR 协作应用检索（结果见文末「依据」），未逐页核验 2026-12 最新商店状态与各开源仓库当前许可证；市场判断主要沿用仓内 2026-12-04 前后的调研，各案待补证项已在第 12 节列出。
>
> 格式：每个点子按本批统一卡片写——名称、对标、核心功能（5 条）、为什么 PICO 上缺、眼手输入怎么做、可复用开源件与 CC0 素材、工期（S ≤ 3 天 / M 约 1–2 周 / L > 2 周）、12 月 19 日赛期节点前能否出可演示 MVP；并附「与仓内现有件的边界」和「建议仓库名」供总评审去重。

---

## 0. 领域洞察：社交协作的空位是「小房间 + 轻嘉宾」，不是第二个 VRChat

1. **PICO Space Pro 的商店结构里，多人协作是最明显的空位之一。** MATURE_APPS_CATALOG 的 Day-1 首批十款覆盖播放器、浏览器、串流、创作、组网、终端、文件管理，没有一款多人协作/社交工具【仓内】。全球商店可装 VRChat、Rec Room、Gravity Sketch、Open Brush，但它们要么是游戏/社交平台，要么是单人创作；海外 VR 协作套件（Spatial、MeetinVR、Horizon Workrooms、Glue、Engage 等）主战场是 Quest/PCVR 与团队订阅，国区 PICO 账号、PICO OS 6 原生 Spatial Compose 形态与中文本地化都不成立【市场 + 待补证】。国区商店里能查到的「协作」相关应用多为 2D 平板窗口或单人绘画（Open Brush/MultiBrush 类），没有原生空间共编。
2. **「做一个 VR 社交平台」是 L 级陷阱，12-19 窗口必死。** 头像系统、实时语音、公网服务器、账号体系、内容审核、反作弊每一项都是数周工程量。本批 10 案统一走「**小房间、轻协议、非头显嘉宾**」路线：2–8 人、4 位房间码 + QR、局域网或单个 Go 中继、手机/桌面浏览器零安装 PWA 加入。这套架构不是设想——`laser-party-xr` 已经用 MIT 代码在仓内跑通「头显主机 + 手机扫码 PWA + Go 房间中继 + 一次性房间令牌」，`gazedrop-xr` 跑通了「mDNS 发现 + 配对码仪式 + 加密传输 + 校验回执」【仓内】。
3. **仓内已有四块社交基础设施，本批不需要重造底座。** ① GazeDrop 的配对与文件传输协议；② LaserParty 的房间中继 + 手机 PWA + 房间码/QR；③ HoloVoice 的说话人分离与字幕事件流；④ NetSight 的 Go bridge 配对/作用域/审计模式。建议中选的多个条目共享一个自研轻量 **`social-link` 房间底座**（房间码、QR 令牌、成员 presence、CRDT/操作通道、可选 WebRTC 语音钩子），各 App 只做自己的空间界面与领域逻辑。这与 mac-extend 批次提议的 `macbridge` 是同一套「一个桥 + 多个面板」组织法。
4. **眼手一等输入在社交场景不是合规要求，而是场景本身。** 协作时用户的手往往在忙别的：装修同看时在摆家具、远程协助时在动手维修、会议主持时在翻资料、聚图墙策展时可能端着手机。所以「注视即指向、捏合即确认、dwell 可免手」必须是默认路径；每个案子都保留手柄射线与物理键鼠兜底，不出现「没有手柄/不会手势就进不了房间」。
5. **需求最硬的三个品类都不是 VR 原生发明，而是已被验证的 2D/手机行为。** 白板与文档协作（Miro、飞书白板、腾讯会议白板的高频使用）、活动收图（婚礼/聚会照片收集是中国家庭与活动的刚需）、线上自习陪伴（番茄 ToDo 自习室、Forest 好友、B站学习直播，考研考公毕设人群以亿小时计）。VR 侧的远程协助（Dynamics 365 Remote Assist、Vuforia Chalk）与空间会议（MeetinVR、Spatial）证明企业付费意愿，但 PICO 上没有对应交付【市场 + 公开常识，评分语料待 SPEC 阶段按 RANKING 标准补】。
6. **与上轮社交稿的分工。** 上轮 `social-comm.md` 的 24 案偏「大愿景 + 长方案」（DockPortal HDMI 会议透镜、飞书圆桌、Meeting Strata 会议档案馆、MindMesh 意图通信、GazeStage 直播同框、PeelBoard 真实白板数字化等）。本批按新工作流的卡片格式，重发 10 个**更小、更确定、两周可演示**的切片；对同一概念只取不同切面并在边界里写明关系，不重复立项。
7. **合规与安全是社交类目的前置设计。** 多人语音、影像、名片、聊天数据都涉及他人：所有交换/连麦/拍摄必须有房间声明与显式同意门，录音/拍摄有可见状态；OpenLark/飞书相关能力一律只读优先，写操作走 dry-run + 凝视/捏合授权 + 审计（沿用仓内既有红线）；12-19 演示全部使用自建测试房间、测试身份与 CC0/公有领域素材，不触碰真实企业会议、真实家人设备与真实联系人数据。所有产品名均为原创候选，正式发布前过 [`../../IP_RENAME_MAP.md`](../../IP_RENAME_MAP.md) 的商标与商店重名检查；对标产品名只作研究引用，不进产品文案。

**组合判断**：10 案不是 10 个互不相干的 App，而是一套「空间社交房间」套件的不同切面，建议总评审优先考虑四个 12-19 确定性最高的切片——**#1 AirBoard（白板共编，套件底座）、#2 CardDrop（空间名片，S 级传播弹）、#3 EventWall（活动聚图，现场可让评委参与）、#4 TalkBalance（发言天平，最省工程且挂靠 HoloVoice）**；#5 StudyRoom 需求最硬、#7 GuideLens 创新上限最高但有相机权限尖峰，作为第二梯队；#6/#8/#9/#10 是同一底座上的垂直房间。若前 8 名 SPEC 名额有限，建议 #1 与 #3 至少各占一席（一个代表协作深度、一个代表现场传播与架构复用）。

---

## 点子 1 · AirBoard 眼墨白板：眼手即笔的多人空间共编白板

- **对标**：Miro / FigJam / 飞书白板 / 腾讯会议白板 / Microsoft Whiteboard（成熟 2D 协作白板品类）；VR 侧 Spatial、MeetinVR、Horizon Workrooms 的白板功能，以及 Open Brush（空间绘画，仓内 MATURE_APPS_CATALOG 收录其 PICO 包，但为单人创作）；开源参考 Excalidraw（MIT，手绘风白板渲染）、Yjs（MIT，CRDT）；tldraw 仅作交互参考，许可证以其仓库当前条款为准。
- **核心功能（5 条）**：
  1. **无限空间画布**：一块可平移/缩放的大画布，支持「悬浮白板」与「MR 钉墙」两种摆放（后者把板锚在真实墙面，复用仓内 tracing-table 的平面锚定经验）。工具含钢笔（多档粗细与颜色）、荧光笔、便利贴、形状/箭头、橡皮擦、激光指示；笔迹以矢量路径存储与渲染，可导出 SVG/PNG。
  2. **眼手绘画**：注视落点显示笔刷环，捏合/手部追踪起笔，捏合保持移动运笔、松开收笔；支持「注视工具磁贴 → 捏合切换」与高频工具 dwell 切换；笔迹做 One-Euro 滤波抑制手部抖动【开源算法，上轮社交稿已列该积木】。
  3. **多人共编与 gaze 光标**：Yjs CRDT 同步笔画、便签、形状与撤销历史；每个参与者有专属颜色的空间光标，实时显示他人注视点与正在落笔的位置；支持 2–8 人，房间码 + QR 加入；CRDT 更新走 Go 中继的 WebSocket 二进制帧，中继架构直接同构 `laser-party-xr/relay`。
  4. **零安装网页嘉宾**：手机/桌面浏览器打开 QR 链接即入同一块板，提供精简工具（笔、便签、文字、光标），无需账号；房主可 gaze 授予「可编辑/仅观看」权限；网页端与头显端操作同一 CRDT 文档。
  5. **模板与板的生命周期**：内置头脑风暴、亲和图、会议纪要、架构图四套模板；版本快照与历史回退；一键导出 PNG/SVG 与 `.airboard.json`（CRDT 快照）；可经 GazeDrop 发给队友或存入 SpatialFiles；P1 经 OpenLark 把压平画布写回飞书文档/评论（dry-run + 显式授权 + 审计）。
- **为什么 PICO 上缺**：PICO 国区没有原生多人空间白板。现有创作应用是单人空间绘画（Open Brush、MultiBrush 类），没有 CRDT 共编、没有网页嘉宾、没有白板对象模型（便签/形状/模板/导出）；海外 VR 协作套件在国区的账号、可得性、中文与订阅模式都不成立。2D 白板在头显里只能作为普通平板窗口，缺少空间画布、互见 gaze 光标与 MR 钉墙这些空间价值。
- **眼手输入怎么做**：本件的主交互就是眼手绘画与工具操作，不依赖手柄。首次引导是一块 30 秒可交互练习板（画一条线、贴一张便签、与一个模拟光标对画），完成给音效与证书式反馈；手部追踪失败时自动提示手柄射线/物理鼠标兜底，任何功能都有非手势路径。
- **可复用的开源件与 CC0 素材**：Yjs（MIT）+ 自研 WS 中继（不引 y-websocket 服务端也可，协议自研）；Excalidraw（MIT）仅参考其手绘渲染与元素模型，MVP 用 Compose Canvas / three.js 自绘矢量笔迹以控制包体与许可；图标用素材库 `fonts-icons/icons/` 的 Lucide（ISC，`pen-tool`/`sticky-note`/`eraser`/`shapes`/`mouse-pointer-2`）与 Phosphor（MIT）；工具面板与磁贴用 `kenney/ui-pack/`（CC0，870 PNG + 434 SVG）；落笔/切换/完成音用 `kenney/interface-sounds/`（CC0，100 OGG）；不引入任何 GPL/CC-NC 代码。
- **工期**：**M**。画布内核（路径模型、渲染、撤销、导出）4 天；眼手输入与空间画布 3 天；Go 房间中继 + presence/光标 2 天；手机 PWA 精简端 3 天；模板、引导、音效触觉、空错态 2 天；双端真机联调 2 天。
- **12-19 前能否 MVP**：**能**。MVP 切片：1 台 PICO + 1 个桌面/手机浏览器（或两台 PICO）同板共画，gaze 光标互见，笔/便签/橡皮/撤销可用，4 位房间码 + QR 入房，导出 PNG。路演脚本：评委用手机扫码当嘉宾，与戴头显的作者同画一张系统架构图，光标与笔迹实时同步，散场导出 PNG。主要风险：Spatial SDK 空间墨水与自定义矢量画布的取舍——MVP 优先用 Spatial Compose 面板内 Canvas/three.js 保证可控，MR 钉墙与空间墨水列 P1；手部绘画精度需真机调参。
- **与仓内现有件的边界**：与上轮社交稿 Top 9 PeelBoard（真实白板笔迹识别数字化、远程墨水深度粘回真实板面）和候选「飞书空间画布」（飞书文档/表格 CRDT 共编并写回）是不同切片：AirBoard 是**从零的原生共编白板工具**，不做真实板面识别、不绑定飞书，未来可作为 PeelBoard 的数字板层与飞书画布的 PICO 端。与 productivity 批次可能出现的「个人笔记/思维导图」区别：AirBoard 的第一性是多人房间与 presence。与 `slidespace-xr` 区别：SlideSpace 是单向演示播放，AirBoard 是双向共编。
- **建议仓库名**：`airboard-xr`（PICO App + Go 中继 + phone PWA，代码 MIT/Apache-2.0）。

---

## 点子 2 · CardDrop 空间名片：对视交换的 3D 名片与名片墙

- **对标**：名片全能王/CamCard（扫描管理）、微信/飞书个人名片、LinkedIn 资料页；线下纸质名片与展会交换；VRChat/Rec Room/Spatial 的平台内 profile（绑定各自账号、不能跨平台给外人）；上轮社交稿候选「对视星图 Gaze Network」（千人会场 + 共同上下文）——本案是其最小确定内核。
- **核心功能（5 条）**：
  1. **名片编辑器**：制作一张液态玻璃 3D 名片——正面为原创 CC0 低多边形头像或用户自选空间照片、昵称、角色、一句话介绍；背面为二维码、链接与可选 10 秒语音介绍；提供三套同心圆角模板，中文优先，行内标签不截断。
  2. **三种交换路径**：① 两台 PICO 近距离「凝视对方名片信标 → 捏合交换」，走 mDNS 发现 + 6 位配对码与符号核对（复用 GazeDrop 的配对仪式与安全模型）；② 一方出示大尺寸二维码，另一方用头显相机或手机扫码（码内容为一次性房间令牌 + 名片 JSON）；③ 生成名片网页链接，手机打开为 3D 名片页（model-viewer），可保存 vCard 与通讯录。
  3. **收件箱与名片墙**：收到的名片以卡片飞入动效进入「名片室」，可钉在真实墙面/桌面形成收藏墙；gaze 浏览、捏合翻开详情；支持标签、备注、重复合并。
  4. **活动名片包**：创建活动（黑客松、meetup、答辩、赛事），活动码下交换的名片汇入活动列表/星图，房主可导出 CSV 与 vCard；导出文件不含任何自动采集的他人隐私字段，由用户自行管理。
  5. **跟进提醒**：给名片添加「3 天后发资料」「下周约 demo」等本地提醒（AlarmManager + 通知）；可选连接 OpenLark 人员资料做只读补充（`search_people` 类能力，需用户显式连接自己的账号；12-19 演示一律用模拟身份与测试群，不碰真实企业目录）。
- **为什么 PICO 上缺**：用户本人在 12 月就要密集参加 PICO Space Program、金陀螺与校园答辩/社区活动，名片交换是真实高频瞬间；PICO 商店没有原生名片工具，VR 社交的资料卡绑定平台账号，无法给没戴头显的人或跨平台交换；纸质名片在 MR 场景没有空间化承接，会后也没有沉淀。
- **眼手输入怎么做**：编辑、选模板、出示二维码、交换确认、翻名片墙全部 gaze + 捏合；交换仪式设计为「看向对方信标约 1 秒 → 双方视野同时亮起同一组四符号印记 → 捏合确认」，配合 CC0 音效与手柄触觉；二维码出示页是 2 米可读的大高对比卡，扫码动作由对方设备完成，本端只需 gaze 点「出示」。
- **可复用的开源件与 CC0 素材**：头像用 `quaternius/universal-base-characters/`（CC0，18 个绑定基础角色，可换配色）或首字母液态玻璃色块；二维码用 ZXing（Apache-2.0）；网页 3D 名片用 Google model-viewer（Apache-2.0）或 three.js（MIT）；图标 Lucide `contact`/`qr-code`/`id-card`/`bell`（ISC）、Phosphor（MIT）；卡片图形用 `kenney/ui-pack/`（CC0）；交换成功音用 `audio/freesound/gentle-notification/`（CC0 钟声/stinger）与 `kenney/interface-sounds/`（CC0）。
- **工期**：**S**。名片模型与编辑 UI 3 天；交换协议（复用 GazeDrop 配对模式）2 天；二维码 + 手机名片页 2 天；名片墙/收件箱/导出 2 天；活动包与提醒 1–2 天；引导、空状态、错误态、音效 1 天。
- **12-19 前能否 MVP**：**确定能**。MVP 覆盖「编辑（3 模板 + 头像/文字/链接/语音可选）→ 两台头显凝视交换或头显出示二维码 + 手机扫码 → 名片墙浏览 → 导出 vCard/CSV」。路演可在评审现场与其他 agent/同伴用测试身份真实交换。主要风险是头显相机扫码能力与权限（待真机）；降级路径为「6 位码手动输入 + 手机网页名片」，保证主流程不被扫码卡住。
- **与仓内现有件的边界**：GazeDrop 传任意文件、是配对后 1:1 带校验的私密传输；CardDrop 传的是**结构化身份**，自带名片模型、收藏墙与活动包，两者共享配对设计但不共用 App。与点子 10 MeetMap 是「交换瞬间」与「长期关系沉淀」的前后段；与上轮 Gaze Network 的区别是不做千人会场共同上下文与 Agent 胶囊，只把名片这一个确定动作做透。
- **建议仓库名**：`carddrop-xr`（候选中文名「名片匣」；正式名发布前过 IP_RENAME_MAP 与商店重名检查，注意与 GazeDrop 系列命名区隔）。

---

## 点子 3 · EventWall 聚图墙：一场活动的 N:1 照片收集与空间策展墙

- **对标**：婚礼/活动照片收集（婚礼纪、微信群相册、Google Photos 共享相册、美篇）、活动照片上墙 SaaS 与弹幕互动（Slido 类）；仓内 `laser-party-xr` 的「手机扫码 PWA + Go 中继房间」是已在真机/浏览器验证的同构架构；GazeDrop 的文件传输与校验。
- **核心功能（5 条）**：
  1. **建房间**：房主创建聚图房间，得到 4 位房间码（去除易混字符 I/O/0/1）与 QR（URL 内一次性房间令牌 + 每成员随机 token，沿用 LaserParty 规则）；填写活动名、日期与收集说明；头显内生成一面立体照片墙（按时间与贡献者排列的卡片网格，支持墙式/瀑布两种布局）。
  2. **宾客零安装上传**：手机扫 QR 打开 PWA，多选照片/视频、自动压缩、填昵称后上传到 Go 中继；无需账号；PICO 用户也可从系统相册分享到 EventWall，或用 GazeDrop 式凝视投递到房间（协议简化兼容）。
  3. **空间策展**：头显内 gaze 浏览照片墙，缩略图懒加载、注视放大、捏合打开大图/视频；房主可精选、取消精选、删除（仅房主，二次确认 + 撤销）、贴标签；新照片到达时卡片以动效飞入并伴随轻提示音。
  4. **合集产出**：一键把精选打包 ZIP（中继端打包或头显导出）；生成只读共享相册网页（瀑布流 + 下载）；精选可送入 `photospace-xr` 做 MR 相框/空间照片，或经 GazeDrop 发给组织者。
  5. **现场互动（P1）**：宾客手机端发表情/短句弹幕，表情以空间粒子浮在墙前；「最佳照片」投票（每人一票，头显与手机均可投），结果在墙顶公布；MVP 先做上传与策展，互动列二期。
- **为什么 PICO 上缺**：GazeDrop 解决「我把文件传给你」的 1:1 可信投递；真实聚会（婚礼、生日、社团活动、黑客松、赛事路演）的需求是 N:1 收集——几十位宾客把照片汇到同一面墙，房主戴头显像逛展览一样策展。手机群相册没有空间策展与大屏感，商业照片上墙 SaaS 是 2D 大屏且按场收费；PICO 商店没有这类工具。
- **眼手输入怎么做**：房主策展全程眼手——注视放大、捏合精选/打开、凝视翻页、dwell 连续浏览；删除类危险动作必须二次凝视确认并提供撤销；头显端不依赖手柄。宾客侧是手机触控，不属于头显眼手范畴。
- **可复用的开源件与 CC0 素材**：中继、房间码、QR 令牌、PWA 骨架直接参考/复用 `laser-party-xr` 的 MIT 代码（保留其 LICENSE 与 NOTICE）；缩略图用 Go 标准图像库或 `disintegration/imaging`（MIT）；墙框与卡片用 `kenney/ui-pack/`（CC0）；卡片飞入/到达音用 `kenney/interface-sounds/` 与 `audio/freesound/gentle-notification/`（CC0）；图标 Lucide `images`/`upload`/`heart`/`download`/`vote`（ISC）；演示图片用美国国家公园管理局公有领域照片（GazeDrop 演示已用同类 NPS 素材）或素材库无人物 CC0 图，不使用任何第三方活动照片。
- **工期**：**S-M**。Go 房间中继 + 上传/缩略图/打包 3 天（改 LaserParty 中继）；手机上传 PWA 2–3 天；头显照片墙/大图/策展 4 天；共享相册页与导出 2 天；动效、音效、空错态与联调 2 天。
- **12-19 前能否 MVP**：**能，且现场参与感最强**。MVP 演示一个 8–12 人小房间：评审/同伴用手机扫码各传 1–2 张图（或用预置 CC0 图模拟批量到达），头显墙实时长出卡片，房主 gaze 精选 3 张，导出 ZIP 与只读相册链接。架构已在 LaserParty 验证，工程风险低。待验证项：大视频上传与首帧缩略图（MVP 只收照片，视频列 P1）；公网中继的存储与内容审核（MVP 中继跑在 Mac/头显同局域网，公网部署列赛后）。
- **与仓内现有件的边界**：明确不重复 GazeDrop——GazeDrop 是配对后 1:1、核对码 + SHA-256 的私密传输；EventWall 是 QR 开放加入的 N:1 活动收集，内容房间内可见、房主管理。与 PhotoSpace 是「收集前端」与「个人相册/相框引擎」的衔接。与 creator 批次可能出现的「社区内容聚合」区别：EventWall 是单场活动的临时房间，不是内容平台。
- **建议仓库名**：`eventwall-xr`。

---

## 点子 4 · TalkBalance 发言天平：挂在席位周围的会议发言均衡与计时主持台

- **对标**：会议计时与发言统计工具（各类 meeting timer、议事规则计时）、飞书/腾讯会议的参会时长统计、Otter/飞书妙记的说话人分离；VR 会议产品（MeetinVR、Spatial）的席位与发言可视化，但未见发言均衡仪表；仓内 `holovoice-xr` 的 CAM++ 声纹分离与字幕事件流。
- **核心功能（5 条）**：
  1. **席位登记**：会议开始在空间摆 2–8 个席位环（围真实桌子时可把环锚在座位上方，MVP 用弧形席位面板）；每席绑定参与者（gaze 选昵称/颜色/CC0 头像，或映射 HoloVoice 已 enroll 的声纹）；提供「当前发言人」手动捏合切换作为无 AI 兜底。
  2. **实时发言天平**：订阅 HoloVoice `:9488` 的说话人/字幕事件，席位环随本人累计发言时长填充，配合 HRTF 空间方位提示当前发言者（复用 HoloVoice 说话人位置思路）；墙顶显示总时长与每人占比条，gaze 某席展开时长/轮次。
  3. **规则化私密提醒**：可设「每人 3 分钟」「讨论 20 分钟」「最少发言占比 15%」等规则；到阈值时仅主持人视野内的席位环泛起温和琥珀光 + 轻铃 + （有手柄时）触觉，不打断会议、不向其他参会者弹提示。
  4. **主持人控制台**：大磁贴「开始/暂停/结束」「下一位」「加时 1 分钟」「标记跑题」，全部 gaze + 捏合；会议中可随时调出天平仪表；操作有明确状态回显与音效。
  5. **会后报告**：导出 Markdown/JSON 发言报告（每人时长、占比、发言轮次、时间线；被打断次数列 P1，需重叠语音检测）；可经 GazeDrop/系统分享发出；P1 与上轮「Meeting Capsule」容器 schema 对齐，把报告封进会议包。
- **为什么 PICO 上缺**：会议工具的竞争都在转写、字幕、纪要、翻译（HoloVoice 已做字幕，飞书妙记已做纪要），没人做**会议过程的发言均衡与计时治理**。答辩、评审、站会、课堂讨论里「个别人讲满、其他人没机会」是真实痛点；MR 会议把人放在空间席位上，发言时长天然可以变成席位周围的空间仪表，而 PICO 商店没有这类主持工具。
- **眼手输入怎么做**：主持人戴头显时双手常在记录或操作电脑，主操作是视野下方常驻的大磁贴（≥72dp），gaze 高亮、捏合触发，高频的「下一位」支持 dwell；提醒以非打断式空间光 + 轻音出现；所有席位数据 gaze 可达，不需要摘头显找键盘。
- **可复用的开源件与 CC0 素材**：仪表与席位环用 Compose Canvas 自绘纯白液态玻璃；控件用 `kenney/ui-pack/`（CC0）；图标 Lucide `scale`/`timer`/`users`/`mic`/`hourglass`（ISC）；提醒音选 `audio/freesound/gentle-notification/` 的轻柔钟声（CC0，避免刺耳）与 `kenney/interface-sounds/`；头像用 `quaternius/universal-base-characters/`（CC0）或首字母色块；语音事件复用 HoloVoice（MIT；其 sherpa-onnx 为 Apache-2.0 栈，模型许可按 HoloVoice 台账）。
- **工期**：**S-M**。席位/仪表 UI 3 天；HoloVoice 事件接入与声纹映射 2 天（依赖其 WS 契约稳定）；计时规则与提醒 2 天；报告导出 1–2 天；手动兜底模式 + 一场真实小组会验证 2 天。
- **12-19 前能否 MVP**：**能**。MVP 以手动「当前发言人」切换 + 计时器 + 席位环 + 阈值提醒 + 报告跑通一场 4 人模拟评审；AI 自动映射作为增强，接 HoloVoice 本地字幕流演示。风险是 CAM++ 在远场/多人重叠下的分离精度与 `:9488` 事件 schema 稳定性——用文档化事件契约 + 手动兜底保证参赛演示不被模型精度卡住。
- **与仓内现有件的边界**：不做字幕/翻译（HoloVoice 领域，TalkBalance 只消费说话人事件）；不做纪要（OpenLark 妙记/上轮 Meeting Strata 方向）；它是会议**主持治理层**，可作为点子 8 MeetingDesk 的一个仪表窗，也可独立参赛（眼手主持台 + 真实会议场景，完成度容易做高）。
- **建议仓库名**：`talkbalance-xr`。

---

## 点子 5 · StudyRoom 同桌自习：和研友在同一间空间书房里同步番茄

- **对标**：番茄 ToDo / Forest（专注计时 + 好友自习室）、QQ 自习室、腾讯会议自习、Discord 学习频道、B站学习直播；VR 侧 `focusspace-xr`（本仓已有单人专注舱）、Immersed（虚拟办公屏）；上轮社交稿「沙发同席」是异地健身搭子，不覆盖学习陪伴。
- **核心功能（5 条）**：
  1. **空间自习室**：2–6 人凭房间码/QR 进入同一间 CC0 书房（Poly Haven `reading_room`/`anniversary_lounge` HDRI + 库内桌椅 GLB），每人一个 CC0 低多边形角色或更轻量的「席位光球」围坐环形桌；状态（专注/休息/离开）实时可见。
  2. **同步专注节律**：房主设定番茄时长（25/5 或自定义），全员计时器同步开始/暂停/进入休息；计时核心、呼吸动画与 CC0 声景直接复用 `focusspace-xr` 的成熟组件；休息时房间切换为远眺场景或引导 20-20-20（与 mac-extend 批次 EyeStage 的远眺组件共享）。
  3. **私有专注面板**：每个人在自己的空间开笔记/阅读器/任务面板，内容不共享；房间中央只有公共计时器与「今日全房专注时长」；gaze 看向某同桌可显示其状态并递一个鼓励。
  4. **轻社交**：捏合向同桌递「加油」图标，对方空间浮起反馈；空间气泡短句；语音列 P1（默认静音、按键说话，可选 LiveKit/WebRTC）；结束生成同桌报告卡（各自时长、连续天数、房间合影式卡片，可分享）。
  5. **手机轻量房**：没有头显的研友用手机 PWA 加入「同步计时器 + 状态 + 鼓励」轻量房（无 3D 场景），保证自习室人数不被设备门槛限制；头显端是完整空间版。
- **为什么 PICO 上缺**：中国考研、考公、毕设人群的线上自习是超长时长刚需（番茄 ToDo 自习室、Forest 好友、学习直播均为亿级使用），而 PICO 上的专注应用只有单人 FocusSpace；VR 自习的独特价值是「戴上头显隔离手机干扰 + 与朋友同桌的在场感 + 空间书房」，目前没有产品。作者本人正处于毕设 + 参赛冲刺期，这是真实自用、可长期迭代的场景。
- **眼手输入怎么做**：进房、开始专注、切换状态、递鼓励全部 gaze + 捏合；专注进行中主界面是 2 米可读的大计时器与进度环，无需持续操作；「看向同桌席位 → 捏合递鼓励」是典型眼手社交；所有磁贴 ≥60dp。
- **可复用的开源件与 CC0 素材**：环境 `polyhaven/hdri/reading_room`、`anniversary_lounge`（CC0）；家具 `polyhaven/models/WoodenChair_01`、`ArmChair_01`、`ClassicConsole_01`（CC0）；角色 `quaternius/universal-base-characters/`（CC0；MVP 建议先用席位光球，避免角色动画同步工作量）；声景复用 FocusSpace 已核许可的 CC0 音轨与 `audio/freesound/garden-birds/`（CC0）；图标 Lucide `timer`/`coffee`/`book-open`/`heart-handshake`（ISC）；音效 Kenney `interface-sounds`（CC0）；房间同步走 `social-link` 底座。
- **工期**：**M**。房间场景与席位 3 天；同步计时协议 2 天；状态/鼓励/气泡 2–3 天；报告卡 1–2 天；手机轻量 PWA 2 天；从 FocusSpace 抽取计时/声景共享组件 1–2 天；双端联调 2 天。
- **12-19 前能否 MVP**：**能**。MVP 切片：两台 PICO（或 1 台 PICO + 手机 PWA）进同一房间，同步一个番茄周期（路演提供 30 秒压缩演示模式），状态与鼓励互通，结束出报告卡。语音、角色全身动画列 P1。路演现场用两台头显或评委手机扫码即可解决「需要朋友」的冷启动。风险：多人场景的渲染性能与 presence 同步——MVP 用静态席位 + 状态光球，不做骨骼动画网络同步。
- **与仓内现有件的边界**：FocusSpace 是**单人**专注舱（计时/呼吸/木鱼/统计），StudyRoom 是**多人同步在场**层；建议把 FocusSpace 的计时、声景、报告组件抽成共享库，StudyRoom 可独立参赛，也可作为 FocusSpace 的「同桌模式」合并发布。不与 games 批次的休闲游戏重叠。
- **建议仓库名**：`studyroom-xr`（或 `focusspace-xr` 的 `room` 模式）。

---

## 点子 6 · RoomShare 同屋看房：异地家人/设计师一起在同一间 MR 房间里摆家具

- **对标**：贝壳/链家 VR 看房、Zillow Immersive、Matterport（空间扫描）、酷家乐/Planner 5D（装修设计）、IKEA Place（AR 摆家具）；Gravity Sketch（MATURE_APPS_CATALOG 收录 PICO 全球版、支持眼动/手势，但偏自由 3D 建模而非房间家具协作）；上轮社交稿未覆盖装修同看切面。
- **核心功能（5 条）**：
  1. **共享房间**：房主载入房间——MVP 用素材库 CC0 资产搭好的样板客厅（Poly Haven  lounge HDRI + ambientCG 材质 + Poly Haven/Kenney 家具 GLB）；P1 支持 PICO Scene Mesh/平面追踪扫描真实房间并共享空间锚点。
  2. **异地同看**：PICO 对 PICO，或 PICO 房主 + 手机/桌面网页嘉宾进入同一房间坐标；彼此的 gaze 光标与指向射线可见，「我在看这面墙/这件家具」实时同步。
  3. **家具摆放协作**：从 gaze 家具库选取 GLB → 捏合抓起 → 在地面/桌面移动、旋转、缩放，带地面吸附与对齐线；多人操作经 CRDT/操作锁避免同一物体冲突；支持替换材质与颜色（ambientCG 地毯、布料、瓷砖贴图）。
  4. **空间批注**：在家具/墙面钉文字便签与箭头（「沙发再往左 20 厘米」「这面墙换暖白」），批注锚定物体与坐标，全员可见；语音讨论列 P1。
  5. **方案产出**：保存布局 JSON（家具清单 + 变换 + 材质）、一键截图/录屏、生成购物清单（家具名、素材包与许可、来源链接）；经 GazeDrop 发给家人/设计师；布局可导出 GLB 进 Blender 继续精修（本机 Blender 5.3 无头管线已在仓内工具链中）。
- **为什么 PICO 上缺**：异地装修、租房、买房是中国家庭高频高客单场景（子女在外地帮父母看装修、夫妻异地选家具、设计师远程对方案）。现有工具要么是 2D 的 VR 看房/酷家乐（单人浏览、无协作批注），要么是手机 AR 摆家具（单屏、单人）；PICO 的彩色透视 + 空间锚点 + 眼手抓取天然适合「两个人在同一个房间里一起摆」，商店没有协作装修房。
- **眼手输入怎么做**：选家具（gaze 库磁贴）→ 捏合抓取 → 视线定位 → 松开落位；旋转用双手捏合或 gaze 控制环；所有物体热区 ≥60dp，远距离用头部/注视射线；手柄射线与鼠标为兜底；摆放有吸附高亮、音效与触觉确认。
- **可复用的开源件与 CC0 素材**：家具/模型全部取自素材库且许可明确——`polyhaven/models/ArmChair_01/`、`WoodenChair_01/`、`ClassicConsole_01/`、`desk_lamp_arm_01/`（CC0）、`khronos/SheenChair/`（CC0）、`quaternius/fantasy-props-megakit/`（CC0 家具道具）、`kenney/city-kit-suburban/` 与 `kenney/building-kit/`（CC0 房屋模块）；材质 `ambientcg/` 瓷砖/地毯/布料（CC0）；环境 `polyhaven/hdri/lythwood_lounge`、`anniversary_lounge`（CC0）；图标 Lucide `armchair`/`paint-roller`/`ruler`/`message-square`（ISC）；GLB 渲染用 PICO Spatial SDK 模型组件或 three.js（MIT，WebXR 路线）；音效 Kenney CC0；CREDITS 按素材库许可要求逐包留痕。
- **工期**：**M**。样板房间与 GLB 管线 3 天；抓取/移动/旋转/吸附 4 天；多人同步与操作锁 3 天；材质替换与批注 2–3 天；清单/截图/导出 1–2 天；网页嘉宾（model-viewer + 同步）3 天；多 GLB 真机性能调优 2 天。
- **12-19 前能否 MVP**：**能（样板间切片）**。MVP 交付一个 CC0 客厅 + 8–10 件家具 + 2 人同房（两台 PICO 或 PICO + 桌面浏览器）、gaze 光标、摆放 3 件家具、钉 2 条批注、导出布局 JSON + 截图 + 购物清单。真实房间扫描与跨设备锚点共享列 P1，是最早要做的技术尖峰（Scene Mesh 序列化与锚点持久化在 OS 6.3.4 的实际能力待真机验证）。
- **与仓内现有件的边界**：不做自由 3D 建模（Gravity Sketch/Open Brush 领域且已有 PICO 包）；RoomShare 做的是**房间布局与协作决策**（家具、材质、批注、清单）；平面标定/锚点代码可与 `tracespace-xr` 共用经验；与 PhotoSpace 的 MR 相框不重复。
- **建议仓库名**：`roomshare-xr`。

---

## 点子 7 · GuideLens 借眼协助：专家在网页上画圈，批注钉进助手的第一人称空间

- **对标**：Microsoft Dynamics 365 Remote Assist、PTC Vuforia Chalk、Scope AR WorkLink、TeamViewer AR 等远程协助产品；国内「懂技术的人远程指导家人/同事动手」的视频通话 + 口头描述现状；上轮社交稿候选「借眼 Spatial Ink Relay」（第一人称 MR 流 + dToF 深度反投影圈注）的两周可交付切片。
- **核心功能（5 条）**：
  1. **发起与加入**：助手在头显选任务模板（设备装机、网络排查、家具组装、维修、软件设置），生成房间码 + QR；专家用手机/桌面浏览器打开零安装协助台（复用 LaserParty PWA + Go 中继模式）。
  2. **定格帧画面（MVP 确定性路径）**：助手 gaze 大按钮或捏合拍摄当前透视/MR 帧（采集路径待真机确认，见风险）；专家在冻结帧上画箭头、圆圈、文字与序号；助手可随时捏合「刷新一帧」，MVP 不做实时视频流。
  3. **批注回贴与重锚**：专家批注经中继回传，头显端把批注渲染为空间标注；MVP 用拍摄姿态 + 注视/射线落点把批注锚到真实方向，有 dToF/平面数据时做深度钉合（复用 tracing-table 有界射线几何）；重新拍帧后明确提示「批注需重新对齐」并提供一键重锚，不假装批注仍然精确。
  4. **步骤清单协同**：专家在控制台下发分步 checklist，助手端以空间卡片显示当前步骤，gaze 逐项打勾，进度双向同步；专家可在步骤上附小图/批注。
  5. **会话留痕与隐私**：自动保存关键帧、批注与步骤状态，结束生成 Markdown 协助记录（问题、步骤、截图），可发给工单或存档；拍摄/协助全程有可见状态与房间声明，助手可随时结束并清除本次数据；语音列 P1（MVP 用文字指令 + 批注）。
- **为什么 PICO 上缺**：远程协助是 MR 最被验证的企业场景之一，但 PICO Space Pro 作为 2026-12-02 才在中国上市的新设备，商店没有第一人称远程协助应用；中文场景里远程指导仍靠视频通话 +「往左一点、黑线旁边」式口头描述，圈注无法精确落到物体上。Space Pro 的彩色透视、dToF、眼手追踪提供了硬件基础，软件空位明确。
- **眼手输入怎么做**：助手动手时双手被占用，拍照、刷新、查看批注、勾选步骤、结束会话全部是 gaze 大磁贴 + 捏合或 dwell；批注到达时用空间光 + 轻音提示，gaze 批注卡可读专家文字；专家侧是鼠标/触控。
- **可复用的开源件与 CC0 素材**：标注画布与中继自研（Go + 原生 Canvas）；图像压缩用 Android Bitmap/OkHttp（Apache-2.0）；深度钉合可选复用仓内 tracing-table 的平面/射线代码（MIT）与 OpenCV（Apache-2.0）；若 P1 引入语音用 LiveKit（Apache-2.0）或 WebRTC，MVP 不依赖；图标 Lucide `camera`/`arrow-up-right`/`circle-dashed`/`list-checks`/`phone-call`（ISC）；提示音 Kenney `interface-sounds`（CC0）。
- **工期**：**M-L**。头显采集/帧发送 3–4 天（相机权限路径是第一风险尖峰）；Go 中继房间与帧转发 2 天；专家 PWA 标注台 4 天；头显批注叠加/锚定 3–4 天；步骤清单与记录导出 2 天；双端真机联调 3 天。
- **12-19 前能否 MVP**：**紧，但能出脚本化演示切片**。MVP 不做实时视频：设计一个 3 步脚本任务（例如按清单组装一个 CC0 道具场景、或排查一台路由器/一根线序），助手拍 3–5 张定格帧，评委在手机网页上当专家画圈/箭头/下发步骤，批注回贴头显，结束导出协助记录。未验证项如实标注：PICO OS 6 第三方应用获取透视相机帧的 API 与权限形态（若相机帧不可得，降级为系统截图/`spacepro xr capture-shot` 路径 + 头显内叠加，或用 WebXR 相机路径做技术尖峰）；深度反投影精度需真机测量。
- **与仓内现有件的边界**：与上轮 Spatial Ink Relay 是同一愿景的 MVP/完整版关系（实时 MR 流 + 精确深度反投影列 P1/L）；与上轮 DockPortal（HDMI 会议源灌入）不同，GuideLens 的源是助手第一人称透视；与 mac-extend 批次 KeyBridge/AirPinch（远程操控 Mac 输入）不同，本件协助的是**物理世界任务**，不向任何设备注入输入。
- **建议仓库名**：`guidelens-xr`。

---

## 点子 8 · MeetingDesk 会议资料桌：多份文档、gaze 激光与字幕同桌的混合会议工作台

- **对标**：飞书会议/腾讯会议的共享文档与批注、Notion/Google Docs 协作、Zoom 白板；VR 会议 Spatial/MeetinVR 的共享屏幕；仓内 `slidespace-xr`（课件播放）、`holovoice-xr`（字幕）、OpenLark 文档读取能力。
- **核心功能（5 条）**：
  1. **资料上桌**：会议开始把 3–10 份资料（PDF/PPTX 导出 PDF/DOCX/图片，来自 SAF 本地、GazeDrop 收件箱或 SpatialFiles）铺成桌上资料卡；gaze 拿起一份放大为主面板，其余缩为桌边卡，多窗可在空间自由排布。
  2. **同步阅读与 gaze 激光**：主持人翻页/滚动，所有参会端（PICO + 网页嘉宾）同步页码与位置；每人有彩色 gaze 激光点，主持人可开「聚光灯跟随」；可在文档上做高亮/圈/便签，批注按页经 CRDT 同步。
  3. **议程与字幕层**：独立议程窗（项可 gaze 勾选、状态同步）与 HoloVoice 字幕窗（连 `:9488`）并排放置；字幕可锚在发言者席位附近（与点子 4 TalkBalance 的席位环共用组件）。
  4. **混合嘉宾**：远程同事用手机/桌面 PWA 加入，看到当前文档页、激光与批注；翻页需向主持人请求，主持人 gaze 授权后控制；房间码/QR 同 LaserParty 模式。
  5. **会议包**：散会一键把资料、批注、议程结果与字幕片段（按权限引用 HoloVoice/妙记）封成会议包，导出 PDF/Markdown/JSON，经 GazeDrop 分享；OpenLark 写回任务/评论走 dry-run + 授权 + 审计。
- **为什么 PICO 上缺**：SlideSpace 解决「一个人放课件」，真实会议是多份资料 + 多人批注 + 议程 + 字幕的组合；PICO 上没有把文档协作、空间多窗、混合嘉宾与字幕串在一张桌上的会议工作台。飞书/腾讯会议在头显里是 2D 窗口，没有空间激光、互见 gaze 指针与多窗排布。
- **眼手输入怎么做**：选资料、翻页、激光、批注、勾议程、排布窗口全部眼手；激光即 gaze 指向——注视文档位置就是激光点，捏合可画圈；长文本批注用物理键盘/中文 IME 兜底（P1 可接 mac-extend 批次的空间中文键盘）；热区 ≥60dp。
- **可复用的开源件与 CC0 素材**：PDF 用系统 PdfRenderer 或 PDFBox-Android（Apache-2.0）；PPTX 文本/图片提取用 Apache POI（Apache-2.0，复杂渲染要求用户先导出 PDF）；图标 Lucide `file-text`/`presentation`/`file-stack`/`highlighter`（ISC）；面板用 `kenney/ui-pack/`（CC0）；音效 Kenney CC0；字幕对接 HoloVoice（MIT）；CRDT/房间通道复用 `social-link` 底座。
- **工期**：**M**。资料导入与渲染 3 天；主面板阅读/翻页/激光 3 天；批注与同步 3 天；议程窗 + 字幕窗对接 2 天；网页嘉宾 3 天；会议包导出 2 天；联调 2 天。
- **12-19 前能否 MVP**：**能**。MVP：3 份 PDF（含一份参赛 slides 导出）+ 1 个 PICO 主持 + 1 个浏览器嘉宾，跑通同步翻页、gaze 激光、按页批注、议程勾选、字幕窗（接 HoloVoice 或模拟字幕源）、导出会议包。12-19 路演可直接用我们自己的参赛评审会做真实场景。风险：PPTX 保真（MVP 限定 PDF）；OpenLark 文档涉及第三方数据与合规，MVP 只用本地文件，OpenLark 只读集成列 P1 且用脱敏测试账号。
- **与仓内现有件的边界**：与 SlideSpace（单向课件播放 + 演讲者模式 + 路演载体）分工——MeetingDesk 是多文档双向协作桌，可把 SlideSpace 作为「全屏演讲模式」嵌入；与 AirBoard 分工——AirBoard 是自由画布，MeetingDesk 是文档对象 + 批注；与 TalkBalance 互补（后者是主持仪表窗）；不做转写（HoloVoice）与纪要（OpenLark 妙记）。
- **建议仓库名**：`meetingdesk-xr`。

---

## 点子 9 · WatchTogether 同看厅：百寸巨幕上的同步观影、gaze 光点与空间反应

- **对标**：微光/QQ 一起看、腾讯会议共同观影、Teleparty（Netflix Party）、Discord 屏幕共享、Bigscreen/VRChat 影院；仓内 `openstereo-xr`（立体播放内核）、`photospace-xr`、GazeDrop（投片）。
- **核心功能（5 条）**：
  1. **建厅**：房间码/QR 邀请 2–8 人；片源三选一——房主 SAF 选本地文件、队友先用 GazeDrop 把片投给房主、或填 MP4/HLS 直链；MVP 以 2D 百寸大屏为主，SBS/180/360 立体模式 P1 接入 OpenStereo 内核。
  2. **播放同步**：房主端为权威时钟，播放/暂停/seek/倍速经中继广播，各端 Media3 对齐（目标 ±200ms）；断线重连自动追齐；支持「一起看到这里」时间戳标记。关键架构：**视频流不走中继**——各端拉同一 URL 或持有同一本地文件，中继只传控制信令与 presence。
  3. **gaze 同看指针**：每个人在屏幕上的注视点以彩色小光标实时显示（「你在看字幕还是画面」），可一键关闭；这是空间同看相对普通同步播放的独有层，也为后续「导演视角」「共同批注」打底。
  4. **空间反应**：4–6 种自绘矢量表情反应，捏合发出后从屏幕飘出空间粒子 + 轻音效；支持同步短句弹幕与反应时间线；语音房列 P1（默认关闭、按键说话）。
  5. **安静模式与高光**：可切「仅同步播放」安静模式（关闭反应特效）；P1 按共同标记点与反应峰值生成「一起看高光」时间轴卡片。
- **为什么 PICO 上缺**：异地同看是成熟强需求（情侣、家人、朋友、球迷），PICO 上的播放器（MOON/4XVR/OpenStereo）都是单人体验，没有同步房间；Bigscreen/VRChat 影院在国区 PICO 的账号、可得性与中文体验不成立；手机「一起看」是小屏 2D，头显百寸 Micro-OLED 巨幕 + 空间反应是代差体验。
- **眼手输入怎么做**：选片、播放控制、发反应、开关 gaze 光标全部 gaze + 捏合；控制条自动隐藏，注视屏幕边缘唤出；反应磁贴 ≥64dp；播放中无需持续操作。
- **可复用的开源件与 CC0 素材**：播放用 Media3/ExoPlayer（Apache-2.0）；同步信令复用 `social-link` Go 中继；表情用 Compose/three.js 自绘矢量（不依赖 emoji 字体版权）；影厅环境可用 `kenney/skyboxes-space/`（CC0 等距柱状天空盒）或自绘明亮液态玻璃影棚；图标 Lucide `play`/`users`/`popcorn`/`smile`（ISC）；音效 Kenney `interface-sounds`/`digital-audio`（CC0）；片源只用用户自备或公有领域/CC0 影片，不内置任何版权内容。
- **工期**：**M**。播放与时钟同步 3–4 天（对齐与追帧是重点）；房间中继接入 1 天；gaze 光标采集与屏幕坐标映射 2 天；反应/弹幕 2–3 天；房间 UI 与多窗 2 天；双端联调 2 天。
- **12-19 前能否 MVP**：**能**。MVP：2 人（两台 PICO，或 PICO + 桌面浏览器 Web 播放器）同看一个公开 MP4 或经 GazeDrop 投递的同一本地文件，播放/暂停/拖动同步、gaze 光点互见、4 种反应可用。路演演示「同局域网两设备同步看一段 CC0 影片，捏合发反应，表情飘在巨幕前」。风险：跨网络时各端片源一致性（用同一 URL 或 GazeDrop 先分发）；Web 端与 Android 端时钟对齐精度；语音不进 MVP。
- **与仓内现有件的边界**：OpenStereo 是**播放引擎与格式**（立体/180/360、NAS、字幕、AI 2D→3D），WatchTogether 是**社交同步层**；MVP 用 Media3 做 2D，P1 把 OpenStereo 作为播放内核嵌入，其立体能力直接成为同看厅的立体模式。不做片源平台与版权内容；与 `laser-party-xr` 的派对游戏区分（那是游戏，这是观影）。
- **建议仓库名**：`watchtogether-xr`。

---

## 点子 10 · MeetMap 人脉星图：名片交换之后的空间关系工作台与跟进提醒

- **对标**：名片管理与轻 CRM（名片全能王、飞书联系人、Notion CRM）、人脉社交 App（Shapr 类）、活动人脉地图；上轮社交稿「对视星图 Gaze Network」的会后沉淀段。
- **核心功能（5 条）**：
  1. **星图收藏**：CardDrop 收到的名片自动成为星图中的星，按活动/标签/关系组聚成星座；每颗星是可 gaze 打开的空间名片卡，用户可在房间里自由排布（虚拟星图或钉在真实墙面）。
  2. **共同上下文笔记**：每个联系人记录「怎么认识、聊了什么、答应的事」（本地笔记 + 标签）；可选授权关联 OpenLark 人员/会话的只读摘要（12-19 演示用模拟数据），把口头承诺变成可追踪条目。
  3. **跟进任务与提醒**：从名片/笔记创建跟进项（「3 天内发资料」「下周约 demo」），到期头显通知 + 空间提示；完成后星星点亮；提供「本周该联系谁」列表。
  4. **活动星系**：输入活动码，本场交换的名片进入临时活动星系；活动结束一键归入长期星图并导出活动人脉清单（CSV/Markdown）。
  5. **附近重逢（P1，默认关闭）**：同活动码且双方 opt-in 时，星图上对应星星显示「就在附近」，可发起 CardDrop 式交换/打招呼；MVP 不做。
- **为什么 PICO 上缺**：名片工具停留在手机 2D 列表，会后跟进是人脉流失的公认节点；PICO 社区、赛事、黑客松密集（PICO Space Program、金陀螺、Vibe Lab、线下 meetup），每次活动收一堆名片却没有空间化的关系工作台；把人脉做成可走入的星图符合空间计算范式，并与 CardDrop 构成「交换—沉淀—跟进」闭环。
- **眼手输入怎么做**：星图平移/缩放、注视星星高亮、打开名片、创建/完成跟进、排布星星全部 gaze + 捏合；到期通知卡可 gaze 直接处理；热区 ≥60dp；编辑长笔记用物理键盘兜底。
- **可复用的开源件与 CC0 素材**：星图背景用 `kenney/skyboxes-space/`（CC0 5 张 4096×2048 天空盒）或自绘液态玻璃星空；星与连线用 Compose Canvas；图标 Lucide `star`/`orbit`/`bell-ring`/`user-round`/`tags`（ISC）；音效 Kenney `interface-sounds` 与 `gentle-notification`（CC0）；头像同 CardDrop 用 Quaternius CC0 角色或首字母色块；存储用 Room/DataStore（AndroidX，Apache-2.0）；CSV 导出自研。
- **工期**：**S-M**。星图渲染与排布 3–4 天；CardDrop 数据导入 2 天；笔记/跟进/提醒 3 天；活动星系与导出 2 天；附近重逢 2–3 天（P1）；UI 打磨与 CREDITS 1–2 天。
- **12-19 前能否 MVP**：**能（不含附近重逢）**。MVP：手动或从 CardDrop 导入 20–30 张测试名片 → 星图浏览/分组/排布 → 联系人详情 + 笔记 + 3 个跟进提醒 → 导出 Markdown/CSV。它是 CardDrop 的配套留存应用，也可作为 CardDrop 的「星图」页合并发布。
- **与仓内现有件的边界**：不做千人会场实时身份识别（上轮 Gaze Network 的重方案，涉及他人身份与 gaze 的隐私同意复杂度）；不做社交网络或内容流；OpenLark 数据只读且需用户授权，不写入企业系统。总评审若名片方向只选一个，建议选 #2 CardDrop（交换是不可替代的瞬间），MeetMap 作为其 v1.1 或独立的「长期关系」叙事条目。
- **建议仓库名**：`meetmap-xr`（或并入 `carddrop-xr` 的星图模式）。

---

## 11. 十案速览与组合建议

| # | 候选名（slug） | 一句话 | 工期 | 12-19 MVP | 眼手核心度 | 主要仓内挂靠 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | AirBoard 眼墨白板（`airboard-xr`） | 眼手绘画 + Yjs 多人共编 + 手机扫码同板 | M | 能（2 端共画 + 导出） | 极高（绘画即眼手） | `social-link` 底座、LaserParty 中继/PWA、GazeDrop 导出 |
| 2 | CardDrop 空间名片（`carddrop-xr`） | 凝视/二维码交换 3D 名片 + 名片墙 + 活动包 | S | 确定能 | 高（交换仪式全眼手） | GazeDrop 配对协议、ZXing、素材库角色/音效 |
| 3 | EventWall 聚图墙（`eventwall-xr`） | 活动 N:1 手机收图 + 头显空间策展墙 | S-M | 能（现场扫码收图） | 高（策展全眼手） | LaserParty 中继/PWA/房间码（MIT 可复用）、PhotoSpace |
| 4 | TalkBalance 发言天平（`talkbalance-xr`） | 席位发言时长环 + 规则提醒 + 主持报告 | S-M | 能（手动兜底 + AI 增强） | 高（主持台 gaze 操作） | HoloVoice `:9488` 说话人事件、CAM++ |
| 5 | StudyRoom 同桌自习（`studyroom-xr`） | 多人同步番茄 + 空间书房 + 状态/鼓励 | M | 能（压缩演示周期） | 中高（进房/社交眼手，专注时低操作） | FocusSpace 计时/声景组件、素材库书房/角色 |
| 6 | RoomShare 同屋看房（`roomshare-xr`） | 异地同看房间 + CC0 家具协作摆放 + 批注 | M | 能（CC0 样板间切片） | 极高（gaze 抓取摆放） | tracing-table 锚定经验、素材库家具/HDRI/材质 |
| 7 | GuideLens 借眼协助（`guidelens-xr`） | 第一人称定格帧 + 专家网页圈注回贴 + 步骤 | M-L | 紧（脚本化定格切片） | 极高（助手双手占用，全 gaze） | LaserParty 房间/PWA、tracing-table 射线几何 |
| 8 | MeetingDesk 会议资料桌（`meetingdesk-xr`） | 多文档同步 + gaze 激光批注 + 议程/字幕窗 | M | 能（3 PDF + 网页嘉宾） | 高（激光即 gaze） | PdfRenderer/PDFBox、HoloVoice 字幕、SlideSpace 演讲模式 |
| 9 | WatchTogether 同看厅（`watchtogether-xr`） | 播放同步 + gaze 光点 + 空间反应的同看房间 | M | 能（信令同步，流不走中继） | 中（控制/反应眼手，观看为主） | Media3、OpenStereo（P1 内核）、social-link |
| 10 | MeetMap 人脉星图（`meetmap-xr`） | 名片沉淀星图 + 共同上下文 + 跟进提醒 | S-M | 能（导入 + 星图 + 提醒） | 高（星图浏览/处理眼手） | CardDrop 数据格式、Room、Kenney 天空盒 |

**给总评审的取舍提示（不替代七维打分）**：

- **七维自检最均衡、最适合落首份 SPEC 的是 #1 AirBoard 与 #3 EventWall**：两者 D（白板/活动收图都是已验证大品类）、G（PICO 无原生对应）、F（中继/PWA/CRDT 积木在仓内或开源成熟）、E（两周切片明确）、X（眼手为核心 + 多端 presence）、L（全链路宽松许可 + CC0 素材）同时站得住；#3 的工程确定性甚至更高，因为房间中继与手机 PWA 是 LaserParty 已交付的 MIT 代码形态。
- **12-19 完成度与传播弹最强的是 #2 CardDrop**：S 级工期、无技术尖峰、路演现场可与评委真实交换名片，短视频「戴上头显对视交换名片」有天然传播点；建议作为社交域的首发小作品或参赛副条目。
- **杠杆最高的是 #4 TalkBalance**：它不重建语音 AI，只消费 HoloVoice 已有的说话人事件，用最小工程量补上「会议治理」空位，并能成为 #8 MeetingDesk 的内置仪表窗；与 HoloVoice 矩阵联动直接抬高 X 分。
- **需求体量最大但需控制 MVP 边界的是 #5 StudyRoom**：线上自习是中国市场硬需求，复用 FocusSpace 组件后两周可交；务必把语音、角色动画、公网房间列为 P1，MVP 用状态光球 + 同步计时。
- **创新上限与奖项叙事最高的是 #7 GuideLens**：第一人称远程协助是 MR 经典杀手场景，但相机帧访问是未验证尖峰；建议按「定格帧切片」立项，SPEC 中把相机权限技术尖峰列为 Day 1 验证项，若失败有系统截图降级路径，不影响 12-19 演示。
- **底座建议**：#1/#3/#5/#6/#8/#9/#10 都需要「房间 + 码 + presence + 操作同步」，建议总评审若选中多个社交条目，先立一个 `social-link` 共享库（Go 中继协议 + 手机 PWA 壳 + 配对/房间码 + CRDT 通道），各 App 并行做空间界面；#2 的配对交换与 #4 的语音事件是两个独立协议面，可后接。
- **跨批次去重提醒**：白板/笔记类可能与 productivity 批次重叠（本稿 #1 坚持多人共编第一性）；同看/播放类与 media 批次的 OpenStereo 方向互补（#9 只做社交层）；学习陪伴与 health-learn 批次的学习工具可能相邻（#5 坚持多人房间）；会议助手与 ai-native 批次的 Agent 会议方向相邻（#4/#8 只做主持与资料协作，不做 Agent 纪要）。请总评审按 RANKING 模型去重合并。
- **合规与边界**：所有多人功能默认房间内可见、显式同意；演示用测试身份与 CC0/公有领域素材；OpenLark/飞书集成只读优先、写操作授权 + 审计；产品名发布前过 IP_RENAME_MAP；GPL/CC-NC 代码只参考机制不拷贝。

---

## 12. 本稿未做与待验证

- 本任务为纯文档发散，**未在真机上验证任何新功能**；所有工期与 MVP 判断基于仓内已有代码形态、PICO Spatial SDK 6.3.4 公开能力与通用 Android/开源工程经验，SPEC 阶段应按 RANKING 的取证标准补商店条目、评论语料与许可证复核。
- 写作时并行工作流共享的 WebSearch 额度已耗尽，仅完成一组检索（结果见第 13 节），**未逐页核验** Miro VR、MeetinVR、Spatial 等 2026-12 的最新功能/定价/PICO 可得性，也未复核 Yjs、Excalidraw、LiveKit、model-viewer 等仓库当前 LICENSE 文本；文中许可证为通用事实，落地前以各仓库当前 LICENSE 为准。
- 未通读同批其他 11 份 brainstorm（仅完整参考了 `brainstorm-mac-extend.md` 的格式与 `brainstorm-dev-tools.md` 的存在）；跨批次重复由总评审的去重合并环节处理，本稿已在各案边界与第 11 节标注已知重叠风险。
- 需在立项后最早做真机/技术尖峰的六个风险点：
  1. PICO OS 6（Android 16）第三方应用获取彩色透视/MR 相机帧的 API 与权限路径（决定 #7 GuideLens 的实时/定格形态）；
  2. Spatial SDK 6.3.4 空间墨水与 Compose/three.js 自定义矢量画布在多人笔迹场景的性能与精度（#1）；
  3. 手部追踪绘画的抖动、捏合误触与远距离指向精度（#1/#6）；
  4. HoloVoice `:9488` 说话人事件 schema 稳定性与 CAM++ 远场多人分离精度（#4）；
  5. PICO 头显相机扫码能力与二维码识别（#2 的降级路径为手动码 + 手机网页）；
  6. PICO Scene Mesh/Plane 扫描结果的序列化与跨设备锚点共享（#6 的 P1 真实房间模式）。
- 网络形态统一假设：12-19 MVP 以同局域网或作者自跑的单个 Go 中继为主；公网中继、账号体系、内容审核、语音服务均不在赛期承诺内。

---

## 13. 主要依据

仓内文档与代码（相对路径）：

- [`../../research/claude-brainstorm/social-comm.md`](../../research/claude-brainstorm/social-comm.md)：上一轮社交领域 24 案、评分与公开依据；
- [`../../clones/RANKING.md`](../../clones/RANKING.md)：七维加权评分模型与已建/在建应用队列；
- [`../../handoff/MATURE_APPS_CATALOG.md`](../../handoff/MATURE_APPS_CATALOG.md)：PICO Space Pro 成熟应用清单、商店条目与 OS 6 证据；
- [`../../IP_RENAME_MAP.md`](../../IP_RENAME_MAP.md)、[`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)；
- 仓内应用仓库（本机 `~/Developer/Personal/` 下）：`gazedrop-xr`（README 协议与配对流程）、`holovoice-xr`（README 能力矩阵与引擎栈）、`laser-party-xr`（README 架构：头显 WebXR 主机 + phone PWA + Go relay + 房间码）、`focusspace-xr`、`photospace-xr`、`openstereo-xr`、`slidespace-xr`、`netsight-mr`；
- 本机素材库台账 `pico-asset-library/CATALOG.md`（Kenney/Quaternius/Poly Haven/ambientCG/Khronos/Freesound/OGA/fonts-icons 各包路径与许可）。

本次联网检索实际返回的页面（搜索额度耗尽前的一组结果，仅核验到标题与 URL，未逐页读取）：

- [Miro VR Review, Pricing & Alternatives (2026) — VettedTool](https://vettedtool.com/tool/miro-vr.html)
- [Pricing — MeetinVR](https://www.meetinvr.com/pricing/)
- [Top VR Collaboration Tools for Remote Teams in 2026 (Reviewed) — VettedTool](https://vettedtool.com/category/top-vr-collaboration-tools-for-remote-teams.html)
- [Beste VR-Produktivitäts-Apps 2026 (Quest & Vision Pro) — Reality Atlas](https://www.reality-atlas.com/de/blog/beste-vr-produktivitaets-apps)
- [NUKLEUS VERSE — SideQuest](https://side.quest/app/63668)
- [bxlapp — SideQuest](https://sidequestvr.com/app/64556)
- [Mind Nexus — SideQuest](https://side.quest/app/63325)
