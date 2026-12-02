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
   - **PICO OS 原生网页投屏**：全屏 WebRTC 4K（未佩戴头显且息屏遮挡时可能黑屏待机，佩戴唤醒即恢复 60fps 实时空间视图）；向会议软件转发时记得静音网页 `<video>`/`<audio>` 与 OBS 源音频以防止回声。
   - **USB Camera-id=0**（`scrcpy --no-audio --video-source=camera --camera-id=0`）：约 29 fps 物理 VST 相机原图（图像上下颠倒，OBS 可垂直翻转 `180°` 纠正），适合硬件光学与手势实拍。
   - **`tools/spatial-cast/spatial_cast.swift`**：通过 `adb exec-out screencap --spatial -j` 直接吐出合成画面 MJPEG/JPEG（受限于系统 `ISpatialScreencapProxy` 回读，约 1.8–4 fps），无任何光流插帧伪影，适合自动化截屏巡检与低频备用源。

---

## 5. Bootloader 锁状态与 Root 就绪性核查

```bash
make root-check
```
通过 [`scripts/spacepro-root-helper.sh`](../scripts/spacepro-root-helper.sh) 只读读取设备只读属性与分区布局：
- 量产消费者版本实测状态：`ro.boot.flash.locked=1`、`ro.boot.verifiedbootstate=green`、`ro.boot.vbmeta.device_state=locked`、SELinux `Enforcing`、A/B 槽位 `init_boot_a/b`、`boot_a/b`、`vbmeta_a/b`。
- 明确结论：只要厂商未开放工程解锁 / Token，`bootloader` 处于硬件锁定状态，**切勿盲目尝试 `fastboot flashing unlock` 或刷写未签名 `init_boot` 分区**。所有本仓库功能均在官方 `locked` 状态下免 root 安全运行。
