# 沟通与社交领域头脑风暴：飞书会议与投屏、实时字幕翻译、看一眼传文件、Agent 上下文共享（三体人意念通信）与同空间协作的 PICO Space Pro 机会清单

> 领域：**沟通与社交 —— 飞书会议与投屏、实时字幕与翻译、看一眼传文件、Agent 上下文共享、同空间协作**
> 目标设备：**PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体；眼手交互为主，手柄与腰带配件）**
> 成文日期：2026-12-04
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit`、`Boulea7/holovoice-xr`、`Boulea7/gazedrop-xr`、`Boulea7/netsight-mr`）、OpenLark / `olk` 本地飞书客户端的公开工具契约、PICO 官方公开开发者文档与各协议/开源项目的公开资料；不含任何个人信息、内网地址、设备序列号或凭据。
> 评分来源：24 个候选经多类角色（天天开会的互联网打工人、苹果 visionOS 设计师、PICO 系统工程师、B 站科技区 UP 主、独立游戏开发者、开源项目维护者、硬核极客、大学生与教师、主播/虚拟主播、VR 健身爱好者、玩梗 Z 世代、PICO 开发者大赛评委、安全研究员等）加权评审后的融合排序。

---

## 0. 领域洞察：沟通的下一次迁移，是把「信息流」重新放回「人和房间」里

**沟通工具的发展史，是一部不断把「在场感」压缩成「信息流」的历史**：面对面 → 电话（只剩声音）→ 即时消息（只剩文字）→ 视频会议（把人压成九宫格瓦片）→ 协作文档（把讨论压成评论流）。每一次迁移都换来了规模与异步自由，但也丢掉了三样东西：

1. **空间语法丢失**。真实会议里，谁坐在主位、谁和谁对视、谁开口时所有人自然转向他、白板上的圈注落在哪根线旁边——这些「谁在对谁说话、哪句话重要」的信息全部被九宫格抹平。飞书会议的画廊视图里，一个被点名的人、一个正在皱眉的人、一个共享屏幕上的关键区域，视觉权重完全相同。
2. **语言与设备的门槛固化**。字幕软件要 IT 安装、要授权麦克风、要联网订阅；跨国同传是高端会议才有的预算；会议室主机、MDM 锁死的办公本、传统会议盒子、显微镜相机这些「源设备」与 XR 之间没有物理入口；听障与嘈杂场景的字幕供给长期碎片化。
3. **上下文在应用之间断裂**。会议 → 妙记 → 文档 → 群聊 → 代码仓库 → 个人 Agent，各有各的 ID 与权限。散会即失忆：三千字纪要里找不到「拍板那一秒」，Agent 不知道会上定了什么，人要反复复制粘贴。所谓「三体人意念通信」，真正可工程化的形态不是读心，而是**经配对码、同意环与撤回键授权的上下文胶囊，在眼手通道里流转**。

PICO Space Pro 恰好是第一个能同时补回这三样东西的消费级设备，而且手里握着一张竞品没有的硬件牌：

- **独占的视频输入杠杆**：官方拓展坞提供 DP / HDMI / 全功能 USB-C 的 `DP_IN0 / DP_IN1` Rx 管线（`spacepro xr dock-status` 可查通道状态，Mac HDMI → 官方坞 HDMI 输入 → 头显 4K30 已实测）；已核验内核 `CONFIG_USB_VIDEO_CLASS=y` 的 MS2130 UVC 采集棒（USB3 YUY2 1080p60）是扎实兜底，插拔顺序、PD 供电、HDCP、插头方向等坑已固化在 `docs/PLAYSTATION_AND_BEYOND_VISION.md`。**Apple Vision Pro 没有任何视频输入口**——这是本领域最硬的对比叙事。
- **把人放回房间的感知与交互**：彩色透视（VST）、IMX611 dToF 深度、Scene Mesh / Plane、持久 Spatial Anchor / WorldAnchor、OpenXR 眼动（ETAF 约 1ms 注视焦点）与 26 关节裸手追踪；凝视射线可与任意平面、深度网格、屏幕四边形求交，dwell + Pinch 构成统一的「看一眼、捏一下」语言。
- **断网可用的语言栈**：`holovoice-xr`（`:9488`）已真机验证 ten-vad → SenseVoice/X-ASR（约 480ms）→ CAM++ 192 维声纹分轨 → HY-MT1.5-1.8B 子句翻译，带 speaker_id 与颅骨/胸上方空间锚点的 WS/SSE 字幕流；长会可路由 Mac 上 whisper-large-v3-turbo / Ollama / MLX。SM8850P 端侧约 4.25GB 可用共享内存，可跑 LiteRT-LM / Qwen2.5-3B 级小模型与 ONNX CV。
- **ADB 全开的 Android 16 社交生态**：`offline sideload` 带 16KB ELF 预检，可侧载官方飞书/微信/QQ/小红书/抖音/Telegram APK（国行 GMS-free 不影响飞书）；`NotificationListenerService` 经 ADB 授权即可捕获全 App 通知与 RemoteInput；`xr app-function`（294 个 App Functions）、`xr interact`、`uiautomator dump` 构成自动化兜底。
- **现成开源资产把想法压缩成胶水**：
  - `pico-space-pro-kit`（v0.3.0）：静态 Go CLI `spacepro` + 60 余项 MCP 工具（`spacepro_<group>_<subcmd>`，`mcp serve --readonly/--allow-write`）；`xr dock-status / interact / capture-shot / capture-video / scene-inspect / a11y-audit / app-function`；`captions status|speakers|stream|run|enroll` 直连 HoloVoice；`gazedrop status|peers|run|send|tunnel`（`:9499`）；`netdeck`（`:9477`）；`mac audio-guard` 守默认麦；`system audio-doctor / phantom-fix` 保长会后台；`offline tunnel --profile all|openlark|persona|buffin|netsight|holovoice|gazedrop` 打通 Agent 链路。
  - `gazedrop-xr`：凝视锁定的文件/上下文胶囊投递，mDNS + 6 位配对 + WS/TLS + SHA-256 + 24 小时收件箱/回执，`gazedrop://beam` 深链——本领域所有「看一眼传」的公共协议底座。
  - `netsight-mr` 的 netdeck-bridge：mDNS `_netsight._tcp`、配对/scope/anchors/actions/审计框架，可同构复制出 `boardd`、`dockportald` 等领域守护。
  - OpenLark / `olk`：`list_meetings → read_minutes（说话人分段+时间戳）→ get_meeting_insights → get_inbox / search_messages / read_document` 只读链完整；`reply_to_message` 与 `write_api` 是仅有的两个写状态工具，强制 dry-run + 用户显式授权 + 审计。
  - Persona / Buffin：本机 AI Agent 会话的空间客户端，经 spacepro MCP 与 `offline tunnel --profile persona|buffin` 订阅转写流、关联 worktree/PR/文档。

**因此本领域的排序遵循三条判据**：

- **复用度决定赛期生死**：Top 10 全部能挂在 HoloVoice 字幕栈、OpenLark 飞书链、GazeDrop 投递协议或 kit 的 ADB/桥/MCP 上；3 天内必须能做出「30 分钟无崩溃、可录 60 秒主演示」的垂直切片，克隆音色、多机精确锚定、RTMP 合成推流、Proxy Seat 自动驾驶等高风险子系统一律降级为后置分支。
- **一个动作的奇观决定传播**：一根 HDMI 把锁死办公本变成巨幕会议、只有点名你才眼角递来原句、通知变成按导师在门口锚定的星群、字幕钉在每个人胸前、画一条 sinx 一捏长出 3D 波浪——都是「一眼懂、捏合做、做完能回流」的演示。
- **授权模型决定能否长期用**：飞书写操作统一「dry-run → 显式授权 → 全量 MCP 审计」；通知监听与 ADB 自动化在商店版与开源侧载版之间做能力分级；语音克隆必须配对码同意 + 入会声明；所有会议音视频默认本地处理。

一个贯穿性判断：**`DockPortal`（c7）是硬件独占杠杆与复用度最平衡的王牌，既是独立产品，又是 `Feishu Roundtable`（c1）、`Meeting Strata`（c2）、`PeelBoard`（c10）、`Sofa Co-seat`（c21）共同的视频源层**；`Meeting Sentinel`（c4）是最契合 Agentic Workflow 评审的效率闭环；`Babel Caption Field`（c5）传播上限最高但 MVP 必须砍掉克隆音色；而所有实时会议类点子共享同一个尚未标准化的公共底座——**caption-cast 字幕广播协议 + 空间座位/锚点层 + OpenLark 审批写回门 + 配对同步框架**。

> 与同批文档的分工：`cross-device.md` 覆盖多设备联动、PS5/Switch 串流与直播驾驶舱（Console Atrium、Stream Cockpit、EyeAvatar）；`iot-hack.md` 覆盖 ADB 接管安卓大屏（GhostHand）与设备空间化；`mr-games.md` 覆盖派对/游戏画布（DrawSpace、WallTag、Echo Garden）。本文聚焦沟通社交层，机制交叉处只做挂靠与互引，不重复展开。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、跨圈传播力、评委记忆点 |
| **feasible（3 天可行性）** | 对现有 kit / HoloVoice / GazeDrop / NetSight / OpenLark 栈的复用度、API/SDK 成熟度、硬件依赖、真机验证状态 |
| **value（用户/生态价值）** | 真实人群频次与痛点强度、比赛创新分、开源生态杠杆、付费/上架前景 |

下文 Top 10 按总分降序；每个点子给出评分明细、卖点、用户、眼手体验流程、技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

### Top 10 速览

| 排名 | 标题 | 编号 | 总分 | 挂靠项目 / 新仓 | MVP 一句话 |
| ---: | :--- | :--- | ---: | :--- | :--- |
| 1 | 坞门 DockPortal / HDMI Meeting Lens | c7 | 26.4 | kit 新增 `internal/dockportal` + 新仓 `dockportal-xr`；复用 HoloVoice/OpenLark/GazeDrop | 一根 HDMI/MS2130 把任意会议源灌成贴墙巨幕，端侧双语字幕 + 手势圈注回流飞书 + 归档可检索会议包，源设备零安装 |
| 2 | 会议哨兵 Meeting Sentinel | c4 | 26.2 | HoloVoice + Persona/Buffin + OpenLark + kit MCP；新仓 `meeting-sentinel-xr` | 只在被点名/@我/派活时眼角脉冲递来原句，凝视展开、语音改稿、点头审批后以本人身份回飞书 |
| 3 | 飞书星群 NotifyNebula | c16 | 25.7 | 新仓 `notify-nebula-xr` + kit `internal/notify`；OpenLark/GazeDrop | 侧载微信/飞书等 APK，通知变成按联系人锚定的空间星群，凝视看端侧摘要、捏合 RemoteInput 直回 |
| 4 | 巴别字幕场 Babel Caption Field | c5 | 25.6 | 演进 `holovoice-xr`（caption-cast）+ 新 `babel-companion` 网页 | 一机顶一间同传室：胸上方双语气泡 + 手机/大屏扫码母语大字字幕，飞行模式离线中英互译 |
| 5 | 影子答辩委员会 | c18 | 25.6 | 新仓 `shadow-defense-xr`；HoloVoice + Persona + OpenLark + kit | 三个读过真实论文仓库与飞书文档的 AI 评委，看页 1.5s 弹防守卡、眼神跳过图表被追问，全程录制投递 |
| 6 | 沙发同席 + 同垫 Sofa Co-seat | c21 | 25.5 | kit `gaming`/`cast` + NetSight/GazeDrop/HoloVoice；新仓 `sofa-seat-xr`（健身分支 `same-mat-xr`） | HDMI 主机百寸巨幕 + 异地队友沙发分身与座位字幕，天秀 15 秒高光胶囊一个眼神投给队友 |
| 7 | 飞书圆桌 Feishu Roundtable | c1 | 25.0 | 新仓 `feishu-roundtable-xr` + kit `internal/roundtable`；HoloVoice/OpenLark/DockPortal | 飞书九宫格变真实圆桌：空椅上的等身同事随发言亮灯、双语字幕从胸前浮起，凝视放大、捏合拉屏 |
| 8 | 会议地层 Meeting Strata | c2 | 24.9 | 新仓 `meeting-strata-xr` + kit `internal/strata`；OpenLark/HoloVoice/Persona | 飞书妙记编译成可行走的空间会议档案馆，凝视回放原声、跨会 RAG 发光连线、捏合把待办写回飞书 |
| 9 | 白板共生 PeelBoard | c10 | 24.8 | 新仓 `peelboard-xr` + `peelboard-bridge`(boardd)；GazeDrop/OpenLark | 真白板笔迹数字化矢量化，远程红圈经单应标定精确粘回板面，画一条曲线一捏挤出可绕看的 3D |
| 10 | GazeStage MR 同框场 | c22 | 24.4 | 扩展 `gazedrop-xr`/`netsight-mr` + 新仓 `gazestage-xr`/`fanforge-web`；HoloVoice | 弹幕化成空间纸飞机，粉丝网页道具经凝视审批锚进主播真实房间、跨场次累积成应援长廊 |

> 同分说明：c5 与 c18 同为 25.6，融合排序把 c5 列前（wow 9.5 为全表最高、跨语言社会价值与短视频上限最大），但 c18 feasible 9.0 为全表最高、3 天交付确定性最强；若赛期首要目标是「零风险高质量闭环」，应优先保 c18 切片。

---

## 2. Top 10 点子详案

### Top 1 · 坞门 DockPortal / HDMI Meeting Lens：一根 HDMI 把任何会议源灌进 MR 的零安装增强透镜

**编号 c7 ｜ 总分 26.4/30（wow 8.5 · feasible 8.5 · value 9.4）**

- **一句话卖点**：IT 不给装字幕软件？把会议室飞书 Rooms 主机、MDM 锁死的办公本、传统会议盒子或显微镜相机用一根 HDMI 插进 PICO 拓展坞，十秒得到巨幕会议加端侧双语字幕、同传和可搜索记忆，还能圈注回流飞书；源设备零安装零授权，而 Vision Pro 没有任何视频输入口。
- **目标用户**：被 MDM/IT 锁死电脑的企业员工、会议室与培训室管理员、高校教师与实验教学者（显微镜/实物展台/示波器）、跨软件会议参与者（飞书/腾讯/Zoom/Teams）、独立开发者与开源维护者、B 站科技区 UP 主与 PICO 开发者大赛评委；可延伸企业会议与教育装备付费。

**核心体验流程（眼手交互）**

1. **接线与通道探测**：会议源（Mac/会议盒/显微镜）HDMI 接官方拓展坞 HDMI/DP 输入，或经 MS2130 采集棒直插计算盒 USB-C；运行 `spacepro xr dock-status` 读取 `DP_IN0 / DP_IN1` 通道与分辨率，`spacepro gaming uvc-check` 验证 UVC；按固化文档的顺序接入（先接 PD 供电、确认源端关闭 HDCP、注意插头 180° 翻转方向），头显内出现「源已就绪 4K30 / 1080p60」空间状态卡。
2. **巨幕贴场**：DockPortal 以 Full Space 面板渲染输入纹理；彩色透视下用 dToF + Plane 检测找到墙面/桌面/白板平面，用户凝视平面四角或三个标定锚点、捏合确认，面板按三点单应贴合目标表面，可抓取、缩放、任意摆放并写入 WorldAnchor，重启后回到原位。
3. **音频入字幕**：HDMI/UAC 音频（或源端 Mac CoreAudio 环回经桥送 PCM）进入 HoloVoice `:9488` 管线：ten-vad 门控 → SenseVoice 流式识别 → CAM++ 声纹分轨 → HY-MT 双语翻译，全程断网可用；双语字幕面板锚在巨幕两侧，或按参会座位方向投影到真实方位。
4. **圈注协作层**：Spatial Compose 手势在面板上/周围画 3D 墨迹、贴便签、圈选区域；多台 PICO 经 mDNS + 6 位配对 + WebSocket 同步同一标注层与手部光标（同构复用 gazedropd/netdeck 配对框架），远程者看到带作者颜色的笔迹。
5. **回流飞书**：批注快照（PNG/PDF）加字幕摘要生成飞书消息/文档草稿，经 OpenLark `write_api` 发送——默认 dry-run 预览、用户凝视审批卡 + 捏合显式授权后才发出，全量进 MCP 审计；也可只导出图片/PDF 经 GazeDrop 投递。
6. **归档成会议地层**：Go 守护同步录制 HDMI 视频流并与字幕时间戳对齐，归档为「视频 + SRT/JSON + 批注 + 摘要」的可检索会议包，schema 与 Top 8 Meeting Strata 同构；旗舰延伸是把任意会议软件九宫格当场变成有座次、方位声、跟人字幕的空间会议室（复用 Top 7 席位层）；课堂版把显微镜/展台/示波器画面变成实验台上方的空间标本窗，二十名在场学生与三个远程飞书学生共看共标，老师箭头点细胞核、学生蓝色问号钉画面，课后全部标注与时间戳经 OpenLark 写入实验报告文档和妙记。

**技术方案**

- **视频双路径**：① 官方拓展坞 Rx 管线（DP/HDMI/全功能 USB-C，`DP_IN0/DP_IN1`，4K/HDR10 级），通道探测走 kit 已实现的 `xr dock-status`（ADB 读 dock 状态）；② 兜底 MS2130 UVC（`CONFIG_USB_VIDEO_CLASS=y` + `android.hardware.usb.host` 已核验，USB3 YUY2 1080p60 免驱），PICO 端经 Camera2 / USB Camera 库出帧到 `SurfaceTexture`，MediaCodec 录制。两条路径抽象为同一 `VideoSource` 接口，MVP 以 UVC 路径保证 3 天闭环，dock 纹理直消费作为探测增强（唯一未证环节：第三方 Spatial Compose App 能否直接消费 DP_IN 纹理；若不能，用系统采集/预览面或 UVC 兜底）。
- **空间标定**：OpenXR Plane/Scene + dToF 取目标平面；三点/四点标定求单应矩阵；射线-面板求交做批注坐标映射；WorldAnchor 持久化面板位姿与校准。
- **音频与字幕**：优先让 HoloVoice 的 AudioRecord/Oboe 选择 dock/UAC 输入设备采集 16kHz PCM；若 Android 侧 HDMI 音频不可路由，兜底由源端 Mac 做 CoreAudio 环回（配合 `mac audio-guard`）经 kit 桥推送 PCM 到 HoloVoice；字幕帧复用 `spacepro captions stream` 的 WS 客户端与 `:9488` SSE/WS 协议。
- **录制归档**：Go 守护用 ffmpeg/MediaCodec 同步录视频与音频，字幕帧带 PTS 落 SQLite/JSON；会议包目录结构与 `meeting-strata` 编译器约定一致。
- **协作同步**：Go 桥 `dockportal-bridge` 复刻 gazedropd 的 mDNS 广播（建议 `_dockportal._tcp`）、6 位配对码、X25519/ TLS、WS 操作日志（笔迹增量 + 快照），SHA-256 校验批注包。
- **飞书回流**：OpenLark `write_api`（文档评论/群消息）与 `reply_to_message`，强制 dry-run + 审批；`list_meetings/read_minutes` 关联当前会议。

**MVP 范围（1–3 天）**

- Day 1：`internal/dockportal` 源抽象 + MS2130 UVC 拉流到 Spatial Compose Full Space 面板（Camera2→Texture）；三点标定贴墙/贴桌 + 捏合缩放抓取 + WorldAnchor。
- Day 2：音频接入 HoloVoice 字幕流，巨幕两侧双语文本面板；Go 录制守护产出 mp4 + srt + 时间戳 JSON 的最小会议包。
- Day 3：手势圈选/墨迹/便签 + 批注快照导出 PNG/PDF；OpenLark dry-run 草稿卡（不自动发）；录制 60 秒主演示（HDMI 接锁死办公本 → 巨幕 → 双语字幕 → 圈注 → 审批草稿），跑通 30 分钟无崩溃。多机同步与飞书实发、课堂标本窗后置。

**惊艳点**：一根线把「IT 不让装软件」的锁死办公本、会议室主机、显微镜变成 MR 巨幕加端侧字幕同传，核心链路全部真机验证过；「Vision Pro 没有视频输入口」是科技区最爱的对比打脸叙事，Demo 直观、企业与教育付费路径清晰。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 第三方 App 无法直接消费官方坞 DP_IN 纹理 | MVP 主路径用已验证的 MS2130 UVC（Camera2 出帧扎实）；dock 路径先做 `dock-status` 通道探测与系统预览验证，纹理消费不通则降级 UVC，不阻塞演示 |
| HDCP 黑屏、供电不足、插头方向/热插拔顺序坑 | 文档固化「关 HDCP → PD 供电 → 按序插拔」清单与 `gaming uvc-check` 自检；状态卡实时显示分辨率/格式，失败给分步引导 |
| HDMI 音频在 Android 侧路由不到 HoloVoice | UAC 音频优先；兜底源端 Mac CoreAudio 环回 + kit 桥 PCM；`system audio-doctor` 诊断音频设备 |
| 接入会议盒/办公本涉及企业录屏合规 | 全程本地处理、不上传音视频；对外发送仅批注/摘要且经授权；README 与商店页明确「用户自有/已授权源」，企业版提供部署与审计说明 |
| 多机标注冲突与同步漂移 | 操作日志 + 作者颜色 + 快照对账；标定各自保存、共享层以主机锚点为准；v1 支持 2 台 |
| 批注误发飞书 | 默认 dry-run；凝视审批卡 + 捏合确认；写操作全量审计；测试期只发自建测试群 |

**挂靠项目 / 新仓库名建议**：源管理、录制归档与 MCP 并入 **`pico-space-pro-kit`**（新增 `internal/dockportal` 与 `spacepro dock source|calibrate|record|archive` 命令组、`spacepro_dock_*` MCP 工具，复用 `xr dock-status`、`gaming uvc-check`、`captions`）；PICO 空间端新仓 **`Boulea7/dockportal-xr`**（Spatial Compose，桥端口建议 `:9510`，mDNS `_dockportal._tcp`）；字幕直接复用 **`Boulea7/holovoice-xr`**；飞书回流复用 OpenLark；会议包 schema 与 Top 8 `meeting-strata` 共建。

---

### Top 2 · 会议哨兵 Meeting Sentinel：替你盯会的 Agent 副驾与可附身替身席

**编号 c4 ｜ 总分 26.2/30（wow 8.5 · feasible 8.5 · value 9.2）**

- **一句话卖点**：你围着三个 Agent 的 3D 代码星图追 bug 时，飞书会在环境窗常开；Agent 全程听转写、读你的仓库与飞书上下文，只有有人点名你或派活时，才把那句问题以眼角脉冲箭头加原声递来；你看一眼、说一句、点头，回复就以你的身份进会。
- **目标用户**：天天开会又要写代码的互联网打工人、同时挂多个会的工程师/技术负责人、开源项目维护者、远程团队成员、Agentic Workflow 与 MCP 重度用户、PICO 开发者大赛评委。

**核心体验流程（眼手交互）**

1. **开会与守麦**：Mac 飞书经 PICO 互联虚拟屏开会（共享/画廊/聊天妙记三屏），或 ADB 侧载飞书 Android APK；启动时 `spacepro mac audio-guard` 审计并守住默认麦克风，防止 PICO Connect 抢占；HoloVoice `:9488` 订阅带 speaker_id 的实时转写流，OpenLark 轮询 `list_meetings / read_minutes / get_inbox` 取 @我与实时妙记。
2. **哨兵判定**：Persona/Buffin 订阅转写流，端侧轻量模型 + 姓名/意图词典做 spotting（你的名字、问句句式、@你、分配给你的待办）；命中后经 spacepro MCP 关联当前 worktree、PR 与文档，判断「这件事是否需要你当场回应」。
3. **克制告警**：命中条件时视野边缘出现青色脉冲箭头指向会议窗方向，附一行原句字幕，并空间回放那句原声；手柄/腰带 HyperSense 轻震一下；不抢占主视野、不打断手头的 3D 工作。
4. **凝视接管**：凝视告警约 0.8s，会议窗平滑转为主视野并放大对应发言瓦片；Agent 已基于代码与飞书文档备好 2–3 条不同语气的回复草稿卡（简洁/专业/委婉）。
5. **审批回复**：语音改稿（HoloVoice 离线 ASR 转文字）后，凝视选中草稿 + 捏合或点头进入审批门；经 OpenLark `reply_to_message / write_api` 发出（默认 dry-run、显式授权、全量 MCP 审计），或经 `spacepro xr interact` / ADB 驱动侧载飞书点举手与聊天输入。
6. **眸回与替身席（后置分支）**：gaze dwell 约 1s 命中群消息 → `olk harvest_context / search_messages` 拉话题与历史回复 → LAN Agent 按本人语气起草 → 眼动选择发送/改写/先查资料；同一眼手通道控制静音/举手/共享。Proxy Seat 形态让计算单元别腰带或搁拓展坞 7×24 跑前台服务，Agent 经 ADB/Accessibility 驾驶真实飞书替你进会听记，高危决策推 Persona iPhone/Mac/Watch 审批卡；戴回头显由佩戴接近事件（`mProximityPositive`）唤醒并附身接管正在进行的会议。汗点分支接入 Motion Tracker 腰部+双踝与 Apple Watch 心率，按运动强度设打断阈值：高强度中只放行 @你且需当场承诺的事项。

**技术方案**

- **感知与转写**：复用 HoloVoice 流式 ASR + CAM++ 分轨与 `spacepro captions stream`；告警原声切片来自字幕帧时间戳对应的音频缓冲。
- **命中判定**：v1 用姓名词典 + 正则/句式 + olk @我事件的规则引擎（确定性高、零误报成本）；v2 用端侧 LiteRT-LM / Qwen2.5-3B（约 4.25GB 共享内存预算，沿用 SM8850P 工具链与 SIGILL 修复经验，见 `docs/SM8850P_OFFLINE_BENCHMARKS.md`）做意图/紧急度分类；重推理与草稿生成卸载 Mac Ollama/MLX 上的 Persona。
- **HUD 与交互**：Spatial Compose 常驻边缘告警层（脉冲箭头 + 单行字幕 + 震动）；OpenXR 眼动 dwell 计时（0.8s 接管、1s 展开消息）；HyperSense 手柄/腰带震动 API；空间音频回放走 OpenXR spatial audio。
- **飞书闭环**：OpenLark MCP/CLI 只读链 + `reply_to_message`/`write_api` 审批门；spacepro MCP 暴露 `sentinel.context`（当前 worktree/PR）与 `sentinel.reply`（草稿→审批→发送）。
- **设备与存活**：`mac audio-guard install --prefer-mic` 守麦；头显侧 `system audio-doctor`、`system phantom-fix` 与麦克风守护保长会；Proxy Seat 复用 kit 无线桥/`spacepro-sshd` 与 `offline tunnel --profile persona|buffin`。

**MVP 范围（1–3 天）**

- Day 1：Sentinel HUD 常驻层 + 订阅 HoloVoice 字幕流与 olk `get_inbox/list_meetings`；实现规则命中（本人名字、@我、问号、待办关键词）→ 边缘青色脉冲箭头 + 原句字幕 + 震动 + 原声回放。
- Day 2：凝视 0.8s 平滑展开会议窗与原句；接 Mac Persona/Ollama，基于当前仓库与飞书上下文生成 2–3 条草稿卡；语音改稿接入 HoloVoice ASR。
- Day 3：审批门 + olk `reply_to_message` dry-run → 授权发送（先只发自建测试群）+ JSONL 审计；录制「追 bug 时被点名 → 眼角递句 → 点头回复」60 秒演示。眸回群消息、Proxy Seat 自动驾驶、心率阈值全部后置。

**惊艳点**：「只有点名你才眼角递来原句、点头就以你身份回复」精准戳中开会怕漏事的打工人；Proxy Seat「可附身的替身席」是梗级设定，适合科技区叙事；核心闭环全部由已验证件拼成，赛期风险低。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 命中误报/漏报造成打扰或漏事 | 规则 + 端侧分类双轨；阈值与关键词用户可配；告警分级（提示/强提醒）；提供「本次会议静默」与命中日志回看 |
| 以本人身份发消息的信任与合规风险 | 所有发送必经审批门 + dry-run + 审计；草稿可改；默认只发测试群；支持一键撤回（olk recall）；Agent 不自动承诺 |
| ADB/Accessibility 驾驶飞书脆弱（UI 改版） | 飞书优先走 OpenLark API；ADB 只做举手/静音等简单动作且用 `uiautomator dump` 自适应；Proxy Seat 明确列为实验分支 |
| PICO Connect 抢占默认麦克风导致会议/字幕断流 | `mac audio-guard` 已固化审计与修复（`--fix-pico-settings`）；文档要求开会前跑一次 |
| 长会后台麦克风/进程被系统杀 | audio-doctor + 麦克风守护 + `phantom-fix` 调 `max_phantom_processes`；断线自动重连字幕流并在 HUD 提示 |
| Agent 读取仓库/消息的隐私边界 | 本地优先；MCP 只读默认、写需 `--allow-write`；隧道 profile 隔离；审计日志不含凭据 |

**挂靠项目 / 新仓库名建议**：哨兵 HUD 与审批客户端新仓 **`Boulea7/meeting-sentinel-xr`**（Spatial Compose，建议端口 `:9511`，mDNS `_sentinel._tcp`）；判定与草稿编排做成 **Persona/Buffin 的 sentinel skill**（经 spacepro MCP）；字幕复用 `holovoice-xr`；飞书读写复用 OpenLark；设备操控复用 kit `xr interact`/ADB 与 `mac audio-guard`。

---

### Top 3 · 飞书星群 / 消息星云 NotifyNebula：侧载整个安卓社交生态，通知变成按联系人锚定的空间星群

**编号 c16 ｜ 总分 25.7/30（wow 9.0 · feasible 8.0 · value 8.7）**

- **一句话卖点**：PICO 本质是一台 ADB 全开的 Android 16：侧载你每天在用却等不到 XR 版的微信、QQ、飞书，自研通知服务把所有消息变成绕房间悬浮的星——@我最亮、按联系人钉在习惯方位（导师在门口、宿舍群在书桌），看一眼端侧摘要，捏一下用 RemoteInput 直接回，手机可以扣在桌上。
- **目标用户**：硬核极客/安卓折腾党、大学生与研究生、Z 世代玩梗用户、多 App 消息重度用户、开源维护者、影视与社交内容发烧友；单人即可演示，零同伴门槛。

**核心体验流程（眼手交互）**

1. **侧载与授权**：`spacepro offline sideload` 侧载官方飞书/微信/QQ/小红书/抖音/Telegram APK（自动 16KB ELF 预检与 split APK 处理；PICO OS 6/Android 16 国行 GMS-free 不影响这些国内 App）；安装 NotifyNebula 常驻服务 APK，注册 `NotificationListenerService`，经 `adb shell settings put secure enabled_notification_listeners <pkg>/...` 授权（ADB 授权一次，免 root，量产锁机固件可用）。
2. **星群成形**：通知经本地 WebSocket 送入星云场景，每个会话是一颗星，按未读数、@我、最近活跃排序；用 WorldAnchor 把会话钉在房间习惯方位（导师/老板在门口方向、宿舍群在书桌上方、家人群在沙发旁），重启自动恢复；星的距离与大小编码紧急度，@我与未读用脉动和克制空间音提示，视觉遵守 Cloud Crystal 设计令牌与 spatial-lint 规范。
3. **端侧分级摘要**：端侧 NPU 小模型（LiteRT-LM 或 Qwen2.5-3B，约 4.25GB 预算）对通知做摘要、情绪与优先级分类、群聊压缩聚散；v1 可用规则模板或 Mac Ollama 推理。
4. **凝视处理**：眼动 dwell 展开通知全文与上下文卡片；捏合/扳机优先调用通知的 `RemoteInput` 快捷回复（输入框在空间键盘或 HoloVoice 语音转文字）；复杂消息捏合拉起对应 App 的 PICO OS 空间多窗（2D 漂浮窗环绕真实房间）。
5. **飞书直连与 ADB 配方**：飞书消息不走通知而直接走 OpenLark/olk（`get_inbox / get_conversation_brief / search_messages / reply_to_message`，可审计、需授权）；其他 App 用 ADB 动作配方（deep link `am start` + `input text` + 坐标点击，`uiautomator dump` 解析控件，`xr app-function list|run` 的 open/close_notification 等 294 个 App Functions 兜底）；新增 `spacepro notify list/reply` MCP 工具，让 Claude/Persona/Buffin 读取通知并把回复草稿送入审批队列；HoloVoice Piper TTS 可轻声朗读新消息。
6. **专注与投递**：专注模式下星云退为边缘轨道，仅 @我 的星高亮脉冲；看到的图片一键经 GazeDrop gaze-lock 投给另一台 PICO 或 Mac 伴侣。飞书星群分支把节点绑定飞书会话深链，注视约 1s 展开 olk 预览（`get_conversation_brief / search_messages / read_minutes / get_meeting_insights`），捏合经 ADB 深链拉起官方飞书对应聊天或会议；会议提醒生成空间门锚点，到点注视即入会。幽灵工位分支用 OpenLark 日程/在线状态加通知驱动团队墙：每位同事一个常驻工位（会议中挂实时视频小窗、状态灯与最近消息摘要，深度场景理解让工位贴真实墙面/书架），注视工位 + 捏合触发空间敲门，经 olk 发带 `spacepro xr capture-shot` 空间视角截图的结构化卡片（写操作 dry-run + 一次明确授权）；手贴 3D 便签经 `write_api` 同步为飞书文档评论或群消息；同事 @你或发起会议时对应工位亮起，眼动确认即拉起侧载飞书入会。

**技术方案**

- **通知采集**：Android `NotificationListenerService` + `Notification`/`StatusBarNotification` 解析（App、标题、正文、渠道、`RemoteInput`、actions）；前台服务 + 保活；授权状态经 `settings secure` 与 `dumpsys notification` 自检。
- **空间渲染**：Spatial Compose 星云场景（星点/轨道/脉动 shader）+ WorldAnchor 按联系人持久化方位；眼动 dwell + Pinch 射线选中；空间音频 cue 复用 HoloVoice 音频通道。
- **智能分级**：端侧 LiteRT-LM / Qwen2.5-3B（NPU/QNN 或 CPU）做摘要与情绪；规则引擎兜底；Mac Ollama 可选重推理。
- **自动化与 MCP**：kit 新增 `internal/notify`（通知流 WS 服务端/客户端、回复动作）与 `spacepro notify list|reply`、`spacepro_notify_*` MCP；ADB 配方复用 `internal/adb` 与 `xr app-function`；飞书链路走 OpenLark。
- **生态联动**：GazeDrop `:9499` 投图片/胶囊；HoloVoice TTS 朗读；后台存活复用 `system phantom-fix` 与 audio-doctor 同类保活经验。

**MVP 范围（1–3 天）**

- Day 1：NotifyNebula 监听 APK 捕获 3–5 个 App 通知 → 本地 WS → Spatial Compose 星群（会话星、锚定方位、@我高亮脉动、未读计数）；ADB 授权与开机自检脚本化。
- Day 2：dwell 展开全文 + `RemoteInput` 快捷回复（先支持短信/微信等带 RemoteInput 的通知）+ 捏合拉起 App 空间窗；摘要先用规则/Mac Ollama。
- Day 3：`spacepro notify list/reply` MCP + 飞书走 olk 读会话与草稿审批 + GazeDrop 图片投递；录制「手机扣桌 → 导师星在门口亮 → 看一眼摘要 → 捏合回复」演示。幽灵工位团队墙、多 App uiautomator 配方、端侧 3B 摘要后置。

**惊艳点**：ADB 全开侧载微信抖音小红书、通知变成「导师在门口、宿舍群在书桌」的锚定星群，是对「手机通知殖民注意力」的空间反叛，单人即可拍出完整 demo，最对安卓玩梗区与酷安/贴吧胃口；工具型产品具备商店、付费与开源潜力。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| NotificationListener 被系统杀或授权被重置 | 前台服务 + 电池优化白名单引导 + `phantom-fix` 类调优 + 授权状态自检与一键重授；文档说明 PICO OS 版本差异 |
| 通知含敏感消息，隐私外泄 | 通知数据只在局域网/本机 WS 流转，不上云；MCP 读取需用户配置 App allowlist；日志脱敏 |
| ADB 坐标配方随 App 改版失效 | 通知 API/RemoteInput 优先；`uiautomator dump` 控件树自适应；配方以 App 版本号管理并可热更新 |
| 商店判定通知监听/自动化为敏感能力 | PICO 商店版定位「本机通知聚合 + 快捷回复」，完整 ADB 自动化以开源侧载 APK 分发；README 明示授权与用途 |
| 端侧 3B 模型内存/发热 | v1 规则摘要 + Mac 推理；端侧模型用量化小模型并做开关；遵循 4.25GB 预算与长时热稳定测试 |
| 多 App 通知噪声导致星群混乱 | 聚散算法（同会话/同群压缩）+ 优先级排序 + 专注轨道；用户可隐藏 App 与自定义锚位 |

**挂靠项目 / 新仓库名建议**：空间端 + 通知服务新仓 **`Boulea7/notify-nebula-xr`**（Kotlin 服务 + Spatial Compose，桥端口建议 `:9512`，mDNS `_notifynebula._tcp`）；kit 新增 `internal/notify` 与 `spacepro notify`/MCP；飞书直连复用 OpenLark；图片投递复用 GazeDrop；与 Top 2 Meeting Sentinel 共享飞书深链与审批门、与 Top 7 Roundtable 共享会议门锚点。

---

### Top 4 · 巴别字幕场 Babel Caption Field：一机顶一间同传室，字幕钉在每个人嘴边

**编号 c5 ｜ 总分 25.6/30（wow 9.5 · feasible 7.0 · value 9.1）**

- **一句话卖点**：跨国会议或餐桌只需要一个人戴 PICO：其他戴机者看见双语气泡钉在说话人胸前，所有人手机或大屏扫码即得自己语言的大字字幕；你说中文，系统用克隆的你自己的音色说出英日韩语，整场对话飞行模式离线完成。
- **目标用户**：跨国团队与外企员工、国际会议/学术交流参与者、留学生与跨境家庭、听障人士与无障碍场景、国际课堂教师、B 站科技区头部 UP 主、PICO 大赛评委；社会价值与传播力双高。

**核心体验流程（眼手交互）**

1. **唯一采集源**：以 HoloVoice 已验证栈为唯一音频源——ten-vad → SenseVoice/X-ASR（约 480ms）→ CAM++ 192 维声纹 → HY-MT1.5-1.8B 子句翻译，长会路由 Mac whisper-large-v3-turbo/Ollama/MLX；`holovoice-daemon :9488` 经 mDNS `_holovoice._tcp` + 6 位配对发 WS/SSE 字幕帧（speaker_id、时间戳、颅骨/面部空间锚点、原文/译文）。
2. **四路字幕表面**：① 同网 PICO 用 SpatialAnchorEngine 把气泡锚在说话人胸上方（One-Euro 滤波 + 2cm 死区防抖，颅骨位姿推导偏移）；② 第二台 PICO 经双方对视 3 秒校准共同原点 + 共享 Spatial Anchor 同步同一结界；③ 手机/平板零安装 HTTPS 伴侣页，按接收者语言显示大字字幕并可按住上行 PCM；④ 会议室大屏/笔记本浏览器跑超大字无障碍与双语对照。
3. **透视 OCR 贴回（可选分支）**：Camera2 + SpatialML 端侧 OCR（ONNX 模型经 ADB 推送、GMS-free）识别纸质文档/白板/投屏上的外文，平面检测 + 三点单应标定把译文按原透视贴回。
4. **定向耳语**：凝视某人捏合，可把字幕/语音耳语只路由到他的头显或手机伴侣页。
5. **双向语音闭环（高风险附加）**：ASR → MT → 轻量 VITS/语音转换（CosyVoice/GPT-SoVITS 类，用本人 3–5 分钟干声在 Mac mini/NPU 跑，目标 1–2s 延迟）克隆音色，译文音频写 BlackHole 虚拟声卡供 Mac 飞书麦克风选择，`audio-guard` 防 PICO Connect 改默认麦；头显端经 OpenXR 空间音频按座位 HRTF 播放。音色克隆默认关闭，仅对配对码确认同意者开启，首次入会自动声明使用翻译辅助。
6. **词级交互与归档**：dwell 命中词调 Persona/本地模型给术语解释与多语对照；关联飞书语境时经 OpenLark `search_messages / read_document` 浮相关卡片；捏合钉空间笔记（授权写纪要）；分轨字幕经 OpenLark `write_api` 追加飞书妙记/文档；Android 16 后台麦 Sink 失活由 `system audio-doctor`、麦克风守护与 `phantom-fix` 保证长会不断流。

**技术方案**

- **广播协议**：在 HoloVoice 现有字幕 WS/SSE 帧上扩展 `caption-cast` schema（`v, ts, speaker_id, speaker_label, anchor{pose,chest_offset}, text_zh, text_en, lang, confidence`），mDNS 发现 + 6 位配对 + 可选 TLS；Go 侧 `spacepro captions stream` 已可作为客户端/中继。
- **空间锚定**：复用 HoloVoice 已落地的 speaker 3D anchor / Stage；One-Euro 滤波 + 死区；多机共享锚点用 PICO Spatial Anchor 共享 + 对视校准共同坐标系。
- **伴侣页**：React + 原生 WebSocket/EventSource 的零安装 HTTPS 页面（复用 HoloVoice 手机 QR 伴侣麦思路），大字模式、语言切换、PCM 上行（AudioWorklet）；大屏页用超大字号 + 双语对照 + 高对比无障碍主题。
- **OCR 贴回**：ONNX Runtime / SpatialML 跑 PP-OCR 类模型；OpenCV 平面检测与 `findHomography`；译文纹理按单应投影。
- **克隆语音**：Mac 侧 CosyVoice/GPT-SoVITS + 干声样本；BlackHole 虚拟声卡路由到飞书；延迟与质量作为实验指标，不进 MVP 承诺。
- **术语与写回**：本地术语表 + Ollama；OpenLark 写妙记/文档走审批门。

**MVP 范围（1–3 天）**

- Day 1：caption-cast 广播层（确认/扩展 :9488 帧字段 + mDNS/配对）；PICO 端胸上方双语气泡（直接复用 HoloVoice 现有锚定字幕），跑通中英离线互译。
- Day 2：手机零安装大字伴侣页（HTTPS + WS + 语言切换）+ 会议室大屏超大字页；凝视某说话人过滤/定向字幕。
- Day 3：dwell 术语解释卡（本地词典 + Ollama）+ SRT 导出与 OpenLark dry-run 妙记草稿；录制「飞行模式断网 → 一人戴机 → 手机扫码出母语字幕 → 胸上双语气泡」爆款切片。克隆音色/BlackHole 注入、透视 OCR 贴回、双机共享锚点列为赛后里程碑或实验开关（双机演示可用第二台头显或录屏）。

**惊艳点**：克隆本人音色说日英韩、一机顶一间同传室、扫码即得母语大字字幕、离线飞行模式硬核实锤——技术奇观与跨语言痛点同时拉满，是全案最容易出爆款短视频的一张牌（wow 9.5）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 克隆音色质量/1–2s 延迟/声卡路由复杂，3 天做不好 | MVP 核心不含克隆；先交付字幕/翻译/伴侣页；克隆作为独立 `voice-mirror` 实验仓与明确同意门 |
| 多机精确锚定需第二台头显且校准繁琐 | 单头显 + 手机/大屏页先成立；双机用对视 3s 校准 + 共享锚点，失败降级为各自锚定 |
| 翻译错误影响会议/医疗等严肃场景 | 子句翻译带置信度；术语表可定制；关键场景保留原文；不承诺同传级准确率 |
| 长会后台麦克风断流（Android 16 Sink 失活） | audio-doctor + 麦克风守护 + phantom-fix；断线重连与状态提示；Mac 桥 PCM 兜底 |
| 录音/翻译他人对话的知情同意 | 首次入会自动声明翻译辅助；配对码确认；本地处理；克隆音色需逐人授权 |
| OCR 透视贴回漂移/遮挡 | 三点标定 + 残差可视化；译文层半透明不遮原文；列为可选分支 |

**挂靠项目 / 新仓库名建议**：核心直接演进 **`Boulea7/holovoice-xr`**（新增 caption-cast 广播与多表面输出）；伴侣页/大屏页新仓 **`Boulea7/babel-companion`**（React + WebSpatial 可选）；克隆音色独立实验仓 **`Boulea7/voice-mirror`**（Mac 侧 TTS + BlackHole），与 `cross-device.md` 的 EyeAvatar/双生主播分支互引；纪要写回复用 OpenLark。

---

### Top 5 · 影子答辩委员会：读过你真实论文仓库与飞书文档、专挑眼神躲闪处追问的空间彩排厅

**编号 c18 ｜ 总分 25.6/30（wow 8.5 · feasible 9.0 · value 8.1）**

- **一句话卖点**：开题或毕设答辩前，你在宿舍戴上 PICO，半圆评委席上坐着三个读过你真实论文仓库和飞书文档的 AI 评委；你看向哪页超过一秒，那页的防守要点和可能追问浮到页边，被你眼神跳过的图表会被严厉评委当场抓住——生理压力与真答辩同构，可反复刷。
- **目标用户**：大学生（开题/中期/毕设/答辩）、研究生、备考与求职面试者、做晋升/路演的职场人、指导教师（模拟训练工具）、毕业季 B 站/小红书内容受众、PICO 大赛评委。

**核心体验流程（眼手交互）**

1. **备料建席**：把论文与开题材料放在 spacepro MCP 可关联的仓库目录，经 OpenLark/olk 读飞书文档与妙记（`offline tunnel --profile openlark`）；选择三个评委人格——方法严谨派、工程实现派、选题意义派，各自有独立 prompt 与追问风格。
2. **布场开讲**：PICO 互联把 Keynote/PPT 投为三块空间屏中的主屏（或用 MS2130/官方坞直连笔记本，复用 Top 1 源层）；Spatial Compose 搭半圆评委席与三个差异化人格席位（风格化 avatar + 名牌），锚在真实房间；HoloVoice 离线转写你的陈述，CAM++ 声纹确认发言者是你。
3. **压力问答**：你开讲后，AI 评委大脑由 Mac Ollama/MLX 或头显 NPU 上 llama.cpp/LiteRT-LM 小模型承担（SM8850P 约 4.25GB 可完全离线），基于真实仓库与文档 RAG 生成追问；提问经 Piper/Kokoro 端侧 TTS 从对应评委的空间方位播出，双语字幕锚在评委胸上方。
4. **眼动防守**：OpenXR 眼动 dwell 约 1.5s 命中当前幻灯片区域 → 页边弹出该页防守要点、可能追问与论文出处；若视线长时间回避某图表区域，严厉评委触发加码追问（「这张消融实验为什么没有基线？」）。
5. **录制复盘**：`spacepro xr capture-video --spatial` 或 `cast flv-start` 全程录制彩排；结束用 GazeDrop 把录像与问答纪要投给导师/手机。
6. **正式答辩衔接**：正式答辩时导师经飞书会议接入为第四个空间席位（复用 Top 7 席位层与 Top 4 字幕）；会后 OpenLark 拉真实妙记与彩排记录对照，生成「彩排薄弱点 → 正式问答」复盘卡。

**技术方案**

- **材料 RAG**：spacepro MCP 读本地仓库（代码、Markdown、论文 PDF 文本）+ olk `read_document / read_minutes / search_messages`；本地 embedding + 向量检索（或 Mac 侧 Ollama）；评委 prompt 强制引用材料出处，降低幻觉。
- **眼动机制**：OpenXR gaze 射线与幻灯片四边形求交 + dwell 计时（1.5s 防守卡）；图表区域注视时长统计用于「回避检测」；ETAF 注视数据经 PICO 眼动 API 获取。
- **语音**：HoloVoice 离线 ASR + CAM++；Piper/Kokoro TTS（端侧或 Mac）+ OpenXR 空间音频按评委方位 HRTF。
- **投屏与录制**：PICO Connect 三虚拟屏（`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`）或 HDMI 输入；`xr capture-video` / `cast` 录制；GazeDrop `:9499` 投递。
- **评委大脑**：三人格 = 三份系统提示 + 同一 RAG 上下文；Mac Ollama/MLX 主力，端侧小模型离线兜底；可直接做成三个 Persona 人格。

**MVP 范围（1–3 天）**

- Day 1：PPT 以 PICO Connect 虚拟屏或图片序列上屏 + 半圆三个评委席位卡；HoloVoice 转写字幕；接 Mac Ollama 用一份真实开题/论文文档做 RAG，三人格生成追问并经 TTS 方位播出。
- Day 2：眼动 dwell 1.5s 命中幻灯片区域 → 防守卡（要点/可能追问/出处）；实现图表回避检测与严厉追问；压力阈值可调。
- Day 3：全程录制 + 问答纪要（陈述转写 + 追问 + 回答）导出 Markdown + GazeDrop 投递；录制 60 秒演示（看页弹卡 → 跳过图表被抓 → 评委追问）。导师飞书第四席、妙记对照后置。

**惊艳点**：专挑眼神躲闪处追问的 AI 答辩评委、看哪页弹防守要点，精准击中千万毕业生答辩焦虑；「生理压力与真答辩同构、可反复刷」是强共鸣叙事，毕业季 B 站/小红书传播确定性高；且本机生态里已有真实毕设材料可作首批语料，演示说服力强（文档不涉及任何个人材料细节）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| AI 追问幻觉、脱离论文 | RAG 只喂真实材料 + 强制引用出处 + 评委卡标注「模拟追问」；用户可编辑评委问题库 |
| 眼动回避判定误判（眨眼/扫视） | 用区域累计注视时长 + 阈值可调；回避只触发训练提示，不做评分 |
| TTS 机械感影响沉浸 | 端侧 Piper 保证离线；可选 Mac 神经 TTS；评委用不同音色区分人格 |
| 用户生命周期短、季节性强 | 定位为通用「高压表达彩排厅」：答辩 → 求职面试 → 晋升路演 → 教师试讲 → 比赛路演；赛后沉淀题库 |
| 单人场景现场热闹度不足 | 主打录制切片传播；支持邀请同学/导师扫码进 Web 伴侣页旁观与出题（复用 Babel 伴侣页） |

**挂靠项目 / 新仓库名建议**：新仓 **`Boulea7/shadow-defense-xr`**（Spatial Compose，建议端口 `:9513`，mDNS `_shadowdefense._tcp`）；转写/字幕/TTS 复用 `holovoice-xr`；评委大脑做成 Persona 三人格；材料与妙记复用 OpenLark；投屏/录制/隧道复用 kit；与 Top 8 Meeting Strata 共享「转写 + 时间轴 + RAG」底座。

---

### Top 6 · 沙发同席 + 同垫：HDMI 主机巨幕上的异地队友，与腰带追踪器驱动的异地健身搭子

**编号 c21 ｜ 总分 25.5/30（wow 9.0 · feasible 7.5 · value 9.0）**

- **一句话卖点**：PS5/Xbox/Switch 画面经官方 Dock 或 MS2130 采集棒零串流延迟灌成百寸巨幕，异地队友的 MR 分身锚在你真实沙发空位上一起跳起来欢呼，日本队友的嘶吼头顶浮着中文字幕；天秀时刻端侧自动缓存剪成空间战报，一个眼神投给队友；健身时腰带加双踝追踪器把搭子的深蹲深度实时驱动成你垫旁的全息身体，击掌有震动。
- **目标用户**：有 PS5/Switch/Xbox 的主机玩家与异地组队好友、VR 健身爱好者与异地搭子、B 站游戏区 UP 主、Z 世代社交用户、PICO 开发者大赛评委；覆盖游戏与健身两大高传播人群。

**核心体验流程（眼手交互）**

1. **主机入幕**：PS5 关闭 HDCP、按 PD 供电 → HDMI → 官方坞或 MS2130 → 计算盒的顺序插拔（避坑已固化在 `docs/PLAYSTATION_AND_BEYOND_VISION.md`）；`spacepro gaming controller-check / uvc-check` 验证手柄与采集；主机画面在 Spatial Compose 中成为锚定真实电视墙对面的百寸巨幕；DualSense/Xbox/Switch Pro 手柄由内核已编入的 HID 驱动经蓝牙或 OTG 直连，震动可用。
2. **队友入座**：社交语音走自建 Go LAN 语音桥（复用 NetSight/GazeDrop 的 mDNS 配对与 WebSocket 隧道模式）或 ADB 侧载 Discord/Kook/QQ 安卓 APK 兜底；每个队友一个由眼动/手势驱动的简化分身 + 名牌，SceneMesh 把座位锚到你真实沙发空位，语音按座位做 HRTF 空间化混音。
3. **字幕与战术表情**：HoloVoice 引擎对全队语音实时转写翻译，字幕气泡挂各自分身头顶；注视某分身约 0.5s 聚焦其语音（其他路自动压低）；捏合发送空间表情与战术标记（小心、上、666），裸手追踪让分身同步你的欢呼手势。
4. **高光胶囊**：自有 App 持有视频流，端侧 NPU 小模型（轻量视觉画面分类/运动检测 + 音频能量与语音情绪检测，LiteRT-LM/ONNX Runtime）实时算高光分；超阈值即维护前后 15 秒环形缓冲并在视野边缘生成发光胶囊；gaze 停留 + 捏合确认合成片段，HoloVoice 把当时语音转写/翻译为空间字幕，端侧小 VLM 生成标题标签。
5. **一眼投递**：复用 GazeDrop 眼动 gaze-lock 选中好友（LAN 配对过的 PICO/Mac 伴侣），配对码核对 + SHA-256 后传 `.spatial-clip` 胶囊（视频 + 字幕 + 元数据）；接收方在 GazeDrop 收件箱确认后于 Spatial Compose 捏开，以空间巨幕重播、字幕随语音锚定；可一键生成飞书群消息草稿（OpenLark `write_api` 需显式批准）或回录反应胶囊（MR 表情 + 语音 + 画中画）沿原协议返回。
6. **同垫健身分支（可选）**：Motion Tracker 腰部版 + 双踝经 `XR_BD_body_tracking / XR_PICO_body_tracking2` 输出 24 关节位姿与踏步事件；端侧做次数计数、节奏与动作质量判断（深蹲深度、膝盖内扣）；压缩关节流（每帧几十字节）经 Go LAN 中继与 kit 无线桥/反向隧道发送，跨网走 tailcat E2EE；搭子的 PICO 用 Spatial Compose Volumetric 渲染风格化全息 avatar，锚在对方垫子旁真实地面 WorldAnchor，手机/电脑用 WebSpatial React/WebXR 浏览器免头盔旁观；双方计数与组间休息同步，对方完成一组时手柄 HyperSense 50–500Hz 宽频震动 + 空间音效；看向 avatar 唤起 HoloVoice 语音与跨语言字幕；裸手距离 + 加速度检测虚拟击掌触发粒子与触觉；结束用 `spacepro xr capture-video --spatial` 录双人同练片段经 GazeDrop/OpenLark 发给搭子或飞书群，连续同练生成锚在健身角的 streak 空间徽章。

**技术方案**

- **视频与手柄**：复用 Top 1 的双路径源层与 kit `internal/gaming`（`audit/controller-check/uvc-check/install`）；手柄 HID/震动走 Android 输入与 PICO 触觉 API。
- **同席同步**：Go 桥 `sofa-bridge` 复刻 netdeck/gazedrop 的 mDNS + 6 位配对 + WS；语音 v1 用侧载 Discord/Kook，自建桥只传信令/字幕/表情；HRTF 混音用 OpenXR spatial audio。
- **高光切片**：视频帧抽帧 + ONNX 轻量分类/运动检测；音频能量与情绪模型；环形缓冲（15s）；合成用 MediaCodec/ffmpeg；`.spatial-clip` 封装复用 GazeDrop 传输与回执。
- **身体追踪**：PICO Body Tracking 扩展取 24 关节；关节流量化压缩 + UDP/WS 中继；Volumetric avatar 用 Spatial Compose 自定义骨骼渲染；Web 旁观用 WebSpatial/WebXR + Three.js。

**MVP 范围（1–3 天）**

- Day 1：主机画面经 MS2130/坞进入百寸空间巨幕并锚定（复用 DockPortal 源层）+ 手柄连接/震动验证 + 巨幕缩放贴墙。
- Day 2：2 个队友分身座位锚定（先用静态 avatar + 名牌）+ 语音通道（侧载 Discord 或简单 Go WS 语音）+ HRTF 方位 + HoloVoice 字幕挂头顶；注视聚焦与捏合战术标记。
- Day 3：高光环形缓冲（音频能量 + 简单帧差运动检测即可）+ 胶囊合成 + GazeDrop 投递 `.spatial-clip` 与接收方巨幕重播；录制「主机巨幕 + 队友座位 + 高光一眼投出」演示。健身关节流、多机 avatar、小 VLM 标题后置为独立 `same-mat` 分支。

**惊艳点**：PS5/Switch 经 HDMI 变百寸巨幕零串流、异地队友分身坐进真实沙发空位、天秀时刻自动缓存一眼投出——游戏区流量密码三连；腰带追踪器驱动异地健身搭子深蹲与虚拟击掌是第二传播曲线。核心「主机巨幕 + 高光胶囊」3 天把握高。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 合并范围过大（游戏+社交+健身三系统） | MVP 只做「巨幕同席 + 高光投递」；健身拆为 `same-mat-xr` 独立里程碑，共享关节流协议 |
| 异地语音/同步受 NAT 与网络影响 | LAN 优先；跨网走 kit 无线桥/`spacepro-sshd` 反向隧道或 tailcat E2EE；语音用成熟 App 兜底 |
| 主机 HDCP/供电/采集兼容 | 沿用 PLAYSTATION 文档避坑清单与 `gaming uvc-check`；MS2130 兜底 |
| 高光模型误判错过/错切 | 环形缓冲保留手动标记；阈值可调；胶囊生成后可修剪 |
| 身体追踪精度/兼容性与 avatar 性能 | 风格化 avatar 降低写实要求；动作质量只做提示不做评判；24 关节流先在局域网验证 |
| 游戏录像/语音的内容与隐私 | 投递仅限配对好友 + 确认；录像本地；发飞书群需授权草稿 |

**挂靠项目 / 新仓库名建议**：视频源与手柄复用 kit `gaming`/`cast` 与 DockPortal；配对/投递复用 GazeDrop、NetSight；字幕复用 HoloVoice；新仓 **`Boulea7/sofa-seat-xr`**（建议端口 `:9514`，mDNS `_sofaseat._tcp`）+ Go 桥可并入 kit `internal/sofa`；健身分支独立 **`Boulea7/same-mat-xr`**，与 `docs/CONTROLLERS_AND_TRACKERS.md` 及 `mr-games.md` 的游戏项目互引。

---

### Top 7 · 飞书圆桌 Feishu Roundtable：远程同事坐进你真实会议桌的空间混合会议

**编号 c1 ｜ 总分 25.0/30（wow 9.0 · feasible 7.0 · value 9.0）**

- **一句话卖点**：飞书还是那个飞书，但九宫格变成一张有真实桌沿、座位和方位声的圆桌：远程同事以等身全息像坐在空椅上，谁开口谁的座位亮起、双语字幕从他胸前浮起；推门时眼镜已认出会议室，一个捏合完成开机、切源、入会。
- **目标用户**：混合办公团队与企业会议场景、会议室数字化/企业采购、跨国团队、教育（请假学生固定课桌席位）、PICO 开发者大赛评委与企业版潜在客户。

**核心体验流程（眼手交互）**

1. **会前房间建档**：会前 30 秒，dToF/SceneMesh 扫描真实桌椅，建立圆桌几何与空椅 WorldAnchor；OpenLark 日历取日程与参会人；到点剧本化执行 WoL/CEC 开屏、切 HDMI 源（官坞/会议盒）、入会、三屏布局，每步显示空间进度卡并提供一键降级（失败回退到普通虚拟屏会议）。
2. **双路接入飞书**：① Mac 桌面端经 PICO 互联三块 4K90 虚拟屏（共享/画廊/聊天妙记）作权威副屏，Go 桥（仿 gazedropd）用 ScreenCaptureKit 按宫格裁切参会者瓦片并取系统音频环回；② 或 ADB 侧载飞书 Android APK，用 `uiautomator`/Accessibility 读发言高亮、`input` 驱动静音举手；官方坞 HDMI-in 把会议室硬件终端或 MDM 锁死办公本作为第四路源（Top 1）。
3. **排座与对齐**：Spatial Compose 把虚拟圆桌对齐真实桌椅，WorldAnchor 把每人钉到空椅并做桌沿深度遮挡；SM8850P NPU 或 Mac Vision 对瓦片人像分割去背景，合成等身全息像（MVP 可先做半身视频卡 + 桌沿遮挡）。
4. **发言驱动**：发言状态由音频能量 + HoloVoice CAM++ 声纹与 jawOpen 相关性驱动座位光环与 HRTF 方位混音；双语字幕经 sherpa-onnx/HY-MT 锚在说话人胸上方（One-Euro 防抖、颅骨偏移锚点、2cm 死区）。
5. **眼手协作**：凝视 dwell 约 0.8s 聚焦座位并放大视频卡；捏合把该人共享屏拉到桌心；静音/翻页/举手经 spacepro MCP 到 Mac 发飞书快捷键；OpenLark/olk 实时拉名单、@我、妙记摘要与文档成桌侧气泡。
6. **多端与教练**：多台 PICO 经 mDNS + X25519 共享座位图；手机/浏览器零安装 Web 席位与飞书共享白板接入；会中端侧 CV 把表情/皱眉/困惑/参与度做成仅自己可见的气氛 HUD，给主持人教练提示；教育版把请假学生映射到固定课桌座位、PTZ/展台 HDMI 回灌飞书并显示举手标记；所有写操作走 OpenLark dry-run + 显式授权与审计。

**技术方案**

- **瓦片管线**：macOS ScreenCaptureKit 按飞书宫格几何裁切参会者瓦片 + CoreAudio 环回；Go 桥推流到头显（复用 cast 的 FLV/WS 与 kit 无线桥）；Android 侧用 Accessibility/UI 树读发言状态。
- **空间圆桌**：Spatial Compose 自定义圆桌布局 + SceneMesh/dToF 对齐 + WorldAnchor；深度遮挡用 OpenXR depth；人像分割用端侧 ONNX 或 Mac Vision。
- **发言与字幕**：HoloVoice CAM++ 分轨 + 胸上方锚点；OpenXR spatial audio HRTF 按座位方位。
- **同步与多端**：座位图 CRDT/操作日志经 mDNS+X25519 WS 同步；Web 席位用 WebSpatial React/WebXR。
- **自动化与数据**：spacepro MCP 发飞书快捷键（可配置）；olk 日历/名单/@我/妙记；WoL/CEC 控制会议室设备。

**MVP 范围（1–3 天）**

- Day 1：单场真实飞书会议接入（PICO 互联虚拟屏 + Go 桥裁切 4–6 个参会瓦片，或直接用侧载飞书窗口）→ Spatial Compose 圆桌 4 座 + 真实桌面四点标定对齐 + 瓦片贴座。
- Day 2：发言驱动座位光环（音频能量 + CAM++）+ HRTF 方位混音 + 胸上方双语气泡；凝视 0.8s 放大卡 + 捏合把共享屏拉到桌心。
- Day 3：spacepro MCP 发飞书快捷键（静音/举手/翻页）+ olk 桌侧 @我/妙记摘要只读气泡 + 录制主演示。多机座位同步、人像分割等身、会场自动化、表情 CV 全部后置。

**惊艳点**：九宫格变真实圆桌、空椅上的等身同事随发言亮灯、双语字幕从胸前浮起，是大赛主题最完整的一眼懂旗舰片，飞书前后对比天然适合 B 站封面；砍出单会议室 MVP 后具备冲奖与企业付费潜力。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 全量范围过大（十余分支） | 3 天只交付单会议室垂直切片；其余进路线图；旗舰愿景用演示视频表达 |
| 等身全息 + 真实桌沿深度遮挡技术重 | MVP 用半身视频卡 + 桌沿深度遮挡；人像分割与全身重建后置 |
| ScreenCaptureKit 宫格裁切依赖飞书布局 | 几何可配置 + 按窗口实际尺寸校准；Android Accessibility 路线兜底 |
| 企业合规与会议内容安全 | 音视频本地处理；写操作授权审计；企业版提供私有部署与权限说明 |
| 多机座位图一致性 | 以房间主机为权威端 + 操作日志；锚点共享；冲突时按主机布局 |
| 飞书客户端更新改快捷键/UI | 飞书能力优先走 OpenLark API；快捷键可配置；UI 自动化用控件树自适应 |

**挂靠项目 / 新仓库名建议**：旗舰空间端新仓 **`Boulea7/feishu-roundtable-xr`**（建议端口 `:9515`，mDNS `_roundtable._tcp`）；Go 瓦片桥并入 kit `internal/roundtable`（仿 gazedropd/netdeck）；座位/锚点层抽成 c1/c7/c10 公共 `spatial-seats` 模块；字幕复用 HoloVoice；飞书数据与写回复用 OpenLark；视频源复用 DockPortal；与 Top 8 Meeting Strata 构成「实时场 vs 记忆馆」姊妹篇。

---

### Top 8 · 会议地层 Meeting Strata：把飞书妙记走进去的可检索会议记忆档案馆

**编号 c2 ｜ 总分 24.9/30（wow 8.0 · feasible 8.0 · value 8.9）**

- **一句话卖点**：别人会后收到三千字纪要，你戴上 PICO 走进那场会：每句话钉在说话人座位旁，凝视就回放当时原声与共享页；问 Agent 一句，它把你带到拍板那一秒；三句结论一捏就写回飞书文档，同一会议室的周会还能按周叠成地层。
- **目标用户**：知识工作者、项目经理/产品经理、开源维护者（跨会决策追溯）、咨询/律师/研究人员、学生组会、重度飞书妙记用户、Agentic RAG 爱好者。

**核心体验流程（眼手交互）**

1. **采集编译**：OpenLark/olk 只读链 `list_meetings → read_minutes`（带 speaker 分段与时间戳）`→ get_meeting_insights`（章节/AI 待办）`→ search_messages / read_document` 补共享文档与 PR；会中若跑过 HoloVoice 则复用 CAM++ 声纹到 FaceTrackID/颅骨位姿的 3D 座位锚点与音频切片，否则按妙记说话人分轨 + 一次性手动排座。
2. **生成空间场景**：Go 生成器把 transcript 编译为 Spatial Compose Full Space / WebSpatial 场景：dToF/场景网格把虚拟会议桌对齐真实房间，发言人占持久 WorldAnchor 座位，每条发言是挂在胸前的玻璃字幕卡 + 原声切片，共享屏帧按时间轴抽帧挂在对应节点。
3. **行走时间轴**：时间轴是一条可行走的发光小径，捏合 scrub、凝视 dwell 触发原音回放并联动飞书时间轴；重要话片可沉降为「话碑」与「决议墙」。
4. **跨会 RAG**：抓住任意一句，经 spacepro MCP 调本机 Persona/Claude 做跨会 RAG（`search_messages / search_document / search_people` + 本地记忆库），把三个月前相关决议、文档、群聊用发光连线接到该句。
5. **待办回写**：待办渲染成悬浮印章，凝视约 2s 弹确认卡，经 olk `write_api`（先 dry-run、显式授权）建飞书任务并 @负责人，带坐标引语与批注回写文档/纪要。
6. **地层与变体**：Mac 端 Go 守护用 SQLite 存「记忆晶体」（文本 + 原声 + 时间戳 + 共享页截图 + 说话人）并注册 `meeting_memory_search` 给 Agent 带路；同一会议室周会按周叠成可切换地层。音乐评审变体把制作人语音批注钉在 DAW 波形时间码上，会后自动生成带时间戳与 A/B 片段的修改单回飞书群。

**技术方案**

- **数据链**：OpenLark 只读工具链 + HoloVoice transcript JSON/SRT 导出；Go 场景编译器输出声明式场景 JSON（座位、发言卡、时间轴、帧节点），Spatial Compose 与 WebSpatial React 各有渲染器。
- **音频切片**：优先用 HoloVoice/kit 同步录制包按 PTS 切原声；仅有妙记文本时降级为字幕高亮 + 时间戳跳转（不伪造原声）。
- **记忆库与 RAG**：SQLite + 本地向量（Ollama embedding）；`meeting_memory_search` MCP 工具；跨会检索复用 olk 搜索。
- **空间交互**：WorldAnchor 座位持久；射线 + dwell 回放；捏合 scrub 时间轴；确认卡审批门。
- **写回**：olk `write_api` 建任务/评论，dry-run + 授权 + 审计。

**MVP 范围（1–3 天）**

- Day 1：选一个已结束的真实飞书会议跑通 olk 只读链 → Go 生成器产出静态空间场景（圆桌座位 + 发言卡 + 时间轴小径），Spatial Compose 加载，手动排座。
- Day 2：凝视发言卡回放（有录制包则原声切片，否则字幕联动时间戳）+ 时间轴捏合 scrub + 共享屏抽帧节点。
- Day 3：跨会 RAG 发光连线（Persona/Ollama + olk search）+ 待办印章确认卡 → olk 建任务 dry-run/授权；SQLite 记忆库 + `meeting_memory_search` MCP；录制「走进拍板那一秒」演示。按周地层与音乐变体后置。

**惊艳点**：按周叠成地层的会议档案馆意象极美、评委吃深度与 RAG 连线；短板是核心为单人回溯、缺少 3 秒转发奇观——用「凝视即回放当时原声与共享页」的沉浸式叙事和 Top 10 候选中的 Meeting Capsule 投递形态弥补。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 妙记说话人分轨/音频精度不足 | HoloVoice CAM++ 双轨互补；一次性手动排座；无原声时明确降级 |
| 场景生成工程量大 | 声明式场景 JSON + 模板化布局；编译器先支持线性时间轴，不做自由编排 |
| 跨会 RAG 权限与隐私 | 记忆库本地；olk 检索沿用用户授权范围；Agent 只读默认 |
| 写回误建任务/误评论 | 凝视 2s 确认卡 + dry-run + 显式授权 + 审计；任务内容可编辑 |
| 空间档案现场惊艳度弱于实时圆桌 | 与 c1 实时场组合演示；导出 Meeting Capsule（候选 c8）可投递可步入 |

**挂靠项目 / 新仓库名建议**：空间端新仓 **`Boulea7/meeting-strata-xr`**（建议端口 `:9516`）；Go 编译器/守护可入 kit `internal/strata` 或独立 `meeting-strata-bridge`；数据链复用 OpenLark、HoloVoice、Persona；会议包 schema 与 DockPortal 归档同构；候选「会议胶囊 Meeting Capsule」是其投递/分享形态。

---

### Top 9 · 白板共生 PeelBoard：真实白板笔迹实时数字化、远程墨水精确粘回板面，公式可捏成 3D 模型

**编号 c10 ｜ 总分 24.8/30（wow 9.0 · feasible 7.5 · value 8.3）**

- **一句话卖点**：你在真白板写下架构核心服务名，远程同事手机同步长出你的笔画；美国同事画的红圈在你眼镜里精准圈住那个服务名，歪头走到侧面也不漂移；老师画一条 y=sinx 随手一捏，整条波浪从黑板里长出来悬在教室中央可绕看。
- **目标用户**：高校与 K12 教师、培训讲师、远程协作的架构/设计团队、硬核极客与开源维护者、教研机构；教育场景转发力极强。

**核心体验流程（眼手交互）**

1. **标定建映射**：深度 + 平面检测锁定白板/黑板平面；首次引导用户凝视白板四角，或在板上贴 4 个 AprilTag 做单应性标定，建立「白板物理坐标 ↔ 空间锚点 ↔ 远程 2D 画布」映射，校准结果按板保存。
2. **上行真板→数字**：VST 彩色帧在白板平面做帧差与马克笔笔迹分割（端侧 SpatialML/NPU 轻量模型，或 Mac 桥接 OpenCV），把新增笔画矢量化为折线/贝塞尔；可选 MS2130/官方坞接文档相机提供高清板图与 OCR/公式识别，并与 HoloVoice 语音转写按时间对齐。
3. **下行数字→MR**：远程同事用任意浏览器（手机/电脑 2D 画布或 WebXR，免装 App）或第二台 PICO 的 WebSpatial React 客户端作画；笔画经同一单应矩阵投影到白板平面，Spatial Compose 空间墨水渲染成带作者颜色的发光笔迹，OpenXR 深度遮挡保证它像真在板上；裸手 26 关节可把便签揭下来拖进面板。
4. **剥离成 3D（教育名场面）**：教育版 PeelBoard 支持老师裸手框选函数图/几何图/结构式做剥离手势，把 2D 笔画沿法线拉出成 3D 对象——曲线挤出曲面、平面图生成可旋转几何体、化学式生成球棍模型；对象仍挂教室坐标系，可绕看、缩放。
5. **同步与回流**：板书流经新 Go 守护 `boardd`（复用 gazedropd 配对/mDNS/TLS 框架）广播；经 OpenLark API 实时写入飞书文档/白板；课后自动生成带时间轴的板书纪要并关联妙记；远端学生在飞书看同步板书，手机/电脑打开 WebSpatial/WebXR 页面看 3D 版；要投教室大屏时用 `adb screenrecord` 取头显合成画面经 spacepro 桥推 Mac，再由 Mac 投屏或飞书共享给投影仪。
6. **归档续画**：散会一键把合成板图 + 矢量笔迹经 OpenLark 推进飞书文档/群（发送需批准）；整板锚点留存，下次在同一白板前可续画。

**技术方案**

- **CV 管线**：OpenCV 帧差 + 颜色阈值 + 形态学 + 轮廓/折线矢量化；AprilTag（或四点）`findHomography`；笔迹时间增量编码。
- **空间渲染**：Spatial Compose 自定义线条/墨水 mesh（带作者色、发光、宽度）；深度测试与遮挡；WorldAnchor 板位持久。
- **多端画布**：React Canvas 2D + WebSocket 操作日志；WebXR/WebSpatial 查看器；同步用操作日志 + 快照（轻量 CRDT 思想）。
- **boardd**：Go 服务同构 gazedropd（mDNS `_peelboard._tcp`、6 位配对、TLS、SHA-256、收件箱），可作为 kit `internal/board`。
- **3D 生成**：程序化挤出（曲线→ExtrudeGeometry/曲面）、几何图→参数化 mesh、化学式→球棍模型模板；OCR/公式识别用 ONNX（后置）。
- **回流与投屏**：OpenLark `write_api`（dry-run+授权）；`adb screenrecord` + kit cast 桥推 Mac。

**MVP 范围（1–3 天）**

- Day 1：四点/AprilTag 标定一块白板 + VST 帧差笔迹分割矢量化（Mac 桥 OpenCV 或端侧）→ Spatial Compose 把矢量笔画以发光墨水贴回板平面，做出「自己写、数字化层精准重合」切片。
- Day 2：浏览器 2D 画布 + WS 同步：远程笔画经单应投影粘回白板、作者颜色、深度遮挡；6 位配对接入。
- Day 3：框选一条曲线 → 挤出 3D（y=sinx 波浪可绕看）+ 板图导出 PNG/SVG + OpenLark dry-run 写飞书文档草稿；录制「真板写字 → 远程红圈精准圈中 → sinx 长出 3D」GIF 级演示。OCR/公式识别、多 PICO、自动板书纪要后置。

**惊艳点**：真白板笔迹远程粘回且歪头不漂移、画 y=sinx 一捏整条波浪从板里长出悬在教室中央，是天然 GIF 名场面；教育加远程协作双受众，老师群体转发力极强。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 笔迹分割受光照/反光/板擦痕干扰 | 帧差 + 马克笔颜色阈值 + 形态学；首次校准背景；提供手动修正 |
| 大角度/曲面板单应误差 | 四点 + AprilTag；标定残差可视化；限定平面白板场景 |
| 多端笔画冲突 | 操作日志 + 作者色 + 最后写入/分区；快照对账 |
| 公式转 3D 覆盖有限 | MVP 只做曲线挤出与基础几何；复杂公式走 OCR + 模板库，不承诺全自动 |
| 教育采购周期长 | 先做教师个人可用的开源工具 + 短视频传播；学校版走 OpenLark/飞书教育生态挂靠 |

**挂靠项目 / 新仓库名建议**：PICO 端新仓 **`Boulea7/peelboard-xr`**；Go 守护 **`Boulea7/peelboard-bridge`**（`boardd`，或并入 kit `internal/board`，建议端口 `:9517`，mDNS `_peelboard._tcp`）；配对/传输框架复用 GazeDrop/NetSight；语音时间对齐复用 HoloVoice；板书回写复用 OpenLark；投屏复用 kit cast；空间墨水技术与 `mr-games.md` 的 DrawSpace/WallTag/描图桌互引。

---

### Top 10 · GazeStage MR 同框场：观众看见你眼中的直播间，扫码嘉宾入座，粉丝道具锚进你的房间

**编号 c22 ｜ 总分 24.4/30（wow 9.0 · feasible 6.5 · value 8.9）**

- **一句话卖点**：主播戴 PICO 开播，弹幕化成纸飞机穿过真实房间，火箭礼物被显示器和桌面按深度正确遮挡；跨平台嘉宾扫码进网页就成为她沙发上的全息座位，中日连麦的双语字幕钉在各自胸前；粉丝用手机网页投的灯牌蛋糕经同意门锚进工作室走廊、跨场次累积成应援长廊；生日合影里异地闺蜜被真实同事正确遮挡。
- **目标用户**：主播/虚拟主播（B 站/抖音/YouTube）、直播工具开发者、粉丝社群运营与 MCN、跨语言连麦创作者、PICO 大赛评委；元传播能力最强。

**核心体验流程（眼手交互）**

1. **空间直播舱**：主播端 Spatial Compose 用 OpenXR 彩色透视 + IMX611 dToF + SceneMesh 实时构建人群深度与遮挡缓冲（VST 低延迟保证取景自然），把弹幕流、礼物特效、连麦卡、应援道具以 WorldAnchor 钉在真实墙面与桌面；One-Euro 滤波 + 凝视 dwell 选中。
2. **弹幕聚合**：Mac 侧 Go 桥复用 netdeck-bridge/gazedropd 的 mDNS、配对与 WebSocket 模式及 spacepro CLI，聚合 B 站/抖音/YouTube 弹幕、礼物、SC（平台开放接口或直播伴侣本地数据），经无线 ADB 桥/局域网喂给头显；PICO 互联三块虚拟屏分别挂 OBS、直播数据后台和飞书场控。
3. **合成推流**：侧载独立 Android 前台推流 APK，用 OpenXR 透视帧与同一套空间场景图合成，MediaCodec H.265 + RTMP 直推（备选 ADB/MediaProjection 抓系统合成面）；SM8850P NPU 跑端侧人像分割让虚拟布景与真人之间有深度遮挡和投影；手柄与腰带负责场景切换、音效和震动。
4. **HoloParlor 连麦**：Mac 端统一接入多路音频（平台连麦 WebRTC/RTMP、Discord、飞书会议经 OpenLark/olk、PICO 互联飞书虚拟屏兜底），混音送入 HoloVoice 四级管线（sherpa-onnx 流式 ASR、CAM++ 声纹聚类区分嘉宾、HY-MT 子句翻译）；嘉宾端是 React/WebRTC 网页（复用 HoloVoice 手机 QR 伴侣麦思路），扫码进房、授权麦克风和可选摄像头，音视频经 Mac 桥以 WebRTC/WS 分发；头显用深度加场景理解在真实房间放虚拟圆桌与沙发、座位 WorldAnchor 持久，字幕气泡严格挂胸上方锚点，空间音频按座位方位渲染；眼动看向某嘉宾即提升该路音量、放大字幕并触发凝视提问；捏合碰杯/击掌触发同步特效并回传嘉宾网页与直播间。
5. **FanForge 道具投递**：观众端 React 网页挂在直播简介与粉丝群，提供灯牌、花束、蛋糕、纸飞机、舰长徽章模板和文字/颜色/图片/.glb/.vrm 自定义；提交到直接扩展 gazedropd 的 Mac Go 桥（mDNS、X25519 配对、HTTP 传输、SHA-256 校验、24 小时收件箱/回执机制加内容审核钩子）；主播端收件舱出现新应援角标，凝视展开审批卡（昵称、预览、大小），捏合放置后进入放置模式，眼动 + 手柄把道具拖到深度射线求交的真实表面、WorldAnchor 持久化（单应用可达千级锚点），下次开播自动恢复整条应援长廊；渲染用 OpenXR 深度做真实遮挡与投影、端侧小模型做光照匹配；道具可交互——凝视灯牌显示粉丝留言、捏合触发礼花/音效/震动；安全上沿用私有地址校验、配对码防中间人、主播同意门与一键收回/拉黑，粉丝网页收到「你的灯牌已被点亮」回执。
6. **同框分支**：主机空间相机加远程朋友手机/电脑零安装 Web 伴侣（WebRTC 上行摄像头、浏览器 MediaPipe 人像分割输出 RGBA），Go 桥把分割视频流送入头显渲染为有正确前后遮挡的等身全息像；主机用眼动加捏合调整站位高度并吸附地面锚点；拍摄一键产出双目 RGB + 深度 + 6DoF 位姿的 SpatialMP4 风格空间照片或轻量 WebXR `.sphoto` 包，经 GazeDrop 或链接分享，接收方在手机浏览器 WebXR/Three.js 环绕查看或在自己 PICO 里步入；活动期间远程客人可录语音、贴 3D 贴纸到真实物体锚点形成空间留言墙，锚点持久化下次聚会再现。

**技术方案**

- **空间合成与推流**：Spatial Compose 场景图 + OpenXR depth/Mesh 遮挡；推流 APK 用 MediaCodec + RTMP（或先以 `cast flv-start :3342` 4K HTTP-FLV 喂 OBS 兜底）；端侧人像分割 ONNX/NPU。
- **弹幕桥**：Go 聚合器适配各平台公开弹幕 API/本地直播伴侣数据；WS 推头显；弹幕对象带用户、颜色、礼物类型。
- **连麦**：Mac 桥做 WebRTC/RTMP/Discord/飞书多路音频接入与混音；HoloVoice 分轨翻译；嘉宾网页 React + WebRTC + AudioWorklet。
- **道具协议**：扩展 GazeDrop 胶囊协议为「应援道具包」（模板/自定义资源 + 元数据 + 审核状态），复用配对、校验、收件箱、回执；锚点放置用深度射线求交 + WorldAnchor。
- **同框**：WebRTC + MediaPipe 分割 RGBA → Go 桥 → 头显带深度遮挡渲染；空间照片包格式自定义（RGB+depth+pose）。

**MVP 范围（1–3 天）**

- Day 1：FanForge 观众网页（3–5 个灯牌/蛋糕模板 + 文字）→ Go 桥扩展 gazedropd 收件/回执/SHA-256/配对 → 主播端收件舱审批卡 + 凝视放置到真实表面（深度射线求交 + WorldAnchor）+ 简单灯牌发光与留言。
- Day 2：B 站弹幕单路聚合 → 空间弹幕（纸飞机轨迹/钉墙）+ 凝视选中；道具跨场次锚点恢复（持久锚点长廊）。
- Day 3：审批/点亮回执/一键收回闭环 + 录制「粉丝网页投稿 → 主播眼镜里道具锚进走廊 → 粉丝收到点亮回执」演示。RTMP 合成直推、多嘉宾 WebRTC 连麦、端侧分割光照、同框 avatar 全部后置。

**惊艳点**：弹幕化成纸飞机穿过真实房间、火箭礼物被显示器深度遮挡、粉丝灯牌锚成跨场应援长廊——产品画面本身就是 B 站爆款素材，主播与粉丝双向传播闭环，元传播能力全案最强。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 重集成 + 平台依赖（RTMP 合成、多平台弹幕、审核） | MVP 聚焦「道具投递 + 空间弹幕」垂直 demo；推流先用 OBS + kit cast 兜底；平台接口只用公开/本地数据 |
| 弹幕/礼物接口变动或 ToS 风险 | 适配器模式 + 本地直播伴侣数据兜底；不做逆向私有协议；演示用模拟弹幕源 |
| UGC 道具安全（恶意模型/图片/内容） | 格式白名单（图片/ glb 大小限制）、SHA-256、内容审核钩子、主播审批门、一键收回/拉黑 |
| MR 合成推流性能与发热 | 先抓系统合成面或 Mac 端合成；端侧分割用轻量模型；长时 soak 测试（`xr soak-test`） |
| 多嘉宾 WebRTC 运维复杂 | Mac 桥先做 2–3 路转发或接 LiveKit 类 SFU；嘉宾页复用 HoloVoice 伴侣麦 |
| 主播工作流集成重（OBS/场控/飞书） | PICO 互联三屏挂现有工具；GazeStage 只做空间增强层，不替代直播软件 |

**挂靠项目 / 新仓库名建议**：投递闭环直接扩展 **`Boulea7/gazedrop-xr`**（FanForge 道具协议与收件箱）与 **`Boulea7/netsight-mr`** 桥模式；主播空间端新仓 **`Boulea7/gazestage-xr`**（建议端口 `:9518`，mDNS `_gazestage._tcp`）；观众页新仓 **`Boulea7/fanforge-web`**；连麦字幕复用 HoloVoice；飞书场控复用 OpenLark；推流复用 kit `cast`；与 `cross-device.md` 的 Stream Cockpit × StageCall、EyeAvatar 互补（那边是主播驾驶舱与瞳驱动，这边是观众/粉丝同框）。

---

## 3. 其余候选一览表（14 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| 飞书空间画布 Spatial Lark Canvas：文档表格白板铺成可抓取的空间桌，多人 CRDT 共编并写回飞书与 PR | 24.3 | 三个戴 PICO 的人围着真实桌子搭架构，把飞书订单表整块捏到桌中央变成 3D 节点，没戴头显的同事在飞书文档或手机网页拖一条连线，三个头显里的图同时变形，散会画布压平写回文档、圈痕变成评论与 PR 评论。 |
| 借眼 Spatial Ink Relay：MR 第一人称镜头进飞书，远端圈注经深度钉回真实物体 | 24.2 | 你戴着 PICO 在机房、电路板或白板前动手，飞书里的导师同事看到你眼中带房间透视的 MR 画面，他们在网页画的红圈经 dToF 深度反投影稳稳钉在那根网线、那个焊点上，转头不丢、伸手能挡，远程专家像站在你肩膀后面。 |
| 双生主播工作台：同皮多语 VoiceMirror、Agent 代播 TwinStream 与飞书流程导播手牌 RunDeck | 24.0 | 你用中文吐槽模型又崩了，不到一秒日本观众听到你本人音色的日语、虚拟皮口型精准对上；你去喝水，Persona Agent 用你的人设和读过的飞书妙记继续接梗，回来看向思路球捏合就无缝接管；飞书多维表格里的直播流程自动变成左手边手牌，眼盯翻页、OBS 切场景与飞书群播报自动联动。 |
| 上下文脐带 Context Umbilical：飞书会议聊天自动凝成活胶囊，喂给 Mac 舰队上的 Agent 并跨机接力 | 23.9 | 散会摘下耳机时胶囊已自动打包：评审定了方案 B、三个待办已建成 issue；晚上戴上头显看向角落里的 Claude 光球捏一下，它第一句就是「我正在改接口」——你一个字都没复制，还能把同一份上下文从一台 Mac 的 Claude 扔给另一台 Mac 的 Codex。 |
| 环形乐厅 Ring Chain + 第七名乐手：八小节接力的空间共创与听一遍就入伙的 AI 乐队成员 | 23.7 | 你发起一个八小节动机丢进共享环形乐厅，异地朋友各自录八小节接在环上，每人的段落是站在圆环上的全息乐手；走进环心听整条链，走到某人站位可 solo 或替换；排练缺贝斯手时端侧 NPU 实时认出调式和弦自动补线，凝视 ii–V 那版一秒，Logic 里多出一条带力度的贝斯轨。 |
| 空间信箱 Thought Anchors / Dead Drop：把语音文件与 Agent 上下文钉在真实地点，走近凝视即拆信 | 23.6 | 你出门前在台灯旁钉一封十秒语音加飞书链接加 Agent 胶囊；晚上同事或家人走进房间，信就在原位发光，看一眼你的声音像你站在屋里说话；他在信封旁钉一封回信，你下次戴上头显就看到——留言第一次有了物理地址，还能让对方的 Agent 取走干活。 |
| 给父母的空间通信套件：客厅传送门、空间远程手、三体家书与会说话的人情簿 | 23.1 | 老家旧平板一支就是嵌进你 PICO 房间的实时窗口：你盯药盒，妈妈屏幕上的目光光圈就钉在同一个药盒；爸妈手机弹窗你用眼神在百寸空间屏上替他们点掉；你的飞书日程、妈妈的用药复诊、爸爸的血压和几十年人情账，由三个家庭 Agent 在局域网拼成全家看得懂、说得出的安排。 |
| 会议胶囊 Meeting Capsule：可投递、可步入、可喂给 Agent 的会议记忆容器（含导演剪辑版） | 23.0 | 散会一个捏合，转写、原声、妙记纪要、待办、共享屏与空间批注封成一颗加密胶囊；看一眼投给同事，他戴 PICO 或扫码就走进整场争论，你的 Agent 同时参加了这场会；还能按标记自动剪出 90 秒会议预告片发回飞书群。 |
| 三体链路 MindMesh：授权的 Agent 之间持续交换压缩意图，对视即握手的意念通信协议 | 22.9 | 走廊里你和同事对视两秒，两人的 Persona/Buffin 已加密局域网交换脱敏上下文、压缩出共识/分歧/待补星图，一条红色连线亮在同一个线上事故上；你伸手捞起一颗暗红珠子，你的 Agent 已带着报错和 PR 铺开——不是读心，每个念头都有配对码、同意环和撤回键。 |
| 对视星图 Gaze Network：千人会场抬头识人名，肩旁浮着你们的全部共同上下文 | 22.8 | 年会、黑客松或系招待会上，opt-in 同事头顶浮起飞书名片与他十二月答应发你文档、你们有三个共同群；对视一秒，双方视野同时亮起同一组四符号印记，名片、资料包和项目 Agent 胶囊沿加密通道互投，散场还生成可重走的人脉地图。 |
| 会议密哨 Meeting DLP Sentinel：会议现场的敏感信息空间防火墙与脱敏轮换闭环 | 22.7 | 评审会上同事顺口念出生产库密码的半秒后，他座位边缘泛起一圈只有你能看见的暗红、腰带轻轻一震；你捏一下，会后纪要里那段已变成脱敏标记，而 Mac 上的安全 Agent 早读完上下文、建好凭据轮换 checklist 等你批准——安全从事后事故复盘变成会议现场拦截。 |
| 目光邮局 EyePost：视线即地址的多机空间在场总线，队友状态光球在真实座位上呼吸 | 21.5 | 黑客松深夜你抬头看见整个房间的真实座位上方浮着队友微光：三米外后端头顶绿色脉动「迁移脚本跑通中」，两米外设计是黄色「可打断」；看向他一秒，两人眼前同时亮起 ◈ ⬡ △ ⌘，报错胶囊沿空间抛物线飞进他的 Buffin 舱，他的 Agent 立刻接上你的调试上下文。 |
| 同屋乐队 BandRoom + CueNet：四城乐手的低延迟 MR 排练舱与无声眼语 cue 协议 | 21.4 | 你在杭州客厅弹吉他，眼前真实茶几上方浮着成都贝斯手的第一人称指板窗，和弦严丝合缝；你看鼓手一眼，他眼前的全息谱自动跳到副歌并浮出四拍倒计时，贝斯手口袋里的手机同时震动、排练室灯从蓝转红——最吵的排练室也不用喊副歌进。 |
| 手语桥 SignBridge：26 关节手追踪加端侧 NPU 的双向手语无障碍会议与课堂 | 21.0 | 你说「这句周五能上线吗」，桌边全息手语者立刻比出这句话；听障同事用手语回答「可以但要加两个人」，头显一秒转成文字与语音进飞书会议——字幕解决听，手语桥补上说，全程离线、不用预约远程手语译员。 |

> 备注：
> - 候选首位 **飞书空间画布 Spatial Lark Canvas（24.3）** 与 Top 7 飞书圆桌、Top 9 PeelBoard 同属「空间共编画布」底座，建议作为 c1/c10 的 CRDT 共编内核与写回层，而非独立立项；**借眼 Spatial Ink Relay（24.2）** 是 PeelBoard 的「第一人称远程专家」变体，可共用 boardd 与深度反投影管线。
> - **上下文脐带（23.9）/ 会议胶囊（23.0）/ 三体链路 MindMesh（22.9）/ 目光邮局（21.5）** 构成「Agent 上下文共享」簇，与 Top 2 Meeting Sentinel、Top 8 Meeting Strata 是同一上下文总线的不同形态；建议先以 Meeting Capsule 作为统一容器格式（与 DockPortal/Strata 会议包同 schema），MindMesh 的对视握手与同意环作为协议增强。
> - **手语桥 SignBridge（21.0）** 社会价值高但手语识别/生成模型与语料门槛大，建议作为 HoloVoice 无障碍路线的研究分支，先做「语音→全息手语 avatar」单向。
> - 音乐类候选（环形乐厅 23.7、同屋乐队 21.4）与 `mr-games.md` 的 Echo Garden Ensemble 同属空间音乐协作簇，可跨文档合并路线。

---

## 4. 组合与落地路线建议（赛期视角）

1. **先打公共底座（Day 0，半天）**：统一四件契约——① HoloVoice `caption-cast` 字幕广播 schema（speaker/ts/锚点/原文译文）；② `spatial-seats` 座位与锚点层（房间标定、WorldAnchor、One-Euro 胸上锚点、HRTF 方位）；③ 配对同步框架（mDNS + 6 位码 + X25519 + WS 操作日志，从 gazedropd/netdeck 同构复制 `dockportal-bridge`/`boardd`）；④ OpenLark 写回审批门（dry-run → 凝视/捏合授权 → MCP 审计）。所有 Top 点子共用，避免每个 App 各造一套。
2. **王牌主攻（3 天）**：**DockPortal（c7）** 做完整闭环并录制主演示。它独占 HDMI 视频输入硬件杠杆、链路全部真机验证、同时是 c1/c2/c10/c21 的源层，一个项目带动整张地图；MVP 坚持 MS2130 UVC 主路径保确定性，dock DP_IN 做探测增强。
3. **效率与传播双弹（各 1–2 天切片，可并行）**：**Meeting Sentinel（c4）** 做「点名才打断 + 审批回飞书」闭环，最契合 Agentic Workflow 评审与 Persona/MCP 叙事；**Babel Caption Field（c5）** 做「胸上双语气泡 + 手机扫码大字字幕 + 离线」切片，克隆音色坚决后置，专攻短视频传播。**NotifyNebula（c16）** 单人零同伴门槛，适合另一个 Agent/成员并行出 demo。
4. **垂直储备与组合拳**：**Shadow Defense（c18）** 可行性最高、毕业季确定性流量，适合作为「零风险高质量」备选主攻；**PeelBoard（c10）** 出 GIF 名场面并教育双受众；**GazeStage（c22）** 只做 FanForge 道具投递 + 空间弹幕切片；**Sofa Co-seat（c21）** 只做「主机巨幕 + 高光胶囊」。旗舰 **Feishu Roundtable（c1）** 与 **Meeting Strata（c2）** 以 c7 的会议包为源、以 c5 的字幕为层，赛期交付单会议室/单场妙记切片，完整愿景进视频与路线图。
5. **统一安全与合规叙事**：飞书/OLK 所有写操作统一「dry-run + 显式授权 + 审计」；通知监听与 ADB 自动化做商店版/开源侧载分级；语音克隆与连麦录音设同意门与入会声明；会议音视频默认本地处理；演示环境使用自建测试飞书群、模拟通知源与公开/自建视频源，不在评审现场触碰真实企业会议与家人设备。

---

## 5. 主要公开依据（仓库、API 与协议）

- `Boulea7/pico-space-pro-kit`：README、`skills/spacepro/SKILL.md`（CLI/MCP 契约与安全铁律）、`cmd/spacepro/main.go`（模块注册）、`internal/xr/dev_perf_workspace.go`（`xr dock-status` 查 `DP_IN0/DP_IN1`）、`internal/xr/xr.go`（`xr capture-shot/capture-video/interact/scene-inspect/a11y-audit/app-function/spatialml`）、`internal/captions`（`captions status/speakers/enroll/stream/run`，HoloVoice `:9488` WS 客户端）、`internal/adb`（mDNS/connect/shell/input/push/install）、`internal/cast`（scrcpy 与 `:3342` 4K HTTP-FLV、`--no-audio` 守卫）、`internal/gaming`（`audit/controller-check/uvc-check`）、`internal/gazedrop`、`internal/netdeck`、`internal/offline`（`sideload` 16KB ELF 预检、`tunnel --profile openlark|persona|buffin|...`）、`internal/mac`（`audio-guard`）、`internal/system`（`audio-doctor/phantom-fix`）、`docs/PLAYSTATION_AND_BEYOND_VISION.md`（官方坞 DP/HDMI 输入与 MS2130 UVC 双路径、HDCP/供电/插拔避坑）、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/SPATIAL_DEV_ROUTES.md`、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`、`docs/SM8850P_OFFLINE_BENCHMARKS.md`、`docs/CONTROLLERS_AND_TRACKERS.md`、`docs/APP_FUNCTIONS_CATALOG.md`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`。
- `Boulea7/holovoice-xr`：README 与引擎栈（sherpa-onnx 静态 AAR、ten-vad/Silero、SenseVoice/X-ASR、CAM++ 192 维声纹、HY-MT1.5-1.8B、AudioRecord/Oboe 前台麦克风守护、说话人锚定字幕 WS/SSE、Piper TTS、`:9488` 与 mDNS `_holovoice._tcp`）。
- `Boulea7/gazedrop-xr`：README、`:9499` 凝视投递协议、`gazedrop://beam` 深链、mDNS + 6 位配对 + WS/TLS + SHA-256 + 24 小时收件箱/回执。
- `Boulea7/netsight-mr`：`docs/PROTOCOL.md`（netdeck-bridge `:9477` v0.2.0：配对/scope/anchors/actions/审计）与桥接框架，可同构复制为各领域 Go 守护。
- OpenLark / `olk` 本地飞书服务：`list_meetings`、`read_minutes`（说话人分段与时间戳）、`get_meeting_insights`、`get_inbox`、`list_conversations`、`get_conversation_brief`、`search_messages`、`search_document_page`/`read_document`、`harvest_context`、`search_people`、`reply_to_message`、`write_api`（仅两个写状态工具，dry-run + 显式授权）。
- PICO 官方公开资料：PICO Space Pro / PICO OS 6 / Android 16、OpenXR 扩展（眼动/ETAF、26 关节手追踪、彩色透视、dToF、Scene Mesh/Plane、Spatial Anchor/WorldAnchor 持久化、深度遮挡、空间音频、`XR_BD_body_tracking`/`XR_PICO_body_tracking2`）、PICO Spatial SDK / Spatial Compose（Full Space、Volumetric、手势与空间墨水）、WebSpatial（React）与浏览器 WebXR、SpatialML（`com.pico.spatial.ml:securemr`/`readback`）与 LiteRT/LiteRT-LM/QNN 端侧推理、PICO Connect 最多 3 块 4K90 Mac/Windows 虚拟屏、官方拓展坞 DP/HDMI/全功能 USB-C 视频输入、Motion Tracker 与 HyperSense 触觉。
- 公开协议与开源项目：Android Debug Bridge（无线调试 `_adb-tls-connect._tcp`、`settings put secure enabled_notification_listeners`、NotificationListenerService/RemoteInput、`uiautomator dump`、`am start` deep link、`screenrecord`）、UVC / MS2130（`CONFIG_USB_VIDEO_CLASS`、YUY2 1080p60）、HDMI/DP Rx 与 HDCP、ScreenCaptureKit 与 CoreAudio 环回、BlackHole 虚拟声卡、WebRTC/RTMP/MediaCodec H.265、mDNS/DNS-SD、WebSocket/SSE、X25519/TLS、Tailscale、sherpa-onnx、CAM++、SenseVoice、HY-MT、whisper.cpp/whisper-large-v3-turbo、Ollama/MLX、llama.cpp、LiteRT-LM、Qwen2.5、ONNX Runtime、PP-OCR、OpenCV（帧差/矢量化/`findHomography`/AprilTag）、One-Euro 滤波、CosyVoice/GPT-SoVITS、Piper/Kokoro TTS、MediaPipe、Yjs/CRDT、B 站/抖音/YouTube 弹幕公开接口。
