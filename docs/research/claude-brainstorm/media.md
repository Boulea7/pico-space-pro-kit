# 影音娱乐领域头脑风暴：空间视频与照片、实时 2D 转 3D、私人影院、B 站/直播、音乐可视化、头显视野直播与录制的 PICO Space Pro 机会清单

> 领域：**影音娱乐 —— 空间视频与照片、实时 2D 转 3D、私人影院、B 站/直播、音乐可视化、头显视野直播与录制**
> 目标设备：**PICO Space Pro（B3110 / 代号 swan / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体，头显本体约 264 g；眼手交互为主，手柄与腰带/脚部配件）**
> 成文日期：2026-12-04
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit` 及同生态 `Boulea7/gazedrop-xr`、`Boulea7/holovoice-xr`、`Boulea7/netsight-mr`、`Boulea7/neon-coaster-xr`）、本仓库公开文档（`docs/WIRELESS_AND_NETWORKING.md`、`docs/research/claude-sweep/bili-space-pro.md`、`streaming-display.md`、`yt-space-pro.md`、`captions-offline.md`、`docs/CONTESTS_AND_AWARDS.md`、`docs/CONTROLLERS_AND_TRACKERS.md`、`docs/SPATIAL_DEV_ROUTES.md`、`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`、`docs/SM8850P_OFFLINE_BENCHMARKS.md`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`）、`examples/stereo-viewer`、`examples/spatial-measure`、`examples/spatialml-litert`、`examples/webspatial-react`、`examples/webxr-webspatial` 等、PICO 官方公开开发者文档与公开协议/模型资料；不含任何个人信息、内网地址、设备序列号或凭据。
> 评分来源：本领域 25 个候选经 12 类角色（B 站科技区头部 UP 主、天天开会的互联网打工人、大厂产品经理、有 PS5/Switch/Xbox 的玩家、大学生、智能家居发烧友、赛博朋克 2077 粉丝、玩梗的 Z 世代、应用商店编辑、安全研究员、老师/教育工作者、主播/虚拟主播）加权评审并跨候选融合后的排序。本文是带评分、完整眼手流程与 1–3 天 MVP 工程案的 Top 10 详案；文末附 15 个其余候选一览表。
> 同系列边界：本文与 `claude-brainstorm/` 下 `mr-games.md`（游戏）、`vr-games-memes.md`（梗/同人游戏）、`social-comm.md`（沟通社交，其 Top 10 GazeStage 是观众进场侧）、`cross-device.md`（跨设备，其 Top 3 EyeAvatar 是眼动分身侧）、`iot-hack.md`（IoT，其 Top 4 EyeCut 是弹幕指令防火墙侧）、`productivity.md`、`devtools-cli.md` 互补不重复：**本文是「影音内容生产与消费」的领域 canonical 清单**，直播导播、弹幕空间层、眼动 VTuber 棚在本文给出完整产品案，兄弟文件中的相邻方案在对应条目里标注协同/避让关系。

---

## 0. 领域洞察：影音是 Space Pro 首发期需求最硬、链路最齐、传播闭环最短的赛道

**VR 时代的影音是「把屏幕做大」，MR 时代的影音是「把内容请进房间、把观众请进现场、把生产链路压进一副眼镜」。** PICO Space Pro 发布仅两天（2026-12-02 发售），B 站已形成 260+ 条相关视频的内容生态（本仓 `docs/research/claude-sweep/bili-space-pro.md` 2026-12-04 快照）：影视飓风上手 62.5 万播放、极客湾 39.9 万、胜利文绉绉 30 万、硬件茶谈 27.7 万；评论区与实测视频反复验证的需求集中在六件事——**4K 无线投屏看片、官方拓展坞 DP/HDMI 接 PS5/Switch、PICO 互联最多三块虚拟屏、264 g 长续航观影（54.32 Wh，一部 2 小时电影无压力）、B 站/直播弹幕与 2D 转 3D 的民间方案（AOLEI 播放器 + 第三方 PiliPlus 已能在头显里看 B 站、弹幕空间化、2D 转 3D，见 `BV1cUkCzUEW4`、`BV1QRkqzEEyH`）、以及「我也要创作」的直播/录制诉求（笔吧评测室标题即「PICO Space Pro 给了我造梦的能力」）**。需求真实、付费意愿与传播意愿都在，但现有方案要么是系统巨幕、要么是第三方播放器的粗糙空间化，**没有一个把「采集 → 估深/分层 → 空间合成 → 播出 → 弹幕互动 → 切片分发 → Agent 编排」整条链路做成闭环的产品**——这正是本清单的窗口。

更关键的是，本仓已经把这条链路的每一段在真机上验证过，Top 10 中绝大多数点子是「编排已验证链路 + 补一个薄服务/一层空间渲染」，而不是从零研究：

- **采集与播出骨干**：`spacepro cast flv-start` 唤醒 `PicoCast`（`com.pvr.picocast`）在头显 `wlan0:3342` 提供 **3840×2160@30、约 15 Mbps 的 HTTP-FLV**（`/test.flv?abr_pts=-800`，流头 `FLV\x01`）；USB `adb forward tcp:13342 tcp:3342` 或仓库已验证的 tailcat 用户态 WireGuard 回环 `127.0.0.1:13342` 可绕开 macOS 本地网络权限与 Wi-Fi 波动；`cast flv-check`、`cast obs-doctor`（OBS 33.0.3 `SetVideoSettings` 崩溃 guard、`.sentinel` 锁清理、Local Network 体检、PDC/PICO Connect 互斥）、`cast camera`（scrcpy 取 VST 物理相机帧，强制 `--no-audio` 守卫）、`cast spatial-shot`、`xr capture-video`（直接从 `:13342` 经 ffmpeg 录 4K 演示片）齐备。
- **多源矩阵**：官方拓展坞 **DP_IN0/DP_IN1/HDMI-in/全功能 USB-C** 三路视频输入一键切换（`spacepro xr dock-status` 读通道；影视飓风实测 PC/PS5/Switch 同接、DP 直连延迟几乎不可感）；MS2130 UVC 采集棒经内核 `CONFIG_USB_VIDEO_CLASS=y` 已验（`spacepro gaming` 含 UVC 审计）；PICO 互联把 Mac/Windows 投为最多 3 块自由排布虚拟屏；Moonlight/Artemis + Sunshine、Chiaki-ng 等串流源可经侧载 APK 入画；MediaProjection 可抓任意侧载 App（B 站/抖音/影视 APK）。
- **空间深度内核**：`examples/stereo-viewer`（视差放映室，包名 `dev.spacepro.stereoviewer`）已真机跑通 **MiDaS v2.1 small（256×256 输入，33,507,904 字节权重 SHA-256 固定校验，MIT/Apache 许可）→ 浮点相对逆深度 → DIBR 重投影补边 → `StereoImage(ImageBitmap, TextureLayout.SideBySide)` 双眼输出**，模型完全离线；`examples/spatialml-litert` 与 `spacepro xr spatialml` 封装 LiteRT/QNN Hexagon NPU 管线；`docs/SM8850P_OFFLINE_BENCHMARKS.md` 有端侧基准；Sense Pack 6.3.4（`com.pico.spatial.sense:sense`）的 `MeshTrackingManager`/`PlaneTrackingManager`/`WorldTrackingManager`（每应用最多 1024 个持久锚点）与三点非共线标定（`docs/OS6_APP_EXPLORATIONS.md` 已真机验证）提供房间锚定与家具遮挡。
- **语音/字幕/投递/编排**：`holovoice-xr`（守护端口 `:9488`）的前台麦克风守护、16 kHz PCM、sherpa-onnx SenseVoiceSmall 离线 ASR、CAM++ 声纹、`/ws/captions` 与 `/api/v1/events` 字幕流，已被 `spacepro captions run/status/stream/speakers/enroll` 封装；`gazedrop-xr`（`:9499`，mDNS `_gazedrop._tcp`、X25519 配对、`gazedrop://beam` 深链）可投递文件与 Agent Context Capsule；`netsight-mr`（`:9477`）的 mDNS/WS 桥、AGSL/Kiroshi 着色器与锚点 API 可反哺粒子与弹幕层；`pico-space-pro-kit` 的薄 MCP（stdio JSON-RPC，工具由 CLI schema 自动导出，`--readonly`/`--allow-write` 安全闸）让 Persona/Buffin 等本机 Agent 能编排整条影音流水线。
- **眼手交互与赛事窗口**：InteractionKit 把眼动 + 裸手捏合、手部射线、手柄射线统一映射为 Shared Space 标准点击/拖拽（热区 ≥60 dp）；原生 OpenXR 运行时含 `XR_EXT_eye_gaze_interaction`、`XR_PICO_eye_tracking` 与手部 26 关节扩展，眼动权限 `com.picovr.permission.EYE_TRACKING`；触觉走 `rememberSpatialHapticFeedback()` 与手柄 `gamepad.hapticActuators`。今天 2026-12-04，**PICO Space Program 中国区提交截止 2026-12-19 09:00（UTC+8）**，真机测期 12-04 至 12-18，12-26 北京决赛；三大赛道（PICO Spatial Kotlin ¥60,000、Unity/OpenXR 各 ¥20,000）+ 跨赛道「最佳创意创作者」¥10,000，硬门槛多窗口与 30 分钟无崩溃，开源可二次开发加分；Global「Build with AI」Devpost 截止 2027-02-01、无需实体头显（模拟器 + `pico-cli`），$50,000 奖池含 Agentic 专项。影音项目天然产出 B 站传播素材，与大赛社媒/创意评分双向加成。

**因此本领域的排序遵循三条判据**：

1. **链路复用度 × 3 天可演示确定性**。Top 1 的骨干是全仓成熟度最高的 cast/OBS/MCP/GazeDrop/HoloVoice 链路，招牌的新空间层只做薄切片；而情感上限最高的「时光锚点」（m07）原案合并了 16 个子系统（CLIP/LoFTR 同地点对位、LivePortrait 微动、ArcFace 跨年聚类、MV-HEVC 解析、多 PICO 共享锚点、开放格式），3 天只能交付单组照片的锚定视差画廊，feasible 仅 4.0——评分如实反映「承诺越大、赛期越险」。
2. **「屏幕里的内容走进房间」的第一帧奇观 + 可录制传播闭环**。本领域所有王牌都满足同一结构：**空间合成层（3D 弹幕、分层主体、深度字幕、粒子乐手）本就在头显合成视野内，被 `:3342` FLV 一起播出/录制，OBS 无需二次合成**；每个产品都必须能在 3 天内录出 15–60 秒「先给旁观者看成品、再揭晓机制」的钩子，并经 GazeDrop/ADB Intent 回到手机与 B 站/抖音发布草稿。
3. **版权、平台与隐私合规是影音领域的生死线**。只拉公开流、自有媒体库与用户有权观看的信号；推流到 B 站/抖音必须使用用户自己的账号与密钥（仓库零凭据、密钥只存本地）；发布动作只调起发布页/存草稿，需用户明确确认；B 站弹幕/礼物为公开实时数据，做实时展示与本地短期缓存，不搭建受版权内容的再分发库；DRM 流媒体只做 ADB media-session 进度同步，不抓解密帧；第三方音乐捕获限定个人聆听/学习场景；家庭照片与眼动数据默认本地处理、分享前预览。

一个贯穿性架构判断：**本领域需要一个公共 Go 总线 `media-bridge`（建议端口 `:9620`）与一个公共空间渲染库 `spatial-media-kit`**。前者统一片源/流探测、PTS 播放时钟、弹幕/礼物 WS、三路导播信号（gaze 坐标、VAD 语音能量、弹幕密度）、OBS WebSocket 控制、切片任务队列与手机/平板导播 PWA，并把 `live.start/stop`、`director.cut`、`danmaku.*`、`clip.*` 注册为 spacepro MCP 工具；后者提供深度车道 3D 文字/评论卡、AGSL 粒子与 SpatialMesh 碰撞遮挡、凝视 dwell 卡片、捏合锚定、深度字幕卡与节拍粒子等可复用组件——m01/m02/m05/m10 四个点子共用它。**赛期主力是 m01 一人 MR 直播导播台**（把已验证链路编成一人直播闭环，最贴 kit 资产与 Agentic/社媒加分，总分 25.5 第一）；**m02 弹幕银河**是奇观与 B 站文化共鸣上限（wow 9.6）；**m04 立体透镜**是影院/直播/修复/字幕各候选共用的深度内核与开源杠杆（value 9.0）；**m05 字随人走**是 HoloVoice 旗舰的空间化升级与无障碍评委牌。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、B 站/抖音跨圈传播力、评委记忆点、围观友好度 |
| **feasible（3 天可行性）** | 对 `stereo-viewer` / cast / HoloVoice / GazeDrop / kit MCP 等已真机验证资产的复用度、API/SDK/协议成熟度、硬件依赖与赛期确定性 |
| **value（用户/生态价值）** | 真实人群频次与痛点强度、创作者经济与无障碍/家庭/教育场景、比赛创新分、开源生态杠杆、付费/上架前景 |

下文 Top 10 按总分降序；括号内 `cXX` 为本次跨域融合工作流的候选编号，便于与评审底稿追溯。每个点子给出评分明细、卖点、目标用户、眼手体验流程、技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

### Top 10 速览

| 排名 | 标题 | 候选号 | 总分 | 挂靠项目 / 新仓 | MVP 一句话 |
| ---: | :--- | :--- | ---: | :--- | :--- |
| 1 | 一人 MR 直播导播台：4K 视野直推 B 站、多机位眼神切台、弹幕反向进房间 | c15 | 25.5 | `pico-space-pro-kit` cast/OBS/MCP + 新仓 `mr-live-director-xr` / `media-bridge` | 4K FLV 进 OBS 推 B 站，头显/VST/UVC/HDMI 多源眼神切台，弹幕变房间 3D 特效，自动竖屏切片 |
| 2 | 弹幕银河 Danmaku Galaxy：把 B 站十年弹幕变成可漫步的空间文明 | c1 | 25.4 | 新仓 `danmaku-galaxy-xr` + `danmaku-bridge`（并入 `media-bridge`） | 一个经典 BV 的数万弹幕按深度车道飞成银河，凝视展开评论卡、捏合钉墙，名场面风暴 + WebXR 分享 |
| 3 | 时光微缩馆 Diorama：任何一张图 30 秒在茶几上长成可走入的立体微缩剧场 | c11 | 24.7 | 演进 `examples/stereo-viewer` + 新仓 `diorama-xr` / `diorama-pipeline` | 任意图片经端侧深度三层分层锚到茶几，捏合缩放绕行、掀开前景推近，一键烘焙 9:16 视差梗片 |
| 4 | 立体透镜 StereoLens / OmniDepth：任意信号源的系统级实时 2D→3D 运行时 | c3 | 24.0 | 直接演进 `examples/stereo-viewer` + `spatialml-litert`，新仓 `stereolens-xr` | 直播/B 站/HDMI/UVC 信号经 NPU MiDaS+DIBR 变可调景深双眼 3D，眼神驱动收敛，偏头有视差 |
| 5 | 字随人走 CaptionDepth：钉在角色嘴边的 3D 字幕、方位音效与无障碍影音套件 | c20 | 24.0 | 升级 `holovoice-xr` + `examples/stereo-viewer`，新仓 `caption-depth-xr` | 双语字幕按深度钉在说话角色脸旁、切镜沿 3D 路径飞行，声音事件变方位图标，凝视放大捏取 |
| 6 | 眼动中之人 EyeVMC：PICO 眼手头加旧手机的零成本 VTuber 动捕直播棚 | c25 | 24.0 | 新仓 `eye-vmc-xr` + `eyevmc-bridge`；与 `cross-device.md` EyeAvatar 协同 | 头显眼/头/手数据经 VMC/OSC 驱动 Mac 上 VTube 皮套，旧手机补全身，SC 到来皮套眼看 ID、捏合切场 |
| 7 | 时光锚点 Memory Seats / TimeAnchor：把任意老照片里的人请回今天的房间 | c10 | 23.1 | `gazedrop-xr` + `stereo-viewer` + 新仓 `time-anchor-xr` / `spatialalbum-spec` | 单组老照片深度重建锚到真实沙发，手动年份轴 + 凝视重演，录「和爷爷同框」短片并导出 .spatialalbum |
| 8 | 扫码入厅 Spatial Lounge / 同厅：手机浏览器零安装的异地同步放映派对 | c7 | 23.0 | kit 无线桥骨架 + `examples/webspatial-react`，新仓 `spatial-lounge` | 头显当局域网影院服务器，手机扫码零安装入座同步看片、座位空间弹幕，本机 Agent 当影评搭子 |
| 9 | 破屏请人 ScreenWalker / Frame Fisher：把画面里的人或物体一把摘进真实房间 | c16 | 22.6 | `stereo-viewer` / `spatialml-litert` + 新仓 `screen-walker-xr` | 暂停名场面凝视选物、捏合把带 alpha 立体主体摘到茶几锚地遮挡，收藏编排 + 9:16 同框梗片 |
| 10 | 分轨乐队 StemRoom：一首歌拆成四个能抓在手里、能走位混音的空间乐手 | c18 | 22.3 | `holovoice-xr` 音频经验 + 新仓 `stem-room-xr` / `stem-splitter` | Mac Demucs 拆四轨锚成房间光雕塑声源，捏拖走位混音、凝视 solo、节拍粒子 + 手柄震动 |

> 同分说明：m04/m05/m06 同为 24.0，排序按「领域内核杠杆（m04）→ 资产契合与社会价值（m05）→ 窄众但可行性最高（m06）」。m07 总分 23.1 低于 m08 的 23.0 之上的排序位，但其 wow 9.7 / value 9.4 为全表最高，是赛后/Global 赛道的情感王牌，赛期只交付收敛切片。

---

## 2. Top 10 点子详案

### Top 1 · 一人 MR 直播导播台：4K 视野直推 B 站、多机位眼神切台、弹幕反向进房间

**编号 m01（融合候选 c15）｜ 总分 25.5/30（wow 9.2 · feasible 7.0 · value 9.3）**

- **一句话卖点**：一个人、264 g 眼镜加一台 Mac 就是完整直播间——PicoCast 原生 4K FLV 进 OBS 推 B 站/抖音，头显第一视角、彩色透视第三人称、UVC 房间机位、官坞 HDMI 主机与 PICO 互联三屏在导播墙间一键或眼神切换；观众弹幕礼物实时变成你房间里被家具遮挡的 3D 特效，下播 AI 自动切出二十条带字幕梗音效的竖屏切片并分发。
- **目标用户**：B 站科技区/数码区头部与腰部 UP 主（首发期 PICO 内容红利最大的一群人）、一人主播与虚拟主播、PS5/Switch 游戏主播、知识区老师（课堂凝视导播）、展会/赛事直播团队、PICO Space Program 评委与「Build with AI」Agentic 专项受众；应用商店编辑与开源社区。

**核心体验流程（眼手交互）**

1. **开播准备（链路一键化）**：Mac 上执行 `spacepro cast flv-start`（USB 时自动 `adb forward tcp:13342 tcp:3342`，无线时用 tailcat 回环或直连头显 `wlan0:3342`）唤醒 PicoCast，按输出的 OBS 配置把 `ffmpeg_source` 指向 `http://127.0.0.1:13342/test.flv?abr_pts=-800`（`hw_decode:true`、`buffering_mb:1`、`reconnect_delay_sec:1`、静音源）；`spacepro cast camera` 经 scrcpy 取 1080p VST 透视帧作「现实机位」；MS2130 广角 UVC、旧手机 RTSP/IP 摄像头作房间机位；官坞 DP_IN0/DP_IN1 接 PS5/Switch（`spacepro xr dock-status` 回读源状态）；PICO 互联三虚拟屏与 Moonlight 为额外源。`media-bridge`（`:9620`）生成源注册表与二维码，手机/平板浏览器扫码即开导播台 PWA。
2. **导播墙与眼神切台**：头显内 Spatial Compose 导播 Subwindow 显示 Program/Preview 与全部源缩略图（`Form.Planar` 小窗 + 状态灯）；**凝视某源 dwell 0.5 s 出现切台环，捏合确认**，经 OBS WebSocket v5 调 `SetCurrentProgramScene`/`SetCurrentPreviewScene` 与源可见性；**裸手捏合拖拽画中画**改位置/大小（Pinch 关节点 One-Euro 平滑），手柄射线与手机大按钮提供完整回退；切台动作在手机台与头显窗双向同步。
3. **三路信号自动导播**：`media-bridge` 融合三路信号——头显 gaze 坐标（原生 `XR_EXT_eye_gaze_interaction`，不可用时降级 `XRViewerPose` 头向射线）、VAD 语音能量（复用 HoloVoice 前台麦克风守护与 16 kHz PCM 能量包络）、弹幕密度（danmaku 桥每分钟计数与关键词）；规则引擎输出切机建议或自动动作，例如「gaze 持续锁定 VST 现实机位 2 s → 切第三人称」「弹幕密度 10 s 内超阈值 → 切弹幕特效全景并推画中画」；所有自动切台写审计日志、可一键撤销，默认「建议模式」，主播可在手机台开「全自动」。
4. **9:16 智能重构**：gaze 坐标 + 轻量主体检测（SpatialML/MobileSAM 或 Mac 端）驱动 1080×1920 竖屏安全框，OBS 裁剪/滤镜或 ffmpeg 后处理把 4K 横屏重构为竖屏 Program；头显空间合成层（3D 弹幕、礼物特效、字幕）本就在 FLV 画面内，**播出流自带空间特效，OBS 无需二次合成**。
5. **弹幕反向进房间**：danmaku-bridge 按直播间号走 B 站直播公开弹幕协议（`getDanmuInfo` 取 token 与 host 列表 → `wss://broadcastlv.chat.bilibili.com/sub`，16 字节包头 + op 2 心跳/op 7 认证/op 5 命令，protover=2 时 zlib 压缩），把弹幕、`SEND_GIFT` 礼物、`SUPER_CHAT_MESSAGE` 醒目留言、`GUARD_BUY` 舰长事件经 WS 回灌头显 `spatial-media-kit` 层：每条弹幕分配 z 深度车道与速度，AGSL 3D 文字粒子经 Sense Pack Mesh/dToF 做真实家具碰撞遮挡——火箭从沙发后升空、礼花在天花板炸开、SC 变成悬浮卷轴；**凝视 SC 0.4–1.2 s 急停放大展开全文，捏合可钉成 WorldAnchor 卡片**；HoloVoice 对 SC 做离线朗读并输出实时字幕。
6. **下播切片与分发闭环**：`media-bridge` 切片工厂按「弹幕密度 + 音频能量（ffmpeg `ebur128`/silencedetect）+ 眼手事件 + 手动标记」自动选 15–60 s 片段，ffmpeg 完成竖屏重构、ASS 烧字幕（HoloVoice ASR 时间戳）、套梗模板/音效、抽帧生成封面（`spacepro cast spatial-shot` 或 ffmpeg + 本地模板）；成片经 GazeDrop 回手机，或用 ADB Intent 调起抖音/B 站发布页（**只到发布页/存草稿，发布需用户确认**）；MCP 暴露 `live.start/stop`、`director.cut`、`clip.list/export`，Persona/Buffin 可无人值守编排整场直播与切片。课堂场景复用同一引擎：老师目光到试管/实验装置自动推近 + 重点角标，课后生成 WebXR 环视复习页。

**技术方案**

- **采集/播出**：全部复用 `pico-space-pro-kit` `internal/cast` 与 `spacepro cast`/`xr capture-video`（4K FLV、flv-check、obs-doctor、camera、spatial-shot）；OBS 侧用 obs-websocket 5.x（Go 客户端可选 `github.com/andreykaipov/goobs` 或自写 JSON-RPC over WS，默认 `127.0.0.1:4455`）；RTMP 推 B 站/抖音走 OBS 原生输出或 ffmpeg `flv → rtmp`；**严守 OBS 33.0.3 红线：不调 `SetVideoSettings`（Qt 跨线程断言崩溃），改分辨率/帧率先退 OBS 编辑 Profile `basic.ini`；启动前清 `.sentinel/run_*` 锁；引导用户在 macOS 系统设置给 OBS 开本地网络权限**；`cast obs-doctor --strict` 作为开播前体检。
- **新公共服务 `media-bridge`**（建议新仓 `Boulea7/media-bridge` 或先作为 kit `internal/media` 包，单静态 Go 二进制，端口 `:9620`）：源注册表与健康轮询（FLV/RTSP/UVC/HDMI 状态）、OBS WS 客户端与场景状态机、三路信号融合规则引擎、弹幕适配（B 站直播 WS + 历史 XML/seg protobuf）、切片任务队列（ffmpeg/ffprobe 子进程 + 进度）、手机/平板导播 PWA（React + Vite 静态托管，WS 实时状态，移动端 Safari/Chrome 基线）、MCP 工具经 kit schema 自动导出（写操作受 `--allow-write`/`--confirm` 闸保护）。
- **头显端 `mr-live-director-xr`**（Kotlin Spatial Compose 6.3.4 + Sense Pack，建议包名 `dev.mrlive.director`）：导播 Subwindow、Program/Preview 墙、画中画手势操纵、`spatial-media-kit` 弹幕/礼物空间层（AGSL 文字粒子、`MeshTrackingManager` 遮挡、`WorldTrackingManager` 钉卡）、gaze dwell 交互与触觉反馈；眼动权限与 OpenXR 扩展按 `docs/CONTROLLERS_AND_TRACKERS.md` 核验，眼动不可用降级头向。
- **切片工厂**：ffmpeg 场景检测/音频能量/裁剪/`drawtext`+ASS 字幕/模板 overlay/封面；ASR 时间戳复用 HoloVoice sherpa-onnx/SenseVoice，Mac 侧可选 whisper；梗模板与音效全部原创或 CC0（Kenney/Poly Haven 类许可清单随仓）。
- **合规设计**：推流密钥只在用户本机 OBS/配置中，公开仓库零密钥；仅推用户本人账号；MVP 演示用 B 站测试直播间/本地 RTMP；弹幕仅实时展示公开事件；切片素材为本人直播内容；发布动作必须人工确认；版权音乐给出检测提示。

**MVP 范围（1–3 天）**

- **Day 1**：Mac 主链路跑通——`cast flv-start` → OBS `ffmpeg_source` 收 `:13342` → OBS 推本地 RTMP 或 B 站测试直播间；`media-bridge` 源列表 + 手机导播台（源状态、切场景、开始/停止推流、音量）+ OBS WS 切 Program 真机验证。
- **Day 2**：头显 Spatial Compose 导播窗（Program/Preview + 捏合切台 + 画中画拖拽 + gaze/按钮双输入）；接入第二源 `cast camera` VST 机位；gaze 坐标在手机台显示 9:16 安全框。
- **Day 3**：danmaku-bridge 接 B 站测试直播间 → 头显简单深度车道弹幕（限流、Mesh 遮挡）+ SC 凝视卡片；切片工厂自动出 3 条竖屏切片（能量+密度选段、烧字幕）；录 90 秒「一人多源导播→推 B 站→弹幕入房→出切片」演示；`spacepro xr soak-test` 30 分钟 + Perfetto。礼物 3D 特效、全自动切机规则、MCP Agent 编排列为第二阶段（MCP `live.start/stop` 可先薄封装）。

**惊艳点**：「一个人、一副 264 g 眼镜加一台 Mac 就是完整直播间」本身就是 B 站科技区的爆款选题；弹幕礼物从屏幕里反向飞进你的客厅、被沙发遮挡、在天花板炸礼花，是观众第一次「参与主播的房间」；下播自动二十条切片构成创作传播闭环——评委与观众都能在 90 秒内看懂。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 原案合并范围过大（12 个机制），3 天做不完 | MVP 严格收敛为「一人多源导播 → OBS 推 B 站 + 手机切台」主工作流；空间弹幕房只做车道+SC 卡；切片做 ffmpeg 胶水；其余进路线图 |
| OBS WebSocket/版本与 macOS 权限坑 | 只用场景切换/源可见性等安全请求；禁 `SetVideoSettings`；`obs-doctor` 前置体检；手机台与 OBS 手动操作双兜底 |
| B 站弹幕协议变动/风控/登录态 | 用公开 Web 协议与匿名直播间 token；字段容错与重连；失败降级为手动输入/轮询；不实现任何账号登录与私有接口 |
| 眼动坐标精度/延迟导致误切 | 头向射线为完整可玩基线；gaze 切台默认建议模式 + 0.5 s dwell + 迟滞；关键切换保留捏合/按钮确认 |
| 推流账号与密钥安全、平台合规 | 密钥用户自配且不入库；演示用测试直播间；只推本人账号；发布/投稿一律用户确认；文档写明版权与平台规则 |
| 4K FLV + 空间弹幕 + 录制并发的性能/发热 | 4K 解码与推流在 Mac/OBS 侧，头显只渲染合成层；弹幕活跃粒子上限与纹理池；soak/Perfetto 验收；USB 环回优先于 Wi-Fi |
| macOS 本地网络拦截 OBS 拉流 | 主路径用 `adb forward`/tailcat 回环 `127.0.0.1:13342`；文档给出 Local Network 授权与重启 OBS 步骤 |

**挂靠项目 / 新仓库名建议**：采集/投屏/体检/录制/MCP 全部挂靠 **`Boulea7/pico-space-pro-kit`**（`internal/cast`、`cmd/spacepro cast|xr|mcp`）；弹幕朗读与字幕挂靠 **`Boulea7/holovoice-xr`**；切片/上下文投递挂靠 **`Boulea7/gazedrop-xr`**；与 `social-comm.md` Top 10 **GazeStage**（观众扫码进场、嘉宾入座、粉丝道具锚房，偏观众侧社交）和 `iot-hack.md` Top 4 **EyeCut**（眼神导播 + MR 借景演播室 + 弹幕指令防火墙，偏 IoT 联动/安全）形成「主播生产侧（本文 m01）—观众进场侧（GazeStage）—设备指令侧（EyeCut）」三件套，共享 `media-bridge` 信号总线；PICO 端新仓 **`Boulea7/mr-live-director-xr`**，公共总线新仓 **`Boulea7/media-bridge`**（`media-bridged :9620`）。

---

### Top 2 · 弹幕银河 Danmaku Galaxy：把 B 站十年弹幕变成可漫步的空间文明

**编号 m02（融合候选 c1）｜ 总分 25.4/30（wow 9.6 · feasible 7.0 · value 8.8）**

- **一句话卖点**：B 站视频与直播的弹幕不再是贴屏滚动条，而是按时间戳、热度和情绪分深度层飞行的光粒与留言卡；凝视一条它停在面前展开全文，捏合钉成跨会话的墙上星图，一个经典视频的数万历史弹幕会聚成可以走进去的评论银河。
- **目标用户**：B 站原生弹幕文化用户与老用户（十年弹幕考古）、科技区/鬼畜区 UP 主（二创录屏素材）、独立游戏开发者与 visionOS 设计师、PICO 大赛评委、开源维护者、大学生、玩梗 Z 世代、音乐区听众（MV 弹幕）；「最佳创意创作者」与社媒传播奖受众。

**核心体验流程（眼手交互）**

1. **选片入河**：头显内 Spatial Compose 搜索或粘贴 BV 号（也可从 GazeDrop 收到的视频胶囊一键带入）；`danmaku-bridge` 按 cid 拉取历史弹幕——全量 XML（`https://comment.bilibili.com/{cid}.xml`，`<d p="时间,模式,字号,颜色,时间戳,...">`）与分段 protobuf（`/x/v2/dm/web/seg.so?type=1&oid={cid}&segment_index={i}`），Go 解析、去重、按时间轴与密度分车道；提供「视频同步模式」（弹幕与播放器 PTS 对齐，边看边飞）与「银河漫步模式」（按发送年份/热度/情绪重新布局成可漫游星云）。
2. **生成银河**：每条弹幕成为带颜色（会员色/关键词情绪着色）、z 深度车道、速度与生命周期的 3D 文字粒子或评论卡；名场面高密度区聚成旋转星云团；粒子与 Sense Pack Mesh/dToF 真实家具碰撞遮挡，弹幕绕沙发、书架、墙面飞行；用户以 6DoF 在客厅中绕行穿过弹幕河。
3. **凝视展开**：**视线扫过一条弹幕 0.4–1.2 s**（`XR_EXT_eye_gaze_interaction`，头向降级），目标弹幕减速悬停到面前，dwell 进度环收缩 + 轻震，展开评论卡：头像、全文、发送时间、字号颜色、点赞/回复等公开字段；可选 HoloVoice 朗读。
4. **捏合钉墙**：**裸手捏合抓取评论卡**，移动到真实墙面/锚点，松开写入 `WorldAnchor` 持久化；受每应用 1024 锚点上限约束，只持久「精选钉卡」（建议每墙 ≤64 张），千级星图用一个根锚点 + 本地坐标布局；跨重戴恢复「我的弹幕星图」。
5. **名场面风暴**：密度与关键词（「前方高能」「名场面」「泪目」）触发风暴模式——弹幕沿时间轴加速汇成漩涡，AGSL 粒子爆发 + 空间音效 + 手柄震动；手机 PWA 经 LAN WS 当遥控器（选 BV、调车道密度/速度、切换模式），手机语音发弹幕挂 HoloVoice sherpa ASR 经桥发送（仅直播/自己房间场景）。
6. **策展与分享**：MCP 暴露 `danmaku.fetch/pin/curate`，Persona/Buffin Agent 可自动策展「今日梗墙」（按热度/年份/关键词聚类）；漫游过程用 `spacepro xr capture-video` 录屏，或导出自包含 WebXR 只读银河链接（复用 `examples/webxr-webspatial`）；精选钉墙经 GazeDrop 发卡片给朋友。

**技术方案**

- **弹幕协议层**：Go `danmaku-bridge`（作为 `media-bridge` 子服务或独立 `:9621`）：`encoding/xml` 解析历史 XML；按公开 protobuf schema 解码 seg 响应（`DmSegMobileReply.elems`）；直播 WS 协议同 m01；本地 SQLite/JSON 缓存按 BV/cid 分目录，带频率限制与 User-Agent 标识；不做登录态、不做批量再分发。
- **空间渲染层（`spatial-media-kit` 首发组件）**：Spatial Compose + AGSL/GLSL；3D 文字用「文字纹理图集 + 实例化 Billboard 卡片」而非真 3D 字体（性能与中文清晰度）；粒子用实例化 quad/点精灵，活跃弹幕上限约 3000、超出按热度淘汰；深度遮挡由 Spatial 渲染管线 + `MeshTrackingManager` 保证；锚点用 `WorldTrackingManager`；眼动 dwell 用射线-卡片求交 + 迟滞。
- **同步**：视频同步模式下桥服务维护 PTS 时钟，弹幕 `progress`（毫秒）映射到播放时间，播放器可用自有 Spatial Compose 播放器或对侧载 B 站 APK 用 ADB `media_session`/`dumpsys media_session` 软同步 + FLV 取帧（跨 App 弹幕层）。
- **Web 分享**：React + WebXR/Three.js 只读银河页（数据为导出的精选 JSON），手机浏览器可 3DoF 转头浏览。
- **MCP/Agent**：`danmaku.curate` 输出聚类梗墙 JSON；Agent 策展结果可直接生成空间钉墙布局。

**MVP 范围（1–3 天）**

- **Day 1**：Go 桥拉一个经典 BV 的 XML 弹幕（1–3 万条）→ 头显三深度车道粒子（按 PTS 飞行、颜色、速度）+ Mesh 遮挡 + `cast` 录屏验证「弹幕河」第一帧。
- **Day 2**：凝视 dwell 评论卡展开（全文/时间/颜色）+ 捏合抓取 + 钉 20 张精选卡到真实墙面并锚点持久化 + 手机 PWA 选片/调密度。
- **Day 3**：密度触发名场面风暴（粒子漩涡+音效）+ 录 60 s「走进评论银河」演示 + WebXR 只读链接导出 + 30 分钟 soak。protobuf 分段、直播实时弹幕、千级锚点墙、Agent 策展列 v2。

**惊艳点**：一个经典视频的数万弹幕会聚成可以走进去的评论银河，2015 年的「前方高能」与今天的抽象弹幕在同一空间飞行；凝视一条它停下展开、捏合钉成跨会话星图——这是最直接的 B 站文化刷屏母题，录屏二创天然成立（wow 9.6 全表最高）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| AGSL 3D 文字粒子 + Mesh 遮挡 + 眼动 dwell 仓内无现成范式 | MVP 用车道 Billboard 粒子 + 标准卡片交互；真 3D 文字/复杂碰撞列 v2；先复用 netsight 的 AGSL/锚点经验 |
| WorldAnchor 每应用 1024 上限 | 只持久精选卡；星图整体挂一个根锚点，其余为本地坐标；提供「导出星图卡片」 |
| 弹幕接口变更/反爬/频率限制 | XML/seg/直播 WS 多源互为备份；本地缓存；请求限速与公开 UA；仅个人非商用 |
| 奇观之后日常留存弱 | 定位「经典视频重游 + 个人梗墙策展」，与 m01 直播弹幕、m08 放映厅共用总线；Agent 每周策展 |
| 中文文字在粒子中模糊/性能差 | 纹理图集 + 大字号卡片 + 实例化；小字只在凝视卡片中高清渲染 |
| 数据版权与昵称/头像隐私 | 仅展示平台公开弹幕；不提供原文库下载服务；分享页默认只含精选与脱敏字段 |

**挂靠项目 / 新仓库名建议**：弹幕总线是 m01 的共享 `danmaku-bridge`（建议并入 **`Boulea7/media-bridge`**）；空间着色器/锚点经验复用 **`netsight-mr`**；桥接与文件投递复用 **`gazedrop-xr`** 与 kit 无线桥；语音发弹幕/朗读挂 **`holovoice-xr`**；WebXR 分享复用 `examples/webxr-webspatial`、`examples/webspatial-react`；PICO 端新仓 **`Boulea7/danmaku-galaxy-xr`**（包名 `dev.danmaku.galaxy`）。

---

### Top 3 · 时光微缩馆 Diorama：任何一张图 30 秒在茶几上长成可走入的立体微缩剧场

**编号 m03（融合候选 c11）｜ 总分 24.7/30（wow 9.4 · feasible 7.0 · value 8.3）**

- **一句话卖点**：一张发黄全家福、群里的梗图或 B 站截图丢进头显，就在真实茶几上长成带前后层次的微缩场景——绕到侧面看见照片里原本被挡住的柜子，伸手掀开前景层就能钻进 AI 补全的老街；梗图还能和你本人 MR 同框，一键导出带视差的病毒竖屏，聚会时朋友的手机还能往场景里扔梗。
- **目标用户**：玩梗的 Z 世代与大学生（梗图创作）、B 站/抖音短视频创作者、有 PS5/Switch/Xbox 的玩家（封面跳进回忆）、家庭用户（照片微缩）、聚会人群、应用商店编辑、PICO 评委；CC0 素材与 UGC 模板社区受众。

**核心体验流程（眼手交互）**

1. **投喂图片**：经 GazeDrop 凝视投递、手机 PWA 上传、Android SAF/`spacepro` 无线 ADB 拉取相册，或 `spacepro cast camera` 用 VST 相机翻拍实体照片/游戏盒/海报（Camera2 + dToF 给 10–30 cm 封面做浮雕尺度）；支持单张照片、Live Photo/短视频逐帧与梗图。
2. **30 秒分层生长**：端侧 MiDaS Small 256/Depth-Anything 估深 + 人像/主体分割（MODNet/SAM-tiny）→ 生成前/中/后多层带纹理弯曲网格，复用 `stereo-viewer` 的 DIBR 补边填补视差空洞；空洞较大时 Mac 管线跑轻量 inpaint/outpaint（LaMa/OpenCV）补全；道具用 Kenney/Quaternius/Poly Haven CC0 资产。
3. **锚到茶几**：`PlaneTrackingManager` 检测桌面或复用《描图桌》三点非共线标定把微缩底座锚到真实茶几/墙面（默认约 60 cm 景箱尺度）；dToF Mesh 做深度遮挡，底座投柔和接触阴影。
4. **绕行与掀开**：用户 6DoF 绕看，侧视产生真实层间视差；**捏合缩放/旋转整个景箱**（One-Euro 平滑）；**捏合「掀开」前景层**触发相机沿深度层推近并进入「步入模式」（推近带速度 ramp 与暗角，可随时退回）；凝视场景热点（人物/物体）弹出关联视频/语音/故事卡。
5. **梗同框与导出**：MR 录制合成彩色透视中的本人 + 3D 梗角色（`cast`/`xr capture-video`）；导出时虚拟相机烘焙 9:16 视差运镜（深度驱动位移）并自动套模板字幕与梗音效，生成竖屏短片；经 GazeDrop 回手机或 ADB Intent 调起抖音/B 站发布草稿。
6. **聚会扔梗（薄互动层）**：手机 PWA 选梗图/emoji/当场拍照，陀螺仪瞄准发射带刚体的 3D 投射物，与房间 Mesh/桌面碰撞、可被头显玩家裸手抓扇飞；手机同时拉 `:3342` FLV 观战并可触发自动集锦。

**技术方案**

- **深度分层内核**：直接复用 `examples/stereo-viewer` 已验证的 MiDaS tflite 加载（固定权重校验、离线）、深度缩放与 DIBR 重投影/补边代码，把「双眼 SBS 输出」扩展为「多层网格 + 纹理切片 + 层间空洞补全」；端侧推理走 LiteRT/QNN，半分辨率；Mac `diorama-pipeline`（Python）跑高质量 Depth-Anything V2 + 分割 + inpaint，输出分层包（网格/纹理/深度/锚点建议）经桥回传。
- **空间端**：Spatial Compose 锚定平面 + 自定义曲面网格 + 透明/alpha 边缘；InteractionKit 捏合变换；轻量物理（自研 impulse + 平面/网格碰撞查询或集成轻量物理库）服务聚会投射；`rememberSpatialHapticFeedback()` 给抓取/碰撞微震。
- **拍摄与导出**：`spacepro cast camera`（scrcpy `--no-audio`）/Camera2 翻拍；`xr capture-video` 录 MR；Mac ffmpeg 按深度图驱动虚拟相机做 9:16 视差运镜、ASS 字幕与音效模板；封面 `cast spatial-shot`。
- **素材与许可**：Kenney（CC0）、Quaternius（CC0）、Poly Haven（CC0），随仓附许可清单；用户图片仅本地处理。

**MVP 范围（1–3 天）**

- **Day 1**：单张示例图 → MiDaS 深度 → 三层 DIBR 微缩网格锚到茶几（三点标定）+ 捏合缩放旋转 + 偏头侧视视差，真机录出「图片在茶几上长出来」。
- **Day 2**：「掀开前景」推近步入（带舒适 ramp）+ 3 个预置热点故事卡 + 导出 15 s 9:16 视差短片（ffmpeg 运镜 + 字幕模板）+ GazeDrop 回传手机。
- **Day 3**：5 张内置示例（全家福/梗图/游戏封面/球赛截图/海报）+ 手机 PWA 扔 emoji 投射（桌面平面碰撞简化版）+ 60 s 演示脚本 + soak 30 分钟。AI 补全走入、封面浮雕跳主机回忆、手机刚体 Mesh 碰撞、自动集锦列 v2。

**惊艳点**：「任意一张图 30 秒在茶几上长成可绕行微缩剧场」钩子简单强烈；绕到侧面看见照片里原本被挡住的柜子是「空间计算才有的真相时刻」；一键烘焙带视差的 9:16 梗片直接服务传播，聚会手机扔梗补上 UGC 与裂变闭环（wow 9.4）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 合并范围过宽（AI 补全走入/封面浮雕/主机跳转/手机物理/集锦） | 3 天只交付「茶几微缩馆本体 + 导出」；聚会互动做平面碰撞薄版；其余路线图 |
| 单目深度质量差、层间空洞穿帮 | 保守 3 层 + 复用 stereo-viewer 补边；默认微缩尺度降低米制承诺；高质量补全走 Mac |
| 「步入」推近引发晕动 | 推近带 ramp、暗角与座舱参照；默认只绕行不穿层；提供舒适档 |
| 图片版权/家庭隐私 | 全本地处理、分享前预览；梗图模板用原创/CC0；不做公开图库 |
| 手机投射物理与 Mesh 碰撞性能 | MVP 用桌面平面 + 简单凸包；投射物数量上限；头显端权威判定 |

**挂靠项目 / 新仓库名建议**：深度/DIBR 直接演进 **`examples/stereo-viewer`（视差放映室）**，平面锚定复用 `examples/spatial-measure` 与 OS6 三点标定；录制/投递复用 **`pico-space-pro-kit` cast** 与 **`gazedrop-xr`**；与既有《借景邮票》（`docs/SPATIAL_GAME_STUDIES.md`、mr-games 清单 m 系列）同属「图片→空间」谱系，但本项目定位**消费创作工具**而非游戏，避免重复；新仓 **`Boulea7/diorama-xr`**（Spatial Compose）+ **`Boulea7/diorama-pipeline`**（Mac 深度/补全/导出）。

---

### Top 4 · 立体透镜 StereoLens / OmniDepth：任意信号源的系统级实时 2D→3D 运行时

**编号 m04（融合候选 c3）｜ 总分 24.0/30（wow 9.0 · feasible 6.0 · value 9.0）**

- **一句话卖点**：不换播放器、不要 3D 片源——B 站、直播、老番、侧载 App、网页、Switch/PS5 的 HDMI 与 UVC 采集信号，经端侧 NPU 逐帧估深加 DIBR 重投影，全部变成可偏头绕看、带真实头部视差的立体画面，景深强度还跟着你的眼神自适应呼吸。
- **目标用户**：影视发烧友与私人影院用户、B 站科技区 UP 主（2D/3D 前后对比素材）、硬核极客/开源维护者、重度 Claude Code/Codex 程序员、PS5/Switch/Xbox 玩家、智能家居发烧友、赛博朋克粉丝、VR 健身用户（直播/课程源）；可做成付费播放器与开源深度内核。

**核心体验流程（眼手交互）**

1. **选源**：头显内「透镜」面板列出源注册表：自有播放器的本地/SMB/NAS 文件、yt-dlp/playurl 拉取的 B 站/直播/公开流、MediaProjection 抓的任意侧载 App、官坞 DP_IN0/DP_IN1 HDMI（主机）、MS2130 UVC、PICO 互联三虚拟屏、NDI/RTSP；`spacepro xr dock-status` 与 `spacepro gaming` UVC 审计显示源在线状态。
2. **起流与端侧估深**：源经 MediaCodec 解码到 Surface/HardwareBuffer，零拷贝纹理进 LiteRT/QNN Hexagon NPU，跑量化 MiDaS Small 256（已验证）/Depth-Anything-V2-Small Int8/ZipDepth（256–384p），半分辨率推理 + 时序 EMA/光流平滑防闪烁；Shared Space RSS 严守 2.5–3 GB，`soak-test` 监控 PSS 趋势。
3. **实时重投影**：复用 `stereo-viewer` 真机 DIBR 重投影与补边代码升级为流管线；v1 输出高质量 SideBySide 双眼 + 随头部姿态的视差位移，v2 在 Vulkan/OpenXR 渲染器输出 per-eye 深度网格与真正 6DoF 运动视差（而非固定假 SBS）；偏头时前景/背景按深度产生正确相对位移。
4. **眼神与捏合调景深**：原始眼动坐标（或头向）驱动注视点深度分配与收敛平面；**凝视景深滑块 dwell、捏合/手柄旋钮无级调景深强度与出屏量**，内置舒适区钳制（视差角/出屏距离上限）与一键「弱增强」模式。
5. **信号门与切源**：源探测、起流、参数、录制注册为 `spacepro` MCP 工具（`media.source.*`、`media.lens.*`）；手机 Web 信号门导播台扫码即用（选源/调景深/切源/看 FPS 与 NPU 占用）；**凝视主源 0.5 s 切换**。
6. **对比录制与分享**：透镜输出经 `cast`/`capture-video` 录制（SBS 或烘焙单眼视差），自动生成「2D 原片 vs 透镜 3D」对比短片；模型/景深/平滑参数导出为配置卡片经 GazeDrop 分享。

**技术方案**

- **模型与推理**：LiteRT `.tflite` + QNN NPU（`examples/spatialml-litert`、`spacepro xr spatialml doctor|model|pipeline`）；MiDaS Small 256 权重与校验流程已在 stereo-viewer 落地；Depth-Anything-V2-Small/ZipDepth 量化版按 `docs/SM8850P_OFFLINE_BENCHMARKS.md` 做 FPS/内存/功耗对照，GPU/CPU 回退路径。
- **渲染双路线**：v1 Spatial Compose + 自定义 Surface/`VideoMaterial` + `StereoImage` SBS（stereo-viewer 已真机）；v2 原生 OpenXR/Vulkan per-eye 网格（`examples/openxr-native` 路线），DIBR shader 按深度做左右眼偏移 + 空洞补边/边缘拉伸，接入 `XR_EXT_eye_gaze_interaction` 做注视点。
- **取流插件**：HTTP/RTSP 用 Media3/ffmpeg；UVC 用 UVCCamera（MS2130 已验 `CONFIG_USB_VIDEO_CLASS`）；HDMI-in 走官坞系统管线；MediaProjection + VirtualDisplay 抓侧载 App（Android 16 前台服务/授权合规）；NDI 用公开 SDK/协议桥。
- **时序与舒适**：深度帧间 EMA + 可选光流一致性；视差强度钳制、收敛距离可调、暗角与休息提醒；参数持久化。
- **总线**：源与参数纳入 `media-bridge :9620`，手机信号门与 MCP 共用。

**MVP 范围（1–3 天）**

- **Day 1**：一路源（本地文件或 HTTP 直播流，Media3/ffmpeg 解码）→ MiDaS 256 实时深度 → 复用 stereo-viewer DIBR 输出可调景深 SBS 双眼；捏合/手柄调景深强度。
- **Day 2**：加第二源（MS2130 UVC 或 yt-dlp B 站公开流）+ 时序平滑 + 头向/眼动驱动收敛点 + 实时性能读数（FPS/NPU/内存/温度）。
- **Day 3**：手机信号门（选源/景深/切源）+ 录制 30 s「2D→3D 前后对比」片 + 30 分钟 soak 与 benchmark 表；Vulkan per-eye 6DoF 网格作为 Day 3 实验分支，有真机时间则出原型，否则写入路线图与接口契约。

**惊艳点**：任意 2D 信号（B 站老番、直播、Switch/PS5 HDMI）经端侧 NPU 逐帧变成立体画面，偏头能绕看——「不换片源、不要 3D 片」的技术叙事在 B 站科技区前后对比视频里传播力极强；它是私人影院、直播、修复、字幕各候选共用的深度内核，开源 DIBR 库有社区杠杆（value 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 真 per-eye 网格 + 6DoF 头部视差仓内无渲染器基础 | MVP 交付「流→深度→可调景深 SBS + 头部位移」可用版；per-eye 网格列 v2 实验，文档诚实标注边界 |
| 深度闪烁/质量差导致不适 | 时序 EMA/光流平滑、保守默认景深、舒适钳制、弱增强模式；用户可调 |
| 信号源矩阵过大 | MVP 只做两源（HTTP/本地 + UVC）；其余实现统一 `Source` 接口插件，不承诺 3 天全通 |
| NPU 内存/发热/降频 | 半分辨率推理、Shared Space 内存红线、soak/Perfetto/温度采样；GPU 回退 |
| 版权/DRM | 只处理用户有权观看的信号；不绕过 DRM；DRM 源仅系统播放 + 外部深度不适用时明确提示 |
| SBS 在录制/投屏中观感 | 录制提供 SBS 与烘焙视差两版；cast FLV 为头显合成视野（单眼合成）用于演示 |

**挂靠项目 / 新仓库名建议**：直接演进 **`examples/stereo-viewer`（视差放映室）** 与 **`examples/spatialml-litert`**；采集复用 kit `cast`/`gaming`/`xr dock-status`；信号门与 m01/m08/m05 共用 **`media-bridge`**；新仓 **`Boulea7/stereolens-xr`**，并把 DIBR/深度重投影核心抽为可独立开源的 **`dibr-core`** 库（MIT/Apache，保留 MiDaS 许可声明）。

---

### Top 5 · 字随人走 CaptionDepth：钉在角色嘴边的 3D 字幕、方位音效与无障碍影音套件

**编号 m05（融合候选 c20，聚焦旗舰 CaptionDepth + CineAnchor 两件）｜ 总分 24.0/30（wow 8.4 · feasible 7.0 · value 8.6）**

- **一句话卖点**：看 B 站、直播、电影或任何侧载 App 时，字幕不再是底部黑条，而是跟着实时 2D→3D 景深钉在说话角色脸旁、切镜头时沿 3D 路径飞到新说话人；「敲门声/爆炸/笑声」变成从声源位置浮起的方位图标；听障用户与双语学习者第一次拥有空间字幕。
- **目标用户**：听障/重听用户（核心）、双语学习者与生肉观众、老片/外语片影迷、老师（课堂视频）、主播（SDH 字幕与连麦）、PICO 评委（无障碍与社会价值）、应用商店编辑；HoloVoice 现有用户的空间化升级人群。

**核心体验流程（眼手交互）**

1. **选源与字幕获取**：源矩阵同 m04（自有播放器本地/SMB、B 站 CC 与外挂 SRT/ASS 优先、侧载 App 经 MediaProjection + AudioPlaybackCapture/scrcpy、PICO 互联三屏、官坞/UVC）；有字幕轨直接解析（B 站字幕 JSON、SRT/ASS），无字幕调 HoloVoice 离线 ASR（sherpa-onnx SenseVoiceSmall）与 Mac whisper/HY-MT 翻译 tier，产出逐句时间戳与双语对照。
2. **说话人定位**：端侧 LiteRT 跑轻量人脸/嘴部检测（BlazeFace/MediaPipe Face Landmarker 类量化模型），HoloVoice CAM++ 声纹分离给出当前说话人；把说话人框中心采样 MiDaS 深度（复用 stereo-viewer 深度管线）得到银幕内 3D 坐标。
3. **字幕钉人 + 切镜飞行**：双语字幕卡以 WorldAnchor/世界坐标锚到角色脸旁深度位置，深度测试保证被前景遮挡时淡出而非穿帮；切镜头或说话人切换时，字幕卡沿 200–400 ms 3D 贝塞尔路径飞到新说话人；**凝视字幕卡 dwell 放大，捏合把卡抓到身边翻读历史句列表**。
4. **方位音效图标**：端侧 YAMNet（TFLite）+ 轻量目标检测把声音事件（敲门、爆炸、笑声、电话、雨声）分类，结合画面声源区域深度，在声源 3D 位置浮起脉冲 SDH 图标（如 `[敲门声]`）；CineAnchor 影院版用 Oboe/AAudio + PICO Spatial Audio HRTF 做头相关 3D 上混——对白钉幕布、环绕声按声像走位、按房间网格算混响。
5. **模式与舒适**：凝视设置或手柄切换「底部经典字幕 / 角色跟随 3D 字幕 / 双语 / SDH 说话人标签」四模式；字号、对比度、背景透明度、飞行开关可调；proximity 摘镜自动暂停（复用头显佩戴状态/kit `mac` wear-state 同类思路）。
6. **录制与社群**：字幕层在合成视野内随 `cast`/`capture-video` 播出录制；可导出烧录字幕片段供听障社群与 B 站；`spacepro captions stream` 已有 WS 客户端可直接接 HoloVoice 事件。

**技术方案**

- **语音/声纹/翻译**：直接复用 **`holovoice-xr`**（`:9488`，`spacepro captions run --provider local`、`speakers/enroll` CAM++ 声纹、`stream` 接 `/ws/captions` 或 SSE `/api/v1/events`）；字幕数据模型（句起止、文本、说话人、置信度）沿用其既有 schema。
- **深度与定位**：`examples/stereo-viewer` MiDaS+DIBR 提供逐帧深度；人脸/嘴检测经 `examples/spatialml-litert`/`spacepro xr spatialml` 部署；检测框 → 深度图采样 → 世界坐标（结合播放器巨幕位姿与标定）。
- **空间字幕**：Spatial Compose 文本卡片 + 世界锚定 + 路径动画； Spatial Audio 多源 Panner 或 Oboe 自做 HRTF；音频捕获用 Android `AudioPlaybackCapture`（受 Android 16 限制与 App 策略约束）+ `Visualizer`；禁捕获 App 走 Mac CoreAudio/BlackHole/ScreenCaptureKit 采集 PCM 经 tailcat 回环送 HoloVoice（与 m10 共用音频回环路径）。
- **事件识别**：YAMNet 521 类音频事件 TFLite 端侧推理，取 Top-k 与时间窗；视觉声源定位用检测框 + 深度。
- **无障碍验收**：过 `spacepro xr a11y-audit`（`pico-cli accessibility` runtime/project/inventory 契约审计）；遵循 WCAG 对比度/字号与「不依赖颜色单一通道」。

**MVP 范围（1–3 天）**

- **Day 1**：一路本地片 + SRT/ASS（或 B 站 CC）→ 深度坐标 → 3D 字幕卡锚在银幕内「说话人侧」深度带（先用画面分区 + 人脸框）+ 凝视放大/捏合抓卡翻读。
- **Day 2**：接 HoloVoice 实时 ASR 字幕流（无字幕源）+ 双语（本地翻译 tier 或预置双语样例）+ 切镜/换人飞行动画 + 四种字幕模式切换。
- **Day 3**：YAMNet 五类声音事件（敲门/爆炸/笑/电话/雨）方位图标 + 对白 3D 声像锚幕布 + a11y 审计 + 60 s 多人对话片演示（字幕随说话人走）+ soak。人脸嘴部-深度精确映射作为增强，精度不足时锚在银幕平面说话人侧。

**惊艳点**：字幕从底部黑条变成钉在角色嘴边的空间语言，切镜头时沿 3D 路径飞向下一个说话人；「敲门声」从门的位置浮起图标——听障用户第一次「看见声音的方位」，双语学习者获得沉浸式语境；这是 HoloVoice 旗舰的重大空间化升级，社会价值与评委好感度高，可迭代参评（value 8.6）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 人脸/嘴部检测-深度映射实时集成复杂 | MVP 用说话人区域先验 + 检测框中心深度采样；失败回退银幕平面左右侧锚定 |
| 原案是六产品套件（含手语 gloss/avatar、聋人直播台、全信号放映厅） | 聚焦 CaptionDepth + CineAnchor 两件；SignSpace 手语媒介、LiveDeck 聋人主播（与 m01 结合）列路线图 |
| AudioPlaybackCapture 对 DRM/部分 App 无效 | CC/外挂字幕优先；Mac 音频回环兜底；不抓 DRM 解密音频 |
| 3D 字幕飞行造成视觉负担/晕动 | 飞行 ≤400 ms、可一键回底部模式；可读性优先（高对比底卡） |
| ASR 延迟/错字 | 字幕可编辑、热词表、CC 优先；HoloVoice 已有 provider 分级（local/openai/doubao/deepgram） |
| 听障用户对图标/震动的依赖 | 同时提供文字标签 + 可选手柄/腰带震动；过 a11y 审计并找真实听障用户试用（赛期后） |

**挂靠项目 / 新仓库名建议**：语音字幕深度升级 **`Boulea7/holovoice-xr`** 与 `spacepro captions` 命令组；深度复用 **`examples/stereo-viewer`**；无障碍审计用 `spacepro xr a11y-audit`；与 `social-comm.md` Top 4 **巴别字幕场**（会议/同传场景）区分——本项目是影视/影音字幕；新仓 **`Boulea7/caption-depth-xr`**（包名 `dev.captiondepth.xr`）。

---

### Top 6 · 眼动中之人 EyeVMC：PICO 眼手头加旧手机的零成本 VTuber 动捕直播棚

**编号 m06（融合候选 c25）｜ 总分 24.0/30（wow 8.5 · feasible 8.0 · value 7.5）**

- **一句话卖点**：不用动捕服和基站——PICO 的眨眼、转头、指尖小动作经 VMC/OSC 局域网桥驱动 Mac 上的 VRM/Live2D 皮套，抽屉里的旧手机补全身关节；当一条 SC 飘过，皮套的眼睛真的转向那个 ID，弹幕区刷「她看到我了」，捏一下空中按钮就切了直播场景。
- **目标用户**：B 站 VTuber/虚拟主播与「中之人」、想用皮套开播的个人创作者、VTuber 技术圈与开源社区、主播/虚拟主播 persona；与 `cross-device.md` EyeAvatar 的眼动分身用户高度重叠但本方案是完整直播工作流。

**核心体验流程（眼手交互）**

1. **一键部署两端**：`spacepro`/ADB 一键部署头显端 `eye-vmc` APK（前台服务 + 保活，复用 spacepro-sshd/无线桥与 bootstrap 脚本经验）与旧 Android 手机 Tracker APK（CameraX + MediaPipe Pose Landmarker/MoveNet 端侧关节，或帧回 Mac 推理）；Mac 端运行 `eyevmc-bridge` 与 VTube Studio/Warudo/Unity；若有官方 PICO Motion Tracker，按 `docs/CONTROLLERS_AND_TRACKERS.md` 的五级输入降级直接接 24 关节 BodyTracker。
2. **校准**：头显内走 6 点凝视校准做眼动→VTS 眼球参数映射（`ParamEyeBallX/Y` 加偏移/增益）、眨眼阈值映射 `ParamEyeOpenLeft/Right`、头部 6DoF 映射头骨；手部 26 关节先只取捏合/手势事件与手腕位姿（手骨精细映射列调参）；旧手机用 ArUco/三点标定对准全身，输出肩肘髋膝；所有数据流 One-Euro 滤波与时间戳对齐。
3. **开播驱动**：头显 APK 以 **VMC 协议**（UDP，骨骼 transform，默认接收端口 39539 类约定）与 **OSC**（VTube Studio OSC API 默认 `127.0.0.1:27016`，消息如 `/VTS/...` 参数写入）经局域网发 Mac；`eyevmc-bridge` 合并头/眼/手/手机多路、做重定向与平滑后转发 VTube Studio（Live2D）或 Warudo/Unity（VRM）；皮套渲染进 OBS，与 m01 的 `cast` 4K 导播流可同场。
4. **空间导播侧窗**：同一 APK 用 Spatial Compose 侧窗做主播台——弹幕流、SC 提醒、提词器、场景按钮；**捏合空中按钮**经 OBS WebSocket 切场景/音源（安全请求）；凝视 SC 卡片读全文（复用 m02 卡片组件）。
5. **SC 视线互动**：danmaku-bridge 把 SC/点名/@ 事件映射为皮套视线目标：读 SC 时 avatar 眼球与镜头对视 1–2 s，有人 @ 时眼球转向对应方向/ID 方位，并触发 VTS 表情/热键动作；事件→参数映射表可在手机台编辑。
6. **编排与保活**：`spacepro mcp` 暴露 `vtuber.status/skin/scene` 工具，Persona/Buffin Agent 可帮忙换皮、换场景、接话；ADB 守护重启 + `soak-test` 保活；下播自动切片复用 m01 切片工厂。

**技术方案**

- **数据采集**：原生 OpenXR 眼动扩展（`XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking`，权限 `com.picovr.permission.EYE_TRACKING`）与手部追踪 26 关节；Spatial SDK 眼动 API 为备选；先用 `spacepro xr openxr-probe`/`input-probe` 核验扩展与频率。
- **协议桥**：`eyevmc-bridge`（Go/Python，建议 `:9630`）：收头显 WS/UDP JSON 姿态 → 标定/滤波/重定向 → 发 VMC 骨骼包与 OSC 到 VTube Studio；VTS OSC 公开参数（`ParamEyeBallX`、`ParamEyeBallY`、`ParamEyeOpenLeft/Right`、`ParamMouthOpen` 等）；VMC 可直连 Warudo/Unity VRM。
- **社区先例**：`George-Bai-VDS/pico-space-pro-vrcft`（2026-12-02，为 VRCFaceTracking 5.1.1 提供 Space Pro + PICO Connect TMP 兼容模块，需开 VRCFT Compatibility Mode `faceTrackingTransferProtocol=2`）证明眼/面数据通道在发售后两天已被社区跑通；蓝图 #14（`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`）记录 VRCFT/VMC 路线。本方案差异化：**不依赖 SteamVR/PICO Connect PCVR，直接局域网 VMC/OSC 驱动 Mac 皮套**。
- **旧手机追踪**：CameraX + MediaPipe Pose（33 点）或 MoveNet；轻量 APK 经 ADB 安装、mDNS 注册到桥；帧回 Mac 推理为降级。
- **部署保活**：复用 `internal/wireless` 的 ADB/SSH/tailcat 与 `bootstrap-wireless-kit.sh`；注意无线文档记录的前台服务闪退坑（电池优化、`HOME`/`XDG_CONFIG_HOME` 注入、保活白名单）。

**MVP 范围（1–3 天）**

- **Day 1**：头显 APK 读眼动 + 头位 → OSC 发 VTube Studio（眼球 X/Y、眨眼、头部），真机调通「眼睛动、皮套眼睛动」；Mac 桥 + 标定向导页（凝视校准 + 增益偏移）。
- **Day 2**：捏合事件 + Spatial 侧窗导播按钮 → OBS WS 切场景；测试 SC 注入 → 皮套眼球转向/对视 + 表情触发；OBS 推流链路打通。
- **Day 3**：旧手机 MediaPipe 上半身 8 关节 → VMC 骨骼并入；一键部署脚本 + 保活守护 + 60 s 演示（SC 飘过→皮套眼看 ID→捏合切场→推流）+ soak。手骨精细映射、面部 blendshape 全量、24 关节 Motion Tracker 列 v2。

**惊艳点**：零动捕服、用已有眼镜加抽屉旧手机搭出 VTuber 棚；SC 到来时皮套的眼睛真的转向那个 ID，弹幕区刷「她看到我了」——这是 VTuber 直播间最容易刷屏的名场面，在 VTuber 与技术开源圈极易传播；feasible 8.0 为 Top 10 最高（薄协议桥 + 成熟 Mac 生态 + 仓内部署/探针齐备）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 眼动-眼球标定与手骨映射需真机调参 | Day 1 优先眼动直映 + 校准偏移；手骨只取事件/手腕；提供标定页与 One-Euro |
| 目标人群窄 | 精准打 B 站 VTuber/中之人与技术圈；VMC/OSC 桥开源；作为 m01 导播台的「VTuber 模式」 |
| 多源时钟/延迟/保活 | 桥统一时钟与序号；局域网 UDP + 延迟读数（目标 <80 ms）；前台服务 + 电池白名单 + ADB 守护 |
| VTube Studio/Warudo 版本或 OSC 参数变动 | 只依赖公开稳定参数；适配器插件化；文档记录验证版本 |
| PICO 面捕质量受限（面捕摄像头与手追共用、角度刁钻，B 站普查有吐槽） | 不承诺全量面部 blendshape；眼+头+手+全身已构成差异化；嘴型可用音频驱动 |
| 与 cross-device EyeAvatar 重复 | 共享眼动映射模块；EyeAvatar 偏「Watch 心跳情绪的分身」，EyeVMC 偏「直播棚工作流 + 全身 + SC 视线 + 导播」 |

**挂靠项目 / 新仓库名建议**：与 **`cross-device.md` Top 3 EyeAvatar 瞳分身** 协同（建议抽共享 `eye-mapping` 库）；动捕路线对照蓝图 #14 与社区 **`George-Bai-VDS/pico-space-pro-vrcft`**；部署/无线复用 **`pico-space-pro-kit`** `wireless`/`xr input-probe`；弹幕/SC 复用 **`media-bridge`/`danmaku-bridge`**；新仓 **`Boulea7/eye-vmc-xr`**（头显 APK）+ **`Boulea7/eyevmc-bridge`**（Mac 桥，`:9630`）。

---

### Top 7 · 时光锚点 Memory Seats / TimeAnchor：把任意老照片里的人请回今天的房间

**编号 m07（融合候选 c10）｜ 总分 23.1/30（wow 9.7 · feasible 4.0 · value 9.4）**

- **一句话卖点**：二十年的照片视频经深度重建，变成坐在你真实沙发上的立体人物：走过去有真实视差和遮挡，凝视一张老照片，那段旧影像就在「他身上」重演；站回老房子拍摄地，今天的房间与当年自动对位，拨年份轴看同一面墙二十年变迁，录一段「和爷爷同框」的空间短片发给全家。
- **目标用户**：给父母买设备的子女（最强情感付费人群）、家庭用户与家族群传播、大学生、老师（班级历年合影聚类成长走廊）、独立开发者/visionOS 设计师、影视发烧友、听障家庭（老视频字幕）、PICO 评委、开源维护者、安全研究员（人脸聚类隐私）。

**核心体验流程（眼手交互）**

1. **全开放入库**：GazeDrop 凝视投递、`spacepro` 无线 ADB/SSH 拉 Android 相册与 `/sdcard`、SMB/NAS、USB-C exFAT NVMe（`spacepro offline` 含 exFAT/硬件探针）、Mac 照片库（经 `spacepro mac`/桥只读导出，用户授权）、iPhone MV-HEVC/SpatialMP4 解析、纸质照片经 `cast camera` 翻拍。
2. **对位与聚类（Mac 舰队）**：EXIF GPS 粗定位 + CLIP 检索 + SuperPoint/LoFTR 特征匹配找同地点旧照；三点非共线标定（OS6 已真机验证）把旧照位姿对齐当前 dToF Mesh 与持久 Spatial Anchor；班级场景用 MobileFaceNet/ArcFace embedding 跨年份聚类同一学生。
3. **深度请人**：端侧 MiDaS/Depth-Anything + 人像分割做 DIBR 分层与遮挡补边（复用 stereo-viewer）；Mac 跑 LivePortrait 眨眼呼吸微动或高质量深度/补全；人物按等身或桌摆比例锚到沙发/地面，投接触阴影并与真实家具深度互遮挡。
4. **凝视重演**：**凝视人物/照片**触发关联视频/语音/故事卡（HoloVoice 给老视频加字幕与朗读）；同一地点多年照片排成年份时间轴，或沿真实墙面展开「时光走廊」；合影按深度重建多人相对站位。
5. **同框短片**：用户本人彩色透视与「老照片里的人」在 MR 中同框，`cast`/`capture-video` 录制「和爷爷同框」空间短片，烘焙运镜与字幕，经 GazeDrop/家族群分享；导出开放 `.spatialalbum`（ZIP：照片 + 深度层 + 锚点 + 元数据）或自包含 WebXR 视差链接。
6. **多端共享（后置）**：`.spatialalbum` 经 GazeDrop/局域网共享；多 PICO 同 LAN 同步共享锚点；老师把班级历年照片聚成成长走廊，凝视学生弹出历年视频与老师语音档案。

**技术方案**

- **传输/入库**：`gazedrop-xr :9499`（X25519 配对、beam 深链）、kit `wireless`（ADB/SSH/tailcat）、`offline` exFAT 探针；Mac 照片库经本地桥只读。
- **对位管线（Mac Python，v2 主体）**：OpenCV SuperPoint/LoFTR 特征匹配、可选 COLMAP、CLIP 图文检索、EXIF；三点标定契约复用 `docs/OS6_APP_EXPLORATIONS.md`；锚点 `WorldTrackingManager`（根锚 + 本地坐标规避 1024 上限）。
- **深度/微动**：端侧 stereo-viewer MiDaS+DIBR；Mac Depth-Anything V2 + MODNet matting + LivePortrait（注意模型许可与商用边界，MVP 不打包）；MV-HEVC 用 ffmpeg/VideoToolbox 抽双目。
- **人脸聚类**：ArcFace/MobileFaceNet 本地 embedding + 聚类，默认全本地、可关闭。
- **开放格式**：`spatialalbum` 为 ZIP + JSON 清单（媒体、深度图/分层、锚点变换、时间、人物标签、许可），配套 WebXR 只读查看器（`examples/webxr-webspatial`）。

**MVP 范围（1–3 天，严格收敛）**

- **Day 1**：单组 5–10 张同一人物/家庭照片 → 端侧深度分层视差画廊，锚在真实墙面/沙发（桌摆比例），捏合绕行 + 凝视出故事卡（手动关联 1 段视频/语音）。
- **Day 2**：3–5 个年份手动排序的年份轴 + 一张「人物坐沙发」合成（人像分层 + 接触阴影 + Mesh 遮挡）+ 录制 30 s「同框」短片 + GazeDrop 回传。
- **Day 3**：`.spatialalbum` 导出/导入（含深度层）+ WebXR 只读链接 + 60 s 情感演示 + soak。
- **明确不承诺**：CLIP/LoFTR 自动同地点对位、LivePortrait 自然微动、ArcFace 跨年聚类、多 PICO 共享锚点——这些是 Mac 舰队 v2 管线；MVP 用手动三点/手动年份/静态分层保证核心情感闭环可交付，演示素材用预置的同地点多年照片。

**惊艳点**：老照片里的亲人坐在真实沙发上、有真实视差和家具遮挡，凝视一张老照片那段旧影像就在「他身上」重演，录一段「和爷爷同框」发给全家——跨年龄普世的情感核弹，叠加空间技术奇观，跨 B 站与家族群的传播力全表最强（wow 9.7、value 9.4）；`.spatialalbum` 开放格式与 WebXR 链接自带家庭裂变与开源生态。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 原案 16 个子系统，核心承诺「自动对位二十年同墙」3 天无法高质量达成（feasible 4） | 赛期只交付单组照片锚定视差画廊 + 手动年份轴；自动对位作为 Mac 实验分支与路线图；演示用预置素材 |
| 情感题材对深度/微动质量敏感，假深度或恐怖谷反噬 | 保守分层、不做夸张 AI 微动；采用「照片立牌 + 视差」的纪念相册美学；明确产品定位 |
| 家庭照片/人脸隐私 | 全本地处理、无云账号、分享前预览、人脸聚类默认关；仓库与文档零个人数据 |
| LivePortrait/ArcFace 模型许可与体积 | MVP 不打包；Mac 端可选组件并附许可；端侧只用 MIT/Apache 的 MiDaS |
| 多 PICO 锚点共享复杂 | MVP 单头显 + 文件式 `.spatialalbum` 分享；共享锚点列 v2 |
| 赛期时间被情感打磨吞噬 | 先用内置 CC0/授权示例照片做演示，真实家庭照片走用户自测；交付可运行切片而非完整产品 |

**挂靠项目 / 新仓库名建议**：投递/传输复用 **`gazedrop-xr`** 与 kit `wireless`/`offline`；深度复用 **`examples/stereo-viewer`**；平面锚定复用 `examples/spatial-measure`/OS6 三点标定；与 m03 Diorama 共享分层网格内核（m03 是任意图创作玩具，m07 是家庭记忆与时间对位）；新仓 **`Boulea7/time-anchor-xr`** + 格式规范仓 **`Boulea7/spatialalbum-spec`**（含 WebXR 查看器）。

---

### Top 8 · 扫码入厅 Spatial Lounge / 同厅：手机浏览器零安装的异地同步放映派对

**编号 m08（融合候选 c7）｜ 总分 23.0/30（wow 7.6 · feasible 7.0 · value 8.4）**

- **一句话卖点**：你的 PICO 就是一台局域网影院服务器：异地朋友不用买头显、不用装 App，手机扫码就坐进你家客厅的虚拟影院，同帧同步看片、发从座位飘向银幕的空间弹幕；本地 AI Agent 坐第三把椅子当影评搭子，散场生成彩蛋时间轴与反应海报。
- **目标用户**：异地好友/情侣（同步观影）、大学生宿舍、异地家庭（子女陪父母看戏曲老剧）、老师（课堂放映与主持）、注重隐私的程序员/局域网用户、小众影迷社群；聚会与线上观影活动组织者。

**核心体验流程（眼手交互）**

1. **建厅**：头显端 Spatial Compose 启动 `spatial-lounged`（Go 服务，复用 spacepro-sshd/无线桥骨架与 mDNS 模式），选片（本地/SMB/NAS/GazeDrop 收到的片/yt-dlp 公开流），生成 6 位厅号与二维码；朋友手机扫码打开 React PWA（零安装），Mac/PC 浏览器可开 WebXR 6DoF 厅。
2. **入座**：手机端为 3DoF 厅内视角（陀螺仪/拖动转头）+ 座位选择；头显内呈现锚定真实墙面的 MR 巨幕（或纯虚拟 IMAX 厅），每个手机用户是座位上的光点化身；emoji/弹幕/举手经 WS 变成对应座位发出的空间气泡，沿 3D 路径飘向银幕。
3. **同步播放**：服务端权威 PTS 时钟，广播播放/暂停/seek；头显播放器与各手机 Web 播放器按 PTS 对齐（漂移 >200 ms 触发重缓冲对齐）；默认纯局域网零云账号，远程朋友走 Tailscale/自有中继（仓库 `docs/WIRELESS_AND_NETWORKING.md` 有 tailcat/Tailscale 拓扑）。
4. **主持与无障碍**：主持（头显或手机）**凝视座位小人 dwell 点名放大**、一键全员暂停静音；语音与跨语言字幕挂 HoloVoice（`:9488`）；老师模式聚合「全班没懂」弹幕成复习点。
5. **Agent 影评搭子**：Persona/Buffin 本机 Agent 经 MCP 持有同步播放上下文（当前片/PTS/弹幕流），可被**凝视提问**彩蛋/台词出处，生成带时间戳影评卡；Agent 以「第三把椅子」空间角色出现（可关）。
6. **散场**：生成彩蛋时间轴（弹幕密度 + Agent 标注名场面）与反应海报（emoji 云/弹幕墙/座位图），经 GazeDrop/手机下载分享；厅记录存为 `.lounge` 可回放。

**技术方案**

- **服务端**：`spatial-lounged`（Go，建议新仓 `Boulea7/spatial-lounge` 或 `media-bridge` 子模块，`:9640`）：托管 React+Vite PWA 静态资源、WS 房间信令（`room.join/seat`、`play.sync{pts,state}`、`chat.bubble`、`reaction`、`host.control`）、可选 Range 媒体代理（本地/SMB 文件，不转码）、二维码/厅号。
- **空间端**：Spatial Compose 巨幕（MediaCodec/VideoMaterial，遵守 1×4K+3×1080p 并发与内存红线）+ 座位化身/气泡（基础网格 + AGSL）；Web 端 React + Three.js 3DoF（不依赖 WebXR immersive 以兼容手机），桌面可选 `examples/webxr-webspatial` 的 WebXR 6DoF。
- **同步**：服务端/头显主时钟；Web `HTMLVideoElement.currentTime` 对齐；头显用播放器 PTS 回调；seek 广播 + 关键帧对齐。
- **DRM 流媒体**：侧载 B 站/正版 App 用 ADB `media-session` + input 做进度同步（只同步状态，不代理解密流）；派对层三点标定叠加；明确同厅针对自有/本地/公开流。
- **Agent/字幕**：MCP `lounge.context`/`lounge.ask` 接 Persona/Buffin（默认本地 Ollama/llama.cpp，可配云端）；HoloVoice WS 字幕。
- **网络**：LAN 直连为主；远程指引 Tailscale；不运营公网中继。

**MVP 范围（1–3 天）**

- **Day 1**：`spatial-lounged` + 头显巨幕播放本地片 + 手机 PWA 扫码入座（2D 同步播放 + 弹幕气泡）+ PTS 同步（播放/暂停/seek）。
- **Day 2**：手机 Three.js 3DoF 座位视角 + 头显空间座位气泡 + emoji 反应 + 主持控制（全员暂停/静音）+ HoloVoice 字幕接入。
- **Day 3**：Agent 影评卡（MCP 上下文 + 本地模型问答）+ 散场海报/时间轴 + GazeDrop + 用 Mac 浏览器模拟第二人的 60 s 双人演示 + soak。教师点名、DRM 状态同步、远程中继列 v2。

**惊艳点**：手机扫码零安装就坐进你家客厅的同一放映厅，弹幕从自己的座位飘向银幕——把异地共看门槛降到最低；纯局域网零云 + 教师主持 + Agent 第三把椅子同时覆盖家庭与教育，且大量复用已验证的 SSH/桥接/WebXR 样板，赛期交付完整闭环把握高（feasible 7.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 多端同步漂移/移动端解码弱 | 服务端不转码、原文件直连；PTS 对齐 + 重缓冲；手机提供 2D 兜底视图 |
| 异地网络不可达 | 默认 LAN；文档给 Tailscale/tailcat 指引；不承诺公网 |
| 版权片源 | 只放自有/本地/公开流；DRM App 仅状态同步；房间不公开、不提供录制他人内容 |
| 范围叠加（教师/Agent/DRM） | MVP 保「扫码同厅看片 + 座位气泡」核心闭环；其余叠加层 |
| 手机浏览器 WebXR 兼容碎片 | 用 Three.js 3DoF 而非强制 WebXR；PWA 降级 |
| 展会 Wi-Fi 并发 | 房间人数上限（MVP 8 手机）；WS 轻量 JSON；展会用独立热点 |

**挂靠项目 / 新仓库名建议**：服务骨架复用 **`pico-space-pro-kit`** 的 spacepro-sshd/无线桥与 netdeck/gazedrop 已验证的 WS 房间模式；Web 样板复用 **`examples/webspatial-react`**、**`examples/webxr-webspatial`**；字幕挂 **`holovoice-xr`**；Agent 接 **Persona/Buffin** + kit MCP；分享用 **`gazedrop-xr`**；新仓 **`Boulea7/spatial-lounge`**（头显端 + `spatial-lounged :9640`）。

---

### Top 9 · 破屏请人 ScreenWalker / Frame Fisher：把画面里的人或物体一把摘进真实房间

**编号 m09（融合候选 c16）｜ 总分 22.6/30（wow 9.1 · feasible 5.0 · value 8.5）**

- **一句话卖点**：看美食视频一碗面被捞到茶几上还飘着热气，看 VTuber 她站在书架旁挥手、绕到侧面有真实轮廓厚度，看番时伸手把主角摘到沙发边同框录 MR 梗片；凝视任意物体捏一下，它就带着立体深度从银幕出来，可收藏、缩放、编排成只属于你的空间动物园。
- **目标用户**：玩梗 Z 世代与大学生（短平快病毒视频）、内容创作者（MR 同框）、PICO 评委、大厂产品经理、老师（把话剧/电影人物请进房间绕看舞台调度）、主播/虚拟主播（把自己或嘉宾摘出画面）。

**核心体验流程（眼手交互）**

1. **选帧**：在自有播放器解码帧上操作，或经 `:3342` FLV/scrcpy/MediaProjection 抓任意侧载 App（B 站/抖音/影视）与 HDMI/UVC 信号；暂停在名场面。
2. **凝视选物**：**视线 dwell 0.5 s** 或手柄射线在画面上落点；NPU 跑 Depth-Anything-V2-Small/ZipDepth（256–384p + 时序平滑）+ MODNet/SAM-tiny/PP-HumanSeg 语义分割，以凝视点为 prompt 取目标 mask；目标轮廓高亮 + 深度预览。
3. **捏合摘出**：**捏合**把主体做成带 alpha 边缘与体积的分层网格，从银幕「摘」出拖入真实房间；按类别先验（人约 1.7 m、杯子约 10 cm）或画面参照物做米制尺度估计，用 Plane/Mesh 锚到地板/桌面，投柔和接地阴影并与真实家具深度互遮挡。
4. **操纵与生命感**：裸手 26 关节捏合抓取/移动/旋转/缩放（One-Euro 防抖）；手柄滑块调「出屏距离」；音频振幅驱动主体口型/呼吸微动作；叠加热气/光尘粒子。
5. **收藏编排**：捞取物写入 WorldAnchor 进持久「空间收藏架」；多个物件可拖拽摆位、编排小剧场与简单触发动画。
6. **同框导出**：合成 MR 画面走 `cast`/`capture-video` 录制 9:16 同框短片（「我把 Switch 玩进我家」「和主角同框」），自动套模板/字幕，经 GazeDrop/ADB Intent 分发；教学场景把《茶馆》等话剧人物请进房间绕看舞台调度。

**技术方案**

- **分割/深度**：LiteRT/QNN 量化 Depth-Anything-V2 + SAM-tiny/MobileSAM（点 prompt）或 MODNet/PP-HumanSeg；实时全组合在 SM8850P 上压力大，MVP 采用「暂停帧预计算」——用户暂停后端侧或 Mac 管线 1–5 s 生成「带 alpha 分层主体包」（网格 + mask 纹理 + 深度 + 尺度建议）回传头显。
- **合成与交互**：Spatial Compose 带 alpha 分层网格 + 边缘羽化 shader + 接地阴影（blob/投影）+ Mesh 深度遮挡；InteractionKit 26 关节 pinch + One-Euro；抓取用关节点-物体距离判定。
- **录制/分发**：kit `cast`/`xr capture-video` + ffmpeg 9:16；GazeDrop。
- **尺度**：单目无米制真值，用类别先验 + 平面接触约束 + 用户捏合缩放校准；默认桌摆微缩比例避免穿帮。

**MVP 范围（1–3 天）**

- **Day 1**：预置 3 个名场面主体包（一碗面/一个动漫角色/一台 Switch），由 Mac 或端侧预跑深度+分割生成；头显内凝视高亮 → 捏合摘出 → 锚到茶几（接地阴影 + Mesh 遮挡）+ 捏合缩放旋转。
- **Day 2**：任意暂停帧 → 分割管线（端侧轻量或 Mac）2–5 s 出包 → 摘出跑通 1 个新目标；音频振幅呼吸/口型微动；收藏架 3 个锚点持久。
- **Day 3**：录制 15 s「摘一碗面到茶几」9:16 梗片 + 模板字幕 + GazeDrop；60 s 演示 + soak。实时任意物体高质量交互、多物件小剧场列 v2。

**惊艳点**：凝视后捏一下就把面、角色或林克从画面摘进真实房间，是空间计算最直觉的「魔法时刻」；它直接产出 MR 同框梗片，短平快、极易做成病毒视频（wow 9.1）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 实时分割+深度+matting+尺度+自定义合成+手势全套仓内无范例（feasible 5） | MVP 用单帧预计算分层做「摘一张面」高质量原型；实时 Frame Fisher 明确列 v2 |
| 分割边缘/深度质量差 | 保守 mask + 羽化 + 预置内容保证演示；v2 提供手动修边 |
| 米制尺度错误导致穿帮 | 类别先验 + 平面接地 + 手动缩放；默认微缩桌摆 |
| 端侧算力/内存 | 预计算、单主体、纹理上限、Shared Space 红线；重推理放 Mac |
| 版权/肖像/二创 | 个人创作与二创合规提示；不做公开素材库；录制内容用户自负 |

**挂靠项目 / 新仓库名建议**：深度/分割复用 **`examples/stereo-viewer`** 与 **`examples/spatialml-litert`**；录制分发复用 kit cast + **`gazedrop-xr`**；平面锚定复用 `examples/spatial-measure`；与 m03 Diorama 共享分层内核但 m09 主打「语义主体摘出 + 抓取编排」；与 `vr-games-memes.md` 的梗同框/黄团等互补；新仓 **`Boulea7/screen-walker-xr`** + Mac 管线 **`Boulea7/frame-fisher-pipeline`**。

---

### Top 10 · 分轨乐队 StemRoom：一首歌拆成四个能抓在手里、能走位混音的空间乐手

**编号 m10（融合候选 c18）｜ 总分 22.3/30（wow 8.1 · feasible 6.0 · value 8.2）**

- **一句话卖点**：任意歌曲被 AI 拆成人声、鼓、贝斯、和声（或吉他/钢琴），每一轨长成房间里的光雕塑并锚在真实家具位置：你把主唱举到面前只剩人声，把鼓拖进墙角，走向哪轨哪轨变响；盯一眼独奏、捏合静音，手柄随鼓点 HyperSense 震动，还能导出空间混音 MV。
- **目标用户**：音乐爱好者、大学生、玩梗 Z 世代、音乐制作新手与独立游戏开发者、B 站音乐区 UP 主、PICO 评委、应用商店编辑、开源维护者；与蓝图 #10 创作型合成器用户错开（本项目是消费侧聆听与即兴 remix）。

**核心体验流程（眼手交互）**

1. **音源入库**：自有 Spatial Compose 播放器吃本地/SMB/Navidrome/Jellyfin/GazeDrop 投递；Android `AudioPlaybackCapture` + `Visualizer` 抓侧载网易云/QQ/B 站（禁捕获 App 走 Mac CoreAudio/BlackHole/ScreenCaptureKit 采 PCM 经 tailcat 回环）；USB-C DAC/MIDI/麦克风输入（蓝图 #10 已述免税 USB-C 音频路线）。
2. **AI 分轨**：Mac 舰队跑 htdemucs/UVR（MDX-Net）4–6 轨高质量分轨并缓存 exFAT/NAS；头显端 LiteRT/QNN 跑量化 Demucs-lite/MDX 轻量分离做低延迟预览（Shared Space RSS ≤2.5–3 GB；MVP 可只走 Mac 分轨后推流）。
3. **乐手成形**：每轨一个 `WorldAnchor` 空间声源 + AGSL 粒子光雕塑——人声=对齐 LRC 的漂浮歌词光带/光人，鼓=沿地板网格扩散的冲击波，贝斯=地面光浪，和声=绕锚点旋转的粒子环；FFT/beat 驱动，粒子与 SpatialMesh 碰撞。
4. **走位混音**：裸手 26 关节**捏拖拽声源**改 6DoF 位置、双手张合调电平、**凝视 + 捏合 solo/mute**；悬浮精确推子 Subwindow；用户与声源的距离/朝向实时映射音量、滤波与按房间网格计算的混响（PICO Spatial Audio HRTF Panner + 房间 IR）。
5. **触觉/歌词/副屏**：手柄 HyperSense 按鼓点/低频包络震动；歌词与网易云热评变成可抓取 3D 光字（LRC 时间对齐）；手机 PWA 当点歌/分轨/音量副屏（经 `media-bridge :9620`）。
6. **导出与分布式声场（后置）**：调好的混音导出 Spatial Mix 包/空间 MV（cast 录制 + 分轨 ffmpeg 混音）经 GazeDrop 分享；抽屉旧安卓手机经 ADB 极小代理 + mDNS 注册、ArUco/dToF 标定锚位，一台负责一个声道组成零成本分布式 7.1.4 声场。

**技术方案**

- **分轨**：Mac 端 Python + Demucs（`htdemucs`，MIT）/ UVR（MDX-Net）脚本化，输出 stem WAV；`stem-splitter` 小服务经 HTTP 把每轨 PCM/AAC 流推给 `media-bridge`；端侧 Demucs-lite tflite 为实验。
- **空间音频**：每轨独立 `Oboe`/`AudioTrack` 流 → PICO Spatial Audio 多源 HRTF（仓内目前只有一次性 SpatialAudioCue 示例，需新建多 cue 管理与距离/朝向衰减），或 Oboe + 自做 HRTF Panner；AAudio 低延迟；FFT 用 Android Visualizer 或 Mac ffmpeg 分析。
- **视觉/触觉**：AGSL 粒子 + Mesh 碰撞（复用 netsight shader 经验，碰撞用高度场/网格查询近似）；LRC 解析与时间轴；`rememberSpatialHapticFeedback()` 与手柄 `hapticActuators` 按 beat 包络。
- **手机副屏**：React PWA + WS（点歌、轨电平、solo/mute、播放）。
- **合规**：第三方音乐捕获仅限个人聆听/学习/即兴 remix；不提供未授权分轨库或公开分发；导出含版权音乐的混音标注个人使用；Navidrome/Jellyfin 接用户自有服务器。

**MVP 范围（1–3 天）**

- **Day 1**：Mac htdemucs 分 4 轨（人声/鼓/贝斯/其他）→ 桥推流 → 头显 4 个锚定空间声源（先做 HRTF 声像 + 光柱标识）+ 捏合拖拽位置 + 距离音量。
- **Day 2**：FFT/beat 驱动四类粒子（歌词光带/鼓冲击波/贝斯光浪/和声环）+ Mesh 碰撞 + 凝视 solo/捏合 mute + 推子窗 + 手柄低频震动。
- **Day 3**：手机 PWA 点歌/电平 + LRC 歌词光字 + 录制 30 s 空间 MV（cast + 双耳混音）+ GazeDrop + 60 s 演示 + soak。端侧分轨、旧手机分布式声道、7.1.4 列 v2。

**惊艳点**：任意歌曲被 AI 拆成四个能抓在手里、能走位混音的空间乐手——把最大众的音乐消费变成可交互乐器；把主唱举到面前只剩人声、把鼓拖进墙角、走向哪轨哪轨变响；导出空间 MV 激发 remix 分享欲（wow 8.1；空间音频的魅力难以在平面视频中完全传达是主要折扣）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 每轨独立 HRTF 锚点声源仓内只有一次性示例 | MVP 用 PICO Spatial Audio 多 cue + 简化距离声像；先保证四轨 solo/电平/位置闭环 |
| 分轨质量与 Mac 算力 | 以 Mac htdemucs/UVR 成熟脚本为主；3 天不做端侧分离；分轨结果缓存 |
| 第三方音乐捕获合规/工程量 | MVP 只接本地文件与自有 Navidrome/Jellyfin；捕获路径与 BlackHole 回环文档化 v2 |
| 粒子与 Mesh 碰撞性能 | 粒子实例化 + 上限；碰撞用高度场近似；soak/Perfetto |
| 空间音频在录屏中丢失 | 导出同时渲染双耳/立体声混音文件；现场演示用头显耳机 |
| 与蓝图 #10 合成器重叠 | 明确消费侧「任意曲目分轨聆听/remix」定位；创作侧 MIDI/合成留给 #10 路线 |

**挂靠项目 / 新仓库名建议**：音频守护/捕获经验复用 **`holovoice-xr`** 与 kit `mac` CoreAudio 守卫；可视化 shader 复用 **`netsight-mr`**；桥/手机/GazeDrop 复用 **`media-bridge`** 与 **`gazedrop-xr`**；与蓝图 **#10 空间模块化合成器** 错开互补；新仓 **`Boulea7/stem-room-xr`**（头显）+ **`Boulea7/stem-splitter`**（Mac 分轨服务）。

---

## 3. 其余候选一览表（15 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| 胶片重映社 Reel Repertory | 22.2 | 一箱十几年前的港片 DVD、VHS 婚礼带灌进 NAS，Mac 舰队连夜超分、上色、补帧、去隔行，头显再用端侧深度把人物变成立体；凝视对比键在满屏颗粒原版与 4K 修复版之间像推拉门一样切换，一键产出 B 站千万播放品类的「修复对比」短片。 |
| 空间放映员 + 拉片星座 | 22.1 | 说一句「今晚想看点不用动脑子的爽片」，AI 放映员就经 spacepro MCP 与 ADB 系统函数，自己在侧载 B 站、Jellyfin/Emby、Kodi 和三块虚拟屏之间搜片、选源、续播、调字幕、排好巨幕；看完一部电影，房间里长出环绕银幕的镜头星座，凝视任一镜头跳回那一镜并听到从卡片方位传来的导演解说；老师还能把全班「没懂」的弹幕聚成复习星图。 |
| 双生教练 | 21.8 | 一个人练最痛的是看不见自己：复盘室里上周的你站在客厅做深蹲，你站到旁边同步下蹲，两条膝角曲线在半空交叠，今天膝盖内扣的 14° 被红色光带钉在骨架上；外接广角相机加 NPU 姿态提取让偏差片段自动循环，还能把带骨架 HUD 的 MR 训练直播给 B 站。 |
| 全屋声波 RoomWave | 21.6 | 任何来源的音乐一响，频谱就从你真实的书架、桌面和地板网格里生长成会呼吸、会碰撞的全息声波雕塑：低频让地板波纹扩散到墙根，高频粒子撞上沙发溅开；你伸手捏住一段频段就能实时改变 EQ 和混音，真实灯带随节拍变色，录下的 15 秒就是传播切片。 |
| 歌词长河 SingRiver | 21.6 | 把爸妈 U 盘和手机里的红歌、民歌、戏曲变成一条可走进去的金色歌词河：「一条大河波浪宽」的大字从真实墙面流到茶几上方，妈妈开口跟唱时她的声音化成暖金光带绕着真实吊灯；外地女儿用手机「一人一句接力」加入同一声场，结束导出全家合唱 MV 发到家族群。 |
| 弹幕地层 Danmaku Strata | 21.3 | 同一个名场面里 2015 年的「前方高能」和 2025 年的抽象弹幕沉积在客厅不同高度的地层；弯腰走进某一年层，凝视一条就能读出它的发送日期与原文，中国互联网语言的十年地质第一次能用身体走进去、可考古、可收藏。 |
| 画外漫溢 FrameOverflow | 21.2 | 看任何电影或番剧时，AI 估深加画外补全把影像从矩形银幕漫到你真实的墙面和地板：海洋纪录片的海水漫过茶几并被正确遮挡，演唱会光束扫过真墙；还能一键把任意片源 AI 外扩成包裹你的 270° 环幕，或把整个客厅实时重拍成雨夜赛博电影。 |
| 锚点 CINITY / CloudCinema | 21.2 | 264 g 眼镜加一面白墙拼出 CINITY 三联曲幕：中屏正片、左屏弹幕、右屏双语字幕与片单；dToF 把幕布校准到你家最大的墙并钉成空间锚点，明天戴上还在原地；朋友用浏览器或另一台 PICO 扫码进同一包厢，进度弹幕同步，主播可直接开「一起看」直播。 |
| 跨代点片厅 ReelHome | 21.2 | 子女在手机上把爸妈爱听的戏曲、老剧、B 站和直播排成六张大卡片；爸妈用凝视半秒播放、盯住「下一集」换集，孩子录的语音反应按剧情时间从银幕侧边亮起，声音像她坐在沙发空位，异地也像陪坐。 |
| 掌心 4D 影院 HapticReel | 20.9 | 爆炸低频从手柄震到手腕，雨声是指尖细密颗粒，引擎声随声像左右交替；线下 4D 影院几十万元的座椅特效被压缩进两只 HyperSense 手柄，任何人都能给喜欢的片子编一条触觉谱并社区分享。 |
| 视线导演 GazeDirector | 20.7 | 摘下头显时成片已经剪好：镜头一次次平滑推向你眼睛盯着的物体，观众能看到你的视线光圈在真实房间移动；边看边打标记、语音解说，看完自动产出带字幕和 gaze 运镜的影评/教学片，整套导播能力还注册成 MCP 工具让 Agent 当导演。 |
| 可走进的直播空间 SpatialMaster / OpenStage | 20.4 | B 站百万人看 4K 导播流，铁粉扫直播间二维码用手机浏览器 WebXR 走进同一个客厅：自由转头、绕到你身边看你正凝视的道具，看见你的视线射线和双手动作，自己的光点化身回传头显；直播从「看一块屏幕」变成「进场」，观众不需要头显、不需要装 App。 |
| 空间录像带 SpatialTape | 19.9 | 每次录制存下的不是一条扁平 MP4，而是同步的双目画面、dToF 深度、头/手/眼位姿与锚点的「空间录像带」；事后戴上头显换自由机位绕到当时的自己侧面，AI 按凝视峰值、手部速度和音频能量自动剪出带字幕的 B 站高光，还能生成手机浏览器里可转头环顾的空间回放链接。 |
| 空间 EP / HoloBand / Stage Walk | 19.8 | 把你最爱的演唱会或自己的 EP 变成可以走进去的空间舞台：AI 把乐队从平面分层拉出、分轨锚到各自 3D 位置，你走到主唱身边、绕到舞台侧面、站到混音台捏推子静音鼓组；异地队友以全息乐手身份坐进你家客厅同步排练，AI 乐手听着你们即兴补位；成品做成扫码即进的 WebXR 空间专辑，粉丝用手机就能走进那场 livehouse。 |
| 客厅同台 StageMate | 18.8 | 视频里的广场舞老师按 1.65 米真人大小站在妈妈身旁转身，虚拟人被真实沙发和茶几正确遮挡；脚下节拍环随她的真实脚步亮起，眼神选段、腰带追踪脚步偏差，跳完一键得到「我和 B 站老师同台」的空间短片，女儿回的语音变成舞台边一束发光的花。 |

> 备注：
> - **第一替补 `胶片重映社 Reel Repertory`（22.2）** 与 m04/m07 共享深度与 Mac 舰队管线，「修复对比」是 B 站成熟爆款品类（AI 修复/4K 重制视频播放量稳定），建议作为 m04 StereoLens 的「修复模式」或独立 Mac 管线仓，赛期后迭代。
> - **`空间放映员 + 拉片星座`（22.1）** 是 Agentic 叙事最强的候选，直接吃 Global「Build with AI」赛道（2027-02-01 截止、模拟器可评），其 ADB/MCP 自主选源能力与 `devtools-cli.md` Top 1 SwarmOrchestra、Top 4 GhostHand 同源，建议赛后作为 `media-bridge` 的 Agent 模式落地。
> - **`可走进的直播空间 SpatialMaster/OpenStage`（20.4）** 与 m01 是「主播生产侧 / 观众进场侧」的一体两面，且与 `social-comm.md` Top 10 GazeStage 高度重叠，建议作为 m01 的 v3 观众层（手机 WebXR 进场）而非独立仓。
> - **`空间录像带 SpatialTape`（19.9）** 与 `devtools-cli.md` Top 2「Space Tape / Space Playwright」（眼手轨迹录放的 QA 回归剧本）同名近义但用途不同：前者是消费者空间影像记忆，后者是开发者回归工具；落地时共享录制格式但分仓。
> - **`弹幕地层 Danmaku Strata`（21.3）** 是 m02 弹幕银河的「年份地质」主题包，建议作为 Danmaku Galaxy 的模式之一，不独立成仓。
> - **`锚点 CINITY / CloudCinema`（21.2）** 与 m08 Spatial Lounge 共用同步/包厢层，区别是前者强调永久三联幕锚点与主播「一起看」，建议并入 m08 的「永久影院 + 直播同看」模式。
> - **`画外漫溢 FrameOverflow`（21.2）** 是 m04 深度内核的画外补全扩展（outpaint + 环幕），技术风险与 m09 同级，建议在 `dibr-core` 中作为后处理插件。
> - **`跨代点片厅 ReelHome`（21.2）** 与 m07 TimeAnchor 同属家庭/长辈场景，可共用手机卡片 + 凝视点播 + 语音反应组件，建议作为 m07 的家庭分发子产品。
> - **`全屋声波 RoomWave`（21.6）** 与 m10 StemRoom 共用 FFT 粒子/网格碰撞/灯带联动，是「无分轨」的轻量可视化版，可作为 StemRoom 的「纯频谱模式」。
> - **`歌词长河 SingRiver`（21.6）** 与 m05 字幕、m10 歌词光字共享 LRC/ASR 时间轴组件，家庭合唱 MV 闭环适合节后/春节档传播。
> - **`掌心 4D 影院 HapticReel`（20.9）** 的触觉谱格式可成为 m05/m01 的增强轨道（与 `docs/CONTROLLERS_AND_TRACKERS.md` 手柄震动映射结合）。
> - **`视线导演 GazeDirector`（20.7）** 是 m01 切片工厂的 gaze 运镜版，建议并入切片工厂的「gaze 运镜模板」。
> - **`空间 EP / HoloBand / Stage Walk`（19.8）** 是 m10 + m09 + m08 的演唱会组合形态，依赖分轨与分层成熟后再做。
> - **`双生教练`（21.8）** 与 `mr-games.md`/健身类、腰带追踪器文档（`docs/CONTROLLERS_AND_TRACKERS.md` 五级输入）衔接，归健身领域更合适，本文仅登记。
> - **`客厅同台 StageMate`（18.8）** 是 m09 主体摘出 + 姿态追踪的长辈舞蹈场景，情感好但依赖姿态精度与版权视频，列长期候选。
> - 所有候选共同遵循红线：公开流/自有内容优先、推流与发布需授权确认、房间与照片默认本地、素材许可清单随仓、参赛包过 30 分钟 soak 与零泄露审计。

---

## 4. 组合与落地路线建议（赛期视角）

1. **Day 0（半天到一天）打公共地基**：建 **`Boulea7/media-bridge`**（`media-bridged :9620`，Go 单二进制）——源注册表、OBS WS 客户端（只用安全场景请求、内置 OBS 33.0.3 崩溃 guard 提示）、PTS 时钟、WS 房间/事件信封、切片任务队列、手机导播/控制台 PWA 静态托管；同时建 **`spatial-media-kit`**（Spatial Compose 库 + AGSL 组件）：深度车道 3D 文字/评论卡、实例化粒子与 Mesh 遮挡、gaze dwell 卡片、捏合锚定、深度字幕卡、节拍粒子。在 `pico-space-pro-kit` 增加 `spacepro media` 命令组与 MCP 工具（`media.source.list`、`live.start/stop`、`director.cut`、`danmaku.fetch/pin`、`clip.export`），写操作走 `--allow-write`/`--confirm`。先用公开弹幕接口与一个 FLV 源做冒烟脚本，确认 2026-12-04 时点协议可用。
2. **12-19 前赛期主力（两条并行）**：
   - **m01 一人 MR 直播导播台**：3 天切片交付「`cast flv-start` 4K FLV → OBS 推 B 站测试直播间 + 手机切台 + 头显导播窗 + 两路源」主闭环，弹幕空间层只做车道 + SC 卡；它最完整地串联 kit cast/OBS/MCP、GazeDrop、HoloVoice，是「Agentic Workflow + 社媒传播 + 多窗口」三重加分的确定性最高作品，投 PICO Spatial Kotlin 赛道（¥60,000）与「最佳创意创作者」。
   - **m02 弹幕银河**：3 天切片交付「一个经典 BV 数万弹幕 → 深度车道银河 → 凝视卡片 → 捏合钉墙」奇观切片，与 m01 共用 `danmaku-bridge` 和 `spatial-media-kit`，录 60 s 演示投 B 站/抖音作为大赛社媒素材；可投创意创作者与 Spatial 赛道。
   两者由不同 Agent/成员并行，共用 cast/soak/GazeDrop，避免重复造桥。
3. **内核与社会价值牌（赛期内各 1–2 天增量或赛后）**：**m04 StereoLens** 在 `examples/stereo-viewer` 上把单文件 SBS 升级为流管线 + 景深调节，产出「B 站/ Switch 2D→3D 对比」视频，抽 `dibr-core` 开源库，冲 OpenXR/开源加分与 Global 赛道；**m05 CaptionDepth** 接 HoloVoice 字幕流 + 深度锚定，做「字幕钉在角色嘴边」60 s 演示，主打无障碍与评委好感，可作为 HoloVoice 的空间化大版本。
4. **情感与传播牌（严格切片）**：**m07 TimeAnchor** 赛期只做单组照片锚定视差画廊 + 手动年份轴 + 「同框」短片 + `.spatialalbum`，情感钩子最强（wow 9.7），适合作为决赛路演的情绪高潮与 B 站家族群传播；**m03 Diorama** 是更轻、更易 3 天高质量交付的「一图成馆 + 9:16 梗片」创作工具，与 m07 共享分层内核，可作为同一内核的两个产品壳。
5. **窄众高可行牌**：**m06 EyeVMC**（feasible 8.0）3 天可出「眼动驱动 VTS + SC 视线 + 捏合切场」可用 MVP，精准命中 B 站 VTuber 圈，VMC/OSC 桥开源有社区吸引力，可投 Global Agentic/AI 专项（Agent 换皮编排）；**m08 Spatial Lounge** 核心「扫码同厅」闭环稳，适合作为家庭/教育演示与多窗口要求的合规参赛包。
6. **高风险魔法时刻（原型优先）**：**m09 ScreenWalker** 与 **m10 StemRoom** 各做 1 天预计算/ Mac 分轨原型，录 15–30 s 钩子视频验证传播反应；若赛期有余力再补交互闭环，否则进入赛后路线图。m09 的「摘面」与 m10 的「四轨乐手」都是短视频母题，原型素材即可用于预热。
7. **统一工程与合规红线**：所有参赛包过 `spacepro xr soak-test --duration 1800`、Perfetto 帧时间、`input-probe`、`openxr-probe`、`xr a11y-audit` 与 `./gradlew test lint assembleRelease`、16 KB ELF 检查、`scripts/zero-leak-audit.sh`；严禁硬编码序列号/IP/Token/个人数据，推流密钥与平台 Cookie 不入库；素材许可清单随仓（MiDaS MIT、EfficientNet-Lite3 Apache-2.0、Kenney/Poly Haven CC0、Demucs MIT 等）；演示环境用测试直播间、预置 CC0/授权素材与本地模拟弹幕，避免评审现场依赖真实账号、家人房间与网络；所有发布/推流/写操作保留人工确认。
8. **待真机验证的前置项**：用 `spacepro xr openxr-probe`/新增 gaze 探针实测眼动扩展在 Spatial Compose 与原生两条路径的暴露、频率与精度；对 B 站 XML/seg/直播 WS 做一次当前时点协议冒烟（字段与压缩）；在 SM8850P 上实测 MiDaS/Depth-Anything-V2 Int8 的 FPS/NPU/内存与热降频（对照 `docs/SM8850P_OFFLINE_BENCHMARKS.md`）；验证 PICO Spatial Audio 多 cue 并发上限；验证 OBS WebSocket 版本与 OBS 33.0.3 安全请求矩阵；验证旧手机 MediaPipe 链路在展会 Wi-Fi 下的延迟；用 5 名新手做影音舒适测试（景深强度/3D 字幕飞行/步入推近的 0–10 晕动量表）。

---

## 5. 主要公开依据（仓库、文档、协议与案例）

- **本生态公开仓库**：`Boulea7/pico-space-pro-kit`（`cmd/spacepro` 的 `cast flv-start/flv-check/obs-doctor/camera/spatial-shot`、`xr capture-video/capture-shot/dock-status/soak-test/perfetto/openxr-probe/input-probe/spatialml/a11y-audit`、`captions run/stream/speakers/enroll/status`、`mcp` 薄 MCP、`internal/cast` 4K FLV `:3342`/本地回环 `:13342`、`internal/gaming` MS2130 UVC/手柄审计、`internal/wireless` tailcat/SSH 桥）、`Boulea7/gazedrop-xr`（`:9499`、mDNS `_gazedrop._tcp`、X25519、`gazedrop://beam`）、`Boulea7/holovoice-xr`（`:9488`、sherpa-onnx SenseVoiceSmall、CAM++ 声纹、`/ws/captions`）、`Boulea7/netsight-mr`（`:9477`、mDNS/WS、AGSL/Kiroshi、锚点）、`Boulea7/neon-coaster-xr`（Three.js/WebXR 参赛包与录制/舒适工程范式）。
- **本仓库文档与示例**：`docs/WIRELESS_AND_NETWORKING.md`（PicoCast 4K FLV 协议与 curl 唤醒、OBS ffmpeg_source 参数、macOS 本地网络权限、OBS 33.0.3 崩溃 Bug 与锁清理、tailcat 回环、PDC/PICO Connect 互斥、scrcpy `--no-audio`）、`docs/research/claude-sweep/bili-space-pro.md`（2026-12-04 B 站 260+ 视频普查、头部测评数据、坞三路输入、码率/延迟实测、AOLEI+PiliPlus 弹幕空间化/2D 转 3D 民间方案、社区 `LRB1230/PicoStreamingSet`）、`docs/research/claude-sweep/streaming-display.md`（PICO 互联三屏、串流码率、`George-Bai-VDS/pico-space-pro-vrcft` VRCFT 兼容模块）、`docs/research/claude-sweep/yt-space-pro.md`、`docs/research/claude-sweep/captions-offline.md`、`docs/CONTESTS_AND_AWARDS.md`（Space Program 赛程/奖金/硬门槛、Global Devpost）、`docs/CONTROLLERS_AND_TRACKERS.md`（170 项 OpenXR 扩展、眼动权限、InteractionKit、Motion Tracker 五级输入）、`docs/SPATIAL_DEV_ROUTES.md`（Spatial Compose/WebSpatial/WebXR/Unity 四路线、Sense Pack）、`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`（#10 空间合成器、#14 VRCFT 动捕室）、`docs/OS6_APP_EXPLORATIONS.md`（三点标定、立体播放器、两点测量）、`docs/SM8850P_OFFLINE_BENCHMARKS.md`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`（OBS 坑）、`examples/stereo-viewer`（MiDaS v2.1 small 256、权重校验、DIBR、`StereoImage` SBS、许可）、`examples/spatial-measure`、`examples/spatialml-litert`、`examples/webspatial-react`、`examples/webxr-webspatial`、`examples/openxr-native`、`examples/controller-tracker-harness`。
- **PICO 官方公开资料**：PICO Space Pro（B3110/swan/SM8850P/PICO OS 6/Android 16）规格与感知（彩色透视、dToF、264 g、54.32 Wh）、PICO Spatial SDK 6.3.4（Spatial Compose、Stage/Subwindow、Sense Pack `WorldTrackingManager`（1024 锚点上限）/`MeshTrackingManager`/`PlaneTrackingManager`、Spatial Anchor、VideoMaterial、Spatial Audio、SpatialMesh）、OpenXR 眼动/手部扩展与权限、官方拓展坞 DP/HDMI/USB-C 三路输入、PICO 互联（Win/macOS、最多 3 虚拟屏）、PICO Space Program 2026 规则与 `pico-cli`/PICO Emulator 文档。
- **公开协议、模型与工具**：B 站公开历史弹幕 XML（`comment.bilibili.com/{cid}.xml`）与 seg protobuf（`/x/v2/dm/web/seg.so`）、B 站直播弹幕 WebSocket（`getDanmuInfo` + `wss://broadcastlv.chat.bilibili.com/sub`，op 2/3/5/7/8、zlib 压缩）；OBS Studio 与 obs-websocket 5.x；FFmpeg/ffprobe；yt-dlp；scrcpy；MiDaS（MIT）、Depth-Anything-V2、ZipDepth、MobileSAM/SAM-tiny、MODNet、PP-HumanSeg、MediaPipe Pose/Face Landmarker、YAMNet、ArcFace/MobileFaceNet、LivePortrait；LiteRT/TFLite 与 QNN；Demucs（htdemucs，MIT）/UVR(MDX-Net)；sherpa-onnx SenseVoiceSmall 与 CAM++ 声纹；VMC Protocol 与 VTube Studio OSC API（`:27016`，`ParamEyeBall*` 等）；AGSL/GLSL；WebXR Device API 与 WebSpatial；MV-HEVC/Spatial Video 公开规格；mDNS/DNS-SD、WebSocket、Tailscale/tailcat；Kenney/Quaternius/Poly Haven CC0 素材。
- **公开产品与案例证据**（版权归原作者/平台，仅作需求与机制证据）：AOLEI 播放器 + PiliPlus 在 PICO 上的 B 站弹幕空间化与 2D 转 3D 实践（B 站 `BV1cUkCzUEW4`、`BV1QRkqzEEyH`）；`George-Bai-VDS/pico-space-pro-vrcft`（Space Pro 眼/面数据到 VRCFaceTracking）；B 站首发测评中影视飓风（`BV1Sv1CzTEX6`）、极客湾（`BV1KJkvzvEfP`，自研 CyberDeck MR 应用）、潮玩VR（`BV1Wg1ezYEuf`，坞三路/PS5 4K）、大神评测室（`BV1ci1vzvEH1`，HEVC 延迟实测）等公开视频记录的影音需求；PICO Store 与 Vibe Lab 公开 MR 影音/创作应用生态。

> 合规与隐私：本文为公开仓库的原创提案汇总，引用的平台协议、产品名称、视频与案例版权归原作者/平台所有；所有概念描述为本仓库原创。文档不含任何个人信息、设备标识、内网地址、凭据或内部资料。落地实现继续遵循既有红线：只接入公开流/自有媒体/用户有权观看的信号，推流与发布使用用户本人账号并经明确确认，密钥不入库，房间/照片/眼动/语音数据默认本地处理、分享前预览，素材与模型许可清单随仓，参赛包过 30 分钟稳定性与零泄露审计。
