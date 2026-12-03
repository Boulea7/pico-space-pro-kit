# 跨设备生态领域头脑风暴：iPhone/Mac/Apple Watch 联动解锁、1Password、PS5/Switch/Xbox 串流与手柄、多机舰队与手机遥控器的 PICO Space Pro 机会清单

> 领域：**跨设备生态 —— iPhone / Mac / Apple Watch 联动解锁与凭据、1Password、PS5 / Switch / Xbox 串流与手柄、Windows 与多台 Mac 舰队、手机作为遥控器**
> 目标设备：**PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体；眼手交互为主，手柄与腰带配件）**
> 成文日期：2026-12-04
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit`、`Boulea7/netsight-mr`、`Boulea7/holovoice-xr`、`Boulea7/gazedrop-xr`、`Boulea7/neon-coaster-xr`、`Boulea7/persona`、`Boulea7/buffin`、`Boulea7/open-lark`）、PICO 官方公开开发者文档、Apple / Microsoft / Sony / Microsoft / Nintendo 公开机制与各协议、开源项目的公开资料；不含任何个人信息、内网地址、设备别名、序列号或凭据。文中机群一律以「多台 Mac / Windows 主机」泛指。
> 评分来源：跨设备领域 70 余个原始候选经合并去重为 25 个成案（Top 10 融合簇 + 其余 15 候选），由 14 类角色（独立游戏开发者、PICO 系统工程师、B 站科技区头部 UP 主、主播/虚拟主播、安全研究员、开源项目维护者、音乐人、智能家居发烧友、VR 健身爱好者、应用商店编辑、大赛评委、产品经理、程序员、硬核极客）加权评审后的融合排序。

---

## 0. 领域洞察：跨设备不是「再做一个手机 App」，而是给五个成熟设备装一个空间编排层

跨设备是本次 brainstorm 中候选最密、合并簇最大的领域：最大的一个簇（窗舰队）合并了 10 个原始点子，Pocket Deck、主机回廊、GazeVault 各合并 7 个，守夜环合并 5 个。密度高的原因很简单——**「手机、手表、电脑、主机、手柄怎么和头显协作」是每个 PICO 用户戴上头显后的第一小时就会撞到的摩擦**：头显里打中文要戳虚拟键盘、密码和验证码在 iPhone 上、PS5 在客厅电视旁、Mac 有好几台、手柄配对了头显就没法给主机用。

但这个领域最容易做错的方向，是把它理解成「给 iPhone 再写一个遥控 App」。真正的结构性事实是：

1. **上下文是碎的**。iPhone 是验证码、通知、1Password 批准与 Face ID 信任域；Apple Watch 是手腕检测的近距存在令牌、表冠旋钮与 Core Haptics；Mac/Windows 是生产力与 Agent 运行面；PS5/Switch/Xbox 是游戏与手柄生态。每台设备有自己的屏幕、输入、账号体系和信任边界。用户在头显里要在十几个 Android App 之间切换，「我现在在看哪台机器、想控制哪台」没有统一路由——眼球天然就是这个路由键，却没有一层把 gaze target 翻译成设备意图。
2. **输入是碎的**。头显内文本输入是所有 MR 生产力场景的头号痛点（`adb input text` 不支持非 ASCII，中文拼音必须走 IME 或主机事件）；PICO 手柄按键有限且没有键盘；手机有多点触控、陀螺仪、振动但屏幕在头显视野之外；Apple Watch 有表冠、IMU、心率和触觉但屏幕极小；DualSense/Xbox/Switch Pro 有完整按键与力反馈却属于主机。五种输入能力分散在五个设备上，缺一条统一事件总线。
3. **信任是碎的**。联动解锁、`op` 取密、1Password SSH 签名、`sudo`、Windows UAC、Agent 的 `--allow-write`、外发消息，全部跨越设备信任边界。Apple 的安全模型是硬边界：Watch 解锁 Mac 走官方 Auto Unlock / `pam_tid`，1Password 的 Watch 双击只批准 1Password 自身请求，Face ID / Secure Enclave 不可绕过；iPhone Mirroring 与实体 iPhone 互斥。任何方案的正确姿态都是**编排官方链路 + 增加独立信任域副签 + 只做审计与短 TTL 令牌**，而不是「破解联动」。2026 年 AI Agent 拥有写权限后的权限焦虑，让这层信任仲裁从配套功能变成了核心产品。

PICO Space Pro 恰好持有四张 Apple 生态内被封死、而在这台设备上已真机核验的牌：

- **开放的原始眼动**：`XR_EXT_eye_gaze_interaction` + `XR_PICO_eye_tracking` + Spatial SDK `EyeTrackingProvider`，在授予 `EYE_TRACKING` / `ETFR` 危险权限后对侧载 Full Space 应用开放约 60Hz 注视射线、眨眼与眼部参数；而 Vision Pro 上消费级 App 无法读取原始注视点（只有系统代渲染的悬停反馈）。这是「眼动出过头显喂给 VTuber / 上下文路由 / 审批」的独占通道。
- **自由侧载 + 内核外设基线**：免签名侧载任意 arm64 APK（Chiaki-ng、better-xcloud、Moonlight/Artemis、自研 PWA 壳、Autofill/IME/Accessibility 服务）；内核已核验 `CONFIG_HID_PLAYSTATION=y`、`CONFIG_PLAYSTATION_FF=y`、`JOYSTICK_XPAD`、`hid-nintendo`、`CONFIG_UHID=y`、`CONFIG_INPUT_UINPUT=y`、`CONFIG_USB_VIDEO_CLASS=y`、`CONFIG_BT_HIDP=m`，DualSense（`054c:0ce6/0df2`）、Xbox（`045e:0b12`）、Switch Pro（`057e:2009`）蓝牙/USB-C OTG 直连与力反馈可用，HyperSense 宽频 LRA 覆盖 50–500Hz。
- **三路视频入口 + 官方多屏**：PICO Connect 把每台 Mac/Windows 投为最多 3 块 3840×2160@90 H.265 虚拟屏（有三屏现场报告与 `display-check` 对齐手段）；官方拓展坞 DP/HDMI/全功能 USB-C 系统级输入（`spacepro xr dock-status` 可读源状态）；MS2130 UVC 采集棒把 Switch/老设备变成低延迟窗。
- **现成的 Agent 优先控制面**：`spacepro` 静态 Go CLI + 64 项 MCP 工具（36 项只读）、读写分级、`--dry-run`/`--confirm`、退出码契约与默认脱敏；四层无线桥（`127.0.0.1:15555` ADB、`spacepro-sshd :2222` 支持 `ssh -R`、tailcat WireGuard 回环、Android 16 无线调试 mDNS）；cast 4K HTTP-FLV `:3342`；NetSight `:9477`（mDNS/配对/锚点/actions 安全框架）、HoloVoice `:9488`（离线 ASR/字幕）、GazeDrop `:9499`（凝视投递与 X25519 同意门）三个伴侣服务全部在跑。

**因此本领域的机会排序遵循三条判据**：

- **协议复用度决定赛期生死**：Top 10 中 9 个能直接挂靠 `spacepro` MCP 契约或三个伴侣服务的既有协议；手机侧统一走「扫码 + LAN HTTPS/WS + mDNS 发现 + 六位配对码 + 断线重连」的 PhonePads/Deck 模式，3 天内可做出「30 分钟无崩溃完整闭环」。
- **第一帧奇观 + 30 秒可懂闭环决定传播**：真实客厅里小兵躲到真沙发后面、三主机化作锚在电视柜的百寸传送门、凝视登录框半秒密码注入、摘镜 3 秒五机全锁——都是一眼看懂、捏合即改、改完回验的演示。
- **信任与合规决定能否长期存在**：凭据类功能明文永不进头显/录屏，解锁类 Zero Bypass 只编排官方链路，所有写操作走白名单 + 分级确认 + 只增审计；手机 PWA 是与头显隔离的独立信任域，Face ID / WebAuthn 副签对 intent hash 签名。

一个贯穿性判断：**PhonePads 协议与 Pocket Deck 的「MCP 上下文皮肤」是本领域的公共控制面**——c16 的手机控制器、c5 的掌心遥控台、c13 的眼神 KVM 输入路由、c11 的直播控制台共用同一套「手机事件 → WS 网关 → spacepro MCP/ADB/app-function/主机 agent」契约；**Consent Broker（c2）与守夜环（c1）构成信任底座**，GazeVault（c3）与幻影 iPhone（c4）是凭据/验证码的两条投递面；**Console Atrium（c8）是电影级旗舰演示**，**EyeAvatar（c12）与 SightRead（c4 的 OCR 面）是 PICO 相对 Vision Pro 的独占能力王牌**；而 **c16 客厅军团是综合最均衡、最像冠军作品的主攻**——它同时命中比赛获奖、短视频病毒传播、付费游戏与开源 SDK 生态。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、跨圈传播力、评委记忆点 |
| **feasible（3 天可行性）** | 对现有公开仓库栈的复用度、API/SDK 成熟度、硬件依赖、真机验证状态 |
| **value（用户/生态价值）** | 真实人群频次与痛点强度、比赛创新分、开源生态杠杆、付费/上架前景 |

下文 Top 10 按总分降序；每个点子给出评分明细、卖点、用户、眼手体验流程、技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

---

## 2. Top 10 点子详案

### Top 1 · 客厅军团·PhonePads Arena：扫码即玩的 MR 派对，手机是军团指挥部或体感手柄

**编号 c16 ｜ 总分 27.1/30（wow 9.6 · feasible 8.0 · value 9.5）**

- **一句话卖点**：一个人戴 PICO 把真实客厅变成深度遮挡的 MR 战场（小兵会躲到真沙发后面），最多八台 iPhone/安卓扫码零安装当指挥台或体感手柄，朋友攥着 DualSense/Xbox/Switch Pro 加入同屏英雄；全离线局域网、30 秒开局，是最容易在短视频里病毒传播的派对形态。
- **目标用户**：独立游戏开发者与空间游戏团队（可直接复用已有多款深度遮挡小游戏技术栈与 Neon Coaster 的 Night-City 美术）、赛博朋克 2077 粉丝与派对玩家、B 站/抖音游戏区 UP 主与展会 Booth、大赛评委、愿意为派对游戏付费的家庭用户；PhonePads 协议的开源生态受众（任意空间 App 的多人输入 SDK 使用者）。

**核心体验流程（眼手交互）**

1. **开局建场**：PICO 端侧载原生 OpenXR + Spatial SDK 游戏 APK 启动，先用 `XR_META_environment_depth`（Sony IMX611 dToF）+ Scene Mesh/语义标签识别沙发、桌子、墙、地面，建立持久 Spatial Anchor；玩家凝视地面空位捏合确认「战场原点」，系统把战场坐标系焊到真实客厅，深度缓冲开启正确遮挡。
2. **扫码入座**：头显 App 或 Go 桥内嵌 HTTP+WebSocket 服务，空间面板显示二维码（指向移动网页，`com.picoxr.qrcode` 扫码入口或手机直接扫屏）；手机浏览器打开即 PWA，LAN mDNS（`_phonepads._tcp`）自动发现房间，输入/扫码六位房号配对，令牌绑定局域网；最多 8 台，断线自动重连、状态回放。
3. **两种不对称身份**：`Pocket Legion` 模式下手机是私有俯视战术图——招募单位、画路径、陀螺仪倾斜放技能，最多 4 名指挥官各管一路；`PhonePads Arena` 模式下每台手机分配颜色与化身，Pointer Events 多点触控做虚拟摇杆与技能键，DeviceMotion 陀螺/加速度做转向、弹弓与瞄准（iOS 首次需手势授权），Android 用 Vibration API、iPhone 用极简个人签名伴侣 App 的 CoreHaptics 或视觉脉冲给反馈。
4. **眼手指挥 + 真手柄英雄**：PICO 玩家用眼动 + 裸手捏合/双 6DoF 手柄扮演巨型守护者（凝视目标区域 dwell 锁定、捏合投放技能）或建造防御；本地沙发玩家把 DualSense/Xbox/Switch Pro 经蓝牙或 USB-C OTG 接 PICO（内核 HID 与力反馈已核验），作为额外英雄角色，HyperSense 50–500Hz 触觉给命中反馈。
5. **真实家具参战**：战场单位与弹道按真实表面放置，OpenXR 深度扩展做遮挡与碰撞——单位被真沙发挡住、弹道被真桌子截获、真实的手和杯子插进战场时正确穿插；端侧 NPU/sherpa-onnx 可选跑语音指令（「全军冲锋」），HoloVoice 式字幕把口令钉在空间中。
6. **观战传播与结算**：手机控制台负责切机位、开局、结算；`spacepro cast flv-start` 的 4K FLV（`:3342`）经 OBS/ffmpeg 或 PICO 投屏到客厅电视/笔记本；赛后一键导出 SpatialMP4/环拍视频，高光片段经 GazeDrop 投递；同一 PhonePads 协议反哺生态（给 Pocket Deck 做手机虚拟键盘输 PSN、给窗舰队做备用触控板、向任意空间 App 输出多人输入 SDK）。

**技术方案**

- **游戏客户端**：Unity 6 Spatial/OpenXR（`com.bytedance.pico.xr` 6.3.x）或 Kotlin Spatial Compose 6.3.4 + 原生 OpenXR；深度遮挡用 `XR_META_environment_depth` + `XR_KHR_composition_layer_depth` + `XR_EXT_spatial_mesh_tracking`/`XR_FB_triangle_mesh`；持久锚点用 PICO Spatial Anchor（跨重戴恢复战场）；战场单位/弹道与 Mesh 做射线求交与碰撞，深度测试保证真实家具遮挡。
- **手机控制器**：React/Vite 单页 PWA（复用 `examples/webspatial-react` 同构前端工程经验）；WebSocket JSON 协议（`hello/pair/state/input/haptic/leave`），服务端 Go 内嵌（新仓 `phonepads-arena` 的 `bridge`），mDNS 广播 + 六位房号 + 配对令牌；Pointer Events（`pointerdown/move/up` + `setPointerCapture`）实现多点摇杆；`DeviceMotionEvent`（iOS 13+ 需 `DeviceMotionEvent.requestPermission()` 手势授权）；`navigator.vibrate`（Android）；iOS 触觉可选一个极薄的原生伴侣 App（CoreHaptics + 局域网 WS）或退化为屏幕脉冲/声音。
- **手柄接入**：复用 `spacepro gaming audit/controller-check` 与 `scripts/install-gaming-apks.sh` 核验过的内核 HID/keylayout 基线；Android `InputDevice` 热插拔按 VID/PID（`054c:0ce6/0df2`、`045e:0b12`、`057e:2009`）识别；Unity 旧 Input System / 原生 `MotionEvent` 读轴与按键，力反馈走 `VIBRATION_OUTPUT`/`xrApplyHapticFeedback`（PICO 手柄）与 Android `Vibrator`/`InputDevice` 震动（传统手柄 `PLAYSTATION_FF`/`JOYSTICK_XPAD`）。
- **语音与字幕**：复用 HoloVoice 的 sherpa-onnx 离线通道（TEN-VAD + SenseVoiceSmall）做 3–5 个战术热词识别，结果作为游戏事件；字幕 WS 可选。
- **传播链**：`spacepro cast flv-start --transport wifi` 拉设备 4K HTTP-FLV，Mac 侧 ffmpeg/OBS 收流推 B 站/抖音或录 SpatialMP4；手机控制台的切机位指令经 WS 网关调 `spacepro xr capture-video` 或游戏内相机状态。
- **稳定性**：长驻服务先跑 `spacepro system phantom-fix` 解除 Android 16 进程上限；WS 心跳 + 指数退避重连 + 状态快照重放；最多 8 客户端的消息合并与输入插值（客户端预测 + 服务端权威）。

**MVP 范围（1–3 天）**

- Day 1：单场景 MR 战场切片——深度网格 + 手动标定战场原点 + 20 个单位按地面/桌面放置 + 深度遮挡（真沙发挡单位）；Go 内嵌 WS 服务 + React PWA 扫码配对 + 一台手机的虚拟摇杆/技能键驱动一个指挥官单位。
- Day 2：Pocket Legion 战术图模式（手机俯视路径绘制 + 一个陀螺仪倾斜技能，iOS 授权流程跑通）+ 第二/三台手机加入（颜色化身、断线重连）+ 一个 DualSense 经 OTG/蓝牙接入作为英雄角色与命中震动。
- Day 3：完整一局循环（开局→3 波进攻→结算）+ 手机控制台切机位 + `cast` FLV 录 60 秒高光 + 30 秒演示脚本（扫码→布阵→真沙发遮挡→八机混战→结算），跑通 30 分钟无崩溃；PhonePads 协议文档与一个最小 SDK 示例页。

**惊艳点**：真实客厅被深度遮挡的 MR 战场里小兵会躲到真沙发后面、真实的手和杯子插进战场；最多 8 台 iPhone/安卓扫码零安装当指挥台或体感手柄，朋友还能攥着 DualSense/Xbox 同屏——全离线、30 秒开局、天然多人笑料，是全部候选中短视频与展会 Booth 双刷屏概率最高的派对形态（wow 9.6），且 PhonePads 协议可沉淀为跨 App 的多人输入 SDK。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 最多 8 台手机 WS 同时输入的稳定性与同步手感 | 服务端权威 + 输入插值 + 消息节流（30Hz 输入、状态 15Hz 广播）；MVP 先保 4 台流畅，8 台做压测；断线快照重放 |
| iOS DeviceMotion 授权与后台/锁屏限制 | 首次交互内请求权限；PWA 保持前台全屏（添加到主屏幕）；陀螺仪失败降级纯触控 |
| 深度遮挡/碰撞在复杂客厅的误差 | 战场玩法以「表面放置 + 深度测试渲染遮挡」为主，碰撞用简化代理体；标定允许玩家微调原点与表面高度 |
| 蓝牙单 radio 同时连多只手柄与手机桥的带宽/角色冲突 | 手机走 Wi-Fi LAN 不占蓝牙；手柄优先 USB-C OTG（尤其多只），蓝牙手柄数量实测分级；`controller-check` 先验 |
| 派对场景对网络/路由敏感（现场 Wi-Fi 隔离客户端） | 头显/Go 桥开本地热点或直连路由 + mDNS；文档给出「无路由器」热点模式；配对码兜底手动输 IP |
| 游戏上架审核（多人/UGC/支付） | 比赛与开源版侧载分发；商店版做单机 + 本地多人，手机控制器作为局域网配件不涉及账号 |

**挂靠项目 / 新仓库名建议**：游戏技术栈与深度遮挡经验挂靠现有空间小游戏序列（`examples/orbit-courier` 等与 `Boulea7/neon-coaster-xr` 的交互/美术/计时模板，Night-City 风格资产可复用）；桥接、cast、无线隧道与 MCP 并入 **`pico-space-pro-kit`**（新增 `internal/phonepads` 与 `spacepro phonepads ...`）；独立产品新仓建议 **`phonepads-arena`**（PICO 游戏 APK + `phonepads-pwa` 手机端 + Go bridge，服务端口 `:9610`，mDNS `_phonepads._tcp`）；协议单独沉淀为 **`phonepads-protocol`**（JSON Schema + 多语言客户端），供 c5/c8/c13 与任意空间 App 复用。

---

### Top 2 · Pocket Deck 掌心遥控台：iPhone 零安装 PWA，界面随视线变形

**编号 c5 ｜ 总分 26.5/30（wow 8.5 · feasible 9.0 · value 9.0）**

- **一句话卖点**：iPhone 用 Safari 打开局域网地址并加到主屏幕，就变成 PICO 的上下文遥控器：看主机它是手柄台，看密码卡它是批准键，看终端它是中文全键盘，看 DAW 它是混音台——手机按钮、头显手势与 AI Agent 调的是同一套 MCP 工具。
- **目标用户**：独立游戏开发者与空间 App 开发者（需要手机输入/调试面）、B 站科技区 UP 主（快剪蒙太奇主角）、有 PS5/Switch/Xbox 的玩家（手机虚拟手柄/键盘输 PSN）、VR 健身爱好者（体感遥控）、开源项目维护者（PhoneDeck 式社区遥控器）、音乐人（MIDI 垫/推子）、主播/虚拟主播（GazePad 弹幕与场景控制）；所有「戴头显时不想戳虚拟键盘」的普通用户。

**核心体验流程（眼手交互）**

1. **扫码配对**：PICO 端 Deck 应用或 `spacepro deck` 服务在空间面板显示一次性六位码与二维码（`com.picoxr.qrcode` 能力 / pico-cli QR）；iPhone Safari 或安卓 Chrome 扫码打开 `https://<lan-ip>:9611`（自签证书或 mDNS 主机名），输入六位码配对；PWA「添加到主屏幕」全屏运行，免 App Store、免开发者账号、免 7 天重签；跨网段走 Tailscale/tailcat/WireGuard。
2. **视线上下文推送**：PICO 端以 10–30Hz 把当前 gaze target 的 ID/类型/上下文状态（当前聚焦的空间窗、App、输入框、设备锚点）经 WS 推给手机；手机 PWA 按上下文自动换皮——聚焦终端出中文全键盘，聚焦游戏门户出手柄台，聚焦密码卡出批准键，聚焦 DAW 出 MIDI 垫与推子。
3. **触控板与键盘**：页面提供多点触控板（相对/绝对指针、双指滚动、捏合）、全键盘、压感（`PointerEvent.pressure`/Force Touch 网页降级）、DeviceMotion 陀螺仪空中激光/体感；中文输入走两条落地路径：自定义 Android `InputMethodService`（经 `adb shell ime enable/ime set` 启用）配合 iOS 原生输入法正确提交拼音（绕开 `adb input text` 不支持非 ASCII 的坑），或 Mac 侧签名 Swift helper 用 CGEvent 注入 Unicode。
4. **事件三层落地**：头显空间 UI 走 `pico-cli app-function run`（14 包 294 项系统函数）与 ADB `input tap/text/keyevent`、系统剪贴板（`app-function clipboard`）；侧载 Android App 走侧载 UHID/UINPUT 虚拟鼠标/键盘/手柄（`CONFIG_UHID=y`/`CONFIG_INPUT_UINPUT=y`，shell 权限实测 `/dev/uinput`，失败降级无障碍服务 + 语义动作）；PICO Connect/Sunshine 里的 Mac/Windows 桌面走主机 agent 的 CGEvent/SendInput 或 Connect 反向控制通道。
5. **宏与场景**：可编排宏键与 MIDI 垫/推子，宏直接调 `spacepro` 的 wireless/gaming/netdeck/gazedrop/captions 原语；布局按办公/游戏/直播/音乐场景切换并云端（本地）保存；写操作在手机上二次确认，令牌绑定局域网。
6. **私密副屏与 Watch**：手机同时是带震动刻度的私密副屏（验证码、1Password 条目、通知、细粒度码率/BPM）；Apple Watch 用表冠/三键做滚动、确认、静音、切场景与触觉回执（可复用 Persona 生态已有的 WatchConnectivity 通道模式）。

**技术方案**

- **网关**：`pico-space-pro-kit` 新增 `internal/deck`（或 `phonedeck`）Go 服务，HTTPS + WebSocket（`:9611`，mDNS `_pocketdeck._tcp`），静态文件服务 React/Vite PWA；配对用六位一次性码 + 令牌（绑定 LAN 网段/设备指纹），写操作分级：只读事件直接转发，写/高危需手机端二次确认或复用 c2 Consent Broker 令牌。
- **MCP 同构**：Deck 不新造动作语义，按钮事件映射到 `spacepro_<group>_<subcmd>` 的 64 个工具契约（`mcp serve` 同一套 schema/退出码/脱敏）；手机按钮、头显手势、Claude/Codex/Persona/Buffin 调用同一动作面——Deck 只是 MCP 工具的「上下文皮肤」。
- **上下文协议**：PICO 端 Kotlin/Spatial Compose 用 `EyeTrackingProvider`/InteractionKit 的 gaze target 事件 + `XR_EXT_eye_gaze_interaction` 射线与空间窗求交，输出 `{targetId, kind, appPkg, bounds, context}` 到网关；网关广播给已配对 PWA；PWA 用布局 JSON（`layouts/office.json`、`gaming.json`、`music.json`、`stream.json`）渲染控件。
- **中文注入**：Android 侧自研极简 IME（`InputMethodService`，接收网关文本 commit，`InputConnection.commitText` 支持中文），部署用 `adb shell ime enable <pkg>/.<ImeService>` + `ime set`；iOS 侧 PWA 本身用系统输入法（文本经 WS 发到 Mac helper，CGEvent `keyboardEvent` 配合 Unicode 或剪贴板 + Cmd-V，20 秒清除兜底）；ADB 路径对 ASCII 用 `input text`，非 ASCII 一律走 IME/剪贴板。
- **虚拟外设**：Android 侧 UHID（`/dev/uhid`）创建虚拟鼠标/键盘/手柄设备，或 UINPUT（`/dev/uinput`）；无 root 时用 AccessibilityService（`ACTION_SET_TEXT`/`ACTION_PASTE`、手势分发）降级；PICO 端需声明对应权限并经 `spacepro system root-check` 探测能力。
- **MIDI/体感**：Web MIDI API（Chrome/安卓 WebView 支持）发 MIDI 消息到网关，网关经 Mac 桥（CoreMIDI）或 Android `android.software.midi` 路由到 DAW；DeviceMotion 数据映射为指针增量/激光坐标/陀螺仪手柄轴。
- **Watch**：watchOS 极简并发症/App 经 WatchConnectivity 或手表直连 LAN WS（与 c12 的 Watch 数据网关同构），表冠 `DigitalCrown` 事件 + `WKHapticType` 回执。

**MVP 范围（1–3 天）**

- Day 1：Go Deck 网关（HTTPS+WS+六位配对+mDNS）+ React PWA 骨架（扫码配对、触控板、全键盘、几个宏键）+ 事件转发到 `spacepro` ADB/app-function（先通 `input text` ASCII、`keyevent`、`app-function system status` 与一个宏调 `cast obs-doctor`）。
- Day 2：gaze 上下文推送 + 两套换皮布局（办公键盘台 / 游戏手柄台：十字键+ABXY+摇杆映射 `input keyevent`/UHID 或 Chiaki 按键）+ 中文注入一条链路（自研极简 IME commitText 或 Mac CGEvent Unicode 二选一跑通）。
- Day 3：宏编排（3 个可编辑宏，调 `gaming controller-check`/`netdeck discover`/`gazedrop send` 等原语）+ 手机震动刻度反馈 + 断线重连；Watch 只做一个表冠滚动/确认的静态并发症切片；录 60 秒「看终端→中文键盘；看主机→手柄台；看密码卡→批准键」换皮蒙太奇。

**惊艳点**：iPhone Safari 扫码加到主屏幕即零安装变成上下文遥控器，「看主机它是手柄台、看密码卡它是批准键、看终端它是中文全键盘、看 DAW 它是混音台」的随视线换皮蒙太奇天然适合快剪；更深的杠杆是手机按钮、头显手势与 AI Agent 共用同一套 MCP 动作——Deck 是整个跨设备域的生态枢纽（value 9.0、feasible 9.0，全案可行性最高之一）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 需部署 spacepro 桥，普通用户开箱门槛高 | 网关可内嵌 PICO 侧 App（头显自己开 HTTPS/WS），手机扫码直连头显 IP；Mac 主机控制才需要桥；提供 `spacepro deck serve` 一键与零配置热点模式 |
| PWA 在 iOS 上的能力限制（无 Web MIDI、后台 WS 断开、陀螺仪授权） | 核心触控板/键盘/宏不依赖受限 API；MIDI 与体感标注为增强；引导「添加到主屏幕」获得全屏与更稳生命周期 |
| 中文注入链路碎片化（IME 启用权限、Mac 辅助功能授权） | 三条路径分级：Android IME（头显内 App）、Mac CGEvent（需辅助功能授权，文档引导）、剪贴板粘贴兜底；每条都有回验 |
| 遥控器误触/恶意网页接入 | 六位配对 + 令牌 + LAN 绑定；写操作二次确认；网关只监听局域网/隧道，不暴露公网；PWA 来源固定 |
| 「手机当遥控」本身不新鲜，差异化被质疑 | 卖点不在遥控而在「gaze 上下文换皮 + MCP 同一动作面 + 零安装分发」；用换皮蒙太奇与 Agent 同控演示建立差异 |
| 自签 HTTPS 证书在手机上的信任麻烦 | 优先 mDNS + 局域网 HTTP（WS 明文仅 LAN + 配对令牌加密载荷）或用本地生成证书 + 扫码安装描述文件；文档给出权衡 |

**挂靠项目 / 新仓库名建议**：后端直接并入 **`pico-space-pro-kit`**（新增 `internal/deck`、`spacepro deck serve/pair/layout` 与 `spacepro_deck_*` MCP 工具，复用 64 工具契约与安全分级）；PWA 与布局编辑器新仓建议 **`pocket-deck`**（`deck-pwa` React/Vite + 布局 JSON + PhonePads 兼容协议，端口 `:9611`）；Watch 端可作为 `persona` 生态的 Watch 配套或独立 **`deck-watch`**；协议层与 c16 共用 `phonepads-protocol` 的输入消息 schema。

---

### Top 3 · EyeAvatar 瞳分身：PICO 眼动直接驱动 VTuber 眼球，Watch 心跳给情绪

**编号 c12 ｜ 总分 26.2/30（wow 9.7 · feasible 8.0 · value 8.5）**

- **一句话卖点**：你戴 PICO 时的真实视线就是虚拟主播分身的眼球追踪：盯着哪条弹幕，Live2D/VRM 分身就瞟向哪条并露出「注意到」的微表情；Apple Watch 的心率让它在打赏刷屏时呼吸变快、脸红出汗——凑齐眼动仪、面捕、心率外设要几千元，这一套是头显原生能力。
- **目标用户**：主播/虚拟主播（核心 persona）、VTuber 社团与中之人、直播技术爱好者、B 站/抖音虚拟区创作者、开源 XR 桥接社区；比赛中「独占能力 + 垂直付费市场」的差异化评委群。

**核心体验流程（眼手交互）**

1. **授权与校准**：侧载 EyeAvatar 桥接 APK，申请 `EYE_TRACKING`/`ETFR` 权限（文档已实测侧载 Full Space 可授权）；首次做一次注视校准（凝视空间中 5–9 个标记点），映射眼动射线到分身眼球参数；在 PICO 内打开 Spatial SDK 分身镜面板，主播在 MR 里实时看到自己的分身镜像。
2. **眼动出桥**：桥接服务以约 60Hz 读取 `EyeTrackingProvider` / `XR_EXT_eye_gaze_interaction` / `XR_PICO_eye_tracking` 的注视射线、眨眼与眼部参数，经 spacepro 无线桥（Wi-Fi ADB / `spacepro-sshd :2222` / tailcat 或 WebRTC DataChannel）送 Mac 融合服务；延迟与丢包在面板上实时显示。
3. **驱动分身**：Mac 融合服务把数据映射成 Live2D 的 `EyeBall X/Y`、`EyeOpen L/R`、`Blink` 参数，经 VTube Studio 本地 API（`localhost:27016` 插件协议）/OSC 注入；或经 VRCFT/OSC 驱动 VRM 分身；裸手 26 关节追踪映射分身手势与表情触发，腰部 Motion Tracker 可再接全身。
4. **Watch 情绪层**：Apple Watch 经 HealthKit 采心率/HRV，由 WatchConnectivity→iPhone 中继或手表直连局域网发到 Mac，驱动呼吸速率、脸红/汗滴/粒子与口型能量；心率基线与阈值在校准页设置。
5. **弹幕注视互动**：弹幕面板用 WebSpatial 实现，每条消息挂空间命中区；凝视某条超过 800ms（dwell），桥接发 `gaze-target` 事件，分身眼球与头部转向该方向并触发「注意到」微表情；该条可交给 HoloVoice 链路做语音朗读/翻译。
6. **开播与复盘**：一键启动桥接 + VTube Studio 配置 + 弹幕面板；直播流走既有 OBS/cast 链路；赛后导出眼动-弹幕互动时间线（哪条弹幕被凝视、分身反应）作为切片素材。

**技术方案**

- **眼动采集**：Kotlin Spatial Compose `com.pico.spatial.tracking:tracking` 的 `EyeTrackingProvider`（或原生 OpenXR `xrGetEyeGazeInteraction` + `XR_PICO_eye_tracking` 扩展）；输出 gaze pose（世界/局部射线）、eye openness、blink；60Hz 采样，时间戳用头显单调时钟；权限声明 `com.picovr.permission.EYE_TRACKING`（dangerous）与 `com.pico.xrpermission.ETFR`。
- **传输**：复用 kit 四层桥；新增轻量二进制/JSON over WebSocket（`:9612`）或 WebRTC DataChannel（弱网拥塞控制）；Mac 端 Go/Python 融合服务做 One-Euro 平滑、校准仿射映射（注视点→Live2D 参数空间）、眨眼去抖。
- **分身注入**：VTube Studio API（HTTP/JSON 本地端口，可请求参数注入/模型切换）或 OSC（UDP，如 ` /VTubeStudio/...` 与 VMC 协议）；Live2D Cubism 参数 `ParamEyeBallX/Y`、`ParamEyeLOpen/ROpen`、`ParamBlink`；VRM 走 VRCFaceTracking（VRCFT）的 OSC/Ext 模块或 VMC；手势用 `HandTrackingProvider` 26 关节 → VMC 骨骼/手势 blendshape。
- **Watch 数据**：watchOS HealthKit `HKQuantityTypeIdentifier.heartRate`/`heartRateVariabilitySDNN`，WatchConnectivity `WCSession` 传 iPhone 伴侣 App（或手表端 URLSession 直连 LAN WS）；iPhone 配套 App 或 WebSpatial 校准页负责网关、偏移校准与映射曲线调参；不采集生物特征原文，只传数值与派生情绪参数。
- **弹幕空间面板**：WebSpatial React（`examples/webspatial-react` 栈）渲染弹幕流，每条消息是带碰撞/命中区的空间元素；dwell 计时在端侧，事件经同一 WS 总线到 Mac。
- **独占性叙事**：仓库真机文档已确认 Vision Pro 消费级 App 禁止第三方读取原始注视点（系统只代渲染悬停反馈），「眼动数据出过头显喂给 VTube Studio」是 PICO 开放眼动 + 侧载桥的独占通道。

**MVP 范围（1–3 天）**

- Day 1：PICO 眼动桥 APK（权限 + 60Hz  gaze/blink 采集 + WS 发送）+ Mac 接收服务 + 校准映射；先用 VTube Studio 本地 API 驱动一个现成 Live2D 模型的眼球与眨眼，现场备妥模型与 VTube 环境。
- Day 2：弹幕 WebSpatial 面板（静态/模拟弹幕 + 真实 B 站弹幕可选）+ dwell 800ms → 分身转头/瞟眼 + 微表情触发；HoloVoice 朗读一条弹幕的链路接通。
- Day 3：Apple Watch 心率切片（一个 Watch 并发症/iPhone 网关发心率 → 驱动呼吸/脸红参数其一）+ 延迟/丢包仪表 + 60 秒演示切片（盯弹幕→分身瞟过去→打赏刷屏心率升高脸红）；26 关节手势映射只做 1–2 个触发手势。

**惊艳点**：真实眼动约 60Hz 驱动 Live2D/VRM 眼球、盯着哪条弹幕分身就瞟向哪条并露出微表情、Watch 心率驱动脸红出汗——15 秒切片即可在 VTuber 圈刷屏；凑齐眼动仪、面捕、心率外设要几千元，而这一套是头显原生能力，且是 Vision Pro 封锁下的独占通道（wow 9.7，全案最高之一）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 现成 Live2D 模型与 VTube Studio 环境需现场备妥，演示机环境不一致 | 提前在演示 Mac 装好 VTube Studio + 一个免费模型 + 预设参数映射；MVP 自带一个最简参数模型兜底 |
| 眼动标定漂移、60Hz 桥延迟影响「瞟弹幕」跟手 | 5–9 点校准 + One-Euro 平滑 + 漂移一键重校；dwell 事件用端侧判定只传离散事件，连续眼球参数做插值 |
| Watch 心率链路依赖 iPhone/Watch 配对与 App 签名 | 心率作为增强层；MVP 核心（眼动→眼球→弹幕）不依赖 Watch；Watch 可用模拟器/手动滑块演示情绪映射 |
| 眼动数据隐私敏感（注视内容可推断兴趣） | 数据仅局域网传输、Mac 本地映射、不上云；提供「只传眼球参数不传 gaze 目标内容」模式；校准不存生物特征 |
| VTuber 市场受众基数小于大众游戏 | 定位精准垂直市场 + 开源桥接社区（EyeAvatar Bridge 可支持任意 OSC 分身）；与 c11 直播舱捆绑作为主播套件 |
| 侧载桥在 PICO OS 升级后权限/扩展变化 | 以运行时 `xrEnumerateInstanceExtensionProperties` 与权限实测为准；桥接做能力探测与降级（ETAF/InteractionKit 悬停事件） |

**挂靠项目 / 新仓库名建议**：眼动桥与 Mac 映射新仓 **`eyeavatar-xr`**（PICO APK + `eyeavatar-bridge`，端口 `:9612`，含 VTube/OSC 适配器与校准工具）；弹幕字幕复用 **`holovoice-xr`**；Watch 网关复用 `persona` 生态已有的 WatchConnectivity/HealthKit 模式（可作为 `persona` 的 EyeAvatar 模块或独立 `eyeavatar-watch`）；弹幕面板可并入 c11 Stream Cockpit 的 WebSpatial 面板。

---

### Top 4 · 主机回廊 Console Atrium·Orrery：PS5/Switch/Xbox 三机空间传送门与存档星

**编号 c8 ｜ 总分 25.4/30（wow 9.4 · feasible 7.0 · value 9.0）**

- **一句话卖点**：PS5、Switch、Xbox/Windows 各占一块用 dToF 锚在真实电视柜方位、被沙发茶几正确遮挡的百寸巨幕；摄像头认出你拿起哪只手柄或视线停在哪颗主机星，对应门户自动前推、唤醒、切源、接管震动，旧会话缩成实时小星球等你回来；扫一眼游戏架还能直接续玩存档。
- **目标用户**：PICO 系统工程师与 MR 技术爱好者、B 站科技区头部 UP 主（旗舰演示素材）、拥有 PS5/Switch/Xbox 中两台以上的核心玩家、赛博朋克美学粉丝、应用商店编辑与大赛评委；客厅游戏家庭。

**核心体验流程（眼手交互）**

1. **建廊与锚定**：首次布置时凝视真实电视柜上每台主机的位置（或用 dToF + Scene Mesh 拟合电视柜平面），捏合放置「主机 orb」与游戏架锚点；三个 Portal 用持久 Spatial Anchor 钉在对应主机方位，跨重戴恢复「影院位」；`spacepro xr scene-inspect` 校验窗位姿。
2. **三源就位**：PS5 走侧载 Chiaki-ng/PXPlay（局域网 Remote Play + 远程唤醒，DualSense 直连）；Xbox 走 better-xcloud/Greenlight 或官方远程玩 APK；Windows 游戏 PC 走 Artemis/Moonlight + Sunshine（4K HEVC/AV1）；Switch 与零延迟场景走官方拓展坞 DP_IN/HDMI 系统级输入（`spacepro xr dock-status` 读源状态）或 USB-C MS2130 UVC 采集棒（`gaming uvc-check` 已校验）；`scripts/install-gaming-apks.sh` 一键侧载。
3. **目光/手柄选门**：调度层融合 Android InputDevice 热插拔与已配对 HID 列表按 VID/PID 判定当前手柄；与 `XR_PICO_camera_image` + SpatialML RelaxMR 在 Hexagon NPU 跑的轻量手柄识别模型（白 DualSense/黑 Xbox/Switch Pro 配色轮廓）双重触发——拿起/凝视某主机 1–1.2 秒，对应 Portal 的 Z 轴前推成弧形 Planar 巨幕，其余缩为带周期缩略图的 orb。
4. **自动接管**：选中门户自动切换手柄 profile（十套 Xbox keylayout、DualSense/Switch Pro 映射）、切换 Android AudioFocus 与空间声像；`spacepro gaming controller-check` 自动处理手柄插入劫持 `STREAM_MUSIC` 静音的已知坑；经 netdeck/Chiaki 做 WoL/PS5 UDP 唤醒；HDMI/UVC 路径下真实手柄继续直连主机保持零延迟，PICO 负责画面音频与切源（局域网可控 HDMI 切换器或坞输入切换，状态回读确认）；串流路径手柄配对 PICO 由客户端原生转发。
5. **存档星 ShelfGhost**：游戏架封面/卡带经 NPU 检测与嵌入匹配，封面指纹库由 Mac 编排器用 PSN/Xbox 账号公开 API 与 Switch 清单预建；卡面显示奖杯/时长/自记续玩史；dwell + 捏合触发三机唤醒与 HDMI 矩阵切源，巨幕停在上次进度。
6. **直播层叠加**：WebSpatial 弹幕/礼物面板、HoloVoice 双语字幕挂下缘、EyeAvatar 分身小窗、OBS 场景经 MCP 凝视切换；播出走 HDMI 分配一路给 Mac OBS 或直接用 `:3342` FLV 空间合成流。

**技术方案**

- **空间渲染**：Spatial Compose `Form.Planar` 巨幕（MediaCodec 硬解，遵守 1 路 4K + 3 路 1080p 并发与 Shared Space 约 4.25GB 可用内存红线）+ `Form.Volumetric` orb；`XR_META_environment_depth` + 场景理解 + 持久锚点做真实表面遮挡；弧形幕用自定义网格 + 曲面 UV。
- **串流/采集**：Chiaki-ng（开源 PS Remote Play，支持唤醒与 DualSense）、PXPlay（付费增强）、better-xcloud/Greenlight（Xbox xCloud/远程）、Moonlight/Artemis + Sunshine（HEVC/AV1 4K）；Dock DP/HDMI-in 系统管线；MS2130 UVC（`CONFIG_USB_VIDEO_CLASS=y`，USB3 YUY2/USB2 MJPEG）经 UVCCamera/Media3；安装与审计复用 `internal/gaming`。
- **设备识别与调度**：Go 桥 `internal/gaming` 扩展「console orchestrator」：InputDevice 热插拔广播 + `/proc/bus/input/devices` 与 `dumpsys input` 解析 VID/PID；NPU 手柄识别用 LiteRT/ SpatialML 跑轻量检测/分类模型（配色+轮廓，自采少量样本微调）；状态机：`idle orb → dwell/grasp candidate → active portal`，带 1–1.2s 确认与 HyperSense 轻震。
- **唤醒与切源**：WoL 魔术包（netdeck 已有发现/唤醒）、PS5 Remote Play 唤醒（Chiaki 协议或 `chiaki` CLI）；HDMI 矩阵/切换器经局域网 API 或串口（Go 适配器），切后 `dock-status`/UVC 帧检测回读源；音频走 Android AudioFocus 请求 + 空间音频 panner。
- **封面库**：Mac 编排器拉取公开游戏清单/奖杯（用户已登录的官方 API 或本地存档记录，只读），封面嵌入向量（轻量图像 embedding）+ 端侧检测匹配；档案存本地 JSON/SQLite。
- **直播**：复用 c11 的 OBS WS 控制与 cast 合成流；弹幕/字幕/分身作为可选层。

**MVP 范围（1–3 天）**

- Day 1：三源中先通两路（建议 Chiaki-ng PS5 一路 + Moonlight Windows 一路，或 Dock/UVC 一路 Switch），Spatial 端两个锚定巨幕 + 一个 orb 缩略，dToF 锚定电视柜方位与深度遮挡。
- Day 2：凝视 dwell/手柄选择前推切换 + 手柄 profile 自动判定（VID/PID 为主，NPU 识别只做演示开关）+ AudioFocus/震动接管 + 唤醒剧本（WoL/PS5 唤醒其一）。
- Day 3：第三路（Xbox better-xcloud 或 UVC Switch）+ 游戏架封面卡静态匹配（预置 6–10 张封面）+ 60 秒旗舰演示脚本（走向电视柜→凝视主机星→巨幕前推→手柄认出→唤醒→开玩→切另一台）；HDMI 矩阵自动切源只做接口与手动/单设备验证，诚实标注待实测。

**惊艳点**：PS5/Switch/Xbox 化作 dToF 锚在真实电视柜方位、被沙发茶几正确遮挡的百寸传送门，摄像头认出拿起的手柄即自动前推、唤醒、切源、接管震动，旧会话缩成实时小星球——是 B 站游戏区最具「这才是 MR」冲击力的电影级旗舰演示（wow 9.4），且每条视频都能复用真实游戏画面。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 三路同时活巨幕的解码/内存/热压力 | 只渲染 active 巨幕全分辨率，orb 用低码率缩略帧；遵守 1×4K+3×1080p 与 4.25GB 红线；视锥剔除 |
| 单蓝牙 radio 同时 HID host（手柄）与 device（被连）双角色未实测 | 手柄优先 USB-C OTG 直连 PICO；蓝牙双角色列为待实测项，文档记录；串流手柄走客户端原生转发 |
| HDMI 切换器/Dock 切源兼容性碎片化 | MVP 用 Dock 实体/系统输入 + 手动切源或单台可控切换器；自动矩阵作为适配器插件，切后状态回读确认 |
| NPU 手柄/封面识别精度不足 | VID/PID 与封面指纹库为主路径，视觉识别为增强与演示；识别错误可凝视候选卡手动纠正 |
| 展会演示依赖全套主机与采集硬件 | 备齐三台主机或用公开串流源/模拟源兜底；演示脚本以两路真实 + 一路录播；硬件清单与接线图入文档 |
| 串流延迟影响游戏体验承诺 | 明确分路径：HDMI/UVC 零延迟路径用于 Switch/本地主机，串流路径标注局域网/码率；提供延迟读数 |

**挂靠项目 / 新仓库名建议**：游戏安装/HID/UVC/坞状态/控制器检查全部复用 **`pico-space-pro-kit`** 的 `internal/gaming` 与 `spacepro gaming` 组；锚点/设备注册表复用 **`netsight-mr`** anchors；直播层与 c11 共用；PICO 空间端新仓 **`console-atrium-xr`**（Spatial Compose + `atrium-bridge`，端口 `:9613`）；封面指纹库可独立为 `shelfghost` 小服务。

---

### Top 5 · 盖章局·舰队印信台：空间同意法庭，凝视捏合、Watch/Face ID 副签

**编号 c2 ｜ 总分 25.1/30（wow 8.6 · feasible 8.0 · value 8.5）**

- **一句话卖点**：AI Agent 与全屋机器的每个写操作、sudo、取密、外发动作都先在空气中展开带命令全文/diff/风险等级/回滚位置的契约卡；你凝视加捏合发起，Apple Watch 双击或 iPhone Face ID 独立印章才放行，摘头显后待批队列冻结。
- **目标用户**：独立游戏开发者与重度 Claude Code/Codex 用户（Agent 写权限焦虑）、智能家居发烧友（GlanceGrant 式设备控制审批）、开源项目维护者（MCP 工具治理）、安全研究员（FleetSeal 舰队审计）、音乐人（Consent Pod 工作流授权）；大赛中踩中 2026 Agent 权限治理风口的评委与企业安全受众。

**核心体验流程（眼手交互）**

1. **意图拦截**：Consent Broker 常驻服务包在 `spacepro mcp serve` 的 64 工具契约与 `--allow-write` 之前；Claude/Codex/Persona/Buffin 的工具调用（含写操作）、sudo（pam_exec/pam_tid 钩子）、`op` 取项、1Password SSH 签名、Windows UAC/gsudo 统一生成「意图契约」：发起方、目标机、命令全文、diff、风险等级（只读/普通写/凭据/外发）、回滚位置。
2. **空间契约卡**：契约卡锚定在发起物理机上方（dToF + WorldAnchor），卡面用等宽字体显示命令与 diff（敏感值脱敏），风险等级色环；低危只读自动放行不打扰。
3. **眼手发起批准**：普通写需 `XR_EXT_eye_gaze_interaction` 原始注视 dwell（约 600–800ms）+ 裸手 26 关节捏合（或手柄肩键）完成「我看到了」的第一签；卡片前推 + HyperSense 轻震确认。
4. **独立信任域副签**：凭据/sudo/外发类高危走第二签——macOS 官方 `LAContext` / 1Password Watch 双击链路，或 iPhone 伴侣 App 用 LocalAuthentication/Face ID、LAN HTTPS 页面用 WebAuthn passkey 对 intent hash 签名回传令牌；iPhone 是与头显隔离的独立信任域，头显只中继意图、绝不接触主密码/私钥。
5. **短 TTL 与审计**：批准签发短 TTL 令牌（如 60–120s，绑定 intent hash + 目标），Broker 校验后放行；所有批准/拒绝写只增签名审计日志（可接 1Password SSH 签名），空间内可回看当日记录。
6. **佩戴态武装/撤防**：佩戴信号（`dumpsys power` 的 `mWakefulness=Awake` + `mProximityPositive=true` 与 OpenXR 佩戴态）为全局武装；摘下后 35s TTL 到期，Mac 锁屏、`op` 会话吊销提示、待批动作进入可恢复队列或自动拒绝；头显外可用 iPhone PWA 经 LAN/Tailscale（可选自有推送）批同一卡片。

**技术方案**

- **Broker 架构**：Go 常驻 `consent-broker`（`:9614`，本地 WS/HTTP + Unix socket），前置 MCP 代理：`spacepro mcp serve` 的写工具调用先经 Broker 策略引擎（三级策略：只读自动；普通写 gaze+pinch；高危副签）；CLI 侧用 wrapper/`--confirm` 钩子与 exit code 4（auth/confirm）契约衔接。
- **系统钩子**：macOS sudo 经 `/etc/pam.d/sudo_local` 的 `pam_exec`/`pam_tid`（仓库 `MAC_WATCH_1PASSWORD_UNLOCK.md` 已核验官方路径，不绕过）；`op` 取密走官方 CLI 会话（10 分钟空闲/12 小时硬上限）与 1Password 桌面集成，Broker 只在调用前要求授权；Windows 侧 gsudo/UAC 与计划任务代理；SSH 签名经 1Password SSH Agent Unix Socket（`~/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock`）。
- **空间卡**：Spatial Compose 卡片 + 凝视 dwell 状态机（复用 NetSight Hold-to-Breach 1500ms 模式与 ETAF 1ms 焦点）+ HandTracking pinch；卡片内容由 Broker 的 intent JSON 渲染，diff 用轻量语法高亮。
- **副签协议**：iPhone PWA/伴侣 App 用 WebAuthn（`navigator.credentials.create/get`，passkey 绑定域名/局域网）或原生 LocalAuthentication（Swift 伴侣 App，Face ID）对 `intent_hash || nonce` 签名；Broker 验签后发短 TTL token；Watch 路径只接官方支持的 `LAContext`/1Password 自身授权（不对任意意图宣称 Watch 双击）。
- **审计**：JSONL 只增日志（时间、intent hash、发起方、目标、决策、两签证据、TTL），可选每条记录用 1Password `op-ssh-sign` 签名形成链；空间审计时间线面板 + GazeDrop 导出。
- **佩戴态**：复用 c1 守夜环的 wear-guard 判定（ADB `dumpsys power` + OpenXR 会话状态），Broker 订阅武装/撤防事件。

**MVP 范围（1–3 天）**

- Day 1：Consent Broker + 策略引擎 + 包一层 `spacepro mcp serve` 的 2–3 个写工具（如 `gazedrop send`、`netdeck run`、一个 `mac` 写命令）；空间契约卡（命令/diff/风险色）+ 凝视 dwell + 捏合第一签 + 短 TTL 放行 + JSONL 审计。
- Day 2：iPhone PWA 副签页（WebAuthn passkey 或简单 PIN + 签名切片；Face ID 原生 App 只做可行性说明）对 intent hash 签名回传；高危策略（凭据/外发）强制两签；拒绝/超时队列。
- Day 3：佩戴态武装/撤防联动（摘镜 35s 冻结待批）+ 当日审计回看面板 + 60 秒戏剧化演示（Agent 请求 `rm`/`op item get` → 空气契约卡 → 凝视捏合 → iPhone Face ID 印章 → 执行 → 审计链）；真实 Claude/Codex 调用链接入只做一个 MCP 客户端配置示例。

**惊艳点**：AI 的每个写/sudo/取密动作都在空气中展开带全文/diff/风险/回滚的契约卡，凝视加捏合发起、Watch/Face ID 独立印章放行、摘镜队列冻结——精准踩中 2026 Agent 权限焦虑，直播演示戏剧感强，且 Consent Broker 能随 64 工具 MCP 契约跨项目开源外溢（value 8.5）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 把 Claude/Codex/Persona 真实调用链全接入工程量大 | MVP 先包 spacepro MCP 写工具与一个示例 Agent 配置；提供 MCP 代理模式（Broker 作为 MCP server 前置），不改 Agent 本身 |
| Watch 对任意意图双击授权无官方路径 | 诚实边界：Watch 只用于官方 `LAContext`/1Password 链路；通用副签走 iPhone Face ID/WebAuthn；文档明确不宣称 Watch 通用签名 |
| 高频审批比键盘确认慢、打扰流 | 三级策略 + 只读自动 + 同类意图「本会话信任 N 分钟」+ 可配置静默规则；空间卡支持语音「批准/拒绝」 |
| 审批卡本身成为新的钓鱼/社会工程面 | 卡面显示请求方包名/主机/域名与完整命令；副签签名绑定 intent hash；审计可追溯；不渲染明文密钥 |
| 部署 PAM/sudo 钩子需要提权 | 遵循用户规则只用 `sudo -n` 已获准命令；MVP 不强制改 PAM，先用 MCP/CLI 包装层；PAM 方案文档化、备份 `sudo_local` |
| 短 TTL/令牌实现错误导致绕过 | 令牌单次有效、绑定 intent hash 与目标、服务端校验；Broker 是唯一放行路径，Agent 不持有长期写凭据 |

**挂靠项目 / 新仓库名建议**：核心契约与 MCP 分级扩展 **`pico-space-pro-kit`**（新增 `internal/consent` 与 `spacepro consent broker/audit`，MCP 代理模式）；独立守护与空间卡新仓 **`consent-broker`**（Go 服务 + `consent-stamp-xr` Spatial App，端口 `:9614`）；iPhone 副签 PWA 可并入 `pocket-deck` 的「批准卡」布局或独立 **`consent-pass`**；与 c1 守夜环共用佩戴态与舰队注册表。

---

### Top 6 · 空间钥匙环·守夜环：佩戴即在场，摘戴即封网的舰队联锁

**编号 c1 ｜ 总分 24.7/30（wow 8.7 · feasible 8.0 · value 8.0）**

- **一句话卖点**：戴着 PICO、用眼睛看向空中钥匙环锚点（叠加 Apple Watch 近距与 BLE 测距三重在场证明），多台 Mac、Windows、1Password 与 SSH Agent 才响应取密/签名/sudo；摘下头显 3 秒内全屋凭据会话与屏幕自动上锁。
- **目标用户**：独立游戏开发者与多机程序员（五机舰队日常）、PICO 系统工程师、B 站科技区 UP 主（安全科幻叙事）、VR 健身爱好者（佩戴信号联动）、应用商店编辑；重视本机防泄露的个人开发者与小团队。

**核心体验流程（眼手交互）**

1. **佩戴态权威判定**：守夜环守护（头显侧常驻 Go/Android 服务，`/data/local/tmp`，先跑 `phantom-fix` 解除进程上限，复用无线 ADB + `spacepro-sshd :2222` + tailcat 回环保活）融合权威信号：`adb dumpsys power` 的 `mWakefulness=Awake` + `mProximityPositive=true`（头戴 proximity）、OpenXR 会话/眼动活跃、可选 BLE Channel Sounding 测距与 Apple Watch 手腕检测/WatchConnectivity 回传。
2. **钥匙环锚点**：每台机器用 Sony IMX611 dToF + WorldAnchor 在其物理位置上方钉一个状态光环（钥匙环）；凝视唤醒某环，光环颜色 cascade 表示「Watch 原生解锁 → 在场确认 → 凭据会话就绪」的黄转绿。
3. **在场放行**：Mac/Windows 端经 fleet-access SSH 网格（`ssh <name>` 智能拨号 TB5→Tailscale→`.local`→tailcat）部署用户级 LaunchAgent/服务；只在在场策略放行时走官方链路：Watch Auto Unlock、`pam_tid`/`pam_watchid` 的 `sudo_local`、`op` + 1Password SSH Agent Secure Enclave、CGSession 锁屏、`LockWorkStation`、Windows Dynamic Lock。
4. **凝视可视化**：看向某台机器的光环，展开在场证据卡（佩戴/ proximity / Watch 腕戴 / BLE 距离 / 心跳新鲜度）与当前锁定态；`spacepro mac watch-check` 与 `mac keepawake --follow-wear` 的状态汇入。
5. **摘机封网**：摘机/离开 BLE 距离/低电/心跳丢失即广播 `lock-all`：释放 caffeinate、锁定 Mac 屏幕（CGSession）、锁定 1Password（触发桌面锁定使 op 会话吊销）、清空 ssh-agent（`ssh-add -D`）、Windows `LockWorkStation`/Dynamic Lock；生成签名收据（每台机器的锁定时间与动作结果）。
6. **Agent 在场查询**：`spacepro MCP` 向 Claude/Codex 暴露「用户是否佩戴/在场」查询，Agent 跑特权操作前先确认在场；空间内可回看封网事件时间线。全程 Zero Bypass，不触碰 Secure Enclave 与系统锁屏。

**技术方案**

- **头显守护**：Go/Android 常驻（复用 kit 的无线桥与 service 模式），周期采 `dumpsys power`（经 `internal/adb` shell）、OpenXR 佩戴/会话状态（Kotlin 桥）、BLE 测距（Android `BluetoothManager` + Channel Sounding API，若设备/对端支持；否则 RSSI 近似）；Watch 状态经 c12 同款 WatchConnectivity/局域网网关。
- **主机编排**：每台 Mac 部署用户级 LaunchAgent（Go 静态二进制 + Swift 小helper），Windows 部署用户服务；控制面经 SSH 网格（复用 fleet-access 的智能拨号与 `spacepro-sshd`/tailcat 回环、mDNS + 六位配对）；动作适配器：`caffeinate` 生命周期、`pmset`/CGSession 锁屏（`/System/Library/CoreServices/Menu Extras/User.menu/Contents/Resources/CGSession -suspend`）、1Password 锁定（官方 URL scheme/AppleScript 或等待桌面锁定）、`ssh-add -D`、Windows `rundll32 user32.dll,LockWorkStation` 与 Dynamic Lock（蓝牙配对手机）。
- **策略与收据**：`aegis-ring` 编排器维护在场状态机与每机策略（哪些动作自动、哪些需 c2 审批）；`lock-all` 是幂等编排 + 每机回执，收据 JSON 签名（可接 SSH 签名）存本地审计。
- **空间层**：Spatial Compose 光环 shader（黄/绿/红状态 + cascade 动画）+ 持久锚点（复用 GeoBind 式 anchor↔machine 注册表，与 c13/c2 共用舰队注册表）；凝视 dwell 展开证据卡。
- **MCP**：新增 `spacepro_presence_status` / `spacepro_fleet_lock`（写，需确认）等工具；`mac keepawake --follow-wear` 已实现佩戴跟随保活，直接复用。

**MVP 范围（1–3 天）**

- Day 1：头显佩戴态权威判定（`dumpsys power` Awake+Proximity + OpenXR 状态）+ 一个 Mac 端 LaunchAgent 接收在场/离场事件，实现佩戴期 `caffeinate -diu`、摘机释放并锁屏（CGSession）+ 回执。
- Day 2：`lock-all` 编排扩展到 2–3 台 Mac（SSH 网格下发锁屏 + `ssh-add -D` + 1Password 锁定引导）+ 空间钥匙环（手动锚定一台机器上方，黄/绿状态 + 凝视证据卡）。
- Day 3：MCP `presence.status` + 审计收据时间线 + 60 秒「摘镜 3 秒全锁」演示；Watch 腕戴状态与 BLE 测距只做接口/降级（Watch 回传一个布尔「腕戴已解锁」，BLE 用 RSSI 距离带），完整三重证明列为后续。

**惊艳点**：摘镜 3 秒多机凭据会话与屏幕全锁、黄转绿 cascade 加签名收据，是天然的安全科幻短视频钩子，「戴头显才是钥匙」设定极易在科技区传播（wow 8.7）；「佩戴即在场、摘机即封网」也是本人日常防泄露刚需。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 五重在场证明堆叠，现场演示门槛高、BLE Channel Sounding 对端稀缺 | MVP 以 proximity + 佩戴态为权威，Watch/BLE 为可选增强；Channel Sounding 需对端支持，降级 RSSI/Watch 腕检 |
| 误判摘机导致正在进行的串流/任务被锁 | 离场判定加 35s 宽限 + 可配置「仅锁凭据不锁屏」策略；正在跑的 `spacepro` 任务/串流状态作为抑制条件 |
| 远程通道上执行锁屏/断会话可能影响正在使用的连接 | 遵循网络/远程操作规则：不在正在使用的远程通道上停代理/改路由；锁屏动作对本机控制台安全，SSH 会话本身不断 |
| PAM/Watch 解锁部署复杂、升级覆盖 | 只编排官方链路（Auto Unlock、`sudo_local` 模板），不修改认证机制；部署脚本备份并可回滚 |
| 价值高度绑定个人多机设备组合，难成大众商品 | 开源沉淀「佩戴态锁定编排 + 舰队收据」通用层；单机用户也可用「摘镜锁 Mac + 锁 1P」；对外与 c2/c13 打包为舰队安全套件 |
| 头显守护进程被杀/重启 | 复用 phantom-fix 与无线桥保活模式；守护挂了默认 fail-closed（按离场处理）而非放行 |

**挂靠项目 / 新仓库名建议**：佩戴跟随保活、Watch 检查、无线桥与 MCP 复用 **`pico-space-pro-kit`**（`mac keepawake --follow-wear`、`mac watch-check`、`wireless`）；认证链路依据 `docs/MAC_WATCH_1PASSWORD_UNLOCK.md`；舰队 SSH 拨号复用 fleet-access 模式；新仓 **`aegis-ring`**（Go 编排器 + 主机 agent + `aegis-ring-xr` 空间光环 App，状态端口 `:9615`）；与 c2 共用 Consent Broker 与审计、与 c13 共用舰队锚点注册表。

---

### Top 7 · 窗舰队·眼神 KVM：多台 Mac 加 Windows 的逐窗口空间星系

**编号 c13 ｜ 总分 24.4/30（wow 8.9 · feasible 7.0 · value 8.5）**

- **一句话卖点**：每台 Mac/Windows 的每个窗口都是锚在真实机身上方的悬浮玻璃：看哪块、捏合接管，配对在 PICO 上的同一把蓝牙 Magic Keyboard 或手机键盘就打字进那台机器；跨机剪贴板与文件像同一台电脑，眼球就是 KVM 切换键。
- **目标用户**：多机舰队开发者（多台 Mac + Windows 游戏/工作站）、PICO 系统工程师、B 站科技区 UP 主（一眼千机演示）、主机玩家（SpaceKVM）、智能家居发烧友（GlanceKVM）、赛博朋克美学粉丝、开源维护者（Gaze-KVM 社区）、安全研究员（RoomDesk）、主播（FleetOrbit）；空间计算生产力的最大演示场景。

**核心体验流程（眼手交互）**

1. **舰队注册**：每台 Mac/Windows 跑轻量 fleet/windowfleet agent（Go 跨平台静态构建 + 用户级 LaunchAgent/Windows 服务），复用 fleet-access 的 `ssh <name>` 智能拨号与 spacepro-sshd/tailcat 回环、mDNS 发现 + 六位配对码；头显端空间拓扑把节点钉在各机器的真实物理坐标（机架层、桌面、机身上方），用 dToF + 场景理解 + 持久锚点，布局存 Spatial Anchor + JSON preset，`scene-inspect` 校验窗位姿。
2. **窗口成星**：Mac 用 ScreenCaptureKit/CGWindowList 按单窗口枚举采集，或直接用 PICO Connect 官方 `pico_connect.add_screen` 最多 3 块 3840×2160@90 H.265 虚拟屏（`display-check --stream-status --json` 对齐三路编码与呈现）；Windows 用 Windows Graphics Capture 或 PICO Connect/RDP；无头 Mac/服务器走 `:2222` SSH-over-WebSocket 的 xterm；后台主机用低码率缩略帧（`screencapture -x`/MJPEG）成常驻门/星/窗。
3. **眼神选目标**：凝视面板约 300ms dwell 或裸手捏合/手柄肩键选 activeTarget（目标框发光 + HyperSense 轻震 + 200ms 前突动画）；节点环颜色表示锁屏/在场态（与 c1 共用）、焦点环表示输入态、印信卡表示待批授权（与 c2 共用），形成「看哪台、控哪台、批哪台」闭环。
4. **输入路由**：捕获配对到 PICO 的蓝牙键盘鼠标 Android InputDevice 事件（真机 `/sys/bus/hid/drivers` 已注册 apple、magicmouse、logitech-hidpp，`CONFIG_BT_HIDP=m`；侧载 Accessibility 服务可开 `FLAG_REQUEST_FILTER_KEY_EVENTS` 全局捕获），或 PICO 手柄射线/裸手指针、c5 手机 PWA 触控板与中文键盘；事件经加密 WS 发目标 agent，Mac 用签名 Swift helper 的 CGEvent/Accessibility 注入（或 SSH + cliclick），Windows 用 SendInput/UI Automation。
5. **剪贴板与文件总线**：Go 桥做加密剪贴板同步（NSPasteboard/Windows 剪贴板监听广播文本/图片）；文件与「甩窗口」的 URL/文档/项目上下文复用 GazeDrop（`:9499`）X25519 同意门与 SHA-256 回执、spacepro offline tunnel；netdeck WoL/SSH/ADB 发现负责唤醒睡死机器；音频按焦点主机经 CoreAudio 路由（吸收 mac audio-guard 设备切换经验）。
6. **Agent 同控**：全部机群动作同时暴露为 spacepro MCP 64 工具，Persona/Buffin 空间 Agent 与真人眼神共用同一控制面；布局一键还原（办公/直播/游戏 preset）。

**技术方案**

- **采集**：官方 PICO Connect 三屏为高质量基线（文档 `MAC_THREE_DISPLAY_FIELD_REPORT.md`）；逐窗口自研用 macOS ScreenCaptureKit（`SCShareableContent`/`SCStream` 按 `SCWindow`）+ CGWindowList 兜底，H.264/HEVC 硬编；Windows 用 Windows Graphics Capture API（`GraphicsCaptureItem` + Direct3D 11）或 WGC；终端走 SSH PTY + xterm.js/WebSpatial 文本窗；缩略帧用 `screencapture -x` 定时/MJPEG。
- **渲染**：Spatial Compose `Form.Planar`（MediaCodec/Surface 纹理）每窗口一窗，遵守解码并发与内存红线；`Form.Volumetric` 拓扑用锚点 + 贝塞尔链路；窗口位姿 JSON preset + Spatial Anchor 持久化。
- **输入**：PICO 端 `InputDevice` 监听（蓝牙 HID 键盘鼠标）+ Accessibility 全局键事件过滤；指针射线与窗口平面求交生成归一化坐标；事件协议（`key/keyup/move/button/scroll/text`）经 WSS 到 agent；Mac helper 用 CGEvent（`CGEventCreateKeyboardEvent`/`CGEventPost`，需辅助功能权限，签名 + 公证）或 `cliclick`；Windows 用 `SendInput` + UI Automation；中文文本走 c5 的 IME/Unicode 通道。
- **舰队控制**：Go agent 跨平台静态二进制（`windowfleet-agent`），上报 CPU/内存/launchd/服务/Tailscale/前台 App/锁屏态/OBS 状态/渲染进度；控制面复用 SSH 网格与 mDNS 配对；剪贴板用各平台剪贴板 API + 加密 WS 广播（不经过第三方）。
- **复用**：GazeDrop 投递/同意门、netdeck 唤醒发现、kit 隧道与 MCP、c1 状态环、c2 审批卡、c5 Deck 输入皮肤。

**MVP 范围（1–3 天）**

- Day 1：两台 Mac（或一台 Mac + 一台 Windows）经官方 PICO Connect 屏或 ScreenCaptureKit 单窗采集，在 Spatial 中渲染为两个锚定窗口 + 舰队拓扑节点（手动锚定物理位置）；agent 上报在线/锁屏/前台 App 状态成环。
- Day 2：凝视 dwell 选 activeTarget + 前突/震动反馈；蓝牙键盘或手机 PWA（复用 c5 最小键盘）事件路由到目标 Mac（CGEvent 或 SSH+cliclick 先通打字与点击）；加密剪贴板同步文本。
- Day 3：第三台机器/一个 SSH xterm 终端窗 + GazeDrop 文件投递一个闭环 + 布局 preset 保存/还原 + 60 秒「看哪台控哪台」演示；逐窗口 ScreenCaptureKit 采集与跨 OS 注入的完整多机 KVM 只做切片，官方屏 + 路由保证主流程高质量。

**惊艳点**：多台 Mac 加 Windows 的每个窗口都是锚在真实机身上方的悬浮玻璃星系，看哪块捏合接管、眼球就是 KVM 切换键、同一把蓝牙键盘跨机打字、剪贴板文件像同一台电脑——最能让评委看到空间计算生产力全貌的演示（wow 8.9），Go agent 与协议开源可吸引多机社区。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 簇最大、跨机输入与逐窗采集是多机多系统硬集成，3 天摊薄 | MVP 用官方 PICO Connect 屏 + 手机/键盘路由出高质量星座 demo；自研逐窗 KVM 只切片；分期路线明确 |
| CGEvent/辅助功能权限、Windows SendInput 权限与签名 | Mac helper 签名 + 公证 + 引导授权；无授权降级 SSH+cliclick/`osascript`；Windows 用用户级服务/普通权限 |
| 多路视频解码带宽/内存/热 | 可见窗全分辨率、不可见节点低码率缩略；硬解 + 视锥剔除；复用三屏现场报告的编码参数 |
| 蓝牙 HID 键盘事件被系统/其他 App 劫持 | 优先用 PICO 手柄射线 + c5 手机键盘经 WS 注入；蓝牙键盘捕获用 Accessibility 过滤或 UHID 路由；文档说明 |
| 多机时钟/状态不一致、agent 版本碎片化 | agent 静态单二进制 + 版本握手；状态以 agent 心跳为准；配对码 + 令牌 |
| 跨机剪贴板/文件的隐私与安全 | 端到端加密（复用 GazeDrop X25519 同意门）、用户逐次同意、审计；不经过任何云 |

**挂靠项目 / 新仓库名建议**：视频面与隧道/MCP 复用 **`pico-space-pro-kit`**（PICO Connect、`display-check`、wireless、cast）；文件/剪贴板复用 **`gazedrop-xr`**；发现/配对/锚点复用 **`netsight-mr`**；输入皮肤与 c5 共用 Pocket Deck；新仓 **`windowfleet`**（跨平台 Go agent + 控制面）与 **`window-fleet-xr`**（Spatial 星系 App，hub 端口 `:9616`）；舰队注册表与 c1/c2 共用。

---

### Top 8 · Stream Cockpit × StageCall：一个人的空间直播驾驶舱与 60 秒上场仪式

**编号 c11 ｜ 总分 24.1/30（wow 9.1 · feasible 7.0 · value 8.0）**

- **一句话卖点**：戴上 PICO 沿工作室走一圈，它逐台巡检 Mac、Windows、三台主机、采集棒、麦克风、弹幕链路与手柄电量，绿环就绪、红环就地修；Apple Watch 双击就 On Air，PS5 巨幕、OBS、B 站弹幕、攻略、EyeAvatar 分身与双语字幕同舱；摘镜自动切 iPhone 真人脸，下播逆序收尾。
- **目标用户**：B 站科技区头部 UP 主与游戏主播（核心）、虚拟主播（与 c12 重叠）、直播技术爱好者、一人工作室创作者；大赛中「完整工作流 + 仪式叙事」的高分项目。

**核心体验流程（眼手交互）**

1. **戴镜巡检**：以 wear-guard 同款佩戴信号为仪式触发，加一次眼动凝视校准确认在场（不存生物特征）；PICO 沿空间锚点布巡检路线，走到 c8/c13 复用的设备锚点时自动跑 readiness——Mac/Windows agent 在线与 OBS 场景/推流状态（spacepro MCP）、cast 采集链路、audio-guard 麦克风电平、netdeck 设备与网络、手柄电量配对、Dock/UVC 视频帧检测、HoloVoice 模型与 EyeAvatar 桥接心跳。
2. **绿红环**：结果在物理设备上方生成绿/红状态环（dToF 锚定 + 深度遮挡）；红项展开一键修复（重连桥、切场景、WoL/Remote Play 唤醒、重跑 audio-guard）。
3. **Watch 双击 On Air**：Watch 双击或凝视 ON AIR 锚点捏合触发 Mac 编排：Apple Watch 原生解锁 Mac（腕戴全天可信）+ 佩戴期 `caffeinate` 保活 → 按 iPhone 日历/提醒事项里的直播标题匹配预设（游戏日拉起 c8 门户与 c12 形象；聊天日拉起桌面 + 弹幕布局）→ 唤醒主机与串流 → 启动 HoloVoice → 经 OpenLark 给场控群推开播卡片（写入走 dry-run 与 c2 授权）→ GazePad/Watch 进入直播控制态。
4. **直播座舱**：侧载 Chiaki-ng/better-xcloud/Moonlight 把主机串成 Spatial Compose 硬解巨幕；眼动在画面边缘 dwell 呼出快捷条调码率/画质/截图/静音；WebSpatial 弹幕/礼物面板、HoloVoice 双语字幕挂下缘、EyeAvatar 分身小窗；Mac 侧 OBS WebSocket 守护把场景列表/推流状态暴露成空间面板，gaze+pinch 切场景、开关录制；PICO Connect 把 Mac 投成 2–3 块独立虚拟屏（一块 OBS+浏览器创作中心/弹幕，一块攻略/聊天），布局 JSON preset 一键还原。
5. **手机/Watch 辅控**：iPhone PWA 当虚拟键盘/触控板回弹幕和游戏内聊天、切 OBS 场景（复用 c5 同一 gaze-context 协议）；Apple Watch 并发症经 WatchConnectivity 显示串流延迟/码率/丢包与直播状态，表冠滚动面板、点按全局确认。
6. **形态切换与收尾**：直播中佩戴状态驱动双形态切镜——戴着时 OBS 主场景是 EyeAvatar 分身/空间舱合成流，摘下头显持续数秒自动切 iPhone 连续互通相机真人脸场景，字幕音频不断、Watch 震动提示；凝视「下播」或 Watch 长按执行逆序收尾并生成当日设备日志。

**技术方案**

- **OBS 控制**：Mac 侧 Go/Swift 守护用 OBS WebSocket v5（`GetSceneList`/`SetCurrentProgramScene`/`StartRecord`/`GetStreamStatus`）；遵守仓库铁律不调 `SetVideoSettings`（macOS OBS 33 Qt 崩溃），改 profile 走关闭时编辑 `basic.ini`。
- **合成与推流**：`spacepro cast flv-start` 4K HTTP-FLV `:3342` → Mac ffmpeg/OBS source 收 MR 合成画面推 B 站；`cast obs-doctor` 诊断；PICO Connect 多屏 + display-check。
- **巡检聚合**：`stream-cockpit-bridge` 聚合 spacepro MCP 工具（doctor、gaming controller-check/uvc-check、mac audio-guard audit、netdeck status、captions status）+ 各兄弟桥心跳（`:9477/:9488/:9499/:9612`）+ OBS WS；每项输出 `{id, ok, severity, fixAction}`，空间环颜色映射。
- **仪式编排**：Mac 编排器（Go）读日历/提醒（EventKit/Reminders 公开 API，只读标题）匹配 preset；OpenLark 发卡片走本地 open-lark 服务且写入先 dry-run + 用户授权（遵循 OpenLark 技能规则）；授权动作经 c2 Consent Broker。
- **音频**：`spacepro mac audio-guard install --prefer-mic ... --fix-pico-settings` 解决 PICO Connect 重连 USB 麦被静音；HoloVoice 说话人锚定字幕给连麦/队友。
- **切镜**：OBS 场景切换 + iPhone 连续互通相机（Continuity Camera）作为视频源；佩戴态事件驱动。
- **Watch**：WatchConnectivity 传状态/表冠事件；Core Haptics 节奏提示。

**MVP 范围（1–3 天）**

- Day 1：OBS WebSocket 空间面板（场景列表 + 凝视切场景 + 录制/推流状态回显）+ cast FLV 进 OBS 链路 + PICO Connect 两屏 preset。
- Day 2：巡检主线（聚合 5 项 readiness：OBS、cast、audio-guard 电平、一个主机/串流源、HoloVoice 心跳）+ 设备锚点绿/红环 + 一个一键修复（重连 cast 或 audio-guard）。
- Day 3：Watch 状态并发症（延迟/码率 + 表冠确认）+ iPhone PWA 弹幕键盘（复用 c5 最小集）+ 脚本化「60 秒 On Air」预设编排（手动触发：保活→拉起 OBS 场景→启动字幕→OpenLark 卡片 dry-run 预览）；日历自动匹配与摘镜切真人脸只做演示切片/文档。

**惊艳点**：戴 PICO 沿工作室走一圈逐台巡检、设备上方绿红环就地修复，Watch 双击 60 秒 On Air 拉起 OBS/弹幕/分身/字幕，摘镜自动切 iPhone 真人脸——既是 UP 主梦寐以求的驾驶舱，搭建与上场仪式本身就是爆款内容（wow 9.1）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 合并座舱与 StageCall 约十几个子系统，3 天摊薄 | MVP 保证座舱面板 + 巡检主线高质量；自动 On Air 用脚本化预设；日历匹配/自动切镜列为 v2 |
| 强依赖 c8/c12/c5/c2 等兄弟件 | 所有兄弟件以心跳/接口松耦合，缺失时巡检标红而非崩溃；演示可只开子集 |
| OpenLark 写入/日历读取涉及个人数据与授权 | 只读日历标题；发卡片走 dry-run + 明确授权；公开文档与演示用测试群 |
| OBS WebSocket 版本/崩溃坑 | 遵循仓库已记录的 OBS 33 禁忌；只读状态 + 场景切换为主 |
| 直播链路延迟与音视频不同步 | 复用已验证 cast/obs-doctor/audio-guard；合成在 Mac OBS 侧；提供链路仪表 |
| Watch 双击触发 Mac 解锁的能力边界 | 只使用 Apple 官方 Watch Auto Unlock/LAContext；编排器在已解锁会话内工作，不宣称绕过锁屏 |

**挂靠项目 / 新仓库名建议**：cast/audio-guard/MCP/隧道复用 **`pico-space-pro-kit`**；字幕复用 **`holovoice-xr`**；弹幕/分身复用 c12 EyeAvatar；手机控制复用 c5 Pocket Deck；主机门户复用 c8；授权复用 c2；场控通知经 **`open-lark`**（只读/ dry-run）；新仓 **`stream-cockpit`**（Mac OBS 守护 + 编排器）与 **`stream-cockpit-xr`**（空间面板/巡检 App，端口 `:9617`）。

---

### Top 9 · 眼神金库 GazeVault·KeyFill：目光寻址的 1Password 零输入填充

**编号 c3 ｜ 总分 23.7/30（wow 9.2 · feasible 6.0 · value 8.5）**

- **一句话卖点**：盯着任意空间屏或侧载 App 的登录框停半秒、捏一下，1Password 的密码与 TOTP 就经 Apple Watch 官方授权注入那个精确输入框；明文从不进头显、不进录屏，主播开播后自动进入连 OBS 都偷不走的 stream-safe 模式。
- **目标用户**：PICO 系统工程师（KeyFill 框架）、B 站科技区 UP 主（GazeVault 演示）、有 PS5/Switch/Xbox 的玩家（WatchKey 主机/串流登录）、赛博朋克粉丝（Relic Keyring）、VR 健身爱好者（GazeFill）、应用商店编辑（LookFill）、主播（#67 瞳钥 stream-safe）；所有在头显内登录过服务的用户。

**核心体验流程（眼手交互）**

1. **聚焦输入框**：用户在侧载 App（Chiaki-ng/PXPlay、better-xcloud、Moonlight、空间浏览器或任意 APK）或 PICO Connect 虚拟屏的登录页；自研 KeyFill AutofillService（Android Autofill 框架，`settings put secure autofill_service` 一键启用，免 Root/GMS）识别聚焦字段；Unity 等不接 Autofill 的登录页降级为 AccessibilityService 的 `ACTION_SET_TEXT`/`ACTION_PASTE` 或 ADB input/UHID 注入。
2. **目光寻址**：用原始注视射线与 PICO Connect 三块 4K90 虚拟屏平面求交做坐标校准，按视线坐标命中具体输入框；多屏同时开登录页也填对窗口；凝视约 600ms 出凭据卡（只显站点/账号/圆点，永不渲染明文）。
3. **捏合 + 副签**：捏合确认填充；普通账号走已授权的 `op` 会话，支付/新设备等高危要求眼神 + 捏合 + Watch 双击（官方 LAContext/1Password Watch 授权）三重；同站点多账号展开扇形卡，OTP 倒计时便签锚在屏角、gaze-pinch 即复制。
4. **主机取密**：Mac/Windows 主机跑 keyfilld/gazefilld/WatchKey 守护，经官方 `op item get` 与 `op item get --otp` 取密，授权复用已审计的 1Password 桌面集成 + Apple Watch 双击（10 分钟空闲/12 小时硬上限、SSH Agent Unix Socket 同链）；用 Accessibility API/UI Automation 读当前聚焦输入框与站点域名，以 CGEvent/SendInput 或剪贴板注入，密码全程不离开主机。
5. **安全投递**：传输走 SSH 反向隧道/Tailscale/tailcat；凭据只在内存流转、不落盘、不写系统剪贴板（20 秒清除兜底）；每次取密写审计并显示请求方包名/域名防钓鱼。
6. **Stream-safe 闸**：OBS LIVE 时密码/OTP 绝不渲染进 spacepro cast 的 `:3342` HTTP-FLV 采集层；端侧 NPU OCR 识别当前字段类型以选投递方式；iPhone 专属验证码走 Mac 侧 Messages 库或 iPhone Mirroring 既有路径（与 c4 衔接），不绕过 Secure Enclave。

**技术方案**

- **Android 填充面**：`KeyFillAutofillService` 继承 `AutofillService`，`onFillRequest` 解析 `AssistStructure` 的 `AutofillId`/hint（username/password/otp），返回 `FillResponse` + 自定义 `Dataset`（仅显示账号与圆点）；启用命令 `settings put secure autofill_service <pkg>/.<Service>`；降级 AccessibilityService（`TYPE_VIEW_FOCUSED`/`ACTION_SET_TEXT`）与 ADB `input text`（ASCII）/剪贴板 paste。
- **主机取密面**：`keyfilld`（Go + 平台 helper）调 `op item get <item> --fields ...` 与 `op item get <item> --otp`（依赖 1Password CLI 桌面集成与 Watch/Touch ID 授权）；macOS 用 Accessibility API（`AXFocusedUIElement`、`AXValue`）读字段、CGEvent 注入；Windows 用 UI Automation + SendInput；站点域名从浏览器/窗口标题或 Accessibility 树提取做钓鱼校验。
- **视线坐标校准**：OpenXR gaze ray 与 PICO Connect 虚拟屏在空间中的四边形（由窗口锚点 + 显示布局 preset 给出）求交 → 屏内归一化坐标 → 与主机侧聚焦元素 bounds 匹配；提供四点校准与每屏保存。
- **传输与安全**：复用 kit 隧道（`spacepro-sshd` `ssh -R`、tailcat）；载荷用会话密钥加密；Broker（c2）可作为高危副签与审计层；审计 JSONL 含请求包名/域名/字段类型/时间/决策。
- **直播安全**：cast 采集层对凭据卡区域做遮罩或凭据卡根本不进入合成流（卡片是 PICO 空间 UI，cast 源是头显合成——需在 cast 配置中排除敏感层或用独立注入不渲染）；SpatialML/LiteRT OCR（PP-OCR）识别字段类型。
- **验证码衔接**：Mac 侧只读 Messages 数据库（需全盘访问授权）提取 SMS/2FA 或经 iPhone Mirroring 窗口 OCR；代码卡交 KeyFill 投递（与 c4 共用）。

**MVP 范围（1–3 天）**

- Day 1：Mac keyfilld 调 `op item get`/`--otp` + 一个目标登录页（建议 Chiaki-ng 或空间浏览器）的注入闭环（CGEvent/剪贴板其一）+ 审计日志；PICO 端凝视出卡（圆点）+ 捏合确认。
- Day 2：Android KeyFill AutofillService（对一个侧载 App 或浏览器跑通 Autofill 填充）+ 降级 Accessibility/ADB 路径；OTP 便签 + gaze-pinch 复制。
- Day 3：视线-虚拟屏坐标校准切片（单块 PICO Connect 屏上按凝视位置命中输入框）+ stream-safe 开关（LIVE 时凭据卡不进 cast 流的验证）+ 60 秒演示（盯登录框半秒→捏合→Watch 授权→自动填入→登录成功；开播状态下录屏看不到密码）。Watch 三重授权与多屏精确寻址作为增强。

**惊艳点**：盯登录框半秒、捏合、Watch 双击即注入密码与 TOTP，且主播开播自动进入连 OBS 都偷不走的 stream-safe 模式——「眼神填密码」的实用魔法加主播安全双钩子，最容易出爆款演示切片（wow 9.2），直击 VR 内输入与多屏登录的高频痛点。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 密码填充信任门槛高，与 1Password 原生 Autofill/系统 Autofill 竞争 | 定位「头显空间内 + 多屏视线寻址 + stream-safe」的差异化场景；不替代手机/桌面原生填充；开源审计 |
| 视线射线与虚拟屏平面坐标标定复杂、多屏易错 | MVP 先做单屏 + 字段语义（Autofill/Accessibility 树）寻址为主，视线坐标作为多屏消歧；四点校准 |
| Autofill 框架对 Unity/自研渲染登录页无效 | 三级降级：Autofill → Accessibility 语义动作 → ADB/UHID 坐标注入；每级能力探测 |
| `op` 授权会话/Watch 链路在演示时失效 | 提前解锁 1Password 桌面、保持 `op` 会话活跃；备 Touch ID/密码兜底；遵循 10 分钟/12 小时官方策略不绕过 |
| 凭据进入录屏/日志/剪贴板 | 明文不进头显渲染与 cast；内存流转；剪贴板 20s 清除；日志脱敏；stream-safe 层验证 |
| 读取 Messages/验证码涉及隐私权限 | 仅本机、只读、用户授权；不离开主机；与 c4 合并实现并文档化权限用途 |
| 商店对密码工具敏感 | 商店版不做密码存储，只做「用户已授权 1Password 的填充桥」；完整能力开源侧载；README 安全模型 |

**挂靠项目 / 新仓库名建议**：ADB/app-function/隧道/MCP 复用 **`pico-space-pro-kit`**；授权与审计可挂 c2 Consent Broker；验证码读取与 c4 共用；新仓 **`gazevault-xr`**（PICO KeyFill Autofill/Accessibility APK + 空间卡，端口 `:9618`）与 **`keyfilld`**（Mac/Windows 主机守护，可并入 `pico-space-pro-kit/internal/keyfill`）。

---

### Top 10 · 幻影 iPhone·SightRead：锁屏手机在空间里的分身与透视读屏

**编号 c4 ｜ 总分 23.5/30（wow 9.0 · feasible 7.0 · value 7.5）**

- **一句话卖点**：iPhone 全程锁屏倒扣桌上：iPhone Mirroring/AirPlay 把它重绘成锚在真机上方的等大空间手机，6 位验证码自动跳成卡片；PICO 相机还能端侧 OCR 直接读懂桌上手机、Apple Watch 通知和合成器小屏，一眼把数字拖进登录框。
- **目标用户**：PICO 系统工程师（Phantom iPhone 桥接）、安全研究员（PocketPortal 验证码/信任边界）、音乐人（SightRead 读合成器小屏）、主播与多设备用户（2FA 痛点）、注重隐私但不想摘头显的 iPhone 用户；PICO 独占相机能力的展示人群。

**核心体验流程（眼手交互）**

1. **手机分身就位**：Mac 端 fleet 代理用 ScreenCaptureKit/CGWindowList 按窗口捕获 iPhone Mirroring（不是在 PICO Connect 投来的 Mac 桌面里再嵌套小屏），H.264 低延迟回传；或头显侧载 AirPlay 接收 APK（AirScreen 类成熟接收端或 Go 实现）经同局域网/tailcat 收 iPhone AirPlay 镜像与音频；Spatial Compose 用彩色透视 + dToF + WorldAnchor 把手机形玻璃面板稳定悬浮在实体 iPhone 上方。
2. **验证码成卡**：验证码经 Mac 侧获全盘访问后只读 Messages 数据库中的 SMS/2FA、镜像流端侧 OCR 或直接光学 OCR 提取；代码卡以金框样式锚在被读屏幕物理位置，一键交 c3 GazeVault 通道填充。
3. **透视读屏 SightRead**：经 `XR_PICO_camera_image` 授权取帧或 `XR_PICO_secure_mixed_reality` + `XR_PICO_readback_tensor` 在 Hexagon NPU 跑量化 OCR/检测（SpatialML/LiteRT，Tensor.Readback，参考 `examples/spatialml-litert`）；仅在视线 dwell 或捏合触发时取帧、全部端侧、帧不出局域网。
4. **读什么**：识别对象包括物理 iPhone 锁屏/通知上的 2FA（正好补上拿起真机导致 iPhone Mirroring 互斥断开的痛点）、Apple Watch 表盘通知、音乐设备小屏（合成器 Patch 名/调音台电平/声卡采样率）与 PS5/Steam/1Password 的 QR 配对码。
5. **拖卡投递**：结果以金框卡片用 dToF 锚定在被读屏幕物理位置；捏合可把验证码卡「拖」进目标窗口（经 c3 注入），或写入设备档案/经 MCP 完成配对（如扫 QR 配网）。
6. **硬边界与宽限**：遇到 Apple Pay/银行/Face ID 保护应用等 Secure Enclave 硬边界不做任何绕过，改为在真机方位投呼吸光环 + 语音提示，复用 wear-guard 35 秒短 TTL 给「掀开头显刷脸」留宽限，刷完放下头显幻影面板原样恢复。

**技术方案**

- **iPhone 镜像**：macOS iPhone Mirroring（连续互通）窗口经 ScreenCaptureKit 单窗口采集 → H.264 → WS/FLV 到 PICO；AirPlay 接收用开源 AirPlay 协议实现（或侧载成熟接收 APK）；注意 iPhone Mirroring 与实体 iPhone 解锁/使用互斥，因此物理 OCR 路径是互补而非替代。
- **Messages 读取**：Mac 端只读 `~/Library/Messages/chat.db`（需 Full Disk Access，用户授权），解析最新 SMS/2FA 正则；不修改数据库；或用 AppleScript/Continuity 回复路径（发 iMessage/SMS 经 Mac Messages）。
- **端侧 OCR**：PICO 相机帧经 SpatialML securemr/readback 或 LiteRT（PP-OCRv4 mobile Int8 / 数字识别小模型）跑 NPU；dwell 触发取帧 + 防抖多帧投票；QR 用 ZXing/ML Kit 类；结果与 dToF/相机外参反投影到物理屏幕位置生成锚点卡。
- **空间共址**：手机形面板尺寸按真机实测（dToF 量或用户标定一次），WorldAnchor 钉在桌面手机位；深度测试让真实手机边缘与虚拟面板正确穿插。
- **投递**：验证码卡 → c3 KeyFill 的 intent 通道（`gazevault.fill`）；QR/设备信息 → NetSight 配对/GeoBind 设备档案 MCP。
- **隐私**：相机帧端侧处理、不上传、用完即弃；OCR 结果本地存储；明确 Secure Enclave 边界与「刷脸宽限」流程。

**MVP 范围（1–3 天）**

- Day 1：Mac 读 Messages 最新验证码（或预置一条测试 SMS）→ 空间金框卡锚在手动放置的 iPhone 锚点上方 → 捏合把代码经 c3 最小注入路径填进一个登录框（或先做复制到剪贴板 + ADB 注入）。
- Day 2：iPhone Mirroring 窗口 ScreenCaptureKit 采集 → PICO 手机形面板低延迟显示（或 AirPlay 接收 APK 切片二选一）+ 面板与真机共址标定。
- Day 3：SightRead 端侧 OCR 切片（dwell 触发拍物理 iPhone/手表/一张验证码图片，PP-OCR/LiteRT 出 6 位数字 + 金框卡）+ QR 码识别一个 + 60 秒演示（手机倒扣→验证码跳卡→拖进登录框；看合成器小屏读 Patch 名）；AirPlay 接收端与 NPU 全链路只做演示级。

**惊艳点**：倒扣桌上的 iPhone 被重绘成锚在真机上方的等大空间手机、6 位验证码自动跳成卡片，PICO 相机还能端侧 OCR 直接读懂桌上手机、Apple Watch 通知和合成器小屏，一眼把数字拖进登录框；且独占 Vision Pro 封锁相机帧的能力，传播切片极强（wow 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| iPhone Mirroring 与实体 iPhone 互斥断开、依赖 Mac | 双通路互补：Mirroring/AirPlay 看屏，物理相机 OCR 读锁屏；Mac 依赖作为增强，端侧 OCR 可独立演示 |
| XR 原始相机帧 + 端侧 NPU OCR 链路是硬边界 | 复用 `examples/spatialml-litert` 与 SpatialML readback 既有验证路径；MVP 用 dwell 单帧 + 轻量 OCR，不做持续流 |
| 读 Messages 数据库需要全盘访问且敏感 | 只读、本机、用户显式授权；文档说明；演示用测试验证码；不做任何写入 |
| OCR 误读验证码（0/O、1/I） | 多帧投票 + 验证码字符集约束 + 置信度 + 卡面可手动修正；投递前显示代码 |
| AirPlay 接收协议兼容/DRM | 用成熟接收端或开源实现；不捕获 DRM 内容；镜像仅用于自有设备 |
| 与 c3 功能重叠 | c4 专注「取码/读屏/幻影手机」的感知面，c3 专注「寻址填充/授权」的执行面，二者通过卡片协议衔接 |
| Secure Enclave/Apple Pay 边界 | 明确不绕过；改为提示刷脸 + 35s 宽限 + 面板恢复；合规叙事写入文档 |

**挂靠项目 / 新仓库名建议**：相机/NPU/OCR 复用 **`pico-space-pro-kit`** 的 SpatialML/LiteRT 示例与 cast camera；验证码填充交 c3 **`gazevault-xr`/`keyfilld`**；锚点注册表复用 **`netsight-mr`**；新仓 **`phantom-iphone-xr`**（空间手机面板 + Mac Mirroring 采集器）与 **`sightread`**（端侧 OCR/QR 引擎，端口 `:9619`）。

---

## 3. 其余候选一览表（15 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| SpaceDeck 空间导演台：多屏矩阵的逐帧仪表、卡顿取证与自愈 | 22.5 | 把官方 PICO Connect 黑盒变成每屏编码/接收/呈现帧率实时仪表，停帧自动重启并保存对时证据，手机或 Watch 一键换布局切源。 |
| PicoDirector 手机导演台：iPhone 上的头显监视器与一键接管 | 22.3 | 访客戴着你的 PICO 体验时，iPhone 看他眼中的 4K 第一视角，一键把链接扔进头显变立体窗、切 App、截图录屏，卡住时手机 ADB 接管。 |
| RoomShift 场景位移：腰带位置驱动全屋设备自动换场 | 22.3 | 腰上的 PICO 体感追踪器知道你走到书桌还是沙发：进书桌区多台 Mac 工作墙展开、1Password 待命，进沙发区工作屏收起、PS5/Switch 巨幕与手柄通道点亮。 |
| WatchPulse·CrownDial：Apple Watch 表冠加 IMU 加触觉的腕上空间舵 | 22.2 | 转表冠就是带刻度阻尼的物理旋钮：环拍时间轴逐帧 scrub、推子精确到格，每过一格手腕「嗒」一下、PICO 手柄宽频触觉同步轻叩，Core Haptics 把授权/PS5 震动/告警编成腕上语言。 |
| PortAudit MR 外设鉴真台：插上 PICO 就能看 USB/HID 描述符树与 BadUSB 判词 | 22.0 | 二手 DualSense、可疑 U 盘、充电线、MS2130 采集棒插上 PICO，透视画面立刻展开完整 3D USB 描述符树并给出「正品/仿冒/BadUSB 伪装」空间判词，分析全端侧离线。 |
| Space Patch Bay 空间接线板：把手伸进空气给全屋 DAW 接 MIDI 线 | 21.9 | 实体合成器、电钢琴、鼓机 USB-C 直插计算盒免驱识别，裸手在空气里把 MIDI 线「插」向任意 Mac/Windows 的 Logic/Ableton/Reaper，一个和弦全屋工程同时收信号，改路由零拔线、可分叉多播。 |
| Follow-Me 游戏接力链：电视到 150 寸空间巨幕再到 iPhone 的同一局迁移 | 21.6 | 客厅电视打 Boss 到半血想躺床：戴 PICO 3 秒同一会话被空间巨幕接管、DualSense 扳机阻力与震动连续；出门摘镜后 iPhone 弹出深链，点开 Remote Play/Xbox/Moonlight 续同一局。 |
| WristWand 腕上魔杖：Apple Watch 是 MR 健身最贴身的 6DoF 手柄与心率导演 | 21.5 | 戴 PICO 打拳时手腕上的 Watch 就是魔杖：甩腕出拳按 IMU 真实轨迹劈出空间光刃，命中双端震动，视野边缘心率环变色，教练幽灵按区间喊降速加难，成绩写回 Apple 健身记录。 |
| PeripheralBridge 头上万能外设：PICO 的 4K 文档相机、降噪麦与眼控鼠标跨机桥 | 21.2 | PICO 的彩色相机、麦克风阵列和原始眼动变成多台 Mac/Windows 共用的无线 4K 文档/白板相机、降噪麦克风和眼控鼠标，戴上即接管当前活跃主机，摘下自动归还原生外设。 |
| PartyRoom 空间游戏客厅：浏览器入座的跨设备观战共斗房 | 20.6 | 朋友不用头显、不用装 App：iPhone/Mac/Windows 浏览器打开链接就坐进你的 MR 游戏客厅，看主机实况、语音聊天、在巨幕上钉发光箭头和反应表情，他们的声音在你房间里有方位。 |
| GigDeck 演出导演台：空间里排好整场 Setlist，Watch 数拍、iPhone 提词接管舞台 | 20.6 | 排练室里眼前悬浮 12 张曲目卡和设备拓扑，捏一下《夜航》Mac 上 Logic 跳到指定 BPM 工程、MIDI 路由就位、Watch 四拍 count-in 震动、iPhone 谱架翻到和弦页；正式上台摘镜抬腕切歌。 |
| ThreadSight 链路显形：把 Apple 接力与跨设备信任协议变成可回放的空间光链 | 20.5 | Watch 靠近解锁、iPhone AirPlay、通用剪贴板接力、PS5 串流隧道全部变成锚在真实设备之间、带 RSSI/RTT/吞吐与毫秒时间线的发光贝塞尔光带，完整解锁仪式可在 3D 中回放。 |
| TwinLens 双瞳：iPhone 是可伸进机柜深处与设备背后的第三只眼 | 20.3 | 把 iPhone 随手伸到机柜缝隙、桌下、路由器和 PS5 背后，它的实时画面成为与头显 dToF 深度融合注册的「远程视点」浮在眼前，端侧 NPU 圈出异常端口并在真实网口钉红色锚点。 |
| 手柄交换机 GhostPad·ControllerBridge：一只手柄靠视线与内核 HID 喂饱三主机 | 19.9 | DualSense/Switch Pro/Xbox 手柄永远配对 PICO，常驻路由守护按凝视焦点把 HID 报告注入 Chiaki/Moonlight，或用 BluetoothHidDevice/UHID 中继给 HDMI 采集的主机并回传震动，还能录制回放、跨族重映射、一键连招。 |
| PhoneWand·PalmType：被头显相机追踪的真实 iPhone 就是 6DoF 掌心板 | 18.8 | 低头透过彩色透视看见掌心真实 iPhone，直接在原生键盘盲打、在真屏上滑动；PICO 用相机加 dToF 加端侧 NPU（AprilTag 兜底）解算手机 6DoF，虚拟触控板与键盘严丝合缝锚在真机上，挥手机就是空间魔杖。 |

> 备注：本表按总分降序，同分按融合评审的「现有栈复用度 + 3 天闭环确定性」排序（`PicoDirector` 与 `RoomShift` 同为 22.3，前者复用 cast/ADB 接管链更直接列前；`PartyRoom` 与 `GigDeck` 同为 20.6，前者与 c16 PhonePads 协议同源列前）。REST 中多个候选是 Top 10 的切片或延伸：`GhostPad` 是 c8 手柄调度的内核深化，`PhoneWand`/`WatchPulse`/`WristWand` 是 c5/c12 的输入模态扩展，`PartyRoom` 是 c16 的观战侧，`SpaceDeck`/`PicoDirector` 是 c13/c11 的运维面，`RoomShift` 是 c1/c13 注册表的场景编排层。

---

## 4. 组合与落地路线建议（赛期视角）

1. **先定公共契约（Day 0，半天）**：冻结两套协议——**PhonePads 输入协议**（手机/Watch/浏览器 → WS 网关的 `pair/state/input/haptic` schema，c16 与 c5 共用）和**舰队空间注册表**（anchor ↔ machine/window/console/credential 的绑定、配对、allowlist、审计五件套，c1/c2/c8/c13 共用）；所有新点子只做协议的皮肤或适配器。
2. **冠军主攻（3 天）**：**c16 客厅军团·PhonePads Arena** 做完整单场景闭环并录制主演示视频。它对现有空间小游戏栈与 cast 传播链复用度高、第一帧奇观最强、且 PhonePads SDK 有开源生态外溢；一台手机 PWA + 一个真手柄即可保证评委亲手玩到。
3. **生态枢纽并行（可由另一成员/Agent 同期推进）**：**c5 Pocket Deck** 的「扫码 PWA + WS 网关 + MCP 同构」是 c16 手机端、c13 输入路由、c11 直播控制台的共同底座；先交付触控板/全键盘/宏键与两个换皮布局，中文 IME 作为第二天增量。
4. **旗舰演示与独占王牌（各 1 天切片）**：**c8 Console Atrium** 用两路真实串流/采集 + 锚定巨幕出电影级素材；**c12 EyeAvatar** 备妥 VTube Studio 与模型，做「盯弹幕→分身瞟眼 + Watch 心率」15 秒切片；**c4 SightRead** 做「验证码金框卡 + 端侧 OCR」单帧切片。
5. **信任三角打包叙事**：**c1 守夜环（在场）→ c2 印信台（批准）→ c3 GazeVault（填充）** 串成一条「戴镜在场、凝视审批、Watch/Face ID 副签、凭据零明文进头显」的安全故事线，共用 Consent Broker 与审计；c4 的验证码卡作为 c3 的感知上游。
6. **集大成者后置**：**c13 窗舰队**与 **c11 Stream Cockpit** 子系统最多，3 天内只交付「官方 PICO Connect 屏 + 凝视选目标 + 路由输入」的星座 demo 与「OBS 面板 + 巡检绿红环」主线；它们依赖前五项的协议与兄弟桥，适合赛后作为开源旗舰持续迭代。
7. **统一安全与合规叙事**：凭据/解锁类坚持 Zero Bypass（只编排 Apple/微软/1Password 官方链路，不碰 Secure Enclave/锁屏/PAM 认证机制本身）；所有写操作「白名单 + 分级确认 + 短 TTL 令牌 + 只增审计 + 执行后回验」；手机 PWA 作为独立信任域用 Face ID/WebAuthn 副签；演示环境用测试账号、模拟弹幕与预置封面，避免在评审现场触碰真实凭据与家人设备。

---

## 5. 主要公开依据（仓库、平台与协议）

- `Boulea7/pico-space-pro-kit`：README、`skills/spacepro/SKILL.md`（64 MCP 工具 / 36 只读、CLI 信封与退出码、八条安全铁律）、`skills/spacepro-zero-to-hero/SKILL.md`（8 仓自动配置）、`internal/adb`、`internal/cast`、`internal/gaming`、`internal/mcp`、`internal/mac`、`internal/wireless`、`scripts/install-gaming-apks.sh`、`scripts/verify-all-repos.sh`、`examples/spatialml-litert`、`examples/webspatial-react`、`examples/openxr-native`；`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`（Watch Auto Unlock、`pam_tid`/`pam_watchid`、1Password CLI 10 分钟/12 小时会话、SSH Agent Socket、iPhone Mirroring、`caffeinate` 佩戴跟随）、`docs/CONTROLLERS_AND_TRACKERS.md`（HyperSense 50–500Hz、26 关节手追踪、眼动权限）、`docs/PLAYSTATION_AND_BEYOND_VISION.md`（Chiaki/PXPlay、Moonlight/Artemis、better-xcloud、MS2130 UVC、官坞 DP/HDMI、内核 HID/UVC 配置与 VID/PID）、`docs/APP_FUNCTIONS_CATALOG.md`（14 包 294 项 App Functions、`com.picoxr.qrcode`）、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（170+ OpenXR 扩展、`XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking`、`XR_META_environment_depth`、IMX611 dToF、相机规格、权限名）、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/WIRELESS_AND_NETWORKING.md`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`（scrcpy 音频劫持、PICO Connect 麦缺陷、WebView 冻结、phantom 进程上限）。
- `Boulea7/netsight-mr`（`:9477`）：netdeck-bridge 协议 v0.2.0（mDNS `_netsight._tcp`、六位配对、scope、anchors、actions、`confirm_token` 1500ms、五发现引擎与多协议适配器）。
- `Boulea7/holovoice-xr`（`:9488`）：前台麦克风守护、sherpa-onnx v2.0.3（TEN-VAD/SenseVoiceSmall/CAM++）、说话人锚定双语字幕 WS。
- `Boulea7/gazedrop-xr`（`:9499`）：凝视投递、`gazedrop://beam` 深链、X25519 同意门与 SHA-256 回执。
- `Boulea7/neon-coaster-xr`、`Boulea7/persona`、`Boulea7/buffin`、`Boulea7/open-lark`：空间游戏技术栈与 Night-City 美术模板、本机 AI Agent 空间客户端与 Watch 配套模式、飞书替代客户端（本地只读服务与写入授权流程）。
- PICO 官方公开资料：PICO Space Pro / PICO OS 6 / Android 16、PICO Spatial SDK / Spatial Compose 6.3.x（Tracking Pack `EyeTrackingProvider`/`HandTrackingProvider`/`WorldTrackingManager`）、OpenXR 扩展与权限（`EYE_TRACKING`、`ETFR`、`HAND_TRACKING`、`SPATIAL_DATA`）、SpatialML（`com.pico.spatial.ml:securemr`、`readback`/`XR_PICO_readback_tensor`）与 LiteRT/QNN、WebSpatial、PICO Connect 多虚拟屏与 `pico-cli app-function`、官方拓展坞视频输入。
- Apple / Microsoft 公开机制：Apple Watch Auto Unlock 与手腕检测、WatchConnectivity、HealthKit、LocalAuthentication/LAContext、Face ID、WebAuthn/passkey、1Password CLI/SSH Agent/Watch 解锁官方策略、iPhone Mirroring 与 Continuity Camera、Messages 数据库只读访问边界、macOS ScreenCaptureKit/CGWindowList/Accessibility/CGEvent、`pam_tid`/`pam_watchid`/`sudo_local`、`caffeinate`/CGSession 锁屏；Windows Graphics Capture、SendInput/UI Automation、LockWorkStation、Dynamic Lock、gsudo/UAC。
- 游戏与手柄公开生态：Chiaki/Chiaki-ng、PXPlay、PS Remote Play 与远程唤醒、better-xcloud/Greenlight、Moonlight/Artemis + Sunshine（HEVC/AV1）、Android 内核 HID（`hid-playstation`/`playstation_ff`/`xpad`/`hid-nintendo`）、UHID/UINPUT、Bluetooth HIDP、DualSense/Xbox/Switch Pro VID/PID 与 keylayout、HyperSense LRA。
- Web 与 VTuber 公开协议/API：React/Vite PWA、WebSocket、mDNS/DNS-SD、Pointer Events、DeviceMotion（iOS 权限）、Vibration API、Web MIDI、WebAuthn；VTube Studio 本地 API/OSC、VMC、VRCFT/OSC、Live2D 参数；Android AutofillService、InputMethodService、AccessibilityService；OBS WebSocket v5；sherpa-onnx、PP-OCR/LiteRT、OpenCV、ZXing；B 站直播弹幕公开协议（仅 c11 可选层）。
