# 健康、学习与无障碍领域头脑风暴：听障字幕与手语、语言学习、专注与人体工学、VR 健身与康复、儿童与老人、视障辅助的 PICO Space Pro 机会清单

> 领域：**健康、学习与无障碍 —— 听障字幕/手语/声音感知、语言学习与识字阅读、专注与近视防控/人体工学、VR 健身与临床康复、儿童发育与自闭症干预、银发安全与认知/记忆、视障导航与低视力助视**
> 目标设备：**PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体，眼镜约 264g；眼手交互为主，6DoF 手柄与 PICO Motion Tracker 腰带/踝部配件）**
> 成文日期：2026-12-04
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit`、`Boulea7/gazedrop-xr`、`Boulea7/holovoice-xr`、`Boulea7/netsight-mr`、`Boulea7/neon-coaster-xr`）、本仓库 `docs/` 公开文档与 `examples/` 公开示例、PICO 官方公开开发者文档、OpenXR/Khronos 公开规范、Android 公开机制与开源模型/项目公开资料；不含任何个人信息、内网地址、设备别名、序列号或凭据。文中家庭/机构部署一律以「家庭局域网」「一台 Mac/Windows 主机」泛指。
> 评分来源：健康、学习与无障碍领域原始候选经合并去重为 25 个成案（Top 10 融合簇 + 其余 15 候选）；Top 10 融合簇自身合计吸收 17 个原始点子（最大簇合并 17 个机制分支），由 17 类角色（PICO 系统工程师、B 站科技区头部 UP 主、天天开会的互联网打工人、大厂产品经理、影视发烧友、大学生、听障用户、赛博朋克爱好者、Z 世代玩梗者、VR 健身爱好者、PICO 开发者大赛评委、应用商店编辑、开源项目维护者、安全研究员、老师/教育工作者、音乐人、主播/虚拟主播）加权评审后的融合排序。本卷与同目录 `productivity.md`（生产力卷）、`mr-games.md`（MR 游戏卷）、`cross-device.md`（跨设备卷）共用同一套设备事实与协议契约，簇编号为本卷内部编号（c6/c21/c14/c18/c17/c13/c11/c24/c15/c7）。

---

## 0. 领域洞察：无障碍不是「加一个字幕开关」，而是把感知、干预与照护重写成空间链路

健康、学习与无障碍是本次 brainstorm 中社会价值密度最高、也最考验工程诚实度的领域。它的用户不是「想玩得更爽的玩家」或「想效率更高的白领」，而是处在具体困境中的人：全盲与低视力者的导航与阅读、听障者的声音与语言缺口、自闭症儿童的眼神接触与社交排练、渐冻症/高位截瘫者的手部失控、老人的跌倒与认知衰退、孩子的近视与坐姿、学生的识字与语言学习、术后与卒中患者的居家康复。这些场景有四个共同的结构性特征，决定了机会的形状：

1. **缺口是感知性的，而空间计算恰好是「感知转译」的机器。** 视障需要把 dToF 米制深度翻译成有方位、有节奏的声场与触觉；听障需要把环境声、语音、手语翻译成锚在真实声源/说话人身上的字幕、光符与手语 Avatar；低视力需要把相机帧实时重映射到视网膜健康区并放大文字；儿童学习需要把笔顺、发音、书页、手工步骤变成与真实材料同坐标的幽灵示范。PICO Space Pro 同时持有彩色透视、Sony IMX611 dToF（672×1200）、`XR_META_environment_depth`、`XR_EXT_spatial_mesh`/SceneMesh、`XR_PICO_camera_image` 与端侧 NPU（SpatialML SecureMR/LiteRT + `XR_PICO_readback_tensor`），这是把「物理世界信号 → 空间多通道编码」做成产品的完整硬件栈。
2. **干预需要客观量化，而开放原始眼动是 PICO 对封闭生态的独占牌。** 自闭症社交干预最核心的临床指标是眼接触时长、看眼睛还是看嘴（AOI 停留比）、共同注意跟随与回避模式；低视力助视需要标定首选视网膜位点（PRL）与暗点；眼控输入需要高帧率注视射线与 dwell。仓库文档与实测路径表明，侧载 Full Space 应用可经 `XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking` 与 Spatial SDK `EyeTrackingProvider` 拿到约 60Hz 原始注视、眨眼与眼部参数；而消费级 visionOS 应用拿不到原始注视坐标/AOI（只有系统代渲染的悬停反馈），也不允许侧载离线临床包与开放 LAN 报告桥。这意味着 LittleEye、ClearSight、GazeOS 三个头部候选的核心差异化在 PICO 上成立、在 AVP 上不成立。
3. **这个领域的交付单位是「家庭与机构」，不是应用商店单次下载。** 特教学校、医院康复科、聋校、养老院、家庭需要无 GMS、无云、可买断、可批量部署、可 kiosk 锁定、可出 PDF/CSV 报告给医生与治疗师的系统。PICO 是一台有 ADB 全权的 Android 16：免签名侧载 APK、`settings put secure enabled_accessibility_services` 免 root 启用无障碍服务、`dpm set-device-owner` 设备所有者 + `DevicePolicyManager.setPackagesSuspended` 课堂治理、ADB 批量配置 TalkBack/TTS、`spacepro wireless bootstrap` 一次 USB 引导后子女远程无线装机与拉取 support-bundle。配合本仓库四层无线桥（USB/无线 ADB、`spacepro-sshd :2222` 支持 `ssh -R`、无中心 WireGuard 回环 tailcat、Android 16 mDNS）与三个已量产的局域网伴侣服务（GazeDrop `:9499`、HoloVoice `:9488`、NetSight `:9477`），「头显端 + 局域网 Go 守护 + 家人/老师/治疗师零安装网页 + Mac 本地大模型」的交付闭环在公开仓库里已有成熟范式（gazedropd/netdeck/mrplayd）。
4. **安全与伦理是一票否决项，也是最好的产品设计约束。** 盲障导航对漏检零容忍、跌倒检测误报会消耗家属信任、儿童数据与生物信号（眼动、语音、人脸聚类）必须本地存储、医疗/康复/近视防控不得宣称诊断、AI 陪伴不得替代治疗师。本卷所有方案遵循同一组纪律：明确「辅助」定位（EchoCane 不替代白杖、SilverBalance/RehabGhost 不替代康复处方、DeskDragon 不做医疗诊断）；与残障用户 UCD 共创而非替他们设计；图像/语音/眼动默认不出设备，远程协助走配对局域网直连、不经云；儿童单次 15–40 分钟、家长陪同、Guardian 边界、时长硬限制；所有空间 UI 过 `spacepro xr a11y-audit` 与 `tools/spatial-lint` 的无障碍规则（热区 ≥60dp、正文 ≥17dp、低眩光配色、Cloud Crystal 高对比）。

PICO Space Pro 还补齐了这个领域最缺的两块外围能力：

- **开放视频与传感输入**：计算盒全功能 USB-C Host 已核验 `CONFIG_USB_VIDEO_CLASS=y`，MS2130 HDMI 采集棒（YUY2 1080p60）真机链路已验证，可接外接广角相机、USB 显微镜/文档相机、HDMI 电子放大镜、老式胶片/录像机、Switch/PS5 画面与外接 ToF/热成像；官方拓展坞提供 DP/HDMI/全功能 USB-C 输入。这让 ClearSight 的任意视频源增强、CharacterSprout 的手工细节俯拍、MemoryWeave 的胶片管线、ShadowCoach 的外接全身动捕都有现成入口。
- **200Hz 身体追踪与道具追踪**：PICO Motion Tracker（踝双装 + 腰部版，约 27–118g、9 轴 IMU + 红外、200Hz 回传、端到端约 20ms、静态光学角度约 0.9°/动态约 6°、踏步识别 >98%）经 `XR_BD_body_tracking2`/`XR_BD_motion_tracker` 提供 24 关节（骨盆根节点对弯腰/扭胯/深蹲/坐姿最稳），Object Tracking 可把 1–3 颗追踪器夹在白杖杖尖、杠铃杆、琴弓、鼓槌上读道具 6DoF。配合 HyperSense 50–500Hz 宽频 LRA 的 PCM/`.phf` 触觉流，身体训练、防跌评估、冻结步态节拍、杖尖融合都有了量化与反馈通道。形态上眼镜约 264g、计算盒约 390g 可腰带/口袋携带、SGS 舒适认证、电动 IPD 58–72mm 与蔡司插片，支撑老人与儿童反复佩戴。

**因此本卷的机会排序遵循三条判据**：

- **核心链路是否在已核验栈上 3 天可闭环**：Top 10 全部能复用 `examples/spatial-measure`（头向射线 ↔ 索引三角网米制求交、12 米上限、姿态回调 300ms 新鲜度拒绝）、`examples/stereo-viewer`（相机帧 shader 栈）、`examples/spatialml-litert`（NPU 模型回读）、GazeDrop 的凝视驻留/配对网页/`.agctx` 胶囊、HoloVoice 的 sherpa-onnx 离线 ASR/TTS/声纹与麦克风前台服务、NetSight 的 mDNS+六位配对+WS 协议、kit 的无线桥与 `xr` 自检命令。评分中 feasible 维度如实反映硬件未到货（Motion Tracker 真机扩展、原始注视权限在锁机固件的行为）与大工程（远程 3D 借眼、暗点 warp、剧本编辑器）的不确定性，并为每个高风险项准备了无配件/模拟器/降级切片。
- **第一帧是否有「科技向善」的可传播名场面**：全盲用户的前方障碍变成有方位的声场、家人在网页 3D 网格上点一下把声音路标钉进真实房间；从不与人对视的孩子为帮小猫找星第一次看向 NPC 眼睛，系统记录眼接触；消费级 PICO 用眼睛操控 Mac 三屏与安卓手机舰队；老人走进 1978 年婚礼场景听自己的原声；桌前小龙用深度量眼书距离；金色幽灵手在真实田字格上纠正笔顺；红绿骨架逐关节比对深蹲；黄斑变性用户凝视药盒展开一米大字卡。每个切片都能在 60–90 秒演示里被看懂、被转发。
- **是否有可持续的人与机构付费闭环**：视障辅助（公益+开源+机构采购）、自闭症干预（家庭+特教机构+治疗师看板，付费意愿最强）、眼控仪替代（万元 Tobii 的开源平替，渐冻症/高位截瘫家庭）、银发安全（子女付费周报+SOS+康复）、近视防控与识字阅读（中国家长最高频付费赛道）、健身/康复（课程包+教练报告+课堂 B2B）。

一个贯穿性判断：**EchoCane（c6）是本卷旗舰**——它把 dToF 深度→HRTF 空间声场→触觉→真杖追踪器→远程 3D 借眼缝成最完整的「科技向善」短片，且室内熟悉路线核心链路全部落在已验证几何栈上；**LittleEye（c21）是价值最均衡、PICO 独占性最强的临床候选**，60Hz 原始眼动 AOI 是平板问卷与 AVP 都给不出的干预指标；**GazeOS（c14）是全卷的输入底座**，dwell 光标 + 眼动键盘 + AccessibilityService + ADB/SSH/MCP 设备舰队被所有「无手/手部受限」场景复用；**MemoryWeave（c18）是情感与文化天花板**，**SilverBalance（c17）是银发安全商业纵深**，**DeskDragon（c11）与 CharacterSprout（c24）是家庭教育最稳的两条落地线**，**FocusField（c13）是空间计算独特性最强的专注体验**，**ShadowCoach（c15）是传感器融合最广的健身/康复引擎**，**ClearSight（c7）覆盖人群基数最大的低视力与视频源增强**。其余 15 个候选（声锚、双瞳剧场、颈账、巴别剧场、语料芯片、触觉地图、手语桥、声肤、复健镜、万物锚点、记忆宫殿、字幕导播台、听声聚光灯、客厅守望者、唇语工坊）构成二期池与 Top 10 的切片来源，其中 SignBridge、SoundAnchor、GazeEar、Dichoptic Reel、RehabGhost 与本卷头部簇共享同一感知/语音/眼动栈，建议按第 4 节路线图择机合并立项。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、情感名场面、短视频可信度、跨圈传播力、大赛评委记忆点 |
| **feasible（3 天可行性）** | 对现有公开仓库栈（kit `examples/*`、GazeDrop/HoloVoice/NetSight 协议、四层无线桥）的复用度、API/SDK 成熟度、硬件依赖与真机验证状态、安全门槛 |
| **value（用户/生态价值）** | 目标人群规模与痛点强度、临床/教育证据链、付费与机构采购前景、开源生态杠杆、PICO 独占性 |

下文 Top 10 按总分降序；同分按融合评审的「现有栈复用度 + 3 天闭环确定性 + 安全边界清晰度」排序（c11 与 c24 同为 24.0，DeskDragon 全规则化无新模型、单场景 3 天确定性更高列前；c15 与 c7 分差 0.2，ShadowCoach 复用 MoveNet 成熟栈列前）。每个点子给出评分明细、一句话卖点、目标用户、按眼手交互写的 3–6 步核心流程、具体技术方案、1–3 天 MVP、惊艳点、风险与对策、挂靠项目/新仓建议。

### Top 10 速览

| 排名 | 标题 | 编号 | 总分 | 挂靠项目 / 新仓 | MVP 一句话 |
| ---: | :--- | :--- | ---: | :--- | :--- |
| 1 | EchoCane 回声杖：dToF 空间盲杖 + 远程 3D 借眼 + 追踪器真杖融合 | c6 | 25.6 | 新仓 `echocane-xr` + `pico-space-pro-kit`（spatial-measure/stereo-viewer/netdeck 桥） | 3 天做出熟悉室内路线：dToF+SceneMesh 障碍栅格→HRTF 方位声/距离节奏+手柄触觉+TTS 播报 3 类障碍，手机网页可点放一个远程路标 |
| 2 | LittleEye 童眸剧场：60Hz 原始眼动驱动的自闭症儿童社交排练 + 家长附身 NPC + 治疗师看板 | c21 | 25.4 | 新仓 `littleeye-xr` + HoloVoice + GazeDrop 配对框架 + Persona/Buffin 隧道 | 单场景 ABA「帮小猫找星」：彩透锚定小猫，眼动 AOI 记录看眼/看嘴与共同注意，家长手机扫码按住说话附身配音，出一页 gaze 报告 |
| 3 | GazeOS 眼动遥控器：消费级 PICO 变身万元眼控仪，眼睛操控 Mac、手机与设备舰队 | c14 | 25.1 | 新仓 `gazeos-xr`（MIT）+ kit spacepro-sshd/MCP/App Functions + Android AccessibilityService | dwell 光标+眼动键盘+AccessibilityService 全局点击（`settings put secure` 免 root），模拟器鼠标模拟 gaze 的 10 秒离线演示兜底 |
| 4 | MemoryWeave 记忆坐标 / 家话 FamilyTongue：把老照片、胶片、方言与家人声音钉进老房子真实坐标 | c18 | 24.5 | 新仓 `memoryweave`（memorypind Go 守护）+ GazeDrop/HoloVoice + kit offline-llm-pack | 手机网页六位码上传照片/语音钉到 WorldAnchor，老人走到坐标用 HRTF 播放原声，单房间完整情感闭环 |
| 5 | SilverBalance 银发平衡道：追踪器太极/Otago 防跌量化 + TUG 报告 + 异地祖孙同框 + 帕金森冻结节拍 | c17 | 24.3 | 新仓 `silverbalance-xr` + `mrplay-kit`/`mrplayd` + Motion Tracker 扩展 + kit 无线装机 | Otago 坐站/单腿站+TUG 计时+真实地板光径+大字 UI+LAN 子女周报；无 Tracker 降级头显 6DoF 粗评 |
| 6 | FocusField 专注结界：眼动守场 + 只擦除干扰源的 MR 遮挡舱 + 跨设备/课堂治理 | c13 | 24.2 | 新仓 `focusfield-xr` + kit MCP/CLI（Mac 专注/ADB 安卓勿扰）+ DeviceOwner 课堂版 | 深度磨砂面板逐件遮挡床/手机/室友屏、保留真实书桌，gaze 守场+4-7-8 呼吸光球+20-20-20，联动静默三层通知 |
| 7 | DeskDragon 桌前小龙：锚在书桌上、用 dToF 和眼动盯孩子写作业的近视防控养龙伙伴 | c11 | 24.0 | 新仓 `deskdragon-xr` + kit spatial-measure/spatial-lint + mDNS 配对网页框架 + `pico-asset-library` | 书桌单场景小龙：dToF 眼书距+头姿俯仰+照度规则驱动推书/软声提醒，20 分钟 6 米远眺岛眼动验证，家长周报页 |
| 8 | CharacterSprout 字灵工坊 / CraftGhost：长在真实书本、玩具与手工材料上的儿童识字阅读与分步手艺私教 | c24 | 24.0 | 新仓 `charactersprout-xr` + 《描图桌》标定经验 + HoloVoice 儿童 ASR + kit Mac 桥 | 精选 20 汉字立体田字格+金色幽灵手笔顺纠错+3 个字源微场景+儿童朗读逐字评分与家长成长册 |
| 9 | ShadowCoach 影子教练：任意相机/旧手机/追踪器都是全身动捕的 MR 健身镜 | c15 | 23.8 | 新仓 `shadowcoach-xr` + SpatialML litert + UVC/旧手机 pose 节点 + `mrplayd` | 单 UVC/头显相机跑 MoveNet/RTMPose 深蹲角度规则+ghost 骨架叠加+错误关节变红+HyperSense/空间语音 cues+日志 |
| 10 | ClearSight 明眸：暗点重映射 MR 助视镜 + 任意 HDMI/UVC 视频源 AI 增强 + 视障玩家导玩 | c7 | 23.6 | 新仓 `clearsight-xr` + `examples/stereo-viewer` + SpatialML OCR + MS2130 UVC + kit 模型分发 | 彩透边缘增强/高对比/反色 shader + 凝视药盒 0.6s dwell→PP-OCR 一米超大字卡+Piper 逐词朗读 |

---

## 2. Top 10 点子详案

### Top 1 · EchoCane 回声杖：dToF 深度翻译成 3D 声场的空间盲杖 + 远程 3D 借眼 + 追踪器真杖融合

**编号 c6 ｜ 评分明细：wow 9.6/10（真实白杖加 27g 追踪器、dToF 空间声场、家人在 3D 网格远程放置路标，构成最完整的「科技向善」短片，真实道具与远程借眼极易出圈）· feasible 7.0/10（台阶/墙/家具障碍栅格可直接由 dToF+SceneMesh 几何生成、spatial-measure 射线三角网求交已验证，方位声像/距离编码/触觉/TTS 3 天能做出可靠的室内熟悉路线切片；远程 3D 借眼 WebRTC 深度网格网页是另一个大工程，且盲障导航对漏检零容忍、质量门槛高）· value 9.0/10（dToF→HRTF 声场核心链路可落地、属视障用户高频刚需，追踪器夹杖尖保留扫杖习惯、远程 3D 借眼与开源导航栈兼具尊重与社区影响力，大赛获奖相最足）｜ 总分 25.6/30**

- **一句话卖点**：全盲用户戴上 264g 分体眼镜，前方台阶、立柱、玻璃门、悬垂物、桌椅和药盒文字变成有真实方位、有节奏的 HRTF 空间音与手柄/腰带震动；远方家人在网页的实时 3D 深度网格上点一下，「声音路标」就钉进佩戴者的真实房间；把一颗 27g 追踪器夹在真实白杖尖，既保留几十年的扫杖习惯，又补齐白杖探不到的头顶悬障与厘米级语义地图。
- **目标用户**：全盲与低视力用户（MVP 聚焦室内熟悉路线：自家、医院、康复中心、通勤第一段）、定向行走训练师与视障公益组织、视障用户的家人与远程志愿者；可与 TalkBack、Seeing AI、Lookout、Be My Eyes 共存互补；明眼人临时双手占用（抱孩子、拎物、推轮椅）时的室内避障也是衍生人群。

**核心体验流程（眼手交互）**

1. **共创标定路线**：首次使用由训练师/家人陪同，视障用户持真实白杖沿「玄关→厨房→药柜→卫生间」走一遍；头显以 `XR_META_environment_depth`/IMX611 dToF 与 `XR_EXT_spatial_mesh`/SceneMesh 重建米制网格，PICO 持久 Spatial Anchor（单应用千级）把路线存为「声学路线序列」与语义命名桩（「药瓶在厨房第二层左三」「卫生间门在走廊尽头右侧」）。可把 1–3 颗 Motion Tracker 用夹具固定在白杖杖尖，经 Object Tracking（`XR_BD_motion_tracker`）直接读杖尖 6DoF，扫杖轨迹与深度栅格融合。
2. **实时障碍栅格**：`XR_PICO_camera_image` 原始帧与深度流送入 SpatialML SecureMR/LiteRT（Hexagon NPU），跑 YOLO-Nano 轻量检测、PaddleOCR-Lite 文字、MiDaS Small 256 估深，复用 `examples/spatial-measure` 的「头部前向射线 ↔ 索引三角网最近正向交点」米制求交，融合成极坐标前方扇区占据网格：台阶、路缘、门、玻璃、桌椅、行人、车辆、悬空物、可通行区，带时间一致性滤波。
3. **空间声景转译**：前方扇区按方位映射 HRTF 双耳声像，声像随头部 IMU 姿态实时更新；距离映射音高/音量/滴答密度——近物急促高音、台阶下行琶音、悬障高频颤音、软家具柔和低频、可通行通道持续低音「光路」；Piper/Kokoro 离线 TTS 按保守策略短句播报（「左前 1.2 米椅子，座高 45 厘米」「头顶 1.8 米有悬垂物」），播报可由用户调频率与语速。
4. **杖/柄触觉双通道**：6DoF 手柄射线充当「虚拟杖」与深度网格求交，HyperSense 以 50–500Hz PCM 编码距离与类别（近距密震、台阶双脉冲、悬障颤振、通路轻续震）；夹在真杖尖的 Tracker 把杖尖扫到的网格点同样触发触觉；可选 Android BLE GATT 触觉腰带或口袋手机做第二触觉点，形成「耳听方位、手/腰感距离」的冗余通道。
5. **记忆地图与差异提醒**：重访已标定路线时自动复现声学路线序列，只播报与记忆地图的差异（「左前方多了一个纸箱」「椅子位置变了」）；用户语音问「钥匙在哪」，系统在持久锚点地图中检索语义桩，空间音频从钥匙所在方向持续引导、越近滴答越密，手柄震动同步加密。
6. **远程 3D 借眼**：家人/志愿者在 Mac 或手机浏览器打开零安装网页（六位配对码 + Ed25519 密钥、审计日志、不经云），经 kit 四层无线桥（mDNS + tailcat 回环约 7ms + `ssh -R` 穿透 AP 隔离）与 NetSight `:9477` 隧道，接收低码率 RGB 缩略帧 + 压缩深度网格（WebRTC/WS）；志愿者在 3D 网格上点选放置 WorldAnchor 信标或画一条路径，回传后转成空间语音路标 + 节奏震动钉进真实房间。复杂场景（药盒成分、复杂路况）经 USB-C NCM/无线隧道卸载到 Mac 本地 Qwen-VL/LLaVA，帧不出局域网，断网自动降级纯端侧。

**技术方案**

- **感知与栅格**：OpenXR 原生（`examples/openxr-native` 可作扩展复核）或 Spatial Compose 取深度/网格；深度以 dToF 米制为主、MiDaS Small 单目估深补纹理区；检测/分割/OCR 模型转 LiteRT `.tflite` Int8 经 SpatialML 跑 NPU，`XR_PICO_readback_tensor` 回读；自研 `OccupancyGrid`（极坐标扇区 + 高度层 + 类别 + 置信度），多帧投票 + One-Euro 位姿平滑；玻璃/镜面用 dToF 缺失 + 相机分割联合判定，未知区域按「可能障碍」保守处理。
- **空间音频**：Oboe/AAudio 低延迟输出，HRTF 卷积用开源 HRIR 数据集与自研/开源 spatializer，声源位姿每帧用 `HMDTrackingProvider` 头姿更新；编码引擎是一张可配置映射表（方位→双耳增益/延迟、距离→音高/音量/滴答 BPM、类别→音色/节奏型）；TTS 用 Piper 或 Kokoro 中文离线模型，短句预合成 + 实时拼接。
- **触觉**：手柄 `gamepad.hapticActuators` 走 HyperSense PCM/`.phf` 缓冲（50–500Hz），严格遵守 `docs/CONTROLLERS_AND_TRACKERS.md` 防疲劳规范（不做无意义持续震）；腰带用 Android `BluetoothGatt` 自定义 HID/厂商触觉协议，MVP 可先用口袋手机振动（`Vibrator` 节奏模式）兜底。
- **远程协助**：新 Go 守护 `echocaned`（建议端口 `:9610`，mDNS `_echocane._tcp`），配对借鉴 NetSight netdeck 协议（六位码 + scope + anchors + `confirm_token`）与 GazeDrop 的密钥同意门；媒体面 WebRTC（Pion）推 H.264/AV1 低码率缩略帧 + 量化压缩网格（自研 delta 编码或 Draco），信令走 WS；网页端 React + Three.js 渲染网格并支持点选/画路径；所有配对、信标、语音请求写只增审计日志。
- **硬件扩展与共存**：USB-C Host UVC（内核 `CONFIG_USB_VIDEO_CLASS=y` 已核验）接 MS2130 采集棒/外接广角 ToF/USB-C 热成像，帧融合进同一栅格；Motion Tracker Object Tracking 读杖尖；经 ADB 与 `spacepro` 批量配置系统无障碍与 TTS，可与 TalkBack/Seeing AI/Lookout/Be My Eyes 同时安装、按需切换。
- **隐私与安全**：图像与深度默认只在设备端处理；远程流仅在六位码配对的 LAN/隧道内点对点，不经任何云；提供物理/UI 明确的「远程协助中」指示灯与一键断连；所有对外播报避免在公共场合泄露敏感语义。

**MVP 范围（1–3 天）**

- **Day 1**：单房间 dToF/SceneMesh → 极坐标障碍栅格（先几何类：墙、桌椅、台阶/高差），移植 `spatial-measure` 射线-三角网求交；HRTF 方位滴答（方位→声像、距离→密度/音高）+ 手柄三档震动；Piper/TTS 播报「方位+距离+类别」3 条固定句式；模拟器/合成平面可离线演示。
- **Day 2**：持久锚点路线序列（3–5 个语义桩）+ 重访差异播报 + 语音问物（本地关键词 → 锚点方向声导）；HyperSense PCM 距离编码；白杖尖 Tracker 若硬件在手则接 Object Tracking 位姿，否则用手柄虚拟杖。
- **Day 3**：手机网页（React 单页 + Go 守护 WS）查看压缩 3D 网格并点放一个信标，回传触发头显空间语音 + 震动；六位码配对 + 审计日志；录制 90 秒主演示（进门 → 声景识别椅子/台阶 → 播报 → 家人网页点路标 → 杖尖追踪），跑 30 分钟 `spacepro xr soak-test`。WebRTC 视频流、Qwen-VL 卸载、BLE 腰带、Ed25519 完整体系列二期。

**惊艳点**：「看不见的房间被翻译成有方位的声音」本身就是空间计算最有说服力的存在理由；而「家人在网页 3D 网格上点一下，声音路标就钉进真实房间」把远程借眼从视频通话升级为空间协作，加上真实白杖与 27g 追踪器的道具细节，是 B 站/短视频与大赛评委都无法忽视的科技向善叙事（wow 9.6，全卷最高之一）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 障碍漏检/误报对盲障用户可能致命 | 多传感器融合（dToF 几何为主、视觉为辅）+ 未知区域保守告警 + 「近距必报」规则；产品明确标注辅助导航、不替代白杖/导盲犬与定向行走训练；与视障用户 UCD 共创、真机路线验收 |
| HRTF 方位辨识存在个体差异、长时间声景疲劳 | 首次耳机构建/个性化校准 + 方位测试；编码映射可调（音高/节奏/音量）；触觉冗余；提供「安静模式」与单通道降级；播报限速 |
| 远程 3D 借眼工程大、延迟与穿透复杂 | MVP 只做网格 + 信标 WS（局域网 <50ms 级），视频/WebRTC 与 Mac VLM 列二期；复用 kit 隧道与 netdeck 穿透，不新造网络 |
| 原始深度/相机在锁机固件与侧载 Full Space 的权限行为 | 先跑 `spacepro xr openxr-probe` 与权限申请真机核验；几何栅格优先用 Spatial SDK 平面/网格（已在 spatial-measure 验证），相机/NPU 检测作为增强 |
| 残障用户规模小、直接付费弱 | 开源 MIT + 公益/特教/残联/医院机构采购 + 大赛与社区影响力；远程协助页让家属成为传播与部署者 |
| 家中画面与位置属高度敏感隐私 | 端侧处理、LAN 直连、配对加密、审计、一键断连；远程默认只传网格不传 RGB，RGB 缩略帧需每次授权 |

**挂靠项目 / 新仓库名建议**：几何测距、深度/相机/NPU 栈、无线桥、截图与长测全部挂靠 **`Boulea7/pico-space-pro-kit`**（`examples/spatial-measure`、`examples/stereo-viewer`、`examples/spatialml-litert`、`internal/netdeck`、`internal/wireless`、`spacepro xr soak-test/capture-shot`）；配对/同意/审计协议参考 **`gazedrop-xr`**（`:9499`）与 **`netsight-mr`**（`:9477` netdeck）；空间音频/离线 TTS 与语音问答复用 **`holovoice-xr`** 的 sherpa/Piper 打包经验；头显端 + Go 守护 + 志愿者网页建议新仓 **`Boulea7/echocane-xr`**（包名 `dev.echocane.xr`，守护 `echocaned :9610`，mDNS `_echocane._tcp`，MIT 开源）；触觉腰带可选独立仓 `echocane-belt`（BLE 固件 + 手机端）。

---

### Top 2 · LittleEye 童眸剧场：用 60Hz 原始眼动驱动的自闭症儿童空间社交排练 + 家长附身 NPC + 治疗师看板

**编号 c21 ｜ 评分明细：wow 9.4/10（用 60Hz 原始眼动量化自闭症儿童眼神接触，「为帮小猫第一次看向 NPC 眼睛」是极强情感名场面，家长附身配音与治疗师热力图同时打动社区与评委）· feasible 7.0/10（单场景 ABA 社交排练 + gaze-AOI 指标、家长手机扫码附身 NPC、Go+SQLite 看板闭环与复用度都高；核心差异化依赖侧载 Full Space 原始注视/AOI 真机可用，节点式剧本编辑器与多场景 3 天内只能做单场景垂直切片）· value 9.0/10（用原始眼动量化眼神接触、共同注意跟随与回避模式，把有证据的 ABA/社交故事疗法变成孩子愿意反复玩、治疗师有热力图和可编辑剧本的 MR 剧场，家庭与特教机构付费市场大且 PICO 独占性强，是价值最均衡的头部候选）｜ 总分 25.4/30**

- **一句话卖点**：一个从不与人对视的孩子，为帮虚拟小猫找到它指的星星，第一次主动把目光投向 NPC 的眼睛；系统用毫秒级眼动记录他看眼睛还是看嘴、共同注意跟随与回避，看对就给星星并逐步撤除提示；妈妈在厨房用手机按住说话就能「附身」小熊实时配音，治疗师网页拿到视线热力图、眼接触趋势和可编辑剧本——把一对一、昂贵、不可重复的社交故事疗法变成孩子愿意每天刷一百遍、数据留在家庭局域网的 MR 剧场。
- **目标用户**：3–10 岁孤独症谱系（ASD）儿童及其家长、特教学校与康复机构的 ABA/社交故事治疗师、儿童发育科医生（报告参考）、为特教采购的教育局/公益组织；也覆盖有社交焦虑、语言发育迟缓的普通儿童。

**核心体验流程（眼手交互）**

1. **入场与校准**：家长陪同孩子戴上 PICO，彩色透视保留真实客厅与家长在场以降低全 VR 焦虑；首次用 30 秒眼动校准（凝视 5 个漂浮星星）与瞳距/舒适设置；选择今天的剧本（MVP 单场景「帮小猫找星星」：打招呼 → 小猫指向星星 → 孩子看向小猫眼睛/它指的方向 → 一起找到星星）。
2. **锚定角色与任务**：Spatial Compose 把友好的小猫/小熊角色经持久 WorldAnchor 锚在真实沙发或茶几上，dToF 网格做深度遮挡与安全边界（角色不会穿进真实家具，Guardian 边界可见）；小猫用眼神和手势指向房间某处的星星，任务以语音 + 大字幕给出。
3. **眼动作答与共同注意**：孩子以注视作答——`EyeTrackingProvider`/`XR_PICO_eye_tracking` 约 60Hz 注视射线实时计算落在角色眼部/嘴部/手部 AOI 的停留比、eye-contact 时长、首次注视延迟、注视切换路径与共同注意跟随准确率；看对眼睛或跟随指向即触发正向强化（角色微笑、集星、柔和音效），不做任何惩罚；难度按注视时长/命中率自适应并做 prompt fading（先给眼部高光引导，再逐步撤除）。
4. **多模态降级与非言语支持**：孩子也可用裸手捏合、手柄射线或语音（sherpa-onnx 儿童词表 ASR）作答；为非言语儿童提供「凝视 AAC 词板」，眼动 dwell 选词后由 Android TTS 发声；全程支持高对比/减动态模式与无手柄完整游玩。
5. **家长附身 NPC**：家长/治疗师用手机扫码打开零安装伴侣页（复用 HoloVoice/GazeDrop 的 QR+WS 配对与 kit FLV 第一人称流），按住说话即驱动空间角色口型（音频振幅 → viseme）与表情，可先演「拒绝的小朋友」再演「欢迎的小朋友」，比预设剧情更贴合自家孩子；第二台 PICO/平板可经 mDNS 房间码加入扮演配角，形成亲子共练。
6. **报告与复盘**：会话结束生成结构化报告（脚本完成度、眼接触时长、眼/嘴 AOI 比、共同注意成功率、提示等级、任务成功率、时长），gaze heatmap 叠加在场景截图上；经局域网 Go 守护 + SQLite 同步家长手机与治疗师 Web 看板，支持 PDF/CSV 导出（可写 OpenLark 文档，写入需授权）；治疗师用节点式剧本编辑器（场景/分支 JSON 导入导出）编排新剧情。

**技术方案**

- **空间端**：Kotlin Spatial Compose 6.3.4 Full Space（`com.pico.spatial:bom:6.3.4`）+ Cloud Crystal 平静高密风格；角色用低模 glTF/`pico-asset-library` CC0 资产 + 简单骨骼/BlendShape 表情；眼动经 Tracking Pack `EyeTrackingProvider` 与 OpenXR `XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking`（侧载 Full Space 申请 `EYE_TRACKING`/`ETFR` 权限，真机先用 `spacepro xr openxr-probe` 复核）；26 关节手追踪评分挥手、递物等社交动作。
- **临床指标管线**：客户端实时聚合 gaze 样本（时间戳、射线原点/方向、命中 AOI id、置信度），计算 AOI 停留比、eye-contact 连续时长、首次注视延迟、saccade 路径、共同注意（孩子注视方向与 NPC 指向射线/目标锚点的夹角时序）；会话数据本地 SQLite，看板端用 Canvas/Heatmap 渲染；指标定义参考 ABA/社交故事与眼动研究常用范式，报告明确「训练记录、非诊断」。
- **语音**：sherpa-onnx 儿童词表 ASR（复用 HoloVoice 已校验的 ARM64 引擎与模型打包脚本）+ Piper/Kokoro 儿童音色 TTS；噪音脱敏环节复用 HoloVoice 麦克风前台服务与 VAD 管线监测环境音量，渐进引入触发音。
- **剧情与智能**：剧本为节点 JSON（场景/角色/分支/触发条件/强化物/提示等级）；对话与剧情推理走端侧 Qwen2.5-3B（llama.cpp Vulkan/CPU Q4，RSS 约 2.3–2.8GB，守 Shared Space 内存红线）或经 `spacepro offline tunnel`/reverse tunnel 调 Mac 上 Persona/Buffin 本地 Agent（隐私、可定制、无云）。
- **伴侣与看板**：新 Go 守护 `littleeyed`（仿 gazedropd/netdeck 架构，建议 `:9620`，mDNS `_littleeye._tcp`）：六位配对码 + QR、WS 事件（`gaze.sample` 聚合、`npc.voice.amplitude`、`session.report`）、SQLite 多孩子档案、React 治疗师看板（热力图、趋势曲线、剧本编辑器、PDF/CSV）；手机附身页为 React 静态页 + WebAudio 振幅采集 → viseme。
- **安全与部署**：儿童数据本地存储、LAN 配对加密、默认不上云；单次 15 分钟、舒适暗角、家长陪同、Guardian 边界、内置时长限制；`spacepro xr a11y-audit` + spatial-lint 保证空间 UI 无障碍；ADB 侧载 APK，特教学校可无 GMS、无云、买断部署，`spacepro offline sideload` 与模型包分发。

**MVP 范围（1–3 天）**

- **Day 1**：单场景「小猫找星」Spatial Compose 切片——彩透房间 + 锚定小猫与星星 + 眼动射线 AOI 判定（眼/嘴/手/目标四区）+ dwell/捏合作答 + 星星强化与集星；眼动数据落本地会话日志。
- **Day 2**：gaze 指标实时聚合 + 会话报告页（眼接触时长、AOI 比、共同注意成功、提示等级）+ 一张 gaze heatmap 截图；Go 守护 + 六位码配对 + 家长手机附身页（按住说话 → 小猫口型/表情）。
- **Day 3**：治疗师单孩子看板（会话列表 + 趋势 + PDF/CSV 导出）+ 时长限制/家长门 + 30 分钟 soak；录制「孩子看小猫眼睛 → 星星亮起 → 妈妈手机配音」60–90 秒演示；剧本 JSON 化（仅本场景分支）。多场景扫描彩排场、节点编辑器、第二台 PICO 共练列二期。

**惊艳点**：「为了帮小猫，孩子第一次主动看向它的眼睛」是自闭症干预里最珍贵的瞬间，而系统把这个瞬间变成可测量、可回放、可给治疗师看的毫秒级数据；家长在厨房用手机附身角色配音则把「亲子」从旁观者变成剧中人，情感与传播双高（wow 9.4）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 侧载 Full Space 原始注视/AOI 在目标固件的权限与精度不确定 | Day 0 先做真机眼动探针（权限弹窗、注视射线频率/置信度、AOI 命中）；降级用 dwell 选择 + 头部朝向 + 手柄/语音；模拟器鼠标 gaze 兜底演示 |
| 自闭症儿童对头戴设备/全 VR/新环境焦虑 | 彩色透视保留真实房间与家长；264g 轻量 + 儿童额垫；从 2–3 分钟起步、可随时摘；高对比/减动态；不强制佩戴 |
| 临床指标被误读为诊断或疗效承诺 | 报告标注「训练过程记录，不构成诊断/疗效结论」；与治疗师共创指标与解读；机构版由专业人员配置剧本 |
| 眼动数据与儿童语音属高敏感个人数据 | 全本地 + LAN 加密 + 家长授权；不上云、不做账号体系；报告导出走局域网；审计访问 |
| 单场景之外内容生产成本高 | 剧本节点 JSON + 治疗师编辑器 + 真实场所扫描（SpatialMP4/彩透+Mesh）重排为彩排场；MVP 先证明闭环，内容包赛后扩展 |
| 孩子眼动校准不配合 | 游戏化校准（追星星 30 秒）+ 允许用头姿/捏合完成核心任务；指标缺失时不生成趋势结论 |

**挂靠项目 / 新仓库名建议**：眼动/手追踪/空间 UI 与装机自检挂 **`pico-space-pro-kit`**（`docs/CONTROLLERS_AND_TRACKERS.md`、`xr a11y-audit`、`spatial-lint`、`offline sideload`）；ASR/TTS/儿童语音与麦克风管线挂 **`holovoice-xr`**；QR+WS 配对与第一人称流复用 **`gazedrop-xr`** 模式与 `spacepro cast` FLV；本地剧情大模型挂 **`persona`/`buffin`** 隧道与 kit `offline-llm-pack`；新仓 **`Boulea7/littleeye-xr`**（头显 APK + `littleeyed` Go 守护 + 治疗师/家长 Web，建议 `:9620`，mDNS `_littleeye._tcp`）；报告落库可选挂 **`open-lark`**（dry-run + 授权）。

---

### Top 3 · GazeOS 眼动遥控器：消费级 PICO 变身万元眼控仪，用眼睛操控 Mac、手机与整个设备舰队

**编号 c14 ｜ 评分明细：wow 8.6/10（开放眼动 + 无障碍服务把消费级 PICO 变成万元眼控仪，并操控 Mac、手机和家电，硬核黑客与渐冻症家庭故事都有传播力，但眼控交互不够新鲜、演示链较长）· feasible 8.5/10（凝视 dwell 光标、眼动屏幕键盘与 Android AccessibilityService 全局点击都走已探测/文档化路径：EyeTrackingProvider、`settings put secure` 启无障碍、kit app-function/spacepro-sshd/MCP 控 Mac 与安卓，无模型训练且有模拟器鼠标模拟 gaze 的 10 秒离线演示兜底；主要不确定性是锁机固件上原始注视权限与手势注入的真机行为）· value 8.0/10（开源 MIT 眼动 dwell 光标 + AccessibilityService + ADB/SSH/MCP 设备舰队，可替代上万元 Tobii 眼控仪，对渐冻症/高位截瘫/脑瘫用户是救命级日常工具，社区影响力与大赛无障碍叙事极强，唯残障用户规模小、全局操控打磨量大）｜ 总分 25.1/30**

- **一句话卖点**：为渐冻症、高位截瘫、脑瘫等无法用手的用户，也为双手被占的开发者：PICO 开放的原始眼动加上自研 dwell 光标、眼动键盘和 Android 无障碍服务，让目光停留即点击、说话即指挥；经 ADB/SSH/MCP 它还能操控 Mac 三屏、任意安卓手机和家电——用眼睛打出「帮我给女儿打个视频电话」并自动拨通，开源替代上万元且只能控一台电脑的 Tobii 眼控仪。
- **目标用户**：ALS/渐冻症、高位截瘫、脊髓损伤、脑瘫、重度肌无力等手部运动障碍用户及其照护者与康复科/辅具中心；双手被占的开发者/主播/厨房场景用户；无障碍开源社区与辅助技术研究者；特教学校与残联辅具采购。

**核心体验流程（眼手交互）**

1. **校准与光标**：首次 30 秒五点眼动校准（凝视屏幕四角与中心），生成个人注视映射与 dwell 时长（0.8–1.2s 随校准自适应）；进入 GazeOS 桌面层后，自研 dwell 光标以注视点为中心显示进度环，环满即点击，注视目标放大 + 高亮；确认信号降级链为 dwell → 眨眼/下颌（`XR_BD_facial_simulation` 面部参数）→ 蓝牙/USB 无障碍大按钮（内核已核验 BT HIDP/UHID 与 USB HID）→ sherpa 语音。
2. **眼动打字**：眼动屏幕键盘（大键、 dwell 选词、眼动轨迹滑动可选）输入文字，Qwen2.5-3B 端侧或经 Mac 局域网做词预测/纠错；输入框内容可直接交给系统或任意 App；非言语用户可用凝视 AAC 词板 + TTS 发声。
3. **操控本机任意安卓 App**：GazeOS 内置 Android `AccessibilityService` 执行全局点击/滚动/手势，首次经无线 ADB 用 `settings put secure enabled_accessibility_services <pkg>/...` 免 root 启用；系统设置与 294 项 App 函数、语义动作走 `pico-space-pro-kit` 的 `spacepro-sshd :2222` + `pico-cli app-function/interact` + 64 项 MCP，使眼控超越本 App 可操作任意侧载 Android 应用（微信、电话、设置、视频 App）。
4. **操控 Mac/Windows 三屏与安卓手机舰队**：PICO 互联把 Mac/Windows 投为最多 3 块虚拟屏，GazeOS 把注视点映射到虚拟屏坐标，经 kit SSH/MCP 在 Mac 侧用 CGEvent/Accessibility 注入鼠标键盘（或 SSH + cliclick）；设备舰队经局域网 ADB 连用户安卓手机无线调试（ADB input/UHID/AccessibilityService 三级降级）；经 NetSight MR 的 mDNS/协议栈控制家电。
5. **凝视即 Agent 上下文**：复用 GazeDrop 已验证的凝视锁定交互为「注视目标 → Agent 代操作」：凝视代码区可把选区/屏幕区域封成 GazeDrop `.agctx` 胶囊投给本机 Persona/Claude 解释或修复；凝视任意屏幕区域可让 Agent 读 UI 树/截图并草拟操作。
6. **写操作审批与日常闭环**：提交、拨号、发送等写操作复用 GazeSign 式「阅读计时 + 凝视 + 语音」审批门，默认只生成草稿、人眼确认后执行；典型剧本「用眼睛打出『帮我给女儿打个视频电话』→ 系统打开通讯录 → 凝视女儿联系人 → dwell 确认 → 拨通」全程无手。

**技术方案**

- **眼控核心**：Spatial Compose `EyeTrackingProvider` + OpenXR 原始 gaze；自研注视稳定（One-Euro/卡尔曼）、dwell 状态机（进度环、误触回退、 dwell 时长个人化）、眼动键盘（Compose 自绘 + 词预测）；模拟器/无眼动设备用鼠标位置模拟 gaze 提供 10 秒可验离线演示模式（`spacepro xr emulator` 路径）。
- **Android 全局操控**：`AccessibilityService`（`dispatchGesture` 点击/滑动、`performAction`、读取 `AccessibilityNodeInfo` 语义树）；免 root 启用经 ADB `settings put secure enabled_accessibility_services` 与 `accessibility_enabled 1`（kit 可封装 `spacepro a11y enable`）；备选 `InputMethodService` 眼动输入法、ADB `input`、蓝牙 HID/USB HID 大按钮。
- **跨设备**：Mac 侧 Go/CLI 经 `spacepro` MCP（64 工具、读写分级、`--dry-run`/`--confirm`、统一信封）与 `spacepro-sshd :2222`（`ssh -R` 穿透）执行 CGEvent/AX 注入；Windows 侧 SendInput/UI Automation；安卓手机经无线 ADB（Android 16 mDNS 调试）+ UHID；家电经 NetSight `:9477` netdeck 协议。
- **语音与智能**：sherpa-onnx 离线语音命令/听写（HoloVoice 引擎）；词预测与纠错用端侧 Qwen2.5-3B Q4 或 Mac Ollama；Agent 代操作挂 Persona/Buffin，上下文用 `.agctx.json`。
- **可靠性与安全**：所有注入动作有可见光标/高亮与撤销；写/发/拨/支付类动作强制审批门 + 只增审计；默认只读，动作白名单；长驻先 `spacepro system phantom-fix`；MIT 开源、模型与配置本地。

**MVP 范围（1–3 天）**

- **Day 1**：眼动校准 + dwell 光标（进度环/自适应时长）+ 眼动键盘（含基础词预测）在 GazeOS 自有 Compose 界面跑通；模拟器鼠标 gaze 演示模式。
- **Day 2**：AccessibilityService 全局点击/滚动 + ADB 命令免 root 启用脚本；在 2–3 个真实 App（设置、电话/通讯录、一个视频 App）完成「凝视 → 点击 → 翻页」；封装 `spacepro gazeos` 启用/状态命令。
- **Day 3**：经 SSH/MCP 操控一块 PICO 互联 Mac 虚拟屏（注视映射 + 点击/打字）+ 「打字 → 拨号」端到端剧本 + 审批门；录制 90 秒「无手打电话」演示；30 分钟 soak。安卓手机舰队与家电控制、面部/下颌信号列二期。

**惊艳点**：把一台消费级、可侧载、约两千元价位段的 PICO 变成开源万元眼控仪，且不止控一台电脑而是整个设备舰队；「用眼睛打出给女儿的电话并拨通」是任何评委都能立刻理解的救命级场景，开源 MIT 对辅具社区的杠杆极大（wow 8.6、feasible 8.5，可行性为全卷最高之一）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 锁机固件上原始注视权限/手势注入行为不确定 | Day 0 真机探针；AccessibilityService 走标准 Android API 不依赖 root；dwell 光标在自有 UI 内 100% 可控，全局注入作为增强 |
| 眼动疲劳与误触（ALS 用户眼动能力可能退化） | dwell 时长/灵敏度可调 + 进度环 + 眨眼/大按钮/语音多级降级；提供扫描式（switch scanning）模式；关键动作二次确认 |
| 全局操控任意 App 的兼容性与崩溃 | 先覆盖高频 2–3 个 App 做精；UI 树语义 + 坐标双轨；动作超时/失败回滚；不做无人值守自动操作 |
| 跨设备注入涉及他人主机安全 | 仅配对用户自有设备；SSH/MCP 既有分级与 dry-run；写动作审批 + 审计；不向外部服务发送任何数据 |
| 目标用户获取与真机 UCD 难 | 开源发布 + 与辅具中心/ALS 协会/特教合作共创；模拟器演示让社区先验证；提供家属远程配置（kit 无线装机） |
| 与系统眼动/无障碍功能冲突 | 不替换系统无障碍，作为可共存的输入层；可一键停用 AccessibilityService；遵循 Android 无障碍规范 |

**挂靠项目 / 新仓库名建议**：眼动交互与稳定瞄准直接移植 **`gazedrop-xr`** 的 StageTracking 求交/驻留量产代码；跨设备控制全部走 **`pico-space-pro-kit`** 的 `spacepro-sshd`、MCP、`pico-cli app-function/interact`、无线桥与 `xr interact`；语音挂 **`holovoice-xr`**；设备发现/家电挂 **`netsight-mr`**；Agent 上下文挂 GazeDrop `.agctx` 与 Persona/Buffin；新仓 **`Boulea7/gazeos-xr`**（头显 APK + 可选 Mac/安卓侧注入适配器，MIT，包名 `dev.gazeos.xr`）；可作为本卷所有「无手」场景（EchoCane 语音、LittleEye 非言语 AAC、SilverBalance 跌倒 SOS）的共享输入底座。

---

### Top 4 · MemoryWeave 记忆坐标 / 家话 FamilyTongue：把老照片、胶片、方言与家人声音钉进老房子真实坐标的空间记忆馆

**编号 c18 ｜ 评分明细：wow 9.5/10（把老照片、8mm 胶片、方言和家人声音钉回老房子坐标，「走进 1978 年婚礼」式叙事极具泪点和转发潜力，空间记忆馆的文化独特性与画面感最高）· feasible 8.0/10（核心「家人手机网页上传照片/语音/短视频 → 六位码配对 → 钉到房间真实 WorldAnchor → 老人走到坐标用 HRTF 空间音频播放」几乎是 gazedropd 守护 + 零安装网页 + Spatial Anchor + HoloVoice 音频栈的重组，3 天可出完整情感闭环；胶片管线、方言 ASR 翻译与 2D→3D 纪录片是可整体砍到二期的大增量）· value 7.0/10（把老照片、胶片、方言原声与家人留言钉进老房子真实坐标，是空间计算独有的情感与文化保存价值，怀旧疗法叙事极具大赛和传播力；但使用偏 episodic、内容管线工程重、付费模式模糊）｜ 总分 24.5/30**

- **一句话卖点**：家人用手机浏览器在同一局域网把老照片、短视频、语音、8mm 胶片和方言故事钉到它发生的房间位置或旧物上；老人戴上 PICO 走到那个坐标，记忆就在真实墙面/物件旁亮起、用 HRTF 空间音频响起。早期认知症爷爷能「走进」1978 年婚礼对着场景讲述，系统把口述剪成有他原声的家庭纪录片；只会方言的奶奶和只会普通话的孙辈聊天，每句话自动锚成可「走回去听」的空间语库。
- **目标用户**：有早期认知症/阿尔茨海默老人的家庭（子女为主要操作者与付费者）、重视家族记忆与方言传承的家庭、养老院/记忆门诊/怀旧疗法（reminiscence therapy）照护者、地方文化与方言保护项目、影视/家庭纪录片爱好者。

**核心体验流程（眼手交互）**

1. **首次标定「记忆坐标」**：家人陪同老人戴 PICO 走一遍老房子，dToF 房间三维重建 + 持久 Spatial Anchor 建立「记忆坐标」（老厨房墙、门口、阳台、书柜、缝纫机、搪瓷缸）；用 `XR_PICO_spatial_image_tracking` 给搪瓷缸、老相框、药盒等旧物建图像模板，旧物入镜即识别并挂接记忆。
2. **家人远程写入**：子女用任意手机浏览器在家庭 Wi-Fi 打开零安装上传页（六位配对码，复用 gazedropd 的 mDNS + 配对 + HTTP/WS + SHA-256 落盘校验与 kit wireless 桥），录音、传照片/短视频并选择「钉在哪件物件/哪个坐标」；媒体经 daemon/ADB/SMB3/WebDAV/NAS/USB-C exFAT NVMe（RTL9210B 已验）落到头显本地，飞行模式可看。
3. **老人走到即回忆**：老人端是 Spatial Compose 大字体高对比零层级菜单，眼动 dwell 1 秒或凝视物件即自动播放原声；Media3 硬解视频，语音/视频从锚点位置做 HRTF 空间音频；「回忆漫游」按锚点顺序自动串播，角色/照片以等身立体画框浮在真实墙面旁，深度遮挡正确。
4. **AI 引导怀旧讲述**：本地 llama.cpp/Qwen2.5-3B（kit `offline-llm-pack`）或经 USB/ssh 隧道调 Mac 上 Persona/Buffin，把多条记忆串成「记忆散步」并给出怀旧疗法式结构化提问（「这台缝纫机是谁陪您买的？」）；sherpa ASR + CAM++ 声纹记录老人讲述并区分家庭成员，记录讲述时长、词汇丰富度、回忆清晰度趋势供家属/医生参考（非诊断）。
5. **方言空间语库与隔代对话**：FamilyTongue 复用 HoloVoice 已校验的 SenseVoiceSmall（原生含中/英/日/韩/粤语 yue）、X-ASR 流式与 CAM++ 声纹区分奶奶/爷爷/孩子；川渝/吴语等方言经 HY-MT1.5-1.8B 或局域网 Mac holovoice-worker 的 whisper/方言 ASR + Ollama 补位做方言→普通话/英语翻译；每轮对话的方言原句 + 译文 + 声纹 + 时间戳绑定当时 WorldAnchor 生成声音书签，孩子戴机走到锚点听奶奶原声、看逐字字幕，跟读用端侧语音对齐/DTW 给方言发音星级并按空间路线做间隔重复。
6. **胶片与远程共在**：Memory Reel 用 MS2130 UVC 采集棒或官方拓展坞 HDMI-In 接 8mm/Super8 扫描仪/老 DV/录像机（UVC 已验，需避 HDCP 与翻转坑），端侧 SpatialML 做人脸聚类（识别年轻时家人）、场景年代分类、照片背面 OCR，3B 模型或 Mac 大 VLM 生成每张素材的回忆引导问题与旁白草稿，老胶片以 4K HDR 空间巨幕/等身场景回放并还原空间音频，口述转字幕配进家庭纪录片；异地家人手机网页经 WS 同步老人当前凝视的锚点 ID，可实时录一段语音追加到同一坐标，远方留言以空间便签锚在照片旁；周末聚会多人轮流戴机走记忆路线，记忆日记可导出给照护者/医生。

**技术方案**

- **守护与同步**：新 Go 守护 `memorypind`（仿 `gazedropd`，建议 `:9630`，mDNS `_memoryweave._tcp`）：六位配对码、Ed25519/X25519 密钥、HTTP 上传 + WS 事件、SHA-256 内容寻址落盘、SQLite 元数据（锚点/媒体/声纹/会话）、审计日志；存储走头显本地 + NAS/SMB3/WebDAV + USB-C NVMe；远程子女经 kit 四层桥/Tailscale 访问，默认局域网。
- **空间端**：Spatial Compose 6.3.4 + WorldTrackingManager 持久锚点 + `XR_PICO_spatial_image_tracking` 图像模板；照片 2D→3D 用端侧轻量深度（MiDaS Small）生成视差/ MV-HEVC SpatialVideo 或简单分层画框；视频 Media3/MediaCodec 硬解；HRTF 空间音频复用 EchoCane 同源 spatializer；适老 UI 遵循 Cloud Crystal（正文 ≥17dp、热区 ≥60dp、高对比、语音优先、眼动 dwell + 捏合 + 手柄多模态）。
- **AI/语音**：HoloVoice 引擎（SenseVoiceSmall/X-ASR/CAM++/VAD）+ Piper/Kokoro；方言翻译 HY-MT1.5-1.8B 或 Mac worker；回忆引导与纪录片旁白用端侧 Qwen2.5-3B Q4 或隧道 Mac Persona/Buffin/大 VLM；人脸聚类用端侧 ArcFace/轻量识别 + 本地聚类（不上传人脸）；OCR 用 PaddleOCR-Lite。
- **胶片管线**：UVC/MS2130 采集（`CONFIG_USB_VIDEO_CLASS=y`）或官坞 HDMI-In；采集 → 去隔行/色彩修复（FFmpeg）→ 场景切分 → 聚类/分类/OCR → 空间回放；HDCP 源不可采，明确只接自有老设备。
- **部署与运维**：ADB 把老人桌面设为 kiosk、批量装机；子女经 `spacepro wireless bootstrap` 一次 USB 引导后远程 `offline sideload` 更新与推故事包；内容胶囊复用 GazeDrop `.agctx` 或小型 LAN 同步；数据全本地、无云订阅。

**MVP 范围（1–3 天）**

- **Day 1**：单房间 3–5 个持久锚点 + 手机网页配对上传照片/语音（六位码 + WS）+ 头显走到锚点显示大图画框并 HRTF 播放原声；眼动 dwell/凝视自动播放 + 大字体菜单。
- **Day 2**：「回忆漫游」锚点顺序串播 + 一段 Qwen/模板生成的引导提问 + sherpa 记录老人讲述并出文字稿；声纹区分两个家庭成员（CAM++ 简单分轨）。
- **Day 3**：方言句子绑定锚点生成声音书签（原句 + 字幕 + 普通话译文，先用预置方言句 + SenseVoice/规则翻译）+ 家长手机网页看记忆时间线与导出；录制「手机钉照片 → 老人走到厨房 → 照片亮起原声响起」90 秒演示。胶片采集、2D→3D 纪录片、远程共在同步列二期。

**惊艳点**：空间计算第一次让「记忆」有了地址——照片不再是相册里的缩略图，而是钉在它发生的那面墙、那件旧物旁；「走进 1978 年婚礼」与「走到灶台听奶奶的方言」是天然的泪点短视频，文化保存与怀旧疗法双重叙事（wow 9.5，全卷最高）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 认知症老人操作复杂、挫败感 | 零层级大字体 + 凝视自动播放 + 语音优先；kiosk 锁定；子女远程推「一张新记忆卡」；单次 ≤15 分钟、家属陪同 |
| 内容管线（胶片/方言/2D→3D）工程过重 | MVP 只保「手机上传 → 锚点播放」情感闭环；胶片与 AI 纪录片作为二期模块，先支持普通照片/视频/录音 |
| 老照片/人脸/家庭语音高度隐私 | 全本地 + LAN 配对加密 + 内容哈希；人脸聚类端侧；不上云、不做公开 UGC；导出由家属授权 |
| 怀旧疗法效果与认知趋势被误用为诊断 | 报告定位为「家属/照护者参考的记录」，趋势指标不做医学结论；与记忆门诊专业人员合作验证 |
| 方言 ASR 覆盖不足 | SenseVoice 已覆盖粤语等主要方言；小众方言走 Mac worker/人工字幕；系统支持手动校对字幕并回存 |
| 付费模式模糊、使用频次 episodic | 定位「家庭数字记忆资产」买断 + 机构（养老院/记忆门诊/文化馆）版；子女为操作者，赛事与公益传播获客 |

**挂靠项目 / 新仓库名建议**：配对/网页/守护架构直接复用 **`gazedrop-xr`**（`:9499`）与 **`netsight-mr`**（`:9477`）范式、**`pico-space-pro-kit`** 无线桥/离线模型包/USB-C 存储；语音识别、声纹、TTS、字幕挂 **`holovoice-xr`**；本地叙事 Agent 挂 **`persona`/`buffin`**；素材资产用 **`pico-asset-library`** 许可台账；新仓 **`Boulea7/memoryweave-xr`**（头显 APK + `memorypind` Go 守护 + 手机上传/看板 Web，建议 `:9630`，mDNS `_memoryweave._tcp`）；方言模块可独立为 `family-tongue` 子仓或 HoloVoice 方言包。

---

### Top 5 · SilverBalance 银发平衡道：追踪器太极/Otago 防跌量化 + TUG 风险报告 + 异地祖孙同框 + 帕金森冻结步态音乐

**编号 c17 ｜ 评分明细：wow 9.3/10（追踪器太极/Otago 评估、异地祖孙同框、帕金森冻结步态的戏曲节拍与踏石，每个片段都有具体人物和高情绪价值，是银发安全题材中最完整的刷屏候选）· feasible 6.0/10（适老大字 UI、TUG/30 秒坐站计时（HMD 6DoF+高度+深度）、地板光径锚点、LAN 周报 webhook 与跌倒确认流都可行且复用现有栈；但关节级 Otago/太极评分与帕金森 FOG 检测的核心依赖三颗 Motion Tracker 加 `XR_BD_body_tracking2`（硬件与真机扩展未确认），无配件降级后核心体验明显变粗，还叠了异地祖孙同框与节拍锁相）· value 9.0/10（循证 Otago/太极防跌加 TUG 等量化评估、200Hz 腰踝追踪、子女周报、异地祖孙同框与帕金森冻结步态节拍构成完整高付费意愿闭环，跌倒是老人伤害头号风险，大赛情绪分与商业纵深兼备）｜ 总分 24.3/30**

- **一句话卖点**：中国老人居家伤害头号风险是跌倒：给爸妈脚踝各绑一颗 27g 追踪器、腰间夹一颗，客厅地板亮起循证 Otago/简化太极光径，200Hz 关节数据自动完成 TUG、30 秒坐站、单脚站与步速评估，生成医生看得懂的角度曲线周报推给子女；异地祖孙各戴一台 PICO 把两个客厅合成同一空间一起打太极，老人滑倒家庭群秒收告警；帕金森爷爷走到门框「钉住」时，自适应戏曲节拍加地面踏石 3 秒解开冻结。
- **目标用户**：60+ 居家老人（防跌训练、太极爱好者、帕金森/卒中后平衡障碍）、为父母付费并接收报告的子女、社区卫生中心/康复科/养老机构治疗师、异地隔代家庭；也覆盖 VR 健身爱好者与亲子太极场景。

**核心体验流程（眼手交互）**

1. **上门引导与标定**：首次由子女用 `spacepro wireless bootstrap` 做一次 USB 引导，之后在自己 Mac 经无线 ADB 用 `spacepro offline sideload` 远程装/更新 APK、推离线课程包与模型；父母端只看到一张「儿子寄来一节新课」卡片，凝视两秒即开始；首次用 dToF 扫描客厅，把 Otago 路线（脚跟脚尖走、单腿站、坐站、侧向迈步）与简化太极步伐点锚定在真实地板光径上，自动避障并以彩色透视保留真实沙发家具防摔。
2. **跟练与实时纠错**：踝+腰 Motion Tracker 经 `XR_BD_body_tracking2` 取 24 关节（骨盆根节点对弯腰/扭胯/深蹲/坐姿最稳），裸手 26 关节补太极云手；训练中身旁叠加与真实动作对齐的虚拟骨架（可替换为患者上周最佳回放），实时判关节角度/幅度达标、重心摆动轨迹、步幅、步频、左右不对称与节奏；HyperSense 震动给节拍与重心提示，难度自适应；无 Tracker 时降级为头显 6DoF（头高/朝向/位移）+ 手柄 + 裸手的粗粒度判定。
3. **月度评估套件**：每月自动执行 Timed Up-and-Go（HMD 6DoF + 深度测位移与计时，对照 TUG >13.5s 等公开阈值给风险分级）、30 秒坐站、单脚站立时长、步速；从追踪器时序算摇摆；导出 PDF/CSV（含关节角度曲线）经局域网 Go daemon 推子女手机/Webhook（Bark/Server 酱/家庭群机器人/OpenLark，外发需授权），连续未练或平衡退化自动提醒。
4. **隔代同堂**：按 `mrplay-kit`/`mrplayd` 房间码（局域网优先，异地走 kit 无线桥/Tailscale）同步两端 24 关节骨架与关键锚点到同一坐标系，双方以半透明点云/全息分身出现（老人戴头显、孙子可先用手机/网页副场），太极/平衡动作给跟拍重合度打分与红绿对比；儿童端内置太极模仿赛、空间成语寻宝与用眼距离/时长提醒。
5. **BeatStep 帕金森模式**：踝+腰追踪器 + 头显 IMU 端侧混合（阈值特征 + 轻量 ONNX）实时检测步频/步长/双脚停滞/震颤频谱与冻结步态 FOG；音乐引擎用本地节奏库与患者熟悉老歌/戏曲，锁相环让 tempo 跟随实时步频，正常行走轻轻托底，一旦检测冻结或步幅骤降立即切强节拍 + 低频重音；Full Space 在真实地板锚定按理想步长生成的发光踏石/脚印随节拍呼吸，转弯与门框（FOG 最高发场景）自动生成转弯节奏与门框锚点；提示走头显空间节拍 + 双柄 HyperSense + 口袋手机马达三通道；冻结次数/时长、步速、节拍对齐率经 LAN 同步家属与康复师并导出 CSV。
6. **跌倒安全闭环**：三级跌倒判据（失重 → 撞击姿态 → 静止确认，融合头显 IMU + 腰部冲击 + 深度/光流「视角坠地」+ NPU 姿态）压低误报；触发后头显眼动 dwell 大按钮/语音「救命」本地 SOS 与 30 秒取消窗，无响应经 LAN webhook 推家庭群并附最后位置与骨架快照；父母端大字号 Cloud Crystal（正文 ≥17dp、热区 ≥60dp）、Piper/Kokoro 离线中文与方言语音、眼动凝视+捏合+语音+手柄多模态降级（无手柄可全程）、单次 15 分钟、家长陪同与 Guardian 边界、数据本地无云无订阅。

**技术方案**

- **身体感知**：PICO Motion Tracker 三节点（双踝+腰）经 `XR_BD_body_tracking2`/`XR_BD_motion_tracker`（运行时用 `examples/openxr-native/openxr_probe.cpp` 复核扩展）；24 关节索引与角度计算按 `docs/CONTROLLERS_AND_TRACKERS.md`；One-Euro 滤波；头显 6DoF + IMU 做降级与跌倒；视觉姿态可选 `examples/spatialml-litert` 的 MoveNet/RTMPose Int8（外接 UVC/旧手机节点见 ShadowCoach）。
- **训练引擎**：规则状态机（Otago 动作的角度/时长/次数阈值，阈值可由治疗师配置）+ 轻量时序 ONNX（FOG/震颤/代偿）；ghost 骨架用 Spatial Compose 渲染并与真实关节对齐（锚点 + 标定偏移）；节拍引擎用 WebAudio/Oboe 调度 + 锁相环（步频估计 → tempo 平滑跟随）；触觉 HyperSense PCM 节奏与纠错编码。
- **评估与报告**：TUG/坐站/单脚站计时用头显位姿时间戳 + dToF 地面平面；SQLite 存会话/关节曲线/评估；Go daemon（建议并入 `mrplayd` 或新 `silverbalanced` `:9640`）生成 PDF/CSV 与局域网看板；Webhook 外发走授权配置（默认只局域网）。
- **多人同框**：复用 mr-games 卷建议的公共层 `mrplay-kit`/`mrplayd`（mDNS `_mrplay._tcp`、六位房间码、WS JSON 信封、主机权威、断线快照），骨架数据 30Hz 压缩传输；异地经 kit 隧道/Tailscale；手机副场用 React + Three.js 点云分身。
- **运维**：kit `spacepro wireless bootstrap` + `offline sideload` 远程更新、`xr capture-shot/capture-video` 远程看画面排障、support-bundle 拉取；ADB kiosk 桌面；课程包/模型经 `push-offline-models` 式脚本分发。

**MVP 范围（1–3 天）**

- **Day 1**：适老大字主菜单 + 客厅 dToF 地面标定 + 地板光径锚点（一条坐站/单腿站路线）+ 头显 6DoF 降级判定（坐站次数用头高变化、单脚站用时长/姿态）+ 手柄震动节拍；无 Tracker 可完整演示。
- **Day 2**：TUG 计时（起点/终点锚点 + 头显位移计时）+ 30 秒坐站计数 + 评估结果卡与 PDF/CSV 周报（曲线用合成/真机头高数据）+ Go daemon 局域网子女看板与 webhook 草稿（不实际外发）。
- **Day 3**：若 Tracker 在手接 `XR_BD_body_tracking2` 出 24 关节角度与 ghost 骨架叠加 + 一个 Otago 动作（坐站）角度达标判定；录制「光径跟练 → TUG 报告 → 子女手机收到周报」90 秒演示 + 30 分钟 soak。FOG 音乐锁相、祖孙同框、跌倒 SOS 列二期（跌倒判据可先做头显 IMU 单通道演示）。

**惊艳点**：「客厅地板亮起循证训练光径，200Hz 关节数据自动完成医生看得懂的 TUG 评估，周报推给异地子女」把防跌从「提醒老人小心」变成可量化、可干预、可远程守护的闭环；帕金森爷爷在门框冻结时被戏曲节拍和发光踏石 3 秒解开，是全卷最具体的高情绪场景（wow 9.3、value 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| Motion Tracker/`XR_BD_body_tracking2` 真机扩展与到货状态未确认 | MVP 全程头显 6DoF+手柄+裸手降级可演示；Tracker 作为增强路径 Day 3 探测；无配件时明确标注粗评 |
| 关节评分/FOG 检测的临床准确性 | 规则阈值参考公开 Otago/TUG 文献并由治疗师配置；FOG 模型只做提示不做诊断；与康复机构共创标定；报告注明非医疗结论 |
| 跌倒误报/漏报与 SOS 责任 | 三级判据 + 30 秒取消窗 + 多通道确认；SOS 仅通知预设家属；不承诺替代紧急服务；隐私快照需授权 |
| 老人佩戴负担与安全 | 264g 眼镜 + 计算盒腰带；彩透可见真实环境 + Guardian + dToF 避障；单次 15 分钟；家属陪同首次；大字号语音优先 |
| 异地祖孙同框网络与工程 | 先局域网 mrplayd 同框；异地走 kit 隧道且只传骨架不传视频；手机网页副场降低双头显门槛 |
| 外发周报/家庭群消息的授权与隐私 | 默认局域网看板；Webhook（Bark/机器人/OpenLark）需子女显式配置与授权；数据本地、可导出可删除 |

**挂靠项目 / 新仓库名建议**：身体追踪/触觉/硬件事实挂 **`pico-space-pro-kit`**（`docs/CONTROLLERS_AND_TRACKERS.md`、`examples/controller-tracker-harness`、`examples/openxr-native`）；多人房间层挂 mr-games 卷提议的公共仓 **`Boulea7/mrplay-kit`**（`mrplayd :9600`）；语音/方言 TTS 挂 **`holovoice-xr`**；远程装机/排障/桥接挂 kit wireless/xr 命令；新仓 **`Boulea7/silverbalance-xr`**（头显 APK + `silverbalanced` Go 守护/看板，建议 `:9640`，mDNS `_silverbalance._tcp`）；与 REST `RehabGhost 复健镜` 共用动作判定引擎，建议同一仓库的「康复课程」模块。

---

### Top 6 · FocusField 专注结界：眼动守场 + 只擦除干扰源的 MR 遮挡舱 + 跨设备/课堂治理

**编号 c13 ｜ 评分明细：wow 9.2/10（捏合后用深度磨砂面板逐件擦除床、手机和室友屏幕，三秒 MR 奇观就能讲清专注结界，学生与打工人共鸣强，课堂设备所有者治理还能引发教育圈讨论）· feasible 8.0/10（深度对齐磨砂/渐变遮挡面板、凝视守场、4-7-8 呼吸光球与 20-20-20 远处锚点全是成熟 Spatial Compose/Anchor 能力，Mac 专注/Shortcuts 与安卓勿扰经 kit 已有通道；DeviceOwner 系统级挂起游戏包是课堂部署增量，粗粒度面板的深度对齐真机微调即可支撑演示）· value 7.0/10（深度对齐的 MR 磨砂遮挡舱只擦除干扰源、保留真实书桌，是最能体现空间计算独特性的专注体验，学校 DeviceOwner 系统级挂起应用有真实 B2B 采购；但戴头显学习场景别扭，个人留存与校园渠道均需验证）｜ 总分 24.2/30**

- **一句话卖点**：捏合一下，宿舍里的床、室友游戏屏和亮通知的手机被磨砂面板按深度逐件「擦除」，真实书桌、台灯、水杯和三块 Mac 屏全部保留，世界瞬间成了图书馆单人隔间；视线一走神，结界边缘荡开呼吸光把你牵回。开始深度工作的同一秒，Mac 专注模式、飞书通知和手机勿扰全部静默；学校版一条 ADB 把头盔变成设备所有者，上课系统级挂起所有游戏短视频，老师 Mac 看全班注意力曲线。
- **目标用户**：大学生/考研考公人群（宿舍/自习室干扰）、天天开会与深度编码的互联网打工人、自由职业者与 ADHD 倾向人群；中学/高校与培训机构的课堂管理（FocusForge 课堂版）、机房/图书馆等需要专注治理的机构；PICO 开发者大赛与教育科技评委。

**核心体验流程（眼手交互）**

1. **建场与标定**：戴上 PICO 进入 FocusField，SceneMesh + SpatialML 语义分割识别床、手机、室友游戏屏等干扰物，dToF 对齐后在每个干扰物前方生成不透明磨砂/渐变几何面板（虚拟围板落在干扰物前方、与真实物体稳定对齐，<10ms VST 合成层覆盖）；真实书桌、台灯、键盘与 PICO 互联的三块 Mac 虚拟屏保留可见；用户捏合调整结界边界（按桌面半径自定义）与磨砂强度，边界带呼吸质感。
2. **开工联动**：凝视「开始专注」dwell 或捏合确认，同一契约经 `spacepro` MCP/CLI 与 tailcat 回环调 Mac 专注模式/Shortcuts/AppleScript 静默通知、经 ADB 连局域网安卓发 zen_mode/勿扰、经 pico-cli App Functions 收通知/控媒体；仓库佩戴在线保活脚本保证头显与主机通道；可选局域网自习室让同学 Mac 共享番茄钟状态（mrplayd 房间码）。
3. **眼动守场**：EyeTracking 统计注视离开学习区与任务窗的时长、眨眼频率与注视分散度；6DoF 头位持续算颈俯仰角与低头时长；走神超阈值时不弹刺耳通知，而是结界边缘涟漪 + 中央 4-7-8 呼吸光球引导（吸气 4s/屏息 7s/呼气 8s 动画），同时空间音 + 手柄轻震；20-20-20 时在真实房间 6 米外（窗边/墙面锚点）投放注视目标，用眼动确认远处对焦。
4. **空间屏与姿态引导**：自有 Spatial 面板自动排布到平视高度，PICO 互联三屏按深度头位摆到视线正前/一臂距离/上沿齐眼，并给出串流屏调高/视距校准；按低头角/视距实时给姿态引导线与屏高提示；45 分钟触发带评分的颈肩复位。
5. **课堂治理（FocusForge）**：新机/恢复出厂后用 `adb shell dpm set-device-owner` 让自研 APK 成为设备所有者；上课开始用 `DevicePolicyManager.setPackagesSuspended` 系统级挂起短视频/游戏包并静默通知，下课一键解除、设备归还即恢复；老师 Mac 经局域网看板看班级聚合专注/坐姿曲线（眼动是否在任务窗、漂移时长、眨眼端侧聚合成专注度），触发任务面板呼吸光与「回到这里」空间光点；AI 答疑可挂 Persona/Buffin 空间客户端。
6. **收工报告**：结束生成专注时长、走神曲线、眨眼疲劳、颈椎负荷（低头时长/角度积分）与 3D 注意力回放；报告可导出，个人版存本地，课堂版经局域网 Go 守护汇总（不含原始眼动画面，只存聚合指标）。

**技术方案**

- **遮挡渲染**：Spatial Compose Full Space + 深度测试/深度纹理对齐；磨砂面板用半透明 + 模糊 shader（AGSL/GLSL 或 Compose RenderEffect 思路）覆盖干扰物屏幕区域，面板位姿由 dToF 网格 + 语义分割框反投影；粗粒度 MVP 可用「按语义类别 + 手动框选」的对齐 quad，真机微调深度；注意 VST 合成延迟与对齐（参考 `examples/stereo-viewer` 相机栈与 `<10ms` VST 公开指标）。
- **感知**：SceneMesh 平面/网格 + SpatialML 语义分割（轻量 Seg 模型 Int8 NPU）识别干扰类别；眼动 `EyeTrackingProvider` 注视射线与任务面板/学习区求交（移植 GazeDrop 求交）；头姿俯仰由 `HMDTrackingProvider` 计算；照度可选 `XR_PICO_light_estimation`。
- **跨设备契约**：全部走 kit 既有通道——`spacepro` MCP/CLI（Mac 专注/Shortcuts/AppleScript 动作映射、`--dry-run`）、ADB 安卓 `settings`/zen mode、`pico-cli app-function`（294 项）、PICO Connect 三虚拟屏；联动动作有超时与回滚；课堂 DeviceOwner 用 Android `DevicePolicyManager`（setPackagesSuspended、setUninstallBlocked 等），部署文档含 `dpm set-device-owner` 前置条件（无已有账户/设备所有者）。
- **看板与多人**：Go 守护 `focusfieldd`（建议 `:9650`，mDNS `_focusfield._tcp`）+ SQLite + React 老师看板；自习室状态经 mrplayd 式 WS 房间；数据聚合最小化。
- **无障碍与舒适**：呼吸光球/光带替代警报音；高对比/减动态模式；热区 ≥60dp；单次专注块 25–45 分钟 + 强制休息；`spacepro xr a11y-audit`。

**MVP 范围（1–3 天）**

- **Day 1**：单书桌场景——dToF/平面标定 + 手动/语义框选 2–3 个干扰物（手机、虚拟室友屏）生成深度对齐磨砂遮挡面板，捏合调边界/强度；真实书桌与一块 Mac 虚拟屏保留。
- **Day 2**：gaze 守场（注视离开任务区计时）+ 走神涟漪与 4-7-8 呼吸光球 + 20-20-20 远处锚点眼动确认 + 头姿低头角提示；开工联动一个 Mac 专注模式切换与一个安卓勿扰（经 kit 命令，dry-run 先行）。
- **Day 3**：收工专注报告（时长/走神曲线/低头负荷，本地 JSON + 简单图表页）+ 录制「捏合擦除干扰 → 结界呼吸 → 联动静默」60 秒演示 + soak；课堂 DeviceOwner 挂起 1 个测试包的命令流与老师看板聚合页列 Day 3 可选/二期。

**惊艳点**：「捏合一下，床和室友的游戏屏被逐件磨砂擦除，真实书桌和三块屏保留」是三秒就能讲清的 MR 独有奇观——不是把世界调暗，而是按深度和语义精确「擦掉」干扰源；课堂设备所有者系统级挂起游戏则提供了教育圈讨论度与 B2B 叙事（wow 9.2）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 磨砂面板与真实干扰物深度对齐漂移/穿帮 | dToF 网格 + 每会话标定 + 面板略大于目标 + 边缘羽化；MVP 支持手动微调；对齐不佳时降级为整体柔和暗角 |
| 戴头显学习本身别扭、长时间不适 | 定位「深度工作 25–45 分钟块」而非全天佩戴；264g + 坐姿 + 颈姿提醒；也提供不戴头显的 Mac 看板/手机模式 |
| 眼动专注度指标不科学/隐私敏感 | 只做自我管理参考，不做评价诊断；课堂只存聚合曲线、不存原始 gaze/画面；家长/学校告知与授权 |
| DeviceOwner 部署门槛与合规（学校设备归属） | 仅在学校自有/恢复出厂设备上启用；提供部署脚本与解除流程；学生个人设备不走 DeviceOwner |
| 跨设备联动失败或误静默 | 动作白名单 + dry-run + 状态回执；失败不阻断专注；所有联动可一键关闭 |
| 与「屏幕使用时间/专注模式」系统功能竞争 | 差异化在 MR 遮挡舱 + 眼动守场 + 课堂治理；开源 + 与系统专注模式互补而非替代 |

**挂靠项目 / 新仓库名建议**：空间渲染/眼动/锚点挂 **`pico-space-pro-kit`**（Spatial Compose 路线、`examples/stereo-viewer`、`xr a11y-audit`、spatial-lint）；跨设备控制走 kit MCP/SSH/ADB 与 App Functions 目录；凝视交互移植 **`gazedrop-xr`**；自习室房间层挂 **`mrplay-kit`/`mrplayd`**；新仓 **`Boulea7/focusfield-xr`**（个人端 APK + `focusfieldd` 看板/课堂服务，建议 `:9650`，mDNS `_focusfield._tcp`）；课堂版可作为同一 APK 的 `FocusForge` 设备所有者模式。

---

### Top 7 · DeskDragon 桌前小龙：锚在书桌上、用 dToF 和眼动盯孩子写作业的近视防控养龙伙伴

**编号 c11 ｜ 评分明细：wow 8.5/10（桌前小龙把坐姿、距离、光线和远眺休息变成养龙进化，亲子冲突与家长周报天然适合转发，演示可爱易懂，但姿势提醒本身不算全新概念）· feasible 8.5/10（核心感知全是标准传感器加规则：头姿俯仰角、dToF 眼书距复用 spatial-measure、20 分钟远眺锚点与眼动验证、照度可选；小龙养成是 Spatial Compose 内容加 pico-asset-library 现成资产，家长周报直接复用 mDNS+六位码配对网页框架，无新 ML，3 天可做精书桌单场景）· value 7.0/10（近视防控踩中家长焦虑与政策方向，眼书距离/照度/低头角全规则化可快速落地，书桌小龙养成和家长周报有日常黏性；但孩子戴头显写作业行为阻力大，且廉价坐姿提醒器竞争众多）｜ 总分 24.0/30**

- **一句话卖点**：把家长吼一百遍的「坐直、离远点、20 分钟休息」变成一只住在书桌上的空间小龙：它用深度量眼书距离、用眼动估视距疲劳、用光感测照度、用头姿测低头角，距离过近就推书 + 软声嘟囔，20 分钟在真实 6 米外窗边放发光远眺岛、眼动验证远眺才长鳞片；家长手机周报写着「眼书距离达标率 92%、主动远眺 3 次」——亲子坐姿战争变成孩子主动养龙。
- **目标用户**：6–12 岁小学生及其家长（近视防控焦虑最强）、家长群/家委会与小学/托管班、儿童护眼产品与视光中心；也适合做 PICO 亲子向商店内容与大赛「社会价值」叙事。

**核心体验流程（眼手交互）**

1. **书桌安家**：孩子写作业时戴上 PICO，彩色透视呈现真实书桌与作业本；Spatial Compose 小龙经持久 WorldAnchor 钉在书桌一角（Cloud Crystal 平静高密风格、可进化换皮，资产取自 `pico-asset-library` CC0 或自研低模）；首次用三点/平面标定书桌平面与书本位置，设置孩子身高与座椅；264g 轻量机身 + 电动 IPD 58–72mm + 儿童额垫，内置单次佩戴 ≤40 分钟模式。
2. **多模感知盯姿势**：dToF + 空间网格测眼睛到书本距离（<33cm 预警，复用 `spatial-measure` 射线-平面求交与米制换算）；双眼眼动射线交汇估计注视距离与辐辏负荷、累计近距作业时长；`XR_PICO_light_estimation`/相机曝光元数据估桌面照度（<300lux 提醒开灯）；头部 6DoF 俯仰角测低头角度（>40° 持续即干预）。所有判定为规则 + 阈值，可由家长校准。
3. **游戏化温柔干预**：距离过近时小龙做推书动画 + 柔和空间语音（Piper/Kokoro 儿童音色，不用刺耳警报）：「再远一点点，小龙的鳞片才会亮哦」；低头过久小龙爬到作业本旁做伸展示范；照度不足时小龙指向台灯并发光提示。
4. **20 分钟远眺任务**：每 20 分钟触发 20 秒远眺，在真实房间 6 米外（窗边/墙面锚点，dToF 确认距离）放发光「远眺岛」；眼动验证辐辏变远/注视远处目标持续若干秒才给成长值，孩子可捏合给小龙喂食/换装。
5. **养成与家长周报**：坐姿、光线、按时休息累计龙鳞与进化阶段（蛋→幼龙→飞龙，皮肤/场景可换）；家长端复用 GazeDrop/HoloVoice 已验证的 mDNS + 六位配对码局域网零安装网页框架，看每日眼书距离达标率、低头时长分布、休息完成率、照度记录并设奖励目标；数据全本地、不做医疗诊断，报告注明护眼建议参考。
6. **家长协同与边界**：家长手机可录一段鼓励语音，小龙在孩子完成目标时播放（复用配对 WS 音频推送）；到时长小龙温柔提示结束并引导摘机；`spacepro xr a11y-audit` 保证大字/大热区/减动态；ADB 侧载分发，家庭无云可用。

**技术方案**

- **感知规则引擎**：Kotlin/Spatial Compose 订阅 `PlaneTrackingManager`/Mesh 与 `HMDTrackingProvider`；眼书距 = 头部位姿到书本标定平面的最近距离（或 gaze 射线与书平面交点距离）；低头角 = 头部前向向量与重力/桌面法向夹角；照度用 `XR_PICO_light_estimation` 或相机曝光/亮度统计；眼动辐辏用双眼 gaze 射线最近交汇距离（`EyeTrackingProvider`）；阈值与持续时间做成可配置规则表 + 迟滞防抖。
- **内容与养成**：Spatial Compose 动画状态机（推书/伸展/欢呼/睡觉）+ 粒子 + 空间音频；养成数据（龙鳞/进化/连续天数）本地 DataStore/SQLite；资产用 `pico-asset-library` 许可台账内 CC0 低模或自研；家长网页为 React + Go 守护（复用 gazedropd 模式，建议 `deskdragond :9660`，mDNS `_deskdragon._tcp`）。
- **语音**：Piper/Kokoro 儿童音色离线 TTS；家长录音经 WS 推送为空间音频；可选 sherpa 儿童语音做「小龙问答」。
- **合规与安全**：明确「习惯养成工具、非近视治疗/医疗设备」；单次 ≤40 分钟、休息强制；儿童数据本地、LAN 配对、不上云；高对比/减动态/音量上限；`spatial-lint` + a11y-audit。

**MVP 范围（1–3 天）**

- **Day 1**：书桌平面标定 + 小龙锚定在桌角（待机动画）+ dToF/头姿规则：眼书距 <33cm 与低头 >40° 持续 3s 触发小龙推书动画 + 一句 TTS；状态日志记录。
- **Day 2**：20 分钟计时 + 6 米远眺岛锚点 + 眼动/头姿确认远眺完成 + 龙鳞成长与进化（2–3 阶段）；照度粗估与开灯提示（可选）。
- **Day 3**：Go 守护 + 六位码家长网页（当日达标率/低头分布/休息次数图表 + 奖励目标设置 + 一条家长录音推送）；录制「太近→小龙推书→远眺岛→长鳞片→家长周报」60 秒演示 + soak。多孩档案、班级版、与视光中心数据对接列二期。

**惊艳点**：把家长每天重复一百遍的「坐直、离远点」变成孩子主动维护的养龙游戏，干预动作是可爱角色的推书与嘟囔而非警报；家长周报把不可见的坐姿变成「达标率 92%」的可分享成果，亲子冲突转化为合作（wow 8.5、feasible 8.5，是本卷确定性最高的教育切片之一）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 孩子戴头显写作业不现实/影响写字视野 | 彩透 + 桌面微缩/角落角色不挡作业本；MVP 用「写作业时段间歇佩戴」（每 20 分钟一段）而非全程；也可挂在桌面支架/由家长持有做扫描 |
| 距离/角度测量误差导致误提醒 | 复用 spatial-measure 已验证求交 + 标定 + 迟滞阈值；首次家长校准；误提醒可「知道了」并反馈调阈值 |
| 近视防控宣称的医疗合规 | 只做坐姿/休息/光照习惯提醒，不宣称防控/治疗近视；文案与报告加免责；建议结合户外与医学验光 |
| 廉价坐姿提醒器/手环竞争 | 差异化在 MR 角色养成 + 眼动辐辏/远眺验证 + 家长周报 + 空间锚点；开源/买断 + 内容更新 |
| 儿童长时间佩戴与视力负担 | 严格时长 ≤40 分钟、20-20-20、舒适 IPD/额垫、家长陪同；到点强制结束 |
| 家长配对与部署门槛 | 复用 kit 无线装机与 mDNS 六位码；提供「扫码即看周报」零安装页；ADB 批量装给托管班 |

**挂靠项目 / 新仓库名建议**：测距与平面求交直接复用 **`pico-space-pro-kit`** 的 `examples/spatial-measure` 经验与 `spacepro xr` 自检/lint；配对网页框架复用 **`gazedrop-xr`**/NetSight 守护范式；TTS 挂 **`holovoice-xr`**；角色资产用 **`pico-asset-library`**；新仓 **`Boulea7/deskdragon-xr`**（头显 APK + `deskdragond` 家长看板，建议 `:9660`，mDNS `_deskdragon._tcp`）；与 CharacterSprout 共享「儿童桌面空间引擎」与家长伴侣协议，建议两仓共用 `kids-desk-core` 库。

---

### Top 8 · CharacterSprout 字灵工坊 / CraftGhost：长在真实书本、玩具与手工材料上的儿童桌面识字阅读与分步手艺私教

**编号 c24 ｜ 评分明细：wow 9.0/10（金色幽灵手纠正笔顺、字块相撞长出日月场景、绘本角色从书页站起来，每个镜头都可爱且可截图，家长和老师圈层极易转发，是儿童教育方向最有画面感的候选）· feasible 7.0/10（《描图桌》三点非共线平面标定与锚点恢复经验可直接挂，精选汉字的笔顺 DTW 加金色幽灵手叠加、少量字源微场景与家长朗读报告 3 天能做精；但空中手写识别、绘本页码图像匹配、手工步骤状态判定都需要模型或训练数据，汉字/绘本/手工/玩具剧场四模式齐开必然稀释单体验质量）· value 8.0/10（金色幽灵手在真实田字格/纸面上逐笔顺纠错、字源微缩剧场、绘本角色长出书页与折纸同坐标师徒手，切中中国家长最高频付费的识字阅读赛道，老师作者工具和学校分发放大商业与开源课程价值，大赛 Demo 魔法感强）｜ 总分 24.0/30**

- **一句话卖点**：孩子伸食指在空中写「明」，笔顺错了金色幽灵小手在他手边慢慢重写；跟对的刹那「日」「月」发光字块撞在一起，书桌上长出日月同升的微缩夜空。翻开真实绘本，3 秒认出页码，读错的字在纸面柔光提示、插图角色从书里站起来演故事，爸妈扫码录的声音立刻变成角色配音；折纸、串珠时半透明幽灵手在你自己的材料上同坐标演示下一步，摄像头确认做对才放行——真实材料的触感加 MR 的「师徒同手」，大班课每个孩子都像有一对一老师，同一引擎还能给老人做捏折串精细动作康复。
- **目标用户**：4–10 岁儿童与家长（识字、阅读、幼小衔接、手工）、小学语文/幼儿园老师与教培机构（课程包与作者工具）、特教与作业治疗场景的手部精细动作训练（含老人康复）、PICO 大赛评委与教育应用商店编辑。

**核心体验流程（眼手交互）**

1. **桌面标定与模式选择**：孩子在真实书桌前坐下，系统用 dToF/平面追踪与三点非共线标定（复用《描图桌》Corner 标定与锚点恢复经验、`spatial-measure` 求交）把书桌、书页、手工材料锚定为空间平面与持久 WorldAnchor；凝视主菜单选择「字灵（汉字）/绘本（故事）/手艺（手工）/玩具剧场」模式，捏合确认；264g 轻量 + 桌面微缩模式防眩晕，20 分钟强制休息。
2. **汉字模式 CharacterSprout**：dToF 拟合的书桌平面上锚定立体田字格；孩子用裸手食指或手柄在格内书写，OpenXR 26 关节取指尖轨迹，端侧笔顺判定（轨迹重采样 + DTW 与标准笔顺模板比对，必要时 SpatialML/NPU 跑手写识别）；错笔/倒笔顺不打叉，而是召唤金色透明幽灵手在同一田字格慢演正确笔顺；写对后触发「字源造境」：预置字源库 + 经 kit 桥调 Mac 侧 Qwen 生成甲骨文→金文→楷书演变小剧场，字义化作 Form.Volumetric 微缩场景锚在桌面（「山」是可环绕小径山峰、「水」是流动河流、「休」是人靠树旁、「明」是日月同升）；孩子捏合拖拽部件组字（日+月=明、木+木=林）并与场景互动；眼动注视停滞点判断困惑并动态降难度。
3. **绘本模式 StorySprout**：用 VST 帧经 RelaxMR/NPU 跑轻量 OCR 加绘本插图图像嵌入匹配（每页画面独特比纯文字更稳）识别读到哪页，结合 dToF 把书页锚定空间平面；头显麦克风采儿童朗读，sherpa-onnx 中文/英文儿童语音模型做逐字对齐、错读漏读与流利度评分（挂靠 HoloVoice 已验证端侧 ARM64 ASR 与模型打包）；难词在纸面坐标浮起高亮，空间角色做口型示范并用端侧 TTS 发音；识别到的插图角色用 Spatial Compose/WebSpatial 生成低模 3D 形象从书页长出按原文演一小段，孩子可绕到侧面观看、裸手捏合互动；页末理解小问答用眼动 + 捏合作答。
4. **手工模式 CraftGhost**：用 NPU 状态识别判定当前步骤与典型错误（「纸已对折」「鹤头未翻折」），Spatial Compose 渲染半透明幽灵手/幽灵工件经 Spatial Anchor 与用户手中真实材料同坐标对齐（示范叠加在自己纸面上而非屏幕里），关键步可切第一/第三人称幽灵视角；拓展坞全功能 USB-C 外接俯视文档相机或 USB 显微镜（UVC，Android 可直接开外置摄像头，MS2130 链路已验）补眼部视角看不清的剪纸/串珠/书法细节，老师端可用拓展坞接实物展台录制示范；摄像头确认步骤通过才放行下一步。
5. **玩具剧场 StoryWeave 与家长协同**：家长先拍一张照把孩子真实玩具注册为「演员」（长尾玩具用可侧载 few-shot 小检测器），每个玩具绑定 Spatial Anchor 成剧情角色；端侧 LiteRT-LM Qwen/Gemma 1.8–3.8B（守 Shared Space 2.5–3.5GB RSS）或经 USB 隧道调 Mac Persona/Buffin，把孩子名字、当天经历和已学词表编进个性化目标语言剧情，Piper/Kokoro 儿童音色 TTS 驱动台词，sherpa ASR + 音素评分识别孩子回答；孩子通过「举起对应玩具、把真实物体放到指定位置」的手眼 + 物体交互推进剧情；词汇按 SM-2 调度持久化并可导出 Anki，多语种/方言故事包以 APK 资产侧载全离线。
6. **作者工具与成长册**：老师用 spacepro MCP/CLI + 本地 AI 从一张教程照片生成结构化步骤（手型关键帧 + 通过条件）或批量生成新字场景与练习题，经无线桥推送课程包；家长用手机浏览器局域网 WebSocket 伴侣录自己声音给角色配音，朗读录音、正确率、阅读时长生成带录音的成长册经 spacepro 桥同步；书写掌握度经局域网同步家长手机伴侣。

**技术方案**

- **桌面空间引擎**：Spatial Compose 6.3.4 Full Space + `PlaneTrackingManager`/Mesh + WorldAnchor；三点标定与 homography 经验来自《描图桌》与 `examples/spatial-measure`；裸手 26 关节（`HandTrackingProvider`）指尖轨迹经 One-Euro 平滑后与桌面平面求交；幽灵手为带骨骼的半透明 hand mesh 动画 + 轨迹缎带，与标定平面同坐标。
- **识别与判定**：笔顺用轨迹重采样 + DTW/模板匹配（精选字无需训练模型）；手写识别可选 SpatialML LiteRT 轻量模型；绘本页识别用 OCR（PaddleOCR-Lite）+ 插图 embedding（轻量图像模型）双路投票；手工步骤状态用 NPU 检测/分割 + 时序状态机；外置 UVC 相机走 Camera2 外置摄像头/UVC 链路（MS2130 已验）。
- **语音与内容**：sherpa-onnx 儿童 ASR + 强制对齐/音素评分（可复用 HoloVoice 引擎与 CAM++）；Piper/Kokoro 儿童音色；字源/剧情生成用端侧 Qwen2.5-3B/LiteRT-LM 1.8–3.8B 或 kit 隧道 Mac Qwen/Persona；词表 SM-2/FSRS 调度 + Anki 导出。
- **作者/分发/报告**：Go 守护 `sproutd`（建议 `:9670`，mDNS `_charactersprout._tcp`）+ 老师作者 Web（步骤编辑器、字场景 JSON、课程包签名分发）+ 家长伴侣页（录音/成长册）；课程包以 APK 资产或 GazeDrop 胶囊/LAN 同步；ADB 侧载、无 GMS 校园部署；严格遵循 Spatial Tokens 无障碍规范（≥60dp 热区、低眩光、Cloud Crystal）、20 分钟休息提醒。
- **康复延伸**：同一 CraftGhost 引擎切换「小学手工/STEM」与「老年手部精细动作康复（捏球/串珠/折纸）」两套课程，角度/完成度报告可给作业治疗师。

**MVP 范围（1–3 天）**

- **Day 1**：书桌三点标定 + 立体田字格 + 裸手/手柄写 20 个精选汉字（如日月山水休明林木），轨迹采集 + DTW 笔顺判定 + 金色幽灵手慢演纠错；写对触发一个预置字源微场景（先做「明」「山」「水」3 个）。
- **Day 2**：绘本单本 5 页切片——拍照/帧 OCR + 插图匹配识别页码 + 儿童朗读逐字高亮评分（sherpa 预置模型）+ 难词纸面高亮与 TTS 示范 + 一个插图角色从书页长出演 10 秒；家长手机网页录一段配音推给角色。
- **Day 3**：手工模式一个折纸/串珠教程的 3 步幽灵手同坐标叠加 + 捏合确认放行（步骤判定先用按钮/手势确认，视觉状态识别列二期）+ 家长成长册（正确率/时长/录音）导出；录制「写错笔顺→幽灵手→日月相撞」60 秒演示 + soak。玩具剧场、老师作者工具、外置相机与老年康复包列二期。

**惊艳点**：金色幽灵小手在孩子自己的田字格上一笔一画重写、写对瞬间字块相撞长出「日月同升」的桌面微缩夜空，以及绘本角色从真实书页里站起来——都是可截图、可发家长群、可在大赛现场 30 秒看懂的魔法时刻；「真实材料 + 同坐标师徒手」是平板 App 与纯 VR 都给不出的 MR 独有价值（wow 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 四模式齐开稀释质量、3 天做不完 | MVP 只保「汉字笔顺 + 3 字源场景」主线，绘本/手工各做一个窄切片；玩具剧场与作者工具二期；共用桌面引擎 |
| 空中手写/笔顺识别在儿童抖动轨迹上不准 | 精选字 + DTW 模板 + 轨迹平滑；支持手柄/触屏板书写与「描红」模式；判定宽松、以鼓励为主 |
| 绘本页码识别受光线/版本影响 | 插图 embedding + OCR 双路 + 手动选页兜底；先支持预置 1–2 本授权/公版绘本 |
| 手工步骤状态识别需要训练数据 | MVP 用幽灵示范 + 孩子捏合「完成」确认；视觉判定作为二期，外接俯拍相机提升精度 |
| 儿童隐私（朗读录音、照片、玩具图像） | 全本地处理与存储；家长伴侣 LAN 配对；录音成长册默认只存本机、导出需家长操作；不上云 |
| 内容版权（绘本/字源/IP 角色） |  MVP 用公版/自研字源与 CC0 素材；绘本模式支持用户自带书页本地识别、不分发受版权内容；课程包由老师/机构自有 |
| 长时间桌面抬手疲劳 | 桌面微缩 + 手臂有支撑 + 20 分钟休息；幽灵示范可坐着看；热区与字号达标 |

**挂靠项目 / 新仓库名建议**：平面标定/锚点恢复挂《描图桌》探索经验与 **`pico-space-pro-kit`** 的 `examples/spatial-measure`、`examples/spatial-compose-kotlin`、spatial-lint；儿童 ASR/TTS/逐字对齐挂 **`holovoice-xr`**；家长配音配对与胶囊复用 **`gazedrop-xr`**；本地大模型挂 kit `offline-llm-pack`/Persona 隧道；UVC 相机链路参考 kit 文档与 `examples/stereo-viewer`；素材用 **`pico-asset-library`**；新仓 **`Boulea7/charactersprout-xr`**（头显 APK + `sproutd` 课程/家长服务，建议 `:9670`，mDNS `_charactersprout._tcp`）；桌面引擎与 DeskDragon 共用 `kids-desk-core`；手工康复线可与 REST `RehabGhost` 合并。

---

### Top 9 · ShadowCoach 影子教练：任意相机/旧手机/追踪器都是全身动捕的 MR 健身镜（力量·体测·课堂·直播·乐器）

**编号 c15 ｜ 评分明细：wow 8.8/10（几十元采集棒、旧手机和 27g 追踪器拼成全身动捕，红绿骨架逐关节纠错的画面非常适合健身短视频，多模式提供大量切片，但功能过满可能稀释主记忆点）· feasible 7.0/10（MoveNet/RTMPose Int8 加关节角度规则、ghost 标准动作叠加、错误关节变红、HyperSense cues 与训练日志是成熟组合且有 spatialml-litert 示例；但头戴相机朝前拍摄、看不到穿戴者躯干，逐关节纠错必须依赖外接 UVC/旧手机节点/Mac 摄像头或 Motion Tracker（硬件到货状态未确认），且力量/体测/课堂/直播/乐器五模式铺开过大）· value 8.0/10（头显主摄、几十元 UVC 相机、旧手机骨架节点与 27g 追踪器融合成低成本全身动捕，力量纠错、体测课堂、MR 障碍赛、直播弹幕与乐器教学多垂直市场大、Demo 丰富；但健身赛道拥挤、捆绑垂直过多，单点留存与付费待证）｜ 总分 23.8/30**

- **一句话卖点**：不买智能器械和动捕服：头显主摄、几十元 MS2130 外接相机、抽屉里的旧安卓手机、夹在杠铃或琴弓上的 27g 追踪器都能当全身动捕；彩色透视保留真实哑铃、沙发和孩子，空间镜里红/绿骨架与你的动作逐关节比对，膝内扣、腰弯、深度不足瞬间对应关节烧红 + 3D 箭头 + 手柄震动 + 空间语音。它同时是力量私教、体测教练、全班 MR 障碍赛、弹幕互动直播副本和乐器动作老师。
- **目标用户**：VR 健身爱好者与居家力量训练者、大学生体测备考（立定跳远/坐位体前屈/引体）、中学体育老师与培训机构（RealField 课堂）、健身主播/虚拟主播（ChatFit）、乐器学习者与老师（MaestroTrace 弓法/姿态）、亲子运动家庭；与社区蓝图 #14「激光阵健身」错位互补（#14 是追踪器驱动的敏捷游戏/动捕导出，本项是视觉+道具追踪的真实器械生物力学与量化纠错）。

**核心体验流程（眼手交互）**

1. **布置动捕节点**：用户选择节点组合——①`XR_PICO_camera_image` 原始帧送 SpatialML LiteRT 跑 RTMPose/MoveNet/YOLO-pose Int8（Hexagon NPU + `XR_PICO_readback_tensor` 回读）；②USB-C Host UVC（`CONFIG_USB_VIDEO_CLASS=y`，MS2130 YUY2 1080p60）接外接广角/文档相机或 USB 显微镜；③局域网旧安卓手机侧载 pose-node APK（CameraX + MediaPipe/MoveNet 33 点，只传关键点不传视频）经 mDNS/WebSocket/UDP 推 30Hz 骨架，Mac mini 可跑更强 MediaPipe/YOLO-pose 回传 24 点；④Motion Tracker 腰部/双踝经 `XR_BD_body_tracking2` 补骨盆/膝踝高置信角（200Hz、约 20ms、角度偏差约 6°、踏步 >98%），Object Tracking 把 1–3 颗追踪器夹在杠铃杆/哑铃/壶铃/琴弓/鼓槌上读道具 6DoF。首次用 dToF 地面平面 + WorldAnchor 把「空间镜」与「最佳一次」金色幽灵轨迹钉在真实器械旁，One-Euro 滤波防抖。
2. **选动作与标定**：凝视动作库（深蹲、硬拉、推举、俯卧撑、肘/肩康复、体测项目、太极、乐器弓法）dwell 选择；系统引导把相机/手机摆到侧前方 2–3 米（屏幕内有全身骨架预览与摆放引导），标定地面与器械锚点；无任何配件时头 + 手 + 手柄也能跑 Demo（头位 + 手柄 + 裸手 26 关节粗判）。
3. **跟练与逐关节纠错**：Unity/Spatial Compose 渲染与用户镜像对齐的 ghost 标准动作；端侧规则 + 轻量时序 ONNX 实时算深蹲深度、膝内扣、重心转移、骨盆前倾/右旋、腰椎屈曲、硬拉腰背角、推举轨迹、俯卧撑肘角、ROM/左右对称/次数节奏与代偿；错误类型编码 HyperSense 50–500Hz 触觉（膝内扣双短震、腰弯长震、节奏过快脉冲）+ Oboe 低延迟空间语音从错误部位方向发出（「膝盖别内扣」声像来自左膝方向），错误关节标红 + 空间箭头 + 青色轨迹线。
4. **组次与回放**：自动组次/休息倒计时、3D 骨骼回放并自动标记最差帧；训练日志（次数、角度曲线、代偿事件、ROM）入 SQLite；Android BLE GATT 直连心率带/FTMS 健身器械并入日志；周报含关节角度曲线，经 GazeDrop/邮件草稿发教练（外发需授权）。
5. **垂直模式切换**：DormFit 用旧手机 + 头显融合在真实地板锚定厘米刻度测立定跳远落点、坐位体前屈 reach 与仰卧起坐/引体计数，dToF Mesh 做防碰撞、真实椅子门框变道具，五级降级；RealField 把虚拟跨栏/平衡木/激光网锚在真实课桌椅之间、深度遮挡 + 接近真实家具亮边界光墙 + 震动，全班局域网共享锚点地图同场竞速，老师 Mac 作课程服务器下发布局并实时收每人跳跃高度/深蹲深度；ChatFit 用 Mac Go 弹幕桥（复用 kit 回环/daemon）把直播弹幕/礼物经 WS 映射为目标波次/强化道具/Boss，动作计数与弹幕指令不符触发「摸鱼惩罚波」并回写 OBS，MR 画面经 4K HTTP-FLV `:3342`/scrcpy 推 OBS 与真人摄像头合成；MaestroTrace 录制老师弓角/弓速/接触点/弓段/槌击角度的 `.trace` 动作乐谱与实时轨迹叠加、偏差段变红 + 空间箭头，并统计演奏者颈前倾/耸肩/腕屈曲时长给劳损报告；两台 Space Pro 可经 mrplayd 房间码同步骨架 ghost 一起练，可同时识别镜头前穿戴者与孩子做亲子「学动物跳」关卡并投屏客厅电视。
6. **报告与教练闭环**：训练报告（角度曲线、代偿热力、进步趋势）经局域网 Go 守护同步教练/家长；教练在网页开处方动作卡推到头显（与 RehabGhost 共用）；数据本地、可导出 CSV/PDF。

**技术方案**

- **姿态融合**：多节点骨架统一为 24/33 关节坐标 + 时间戳，按置信度加权融合（Tracker 关节高置信、视觉关节补躯干/上肢）；坐标经标定变换到 WorldAnchor 坐标系；One-Euro + 卡尔曼；角度计算用向量夹角（膝角=髋-膝-踝等）与临床常用定义。
- **模型与推理**：SpatialML LiteRT Int8 RTMPose/MoveNet/YOLO-pose（参考 `examples/spatialml-litert` 与 readback）；旧手机节点 CameraX + MediaPipe Pose；Mac 节点 MediaPipe/YOLO-pose + 可选时序 ONNX 代偿分类；规则引擎先行、模型补复杂代偿。
- **反馈**：Spatial Compose/Unity 骨架与 ghost（半透明标准动作 + 金色最佳轨迹）；错误高亮 + 箭头 + 轨迹；HyperSense PCM 触觉编码表；Oboe 空间语音（声源锚在错误关节）；BLE 心率/FTMS（`BluetoothGatt` + FTMS 服务）。
- **服务与直播**：Go `shadowcoachd`（建议 `:9680`，mDNS `_shadowcoach._tcp`）做节点注册、骨架汇聚、训练日志、教练看板；pose-node APK 为独立轻量仓/模块；直播复用 `spacepro cast flv-start` `:3342` 与 scrcpy，弹幕桥复用 kit 回环/daemon 模式接 OBS WebSocket；多人复用 `mrplayd`。
- **安全**：dToF 防碰撞边界 + 彩透可见真实家具 + 热身提示；动作纠错为训练参考、不替代康复医嘱（康复处方走 RehabGhost/治疗师）；心率异常提示；数据本地。

**MVP 范围（1–3 天）**

- **Day 1**：单相机路径（先用头显主摄或一个 MS2130 UVC/旧手机节点）跑 MoveNet/RTMPose 33 点 → 深蹲规则（膝角/深度/膝内扣粗略）+ 空间镜红绿骨架叠加 + 错误关节变红 + 手柄震动三档；无相机时用手柄+头位做降级 Demo。
- **Day 2**：ghost 标准深蹲轨迹叠加 + 组次/计数/休息倒计时 + 训练日志 SQLite + 一个空间语音纠错（从错误方向）；HyperSense 编码表；BLE 心率可选。
- **Day 3**：Go 守护 + 教练/个人周报页（角度曲线 + 代偿事件）+ 录制「相机骨架 → 膝内扣烧红 → 震动+语音 → 达标变绿」60 秒演示 + soak；旧手机 pose-node 与 Tracker 融合、课堂/直播/乐器模式列二期（各为独立切片）。

**惊艳点**：「几十元采集棒 + 抽屉旧手机 + 27g 追踪器 = 全身动捕健身镜」的成本叙事本身就有传播力；红绿骨架逐关节比对、错误关节烧红加 3D 箭头加空间语音的画面是健身短视频的天然素材；同一引擎可切力量、体测、课堂、直播、乐器五个市场，Demo 密度极高（wow 8.8）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 头显朝前相机看不到穿戴者躯干，单头显无法全身纠错 | 明确外接 UVC/旧手机/Mac 相机或 Tracker 为主路径；头显+手柄+裸手只做降级；摆放引导与骨架预览 |
| 多节点标定/同步复杂、骨架坐标不一致 | 统一 WorldAnchor 标定 + 时间戳对齐 + 置信度融合；MVP 只接一个视觉节点；节点协议简单（关键点 JSON over WS/UDP） |
| 姿态角度精度不足以做生物力学纠错 | 规则用宽阈值 + 趋势反馈而非医疗级测量；Tracker 补骨盆/膝踝高置信；报告标注训练参考 |
| 五模式铺开过大、主记忆点稀释 | MVP 只做深蹲力量主线；体测/课堂/直播/乐器作为同一引擎的二期垂直包，按赛期后反馈选一个深耕 |
| 健身赛道拥挤、留存与付费待证 | 差异化在低成本多源动捕 + 真实器械道具追踪 + 教练报告/课堂 B2B；开源姿态节点生态；与 #14 激光阵错位合作而非竞争 |
| 运动安全（深蹲/硬拉受伤、碰撞家具） | 彩透 + dToF 边界 + 热身/重量建议；错误即时反馈；康复动作需治疗师处方；不鼓励大重量盲目跟练 |

**挂靠项目 / 新仓库名建议**：NPU 姿态与回读挂 **`pico-space-pro-kit`** 的 `examples/spatialml-litert`、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`；Tracker/触觉挂 `docs/CONTROLLERS_AND_TRACKERS.md` 与 `examples/controller-tracker-harness`；UVC/MS2130 与投屏挂 kit 文档/`internal/cast`（FLV `:3342`）；多人同练挂 **`mrplay-kit`/`mrplayd`**；弹幕桥参考 kit daemon 与 NetSight 协议；新仓 **`Boulea7/shadowcoach-xr`**（头显 APK + `shadowcoachd` + `pose-node` 旧手机 APK，建议 `:9680`，mDNS `_shadowcoach._tcp`，MIT）；康复处方线与 REST `RehabGhost`、Top5 SilverBalance 共用动作引擎。

---

### Top 10 · ClearSight 明眸：暗点重映射 MR 助视镜 + 任意 HDMI/UVC 视频源 AI 增强 + 视障玩家导玩

**编号 c7 ｜ 评分明细：wow 9.1/10（暗点重映射的「重新看见」、凝视展开超大药卡、HDMI 接入 Switch/显微镜等多个可拍钩子，同时覆盖老人、儿童、学生和玩家，评委记忆点很强）· feasible 6.5/10（眼动标定加 PRL 非均匀 warp/边缘增强 shader 与 MS2130/UVC 增强有 stereo-viewer 和相机帧示例支撑，核心助视增强切片可行；但自渲染彩透管线的延迟与对齐、PP-OCR 端侧集成均需真机趟路，再叠 HDMI 放大镜、黑板矫正与视障游戏导玩，3 天只能保增强 + 凝视大字卡主线）· value 8.0/10（暗点非均匀重映射加 OCR 超大字卡加 HDMI/UVC 任意视频源增强，覆盖低视力用药、黑板课堂与视障玩家，人群基数大、PICO 相机/输入通道独占且 B 站传播性好，唯功能铺得过宽、核心 warp 效果待验证）｜ 总分 23.6/30**

- **一句话卖点**：面向黄斑变性、视网膜色素变性、弱视与老花：眼动标定个人暗点后，<10ms 彩透把画面实时非均匀重排到健康 PRL 区并描边增强；凝视药瓶/菜单/黑板 0.6 秒即展开一米宽黑底亮字超大卡并逐词朗读；HDMI 电子放大镜、USB 显微镜、Switch/PS5 画面经几十元采集棒接入同一增强栈——奶奶读药、孩子看黑板与叶脉、视障玩家靠空间音频报点通关，一个产品收进用药安全、课堂与游戏社交。
- **目标用户**：年龄相关性黄斑变性（AMD）、视网膜色素变性、糖尿病视网膜病变、弱视、白内障术后与高度老花等低视力人群及其家属；低视力儿童与坐后排看不清板书的学生；使用 HDMI 电子放大镜/USB 显微镜的老人与爱好者；视障/低视力玩家（游戏导玩）；低视力康复科与视障辅具机构。

**核心体验流程（眼手交互）**

1. **暗点/PRL 标定**：首次用 4 路红外眼动相机做 PRL（首选视网膜位点）与视野缺损标定：用户凝视注视点网格并报告「哪里看得清」（或由治疗师辅助），生成个人暗点图与重映射参数；校准眼动 dwell 时长（约 0.6s）与放大倍率；可随时用手柄/语音重新校准。
2. **实时视觉增强**：彩色透视帧经 `XR_PICO_secure_mixed_reality` + `XR_PICO_readback_tensor` 在 NPU/GPU 跑非均匀 warp（光学版视网膜重映射，把内容搬到 PRL 健康区绕开中心暗点）、边缘增强/高对比/字重 Shader/轻量超分/色觉辅助；dToF + 空间网格把台阶、桌角、门框、障碍物描成发光轮廓并叠加距离色带；输出经自研 Camera2→OpenGL/Vulkan 合成层回送 VST，目标端到端低延迟（参考 `<10ms` VST 与 ETAF 1ms 跟焦公开指标，25cm 近读药盒菜单时 ETAF 保证合焦）。
3. **凝视读字**：注视药瓶/菜单/黑板/路牌 dwell 约 0.6s 锁定目标，SpatialML 跑 PP-OCR 类量化 OCR 与版面分析，在目标持久锚点展开 45PPD、高亮度 Micro-OLED 的超大高对比空间文本卡（字号/字体/反色可调），端侧 Piper/Kokoro TTS 逐词高亮朗读，dToF 距离决定放大倍率；药盒可叠加用药提醒与相互作用提示（本地药库，不做诊断）。
4. **课堂黑板模式**：把黑板透视矫正、增强对比后重排为稳定空间面板（复用白板矫正思路），低视力儿童可把「黑板」拉到眼前任意大小而不影响真实坐姿；老师板书经 OCR 变可朗读文本；支持眼动滚动与字号调节。
5. **任意视频源接入**：计算盒全功能 USB-C Host 接 MS2130 UVC 采集棒（内核 `CONFIG_USB_VIDEO_CLASS=y`、YUY2 1080p60 已真机验证，需避 HDCP/插拔顺序/C 口翻转坑）或官方拓展坞 DP/HDMI/USB-C 输入，自研 App 直接取流走同一增强/OCR 管线，UAC 同时取主机音频；HDMI 电子放大镜、USB 显微镜、老式设备、Switch/PS5 画面皆可接入；游戏模式在 UVC 帧上跑移动端 OCR 读菜单血条、YOLO-seg 检测敌人/可交互物、小地图模板 + 路径估计与 One-Euro 稳帧，把「敌人左前 30 度约 8 米」锚到头部追踪空间音频并 TTS 报点；低视力切 Vulkan 描金/高对比/注视放大 4K 巨幕，听障切 sherpa 字幕锚在屏旁；复杂 VLM 问答经 spacepro 桥调 Mac Ollama。
6. **家属远程批注与报告**：子女/家属经局域网网页看校准与使用报告，或用 GazeDrop 协议把圈注/大字批注经深度反投影成 WorldAnchor 精确钉回药盒/纸条真实位置（BrightWindow 远程批注）；可侧载现成 Android 放大镜/读屏 APK 互补，模型经 kit offline 脚本与 push-offline-models 分发，全链路飞行模式离线；264g 眼镜 + 腰带算力盒与 SGS 两小时舒适认证支撑老人儿童长时佩戴。

**技术方案**

- **相机与渲染**：优先走 PICO 公开 VST/安全 MR 帧通道（`XR_PICO_secure_mixed_reality`、`XR_PICO_camera_image`、readback）；自研 OpenGL/Vulkan 后处理管线（warp mesh + 边缘增强 Sobel/Unsharp、高对比 LUT、反色、字重、轻量超分）参考 `examples/stereo-viewer` 栈；非均匀 warp 参数由标定暗点图生成径向/网格位移场；延迟与对齐在真机用 `spacepro xr perfetto`/帧计时验收，MVP 先做「全屏增强 shader + 凝视大字卡」，PRL warp 作为可调实验模式。
- **OCR/检测**：PaddleOCR-Lite/PP-OCR 量化转 LiteRT 跑 NPU（`examples/spatialml-litert`）；版面分析 + 文本块跟踪；YOLO-seg/检测用于游戏与障碍轮廓；MiDaS Small 估深；模型经 kit `scripts` 离线打包推送。
- **眼动与锚点**：`EyeTrackingProvider` 原始注视 + dwell 状态机（移植 GazeDrop）；文本卡用 Spatial Compose 面板 + WorldAnchor 钉在目标表面；远程批注用深度反投影（射线 + 三角网求交，复用 spatial-measure）。
- **视频输入**：Android Camera2 外置相机 / UVC（UVCCamera 类库或内核 UVC + Camera 服务）；MS2130 YUY2→纹理；官坞 HDMI-In 走官方输入 API（到货后核验）；UAC 音频；HDCP 内容不可采，明确限制。
- **音频/字幕/智能**：Piper/Kokoro 逐词高亮 TTS；游戏报点用 HRTF 空间音频（与 EchoCane 同栈）；听障字幕挂 HoloVoice sherpa；复杂问答经 `spacepro offline tunnel` 调 Mac Ollama/VLM。
- **部署与隐私**：全离线模型包、飞行模式可用；校准数据与使用报告本地、LAN 同步家属；可与 TalkBack/第三方放大镜共存；`spacepro xr a11y-audit`。

**MVP 范围（1–3 天）**

- **Day 1**：相机帧 → OpenGL/Vulkan 增强 shader 管线（边缘增强 + 高对比 + 反色 + 字号/倍率可调）在彩透上实时运行（先不做 PRL 非均匀 warp，留参数接口）；MS2130/UVC 一路取流走同一 shader（若硬件在手）。
- **Day 2**：凝视药盒/菜单 dwell 0.6s → PP-OCR-Lite 识别 → 锚定超大高对比文本卡 + Piper 逐词朗读 + 距离决定倍率；内置 3–5 个药盒/菜单测试图与真机实物。
- **Day 3**：五点/网格暗点标定页 + 非均匀 warp 实验开关（合成暗点图验证 warp 方向正确）+ 家属局域网报告页（使用时长/常用目标）；录制「增强前后对比 → 凝视药盒出大字卡朗读」60 秒演示 + 帧延迟实测与 soak。黑板矫正、游戏导玩、远程批注、HDMI 主机接入列二期。

**惊艳点**：低视力用户「重新看见」增强后的世界、凝视药盒瞬间展开一米宽黑底亮字并逐词朗读，是助视产品最直接的情感高潮；而同一管线接 MS2130 就能把 Switch 画面变成视障玩家的空间报点、把 USB 显微镜变成孩子的叶脉课堂，一个产品横跨用药安全、教育与游戏三个传播场景（wow 9.1）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 自渲染彩透管线延迟/对齐差导致眩晕或增强错位 | MVP 以系统 VST + 2D shader 叠加为主，warp 做实验模式；真机帧计时验收；提供「仅大字卡」低延迟模式；不适即摘 |
| PRL/暗点标定专业性强、个体差异大 | 标定流程游戏化 + 治疗师/家属辅助；参数可手动微调并保存多套；不宣称医疗效果，定位助视增强 |
| 端侧 OCR 在药盒小字/反光/包装上准确率 | PP-OCR-Lite + 多帧投票 + 超大卡人工可读；Mac VLM 隧道兜底；支持手动输入药名与语音查询 |
| UVC/HDMI 链路坑（HDCP、翻转、插拔、音频） | 只用已核验 MS2130 + `CONFIG_USB_VIDEO_CLASS=y` 路径；文档记录插拔顺序；HDCP 源明确不支持；官坞输入到货后单独验收 |
| 功能铺得过宽、3 天主线被稀释 | 严格保「增强 shader + 凝视 OCR 大字卡」；黑板/游戏/远程批注为二期切片，各自可独立演示 |
| 低视力用户对亮度/对比敏感、长时佩戴疲劳 | 亮度/对比/反色/字号全可调 + 亮度上限；264g + 舒适认证；单次使用时长提醒；与专业助视器/TalkBack 互补 |
| 医疗合规（眼病辅助） | 不做诊断/治疗宣称；建议在低视力康复专业指导下使用；报告仅供家属/康复师参考 |

**挂靠项目 / 新仓库名建议**：相机帧/shader 栈挂 **`pico-space-pro-kit`** 的 `examples/stereo-viewer`、`examples/spatialml-litert`、`examples/spatial-measure`；眼动 dwell 移植 **`gazedrop-xr`**；TTS/字幕挂 **`holovoice-xr`**；模型离线分发挂 kit `scripts/offline-llm-pack` 与 push-offline-models 经验；远程批注协议复用 GazeDrop 深度反投影；新仓 **`Boulea7/clearsight-xr`**（头显 APK + 可选家属报告 Go 服务，建议 `:9690`，mDNS `_clearsight._tcp`，MIT）；视障游戏导玩模块可与 EchoCane 共享空间音频/报点引擎。

---

## 3. 其余候选一览表（15 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| 声锚 SoundAnchor：把环境声钉在真实声源上的空间雷达 + 旧手机分布式麦阵 | 23.2 | 门铃、烟雾警报、水壶尖叫、婴儿哭、身后喊名字不再靠别人转述：四麦阵列加端侧声音事件模型识别类别与方位，dToF 把脉冲光符钉在门、烟感、水壶、婴儿床的真实位置，手柄用不同节奏震动、手机/手表同步告警；抽屉里的旧安卓手机经 ADB 一键变成跨房间麦克风节点，TDOA 三角定位，断网也能 7×24 守护全家。 |
| Dichoptic Reel 双瞳剧场：临床验证的弱视双眼分视训练做成电影化 MR 寻宝 | 22.9 | 被「遮眼穿珠子」弄哭的孩子主动喊「我还要和小英雄找第七颗星」：关键宝藏只在弱视眼通道高对比高亮，健眼通道看到按医嘱自适应降对比的抑制层；4 路红外眼动逐眼核验弱眼是否真锁定目标、揪出健眼代偿与斜视偏移，每天 15 分钟追剧情，家长和医生拿到每周爬升的「双眼平衡指数」曲线。 |
| NeckLedger 颈账 / ErgoGhost 工位数字孪生：给三屏办公者记颈椎负债、自动摆屏并联动设备的空间人体工学教练 | 22.9 | 每天戴 PICO 互联三块 4K90 虚拟屏写代码的人，开工 30 秒被 dToF 扫出毫米级工位数字孪生；头姿+眼动+腰部 Tracker 持续计算颈椎力矩与「低头债」、眨眼疲劳和视线漂移，视野里一个与你同步的发光脊柱/未来驼背分身随角度变色，超阈值只给屏缘微光和一次轻震；45 分钟带评分的颈肩复位与眼动验证的远近对焦之后，它经 MCP/SSH 把三屏摆到视高弧位、静默 Mac 专注与手机通知、联动升降桌灯光，收工出「颈椎账单」和 3D 注意力回放。 |
| LinguaStage 巴别剧场 / DubStage：客厅里的外语生存口语 RPG + 音素·语调·配音纠音棚 | 22.9 | 你家客厅被空间网格改造成东京拉面店、巴黎地铁站或大学报到现场，AI 角色只说目标语言并按你的眼神决定跟谁说话；你必须开口点单、问路、吵架，说错剧情真的会分叉。端侧音素评分立刻指出 /ɾ/、θ、汉语四声哪里错，3D 发音器官模型演示舌位，你的音高轮廓化成光带与母语者幽灵带重合；把收藏的电影片段送进客厅和主角对戏配音，逐音素亮分、按眼神自适应字幕，杀青导出「你主演」的混音短片——学外语从背 Anki 变成试镜。 |
| Relic 语料芯片 / WordField：从你追的剧、打的游戏、开的会和真题里自动长出的空间记忆宫殿 | 22.8 | 你照常看剧、打游戏、开会议、翻纸质真题、刷 Anki——系统把每句台词、会议句式、生词连同原声原截图自动切成卡片，按 FSRS 在 1/3/7 天后重新锚到你家冰箱、门、咖啡机等真实物件上；走到对应家具前凝视即学、开口跟读打分，眼动记录你在哪个词上犹豫；Mac 上的 Persona 语伴只用你自己 harvested 的词陪你实景对话，老师还能下发「用目标语言标出你房间 20 件东西」的班级任务并看到谁真扫了房间。 |
| TactileAtlas 指尖地图：扫一遍房间，一键打印出盲人能摸的家（STL 触觉地图 + NFC 音频导览） | 22.4 | 视障家人戴 PICO 把客厅扫一圈，深度与场景理解重建出家具、台阶和障碍，经家庭 Mac 一键导出可 3D 打印的触觉地形图：墙体家具凸起、台阶做成阶梯、关键位置压印盲文点阵；每个锚点录一句家人语音并贴 NFC 标签，手机一碰就播放对应区域的空间音频导览——把看不见的家变成指尖能摸、还能教访客和快递员指路的实体模型。 |
| 手语桥 SignBridge：离线双向手语同传 + 锚在说话人身旁的全息译员 + 逐关节纠错私教 | 22.3 | 听障者对着 PICO 比中国手语，端侧 NPU 实时识别成文字与语音，对面没戴设备的人用自己手机的零安装网页就能「听」到；听人说话时，一个带面部语法、锚在说话人胸侧的 3D 手语分身同步打手语；学习模式把半透明幽灵手叠在学习者手上逐关节纠错。手语第一次成为全离线、双向、可教学、可批量部署到医院/银行/课堂/聋校的空间对话基础设施。 |
| SonicSkin 声肤：把音乐与节奏弹在皮肤上的听障体感现场 + 节奏健身模式 | 22.2 | 音乐对你不再只是声音：底鼓以真实波形「播」进双柄掌心、贝斯线随频率起伏、主唱旋律凝成锚在歌手站位的金色光带，地面光环随拍呼吸；节奏健身课里鼓点变成空间光靶与触觉鼓点，教练口令变成锚在身体部位的纠错箭头——听障乐手能跟乐队同步加花，听障孩子第一次完整跟上一节节奏课，视觉加触觉双通道让踩拍比听人还稳。 |
| RehabGhost 复健镜：治疗师开处方、角度精确到度的居家临床康复 + 儿童脊柱初筛 | 22.1 | 术后、卒中、帕金森与老人在家康复不用握任何手柄：透视相机加端侧骨骼（或腰/踝 Tracker、外接 UVC 相机、旧手机节点）把肩肘膝髋活动度量到度，虚拟治疗师在真实客厅示范，角度环到位变绿、代偿红色高亮并慢速分解；治疗师在局域网网页开处方、看 ROM 曲线与 3D 回放、一键把新动作卡推到患者头显。家长还能戴 PICO 给孩子做一次 Adam 前屈，直接拿到带躯干旋转角和热力图、能带去骨科的筛查报告。 |
| MemoryLens 万物锚点：不靠标签的空间 Find My——记住钥匙药盒护照在哪，用声音把你引到手边 | 21.5 | 手机 Find My 要给每件东西塞标签，它靠一双带深度的眼睛持续认出家里物品并记住上次所在的 3D 坐标：凌晨问「胰岛素笔」，声音从床头柜方向传来、震动越近越密，伸手即得；早期阿尔茨海默的奶奶看向药盒，光锚亮起说「今天还没吃」；家人在 Mac 上批量标注锚点、查看记忆地图。 |
| Memory Palace Home 记忆宫殿·家：在爸妈真实客厅藏东西找东西的老年空间认知训练与早筛报告 | 21.1 | 把老人那句「我是不是糊涂了」的恐惧变成早筛查、早干预的具体行动：每天 10 分钟在自家客厅玩空间记忆游戏——记住散落在各房间的 5 件虚拟物品、跨天延迟回忆、按服药表给虚拟药盒排序、空中画钟；子女远程把「记忆星+语音留言」藏在真实物件旁，父母完成训练即解锁；12 周后一份含定向、延迟回忆、画钟与反应时的空间认知曲线 PDF 直接摆在神经内科医生面前。 |
| CaptionDeck 字幕导播台：记住主播口癖的直播字幕流水线 + MR 时间线眼神校对 | 20.9 | 把 HoloVoice 的端侧字幕引擎反向接进直播生产链：主播说的话实时变成带个人专属词库校正的字幕灌进 OBS 透明层和回放 ASS/SRT，不是平台机翻；下播后戴上 PICO 走进自己的 MR 字幕时间线，盯住错词它就放大等你改，改一个词专属词库永久记住——第三场直播起名字、梗和粉丝 ID 零错字，听障粉丝看到的每一行字幕都像主播亲手校对过。 |
| GazeEar 听声聚光灯：看谁就听清谁、眼控波束直连助听器/人工耳蜗 | 20.8 | 嘈杂火锅店里，听障者看向对面朋友，四麦波束就把他的声音从沸腾噪声里单独拎出、干净地低延迟送进自己的助听器或耳蜗；转头看向插话者，听觉焦点像相机对焦一样平滑切换——眼睛成了助听器的方向键，同时保留车喇叭、烟雾警报等安全声旁路。 |
| HearthGuard 客厅守望者：一台 PICO 变身老人 24 小时空间守护节点（跌倒 SOS + 双向通话 + 药柜安全） | 19.8 | 把 PICO 架在客厅、计算盒接拓展坞常电：它用深度加端侧姿态模型识别跌倒并在 10 秒内告警子女、听见呼救自动双向通话，头显先眼动大按钮问「需要帮你联系家人吗」，喊「我没事」自动撤警；用药时它 10 秒走查药柜、OCR 读全药盒、本地模型核对重复成分与相互作用，冲突药盒在真实架子位置红闪，每天提醒交给 ADB 收编的旧手机和智能药盒。买一台头显，白天是开发者机，晚上是奶奶的守护员。 |
| LipLab 唇语工坊：嘴边实时拼音/音素浮层 + 唇读与发音量化训练营 | 16.5 | 唇读是听障者与人工耳蜗用户的核心生存技能却只能靠悟性苦练：PICO 用 ETAF 近焦锁定对话者嘴部，端侧唇形模型把口型序列实时映射成嘴边浮动的拼音/声调微光，与 ASR 置信度融合，在嘈杂、口罩、ASR 低置信时补位；训练课把点餐、问路、就医做成闯关，3D 发音器官模型与声调光带把「四/十」这类混淆变成可追、可评分的动作。 |

> 备注：本表按总分降序，三个 22.9 同分候选按融合评审的「与 Top 10 栈复用度 + 人群刚需强度」排序（Dichoptic Reel 复用 LittleEye 眼动 AOI 与儿童内容栈、临床证据链最硬列前；NeckLedger 复用 FocusField 头姿/眼动与 kit 跨设备契约；LinguaStage 复用 CharacterSprout 语音评分与空间剧场栈）。REST 中多个候选是 Top 10 的切片或二期延伸：`SoundAnchor` 是 EchoCane 声场/事件栈的「环境声」分支，`TactileAtlas` 是 EchoCane 深度栅格的实体化出口，`SignBridge`/`GazeEar`/`LipLab`/`SonicSkin` 构成听障主线（与 HoloVoice 字幕栈互补），`Dichoptic Reel` 是 LittleEye 眼动临床指标的弱视专项，`RehabGhost` 与 SilverBalance/ShadowCoach 共用动作判定引擎，`NeckLedger` 是 FocusField 的人体工学深化，`LinguaStage`/`Relic` 是 CharacterSprout 的语言学习扩展，`MemoryLens`/`Memory Palace Home`/`HearthGuard` 是 MemoryWeave/SilverBalance 的认知与守护分支，`CaptionDeck` 把 HoloVoice 接入直播生产链。建议赛期只主攻 Top 10 中 1–2 个，REST 候选以「协议/模块复用」方式在二期合并，不另起炉灶。

---

## 4. 组合与落地路线建议（赛期视角）

1. **Day 0 先冻结五套公共契约（半天）**：①**空间感知栅格契约**（`obstacle-grid`：扇区/高度层/类别/置信度/时间戳，EchoCane/ClearSight/SoundAnchor/TactileAtlas 共用）；②**眼动临床指标契约**（`gaze-session`：AOI 停留比、eye-contact、共同注意、PRL 标定，LittleEye/Dichoptic/ClearSight/GazeOS 共用）；③**家庭/机构配对伴侣协议**（mDNS 服务名 + 六位码 + QR + WS JSON 信封 + SHA-256 落盘 + 只增审计，统一 gazedropd/netdeck/mrplayd 范式，MemoryWeave/DeskDragon/LittleEye/SilverBalance 共用）；④**锚点路线/记忆 manifest**（WorldAnchor id + 语义桩 + 媒体引用 + 坐标，EchoCane/MemoryWeave/DeskDragon 共用）；⑤**训练/康复报告 schema**（关节角度曲线、ROM、TUG、FOG 事件、gaze 聚合，SilverBalance/ShadowCoach/RehabGhost 共用，PDF/CSV 导出）。所有新点子只做协议的皮肤或适配器。
2. **冠军主攻（3 天）**：**c6 EchoCane** 做「单房间熟悉路线」完整闭环并录制主演示。它对 spatial-measure 射线-三角网求交、dToF/SceneMesh、HRTF/触觉/TTS、kit 无线桥与网页配对的复用度最高，且「科技向善」叙事与真实白杖道具最易出圈；实现上按本卷主张拆成原子任务（栅格融合、声景编码、锚点路线、远程信标网页）并行推进，无 Tracker/无远程视频时各有降级演示。
3. **临床与教育旗舰并行（可由另一成员/Agent 同期）**：**c21 LittleEye** 保单场景「帮小猫找星」+ gaze AOI + 家长附身页；Day 0 先跑眼动真机探针，若原始注视权限在目标固件不可用则立即切头部朝向 + dwell 方案，模拟器鼠标 gaze 兜底。**c11 DeskDragon** 是全卷确定性最高的规则化切片，可作为家庭线的快速可交付物。
4. **输入底座先行**：**c14 GazeOS** 的 dwell 光标 + 眼动键盘 + AccessibilityService 全局点击是所有无手/残障场景的共享模块，先产出可独立演示的 `gazeos-xr`（含模拟器模式），再被 EchoCane 语音/SOS、LittleEye AAC、SilverBalance 跌倒按钮复用；其 ADB 启用无障碍脚本可沉淀为 `spacepro a11y enable` 命令并入 kit。
5. **银发与记忆线打包叙事**：**c18 MemoryWeave** 先出「手机上传 → 锚点播放」情感闭环（1 天可成）；**c17 SilverBalance** 出无 Tracker 的 TUG/坐站 + 地板光径 + 周报切片，Tracker 关节评分作为 Day 3 增强；REST `HearthGuard`/`MemoryLens`/`Memory Palace Home`/`RehabGhost` 作为同一「银发守护平台」的二期模块，共用 `silverbalanced` 守护与报告 schema。
6. **学习与专注线分层**：**c24 CharacterSprout** 只保 20 汉字笔顺 + 3 字源场景；**c13 FocusField** 保深度磨砂遮挡舱 + gaze 守场 + 呼吸光球；二者与 DeskDragon 共用 `kids-desk-core` 桌面标定/家长伴侣协议。课堂 DeviceOwner 治理作为 FocusField 的 B2B 增量，单独写部署文档。
7. **感知增强与健身线各取一个窄切片**：**c7 ClearSight** 保「增强 shader + 凝视 OCR 大字卡」，PRL warp 与 UVC 视频源做实验开关；**c15 ShadowCoach** 保单相机深蹲纠错主线，与社区蓝图 #14 激光阵错位（视觉生物力学 vs 追踪器敏捷游戏），姿态节点协议开源给旧手机/外接相机生态。
8. **统一伦理、安全与合规纪律**：所有医疗/康复/近视/认知类功能一律标注「辅助/训练记录，不替代专业诊断与治疗」；盲障导航明确不替代白杖；残障与儿童功能必须有 UCD 共创计划与真机验收；数据默认端侧、LAN 配对加密、不上云、不做账号体系；写/外发动作（webhook、OpenLark、邮件、拨号）一律 dry-run + 明确授权 + 审计；演示环境用模拟数据与预置素材，不出现真实用户、家庭、机构与个人信息；所有空间 UI 过 `spacepro xr a11y-audit` 与 `tools/spatial-lint`（热区 ≥60dp、正文 ≥17dp、低眩光、高对比、多模态降级），并在 README 写明每个候选的硬件依赖与降级路径。

---

## 5. 主要公开依据（仓库、平台与协议）

- `Boulea7/pico-space-pro-kit`：README、`skills/spacepro/SKILL.md`（命令组、64 项 MCP 工具/36 项只读、CLI 信封与退出码、安全铁律）、`internal/{adb,cast,captions,gazedrop,mcp,mac,netdeck,offline,system,wireless,xr}`、`tools/spatial-lint/cli.mjs`（CE/SP 无障碍与 ergonomics 规则、16KB 对齐、包规范）、`scripts/{offline-llm-pack,push-offline-models,verify-all-repos,bootstrap-tailcat,install-gaming-apks}.sh`、`examples/{spatial-measure,stereo-viewer,spatialml-litert,controller-tracker-harness,openxr-native,spatial-compose-kotlin,webspatial-react}`；`examples/spatial-measure/README.md`（`PlaneTrackingManager` + 索引三角形射线求交、12 米上限、头姿回调 300ms 新鲜度拒绝、厘米取整、SPATIAL_DATA 权限最小化）；`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（170+ OpenXR 扩展、`XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking`、`XR_META_environment_depth`、Sony IMX611 dToF 672×1200、`XR_PICO_secure_mixed_reality`/`XR_PICO_readback_tensor`、72–90Hz）；`docs/CONTROLLERS_AND_TRACKERS.md`（HyperSense 50–500Hz LRA 与 PCM/`.phf` 触觉、Motion Tracker 踝双装+腰部版、半身 14 关节/全身 24 关节索引表、`XR_BD_body_tracking`/`XR_PICO_body_tracking2`/`XR_BD_motion_tracker` 与 Object Tracking 1–3 颗道具追踪、防疲劳规范）；`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`（Shared Space MemAvailable≈4.25GB、Qwen2.5-3B Q4 RSS 2.3–2.8GB、llama.cpp Vulkan/CPU、USB-C NCM/存储）；`docs/WIRELESS_AND_NETWORKING.md`（四层桥、`spacepro-sshd :2222` 与 `ssh -R`、tailcat、Android 16 mDNS 无线调试）；`docs/AGENT_ONBOARDING_PLAYBOOK.md`（三伴侣端口 NetSight `:9477`/HoloVoice `:9488`/GazeDrop `:9499` 与 8 路隧道）；`docs/APP_FUNCTIONS_CATALOG.md`（14 包 294 项 App Functions）；`docs/SPATIAL_DEV_ROUTES.md`（Spatial SDK `com.pico.spatial:bom:6.3.4`、`@webspatial/react-sdk@2.0.0`、Unity `com.bytedance.pico.xr 6.3.2`）；`docs/PITFALLS_AND_HARDWARE_BUGS.md`（phantom 进程上限、Spatial Compose WebView 冻结、scrcpy 音频等）；`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`（#14 Motion Tracker 全动捕健身/Laser Dance 蓝图、#5 ETAF 微距、`<10ms` VST + ETAF 1ms 公开指标）；`docs/PLAYSTATION_AND_BEYOND_VISION.md`（ETAF 微距 + RelaxMR OCR 工作台）；`docs/BOARD.md` 与 `docs/handoff/MASTER_BACKLOG.md`（本机 `pico-asset-library` CC0/CC-BY 素材许可台账）。
- `Boulea7/gazedrop-xr`（`:9499`）：凝视锁定与 StageTracking 眼射线求交/稳定驻留/捏合确认量产代码、`gazedrop://beam` 深链、`.agctx.json` Context Capsule、X25519 四符文同意门与 SHA-256 回执、QR+WS 手机配对范式。
- `Boulea7/holovoice-xr`（`:9488`）：前台麦克风守护与 VAD、sherpa-onnx（TEN-VAD / SenseVoiceSmall 含中文/英语/日语/韩语/粤语 yue / X-ASR 流式 / CAM++ 声纹）、离线双语字幕 WS、Piper/Kokoro TTS 与 `push-offline-models.sh` 模型打包。
- `Boulea7/netsight-mr`（`:9477`）：netdeck-bridge 协议（mDNS `_netsight._tcp`、六位配对、scope、anchors、actions、`confirm_token`）与局域网多协议设备控制。
- `Boulea7/neon-coaster-xr`：空间游戏、眼手交互、计时与美术模板；mr-games 卷提议的公共多人层 `Boulea7/mrplay-kit`（`mrplayd :9600`、mDNS `_mrplay._tcp`、六位房间码、WS 信封、手机副屏 SDK）为本卷 SilverBalance/ShadowCoach/FocusField 的多人同框共用。
- PICO 官方公开资料：PICO Space Pro / B3110 / SM8850P / PICO OS 6 / Android 16 规格；PICO Spatial SDK 6.3.4 / Spatial Compose（Tracking Pack `EyeTrackingProvider`/`HandTrackingProvider`/`WorldTrackingManager`/`PlaneTrackingManager`/`MeshTrackingManager`、Cloud Crystal 设计系统、Spatial Anchor/持久化、`XR_PICO_spatial_image_tracking`）；OpenXR 扩展与权限（`EYE_TRACKING`、`ETFR`、`HAND_TRACKING`、`SPATIAL_DATA`、`XR_EXT_eye_gaze_interaction`、`XR_EXT_spatial_mesh`、`XR_BD_facial_simulation`）；SpatialML（SecureMR/RelaxMR NPU、LiteRT/QNN `.tflite`、readback 张量）；WebSpatial 2.0 / React SDK；PICO Connect 多虚拟屏；`@picoxr/pico-cli` app-function；官方拓展坞 DP/HDMI/全功能 USB-C 输入与 Motion Tracker 公开规格。
- 公开平台、模型与开源项目：Android `AccessibilityService`/`dispatchGesture`、`InputMethodService`、`DevicePolicyManager.setPackagesSuspended` 与 `dpm set-device-owner`、`settings put secure enabled_accessibility_services`、Camera2/外置 UVC、`BluetoothGatt`/FTMS、MediaCodec/Media3、前台服务与 Android 16 16KB 对齐；OpenXR/Khronos 规范；sherpa-onnx、SenseVoiceSmall、CAM++、Piper、Kokoro、llama.cpp（Vulkan/CPU Q4）、LiteRT-LM、Qwen2.5-3B/Qwen-VL、Gemma、PaddleOCR/PP-OCR-Lite、YOLO-Nano/YOLO-pose、RTMPose、MoveNet、MediaPipe Pose、MiDaS、HY-MT1.5、One-Euro 滤波、DTW 笔顺对齐、SM-2/FSRS、HRTF/HRIR 空间音频、Oboe/AAudio、WebRTC/Pion、Yjs、mDNS/DNS-SD、WebSocket、React/Three.js、OBS WebSocket、Bark/Server 酱等公开机制；ABA/社交故事/视频示范、Otago 运动、Timed Up-and-Go（TUG 公开阈值）、怀旧疗法、弱视双眼分视（dichoptic）、PRL 视网膜重映射、FOG 冻结步态等公开临床方法学资料（本卷产品均定位为辅助与训练记录，不替代专业诊断与治疗）。
