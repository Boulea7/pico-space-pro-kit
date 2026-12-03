# Quest / Android XR Homebrew 生态对 PICO OS 6（Android 16）的可迁移性深度调研

> 调研日期：2026-12-04。主题：Meta Quest 的 SideQuest / homebrew 生态（无线 ADB、scrcpy、QuestPatcher、Lightning Launcher、ALVR、QuestCraft、PojavLauncher/Amethyst 等）与 Android XR（Galaxy XR）早期自制生态中，哪些思路、工具与商业模式可以搬到 PICO Space Pro（B3110，PICO OS 6 / Android 16）。
>
> 证据分级：【官方】厂商/项目官方文档或仓库；【媒体】Road to VR、Kintezia、MetaverseWatcher、Google 博客等；【社区】GitHub 仓库、HN 评论、SideQuest API 实时条目；【本仓实测】`pico-space-pro-kit` 已有的真机记录。所有外部事实附 URL；SideQuest API 下载量为 2026-12-04 当日实时查询值。
>
> 方法说明：本次会话共享的 WebSearch 额度已耗尽（仅 1 次查询成功），故主要通过 WebFetch 精读页面、SideQuest 公开 API（`api.sidequestvr.com`）、GitHub API/`gh`、HN Algolia API 取证；Reddit 的 `.json`/RSS 在本网络环境返回 403/429 反爬，Shane Harris 的 Reddit 原帖未能直接读取，其数字经媒体转述并已标注。本报告只补充 `docs/` 已有文档未覆盖的「Quest homebrew 生态打法与迁移映射」，PICO 账号/上架/比赛细节见同目录 `pico-dev-account.md`、`pico-official-dev.md`、`monetization.md`、`pico-contests.md`、`github-xr-repos.md`。
>
> 事实核查复核（2026-12-04 事实核查轮）：本文件全部 75 个外部 URL 已逐一探测；SideQuest API 12 个条目与 8 组搜索计数、40+ GitHub 仓库元数据与关键 README、5 个 HN 条目原文及评论数、Road to VR / MetaverseWatcher / Kintezia / 两篇 Google 博客 / Morphe 官网 / PICO Space Program 规则 PDF（8 页全文与奖项表）均做了内容级核对。就地更正的问题：altvr.com/docs 已 301 跳转 microsoft.com（CreatorSDK 文档现址为 altvr.app/docs）、Silent Hill 2 第二个 Home 下载数、xr-porting-hub / QuestPatcher / ALVR / alvr-visionos 的推送日期、YouTube 演示视频发布日期、wlesieutre 引语原词、规则 PDF 与 XR Bootcamp 主体的混淆、2026 中国区比赛三赛道口径。未能独立核实的 CVE 细节与 Reddit 原帖仍保留文末「待验证」标注。

---

## 结论速览

1. **Quest homebrew 生态的真正资产不是某个 APK，而是四层基础设施**：① 非官方目录与分发（SideQuest，2019 年至今）；② 零门槛连接/调试面（开发者模式 + 无线 ADB + scrcpy）；③ 改机/模组格式与工具链（QuestPatcher + QMOD + Scotland2、Morphe 补丁源）；④ 高粘性移植品类（PCVR 串流 ALVR/WiVRn、Java 版 Minecraft 的 QuestCraft/Amethyst、自定义 Home 环境、经典 FPS 端口）。这四层全部建立在「Android + OpenXR」之上，与 PICO OS 6 的技术底座同构，迁移窗口正开着。【媒体/社区】[Road to VR 2026-10-13](https://roadtovr.com/the-best-way-to-sideload-games-on-quest-just-got-better/) · [SideQuest API](https://api.sidequestvr.com/v2/apps/21783)

2. **SideQuest 在 2026 年 10 月完成了一次「去开发者模式、去 USB、去 PC」的范式升级**：用户用 Meta 账号登录、经蓝牙授权后由 SideQuest 启用无线 ADB，或直接在 Quest 浏览器下载 APK → 系统文件 App → Package Installer 安装；侧载应用直接进入主库，不再需要 Unknown Sources；并可在头显内登录 Steam 自动下载 Doom 3 / Half-Life / Quake / Tomb Raider 等已有 VR 端口。这证明「侧载摩擦」可以被产品化到接近官方商店的体验——而 PICO OS 6 已有标准 Android 16 无线调试（TLS + 配对码），本仓 `spacepro wireless` 已在真机上打通配对与动态端口读取，缺的正是 SideQuest 式目录与头显内安装体验。【媒体】[MetaverseWatcher 2026-10](https://www.metaversewatcher.io/sidequest-no-developer-mode-usb-quest-in-headset-install-steam-ports-october-13/) · [Kintezia 2026-10-07](https://kintezia.com/en/work/sidequest-autonomous-vr-no-pc) · [本仓 WIRELESS_AND_NETWORKING.md](../../WIRELESS_AND_NETWORKING.md)

3. **Quest 明星 homebrew 工具早已支持 PICO 旧机型，Space Pro 是它们的「下一代目标机」而非陌生平台**：ALVR 官方兼容表列出 Pico Neo 3/4/4 Ultra（[ALVR README](https://github.com/alvr-org/ALVR)）；WiVRn 同时支持 Pico Neo 3/4 与 Samsung Galaxy XR（[WiVRn README](https://github.com/WiVRn/WiVRn)）；QuestCraft 明确支持 Pico Neo 3/4/4U，SideQuest 累计下载 **4,046,346** 次且条目 `supports_pico=true`（[SideQuest API app/7150](https://api.sidequestvr.com/v2/apps/7150)）；Lightning Launcher 的 SideQuest 条目同样 `supports_pico=true`（[app/21783](https://api.sidequestvr.com/v2/apps/21783)）；DreamGrid 直接定位「Quest, Pico VR and HTC Vive」三平台启动器（[DreamGrid](https://github.com/basti564/DreamGrid)）。

4. **Galaxy XR（Android XR 首发机，2025-10-22 发售，$1,799）在约 13 个月内重演了 Quest 的 homebrew 剧本，而且速度更快**：截至 2026-11-21，社区索引 [GalaxyXR-Forge](https://github.com/AngelDark92/GalaxyXR-Forge) 已收录 71 个仓库，覆盖 KernelSU root（含 CVE-2026-43284、CVE-2026-43499 利用）、内核模块、ALVR 4:4:4 补丁、VRCFT 面眼追踪桥、QEMU 虚拟机 [AnjinVirtualComputer](https://github.com/SimonJGillespie/AnjinVirtualComputer)（2025-12-09 发布 Galaxy XR 版）；[xr-porting-hub](https://github.com/AngelDark92/xr-porting-hub) 用 [Morphe](https://morphe.software) 补丁把 Quest/PICO 的 Steam Link VR、4XVR 移植到 Galaxy XR。这套「补丁源 + 精确版本锁定 + 社区索引」就是 PICO Space Pro 当下最该抢的生态位。

5. **PICO Space Pro 上已经出现第一批「Quest 式」自制信号**：2026-12-02 新建的 [pico-space-pro-vrcft](https://github.com/George-Bai-VDS/pico-space-pro-vrcft) 为 PICO Connect 的「VRCFT Compatibility Mode」做兼容补丁，把 Space Pro 的眼/面追踪接入 VRCFaceTracking 5.1.1；上游 [PicoStreamingAssistantFTUDP](https://github.com/regzo2/PicoStreamingAssistantFTUDP) 早已为 Pico 4 Pro/Enterprise 提供面追 UDP 模块。GitHub 上还有 `jason-jm/` 的 Reality Team 八件套（伞仓 [jason-jm/reality-team](https://github.com/jason-jm/reality-team) 自述「eight apps for PICO Space Pro: Office, Image Studio, Video Editor, CAD, NAS Player, File Transfer, Unzip and Rocket」；已核到独立仓 RealityOffice、reality-video-editor、reality-nas-player，2026-11-12 至 12-02 活跃）、[bingxueyeah/dice-house-pico-space](https://github.com/bingxueyeah/dice-house-pico-space)（2026-12-01 新建）、[xgrids/LCCSDK_PicoSpacePro_Sample](https://github.com/xgrids/LCCSDK_PicoSpacePro_Sample)（2026-12-01 新建）等 2026-11 下旬至 12 月初的新仓库。生态处于「前 100 个项目」的窗口期，工具链与目录的先发者有机会成为事实标准。

6. **可直接搬运的产品形态按性价比排序**：① 把本仓 `internal/gaming` 的 recipe 注册表泛化为社区目录 + 一键安装器 `spacepro hub`（SideQuest 内核）；② 做 Space Pro 第三方空间启动器（Lightning Launcher 路线，先做 Full Space 面板 App，再验证默认 Home 替换）；③ 定义 PICO 模组包格式 PMOD + `spacepro mod`（QuestPatcher/QMOD 与 Morphe 补丁源的合体，先做兼容补丁不碰商业游戏破解）；④ 把 Amethyst + Vivecraft（QuestCraft 技术栈）做成 Space Pro 一键方案；⑤ 统一串流控制台并向上游 ALVR/WiVRn 贡献 B3110 设备支持。

7. **商业模式有成熟先例且与用户目标兼容**：免费启动器引流 + 付费调参工具（Lightning Launcher 免费、同作者 [Quest Game Tuner](https://github.com/threethan/Quest-Game-Tuner) 在 itch.io 付费，提供逐应用分辨率/帧率/注视点/CPU-GPU 档位）；重型移植靠 Patreon（[QuestCraft](https://github.com/QuestCraftPlusPlus/QuestCraft) 团队 3 主力 + 11 第三方）；开源串流靠 Open Collective/发行版打包（[ALVR](https://github.com/alvr-org/ALVR)、[WiVRn](https://github.com/WiVRn/WiVRn)）；内容包（Custom Home 环境）单条目下载量可达 40 万+。对我们而言，「开源工具链 + 官方商店精品 + Space Program 比赛（截止 2026-12-19，见 [pico-contests.md](pico-contests.md) 与[官方规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)）+ 付费 Pro 功能」是四条可并行的收入/曝光路径。

8. **不能照搬的部分必须明确**：Quest 的 QMOD 模组与 Scotland2 加载器绑定具体 Quest 游戏的 il2cpp 代码与 Quest 运行时，模组文件本身不能在 PICO 上运行；SideQuest 2026 新流程依赖 Meta 账号与蓝牙通道，机制未公开，不能假设可复用于 PICO；Android XR 的 Jetpack XR SceneCore 应用与 PICO Spatial Engine 是两套 runtime/SDK（本仓 [github-xr-repos.md](github-xr-repos.md) 已做 API 地图），普通 Android APK 与标准 OpenXR 客户端可迁移，深度绑定 Android XR 扩展的应用需要适配。

---

## 详细发现

### 1. SideQuest：非官方 VR 商店的四层结构与 2026 年范式升级

**1.1 它是什么、规模多大**

SideQuest 由 Shane Harris 等人于 2019 年创立，是 Meta Quest 上历史最久、规模最大的非官方应用商店，定位为「leading unofficial Quest store」（[Road to VR，2026-10-13，Scott Hayden](https://roadtovr.com/the-best-way-to-sideload-games-on-quest-just-got-better/)）。其桌面端是开源的 Electron + Angular 应用（[SideQuestVR/SideQuest](https://github.com/SideQuestVR/SideQuest)，GitHub API 当日 424 stars，最近推送 2026-10-26；README 给出 `yarn install / yarn start / yarn dist` 构建方式）。

规模信号（注意口径不同）：

- 媒体 MetaverseWatcher 转述 Shane Harris 2026-09-08 在 r/OculusQuest 的帖子称，SideQuest 已有 **450 万注册账号**，并在重做无线系统、推出功能对齐桌面端的头显内 App、实验 Quest 3 207 Hz 刷新（[MetaverseWatcher](https://www.metaversewatcher.io/sidequest-no-developer-mode-usb-quest-in-headset-install-steam-ports-october-13/)，媒体转述社区帖，原帖本次未能直接读取）。
- SideQuest 公开 API 的实时下载计数（2026-12-04 查询 `https://api.sidequestvr.com/v2/search?query=...` 与 `/v2/apps/<id>`）显示头部 homebrew 条目的量级：

| 条目 | SideQuest app id | 下载数（API 当日） | `supports_pico` | 许可字段 |
| --- | --- | --- | --- | --- |
| QuestCraft（Minecraft Java VR 移植） | 7150 | 4,046,346 | true | OPENSOURCE |
| QuestZDoom（Doom 引擎端口） | 796 | 466,934 | false | FREE |
| ALVR（PCVR 串流） | 9 | 309,764 | true | FREE |
| Quest App Launcher（Unity 启动器，2019-08 创建） | 199 | 175,144 | false | FREE |
| Lightning Launcher | 21783 | 172,083 | true | FREE |
| AnExplorer VR File Manager | 36979 | 47,269 | true（且 supports_magic_leap） | FREE |
| DeoVR - Pico | 12018 | 25,335 | true（仅 Pico） | FREE |
| Evolve Launcher | 60363 | 11,945 | true | FREE |
| Lambda1VR - Half-Life VR (Pico 4) | 20767 | 10,977 | true（仅 Pico） | OPENSOURCE |
| Doom3Quest for Pico 4 | 42786 | 8,058 | true（仅 Pico） | OPENSOURCE |
| RazeXR (Pico) | 24600 | 5,534 | true（仅 Pico） | FREE |
| PicoZDoom (QuestZDoom for Pico 4) | 40085 | 4,778 | true（仅 Pico） | OPENSOURCE |

API 条目还包含 `packagename`、`versionname/versioncode`、`created/updated`（毫秒时间戳）、`license`（FREE/PAID/OPENSOURCE/DEMO）、`search_tags`、`supports_quest/go/other/magic_leap/pico/link`、`downloads/views/score_points` 等结构化字段（[Lightning Launcher 完整条目](https://api.sidequestvr.com/v2/apps/21783)）。这套「目录即 API + 元数据 + 下载计数 + 多设备标志」的设计本身就是可复刻的资产。

**1.2 连接与安装流程的三次演进**

- **经典 PC 流程（2019–2025）**：Meta 账号注册开发者组织 → Meta Horizon 手机 App 开启 Developer Mode（系统更新后可能要重开）→ USB 连 PC → 授权调试 → SideQuest 桌面端拖拽 APK 安装。Meta 官方 ADB 文档（页面标注 last_updated 2024-07-11）记载的无线方式是先 USB 连接，`adb shell ip route` 取 IP，`adb tcpip 5555` 后 `adb connect <ip>:5555`，再 `adb install -r`；并警告 `adb install` 绕过正常安装流，Cloud Backup 不会登记这些应用（[Meta Developer: Android Debug Bridge](https://developers.meta.com/horizon/documentation/unity/ts-adb/)）。
- **浏览器直连阶段（2024）**：据 Kintezia 文章的 Trivia 部分转述 UploadVR，SideQuest 在 2024 年集成了 **WebUSB 与 WebADB**，兼容浏览器可直接与头显通信，部分 Android 设备或 Chromebook 无需 PC（[Kintezia 2026-10-07](https://kintezia.com/en/work/sidequest-autonomous-vr-no-pc)）。
- **2026 年 10 月的「无开发者模式」流程**：SideQuest 于 2026-10-06 在 X 发布公告（[原帖](https://x.com/SideQuestVR/status/2107546362409857403)，API 核验发布时间 2026-10-06 18:59 UTC），同日官方在 YouTube 发布约 12 分钟演示视频（[YouTube `ByWjKGKMUfM`](https://www.youtube.com/watch?v=ByWjKGKMUfM)，频道 SideQuest VR，标题「No PC. No Dev Mode. SideQuest Just Changed」，页面发布时间 2026-10-06、实测时长 694 秒；Kintezia 10-07 文章嵌入该视频），10-13 Road to VR 发表上手 walkthrough。新流程有两条路径（[Road to VR](https://roadtovr.com/the-best-way-to-sideload-games-on-quest-just-got-better/) · [MetaverseWatcher](https://www.metaversewatcher.io/sidequest-no-developer-mode-usb-quest-in-headset-install-steam-ports-october-13/)）：
  1. **PC/手机伴侣路径**：访问 `sdq.st/get`（桌面）或 `sdq.st/go`（手机），用 Meta 账号登录，允许 SideQuest 通过**蓝牙**连接，文章称其「enables wireless ADB」，随后自动把 SideQuest 装到头显；Google Play 版本当时「rolling out now」。
  2. **纯头显路径**：Quest Browser 打开 `sdq.st/go` 下载 APK → 打开 Files App 的 Downloads/Recent → 三点菜单 **Open With → Package Installer** → 安装后打开 → 同意把 SideQuest 加入库。
  关键体验变化：通过 SideQuest 安装的应用直接出现在 Quest 主库，不再需要进 Unknown Sources；头显内 SideQuest 可登录 Steam（手机扫码），自动下载受支持的游戏端口文件（仅限**已有 VR 端口**，点名 Doom 3、Half-Life、Quake、Tomb Raider；未拥有原作时可在头显内跳转购买，SideQuest 不提供游戏数据）。Game Optimizer（逐应用纹理分辨率、注视点渲染、CPU/GPU 档位）仍需经 SideQuest 桌面或 Android App 做一次授权，但不需要永久开启开发者模式。Meta 官方未对该机制公开评论，底层蓝牙如何启用无线 ADB 未被技术解释；媒体也警告未来 Horizon OS 更新可能影响该流程。

**对 PICO 的含义**：PICO OS 6（Android 16）原生具备 Android 11+ 的无线调试配对体系——官方 Android 文档要求在开发者选项中开启 Wireless debugging，用配对码执行 `adb pair <ip>:<port>`，配对一次后密钥持久化、同网自动连接（[Android ADB 官方文档](https://developer.android.com/tools/adb)）。本仓真机记录显示 PICO OS 6.3.0 的设置页会折叠/隐藏该入口，但可通过多级 Intent 探测直达 AOSP 无线调试页，配对后可用 `adb_wifi_enabled=1` 与 `service.adb.tls.port` 管理开关和动态端口（[docs/WIRELESS_AND_NETWORKING.md](../../WIRELESS_AND_NETWORKING.md) Layer 2）；`docs/TOOLCHAIN_AND_WORKFLOWS.md` 记录了「免插线直接配对」路径：`adb pair` → `adb connect` → `pico-cli device connect`。也就是说，SideQuest 2026 流程里最难的「让普通用户完成 ADB 配对」在 PICO 上已有技术底座和本仓自动化基础；差距在**目录、信任、头显内安装引导、库集成与更新机制**。

### 2. 连接与控制面：无线 ADB、scrcpy 与「设备桥」工程化

- **scrcpy**（[Genymobile/scrcpy](https://github.com/Genymobile/scrcpy)，Apache-2.0，GitHub API 当日 156,481 stars，2026-12-03 仍在推送）是 Android 设备显示/控制的事实标准，通过 adb 隧道在主机端解码 `MediaCodec` 画面并注入输入，无需 root。本仓已把 scrcpy 纳入工具链并有两条真机经验：抓取头显屏幕/调试画面与用 `--video-source=camera --camera-id=0` 取物理 VST 相机原图（约 29 fps、图像上下颠倒需 OBS 翻转）；**必须加 `--no-audio`**，否则可能把 `STREAM_MUSIC` 音频路由带离头显扬声器（[docs/TOOLCHAIN_AND_WORKFLOWS.md](../../TOOLCHAIN_AND_WORKFLOWS.md) 第 90–96 行、[docs/WIRELESS_AND_NETWORKING.md](../../WIRELESS_AND_NETWORKING.md) 第 324 行）。`spacepro cast camera` 已封装该路径（实现见 `internal/cast/cast.go`）。
- **Quest 官方连接文档的工程细节**（多设备时 `adb -s <serial>` 选择、`adb kill-server` 重置、Oculus ADB 驱动）对 PICO 同样适用（[Meta ADB 文档](https://developers.meta.com/horizon/documentation/unity/ts-adb/)）。
- **可迁移的工程模式**：把「发现设备 → 配对 → 连接 → 授权 → 安装 → 日志/截图/录屏」做成一个可被 CLI、MCP、未来头显 App 复用的设备桥库。本仓 `internal/adb`（含 `wifi.go`）与 `internal/wireless`（`bootstrap.go`、`bridge.go`、`probe_settings.go`、`tls_status.go`）已经是这个形态，并注册了 `spacepro wireless {up,doctor,status,tls-enable,bridge-install,bootstrap,probe-settings,ssh,reverse-tunnel,tailcat-shell}` 命令组（[cmd/spacepro/main.go](../../../cmd/spacepro/main.go) 第 37 行）。Quest 生态的经验是：**连接层越无感，上层目录/模组/串流工具的传播越快**——SideQuest 把连接做成了产品的第一屏。

### 3. 启动器/Home 替代：Lightning Launcher 及其谱系

Quest 的默认 Home 由系统锁定，第三方启动器不能简单替换桌面，社区发展出一套绕行设计，代表项目：

- **Lightning Launcher**（[threethan/LightningLauncher](https://github.com/threethan/LightningLauncher)，GPLv3，677 stars，2026-08-10 推送；GitHub 仓库描述自称 **700K+ Downloads**，2026-12-04 复核 GitHub release 资产累计下载 791,093 次（shields 徽章 791k）；SideQuest 条目版本 10.0.1、SideQuest 下载 172,083）。功能清单几乎是一份「XR 启动器产品需求文档」：
  - 同时列出官方商店与侧载应用；手动隐藏/重命名/替换图标；持续更新的高清横幅/图标/标签库 [threethan/MetaMetadata](https://github.com/threethan/MetaMetadata)；图标/横幅切换、密度/间距、10 种预设样式与自定义壁纸；
  - **网站即应用**：编辑模式 Add Website，默认引导安装 [Lightning Browser](https://github.com/threethan/LightningBrowser)（基于 GeckoView/Firefox 的 Android TV/VR 浏览器，MIT，59 stars），让网站以原生 App 形态运行并支持 TV 光标；也可交给 Quest Browser；
  - 自动按平台分组（VR Apps / 2D Apps / Android TV / Websites）+ 最多 20 个自定义组 + Hidden 组 + 星标 + 即时搜索（回车开第一个结果）；
  - Quest 多任务：2D 应用可自定义窗口尺寸、可与启动器并排；可选 Usage Stats 查看游戏时长；
  - **入口绕行**：在 `Settings → Shortcut Settings` 配置悬停 Dock 图标时打开 Lightning Launcher，多数 Quest 版本还能直接把它加到 Dock；
  - 与付费的 Quest Game Tuner 深度集成（启动器内直接调参、播放时长图表）。
  - README 明确点名相关项目：[QuestAudioPatcher](https://github.com/threethan/QuestAudioPatcher)（补丁原生应用以支持 Quest 2 后台音频）、[PiLauncherNG](https://github.com/ValentineShilov/PiLauncherNG)（PiLauncher 的忠实 fork）、[DreamGrid](https://github.com/basti564/DreamGrid)（「no longer works properly on Oculus devices, but may be better for PicoVR」）、[Oculess](https://github.com/basti564/Oculess)（配置为 device owner 后可为所有应用提供后台音频等高级能力）。
- **DreamGrid**（[basti564/DreamGrid](https://github.com/basti564/DreamGrid)，GPLv3，121 stars，2025-07 推送）：明确支持 Oculus Quest、Pico VR、HTC Vive 的通用启动器——证明「一套 Android 启动器适配多品牌 XR」在技术上成立，只是各厂商系统限制不同。
- **Oculess**（[basti564/Oculess](https://github.com/basti564/Oculess)，The Unlicense，1,881 stars，2025-09 推送）：利用 Android Device Owner（`dpm set-device-owner` 路径）移除 Quest 账号要求与遥测、解锁后台音频等。这是「用 Android 企业管理 API 获得系统级控制力」的典型，PICO OS 6 上能否设置 device owner、是否被厂商限制，需要真机验证（见待验证）。
- **Quest App Launcher**（SideQuest id 199，包名 `aaa.QuestAppLauncher.App`，Unity 实现，2019-08-09 创建，175,144 下载）是最早的 Quest 第三方启动器之一，说明「更好的应用列表 + 侧载可见性」从生态第一年就是刚需。

**迁移判断**：PICO OS 6 上做启动器有两条路径。保守路径（确定性高）：做一个 Full Space 空间面板 App，用 `PackageManager.queryIntentActivities`/`getLaunchIntentForPackage` 枚举并启动全部应用（含侧载），提供分组、搜索、横幅元数据、网站快捷方式、使用时长、逐应用调参入口——不依赖替换 Home，立刻可用。激进路径（需验证）：声明 `CATEGORY_HOME` 尝试成为默认桌面，或复刻 Lightning 的「设置→快捷方式/Dock 悬停」绕行；PICO OS 6 的系统 Launcher 与 Dock 定制能力未找到公开文档，需真机实测。Lightning Launcher 本身在 SideQuest 元数据中已声明 `supports_pico=true` 且「can run on any Android device」，可以直接把其 APK（`com.threethan.launcher` v10.0.1）装到 Space Pro 做对照实验，但 GPLv3 代码若 fork 需遵守 copyleft。

### 4. 模组化层：QuestPatcher/QMOD 与 Galaxy XR 上的 Morphe 补丁模式

**4.1 QuestPatcher + QMOD：Quest 改机的标准格式**

- [Lauriethefish/QuestPatcher](https://github.com/Lauriethefish/QuestPatcher)（zlib 许可，393 stars；2026-12-04 复核：最近代码推送为 2026-01-07、2026-12 初仍有 issue 维护活动，原记「2026-11-25 仍有活动」未能在提交/推送记录中证实；最新正式 release 为 2.10.0，2024-08-14，README 另链 nightly 构建）是跨 Windows/Linux/macOS 的 GUI 模组安装器，面向 Quest 上**任何 il2cpp Unity 应用**，最初为 Gorilla Tag 制作；支持 [QuestLoader](https://github.com/sc2ad/QuestLoader/) 与 [Scotland2](https://github.com/sc2ad/Scotland2) 两种 mod loader。仓库解决方案含 `QuestPatcher.Axml`（Android 二进制 XML 处理）、`QuestPatcher.Zip`、`QuestPatcher.Core`，即它通过改写 APK 的 AXML/资源并重新打包签名、注入加载器，再经 adb 安装、推送 QMOD 模组。
- **QMOD 格式规范 v1.1.0**（[QuestPatcher.QMod/SPECIFICATION.md](https://github.com/Lauriethefish/QuestPatcher.QMod/blob/main/SPECIFICATION.md)）：QMOD 是一个 ZIP（不得 ZIP64），必须恰好含一个 `mod.json`（符合 JSON Schema），并通过 `modFiles`/`lateModFiles`/`libraryFiles`/`fileCopies` 声明模组文件、延迟加载文件、原生库与拷贝动作，可选 `coverImage`。这是一种「清单 + 载荷 + 安装动作」的声明式模组包格式，与游戏内容无关、工具链通用。
- 模组加载器仍在维护：[sc2ad/Scotland2](https://github.com/sc2ad/Scotland2)（MIT，22 stars，2026-11-29 推送）自述为「A Quest/Android specific modloader for Beat Saber」。Beat Saber 模组文化（早期 BMBF → QuestPatcher/QMOD）是 Quest homebrew 中最大的 modding 社区，HN 2025-03 的讨论仍提到「modding the Quest version is notoriously more fussy than the PC version」（[HN item 43440268](https://news.ycombinator.com/item?id=43440268)）。

**4.2 Android XR 上的新一代补丁基础设施：Morphe + 补丁源 + 社区索引**

Galaxy XR 社区没有简单照搬 QMOD，而是采用了通用 Android APK 补丁器 [Morphe](https://morphe.software)（页面标注「Open source and free forever」，源码组织 [github.com/MorpheApp](https://github.com/MorpheApp)；当日官网提供 Morphe Manager for Android `morphe-manager-2.10.2.apk` 与 Morphe Desktop `morphe-desktop-2.6.3-all.jar`（需 Java 21+）；社区补丁包在 [morphe-patches.software](https://morphe-patches.software/)）。Morphe 源自知名 modded YouTube 工具团队，本职是对 YouTube/YouTube Music/Reddit 等 APK 做声明式补丁（去广告、SponsorBlock、UI 定制等），补丁以「patch source」形式分发。

XR 移植把这套机制用到了跨头显适配：[AngelDark92/xr-porting-hub](https://github.com/AngelDark92/xr-porting-hub)（21 stars；2026-12-04 复核最近推送与最新 release v2.10.0 均为 2026-11-17，原记 2026-11-30 推送有误）提供 Morphe 1.30.0+ 补丁，把 **Meta Quest 与 PICO 的 APK 补丁后运行在 Samsung Galaxy XR（SM-I610）** 上：

- 已支持 [Steam Link VR](https://www.meta.com/experiences/steam-link/5841245619310585/)（`com.valvesoftware.steamlinkvr`，锁定 2.0.20–2.0.24 的多个精确 build）与 [4XVR](https://www.meta.com/experiences/4xvr-video-player/5936567899722707)（`cn.vr4p.oculus4xvrplayerov` 2.0.22）；补丁内容包括分辨率/色彩/OLED、麦克风、控制器追踪与触感、权限、启动崩溃，以及「launch-critical, default-on Meta platform decoupling」（解除 Meta 平台依赖）；
- 工作流：用 Chrome 扩展 [DownQ](https://chromewebstore.google.com/detail/downq/clocmpojdjmikkaepgkmplgooejmnchb) 从 Meta 商店页面下载**精确版本/build** 的原始 APK（版本名相同不等于 build 相同）→ 头显装 Morphe Manager → 添加补丁源（`morphe.software/add-source?github=AngelDark92/xr-porting-hub`）或导入 `.mpp` → 选 APK（开启版本/build 校验）→ 补丁并安装；
- 控制器修复分三档：非 root 用姿态外推 + 速度帧补丁；授权 Shizuku 后可经 Shizuku 读控制器 HAL 与触感；root（KernelSU）则用内核模块，且明确「不要混用 APK 补丁与 root 模块」；
- 配套 PC 侧 [GalaxyXR-Driver](https://github.com/AngelDark92/GalaxyXR-Driver)（从 Sboys3 SteamVR 驱动与 timkhronos 实现起步）提供 Galaxy XR 身份、原生面板分辨率、控制器模型与图像处理（Optical Flow）。

[GalaxyXR-Forge](https://github.com/AngelDark92/GalaxyXR-Forge)（20 stars，索引声明 curated 2026-11-21、**71 个仓库、9 个分组**）则是「社区一切」的导航站：Root & Kernel（[4uva4ek/KernelSU-GXR](https://github.com/4uva4ek/KernelSU-GXR)、[booinspace/galaxyxr-root](https://github.com/booinspace/galaxyxr-root) 用 DirtyFrag CVE-2026-43284 针对 AZJ2 固件、[compdoge/gxr-ghostlock](https://github.com/compdoge/gxr-ghostlock) 用 GhostLock CVE-2026-43499 针对 AZF3、[diabl0w/DFRoot](https://github.com/diabl0w/DFRoot) 免刷 boot 加载内核模块）、KernelSU 模块（风扇控制、透视常驻、相机调试流、麦克风增益、控制器 whitening/时间戳、OpenXR QUALITY、OTA 控制）、面眼追踪桥（[gxr-face-bridge](https://github.com/compdoge/gxr-face-bridge)、[gxr-root-ft](https://github.com/compdoge/gxr-root-ft)、[LinkFT](https://github.com/compdoge/LinkFT)、[VRCFT-ALVR-UE](https://github.com/compdoge/VRCFT-ALVR-UE)）、PCVR 驱动与 ALVR 分支（[galaxy-xr-alvr-pyrowave-444](https://github.com/Terminal-ennui/galaxy-xr-alvr-pyrowave-444) 补丁 ALVR 20.13 实现 4:4:4 全色度）、游戏/模拟、诊断与样例。

**迁移判断与边界**：

- 可迁移的是**格式与工作流**：声明式补丁/模组清单（QMOD 的 `mod.json` 思路 + Morphe 的 patch source/`.mpp` + 精确 build 锁定 + 校验）、社区索引站、「非 root → Shizuku → root 模块」三档权限路径、补丁与 root 模块互斥的工程纪律。
- 不可直接迁移的是**具体模组**：QMOD/Scotland2 模组针对 Quest 上特定游戏的 il2cpp 方法与 Quest 运行时；把 Quest 游戏 APK 补丁到 PICO 同样要处理平台 SDK 解耦、OpenXR 扩展差异、控制器映射（xr-porting-hub 的 TECHNICAL_REFERENCE 证明这是主要工作量）。
- 合规红线：模组/补丁应聚焦开源软件、用户自有内容与**兼容性适配**；对商业付费游戏做破解/去授权（如 xr-porting-hub 中 4XVR 的「premium unlock」实验性补丁默认关闭）不应进入我们的产品或比赛作品。PICO 商店应用可能有签名/完整性校验，补丁后重签能否运行需实测。

### 5. PCVR 串流：ALVR / WiVRn / Moonlight 系在多品牌 Android XR 上的位置

- **ALVR**（[alvr-org/ALVR](https://github.com/alvr-org/ALVR)，8,156 stars，2026-12-04 复核最近推送为 2026-12-01；是 [polygraphene/ALVR](https://github.com/polygraphene/ALVR) 的活跃 fork）README 兼容表：头显含 Apple Vision Pro（App Store 客户端 [alvr-id6479728026](https://apps.apple.com/app/alvr/id6479728026)）、Quest 1/2/3/3S/Pro（Meta Store）、**Pico Neo 3/4/4 Ultra**、Play For Dream YVR 1/2/MR、Vive Focus 3/Vision/XR Elite、PhoneVR；PC 端 Windows 10/11 + SteamVR，服务端在 Steam 上架（[Steam app 3312710](https://store.steampowered.com/app/3312710)），编码支持 NVENC/AMF/VPL；另有实验性 [alvr-org/alvr-visionos](https://github.com/alvr-org/alvr-visionos)（534 stars，2026-12-04 复核最近推送为 2026-10-30）与 nightly 仓库。SideQuest 条目下载 309,764 且 `supports_pico=true`（[API app/9](https://api.sidequestvr.com/v2/apps/9)）。
- **WiVRn**（[WiVRn/WiVRn](https://github.com/WiVRn/WiVRn)，GPLv3，1,900 stars，2026-12-03 推送）是「Fully FOSS PCVR streamer」，PC 服务端面向 **Linux**（Arch/Fedora/Gentoo Guru/NixOS/Ubuntu PPA/Flathub 均有包，Flatpak 内置 xrizer 与 OpenComposite），头显兼容表含 Quest 全系列、**Pico Neo 3/4**、Vive Focus 3/XR Elite（标注 laggy）、**Samsung Galaxy XR ✓**、「Other Android VR ?」；网络用 Avahi/mDNS（5353/UDP）与 **9757/UDP+TCP**；客户端可经 Meta Store 或按头显下载 APK（adb 安装后在 Unknown Sources）；支持麦克风、手追、眼追权限；协议版本必须客户端/服务端严格一致（含 git commit 后缀）。
- **Moonlight 系**：本仓已 recipe 化 [ClassicOldSong/moonlight-android](https://github.com/ClassicOldSong/moonlight-android)（Artemis 客户端）、[Gilleece/moonlight-android-xr](https://github.com/Gilleece/moonlight-android-xr)（原生 OpenXR + 实时 2D→3D）、官方 moonlight-android、better-xcloud、chiaki-ng、chiaki、pxplay（见 `internal/gaming/gaming.go` 第 89–156 行的 recipe 定义与资产正则）。
- **Galaxy XR 社区的串流补课**说明串流是新头显生态的第一刚需：除官方/上游外，出现了 4:4:4 补丁 ALVR、面眼中继、PC 侧 SteamVR 驱动、VRCFT 模块等一整套（见 4.2 与 [GalaxyXR-Forge PCVR 分组](https://github.com/AngelDark92/GalaxyXR-Forge)）。HN 上 2025-11-12 一条关于 Galaxy XR 的评论也提到「foveated streaming 是对所有内容自动生效的更易实现的优化」（[HN item 45904494](https://news.ycombinator.com/item?id=45904494)）。

**迁移判断**：Space Pro 的 SM8850P（Adreno 840）、官方拓展坞 DP/HDMI/全功能 USB-C、低延迟光纤分体架构与 40 PPD Micro-OLED，是比 Pico 4 Ultra 更强的 PCVR 终端；ALVR/WiVRn 的 Pico 客户端是通用 Android/OpenXR APK，理论上可装到 OS 6，但兼容表尚未列入 B3110（设备 2026-12-02 才发布），必须实测：PICO OpenXR runtime 的扩展交集、编码器选择（H.264/HEVC/AV1）、16 KB 原生库对齐、眼/手/面追踪与注视点、网络（本仓已记录 5 GHz 非 DFS 信道 149 规避 AWDL 60 秒微卡顿等经验，见 [PITFALLS_AND_HARDWARE_BUGS.md](../../PITFALLS_AND_HARDWARE_BUGS.md)）。`spacepro gaming install alvr|wivrn` 已能自动匹配 GitHub release 资产并校验，下一步是加「设备实测矩阵」与上游 issue/PR。

### 6. Java 版 Minecraft 与 QEMU：重型 Android 移植在 XR 上的商业化样本

- **PojavLauncher → Amethyst**：[PojavLauncherTeam/PojavLauncher](https://github.com/PojavLauncherTeam/PojavLauncher)（LGPLv3，9,561 stars，2025-09-23 最后推送）是 Android/iOS 上的 Minecraft Java 版启动器，基于 Boardwalk；仓库自述「Succeeded by [AngelAuraMC/Amethyst-Android](https://github.com/AngelAuraMC/Amethyst-Android)」，后者 2,474 stars、LGPLv3、2026-11-24 仍活跃。
- **QuestCraft**（[QuestCraftPlusPlus/QuestCraft](https://github.com/QuestCraftPlusPlus/QuestCraft)，947 stars，最新 release 6.0.0「The Even Bigger One」2025-05-31，仓库 2025-08 后未更新但 SideQuest 分发仍在）：利用 Vivecraft + Pojlib 把 Minecraft Java 版做成 Quest 原生 Roomscale VR，**支持 Quest 2/3 原生与 Pico Neo 3/4/4U 及其他头显**，全多人、支持 1.19.2/1.20.1/1.21.1 等版本、内置启动器（版本切换、模组/整合包/资源包下载的 Mod Manager、日志查看器）；渲染器是与 PojavLauncherTeam 合作的「Light Thin Wrapper」；团队靠 [Patreon](https://patreon.com/QuestCraftXR) 维持（README 称 3 主力 + 11 第三方开发者）；安装要求合法拥有 Minecraft Java 版、首次需联网下载约 10 分钟文件；README 特别警告 `questcraft.net` 非团队所有、可能投毒，官方站为 [questcraft.org](https://questcraft.org/)。SideQuest 上 404 万下载是整个 homebrew 目录的流量之王。
- **Anjin Virtual Computer**（[SimonJGillespie/AnjinVirtualComputer](https://github.com/SimonJGillespie/AnjinVirtualComputer)，37 stars）：Unity + QEMU 在 Quest 里跑 Windows XP/Linux 的虚拟计算机，支持 MR/VR、实验性 3D 加速、网络、虚拟键鼠、VM 可与桌面 QEMU 互换、AR 版多显示器模式；2025-12-09 同日发布 Quest3 7.2.0 Qemu 版与 **GalaxyXR 1.0 版**（[releases](https://github.com/SimonJGillespie/AnjinVirtualComputer/releases)），HN 2025-12-10 有「First PC Emulator Launched for Galaxy XR」讨论（[HN item 46216775](https://news.ycombinator.com/item?id=46216775)，8 points / 10 comments，链接指向 Anjin 的 GalaxyXR 1.0 release）。HN 上还有 2026-07-25「Native Kubuntu and Steam on Galaxy XR (KWin VR and Monado)」帖（[HN 聚合](https://hn.algolia.com/api/v1/search?query=Galaxy%20XR)，链接 old.reddit.com/r/Galaxy_XR/comments/1v587tn），说明 Linux-on-XR 已从 QEMU 虚拟机走向原生容器/合成器路线。

**迁移判断**：SM8850P + 16 GB LPDDR5X 的 CPU/GPU 远超 Quest 2/3 时代芯片，QuestCraft 在 Pico 4 上已可行，Space Pro 有望显著提升渲染距离与帧率；但 Android 16 与 16 KB 页大小要求（本仓 `spatial-lint` 已含 16KB 规则，见 [pico-official-dev.md](pico-official-dev.md)）可能影响 Pojlib/Amethyst 的原生库与 LWJGL 包装层，需优先验证。这是「一个移植品类 = 一个比赛爆款 + 一个社区流量入口」的典型，且与本仓已有的 Termux/proot、GameNative 端侧容器路线（[COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md](../../COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) 第 1、2 节）互补。

### 7. Android XR / Galaxy XR：最新的参照系与「开放度」预期

- **官方定位与生态**：Google 2025-10-22 发布 [Galaxy XR 博客](https://blog.google/products/android/samsung-galaxy-xr/)（作者 Shahram Izadi）：Galaxy XR 是首款 Android XR 头显，售价 **$1,799 或 $149/月**，首发美国与韩国（Samsung.com 与 Samsung Experience Store，纽约/加州有 Google Store 演示）；Explorer Pack（至 2025-12-31）含 12 个月 Google AI Pro/YouTube Premium/Google Play Pass 等。首发体验包括 Gemini 语音/视觉、可缩放无限空间工作台、手眼语音交互；Google 自研 XR 应用 Maps、Photos、YouTube、Google TV、Chrome、Meet；**Google Play 可访问数百万手机/平板应用**；流媒体伙伴 Crunchyroll、HBO Max、Peacock；游戏/体验来自 Mirrorscape、Owlchemy Labs、Resolution Games、Adobe（Project Pulsar）、Calm、Fox Sports、MLB、TopHatch Concepts 等 50+ 新 XR 体验；支持键鼠配对与 PC 链接；官方强调「built on open standards with support for tools like OpenXR, WebXR, and Unity」。
- **社区预期与质疑**：HN 首发帖（[item 45671871](https://news.ycombinator.com/item?id=45671871)，184 points / 218 comments）中，开发者 wlesieutre 的判断极具迁移参考价值（2026-12-04 经 HN Algolia 原文核对，引语按原文补全）：「the Oculus Quest ecosystem being Android based with similar hardware, so it should be pretty easy for an ecosystem of appropriately designed software to get ported over」；同时大量评论质疑 $1,800 定价、Google 弃坑史与长期支持（有用户以 Gear VR 2020 停服为例）。2026-09-21 一条 Android XR 讨论评论直接问：「would the bootloader be unlockable? Would the user have at least `adb shell` access without workarounds like wireless debugging? Can we finally deny apps the internet permission…」（[HN item 49789644](https://news.ycombinator.com/item?id=49789644)）——**开放调试与权限控制是 XR 开发者社区的核心诉求**，PICO 目前对普通开发者开放 adb/无线调试的姿态是相对优势，应在对外内容中明确传达。
- **平台演进**：Android XR SDK 在 2026 年仍快速迭代（Developer Preview 4，见 [Android Developers Blog](https://developer.android.google.cn/blog/posts/updates-to-the-android-xr-sdk-introducing-developer-preview-4)，API 地图分析见本仓 [github-xr-repos.md](github-xr-repos.md) 第 3.2 节）；2026-10-28 Google 发布首款有线 Android XR 眼镜 XREAL Aura（[Google 博客](https://blog.google/products-and-platforms/platforms/android/xreal-aura/)，HN 109 points）。
- **对 PICO 的战略含义**：Galaxy XR 的 homebrew 爆发证明「Android 底座 + OpenXR」的头显在发售后一年内就会长出 root/补丁/串流/模拟器/索引站全套生态；PICO Space Pro 2026-12-02 才发布、中文区商店刚盘点出 395 个主商品（[OS6_APP_EXPLORATIONS.md](../../OS6_APP_EXPLORATIONS.md)），英文/全球 homebrew 目录几乎空白。谁先做出「PICO 版 GalaxyXR-Forge + SideQuest 式目录 + 一键工具链」，谁就占据社区基础设施位。

### 8. 变现与社区运营模式盘点

从上述项目可提炼出六种被验证的模式（均有来源，不做收益承诺）：

1. **免费工具 + 付费调参/高级版**：Lightning Launcher 免费（SideQuest 17 万+ 下载、GitHub 自称 70 万+），同作者的 Quest Game Tuner 在 itch.io 付费（[仓库](https://github.com/threethan/Quest-Game-Tuner) 仅作更新/issue、不含源码），功能是逐应用自动/手动调整水平垂直分辨率、FPS 目标、注视点等级、CPU/GPU 档位、镜头校正、录屏参数、OVR Metrics 开关、广告拦截、闲置关机，并宣称端侧「AI」自动调优；Lightning Launcher 内为其留了集成入口。
2. **重移植项目 Patreon/赞助**：QuestCraft 用 Patreon 支撑 3+11 人团队（[Patreon](https://patreon.com/QuestCraftXR)）；ALVR 用 [Open Source Collective](https://opencollective.com/alvr)；WiVRn 靠发行版打包与社区。
3. **平台/目录本身的生态化**：SideQuest 母公司组织下已有开源桌面端、API/CDN、CreatorSDK 文档站（现址 [altvr.app/docs](https://altvr.app/docs)，页面标题「SideQuest Creator SDK Documentation · AltspaceVR Creator docs」；原引用的 [altvr.com/docs](https://altvr.com/docs) 2026-12-04 核查已 301 跳转 microsoft.com、内容未能核实，仓库 homepage 字段仍指向旧域名）（GitHub [`SideQuestVR/CreatorSDK`](https://github.com/SideQuestVR/CreatorSDK)，2026-12-03 推送，文档源在仓库 `Docs/`）、社交 VR 平台 Banter 与 Altspace 相关仓库、`Greenfield.Content.*` 内容下载/AI 模型/Avatar 资产仓库（[SideQuestVR org](https://github.com/orgs/SideQuestVR/repositories)）——从「装 APK 的工具」走向「创作者 SDK + UGC 内容平台」。
4. **内容包/环境品类的流量**：SideQuest 搜索「custom home」返回 936 条，头部 Custom Home 环境下载量：Minecraft Village 441,279、FNAF 1 Office 262,891、Galaxy 72,281、Mountain Home 41,914、Firelink Shrine 27,258、Silent Hill 2 场景 25,542/19,793（SideQuest API 2026-12-04 复核；第二值原记 19,391 与 API 现值不符，已按条目 app/5114 更正为 19,793）。这些本质是「可设为 Home 的空间环境」内容，制作成本低于完整游戏，传播靠 IP 情怀。
5. **经典游戏端口的免费/开源分发 + 原作所有权门槛**：QuestZDoom 46.7 万下载、Doom3Quest/PicoZDoom/RazeXR/Lambda1VR 在 Pico 上各有数千至万余下载；SideQuest 2026 的 Steam 端口流把「自动传输端口文件 + 校验原作所有权 + 头显内购买跳转」做成闭环。
6. **官方商店付费 + 比赛/扶持**：PICO 中国区商店已有 ¥24.90 的《高空冒险》（过山车）、¥59.90 的 VR 单词斩、AnExplorer 专业版 ¥99.90 等付费工具/游戏（[OS6_APP_EXPLORATIONS.md](../../OS6_APP_EXPLORATIONS.md)）；PICO Space Program 2026 截止 2026-12-19，规则允许同一团队多作品、按技术栈分赛道（[pico-contests.md](pico-contests.md) 已一手核验规则 PDF 与奖金主体）。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| Road to VR：The Best Way to Sideload Games on Quest Just Got Better | https://roadtovr.com/the-best-way-to-sideload-games-on-quest-just-got-better/ | 2026-10-13 | SideQuest 新流程：Meta 账号+蓝牙启用无线 ADB、纯头显 APK→Package Installer、应用进主库、Steam 端口；SideQuest 2019 年创立 |
| MetaverseWatcher：SideQuest Drops Developer Mode and USB From Quest Setup | https://www.metaversewatcher.io/sidequest-no-developer-mode-usb-quest-in-headset-install-steam-ports-october-13/ | 2026-10-13（页面另显示 2026-10-21） | 新流程细节、450 万注册账号（转述 Shane 2026-09-08 Reddit）、207Hz 实验、Game Optimizer 授权限制、来源链接清单 |
| Kintezia：SideQuest Autonomous VR — No PC | https://kintezia.com/en/work/sidequest-autonomous-vr-no-pc | 2026-10-07 | 头显内安装演示摘要；2024 年 WebUSB/WebADB（转述 UploadVR）；Steam QR 登录；Doom3/Half-Life/Quake/Tomb Raider 端口与 demo |
| SideQuest 官方 X 公告 | https://x.com/SideQuestVR/status/2107546362409857403 | 2026-10-06 | 新安装流程官方公告原帖 |
| SideQuest 公开 API：Lightning Launcher 条目 | https://api.sidequestvr.com/v2/apps/21783 | 2026-12-04 查询 | 包名 com.threethan.launcher、v10.0.1、下载 172,083、supports_pico/magic_leap=true、完整描述与时间戳 |
| SideQuest API 搜索（launcher/minecraft/alvr/pico/custom home 等 10 组查询） | https://api.sidequestvr.com/v2/search?query=launcher | 2026-12-04 查询 | 头部 homebrew 条目下载量与 supports_pico 标志（QuestCraft 4,046,346 等） |
| SideQuest 桌面端开源仓库 | https://github.com/SideQuestVR/SideQuest | 2026-10-26 推送 | Electron+Angular 桌面应用构建方式，424 stars |
| Lightning Launcher 仓库 | https://github.com/threethan/LightningLauncher | 2026-08-10 推送 | 功能清单、Shortcut Settings 绕行、700K+ 下载自称、相关项目谱系、GPLv3 |
| Quest Game Tuner 仓库 | https://github.com/threethan/Quest-Game-Tuner | 当日访问 | 付费调参工具功能：逐应用分辨率/帧率/注视点/CPU-GPU、录屏、OVR Metrics、广告拦截 |
| Lightning Browser | https://github.com/threethan/LightningBrowser | 2025-10-27 推送 | GeckoView 内核 Android TV/VR 浏览器，MIT，网站原生 App 化 |
| QuestPatcher 仓库 | https://github.com/Lauriethefish/QuestPatcher | 最近代码推送 2026-01-07；issue 活动至 2026-12；release 2.10.0 为 2024-08-14（2026-12-04 复核，原表「2026-11-25 活动」未证实） | il2cpp Unity Quest 应用 GUI 模组安装器；QuestLoader/Scotland2；C# 含 AXML/Zip/Core 项目；zlib；README 链 nightly |
| QMOD 格式规范 v1.1.0 | https://github.com/Lauriethefish/QuestPatcher.QMod/blob/main/SPECIFICATION.md | 当日访问 | QMOD=ZIP+mod.json schema，modFiles/lateModFiles/libraryFiles/fileCopies |
| Scotland2 mod loader | https://github.com/sc2ad/Scotland2 | 2026-11-29 推送 | Quest/Android Beat Saber modloader，MIT，仍维护 |
| Oculess | https://github.com/basti564/Oculess | 2025-09-23 推送 | Device Owner 移除 Quest 账号/遥测、后台音频，1,881 stars |
| DreamGrid | https://github.com/basti564/DreamGrid | 2025-07-13 推送 | 支持 Quest/Pico VR/HTC Vive 的第三方启动器，GPLv3 |
| scrcpy | https://github.com/Genymobile/scrcpy | 2026-12-03 推送 | Android 显示控制事实标准，156,481 stars，Apache-2.0 |
| Meta 官方 ADB 文档 | https://developers.meta.com/horizon/documentation/unity/ts-adb/ | 页面标注 2024-07-11 | Quest 开发者模式、USB 授权、adb tcpip 5555 无线流程、adb install 与云备份警告 |
| Android 官方 ADB 文档 | https://developer.android.com/tools/adb | 2026-12-04 访问 | Android 11+ 无线调试 `adb pair`/配对码、一次配对持久化、同网自动连接 |
| ALVR 仓库 | https://github.com/alvr-org/ALVR | 2026-12-01 推送（2026-12-04 复核） | 兼容表含 Quest 全系、Pico Neo 3/4/4 Ultra、Vision Pro；Steam 服务端 app/3312710；8,156 stars |
| WiVRn 仓库 | https://github.com/WiVRn/WiVRn | 2026-12-03 推送 | Linux FOSS OpenXR 串流；支持 Pico Neo3/4 与 Galaxy XR；端口 5353/9757；GPLv3 |
| QuestCraft 仓库 | https://github.com/QuestCraftPlusPlus/QuestCraft | release 6.0.0 2025-05-31 | MC Java 独立 VR 移植；支持 Pico Neo3/4/4U；Vivecraft+Pojlib；内置 Mod Manager；Patreon |
| PojavLauncher | https://github.com/PojavLauncherTeam/PojavLauncher | 2025-09-23 推送 | Android/iOS MC Java 启动器，9,561 stars，LGPLv3；已由 Amethyst 接续 |
| Amethyst-Android | https://github.com/AngelAuraMC/Amethyst-Android | 2026-11-24 推送 | PojavLauncher 继任者，2,474 stars，LGPLv3，活跃 |
| Anjin Virtual Computer | https://github.com/SimonJGillespie/AnjinVirtualComputer | GalaxyXR release 2025-12-09 | Unity+QEMU 在 Quest/Galaxy XR 跑 Windows/Linux；MR/VR、网络、多显示器 |
| Google 博客：Galaxy XR 发布 | https://blog.google/products/android/samsung-galaxy-xr/ | 2025-10-22 | $1,799、美韩首发、Google 应用与 Play 百万安卓应用、50+ XR 体验、OpenXR/WebXR/Unity |
| HN 讨论：Galaxy XR 发布 | https://news.ycombinator.com/item?id=45671871 | 2025-10-22 | 184 points/218 评论；Android 同构利于生态、定价与 Google 弃坑担忧 |
| HN 评论：Android XR 开放度提问 | https://news.ycombinator.com/item?id=49789644 | 2026-09-21 | 社区追问 bootloader 解锁、adb shell、联网权限控制 |
| Google 博客：XREAL Aura Android XR 眼镜 | https://blog.google/products-and-platforms/platforms/android/xreal-aura/ | 2026-10-28 | 首款有线 Android XR 眼镜，HN 109 points |
| GalaxyXR-Forge 社区索引 | https://github.com/AngelDark92/GalaxyXR-Forge | 索引 curated 2026-11-21 | 71 个仓库 9 组：root/KernelSU、模块、面眼桥、PCVR 驱动、补丁端口、模拟器 |
| XR Porting Hub（Quest/PICO APK→Galaxy XR 补丁） | https://github.com/AngelDark92/xr-porting-hub | 2026-11-17 推送/release v2.10.0（2026-12-04 复核，原记 11-30 有误） | Morphe 1.30.0+ 补丁源；Steam Link VR 2.0.20–2.0.24 精确 build/4XVR 2.0.22；DownQ 工作流；Shizuku/root 三档控制器修复；README 细节逐条核对一致 |
| Morphe 官网 | https://morphe.software | 2026-12-04 访问 | 开源 Android APK 补丁器；Manager 2.10.2 / Desktop 2.6.3（Java 21+）；社区补丁包站 |
| PICO Space Pro VRCFT 兼容补丁 | https://github.com/George-Bai-VDS/pico-space-pro-vrcft | 2026-12-02 创建 | Space Pro + PICO Connect VRCFT Compatibility Mode + VRCFT 5.1.1 实测；ZIP 模块安装 |
| PicoStreamingAssistantFTUDP | https://github.com/regzo2/PicoStreamingAssistantFTUDP | 2026-05-05 推送 | Pico 4 Pro/Enterprise 面追 UDP 接入 VRCFaceTracking；PICO Connect/Streaming Assistant |
| PICO Space Program 2026 官网 | https://spaceprogram-cn.picoxr.com/ | 2026-12 调研 | 中国区开发者大赛；提交截止 2026-12-19 09:00 UTC+8（规则 PDF 见下） |
| PICO Space Program 规则 PDF | https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf | 2026 赛季；2026-12-04 下载 8 页全文与奖项表核验 | 截止 2026-12-19 09:00 UTC+8；多作品可投、按主技术栈分三赛道（Android Spatial SDK / Unity Spatial 插件 / 沉浸内容 OpenXR）；须关联 GitHub 仓库+Commit ID；奖金表 60,000×2、20,000×4、10,000×10 元加 Swan 设备；PDF 全文未出现 XR Bootcamp（XR Bootcamp GmbH 是海外 Devpost「Build with AI」赛区的唯一赞助商/管理员，属另一赛事主体，见 pico-contests.md） |
| Android XR SDK Developer Preview 4 博客 | https://developer.android.google.cn/blog/posts/updates-to-the-android-xr-sdk-introducing-developer-preview-4 | 2026-05-19（2026-12-04 核对页面日期） | DP4 发布、SceneCore/Compose for XR 走向 Beta；与 PICO Spatial SDK 的 API 对标见 github-xr-repos.md |
| 本仓：无线与网络（Android 16 无线调试实测） | ../../WIRELESS_AND_NETWORKING.md | 2026-12-04 文档（行号引用已复核） | TLS+mDNS 动态端口、隐藏设置 Intent、adb pair、`service.adb.tls.port`；scrcpy `--no-audio` 见约第 324 行 |
| 本仓：工具链与工作流 | ../../TOOLCHAIN_AND_WORKFLOWS.md | 2026-12-04 文档（第 90–96 行已复核） | 免插线配对路径、scrcpy `--no-audio` 与相机采集约 29 fps/倒置翻转参数 |
| 本仓：OS6 商店应用盘点 | ../../OS6_APP_EXPLORATIONS.md | 2026-12-04 核对（395 商品与三个定价已复核） | 395 个商店商品、AnExplorer 专业版 ¥99.90/高空冒险 ¥24.90/VR 单词斩 ¥59.90、UVC 快传开源 |
| 本仓：PICO 比赛调研 | pico-contests.md（同目录） | 2026-12-04 | Space Program 规则核验、往届获奖谱系、参赛组合策略；海外 Devpost 赛区与 XR Bootcamp 主体见该文 |
| 本仓：GitHub XR 仓库调研 | github-xr-repos.md（同目录） | 2026-12-04 | Android XR 样例与 PICO runtime/SDK 差异、ALVR/WiVRn 目录定位 |

---

## 可落地的点子（按价值排序）

### 1. `spacepro hub`：PICO Space Pro 社区目录 + 一键安装/更新器（SideQuest 内核产品化）　【 effort: M 】

**做法**：把 `internal/gaming/gaming.go` 里已验证的 recipe 注册表（ID、Repo、AssetPattern 正则、Notes、`--dry-run`、SHA-256 校验）抽象为通用 catalog manifest（建议 `hub/catalog.json` 或独立 `pico-homebrew-catalog` 仓库 + GitHub Pages/轻量 API）。每条目字段对齐 SideQuest API 的可用部分：`id/name/package/repo/license/category/tags/screenshots/asset_pattern/sha256/min_os/tested_devices{ B3110: {os,status,notes} }/install_hint/post_install`。CLI 新增 `spacepro hub search <q>`、`hub install <id>`（复用 `internal/wireless` 配对/连接与 `internal/adb` 安装，自动选 USB/无线）、`hub update`、`hub list`、`hub submit`（生成 PR 模板）。首批收录本报告已核实的 15–20 个目标：alvr、wivrn、artemis、moonlight-xr、scrcpy 配套、Lightning Launcher（对照实验）、DreamGrid、QuestCraft/Amethyst 方案、Anjin、EasyUVCStreamer、pico-space-pro-vrcft 模块、以及我们自己的 GazeDrop/HoloVoice/NetSight/Neon Coaster。提供 `spacepro hub doctor` 输出「开发者选项/无线调试/配对/授权/存储」五步状态。

**所需能力**：Go CLI 开发（仓内已有 cobra 风格命令与安装器模式）、ADB 协议细节（已有）、GitHub Releases API 与资产校验（已有）、一份社区评审流程；不需要后端即可用 Git 仓库 + raw JSON 起步，后续再做目录站。

**为什么排第一**：这是所有其他点子的分发底座，且本仓已完成 60% 的工程；SideQuest 用六年证明目录+连接是生态护城河，而 PICO 侧尚无同类基础设施。参赛口径需按 2026 规则 PDF 修正：中国区只设 Android Spatial / Unity Spatial / 沉浸内容（OpenXR）三个 SDK 赛道，**没有独立的「开发者工具」赛道**，`spacepro hub` 这类纯 CLI/目录工具不能直接按现有作品形态提交，需包装为 Spatial/OpenXR 应用或向官方答疑确认（见文末待验证 11）；往届 PICO 赛事获奖类型确含开发者工具/组件库（2023 届 Witgetron 等，见 [pico-contests.md](pico-contests.md)），可作为叙事与开源加分依据。

### 2. SpaceLauncher：Space Pro 第三方空间启动器（Lightning Launcher 路线）　【 effort: M 】

**做法**：第一版做成 Full Space 面板 App（Kotlin + PICO Spatial Compose 或 Android 原生 Compose 窗口）：枚举全部已安装包（含侧载），按 VR/2D/Web/USB 分组，支持搜索、星标、隐藏、重命名、自定义图标；维护一个 `PicoMetadata` 横幅/图标仓库（可先从 PICO 商店页面与各项目 GitHub 图标人工整理，遵守各资源许可）；「Add Website」用 GeckoView（参考 LightningBrowser MIT）或系统 Custom Tab 把 Persona/OpenLark Web 客户端、文档站做成空间窗口；可选 UsageStats 时长。第二版验证 `CATEGORY_HOME` 默认桌面与 Dock 快捷方式绕行；集成 `spacepro tune` 逐应用调参（见点子 3）。

**所需能力**：Android/Kotlin、PICO Spatial SDK 6.3.x（仓内 `examples/spatial-compose-kotlin` 已有路线）、真机 UI 走查；GPLv3 的 LightningLauncher 只能参考交互或 fork 后开源同许可，不能拷代码进闭源。

**变现/曝光**：免费版进 `spacepro hub` 与 GitHub；打磨后投 PICO 商店（工具类）并参加 Space Program；高级调参/云分组备份可做付费 Pro（Quest Game Tuner 模式）。

### 3. PMOD 模组/兼容补丁格式 + `spacepro mod`（QuestPatcher × Morphe 合体）　【 effort: L 】

**做法**：定义 `spacemod`（PMOD）包：ZIP + `mod.json`（schema：目标包名+精确 versionCode 白名单、补丁动作列表、原生库、文件拷贝、权限、回滚信息、作者/许可），CLI 提供 `spacepro mod list/apply/rollback`；补丁引擎优先调用 apktool/aapt2 或内置 AXML 处理（QuestPatcher 的 `QuestPatcher.Axml` 思路可参考其实现但注意其 zlib 许可），补丁后用 apksigner 重签并经 adb 安装。第一个补丁源只做**兼容性**而非破解：① 让 ALVR/WiVRn/Amethyst 在 OS 6 上的已知问题（16KB 对齐、权限、控制器映射、平台检查）以补丁/配置形式一键应用；② 建立 `pico-porting-hub` 仓库，模仿 xr-porting-hub 的「精确 build 锁定 + 适配笔记 + 三档权限（普通/Shizuku/root）」结构，把 Quest 开源应用与 Android XR 样例向 Space Pro 适配。所有补丁默认关闭任何授权绕过/付费校验。

**所需能力**：Android APK 结构、AXML/重签名、il2cpp 基础（若做游戏模组）、OpenXR 扩展知识、真机回归；法律上只处理开源/自有/获授权内容。

**价值**：这是 Galaxy XR 社区正在验证、PICO 侧尚空白的基础设施；做成后可吸引全球移植者把补丁源挂到我们的 hub，形成网络效应。比赛叙事上，2026 中国区规则无独立开发者工具赛道，但评分表明确「开源、可被其他开发者二次开发会有额外加分」，PMOD/补丁工具更适合作为参赛 Spatial/沉浸作品的底层开源组件，或随工具链以配套形态提交（资格待官方确认，见待验证 11）。

### 4. SpaceCraft：Amethyst + Vivecraft on Space Pro 一键方案　【 effort: M 】

**做法**：在 `internal/gaming/gaming.go` 增加 `spacecraft` recipe 与一份实测指南：安装 Amethyst-Android（LGPLv3，注意许可与署名）或 QuestCraft 对应 APK（其已支持 Pico 4，可先直接装到 Space Pro 对照），配置 Vivecraft  VR 模式、控制器键位（PICO 手柄/眼手交互）、渲染分辨率 80% 起步、渲染距离 4–6（QuestCraft 官方建议），验证 Android 16/16KB 原生库与 SM8850P 帧率；提供 `spacepro gaming install spacecraft --dry-run` 与日志收集（复用 QuestCraft 的 mclo.gs 式日志思路，本地打包后由用户决定是否上传）。产出 3 分钟实测视频与性能数据（`spacepro perf trace`）。

**所需能力**：Android 原生库兼容性调试、Minecraft Java 启动链（Pojlib/Boardwalk）知识、OpenXR 控制器映射、性能 profiling。

**价值**：QuestCraft 在 SideQuest 404 万下载证明品类流量；Space Pro 性能红利 + 比赛游戏/体验赛道 + 社区病毒传播，是「我们不做游戏也能拿到游戏社区流量」的捷径。注意只分发启动器/指南，不附带 Minecraft 游戏数据（必须用户自有正版，与 QuestCraft 一致）。

### 5. `spacepro stream`：统一串流控制台 + 上游设备支持贡献　【 effort: S–M 】

**做法**：新增 `spacepro stream` 子命令：自动探测已装的 alvr/wivrn/artemis/moonlight-xr/PICO Connect，做网络预检（同网段、5 GHz、信道、mDNS 5353、9757 端口、防火墙），一键安装/启动/抓日志；把本仓已有的 macOS Apollo/Artemis、BetterDisplay 虚拟屏、信道 149、audio-guard 等经验串成向导。同步行动：在 B3110 上实测 ALVR 与 WiVRn 客户端，向两个上游提交 Pico Space Pro 设备 profile/兼容报告（WiVRn 的「Other Android VR ?」与 ALVR 兼容表都需要新设备条目）；把 [pico-space-pro-vrcft](https://github.com/George-Bai-VDS/pico-space-pro-vrcft) 的安装打包进 `spacepro stream vrcft`（引导开启 PICO Connect 的 VRCFT Compatibility Mode）。

**所需能力**：网络/串流协议、OpenXR、真机测试；工作量主要在实测与上游沟通。

**价值**：串流是头显最高频刚需之一，且上游贡献带来社区声誉与反向链接；与 NetSight 的局域网发现、GazeDrop 的同网节点雷达可共享 mDNS 层。

### 6. 「免电脑上手」落地页与配对向导（SideQuest 纯头显路径的 PICO 版）　【 effort: S 】

**做法**：做一个公开落地页（可放在仓库 GitHub Pages 或 `docs/` 下静态页，后续任务再建文件）：二维码 + 三步图文（PICO 浏览器打开链接下载 `spacepro`/hub APK → 系统文件 App 找到 Downloads → 用 Package Installer 安装并允许）；Mac/PC 侧提供 `curl ... | sh` 式 bootstrap（复用 `spacepro wireless bootstrap`），交互式提示输入配对码与端口，自动完成 `adb pair/connect`。文档中明确 Android 16「安装未知应用」按应用授权的路径与 PICO 设置入口（本仓已有 Intent 探测脚本，可做成 `spacepro wireless pair --guided`）。

**所需能力**：静态页/二维码、CLI 交互、真机截图（可用 ego-qa/无头浏览器做页面验收）。

**价值**：把新用户从「听说过 PICO」到「装上我们的工具链」的漏斗压缩到 5 分钟；这是 SideQuest 2026 改版最值得抄的体验层。

### 7. PICO Homebrew Index：社区仓库/工具索引站（GalaxyXR-Forge 的 PICO 版）　【 effort: S 】

**做法**：以本报告与 `github-xr-repos.md` 为种子，维护一个 `PicoSpacePro-Forge` 式索引（Markdown 仓库或 `spacepro hub index` 数据源），分「连接/调试、启动器、模组/补丁、串流、模拟器/Java、面眼追踪、媒体/播放器、游戏/内容、AI/Agent、比赛/官方资源」十组，每条标注 stars、最近推送、许可、是否在 B3110 实测、证据链接；持续用 `gh search` 与 SideQuest API `supports_pico` 字段更新。

**所需能力**：调研与维护流程、GitHub API；可由 workflow 定时生成。

**价值**：SEO 与社区入口效应（GalaxyXR-Forge 一个月内成为 Galaxy XR 社区事实导航）；同时为点子 1 的 catalog 供数据。

### 8. 空间 Home 环境包 + 比赛作品矩阵　【 effort: S–M 】

**做法**：把 Neon Coaster 增加「Home/吸引模式」（可在 Full Space 中作为常驻空间场景启动，提供低强度坐姿循环与一键退出），或做一个「Kiroshi 赛博空间」环境包作为 GazeDrop/NetSight 的品牌载体；按 Space Program 赛道要求准备 2 主攻 + 1 梯队（与 [pico-contests.md](pico-contests.md) 策略一致），所有作品 README 顶部加一键复现与 `spacepro doctor`/perf 实测结果。参考 Custom Home 品类的传播规律：强视觉记忆点 + 可截图/录屏 + 短体验。

**所需能力**：现有 Neon Coaster WebXR/Three.js 工程、PICO WebXR（Chromium M138）或 Spatial SDK、UI/UX 多轮评审。

**价值**：比赛截止 2026-12-19 临近，时间窗口确定；Home 环境类内容在 Quest 上被验证有巨大下载量，PICO 商店该品类供给少（[OS6_APP_EXPLORATIONS.md](../../OS6_APP_EXPLORATIONS.md) 仅见《高空冒险》等少量）。

### 9. scrcpy 驱动的多项目 UI/UX 评审与演示流水线　【 effort: S 】

**做法**：在 `spacepro cast` 基础上加 `spacepro qa mirror --app <pkg> --mode screen|camera`、自动截图矩阵（多分辨率/明暗/眼动焦点）、录屏与 `--no-audio` 安全默认；为 GazeDrop/HoloVoice/NetSight/Persona 客户端建立「每次发版自动出 20 张评审图 + 交互路径录屏」的流程，配合多 Agent 做 UIUX/交互逻辑 Review（呼应用户「各种软件都要做好多角度 Review」的要求）；比赛提交视频直接用该流水线产出。

**所需能力**：已有 cast 实现、scrcpy、截图/录屏编码、评审 checklist。

---

## 对现有项目的启示

- **pico-space-pro-kit CLI**：最大的启示是把「gaming recipe」升级为「hub catalog」——现有 `internal/gaming` 的资产正则 + SHA 校验 + dry-run 是目录安装器的内核，应新增 `internal/hub` 与 `spacepro hub` 命令组，并把 `internal/wireless` 的配对能力做成 `hub install` 的透明前置。其次，SideQuest 的演进说明 CLI 之外需要「头显内安装路径」（浏览器下载 APK → Package Installer）与落地页引导；`spacepro wireless pair --guided` 应把配对码流程做成零知识向导。QMOD/Morphe 提示新增 `spacepro mod` 与 PMOD 格式是中期护城河。所有新命令继续保持 `--dry-run`、红action 确认、脱敏日志（`internal/cli/redact.go` 已有）的既有纪律。
- **GazeDrop**：SideQuest 的「局域网/账号信任 + 自动传文件 + 安装闭环」与 GazeDrop 的 LAN 雷达 + 同意门禁是同一问题的两种解法。可增加「APK/胶囊投递后一键调起 PackageInstaller」的投递类型，把 GazeDrop 变成 hub 目录的**点对点分发通道**（同事/黑客松现场互传工具包）；其 X25519 + 4 符号 Cyber-Sigil 防 MITM 印记比 SideQuest 的账号体系更适合无账号的局域网场景，应在 README 中作为差异化卖点。NetSight 已探测 `_adb-tls-connect._tcp`，可进一步识别对端是否运行 ALVR/WiVRn/SideQuest 类服务并联动 `spacepro hub install`。
- **HoloVoice**：Quest 生态中后台音频/麦克风保活是高频坑（QuestAudioPatcher、Oculess device owner 路线），Android 16 幽灵进程限制本仓已有 `phantom-fix`；HoloVoice 应把「后台/摘下休眠后麦克风与字幕服务保活」作为专项验收，并把端侧 sherpa-onnx/SenseVoice 方案打包为 hub 一键安装条目；其无障碍/听障叙事可作为 Space Program 三个 SDK 赛道内的评分亮点（2026 规则 PDF 未设独立无障碍赛道；往届 SignEcho 等无障碍作品曾获奖，见 [pico-contests.md](pico-contests.md)）。Morphe/补丁思路也可用于处理不同 PICO 固件上的音频路由异常（scrcpy `--no-audio` 教训已在仓内）。
- **NetSight**：GalaxyXR-Forge 与 GalaxyXR-Driver 的「PC 驱动 + 头显伴侣 + 协议桥 + 适配笔记（diagnostics 目录记录 build 级验证）」结构，与 NetSight 的 `netdeck` 托管模式同构。建议为 NetSight 增加「XR 设备/串流服务发现」适配器（ALVR/WiVRn/PICO Connect/VRCFT UDP），并 adopt xr-porting-hub 的精确版本适配记录格式（每个协议/设备写清已验证 build 与未验证项），这与本仓「用当前证据验收、报告失败和未验证项」的规则一致。
- **Neon Coaster**：Quest Custom Home 与过山车品类的下载数据（Custom Home 头部 40 万+、PICO 国区《高空冒险》¥24.90）证明空间游乐/环境内容有真实付费与传播；应增加 Home/吸引模式、质量预设（参考 QuestCraft 的 80% 分辨率/渲染距离建议）与 90fps 实测门槛，并用 `spacepro qa` 流水线做多角度 UI/晕动症/坐姿验收；比赛窗口（12-19）前可提交 WebXR 版本（PICO Chromium M138 满足现代 WebXR 门槛，见 [github-xr-repos.md](github-xr-repos.md)）。
- **Persona / Buffin / OpenLark 客户端**：Lightning Launcher 的「网站即原生 App」（GeckoView + 光标 + 独立窗口）为这些客户端提供了轻量上头戴路径——优先把 Web 客户端用 WebSpatial/GeckoView 包成空间面板，而不是先重写原生；Lightning 的分组/搜索/多窗口交互可作为 Persona「Agent 工作台启动器」的 UX 参考。分发上，beta 期走 `spacepro hub` + 头显内 APK 安装绕开商店审核周期，正式版再投 PICO 商店。隐私红线不变：OpenLark 等本地/企业数据绝不进入任何外部目录 API、截图或补丁源；hub 元数据与截图只放公开功能信息。
- **空间小游戏矩阵**：Quest homebrew 长尾由「开源 WebXR 游戏（如 Moon Rider，SideQuest 134,243 下载、OPENSOURCE）+ 经典端口 + 内容包」构成。除 Neon Coaster 外，可快速评估把开源 WebXR 节奏/物理小游戏移植到 PICO WebXR 并以 hub + 比赛双轨分发；每个游戏都应提供「一键安装 + 实测帧率 + 提交视频」的标准包，复用 `spacepro gaming`/`cast`/`perf` 工具链。

---

## 待验证

1. **默认启动器替换**：PICO OS 6 是否允许第三方 App 声明 `CATEGORY_HOME` 成为默认桌面，或存在类似 Quest「Shortcut Settings 悬停 Dock」的绕行入口；直接安装 Lightning Launcher v10.0.1（`com.threethan.launcher`）在 B3110/OS 6.3.0 上验证枚举、启动、Dock 集成与崩溃情况。
2. **SideQuest 新流程的可复用性**：其蓝牙启用无线 ADB 的机制未公开（Road to VR/MetaverseWatcher 均未解释，Meta 无评论）；需确认它是否依赖 Meta 账号/Quest 专属服务，以及「伴侣 App 经 Device Owner/安全设置写 `adb_wifi_enabled`」在 PICO 上是否可行（本仓已有 shell UID 2000 写 secure settings 的记录，但普通 APK 权限路径不同）。
3. **ALVR/WiVRn on B3110**：最新 APK 在 PICO OS 6 的安装、OpenXR runtime 加载、扩展交集、编码格式/码率、16 KB 原生库对齐、眼/手/面追踪与注视点、无线延迟与帧率；ALVR 兼容表仅到 Pico 4 Ultra，WiVRn 对「Other Android VR」标未知。
4. **QuestCraft/Amethyst on Space Pro**：Android 16 下 Pojlib/LWJGL 包装层与原生库的 16KB 对齐、控制器/手柄映射、Vivecraft VR 渲染、SM8850P 实际帧率与内存；先装 QuestCraft 现有 Pico 构建还是 Amethyst 自行打包需对比。
5. **PMOD/补丁可行性**：PICO 商店商业应用的签名/完整性校验强度；重签 APK 后能否运行；PICO 是否有类似 Quest 的 il2cpp 注入面；Shizuku 在 PICO OS 6 的可用性；Device Owner（Oculess 路线）能否设置及副作用。
6. **调参接口**：Quest Game Tuner 式逐应用分辨率/帧率/注视点/CPU-GPU 档位在 PICO OS 6 上哪些可经 `settings put`/系统属性/ADB 写入（本仓已知 `service.adb.tls.port` 等属性，性能相关键待枚举），哪些需要 root 或厂商 SDK。
7. **头显内安装路径**：PICO OS 6 文件 App（`com.picoxr.files`）对 Downloads APK 的「Open With → Package Installer」支持、Android 16 「安装未知应用」授权流程、安装后是否直接出现在主库（本仓 APP_FUNCTIONS_CATALOG 已枚举文件 App 动作，但安装链路未实测）。
8. **SideQuest `supports_pico` 标志语义**：该字段是开发者自声明还是 SideQuest 实测；SideQuest 桌面端 2026 年是否仍支持 PICO 设备连接（API 标志显示大量 Pico 专用条目，但新流程文章只讲 Quest）。
9. **Galaxy XR 社区情报的可靠性**：GalaxyXR-Forge 所列 root CVE（CVE-2026-43284、CVE-2026-43499）、KernelSU 移植与 Morphe 补丁均为 2026 年 11 月新建的小仓库（个位数至二十余 stars），在借鉴其技术细节前应读原始 advisory/代码并交叉验证；Morphe 是否支持 Shizuku/免 root 本地补丁的具体机制官网未说明，需读其 GitHub。（2026-12-04 核查：71 仓库/9 分组/curated 2026-11-21、两个 CVE 与 AZJ2/AZF3 固件对应、全部被引仓库均真实存在且元数据与正文一致，xr-porting-hub README 的三档控制器权限与「不要混用 APK 补丁与 root 模块」原文可核；但两个 CVE 编号本身尚未对照原始 advisory 独立验证。）
10. **Reddit 一手社区声音缺失**：本环境对 `reddit.com/*.json`、RSS 与 WebFetch 均返回 403/429/无法抓取，Shane Harris AMA（r/OculusQuest `1waixxf`、`1wz966b`）与 r/QuestHomeBrew、r/PicoXR 的近期帖子未直接读取；后续可用 `ego-browser` 复用用户登录态或换网络环境补采，重点核实 450 万账号口径、无线系统技术细节与 PICO 用户的 homebrew 讨论。
11. **比赛资格（2026-12-04 已下载规则 PDF 8 页全文复核）**：中国区 Space Program 只设三条赛道——Android 空间应用（Android Spatial SDK/Kotlin）、Unity 空间应用（PICO Unity SDK 的 PICO Spatial 模式）、沉浸内容创作（PICO Unity/Unreal SDK 的 OpenXR/PICO XR 模式）；所有参赛项目须关联 GitHub 仓库并提交参赛版本 Commit ID（私有库可配只读 Deploy Key，不构成著作权转让、不强制开源），获奖者须以真实信息在 VibeLab 注册并发布作品。PDF 未设「开发者工具」或「无障碍」独立赛道，也未要求作品先上架 PICO 商店；因此纯侧载 CLI/hub/启动器/补丁器不能直接按 PDF 定义的四类作品形态提交，需包装为 Spatial/OpenXR 应用或以配套工具形态向官方答疑确认；「可提交不同作品、按所属赛道评审、提交数量不决定获奖」已被 PDF 明确允许。海外 Devpost「Build with AI」赛区由德国 XR Bootcamp GmbH 主办、截止 2027-02-01，是另一套法律主体与地区资格，与中国区 PDF 无关（详见 [pico-contests.md](pico-contests.md)）。提交前再核对官网截止前更新。
