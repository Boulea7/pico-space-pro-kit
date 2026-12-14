# PICO Space Pro 首发两周社区实测与情报综述（2026-12-02 → 2026-12-15）

> **调研与核验截止时间**：`2026-12-15`（覆盖 2026-12-02 首发至 12-15 两周日常主力使用周期）  
> **目标设备**：零售量产锁机版 **PICO Space Pro**（机型 `B3110` / 代号 *Project Swan* / `SM8850P` + PICO Luna / PICO OS 6 / Android 16）  
> **脱敏与公开口径声明**：本文为面向公开 GitHub 仓库整理的技术情报综述，已剥离所有个人隐私、非公开内部制度与未授权信息；仅保留可验证的公开官方规格、公开工程口径、脱敏社区实测及本仓库真机验证结果。
>
> **来源权威与状态标签说明**：
> - **`[官方口径 / Official]`**：PICO 官网规格页、官方开发者文档/公告、官方工程与产品团队公开答复。
> - **`[社区实测 / Community]`**：早期购机用户、第三方开发者、公测参与者及海内外科技媒体的实测反馈。
> - **`[本仓库实测 / Field Verified]`**：在量产 `B3110` 真机上通过 `spacepro` 工具链、ADB 与网络抓包实测复现的结论。
> - **生命周期标签**：`[已解决 / Resolved]` · `[公测中 / Beta]` · `[规划中 / Planned]` · `[已过时 / Debunked]`。

---

## Executive Summary (English)

Between its **December 2, 2026** China launch and **December 15, 2026**, early PICO Space Pro adopters shifted from day-one amazement over its **264 g split visor** and **~45.5 PPD dual-4K Micro-OLED** clarity to a realistic two-week daily-driver verdict:

- **Hardware Triumph, Launch-Month Software Friction**: Comfort holds up across 4–5+ hour daily sessions (`[社区实测 / Community]`). What limits long sessions is no longer head weight, but dry eyes (amplified by light-blocker fan airflow) and early OS 6 / streaming friction.
- **Official Baseline & Imminent Releases (`[官方口径 / Official]`)**: Retail OTA baseline is **PICO OS `6.3.1`** (`b19307`, Android 16 / API 36); **OS `6.4.0`** enters public crowdsourced beta **Dec 21, 2026** and ships GA **Jan 6, 2027**, unlocking **DP-PCVR Direct Mode**, codec/bitrate sliders, upgraded Face Tracking, and window-snapping fixes. Desktop **PICO Connect** uses the dedicated Swan branch (`v20.6.7.8` retail; `20.7.x` DP beta adding AMD RX 6000/7000/9000 support). The **Official Connect Dock** ships **early January 2027**.
- **Confirmed Platform Boundaries (`[官方口径 / Official]`)**: Consumer units keep raw camera access (`XR_PICO_camera_image`) closed; Doubao voice `AppFunctions` remain limited to 14 first-party apps (294 verified actions); the rumored native Linux subsystem is not yet open in Dec 2026 retail builds.
- **Open-Source Velocity**: Within 11 days, community builders shipped 25+ tools and apps covering Linux PICO Connect, Windows HDR fixes, 32K NAS/spatial players, VRCFT face-tracking bridges, native ARM64 PCVR ports (`PLyx`/`Qualyx`, `ovrport`), and rootless agent automation (`pico-space-pro-kit`).

---

## 一、首发两周演进回顾（12 月 2–4 日热潮 vs. 12 月 5–15 日日常现实）

| 阶段 | 时间窗口 | 核心事件与社区情绪演变 | 关键驱动因素 |
| :--- | :--- | :--- | :--- |
| **首发引爆与首销窗口** | `12-02` – `12-04` | `[官方口径 / Official]` 12 月 2 日发布（零售价 256 GB ¥15,999 / 512 GB ¥17,499；12-02 至 12-06 首销优惠 ¥13,499 / ¥14,999 并附赠 ¥888 手柄与穿戴配件包）。<br>`[社区实测 / Community]` 多家头部媒体与早期直播实测扭转了发前“定价偏高”的观望情绪，264 g 轻量化、45+ PPD 清晰度、Mac 三屏串流与 `pico-cli` AI 开发引发首波抢购热潮。 | 硬件重量与清晰度跨代提升；首销价格与赠品组合性价比突出。 |
| **交付爬坡与落差期** | `12-05` – `12-10` | `[社区实测 / Community]` 512 GB 产能交付慢于 256 GB，首销赠品手柄与腰带排期延至 12 月下旬；12 月 6 日首销优惠结束后价格回升至 ¥15,999 起且无赠品，观望群体显著降温。<br>同时，大批量非极客用户收货后集中爆发三大现实落差：**VST 透视看手机糊（VAC 效应）**、**PC/Mac 串流文字微闪与压码率**、**官方扩展坞延至 2027 年 1 月初**。 | 营销短视频对透视读手机的过度预期；赠品手柄与官方 Dock 缺位；OS 6 首发细节尚未打磨成熟。 |
| **主力沉淀与开源爆发期** | `12-11` – `12-15` | `[社区实测 / Community]` 真实高频场景分化成型（工位防窥单超大屏、差旅/航班影院、卧床办公、VRChat 面捕、Vibe Coding）；围绕 OS 6 缺口，社区在 11 天内爆发 **25+ 开源工具与原生空间应用**（Linux 串流、Windows HDR 修复、NAS 32K 播放器、GMS/Google Play 方案、ARM64 原生 PCVR 移植、VRCFT 桥接）。 | Android 16 开放侧载 + `@picoxr/pico-cli@1.0.0` + Vibe Lab 免备案通道 + Space Program 大赛催化。 |

---

## 二、官方固件、软件基线、平台边界与路线图（截至 2026-12-15）

### 2.1 官方软件与 SDK 基线矩阵 `[官方口径 / Official]`

| 组件 | 截至 2026-12-15 基线版本 | 状态 | 关键能力与已知变化 |
| :--- | :--- | :---: | :--- |
| **PICO OS 6（零售 OTA）** | `6.3.1`（`b19307`，Android 16 / API 36 / Linux `6.12.58`；12-04 推送，替代出厂 `6.3.0`） | `[正式基线]` | `[本仓库实测 / Field Verified]` 纯 64 位（无 32 位 ABI）、16 KB ELF 页对齐强制、SELinux Enforcing、Bootloader 硬件锁定；机内空间视频录制锁定 `1920×1920 @ 60fps` MV-HEVC。 |
| **PICO OS `6.4.0`** | 封闭内测中（`12-08` 起）；**公开众测 `12-21`**；**全量推送 `2027-01-06`** | `[公测中 / Beta]` | 解锁 **DP-PCVR 直连模式**；放开**串流编码方式与码率设置**；大幅升级**面捕（FT）算法**；修复窗口拖拽掉帧、多屏边缘自动吸附、佩戴最佳位置提醒、豆包一键整理窗口与部分 HDR 显示异常。<br>**已知内测回归**：单手柄 3 秒自动休眠（`[已解决 / Resolved]`，12-12 已发签名 APK 修复）；部分内测用户反馈眼动轻微偏移与默认 UI 渲染分辨率观感略降（跟踪中）。 |
| **PICO Connect（Swan 专属分支）** | 零售 **`v20.6.7.8`**（Win / macOS Universal，区别于旧机型 `v10.6.7`）；DP 公测 `v20.7.3` → `v20.7.5` | `[正式 + 公测]` | 12-06 macOS 热修复解决休眠唤醒后虚拟屏垂直抖动 `[已解决 / Resolved]`；DP-PCVR V2 公测新增 **AMD RX 6000/7000/9000** 支持（`v20.7.5` 验证修复 RX 7900 XT SteamVR 待机卡住 `[已解决 / Resolved]`），NVIDIA 强制正式版驱动 `>=621.40`（排除 Windows Insider `630.20` 预览驱动与带宽不足的 GTX 10 系）。 |
| **官方 PICO 互联扩展坞（Dock）** | 硬件公测排期 `12-15` 后陆续发货；**公开上市 `2027-01` 初** | `[规划中 / Planned]` | 3 路视频输入（DP / HDMI / 全功能 USB-C）+ 物理按键切换 + 60W+ PD 供电；支持主机 4K 90 Hz / HDR10 2D 大屏与 DP-PCVR。 |
| **PICO Spatial SDK（Kotlin）** | **`com.pico.spatial:bom:6.3.4`**（`compileSdk/targetSdk = 35`） | `[正式基线]` | `6.3.4` 强约束：使用任意实验性 API **必须**在 `AndroidManifest.xml` 显式声明 `pico.spatial.use_experimental_api=1`，否则运行时崩溃；`6.2.8+` 已支持 `SkeletonPoseComponent` 运行时骨骼操控。 |
| **Unity / Unreal SDK & WebSpatial** | Unity/UE **`6.3.2`**；`@webspatial/react-sdk@2.0.0` | `[正式基线]` | Unity/UE `6.3.2` 新增键盘透视、Positional TimeWarp（PTW）与 URP ETFR/FFR 修复；WebSpatial 跨 visionOS 与 PICO OS 6（Chromium M138 原生运行时）。 |
| **官方 AI 开发 CLI** | **`@picoxr/pico-cli@1.0.0`**（npm 公开版） | `[正式基线]` | 适配 13+ AI Coding Agent（Claude Code、Codex、Cursor、Antigravity、Trae、Copilot 等），支持 SGS 3D 生成、Smart View 录屏、无障碍树 UI 自动化测试、Unity Play-to-Pico 与 Vibe Lab 提交。 |

### 2.2 官方已确认的三大平台硬边界 `[官方口径 / Official]`

以下三条由官方开发者关系与工程团队在 2026-12-12 至 12-14 公开答复明确界定，避免开发者走弯路：

1. **消费级零售机不开放原始相机白名单**：消费版 `B3110` 固件不会向第三方应用开放 `XR_PICO_camera_image` / `ParallelCameraTypeWhitelist`（调用会报 `XR_ERROR_EXTENSION_NOT_PRESENT`）；原生 C/C++ OpenXR 开发应直接集成上游 **Khronos OpenXR SDK**，而无需等待旧版 PICO Native SDK 包更新。
2. **豆包语音暂不支持唤起第三方 App 接口**：用户无法通过“豆包豆包，帮我操作某三方应用”触发自定义意图——受 Android 系统层 `AppFunctions` 权限策略限制，当前系统仅对 **14 个官方原生应用（本仓库真机清点 294 项，官方口径 300+ 项动作）** 开放白名单。
3. **原生 Linux 子系统尚未在 12 月零售固件开放**：早期提及的内置 Linux 运行环境截至 2026-12-15 仍未在消费版 OS `6.3.1` 中放开（且强拉 Android 16 受保护 Microdroid 存在看门狗复位风险，详见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md#pit-microdroid-watchdog)）。当前机内终端/自动化仍应使用 Termux 或 `/data/local/tmp` 静态 Go 二进制（如 `spacepro-sshd`）。

### 2.3 近期已确认官方软件路线图 `[官方口径 / Official]` `[规划中 / Planned]`

- **12 月中下旬 – 2027 年 1 月**：OS `6.4.0` 众测（12-21）与全量（01-06）；官方 Dock 正式开售（1 月初）；PICO Connect 下一迭代补齐**曲面虚拟屏**、Windows **21:9 / 32:9 超宽带鱼屏**、**桌面串流 HDR**、**隐私黑屏（串流时自动熄灭物理显示器）**、无头 Mac 自动创建虚拟屏、断连自动恢复物理显示器分辨率、以及 macOS `Cmd+Q` / `Cmd+W` 快捷键优先级修复；PICO TV 补齐多人影院与完整空间视频创作流。
- **2027 Q1+ 长期规划**：手动 IPD 瞳距覆盖开关、**缓解 VAC 冲突的 VST 透视投影算法**、VRChat 原生直连 OSC 面捕（免 VRCFT 中间件）、广域网（WAN）公网远程串流、豆包语音输入手机级纠错润色（预计 2027 年 2 月）、五笔输入法、闭眼熄屏不休眠模式、暗光全键盘虚拟叠层、Smartype iPad 手势适配与豆包多窗口编组/一键排布。

---

## 三、六大维度两周主力实测评估 `[社区实测 / Community]`

### 3.1 佩戴舒适度、遮光罩气流与卫生维护

- **重量与长时续航完全成立**：264 g 分体结构通过了两周高频检验，多名重度办公与 VRChat 用户实现**单日连续佩戴 4–5 小时以上无压脸与颈椎酸痛**。社区高频共识：“*阻挡 Space Pro 长期佩戴的不再是重量，而是眼干与视疲劳。*”
- **标配硅胶遮光罩成为头号吐槽点**：
  - **风扇直吹眼球（“吹眼睛 / 烤眼”）**：头显内部散热风扇抽排气流经硅胶遮光罩鼻翼缝隙形成细流直吹角膜；特别是摘掉框架眼镜、换装磁吸近视镜片后失去镜框挡风，观影 10 分钟即可引发明显眼干。**社区实测解法**：(1) 彻底取下磁吸遮光罩，改用开放式“滑雪镜/战术目镜”姿态办公，既通气又增强 MR 融合感；(2) 若观影需遮光，在鼻缝塞入少量软纸巾或透气海绵阻断风道。
  - **贴合与支撑**：硅胶易沾汗偏闷且缺少颧骨支撑，额托轻微滑动即偏离光学甜区；包装盒右侧暗格内自带**官方顶绑带（易被漏拆）**，装上后可显著分担额部压力。
- **织物清洁隐忧**：两周内已有用户反馈额托泡棉起球，且镜片外圈丝袜状织物防尘网与机身前盖织物均不可拆卸水洗，长期积灰吸汗缺乏官方替换方案。

### 3.2 光学清晰度、VST 透视、VAC、眼动注视点渲染（ETFR）与 HDR

- **虚拟屏清晰度处于行业第一梯队**：双 3840×3552 Micro-OLED（均值 ~40 PPD，中心实测 **45.5 PPD**）、约 **80% 双目重叠率**（高于 Vision Pro 的 ~70%）带来更扎实的立体感与近乎不可见的纱窗效应；独立实测入眼亮度约 **118–150 nits**。
- **VST 透视“预期回调”与 VAC 科学定论 `[官方口径 / Official]`**：
  - 官方明确给出清晰度阶梯：**裸眼 1.0（~60 PPD） > Space Pro VR 虚拟显示（~45 PPD） > Space Pro VST 相机透视（~35 PPD）**。
  - 透视看近处手机发糊的核心诱因是 **VAC（辐辏调节冲突）**：Space Pro 光学虚像焦平面固定在约 1.3–2.0 m，而看 20–30 cm 处手机时双眼向内会聚却无法与焦平面匹配；叠加室内 LED 频闪迫使相机拉长曝光以及 ≥50° 未矫正屈光/散光，实看清晰度远低于录屏。
  - **官方自测法**：对手机文字录一段屏——若回放清晰而实看发糊即为 VAC，非硬件故障；**切勿用“闭单眼”测试**（VST 自动对焦采用主眼/从眼机制，默认左眼为主眼，闭主眼会直接破坏对焦）。建议将手机放在 **35–50 cm**、增加自然光并配戴磁吸镜片/隐形眼镜。
- **光学与渲染客观妥协**：
  - **动态余晖（Motion Blur）**：受限于 Micro-OLED 占空比与入眼亮度权衡，快速转头时存在可见拖影（官方确认已优于同代竞品，串流端动态模糊优化已排期）。
  - **纯白背景边缘偏黄与轻微竖纹（Mura）**：Micro-OLED + 曲面 Pancake 的物理通性，左右眼微弱差异属面板一致性公差；**绝对不要在开发者选项中打开「禁用动态显示优化」**，否则会关闭出厂 ACC/DCC 光学补偿导致色偏加剧 `[官方口径 / Official]`。
  - **眼动注视点渲染（ETFR）与字体微闪**：视线跨多屏快速切换时偶有 0.3–1 秒边缘清晰化延迟（戴框架镜远离 15 mm 最佳眼距时显著恶化）；密集汉字在桌面串流中易微闪，需提高宿主缩放至 175%–200% 并权衡抗闪烁滑块（过高会变糊）。
- **HDR 观感误区**：SDR 与 HDR 共用 0–150 nits 入眼亮度空间——系统亮度拉满 100% 时 HDR 失去高光余量、观感与 SDR 雷同；**将系统亮度调至中等**才能让 HDR 高光在 150 nits 处拉开反差 `[官方口径 / Official]`。

### 3.3 办公、编码与差旅场景

社区两周实测呈现鲜明分化，取决于使用姿态与配置方式：

- **高频留存派（已成主力）**：多名开发者连续多日实现工位下午 4 小时连续办公、出差移动办公甚至经济舱航班沉浸工作（计算盒具备 **3C 认证**，过安检时配合头显说明为分体主机即可）。核心经验：**「单超大虚拟屏」整体效率高于同时摆 3 块分屏**（减少频繁转头与视线切换成本）；开放工位下实现**零窥屏隐私桌面**；半旋右侧沉浸旋钮可兼顾正前方沉浸工作与余光环境感知；卧床办公配合 Smartype 折叠键盘体验出色。
- **劝退/辅助派（回归实体屏）**：部分用户因无法接受密字微闪、每次重连需重新拖拽窗口布局、macOS 合盖（Clamshell）暂不支持串流、以及长时间注视导致的眼干，将其定位收敛为**“差旅 / 咖啡厅 / 卧床单超大屏与私人影院”**而非完全替代工位实体双 4K 显示器。

### 3.4 PCVR 与本地游戏

- **显卡门槛现实**：驱动 Space Pro 高分辨率 SteamVR 串流，**RTX 4090 / 5080 / 5090** 才能发挥满血体验（开启注视点渲染后 5090 飞行模拟可从 ~50 fps 升至稳 90 fps；RTX 4070 在 VRChat 2.5K/眼即逼近显存上限且仅 ~50 fps）。
- **赠品手柄延期催生替代生态**：首销赠品 6DoF 手柄与腰带延期导致大量买家前两周无手柄可用，直接催生二手 **PICO 4 Ultra 无环手柄**（唯一兼容的旧款手柄，升级固件即可用）与开源 **裸手 SteamVR 虚拟手柄驱动** 的流行。
- **DP-PCVR 公测与端侧独立突破**：DP-PCVR 公测实测画质清晰度较压缩串流有肉眼可见提升，且三合一供电线实测连续 3 小时游玩 *Half-Life: Alyx* / *Beat Saber* **电量零掉电**（跳过机内视频解码显著降低功耗）。更令人意外的是，社区已跑通 **`PLyx` / `Qualyx`**（利用 SM8850P + Adreno 840 硬件 ETFR 在计算盒端侧原生跑 *Half-Life: Alyx* 稳 **70–72 fps**）及 **`ovrport`**（原生移植 Quest 版 *Beat Saber*）。

### 3.5 影院与原生内容供给

- **硬件封神，原生内容成两周最大短板**：Micro-OLED 极黑对比度、10-bit 色彩、杜比视界/IMAX Enhanced 与原生 MV-HEVC 播放在用户中口碑几乎一边倒（“比一万元电视爽，还能躺着看”）。
- **内容缺口**：两周新鲜感退潮后，最集中的负面反馈指向原生内容匮乏——PICO TV 点播片源偏短剧且部分 AI 180° 视频存在畸变，缺少旧款 PICO 视频的**多人一起看影院**，国区商店部分游戏版本滞后于海外版，且内置播放器在 **Dolby Vision Profile 5（报错 4001）** 与高码率 AV1 上兼容性不足。重度影迷普遍转向侧载或商店第三方 NAS 播放器（`Reality NAS Player`、`Astra Player`、`FNTV-PSP`、`Thru3D`、`MoonPlayer`、`HGHUB`）。

### 3.6 续航、散热与三档低电量降频机制

- **真实续航与充放电物理规律**：重度场景（高刷串流/游戏/高亮度 VST）续航 **1.5–2 小时**，常规观影/轻办公 **2–2.5 小时**；外挂 10,000 mAh PD 充电宝在户外高亮度 VST 实测可连续运行 **3 小时**仅耗去充电宝 60% 电量。**亮屏使用上限为 PD 12V/3A（~36 W）**，足以抵消满载 ~23–28 W 功耗实现边充边满；**息屏/关机态支持 90–100 W 快充**。
- **三风扇与 73 路温控实测 `[本仓库实测 / Field Verified]`**：B3110 实机包含 **1 颗头显风扇 + 2 颗计算盒风扇**（共 73 路热传感通道：头显 29 路 + 计算盒 44 路）。计算盒严禁塞入密闭紧身衣袋或封闭腰包满载运行（否则触发高温保护关机）；同时因存在摘机后眼动模块保持 `eye=1` 导致 **2.6 W 后台耗电**的已知缺陷，**装包前务必通过控制中心彻底关机**。
- **低电量三档静默降频（20% / 10% / 5%）**：官方低电量策略在电量跌破 **20%** 时将亮度降至 0.9× 并限制 CPU 峰值，跌破 **10%** 时将亮度降至 ~81%、全空间切 **72 Hz** 且**关闭 2D 窗口超采与降低帧率/分辨率**（这直接解释了为何电量一到 10%–20% 桌面窗口会突然变糊或闪屏），跌破 **5%** 进一步锁频 GPU 826 MHz。细字办公与验收务必保持电量 >20%。

---

## 四、两周留存 vs. 退货原因分析与主流竞品横评

### 4.1 留存与退货/观望核心分水岭 `[社区实测 / Community]`

| 群体 | 核心驱动因素 | 典型用户画像 |
| :--- | :--- | :--- |
| **高粘性主力留存** | 1. 264 g 真正跨过“压脸吃灰”门槛；<br>2. 有明确高频刚需锚点（工位防窥大屏、频繁出差/航班、卧床观影办公、VRChat/PCVR、Vibe Coding/Agent 自动化）；<br>3. 第一时间解决了磁吸镜片 + 36 W PD 线材配套。 | 工程师、差旅商务人群、PCVR/VRChat 深度玩家、私人影院重度用户。 |
| **退货 / 吃灰风险 / 观望** | 1. 串流压码率与暗色模式文字微闪（社区/电商平台头号退货原因）；<br>2. 受营销夸大影响，对 VST 透视读手机预期落差过大；<br>3. 12 月 6 日后恢复 ¥15,999 原价且取消 ¥888 赠品导致性价比陡降；<br>4. 缺乏原生独占大作与多人社交影院，尝鲜后易闲置；<br>5. 眼干/PWM 敏感或无足够空闲时间。 | 纯好奇尝鲜买家、期待直接替代双 4K 120Hz 实体屏的重度文字工作者、纯独立 VR 游戏玩家。 |

> **二级市场与需求侧信号**：截至 12 月 15 日（交付满两周节点），社区二手频道极少出现“体验崩盘式集中抛售”，反而出现按天短租（约 ¥70–100/天）的“先租后买”试错需求，以及首销优惠结束后对优惠批次的求购溢价；同时 Space Pro 的发布带动了主流对空间计算的关注，甚至推高了部分入门级 PICO 4 Ultra 二手成交价。

### 4.2 主流竞品两周实战横评 `[社区实测 / Community]`

| 对比维度 | **PICO Space Pro** | **Apple Vision Pro (visionOS 26)** | **Meta Quest 3** | **Pimax Dream Air / Crystal** | **高端实体 4K 显示器 / 电视** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **核心优势** | **264 g 断层轻量化**；45.5 PPD 双 4K Micro-OLED + 80% 双目重叠；开放 Android 16 / ADB / `pico-cli`；支持 **DP-PCVR**（公测/Dock 1 月）；价格约为 AVP 一半。 | 原生空间应用生态与交互打磨最成熟；Mac 原生超宽虚拟屏与色彩/HDR 过渡丝滑；扬声器与纯手眼交互精度领先；Apple Immersive 高规格独占片源。 | 原生独立 VR 游戏库断层领先；系统稳定性与 6DoF 窗口锚定极稳；LCD 无 Micro-OLED 余晖/边缘偏黄；第三方头戴面罩配件极丰富且价格低廉。 | 更大 FOV；现阶段原生 DP 直连无需等官方扩展坞；面向硬核模拟飞行/赛车发烧友。 | 120Hz+ 零余晖零微闪；无眼干、无佩戴束缚；自然看手机/喝水/与同事面对面沟通零摩擦。 |
| **主要短板** | OS 6 首发细节与原生内容仍稚嫩；VST 暗光读手机与眼手防误触需打磨；官方 Dock 1 月初才上市；无 GMS。 | **600–650 g 压脸严重**（易吃灰）；封闭生态难侧载/难自动化；无原生 DP-PCVR。 | 清晰度/对比度/文字可读性被 Micro-OLED 跨代碾压；整机配头戴接近 1 kg。 | 软件调校与畸变控制粗糙；整机无成熟独立移动办公/影院 OS；高定价（Space Pro 上市后同类产品已出现大幅降价应对）。 | 无法随身带上飞机/卧床；开放工位易被窥屏；缺乏 3D 沉浸与立体巨幕影院感。 |
| **两周用户真实去向** | 成为极客、影迷与移动办公者主力；多名 AVP 用户实测后出掉 AVP 留 Space Pro。 | 部分双持用户保留 AVP 专看 Apple TV+ 与苹果独占沉浸视频。 | 不少玩家淘汰 Q3 影院/PCVR 用途，但**保留 Q3 玩独立游戏与追求系统稳定性**。 | 大量偏全能需求玩家转向 Space Pro，等待 1 月官方 Dock 到货后淘汰纯 PCVR 机型。 | 仅少数极客退掉实体显示器；多数人将其与实体屏互补（工位实体屏 + 差旅/卧床/隐私场景用 Space Pro）。 |

---

## 五、20 条高频传言、误区与过时信息权威核查表（Fact-Check）

| # | 常见传言 / 首发初期误区 | 截至 2026-12-15 核验真相 | 权威来源 | 状态 |
| :---: | :--- | :--- | :---: | :---: |
| **1** | “Space Pro 配备 UFS 4.0 或 UFS 4.1 闪存” | **错误**。PICO 官网规格页明确标注为 **256 GB / 512 GB UFS 3.1**（搭配 16 GB LPDDR5X）；UFS 4.x 传言源自高通平台通用特性误推。 | `[官方口径 / Official]` | `[已过时 / Debunked]` |
| **2** | “入眼亮度高达 8,000–9,000 nits” | **混淆口径**。**9,000 nits** 是 Micro-OLED 屏幕面板峰值；经双片曲面 Pancake 光学损耗后，实测**入眼亮度约 118–150 nits**（在 Pancake Micro-OLED 领域仍属顶级）。 | `[官方口径 / Official]` + `[社区实测 / Community]` | `[已过时 / Debunked]` |
| **3** | “支持 Widevine L1，侧载 Netflix / Disney+ 可直接看 4K HDR” | **零售机不成立**。虽然工程 DVT 阶段做过 L1 认证，但官方人员于 12-04 明确更正：**当前国行与海外零售硬件均仅开放 Widevine L3**，侧载海外流媒体 App 锁标清（仅定制合作的 YouTube 例外）。 | `[官方口径 / Official]` | `[已过时 / Debunked]` |
| **4** | “因为算力外置到盒子，所以头显本体无风扇” | **错误**。官方备件维修价目表公开列出 `头戴风扇 ¥810` 与 `BOX 风扇 ¥750`；本仓库真机遥测更确认全机为 **3 颗主动风扇**（头显 1 颗 + 计算盒 2 颗）。 | `[官方口径 / Official]` + `[本仓库实测 / Field Verified]` | `[已过时 / Debunked]` |
| **5** | “国行机开箱即支持 Wi-Fi 7 的 6 GHz 频段” | **错误**。官网明确标注脚注“*6 GHz 频段使用需参考地区法规*”。受中国大陆无线电频率划分限制，国行实机工作于 **2.4 GHz / 5 GHz（含 5 GHz MLO）**，不可使用 6 GHz。 | `[官方口径 / Official]` + `[本仓库实测 / Field Verified]` | `[已过时 / Debunked]` |
| **6** | “PC 办公用 DP-In 2D 直连比 USB 3.0 串流更清晰、延迟更低” | **PC 办公反而是误区**。官方互联产品团队明确建议**不要用 DP-In 2D 串流 PC 桌面**：**USB 3.0 串流采集链路更早、延迟更低**，且支持多虚拟屏与键鼠反向流转；DP-In 应留给游戏主机/掌机与 DP-PCVR。 | `[官方口径 / Official]` | `[已过时 / Debunked]` |
| **7** | “VST 彩色透视清晰度也是 45 PPD，看手机和裸眼差不多” | **夸大误读**。**45 PPD 是 VR 虚拟显示中心值**，而 **VST 摄像头透视清晰度约为 35 PPD**（裸眼 1.0 约 60 PPD）；近距读手机还受 VAC 与室内 LED 频闪曝光限制。 | `[官方口径 / Official]` | `[已过时 / Debunked]` |
| **8** | “闭上一只眼就能验证透视看手机模糊是不是 VAC” | **方法错误**。Space Pro VST 自动对焦采用**主眼/从眼机制（默认左眼为主眼）**，闭上主眼会直接导致对焦失效。正确自测法是**录屏对比回放清晰度**。 | `[官方口径 / Official]` | `[已过时 / Debunked]` |
| **9** | “旧款 PICO 3 / PICO 4 手柄都能直接配对 Space Pro” | **半真半假（极易买错）**。官方确认**仅 PICO 4 Ultra 无环手柄**在更新固件后兼容 Space Pro；**PICO Neo 3 与初版 PICO 4 带光环手柄均不兼容**。 | `[官方口径 / Official]` | `[已过时 / Debunked]` |
| **10** | “用一根全功能 USB-C 线把 Switch 2 直连 Space Pro 就能 4K 投屏” | **黑屏不可用**。Nintendo Switch 2 强制私有 USB-C 底座握手协议，裸全功能 C2C 线必然黑屏；需经官方 Switch 2 底座 HDMI + 供电 HDMI 转 C，或经验证支持 Switch 2 握手的专用一线通/便携坞。 | `[官方口径 / Official]` + `[社区实测 / Community]` | `[已过时 / Debunked]` |
| **11** | “100 W 快充是虚标，实测最高只能充 36 W” | **场景误判**。为控温，**亮屏使用时充电功率上限锁定 PD 12V/3A（~36 W）**（已足够满载零掉电）；**息屏/关机状态**配兼容 100 W PD 3.1 充电器实测可达 **90–100 W**。 | `[社区实测 / Community]` | `[已过时 / Debunked]` |
| **12** | “DP-PCVR 只支持 NVIDIA，永远不支持 AMD 显卡” | **旧文档已过时**。DP-PCVR V2 公测（12-08）已加入 **AMD RX 6000 / 7000 / 9000** 支持，且 `v20.7.5`（12-14）已实测修复 RX 7900 XT SteamVR 待机问题（官网旧 FAQ 表格尚未同步更新）。 | `[官方口径 / Official]` + `[社区实测 / Community]` | `[公测中 / Beta]` |
| **13** | “打开开发者选项里的『禁用动态显示优化』能修复色偏和闪烁” | **完全相反**。开启该项会**关闭出厂 ACC/DCC 光学动态补偿**，导致色偏、畸变与均匀性显著恶化——日常使用必须保持**关闭**！ | `[官方口径 / Official]` | `[已过时 / Debunked]` |
| **14** | “装 GBox 是国行 Space Pro 用 Google Play 和 ChatGPT 最简单的办法” | **在 OS 6 已失效**。GBox 会在 `SpatialRuntimeService` 处无限卡死；当前实测稳定路径为 **`GStoreCN` + 内置补丁版 `microG` + `microG Companion`**（ChatGPT 需用邮箱+密码+OTP 登录，勿用 Google SSO）。 | `[社区实测 / Community]` | `[已过时 / Debunked]` |
| **15** | “镜片中央出现散不开的白色光晕就是光学硬件瑕疵，必须换机” | **高频误判**。多起实测与官方复核证实为**出厂镜片保护膜残留胶水（残胶）**；使用干/微湿纯净水拭镜纸（**严禁酒精！**）彻底擦拭即可完全消除。 | `[官方口径 / Official]` + `[社区实测 / Community]` | `[已解决 / Resolved]` |
| **16** | “PICO Space Pro 原生播放 iPhone/AVP 的 MV-HEVC 空间视频效果与原生一致” | **部分成立，体验有细节差异**。系统确实原生解码 MV-HEVC 且可通过 PICO 手机 App 导入，无需强制转 SBS；但实测反馈部分 iPhone 拍摄的苹果空间视频在观感景深/适配上略逊于 Space Pro 自录空间视频。 | `[官方口径 / Official]` + `[社区实测 / Community]` | `[持续观察]` |
| **17** | “Space Pro 和 PICO 4 Ultra 共用同一套 PICO Connect v10 客户端” | **错误**。Space Pro 启用独立桌面分支 **`v20.6.7.8`（Swan）**，而旧款 PICO 4 / Neo 3 停留在 **`v10.6.7`**；同机直接覆盖安装新分支可能顶掉旧款驱动，双持用户需分开维护。 | `[官方口径 / Official]` + `[社区实测 / Community]` | `[已过时 / Debunked]` |
| **18** | “PICO OS 6 底层到底是 Android 15 还是 Android 16？” | **语境不同，两者皆对**。量产 `B3110` 设备固件（PICO OS `6.3.1`）底座是 **Android 16（API 36）**；而官方 **Spatial SDK BOM `6.3.4`** 样例当前将编译/目标版本设为 **`compileSdk/targetSdk = 35`（Android 15）** 以兼顾工具链生态。 | `[官方口径 / Official]` + `[本仓库实测 / Field Verified]` | `[已澄清]` |
| **19** | “脱离 Windows 绝对无法在 Space Pro 本地玩《半衰期：爱莉克斯》” | **已被实验性打破**。全画质仍需 PCVR，但社区开源运行时 **`PLyx` / `Qualyx`** 已借助 SM8850P / Adreno 840 硬件 ETFR 与 Mesa `ir3` 补丁在计算盒端侧实现 **70–72 fps** 独立运行（需 ~90 GB 本地存储）。 | `[社区实测 / Community]` | `[社区突破]` |
| **20** | “Apple Watch 可以直接通过蓝牙广播心率或 Wi-Fi 发 UDP OSC 给头显，且支持手腕轻甩（Wrist Flick）切透视” | **三重平台硬阻断**。watchOS 不支持 `CBPeripheralManager`（无法做 BLE 外设广播心率）；Apple **TN3135** 拦截 watchOS 原始 Wi-Fi UDP/TCP `NWConnection`（`ENETDOWN`）；watchOS 26 **Wrist Flick** 无公开开发者 API（仅 **Double Tap** 有 SwiftUI 公开接口）。正确做法是经 Mac/iPhone 桥接中转。 | `[官方口径 / Official]`（Apple 文档） | `[已过时 / Debunked]` |

---

## 关联深度文档

- 配件、线材、扩展坞、镜片、收纳与 3D 打印实测购买矩阵：[`ACCESSORIES_AND_HARDWARE_MATRIX.md`](ACCESSORIES_AND_HARDWARE_MATRIX.md)
- 25+ 社区开源工具目录与未实现高价值生态空白清单：[`ECOSYSTEM_TOOLS_AND_IDEAS.md`](ECOSYSTEM_TOOLS_AND_IDEAS.md)
- 硬件/系统/串流/SDK 全量实战避坑库：[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 与结构化索引 [`pitfalls/registry.yaml`](pitfalls/registry.yaml)
- 打包、Vibe Lab 云构建规则与商店提审指南：[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)
- 公开后续待办与路线图：[`TODO_ROADMAP.md`](TODO_ROADMAP.md)
