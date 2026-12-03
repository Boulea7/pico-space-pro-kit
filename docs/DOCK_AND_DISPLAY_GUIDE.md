# PICO 互联扩展坞与外接显示指南

> 适用设备：PICO Space Pro（机型代号 B3110，PICO OS 6，单眼 3840×3552 Micro-OLED、默认 90 Hz）与官方 **PICO 互联扩展坞（PICO Connect Dock）**，配合 Mac / Windows 电脑、游戏主机与支持视频输出的掌机。
> 成稿日期：2026-12-04。
> 证据标记：**【实测】** 来自本机 2026-12-04 现场记录（[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)，下称「三屏现场记录」）；**【官方】** 来自 PICO 官网与公开报道（汇总见 [official/LAUNCH_PUBLIC_FACTS.md](official/LAUNCH_PUBLIC_FACTS.md)）；**【调研】** 来自仓内 B 站实测调研 [research/claude-sweep/bili-space-pro.md](research/claude-sweep/bili-space-pro.md)；**【避坑】** 来自 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md)。
> 凡本机尚未闭环的项目一律标 **待实测**，并在第 8 节矩阵中留空给使用者填写。本文不收录序列号、网络地址、Wi-Fi 名称、个人联系方式等信息。

---

## 0. 先分清两条画面路径

扩展坞相关的混乱，大多来自把下面两条路径混为一谈。它们可以同时存在，也可能把同一个 Mac 桌面以两条路线同时送进头显（三屏现场记录开头即记录了这一现象）。

| 路径 | 信号走向 | 是否编码 / 走网络 | 典型用途 | 当前本机证据的上限 |
| --- | --- | --- | --- | --- |
| **A. 坞的外部视频输入**（DP / HDMI / 全功能 USB-C 三路之一） | 源设备视频 → 坞内接收芯片 → 通往 PICO 计算盒的专用有线视频管线（系统相机 HAL 暴露 `DP_IN0`/`DP_IN1` 通道）→ 头显 | 原生视频管线，不经 PICO 互联编码、不走局域网（社区实测口径【调研】） | PC/PS5/Switch/掌机/相机当空间大屏；DP-PCVR 直连游戏 | 官方口径最高 **4K 90 Hz、P3 广色域、10-bit、HDR10**【官方】；本机 HDMI 档实测仅 **4K 25/30 Hz**；DP 输入与 USB-C 原生视频 **待实测** |
| **B. PICO 互联桌面虚拟屏** | Mac/PC 桌面 → PICO 互联（PICO Connect）编码（H.265/H.264）→ USB 或 Wi-Fi → 头显 `RemoteDisplay` 图层 | 经过编码；USB 有线或无线 | 最多 3 个电脑桌面、键鼠跨屏流转、多窗口办公 | 本机 USB-C 档实测 **三块 3840×2160 @90 Hz 虚拟屏**（USB 协商 10 Gb/s）【实测】 |

关键事实：在 2026-12-04 的现场接线里，Mac 有两根线到坞——一根走 **HDMI 输入（路径 A）**，另一根雷雳 5 USB-C 线同时承载 **PICO 互联 USB 数据（路径 B）**。按坞上实体键把输入切到 USB-C 后，读到的是路径 B 的三块虚拟屏，**没有**枚举到原生 DP 显示器（详见第 3 节）。因此「切到 USB-C 档」在本次实测中不等于「USB-C 原生 DP 视频输入」。

---

## 1. 官方定位与发售状态（先读）

- 官方名称为 **PICO 互联扩展坞**，在 PICO Space Pro 产品页配件区列出，定位「稳定串流，畅享沉浸体验」。官方功能口径：**电脑接 DP、游戏主机接 HDMI、掌机接 USB-C，三路视频输入按一下实体键即可切换画面，不用反复拔线**；有线串流的同时可以为 PICO 主机（外置计算盒）充电；三路输入的视频规格与 DP 直连一致，**最高接收 4K 90 Hz 信号，支持 P3 广色域、10-bit 色深及 HDR10**。来源：[PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro)、[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)、[人民邮电报 2026-12-03 报道](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)；汇总见 [official/LAUNCH_PUBLIC_FACTS.md](official/LAUNCH_PUBLIC_FACTS.md) 第 5 节。
- 发布会上官方公布该扩展坞**预计 2027 年初发货**；截至 2026-12-04，PICO 官网尚未公布扩展坞价格、独立规格页、接口版本（DP 1.4/2.1、HDMI 版本）与供电功率【官方】。PICO 商城已存在对应商品页，但页面为 JavaScript 渲染，本次未取到规格正文【调研】。
- 多家测评在 2026-12-02 前后使用的是**送测/早期坞或第三方 DP 转接盒**，其端口形状描述（带风扇、电源键、电量灯、一个比标准 DP 小的专用接头等）可能与零售量产批次不同【调研】。本指南第 2 节的端口图以**官方功能定义 + 本机现场接线**为准；接头形状与丝印请以手上实物和说明书为准，第 8.2 矩阵要求逐行记录实际插入的坞口丝印文字。
- 本机 2026-12-04 已有一台坞在家庭环境实际使用并完成只读测量（数据见 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)），下文「实测」均指这台机器、这套接线。

---

## 2. 接口标注图与接口表

### 2.1 功能拓扑文字示意图（非实物照片）

```
  源设备（三选一或多台同接，用坞上实体键切换）
  ┌──────────────┐  DP 线(建议 DP1.4+)      ┌─────────────────────────────┐
  │ Mac / Windows │ ───────────────────────▶│ [DP IN]  DisplayPort 视频输入 │
  │ 电脑显卡 DP口 │                          │                             │
  └──────────────┘                          │  PICO 互联扩展坞（Dock）      │
  ┌──────────────┐  HDMI 线                 │                             │
  │ Mac HDMI /   │ ───────────────────────▶│ [HDMI IN] HDMI 视频输入       │
  │ PS5 / Switch │                          │                             │
  └──────────────┘                          │ [USB-C IN] 全功能 Type-C 视频 │
  ┌──────────────┐  全功能 C / 雷电线        │   输入（掌机 / 支持 DP Alt    │
  │ Steam Deck / │ ───────────────────────▶│   视频输出的电脑）            │
  │ 掌机 / 电脑   │                          │                             │
  └──────────────┘                          │  [实体输入切换键] + 输入指示灯 │
                                            │  [电源键] + 电量灯（送测机描述）│
  PD 充电器 ──USB-C──▶ [PD IN / 充电口]       │  主动散热风扇，两侧进出风勿遮挡 │
                                            │                             │
  Mac/PC ──USB-C 数据线──▶ [USB-C 数据侧] ◀──┘ （现场 Mac 雷雳 C 线即在此侧
                                            │    承载 PICO 互联 USB 10 Gb/s；
                                            │    与「USB-C IN」是否同一物理口
                                            │    待核对丝印，见第 8 节 B4）   │
                                            └──────────────┬──────────────┘
                                                           │ 坞 → 计算盒专用连接线
                                                           │ （眼镜图标口/专用口，
                                                           │  随坞附 C-to-C 或专用线，
                                                           │  接头形态以实物为准）
                                                           ▼
                                            ┌─────────────────────────────┐
                                            │ PICO 外置计算盒（主机，390 g）│
                                            │ 骁龙至尊空间处理器 / 7000mAh  │
                                            └──────────────┬──────────────┘
                                                           │ 定制聚合光纤线
                                                           │ 100 Gbps（10×10 G）、
                                                           │ 线径 4.2 mm、<0.01 ms；
                                                           │ 头显侧固定不可插拔
                                                           ▼
                                            ┌─────────────────────────────┐
                                            │ PICO Space Pro 头显（264 g）  │
                                            │ 双 Micro-OLED 3840×3552 @90  │
                                            └─────────────────────────────┘
```

拓扑依据：三路输入与实体键切换为官方口径【官方】；坞经专用线连 PICO 主机、充电口供电、专用连接线连头显系统为本机现场记录【实测】；风扇/电源键/电量灯/专用小接头/坞到 PC 数据线与坞到计算盒线的建议长度来自送测机接线视频的文字调研【调研：[bili-space-pro.md](research/claude-sweep/bili-space-pro.md) 第 2.3 节，烟橙w `BV1jx1izcE2i`】。

### 2.2 接口表（用途 / 规格 / 本机状态）

| 接口 | 方向 | 应接什么 | 带宽与刷新率口径 | 本机 2026-12-04 状态 |
| --- | --- | --- | --- | --- |
| **DP IN** | 视频输入 | 电脑显卡 DisplayPort 口（官方推荐「电脑接 DP」）；Mac 无原生 DP 口，需雷雳/USB-C → DP 视频线或转接器 | 官方：最高 4K 90 Hz、P3、10-bit、HDR10；社区技术分析称官方 DP 路径为 DP 1.4 + DSC【调研】 | Windows（RTX 4070 Ti）DP 线已插入，但未切换选用、无 Windows 侧枚举；**Mac → 坞 DP IN 未测，待实测（矩阵 B5/B9）** |
| **HDMI IN** | 视频输入 | Mac/PC 的 HDMI 口、PS5、Switch、相机/导播台 | 官方同 DP：最高 4K 90 Hz/HDR10（坞端能力以官方规格页为准，尚未公布） | 已测：Mac HDMI 2.1 → 坞 HDMI，Mac 读到 **3840×2160 @29.999 Hz、HDR 开**；4K 仅列 25/30 Hz；EDID 呈 HDMI 1.4 带宽画像（详见 3.1）。**4K60 未达成** |
| **USB-C IN（全功能）** | 视频输入 + 可能的 USB 数据 | 支持视频输出的掌机（Switch/Steam Deck 等）、带 DP Alt Mode 的电脑/手机 | 官方：三路同规格 4K 90 Hz；官方线材页要求头显/转接器之间用全功能或雷电协议 Type-C 线【官方：[线材推荐页](https://www.picoxr.com/cn/software/pico-connect/wire)】 | 已测切换到该档：USB 3 协商 **10 Gb/s**，三块 PICO 虚拟 4K90 屏重建；Mac **无物理 DP EDID、HPD 为低、活动通道 0**——本次未走原生 DP Alt 视频。**原生 C 口视频能力待实测（B4/B11）** |
| **连计算盒专用口**（眼镜图标 / 专用连接线） | 坞 → PICO 计算盒 | 随坞专用线（送测描述为 USB-C-to-C，UP 称雷电协议传画面；另有「迷你 DP 形专用接头」描述，批次可能不同） | 承载坞接收的视频与 USB 数据；计算盒与头显之间另有 100 Gbps 聚合光纤 | 现场已连接，系统可见 USB 总线上的 PICO Space Pro（10 Gb/s）【实测】 |
| **PD 供电口（USB-C）** | 供电输入 | PD 充电器；送测机配 65 W 充电头与编织线【调研】。Space Pro 计算盒充电最高 100 W，兼容 PD 3.1 / QC 4.0 / BC 1.2，标配 65 W 适配器【官方：[规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)】 | 供电功率以坞官方规格为准（未公布） | 现场「充电口供电」，工作正常【实测】 |
| **USB-C 数据侧（连 PC）** | USB 数据 | Mac/Windows 的 USB-C/雷雳口，必须是**数据线**而非纯充电线 | 本机实测链路协商 10 Gb/s（现场链路诊断读数）；PICO 互联有线 PCVR 码率口径最高 1000 Mbps【官方】 | 现场 Mac 雷雳 5 的 C 线即接坞并跑通 PICO 互联；该口与「USB-C IN」是否同一物理插座**待核对丝印** |
| **实体输入切换键 + 指示灯** | 控制 | 按一下在 DP / HDMI / USB-C 间循环 | — | 现场由使用者操作，成功从 HDMI 切到 USB-C 并观察到完整重建过程【实测】 |
| **散热风扇 / 进出风** | 散热 | 两侧进/出风，勿遮挡、勿塞入密闭包内长时间满载 | — | 送测机有主动风扇【调研】；计算盒本身也有主动散热，遮挡会高温降频甚至关机【避坑：PITFALLS §3.4】 |

> 说明：社区视频里还出现过「早期 3D 打印三接口盒」「DP 直连转接盒」等形态（老邓 `BV1xj16zXEwx`、烟橙 `BV1jx1izcE2i`），它们与零售官方坞不完全是同一硬件，端口数量和接头形状不要直接套用。来源：[research/claude-sweep/bili-space-pro.md](research/claude-sweep/bili-space-pro.md)。

---

## 3. 带宽与刷新率：已观察到的上限

### 3.1 HDMI 档：EDID 锁在 4K 25/30 Hz，呈 HDMI 1.4 画像

现场接线：Mac Studio（M5 Max，macOS 27.0.1）后置 HDMI（现场记录为 HDMI 2.1 口）→ HDMI 线 → 官方坞 HDMI IN；PICO 互联 Mac 版 20.6.7。以下读数全部来自三屏现场记录的同一张表。

| 观察项 | 实测读数 | 含义 |
| --- | --- | --- |
| macOS 当前有线屏模式 | 3840×2160，**29.999 Hz**，HDR 已开启；「看起来像 1920×1080」 | 4K 信号约每 33 ms 一帧；「看起来像」是逻辑缩放尺寸，不是协商时序 |
| 4K 可选模式 | 仅 **25、30 Hz**（EDID CTA 扩展中 4K 只列 VIC 94/95）；**未见 4K 50/60 Hz** | 想上 4K60 在当前接线/固件下选不到 |
| 低分辨率高刷模式 | 2560×1440 有 60 Hz；1920×1080 有 60/100/120 Hz | 这些模式已枚举但**本次未切换实测**（矩阵 B2/B3） |
| EDID 链路能力 | 3 个 128 字节块校验通过，DisplayID 有空时序槽；首选时序 4K 29.999 Hz；传统 HDMI 数据块标示**最高 TMDS 时钟 340 MHz**；SCDC 读取时 TMDS 已锁定、**FRL 速率为 0** | 340 MHz 正是 HDMI 1.4 的 TMDS 时钟上限（HDMI 2.0 提到 600 MHz，HDMI 2.1 改用 FRL）；无 FRL 即未走 HDMI 2.1 链路。这解释了 4K 只能到 25/30 |
| EDID 名称字符串 | 读到 `AORUS FO32U2P`（一款 4K 高刷显示器型号） | 名称与扩展坞不符，可能是坞的 EDID 透传/缓存或固件写入；换线、换口、换固件后必须重读，不能凭名称判断对端 |
| Mac 显示时钟 | 60 秒内 1794 次通知，最大相邻间隔 44.3 ms，超过 100 ms 的间隔 0 次 | 该采样窗口**没有**捕捉到 Mac 显示管线的秒级中断（但未覆盖停顿发生时刻，见第 7 节） |

结论与边界：当前「Mac → 坞 HDMI」这条链路协商到的就是 HDMI 1.4 级时序，**4K30 是这条已测接线的 4K 上限**。但这**不能**直接判定坞的 HDMI 硬件就是 1.4——根因可能在坞 HDMI 接收端版本、EDID 透传内容、HDMI 线、Mac 输出设置或坞固件，尚未闭环。旁证：社区测评中潮玩 VR 称 PS5 经坞可拉满 4K（PS5 为 HDMI 2.1 源）【调研：`BV1Wg1ezYEuf`】，影视飓风实测三路同接切换【调研：`BV1Sv1CzTEX6`】；这说明坞 HDMI 在其他源/固件下可能支持更高时序，必须用矩阵 B1/B10/B12 做对照。PICO 官方反馈问题清单第 1 条已要求官方给出三个输入各自的 4K 刷新率、色深、HDR 条件与适用固件（见三屏现场记录「提给 PICO 的反馈」）。

### 3.2 USB-C 档：USB 10 Gb/s + 三块虚拟 4K90，无原生 DP

使用者按坞实体键从 HDMI 切到 USB-C，Mac 的 HDMI、雷雳 5 C 线和 Windows DP 线均保持插线。三屏现场记录按相对时间记录了重建过程：

| 相对时刻 | Mac 只读快照 |
| --- | --- |
| 0 s | 两块 4K 90 Hz 互联虚拟屏 |
| 46–48 s | 显示列表一度为空；约 48 s 出现一块无名 1080p60 屏，WindowServer 识别为临时虚拟屏，存续约 51.27 s |
| 116 s | 三块 `PICO Streaming Display` 重建；编号 0/2 为 3840×2160@90，编号 1 当时为 2560×1440@90（列表中也有 4K90） |
| 134 s | Mac 端**没有**读到显示器 EDID、物理显示帧缓冲或活跃 DP 视频链路；USB 总线上可见 10 Gb/s 的 PICO Space Pro |
| 235–362 s | 两种 macOS 显示查询一致：三块屏均 3840×2160@90、逻辑尺寸 1920×1080，虚拟显示属性均为真 |

同一 C 口的链路诊断：USB 3 协商为 **10 Gb/s**；系统记录有 DP 引脚预留，但**热插拔检测（HPD）为低，活动通道数与接收端数量均为 0**。PICO 互联 SDK 另记录一次设备断开后重新打开（间隔约 0.60 s），稍后对端请求停止桌面流、USB 桌面会话重建——设备重开与桌面恢复是两个分开的事件。

因此该档的准确描述是：**USB 数据链路（10 Gb/s）承载 PICO 互联，重建出三块 4K90 虚拟屏；没有协商出原生 DP Alt Mode 视频**。它提供的是「三屏 Mac 办公」形态，不是「把 Mac 原生 4K60/90 画面经坞 DP/USB-C 输入送进头显」的路径 A。官方反馈第 2 条已询问国行坞 USB-C 档何时协商 DP Alt Mode、所需线材/固件/模式、USB 数据与原生 DP 视频是否互斥、如何得到「一个物理 4K60 + 两个互联虚拟屏」（三屏现场记录）。

### 3.3 虚拟屏编码与头显呈现（已测配置，逐屏呈现帧率待测）

| 项目 | 实测数据 | 来源 |
| --- | --- | --- |
| HDMI 档编码器配置 | H.265 主屏 49,152 kb/s、30 fps；两块虚拟屏各 147,456 kb/s、90 fps | 三屏现场记录 |
| 静态办公约 5 秒加权产出 | 主屏 2.103 Mb/s / 21.42 编码帧每秒；虚拟一 0.243 Mb/s / 0.90 fps；虚拟二 0.299 Mb/s / 0.80 fps；三份报告均 0 编码丢帧 | 同上 |
| USB-C 档 40 秒两路回调 | 第一路 2715 帧/40.046 s = 67.80 fps、2.599 Mb/s、报告主动丢帧 144；第二路 93 帧/37.017 s = 2.51 fps、1.159 Mb/s、主动丢帧 5 | 同上 |
| 头显合成器刷新周期 | 两层 `RemoteDisplay` 均返回 11,111,111 ns（约 90 Hz）内屏周期；无三列逐帧呈现时间戳 | 同上 |
| 官方码率口径 | PICO 互联 PCVR：无线 H.264 最高 600 Mbps（发布会 1:07:54 介绍的口径）、有线最高 1000 Mbps；桌面虚拟屏最多 3 块、支持 4K 虚拟显示 | [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)、[official/LAUNCH_PUBLIC_FACTS.md](official/LAUNCH_PUBLIC_FACTS.md) §5.1；H.264 限定与时间点见 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 引[发布会回放](https://www.bilibili.com/video/BV1d9krzvEfB/?t=4074) |

注意：静态桌面在画面不动时编码帧率会自然降到接近 0，不能据此判断卡顿；要测某一路是否卡顿，必须在该屏放持续递增的动态计数画面并比对头显接收/呈现时间（见第 7、8 节测试卡）。

### 3.4 官方规格上限汇总

| 能力 | 官方口径 | 来源 |
| --- | --- | --- |
| 坞 / DP 直连外部视频输入 | 最高 4K 90 Hz，P3 广色域、10-bit、HDR10 | [产品页](https://www.picoxr.com/cn/products/pico-space-pro) |
| PICO 互联桌面模拟屏 | 最多 3 个电脑桌面；4K 虚拟显示屏；macOS 与 Windows 通用；键鼠跨屏 | [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect) |
| PCVR 串流码率 | 无线最高 600 Mbps（发布会 1:07:54 介绍的是无线 H.264 上限）；有线最高 1000 Mbps；单目最高渲染分辨率 5K | 三屏现场记录引 [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)、[发布会回放](https://www.bilibili.com/video/BV1d9krzvEfB/?t=4074) |
| 头显面板 | 单眼 3840×3552，默认 90 Hz；HDR10、95% DCI-P3、10-bit | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 计算盒充电 | USB-C 最高 100 W，标配 65 W 适配器；约 2 小时充满 | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 头显↔计算盒连线 | 定制聚合光纤 100 Gbps、4.2 mm、时延 <0.01 ms；头显侧固定不可插拔 | [产品页](https://www.picoxr.com/cn/products/pico-space-pro)、【避坑】 |

---

## 4. Mac 接线矩阵

本机 Mac 为 Mac Studio（M5 Max）。Apple 说明该机型外接显示输出走**背面的雷雳 5 或 HDMI**，前侧两个 USB-C 主要接数据设备；Apple 另列有高于 4K30 的兼容 HDMI 配置。来源：三屏现场记录引 [Apple M5 Max Mac Studio 接屏说明](https://support.apple.com/zh-cn/148405)、[Apple HDMI 连接说明](https://support.apple.com/zh-cn/108928)。

| 编号 | 接线（源 → 线 → 坞口） | 坞实体键档位 | 预期 / 已观察 | 状态 |
| --- | --- | --- | --- | --- |
| M1 | Mac 后置 HDMI → 原 HDMI 线 → **HDMI IN** | HDMI | Mac 枚举坞 HDMI 为物理屏；本机实测 4K29.999/HDR，4K 仅 25/30 | **已测：4K30 封顶（当前接线）** |
| M2 | Mac 后置雷雳 5 → 全功能 USB-C/雷电线 → **USB-C IN（数据侧）** | USB-C | 实测 USB 10 Gb/s + 三块 PICO 虚拟 4K90；无原生 DP 枚举 | **已测现象；原生 DP 待确认** |
| M3 | Mac 后置雷雳 5 → **USB-C 转 DP 视频线**（须支持 DP Alt）→ **DP IN** | DP | 官方 DP 路径目标 4K60/4K90 HDR；这是拿到原生高刷外接屏的首选对照 | **待实测（矩阵 B5，关键行）** |
| M4 | Mac 后置雷雳/USB-C → USB-C 数据线 → **计算盒 C 口直连（不经坞）** | 不经过坞 | PICO 互联有线对照；交接核查记录称前一日雷雳/USB-C 直连曾读到至少 60 Hz、可能 90 Hz（[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P07） | **待复测（矩阵 B8）** |
| M5 | Mac HDMI → 已确认支持 4K60 的显示器直连（不经坞） | — | 用同一 Mac、同一 HDMI 线验证源端/线材能否 4K60，缩小范围 | **待实测（矩阵 B7）** |
| M6 | M1 + M2 同时保留（现场原接线） | HDMI | 一块物理 4K30 屏（路径 A）+ 两块互联虚拟 4K90（路径 B）同时枚举；日志见主屏/虚拟一/虚拟二三路 H.265 | **已测（HDMI 档组合）** |
| M7 | M2 单根 C 线 + 坞切 USB-C | USB-C | 三块虚拟 4K90（路径 B 三屏办公形态） | **已测（稳定态）** |

Mac 端只读核对命令（无需 ADB、不改设置，详见 [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)）：

```sh
# 每块屏的当前像素、逻辑尺寸、刷新率、同像素可选率与低分辨率高刷模式
spacepro mac display-check --json

# 再加最近 30 秒 PICO 互联各屏的订阅/启停请求与编码区间
spacepro mac display-check --stream-status --json

# 系统清单与 EDID / 链路信息（现场 EDID 读数来源）
system_profiler SPDisplaysDataType
```

切换输入前后各跑一次 `spacepro mac display-check --json`，对比输出像素、缩放与刷新率；若头显已通过 ADB 连接，可另跑 `spacepro wireless status --wifi-only --json` 取无线链路快照（命令说明见 [WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md)）。

---

## 5. Windows 与其他源设备接线矩阵

### 5.1 Windows 电脑（现场主机为 RTX 4070 Ti）

PICO 互联 Windows 版要求 Windows 10 22H2 及以上、i5-4590/FX-8350 或更高、8 GB 内存、GTX 1060 6 GB / RX 480 或同等以上显卡【官方：[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)】。

| 编号 | 接线（源 → 线 → 坞口） | 坞档位 | 操作与验收 | 状态 |
| --- | --- | --- | --- | --- |
| W1 | RTX 4070 Ti 显卡 **DP 口** → DP 线（优先 DP 1.4）→ **DP IN** | DP | Windows「设置 → 系统 → 显示」或 `dxdiag` 记录枚举到的坞显示器、分辨率/刷新率/HDR；头显进入外部视频输入确认看到 Windows 桌面并截图/录屏 | **线已插、未选用、无枚举证据，待实测（矩阵 B9，P09 验收核心）** |
| W2 | 显卡/主板 HDMI（RTX 4070 Ti 为 HDMI 2.1 级）→ HDMI 线 → **HDMI IN** | HDMI | 试 4K60；若仍只列 4K30，与 Mac HDMI 结果对照判断是坞 HDMI 共性还是源端差异 | 待实测（B10） |
| W3 | 主板/笔记本 **USB-C/雷雳（支持 DP Alt）** → 全功能 C 线 → **USB-C IN**；台式独显通常无 C 口，可用 USB-C→DP 转接 | USB-C | 核对 Windows 是否枚举原生显示器与刷新率 | 待实测（B11） |
| W4 | Windows PC → USB-C 数据线 → 坞数据侧/计算盒 | — | 运行 PICO 互联 Windows 端，建立最多 3 块虚拟屏（路径 B） | 待实测 |

Windows 侧记录要点：显示设置里的分辨率、刷新率、HDR/颜色深度、是否识别为多个显示器；`dxdiag` 的显示设备与驱动版本；切换坞输入后等待枚举完成再操作。Agent 无法直接操作该 Windows 主机，需要使用者在 Windows 侧与坞实体键上操作，Agent 可经头显只读核验画面。

### 5.2 游戏主机、掌机与其他源

| 源设备 | 推荐接线 | 已知公开证据 | 本机状态 |
| --- | --- | --- | --- |
| PS5 | HDMI → 坞 HDMI IN（PS5 输出 4K）；如需手柄，DualSense 可经蓝牙/USB 连头显或经串流主机 | 社区实测称 PS5 经坞可拉满 4K、DualSense 自适应扳机可用（【调研】`BV1Wg1ezYEuf`）；PS5 需在系统设置检查 HDCP | 待实测（B12）。HDCP/黑屏排障见 [PLAYSTATION_AND_BEYOND_VISION.md](PLAYSTATION_AND_BEYOND_VISION.md) 与 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4 |
| Nintendo Switch | HDMI 底座 → HDMI → 坞 HDMI；或按官方线材页用 Switch 专用连接线 | 官方线材页列有 Switch 连接线方案【官方】；影视飓风演示三路含 Switch【调研】 | 待实测 |
| Steam Deck / PC 掌机 | 全功能 C-to-C → 坞 USB-C IN（官方线材页列 C2C 连接线） | 官方定位掌机走 USB-C 输入【官方】 | 待实测 |
| iPhone / iPad / 三星 DeX / 手机 | C-to-C 直连计算盒 USB-C 口（无坞） | 社区实测可用；但计算盒只有一个 C 口，不通过坞无法同时充电与连接【调研：`BV1LW1Cz1EpA`】 | 与本指南坞方案互补 |
| 相机 / 导播台 | HDMI → 坞 HDMI；或 USB-C 直连 | 影视飓风演示 USB-C 直连电影机/导播台监看【调研】 | 待实测 |

第三方免驱方案（不经过官方坞）：HDMI → USB-C UVC 采集卡（如 MS2130）直插计算盒 C 口，配合头显内 UVC 预览 App 出 2D 窗口。该路线的协商速率、`YUY2`/`MJPEG`、插拔顺序、180° 翻转、HDCP 等坑见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4 与 [PLAYSTATION_AND_BEYOND_VISION.md](PLAYSTATION_AND_BEYOND_VISION.md)。

---

## 6. 输入切换操作步骤

> 切换坞输入档和更改分辨率会改变现场显示状态。按本仓协作规则，实体键与系统设置由使用者本人操作；Agent 只做只读采集。建议在一个预留的 45–60 分钟硬件窗口内按第 8 节矩阵集中测试。

**切换前检查**

1. 坞的 PD 供电口已接电源，坞到计算盒的专用线、源设备到坞的视频线均插牢；需要 PICO 互联虚拟屏时，另接一根**数据线**（非纯充电线）到 Mac/PC。
2. 头显与外置计算盒已开机；电池在计算盒内（官方分体架构，头显本体不含电池），计算盒电量建议 >20%，或由坞 PD 口接稳压供电；低电量时 Micro-OLED 可能静默降刷或出现 PWM 滚动条纹【避坑：PITFALLS §3.4 第 5 条】。
3. Mac/PC 上 PICO 互联为最新版（本机基线 Mac 版 20.6.7，要求 PICO OS V6.3.0 及以上【官方】）。
4. 准备好记录工具：Mac 终端跑 `spacepro mac display-check --json`；打开[离线三屏卡顿复测卡](../examples/display-cadence/index.html)（标题「三屏卡顿复测」，可开三个窗口分别拖到三块桌面）。

**切换步骤**

1. 戴上头显，进入 PICO 系统的外部显示/外接输入入口（具体菜单名称以当前固件为准，**待实测**记录路径）；若要的是 PICO 互联桌面，确认头显前台是 PICO 互联。
2. 按一下坞上的**实体输入切换键**，在 DP / HDMI / USB-C 之间循环，观察对应输入指示灯（送测机测试时 DP 灯亮表示 DP 档【调研】）。
3. **按一次后等待，不要连续按键、不要立刻拔线**。源端需要重新枚举；本机从 HDMI 切到 USB-C 的重建耗时约 2–4 分钟才稳定（46 s 列表空、约 48 s 出现临时 1080p 屏、116 s 三屏重建、235 s 后稳定，见 3.2）。其他档位切换耗时未测，矩阵中记录。
4. 在 Mac 运行 `spacepro mac display-check --json`（Windows 看显示设置/`dxdiag`），确认枚举到的屏数、像素、刷新率与链路。
5. 在头显内确认当前选中的是**外部视频输入**还是**PICO 互联中的某块桌面**——这两者画面可能来自同一台 Mac，复现停顿时必须记清（三屏现场记录明确要求）。
6. 需要改刷新率时，在 Mac「系统设置 → 显示器」或 Windows 显示设置中选择目标模式；每次只改一个变量，改完等 10–20 秒再记录。
7. 测试结束切回常用档位，等待重建稳定；把每次切换的相对时间和现象填入第 8 节矩阵。

**两个开关不要混淆**：坞实体键切换的是路径 A 的物理视频输入；PICO 互联的桌面流开关、「添加屏幕」、DP 直连模式开关在 PICO 互联客户端/头显内（DP-PCVR 模式开启后部分串流功能不可用【调研：老邓 `BV1xj16zXEwx`】）。

---

## 7. 1–2 秒画面停顿：症状、证据与对时取证

### 7.1 症状

使用者在头显里摆放三个独立 Mac 桌面办公时，报告使用过程中**偶有约 1–2 秒的画面停顿**（[MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 开头）。目前没有一次停顿被同步记录到 Mac、坞、头显三侧证据，因此**根因未定位**，不要把它直接归因于某一个环节。

### 7.2 已有证据台账

| 证据 | 结果 | 能排除 / 不能排除什么 |
| --- | --- | --- |
| 使用者报告 | 三屏办公场景偶发 1–2 s 停顿 | 症状真实存在，但缺故障时刻记录 |
| Mac 显示时钟 60 s 采样 | 1794 次通知，中位间隔约 33.3 ms，最大间隔 44.3 ms，>100 ms 间隔 0 次 | 采样窗内 Mac 显示管线无秒级中断；但采样未覆盖停顿时刻，不能排除偶发 |
| 头显合成器 | 两层 `RemoteDisplay` 刷新周期均为 11,111,111 ns（≈90 Hz）；无逐帧呈现时间戳 | 合成周期正常；无法计算每屏实际呈现帧率，无法定位停顿在编码/传输/解码/呈现哪一段 |
| PICO 互联 SDK 事件 | 一次设备断开后重开，间隔约 0.60 s；随后对端停止两路桌面流、会话重建 | 存在会话级重连，但时长与 1–2 s 停顿未对时，不能直接划等号 |
| Mac 编码器回调（40 s） | 一路 67.80 fps 均值、主动丢帧 144；另一路 2.51 fps（静态桌面）、丢帧 5 | 高运动路有主动丢帧记录；静态低帧率正常；丢帧与停顿的因果需逐帧对齐 |
| 头显 Wi-Fi 链路（17 样本/46.67 s） | Wi-Fi 7 MLO 5 GHz 信道 44，接收协商 1441–2401 Mb/s、发送 1441–2161 Mb/s；现场国行 AP 三频为 2.4/5.2/5.8 GHz，无 6 GHz | 协商速率高不等于持续吞吐；600 Mb/s 受控负载与停顿关系未测 |
| 已知另一类卡顿 | macOS AWDL 约每 60 s 周期切频到信道 149/44 扫描，可造成几十–数百 ms 周期性丢帧/抖动；双频合一、DFS 退避也会 | 签名是「约 60 s 一次、亚秒级」，与「偶发 1–2 s」不同；若停顿严格周期 60 s 才按 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.5 处理（锁 5/6 GHz 非 DFS 信道、信道对齐 149 或串流时暂停 AWDL） |

USB-C 的 DP 视频通道与 USB 数据通道共享同一组 SuperSpeed 差分对与 CC 复用：进入 DP Alt Mode 时部分数据 lane 会改作视频，若 mux/协商异常，USB 数据可能回落到 USB 2.0（480 Mbps）。仓内 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4 已记录平价 USB-C 设备因差分对单面连通而卡在 `480M`、翻转插头恢复 `5000M` 的同类现象。**官方坞场景是否发生过 DP lane 抢占导致 USB 降速，目前没有正式留证，列为待复测假设**（并入 B4/B14：切换 C 档前后核对 USB 协商速率与 DP lane/HPD）。复测可用系统报告的 USB 链路信息或 `spacepro gaming uvc-check`（UVC 场景）核对协商速率。

### 7.3 下次停顿怎么取证（可直接照做）

1. 用[三屏卡顿复测卡](../examples/display-cadence/index.html)：把 HTML 下载后用浏览器打开为三个独立窗口，分别拖到三块桌面并选择屏幕 1/2/3；每屏有独立递增帧号和移动标记。
2. 按四种场景各跑一段：**仅有线坞输入**、仅一块虚拟屏、双虚拟屏、三虚拟屏。每组记录：客户端/固件版本、接线与坞档位、观察时长、停顿起止本地时间、受影响的屏、停顿期间声音和鼠标指针是否仍在动。
3. 停顿发生时立即点测试卡上的「标记刚才的卡顿」，记录本地时间与对应桌面；同时在 Mac 跑 `spacepro mac display-check --stream-status --json`（保留输出）。
4. 若头显已连 ADB（只读），可在停顿前后取 `dumpsys display` / SurfaceFlinger 帧时间与 logcat；不要做任何写入或切换操作。
5. 按现象分流定位（三屏现场记录的决策树）：
   - **只有有线屏停**：对齐 Mac 显示时钟、坞 HDMI 输入重锁/EDID 重新协商记录、头显有线窗口测试卡计数；
   - **只有某块虚拟屏停**：对齐该屏 Mac 编码帧、USB/无线传输、头显解码与呈现时间，找最早停止递增的帧号；
   - **三屏同时停**：同时看 Mac 源画面计数与头显合成器，判断是 Mac 侧、坞/USB 总线还是头显侧。
6. 把带时间范围的记录整理给 PICO 官方（三屏现场记录第 63–68 行已有四条结构化问题，含「怎样收集刚好覆盖故障的证据」）；截至 2026-12-04，本次接线的现场反馈已发官方客服、尚未收到回复或工单编号。本指南矩阵与缺口的交接登记见 [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md)（P07/P09/P10）与 [handoff/MASTER_BACKLOG.md](handoff/MASTER_BACKLOG.md)（T30）。

---

## 8. 实测矩阵（线缆 × 坞输入 × 刷新率，留给使用者填写）

### 8.1 已测基线（2026-12-04，已填，供对照）

| 组合 | 坞档 | 线缆/口 | 源端枚举 | 链路读数 | 头显侧 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| Mac Studio → 坞 HDMI | HDMI | Mac 后置 HDMI → HDMI 线 → HDMI IN | 3840×2160@29.999，HDR；4K 仅 25/30；1440p60、1080p60/100/120 可选 | EDID 3 块校验通过；TMDS 最高 340 MHz；FRL=0；EDID 名 `AORUS FO32U2P` | 外部视频输入路径；逐屏呈现未测 | 4K30 为当前上限，HDMI 1.4 画像 |
| Mac Studio → 坞 USB-C | USB-C | Mac 后置雷雳 5 → C 线 → C 数据/输入侧 | 稳定后三块 3840×2160@90 虚拟屏（逻辑 1920×1080） | USB 3 10 Gb/s；HPD 低；DP 活动通道 0、接收端 0 | 两层 RemoteDisplay ≈90 Hz；逐帧时间戳缺失 | USB 数据 + 三虚拟 4K90，无原生 DP |
| Windows RTX 4070 Ti → 坞 DP | DP | DP 线已插 DP IN | 未枚举 | 未读 | 未确认看到桌面 | 待实测 |
| 切换过渡 | HDMI→USB-C | 原接线不变 | 46–48 s 空列表；约 48 s 无名 1080p60 临时屏（约 51 s）；116 s 三屏重建；235 s 稳定 | 134 s 无 DP 链路 | — | 切换重建需数分钟，属可预期过渡 |

### 8.2 待填主矩阵（每次硬件窗口逐行填写；结果可回填到 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 的 QA 复测表）

填写列说明：**接线组合**列请同时记下线缆类型/长度/版本（如 DP1.4 线、全功能 C 线、雷电线、纯充电线）和坞上实际丝印文字（`DP IN`/`HDMI`/`USB-C`/眼镜图标口/`PD` 等），以核对第 2 节端口图与实物是否一致；**枚举**填 macOS「系统设置→显示器」/`spacepro mac display-check --json` 或 Windows 显示设置/`dxdiag` 的实际分辨率@刷新率；**链路**填 EDID/TMDS/FRL、DP 速率与 lane、USB 速率（`system_profiler SPDisplaysDataType`、系统报告 USB、`spacepro gaming uvc-check` 等只读来源）；**头显**填头显内选中的输入、看到的模式、测试卡帧号是否连续；**停顿**填次数与起止时间。

| 编号 | 接线组合（源 → 线缆 → 坞口） | 坞档 | 目标模式 | 枚举结果（分辨率@Hz/HDR） | 链路/EDID 读数 | 头显内画面与刷新率 | 停顿/异常（时间、屏、声音指针） | 结论 / 日期 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| B1 | Mac HDMI → 原 HDMI 线 → HDMI IN | HDMI | 4K60（对照已测 4K30） | 待填 | 待填 | 待填 | 待填 | 待实测 |
| B2 | 同 B1 | HDMI | 2560×1440@60 | 待填 | 待填 | 待填 | 待填 | 待实测 |
| B3 | 同 B1 | HDMI | 1920×1080@120（或 100） | 待填 | 待填 | 待填 | 待填 | 待实测 |
| B4 | Mac 雷雳 5 → 全功能/雷电 C 线 → USB-C IN | USB-C | 原生 4K60/4K90 DP Alt | 待填（重点：是否出现物理 DP 屏、HPD/lane） | 待填（USB 速率 + DP lane） | 待填 | 待填 | 待实测 |
| B5 | Mac 雷雳 5 → **USB-C 转 DP 视频线** → DP IN | DP | 4K60 / 4K90 HDR | 待填（关键行） | 待填（DP 速率/lane/DSC） | 待填 | 待填 | 待实测 |
| B6 | Mac 雷雳 5 → 另一条已验证 DP1.4 线/转接 → DP IN | DP | 4K60/4K90 | 待填（换线对照 B5） | 待填 | 待填 | 待填 | 待实测 |
| B7 | Mac HDMI → 已确认 4K60 显示器直连（不经坞） | — | 4K60 | 待填（源/线对照） | 待填 | — | 待填 | 待实测 |
| B8 | Mac 雷雳/C → USB-C 数据线 → 计算盒 C 口直连 | 不经坞 | PICO 互联虚拟屏 ≥60/90 | 待填 | 待填（USB 速率） | 待填 | 待填 | 待实测 |
| B9 | Windows RTX 4070 Ti DP → DP1.4 线 → DP IN | DP | 4K60/4K90 HDR | 待填（P09 关键行） | 待填 | 待填（截图/录屏脱敏归档） | 待填 | 待实测 |
| B10 | Windows GPU HDMI 2.1 → HDMI 线 → HDMI IN | HDMI | 4K60 | 待填 | 待填 | 待填 | 待填 | 待实测 |
| B11 | Windows/主板 USB-C(DP Alt) 或 C→DP → USB-C IN | USB-C | 4K60/90 | 待填 | 待填 | 待填 | 待填 | 待实测 |
| B12 | PS5 → HDMI → HDMI IN；Switch/掌机 → HDMI 或 C | HDMI/C | 主机原生 4K/高刷 | 待填（主机侧输出设置） | 待填 | 待填 | 待填（HDCP 黑屏则记录） | 待实测 |
| B13 | 升级坞固件 / PICO 互联最新版后重测 B1、B5、B9 | 各档 | 同上 | 待填（记录固件与客户端版本） | 待填 | 待填 | 待填 | 待实测 |
| B14 | 三屏动态计数卡对时专项：仅有线 / 1 虚拟 / 2 虚拟 / 3 虚拟 | 各档 | 90 | 待填 | `display-check --stream-status` 输出存档 | 逐屏帧号与呈现时间 | 每次停顿时间与受影响屏 | 待实测 |

### 8.3 刷新率速查网格（已知格已填，未知格待矩阵回填）

| 源 ＼ 坞输入 | DP IN（原生视频） | HDMI IN（原生视频） | USB-C IN（原生 DP 视频） | USB-C 数据 → PICO 虚拟屏 |
| --- | --- | --- | --- | --- |
| Mac Studio M5 Max | **待实测**（B5/B6，C→DP 转接） | 实测 4K25/30（HDMI 1.4 画像）；1440p60、1080p60/100/120 已枚举未切换 | **待实测**（B4；本次未见 DP Alt，HPD 低/0 lane） | **实测 USB 10 Gb/s + 3×4K90**（M2/M7） |
| Windows RTX 4070 Ti | **待实测**（B9，DP 线已插未选） | 待实测（B10） | 待实测（B11，需 DP Alt C） | 待实测（W4） |
| PS5 | — | 社区称可 4K 透传【调研】；本机待复测（B12） | — | — |
| Switch / Steam Deck 等掌机 | — | 待实测 | 官方定位的 C 输入场景；待实测（B12） | 部分掌机可走 PICO 互联/串流 |

---

## 9. 避坑与排障清单

1. **普通笔记本扩展坞不能反向当视频输入。** 市面上 MacBook/笔记本用的「USB-C 转 HDMI 扩展坞」，其芯片是 DP Alt Mode 发送端（Host Tx → HDMI Sink），方向单向向外；把 Mac/PS5 的 HDMI 线反插进去不会出画面。需要原生有线输入就用**官方 PICO 互联扩展坞**（内含 HDMI/DP 接收 Rx 与专有管线，对应 `DP_IN0/DP_IN1`）；第三方免驱方案用 **HDMI → USB-C UVC 采集卡（MS2130 等）**。详见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4 第 4 条。
2. **线材决定成败，且必须区分数据线/视频线/充电线。** PICO 互联 USB 连接必须用支持数据的全功能 USB-C 线，纯充电线只能供电；Mac 接坞 DP IN 要用 USB-C/雷雳转 DP 的**视频线**（支持 DP Alt），不是普通 C-to-C；社区接线建议坞到 PC 的数据线尽量短以降延迟，坞到计算盒的专用线可 1–3 m（送测沟通口径，【调研】）。平价 MS2130 采集棒若跌回 USB 2.0 `480M`，可把 USB-C 插头旋转 180° 重插（SuperSpeed 差分对可能单面导通），用 `spacepro gaming uvc-check` 核对是否回到 `5000M` `YUY2`【避坑：PITFALLS §3.4 第 2 条】。
3. **不要默认 HDMI 能上 4K60。** 本机坞 HDMI 档 EDID 只给 4K25/30（TMDS 340 MHz、FRL=0）。先在源端确认能否选 4K60；选不到时先用 1440p60 或 1080p120 验证链路顺滑度，再按 B1/B13 换线、换口、升级坞固件后重读 EDID。换线/换源后 EDID 名称可能变化，以链路时序为准。
4. **USB-C 档 ≠ 原生 DP。** 本次 C 档实测是 USB 10 Gb/s + 三块互联虚拟 4K90，Mac 无原生 DP 枚举。要原生 4K60/90 优先走 **DP IN（B5/B9）**；C 口 DP Alt 是否可用以矩阵 B4/B11 和 PICO 官方答复为准。注意 USB-C 的 DP lane 与 USB 数据共享，若切换后 PICO 互联掉速或虚拟屏卡顿，先查 USB 协商速率是否回落到 480 Mbps 与 DP lane/HPD 状态（USB-C 降速同类现象见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4）。
5. **切换输入后耐心等重建。** 切换后几十秒到数分钟内显示列表为空、出现无名 1080p60 临时屏、虚拟屏从低分辨率重建，都是本机观察到的过渡现象（3.2）。不要在重建期反复按切换键或拔线；以 `spacepro mac display-check --json` 稳定输出和头显画面为准。
6. **三屏是 PICO 互联桌面的分配上限。** 官方与本机均为最多 3 个模拟屏；在三屏已分配时点「添加屏幕」会申请第 4 块虚拟显示器，约 2 秒后创建返回 `-1`。重连后可能只重新订阅其中两块（现场 Display 0 停后只恢复 Display 1/2），当前客户端没有找到选择已分配桌面的入口；验收三屏时要确认三路订阅都在、头显内三块都持续更新【实测：三屏现场记录「三块桌面已分配，头显只用两块」】。
7. **HDCP 与主机分辨率。** 经 HDMI 接 PS5/流媒体设备若黑屏，先在主机设置检查 HDCP（UVC 采集卡场景必须关 HDCP；官方坞为系统级输入管线，是否同样要求待 B12 实测），并可把主机分辨率手动锁定 1080p 做对照【避坑：PITFALLS §3.4 第 2 条】。
8. **供电与散热。** 官方坞可边串流边给计算盒充电【官方】。计算盒（390 g）内置主动散热风扇，两侧风口不要遮挡，不要把它塞进密闭包内长时间满载，否则会高温降频甚至过热关机；长期桌面插电建议让计算盒电池在 50%–80% 区间循环，避免 7×24 小时 100% 满电高温浮充导致鼓包【避坑：PITFALLS §3.4 第 1、5 条】。坞自身的主动风扇与两侧进出风仅见于送测机接线视频描述【调研：[bili-space-pro.md](research/claude-sweep/bili-space-pro.md) 第 2.3 节，烟橙w `BV1jx1izcE2i`】；零售量产批次是否带风扇、风口位置是否一致，待实物到手核对（并入第 8 节矩阵记录）。若使用第三方 PD 坞或 PD 充电器，确认支持 PD 3.0 Fast Role Swap，避免插拔墙电时 VBUS 断电几十毫秒导致 USB 复位、黑屏或硬盘脏卸载【避坑：PITFALLS §3.4 第 1 条】。
9. **保护头显侧光纤。** 头显与计算盒之间的 100 Gbps 聚合光纤在头显本体侧为不可插拔固定连接，日常收纳避免硬折、拉扯线根和小半径死弯，光纤微裂只能返厂【避坑：PITFALLS §3.4 第 5 条】。
10. **区分两类卡顿。** 约每 60 秒一次、几十到数百毫秒的规律微卡，优先排查 macOS AWDL 周期跳频、路由器双频合一/DFS（锁独立 5/6 GHz 非 DFS SSID、信道对齐 149 或串流时暂停 AWDL），见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.5 与 [WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md)；偶发 1–2 秒冻结按第 7 节对时取证。三屏串流叠加 4K 投屏/语音/发现会抢带宽，高码率场景减少并发。
11. **版本与灰度差异。** DP 直连/坞功能在发布初期存在固件、批次与公测节奏差异（公开视频中既有已演示 4K90 的，也有客服称功能未开的矛盾）【调研】。测试前记录 PICO 互联版本（本机基线 Mac 20.6.7）与头显固件版本，升级后重跑矩阵关键行（B13）。
12. **诊断只读、变更需授权。** `spacepro mac display-check`、`system_profiler`、`settings get`、`dumpsys`、`pm list`、`adb devices` 等均为只读；切换输入源、改分辨率、升级固件、提交反馈等改变状态或对外的动作，由使用者本人确认后执行。

---

## 10. 诊断命令速查

| 目的 | 命令 / 操作 | 说明与来源 |
| --- | --- | --- |
| Mac 各屏模式与刷新率 | `spacepro mac display-check --json` | 只读；输出像素、`looks_like` 逻辑尺寸、当前 Hz、同像素可选率、低分辨率高刷模式。见 [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md) |
| 各屏串流订阅与编码区间 | `spacepro mac display-check --stream-status --json` | 对齐显示器清单、启停请求与近 30 秒编码统计 |
| 系统显示清单 / EDID / 链路 | `system_profiler SPDisplaysDataType` | 现场 EDID、TMDS/FRL、显示器名称读数来源 |
| 头显 Wi-Fi 分链快照 | `spacepro wireless status --wifi-only --json` | 需 ADB；输出 MLO 频段/信道/协商速率，不含设备标识。见 [WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md) |
| UVC/USB 协商速率 | `spacepro gaming uvc-check` | 核对 MS2130 等采集卡是 USB3 `5000M` YUY2 还是 USB2 `480M` MJPEG。见 [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) |
| 头显只读设备信息 | `adb devices -l`；`adb shell getprop`；`adb shell dumpsys display`；`adb shell settings get ...`；`adb shell pm list packages` | 仅在需要时由只读 ADB 使用；不做写入/切换 |
| 三屏动态计数与卡顿标记 | 浏览器打开 [../examples/display-cadence/index.html](../examples/display-cadence/index.html)（离线测试卡） | 三窗口分拖三屏，帧号/移动标记对照头显，卡顿点标记本地时间 |
| 官方下载与功能入口 | [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)（桌面端下载、DP 公测、线材推荐）；[线材推荐页](https://www.picoxr.com/cn/software/pico-connect/wire)；[Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro)；[规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) | 官方页面会随版本更新，以最新内容为准 |

---

## 11. 相关文档

- [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) — 2026-12-04 三屏 + 扩展坞现场实测全文（HDMI EDID、USB-C 时间线、编码统计、四条官方反馈、QA 复测表），本指南的主要实测来源。
- [MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md) — `spacepro mac display-check` 输出列与 `--stream-status` 读法。
- [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) — §2.5 AWDL/网络周期卡顿、§3.4 USB-C 外设与官方坞/`DP_IN` 方向避坑、MS2130 采集卡、供电与散热。
- [WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md) — 有线/无线传输、600 Mbps 吞吐测量方法、PICO Connect 与 PDC 互斥。
- [PLAYSTATION_AND_BEYOND_VISION.md](PLAYSTATION_AND_BEYOND_VISION.md) — PS5/Switch/主机接入方案（官方坞、UVC 采集卡、Remote Play）与手柄支持。
- [CONTROLLERS_AND_TRACKERS.md](CONTROLLERS_AND_TRACKERS.md) — 手柄与追踪器接入总览。
- [official/LAUNCH_PUBLIC_FACTS.md](official/LAUNCH_PUBLIC_FACTS.md) — 2026-12-04 逐条核对的官方公开事实与链接表。
- [research/claude-sweep/bili-space-pro.md](research/claude-sweep/bili-space-pro.md) — B 站实测调研第 2.3 节「官方拓展坞与 DP/HDMI/USB-C 用法」（含端口接线、社区实测与待验证项）。
- [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) — 连接主题缺口登记 P07（坞 4K60/90 与 HDMI 30 Hz、停顿根因）、P09（Windows 经坞验收）、P10（本专章任务）。
- [handoff/MASTER_BACKLOG.md](handoff/MASTER_BACKLOG.md) — T30 拓展坞 DP/HDMI/全功能 C 结构化验收任务。

> 本文的实测矩阵第 8 节为开放填写表；完成 B1–B14 后，建议把结果同步到 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) 的「QA 复测清单」，并据 B5/B9/B4 的结果闭环「HDMI 为何锁 4K30」「DP 输入能否 4K90」「USB-C 何时协商原生 DP」三个问题。
