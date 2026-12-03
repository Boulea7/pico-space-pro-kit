# PICO Space Pro 早期用户使用主题与常见疑问

> 本文面向 **PICO Space Pro（PICO OS 6）** 上市初期的早期用户与开发者，整理公开社区中最集中的使用主题、高频疑问，以及本仓库（`pico-space-pro-kit`）已经提供或计划补充的解决办法与文档。
>
> **内容边界**：本文只收录三类内容——① PICO 官网、官方文档、公开发布会与公开商品页可佐证的规格与入口；② 本仓库在零售量产设备上的真机实测记录（见各链接文档）；③ 去身份、通用化的社区使用经验。文中不引用任何个人发言、群聊记录、内部资料或未公开计划；不出现具体缺陷的内部认领与处置信息。产品规格、价格、赛事与发货时间请以 PICO 官方页面的实时信息为准。
>
> **链接约定**：本文位于 `docs/community/`，指向 `docs/` 下既有文档的链接均为相对路径（`../xxx.md`）；官方页面为外部链接。本文是社区工程文档，不是 PICO 官方支持文档；官方问题反馈入口见[第 10 节](#10-反馈渠道与参与贡献)。

## 目录

1. [多设备切换：一台头显对接多台电脑与主机](#1-多设备切换一台头显对接多台电脑与主机)
2. [边充边用与供电：为什么串流时电量还在掉](#2-边充边用与供电为什么串流时电量还在掉)
3. [串流画质与网络：「4K60」到底指哪条链路](#3-串流画质与网络4k60到底指哪条链路)
4. [虚拟屏与多屏办公：能开几块屏、窗口怎么管](#4-虚拟屏与多屏办公能开几块屏窗口怎么管)
5. [外接显示与扩展坞：直连、采集卡与官方 Dock](#5-外接显示与扩展坞直连采集卡与官方-dock)
6. [眼动校准与透视清晰度：看不清、眼镜与变焦](#6-眼动校准与透视清晰度看不清眼镜与变焦)
7. [配件、镜片与佩戴：手柄、键盘、磁吸镜片与线材](#7-配件镜片与佩戴手柄键盘磁吸镜片与线材)
8. [Agent 开发路线：PICO CLI、SDK 与比赛上架](#8-agent-开发路线pico-clisdk-与比赛上架)
9. [其他高频疑问：登录、手机打通、内容与离线](#9-其他高频疑问登录手机打通内容与离线)
10. [反馈渠道与参与贡献](#10-反馈渠道与参与贡献)
- [附录：主题—文档—官方页面对照](#附录主题文档官方页面对照)

---

## 1. 多设备切换：一台头显对接多台电脑与主机

### 常见疑问

- 我有 Mac / Windows 电脑，还有 PS / Switch / Xbox，一台头显怎么轮流用？每次都要拔线吗？
- 多台电脑都装了 PICO 互联，切换时要注意什么？
- 空间手柄、主机手柄怎么配对？能不能在不同设备间复用？
- 扩展坞上的 DP / HDMI / USB-C 三路输入怎么切？

### 公开事实与通用做法

- PICO Space Pro 是分体式设计：头显本体通过专用聚合光纤连接外置计算盒，视频输入、充电与 USB 外设都集中在计算盒侧的 USB-C / 视频接口上。
- **电脑作为 2D 扩展屏**：用 USB-C 全功能线或 USB-C 转 DP 线把电脑与计算盒直连即可，这是上市初期就可用的路径，不依赖扩展坞。
- **游戏主机与 DP-PCVR**：官方 PICO 互联扩展坞提供电脑 DP、游戏主机 HDMI、掌机 USB-C 三路输入，并带实体键一键切换画面，无需反复拔线；有线串流同时可为计算盒充电并连接 USB 外设。官方公开信息中该扩展坞预计 **2027 年初**发货，价格与完整接口规格以官方发布页为准。
- **多台电脑切换**：每台电脑安装官网最新版 PICO Connect（PICO 互联）；同一时间只让一台主机占用串流/视频链路。使用 PICO Developer Center 的调试串流前，先退出 PICO Connect，避免争用同一 USB 串流句柄。
- **主机手柄**：系统内建主流主机手柄的 HID 支持，可蓝牙配对或 USB-C 有线 OTG 直连；PS 生态还可通过 Remote Play 类方案把主机画面与手柄输入接入头显。空间 6DoF 手柄与体感追踪器的配对、OpenXR 绑定和到货验收见专门指南。
- **切换显示源后让 Mac 重新枚举**：本仓库的三屏现场记录显示，在扩展坞上从 HDMI 切到 USB-C 后需要等待桌面重建，macOS 读到的显示器集合与刷新率会变化；切换后建议用只读命令核对当前模式，而不是凭画面判断。

### 本仓库解决办法与文档

- [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) — Mac 三屏桌面现场记录：同一台 Mac 在扩展坞 HDMI 档与 USB-C 档下分别识别到的物理屏/虚拟屏数量、分辨率与刷新率，以及切换后的实测现象。
- [`../MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md) — `spacepro mac display-check` 只读读取 Mac 每块在线屏幕的当前模式与可选刷新率，切换设备后先跑一次。
- [`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md) — PS5/PS4 画面与手柄接入的三条实用路径、内核 HID 键值支持、DualSense 与采集卡方案。
- [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) — 空间手柄与体感追踪器的规格、配对、OpenXR Action 绑定、触觉调校与「到货首日只读验收清单」。
- [`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md) — PICO Developer Center 与 PICO Connect 的共存/互斥规则、工具链版本。
- **计划补充**：一份「多设备切换速查卡」（Mac/Windows × 直连/扩展坞/无线 × 主机三源的接线与切换步骤），以及多手柄/多主机配对的兼容性记录。

### 切换前自查清单

1. 当前选用的输入源（互联虚拟屏 / DP 直连 / 扩展坞 HDMI / USB-C / 采集卡）与头显内选择的画面来源一致。
2. 线材方向与类型正确：视频输入线、USB 数据线、PD 供电线各司其职（见[第 5 节](#5-外接显示与扩展坞直连采集卡与官方-dock)）。
3. 切换后在电脑端与头显端分别确认分辨率/刷新率/帧率；Mac 合盖会休眠断连，长时间使用保持唤醒。
4. 主机经采集卡接入时关闭 HDCP，并把主机分辨率手动锁定（如 Switch 锁 1080p）。

---

## 2. 边充边用与供电：为什么串流时电量还在掉

### 常见疑问

- 明明插着电，有线串流多屏时电量百分比为什么一直下降？
- 用 MacBook 原装充电器 / 电脑的 USB-C 口给头显供电够吗？
- 能不能一边串流一边充电、一边接 USB 外设？
- 长期插电桌面办公，电池会不会鼓包？

### 公开事实与通用做法

- 计算盒内置 7000 mAh / 54.32 Wh 电池，官方标称续航约 2–2.5 小时、高负载约 1.5–2 小时；USB-C 充电最高 100 W，标配 65 W 充电器，兼容 PD/QC 等协议，**官方支持边使用边充电**（见[官网规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)）。
- 「显示充电但电量下降」通常是**供电功率小于整机功耗**：电脑自身 USB-C 口对外供电常见只有约 15 W，而串流 + 亮屏 + 多屏 + 外设的功耗明显更高。应使用原装 65 W 充电器或能协商到足够 PD 电压/功率档位的充电器、带 PD 穿透的扩展坞/二合一线。
- 廉价 PD 扩展坞若不支持 PD 3.0 Fast Role Swap（FRS），在插拔墙插电源时 VBUS 会断电几十毫秒，导致 USB 总线复位、画面黑屏或外接存储脏卸载；带采集卡/硬盘时尤其明显。
- 锂电保养：长期桌面大功率供电时，电池长期 100% 满电 + 发热是老化与鼓包的主要诱因，建议在 50%–80% 区间循环充放，或使用带充电上限/定时的电源；长期存放留约 50–60% 电量。电量过低时部分设备可能出现降刷或滚动条纹，细字/编码场景保持电量充足。
- 计算盒内置主动散热风扇，不要塞进密闭包/紧身衣袋长时间满载，避免进出风口受阻触发降频或过热保护。

### 本仓库解决办法与文档

- [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 第 3.4 节「USB-C 外设扩展与电源管理深度避坑」— PD FRS 陷阱、7000 mAh 电池保养、低电量刷新率/PWM 条纹、散热红线。
- [`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) — 官方配件与下载链接表，含充电器/互联/镜片的官方入口。
- [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) — 无线串流与有线链路的取舍、网络诊断命令。
- **本仓库工具**：`spacepro` CLI 提供只读系统状态检查（`spacepro app-function system status` 可看 ROM/显示/电量/系统开关，见 [`../APP_FUNCTIONS_CATALOG.md`](../APP_FUNCTIONS_CATALOG.md)），可在供电异常时留档电量与状态。
- **计划补充**：不同充电器/扩展坞在串流负载下的 PD 档位与电量曲线实测表（需多设备配合复测）。

### 快速判断

- 电量持续下降 → 换 65 W 及以上 PD 供电或带 PD 穿透的二合一线，确认协商功率。
- 插拔电源瞬间黑屏/USB 设备掉线 → 扩展坞不支持 FRS 或供电顺序不当；先接 PD 电源再接信号/设备。
- 无线串流耗电快又想充电 → 无线串流 + 独立充电线是常见 workaround；有线串流则优先用「数据线 + PD 供电」合一方案。

---

## 3. 串流画质与网络：「4K60」到底指哪条链路

### 常见疑问

- 宣传里的 4K / 5K / 90Hz 和「4K60」是什么关系？为什么我锁不到 60？
- 无线串流和有线串流画质差多少？600 Mbps 码率是什么水平？
- Wi-Fi 7 / 6 GHz 要不要开？为什么家里路由器连不上或卡顿？
- 串流开会、语音、麦克风效果如何？Mac 外接麦克风为什么被静音？

### 公开事实与通用做法

「4K60」不是一个单一规格，早期讨论应先按四条链路拆开核对（公开口径如下）：

| 链路 | 公开口径的分辨率/刷新率上限 | 佐证 |
|---|---|---|
| 头显面板 | 单眼 3840×3552，最高 90 Hz | [官网规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| DP 直连 / 官方 Dock 视频输入 | 最高单眼 4K @ 90 Hz，P3 / 10-bit / HDR10 | [PICO Connect 官网页](https://www.picoxr.com/cn/software/pico-connect)、发布会公开信息 |
| PICO Connect PCVR 串流 | 单眼 5K+ 渲染，有线/无线最高单眼 5K @ 90 Hz；无线 H.264 最高 600 Mbps | 同上 |
| 互联虚拟显示器 | 最多 3 块，分辨率可调；本仓库 Mac 实测三块 3840×2160@90 | [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) |

因此「能不能 4K60」应变成可测量的问题：在源端显示设置、`spacepro mac display-check --json` 与头显 `dumpsys display` 中分别记录当前模式，在串流客户端统计中记录实际帧率/码率，再按链路验收。社区中有更高码率的民间尝试，但效果依赖网络与客户端版本，本文不引用未经公开页面核验的具体数字。

**网络排障要点（按命中率排序）**：

1. **版本错配是上市初期第一大坑**：PICO Space Pro 需要官网互联页的新版 PICO Connect；旧机型入口分发的旧客户端无法识别新设备。只从 [PICO Connect 官方页](https://www.picoxr.com/cn/software/pico-connect) 下载最新版。
2. **频段与 SSID**：国行版本按法规不开放 6 GHz；让头显连接 5 GHz 高协商速率 SSID。路由器「双频合一/智能频带引导」（2.4G/5G 同名 SSID）可能导致无法关联或被静默踢回 2.4 GHz，建议拆分独立 SSID 并让头显只记住 5/6 GHz。
3. **信道**：5 GHz DFS 信道（52–144）遇雷达会强制静默迁移导致断线，可锁非 DFS 信道（36–48 或 149–161，依当地法规）；macOS AWDL 每约 60 秒切信道扫描，可能造成周期性微卡顿，把路由器固定到 149 信道可缓解。
4. **局域网隔离**：电脑与头显需在可互访的同一网络；企业/酒店网络常见客户端隔离或子网隔离，IP 直连也可能失败，改用同一路由器或 USB 有线串流。
5. **有线优先**：USB 3.0 及以上线材/接口；Mac 合盖即休眠断连，保持唤醒；关闭并发占用串流句柄的其他工具。
6. **网页投屏**：头显「设置 → 通用 → 投屏」开启分享，用 Chromium 内核浏览器访问头显给出的地址；无互联网时可用局域网 `http://<头显IP>:3342/cast`。DRM/密码窗口录屏黑屏是内容保护的正常行为。

**音频与会议**：机身无 3.5 mm 耳机孔，输出为指向性扬声器 + 蓝牙/USB 音频；蓝牙会增加延迟。公开规格为 4 麦克风 + 空间音频录制；社区实测串流语音会议中拾音与字幕稳定、正常音量不扰旁人（个体与网络有差异）。macOS 上有一类 PICO Connect 重连后把外接 USB 麦克风静音并抢默认输入的问题，本仓库提供审计与守护工具。

### 本仓库解决办法与文档

- [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) — 四层无线持久化、Wi-Fi 频段/吞吐只读诊断（`spacepro wireless status --wifi-only`）、双频合一/DFS/AWDL 卡顿治理、OBS 4K HTTP-FLV 投屏。
- [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) — 快速排障总览表；第 1 节音频缺陷与 `spacepro mac audio-guard` 护麦守护；第 2.5 节路由器信道；第 3.5 节投屏/录屏/会议共享。
- [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md) — 真机导出的显示模式、刷新率档位与 HDR/Layer 实测。
- [`../MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md) 与 [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) — Mac 端显示模式核对与三屏现场数据。
- [`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md) 与 [`../DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md) — 客户端共存、ADB 传输映射与连接排障。
- [`../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) — 串流/办公/影音的社区留存工作流与开源参考索引。
- **计划补充**：一张「串流画质验收表」（链路 × 分辨率 × 刷新率 × 码率 × 网络指标 × 主观评分），以及 Windows 侧网络诊断步骤。

---

## 4. 虚拟屏与多屏办公：能开几块屏、窗口怎么管

### 常见疑问

- PICO 互联最多能加几块虚拟屏？分辨率能调吗？
- 三块 4K 虚拟屏和真实 4K 显示器差距大吗？
- 窗口跑出视野怎么办？怎么移动、缩放、关闭、切换窗口？
- Mac 合盖 / 息屏后串流为什么断？佩戴时怎么解锁 Mac？
- 长时间多屏办公眼睛累、屏幕切换时模糊眩晕怎么办？

### 公开事实与通用做法

- PICO OS 6 从系统层重写了图形与空间合成：PICO Spatial Engine 统一合成多个 2D 窗口与 3D 应用并动态分配资源；Shared Space 支持文档/聊天窗口与 3D 沙盘同屏；窗口支持自由布局、缩放与位置记忆（见[开发者资源站](https://developer.picoxr.com/zh/resources/)）。
- PICO Connect 电脑端「添加屏幕」**最多 3 块虚拟显示器**，可在屏幕管理中调整分辨率，默认开启键鼠反控（电脑鼠标可移入头显操作）。发布会营销口径为「三块 4K 虚拟屏」「10240×2880 超宽屏」；本仓库 Mac 现场记录在 USB-C 档实测到三块 3840×2160@90 虚拟屏，HDMI 档为一块 3840×2160@29.999 物理屏加两块 4K@90 虚拟屏，并诚实记录了偶发 1–2 秒停顿、头显逐屏呈现率仍待测量。
- **窗口通用操作**（以本机系统版本实际界面为准）：
  - 移动窗口：长按窗口控制栏中心图标拖动，可调整前后深度；
  - 缩放：拖动窗口四角的缩放条；
  - 窗口跑出视野：长按头显绑带右侧圆钮，全部窗口整体重置回视野（相对位置不变），或从导航栏/资源库重新打开；
  - 短按控制旋钮调出资源库；最小化收后台保留进程，关闭结束应用；
  - 任务中心（导航栏底部/资源库顶部）全局管理、切换与结束任务。
- **佩戴办公的连续性**：Mac 合盖即休眠会断开互联；长时间串流需防止自动息屏。佩戴头显时面部遮挡导致手表/手机解锁摩擦，本仓库有一套严格基于 Apple/系统官方安全机制、不绕过任何锁屏/SIP 的配置指南。
- **视觉舒适**：多屏快速切换时，注视点渲染/眼动跟随策略可能让部分用户感到模糊或眩晕。建议放慢视线切换、保持充足环境光、适当降低亮度、控制连续使用时长并定时休息；若不适持续，记录系统与客户端版本、复现步骤，通过头显「问题反馈」App 提交。

### 本仓库解决办法与文档

- [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) — 三屏接线、刷新率与串流采样的完整现场记录。
- [`../MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md) — 核对 Mac 识别到的虚拟屏模式。
- [`../MAC_WATCH_1PASSWORD_UNLOCK.md`](../MAC_WATCH_1PASSWORD_UNLOCK.md) — 佩戴状态下 Mac × Apple Watch × 1Password 的无感安全工作流与防息屏（`caffeinate`）做法。
- [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md) — 显示子系统与空间合成架构实测。
- [`../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) — 长时间办公/开发的社区工作流与人体工学经验。
- [`../VISIONOS_MIGRATION_AND_PITFALLS.md`](../VISIONOS_MIGRATION_AND_PITFALLS.md) — 空间窗口布局、Cloud Crystal 人体工学与长时间使用的设计/避坑参考。
- **计划补充**：OS 6 窗口操作速查卡（含快捷键/手势对照）与「多屏办公舒适度自查」清单。

---

## 5. 外接显示与扩展坞：直连、采集卡与官方 Dock

### 常见疑问

- 普通笔记本用的 USB-C/HDMI 扩展坞能不能直接接 PS5 / Switch / Xbox？
- 官方 PICO 互联扩展坞有什么接口、什么时候能买？公测怎么报名？
- 现在想接游戏主机，有什么不依赖官方 Dock 的办法？
- 长距离 DP/PCVR 线材怎么选？专用光纤线坏了怎么办？

### 公开事实与通用做法

- **方向是关键**：PICO Space Pro 计算盒侧的视频输入是 **DP-in（接收方向）**，面向官方扩展坞的 DP/HDMI 接收管线；而普通笔记本扩展坞的视频口是 **输出方向**（DP Alt-Mode 发送端 → HDMI  sink）。把主机 HDMI 线反向插进普通扩展坞不会出画面，这是信号方向决定的，不是设置问题。
- **现在可用的路径**：
  1. 电脑 2D 扩展屏：USB-C 全功能线或 USB-C→DP 直连计算盒；
  2. 游戏主机/第三方视频源：**HDMI → USB-C UVC 采集卡**（免驱方案，本仓库对 MS2130 类采集卡有完整实测）；
  3. 原生 4K/HDR 无压缩三源切换与 DP-PCVR：使用官方 PICO 互联扩展坞（三路输入 + 实体切换 + 供电/外设），公开信息预计 2027 年初发货。
- **官方公测入口（公开）**：打开 [PICO Connect 官网页](https://www.picoxr.com/cn/software/pico-connect)，拉到页面底部填写「PICO DP-PCVR 公测报名」官方问卷。问卷链接与个人账号绑定，应由本人填写，**不要公开转发个人专属链接**；审核与开始时间以官方通知为准。
- **采集卡实战要点**（本仓库真机验证）：
  - 协商到 USB 3.0 SuperSpeed（5000M）时可走无压缩 YUY2 1080p60，字迹边缘最清晰；掉速到 USB 2.0（480M）只能回落有损 MJPEG，画面发糊、延迟增大；用 `spacepro gaming uvc-check` 核查协商速率。
  - 推荐插拔顺序：先接 PD 电源 → 再接 HDMI 信号源 → 最后接入计算盒 USB-C，防止冷启动欠压枚举失败。
  - 部分平价采集棒 USB-C 端子单面导通 SuperSpeed，识别不到或卡在 USB 2.0 时，把插头旋转 180° 反面重插。
  - PS5 需在设置中关闭 HDCP，否则受保护输出在免驱采集卡上黑屏；Switch 遇黑屏可把电视分辨率手动锁定 1080p。
- **线材**：头显与计算盒之间是 1.35 m 专用 100 Gbps 聚合光纤线，**专用且不可替换**，头显侧固定连接，切忌硬折、拉扯线根或小半径死弯。DP/PCVR 长距离（3 m 以上）对线材规格要求高，优先符合规格的光纤线；普通「Quest/PICO 续航串流线」很多只有 USB 数据/供电能力、不支持视频信号，购买前确认用途。

### 本仓库解决办法与文档

- [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 第 3.4 节 — PD/FRS、MS2130 采集卡四条规律、`DP_IN0/DP_IN1` 与普通扩展坞方向误区、官方公测入口、光纤线物理边界。
- [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) — 官方扩展坞 HDMI/USB-C 两种输入档的 Mac 侧实测。
- [`../PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md) — PS Remote / Artemis / 采集卡等主机接入路径与手柄生态。
- [`../ECOSYSTEM_AND_REVIEWS.md`](../ECOSYSTEM_AND_REVIEWS.md) — 发布规格与官方 Dock 时间线的公开来源对照。
- [`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) — 官方软件与公测入口汇总。
- **计划补充**：第三方采集卡/线材/扩展坞兼容性白名单与「方向判断流程图」。

---

## 6. 眼动校准与透视清晰度：看不清、眼镜与变焦

### 常见疑问

- 透视里看现实文字、手机屏幕为什么糊、有噪点？是硬件问题吗？
- 戴框架眼镜能不能用？会不会刮花镜片、影响眼动？
- 蔡司磁吸镜片怎么配、怎么校准？多少度可以配？
- 眼动校准在哪里做？语音让助手校准为什么打开了别的应用？
- 多屏切换时眼动跟随慢、模糊、头晕怎么办？亮度忽明忽暗 / HDR 发灰怎么办？

### 公开事实与通用做法

- **透视清晰度有物理边界**：官方公开口径中心约 45 PPD，而人眼主观清晰阅读小字通常需要约 60 PPD；彩色透视与手机相机同源，暗光下快门变长、噪点增多。新品自动对焦透视的有效范围约 **20 cm 至无穷远**，近景看手机时让摄像头距手机 20 cm 以上，并改善环境光、调整佩戴位置与瞳距。早期用户在白天充足光线下复测，多数对透视与其他点位满意。
- **瞳距与眼动校准**：设备支持电动瞳距调节（公开规格 58–72 mm）；首次开机按引导完成瞳距与眼动校准。更换矫正方案（磁吸片/隐形/框架）后建议重新走一遍眼动校准。校准优先从**系统设置入口**手动进入；语音指令存在被语音助手误路由的可能，遇到「说校准却打开其他应用」时改用设置入口，并可通过问题反馈上报模糊指令。
- **矫正方式选择**：
  - **专用蔡司磁吸光学插片**：PICO Space Pro 专用（与 PICO 4 / 4 Ultra 不通用），公开商品页为[京东蔡司磁吸镜片页](https://item.jd.com/10238802000353.html)（发布期首发价 599 元、标价 899 元，**价格与度数范围、定制周期以商品页/官方配件页实时信息为准**）；安装后主机识别配件并引导完成配对与眼动重校准。
  - **隐形眼镜**：对眼动与光学最友好的方案之一。
  - **框架眼镜**：部分用户可正常使用，但普通框架直接放入仓内可能划伤曲面 Pancake 镜片，镜框反光/偏心也可能导致 4 路红外眼动相机追踪漂移、变焦对焦不稳定；社区与官方支持的普遍建议是优先专用磁吸片或隐形，或使用厚泡棉留出空间。超高度数是否支持官方插片请以官方配件页/客服答复为准，不要按群内个例推断。
- **多屏切换视觉不适**：注视点渲染（ETFR）与眼动跟随在快速跨屏切换时可能产生模糊/眩晕感；可尝试放慢切换节奏、对比开关注视点增强的主观感受、保证环境光、降低单次连续使用时长。出现明显眼累/头痛应停止使用。
- **亮度与 HDR**：9000 nit 是面板峰值（特定 duty/微透镜口径），日常入眼亮度远低于此；若感觉亮度随注视位置波动，先检查自动亮度、亮度档位与环境光变化。自带播放器播放 HDR 内容若被转换为 SDR，属应用/链路行为，可换支持 HDR 的播放器或等待系统/应用更新；异常可通过头显「问题反馈」App 提交日志。
- **相机回放卡顿等异常**：若头显拍摄的视频在沉浸式回放中规律性卡顿，记录光线环境、是否必现、系统版本，用「问题反馈」App 提交原始视频与日志，比在社区描述更有效。

### 本仓库解决办法与文档

- [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 第 3.4.6 节「光学镜片保护与眼动追踪精度」— 框架眼镜风险、官方磁吸镜片与公开购买入口。
- [`../ECOSYSTEM_AND_REVIEWS.md`](../ECOSYSTEM_AND_REVIEWS.md) — 45 PPD / 1 ms ETAF / 显示规格的官方口径与来源对照。
- [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md) — 显示模式、相机与感知拓扑的真机实测。
- [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) 第五节 — 校准流程、佩戴策略与抗漂移工程实践（追踪器校准方法论可迁移参考）。
- [PICO 开发者资源与文档](https://developer.picoxr.com/zh/resources/) — 官方 SDK、PICO CLI 与 PICO OS 6 开发文档入口。
- **计划补充**：《眼动/瞳距校准分步图文清单》《三种矫正方式（磁吸片/隐形/框架）校准记录模板》《透视清晰度自查（环境光—距离—佩戴—固件）》。

---

## 7. 配件、镜片与佩戴：手柄、键盘、磁吸镜片与线材

### 常见疑问

- 开箱少了头顶绑带/配件怎么办？标配和首销套餐分别有什么？
- 空间手柄、PICO Smartype 折叠键盘、蔡司镜片值不值得买？怎么选？
- 头显那根线为什么是固定的？会不会容易坏？怎么收纳？
- 有没有防尘袋、保护壳、能同时装键盘和手柄的包？

### 公开事实与通用做法

- **公开套餐与配件**：发布时的首销公开套餐包含 PICO 空间手柄与佩戴组件，具体套餐内容、赠品与发货安排以官方商城页面与公告为准；官方另有 PICO Smartype 折叠键盘等配件（规格与价格见[官网规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)与官方商城）；PICO Space Pro 专用蔡司磁吸光学插片的公开商品页为[京东蔡司磁吸镜片页](https://item.jd.com/10238802000353.html)，价格、度数范围与定制周期以商品页实时信息为准。
- **开箱小技巧**：头顶绑带等小件常放在配件盒暗格；建议另配防尘袋、摄像头透明保护壳，以及能同时收纳计算盒、键盘与手柄的便携包。
- **线材与结构**：头显侧 1.35 m 聚合光纤线为不可插拔固定连接（仅计算盒侧可插拔），内含多芯光纤，避免小半径死弯、硬折与拉扯；日常收纳让线保持自然弧度，可用线夹/理线分散根部应力。社区对「线向后固定」的设计有讨论，使用中注意躺姿/靠枕不要挤压侧边旋钮。
- **散热与防护**：计算盒带主动风扇，不防水，避免液体与密闭包裹；移动使用用透气腰夹或外挂袋。
- **手柄与追踪器开发/使用**：空间 6DoF 手柄支持 OpenXR Interaction Profiles 与 HyperSense 宽频触觉；体感追踪器（脚踝双装/腰部版）有 5 秒校准流程与抗漂移清单。新手柄/追踪器到货后建议按指南做首日只读验收（固件、枚举、校准、按键）。
- **商店与无手柄场景**：官方中国区商店设有 Space Pro 专区与「无手柄专区」，部分应用支持手势/眼手/键鼠输入；2026-12-04 本仓库对商店分类页与搜索页做过实测盘点（约 395 个主商品），可作为找应用的起点。

### 本仓库解决办法与文档

- [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) — 手柄/追踪器规格、配对、绑定、触觉、校准与 Day-1 验收清单。
- [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 第 3.4.5 节 — 物理边界（散热、光纤固定、跨应用拖拽、低电量条纹、躺姿误触、分区）。
- [`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) — 官方配件/软件链接表与零基础配置流程。
- [`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md) — 中国区商店应用实测盘点与可独立复现的实验方向。
- [`../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) — 配件与工作流的社区实践。
- **计划补充**：配件兼容性矩阵（磁吸镜片度数/定制周期、第三方线材与采集卡、PD 充电器、便携包尺寸、手柄跨代配对）。

---

## 8. Agent 开发路线：PICO CLI、SDK 与比赛上架

### 常见疑问

- 不会写 Android / Unity，能用 AI Agent 做 PICO Space Pro 应用吗？
- 官方 PICO CLI 是什么？支持哪些 AI 编程 Agent？怎么安装？
- 没有头显能不能开发？模拟器在哪？
- 原生 Kotlin、Unity、Unreal、WebSpatial / WebXR 怎么选？
- 做出来怎么上架、怎么参加 PICO Space Program？备案是什么？

### 公开事实与通用做法

- **PICO CLI 与 Agent 生态**：官方 PICO CLI（npm 包 [`@picoxr/pico-cli`](https://www.npmjs.com/package/@picoxr/pico-cli)，要求 Node.js 18+，支持 macOS/Windows/Linux）定位是给 Claude Code、Codex 等 AI Agent 提供命令、技能与知识库，一条命令完成配置，用自然语言构建 XR 空间应用，并支持打包、校验、上传与一键分发到 PICO Store / Vibe Lab。2026-12-02 发布会公开列出适配的 11 个 Agent：Claude Code、Codex、TRAE、Antigravity CLI、Cursor、GitHub Copilot、OpenCode V2、Grok CLI、CodeBuddy Code、Qoder CLI、豆包工作。官方建议把安装指引粘贴给 AI Agent，由其读取指南完成安装并重启 Agent。
- **三条架构层**：PICO CLI（构建/校验/分发）+ Agent Runtime（代理调用系统能力）+ Linux 子系统（端侧运行环境）；可在头显或电脑上开发。
- **没有头显也能起步**：官方 PICO Emulator（Mac/Windows，模拟 PICO OS 6）、PICO Spatial Editor（Windows）、PICO Developer Center 1.5.1（设备/文件管理、上传、性能检测、ADB）、Spatial Profiler 与 [Pico-Developer 示例仓库](https://github.com/Pico-Developer)；全球 Space Program 赛道明确可用模拟器 + CLI 评审、无需实体头显。
- **路线选型**：

  | 路线 | 技术栈与版本（本仓库核验基线） | 适合 |
  |---|---|---|
  | PICO Spatial SDK | Kotlin + Jetpack Compose（BOM 6.3.4），SpatialML / SensePack / InteractionKit | 原生空间应用首选 |
  | Unity | PICO Unity SDK 6.3.2 + Spatial Adapter 6.3.0 | 3D/MR 游戏、移动端移植 |
  | Unreal | PICO Unreal SDK（官方页面标注 preview，全面 OpenXR） | 高画质 3D |
  | WebSpatial / WebXR | React 2.0 + `@webspatial/react-sdk`，内置 Chromium M138 Web App Runtime | 零原生打包、最快迭代、PWA |
  | 原生 OpenXR | C++/NDK，170 项运行时扩展 | 底层传感/渲染 |
  | Android / PC 串流 / Linux 子系统 | 普通 APK、PCVR、端侧 Linux | 复用既有资产 |

- **Agent 开发的安全与质量底线**（社区公开评审与实践收敛）：语音/Agent 只自动执行导航、查询、打开卡片等低风险动作；合并、审批、发送、删除等写操作必须显式确认，正确处理否定句（「do not approve」不得触发批准）；麦克风/ASR 不可用时禁用语音演示而非播放假流程；连接或审批失败要如实显示状态；多任务下会话/终端/Diff 严格限定当前任务作用域，无数据显示空态；关键链路要有走真实存储的集成测试。
- **比赛与分发**：
  - 中国区 [PICO Space Program 2026](https://spaceprogram-cn.picoxr.com/)：公开规则含三大技术赛道、1–4 人组队、多窗口基本要求、30 分钟无崩溃运行、开源加分；具体截止时间、奖金与资格以官网最新规则为准（本仓库竞赛文档按 2026-12-03 公开页面逐项核验）。
  - 全球 [「Build with AI」PICO Space Program（Devpost）](https://pico-space-program.devpost.com/)：无需头显，模拟器 + CLI 评审。
  - 上架路径：注册开发者账号 → 创建组织并完成资质 → 创建应用获取 APPID → 选择 PICO Store / 企业商店 / 测试渠道 → 上传构建与素材 → 审核发布；Vibe Lab 面向 AI/Vibe-coded 轻量应用提供更快审核与改进建议，PICO CLI 可一键分发；PICO Store Early Access 支持付费与内购。中国大陆上架涉及备案/资质，个人与企业主体、中国区与海外区要求不同，以[官方开发者平台](https://developer-cn.picoxr.com/)文档为准。

### 本仓库解决办法与文档

- [`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) — 零基础 3 行中英提示词 + `scripts/one-click-setup.sh` 端到端配置 + Agent 执行协议；配套技能 [`../../skills/spacepro-zero-to-hero/SKILL.md`](../../skills/spacepro-zero-to-hero/SKILL.md)。
- [`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md) — 五条开发路线的版本、空间模式与快速上手对照。
- [`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md) — PDC、PICO CLI、无线访问、投屏与工具链实测。
- [`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md) — 侧载/打包/16 KB 对齐/图标规范/Vibe Lab/商店审核全路径。
- [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) — 双赛区赛程、奖项、评分权重与参赛清单。
- [`../DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md) — 插线能装 APK、拔线连不上等真实排障记录。
- [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md) 与 [`../APP_FUNCTIONS_CATALOG.md`](../APP_FUNCTIONS_CATALOG.md) — 系统能力与 294 项 App Functions 的真机清单。
- [`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) 与 [`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md) — 社区高频创意蓝图与本仓库可试玩的空间游戏样例。
- **本仓库自身的 Agent 工具**：Go 静态 CLI 与 MCP 服务 `spacepro`（64 项工具）、无 root 无线持久化桥接、macOS 护麦守护、30 条空间 UI 检查规则 `spatial-lint`；契约见 [`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) 与仓库 `skills/spacepro/SKILL.md`。
- **计划补充**：PICO CLI 命令速查与 `pico --help` 实测输出归档、一个「语音/审批安全」参考实现、参赛作品 30 分钟长测脚本。

---

## 9. 其他高频疑问：登录、手机打通、内容与离线

### 账号与登录

- 头显内部分应用以扫码登录为主，需要用手机扫描头显屏幕上的二维码；扫码前可在系统设置中把头显休眠时间调长，避免扫码途中灭屏。优先选择验证码登录等不需要「手机扫头显」的方式。
- PICO 账号、开发者平台、商店审核与 Vibe Lab 按中国大陆 / 海外 / 北美分区，国行固件无 Google Play 服务；跨区账号与商店内容不互通，开发前先确定目标区域（见 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 第 3.4.5 节）。

### 手机与投屏打通

- 头显画面可通过网页投屏（Chromium 浏览器访问头显给出的地址）、PICO 手机 App（同账号绑定后查看投屏/输码）、Miracast 到 Android TV 或官方 TV 应用分享；手机画面镜像到头显需要较新版本 PICO App 与对应机型支持，版本要求以官方说明为准。
- 「手机通知/手机屏幕与头显无缝打通」是早期用户最强诉求之一；上市初期各品牌手机兼容性仍在补齐，遇到投屏失败可先用网页投屏作为 workaround，并在反馈中注明手机品牌、系统版本与 App 版本。

### 内容、NAS 与离线

- 官方商店持续扩充（[Space Pro 专区](https://store.picoxr.com/cn/tab/2/163)）；NAS 影视库（Emby/Jellyfin/SMB/WebDAV）暂无一方客户端时，可安装安卓版播放器，或参考本仓库的局域网/离线工作流。
- 长途旅行、无网/涉密环境下，本仓库验证了量产锁机版在无 root 条件下运行端侧模型、离线双语字幕、本地媒体库与无路由传输的完整方案。

### 文档

- [`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md) — 商店应用实测盘点与四种可独立复现的实验。
- [`../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 与[离线硬件基准文档](../SM8850P_OFFLINE_BENCHMARKS.md) — 离线 AI、Air-Gap 传输与真机性能基线。
- [`../MAC_WATCH_1PASSWORD_UNLOCK.md`](../MAC_WATCH_1PASSWORD_UNLOCK.md) — 佩戴办公时的认证与息屏摩擦治理。
- [`../IDEAS.md`](../IDEAS.md) — 极客工作流创意与平台边界备忘。

---

## 10. 反馈渠道与参与贡献

- **设备与系统问题**：优先使用头显内「问题反馈」App 提交日志（注明系统版本、客户端版本、复现步骤、时间与网络环境）；官方开发者支持入口为 [PICO 开发者平台](https://developer-cn.picoxr.com/) 工单、[PICO 官方社区论坛 bbs.picoxr.com](https://bbs.picoxr.com/) 与 [Pico-Developer GitHub 组织](https://github.com/Pico-Developer)。
- **本文档与本仓库**：本文随 [`github.com/Boulea7/pico-space-pro-kit`](https://github.com/Boulea7/pico-space-pro-kit) 维护。如果你在真机上验证了新的解法、更正了本文的口径或补充了兼容性数据，欢迎按仓库的贡献方式提交 Issue 或 Pull Request；所有贡献内容同样需要遵守「事实有公开/实测依据、去标识化、不包含内部信息」的原则。
- **引用规范**：引用本文结论时，请同时保留对应官方页面或仓库文档链接；涉及价格、赛程、发货时间、公测资格等时效信息，以官方页面最新内容为准。

---

## 附录：主题—文档—官方页面对照

| 主题 | 本仓库主要文档（`docs/` 下相对链接） | 官方公开页面 |
|---|---|---|
| 1 多设备切换 | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) · [`MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md) · [`PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md) · [`CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) · [`TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md) | [PICO Connect](https://www.picoxr.com/cn/software/pico-connect) · [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 2 边充边用 | [`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) §3.4 · [`AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) · [`APP_FUNCTIONS_CATALOG.md`](../APP_FUNCTIONS_CATALOG.md) | [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 3 串流画质与网络 | [`WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) · [`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) §1/§2.5/§3.5 · [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md) · [`DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md) | [PICO Connect](https://www.picoxr.com/cn/software/pico-connect) · [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) |
| 4 虚拟屏与多屏办公 | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) · [`MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md) · [`MAC_WATCH_1PASSWORD_UNLOCK.md`](../MAC_WATCH_1PASSWORD_UNLOCK.md) · [`COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) | [开发者资源](https://developer.picoxr.com/zh/resources/) |
| 5 外接显示与扩展坞 | [`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) §3.4 · [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md) · [`PLAYSTATION_AND_BEYOND_VISION.md`](../PLAYSTATION_AND_BEYOND_VISION.md) · [`ECOSYSTEM_AND_REVIEWS.md`](../ECOSYSTEM_AND_REVIEWS.md) | [PICO Connect](https://www.picoxr.com/cn/software/pico-connect) |
| 6 眼动校准与透视 | [`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) §3.4.6 · [`ECOSYSTEM_AND_REVIEWS.md`](../ECOSYSTEM_AND_REVIEWS.md) · [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md) · [`CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) | [蔡司镜片商品页](https://item.jd.com/10238802000353.html) · [开发者资源](https://developer.picoxr.com/zh/resources/) |
| 7 配件与镜片 | [`CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) · [`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) §3.4.5 · [`OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md) | [蔡司镜片商品页](https://item.jd.com/10238802000353.html) · [商店专区](https://store.picoxr.com/cn/tab/2/163) |
| 8 Agent 开发路线 | [`AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) · [`SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md) · [`DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md) · [`CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) · [`TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md) | [开发者资源](https://developer.picoxr.com/zh/resources/) · [PICO CLI](https://www.npmjs.com/package/@picoxr/pico-cli) · [Space Program 中国](https://spaceprogram-cn.picoxr.com/) · [全球 Devpost](https://pico-space-program.devpost.com/) · [Pico-Developer](https://github.com/Pico-Developer) |
| 9 登录/手机/内容/离线 | [`OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md) · [`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) · [离线硬件基准文档](../SM8850P_OFFLINE_BENCHMARKS.md) · [`MAC_WATCH_1PASSWORD_UNLOCK.md`](../MAC_WATCH_1PASSWORD_UNLOCK.md) | [商店专区](https://store.picoxr.com/cn/tab/2/163) · [官方社区](https://bbs.picoxr.com/) |
| 10 反馈与参与 | 本仓库 [GitHub](https://github.com/Boulea7/pico-space-pro-kit) · [`DEVELOPER_FIELD_NOTES.md`](../DEVELOPER_FIELD_NOTES.md) | [开发者平台](https://developer-cn.picoxr.com/) · [bbs.picoxr.com](https://bbs.picoxr.com/) |

*本文由 `pico-space-pro-kit` 社区文档工作流整理，初版日期 2026-12-04。所有仓库内链接指向撰写时已存在的 `docs/` 文档；若文档后续重命名或移动，请以仓库当前 `docs/` 索引为准。*
