# 线材与拓展坞一页纸：接 Mac/PC 最少要什么线

> 核实日期：2026-12-05。面向 PICO Space Pro（含官方 PICO 互联扩展坞）与普通 Mac/Windows 电脑外接显示场景。
> 来源标记：`[坞]` [DOCK_AND_DISPLAY_GUIDE.md](../DOCK_AND_DISPLAY_GUIDE.md)；`[场]` [MAC_THREE_DISPLAY_FIELD_REPORT.md](../MAC_THREE_DISPLAY_FIELD_REPORT.md)；`[查]` [MAC_DISPLAY_CHECK.md](../MAC_DISPLAY_CHECK.md)；`[坑]` [PITFALLS_AND_HARDWARE_BUGS.md](../PITFALLS_AND_HARDWARE_BUGS.md)；`[线]` [WIRED_VS_WIRELESS_PARITY.md](../WIRED_VS_WIRELESS_PARITY.md)；`[控]` [CONTROLLERS_AND_TRACKERS.md](../CONTROLLERS_AND_TRACKERS.md)；`[实]` [official/LAUNCH_PUBLIC_FACTS.md](../official/LAUNCH_PUBLIC_FACTS.md)；网页链接见文末。
> 仓库实测来自 2026-12-04 同一套现场接线（Mac Studio + 官方坞）。价格为 2026-12-05 常见电商经验区间，随活动与长度波动，下单以商品页标注为准。

## 1. 先给结论

**最少要求（按你要的画面路径）**

| 你要什么 | 最少线材/设备 | 硬指标 | 来源 |
| --- | --- | --- | --- |
| PICO 互联三屏办公（电脑桌面进头显，最多 3 块虚拟屏） | 1 根**全功能 USB-C 数据线**（C-to-C 或雷电线），插电脑 USB-C/雷雳口 | 必须有数据引脚；实测 USB 协商 10 Gb/s 时三块 3840×2160@90 虚拟屏稳定 | [场][坞] |
| 电脑原生 4K60/90 画面经官方坞进头显（路径 A） | 首选 **DP 1.4 线**接显卡 DP IN；Mac 无 DP 口，用**雷雳/USB-C 转 DP 视频线**（支持 DP Alt Mode） | 官方坞三路输入最高 4K90、P3 广色域、10-bit、HDR10；DP 路径是原生高刷首选对照 | [坞][实] |
| 电脑/主机走 HDMI 进坞 | HDMI 线：4K60 至少 HDMI 2.0，4K120 需 HDMI 2.1 | 本机 Mac→官坞 HDMI 实测只枚举 4K25/30（EDID 呈 HDMI 1.4 画像：TMDS 上限 340 MHz、FRL=0），当前接线选不到 4K60 | [场][坞] |
| Steam Deck/掌机/支持视频输出的手机 | **全功能 C-to-C 线**（支持 DP Alt）接坞 USB-C IN；官方要求头显与转接器之间用全功能或雷电 C 线 | 官方定位掌机走 USB-C 输入；官方线材页只给线材类型与购买渠道，无型号价格 | [实][官] |
| 给坞/计算盒供电 | USB-C PD 充电器接坞 PD 口 | PICO 计算盒充电最高 100 W（PD 3.1/QC4.0/BC1.2），标配 65 W，约 2 小时充满；低电量可能静默降刷 | [坞][坑] |
| 买官方坞本身 | PICO 互联扩展坞 | 官方公布预计 2027 年初发货；截至 2026-12-05 价格、接口版本、供电功率未公布 | [坞][实] |

**推荐型号与价格区间（人民币）**

| 品类 | 推荐规格/型号 | 参考价区间 | 来源 |
| --- | --- | --- | --- |
| 全功能 C-to-C 数据线（日常主力） | 带 E-Marker：10 Gbps + 4K60 + PD 100/240 W；如绿联 L701（10 Gbps、4K60、PD 240W） | 1 m 约 ¥30–80；2 m 约 ¥60–120 | [官] 绿联 L701 |
| 雷电 4 / USB4 线（高带宽/8K/双屏） | Intel 认证 40 Gbps；如绿联 US501（40 Gbps、单 8K60/双 4K60、PD 100 W，0.8 m 满速）、贝尔金 Thunderbolt 4 Cable（P-INZ002，100 W、8K） | 0.8 m 约 ¥100–250；品牌长线约 ¥200–350 | [官] 绿联 US501、Belkin |
| USB-C/雷雳 → DP 视频线（Mac 接坞 DP IN 关键线） | DP Alt + DP 1.4（HBR3，支持 DSC），1.5–2 m；绿联/毕亚兹/山泽/Cable Matters | 约 ¥40–120 | [坞] |
| DP 1.4 线（Windows 显卡接坞） | DP 1.4 认证，1.5–2 m；绿联/山泽/毕亚兹 | 约 ¥25–70（8K 款 ¥50–120） | [坞] |
| HDMI 线 | 4K60 选 HDMI 2.0；4K120/HDR 高色深选 HDMI 2.1；绿联/山泽/开博尔/贝尔金 | HDMI 2.0 1–2 m 约 ¥20–60；HDMI 2.1 2 m 约 ¥40–150 | [场] |
| 普通 USB-C 扩展坞（给电脑扩屏，不能反接 PICO 输入） | 入门 7 合 1：HDMI 4K60 + USB3 + PD 100 W 直通（绿联/Anker/毕亚兹）；中端双 HDMI/DP 4K60 + 10 Gbps | 入门约 ¥150–350；中端约 ¥400–900 | [坑] |
| 雷电 4 坞（三物理屏/高刷/笔记本供电） | 双 4K60 或单 8K、96 W+ PD、菊花链：绿联雷电 4 坞、Anker 777、贝尔金 TB4 Dock Pro、CalDigit TS4 | 绿联/Anker 约 ¥800–1800；贝尔金/CalDigit 约 ¥1800–2600 | [坞][坑] |

**别踩的坑（这些线/接法直接导致 30 Hz 或无信号）**

1. **纯充电线当数据线**：无数据引脚的 C 线只能供电，PICO 互联不识别、虚拟屏不出现；买线认准「全功能 / 10 Gbps / USB 3.x」。[坞][坑]
2. **C 口不等于 DP 视频**：不支持 DP Alt Mode 的线/口没有视频。现场官坞切 USB-C 档实测是 USB 10 Gb/s + 三块虚拟屏，Mac 侧无 EDID、HPD 低、DP 活动通道 0，原生 DP 未协商。[场]
3. **HDMI 锁 4K30**：现场 HDMI 档 EDID 只给 4K25/30（TMDS 340 MHz 即 HDMI 1.4 上限，FRL=0）。先在源端确认能选 4K60；选不到就换 HDMI 2.0/2.1 线、换口、升级坞固件后重读 EDID，或改走 DP IN。[场][坞]
4. **线太长/太劣质**：被动线超长或差分对缩水时高带宽协商失败，表现为回退 30 Hz、黑屏、闪屏、反复重连。保守选 1–2 m；3 m 以上选认证长线或主动/光纤线。坞到 PC 的数据线尽量短以降延迟；坞到计算盒专用线社区口径可 1–3 m。[坞][坑]
5. **普通笔记本扩展坞不能反向当 PICO 视频输入**：这类坞芯片是 DP Alt 发送端（电脑→显示器，方向单向），把 Mac/PS5 的 HDMI 反插进去永远无画面。要原生输入用官方 PICO 互联扩展坞；第三方免驱用 HDMI→USB-C UVC 采集卡（MS2130 等）。[坑]
6. **版本不够撑不起高刷**：4K60 10-bit/HDR 至少 HDMI 2.0（TMDS 600 MHz）或 DP 1.2；4K90/4K120 高色深要 HDMI 2.1（FRL）或 DP 1.4 + DSC。线、电脑口、坞接收端三者都要够。[场][坞]
7. **USB-C 的 DP 通道与 USB 数据共享**：进入 DP Alt 后部分 lane 改作视频，mux 异常时 USB 可能回落 2.0 `480M`；平价线若卡在 480M，把 C 插头旋转 180° 重插常恢复 `5000M`。[坑][坞]
8. **HDCP 黑屏**：PS5 经 HDMI/采集卡接出时先在主机设置检查并关闭 HDCP；受保护流媒体在 UVC 采集卡上必黑屏；Switch 黑屏可把分辨率手动锁 1080p 对照。[坑][坞]
9. **PD 供电坑**：廉价 PD 坞不支持 PD 3.0 Fast Role Swap，插拔墙电瞬间 VBUS 掉电几十毫秒会导致 USB 复位、黑屏、硬盘脏卸载；笔记本用坞供电，PD 直通瓦数要 ≥ 原装适配器（常见 65/96/140 W）。计算盒长期满电高温浮充有鼓包风险，建议电量在 50%–80% 区间循环。[坑]
10. **切输入后别急**：按坞实体键切换后源端重新枚举需几十秒到数分钟（现场 HDMI→USB-C 约 2–4 分钟才稳定，期间空列表、临时 1080p 屏属正常过渡）；不要连续按键或拔线。[场][坞]

## 2. 两条画面路径先分清

| | 路径 A：坞的外部视频输入 | 路径 B：PICO 互联虚拟屏 |
| --- | --- | --- |
| 走向 | 电脑/主机视频 → 坞 DP/HDMI/C 输入 → 专用有线管线 → 头显 | 电脑桌面 → PICO 互联编码（H.265/H.264）→ USB 或 Wi-Fi → 头显 |
| 要什么线 | DP1.4 / HDMI 2.0+ / 全功能 C（DP Alt）视频线 | 一根全功能 USB-C 数据线（实测协商 10 Gb/s） |
| 能力 | 官方最高 4K90、P3、10-bit、HDR10；本机 HDMI 档实测 4K30 封顶，DP 与 C 原生视频待实测 | 最多 3 块虚拟桌面，实测 3×3840×2160@90；有线码率官方口径最高 1000 Mbps |
| 适合 | PS5/Switch/掌机/相机、DP-PCVR、原生高刷大屏 | Mac/PC 三屏办公、键鼠跨屏、多窗口 |

来源：[坞] 第 0、3 节；[场]；[实] §5。两条路径可同时存在（现场 Mac 一根 HDMI 走 A、一根雷雳 C 线走 B）。

## 3. 拓展坞与 4K60/三屏注意事项

- **4K60 达成四条件**：源端能选 4K60 ＋ 线版本达标 ＋ 坞对应输入口支持 ＋ EDID/固件列出 60 Hz，缺一就回退 30 Hz。本机已证 HDMI 档在当前接线/固件下不满足；**Mac 雷雳 → C 转 DP 线 → 坞 DP IN 是验证原生 4K60/90 的首选关键行**（仓内验收矩阵 B5/B9 待实测）。[坞][场]
- **PICO「三屏」是虚拟屏配额**：PICO 互联最多分配 3 个电脑桌面；已满 3 块时再点「添加屏幕」申请第 4 块会失败（约 2 秒返回 -1）；重连后可能只恢复其中两块。验收要确认三路订阅都在、头显内三块都持续更新。[场][查]
- **普通电脑坞的物理三屏有芯片限制**：部分 Apple Silicon 笔记本经单个 USB-C 坞只支持 1–2 台外接显示器；要三物理屏选雷电 4 坞（双 DP/HDMI、菊花链）或 DisplayLink 方案。Mac Studio 外接显示走背面雷雳 5 或 HDMI，前侧 C 口主要接数据设备（Apple 说明）。PICO 三虚拟屏不占电脑物理显示器配额。[坞]
- **方向与散热**：只有官方 PICO 互联扩展坞内含视频接收 Rx 与 `DP_IN0/DP_IN1` 专用管线；坞和计算盒都有主动散热，两侧风口勿遮挡、勿塞密闭包长时间满载，否则高温降频甚至关机。[坑][坞]
- **手柄/追踪器线材**：Space Controller 用 AA 电池；Motion Tracker 内置 220 mAh 锂电池、USB-C 充电，普通 USB-C 充电线即可，不要求全功能或高功率。[控]

## 4. 接上后的检查方法（约 5 分钟，全部只读）

1. **接线顺序**：先接 PD 供电 → 源到坞的视频线 → 电脑到坞的数据 C 线（走 PICO 互联时）→ 坞到计算盒专用线 → 开机；切输入只按一次实体键，等 2–4 分钟。[坞]
2. **Mac 查模式**：终端跑 `spacepro mac display-check --json`，看每块屏像素、逻辑尺寸、当前 Hz 和同像素可选率（4K 下只有 25/30 就是被锁 30 Hz）；加 `--stream-status --json` 核对三块虚拟屏的编码订阅是否都在。[查][场]
3. **查链路/EDID**：`system_profiler SPDisplaysDataType` 看 EDID、TMDS 时钟、FRL、DP 速率与 lane；读到 TMDS 340 MHz/FRL=0 即 HDMI 1.4 画像。[场][坞]
4. **查 USB 协商**：macOS 系统报告 → USB 看链路速率（10 Gb/s / 5 Gb/s / 480 M）；用 MS2130 采集卡时跑 `spacepro gaming uvc-check`，`5000M YUY2` 才是 USB3，`480M MJPEG` 是掉速。[坑][线]
5. **Windows**：设置 → 系统 → 显示核对分辨率/刷新率/HDR；`dxdiag` 看显示设备与驱动；切换后等枚举完成再操作。[坞]
6. **头显侧确认**：分清当前看的是「外部视频输入」还是「PICO 互联里的某块桌面」；用仓库[离线三屏计数卡](../../examples/display-cadence/index.html)在各屏放递增帧号，对照头显画面是否连续。[场]

**现象速判**

| 现象 | 最可能原因 | 处理 |
| --- | --- | --- |
| 4K 只能选 25/30 Hz | HDMI 1.4 级链路（线/口/坞接收/EDID） | 换 HDMI 2.0+ 线或改走 DP IN；升级固件后重读 EDID [场][坞] |
| 完全无信号/黑屏 | 纯充电线、C 口无 DP Alt、普通坞反插、线过长 | 按第 1 节换线换路径；UVC 方案查插拔顺序与 HDCP [坑] |
| 切 C 档只有虚拟屏、无原生显示器 | 当前固件/模式下 C 档走 USB 数据而非 DP Alt | 原生视频改走 DP IN；C 档 DP Alt 待固件与矩阵验证 [场] |
| USB 卡在 480M/画面发糊 | USB2.0 降速、差分对单面导通、DP lane 抢占 | 翻转 C 插头重插；换全功能线；核对协商速率 [坑] |
| PS5/流媒体黑屏 | HDCP 开启 | 主机关闭 HDCP 或锁 1080p 对照 [坑] |
| 切换后几分钟内列表空/临时 1080p 屏 | 正常枚举重建 | 等待，勿反复切换 [场] |

## 5. 按人群的最小采购清单

- **只用 PICO 互联在头显里办公（Mac/PC）**：一根全功能 10 Gbps C-to-C 线（绿联 L701 类，1 m，约 ¥30–80）即可；不经坞也可把线直连计算盒 C 口做有线对照。[场][坞]
- **要原生 4K60/90 大屏 + 多主机一键切换**：等官方 PICO 互联扩展坞（预计 2027 年初发货，价格未公布）；现阶段 Mac 备一根 C→DP1.4 线走 DP IN，Windows 备一根 DP1.4 线。[坞][实]
- **PS5/Switch**：HDMI 线 + 坞 HDMI IN；无官方坞时按官方线材页用「HDMI 转 Type-C 转接器 + HDMI 线 + Type-C 供电线 + 全功能/雷电 C 线连头显」方案，渠道见官方线材页。[实][官]
- **Steam Deck/PC 掌机**：一根全功能 C-to-C 线直连坞 USB-C IN。[实]
- **普通 Mac/PC 扩屏（与 PICO 无关）**：按第 1 节价格表选坞；MacBook 长期接坞选 PD 直通 ≥ 原装功率、支持 FRS 的型号。[坑]

## 来源与官方链接（2026-12-05 整理）

- PICO 官方线材推荐页（HDMI 转 Type-C / Switch / C2C 方案与京东、天猫、拼多多渠道）：<https://www.picoxr.com/cn/software/pico-connect/wire>
- PICO 互联页（三虚拟屏、无线 600 Mbps/有线 1000 Mbps、DP 公测入口）：<https://www.picoxr.com/cn/software/pico-connect>
- PICO Space Pro 产品页 / 规格页（4K90、P3、10-bit、HDR10、计算盒 100 W 充电）：<https://www.picoxr.com/cn/products/pico-space-pro> ；<https://www.picoxr.com/cn/products/pico-space-pro/specs>
- Apple：Mac Studio 外接显示说明 <https://support.apple.com/zh-cn/148405> ；HDMI 连接说明 <https://support.apple.com/zh-cn/108928>
- 绿联 L701 全功能 C-to-C（10 Gbps / 4K60 / PD 240W）：<https://www.lulian.cn/product/1335.html>
- 绿联 US501 雷电 4 线（40 Gbps / 单 8K60 双 4K60 / PD 100W）：<https://www.lulian.cn/product/813-cn.html>
- 贝尔金 Thunderbolt 4 Cable（P-INZ002，100 W、8K）：<https://www.belkin.com/uk/p/thunderbolt-4-cable/P-INZ002.html>

## 深入阅读（仓库详细文档）

- [DOCK_AND_DISPLAY_GUIDE.md](../DOCK_AND_DISPLAY_GUIDE.md) — 扩展坞完整指南：接口拓扑、带宽实测、Mac/Windows 接线矩阵 B1–B14、切换步骤与 12 条避坑
- [MAC_THREE_DISPLAY_FIELD_REPORT.md](../MAC_THREE_DISPLAY_FIELD_REPORT.md) — 2026-12-04 三屏加坞现场实测全文（HDMI EDID、USB-C 重建时间线、编码统计、给官方的四条反馈）
- [MAC_DISPLAY_CHECK.md](../MAC_DISPLAY_CHECK.md) — `spacepro mac display-check` 输出列与 `--stream-status` 读法
- [PITFALLS_AND_HARDWARE_BUGS.md](../PITFALLS_AND_HARDWARE_BUGS.md) — §3.4 线材、PD FRS、MS2130 采集卡、DP_IN 方向、散热与光纤保护
- [WIRED_VS_WIRELESS_PARITY.md](../WIRED_VS_WIRELESS_PARITY.md) — USB/无线传输对等性、USB 协商速率与验收 Runbook
- [CONTROLLERS_AND_TRACKERS.md](../CONTROLLERS_AND_TRACKERS.md) — 手柄与追踪器连接、供电规格
- [official/LAUNCH_PUBLIC_FACTS.md](../official/LAUNCH_PUBLIC_FACTS.md) — 逐条核对的官方公开事实与完整链接表
