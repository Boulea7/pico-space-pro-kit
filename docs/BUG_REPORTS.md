# BUG_REPORTS.md — PICO Space Pro 硬件 / 系统 / 官方客户端缺陷台账

> 文档性质：本项目（`pico-space-pro-kit`）在真机使用与 QA 中发现的 PICO Space Pro 硬件、PICO OS、PICO Connect / 官方运行时缺陷的统一登记册。
> 建册日期：2026-12-04（CST）。证据截止：2026-12-04 04:05 CST（与 [`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md) 核查窗口一致）。
> 维护分支：`claude/takeover-board`（Claude 接管泳道）；主工作树由 Codex 会话单一写入，本文件为独立新增文件。
> 配套台账：[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md)（T30/T32/T34/T35 等任务项）、[`BOARD.md`](BOARD.md)（W14/W31）、[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)（完整避坑库与修复命令）。

## 0. 基线环境与编写规则

### 0.1 设备与软件基线（除条目另有注明外，所有条目均在此基线上观测）

| 项 | 版本 / 值 | 来源 |
| --- | --- | --- |
| 设备 | 零售量产锁机版 PICO Space Pro，机型 `B3110`，代号 `swan`，序列号脱敏为 `PB3110****` | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 文首基线；只读 `getprop`/`adb devices` 核查 |
| SoC / 内存 | Qualcomm `SM8850P`（Snapdragon 8 Elite 档）/ 16 GB LPDDR5X | 同上 |
| 系统 | PICO OS `6.3.0`；Android 16（SDK 36）；Linux 内核 `6.12.58` | 同上；[`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md) 文首 |
| 主力 Mac | Mac Studio（Apple M5 Max，2026 款），macOS `27.0.1` | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 3、7 行；已发反馈信正文；2026-12-04 只读 `sw_vers` 与 `system_profiler SPHardwareDataType` 复核（Mac17,14 / Apple M5 Max / macOS 27.0.1 Build 26A434） |
| PICO Connect Mac 版 | `20.6.7`（Mac 包 `pico_connect_pc_swan` `v20.6.7.8`；内置 `PICOStreamingService.pkg` `2.5.6.7`） | [`research/claude-sweep/streaming-display.md`](research/claude-sweep/streaming-display.md) 第 13 行（20.6.7 轨道）；2026-12-04 只读核对本机 `/Applications/PICO Connect.app/Contents/Resources/__META-INF__/publish_info.json`（`repo=pico_connect_pc_swan`、`base_version=20.6.7`、`publish_version=20.6.7.8`）与内置 `PICOStreamingService.pkg` PackageInfo（`version="2.5.6.7"`，已装服务 `/Library/Application Support/PICO Streaming Service.app` 同为 2.5.6.7）；QA 目录 `Network-FlClash-device/PICO官方服务域名.md` 记录官网下载工件 URL 含 `pico_connect_pc_swan/macOS_universal/20.6.7/20.6.7.8`。注：streaming-display 第 17/44/158 行所写 macOS DMG 文件名 `20.6.7.6` 与官网当前工件 `20.6.7.8` 不一致，版本以本机 publish_info 与官网下载 URL 为准 |
| 头显互联组件 | `com.picovr.picostreamassistant` `20.6.7`；原生投屏 `com.pvr.picocast` `1.7.1`、`com.picoxr.mirrorcast` `11.0.0`（端口 3342） | [`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md) P11、P03；2026-12-04 只读 `dumpsys package` 复核三个 versionName 一致（另核 `ro.build.display.id=6.3.0`、Android 16/SDK 36、内核 `6.12.58`、`ro.soc.model=SM8850P`、MemTotal≈15.0 GiB） |
| 官方扩展坞 | PICO 互联扩展坞（DP / HDMI / 全功能 USB-C 三输入 + 实体切换键 + PD 供电）；坞固件版本本次未读取，**待实测** | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) 第 9、24 行 |

### 0.2 编号、状态与证据规则

- 缺陷编号格式 `BUG-2026-NNN`，按建册顺序续号；同一问题在不同渠道的反馈合并到同一 ID。
- 报告状态取值：`已外发·待回复` / `已成稿·未发送` / `仅仓库登记` / `上游已登记` / `社区报告·未独立复现` / `已缓解·待验收` / `证据不足·待取证`。
- 所有事实性描述后附来源（仓库文档相对链接、命令、官方 URL 或仓库外 QA 证据目录名）。仓库外证据位于本机 QA 目录 `PICO-XR-QA-2026-12-04/`（含脱敏 JSON、回执、截图与视频），**不入库、不在本文写绝对路径**。
- 未完成复测或根因未判定的内容一律标注 **待实测**。
- 脱敏：不含完整序列号（统一 `PB3110****`）、私网 IP（统一 `<private-ip>`）、个人邮箱/姓名/电话、Token、Wi-Fi 名称与口令、`/Users/<用户名>` 绝对路径。官方公开渠道地址（如官网公布的售后邮箱）属于渠道事实，予以保留。
- 任何对外发送（邮件、工单、反馈表单）必须先经用户预览并由用户确认；本文件附录草稿一律为未发送状态。防重规则：第三虚拟屏问题已有一封首报邮件，补发只能作为跟进/补充证据，不得重复首报（见第 4 节）。

### 0.3 台账统计（截至 2026-12-04 04:05 CST）

| 指标 | 数量 | 说明 |
| --- | --- | --- |
| 登记缺陷 / 问题条目 | 18 | BUG-2026-001 至 018 |
| 已实际外发的 PICO 官方反馈 | 1 封 | 仅 BUG-2026-001 第三虚拟屏首报邮件；无工单编号 |
| 含可直接粘贴的中英反馈草稿 | 1 份 | 附录 A（BUG-2026-001 补充证据稿，未发送） |
| 已有上游公开 issue | 2 组 / 共 5 个 | BUG-008（sherpa-onnx#3490，2026-12-04 经 GitHub API 核对为 closed，标题即 SIGILL/升级 ORT 1.24.4）、BUG-016（webspatial-sdk #1340/#1325/#1286/#1209，均 open，标题与逐条规避对应） |
| 本机已部署缓解并在运行 | 2 项 | BUG-004 的 `spacepro mac audio-guard`；BUG-006 的 phantom 解除设置 |

---

## 1. 缺陷登记表（主表）

> 表中「复现步骤」为摘要，完整步骤与证据见第 2、3 节对应条目。链接均为仓库内相对路径。

| ID | 标题 | 首次发现 | 版本 / 环境 | 复现步骤（摘要） | 证据位置 | 影响 | 规避 / 缓解 | 报告状态 | 下一步 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| BUG-2026-001 | 第三块虚拟桌面无法稳定使用：三屏已枚举但第三路无编码样本；「添加屏幕」申请第四屏约 2 秒后创建返回 `-1` | 2026-12-03 至 12-04 三屏 QA；完整时序 2026-12-04 01:13–01:57 CST（带留证的「添加屏幕」-1 终验在 01:57，晚于 01:55 首报邮件）；现场报告 02:18 落稿 | OS 6.3.0 / Android 16；PICO Connect Mac 20.6.7（swan 包 20.6.7.8）；macOS 27.0.1；M5 Max Mac Studio；官方坞 USB-C 档，USB 10 Gb/s | 坞切 USB-C → Mac 枚举三块 4K90 `PICO Streaming Display` → 会话只订阅/编码两路（Display 0 被头显请求停止后未再申请）→ 保持两路时点一次「添加屏幕」→ Mac 收到新建 90Hz 虚拟屏请求 → SDK 记三屏分配上限 → 约 2s 返回 `-1` | [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)「三块桌面已分配，头显只用两块」；[MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md)；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P08/OK-11；QA 目录 `PICO-XR-QA-2026-12-04/三屏与空间研究/`（`Mac屏幕订阅时序.json`、`PICO官方售后投递回执.json`、`PICO互联第三个桌面反馈.txt`）；本文件附录 A | 核心办公诉求「头显内同时摆三个独立 Mac 桌面」不成立；三屏布局、跨屏键鼠与多窗口工作流不可用 | 先用两块虚拟屏；或 HDMI 档用一块 4K30 有线屏 + 两块虚拟屏（受 BUG-002 限制）；重连后用 `spacepro mac display-check --stream-status --json` 核对订阅路数；关注 Virtual Desktop Mac streamer（Quest 3 支持 3 虚拟屏，但官网设备列表未列 Space Pro，**待实测**） | **已外发·待回复**：2026-12-04 01:55 CST 经个人 Gmail 发 PICO 中国官方售后 `service@picoxr.com`，纯文本、单收件人、无附件；回执 `officialTicketNumberReceived=false`；截至 12-04 04:05 无回复/工单（[GAPS P08](handoff/GAPS_connectivity.md) 记发送时间为 2026-12-03 01:55，与回执 UTC 时间戳 `2026-12-03T17:55:46Z`（= CST 12-04 01:55）差一天，**待本人以 Gmail 已发件核对**）。附录 A 为补充证据中英稿，**未发送** | 用户本人查 Gmail 回复与工单；确认后把附录 A 作为首报线程跟进或发互联开发者渠道；授权窗口按 T32 重跑带留证加屏（三屏各放 [`../examples/display-cadence/index.html`](../examples/display-cadence/index.html) 独立编号卡），对照 USB 直连/坞/无线；判定「3 屏硬配额设计」还是「第三路订阅缺陷」 |
| BUG-2026-002 | 官方坞 HDMI 输入被锁在 4K25/30：EDID 呈 HDMI 1.4 能力画像（CTA 4K 仅 VIC94/95，TMDS 最高 340 MHz，FRL=0） | 2026-12-04 凌晨同场坞测试（Codex 坞专项 CODEX#14–23） | 同基线；Mac 后置 HDMI 2.1 口；坞固件版本未记录（**待实测**）；EDID 对端名称 `AORUS FO32U2P` | Mac HDMI → 坞 HDMI 输入 → 坞主机口 → 头显；坞实体键切 HDMI；`system_profiler SPDisplaysDataType` 与 EDID 解析：当前 3840×2160@29.999，4K 可选仅 25/30Hz；2560×1440 有 60Hz；EDID 三块 128B 校验通过，TMDS 340MHz、SCDC 锁定但 FRL=0 | [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md) HDMI 表与「提给 PICO 的反馈」第 1 条；[research/claude-sweep/streaming-display.md](research/claude-sweep/streaming-display.md) 第 6–7 条分层分析；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P07；[handoff/MASTER_BACKLOG.md](handoff/MASTER_BACKLOG.md) T30 | HDMI 输入无法 4K60/4K90，高刷与文字流畅度受限；与官方「DP 直连最高 4K90」口径存在差距；使用者另报告偶发 1–2 秒画面停顿（60s 显示时钟采样 1794 次回调、最大间隔 44.3ms、无 >100ms 间隔，停顿未对时定位） | 改用坞 USB-C 档获得三块 4K90 虚拟屏（但走 USB 数据 + PICO Connect 虚拟屏，非原生 DP Alt Mode）；HDMI 下试 2560×1440@60（模式已枚举，切换**待实测**）；Mac 雷雳 → USB-C 转 DP 线 → 坞 DP_IN 对照（**待实测**，U-6）；换 Ultra High Speed 线/换口对照；Mac 侧强刷 EDID 不能突破坞接收端画像 | **已成稿·未发送**：四条坞/显示问题已写入现场报告「提给 PICO 的反馈」；实际外发仅 BUG-001 一封（[GAPS P17](handoff/GAPS_connectivity.md) 核查结论），HDMI 条目无单独回执、无工单 | 按 T30/P07 做接线 × 坞输入档 × 刷新率矩阵（需用户实体切换授权）；HDMI 侧试 1440p60/1080p 高刷与换线；停顿用 Mac 显示时钟 + 头显 SurfaceFlinger/录屏对时；结论随反馈包（GAPS P17）经用户确认后发出 |
| BUG-2026-003 | FlClash（`com.follow.clash` 0.9.5）进入沉浸模式 / 主窗口被空间窗口管理器关闭后，Android 以 `STOP APP` 终止同包进程与 VPN 前台服务，TUN 断开、回环代理拒连 | 2026-12-04（[BOARD.md](BOARD.md) W31 立项「FlClash 进沉浸模式被系统停止」；同日文档记录一次真机恢复） | PICO OS 6.3.0 / Android 16；FlClash `0.9.5`（versionCode 2026114607）；TUN 模式；设备已导入配置并授权 VPN | 头显运行 FlClash TUN（tun0、fake-ip、DoH 已实测上线）→ 进入沉浸模式或 PICO 空间窗口管理器关闭 FlClash 主窗口 → 同包进程与 VPN 前台服务被 `STOP APP` 终止 → `127.0.0.1:7890` 回环代理拒连；恢复命令 `adb shell am start -a com.follow.clash.action.START -p com.follow.clash` 后 probe CONNECT 成功、远端 HTTPS 200 | [handoff/FLCLASH_SYNC_ANALYSIS.md](handoff/FLCLASH_SYNC_ANALYSIS.md) 第 2.2 节时间线（STOP APP 与 Intent 恢复）、第 3.1 节 H 行（always-on/START action）、第 4 节保活设计；[BOARD.md](BOARD.md) W31（计划产物 `docs/handoff/FLCLASH_KEEPALIVE.md` **尚未落库**）；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P14 | 代理/VPN 在进入沉浸体验或关窗后中断，依赖代理的 AI/网络流量与分流规则失效；需人工或脚本重新拉起 | 授权持久后用 `am start -a com.follow.clash.action.START` 零点击恢复（已验证）；执行 Doze 白名单 `dumpsys deviceidle whitelist +com.follow.clash` 与 phantom 解除（BUG-006）；配置系统 Always-on VPN（`always_on_vpn_app`，PICO ROM 重启持久性**待实测**）；规划设备端 guard 与窗口排除策略（W31/P15） | **仅仓库登记**：W31 要求的只读日志取证、保活方案与官方反馈草稿均未完成；未向 PICO 或 FlClash 上游报告 | 建 `docs/handoff/FLCLASH_KEEPALIVE.md`：下次复现时抓 `logcat`/`dumpsys activity` 定位 STOP APP 发起者（沉浸切换 vs 关窗），做保活/Always-on 重启复验；取证后再决定是否向 PICO 反馈 ROM 后台管理问题（需用户授权外发） |
| BUG-2026-004 | PICO Connect macOS `ps_server` 在头显麦克风已关闭（`audio.mic=false`）时仍依据残留 `changeDefaultMic=true` 抢占 CoreAudio 默认输入到「PICO 虚拟麦克风」，并对第三方外部 USB 麦（BOYA CastMic S60）写 `kAudioDevicePropertyMute=1` 硬件静音 | 2026-12-02 起多次 USB 重插/无线重连/休眠唤醒复现；2026-12-03 受控恢复验证 | macOS 27.0.1；PICO Connect Mac 20.6.7（`ps_server`）；配置文件 `~/Library/Application Support/PICO Connect TMP/settings.json`；外部麦 BOYA CastMic S60 | PICO Connect 设置中关闭头显麦克风（`mic:false`）但「自动切换默认麦克风」仍开（`changeDefaultMic:true`）→ 触发一次会话重建（USB 重插/无线重连/休眠唤醒）→ CoreAudio 默认输入被切到 PICO 虚拟麦，S60 静音属性被写 1 → 会议/录音无声，手动切回默认仍无声直到解除底层静音 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.1（配置实证、英文 Official Fix Request 三条、2026-12-03 恢复数据：S60 回默认、`mute=0`、录音峰值 0.013605）；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P01/P16；[handoff/MASTER_BACKLOG.md](handoff/MASTER_BACKLOG.md) T34 | 飞书/Zoom 会议、语音转写、桌面录音瞬间无声；默认输入被反复劫持；多麦工作流不可靠 | 界面关闭「自动切换默认麦克风」或把 settings.json 的 `changeDefaultMic` 改 `false`（更新可能还原）；安装事件驱动守护 `spacepro mac audio-guard install --prefer-mic "BOYA" --fix-pico-settings --confirm`（用户级 LaunchAgent `com.boulea7.s60-mic-guard`，监听默认输入与静音事件并自愈；`spacepro mac audio-guard audit/status` 可只读核查） | **已成稿·未发送**：PITFALLS §1.1 内含可直接提交的英文修复建议（Component/Repro/Actual/Expected），但无独立反馈包、无发送回执、无工单（GAPS P16）；本地守护已部署运行 | 完成 T34：20 次重连抢占演练采恢复时延 p50/p95 与电平、重启 Mac/Hub/头显后保持断言、10 分钟真人会议远端确认；合并双份 Swift 守护源；反馈稿按 GAPS P16/P17 脱敏打包，用户预览授权后发送 |
| BUG-2026-005 | PICO OS 6 空间容器中 `SpatialLaunchActivity` 将宿主 `DecorView` 保持 `View.INVISIBLE`，导致 Spatial Compose 内嵌裸 Android `WebView`（Chromium `AwContents`）判定 `visibilityState="hidden"`、渲染 0 FPS 整区空白（DOM/无障碍树正常）；未声明 NoTitleBar 主题时黑色旧版 ActionBar 裁切窗顶约 18dp | 2026-12-03 Spatial Compose 真机集成期间（桌面预览/模拟器不复现，仅真机空间合成器稳定复现） | PICO OS 6.3.0 / Android 16；Spatial Compose（BOM 6.3.4）+ 系统 WebView/Chromium；`dumpsys activity top` + Chrome DevTools 实证 | Spatial Compose `AndroidView` 内嵌标准 `WebView` 加载页面 → DOM 加载完成、节点树可见，但头显画面整块空白；DevTools 读 `document.visibilityState==="hidden"`、帧率 0；若 Manifest 未挂 `Theme.Translucent.NoTitleBar.Fullscreen`，窗顶出现黑色标题栏裁切按钮 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.6（根因、`SpatialVisibleWebView` 完整 Kotlin 模板、必备四件套、NoTitleBar 修复）；快速总览表第 11 行 | 混合原生 + WebView 的空间应用在真机上「上线即黑屏」；窗顶 UI 被裁切；只在真机暴露，极易漏测 | 使用项目提供的 `SpatialVisibleWebView` 子类（覆写 `getWindowVisibility/isShown/各 visibility 回调` 强制 VISIBLE + `onResume/resumeTimers`）；`enableSlowWholeDocumentDraw()`；`LAYER_TYPE_HARDWARE` + Manifest `hardwareAccelerated="true"`；非透明底色；CSS 强制 `html,body,#root` 100% 高；Application 与 Activity 均挂 NoTitleBar 主题 | **仅仓库登记**：根因与 `SpatialVisibleWebView` 完整 Kotlin 模板已入 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.6，并被 README 与 `skills/spacepro/SKILL.md` 索引；2026-12-04 全仓 grep 复核 `examples/spatial-compose-kotlin/` 内无 WebView 代码、尚无该对照 Demo（即下一步项）；未向 PICO 报告（属 OS 6 空间容器窗口可见性策略，是否为预期行为待官方确认） | 在 `examples/spatial-compose-kotlin/` 补一个可运行复现/修复对照 Demo；授权窗口真机录屏归档前后对照；可将「空间容器应向宿主 View 报告可见性」整理为官方反馈条目（并入 GAPS P17 反馈包，待用户授权） |
| BUG-2026-006 | Android 16 Phantom Process Killer 默认限制全局幽灵子进程 ≤32，头显上 `tailcat`、`spacepro-sshd`、Termux/proot、本地 Python/Node 守护运行数分钟后被 `SIGKILL`（Signal 9） | 2026-12-02 起后台服务反复被杀观察 | PICO OS 6.3.0 / Android 16（AOSP ActivityManager 幽灵进程监控） | 部署多个用户态后台守护（tailcat serve、sshd、Termux）→ 数分钟内进程消失；`logcat`/退出信号为 SIGKILL；`device_config` 中 `max_phantom_processes` 默认 32 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.3；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P15（已执行解除，`max_phantom_processes=2147483647`） | 无线桥、SSH、隧道、离线 AI 服务等后台能力无保活时几分钟即断；自动化链路不稳定 | 已执行 `spacepro system phantom-fix --confirm`（等价三条 `device_config/settings put`）；配合设备端 guard 与 Mac 侧 doctor（P15 待补）；OTA 后需 `spacepro doctor` 复核标志是否重置 | **已缓解·待验收**：设置已写入并经 12-04 核查（tailcat/sshd 长时在线）；重启/OTA 持久性未验收；未向 PICO 报告 | 补重启后标志与进程自启验收；把「PICO ROM 应放宽或白名单开发者后台进程」列入官方反馈候选 |
| BUG-2026-007 | 同一头显同时存在无线 ADB（`127.0.0.1:15555`）与 USB ADB 时，对 USB 串口执行 `adb reverse` 会把同端口反向隧道的传输句柄从无线 TCP 静默覆盖为 `UsbFfs`；拔掉 USB 线后所有反向隧道（3333/8081/18660/18662/19514/9477/9488/9499）瞬间清空 | 2026-12-04 凌晨拔线终验时发现 | Android 16 `adbd`；adb 37.0.3；双 transport 同指一台 B3110 | 先对无线 serial `reverse tcp:<port>`，再对 USB `<serial>` 同端口 `reverse` → `adb reverse --list` 中该隧道显示 `UsbFfs` → 拔 USB → 内核关闭 UsbFfs 描述符 → 头显内全部反向端口失效 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §2.1；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P12/P13；[MAC_DISPLAY_CHECK.md](MAC_DISPLAY_CHECK.md) 同仓命令体系 | 拔线后 OpenLark/Persona/Buffin/NetSight/HoloVoice/GazeDrop 等所有经 reverse 的本地服务全部不可达；无线工作流中断 | 铁律：无线模式下只对 `127.0.0.1:15555` 绑 reverse，严禁对 USB serial 绑定；改用支持 `tcpip-forward` 的静态 `spacepro-sshd` 走 `ssh -R`（绕开 adbd）；统一由 `spacepro wireless up` 托管 | **仅仓库登记**：属 adbd 反向隧道按端口全局表 + 传输覆盖的通用行为被双 transport 用法触发；仓库已加防护与文档；非 PICO 专属工单 | 在 `spacepro wireless doctor` 增加 reverse 传输归属校验（发现 `UsbFfs` 即报警）与保活重绑（P12）；物理拔线终验留档（U-5） |
| BUG-2026-008 | Snapdragon 8 Elite（`SM8850P`）+ Android 16 上，旧版 ONNX Runtime（≤1.23.2）初始化即 `SIGILL`（Signal 4 非法指令）：Android 16 限制非特权进程读 `ro.hardware.chipname`，旧 ORT 误判并执行不兼容的 SME1/SME2 向量指令 | 2026-12-03 离线语音栈集成期间 | `SM8850P` / Android 16；ONNX Runtime ≤1.23.2；`sherpa-onnx` 旧 AAR | 在 Space Pro 上加载 sherpa-onnx/旧 ORT AAR（含模型初始化）→ 进程硬崩溃 `SIGILL`；桌面/模拟器不复现 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.2；上游议题 [k2-fsa/sherpa-onnx#3490](https://github.com/k2-fsa/sherpa-onnx/issues/3490) | 端侧 ASR/VAD/声纹等离线 AI 应用无法启动；比赛/产品交付受阻 | 升级 ONNX Runtime ≥1.24.4；采用 `sherpa-onnx-static-link-onnxruntime-2.0.3.aar`（静态内嵌 ORT ≥1.24.4、16KB 对齐）；`abiFilters=["arm64-v8a"]` | **上游已登记**：官方 issue #3490；本项目已按修复方案验证路线；无需向 PICO 报告（第三方库兼容性） | 离线栈各应用统一锁定 v2.0.3 静态包；在 [`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md) 回填真机崩溃/修复对照 |
| BUG-2026-009 | WebSpatial 运行时 `SpaceWebAppRuntime`（`com.picoxr.webapp.runtime`）激进缓存同源 `app.webmanifest`：修改窗口尺寸、`baseplate_visibility` 等后直接刷新不生效 | 2026-12-02/03 WebSpatial 开发期间 | PICO OS 6.3.0；WebSpatial（Chromium M138 内核）；`com.picoxr.webapp.runtime` / `com.picoxr.webappservice` | 修改 `app.webmanifest`（`xr_main_scene` 宽高、`baseplate_visibility`）→ 重新 `pico-cli url launch` → 窗口形态不变；强制停止运行时后重启才生效 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) 快速表第 10 行、§3.5；[`VISIONOS_MIGRATION_AND_PITFALLS.md`](VISIONOS_MIGRATION_AND_PITFALLS.md) | 开发者改配置后误判代码无效；迭代效率低；用户侧可能看到旧窗口形态 | `adb shell am force-stop com.picoxr.webapp.runtime`（必要时连 `com.picoxr.webappservice`）后重新启动；DevTools 选 `com.picoxr.webapp.*` 目标；调试广播开启方式见 PITFALLS §3.5 | **仅仓库登记**：缓存行为可由开发者强制停止绕过；未外发 | 可在 `spacepro xr webspatial-dev` 中自动加 force-stop 步骤；若官方有缓存策略改进渠道可一并反馈 |
| BUG-2026-010 | `scrcpy` 默认开启音频转发，抓取头显画面后拔线/异常退出时未释放 `STREAM_MUSIC` 路由（切到 `remote_submix`），导致头显外放扬声器完全无声（音量条正常） | 2026-12-02 安装 scrcpy 5.0.1 后使用期间 | PICO OS 6.3.0；scrcpy（默认带音频） | 运行不带 `--no-audio` 的 `scrcpy` → 拔线或退出 → 头显扬声器无声；`dumpsys audio` 可见 STREAM_MUSIC 路由异常/Muted | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.2 第 3 条 | 头显媒体/提示音无声，易误判硬件扬声器故障 | 铁律：永远 `scrcpy --no-audio`；统一用 `spacepro cast camera`（硬编码 `--no-audio`）；误触发后 `spacepro system audio-doctor` 或 `dumpsys audio` 检查路由 | **仅仓库登记**：第三方工具与 Android 音频路由交互问题；项目侧已立规与工具兜底 | 在 cast 文档与 SKILL 中保留禁令；audio-doctor 增加 remote_submix 残留检测（如尚未覆盖） |
| BUG-2026-011 | PICO Connect 麦克风回传延迟在 VRChat/SteamVR 场景切换后阶梯累积至 1–5 秒：社区逆向定位为 `PicoStreamingMicrophone` 采集流重开时 100ms Audio Sink 旧缓冲未冲刷（`fz6m` 根因） | 社区长期高频报告（`r/PicoXR`）；本项目 12-02/03 串流测试期间知晓，**未在本机独立复现** | PICO Connect（版本随社区报告，本机 20.6.7 未做累积演练） | 串流中切换世界/加载过场 → 应用释放并重开 `PicoStreamingMicrophone` → 麦回传延迟逐次叠加 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §1.2 第 1 条；社区保活工具 [Kill11/PicoStreamingMicrophoneKeeper](https://github.com/Kill11/PicoStreamingMicrophoneKeeper) | 语音串流/会议中声音严重滞后，协作不可用 | 用 PicoStreamingMicrophoneKeeper 保活采集通道；累积后重启 PICO Connect 音频通道/重连清零；办公场景改用独立 USB 麦 + audio-guard（BUG-004）避开该链路 | **社区报告·未独立复现**：根因与缓解来自社区逆向与开源工具；未向 PICO 报告 | 在授权会议/串流窗口做场景切换延迟累积复测（与 P02 音频验收同窗口）；若复现，将缓冲冲刷问题并入官方反馈包 |
| BUG-2026-012 | 头显会话期间两次自动重启（AGY#41/#42，2026-12-02）原因未归档；另确认 2026-12-03 00:05:33 一次重启与 `vm run-microdroid` 实验触发的看门狗重启强相关（boot reason `autoboot,charger`，电量 59%、温度正常，另有两份 SYSTEM_TOMBSTONE） | 2026-12-02 会话期间两次；已确认一次在 12-03 00:05 | PICO OS 6.3.0；`ro.boot.bootreason=autoboot,charger`；Gunyah/Microdroid 实验环境 | 历史两次重启时的 logcat/last_kmsg/pstore/dropbox 未系统采集，环形日志可能已轮转；Microdroid 负例可复现看门狗重启 | [handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P24；[`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)（Microdroid 重启负例）；[handoff/FLCLASH_SYNC_ANALYSIS.md](handoff/FLCLASH_SYNC_ANALYSIS.md) 时间线 12-03 00:05 | 未知原因重启会中断长时 QA/串流/后台任务；无法判断是系统稳定性、供电还是实验操作导致 | 重启后尽快采集 `/sys/fs/pstore`、`dumpsys dropbox`、`logcat -b crash`、tombstones、PICO `dload/logcatch`；避免在生产会话中跑 Microdroid 实验 | **证据不足·待取证**：AGY#41/42 归因结论为「证据不足」；Microdroid 一次已有文档化因果线索 | 实现 `scripts/spacepro-reboot-forensics.sh`（纯只读，GAPS P24）；下次重启后授权采集并回填本条目；必要时向 PICO 提交 dropbox/pstore 证据 |
| BUG-2026-013 | Mac 版 PICO Connect 20.6.7 内置「问题反馈」表单的必填头戴型号列表只有 PICO 4 / PICO 4 Pro / PICO Neo 3 / PICO 4 Ultra，缺少 PICO Space Pro（也无「其他」），消费端故障无法经客户端表单按正确机型提交 | 2026-12-04 01:53 渠道核对（QA 证据 `PICO官方反馈入口.md`，经无障碍树读到本版本表单定义） | PICO Connect Mac 20.6.7；表单字段含头戴型号/问题类型/描述/电脑类型/路由器连接方式/头显应用版本/电脑连接方式 | 打开 PICO Connect → 帮助中心 → 问题反馈 → 必填型号下拉无 Space Pro → 无法完成提交 | QA 目录 `PICO-XR-QA-2026-12-04/三屏与空间研究/PICO官方反馈入口.md`（仓库外）；渠道页 [PICO 中国服务支持](https://www.picoxr.com/cn/support) | 用户经官方客户端反馈时机型无法准确选择，工单可能错派；迫使改用邮箱 | 经官方售后邮箱 `service@picoxr.com` 明确写明机型 B3110/Space Pro（BUG-001 已采用）；或开发者工单门户 | **仅仓库登记**：渠道缺项已记录；未向 PICO 单独报告 | 把「表单型号列表补 Space Pro」作为一条渠道问题并入反馈包；用户可在反馈中顺带提及 |
| BUG-2026-014 | 低电量时 Micro-OLED 偶发静默降刷或 PWM 滚动条纹干扰（首发买家实测视频）；本项目设备在低电量条件下未复测 | 2026-12-02 前后首发期社区买家视频（B 站 `BV19Bk6zoEFz`，作者名见 [PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §3.4 索引） | PICO Space Pro 零售机；Micro-OLED 面板；电量过低场景 | 电量低时使用 → 画面出现滚动条纹/刷新率下降；充电或电量回升后是否消失未在本项目验证 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4 第 5 条第 4 点（视频作者「路遇兔」）；B 站视频 [BV19Bk6zoEFz《Pico Space Pro 第一手开箱》](https://www.bilibili.com/video/BV19Bk6zoEFz)（2026-12-04 经 B 站公开 API 核对 BV 号、标题与作者存在；低电量 PWM 内容未逐帧核验） | 细字阅读/编码场景视觉干扰；可能被误判为面板硬件故障 | 保持电量 >20%；桌面开发接稳压 PD（同时避免 100% 高温久充，见 PITFALLS §3.4 电池保养） | **社区报告·未独立复现**：单一首发买家视频来源 | 授权窗口在低电量（或模拟）下用 display-cadence/相机慢门复测 PWM 与 DFPS；若复现则取证并反馈 |
| BUG-2026-015 | PICO Connect 与 PICO Developer Center（PDC 1.5.1）底层争抢同一套桌面/投屏会话句柄（`ps_server`），两者串流/投屏互斥：同时开启会导致会话失败或互相抢占 | 2026-12-02/03 工具链调试期间确认 | PICO Connect 20.6.7；PDC 1.5.1；共用 `ps_server` | PICO Connect 正在看桌面虚拟屏时调用 PDC 投屏/串流（或反向）→ 会话冲突；12-04 QA 中原生 PicoCast 端点曾出现 HTTP 404 / DEVICE_BUSY(-2) / ALREADY_ERROR(-4)（三屏/Connect 会话互斥占用） | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.5 第 3 条；[handoff/GAPS_connectivity.md](handoff/GAPS_connectivity.md) P03 | 自动化切换投屏路径时易踩互斥；QA 媒体端点偶发不可用 | 开 PDC 前彻底退出 PICO Connect，反之亦然；`spacepro xr app-function` 与 `spacepro doctor` 已内置互斥保护；QA 前确认无三屏/Connect 会话 | **仅仓库登记**：属官方两产品会话管理设计冲突；项目侧已加保护 | 在 runbook 中固化互斥检查；若需并行观测请向 PICO 提出会话隔离需求（反馈候选） |
| BUG-2026-016 | WebSpatial SDK 四个高频公开缺陷：`#1340` 元素 z=0 平面遮挡/Z-Fighting；`#1325` Volume `webmanifest` 尺寸边界异常回退；`#1286` Radix `createPortal` 逃逸空间层；`#1209` Tailwind 默认不透明背景盖死透明玻璃窗 | 2026-12-04 调研取证（issue 为社区持续报告） | `webspatial/webspatial-sdk`（PICO OS 6 WebSpatial，Chromium M138） | 按各 issue 最小复现：空间子元素停 z=0；volume manifest 单位/超限；Radix Dialog Portal 挂 document.body；Tailwind `bg-white` 根节点 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.5 第 4 条（含逐条规避）；[`VISIONOS_MIGRATION_AND_PITFALLS.md`](VISIONOS_MIGRATION_AND_PITFALLS.md) | WebSpatial 应用出现遮挡、弹窗错位、透明窗失效；影响上架质量 | 正向 Z 偏移 ≥1px/4dp；manifest 写齐 width/height/depth 并清运行时缓存；Portal `container` 指向空间面板 Ref 或用 Subwindow；`html,body,#root{background:transparent!important}` + `baseplate_visibility:"hidden"` | **上游已登记**：四个 issue 均在官方 `webspatial/webspatial-sdk` 仓库公开；本项目文档给规避 | 跟踪 issue 修复版本；`tools/spatial-lint` 可加对应守卫；参赛应用回归四项 |
| BUG-2026-017 | 中国大陆零售固件无 GMS（Google Mobile Services）：Google ML Kit Translate /  bundled Play 模型、Play Services Location、Play Integrity 等在离线或无 GMS 环境静默挂起、模型下载永久失败或抛 `ApiException` | 2026-12-02 设备基线取证确认（`GMS=false`） | 国行 B3110 / PICO OS 6.3.0；无 Play 服务 | 集成 ML Kit 翻译/文本等依赖 GMS 的能力并在国行机运行 → 功能静默失败 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.3；[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)；`spacepro offline probe --json` 报 `gms=false` | 依赖 GMS 的第三方 SDK/应用在国行机不可用；侧载 APK 功能残缺 | 全程 GMS-free 端侧栈：sherpa-onnx v2.0.3（ASR/VAD/声纹）、HY-MT1.5-1.8B/llama.cpp/LiteRT-LM（翻译）、PICO SpatialML（视觉） | **仅仓库登记**：区域固件策略（cn/row/us 三区割裂），非单点缺陷；已形成替代栈并真机验收 | 若产品需海外版功能对照，另备 row/us 版本设备；可向 PICO 确认国行是否有 GMS 可选方案 |
| BUG-2026-018 | PICO OS 6 首发版本部分应用之间暂不支持原生跨 App 拖拽传文件/内容（首发创作者实测） | 2026-12-02 前后首发评测（B 站 `BV1Sv1CzTEX6`，出处见 [PITFALLS](PITFALLS_AND_HARDWARE_BUGS.md) §3.4） | PICO OS 6.3.0 首发周期 | 在两个应用间尝试拖拽文件/内容 → 无跨 App 拖拽手势/落点 | [PITFALLS_AND_HARDWARE_BUGS.md](PITFALLS_AND_HARDWARE_BUGS.md) §3.4 第 5 条第 3 点 | 跨应用传文件/上下文不便；多工具协作断点 | 用本生态开源 [`Boulea7/gazedrop-xr`](https://github.com/Boulea7/gazedrop-xr)（对视锁定局域网快传 + `.agctx.json` 上下文胶囊）；或经 ADB/共享目录中转 | **社区报告·未独立复现**：媒体实测；本项目以 GazeDrop 替代 | OTA 后复测跨 App 拖拽是否补齐；若仍缺失可并入官方反馈 |

---

## 2. 重点条目详录

### BUG-2026-001 第三虚拟屏无法稳定开启（详见主表；此处为完整复现与证据链）

**现象**：使用者希望在头显中摆放三个独立 Mac 桌面。2026-12-04 凌晨现场，Mac 在坞 USB-C 档稳定枚举三块 `PICO Streaming Display`（均 3840×2160@90），但头显内只能使用两块；第三块桌面没有编码样本；在两路上屏状态下调用一次「添加屏幕」，申请第四块虚拟显示器，约 2 秒后创建返回 `-1`。

**完整复现步骤（2026-12-04 现场顺序，来源 [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)、QA 订阅时序 JSON `Mac屏幕订阅时序.json` 与加屏留证 `单次新增前后30秒.json` / `单次新增前30秒.json` / `Mac三块屏与头显两路.md`）**：

1. Mac Studio（macOS 27.0.1）后置雷雳 5 经 USB-C 线接官方坞全功能 C 输入，坞主机口接 Space Pro 计算盒；另有 Mac HDMI 接坞 HDMI 输入、Windows DP 线接坞 DP（未选用）。PICO Connect Mac 20.6.7 与头显互联助手 20.6.7 均在运行。
2. 坞实体键切到 HDMI 档：Mac 读到一块 3840×2160@29.999 有线屏（BUG-002）与两块 4K90 互联虚拟屏；串流记录可见主屏 + 虚拟一 + 虚拟二三路 H.265 配置。
3. 坞切到 USB-C 档并等待桌面重建：过渡中出现过空列表与一块无名 1080p60 临时虚拟屏（存续约 51 秒）；116 秒时三块 `PICO Streaming Display` 重建（编号 0/2 为 4K90，编号 1 一度为 2560×1440@90）；235–362 秒复查两种 macOS 查询一致，三块均为 3840×2160@90、逻辑 1920×1080，虚拟显示属性均为真；USB 协商 10 Gb/s，无物理 DP EDID/HPD/活动通道。
4. 订阅时序（`Mac屏幕订阅时序.json`，CST）：01:13:36 布局含 displayId 28/29 两块虚拟屏；01:14:36 停止请求 id 4；01:14:42 起 30 被接受；01:15:30–01:15:34 依次停 30、起 31（接受）、起 32（接受）、停 31；01:15:39 起 33（接受）；01:16:22 布局为 31/32/33 三块；01:19:32 停止 33 与 32；01:42:41 重连只重新请求 32 与 33 并均被接受；01:51:23 停止两路。
5. 01:18:50–01:19:30 Mac 发送端编码回调只有两路：第一路 2715 帧/40.046 秒 = 67.80 fps、2.599 Mb/s、主动丢帧 144；第二路 93 帧/37.017 秒 = 2.51 fps、1.159 Mb/s、丢帧 5。SDK 在该段未报告第三路编码样本。
6. 头显 SurfaceFlinger 对两个 `RemoteDisplay` 图层返回 11,111,111 ns（约 90 Hz）刷新周期；无三列逐帧呈现时间戳，无法算每屏呈现帧率。
7. 01:52–01:55 整理 01:13–01:51 订阅时序与 01:18–01:19 编码统计，撰写并发送首报邮件；回执 `verifiedAt=2026-12-03T17:55:46.879Z`（UTC，换算 CST 为 2026-12-04 01:55:46）记录已发送至官方售后，无工单编号（详见第 4 节）。
8. 首报发出后，01:57:03–01:57:05 在用户当次授权「允许加一次，保留连接」下做唯一一次带留证的「添加屏幕」终验（QA 脚本 `观察一次新增.py` 与 `单次新增前后30秒.json`、`Mac三块屏与头显两路.md`）：头显动作层 01:57:03.631 返回成功（actionCode 0），Mac 原生 SDK 于 01:57:03.628 收到新建 90 Hz 虚拟显示器请求并记录现有虚拟显示上限 3，约 2.0 秒后（01:57:05.637）创建响应返回 `-1`（`failed to add virtual display`）；操作前后各 30 秒窗口各记录 390 条 SDK 桌面统计，均只含 Display 1（本次 id 32，主显示器）与 Display 2（id 33），期间没有请求重新开启 Display 0（id 31）。该次加屏结果未进入 01:55 首报正文，随后写入附录 A 补充稿（未发送）。

**根因判定状态**：未下结论。三种可能并存——(a) 官方「最多三个电脑桌面模拟屏」是会话级硬配额，且配额按「已分配/已订阅」计数，第四屏请求被拒属设计；(b) 第三块已分配桌面的订阅/编码路径在 20.6.7 + OS 6.3.0 上有缺陷（Display 0 被头显侧停止后不恢复、重连只订两路、UI 无选择入口）；(c) 与连接方式（坞 USB-C 档实为 USB 数据 + 虚拟屏，非原生 DP）或并行会话占用有关。判定需要 T32 的带留证重跑与官方答复。

**影响**：三屏空间办公这一项目主线场景无法签收；[`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md) P08 将其列为必须补做项，U-8/U-9 为未闭合验收格。

**规避**：双屏生产可用；HDMI 档「一物理 4K30 + 两虚拟 4K90」可凑三块画面但刷新率/输入源受限；验收工具 [`spacepro mac display-check --stream-status --json`](MAC_DISPLAY_CHECK.md) 可对齐显示器清单、启停请求与近 30 秒编码区间；三屏验收卡 [`../examples/display-cadence/index.html`](../examples/display-cadence/index.html) 可在三屏各放独立递增编号。

**报告状态**：首报邮件已外发（渠道与回执见第 4 节），无工单、无回复；本文件附录 A 为带新增时序证据的中英补充稿，**草稿（未发送，需用户确认后由本人发送）**。

**下一步**：① 用户本人查 Gmail 已发件与回复（并核对发送日期差异）；② 授权窗口重跑加屏并重建完整证据包（T32/P08），对照 USB 直连 / 坞 / 无线三种传输；③ 经用户确认后用附录 A 跟进首报线程或发互联开发者渠道，禁止重复首报；④ 收到工单后把工单号回填本表第 4 节。

### BUG-2026-002 坞 HDMI 30Hz 上限（完整证据与分层结论）

**现象**：Mac 经官方坞 HDMI 输入接入时，macOS 只能选择 4K25/30；EDID 能力画像为 HDMI 1.4 档。

**关键读数（来源 [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) 观察表；1794 次回调、最大间隔 44.3ms、无 >100ms 间隔出自该文，中位间隔 33.334ms 另见 [`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md) P07）**：

| 观察点 | 读数 | 含义 |
| --- | --- | --- |
| 当前模式 | 3840×2160 @ 29.999 Hz，HDR 开，「看起来像 1920×1080」 | 4K 信号约 33ms/帧 |
| 4K 可选模式 | 仅 25、30 Hz | 无 4K50/60 |
| 低分辨率高刷 | 2560×1440@60；1920×1080@60/100/120 | 可先试 1440p60（未切换） |
| EDID | 3 个 128B 块校验通过；首选 4K29.999；CTA 4K 仅 VIC94/95；TMDS 最高 340 MHz；SCDC TMDS 锁定、FRL=0；名称 `AORUS FO32U2P` | HDMI 1.4（10.2 Gbps / 340 MHz）能力画像，4K30 是该画像上限 |
| 显示时钟 | 60s 内 1794 次通知，中位间隔 33.334ms，最大 44.3ms，>100ms 间隔 0 次 | 该采样未捕获秒级中断；1–2 秒停顿需另做对时 |

**分层归因（来源 [`research/claude-sweep/streaming-display.md`](research/claude-sweep/streaming-display.md) 第 6–7 条）**：瓶颈在坞 HDMI 接收端上报的 EDID/固件能力，不在 Mac（M5 Max Mac Studio 后置 HDMI 2.1，Apple 规格列高于 4K30 的兼容配置）也不在已用线缆的已证部分；源端只取 EDID 交集，Mac 侧自定义 EDID 不能突破接收硬件。换线/换口/坞固件升级后必须重新读 EDID。

**未闭合项**：坞 DP_IN（Mac 雷雳 → DP 线）与全功能 C 原生 DP Alt Mode 未测（现场 C 口诊断 HPD 低、活动通道 0）；Windows 经坞看到真实桌面未测（P09/U-7）；1–2 秒停顿未与头显画面对时（P07/U-8）。

**报告状态**：现场报告「提给 PICO 的反馈」四条（HDMI 4K 模式与 EDID 名称确认、USB-C 档 DP Alt Mode 条件、三屏逐屏指标、秒级停顿诊断方法）已成稿；除 BUG-001 邮件外无外发回执。[`research/claude-sweep/streaming-display.md`](research/claude-sweep/streaming-display.md) 第 143 行「已提交四条问题」的表述与 [`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md) P17/OK-11 的外发核查（唯一实际外发为第三屏邮件）不一致，**以外发回执与 GAPS 核查为准**。

**下一步**：T30 矩阵实验（需用户实体接线与切换授权）；结果产出 `docs/DOCK_DISPLAY_MATRIX.md`（P10 计划）；四条问题并入统一反馈包（P17）经预览后发送。

### BUG-2026-003 FlClash 进沉浸模式被系统停止

**已核实事实**：[`handoff/FLCLASH_SYNC_ANALYSIS.md`](handoff/FLCLASH_SYNC_ANALYSIS.md) 记录 2026-12-04 一次真机恢复——观测到 PICO 空间窗口管理器关闭 FlClash 主窗口后，Android 以 `STOP APP` 终止同包进程与 VPN 前台服务，回环代理拒连；在配置已选、VPN 已授权前提下，`adb shell am start -a com.follow.clash.action.START -p com.follow.clash` 恢复，随后 `spacepro wireless flclash probe` 类探针 CONNECT 成功、远端 HTTPS 200。同日 03:20–03:29 实测 FlClash TUN 上线（tun0、fake-ip、DoH），国内出口直连、海外出口代理，且与 spacepro-sshd/tailcat 三隧道共存（[GAPS P14](handoff/GAPS_connectivity.md)）。

**待取证部分**：[`BOARD.md`](BOARD.md) W31 明确的触发场景是「FlClash 进沉浸模式被系统停止」，但专门取证文档 `docs/handoff/FLCLASH_KEEPALIVE.md` 尚不存在（W31 状态 ⏳，执行归 Codex）；「进入沉浸模式」与「关闭主窗口」是否同一触发路径、`STOP APP` 的发起者（PICO 空间窗口管理器 / Android 后台管理 / 电池优化）未最终定位。

**缓解**：Intent 一键恢复已验证；Doze 白名单 + phantom 解除 + Always-on VPN 为设计中的保活三层（[FLCLASH_SYNC_ANALYSIS](handoff/FLCLASH_SYNC_ANALYSIS.md) 第 4 节）；FlClash Android 版无 BootReceiver、不声明 `RECEIVE_BOOT_COMPLETED`（源码核查 F3），重启不自启。

**下一步**：按 W31 做只读日志取证（复现时保留 `logcat`、`dumpsys activity activities`、`dumpsys deviceidle`、VpnService 状态），产出 `FLCLASH_KEEPALIVE.md` 与保活方案；重启 Always-on 持久性需用户授权窗口验收（U-11）；是否作为 PICO ROM 后台管理缺陷反馈，由用户决定。

### BUG-2026-004 PICO Connect 抢占并静音外部 USB 麦

完整机理、配置实证、官方修复建议与命令见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §1.1，此处只登记台账要点：

- **触发条件**：PICO Connect 中关闭头显麦克风（`audio.mic=false`）但 `audio.changeDefaultMic` 仍为 `true`；任何会话重建（USB 重插、无线重连、休眠唤醒、`ps_server` 重启）触发。
- **双重破坏**：CoreAudio 默认输入被切到「PICO 虚拟麦克风」；用户第三方 USB 麦（BOYA CastMic S60）的 `kAudioDevicePropertyMute` 被写 1（硬件静音），手动切回默认仍无声。
- **已验证缓解**：`spacepro mac audio-guard install --prefer-mic "BOYA" --fix-pico-settings --confirm` 安装零轮询 CoreAudio 事件守护（用户级 LaunchAgent）；2026-12-03 受控测试中 S60 恢复默认、回读 `mute=0`、录音采样峰值 0.013605。守护长稳（自愈次数分布、恢复时延 p50/p95、重启保持、真人会议远端确认）未验收（T34/U-16）。
- **报告状态**：PITFALLS §1.1 已有英文 Official Fix Request 三条（默认输入切换必须以 `mic==true && changeDefaultMic==true` 为门；不得修改无关第三方输入设备的 mute；UI 关闭麦时联动关闭自动切换），但未形成可提交反馈包、未发送（P16）。
- **下一步**：T34 演练与双份 Swift 源合并；反馈稿脱敏后走 GAPS P17 反馈包流程，用户授权后发送。

### BUG-2026-005 SpatialVisibleWebView 0-FPS 黑屏

完整根因与可直接复用的 `SpatialVisibleWebView` Kotlin 模板、Manifest 主题配置见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.6。台账要点：

- **为什么只在真机出现**：PICO OS 6 的 `SpatialLaunchActivity` 通过空间合成器挂载窗口容器时把宿主 `DecorView` 维持在 `View.INVISIBLE`；裸 `WebView` 继承不可见窗口状态，Chromium 把渲染/合成帧率降到 0；桌面预览与 2D 模拟器没有该空间容器行为。
- **验收含义**：任何 Spatial Compose + WebView 混合应用必须在真机做可见性/帧率验收；DOM 加载成功与无障碍节点存在不能证明画面可见。
- **配套第二个缺陷**：未声明 NoTitleBar 主题时系统回退绘制黑色旧版 ActionBar，在 Cloud Crystal 窗顶形成不透明黑条并裁切右上角按钮约 18dp；修复为 `<style name="Theme.MySpatialApp" parent="@android:style/Theme.Translucent.NoTitleBar.Fullscreen" />` 同时挂到 `<application>` 与 LaunchActivity。
- **报告状态**：仓库内已有根治代码模板与 lint/文档约束；未向 PICO 提交。下一步可做最小复现 Demo 与前后对照录屏，并把「空间容器应向宿主窗口正确报告可见性」写入官方反馈候选。

---

## 3. 其余条目要点（BUG-2026-006 至 018）

- **BUG-006 Phantom Process Killer**：机制、解除命令与 OTA 重置提醒见 [PITFALLS §2.3](PITFALLS_AND_HARDWARE_BUGS.md)；本机设置已解除（[GAPS P15](handoff/GAPS_connectivity.md)），重启持久性待验收。
- **BUG-007 UsbFfs reverse 覆盖**：隧道表按远端端口为键、后绑定覆盖传输句柄的机理与两条铁律见 [PITFALLS §2.1](PITFALLS_AND_HARDWARE_BUGS.md)；长期方案是 `spacepro-sshd` 的 `ssh -R`（[WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md)）。
- **BUG-008 ONNX Runtime SIGILL**：上游 [k2-fsa/sherpa-onnx#3490](https://github.com/k2-fsa/sherpa-onnx/issues/3490)；修复版本 ORT ≥1.24.4 / sherpa-onnx 2.0.3 静态包；详见 [PITFALLS §3.2](PITFALLS_AND_HARDWARE_BUGS.md) 与 [SM8850P_OFFLINE_BENCHMARKS.md](SM8850P_OFFLINE_BENCHMARKS.md)。
- **BUG-009 WebSpatial Manifest 缓存**：强制停止 `com.picoxr.webapp.runtime` 后重启；DevTools 目标选择与调试广播见 [PITFALLS §3.5](PITFALLS_AND_HARDWARE_BUGS.md)。
- **BUG-010 scrcpy 劫持 STREAM_MUSIC**：禁令「永远 `scrcpy --no-audio`」与 `spacepro system audio-doctor` 恢复见 [PITFALLS §1.2](PITFALLS_AND_HARDWARE_BUGS.md)。
- **BUG-011 麦延迟累积**：社区根因与 [PicoStreamingMicrophoneKeeper](https://github.com/Kill11/PicoStreamingMicrophoneKeeper) 缓解见 [PITFALLS §1.2](PITFALLS_AND_HARDWARE_BUGS.md)；本项目待复现。
- **BUG-012 自动重启归因**：取证脚本与方法待建（GAPS P24）；Microdroid 看门狗负例见 [BUILTIN_TOOLS_AND_ARCHITECTURE.md](BUILTIN_TOOLS_AND_ARCHITECTURE.md)；下次重启后采集 pstore/dropbox/logcat crash。
- **BUG-013 反馈表单缺 Space Pro 机型**：证据在仓库外 QA 目录 `PICO-XR-QA-2026-12-04/三屏与空间研究/PICO官方反馈入口.md`；渠道核对页 [PICO 中国服务支持](https://www.picoxr.com/cn/support)。
- **BUG-014 低电量 PWM/降刷**：来源为首发买家视频 [BV19Bk6zoEFz](https://www.bilibili.com/video/BV19Bk6zoEFz)（作者「路遇兔」，索引见 [PITFALLS §3.4](PITFALLS_AND_HARDWARE_BUGS.md)；[ECOSYSTEM_AND_REVIEWS.md](ECOSYSTEM_AND_REVIEWS.md) 仅索引 BV1Sv1CzTEX6、BV1KJkvzvEfP 两条视频，未收本 BV 号，原台账此处的 ECOSYSTEM 索引引用已更正）；视频内 PWM/降刷现象未独立核验，待本机低电量复测。
- **BUG-015 Connect/PDC 互斥**：见 [PITFALLS §3.5](PITFALLS_AND_HARDWARE_BUGS.md)；12-04 QA 媒体端点 404/DEVICE_BUSY(-2)/ALREADY_ERROR(-4) 的互斥背景见 [GAPS P03](handoff/GAPS_connectivity.md)。
- **BUG-016 WebSpatial SDK 四 issue**：规避清单见 [PITFALLS §3.5](PITFALLS_AND_HARDWARE_BUGS.md)；上游仓库 `webspatial/webspatial-sdk`。
- **BUG-017 国行无 GMS**：替代栈与红线见 [PITFALLS §3.3](PITFALLS_AND_HARDWARE_BUGS.md)、[OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)。
- **BUG-018 跨 App 拖拽缺失**：媒体实测（影视飓风 [BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6)）见 [PITFALLS §3.4](PITFALLS_AND_HARDWARE_BUGS.md) 第 5 条第 3 点与 [ECOSYSTEM_AND_REVIEWS.md](ECOSYSTEM_AND_REVIEWS.md) 第 33 行；GazeDrop 替代生态（`.agctx.json` 上下文胶囊）见 [GAPS_ideas-ecosystem.md](handoff/GAPS_ideas-ecosystem.md)。

### 3.1 已在 PITFALLS 登记、不单独建号的环境 / 外设 / 第三方条目

以下条目不是 PICO 固件/官方客户端缺陷，或属于使用环境与配件问题，完整内容与修复命令在 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)，此处仅列索引防止漏跟踪：

| 条目 | 性质 | 索引 |
| --- | --- | --- |
| macOS 本地网络隐私墙静默 `No route to host`（未签名进程不出现于授权列表） | macOS 行为 + 工具签名 | PITFALLS §2.2；缓解为 tailcat 环回 `127.0.0.1:{15555,12222,13342}` |
| 路由器双频合一降 2.4G / DFS 退避 / macOS AWDL 信道 149 约 60s 周期卡顿 | 网络环境 | PITFALLS §2.5；[WIRELESS_AND_NETWORKING.md](WIRELESS_AND_NETWORKING.md)；[GAPS P20/P21](handoff/GAPS_connectivity.md) |
| OpenSSH 全局 1Password `IdentityAgent` 阻断非交互 `ssh spacepro` | Mac 配置 | PITFALLS §2.4；[GAPS W02](handoff/GAPS_connectivity.md) |
| OBS 33.0.3 `SetVideoSettings` Qt 断言崩溃、`.sentinel` 锁、旧场景死源 | 第三方软件 + 本项目配置漂移 | PITFALLS §3.5；[GAPS P04/W04](handoff/GAPS_connectivity.md) |
| MS2130 采集卡掉 USB 2.0 MJPEG、USB-C 单面差分需 180° 翻转、HDCP 黑屏、插拔顺序 | 配件/线缆 | PITFALLS §3.4 第 2 点；[PLAYSTATION_AND_BEYOND_VISION.md](PLAYSTATION_AND_BEYOND_VISION.md) |
| 廉价 PD 坞不支持 PD 3.0 FRS 热插拔断电；390g 计算盒散热与 100% 浮充鼓包风险 | 硬件/电源 | PITFALLS §3.4 第 1 点、第 5 点 |
| AirPods HFP 16kHz 单声道塌陷；蓝牙麦抢占输入 | 蓝牙音频 | PITFALLS §1.2 第 2 条 |
| 官方聚合光纤线头显侧不可插拔固定、忌小半径弯折；躺姿误触侧边旋钮；框架眼镜划伤镜片/影响眼动 | 硬件物理边界 | PITFALLS §3.4 第 5、6 点 |
| `screencap --spatial` 在旧款非 OS 6 头显失败 | 版本兼容 | PITFALLS §3.4 第 5 点第 6 条 |
| 三区账号/商店/Vibe Lab 割裂、中文开发者论坛迁移至 Freshdesk/GitHub/BBS | 平台流程 | PITFALLS §3.4 第 5 点第 7 条；[DISTRIBUTION_AND_STORE.md](DISTRIBUTION_AND_STORE.md) |

项目自身 CLI/工具缺陷（如 `tls_status.go` 的 gawk `strtonum` 可移植性、capture CLI 端到端缺口、SSH 卸载回滚缺失等）不属于本硬件/OS 台账，统一在 [`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md)（P12/W01/W02 等）与 [`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) 跟踪。

---

## 4. 官方报告渠道与外发登记

### 4.1 渠道核对（2026-12-04 只读核对，证据：QA 目录 `PICO-XR-QA-2026-12-04/三屏与空间研究/PICO官方反馈入口.md`）

| 渠道 | 适用问题 | 地址 / 入口 | 备注 |
| --- | --- | --- | --- |
| PICO 中国官方售后邮箱 | 消费端硬件、PICO Connect 桌面故障（本台账 BUG-001/002/004 等首选） | `service@picoxr.com`；[PICO 中国服务支持](https://www.picoxr.com/cn/support) | 官网列售后邮箱；在线咨询与电话服务每天 09:00–21:00；邮件不要求打开头显或附日志 |
| PICO 互联产品开发者邮箱 | PICO Connect / 互联 SDK 与桌面功能 | `pico_connect@bytedance.com`（PICO 官方商店互联详情页列出，开发者主体海南创见未来科技有限公司；商店详情 [链接](https://store.picoxr.com/cn/detail/1/7257472870996230207?is_new_connect=0&is_new_user=0)） | 与售后邮箱互补；发送前需用户确认 |
| PICO 开发者工单（Freshdesk 门户） | SDK、应用开发、上架、Vibe Lab | [developer.picoxr.com/zh/support/](https://developer.picoxr.com/zh/support/) | 消费端桌面互联故障建议先走售后；原中文开发者论坛已下线迁移 |
| Mac 客户端内「问题反馈」表单 | 客户端内直接反馈 | PICO Connect 20.6.7 → 帮助中心 → 问题反馈 | 必填机型列表缺 Space Pro（BUG-2026-013）；日志可选「不上传」 |
| 社区 / 开源渠道 | WebSpatial SDK、串流生态 | [Pico-Developer GitHub](https://github.com/Pico-Developer)、[`bbs.picoxr.com`](https://bbs.picoxr.com/)、上游 `webspatial/webspatial-sdk` | BUG-016 已在上游 issue 跟踪 |

### 4.2 外发登记（防重与回执）

| 日期时间（CST） | 关联 ID | 渠道 | 内容摘要 | 回执 / 工单 | 防重标记 |
| --- | --- | --- | --- | --- | --- |
| 2026-12-04 01:55（回执 `verifiedAt=2026-12-03T17:55:46.879Z`；[GAPS P08/OK-11](handoff/GAPS_connectivity.md) 写作 2026-12-03 01:55，日期差待本人核对 Gmail） | BUG-2026-001 | 个人 Gmail → `service@picoxr.com`，纯文本、单收件人、无抄送无附件 | 主题「PICO Space Pro 使用 USB 互联时，Mac 识别出三个桌面，头显只能打开两个」；正文含版本、接线、01:17–01:19 两路编码统计与三个问题 | 投递回执 JSON 存 QA 目录 `三屏与空间研究/PICO官方售后投递回执.json`：发送前主题正文核对、已发件精确主题检索命中 1、`officialTicketNumberReceived=false`；截至 2026-12-04 04:05 无客服回复、无工单编号（U-9） | 已按收件人 + 完整主题在已发件精确复核仅一封；后续补充稿必须回复该线程或明确引用首报，不得重复首报 |

**待发送草稿**：附录 A（BUG-2026-001 补充证据中英稿）、BUG-004 麦抢麦中英反馈（素材在 [PITFALLS §1.1](PITFALLS_AND_HARDWARE_BUGS.md)，待按 [GAPS P16](handoff/GAPS_connectivity.md) 抽成独立反馈包）、BUG-002 坞 HDMI 四条（已成稿于 [MAC_THREE_DISPLAY_FIELD_REPORT.md](MAC_THREE_DISPLAY_FIELD_REPORT.md)）。所有草稿在用户预览并明确授权前不得发送；Agent 不得代填账号凭据。

---

## 附录 A：第三虚拟屏问题官方反馈草稿（中英双语）

> **草稿（未发送，需用户确认后由本人发送）**
>
> 本附录是可直接粘贴到 PICO 官方反馈渠道的正文，**尚未发送**。该问题已有一封首报邮件于 2026-12-04 01:55 CST 发往 PICO 中国官方售后（见第 4.2 节），本稿是带新增时序证据的**补充/跟进稿**。建议优先在 Gmail 中回复首报邮件线程粘贴中文稿；若改发互联开发者邮箱或工单门户，需在开头注明「跟进 2026-12-04 已发售后的第三桌面问题」。发送前请本人补全落款联系方式与（如渠道要求）设备序列号/订单信息；发送后把回执与工单号回填第 4.2 节。
>
> 发送说明（不随草稿发出）：中文稿用于 `service@picoxr.com` 或客户端表单；English version 用于 `pico_connect@bytedance.com`、开发者工单或海外渠道。证据附件可选：QA 目录中的 `Mac屏幕订阅时序.json`（脱敏）、`spacepro mac display-check --stream-status --json` 输出、EDID 读取文本；不要附含个人邮箱、序列号全文或家庭网络信息的日志。

### A.1 中文草稿

**主题：PICO Space Pro + PICO Connect macOS 20.6.7：第三块虚拟桌面无视频流，「添加屏幕」创建返回 -1（补充证据）**

PICO 互联团队，你们好：

我是 PICO Space Pro 用户（机型 B3110 / 代号 swan，PICO OS 6.3.0，Android 16）。主机为 Mac Studio（Apple M5 Max，macOS 27.0.1），通过官方 PICO 互联扩展坞以 USB-C 连接（USB 协商 10 Gb/s）。Mac 端 PICO Connect 版本 20.6.7（Mac 包 `pico_connect_pc_swan` 20.6.7.8，内置 PICOStreamingService 2.5.6.7），头显端互联助手同为 20.6.7。

2026 年 12 月 4 日凌晨，我在一次受控复现中记录到以下现象（北京时间）：

1. 扩展坞切换到 USB-C 输入并等待桌面重建后，macOS 显示器列表出现三块 `PICO Streaming Display`，均为 3840×2160、90 Hz（逻辑分辨率 1920×1080）；USB 链路协商为 10 Gb/s，Mac 未枚举到原生 DP 显示器。
2. 互联会话先开启 Display 0、再开启 Display 1；头显侧请求停止 Display 0 后，Display 2 成功开启。之后的重连只重新订阅 Display 1 和 Display 2，没有重新请求已分配的 Display 0；当前 Mac 客户端窗口中也没有选择已分配桌面的入口。
3. 01:18:50–01:19:30 的 Mac 端 SDK 桌面编码回调只出现两路：第一路 2715 帧 / 40.046 秒（平均 67.80 fps、2.599 Mb/s、主动丢帧 144）；第二路 93 帧 / 37.017 秒（2.51 fps、1.159 Mb/s、丢帧 5）。第三块桌面在该时段没有任何编码样本。头显 SurfaceFlinger 对两个 RemoteDisplay 图层返回约 90 Hz 的刷新周期，但没有第三路的逐帧呈现时间戳。
4. 保持两路桌面连接时，我点击了一次「添加屏幕」：头显确认接收操作，Mac 随即收到新建 90 Hz 虚拟显示器的请求；SDK 记录三个桌面已达到分配上限，约 2 秒后创建调用返回 -1。该次操作实际申请的是第四块虚拟显示器。操作前后各 30 秒的 390 条 SDK 桌面统计中，只出现 Display 1 和 Display 2。

PICO 互联官方页面写明桌面功能「支持最多开启三个电脑桌面模拟屏」。因此想请团队确认：

1. 「最多三个模拟屏」是否按「一个主桌面 + 两个扩展桌面」计算？在 macOS 已经枚举三块 PICO Streaming Display 的情况下，用户应当从头显或客户端的哪个入口调出第三块已分配桌面？
2. 第三块桌面已分配但不被订阅和编码（没有编码样本），以及「添加屏幕」在三屏配额下返回 -1，是否为 PICO Connect 20.6.7 / PICO OS 6.3.0 的已知问题？如果是，烦请提供工单编号、修复版本和临时解决办法。
3. 三屏模式下是否有逐屏的订阅、编码、传输、解码和呈现帧率 / 丢帧诊断入口或日志导出方法？我希望在下一次复现时提交带明确时间范围的证据。

我可以提供脱敏的 SDK 订阅时序记录、`spacepro mac display-check --stream-status --json` 输出、EDID 读取结果和对应时段日志（不含设备序列号与个人信息）；设备序列号和订单信息可通过工单系统按要求提供。

感谢团队跟进。

【请本人填写：称呼 / 联系邮箱或电话 / 工单系统所需设备信息】

### A.2 English draft

**Subject: PICO Space Pro + PICO Connect for macOS 20.6.7: the third virtual desktop has no video stream and "Add screen" creation returns -1 (supplementary evidence)**

Dear PICO Connect team,

I am a PICO Space Pro user (model B3110 / codename swan, PICO OS 6.3.0, Android 16). My host is a Mac Studio (Apple M5 Max, macOS 27.0.1), connected to the headset through the official PICO Connect Dock over USB-C with the USB link negotiating 10 Gb/s. The Mac PICO Connect client is version 20.6.7 (Mac package `pico_connect_pc_swan` 20.6.7.8; bundled PICOStreamingService 2.5.6.7), and the headset-side streaming assistant is also version 20.6.7.

During a controlled reproduction in the early hours of 2026-12-04 (Beijing time), I recorded the following:

1. After switching the dock to USB-C input and waiting for the desktop to rebuild, the macOS display list showed three `PICO Streaming Display` devices, all at 3840×2160 and 90 Hz (logical resolution 1920×1080). The USB link negotiated 10 Gb/s, and no native DP display was enumerated on the Mac.
2. The Connect session first started Display 0 and then Display 1. After the headset requested stopping Display 0, Display 2 started successfully. Later reconnects re-subscribed only Display 1 and Display 2; the already-allocated Display 0 was never requested again, and the current Mac client UI provides no entry to select an already-allocated desktop.
3. In the Mac-side SDK desktop encoder callbacks from 01:18:50 to 01:19:30, only two streams were reported: stream one, 2715 frames over 40.046 s (average 67.80 fps, 2.599 Mbps, 144 proactive dropped frames); stream two, 93 frames over 37.017 s (2.51 fps, 1.159 Mbps, 5 dropped frames). The third desktop produced no encoded samples in that window. SurfaceFlinger reported an approximately 90 Hz refresh period for the two RemoteDisplay layers, but no per-frame presentation timestamps for a third layer.
4. With two desktop streams still active, I clicked "Add screen" once. The headset acknowledged the operation and the Mac immediately received a request to create a new 90 Hz virtual display. The SDK then recorded that the three-desktop allocation limit had been reached, and about two seconds later the creation call returned -1. That action had requested a fourth virtual display. In the 390 SDK desktop statistics recorded in the 30 seconds before and after the action, only Display 1 and Display 2 appeared.

The official PICO Connect page states that the desktop feature supports up to three simulated computer screens. I would like the team to clarify:

1. Does "up to three simulated screens" count as one main desktop plus two extended desktops? With macOS already enumerating three PICO Streaming Displays, which entry point in the headset or the client should be used to bring up the third already-allocated desktop?
2. Is the behavior described above — an allocated third desktop that is never subscribed or encoded (no encoder samples), and "Add screen" returning -1 at the three-screen quota — a known issue in PICO Connect 20.6.7 / PICO OS 6.3.0? If so, please provide a ticket number, a fixed version, and a workaround.
3. Is there a per-screen diagnostic or log export for subscription, encoding, transport, decoding and presentation frame rates / dropped frames in three-screen mode? I would like to submit time-bounded evidence on the next reproduction.

I can provide redacted SDK subscription timeline records, `spacepro mac display-check --stream-status --json` output, EDID reads and time-aligned logs (without serial numbers or personal data). I can provide the device serial number and order details through the official ticket system as required.

Thank you for your follow-up.

[Please fill in personally: name / contact email or phone / device information required by the ticket system]

---

## 关联文档

- 缺陷与避坑总库：[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)
- 三屏现场实测：[`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)
- 显示诊断命令：[`MAC_DISPLAY_CHECK.md`](MAC_DISPLAY_CHECK.md)
- 连接 / 网络 / 投屏缺口核查：[`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md)
- FlClash 同步与保活分析：[`handoff/FLCLASH_SYNC_ANALYSIS.md`](handoff/FLCLASH_SYNC_ANALYSIS.md)
- 任务台账：[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md)（T30/T32/T34/T35）、[`BOARD.md`](BOARD.md)（W14/W31）
- 串流公开调研与上限口径：[`research/claude-sweep/streaming-display.md`](research/claude-sweep/streaming-display.md)
- 无线与网络：[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)
- 离线 AI 与 GMS-free：[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)、[`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md)
- WebSpatial 迁移与坑：[`VISIONOS_MIGRATION_AND_PITFALLS.md`](VISIONOS_MIGRATION_AND_PITFALLS.md)
- 主机游戏与采集：[`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md)
- 分发与商店：[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)
- 三屏验收动态卡：[`../examples/display-cadence/index.html`](../examples/display-cadence/index.html)
