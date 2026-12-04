# 拓展坞 B1–B14 验证矩阵与三侧对时采集方案

> 任务来源：`docs/handoff/INTENT_GAPS_20261204.md` Q16（拓展坞 B1–B14 矩阵空表、B5 Mac→DP IN 只读预检、停顿窗口三侧对时采集包、五列根因决策表）。
> 母表与事实来源：[`../DOCK_AND_DISPLAY_GUIDE.md`](../DOCK_AND_DISPLAY_GUIDE.md)（下称《坞指南》，§3 实测上限、§4 Mac 接线 M1–M7、§5 Windows/主机、§7 停顿取证、§8.2 即 B1–B14 母表、§10 命令速查）、[`../MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md)、[`../WIRED_VS_WIRELESS_PARITY.md`](../WIRED_VS_WIRELESS_PARITY.md)（下称《对等性 Runbook》，§4.4 截图判读、§4.8 日志、§8 采集 Runbook）、[`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md)（下称《三屏现场记录》）。
> 成稿日期：2026-12-04。本文件是硬件窗口的执行版空表与采集手册：矩阵结果列全部留空，由现场按行填写；文中所有「已测基线」均标注出处，不把官方上限或待验假设写成实测。
> 安全边界：Mac 侧只用 macOS 自带只读命令与仓内只读 CLI `spacepro`；头显侧只用 `adb devices/getprop/date/dumpsys/logcat（流式只读）/exec-out screencap`。本方案的脚本不切换坞输入、不改显示模式、不做 `logcat -c`、不写 settings、不发 input、不安装、不重启。坞实体键、系统显示设置、固件升级、对外反馈均由使用者本人操作。
> 脱敏约定：头显序列号写作 `PB3110****`，局域网地址写作 `<headset-ip>`；证据原始包存仓库外目录，只有脱敏摘要可入仓，并过 `scripts/zero-leak-audit.sh`（模式含 `PB3110[A-Z0-9]{6,}`、RFC1918/CGNAT 地址、令牌、私钥）。

---

## 1. 矩阵使用约定与命令核对

### 1.1 窗口与顺序

- 建议预留 45–60 分钟硬件窗口，按「先对照、后关键行、最后专项」执行：B1 → B2 → B3（HDMI 三档模式）→ B7（Mac 直连显示器源端对照）→ B5 → B6（Mac→DP IN 关键行与换线）→ B4（C 口原生 DP 核对）→ B8（计算盒直连基线）→ B9 → B10 → B11（Windows 三入口）→ B12（主机）→ B13（升级后回归）→ B14（四场景对时专项，可穿插在任意一行的动态卡时段）。
- 每行每次只改一个变量（线、坞口、坞档、分辨率/刷新率、固件之一）；改模式后等 10–20 秒再记录；切坞输入后耐心等枚举重建——2026-12-04 实测 HDMI→USB-C 切换在约 235 秒后才稳定（46 s 列表空、约 48 s 临时 1080p60 屏、116 s 三屏重建），见《坞指南》§3.2。重建期不要连续按键或拔线。
- 时间记录统一用 Mac 本地时区（本机为 `Asia/Shanghai`）的 ISO 毫秒时间，例如 `2026-12-04T13:22:38.861+08:00`；同时保留 epoch 毫秒便于脚本对齐。

### 1.2 结果列填写规范

结果格只允许四类取值并附证据：

- `PASS`：目标模式/现象达成且命令输出与证据文件齐全；
- `FAIL`：目标不可选或画面/链路异常，保留原始命令输出与错误；
- `BLOCKED`：缺线、缺设备、缺授权或环境阻塞，写明阻塞项；
- `待验`：窗口内未执行（空表初始状态）。

推荐格内写法：`PASS｜3840×2160@60.00Hz HDR｜证据 mac/display-check-xxxx.json、marker-03/｜备注…`。每行结束立即把关键值回填本文件与《坞指南》§8.2、《三屏现场记录》QA 复测表。

### 1.3 本方案命令的真实性核对（2026-12-04，编写环境）

下列命令均在本机以 `command -v`/`--help` 核对存在；除 `spacepro mac display-check --json` 已只读试跑（返回 `status:"ok"`）外，编写阶段不对头显执行任何 adb 操作。

| 命令 | 本机路径/版本 | 只读用途 |
| --- | --- | --- |
| `system_profiler SPDisplaysDataType` | `/usr/sbin/system_profiler` | 显示器清单、分辨率、UI 缩放、刷新率、连接类型 |
| `system_profiler SPUSBDataType` | `/usr/sbin/system_profiler` | USB 设备协商速率（如 10 Gb/s、5 Gb/s、480 M） |
| `ioreg -l -w0` | `/usr/sbin/ioreg` | IORegistry 全量快照，查 EDID、DP `LinkRate`/`LaneCount`/HPD、`AppleDCPDPTXRemotePort`、`UsbLinkSpeed` 等节点 |
| `log show --last <时长> --predicate ...` | `/usr/bin/log` | 按时间窗读 macOS 统一日志（显示/WindowServer 事件），不修改日志 |
| `sntp -t 4 time.apple.com` | `/usr/bin/sntp` | 只读查询与网络时间的偏移；不带 `-s`，不会校时 |
| `date`；`python3 -c ...` | `/bin/date`；PATH 中 `python3` | 秒级与毫秒级时间锚（BSD `date` 不支持 `%3N`，毫秒用 Python） |
| `screencapture -x -D <n> <file.png>` | `/usr/sbin/screencapture` | Mac 各屏取证截图（`-D 1` 主屏、`-D 2` 副屏；`-x` 静音），只写证据文件 |
| `spacepro mac display-check --json/--ndjson` | `~/.local/bin/spacepro`；`spacepro --version` 输出 `spacepro version 0.3.0` | 每屏像素/逻辑尺寸/当前 Hz/同像素可选率/低分辨率高刷模式；`--stream-status` 加近 30 秒订阅与编码区间。默认对序列号/IP 脱敏，勿加 `--no-redact` |
| `adb devices -l`；`adb -s <T> shell ...` | `/opt/homebrew/bin/adb` | 头显 transport 清单与只读 shell；多 transport 时必须显式 `-s`（USB 序列号或 `127.0.0.1:15555`），见《对等性 Runbook》§6 坑位表第 3 条（§3 矩阵同述） |
| `adb -s <T> shell dumpsys SurfaceFlinger --list/--latency <layer>` | 同上 | 图层清单与逐帧时间三元组（期望/实际呈现/就绪时间，ns） |
| `adb -s <T> logcat -v threadtime` | 同上 | 全程流式只读日志，重定向到证据文件；不用 `logcat -c` |
| `tar -czf`；`shasum -a 256`；`bash -n` | `/usr/bin/tar`、`/usr/bin/shasum`、`bash` | 证据包打包、清单校验、脚本语法自检 |

---

## 2. B1–B14 验证矩阵空表（执行版）

列与《坞指南》§8.2 母表字段对齐；「条件」列同时固定接线、坞档与目标模式，「预期」列区分「基线已观察」与「待实测假设」，不预填结果。

| 编号 | 条件（源 → 线缆 → 坞口；坞档；目标模式） | 预期（判据） | 所用命令或工具 | 记录项 | 结果（现场填写） |
| --- | --- | --- | --- | --- | --- |
| B1 | Mac Studio 后置 HDMI → 原 HDMI 线 → 坞 `HDMI IN`（记录丝印原文）；坞键切 HDMI；目标 3840×2160@60，对照 2026-12-04 基线 4K29.999/HDR、4K 仅 25/30 | 基线同接线 EDID 为 HDMI 1.4 画像：4K 仅 CTA VIC 94/95（25/30 Hz）、HDMI VSDB 最高 TMDS 340 MHz、SCDC `FRL_RATE=0`（《坞指南》§3.1、《三屏现场记录》表）。本次仍无 4K50/60 即复现基线；若出现 4K60，说明 EDID/固件/线材已变，转 B13 版本对照 | `spacepro mac display-check --json`（切前/切后）；`system_profiler SPDisplaysDataType`；`ioreg -l -w0` 存档；`bash dp-preflight.sh B1-hdmi`；头显 `adb -s <T> shell dumpsys display` | 坞口丝印；线类型/长度/版本标识；macOS 与 PICO 互联版本（基线 Mac 20.6.7）；当前模式精确 Hz/HDR；4K 可选率；EDID 块校验/VIC/TMDS/FRL/EDID 名称（基线读到 `AORUS FO32U2P`，换线后必须重读）；头显选中的是外部输入还是互联桌面；测试卡帧号；切档稳定秒数；停顿标记 |  |
| B2 | 同 B1 接线与坞档；目标 2560×1440@60（基线已枚举该模式但未切换） | 模式可在 macOS 显示器设置与 `display-check` 同像素可选率中选到 60；切换后当前模式为 2560×1440@60；头显外部输入中动态计数卡帧号连续递增；作为 4K30 与 1080p 高刷之间的顺滑度对照 | 同 B1 的 Mac 只读快照；离线测试卡 `examples/display-cadence/index.html`；停顿时 `bash cadence-capture.sh mark B2`；必要时 SurfaceFlinger `--latency` | 切换前后 JSON 证据名；精确刷新率；头显截图（`file` 核验为 PNG）；SF 周期与三元组有效行数；60–120 s 内停顿次数/起止本地时间/受影响屏；声音与鼠标指针是否仍动 |  |
| B3 | 同 B1 接线与坞档；目标 1920×1080@120（或 100；基线枚举 60/100/120） | 100/120 模式可切换且 Mac 当前 Hz 与所选一致；头显面板默认 90 Hz，1080p120 输入经坞管线到 90 Hz 面板的实际呈现帧率必须实测，不得预设等于 120 | 同 B2；`adb -s <T> shell dumpsys SurfaceFlinger --list` 后对 `RemoteDisplay`/PICO Connect 图层取 `--latency` | 实际选 100 还是 120；Mac 当前 Hz；头显合成周期（基线两层 `RemoteDisplay` 均为 11,111,111 ns≈90 Hz）；逐帧时间戳是否有效（基线 18 个相关图层中 0 层有有效实际呈现时间戳，见 QA `Q4-three-display-present.json`）；卡帧间隔分布；主观卡顿 |  |
| B4 | Mac 后置雷雳 5 → 全功能/雷电 USB-C 线 → 坞 `USB-C IN`（先核对该口与「USB-C 数据侧」是否同一物理插座及丝印）；坞键切 USB-C；目标原生 DP Alt 4K60/4K90 | 两种结果都要如实记录：① Mac 枚举到物理 DP 屏（有 EDID/模式、HPD 高、`LaneCount>0`、`LinkRate` 非零）= 原生 DP 视频成立；② 复现 2026-12-04 基线：仅三块 `PICO Streaming Display` 4K90 虚拟屏、USB 3 协商 10 Gb/s、HPD 低、活动通道 0 = 该档实际走路径 B 数据。另核对 DP lane 复用是否使 USB 回落到 480 M/5 G | `bash dp-preflight.sh B4-usbc-before/after`；`system_profiler SPUSBDataType`；`ioreg -l -w0`（查 `AppleDCPDPTXRemotePort`、`LaneCount`、`LinkRate`、`UsbLinkSpeed`）；`spacepro mac display-check --stream-status --json` | 坞 C 口丝印与数量；线规格文字（全功能/雷电/速率）；切档到稳定耗时（基线 235–362 s 稳定）；物理屏有无；EDID 名称/模式；DP lane 数与每 lane 速率；HPD 电平；USB 协商速率；三虚拟屏像素/Hz；头显输入来源 |  |
| B5 | Mac 后置雷雳 5 → USB-C 转 DP 视频线（须支持 DP Alt，优先 DP1.4 规格）→ 坞 `DP IN`；坞键切 DP；目标先 4K60、稳定后再试 4K90 HDR（分两次记录，每次只改一个变量） | 官方口径坞三路输入最高接收 4K90、P3 广色域、10-bit、HDR10（《坞指南》§1、§3.4 引 PICO 产品页）；Mac→坞 DP IN 本机从未测，官方上限不是本行列预期值。切档稳定后 Mac 应把坞 DP 接收端枚举为物理屏；若 4K90 不可选，记录 EDID 实际声明的最高模式、DP 链路速率/lane/DSC，再判根因 | 接线后切档前先 `bash dp-preflight.sh B5-before` 留切前基线；切档稳定后 `bash dp-preflight.sh B5-after`；`spacepro mac display-check --json`；头显 `adb -s <T> shell dumpsys display` 与 `exec-out screencap -p` | 转接线/DP 线规格文字（不记序列号）；坞 DP 口丝印；切档等待秒数；枚举名/像素/精确 Hz/HDR/色深；DP `LinkRate`、`LaneCount`、`DSCEnable`；EDID 块与 CTA VIC；头显外部输入画面与测试卡帧号；4K60 与 4K90 分开记录；停顿标记 |  |
| B6 | 同 B5 全部条件，仅更换一条已验证的 DP1.4 线或 USB-C→DP 转接（换线对照行） | B5 异常而 B6 正常 → 线材/转接能力问题；两行读数一致 → 指向坞 DP 接收端、EDID/固件或 Mac 输出设置，而非单线 | 同 B5；两份 `dp-preflight` 包并排比对 | 两条线/转接的规格差异；B5/B6 的模式与链路关键读数；各自证据目录；对照结论（线/坞/源） |  |
| B7 | Mac HDMI → 已确认支持 4K60 的显示器或电视直连（不经坞）；优先用 B1 同一根 HDMI 线、同一 Mac HDMI 口 | 直连达成 4K60 → Mac 源端与该线具备 4K60 能力，B1 的 4K30 约束收敛到坞 HDMI 接收/EDID 透传/固件；直连也仅 4K30 → 继续查 Mac 输出设置、线材与对端输入口 | `spacepro mac display-check --json`；`system_profiler SPDisplaysDataType`；`ioreg -l -w0`；对端 OSD 模式人工抄录或拍照（照片不入公开仓） | 对端型号与实际输入口；OSD 报告的分辨率@刷新率/HDR；Mac 枚举值；线材；与 B1 的逐项对照结论 |  |
| B8 | Mac 雷雳/C → USB-C 数据线（非纯充电线）→ PICO 外置计算盒 C 口直连（不经坞）；建立 PICO 互联有线桌面；目标虚拟屏 ≥60/90 | 应建立互联虚拟屏并读到 ≥60/90 模式，作为路径 B 的无坞基线。交接线索称 2026-12-03 雷雳/USB-C 直连曾读到至少 60 Hz、可能 90 Hz（`docs/handoff/GAPS_connectivity.md` P07；Q19 见 `docs/handoff/INTENT_GAPS_20261204.md`），但原始读数检索尚未闭环；本行完成前该线索标「待核」，不得作为基线数字引用 | `spacepro mac display-check --stream-status --json`；`system_profiler SPUSBDataType`；采集脚本显式 `ADB_SERIAL=<USB 序列号或 127.0.0.1:15555>` | 数据线规格；计算盒 C 口接线；PICO 互联与头显固件版本；虚拟屏像素/Hz；USB 协商速率；编码区间帧数/时长/主动丢帧；动态卡帧号；停顿标记 |  |
| B9 | Windows 主机（现场为 RTX 4070 Ti 级独显）DP 口 → DP1.4 线 → 坞 `DP IN`；坞键切 DP；Windows「设置→系统→显示」与 `dxdiag` 枚举；头显进入外部视频输入确认 | Windows 应枚举到坞显示器并可选 4K60/4K90 HDR（官方目标）。2026-12-04 现场 Windows DP 线已插入但未切换选用、无枚举证据（《坞指南》§5.1 W1、Q17）。Agent 不操作 Windows，由使用者在 Windows 与坞键上操作；Mac 侧经 ADB 只读核验头显画面 | Windows 侧人工：显示设置、`dxdiag`（保存导出）；Mac 采集机：`adb -s <T> shell dumpsys display`、`adb -s <T> exec-out screencap -p > B9-headset.png`、`bash cadence-capture.sh mark B9` | Windows 版本；GPU 型号与驱动版本；dxdiag 设备名/模式/驱动日期；分辨率@Hz/HDR/色深；显卡控制面板报告的 DP 链路速率/lane（人工）；切档等待；头显截图脱敏文件名与 PNG 校验；停顿 |  |
| B10 | Windows GPU HDMI（RTX 4070 Ti 为 HDMI 2.1 级）→ HDMI 线 → 坞 `HDMI IN`；目标 4K60 | Windows 源若能选 4K60 而 Mac B1 仅 4K30 → 差异在源端/线/EDID 缓存或 Mac 设置；Windows 同样锁 4K25/30 → 坞 HDMI 接收端/固件的共性约束。第三方调研有游戏主机经坞拉满 4K 的社区口径（《坞指南》§3.1 引 `research/claude-sweep/bili-space-pro.md`），仅作旁证，不作本机结论 | 同 B9 的 Windows 记录与头显只读核验；Mac 侧 `dp-preflight.sh B10-win-hdmi`（采 Mac 上 ADB/系统快照，Windows 链路以 Windows 记录为准） | Windows 显示模式与 EDID/链路（如显卡面板可读）；与 B1 并排对照；HDCP/HDR 状态；结论指向（源/线/坞） |  |
| B11 | Windows 主板/笔记本 USB-C（支持 DP Alt）或 USB-C→DP 转接 → 全功能 C 线 → 坞 `USB-C IN`；目标 4K60/90 | 核对 Windows 是否枚举原生物理显示器及其刷新率/链路；与 B4（Mac 同口）跨源对照 C 口 DP Alt 成立所需的线、固件与模式条件 | Windows 显示设置/dxdiag；头显 `dumpsys display`/截图；Mac 侧采集包 | 源 C 口视频输出能力；线缆规格；枚举模式；DP lane/速率；与 B4 异同；若台式独显无 C 口，记录所用转接 |  |
| B12 | 游戏主机 HDMI 输出 → HDMI 线 → 坞 `HDMI IN`；掌机/支持视频输出的设备 → 全功能 C-to-C → 坞 `USB-C IN`（或经主机底座 HDMI）；记录主机输出设置与 HDCP 状态 | 主机系统设置实际报告的分辨率/刷新率/HDR 如实抄录，不套用官方 4K90 上限；若 HDCP 导致黑屏，记录现象并在主机侧切换 HDCP 设置做对照——官方坞系统级输入管线是否同样要求关 HDCP 待本行实测（《坞指南》§9 第 7 条）。测试画面用主机系统界面或内置测试图案，不使用任何第三方游戏/影视内容名称 | 主机显示设置（人工抄录/拍照）；Mac 侧 `adb -s <T> shell dumpsys display`、`logcat` 时间窗、`exec-out screencap`；必要时短跑 `cadence-capture.sh 60` | 主机型号与系统版本（不记账号/昵称）；输出分辨率@Hz；HDR/色深；HDCP 开关；坞档与指示灯；黑屏/花屏/重锁/延迟现象；证据文件命名 |  |
| B13 | 由使用者授权升级坞固件、PICO 互联桌面端与头显固件到最新后，用与 B1、B5、B9 完全相同的接线和命令重测三行 | 若升级后模式/链路提升（如 HDMI 出现 4K60、DP 出现 4K90），旧结果可归因固件/批次差异；若读数不变，排除「仅固件」单一因素。升级前必须先存版本基线，升级动作本身不在本方案脚本内 | 升级前：`spacepro --version`、`adb -s <T> shell getprop ro.build.version.release` 等只读属性、各行 `dp-preflight`；升级后原样重跑 B1/B5/B9 | 升级前后各组件版本号与时间；升级来源/方式；B1/B5/B9 新旧读数与证据目录对照；升级后首次切换重建耗时 |  |
| B14 | 三屏动态计数卡对时专项：浏览器打开 [`../../examples/display-cadence/index.html`](../../examples/display-cadence/index.html) 为三个独立窗口分拖三块桌面并选屏幕 1/2/3；四场景依次「仅有线坞输入 / 仅 1 块虚拟屏 / 2 块虚拟屏 / 3 块虚拟屏」，每场景 60–120 s；全程运行 §4 的 `cadence-capture.sh` | 每屏帧号持续递增、卡面毫秒时钟走动；每次 1–2 s 停顿都留下测试卡标记与三侧时间窗；采集包能把 Mac 卡帧/卡时钟、Mac 编码区间、头显 SurfaceFlinger/logcat、链路快照对齐到同一时间轴。本专项目标不是证明无停顿，而是让每次停顿能定位到「最早停止递增的帧号」所在环节 | `cadence-capture.sh`（并行采 `display-check --stream-status`、SF latency、logcat、system_profiler/ioreg、时钟锚）；测试卡「标记刚才的卡顿」按钮；`cadence-capture.sh mark <标签>` | 场景号与接线/坞档；起止 ISO 毫秒；每屏帧号与卡面时钟；标记列表（时间/屏/帧/卡状态）；头显时钟偏移；SF 周期与三元组有效行数；logcat 事件；编码 FPS/丢帧；链路快照；停顿期间声音与指针状态 |  |

> 编写时本机状态备注（2026-12-04 13:22 只读核对，不属于任何 B 行结果）：`spacepro mac display-check --json` 返回 1 块 `likely_physical` 屏，3840×2160、当前 120 Hz，同像素可选 24/25/30/50/60/100/120；`system_profiler SPDisplaysDataType` 显示对端名称为 `LG TV SSCR2`。这与《三屏现场记录》中坞 HDMI 档那份「4K 仅 25/30、EDID 名 `AORUS FO32U2P`」的画像不同，说明编写时刻 Mac 不在该坞 HDMI 链路上；该 LG 显示设备可作为 B7 的现成直连对照候选，但物理接线是否直连 Mac 必须现场核对，不得直接填入 B7 结果。

---

## 3. DP 预检步骤（B5/B6/B4/B9/B10/B11 通用；只读、不切换）

### 3.1 三个采样时点

预检脚本本身不操作坞键和显示设置；切换由使用者完成，脚本在每个时点各跑一次、用标签区分：

1. **T0 切档前**：线已插好、坞供电正常，但坞实体键仍在原档位（如 HDMI）。跑 `bash dp-preflight.sh B5-before`，固定切前显示清单与链路基线。
2. **T1 切档稳定后**：使用者按一次坞实体键切到目标档（DP 或 USB-C），等待枚举重建。判稳标准：`spacepro mac display-check --json` 连续两次（间隔约 10 s）屏数、像素、刷新率一致；HDMI→USB-C 历史重建约 235 s 才稳定（《坞指南》§3.2），DP 档耗时无基线，按实际记录。跑 `bash dp-preflight.sh B5-after`。
3. **T2 改模式后**：在 macOS「系统设置 → 显示器」选择目标模式（如 4K60、再 4K90），等 10–20 s，分别跑 `bash dp-preflight.sh B5-4k60`、`B5-4k90`。每次只改一个变量。

Windows 行（B9–B11）的 Windows 侧枚举用显示设置/`dxdiag` 人工记录（《坞指南》§5.1）；同一硬件窗口内 Mac 采集机仍可运行本脚本留存 Mac 侧时间线，并经 ADB 采集头显侧（§4）。

### 3.2 预检脚本（保存为仓库外 `dp-preflight.sh`，`bash -n` 自检后使用）

```bash
#!/usr/bin/env bash
# dp-preflight.sh — 扩展坞输入链路只读预检（macOS）
# 只读：不按坞键、不改显示模式、不写设备、不访问头显。
# 用法：bash dp-preflight.sh <标签>
# 产物：${EVD:-$HOME/Downloads/PICO-DOCK-QA}/dp-preflight/<时间戳>-<标签>/
set -u
LABEL="${1:-preflight}"
STAMP="$(python3 -c 'import datetime; d=datetime.datetime.now().astimezone(); print(d.strftime("%Y%m%d-%H%M%S")+"-%03d"%(d.microsecond//1000))')"
EVD="${EVD:-$HOME/Downloads/PICO-DOCK-QA}"
OUT="$EVD/dp-preflight/$STAMP-$LABEL"
mkdir -p "$OUT"

# 脱敏过滤器：头显序列号与 IPv4 地址替换为占位符（证据原始包仍在仓库外）
redact() {
  sed -E -e 's/PB3110[A-Z0-9]{6,}/PB3110****/g' \
         -e 's/([0-9]{1,3}\.){3}[0-9]{1,3}/<ipv4>/g'
}

{
  echo "label=$LABEL"
  python3 -c 'import datetime;print("started_local="+datetime.datetime.now().astimezone().isoformat(timespec="milliseconds"))'
  echo "uname=$(uname -s) $(uname -r) $(uname -m)"
  sw_vers 2>&1
  echo "spacepro_path=$(command -v spacepro || true)"
  spacepro --version 2>&1 || true
  echo "localtime=$(readlink /etc/localtime || true)"
  echo "sntp_readonly_query:"
  sntp -t 4 time.apple.com 2>&1 | head -3 || true
} | redact > "$OUT/00-environment.txt" 2>&1

# 各屏模式与近 30 秒串流编码区间（CLI 默认脱敏）
spacepro mac display-check --json > "$OUT/10-display-check.json" 2>"$OUT/10-display-check.err" || true
spacepro mac display-check --stream-status --json > "$OUT/11-stream-status.json" 2>"$OUT/11-stream-status.err" || true

# 系统清单与 IORegistry 全量快照（EDID/DP/USB 链路的原始来源）
system_profiler SPDisplaysDataType > "$OUT/20-system-profiler-displays.txt" 2>&1 || true
system_profiler SPUSBDataType     > "$OUT/21-system-profiler-usb.txt"     2>&1 || true
ioreg -l -w0 > "$OUT/30-ioreg-full.txt" 2>&1 || true
ioreg -l -w0 2>/dev/null \
  | grep -E '"(LinkRate|LaneCount|UsbLinkSpeed|FRLRate|DSCEnable|CurrentColorMode|PixelEncoding|DisplayProductName|IODisplayEDID|ActiveTimingModeID)"' \
  > "$OUT/31-link-keys.txt" || true

# 最近 10 分钟 WindowServer 日志（只读；统一日志对私有字段可能不返回，空文件也算一种结果）
log show --last 10m --style compact --predicate 'process == "WindowServer"' \
  > "$OUT/40-log-windowserver-10m.txt" 2>&1 || true

{
  for f in 00-environment.txt 10-display-check.json 11-stream-status.json \
           20-system-profiler-displays.txt 21-system-profiler-usb.txt \
           30-ioreg-full.txt 31-link-keys.txt 40-log-windowserver-10m.txt; do
    if [ -s "$OUT/$f" ]; then printf 'OK   %-38s %s bytes\n' "$f" "$(wc -c < "$OUT/$f" | tr -d ' ')";
    else printf 'EMPTY %s\n' "$f"; fi
  done
} | tee "$OUT/01-collect-check.txt"

( cd "$OUT" && find . -type f ! -name sha256.txt -print0 | xargs -0 shasum -a 256 > sha256.txt )
echo "DP preflight bundle: $OUT"
```

脚本自检：`bash -n dp-preflight.sh`（本文件内嵌版本已按 bash 3.2 兼容语法编写，不使用关联数组与 `mapfile`）。

### 3.3 预检读数怎么判

| 产物 | 关键字段 | 判读要点与基线对照 |
| --- | --- | --- |
| `10-display-check.json` | `data.displays[].kind`（`physical`/`likely_physical`/虚拟）、`pixels`、`refresh_hz`、`looks_like`、`hz_at_current_pixels`、`mode_list_available`、`status` | T1/T2 与 T0 比对：B5 成功候选应出现一块新的物理屏且 4K 像素下含 60/90 Hz；两块 `PICO Streaming Display` 虚拟屏即使 90 Hz 也不等于 DP IN 原生视频（《MAC_DISPLAY_CHECK.md》）。`status` 为 `partial`/`no_displays` 时按 `note` 与 stderr 排查 |
| `20-system-profiler-displays.txt` | 显示器名称、`Resolution`、`UI Looks like ... @Hz`、`Main Display`、`Online`、`Television` | 2026-12-04 HDMI 基线在此链路读到 3840×2160@29.999 与 HDR；编写时刻本机直连对端显示为 `LG TV SSCR2` 4K@120（见 §2 表后备注），两者 EDID 画像不同，不能混用 |
| `31-link-keys.txt` / `30-ioreg-full.txt` | `LinkRate`、`LaneCount`、`AppleDCPDPTXController`、`AppleDCPDPTXRemotePort`、`AppleATCDPAltModePort`、`UsbLinkSpeed`、`FRLRate`、`DSCEnable` | DP 档重点看远端端口节点是否存在、lane 数与链路速率非零；B4 基线为 HPD 低、活动通道 0、接收端 0、USB 3 协商 10 Gb/s（《坞指南》§3.2）。IORegistry 中速率字段的数值单位随节点上下文不同，记录原始键值并附节点路径，不在本方案中换算或臆测（单位标「待核」） |
| EDID 深度字段 | 128 字节块校验、CTA VIC、HDMI VSDB TMDS 时钟、SCDC 寄存器、DisplayID 槽 | 2026-12-04 HDMI 证据 `~/Downloads/PICO-XR-QA-2026-12-04/显示与卡顿/HDMI协商.json` 记录：3 个 128 B 块校验通过、4K 仅 VIC 94/95、TMDS 上限 340 MHz、SCDC 只读 0x54 得 `FRL_RATE=0`、三通道锁定；其 `physical_sink` 还记录内部桥上游为 DP 4 lane × 8.1 Gbps（HBR3）、下游 HDMI。该解析经 LinuxTV v4l-utils 1.32.0 `edid-decode` 独立交叉验证（来源见该 JSON `sources`）。B5 的 DP EDID 按同一字段口径记录；深度解析器不在本仓，现场如需复跑须自行准备并先离线核对，本文件不虚构其命令 |
| `40-log-windowserver-10m.txt` | 显示重配置、模式切换、热插拔相关事件与时间戳 | 用于把 T1/T2 的枚举变化与 Mac 日志时间对齐；若为空，改用 §4 的时间窗 `log show --start ... --end ...` 补采 |

预检结论只回答「Mac 侧是否枚举到目标输入、模式与链路读数是什么」；头显是否真正收到并呈现该信号，由 §4 三侧采集与 B 行头显记录闭环。

---

## 4. 三侧（头显 / Mac / 显示器链路）对时采集操作手册

对应 Q16 的 `cadence-capture.sh` 采集包要求：在停顿窗口并行采 `spacepro mac display-check --stream-status`、SurfaceFlinger latency、`logcat` 时间窗、`system_profiler`/IORegistry 链路快照与三侧时钟锚，输出带本地时间戳的脱敏包。下面给出可直接保存运行的脚本全文与操作 SOP。

### 4.1 三个时钟域与对时锚点

| 侧 | 时钟/时间来源 | 采集方式 | 精度与边界 |
| --- | --- | --- | --- |
| Mac | macOS 墙钟（系统网络时间） | 脚本用 Python 取 ISO 毫秒与 epoch 毫秒；`sntp -t 4 time.apple.com` 只读查偏移（编写时本机查询成功，偏移为毫秒级；现场以包内 `00-environment.txt` 为准） | 主时间轴；所有 Mac 产物文件名带 epoch 毫秒 |
| 头显 | Android 墙钟 + 内核单调时间 | `adb shell 'date +%s; date "+%Y-%m-%dT%H:%M:%S%z"; cat /proc/uptime; getprop persist.sys.timezone'` | 墙钟秒级（不依赖 toybox 的 `%N` 扩展，避免格式不支持）；`/proc/uptime` 为百分秒单调时钟，用于映射 SurfaceFlinger 的 ns 时间戳域；Mac 与设备读数在同一次 adb 调用前后各打一个 Mac epoch 毫秒，给出配对区间 |
| 显示器/坞链路 | 坞与显示器没有可经 Mac 读取的独立时钟 | 链路状态由 macOS 以 Mac 时间戳记录：`system_profiler`、`ioreg` 快照、`log show` 时间窗、`display-check` 采样时刻 | 链路事件对齐到 Mac 轴；EDID/链路读数是状态快照而非事件流，切换/重锁时刻靠 §3 的 T0/T1/T2 与日志窗夹逼 |
| 共同视觉锚 | 测试卡卡面的 Mac 本地毫秒时钟 + 每屏帧号 | 卡面时钟由浏览器 `Date.now()` 渲染（[`../../examples/display-cadence/index.html`](../../examples/display-cadence/index.html) 第 59、89、112 行）；头显截图 `screencap` 中能读到同一卡面时钟与帧号 | 这是跨路径 A/B 的关键对齐：卡面时间是 Mac 渲染时刻，头显截图文件由 Mac 侧 adb 落盘并带 Mac 时间；两者差值覆盖采集→编码/管线→传输→解码→呈现→截图的总链路。帧级对齐以「同一帧号在 Mac 卡与头显截图中出现」为准 |

重要边界（来自已有证据，不夸大）：2026-12-04 的 Q4 探针（QA 目录 `q4-three-display-latency.py`，只读 `dumpsys SurfaceFlinger --list` 加最多两层 `--latency`）在 18 个 PICO Connect 相关图层中取得 0 层有效实际呈现时间戳，两层 `RemoteDisplay` 仅返回 11,111,111 ns 刷新周期（`Q4-three-display-present.json`、《三屏现场记录》第 47 行）。因此本手册不承诺直接算出每屏呈现帧率；若现场 SF triplet 仍无有效行，以测试卡帧号序列 + 头显截图序列作为呈现侧证据，并在报告中标「逐帧呈现时间戳不可得（待核厂商限制）」。

### 4.2 证据包目录结构

脚本默认写入 `$HOME/Downloads/PICO-DOCK-QA/cadence/<时间戳>-<场景>/`（可用 `EVD` 环境变量改到既有 QA 目录，如 `~/Downloads/PICO-XR-QA-2026-12-04` 下新建子目录）：

```text
<bundle>/
  manifest.txt                 场景、时长、版本、adb devices（脱敏）、选定 transport
  .capture.env                 本次 ADB_SERIAL/SCENE（仓库外本地文件，含真实 serial 时勿入仓）
  clock/anchor-start.txt       开始时 Mac/头显时钟配对
  clock/anchor-end.txt         结束时配对
  clock/end-time.txt           结束 ISO/epoch 与停止原因
  mac/display-check-NNNN-<ms>.json        每 2 s 一次全量 display-check
  mac/stream-status-NNNN-<ms>.json        每 10 s 一次 stream-status
  mac/log-windowserver-window.txt         采集窗结束后 log show 时间窗
  link/sysprofiler-displays-NN-<ms>.txt  每 15 s 显示清单
  link/link-keys-NN-<ms>.txt              每 15 s 链路键值摘要
  link/sysprofiler-displays-end.txt、link/ioreg-full-end.txt
  headset/logcat-threadtime.txt           全程 logcat -v threadtime 流式
  headset/sf-list-start.txt、sf-layers.txt
  headset/clock-samples.txt               每 10 s 设备 date/uptime
  headset/sf-latency-N-<alias>.txt        每 10 s 各候选图层 latency 原始三元组
  headset/dumpsys-display-end.txt、shot-end.png(+ .file.txt)
  markers/<时间戳>-<标签>/                 每次卡顿的突发快照（mark 模式）
  sha256.txt                              全包文件校验
```

### 4.3 开始前准备（操作者，约 5 分钟）

1. 确认工具：`command -v adb spacepro system_profiler ioreg log screencapture python3 tar shasum bash`；`spacepro --version`（编写基线 0.3.0）。
2. 确认头显 ADB 在线：`adb devices -l`。多 transport（USB 序列号、`127.0.0.1:15555`、`<headset-ip>:5555` 可能同时存在）时，采集命令用 `ADB_SERIAL` 显式指定；日常主线推荐 tailcat 回环 `127.0.0.1:15555`，关键帧采集优先 USB 序列号（《对等性 Runbook》§2 端口表、§6 坑位表第 3 条）。脚本在未指定时自动选 `127.0.0.1:15555`，否则取第一个 `device`。
3. 头显已唤醒、电量 >30% 或接 PD；进入本次要测的输入：路径 A 选头显内「外部视频输入」对应坞档位，路径 B 确认头显前台是 PICO 互联且目标桌面在订阅中。休眠态 `screencap` 会返回约 50 字节失败文本且 CLI 可能仍报 ok（《对等性 Runbook》§4.4），开始前由使用者戴机或按电源键唤醒，脚本结束会用 `file` 核验 PNG。
4. 把 [`../../examples/display-cadence/index.html`](../../examples/display-cadence/index.html) 下载到 Mac，用浏览器开 1–3 个独立窗口分别拖到目标桌面，每个窗口用页面上的屏幕选择器选屏幕 1/2/3；确认卡面时钟走动、帧号递增、点「标记刚才的卡顿」能生成带时间/屏号/帧号的标记。该测试卡已于 2026-12-04 通过无头离线验收（帧推进、暂停冻结、标记保留原屏与暂停态、注入 1216 ms 间隙被准确报告，证据 `~/Downloads/PICO-XR-QA-2026-12-04/显示与卡顿/三屏卡顿复测-离线验收.json`）。
5. 按 B14 四场景准备：每场景固定接线与坞档，建议时长 120 s（脚本默认）；场景切换间按 §3.1 跑对应 `dp-preflight.sh` 并等重建稳定。

### 4.4 采集脚本 `cadence-capture.sh`（全文）

保存为仓库外 `cadence-capture.sh`，先 `bash -n cadence-capture.sh` 自检。脚本兼容 macOS 自带 bash 3.2 与 Homebrew bash 5.x；所有设备命令只读。

```bash
#!/usr/bin/env bash
# cadence-capture.sh — 头显 / Mac / 显示器链路三侧对时只读采集
# 采集：ADB_SERIAL=127.0.0.1:15555 SCENE=B14-3virtual bash cadence-capture.sh 120
# 标记：另开终端  bash cadence-capture.sh mark B14-screen2
# 只读承诺：不执行 logcat -c、settings put、input、install、reboot；adb 仅 devices/shell/logcat/exec-out。
set -u

STATE_DIR="${TMPDIR:-/tmp}/cadence-capture-state"
mkdir -p "$STATE_DIR"
POINTER="$STATE_DIR/latest"

now_iso() { python3 -c 'import datetime;print(datetime.datetime.now().astimezone().isoformat(timespec="milliseconds"))'; }
now_ms()  { python3 -c 'import time;print(int(time.time()*1000))'; }
stamp()   { python3 -c 'import datetime; d=datetime.datetime.now().astimezone(); print(d.strftime("%Y%m%d-%H%M%S")+"-%03d"%(d.microsecond//1000))'; }

redact() {
  sed -E -e 's/PB3110[A-Z0-9]{6,}/PB3110****/g' \
         -e 's/([0-9]{1,3}\.){3}[0-9]{1,3}/<ipv4>/g'
}

# ---------- mark 模式：对正在进行的采集打一次故障突发快照 ----------
if [ "${1:-}" = "mark" ]; then
  LABEL="${2:-mark}"
  if [ ! -f "$POINTER" ]; then echo "未找到运行中的采集状态 $POINTER" >&2; exit 2; fi
  OUT="$(cat "$POINTER")"
  if [ ! -f "$OUT/.capture.env" ]; then echo "缺少 $OUT/.capture.env" >&2; exit 2; fi
  # shellcheck disable=SC1090
  . "$OUT/.capture.env"
  M="$OUT/markers/$(stamp)-$LABEL"
  mkdir -p "$M"
  { echo "mark_label=$LABEL"; echo "mac_iso=$(now_iso)"; echo "mac_epoch_ms=$(now_ms)"; } > "$M/00-mark-time.txt"

  spacepro mac display-check --json > "$M/10-display-check.json" 2>"$M/10-display-check.err" || true
  spacepro mac display-check --stream-status --json > "$M/11-stream-status.json" 2>"$M/11-stream-status.err" || true
  system_profiler SPDisplaysDataType > "$M/20-sysprofiler-displays.txt" 2>&1 || true
  ioreg -l -w0 > "$M/30-ioreg-full.txt" 2>&1 || true

  if [ -n "${ADB_SERIAL:-}" ] && command -v adb >/dev/null 2>&1; then
    {
      echo "mac_epoch_ms_before=$(now_ms)"
      adb -s "$ADB_SERIAL" shell 'date +%s; date "+%Y-%m-%dT%H:%M:%S%z"; cat /proc/uptime; getprop persist.sys.timezone' 2>&1
      echo "mac_epoch_ms_after=$(now_ms)"
    } | redact > "$M/40-headset-clock.txt" 2>&1 || true
    adb -s "$ADB_SERIAL" shell dumpsys display > "$M/41-dumpsys-display.txt" 2>&1 || true
    adb -s "$ADB_SERIAL" shell dumpsys SurfaceFlinger > "$M/42-surfaceflinger.txt" 2>&1 || true
    adb -s "$ADB_SERIAL" shell dumpsys SurfaceFlinger --list > "$M/43-sf-list.txt" 2>&1 || true
    grep -E 'RemoteDisplay|picostreamassistant' "$M/43-sf-list.txt" \
      | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' | sort -u | head -4 > "$M/44-sf-layers.txt" || true
    i=0
    while IFS= read -r layer; do
      [ -z "$layer" ] && continue
      i=$((i+1))
      qlayer="${layer//\'/\'\\\'\'}"
      adb -s "$ADB_SERIAL" shell "dumpsys SurfaceFlinger --latency '$qlayer'" \
        > "$M/45-sf-latency-$i.txt" 2>&1 || true
      printf '%s\n' "$layer" > "$M/45-sf-latency-$i.layer.txt"
    done < "$M/44-sf-layers.txt"
    adb -s "$ADB_SERIAL" exec-out screencap -p > "$M/50-headset-screen.png" 2>/dev/null || true
    file "$M/50-headset-screen.png" > "$M/50-headset-screen.file.txt" 2>&1 || true
  fi

  for d in 1 2 3; do
    screencapture -x -D "$d" "$M/60-mac-display-$d.png" 2>/dev/null || true
  done
  ( cd "$M" && find . -type f ! -name sha256.txt -print0 | xargs -0 shasum -a 256 > sha256.txt )
  echo "marker bundle: $M"
  exit 0
fi

# ---------- 采集模式 ----------
DURATION="${1:-120}"
SCENE="${SCENE:-B14}"
ADB_SERIAL="${ADB_SERIAL:-}"
EVD="${EVD:-$HOME/Downloads/PICO-DOCK-QA}"
OUT="$EVD/cadence/$(stamp)-$SCENE"
mkdir -p "$OUT/clock" "$OUT/mac" "$OUT/link" "$OUT/headset" "$OUT/markers"
printf '%s\n' "$OUT" > "$POINTER"
printf 'ADB_SERIAL="%s"\nSCENE="%s"\n' "$ADB_SERIAL" "$SCENE" > "$OUT/.capture.env"

if [ -z "$ADB_SERIAL" ] && command -v adb >/dev/null 2>&1; then
  if adb devices 2>/dev/null | grep -q '^127\.0\.0\.1:15555[[:space:]]*device'; then
    ADB_SERIAL=127.0.0.1:15555
  else
    ADB_SERIAL="$(adb devices 2>/dev/null | awk '$2=="device"{print $1; exit}')"
  fi
  printf 'ADB_SERIAL="%s"\nSCENE="%s"\n' "$ADB_SERIAL" "$SCENE" > "$OUT/.capture.env"
fi

{
  echo "scene=$SCENE"; echo "duration_s=$DURATION"
  echo "started_local=$(now_iso)"; echo "started_epoch_ms=$(now_ms)"
  echo "uname=$(uname -s) $(uname -r) $(uname -m)"; sw_vers 2>&1
  echo "spacepro=$(spacepro --version 2>&1 || true)"
  echo "adb_devices:"; adb devices -l 2>&1 | redact
  echo "adb_serial_pinned=${ADB_SERIAL:-<none>}"
} > "$OUT/manifest.txt" 2>&1

clock_anchor() {
  local tag="$1"
  {
    echo "tag=$tag"; echo "mac_iso=$(now_iso)"; echo "mac_epoch_ms=$(now_ms)"
    if [ -n "$ADB_SERIAL" ] && command -v adb >/dev/null 2>&1; then
      adb -s "$ADB_SERIAL" shell 'date +%s; date "+%Y-%m-%dT%H:%M:%S%z"; cat /proc/uptime; getprop persist.sys.timezone' 2>&1
      echo "mac_epoch_ms_after=$(now_ms)"
    fi
  } | redact
}
clock_anchor start > "$OUT/clock/anchor-start.txt"

PIDS=()
STOP=0
trap 'STOP=1' INT TERM

# 采集器 1：Mac 各屏模式，每 2 s
(
  n=0; end=$((SECONDS + DURATION))
  while [ "$SECONDS" -lt "$end" ]; do
    n=$((n+1))
    spacepro mac display-check --json > "$OUT/mac/display-check-$(printf '%04d' "$n")-$(now_ms).json" 2>/dev/null || true
    sleep 2
  done
) & PIDS+=("$!")

# 采集器 2：串流订阅与编码区间，每 10 s
(
  n=0; end=$((SECONDS + DURATION))
  while [ "$SECONDS" -lt "$end" ]; do
    n=$((n+1))
    spacepro mac display-check --stream-status --json > "$OUT/mac/stream-status-$(printf '%04d' "$n")-$(now_ms).json" 2>/dev/null || true
    sleep 10
  done
) & PIDS+=("$!")

# 采集器 3：显示器清单与链路键值，每 15 s
(
  n=0; end=$((SECONDS + DURATION))
  while [ "$SECONDS" -lt "$end" ]; do
    n=$((n+1))
    system_profiler SPDisplaysDataType > "$OUT/link/sysprofiler-displays-$(printf '%02d' "$n")-$(now_ms).txt" 2>&1 || true
    ioreg -l -w0 2>/dev/null | grep -E '"(LinkRate|LaneCount|UsbLinkSpeed|FRLRate|DSCEnable|DisplayProductName|ActiveTimingModeID)"' \
      > "$OUT/link/link-keys-$(printf '%02d' "$n")-$(now_ms).txt" || true
    sleep 15
  done
) & PIDS+=("$!")

# 采集器 4：头显 logcat 流式 + SF 图层 latency/时钟，每 10 s
if [ -n "$ADB_SERIAL" ] && command -v adb >/dev/null 2>&1; then
  adb -s "$ADB_SERIAL" shell dumpsys SurfaceFlinger --list > "$OUT/headset/sf-list-start.txt" 2>&1 || true
  grep -E 'RemoteDisplay|picostreamassistant' "$OUT/headset/sf-list-start.txt" \
    | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' | sort -u | head -3 > "$OUT/headset/sf-layers.txt" || true
  adb -s "$ADB_SERIAL" logcat -v threadtime > "$OUT/headset/logcat-threadtime.txt" 2>&1 &
  PIDS+=("$!")
  (
    n=0; end=$((SECONDS + DURATION))
    while [ "$SECONDS" -lt "$end" ]; do
      n=$((n+1)); ts="$(now_ms)"
      { echo "sample=$n mac_epoch_ms=$ts";
        adb -s "$ADB_SERIAL" shell 'date +%s; cat /proc/uptime' 2>&1;
      } | redact >> "$OUT/headset/clock-samples.txt"
      while IFS= read -r layer; do
        [ -z "$layer" ] && continue
        alias="$(printf '%s' "$layer" | shasum -a 256 | cut -c1-12)"
        qlayer="${layer//\'/\'\\\'\'}"
        adb -s "$ADB_SERIAL" shell "dumpsys SurfaceFlinger --latency '$qlayer'" \
          > "$OUT/headset/sf-latency-${n}-${alias}.txt" 2>&1 || true
      done < "$OUT/headset/sf-layers.txt"
      sleep 10
    done
  ) & PIDS+=("$!")
fi

# 主等待：每秒检查中断标志
i=0
while [ "$i" -lt "$DURATION" ] && [ "$STOP" -eq 0 ]; do sleep 1; i=$((i+1)); done

for p in "${PIDS[@]:-}"; do [ -n "$p" ] && kill "$p" 2>/dev/null || true; done
wait 2>/dev/null || true
trap - INT TERM

clock_anchor end > "$OUT/clock/anchor-end.txt"
system_profiler SPDisplaysDataType > "$OUT/link/sysprofiler-displays-end.txt" 2>&1 || true
ioreg -l -w0 > "$OUT/link/ioreg-full-end.txt" 2>&1 || true
log show --last "$((DURATION + 30))s" --style compact --predicate 'process == "WindowServer"' \
  > "$OUT/mac/log-windowserver-window.txt" 2>&1 || true
if [ -n "$ADB_SERIAL" ] && command -v adb >/dev/null 2>&1; then
  adb -s "$ADB_SERIAL" shell dumpsys display > "$OUT/headset/dumpsys-display-end.txt" 2>&1 || true
  adb -s "$ADB_SERIAL" exec-out screencap -p > "$OUT/headset/shot-end.png" 2>/dev/null || true
  file "$OUT/headset/shot-end.png" > "$OUT/headset/shot-end.file.txt" 2>&1 || true
fi
{ echo "ended_local=$(now_iso)"; echo "ended_epoch_ms=$(now_ms)";
  echo "stop_reason=$([ "$STOP" -eq 1 ] && echo interrupted || echo duration_complete)"; } > "$OUT/clock/end-time.txt"

( cd "$OUT" && find . -type f ! -name sha256.txt -print0 | xargs -0 shasum -a 256 > sha256.txt )
echo "capture bundle: $OUT"
echo "stall marker (another terminal): bash $0 mark <label>"
```

运行示例（B14 三虚拟屏场景，120 秒）：

```sh
chmod +x cadence-capture.sh dp-preflight.sh   # 仅首次
ADB_SERIAL=127.0.0.1:15555 SCENE=B14-3virtual EVD="$HOME/Downloads/PICO-XR-QA-2026-12-04" \
  bash cadence-capture.sh 120
```

停顿发生时不要中断采集，另开终端执行 `bash cadence-capture.sh mark B14-screen2`（标签含场景与受影响屏），同时点测试卡上的「标记刚才的卡顿」。采集结束后脚本自动生成 `sha256.txt`；Ctrl-C 也会走收尾与打包。

### 4.5 停顿发生时的标准动作（SOP）

1. **保持现场**：不要按坞键、拔线、切窗口或重启；视线留在动态计数卡上，记住受影响的是哪块屏（卡面选择器编号）。
2. **双标记**：立即点该屏测试卡的「标记刚才的卡顿」（卡内追加 `本地时间 · 屏幕 N · 帧 F · 状态`，页面只保留最近 5 条，需同步手抄或截图）；在采集终端另开窗口执行 `bash cadence-capture.sh mark <场景>-<屏号>`，生成 `markers/` 突发包。
3. **人工记录四要素**（写进矩阵「记录项」或现场笔记）：停顿起止的 Mac 本地时间（精确到秒，最好对照卡面毫秒钟）、受影响屏编号、停顿期间声音是否继续、鼠标指针是否仍可移动；若头显内有黑屏/重连/输入切换提示，记录提示文字与持续时间。
4. **覆盖窗口**：停顿后保持采集至少 30–60 s，让 `stream-status` 的 30 s 编码区间、logcat 与链路采样覆盖故障前后；不要立刻结束场景。
5. **截图核验**：mark 包内 `50-headset-screen.png` 必须经 `file` 识别为 PNG 且分辨率正常；若 `50-headset-screen.file.txt` 显示为文本或文件仅约 50 字节，说明头显休眠或 FLAG_SECURE 拦截（《对等性 Runbook》§4.4），唤醒后补一次 mark；Mac 侧 `60-mac-display-*.png` 用 `file` 与打开核对卡面时钟/帧号。
6. **场景收尾**：脚本到时或 Ctrl-C 后检查终端打印的 bundle 路径与 `sha256.txt`；每个 B14 场景一个 bundle，命名中的 `SCENE` 用 `B14-only-wired`、`B14-1virtual`、`B14-2virtual`、`B14-3virtual` 区分。

### 4.6 三侧时间轴对齐与根因分流

按以下顺序把三个时钟域合成一条时间轴（每步都在报告中写明所用文件）：

1. **Mac 主轴**：以 `manifest.txt`、`clock/anchor-*.txt`、各文件名 epoch 毫秒与 `clock/end-time.txt` 建立会话起止区间；所有 Mac JSON/文本按文件名时间排序。
2. **头显墙钟偏移**：用 `clock/anchor-start.txt`、`anchor-end.txt` 与 `clock-samples.txt` 中「Mac epoch ms 前后包夹设备 `date +%s`」的配对，估算设备秒级时钟与 Mac 的偏移；logcat `threadtime` 行首是设备本地 `MM-DD HH:MM:SS.mmm`，按 `persist.sys.timezone` 与偏移换算到 Mac 轴。秒级偏移不足以做帧对齐时，以第 3 步视觉锚为准。
3. **视觉帧锚**：把 mark 包头显截图中的卡面时钟 `t_card` 与帧号 `F`，和 Mac 侧同一时刻的 `display-check` 采样、测试卡标记列表（或 Mac 截图 `60-mac-display-*.png`）对照；找到 Mac 卡帧号停止递增的区间与头显截图中最后一个连续帧号，二者之差就是卡顿在链路中的位置上界。
4. **呈现侧计数器**：解析 `sf-latency-*.txt`：首行是刷新周期 ns（90 Hz 面板约 11,111,111），其后每行三列依次为期望呈现、实际呈现、帧就绪时间戳（ns）。只统计第二列（实际呈现）为合理正数的行；若全部为 0/无效（Q4 基线如此），明确写「呈现侧逐帧时间戳不可得」，不得用周期值冒充实测帧率。图层名与 `44-sf-layers.txt`/`.layer.txt` 对应，分析时用 `shasum` 别名回溯，不在报告中写完整图层名以外的设备标识。
5. **编码侧**：读 mark 包 `11-stream-status.json` 与周期 `stream-status-*.json` 中各屏最近编码区间的帧数、时长、主动丢帧与请求/停止事件；静态桌面编码帧率自然趋近 0 属正常（《坞指南》§3.3），只有动态卡时段的帧率/丢帧可用于判卡顿。
6. **链路侧**：把 `link-keys-*`、`sysprofiler-displays-*` 与 `mac/log-windowserver-window.txt` 中的重配置/热插拔事件放到同一时间轴；若停顿时刻附近出现显示列表空窗、模式重协商、USB 速率变化或 `FRLRate`/链路键变化，优先按路径 A 重锁排查。

分流判据（沿用《坞指南》§7.3 决策树）：

- **只有有线坞输入屏停（B1/B2/B3/B5/B9 场景）**：对齐 Mac 显示时钟/模式通知、坞输入重锁与 EDID 重读记录、头显外部输入窗口的卡帧计数；定位在 Mac 输出 → 坞 RX → 专用视频管线 → 头显呈现中的哪一段。
- **只有某块虚拟屏停（B14 单/双/三虚拟场景）**：对齐该屏 Mac 编码区间、USB/无线传输日志、头显解码与 SF 呈现；找最早停止递增的帧号所在侧。
- **三屏同时停**：同时看 Mac 源卡计数与头显合成器；若 Mac 卡继续递增而三头显画面同停，查坞/USB 总线或头显合成；若 Mac 卡本身停（浏览器回调间隙，测试卡会报告间隔），先排除 Mac 侧负载/窗口降频。
- **严格约 60 s 周期、亚秒级微卡**：优先按 AWDL/DFS 周期跳频处理（《坞指南》§9 第 10 条、`../PITFALLS_AND_HARDWARE_BUGS.md` §2.5），与偶发 1–2 s 冻结分开归档。

### 4.7 停止、脱敏与归档

1. 原始包保留在仓库外（`~/Downloads/PICO-DOCK-QA/` 或当日 QA 目录），不要把含 `adb devices -l` 原始输出、`.capture.env`、完整 `ioreg`/logcat 的原始包直接放入公开仓。
2. 入仓或发给官方前做脱敏：脚本已对多数输出套用 `PB3110****` 与 IPv4 占位；仍需人工检查 `.capture.env`、`manifest.txt`、logcat、`adb devices` 相关文件中的序列号/IP/Wi-Fi 名称/账号信息，并对证据摘要目录运行仓内审计：`bash scripts/zero-leak-audit.sh`（在 kit 仓根目录）；对仓库外证据目录可用同等正则自查：

```sh
DIR="$HOME/Downloads/PICO-DOCK-QA"   # 替换为本次证据摘要目录
grep -RInE 'PB3110[A-Z0-9]{6,}|\b(192\.168\.[0-9]{1,3}\.[0-9]{1,3}|10\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}|172\.(1[6-9]|2[0-9]|3[01])\.[0-9]{1,3}\.[0-9]{1,3})\b|100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.[0-9]{1,3}\.[0-9]{1,3}|BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY|gh[p]_|github[_]pat_|tskey[-]' "$DIR" || echo "leak-scan-clean"
```

3. 归档建议：每场景保留 `manifest`、时钟锚、`display-check`/`stream-status` JSON、链路键摘要、SF latency 与 `sf-list`、mark 包的时间/JSON/PNG（PNG 可保留但先目视检查无个人信息）、`sha256.txt`；大体积 `logcat-threadtime.txt` 与 `ioreg-full` 可只保留故障时间窗前后片段与原始包路径索引。
4. 回填：把每行结果写入 §2 矩阵与《坞指南》§8.2、《三屏现场记录》QA 复测表；若形成给 PICO 的对时证据包，发送属对外动作，须使用者明确授权——2026-12-04 现场反馈已发官方客服且尚无工单/回复（《三屏现场记录》末节、`docs/handoff/GAPS_connectivity.md` P08），不得自动重复发送。

---

## 5. 五列根因决策表（HDMI / DP / USB-C 原生 / USB-C 数据虚拟屏 / 编码呈现）

每格用标记区分：**【证】** 已有本机或仓内证据（附出处）；**【排】** 该证据能排除的环节；**【待】** 必须由 B 行或 §4 采集补的验证。表中「停顿含义」用于 B14 后回填根因，不提前下结论。

| 判读维度 | HDMI 输入链路（路径 A：B1/B2/B3/B10/B12） | DP 输入链路（路径 A：B5/B6/B9） | USB-C 原生 DP（路径 A：B4/B11） | USB-C 数据→PICO 虚拟屏（路径 B：B4/B8/B14） | Mac 编码/传输与头显呈现（B14 全场景） |
| --- | --- | --- | --- | --- | --- |
| 能力上限证据 | 【证】Mac HDMI→坞实测 3840×2160@29.999、HDR 开，4K 仅 25/30；EDID 三块校验通过、CTA 仅 VIC 94/95、TMDS 上限 340 MHz、SCDC `FRL_RATE=0`、三通道锁定；EDID 名 `AORUS FO32U2P`；解析见《坞指南》§3.1 与 QA `显示与卡顿/HDMI协商.json`（含内部桥 DP 上游 4 lane×8.1 Gbps HBR3 记录） | 【证】官方口径三路输入最高 4K90、P3/10-bit/HDR10（《坞指南》§1/§3.4 引 PICO 产品页）；2026-12-04 Windows DP 线已插 DP IN 但未选用、无枚举（《坞指南》§8.1）；Mac→DP IN 无任何实测 | 【证】切 USB-C 档后 Mac 无物理 DP EDID/帧缓冲/活跃链路，HPD 低、活动通道与接收端均 0；系统有 DP 引脚预留（《坞指南》§3.2） | 【证】稳定后三块 `PICO Streaming Display` 3840×2160@90（逻辑 1920×1080）；USB 3 协商 10 Gb/s；H.265 配置主屏 49,152 kb/s@30、两虚拟屏各 147,456 kb/s@90（《坞指南》§3.2/§3.3） | 【证】两层 `RemoteDisplay` 合成周期均 11,111,111 ns≈90 Hz；Q4 探针 18 个相关图层 0 层有有效实际呈现时间戳；Wi-Fi MLO ch44 协商 1441–2401 Mb/s 但无受控吞吐；AWDL 约 60 s 周期跳频可致亚秒级微卡（《坞指南》§7.2、`Q4-three-display-present.json`） |
| 已能排除 | 【排】60 s 显示时钟采样 1794 次通知、最大间隔 44.3 ms、>100 ms 间隔 0 次：该采样窗内 Mac 显示管线无秒级中断；但未覆盖停顿时刻，不能排除偶发 | 【排】无本机证据，暂不能排除任何环节；官方规格不能替代本机链路读数 | 【排】已排除「2026-12-04 该次接线与固件下，C 档协商了原生 DP Alt 视频」；不能排除其他线/固件/口位下成立 | 【排】静态办公约 5 s 加权三份报告均 0 编码丢帧，排除「静态低帧率=故障」的误判（画面不动时编码帧率自然趋近 0）；高运动路 40 s 回调 67.80 fps、主动丢帧 144，说明动态时存在主动丢帧，不能排除编码侧 | 【排】合成周期正常可排除「面板/合成器刷新配置错误」作为秒级冻结的直接解释；一次 0.60 s 设备重开加会话重建与 1–2 s 停顿未对时，不能划等号 |
| 待验动作 | 【待】B1 原线原口重读 EDID/模式；B7 同 Mac 同线直连 4K60 显示器做源端对照；B2/B3 切 1440p60/1080p120 验顺滑；B10 Windows HDMI 跨源；B12 主机与 HDCP；B13 升级后重读 | 【待】B5 用 `dp-preflight.sh` 采 T0/T1/T2，记录枚举、`LinkRate`/`LaneCount`/`DSCEnable`/EDID；B6 换 DP1.4 线对照；B9 Windows DP + dxdiag + 头显截图（P09 关键行） | 【待】B4 核对坞 C 口丝印与「数据侧/USB-C IN」是否同一物理口；换全功能/雷电线；切档前后同包记录 USB 速率与 DP lane/HPD；B11 Windows C 口跨源 | 【待】B8 计算盒 C 口直连无坞基线（Q19 先检索 12-03 直连高刷原始读数，无证据则标线索不成立）；B14 四场景 cadence-capture，逐屏帧号对齐编码区间 | 【待】B14 全程三侧包；复核 SF `--latency` 有效行是否可得；logcat 时间窗对齐标记；必要时另立 Perfetto/厂商诊断任务（不在本文件范围） |
| 对 1–2 s 停顿的判读 | 仅有线屏停且标记时刻与 EDID 重锁/模式通知/`log show` 事件重合 → 指向坞 HDMI RX/EDID/重协商或线材；若 Mac 卡帧号不停而头显有线窗口停 → 坞管线/头显外部输入呈现 | 仅 DP 屏停且伴随链路速率/lane/DSC 变化 → 指向 DP 接收/链路稳定性；4K90 高带宽档与 4K60 对照可分离带宽因素 | C 档若出现 DP lane 复用且 USB 速率回落 480 M，同时虚拟屏卡顿 → 共享差分对/mux 异常假设（《坞指南》§7.2 末）；需同包双读数 | 仅某虚拟屏停 → 找该路最早停增帧号，定位编码/USB/无线/解码；三虚拟屏同停且有会话重建事件 → 总线/重连/Mac 会话层 | 三屏同停而 Mac 卡继续 → 头显合成/接收侧；Mac 卡自身报告间隙 → Mac 浏览器回调/负载或窗口降频，先排源端 |

---

## 6. 交付验收与回填清单

- [ ] §2 矩阵 B1–B14 每行结果列已填 `PASS/FAIL/BLOCKED/待验` + 实测关键值 + 证据路径；未执行行保留 `待验` 与原因，不补造数字。
- [ ] §3 `dp-preflight.sh` 与 §4 `cadence-capture.sh` 已由使用者保存到仓库外并通过 `bash -n`（本文件内嵌版本已于 2026-12-04 在编写环境分别用 GNU bash 5.3 与 macOS `/bin/bash` 3.2.57 执行 `bash -n`，均通过）；硬件窗口的只读试跑与正式采集由现场执行（本任务编写阶段按约束未运行 adb、未启动采集）。
- [ ] 矩阵字段与《坞指南》§8.2 一一对应（编号、接线组合、坞档、目标模式、枚举、链路/EDID、头显、停顿、结论）；新增的「命令/记录项」列不改变母表口径。
- [ ] §5 根因表每格保留【证】/【排】/【待】标记与出处；B1–B14 完成后把【待】格替换为实测结论并回链证据包。
- [ ] 证据包通过脱敏正则自查与 `scripts/zero-leak-audit.sh`（摘要入仓时）；公开文档不出现序列号、IP、Wi-Fi 名称、账号、人名与第三方游戏/影视 IP 名称。
- [ ] 结果同步回填 `docs/DOCK_AND_DISPLAY_GUIDE.md` §8.2/§8.3 与 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` QA 复测表；本文件只新增于 `docs/playbooks/`，不改动仓库其他文件。

## 7. 来源与核对索引

**仓内文档（本方案事实主来源，2026-12-04 读取）**

- [`../DOCK_AND_DISPLAY_GUIDE.md`](../DOCK_AND_DISPLAY_GUIDE.md)：§0 两条画面路径、§1 官方口径与发售状态、§2 接口表、§3.1 HDMI EDID 实测、§3.2 USB-C 档时间线、§3.3 编码/呈现台账、§4 Mac 矩阵 M1–M7、§5 Windows/主机、§6 切换步骤、§7 停顿取证与决策树、§8.2 B1–B14 母表、§9 避坑、§10 命令速查。
- [`../MAC_DISPLAY_CHECK.md`](../MAC_DISPLAY_CHECK.md)：`spacepro mac display-check` 输出列、`--stream-status` 30 秒窗口与 `three_overlapping_encoder_intervals_observed` 口径。
- [`../WIRED_VS_WIRELESS_PARITY.md`](../WIRED_VS_WIRELESS_PARITY.md)：§2 端口与 transport、§3 多设备显式 `-s`、§4.4 截图 PNG 校验与休眠失败文本、§4.8 日志可达性、§8 采集 Runbook 与脱敏归档。
- [`../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../MAC_THREE_DISPLAY_FIELD_REPORT.md)：2026-12-04 现场全部基线读数、四条官方反馈、QA 复测清单。
- [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)：§2.5 AWDL/DFS 周期卡顿、§3.4 USB-C/坞方向与供电散热。
- [`../handoff/INTENT_GAPS_20261204.md`](../handoff/INTENT_GAPS_20261204.md) Q16（本任务来源与验收口径）；[`../handoff/GAPS_connectivity.md`](../handoff/GAPS_connectivity.md) P07/P09/P10/P13；[`../../scripts/zero-leak-audit.sh`](../../scripts/zero-leak-audit.sh) 脱敏模式；[`../../examples/display-cadence/index.html`](../../examples/display-cadence/index.html) 测试卡时钟/帧号/标记实现。

**本机证据（仓库外，只读核对，不入公开仓）**

- `~/Downloads/PICO-XR-QA-2026-12-04/显示与卡顿/HDMI协商.json`（HDMI EDID/SCDC/链路字段与解析来源）；
- `~/Downloads/PICO-XR-QA-2026-12-04/Q4-three-display-present.json` 与同目录 `q4-three-display-latency.py`（SurfaceFlinger 只读探针与 0 有效时间戳结论）；
- `~/Downloads/PICO-XR-QA-2026-12-04/显示与卡顿/三屏卡顿复测-离线验收.json`（测试卡离线验收）；
- `/tmp/claude-takeover/gaps/E4-dock.md`（Q16/E4 任务拆解与证据索引）。

**官方公开来源（经《坞指南》§1/§3.4 转引，2026-12-04 核对）**

- PICO Space Pro 产品页 <https://www.picoxr.com/cn/products/pico-space-pro>；规格页 <https://www.picoxr.com/cn/products/pico-space-pro/specs>；PICO 互联页 <https://www.picoxr.com/cn/software/pico-connect>；线材推荐页 <https://www.picoxr.com/cn/software/pico-connect/wire>；Apple Mac Studio 接屏说明 <https://support.apple.com/zh-cn/148405>、HDMI 连接说明 <https://support.apple.com/zh-cn/108928>。官方页面会随版本更新，现场以最新内容与手上实物丝印为准。

> 本文件为采集方案与空表，不含任何实测结果；所有 `待验` 格须在硬件窗口后回填。若后续需把证据包整理为对外反馈，发行主体、联系邮箱与隐私政策网址等信息由使用者以 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位提供后再成稿。
