# PICO Space Pro 开发工具链与极客工作流

本文汇总围绕 PICO Space Pro（`B3110` / Android 16 / Linux `6.12`）实测打通的核心工具链、无 root 网络访问、无线投屏避坑与固件解锁前状态核查。

---

## 1. PICO Developer Center (`PDC 1.5.1`) 与 `PICO Connect` 共存规则

> **重要兼容性规则**：使用 PICO Developer Center（PDC）的调试串流或投屏诊断功能前，**请务必退出或停止 PC 端及头显端的 PICO Connect（`ps_server`）**；反之若正在使用 PICO Connect，不要强行并发独占其 USB 串流句柄。

- **`PDC 1.5.1` 核心改进**：
  - `1.5.0` 起原生适配 **PICO Space Pro**，并**移除登录与 Test Plan 门禁**（零账号门槛直接使用）；
  - `1.5.1` 适配 Space Pro 新版投屏接口、支持 **HTTPS 投屏地址**、修复 USB/Wi-Fi 断连后投屏状态无法恢复的 Bug。
- **官方 `1.5.1` 直链**：
  - macOS Apple Silicon：`https://lf-picodevelopercenter.dlpicoxr.com/obj/tron-demo-sg/7167235739946588453/releases/545235920/1.5.1/darwin-arm64/picodevelopercenter-v1.5.1-darwin-arm64.dmg`
  - macOS Intel：`https://lf-picodevelopercenter.dlpicoxr.com/obj/tron-demo-sg/7167235739946588453/releases/545235920/1.5.1/darwin-x64/picodevelopercenter-v1.5.1-darwin-x64.dmg`
  - Windows x64：`https://lf-picodevelopercenter.dlpicoxr.com/obj/tron-demo-sg/7167235739946588453/releases/545235920/1.5.1/win32-x64/picodevelopercenter-v1.5.1-win32-x64.exe`

---

## 2. `@picoxr/pico-cli` (`1.0.0`) 常用极客工作流

```bash
npm install -g @picoxr/pico-cli
pico-cli setup --agent-tool claude-code codex antigravity --region row --yes
pico-cli doctor --format json
```

- **项目脚手架**：
  ```bash
  pico-cli project create --sdk-type spatial --template planar --name MyApp --package com.example.myapp --dir ./MyApp
  pico-cli project create --sdk-type unity --template picospatial --dir ./UnitySpatial
  ```
- **模拟器（macOS Apple Silicon / Windows 独立显卡）**：
  ```bash
  pico-cli emulator install --version 6.3 -y
  pico-cli emulator create --version 6.3 --avd Pico_6_3 -y
  pico-cli emulator start --avd Pico_6_3 --format json -y
  pico-cli emulator input status
  ```
- **真机 App Function 控制与屏幕抓取**（全量 294 项函数安全分类见 [`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md)）：
  ```bash
  pico-cli app-function list --format json
  pico-cli app-function system timeout off --device <serial>   # 或 system status / view recenter
  pico-cli capture screenshot --spatial --size 1920x1080 --out shot.png
  pico-cli url launch --manifest-url http://localhost:8765/manifest.json
  ```
- **Scene Inspector & Perfetto 性能剖析**：
  ```bash
  pico-cli scene-inspector start --device <serial> --package <pkg> --pid <pid> --format json
  pico-cli perf trace record --package <pkg> --duration 30 --output ./trace.perfetto-trace
  ```

---

## 3. 无 Root 网络接入：SSH (`spacepro-sshd`)、`tailcat` 与 Android VPN

PICO Space Pro 量产版 Android 16 消费者系统虽预装了 `com.android.virtualization.terminal`（v16）与 Gunyah AVF 支持，但出厂明确禁用了 `VmTerminalApp` 且不带 `sshd`；实测经 `adb shell` 拉起受保护的 Microdroid pVM 会触发设备看门狗复位重启（详见 [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md#4-android-16-avf--gunyah-虚拟化边界与无-root-linux-方案实测)）。因此稳定玩法是利用可执行分区 `/data/local/tmp` 运行纯静态 Go `linux/arm64` 工具：

### 3.1 `spacepro-sshd`（Ed25519 SSH / port `:2222`）
```bash
make bootstrap-ssh
```
- 通过本机 `~/.ssh/*.pub` 写入 `/data/local/tmp/.spacepro-ssh/authorized_keys`，支持交互式命令、`exec`、端口转发（`ssh -L`）与局域网直连。
- 使用独立 PID 文件安全启停，避免误杀进程组。

### 3.2 `tailcat`（无中心控制面 WireGuard P2P SSH + SFTP）
```bash
make bootstrap-tailcat
```
**Android 适配细节（已内置于 `scripts/bootstrap-tailcat.sh`）**：
1. Android 根文件系统 `/` 只读，因此启动 `tailcat` 时必须显式注入 `HOME=/data/local/tmp/.spacepro-ssh` 与 `XDG_CONFIG_HOME=/data/local/tmp/.spacepro-ssh`，否则会因无法 `mkdir /.config` 退出。
2. Android 系统没有 `/bin/sh`，故通过 `tailcat serve ... ssh,files,2222` 将本机 `spacepro-sshd`（`2222` 端口）安全转发出来，桌面端执行：
   ```bash
   tailcat forward <peer-addr> 12222:2222
   ssh -p 12222 shell@127.0.0.1
   ```
   即可免去公网端口映射直接穿透进头显 shell。

### 3.3 官方 Tailscale 与 FlClash Android 客户端共存边界
- 仓库提供两种 Android 侧网络客户端一键安装脚本：
  - `make install-tailscale`（[`scripts/install-tailscale-apk.sh`](../scripts/install-tailscale-apk.sh)）：安装官方 `com.tailscale.ipn`
  - `make install-flclash`（[`scripts/install-flclash-apk.sh`](../scripts/install-flclash-apk.sh)）：安装开源 Clash Meta 客户端 `FlClash`（`com.follow.clash` arm64）
- **Android 系统 `VpnService` 独占限制**：Android 同时仅允许**一个**基于 `VpnService` 的全局 TUN 代理存活，因此 **FlClash TUN 与官方 Tailscale App 不能同时开启 VPN**；若需同时保持加密远程开发通道，可在启用 FlClash TUN 时使用本仓库无 VPN 权限需求的 **`spacepro-sshd`** 或 **`tailcat`**。

---

## 4. 投屏采集与音视频安全注意事项

1. **`scrcpy` 必须加 `--no-audio`**：直接运行带音频转发的 `scrcpy` 可能导致头显 `STREAM_MUSIC` 音频输出脱离扬声器（Speaker）。若使用 USB 透视或调试抓取，统一加上 `--no-audio`：
   ```bash
   scrcpy -s <serial> --no-audio --video-source=camera --camera-id=0 --camera-size=1920x1080 --camera-fps=30
   ```
2. **三路视野采集对比**：
   - **PICO OS 原生网页投屏（HTTP-FLV / WebRTC）**：无头显额外渲染损伤、支持 `3840×2160` 真 4K，推荐优先用下述 **OBS 原生 4K HTTP-FLV + 独立投影窗口共享**方案；向会议转发时务必在 OBS 静音该视频源，以免与人声麦克风形成回声。
   - **USB Camera-id=0**（`scrcpy --no-audio --video-source=camera --camera-id=0`）：约 29 fps 物理 VST 相机原图（图像上下颠倒，OBS 可垂直翻转 `180°` 纠正），适合硬件光学与手势实拍。
   - **`tools/spatial-cast/spatial_cast.swift`**：通过 `adb exec-out screencap --spatial -j` 直接吐出合成画面 MJPEG/JPEG（受限于系统 `ISpatialScreencapProxy` 回读，约 1.8–4 fps），无任何光流插帧伪影，适合自动化截屏巡检与低频备用源。

### 4.2 OBS 原生 4K（`3840×2160 @ 30fps`）+ HTTP-FLV + 飞书高清分享方案（实测定型）

在用飞书/腾讯会议共享头显视野中的小字界面时，**不要直接把 `OBS Virtual Camera` 当作参会摄像头发送**——会议软件服务端会把普通摄像头流按人像大幅压低到 ~360p–540p，导致空间文字发糊甚至左右镜像（飞书本地自视「镜像我的视频」）。改用以下组合可保留原生 4K 文字锐利度且零镜像：

1. **USB 端口映射 + 唤醒推流**：
   ```bash
   adb forward tcp:13342 tcp:3342
   curl -sS -X POST "http://127.0.0.1:13342/api/cast_initiative" \
     -H "Content-Type: application/json" \
     -d '{"userAgent":"mozilla/5.0","browser":"Chrome","browserVersion":"158.0.0.0","osName":"mac","osVersion":"10.15.7","deviceName":"","platform":"Macintosh","clientHeight":1080,"clientWidth":1920,"isOnLine":true,"language":"zh-CN","timeInterval":16}'
   ```
   头显即以 **`3840×2160 @ 30fps`（~15 Mbps）** 提供单路独占 HTTP-FLV：`http://127.0.0.1:13342/test.flv?abr_pts=-800`。
2. **OBS 原生 4K 媒体源配置**：
   - Profile 画布与输出统一设为 **`3840×2160`、`30 fps`**，场景项 Transform 用 `OBS_BOUNDS_SCALE_INNER` 设为 **`3840×2160`** 1:1 铺满画布；
   - `ffmpeg_source` 参数：`hw_decode: true`、`buffering_mb: 1`、`reconnect_delay_sec: 1`，静音该源（人声独立走实体麦克风），并叠加轻量 **`sharpness_filter_v2`（`0.12`）** 提升小字边缘对比度；
   - macOS M5 Max 实测稳定 `30.00 fps`、渲染耗时 ~5–8.5 ms、CPU ~1%。
3. **OBS `33.0.3` macOS 自动化避坑**：
   - **禁止通过 `obs-websocket` 调用 `SetVideoSettings`**：macOS OBS `33.0.3` 会触发 Qt 跨线程 `QBasicTimer::start` 断言崩溃。如需改分辨率/帧率，退出 OBS 后直接修改对应 profile 的 `basic.ini`；
   - 若因异常退出被崩溃恢复弹窗卡住，OBS `33.0.3` **不识别** `--disable-shutdown-check`；应先清理 `obs-studio/.sentinel/run_*` 残留锁文件再启动。
4. **飞书「共享窗口」高质量出流**：
   - 通过 OBS 右键菜单或 `obs-websocket` 的 `OpenVideoMixProjector`（建议显式传 Retina 大尺寸 Qt `projectorGeometry`，例如 `1600×900` 或 `1152×648` 逻辑尺寸）弹出干净的 **`投影 - 预览`** 窗口；
   - 在飞书会议点 **共享 → 桌面与窗口 → 选中 OBS 投影窗口**，取消勾选「共享音频」与「流畅模式」（保持清晰度优先），即可走屏幕内容编码（SCC）实现清晰可读且不镜像的效果。

### 4.3 纯 Wi-Fi 无线全控与无线 4K 投屏实验结论

1. **纯 Wi-Fi HTTP-FLV 实测结论（已实机验证）**：
   - 拔掉 USB 线后，`PicoCast`（端口 `3342`）在头显无线网卡上**直接对局域网提供 HTTP-FLV 服务**：Mac 通过 Chrome 实测直连 `http://<headset-lan-ip>:3342/api/cast_initiative` 返回 `200 {"code":0,"message":"success"}`，且 `GET /test.flv?abr_pts=-800` 返回 `200 video/x-flv`（`FLV\x01` 实时码流）。
   - **macOS 本地网络权限注意点**：OBS 等桌面 App 从 macOS 本地直连 `http://<headset-lan-ip>:3342/test.flv?abr_pts=-800` 时，必须在 **系统设置 → 隐私与安全性 → 本地网络** 允许 `OBS Studio`（未授权时 OBS 日志会在毫秒级报错 `MP: Failed to open media`，而对未激活的 Wi-Fi 备用源建议开启 `close_when_inactive: true` 避免空转重试）。
2. **Wi-Fi 频段优化提醒（重要）**：
   - 真机长时投屏/串流前，建议先核查 `PICO Connect` / `cmd wifi status` 链路频段：实测若路由器同时开启双频合一，头显可能驻留在 **2.4 GHz（约 `258 Mbps`）**，对 4K HTTP-FLV + 多屏桌面串流容易成为带宽瓶颈；强烈建议将头显锁定到 **5 GHz / 6 GHz** 频段。
3. **两条纯无线控制路径（完全拔线）**：
   - **路径 A（免插线直接配对）**：头显打开「系统设置 → 开发者选项 → 无线调试」，先 `adb pair <headset-lan-ip>:<pair-port>`，再 `adb connect <headset-lan-ip>:<debug-port>` 与 `pico-cli device connect <headset-lan-ip>:<debug-port>`。
   - **路径 B（插线 3 秒一键化之后永久拔线）**：执行 `make wireless-bootstrap`（[`scripts/bootstrap-wireless-kit.sh`](../scripts/bootstrap-wireless-kit.sh)），一次打通 `adb tcpip 5555`、局域网 `spacepro-sshd (:2222)`、`tailcat` P2P 加密通道与 `pico-cli` Wi-Fi 目标；支持 `--flclash-profile <sanitized.yaml>` 同步不含桌面本机路径的代理配置，配合 `tailcat` 免 VPN 权限特性实现与 FlClash TUN 同时在线。
4. **再次提醒 `PDC 1.5.1` 并发边界**：当用户正在通过 `PICO Connect` 无线查看 Mac 虚拟屏时，切勿启动 `PDC` 的无线/有线投屏接管功能，二者会互斥竞争串流会话。

---

## 5. Bootloader 锁状态与 Root 就绪性核查

```bash
make root-check
```
通过 [`scripts/spacepro-root-helper.sh`](../scripts/spacepro-root-helper.sh) 只读读取设备只读属性与分区布局：
- 量产消费者版本实测状态：`ro.boot.flash.locked=1`、`ro.boot.verifiedbootstate=green`、`ro.boot.vbmeta.device_state=locked`、SELinux `Enforcing`、A/B 槽位 `init_boot_a/b`、`boot_a/b`、`vbmeta_a/b`。
- 明确结论：只要厂商未开放工程解锁 / Token，`bootloader` 处于硬件锁定状态，**切勿盲目尝试 `fastboot flashing unlock` 或刷写未签名 `init_boot` 分区**。所有本仓库功能均在官方 `locked` 状态下免 root 安全运行。
