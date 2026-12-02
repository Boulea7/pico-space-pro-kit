# PICO Space Pro 极客联动 Idea 备忘与可行性评估

本文用于记录围绕 **PICO Space Pro** 日常高频痛点产生的探索灵感，并明确区分**系统原生支持方案**、**受限平台边界**与**可实现的仓库脚本方向**。

---

## Idea #1：佩戴头显在线时联动自动解锁 Apple 设备（iPhone / Mac / Apple Watch）

- **痛点场景**：佩戴 PICO Space Pro 进入桌面串流或工作态时，面部被头显遮挡，导致 iPhone / iPad **Face ID** 无法识别，每次拿起或唤醒设备都需反复手动输入锁屏密码。
- **核心设想**：当检测到头显处于佩戴唤醒且在网在线状态时，尽量免除人工反复输密码解锁的摩擦。

### 分平台真实技术边界与可行路径

| 设备 | 系统约束与安全性边界 | 可行自动化 / 缓解方案 |
| :--- | :--- | :--- |
| **Apple Watch** | 佩戴上腕输入一次密码且开启「手腕检测」后即持续处于解锁态，无需 Face ID。 | 保持开启表端「手腕检测（Wrist Detection）」即可；正常佩戴期间不会频繁上锁。 |
| **Mac（macOS）** | macOS 锁屏鉴权由系统认证守护进程控制，不开放跳过密码/生物识别的第三方直接解锁 API。 | 1. 开启系统原生 **「使用 Apple Watch 解锁 Mac」**（戴头显不影响手表近距自动解锁）；<br>2. **防佩戴期间锁屏守护脚本（可纳入本仓库）**：轮询头显在头佩戴状态（例如 `adb shell dumpsys power` 中 `mProximityPositive=true` 或活跃的 `PICO Connect` 会话；硬件已验证支持 BLE 6.0 `android.hardware.bluetooth_le.channel_sounding` 测距能力），在确认佩戴在线期间定期触发轻量用户态保活（如 `caffeinate -u -t 60`），防止 Mac 自动息屏锁屏；摘下头显超时后即恢复正常锁屏策略。 |
| **iPhone（iOS）** | iOS Secure Enclave 与锁屏服务**禁止任何第三方 App、蓝牙配件或局域网指令直接远程解锁锁屏**（无公开可绕过机制，也不应尝试规避系统锁屏安全机制）。 | 1. 开启 iOS 原生 **「使用 Apple Watch 解锁 iPhone」**（注意：系统原本设计面向戴口罩场景，Face ID 仍需检测到眼部遮挡边界，**完整遮眼式 XR 头显通常无法触发「戴口罩面容 ID」**，仍以实测为准）；<br>2. 佩戴头显工作时优先配合 macOS 端 **「iPhone 镜像（iPhone Mirroring）」** 或统一剪贴板，在 Mac 虚拟屏里直接查看通知与操作 iPhone；配合 **「Mac Watch 自动解锁 + 防锁屏保活」** 显著减少实际需要解锁实体 iPhone 的次数。 |

### 后续可落地的开源工具方向
- [ ] 在 `scripts/` 新增可选的 `spacepro-stay-awake.sh`：检测 Space Pro `mWakefulness=Awake` 且 `mProximityPositive=true`（确认用户戴着头显而非静置）时调用 `caffeinate -u`，摘下头显后立即释放，让 Mac 在佩戴期间保持随时可用而不削弱离席锁屏安全。

---

## Idea #2：PlayStation Remote / DualSense / USB-C HDMI-In 与超越 Vision Pro 的极客玩法

- **实机可行性基线**：详见 [`docs/PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md)（已验证 Linux 6.12 内核 `CONFIG_HID_PLAYSTATION=y`、`CONFIG_PLAYSTATION_FF=y`、`CONFIG_USB_VIDEO_CLASS=y` 与 DualSense `054c:0ce6`/`0df2` 等全套映射）。
- **待实测里程碑**：
  - [ ] 蓝牙直连 **DualSense / DualSense Edge** 实测扳机/震动与键位延迟。
  - [ ] 侧载开源 **`Chiaki`（PS5 Remote Play）** 与 **`Moonlight`（4K Sunshine）** 对比帧率与码率。
  - [ ] 使用 USB-C UVC HDMI 采集卡直插 Space Pro 验证 PS5 / Switch 零串流延迟随身巨幕。
  - [ ] 跟进测试开源 **ALVR** 及官方 **DP-PCVR**（DisplayPort 无压缩直连）公测固件表现。
