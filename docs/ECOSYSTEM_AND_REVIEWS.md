# PICO Space Pro（Project Swan）与 PICO OS 6：媒体报道、创作者实测与开发者生态索引

> 统计截止时间：**2026-12-03 00:15（CST）**。  
> 本文档严格区分**官方/开发者文档披露**、**本仓库真机只读探针实测观察**、**第三方媒体与创作者上手报道**以及**尚无公开实测数据的待验证项**，不采信未经证实的传闻或推测性跑分。

---

## 一、核心硬件与规格口径对照（官方披露 vs 阶段演变）

| 维度 | 2026-03 GDC 预热口径 | 2026-12-02 正式发布官方口径 | 信息源 |
| :--- | :--- | :--- | :--- |
| **产品命名 / 形态** | 代号 `Project Swan`（未公开分体细节） | **PICO Space Pro**，分体式设计：头显本体 **264g**（镁铝合金+碳纤维+凯夫拉）+ 外置计算主机 **390g**（含 7000mAh / 54.32Wh 电池） | [PICO 官网参数页](https://www.picoxr.com/cn/products/pico-space-pro/specs) · [Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/) |
| **双芯架构** | 旗舰主 SoC（宣称 CPU/GPU 较 XR2 Gen 2 超 2 倍；3 月活动提及 CPU +133% / GPU +127%）+ 自研协处理器 | **3nm 高通骁龙®至尊空间计算处理器**（4.6 GHz / 3.62 GHz，第三代 8 核 Oryon CPU + Adreno 840 GPU，16GB LPDDR5X）+ 自研 **PICO Luna** 协处理器（接入 12 相机 + 1 dToF，内置感知/建图/像素/色调/成像 5 大引擎） | [PICO 官网概览](https://www.picoxr.com/cn/products/pico-space-pro) · [映维网](https://news.nweon.com/144478) · [VR 陀螺](https://www.vrtuoluo.cn/546604.html) |
| **连接线缆** | 未公布 | 定制聚合光纤线（10 路 10Gbps，聚合带宽 **100Gbps**，线径 4.2mm，链路时延 **< 0.01ms / 10 微秒**） | [PICO 官网概览](https://www.picoxr.com/cn/products/pico-space-pro) · [映维网](https://news.nweon.com/144478) |
| **显示与光学** | 约 4000 PPI Micro-OLED，平均 ~40 PPD、中心 > 45 PPD | 双 **1.35 英寸 Micro-OLED**，单眼 **3840 × 3552**（3875 PPI），默认 90Hz；两片式曲面贴合 Pancake（EP4500 树脂），**平均 40 PPD、中心 > 45 PPD**（映维网引用为 45.82 PPD），视场角 **105° × 85°**；面板峰值 9000 nits（入眼默认 120 / 最高 150 nits，95% DCI-P3） | [PICO 官网参数页](https://www.picoxr.com/cn/products/pico-space-pro/specs) · [映维网](https://news.nweon.com/144478) |
| **VST 透视与对焦** | 宣传系统感知延迟 **~12ms** | **VST 光子到光子端到端延迟 < 10ms**（官方测试称常规光照约 8ms、极暗约 10ms）；新增 **ETAF 眼动对焦透视**（TLens 压电镜片，单次对焦响应 ~1ms、整体链路 < 40ms） | [PICO 官网概览](https://www.picoxr.com/cn/products/pico-space-pro) · [映维网](https://news.nweon.com/144478) |
| **PCVR 与外设接入** | 仅提及兼容 PCVR 串流 | **无线/有线串流**：Wi-Fi 6E/7（2×2 MIMO），PICO 互联支持单眼 5184×5184（Legend+ 渲染档位），H.264 无线最高 600Mbps / USB 有线最高 1000Mbps；支持眼动数据驱动的 DFR / Quad Views。<br>**DP-PCVR 与扩展坞**：官方披露正在推进 DisplayPort 直连 PCVR 适配（DP 传无压缩画面 + USB 传追踪数据，保留 VST 透视），搭配预计 **2027 年初**推出的选配 PICO 互联扩展坞（Dock）支持 DP / HDMI / USB-C（4K / HDR10）切换接入 PC、PS5、Switch 等；同步推出 **Smartype** 空间输入键盘与 6DoF 空间手柄 / 体感追踪器生态 | [映维网](https://news.nweon.com/144478) · [智东西](https://zhidx.com/p/616496.html) · [IT之家/凤凰网](https://tech.ifeng.com/c/8yWw34jmihz) |
| **系统设计语言与 AI 生态** | 预览 PICO OS 6 空间多任务架构 | **Cloud Crystal（云晶）** 自适应环境光玻璃设计语言；官方宣布开放 **300+ 系统级 App Functions**（本仓库真机实测通过 `pico-cli app-function list` 检出 14 包共 **294 项**）；内置豆包多模态系统交互、**Seedance Space**（180°/沉浸 AI 视频生成）与 **PICO Story** 空间内容生态 | [PICO 官网概览](https://www.picoxr.com/cn/products/pico-space-pro) · [智东西](https://zhidx.com/p/616496.html) |
| **售价与发售** | 仅预告 2026 年底发布、启动全球抢先体验计划 | 中国大陆 2026-12-02 开售：**16GB+256GB 定价 ¥15,999**（前五日限量首发价 **¥13,499**），**16GB+512GB 定价 ¥17,499**（首发价 **¥14,999**）；企业版 ¥25,000 / ¥26,000；**2027 年起陆续登陆海外市场** | [Road to VR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/) · [映维网](https://news.nweon.com/144478) |

> **证据边界提示**：
> 1. 上述标称亮度、PPD 与 8ms/10ms 延迟数值**均来自 PICO 官方发布口径或现场演示信息**。截至 2026-12-03 00:15，尚无独立第三方机构公开实测的 Geekbench / 3DMark / SPEC 基准跑分、整机功耗/热成像曲线或光学仪表复测数据。
> 2. 高通未公开该“骁龙®至尊空间计算处理器”对应的移动端商业代号（真机 ADB 实测芯片平台标识为 `SM8850P`，Linux `6.12.58`，Android 16）。真机 `SensorTest getcaminfo` 已独立验证「12 相机 + 1 dToF」的具体 CMOS 型号：**4× OmniVision `OG0VE1B`**（四角 6DoF）、**2× `OG01A1B`**（侧向 6DoF）、**4× `OV02C1B`**（眼动）、**2× RGB 透视流**与 **1× Sony `IMX611` dToF**，同时相机 HAL 暴露 `DP_IN0`/`DP_IN1` 有线输入通路；`dumpsys display` 实测支持 `7104×3840 @ 72 Hz` 及 `8320×2176` / `4160×2176 @ 72–90 Hz`（Dolby Vision / HDR10 / HLG）。
> 3. PICO 官网技术参数页目前仅明确列出 Wi-Fi 6E/7 PCVR 串流，**DisplayPort 直连 PCVR** 的正式固件支持节奏、最高刷新率/色深带宽限制及显卡兼容性仍待后续公测与实测验证。

---

## 二、科技创作者覆盖情况核查（截至 2026-12-02）

| 创作者 / 频道 | 截至 2026-12-02 状态 | 已核实作品与发布时间 | 实际涵盖重点与客观边界 |
| :--- | :--- | :--- | :--- |
| **极客湾（Geekerwan）** | **已发布首发“上手体验”，尚未发布硬核芯片跑分/能效实测或完整硬件拆解** | [《PICO Space Pro上手体验：VR头显的终极答案？》](https://www.bilibili.com/video/BV1KJkvzvEfP)（B 站 `2026-12-02 22:28`，`9分52秒`，4K；YouTube `@geekerwan1024` 暂未同步） | • **分体双芯重点纠偏**：明确主 SoC **并非** XR2+ Gen 2，而是 **3nm 高通骁龙®至尊空间计算处理器**（第 3 代 8 核 Oryon `4.6/3.62GHz` + Adreno 840 + 16GB LPDDR5X，真机内核/属性实测平台为 `SM8850P`）+ 专职处理 12 相机与 1 颗 dToF 的自研 **PICO Luna** 协处理器；外置主机 390g（7000mAh/54.32Wh），头显本体 264g，经 10 芯 100Gbps 聚合光纤相连。<br>• **光学与串流**：强调双 1.35" 3840×3552 90Hz Micro-OLED（40 PPD / 中心 >45 PPD）、ETFR 注视点渲染与 ETAF 压电跟焦，以及手机平面大屏游戏、无线/有线串流与 DP 直连 PCVR 体验。<br>• **AI 与 Vibe Coding 开发者生态亮点**：演示豆包系统级多模态理解、Seedance Space 180°/AI 沉浸短剧生成；并用 `Antigravity` 配合终端 CLI 现场 Vibe Coding 写出跑在 PICO OS 6 Spatial Engine 上的空间混合现实应用（我的世界/桌面 3D 小品与接入外部实时监控画面的“看门狗/贾维斯视角” MR 应用）。**注：该视频属首发体验，未做独立 Geekbench/3DMark 能效曲线或破坏性拆解。** |
| **影视飓风（MediaStorm / Tim）** | **已发布首发上手体验** | [《超越苹果的MR头显，会是它吗？PICO Space Pro上手》](https://www.bilibili.com/video/BV1Sv1CzTEX6) / [YouTube](https://www.youtube.com/watch?v=fZbHTdq4LbE)（`2026-12-02`，11分46秒） | 实测 264g 镁铝合金+碳纤维头显（外置主机 390g）带来的佩戴重心转移、10 芯聚合光纤线缆、40 PPD 显示与 ETAF 眼动跟焦、**DP 直连 PCVR 无压缩低延迟体验**（《战争雷霆》《DCS》）、豆包多模态交互及 **Seedance 3D/沉浸视频生成**。 |
| **钟文泽** | **尚未发布** | 无（YouTube `@zhongwenze` / B 站截至 2026-12-02 未发布相关评测） | 截至 2026-12-02 23:45，未见其发布 PICO Space Pro、Project Swan 或 PICO OS 6 相关内容。 |
| **科技美学（那岩）** | **尚未发布** | 无（B 站 `mid=3766866` 与 YouTube `@KJMX` 截至 2026-12-02 未更新相关内容） | 截至 2026-12-02 23:45，未见其发布 PICO Space Pro 相关体验或评测。 |
| **爱否科技（FView）** | **尚未发布** | 无（YouTube `@FView-CN` 截至 2026-12-02 未发布相关评测） | 截至 2026-12-02 23:45，未见其发布 PICO Space Pro 相关上手或评测视频（注意区分“爱范儿 ifanr”发布会现场图文）。 |

---

## 三、海外专业 XR 媒体与国内产业媒体索引

### 1. Road to VR
- **GDC 2026 前瞻**：[Pico Unveils OS 6, Teases MicroOLED ‘Project Swan’ XR Headset Ahead of GDC 2026](https://roadtovr.com/pico-project-swan-os-6-update/)
- **延期与认证泄露追踪**：[8 月更名与延期](https://roadtovr.com/pico-vision-pro-competitor-delayed-cancelled-event/) · [FCC 认证](https://roadtovr.com/pico-space-pro-fcc-cert-reveal-cancelled/) · [日本拆解照泄露](https://roadtovr.com/pico-space-pro-leak-photos-external-internal/)
- **12 月 2 日发布快报**：[Pico’s Vision Pro Competitor Launches Outside of China Next Year, Likely Priced Over $2,000](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)（尚未出独立深度评测）。

### 2. UploadVR
- **GDC 2026 生态与双芯分析**：[Pico To Detail visionOS Competitor For New Headset Next Month](https://www.uploadvr.com/pico-to-detail-visionos-competitor-for-new-headset-next-month/) · [Pico's Next Headset Has 4000 PPI Micro-OLEDs, Powerful New Chip & Next-Gen OS](https://www.uploadvr.com/pico-project-swan-official-display-compute-specs-announcement/)（重点对比 OS 6 Shared Space 多任务与协处理器低延迟架构）。
- **监管认证追踪**：[FCC Certification](https://www.uploadvr.com/pico-space-pro-appears-to-receive-fcc-certification-following-delay-to-q4/) · [Japanese Regulatory Filings](https://www.uploadvr.com/pico-space-pro-headset-spotted-in-japanese-regulatory-filings/)。截至 2026-12-02 23:45 CST，尚未发布 12 月 2 日正式发布会跟进或评测。

### 3. Mixed Reality News（MIXED）
- **认证拆解追踪（2026-10-13）**：[A Japanese radio filing shows an unannounced Pico headset, model B3110, inside and out](https://mixed-news.com/en/pico-b3110-mixed-reality-computer-japan-mic-fcc-filing-photos/)（梳理 MIC `202-JWM032` 与 FCC `2A5NV-AA1Z0` 申报细节）。截至 2026-12-02 尚未发布发布会跟进或评测。

### 4. 国内产业/科技媒体首发技术解读（2026-12-02）
- **映维网 Nweon**：[《从分体双芯到生成式AI，PICO Space Pro 的空间计算终端演进》](https://news.nweon.com/144478)（拆解 PICO Luna 五大引擎、100Gbps 聚合光纤、EP4500 曲面 Pancake、ETAF 压电变焦与 PCVR 演进），以及 3 月系列专栏 [芯片架构](https://news.nweon.com/138443) · [OS 6 重构](https://news.nweon.com/138477) · [GDC 分享总结](https://news.nweon.com/138936)。
- **VR 陀螺**：[《骁龙®至尊空间计算处理器赋能PICO Space Pro，带来轻量旗舰MR体验》](https://www.vrtuoluo.cn/546604.html)（侧重骁龙芯片特性、ETFR、MV-HEVC 与 4DGS 能力）。
- **智东西**：[《13499元！字节“豆包头显”炸场：实测一句话生成3D世界！对话PICO一把手李晓凯》](https://zhidx.com/p/616496.html)。

---

## 四、GDC 2026 与官方开源仓库导航

### 官方演讲回放
- [Bring Your Apps and Games to General Spatial Computing with Project Swan (GDC 2026)](https://www.youtube.com/watch?v=sy2lSliIpl8)
- [Spatial Engine Architecture Deep Dive](https://www.youtube.com/watch?v=w0VdXCPBM7k)
- [Build a Spatial App from Scratch with Kotlin](https://www.youtube.com/watch?v=fCHtdlaIAFk) · [PICO Spatial for Unity](https://www.youtube.com/watch?v=kfP0E9uWfXM) · [PICO Unity Spatial Adapter](https://www.youtube.com/watch?v=pbZ-sqmhgCs)
- [Build Spatial Apps with HTML, CSS & React](https://www.youtube.com/watch?v=X5z4dCJqXyI) · [WebSpatial Dynamic 3D](https://www.youtube.com/watch?v=13afgFA-jnY)
- [PICO Emulator](https://www.youtube.com/watch?v=kEPhrfJ5uP4) · [PICO Developer CLI](https://www.youtube.com/watch?v=5QfpeJBuXfg)

### 官方文档与 GitHub / npm
- 文档总站：`https://developer.picoxr.com/` · PICO OS 6 FAQ：`https://developer-cn.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/`
- Unity：`https://github.com/Pico-Developer/PICO-Unity-SDK` · `PICO-Unity-SDK-Skills` · `Unity-MCP-Extensions` · `PICO-Intelligent-Plugins`
- Kotlin Spatial SDK 官方示例：`WelcomeSpace` · `SpatialUI` · `SpatialMesh` · `SpatialML` · `Physics` · `Animation` · `SpatialAudio` · `SpatialVideo`（均在 `https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-*`）
- SpatialML & WebXR：`https://github.com/Pico-Developer/pySpatialML` · `https://github.com/Pico-Developer/awesome-webxr-development`
- WebSpatial：`https://webspatial.dev/` · `https://github.com/webspatial/webspatial-sdk` · `@webspatial/react-sdk@2.0.0` · `@webspatial/core-sdk@2.0.0` · `@picoxr/pico-cli@1.0.0`

---

## 五、官方软件、配件与公测入口（Official Software, Accessories & Public Beta Links）

| 项目 | 官方公开入口 | 使用与安全说明 |
| :--- | :--- | :--- |
| **PICO Connect（PICO 互联）官方下载** | [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) | 支持 macOS / Windows 多虚拟屏与有线/无线 PCVR 串流；macOS 用户建议同步配置 `spacepro mac audio-guard` 防止重连时硬件静音外接 USB 麦克风 |
| **PICO 互联扩展坞 / DP-PCVR 公测报名** | 打开 [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) 并**拉至页面最底部** | 底部提供「拓展坞公测」公开入口，点击后会生成**绑定个人账号的专属飞书问卷链接**——请务必由本人通过官网入口自行填写，**切勿将个人专属问卷链接公开传播** |
| **官方磁吸近视镜片（¥599）** | 京东 [`https://item.jd.com/10238802000353.html`](https://item.jd.com/10238802000353.html) | 强烈建议近视用户优先配磁吸镜片，避免框架眼镜镜片摩擦曲面 Pancake 光学面，同时显著提升 4 路红外眼动追踪（`OV02C1B` / ETFR / ETAF）稳定性与 FOV 贴合度 |

