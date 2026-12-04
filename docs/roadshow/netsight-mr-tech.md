# NetSight MR — 决赛 3 分钟路演套件（技术与生态线）

> 用途：PICO Space Program 决赛路演（3 分钟、现场真机演示）。叙事主线按任务指定为
> 「**技术与生态驱动：PICO Space Pro 独有能力 + 开源生态**」：脚本切得紧、证据硬、
> 兜底细，与产品功能线故事板互补，可按现场评委构成混用。
>
> 事实基准（全部可核对，核对日期 2026-12-05）：
> - 作品仓库（集成分支工作树）：`/Users/ln/Developer/Personal/_wt/netsight/integrate`
>   （公开地址 https://github.com/Boulea7/netsight-mr ，MIT License；
>   集成分支 `claude/ns-xr-iterate` HEAD `66213309209f1e58742a0b166273217a9ee7138d`）。
> - 核心依据：`README.md`（v0.3.2 当前入口主线）、`docs/CONTEST_SUBMISSION_KIT.md`
>   第 3 节 `<3 Min` 分镜与评分对齐、`docs/PROTOCOL.md`（协议规格，相当于本项目 SPEC）、
>   `docs/release-notes-v0.3.2.zh.md`、`docs/STORE_SUBMISSION_PACK.md`、
>   `docs/STORE_ASSETS_MANIFEST.md`、`skills/netsight/SKILL.md`、`docs/media/` 与
>   `android/assets/store/` 素材。NetSight 仓当前没有独立的 `docs/ROADSHOW.md` 与
>   `docs/SPEC.md`，本套件即按该角色补齐，所有事实只取自上述已交付文件与代码。
> - 目标设备：PICO Space Pro（机型 `B3110` / 代号 `swan` / 高通 `SM8850P` /
>   PICO OS `6.3.0` / Android 16 SDK 36 / 国行 GMS-Free），PICO Spatial SDK BOM
>   `6.3.4`（Spatial Compose，`pico.spatial.use_experimental_api=1`）；应用
>   `dev.netsight.mr`，versionName `0.3.2`（versionCode 5），仅 `arm64-v8a`，
>   minSdk 32 / target·compileSdk 35，APK 过 16 KB ELF 对齐与 R1001 三层图标契约。
> - 备稿当日本机实测（2026-12-05 03:00 CST，证据可复跑，命令见 §3.7）：演示 Mac 上
>   `netdeck-bridge` v0.3.2 正在 `127.0.0.1:9477` 提供服务，`/api/v1/health` 返回
>   `mode:"live"`、`auto_pair_available:true`；环回一键配对后 `GET /api/v1/host`
>   返回**真实**读数 CPU 69.8%、GPU 20%（macOS IOAccelerator 计数器）、内存 67.1%
>   （85.9 / 128 GiB），验证后已调用 revoke 撤销本次检查会话。同一时刻
>   `adb devices` 中 Space Pro 无线 transport `127.0.0.1:15555` 为 `offline`
>   （另有一台 arm64 Android 模拟器在线）——这正是 §3.4 故障表第 1–2 行的真实场景，
>   真机佩戴走查（T06/T32/T33）仍须在设备窗口按 §3.2 彩排完成，本套件不把无头/
>   夹具证据说成真机证据。
> - 合规红线：全文与 deck 不使用任何第三方 IP 名称——不出现任何虚构作品、
>   影视、游戏的专有公司、系统、角色、地名与品牌派生词（任务清单点名的
>   禁用词表同样全部回避，连举例都不写入正文）；
>   不把 Playwright 夹具渲染帧称为真机截图；不把待拍的 T33 真机详情图/视频说成已存在；
>   不把未执行的真机 30 分钟 soak 数据说成已完成；当前参赛入口是 v0.3 配对电脑面板
>   （路线 B 收敛，CI `entry_guard.py` 守护），v0.2 旧战术 HUD 只存在于 Git 历史与
>   Release v0.2.0，现场不演示旧入口。
>
> 路径约定：下文 `$NS` = `/Users/ln/Developer/Personal/_wt/netsight/integrate`；
> 本套件所在仓为 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude`
> （Claude 工作树）。幻灯片配图已复制到本仓
> `docs/roadshow/assets/netsight/`（编号 01–15，均已核对存在），同时给出 `$NS`
> 原始来源绝对路径与规格，便于 deck 制作取原图。

---

## 0. 叙事策略：为什么这条线能拿分

评分权重：创新 25 / 视觉 15 / 交互 15 / 功能 25 / 完成度 10 / 路演 10；
准入门槛是连续 30 分钟无崩溃、卡死、数据丢失。NetSight 容易被讲成「一个电脑监控
小窗」，技术与生态线把 3 分钟组织成一条论证链：

1. **平台独有性（打创新 25 + 交互 15）**：NetSight 不是把任务管理器搬进 VR，
   而是为 PICO Space Pro 重做的**共享空间常驻仪表**——Spatial Compose 6.3.4 的
   Planar 空间窗（Manifest `pico.spatial.windowcontainer`，默认 940×620 dp、
   `materialbackground=0`），走 PICO 系统空间输入（注视/捏合/手柄射线），面板
   Manifest 只声明 `INTERNET`/`ACCESS_NETWORK_STATE`/`ACCESS_WIFI_STATE`，
   不碰相机、麦克风、眼动与手部权限；`OnBackInvokedCallback` 承接手柄 Y/B 逐级返回；
   R1001 三层 1024 图标过官方契约；arm64-v8a + 16 KB ELF 对齐适配 Android 16。
   更硬的独有能力是**头显网络诊断**：沿 Android 分配给本应用的默认网络解析
   PICO 国区商店、校验 HTTPS 业务应答、从 PICO 互联下载服务用 Range 实读 1 MiB
   计时，并经 `WifiInfo`/`MloLink` 逐链读出 Wi-Fi 7 多链路信道与收发速率——
   这是 Space Pro 的 Wi-Fi 7/Android 16 网络栈与 PICO 官方端点才能完整呈现的体检。
2. **数据诚实与工程可信度（打功能 25 + 完成度 10）**：5 秒轮询、10 秒失败重试、
   断线保留上次读数与时间、缺测显式「暂无读数」绝不伪造 0/100（T15 契约）；
   CPU 双采样点、GPU 只读真实 OS 计数器（macOS IOAccelerator / Linux DRM sysfs）；
   401 清配对、403 `insufficient_scope` 保留会话进版本不匹配态；配对令牌
   EncryptedSharedPreferences（AES256-GCM）、新伴侣仅授 `host:read`、环回默认、
   明文流量仅放行环回、解除配对先 revoke。集成分支基线：Go `-race` 11 个测试包
   全 ok、Android 73/73（13 测试类）+ lint 0 error、Web 62/62 + tsc 0 错、
   Python 五道门禁全绿、无头夹具 15 帧 0 pageerror。
3. **开源生态（打创新 25 + 路演 10，回应可持续性质疑）**：MIT 仓库含三端——
   原生 Kotlin Spatial Compose 面板、Go `netdeck-bridge` 跨平台伴侣（Adapter
   接口 + Registry，真实协议适配器覆盖本机指标、mDNS/SSDP/ONVIF/ARP 五引擎发现、
   Home Assistant/Matter/miIO/ONVIF-RTSP/LG webOS/三星 Tizen/Chromecast/AirPlay/
   SSH/ADB/WoL）、React 19 + Vite 同构 Web 面板；CI 含 Go -race、四平台交叉编译、
   双 APK、Zero-Leak/第三方词表/入口守卫/i18n/资产审计门禁。生态入口尤其适合
   技术评委：`skills/netsight/SKILL.md` 是给 Claude Code、Codex 等 AI Agent 的
   一键部署技能，配合本套件 `spacepro netdeck` 命令，一条命令完成构建、起桥、
   隧道、安装、启动——开源不只是公开代码，而是任何人与任何 Agent 都能复现扩展。
4. **诚实边界本身是路演分**：主动说明仓内 `docs/media/` 是脱敏后的当前面板真实
   画面、`docs/iterate/shots/` 是生产 Web 构建的夹具渲染（非真机截图）、3 张
   真机详情图与 ≤3 分钟视频仍是 T33 待拍槽位、真机 soak 待设备窗口；并用
   「真机主路径 + 同构 Web 面板直播 + 离线真实帧/海报」三级兜底保证现场不冷场
   （§3）。NetSight 还有一个别家没有的兜底：**头显万一不可用，投影上的浏览器
   Web 面板连同一个桥、跑同一套 ComputerPanel 状态机，核心指标/历史/断线节拍
   全程可演**。

现场角色建议：**演讲者**（口播 + 翻片；可佩戴 Space Pro 或由演示员佩戴操作）
+ **场控/演示员**（Mac 上维护 `netdeck-bridge` 与 `adb reverse`、切换大屏信号
源与 8 页 deck、执行冷启动/负载/断线恢复 cue、必要时切 Web 面板或兜底帧）。
单人作战时，赛前把所有 cue 编成脚本与快捷键，deck 设手动翻页，兜底物料放一个
离线目录。

---

## 1. 逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

### 1.1 大屏信号约定

- **`[S]` 幻灯片**：第 2 节的 8 页 deck（16:9，建议 2560×1440 导出；主色取自
  产品令牌：深森林绿 `#355a45`/`#39705a`、墨色 `#202522`、鼠尾草浅底
  `#eef2ec` 系、白玻璃 `#fbfcf9`）。
- **`[C]` 真机投屏**：Space Pro → 会场大屏的实时空间画面（链路见 §3.1，首选
  PICO 原生投屏或 USB + scrcpy/`spacepro xr capture-shot`）。主路径用
  **USB + `adb reverse tcp:9477` 环回通道**，这样「连接此电脑」一键自动配对、
  断线演练只切隧道即可受控复现。
- **`[W]` Web 同构面板**：演示 Mac 浏览器打开 `$NS/web` 生产构建（`npm run dev`
  或 `vite preview`），连同一个 `netdeck-bridge`，940px 宽窗口呈现同一
  ComputerPanel；这是头显故障时的**直播级**替代，不是截图。
- **`[F]` 离线真实帧/海报**：`docs/roadshow/assets/netsight/01–15` 与彩排录制的
  真机走查视频。其中 `01–08` 是仓内脱敏当前面板真实画面/商店合成素材，
  `09–14` 是 Playwright 对生产 Web 构建的**夹具数据渲染帧**（口播不得说成
  真机实时画面）；`16-real-network-diagnostic-result.jpg`（§3.2 待拍）是网络
  诊断节拍的真机结果兜底。

### 1.2 时间码脚本表（总时长 180 秒，讲稿合计约 820 字，按 4.5–5 字/秒 +
操作留白校准；数字、命令与路径放慢，操作段允许无台词）

| 时间码 | 时长 | 同步画面 / 操作（秒级 cue） | 逐字讲稿（提词用） | 技术/生态锚点（备查，不念） |
| --- | --- | --- | --- | --- |
| 0:00–0:03 | 3s | `[S]` 场控切 Slide 1（`assets/netsight/05-store-landscape-2560x1440.jpg` 全屏：NetSight MR 标题、PICO Space Pro · PICO OS 6 胶囊、连接页+系统状态合成、三枚特性胶囊、「开源 MIT · 无账号 · 无广告 · 无云服务」）。演讲者站定；场控最后核对：大屏信号、`adb devices` 见 Space Pro、`curl 127.0.0.1:9477/api/v1/health` 为 ok。头显内赛前停在已配对 Home。 | （0:02 开口）「各位评委好。」 | 主视觉源 `$NS/android/assets/store/landscape-2560x1440.jpg`（SHA `42d2d119…`，台账 `docs/STORE_ASSETS_MANIFEST.md`） |
| 0:03–0:10 | 7s | `[S]` Slide 1 保持；镜头可给左上角 R1001 原创准星图标（`08-icon-1024.jpg`）。 | 「我们是 Boulea7 团队。NetSight MR 把你自己电脑的处理器、内存和 GPU，放进 PICO Space Pro 的空间小窗。三分钟两条主线：Space Pro 的独有能力，和它背后的开源生态。」 | 包名 `dev.netsight.mr`；MIT；HEAD `6621330`；图标契约 PXRC-Package-R1001（前标留白 20.7% PASS） |
| 0:10–0:12 | 2s | 场控把大屏从 `[S]` 切到 `[C]` 真机投屏：头显共享空间中 NetSight 浅色面板悬浮在真实房间透视里（赛前已把窗口摆到投屏可见位置）。 | （停顿，让画面被看清） | 投屏链路 §3.1；真机当前画面同态见 `01-connect-screen-headset.webp` |
| 0:12–0:28 | 16s | `[C]` 保持 Home 态（「我的电脑 / 已连接 / 上次更新 HH:mm:ss」、三指标）；演讲者手势示意面板悬浮在空间中。 | 「开发者都熟悉这个瞬间：电脑在编译、渲染、跑任务，CPU 已经拉满，你却要摘下头显、打开任务管理器。NetSight 不做第二个任务管理器，它做一个常驻共享空间的只读仪表——打开应用就恢复配对，每五秒读一次。」 | README 第 3 行；轮询 5s 成功 / 10s 失败重试（README「快速开始」第 3 节）；入口直接挂载 ComputerPanel（`NetSightApp.kt`，`entry_guard.py` 守护） |
| 0:28–0:30 | 2s | 场控切 `[S]` Slide 2（三端架构 Mermaid 图 + 三条通道命令）。 | 「先看这条链路。」 | Slide 2 图源见 §2；协议规格 `$NS/docs/PROTOCOL.md` |
| 0:30–0:50 | 20s | `[S]` Slide 2：依次高亮三层——头显 Kotlin 面板 / Go 桥 / 电脑 OS 采样；场控在 0:40 把三条通道命令（`adb reverse`、`ssh -R`、配对码）逐条高亮。 | 「整条链路是三个开源组件。头显端是 PICO Spatial Compose 6.3.4 的原生 Kotlin 面板，一个 940×620dp 的共享空间平面窗；电脑端是 Go 写的 netdeck-bridge 伴侣，Windows、macOS、Linux 都能构建，v0.3 起默认只监听环回 9477；头显到电脑走 USB 反向转发、SSH 反向隧道，或局域网六位配对码。还有一个 React Web 同构面板。没有云服务，数据只在你的头显、电脑和局域网之间。」 | Manifest 窗口元数据 `android/app/src/main/AndroidManifest.xml`；桥默认 `127.0.0.1:9477`（README Quick Start）；`web/src/ComputerPanel.tsx`；`PRIVACY.md` 中英 |
| 0:50–0:52 | 2s | 切回 `[C]`；场控在 Mac 终端执行冷启动 cue：`adb shell am force-stop dev.netsight.mr && adb shell am start -W -n dev.netsight.mr/.platform.LaunchActivity`（USB transport）。 | 「看开场——我让场控冷启动应用。」 | 启动 Activity `.platform.LaunchActivity`（README 构建段同命令）；`singleTask` + `configChanges` |
| 0:52–1:02 | 10s | `[C]`：LaunchActivity → NetSight 面板直接进入已配对 Home（不经过配对页）；大屏可见「已连接」绿点与「上次更新」时间戳刷新。 | 「它直接恢复已有配对。配对令牌存在 Android EncryptedSharedPreferences，AES-256-GCM 加密；新伴侣只授予 host:read 只读权限，业务接口除 health 和配对外都要 Bearer。」 | `SecureBridgeTokenStore.kt`；README 隐私段；PROTOCOL 鉴权/scope；auto-pair `host_only` 默认 true（fail-closed） |
| 1:02–1:08 | 6s | `[C]` Home 三指标区：处理器/内存/图形处理器大数字与分段细进度条；内存行「已用 X GiB，共 Y GiB」。 | 「首页就是系统状态：CPU、内存、GPU 三项，百分比保留伴侣提供的一位小数，内存按 GiB 显示。」 | `ComputerPanel.kt`；`host_panel.xml` 文案 `panel_cpu/ram/gpu/ram_detail`；`/api/v1/host` 字段 |
| 1:08–1:22 | 14s | `[C]`：盯着「上次更新」时间，每 5 秒跳动一次、进度条微变；演讲者可指轮询节奏。 | 「每五秒发起一次只读读取；临时失败十秒重试；断线时保留上次读数和更新时间，不清会话。收到 401 才清除配对，收到 403 权限不匹配则保留会话、提示升级伴侣——两种失败严格分流。」 | `PanelController.kt`/`NetDeckBridgeClient.kt` 代际标记；release notes T02/T03；`panel_error_scope` 文案；Web 侧 stale 测试 |
| 1:22–1:26 | 4s | 场控在演示 Mac 运行 §3.3 负载脚本（N 个 `yes` 忙等 25 秒自动退出）；演讲者说「现在给电脑加负载」。 | 「现在我在演示电脑上启动一组真实计算负载。」 | 负载脚本 §3.3；桥 CPU 区间采样独立锁/singleflight（T16） |
| 1:26–1:36 | 10s | `[C]`：下一个 5 秒采样后 CPU 数字明显上行（备稿实测本机空闲基线约 20–70% 波动，加负载后趋近满载），分段进度条绿段增长；GPU/内存同步刷新。 | 「看 CPU 读数真实上升。这些数字全部来自操作系统计数器：CPU 用两个采样点算差值，macOS 的 GPU 利用率读 IOAccelerator，Linux 读 DRM 的 gpu_busy_percent——读不到就返回不可用，代码里明确禁止用 CPU 推算假 GPU。」 | `bridge/internal/telemetry/telemetry.go` `sampleRealGPU`（450ms 超时、round1、clamp）；`cpu_times.go`；`metrics_truth_test.go` |
| 1:36–1:42 | 6s | 场控把大屏切 `[F]` `assets/netsight/03-recent-samples-decimal.webp`（348×440，Windows 伴侣三次真实采样回放：CPU 7.4/4.8/4.6%、内存 59.4%、GPU 栏「暂无读数」）停留；演讲者指向 GPU 列。 | 「这是仓内脱敏的真实回放：这台 Windows 伴侣没有可读 GPU 计数器，GPU 一栏就写『暂无读数』——不伪造 0，也不伪造 100。」 | 源 `$NS/docs/media/windows-samples-decimal.webp`；README 第 15–17 行；T15 `Available=false` 省略/null |
| 1:42–1:46 | 4s | 切回 `[C]`；演示员手柄射线（或注视捏合）点「最近采样」入口。 | 「再看最近采样。」 | 入口文案 `panel_history`；Android `ComputerPanel.kt` 历史页 |
| 1:46–2:02 | 16s | `[C]` 历史表展开：表头「读取时间 / CPU / 内存 / GPU」，最新在上方，赛前已积累 ≥12 行（每 5 秒一行，约 60 秒）；逐行可见 `HH:mm:ss` 与一位小数；GPU 缺测行显示「暂无读数」；演讲者下滑/指表。 | 「它保留本次连接最近 12 次记录，最新的在最上面，时间统一到秒，百分比是伴侣精度的一位小数。这些采样只在头显和桥的当前会话内存里，不落盘、不上云；断线期间显示『未收到采样』，恢复后继续记。」 | `panel_history_scope`/`panel_missed`；README 第 13 行；Web `ComputerPanel.tsx` 历史 key 唯一测试 |
| 2:02–2:06 | 4s | 演示员点「返回系统状态」回到 Home；场控手放在隧道命令上；演讲者宣布「做一个现场断线演练」。 | 「可靠性不靠口头保证——我们现场断一次通道。」 | 断线状态机是本拍主角；`panel_offline`/`panel_stale` |
| 2:06–2:12 | 6s | 场控执行 `adb reverse --remove tcp:9477`（仅移除 USB 反向）；`[C]` 上一个轮询失败：状态点变灰「连接中断」，弹出暖红 alert 卡「无法连接……请检查通道（隧道或局域网）」+ 深绿「重试」按钮；**旧三指标与「上次更新」时间仍留在屏上**。 | 「我现在移除头显到电脑的反向隧道。注意看：面板没有清空、没有退回配对页，上次的读数和时间还在，同时给出具体下一步和卡内重试。」 | `fixture-offline` 同态 `assets/netsight/11-fixture-offline.png`（夹具渲染，仅备屏）；README 断线保留语义；Web `role="alert"` 卡测试 |
| 2:12–2:18 | 6s | 场控执行 `adb reverse tcp:9477 tcp:9477` 恢复；演示员点「重试」（或等 10 秒自动重试）；`[C]`  alert 卡消失、绿点「已连接」、「上次更新」跳到当前时间、新采样进入。 | 「隧道恢复，点重试——读数立刻回来，配对和历史都还在。这就是 30 分钟稳定性门槛需要的异常路径：不崩、不丢会话、可自愈。」 | 重试节奏 10s；`POST /pair/revoke` 仅在主动解除配对时调用；恢复后历史连续 |
| 2:18–2:22 | 4s | 演示员在 Home 点「头显网络诊断」入口 → 诊断页（标题「头显网络诊断」、说明、「开始检测」按钮）。 | 「接下来是只有 PICO Space Pro 上才完整的能力：头显自身的网络体检。」 | `HeadsetNetworkPanel.kt`（200 行）；`headset_network.xml` 文案；README 第 7 行 |
| 2:22–2:24 | 2s | 点「开始检测」；按钮变「停止检测」，各阶段行依次出现「等待结果」。 | 「它不需要电脑、不需要位置权限、不登录。」 | `HeadsetNetworkCheck.kt`（254 行）；无位置/相机权限 |
| 2:24–2:38 | 14s | `[C]` 检测逐行出结果（赛前在会场网络彩排过，预期 5–12 秒完成）：① 本应用默认网络（Wi-Fi·系统未标记 VPN，或 VPN 行）；② Wi-Fi 无线关联 + Android 报告接收速率 Mbps；③ MLO 分链表（链路 0/1、信道、活动/空闲、已关联、接收/发送速率，缺测「未报告」）；④ 商店域名解析毫秒；⑤ 商店 HTTPS `200 · 收到商店应答 · N ms`；⑥ 互联下载 `N Mbps · 1 MiB / N ms`。检测等待的 3–5 秒场控可切 `[S]` Slide 3（Space Pro 独有能力）。 | 「检测沿 Android 分配给本应用的默认网络：解析 PICO 国区商店、校验 HTTPS 业务应答，再从 PICO 互联下载服务用 Range 实读 1 MiB、含建连计时；同时读出 Wi-Fi 协商速率，和 Wi-Fi 7 多链路每条链路的信道、状态与收发速率——用的是 Android 公开的 WifiInfo 和 MloLink API。它不记录网络名称、地址和应用流量。」 | 端点常量 `HeadsetNetworkCheck.kt:108-111`（`appstore-cn.picoxr.com/api/app/ping` 期望 `pong`；`lf-streaming-archives.picoxr.com` 的 PICO Connect 20.6.7 样本，Range 0–1048575）；`WifiMloReadings.kt`；README 0.3.1/0.3.2 段 |
| 2:38–2:42 | 4s | 点「返回」回 Home；点头部 `English` 语言钮；`[C]` 面板即时重组为英文（NetSight / Settings / EN、My computer、Connected、Processor/Memory/Graphics、Last updated）。 | 「中英双语一键切换，不重启应用。」 | `values/` 与 `values-zh-rCN/` 键表；`i18n_check.py` Android 70/70、Web 68/68、76 映射 |
| 2:42–2:44 | 2s | 场控切 `[S]` Slide 6（开源生态栈）。 | 「最后是生态。」 | Slide 6 配图 `08-icon-1024.jpg` + 架构/适配器清单 |
| 2:44–2:50 | 6s | `[S]` Slide 6：MIT 仓库三端、Adapter 插件接口与真实协议清单、`skills/netsight/SKILL.md` 一键 Agent 部署。 | 「整套栈以 MIT 开源：Go 桥的协议适配器是干净的插件接口，发现与控制全部是真实网络帧；仓库还带一份给 Claude Code、Codex 的部署技能，把它交给 AI Agent，一条命令完成构建、起桥、隧道、装包、启动。」 | `bridge/internal/adapters/adapter.go`（`Adapter` 接口/`Registry`，local_host/chromecast/airplay/webos/tizen/onvif/miio/ssh/adb 真实分派）；`skills/netsight/SKILL.md` 第 1 节一键脚本；`spacepro netdeck` 子命令 |
| 2:50–2:56 | 6s | 场控切 `[S]` Slide 7（完成度证据：测试计数、CI 门禁、素材台账、包契约）；可在 2:52 插 3 秒 Mac 终端证据截图 `assets/netsight/evidence-netsight-tests.png`（赛前生成）。 | 「集成分支本机复跑：Go 竞态测试 11 个包全过，Android 73 个测试、Web 62 个测试全绿，lint 无 error；零泄漏、第三方词表、入口守卫、i18n、资产审计五道门禁全过，APK 过 16 KB 对齐和 R1001 图标校验。」 | README「构建与测试」基线（2026-12-04）；`make test`/`make audit`；`docs/STORE_ASSETS_MANIFEST.md`（PASS 20 / FAIL 3 仅 T33 真机图） |
| 2:56–3:00 | 4s | 场控切 `[S]` Slide 8（收尾：`06-store-square-1024.jpg` + 仓库地址 + 二维码 `assets/netsight/repo-qr-netsight.png` + 「谢谢评委」）；演讲者站直、点头；大屏定格不切。 | 「NetSight MR——让每一台电脑的状态，都在你的空间里。仓库 MIT 开源，欢迎试用、Issue 和 PR。谢谢评委！」 | 二维码赛前生成编码 `https://github.com/Boulea7/netsight-mr`；诚实边界见 §3.8 |

### 1.3 提词连读版（打印成 A5 手卡，按时间码标记；括号内为动作提示）

> **0:03** 各位评委好，我们是 Boulea7 团队。NetSight MR 把你自己电脑的处理器、内存和 GPU，放进 PICO Space Pro 的空间小窗。三分钟两条主线：Space Pro 的独有能力，和它背后的开源生态。
>
> **0:12**（切真机投屏，面板悬浮在真实房间）开发者都熟悉这个瞬间：电脑在编译、渲染、跑任务，CPU 拉满，你却要摘下头显、打开任务管理器。NetSight 不做第二个任务管理器，它做一个常驻共享空间的只读仪表——打开应用就恢复配对，每五秒读一次。
>
> **0:30**（切 Slide 2 架构）整条链路是三个开源组件。头显端是 Spatial Compose 6.3.4 的原生 Kotlin 面板，940×620dp 共享空间平面窗；电脑端是 Go 写的 netdeck-bridge，三平台可构建，v0.3 起默认只听环回 9477；通道走 USB 反向、SSH 隧道或局域网六位配对码；还有 React Web 同构面板。没有云服务，数据只在你的头显、电脑和局域网之间。
>
> **0:52**（场控冷启动 App）看开场，冷启动后它直接恢复配对。令牌存 EncryptedSharedPreferences、AES-256-GCM；新伴侣只授 host:read 只读权限，业务接口都要 Bearer。
>
> **1:02**（Home 三指标）首页是 CPU、内存、GPU 三项，百分比一位小数，内存按 GiB。每五秒只读一次，失败十秒重试；断线保留上次读数和时间、不清会话；401 才清配对，403 保留会话提示升级。
>
> **1:26**（场控跑负载脚本）现在给电脑加一组真实负载——看 CPU 真实上升。数字全来自 OS 计数器：CPU 双采样差值，macOS GPU 读 IOAccelerator，Linux 读 DRM sysfs；读不到就「暂无读数」，绝不用 CPU 推算假 GPU。（切真实回放帧）这台 Windows 伴侣没有 GPU 计数器，GPU 栏就是「暂无读数」，不伪造 0 或 100。
>
> **1:46**（打开最近采样）最近 12 次记录、最新在上、时间到秒、一位小数；只在当前会话内存里，不落盘；断线显示「未收到采样」，恢复继续记。
>
> **2:06**（场控移除 adb reverse）现场断一次通道：面板变「连接中断」、弹出带重试的具体指引，但旧读数和时间还在、配对没清。（2:12 恢复 reverse，点重试）通道恢复，读数立刻回来，配对和历史都在——异常路径不崩、不丢会话、可自愈。
>
> **2:22**（进网络诊断，开始检测）最后是 Space Pro 独有的头显网络体检：不需要电脑、位置权限或登录。它沿 Android 默认网络解析 PICO 国区商店、校验 HTTPS 应答，再从 PICO 互联下载服务实读 1 MiB 计时；同时读出 Wi-Fi 协商速率和 Wi-Fi 7 每条 MLO 链路的信道、状态、收发速率。不记录网络名、地址和流量。（2:38 切 English）中英双语即时切换。
>
> **2:44**（切 Slide 6/7）整套栈 MIT 开源：Go 桥适配器是插件接口，全是真实网络帧；还有给 Claude Code、Codex 的一键部署技能，一条命令复现。集成分支基线：Go 竞态 11 包、Android 73 测试、Web 62 测试全绿，五道门禁全过，APK 过 16 KB 与 R1001 校验。
>
> **2:56**（Slide 8 定格）NetSight MR——让每一台电脑的状态，都在你的空间里。MIT 开源，欢迎 Issue 和 PR。谢谢评委！

**节奏校准**：彩排用秒表跑满 3 遍；若超时，按以下顺序砍操作（台词不砍证据数字）：
① 2:24–2:38 网络诊断的逐行等待压缩为「结果页直接展示」（赛前把结果页停在完成态，上台只点一次「重新检测」或直接展示已完成结果并口播）；
② 1:22–1:36 负载脚本改为展示备稿实测截图/当场自然波动，不跑脚本；
③ 2:06–2:18 断线演练改为只切 `[F] 11-fixture-offline.png` + 口播（风险最高的一拍，见 §3.4）；
④ 2:38–2:42 English 切换取消，用 `09-fixture-home` 的 EN 同构帧带过；
⑤ 2:50–2:56 终端证据切窗取消，只留 Slide 7。砍完应稳定在 2:55–2:59。

---

## 2. 幻灯片大纲（8 页，每页标题 / 要点 / 配图来源路径）

> 制作规格：16:9，2560×1440 导出；主色令牌 `#355a45`（深森林绿主按钮/标题强调）、
> `#39705a`（进度绿）、`#202522`（墨色正文）、`#5c665f`（次要灰绿）、
> `#eef2ec`/`#f4f7f2`（鼠尾草浅底）、暖红 `#b4553f`（断线 alert 描边/标题）；
> 字体用系统无衬线（PingFang SC / Helvetica Neue / Inter 类），数字用 tabular
> 等宽数字。所有配图均为自有原创资产或仓内脱敏真实画面/夹具渲染帧，无第三方
> 美术、图标包或字体；夹具帧在使用时保留或加注「生产 Web 构建夹具渲染 · 非真机截图」。
> 每页标注对应脚本时间码与主用信号。

### Slide 1 — 封面：在 PICO 空间小窗里查看配对电脑实时指标（0:00–0:10）

- 标题：**NetSight MR**
- 副标题：PICO Space Pro · PICO OS 6 ｜ 配对电脑 CPU · 内存 · GPU 空间监控窗 ｜ MIT 开源
- 要点（直接用宽海报已有文案与胶囊）：
  - 「在 PICO 空间小窗中查看配对电脑实时指标」
  - 胶囊：`CPU · 内存 · GPU 实时读数`／`最近 12 次采样 · 伴侣精度`／`中英双语 · 数据不出局域网`
  - 页脚：`开源 MIT · 无账号 · 无广告 · 无云服务` ＋ `github.com/Boulea7/netsight-mr`
- 配图来源：
  - 主视觉整图（首选，已含标题/双面板合成/胶囊/图标）：
    本仓 `docs/roadshow/assets/netsight/05-store-landscape-2560x1440.jpg`
    （2560×1440，复制自 `$NS/android/assets/store/landscape-2560x1440.jpg`，SHA-256 前 12 `42d2d1193ceb`）
  - 角标图标：本仓 `docs/roadshow/assets/netsight/08-icon-1024.jpg`
    （1024×1024，源 `$NS/android/assets/store/icon-1024.jpg`，SHA `eb8b984a9800…`；
    透明底需求用 `15-icon-512.png`，源 `$NS/web/public/icons/app-512.png`）

### Slide 2 — 架构：一个空间面板 + 一个开源桥 + 三条通道（0:30–0:50）

- 标题：**三端开源，一条只读数据链**
- 要点：
  - 头显端：原生 Kotlin + PICO Spatial Compose 6.3.4，`ComputerPanel` 直接挂载；
    Manifest 声明 Planar 空间窗 `NetSightOpticsDeck`，默认 940×620 dp；
    仅 `INTERNET`/`ACCESS_NETWORK_STATE`/`ACCESS_WIFI_STATE` 权限。
  - 电脑端：Go `netdeck-bridge`（`bridge/cmd/netdeck-bridge`），默认
    `127.0.0.1:9477` 环回；`/api/v1/host` 只读指标；Adapter/Registry 插件接口
    承载真实协议；状态目录 `0700`、凭据 `0600`（Windows DACL）。
  - 通道三选一：A `adb reverse tcp:9477 tcp:9477`（推荐，USB 稳定）；
    B `ssh -fN -R 9477:127.0.0.1:9477 <电脑别名>`；C 同局域网 + 六位配对码
    （`POST /api/v1/pair/claim`，按源 IP 分桶限流）。环回一键
    `POST /api/v1/pair/auto` 严格拒绝非环回来源，默认 `host_only=true`。
  - 同构 Web：React 19 + Vite + WebSpatial 2.0 的 `ComputerPanel.tsx`，
    与 Android 端同一协议、同一状态语义，可作现场直播兜底。
  - 数据流：头显 ↔ 你的电脑/局域网；无云端、无账号、无分析 SDK；不使用相机/麦克风。
- 配图来源：
  - 架构图（本页用 Mermaid 重绘，源事实文件）：`$NS/docs/PROTOCOL.md`
    （第 1 节 CLI 参数、鉴权与 scope、配对/撤销/ticket、REST/WS）、
    `$NS/README.md`「快速开始」、`$NS/skills/netsight/SKILL.md` 第 1 节一键脚本。
    可直接渲染的 Mermaid：
    ```mermaid
    flowchart LR
      H["PICO Space Pro · OS 6.3 · Spatial Compose 6.3.4<br/>NetSight MR 原生面板（940×620dp）"]
      W["React 19 + WebSpatial 2.0<br/>同构 ComputerPanel"]
      B["netdeck-bridge（Go，Win/macOS/Linux）<br/>127.0.0.1:9477 · host:read · Adapter 注册表"]
      O["本机真实采样<br/>CPU 双采样 / 内存 GiB / IOAccelerator·DRM GPU"]
      P["PICO 官方端点<br/>商店 ping · 互联 1MiB · Wi-Fi7 MLO"]
      H -->|"Bearer JSON · 5s 轮询"| B
      W -->|"同一协议"| B
      B --> O
      H -->|"默认网络直连诊断"| P
      H -.->|"USB adb reverse / SSH -R / LAN 配对码"| B
    ```
  - 连接页真实画面（架构页右侧小图）：本仓 `docs/roadshow/assets/netsight/01-connect-screen-headset.webp`
    （1400×924，源 `$NS/docs/media/paired-computer-headset.webp`，脱敏当前连接页）
  - 三条隧道命令的应用内帮助帧：`13-fixture-help-tunnels.png`
    （720×2102，夹具渲染，含 `spacepro netdeck tunnel`/`adb reverse`/`ssh -R` 三行）

### Slide 3 — PICO Space Pro 独有能力：空间面板 + 网络体检（2:24 等待段 / Q&A）

- 标题：**为 Space Pro 的空间与网络栈而生**
- 要点（两组独有面，全部写在 Manifest/代码/公开 API 里）：
  - **空间原生**：Spatial Compose 6.3.4 Planar 共享空间窗（OS 级窗口容器，
    非 Activity 内画面板）；系统注视/捏合/手柄射线输入，面板无需眼动/手部
    危险权限；`enableOnBackInvokedCallback=true` 承接 Y/B 逐级返回；
    R1001 三层 1024 图标 + SDF 掩码过官方 `make_icon.py --check`
    （layer_0 内切圆 alpha=255、前标四边留白 20.7%）；arm64-v8a、
    全部 LOAD 段 16 KB 对齐（适配 Android 16 / 商店强校验）。
  - **头显网络诊断（独占节拍）**：`HeadsetNetworkCheck` 沿
    `ConnectivityManager.getActiveNetwork()` 的**本应用默认网络**执行；
    无可用默认网络时 DNS/HTTPS/下载一律不发起并如实提示；分别报告
    系统 VPN/网络类型与代理、`WifiManager.getConnectionInfo()` 的 Wi-Fi 关联
    与 Android 接收速率、`WifiInfo.getMloLinks()` 各链路信道/状态/收发速率
    （缺测「未报告」、系统报 0 显示 0；Wi-Fi 7 标志本身不等于 MLO 已启用）；
    商店 `https://appstore-cn.picoxr.com/api/app/ping` 校验 `pong` 业务应答；
    PICO 互联下载 URL 用 `Range: bytes=0-1048575` 读满 1 MiB，按整次请求
    含建连计时报 Mbps。
  - 隐私姿态：诊断不需要电脑、位置权限或登录，不记录网络名称/地址/应用流量；
    0.3.2 起区分「Wi-Fi 无线关联」与「本应用默认网络」，息屏/系统限制时
    关联 AP 的分链读数仍可见。
- 配图来源：
  - Home 面板真实结构帧（夹具渲染，展示三指标与布局）：
    本仓 `docs/roadshow/assets/netsight/09-fixture-home.png`（1880×1784；
    数据为夹具 `Fixture Office PC`，图注须标明）
  - 网络诊断结果页：**赛前彩排真机拍摄槽位**
    `docs/roadshow/assets/netsight/16-real-network-diagnostic-result.jpg`
    （待拍；拍摄规范：头显空间截图或投屏截图，含 DNS/HTTPS/下载/MLO 四段，
    脱敏后 OCR 双检；对应 `$NS/android/assets/store/detail-*` 的 T33 流程）
  - 代码事实出处（Q&A 可打开）：`$NS/android/app/src/main/kotlin/dev/netsight/mr/network/HeadsetNetworkCheck.kt`、
    `WifiMloReadings.kt`、`ui/HeadsetNetworkPanel.kt`、
    `$NS/android/app/src/main/res/values-zh-rCN/headset_network.xml`

### Slide 4 — 真实数据契约：不伪造的仪表（1:36–1:46 备屏 / Q&A）

- 标题：**每一个数字都有来源，每一个缺测都有名字**
- 要点：
  - 三指标契约：`/api/v1/host` 中 `cpu_available/gpu_available/ram_available`
    为 false 或采样为 null 时省略键，客户端显示「暂无读数」；绝不把缺测写成
    0 或 100（T15，`metrics_truth_test.go` 锁定）。
  - 真实采样：CPU 为两次采样点的时间差利用率（首次无第二点显示缺测；
    多处理器组 Windows 主机可能缺测）；内存读 OS 真实容量/可用量，GiB 展示；
    GPU 仅在能读到真实计数器时上报——macOS `ioreg IOAccelerator` 利用率、
    Linux `/sys/class/drm/card*/device/gpu_busy_percent`；Windows 当前
    伴侣 GPU 列诚实缺测。
  - 精度与历史：百分比一位小数（伴侣 `round1`）；最近 12 次、最新在上、
    `HH:mm:ss`；两端仅当前会话内存保留；断线期「未收到采样」。
  - 状态机分流：成功后 5s 下一次；临时失败 10s 重试；断线保留最后读数与
    `lastUpdated`；`401 unauthorized` → 清配对回连接页；
    `403 insufficient_scope` → 保留会话显示「版本/权限不匹配」，提示升级桥；
    解除配对先 best-effort `POST /api/v1/pair/revoke` 再清本地凭据。
- 配图来源：
  - 真机脱敏条带（CPU 43% / 内存 62% / GPU 0% 与分段轨道）：
    本仓 `docs/roadshow/assets/netsight/02-system-status-strip.webp`
    （1404×347，源 `$NS/docs/media/host-metrics-headset.webp`）
  - Windows 三次真实采样回放（GPU「暂无读数」）：
    `03-recent-samples-decimal.webp`（348×440，源 `$NS/docs/media/windows-samples-decimal.webp`）
  - 宽幅历史条带：`04-recent-samples-strip.webp`（1330×388，
    源 `$NS/docs/media/windows-recent-samples.webp`）
  - 历史页夹具全帧（备屏）：`10-fixture-history.png`（1880×2024）

### Slide 5 — 安全与现场韧性：配对生命周期与断线自愈（2:02–2:22 备屏）

- 标题：**为不可靠的现场网络设计的状态机**
- 要点：
  - 配对安全：环回自动配对仅接受 loopback 对端与环回/空 Origin，畸形 JSON 400，
    默认 `host_only=true`（只授 `host:read`）；LAN 认领强制六位码 + 按源 IP
    分桶限流 + 到期轮换；令牌存 Android EncryptedSharedPreferences（AES256-GCM），
    `allowBackup=false`；`network_security_config.xml` 全局禁明文，仅放行环回主机名。
  - 桥侧：v0.3 默认环回监听，显式 `-listen :9477` 才监听所有网卡并打印醒目警告；
    mDNS 仅非环回时广播；启动日志配对码掩码；业务 JSON API 拒绝 `?token=`
    长期令牌，WS/MJPEG 仅 Bearer 或短期一次性 `?ticket=`；安全头
    `nosniff`/`no-referrer`；CORS 白名单；公开 health 不返回主机名/bridge_id；
    状态目录 0700、凭据 0600，Windows 用限定当前账户的 DACL/DPAPI。
  - 断线韧性（现场已演）：隧道移除 → 10 秒级失败检测 → alert 卡（`role="alert"`、
    具体下一步、卡内重试）+ 旧值/时间保留；隧道恢复 → 重试即续；配对与 12 采样
    历史不丢。
  - 兜底哲学：应用自身把「设备没反应/通道断/版本不匹配」做成可见状态而非崩溃；
    路演层另有 Web 同构直播与离线物料（§3）。
- 配图来源：
  - 断线 alert 卡夹具帧：`11-fixture-offline.png`（1880×1704）
  - 403 版本/权限不匹配卡：`12-fixture-scope-mismatch.png`（1880×1784）
  - 设置页（地址脱敏、液态玻璃开关、更换电脑、解除配对分组）：
    `14-fixture-settings.png`（1880×1864）
  - 配对首屏夹具帧：`09` 同目录外的 `01-connect-screen-headset.webp`（真实）/
    配对表单校验帧在 `$NS/docs/iterate/shots/panel-hints-valid-zh-940.png`
    （未复制，需要时从源目录取）

### Slide 6 — 开源生态：MIT 三端 + 协议适配器 + AI Agent 部署技能（2:42–2:50）

- 标题：**不只是开源代码，是可被人和 Agent 复现的栈**
- 要点：
  - 仓库 `https://github.com/Boulea7/netsight-mr`，MIT（`LICENSE`），
    中英双语 README 与 `PRIVACY.md`；无云端、无账号、无广告、无分析 SDK。
  - 三端：Android 原生（Kotlin + Spatial Compose 6.3.4，73 单测）、
    Go 桥（11 个含测试包 `-race` 全过、四平台交叉编译）、Web（React 19 + Vite，
    62 测试 + tsc）。
  - 桥的生态纵深（同一二进制、同一协议）：`Adapter` 接口 + `Registry` 插件式
    分派，真实适配器含本机主机指标、Chromecast CastV2、AirPlay、LG webOS、
    三星 Tizen、ONVIF/RTSP（时钟偏移安全 WS-Security）、米家 miIO（原生握手 +
    AES JSON-RPC）、SSH（只走本机 agent/known_hosts，不存密码）、ADB、Wake-on-LAN；
    发现层五引擎并发：mDNS/DNS-SD（`_netsight._tcp` 等 10 类服务）、SSDP/UPnP、
    ONVIF WS-Discovery、ARP/OUI 厂商指纹、14 端口有界 TCP 探测；
    设备如实标注 `LIVE_READY`/`PAIRING_REQUIRED`/`CONFIGURED`，零模拟桩。
  - Agent 生态入口：`skills/netsight/SKILL.md` 给出从零到真机的一键脚本
    （构建桥 → 起服务 → `spacepro netdeck tunnel`/`adb reverse` →
    构建并侧载 APK → 启动），并内置密钥零泄漏与 Tier-3 动作确认规则；
    与本套件 `spacepro netdeck run/tunnel/status/discover` CLI 互操作。
  - 扩展方式：新增协议 = 实现 `Adapter` 并在 Registry 注册；Android/Web 面板
    经同一 `/api/v1` 契约消费，协议演进有 `docs/PROTOCOL.md` 与 scope 版本协商。
- 配图来源：
  - 图标：`08-icon-1024.jpg` / `15-icon-512.png`（原创准星菱形：青/琥珀扫描环 +
    四角取景框 + 中心菱形，无第三方标识）
  - 宽海报生态文案区：`05-store-landscape-2560x1440.jpg`
  - 代码/文档出处（幻灯片用代码块或截图）：`$NS/bridge/internal/adapters/adapter.go`、
    `$NS/bridge/internal/discovery/`、`$NS/skills/netsight/SKILL.md`、
    `$NS/docs/PROTOCOL.md`、`$NS/Makefile`

### Slide 7 — 完成度证据：测试、门禁、素材台账、包契约（2:50–2:56）

- 标题：**不是演示原型：一条全绿的工程流水线**
- 要点（2026-12-04 集成分支本机复跑基线，均可复跑）：
  - Go：`go vet ./...` 干净；`go test -race -count=1 ./...` 11 个含测试包全 ok
    （server/pairing/store/telemetry/adapters 等）。
  - Android：`:app:testDebugUnitTest` 13 个测试类 **73/73** 通过、0 失败 0 错误；
    `:app:lintDebug` 无 error（33 条既有 warning）；debug 与 unsigned release
    APK 均构建成功；`-Pvibelab.localDebugSigning=true` 出可侧载 debug 签名包。
  - Web：Vitest 4 个测试文件 **62/62**；`tsc --noEmit` 0 错；`vite build` 成功。
  - Python/门禁：`zero_leak_audit.py` 248 文件通过；`ip_word_audit.py` 产品树
    0 命中；`entry_guard.py` 锁定入口必须是 ComputerPanel；`i18n_check.py`
    （Android 70/70、Web 68/68、76 条映射）+ 9 单测；`asset_audit.py`
    （4 素材 READY / 3 个 T33 详情槽 PENDING）+ 11 单测；`.github/scripts`
    20 个 unittest 全过；`make audit` 退出 0；无头夹具截图 15 张 0 pageerror。
  - 赛事清单：`vibelab_check.py android` → PASS 20 / WARN 0 / FAIL 3，
    剩余 3 项仅为 T33 真机详情图与视频（不得用渲染图冒充）。
  - 包/图标契约：仅 arm64-v8a；16 KB ELF 对齐（`p_align ≥ 0x4000`、
    `useLegacyPackaging=false`）；R1001 六层图标无缺口、官方检查 PASS；
    商店 4 张合成素材均 <0.25 MiB 且 OCR 双检 0 敏感命中。
  - **诚实边界**：真机佩戴/凝视/手柄手感、30 分钟 soak（0 崩溃/0 ANR 门槛）、
    T33 真机截图与 ≤3 分钟视频待设备窗口（U7）执行；运营主体/隐私 URL 为发布
    事项 U6；正式签名 keystore 由维护者持有（U5）。
- 配图来源：
  - 赛前生成终端证据截图（建议路径，非现有资产）：
    本仓 `docs/roadshow/assets/netsight/evidence-netsight-tests.png`
    （内容：`make test` 尾部计数、`make audit` 退出 0、`vibelab_check`
    PASS 20/FAIL 3、`git rev-parse HEAD` = `6621330…`；生成命令 §3.7）
  - 素材台账与 SHA：`$NS/docs/STORE_ASSETS_MANIFEST.md`、
    `$NS/docs/release-v0.3.2-checklist.md`
  - CI 配置：`$NS/.github/workflows/`、`$NS/Makefile`

### Slide 8 — 收尾：开源邀请与仓库（2:56–3:00）

- 标题：**NetSight MR — 让每一台电脑的状态，都在你的空间里**
- 要点：
  - 仓库：`https://github.com/Boulea7/netsight-mr`（MIT，欢迎 Issue / PR / 现场试用）
  - 一句话复现：电脑 `go build` 起桥 → `adb reverse tcp:9477 tcp:9477` →
    头显打开 NetSight 点「连接此电脑」。
  - 现场可继续：Q&A 可当场用 `curl /api/v1/host` 看真实读数、用 Web 面板自由操作、
    打开仓库与 `PRIVACY.md`。
  - 团队：Boulea7（独立开发）；无版号、免费、无内购。
- 配图来源：
  - 方海报（二维码旁）：本仓 `docs/roadshow/assets/netsight/06-store-square-1024.jpg`
    （1024×1024，源 `$NS/android/assets/store/square-poster-1024x1024.jpg`，SHA `df41ace5…`）
  - 视频封面候选：`07-video-cover-2560x1440.jpg`（2560×1440）
  - 二维码（赛前生成，编码仓库 URL）：
    本仓 `docs/roadshow/assets/netsight/repo-qr-netsight.png`
    （生成：`qrencode -o repo-qr-netsight.png -s 8 -m 2 https://github.com/Boulea7/netsight-mr`
    或任意 QR 工具；当前本机无 qrencode/Python qrcode，赛前在有工具的机器生成）

---

## 3. 真机演示步骤与失败兜底（设备没反应时怎么办）

### 3.1 现场投屏链路（让评委看到头显画面）

按可靠性排序，赛前全部试通并约定切换口令：

1. **首选：PICO 原生投屏 / PICO 互联到会场 Mac 或投影**（设备自带
   `com.pvr.picocast` 1.7.1 与 PICO Connect 20.6.7，要求 OS ≥6.3.0，本机基线
   已满足）。Mac 侧用 PICO 互联或采集接收；大屏输入源固定为场控 Mac。
   优点是空间合成画面完整；缺点是依赖现场 Wi-Fi/投屏器，需赛前在会场网络验证。
2. **USB-C 数据线 + scrcpy（USB ADB，不依赖现场网络）**：`adb devices` 见
   Space Pro 后 `scrcpy --no-audio --max-size=1920`；可同时彩排录制
   `--record docs/roadshow/assets/netsight/rehearsal-netsight-3min.mp4`。
   注意 scrcpy 镜像的是 Android 2D 合成；若空间窗画面异常，改用下一条空间帧链路。
3. **本套件 CLI 空间帧/录屏**（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude`
   已构建 `bin/spacepro`）：
   - 单张空间截图：`spacepro xr capture-shot --spatial`（失败回退
     `adb exec-out screencap -p`，默认 1920×1080）；
   - 彩排录屏：`spacepro xr capture-video --duration 180 --out docs/roadshow/assets/netsight/rehearsal-netsight-3min.mp4`
     （经 HTTP-FLV `:13342` + ffmpeg，时长 1–300s）；
   - 设备体检：`spacepro doctor`、`spacepro device snapshot --json`（PR #3 合入后）。
4. **直播级替代 `[W]`：Web 同构面板**：场控 Mac 浏览器开 `$NS/web`
   （`npm ci && npm run dev`，或 `npm run build && npm run preview -- --port 4173`），
   窗口宽 940px，连同一个 `127.0.0.1:9477` 桥；核心指标、最近采样、断线 alert、
   403 卡、中英切换全部可演。**唯一没有 Web 对应的是 Android 原生网络诊断页**，
   该节拍用 §3.2 待拍的真机结果图或手机热点现场跑。
5. **终极兜底 `[C]` 失败时**：Mac 离线图片查看器打开
   `docs/roadshow/assets/netsight/` 01–15 + 8 页 deck PDF + 彩排视频。

> 通道一致性：主路径的「连接此电脑」走环回自动配对，依赖
> `adb reverse tcp:9477 tcp:9477`。若 `adb devices` 同时有 USB、`127.0.0.1:15555`、
> 局域网 `:5555` 多个 transport，所有 `adb` 命令加 `-s <USB-serial-or-transport>`，
> 且 `adb reverse` 要建在**演示用的那个 transport** 上；最稳妥是上台只插 USB、
> 断开无线 ADB（`adb disconnect 127.0.0.1:15555`），使默认 transport 唯一。
> 备稿当日实测 `127.0.0.1:15555` 为 `offline`，正是多 transport 场景的常见状态。

### 3.2 赛前准备清单

**T-1 日（彩排，不上台；真机操作由机主/授权操作者执行）**

- [ ] 预约并完成 PICO 设备窗口（发布事项 U7，建议赛前 1–2 天）：按
  `pico-space-pro-kit-claude/docs/DEVICE_ACCEPTANCE_SPEC.md` 八步流水线对
  `dev.netsight.mr` 跑一轮核心流程 + 30 分钟 soak（`spacepro xr soak-test
  --package dev.netsight.mr --duration 1800`，判据 0 PID 重启/0 FATAL/0 ANR、
  PSS 稳态增长 <20%、热不节流、fd 回基线）；报告脱敏归档。
- [ ] 安装候选包并对账（在 `$NS` 集成分支构建，记录 HEAD `6621330…` 与 SHA）：
  ```sh
  cd /Users/ln/Developer/Personal/_wt/netsight/integrate/android
  export JAVA_HOME=<JDK21> ANDROID_HOME="$HOME/Library/Android/sdk"
  ./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug --offline --max-workers=2
  # 可侧载 release（debug 签名）：
  ./gradlew :app:assembleRelease -Pvibelab.localDebugSigning=true --offline --max-workers=2
  adb -s <usb> install -r app/build/outputs/apk/debug/app-debug.apk
  # 或 app/build/outputs/apk/release/app-release.apk（localDebugSigning 产物）
  shasum -a 256 app/build/outputs/apk/debug/app-debug.apk
  ```
  仓内已有构建产物：`android/app/build/outputs/apk/debug/app-debug.apk` 与
  `release/app-release-unsigned.apk`（2026-12-04 基线）。
- [ ] 构建并启动**专用演示桥**（避免复用来历不明的长驻进程；备稿机上已有一个
  主检出桥在 `:9477` 以 `-listen :9477` 运行且 health 0.3.2 正常，可复用，
  但彩排建议用环回专用实例）：
  ```sh
  cd /Users/ln/Developer/Personal/_wt/netsight/integrate/bridge
  go build -trimpath -ldflags="-s -w" -o bin/netdeck-bridge ./cmd/netdeck-bridge
  # 若 9477 被占且确认是旧演示桥：lsof -ti tcp:9477 | xargs kill   # 操作者确认后执行
  ./bin/netdeck-bridge -listen 127.0.0.1:9477 -discovery=false -mdns=false \
      -state-dir "$HOME/.config/netsight-roadshow" &
  curl -fsS http://127.0.0.1:9477/api/v1/health | python3 -m json.tool
  ```
- [ ] 建立通道并完成配对：
  ```sh
  adb devices -l                       # 确认唯一/目标 transport
  adb -s <usb> reverse tcp:9477 tcp:9477
  adb -s <usb> shell am start -W -n dev.netsight.mr/.platform.LaunchActivity
  ```
  头显上点「连接此电脑」→ 自动配对 → 进入「我的电脑」Home；确认三指标有真实读数
  （Apple Silicon Mac 的 GPU 应可读；若演示机是 Windows 且 GPU 缺测，正好保留
  「暂无读数」节拍）。
- [ ] **预置演示数据**：保持连接 ≥70 秒，让「最近采样」积累 ≥12 行（5s/行）；
  确认「上次更新」时间在跳；在设置里确认语言中文、玻璃开关状态符合 deck 口径；
  把面板窗口在空间中摆到投屏构图最佳位置（940×620 dp 默认窗）。
- [ ] 跑通断线演练两遍：`adb reverse --remove tcp:9477` → 见中断卡与旧值保留；
  `adb reverse tcp:9477 tcp:9477` → 点「重试」恢复；记录恢复耗时。
- [ ] 跑通网络诊断：在**会场同款网络**（或手机热点）下点「开始检测」，确认
  DNS/HTTPS/1MiB 下载/MLO 四段出结果；若会场 Wi-Fi 有门户认证或限速，
  提前用手机热点兜底并实测；**把成功结果页用空间截图拍下、脱敏、OCR 双检后存为**
  `docs/roadshow/assets/netsight/16-real-network-diagnostic-result.jpg`。
- [ ] 用 scrcpy 或 `spacepro xr capture-video` 录一条完整 3 分钟真机走查
  （按 §1 脚本），存 `docs/roadshow/assets/netsight/rehearsal-netsight-3min.mp4`，
  另剪 60 秒精华（连接→三指标→历史→断线→网络诊断）。
- [ ] 制作 8 页 deck 并在会场同款比例大屏检查字号/对比度；导出 PDF + PPTX
  放 Mac 桌面与 U 盘；生成 `repo-qr-netsight.png` 与
  `evidence-netsight-tests.png`（§3.7）。
- [ ] 把 §3.5 兜底物料包复制到 Mac 本地与 U 盘各一份，全部离线可开；
  彩排 §1 全脚本至少 3 遍并计时（目标 2:55–2:59）。

**T-30 分钟（现场 staging，演讲者与场控并行）**

- [ ] 头显电量 ≥80% 或全程接电；擦镜片、调 IPD/瞳距与佩戴；清理通知；
  系统亮度调高、音量确认；手柄电量 ≥80% 并完成配对（主路径以系统空间输入/
  凝视捏合或手柄射线点按为主，无物理键盘依赖——NetSight 面板是触屏/空间
  交互设计，Web 兜底才用键盘）。
- [ ] Mac 侧：桥 health 绿（`curl -s localhost:9477/api/v1/health`）；
  `adb devices` 见目标 transport 且 `adb reverse --list` 含
  `tcp:9477 tcp:9477`；投屏链路试通并看到头显画面；大屏输入源切到场控 Mac；
  deck 停在 Slide 1；Web 面板标签页开着停在配对 Home（`[W]` 待命）；
  兜底图片目录、彩排视频、终端证据窗口各就各位；U 盘插好；负载脚本就绪。
- [ ] 与演讲者对暗号：切 `[S]`/`[C]`/`[W]`/`[F]` 的口令或举手信号；
  明确场控负责冷启动、负载、隧道移除/恢复三个 cue 的时间点（§1.2 已标秒）。
- [ ] 手机秒表/计时就位；打印 §1.3 提词手卡；手机热点提前开好并测试
  网络诊断可达 PICO 端点。

### 3.3 正式演示主路径（与 §1 脚本一一对应）

1. **开场定格（0:00）**：大屏 Slide 1 海报；头显停在已配对 Home；演讲者 0:02 开口。
2. **切真机（0:10）**：场控切 `[C]`；口播痛点与产品定义，镜头给空间悬浮面板。
3. **架构（0:30）**：切 Slide 2，讲三端与三通道；不现场敲命令（命令在页上）。
4. **冷启动恢复配对（0:50）**：场控执行
   `adb -s <usb> shell am force-stop dev.netsight.mr && adb -s <usb> shell am start -W -n dev.netsight.mr/.platform.LaunchActivity`；
   预期 2–4 秒内 Direct 进入 Home 且「已连接」。若冷启动后停在连接页（配对
   存储异常），演示员点「连接此电脑」走环回自动配对（前提 reverse 在）。
5. **三指标（1:02–1:22）**：指 CPU/内存/GPU 大数字、GiB 行、分段轨道与
   5 秒刷新；口播轮询与 401/403 分流。
6. **负载（1:22–1:36）**：场控在 Mac 终端运行：
   ```bash
   # demo-load.sh — 25 秒可控 CPU 负载，自动退出；按演示机核数起忙等
   N=$(sysctl -n hw.ncpu 2>/dev/null || nproc)
   for _ in $(seq 1 "$N"); do yes >/dev/null & done
   PIDS=$(jobs -p)
   sleep 25
   kill $PIDS 2>/dev/null || true
   ```
   （Linux/macOS 均有 `yes`；不要用 `sudo`；脚本只占 CPU 不写盘。）
   观察下一个 5 秒采样 CPU 上行；随后切 `[F] 03-recent-samples-decimal.webp`
   讲「暂无读数」契约。
7. **最近采样（1:46–2:02）**：点「最近采样」，展示 ≥12 行、时间戳、一位小数、
   GPU 缺测行；点「返回系统状态」。
8. **断线演练（2:06–2:18）**：场控 `adb -s <usb> reverse --remove tcp:9477`；
   等中断卡（最多一个失败周期 ~10s）；讲旧值保留；场控
   `adb -s <usb> reverse tcp:9477 tcp:9477`；演示员点「重试」或等自动重试。
   **若彩排中该节拍恢复不稳，正式场改用 `[F] 11-fixture-offline.png` 讲设计，
   不做真实断链。**
9. **网络诊断（2:22–2:38）**：进「头显网络诊断」→「开始检测」；等待时可切
   Slide 3；结果出来逐段讲；若现场网络失败，这本身是诚实诊断（按阶段显示
   DNS/TLS/HTTP/Range 具体错误），可切 `16-real-network-diagnostic-result.jpg`
   彩排结果并说明「这是昨天在同一网络环境彩排的真机结果」。
10. **双语（2:38–2:42）**：点 `English` 看即时切换。
11. **生态与证据（2:42–2:56）**：切 Slide 6 → Slide 7（可插证据截图 3 秒）。
12. **收尾（2:56–3:00）**：切 Slide 8 定格二维码与仓库；演讲者收尾。
13. **Q&A 衔接**：保持应用在 Home；评委要求验证时，场控可 30 秒内跑
    §3.7 的 health/host 只读命令（或打开 Web 面板自由操作），不在 3 分钟内
    跑全量 Gradle/Go 测试。

### 3.4 失败兜底决策表（任一异常 10 秒内进入对应处置；不得在台上调试超过 10 秒）

| 故障现象 | 0–10 秒处置（演讲者/场控） | 兜底层级 |
| --- | --- | --- |
| 头显黑屏、休眠、戴了没反应 | 按电源键唤醒；确认佩戴传感器/重新戴上；短按电源亮屏；场控同时把大屏切 Slide 1 保持讲解 | A 恢复；30s 不恢复 → C/W |
| 头显完全无响应/卡死 | 长按电源 10–15s 强制重启；场控切彩排视频或 Slide 1 继续口播；重启后若 App 不在，用 `adb shell am start` 拉起 | B/C |
| 头显没电/关机 | 立即接 USB-C 电源；无法开机则场控切 `rehearsal-netsight-3min.mp4` 并继续讲 | B |
| `adb devices` 看不到设备 / transport `offline`（备稿当日实测 `127.0.0.1:15555 offline`） | 优先换 USB-C 数据线直连（绕过无线 ADB）；`adb kill-server && adb start-server`；无线则 `adb disconnect 127.0.0.1:15555 && adb connect <头显IP>:15555`；唤醒头显并确认开发者模式/USB 调试授权弹窗点允许 | A；60s 不恢复 → W/C |
| 启动器找不到 NetSight MR | 头显应用库搜「NetSight」；USB 连着时场控 `adb shell am start -W -n dev.netsight.mr/.platform.LaunchActivity`；必要时 `adb install -r app-debug.apk`（赛前已装则不必） | A；失败 → C |
| App 闪退/ANR | 从头显最近任务重开（面板无持久业务状态，配对令牌在 EncryptedSharedPreferences，重开即恢复）；连续两次异常 → 切 Tier B 彩排视频，口播「看彩排时在同一台 Space Pro 上录制的完整走查」；事后 `adb logcat -d -t 800` 取日志，不在台上排查 | B |
| 打开 App 停在连接页、不恢复配对 | 先看 `adb reverse --list`；缺则重建 `adb reverse tcp:9477 tcp:9477`；点「连接此电脑」走环回自动配对；仍失败走「使用配对码」（桥启动日志/`-pair-code` 固定码取六位码） | A |
| 点「连接此电脑」提示「未检测到头显到电脑的通道」 | 这是设计内的通道探测卡：场控检查桥 health 与 reverse；按卡内三条可复制路径之一重建（`spacepro netdeck tunnel --port 9477` / `adb reverse` / `ssh -R`）；演讲者顺势讲三通道设计 | A（转为讲解点） |
| 桥没起 / `curl health` 不通 | 场控在 Mac 启动专用桥（§3.2 命令）；检查 9477 端口占用与 `lsof -i:9477`；若旧桥在但版本旧（health `version` 非 0.3.2），重启为 `$NS` 新构建 | A/W |
| 配对码错误/限流提示 | 环回路径不需要码；若走 LAN 码：用桥当前六位码（启动日志掩码显示时用 `-pair-code` 显式固定码重启，或 `POST /api/v1/pair/code` 持已有会话查询）；触发限流则等冷却或换环回通道 | A |
| 面板显示「版本/权限不匹配」（403） | 这是新版面板连旧桥的预期态：保留会话不清除；场控把桥换成 v0.3.2 构建并重启，面板点「重新配对」或重试；口播讲 401/403 分流设计 | A |
| 指标一直不刷新/时间不动 | 看桥进程与 `/api/v1/host`；CPU 首次缺测是正常（需两个采样点，等 5–10s）；确认演示机未睡眠（`caffeinate -i` 可赛前挂）；点卡内「重试」 | A/W |
| GPU 显示「暂无读数」 | **不是故障**：当前演示机无可用 GPU 计数器（如 Windows 伴侣）；把它当诚实契约亮点讲，切 `03-recent-samples-decimal.webp`；若想演示 GPU 数值，换 Apple Silicon Mac（IOAccelerator）或 Linux DRM 主机 | 转为演示点/F |
| 断线演练后 reverse 恢复但面板没自愈 | 点 alert 卡「重试」；或切后台再回前台触发；仍不行则冷启动 App（配对保留） | A |
| 网络诊断超时/某段失败 | 按页内阶段文案如实讲（DNS 未解析/TLS 失败/HTTP 非 200/Range 不符/样本未收全各有独立文案）；切手机热点点「重新检测」；或切 `16-real-network-diagnostic-result.jpg` 彩排真机结果 | A/F |
| 会场 Wi-Fi 需门户认证/无互联网 | 网络诊断改手机热点（赛前已测）；其余主流程（指标/历史/断线）走 USB 环回，**不依赖会场网络**；把「网络诊断自带诚实分段错误」当功能讲 | A |
| 大屏无投屏画面 | 场控检查大屏输入源/HDMI/采集卡/投屏器；重插 USB；重启 scrcpy 或 `spacepro xr capture-shot` 链路；切 PICO 原生投屏；60s 未恢复 → 大屏用 Mac 上的 `[W]` Web 面板（浏览器全屏 940px 窗）或 deck + 帧，演讲者继续，评委可围看头显 | W/C |
| 投屏卡顿/花屏 | scrcpy 降 `--max-size=1280`、关 Mac 其他占用；空间帧改单张截图节奏；或大屏切 `[S]`/`[F]`，头显操作继续 | A/C |
| 手柄/凝视点按无响应 | 面板所有操作都可由系统空间输入完成；唤醒手柄、查电量、重新配对；擦镜片/调瞳距；演示员改用射线或直接由场控用 `adb shell input`？——不依赖 adb input；改用 `[W]` Web 面板承接同一节拍讲解 | A/W |
| English 切换无反应/文案溢出 | 重重点一次语言钮；窄窗英文排版有测试覆盖；或用 `09-fixture-home.png` 的 EN 同构帧（`panel-home-en-940.png` 在 `$NS/docs/iterate/shots/`）带过 | F |
| 时间落后/节奏失控 | 按 §1.3 节奏校准砍单顺序；保核心四拍：主张+架构 → 冷启动恢复+三指标 → 最近采样 → 断线自愈；网络诊断与生态压缩为 Slide 3/6/7 各一句 | 脚本裁剪 |
| 评委要求现场看代码/测试/仓库 | 场控 Mac 备 `$NS` 本地副本与 `evidence-netsight-tests.png`；30 秒内可跑 §3.7 的 health/host 与 `python3 .github/scripts/asset_audit.py`；全量 `make test` 分钟级，只在 Q&A 且时间允许时后台跑 | 证据包 |
| 设备被其他队伍占用/无法用真机 | 启用 Tier B 彩排真机视频 + Tier C deck/15 帧；口播明确「这是同一台 Space Pro 上的彩排真实录制」与「夹具帧是生产 Web 构建渲染、非真机截图」，不冒充实拍 | B/C |

### 3.5 三级兜底物料包（赛前在 Mac 建离线目录 `docs/roadshow/assets/netsight/fallback/`）

- **Tier A — 真机直播**：Space Pro + 已装 `dev.netsight.mr` + 已配对 + ≥12 采样
  预置 + USB 线 + `adb reverse` + 投屏链路（§3.1–3.2）。
- **Tier B — 真机预录视频**：`rehearsal-netsight-3min.mp4`（§1 全流程真机录制）
  + 60 秒精华；必须真机录制，不得用夹具帧/商店合成图拼接冒充视频；
  T33 正式 ≤3 分钟参赛视频入库后可替换。
- **Tier C — 静态证据包**（全部离线可开）：
  - 8 页 deck 的 PDF 与 PPTX；
  - `assets/netsight/01–15` 全部图片（真实面板画面 `01–08`、夹具帧 `09–14`、
    图标 `15`）与待拍 `16-real-network-diagnostic-result.jpg`；
  - `evidence-netsight-tests.png`、`repo-qr-netsight.png`；
  - 文档离线副本：`$NS/README.md`、`$NS/docs/CONTEST_SUBMISSION_KIT.md`、
    `$NS/docs/PROTOCOL.md`、`$NS/docs/STORE_SUBMISSION_PACK.md`、
    `$NS/docs/STORE_ASSETS_MANIFEST.md`、`$NS/docs/release-notes-v0.3.2.zh.md`、
    `$NS/PRIVACY.md`、`$NS/LICENSE`、`$NS/skills/netsight/SKILL.md`。
- **Tier W — Web 同构直播（NetSight 特有）**：场控 Mac 上 `$NS/web` 生产构建
  + 同一桥；浏览器全屏窗口即可承接除原生网络诊断外的全部节拍，且是**实时**
  而非录屏。
- 备份介质：Mac 本地 + U 盘 + 可选个人云一份；现场网络不可信时不依赖云端。

### 3.6 三档时长裁剪（若现场临时改时长）

- **180 秒完整版**：§1 全脚本。
- **120 秒版**：0:00–0:28 开场+痛点（28s）→ 0:28–0:50 架构压缩为 Slide 2
  12s → 0:50–1:22 冷启动+三指标（32s）→ 1:46–2:02 最近采样压缩为 10s →
  2:06–2:18 断线演练（12s，不稳则切帧）→ 2:22–2:38 网络诊断结果页直展（12s）
  → 2:44–2:56 生态+证据合并（12s）→ 收尾 6s；砍负载脚本与 English 现场切换。
- **90 秒版**：Slide 1（8s）→ 真机 Home 三指标 + 冷启动恢复（25s）→
  最近采样 + 「暂无读数」诚实契约（20s）→ 断线隧道演练或离线卡（15s）→
  网络诊断结果页 + MLO 一句（12s）→ Slide 6/7 生态证据合并（8s）→ 收尾 2s。

### 3.7 现场可复跑的证据命令（场控 Mac，仓库 `$NS`）

```sh
NS=/Users/ln/Developer/Personal/_wt/netsight/integrate

# 1) 桥健康与真实读数（路演前后均可跑；token 只存 shell 变量、不打印）
curl -fsS http://127.0.0.1:9477/api/v1/health | python3 -m json.tool
TOKEN=$(curl -fsS -X POST http://127.0.0.1:9477/api/v1/pair/auto \
  -H 'Content-Type: application/json' \
  -d '{"client_name":"roadshow-check","platform":"mac","host_only":true}' \
  | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')
curl -fsS http://127.0.0.1:9477/api/v1/host -H "Authorization: Bearer $TOKEN" \
  | python3 -m json.tool
curl -fsS -X POST http://127.0.0.1:9477/api/v1/pair/revoke \
  -H "Authorization: Bearer $TOKEN" >/dev/null && echo "check session revoked"

# 2) 秒级门禁（输出可截图进 evidence-netsight-tests.png）
cd "$NS"
python3 -I .github/scripts/asset_audit.py            # 期望：4 ready + 3 pending-t33
python3 -I .github/scripts/i18n_check.py               # 期望：Android 70/70、Web 68/68
python3 -I .github/scripts/ip_word_audit.py .         # 期望：产品树 0 命中
make audit                                            # 期望：退出 0

# 3) 分钟级全量测试（Q&A/彩排；需 Go 1.26、JDK21、Android SDK 35、Node 22）
cd "$NS" && make test        # Go -race 11 包 + Web 62/62 + Android 73/73
```

生成证据截图时把上述尾部输出与 `git -C "$NS" rev-parse HEAD`
（应为 `66213309209f1e58742a0b166273217a9ee7138d`）同屏截取；截图只作证据展示，
不修改仓库。备稿当日（2026-12-05 03:00）第 1 组命令已实测通过：health
`version=0.3.2/mode=live`，host 真实返回 CPU 69.8%、GPU 20、RAM 67.1%
（85.9/128 GiB），revoke 成功。

### 3.8 演示红线（任何兜底都不得突破）

- 不把 `docs/iterate/shots/` 的 Playwright 夹具渲染帧称为真机截图；`09–14`
  在 deck/口播中一律标注「生产 Web 构建夹具渲染」；`01–08` 是仓内脱敏的当前
  面板真实画面/由其合成的商店素材，可称「仓内真实面板画面」，但不冒充决赛现场
  刚拍的设备截图。
- 不播放未录制的「真机视频」冒充实拍；Tier B 视频必须是彩排真机录制；
  T33 的 3 张 2560×1440 真机详情图与 ≤3 分钟视频入库前，Slide 3/7 对应槽位
  明确标「彩排待拍」。
- 不演示 v0.2 旧战术 HUD/多窗口雷达入口作为当前产品：路线 B 已把打包入口收敛为
  ComputerPanel 且有 `entry_guard.py` 守护；多协议能力以桥 API/代码/生态页呈现，
  不在 3 分钟内操作旧入口（旧栈在 Git 历史与 Release v0.2.0，可在 Q&A 给仓库链接）。
- 不声称使用头显相机/麦克风/眼动/手部追踪：当前面板 Manifest 无相关权限，
  空间交互走 PICO 系统输入链；网络诊断不使用位置权限。
- 真机 30 分钟 soak 数据未产生前，只展示测试基线与验收协议，不编造帧率/温度/
  PSS/续航数字；网络诊断的速度是 1 MiB 样本含建连的单次结果，不表述为持续
  串流带宽。
- 全文与 deck、手卡、二维码落地页不使用任何第三方 IP 名称或派生品牌词；
  不展示含旧品牌烤字的历史媒体（`preview.webp`、旧 banner 已在仓内标记弃用，
  本套件不引用）。

---

## 4. 评委 10 个刁钻问题与回答（技术与生态线）

> 回答口径：先给结论，再给可核对的文件/命令/实测；诚实边界主动说。

**Q1（真机与数据真实性）：你刚才的数字是预录的还是现场真的？怎么证明不是演示桩？**

A：三层可验证。第一，现场主路径跑的是装在 PICO Space Pro 上的真实 APK
（`dev.netsight.mr`，集成分支 HEAD `6621330` 构建），数据来自场控 Mac 上
真实运行的 `netdeck-bridge`；我在备稿时（今天凌晨）刚用环回配对调过
`/api/v1/host`，拿到的是这台 128 GiB Apple Silicon Mac 的真实读数
CPU 69.8%、GPU 20%（IOAccelerator）、内存 67.1%，检查完已撤销会话。
第二，脚本里有现场负载节拍：场控启动 25 秒多核忙等，头显上下一个 5 秒采样
CPU 必然上行，评委可以随时指定一个进程或让我们跑 `curl /api/v1/host` 对照
Mac 活动监视器。第三，代码里没有 mock 开关：GPU 读不到计数器就返回不可用、
UI 显示「暂无读数」，`metrics_truth_test.go` 还锁了「禁止用 CPU 推算假 GPU」。
仓内 `docs/media/` 是脱敏后的真实面板画面，`docs/iterate/shots/` 是夹具渲染
帧，我们在材料里明确区分，不把任何渲染帧说成真机截图。

**Q2（PICO 独有性）：一个电脑监控面板，做成手机 App 或普通 Android 平板也能跑。NetSight 到底用了哪些 PICO Space Pro 独有能力？换到别的头显还剩什么？**

A：独有面是具体的、写在 Manifest 和代码里的。① 形态：PICO Spatial SDK 6.3.4
Spatial Compose 的 OS 级 Planar 空间窗（`pico.spatial.windowcontainer`，
`NetSightOpticsDeck`，940×620 dp，`materialbackground=0`），面板常驻共享空间、
可与真实房间透视共存，这不是一个 Activity 里画卡片。② 输入：系统注视/捏合与
手柄射线直接操作空间面板，Y/B 经 `OnBackInvokedCallback` 逐级返回；面板不申请
眼动/手部/相机权限。③ 平台契约：R1001 三层 1024 图标 + SDF 掩码过官方检查，
arm64-v8a 与 16 KB ELF 对齐满足 Android 16/商店门禁。④ 最硬的是头显网络诊断：
它调用 Android 16 的默认网络与 `WifiInfo`/`MloLink` 公开 API，读出 Space Pro
Wi-Fi 7 三频段多链路的逐链信道/速率，并探测 PICO 国区商店与 PICO 互联下载
端点——这套「设备自身网络体检」与这台机器的网络栈和 PICO 服务绑定。可移植的
部分是刻意分层的：协议与采样在 Go 桥、面板状态在 Kotlin/Web 同构实现，换平台
只需重写空间壳；Web 客户端今天就能在任何浏览器跑同一面板。我们不把「能跑在
Android 上」冒充「只有 Space Pro 能做」。

**Q3（范围收敛质疑）：我看过你们仓库早期版本有全屋设备雷达、摄像头视频窗和战术 HUD，为什么决赛只演示一个电脑指标小窗？是不是把大头砍了？**

A：这是面向 3 分钟现场与 30 分钟稳定性门槛的**诚实路线收敛**，不是能力消失。
当前打包入口按路线 B 收敛为 `ComputerPanel`（CI `entry_guard.py` 强制守护），
因为「配对电脑三指标 + 12 采样 + 断线诚实 + 网络诊断」是一条能在真机上稳定
闭环、可在 3 分钟内完整验证的主线；旧的多窗口战术 HUD 不可从启动入口到达，
已在 T07 删除/归档，Git 历史与 GitHub Release v0.2.0 完整保留、提交可回退。
但生态纵深仍在同一个开源桥里：`bridge/internal/adapters/adapter.go` 的
`Adapter` 接口与 Registry 仍有本机指标、Chromecast、AirPlay、webOS、Tizen、
ONVIF/RTSP、米家 miIO、SSH、ADB 等真实协议分派，`internal/discovery` 是
mDNS/SSDP/ONVIF/ARP/端口探测五引擎，`/api/v1/discovery/scan`、`/hubs`、
`/actions` 路由与 SKILL 部署文档都在，并有 `-race` 测试。换句话说：决赛演示的
是产品化的第一块、也是最稳的一块；协议栈是任何人可以继续接 UI 的开源底座。
Q&A 后我们可以现场用 curl 演示 discovery/health，或打开仓库代码。

**Q4（隐私与安全）：配对令牌、电脑指标、网络诊断会不会上传到你们的服务器？你们有没有云端？**

A：NetSight MR 不运营任何云服务、没有账号体系、没有广告或数据分析 SDK，
`PRIVACY.md` 是中英双语完整隐私政策。数据路径只有三段：头显 ↔ 你自己的电脑
（环回隧道/SSH/LAN）、桥在本机采样、网络诊断直连 PICO 官方端点。配对令牌存
Android EncryptedSharedPreferences（AES256-GCM），`allowBackup=false`；
桥状态目录 `0700`、凭据文件 `0600`，Windows 用限定当前账户的 DACL；
v0.3 桥默认只监听 `127.0.0.1:9477`，业务 API 除 health/pair 外全部 Bearer，
新面板会话默认只有 `host:read` 只读 scope；`network_security_config.xml`
全局禁明文、仅放行环回；解除配对先调 revoke 撤销会话再清本地。网络诊断不记录
网络名称、地址和应用流量。我们也如实说明：隐私政策里的运营主体与联系邮箱还是
发布占位项（U6），上架前会填好托管的隐私 URL——这是发布手续，不是数据通道。

**Q5（读数准确性）：CPU/GPU 数字准吗？为什么有时 GPU 是 0、有时「暂无读数」？你们怎么保证不是随便编的？**

A：每个数字都有真实来源和缺测语义。CPU 利用率需要两个采样点算时间差，所以
桥刚启动第一次读取 CPU 可能缺测，下一个周期才有值；多处理器组的 Windows 主机
在某些计数器路径下也会缺测。内存读 OS 的总量/可用量，界面用 GiB 并保留伴侣
给的一位小数。GPU 只在能读到真实硬件计数器时上报：macOS 用
`ioreg -c IOAccelerator` 解析利用率（450ms 超时、clamp 0–100、保留一位），
Linux 读 `/sys/class/drm/card*/device/gpu_busy_percent`；Windows 路径目前
没有对应计数器，所以 Windows 伴侣的 GPU 列显示「暂无读数」——仓内
`windows-samples-decimal.webp` 就是三次真实 Windows 采样（CPU 7.4/4.8/4.6%、
内存 59.4%）配 GPU「暂无读数」的回放。真机条带里那张 GPU 0% 是某台 Mac
GPU 真实空闲读到 0，与「缺测」是两回事：系统上报 0 就显示 0，读不到才显示
暂无。代码注释和 `metrics_truth_test.go` 明确禁止 `cpu*0.55` 这类伪造；
T15 还把 `Available=false` 时写 0/100 的旧行为改成省略/null。评委可以拿
活动监视器/任务管理器同屏对照。

**Q6（现场故障）：3 分钟路演如果头显没反应、投屏断了、网络挂了，你具体怎么办？**

A：本套件 §3.4 有 23 行故障决策表，原则是 10 秒内切换、不在台上调试。
设备层：黑屏先唤醒/重戴，无响应长按电源重启，场控同时保持 Slide 1 讲解；
`adb` 看到 transport offline（我们备稿时就实测到 `127.0.0.1:15555` offline）
就换 USB 直连或重连无线 ADB，上台只插 USB 让 transport 唯一。链路层：
投屏断了 60 秒内切 PICO 原生投屏/scrcpy，再不行场控 Mac 上的 **Web 同构面板**
全屏直播——它连同一个桥、跑同一套界面，指标/历史/断线节拍都能继续，这是
NetSight 独有的兜底。网络层：主演示走 USB 环回，不依赖会场 Wi-Fi；网络诊断
失败有分段错误文案，可换手机热点或切彩排真机结果图。内容层：App 闪退重开即
恢复配对；断线演练本身就是产品功能，即使隧道操作失误，面板的中断卡和重试
也是真实演示。最后还有彩排录制的 3 分钟真机视频和 15 张已核对图片的离线包。
任何兜底都不把渲染帧说成实拍。

**Q7（与官方功能关系）：PICO 互联已经能把电脑桌面串到头显里，你这个小窗和官方串流是不是重复？会不会被官方功能替代？**

A：两者是互补的不同层。PICO 互联/虚拟屏是把电脑桌面**编码视频流**投到头显
（官方无线码率最高数百 Mbps、有线更高，适合看屏幕、操作桌面，依赖编码器与
带宽，第三屏等已知缺陷也在我们套件的设备台账里）。NetSight 是**结构化只读
遥测**：每 5 秒一次几十字节的 JSON，一个常驻 940×620 dp 的轻量空间面板，
不占视频编码、不需要桌面会话、可以在共享空间里一直挂着看编译/渲染/训练状态；
它还能把同一协议扩展到局域网设备（桥的适配器）。有意思的是，NetSight 的
头显网络诊断把 PICO 国区商店和 **PICO 互联下载服务的 1 MiB 样本**作为探测
端点，等于给官方串流链路做了一个网络质量体检。我们不与官方串流竞争，而是
补「机器状态的空间仪表」这一层；而且桥和面板 MIT 开源，用户也可以把它和
PICO 互联同时开着。

**Q8（创新性）：系统监控是成熟品类，你的创新点用一句话和三个证据说清楚。**

A：一句话：**把「你自己电脑的实时状态」变成 PICO 共享空间里一个诚实、
可自愈、可被 Agent 一键部署的开源空间仪表。** 三个证据：① 空间原生与设备
独有——Spatial Compose 6.3.4 空间窗 + 系统空间输入 + R1001/16KB 契约，
以及 Wi-Fi 7 MLO 逐链与 PICO 端点的头显网络诊断，这是手机监控 App 没有的
平台面；② 数据诚实与韧性工程——真实 OS 计数器、缺测命名、5s/10s 轮询、
断线保留、401/403 分流、配对安全生命周期，并有 73+62+11 包测试与五道门禁
锁定；③ 生态与 Agent 可复现——MIT 三端、Go Adapter 插件协议栈、
`skills/netsight/SKILL.md` 让 Claude Code/Codex 一条命令完成部署，
`spacepro netdeck` 与本套件设备验收流水线互通。创新评分对应的是这组
「空间原生 + 诚实数据契约 + 开源/Agent 生态」，不是某个单点特效。

**Q9（完成度与上架）：测试数字很多，但应用真的在 Space Pro 上跑过吗？商店素材和视频齐了吗？现在到底完成到哪一步？**

A：我把已完成和待完成分开说。已完成且本机复跑过（2026-12-04 集成分支
A–E 合并后基线）：Go `vet` 干净、`-race` 11 包全过；Android 73/73 单测、
lint 无 error、debug 与 unsigned release APK 构建成功；Web 62/62、tsc 0 错；
五道 Python 门禁与 20 个脚本单测全绿；商店 4 张合成素材（宽海报/方海报/
图标/视频封面）由仓内 OCR 干净的当前面板真实画面与 R1001 图标重建，
SHA 台账齐全，`vibelab_check` PASS 20；R1001 六层图标契约无缺口；
中英双语键表 parity；PRIVACY 双语；今天凌晨我还实测了桥的真实读数链路。
待完成且我们不掩饰：T06 真机走查（配对中文、三指标/GPU 缺测、12 采样、
设置两态、Y/B 返回、凝视 hover、头显↔电脑直连）、T32 帧率/热稳/45 分钟
soak、T33 的 3–7 张 2560×1440 真机详情图与 ≤3 分钟视频——`asset_audit`
里这 3 个槽位是 `pending-t33`，`vibelab_check` 剩余 3 个 FAIL 就是它们；
正式签名 keystore、运营主体/隐私 URL 是发布手续 U5/U6。决赛路演前我们会
按本套件 §3.2 清单在设备窗口彩排并录 Tier B 视频；今天这份套件的兜底设计
保证即使设备窗口紧张，现场也有 Web 直播与真实帧包。

**Q10（开源生态与 IP 合规）：比赛强调生态，你的开源生态具体是什么？另外这类 XR 作品常借用未来都市战术 HUD 的视觉语言，你们有没有知识产权风险？**

A：生态有三层。第一层是仓库本身：MIT、中英 README/隐私、CI（Go -race 与
四平台交叉编译、Web 测试、Android 测试/lint/双 APK/16KB/图标闸门、
Zero-Leak 与第三方词表扫描），任何人可 clone 后按 README 或 SKILL 复现。
第二层是协议与工具的可扩展：Go 桥的 `Adapter` 接口 + Registry 让新增设备
协议只需实现接口注册；`docs/PROTOCOL.md` 是版本化契约（scope、ticket、
revoke、403 错误体）；`skills/netsight/SKILL.md` 把部署变成 AI Agent 可
执行的 runbook，与 `pico-space-pro-kit` 的 `spacepro netdeck` 命令和
设备验收 CLI 互通；同一作者的六个以上原创 PICO 空间应用共享这套设备验收、
截图与门禁工程底座。第三层是用户生态：Windows/macOS/Linux 都能跑桥，
Web 面板无需安装，开发者可以把它当作「头显 ↔ 局域网设备」的参考实现。
IP 合规上我们主动做了收敛：当前产品名 NetSight MR 与原创准星菱形图标
（青/琥珀扫描环 + 四角取景框）全部自有；v0.2 旧战术 HUD 中曾使用的
第三方派生风格命名与烤字媒体已按改名映射处理，旧媒体逐帧打码、弃用素材
不入库不引用，CI 有 `ip_word_audit.py` 第三方词表扫描（产品树 0 命中）；
本路演套件与 deck 全文不出现任何第三方作品专有名称，也不暗示与任何影视/
游戏/厂商存在关联。

---

## 5. 评分项 → 本套件证据与节拍映射

| 评分项（权重） | 技术/生态线的主打证据 | 脚本/幻灯片落点 | 现场可验证动作 |
| --- | --- | --- | --- |
| 创新（25） | Space Pro 空间常驻只读仪表 + Spatial Compose 6.3.4 空间窗；Wi-Fi 7 MLO/默认网络/PICO 端点的头显网络诊断；诚实数据契约（缺测命名、401/403 分流）；MIT 三端 + Adapter 协议栈 + AI Agent 一键部署技能 | 0:03–0:10 主张；0:30–0:50 架构；2:22–2:38 网络诊断；2:44–2:50 生态；Slide 1/2/3/6 | 冷启动恢复配对；负载看 CPU；网络诊断出 MLO；展示 SKILL/仓库 |
| 视觉（15） | 浅色森林绿/鼠尾草 Cloud Crystal 面板令牌、tabular 数字、分段细轨道、≥56dp 命中；原创 R1001 三层图标过官方契约（留白 20.7%）；2560×1440 宽海报/方海报/视频封面由 OCR 干净真实面板画面合成且 OCR 双检 0 命中；15 张仓内画面/夹具帧台账 | 0:00 Slide 1 海报；1:02–1:22 三指标；1:36 真实历史帧；2:38 EN；Slide 1/4/8 | 大屏看海报与真机面板质感；`08-icon-1024.jpg`；头显内浅色面板 |
| 交互（15） | 共享空间 Planar 窗 + 系统注视/捏合/手柄射线；Y/B 经 OnBackInvoked 逐级返回；单一 PanelController 状态驱动 Home/History/Settings/Network 多页；字段级配对校验与 `liveRegion=Assertive` 错误；中英即时切换；减少透明度/高对比/强制颜色无障碍；卡内重试 | 0:52–1:02 恢复；1:46–2:02 历史点按；2:06–2:18 中断卡重试；2:22–2:42 诊断/语言；Slide 3/5 | 手柄/凝视点「最近采样」「开始检测」「English」；断线卡点重试 |
| 功能（25） | v0.3.2 主线全交付：配对恢复/环回自动配对/六位码、三指标 5s 轮询、12 采样历史、断线保留与自愈、401/403 分流、解除配对 revoke、头显网络诊断（DNS/HTTPS/1MiB/MLO）、双语、设置两态；桥另有五引擎发现与 12+ 协议适配器；错误分级不崩 | 0:50–2:42 全部真机节拍；Slide 2/3/4 | 现场全链路；负载；断隧道；跑诊断；Q&A 跑 `/api/v1/host` |
| 完成度（10） | Go -race 11 包、Android 73/73（13 类）+lint 0 error、Web 62/62+tsc；五道 Python 门禁 + 20 脚本单测；asset 4 READY/3 PENDING 台账；vibelab PASS 20/FAIL 3（仅 T33 真机素材）；APK arm64/16KB/R1001；双语隐私与 MIT；备稿日实测桥读数链路；诚实列出真机 soak/T33/U5/U6 | 2:50–2:56 证据段；Slide 7；Q9 | 展示 `evidence-netsight-tests.png`；30 秒跑 asset_audit/health；Q&A 打开仓库 |
| 路演（10） | 本套件：逐秒脚本+提词手卡（§1）、8 页大纲与配图路径（§2）、真机步骤与 23 项兜底决策表（§3）、10 个技术向刁钻 Q&A（§4）、评分映射（本节）、物料索引（§6）、彩排签字表（§7）；独有 Web 同构直播兜底 | 全程；彩排 3 遍计时；三级+W 兜底 | 按 §3.2 完成 T-1/T-30 清单 |
| 准入门槛（30 分钟无崩溃/卡死/数据丢失） | 单元/竞态/夹具测试与状态机韧性（断线/403/缺测/网络分段错误）；真机 30 分钟 soak 协议（`spacepro xr soak-test`，0 崩溃/0 ANR、PSS/热/fd 判据，归 T32） | 2:06–2:18 断线自愈；收尾诚实声明；Q6/Q9 | 赛前至少跑一轮核心流程 + soak 并归档 |

---

## 6. 配图与物料路径总索引（均已核对存在，2026-12-05）

**本套件已复制的路演资产（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/netsight/`）**

| 文件 | 规格/内容 | 原始来源（`$NS` 下） | 性质 |
| --- | --- | --- | --- |
| `01-connect-screen-headset.webp` | 1400×924，连接电脑首屏（主 CTA「连接此电脑」、使用配对码、连接设置、English） | `docs/media/paired-computer-headset.webp` | 脱敏当前面板真实画面 |
| `02-system-status-strip.webp` | 1404×347，系统状态条：处理器 43% / 内存 62% / 图形处理器 0% + 分段轨道 | `docs/media/host-metrics-headset.webp` | 脱敏当前面板真实画面 |
| `03-recent-samples-decimal.webp` | 348×440，Windows 伴侣三次采样回放（7.4/4.8/4.6%、59.4%、GPU 暂无读数） | `docs/media/windows-samples-decimal.webp` | 脱敏真实回放画面 |
| `04-recent-samples-strip.webp` | 1330×388，最近采样宽条带 | `docs/media/windows-recent-samples.webp` | 脱敏真实画面 |
| `05-store-landscape-2560x1440.jpg` | 2560×1440 宽海报（标题+双面板合成+三胶囊+MIT 行） | `android/assets/store/landscape-2560x1440.jpg` | 真实画面+R1001 图标合成（T28） |
| `06-store-square-1024.jpg` | 1024×1024 方海报 | `android/assets/store/square-poster-1024x1024.jpg` | 合成素材 |
| `07-video-cover-2560x1440.jpg` | 2560×1440 视频封面候选 | `android/assets/store/video-cover-2560x1440.jpg` | 合成素材（T33 可换视频首帧） |
| `08-icon-1024.jpg` | 1024×1024 商店图标（R1001 扁平 artwork 转 JPG） | `android/assets/store/icon-1024.jpg` | 原创图标 |
| `09-fixture-home.png` | 1880×1784，Home 三指标全帧（夹具 `Fixture Office PC` 7.4/59.4/12） | `docs/iterate/shots/panel-home-zh-940.png` | 生产 Web 构建夹具渲染，非真机 |
| `10-fixture-history.png` | 1880×2024，最近采样表夹具帧 | `docs/iterate/shots/panel-history-zh-940.png` | 夹具渲染 |
| `11-fixture-offline.png` | 1880×1704，连接中断 alert 卡 + 重试 | `docs/iterate/shots/panel-offline-zh-940.png` | 夹具渲染 |
| `12-fixture-scope-mismatch.png` | 1880×1784，403 版本/权限不匹配卡 | `docs/iterate/shots/panel-scope-mismatch-zh-940.png` | 夹具渲染 |
| `13-fixture-help-tunnels.png` | 720×2102，「如何连接」三条隧道命令 | `docs/iterate/shots/panel-help-zh-360.png` | 夹具渲染 |
| `14-fixture-settings.png` | 1880×1864，设置页（地址脱敏/玻璃开关/解除配对） | `docs/iterate/shots/panel-settings-zh-940.png` | 夹具渲染 |
| `15-icon-512.png` | 512×512 透明/扁平品牌 mark | `web/public/icons/app-512.png` | 原创图标 |

**赛前生成（本目录下，当前不存在，清单见 §3.2）**：`16-real-network-diagnostic-result.jpg`（真机网络诊断结果）、
`rehearsal-netsight-3min.mp4`（真机彩排视频 + 60s 精华）、`repo-qr-netsight.png`
（编码仓库 URL）、`evidence-netsight-tests.png`（测试/门禁/HEAD 证据）、
`fallback/`（离线物料包）。

**文档与工程证据（`$NS` = `/Users/ln/Developer/Personal/_wt/netsight/integrate`）**

- 产品事实：`$NS/README.md`、`$NS/docs/CONTEST_SUBMISSION_KIT.md`（§3 分镜/§2 评分对齐）、
  `$NS/docs/PROTOCOL.md`（协议 SPEC）、`$NS/docs/release-notes-v0.3.2.zh.md`、
  `$NS/docs/release-v0.3.2-checklist.md`
- 商店/隐私/素材：`$NS/docs/STORE_SUBMISSION_PACK.md`、`$NS/docs/STORE_ASSETS_MANIFEST.md`、
  `$NS/PRIVACY.md`、`$NS/docs/APP_ICON.md`、`$NS/LICENSE`
- 部署/排障技能：`$NS/skills/netsight/SKILL.md`（一键脚本 + 故障表）
- 关键代码：`$NS/android/app/src/main/AndroidManifest.xml`、
  `$NS/android/app/src/main/kotlin/dev/netsight/mr/ui/ComputerPanel.kt`、
  `ui/HeadsetNetworkPanel.kt`、`network/HeadsetNetworkCheck.kt`、`network/WifiMloReadings.kt`、
  `network/HostMonitor.kt`、`network/SecureBridgeTokenStore.kt`、
  `$NS/bridge/internal/telemetry/telemetry.go`、`bridge/internal/adapters/adapter.go`、
  `bridge/internal/server/`（路由）、`$NS/web/src/ComputerPanel.tsx`、`web/src/bridge/host.ts`
- 门禁/CI：`$NS/Makefile`、`$NS/.github/scripts/`（zero_leak_audit / ip_word_audit /
  entry_guard / i18n_check / asset_audit 及单测）、`$NS/android/vibelab.yaml`
- 设备侧工具（本套件仓）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/bin/spacepro`
  （`netdeck`、`xr capture-shot/capture-video/soak-test`、`doctor`、`offline sideload`）、
  `docs/DEVICE_ACCEPTANCE_SPEC.md`（八步验收与队列）、`docs/CAPABILITY_MAP.md`（Space Pro 能力证据）

---

## 7. 彩排签字表（建议场控逐项打勾并记录时间）

- [ ] §1 全脚本计时 3 遍：第 1 遍 ____:____，第 2 遍 ____:____，第 3 遍 ____:____（目标 2:55–2:59）。
- [ ] 8 页 deck 在会场大屏比例下无溢出、最小字号可读、`assets/netsight/` 配图路径全部可打开；
  夹具帧均带「非真机截图」口径。
- [ ] 三级 + W 兜底各演练一次：A 真机全流程；B 彩排视频可全屏播放；C 离线图片/deck
  可在无网络 Mac 打开；W Web 面板连桥完成指标/历史/断线三拍。
- [ ] 23 项故障决策表至少演练 5 项：`adb` offline 换 USB、通道缺失卡、断线移除/恢复 reverse、
  网络诊断失败切热点/结果图、投屏断切 Web 面板。
- [ ] 预置数据核对：配对已恢复、Home 三指标真实跳动、最近采样 ≥12 行、GPU 缺测态符合
  演示机实际（Mac 有 GPU 值 / Windows 显「暂无读数」）、语言中文、窗口构图投屏可见。
- [ ] 三个现场 cue 彩排成功：冷启动 `am start` 恢复 Home；负载脚本使 CPU 可见上行；
  `adb reverse` 移除/恢复后中断卡与自愈符合预期（若不稳，正式场改用离线帧）。
- [ ] 网络诊断在会场网络与手机热点各跑通一次；真机结果图 `16-...jpg` 已拍摄、脱敏、OCR 双检。
- [ ] 设备：电量 ≥80%/接电、手柄电量、USB 线与转接头、大屏输入源、U 盘备份、
  `adb devices` transport 唯一（上台断开无线 ADB）。
- [ ] 证据命令输出截图与 HEAD `66213309209f1e58742a0b166273217a9ee7138d` 一致；
  二维码可扫码打开仓库；`evidence-netsight-tests.png` 已生成。
- [ ] 合规自查：deck/手卡/视频无第三方 IP 名称与旧品牌烤字；无「真机截图已齐/soak 已完成/
  旧 HUD 是当前入口」类不实表述；T33 待拍项在材料中保持 pending 口径。
- [ ] 真机核心流程 + 30 分钟 soak 至少一轮完成，报告按 `docs/DEVICE_ACCEPTANCE_SPEC.md`
  归档到 `docs/device-evidence/netsight-mr/`（由机主/授权操作者执行）。

*本套件由技术与生态叙事线生成，事实全部来自 netsight-mr 集成分支已交付代码、测试、
文档与素材，并经 2026-12-05 本机桥接读数链路实测核对；与产品功能线故事板互为补充。*
