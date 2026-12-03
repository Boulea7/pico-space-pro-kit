# FlClash 在 PICO Space Pro 被系统停止：取证、保活方案与 PICO 反馈草稿（Handoff）

> 工作项：`docs/BOARD.md` W31（本文件即交付物）。本文件只交付只读分析、方案对比、CLI 改进建议和官方反馈草稿。
> 执行边界：头显与 FlClash 的实际操作归 Codex。所有标记【写设备】的命令，必须先取得用户明确同意，由 Codex 执行并回读验证。本文件写作过程中只做了只读 adb 复核，没有对设备做任何写入、输入或控制。
> 日期：2026-12-04（CST）。
> 设备：PICO Space Pro（型号 `B3110`，代号 `swan`），序列号 `PB3110****`（已脱敏；本机有 USB 与两条网络 adb transport 指向同一台，多设备时命令必须带 `-s`）。PICO OS `6.3.0` / Android 16（SDK 36），build `BQ2A.260122.../20261128`，时区 Asia/Shanghai。
> 客户端：FlClash `0.9.5`（包名 `com.follow.clash`，versionCode `2026114607`，targetSdk 37）；`VpnService` 声明 `BIND_VPN_SERVICE`，前台服务类型 `specialUse`（`0x40000000`），权限已授予。
> 配套文档：同目录 [`FLCLASH_SYNC_ANALYSIS.md`](./FLCLASH_SYNC_ANALYSIS.md)（W14，profile 导入与同步）；[`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)（FlClash 交付、probe、关窗恢复记录）；[`../BOARD.md`](../BOARD.md) W31；[`MASTER_BACKLOG.md`](./MASTER_BACKLOG.md) T35。
> 脱敏约定：本文不含完整序列号、Wi-Fi SSID/密码、令牌、订阅地址和服务器 IP。`198.18.0.1/30`、`198.18.0.2` 是 mihomo fake-ip 的设备本地 TUN 地址，不是服务器地址。

---

## 1. 结论

**一句话**：2026-12-04 03:34:10，FlClash 进程（pid 13281）是被 PICO 空间框架 `com.picoxr.worldspace` 在关闭其最后一个空间窗口（容器 #305，`killProcessIfLast=true`）时，经 system_server 的 force-stop 路径整包停止的；`VpnService` 前台服务同时被拆除，VPN 断开。这不是低内存查杀、不是崩溃，也不是用户在设置里手动点了"停止应用"。

证据等级：

- **已证实（日志完整因果链 + 写作时复核）**：关窗调用 → ContainerManager 杀进程 → ActivityManager `fully stop ... by user request` → FGS 停止 → `ApplicationExitInfo reason=10 / subreason=23`，每一环都有带时间戳的日志。2026-12-04 04:17（Mac 时间）只读复核时，`dumpsys activity exit-info com.follow.clash` 的 #0 仍是 03:34:10.878 那条记录；当前 FlClash pid 627（03:37:44 重启的实例）存活，网络 104 为 `VPN CONNECTED extra: VPN:com.follow.clash` 且 `IS_VALIDATED`，`tun0` 在，FGS `isForeground=true types=0x40000000`。
- **已证实（同机制旁证）**：03:37:17 PICO Browser（`com.picoxr.browser`）的容器 #322 被同一关窗路径（这次有 native JNI 栈）force-stop，留下完全相同的 `reason=10 subreason=23 [STOP APP]` 记录。当晚 `com.picoworld`（容器 320，03:18:18）、`com.ss.android.picotv`（321，03:21:54）、`com.picovr.picostreamassistant`（275，03:23:08）关窗时模式相同。该退出码是 PICO"关闭最后空间窗口即停止整包"路径的固定签名。
- **推断（日志不记录关窗请求的调用方）**：03:34:10 那次 `closeContainer(305)` 的上游手势，可能是佩戴者的凝视+捏合关窗（OSTracker 有 `gaze_pinch:1`、时长 0.478 s 的记录，03:34:07.69 有一次 SystemUI 触摸），也可能是 03:34:07.64 注册的临时 UiAutomation 客户端（pid 26077，与当时 Codex 自动化会话特征一致）驱动窗口 chrome。只读日志无法区分二者。
- **推断（与"进沉浸模式"的关系）**：本次直接致死动作是关闭 Clash 的 2D 容器，场景背景是焦点切回 PICO Browser 的沉浸式 WebXR 宿主（容器 #339，type `xr`）。03:25 第一次切到沉浸场景时 Clash 窗口只是被停用/退后台，进程一直活到 03:34，说明"进入沉浸"本身在那次没有杀它。用户感知的"进沉浸后 Clash 被停"与同一条空间场景仲裁路径一致；但"每次进沉浸都触发"尚未做受控复现，见 §3.4。
- **已证实（当前配置缺口）**：Always-on VPN 与 lockdown 在 `global`、`secure` 两个命名空间均为 `null`（04:17 实测四个键全 null）；`dumpsys deviceidle whitelist` 不含 `com.follow.clash`。因此整包停止后没有系统级自动重绑，恢复依赖 03:38:25 的外部 START Intent（Codex 会话执行）及之后的操作。

---

## 2. 时间线（脱敏，均为 CST）

| 时间 | 事件 |
|---|---|
| 2026-12-03 01:14:15 | FlClash 更早一次同码退出（pid 21292，reason=10/23），同一容器/force-stop 模式 |
| 12-04 02:54:02 / 02:56:37 | 两次同码退出（pid 24494 / 13280；后者现为 exit-info #1） |
| 03:20:56 | `VpnService` 前台服务启动（pm FGS 历史），VPN 运行在 pid 13281 |
| 03:25:00–03:25:13 | PICO Browser 2D 播放视频后停止；FlClash MainActivity（容器 305，pid 13281）退到后台；SPR 场景停用 Clash 窗口。Browser 沉浸式 WebXR（`XrHostActivity`）成为持续体验 |
| 03:33:10 | 系统电源快照：`visibleApps:1 [com.picoxr.browser]`、`immersive:100`、播放视频中，充电 100% |
| 03:34:05.908 | shell/adb 发起 `START cmp=com.follow.clash/.MainActivity`（`LAUNCH_SINGLE_TOP`，uid 2000，`BAL_ALLOW_PERMISSION`，result=2）：Codex 写入会话把已有 Clash 任务带到前台；容器 305 最大化获焦，Browser XrHost 失焦 |
| 03:34:07.641 | `UiAutomationManager: Registering UiTestAutomationService … called by user 0`（临时 pid 26077，03:50 前已消失） |
| 03:34:07.694 | 一次 `input_interaction`，窗口 `com.picoxr.systemui` |
| **03:34:10.422** | `com.picoxr.worldspace`（pid 5588，uid 1000）：`closeSpatialContainerById containerId [305] killProcessIfLast [true]`（调用栈：`SpatialFrameworkWrapper.closeContainer$lambda$6` Handler 回调） |
| 03:34:10.42–.43 | system_server `ContainerManager: closeSpatialContainer … id=305, pkg=com.follow.clash … hasProc=ProcessRecord{…13281:com.follow.clash…} killProcess: true` |
| 03:34:10.740–.752 | 关窗动画结束；`moveTaskToBack` task #396；焦点回到 Browser `XrHostActivity`；Clash activity 走 `finish-imm:removeTaskLocked` 销毁 |
| 03:34:10.850 | `wm_task_removed [397…] / [396…]`；容器 305 `destroy container, reason: onTaskRemoved` |
| **03:34:10.854** | `ActivityManager: Killing 13281:com.follow.clash/u0a165 … (adj 50): fully stop com.follow.clash/0 by user request`；`am_kill [0,13281,com.follow.clash,50,…,303488]`；`am_uid_stopped: 10165` |
| 03:34:10.859 | `am_foreground_service_stop: […com.follow.clash/.service.VpnService… STOP_SERVICE]`：TUN 拆除 |
| 03:34:10.861 | `ActivityTaskManager: forceStopPackage, pkg: com.follow.clash` |
| **03:34:10.878** | `ApplicationExitInfo #0` 持久化：`reason=10 (USER REQUESTED) subreason=23 (STOP APP) status=0`，`description=[STOP APP] fully stop com.follow.clash/0 by user request state=empty trace=null`，rss ≈ 502 MB（无 trace，排除崩溃） |
| 03:36:50 | 无关的 `dev.spacepro.uidnetprobe` instrumentation 进程结束（`am_kill … due to finished inst`） |
| 03:37:16.611–03:37:17.287 | **机制旁证**：`WorldSpaceJni closeContainer containerID=322` → 关闭 Browser 容器 322（`killProcessIfLast=true`）→ `forceStopPackage com.picoxr.browser`；Browser 退出记录同为 reason=10/23 `[STOP APP] fully stop com.picoxr.browser/0 by user request`（pid 24452/4556） |
| 03:37:44.296 | FlClash 重新启动：`START … cmp=com.follow.clash/.MainActivity (has extras) … from uid 1000 … (BAL_ALLOW_VISIBLE_WINDOW)`：系统 uid 的 Launcher/SystemUI 可见窗口路径，即用户在头显里重新打开；`am_proc_start pid=627`（.331）；03:37:46 VpnService FGS START |
| 03:37:54–03:38:04 | FlClash 主界面密集触摸；03:38:04.106 VpnService FGS `STOP_FOREGROUND`、通知取消：应用内手动把 VPN 关掉 |
| **03:38:25.604–.780** | `QuickActionActivity`（`com.follow.clash.action.START`）启动后立即结束；START 行 `from uid 2000`（shell/Codex）；VpnService FGS 03:38:25.761 启动；网络 104 于 .780 在 `tun0` 上创建并校验通过（`198.18.0.1/30`，DNS `198.18.0.2`，MTU 9000，全量默认路由经 tun0） |
| 03:38:29 | FlClash MainActivity 随窗口再次停用而 stopped |
| 03:39:38 | 采样到 `com.android.vpndialogs`（uid 10066）VPN 同意对话框活动 |
| 03:46–03:47 | 并行 agent 安装/卸载多个 QA 应用（`dev.neoncoaster.xr`、`com.nwverse.openlark.spacepro`、`dev.gazedrop.xr`、`dev.netsight.mr`、`com.example.persona.spacepro`、`dev.holovoice.xr.debug`），包替换触发的 force-stop 与 Clash 无关 |
| 03:50:54 | 取证末次检查：pid 627 存活，网络 104 仍 CONNECTED/VALIDATED |
| 04:17（Mac 时间） | 本文件写作时只读复核：exit-info #0/#1 与上表一致；pid 627 存活；网络 104 仍 CONNECTED/VALIDATED（created 为 UTC 19:38:25，即 CST 03:38:25）；FGS `isForeground=true types=0x40000000`；always-on 四键均 null；deviceidle 白名单无 Clash |

用户回忆的"约 03:36"与硬时间戳相差约 2 分钟；03:36 前后不存在另一次 Clash 停止。

---

## 3. 根因分析

### 3.1 直接死因：PICO 空间容器关窗协议触发整包 force-stop

因果链每一环都有日志，涉及组件如下：

1. **`com.picoxr.worldspace`（PICO 空间框架，持久系统进程，pid 5588，uid 1000）** 持有空间容器生命周期。03:34:10.422 它在 Handler 回调里执行 `SpatialFrameworkWrapper.closeContainer$lambda$6` → `closeSpatialContainerById(305, killProcessIfLast=true)`。容器 305 对应 FlClash 的 2D 主窗口。
2. **system_server 的 `ContainerManager`** 收到调用，查到容器 305 的包是 `com.follow.clash`、对应 `ProcessRecord` pid 13281，按 `killProcess: true` 进入杀进程流程。
3. **`ActivityTaskManager` / `WindowManager`** 移除任务（`wm_task_removed` task #396/#397）、销毁 Activity（`finish-imm:removeTaskLocked`），容器以 `reason: onTaskRemoved` 销毁。
4. **`ActivityManager`** 执行 force-stop：`Killing 13281 … fully stop com.follow.clash/0 by user request`，随后 `forceStopPackage`、`am_uid_stopped`。
5. **`VpnService`** 作为该进程内的前台服务收到停止：`am_foreground_service_stop … STOP_SERVICE`，TUN 接口与路由拆除。
6. **`ApplicationExitInfo`** 落盘：`reason=10 (REASON_USER_REQUESTED)`、`subreason=23 (STOP_APP)`、`status=0`、`trace=null`。

这个签名对应 Android 标准的"用户停止应用"语义：Android 13+ 通知栏 Task Manager 的 Stop、或 `adb shell cmd activity stop-app <pkg>` 走同一条路径。Android 官方文档明确：系统会把应用从内存移除，**整个应用停止，而不只是前台服务**；任务栈、FGS 通知一并移除，应用收不到回调。PICO 把"关闭应用最后一个空间窗口"实现为 `killProcessIfLast=true` 的整包停止，所以日志字符串是 "by user request"、退出码是 STOP APP——但发起方是 PICO 空间框架的窗口生命周期，不是设置页里的手动停止。

同机制旁证不是孤例。当晚至少四个应用的容器关窗都产生同型记录，其中 Browser 一次有完整 native 栈（`WorldSpaceJni closeContainer containerID=322`）；Browser 是系统应用，当时没有任何 shell 操作，排除了"自动化/adb 导致"的解释。

### 3.2 退出原因码与其他死因的排除

- `reason=10 / subreason=23 / status=0 / trace=null` 是干净的停止记录，不是崩溃。崩溃会是 `REASON_CRASH` 并带 native trace；FlClash 上游 #2961 记录的 Vulkan/Impeller native 崩溃会留下 `APP CRASH (NATIVE)`。
- 03:25–03:40 全量 `am_kill` 枚举中**没有 lmkd 或低内存查杀**。唯一两条 "fully stop … by user request" 是 Clash（03:34:10）和 Browser（03:37:17），各自紧接容器关窗。其余 kill 是 Chromium isolated 进程（"isolated not needed"）、`deletePackageX` 和 instrumentation 结束。
- 事发时设备充电 100%，Clash RSS 约 300–502 MB，被杀时 `(adj 50)`、FGS 在运行、通知为 ONGOING；无 ANR。
- 后台管理状态不支持"省电杀"解释：`START_FOREGROUND: allow (running)`；没有 `RUN_IN_BACKGROUND` / `RUN_ANY_IN_BACKGROUND` 拒绝记录（AppOps 实测为 Default/allow）；待机桶 `10 (ACTIVE)`；FlClash 声明了电池优化豁免请求。但 `dumpsys deviceidle whitelist` 的用户白名单只有 `com.picovr.store` 和 `com.pvr.picocast`，**没有 FlClash**——豁免请求授权不等于已在 Doze 白名单，这一项对息屏/隔夜场景仍是缺口。
- 事发时段没有 `com.android.settings` 活动；该分钟内 shell（uid 2000）对 Clash 的唯一动作是 03:34:05 的 `am start`，没有 `am force-stop`。03:34:10 的 kill 嵌套在容器拆除调用里，形态与无 shell 参与的 Browser 案例完全一致。

### 3.3 与沉浸模式的关系（精确表述）

- 硬证据支持的触发链是：**空间场景切换 → 焦点回到 Browser 沉浸式 WebXR 宿主（容器 #339, type `xr`）→ Clash 的 2D 容器 #305 被关闭（`killProcessIfLast=true`）→ 整包 STOP APP → VPN 拆除**。
- 03:25 的第一次场景切换中，Clash 窗口经历了 deactivate/background 但进程未死（pid 13281 从 03:20 持续到 03:34）。因此"进入沉浸模式"这个动作本身在已捕获样本里不等于杀进程；**致死条件是窗口被关闭且它是该应用最后一个容器**。
- 用户的使用路径（开着 Clash 窗口、切进 Browser 沉浸体验、随后 Clash 消失）与上述链条吻合，所以"进沉浸模式被系统停止"作为用户报告成立；但把它表述为"PICO 在进入沉浸时无条件杀后台 VPN"目前只有一次完整样本加多次同码历史记录，需要受控复现区分三种可能：(a) 沉浸切换时框架自动回收 2D 容器；(b) 佩戴者手势关窗；(c) 自动化客户端关窗。
- 其他会独立导致 VPN 中断的机制（本次未触发，但保活设计要覆盖）：
  - **同进程崩溃 / 内存压力**：FlClash 的 `VpnService` 与 Flutter UI 同进程，UI native 崩溃或 lmkd 杀进程会带走隧道（FlClash #2961）。Space Pro 在 Full Space 多窗口加流式场景下 `MemAvailable` 可低至约 4.25 GB（仓库 `OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`），重 MR 会话有内存压力。
  - **Doze / 厂商后台限制**：息屏、静止、拔电后 Doze 挂起网络。FlClash 维护者对隔夜断连的答复是系统或厂商后台限制，建议允许后台运行并关闭电池优化（#2631）。
  - **Android 14+ FGS 类型执法**：FlClash 0.9.5 的 `specialUse` 类型与权限在本机正常；旧版客户端在 Android 16 上可能因缺 `FOREGROUND_SERVICE_SPECIAL_USE` 抛 SecurityException（#1785），升级客户端可排除。
  - **Phantom Process Killer**：Android 12–16 全局上限 32 个幽灵/缓存子进程，会 SIGKILL Termux、独立 mihomo/sshd/tailcat 等子守护；**不杀** FlClash 托管的 VpnService。本机 `max_phantom_processes` 已是 `2147483647`。
  - **单 VpnService 槽位**：同一用户只能有一个活跃 TUN，FlClash 与官方 Tailscale/WireGuard/v2rayNG 会互相驱逐。
  - **无 Always-on、FlClash 无看门狗**：上游明确拒绝内置核心重启（#2374）和挂起保活开关（#2104），理由是厂商限制无法由应用绕过；系统 Always-on 是官方指引的开机/被杀后重绑路径（#2976）。

### 3.4 待 Codex 执行的受控复现（只读采集 + 授权操作）

目的：把"沉浸进入"与"窗口关闭"两个变量分开，并验证 Always-on 重绑。建议在用户在场、授权写操作的窗口内做：

```bash
TARGET=<USB_SERIAL>   # 完整序列号只留在 shell 变量里，不写入任何文档
# 1) Mac 侧开始持续抓日志（只读设备日志流，输出到 Mac 文件）
adb -s "$TARGET" logcat -v threadtime > /tmp/w31-repro-$(date +%H%M).log &
# 2) 基线快照（只读）
adb -s "$TARGET" shell dumpsys activity exit-info com.follow.clash | head -20
adb -s "$TARGET" shell pidof com.follow.clash
adb -s "$TARGET" shell ip -brief addr show tun0
```

- 案例 A：FlClash VPN 保持连接，Clash 2D 窗口留在 Shared Space；头显打开 PICO Browser 进入沉浸式 WebXR，**不关闭** Clash 窗口，停留 2–3 分钟并做几次焦点切换。检查 pid / exit-info / tun0。
- 案例 B：回到 Shared Space，用**佩戴者本人的凝视+捏合**关闭 Clash 窗口（不要用自动化），重复检查。
- 案例 C：在 §4 方案 2（Always-on）配置生效后重复案例 B，计时系统自动重拉 `VpnService` 与 probe 恢复时间。
- 每个案例后归档：`dumpsys activity exit-info com.follow.clash`、`dumpsys activity services com.follow.clash`、`dumpsys connectivity` 中 VPN 行、`spacepro wireless flclash probe --port 7890 --json`。
- 若案例 A 也复现 STOP APP，则"沉浸切换自动回收容器"成立，§6 反馈草稿可把复现步骤改得更强；若只有 B 复现，则根因是关窗策略，反馈重点放在"最后窗口关闭即整包停止 + 前台服务无豁免"。

---

## 4. 保活方案对比（按对本次事故的有效性排序）

标记说明：**【写设备】** 改变头显系统/应用状态，必须用户同意后由 Codex 执行并回读；**【设备动作】** 发送 Intent 或打开设置页，不持久改设置但会驱动设备状态；**【用户 UI】** 需佩戴者在头显内操作；**【不写头显】** 改动在 Mac 或路由器。

命令中 `$TARGET` 为设备序列号（多 transport 时用 USB 那条）；`spacepro` 为本仓库 CLI。

| 排序 | 方案 | 做法命令 | 需要用户操作? | 风险 | 回滚 |
|---|---|---|---|---|---|
| 1 | **路由器/网关侧代理**（OpenWrt + OpenClash/mihomo，或任意软路由）【不写头显】。头显连该 Wi-Fi，流量在路由器透明代理；CN/私网规则保持 DIRECT | 路由器安装 OpenClash 并导入同一套 mihomo 规则（如 `opkg update && opkg install luci-app-openclash`，按固件而定）；头显 Wi-Fi 改连该路由；验收用头显浏览器访问代理目标，并测 `https://appstore-cn.picoxr.com/api/app/ping`（应 200 `{"message":"pong"}`） | 需要：有可用路由器/软路由硬件；用户确认改动家庭网络拓扑与规则 | 中：改变整 LAN 路由/DNS；规则错误会让国内服务变慢或中断；代理故障可能全网黑洞，需健康检查/故障切换 | 高：停用 OpenClash 或恢复路由器原配置即可；头显设置完全不动 |
| 2 | **系统 Always-on VPN**（最强的设备内恢复保证；先不开 lockdown）【写设备】 | `adb -s "$TARGET" shell settings put secure always_on_vpn_app com.follow.clash`<br>`adb -s "$TARGET" shell settings get secure always_on_vpn_app`（回读应为包名）<br>lockdown 初期保持 0：`adb -s "$TARGET" shell settings put secure always_on_vpn_lockdown 0`<br>UI 等价路径：设置 → 网络和互联网 → VPN → FlClash → 始终开启（本机 `com.android.settings/.Settings$VpnSettingsActivity` 可解析，PICO 设置内可能嵌套） | 需要：用户同意 Codex 写 secure 键，或用户在头显 UI 自行开启（UI 走 binder，最稳） | 低-中：lockdown=1 时 VPN 异常会阻断全部流量，故先 0；PICO ROM 可能不响应 adb 写的键，必须重启/杀进程实测；OTA 可能重置 | 高：`adb -s "$TARGET" shell settings delete secure always_on_vpn_app`（及 `always_on_vpn_lockdown`），或 UI 关闭开关 |
| 3 | **外部 START 恢复守卫**（Mac 侧轮询，检测到断就发 FlClash 公开 Intent）【设备动作】+【不写头显】 | 单次恢复（已在 03:38 验证）：`adb -s "$TARGET" shell am start -a com.follow.clash.action.START -p com.follow.clash`，随后 `spacepro --device "$TARGET" wireless flclash probe --port 7890 --json`<br>守卫用用户级 LaunchAgent 每 30–60 s 跑只读检查（§5 的 `net vpn-status` 或 probe），失败发 START，带退避与每小时上限，日志落 `~/Library/Logs/spacepro/` | 需要：用户同意在 Mac 加载 LaunchAgent；Mac 保持唤醒且 adb 通道（USB 或网络 adb）可达 | 低：Intent 是 FlClash README 文档化接口；脚本是自有小工具；风险是 profile 未就绪时反复拉起（用退避/上限/状态判断规避）；网络 adb 依赖头显 Wi-Fi | 高：`launchctl unload ~/Library/LaunchAgents/<label>.plist` 并删除脚本；设备无设置变更 |
| 4 | **电池无限制 + 后台数据 + 通知 + 窗口/最近任务卫生**【用户 UI】 | Codex 可代开详情页：`adb -s "$TARGET" shell am start -a android.settings.APPLICATION_DETAILS_SETTINGS -d package:com.follow.clash`<br>头显内：FlClash → 电池 → 不受限制/无限制；允许后台数据；允许自启动/后台活动（PICO 应用管理）；允许通知（Android 13+）；不要从最近任务划掉 FlClash、不要用"Active apps/停止"或清理类应用；进沉浸前不要关闭 Clash 窗口（最小化/失焦可以，关窗不行） | 是：需佩戴者在头显点选约 1 分钟；Codex 可打开页面并逐项核对 | 很低：略增后台耗电与发热 | 完整：各开关改回默认 |
| 5 | **Doze 设备空闲白名单**（电池优化豁免的 shell 等价物）【写设备】 | 加白：`adb -s "$TARGET" shell dumpsys deviceidle whitelist +com.follow.clash`<br>核验：`adb -s "$TARGET" shell dumpsys deviceidle whitelist | grep follow.clash`<br>回滚：`adb -s "$TARGET" shell dumpsys deviceidle whitelist -com.follow.clash` | 需要：用户同意 adb 写；或由方案 4 的 UI 电池豁免达成同一效果 | 很低：Doze 下允许网络与 wake lock，耗电略增；OTA 可能重置 | 高：`whitelist -com.follow.clash` |
| 6 | **AppOps 后台运行允许（保险项）**【写设备】 | `adb -s "$TARGET" shell appops set com.follow.clash RUN_ANY_IN_BACKGROUND allow`<br>`adb -s "$TARGET" shell appops set com.follow.clash RUN_IN_BACKGROUND allow`<br>核验：`adb -s "$TARGET" shell appops get com.follow.clash RUN_ANY_IN_BACKGROUND`<br>回滚：`adb -s "$TARGET" shell appops reset com.follow.clash` | 需要：用户同意（当前两 op 已是 Default/allow，通常无需执行；仅在 ROM/清理工具改成 denied 时用） | 很低 | 高：`appops reset com.follow.clash` |
| 7 | **幽灵进程上限放宽**（只服务 Termux/独立 mihomo/sshd/tailcat；FlClash 不需要）【写设备】 | `adb -s "$TARGET" shell "/system/bin/device_config set_sync_disabled_for_tests persistent"`<br>`adb -s "$TARGET" shell "/system/bin/device_config put activity_manager max_phantom_processes 2147483647"`<br>`adb -s "$TARGET" shell "settings put global settings_enable_monitor_phantom_procs false"`<br>或 `spacepro system phantom-fix --confirm`（该命令不含第一条 sync-disable） | 需要：用户同意；本机 `max_phantom_processes` 已是最大值，monitor 标志当前为默认 null | 中：关闭 Android 12+ 幽灵进程资源上限，16 GB 头显跑重 MR 负载时可能增加内存压力；DeviceConfig/settings 可能被云同步或 OTA 重置 | 中-高：`device_config put activity_manager max_phantom_processes 32`、`settings delete global settings_enable_monitor_phantom_procs`、恢复 sync |
| 8 | **更换 VPN 客户端**（v2rayNG 或新版 ClashMetaForAndroid）【写设备】 | 从官方 release 校验后 `adb -s "$TARGET" install -r <apk>`；先在系统 VPN 设置停用/移除 FlClash（单槽位互斥）；导入同一 profile；同样配置方案 2/4/5 | 需要：用户同意安装并重新导入配置（可能涉及订阅/登录，由用户提供） | 低-中：同类 VpnService 生命周期，PICO 容器 STOP 对所有 VPN 应用一视同仁，换客户端不解决根因；有用户报告 CMFA 隔夜更稳但随版本/设备而异；必须用含 Android 16 specialUse 修复的新版本（FlClash #1785） | 高：卸载新客户端、切回 FlClash 与原 always-on 配置 |
| 9 | **Mac 网关 / tailcat / Wi-Fi 代理**（远程通道与并存架构）【不写头显】为主 | Mac 跑 mihomo 并开"互联网共享"Wi-Fi（Mac 作 AP/网关，有线上游最稳）；或头显 Wi-Fi HTTP 代理填 Mac LAN 混合端口（仅 HTTP/HTTPS CONNECT，UDP/QUIC 与不读代理的应用绕过）。远程通道用 tailcat（不申请 VpnService，可与 FlClash TUN 并存）加 `ssh -R` 加仓库静态 `spacepro-sshd`，见 `../WIRELESS_AND_NETWORKING.md` §2–4 与 `spacepro wireless tailcat-shell`。注意方向：USB 网络共享是头显把上行共享给 Mac，不能让 Mac 当头显网关 | 需要：用户同意 Mac 侧共享/常驻；处理 macOS 本地网络权限与 AWDL 跳频（文档建议路由器锁 149/44 信道） | 中：Mac 是单点（睡眠/断网即失效）；不可信 Wi-Fi 上暴露代理/SSH 须 key-only 认证、转发绑定 loopback | 高：停止共享/tailcat/sshd，删除 adb push 的二进制与脚本 |
| 10 | **无 root 独立 mihomo / Termux**【写设备】 | `/data/local/tmp` 放静态 mihomo 或 Termux 运行核心；无 root 无法创建 TUN（缺 `CAP_NET_ADMIN`），全设备 VPN 仍需 FlClash 这类 VpnService 前端；Termux 守护另需 wake lock、方案 5、方案 7 | 需要：用户同意安装/push；零售机 locked（`ro.boot.flash.locked=1`、Verified Boot green、SELinux Enforcing），root 路径不可用 | 中高：复杂度高，仍受 ROM 后台与幽灵查杀影响 | 高：删除推送二进制与 Termux |

明确不要做：

- 不要同时启用两个 VpnService（FlClash 与官方 Tailscale/WireGuard/v2rayNG），系统会停掉先启动的那个。
- 不要用最近任务"清理"、Android Task Manager 的 Stop、第三方手机管家/清理器对 FlClash 执行停止——这些动作本身就会产生本次这种 `reason=10/23` 记录。
- 不要等待 FlClash 内置看门狗或"挂起保持 VPN"开关：上游已分别以 not planned 关闭（#2374、#2104）。
- 不要在锁定零售机上尝试 root/解锁；不在本任务范围。

**给 Codex 的落地顺序（建议）**：

1. 先做 §3.4 的只读基线与受控复现（日志采集是只读，无需额外授权）。
2. 用户同意后执行方案 2（Always-on，lockdown=0）+ 方案 5（deviceidle）+ 方案 6 核验；方案 4 由用户在头显 UI 完成。每步回读并记录写入前值，供 `keepalive disable` 回滚。
3. 用户同意后在 Mac 安装方案 3 的守卫（优先复用 §5 的 CLI 命令）。
4. 沉浸游戏的主路径建议方案 1（路由器）；方案 9 的 tailcat/sshd 用于远程开发通道，与 FlClash 并存。
5. 每次 PICO OTA 后复查：`always_on_vpn_app`、deviceidle 白名单、phantom 键、FlClash 版本，并重跑 START/probe 验收。
6. 验收标准：写入项回读正确；授权测试中关闭 Clash 空间窗口后，Always-on 在数十秒内重拉 VpnService（或守卫在一个轮询周期内恢复）；`probe --port 7890 --json` 全绿；国区锚点 `https://appstore-cn.picoxr.com/api/app/ping` 返回 200 `{"message":"pong"}`；`exit-info` 能区分新的 STOP APP 与自动恢复时间。

**命名空间说明（主线程核对后更正）**：AOSP `Settings.java` 中 `ALWAYS_ON_VPN_APP` / `ALWAYS_ON_VPN_LOCKDOWN` 定义在 `Settings.Secure`（@hide，按用户存储），不是 `Settings.Global`；`FLCLASH_SYNC_ANALYSIS.md` §4.3 用 `secure` 是对的。系统 Vpn 服务在启动时从 Secure 读取该键，用 `settings put` 直接写入通常要重启后才生效；更可靠的是在头显设置的 VPN 页打开“始终开启”（走 binder 调用 `setAlwaysOnVpnPackage`）。2026-12-04 04:17 实测 global 与 secure 下四个键均为 null。若之前误写过 global 键，用 `adb -s "$TARGET" shell settings delete global always_on_vpn_app` 和 `... delete global always_on_vpn_lockdown` 清理。

---

## 5. 建议给 spacepro CLI 的改进

现状（基于主仓 `pico-space-pro-kit` 代码只读核查）：`spacepro wireless flclash status`（`internal/wireless/flclash.go`）只查包、主进程 pid 和暂存文件，不查 VpnService、tun、连通性和退出原因；`flclash probe`（`internal/wireless/flclash_probe.go`）是单独的主动 HTTPS 探测；`spacepro system doctor`（`internal/system/doctor.go`）的 `vpn_coexistence` 检查在 FlClash 已安装但进程死亡时判 `ok`（"Single-VPN boundary clean"），不会报告 VPN 断开；`system phantom-fix`（`phantom_audio.go`）覆盖两个 phantom 键但不含 sync-disable 与 Doze 白名单；`system support-bundle`（`support_bundle.go`）不含 logcat、exit-info、dumpsys services/vpn/deviceidle。W14 文档已提议新增 `spacepro net flclash sync|status|rollback` 命令组；以下建议与该设计对齐，避免两套设备逻辑。

1. **新增只读 `spacepro net vpn-status`（客户端无关的 VPN 健康与退出原因检查）**。一次 adb 只读采集，输出 JSON：
   - 包与进程：`pm list packages com.follow.clash com.tailscale.ipn ...`、`pidof`；
   - 服务：`dumpsys activity services <pkg>` 解析 `ServiceRecord .../.service.VpnService`、`isForeground`、`types=`；
   - 数据面：`ip -brief addr show tun0`、`ip route` 默认路由、`dumpsys connectivity` 中 `VPN CONNECTED extra: VPN:<pkg>` 与 `IS_VALIDATED`；
   - 持久化：`settings get secure always_on_vpn_app/always_on_vpn_lockdown`、`dumpsys deviceidle whitelist` 是否含包、`appops get` 两个后台 op；
   - 退出原因：`dumpsys activity exit-info <pkg>` 解析 `#0` 的 timestamp/pid/reason/subreason/description/rss/trace，把 `reason=10 subreason=23` 归类为 `stop_app_or_container_close`（并可与最近 ContainerManager/worldspace 日志时间对齐），崩溃类归类 `native_crash`/`app_crash`，低内存归类 `low_memory`；
   - 可选 `--probe` 复用现有 probe 做 loopback 代理 HTTPS 实测。
   - 判定：期望 VPN 客户端在运行但进程/tun/校验任一缺失，或最近退出为 STOP APP/崩溃 → `warn`/`fail` 并给 remediation；退出码非零，供守卫和 doctor 调用。输出对序列号、SSID、MAC、LAN IP 脱敏。
2. **增强 `spacepro wireless doctor`**：把 `vpn_coexistence` 从"只看两个进程是否同时活"扩展为调用 `net vpn-status`；FlClash 已安装且为用户选定 VPN 时，进程死亡或 tun 缺失不再判 ok；新增 `always_on`、`deviceidle_whitelist`、`phantom_monitor` 检查项，remediation 分别指向 `flclash keepalive enable`、`system phantom-fix --confirm`。
3. **修正 `spacepro wireless flclash status` 的失败表达**：加入 `vpn_service`、`tun`、`validated`、`last_exit`、`always_on` 字段；当 `main_process_running=false` 或最近退出是 STOP APP 时，`next_step` 改为"先 `spacepro wireless flclash recover`，再 `probe`"，而不是静态路由到 profile 导入。该命令的实现应并入 W14 提议的 `spacepro net flclash status`，`wireless flclash` 保留别名；实现前按 W14 §5.1 与主工作区活跃写入会话对账单一写入者，基于含 `e8c926d` 的分支合并。
4. **新增 `spacepro wireless flclash recover`（设备动作，需确认/`--confirm`，支持 `--dry-run`）**：封装已验证的 `am start -a com.follow.clash.action.START -p com.follow.clash`，然后轮询 pid、VpnService FGS、tun0（超时约 15 s），成功后自动跑 probe；输出恢复耗时与各阶段。可选 `start|stop|toggle` 对应 FlClash 三个公开 action。
5. **新增 opt-in `spacepro wireless flclash keepalive enable|disable|status`**：`enable` 按 §4 方案 2/5/6 写 secure Always-on（`--lockdown` 显式开启时才写 1，默认 0）、deviceidle 白名单、AppOps allow，每步 before/after 回读，并把写入前值存到 `~/.local/state/spacepro/flclash/keepalive.json`（设备型号脱敏、时间戳）；不代用户点 UI 电池设置，只输出详情页 Intent 与指引。`disable` 按状态文件回滚。所有写动作走现有动作级注解与 readonly 拦截，默认 dry-run。
6. **新增 Mac 侧守卫安装 `spacepro wireless flclash guard install|uninstall|status`**：生成用户级 LaunchAgent，周期调用 `net vpn-status --json`（或 probe），失败调用 `flclash recover`，带退避、每小时恢复上限和日志；不依赖头显 root。
7. **取证命令化**：新增只读 `spacepro net vpn-forensics --since <时间>`，或在 `system support-bundle` 中增加脱敏片段：`logcat -d` 过滤 `ActivityManager|ActivityTaskManager|ContainerManager|SpatialFramework|worldspace|lmkd`、`dumpsys activity exit-info`、`dumpsys activity services <pkg>`、`dumpsys connectivity`、`dumpsys deviceidle`、VPN 相关 settings。本次原始日志在 Mac `/tmp/clash_all_0333_0334.txt` 与 `/tmp/clash_events_0332_0336.txt`，`/tmp` 重启可能丢失，建议 Codex 先归档到仓库外证据目录；若要入库，先按脱敏规则处理序列号、SSID、MAC、IP。
8. **测试与文档**：为 exit-info 解析和 doctor 判定矩阵加 Go 单测（含本次真实记录样例）；README 命令表与 `docs/WIRELESS_AND_NETWORKING.md` 补 keepalive 章节；可加 `make flclash-vpn-status`（只读）目标。

---

## 6. 向 PICO 官方反馈的问题描述草稿

以下草稿为中文客观陈述，可直接粘贴到 PICO 官方反馈渠道（设备内反馈、`bbs.picoxr.com` 对应板块或 PICO Developer 反馈入口）。方括号内容按实际渠道填写。

---

**标题：PICO OS 6（Space Pro B3110）关闭空间窗口会整包停止第三方 VPN 应用并断开 VpnService，且无自动恢复**

您好，反馈一个 PICO OS 6 空间窗口生命周期与第三方 VPN 应用保活相关的问题，附完整日志证据。

**一、设备与软件环境**

- 设备：PICO Space Pro（型号 B3110，代号 swan），序列号已脱敏
- 系统：PICO OS 6.3.0，Android 16（SDK 36），构建号 BQ2A.260122.../20261128，时区 Asia/Shanghai
- 第三方应用：FlClash 0.9.5（包名 `com.follow.clash`，versionCode 2026114607，targetSdk 37），通过 Android `VpnService` 建立 TUN（mihomo 内核）；Manifest 声明 `BIND_VPN_SERVICE`，前台服务类型 `specialUse` 并已获得授权
- 复现时设备连接 Wi-Fi、充电中（电量 100%）

**二、问题现象**

在 Shared Space 中同时使用 FlClash 的 2D 窗口和 PICO Browser 的沉浸式 WebXR 页面时，FlClash 进程被整体停止，其 `VpnService` 前台服务同时被销毁，`tun0` 消失，VPN 断开。设备未开启 Always-on VPN，系统不会自动重连，需要手动重新打开应用并启动。用户的直观感受是"进入沉浸模式后 Clash 被系统杀掉"。同一退出模式在 2026-12-03 01:14、2026-12-04 02:54、02:56、03:34 至少出现四次。

**三、复现过程（2026-12-04 03:34 的完整记录，时间均为 CST）**

1. 打开 FlClash 并启动 VPN，确认 `tun0` 与联网正常（03:20:56 VpnService 前台服务启动，进程 pid 13281）。
2. 打开 PICO Browser 播放视频并进入沉浸式 WebXR（`com.picoxr.browser/.org.chromium.components.webxr.XrHostActivity`）。
3. 将 FlClash MainActivity 调到前台，其空间容器 #305 最大化并获得焦点（03:34:05，通过 adb `am start` 拉起已有任务）。
4. 关闭 FlClash 的空间窗口。当时日志中有凝视+捏合关窗输入记录（`gaze_pinch:1`，时长约 0.478 s）和一次 SystemUI 触摸；同一秒也有一个临时 UiAutomation 客户端注册。日志不记录关窗请求的调用方，因此无法确认是佩戴者手势还是自动化触发，但两者走的是同一个框架接口。
5. 场景焦点回到 Browser 的沉浸式 WebXR 容器 #339；约 5 秒后 FlClash 进程被杀死，VPN 断开。

**四、关键日志（原文摘录）**

```text
03:34:10.422  com.picoxr.worldspace: closeSpatialContainerById containerId [305] killProcessIfLast [true]
03:34:10.42x  system_server ContainerManager: closeSpatialContainer ... id=305, pkg=com.follow.clash
              ... hasProc=ProcessRecord{...13281:com.follow.clash...} killProcess: true
03:34:10.854  ActivityManager: Killing 13281:com.follow.clash/u0a165 ... (adj 50):
              fully stop com.follow.clash/0 by user request
03:34:10.859  am_foreground_service_stop: [...com.follow.clash/.service.VpnService... STOP_SERVICE]
03:34:10.861  ActivityTaskManager: forceStopPackage, pkg: com.follow.clash
03:34:10.878  ApplicationExitInfo #0: timestamp=2026-12-04 03:34:10.878 pid=13281
              reason=10 (USER REQUESTED) subreason=23 (STOP APP) status=0
              description=[STOP APP] fully stop com.follow.clash/0 by user request
              state=empty trace=null  (rss 约 502 MB)
```

同机制旁证：03:37:16–03:37:17，PICO Browser 自身的空间容器 #322 被同一接口关闭（`WorldSpaceJni closeContainer containerID=322`，`killProcessIfLast=true`），随后 `forceStopPackage com.picoxr.browser`，退出记录与上面完全相同（`reason=10 subreason=23 [STOP APP]`）。当晚 `com.picoworld`（容器 320）、`com.ss.android.picotv`（容器 321）、`com.picovr.picostreamassistant`（容器 275）关窗时也是同一模式。这说明 `reason=10/23 [STOP APP]` 是 PICO 空间容器"关闭最后一个窗口即停止应用"路径的固定签名，并不代表用户在系统设置中手动执行了"停止应用"。

**五、已排除的原因**

- 不是低内存查杀：03:25–03:40 的全量 `am_kill` 记录中没有 lmkd/OOM；设备充电 100%；FlClash 被杀时为前台进程（adj 50），RSS 约 300–502 MB。
- 不是崩溃或 ANR：`trace=null`，无 native crash 记录。
- 不是用户在"设置 → 应用"中手动强制停止：事发时段没有 Settings 界面活动；该分钟内对 `com.follow.clash` 的 shell 操作只有 03:34:05 的 `am start`，没有 `am force-stop`。
- 不是电池优化直接杀服务：被杀时 VpnService 前台服务正在运行且有常驻通知；AppOps 后台运行权限为默认允许，应用待机桶为 ACTIVE。
- 恢复验证：03:38:25 使用 FlClash 文档化的启动 action（`am start -a com.follow.clash.action.START -p com.follow.clash`）后，VPN 网络在 `tun0` 重建并通过系统连通性校验，代理 HTTPS 探测恢复正常。

**六、影响**

1. 所有基于 Android `VpnService` 的应用（代理、企业 VPN、抓包、网络防火墙类）在 PICO OS 6 的 2D 窗口与沉浸式场景切换、窗口关闭时都可能被整包停止，隧道瞬间中断。
2. 该停止等价于 Android 的 STOP APP：任务栈、前台服务和通知全部移除，应用收不到生命周期回调；电池白名单、后台权限等常规保活手段无法阻止。
3. Always-on VPN 默认未开启；即使通过 `settings put secure always_on_vpn_app` 配置，PICO ROM 是否在整包停止后由系统重绑 VpnService、OTA 后是否保留，也需要官方确认。
4. 退出记录显示 "by user request / STOP APP"，开发者和用户容易误判为手动停止或清理软件行为，不利于定位。

**七、建议**

1. 请明确 PICO OS 6 空间窗口生命周期策略：关闭应用的最后一个空间窗口时，是否预期对整个包执行 force-stop（等价 STOP APP），而不是仅销毁窗口和 Activity。若是有意设计，建议在 PICO Spatial Engine / PICO OS 6 开发者文档中说明"关闭最后一个空间窗口会停止应用及其前台服务"。
2. 对持有长时前台服务的应用（尤其是 `VpnService`、通话、导航等），建议在空间窗口关闭或切换到沉浸式场景时将应用转为后台而非整包停止，或提供官方保活/豁免机制，使 VPN 等服务不随 2D 窗口关闭而销毁。
3. 请确保 Android 标准 Always-on VPN（`Settings.Secure.ALWAYS_ON_VPN_APP` / `ALWAYS_ON_VPN_LOCKDOWN`）、电池优化豁免和后台运行 AppOps 在 PICO OS 6 上生效，并在 OTA 后保留；系统应能按 Always-on 策略在应用被停止后重新绑定 VpnService。
4. 若资源回收必须终止进程，建议在 `ApplicationExitInfo` 或日志中区分"空间容器关窗回收"与"用户手动停止"，或提供可识别的退出原因，方便开发者和用户排查。

**八、可提供的材料**

可通过反馈渠道补充：03:33–03:34 完整 logcat（含 ContainerManager、ActivityManager、worldspace 全链路）、`dumpsys activity exit-info` 输出、复现录屏、完整构建信息。日志中的序列号、Wi-Fi 信息和个人数据可按要求脱敏。

---

投递备注：PICO 官方论坛 `https://bbs.picoxr.com/` 有公开板块与历史同类帖子（2022 年 Neo3 安装 Clash 帖即记录"不能常驻后台"，`https://bbs.picoxr.com/post/132282`）；设备内"反馈"入口通常可附带日志。同一证据也可在 FlClash 仓库提 issue，引用 #2631（厂商后台限制）与 #2374（不做看门狗），说明 PICO OS 6 的容器关窗 STOP APP 是独立于普通后台限制的新触发路径。

---

## 7. 来源

### 本机证据（只读采集，2026-12-04）

- `/tmp/clash_all_0333_0334.txt`：03:33–03:34 全量 `logcat -b all`（约 4204 行），含容器关闭 → force-stop → exit-info 完整链路。
- `/tmp/clash_events_0332_0336.txt`：03:32–03:36 事件过滤日志（约 1148 行）。
- 本文件写作时（04:17 CST）只读复核：`dumpsys activity exit-info com.follow.clash`（#0/#1）、`settings get global/secure always_on_vpn_app/lockdown`、`pidof com.follow.clash`、`ip -brief addr show tun0`、`dumpsys connectivity`（网络 104）、`dumpsys activity services com.follow.clash`、`dumpsys deviceidle whitelist`。
- 仓库文档与代码（绝对路径）：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit/docs/WIRELESS_AND_NETWORKING.md`（d297b75 关窗 STOP APP 与 START 恢复段、单 VpnService 互斥、FlClash status/stage/probe、phantom 与 deviceidle 命令、tailcat 四层架构）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/FLCLASH_SYNC_ANALYSIS.md`（W14 同步方案与 `spacepro net flclash` 设计；其 secure 命名空间示例正确）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit/docs/PITFALLS_AND_HARDWARE_BUGS.md`（Phantom 修复 §2.3、AWDL/网络坑 §2.5）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit/docs/SM8850P_OFFLINE_BENCHMARKS.md` 与 `/Users/ln/Developer/Personal/pico-space-pro-kit/docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`（Full Space 内存压力与 lmkd）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit/internal/wireless/flclash.go`、`internal/wireless/flclash_probe.go`、`internal/wireless/bridge.go`、`internal/system/doctor.go`、`internal/system/phantom_audio.go`、`internal/system/support_bundle.go`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/BOARD.md`（W31）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/MASTER_BACKLOG.md`（T35）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit/scripts/install-flclash-apk.sh`

### 公开资料

- Android Developers — VPN（VpnService、Always-on、单 VPN 槽位）：https://developer.android.com/develop/connectivity/vpn
- Android Developers — 前台服务类型（Android 14 类型、specialUse、VPN 适用类型）：https://developer.android.com/develop/background-work/services/fgs/service-types
- Android Developers — 用户停止带前台服务的应用（STOP APP 语义）：https://developer.android.com/develop/background-work/services/fgs/handle-user-stopping
- Android 15 行为变更（FGS 超时、BOOT_COMPLETED 限制）：https://developer.android.com/about/versions/15/behavior-changes-15
- Android Developers — Doze 与 App Standby：https://developer.android.com/training/monitoring-device-state/doze-standby
- AOSP `Settings.java`（`ALWAYS_ON_VPN_APP` / `ALWAYS_ON_VPN_LOCKDOWN` 位于 `Settings.Secure`）：https://github.com/aosp-mirror/platform_frameworks_base/blob/main/core/java/android/provider/Settings.java#L8284
- Phantom cached/empty processes 文档（32 上限与关闭命令）：https://github.com/agnostic-apollo/Android-Docs/blob/master/en/docs/apps/processes/phantom-cached-and-empty-processes.md
- Termux #2366（Phantom 进程查杀）：https://github.com/termux/termux-app/issues/2366
- FlClash 仓库（START/STOP/TOGGLE Intent、mihomo TUN）：https://github.com/concord-net/FlClash （上游主线 `https://github.com/chen08209/FlClash`；kit 安装脚本默认取 concord-net 镜像 release v0.9.5）
- FlClash #2961（Android native Vulkan 崩溃；VpnService 与 UI 同进程）：https://github.com/concord-net/FlClash/issues/2961
- FlClash #2374（拒绝内置核心看门狗）：https://github.com/concord-net/FlClash/issues/2374
- FlClash #2104（拒绝挂起保活开关）：https://github.com/concord-net/FlClash/issues/2104
- FlClash #1785（Android 16 specialUse 权限 SecurityException）：https://github.com/concord-net/FlClash/issues/1785
- FlClash #2631（隔夜断连与厂商后台限制、电池建议）：https://github.com/concord-net/FlClash/issues/2631
- FlClash #2976（开机/被杀自启靠 Always-on VPN）：https://github.com/concord-net/FlClash/issues/2976
- FlClash #2912（外部核心重启入口请求）：https://github.com/concord-net/FlClash/issues/2912
- FlClash Android 电池/后台保活指南（厂商路径）：https://clashopen.com/ko/blog/articles/flclash-android-battery-background-dropout-2026.html
- SakuraFrp — Android 后台任务与厂商省电路径：https://doc.natfrp.com/launcher/android-bgtask.html
- PICO Developer — Project Swan / PICO OS 6 FAQ（OS6/OS5 分界、Shared Space 多应用、Android 兼容）：https://developer.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/
- PICO 社区论坛 — 如何在 Pico Neo3 安装 Clash 并后台运行（2022，"不能常驻后台"）：https://bbs.picoxr.com/post/132282
- PICO 社区论坛 — Pico 玩 VRChat 全攻略（2026 更新）：https://bbs.picoxr.com/post/7692802731882348571
- OpenClash：https://github.com/vernesong/OpenClash ；mihomo：https://github.com/MetaCubeX/mihomo ；v2rayNG：https://github.com/2dust/v2rayNG ；tailcat：https://github.com/tailscale/tailcat
- Meta Horizon OS 背景（Android/AOSP 基础、浮动 2D 窗口）：https://en.wikipedia.org/wiki/Meta_Horizon_OS

**调研证据缺口**：Reddit、Meta 论坛、酷安、贴吧在调研环境中被反爬/验证码拦截，未取得可引用的 Quest/国内社区具体帖子 URL；Quest 侧"路由器代理 + Always-on"的做法与 Android 机制一致，但具体社区案例未直接核验，不作为本文件结论依据。
