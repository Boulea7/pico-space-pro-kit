# 家庭与自托管空间发散：10 个点子（brainstorm-homelab）

> 批次：idea-tournament 工作流 `homelab` 泳道（12 泳道并行选题锦标赛之一）
> 产出日期：2026-12-05
> 领域：家庭与自托管——Home Assistant 面板、NAS/媒体库浏览、监控摄像头墙、服务器与网络大屏（NetSight 已有）、智能家居语音、家庭影院控制，并向入网调试、多房间音频、家庭能源、事件回溯四个相邻面发散。
> 任务格式（同 `brainstorm-avp-paid`，与 `brainstorm-dev-tools` / `brainstorm-mac-extend` 同批）：每个点子给出**名称、对标、核心功能 5 条、为什么 PICO 上缺、眼手输入怎么做、可复用的开源/CC0 素材、工期 S/M/L、2026-12-19 前能否 MVP**，并附与仓内现有件的边界和主要风险。
> 阅读对象：judge 泳道。请用 [`../clones/RANKING.md`](../clones/RANKING.md) 的七维加权模型（D 需求 0.20 / G 空位 0.20 / F 平台可行性 0.20 / E 12-19 交付把握 0.15 / X 差异化 0.10 / L 许可清洁 0.10 / P 声誉变现 0.05）打分、去重、合并。
> 证据口径：本批的技术底座事实来自仓内已核验文档与代码——[`../research/claude-brainstorm/iot-hack.md`](../research/claude-brainstorm/iot-hack.md)（2026-12-04 同领域 25 候选 + Top10 详案，下称「IoT 轮」）、[`../handoff/NET_SIGHT_DIRECTION.md`](../handoff/NET_SIGHT_DIRECTION.md)（NetSight 代码事实与路线 C）、[`../handoff/MATURE_APPS_CATALOG.md`](../handoff/MATURE_APPS_CATALOG.md)（Jellyfin/Kodi/Moon/4XVR/Tailscale 等成熟应用台账）、[`../CONTEST_LEDGER.md`](../CONTEST_LEDGER.md)（PICO 中国区截止 **2026-12-19 09:00 CST**，距成文 14 天）。本次写稿时工作流共享的 WebSearch 预算已被并行泳道用尽，未做新一轮外网检索；外部对标产品的价格、版本、星标不做当日断言，沿用 IoT 轮与成熟应用台账的 2026-12-04 调研，落地 SPEC 阶段再复核。本文是内部选题文档，对标名称仅作分析性引用；10 个自家名称均为原创工作代号，进入商店文案前须过 [`../IP_RENAME_MAP.md`](../IP_RENAME_MAP.md) 商标口径。

---

## 0. 出发点：家里的服务器已经在跑，缺的是长在房间里的前台

本批点子对着一个具体环境设计（任务书明确允许的假设）：用户有家庭实验室和多台 Mac mini，局域网上可以假定已有一组常驻自托管服务——Home Assistant（下称 HA）、Jellyfin/Emby/Plex 类媒体服务器、Frigate/go2rtc 类摄像头 NVR 与转码、DNS/广告过滤、下载与备份、若干智能灯/开关/插座、多路摄像头、电视/投影/功放、多房间音箱。文档不写任何真实主机名、局域网地址、序列号或凭据；所有桥接默认只在局域网或 Tailscale 虚拟内网内通信。

先划清与仓内已有件的分工，避免 judge 把同一件事重复立项：

- **NetSight MR（`Boulea7/netsight-mr`，MIT，仓内有 Codex 来源在途 worktree）**：已有 `netdeck-bridge`（协议 v0.2.0）的五个发现引擎（ARP、mDNS/DNS-SD、ONVIF、SSDP/UPnP、带 OUI 扫描器）、协议适配器（ONVIF、RTSP/HLS/WHEP、Home Assistant、Matter、miIO、webOS、Tizen、Chromecast/CastV2、AirPlay、macOS Host、AVFoundation 采集）、锚点 API（`/api/v1/anchors`）、设备遥测 WS、MJPEG 中继与快照、WHEP 协商、YAML allowlist、6 位配对码、分级 scope 与 1.5s Hold-to-Breach 确认闸门；PR #1 还做了「配对电脑面板」（`GET /api/v1/host`，Go 侧 macOS/Linux/Windows CPU/内存采样，Kotlin 面板与 Web 面板，均有测试和真机截图）。**本批 10 案没有一个提案重做网络扫描器或单电脑面板**；它们要么是 NetSight 适配器/锚点/安全闸门之上的垂直前台，要么是其家庭服务层扩展。
- **HoloVoice XR（MIT）**：真机验证的前台麦克风守护、sherpa-onnx v2.0.3 离线 ASR（TEN-VAD + SenseVoiceSmall）、CAM++ 声纹、说话人锚定字幕 WS、双语翻译与空间音频 cue。本批的语音案（点子 6）直接复用这条引擎，但产品目标是家居控制而非会议字幕。
- **GazeDrop XR（MIT）**：凝视锁定的文件/上下文胶囊投递与 `gazedrop://beam` 深链。本批所有「导出报告/片段/截图给手机或 Mac」的闭环都走它。
- **pico-space-pro-kit（MIT，本仓）**：Go 单二进制 `spacepro` + MCP、`internal/adb`、`internal/cast`、四层无线桥与脱敏/审计约定。LabWall（点子 5）的 Mac 舰队桥优先并入它或复用 NetSight 的 macOS Host 采样。
- **已发布/在建的 19 个应用**（wordspace、cloudbreath、gaze-repel、lamp-letters、meme-museum、focusspace、tracespace、spatialfiles、tracing-table、photospace、fitcounter、spatialpuzzle、musicspace、openstereo、slidespace、laser-party、spatialterm 等）：其中 **SpatialFiles 已覆盖 NAS 文件柜**（SMB/WebDAV/FTP/SFTP、压缩/图片/PDF 预览、GazeDrop 收件），所以 MediaNest（点子 4）不做文件管理，只做**媒体元数据库、海报发现、续播队列与放映交接**；**OpenStereo 已覆盖立体/VR 播放**，MediaNest 把立体片交给它而不是重造播放器；PhotoSpace 覆盖照片相框，本批不碰照片库。
- **IoT 轮（`docs/research/claude-brainstorm/iot-hack.md`）**：上一轮同领域深度发散已产出 GhostHand（ADB 接管安卓大屏）、LensWard（摄像头视锥/针孔/隐私结界）、HomeBreach（授权红队沙盘）、EyeCut（眼神导播）、FlickDeck（甩屏/信源路由）、EarHouse（声源定位）、Braindance（摄像头+HA 时间机器）、GeoBind（锚点↔实体注册表）、RadioMap（无线信号场）、FloorInk（扫地机地图）十个详案和 15 个候选。本轮是锦标赛格式的新 10 案：任务书点名的六个面各落一个主案（点子 1–6），再补四个高差异化楔子（点子 7–10）；与 IoT 轮重叠的方向都写明了新切片和边界（CamWall↔LensWard/Braindance、HomeOnboard↔Gaze Enlist/SwitchMapper、EnergyRiver↔CurrentRivers、TimeVault↔Braindance、LabWall↔NetSight 电脑面板），供 judge 合并而非重复打分。

一个贯穿判断：**家庭自托管领域在 PICO 上的机会不是「把 HA 网页搬进 VR」，而是把「设备—位置—状态—动作」四件被 2D App 拆散的事重新合到同一个空间坐标里**。HA 的 entity 是抽象 ID，摄像头视锥是几何，服务健康是时序，场景执行是有顺序的动作链——这四者恰好分别对应 Space Pro 的眼手交互、彩色透视+深度+锚点、多窗常驻面板、Hold-to-Breach 安全闭环。14 天窗口内，10 案全部能交出「真实链路或高保真模拟 + 眼手完整闭环 + 60 秒演示」的切片；其中 6 案的核心链路在仓内已有 MIT 代码或真机证据，F/E/L 三维天然高分。

---

## 1. 总览自评表

| # | 工作代号 | 品类 | 一句话 | 总工期 | 12-19 MVP 切片 | 主要复用/联动 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `halohome` 光环家 | HA 空间面板 | 全屋 HA 实体长成房间里的玻璃控制面板，凝视即选、捏合即控、场景一键全场 | M | HA 配对 + 单房间灯/空调/开关/场景 + WS 实时 + 两个写剧本 | NetSight HA 适配器/锚点/安全闸门、玻璃设计系统 |
| 2 | `camwall` 瞳墙 | 摄像头墙 | 多路 RTSP/go2rtc/Frigate 画面铺成可排布环绕墙，事件让对应镜头发光 | M | 4 路墙（2 真实流+2 模拟）+ 宫格布局 + 单路放大 + 事件脉冲 | NetSight ONVIF/RTSP/WHEP/MJPEG、Frigate/go2rtc |
| 3 | `cinemadeck` 影院舵 | 影院控制 | 「电影模式」按序编排投影/功放/电视/灯光/窗帘，头显同时是巨幕和眼手遥控 | S–M | 6 步场景剧本 + HA 灯帘 + 一台 Cast/电视 + 遥控面板 | NetSight webOS/Cast/AirPlay、HA script、MediaNest |
| 4 | `medianest` 媒体巢 | NAS 媒体库 | Jellyfin/Emby/Plex 海报墙 + 续播队列，捏合把片子交给头显巨幕或客厅影院 | M | Jellyfin 配对 + 海报墙/详情 + Media3 播放 + 续播（无服务器用 CC0 演示库） | Jellyfin API、Media3/Coil、OpenStereo/Moon 交接、SpatialFiles |
| 5 | `labwall` 机房墙 |  homelab 运维大屏 | 多台 Mac mini 与自托管服务按「家庭影响」排墙，异常下钻日志、白名单重启 | S–M | 2–3 台真实 Mac 采样 + 6–8 服务探针 + 指标墙 + 一个重启动作 | NetSight macOS Host 遥测/配对/审计、spacepro 桥 |
| 6 | `homevoice` 家语 | 家居语音 | 离线中文语音 + 凝视消歧控 HA，指令胶囊钉在设备旁、回执即时可见 | M | 按住说话 + 20–30 条意图 + 凝视目标 + HA 控制 + 字幕回执 | HoloVoice sherpa-onnx/CAM++ 引擎、HA WS |
| 7 | `homeonboard` 入网师 | 设备调试 | 看一眼 QR/Matter 码带完入网、圈出复位孔、按一遍开关生成回路图 | M | 扫码/手输码 + HA 绑定 + 锚点钉位 + 3 路开关映射 | ZXing/OpenCV、NetSight Matter/miIO/锚点、相机通路 |
| 8 | `soundmesh` 声网 | 多房间音频 | 把正在播放的声音胶囊从客厅音箱捏拖到卧室，分组/同步/音量空间操作 | S | 3–4 节点（Cast/AirPlay/HA 或模拟）+ 拖拽路由 + Now Playing | NetSight AirPlay/Cast 适配器、HA media_player/Music Assistant |
| 9 | `energyriver` 能流河 | 家庭能源 | 功率沿墙汇成光河，待机偷电暗红指认，凝视设备捏合断电 | S–M | HA Energy + 3–5 插座实体 + 能流河 + 排行 + 一个断电动作 | HA Energy/智能插座、Compose Canvas 粒子、dataviz 规范 |
| 10 | `timevault` 时光回廊 | 事件回溯 | 摄像头+门磁+HA 事件铺成可拖动时间轴，多路同步回放查清「昨天发生了什么」 | M–L | 时间轴 + 事件列表 + 单/双路片段回放 + 区间导出 | CamWall 流/锚点组件、Frigate/HA 历史、GazeDrop |

工期口径：**S** 约 3–7 人日可出演示切片；**M** 约 1–2 周（12-19 前可交切片，完整版赛后）；**L** 超过 2 周。所有切片都要求眼手全流程可完成、不依赖手柄。

---

## 2. 点子详述

### 点子 1｜光环家 HaloHome（`halohome`）—— 赛道旗舰候选

**一句话**：把 Home Assistant 的几十个抽象实体变成「长在房间里」的空间控制面板——房间是布局、设备锚在真实位置，看向哪台设备就控制哪台，场景一键让整个家进入状态。

- **对标**：Home Assistant 官方 App 与 Lovelace 仪表盘（开源，Apache-2.0；手机/平板 2D 列表与卡片）、Apple 家庭 App/HomeKit、Google Home、米家 App；XR 侧目前只有用 Wolvic/浏览器打开 HA 网页的套壳用法（2D 窗口、未做眼手适配），IoT 轮的 GeoBind 是「锚点↔实体」注册表底座、GhostHand 是接管安卓大屏的另一条路，均不是 HA 原生空间面板。Quest/Vision Pro 上是否已有独立 HA 空间客户端，本次未做外网复核，SPEC 阶段用 WebSearch/商店接口补查；仓内调研的判断是「没有把 HA 仪表盘原生空间化且眼手完整的成品」。
- **核心功能（5 条）**：
  1. **配对与实时实体树**：首次启动经 mDNS 浏览局域网 HA（`_home-assistant._tcp`）或手填地址，用 Long-Lived Access Token 配对（Token 存 Android Keystore，不进日志/截图/仓库）；桥接复用 NetSight 的 HA 适配器与配对/scope 体系；经 HA WebSocket 订阅 `state_changed`，拉取区域/房间/实体清单与能力（light/switch/climate/cover/lock/scene/script）。
  2. **三种空间布局**：「房间剖面」按区域生成冷白玻璃墙板，灯/空调/窗帘/插座/传感器各有语义卡片；「设备锚点」把实体钉到 dToF/Mesh 拟合或用户凝视标定的真实设备位置（复用 NetSight `/api/v1/anchors`，6 位配对码绑定）；「场景剧场」是回家/离家/睡眠/影院/起床等大瓦片，每张卡显示将影响的设备数与当前状态。
  3. **眼手控制控件**：灯的亮度/色温用凝视聚焦的线性滑块 + 捏合拖动（带刻度触觉）；开关用凝视停留约 300ms 的进度环或捏合；空调是大温度转盘（凝视边缘连续加减）；窗帘/百叶是开合进度条；所有可点热区 ≥60dp，控件状态用纯白液态玻璃 + 冷白语义色（遵循 [`../design/GLASS_DESIGN_SYSTEM.md`](../design/GLASS_DESIGN_SYSTEM.md)，无近黑填充、无黑边）。
  4. **写操作闸门与读回**：普通控制走 HA `call_service` 并做乐观更新；批量/高风险动作（全关灯、锁门、布防、执行「离家」）走 1.5s Hold-to-Breach 确认环 + Tier-3 `confirm_token`；每条指令后等 `state_changed` 读回真实状态，失败则卡片回滚并给错误态（HA 离线/Token 失效/设备不可用各有明确文案与重试）。
  5. **多窗常驻与完整状态**：Spatial Compose 多 Subwindow（全屋总控墙 + 当前房间窗 + 场景窗），可与其他空间 App 共存；提供一个玄关常驻小窗（时间、室内温湿度、关键告警、HA 连接状态）；首次引导 3 步（发现 HA→授权→标定一个房间），空库/未配对/断连/权限拒绝都有设计过的空状态与错误态，不允许白屏。
- **为什么 PICO 上缺**：HA 及各家智能家居 App 的交互模型是「在几十个命名实体里反查物理设备」，设备与位置脱钩、状态与空间脱钩（IoT 轮 §0 的结构性判断）；PICO 商店没有 HA 原生空间客户端，浏览器方案是 2D 面板且眼手控件未适配。Space Pro 的彩色透视、dToF 深度、持久锚点和眼手射线第一次让「看向真实设备→控制它→看到它状态变化」成为原生闭环。
- **眼手输入怎么做**：无手柄完整可用——眼动（`EyeTrackingProvider`，运行时权限可选；不授权时退化为头部射线 + 捏合，交互等价）负责落点与停留悬停，捏合负责点击/拖拽/确认；双手捏合可缩放布局；凝视小图标时弹出 ≥60dp 放大代理；手柄射线与物理蓝牙键盘（实体搜索、重命名）是等价增强通道；每个动作有 HyperSense 触觉 + CC0 提示音 + 卡片光效三重反馈。
- **可复用的开源/CC0 素材**：HA 只对接公开 WebSocket/REST API，不拷其前端代码；NetSight（MIT）的 HA 适配器、锚点、配对、scope、审计与 Hold-to-Breach 直接复用；Kotlin 侧 OkHttp/Ktor + kotlinx.serialization（均 Apache-2.0）；图标用本机素材库 `pico-asset-library` 的 Lucide（ISC，2,494 枚，含 lightbulb/thermometer/blinds/lock/home）或 Phosphor（MIT，9,072 枚，家居设备图标更全）；中文用 Noto Sans SC（SIL OFL），数字用 Inter/JetBrains Mono（OFL）；操作音取 Kenney `ui-audio`/`interface-sounds`（CC0）与 `audio/freesound/gentle-notification/` 的 CC0 轻铃；房间剖面的可选 3D 缩略用 Kenney `city-kit-suburban`（CC0，40 栋住宅）或 Quaternius 室内模块（CC0），主体界面是程序玻璃卡片，不依赖外部 3D 资产；使用后在 App CREDITS 按 CATALOG 留痕。
- **工期**：**M**。12-19 切片约 5–8 人日（配对 + 单房间 + 场景 + 实时 + 闸门）；商店级完整版（多房间锚定、全部实体类型、自动化只读视图、中英、引导与素材包）约 2–3 周。
- **12-19 前能否 MVP**：**能**。演示用真实家庭 HA（任务环境允许假定局域网服务）或仓内可搭的 HA 容器 + 模拟实体；参赛脚本：戴上头显→房间墙→凝视把客厅灯调到暖光 60%（真实灯或 HA 模拟）→捏合「影院模式」→灯/窗帘/电视状态依次变化并读回→Hold-to-Breach 执行「离家」→回执与审计卡。30 分钟无崩溃为验收线。
- **联动与边界**：定位为 homelab 集群的「面板壳」与实体注册表前台；HomeVoice（点子 6）是它的语音输入层，CamWall/CinemaDeck/EnergyRiver/SoundMesh 既可独立成 App，也可作为 HaloHome 的房间模块；不做设备协议适配（协议归 HA/Matter/NetSight），不做自动化编辑器（IoT 轮 Threadweaver 方向列二期）。建议新仓 `halohome-xr`，桥接能力优先并入 `netsight-mr` 的 HA 适配器而非另起服务。
- **主要风险**：HA 认证方式（Long-Lived Token 与 OAuth 流程在头显上的体验）与 WS 后台保活（走 `spacepro system phantom-fix` + Doze 白名单已验证路径）；写操作误触家人设备（白名单 + 闸门 + 审计 + 可撤销场景）；商店对家居控制类的审核口径（商店版默认只读/逐次确认，完整能力走开源侧载）；眼动权限拒绝后的降级体验必须真机验收。

### 点子 2｜瞳墙 CamWall（`camwall`）—— 摄像头墙与事件值班台

**一句话**：家里和实验室的所有摄像头汇成一面可排布、可放大、可凝视云台的空间视频墙；Frigate/HA 事件让对应镜头边框发光发声，值班时用余光扫墙，异常一眼定位。

- **对标**：Frigate + go2rtc（开源 NVR/实时转码，MIT）、HA 摄像头与 Frigate 集成、Blue Iris（Windows 商业 NVR）、Synology Surveillance Station、Reolink/海康/大华官方客户端、Apple Home 安全录像；XR 侧没有成熟的多路监控墙产品。IoT 轮 LensWard 做的是摄像头视锥几何、针孔对账与隐私结界（未立项），Braindance（点子 10 TimeVault 的前身）做回溯；CamWall 专注**日常实时监看与事件值班**这一独立高频场景。
- **核心功能（5 条）**：
  1. **多源接入与发现**：复用 NetSight 的 ONVIF 发现与 RTSP 适配器列出局域网摄像头；桥接 go2rtc/Frigate 的 API 与流（WHEP/WebRTC、HLS、MJPEG）；手动添加支持 RTSP URL + 凭据（凭据存 Keystore）；每路一个视频瓦片，显示机位名、在线状态、分辨率与码流类型。
  2. **空间墙布局**：1/4/9 宫格与弧形环绕墙两种阵型；瓦片可捏合拖拽换位、缩放、贴锚到真实机位旁（anchors）；墙布局按「门口/客厅/机房/后院」保存为多套阵型；墙模式默认拉子码流，凝视某路放大时切主码流。
  3. **低延迟渲染与降级**：MVP 走 NetSight 已有的 MJPEG 中继/快照轮询（零额外依赖、已真代码）与 HLS；增强走 WHEP 协商（NetSight 已有）或 Media3/ExoPlayer 的 RTSP；桥端按硬件解码实例数与带宽自动降级（主→子码流→MJPEG→快照），每路显示当前模式与延迟。
  4. **事件值班**：订阅 Frigate webhook 与 HA 事件（人/车/动物/移动/门铃），事件到达时对应瓦片边框冷红脉冲、按瓦片方位播空间提示音、HyperSense 轻触；右侧事件条按时间排序，凝视事件卡自动放大对应镜头并调出前后片段（Frigate clip 或快照序列）；事件可标记「已处理/误报」。
  5. **凝视云台、对讲与隐私**：支持 ONVIF PTZ 的摄像头，凝视视频窗内 UV 位置映射云台速度（带死区与限速），捏合方向键微调；可选双向语音（复用 HoloVoice 麦克风守护，经 go2rtc/ONVIF backchannel 或 HA）；一键「遮罩/转开/断流」隐私动作（只作用于选中镜头并回读确认）；所有流限定局域网/Tailscale，不上云，首次启动有摄像头使用与家人告知说明。
- **为什么 PICO 上缺**：NVR 客户端都是 2D 网格，多路小画面在显示器/手机上疲劳且异常不突出；VR 环绕墙能把 9–16 路铺在视野周围、单路放大到巨幕，并用空间方位音把「哪个机位出事」直接编码进感知；PICO 商店与侧载生态没有多路实时监控墙，现有 VR 播放器是单路影片导向，不处理多路实时流与事件。
- **眼手输入怎么做**：凝视瓦片约 300ms 放大（进度环防误触）；捏合抓取瓦片布局/缩放；PTZ 用凝视落点 + 捏合方向控制；事件卡凝视展开、捏合处理；所有按钮 ≥60dp；无手柄时眼动+捏合覆盖全部监看动作，手柄射线与键盘（机位命名/搜索）等价。
- **可复用的开源/CC0 素材**：NetSight（MIT）的发现引擎、ONVIF/RTSP/HLS/WHEP/MJPEG 适配器、锚点与配对；go2rtc、Frigate（均 MIT）作为局域网服务对接，不拷代码；Media3/ExoPlayer（Apache-2.0）；WebRTC 栈用系统/桥端 WHEP，避免在头显端引入重型原生库；图标用 Lucide/Phosphor 的 cctv/camera/shield/bell/ptz 图标；事件音用素材库 `audio/freesound/cyberpunk-ui/` 的 CC0 扫描/全息音（如 859535 扫描 UI、865975 软故障通知）与 `gentle-notification/` 轻铃；瓦片边框与脉冲 shader 自研；无 3D 资产。
- **工期**：**M**。切片约 7–10 人日；16 路墙、PTZ、对讲、Frigate 深度集成约 3–5 周。
- **12-19 前能否 MVP**：**能（切片）**：4 路墙（2 路真实局域网 RTSP/公开测试流 + 2 路桥端模拟流）、宫格/弧形布局、单路放大、事件脉冲（Frigate webhook 或模拟事件源）、快照；PTZ 与双向语音列二期。**Day 1 风险闸门**：在真机上验证 4 路并发解码/渲染的帧率与发热，若硬解实例不足则以 MJPEG/子码流降级路径保证演示。
- **联动与边界**：与点子 10 TimeVault 共享流、锚点、事件组件（实时墙 vs 回溯机，建议 judge 合并为一个 `camwall-SPEC` 的 Live/Timeline 双模式）；告警可进 HaloHome 常驻窗；片段/截图经 GazeDrop 投递或存 SpatialFiles；不做视锥地图与针孔检测（那是 LensWard 的独立选题）。建议新仓 `camwall-xr`，流中继留在 NetSight bridge。
- **主要风险**：多路解码性能与 Android 后台网络冻结；RTSP 传输模式（UDP/TCP）、自签证书与厂商兼容；监控类应用的商店隐私审核（强调本地授权设备、告知、无云上传）；PTZ 协议差异；演示现场摄像头数量不足时用公开测试流与模拟源兜底并在材料中注明。

### 点子 3｜影院舵 CinemaDeck（`cinemadeck`）—— 家庭影院场景与空间万能遥控

**一句话**：走进影院区，凝视银幕说一句「电影模式」，投影、功放、电视、灯光、窗帘、幕布按正确顺序自动就位；头显既能当私人巨幕，又是所有影院设备的眼手遥控器。

- **对标**：Logitech Harmony 万能遥控（已停产，留下大量无主用户）、SofaBaton 等替代遥控、Control4/Savant 高端定制、BroadLink 遥控 App、HA 影院仪表盘、Kodi 官方遥控 Kore、Apple TV Remote、各电视厂商遥控；VR 影院类产品（Bigscreen 等）解决「头显里看片/同看」，不控制真实影院设备。
- **核心功能（5 条）**：
  1. **影院设备台账**：经 NetSight 适配器发现 webOS/Tizen 电视、Chromecast/CastV2、AirPlay 设备；新增轻量协议客户端对接 AV 功放（Denon/Marantz HEOS HTTP、Yamaha MusicCast、Onkyo eISCP 选其一）、投影仪（PJLink 或 Epson ESC/VP21）；灯光/窗帘/幕布走 HA；每台设备锚在真实位置（银幕旁、机柜、音箱位）。
  2. **有序场景编排**：「电影模式」是一条带依赖的动作链——开功放→切到正确 HDMI/输入→开投影或电视→灯光调至影院亮度→窗帘闭合→幕布下降→启动播放队列；每步显示进行中/成功/失败与耗时，设备唤醒慢时有超时与重试，失败步骤给「重试/跳过/手动」三选一；另有「暂停亮灯」「散场」「音乐模式」场景，「散场」是电影模式的逆序撤销。
  3. **眼手遥控面板**：凝视设备锚点展开遥控窗：音量大转盘（凝视转盘边缘连续调节，刻度带触觉）、播放/暂停/上下集、方向确认、数字键、输入切换、音轨/字幕；凝视真实银幕区域可把视线落点当触控板（捏合拖动调进度/音量）；面板布局可按设备保存。
  4. **选片与投放闭环**：从 MediaNest/Kodi/Jellyfin 选片后，经 CastV2、Kodi JSON-RPC 或 HA `media_player` 把片子推到电视/投影；同一媒体库也可在头显内用 Media3 或交接 OpenStereo/Moon/4XVR 作为私人巨幕；播放状态双向同步，头显遥控看到的进度与真实设备一致。
  5. **氛围与适老**：影院灯光可按影片主色（媒体元数据或端侧取帧）做低强度 MR 环境光；操作确认音按设备方位做空间音频；「父母模式」只有三个 ≥80dp 大瓦片（看电影/暂停/散场），配中文语音；场景完成给绿色「影院就绪」回执与轻音效。
- **为什么 PICO 上缺**：家庭影院的真实痛点是设备多、输入源复杂、场景有严格顺序，Harmony 停产后跨品牌场景遥控没有好的开源答案；手机遥控要在多个 App 间切换且黑暗中难找；MR 把遥控面板锚在对应设备旁、眼手即可操作，再加上头显本身是一块 4K 级私人巨幕，形成「控制真实影院 + 自己也能看」的双重身份，这是手机和纯 VR 影院 App 都不具备的。
- **眼手输入怎么做**：场景大瓦片凝视+捏合一键触发（写动作 Hold-to-Breach）；遥控按键/转盘全部 ≥60dp 凝视热区；银幕触控板用射线-平面求交；「电影模式」支持离线语音触发（复用 HomeVoice/HoloVoice ASR，关键词固定、无需唤醒模型也可按住说）；手柄射线与物理键盘等价；无手柄全流程可演示。
- **可复用的开源/CC0 素材**：NetSight（MIT）的 webOS/Tizen/CastV2/AirPlay 适配器与锚点/闸门；HA script/automation API；Kodi JSON-RPC（开源）；功放/投影协议为简单 HTTP/TCP，自研客户端即可（若引入 PJLink 等现成库，先核许可证与维护状态）；Media3（Apache-2.0）；图标用 Lucide/Phosphor 的 tv/projector/speaker/volume/curtain/lightbulb；音效 Kenney `ui-audio`/`music-jingles`（CC0）+ Freesound 轻铃；影院 3D 缩略可用 Poly Haven 的 ArmChair/desk_lamp 等 CC0 模型与 Quaternius 室内模块，或用 Blender 5.3 无头脚本自建简化投影/功放模型并把脚本放进仓库 `tools/blender/` 可复现。
- **工期**：**S–M**。切片约 5–8 人日（场景引擎 + HA 灯帘 + 一台 Cast/webOS 电视 + 一个功放或投影协议（真实或模拟）+ 遥控面板）；全协议矩阵与氛围光约 3 周。
- **12-19 前能否 MVP**：**能**。演示剧本用「模拟功放/投影 + 真实或容器 HA 的灯/窗帘 + 局域网一台支持 Cast 或 webOS 的电视」；6 步场景顺序执行、逐步回执、失败注入（关掉模拟设备）展示重试；遥控音量/播放真实生效。
- **联动与边界**：是 HaloHome「场景剧场」在影院的垂直深化，建议作为 HaloHome 的影院模块或独立 `cinemadeck-xr`；选片接 MediaNest；语音接 HomeVoice；不做红外码库（红外设备走 BroadLink/HA 已有实体，与点子 7 的学习能力衔接）；不碰 DRM 内容。
- **主要风险**：品牌协议碎片化（MVP 只承诺 1–2 个协议 + 模拟靶场，兼容矩阵如实列出）；设备开机/唤醒时序导致场景步骤超时（每步状态轮询 + 可配置延时）；误触发真实影院设备（确认闸门、审计、逆序「散场」）；Cast/DRM 会话与头显音频路由冲突。

### 点子 4｜媒体巢 MediaNest（`medianest`）—— NAS 媒体库空间海报墙与观影队列

**一句话**：连上家里的 Jellyfin/Emby/Plex，整面墙是电影和剧集海报；凝视海报看详情与续播，捏合把片子交给头显巨幕或客厅影院，「今晚看什么」还能全家排队。

- **对标**：Jellyfin（开源媒体服务器，服务器 GPL-2.0、官方客户端各有许可；只对接 API）、Emby/Plex 客户端（商业）、Infuse（Apple 生态付费海报墙标杆）、Kodi 媒体库、Moon/4XVR/DeoVR 的 SMB/DLNA 浏览（强播放弱库管理）；PICO 上 AnExplorer 与我们在建的 SpatialFiles 是文件管理器，没有元数据导向的空间媒体库。
- **核心功能（5 条）**：
  1. **服务器配对与元数据同步**：支持 Jellyfin（API Key）、Emby（同构 API）、Plex（token）；经 NetSight mDNS/SSDP 发现局域网媒体服务器；增量同步海报、背景、简介、评分、季集结构、观看进度到本地 Room，图片经 Coil 降采样缓存；元数据离线可浏览。
  2. **空间海报墙**：2:3 海报的弧形/网格墙，虚拟滚动 + 懒加载 + 内存缓存；分区「继续观看 / 电影 / 剧集 / 收藏」；凝视海报约 300ms 弹出详情卡（背景图、简介、年份、评分、分辨率、音轨字幕、进度条）；捏合抓起海报可拖到放映窗或队列。
  3. **三种放映交接**：① 头显内 Media3/ExoPlayer 硬解（Jellyfin 直链/转码 HLS、字幕轨、进度上报）；② 立体/VR 片深链交给 OpenStereoPlayer 或已装的 Moon/4XVR（按文件投影约定命名）；③ 推给 CinemaDeck 控制的电视/投影（Cast/Kodi/Jellyfin play session）。
  4. **续播与今晚队列**：播放进度经 Jellyfin playback reporting 跨设备同步；局域网轻量队列（桥端 WS 或 Jellyfin 播放列表）支持家人添加、排序、移除；看完自动更新进度并提示下一集；「继续观看」永远在首屏。
  5. **搜索与完整状态**：搜索框以物理键盘 + 系统中文 IME 为主，可按住说话经 HomeVoice/HoloVoice 离线 ASR 搜片（「找科幻片」「搜诺兰」类）；类型/年份/评分筛选芯片与「随机一部」；未配对、服务器离线、空库、海报加载失败、播放失败各有独立空/错态与重试，演示库内置 CC0/开放许可影片（Blender 开放电影等，按其许可署名）兜底。
- **为什么 PICO 上缺**：PICO 上的播放器集群（Moon ¥49.9、4XVR 免费、DeoVR、NEX）把「播放与格式」做到很深，但选片仍靠文件树或 SMB 目录；Jellyfin/Plex 没有原生 PICO 客户端，官方 Android 客户端在头显上是 2D 窗；SpatialFiles 解决「找到文件」，MediaNest 解决「发现内容、决定看什么、在哪个屏看」；海报墙 + 多放映交接是空间交互相对 2D 客户端的代差。
- **眼手输入怎么做**：海报墙凝视滚动与悬停详情；捏合选择/拖拽；详情页「播放/继续/加入队列/投到影院」是 ≥60dp 大按钮，凝视聚焦+捏合；筛选芯片凝视切换；播放中凝视边缘呼出进度/音量/字幕控件（与 CinemaDeck 遥控组件共用）；搜索文本走键盘/IME，语音为补充；手柄射线等价；无手柄全流程可用。
- **可复用的开源/CC0 素材**：Jellyfin/Emby/Plex 仅对接公开 API（不引 GPL 客户端代码，避免许可传染）；Media3（Apache-2.0）、Coil（Apache-2.0）、OkHttp/kotlinx.serialization（Apache-2.0）、Room（Apache-2.0）；海报与背景来自用户自己的媒体服务器，App 不内置任何受版权保护的海报；演示片用 Blender 开放电影（CC-BY 等，按要求署名）或素材库 CC0 音视频自制片段；图标/字体/CC0 UI 音同点子 1；海报墙动效与玻璃卡片自研。
- **工期**：**M**。切片约 8–12 人日；多服务器类型、队列协作、语音搜片、转码兼容约 3–5 周。
- **12-19 前能否 MVP**：**能（切片）**：对接一个真实 Jellyfin（用户家庭环境可假定）或官方/本地演示服务器，海报墙 + 详情 + Media3 播放 + 续播；无服务器时用内置 CC0 演示库 + 模拟 API 完成全部交互；投电视与多人队列列二期。
- **联动与边界**：与 SpatialFiles 互相深链（「在文件中查看」→ SpatialFiles；SpatialFiles 里的影片「用 MediaNest 打开」）；立体片交接 OpenStereo，通用高格式播放交接 Moon/4XVR；影院投放与 CinemaDeck 闭环；语音搜片用 HomeVoice；不做刮削（元数据归 Jellyfin/Kodi）、不内置/传播盗版内容。建议新仓 `medianest-xr`。
- **主要风险**：Jellyfin 转码会话、鉴权与 Android 明文/自签证书策略；海报墙大图内存与滚动性能（降采样+分页）；Plex/Emby API 差异；DRM 片源不可播（明确提示并交接）；演示环境无媒体库时的 CC0 片源与署名。

### 点子 5｜机房墙 LabWall（`labwall`）—— 多 Mac mini 与自托管服务的运维大屏

**一句话**：多台 Mac mini 和它们跑的 HA、媒体、摄像头、备份、DNS、代理等服务在一面空间墙上按「影响哪个家庭场景」排开；CPU/内存/磁盘/备份/证书一眼扫完，红灯异常凝视下钻日志，捏合执行白名单重启。

- **对标**：Grafana + Netdata/Prometheus、Uptime Kuma、Dashy/Homarr/Heimdall 服务导航、Synology DSM 资源监控、macOS 活动监视器、`btop`；NetSight PR #1 的配对电脑面板已验证单台电脑只读采样（Go `compute` 包含 macOS/Linux/Windows，真机 Windows 对账），LabWall 做的是**多机舰队 + 服务级健康 + 家庭影响排序 + 受控动作**，是 NetSight 的 homelab 服务层，不是第二个网络雷达。
- **核心功能（5 条）**：
  1. **舰队发现与配对**：Mac 侧用户级 LaunchAgent 运行轻量采样 agent（Go 单二进制，可并入 `spacepro` 新增 `lab` 命令组或作为 NetSight bridge 的 `lab` 模块）；经 mDNS/Tailscale 列出多台 Mac mini 与服务器；6 位配对码/loopback 配对，scope 分级 `host:read` / `service:read` / `action:restart`，头显端会话 token 由桥签发。
  2. **服务健康台账**：每台主机挂服务清单——HA、Jellyfin、Frigate/go2rtc、DNS/广告过滤、下载器、备份（Time Machine/restic/Borg/Kopia 类）、反向代理、各 bridge/MCP；探针用 HTTP/TCP 健康检查 + `launchctl list`/`brew services`/进程/容器状态（按实际部署）；卡片显示状态灯、uptime、版本、最近检查时间。
  3. **家庭影响排序的指标墙**：每主机一块玻璃瓦片 + Compose Canvas 自绘 sparkline（CPU/内存/磁盘/网络），关键大数（系统盘剩余、备份上次成功时间、证书到期天数、UPS 电量若有）；服务按「影音/安防/灯控/网络/备份」家庭场景分组；异常（服务 down、磁盘 >90%、备份失败、证书 <14 天）冷红脉冲 + 空间音 + 触觉，按严重度与影响面排序。
  4. **凝视下钻**：点开主机/服务开详情窗：实时曲线（可凝视曲线上看数值点）、最近日志尾部（ANSI 语义色、级别过滤）、备份结果与磁盘概览、Top 进程；日志上屏前按 `spacepro` zero-leak 同规则脱敏（IP、令牌、路径中的用户名）；长日志走虚拟列表与增量 tail。
  5. **受控动作与 Agent 交接**：白名单动作（重启指定 LaunchAgent/服务、触发一次备份、重连隧道）经 Hold-to-Breach + Tier-3 token 执行，桥端命令白名单 + JSONL 审计（时间/目标/命令/操作者/读回结果）；关机、删数据、改网络等危险动作不进 MVP；异常可一键打包上下文胶囊经 GazeDrop 发给 Persona/Buffin 的 Agent 会话诊断，只投递脱敏上下文、不自动修复。
- **为什么 PICO 上缺**：homelab 运维面板全是浏览器 2D（Grafana/Dashy/Uptime Kuma），多机多服务要开一堆标签；用户的真实日常是多台 Mac mini 常驻 + 十几个自托管服务，而故障的意义是「家里哪个场景受影响」（HA 挂=灯控失效、Jellyfin 挂=看不了片、备份失败=数据风险）；NetSight 管网络设备与单电脑状态，dev-tools 泳道的 LogRiver/AgentDeck 管开发与 CI 日志，中间缺一块「家庭基础设施值班墙」。
- **眼手输入怎么做**：瓦片凝视高亮、停留展开摘要；弧形墙模式用眼动扫读；详情曲线凝视出数值；动作按钮 ≥60dp + 凝视确认环 + 捏合二次确认；日志捏合拖拽回看；手柄射线与物理键盘（过滤/搜索）等价；无手柄完成监看与白名单动作。
- **可复用的开源/CC0 素材**：NetSight（MIT）`bridge/internal/telemetry` 的 macOS CPU/内存采样与配对/scope/WS 遥测（已有测试与真机证据）；`spacepro`（MIT）的 SSH/隧道、脱敏、审计与 MCP 体系；图表用 Compose Canvas 自绘（遵循 dataviz 调色与可读性），或引入 Vico（Apache-2.0，引入前核验）；图标用 Lucide/Phosphor 的 server/cpu/database/hard-drive/shield/activity；字体 JetBrains Mono + Noto Sans SC（OFL）；告警音用 CC0 gentle-notification/cyber-ui；二期「微缩机房」模式可用 Quaternius `modular-sci-fi-megakit`/`ultimate-modular-scifi-glb`（CC0）搭机架，MVP 不需要。
- **工期**：**S–M**。切片约 6–10 人日；容器/备份深度集成、告警规则、多用户约 3 周。
- **12-19 前能否 MVP**：**能**：2–3 台真实 Mac mini 采样（免提权用 `host_statistics`/`ioreg`/`ps`，不依赖 `powermetrics` 的 sudo）+ 6–8 个 HTTP/LaunchAgent 探针 + 指标墙 + 详情日志 + 一个白名单重启动作 + 审计；另含一台模拟主机保证演示稳定。
- **联动与边界**：建议作为 NetSight 的 homelab 模块或独立 `labwall-xr`（头显）+ `spacepro lab` 桥命令；深日志/终端可跳 SpatialTerm；与 dev-tools 泳道边界明确——LabWall 管家庭服务与主机，LogRiver 管开发/构建/Agent 日志流，二者可共享日志组件但不合并产品；告警汇入 HaloHome 常驻窗；诊断交接 Persona/Buffin。
- **主要风险**：macOS 采样权限与后台 agent 保活（用用户级 LaunchAgent，符合本机规则，不装守护 root）；动作安全（白名单 + 闸门 + 审计 + 读回）；多机网络与 Tailscale 路径；指标口径与隐私（数据不出局域网）；演示时真实服务抖动的不可控（模拟主机兜底）。

### 点子 6｜家语 HomeVoice（`homevoice`）—— 离线空间语音管家与凝视消歧

**一句话**：不用喊音箱、不用掏手机——戴上头显看向哪台设备就说「把这个调亮一点」，离线中文识别加凝视目标消歧，指令胶囊钉在设备旁，执行回执和字幕即时可见。

- **对标**：小爱同学/天猫精灵/小度（中文音箱，云端为主）、HomePod/Siri、Alexa、Google Home、HA Assist + Wyoming 本地语音栈、openWakeWord、Piper 本地 TTS；HoloVoice 已在 Space Pro 真机跑通离线会议字幕/翻译，但没有面向家居控制的「语音 + 凝视」多模态管家。
- **核心功能（5 条）**：
  1. **离线语音链路**：复用 HoloVoice 的前台麦克风守护（解决 Android 麦克风抢占与后台问题）+ sherpa-onnx（TEN-VAD 门控 + SenseVoiceSmall 流式中文 ASR）；MVP 用「凝视麦克风按钮按住说话」或 VAD 自动断句，免唤醒词模型；指令解析为意图 + 槽位（设备/房间/动作/数值），规则解析为主、HA Conversation API/本地小模型为辅。
  2. **凝视消歧**：指令缺设备时（「打开这个」「调亮」「关掉」），取当前眼射线命中的 HA 实体/锚点设备为目标；视线在设备间移动时目标卡实时跟随；语音与凝视冲突时回显「将调节：客厅主灯」并允许捏合改目标；同名设备靠房间锚点天然区分。
  3. **空间指令胶囊与回执**：每条指令生成玻璃胶囊钉在目标设备锚点旁：识别原文、解析意图、执行动作、读回结果；回执 TTS 用系统 TTS 或本地 Piper，配合空间音频 cue（确认音/语音从设备方位传来）；HoloVoice 的说话人锚定字幕样式直接复用，嘈杂/听障场景看字幕即可。
  4. **多人与房间感知**：CAM++ 声纹（HoloVoice 已有）区分说话人，结合头显 6DoF 位姿推断所在房间；按人/房间应用偏好与权限（访客只能控制公共设备）；支持「全家」类广播指令（经 HA notify/媒体播放器）。
  5. **对话式场景与自动化草稿**：「睡前模式」「我出门了」映射 HA 场景/脚本；一句话生成简单自动化（「每天 23 点关客厅灯」→ HA automation 草稿卡，捏合确认后写入，不直接生效）；提供指令历史与可编辑识别结果（识别错可改文本重发）；麦克风物理/软件一键关闭，音频全程端侧/局域网。
- **为什么 PICO 上缺**：智能音箱没有「看哪控哪」的空间消歧，三个同名灯只能靠「客厅的灯」绕口；手机语音助手要掏手机、看 2D 回执；头显同时拥有眼动、麦克风、空间音频和 HA 局域网连接，是唯一能把「 gaze + voice + 真实执行 + 空间回执」做成闭环的消费设备；PICO 上没有家居语音应用。
- **眼手输入怎么做**：语音是一等通道但不是唯一通道——每条语音指令都有等价的凝视卡片/大按钮路径，眼手操作完整；凝视选目标、捏合确认执行、历史卡片操作；麦克风开关与目标确认按钮 ≥60dp；听障/嘈杂环境以字幕+卡片为主；物理键盘可直接输入指令；手柄等价。
- **可复用的开源/CC0 素材**：HoloVoice（MIT）的 sherpa-onnx v2.0.3 静态 AAR、VAD、SenseVoiceSmall、CAM++ 与麦克风守护/字幕 WS（真机集成经验）；HA WebSocket/Conversation API；openWakeWord（Apache-2.0）、Piper（MIT，语音模型许可与体积需评估）列二期；图标库内 mic/voice/home/wave；提示音与空间 cue 用 Kenney/Freesound CC0；无 3D 资产。
- **工期**：**M**。切片约 7–10 人日；唤醒词、声纹多人、本地 TTS、自动化写入约 3–5 周。
- **12-19 前能否 MVP**：**能（切片）**：按住说话 + 20–30 条中文家居指令（开关/亮度/色温/温度/窗帘/场景）+ 凝视消歧 + HA 执行 + 胶囊回执与字幕；**未验证项如实标注**：SenseVoiceSmall 在 SM8850P 上对家居设备名/口语的词错率与延迟需真机实测，若中文准确率不足，切片退化为「语音转写可编辑 + 意图点选」仍可演示。
- **联动与边界**：与 HoloVoice 同源不同产品（会议字幕 vs 家居控制）；作为 HaloHome/CinemaDeck/CamWall 的共享语音输入层；不做通用对话 Agent（归 ai-native 泳道与 Persona/Buffin），意图域限定家居；建议新仓 `homevoice-xr` 或作为 HaloHome 的语音模块。
- **主要风险**：离线 ASR 中文家居指令准确率与设备名（可用 HA 实体名做热词）；麦克风与其他 App 抢占（复用 HoloVoice 守护方案与音频焦点策略）；误指令控制设备（回显 + 写闸门）；唤醒词功耗/误唤醒（MVP 不做常驻唤醒）。

### 点子 7｜入网师 HomeOnboard（`homeonboard`）—— 设备入网、开关回路映射与红外收编

**一句话**：拆箱的新灯被头显看一眼就读出 QR/Matter 码、圈出复位孔和状态灯，一步步带完入网并把全息节点钉在安装位；再按一遍墙上开关，自动记住它控制哪盏灯，走一圈生成全屋开关回路图。

- **对标**：HA 集成向导、Apple/Google 的 Matter 配对流程、米家/涂鸦入网、ESPHome 烧录与配置工具、BroadLink 红外学习 App、电工回路图纸；IoT 轮候选 Gaze Enlist/Midwife（扫码入网）与 SwitchMapper（开关测绘）、GazeTag/PanelEye（红外收编）是本案前身，本轮合并为「家庭设备交付与调试」一个产品。
- **核心功能（5 条）**：
  1. **扫码与型号识别**：用 ZXing（Apache-2.0，规避 GMS-free 下不可用的 ML Kit 扫码）读 QR/Data Matrix（Matter 配对码、HA 集成码、设备二维码）；端侧 LiteRT/OCR 读型号标签与数码管；识别后给出该型号的入网路径卡（Matter over Wi-Fi/Thread、米家、Tuya、HA 集成、ESPHome）与所需硬件。
  2. **分步引导与状态验证**：AR 光圈在透视画面中圈出复位孔/配对按钮/状态灯位置，用户凝视确认；步骤卡引导「长按复位 5 秒直到指示灯快闪」；相机盯状态灯闪烁模式或直接读 HA/桥的上线事件判断步骤是否完成，失败给排查清单（距离/频段/密码/网关）。
  3. **桥接入网与锚点钉位**：Mac 桥执行 Matter/HA/miIO 接入（复用 NetSight 的 matter/miIO 适配器与发现）；新实体出现、真灯亮起时，引导用户凝视真实安装位把全息节点钉到持久锚点，完成「物理位置 ↔ 协议实体」绑定并写入 anchors 台账。
  4. **开关回路测绘**：进入映射模式后逐个引导按墙上开关；头显结合透视画面灯态变化（相机检测亮灭/颜色）与 HA 状态变化，记录「开关锚点 → 灯具/回路」对应；走一圈生成 1:1 发光回路图（开关与灯在真实空间的连线，标注为实测映射）；结果可一键生成 HA 区域/实体命名建议。
  5. **哑巴设备收编与交付报告**：对红外老空调/电视/风扇，引导 BroadLink/ESP32 红外网关学习按键或选品牌码库，学习后注册为 HA 实体；凝视老面板 OCR 读当前温度，捏合调温后再看面板确认数字变化形成闭环；最后导出家庭设备台账（型号/协议/位置/保修）与给家人的图文使用说明；私有台账只存本地或私有笔记目录，不进公开仓库。
- **为什么 PICO 上缺**：入网是智能家居「第一公里」最痛的环节——配对步骤抽象、复位孔难找、状态灯含义不明、失败无反馈；开关与灯具的对应全靠记忆；红外老设备永远进不了 HA。XR 的透视 + 相机 + 深度 + 锚点能把引导、验证、绑定做成闭环；这是手机 App（只能拍二维码、看不到真实空间关系）和纯 2D 向导都做不到的。
- **眼手输入怎么做**：扫码自动完成后，用户只需凝视确认光圈位置、捏合「下一步/我按了」；回路测绘中用语音或大按钮标记操作；回路图节点凝视看详情、捏合修正错误映射；手动输入配对码走大键栏 + 物理键盘；手柄等价；相机权限被拒或光照不足时降级为纯手动步骤向导，不卡死。
- **可复用的开源/CC0 素材**：ZXing（Apache-2.0）；OpenCV（Apache-2.0）与 AprilTag（BSD-2）做标记/灯态检测；PICO SpatialML/LiteRT 跑 OCR/检测（模型许可逐个核验）；NetSight（MIT）发现/matter/miIO/HA 适配器与 anchors；图标用 Lucide/Phosphor 的 qr-code/scan/switch/plug/wrench/lightbulb；步骤图标可用 Kenney `game-icons`/`ui-pack`（CC0）；扫描/成功音用 Freesound cyberpunk-ui 扫描音与 gentle-notification 成就音（CC0）；复位孔/设备示意模型用 Blender 无头脚本自建并放仓库 `tools/blender/`。
- **工期**：**M**。切片约 8–12 人日；真实 Matter 入网、红外学习、OCR 全型号约 4–6 周且依赖硬件。
- **12-19 前能否 MVP**：**能（切片）**：QR/手输码 + HA 实体绑定 + 锚点钉位 + 3 路开关映射（真实 HA 灯或模拟状态）+ 分步引导壳与回路图；Matter 真实配网与红外学习列为二期/硬件依赖。**相机通路是共同风险闸门**：沿用 NET_SIGHT_DIRECTION 的 Day 3 判定——Camera2/OpenXR camera/SpatialML 三选一若全失败，切片降级为「手动引导 + HA 状态验证 + 锚点」，仍可演示。
- **联动与边界**：产出的锚点/台账是 HaloHome/CamWall/CinemaDeck 的公共底座（GeoBind 注册表思想的产品化）；与 GhostHand（ADB 收编安卓设备）互补；不自研协议栈；建议新仓 `homeonboard-xr` 或作为 NetSight 的「交付模式」。
- **主要风险**：头显相机帧通路与透视相机可用性（已在 NetSight 方向备忘录中列为硬闸门）；Matter 需 Thread 边界路由器/配网硬件；灯态视觉检测受光照/反光影响（以 HA 状态为主、视觉为辅）；扫码距离与二维码反光；强电开关测绘只做状态映射、不引导拆改线路（安全提示）。

### 点子 8｜声网 SoundMesh（`soundmesh`）—— 多房间音频的空间编组与拖拽路由

**一句话**：每个音箱、电视和 Mac mini 音频输出都是钉在真实位置的声音节点；把正在播放的声音胶囊从客厅音箱捏起拖到卧室，音乐就跟着穿过墙；分组、同步、音量在空间里一眼操作。

- **对标**：Sonos App（多房间音频标杆）、Apple AirPlay 2 分组、Chromecast/Cast 分组、Alexa 多房间音乐、HA `media_player` 与 Music Assistant（开源音乐服务器）、Roon、Logitech Media Server；IoT 轮 EarHouse/SoundSight 侧重「听见设备声音并定位声源」，与本案的「控制音乐路由」不同。
- **核心功能（5 条）**：
  1. **音频节点发现**：经 NetSight 适配器发现 AirPlay、Chromecast/Cast 组、webOS/Tizen 电视音频、HA media_player、Music Assistant、局域网 Mac mini 的音频输出（macOS Host 能力扩展枚举音频设备）、经 HA 接入的蓝牙音箱；每节点锚在真实房间位置，显示当前曲目、音量、所属组。
  2. **空间拖拽路由**：Now Playing 声音胶囊（封面 + 曲名 + 进度）可被捏起，沿发光曲线拖向任一节点/房间，松手切换输出（AirPlay/Cast/HA 服务调用）；拖拽过程中目标节点高亮、路径粒子流动；支持把胶囊拖到多个节点实现临时多播。
  3. **分组与同步**：凝视多选节点 + 捏合建组（「全屋」「晚餐区」「睡前」），组内统一音量或独立微调；显示协议层同步状态；场景预设一键编组并从 MediaNest/Music Assistant 队列开始播放。
  4. **空间 Now Playing 台**：凝视节点展开播放窗：封面、进度条、上一首/播放暂停/下一首、音量大转盘、队列；封面来自用户媒体服务（Coil 缓存）；与 MediaNest 选曲、HomeVoice 语音点歌打通。
  5. **反馈与无障碍**：操作确认音按节点方位做空间音频 cue；为听障用户提供「哪个房间在放什么」的曲目/歌词字幕卡（复用 HoloVoice 字幕渲染）；每节点静音/solo 大按钮；与 HoloVoice 麦克风守护协商音频焦点，避免录音与播放互相抢占。
- **为什么 PICO 上缺**：多房间音频在手机 App 里是设备列表 + 勾选分组，「把音乐从客厅挪到卧室」没有空间直觉；Sonos/AirPlay 的分组抽象且跨生态不通；MR 锚点让音箱位置与声音节点重合，拖拽路由是 XR 独有的、一秒懂的交互；PICO 上没有多房间音频控制台。
- **眼手输入怎么做**：凝视节点出状态卡；手部追踪下捏起胶囊拖拽（无手追时用凝视+射线拖拽：凝视胶囊捏合抓起、头部/射线移动、再捏合放下）；音量转盘凝视+捏合；建组用凝视多选；全部热区 ≥60dp；手柄/键盘等价；无手柄完成路由全流程。
- **可复用的开源/CC0 素材**：NetSight（MIT）AirPlay/CastV2 适配器；HA media_player 与 Music Assistant API（Music Assistant 开源，许可证以其仓库为准，仅对接）；Media3/Coil（Apache-2.0）；图标 Lucide/Phosphor 的 speaker/volume/music/radio；音效 Kenney `music-jingles`/`ui-audio`（CC0）；拖拽曲线与粒子自研 shader；可选 Poly Haven/Quaternius 的音箱/家具 CC0 模型。
- **工期**：**S**（切片约 4–7 人日）到 **M**。
- **12-19 前能否 MVP**：**能**：3–4 个节点（2 个真实 Cast/AirPlay 或 HA media_player + 1–2 个模拟）、拖拽路由、音量、Now Playing、一个分组；多组同步细节与歌词列二期。这是全表工期最短、复用最直接的案子之一。
- **联动与边界**：可作为 HaloHome 的音频模块或独立 `soundmesh-xr`；选曲接 MediaNest，语音点歌接 HomeVoice；不做音频传输/编解码（用 AirPlay/Cast/Music Assistant）；与 EarHouse 方向互补。
- **主要风险**：第三方桥对 AirPlay 的兼容性（优先 Cast/HA/MA 抽象，AirPlay 作为增强）；头显 Android 音频路由与麦克风/其他 App 冲突；多节点同步延迟由协议保证但需实测；射线拖拽在无手部追踪时的手感要调。

### 点子 9｜能流河 EnergyRiver（`energyriver`）—— 家庭能源空间能流图与待机审计

**一句话**：从配电箱到每盏灯、每台电器的功率变成沿墙流淌的光河，深夜的暗红细流当场指认偷电的待机设备；看一眼表 OCR 抄表，捏合给智能插座断电，电费与碳排按月回溯。

- **对标**：HA Energy 仪表盘、Sense 家庭能源监测（商业 AI 电器识别）、Emporia Vue、Shelly/智能插座能耗、ESPHome + PZEM 电表、电网电费账单；IoT 轮候选 CurrentRivers 是本案前身，本轮独立成案并收窄到 12-19 可交付切片。
- **核心功能（5 条）**：
  1. **多源能耗模型**：接入 HA Energy（电网/光伏/电池实体）、智能插座与开关功率（Shelly/Tuya/米家经 HA）、ESPHome/PZEM 电表；端侧 OCR 读机械/数码表（LiteRT + 开源 OCR，许可核验）或手动录入读数；桥端聚合为「回路/设备 → 实时 W / 累计 kWh / 估算电费」。
  2. **空间能流河**：以户型或配电箱为起点，功率渲染为沿标定墙/地板路径流动的粒子光河——流量映射功率，颜色区分电网冷蓝、光伏暖金、电池青绿、待机暗红；路径明确标注「示意拓扑」（非真实布线）；凝视任一河段/设备出数值卡（实时 W、今日 kWh、估算电费）。
  3. **待机审计与异常时间线**：夜间低功率暗红河段脉冲，列出持续待机超阈值设备（游戏机、机顶盒、充电器）；功率突变事件入时间线；设备/房间能耗排行瓦片（日/周/月切换）与同比。
  4. **眼手节能动作**：凝视待机设备卡 → 捏合「断电」（智能插座/HA switch，Hold-to-Breach + 读回功率归零）；生成定时断电自动化草稿（「工作日 0 点关娱乐插座」→ HA automation，确认后写入）；电费预算与碳排目标进度环。
  5. **账单与报告**：用户自填电价阶梯/峰谷模板，生成月电费估算与同比；光伏/电池用户显示自发自用比例（有数据时）；能流图与审计报告可经 GazeDrop 投手机/Mac 或存 SpatialFiles。
- **为什么 PICO 上缺**：能源监控全是 2D 图表与桑基图，功率的「流动」与房屋空间布线脱钩；Sense 类依赖云与专用硬件；HA Energy 数据完整但可视化是列表；MR 把抽象功率变成沿真实墙体的河流，是本批第一帧奇观最强的数据可视化之一，且「指认待机偷电→捏合断电」有完整真实闭环。
- **眼手输入怎么做**：凝视河段/节点停留出数值卡；捏合拖动底部时间轴回放一天能流；排行瓦片凝视切换维度；断电大按钮 + 凝视确认环；手柄/键盘等价；无手柄可用。图表与粒子遵循 dataviz 规范（冷白玻璃底、语义色、对比度与色盲友好）。
- **可复用的开源/CC0 素材**：HA Energy/传感器 API；ESPHome/Shelly 公开 API；Compose Canvas 自研粒子流与图表（或 Vico Apache-2.0）；OCR 用 LiteRT + 开源模型（许可逐个核验，不引入 copyleft 权重）；图标 Lucide/Phosphor 的 zap/plug/battery/solar/gauge；CC0 提示音；河流 shader 自研；户型底图可用 Kenney `city-kit-suburban`（CC0）或用户自扫 Spatial Mesh。
- **工期**：**S–M**。切片约 5–8 人日；OCR 抄表、账单、光伏分析约 3 周。
- **12-19 前能否 MVP**：**能**：HA Energy + 3–5 个智能插座实体（真实或模拟）+ 能流河 + 数值卡 + 排行 + 一个断电剧本 + 日时间轴；电表 OCR/电价账单/碳排列二期。
- **联动与边界**：控制动作与审计闸门复用 HaloHome/NetSight 安全体系；与 IoT 轮 AirShape（温湿度/CO2 体积场）同属「家庭物理量空间可视化」系列但不重复；强电安装不提供指导，界面与文档明确「配电箱/接线由专业人员操作」。建议新仓 `energyriver-xr` 或 HaloHome 能源模块。
- **主要风险**：多数家庭没有回路级计量（MVP 数据前提是智能插座 + HA Energy，演示用模拟数据并标注）；能流路径是示意而非真实布线（必须显式标注，防止误导）；OCR 准确率；断电动作影响家人设备（闸门 + 可恢复）。

### 点子 10｜时光回廊 TimeVault（`timevault`）—— 多路摄像头与家居事件的空间时间机器

**一句话**：把一天里所有摄像头录像、门磁门锁、HA 事件和语音指令铺成一条可穿行的空间时间轴；捏合拖动时间，多路画面与事件同步回放，「快递谁拿的、几点开的门、猫什么时候上的桌」几分钟查清。

- **对标**：Frigate 事件与 clip 回放、Nest Aware/Ring 历史、Apple Home 安全录像、Synology Surveillance Station 回放、专业 VMS 时间轴；IoT 轮 Top7 Braindance 是本案深度前身（多路摄像头 + HA 事件的空间时间机器），本轮按锦标赛格式压缩并给出 12-19 可交付切片。
- **核心功能（5 条）**：
  1. **统一事件时间轴**：聚合 Frigate 事件/clip、ONVIF 录像、go2rtc 快照、HA 历史（门磁/门锁/移动/温湿度/自动化）与 CamWall 值班事件；统一时间戳事件流；空间底部一条可捏合拖动的 24h 时间轴，支持小时/分钟/秒缩放，事件以图标标记（人/车/门/锁/移动）。
  2. **同步多路回放**：选定时刻，相关摄像头瓦片同步播放历史片段（MVP 用 Frigate clip 文件/快照序列/MJPEG 回放，避免 ONVIF replay 协议碎片化）；凝视事件点弹出缩略图、时间、机位与标签；播放/暂停/倍速。
  3. **空间场景重现**：Full Space 中按 CamWall 同一锚点台账把当时画面/事件卡放回对应机位；拖动时间时各机位同步；可凝视放大某一路「走进事件」（如门口）。
  4. **本地 AI 检索（二期）**：复用仓内 [`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 的端侧模型栈与 Frigate 物体标签，做「找快递/找狗/找穿红衣的人」自然语言检索，结果在时间轴高亮；MVP 只做标签/类型过滤。
  5. **证据导出**：选中片段 + 事件链生成带时间戳的回放包（视频片段/截图/事件列表），经 GazeDrop 投手机/Mac 或存 SpatialFiles；导出可选模糊无关画面；用于找物、家庭安全或与物业沟通，访问与导出进审计。
- **为什么 PICO 上缺**：NVR 回放是单路时间轴，跨摄像头与传感器的事件对账要在 Frigate/HA/门锁 App 间切换；VR 空间时间轴 + 多机位同步把「还原昨天」变成可穿行的推理过程，时间轴捏合与空间锚点是 2D VMS 做不到的；PICO 上无此类产品。
- **眼手输入怎么做**：捏合拖动时间轴（手部或射线）；凝视事件点停留出卡；捏合框选片段区间；凝视瓦片放大；播放控制大按钮；搜索用键盘/语音；手柄等价；无手柄可用。
- **可复用的开源/CC0 素材**：CamWall/NetSight 的流、锚点、事件组件（同仓复用）；Frigate API（MIT）、HA 历史 API；Media3 回放；时间轴 Compose Canvas 自研；端侧检索二期用 LiteRT/sherpa 生态；图标 Lucide/Phosphor 的 history/clock/video/search；时间转场音用 Freesound `cyberpunk-ui/856168` 全息 whoosh（CC0）；无 3D 资产。
- **工期**：**M–L**。切片约 10–15 人日（时间轴 + 事件列表 + 单/双路 clip 回放 + 导出）；多机位空间同步与自然语言检索 L（4–8 周）。
- **12-19 前能否 MVP**：**部分能**：时间轴 + 事件列表（真实 Frigate/HA 或模拟）+ 单/双路片段回放 + 区间导出可在窗口内出演示；空间多机位同步重现与 AI 检索列赛后。若 CamWall 先行，TimeVault 最合理的落地方式是作为 CamWall SPEC 的 Timeline 模式（P1），不单独占一份 SPEC。
- **联动与边界**：与 CamWall 是「实时墙/回溯机」一对，共享底座；事件源与 HaloHome 告警同源；导出走 GazeDrop/SpatialFiles；不做云录像与多用户权限体系（本地优先）。
- **主要风险**：录像回放协议碎片化（MVP 依赖 Frigate clip/文件路径）；录像敏感数据的隐私与访问审计；多源时钟同步；M–L 工期使 E 维保守，参赛以「时间轴 + 双路回放」切片讲故事即可。

---

## 3. 给 judge 的排序与去重提示

1. **12-19 确定性梯队（F/E/L 三高，建议优先给 SPEC）**：
   - `soundmesh`（S，NetSight 已有 Cast/AirPlay 适配器，头显端是标准面板+拖拽）；
   - `energyriver` 切片（S–M，HA API + Canvas 粒子，无硬件依赖也能用模拟数据演示）；
   - `labwall`（S–M，NetSight macOS 采样与配对/审计是真代码且有真机证据，最贴合用户多 Mac mini 环境，dogfooding 即演示）；
   - `cinemadeck`（S–M，场景编排 + 安全闸门是 NetSight 既有模式的直接产品化，6 步闭环演示最稳）；
   - `halohome` 切片（M 壳 + S 切片，HA 生态最大众、最能代表本泳道）；
   - `homeonboard` 切片（S–M，扫码+绑定+映射，相机通路有 Day3 降级闸门）。
   这六个的共同特点：核心链路在仓内 MIT 仓库或公开协议上已存在，头显端是 Spatial Compose 面板/玻璃控件，14 天内可出「真实或高保真模拟 + 眼手闭环 + 60 秒脚本」。
2. **旗舰叙事候选（X/P 上限最高）**：
   - `halohome`：家庭自托管在 PICO 上的「总入口」，七维中 D/G/X/P 都高，且是其余五个家居案的面板壳；若 tournament 只选 8 份 SPEC，建议 HaloHome 拿一份完整 SPEC，并把 CinemaDeck/SoundMesh/EnergyRiver 写成它的模块章节或独立薄 SPEC。
   - `camwall`：第一帧视觉冲击最强（环绕视频墙 + 事件红光 + 方位音），复用 NetSight 流栈最直接；建议与 `timevault` 合并为一份 `camwall-SPEC`（Live 墙 + Timeline 回溯双模式），避免两个摄像头案分散票数。
   - `labwall`：与用户真实家庭实验室和本次工作流的多机扇出同构，「多台 Mac mini 舰队 + 服务家庭影响」是其他泳道（dev-tools 的 LogRiver/AgentDeck 面向开发流程）不覆盖的独特位置，开源社区（homelab 群体）传播力强。
   - `homevoice`：「凝视消歧 + 离线语音 + 空间回执」是眼手/语音多模态的差异化王牌，但 ASR 真机准确率是唯一不确定项，建议以可编辑转写兜底切片参赛。
3. **第二波/模块候选**：`medianest`（M，价值扎实但与 SpatialFiles/OpenStereo/Moon 的边界需要在 SPEC 里讲清，否则易被判定为播放器重复）、`timevault`（并入 CamWall）、`homeonboard`（可作为 NetSight/HaloHome 的交付模式章节）。
4. **建议的公共底座先行项**：把 NetSight 的 `/api/v1/anchors` 升级为通用「物理锚点 ↔ 协议实体 ↔ 房间」注册表（IoT 轮 GeoBind 主张），并统一配对码、scope、Hold-to-Breach、JSONL 审计、脱敏与 CREDITS 五件套；HaloHome/CamWall/CinemaDeck/HomeOnboard/EnergyRiver 全部依赖它。若 judge 合并立项，建议「注册表 + HaloHome 面板」一份 SPEC，垂直前台各自薄客户端。
5. **跨泳道去重边界（请 judge 合并时保留差异化内核）**：
   - `labwall` ↔ dev-tools 泳道 `logriver`/`agentdeck`/`ciorbit`：家庭基础设施服务与 Mac 舰队健康 vs 开发日志/Agent 会话/CI；共享日志组件与告警层，不合并产品；LabWall 深终端跳 SpatialTerm。
   - `medianest` ↔ media 泳道（创作/转换/拍摄侧，OpenStereo 已覆盖播放）与已立项 SpatialFiles（文件柜）、OpenStereo（立体播放）：MediaNest 只占「元数据库 + 海报发现 + 队列 + 放映交接」。
   - `homevoice` ↔ ai-native 泳道的 Agent 工作台/屏幕理解/通用语音助手与 HoloVoice（会议字幕）：本案限定家居意图域与 HA/Matter 执行。
   - `cinemadeck`/`soundmesh` ↔ social 泳道的异地同看：本批是本地设备控制与本地音频路由，不含多人同看。
   - 与 IoT 轮十详案的关系：本文件是锦标赛格式的再发散，`camwall`/`timevault`/`homeonboard`/`energyriver` 分别是 LensWard/Braindance/Gaze Enlist+SwitchMapper/CurrentRivers 的可 MVP 切片化重述；若总评审已有 IoT 轮结论，可直接按本文件的 12-19 切片排期，不必重新调研。
   - 全部 10 案均不重复 19 个已做应用与 NetSight/HoloVoice/GazeDrop/Persona/OpenLark/Buffin 的既有能力；NetSight 已占「网络与设备大屏」，本批不做网络扫描拓扑产品。
6. **统一合规与质量口径**：10 个产品名均为原创代号，上架文案前过 `docs/IP_RENAME_MAP.md`；公开文档与商店素材不含本机绝对路径、真实姓名、局域网地址、机器名、序列号、令牌；素材只用素材库已登记许可（CC0/MIT/ISC/Apache-2.0/OFL）并在 CREDITS 留痕；眼手为默认一等输入，手柄/键盘为等价或增强通道；视觉统一纯白液态玻璃（冷白半透明、渐变反光边、同心圆角、无黑边无近黑填充）、中文优先、行首不用标点、标签不半截不重复；每个 App 必须有首次引导、空状态、错误态、触觉与空间音频反馈、60×60dp 以上热区；写操作统一白名单 + 审计 + Hold-to-Breach + 执行后读回；演示优先用模拟靶场/容器服务/公开流，不在评审现场触碰家人真实设备。

---

## 4. 关键依据、可复用件与许可

**仓内文档（相对仓库根）**

- [`docs/research/claude-brainstorm/iot-hack.md`](../research/claude-brainstorm/iot-hack.md)：同领域上一轮 25 候选融合排序与 Top10 详案，含协议栈、端口、安全模型与组合路线；本批的边界判断主要依据它。
- [`docs/handoff/NET_SIGHT_DIRECTION.md`](../handoff/NET_SIGHT_DIRECTION.md)：NetSight 代码事实核查（适配器/发现引擎/锚点/电脑面板真机证据）与路线 C 的 Day 3 相机通路闸门。
- [`docs/handoff/MATURE_APPS_CATALOG.md`](../handoff/MATURE_APPS_CATALOG.md)：Jellyfin Android v2.7.3、Kodi 21.3、VLC、Moon/4XVR/DeoVR、Tailscale、Termux 等在 B3110/OS 6.3 的安装与兼容台账。
- [`docs/clones/RANKING.md`](../clones/RANKING.md)：七维加权评分模型与既有克隆排序。
- [`docs/design/GLASS_DESIGN_SYSTEM.md`](../design/GLASS_DESIGN_SYSTEM.md)：纯白液态玻璃设计 token。
- [`docs/CONTEST_LEDGER.md`](../CONTEST_LEDGER.md)：PICO Space Program 中国区 2026-12-19 09:00 CST 截止与倒排计划。
- [`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)：端侧模型与离线栈清单（TimeVault 二期检索、HomeVoice ASR）。
- [`docs/IP_RENAME_MAP.md`](../IP_RENAME_MAP.md)：第三方 IP/商标口径。

**自有开源底座（本次已核 LICENSE，均为 MIT）**

| 仓库 | 许可 | 本批复用点 |
| --- | --- | --- |
| `Boulea7/netsight-mr` | MIT（LICENSE 已核） | 五引擎发现、ONVIF/RTSP/HLS/WHEP/MJPEG、HA/Matter/miIO/Cast/AirPlay/webOS/Tizen 适配器、anchors、配对/scope/Hold-to-Breach/审计、macOS Host 遥测 |
| `Boulea7/holovoice-xr` | MIT（LICENSE 已核） | 前台麦克风守护、sherpa-onnx ASR/VAD、CAM++ 声纹、字幕 WS、空间音频 cue |
| `Boulea7/gazedrop-xr` | MIT（LICENSE 已核） | 凝视投递与 `gazedrop://beam` 深链，报告/片段/截图外发闭环 |
| `Boulea7/pico-space-pro-kit` | MIT（LICENSE 已核） | `spacepro` CLI/MCP、ADB/cast、无线桥、脱敏与审计约定、侧载预检 |

**外部开源项目与协议（仅对接 API/协议或作积木，许可证以各仓库当前 LICENSE 为准，引入前逐个核验并保留 NOTICE）**

- 家居与媒体：Home Assistant（Apache-2.0，WebSocket/REST）、Jellyfin（服务器 GPL-2.0，只对接 API 不引客户端）、Emby/Plex（专有协议对接）、Frigate（MIT）、go2rtc（MIT）、Music Assistant（开源，许可以仓库为准）、Kodi JSON-RPC、Matter、Zigbee2MQTT/ZHA、miIO/python-miio、Valetudo。
- 流媒体与播放：Media3/ExoPlayer（Apache-2.0）、Coil（Apache-2.0）、OkHttp/Ktor（Apache-2.0）、kotlinx.serialization/Room（Apache-2.0）、WebRTC/WHEP、RTSP/ONVIF、HLS/MJPEG、CastV2/AirPlay。
- 输入与智能：sherpa-onnx（Apache-2.0）、openWakeWord（Apache-2.0）、Piper（MIT 系，模型许可另核）、ZXing（Apache-2.0）、OpenCV（Apache-2.0）、AprilTag（BSD-2）、PICO SpatialML/LiteRT（平台依赖，不随仓再分发）。
- 影院协议：PJLink、Epson ESC/VP21、Denon/Marantz HEOS HTTP、Yamaha MusicCast、Onkyo eISCP（均为公开/逆向文档化协议，MVP 只实现 1–2 个）。

**本机素材库 `pico-asset-library`（CATALOG.md 已逐包登记许可，使用时按各包 LICENSE_NOTES 在 CREDITS 留痕）**

- 图标四套共 47,659 SVG：Lucide（ISC，2,494）、Phosphor（MIT，9,072）、Tabler（MIT，12,423）、Material Symbols（Apache-2.0，23,670）——家居/摄像头/影院/能源/音频类图标覆盖充足。
- 字体六族 SIL OFL：Noto Sans SC（中文优先）、Inter、JetBrains Mono、Noto Serif SC、Orbitron、Rajdhani。
- Kenney 31 包与 Quaternius 24 包全部 CC0：本批可能用到 `ui-pack`/`ui-pack-sci-fi`/`game-icons`/`game-icons-expansion`/`ui-audio`/`interface-sounds`/`music-jingles`（UI 图标与音效）、`city-kit-suburban`/`building-kit`（户型缩略）、`modular-sci-fi-megakit`/`ultimate-modular-scifi-glb`（机房微缩二期）。
- Poly Haven 264 条 CC0（HDRI/PBR/模型，含室内 HDRI 与 WoodenChair/ArmChair/desk_lamp 等家具灯具模型）、ambientCG 材质 CC0。
- audio 目录 218 条记录中 175 个 CC0 文件：`freesound/cyberpunk-ui/`（菜单/扫描/全息 whoosh/故障通知）、`freesound/gentle-notification/`（轻铃/成就音）、`freesound/cute-sfx/`、Kenney 音效包；CC-BY 文件（如个别 Freesound/OGA 署名组）本批不选用或按要求署名。

**未验证项（交 judge 与 SPEC 阶段核实，本文不把推测写成事实）**

1. 本轮 WebSearch 共享预算用尽，未复核 2026-12-05 当日各对标产品（HA VR 客户端、摄像头墙、影院遥控、Jellyfin/Plex 的 XR 现状）的最新版本、价格与商店条目；结论以仓内 2026-12-04 调研为底座。
2. 10 案均为选题文档，未做真机验证；CamWall 多路解码、HomeVoice 中文 ASR 词错率、HomeOnboard 相机通路、HaloHome HA WS 保活是四个需要 Day 1–3 消险的技术点，文中已给降级路径。
3. 外部开源库的许可证与星标未在本次逐个 API 复核；自有四个底座仓库的 MIT 许可已于写稿时本地核验。
4. 任务环境中的真实局域网服务清单、设备型号与数量未知，所有「真实链路」演示在立项后需按实际环境对账；文档本身不含任何私有环境信息。
