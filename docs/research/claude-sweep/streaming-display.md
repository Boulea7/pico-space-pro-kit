# PICO Space Pro 无线串流、Mac 支持与官方扩展坞显示输入深度调研

> 调研日期：**2026-12-04**。主题：无线 PC 串流（PICO 互联 / Virtual Desktop / Steam Link / ALVR）在 Wi-Fi 7 / 6 GHz 下的码率与延迟（含官方 **600 Mbps** 口径）、Mac 支持现状；官方 PICO 互联扩展坞 DP/HDMI/USB-C 输入实现 4K60/4K90 的条件；macOS 外接 HDMI 只能选 30 Hz 的成因（HDMI 2.1 FRL、DSC、EDID、线材/转接、Mac Studio 端口差异）与解法；虚拟屏数量上限。
>
> 本报告只补充 [`../../WIRELESS_AND_NETWORKING.md`](../../WIRELESS_AND_NETWORKING.md)、[`../../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../../MAC_THREE_DISPLAY_FIELD_REPORT.md)、[`../../MAC_DISPLAY_CHECK.md`](../../MAC_DISPLAY_CHECK.md)、[`../../PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md) 已记录的**本机实测**之外的**公开来源横向调研**，所有关键数字均附来源；证据分级：**【官方】**厂商文档/商店页/发布会；**【媒体】**Road to VR、MIXED、IT之家/新浪、人民邮电报等；**【学术】**arXiv 论文（注意区分仿真与实测）；**【社区】**GitHub/商店评论/B 站视频元数据；**【本仓库实测】**2026-12-04 本机探针记录。
>
> 方法说明：本次调研中共享 WebSearch 预算多次被并行任务耗尽，Reddit 与 B 站评论接口对本机 IP 风控（412/拦截页），B 站相关视频均无公开字幕；因此 Reddit 一手帖、知乎/贴吧长文与视频内逐帧数字**未能系统取证**，相关缺口统一列入「待验证」。已实际检索/读取 20+ 个不同来源（HN Algolia、GitHub API、B 站公开 API、WordPress API、官方文档直取）。

---

## 结论速览

1. **官方串流上限口径明确，但 600 Mbps 是"天花板配置"而非日常码率**：PICO 互联（PICO Connect）Space Pro 轨道 **20.6.7**（2026-12-02 发布）更新说明写明"支持最高 **600 Mbps** 无线串流码率""支持自动调节码率""支持 4K 虚拟显示屏""支持通过 DP 直连，将头显用作外接显示器"；产品页同时给出"有线最高码率 **1000 Mbps**""单目最高分辨率 **5K**"【官方：[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)】。发布会在 1:07:54 介绍的是无线 PCVR 的 **H.264** 上限 600 Mbps【官方发布会：[BV1d9krzvEfB?t=4074](https://www.bilibili.com/video/BV1d9krzvEfB/?t=4074)；本仓库现场记录转述见 [`../../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../../MAC_THREE_DISPLAY_FIELD_REPORT.md)】。规格页确认无线电为 **Wi-Fi 6E/7、2×2 MIMO、三频段 2.4/5/6 GHz**，脚注"6 GHz 频段使用需参考地区法规"【官方：[Space Pro 规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)】。

2. **发售仅两天（2026-12-02 开售），全球尚无 Space Pro 在 Wi-Fi 7/6 GHz 下的独立端到端码率/延迟实测报告**。目前可量化的证据链是四层：①官方上限（600/1000 Mbps、5K/眼）；②本仓库 12-04 真机探针（5 GHz 信道 44、Wi-Fi 7 MLO 分链协商 RX **1441–2401 Mb/s**、TX **1441–2161 Mb/s**；三虚拟屏编码器配置为主屏 49.152 Mb/s@30fps、虚拟屏各 147.456 Mb/s@90fps，静态办公实际平均编码仅 0.24–2.6 Mb/s）【本仓库实测：[MAC_THREE_DISPLAY_FIELD_REPORT.md](https://github.com/Boulea7/pico-space-pro-kit)】；③上代 **PICO 4 Ultra 规格表已标注 Wi-Fi 7（802.11 a/b/g/n/ac/ax/be）**，有一年社区串流经验可参照【媒体：[Road to VR 2024-09-04](https://roadtovr.com/pico-4-ultra-quest-3s-release-europe-asia/)】；④学术研究用真实 ALVR/HEVC 流量给出 90 fps、40–200 Mbps 区间与 100 Mbps 压力模型【学术：[arXiv:2407.05802](https://arxiv.org/html/2407.05802)、[arXiv:2601.16950](https://arxiv.org/abs/2601.16950)】。

3. **Mac 上的 PICO 串流是"桌面空间办公"路线，不是 SteamVR 游戏路线**。PICO 互联提供**官方 macOS universal 安装包**（Space Pro 轨道 `PICOConnect-v20.6.7.6-darwin-universal-CN.dmg`），官方页明确"支持 Windows 与 macOS 双系统""支持最多开启三个电脑桌面模拟屏"【官方：[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)】；本仓库已在 **macOS 27.0.1 + PICO 互联 Mac 20.6.7 + M5 Max Mac Studio** 上跑通三块 4K90 虚拟屏（USB 10 Gb/s 档）【本仓库实测】。但同一页面的 PCVR/SteamVR 系统要求只列 **Windows 10 22H2+** 与 GTX 1060/RX 480 级显卡，**未给出任何 Mac PCVR 支持说明**；当前 SteamVR 商店页仅有 Windows 系统要求区块（OS 字段列 Windows 7 SP1/8.1/10，页内附注 2024-01-01 起 Steam 客户端仅支持 Windows 10 及以上），同样无 macOS 支持【官方：[SteamVR](https://store.steampowered.com/app/250820/SteamVR/)】。

4. **第三方串流软件的 Mac/Space Pro 支持矩阵（截至 2026-12-04 取证）**：
   - **Virtual Desktop**：官网当前下载包含 macOS Streamer（`VirtualDesktop.Streamer.Setup.dmg`/`.pkg`），系统要求写"Windows 10/11 64-bit **or macOS Catalina (10.15+)**"，但 FAQ 明确 SteamVR 游戏"需要 VR Ready 的 Windows 10/11 PC，**在 Mac 上不行**"【官方：[vrdesktop.net](https://www.vrdesktop.net/)】。**1.34 版（2025-04-01）重写了 macOS streamer**，原生支持 Intel 与 Apple Silicon、可无需第三方 App 自建虚拟显示器，Quest 3 最多 3 个虚拟显示器，并加入 Pico Motion Trackers 支持；开发者称其延迟/帧率优于 Vision Pro 的 Mac Virtual Display（**开发者口径，非实测**）【媒体：[MIXED 2025-04-01](https://mixed-news.com/en/virtual-desktop-1-34/)、[IT之家/新浪 2025-04-06](https://finance.sina.cn/tech/2025-04-06/detail-inesewqz5723977.d.html?fromtech=1)】。但 VD 官网头显支持列表仍只到 **Pico Neo 3 / Pico 4 / Pico 4 Ultra，未列 Space Pro**；PICO Store 的 VD 页面（app id 3540）内嵌的商店全站设备模型载荷（`modelListDebug`，属商店设备目录而非 VD 专属兼容字段，同一载荷也出现在 Steam Link 等其他商店页）中已出现 `PICO Space Pro (B3220, is_swan:true)`；该页应用正文为 JS 动态渲染，本次核查未取到 VD 专属支持平台字段，是否已可安装待实测【官方商店页：[PICO Store Virtual Desktop](https://store-global.picoxr.com/detail/1/3540)】。
   - **ALVR**：官方 README 兼容表中客户端支持 **Pico Neo 3/4/4 Ultra**（未列 Space Pro），PC 服务器支持 Windows 10/11 与 Linux，**macOS 明确为 ❌**；网络建议有线 PC + 5 GHz 802.11ac（理想 ax）、160 MHz 信道，推荐起点为 100% 分辨率 + **30 Mbit/s CBR**，并明确"码率越高延迟越高"【官方：[alvr-org/ALVR README](https://github.com/alvr-org/ALVR)、[ALVR Wiki: Information and Recommendations](https://github.com/alvr-org/ALVR/wiki/Information-and-Recommendations)】。
   - **Steam Link**：Valve 已于 2025-09 把 Steam Link 带上 PICO Store（支持 Pico 4 Ultra/4/4 Pro/Neo3/Neo3 Link）并计划放出 APK 供其他头显/玩家侧载【媒体：[Road to VR 2025-09-26](https://roadtovr.com/valve-steam-link-apk-pico-htc-android-xr/)】。**PICO Store 现行 Steam Link 页（Valve，v2.0.22，2026-07-29 更新）的"支持平台"字段已明确包含 `PICO Space Pro`**【官方商店：[PICO Store Steam Link](https://store-global.picoxr.com/detail/1/7494362493653958711)】——但它是**头显端客户端**，串流主机仍需 Windows 上的 SteamVR，Mac 不能充当 VR 主机。

5. **官方扩展坞的三路输入已被官方媒体确认，但每端口时序表尚未公开**：人民邮电报（中国信息产业网）2026-12-03 发布的通稿明确："通过选配的 **PICO 互联扩展坞**，PICO Space Pro 支持 **DP、HDMI 或 USB-C 三路视频输入一键切换**，玩家可以把电脑、游戏主机和支持视频输出的掌机画面变成 **4K 空间大屏**"，并确认"PICO 互联实现了 Windows 和 Mac 系统无线串流"【媒体（官方通稿）：[CNII 2026-12-03](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)】。PICO 产品页已给出 DP 直连大屏游戏的头条口径——“最高 4K 90 Hz，支持 P3 广色域、10-bit 屏幕色深及 HDR10”，并写明扩展坞“支持 3 路输入：电脑接 DP，游戏主机接 HDMI，掌机接 USB-C”、实体键一键切换、有线串流同时可为头显充电【官方：[Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro/)】；但产品页与 PICO 互联页**仍未列出 DP/HDMI/USB-C 各端口的逐档刷新率/色深/HDR 组合、FRL/DSC 条件与认证线材清单**（4K90/10bit/HDR10 是 DP 直连大屏模式的单一头条口径，未按三个端口拆分）。PICO 互联页的“DisplayPort 支持公测中”提供线材推荐页（内容为 HDMI 转 Type-C 转接器接主机/掌机方案，附京东/淘宝/拼多多 HDMI 线链接）与“报名 DP-PCVR 公测”飞书表单按钮（表单托管于飞书/Lark 共享表单）【官方：[PICO 互联线材页](https://www.picoxr.com/cn/software/pico-connect/wire)、[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)】。

6. **本机 4K30 现象的瓶颈定位在扩展坞 HDMI 接收端的 EDID/固件，不在 Mac**：现场 Mac 为 **M5 Max Mac Studio（2026 款）**，Apple 现行规格页明确其后置 **HDMI 2.1 端口**（支持 VRR/HDR）、4 个雷雳 5（120 Gb/s、原生 DisplayPort 2.1），单屏最高 8K60 / 5K120 / 4K240，最多 5 台显示器；正面两个 USB-C（10 Gb/s）**不支持外接显示器**【官方：[Apple Mac Studio 规格（2026-10-01 口径）](https://www.apple.com/mac-studio/specs/)、[Apple 支持 148405（2026-09-23）](https://support.apple.com/zh-cn/148405)】。而同一链路中 Mac 从坞 HDMI 输入读到的 EDID：首选时序 4K 29.999 Hz、CTA 扩展 4K 仅 VIC 94/95（25/30 Hz）、**传统 HDMI 数据块最大 TMDS 时钟 340 MHz、FRL 速率 0**——这正是 **HDMI 1.4 档（10.2 Gbps / 340 MHz TMDS，4K30 上限）**的能力画像，与 Mac 的 HDMI 2.1 输出能力和线材无关【本仓库实测：[MAC_THREE_DISPLAY_FIELD_REPORT.md](https://github.com/Boulea7/pico-space-pro-kit)；带宽对照见 [Wikipedia: HDMI](https://en.wikipedia.org/wiki/HDMI)】。

7. **"macOS 外接 HDMI 只有 30 Hz"是一条分层因果链，解法必须分层**：①线材/转接带宽档位不够（High Speed 线测试点 340 MHz=4K30；Premium High Speed 600 MHz/18 Gbps=4K60 8bit 4:4:4；Ultra High Speed 48 Gbps FRL=4K120/8K60）；②Sink EDID 经 HPD + E-DDC 协商，源端只取双方交集——坞/转接器/显示器上报什么时序，Mac 就只能选什么；③macOS 在睡眠重连、换线、HDR/缩放切换后可能回落到低刷新率模式；④4K60 10bit HDR 4:4:4 或 4K120 需要 HDMI 2.0/2.1 链路与（高格式下的）FRL/DSC；⑤机型端口代差（2022 款 Mac Studio HDMI 仅列 4K60 档；2023 年及以后 Mac Studio 才进入 8K60/4K240 档，且最高模式要求**直连、不支持转接器**）【官方：[Apple 108928《从 Mac 连接到 HDMI》（2026-11-11）](https://support.apple.com/zh-cn/108928)、[Apple 102501（2026-04-09）](https://support.apple.com/zh-cn/102501)】。软件侧 BetterDisplay 可在 Apple Silicon 上加载自定义 EDID，但官方指南明确"**信号路径上的每一部分都必须支持所宣称的时序，包括接收硬件**"——对当前坞 HDMI 输入，Mac 侧强刷 EDID 不能突破坞接收端的 4K30 画像【第三方工具文档：[BetterDisplay EDID 指南](https://betterdisplay.pro/guide/faq/scaling/import-custom-edid/)】。

8. **虚拟屏数量上限有三个不同层面，不要混淆**：①**PICO 互联桌面会话 = 最多 3 个电脑模拟屏**（官方功能文案 + 本仓库实测第 4 块申请返回 −1、SDK 三屏分配上限）【官方：[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)；本仓库实测】；②**Virtual Desktop Mac streamer** 的"Add monitor"在 Quest 3 上最多 3 个虚拟显示器【媒体：[MIXED](https://mixed-news.com/en/virtual-desktop-1-34/)】；③**Mac 物理/虚拟显示枚举能力**远大于此：M5 Max Mac Studio 最多 5 台外接显示器、M5 Ultra 最多 8 台，单个雷雳口经集线器/菊花链最多 4 台但不增加总数【官方：[Apple 148405](https://support.apple.com/zh-cn/148405)、[Mac Studio 规格](https://www.apple.com/mac-studio/specs/)】。PICO 场景的真实瓶颈是串流会话的三屏配额与每路编码/无线带宽，不是 macOS 显示数量。

9. **6 GHz 在中国大陆当前不可合规用于 WLAN**：国家无线电办公室《采用 IEEE 802.11be 技术标准的无线局域网设备型号核准技术要求及测试方法》（国无办〔2023〕9 号，2023-11）援引工信部无〔2021〕129 号，现行核准频段为 2400–2483.5 MHz、5150–5350 MHz、5725–5850 MHz，**未包含 6 GHz（5925–7125 MHz）**【官方：[MIIT 文件页](https://wap.miit.gov.cn/jgsj/wgj/wjfb/art/2023/art_4dd2b029e32e459e84c4a8e8fd5aa809.html)】。这与现场国行小米 BE10000 Pro 三频为 2.4/5.2/5.8 GHz、头显实际工作在 5 GHz 信道 44 完全吻合【本仓库实测：[MAC_THREE_DISPLAY_FIELD_REPORT.md](https://github.com/Boulea7/pico-space-pro-kit)】。要在 6 GHz/160 MHz/MLO 下复测 600 Mbps，需要境外地区版本设备 + 当地合规 AP 与信道。

10. **当下最值得做的差异化工作是"串流链路可观测性 + 验收自动化"**：Space Pro 刚发售、官方时序表与 600 Mbps 实测均空白，谁先产出可复现的码率/延迟/三屏验收工具与数据，谁就能同时拿到仓库口碑、PICO Space Program 比赛（中国区提交 2026-12-19 截止）和内容传播红利（详见「可落地的点子」）。

---

## 详细发现

### 一、PICO Space Pro 串流方案全景与官方数字

| 通道 | 主机平台 | 头显端形态 | 官方/取证关键数字 | 来源 |
| --- | --- | --- | --- | --- |
| **PICO 互联 20.6.7**（Space Pro 轨道） | Windows 10 22H2+（i5-4590/FX-8350、8GB、GTX1060 6GB/RX480 起步）；**macOS universal（20.6.7.6）**，无 Mac 配置要求页 | PICO OS V6.3.0+；桌面虚拟屏 + SteamVR/PCVR + DP 直连 | 无线最高 **600 Mbps**（H.264 口径，发布会 1:07:54）；USB 有线最高 **1000 Mbps**；单目最高 **5K**；4K 虚拟显示屏；自动码率；最多 **3** 个桌面模拟屏；Mac 包为 `darwin-universal` | [PICO 互联](https://www.picoxr.com/cn/software/pico-connect) |
| **PICO 互联 10.6.7**（PICO 4/Neo3 轨道） | Windows + macOS universal | PICO OS V5.11.2+ | 旧轨道，官网标注"部分官网功能此版本不支持" | 同上 |
| **Steam Link**（Valve） | Windows PC + SteamVR（Steam Remote Play）；Steam Link 客户端另有 Android/iOS/tvOS/Linux 等形态 | PICO Store 官方 App **v2.0.22（2026-07-29）**，支持平台字段含 **PICO Space Pro**、Pico 4 Ultra/4 Pro/4/Neo3 Link；商店页显示好评率 70%（30 条评论）、33% 用户反馈眩晕 | 2025-09 首次登陆 PICO Store；Valve 承诺放出 APK 支持未认证头显 | [PICO Store Steam Link](https://store-global.picoxr.com/detail/1/7494362493653958711)、[Road to VR](https://roadtovr.com/valve-steam-link-apk-pico-htc-android-xr/)、[Steam Link 商店页](https://store.steampowered.com/app/353380/Steam_Link/) |
| **Virtual Desktop 1.34.25** | Windows 10/11（PCVR 必须 VR Ready + GTX970）；**macOS Catalina 10.15+ 的 Streamer（dmg/pkg）**，但 Mac 仅桌面串流/虚拟显示器，**不支持 SteamVR 游戏** | 头显客户端支持 Quest 全系、Pico Neo3/4/4 Ultra、Vive Focus 3/Vision/XR Elite、YVR、Samsung Galaxy XR；**官网列表未含 Space Pro**；PICO Store app 3540 设备载荷已含 Space Pro | 1.34（2025-04-01）重写 macOS streamer、原生 Apple Silicon/Intel、自建虚拟显示器、Quest3 最多 3 屏、支持 Pico Motion Trackers；网络要求 PC 有线接 5 GHz AC/AX 路由 | [vrdesktop.net](https://www.vrdesktop.net/)、[MIXED](https://mixed-news.com/en/virtual-desktop-1-34/)、[PICO Store VD](https://store-global.picoxr.com/detail/1/3540) |
| **ALVR**（开源，MIT） | 服务器 Windows 10/11、Linux；**macOS 不支持（README 表 ❌）**；需 SteamVR + NVENC/AMF/VPL 硬件编码 | 客户端支持 Vision Pro（App Store）、Quest 全系、**Pico Neo3/4/4 Ultra**、YVR、Vive 等；**未列 Space Pro**；仓库 2026-12-03 仍在活跃更新 | 官方建议：PC 有线、头显 5 GHz、802.11ax 160 MHz；起点 100% 分辨率 + **30 Mbit/s CBR**；码率↑→延迟↑ | [ALVR GitHub](https://github.com/alvr-org/ALVR)、[ALVR Wiki](https://github.com/alvr-org/ALVR/wiki/Information-and-Recommendations) |
| **PICO Developer Center 1.5.1** | Windows + **macOS（Intel x64 dmg；另有 Apple 芯片版，官网提示 Apple 芯片版不能在 Intel 机运行）** | 头显端 PDC 预览/调试，与 PICO Connect 争抢 `ps_server` 句柄、**互斥** | 仓库文档已详述 | [PICO 开发者平台](https://developer-cn.picoxr.com/document/unreal/pdc-tool/)、本仓库 [`../../PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md) |

社区侧已经出现 Space Pro + PICO Connect + SteamVR 的实战补丁：`George-Bai-VDS/pico-space-pro-vrcft`（2026-12-02）为 VRCFaceTracking 提供兼容模块，明确"Tested with PICO Space Pro, PICO Connect TMP, and VRCFaceTracking 5.1.1"，并要求在 PICO Connect 中开启 **VRCFT Compatibility Mode**（`faceTrackingTransferProtocol = 2`）后进入 SteamVR【社区：[GitHub 仓库](https://github.com/George-Bai-VDS/pico-space-pro-vrcft)】。这反向证明 Space Pro 上 PICO Connect 的 Windows PCVR/SteamVR 链路在发售后两天已被社区跑通（眼/面追数据通道）。

### 二、码率与延迟：600 Mbps 说法的准确位置与实测证据缺口

**官方口径的层次**（避免把营销上限当成实测体验）：

- PICO 互联 20.6.7 更新日志把"最高 600 Mbps 无线串流码率"与"最高 1000 Mbps 有线码率"并列，且同条更新包含"支持自动调节码率"——即 600 Mbps 是手动/自动策略的**上限**，实际码率随网络与画面变化【官方：[PICO 互联](https://www.picoxr.com/cn/software/pico-connect)】。
- 本仓库对发布会录像的定位：600 Mbps 出现在发布会 1:07:54 的"无线 PCVR"段落，措辞对应 **H.264** 编码上限；PICO 互联桌面虚拟屏的 Mac 端遥测则显示 H.265 三路编码配置（主屏 49.152 Mb/s@30fps、两块虚拟屏各 147.456 Mb/s@90fps），与 PCVR 的 5K/眼高码率模型不是同一条流【本仓库实测：[MAC_THREE_DISPLAY_FIELD_REPORT.md](https://github.com/Boulea7/pico-space-pro-kit)】。
- 现场静态办公 5 秒加权平均编码产出仅主屏 2.103 Mb/s、虚拟一 0.243、虚拟二 0.299 Mb/s，编码帧率 21.42/0.90/0.80 fps（静止桌面降帧），编码丢帧为 0；另一组 40 秒样本中一路 67.8 fps 平均 2.599 Mb/s、主动丢帧 144【本仓库实测，同上】。这说明**桌面办公流的真实码率比 600 Mbps 低两个数量级**，600 Mbps 只在高分辨率高动态 PCVR 且网络充裕时才有意义。

**无线网络侧的现场读数**：头显 Wi-Fi 7 MLO 在国行小米 BE10000 Pro（有线回程、三频 2.4/5.2/5.8 GHz、无 6 GHz）下，46.67 秒 17 个样本显示活动分链为 **5 GHz 信道 44**，接收协商速率 1441–2401 Mb/s、发送 1441–2161 Mb/s，Android 摘要顶层频率字段同时出现 2412 MHz（MLO 多链路歧义，CLI 已按分链结构化解析）【本仓库实测：[WIRELESS_AND_NETWORKING.md](https://github.com/Boulea7/pico-space-pro-kit)】。协商 PHY 速率是 2×2、高调制/短 GI 下的链路能力，**不等于 UDP 有效吞吐**；报告中已把"Mac 有线 → 头显的 600 Mb/s 受控负载持续吞吐、丢包、抖动"列为待测项。

**第三方量化参照（学术，注意证据类型）**：

- Carrascosa-Zamacois 等《Performance Evaluation of MLO for XR Streaming: Can Wi-Fi 7 Meet the Expectations?》（arXiv:2407.05802，2024-07）复用真实 **ALVR/Wireshark H.264 流量 traces**（Zenodo 数据集）：主模型为 **100 Mbps、90 FPS**、每帧 11.11 ms 批间隔；论文引用 VR 典型区间 **72–120 FPS、40–200 Mbps**，并指 XR 流量延迟需远低于 10 ms（论文引言口径，非运动到光子专项指标）；Wi-Fi Alliance 目标为下行视频 75 分位 5 ms / 95 分位 10 ms、上行位姿 90 分位 2 ms。仿真显示 Wi-Fi 7 STR MLO 相对单链路显著提升容量（100 Mbps/90fps 模型下，单链路 5 GHz/80 MHz 约支持 3 个下行用户，MLO 2×80 MHz 支持 6 个；同样 160 MHz 总带宽拆成 8×20 MHz 可支持 13 个）。**该研究是仿真、仅建模 5 GHz，不是 Space Pro 实测**【学术：[arXiv:2407.05802](https://arxiv.org/html/2407.05802)】。
- Maura 等《Evaluating Wi-Fi Performance for VR Streaming: Realistic HEVC Video Traffic》（arXiv:2601.16950，2026-01）用真实 FFmpeg HEVC 4K60 片源（动画平均 12.0 Mbps、高运动单板画面 86.6 Mbps）在 Wi-Fi 7 基线（约 5 GHz/80 MHz，未含 MLO）仿真：**60 Mbps 即可达 VMAF≈90**，100 Mbps CBR 是激进压力点；可接受阈值为帧丢失率 FLR≤1%、视频帧往返 VF-RTT≤33 ms、运动到光子 <50 ms；**0.01% 丢包可因整帧重组失败放大为约 1% 帧丢失**；3 个 100 Mbps 用户内达标，4 用户为饱和边界（中位 VF-RTT≈20 ms 且 FLR>1%），11 m 距离用户在所有配置下 VF-RTT>33 ms；Intra-Refresh 可显著稳定延迟抖动【学术：[arXiv:2601.16950](https://arxiv.org/abs/2601.16950)】。
- 同组 NeSt-VR 自适应码率研究（arXiv:2407.15614，2024-09 v3）基于 ALVR 扩展网络指标做码率自适应，说明"码率随 Wi-Fi 波动自适应"是学术界与 PICO"自动调节码率"共同的工程方向【学术：[arXiv:2407.15614](https://arxiv.org/abs/2407.15614)】。
- ALVR 官方 Wiki 的工程基线保守得多：有线 PC + 5 GHz/ax 160 MHz、100% 分辨率（Very low 预设）+ **30 Mbit/s CBR** 即可"几乎无延迟和丢包地流畅"，并警告高码率本身增加延迟【官方文档：[ALVR Wiki](https://github.com/alvr-org/ALVR/wiki/Information-and-Recommendations)】。

**综合判断**：600 Mbps 无线上限对应 Space Pro 单眼 5K（约 2500 万像素/帧量级）、90 Hz、高码率 H.264/H.265 的极限配置，要跑满需要头显与 AP 之间极近、6 GHz 或 160 MHz 宽信道、MLO/高 MCS 且 PC 有线；在大陆合规 5 GHz 信道 44（现场协商上限约 2.4 Gbps PHY、实际 TCP/UDP 有效吞吐通常打 5–7 折且受聚合/重传影响）下，**持续 600 Mbps 应用码率理论上可行但余量不大**，三屏桌面流（每屏 4K90 H.265）的总配置码率（约 344 Mbps 标称）则更接近网络能力边界，这与现场偶发 1–2 秒停顿、且三路中只有两路取得编码样本的现象需要对时验证。

**中文社区一手线索（仅元数据，未取得视频内数字）**：B 站已有专门视频《PICO Space Pro 串流》（UP：免费老婆，2026-12-02，84 秒，2718 播放，[BV1Lc19z3Eh1](https://www.bilibili.com/video/BV1Lc19z3Eh1)）；老邓玩数码《带 DP 直连的一体机 PICO Space Pro 首发评测》（2026-12-02，1090 秒，1.96 万播放，章节"游戏：串流生态"位于 663–927 秒，[BV1xj16zXEwx](https://www.bilibili.com/video/BV1xj16zXEwx)）；皮卡丘Lv10《VR 办公 7000 小时，Quest Pro 和 PICO Space Pro 对比评测》（2026-12-03，883 秒，[BV1H1kCzSES6](https://www.bilibili.com/video/BV1H1kCzSES6)）；影视飓风上手（62.5 万播放，[BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6)）、李大锤超详细体验（16.1 万，[BV1YK1kzMExH](https://www.bilibili.com/video/BV1YK1kzMExH)）、笔吧评测室（8.8 万，[BV15Y1izxEHD](https://www.bilibili.com/video/BV15Y1izxEHD)）、极客湾首测（39.9 万，[BV1KJkvzvEfP](https://www.bilibili.com/video/BV1KJkvzvEfP)）。这些视频无公开字幕、评论接口风控，**其中的串流实测数字需后续用浏览器人工核验或音频转写**。

### 三、Wi-Fi 7 / 6 GHz 的工程条件与地区合规

- Space Pro 无线电规格为 Wi-Fi 6E/7、2×2 MIMO、三频（2.4/5/6 GHz），支持 Miracast 与 PCVR【官方：[规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)】。注意 PICO 开发者站设备文案与 Road to VR 的 PICO 4 Ultra 规格均标注上代旗舰已支持 Wi-Fi 7（802.11be），但 PICO 4 Ultra 的公开规格未强调 6 GHz 三频；Space Pro 是 PICO 首款明确三频含 6 GHz 的量产头显【媒体：[Road to VR Pico 4 Ultra](https://roadtovr.com/pico-4-ultra-quest-3s-release-europe-asia/)；官方开发者站 FAQ 页内嵌多语言文案（2026-12-04 抓取）见 [PICO Space Pro & OS 6 FAQ](https://developer.picoxr.com/zh/document/discover/faqs-for-project-swan-and-pico-os-6/)】。
- 6 GHz 的价值在 160 MHz 宽信道与低干扰：学术模型中 160 MHz 是 100 Mbps/90fps VR 流的主流带宽假设，MLO 把多条链路聚合可降低尾延迟、提升多用户容量【学术：[arXiv:2407.05802](https://arxiv.org/html/2407.05802)】；Wi-Fi Alliance 亦有 6 GHz 支撑 AR/VR 医疗的演示与专题【行业：[Wi-Fi Alliance XR 专题](https://www.wi-fi.org/topic/extended-reality-arvrxr)】。
- **法规硬约束**：中国大陆 802.11be 型号核准技术要求（国无办〔2023〕9 号）依据的频段管理通知只覆盖 2400/5100/5800 MHz 三段，国行 AP 与头显在大陆不能合规启用 6 GHz【官方：[MIIT 文件](https://wap.miit.gov.cn/jgsj/wgj/wjfb/art/2023/art_4dd2b029e32e459e84c4a8e8fd5aa809.html)】。现场环境（国行小米 BE10000 Pro）因此只有 2.4 + 两段 5 GHz。其他地区（美/日/欧等）6 GHz 开放情况与信道功率规则不同，且 Space Pro 海外 2027 年才发售【媒体：[Road to VR 发售分析](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)】；在境外测试需同时确认头显地区版本、固件与 AP 合规。
- 常见降级因素（本仓库 pitfalls 已记录并与公开建议一致）：双频合一/Smart Connect 把设备踢到 2.4 GHz、DFS 信道雷达退避（52–144 信道静默迁移）、macOS AWDL 周期跳频、AP 客户端隔离阻止 mDNS/直连、VPN/防火墙拦截 UDP、PC 用 Wi-Fi 而非有线【本仓库 [`../../PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md)；ALVR Wiki 同样要求 PC 有线、同二层网络】。

### 四、Mac 支持现状：四条路线的能力边界

| 需求 | PICO 互联 Mac | Virtual Desktop Mac | ALVR Mac | Steam Link（头显端） |
| --- | --- | --- | --- | --- |
| 把 **Mac 桌面**投到头显做空间多屏办公 | ✅ 官方 universal 20.6.7.6；4K 虚拟屏；最多 3 屏；键鼠流转；H.265 编码（本机已验证三屏 4K90 枚举） | ✅ 1.34+ 重写 streamer；可自建虚拟显示器（Quest3 上限 3）；Intel/Apple Silicon；macOS 10.15+ | ❌ 无 macOS 服务器 | ❌（Steam Link 是 PC→头显的游戏串流，不投 Mac 桌面） |
| 从 **Mac 运行 SteamVR/PCVR 游戏** | ❌ 官方 PCVR 要求仅 Windows；未找到 Mac 支持来源 | ❌ FAQ 明确 Mac 不能跑 SteamVR 游戏（Mac streamer 仅桌面/媒体） | ❌ README 服务器 macOS=X | ❌ 主机需 Windows SteamVR（SteamVR 现仅 Windows/Linux 要求） |
| 头显客户端对 Space Pro | ✅ 原生（Space Pro 轨道 20.6.7 + PICO OS 6.3.0） | ⚠️ 官网列表未含；商店模型载荷已含，待实测 | ⚠️ 客户端表未含；社区可能自行构建 | ✅ PICO Store 元数据已列 Space Pro（v2.0.22） |
| 无线码率上限 | 官方 600 Mbps（无线 H.264）/1000 Mbps（USB） | 官网未公布上限；要求 5 GHz AC/AX + 有线 PC | 可配置；Wiki 起点 30 Mbit CBR | 未在商店页公布；Valve 未给 Space Pro 专项数字 |
| 网络要求 | Wi-Fi 6E/7；官方页仅标 Wi-Fi 7 | PC 有线 + 5 GHz AC/AX；IT之家报道称 Mac 与头显需连同一专用 Wi-Fi 热点 | 5 GHz ax 160 MHz 最佳；PC 有线 | 同局域网；Steam Remote Play |

关键结论：**用户的 M5 Max Mac Studio 在这套生态里的最优定位是"三屏空间办公主机 + 显示输入源"，而不是 PCVR 游戏主机**。若要在 Space Pro 上玩 SteamVR 游戏，现实路径是：①一台 Windows 游戏 PC（有线 + 5/6 GHz AP）跑 PICO 互联/Steam Link/ALVR/VD；②云游戏/远程 Windows；③等待 ALVR 或 VD 官方适配 Space Pro（社区补丁与 Steam Link APK 侧载可提前试验）。Mac 侧的 PICO 互联与 VD Mac streamer 是**互补而非互斥**关系，但两者都可能创建虚拟显示/占用采集，同时运行需验证冲突；PICO 互联与 PDC 则确认互斥（本仓库已内置保护）。

### 五、官方 PICO 互联扩展坞：已知规格、工作模式与 4K60/4K90 条件

**已确认（官方/官方通稿）**：

- 扩展坞为**选配**配件，提供 **DP、HDMI、USB-C 三路视频输入，实体键一键切换**；定位是把电脑、游戏主机、支持视频输出的掌机画面转为头显内 **4K 空间大屏**；PICO 互联的 DP 直连（DP-PCVR）公测与该坞/转接方案相关【媒体通稿：[CNII](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)；官方：[PICO 互联页 DP 公测段](https://www.picoxr.com/cn/software/pico-connect)】。
- 头显计算盒暴露 `DP_IN0`/`DP_IN1` 专用接收通路（SensorTest 可见，支持 2880×1080 至 11520×2160 范围），这是面向官方坞的专有 Rx 管线；普通笔记本 USB-C/HDMI 扩展坞是 **Host Tx → Sink** 单向输出，反向插入不会出画面；第三方原生采集需 HDMI→USB-C UVC 采集卡（如 MS2130）【本仓库实测/硬件分析：[`../../PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md)】。
- 产品页给出 **DP 直连大屏游戏最高 4K 90 Hz** 的口径，原文并标注该模式“支持 P3 广色域、10-bit 屏幕色深及 HDR10”；同页写明扩展坞“支持 3 路输入：电脑接 DP，游戏主机接 HDMI，掌机接 USB-C”，按实体键切换画面，有线串流同时可为 PICO 主机充电（本仓库现场报告引用产品说明页；2026-12-04 复核原文）【官方：[Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro/)】。

**本机 12-04 现场三种切换档的观察**（详见 [`../../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../../MAC_THREE_DISPLAY_FIELD_REPORT.md)）：

| 档位/接线 | Mac 侧枚举 | 关键链路证据 | 结论 |
| --- | --- | --- | --- |
| Mac 内置 HDMI 2.1 → 坞 **HDMI 输入** | 1 块 3840×2160@29.999 Hz 物理屏（HDR 开，"看起来像 1920×1080"）+ 2 块 4K90 互联虚拟屏 | EDID 3 块 128B 校验通过；首选 4K30；CTA 4K 仅 VIC94/95（25/30）；最大 TMDS 340 MHz；SCDC 读取 TMDS 已锁定但 **FRL=0**；EDID 名称字符串为 `AORUS FO32U2P` | 坞 HDMI Rx 当前固件/EDID 画像停在 HDMI 1.4 级 4K30；Mac 端可选模式也只有 4K25/30（1440p60、1080p60/100/120 可用） |
| 坞实体键切到 **USB-C**（Mac 雷雳 5 → 坞 C 口，另一根 USB-C 线同时承载 PICO 互联） | 稳定后 **3 块 3840×2160@90 Hz PICO Streaming Display**（逻辑 1920×1080） | USB 协商 **10 Gb/s**；系统记录 DP 引脚预留但 **HPD 为低、活动通道 0、接收端 0**；Mac 未枚举到原生 DP 显示器 | 该 C 口当前工作在 **USB 数据/互联通道**，未协商 DP Alt Mode 视频输入；三块屏是互联虚拟屏而非坞视频输入 |
| 坞 **DP 输入**（已接一台 Windows，本次未选用） | 未测 Mac→DP 路径 | — | 待测：Mac 雷雳 → USB-C 转 DP 线 → 坞 DP 输入的 EDID 与 4K60/90 |

**4K60/4K90 的条件推断（技术上成立、但需 PICO 官方时序表或实测确认）**：

- **4K60**：标准 HDMI 路径要求链路至少 HDMI 2.0（TMDS 600 MHz/18 Gbps，8bit 4:4:4）或 HDMI 2.1 FRL；线材至少 Premium High Speed（18G 认证）；Sink（坞 HDMI Rx）EDID 必须公布 4K60 时序（CTA VIC 97 等）；源端 Mac 手动选择 4K60。当前坞 HDMI EDID 只给 340 MHz/FRL0，**在该固件下不满足**——换 Mac 设置或换线无法解决，需要坞固件/EDID 更新或改用 DP 输入。
- **4K90**：90 Hz 不是 HDMI 标准 CTA 时序（标准 4K 刷新率为 24/25/30/50/60/100/120 等），4K90 通常走**自定义时序/DP**（DP 可灵活协商）或厂商私有模式；官方"DP 直连最高 4K90"的口径强烈暗示 **4K90 由 DP 输入（或 USB-C DP Alt Mode）承载**，HDMI 输入更可能只到 4K60（甚至当前固件仅 4K30）。这与头显面板默认 90 Hz、PICO 互联虚拟屏 4K90 的刷新率体系一致。
- **HDR/色深**：4K60 10bit HDR 4:4:4 对 TMDS 带宽要求超过 18 Gbps，需要 FRL 或降为 4:2:2；Apple 规格页确认 M5 Max Mac Studio HDMI 口支持 VRR/HDR 且能输出 4K240，源端能力无问题【官方：[Mac Studio 规格](https://www.apple.com/mac-studio/specs/)】；瓶颈仍在坞 Rx 公布的能力。
- 官方线材推荐页目前只公开了"HDMI 转 Type-C 转接器 + 全功能/雷电 Type-C 线 + 供电"接主机/掌机的方案，并给出京东/淘宝/拼多多 HDMI 线购买链接，**没有给出坞各端口的认证线材清单与时序表**【官方：[线材页](https://www.picoxr.com/cn/software/pico-connect/wire)】。

### 六、macOS 外接 HDMI 卡在 30 Hz：技术解剖与解决办法

**带宽/时序对照表**（来源 [Wikipedia: HDMI](https://en.wikipedia.org/wiki/HDMI)，与现场 EDID 读数一一对应）：

| 档位 | 最大速率 | TMDS 时钟/FRL | 典型 4K 能力 | 对应线材认证 |
| --- | --- | --- | --- | --- |
| HDMI 1.4 | 10.2 Gbit/s（数据 8.16） | TMDS 340 MHz | 4K 24/25/30 Hz（VIC 93/94/95 等） | High Speed（Category 2，测试点 340 MHz，含 1080p60/4K30） |
| HDMI 2.0 | 18.0 Gbit/s（数据 14.4） | TMDS 600 MHz | 4K60 8bit 4:4:4（24 bit/px）；4K60 10bit 需 4:2:2 或更高 | Premium High Speed（18G，认证描述含 3840×2160@60） |
| HDMI 2.1 | 48.0 Gbit/s（数据 42） | FRL 4  lane ×12 Gbps（16b/18b） | 4K120、8K60；DSC 3:1 可到 8K120/10K100 | Ultra High Speed（48G，认证描述含 4K144+HDR） |
| HDMI 2.2 | 96 Gbit/s | FRL 更高速率 | 4K288 等 | Ultra96 |

**协商机制**：HDMI 源通过 Pin 19 HPD 检测连接，经 DDC（Pin 15/16，I²C/E-DDC）读取 Sink 的 E-EDID（含 CTA 时序块、HDMI VSDB 最大 TMDS 时钟、HDMI 2.1 HF-VSDB 的 FRL 能力、DisplayID 扩展）；macOS 显示模式列表是 **Mac 输出能力 ∩ EDID 时序 ∩ 链路/转接能力** 的交集。现场 EDID 中"最大 TMDS 340 MHz + FRL=0 + 4K 仅 VIC94/95"意味着 Mac 即使是 HDMI 2.1 口、插 48G 线，也只能与坞 HDMI Rx 协商到 4K30 TMDS 档——这是**接收端自报能力**决定的。EDID 名称出现 `AORUS FO32U2P`（技嘉 4K240 OLED 显示器型号）而时序块却残缺/保守，提示坞固件可能使用了固定/透传/未完整填充的 EDID（或多块 EDID 解析只覆盖部分块），值得向 PICO 反馈并在换固件后重读【本仓库实测；已列入给 PICO 的四条反馈之一】。

**Mac 机型端口差异（官方口径）**：

- Apple《从 Mac 连接到 HDMI》（2026-11-11 更新）把带 HDMI 的 Mac 分为：最高 4K30 的老机型（2012–2015 MacBook Pro、2012–2014 Mac mini、2013 Mac Pro）；最高 4K60（2022 及以后 Mac Studio、2018 及以后 Mac mini、2019 及以后 Mac Pro、2021 及以后 MacBook Pro）；最高 **8K60 / 4K240**（2023 及以后搭载 M4/M5/M6、M2 Pro、M3 Pro、M4 Pro/Max、M5 Pro/Max 的 MacBook Pro；2023 及以后 Mac Studio；2023 Mac Pro），且**最高分辨率/刷新率模式不支持转接器，必须显示器直连 Mac**；8K 需 48 Gbps Ultra High Speed 线（如 Belkin UltraHD）【官方：[Apple 108928](https://support.apple.com/zh-cn/108928)】。
- 用户的 **M5 Max Mac Studio** 另有专文（2026-09-23）：最多 5 台显示器；显示输出在**后置雷雳 5 与 HDMI**；**正面两个 USB-C 不支持外接显示器**；多屏配置中额外的 HDMI 屏最高 5K60；单/双屏可走 8K60/5K120/4K240【官方：[Apple 148405](https://support.apple.com/zh-cn/148405)】。Apple 规格页（2026-10-01 口径）进一步写明 HDMI 2.1、VRR/HDR、四个后置 TB5（120 Gb/s、DP 2.1）【官方：[Mac Studio specs](https://www.apple.com/mac-studio/specs/)】。
- 对本场景的含义：Mac 后置 HDMI 与后置 TB5 都是高带宽口；**不要把坞的视频输入接到 Mac 前侧 USB-C**（那两个口无显示输出能力，现场 USB-C 档的 10 Gb/s 数据协商也印证前/后 C 口角色需区分）；用 TB5 转 DP 线接坞 DP 输入是绕过受限 HDMI Rx 的最可能 4K60/90 路径。

**解决办法清单（按成本与有效性排序）**：

1. **先确认瓶颈层**：用 `spacepro mac display-check --json`（本仓库 CLI，读 CoreGraphics + system_profiler）记录当前模式与可选刷新率；有条件时解析 EDID 的 CTA/VSDB/HF-VSDB（本报告建议把 EDID 解析固化进 CLI，见点子）。区分"Mac 没列出 4K60"（EDID/链路问题）与"列出但选了 30"（设置/回落问题）。
2. **系统设置手动选模式**：系统设置 → 显示器 → 选中该屏 → 刷新率选 60 Hz（或更高）；按住 Option 点"检测显示器"；重新插拔/睡眠唤醒；更新 macOS 与坞固件【官方：[Apple 102501](https://support.apple.com/zh-cn/102501)】。
3. **换认证线材与端口**：4K60 用 Premium High Speed（18G）及以上、4K120/高刷用 Ultra High Speed（48G）；Mac 端优先后置 HDMI 直连或后置雷雳 5 → 认证 USB-C/DP 线；避免廉价转接器与集线器串接（Apple 明确最高模式不支持转接器；102501 建议 hub/dock 场景先直连 Mac 排查）。
4. **绕过坞 HDMI 输入**：改用坞 **DP 输入**（Mac 后置 TB5 → USB-C/Thunderbolt 转 DisplayPort 线 → 坞 DP），或验证坞 **USB-C 档是否可协商 DP Alt Mode**（现场该档只枚举到 USB 10G + 三虚拟屏、HPD 低，需换"全功能/雷电"线并在坞上切到对应模式后复测；PICO 线材页也强调"全功能或雷电协议 Type-C 线"）。
5. **EDID 工具层**：macOS 上可用 BetterDisplay（Pro）在 Apple Silicon 的"系统设置 → 显示器 → 显示器 EDID → Load Custom EDID"加载外部编辑器制作的 EDID 并 Apply Custom EDID；可临时改变 macOS 使用的 EDID（不写显示器固件），异常时"Reset Factory EDID"或 Shift 启动安全模式【工具文档：[BetterDisplay EDID](https://betterdisplay.pro/guide/faq/scaling/import-custom-edid/)】。**但对本案例无效的概率高**：若坞 HDMI Rx 硬件/固件本身不接受 4K60 时序，EDID 欺骗只改变 Mac 的选项，链路仍会黑屏/降速——BetterDisplay 指南自己强调全信号链必须支持。
6. **接受当前最佳组合**：在坞 HDMI 固件更新前，办公用"HDMI 物理 4K30 输入（看主机/外部画面）+ 两块 PICO 互联 4K90 虚拟屏"或"USB-C 档三块 4K90 虚拟屏"（现场已验证）；需要高刷外部输入时走 DP 档对照 Windows 已接线的 DP 路径。
7. **向厂商取证**：本仓库已向 PICO 客服提交四条问题（HDMI 各模式时序、USB-C DP Alt Mode 条件、三屏逐屏指标、停顿诊断），在官方时序表/固件发布前，所有 4K60/90 说法都应标注【待验证】。

### 七、虚拟屏数量上限与多屏工程含义

- **PICO 互联桌面模拟屏 = 3 上限**：官方文案"支持最多开启三个电脑桌面模拟屏"【官方：[PICO 互联](https://www.picoxr.com/cn/software/pico-connect)】；现场在三屏已分配后点"添加屏幕"，头显确认、Mac 收到新建 90 Hz 虚拟显示器请求，随后 SDK 记录"三个桌面已达分配上限"，约 2 秒后创建返回 **−1**；且重连后只重新申请其中两块，当前 UI 没有选择已分配桌面的入口【本仓库实测：[MAC_THREE_DISPLAY_FIELD_REPORT.md](https://github.com/Boulea7/pico-space-pro-kit)】。
- **VD Mac streamer** 的虚拟显示器通过 VR 内"Add monitor"添加，MIXED 报道明确 Quest 3 最多 3 个【媒体：[MIXED](https://mixed-news.com/en/virtual-desktop-1-34/)】；其 Mac 端不依赖第三方虚拟屏软件（1.34 重写后内置）。
- **macOS 显示上限**是另一维度：M5 Max Mac Studio 5 台、M5 Ultra 8 台；雷雳口集线器/菊花链每口最多 4 台但不增加总数；Apple 并提示缩放分辨率随系统资源变化【官方：[Apple 148405](https://support.apple.com/zh-cn/148405)】。PICO 虚拟屏在 macOS 中表现为 `PICO Streaming Display`（CoreGraphics 虚拟显示属性为真），三块均 3840×2160@90、逻辑 1920×1080。
- **工程含义**：三屏配额是会话级资源，CLI/产品应把"当前已分配屏数/订阅状态/第 4 屏拒绝"作为一等遥测（本仓库 `spacepro mac display-check --stream-status` 已对齐显示器清单与启停请求）；多屏验收必须逐屏播放独立动态标记并比对头显呈现，不能只看 Mac 编码器统计（现场就出现 SDK 只报告两路、第三路无样本的情况）。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| PICO Connect / PICO 互联官方页（Space Pro 20.6.7） | https://www.picoxr.com/cn/software/pico-connect | 页面版本 2026-12-02 | Win/Mac 双系统；最多 3 个桌面模拟屏；4K 虚拟屏；无线 600 Mbps/有线 1000 Mbps；单目 5K；DP 直连公测；macOS 包 20.6.7.6 universal |
| PICO Space Pro 规格页 | https://www.picoxr.com/cn/products/pico-space-pro/specs | 访问 2026-12-04 | Wi-Fi 6E/7、2×2 MIMO、2.4/5/6 GHz 三频（6 GHz 遵地区法规）；双 1.35" Micro-OLED 单眼 3840×3552、90 Hz；100W USB-C 充电 |
| PICO 互联线材推荐页 | https://www.picoxr.com/cn/software/pico-connect/wire | 访问 2026-12-04 | HDMI 转 Type-C 转接器接 Xbox/PS/电视盒方案；需供电 + 全功能/雷电 Type-C 线；推荐 HDMI 线电商链接；无坞时序表 |
| PICO Space Pro 产品页 | https://www.picoxr.com/cn/products/pico-space-pro/ | 访问 2026-12-04（当日复核） | DP 直连大屏最高 4K 90 Hz、P3 广色域/10-bit/HDR10；扩展坞三路映射（电脑接 DP、主机接 HDMI、掌机接 USB-C）、实体键切换、边有线串流边充电；产品与配件入口 |
| PICO Space Pro & PICO OS 6 FAQ（开发者） | https://developer.picoxr.com/zh/document/discover/faqs-for-project-swan-and-pico-os-6/ | 访问 2026-12-04 | JS 渲染未取到正文；i18n 载荷确认 PICO 4 Ultra 支持 Wi-Fi 7、PDC 有 Mac 版 |
| PICO Store：Steam Link（Valve） | https://store-global.picoxr.com/detail/1/7494362493653958711 | 版本 2.0.22 / 2026-07-29 | 支持平台字段含 PICO Space Pro、Pico 4 Ultra/4 Pro/4/Neo3 Link；39.5 MB；好评率 70%（30 评） |
| PICO Store：Virtual Desktop（app 3540） | https://store-global.picoxr.com/detail/1/3540 | 访问 2026-12-04（当日复核） | 页面内嵌商店全站设备模型载荷含 PICO Space Pro（B3220/is_swan，属商店设备目录、非 VD 专属兼容字段）；应用正文 JS 渲染未取到，支持状态待实测 |
| Apple 支持：从 Mac 连接到 HDMI（108928） | https://support.apple.com/zh-cn/108928 | 2026-11-11 | HDMI 机型四档（4K30/4K60/8K60+4K240）；2023+ Mac Studio 属最高档且须直连；8K 需 48G 线；转接器看规格 |
| Apple 支持：M5 Max Mac Studio 可连多少显示器（148405） | https://support.apple.com/zh-cn/148405 | 2026-09-23 | M5 Max 最多 5 屏；后置雷雳 5+HDMI；前侧 USB-C 不支持显示；单屏 8K60/5K120/4K240；额外 HDMI 屏最高 5K60 |
| Apple：Mac Studio 技术规格 | https://www.apple.com/mac-studio/specs/ | 口径 2026-10-01 | M5 Max/Ultra；HDMI 2.1 + VRR/HDR；4× 后置 TB5 120Gb/s/DP2.1；M5 Max 5 屏、M5 Ultra 8 屏；前双 USB-C 10Gb/s |
| Apple 支持：外接显示器黑屏或低分辨率（102501） | https://support.apple.com/zh-cn/102501 | 2026-04-09 | 线缆/转接器须支持目标分辨率刷新率；TB/USB-C 转接须符合 DP Alt Mode/TB3/4；hub 场景直连排查；Option 检测显示器；更新系统 |
| Wikipedia：HDMI | https://en.wikipedia.org/wiki/HDMI | 访问 2026-12-04 | HDMI 1.4 10.2G/340MHz→4K30；2.0 18G/600MHz→4K60；2.1 48G FRL→4K120/8K60+DSC；线材认证档位；HPD/E-DDC/EDID 协商 |
| BetterDisplay：导入自定义 EDID 指南 | https://betterdisplay.pro/guide/faq/scaling/import-custom-edid/ | 访问 2026-12-04 | Apple Silicon 加载自定义 EDID 流程（Pro 应用）；不编辑时序；全信号链必须支持时序含接收硬件；可重置恢复 |
| Virtual Desktop 官网 | https://www.vrdesktop.net/ | 版本 1.34.25（访问 2026-12-04） | macOS Catalina+ Streamer dmg/pkg 下载；PCVR 仅 Windows；FAQ 明言 Mac 不能玩 SteamVR；网络要求 5GHz AC/AX + 有线 PC；头显列表至 Pico 4 Ultra |
| MIXED：Virtual Desktop 1.34 大改 macOS | https://mixed-news.com/en/virtual-desktop-1-34/ | 2025-04-01 | 重写 macOS streamer；原生 Intel/Apple Silicon；10.15+；内置虚拟显示器；Quest3 三屏；Pico Motion Trackers；Godin 性能宣称 |
| IT之家（新浪转载）：VD 更新号称连 macOS 比 Vision Pro 流畅 | https://finance.sina.cn/tech/2025-04-06/detail-inesewqz5723977.d.html?fromtech=1 | 2025-04-06 | 自研 macOS 串流协议；UploadVR 实测 Quest3/Pico4 Ultra 经 VD 确实更流畅但分辨率更低；Mac 与头显需专用 Wi-Fi |
| ALVR GitHub README | https://github.com/alvr-org/ALVR | 提交活跃至 2026-12-03 | 客户端 Pico Neo3/4/4 Ultra（无 Space Pro）；服务器 Win/Linux，macOS ❌；需 SteamVR 与硬件编码 |
| ALVR Wiki：Information and Recommendations | https://github.com/alvr-org/ALVR/wiki/Information-and-Recommendations | 访问 2026-12-04 | PC 有线；5GHz/ax 160MHz；起点 100% 分辨率 + 30Mbit CBR；高码率增延迟；CAT5e+ 布线 |
| Road to VR：Valve 把 Steam Link 扩展到 PICO/HTC | https://roadtovr.com/valve-steam-link-apk-pico-htc-android-xr/ | 2025-09-26 | Steam Link 上 PICO Store/Viveport；支持 Pico 4 Ultra/4/4 Pro/Neo3/Neo3 Link；将出 APK 支持未认证头显 |
| Road to VR：Space Pro 海外发售与规格 | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ | 2026-12-02 | 完整规格表（Wi-Fi 6E/7 三频、双 3840×3552@90、¥15999/17499、企业 ¥25000）；海外 2027、定价或超 $2000 |
| Road to VR：Pico 4 Ultra 发布规格 | https://roadtovr.com/pico-4-ultra-quest-3s-release-europe-asia/ | 2024-09-04 | Pico 4 Ultra 规格含 Wi-Fi 7（802.11 a/b/g/n/ac/ax/be）、XR2 Gen2、12GB |
| 人民邮电报/中国信息产业网：PICO 发布 Space Pro 通稿 | https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html | 2026-12-03 | 选配 PICO 互联扩展坞支持 DP/HDMI/USB-C 三路输入一键切换、4K 空间大屏；PICO 互联实现 Windows/Mac 无线串流；900+ 一体机应用 |
| 国家无线电办公室：802.11be 设备型号核准技术要求（国无办〔2023〕9号） | https://wap.miit.gov.cn/jgsj/wgj/wjfb/art/2023/art_4dd2b029e32e459e84c4a8e8fd5aa809.html | 2023-11 | Wi-Fi 7 核准依据；援引 2400/5100/5800 MHz 频段管理（工信部无〔2021〕129号），大陆 WLAN 未含 6 GHz |
| arXiv:2407.05802 — MLO for XR Streaming | https://arxiv.org/html/2407.05802 | 2024-07-08 | ALVR 真实 H.264 traces；100Mbps/90fps 模型；WFA 5ms/10ms 延迟目标；Wi-Fi 7 MLO 容量仿真（5GHz） |
| arXiv:2601.16950 — Realistic HEVC VR over Wi-Fi | https://arxiv.org/abs/2601.16950 | 2026-01-23 | 真实 HEVC 4K 片源 12/86.6Mbps；60Mbps→VMAF≈90；FLR≤1%/VF-RTT≤33ms；100Mbps 三用户达标四用户饱和；丢包放大 |
| arXiv:2407.15614 — NeSt-VR 自适应码率 | https://arxiv.org/abs/2407.15614 | 2024-07/09 v3 | 基于 ALVR 的 Wi-Fi VR 自适应码率实验与网络指标 |
| GitHub：George-Bai-VDS/pico-space-pro-vrcft | https://github.com/George-Bai-VDS/pico-space-pro-vrcft | 2026-12-02 | Space Pro + PICO Connect + SteamVR + VRCFT 兼容补丁；VRCFT Compatibility Mode（protocol=2） |
| B 站：PICO Space Pro 串流（免费老婆） | https://www.bilibili.com/video/BV1Lc19z3Eh1 | 2026-12-02 | 84 秒专门串流视频（2718 播放）；无字幕，内容数字未核验 |
| B 站：老邓玩数码 Space Pro 首发评测（含 DP 直连/串流生态章节） | https://www.bilibili.com/video/BV1xj16zXEwx | 2026-12-02 | 1090 秒；章节"游戏：串流生态"663–927s、"硬件：佩戴显示"64–329s |
| B 站：皮卡丘Lv10 Quest Pro vs Space Pro VR 办公对比 | https://www.bilibili.com/video/BV1H1kCzSES6 | 2026-12-03 | 883 秒；7000 小时 VR 办公用户的首售版对比 |
| B 站：PICO Space Pro 新品发布会回放（官方，UP：PICO-VR官方） | https://www.bilibili.com/video/BV1d9krzvEfB | 发布会 2026-12-02；回放视频上传 2026-12-03 | 5646 秒（约 94 分钟）；600 Mbps 无线 H.264 口径位于约 1:07:54（`?t=4074`，时间点据本仓库现场记录，视频无公开字幕） |
| B 站：极客湾 Space Pro 上手 | https://www.bilibili.com/video/BV1KJkvzvEfP | 2026-12-02 | 592 秒；首测上手（仓库已有摘要） |
| 本仓库：Mac 三屏桌面现场记录 | https://github.com/Boulea7/pico-space-pro-kit （`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`） | 2026-12-04 | HDMI 4K30 EDID（340MHz/FRL0/VIC94-95）；USB-C 三 4K90 虚拟屏；Wi-Fi MLO 协商速率；三屏配额 −1；编码器遥测；复测清单 |
| 本仓库：无线与网络总览 | https://github.com/Boulea7/pico-space-pro-kit （`docs/WIRELESS_AND_NETWORKING.md`） | 2026-12-04 | 官方规格汇总；`spacepro wireless status` 结构化 MLO 指标；OBS 4K FLV；四层无线持久化 |
| 本仓库：Mac 显示检查命令说明 | https://github.com/Boulea7/pico-space-pro-kit （`docs/MAC_DISPLAY_CHECK.md`） | 2026-12-04 | `spacepro mac display-check [--stream-status]` 输出语义与三屏编码区间观测 |
| Hacker News Algolia API（PICO Space Pro 检索） | https://hn.algolia.com/api/v1/search?query=PICO%20Space%20Pro | 检索 2026-12-04 | HN 尚无 Space Pro 发布专题讨论；仅 2026-09 一条评论提及 Project Swan 规格 |

---

## 可落地的点子（按价值排序）

### 1. 【最高价值】`spacepro stream-bench`：串流码率/延迟/三屏验收一体化工具（S–M）

**做法**：在 pico-space-pro-kit CLI 新增只读诊断子命令，分三阶段：
- **网络基线**：Mac（有线以太网）与头显之间跑受控 UDP/TCP 负载（内置轻量 iperf3 兼容客户端或自写 Go 打流），按 100/300/600/1000 Mbps 阶梯各持续 30–60 秒，记录接收端有效吞吐、丢包、抖动、乱序；同时通过 ADB 读 `dumpsys wifi` 的 MLO 分链频率/信道/协商速率与 RSSI，输出"协商 PHY → 有效吞吐 → 串流码率"三层对照。
- **链路对齐**：复用 `display-check --stream-status` 的日志尾部解析，采集每路 `PICO Streaming Display` 的编码帧/码率/主动丢帧；头显侧通过 ADB 读 SurfaceFlinger/RemoteDisplay 呈现周期与可用帧时间戳（现场已确认合成器返回 11,111,111 ns≈90 Hz），对每屏独立动态计数卡（已有 [`examples/display-cadence/index.html`](../../examples/display-cadence/index.html)）做源帧号 vs 呈现帧号对齐，定位停顿发生在编码/传输/解码/呈现哪一段。
- **报告生成**：一条命令产出脱敏 Markdown/JSON 验收报告（环境、版本、接线、EDID、Wi-Fi、三屏指标、结论），可直接作为 PICO 工单证据、比赛数据附件和社区内容。

**所需能力**：Go（仓库已有 CLI 与交叉编译经验）、ADB 只读探针、macOS CoreGraphics/system_profiler 解析、UDP 打流与统计、时间戳对齐方法；全部只读，不碰锁机边界。**为什么值钱**：官方时序表与 600 Mbps 实测双空白，工具+首份数据就是生态级资产，且直接服务 2026-12-19 截止的 PICO Space Program（作品需在 Vibe Lab 发布真实信息，数据报告可作为作品的技术亮点）。

### 2. `spacepro mac hdmi-edid`：EDID/链路档位自动判定与接线建议（S）

**做法**：解析 Mac 读到的显示器 EDID（可从 `system_profiler SPDisplaysDataType` 与 IOKit/`ioreg` 取 EDID 数据），解码基础块 + CTA-861 扩展（VIC 时序表）+ HDMI VSDB（最大 TMDS 时钟）+ HDMI 2.1 HF-VSDB（FRL 速率/DSC）+ DisplayID，自动判定当前链路属于 HDMI 1.4（≤340 MHz/4K30）、2.0（600 MHz/4K60）还是 2.1 FRL（48G/4K120+）档，并结合 Mac 机型（M5 Max Mac Studio 的 HDMI 2.1/TB5 能力表）输出"瓶颈在源/线/转接/接收端"的结论与具体换线/换口/换输入源建议。把本次 `AORUS FO32U2P` EDID 异常画像做成回归夹具（fixture）。

**所需能力**：EDID/CTA 二进制解析（Go 或 Python 库）、macOS IOKit 读取、HDMI 规范知识（本报告带宽表可直接落成判定规则）。**价值**：把本次人工排查固化为可复用命令，所有买了官坞/Mac 的用户都能用；可作为仓库 README 的"30 秒定位 4K30"入口。

### 3. 串流方案交互式选型向导 + 公开对比矩阵页（S）

**做法**：在仓库 docs 或一个静态 Web 小工具中做决策树：主机是 Mac 还是 Windows？要桌面三屏还是 SteamVR 游戏？有线 USB 还是无线？头显是 Space Pro 还是 Pico 4 Ultra？→ 推荐 PICO 互联 / Steam Link / VD / ALVR / 官方坞 / MS2130 采集卡组合，并列出版本、上限、互斥关系与验收命令。数据全部来自本报告来源表，标注取证日期与"待验证"项；可做成可提交 PR 的社区维护矩阵。

**所需能力**：静态站点（或 Markdown + 简单 JS）、持续跟踪四个软件的版本与 Space Pro 适配状态（可加 GitHub Release/RSS 检查脚本）。

### 4. "Space Pro 串流工作站"比赛作品与实测内容包（M）

**做法**：以"全球最强 PICO Space Pro 使用者"人设产出一套可复现实验：①同一 Mac Studio 三屏 4K90 办公 + 官坞 HDMI/DP 输入对照；②5 GHz 大陆合规环境 vs（如有条件）境外 6 GHz 环境的 600 Mbps 阶梯测试；③PICO 互联 vs Steam Link（已官方支持 Space Pro）的同画面延迟/码率对比；④把 `stream-bench` 报告做成作品内的"网络体检"空间面板。参赛 PICO Space Program 中国区（12-19 截止）与海外 Devpost 赛区（2027-02-01），并把数据剪成 B 站/YouTube 视频（用本报告列出的视频标签与章节策略）。

**所需能力**：测试执行（需用户配合头显操作窗口，遵守看板"设备只读/操作需确认"约定）、视频剪辑、数据可视化、比赛作品打包（Vibe Lab/GitHub+Commit ID 云打包通道）。

### 5. 三屏空间办公体验产品化：跨屏 cadence 与布局引擎（M）

**做法**：把 [`examples/display-cadence/index.html`](../../examples/display-cadence/index.html) 的动态计数卡升级为"空间多屏验收/演示套件"：三个独立窗口可指定屏、自带帧号/时间戳/卡顿标记、支持任意 URL 嵌入；进一步做一个 PICO 内/ Mac 端的"三屏布局预设"工具（主屏居中、虚拟一左、虚拟二右，对齐 Mac 排列与键鼠跨屏方向），并把 GazeDrop 的 gaze-lock 投递、NetSight 的设备雷达窗口纳入三屏布局。可作为独立免费工具上架 PICO Store/Vibe Lab 引流。

**所需能力**：Web 前端（已有 HTML 基础）、CoreGraphics 屏幕枚举、PICO 互联虚拟屏行为理解、UX 评审（多屏信息密度/晕动/焦点）。

### 6. 第三方串流适配跟踪与社区补丁协作（S–M）

**做法**：建立 `stream-compat-watch`：定期检查 alvr-org/ALVR（Space Pro 客户端 issue/PR、release）、Virtual Desktop（官网支持列表与 PICO Store 3540 状态）、Steam Link（PICO Store 版本与 Space Pro 实测反馈）、`George-Bai-VDS/pico-space-pro-vrcft` 等社区补丁；在仓库 docs 维护"Space Pro 串流兼容性看板"，并可向 ALVR 提交 Space Pro（B3110/B3220、Android 16、SM8850P）客户端构建/测试反馈。试验 Steam Link APK 侧载与 ALVR Pico 客户端在 Space Pro 上的兼容性（只读安装测试需用户授权窗口）。

**所需能力**：GitHub API/gh、ADB 安装与日志、Android 兼容性分析；注意不与 PICO Connect/PDC 同时占用串流句柄。

### 7. 网络调优一键脚本与分地区合规手册（S）

**做法**：把 WIRELESS_AND_NETWORKING 中的四层持久化与 Wi-Fi 诊断扩展为 `spacepro network tune`：检查 AP 频段/信道/带宽/MLO/DFS/双频合一（通过 Mac 侧 `system_profiler`/Wi-Fi 信息与头显 dumpsys 交叉）、给出锁定非 DFS 信道/独立 5G/6G SSID/关闭 AWDL 干扰的操作清单；产出中国大陆 vs 海外 6 GHz 合规对照（引用 MIIT 文件与当地法规）。

**所需能力**：macOS 网络命令、Android Wi-Fi 只读探针、文档调研。

### 8. 串流遥测时间线可视化（M，可作比赛/开源作品）

**做法**：做一个本地 Web 时间线，把 EDID 重锁事件、Mac 三路编码回调（帧/码率/丢帧）、Wi-Fi MLO 样本、头显呈现时间戳、用户手动卡顿标记对齐到同一毫秒轴，支持回放与区间导出。这正是现场"1–2 秒停顿定位"缺失的工具，也是 UI/UX 评审的好载体（深色、空间感、可读字体）。

**所需能力**：Go 日志解析 + 静态前端（或本地 Web 服务）、时间戳对齐、可视化（可复用 dataviz 规范）。

### 9. 外部视频输入工作流产品化：官坞 vs MS2130 vs OBS 4K FLV 决策器（S）

**做法**：把已验证的三条外部画面路径（官坞 DP/HDMI/USB-C 原生输入、MS2130 UVC 采集卡、PicoCast 4K HTTP-FLV→OBS）做成对比脚本与一键配置：HDCP 关闭检查、插拔顺序、USB-C 旋转重插、OBS 本地网络权限、OBS 33.0.3 两个崩溃 bug 规避、会议共享窗口清晰度设置。面向"用 Space Pro 当客厅大屏/直播监看/会议副屏"的用户。

**所需能力**：Shell/文档、OBS websocket 知识、硬件接线实测。

### 10. 空间小游戏的"多屏/外接输入"玩法创新（L，长期）

**做法**：利用三虚拟屏 + 坞三路输入做差异化玩法：例如 Neon Coaster 的"三屏轨道仪表"（速度/地图/队列分屏）、空间小游戏支持把 Switch/PS5 画面经坞接入作为"游戏内电视"（玩家在 MR 房间里一边玩原生空间游戏一边看主机画面），或做"跨三屏接力"的派对小游戏。参赛与商店上架双目标。

**所需能力**：Unity/WebXR、PICO Spatial SDK、多窗口/多屏 API、与串流/采集路径的联调。

---

## 对现有项目的启示

- **pico-space-pro-kit CLI**：①`spacepro mac display-check` 已覆盖模式/可选率/流状态，下一步应补 **EDID 深度解码与链路档位判定**（点子 2）和 **`stream-bench` 打流+逐屏对齐**（点子 1），这两个命令直接把本报告的证据缺口变成仓库能力；②`spacepro wireless status` 的 MLO 结构化字段应与打流吞吐结果联动，新增"协商速率 vs 有效吞吐"对照输出；③所有新命令坚持只读、脱敏（不输出 SSID/IP/序列号）、`--json` + `--dry-run` 约定；④文档侧把本报告与 [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](../../MAC_THREE_DISPLAY_FIELD_REPORT.md) 互链，并在 PICO Connect/Steam Link/VD/ALVR 版本更新时维护兼容矩阵；⑤注意看板分工：头显正被用户三屏使用，设备操作类验证只做只读查询，安装/切换类操作需与用户确认窗口。
- **GazeDrop**：三屏环境下"隔空投递"需要知道目标窗口在哪块屏、 gaze 落点对应哪个 `PICO Streaming Display`；可把 `display-check` 的屏幕排列/逻辑尺寸作为投递坐标映射基础；GazeLock 的空间窗口也可直接消费串流画面或 NetSight 的视频窗口。
- **HoloVoice**：串流会话重建会触发 macOS 音频路由副作用（pitfalls 已记录麦克风/音频问题），HoloVoice 的离线字幕在多屏办公场景可作为"会议字幕第二屏"；但要避免与 PICO Connect 音频路由争抢，建议字幕走头显本地渲染而非改系统音频。
- **NetSight**：网络雷达应增加 Wi-Fi 链路维度（频段/信道/MLO 链路/协商速率/AP 能力如 6 GHz、160 MHz）与串流质量事件的关联视图；发现同网段 PICO/Steam Link/ALVR 服务（mDNS/UDP 端口）可做成"串流设备雷达"。
- **Neon Coaster**：90 fps 目标与 PICO 面板刷新率一致；PCVR 串流版本应把码率/编码配置（H.265、DFR）纳入性能回归，用 `stream-bench` 在固定网络条件下验收帧率与卡顿；WebXR 版本则关注三屏/多窗口下的渲染负载。
- **Persona / Buffin / OpenLark 客户端**：Mac 三屏办公是这些客户端的天然舞台——OpenLark 只读数据（消息/文档/日历）可布局到独立虚拟屏，Persona/Buffin 的空间界面与飞书窗口共存；需验证 macOS 本地网络权限、PICO 虚拟屏上的窗口捕获与缩放（4K 模式"看起来像 1080p"的逻辑分辨率对 UI 字号的影响）。
- **空间小游戏**：三屏配额与 4K90 虚拟屏为"多屏玩法"提供了硬件基础；外部坞输入让"主机画面 + 空间游戏"混合玩法成为可能；比赛作品应优先选择能在 12-19 截止前用 Vibe Lab 云打包交付、且不依赖未公开坞时序的方案（三屏 WebXR/Unity 比坞 HDMI 调通更可控）。

---

## 待验证

1. **官方扩展坞每端口时序表**：DP/HDMI/USB-C 各自支持的 4K 刷新率（60/90/120）、色深（8/10bit）、HDR（HDR10/Dolby Vision）、FRL/DSC 条件、所需线材与固件版本；PICO 客服工单（本仓库已提交四条反馈）回复后更新本报告。
2. **HDMI 输入 4K30 的根因**：是坞固件固定 EDID（`AORUS FO32U2P` 名称来源）、HDMI Rx 硬件仅 1.4 档，还是当前固件模式问题；换线/换 Mac 端口/坞固件升级后重读 EDID（`spacepro mac display-check` + EDID 解析）。
3. **USB-C 档 DP Alt Mode**：何种线材/固件/模式下坞 C 口协商原生 DP 视频（现场 HPD 低、通道 0），能否实现"物理 4K60/90 输入 + 三互联虚拟屏"并存；USB 数据 10 Gb/s 与 DP 视频是否互斥/共享引脚。
4. **600 Mbps 持续吞吐与端到端延迟**：5 GHz ch44（大陆合规）与境外 6 GHz/160 MHz/MLO 环境下，Mac 有线→头显的受控负载实测；PICO 互联 PCVR 实际码率/延迟统计与 600 Mbps 上限的达成条件；三屏各自接收/呈现帧率与 1–2 秒停顿的对时定位。
5. **PICO 互联 Mac 版能力边界**：20.6.7 更新日志中"支持 PICOXR 运行时"是否适用于 macOS、Mac 版是否隐藏任何 PCVR/OpenXR 运行时能力；Mac 版与 VD Mac streamer 同时运行的冲突情况。
6. **第三方适配 Space Pro 进度**：Virtual Desktop 官网列表未含 Space Pro 但 PICO Store 模型载荷已含——实际安装/串流测试；ALVR 官方客户端何时支持 B3110/B3220（可关注 [alvr-org/ALVR issues](https://github.com/alvr-org/ALVR/issues) 与 release）；Steam Link v2.0.22 在 Space Pro 上的实际码率/延迟/兼容性与 PICO 互联对比；Steam Link APK 侧载到未认证环境的可行性。
7. **型号代码差异**：本仓库真机探针为 `B3110`（代号 swan），PICO Store 设备模型返回 `B3220`（is_swan:true）；二者是零售/企业/地区 SKU 还是商店设备号映射，需官方资料或 `getprop` 交叉确认（报告中不据此下结论）。
8. **中国大陆 6 GHz 政策**：国无办〔2023〕9 号之后是否有 6 GHz WLAN 频段开放/试点的新文件；国行 Space Pro/AP 未来固件是否解锁 6 GHz。
9. **未系统取证的社区一手内容**：Reddit（r/PicoXR、r/VirtualDesktop、r/ALVR）在本次调研中对本机 IP 返回拦截页、WebFetch 无法访问；B 站相关视频无字幕且评论 API 风控（412/-403）；知乎/贴吧/什么值得买/`bbs.picoxr.com`（React 壳）未取到正文。建议后续用 `ego-browser` 无头实例或已登录浏览器人工补充"Space Pro 串流实测"帖与视频内数字，并可用 `uvx yt-dlp` 对有字幕视频补抓字幕。
10. **学术结论的外推限制**：两篇 arXiv 均为仿真/流量模型（一篇仅 5 GHz、未含 MLO；一篇 Wi-Fi 7 基线未含 MLO），其码率/延迟阈值用于工程预算参考，不能替代 Space Pro + 具体 AP 的真机测量。
