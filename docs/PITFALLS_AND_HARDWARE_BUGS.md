# PICO Space Pro 实战缺陷库与硬件/系统/SDK 避坑全集 (Field Defects & Pitfalls Registry)

> **适用设备与基线（2026-12-15 更新）**：零售量产锁机版 **PICO Space Pro**（机型 `B3110` / 代号 `swan` / Qualcomm `SM8850P` / 16 GB LPDDR5X / Android 16 SDK 36 / Linux `6.12.58` / PICO OS `6.3.0`–`6.3.1`，并覆盖 `6.4.0` 公测关键变化）配合 macOS / Linux / Windows 开发机与 AI Coding Agent。机器可读结构化索引见 [`docs/pitfalls/registry.yaml`](pitfalls/registry.yaml)（`PIT-001`–`PIT-040`）。  
> **安全与脱敏声明**：本文全部命令、配置与日志均已脱敏，不含真实 Token、私钥、`tailcat.addr`、设备序列号、个人局域网 IP（统一使用 `<headset-ip>` / `<serial>` 占位符）或任何非公开内部信息。来源统一标注 `[官方]`、`[社区]` 与 `[真机实测]`。

---

## 快速排障总览（症状 -> 根因 -> 一键修复）

| 序号 | 典型症状 | 根因定位 | 立即可用修复 |
| :---: | :--- | :--- | :--- |
| **1** | 每次重连 PICO Connect，Mac 外接 USB 麦克风被静默静音且默认输入跳回 `PICO 虚拟麦克风` | `PICO Connect TMP/settings.json` 中 `audio.mic=false` 时仍残留 `changeDefaultMic=true`，`ps_server` 重连时强制写入 CoreAudio `mute=1` 并抢占默认输入 | 关掉「自动切换默认麦克风」+ 安装零轮询事件驱动守护 `spacepro mac audio-guard install` |
| **2** | 拔掉 USB-C 线后，所有局域网/无线 `adb reverse` 端口（`:3333`/`:18660`/`:19514`/`:9477`/`:9488`/`:9499`）瞬间全部失效 | 对 USB 串口执行 `adb -s <serial> reverse` 覆盖了无线 TCP `adbd` 反向监听，将其改写为 `UsbFfs` 传输层 | **禁止**在 USB 通道上重复绑定 `reverse`；只绑定无线 TCP `127.0.0.1:15555`，或改用支持 `tcpip-forward` 的 `spacepro-sshd` `ssh -R` |
| **3** | macOS 上 Electron / IDE / 沙盒终端直连 `<headset-ip>` 报 `No route to host`，且系统设置「本地网络」里根本看不到该 App | 未签名或缺少 `NSLocalNetworkUsageDescription` 的进程被 macOS Local Network 隐私墙静默拦截 | 改走互信 WireGuard P2P `tailcat` 回环映射 `127.0.0.1:{15555,12222,13342}`（局域网实测 UDP 直连 `~6.96 ms`） |
| **4** | `tailcat`、`spacepro-sshd`、Termux 后台服务跑几分钟就无故被杀（`SIGKILL`） | Android 16 `ActivityManager` Phantom Process Killer 默认上限仅 `32` 个子进程 | 执行 `spacepro system phantom-fix --confirm` 将 `max_phantom_processes` 设为 `2147483647` |
| **5** | 脚本/Agent 执行 `ssh spacepro` 卡死在身份认证或弹窗等待 | `~/.ssh/config` 全局 1Password `IdentityAgent` 接管了非交互式 SSH | 在 `~/.ssh/config.d/spacepro.conf` 为 `spacepro` 显式配置 `IdentityAgent none` + `UseKeychain yes` |
| **6** | 无线串流 / 4K 投屏每隔约 60 秒规律卡顿，或速率跌到 `137–258 Mbps` | 路由器双频合一降级至 2.4 GHz、DFS 雷达退避，或 macOS `AWDL` 周期跳频至 5 GHz 信道 `149` 扫描 | 锁定独立 5/6 GHz 非 DFS SSID；路由器对齐信道 `149`（区域允许时）或串流期间暂停 AWDL |
| **7** | 在 Space Pro 上跑 `sherpa-onnx` 离线语音直接闪退 `SIGILL`（Signal 4） | Snapdragon 8 Elite (`SM8850P`) + Android 16 触发旧版 ONNX Runtime (`<=1.23.2`) SME1/SME2 非法指令探测 Bug（`k2-fsa/sherpa-onnx#3490`） | 升级至 **ONNX Runtime `>=1.24.4`** / `sherpa-onnx-static-link-onnxruntime-2.0.3.aar`（`v2.0.3` 静态链接、16 KB 对齐） |
| **8** | APK 侧载/商店审核报错 `ELF alignment` 或翻译模块离线无响应 | Android 16 强制 16 KB ELF 对齐（`0x4000`）+ 国行量产固件无 GMS（Google ML Kit Translate 离线失效） | `abiFilters = ["arm64-v8a"]` + `useLegacyPackaging = false` + `spacepro system preflight`；改用 GMS-free 离线栈（`HY-MT1.5-1.8B` + `sherpa-onnx`） |
| **9** | MS2130 USB-C 采集卡黑屏或跌成 USB 2.0 MJPEG 高延迟 | 未关 PS5 HDCP、供电/插拔顺序错误，或平价 MS2130 采集棒 USB-C SuperSpeed 差分线单面连通 | 关 HDCP；先供 PD 电再接 HDMI 后插计算盒；若退化为 `480M` 拔下 **将 USB-C 插头旋转 180° 重插** |
| **10** | 改了 WebSpatial `app.webmanifest` 窗口尺寸或 `baseplate_visibility` 却完全不生效 | `SpaceWebAppRuntime` (`com.picoxr.webapp.runtime`) 对同源 Manifest 做了激进缓存 | 强制停止 `com.picoxr.webapp.runtime` 进程后重新 `pico-cli url launch`，并在 `chrome://inspect` 中调试 `com.picoxr.webapp.*` 目标 |
| **11** | Spatial Compose 真机内嵌 Android `WebView` 整块空白（DOM 已加载但 0 FPS），或 Cloud Crystal 窗顶多出一条黑色旧版 Android 标题栏裁切 UI | PICO OS 6 `SpatialLaunchActivity` 将宿主 `DecorView` 保持在 `View.INVISIBLE` 导致 Chromium `AwContents` 进入 `visibilityState="hidden"`；未声明 `NoTitleBar` 主题会绘制默认黑色 `ActionBar` | 使用 `SpatialVisibleWebView` 子类覆写 `View.VISIBLE` + `LAYER_TYPE_HARDWARE` + `onResume()`；在 `AndroidManifest.xml` 为 `<application>` 和 `LaunchActivity` 配 `Theme.Translucent.NoTitleBar.Fullscreen` 与 `hardwareAccelerated="true"` |
| **12** | 头显整机重启后无线调试端口归零，`/data/local/tmp` 里的 `spacepro-sshd`/`tailcat` 进程都不在，`spacepro wireless status` 连不上 | 零售锁机固件无 boot 自启：`setprop persist.adb.tcp.port` 被 SELinux 拒绝，`5555` 重启归零；二进制与主机密钥仍在 `/data/local/tmp`，但没有服务管理器拉起 | 插 USB 约 3 秒重跑 `make wireless-bootstrap`（或 `spacepro wireless up --confirm`）；或走 Layer 2 无线调试 Intent 免线恢复；再用 `spacepro wireless doctor` 验收。详见 [§2.6](#pit-reboot-tmp-services) |
| **13** | `spacepro mac keepawake install` 显示已安装/在跑，但日志每个 tick 永远 `state=offline`、从不持有 caffeinate；最小 PATH 下 `--once --dry-run` 判 offline，双 transport 下裸 adb 报 more than one device；固化 USB serial 后拔线则长驻轮询持续找不到设备 | 旧版 plist 不写 `EnvironmentVariables`（launchd 最小 PATH 找不到裸 `adb`，Go 客户端无标准路径回退）；ProgramArguments 不透传 `--device`、plist 无 `ADB_SERIAL`，USB+多网络 transport 时裸 `adb shell` 多设备冲突；长驻 client 启动时一次性固化 serial，USB 消失后不重解析 | 集成分支已落地修复：重新 `spacepro mac keepawake install --dry-run --json` 核对 PATH/`ADB_SERIAL`/`--device` 固化与 USB 拔线告警，再 `install --confirm`；adb 解析回退 `/opt/homebrew/bin/adb`、`/usr/local/bin/adb`，运行期按回环桥→Wi-Fi→USB 故障转移。详见 [§2.7](#pit-usb-pin-wear-guard) 与 [`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md) 第五节；佩戴+拔线真机闭环待验 |
| **14** | 执行 `vm run-microdroid --protected` 拉起受保护 Microdroid 数秒后，头显直接看门狗复位重启（`ro.boot.bootreason=autoboot,charger`） | 量产锁机固件的 Gunyah 受保护虚拟机实验触发看门狗；Microdroid Debug policy 关闭 log/ramdump/adb | 零售机勿常驻 Microdroid 容器；重启后采集 `/sys/fs/pstore`、`dumpsys dropbox`、`logcat -b crash` 与 tombstone；无 root Linux 改用 `/data/local/tmp` 静态 Go 二进制。详见 [§3.7](#pit-microdroid-watchdog) 与 [`BUILTIN_TOOLS_AND_ARCHITECTURE.md` §4](BUILTIN_TOOLS_AND_ARCHITECTURE.md) |
| **15** | 头显投屏返回 HTTP 200、业务码 0，但 OBS/接收端只有静帧或 FLV 中途断流；媒体路径随后 404、收到的视频包数为零 | 投屏会话未在头显 `/cast` 页完成当次确认或源已结束；PDC 与 PICO Connect 争抢 `ps_server`；OBS 被 macOS 本地网络隐私拦截；`flv-start` 成功只代表业务码 | `spacepro cast flv-check --idle-url <flv-url> --json` 验首个完整编码视频包；录样片后 `spacepro cast sample-check --sample rec.flv --require-audio --json` 验画面变化/时间戳/音频连续性；重建头显投屏会话、退出 PDC、查 OBS 局域网权限。详见 [§3.8](#pit-flv-stream-drop) |

---

## 一、PICO Connect / `ps_server` 软硬件缺陷报告与音频避坑

### 1.1 官方级缺陷报告：`ps_server` 在麦克风关闭时仍硬件静音外部 USB 麦克风并劫持默认输入

#### 故障现象（已真机 + macOS CoreAudio 复现）
在 macOS 上使用 PICO Connect 串流桌面时，即便用户已在 PICO Connect 设置中明确**关闭头显麦克风**（`"mic": false`），只要头显发生一次 USB 重插、无线重连、休眠唤醒或 `ps_server` 会话重建，macOS 音频子系统会立刻发生两项破坏性副作用：
1. **默认输入设备被强行劫持**：CoreAudio 全局属性 `kAudioHardwarePropertyDefaultInputDevice` 被 `ps_server` 强行切回 **`PICO 虚拟麦克风`（PICO Virtual Microphone）**；
2. **外部 USB 麦克风被底层硬件静音**：用户正在使用的桌面外接 USB 麦克风（例如 **BOYA CastMic S60** 等独立 USB 麦）的 CoreAudio 输入通道静音属性 **`kAudioDevicePropertyMute` 被写入 `1`（硬件静音）**，导致飞书/Zoom 会议、语音转写与桌面录音瞬间无声，甚至用户手动把系统默认输入切回 USB 麦后仍然没有声音（直到重新插拔或取消底层静音）！

#### 根因定位（配置文件实证）
检查 macOS 配置文件 `~/Library/Application Support/PICO Connect TMP/settings.json`，其 `audio` 对象在关闭麦克风后呈现如下状态：

```json
{
  "audio": {
    "mic": false,
    "volume": 80,
    "output": "hmd",
    "latency": 30,
    "changeDefaultMic": true,
    "micDenoise": true,
    "desktopSpatialAudioEnabled": true
  }
}
```

- 关闭「启用头显麦克风」只把 `audio.mic` 置为 `false`，但**未联动关闭** `audio.changeDefaultMic`（依然保留为 `true`）；
- `ps_server` 在会话重连回调中仅判断 `changeDefaultMic == true`，直接执行默认输入切换与原输入设备静音，造成「明明关了 PICO 麦，外部专业 USB 麦却反复被静音+抢走焦点」的严重干扰。

#### 向 PICO 工程团队提交的正式修复建议（Official Fix Request）
> **Component**: PICO Connect macOS (`ps_server`) Audio Router  
> **Repro**: Set `audio.mic = false` in PICO Connect with an external USB microphone (e.g., BOYA CastMic S60) set as macOS Default Input. Reconnect Space Pro via USB or Wi-Fi.  
> **Actual**: `ps_server` honors stale `audio.changeDefaultMic = true`, flips macOS `kAudioHardwarePropertyDefaultInputDevice` to `PICO 虚拟麦克风`, and writes `kAudioDevicePropertyMute = 1` on the user's external USB input device.  
> **Expected / Suggested Fix**:
> 1. Gate default-input switching strictly behind `audio.mic == true && audio.changeDefaultMic == true` (when `audio.mic == false`, treat `changeDefaultMic` as inactive and do not touch CoreAudio input routing);
> 2. **Never** mutate `kAudioDevicePropertyMute` on unrelated third-party CoreAudio input devices when switching default input;
> 3. When the user turns off PICO mic in UI, automatically uncheck/disable "自动切换默认麦克风" (`changeDefaultMic: false`).

#### 立即可用的双重缓解方案
1. **修改 PICO Connect 设置**：在 PICO Connect 界面关闭「自动切换默认麦克风」，或在退出 PICO Connect 后将 `~/Library/Application Support/PICO Connect TMP/settings.json` 中的 `"changeDefaultMic"` 改为 `false`（注意软件更新或重置设置时可能还原，建议叠加第 2 步兜底）。
2. **安装零轮询 CoreAudio 事件驱动守护进程（`spacepro mac audio-guard`）**：
   - `spacepro mac audio-guard` 内置原生 Swift CoreAudio 监听守护进程（用户级 `LaunchAgent`），通过注册 **`AudioObjectAddPropertyListenerBlock`** 监听 `kAudioHardwarePropertyDefaultInputDevice` 与目标 USB 麦的 `kAudioDevicePropertyMute` 事件。
   - 检测到默认输入切换或目标麦克风被静音后，守护程序尝试选回目标设备并解除静音。2026-12-03 的一次受控测试中，BOYA CastMic S60 恢复为默认输入，回读为 `mute=0`，Mac 本地录音采样峰值为 `0.013605`。会议收音和恢复时延应分别在收听端与多次真实重连中测量。

```bash
# 1. 只读审计 PICO Connect settings.json (changeDefaultMic) 与当前 CoreAudio 默认输入/静音状态
#    对应 MCP 工具：spacepro_mac_audio_guard_audit
spacepro mac audio-guard audit --prefer-mic "BOYA"

# 2. 一步自动修正 settings.json (changeDefaultMic=false) 并安装零轮询用户级 LaunchAgent
#    对应 MCP 工具：spacepro_mac_audio_guard_install
spacepro mac audio-guard install --prefer-mic "BOYA" --fix-pico-settings --confirm

# 3. 检查守护状态与恢复日志（MCP：spacepro_mac_audio_guard_status）
spacepro mac audio-guard status
```

---

### 1.2 社区高频音频陷阱（PICO Connect 麦延迟累积 / AirPods HFP 单声道塌陷 / `scrcpy` 劫持）

1. **PICO Connect 麦克风延迟持续累积（`r/PicoXR` 高频报告 & `fz6m` 100 ms Audio Sink 根因）**
   - **症状**：在 VRChat / SteamVR 串流中切换世界或加载过场后，头显麦克风回传延迟从几十毫秒逐步累积至 **1–5 秒**。
   - **根因**：社区逆向定位到 `fz6m` 100 ms 音频 Sink 缓冲排空机制缺陷——当应用在场景切换期间释放并重新打开 `PicoStreamingMicrophone` 采集流时，底层未及时冲刷旧缓冲队列导致延迟阶梯式叠加。
   - **开源缓解与绕过手段**：
     - 直接使用社区验证工具 **[`Kill11/PicoStreamingMicrophoneKeeper`](https://github.com/Kill11/PicoStreamingMicrophoneKeeper)** 持续保活采集通道，阻止 `PicoStreamingMicrophone` 在过场时进入 idle 并重开；
     - 出现累积后在宿主侧重启 PICO Connect 音频通道或重新连接会话即可立即清零缓冲；
     - 在桌面办公场景下，优先直接用独立 USB 麦克风 + `spacepro mac audio-guard`，完全避开 `PicoStreamingMicrophone`。
   - **延伸（Windows 桌面 HDR 发灰/过曝修复）**：Windows 端使用 PICO Connect 串流开启 HDR 的桌面显示器若出现色调映射发灰或严重过曝，可配合开源补丁 **[`wliked69/PICO-Desktop-HDR-Fix`](https://github.com/wliked69/PICO-Desktop-HDR-Fix)** 修正。
2. **AirPods / 蓝牙耳机 HFP 单声道音质塌陷**
   - **症状**：佩戴 AirPods 连接 Mac 或头显时，只要任意 App（会议软件、语音输入、浏览器 WebRTC、HoloVoice 麦克风）打开了蓝牙麦克风，整个耳机立体声瞬间劣化为模糊的 **16 kHz 单声道通话音质（HFP / SCO Profile）**。
   - **根治原则**：在 macOS 始终将**输入设备**锁定为独立 USB 麦或本机麦（借助 `spacepro mac audio-guard`），让蓝牙耳机仅作 **A2DP 纯输出**；在头显侧跑语音/字幕 App 时使用头显自带阵列麦（`AudioSource.UNPROCESSED` / `CAMCORDER`）或 USB-C 声卡麦，勿使用蓝牙耳麦输入。
3. **`scrcpy` 缺失 `--no-audio` 劫持 `STREAM_MUSIC` 导致头显无声**
   - **症状**：用 `scrcpy` 抓取头显画面后拔线或退出，头显外放扬声器完全没声音，音量条正常却静音。
   - **根因**：默认开启音频转发的 `scrcpy` 会将头显 `STREAM_MUSIC` 路由切到 `remote_submix` 且异常断开时未释放。
   - **硬性铁律**：**永远不要运行不带 `--no-audio` 的 `scrcpy`**！统一用 `spacepro cast camera`（硬编码 `--no-audio`）。若已误触发，用 `spacepro system audio-doctor` 或 `adb shell dumpsys audio | grep -A15 "STREAM_MUSIC"` 检查路由与 `Muted` 状态。

---

## 二、有线/无线对等化与 ADB Reverse / 网络核心坑点

### 2.1 `UsbFfs` Reverse 覆盖 Bug（拔掉 USB 线后所有反向隧道瞬间蒸发）

#### 现象与根因
当你的 Mac 同时连着头显的**无线 ADB**（例如 `127.0.0.1:15555`）与 **USB-C 有线 ADB**（`<usb-serial>`）时，如果自动化脚本先在无线端口执行了 `adb -s 127.0.0.1:15555 reverse tcp:3333 tcp:3333`，随后又对 USB 串口执行了一次 `adb -s <usb-serial> reverse tcp:3333 tcp:3333`：
- 头显端 `adbd` 内部维护的是**按远端监听端口为键**的全局反向隧道表；
- 后执行的 USB `reverse` 会把同端口隧道的底层传输句柄从无线 TCP 套接字**静默覆盖为 `UsbFfs`**；
- 表面上一切正常，但**只要你拔掉 USB 线，内核关闭 `UsbFfs` 描述符，头显内所有反向隧道（OpenLark `:3333/:8081`、Persona `:18660/:18662`、Buffin `:19514`、NetSight `:9477`、HoloVoice `:9488`、GazeDrop `:9499`）瞬间全部清空！**

#### 验证与根治方案
1. **检查现有隧道传输类型**：
   ```bash
   adb -s 127.0.0.1:15555 reverse --list
   ```
   正常无线隧道应显示为 `host-<N> tcp:<port> tcp:<port>`；一旦看到 **`UsbFfs`**，说明拔线必断。
2. **铁律一（ADB 路线）**：处于无线工作模式时，**严禁**对 USB `<serial>` 执行 `adb reverse`；只对无线目标 `127.0.0.1:15555` 绑定反向端口（可由 `spacepro wireless up` / `spacepro offline tunnel` 统一托管）。
3. **铁律二（彻底解耦 `adbd`）**：升级部署本仓库支持 **`tcpip-forward` 与 `cancel-tcpip-forward`** 的静态 `spacepro-sshd`（`/data/local/tmp/spacepro-sshd`），直接用标准 **`ssh -R`** 建立反向端口转发：
   ```bash
   # 完全绕开 adbd 与 UsbFfs，支持 USB 任意插拔零中断
   ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 \
     -R 127.0.0.1:3333:127.0.0.1:3333 \
     -R 127.0.0.1:8081:127.0.0.1:8081 \
     -R 127.0.0.1:18660:127.0.0.1:18660 \
     -R 127.0.0.1:18662:127.0.0.1:18662 \
     -R 127.0.0.1:19514:127.0.0.1:19514 \
     -R 127.0.0.1:9477:127.0.0.1:9477 \
     -R 127.0.0.1:9488:127.0.0.1:9488 \
     -R 127.0.0.1:9499:127.0.0.1:9499 \
     spacepro
   ```

---

### 2.2 macOS Local Network 隐私墙静默拦截（`No route to host`）与 `tailcat` 回环架构

#### 现象与根因
在较新 macOS（Sequoia / Tahoe）上，未签名、二次签名或通过 Electron/IDE 子进程启动的工具，只要 `Info.plist` 缺少 `NSLocalNetworkUsageDescription`，尝试连接局域网 RFC 1918 IP（`<headset-ip>`）时会被内核静默拒绝并报 **`No route to host`（`EHOSTUNREACH`）**——而且更坑的是，**该进程甚至不会出现在「系统设置 → 隐私与安全性 → 本地网络」列表里**，用户无处手动勾选放行。

#### 终极解法：互信 `tailcat` WireGuard P2P 回环映射（实测 `~6.96 ms` 局域网直连）
macOS 永远放行 `127.0.0.1` 回环地址。通过在头显端运行纯用户态 WireGuard `tailcat serve`（零 `VpnService` 占用，可与 FlClash TUN 同时在线）、在 Mac 端以用户级 LaunchAgent 运行 `tailcat forward --bind=127.0.0.1`，所有工具（`adb`、`ssh`、`pico-cli`、`OBS`、`ffmpeg`、任意 AI Agent 沙盒终端）都统一访问本机回环端口：

| 本机回环端口 | 远端头显端口 | 用途 |
| :---: | :---: | :--- |
| `127.0.0.1:15555` | `5555` | 无线 TCP ADB（`adb connect 127.0.0.1:15555` + `pico-cli --device 127.0.0.1:15555`） |
| `127.0.0.1:12222` | `2222` | 静态 Ed25519 `spacepro-sshd`（含 `ssh -R` 反向隧道） |
| `127.0.0.1:13342` | `3342` | 原生 4K HTTP-FLV 投屏接口（`/api/cast_initiative` + `/test.flv?abr_pts=-800`） |

核心命令架构（**切勿**将真实 `tailcat.addr` 提交进任何仓库，仅存于 `~/.config/spacepro/tailcat.addr` 权限 `600`）：
```bash
# 一键安装并启动本机回环桥接 LaunchAgent + ~/.ssh/config.d/spacepro.conf
spacepro wireless bridge-install --confirm
spacepro wireless up --confirm
spacepro wireless doctor
```
> 实测同局域网下 `tailcat` 自动走 UDP P2P 直连，往返延迟仅 **`~6.96 ms`**，跨网段时自动穿透 NAT，且彻底免疫 macOS Local Network 拦截。更多 4 层持久化原理见 [`docs/WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)。

---

### 2.3 Android 16 Phantom Process Killer（幽灵进程强杀）

- **症状**：头显后台运行的 `tailcat`、`spacepro-sshd`、`Termux` / `proot-distro`、本地 Python/Node 守护进程会在数分钟内收到内核 `SIGKILL (Signal 9)`。
- **根因**：Android 12–16 `ActivityManager` 默认限制全局派生幽灵子进程不超过 `32` 个。
- **修复**：
  ```bash
  spacepro system phantom-fix --confirm
  # 等价底层命令：
  # adb shell "/system/bin/device_config set_sync_disabled_for_tests persistent"
  # adb shell "/system/bin/device_config put activity_manager max_phantom_processes 2147483647"
  # adb shell "settings put global settings_enable_monitor_phantom_procs false"
  ```
- **提醒**：系统大版本 OTA 后可能重置该标志，升级后运行 `spacepro doctor` 复核。

---

### 2.4 OpenSSH `10-1password.conf` 全局 `IdentityAgent` 阻断非交互式 `ssh spacepro`

- **症状**：Mac 装了 1Password SSH Agent（常见于 `~/.ssh/config` 或 `/etc/ssh/ssh_config.d/10-1password.conf` 里的全局 `IdentityAgent`）后，后台脚本、LaunchAgent 或 AI Agent 执行 `ssh -T spacepro` 时会卡死在等待弹窗授权或直接报 `agent refused operation`。
- **修复**：为 `spacepro` 写独立的 `~/.ssh/config.d/spacepro.conf`（在 `Include config.d/*.conf` 位于全局 `IdentityAgent` 之前，或显式覆盖）：
  ```sshconfig
  Host spacepro
      HostName 127.0.0.1
      Port 12222
      User shell
      IdentityFile ~/.ssh/id_ed25519
      IdentitiesOnly yes
      IdentityAgent none
      UseKeychain yes
      StrictHostKeyChecking accept-new
      ServerAliveInterval 15
      ServerAliveCountMax 3
  ```
- `spacepro wireless bridge-install` 会自动生成并校验该片段，确保非交互式脚本与 Agent 零阻塞直连。

---

### 2.5 路由器双频合一降级、DFS 雷达断流与 macOS AWDL 信道 149 的 60 秒周期卡顿

1. **双频/三频合一（Band Steering）隐形降速**：
   - 实机多次观测到路由器在信号轻微抖动时将 Space Pro 从 **5 GHz（`2401 Mbps` 160 MHz / Wi-Fi 6E/7）** 静默踢回 **2.4 GHz（`137–258 Mbps`）**。
   - 一旦叠加 PICO Connect 多屏串流 + 4K HTTP-FLV（~15 Mbps）+ 局域网语音/设备发现，立刻出现马赛克、花屏和延迟暴涨。
   - **解法**：路由器拆分独立 `5G` / `6G` SSID（关闭 Smart Connect / Band Steering），让头显**仅记住 5/6 GHz SSID**；用 `spacepro doctor` 或 `spacepro wireless status` 随时验收链路频段与协商速率。
2. **DFS 信道雷达退避掉线**：
   - 5 GHz 信道 `52–144` 属于 DFS（动态频率选择）信道，遇到气象/机场雷达脉冲会强制静默 60 秒并迁移信道，导致串流直接断线。
   - **解法**：将 5 GHz 路由器手动锁在非 DFS 信道（低段 `36–48` 或高段 `149–161`，视所在国家法规而定），或优先使用 6 GHz（Wi-Fi 6E/7）。
3. **macOS AWDL 信道 `149` 的 60 秒规律微卡顿**：
   - **根因**：macOS 的 **AWDL（Apple Wireless Direct Link）** 为 AirDrop、AirPlay、Sidecar、Handoff 与 Apple Watch 解锁服务，每隔约 **60 秒**会短暂把 Mac 的 Wi-Fi 射频切离当前工作信道，跳去社交信道（5 GHz **Channel 149** 或 **Channel 44**）扫描附近设备，造成持续几十到数百毫秒的周期性丢包/帧抖动（在 PICO Connect、Artemis/Moonlight、4K FLV 录屏中极为明显）。
   - **两级解法**：
     - **零副作用首选**：若所在区域允许，直接将 5 GHz 路由器固定在 **Channel 149**（或 44）——此时 AWDL 扫描无需离开工作信道，卡顿消失且保留 AirDrop / Watch 解锁；
     - **临时强控方案**：仅在游戏/录屏等低延迟窗口期关闭 AWDL（`sudo ifconfig awdl0 down`），结束后立即恢复（`sudo ifconfig awdl0 up`）。**警告**：禁用 `awdl0` 期间，AirDrop、Sidecar、通用控制与 **Apple Watch 自动解锁 Mac** 都会暂时不可用！

<a id="pit-reboot-tmp-services"></a>
### 2.6 整机重启后无线端口归零、`/data/local/tmp` 守护不自启（重启持久化坑）

- **现象（2026-12-04 真机核查口径）**：头显整机重启后，`adb devices` 中无线 transport 消失；`adb tcpip 5555` 曾经可用的 `5555` 端口归零；部署在 `/data/local/tmp` 的静态 `spacepro-sshd`、`tailcat` 二进制与密钥文件仍在，但 `:2222` SSH、回环桥 `15555/12222/13342` 与 `ssh -R` 反向隧道全部不通；`spacepro wireless status --json` 返回设备离线或无链路。
- **根因**：
  1. 零售量产固件 `ro.debuggable=0`，`adb shell setprop persist.adb.tcp.port 5555` 被 SELinux 拒绝，`5555` 只在本次开机周期与休眠唤醒期间有效，**整机重启后归零**（详见 [`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) Layer 1 锁机限制说明与四层恢复矩阵）；
  2. `/data/local/tmp` 是可执行数据分区，文件跨重启保留，但 Android 没有为这些用户态二进制注册 boot receiver / init 服务，**进程不会自启**；
  3. Android 16 Phantom Process Killer 可能在 OTA 或重置后把 `max_phantom_processes` 恢复默认（见 §2.3）。
- **检测命令（全部只读，脱敏输出）**：
  ```bash
  # 1. 重启原因与系统版本
  adb -s <serial> shell getprop ro.boot.bootreason
  adb -s <serial> shell getprop ro.build.display.id
  # 2. /data/local/tmp 产物是否还在（不应打印任何密钥内容）
  adb -s <serial> shell 'ls -l /data/local/tmp | grep -E "spacepro|tailcat"'
  # 3. 监听端口与进程（2222=sshd，5555=tcp adb）
  adb -s <serial> shell 'ss -ltnp 2>/dev/null | grep -E ":2222|:5555" || true'
  # 4. kit 只读体检（JSON 默认脱敏）
  spacepro wireless status --json
  spacepro wireless doctor
  spacepro system phantom-fix 2>/dev/null || true   # 只读检查请用 system preflight/doctor
  ```
- **恢复（按成本排序）**：
  1. **插 USB 约 3 秒一键重建**：`make wireless-bootstrap`（等价 `scripts/bootstrap-wireless-kit.sh`），或 `./bin/spacepro wireless bootstrap` / `./bin/spacepro wireless up --confirm`，重新拉起 TCP ADB、`spacepro-sshd`、`tailcat` 与全部反向隧道；
  2. **不插线恢复**：用 Layer 2 已配对的 Android 16 无线调试（TLS + mDNS 动态端口），经 `spacepro wireless probe-settings --launch` 唤起隐藏入口或头显设置重新开启无线调试，再 `spacepro wireless up`；
  3. 若 Phantom 限制复位，重跑 `spacepro system phantom-fix --confirm`（见 §2.3）；
  4. 恢复后以 `spacepro wireless doctor` 全绿与 `spacepro wireless status --wifi-only --json` 的 MLO 链路读数验收。
- **持久化方向**：设备端 `/data/local/tmp` 服务自启与无线一键冷启动重连由 `scripts/bootstrap-wireless-kit.sh`、`bootstrap-ssh.sh`、`one-click-setup.sh` 交付脚本与 dry-run；**整机重启后 `5555`/sshd/隧道自动恢复仍需在物理在场窗口完成真机复验**。

<a id="pit-wifi-debugging-stripped"></a>
### 2.6.1 Android 无线调试开关自动弹回关闭（`WifiDebuggingActivity` 裁剪） `[社区]` `[未修复]`

- **现象**：在头显设置或隐藏页面开启「无线调试」，或执行 `adb shell settings put global adb_wifi_enabled 1`（即使返回 `rc=0`），开关在 3 秒内自动跳回 `0`，mDNS 也搜不到 `_adb-tls-connect` 服务。
- **根因**：量产 PICO OS `6.3.1` 的 `com.picoxr.systemui` 移除了原生 `WifiDebuggingActivity` 授权确认弹窗，系统框架随之将 `adb_wifi_enabled` 复位。
- **解法**：插 USB 一次执行 `adb tcpip 5555`（或 `spacepro wireless bootstrap`），再通过 `adb connect <headset-ip>:5555` 与 `spacepro-sshd` + `tailcat` 建桥；切勿凭 `settings put` 返回码 `0` 误判无线调试已开启，务必用 `spacepro wireless doctor` 验证真实 Shell 回显。

<a id="pit-lan-ingress-asymmetry"></a>
### 2.6.2 头显局域网入站非对称阻断（出站通、宿主机反连头显端口不通） `[真机实测]` `[已有绕过]`

- **现象**：头显内应用访问局域网 Mac/手机 HTTP 服务畅通无阻，但多台局域网 Mac/手机主动连接头显端应用监听的 HTTP 端口时全部超时或被拒。
- **根因**：头显侧防火墙与 Android 局域网策略拦截了外部主机对用户态应用端口的任意入站连接。
- **工程解法**：伴随应用一律采用**头显主动出站拉取（Outbound Pull）拓扑**——头显经 mDNS 或固定 Mac 中继服务发现宿主并主动拉取数据（实测端到端投递仅 `623 ms`），或统一走 `ssh -R` / 无线 `adb reverse` 隧道。

<a id="pit-usb-pin-wear-guard"></a>
### 2.7 长驻佩戴守护的 USB serial 固化与拔线失效（「USB 固化」坑，wear-guard）

佩戴联动守护 `local.spacepro.wear-guard` 的设计正确（`mProximityPositive` 驱动有界 `caffeinate -diu -t 45`，摘下立即释放），但一键安装路径在真实日常 Mac 上曾有三个可复现的静默失效：**表面 `launchctl` 已加载、进程在跑，实际每个 tick 都判 `offline`，永远不持有电源断言**；在标准无线流程拔掉 USB-C 后必然出现或加重。当前主干代码已集成对应修复与单测；本节按修复后行为记录根因、检测与升级口径。

- **现象（2026-12-04 真机 `adb devices -l` 复现，序列号/IP 已脱敏）**：同一头显同时挂三条 transport —— USB 序列号 `PB3110****`、回环桥 `127.0.0.1:15555`、局域网 Wi-Fi `<headset-ip>:5555`；`spacepro mac keepawake install` 完成后 `launchctl list | grep spacepro.wear` 显示 Agent 已注册、进程在跑，但 `~/Library/Logs/spacepro-wear-guard.log` 每个 tick 都是 `state=offline`，`caffeinate` 从不持有电源断言；交互终端里 `spacepro mac keepawake --once --dry-run` 却能读到 `mProximityPositive=false`（doffed）。用 `env -i PATH=/usr/bin:/bin:/usr/sbin:/sbin HOME=~ spacepro mac keepawake --once --dry-run` 复现同一命令同样判 `state=offline`。
- **三个叠加根因**：
  1. **launchd 最小 PATH**：用户 LaunchAgent 继承 launchd 的最小 PATH，旧 `renderLaunchAgentPlist` 不写 `EnvironmentVariables`，子进程解析裸 `adb` 失败（Go adb 客户端固定 argv 名 `"adb"`，`LookPath` 失败即 `ADB_NOT_FOUND`），每个 tick 判 `offline`；
  2. **serial 不透传 + 多 transport**：旧 install 写入的 ProgramArguments 只有 `keepawake --follow-wear --interval ... --hold ...`，既不加 `--device`，plist 也无 `ADB_SERIAL`；同一头显常同时挂 USB、回环桥 `127.0.0.1:15555`、局域网 `<headset-ip>:5555` 三条 transport，不带 `-s` 的裸 `adb shell` 报 `more than one device/emulator`；
  3. **USB 固化 + 拔线不重解析**：安装时自动选择按 USB tie-break 固化 USB serial 进 plist `--device`/`ADB_SERIAL`；仓库标准日常流程（README Quick Start「After any path」第 5 步、zero-to-hero Phase 2 第 3 步、本节 2.1）在无线引导后拔掉 USB，USB 条目随即从 `adb devices` 消失，而长驻循环只在启动时构造一次 pinned client（`internal/mac/mac.go`），每个 tick 的 `dumpsys power` 都因 `-s <usb-serial>` 找不到设备而报错，状态机持续 `offline` 并无限释放 caffeinate。行为本身 fail-safe（锁释放、Mac 锁屏），但默认三步路径把最不耐久的 transport 烤进了持久 Agent。
- **检测命令（只读）**：
  ```bash
  launchctl list | grep spacepro.wear
  spacepro mac keepawake status --json
  # 最小 PATH 复现（不依赖交互 shell 环境）
  env -i PATH=/usr/bin:/bin:/usr/sbin:/sbin HOME="$HOME" \
    "$(command -v spacepro)" mac keepawake --once --dry-run --json
  # 查看 plist 是否固化 PATH / --device / ADB_SERIAL
  plutil -p ~/Library/LaunchAgents/local.spacepro.wear-guard.plist | grep -E "PATH|ADB_SERIAL|device|keepawake"
  tail -n 40 ~/Library/Logs/spacepro-wear-guard.log
  adb devices -l
  ```
- **已落地修复**：
  - **缺陷一（PATH）**：`renderLaunchAgentPlist(..., env map[string]string)` 支持渲染 `EnvironmentVariables`（键排序、XML 转义）；wear-guard install 写入 `PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin`。`internal/adb` 新增 `ResolveBinary`：PATH 解析到 `adb` 时仍用稳定 argv 名 `"adb"`；否则依次探测 `/opt/homebrew/bin/adb`、`/usr/local/bin/adb`；全部缺失时保留 `"adb"` 并由 `ADB_NOT_FOUND`（exit 3）返回含两个回退路径与 `brew install android-platform-tools`、重装 plist 提示的 remediation/next commands。单测：`TestResolveBinaryFallbackPrecedence`、`TestClientRunsViaFallbackAdbAndNotFoundRemediation`。
  - **缺陷二（serial 固化与确认闸门）**：install 先解析并固化 serial，优先级 `--device/-s`（`app.Options.Device`）→ `ADB_SERIAL`（`app.DeviceSerial()`）→ `adb devices -l` 实时选择（复用 `Client.ResolveDevice`：单在线设备；USB 与 Wi-Fi 同机多 transport 时确定性优先唯一 USB；多台不同设备返回 `MULTIPLE_DEVICES` exit 2 并提示显式 `--device`）。生成的 ProgramArguments 末尾固定追加 `--device <serial>`，plist `EnvironmentVariables` 同时写 `ADB_SERIAL=<serial>`；结果结构新增 `serial/serial_source/environment/program_arguments`，`--dry-run --json` 可完整审计（JSON 默认脱敏 serial）。install 升级为 `AnnotateMutating(cmd, true)` + `app.RequireConfirm` 闸门（非 TTY 无 `--confirm` 立即 exit 4，不写 plist、不调 launchctl），与文档三步路径 `watch-check --json` → `install --dry-run` → `install --confirm` 对齐；MCP 工具 `spacepro_mac_keepawake_install` 自动变为 `high_risk`，需 `--allow-write` + `confirm:true`。单测：`TestResolveWearGuardSerialPrecedenceAndSelection`（含 USB+双 Wi-Fi 优先 USB、双 Wi-Fi 多设备报错）、`TestKeepAwakeInstallDryRunPlanIsRedactedAndWritesNothing`、`TestKeepAwakeInstallWithoutConfirmIsRejectedBeforeWrites`、`TestKeepAwakeInstallWithConfirmWritesPinnedPlistAndLoadsAgent`、`TestRenderLaunchAgentPlistIncludesEnvironmentVariables`。
  - **缺陷三（拔线运行期故障转移，R2）**：新增 `internal/mac/wear_poller.go` 的 `wearPoller`；每个 tick 先用固化 serial 探测，仅当探测失败且重新 `adb devices -l` 确认固化 serial 已不在在线列表时，按耐久优先级重选存活 transport（`127.0.0.1:<port>` 回环桥 > 其他 Wi-Fi `host:port`/mDNS > USB，同级按 serial 字典序确定性选择），用新 serial 重建 client 并重试一次；事件新增 `serial`/`transport`/`rerouted` 字段。serial 仍在但单次探测瞬时失败时不切换，保持 `offline` → 安全释放。`KeepAwakeServiceInstallResult` 新增 `warnings []string`（JSON `warnings,omitempty`，默认脱敏）；USB 形态固化 serial（自动选中 USB 或显式 `--device <usb>`）在 dry-run/正式计划的人类渲染与 JSON 中给出拔线影响说明，并引导免线用户改用 `spacepro mac keepawake install --device 127.0.0.1:15555`（或 `<headset-ip>:5555`）；文档见 [`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md) 5.2「USB 固化与拔线」与第七节排障表。单测：`TestWearPollerFailsOverToDurableTransportWhenPinnedUSBVanishes`（fake runner 模拟 USB 条目在 tick 间消失、回环/Wi-Fi 仍在，断言重列设备、改用 `127.0.0.1:15555` 探测并恢复 worn）、`TestKeepAwakeServiceSurvivesUSBTransportRemovalAfterInstall`（同一 fake runner 先 `install --confirm` 固化 USB，再模拟拔线跑 `--max-ticks` 循环）、`TestResolveWearGuardSerialTransportWarnings`（USB+网络并存与纯 USB 两种告警）。
- **升级口径（旧手工 plist 修补已废止）**：修复前安装的旧 Agent 不需要手工编辑 plist；按三步路径重装即可覆盖渲染：`spacepro mac watch-check --json` → `spacepro mac keepawake install --dry-run --json`（核对计划含 `PATH`、`ADB_SERIAL` 与 `--device`，USB 固化时含拔线告警）→ `spacepro mac keepawake install --confirm --json`。想走全免线路径的用户先完成 §2.1/§2.6 的无线回环桥，再以 `--device 127.0.0.1:15555` 重装；`scripts/one-click-setup.sh --with-wear-guard` 在 Stage 5 执行时 Stage 3 回环桥通常已就绪，其 `WEAR_ARGS` 沿用 Stage 1 的 `ACTIVE_SERIAL`（优先无线）。
- **只读真机核验（2026-12-04）**：修复后二进制在 `env -i` 最小 PATH 下 `install --dry-run --json` 返回 `ok=true / serial_source=adb_devices`，计划含 PATH、ADB_SERIAL 与 `--device`；带 `--device` 的 `keepawake --once --dry-run` 在完整 PATH 与最小 PATH 下均读到 `mProximityPositive=false`（doffed）。
- **残留边界与真机待验**：安装时若只有 USB transport（无线桥尚未搭建），默认仍固化 USB 并告警；拔线后无网络 transport 可故障转移，Agent 按安全设计保持 offline/释放。`keepawake install` + launchctl 引导 + 佩戴触发 + 拔 USB 复测的完整真机闭环需在佩戴真机窗口完成，记录模板见 [`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md) 5.5。

---

## 三、硬件、SDK 与外设扩展避坑全集

### 3.1 新手零门槛：如何开启开发者模式与 ADB（有线 + 无线）

刚拿到 PICO Space Pro 的非技术用户，按以下 4 步即可交给 AI Agent 接管：

1. **开启开发者选项**：戴上头显，打开 **设置 → 通用 → 关于本机**，连续点击 **软件版本号（OS 版本）7 次**，直到提示「已处于开发者模式」。
2. **开启 USB 调试**：返回 **设置 → 通用 → 开发者选项**，打开 **USB 调试**。
3. **首次信任连接**：用全功能 USB-C 数据线（支持 USB 3.0/数据，**勿用纯充电线**）将 Space Pro 外置计算盒连接至 Mac/PC。戴上头显，在弹出的「允许 USB 调试吗？」窗口勾选 **一律允许使用这台计算机进行调试** 并点击确定。
4. **切入全无线模式（二选一）**：
   - **最快 3 秒方案（推荐）**：插着 USB 运行 `spacepro wireless bridge-install --confirm && spacepro wireless up --confirm`（或 `make wireless-bootstrap`），完成后拔线即可永久无线开发；
   - **纯无线免线配对**：若 PICO OS 6 设置页折叠了原生 Android「无线调试」入口，可在已连接一次 ADB 时运行 `spacepro wireless probe-settings --launch` 唤起隐藏 AOSP `WirelessDebuggingFragment`，点击「使用配对码配对设备」，再在电脑端执行 `adb pair <headset-ip>:<pair-port>`。

---

### 3.2 Snapdragon 8 Elite (`SM8850P`) + Android 16：`sherpa-onnx` `SIGILL` 崩溃（`#3490`）

- **症状**：在 Space Pro（高通 `SM8850P` / 第三代 Oryon 核 + Android 16）上集成离线语音识别/VAD/声纹库 `sherpa-onnx`（以及部分使用旧版 ONNX Runtime `<=1.23.2` 的 AAR/Flutter 包）时，模型初始化瞬间硬崩溃并抛出 **`SIGILL`（Signal 4, Illegal Instruction）**。
- **根因**：见上游议题 [`k2-fsa/sherpa-onnx#3490`](https://github.com/k2-fsa/sherpa-onnx/issues/3490)。Android 16 限制了非特权进程读取 `ro.hardware.chipname` 等底层属性，导致旧版 ONNX Runtime 在 Snapdragon 8 Elite 上误判并执行了硬件/内核不兼容的 SME1/SME2 向量指令。
- **唯一稳妥修复**：
  1. 升级 ONNX Runtime 至 **`>= 1.24.4`**；
  2. 对 `sherpa-onnx` 直接采用官方静态链接包 **`sherpa-onnx-static-link-onnxruntime-2.0.3.aar`**（`v2.0.3` 已静态内嵌 ORT `>= 1.24.4` 且原生满足 16 KB ELF 页对齐）；
  3. Gradle 中过滤仅打包 `arm64-v8a`（`ndk { abiFilters += listOf("arm64-v8a") }`），避免无关 ABI 膨胀与对齐失败。

---

### 3.3 Android 16 16 KB ELF 页对齐 (`0x4000`) 与国行 GMS-Free 陷阱

1. **16 KB ELF 页对齐红线（`0x4000`）**：
   - Android 16、PICO Vibe Lab（`Validate-VibeLabApk.py`）与 PICO Store 强校验 APK 内**每一个** `lib/arm64-v8a/*.so` 的 ELF64 `PT_LOAD` 段对齐必须为 `0x4000`（16384 字节），且原生库必须未压缩页对齐存储（`packaging.jniLibs.useLegacyPackaging = false`，配合 AGP `8.5+` 与 NDK `r27+`）。
   - 发布前务必用 `spacepro system preflight --apk <app.apk>`、`zipalign -c -P 16 4 <app.apk>` 与 `node tools/spatial-lint/cli.mjs` 自动验收。
2. **国行量产固件 GMS-Free（无 Google Play 服务）陷阱**：
   - 中国大陆零售版 PICO Space Pro 不预装 Google Mobile Services（GMS）。
   - **踩坑黑名单**：`Google ML Kit Translate`、`ML Kit Text/Face (bundled-via-Play)`、`Play Services Location`、`Play Integrity` 在离线或无 GMS 环境下会静默挂起、模型下载永久失败或抛 `ApiException`。
   - **正确替代**：全程采用 **100% GMS-Free 端侧开源栈**——语音用 `sherpa-onnx v2.0.3`（`ten-vad` + `x-asr-480ms` + `SenseVoiceSmall` + `3dspeaker CAM++`），离线翻译/文本用 `HY-MT1.5-1.8B` / `llama.cpp` / `LiteRT-LM`，视觉追踪用 PICO 原生 `SpatialML`（`SecureMR` / `RelaxMR`）与 OpenXR 扩展。详见 [`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)。

---

### 3.4 USB-C 外设扩展与电源管理深度避坑

#### 1. USB-C PD 扩展坞 Fast Role Swap（FRS）与 80% 桌面长插电池保养
- **PD 3.0 Fast Role Swap（FRS）陷阱**：大量廉价 USB-C PD 扩展坞不支持 PD 3.0 FRS。一旦你在接有 UVC 采集卡、外置 NVMe 硬盘或手柄的扩展坞上插拔墙插电源，VBUS 会断电几十毫秒，直接导致 USB 总线复位、画面黑屏或硬盘脏卸载。**选购建议**：确认扩展坞标称支持 PD 3.0 **FRS**，或使用稳定电源不中途热插拔供电口。
- **7000 mAh / 54.32 Wh 外置计算盒防鼓包**：Space Pro 外置计算盒含高密度锂电池（390 g）。长期连着大功率 PD 充电器桌面开发/串流时，电池长期处于 **100% 满电 + 持续发热**状态是锂电鼓包的头号诱因。
  - **实践建议**：有线桌面开发优先配合带开关/定时上限的 PD 电源或手动在 **50%–80%** 区间循环充放，避免 7×24 小时 100% 高温浮充；放进收纳盒长期存放前将电量留在 ~50–60%。

#### 2. MS2130 USB-C UVC 采集卡避坑（`YUY2` vs `MJPEG`、海备思插拔顺序、180° 翻转与 HDCP）
真机内核已确认启用 `CONFIG_USB_VIDEO_CLASS=y` + `android.hardware.usb.host`。实战外接海备思（Hagibis）等 MS2130 采集卡/采集线有四条关键规律：
1. **USB 3.0 `YUY2` vs USB 2.0 `MJPEG`**：
   - 成功协商为 **USB 3.0 SuperSpeed（`5000M`）** 时，MS2130 可输出无压缩 **`YUY2` 1080p60**（带宽 `~248.8 MB/s`，延迟最低、字迹无压缩涂抹）；
   - 一旦掉速到 **USB 2.0（`480M`）**，只能回落为有损 **`MJPEG` 1080p60**（画面发糊且解码延迟增大）。随时运行 `spacepro gaming uvc-check` 核查当前协商速率。
2. **插拔顺序**：带 PD 100W 穿透供电的 Hagibis 类采集棒，推荐先接 **PD 电源** -> 再接 **HDMI 信号源** -> 最后接入 **Space Pro 计算盒 USB-C 口**，防止冷启动欠压枚举失败。
3. **180° USB-C 翻转技巧**：部分平价 MS2130 采集棒/双头转接线的 USB-C 端子未做完整双向 Mux 切换，SuperSpeed 差分对仅在**单面 CC 方向**导通！如果遇到识别不到视频流或卡死在 USB 2.0 `480M`，**拔下 USB-C 插头旋转 180° 反面重插**，往往立刻恢复 USB 3.0 `5000M` `YUY2`！
4. **必须关闭 HDCP**：PS5 必须在 **设置 → 系统 → HDMI → 启用 HDCP** 中关闭 HDCP；Netflix / Apple TV 等受 HDCP 保护的流媒体在免驱 UVC 采集卡上均会输出黑屏（Nintendo Switch 输出 1080p 时一般无需额外改 HDCP，若遇黑屏请在主机设置中把电视分辨率手动锁定 `1080p` 而非自动）。

#### 3. `RTL9210B` exFAT NVMe 外置固态 vs 机身内部 UFS 存储
- 真机内核已内置 `CONFIG_EXFAT_FS=y`，可直接读写 exFAT 格式外置 USB-C SSD。
- **主控选型**：优先选择 **Realtek `RTL9210B`** 桥接盒（低待机功耗、发热低、对移动设备 USB-C 供电电流友好），避开满载功耗和发热偏高的老款 `JMS583` / `ASM2362`。
- **分层存放原则**：Android 外部 USB 存储走 FUSE/SAF 权限层，随机读延迟显著高于机身内部高速 UFS（256 GB 版实测可用余量 ~**183 GB**）。因此：
  - **机身内部 UFS**：存放热路径文件——`sherpa-onnx` / `llama.cpp` / `HY-MT1.5-1.8B` 模型权重、SQLite 数据库与活跃代码仓库；
  - **`RTL9210B` exFAT NVMe**：存放冷路径大体积媒体——4K/8K 180° 空间视频、离线电影库、游戏 ROM、模型备份与离线 APK 仓库。

#### 4. `DP_IN0` / `DP_IN1` 有线输入 vs 为什么普通笔记本 HDMI 扩展坞**不能**做视频输入
- 虽然 `SensorTest getcaminfo` 显示 Space Pro 相机 HAL 暴露了 `DP_IN0` / `DP_IN1` 通道（支持 `2880×1080` 至 `11520×2160`），这是面向**官方 PICO 互联扩展坞（Dock）**的专用有线视频接收管线（内含 DisplayPort/HDMI 接收端 Rx 芯片与专有握手协议）。
- **常见误区**：买一个普通 MacBook/笔记本用的「USB-C 转 HDMI 扩展坞」，把 PS5 或 Mac 的 HDMI 线反向插进去——**绝对不会出画面！** 因为笔记本扩展坞里的芯片是 **DisplayPort Alt-Mode 发送端（Host Tx -> HDMI Sink）**，硬件方向是单向往外输出的，无法把外部 HDMI 信号灌回 Space Pro。
- **正确路径**：第三方免驱直连一律选 **HDMI -> USB-C UVC 采集卡（MS2130 等）**；需要原生 4K/HDR10 无压缩切换接入或 DP-PCVR，则使用**官方 PICO 互联扩展坞**（可在 [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) **拉至页面最底部**报名拓展坞公测——注意该入口会生成与个人账号绑定的专属飞书问卷链接，请自行填写，切勿公开转发个人专属链接）。

#### 5. 首发周创作者实测物理边界与 Day-1 OS/硬件已知小坑
1. **390 g 外置计算主机散热红线（影视飓风 `BV1Sv1CzTEX6` 实测）**：
   - Space Pro 的 390 g 外置计算主机内置主动散热风扇，**切勿将其塞入密闭紧身衣袋/背包内长时间满载运行**，否则进出风口受阻会直接触发高温降频甚至**过热自动关机**！移动使用时请改用透气腰夹、外挂收纳袋或敞口放置于桌面。
2. **4.2 mm 100 Gbps 聚合光纤线头显端固定设计（影视飓风 `BV1Sv1CzTEX6`）**：
   - 该 10 芯聚合光纤线在**头显本体侧为不可插拔固定连接**（仅计算主机侧可插拔），日常穿戴与收纳切忌硬折、拉扯线根或小半径死弯，避免光纤微裂导致整机返修。
3. **跨应用拖拽暂缺（影视飓风 `BV1Sv1CzTEX6`）与替代方案**：
   - PICO OS 6 首发版本在部分应用之间暂不支持原生跨 App 拖拽传文件/内容；跨设备与跨 Agent 传文件/代码上下文可直接使用本生态开源的 **[`Boulea7/gazedrop-xr`](https://github.com/Boulea7/gazedrop-xr)**（OptiScan 光鉴对视锁定局域网快传与 `.agctx.json` 上下文胶囊接力）。
4. **低电量刷新率/PWM 滚动条纹（路遇兔 `BV19Bk6zoEFz`）**：
   - 首发买家实测电量过低时，Micro-OLED 偶发静默降刷或 PWM 滚动条纹干扰；细字阅读/编码场景建议保持电量 `>20%`（或桌面接入稳压 PD，同时遵守 3.4 节防 100% 满电高温久充建议）。
5. **躺姿误触侧边旋钮（小白测评）**：
   - 仰卧在床或航空座椅靠枕使用时，枕头边缘容易挤压/误触头显侧边旋钮触发菜单或音量跳变；躺姿观影建议留出侧边避让空间或配合软质颈枕。
6. **`PICO-Intelligent-Plugins#10`（`screencap --spatial` 仅限 OS 6 机型）**：
   - `pico-cli capture screenshot --spatial` / `adb exec-out screencap --spatial` 依赖 PICO OS 6 空间合成代理接口，在旧款非 OS 6 头显（如 PICO 4 / 4 Ultra 旧系统）上执行会直接失败——跨机型脚本务必保留 `adb exec-out screencap -p` 自动回退（`spacepro xr capture-shot --fallback-adb` 已内置）。
7. **三区服务割裂（`cn` / `row` / `us`）与中文开发者论坛迁移**：
   - PICO 账号体系、开发者平台、商店审核与 Vibe Lab CLI 严格按 **`cn`（中国大陆）/ `row`（海外）/ `us`（北美）** 三区分隔（例如 `pico-release-cli-cn` 面向中国区，美国区暂不支持 Vibe Lab；国行版无 GMS）。
   - **原中文开发者社区论坛已下线迁移**：旧域名 `developer-cn.pico-interactive.com/community/` 已关停，官方技术工单与社区讨论统一迁至 **PICO Freshdesk 开发者支持门户**、**GitHub 官方组织 [`Pico-Developer/*`](https://github.com/Pico-Developer)** 以及 **[`bbs.picoxr.com`](https://bbs.picoxr.com/)**。

#### 6. 光学镜片保护与眼动追踪精度：官方磁吸近视镜片 vs 戴框架眼镜
- **常见硬坑**：佩戴普通框架眼镜直接卡进 Space Pro 仓内，极易划伤昂贵的曲面贴合 EP4500 Pancake 镜片，还会因镜框反光/偏心导致 4 路红外眼动相机（`OV02C1B`）追踪漂移或 ETAF 对焦不稳定。
- **官方软件、配件与公测入口（Official Software, Accessories & Public Beta Links）**：
  - **PICO Connect（PICO 互联）官方下载**：[`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect)
  - **PICO 互联扩展坞 / DP-PCVR 公测报名**：打开 [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) **拉至页面最底部** 进入公测登记（系统将打开绑定个人账号的专属飞书问卷链接，请本人自行填写、勿公开分享个人链接）
  - **官方磁吸近视镜片（¥599）**：京东 [`https://item.jd.com/10238802000353.html`](https://item.jd.com/10238802000353.html)（强烈推荐近视开发者选配，兼顾镜片防刮与眼动/ETAF 稳定性）

---

### 3.5 投屏录屏（禁光流法 / 虚拟摄像头镜像回声）、OBS `33.0.3`、PDC 互斥与 WebSpatial 避坑

1. **投屏、会议共享与回声**
   - **采集**。在本次测试的头显上，HTTP-FLV 提供 `3840×2160` 的原始视频。使用原始帧可保留文字边缘。USB 转发常用地址为 `http://127.0.0.1:13342/test.flv?abr_pts=-800`，设备允许局域网访问时也可使用 `http://<headset-ip>:3342/test.flv?abr_pts=-800`。关闭光流补帧。
   - **本机画面**。USB 重连后曾出现 OBS 媒体源停在最后一帧。重新启动投屏和媒体源后，OBS 回到播放状态，读数为 30.00 fps、单帧渲染 6.63 ms、零输出丢帧。对照画面中的运动再检查媒体源是否真的恢复。
   - **会议画面**。在 OBS 打开“投影 - 预览”，在会议中共享这个窗口，避免摄像头的人像压缩和本地自视镜像。在这次记录里，飞书选择器显示了可共享窗口及预览。接收方实际分辨率、帧率、方向和连续稳定时间仍要在另一台参会设备上测量，60 fps 也是待测目标。
   - **声音**。只共享主讲人声音时，在 OBS 关闭该媒体源的音频监听，取消会议里的“共享音频”，再将会议麦克风设为桌面 USB 麦。在接收端戴耳机试听人声，同时检查主讲人扬声器是否回放自己的声音。
2. **OBS `33.0.3` macOS `SetVideoSettings` 崩溃与 `.sentinel` 锁文件**：
   - 在 macOS OBS `33.0.3` 上，通过 `obs-websocket` 调用 `SetVideoSettings` 会触发 Qt 跨线程 **`QBasicTimer::start` 断言崩溃**。修改画布/帧率必须先关闭 OBS 再编辑对应 Profile 的 `basic.ini`。
   - OBS `33.0.3` **不识别**旧参数 `--disable-shutdown-check`；若崩溃恢复弹窗阻断自动化启动，直接清理 `~/Library/Application Support/obs-studio/.sentinel/run_*` 锁文件即可。运行 `spacepro cast obs-doctor --strict` 可自动体检以上全部项。
3. **`PICO Connect` vs `PICO Developer Center (PDC 1.5.1)` 串流互斥**：
   - 两者底层争抢同一套桌面/投屏会话句柄（`ps_server`）。开启 PDC 投屏或串流前必须彻底退出 PICO Connect；反之若用户正在用 PICO Connect 看桌面虚拟屏，**严禁**调用 `pico_connect.stop_streaming` 或拉起 PDC 接管（`spacepro xr app-function` 与 `spacepro doctor` 均已内置互斥保护）。
4. **WebSpatial Manifest 缓存强制刷新与 `com.picoxr.webapp.*` DevTools 目标**：
   - **Manifest 缓存坑**：修改 `app.webmanifest`（如 `xr_main_scene` 初始宽高、`baseplate_visibility: "hidden"` 或图标）后，直接刷新网页往往看不到窗口形态变化，因为 `SpaceWebAppRuntime` 缓存了同源 Manifest。修复方法：执行 `adb shell am force-stop com.picoxr.webapp.runtime`（必要时连同 `com.picoxr.webappservice`），再重新运行 `pico-cli url launch --manifest-url ...`（或 `spacepro xr webspatial-dev`）。
   - **DevTools 正确目标**：局域网 HTTP 调试前需先广播开启调试开关：
     ```bash
     adb shell am broadcast -p com.picoxr.webappservice \
       -a com.picoxr.webappservice.action.TOGGLE_DEBUG_MODE --ez enable true
     ```
     随后在桌面 Chrome 打开 `chrome://inspect/#devices`，务必选择 **`com.picoxr.webapp.*`** 进程下的 WebSpatial 空间视图（**不要**误选普通 2D PICO Browser 页面）。
   - **WebSpatial `<Ornament>` 锚点限制（`SP-WEBSPATIAL-001`）**：PICO OS 6 WebSpatial 中 `<Ornament>` / `<sui-ornament>` 严禁使用 `top` / `topFront` / `topBack` 顶部锚点（应改用 `bottom` 单胶囊装饰条或 `left` 侧边纵轨，详见 [`docs/VISIONOS_MIGRATION_AND_PITFALLS.md`](VISIONOS_MIGRATION_AND_PITFALLS.md)）。
   - **WebSpatial SDK 四个高频真实 Open Issues 避坑（`webspatial/webspatial-sdk`）**：
     1. **`#1340`（`z=0` 平面遮挡 / Z-Fighting）**：空间子元素若严格停留在 `z = 0`，易与容器底板发生深度冲突或被意外裁剪遮挡；所有需要独立层叠或交互的空间元素应显式设置正向 Z 偏移（`--xr-back` / `translateZ >= 1px` 或 `>= 4dp`）；
     2. **`#1325`（Volume `webmanifest` 尺寸边界）**：`xr_main_scene.type = "volume"` 在 `app.webmanifest` 中的 `default_size` / `resizability` 宽高深单位混用或超限易导致体积窗异常回退；务必严格按规范写齐 `width` / `height` / `depth` 并配合强制关闭 `com.picoxr.webapp.runtime` 清缓存后验证；
     3. **`#1286`（Radix UI `createPortal` 逃逸空间层）**：Radix UI / shadcn 的 Dialog、Popover、Tooltip 默认通过 `ReactDOM.createPortal(..., document.body)` 挂载到顶层，会脱离当前元素的 WebSpatial 3D 变换与 Z 深度上下文导致弹窗被遮挡或位置错乱；修复方法是将 `Portal` 的 `container` 属性显式指向当前空间面板容器 Ref，或改用独立 WebSpatial `Subwindow`（`initScene`）；
     4. **`#1209`（Tailwind CSS 破坏透明玻璃窗）**：Tailwind 默认样式或页面根节点误加 `bg-white` / `bg-slate-950` 不透明背景类会盖死 `--xr-background-material: translucent/thin`；务必确保 `html, body, #root { background: transparent !important; }` 且 `app.webmanifest` 启用 `"baseplate_visibility": "hidden"`。
   - **Android 权限与明文流量红线（`SP-ANDROID-003` / `SP-ANDROID-004`）**：`tools/spatial-lint` 会自动拦截 `AndroidManifest.xml` 中被注释掉且与 `vibelab.yaml` 冲突的 PICO 感知权限（`SP-ANDROID-003`），以及 Release 构建在 RFC 1918 / 回环地址之外开启全局 `cleartextTrafficPermitted="true"` 的安全风险（`SP-ANDROID-004`）。

---

### 3.6 Spatial Compose 真机独家深坑：`DecorView=INVISIBLE` 导致 `WebView` 0 FPS 空白与 `NoTitleBar` 顶栏裁切

> **真机实测独家发现**：以下三项缺陷在桌面预览或 2D 模拟器中完全不会暴露，**只在 PICO Space Pro（PICO OS 6）真机空间合成器下稳定复现**，也是混合原生 + WebView 空间应用最隐蔽的“上线杀手”。

#### 1. `SpatialLaunchActivity` `DecorView=INVISIBLE` -> Android `WebView` 陷入 `visibilityState="hidden"` 0 FPS 空白页
- **症状**：在 Spatial Compose（`AndroidView`）中嵌入标准 Android `WebView` 加载本地或远端页面，日志与无障碍节点树（`pico-cli interact query`）都显示 DOM 已完整加载完毕，但头显画面里整个 WebView 区域是**纯空白/纯色块**。
- **真机根因（`dumpsys activity top` + Chromium DevTools + Full Space Logcat 实证）**：
  - PICO OS 6 的 `SpatialLaunchActivity` 通过空间合成器挂载独立窗口容器，同时将宿主 Activity 的根 `DecorView` 维持在 **`View.INVISIBLE`**；
  - 裸 `WebView(context)`（Chromium `AwContents`）继承了父窗口的 `windowVisibility == View.INVISIBLE`，判定自身处于后台不可见状态（`"visible": false`、`document.visibilityState === "hidden"`），不仅将帧率降为 **`0 FPS`**（且若根 CSS 缺少视口高度，页面 `#root` 甚至塌成 `height: 0`），**在通过语音/浏览器进入 Full Space 时还会直接触发 Android `lowmemorykiller`（LMK）强杀约 308 MB 的渲染进程与网络进程（`privileged_process0`）**，导致网页全屏/沉浸入口黑屏崩溃（`[社区]` 实测：普通用户看视频可改用原生 Bilibili HD APK 规避）。
- **即插即用 Kotlin 根治模板（`SpatialVisibleWebView`）**：

```kotlin
class SpatialVisibleWebView(context: Context) : WebView(context) {
    override fun getWindowVisibility(): Int = View.VISIBLE
    override fun isShown(): Boolean = visibility == View.VISIBLE

    override fun onWindowVisibilityChanged(visibility: Int) {
        super.onWindowVisibilityChanged(View.VISIBLE)
        ensureSpatialVisible()
    }

    override fun dispatchWindowVisibilityChanged(visibility: Int) {
        super.dispatchWindowVisibilityChanged(View.VISIBLE)
    }

    override fun onVisibilityChanged(changedView: View, visibility: Int) {
        super.onVisibilityChanged(changedView, View.VISIBLE)
        ensureSpatialVisible()
    }

    override fun onVisibilityAggregated(isVisible: Boolean) {
        super.onVisibilityAggregated(true)
        ensureSpatialVisible()
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        ensureSpatialVisible()
    }

    override fun onSizeChanged(w: Int, h: Int, ow: Int, oh: Int) {
        super.onSizeChanged(w, h, ow, oh)
        if (w > 0 && h > 0) ensureSpatialVisible()
    }

    fun ensureSpatialVisible() {
        onResume()
        resumeTimers()
        invalidate()
    }
}
```

- **必备四件套配置（缺一不可）**：
  1. 初始化阶段调用 `WebView.enableSlowWholeDocumentDraw()`；
  2. 为实例显式设置 `layoutParams = ViewGroup.LayoutParams(MATCH_PARENT, MATCH_PARENT)` 与 `setLayerType(View.LAYER_TYPE_HARDWARE, null)`，并在 `AndroidManifest.xml` 的 `<application>` 与 `LaunchActivity` 均声明 `android:hardwareAccelerated="true"`；
  3. 避免在 PICO 空间容器上直接给 WebView 设纯 `Color.TRANSPARENT`（部分合成层会丢弃全透明 WebView 图层），使用与内容一致的非透明底色（浅色界面例如 `#FAFAF8`）；
  4. 在注入或自带的页面 CSS 中强制撑满视口：`html, body, #root { width: 100%; height: 100%; min-height: 100vh; min-height: 100dvh; }`。

#### 2. 缺失 `NoTitleBar` 主题导致旧版黑色 Android `ActionBar` 裁切 Cloud Crystal 窗口顶部
- **症状**：Spatial Compose 窗口在真机渲染时，Cloud Crystal 玻璃顶缘出现一条厚重的**不透明纯黑旧版 Android 标题栏**（写着应用名），直接裁掉右上角按钮约 `18dp` 并挤压顶部状态栏。
- **根因**：`AndroidManifest.xml` 中的 `<application>` 或 `LaunchActivity` 未指定 `NoTitleBar` / `NoActionBar` 主题，系统回退绘制了传统 Android 2D 标题栏。
- **修复**：在 `res/values/themes.xml` 定义透明无标题栏主题并在 Manifest 同时挂到 `<application>` 与 `LaunchActivity`：
  ```xml
  <style name="Theme.MySpatialApp" parent="@android:style/Theme.Translucent.NoTitleBar.Fullscreen" />
  ```

#### 3. 真机底部原生 `Toolbar()` 对比度与 3D 浮卡边缘裁切
- **原生 `Toolbar()` 亮灰磨砂底色坑**：PICO OS 6 系统底部 `Toolbar()` 装饰胶囊自带**高亮度浅灰磨砂玻璃背景**；若在其上放浅蓝/半透浅色文字按钮，真机对比度不足 `2:1` 几乎看不清。务必为底部按钮使用高对比度深色实心胶囊（如 `#131E31` @ 90% 或品牌主色 + `#F6F9FF` 文字，对比度 `>14:1`）。
- **3D 偏航/前突浮卡右缘裁切**：在 `WindowContainer` 内对浮卡同时叠加较大 `rotationY` 与 `zOffset` 时，容易超出窗口裁剪矩形被切边；建议保持保守偏航角（`<= 4°`）、右侧预留 `36–44dp` 内缩，并在打开模态登录/命令面板时自动隐藏非模态简报/Toast 浮层。

<a id="pit-microdroid-watchdog"></a>
### 3.7 受保护 Microdroid 虚拟机强拉触发看门狗复位重启

- **现象（2026-12-03/04 真机只读核查）**：在零售量产锁机固件（`sv6.3.0_202611281415_swan_b19009_user`，PICO OS 6.3.0 / Android 16）上，`adb shell`（UID 2000）可调用 `/apex/com.android.virt/bin/vm run-microdroid --protected` 拉起受保护 Microdroid（日志可达 `payload started` → `payload is ready`），但**约数秒后设备触发看门狗复位并整机重启**；重启后 `ro.boot.bootreason=autoboot,charger`，当时电量约 59%、温度正常，另有两份 `SYSTEM_TOMBSTONE`。同场另有两次原因未归档的自动重启，环形日志可能已轮转，归因以本次 Microdroid 负例最明确。
- **平台边界（实测，详见 [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md) §4）**：`ro.boot.hypervisor.version=gunyah`、`ro.boot.hypervisor.protected_vm.supported=true`；`vm info` 报告 `Only protected VMs are supported.`、可用 OS 仅 `microdroid`、`Debug policy: Ok(DebugPolicy { log: false, ramdump: false, adb: false })`；出厂 `user` 版中 `com.android.virtualization.terminal` 被禁用；不存在 `/dev/kvm`。
- **检测 / 取证命令（重启后尽快、只读）**：
  ```bash
  adb -s <serial> shell getprop ro.boot.bootreason
  adb -s <serial> shell 'ls -l /sys/fs/pstore/ 2>/dev/null'
  adb -s <serial> shell 'dumpsys dropbox --print 2>/dev/null | grep -E "SYSTEM_TOMBSTONE|watchdog|boot" | head'
  adb -s <serial> logcat -d -b crash -t 200
  adb -s <serial> shell 'ls -lt /data/tombstones/ 2>/dev/null | head'
  # 虚拟化能力只读复核（不要在生产会话中再次拉起 pVM）
  adb -s <serial> shell /apex/com.android.virt/bin/vm info
  ```
- **恢复与工程结论**：
  1. 在未解锁量产固件上**不要**用 `vm run-microdroid` 常驻 Linux 容器或做长时间虚拟化实验；比赛/验收窗口尤其避免，以免中断长时 soak 与三屏会话；
  2. 稳定的无 root Linux 工具链统一采用运行于可执行 `f2fs` 分区 `/data/local/tmp` 的纯静态 Go 二进制（[`spacepro-sshd`](../cmd/spacepro-sshd/main.go) + `tailcat`，见 §2.6 与 [`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)）；
  3. 若发生不明重启，先按上面命令保全 pstore/dropbox/tombstone 与时间线，再通过官方反馈渠道上报；
  4. 本条的 Microdroid 因果为单次现场记录 + 平台能力佐证，复现与取证脚本化（只读 reboot forensics）已列入路线图，**结论标注待更多样本复核**。

<a id="pit-flv-stream-drop"></a>
### 3.8 头显 HTTP-FLV 投屏断流 / HTTP 200 但接收端静帧（`flv-check` + `sample-check` 量化）

- **现象（现场实测，详见 [`DEVELOPER_FIELD_NOTES.md`](DEVELOPER_FIELD_NOTES.md)「投屏返回 HTTP 200，OBS 仍然只有静帧」与 [`CAST_SAMPLE_CHECK.md`](CAST_SAMPLE_CHECK.md)）**：从头显「投屏」进入设备 `/cast` 页面并在头显完成当次系统确认后，唤起请求返回 HTTP 200、业务码 0；但 USB/无线转发的同一媒体路径（这版为 `/test.flv?abr_pts=-800`）随后返回 404，收到的 FLV 视频包数为零，OBS 预览停在静帧；另一次状态查询同为 HTTP 200 但业务码为 `−4`（会话忙/错误）。设备编码器曾报 `3840×2160`、约 `29.94 fps`，说明源端编码能力正常，问题在会话生命周期、传输路径或接收端。另有一类断流是流已建立但中途冻结/时间戳长间隔（FLV 源结束、PDC/Connect 互斥抢占、OBS 局域网权限或插帧/光流设置）。
- **根因分层**：
  1. `cast flv-start` 只确认设备返回成功业务码，`cast flv-check` 只确认收到**第一个完整编码视频包**——两者都不能证明持续出帧；
  2. 投屏会话需要头显侧当次确认；播放器出现播放事件后才通知成功，源结束或会话被抢占后媒体路径失效；
  3. PICO Connect 与 PDC 1.5.1 共用 `ps_server`，同时开启会互斥（见 §3.5 第 3 条）；
  4. macOS 15+ 上 OBS 可能被系统本地网络隐私拦截，日志连续报 `Failed to open media: 'http://<headset-ip>:3342/...'`（见 [`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) OBS 段）；
  5. 「30 fps 编码」不等于有效画面变化：合成/静止源、插帧或选错采集显示器都会让接收端缩图全同（现场曾见源应用约 89.8 次/s 绘制而接收 126 帧缩图全部相同）。
- **检测命令（按链路顺序）**：
  ```bash
  # 1. 唤醒头显 FLV 源（wifi 走 <headset-ip>:3342；usb 环回走 127.0.0.1:13342）
  spacepro cast flv-start --transport wifi --json
  # 2. 有界探测空闲 URL，断言拿到第一个完整 coded video tag（失败码 FLV_VIDEO_UNCONFIRMED）
  spacepro cast flv-check --idle-url 'http://<headset-ip>:3342/test.flv?abr_pts=-800' --json
  #    USB 环回形态：--idle-url 'http://127.0.0.1:13342/test.flv?abr_pts=-800'
  # 3. 录一段受控运动样片（画面含持续移动图案与左右标识、持续合成测试音），再量化
  ffmpeg -y -i 'http://<headset-ip>:3342/test.flv?abr_pts=-800' -t 12 -c copy rec.flv
  spacepro cast sample-check --sample rec.flv --seconds 10 \
    --min-size 1920x1080 --min-motion-fps 25 --require-audio --json
  # 4. 时间戳与逐帧摘要手工复核（长间隔/重复 PTS/整幅静止）
  ffprobe -v error -select_streams v:0 -show_entries packet=pts_time,flags -of csv=p=0 rec.flv
  ffmpeg -v error -i rec.flv -map 0:v:0 -an -vf 'scale=160:90:flags=area,format=gray' -fps_mode passthrough -f framemd5 -
  # 5. 互斥与本机环境
  spacepro doctor --json
  spacepro cast obs-doctor --strict
  ```
  `sample-check` 的 `picture_changes_per_second`、`longest_pts_gap_seconds`、`longest_unchanged_seconds`、`repeated_pts/backwards_pts` 与 `audio.status` 给出可复现判据；阈值（如 25/55 motion fps）按验收场景调整，口径见 [`CAST_SAMPLE_CHECK.md`](CAST_SAMPLE_CHECK.md)。
- **恢复**：
  1. 在头显 `/cast` 页重新「建立投屏」并完成当次确认，再跑 `flv-start`/`flv-check`；媒体路径 404/零包时不要反复刷新 OBS，先重建会话；
  2. 彻底退出 PDC 或 PICO Connect 之一，避免 `ps_server` 互斥；QA 前用 `spacepro doctor` 确认无冲突；
  3. OBS 静帧且日志报局域网失败时，在 macOS 系统设置允许 OBS 访问本地网络，或改用 USB 环回 `127.0.0.1:13342`；OBS 关闭光流/插帧，使用原始 FLV 源；
  4. 需要摄像头画面时改用 `spacepro cast camera`（封装 `scrcpy --no-audio`，避免劫持 `STREAM_MUSIC`，见 §1.2）；
  5. 源端合格而 OBS 卡顿定位 OBS/上游；OBS 合格而接收端卡顿定位会议上行/对端；接收样片必须经 `sample-check` 与人工看图双重确认。
- **验收边界**：命令链与判据已在本机样片上验证；「头显真实视野 + 佩戴者头部运动 + 第二端接收」的端到端断流回归已列入真机验收清单。
- **补充关联缺陷（`[真机实测]`）**：
  1. **OBS 断流遗留无边框黑窗（`saved_projectors`）**：HTTP-FLV 断流后，OBS Studio 33 会在 macOS 桌面上遗留无法正常关闭的无边框黑屏投影窗口（源配置中 `saved_projectors` 残留）；清理配置或重启 OBS 即可消除。
  2. **未佩戴息屏下 `adb exec-out screencap -p` 返回退出码 `0` 但内容为 ~50 字节报错文本**：距离传感器息屏（`mWakefulness=Asleep`）或窗口设置 `FLAG_SECURE` 时，原始 `screencap` 并不返回非零码！自动化脚本务必改用 **`spacepro xr wake-shot`**（自动唤醒、校验 PNG 魔数与解码尺寸）。

---

## 四、2026-12-04 → 12-15 首发两周新增高发缺陷与工程避坑总集

本节整合首发两周官方答复、社区深挖与本仓库真机实测新增的 15 类高频缺陷（均已同步编入结构化索引 [`docs/pitfalls/registry.yaml`](pitfalls/registry.yaml)）：

### 4.1 光学、显示、VST 透视与佩戴舒适

<a id="pit-72hz-flicker"></a>
#### 4.1.1 商店老游戏 72 Hz 频闪（类日光灯闪烁） `[官方]` `[已解决 / 绕过]`
- **症状**：部分老版本 PICO Store VR 游戏在纯白/高光场景下出现肉眼可见的日光灯式闪烁。
- **根因**：应用为省电默认锁定 72 Hz 刷新率。
- **解法**：在头显打开「设置 → 开发者选项 → **性能调试工具**」，将该应用刷新率强制覆写为 **90 Hz**。

<a id="pit-lens-adhesive-halo"></a>
#### 4.1.2 镜片中央散不开的白色光晕（出厂保护膜残胶） `[官方]` `[已解决]`
- **症状**：哪怕戴上遮光罩在暗房观看，镜片中心仍出现明显雾状白晕，极易被误判为光学模组缺陷。
- **根因**：出厂镜片保护膜撕除后的残留胶层。
- **解法**：使用干燥或微湿**纯净水**的超细纤维拭镜布彻底轻拭；**严禁使用酒精或任何有机溶剂**（会损伤 Pancake 镀膜）。

<a id="pit-vst-vac-autofocus"></a>
#### 4.1.3 VST 透视读手机发糊、VAC 冲突与左眼主对焦机制 `[官方]` `[规划优化]`
- **症状**：透视看 20–30 cm 处的手机小字明显发糊，但直接对同一画面录屏回放却清晰锐利；闭上左眼测试时画面更糊。
- **根因**：VST 透视清晰度约为 **35 PPD**（VR 虚拟显示约 45 PPD），近距观物触发 **VAC（辐辏调节冲突）**，且 VST 自动对焦采用**主眼/从眼机制（默认左眼为主眼，可在无障碍中切换）**，闭主眼会直接破坏对焦。
- **解法**：用**录屏回放对比**判断是否为 VAC（切勿用闭单眼法）；将手机拉远至 **35–50 cm**、在明亮无频闪自然光下查看、佩戴磁吸近视镜片/隐形眼镜（即便 50° 近视/散光也影响清晰度）；同时**切勿打开开发者选项中的「禁用动态显示优化」**（会关闭 ACC/DCC 光学补偿）。

<a id="pit-light-blocker-dry-eye"></a>
#### 4.1.4 磁吸镜片 + 标配硅胶遮光罩导致风扇直吹眼球干涩 `[社区]` `[未修复]`
- **症状**：换装磁吸近视镜片替代框架眼镜后，佩戴标配硅胶遮光罩观影 10–15 分钟即感眼球发干酸涩。
- **根因**：失去眼镜框挡风后，头显散热风扇经遮光罩鼻翼缝隙形成细流直吹角膜。
- **解法**：办公场景直接**取下磁吸遮光罩**改用开放式佩戴；暗房观影时用少量软纸巾或透气海绵轻堵鼻翼风缝。

<a id="pit-low-battery-throttle"></a>
#### 4.1.5 电量低于 20% / 10% / 5% 静默降频导致 2D 窗口突发性闪烁与发糊 `[官方]` `[设计策略]`
- **症状**：办公或验收途中桌面窗口突然变暗、掉帧、文字发糊或出现边缘闪烁。
- **根因**：OS 6 三档低电量策略——≤20% 亮度 ×0.9 并限 CPU 峰值；≤10% 亮度 ~81%、全空间切 72 Hz 且**关闭 2D 窗口超采与降低分辨率/帧率**；≤5% 进一步锁死 GPU 至 826 MHz。
- **解法**：重度文字办公与视觉验收前务必保持电量 >20%（搭配 36 W+ PD 12V/3A 供电）。

### 4.2 串流、PICO Connect、显示与外设

<a id="pit-ps-server-vt-deadlock"></a>
#### 4.2.1 macOS `ps_server` VideoToolbox 编码器永久死锁 `[社区]` `[未修复]`
- **症状**：macOS 串流在触发调度中心（Mission Control）或偶发丢帧后，头显内桌面画面永久冻结，但键鼠操控 Mac 仍然有效。
- **根因**：`ps_server 2.5.6.7` 中 `VideoToolboxEncoder::SessionCallback` 丢弃 `nullptr` 帧时未递增 `completed_seq`，导致 `submitted_seq` 奇偶错位永久命中 `proactive_drop`。
- **解法**：在客户端手动断开并重连 PICO Connect 重建编码器实例；可用 `spacepro mac display-check --stream-status --json` 核查编码帧停滞。

<a id="pit-hpd-phantom-display"></a>
#### 4.2.2 退出 DP 模式后残留幽灵 `PICO Display`（HPD 电平卡高）阻断串流 `[社区]` `[未修复]`
- **症状**：退出有线 DP 模式后，Mac 显示设置里仍残留一个 4K90 `PICO Display`，随后 USB 与 Wi-Fi 串流均失效且 DP 入口消失。
- **根因**：头显关闭 `LT7911` 桥接芯片时未干净退出 USB-C DP Alt Mode 或拉低 HPD 电平。
- **解法**：物理拔下 USB-C 线强制 HPD 回落，必要时重启 PICO Connect 或头显。

<a id="pit-pc-monitor-restore"></a>
#### 4.2.3 断开 PICO Connect 后 Windows 物理显示器卡在 `4K@30Hz` 或被禁用 `[官方]` `[规划修复]`
- **症状**：断开串流后 PC 实体显示器分辨率/刷新率未恢复（锁 4K30Hz）或整个物理屏在系统设置中被禁用。
- **根因**：PICO Connect 调整物理屏分辨率或调用虚拟屏卸载 API 后，在断连/崩溃时未执行还原。
- **解法**：串流内对物理显示器一律使用「最小化」而非「关闭」；勿在头显内改物理屏分辨率；遇到异常后在 Windows 显示设置手工恢复并重启 `explorer.exe`（官方已排期下版本修复）。

<a id="pit-hdr-text-shimmer"></a>
#### 4.2.4 Windows 桌面 HDR 串流过曝发灰 & 密集汉字微闪 `[官方]` `[规划修复]`
- **症状**：开启 Windows 系统 HDR 时桌面串流发灰/过曝；暗色模式代码与密集汉字存在边缘微闪。
- **解法**：桌面串流期间关闭 Windows HDR，或使用社区补丁 [`wliked69/PICO-Desktop-HDR-Fix`](https://github.com/wliked69/PICO-Desktop-HDR-Fix)（官方正式 HDR 桌面串流已排期）；字迹微闪可通过将宿主缩放提至 **175%–200%**、拉大虚拟窗并适度调节抗闪烁滑块缓解。

<a id="pit-usb2-launch-order"></a>
#### 4.2.5 先插 USB-C 线再开 PICO Connect 导致降级 USB 2.0 & 双机安装覆盖 `[社区]` `[已有绕过]`
- **症状**：明明用 10 Gbps 全功能线却协商成 USB 2.0 高延迟；安装 Space Pro 版 PICO Connect（`v20.6.7`）覆盖了原有 PICO 4 Ultra（`v10.6.7`）客户端。
- **解法**：**永远先启动电脑端 PICO Connect，再插入 USB-C 数据线**；同时使用 PICO 4 Ultra 与 Space Pro 的双持用户需分开机器/环境维护客户端。

<a id="pit-backpack-wakelock-overheat"></a>
#### 4.2.6 装包休眠 2.6 W 漏电发热（`eye=1` 唤醒锁）与封闭袋过热 `[社区]` `[未修复]`
- **症状**：摘下头显装入背包后，计算盒仍持续发热（实测电池 44°C / CPU 51°C）并掉电；运行中塞进封闭腰包触发过热关机。
- **根因**：休眠态眼动追踪偶发保持 `eye=1` 与 `soc:hmd_power_manager` 唤醒锁，在深度休眠期仍持续消耗约 **2.6 W**。
- **解法**：**每次装包前务必通过控制中心彻底关机**；移动佩戴时改用透气开放式腰夹或 3D 打印镂空支架。

<a id="pit-switch2-black-screen"></a>
#### 4.2.7 Switch 2 裸 USB-C 黑屏 & 供电 HDMI 转 C 套装 USB4 线无信号 `[官方]` `[已有绕过]`
- **症状**：全功能 USB-C 线直连 Nintendo Switch 2 必然黑屏；部分用户购买优籁特（ULT-unite）HDMI 转 C 适配器时加购了商家捆绑的 USB4 套装线，结果 PS5 无信号。
- **解法**：Switch 2 必须经官方 Switch 2 底座 HDMI + 供电 HDMI 转 C，或经官方验证的 **GUERMOK Switch 2 专用一线通（配 >60 W PD）** / 升级固件后的 **VITURE Pro Mobile Dock**；ULT-unite 适配器勿用捆绑 USB4 线，改配标准 USB-C 3.1 全功能线或雷电 4 线。详见 [`ACCESSORIES_AND_HARDWARE_MATRIX.md`](ACCESSORIES_AND_HARDWARE_MATRIX.md)。

<a id="pit-sensormanager-no-imu"></a>
#### 4.2.8 Android `SensorManager` 暴露 0 颗 IMU（加速度计/陀螺仪在 PICO Luna 域） `[真机实测]` `[平台架构]`
- **症状**：标准 Android 应用调用 `SensorManager` 仅枚举到 7 个句柄（4 个设备），**完全没有加速度计、陀螺仪、磁力计与环境光传感器**。
- **根因**：双 IMU 位于自研 **PICO Luna 协处理器域**（`/dev/copro_sensor`、`/dev/literpcN`），不通过传统 Android `SensorManager` 暴露（标准距离传感器仍可访问）。
- **解法**：空间姿态与运动感知一律通过 **PICO Spatial SDK** 或 **OpenXR** 位姿接口获取。

<a id="pit-smartype-tracker-conflict"></a>
#### 4.2.9 Smartype 折叠键盘与体感追踪器互斥 & macOS 修饰键黏连 `[官方]` `[未修复/规划中]`
- **症状**：PICO Smartype 与 PICO Motion Tracker 无法同时启用；macOS 串流下 `⌥+D` 输出特殊字符并导致 `⌘+Space` 失效、`⌘+Q` 误退出 PICO Connect、切屏重连后输入法错乱。
- **解法**：勿将 Smartype 与官方体感追踪器同时配对（第三方蓝牙键鼠与手柄无冲突）；macOS 遇修饰键黏连时按一下实体 Mac 对应修饰键解锁；`⌘+Q` / `⌘+W` 优先级修复已排期下一版 Connect。

<a id="pit-cit-ship-mode"></a>
#### 4.2.10 误触发 `cmd cit device enter-ship-mode` 进入高通运输模式彻底断电 `[真机实测]` `[高危警示]`
- **症状**：头显瞬间关机（`shutdown,shell`），USB 与 Wi-Fi 完全消失、短按电源键无反应。
- **根因**：零售 `user` 固件允许 `shell` UID 直接执行 `cmd cit device enter-ship-mode`（且忽略多余参数），向电池驱动写入 `ship_mode_en=1` 并关机。
- **防护与恢复**：自动化脚本与子 Agent 严禁在真机 ADB 上试探任何 `cit` 命令；误触发后**不丢数据**，插上 USB-C 电源并**长按计算盒电源键 10–20 秒**即可唤醒恢复。

### 4.3 MR 透视开发、GMS 生态与安全/多 Agent 避坑

<a id="pit-mr-vr-intercept"></a>
#### 4.3.1 MR 应用被截胡进黑屏 VR、2D 面板遮挡透视与可选透视样式报错撕毁透视层 `[真机实测]` `[已有绕过]`
- **症状**：MR 应用启动落入全黑 VR 模式；或透视已开但居中残留 2D 相册/配对窗完全挡住现实桌面；或默认空间窗口启动时上下倒置。
- **根因与解法**：(1) 修正 Manifest 与入口 Activity 类型防止 OS 6 按纯 VR 拦截；(2) **任何可选透视显示样式 API 报错都必须捕获降级为非致命**，切勿因此销毁底层透视层；(3) 进入空间 MR 场景时自动收起 2D 列表与配对浮层，并在物理 B3110 真机核验窗口正立朝向（2D 模拟器不可见）；(4) 手机协同优先走局域网自动发现或手机浏览器免装入口，勿在头显内展示让手机难扫的二维码。

#### 4.3.2 国行 Google Play / ChatGPT：`GBox` 死锁，必须用 `GStoreCN` + 补丁 `microG` `[社区]` `[已解决 / 绕过]`
- **症状**：侧载 `GBox` 卡死在 `SpatialRuntimeService` 无法进入；直接装上游原版 `microG` 签名校验失败；ChatGPT 点 Google 一键登录失败。
- **解法**：先配通海外网络 → 安装 **`GStoreCN`**（[`CashewTeam/GStore`](https://github.com/CashewTeam/GStore)）→ 在 `GStoreCN` 内安装自带补丁版 `microG` 与 `microG Companion`（将 Companion 固定到系统底栏）→ 经 `GStoreCN` 安装应用；ChatGPT 采用**邮箱 + 密码 + OTP 验证码**登录。竖屏锁死的 2D 安卓应用可在「设置 → 应用 → 兼容应用比例」切为平板横屏。

<a id="pit-security-agent-collisions"></a>
#### 4.3.3 WebView IPv4 八进制/十进制 Token 泄漏与多 Agent 共享真机碰撞 `[真机实测]` `[已有绕过]`
- **WebView IPv4 解析分歧（安全红线）**：若伴随客户端仅按十进制校验私有 IP，却放行带前导零的 IPv4（例如 `012.x.x.x`），Android WebView 会按**八进制**将其解析为公网地址并把 URL Fragment 中的 Bearer Token 泄漏出去！所有局域网配对解析器必须**显式拒绝前导零 IPv4** 并规范化 IPv6 后再附加鉴权凭据。
- **多 Agent 并发操控同一台真机碰撞**：多个终端/Agent 会话同时向一台 B3110 下发 `adb reboot`、刷包或清理任务会互相打断长测甚至触发异常关机；此外，将不同性质的工作区共用同一 Agent 记忆目录也会导致上下文污染。**工程铁律**：真机写入操作保持**单一写入者**，子 Agent 默认只跑离线测试，提交前统一执行 `spacepro repo audit` 与 `make audit`。

---

## 延伸阅读与关联指南

- 机器可读结构化坑库（40 条 `PIT-001`–`PIT-040`）：[`docs/pitfalls/registry.yaml`](pitfalls/registry.yaml)
- 首发两周社区深度情报与 20 条传言辟谣表：[`docs/COMMUNITY_INTELLIGENCE_202612.md`](COMMUNITY_INTELLIGENCE_202612.md)
- 配件、线材、扩展坞、镜片与外设兼容矩阵：[`docs/ACCESSORIES_AND_HARDWARE_MATRIX.md`](ACCESSORIES_AND_HARDWARE_MATRIX.md)
- 开源生态工具目录与未实现生态空白：[`docs/ECOSYSTEM_TOOLS_AND_IDEAS.md`](ECOSYSTEM_TOOLS_AND_IDEAS.md)
- 4 层无线持久化完整教程：[`docs/WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)
- 纯离线 AI / 语音 / 无路由 Air-Gap 工作流：[`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- 打包、Vibe Lab 云构建红线与商店提审：[`docs/DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)
- Mac × Apple Watch × 1Password 免摘机无绕过工作流：[`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md)（§5.2 USB 固化与拔线、§5.5 佩戴验收记录）
- 投屏样片动态画面与声音量化验收：[`docs/CAST_SAMPLE_CHECK.md`](CAST_SAMPLE_CHECK.md)
- 开发现场排查笔记（投屏 HTTP 200 静帧、ADB 映射、APK 升级）：[`docs/DEVELOPER_FIELD_NOTES.md`](DEVELOPER_FIELD_NOTES.md)
- 虚拟化边界与 Microdroid 实测：[`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md) §4
- 商店素材库（命名约定 + SHA256 台账 + 校验器）：[`store/README.md`](../store/README.md)
