# PICO Space Pro 一页纸目录（One-Pagers）

> 本目录是 10 篇「一页纸」操作指南的总目录：每篇结论先行，带版本/数值表、可复制命令和发版或验收清单，文末「深入阅读」链接到 `docs/` 下的完整文档、`scripts/` 脚本、`examples/` 示例与 `skills/` 技能。
> 全部页面核对日期：**2026-12-05**。设备基线：PICO Space Pro（机型 `B3110`，代号 swan，高通 SM8850P，PICO OS 6.3 / Android 16，国行量产锁机，免 root）。
> 本目录内所有链接均为仓库相对路径；2026-12-05 已逐篇校验 10 篇正文的 229 个相对 Markdown 链接，全部指向存在的文件且大小写一致，无坏链。

## 按你是谁，先看哪篇

| 你现在的情况 | 建议阅读顺序 |
| --- | --- |
| 第一次戴 VR/MR 头显，没有技术背景，但身边有 AI Agent | [开箱第一天](first-day.md) → [给 Agent 的设备接入](agent-setup.md) |
| 只想把设备用起来：佩戴、账号、Wi-Fi、装应用、玩游戏 | [开箱第一天](first-day.md) → [线材与拓展坞](cables-docks.md) → [游戏与手柄](games-controllers.md) |
| 以 Mac 为主机，要在头显里三屏办公/串流 | [Mac 协同](mac-workflow.md) → [线材与拓展坞](cables-docks.md) → [无线开发](wireless-adb.md) |
| 程序员 / PICO 开发者，要建应用、真机调试、提审参赛 | [开发环境](dev-env.md) → [无线开发](wireless-adb.md) → [眼手交互设计](eyehand-design.md) → [Vibe Lab 提交](vibelab-submit.md) |
| 做空间 UI/交互设计，或让 Agent 按清单实现界面 | [眼手交互设计](eyehand-design.md)（可直接把第 5 节清单发给 Agent） |
| 经常出差/飞行，需要断网字幕、翻译、离线 AI | [离线 AI 与断网工作流](offline-ai.md) |
| 要参加 PICO Space Program / Vibe Lab 或金陀螺奖 | [Vibe Lab 与 PICO Space Program 提交](vibelab-submit.md) |

## 目录：标题 · 适合谁 · 一句话

| # | 标题（点击打开） | 适合谁 | 一句话 |
| --- | --- | --- | --- |
| 1 | [开箱第一天：PICO Space Pro 佩戴调节 · IPD · 眼动校准 · 手势 · Wi-Fi · 账号 · 开发者模式 · 常见设置 · 先装的应用](first-day.md) | 第一次用头显的普通用户（无技术背景、有 Agent 也行）；有技术背景的程序员；PICO 开发者 | 按 9 步约 30 分钟走完开箱清点、佩戴与额垫、IPD 电机调节、眼动校准、10 分钟手势练习、5/6 GHz Wi-Fi、中国区账号、开发者模式与首日应用安装，每步都有「看到什么算成功」和结束前 60 秒自检。 |
| 2 | [给有 AI Agent 的普通用户：一页搞定设备接入（复制即用的提示词 + 每步怎么确认成功）](agent-setup.md) | 没有命令行经验但会用 AI Agent（Claude Code、Codex、Antigravity、Cursor 等）的人；Agent 也可直接把本页当执行手册 | 复制一段中文提示词发给 Agent，按 7 步完成只读体检、`one-click-setup` 一键配置、拔线无线验收、macOS 外接麦守护、spacepro MCP 只读接入和 7 款伴侣应用配对，附六坑表、故障速查与官方入口。 |
| 3 | [无线开发一页纸：无线 ADB、免 Root SSH、反向隧道、断线重连与休眠/距离传感器](wireless-adb.md) | 要摆脱 USB 线做真机调试的程序员与 Agent 操作者；需要跨 Wi-Fi/NAT、酒店或企业 AP 隔离网远程连接的人 | 一次 USB 引导部署四层无线通道（TCP ADB 5555、Android 11 TLS 配对、免 Root `spacepro-sshd` :2222、tailcat 用户态 WireGuard 加出站 `ssh -R`），并给出 UsbFfs 覆写、重启复位、休眠假截图、距离传感器息屏、1Password SSH 卡死等 10 个坑的验收命令。 |
| 4 | [Mac 协同：三屏/串流、Apple Watch 解锁、护麦、防锁屏、键鼠、性能与清晰度](mac-workflow.md) | 以 Mac 为主机、在头显里跑最多三块虚拟屏办公/串流的用户；尤其是用 Apple Watch + 1Password、有外接 USB 麦的人 | 覆盖 PICO Connect 20.6.7 版本对齐、屏幕录制/麦克风/辅助功能/本地网络四项权限、后置雷雳与官方坞接线、三屏 4K90 验收、Apple Watch 解锁与 1Password/SSH 签名/sudo Touch ID、外接麦守护、佩戴联动短 TTL 防锁屏和标准拔插恢复序列。 |
| 5 | [线材与拓展坞一页纸：接 Mac/PC 最少要什么线](cables-docks.md) | 要采购或接线的所有人：Mac/PC 三屏办公用户、PS5/Switch 玩家、Steam Deck 等掌机用户、Windows 独显主机用户 | 按「PICO 互联虚拟屏（一根全功能 C 线）」与「坞外部视频输入（DP/HDMI/C）」两条路径给出最少线材、推荐型号与人民币价格区间、10 个直接导致 30 Hz 或无信号的接线坑，以及约 5 分钟只读检查法和分人群最小采购清单。 |
| 6 | [游戏与手柄一页通：PS/Switch 手柄 · 串流游戏 · 无手柄可玩](games-controllers.md) | 想玩 PS/Xbox/Switch 手柄串流、PCVR/PC 大作或 VR 原生游戏的玩家；没有手柄、靠凝视/裸手/触屏/键鼠玩的用户 | 速查 DualSense/DS4/PS3、Switch Pro/Joy-Con、Xbox、PICO 6DoF 手柄、Motion Tracker、PSVR2 Sense 的固件驱动与三级验收口径，对比 Chiaki/PXPlay、MS2130 采集棒、官方互联坞、Moonlight/ALVR 四条路线，并列出 6 款无手柄也能通关的本仓公开游戏。 |
| 7 | [开发环境一页纸：版本矩阵 → 第一个空间应用 → 真机调试/截图录屏/Soak/常见报错](dev-env.md) | PICO 开发者；从 Android Compose、Unity、Web 转空间开发的程序员；让 Agent 代搭环境的人 | 钉死 JDK 17/21（勿用 JDK 25）、Node ≥20、Gradle 8.13、AGP 8.13.2、Kotlin 2.1.20、SDK 35、Spatial SDK BOM 6.3.4、`@picoxr/pico-cli@1.0.0` 版本矩阵，给出 Spatial Compose 与 WebSpatial 两条最快出应用路径，外加真机调试、截图录屏证据核验、30 分钟 Soak/帧率/内存门槛和 11 条常见报错速查。 |
| 8 | [眼手交互设计一页纸：热区 · 悬停 · 捏合 · 拖动 · 多窗口 · 舒适度（开发者与 Agent 检查清单）](eyehand-design.md) | 空间应用设计师与开发者；没有 XR 背景但把界面交给 Agent 实现的人（可把本页连同目标界面发给 Agent 逐项自检） | 以「视线只负责瞄准、捏合才负责提交、眼睛扫过任何东西都不许有副作用」为红线，给出命中盒 ≥60dp、间距 ≥16dp、危险操作 ≥24dp、悬停/按压/回弹数值、1.75m 视距摆位与人体工学规范，以及 10 项发版前勾选清单、无头几何审计和真机舒适度验收方法。 |
| 9 | [离线 AI 与断网工作流：端侧模型、语音、飞机上能做什么](offline-ai.md) | 常坐飞机/高铁或在无路由器环境工作的人（面对面双语字幕、离线问答、代码辅助、离线影音）；端侧推理与内存预算工程人员 | 登机前在 Mac 上跑脚本备好约 315 MiB 语音包（VAD+中英流式 ASR+声纹）与 HY-MT1.5 翻译、Qwen2.5-3B 模型并校验推送；断网可跑双语字幕和本地问答，7B 以上模型与 code-server/Jellyfin 走 USB-C 隧道调 Mac，附四种无路由直连方式、硬件实测底牌和「不过不登机」验收清单。 |
| 10 | [Vibe Lab 与 PICO Space Program 提交一页纸](vibelab-submit.md) | 参加 PICO Space Program / Vibe Lab 赛事的个人与团队开发者；用官方 PICO CLI 或 AI Agent 一键发布作品的人；顺带关注金陀螺奖的团队 | 按「官网免登录报名 → Vibe Lab 登录填字段（GitHub 仓库 + 40 位 Commit、平台云构建统一签名）→ 官网手机号确认」三步走完参赛闭环，含北京时间线、全部表单字段约束、素材像素/体积规格、云构建与 16KB 对齐契约、七类驳回自查和只能本人完成的动作清单。 |

## 使用说明

- **怎么读**：每篇先看「先给结论」表拿到最少要求与推荐配置；照「步骤/命令」执行时，用每步的「看到什么算成功」或文末清单验收；需要完整上下文、脚本源码和实测数据时，点文末「深入阅读」。
- **来源标签**：文内 `〔PB〕`、`[场]`、`[坞]`、`[流]` 等代号对应本仓 `docs/` 下的详细文档或官方网页，标签对照在各篇开头或「来源」节；所有事实标注核验日期，官方页面与软件版本更新后以官方当天页面和本仓复测为准。
- **待实测标记**：标「待实测」的结论（主要是各类第三方手柄的物理配对/逐键/震动闭环、官方坞 DP IN 原生 4K60/90 路径、部分吞吐数据）只完成了固件层或只读核验，不要当成已验收结论；验收方法见对应页面的三级口径与检查命令。
- **面向三类读者**：无背景但有 Agent 的人直接用第 2 篇的提示词；有技术背景的程序员按第 3、7 篇搭链；PICO 开发者按第 7、8、10 篇开发、设计与提交。

## 官方信息总入口（各篇附完整链接表）

- PICO 开发者中国站文档总入口：<https://developer-cn.picoxr.com/document/>
- PICO CLI 快速开始（安装、`pico-cli setup` 接入 13 个 Agent 宿主）：<https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/>
- 开发者资源（SDK、模拟器、Spatial Editor、PICO Developer Center 下载）：<https://developer-cn.picoxr.com/resources/>
- PICO Space Pro 产品与规格：<https://www.picoxr.com/cn/products/pico-space-pro> ｜ PICO 互联下载：<https://www.picoxr.com/cn/software/pico-connect>

仓库总览与 CLI/MCP 说明见 [../../README.md](../../README.md)；本目录之外的完整文档清单见 `docs/` 目录，赛事与信息源台账见 [../BOARD.md](../BOARD.md)。

---

*本 README 是目录页，不替代任何一篇一页纸；新增一页纸时请在本表登记「标题、适合谁、一句话」，并保持文内相对链接可解析。*
