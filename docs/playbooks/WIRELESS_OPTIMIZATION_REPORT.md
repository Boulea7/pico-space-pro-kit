# WiFi7 与无线速率优化报告及无线文档勘误

- 文档日期：2026-12-04（CST）；源调研取证截止约 13:10，本机 CLI 补充核对至 13:25。
- 任务来源：`docs/handoff/INTENT_GAPS_20261204.md` 中 Q23/Q24 的工作流指定交付（本文件为单文件合并交付，含三部分）。
- 设备与环境基线：零售量产国行 PICO Space Pro（型号 B3110 / 代号 swan / 高通 SM8850P / Android 16 SDK 36 / PICO OS 6.3.0，CN 工厂变体）；macOS 开发机（M5 Max Mac Studio，macOS 27）；家庭网络为国行小米三节点 Mesh（原厂拓扑、有线回传）。
- 证据边界：本文只综合本仓文件、仓库外 QA 证据 JSON 与已取证公开网页；撰写过程不运行 adb、不触碰设备与路由器配置。第二部分的变更动作均为授权维护窗口预案，本报告不执行任何网络变更。
- 脱敏约定：不含 IP 地址、设备序列号、凭据与个人信息；局域网地址写作 `<headset-ip>`；`127.0.0.1` 为标准回环地址。
- 来源缩写：【INTENT】`docs/handoff/INTENT_GAPS_20261204.md`；【GAPS-C】`docs/handoff/GAPS_connectivity.md`；【WIRELESS】`docs/WIRELESS_AND_NETWORKING.md`；【PARITY】`docs/WIRED_VS_WIRELESS_PARITY.md`；【STREAM】`docs/research/claude-sweep/streaming-display.md`；【BILI】`docs/research/claude-sweep/bili-space-pro.md`；【DELTA】`docs/research/claude-sweep/DELTA_20261204_PM.md`；【PIT】`docs/PITFALLS_AND_HARDWARE_BUGS.md`；【APJSON】`~/Downloads/PICO-XR-QA-2026-12-04/显示与卡顿/家庭接入点核验.json`；【WIFICLI】同目录 `CLI-wifi.json`；【RTTJSON】同目录 `Mac至头显低负载往返.json`；【SAMPLER】`~/Downloads/PICO-XR-QA-2026-12-04/urgent-wireless-mlo.py`。

## 0. 结论速览

1. **Wi-Fi 7 不等于 6 GHz**。Wi-Fi 7（802.11be）是协议代际，可工作在 2.4/5/6 GHz；本机头显 2026-12-04 采样的 Wi-Fi 标准为 `11be`，但活动链路在 **5 GHz 信道 44（5220 MHz，160 MHz 块）与信道 149（5745 MHz）**，没有 6 GHz 链路（【APJSON】第 88–138 行；【WIFICLI】）。
2. **国行环境 6 GHz 有三重已核实限制**：大陆型号核准频段不含 6 GHz（国无办〔2023〕9 号）；家庭三台国行小米节点均无 6 GHz 射频；头显 CN 变体驱动 6G 信道表为空（【STREAM】结论 9 及来源表 MIIT 链接；【APJSON】Mesh 表；【GAPS-C】P21）。「国行设备 6G 是射频缺失还是地区码隐藏」不能由空信道表单独区分，列【待核】，需 PICO 书面确认。
3. **现环境链路协商能力不低，但有效吞吐从未测量**：ch44 分链 17 样本全程 ACTIVE、RSSI -19~-23 dBm、RX PHY 1441–2401 / TX PHY 1441–2161 Mbps；ch149 虽报 ACTIVE 但 RX/TX 恒 0（无法区分空闲、统计未实现或无载荷）；低负载 ICMP 5 包平均 3.437 ms、零丢包（【APJSON】；【RTTJSON】；【PARITY】§5）。
4. **「握手约 1200」尚未定性**：最可能对应某台 2×2、80 MHz、1024-QAM 客户端的 1201 Mbps 协商档（同 AP 的 M1 Max 80 MHz 恰在 1200 档）或早期 ch44 80 MHz 关联；头显本轮 ch44 已报 1441–2401。需用户告知「1200」出现的界面（路由器终端列表 / 头显 Wi-Fi 详情 / CLI），在此之前不把它当作头显实测值（【GAPS-C】P20；【INTENT】第三节第 10 项）。
5. **600 Mbps 是官方上限口径而非日常码率**：PICO 互联 20.6.7 写明无线 H.264 最高 600 Mbps、USB 有线最高 1000 Mbps，且支持自动码率；已定型的 4K HTTP-FLV 投屏流仅约 15 Mbps，三屏桌面办公实际编码多在 0.2–2.6 Mb/s（【STREAM】结论 1/§二；【PARITY】§5）。
6. **公开渠道无 Space Pro 在 6 GHz 下的端到端实测**；网传「6GHz/600Mbps」案例经普查是官方上限口径、5 GHz/160 MHz 第三方高码率实验（约 1950 Mbps 补丁）与 Wi-Fi 7 路由实测（约 220/300 Mbps）的混合（【BILI】第 18–19、113、388 行）。
7. **速率优化按「备份 → 拆 SSID → 锁信道/频宽 → MLO 策略 → 每步采样 → 回滚」执行**，每步用 `spacepro wireless status --wifi-only --json` 与 46 秒分链采样留证；建议目标（方案设定值，非实测）为 MLO 聚合 PHY 稳定 ≥3000 Mbps 且 ch149 非零（【GAPS-C】P20 阶段 B）。优化从未执行，本文只交付协议与验证命令。
8. **现有无线文档有 12 条勘误/补遗**（见第三节），最严重的是【WIRELESS】把本固件未闭环的 Layer 2 TLS 无线调试写成可用层、开发设置 Activity 组件名错误，以及多处缺少「国行 6 GHz 不可用」与 `parity-check` 命令不存在的边界说明。

---

## 一、WiFi7 与 6GHz 对头显无线串流的影响

### 1.1 先分清三个概念：Wi-Fi 7 协议、6 GHz 频段、MLO 多链路

- **Wi-Fi 7（IEEE 802.11be）是协议代际**，关键特性包括 4096-QAM、320 MHz 信道、多链路操作（MLO）；它可以在 2.4 GHz、5 GHz、6 GHz 任一频段工作。因此「Wi-Fi 7 路由器」不等于「跑在 6 GHz」（【STREAM】§三；【GAPS-C】P21 缺口③把「用户路由器支持 6GHz」与 Wi-Fi 7 混为一谈列为待纠偏）。
- **6 GHz（5925–7125 MHz）是频段资源**，价值在于可用的宽信道（160/320 MHz）与更少干扰；能否使用取决于所在地无线电法规、设备地区版本与 AP 射频三者同时满足（【STREAM】结论 9、§三）。
- **MLO 是把多条链路聚合的机制**：本机采样中头显在 `cmd wifi status` 里同时出现 ch44 与 ch149 两个 `MLO_LINK_STATE_ACTIVE` 链路，Android 顶层 `WifiInfo` 摘要却仍报 2412 MHz、154–286 Mbps 的 2.4 GHz 单值——这是 MLO 多链路下摘要字段歧义，仓库 CLI 已改为按 `affiliated_mlo_links` 分链结构化解析（【APJSON】第 93–137 行；【WIRELESS】§四；【PARITY】§5 台账行）。
- 2026-12-04 的只读采样确认头显与 AP 之间协商标准为 `11be`（Wi-Fi 7），但实际承载链路全部在 5 GHz：ch44 为主信道号（5220 MHz），其 160 MHz 块覆盖 ch36–64；ch149 为 5745 MHz（【SAMPLER】解析逻辑；【APJSON】第 93–121 行）。

### 1.2 中国大陆现环境的三重 6 GHz 限制（均有本机文件或公开网页证据）

1. **法规层**：国家无线电办公室《采用 IEEE 802.11be 技术标准的无线局域网设备型号核准技术要求及测试方法》（国无办〔2023〕9 号，2023-11）援引工信部无〔2021〕129 号，现行核准 WLAN 频段为 2400–2483.5 MHz、5150–5350 MHz、5725–5850 MHz，**未包含 6 GHz（5925–7125 MHz）**。来源：【STREAM】结论 9 与来源表，原文 URL `https://wap.miit.gov.cn/jgsj/wgj/wjfb/art/2023/art_4dd2b029e32e459e84c4a8e8fd5aa809.html`（2026-12-04 取证）。2023 年之后是否有 6 GHz 开放/试点新文件本轮未取得，列【待核】（【STREAM】待验证第 8 项）。
2. **AP 层**：家庭 Mesh 三节点原厂管理接口读数均为 `country_code=CN`、`published_6GHz=false`：主路由 RC01（小米万兆路由器，固件 1.1.56，公布 2.4/5 GHz）；节点 RP04（小米 BE10000 Pro，固件 1.1.7，公布 2.4/5.2/5.8 GHz 三射频，Mesh 上行 transport=wired，控制器 MLO supported/enabled）；节点 RD15（小米 BE3600 2.5G 版，固件 1.0.87，2.4/5 GHz，有线回传）。头显经同次 WLAN IPv4 内存比对匹配到 RP04（【APJSON】第 4–65 行）。公开规格页：RP04 `https://www.mi.com/xiaomi-routers/be-10000-pro/specs`、RD15 `https://www.mi.com/xiaomi-routers/be-3600/specs`（URL 见【APJSON】第 145–150 行）。
3. **头显层**：2026-12-04 只读探针记录头显为 CN 工厂变体（`ro.pxr.factory.config.countryCode=CN`），`dumpsys wifi` 驱动输出 `SupportedChannelListIn6g[]` 为空、`mCountryCodeFromDriverCN`（【GAPS-C】P21 证据段）。PICO 官方规格页则写明无线电为 Wi-Fi 6E/7、2×2 MIMO、2.4/5/6 GHz 三频，脚注「6 GHz 频段使用需参考地区法规」（`https://www.picoxr.com/cn/products/pico-space-pro/specs`；【STREAM】结论 1/来源表；【WIRELESS】§六.1）。

### 1.3 对无线串流的实际影响：能确定什么、不能确定什么

**（1）官方码率口径是天花板，不是现网体验。** PICO 互联（PICO Connect）Space Pro 轨道 20.6.7（2026-12-02 发布）更新说明写明「支持最高 600 Mbps 无线串流码率」「支持自动调节码率」「支持 4K 虚拟显示屏」「支持通过 DP 直连」；产品页给出有线最高 1000 Mbps、单目最高 5K（5184×5184）；发布会回放约 1:07:54（`https://www.bilibili.com/video/BV1d9krzvEfB/?t=4074`）的无线 PCVR 段落对应 H.264 上限 600 Mbps。来源：【STREAM】结论 1、§二与来源表；官方页 `https://www.picoxr.com/cn/software/pico-connect`；【WIRELESS】§六.1。

- 桌面三屏办公流与 PCVR 高码率流不是同一条流：Mac 端 PICO 互联遥测显示三屏配置为 H.265 主屏 49.152 Mb/s@30、两块虚拟屏各 147.456 Mb/s@90（配置合计约 344 Mb/s），静态办公 5 秒加权实际编码产出仅 2.103/0.243/0.299 Mb/s 且降帧；另一 40 秒样本一路 67.8 fps、平均 2.599 Mb/s、主动丢帧 144（【STREAM】§二；`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`；【PARITY】§5）。
- 本仓已定型的会议投屏路径（PicoCast 4K HTTP-FLV → OBS → 投影窗口共享）源端实测为 3840×2160 @ 29.94–30.12 fps、约 15.1–15.3 Mbps、RTT≈16 ms；OBS 接收 30.00 fps、单帧渲染 6.63 ms、输出丢帧 0（【PARITY】§4.5/§5；【WIRELESS】§五；【PIT】§3.5）。该路径码率对 Wi-Fi 压力很小，当前卡顿线索更多在三屏/PCVR 高码率与链路波动。

**（2）现环境 5 GHz/160 MHz + Wi-Fi 7 MLO 的协商能力接近 600 Mbps 目标的物理前提，但「协商速率 ≠ 有效吞吐」。** ch44 单链 RX PHY 峰值 2401 Mbps 对应 2×2、160 MHz、高调制档位；同 AP 旁证显示其他客户端可持续 1.0–1.1 Gbps，一台 Windows 终端 MLO 四流 LAN iperf 实测 1007–1042 Mbps、重传率 14.6%；2026-12-01 同一 RP04 上 Windows WLAN API 读到 ch44 160 + ch149 80 的协商速率 4323.6 Mbps（【PARITY】§5；【GAPS-C】P20/P21；【APJSON】第 139–143、151–174 行）。但头显自身从未做过受控吞吐：设备无 iperf，唯一网络性能数据是 5 个低负载 ICMP 包（平均 3.437 ms）（【RTTJSON】；【GAPS-C】P20 缺口②）。因此「ch44 已能稳定承载 600 Mbps 串流」在本文只能写为**理论可行、余量待实测**。

**（3）公开学术与工程基准给出预算参考（非本机实测）。** 真实 ALVR/HEVC 流量研究：100 Mbps/90 fps 模型下 Wi-Fi 7 MLO 相对单链路显著提升容量（仿真仅建模 5 GHz）；真实 HEVC 4K60 片源中 60 Mbps 即可达 VMAF≈90，可接受阈值为帧丢失率 ≤1%、视频帧往返 VF-RTT ≤33 ms、运动到光子 <50 ms，且 0.01% 丢包可放大为约 1% 帧丢失（arXiv:2407.05802 `https://arxiv.org/html/2407.05802`；arXiv:2601.16950 `https://arxiv.org/abs/2601.16950`；【STREAM】§二）。ALVR 官方 Wiki 的保守起点是 PC 有线 + 5 GHz/ax 160 MHz + 100% 分辨率 + 30 Mbit/s CBR，并明确码率越高延迟越高（`https://github.com/alvr-org/ALVR/wiki/Information-and-Recommendations`）。这些阈值用于设定本机 A/B 判据，不能替代 Space Pro 加具体 AP 的真机测量。

**（4）中文社区案例纠偏（2026-12-04 两轮 260+/654 视频普查）。**

- 未找到任何 Space Pro 在 6 GHz 频段下的码率/延迟专项实测；B 站「6GHz/600Mbps」类记忆由三类材料混合而成：①官方 600 Mbps 上限口径；②硬核实测视频 `BV1nH1BzrEM4` 的高码率实验——其无线方案明确使用 **5 GHz/160 MHz**，用电脑端补丁把 H.264 拉到约 1950 Mbps，口述「6GHz 频宽余量很紧、优先 Wi-Fi 7」（该口述来自 AI 字幕，存在同音错字，需回看原片，标【待核】）；③科技美学 `BV17DkrzBEfH` 在 Wi-Fi 7 路由器下测 Steam Link 10 分钟平均码率约 220 Mbps、PICO 互联约 300 Mbps（【BILI】第 18–19、113、309、388 行）。
- 第三方屏摄基线：`BV1ci1vzvEH1` 实测 300 Mbps HEVC 无线总延迟约 22 ms、解码约 5 ms，同视频称 Space Pro 约 20 ms/1–2 ms；属屏摄第三方口径，本仓未复测（【BILI】第 18 行；【PARITY】§5）。
- 第三方「解限」工具风险：社区工具 PicoStreamingSet（视频 `BV1u818zPEvg`、`BV1Mh1TzNEr4`）针对旧版 PICO Connect 解除 H.265/AV1 150 Mbps 旧上限；其简介仓库 `https://github.com/LRB1230/PicoStreamingSet` 与作者账号在 2026-12-04 经 GitHub API 均返回 404，不能视为当前可下载的可靠依赖；同类存活工具为 `https://github.com/Kill11/PicoStreamingMicrophoneKeeper`（【BILI】第 69、312–313、394 行）。约 1950 Mbps 一类补丁属非官方修改，可能带来解码延迟上升（字幕称 HEVC/AV1 超 700 Mbps 见 30+ ms 解码延迟）、发热、续航与稳定性/条款风险；本文只列为风险实验路线，不建议在参赛/验收链路使用（【GAPS-C】P21 路线 B；【BILI】第 63、312 行）。

### 1.4 真 6 GHz 验证的前置条件与 A/B 矩阵（路线 C，当前不可执行）

要取得 Space Pro 在 6 GHz 下的可信数据，需同时满足：①境外地区版本/地区码的 Space Pro（官方称海外 2027 年起发售，见【STREAM】来源表 Road to VR `https://roadtovr.com/pico-space-pro-launch-date-specs-price/`）；②当地法规允许 6 GHz WLAN 的合规 AP 与信道；③头显与 AP 均确认工作在 6 GHz（以 `spacepro wireless status --wifi-only --json` 的 `affiliated_mlo_links` 频段字段与 `dumpsys wifi` 信道表交叉确认）；④串流主机有线接入；⑤同条件 A/B：5 GHz ch44/160 对 6 GHz 同频宽对 MLO 聚合，各跑 60–120 秒受控负载与同一动态画面，记录 PHY、有效吞吐、丢包、抖动、串流码率、帧率与延迟（方法见第二部分与【PARITY】§8）。在国行设备上，可先向 PICO 书面确认「CN 变体 6G 信道表为空」是射频硬件缺失还是地区码隐藏（已列入 Q26 网络反馈三条之一，【INTENT】Q26；【GAPS-C】P21 缺口⑤）。

### 1.5 本部分待核清单

- 「握手 1200」的查看界面与对应客户端（需用户确认）；
- 国无办〔2023〕9 号之后大陆 6 GHz WLAN 政策/试点是否有新文件；
- 国行 Space Pro 6 GHz 能力的官方书面口径；
- `BV1nH1BzrEM4` 中 1950 Mbps 与「6GHz 余量紧」口述的原片字幕/画面复核；
- 头显在 ch44/160 与 ch149 上的受控 TCP/UDP 吞吐、丢包、抖动（Q25 工具与授权窗口）；
- ch149 链路速率恒 0 的原因（空闲/统计/未承载）、DFS 雷达事件与 Mesh 漫游跳变日志。

---

## 二、速率优化清单（路由器 / 信道 / MLO / DFS / 有线回程，每条附验证命令）

> 执行边界：以下 2.1–2.6 是授权维护窗口的操作预案，本报告撰写时未执行任何变更。按【INTENT】第三节第 10 项与本机协作规则，网络变更前须先在路由器管理界面导出三节点配置备份；家庭网络存在多流程并发，网络配置保持单一写入者（建议由持有小米管理接口上下文的执行者在授权窗口操作，Agent 只做只读采样与前后对照）。命令中 `<headset-ip>` 可用以下只读命令取得（【PARITY】§8.6）：
> `adb -s 127.0.0.1:15555 shell "ip -4 -o addr show wlan0 | awk '{split(\$4,a,\"/\"); print a[1]; exit}'" | tr -d '\r'`

### 2.0 先建测量基线（只读，任何变更前各跑一次并存证）

```bash
# A. 仓库 CLI：结构化 MLO 分链指标（band_source=active_mlo 时以 affiliated_mlo_links 为准）
spacepro wireless status --wifi-only --json | tee baseline-wifi.json

# B. 设备原生 Wi-Fi 状态（SAMPLER 脚本即解析此输出；经 tailcat 环回 ADB）
adb -s 127.0.0.1:15555 shell cmd wifi status | tee baseline-cmd-wifi.txt

# C. 46 秒、17 样本分链时间序列采样（仓库外 QA 脚本，依赖同目录 day4-device.py；
#    产物 urgent-wifi-mlo.json；Q25 计划产品化为 `spacepro wifi sample`）
python3 ~/Downloads/PICO-XR-QA-2026-12-04/urgent-wireless-mlo.py

# D. Mac 侧 Wi-Fi 关联信道/频宽/协商速率（无需 sudo）
system_profiler SPAirPortDataType | tee baseline-mac-wifi.txt
# 可选：更详细链路信息（部分 macOS 版本需要 sudo）
sudo wdutil info

# E. 到头显的 RTT 与丢包（把 <headset-ip> 换成实测地址）
ping -c 50 <headset-ip> | tee baseline-ping.txt

# F. 监听端口替代探针（绕过 tls_status.go 的 strtonum 缺陷，见勘误 E4）
adb -s 127.0.0.1:15555 shell 'ss -ltn 2>/dev/null | grep -E "2222|3342|5555"'
```

基线判读要点：①`affiliated_mlo_links` 中每条 ACTIVE 链路的频段/信道/RSSI/RX-TX PHY；②顶层 `reported_frequency_mhz` 与分链不一致时以分链为准（【WIRELESS】§四）；③记录 Mac `en0` 是否有线（`ifconfig en0 | grep media` 应见 `10Gbase-T` 之类）与辅助 Wi-Fi 接口信道；④采样窗口内同时抓 DFS/漫游事件（见 2.3）。

### 2.1 路由器：导出配置备份与现状快照（变更前强制）

- **动作**：在小米路由器管理界面/原厂管理接口导出 RC01、RP04、RD15 三节点配置（或逐项记录：SSID 与频段绑定、双频合一/Smart Connect 开关、信道、频宽、MLO 开关、Mesh 回传方式、地区码）；核对固件版本（2026-12-04 实测 RC01 1.1.56 / RP04 1.1.7 / RD15 1.0.87，【APJSON】）。
- **依据**：本轮审计无任何路由器写配置/备份/回滚记录，核查方明确「不改网络」（【GAPS-C】P20 证据）；本机规则要求改网络前保存备份及回滚位置。
- **验证命令（只读）**：配置导出文件落盘后记录路径与校验和；现状快照用 2.0 的 A/B/D；路由器侧可复用采集【APJSON】的原厂只读接口（`topo_graph`、`devicelist`、`get_hostap_mlo`）重新拉取，与 `家庭接入点核验.json` 比对。
- **回滚**：用导出的配置备份在管理界面恢复；若该型号不支持配置导出，逐项记录的原始设置即手工回滚清单。

### 2.2 路由器：拆分 2.4/5 GHz SSID，关闭双频合一

- **动作**：把当前 2.4 GHz 与两段 5 GHz（RP04 的 5.2/5.8）的同名 SSID 拆为独立 SSID（命名由用户决定，本文不记录真实 SSID）；关闭「双频合一/Smart Connect/频段导航」；头显在 Wi-Fi 设置中只连接 5 GHz 专用 SSID 并保存；2.4G SSID 留给 IoT 与旧设备。**MLO 边界**：RP04 的 5.2G（ch44）与 5.8G（ch149）双 5G 链路若要保留 MLO 聚合，应维持同一 MLO 组/同一 SSID 配置（小米 BE10000 Pro「双 5GHz MLO」为公开特性，规格页见【APJSON】来源）；即「拆的是 2.4G 与 5G 之间的合一，不是把两条 5G 链路拆开」（【GAPS-C】P20 阶段 B：拆 2.4/5G SSID，5.2+5.8 保留 MLO）。
- **依据**：【PIT】§2.5 记录路由器在信号轻微抖动时把 Space Pro 从 5 GHz（2401 Mbps/160）静默踢回 2.4 GHz（137–258 Mbps），叠加串流即马赛克/延迟暴涨；本轮采样顶层摘要仍出现 2412 MHz/154–286 Mbps 的 2.4G 歧义值（【APJSON】）。
- **验证命令**：

```bash
spacepro wireless status --wifi-only --json | python3 -c 'import json,sys; d=json.load(sys.stdin)["data"]["wifi"]; print(d["band_source"], d.get("frequency_mhz"), d.get("link_speed_mbps")); [print(l["state"], l["band"], l["channel"], l["rx_phy_mbps"], l["tx_phy_mbps"], l["rssi_dbm"]) for l in d.get("affiliated_mlo_links",[])]'
# 连续 3 轮、间隔约 30 s，确认活动链路不再出现 2412 MHz 段
```

- **通过判据**：`band_source=active_mlo`；活动分链全部在 5 GHz（5220/5745 等）；46 秒采样中无 2.4G 活动链；头显不发生频段回跳。
- **回滚**：恢复双频合一与原同名 SSID 配置，头显重新选择原网络。

### 2.3 信道与频宽：ch44/160 与 ch149/80 的取舍，DFS 与 AWDL 排查

- **现状信道画像**：头显主活动链在 ch44（5220 MHz），Mac 辅助 Wi-Fi 接口同信道读到 160 MHz 频宽、TX PHY 2401；ch149（5745 MHz）链路 ACTIVE 但速率恒 0、RSSI -50 dBm（【APJSON】；【WIFICLI】）。
- **DFS 约束（关键细化）**：5 GHz ch52–144 属 DFS 信道（【PIT】§2.5）。ch44 虽是主信道号，但 160 MHz 块覆盖 ch36–64（约 5170–5330 MHz），其中 ch52–64 在 DFS 段内——即「锁 ch44 + 160 MHz」并非完全避开 DFS；遇到雷达脉冲会触发 CAC/静默与信道迁移，表现为串流断线或秒级卡顿（【GAPS-C】P20 缺口⑥；信道频率按 5 MHz 信道间隔换算，频段依据【STREAM】引 MIIT 文件）。
- **两个候选档位（授权窗口逐档 A/B）**：
  - 档位 A（冲带宽）：RP04 锁 ch44、频宽 160 MHz，接受 DFS 风险；在路由器日志查看 DFS/雷达事件，采样窗口内确认无雷达事件与 CSA 迁移。
  - 档位 B（求稳定）：若 A 出现 DFS 退避或迁移，把 5.8G 高段锁 ch149（5745 MHz）、频宽 80 MHz（80 MHz 块覆盖 ch149–161，约 5735–5815 MHz，落在大陆核准 5725–5850 MHz 内），该段非 DFS；代价是单链 PHY 上限约 1201 Mbps（2×2、80 MHz、1024-QAM 档）。低段 ch36–48 的 80 MHz 块（ch36–48）位于 5150–5350 核准段；具体可选信道/频宽以路由器地区码与管理界面实际列表为准（【待核】）。
- **DFS/漫游事件只读验证**：

```bash
# 头显日志中的 DFS/雷达/信道切换/漫游事件（只读；-d 为环形缓冲）
adb -s 127.0.0.1:15555 logcat -d -t 4000 2>/dev/null | grep -iE "dfs|radar|cac|channel.?switch|CSA|roam|mlo|link.?change" | tail -80
# 设备当前 Wi-Fi 详情（频率/速率/RSSI）
adb -s 127.0.0.1:15555 shell dumpsys wifi | grep -iE "mWifiInfo|Frequency|Link speed|RSSI|Tx Link|Rx Link" | head -30
```

- **macOS AWDL 60 秒周期卡顿**：AWDL 约每 60 秒把 Mac Wi-Fi 射频切到 ch149/ch44 扫描，造成几十至数百毫秒周期抖动（【PIT】§2.5）。零副作用首选是把路由器工作信道固定在 ch149 或 ch44，使 AWDL 扫描不离开工作信道（可与档位 A/B 叠加）；临时强控仅在录制/比赛窗口使用：

```bash
ifconfig awdl0                 # 只读查看 AWDL 接口状态
sudo ifconfig awdl0 down       # 仅低延迟窗口执行；期间 AirDrop/Sidecar/通用控制/Apple Watch 解锁不可用
sudo ifconfig awdl0 up         # 窗口结束立即恢复
```

- **验证命令与判据**：每档运行 2.0 的 C（46 秒采样）与 E（50 包 ping）加上述 logcat 过滤；通过判据：采样期信道号不变、无 DFS/CSA/roam 事件、ping 无 >100 ms 尖峰或周期性丢包、串流验收无 60 秒周期卡顿。

### 2.4 MLO：让两条 5G 链路都实际承载

- **现状问题**：控制器 MLO 已 supported+enabled，头显两条链路状态均 ACTIVE，但 ch149 的 RX/TX PHY 17 个样本全为 0；证据文件明确「零值不能区分空闲、统计未实现或无实际载荷，无法据此计算两条链路同时承载的业务吞吐」（【APJSON】第 137 行）。
- **动作（授权窗口）**：①在 RP04 管理界面确认双 5G MLO 组配置（ch44/160 与 ch149/80）且头显加入同一 MLO 关联；②若路由器有 MLO/链路聚合/双频并发开关，按官方默认开启并记录；③在头显侧产生真实流量（串流或打流）时再采样，避免空闲链路零速率误判；④若 ch149 在有载荷时仍恒 0，记录为 MLO 第二链路未承载，转路由器固件/厂商反馈（可并入 Q26 网络反馈包）。
- **验证命令**：

```bash
# 有流量窗口内连续采样（SAMPLER 每约 2.6 s 一轮、共 46 s），脚本末尾打印分信道 min/max 与接口计数器增量
python3 ~/Downloads/PICO-XR-QA-2026-12-04/urgent-wireless-mlo.py
# 期望 JSON 中 ch149 出现非零 rx/tx_phy_mbps 且 state=ACTIVE
spacepro wireless status --wifi-only --json
```

- **目标值（方案设定，不是实测承诺）**：【GAPS-C】P20 阶段 B 设定「目标 MLO 聚合稳定 ≥3000 Mbps、ch149 非零」。工程上 ch44/160 高调制单链约 2401 加 ch149/80 约 1201 的 PHY 上限组合为该目标提供空间，但 MLO 聚合速率的呈现口径随厂商/Android 版本不同，**验收必须以受控有效吞吐（iperf/打流）为准，PHY 聚合只作链路层参考**。Q25 的 `spacepro wireless throughput`（Mac iperf3 服务端加头显静态 Go bench，TCP 单/四流加 600 Mbps UDP）落地前，可用 `adb push/pull` 100 MB 计时作替代口径（【PARITY】§4.3；【GAPS-C】P20/Q25）。

### 2.5 有线回程与主机有线接入

- **现状（已核实）**：Mesh 两子节点 RP04/RD15 的 `mesh_uplink.transport` 均为 `wired`（原厂拓扑读数，协商速率字段为 null）；Mac 默认路由经 `en0`、媒体为 `10Gbase-T` 全双工，到頭显路由 on-link（【APJSON】第 22–44、68–77 行）。即 AP 间回程与 Mac 接入段已是有线/万兆档，无线优化瓶颈在头显空口与 AP 调度，不在 Mesh 无线回传。
- **动作**：①在路由器拓扑/端口统计页核对 RP04、RD15 上联端口实际协商速率（千兆/2.5G/10G）与错包计数；②串流主机（Mac 或 Windows PC）一律有线以太网接同一台路由器/交换机——ALVR 官方建议 PC 有线加 5 GHz ax 160 MHz（【STREAM】来源表 ALVR Wiki）；PICO 互联 PCVR 官方系统要求为 Windows 10 22H2+ 与 GTX 1060/RX 480 级显卡（【STREAM】§四表）；③Mac 侧确认串流流量走有线 `en0` 而非辅助 Wi-Fi 接口 `en1`（本轮 en1 为 802.11be/ch44/160 辅助 WLAN）。
- **验证命令**：

```bash
ifconfig en0 | grep -E "status|media"                    # 期望 media: 10Gbase-T <full-duplex>
route -n get <headset-ip> | grep -E "interface|flags"    # 期望 interface: en0（有线）
networksetup -listallhardwareports | grep -A2 -i ethernet
# macOS 27 自带 Apple 版 iperf3：/usr/bin/iperf3-darwin（--version 报 iperf 3.8.1 / Apple iperf3-135）；
# 若另装 Homebrew iperf3 则可直接用 iperf3；有线 Mac 起服务端做对照打流
iperf3-darwin -s
# 头显暂无 iperf；Q25 工具落地前用 ADB 计时替代（注意含 ADB 协议开销，不等于纯 TCP 吞吐）
time adb -s 127.0.0.1:15555 push /tmp/parity-100m.bin /data/local/tmp/parity-100m.bin
```

- **判据**：主机到 AP 为千兆及以上有线协商；`route get` 走有线接口；同条件下「有线主机→ch44 头显」与「Wi-Fi 主机→同 AP」的 iperf/ADB 计时有可重复对照。

### 2.6 串流参数与业务侧配合

- **码率档位循序渐进**：会议/FLV 路径保持现有 4K30/约 15 Mbps 定型配置即可（【WIRELESS】§五）；PICO 互联 PCVR 先以第三方实测较稳的均衡档（HEVC 约 300 Mbps，对应屏摄总延迟约 22 ms，【BILI】）做基线，再在网络采样支持下试官方 600 Mbps 上限档；不要直接使用约 1950 Mbps 第三方解限作为验收配置（风险见 §1.3(4)）。
- **互斥前提**：采样/串流窗口前退出 PICO Connect 与 PDC 1.5.1，避免 PicoCast 单路独占返回业务码 `-2 somebody playing` / `-4 retry`（【PARITY】§4.5；【WIRELESS】§五.5）。
- **macOS 本地网络权限**：OBS 等 App 直连 `<headset-ip>:3342` 需在系统设置→隐私与安全性→本地网络授权并重启 OBS；走 `127.0.0.1:13342` tailcat 环回不受此墙影响（【WIRELESS】§五.3；【PARITY】坑 #2）。
- **测量窗口纪律**：每档变更后静置 2–3 分钟再采 60–120 秒；同一时段不并行切换 FlClash、不开三屏会话与其他大流量；证据 JSON 脱敏后再入仓，过 `bash scripts/zero-leak-audit.sh`。

### 2.7 分步优化协议与回滚矩阵

| 步骤 | 变更（需授权） | 变更后采样 | 通过判据 | 回滚动作 |
| --- | --- | --- | --- | --- |
| S0 | 导出三节点路由器配置备份；记录现状 | 2.0 全套基线 JSON | 备份文件可读、基线齐全 | 无需回滚 |
| S1 | 拆 2.4G/5G SSID、关双频合一；两条 5G 保留 MLO | status JSON 三轮 + 46 s 采样 + ping 50 | 活动链全在 5 GHz、无频段回跳、RTT 稳定 | 恢复原 SSID/合一配置或导入备份 |
| S2 | 锁 ch44/160（档位 A） | 46 s 采样 + logcat DFS + ping | 信道不变、无 DFS/CSA、无周期卡顿 | 信道改回自动或原信道 |
| S3 | 若 S2 有 DFS/迁移，改 ch149/80 非 DFS（档位 B） | 同上加串流 60 s 验收 | 零 DFS 事件、帧率/卡顿达标 | 恢复 ch44/160 或自动 |
| S4 | 有载荷下验证 MLO 双链路；必要时调 MLO 开关 | 采样加 iperf/ADB 吞吐对照 | ch149 非零；聚合向 ≥3000 PHY 目标靠拢且有效吞吐达标 | 恢复 MLO 原配置 |
| S5 | （可选）窗口内 `awdl0 down` 对照 60 s 周期卡顿 | ping/串流对照 | 周期尖峰消失即证明 AWDL 成因 | 立即 `sudo ifconfig awdl0 up` |
| S6 | 归档脱敏 JSON/命令输出，回填【PARITY】§5 台账 | zero-leak 扫描 | 无 IP/序列号/SSID/凭据 | — |

任何一步出现串流中断、设备失联或路由器管理异常，先按该步回滚；SSID 变更导致 LAN 不可达时，控制面可用 USB 3 秒 `make wireless-bootstrap` 或不依赖 LAN SSID 的 tailcat 环回恢复（【WIRELESS】Layer 1/4；【PARITY】§8.8 拔线终验）。

---

## 三、现有无线文档勘误清单（逐条：文档段落 → 冲突证据 → 修订要求）

> 勘误基准日 2026-12-04；证据以当日只读复核与本仓 handoff 对账为准。本任务只指定本报告一个输出文件，故不直接改写原文档；建议后续按 Q24/Q18 以 docs-only PR 回写。

**E1（严重）【WIRELESS】第二节 Mermaid 架构图 L2 节点（第 31 行）、四层矩阵 Layer 2 行（第 48 行）、「Layer 2」专节（第 85–137 行）把 Android 16 TLS 无线调试写成可用层。**

- 原文口径：L2 =「隐藏 AOSP 设置 Intent + `adb_wifi_enabled=1` + 动态 `service.adb.tls.port` + mDNS」；矩阵称 Layer 2「可纯头显 UI 配对」，重启后「重新开启 `adb_wifi_enabled=1` 并查询 `service.adb.tls.port`」即可恢复。
- 冲突新证据：2026-12-04 live 只读复核——`android.settings.WIRELESS_DEBUGGING_SETTINGS` Action 返回 No activity found；`settings get global adb_wifi_enabled` 为 `0`；`getprop service.adb.tls.port` 为空；`adb mdns services` 为空；`adb pair` 闭环从未执行（配对码需头显 UI，`tls-enable` 写设置从未执行）（【GAPS-C】P12 证据/缺口②；【INTENT】§四.3）。【PARITY】§2 的 C2 行（第 33 行）与坑 #8（第 285 行）已正确降级为「本固件未闭环」。
- 修订要求：把 Layer 2 整体降级为「本固件未闭环备选/探测路径」，架构图 L2 改虚线并标注否定探针日期与四项值；明确当前免线主线是 Layer 1（`adb tcpip 5555`）加 Layer 4 tailcat 环回（`127.0.0.1:15555/12222/13342`）；Layer 2 只有在用户头显窗口按 `spacepro wireless probe-settings --launch` 加配对码加 `adb pair` 验证后才能改回「可用」。

**E2（严重）【WIRELESS】Layer 2 探测命令第 94 行与路径 3 第 111 行的组件名 `com.android.settings/.Settings$DevelopmentSettingsDashboardActivity` 有误。**

- 冲突证据：该组件 `resolve-activity`/`am start` 实测 No activity；【GAPS-C】P12 缺口⑤记录正确组件应为 `com.android.settings/.Settings$DevelopmentSettingsActivity`（2026-12-04 只读复核）。
- 修订要求：替换组件名，并在授权窗口用 `adb shell cmd package resolve-activity -n com.android.settings/.Settings$DevelopmentSettingsActivity` 复核；第 92 行 `android.settings.APPLICATION_DEVELOPMENT_SETTINGS` 与路径 1 的 `com.android.settings/.SubSettings` 加 `WirelessDebuggingFragment` 未被否定探针直接证伪，但同样未完成真机闭环，应统一标注「待窗口验证」，不得作为已验证命令排版。

**E3（中）【WIRELESS】第 125–137 行把 `settings put global adb_wifi_enabled 1` 与 TLS 端口/mDNS 发现写成可执行开启流程，注释称「ADB shell UID 2000 具备 WRITE_SECURE_SETTINGS」。**

- 冲突证据：本次审计从未执行该写入（【GAPS-C】P12 缺口②）；同日探针显示开关值为 0、TLS 端口空、mDNS 空，说明在本 OEM 固件上该链路未建立。另 `adb_wifi_enabled` 属 global 表，shell 对 global/secure 的写权限依据不同，注释以 `WRITE_SECURE_SETTINGS` 作为该命令权限依据不准确。
- 修订要求：把该段改为「未在本固件验证的写入步骤」，并给出执行后三项复核（`settings get global adb_wifi_enabled`、`getprop service.adb.tls.port`、`adb mdns services`）；任一为空即判定 OEM 裁剪/入口折叠，回退 Layer 1/tailcat 主线。

**E4（中）【WIRELESS】§四（第 244–263 行）把 `spacepro wireless status --wifi-only --json` 作为完整可靠诊断入口，但未提示同命令端口/TLS 解析的已知缺陷。**

- 冲突证据：`internal/wireless/tls_status.go` 的 `/proc/net/tcp` 解析内联使用 gawk 专有 `strtonum`，设备 toybox awk 报 `calling undefined function strtonum` 且错误被吞，`listening_ports` 可能恒为 null；2026-12-04 只读复现属实（【PARITY】§4.8 第 242 行；【GAPS-C】P12 缺口④；【INTENT】§四.3）。本机 2026-12-04 13:25 实测已装 `spacepro` 仍为 v0.3.0。
- 修订要求：§四补「已知缺陷与替代命令」：`adb shell 'ss -ltn 2>/dev/null | grep -E "2222|3342|5555"'`（同日实测设备 `/system/bin/ss` 可列出 `*:2222`、`*:5555`）或手工转换 `/proc/net/tcp` 十六进制端口；并说明 Wi-Fi 分链指标走独立解析（与【SAMPLER】直接解析 `cmd wifi status` 的结果一致），不受该 awk 缺陷影响。Q23 修复合入后移除该注记。

**E5（中）【WIRELESS】§六.1 规格表「无线与 PCVR」行（第 341 行）与 §四 FAQ（第 259 行）缺少国行 6 GHz 不可用的限定，易把「Wi-Fi 6E/7 三频规格」误读为「国行可跑 6 GHz」。**

- 补充证据：见本报告 §1.2 三重限制（MIIT 核准频段不含 6 GHz；国行三节点 AP 无 6G 射频；头显 CN 变体 `SupportedChannelListIn6g[]` 空）（【STREAM】结论 9；【APJSON】；【GAPS-C】P21）。
- 修订要求：在规格行与 FAQ「Wi-Fi 7 现在是否跑在 6 GHz？」答案中补 2026-12-04 本机实测结论与日期，并把「国行 6G 是射频缺失还是地区码隐藏待官方书面确认」列为待核；官方规格页地区法规脚注保留链接。

**E6（低-中）【WIRELESS】§五方式 B 的 USB 环回示例（第 280–281 行）使用 `adb forward tcp:13342 tcp:3342`，与 tailcat 常驻桥默认本地端口 13342 冲突。**

- 冲突证据：Mac LaunchAgent `com.boulea7.spacepro-wireless` 常驻 `tailcat forward` 监听 `127.0.0.1:{15555,12222,13342}`，端口常量在 `internal/wireless/bridge.go`（【PARITY】端口地图第 36–42 行；§4.5 阶段 A 改用 13343 避免冲突；【GAPS-C】P15）。
- 修订要求：USB 对照示例改用 13343（或先 `nc -G 2 -z 127.0.0.1 13342` 确认常驻桥），并说明 13342 是 tailcat 桥到设备 3342 的常驻映射。

**E7（低）【WIRELESS】§六.1 码率口径（第 341 行）只写「H.264 无线最高 600 Mbps / USB 有线最高 1000 Mbps」，未标注编码/版本边界与社区不同档位。**

- 补充证据：600/1000 是 PICO 互联 20.6.7 Space Pro 轨道官方上限（H.264 口径，【STREAM】结论 1）；社区实测另有 H.264 约 1000、H.265/AV1 600（`BV1nH1BzrEM4`，AI 字幕待核）、旧版 1.0.6.6 滑块 150（`BV1u818zPEvg`）、第三方补丁约 1950 等口径（【BILI】第 18、112、309 行）；PicoStreamingSet 仓库 2026-12-04 已 404（【BILI】第 394 行）。
- 修订要求：加口径边界——官方上限非日常码率、随自动码率与网络变化；第三方档位/解限不属官方支持且工具链接已失效，引用按「官方标称 / 个人实测 / 第三方补丁」分级。

**E8（中）【TOOLCHAIN_AND_WORKFLOWS.md】§4.3 第 141 行「路径 A（免插线直接配对）」把原生无线调试配对写成可直接照做的常规路径。**

- 冲突证据：与 E1 同一否定探针结果；该路径在本固件从未闭环，PICO OS 6 设置入口折叠（【GAPS-C】P12；【INTENT】Q24）。
- 修订要求：标注「2026-12-04 探针未通过、待用户头显窗口验证」；把路径 B（`make wireless-bootstrap`，Layer 1 加 tailcat）列为当前唯一已多次实测的完全拔线主线。同节第 139 行「强烈建议将头显锁定到 5 GHz / 6 GHz 频段」同步改为「锁定 5 GHz 非降级频段；6 GHz 仅在合规地区版本加合规 AP 下成立」。

**E9（低）【README.md】第 220 行文档索引把 WIRELESS 概括为四层持久化，且将「Wireless Debugging TLS intents」列为第二层，无未闭环标注。**

- 冲突证据：同 E1。README 是公开仓入口，读者会据此认为 Layer 2 可用。
- 修订要求：索引描述加「Layer 2 TLS 无线调试在本固件 2026-12-04 否定探针下未闭环，以 `docs/playbooks/WIRELESS_OPTIMIZATION_REPORT.md` 第三节勘误为准」。README 第 130 行 `spacepro doctor` 的「2.4 vs 5/6 GHz band」检查描述与现状不冲突，无需改。

**E10（引用一致性）`spacepro wireless parity-check` 在多份文档中被引用，但已装 CLI v0.3.0 无此子命令、`wireless up` 也无 `--watch` 标志。**

- 证据：【PARITY】§1 结论 6 与 §9 已明确「目前不存在」并给出规格草案（注册子命令为 bootstrap/bridge-install/up/doctor/status/ssh/tailcat-shell/reverse-tunnel/probe-settings/tls-enable/flclash）；【INTENT】§四.3 与 Q23 指出 PARITY 与 E6.5 材料引用该命令；本机 2026-12-04 13:25 运行 `spacepro wireless --help` 与 `spacepro wireless up --help` 实测：Available Commands 无 `parity-check`，`up` 标志无 `--watch`。
- 修订要求：所有把 `parity-check` 当作已实现命令的脚本/文档（含 E6.5 对应能力清单材料、`docs/handoff/GAPS_kit-cli-docs.md` M10 的提案语境）统一标注「Q23 待实现」；Q23 合入并重建 bin 前，验收以【PARITY】§8 手工 Runbook 为准；本报告不把该命令列为可用验证手段。

**E11（细化）【PIT】§2.5 第 209 行 DFS 解法「锁非 DFS 信道（低段 36–48 或高段 149–161）」未区分频宽，可能误导在 ch44 开 160 MHz 以为避开 DFS。**

- 补充证据：ch44 主信道的 160 MHz 块覆盖 ch36–64，含 DFS ch52–64（【GAPS-C】P20 缺口⑥）；要完全避开 DFS，5 GHz 非 DFS 段宽信道只能到约 80 MHz（ch149 块 ch149–161）（换算见本报告 §2.3，频段依据【STREAM】引 MIIT 文件）。
- 修订要求：在 §2.5 补「频宽-信道-DFS」对照与本报告 §2.3 的两档 A/B；「优先使用 6 GHz」作为合规地区长期选项保留，但在大陆现环境标注不可用。

**E12（状态同步）文档与调研的时点差。**

- 【DELTA】§2.1 与 §4 记录截至 2026-12-04 13:10 未见 11-27 后 PICO OS 6.x 更新公告或独立已知问题页，6.3.4 发布说明修复为当前最新官方修复记录；本报告设备读数来自 2026-12-04 01:00–01:52 与 13:00–13:15 两个只读窗口，路由器/设备状态在并发流程中可能变化。
- 修订要求：后续回写文档统一标注测量日期与版本（CLI 0.3.0、PICO OS 6.3.0、PICO Connect 20.6.7），优化前后对照必须同版本同条件。

## 四、来源与边界

**本仓文件（仓库相对路径）**：`docs/handoff/INTENT_GAPS_20261204.md`（Q23/Q24、§四冲突对账）、`docs/handoff/GAPS_connectivity.md`（P12/P20/P21）、`docs/WIRELESS_AND_NETWORKING.md`、`docs/WIRED_VS_WIRELESS_PARITY.md`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`（§2.5/§3.5）、`docs/TOOLCHAIN_AND_WORKFLOWS.md`（§4.3）、`README.md`（第 130、220 行）、`docs/research/claude-sweep/streaming-display.md`、`docs/research/claude-sweep/bili-space-pro.md`、`docs/research/claude-sweep/DELTA_20261204_PM.md`、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`。

**仓库外本机证据（只读 QA 目录）**：`~/Downloads/PICO-XR-QA-2026-12-04/显示与卡顿/家庭接入点核验.json`、`CLI-wifi.json`、`Mac至头显低负载往返.json`；`~/Downloads/PICO-XR-QA-2026-12-04/urgent-wireless-mlo.py` 及其产物 `urgent-wifi-mlo.json`。

**公开网页（2026-12-04 调研取证，完整要点见【STREAM】/【BILI】来源表）**：MIIT 国无办〔2023〕9 号文件页 `https://wap.miit.gov.cn/jgsj/wgj/wjfb/art/2023/art_4dd2b029e32e459e84c4a8e8fd5aa809.html`；PICO Space Pro 规格页 `https://www.picoxr.com/cn/products/pico-space-pro/specs` 与 PICO 互联页 `https://www.picoxr.com/cn/software/pico-connect`；小米 BE10000 Pro/BE3600 规格页；ALVR GitHub 与 Wiki；arXiv:2407.05802、arXiv:2601.16950；B 站视频 BV1d9krzvEfB、BV1nH1BzrEM4、BV17DkrzBEfH、BV1ci1vzvEH1、BV1u818zPEvg、BV1Mh1TzNEr4；GitHub `LRB1230/PicoStreamingSet`（2026-12-04 实测 404）与 `Kill11/PicoStreamingMicrophoneKeeper`；Road to VR Space Pro 发售稿。

**未做与待核**：本报告未运行 adb、未执行任何路由器/设备/网络变更、未做受控吞吐；「MLO 聚合 ≥3000 Mbps」等是优化方案目标而非实测值；标【待核】项需在授权窗口或官方回复后回写。本文件是 Q24 所述 WiFi7 验证、速率优化、文档勘误三项内容在本工作流中的单文件合并交付；Q24 原设想的 `docs/WIFI7_STREAMING_VERIFICATION.md` 与 `docs/WIFI_RATE_OPTIMIZATION_REPORT.md` 未在本任务创建，后续如需拆分可从本报告第一、二节抽取。

（报告完）
