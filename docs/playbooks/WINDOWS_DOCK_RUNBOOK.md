# Windows 笔记本经扩展坞连接 PICO 头显验收 Runbook（B9 / E4.4）

> 成稿日期：2026-12-04（CST）。版本：v1.0（现场执行版）。
> 对应任务：`docs/handoff/INTENT_GAPS_20261204.md` Q17；缺口编号 E4.4（状态 ❌ 未做，见 `docs/handoff/INTENT_GAPS_20261204.md` 总览表 E4 行与 Q40 硬件专场第 7 项）；矩阵行 B9（`docs/DOCK_AND_DISPLAY_GUIDE.md` §8.2）；接线 W1（同文档 §5.1）。
> 适用对象：Windows 10/11 笔记本经**官方 PICO 互联扩展坞（PICO Connect Dock）**的 DP / HDMI / USB-C 视频输入，在 PICO Space Pro（机型代号 B3110，PICO OS 6）头显中看到并操作 Windows 桌面。2026-12-04 已建档的 Windows 基线机是一台 RTX 4070 Ti 台式主机（证据目录 `~/Downloads/PICO-XR-QA-2026-12-04/Windows/`），本 Runbook 的命令对笔记本与该台式机同样适用；台式 B9 走「DP → 坞 DP IN」路线，笔记本按自身接口选 §2.1 的 L-DP/L-HDMI/L-C 路线。
> 证据标记：**【仓内】** 本仓库文档；**【QA】** 本机 2026-12-04 QA 证据文件（`~/Downloads/PICO-XR-QA-2026-12-04/Windows/`）；**【网页】** 公开网页（附 URL，2026-12-04 可访问）；**【待现场】** 本机无记录、必须在硬件窗口当场确认。
> 脱敏口径：本 Runbook 与产出摘要只记录显示能力字段（GPU、驱动、显示器型号、分辨率、刷新率、接口类型、固件/客户端版本），不记录计算机名、用户名、账号、IP、序列号、Wi-Fi 名称。`dxdiag` 原始 XML 含计算机名，只存本地受控证据目录，不入库、不外发。

---

## 1. 验收目标与判定边界

### 1.1 主目标（E4.4 / B9，路径 A 打通）

在一个 45–60 分钟硬件窗口内（时间窗安排见 `docs/handoff/INTENT_GAPS_20261204.md` Q40），完成：

1. Windows 源设备用视频线接到官方坞的一路视频输入（笔记本优先 HDMI 或支持 DP Alt 的 USB-C；有 DP 口优先 DP IN，即 B9 主路线）；
2. 按一次坞实体输入切换键切到对应档位，等待枚举重建稳定（本机已实测同类切换重建约 2–4 分钟，见 `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.2）；
3. Windows 侧用只读 PowerShell 命令与显示设置确认坞侧新显示器被枚举、可设置 3840×2160 与目标刷新率；
4. 戴上头显进入外部视频输入入口，**看到 Windows 桌面并能交互**（鼠标移动、窗口拖动、动态测试卡帧号连续），留存脱敏截图与命令输出。

截至 2026-12-04，该验收动作从未发生：Windows 的 DP 线虽已插入坞 DP IN，但未切换选用、无 Windows 枚举证据、无头显画面证据；审计时刻头显中观察到的是 Mac 的 HDMI 画面（**【QA】** `~/Downloads/PICO-XR-QA-2026-12-04/Windows/验收说明.md` 第 8、25 行；`/tmp/claude-takeover/gaps/E4-dock.md` E4.4 节）。

### 1.2 两条画面路径不要混淆（本 Runbook 只验路径 A）

| 路径 | 走向 | 是否编码/走网络 | 本 Runbook |
| --- | --- | --- | --- |
| **A. 坞外部视频输入**（DP/HDMI/USB-C 三路之一） | Windows 显卡输出 → 坞接收芯片 → 专用有线视频管线（系统暴露 `DP_IN0`/`DP_IN1` 通道）→ 头显 | 原生视频管线，不经 PICO 互联编码、不走局域网（社区实测口径，**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §0） | **验收对象** |
| **B. PICO 互联桌面虚拟屏** | Windows 桌面 → PICO Connect 编码 → USB/网络 → 头显 `RemoteDisplay` 图层 | 经 H.265/H.264 编码；最多 3 块 4K 虚拟屏 | 不在 B9 范围（对应矩阵 W4）；仅在 §7 排查表中区分 |

官方对坞三路输入的规格口径为**最高接收 4K 90 Hz 信号，支持 P3 广色域、10-bit 色深及 HDR10**（**【网页】** [PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro)；**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §1、§3.4）。坞的接口版本（DP 1.4/2.1、HDMI 版本）、供电功率与零售批次端口丝印截至 2026-12-04 官方未公布，**【待现场】** 以实物丝印、说明书与固件为准。

### 1.3 角色与权限边界

- **操作者本人（用户）**：接线、按坞实体键、在 Windows 设置中改投影/分辨率/刷新率/HDR、佩戴头显、执行截图。这些动作改变现场显示状态，按仓规不由 Agent 代做（**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §6 开头、§9 第 12 条）。
- **记录者（可由 Agent 担任）**：运行本 Runbook 的只读 PowerShell 命令、保存输出、计算哈希、填写摘要表与矩阵。
- 本 Runbook 列出的 PowerShell 诊断命令均为只读（`dxdiag /x` 与 `Get-FileHash`、`Out-File` 只写证据文件）；不包含安装软件、改注册表、写设备、`adb` 写操作。本任务编写过程中未运行 adb；§5 S8 的 adb 命令留给硬件窗口的记录者在现场执行。

---

## 2. 前置条件清单

### 2.1 硬件与接线（按笔记本接口三选一，台式 B9 用 D 路线）

| 路线 | Windows 侧接口 | 线缆 | 坞口（记录实际丝印） | 矩阵行 | 预期目标 |
| --- | --- | --- | --- | --- | --- |
| **L-DP**（首选） | 笔记本全尺寸/mini DisplayPort，或台式 RTX 4070 Ti 的 DP 口 | DP 线（优先 DP 1.4 及以上，记录长度/版本） | `DP IN` | B9 | 4K60 必达；争取 4K90/HDR |
| **L-HDMI** | 笔记本 HDMI 口（记录是 HDMI 2.0/2.1 还是 1.4 级） | HDMI 线（建议 2.0 及以上） | `HDMI IN` | B10 | 先验 4K60；若只列 4K25/30 属已知风险（见 §7 T4 与 §3 基线结论 1） |
| **L-C** | 笔记本全功能 USB-C / 雷雳口（须支持 DP Alt Mode，口旁有 DP/雷电标识或厂商规格确认） | 全功能 C-to-C 视频/数据线，或 USB-C→DP 视频转接器（须支持 DP Alt） | `USB-C IN` | B11 | 原生 4K60/90；该路径在 Mac 上尚未观察到原生 DP 枚举，Windows 为首次实测 |
| **D（历史基线机）** | RTX 4070 Ti 显卡 DP 口 | 现场已插的 DP 线（2026-12-04 状态） | `DP IN` | B9 | 同 L-DP |

接线通用要求（**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §2.2、§6 切换前检查、§9 第 2 条）：

1. 坞的 **PD 供电口**接 PD 充电器与线（送测机配 65 W 充电头；Space Pro 计算盒充电最高 100 W、标配 65 W 适配器，**【网页】** [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)；坞自身供电功率未公布，**【待现场】**）。
2. 坞到 PICO 计算盒的**专用连接线**插牢（接头形态以实物为准；计算盒与头显之间是固定不可插拔的 100 Gbps 聚合光纤，避免硬折）。
3. 视频线两端插牢；区分视频线/数据线/纯充电线——纯充电线不能传视频或数据。
4. 计算盒电量建议 >20% 或由坞 PD 持续供电；低电量时 Micro-OLED 可能静默降刷或出现 PWM 滚动条纹（**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §6 引 `docs/PITFALLS_AND_HARDWARE_BUGS.md` §3.4）。
5. 坞两侧进出风口勿遮挡，不要把坞或计算盒塞入密闭包内长时间满载。
6. 若同一窗口还要测路径 B（PICO 互联三虚拟屏），另备一根**USB 数据线**把 Windows 连到坞的 USB-C 数据侧；本 Runbook 的 B9 主验收不需要它。

### 2.2 软件与权限

- Windows 10 22H2 及以上或 Windows 11 64 位（PICO 互联桌面端的官方系统要求；路径 A 坞视频输入本身不依赖 PICO Connect，但记录系统版本仍是基线字段。**【网页】** [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)；**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §5.1）。
- 系统自带 Windows PowerShell 5.1 或已安装的 PowerShell 7（`pwsh`）；下列 `Get-CimInstance`/`Get-PnpDevice` 命令普通用户权限即可运行，**不需要管理员**。
- NVIDIA 机器可选 `nvidia-smi`（2026-12-04 基线机上该命令可用，**【QA】** `windows-hardware.json` 的 `Runtime` 字段）。
- 头显侧 adb 只读核验为可选项：优先用现场 Mac 上已有的 adb 环境经既有 USB 连接执行（命令见 §5 S8）；无需在 Windows 上安装 platform-tools。
- 提前把仓内离线动态测试卡（仓库相对路径 `examples/display-cadence/index.html`，单文件、无外部依赖）复制到 Windows 本机；若来不及，用任意持续运动内容（全屏倒计时视频、反复拖动的窗口）替代。

### 2.3 证据目录与记录工具

在 Windows 上建立本次窗口的证据目录（日期替换为实际窗口日期）：

```powershell
$qa = Join-Path $env:USERPROFILE 'Downloads\PICO-XR-QA-YYYY-MM-DD\Windows-Dock-B9'
New-Item -ItemType Directory -Force -Path "$qa\win","$qa\hmd","$qa\raw" | Out-Null
```

- `win\`：PowerShell 输出、显示设置截图；`hmd\`：头显截图；`raw\`：`dxdiag` XML 等含计算机名的原始报告（**只存本地，不提交、不外发**）。
- 准备手机秒表或系统时钟记录切换相对时刻；打印或打开本文 §4 的字段表。
- 建议窗口顺序：先跑本 Runbook 的 B9（约 20–30 分钟），再按 `docs/DOCK_AND_DISPLAY_GUIDE.md` §8.2 继续 B10/B11/B14 等行；一次只改一个变量。

---

## 3. 2026-12-04 Windows 基线摘要（B9 前态，已脱敏）

> 下表由 `~/Downloads/PICO-XR-QA-2026-12-04/Windows/` 下的只读 JSON/MD 证据整理，观测时间窗为 2026-12-04 00:17–01:11（CST）。只保留显示能力与软件基线字段；主机名、账号、网络地址、USB 设备 VID/PID 等一律不录。本表是「切换前对照」，不是 B9 验收结果。

| 字段 | 基线值 | 来源文件（`~/Downloads/PICO-XR-QA-2026-12-04/Windows/`） |
| --- | --- | --- |
| 操作系统 | Microsoft Windows 11 专业版（64 位） | `windows-inventory.json` 的 `OS`；`windows-apps.json` 的 `IsWindows11=true` |
| 主 GPU | NVIDIA GeForce RTX 4070 Ti，驱动版本 `32.0.16.2124`，状态 OK | `windows-inventory.json` 的 `Gpu`/`RelevantPnp`；`windows-active-streams.json` |
| 当时活动物理显示器 | 1 台：EDID 友好名 `LG TV SSCR2`（厂商码 GSM、产品码 84CD，PnP 模型名 `GSM84CD`），Active=true | `windows-inventory.json` 的 `MonitorIds`；`windows-active-streams.json` 的 `activeMonitorEdidNames` |
| 活动物理接口类型 | `VideoOutputTechnology=5`；QA 记录按微软枚举解释为 HDMI（枚举值 5=HDMI、10=DisplayPort External，2026-12-04 复核微软文档） | `windows-inventory.json` 的 `MonitorLinks`；`验收说明.md` 第 8 行；[微软枚举文档](https://learn.microsoft.com/en-us/windows/win32/api/wingdi/ne-wingdi-displayconfig_video_output_technology) |
| GPU 当前模式（00:56） | RTX 4070 Ti 输出 3840×2160 @ 119 Hz（WMI 控制器读数） | `windows-active-streams.json` 的 `videoControllers`；`windows-inventory.json` |
| 日常显示器已存光栅模式 | 3840×2160 @ 119.88 Hz（缓存写入 2026-11-25，CST）；另有 144.0、120.0、30.0 Hz 及 4096×2160 @1.0 Hz 记录 | `windows-display-modes.json` 的 `lgPersistedRasterModes`；`验收说明.md` 第 21 行 |
| 历史接入过的其他显示器 | `LU27F160M`（模型 `TRG100E`），2026-11-25 有到达/移除记录 | `windows-hardware.json` 的 `KnownMonitors` |
| 虚拟显示适配器（可能干扰枚举） | Parsec Virtual Display Adapter `0.45.0.0`（当时 3840×2160@120）；GameViewer Virtual Display Adapter `15.6.5.199`；OrayIddDriver `17.1.58.818`；JZFSDisplayDriver `13.54.7.798` | `windows-inventory.json` 的 `Gpu`/`RelevantPnp`；`windows-active-streams.json` |
| 坞是否被 Windows 枚举 | **否**：NVIDIA 驱动重新查询到 connectedDisplayCount=1（即仅上述 LG），未发现 PICO 扩展坞作为第二显示器；DP 线已插坞 DP IN 但未切换选用 | `windows-display-paths.json` 的 `nvidia`；`验收说明.md` 第 8 行；`docs/DOCK_AND_DISPLAY_GUIDE.md` §8.1「Windows RTX 4070 Ti → 坞 DP」行与 §5.1 W1 |
| QueryDisplayConfig 实时路径查询 | 标准查询与含头显标志查询均返回 `queryStatus=5`（ERROR_ACCESS_DENIED），两次都未返回 target；原因是命令经 SSH 的 Session 0 运行 | `windows-display-paths.json` 的 `qdcActive`/`qdcActiveIncludingHmd`；`验收说明.md` 第 9 行；[QueryDisplayConfig 文档](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-querydisplayconfig) |
| PICO Connect（路径 B 软件） | 审计时未安装：标准安装路径计数 0、无匹配程序根、无进程/服务、OpenXR 活动清单为空；两个 Steam 库均无 SteamVR 清单 | `windows-hardware.json`（`PicoStandardPathsPresent`/`MatchingProgramRoots`/`SteamVRLibraryManifests`）；`windows-inventory.json`（`PicoConnectProgramsObserved`/`VRProcesses`） |
| 官方 Windows 安装包（路径 B 备用） | 国行 `PICOConnect-v20.6.7.8-win32-x64-CN.exe`，官网下载地址 HEAD 200，329,016,536 字节，Last-Modified 2026-11-27 | `official-pico-connect.json`；[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect) |
| 当时头显画面来源 | 用户事后确认：头显里观察到的是 **Mac 的 HDMI 画面**，不是 Windows | `验收说明.md` 第 25 行 |

基线结论（可直接引用）：

1. 这台 Windows 的显卡与日常显示链路具备 4K 高刷能力（4K@119/144 模式有缓存记录），B9 若在 DP IN 上只能枚举到 4K30，问题范围应指向坞输入档/EDID/线材/固件，而不是 Windows 显卡能力。
2. 2026-12-04 的全部 Windows 读数都发生在**坞未被 Windows 枚举**的状态下，不能作为 B9 通过或失败的证据；B9 必须在硬件窗口重新采集。
3. 显示枚举命令必须在 **Windows 本机交互登录的 PowerShell 窗口**中运行；经 SSH/远程服务的 Session 0 会话调用 QueryDisplayConfig 会返回错误 5（本机已实证）。本 Runbook 的 CIM/Pnp 命令在交互会话中不受此限。
4. 该机常驻多个远程/虚拟显示适配器（Parsec、GameViewer、向日葵 Oray、JZFS），现场识别「坞侧新显示器」时要按 GPU 归属（RTX 4070 Ti 或笔记本独显/核显）与 EDID 友好名区分，不要把虚拟适配器当成坞屏。

---

## 4. B9 现场字段表（模板，打印或复制到证据目录填写）

> 每个字段都要有对应证据（命令输出文件或截图文件名）。拿不到的字段填「未取得 + 原因」，不要留空猜测。

| # | 字段 | 记录方法 | 本次实测值 | 证据文件名 |
| --- | --- | --- | --- | --- |
| 1 | 验收日期与窗口时段 | 手机/系统时钟 |  |  |
| 2 | 执行人代号（不写真实姓名） | 自定代号 |  |  |
| 3 | Windows 设备类型与型号 | `Get-CimInstance Win32_ComputerSystem` 的 Manufacturer/Model（摘要表可只写「笔记本」或「台式」） |  | S0-os |
| 4 | Windows 版本/内部版本 | `Win32_OperatingSystem`；`winver` 截图 |  | S0-os / winver 截图 |
| 5 | PowerShell 版本 | `$PSVersionTable.PSVersion` |  | S0-ps |
| 6 | GPU 名称与驱动版本 | `Win32_VideoController`；`nvidia-smi`（N 卡） |  | S0-gpu / S5-gpu |
| 7 | 接线路线（L-DP/L-HDMI/L-C/D） | §2.1 表勾选 |  | 接线检查表照片 |
| 8 | 线缆类型/长度/版本 | 实物标签或购买记录 |  | 接线照片 |
| 9 | 坞口实际丝印文字 | 近距离照片 |  | B9-00-dock-ports |
| 10 | 坞固件版本与获取入口 | 坞/客户端/说明书或官方客服口径（**【待现场】** 本机无记录） |  | 截图/记录 |
| 11 | 坞实体键档位与指示灯颜色/位置 | 切换时照片 |  | B9-01-dock-led |
| 12 | 切换时刻 T0 与稳定时刻 T1 | §5 S4 轮询时间线 |  | S4-rebuild-timeline |
| 13 | 重建过程现象（空列表/临时屏/重建秒数） | S4 轮询输出 + 目视 |  | S4-rebuild-timeline |
| 14 | 切换后监视器枚举数量与友好名 | `Get-PnpDevice -Class Monitor` 前后对比 |  | S5-monitors |
| 15 | 坞显示器 EDID 友好名/厂商产品码 | `WmiMonitorID`（不抄 Serial 字段） |  | S5-edid-names |
| 16 | 接口技术值（5=HDMI/10=DP 外/11=DP 内） | `WmiMonitorConnectionParams` |  | S5-conn |
| 17 | 当前分辨率@刷新率 | `Win32_VideoController` + 高级显示截图 |  | S5-gpu / 截图 |
| 18 | 该显示器可选 4K 刷新率全部档位 | 高级显示刷新率下拉截图 |  | B9-02-advanced-refresh |
| 19 | 实际设置的目标模式（如 3840×2160@60） | 设置后重跑 S5 快照 |  | S6-mode-after |
| 20 | HDR 开关状态与色深/颜色格式 | 显示设置/HDR 页截图 |  | B9-03-hdr |
| 21 | Windows 投影模式（扩展/复制/仅第二屏） | `ms-settings:display` 截图；`displayswitch` 状态目视 |  | B9-01-display-settings |
| 22 | 头显内外部输入入口的**完整菜单路径** | 头显内逐级拍照/记录（本机无记录，**【待现场】**） |  | B9-04-hmd-menu |
| 23 | 头显中看到的内容（Windows 桌面/测试卡/其他来源） | 头显截图 |  | B9-05-hmd-desktop |
| 24 | 动态测试卡帧号连续性与移动平滑度 | 目视 + 录屏/截图序列 |  | B9-06-cadence |
| 25 | 交互确认（鼠标移动/窗口拖动可见） | 操作者口述 + 记录者观察 |  | 本表 + 录屏 |
| 26 | 停顿/黑屏/重枚举：次数、起止时间、持续秒数、受影响画面 | §5 S9 记录 |  | S9-stability |
| 27 | 头显侧 adb 只读输出（如执行） | §5 S8 命令输出 |  | hmd/ 下 txt/png |
| 28 | 证据文件 SHA256 清单 | `Get-FileHash` 导出 CSV |  | SHA256-manifest.csv |
| 29 | 结论（P0 通过 / P0 过 P1 不达 / 失败） | 按 §6 判定 |  | 本文件回填 |
| 30 | 后续动作（回填 B10/B11/B13、反馈工单等） |  |  |  |

---

## 5. 逐步验收命令与操作（按顺序执行）

> 约定：所有 PowerShell 命令在 **Windows 本机交互桌面**打开的 PowerShell 窗口中运行（开始菜单搜 `PowerShell`；建议用 Windows PowerShell 5.1 或 Terminal 中的 pwsh）。不要通过 SSH/远程会话的 Session 0 运行显示枚举（§3 基线第 3 条）。每条命令可整段复制；带 `$qa` 的片段假设已执行 §2.3 的建目录命令。时间戳变量 `$stamp` 在每个新 PowerShell 窗口需重新赋值。

### S0. 切换前基线快照（约 3 分钟，只读）

```powershell
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$qa    = Join-Path $env:USERPROFILE 'Downloads\PICO-XR-QA-YYYY-MM-DD\Windows-Dock-B9'

# 0.1 系统与 PowerShell 版本（字段 4、5）
$PSVersionTable | Out-String | Out-File -Encoding utf8 "$qa\win\S0-ps-$stamp.txt"
Get-CimInstance Win32_OperatingSystem |
  Select-Object Caption, Version, BuildNumber, OSArchitecture |
  ConvertTo-Json | Out-File -Encoding utf8 "$qa\win\S0-os-$stamp.json"

# 0.2 GPU 与当前模式（字段 6、17 的切换前值）
Get-CimInstance Win32_VideoController |
  Select-Object Name, DriverVersion, DriverDate,
    CurrentHorizontalResolution, CurrentVerticalResolution, CurrentRefreshRate |
  ConvertTo-Json -Depth 4 | Out-File -Encoding utf8 "$qa\win\S0-gpu-$stamp.json"

# 0.3 当前监视器 PnP 清单（字段 14 前值；InstanceId 含设备路径，原始件留 win/ 即可，摘要不抄）
Get-PnpDevice -Class Monitor -PresentOnly |
  Select-Object FriendlyName, Status, InstanceId |
  ConvertTo-Json | Out-File -Encoding utf8 "$qa\win\S0-monitors-$stamp.json"

# 0.4 活动监视器 EDID 友好名（只取 UserFriendlyName，不取 SerialNumberID）
Get-CimInstance -Namespace root\wmi -ClassName WmiMonitorID |
  Where-Object Active |
  ForEach-Object { -join ($_.UserFriendlyName | Where-Object { $_ -gt 0 } | ForEach-Object { [char]$_ }) } |
  Tee-Object -FilePath "$qa\win\S0-edid-names-$stamp.txt"

# 0.5 各监视器连接技术（字段 16：5=HDMI，10=DP 外接，11=DP 内嵌）
Get-CimInstance -Namespace root\wmi -ClassName WmiMonitorConnectionParams |
  Select-Object InstanceName, VideoOutputTechnology |
  ConvertTo-Json | Out-File -Encoding utf8 "$qa\win\S0-conn-$stamp.json"

# 0.6 NVIDIA 驱动只读查询（N 卡机器；无 nvidia-smi 会报错，可跳过）
nvidia-smi --query-gpu=name,driver_version --format=csv |
  Out-File -Encoding utf8 "$qa\win\S0-nvidia-smi-$stamp.txt"

# 0.7 dxdiag 完整报告导出（XML 含计算机名，只写 raw\，不入库不外发；首次运行约 10–30 秒）
dxdiag /x "$qa\raw\S0-dxdiag-$stamp.xml"
```

同时用 `Win+R` 输入 `winver` 回车，截图存 `win\B9-00-winver-$stamp.png`（截图快捷键 `Win+PrtScn` 存「图片\屏幕截图」后移入证据目录，或 `Win+Shift+S` 粘贴到画图另存）。

### S1. 接线与接线检查（操作者，约 5 分钟）

1. 按 §2.1 选定路线插线：视频线一端接 Windows 的 DP/HDMI/USB-C 口，另一端接坞对应 `DP IN`/`HDMI IN`/`USB-C IN`；记录坞口丝印文字并拍特写，存为 `win\B9-00-dock-ports-$stamp.png`。
2. 接好坞 PD 供电、坞→计算盒专用线；确认计算盒与头显光纤连接正常。
3. 开机顺序：先让坞与计算盒通电，再开计算盒/头显，最后唤醒 Windows 并登录交互桌面。
4. 若基线机上 Parsec、GameViewer、向日葵（Oray）等远程/虚拟显示软件正在运行，由操作者正常退出其主程序（不卸载、不禁用设备），减少虚拟适配器干扰；记录退出时间。

### S2. 打开 Windows 显示设置（只打开，不改）

```powershell
Start-Process 'ms-settings:display'          # 显示设置主页
Start-Process 'ms-settings:display-advanced'  # 高级显示（Win11；若该 URI 在本机无效，从显示设置页点「高级显示」）
```

对显示设置主页与高级显示页各截一张图（此时应仍只有切换前的日常显示器），命名 `B9-01-display-settings-$stamp.png`、`B9-02-advanced-before-$stamp.png`。

### S3. 坞实体键单次切换并计时（操作者 + 记录者）

1. 记录切换前时刻 `T0`（精确到秒，写入字段 12）。
2. **按一下**坞上实体输入切换键，切到与接线一致的档位（L-DP/D 路线对应 DP 档，L-HDMI 对应 HDMI 档，L-C 对应 USB-C 档）；观察输入指示灯并拍照 `B9-01-dock-led-$stamp.png`（字段 11）。
3. **按一次后等待，不要连续按键、不要拔线、不要反复切档。** 本机已实测同类切换的重建时间线：约 46 s 显示列表一度为空、约 48 s 出现无名 1080p60 临时屏、约 116 s 多屏重建、约 235 s 才稳定（**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.2）。B9 预留 **至少 4 分钟**观察窗，建议轮询 6 分钟。

### S4. 切换重建时间线轮询（只读，切换后立即在 PowerShell 运行）

```powershell
# 每 30 秒采一次「OK 状态监视器友好名」，共 12 次（约 6 分钟）；输出同时落盘
1..12 | ForEach-Object {
  $t = Get-Date -Format 'HH:mm:ss'
  $mons = @(Get-PnpDevice -Class Monitor -PresentOnly |
    Where-Object Status -eq 'OK' |
    Select-Object -ExpandProperty FriendlyName) -join '; '
  $line = "{0}  OK-monitors=[{1}]" -f $t, $mons
  Write-Output $line
  Start-Sleep -Seconds 30
} | Tee-Object -FilePath "$qa\win\S4-rebuild-timeline-$stamp.txt"
```

轮询期间若看到新监视器名出现、消失、再出现，都是重建过程的一部分，按时间逐条记录；若 6 分钟后清单仍无新增显示器，进入 §7 排查表第 1 行，不要重复按切换键。

### S5. 切换稳定后的 Windows 枚举核验（只读）

等待 S4 轮询结束（或监视器清单连续 2 次采样不变且已满 4 分钟）后，重跑 S0 的 0.2–0.7 命令，但文件名前缀改为 `S5`（重新赋值 `$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'`）。然后做前后对比：

```powershell
# 与 S0 的监视器清单对比 FriendlyName 差异（$qa 沿用本窗口；若换了窗口先重新赋值 $qa）
$beforeFile = Get-ChildItem "$qa\win\S0-monitors-*.json" | Sort-Object LastWriteTime | Select-Object -Last 1
$before = Get-Content $beforeFile.FullName -Raw | ConvertFrom-Json
$after  = Get-PnpDevice -Class Monitor -PresentOnly |
  Select-Object FriendlyName, Status, InstanceId
Compare-Object @($before).FriendlyName @($after).FriendlyName |
  Tee-Object -FilePath "$qa\win\S5-monitor-diff-$stamp.txt"

# dxdiag 报告中检索显示设备与当前模式（XML 标签以实际导出为准）
dxdiag /x "$qa\raw\S5-dxdiag-$stamp.xml"
Select-String -Path "$qa\raw\S5-dxdiag-$stamp.xml" `
  -Pattern '<DeviceName>|<Manufacturer>|<ChipType>|<DriverVersion>|<CurrentMode>' |
  ForEach-Object { $_.Line.Trim() } |
  Out-File -Encoding utf8 "$qa\win\S5-dxdiag-display-$stamp.txt"
```

判定记录：

- 新增的监视器友好名是什么（可能是坞/接收芯片写入的 EDID 名称，也可能透传源端或缓存名称——2026-12-04 Mac 经坞 HDMI 读到的 EDID 名是 `AORUS FO32U2P`，与坞不符，故**不能凭名称判断对端**，以接口技术值、模式列表与头显画面为准；**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.1）。
- `WmiMonitorConnectionParams` 中该新设备的 `VideoOutputTechnology`：DP 路线期望 `10`（DisplayPort External）或 `11`（Embedded）；HDMI 路线期望 `5`；USB-C DP Alt 通常也报 `10/11`。枚举值表见 [微软枚举文档](https://learn.microsoft.com/en-us/windows/win32/api/wingdi/ne-wingdi-displayconfig_video_output_technology)（2026-12-04 复核：HDMI=5、DISPLAYPORT_EXTERNAL=10）。
- 在「高级显示」页选中新显示器，记录：当前分辨率/刷新率、刷新率下拉中的**全部**档位（截图 `B9-02-advanced-refresh-$stamp.png`，字段 18）、位深度与颜色格式（字段 20）。

### S6. 设置目标显示模式（操作者本人，每次只改一个变量）

1. 在「设置 → 系统 → 显示」选中坞对应的新显示器；若它处于「断开/未激活」，把多显示器模式设为**扩展这些显示器**（或按 `Win+P` 选「扩展」；等价内置命令 `displayswitch.exe /extend`，会改变投影模式，由操作者执行，`displayswitch /?` 可查用法）。
2. 进入「高级显示」，选择该显示器：分辨率设 **3840 × 2160**；刷新率先选 **60 Hz**（B9 的 P1 质量目标）。改完等待 10–20 秒，重跑 S5 的 GPU/连接查询存为 `S6-mode-after-$stamp.*`。
3. 若 4K@60 稳定且下拉中存在更高档（90/120 等），可**单独**再试一次最高档，同样等待并记录；不要同时改分辨率、刷新率、HDR。
4. HDR：若该显示器页有「使用 HDR」开关且链路支持，由操作者开启并截图记录 HDR 状态与高级显示中的位深度（官方坞口径支持 HDR10/10-bit，但接口版本未公布，能否开启以现场枚举为准；**【网页】** 产品页）。
5. 笔记本若合盖使用，需先在「控制面板 → 电源选项 → 选择关闭笔记本盖的功能」把合盖设为「不采取任何操作」（接通电源时），或直接开盖验收；该设置由操作者修改并记录。

### S7. 头显侧确认看到 Windows 桌面（操作者佩戴 + 记录者观察）

1. 戴上头显，在 PICO OS 中进入**外部视频输入/外接显示**入口。该入口的准确菜单名称与层级在本机所有文档中均无记录（`docs/DOCK_AND_DISPLAY_GUIDE.md` §6 步骤 1 同样标注「具体菜单名称以当前固件为准，待实测记录路径」），因此**【待现场】** 逐字记录菜单路径并在头显内拍照（字段 22，证据 `B9-04-hmd-menu-$stamp.png`）。
2. 确认当前选中的是坞的**外部视频输入（路径 A）**，而不是 PICO 互联中的某块虚拟桌面（路径 B）；两者画面可能来自同一台电脑，必须记清（**【仓内】** `docs/DOCK_AND_DISPLAY_GUIDE.md` §6 步骤 5）。
3. 头显中应出现 Windows 桌面。在 Windows 上把 `examples/display-cadence/index.html` 用浏览器打开并拖到坞对应的显示器全屏（或打开任意持续运动内容），确认：
   - 测试卡独立递增帧号在头显中连续增长、移动标记平滑；
   - 移动鼠标、拖动窗口在头显中可见且跟手；
   - 记录者与佩戴者约定口令/手势，确认画面确为当前 Windows 源（例如在记事本输入随机字符并在头显中读出）。
4. 留存头显画面截图/录屏，命名 `B9-05-hmd-desktop-$stamp.png`、`B9-06-cadence-$stamp.png`（或录屏 `B9-06-cadence-$stamp.mp4`，录屏文件需抽帧/ffprobe 核验非 0 字节，参见 `docs/DEVICE_ACCEPTANCE_SPEC.md` 第 427 行）。
5. 头显截图优先用头显系统自带截图能力（具体按键/入口以当前固件为准，**【待现场】**）；若用 adb 拉取，执行 S8。

### S8. 头显侧只读核验（可选，由现场 Mac 执行 adb）

若现场 Mac 仍经 USB 连接头显/计算盒（2026-12-04 该连接在 USB 总线可见 PICO Space Pro、协商 10 Gb/s，**【QA】** `mac-pico-usb.json` 与 `验收说明.md` 表格首行），在 Mac 终端执行以下**只读**命令，输出存入证据目录 `hmd/`：

```bash
STAMP=$(date +%Y%m%d-%H%M%S)
EVID="$HOME/Downloads/PICO-XR-QA-YYYY-MM-DD/Windows-Dock-B9/hmd"
mkdir -p "$EVID"
adb devices -l | tee "$EVID/B9-07-adb-devices-$STAMP.txt"
adb shell getprop ro.build.version.release | tee "$EVID/B9-08-hmd-os-$STAMP.txt"
adb shell dumpsys display | grep -E "DisplayDeviceInfo|DP_IN" | head -40 \
  | tee "$EVID/B9-09-dumpsys-display-$STAMP.txt"
adb shell dumpsys SurfaceFlinger | grep -iE "DP_IN|external" | head -40 \
  | tee "$EVID/B9-10-surfaceflinger-$STAMP.txt"
# 普通 screencap 在本机曾直接失败；失败时改用 pico-cli 空间截图（见 docs/DEVICE_ACCEPTANCE_SPEC.md 第 427 行；docs/handoff/AGENT_LESSONS.md 第 203 行）
adb exec-out screencap -p > "$EVID/B9-05-hmd-desktop-$STAMP.png"
```

注意：截图可能包含真实房间、通知、IM 或姓名水印，保存或外传前必须逐张目检并脱敏（**【仓内】** `docs/DEVICE_ACCEPTANCE_SPEC.md` 第 347 行；`docs/handoff/AGENT_LESSONS.md` 第 203–205 行）。`dumpsys` 中 `DP_IN0/DP_IN1` 是系统相机 HAL 暴露的外部输入通道（**【仓内】** `docs/WIRELESS_AND_NETWORKING.md` §六规格表），可作为通路存在的旁证；画面是否来自 Windows 仍以 S7 目视交互为准。

### S9. 稳定性观察（至少 10 分钟）

1. 前 2–4 分钟：坞屏全屏播放动态测试卡，观察帧号与移动标记。
2. 随后 6 分钟：在坞屏上正常操作——拖动多个窗口、滚动文档/网页、切换窗口。
3. 任何停顿/黑屏/重枚举立即记录：本地起止时间（精确到秒）、持续时长、受影响画面（整个头显外部输入还是局部）、停顿期间鼠标指针是否仍动、声音是否继续；可在测试卡页面点「标记刚才的卡顿」。
4. 结束前重跑一次 S5 快照与 `dxdiag`（前缀 `S9`），确认显示器清单与模式未回退；可选查 PnP 事件：

```powershell
Get-WinEvent -FilterHashtable @{LogName='System'; ProviderName='Microsoft-Windows-Kernel-PnP'} -MaxEvents 50 -ErrorAction SilentlyContinue |
  Where-Object { $_.Message -match 'monitor|display|DISPLAY|监视器|显示' } |
  Select-Object TimeCreated, Id, @{n='Msg';e={$_.Message.Substring(0,[Math]::Min(160,$_.Message.Length))}} |
  Format-List | Out-File -Encoding utf8 "$qa\win\S9-pnp-events-$stamp.txt"
```

### S10. 归档、哈希与回填

```powershell
# 生成全部证据的 SHA256 清单（字段 28）
Get-ChildItem -Recurse -File "$qa" |
  Get-FileHash -Algorithm SHA256 |
  Select-Object @{n='SHA256';e={$_.Hash}}, @{n='File';e={$_.Path.Replace($qa,'.')}} |
  Export-Csv -NoTypeInformation -Encoding utf8 "$qa\SHA256-manifest.csv"
```

然后：① 填写 §4 字段表全部 30 行；② 把结果回填 `docs/DOCK_AND_DISPLAY_GUIDE.md` §8.2 矩阵 B9 行与 §8.3 刷新率网格 Windows 行（由仓库维护者在后续提交流程中写入，本 Runbook 任务不修改其他文件）；③ 若 P0 通过，E4.4 可在对账台账中标记闭合；若刷新率不达 4K60 或出现异常，按 §7 分流并把证据交回硬件专场队列（Q40）。

---

## 6. 通过标准与判定

### 6.1 P0 —— E4.4 / B9 签收必需项（全部满足才算「Windows 经坞在头显看到桌面」闭合）

| 编号 | 通过判据 | 核验方式 |
| --- | --- | --- |
| P0-1 | 坞实体键切到与接线一致的档位，输入指示灯与档位对应，切换时刻有记录 | §4 字段 11–12；照片/时间线 |
| P0-2 | Windows 交互会话中枚举到坞侧新增显示设备：`Get-PnpDevice -Class Monitor` 或 dxdiag 报告相对 S0 出现新监视器，且该设备处于活动/已连接状态 | S5 对比输出、S5-dxdiag |
| P0-3 | 该坞侧显示器在 Windows 中处于扩展/活动输出（不是「已断开」），当前模式有明确分辨率@刷新率读数 | S5/S6 输出 + 显示设置截图 |
| P0-4 | 头显外部视频输入入口中可见 **Windows 桌面**；S7 的随机字符/口令交互在头显中被正确读出，动态测试卡帧号连续、无长时间冻结 | B9-04/05/06 证据 + 现场记录 |
| P0-5 | 证据齐全且脱敏：Windows 枚举输出、显示设置/高级显示截图、dxdiag 摘要（原始 XML 留 raw/）、头显画面截图、§4 字段表、SHA256 清单 | §8 规范 |

### 6.2 P1 —— 质量目标（不满足不判 E4.4 失败，但必须转矩阵后续行）

- 坞侧显示器可设置并稳定运行 **3840×2160 @ 60 Hz**；
- S9 的 ≥10 分钟观察内无黑屏、无重枚举、无 ≥1 秒画面冻结；偶发停顿有时间记录并按 `docs/DOCK_AND_DISPLAY_GUIDE.md` §7.3 对时取证。

### 6.3 P2 —— 上限探测（记录即可，不作为签收门槛）

- 4K@90（或下拉中更高档）可枚举并成功设置；HDR10 / 10-bit / P3 色域可开启；
- 头显侧 `dumpsys display`/SurfaceFlinger 可见 DP_IN 相关通道与模式。

### 6.4 判定规则

- **B9 通过（E4.4 闭合）**：P0-1～P0-5 全过，且 P1 达标。
- **功能打通、质量未达**：P0 全过但 P1 任一不达（典型：只能 4K30）。B9 主目标仍算达成，但「DP 输入能否 4K60/90」转入 B13（换线/换口/升级坞固件与 PICO 互联后重测）与 HDMI/DP 根因决策表（`docs/DOCK_AND_DISPLAY_GUIDE.md` §3.1、§8.2）。
- **B9 失败**：P0 任一不过。按 §7 排查并保留全部证据；不得在未定位前重复按切换键或反复拔线。

---

## 7. 常见失败与排查

| # | 现象 | 只读核查 / 定位 | 处置（操作者执行；命令均为只读） | 依据 |
| --- | --- | --- | --- | --- |
| T1 | 切档 6 分钟后 Windows 监视器清单无新增 | 重跑 S5 的 `Get-PnpDevice -Class Monitor`、`WmiMonitorConnectionParams`；看 S4 时间线有无临时屏 | 确认坞 PD 供电与专用线；视频线重插两端；确认按的是对应档位且灯亮；换一根确认完好的 DP/HDMI 线、换显卡/笔记本另一输出口；笔记本确认该 C 口支持 DP Alt | `docs/DOCK_AND_DISPLAY_GUIDE.md` §9 第 2、5 条；§6 |
| T2 | 头显黑屏/无信号 | 确认头显在「外部视频输入」入口而非 PICO 互联；确认 Windows 已把坞屏设为扩展而非断开；`Win+P` 看投影模式 | 在显示设置选中坞屏→扩展；`displayswitch /extend`（操作者）；把 Windows 分辨率临时降到 1920×1080@60 做对照 | `docs/DOCK_AND_DISPLAY_GUIDE.md` §6、§9 第 7 条 |
| T3 | 头显里看到的是 Mac 画面或 PICO 互联桌面 | 核对坞当前档位、头显入口、现场所有插线；2026-12-04 审计时头显画面即来自 Mac HDMI | 明确本次只保留 Windows 视频线与必要供电；Mac 视频线可暂时从坞 HDMI IN 拔下（由操作者），避免多源同接混淆 | `~/Downloads/PICO-XR-QA-2026-12-04/Windows/验收说明.md` 第 25 行；`docs/DOCK_AND_DISPLAY_GUIDE.md` §0 |
| T4 | 坞屏只能选 4K25/30，选不到 4K60 | 高级显示截图全部刷新率档位；S5 dxdiag 与 `WmiMonitorListedSupportedSourceModes` 记录模式；DP 路线核对线缆是否 DP1.4 | DP 路线换 DP1.4 线/换口；HDMI 路线注意本机 Mac→坞 HDMI 已实测 EDID 呈 HDMI 1.4 画像（TMDS 340 MHz、FRL=0、4K 仅 25/30），Windows HDMI（RTX 4070 Ti 为 HDMI 2.1 级）结果是关键对照（B10）；升级 NVIDIA 驱动与坞固件后按 B13 重测 | `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.1、§5.1 W2、§8.2 B10/B13 |
| T5 | PowerShell 显示查询报错或时序为空（如状态 5、-6） | 确认窗口在本机交互桌面而非 SSH/远程服务会话；`(Get-Process -Id $PID).SessionId` 应为当前登录会话（基线 SSH Session 0 的 QueryDisplayConfig 返回 5） | 改在 Windows 本机打开 PowerShell 重跑；远程协助时让现场操作者在本机执行并回传输出 | `windows-display-paths.json`；`windows-current-timing.json`；`验收说明.md` 第 9 行 |
| T6 | 显示设置里出现多个陌生显示器/适配器 | `Get-CimInstance Win32_VideoController` 对照名称；基线机有 Parsec/GameViewer/OrayIdd/JZFS 四个虚拟适配器 | 退出 Parsec/GameViewer/向日葵等远程软件后重采；按 GPU 名称与 EDID 名锁定坞屏；不要禁用设备 | `windows-inventory.json`；`windows-active-streams.json` |
| T7 | 切换后几十秒内列表为空、出现无名 1080p 屏 | 对照 S4 时间线与 Mac 实测重建曲线（46 s 空、48 s 临时 1080p、116 s 重建、235 s 稳定） | 属可预期过渡：等满 4 分钟以上再判定；勿连按键、勿拔线 | `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.2、§9 第 5 条 |
| T8 | 稳定后反复重枚举/黑屏闪烁 | 查 S9 PnP 事件时间戳；检查 PD 供电是否松动、坞/计算盒温度与风口 | 换 PD 充电器/线、确认供电功率；清理遮挡散热；记录事件时间用于反馈 | `docs/DOCK_AND_DISPLAY_GUIDE.md` §9 第 8 条；`docs/PITFALLS_AND_HARDWARE_BUGS.md` §3.4 |
| T9 | 笔记本 USB-C 路线无新显示器 | 确认 C 口/线缆支持 DP Alt（普通充电线或仅数据 C 线不行；普通笔记本扩展坞是单向 Host→Sink，不能反向当视频输入） | 改用 L-DP/L-HDMI 路线先完成 B9；C 路线留 B11 单独验证；用 USB-C→DP 视频转接器 | `docs/DOCK_AND_DISPLAY_GUIDE.md` §9 第 1、2 条 |
| T10 | HDR/10-bit 开关不可用或开启后异常 | 记录高级显示位深度/颜色格式与刷新率；HDR 与高刷/带宽可能互相制约 | 先保 4K60 SDR 签收 P0；HDR 作为 P2 单独对照，每次只改一项 | `docs/DOCK_AND_DISPLAY_GUIDE.md` §1.2 官方口径 |
| T11 | 头显截图失败、0 字节或不是目标画面 | 检查 adb 设备连接；普通 `screencap` 在本机曾直接失败 | 改用 `pico-cli capture screenshot --spatial` 或 `adb exec-out screencap --spatial --size 1280x720 -j`；录屏必须 ffprobe/抽帧核验 | `docs/DEVICE_ACCEPTANCE_SPEC.md` 第 35、427 行；`docs/handoff/AGENT_LESSONS.md` 第 203–205 行 |
| T12 | 证据里出现计算机名/账号/序列号/通知内容 | 检查 dxdiag XML（含计算机名）、截图任务栏与通知、`Get-PnpDevice InstanceId` | 原始件只留 `raw/` 本地目录；入库/外发前用 §8 脱敏流程处理或改用 §3 式摘要表 | 本 Runbook 脱敏口径；`docs/DEVICE_ACCEPTANCE_SPEC.md` 第 347 行 |

---

## 8. 证据命名、脱敏与归档规范

### 8.1 命名规则

统一前缀 `B9-`（对应矩阵行 B9），序号两位，文件名不含主机名、用户名、IP、序列号：

```
B9-<序号>-<侧别>-<内容>-<YYYYMMDD-HHMM>.<扩展名>
```

建议清单（与 §4 字段表对应）：

| 文件名示例 | 内容 | 存放 |
| --- | --- | --- |
| `B9-00-dock-ports-<时间>.png` | 坞口丝印与接线特写 | `win/` |
| `B9-00-winver-<时间>.png` | Windows 版本 | `win/` |
| `B9-01-display-settings-<时间>.png` | 显示设置主页（含显示器数量） | `win/` |
| `B9-01-dock-led-<时间>.png` | 切换后坞实体键档位与指示灯 | `win/` |
| `B9-02-advanced-before/refresh-<时间>.png` | 高级显示与刷新率下拉全部档位 | `win/` |
| `B9-03-hdr-<时间>.png` | HDR/色深状态 | `win/` |
| `B9-04-hmd-menu-<时间>.png` | 头显外部输入入口菜单路径 | `hmd/` |
| `B9-05-hmd-desktop-<时间>.png` | 头显中 Windows 桌面 | `hmd/` |
| `B9-06-cadence-<时间>.png/mp4` | 动态测试卡帧号/录屏 | `hmd/` |
| `S0/S5/S6/S9-*.json/txt/xml` | 各时点只读命令输出；dxdiag 原始 XML 只在 `raw/` | `win/`、`raw/` |
| `SHA256-manifest.csv` | 全部证据哈希 | 证据根目录 |

### 8.2 脱敏检查（入库或外发前逐项过）

1. `dxdiag` XML 与部分 PnP `InstanceId` 可能含计算机名/设备路径：原始件留 `raw/` 本地受控目录；对外只发 §3 式摘要表或删除/替换计算机名字段后的副本。
2. 截图目检：任务栏用户名/账户头像、通知中心、IM/邮件弹窗、桌面个人文件图标、浏览器标签与书签、头显透视画面中的真实房间与人物。
3. 命令输出中的网络地址、Wi-Fi 名称、令牌、序列号一律替换为占位符（如 `<host>`、`<serial>`），与 `docs/WIRELESS_AND_NETWORKING.md` 的脱敏口径一致。
4. 录屏文件用 ffprobe 核验时长/分辨率并抽帧检查，不得把 0 字节或黑屏文件当证据（**【仓内】** `docs/DEVICE_ACCEPTANCE_SPEC.md` 第 427 行）。
5. 回填仓库矩阵与报告时只写显示能力字段与结论；本 Runbook 产出的基线摘要模板即 §3、§4。

### 8.3 与既有台账的衔接

- 矩阵回填目标：`docs/DOCK_AND_DISPLAY_GUIDE.md` §8.2 的 B9 行（接线组合、枚举结果、链路读数、头显画面、停顿、结论/日期）与 §8.3 刷新率网格「Windows RTX 4070 Ti」行。
- 缺口状态：E4.4（`docs/handoff/INTENT_GAPS_20261204.md` 总览表与 Q17/Q40）在 P0 证据齐全后由后续台账流程标记闭合；本文件是执行件，不代替台账更新。
- 若发现坞功能与官方口径不符（如 DP 不能 4K60/90、切换重建异常、固件版本差异），按 `docs/DOCK_AND_DISPLAY_GUIDE.md` §7.3 与 `docs/BUG_REPORTS.md` 的反馈流程整理证据，外发需用户本人授权。

---

## 9. 来源与依据

**仓库内文件（仓库根目录为 `pico-space-pro-kit-claude/`，以下均为仓库相对路径）**

- `docs/handoff/INTENT_GAPS_20261204.md` — Q17（本 Runbook 任务定义）、Q40（硬件专场）、总览表 E4 行与七个 ❌ 明细（E4.4 未做）。
- `docs/DOCK_AND_DISPLAY_GUIDE.md` — §0 两条画面路径；§1 官方定位与 4K90 口径；§2 接口表；§3.1 HDMI 4K30/EDID 实测；§3.2 USB-C 切换 2–4 分钟重建时间线；§5.1 Windows W1–W4 与系统要求；§6 切换步骤；§8.2 B1–B14 矩阵（B9）；§9 避坑 12 条；§10 命令速查。
- `docs/WIRELESS_AND_NETWORKING.md` — 头显 `DP_IN0/DP_IN1` 通路、只读 adb 命令边界、脱敏占位符口径、PICO Connect 与 PDC 互斥。
- `docs/DEVICE_ACCEPTANCE_SPEC.md` — 头显截图方式与失败回退（第 35、347、427 行）。
- `docs/handoff/AGENT_LESSONS.md` — 第 203–205 行 screencap/pico-cli 截图经验。
- `examples/display-cadence/index.html` — 离线三屏/单屏动态计数卡顿复测卡。

**本机 QA 证据（`~/Downloads/PICO-XR-QA-2026-12-04/Windows/`）**

- `验收说明.md` — 2026-12-04 Windows/坞/Mac 核对汇总（第 8、9、21、25 行关键结论）。
- `windows-inventory.json`、`windows-hardware.json`、`windows-active-streams.json` — GPU/驱动/监视器/虚拟适配器/软件基线。
- `windows-display-paths.json`、`windows-current-timing.json`、`windows-display-modes.json` — 显示路径查询错误 5、NVAPI 枚举 1 台、LG 光栅模式缓存。
- `official-pico-connect.json` — 国行 PICO Connect 安装包文件名、大小与 HTTP 状态。
- `windows-hardware.ps1`、`active-streams.ps1` — 本次 Runbook PowerShell 命令的真实前身（只读 CIM/Pnp/WMI 用法）。
- `/tmp/claude-takeover/gaps/E4-dock.md` — E4.4 节判定「验收动作从未发生」与 A/B 分工。

**公开网页（2026-12-04 访问/复核）**

- [PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro) — 坞三路输入、实体键切换、最高 4K 90 Hz/P3/10-bit/HDR10。
- [PICO Space Pro 规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) — 计算盒供电与适配器口径、面板规格。
- [PICO 互联页](https://www.picoxr.com/cn/software/pico-connect) — Windows 系统要求、虚拟屏与码率口径、Windows 客户端下载。
- [Microsoft：DISPLAYCONFIG_VIDEO_OUTPUT_TECHNOLOGY 枚举](https://learn.microsoft.com/en-us/windows/win32/api/wingdi/ne-wingdi-displayconfig_video_output_technology) — 接口类型值（2026-12-04 抓取复核：HDMI=5、DISPLAYPORT_EXTERNAL=10、DISPLAYPORT_EMBEDDED=11）。
- [Microsoft：QueryDisplayConfig](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-querydisplayconfig) — 显示路径查询 API 与返回码。

> 待核事项汇总：头显外部视频输入入口的菜单名称与路径；坞固件版本查看位置与零售批次端口丝印；坞 DP IN 在 Windows 下的实际可选刷新率/HDR/色深；坞自身供电功率与接口版本。以上均须在硬件窗口按本 Runbook 当场记录，不得用本文或社区视频的描述替代实测。

（Runbook 完）
