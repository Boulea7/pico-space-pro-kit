# 10 · Vision Pro 对照与迁移：Apple Vision Pro 经验如何落到 PICO Space Pro 与 Spatial SDK

> **文档定位**：这是「PICO Space Pro 开发与生态」飞书系列的第 10 篇，面向已经或准备做过 Apple Vision Pro（下称 AVP）/ visionOS 开发、现在要在 **PICO Space Pro**（型号 `B3110`，平台标识 `SM8850P`，PICO OS 6.3 / Android 16，Spatial SDK 6.3.4）上做原生空间应用的团队与 Agent。
>
> 本文交付三件事：① 硬件、交互、生态、开发体验四张对照表，**每一行都带来源编号**；② AVP 开发者痛点与 PICO 的机会（含我们自己项目的落点）；③ visionOS 概念到 Spatial SDK / WebSpatial / Unity 的迁移速查表与开工门禁。
>
> **证据截止**：2026-12-05。外部调研快照主要为 2026-12-04（本仓 `docs/research/claude-sweep/` 四份 AVP 报告均在当日做过 URL 与数值复核）。
>
> **证据分级**：【官方】平台/厂商文档与新闻稿；【本仓实测】本仓库在 B3110 真机上的探针与现场记录；【媒体】媒体/研究机构报道；【社区】Reddit/HN/论坛/开发者博客的个人经验或归档快照；【待验证】尚未取得一手证据或需在 PICO 真机复核。
>
> **素材说明**：本文基于仓库内 `docs/VISIONOS_MIGRATION_AND_PITFALLS.md`、`docs/ECOSYSTEM_AND_REVIEWS.md` 与 `docs/research/claude-sweep/avp-*.md` 四份 AVP 专题报告，并补入同目录 `pico-official-dev.md` 的 Spatial SDK API 矩阵。任务清单提到的 `docs/research/avp-to-pico/` 目录截至本文写作时**尚未生成**，其预期内容已被上述四份报告覆盖，故无额外引用。
>
> **引用约定**：方括号编号对应文末「来源清单」，`[1]`–`[12]` 是本仓库文档（相对路径），`[13]` 起是外部来源 URL。社区帖的分数/评论数为调研日归档快照，只代表信号强度，不代表市场规模。

---

## 0. 一页结论

1. **两台机器不是同代思路的同构产品**。AVP 现行 M5 款是「头显本体集成全部计算、封闭生态、高单价、小存量」；PICO Space Pro 是「264g 头显 + 390g 外置计算主机分体、Android 16 开放底座、全功能 USB-C/DP、2026-12 中国区先发」。重量分布、接口开放度、侧载合法性、传感器开放度是四个结构性差异，不是参数微调。[1][13][57][58]
2. **AVP 三年踩出的设计定论可以直接抄成 PICO 的工程规范**：60pt 热区、16pt 间距、17pt 正文、视线只瞄准/捏合才提交、单底部胶囊 + 左轨导航、玻璃只做功能层、90fps 与量化渲染预算。本仓 CE-001–CE-016 与 WhiteGlass 令牌已经把这些落成 dp/sp 与 Lint 规则，迁移时**换算单位即可，不要重新发明**。[2][4][15][16][18]
3. **最大的平台差异在眼动与传感器开放度**。AVP 上 App 在用户捏合前拿不到视线落点，主相机双目流是企业 entitlement + license，原始 LiDAR 深度对消费 App 封锁；PICO OS 6 向第三方开放 `EyeTrackingProvider`、26 关节双手、`MeshTrackingManager`（25 类语义）、`WorldTrackingManager`（每应用 1024 锚点）、`XR_PICO_camera_image` 与 SpatialML SecureMR/Readback。**但交互纪律必须沿用 Apple 的共识：gaze 只瞄准，提交靠捏合/手柄/语音**——开放数据不等于可以把 gaze 当连续鼠标。[3][7][26][27]
4. **AVP 社区最强烈的八个愿望，恰好是 PICO 的原生能力**：合法侧载、主相机访问、多 Mac 屏与逐 App 窗口、开放文件系统/本地媒体、自动化动作、手柄/HDMI 外设、PC/云串流、多用户交接。AVP 用户甚至已经在用 Klepton 这类翻译层把 Quest/Android VR APK 跑上 visionOS；这些 APK 在 PICO Space Pro 上是原生 Android。[6][44]
5. **生态阶段不同，打法不同**。AVP 两年约 3,000 款原生应用、硬件销售额约 30 亿美元（媒体统计），Counterpoint 份额从首发季 16% 跌到 2025 年退出品牌榜单列；商店里 1,470 个目录卡片中 247 个付费卡片零评分，`$0.99` 僵尸矩阵是坟场。PICO Space Pro 刚发售、比赛与补贴密度高（中国区 Space Program 截止 2026-12-19，奖金池 ¥462,400+ 与 6 台机器；全球 Build with AI 截止 2027-02-01、$50,000、无需真机）。**正确姿势是「AVP 已验证的需求 + PICO 独占能力 + 自有项目协同」，不是把 AVP 热门 App 逐个搬运。**[5][11][36][37][38][66]
6. **迁移路线按产品价值选择，不要第一天就选最难的**：信息/协作/工具类走 Spatial Compose Planar + WebSpatial（迭代快、URL 分发、免壳）；3D 主角/游戏走 Unity Spatial Adapter 6.3.0 或 Spatial Compose ECS；已有 Web 资产用 WebSpatial 同一套 SDK 同时覆盖 visionOS 与 PICO。AVP 一线复盘的共识是「先用简单 Window App 走通工作流，再碰 Immersive Space」，首个项目超时 3 倍、UI 重写两次是常态。[3][7][39][40]
7. **性能纪律要前置且量化**。Apple 给了可直接照搬的预算：Shared Space `<250 draw calls / <25 万顶点 / <25 万三角形`，Full Space `<500 / <50 万 / <50 万`，目标 90fps；PICO 侧对应 `pico-cli scene-inspector` 与 `pico-cli perf trace`，目标稳态 72–90Hz。但这组数字是 Apple 渲染栈的阈值，迁到 SM8850P + PICO 渲染栈后要用本仓基准项目重新标定 PICO 自己的保守档。[3][7][23][24]
8. **审核与分发的坑可以提前工程化**。AVP 的模糊 2.1 拒绝、TestFlight 浏览器 OAuth 反复被拒、低清 foveated 截图、强制运动申报与隐私分组都有真实案例；PICO 侧对应 PXRC 三审、16KB ELF 对齐、R1001 分层图标、权限用途说明、审核演示账号与 3–5 分钟视频、`<10s` 离线 Demo。[3][10][22][43]
9. **我们的差异化产品矩阵已经与 AVP 缺口一一对应**：GazeDrop（注视配对 + 同意门控，Apple 做不到的 gaze 交互）、HoloVoice（离线字幕 → 相机视觉翻译）、NetSight（多协议设备 + 自动化事件）、Neon Coaster（房间感知 MR 舒适套件）、kit CLI（`perf-gate`/`qa-matrix`/`sideload`/`automator`/`workspace` 门禁），以及候选产品 Space Memory、Space Measure、Space Deck、Space Desk、Space Cinema、SoundScape、Family Handover。[5][6]
10. **本文的速查表可以直接当迁移 PR 的 Review 清单**：第 6 节的概念映射、数值卡、命令对照与 22 项门禁，配合 `docs/research/claude-sweep/avp-dev-pitfalls.md` 的完整来源表使用。

---

## 1. 硬件对照：同一品类，两种工程取舍

### 1.1 核心规格对照表

| 维度 | Apple Vision Pro（现行 M5 款，2026 年在售口径） | PICO Space Pro（B3110，2026-12-02 中国区发售） | 来源 |
| :--- | :--- | :--- | :--- |
| 产品形态 | 一体机：计算与电池集成在头显本体，外置电池包挂腰/口袋（初代起） | 分体式：头显本体 **264g**（镁铝合金 + 碳纤维 + 凯夫拉）+ 外置计算主机 **390g**（7000mAh / 54.32Wh，10 芯 100Gbps 聚合光纤、线径 4.2mm、链路时延 `<0.01ms`） | [1][13][57][58] |
| 首发/现行价格 | 2024-02 首发 `$3,499` 起（社区首发用户自述花 `$3,500`）；现行 M5 款价格以 Apple 实时页为准 | 中国大陆 16+256GB **¥15,999**（前五日首发 ¥13,499）；16+512GB **¥17,499**（首发 ¥14,999）；企业版 ¥25,000/¥26,000；2027 年起陆续海外上市，Road to VR 预估海外定价超 `$2,000` | [1][45][59] |
| 主计算平台 | Apple **M5 + R1**（R1 负责传感器/显示实时处理），**16GB 统一内存**（官方规格页 2026-12-04 核验） | 3nm 高通**骁龙至尊空间计算处理器**（真机 ADB 平台标识 `SM8850P`，Linux 6.12.58 / Android 16；第三代 8 核 Oryon 4.6/3.62GHz + Adreno 840，16GB LPDDR5X）+ 自研 **PICO Luna** 协处理器（接入 12 相机 + 1 dToF，含感知/建图/像素/色调/成像五大引擎） | [1][7][13][60] |
| 显示光学 | 双 Micro-OLED，官方口径 **2,300 万像素**级，7.5μm 像素间距，92% DCI-P3；刷新率 **90/96/100/120Hz**；Pancake 折叠光路 | 双 **1.35 英寸 Micro-OLED**，单眼 **3840×3552**（3875 PPI），默认 90Hz；两片式曲面贴合 Pancake（EP4500 树脂）；**平均 40 PPD、中心 >45 PPD**（映维网引用 45.82）；FOV **105°×85°**；面板峰值 9000 nits（入眼默认 120/最高 150 nits，95% DCI-P3）；`dumpsys display` 实测支持 7104×3840@72 与 8320×2176 / 4160×2176@72–90（Dolby Vision/HDR10/HLG）【本仓实测】 | [1][13] |
| 透视（VST）与对焦 | 双高分辨率主摄透视；固定焦平面光学为主，近距看小字/屏幕易虚焦（开发者与用户长期反馈 VAC/定焦局限） | **VST 光子到光子端到端延迟 `<10ms`**（官方称常规光照约 8ms、极暗约 10ms）；**ETAF 眼动对焦透视**（TLens 压电镜片，单次对焦响应约 1ms、全链路 `<40ms`） | [1][2][60] |
| 相机与传感器 | 共 **13 颗相机**：2 颗高分辨率主摄（18mm ƒ/2.0、6.5 stereo MP）、6 颗世界追踪、4 颗眼动、1 颗 TrueDepth；另含 **1 颗 LiDAR Scanner**、4 颗 IMU、闪烁/环境光传感器 | 真机 `SensorTest getcaminfo` 独立验证 **12 相机 + 1 dToF**：4× OmniVision `OG0VE1B`（四角 6DoF）、2× `OG01A1B`（侧向 6DoF）、4× `OV02C1B`（眼动）、2× RGB 透视流、1× Sony `IMX611` dToF；相机 HAL 暴露 `DP_IN0`/`DP_IN1` 有线输入通路【本仓实测】 | [1][13] |
| 对外数据/接口 | 消费版机身无开放数据口；`$299` Developer Strap 仍对通用 UVC 采集卡、USB MIDI、有线手柄、外置设备重重设限（价格与限制来自本仓既有调研，部分待重新取证）；主相机流属企业 API | 全功能 **USB-C Host**（内核已验证 `CONFIG_USB_VIDEO_CLASS=y`、`android.software.midi`、`CONFIG_HID_PLAYSTATION=y`）；官方选配**扩展坞**（预计 2027 年初）支持 DP/HDMI/USB-C 三路输入切换（4K/HDR10，DP 直连最高 4K90）；另有磁吸近视镜片 ¥599、Smartype 空间键盘、6DoF HyperSense 手柄、2/3/5 点 Motion Tracker | [1][2][6][12][57] |
| PC/桌面协作 | **Mac Virtual Display**：一次仅连**一台 Mac 且只镜像主显示器**；标准 16:9 最高 5120×2880（5K）、21:9 最高 3360×1440 点、32:9 最高 5120×1440 点；超宽/高刷/音频需 Apple 芯片 Mac + macOS 15.2 + visionOS 2.2；首发要求同一 Apple ID（联邦 ID/MDM 场景大量失败反馈）；visionOS 27 才补「合盖一键连」widget | **PICO 互联**支持 macOS/Windows 多虚拟屏（官方称最多三个电脑桌面模拟屏），Wi-Fi 6E/7（2×2 MIMO），无线 H.264 最高 600Mbps / USB 有线最高 1000Mbps，单眼 5184×5184（Legend+）；本仓 2026-12-04 现场实测同一 USB-C 10G 连接上 Mac 枚举**三块 3840×2160@90Hz `PICO Streaming Display`**（HDMI 档为 1 块 4K30 物理屏 + 2 块 4K90 虚拟屏）【本仓实测，逐屏呈现帧率仍待测量】；DP 直连 PCVR 适配在推进 | [1][9][30][46][65] |
| 系统与开发底座 | visionOS（2024 年 1 → 2025 年 26 → 2026 年 27）；SwiftUI + RealityKit + Reality Composer Pro；兼容未修改 iPad/iOS App（开发者可 opt-out） | **PICO OS 6（Cloud Crystal 设计语言）/ Android 16**；Spatial SDK 6.3.4（Kotlin + Spatial Compose + ECS）、Unity `com.bytedance.pico.xr` 6.3.2 + Spatial Adapter 6.3.0、WebSpatial Chromium M138 零壳运行时、Native OpenXR（真机枚举 170 个扩展）；系统检出 **294 项 App Functions**（14 包）【本仓真机 `pico-cli app-function list`】 | [1][2][7] |
| 市场节奏 | 2024-02 上市；截至 2026-02（两周年）App Store 约 **3,000 款原生 visionOS 应用**，两年硬件销售额约 **$30 亿**（媒体转 Appleinsider 统计，Apple 未公布官方计数）；Counterpoint 份额 2024Q1 16% → 2024Q4 1% → 2025 各季约 4% → 2025Q3 起退出品牌榜单列；2026Q1 Meta 58%、PICO 约 5% | 2026-12-02 中国区开售，海外 2027 年起；发布前已有 GDC 2026 预热、FCC/日本 MIC 认证追踪、极客湾/影视飓风首发上手；截至 2026-12-03 尚无独立第三方基准/拆解复测；字节系全球渠道与 PICO Store/Vibe Lab/比赛体系同步启动 | [1][36][37][59] |

> **证据边界**：PICO 的亮度、PPD、8/10ms 延迟均为官方发布口径或现场演示信息，截至 2026-12-05 无独立机构仪表复测；AVP M5 规格经 Apple 官方规格页 2026-12-04 核验 [13]，但「600–650g 压脸 30–45 分钟疲劳」是用户/开发者长期反馈与本仓母文档记录的体验事实，不是 Apple 标称值 [2]。

### 1.2 硬件差异对开发的三个实际影响

1. **热与佩戴时长的位置变了**。AVP 的 SoC 在头显上，重量与热量都压在面部，大量用户 30–45 分钟出现压痕与颈酸，应用单次时长被物理锁死 [2]；PICO 的计算在 390g 外置主机里，头显端不积热、重心压力小，长会话条件更好——但 `SM8850P` 主机仍会热节流，端侧 NPU 推理、游戏、扫描等持续负载必须做热自适应与 30 分钟 soak [3]。
2. **接口开放度决定产品边界**。AVP 消费版的单虚拟屏、无数据口、相机企业围墙，逼出了 Signulous 签名侧载、Klepton 翻译层、Elgato 采集卡 + 各种 App 拼凑的灰色生态 [6][44]；PICO 的 USB-C Host、UVC/MIDI/HID 内核配置、DP_IN、三虚拟屏、ADB 侧载是文档化能力，「一根线 + 一个 CLI」就能做外设工作台 [9][12]。
3. **光学与对焦把可读性门槛抬高也放宽**。两者都是高 PPD Micro-OLED + Pancake，边缘色散都要求正文 ≥17dp Medium、避免细字重；PICO 多了 ETAF 压电跟焦，近看物理桌面/设备更清晰，但 UI 仍应避免让眼睛在 `<0.5m` 与 `>4m` 焦点间快速切换，且不要用大面积峰值纯白 [2][4]。

---

## 2. 交互对照：同一套「眼手共识」，不同的开放度

### 2.1 输入范式与眼动隐私模型

| 维度 | Apple Vision Pro / visionOS | PICO Space Pro / PICO OS 6 | 来源 |
| :--- | :--- | :--- | :--- |
| 默认交互范式 | 注视瞄准 + 捏合提交（「视线只负责瞄准、捏合负责提交」）；系统对注视元素施加 hover 高亮；`60pt` 命中热区 | 同样以**眼动注视 + 捏合/射线点选**为默认一等输入；Shared Space 由系统分发 gaze-pinch 事件；WebSpatial 在捏合确认前不派发 `:hover`/`pointerenter`，捏合瞬间同步触发 `pointerover/enter/down` | [2][4][15] |
| 原始视线数据 | **App 拿不到**。官方隐私文档：系统处理眼/手数据但「without passing the information to apps directly」；HIG 原文「visionOS doesn't provide direct information about where people are looking before they tap」；自定义 hover 效果在 App 进程外执行，**不能在 hover 里跑代码** | **对开发者开放**：`EyeTrackingProvider`（`start()/stop()`、`dataFlow` 或 ECS `latestData`，返回 gaze position+direction 的 `EyePose`，需坐标转换）；运行时权限 `com.picovr.permission.EYE_TRACKING`，**仅 Full Space**；另有 ETFR 注视点渲染（`XR_META_foveation_eye_tracked` / `com.pico.xrpermission.ETFR`） | [3][7][26] |
| 手部追踪 | 标准 SwiftUI 事件自动获得眼手交互；只有需要手位置（如把 3D 内容绑手上）才用 ARKit，且必须 Info.plist 用途说明 + 首次弹窗 + **必须呈现 ImmersiveSpace**（打开时系统隐藏其他 App）+ 拒绝降级；Unity PolySpatial **Bounded 模式不持续提供头/眼/手位姿**，LEGO 移植团队原话「We didn't know what people were looking at」，最终把选中重做为 pinch 事件模型 | `HandTrackingProvider`：**双手各 26 关节**；`leftPinch/rightPinch`（`pinchValue` 0–1、`pinchPose`、`isReady`）与 `leftAim/rightAim`（瞄准射线、`aimValue`）；权限 `com.picovr.permission.HAND_TRACKING`，仅 Full Space；对应 `XR_EXT_hand_tracking`；系统级 gaze-pinch 在 Shared Space 无需直接读原始数据 | [3][7][41] |
| 触摸/多点限制 | Apple 提交页明确 **AVP 最多支持 2 个同时触摸事件**；iPad 的 44pt 触摸目标在臂长眼动+捏合下已接近可靠选择极限 | 眼手 + 26 关节手势 + 6DoF 手柄 + 蓝牙/USB 键鼠（`XR_ANDROID_mouse_interaction`）多模态；无「最多 2 触摸」的同类公开限制；每个交互仍必须能只靠眼手完成（本仓硬规则） | [2][3][22] |
| 手柄生态时间线 | 首发无原生 6DoF 手柄；2024-12 被曝与 Sony 洽谈；**PSVR2 Sense 到 visionOS 26（2025-06）才经新 `accessory tracking` 类别被识别为游戏手柄**（r/VisionPro 帖 236 分/94 评论）；**visionOS 27（2026-06）才允许覆盖手柄 Home 键**（此前按 Home 触发系统主界面，串流/模拟器体验残缺） | 随机/可选 **PICO HyperSense 6DoF 空间手柄**与体感追踪器；内核已验证 **DualSense**（`054c:0ce6`/`0df2`、`CONFIG_HID_PLAYSTATION=y`、`CONFIG_PLAYSTATION_FF=y`）、Xbox/8BitDo 等；Android 上无系统 Home 键劫持问题；`spacepro gaming controller-check` 已做枚举/震动诊断 | [6][7][12] |
| 键盘与文字输入 | 空中虚拟键盘无触觉、输入慢且累手；移植表单 `autoFocus` 自动弹键盘是头号体验杀手；Mac 蓝牙键盘/触控板可透传；M5 长期用户吐槽虚拟键盘「窗口小、按钮少、三层切换」 | 同样禁止启动/切页 `autoFocus`；输入优先级：情境芯片/语音 + 294 项 App Functions > 物理键盘透视（`PICOKeyboardTrackingManager` / OpenXR `XR_PICO_keyboard_passthrough_state`）> PICO Connect 复用桌面键鼠 > 空间虚拟键盘兜底；官方 Smartype 空间键盘在配件路线上 | [2][3][6][7] |
| 语音与自动化入口 | 语音听写可用；但「快捷指令」在 visionOS 上以 iPad App 形态运行，**截屏、获取剪贴板、拨打电话动作不可用，Open App、Recognize Sound 等自动化触发器不可用** | 内置豆包多模态系统交互；App Functions 覆盖剪贴板/输入/语义快捷执行/系统设置；Android Intent/Broadcast、无障碍、`adb shell`、`pico-cli interact`（语义节点枚举与动作）、本仓 `spacepro mcp serve`（36 只读 / 64 含写工具）构成自动化层 | [1][6][7][29] |
| 舒适/晕动边界 | HIG 定义 Shared/mixed/progressive/full 阶梯；progressive/full 下系统定义约 **1.5m 边界**，头部接近时体验淡出、彩透增强；内容应放在至少 **1m** 外；默认窗口 1280×720pt、首开距人约 **2m**、表观宽约 3m；Digital Crown 调沉浸度 | PICO OS 6 对应 `Stage` style 1 Mixed / 2 Progressive / 3 Full；VST `<10ms` 彩透 + ETAF；本仓规范 Planar 默认视距 **1.75m**、内容重心低于视线 `-5°~-10°`、高频操作控制在水平 `±30°`；游戏必须提供瞬移/snap turn/vignette/强度调节与一键回透视（PICO 侧系统边界数值待真机核验） | [2][4][7][21] |

### 2.2 人体工学量化指标对照（可直接写进 Lint）

| 指标 | Apple HIG / visionOS 官方数值 | PICO OS 6 / 本仓 CE 与 WhiteGlass 规则 | 来源 |
| :--- | :--- | :--- | :--- |
| 交互热区 | 自定义按钮目标 **60×60pt**（指尖/指针/眼/遥控器通用），必须有 press state | 可点元素含不可见扩展热区 **≥60×60dp**，主操作胶囊高 56–64dp | [2][4][18] |
| 元素间距 | 每项边界四周 **≥16pt** 留白，或相邻项中心距 **≥60pt** | 常规控件间距 **≥16dp**（推荐 16–20）；破坏性操作隔离 **≥24dp** + 二次确认或 1.0–1.2s 长按确认环 | [2][3][15] |
| 一行按钮数 | 同一行最多 **3 个图标按钮或 2 个文字按钮**；每视图 prominent 按钮 1–2 个 | 底部单胶囊承载 **3–5** 个语境主操作；左轨顶层视图 3–5 项、默认收起 | [2][4][17] |
| 正文字号 | 系统字体 visionOS 默认 **17pt、最小 12pt**；避免 Ultralight/Thin/Light，优先 Regular/Medium/Semibold；Dynamic Type 用更粗版本，新增 Extra Large Title 1/2 | 正文 **17–19sp Medium（500）及以上**、行高 1.35–1.4×；标题 22–28sp SemiBold；**12–14sp 仅限非关键装饰标签**，不得用于可操作/可读信息 | [2][3][16] |
| 文字呈现 | 「In general, prefer 2D text」；默认白字配系统材质；绑定 3D 点的标签用 billboarding；**不要靠阴影提升对比**（空间中没有准确投影面）；必须支持 Dynamic Type 全档 | 字幕/消息/文档一律 2D 平面高对比；3D 标注默认 billboard；文字用近黑蓝 `#0B1220` 而非纯黑；白面对比度 ≥4.5:1（WCAG AA）；提供字号设置 | [3][4][16] |
| 窗口/圆角 | 默认窗 1280×720pt；系统 glass 材质不可改；圆角与硬件同心（Liquid Glass 口径） | 外窗圆角约 28–32dp，同心圆角 `R_inner = max(8dp, R_outer - padding)`（外 28/内边距 12 → 内卡 16）；胶囊全圆角；禁止 `1px` 高对比分割线与黑/深灰实描边 | [2][4][14] |
| 悬停噪音 | 系统 hover 高亮由进程外施加；设计上不得让视线扫过触发必需逻辑；第三方实践总结 hover 预览/微手柄在眼动下造成 Hover Spam | 禁止 gaze-enter 挂音效/Toast/弹窗/网络请求/布局跳动；音效与震动仅在锁定（Lock）/提交（Commit）瞬时触发，且有显眼静音开关 | [2][3][15] |
| 帧率 | 系统以 **90 FPS** 为目标持续提交新帧；掉帧在 Persona/SharePlay/视频/滚动最易被察觉；有开发者指南称审核可能以「Performance below 90fps」拒审（作者经验，非公开条文） | 稳态目标 **72–90Hz**（按项目），开 ETFR；发版前 `pico-cli perf trace record` + `scene-inspector` 抽检；中国区大赛准入要求连续运行 30 分钟无崩溃/卡死/数据丢失 | [3][11][23] |

---

## 3. 生态与分发对照：小而高 ARPU 的封闭精品场，对刚起步的开放比赛场

### 3.1 市场与应用生态

| 维度 | Apple Vision Pro 生态 | PICO Space Pro 生态（截至 2026-12-05） | 来源 |
| :--- | :--- | :--- | :--- |
| 原生应用规模 | 两周年约 **3,000 款**原生 visionOS App（媒体统计，Apple 未公布）；另有 100 万+ 兼容 iOS/iPadOS App（2024-02 官方新闻稿口径）；首发期 Netflix/YouTube/Spotify 因开发者 opt-out 缺席，Android Authority 作者称兼容 App 约 150 万 | PICO Store / Vibe Lab / Early Access 体系刚随 OS 6 启动；中国区已有播放器、文件管理（AnExplorer 专业版标价 ¥99.9）、媒体同步（再度光年）等付费实证；官方样例与开源仓库在 GDC 2026 后密集放出；英文开发者社区讨论尚薄，中文社区与官方渠道是主阵地 | [1][5][32][37][45][54] |
| 硬件份额/销量信号 | Counterpoint 季度追踪：Apple 全球 XR 出货份额 2024Q1 **16%**（首发季）→ Q4 **1%** → 2025 各季约 4% → 2025Q3 起不再单列（并入 Others）；同期 Meta 2026Q1 约 58%、PICO 约 5%、Sony 7%；2026Q1 VR 同比 −17%、AR 眼镜 +136% | PICO 2025 年各季份额约 4–5%；Space Pro 为 2026-12 新发售旗舰，暂无销量/份额数据；中国区首发价与比赛/补贴密度是当前主要冷启动杠杆 | [36] |
| 商店供给结构（第三方目录快照） | avp.directory 七分类去重 **1,470** 张卡片（2026-12-04 抓取复核）：显性价格仅 358；价格带 ≤$1.99 共 134、$2–4.99 共 136、$5–9.99 共 67、$10–29.99 共 15、≥$30 共 6；**247 个付费卡片美区聚合评分计数为 0**（多为原生时钟/计算器/电池/番茄/widget）；名称含 clock/time 类 133 个、spatial/3D/媒体类 201 个、widget 34 个 | PICO Store 中国区工具/影音付费榜正在形成（本仓 `docs/research/claude-sweep/pico-store-clones.md` 记录多款 ¥29.9–69.9 付费临摹/背词/测量应用新上架且零评分）；价格分布尚无同规模目录统计【待验证】 | [5][38] |
| 头部需求证据 | 实用类聚合评分头部多为成熟 iOS 工具的空间化/兼容：Widgetsmith（约 78.4 万评分，全平台聚合）、Tape Measure™（约 9.0 万，描述明示已上 Vision Pro、自称 1,000 万+用户）、CARROT Weather（约 8.8 万）、Duet Display（约 4.9 万）、Polycam（约 4.4 万）；注意评分主要是 iOS 全平台聚合，不等于 AVP 端销量 | 中国区付费榜长期由播放器/影院类居前（本仓 `TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 记录）；B 站 260+ Space Pro 视频显示串流诊断、办公多屏、面捕、手势误触是高频需求；极客湾/影视飓风首发视频覆盖分体双芯、DP 直连、豆包与 Seedance | [1][5] |
| 奖项与荣誉杠杆 | Apple 连续两年把 Vision Pro 年度给「空间原生 + 房间/身体感知 + 文化/自然叙事」小团队：2025 年度 App **Explore POV**（单人 James Hustler，$9.99/月、224 部最高 16K 影片，同一订阅覆盖 PICO/Quest/Galaxy XR）、年度游戏 Porta Nubi；2026 年度 App **Museas**（个人开发者，房间变美术馆，免费+展览内购，需 visionOS 27）、年度游戏 **Cueva de las Manos**（Philipp Stollenmayer，手影与房间互动岩画，仅 $2.99）；Camo Studio 获 2025 年度提名 | PICO Space Program 2026 中国区总奖金池 **¥462,400+** + 6 台 Space Pro，**提交截止 2026-12-19 09:00 UTC+8**，12-26 北京大钟寺线下决赛；评分明确「多窗口是基本要求」、准入含「连续运行 30 分钟无崩溃」、开源/可二次开发加分；全球「Build with AI」赛区（XR Bootcamp 执行）截止 **2027-02-01 12:00 PT**，$50,000 奖池，**无需真机**（官方 Emulator + pico-cli 评审）；另有金陀螺奖等行业奖 | [5][11][33][47][66] |
| 分发杠杆排序 | 官方奖项/编辑精选 > 目录与榜单 > 社区首发（Show HN/Reddit/YouTube）> 商店自然搜索；Spatial Media Toolkit 两次 Show HN 后拿到 Apple「The Best of Spatial Computing」精选；Explore POV 把获奖徽章放在定价页转化 | 对应杠杆：PICO Store 编辑推荐/上新榜、Space Program 与 Vibe Lab、B 站/知乎/V2EX/掘金与 Reddit r/PicoXR、GitHub 开源与本仓 CLI 生态；新设备英文开发者内容接近空白，英文硬核实测有先发窗口 | [5][6][8] |
| 平台风险案例 | 第三方 YouTube 客户端 **Juno**（Apollo 开发者 Christian Selig，本质改 CSS 的 WebView）2024-10-01 被下架：YouTube 投诉修改网站与商标，Apple 执行移除，开发者不申诉；已装用户在网站改版后可能失效 | 本仓合规口径一致：不做 Juno 式未授权套壳大平台，优先自有内容、官方 API、开源协议友好数据；中国区上架需主体资料、隐私政策、（部分品类）版号/软著与内容检测，资质不清就走免费 Demo/Vibe Lab | [5][10][49] |

### 3.2 开发与分发流程对照

| 环节 | Apple visionOS | PICO OS 6 / Space Pro | 来源 |
| :--- | :--- | :--- | :--- |
| 开发者账号 | Apple Developer Program `$99/年`；免费账号可自签但签名有效期与能力受限（通行规则，未在 AVP 专属页重新取证） | PICO 开发者账号**免费**，注册先选区域（中国大陆 vs 其他）；Auth 在 cn/row/us 三区可用，Release/SGS/APS 等业务 CLI 仅 cn/row 可用，换区需重跑 `pico-cli setup` | [6][7] |
| 最低构建要求 | 所有上传 App Store Connect 的 visionOS 包**必须以最低 visionOS 2 SDK 构建**；Xcode 15+；Unity 必须用 Apple Silicon 版编辑器（标题栏无 `<Rosetta>`） | Spatial SDK 6.3.4（2026-12-02 发布）；Android Studio 2025.1.x+（推荐 2026.1.4）+ PICO Spatial Plugin 6.3.0、Android SDK Platform 35、JDK 21；AGP 8.5+/NDK r27+ 以满足 16KB 对齐；Unity `com.bytedance.pico.xr` 6.3.2 + Spatial Adapter 6.3.0 | [3][7][22][53] |
| 打包产物 | Xcode archive → `.ipa` → App Store Connect；WebSpatial 轻应用也要用 `@webspatial/builder` 打进 Xcode 工程编译签名 | 原生：Gradle 出 **arm64-v8a** APK，全部 `.so` 过 **16KB ELF 页对齐（`0x4000`）**，`pico-cli app bundle verify`；WebSpatial：`app.webmanifest`（键名全 snake_case，含 `xr_main_scene`）由内置 Web App Runtime（Chromium M138）**零 APK 直拉**，`pico-cli url launch --manifest-url ...` 1 秒拉起 | [2][7][10] |
| 图标/素材 | 原生 visionOS 图标是背景层 + 一到两层组成的**圆形 3D 对象**，注视可微妙展开；兼容 iPad App 仍是圆角方形；截图/视频必须在设置开启**高质量录制**否则录到 foveated 低清画面；截图须准确描绘 surroundings | `PXRC-Package-R1001`：2–3 层 **1024×1024 Display P3** 分层图标，背景层内切圆内严禁透明/半透明像素（`alpha==255` 纯实底、无手工烘焙阴影高光）；`pico-cli capture screenshot --spatial/record` 与本仓 `tools/spatial-cast` 产高质量合成画面；商店素材需中英双语文案 | [2][3][10] |
| 审核与申报 | App 名/副标题各 ≤30 字符；App 名**不得含「Apple Vision Pro」**；术语固定（`Apple Vision Pro` 三词不换行、不泛称 headset；`visionOS` 小写；称 spatial computing app，不描述为 AR/VR/XR/MR）；强制 **App motion information**（高运动徽章）；隐私标签新增 **Surroundings（环境扫描）** 与 **Body（Hands/Head）** 分组且含第三方 SDK；真实案例：同代码 iOS/macOS 通过而 visionOS 以 Guideline 2.1 模糊拒绝、申诉 42 小时后无解释通过；TestFlight 外部测试因浏览器 OAuth 认证反复被拒 | PXRC **三审**（信息/内容/功能）+ 双区合规；需权限用途说明（眼动/手势/空间数据/相机/麦克风/网络）、运动强度声明（字段待核验）、隐私标签含三方 SDK（如 sherpa-onnx、LiteRT）、年龄分级；付费/版权应用必须启用 **PICO Entitlement Check**；Early Access 支持付费买断/IAP/搜索/上新榜/编辑推荐；Vibe Lab 是免费社区与快速分发层（不是收银台）；建议提审包附 3–5 分钟视频 + 审核账号 + 离线 Demo | [3][10][22][43] |
| 侧载/测试分发 | 正规路径仅 App Store、TestFlight、开发者模式 + Xcode 自签；第三方市场政策未延伸到 visionOS；Signulous 类云签名处灰色地带，证书吊销风险自负；Apple 官方警告未授权修改可致未来更新后设备「permanently inoperable」 | **`adb install -r app-release.apk` 与 `pico-cli app install` 是文档化开发工作流的一等公民**；PICO Developer Center 1.5.1 图形安装；无线桥 `127.0.0.1:15555`；用户侧也可安装任意 APK（企业/自用）；不做绕过签名/盗版分发 | [6][10][28] |
| 模拟器 | visionOS Simulator 用光标模拟眼焦点、点击模拟捏合、Simulated Scenes；官方明确模拟器时序不可用于性能结论；无眼动模拟 XCTest API | **PICO Emulator 6.3.0** 是完整 PICO OS 6 镜像（仅支持 Space Pro/OS 6；macOS 需 M1 Pro 起、不支持 Intel）；`pico-cli emulator input` 可注入控制器与眼手；Plugin/Editor/Emulator 主次版本必须严格对齐 6.3.x；同样只适合逻辑与布局，「感觉」类验收必须真机 | [3][7][52] |
| 商业与变现 | 单功能工具主流成交 `$2.99–6.99` 买断；AI/内容/云 `$4.99–9.99/月`；专业工具到 `$39.99`（IP Scanner Ultra）、`$199.99`（Portal 终身）、`$249.99`（Sky Guide/Screens Orgs 终身）、`$299/年`（Shapr3D）；StopTheMadness Pro Spatial 上线前三周仅售 21 份（开发者自述），作者直言后悔支持 AVP | 中国区偏好买断：建议工具类 **¥18–38**、专业极客工具 **¥68–198**、内容订阅 ¥12–30/月或 ¥68–128 终身；PICO Early Access 已支持 IAP；现实组合 = 比赛奖金 + Vibe Lab 开源影响力 + Early Access 付费/IAP + B2B/定制 + CLI 生态，不押注单一付费 App 自然量 | [3][5][10] |

---

## 4. 开发体验与技术栈对照

### 4.1 技术栈与工具链映射

| 层 | visionOS 路线 | PICO Space Pro 路线 | 迁移关系与要点 | 来源 |
| :--- | :--- | :--- | :--- | :--- |
| 原生 UI | SwiftUI（`WindowGroup`/`TabView`/`.ornament`）+ UIKit 兼容；HIG 组件；visionOS 26 Liquid Glass API | **Spatial Compose 6.3.4**（Kotlin + 声明式）：`spatialui/design` Cloud Crystal 组件库（TitleBar、SideNavigation、TabBar、ExpandableView、Coachmark、ToolTip、DragAndDrop、**AttachmentPanel**、SpatialView/SpatialModelView）；实验 API 必须在 Manifest 加 `pico.spatial.use_experimental_api=1` 否则运行时崩溃 | 声明式 UI 经验直接迁移；组件概念一一对应（见第 6 节）；注意 Spatial Compose 是 Android/Compose 体系，热区/字号用 dp/sp 而非 pt | [2][7] |
| 3D 核心 | RealityKit（Entity/Component/System、ModelEntity、Attachment、AnchorEntity、Physics）+ Reality Composer Pro（USDZ/材质/粒子） | Spatial SDK ECS（`com.pico.spatial.core`：Entity/Component/System、资源、交互、物理、动画、音视频）；PICO Spatial Editor 6.3.8（场景/材质/粒子、AssetBundle 打包 `.usda→assets/*.bundle`，`.bundle/.glb/.ktx/.usdz` noCompress）；支持 glTF/GLB、USD 特性集、FBX、3DGS（官方 `splat`） | ECS 心智模型同构；资产管线从 RCP/USDZ 换到 Spatial Editor/GLB；本仓素材库 Kenney/Quaternius/Poly Haven 等 CC0 glb 可直接用，Blender 5.3 无头导出 glb 可复现 | [7] |
| Unity | Unity + PolySpatial（visionOS）：GameObject 镜像到 RealityKit；Bounded/Unbounded/Volumetric 模式；`PolySpatialObjectUtils.MarkFinal` 释放额外纹理副本；需 Apple Silicon 编辑器 | Unity 6 + **PICO Unity SDK 6.3.2**（XR 包：display/input/platform/enterprise/Sense Pack/SecureMR/Spatial Audio/Camera Pack/Interaction Pack）+ **Spatial Adapter 6.3.0**（`com.bytedance.pico.spatialadapter`：Shared Space 运行时、编辑器配置、导出与本地模拟）；三种模式 PICO XR / Unity OpenXR / PICO Spatial；Unity-MCP-Extensions 0.1.2 | **Unity 项目迁移成本最低**：PolySpatial 的空间 UI/窗口概念与 Spatial Adapter 对应；但 LEGO 案例的镜像开销教训（每砖 ≤2 GameObject、错峰更新、64×64 打包阴影、Shader→MaterialX 需修补）在 Adapter 上要重新验证；官方有 17 个 Spatial Adapter Agent Skill | [3][7][41][53] |
| Web | WebSpatial（`@webspatial/react-sdk`、`@webspatial/builder`，平台包 `platform-visionos`）：HTML/CSS/DOM + Z 轴 CSS + `<Model>`/`<Reality>`；打包进 Xcode 工程上 App Store | 同一 WebSpatial SDK（`@webspatial/react-sdk@2.0.0` / `core-sdk@2.0.0`，MIT）跑在 PICO 内置 Web App Runtime（Chromium **M138**）；`app.webmanifest` + `pico-cli url launch`；桌面 Chrome `chrome://inspect` 热调试；普通 2D 浏览器经 `<SpatialBoot>` 降级 | **Web 资产是跨平台迁移性价比最高的路线**：一套 React/CSS 同时面向 visionOS（Builder 打 ipa）与 PICO（manifest 直拉）；CSS `backdrop-filter` 在 M138 的支持与 SVG 折射需真机实测，`@supports` 门控 + 模糊/实底降级 | [2][4][7][64] |
| 标准开放标准 | visionOS 不直接走 OpenXR（RealityKit 体系）；WebXR 在 Safari | Native **OpenXR 1.1** 合规（2024-11 起）+ 170 个真机扩展（`XR_EXT_spatial_anchor`、`XR_EXT_spatial_mesh_tracking`、`XR_META_environment_depth`、`XR_PICO_secure_mixed_reality`、`XR_PICO_readback_tensor_*`、`XR_PICO_keyboard_passthrough_state` 等）；PICO Browser 支持 WebXR（M138） | 跨厂商引擎/自研渲染走 OpenXR；WebXR 原型可先于原生验证；本仓 `examples/openxr-native` 有探针基线 | [2][7] |
| AI / 端侧推理 | 端侧 ML 走 Core ML / RealityKit 集成；相机与深度数据受企业围墙限制 | **SpatialML**：`com.pico.spatial.ml:securemr`（相机帧与张量不出沙箱）与 `:readback`（`readbackContentSuspend()` 回读结构化张量）；首选 `.tflite`（LiteRT 调度高通 Hexagon NPU/QNN）；`pico-cli spatialml pipeline install/verify` + Pipeline Zoo + `pySpatialML`；Unity `ByteDance.PICO.SecureMR` | AVP 上做不了的相机优先 AI（翻译/OCR/识别）在 PICO 有官方隐私分流；无传感器的 Emulator 上保留 Mock 降级 | [2][7] |
| 性能/调试 | Xcode + RealityKit Trace Instruments（Frame Times、RealityKit Metrics：draw calls/三角/顶点/Entity Commits、Thermal State）；Reality Composer Pro；Xcode Previews | `pico-cli scene-inspector start/hierarchy/events`（检视运行中 Entity/Component、导出 `.usdz` 子树）；`pico-cli perf doctor/live/session/trace`（Perfetto）；Android Studio Profiler；`adb shell dumpsys meminfo`；本仓 `spacepro` 编排（soak-test、capture-shot/video） | 方法论完全可迁移：先孤立测自己 App 再与其他 App 同跑；RC 跑 5 分钟自动化性能 + 30–60 分钟真机热观察；每个 RC 存档视频与 trace | [3][7][52] |
| Agent/AI 工具链 | Xcode 生态 + 第三方；Apple 官方无空间专用 Agent CLI | `@picoxr/pico-cli@1.0.0` 自我定位「AI toolchain and multi-agent orchestration framework」；`pico-cli setup --agent-tool ...` 安装 PICO-Intelligent-Plugins（Apache-2.0）：`pico-general-agentic-tools` 18 Skill + `pico-spatial-agentic-tools` 18 Skill（含 `spatial-quality-review`、`spatial-app-performance-analysis`、`porting-android-app`、`threejs-to-spatial`）+ Unity 17 Skill；`knowledge:server` MCP | 多 Agent 并行开发时直接复用官方评审/性能 Skill，与本仓 `skills/` 和 `spacepro` 门禁互补 | [7][63] |

### 4.2 平台能力开放度对照（迁移时最容易误判的部分）

| 能力 | AVP / visionOS 开放情况 | PICO Space Pro / OS 6 开放情况 | 来源 |
| :--- | :--- | :--- | :--- |
| 视线落点（连续原始 gaze） | 不向 App 提供；只有系统级 hover 与捏合事件 | `EyeTrackingProvider` 开放（权限 + Full Space），可做注视配对/注视交互，但要留漂移/校准丢失容错 | [3][7][26] |
| 手部 26 关节/手势 | ARKit 手部数据需 ImmersiveSpace + 用途声明；PolySpatial Bounded 仅捏合期给位姿 | `HandTrackingProvider` 双手 26 关节 + pinch/aim 连续值（权限 + Full Space） | [3][7] |
| 主相机原始帧 | **enterprise APIs**：entitlement `com.apple.developer.arkit.main-camera-access.allow` + `NSMainCameraUsageDescription` + 有效 license file；普通开发者不可得 | Spatial Compose 无独立 camera 包；官方路径为 Unity/OpenXR `XR_PICO_camera_image`（`PXR_CameraImage`，可枚举 RGB 透视相机、取内外参、Acquire/Release 原始帧，需 `android.permission.CAMERA` + Swan/OS6）与 SpatialML 相机预处理；第三方原始帧权限口径待真机核验 | [7][27] |
| 深度/网格/平面 | 设备有 LiDAR，但消费 App 对原始深度/网格访问受框架与权限约束（本仓母文档记录封锁） | dToF + `MeshTrackingManager`（实时网格、逐顶点 25 类语义、LOD）、`PlaneTrackingManager`；OpenXR `XR_EXT_spatial_mesh/plane_tracking`、`XR_META_environment_depth`；权限 `SPATIAL_DATA` + Full Space | [2][7][13] |
| 空间持久锚点 | ARKit 锚点 / Room 持久化（visionOS 26 房间级窗口持久化成为系统能力） | `WorldTrackingManager` 本地锚点**每应用最多 1024 个**、跨重启持久、只可加载本应用锚点、建议距用户 ≤3m、召回半径 ≤5m；`XR_EXT_spatial_anchor`/`XR_EXT_spatial_persistence` | [2][7] |
| 多窗口/窗口管理 | Window/Volume/Immersive 三分；系统管窗口布局；第三方不能逐 App 捕获 Mac 窗口 | `WindowContainer` Planar/Volumetric + `Stage`；系统 App Functions 含 `com.picoxr.worldspace` 的 `set_window_*` 系列，可做一键工作区预设；`pico-cli interact` 可枚举语义节点 | [2][7] |
| 物理键盘透视 | 蓝牙键盘支持；无系统级键盘透视 API 叙事（MVD 透传键鼠） | `PICOKeyboardTrackingManager`（Sense Pack `sense.keyboard`）+ `XR_PICO_keyboard_passthrough_state` 局部透视；PICO Connect 桌面键鼠 | [2][7] |
| 文件系统/外接存储 | Files 沙箱 + App 容器；外接存储与通用文件访问弱；媒体格式/影院环境第一方掌控 | Android 16 开放文件系统；USB-C 已验证 exFAT NVMe、千兆网卡、UVC；可跑 SMB/NAS 客户端、Termux/proot；Intent/文件分享天然 | [6][12] |
| 自动化/系统动作 | Shortcuts 砍截屏/剪贴板/通话/Open App/声音识别触发器 | 294 App Functions + Intent + ADB + 无障碍 + MCP 工具；可建眼动/语音/佩戴/事件驱动规则引擎 | [1][6][29] |
| 第三方常驻 Widget | visionOS 26 起 WidgetKit 立体 Spatial Widgets（每次佩戴重现、可锚定） | 第三方常驻空间 Widget 的确切 API/跨重启机制**待官方文档与真机核验**；退化方案：WebSpatial 常驻 manifest 窗 + 锚点 | [5][31] |
| 多用户 | 仅本人 + 单个访客账户；visionOS 26 仅单个 guest 保存眼/手数据；交接流程被吐槽复杂 | Android 有多用户/访客体系潜力，PICO OS 6 头显形态是否开放 profile/数据隔离/账号切换**待验证**（可先 `adb shell pm list users` 探测）；应用层可做 Family Handover | [6] |

---

## 5. AVP 开发者痛点与 PICO 的机会

### 5.1 工程与体验痛点 → PICO 解法（12 项母文档坑位的对照版）

| # | AVP 真实痛点（证据） | 平台根因 | PICO Space Pro 工程解法 | 我们的落点 | 来源 |
|---:| :--- | :--- | :--- | :--- | :--- |
| 1 | 前置重压，30–45 分钟疲劳、压痕、颈酸，单次时长被锁死（大量用户反馈） | 计算/电池/重量集中头显前部 | 264g 头显 + 390g 外置主机分体；窗口 1.75m 视距、重心 −5°~−10°、操作在 ±30° 舒适区 | 全部项目布局审查 + 30 分钟 soak | [2] |
| 2 | 固定焦平面 + 高对比纯白引发眼干/VAC；定焦 VST 近距虚焦 | 光学定焦 + 材质对比失控 | ETAF 压电跟焦（~1ms/<40ms）；柔白玻璃替代峰值 `#FFFFFF`；正文 ≥17dp Medium；避免多焦面快切 | WhiteGlass Token + 30 分钟白色 A/B | [2][4] |
| 3 | Midas Touch 误触、眼动漂移、Hover Spam：窄按钮 + 激进 hover 预览导致「看一眼就跳、一捏就歪」 | 眼动精度 + 设计把 hover 当鼠标 | ≥60dp 热区、≥16dp 间距、破坏操作 ≥24dp + 长按环；gaze-enter 零副作用；依赖系统捏合派发 | CE Lint + `ui-audit` + 真机相邻归属矩阵 | [2][3][15] |
| 4 | 空中虚拟键盘折磨；表单 `autoFocus` 炸出半屏键盘 | 无触觉虚拟键盘 + 移植习惯 | 禁 autoFocus；语音 + 快捷芯片 + App Functions 优先；物理键盘透视/PICO Connect 兜底 | OpenLark/Persona/Buffin 输入重构 | [2][3] |
| 5 | 大猩猩手臂：面板过近、长时间空中直触 | 把移动端直触模型搬进远场 | 默认远场眼动 + 垂手捏合；眼手→手柄→键鼠降级；仅 `<0.6m` 桌面道具启用直触且保留远场等效入口 | 所有 3D 交互多模态 | [2] |
| 6 | 多窗雪崩、顶栏臃肿、重启后布局丢失（Spatial Amnesia） | 缺持久工作区机制 + 应用乱弹窗 | 左轨 + 底部胶囊收束；`WorldTrackingManager` 1024 锚点；`set_window_*` 工作区预设 | Space Deck / Space Desk 布局持久化 | [2][7] |
| 7 | 深色不透明「黑砖窗口」撕裂 MR 临场感 | 直接搬深色实心卡片 | 单层 Cloud Crystal 玻璃；`<10ms` VST；`XR_BD_composition_layer_vst_mask`、手臂透视、人体感知 | WhiteGlass 单层承载 + 禁多层背板 | [2][4] |
| 8 | Shared/Full 生硬切换：一个小 3D 预览粗暴独占 Immersive，踢掉文档聊天 | 沉浸模式使用失当 | 默认 Shared + Planar，局部 3D 用 Volumetric；Stage Mixed→Progressive→Full 平滑；永远一键回退（CE-011） | 工具类默认 Planar；游戏舒适套件 | [2][21] |
| 9 | Mac Virtual Display 单屏/单主屏、消费机身无开放数据口、Developer Strap 外设限制 | 第一方封闭外设策略 | PICO Connect 三虚拟屏（三 4K90 实测）+ 全功能 USB-C Host + 扩展坞 DP/HDMI/UVC | Space Desk / `spacepro workspace` | [2][9][30] |
| 10 | 透视相机帧与原始 LiDAR 深度封锁，空间 AI「睁眼瞎」 | 企业围墙 + 隐私分级 | 12 相机 + dToF 真机已验证；`XR_PICO_camera_image`、mesh/plane/depth 扩展、SpatialML SecureMR/Readback | HoloVoice 视觉翻译、NetSight 视觉对位 | [2][7][27] |
| 11 | 轻量工具也要 Xcode 工程 + 签名 + 审核，迭代冗长 | 所有 visionOS 应用走原生壳 | WebSpatial M138 + manifest 零 APK 直拉 + `pico-cli url launch` + chrome inspect | GazeDrop/HoloVoice Web 面试点 | [2][7][64] |
| 12 | 掉帧晕眩、音频劫持、弹窗有开无闭（半透明空框卡死） | 无预算门禁/音频卫生/状态闭环 | 250/500 DC 预算转 `perf-gate`；不劫持 `STREAM_MUSIC`、提示音可静音；面板五态闭环 + `<10s` 离线 Demo | `spacepro perf-gate/qa-matrix` | [2][3][24] |

### 5.2 社区八类开放度缺口 → 产品机会（带社区信号）

| 缺口域 | AVP 社区信号（归档快照） | AVP 边界 | PICO 原生底座 | 机会与产品动作 | 来源 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| A 侧载/分发 | Fortnite 经 Signulous 侧载 + 8BitDo 玩一小时帖（r/VisionPro 94 分/22 评论，2025-09）；Klepton 把 Android `.so` 翻译成 `.dylib` 跑 Beat Saber/BONELAB/RE4 VR 等（GitHub 279★，HN 192 分/63 评论）；Stratechery「missing apps」HN 192 分/458 评论 | 越狱警告可致永久不可用；自签受限；无开放第三方市场；opt-out 缺 App | Android 16 + `adb install` + pico-cli + PDC + Vibe Lab/Store；Android APK 原生运行 | `spacepro sideload` + 公开「Quest/Android VR APK → Space Pro 兼容清单」（只做合法自有/开源 APK 与兼容性数据，不做绕过） | [6][28][44][54][56] |
| B 相机/感知 | Macworld 2023-07 点名首发缺 Maps AR 步行、系统翻译、Visual Lookup；Blackmagic $30K 3D Camera HN 273 分/327 评论 | 主相机 = enterprise entitlement + license | Camera2/CameraX、`XR_PICO_camera_image`、SpatialML、294 App Functions 含相机设置 | Camera-First 工具集：HoloVoice 相机 OCR/翻译贴锚点、设备检修 HUD、物件讲解 | [6][27] |
| C 多 Mac 屏/逐 App 窗 | visionOS 27 MVD 一键 widget 帖 312 分/40 评论（Mac 合盖可连）；choclift 2.2 311 分；Peel 逐 App 窗口原型 66 分；MVD 同 Apple ID HN 42 分/77 评论 | 单 MVD → 超宽 → 一键 widget 以年为单位；无 DP 输入；第三方不能逐窗捕获 | 三 4K90 虚拟屏实测、USB-C 10G、PICO Connect 三屏、扩展坞三路输入 | Peel-XR：Mac/Windows 按窗口捕获、每窗一路编码、Spatial Compose 逐窗承载 + 输入注入 + 布局记忆；Space Desk 多主机同舱 | [6][9][30][46] |
| D 文件/本地媒体 | CineUltra 3D ISO/MV-HEVC/云盘帖 69 分；Comic Vision OPDS 20 分；Suite Browser Netflix 4K 买断待批 127 分；「Open up the theater」67 分 | 沙箱文件、格式与影院环境受控 | 开放文件系统、exFAT NVMe、SMB/NAS、OPDS 可自建、硬解 AV1/HEVC | Space Cinema 全格式媒体中心 + 多音频源 + 任意 App 文件提供器；Space Memory 转换流水线接 GazeDrop 入库 | [5][6] |
| E 自动化 | Apple 官方快捷指令砍动作清单；choclift 把 Shortcuts 当卖点（311 分）；愿望帖要求佩戴自动解锁周边设备 | 截屏/剪贴板/通话/Open App/声音识别自动化不可用 | Intent/ADB/294 App Functions/64 MCP 工具/NetSight 多协议执行器 | SpaceAutomator 规则引擎 + MCP 积木 + 模板市场（会议/游戏/观影/交接模式） | [6][29] |
| F 手柄/HDMI/外设 | 高端游戏指南 152 分/54 评论，最高赞方案 PC+Apollo+Moonlight，评论直喊「We definitely need HDMI input」；PSVR2 支持帖 236 分；Home 键覆盖 76 分 | PSVR2 Sense 26 才支持、Home 键 27 才覆盖；无 HDMI；Developer Strap 设限 | DualSense HID/FF 已验证、MS2130 UVC、USB-MIDI/DAC、原生 6DoF 手柄、DP/HDMI 坞 | `spacepro gaming controller-check/uvc-check` 路由层 + GameCockpit 统一游戏舱 + HDMI/UVC 主机巨幕 | [6][12] |
| G PC/云串流 | Steam Link 官方 beta 229 分（仅 2D）；ALVR 157 分（靠未公开 entitlement 修 AWDL）；Moonlight XrOS 109 分（曲面丢键鼠、HDR 损坏）；KRVR 89 分；Portal/GFN 100 分 | 无原生 VR 游戏库、无 DP、串流受 entitlement/TestFlight/HDR bug 制约 | kit 已内置 Artemis/Moonlight/moonlight-xr/Chiaki/ALVR/WiVRn 安装审计 + DP-PCVR + 端侧 2D→3D 路线 | GameCockpit 状态机 + Neon Coaster 第一方 MR 招牌 + 舒适套件 | [6][12] |
| H 多用户/交接 | visionOS 27 愿望长帖 86 分/47 评论整段论证多用户（$3,500 设备家庭不可能人手一台）；两账户限制 HN；交接流程帖 26 分/38 评论 | 本人 + 单访客；交接繁琐；SharePlay 双人同看仍需打磨 | Android 多用户潜力待验证；应用层会话隔离 + GazeDrop 同意门控 + 布局持久化 | Family Handover 一键访客模式（锁私人会话 → 访客影院/游戏 → 归还恢复） | [6][55] |

### 5.3 商店模式验证过的产品机会（按波次）

AVP 商店统计给出的五条成功模式与五条反模式 [5]，映射到我们的排期（与 `docs/research/claude-sweep/README.md` 的 Top 40 一致 [8]）：

- **第一波（2–6 周，冲 2026-12-19 中国区节点）**：Space Measure 空间测量工具箱（仓库已有 `examples/spatial-measure` 与传感器基线，对标 Tape Measure™ 的订阅品牌路径但做买断 ¥12–30）；SoundScape 中文空间声景（S 级，对标 Endel/Calm 验证的需求与 AVP 原生供给稀薄）；Space Capture Studio 素材工坊（自用流水线 + 开源 CLI）；Space Comfort + Family Handover 快赢套件（色温/多音频/布局/交接，直接对应高赞愿望）。[5][6][11]
- **第二波（1–3 个月）**：Space Memory 空间影像转换与怀旧库（对标 Spatial Media Toolkit 4.7/802 开发者自述评分与 Apple 精选、Spatialify $2.99 中国个人开发者持续更新；用 SM8850P NPU 端上深度 + GazeDrop 投递 + NAS 闭环做超越）；Space Deck 极客状态 Widget 墙（NetSight/GazeDrop/HoloVoice/Agent 状态上墙，AVP 目录无对应物；常驻 API 未明前退化为 WebSpatial 面板）。[5]
- **第三波（季度级壁垒）**：Space Desk / Peel-XR 多屏采集工作台（对标 Immersed $9.99/月最多 5 屏与官方单屏缺口，用硬件直连 + 买断 ¥98–168 差异化）；Space Cinema 全格式媒体中心；华夏沉浸空间文化内容播放器（对标 Explore POV/Museas/Cueva 的获奖画像：空间原生 + 房间感知 + 文化叙事）。[5][6]
- **贯穿始终**：所有产品共享 WhiteGlass 设计系统、`spacepro` 门禁与统一素材/申诉流水线；不做 `$0.99` 零差异时钟矩阵（247 个零评分付费卡片的教训），不做 Juno 式套壳。[4][5][49]

### 5.4 对现有项目的增量启示

- **pico-space-pro-kit CLI**：把 AVP 三年纪律固化为 `perf-gate`（250/500 阈值初版 + soak）、`qa-matrix`（60dp/16dp/字号静态 Lint + 真机矩阵）、`sideload`/`compat`、`automator`、`workspace`、`capture`、`store-scan` 子命令；MCP 写工具沿用 tier 安全分级。[3][6]
- **GazeDrop XR**：「注视锁定 + 捏合确认 + X25519 同意门控」是 AVP 封闭生态给不了的差异化；补齐权限透明说明、眼动丢失降级、五态闭环；成为 Space Memory 的默认 ingress 与 Family Handover 的上下文转移通道；15 秒「注视设备→捏合→落盘」是比赛/社区主素材。[3][6]
- **HoloVoice XR**：字幕严格走内容层高对比深底 + 2D ≥17sp Medium + billboard + 字号设置；管线加热自适应档位与 60 分钟 soak（回归 `sherpa-onnx` 在 SM8850P/Android 16 的 `SIGILL` 已知问题）；战略上扩相机 OCR/视觉翻译，打全球 Build with AI 赛区（2027-02-01 截止、无需真机）。[3][7][11]
- **NetSight MR**：面板从高密度表格改为设备卡片 + 亮度层级；按 ¥68–128 专业买断对标 IP Scanner Ultra（$39.99 仍有评分）；新增自动化事件总线与 Mac 窗口发现，为 Peel-XR 供数据；先过 macOS/Android 本地网络权限墙。[5][6]
- **Neon Coaster XR**：优先舒适套件（瞬移/snap turn/vignette/FOV/静止座舱/一键退出）与 90fps 稳态热 soak；增加 MR 真实房间轨道模式（2026 获奖游戏全部强调房间/身体感知）；接入 GameCockpit 手柄检查与震动映射；录 MR 房间版而非纯 VR 版冲 12-26 北京决赛路演。[3][5][11]
- **OpenLark / Persona / Buffin 客户端**：直接执行 Notion/Linear/Slack/M365 反面清单——折叠窄轨、取消 hover 微手柄、底部单一上下文胶囊、语音 + 芯片替代键盘、密文本 ≥17sp Medium 与大字号减列；OAuth 登录提前准备审核账号与录屏；Persona 做眼动驱动化身与家庭身份切换；Buffin 承接自然语言规则编排。OpenLark 只动本地表现层，不碰账号与数据逻辑。[2][3]

---

## 6. visionOS 经验 → Spatial SDK 迁移速查表

> 用法：迁移一个既有 visionOS/iOS/Web 功能时，先在本表找到对应概念，再按「迁移动作」执行；API 签名以 Spatial SDK 6.3.4 Dokka 与官方样例为准 [7][62]，本表给的是经过本仓调研核对的模块/类名与机制，不替代编译验证。

### 6.1 窗口、空间状态与 UI 组件映射

| visionOS / SwiftUI / HIG 概念 | PICO Spatial SDK（Kotlin / Spatial Compose 6.3.4） | WebSpatial / Unity 对应 | 迁移动作与注意 | 来源 |
| :--- | :--- | :--- | :--- | :--- |
| `@main App` + `WindowGroup`（默认窗 1280×720pt、首开约 2m、表观宽约 3m） | 工程模板 `pico-cli project create --sdk-type spatial --template planar`；`WindowContainer` 的 **Planar**（2D 窗，style=1，Shared Space） | Web：`app.webmanifest` 声明 `xr_main_scene`；Unity：Spatial Camera + SpatialAdapter | 首窗布局按 16:9 画布设计，pt/dp 按 1:1 起步后真机校准；必须设最小/最大尺寸；不要自带标题栏/窗口框（系统提供） | [4][7][14] |
| `WindowStyle` / 普通窗口 vs `glass` 材质（系统不可改）；`plain` 无玻璃 | Cloud Crystal 系统材质；`Modifier.backgroundMaterial(...)`；6.3.4 `AttachmentPanelStyle`（backgroundMaterial/cornerRadius/highlight） | Web：`--xr-background-material: thin \| translucent` + manifest `baseplate_visibility: "hidden"`；Unity：SpatialAdapter 材质/UI | 保留系统玻璃承载，不要自绘不透明窗口底；WhiteGlass 是其上的浅色卡片/rim 主题层，不是替代 Cloud Crystal | [2][4][7][19] |
| `Volume`（ volumetric window，内容可超出平面被裁剪） | `WindowContainer` 的 **Volumetric**（体积盒，style=2）；`SpatialView`/`SpatialModelView` 承载 3D | Web：`<Model enable-xr>`（glb/usdz）、`<Reality>` ECS；Unity：Volume/Spatial 体积 | 3D 主角用 Volumetric，不要把 3D 塞进 Planar 窗口；深内容用 volume | [2][7] |
| `ImmersiveSpace`（`.mixed`/`.progressive`/`.full`，Digital Crown 调沉浸度，约 1.5m 边界淡出） | **`Stage`**：style `1` Mixed / `2` Progressive / `3` Full；`SpatialContainerRecenterManager` 监听 Recenter | WebXR 沉浸式会话；Unity Spatial Stage / OpenXR | 默认 Shared；进入 Full 需 `SPATIAL_DATA`/`HAND_TRACKING`/`EYE_TRACKING` 权限语境；过渡平滑、用户明确触发、永远有一键回退与暂停/保存 | [2][7][21] |
| `TabView` + 侧边 TabBar（Leading 侧边 Ornament，HIG 主导航外置） | Cloud Crystal **`TabBar`/`SideNavigation`**；`TabBarPlacement.Left` + `followViewpoints`；顶层 3–5 项、默认收起图标 | Web：自绘左轨 + CSS；Unity：PICO-UISet / SpatialAdapter UI | 主导航移出窗口内部；禁止双标题栏/常驻多排工具栏（CE-004/CE-012） | [2][7] |
| `.ornament(attachmentAnchor:)`（与窗口平行、Z 轴略前、随窗移动不随内容滚动、宽度 ≤ 窗口、默认玻璃底、按钮无边框） | **`AttachmentPanel`**（跨容器挂载 2D 面板；6.3.4 可配样式）；实践中收敛为**单条底部紧凑胶囊**（3–5 语境动作、高 56–64dp） | Web：`position: fixed` 的 Z 轴胶囊（`--xr-back`）；Unity：Attachment/UI 面板 | Ornament 不是新窗口；辅助内容开相邻窗口而非塞进 ornament；多个 ornament 控制总数 | [2][4][20] |
| HIG 控件：Button（60×60pt、press state、每视图 1–2 prominent）、Tooltip、Menu、Sheet | Cloud Crystal Button/ExpandableView/ToolTip/Coachmark；`AccessibilityComponent` 给 3D 实体加 Android 无障碍语义；`pico-cli accessibility contract/inventory/project-audit/runtime-audit` | Web：`<button>` + 扩展热区；Unity：XRI/Interaction Pack | 视觉尺寸可不放大，热区外扩到 60dp；主操作用高对比实色填充；弹窗必须五态闭环 | [3][7][18] |
| Liquid Glass（WWDC25：Lensing 折射、specular 高光、Regular/Clear、只用于功能层、禁 glass-on-glass、Clear 需 35% 暗化层 + 亮粗内容） | Cloud Crystal 原生玻璃优先；自建 WhiteGlass Token（柔白 72–92%、1px 渐变反光边、四层 inset 高光、同心圆角）；可选评估 `io.github.kyant0:backdrop`（Apache-2.0，`rememberLayerBackdrop`/`drawBackdrop { lens(...) }`）或 `skydoves/Cloudy`（Apache-2.0 `liquidGlass`），第三方 shader 在空间合成路径兼容性待真机验证 | Web：纯 CSS `backdrop-filter: blur(12–16px) saturate(140–180%)` + 渐变 rim 复刻约 80%；强折射用 SVG `feDisplacementMap` 但仅 Chromium 可靠，`@supports` 门控；可选 vendoring `glisse`/`liquid-glass-react`（MIT，保留 NOTICE） | 玻璃只做功能层、同一视图 ≤1 层承载；折射强度取低值；`prefers-reduced-transparency`/`prefers-reduced-motion`/`prefers-contrast` 三降级必备；Liquid Glass 在 iOS 26 正式版有可读性/卡顿反弹，效果必须有对比度兜底 | [4][50][51][34][35] |
| Dynamic Type / SF Symbols 随字号缩放；Voice Control 要求标签唯一 | Compose 字号用 `sp` 并验证字体缩放全档；`pico-cli accessibility` 审计；按钮标签唯一 | Web：`rem`/`clamp` + 媒体查询；Unity：TMP/UI 缩放 | 大字号下减少多列、横向内联改堆叠；可写 `Set(labels).count == labels.count` 式断言 | [3][16][52] |

### 6.2 输入与感知映射

| visionOS 概念 | PICO Spatial SDK 对应 | 迁移要点 | 来源 |
| :--- | :--- | :--- | :--- |
| 系统 gaze hover + `SpatialTapGesture`/`onTapGesture`（标准事件自动获得眼手） | Shared Space 系统 gaze-pinch 事件；Spatial UI 的 `spatial-floating/hover/rotation/scaling` 交互；Compose 点击 + 扩展热区 | 业务代码只写「选中/提交」语义，不依赖 hover 显隐必需操作；反馈用系统级轻量亮度微抬 | [2][7][15] |
| 自定义 hover 效果（进程外、不可跑代码） | WebSpatial 捏合派发模型（捏合前无 hover 事件）；原生 gaze 数据虽开放但只用于增强 | 把 Apple 的隐私纪律当跨平台纪律：gaze-enter 不触发副作用；PICO 上若用 `EyeTrackingProvider` 做 gaze 交互，必须 pinch/语音/物理键确认 | [3][7][26] |
| ARKit 手部/手势（需 ImmersiveSpace + usage description） | `HandTrackingProvider`（26 关节、`pinchValue`/`pinchPose`/`isReady`、`leftAim/rightAim`）+ 运行时权限 + Full Space | 首次请求给清晰用途说明；拒绝后降级手柄/键鼠/触摸；手出视场、双手互遮列为真机必测 | [3][7] |
| 手柄（GCController；PSVR2 Sense visionOS 26+；`GCRequiresControllerUserInteraction` 徽章） | `ControllerTrackingProvider`（6DoF 位姿）+ 控制器触觉 API；`XR_BD_controller_interaction`；Unity XRI/Interaction Pack；`pico-cli emulator input` 注入 | 统一键位/震动映射；Android 无 Home 劫持；眼手不可用时手柄是一等降级路径 | [6][7][22] |
| 物理键盘/蓝牙键鼠 | `PICOKeyboardTrackingManager`、`XR_PICO_keyboard_passthrough_state`；`XR_ANDROID_mouse_interaction`；PICO Connect | 保留桌面快捷键并提供语音/芯片替代；重输入场景引导物理键盘 | [2][7] |
| RealityKit `CollisionComponent`/`InputTargetComponent`；复杂网格碰撞体被**静默忽略**（有开发者调试 3 天） | Spatial Pack 物理/碰撞；Unity PhysX；OpenXR 交互 | 只用盒/球/胶囊简单碰撞；避免 `generateCollisionShapes` 递归；200 刚体分散到独立容器；跨引擎坐标转换写单测 | [3][40] |
| 坐标系：RealityKit 右手系、Y 朝上、Z 朝向观察者；Unity 常用左手系（导入模型「地板变墙」） | Spatial ECS/OpenXR 右手系；glTF 本身右手 Y-up | 导入资产后做坐标/朝向验收；Blender 导出注意轴向；滚动容器避免与头部视口跟随抢手势 | [3] |
| 滚动与头部视口冲突（头动移动视口内容，滚动手势又移动同一内容） | Compose 滚动容器与空间视口跟随解耦；长列表用分页/锚点 | 真机含头部微动走查；列表尾按钮、相邻工具栏、多窗重叠 gaze 归属必测 | [3][40][52] |

### 6.3 3D、空间感知、音频与资产映射

| visionOS / RealityKit / ARKit 概念 | PICO Spatial SDK 对应 | 迁移要点 | 来源 |
| :--- | :--- | :--- | :--- |
| `Entity`/`ModelEntity`/`Component`/`System` | Spatial ECS `Entity`/`Component`/`System`（`com.pico.spatial.core`）；`Entity.selfEnabled/enabledInHierarchy`（6.3.4 只读状态） | 每帧创建/销毁 Entity（尤其 Attachment）改为预创建 + 显隐切换；不每帧生成材质，复用材质动画参数 | [3][7][24] |
| `ModelEntity` + `ModelComponent`（USDZ）；Reality Composer Pro 编译资产、自动纹理压缩、预编译 shader | `SpatialView`/`SpatialModelView`；glTF/GLB 优先、USD 特性页、FBX、3DGS（`splat`）；Spatial Editor + AssetBundle；KTX 纹理 | 大纹理设尺寸上限（禁 16K 天空盒）；shader 预编译/异步加载；共享资源只加载一次 | [3][7] |
| `Attachment`（RealityKit AttachmentComponent，贴体标注） | `AttachmentPanel` + `SpatialView`；3D 标签 billboard | 标注贴合零件而非堆在 2D 框；标签文字 ≥17sp 且面向佩戴者 | [2][4][7] |
| `AnchorEntity` / ARKit `ARAnchor`（世界锚点） | `WorldTrackingManager.createAnchor(pose,name?)`（suspend）、`loadAnchor(uuids)`、`removeAnchor`、`subscribeAnchorUpdate`；本地持久、≤1024/应用 | 工作区布局/测量结果锚定；锚点距用户 ≤3m；只加载本应用锚点 | [7] |
| Scene Reconstruction / `MeshAnchor` / `PlaneAnchor`（LiDAR；消费访问受限） | `MeshTrackingManager`+`MeshAnchor`（逐顶点语义 25 类：FLOOR/CEILING/WALL/TABLE/SOFA/CHAIR/HUMAN/...）、`PlaneTrackingManager`；dToF 深度 `XR_META_environment_depth` | MR 遮挡/碰撞/家具贴合用官方 mesh；语义枚举以 6.3.4 Dokka `SemanticLabelType` 为准 | [7] |
| 主相机/深度帧（企业围墙） | `XR_PICO_camera_image`（Unity Camera Pack）+ `android.permission.CAMERA`；SpatialML SecureMR/Readback；`XR_PICO_secure_mixed_reality` | 相机优先功能走端侧模型 + 隐私分流；权限弹窗与审核用途说明前置；Emulator Mock | [2][7][27] |
| `AudioPlaybackController` / RealityKit 空间音频；WWDC 空间音频 | `SpatialAudio`：`ObjectAudioComponent`、`SpatialAudioTrackExtension`、Audio Group/MixGroups、交互/环境音频组件；官方 SpatialAudio 样例 | 会议/媒体按窗口方位发声；绝不劫持 `STREAM_MUSIC`；调试 scrcpy 加 `--no-audio`；提示音一键静音；多音频源混音是 AVP 用户高频愿望，PICO 可做 | [2][6][7] |
| `AVPlayer` + `VideoPlayerComponent`（空间视频、Immersive Video） | `VideoComponent`/`VideoPlayerComponent`/`VideoMaterial`（单视/SBS/多视图、MV-HEVC）；开源 `Pico-Developer/SpatialMP4`；SpatialVideo 样例 | 空间视频播放与沉浸切换直接用官方组件；格式兼容（SBS/MV-HEVC 等价容器）需真机实测 | [5][7] |
| RealityKit Physics（碰撞、力、刚体） | Spatial Pack 物理世界（碰撞检测、外力、domino 样例）；Unity PhysX | 移除不必要 collider/动态刚体；简单形状；批量刚体分组 | [3][7] |
| 性能预算与 Metrics（draw calls/顶点/三角、GPU Work Stall） | `scene-inspector` JSON 层级/节点；`perf trace` Perfetto；`perf doctor/live/session`；ETFR | 初版阈值照抄 Apple：Shared 250/25 万、Full 500/50 万；合并同材质网格、优化 overdraw（透明/粒子）、阴影只给关键物；用 PICO 基准项目标定自有阈值 | [3][7][24] |
| Thermal State 仪器 / `thermalStateDidChange`（WWDC26 转述，待核） | Android `PowerManager`/`ThermalManager` 回调 + OpenXR 性能级别；外置主机散热 | 预置 LOD/后处理/阴影/模型档位降级链；30–60 分钟 soak 看帧率不随温度衰减 | [3][25] |
| 内存事故模式：重型 USDZ 反复进出 ImmersiveSpace，30MB→5GB，`VM: IOSurface` 残留；`UnlitMaterial` 强引用 `TextureResource`（FB21327973）；PolySpatial 额外纹理副本需 `MarkFinal` | Android LMK/Phantom Process Killer（Android 16）；`dumpsys meminfo`；Unity Adapter 资源镜像 | 退出 Full Stage 执行「根容器移除 + 材质/纹理/模型引用清空 + 集合清空」；反复进出 10 次采内存曲线；长驻守护测 Phantom Killer 存活 | [3] |

### 6.4 工具链、调试与分发命令对照

| 环节 | visionOS 工具/命令 | PICO Space Pro 工具/命令 | 来源 |
| :--- | :--- | :--- | :--- |
| 建工程 | Xcode 新建 visionOS App；Unity Apple Silicon 编辑器 + PolySpatial | `npm i -g @picoxr/pico-cli` → `pico-cli setup` → `pico-cli project create --sdk-type spatial --template planar\|volumetric\|stage`；Unity 用 `--template picoxr\|openxr\|picospatial` | [7][63] |
| 设备连接 | Xcode Devices；Play to Device 需同 LAN + 本地网络权限 | `pico-cli device list/connect/props`；`~/Library/Android/sdk/platform-tools/adb devices`（USB PB3110… / 无线 `127.0.0.1:15555`）；PDC 1.5.1 | [1][7] |
| 安装/启动 | Xcode Run / TestFlight | `pico-cli app install/launch/watch-crash`；`adb install -r app-release.apk`；Web：`pico-cli url launch --manifest-url <url>` | [2][7][10] |
| 日志/崩溃 | Console.app / Xcode Organizer | `pico-cli log`、`pico-cli app watch-crash`、`adb logcat` | [7] |
| 性能 | RealityKit Trace（Instruments）、Thermal State | `pico-cli perf trace record --package <pkg> --duration 30 --output ./trace.perfetto-trace`；`pico-cli perf doctor/live/session`；`pico-cli scene-inspector start --format json` | [3][7] |
| 截图/录屏 | Digital Crown + 顶部按钮（仅 2D）；控制中心录屏（2D）；ReplayKit 只录本 App；高质量录制需设置开关 | `pico-cli capture screenshot --spatial` / `capture record`；本仓 `spacepro xr capture-shot/capture-video/soak-test`；`tools/spatial-cast/spatial_cast.swift`；scrcpy 加 `--no-audio` | [2][3][7] |
| 语义自动化/QA | XCTest（无 gaze 模拟 API，走 accessibility）；XCTest 断言热区/Dynamic Type | `pico-cli interact query/act/batch/route`；`pico-cli accessibility contract init/inventory/project-audit/runtime-audit`；`pico-cli emulator input` 注入眼手/控制器 | [3][7][52] |
| 模拟器 | visionOS Simulator（光标=眼、点击=捏合；时序不可信） | PICO Emulator 6.3.0（完整 OS6 镜像；M1 Pro+；版本与 Plugin 严格对齐） | [3][7] |
| 资产编辑 | Reality Composer Pro | PICO Spatial Editor 6.3.8（`pico-cli editor install/start/stop/pack`）；Android Studio PICO Spatial Tools；Blender 5.3 无头导 glb | [7] |
| Web 调试 | Safari Web Inspector / WebSpatial Builder | 桌面 Chrome `chrome://inspect` 连 Web App Runtime；`WebSpatialRuntime.supports(name)` 查能力 | [2][7][64] |
| 打包校验 | Archive → App Store Connect；visionOS 2 SDK 最低 | `pico-cli app bundle verify`；arm64-v8a + 16KB 对齐（`0x4000`）；R1001 分层图标；`scripts/zero-leak-audit.sh` | [2][10] |
| 上架 | App Store Connect（隐私标签、motion 申报、截图、审核） | PICO Developer Console → PXRC 三审；Vibe Lab 提交；Early Access 付费/IAP + Entitlement Check；比赛入口 `spaceprogram-cn.picoxr.com` / Devpost | [10][11][22][66] |

### 6.5 数值速查卡（pt/dp 换算与门禁阈值）

| 项目 | visionOS 口径 | PICO 口径 | 迁移处理 | 来源 |
| :--- | :--- | :--- | :--- | :--- |
| 热区 | 60×60pt | ≥60×60dp（主胶囊 56–64dp 高） | 数值 1:1 搬，真机按 PPD/色散复核误触率 | [2][18] |
| 间距 | 16pt 边距 / 60pt 中心距 | ≥16dp；破坏隔离 ≥24dp | 直接映射 | [2][15] |
| 正文 | 17pt 默认 / 12pt 最小 | 17–19sp Medium；12–14sp 仅装饰 | 不要用 12sp 做可读正文 | [3][16] |
| 行宽/行高 | 编辑式宽布局（Extra Large Title） | 单行 45–65 字符、行高 1.35–1.4×、留白 ≥30% | 密文本重排 | [2] |
| 首窗尺寸/距离 | 1280×720pt @ ~2m，表观宽 ~3m | Planar 默认 1.75m；重心 −5°~−10° | 布局画布按 16:9，距离按 PICO 规范 | [2][4][14] |
| 阅读距离 | ≥1m；避免多深度快切 | 同方向要求；ETAF 辅助近看 | 面板/字幕位置固定 | [2][15] |
| 沉浸边界 | ~1.5m 系统淡出 | Stage 边界机制（数值待核） | 可能移动 >1.5m 的体验退回 Mixed | [21] |
| 帧率 | 90fps 目标（约 11.1ms/帧） | 72–90Hz 稳态 + ETFR | 按项目定档，CI 门禁 | [3][23] |
| Draw calls | Shared <250 / Full <500 | 初版借用同阈值，PICO 标定后替换 | `scene-inspector` 阈值脚本 | [3][24] |
| 顶点/三角 | Shared <25 万 / Full <50 万 | 同上 | 合并网格 + LOD | [3][24] |
| 同时触摸 | 最多 2 个 | 眼手/手势/手柄/键鼠多模态 | 不依赖多点触摸假设 | [22] |
| 锚点 | ARKit 世界锚点 | 每应用 ≤1024 本地锚点、召回 5m | 工作区锚点预算管理 | [7] |
| VST 延迟 | 未在来源中给出对标数值 | <10ms 光子到光子；ETAF <40ms 链路 | MR 交互可更激进利用透视 | [1] |

### 6.6 三条迁移路线的选择判据

1. **兼容/移植路线（最快，但不产生空间红利）**：AVP 上是「App Store Connect 一键让未修改 iOS App 运行」，无空间翻译层——不会把 UITableView 变成 gaze 友好 UI、不推断深度、不加遮挡 [40]。PICO 上没有 iOS 兼容层，但 Android APK 本就是原生；把手机/平板 Android 应用直接装到 Space Pro 属于「能跑」，必须过本文的热区/字号/输入改造才算空间应用。Web 应用走 WebSpatial/PWA 是这条路线的空间化升级版。
2. **原生空间路线（价值依赖 3D/房间/尺度时必选）**：判据沿用 Drobinin——「去掉空间性后产品是否仍是人们想要的同一个产品」；若价值依赖 3D 摆放、房间尺度、走动与锚定，必须从第一行代码按 Spatial Compose ECS / Unity Spatial Adapter 架构，不要先做扁平版再补空间 [40]。信息/协作/工具类（OpenLark、GazeDrop 面板、NetSight、HoloVoice 面板、Persona/Buffin）用 Spatial Compose Planar + WebSpatial；3D 主角/游戏用 Unity Adapter 或 ECS Volumetric。
3. **跨平台 Web 路线（迭代最快、分发最轻）**：WebSpatial 同一 SDK 已支持 visionOS（Builder 打 ipa）与 PICO（manifest 直拉），适合原型验证、轻工具、内容展示与海外全球赛（Devpost 接受 Emulator + CLI 评审）；需要相机原始帧、NPU、mesh/anchor 深度能力时再补原生模块。[7][64][66]

**迁移时明确不要搬的七样东西**：

- 桌面 Ribbon/密排工具栏、Notion/Linear 式 `:hover` 显隐微手柄（~20px 拖拽柄）、`Cmd+K` 类快捷键依赖 [2]；
- 多层深色不透明侧边栏与「黑砖」实心背板、`#000`/深灰实描边 [2][4]；
- 启动 `autoFocus` 虚拟键盘 [2]；
- 「gaze = 鼠标光标」的连续 hover 副作用设计 [3][15]；
- 把 Apple 的 250/500 预算与 90fps 当成 PICO 已验证阈值（需本机标定）[3]；
- 把 AVP 的封闭假设（单屏、无 HDMI、相机封锁、不能侧载）带进 PICO 产品设计——PICO 的开放度是卖点 [6]；
- `$0.99` 无差异小工具矩阵与未授权套壳大平台 [5][49]。

### 6.7 开工前 22 项门禁（精简版，完整证据表见 `avp-dev-pitfalls.md`）

新项目或大改前逐条过；「工具」列对应本仓已有或规划中的脚本。

| # | 领域 | 门禁动作 | 工具/证据 |
|---:| :--- | :--- | :--- |
| 1 | 帧率 | 定稳态 72/90Hz 目标与双眼预算 | `pico-cli perf trace`；[3][23] |
| 2 | 几何预算 | Shared 250 DC/25 万、Full 500/50 万初版阈值 | scene-inspector JSON；[24] |
| 3 | Overdraw | 限透明层数、阴影只给关键物、开 ETFR | Perfetto；[24] |
| 4 | 热 | 监听 ThermalManager/OpenXR 热级，预置降级链 | 30–60min soak；[3][25] |
| 5 | 内存 | 场景退出清根实体/材质/纹理/集合；纹理上限 | `dumpsys meminfo` 10 次进出曲线；[42] |
| 6 | 后台存活 | 长驻服务用正确前台服务类型，验 Phantom Killer | 本仓 phantom 核查；[3] |
| 7 | 眼动隐私 | gaze 只瞄准、提交靠捏合/语音；权限说明 + 拒绝降级 | 权限评审 + 真机矩阵；[26] |
| 8 | 热区间距 | ≥60dp、≥16dp、破坏 ≥24dp + 长按 | CE Lint；[18] |
| 9 | Hover 噪音 | gaze-enter 无音效/Toast/弹窗/网络 | 代码审查；[15] |
| 10 | 文本 | 17–19sp Medium 正文；12–14sp 仅装饰；billboard | 字号矩阵截图；[16] |
| 11 | 阅读距离 | Planar 1.75m、重心 −5~−10° | 真机佩戴验收；[2] |
| 12 | 键盘 | 禁 autoFocus；语音/芯片优先；键盘透视兜底 | 启动录屏走查；[2] |
| 13 | 舒适晕动 | 瞬移/snap/vignette/强度调节 + 一键回透视；坐站双姿态 | Neon Coaster 套件；[21] |
| 14 | 多模态输入 | 眼手→手势→手柄→键鼠降级；简单碰撞；坐标测试 | 真机输入矩阵；[3] |
| 15 | 滚动冲突 | 滚动与视口跟随解耦；长列表分页/锚点 | 真机滚动走查；[40] |
| 16 | 模拟器边界 | 模拟器跑逻辑/CI，每个 RC 真机 targeted pass | `spacepro qa unit/device`；[52] |
| 17 | 工具链版本 | 固定 JDK21/AGP/NDK/Unity/Plugin 版本矩阵；预授权 macOS 本地网络 | TOOLCHAIN 文档；[53] |
| 18 | 16KB 对齐 | 所有 arm64 `.so` 过 `0x4000` | `Validate-VibeLabApk.py`；[10] |
| 19 | 审核材料 | 高质量真机录制；中英双语文案；运动/隐私申报 | 素材工厂；[22] |
| 20 | 登录认证 | OAuth 用安全流；备审核账号 + 录屏 + 离线模式 | 提审清单；[43] |
| 21 | 拒绝应对 | 多产物分别提审；拒绝后附日志/视频/复现 SOP | 工单模板；[43] |
| 22 | 长稳 | 30 分钟零闪退 + 反复进出 + 内存曲线 | `spacepro xr soak-test`；[11] |

---

## 7. 证据边界与待验证清单

以下事项在源报告中已明确标注未闭环，本文不把它们写成确定结论：

1. **PICO 侧 API 细节需真机/官方文档复核**：眼动/手势/空间数据在 Spatial Compose/Unity/WebSpatial 三栈的确切 Manifest 权限键与审核用途模板；第三方常驻 Widget/跨重启锚定 API；第三方获取原始 VST 相机帧（而非系统合成）的 SDK 与审核口径；Android ThermalManager 回调在 PICO OS 6 的暴露程度；PICO Store 是否有显式运动舒适度申报字段；`pico-cli` scene-inspector JSON 在 1.0.0 的完整 schema。[3][5][6][7]
2. **性能阈值是 Apple 数字**：250/500 draw calls 与 25 万/50 万三角面来自 Apple RealityKit 文档 [24]，迁移到 SM8850P + PICO 渲染栈后应先用本仓基准项目（Neon Coaster、SpatialMesh 样例等）标定 PICO 自己的保守阈值；本仓各项目真机帧率/内存/热曲线本轮未系统采集。[3]
3. **社区数据为归档快照**：Reddit 帖文分数/评论通过 PullPush 归档与 HN API 取证（2026-12-04），Reddit 主站在调研环境 403；Fortnite/Signulous 侧载为单一用户自述 + 同帖佐证；Klepton 能力清单为项目 README 自述，未独立复测，本文只把它作为需求信号，不建议引用其代码。[6]
4. **市场数据口径**：约 3,000 款原生 App 与 30 亿美元销售额为媒体转 Appleinsider 统计；Counterpoint 份额为研究机构估算；avp.directory/iTunes 评分主要是 iOS 全平台聚合，不是 AVP 端销量；Spatial Media Toolkit「Vision Pro 端 4.7/802」为开发者自述。PICO Space Pro 销量/预售与独立基准（Geekbench/3DMark/热成像/光学仪表）尚无公开数据。[5][36][37]
5. **版本时效**：visionOS 26/27 的 `thermalStateDidChange`、`LevelOfDetailComponent` 等新 API 细节来自 WWDC26 转述，需在 Xcode 26/27 SDK 核对；2026 App Store Awards 与比赛规则以官方页面最新版本为准（中国区 2026-12-19 截止临近，提交前复核 Official Rules 与素材规格）。[3][11][33]
6. **硬件外设承诺**：扩展坞与 DP 直连 PCVR 的正式固件节奏、带宽/刷新率/兼容性、三屏逐屏呈现帧率与 1–2 秒停顿定位仍待实测；PICO OS 6 多用户/profile 未取得官方文档证据。[1][9][6]
7. **本文未做新增外部检索**：所有外部事实转引自仓库四份 AVP 报告与 `pico-official-dev.md` 已完成并复核的来源表（2026-12-04 全部 URL 可达性与关键数值核对记录见各报告末尾）；如需对外发布，建议按来源清单再次打开 URL 确认内容未变更。

---

## 8. 来源清单

### 8.1 本仓库文档（公开仓库内，相对路径）

| 编号 | 路径 | 本文使用内容 |
| --- | --- | --- |
| [1] | `docs/ECOSYSTEM_AND_REVIEWS.md` | PICO Space Pro/OS 6 规格官方口径与真机探针、媒体覆盖、官方入口、价格与赛程 |
| [2] | `docs/VISIONOS_MIGRATION_AND_PITFALLS.md` | visionOS 演进、12 款 App 拆解、Cloud Crystal 量化法则、12 项踩坑、Pre-Ship 检查表 |
| [3] | `docs/research/claude-sweep/avp-dev-pitfalls.md` | 22 条工程规避清单、性能预算、内存事故、眼动隐私、调试测试、审核案例与来源表 |
| [4] | `docs/research/claude-sweep/avp-design-porting.md` | HIG 数值逐条核对、Liquid Glass 机制与反馈、开源玻璃组件地图、WhiteGlass Token 与六步迁移 |
| [5] | `docs/research/claude-sweep/avp-store-patterns.md` | avp.directory 统计、七品类标的、定价谱系、2025/2026 奖项、成功/反模式与产品点子 |
| [6] | `docs/research/claude-sweep/avp-wishlist.md` | 八类开放度缺口、社区热度榜、Klepton/Signulous/多屏/自动化/外设证据与映射 |
| [7] | `docs/research/claude-sweep/pico-official-dev.md` | Spatial SDK 6.3.4 模块与 API 矩阵、权限、OpenXR 扩展、pico-cli、模拟器/编辑器、样例仓库 |
| [8] | `docs/research/claude-sweep/README.md` | 28 份报告索引、主编结论与 Top 40 点子 |
| [9] | `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` | Mac 三块 4K90 `PICO Streaming Display` 真机现场（2026-12-04） |
| [10] | `docs/DISTRIBUTION_AND_STORE.md` | 侧载、PXRC 三审、16KB 对齐、R1001 图标、Early Access 与 Entitlement |
| [11] | `docs/CONTESTS_AND_AWARDS.md` | PICO Space Program 双赛区规则、奖金、截止与评分门槛 |
| [12] | `docs/PLAYSTATION_AND_BEYOND_VISION.md` | DualSense/UVC/USB-MIDI/DP-PCVR 内核验证与串流生态实测 |

### 8.2 Apple 官方来源

| 编号 | 来源 | URL |
| --- | --- | --- |
| [13] | Apple Vision Pro 技术规格（M5+R1、16GB、Micro-OLED 刷新率、13 相机 + LiDAR） | https://www.apple.com/apple-vision-pro/specs/ |
| [14] | HIG — Windows（1280×720pt、约 2m、glass 不可改、plain 样式） | https://developer.apple.com/design/human-interface-guidelines/windows |
| [15] | HIG — Eyes（捏合前无 gaze、16pt/60pt、阅读 ≥1m、进程外 hover） | https://developer.apple.com/design/human-interface-guidelines/eyes |
| [16] | HIG — Typography（visionOS 17pt 默认/12pt 最小、粗字重、2D 文本、billboard） | https://developer.apple.com/design/human-interface-guidelines/typography |
| [17] | HIG — Layout（中心距 ≥60pt、一行 ≤3 图标/≤2 文字按钮） | https://developer.apple.com/design/human-interface-guidelines/layout |
| [18] | HIG — Buttons（visionOS 60×60pt 目标、press state） | https://developer.apple.com/design/human-interface-guidelines/buttons |
| [19] | HIG — Materials（Liquid Glass 功能层、Regular/Clear、visionOS glass 无独立 Dark Mode） | https://developer.apple.com/design/human-interface-guidelines/materials |
| [20] | HIG — Ornaments（贴窗浮层几何、宽度 ≤ 窗口、无边框按钮） | https://developer.apple.com/design/human-interface-guidelines/ornaments |
| [21] | HIG — Immersive experiences（Shared/mixed/progressive/full、1.5m 边界淡出） | https://developer.apple.com/design/human-interface-guidelines/immersive-experiences |
| [22] | Submit apps to the App Store for Apple Vision Pro（visionOS 2 SDK、30 字符、术语、motion 申报、隐私分组、最多 2 触摸） | https://developer.apple.com/visionos/submit/ |
| [23] | Analyzing the performance of your visionOS app（90FPS、RealityKit Trace、Thermal State、真机 profiling） | https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app |
| [24] | Reducing the rendering cost of RealityKit content（Shared <250/<25 万、Full <500/<50 万） | https://developer.apple.com/documentation/visionos/reducing-the-rendering-cost-of-realitykit-content-on-visionos |
| [25] | Creating a performance plan for your visionOS app（热节流与迷失感、量化目标） | https://developer.apple.com/documentation/visionos/creating-a-performance-plan-for-visionos-app |
| [26] | Adopting best practices for privacy and user preferences（眼/手数据不直接传 App、ARKit 手数据条件） | https://developer.apple.com/documentation/visionos/adopting-best-practices-for-privacy |
| [27] | Accessing the main camera（enterprise entitlement 与 license file） | https://developer.apple.com/documentation/visionos/accessing-the-main-camera |
| [28] | Apple 支持 — Unauthorized modification of visionOS（未授权修改风险与永久不可用警告） | https://support.apple.com/guide/apple-vision-pro/dev58c4a41bf/visionos |
| [29] | Apple 支持 — 在 Apple Vision Pro 上使用「快捷指令」（不可用动作清单） | https://support.apple.com/guide/apple-vision-pro/tan86d877255/visionos |
| [30] | Apple 支持 — 将 Mac 与 Apple Vision Pro 搭配使用（Mac Virtual Display 单屏与分辨率档） | https://support.apple.com/zh-cn/118521 |
| [31] | Apple Newsroom 中国 — visionOS 26 全新空间体验（Spatial Widgets、Spatial Scenes、PSVR2 Sense 等） | https://www.apple.com.cn/newsroom/2025/06/visionos-26-introduces-powerful-new-spatial-experiences-for-apple-vision-pro/ |
| [32] | Apple Newsroom — 600+ new apps built for Apple Vision Pro（2024-02-01，原生/兼容名单） | https://www.apple.com/newsroom/2024/02/apple-announces-more-than-600-new-apps-built-for-apple-vision-pro/ |
| [33] | Apple Newsroom — 2026 App Store Awards winners（Museas、Cueva de las Manos） | https://www.apple.com/au/newsroom/2026/12/apple-reveals-the-winners-of-the-2026-app-store-awards/ |
| [34] | WWDC25 Session 219 — Meet Liquid Glass（Lensing、规则、无障碍修饰字幕） | https://developer.apple.com/videos/play/wwdc2025/219 |
| [35] | Apple Newsroom — Apple introduces a delightful and elegant new software design（Liquid Glass 发布，2025-06-09） | https://www.apple.com/newsroom/2025/06/apple-introduces-a-delightful-and-elegant-new-software-design/ |

### 8.3 社区、媒体与数据来源

| 编号 | 来源 | URL |
| --- | --- | --- |
| [36] | Counterpoint Research — Global XR (VR & AR) Headset Market Share Quarterly（2026-09-09 更新） | https://counterpointresearch.com/ko/insights/global-xr-ar-vr-headsets-market-share-quarterly |
| [37] | 新浪科技转 IT之家/Appleinsider — 苹果 Vision Pro 发售两周年现状（约 3,000 款、30 亿美元） | https://finance.sina.com.cn/tech/digi/2026-02-03/doc-inhknttq7500860.shtml |
| [38] | avp.directory — 应用分类目录（1,470 卡片统计，2026-12-04 抓取） | https://www.avp.directory/categories/utilities |
| [39] | SpatialAppHub — Getting Started as a Vision Pro Developer（项目延期、无 gaze、碰撞体、审核经验） | https://spatialapphub.com/guides/vision-pro-developer-getting-started/ |
| [40] | Vadim Drobinin — Why does my iPad app feel broken when I run it on Vision Pro?（2026-06-16） | https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/ |
| [41] | Unity × Light Brick Studio — 六人百天移植 LEGO Builder's Journey 到 Vision Pro 案例 | https://unity.com/resources/light-brick-studio-visionos |
| [42] | Apple Developer Forums Thread 798742 — ImmersiveSpace 退出后内存不释放（30MB→5GB、FB21327973） | https://developer.apple.com/forums/thread/798742 |
| [43] | Jeff Johnson / Lapcat Software — Apple rejected my Vision Pro app update（2024-10-31） | http://www.lapcatsoftware.com/articles/2024/10/3.html |
| [44] | Klepton（Android VR APK 跑上 visionOS 兼容层）与 HN 讨论 | https://github.com/shinyquagsire23/Klepton ；https://news.ycombinator.com/item?id=49238818 |
| [45] | Android Authority — I wish I waited for Galaxy XR instead of going broke on Vision Pro（2025-12-03） | https://www.androidauthority.com/i-wish-i-waited-samsung-galaxy-xr-3617651/ |
| [46] | Reddit r/VisionPro — visionOS 27 Mac Virtual Display 一键连接 widget（312 分） | https://www.reddit.com/r/VisionPro/comments/1u0kafd/ |
| [47] | Explore POV — 定价与跨平台说明（2025 年度 Vision Pro App） | https://explorepov.com/pricing/ |
| [48] | Spatial Media Toolkit 官网（端上深度转换、Apple 精选、Vision Pro 评分自述） | https://www.spatialmediatoolkit.com/ |
| [49] | Christian Selig — Juno for YouTube has been removed from the App Store（2024-10-01） | https://christianselig.com/2024/10/juno-removed/ |
| [50] | MacRumors — iOS 26's Liquid Glass Design Draws Criticism from Users（2025-09-17） | https://www.macrumors.com/2025/09/17/ios-26-liquid-glass-critiques/ |
| [51] | iA — Liquid Glass: Design or Kitsch?（2025-07-11） | https://ia.net/topics/liquid-glass |
| [52] | HelpMeTest — Spatial Computing QA: Testing Apple Vision Pro Apps（2026-10-07） | https://helpmetest.com/blog/spatial-computing-qa-guide/ |
| [53] | Unity — PolySpatial visionOS FAQ 3.3.1 | https://docs.unity3d.com/Packages/com.unity.polyspatial.visionos@3.3/manual/FAQ.html |
| [54] | Stratechery — The Apple Vision Pro's missing apps（2024-01-22） | https://stratechery.com/2024/the-apple-vision-pros-missing-apps/ |
| [55] | Reddit r/VisionPro — Wishlist for visionOS 27（多用户等愿望，86 分） | https://www.reddit.com/r/VisionPro/comments/1txzv0u/ |
| [56] | Reddit r/VisionPro — Fortnite running directly on the Vision Pro（Signulous 侧载自述，94 分） | https://www.reddit.com/r/VisionPro/comments/1nkwcol/ |

### 8.4 PICO 官方来源

| 编号 | 来源 | URL |
| --- | --- | --- |
| [57] | PICO Space Pro 官网参数页 | https://www.picoxr.com/cn/products/pico-space-pro/specs |
| [58] | PICO Space Pro 官网概览（分体双芯、100Gbps 光纤、VST/ETAF、App Functions） | https://www.picoxr.com/cn/products/pico-space-pro |
| [59] | Road to VR — Pico's Vision Pro Competitor Launches Outside of China Next Year | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ |
| [60] | 映维网 — 从分体双芯到生成式 AI，PICO Space Pro 的空间计算终端演进（2026-12-02） | https://news.nweon.com/144478 |
| [61] | PICO Developer 文档总站 | https://developer.picoxr.com/document/ |
| [62] | PICO Spatial SDK 6.3.4 API 参考（Dokka 模块索引） | https://developer.picoxr.com/spatial-api/6.3.4/index.html |
| [63] | pico-cli Release Notes 1.0.0 | https://developer.picoxr.com/document/pico-cli/release-notes/ |
| [64] | WebSpatial 官网与 SDK 仓库 | https://webspatial.dev/ ；https://github.com/webspatial/webspatial-sdk |
| [65] | PICO 互联（PICO Connect，最多三个模拟屏） | https://www.picoxr.com/cn/software/pico-connect |
| [66] | PICO Space Program 中国区官网 / 全球 Build with AI Devpost | https://spaceprogram-cn.picoxr.com/ ；https://pico-space-program.devpost.com/ |

> 本文为公开仓库调研与迁移文档，所有外部事实以上述来源为准；社区帖与开发者博客属个人经验信号，已在正文标注证据等级。引入第三方开源玻璃组件时按其许可证（MIT / Apache-2.0）保留署名与许可声明。
