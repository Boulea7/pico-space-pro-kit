# 开箱第一天：PICO Space Pro 佩戴调节 · IPD · 眼动校准 · 手势 · Wi-Fi · 账号 · 开发者模式 · 常见设置 · 先装的应用

> 给三类人：第一次戴 VR/MR 头显、但身边有 AI Agent 的人；有技术背景的程序员；PICO 开发者。
> 按第 2 节顺序做完 9 步（普通用户约 30 分钟，含充电与下载），第一天就能正常用；每步都有「看到什么算成功」。
> 整理日期：**2026-12-05**。适用设备：PICO Space Pro（机型 `B3110`，PICO OS 6.3 / Android 16，国行量产锁机）。
> 事实用标签标注来源：〔OF〕官方公开事实全表、〔PB〕Agent 配置手册、〔BM〕真机踩坑库、〔调研〕社区视频调研、〔账号〕账号研究、〔眼手〕本目录眼手一页纸；标签对照与链接见第 5 节。

## 1. 先看结论：最少要求 / 推荐 / 别踩的坑

| 档位 | 内容 | 来源 |
| --- | --- | --- |
| **最少要求** | 全套硬件：头显（264 g）+ 外置算力盒（390 g）+ 聚合光纤线 + 65 W USB-C 适配器；一个用手机号注册的 PICO 账号；一个 5 GHz 或 6 GHz Wi-Fi；约 1.5 m × 1.5 m 的活动空间 | 〔OF〕§2 |
| **推荐配置** | 路由器把 5 GHz / 6 GHz 拆成独立 SSID，5 GHz 锁非 DFS 信道 36–48 或 149–161（Mac 用户优先 **149**，消除约每 60 秒一次的串流微卡）；近视用户配官方磁吸镜片（¥599）；电脑装 PICO Connect 20.6.7（要求头显 PICO OS ≥ 6.3.0）；开发者装 Node.js ≥ 20 与官方 PICO CLI | 〔PB〕§2 〔BM〕§2.5/§3.4.6 〔OF〕§4.1/§5.1 |
| **价格与窗口** | 中国售价：256 GB ¥15,999（首销 ¥13,499）、512 GB ¥17,499（首销 ¥14,999）；首销期 2026-12-02 至 **12-06**、每天限量 1,000 台，赠价值 ¥888 配件礼包（含 PICO 空间手柄与佩戴组件）。本页整理时首销期即将结束，价格与促销以官方页面为准 | 〔OF〕§1 |

**第一天最容易踩的 8 个坑**

| # | 坑 | 后果 | 正确做法 | 来源 |
| --- | --- | --- | --- | --- |
| 1 | 戴框架眼镜直接塞进头显 | 刮花曲面贴合 Pancake 镜片；镜框反光/偏心使 4 路眼动相机追踪漂移、ETAF 对焦不稳 | 用官方磁吸近视镜片（¥599）或蔡司磁吸光学插片，不要夹普通眼镜 | 〔BM〕§3.4.6 〔OF〕§2 |
| 2 | 把 390 g 算力盒塞进密闭口袋/背包长时间满载 | 进出风口受阻，高温降频甚至过热自动关机 | 放桌面敞口，或用透气腰夹/外挂袋；移动时不堵散热孔 | 〔BM〕§3.4.5 |
| 3 | 硬折、拉扯头显端的 4.2 mm 聚合光纤线 | 该线在头显本体侧不可插拔，光纤微裂可能导致整机返修 | 避免小半径死弯和拉扯线根；只在算力盒侧插拔 | 〔BM〕§3.4.5 〔调研〕 |
| 4 | Wi-Fi 用双频合一 / 2.4 GHz / DFS 信道 | 串流马赛克、约 60 秒规律卡顿，或遇雷达退避掉线 | 拆独立 5G/6G SSID 且头显只连高频；5 GHz 锁信道 149 或 36–48 | 〔BM〕§2.5 |
| 5 | 账号区域随手选 | 中国区 / 海外区 / 北美三区的账号、商店、审核与 CLI 严格分隔；国行固件无 Google 服务 | 国行用户用手机号注册中国区；开发时用 `pico-cli setup --region cn` | 〔BM〕§3.4.5 〔账号〕 〔OF〕§6.1 |
| 6 | 电量低于 20% 还长时间看小字/写代码 | Micro-OLED 偶发静默降刷或 PWM 滚动条纹 | 保持电量 >20%；桌面长插 PD，但避免 7×24 小时 100% 高温浮充（建议 50–80% 循环，长期存放留 50–60%） | 〔BM〕§3.4.4/§3.4.5 |
| 7 | 躺卧使用时枕头压住侧边旋钮 | 误触菜单或音量跳变 | 躺姿留出侧边避让空间，配合软质颈枕 | 〔BM〕§3.4.5 |
| 8 | Mac 用 PICO Connect 同时接 USB 麦克风 | 重连时外接麦被硬件静音、默认输入被切到「PICO 虚拟麦克风」 | 在 PICO Connect 关掉「自动切换默认麦克风」；或让 Agent 安装 `spacepro mac audio-guard` 守护 | 〔BM〕§1.1 〔PB〕§2 |

开发者额外两条铁律：不对量产锁机固件尝试解锁 Bootloader；无线 ADB 接通后不要对 USB 序列号执行 `adb reverse`（会触发 UsbFfs 覆写，拔掉 USB 线后所有隧道瞬间断开）。〔PB〕§7 〔BM〕§2.1

## 2. 第一天分步操作与检查方法

| 步骤 | 怎么做（直白操作） | 看到什么算成功 | 来源 |
| --- | --- | --- | --- |
| **1. 开箱核对（2 分钟）** | 按快速入门指南清点：头显、外置算力盒、已固定在头显上的聚合光纤线、遮光罩、额垫（小号已预装、备用大号）、额垫支架、顶绑带、65 W 适配器与充电线、清洁布、快速入门指南与保修指南 | 配件齐全；光纤线无死弯、接头无破损 | 〔OF〕§2 |
| **2. 接线与充电** | 光纤线另一端插入算力盒；USB-C 接 65 W 适配器（本机最高支持 100 W PD，标配 65 W；约 2 小时充满，40 分钟充至 50%，65 分钟充至 80%）。首次先充到 20% 以上再开机 | 算力盒通电；按电源后头显点亮 | 〔OF〕§2 |
| **3. 佩戴调节** | 松开顶带与两侧绑带，戴上后收紧：重量落在额头与后脑，不压鼻梁/眼眶；调节右侧旋钮与顶带，直到遮光罩贴脸、不漏光；压脸或漏光就换备用大号额垫。算力盒放桌面或挂腰上，不要塞进紧口袋 | 系统文字边缘清晰；眨眼、转头无明显压迫；连续戴 10 分钟无压痛（官方 SGS 人因测试舒适度得分 95，称可舒适佩戴超 2 小时） | 〔OF〕§2 〔调研〕 |
| **4. 开机、账号与区域** | 开机按向导选语言；地区选中国大陆；用手机号注册/登录 PICO 账号（手机号是网络实名制要求）。账号区域决定商店分区与开发者平台，注册后不要混用区域 | 进入 PICO OS 6 主空间；PICO 商店能打开、能登录 | 〔账号〕 〔OF〕§3/§6.1 |
| **5. 瞳距（IPD）与眼动校准** | 开机向导由电机自动连续调节瞳距（范围 58–72 mm）；随后做眼动校准：按提示用视线依次注视白点环。以后若画面重影、焦点漂移（换镜片、戴眼镜、系统更新后），在设置中重新校准；社区真机测评记录的快捷方式是**左上角按键连按 4 次**触发重校准（不同 OS 版本可能不同，以本机设置项为准） | 校准环全部通过；视线扫过菜单时高亮/焦点紧跟眼睛；文字清晰无重影 | 〔调研〕 〔OF〕§2 〔BM〕§3.4.6 |
| **6. 练 10 分钟手势** | 默认交互是「眼动瞄准 + 拇指食指捏合确认」：凝视图标→捏合打开；凝视窗口边缘→捏合拖动/缩放；手放在膝盖上也能被下方摄像头识别。也可随时切换头瞄+捏合、近距 Direct Touch、6DoF 手柄、键鼠，或喊「豆包豆包」语音。纯手势有约 5–10 分钟学习曲线，捏合没有触觉反馈，「像戳空气」是正常现象 | 不拿手柄也能完成：打开一个应用、移动一个窗口、返回主空间 | 〔OF〕§2/§3 〔调研〕 〔眼手〕 |
| **7. 连 Wi-Fi** | 进入 设置 → Wi-Fi，选择第 1 节推荐的独立 5 GHz/6 GHz SSID，并与电脑/串流主机在同一路由器下。Mac 无线串流若每约 60 秒卡一下，把路由器 5 GHz 固定到信道 149 | Wi-Fi 信号强；设置详情显示连接在 5 GHz 或 6 GHz；开发者可用 `spacepro wireless status` 查看协商频段与速率 | 〔PB〕§2 〔BM〕§2.5 |
| **8.（开发者/Agent）开开发者模式与 USB 调试** | 戴上头显：设置 → 通用 → 关于本机 → 连点「软件版本号」7 次，直到提示已处于开发者模式；返回 设置 → 通用 → 开发者选项 → 打开 USB 调试；用**全功能 USB-C 数据线**（支持数据传输，纯充电线不行）连接电脑与算力盒；头显弹窗勾选「一律允许使用这台计算机进行调试」并点允许 | 电脑执行 `adb devices` 出现一行且状态为 `device`（不是 `unauthorized`，列表不为空）；或让 AI Agent 运行本仓 `./scripts/one-click-setup.sh --dry-run` 做只读体检 | 〔PB〕§2 〔BM〕§3.1 |
| **9. 第一天设置收尾** | 按第 3 节表格逐项过一遍，再按第 4 节安装应用；最后做文末 60 秒自检 | 第 3 节建议项已确认；自检清单全部通过 | 本页综合 |

## 3. 常见设置速查（第一天建议值）

| 设置项 | 建议 | 为什么 | 来源 |
| --- | --- | --- | --- |
| 刷新率 | 保持默认 90 Hz；支持高刷的应用在应用内再调 | 官方默认 90 Hz，兼顾 Micro-OLED 清晰度与续航 | 〔OF〕§2 |
| 电量与充电 | 日常保持电量 >20%；桌面开发接稳压 PD；长期插电让电池在 50–80% 区间循环；长期存放留 50–60% | 低电量可能出现 PWM 条纹/降刷；100% 满电高温浮充是高密度锂电鼓包的头号诱因（算力盒电池 7000 mAh / 54.32 Wh，续航约 2–2.5 小时） | 〔BM〕§3.4.4/§3.4.5 〔OF〕§2 |
| 系统版本 | 升级到 PICO OS ≥ 6.3.0 后再使用 PICO Connect 20.6.7；每次大版本 OTA 后让开发者重跑 `spacepro doctor` 复核 | 互联客户端 20.6.7 要求 PICO OS V6.3.0 及以上；OTA 可能重置幽灵进程限制等调试标志 | 〔OF〕§3/§5.1 〔BM〕§2.3 |
| 音频 | 头显自带立体声扬声器与 4 麦克风，日常会议/语音足够；Mac 外接 USB 麦用户按坑 8 处理；蓝牙耳机只作输出，不要用它的麦克风 | 蓝牙耳机一旦被任意应用调用麦克风，会塌成 16 kHz 单声道通话音质；PICO Connect 存在抢占/静音外接麦的缺陷 | 〔BM〕§1.1/§1.2 〔OF〕§2 |
| 语音助手 | 直接喊「豆包豆包」唤醒，可用 300+ 条快捷指令控制系统功能与第一方应用，也能结合眼前画面回答问题 | PICO OS 6 内置豆包空间助手，支持全双工语音与实时视觉理解 | 〔OF〕§3 |
| 权限与隐私 | 摄像头、眼动、面部与空间数据权限只授予信任的应用；在官方安全中心查看隐私与安全设置 | 空间感知数据敏感，官方提供相机与空间数据权限政策 | 〔OF〕§6.1 |
| 售后与支持 | 官方客服热线 400-1006-822（周一至周日 9:00–21:00）；开发者问题走中国区支持页或 Freshdesk 工单 | 首日遇到硬件、账号或开发者问题，先找官方渠道 | 〔OF〕§7.1/§6.1 |

**结束前 60 秒自检**：① 看远处系统文字不重影；② 视线焦点跟随；③ 捏合能打开应用、拖动窗口；④ Wi-Fi 连在 5/6 GHz；⑤ 商店能打开并装好一个免费应用；⑥（开发者）`adb devices` 正常或 Agent 体检通过；⑦（用电脑串流者）PICO Connect 能连上并出现虚拟屏。

## 4. 最该先装的应用（按人群）

| 人群 | 先装/先用 | 用途与入口 | 来源 |
| --- | --- | --- | --- |
| **所有人（系统自带，无需安装）** | 豆包空间助手、PICO 商店、PICO TV、PICO 浏览器 | 语音控制与视觉问答；商店积累 900+ 款 VR/MR 游戏与应用（[store.picoxr.com/cn](https://store.picoxr.com/cn/)）；PICO TV 沉浸观影；浏览器基于 Chromium，支持 WebXR/PWA 与 WebSpatial 空间网页 | 〔OF〕§2/§3 |
| **要连电脑的人（强烈推荐）** | **PICO Connect（PICO 互联）20.6.7** | macOS/Windows 官方客户端：最多 3 个电脑桌面模拟屏、电脑键鼠跨屏控制、4K 虚拟显示屏、无线串流最高 600 Mbps / 有线最高 1000 Mbps；下载：[picoxr.com/cn/software/pico-connect](https://www.picoxr.com/cn/software/pico-connect)。页面最底部有 DP-PCVR 扩展坞公测报名，入口生成与个人账号绑定的问卷链接，请勿公开转发 | 〔OF〕§5.1/§5.2 〔PB〕§2 |
| **近视用户（先备配件）** | 官方磁吸近视镜片 ¥599 / 蔡司磁吸光学插片 | 避免眼镜刮伤 Pancake 镜片，并提升眼动追踪与 ETAF 对焦精度；[京东商品页](https://item.jd.com/10238802000353.html) | 〔PB〕§2 〔OF〕§2 |
| **程序员 / PICO 开发者** | 官方 **PICO CLI**：`npm install -g @picoxr/pico-cli`（需 Node.js ≥ 20），再运行 `pico-cli setup --region cn` 把官方 Agent 插件与知识库装进 Claude Code、Codex、Cursor、Antigravity 等 13 个 Agent 宿主 | 一条命令搭建空间应用开发链（创建、构建、校验、打包、上传 PICO Store 与 Vibe Lab）。快速开始：[PICO CLI 快速开始](https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/)；资源页另提供 PICO Developer Center v1.5.1（设备管理/文件/上传/ADB，含 macOS 与 Windows 版）、PICO Emulator v6.3.0（无头显也能开发）、PICO Spatial Editor v6.3.8：[开发者资源页](https://developer-cn.picoxr.com/resources/) | 〔OF〕§4.1/§4.3 |
| **有 AI Agent、想让设备自动化的人** | 本仓库一键配置 + 7 款空间伴侣应用 | 把本仓库交给 Agent，先运行 `./scripts/one-click-setup.sh --dry-run` 预览，确认后一键配置永久无线桥接、Mac 护麦、spacepro MCP，并自动扫描配对 OpenLark Spatial、Persona Spatial、Buffin Spatial、NetSight MR、HoloVoice XR、GazeDrop XR、Neon Coaster XR。零基础复制提示词与验收命令见 [agent-setup.md](agent-setup.md) | 〔PB〕§1/§5 |

## 5. 官方入口与来源标签

| 用途 | 链接 |
| --- | --- |
| Space Pro 产品页 / 技术参数页 | https://www.picoxr.com/cn/products/pico-space-pro · https://www.picoxr.com/cn/products/pico-space-pro/specs |
| PICO 互联下载与 DP 公测入口 | https://www.picoxr.com/cn/software/pico-connect |
| PICO 开发者中国站 / Space Pro 中文 FAQ | https://developer-cn.picoxr.com/ · https://developer.picoxr.com/zh/document/discover/faqs-for-project-swan-and-pico-os-6/ |
| PICO CLI 快速开始 / npm 包 | https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/ · https://www.npmjs.com/package/@picoxr/pico-cli |
| 开发者资源（Spatial SDK、模拟器、Developer Center、Spatial Editor） | https://developer-cn.picoxr.com/resources/ |
| 官方商城 / PICO 商店 / 体验预约 | https://mall.picoxr.com/cn/pc · https://store.picoxr.com/cn/ · https://booking.picoxr.com |

标签对照：〔OF〕[`../official/LAUNCH_PUBLIC_FACTS.md`](../official/LAUNCH_PUBLIC_FACTS.md)（公开事实逐条附官方 URL，仓内核验日 2026-12-04）；〔PB〕[`../AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md)；〔BM〕[`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)；〔调研〕[`../research/claude-sweep/yt-space-pro.md`](../research/claude-sweep/yt-space-pro.md)（2026-12-04 社区视频深度调研，结论带证据分级）；〔账号〕[`../research/claude-sweep/pico-dev-account.md`](../research/claude-sweep/pico-dev-account.md)；〔眼手〕[`eyehand-design.md`](eyehand-design.md)。官方页面与软件会更新，功能、价格与版本以 PICO 最新页面为准。

## 深入阅读（仓库内详细文档）

- [给有 AI Agent 的普通用户：一页设备接入（复制提示词 + 验收命令）](agent-setup.md)
- [眼手交互设计一页纸：手势、热区、舒适度与检查清单](eyehand-design.md)
- [无线 ADB 与永久桥接一页纸](wireless-adb.md)
- [线缆、扩展坞与采集卡一页纸](cables-docks.md)
- [游戏与手柄一页纸](games-controllers.md)
- [开发者环境一页纸](dev-env.md)
- [Mac 工作流一页纸：PICO Connect、护麦、投屏、OBS](mac-workflow.md)
- [离线 AI 一页纸：断网出行与端侧模型](offline-ai.md)
- [零基础 Agent 配置手册：六阶段脚本与 7 应用矩阵](../AGENT_ONBOARDING_PLAYBOOK.md)
- [真机踩坑与硬件缺陷大全：抢麦、UsbFfs、AWDL、散热、16 KB 对齐](../PITFALLS_AND_HARDWARE_BUGS.md)
- [公开事实与官方链接全表：价格、规格、SDK、CLI、分发、PICO Space Program](../official/LAUNCH_PUBLIC_FACTS.md)
- [四层无线持久化与网络诊断](../WIRELESS_AND_NETWORKING.md)
- [100% 离线 AI 与断网 Air-Gap 工作流](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
