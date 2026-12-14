# BUG_REPORTS.md — PICO Space Pro 硬件 / 系统 / 官方客户端缺陷台账

> 文档性质：`pico-space-pro-kit` 在真机使用与 QA 中发现的 PICO Space Pro 硬件、PICO OS、PICO Connect / 官方运行时缺陷的统一登记册。
> 建册日期：2026-12-04。本文件随 kit 主干维护，与 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)（可复用避坑库与修复命令）分工：本台账登记每个缺陷的编号、状态、反馈渠道与下一步；坑库收录现象→检测→恢复的工程条目。
> 报告模板（中英双语、含设备信息占位与脱敏提醒）：[`BUG_REPORT_TEMPLATE.md`](BUG_REPORT_TEMPLATE.md)。
> 保密口径：本台账不含完整设备序列号（统一 `PB3110****`）、非回环私网 IP、个人邮箱/姓名/电话、令牌、Wi-Fi 名称口令与本机绝对路径；仓库外的本机验收证据包（脱敏 JSON、回执、截图、视频）不入库，需要复核时在设备窗口重采或由维护者按私有笔记调取。

## 0. 基线环境与编写规则

### 0.1 设备与软件基线（除条目另有注明外，所有条目均在此基线上观测）

| 项 | 版本 / 值 | 来源 |
| --- | --- | --- |
| 设备 | 零售量产锁机版 PICO Space Pro，机型 `B3110`，代号 `swan`，序列号脱敏为 `PB3110****` | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 文首基线；只读 `getprop`/`adb devices` 核查 |
| SoC / 内存 | Qualcomm `SM8850P`（Snapdragon 8 Elite 档）/ 16 GB LPDDR5X | 同上；[`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md) |
| 系统 | PICO OS `6.3.0`；Android 16（SDK 36）；Linux 内核 `6.12.58` | 只读 `getprop` 复核 |
| 主机 | macOS 27.x（Apple Silicon）；PICO Connect Mac 版 `20.6.7`（包 `pico_connect_pc_swan` `20.6.7.8`，内置 PICOStreamingService `2.5.6.7`） | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)、[`MAC_DISPLAY_CHECK.md`](MAC_DISPLAY_CHECK.md) |
| 头显互联组件 | `com.picovr.picostreamassistant` `20.6.7`；原生投屏 `com.pvr.picocast` `1.7.1`、`com.picoxr.mirrorcast` `11.0.0`（端口 3342） | 只读 `dumpsys package` 复核 |
| 官方扩展坞 | PICO 互联扩展坞（DP / HDMI / 全功能 USB-C 三输入 + 实体切换 + PD 供电）；坞固件版本待实测 | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) |

### 0.2 编号、状态与证据规则

- 缺陷编号格式 `BUG-2026-NNN`，按建册顺序续号；同一问题在不同渠道的反馈合并到同一 ID。
- 报告状态取值：`已外发·待回复` / `已成稿·未发送` / `仅仓库登记` / `上游已登记` / `社区报告·未独立复现` / `已缓解·待验收` / `证据不足·待取证`。
- 事实性描述后附来源：仓内文档相对链接、可复现命令或公开 URL；仓库外 QA 证据只描述类型，不写本机路径。
- 未完成复测或根因未判定的内容一律标注 **待实测**。
- 任何对外发送（邮件、工单、反馈表单）必须先经用户预览并由用户确认；Agent 不代填账号凭据、不代点击发送。防重规则：同一问题已有首报的，补发只能作为跟进/补充证据，不得重复首报。

### 0.3 台账统计（截至 2026-12-04）

| 指标 | 数量 | 说明 |
| --- | --- | --- |
| 登记缺陷 / 问题条目 | 18 | `BUG-2026-001` 至 `BUG-2026-018` |
| 已实际外发的 PICO 官方反馈 | 1 封 | `BUG-2026-001` 第三虚拟屏首报邮件；无工单编号 |
| 已有上游公开 issue | 2 组 / 共 5 个 | `BUG-008`（sherpa-onnx#3490，已 closed）、`BUG-016`（webspatial-sdk #1340/#1325/#1286/#1209，均 open） |
| 本机已部署缓解并在运行 | 2 项 | `BUG-004` 的 `spacepro mac audio-guard`；`BUG-006` 的 phantom 解除设置 |

---

## 1. 缺陷登记表（主表）

> 「复现步骤」为摘要；工程级现象/检测/恢复命令见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 对应小节。

| ID | 标题 | 首次发现 | 版本 / 环境 | 复现步骤（摘要） | 证据位置 | 影响 | 规避 / 缓解 | 报告状态 | 下一步 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| BUG-2026-001 | 第三块虚拟桌面无法稳定使用：三屏已枚举但第三路无编码样本；「添加屏幕」申请第四屏约 2 秒后创建返回 `-1` | 2026-12-03 至 12-04 三屏 QA | OS 6.3.0 / Android 16；PICO Connect Mac 20.6.7；macOS 27.x；官方坞 USB-C 档，USB 10 Gb/s | 坞切 USB-C → Mac 枚举三块 4K90 `PICO Streaming Display` → 会话只订阅/编码两路 → 保持两路时点一次「添加屏幕」→ SDK 记三屏分配上限 → 约 2 s 返回 `-1` | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)；[`MAC_DISPLAY_CHECK.md`](MAC_DISPLAY_CHECK.md)；PITFALLS 总览 #15 关联投屏链路 | 「头显内同时摆三个独立 Mac 桌面」不成立；三屏布局、跨屏键鼠与多窗口工作流不可用 | 先用两块虚拟屏；或 HDMI 档一块 4K30 有线屏 + 两块虚拟屏（受 BUG-002 限制）；重连后 `spacepro mac display-check --stream-status --json` 核对订阅路数 | **已外发·待回复**：2026-12-04 已向 PICO 中国官方售后邮箱发出首报，纯文本单收件人；回执 `officialTicketNumberReceived=false`；截至建册无回复/工单 | 用户本人查收回复与工单；授权窗口带留证重跑加屏（对照 USB 直连/坞/无线）；补充稿经预览后作为首报线程跟进，禁止重复首报 |
| BUG-2026-002 | 官方坞 HDMI 输入被锁在 4K25/30：EDID 呈 HDMI 1.4 能力画像（CTA 4K 仅 VIC94/95，TMDS 最高 340 MHz，FRL=0） | 2026-12-04 凌晨同场坞测试 | 同基线；Mac 后置 HDMI 2.1 口；坞固件版本未记录（**待实测**）；EDID 对端为外接显示器名称 | Mac HDMI → 坞 HDMI 输入 → 坞主机口 → 头显；坞实体键切 HDMI；`system_profiler` 与 EDID 解析：当前 3840×2160@29.999，4K 可选仅 25/30 Hz；2560×1440 有 60 Hz | [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) HDMI 表与反馈段 | HDMI 输入无法 4K60/4K90；与官方「DP 直连最高 4K90」口径有差距；偶发 1–2 s 画面停顿未对时定位 | 改用坞 USB-C 档三块 4K90 虚拟屏；HDMI 下试 1440p60（切换**待实测**）；雷雳→USB-C 转 DP→坞 DP_IN 对照（**待实测**）；换 Ultra High Speed 线/换口 | **已成稿·未发送**：四条坞/显示问题已写入现场报告反馈段；无单独回执/工单 | 接线 × 坞输入档 × 刷新率矩阵（需用户实体切换授权）；停顿用 Mac 显示时钟 + 头显 SurfaceFlinger/录屏对时；反馈包经用户确认后发出 |
| BUG-2026-003 | FlClash（`com.follow.clash` 0.9.5）进入沉浸模式 / 主窗口被空间窗口管理器关闭后，Android 以 `STOP APP` 终止同包进程与 VPN 前台服务，TUN 断开、回环代理拒连 | 2026-12-04 | PICO OS 6.3.0 / Android 16；FlClash 0.9.5；TUN 模式；设备已导入配置并授权 VPN | 头显运行 FlClash TUN（tun0、fake-ip、DoH 实测上线）→ 进沉浸模式或关主窗口 → 同包进程与 VPN 服务被 `STOP APP` → `127.0.0.1:7890` 拒连；`adb shell am start -a com.follow.clash.action.START -p com.follow.clash` 恢复后 probe 与 HTTPS 200 | 本机 QA 时间线证据（私有，不入库）；[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) FlClash 段 | 代理/VPN 在沉浸体验或关窗后中断，依赖代理的流量与分流失效 | Intent 一键恢复（已验证）；Doze 白名单 `dumpsys deviceidle whitelist +com.follow.clash` + phantom 解除（BUG-006）；配置 Always-on VPN（ROM 重启持久性**待实测**） | **仅仓库登记**：只读日志取证与保活方案未完成；未向 PICO/FlClash 上游报告 | 下次复现抓 `logcat`/`dumpsys activity` 定位 STOP APP 发起者；做保活/重启复验；是否向 PICO 反馈 ROM 后台管理问题由用户授权 |
| BUG-2026-004 | PICO Connect macOS `ps_server` 在头显麦克风已关闭（`audio.mic=false`）时仍依残留 `changeDefaultMic=true` 抢占 CoreAudio 默认输入到「PICO 虚拟麦克风」，并对第三方 USB 麦写 `kAudioDevicePropertyMute=1` 硬件静音 | 2026-12-02 起多次复现；2026-12-03 受控恢复验证 | macOS 27.x；PICO Connect Mac 20.6.7；配置 `PICO Connect TMP/settings.json`；外部 USB 麦 | 关闭头显麦但「自动切换默认麦克风」仍开 → 会话重建（USB 重插/无线重连/休眠唤醒）→ 默认输入被切、第三方麦静音属性写 1 → 会议/录音无声，手动切回仍无声直到解除底层静音 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §1.1（配置实证、英文 Official Fix Request、恢复数据） | 飞书/Zoom 会议、语音转写、桌面录音瞬间无声；多麦工作流不可靠 | 界面关闭自动切换或改 `changeDefaultMic=false`；安装事件驱动守护 `spacepro mac audio-guard install --prefer-mic "<mic>" --fix-pico-settings --confirm`；`audio-guard audit/status` 只读核查 | **已成稿·未发送**：PITFALLS §1.1 含可直接提交的英文修复建议；本地守护已部署运行 | 20 次重连抢占演练采恢复时延、重启保持、真人会议远端确认；反馈稿脱敏打包后经用户预览授权发送（T44 链路） |
| BUG-2026-005 | PICO OS 6 空间容器中 `SpatialLaunchActivity` 将宿主 `DecorView` 保持 `View.INVISIBLE`，导致 Spatial Compose 内嵌裸 Android `WebView` 判定 `visibilityState="hidden"`、渲染 0 FPS 整区空白；未声明 NoTitleBar 主题时黑色旧版 ActionBar 裁切窗顶约 18dp | 2026-12-03 Spatial Compose 真机集成期间 | PICO OS 6.3.0 / Android 16；Spatial Compose BOM 6.3.4 + 系统 WebView/Chromium | Spatial Compose `AndroidView` 内嵌标准 `WebView` → DOM/无障碍树正常但画面空白；DevTools 读 `visibilityState==="hidden"`、帧率 0；未挂 NoTitleBar 主题时窗顶黑条裁切按钮 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.6（根因、`SpatialVisibleWebView` 模板、必备四件套） | 混合原生+WebView 的空间应用真机「上线即黑屏」；只在真机暴露 | 使用 `SpatialVisibleWebView` 子类强制 VISIBLE + `onResume`；`LAYER_TYPE_HARDWARE` + `hardwareAccelerated="true"`；Application 与 Activity 均挂 `Theme.Translucent.NoTitleBar.Fullscreen` | **仅仓库登记**：根治模板与 lint/文档约束已入坑库；未向 PICO 报告 | 在 `examples/spatial-compose-kotlin/` 补复现/修复对照 Demo；授权窗口录前后对照；可整理为官方反馈候选 |
| BUG-2026-006 | Android 16 Phantom Process Killer 默认限制全局幽灵子进程 ≤32，头显上 `tailcat`、`spacepro-sshd`、Termux/proot、本地 Python/Node 守护运行数分钟后被 `SIGKILL`（Signal 9） | 2026-12-02 起后台服务反复被杀 | PICO OS 6.3.0 / Android 16 | 部署多个用户态后台守护 → 数分钟内进程消失；`logcat` 退出信号 SIGKILL；`device_config` `max_phantom_processes` 默认 32 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §2.3；[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) | 无线桥、SSH、隧道、离线 AI 服务无保活时几分钟即断 | 已执行 `spacepro system phantom-fix --confirm`（设为 `2147483647`）；OTA 后用 `spacepro doctor` 复核 | **已缓解·待验收**：设置已写入并经核查长时在线；重启/OTA 持久性未验收 | 补重启后标志与进程自启验收（与 T32 §2.6、T41 联动）；把「ROM 应放宽/白名单开发者后台进程」列入官方反馈候选 |
| BUG-2026-007 | 同一头显同时存在无线 ADB（`127.0.0.1:15555`）与 USB ADB 时，对 USB 串口执行 `adb reverse` 会把同端口反向隧道句柄从无线 TCP 静默覆盖为 `UsbFfs`；拔 USB 后所有反向隧道瞬间清空 | 2026-12-04 凌晨拔线终验 | Android 16 `adbd`；adb 37.0.3；双 transport 同指一台 B3110 | 先对无线 serial reverse，再对 USB `<serial>` 同端口 reverse → `adb reverse --list` 显示 `UsbFfs` → 拔 USB → 内核关闭 UsbFfs 描述符 → 头显内全部反向端口失效 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §2.1；[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) | 拔线后所有经 reverse 的本地服务不可达；无线工作流中断 | 铁律：无线模式只对 `127.0.0.1:15555` 绑 reverse，严禁对 USB serial 绑定；改用 `spacepro-sshd` `ssh -R`；统一 `spacepro wireless up` 托管 | **仅仓库登记**：adbd 通用行为被双 transport 用法触发；仓库已加防护与文档 | `wireless doctor` 增加 reverse 传输归属校验（发现 `UsbFfs` 即报警）与保活重绑；物理拔线终验留档 |
| BUG-2026-008 | Snapdragon 8 Elite（`SM8850P`）+ Android 16 上，旧版 ONNX Runtime（≤1.23.2）初始化即 `SIGILL`：Android 16 限制非特权进程读 `ro.hardware.chipname`，旧 ORT 误判执行不兼容 SME 向量指令 | 2026-12-03 离线语音栈集成 | `SM8850P` / Android 16；ONNX Runtime ≤1.23.2；sherpa-onnx 旧 AAR | 加载 sherpa-onnx/旧 ORT AAR（含模型初始化）→ 进程硬崩溃 SIGILL；桌面/模拟器不复现 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.2；上游 [k2-fsa/sherpa-onnx#3490](https://github.com/k2-fsa/sherpa-onnx/issues/3490)；[`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md) | 端侧 ASR/VAD/声纹等离线 AI 应用无法启动 | 升级 ORT ≥1.24.4；采用 `sherpa-onnx-static-link-onnxruntime-2.0.3.aar`；`abiFilters=["arm64-v8a"]` | **上游已登记**：issue #3490 已 closed（标题即 SIGILL/升级 ORT）；本项目已按修复路线验证 | 离线栈统一锁定 v2.0.3 静态包；回填真机崩溃/修复对照 |
| BUG-2026-009 | WebSpatial 运行时 `SpaceWebAppRuntime`（`com.picoxr.webapp.runtime`）激进缓存同源 `app.webmanifest`：修改窗口尺寸、`baseplate_visibility` 后直接刷新不生效 | 2026-12-02/03 WebSpatial 开发 | PICO OS 6.3.0；WebSpatial Chromium M138 | 修改 manifest → 重新 `pico-cli url launch` → 窗口形态不变；强制停止运行时后重启才生效 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 快速表 #10、§3.5；[`VISIONOS_MIGRATION_AND_PITFALLS.md`](VISIONOS_MIGRATION_AND_PITFALLS.md) | 改配置后误判代码无效；迭代效率低；用户侧可能看到旧窗口形态 | `adb shell am force-stop com.picoxr.webapp.runtime`（必要时连 `com.picoxr.webappservice`）后重启；DevTools 选 `com.picoxr.webapp.*` 目标 | **仅仓库登记**：可由强制停止绕过；未外发 | 可在 `spacepro xr webspatial-dev` 自动加 force-stop；有官方渠道时一并反馈缓存策略 |
| BUG-2026-010 | `scrcpy` 默认开启音频转发，抓取头显画面后拔线/异常退出时未释放 `STREAM_MUSIC` 路由（切到 `remote_submix`），导致头显外放扬声器完全无声（音量条正常） | 2026-12-02 安装 scrcpy 5.0.1 后 | PICO OS 6.3.0；scrcpy 默认带音频 | 运行不带 `--no-audio` 的 scrcpy → 拔线/退出 → 头显扬声器无声；`dumpsys audio` 见 STREAM_MUSIC 路由异常 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §1.2 | 头显媒体/提示音无声，易误判硬件故障 | 铁律永远 `scrcpy --no-audio`；统一用 `spacepro cast camera`（硬编码 `--no-audio`）；误触发后 `spacepro system audio-doctor` | **仅仓库登记**：第三方工具与 Android 音频路由交互；项目侧已立规与工具兜底 | cast 文档与 SKILL 保留禁令；audio-doctor 覆盖 remote_submix 残留检测 |
| BUG-2026-011 | PICO Connect 麦克风回传延迟在 VRChat/SteamVR 场景切换后阶梯累积至 1–5 秒：社区逆向定位为采集流重开时 100 ms Audio Sink 旧缓冲未冲刷 | 社区长期高频报告；本项目 12-02/03 知晓，**未在本机独立复现** | PICO Connect（本机 20.6.7 未做累积演练） | 串流中切换世界/加载过场 → 应用释放并重开 `PicoStreamingMicrophone` → 麦回传延迟逐次叠加 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §1.2；社区工具 [Kill11/PicoStreamingMicrophoneKeeper](https://github.com/Kill11/PicoStreamingMicrophoneKeeper) | 语音串流/会议声音严重滞后 | 用 PicoStreamingMicrophoneKeeper 保活；累积后重启音频通道/重连清零；办公场景改用独立 USB 麦 + audio-guard（BUG-004） | **社区报告·未独立复现** | 授权会议/串流窗口做场景切换延迟累积复测；若复现并入官方反馈包 |
| BUG-2026-012 | 头显会话期间两次自动重启（2026-12-02）原因未归档；另确认 2026-12-03 00:05:33 一次重启与 `vm run-microdroid` 实验触发的看门狗重启强相关（boot reason `autoboot,charger`，电量 59%、温度正常，另有两份 SYSTEM_TOMBSTONE） | 2026-12-02 两次；已确认一次 12-03 00:05 | PICO OS 6.3.0；`ro.boot.bootreason=autoboot,charger`；Gunyah/Microdroid 实验 | 历史重启时 logcat/last_kmsg/pstore/dropbox 未系统采集，环形日志可能轮转；Microdroid 负例可复现看门狗重启 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.7；[`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md) §4 | 未知重启中断长时 QA/串流/后台任务；无法判断系统稳定性、供电还是实验操作 | 重启后尽快采集 `/sys/fs/pstore`、`dumpsys dropbox`、`logcat -b crash`、tombstones、PICO dload/logcatch；生产会话避免 Microdroid 实验 | **证据不足·待取证**：两次历史重启归因不足；Microdroid 一次有文档化因果线索 | 实现只读重启取证脚本；下次重启授权采集并回填；必要时向 PICO 提交 dropbox/pstore 证据 |
| BUG-2026-013 | Mac 版 PICO Connect 20.6.7 内置「问题反馈」表单的必填头戴型号列表只有 PICO 4 / 4 Pro / Neo 3 / 4 Ultra，缺少 PICO Space Pro（也无「其他」），消费端故障无法经客户端表单按正确机型提交 | 2026-12-04 渠道核对（无障碍树读表单定义） | PICO Connect Mac 20.6.7 | 打开 PICO Connect → 帮助中心 → 问题反馈 → 必填型号下拉无 Space Pro → 无法完成提交 | 渠道页 [PICO 中国服务支持](https://www.picoxr.com/cn/support)；本机渠道核对证据（私有） | 用户经客户端反馈时机型无法准确选择，工单可能错派；迫使改用邮箱 | 经官方售后邮箱 `service@picoxr.com` 明确写明机型 B3110/Space Pro（BUG-001 已采用）；或开发者工单门户 | **仅仓库登记**：渠道缺项已记录；未单独报告 | 把「表单型号列表补 Space Pro」并入统一反馈包；用户可在反馈中顺带提及 |
| BUG-2026-014 | 低电量时 Micro-OLED 偶发静默降刷或 PWM 滚动条纹干扰（首发买家实测视频）；本项目设备在低电量条件下未复测 | 2026-12-02 前后首发期社区买家视频（公开 B 站视频 `BV19Bk6zoEFz`） | PICO Space Pro 零售机；Micro-OLED；低电量场景 | 电量低时使用 → 画面滚动条纹/刷新率下降；充电或回升后是否消失未验证 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.4；[`ECOSYSTEM_AND_REVIEWS.md`](ECOSYSTEM_AND_REVIEWS.md) | 细字阅读/编码视觉干扰；可能误判面板硬件故障 | 保持电量 >20%；桌面开发接稳压 PD（避免 100% 高温久充） | **社区报告·未独立复现**：单一首发买家视频来源，视频内容未逐帧核验 | 授权窗口低电量（或模拟）下用 display-cadence/相机慢门复测 PWM 与 DFPS；复现则取证反馈 |
| BUG-2026-015 | PICO Connect 与 PICO Developer Center（PDC 1.5.1）底层争抢同一套桌面/投屏会话句柄（`ps_server`），两者串流/投屏互斥：同时开启导致会话失败或互相抢占 | 2026-12-02/03 工具链调试期间确认 | PICO Connect 20.6.7；PDC 1.5.1；共用 `ps_server` | Connect 看桌面虚拟屏时调用 PDC 投屏（或反向）→ 会话冲突；QA 媒体端点曾出现 HTTP 404 / DEVICE_BUSY(-2) / ALREADY_ERROR(-4) | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.5 第 3 条；§3.8 投屏链路 | 自动化切换投屏路径易踩互斥；QA 媒体端点偶发不可用 | 开 PDC 前彻底退出 PICO Connect，反之亦然；`spacepro xr app-function` 与 `spacepro doctor` 内置互斥保护；QA 前确认无三屏/Connect 会话 | **仅仓库登记**：官方两产品会话管理设计冲突；项目侧已加保护 | runbook 固化互斥检查；需要并行观测时向 PICO 提会话隔离需求（反馈候选） |
| BUG-2026-016 | WebSpatial SDK 四个高频公开缺陷：`#1340` 元素 z=0 平面遮挡/Z-Fighting；`#1325` Volume `webmanifest` 尺寸边界异常回退；`#1286` Radix `createPortal` 逃逸空间层；`#1209` Tailwind 默认不透明背景盖死透明玻璃窗 | 2026-12-04 调研取证（issue 持续报告） | `webspatial/webspatial-sdk`（PICO OS 6 WebSpatial，Chromium M138） | 按各 issue 最小复现：空间子元素停 z=0；volume manifest 单位/超限；Radix Dialog Portal 挂 document.body；Tailwind `bg-white` 根节点 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.5 第 4 条（逐条规避） | WebSpatial 应用出现遮挡、弹窗错位、透明窗失效；影响上架质量 | 正向 Z 偏移 ≥1px/4dp；manifest 写齐 width/height/depth 并清运行时缓存；Portal `container` 指向空间面板 Ref 或 Subwindow；`html,body,#root{background:transparent!important}` + `baseplate_visibility:"hidden"` | **上游已登记**：四个 issue 均在官方公开仓库；本项目文档给规避 | 跟踪 issue 修复版本；`tools/spatial-lint` 可加对应守卫；参赛应用回归四项 |
| BUG-2026-017 | 中国大陆零售固件无 GMS：Google ML Kit Translate / bundled Play 模型、Play Services Location、Play Integrity 等在离线或无 GMS 环境静默挂起、模型下载永久失败或抛 `ApiException` | 2026-12-02 设备基线取证（`GMS=false`） | 国行 B3110 / PICO OS 6.3.0；无 Play 服务 | 集成依赖 GMS 的能力并在国行机运行 → 功能静默失败 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.3；[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)；`spacepro offline probe --json` 报 `gms=false` | 依赖 GMS 的第三方 SDK/应用在国行机不可用；侧载 APK 功能残缺 | 全程 GMS-free 端侧栈：sherpa-onnx v2.0.3、HY-MT1.5-1.8B/llama.cpp/LiteRT-LM、PICO SpatialML | **仅仓库登记**：区域固件策略（cn/row/us 三区割裂）；已形成替代栈并真机验收 | 需海外版功能对照时另备 row/us 设备；可向 PICO 确认国行 GMS 可选方案 |
| BUG-2026-018 | PICO OS 6 首发版本部分应用之间暂不支持原生跨 App 拖拽传文件/内容（首发创作者实测） | 2026-12-02 前后首发评测（公开 B 站视频 `BV1Sv1CzTEX6`） | PICO OS 6.3.0 首发周期 | 两个应用间尝试拖拽文件/内容 → 无跨 App 拖拽手势/落点 | [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.4；[`ECOSYSTEM_AND_REVIEWS.md`](ECOSYSTEM_AND_REVIEWS.md) | 跨应用传文件/上下文不便；多工具协作断点 | 用本生态开源 GazeDrop（对视锁定局域网快传 + `.agctx.json` 上下文胶囊，<https://github.com/Boulea7/gazedrop-xr>）；或经 ADB/共享目录中转 | **社区报告·未独立复现**：媒体实测；本项目以 GazeDrop 替代 | OTA 后复测跨 App 拖拽是否补齐；仍缺失可并入官方反馈 |

### 1.1 已在 PITFALLS 登记、不单独建号的环境 / 外设 / 第三方条目

以下条目不是 PICO 固件/官方客户端缺陷，完整内容与修复命令在 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)，此处仅列索引防漏跟踪：

| 条目 | 性质 | 索引 |
| --- | --- | --- |
| macOS 本地网络隐私墙静默 `No route to host`（未签名进程不出现于授权列表） | macOS 行为 + 工具签名 | PITFALLS §2.2；tailcat 环回 `127.0.0.1:{15555,12222,13342}` |
| 路由器双频合一降 2.4G / DFS 退避 / macOS AWDL 信道 149 约 60 s 周期卡顿 | 网络环境 | PITFALLS §2.5；[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) |
| OpenSSH 全局 1Password `IdentityAgent` 阻断非交互 `ssh spacepro` | Mac 配置 | PITFALLS §2.4 |
| OBS 33.0.3 `SetVideoSettings` Qt 断言崩溃、`.sentinel` 锁、旧场景死源 | 第三方软件 + 配置漂移 | PITFALLS §3.5；`spacepro cast obs-doctor` |
| MS2130 采集卡掉 USB 2.0 MJPEG、USB-C 单面差分需 180° 翻转、HDCP 黑屏、插拔顺序 | 配件/线缆 | PITFALLS §3.4；[`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md) |
| 廉价 PD 坞不支持 PD 3.0 FRS 热插拔断电；390 g 计算盒散热与 100% 浮充鼓包风险 | 硬件/电源 | PITFALLS §3.4 |
| AirPods HFP 16 kHz 单声道塌陷；蓝牙麦抢占输入 | 蓝牙音频 | PITFALLS §1.2 |
| 官方聚合光纤线头显侧不可插拔固定、忌小半径弯折；躺姿误触侧边旋钮；框架眼镜划伤镜片/影响眼动 | 硬件物理边界 | PITFALLS §3.4 |
| `screencap --spatial` 在旧款非 OS 6 头显失败 | 版本兼容 | PITFALLS §3.4 |
| 三区账号/商店/Vibe Lab 割裂、中文开发者论坛迁移 | 平台流程 | PITFALLS §3.4；[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md) |
| 整机重启后 `/data/local/tmp` 服务不自启、无线端口归零 | 持久化工程 | PITFALLS §2.6 |
| wear-guard LaunchAgent 最小 PATH / serial 固化 / USB 拔线失效 | 本仓 macOS 守护 | PITFALLS §2.7；[`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md) §5 |
| Microdroid 受保护 VM 强拉触发看门狗复位 | 平台虚拟化边界 | PITFALLS §3.7；[`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md) §4 |
| FLV 投屏 HTTP 200 静帧 / 断流 | 投屏链路 | PITFALLS §3.8；[`CAST_SAMPLE_CHECK.md`](CAST_SAMPLE_CHECK.md)；[`DEVELOPER_FIELD_NOTES.md`](DEVELOPER_FIELD_NOTES.md) |

项目自身 CLI/工具缺陷不在本硬件/OS 台账跟踪，进入 kit 的 GitHub Issues 与待办清单。

---

## 2. 官方报告渠道与外发登记

### 2.1 渠道核对（2026-12-04 只读核对）

| 渠道 | 适用问题 | 地址 / 入口 | 备注 |
| --- | --- | --- | --- |
| PICO 中国官方售后邮箱 | 消费端硬件、PICO Connect 桌面故障（BUG-001/002/004 等首选） | `service@picoxr.com`；[PICO 中国服务支持](https://www.picoxr.com/cn/support) | 官网列售后邮箱；在线咨询与电话服务每天 09:00–21:00；邮件不要求打开头显或附日志 |
| PICO 互联产品开发者邮箱 | PICO Connect / 互联 SDK 与桌面功能 | `pico_connect@bytedance.com`（PICO 官方商店互联详情页列出的开发者渠道） | 与售后邮箱互补；发送前需用户确认 |
| PICO 开发者工单（Freshdesk 门户） | SDK、应用开发、上架、Vibe Lab | [developer.picoxr.com/zh/support/](https://developer.picoxr.com/zh/support/) | 消费端桌面互联故障建议先走售后；原中文开发者论坛已下线迁移 |
| Mac 客户端内「问题反馈」表单 | 客户端内直接反馈 | PICO Connect 20.6.7 → 帮助中心 → 问题反馈 | 必填机型列表缺 Space Pro（BUG-2026-013）；日志可选「不上传」 |
| 社区 / 开源渠道 | WebSpatial SDK、串流生态 | [Pico-Developer GitHub](https://github.com/Pico-Developer)、[`bbs.picoxr.com`](https://bbs.picoxr.com/)、上游 `webspatial/webspatial-sdk` | BUG-016 已在上游 issue 跟踪 |

### 2.2 外发登记（防重与回执）

| 日期时间（CST） | 关联 ID | 渠道 | 内容摘要 | 回执 / 工单 | 防重标记 |
| --- | --- | --- | --- | --- | --- |
| 2026-12-04 01:55（回执 UTC 时间戳 `2026-12-03T17:55:46Z`） | BUG-2026-001 | 用户本人邮箱 → `service@picoxr.com`，纯文本、单收件人、无抄送无附件 | 主题「PICO Space Pro 使用 USB 互联时，Mac 识别出三个桌面，头显只能打开两个」；正文含版本、接线、两路编码统计与三个问题 | 投递回执存本机验收证据包（私有）：`officialTicketNumberReceived=false`；截至 2026-12-04 无客服回复、无工单编号 | 已按收件人 + 完整主题在已发件精确复核仅一封；后续补充稿必须回复该线程或明确引用首报，不得重复首报 |

**待发送草稿**：BUG-001 补充证据中英稿、BUG-004 麦抢麦中英反馈（素材在 PITFALLS §1.1）、BUG-002 坞 HDMI 四条（已成稿于 [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)）。所有草稿在用户预览并明确授权前不得发送；未来的 `spacepro feedback` 命令链（待办 T44）默认只生成预览与脱敏报告，发送需显式 `--yes` 与交互确认，并与本台账联动回填。

---

## 3. 如何登记新缺陷

1. 先用 [`BUG_REPORT_TEMPLATE.md`](BUG_REPORT_TEMPLATE.md) 收集双语要素：复现步骤、设备/系统/CLI 版本、预期与实际、日志与证据、脱敏自检。
2. 在第 1 节主表续号 `BUG-2026-NNN`，状态先置 `仅仓库登记` 或 `证据不足·待取证`。
3. 工程性规避/检测命令沉淀到 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 对应小节并加锚点；本台账只保留索引与状态。
4. 需要对外反馈时，按第 2 节渠道选择，先出预览给用户；授权发送后在 2.2 登记时间、渠道、回执/工单号与防重标记。
5. 提交前运行 `./scripts/zero-leak-audit.sh`；媒体证据另行逐张/逐帧脱敏目检。
