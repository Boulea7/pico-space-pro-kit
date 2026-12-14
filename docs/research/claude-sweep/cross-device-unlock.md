# 戴 PICO Space Pro 时的跨设备联动研究：Mac/1Password/iPhone 解锁 × PS5/Xbox/Switch 串流 × 蓝牙手柄

> 调研日期：**2026-12-04**。调研对象为 PICO Space Pro（型号 `B3110`，骁龙至尊空间计算处理器 / SM8850P 级平台，PICO OS 6 / Android 16，计算盒 + 264 g 眼镜分体，2026-12-02 北京发布、中国首发）在**佩戴状态下与 Mac、Apple Watch、1Password、iPhone、PS5、Xbox、Switch 及蓝牙手柄联动**的公开资料与开源生态。
>
> **与仓库现有文档的分工**：[`../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md`](../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md) 是本机已实测的 Mac × Watch × 1Password × `op` × PAM 配置手册；[`../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md`](../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md) 与 [`../../spatial-development/CONTROLLERS_AND_TRACKERS.md`](../../spatial-development/CONTROLLERS_AND_TRACKERS.md) 记录了真机内核 HID/keylayout/UVC 基线；[`../../device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md`](../../device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md) 有 MS2130 采集卡实战坑；[`../claude-sweep/bili-space-pro.md`](bili-space-pro.md) 已系统整理 B 站 260+ 视频与官方坞实测。**本报告只补充这些文档未覆盖的国际官方来源、Apple/Xbox/Sony 现行机制、2026 年安卓串流客户端生态现状（含分发碎片化风险）与第三方 BLE 解锁工具图谱**，配置步骤不重复。
>
> 证据分级：**【官方】**=Apple/1Password/Sony/Microsoft/Meta/PICO 官方文档或官方稿；**【媒体】**=Road to VR、人民邮电报、网易/热点科技、MoguLive 等报道；**【社区/第三方】**=GitHub 仓库、issue、厂商页、工具官网；**【仓库实测】**=本仓库文档记录的真机探测；**【待验证】**=公开来源未明确或本次未能取到正文。
>
> 方法说明：本次调研以 WebSearch 发现入口、WebFetch 直取官方页面、GitHub API 核查仓库/Release/Issue、HN Algolia API 与厂商页面交叉验证。本环境 Reddit JSON 接口返回 403、部分 JS 渲染页（PICO 开发者 FAQ、Xbox 支持设备页、Meta 帮助页正文）未能取到正文，相关结论已标注待验证。
>
> **2026-12-04 事实核查复核**：对全文 50 个外部 URL 中的 40 余个来源用 curl、WebFetch、GitHub API（已认证 `gh`）、B 站官方 API 与 iTunes API 逐条抽查，重点核对价格、日期、星标/版本、参数与引用原话。绝大多数精确命中（Apple/1Password/Sony/Microsoft 官方页、chiaki-ng 及各 fork 的仓库与 Release 资产、ProximityLock 定价与版本、cnii/网易/MoguLive/Road to VR/PICO 规格页、8 个 B 站视频均存在且关键信息一致）。本次已修正：chiaki-ng Release 总数实为 **36 个**（原文"近百个"）；issue [#750](https://github.com/chiaki-ng/chiaki-ng/issues/750) 为 2026-04 创建、2026-08 关闭（原文"2026-04 关闭"）；`mostpinkest/pam-watchid` 许可证为 **The Unlicense**（原文误作 AGPL）；chiaki-ng 安装文档页页脚更新日期为 2026-11-03（来源表原记 2026-10-31）；来源表中光纤线 `<10 µs` 口径出自 cnii 稿、网易稿对应口径为 `<10 ms`，并补全两档价格的来源归属。JEYI 与 Manuals+ 两页被安全验证拦截、Meta 帮助页对自动访问返回错误页，对应内容已标注"未能核实"；另将一处含个人 GitHub 账号名的绝对链接改为仓库相对链接。

---

## 结论速览

1. **Apple Watch 解锁 Mac 是密码学正规链路，不是简单的蓝牙信号接近**：Apple 平台安全文档披露其基于**相互认证的站对站（STS）协议**，先经 **BLE 建连**、在两台设备 Secure Enclave（无 Secure Enclave 的 Mac 在终端内核终止）之间交换长期密钥与每次唯一的临时会话密钥，再用**低功耗蓝牙 + 点对点无线局域网安全测距**判定距离（Watch↔Mac/iPhone 阈值 **2–3 米**），解锁密钥为随机 32 字节、每次成功后轮换并重封装密码派生密钥（PDK）【官方：[Apple 平台安全·自动解锁 Apple 设备](https://support.apple.com/zh-cn/guide/security/sec6ab47ebfc/web)，页面发布日期 2026-01-28】。戴全包裹头显不遮挡手腕上已解锁的 Watch，因此 Mac 唤醒解锁不受影响。
2. **Watch 解锁 iPhone 的"口罩模式"对 XR 头显基本不可靠，且有硬时间窗**：该路径要求传感器检测到**鼻子和嘴巴被遮挡**、iPhone 在过去 **6.5 小时**内至少解锁过一次、Watch 已解锁且非睡眠专注、距离 2–3 米；Apple 明确 **Apple Pay 与 iPhone 上的 App 授权不能用 Watch 替代 Face ID**【官方：同前 Apple 安全页】。全包裹式 Space Pro 同时遮挡双眼与鼻梁，触发条件比口罩更苛刻，仓库既有实测口径也是"多数角度/光线下不稳定或直接失败"【仓库实测：[`../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md`](../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md)】。
3. **戴头显处理 iPhone 事务的正解是 macOS iPhone 镜像（iPhone Mirroring）**：现行要求 **macOS Sequoia 15+（Apple 芯片或 Apple T2）+ iOS 18+ 且 iPhone 设密码**、同一 Apple Account 开双重认证、双开蓝牙与 Wi-Fi、iPhone 锁定且在 Mac 附近；镜像期间 **iPhone 保持锁定、相机/麦克风/Face ID/电话不可用**，亲手解锁实体 iPhone 即断开；认证可用 Mac 密码 / Touch ID / Apple Watch；**欧盟不可用**；Apple 文档还特别指出"无线游戏控制器应蓝牙连接 iPhone，而不是 Mac"【官方：[Apple 支持 120421·iPhone 镜像](https://support.apple.com/zh-cn/120421)，发布日期 2026-10-15】。
4. **1Password 的 Watch 解锁有明确硬件门槛**：Mac 版"Unlock using Apple Watch"要求 **macOS Catalina 10.15 或更高 + 带 Secure Enclave 的 Mac**，并先在 macOS 设好 Auto Unlock；开启路径为 1Password → Settings → Security → **Unlock using Apple Watch**；锁定时需在 **Apple Watch 上双击侧边键**批准；Watch 锁定、开启睡眠专注、或"确认账户密码"超时后必须回退输入账户密码【官方：[1Password Support·Apple Watch unlock on Mac](https://support.1password.com/apple-watch-mac/)，页面发布 2026-08-17】。仓库文档记录的 `op` CLI 10 分钟空闲 / 12 小时硬上限 / 桌面端锁定即吊销会话策略继续有效【仓库实测：同 MAC_WATCH 文档】。
5. **第三方 BLE 接近解锁工具在 2026 年仍活跃，但安全模型分两档**：`Near Lock` 用 iPhone↔Mac 的 BLE RSSI 信号强度做接近锁定/解锁（PRO 付费，FAQ 内容多年未大改）【第三方：[Near Lock FAQ](https://nearlock.me/faq)、[App Store](https://apps.apple.com/cn/app/near-lock/id886882252)】；`ProximityLock`（macOS 14+，最新 **v1.60.0 / 2026-10-28**，**$14.99 一次性买断**、14 天试用、Apple Developer ID 公证）可监测 iPhone / Apple Watch / Android（AltBeacon），带 Kalman 平滑与迟滞，但它的"返回自动解锁"靠**辅助功能权限 + 把 Mac 登录密码存入 Keychain 后自动键入锁屏**，安全强度不等同于 Apple 官方 STS 链路【第三方：[ProximityLock 官网](https://proximitylock.app/)】；开源 `mostpinkest/pam-watchid`（90★，2026-09-19 仍推送）走 Apple `LocalAuthentication` 让 Watch 批准 `sudo`，与官方机制同源【社区：[GitHub](https://github.com/mostpinkest/pam-watchid)】。老牌 `Unlox`（原 MacID）官网 `unlox.it` 本次自动访问返回 403，2026 年维护状态**待验证**。
6. **PS5 安卓串流的开源生态在 2026 年底出现"官方 APK 渠道缺位、社区 fork 碎片化"**：官方 **PS Remote Play** 要求 Android 9+ 触屏、Android 10+ 蓝牙 DUALSHOCK 4、**Android 12+ 蓝牙 DualSense**（Space Pro 为 Android 16，版本门槛满足），最低 5 Mbps / 建议 15 Mbps，且官方不把 VR 头显列为接收设备、排除需 PSVR 的游戏【官方：[PlayStation Remote Play](https://www.playstation.com/en-us/remote-play/)】。开源侧：原版 `thestr4ng3r/chiaki` GitHub 已归档（2021-03 转 [sr.ht](https://git.sr.ht/~thestr4ng3r/chiaki)，GitHub 最后 Android APK 为 2020 年 v1.3.0，F-Droid 包 `com.metallic.chiaki`）；继任 **`chiaki-ng/chiaki-ng`**（3,446★，AGPL-3.0，最新 **v1.10.1 / 2026-11-03**，仓库 2026-11-14 仍推送）官方 Release 资产目前只有 macOS/Windows/Linux/Flatpak，**GitHub 全部 36 个 Release 中没有任何 Android APK（API 核查 APK 资产数为 0）**，仓库虽含完整 `android/` Gradle 工程但 `.github/workflows` 无 Android 构建工作流【社区：[chiaki-ng Releases](https://github.com/chiaki-ng/chiaki-ng/releases)、[安装文档](https://chiaki-ng.github.io/chiaki-ng/setup/installation/)】。实际安卓构建分散在 `Axixi2233/chiaki-android`（81★，汉化 + PS5 1080p60 HDR + 震动，最新 APK 2025-01-05）、`SalamiTheMan/chiaki-ng-android-extended`（12★，2026-01，作者自述"完全 AI vibecoded"，仅 `app-debug.apk`）、`gameblabla/chiaki-up`（8★）等 fork。chiaki-ng issue [#898](https://github.com/chiaki-ng/chiaki-ng/issues/898)（2026-11-21，开放）确认安卓版**已能在 Meta Quest 3S 上以平面窗口运行**，OpenXR/6DoF 支持仍只是需求。
7. **Xbox 云游戏在 2026 年已改为多层计费并把 VR 头显列入官方设备，但官方 VR 只支持 Meta Quest 系列、没有 PICO**：Xbox Wire（2025-12-19 发文，**2026-11-16 更新价格**）称 Cloud Gaming 已 out of beta，Game Pass Essential/Premium/Ultimate（$9.99/$14.99/$22.99 月费）分别含 **5/10/15 小时**云时长，另可买时长（如 10 小时 $3.99）或看广告玩有限免费会话；支持 **Android 12+ 手机/平板经浏览器 `xbox.com/play`**、iOS 14.4+、macOS 14.1.2+ 浏览器，VR 仅列 **Quest 2 / Quest Pro / Quest 3 / Quest 3S / Quest 3S Xbox Edition**（Quest Store 官方 Xbox App，2023-12 起）；手柄支持 Xbox 无线、8BitDo/GameSir/Backbone 及 **Sony DualSense**；建议 20 Mbps；当时覆盖 29 个国家/地区【官方：[Xbox Wire·Getting Started with XBOX Cloud Gaming](https://news.xbox.com/en-us/2025/12/19/getting-started-with-xbox-cloud-gaming/)、[Xbox Cloud Gaming 产品页](https://www.xbox.com/en-US/cloud-gaming)、[2023 Quest 3 公告](https://news.xbox.com/en-us/2023/12/13/play-xbox-game-pass-with-meta-quest-3-today/)、[Meta 帮助页](https://www.meta.com/help/quest/articles/in-vr-experiences/oculus-apps/xbox-cloud-gaming/)】。PICO 路径只能走 Android 浏览器或第三方封装（见第 6 节），且需受支持地区的账号与网络环境。
8. **Switch/PS5/PC 进头显的"零压缩"正路是官方 PICO 互联扩展坞，且已被多方独立证实为三路视频输入切换器**：官方发布稿措辞为"通过选配的 PICO 互联扩展坞，PICO Space Pro 支持 **DP、HDMI 或 USB-C 三路视频输入一键切换**，玩家可以把电脑、游戏主机和支持视频输出的掌机画面变成 4K 空间大屏"【官方稿：[人民邮电报/中国信息产业网 2026-12-03](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)】；网易/热点科技现场报道给出接线口诀"**电脑走 DP，主机走 HDMI，掌机走 USB-C**"、坞上实体键切换输入、有线大屏最高 **4K/90Hz/HDR10**、**扩展坞计划 2027 年初发货**、体验区实接 PS5【媒体：[网易 2026-12-03](https://www.163.com/dy/article/LD88RSV60511DG68.html)】；日本 MoguLive 规格表同样写明另售扩展坞"DisplayPort、HDMI、USB-C の 3 つの入力が可能"【媒体：[MoguLive 2026-12-02](https://www.moguravr.com/pico-new-vr-headset-pico-world/)】。B 站影视飓风已实测 **PC/PS5/Switch 三路同接**切换（[BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6)，经姊妹报告字幕调研），潮玩 VR 称坞可双设备供电、PS5 经坞拉满 4K 透传且 DualSense 反馈可用（[BV1Wg1ezYEuf](https://www.bilibili.com/video/BV1Wg1ezYEuf)）。
9. **在官方坞上市前，USB-C UVC 采集卡是今天就能用的 Switch/PS5 大屏方案**：仓库真机已核验 `CONFIG_USB_VIDEO_CLASS=y`、`android.hardware.usb.host` 与全套主机手柄 HID/keylayout【仓库实测：[`../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md`](../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md)】；MS2130 等免驱采集棒在 USB 3.0 协商成功时可输出无压缩 `YUY2 1080p60`，掉速 USB 2.0 则回落有损 `MJPEG`，并有 HDCP 黑屏、C 口单面导通需旋转 180°、廉价 PD 坞不支持 FRS 等坑【仓库实测：[`../../device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md`](../../device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md)】。Android 侧 UVC 技术底座成熟（开源库 `saki4510t/UVCCamera` 3,216★，面向非 Root Android 设备访问 UVC 摄像头）【社区：[GitHub](https://github.com/saki4510t/UVCCamera)】；厂商已有面向 Switch 的 1080p60/HDR/PD 供电采集卡产品【第三方线索：[JEYI](http://www.jeyi.com/ar/blogs/tech/video-capture-card)、[MS2109/MS2130 手册页](https://manuals.plus/yifanherong/ms2109-4k-usb3-0-2-0-type-c-video-capture-card-manual)；2026-12-04 复查时两页分别被 Cloudflare 人机验证与 Manuals+ Security check 拦截（WebFetch 均返回 403），**正文未能核实**，此类产品的具体参数以本仓库真机实测文档为准】。
10. **蓝牙手柄"内核就绪、体验看客户端"**：Space Pro 内核已编入 PlayStation/Sony/Nintendo/XPAD HID 驱动与 DualSense（`054c:0ce6/0df2`）、DS4、Xbox Series（`045e:0b12` 等）、Switch Pro（`057e:2009`）原生键位【仓库实测】；官方 PS/Xbox 客户端的 Android 版本门槛本机均满足。但普通蓝牙 HID 手柄只服务于 2D 串流/安卓游戏，**不提供 PICO 6DoF 空间位姿**；社区实测提示计算盒贴近金属机箱会影响蓝牙、第三方蓝牙键盘+接收器鼠标可用、DualSense 有线 OTG 可能把音频劫持到手柄耳机口【社区/仓库：[bili-space-pro.md](bili-space-pro.md)、[`../../../scripts/install-gaming-apks.sh`](../../../scripts/install-gaming-apks.sh)】。PICO 官方规格页与主流媒体规格表**均未列出蓝牙版本号**，未找到公开官方参数【待验证：[PICO 官方规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs)】。

---

## 详细发现

### 1. 问题分层：戴头显时的四类"联动"

佩戴 Space Pro 的联动需求可拆成四条互相独立的链路，选型时不应混为一谈：

| 链路 | 目标 | 技术本质 | 本报告结论 |
| :--- | :--- | :--- | :--- |
| **认证联动** | 戴头显时解锁 Mac / 1Password / 处理 iPhone | Apple 近距认证框架 + PAM + 镜像 | 官方机制优先，第三方 BLE 工具仅作补充且安全模型不同 |
| **显示联动** | 把 Mac/iPhone 画面搬进空间 | PICO Connect 多屏、iPhone Mirroring、浏览器 | 仓库文档已覆盖，本报告补官方版本前提 |
| **主机游戏联动** | PS5 / Xbox / Switch 画面与手柄进头显 | 网络串流（Remote Play/云游戏）**或** 视频输入（坞/UVC 采集） | 2026-12 时点：串流靠侧载安卓客户端，零延迟靠坞（2027 初）或采集卡（现在） |
| **输入联动** | 蓝牙手柄 / 键鼠 | Android HID / Bluetooth HIDP / USB OTG | 内核与键位已就绪，兼容性取决于客户端 |

一个关键判断：**认证链路应尽量复用 Apple 官方安全机制，不要用"存密码自动键入"类工具替代**；游戏链路则相反，Android 的开放性让侧载开源客户端成为 Space Pro 相对 Vision Pro 的实质优势，但要承担 APK 供应链维护责任。

### 2. Mac 自动解锁：Apple Watch 机制、安全边界与版本背景

#### 2.1 官方机制（Apple Platform Security 现行文档）

Apple 安全指南《Automatically unlock Apple devices》把 Watch 解锁 Mac、Watch 解锁 iPhone、Vision Pro 解锁 iPhone、iPhone 解锁 Watch 与 iPhone 镜像统一在一套协议下描述【官方：[中文页](https://support.apple.com/zh-cn/guide/security/sec6ab47ebfc/web)】：

- **密钥协商**：设备间先用低功耗蓝牙（BLE）建立连接；自动解锁关系启用时交换长期密钥，每次请求通过**相互认证的站对站（STS）协议**协商唯一临时会话密钥；STS 隧道在两台设备的 Secure Enclave 之间终止，没有 Secure Enclave 的 Mac 例外——隧道在内核中终止。
- **解锁密钥流程**：被解锁设备生成随机 **32 字节**解锁密钥经 STS 发给发起设备；目标设备用该密钥封装自己的**密码派生密钥（PDK）**并删除内存中的解锁密钥；随后发起新的 BLE 连接，**使用点对点无线局域网（peer-to-peer Wi-Fi）安全估算彼此距离**；距离与策略满足后，发起端把旧解锁密钥经 STS 回传，目标设备解密解锁记录、完成解锁，并生成新 32 字节密钥返回、用新密钥重新封装 PDK（密钥轮换）。
- **距离与状态策略**：Watch↔Mac/iPhone 测量距离需不超过 **2–3 米**；Vision Pro↔iPhone 约 1 米且要求光学检测到用户正注视 iPhone；除距离外还检查设备解锁态、佩戴/活动态、睡眠模式、最近解锁历史与 Face ID 可用状态。
- **锁定命令**：在 iPhone 上点"锁定 iPhone"后，Watch/Vision Pro 经 BLE 发锁定命令；iPhone 立即锁定且**不允许 Face ID 或其他设备解锁，下次必须输入 iPhone 密码**。
- **iPhone 镜像的身份固定**：镜像通知转发使用本地点对点协议交换加密身份并借助 iCloud 密钥端到端加密；首次启用输入 iPhone 密码时，Mac 的当前加密身份被记录、私钥保存在 Mac Secure Enclave；身份一旦变化（如 Mac 重装/密钥变更）通知不再转发到该 Mac。镜像的远程解锁使用与 Watch 解锁 iPhone 相同的协议，但**不需要安全测距**。

对 Space Pro 用户的直接含义：这套机制依赖的是**手腕上的 Watch** 与 Mac 之间的 BLE/Wi-Fi 直连，头显既不参与也不干扰；只要 Watch 保持手腕检测解锁态、不在睡眠专注、Mac 与 Watch 同账号 2FA 且蓝牙/Wi-Fi 开启，戴上头显后唤醒 Mac 仍可近距自动解锁，系统设置解锁/查看密码/装 App 时在 Watch 上**双击侧边键**批准。仓库 [`MAC_WATCH_1PASSWORD_UNLOCK.md`](../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md) 已给出开启路径、Internet Sharing 冲突、冷开机必须输密码等实操边界。

版本背景：Apple 支持的 iPhone 镜像文档（2026-10-15 发布）已出现 **macOS Tahoe 26** 与 **macOS 27** 的功能路径（如控制中心 `Command-4`、拖角缩放需 macOS 27+，新设置路径需 macOS Tahoe 26.4+）【官方：[Apple 120421](https://support.apple.com/zh-cn/120421)】，说明 2026 年 12 月当前 macOS 大版本已进入 27 系；Auto Unlock 与 Watch 解锁在这些版本上延续，具体开关位置以本机系统设置为准。

#### 2.2 第三方 BLE 接近解锁工具图谱

| 工具 | 检测原理 | 解锁/锁定模型 | 平台、价格与维护状态 | 安全评价 | 来源 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Apple 官方 Auto Unlock** | STS + BLE + P2P Wi-Fi 安全测距 + Secure Enclave | Watch 近距解锁/双击批准 | macOS + watchOS，免费，系统组件 | 强：密码学证明 + 密钥轮换 + 抗策略约束 | [Apple 安全](https://support.apple.com/zh-cn/guide/security/sec6ab47ebfc/web) |
| **Near Lock** | iPhone↔Mac BLE 信号强度（RSSI）+ 优化算法估距 | 离开锁定；回到范围可自动解锁或按键解锁；可选 Touch ID 确认；要求 macOS"睡眠后立即要密码" | iOS + Mac；PRO 付费（价格页未公开）；App Store 在架（[id886882252](https://apps.apple.com/cn/app/near-lock/id886882252)）；FAQ 仍引用 iOS 7 / macOS Sierra 素材，内容维护语境较旧 | 中：不绕过系统认证，但 RSSI 不抗中继/欺骗；iPhone 需后台常驻 | [nearlock.me/faq](https://nearlock.me/faq) |
| **ProximityLock** | 所选设备 BLE RSSI + Kalman 平滑 + 离开/返回双阈值迟滞 | 离开锁 Mac/启动屏保；返回可自动解锁（**辅助功能权限 + Keychain 存登录密码自动键入**，默认关）或仅提示；可跑 Shortcuts、Wi-Fi 地理围栏 | macOS 14+；v1.60.0（2026-10-28）；14 天试用后 **$14.99 买断**；Developer ID 签名公证；不在 App Store（用私有锁屏 API）；可监测 iPhone（免装 App）/Watch（需同 Apple Account）/Android（AltBeacon 广播 App） | 中偏弱（自动解锁档）：密码落 Keychain 并由辅助功能自动化输入，扩大凭据暴露面；其"离开自动锁定"档无此问题 | [proximitylock.app](https://proximitylock.app/) |
| **Unlox（原 MacID）** | 老牌 iPhone/Watch 接近 + Touch ID 解锁 Mac | 接近解锁 | 官网 [unlox.it](https://www.unlox.it/) 本次自动抓取 **403**，未能核实 2026 版本/价格/维护状态 | 待验证 | [unlox.it](https://www.unlox.it/) |
| **pam-watchid（开源）** | 调用 Apple `LocalAuthentication` 的 `LAPolicyDeviceOwnerAuthenticationWithBiometricsOrWatch` | 为 `/etc/pam.d/sudo_local` 提供 Watch 批准 `sudo` | [mostpinkest/pam-watchid](https://github.com/mostpinkest/pam-watchid) 90★，2026-09-19 仍推送；许可证为 The Unlicense（公有领域），源码可审 | 强：走 Apple 标准认证框架，不接触密码 | [GitHub](https://github.com/mostpinkest/pam-watchid) |

**工程建议**：Space Pro 工作流的默认组合应是"Apple 官方 Watch 解锁 Mac + 仓库 `spacepro-stay-awake.sh` 佩戴态 `caffeinate` 保活 + `pam_tid.so`/`pam-watchid` 处理 sudo"。第三方 RSSI 工具的独特价值是**检测源可以是 Android 手机或任意 BLE 信标**（ProximityLock 的 AltBeacon 路线），理论上可把"头显本身/计算盒"作为接近信标——但 Space Pro 是 Android 设备且与 Mac 之间已有 ADB/网络通道，更稳妥的做法是仓库已实现的**显式佩戴状态轮询**（`mProximityPositive` + `mWakefulness`）驱动保活，而不是再引入一条 RSSI  proximity 链路。若要使用 ProximityLock 类工具，建议只启用"离开自动锁定"，返回解锁仍交给 Apple Watch/Touch ID，避免开启 Keychain 密码自动键入。

### 3. 1Password 解锁链路的官方依据与头显端边界

- **Mac 桌面端 Watch 解锁**的官方前提与流程已在结论 4 给出【官方：[1Password Apple Watch Mac](https://support.1password.com/apple-watch-mac/)】。值得注意的硬件门槛是 **Secure Enclave**（1Password 文档列举 iMac Pro 2017+、MacBook Pro 2016 Touch Bar+、MacBook Air 2018+、Mac mini 2018+、Mac Studio 等），这与 Apple Auto Unlock 的设备要求共同决定了老 Mac 上该路径不可用。
- 1Password 另有 **Apple Watch App**（在手表上查看选定条目、一次性密码与 complication），要求 iPhone 端 1Password 已设置、Watch 设系统密码；文档发布日期 2026-08-17【官方：[Use 1Password on your Apple Watch](https://support.1password.com/apple-watch/)】。这意味着即使不看 Mac，也可在手腕上直接读 OTP（但敏感条目仍受手表解锁态保护）。
- **CLI/SSH 会话生命周期**（`op` 10 分钟空闲、12 小时硬上限、桌面锁定即吊销、Service Accounts 用于无人值守）以仓库 [`MAC_WATCH_1PASSWORD_UNLOCK.md`](../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md) 整理的官方策略为准，本报告不再重复。
- **头显端 1Password**：1Password 有 Android 客户端，理论上可侧载到 PICO OS 6（Android 16）作为 2D 应用运行；但本次未找到 1Password 官方关于在 PICO/无 GMS Android 设备上分发与生物解锁的说明，PICO 中国固件的 Google 服务状态也未在官方文档中核实 → **待验证**。在头显内需要凭据时，优先走 Mac 端 1Password（Watch 批准）经 PICO Connect 多屏操作，或用 iPhone Mirroring 访问 iOS 端 1Password（受 Face ID/手表边界约束，见下节）。

### 4. iPhone 的限制与 iPhone Mirroring 的正确用法

Apple 安全页对"Watch 解锁 iPhone"的条件描述非常具体，本质是把该功能限定为**口罩/遮挡场景的辅助路径**而非通用解锁：传感器需检测到口鼻遮挡、iPhone 需在 6.5 小时内用过其他方式解锁、Watch 需处于解锁且活动状态、距离 2–3 米、Watch 不能是就寝模式【官方：[Apple 安全](https://support.apple.com/zh-cn/guide/security/sec6ab47ebfc/web)】。XR 头显的面罩/遮光罩覆盖区域与口罩不同（双眼 + 鼻梁 + 部分脸颊），Face ID 的遮挡识别与注视/深度判定可能直接不满足，仓库实测结论是触发不稳定【仓库实测：[MAC_WATCH 文档第六节](../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md)】。此外两条硬边界不变：**Apple Pay 与 iPhone App 授权不能由 Watch 代 Face ID**；iCloud 钥匙串、银行/验证器等 Secure Enclave 保护内容仍需密码或 Face ID。

iPhone Mirroring 是当前最完整的"戴头显用 iPhone"方案，2026 年现行版本要点（[Apple 120421](https://support.apple.com/zh-cn/120421)，2026-10-15）：

- **系统要求**：Mac 需 macOS Sequoia 15+ 且为 Apple 芯片或 Apple T2；iPhone 需 iOS 18+ 并设置密码；一次只能配对一台 Mac 与一台 iPhone；**欧盟不可用**。
- **连接条件**：同一 Apple Account + 双重认证；蓝牙与 Wi-Fi 均打开；iPhone 处于锁定状态且在 Mac 附近（可充电 + 待机显示）；Mac 不能开启互联网共享、隔空播放或随航。
- **认证策略**：首次需在 iPhone 上输密码；之后可选"每次询问"（用 Mac 密码 / Mac Touch ID / Apple Watch 认证）或"自动认证"（用 Mac 密码启用后不再询问，但锁屏密码策略必须为"立即"）。
- **能力与限制**：可在 Mac 上用键鼠/触控板操作 iPhone App、收通知与实时活动、拖放文件、通用剪贴板/隔空投送、iPhone 音频经 Mac 播放；**镜像中无法访问 iPhone 相机、麦克风（含 Face ID）和电话**（电话需用 Mac 且开无线局域网通话）；部分流媒体高级视频受提供商策略限制；**解锁实体 iPhone 即停止镜像**，iPhone 保持锁定以防旁人窥屏；不活动后自动暂停。
- 一个对游戏场景重要的细节：Apple 文档明确"**无线游戏控制器应蓝牙连接 iPhone，而不是 Mac**"——若在 Mirroring 窗口里玩 iPhone 游戏并用手柄，手柄要配对到 iPhone。

在 Space Pro 工作流中，Mirroring 窗口可作为 PICO Connect 多屏之一悬浮在 Mac 空间屏旁，验证码/短信/审批在头显内完成，实体 iPhone 全程锁屏。

### 5. PS5 Remote Play：官方 App 与 chiaki/chiaki-ng 安卓生态现状

#### 5.1 官方 PS Remote Play 的安卓门槛（2026 现行）

Sony 官方页面列出的接收端与手柄要求【官方：[playstation.com/remote-play](https://www.playstation.com/en-us/remote-play/)，©2026】：

| 接收设备 | 系统门槛 | 手柄/输入 |
| :--- | :--- | :--- |
| Android 手机/平板 | **Android 9+** 可用屏幕触控 | Android 10+ 蓝牙 DUALSHOCK 4；**Android 12+ 蓝牙 DualSense**；Android 10+ 兼容 Backbone One PlayStation 版 |
| Android TV / Google TV | OS 12+，官方仅点名 Chromecast with Google TV（4K/HD）与 BRAVIA XR A95L | DualSense/DS4；但 Android TV 上 DualSense 的触觉/自适应扳机/音频/麦克风不支持，DS4 触控板/体感/灯条/震动可能不可用 |
| iPhone/iPad | iOS 14+ 触控/DS4；iOS 14.5+ 蓝牙 DualSense | — |
| Windows/Mac | 官方 App | DS4/DualSense/DualSense Edge（Mac 蓝牙分别需 macOS 11 / 11.3 / 13.3+；Windows 走 USB） |

网络要求宽带至少 **5 Mbps**，推荐 **15 Mbps** 以上；主机需最新系统软件；远程唤醒需 PS5/PS4 处于开机或休息模式并正确设置。页面脚注明确：**需要 PS VR/PS VR2 头显的游戏不能用 Remote Play**，且 PS Remote Play 不把 VR 头显列为接收设备。

对 Space Pro 的可行性判断：PICO OS 6 基于 Android 16【仓库实测：[`../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md`](../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md)】，版本门槛全部满足；内置浏览器为 Chromium M138 内核（仓库文档记录 `WebRouterActivity`）。中国版 PICO 固件是否预装/可装 Google Play 与官方 PS Remote Play 的 GMS 依赖，本次未取得官方说明；可行路径是侧载官方 APK 或使用开源客户端。仓库既有经验是官方 App"对非 Sony 官方手机外设直连校验较严格，往往更推荐 Chiaki / PXPlay"【仓库实测/社区经验：[`../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md`](../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md)】。

#### 5.2 chiaki 系客户端的 2026 年分发实况（本次 GitHub API 核查）

这是本报告发现的最需要kit 注意的生态变化：

- **原版 chiaki**：`thestr4ng3r/chiaki`（2,225★）GitHub 仓库已于 2021-03 归档，描述改为"Moved to https://git.sr.ht/~thestr4ng3r/chiaki"；GitHub 最后 Release `v1.3.0`（2020-10-18）附带 `Chiaki-v1.3.0-Android.apk`（约 8.4 MB）；Sourcehut 与 F-Droid（[`com.metallic.chiaki`](https://f-droid.org/packages/com.metallic.chiaki/)）仍提供构建，项目自述"所有相关功能已实现，视为完成、仅维护模式"【社区：[GitHub](https://github.com/thestr4ng3r/chiaki)、[Axixi fork README 引用的安装说明](https://github.com/Axixi2233/chiaki-android)】。
- **chiaki-ng（活跃继任）**：仓库已从 `streetpea/chiaki-ng` 迁移到组织 [`chiaki-ng/chiaki-ng`](https://github.com/chiaki-ng/chiaki-ng)（3,446★，AGPL-3.0，2026-11-14 推送），最新稳定版 **v1.10.1（2026-11-03）**，另有每周 canary。其 README 与安装文档声明的**官方下载渠道只有 GitHub Releases（稳定版资产为 macOS arm64 DMG、Windows MSYS2 安装包/便携包、Linux AppImage/Flatpak；旧版另含 macOS x64 DMG）、Flathub（`io.github.streetpea.Chiaki4deck`）、winget、Homebrew Cask**；文档明确 macOS 版要求 macOS 15+ Apple Silicon、Intel Mac 不再构建；并警告 `chiaki-ng.com` 等第三方下载站非项目运营【社区：[README](https://github.com/chiaki-ng/chiaki-ng)、[安装文档](https://chiaki-ng.github.io/chiaki-ng/setup/installation/)】。我通过 GitHub API 列出全部 **36 个** Release（`per_page=100` 单页即返回全部）的资产名，**Android APK 资产数为 0**；仓库内保留完整 `android/` Gradle 工程（含 `android/app`、`gradlew` 等），但 `.github/workflows/`（build-release、build-weekly、build-pr、build-switch 等共 21 个工作流）中没有 Android 构建/发布工作流。README 仍声称支持 Android 平台——合理解释是 Android 源码可自行构建或由社区 fork 发布预编译包，但**官方预编译安卓包在 2026-12 的主 Release 渠道处于缺位状态**（不排除 Discord/其他渠道有 nightly，列入待验证）。
- **安卓社区构建谱系**：
  - [`Axixi2233/chiaki-android`](https://github.com/Axixi2233/chiaki-android)（81★，2026-03 推送）：基于旧 chiaki 的"阿西西修改版"，提供汉化、**PS5 1080P60 HDR 显示**、PS4/PS5 震动（PS5 走手机马达/振动重定向）、虚拟控制器开关、触控板映射、竖屏、刘海填充；Release `250105`（2025-01-05）附 `chiaki-250105-axixi.apk`。B 站 UP"阿西西的日常"同时做 StarCore 被控端 + Moonlight 工具链（[BV1oP1vzxEoN](https://www.bilibili.com/video/BV1oP1vzxEoN)，经姊妹报告收录）。
  - [`SalamiTheMan/chiaki-ng-android-extended`](https://github.com/SalamiTheMan/chiaki-ng-android-extended)（12★，2026-01-17 创建并推送）：chiaki-ng v1.9.9 安卓专项 fork，主打 GLES 自定义 shader **Debanding**、手动码率最高 100,000 kbps、触屏触控板、按键重映射、陀螺仪、震动；README 顶部明确警告"**This fork has been completely vibecoded with the assistance of AI. Use at your own risk.**"；两个 Release（`v1.9.9.1`、`v1.9.9-extended`）资产均为 `app-debug.apk`（调试签名包）。**仓库 `scripts/install-gaming-apks.sh --chiaki-ng` 当前正是指向这个 fork 并允许 prerelease**——这是本报告对 kit 最重要的供应链发现之一。
  - [`gameblabla/chiaki-up`](https://github.com/gameblabla/chiaki-up)（8★）："Chiaki fork (Maintained for the newer Android devices)"，2026-01-04 一个 Release 附 `app-release.apk`；[`perroboc/chiaki-builds`](https://github.com/perroboc/chiaki-builds) 曾提供 GitHub Actions 非官方构建但已归档（2026-07）。
- **VR 信号**：chiaki-ng issue [#898 "Add VR (openxr) support"](https://github.com/chiaki-ng/chiaki-ng/issues/898)（2026-11-21 开放，正文"With 6DoF camera control. Already works on flat screen with meta quest 3s"）证明社区已在 Quest 3S（同为 Android 系头显）上把安卓版当**平面 2D 应用**跑通；issue [#750](https://github.com/chiaki-ng/chiaki-ng/issues/750)（2026-04-12 创建、2026-08-11 关闭）讨论 VR 中保持 chiaki 作为控制器。组织内 [`akira`](https://github.com/chiaki-ng/akira)（294★）与 [`akira-ounce`](https://github.com/chiaki-ng/akira-ounce) 则是反向路线——把 chiaki-ng 移植到 Nintendo Switch / Switch 2 做 PS Remote Play homebrew。

**在 Space Pro 上的落地形态**：侧载任一安卓 chiaki 构建后，它以普通 2D Android 应用窗口出现在 PICO 空间中（可经 [`chaixshot/Pico2DockAndroid`](https://github.com/chaixshot/Pico2DockAndroid) 类窗口形态改造或系统多窗管理放到 Dashboard 近距 dock——注意该工具针对 PICO 4/Neo3 的 APK 窗口状态改写，Space Pro/OS 6 兼容性待验证）；手柄经蓝牙或 USB-C OTG 连接，键位在 app 内映射；DualSense 完整触觉/自适应扳机在第三方客户端支持不一，商业应用 **PXPlay（原 PSPlay）** 主打 1080p60/HDR 与 DualSense USB-C OTG 完整特性（仓库脚本注释已记录，需从其官方 vendor/Play Store 获取，本报告未核实其 2026 年定价与对 Android 16 的兼容性）。

### 6. Xbox 云游戏 / 远程串流在 Android 头显上的可行性

#### 6.1 官方现状（2026-11 更新口径）

如结论 7 所述，Xbox Cloud Gaming 的设备与商业模式在 2026 年底已相当开放：Android 12+ 手机/平板用浏览器访问 `xbox.com/play`（Xbox Wire 把 Android 明确归入浏览器路径），VR 头显官方仅支持 Meta Quest 系列并通过 Quest Store 的 Xbox App【官方：[Xbox Wire 2025-12-19/2026-11-16 更新](https://news.xbox.com/en-us/2025/12/19/getting-started-with-xbox-cloud-gaming/)】。[Xbox 云游戏产品页](https://www.xbox.com/en-US/cloud-gaming)的 FAQ 把"VR headsets"与主机/PC/电视/手机/平板/掌机并列为受支持设备，并出现"XBOX on VR headsets"导航入口；完整设备清单链接指向 [Xbox 支持页 verified-devices](https://support.xbox.com/en-US/help/games-apps/cloud-gaming/verified-devices-for-xbox-cloud-gaming)（该页为 JS 单页应用，2026-12-04 复查 curl 仅得 2.9 KB 启动外壳、未取到正文，具体型号清单待浏览器复核）。Meta 官方帮助页《Learn about Xbox Cloud Gaming on Meta Quest》的页面标题确实存在（[链接](https://www.meta.com/help/quest/articles/in-vr-experiences/oculus-apps/xbox-cloud-gaming/)），但 2026-12-04 复查时 curl 得到 Meta Error 页、WebFetch 仅取到标题与截断标记，**正文未能核实**；Quest 2/Pro/3/3S 与 3S Xbox Edition 受支持这一结论由 Xbox Wire 2025-12 计费文与 2023-12 Quest 3 公告两篇官方稿独立证实。

计费上的新变化对用户很实际：**没有 Game Pass 也能玩**——免费广告会话（有限时长、先看广告）、按小时购买云时长（页面示例 10 小时 $3.99 / 25 小时 $7.99 / 50 小时 $11.99），Game Pass Essential/Premium/Ultimate 每月分别含 5/10/15 小时且月度时长不结转【官方：Xbox 产品页与 Xbox Wire】。网络建议至少 20 Mbps、优先有线或 5 GHz Wi-Fi/5G。地区方面 Xbox Wire 称已覆盖 29 个国家/地区（最新加入印度）；**中国大陆不在该文点名的支持地区内**，PICO 国行用户需自行准备受支持地区的 Xbox 账号与网络出口，实际地区检测以 `xbox.com/play` 为准（公开报告不展开代理配置；仓库 [`WIRELESS_AND_NETWORKING.md`](../../networking/WIRELESS_AND_NETWORKING.md) 已有 Tailscale/FlClash 等网络工具基线）。

#### 6.2 PICO 上的三条实操路径

1. **内置浏览器直接玩 `xbox.com/play`**：Space Pro 的 Chromium M138 空间浏览器满足现代 WebRTC 云游戏的内核要求；在空间窗口中以 2D 大屏运行，蓝牙 Xbox/DualSense 手柄由 Android HID 栈接管。风险点：xCloud 网页对浏览器特性（如某些编解码/Gamepad API）有检测，空间浏览器的 UA/窗口模式可能触发兼容提示；需真机验证。
2. **Better xCloud Android 封装**：[`redphx/better-xcloud-android`](https://github.com/redphx/better-xcloud-android)（523★，MIT 仓库，最新 `0.24.3-40` / 2026-11-07，APK 约 7.3 MB）是把 `xbox.com/play` 封装为原生 Android App 的增强壳：更小体积、更好性能/续航、更好震动、自动锁 60 Hz、支持自定义 userscript 与触屏控件。作者明确警告**只从官方仓库下载**，仿冒站 `betterxcloud.com` / `betterxcloud.net` 不可信；App 仍在测试，称稳定版 1.0 后才公开源码（当前 Release 直接提供 APK）。其上游 userscript [`redphx/better-xcloud`](https://github.com/redphx/better-xcloud) 的 README 明确列出支持平台包括"**Android, Android TV (including Meta Quest VR Headsets)**"，并能在 xCloud 网站上**启用 Xbox Remote Play**（1080p，甚至可串 Xbox 360 游戏）、提供类 Clarity Boost 的锐化与全游戏触屏控制器。注意 2026-11-06 作者提示网站迁移到 `play.xbox.com` 后需在网页内"Exit preview"回到 `xbox.com/play`，新版适配仍在开发。仓库 `install-gaming-apks.sh --better-xcloud` 已收录该目标（Release 资产 `com.redphx.betterxc_*.apk` 匹配 `\.apk$`、不允许 prerelease）。
3. **官方 Xbox Android App 远程玩自有 Xbox**：Xbox App 在 Android 上提供主机远程播放（Remote Play）与库管理；Xbox Wire 2026-12 文把 Android 的云游戏入口指向浏览器而非 App，但 App 的远程串流功能仍在。该路径要求家中有 Xbox 主机、同账号、网络条件；在 PICO 上侧载 Xbox App 的兼容性与登录/手柄表现**待真机验证**。

与 PS 路线的差异：Xbox 云游戏**不需要自有主机**（云端渲染，适合没有 Xbox 的用户），但有地区/订阅/时长门槛；PS Remote Play 与 chiaki 路线**必须自有 PS5/PS4** 且主机在线。两者在头显中都是 2D 平面大屏，不产生 VR 立体画面。

### 7. Switch 与其他主机：官方坞三路输入 vs UVC 采集卡

#### 7.1 官方 PICO 互联扩展坞（Connect Dock）——2027 年初的"原生大屏"答案

多来源交叉确认的事实：

- **官方定位与端口方向**：选配"PICO 互联扩展坞"提供 **DP / HDMI / USB-C 三路视频输入**，一键切换，把电脑、游戏主机、支持视频输出的掌机变成 4K 空间大屏【官方稿：[cnii/人民邮电报](https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html)】。注意这里的 DP/HDMI/USB-C 是**外部设备→坞→头显的输入方向**（头显充当空间显示器），不是把头显画面输出到外部显示器；这与常见"扩展坞=视频输出"的直觉相反，选型时不要买错。
- **现场接线与规格**：网易/热点科技报道"电脑走 DP，主机走 HDMI，掌机走 USB-C"，坞上实体键切换输入；PICO 给出的有线大屏规格最高 **4K@90Hz、HDR10**；体验区实接 PS5 与一台未具名掌机；**扩展坞计划 2027 年初发货**【媒体：[163](https://www.163.com/dy/article/LD88RSV60511DG68.html)】。
- **硬件形态（B 站实测，经姊妹报告字幕整理）**：独立小盒带主动风扇、专用迷你 DP 口连头显/计算盒、USB-C 供电口（官方 65W 头 + 编织线）、电源键与电量灯；面板含 DP/HDMI/USB-C 三路视频输入、一个连 PC 的 USB-C 数据线口、一个带眼镜图标的连计算盒口（附赠 USB-C 转 C 线，UP 称雷电协议）；可同时给 Space Pro 和主机供电；12-02 时潮玩 VR 称"还没公开发售"，PICO 商城存在商品页（[spu_id=7220354025936404535](https://mall.picoxr.com/cn/pc/product/pico?spu_id=7220354025936404535&channel=OfficalWebsite)）但 JS 渲染未取到价格【社区/媒体：[bili-space-pro.md](bili-space-pro.md) 来源 55、[烟橙w BV1jx1izcE2i](https://www.bilibili.com/video/BV1jx1izcE2i)、[潮玩 BV1Wg1ezYEuf](https://www.bilibili.com/video/BV1Wg1ezYEuf)】。
- **Switch 实测**：影视飓风在评测中把 **PC/PS5/Switch 三路同接**并演示实体键切换、DP 直连延迟几乎不可感（[BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6)）；笔吧评测室也提到可连手机/PC/PS5/NS（[BV15Y1izxEHD](https://www.bilibili.com/video/BV15Y1izxEHD)）。Switch 底座模式输出最高 1080p60，经坞 HDMI 接入即可在空间中放大；若遇黑屏按仓库经验在 Switch 设置中把电视分辨率手动锁定 1080p（Switch 一般无需关 HDCP）【仓库实测：[PITFALLS 第 263–270 行](../../device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md)】。
- **无坞直连**：映像同好会实测计算盒唯一 USB-C 口用 C-to-C 线可直连 iPhone/iPad/三星 DeX/手机/平板/掌机当大屏，但主机只有一个 C 口，不通过坞无法边充边连（[BV1LW1Cz1EpA](https://www.bilibili.com/video/BV1LW1Cz1EpA)）；仓库 [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](../../device-field-notes/MAC_THREE_DISPLAY_FIELD_REPORT.md) 记录了 Mac Studio 经坞接线的现场枚举结果（HDMI 时 Mac 枚举一块 3840×2160@30 物理屏 + 两块 4K90 互联虚拟屏；切 USB-C 后读到三块 3840×2160@90 虚拟屏、USB 10Gb/s）。

#### 7.2 UVC 采集卡方案（现在可用）

在坞发货前，或需要把相机/导播台/任意 HDMI 源接入时，HDMI→USB-C UVC 采集卡是成熟替代：

- **系统基线**：内核 `CONFIG_USB_VIDEO_CLASS=y` + `CONFIG_MEDIA_USB_SUPPORT=y` + `android.hardware.usb.host`，真机可用【仓库实测】。
- **选型与协商**：MS2130 方案 USB 3.0 采集棒（1080p60 无压缩 YUY2）性价比最高；注意低价款可能是 USB 2.0 或 C 口单面导通。仓库 `spacepro gaming uvc-check` 类检查与四条避坑规律（HDCP、插拔顺序、180° 翻转、PD FRS）已在 [`PITFALLS_AND_HARDWARE_BUGS.md`](../../device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md) 固化。
- **App 层**：Android 上 UVC 相机 App（USB Camera / CameraFi 等同类型）可拉流显示；技术库 [`saki4510t/UVCCamera`](https://github.com/saki4510t/UVCCamera)（3.2k★）是大量 App 的底座，虽 2021 年后低活跃但 API 稳定；也可考虑把 UVC 流接入自研 Spatial 窗口（见点子 2）。
- **主机侧设置**：PS5 需关闭 HDCP（设置→系统→HDMI→启用 HDCP）否则采集黑屏；Switch 锁 1080p；受 HDCP 保护的流媒体（Netflix/Apple TV）在免驱采集卡上必然黑屏。

#### 7.3 三条主机路线对比

| 维度 | 官方坞 DP/HDMI/USB-C 输入 | USB-C UVC 采集卡 | 网络串流（chiaki/PS Remote/Xbox） |
| :--- | :--- | :--- | :--- |
| 延迟/画质 | 硬件管线、不压缩不走网络，最高 4K90 HDR10（官方口径） | USB3 YUY2 1080p60 低延迟；USB2 MJPEG 发糊 | 依赖网络与编码；PS 官方移动档常见 1080p，chiaki fork 可手动高码率 |
| 可用时间 | **2027 年初发货**，12 月仅送测/商城页 | **现在即可** | 现在即可（侧载 APK） |
| 支持源 | PC(DP)/PS5·Switch(HDMI)/掌机(USB-C) 三路切换 + 双供电 | 任意 HDMI 源（PS5/Switch/相机/导播） | 仅对应生态主机/云 |
| 手柄 | 手柄可连主机（如 PS5 演示中 DualSense 操作 PS5）或连头显做 2D 映射 | 同左，手柄连头显经 Android HID | 手柄连头显（蓝牙/OTG），客户端映射 |
| 额外能力 | 可同时 DP-PCVR 直连（众测推进中） | 可做录制/推流/计算机视觉 | 可远程外网玩（需内网穿透/Tailscale） |

### 8. 蓝牙手柄与输入支持

- **内核与键位基线（仓库真机只读探测）**：`/proc/config.gz` 确认 `CONFIG_HID_PLAYSTATION=y` + `CONFIG_PLAYSTATION_FF=y`、`CONFIG_HID_SONY=y`、`CONFIG_JOYSTICK_XPAD=y`、`CONFIG_BT_HIDP=m`、`CONFIG_UHID=y`；`/system/usr/keylayout/` 存在 DualSense/Edge、DS4 全版本、Xbox Series/Xbox One 十个 profile、Switch Pro 的 VID/PID 映射；`/sys/bus/hid/drivers` 活跃注册 `playstation`、`sony`、`nintendo`、`hid-steam`、`logitech-hidpp-device` 等【仓库实测：[`../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md`](../../device-field-notes/PLAYSTATION_AND_BEYOND_VISION.md)】。
- **客户端版本门槛**：DualSense 蓝牙需 Android 12+（本机 16 满足）；DS4 蓝牙需 Android 10+；Xbox 云游戏官方支持 Xbox 无线手柄与多家第三方及 DualSense【官方：[PlayStation](https://www.playstation.com/en-us/remote-play/)、[Xbox Wire](https://news.xbox.com/en-us/2025/12/19/getting-started-with-xbox-cloud-gaming/)】。
- **配对与实操经验**：PICO 系统设置蓝牙配对第三方手柄/键鼠；B 站万小时办公用户建议"二/三模键鼠蓝牙连头显"，并提醒**计算盒贴近金属机箱会影响蓝牙**（[BV15616zTE1o](https://www.bilibili.com/video/BV15616zTE1o)）；赤峰飞人实测便宜蓝牙键盘 + 接收器鼠标可用、键盘抠像对第三方键盘同样生效（[BV1CWkyzXEt3](https://www.bilibili.com/video/BV1CWkyzXEt3)）。仓库 [`CONTROLLERS_AND_TRACKERS.md`](../../spatial-development/CONTROLLERS_AND_TRACKERS.md) 要求所有应用按"眼手 → 6DoF 手柄 → 普通手柄/键鼠"五层降级输入设计。
- **音频路由坑**：DualSense 经 USB-C OTG 直连时，Android 可能把 `STREAM_MUSIC` 劫持到手柄 3.5mm 音频设备，仓库提供 `scripts/spacepro-audio-doctor.sh` 与安装脚本提示；HoloVoice 文档记录过蓝牙麦克风触发 HFP/SCO 后立体声劣化为 16 kHz 单声道通话音质的问题——语音/翻译类应用在手柄或蓝牙耳机接入时必须复查 AudioManager 路由。
- **能力边界**：普通蓝牙手柄是标准 Android HID 设备，给 2D 串流/模拟器/安卓游戏用；PICO 自有 6DoF Space Controller 才有空间位姿与宽频触觉；PSVR2 Sense 手柄在通用 Android 上只能识别基础按键、无 6DoF 红外追踪（visionOS 26 才有 Sony 官方协同驱动）【仓库实测/对比：PLAYSTATION 文档第三节】。
- **蓝牙版本**：PICO 官方规格页（[中文](https://www.picoxr.com/cn/products/pico-space-pro/specs)）只列 Wi-Fi 6E/7 三频段与 Miracast/PCVR，未列蓝牙版本；Road to VR 规格表与 MoguLive 规格表同样未记载；仓库 [`IDEAS.md`](../../ecosystem/IDEAS.md) 提到真机支持 BLE 6.0 `android.hardware.bluetooth_le.channel_sounding` 测距能力（待进一步实测）。**蓝牙具体版本号未找到公开官方来源**。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| :--- | :--- | :--- | :--- |
| Apple 平台安全·自动解锁 Apple 设备 | https://support.apple.com/zh-cn/guide/security/sec6ab47ebfc/web | 页面发布 2026-01-28，访问 2026-12-04 | STS 互认证、BLE 建连、P2P Wi-Fi 测距、32B 密钥轮换、2–3 m、Watch 解锁 iPhone 的 6.5 h 与遮挡条件、Apple Pay 不可代签、iPhone 镜像身份固定 |
| Apple 支持 120421·iPhone 镜像：通过 Mac 使用 iPhone | https://support.apple.com/zh-cn/120421 | 2026-10-15 | macOS 15+/Apple/T2、iOS 18+、同账号 2FA、BT/Wi-Fi、相机麦克风 Face ID 不可用、解锁即断开、欧盟不可用、手柄连 iPhone、认证方式 |
| 1Password Support·Use your Apple Watch to unlock 1Password on your Mac | https://support.1password.com/apple-watch-mac/ | 2026-08-17 | macOS Catalina 10.15+ 且 Secure Enclave Mac；Settings→Security→Unlock using Apple Watch；双击侧边键；Watch 锁定/睡眠/密码超时回退 |
| 1Password Support·Use 1Password on your Apple Watch | https://support.1password.com/apple-watch/ | 2026-08-17 | Watch App 查看选定条目/OTP complication；需 Watch 密码 |
| PlayStation 官方·PS Remote Play | https://www.playstation.com/en-us/remote-play/ | ©2026，访问 2026-12-04 | Android 9/10/12 手柄门槛、5/15 Mbps、Android TV 设备限制、VR 游戏排除、各平台手柄版本 |
| Xbox Wire·Getting Started with XBOX Cloud Gaming | https://news.xbox.com/en-us/2025/12/19/getting-started-with-xbox-cloud-gaming/ | 2025-12-19，更新 2026-11-16 | 三档 Game Pass 云时长 5/10/15 h、付费时长/广告免费层、Android 12 浏览器、Quest 全系 VR、手柄含 DualSense、20 Mbps、29 地区 |
| Xbox·Cloud Gaming 产品页 | https://www.xbox.com/en-US/cloud-gaming | 访问 2026-12-04 | VR headsets 列入支持设备；$3.99/10 h 等时长包；广告免费会话 |
| Xbox Wire·Xbox Game Pass on Meta Quest 3 | https://news.xbox.com/en-us/2023/12/13/play-xbox-game-pass-with-meta-quest-3-today/ | 2023-12-13 | Quest 3 官方 Xbox Cloud Gaming App 上线 |
| Meta Help·Xbox Cloud Gaming on Meta Quest | https://www.meta.com/help/quest/articles/in-vr-experiences/oculus-apps/xbox-cloud-gaming/ | 访问 2026-12-04（curl 返回 Error 页、WebFetch 仅得标题） | 页面标题确认存在；正文**未能核实**，Quest 机型清单以两篇 Xbox Wire 官方稿为准 |
| Xbox 支持·Verified devices for Xbox Cloud Gaming | https://support.xbox.com/en-US/help/games-apps/cloud-gaming/verified-devices-for-xbox-cloud-gaming | 访问 2026-12-04（仅得 JS 启动外壳） | 官方设备/浏览器/手柄清单，待浏览器复核 |
| GitHub·redphx/better-xcloud-android | https://github.com/redphx/better-xcloud-android | v0.24.3 2026-11-07 | 安卓 xCloud 增强壳 523★、APK、仿冒站警告、源码 1.0 后公开 |
| GitHub·redphx/better-xcloud（userscript） | https://github.com/redphx/better-xcloud | 访问 2026-12-04 | 支持 Android/Android TV 含 Meta Quest；网页启用 Remote Play 1080p、触屏、锐化 |
| GitHub·chiaki-ng/chiaki-ng | https://github.com/chiaki-ng/chiaki-ng | v1.10.1 2026-11-03；推送 2026-11-14 | 活跃继任 3,446★；官方 Release 仅桌面资产、无 Android APK（API 核查）；警告仿冒下载站 |
| chiaki-ng 文档·Installation | https://chiaki-ng.github.io/chiaki-ng/setup/installation/ | 页脚标注更新 2026-11-03 | 官方渠道 GitHub/Flathub/winget/Homebrew；macOS 需 15+ Apple Silicon、Intel 不再构建；警告 chiaki-ng.com 仿冒站 |
| chiaki-ng issue #898·Add VR (openxr) support | https://github.com/chiaki-ng/chiaki-ng/issues/898 | 2026-11-21 | Quest 3S 平面可跑；6DoF/OpenXR 为需求 |
| GitHub·thestr4ng3r/chiaki | https://github.com/thestr4ng3r/chiaki | 归档 2021-03；最后 Release 2020-10 | 原版转 sr.ht；v1.3.0 Android APK；维护模式 |
| F-Droid·Chiaki (com.metallic.chiaki) | https://f-droid.org/packages/com.metallic.chiaki/ | 访问 2026-12-04 | 旧 chiaki 安卓官方分发渠道之一 |
| GitHub·Axixi2233/chiaki-android | https://github.com/Axixi2233/chiaki-android | APK 2025-01-05；81★ | 汉化/PS5 1080p60 HDR/震动/竖屏 fork |
| GitHub·SalamiTheMan/chiaki-ng-android-extended | https://github.com/SalamiTheMan/chiaki-ng-android-extended | 2026-01-17；12★ | AI vibecoded 安卓扩展；debanding/高码率；仅 debug APK；kit 脚本当前指向 |
| GitHub·gameblabla/chiaki-up | https://github.com/gameblabla/chiaki-up | 2026-01-04；8★ | 面向新安卓设备的 chiaki 维护 fork |
| GitHub·mostpinkest/pam-watchid | https://github.com/mostpinkest/pam-watchid | 推送 2026-09-19；90★ | PAM 模块经 LocalAuthentication 用 Watch 批准认证 |
| Near Lock 官方 FAQ | https://nearlock.me/faq | 访问 2026-12-04 | iPhone+Mac BLE RSSI 接近锁/解锁、PRO、BLE 要求、后台常驻 |
| Near Lock·App Store | https://apps.apple.com/cn/app/near-lock/id886882252 | 访问 2026-12-04 | 应用仍在架 |
| ProximityLock 官网 | https://proximitylock.app/ | v1.60.0 2026-10-28 | macOS 14+、BLE 多设备、$14.99 买断、Keychain 密码自动解锁、公证、Shortcuts |
| Unlox 官网（原 MacID） | https://www.unlox.it/ | 访问 2026-12-04 返回 403 | 老牌 Watch/iPhone 接近解锁；现状待验证 |
| 人民邮电报/中国信息产业网·PICO Space Pro 发布稿 | https://www.cnii.com.cn/rmydb/202612/t20261203_772806.html | 2026-12-03（发稿 13:46） | 坞 DP/HDMI/USB-C 三路输入一键切换官方措辞；100 Gbps（10 条 10Gbps 通道聚合、线径 4.2 mm）定制光纤线、链路时延 <10 µs；256GB ¥15,999、首发前五日每天限量 1000 台价 ¥13,499；Smartype；900+ 应用；PICO 互联 Win/Mac；海外 2027 陆续发售（512GB ¥17,499 见网易稿与 Road to VR） |
| Road to VR·Pico Space Pro launch date, specs, price | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ | 2026-12-02 | 发布/价格（消费 ¥15,999/17,499，企业 ¥25,000/26,000）、规格表、海外 2027、Wi-Fi 6E/7、100 W USB-C |
| 网易/热点科技·PICO Space Pro 发布报道 | https://www.163.com/dy/article/LD88RSV60511DG68.html | 2026-12-03 | 坞"电脑 DP/主机 HDMI/掌机 USB-C"、实体键切换、4K90 HDR10、2027 初发货、PS5+掌机现场演示；两档定价 15999/17499 元、首销 13499/14999 元（首销赠手柄，手柄标价 ¥699）；光纤线 100 Gbps（该文端到端延迟口径为 <10 ms；<10 µs 为 cnii 稿的链路时延口径） |
| MoguLive·PICO Space Pro 发表 | https://www.moguravr.com/pico-new-vr-headset-pico-world/ | 2026-12-02 | 独立确认坞 DP/HDMI/USB-C 三输入、PICO OS 6、中国 12-02 开售、日元换算价 |
| PICO 官方·Space Pro 规格页 | https://www.picoxr.com/cn/products/pico-space-pro/specs | 访问 2026-12-04 | 骁龙至尊空间计算处理器、USB-C 100 W/PD 3.1/QC4、Wi-Fi 6E/7、选配 6DoF 手柄；未列蓝牙版本与坞 |
| PICO 商城·互联扩展坞商品页 | https://mall.picoxr.com/cn/pc/product/pico?spu_id=7220354025936404535&channel=OfficalWebsite | 访问 2026-12-04（JS 未取价） | 坞 SKU 存在性 |
| GitHub·saki4510t/UVCCamera | https://github.com/saki4510t/UVCCamera | 最后推送 2021-12；3,216★ | 非 Root Android UVC 摄像头访问库 |
| JEYI·Video Capture Card for Switch | http://www.jeyi.com/ar/blogs/tech/video-capture-card | 访问 2026-12-04（Cloudflare 人机验证，curl 与 WebFetch 均未取得正文） | 原引 Switch 采集卡 1080p60/HDR/PD 供电厂商方案；**正文未能核实**，仅保留为线索，参数以仓库实测为准 |
| Manuals+·MS2109/MS2130 USB3 Type-C 采集卡手册 | https://manuals.plus/yifanherong/ms2109-4k-usb3-0-2-0-type-c-video-capture-card-manual | 访问 2026-12-04（站点 Security check 拦截，WebFetch 403） | URL 标题指向 MS2109/MS2130 4K USB3.0/2.0 Type-C 采集卡手册；**正文未能核实**，MS2130 规格以仓库真机文档为准 |
| B 站·影视飓风 Space Pro 评测 | https://www.bilibili.com/video/BV1Sv1CzTEX6 | 2026-12 | PC/PS5/Switch 三路同接坞切换实测（经姊妹报告字幕调研） |
| B 站·潮玩VR 全球首发完整体验 | https://www.bilibili.com/video/BV1Wg1ezYEuf | 2026-12-02 | 坞三路+双供电+PS5 4K 透传+DualSense 反馈；当时未公开发售 |
| B 站·烟橙w 配件 FOV 首发评测 | https://www.bilibili.com/video/BV1jx1izcE2i | 2026-12-02 | 官方坞接线全流程、风扇/迷你 DP/供电/数据线细节 |
| 本仓库·bili-space-pro 调研 | ../../research/claude-sweep/bili-space-pro.md | 2026-12-04 | 260+ B 站视频与 60+ 字幕的系统整理、坞与串流证据索引 |
| 本仓库·MAC_WATCH_1PASSWORD_UNLOCK | ../../MAC_WATCH_1PASSWORD_UNLOCK.md | 2026-12-04 | 本机 Watch/1Password/op/PAM/佩戴保活实测配置 |
| 本仓库·PLAYSTATION_AND_BEYOND_VISION | ../../PLAYSTATION_AND_BEYOND_VISION.md | 2026-12-04 | 真机内核 HID/UVC/keylayout 基线与三条主机路径 |
| 本仓库·PITFALLS_AND_HARDWARE_BUGS | ../../PITFALLS_AND_HARDWARE_BUGS.md | 2026-12-04 | MS2130/HDCP/PD FRS 等实战坑 |
| 本仓库·install-gaming-apks.sh | ../../scripts/install-gaming-apks.sh | 2026-12-04 | 串流 APK 侧载目标与校验逻辑（含 chiaki-ng 指向 Salami fork） |

---

## 可落地的点子（按价值排序）

### 点子 1（最高价值，S/M）：把 `install-gaming-apks.sh` 升级为"可验证的安卓串流客户端供应器"

- **痛点**：本次核查发现 kit 的 `--chiaki-ng` 目标指向一个 12★、作者自述 AI  vibecoded、只发 `app-debug.apk` 的 fork，而上游 chiaki-ng 官方 Release 已无 Android APK；普通用户无法判断该装哪个 PS 客户端。
- **做法**：
  1. 为每个目标增加**维护状态元数据**（上游仓库 stars/最近推送/Release 新鲜度/是否 debug 签名/许可证），`--list` 输出"官方渠道 / 社区 fork / 商业应用"三档与风险标签；
  2. chiaki 路线改为多通道：优先 F-Droid `com.metallic.chiaki`（旧但签名与构建可追溯）与 `Axixi2233/chiaki-android`（中文/PS5 HDR）的 Release APK + SHA-256；chiaki-ng 安卓版提供**本地源码构建指引**（`android/` Gradle + NDK）或在 kit 内加一个 GitHub Actions 工作流定期从 `chiaki-ng/chiaki-ng` main 构建签名 APK（可放独立 `pico-space-pro-kit` release，明确非官方）；
  3. 所有 APK 安装前校验签名证书指纹与 SHA-256，拒绝 `app-debug` 包除非显式 `--allow-debug`；
  4. 新增 `--xcloud` 已由 better-xcloud 覆盖，补充 `--xcloud-browser-check`（用 adb 启动内置浏览器到 `xbox.com/play` 并抓 logcat/WebRTC 状态的诊断脚本）。
- **所需能力**：Bash/Python、GitHub API、APK 签名校验（`apksigner`/`keytool`）、adb、Gradle/NDK 构建常识。
- ** effort**：M（1–2 天）。

### 点子 2（高价值，M/L）：NetSight MR 扩展为"空间信号源与串流控制台"

- **做法**：在 NetSight 的 LAN 扫描/ONVIF 能力上增加信号源面板：聚合 ① 官方坞三路输入状态（DP/HDMI/USB-C，需通过系统 Intent/`dumpsys` 或坞配套 App 探测，若官方无 API 则先做"人工标记 + 实体键切换提示"）；② USB UVC 设备枚举（`UsbManager` + UVCCamera 库）与协商速率（USB 3.0/2.0、YUY2/MJPEG）；③ 局域网内 PS5（chiaki 注册状态/主机 IP）、Xbox、Sunshine/Moonlight 主机、PICO Connect 会话；④ 每个信号源一张空间卡片，显示分辨率/刷新率/HDCP 风险/延迟，一键拉起对应客户端（chiaki/better-xcloud/浏览器/Moonlight）或提示"按坞实体键切到 HDMI"。结合 `mProximityPositive` 佩戴态，戴上头显自动展开控制台。
- **差异化**：这是 Vision Pro 生态做不到的（无 USB Host UVC、无自由侧载、无坞输入），且直接命中 B 站测评中"DP_IN 多路 + 座舱同屏"的高粘性场景（DCS/赛车/直播监看）。
- **所需能力**：Kotlin Spatial Compose、Android USB Host/UVC、mDNS/端口扫描、adb/本地 daemon、Spatial SDK 窗口与卡片。
- **effort**：L。

### 点子 3（高价值，S/M）：`spacepro cross-device doctor` 一键体检脚本（Mac + 头显双端）

- **做法**：新增 `scripts/cross-device-doctor.sh`：
  - Mac 端：检查 `defaults`/系统设置中 Watch 解锁开关状态（只读）、`pmset -g assertions`、1Password 桌面进程与 `op` 会话、`~/.ssh/config` 的 1Password Agent socket、`/etc/pam.d/sudo_local` 是否含 `pam_tid`/`pam_watchid`、`spacepro-stay-awake` LaunchAgent 是否加载；
  - 头显端（adb）：列出已配对蓝牙 HID 设备（`dumpsys bluetooth_manager`）、已连接 USB 设备与 UVC 类、已安装的 chiaki/better-xcloud/Moonlight/PS Remote 包名与版本、音频路由（`dumpsys audio` 中 STREAM_MUSIC 设备）、`dumpsys power` 佩戴状态；
  - 输出一份脱敏的 Markdown 体检报告与修复建议（不自动改系统）。
- **所需能力**：Bash、macOS `pmset`/`launchctl`/`scutil`、adb、Android dumpsys。
- **effort**：S。

### 点子 4（中高价值，M）：GazeDrop 增加"验证码/通知安全投递"模式

- **做法**：GazeDrop 已有 X25519 直传、Go daemon（`:9499`）与 gaze 交互。增加一类"短时验证码/2FA 中转"载荷：Mac 端助手读取（用户授权的）1Password/iPhone Mirroring 通知中的验证码，经 E2EE 通道投到头显内的 GazeDrop 空间卡片或 HoloVoice 字幕位，用户 gaze/捏合确认后自动复制到头显当前输入框；全程不落盘、不进日志、单次有效、过期销毁。反向支持把头显内语音/文字经 GazeDrop 发到 Mac 剪贴板。
- **安全边界**：必须用户逐条确认、默认不自动读取通知、不传输密码/主密码/Secret Key；与 1Password 的 Watch 解锁链路互补而非替代。
- **所需能力**：Go daemon、Kotlin Spatial Compose、端到端加密、macOS 通知/剪贴板权限、与 HoloVoice 的字幕 UI 复用。
- **effort**：M。

### 点子 5（中价值，M）：HoloVoice / Persona / Buffin / OpenLark 客户端的"免认证 + 手柄/键盘全导航"评审与适配

- **做法**：
  - 统一接入仓库已有的五层输入降级，确保所有空间客户端在**无 6DoF 手柄、只有蓝牙手柄/键盘**时可完整操作（Android 焦点导航 + KeyEvent/Generic MotionEvent 映射 + 手柄按键到 gaze 确认/返回的映射）；
  - HoloVoice 增加音频路由拓扑面板（A2DP vs HFP/SCO、DualSense 音频劫持、USB DAC），翻译/会议场景自动避开 16 kHz HFP 单声道；用手柄扳机快速重钉说话人锚点（CONTROLLERS 文档已规划）；
  - Buffin/Persona 的 Mac 侧工作台复用 Watch 解锁 + stay-awake 保活，头显侧 3D Diff/拓扑窗支持蓝牙键盘快捷键；
  - OpenLark 客户端把 Lark 验证码/审批/@mention 做成空间通知卡片，与 iPhone Mirroring 形成"Mac 端处理手机事务、头显端处理 Lark 事务"的分工。
- **所需能力**：Compose/Spatial SDK、Android AudioManager/Bluetooth profile、手柄输入映射、olk/MCP 集成。
- **effort**：M（跨项目协调，可先做评审清单与共用输入库）。

### 点子 6（中价值，S/M）：Neon Coaster 座舱 MR 变体 + 标准手柄双输入 + Vibe Lab 打包

- **做法**：Neon Coaster 增加"座舱模式"：房间扫描后把过山车/载具座舱锚定在真实桌面区域，支持蓝牙手柄（摇杆/扳机）与 PICO 6DoF 双 profile；营销与演示上与官方坞的 Switch/PS5 大屏同屏（DanFang DCS 座舱 + 原生 App 同屏已验证该场景热度）；按 Vibe Lab/空间小游戏路线打包，支持手势无手柄启动（首发用户未必有手柄——首销礼包含手柄但常规 SKU 需另购 ¥699）。
- **所需能力**：Unity/WebXR、OpenXR action bindings、MR 房间锚点、手柄映射、商店打包。
- **effort**：M。

### 点子 7（生态/内容，S）：公开《PICO Space Pro 跨设备联动实测手册》与检测脚本

- **做法**：把本报告的来源与 `cross-device-doctor` 输出整理成仓库文档（本报告即研究底稿），在 B 站/知乎/掘金发"戴头显解锁 Mac + PS5/Xbox/Switch 全链路"实测系列，标题对齐已验证的高流量关键词（chiaki、采集卡、扩展坞、Apple Watch 解锁）；所有结论区分官方/实测/待验证，建立可信度差异化（同类内容多为视频口播、缺来源）。
- **所需能力**：文档、脚本、真机录制。
- **effort**：S。

### 值得复刻/开源的候选（clone candidates）

1. **开源"离开锁定"BLE 守护器（macOS）**：只做 BLE 接近检测 + 离开锁定/Shortcuts，返回解锁交给 Apple 官方 Watch/Touch ID，不存密码；对标 ProximityLock 的锁定部分但开源、安全模型更干净。API：CoreBluetooth；价格：免费开源。
2. **chiaki-ng Android 签名构建 CI + PICO/Quest 适配层**：自动构建上游安卓工程并发布带 SHA-256 的 APK，附 PICO 空间窗口/手柄映射补丁；对标 SalamiTheMan  debug fork 与 Axixi 改版，但解决可追溯性。API：GitHub Actions/Gradle/NDK；价格：免费（AGPL-3.0）。
3. **PICO/Android 空间 UVC 大屏 App**：MS2130 低延迟拉流 + 空间窗口 + 信号 OSD（分辨率/速率/HDCP 提示）+ 手柄/触控，对标 USB Camera Pro/Noir 的空间化版本。API：UVCCamera/Android USB Host + PICO Spatial SDK；价格：免费 + 付费高级功能（录制/多源）。
4. **Xbox 云游戏 PICO 适配壳**：基于 Chromium/WebView 封装 `xbox.com/play`，加手柄映射、分辨率/码率参数、60 Hz 锁帧与空间窗口；与 better-xcloud 差异化在 PICO 空间交互与眼动。API：Android WebView/Gamepad API；价格：免费开源或捐赠。

---

## 对现有项目的启示

- **pico-space-pro-kit CLI / 脚本**：
  - `scripts/install-gaming-apks.sh` 的 `--chiaki-ng` 目标（`SalamiTheMan/chiaki-ng-android-extended`，仅 `app-debug.apk`、AI 生成声明、12★）应加供应链风险标签并补充 F-Droid/Axixi/自建通道（点子 1）；`--better-xcloud` 目标活跃可信（523★、2026-11 仍更新），可保留并增加 `play.xbox.com` 预览退出提示；
  - `scripts/spacepro-stay-awake.sh` 已实现佩戴态保活（默认 20 s 轮询 / 45 s TTL），与 [`MAC_WATCH_1PASSWORD_UNLOCK.md`](../../getting-started/MAC_WATCH_1PASSWORD_UNLOCK.md) 第五节的参考脚本（20 s/35 s）参数不一致，建议文档互相指向并统一默认值；可把本报告点子 3 的 `cross-device-doctor` 纳入 `cmd/` Go CLI 的 `spacepro cross-device` 子命令；
  - CLI 的 `gaming uvc-check`、`audio-doctor` 已有真机基础，建议把"蓝牙已配对手柄清单 + 音频路由设备"并入体检。
- **GazeDrop**：新增验证码/通知安全投递模式（点子 4），复用 X25519 与 gaze 确认；其 `:9499` daemon 可增加 Mac 端通知读取桥（用户授权、单次有效）。
- **HoloVoice**：优先做蓝牙音频路由审计（HFP/SCO 16 kHz 坑已有记录）与手柄快捷交互；在"戴头显开会/翻译"场景，Apple Watch 解锁 Mac + Mirroring 处理手机验证码的链路可写进其使用文档。
- **NetSight**：信号源控制台是最自然的产品扩展（点子 2），把 DP_IN/坞/UVC/LAN 串流主机统一成空间卡片；与 OptiScan 光鉴扫描器定位互补。
- **Neon Coaster / 空间小游戏**：补标准蓝牙手柄 profile 与座舱 MR 变体（点子 6）；首发用户手柄拥有率不确定，必须眼手可完整玩；借坞三路输入做"主机画面 + 游戏座舱"同屏演示素材。
- **Persona / Buffin / OpenLark 客户端**：Mac 侧 agent 工作台依赖的解锁/保活链路已有文档与脚本支撑，应在各自 README 中链接 `MAC_WATCH_1PASSWORD_UNLOCK.md`；头显客户端统一手柄/键盘焦点导航；OpenLark 可承接 Lark 验证码/审批的空间通知，减少摘头显。
- **UI/UX 与交互评审角度**：所有跨设备联动功能应遵循"零摘头显"目标——认证状态（Watch 已解锁/1Password 已锁/手柄已连/信号源当前输入）要在空间 UI 中有非阻断的状态胶囊；任何需要物理按键（坞实体切换、Watch 双击、C 口翻转）的步骤都要在首次使用引导中用空间动画演示，并在 `待验证` 清单中跟踪固件变化。

---

## 待验证

1. **PICO Space Pro 蓝牙版本与完整 profile**：官方规格页、Road to VR、MoguLive 均未列；需真机 `adb shell dumpsys bluetooth_manager` 与官方用户手册核实（仓库 IDEAS 提到 BLE 6.0 channel sounding 能力）。
2. **官方互联扩展坞的价格、正式发售日期、DP/USB 版本与带宽、供电功率**：媒体称 2027 年初发货，商城页 JS 未取到价格；需在 PICO 商城/京东 SKU 与公测问卷后续核实；坞的 USB-C 输入是否原生支持 Switch 本体直连（还是必须经 Switch 底座/便携坞 HDMI）需真机测试。
3. **官方 PS Remote Play / Xbox Android App 在 PICO OS 6 国行固件上的安装与运行**：是否依赖 GMS、侧载后登录与手柄/音频表现、是否有设备校验；需真机 ADB 安装实测。
4. **`xbox.com/play` 在 PICO 内置 Chromium M138 空间浏览器中的实际表现**：WebRTC 编解码、Gamepad API、全屏/空间窗口、地区检测与账号区域要求；Better xCloud APK 在 OS 6 上的窗口形态与震动。
5. **chiaki-ng 安卓官方构建渠道**：主 Release 无 APK 已由 API 核查，但 Discord/nightly/其他组织仓库是否提供签名安卓包需进一步确认；SalamiTheMan debug fork 的可复现构建与安全审计；Axixi fork 基于旧 chiaki 对 PS5 新固件的兼容性。
6. **Unlox（原 MacID）2026 年维护状态与价格**：官网自动访问 403，需浏览器或 App Store 核实。
7. **1Password Android 版在 Space Pro（无 GMS 国行固件）的分发与解锁方式**（是否支持头显生物/是否必须经 Mac 端）。
8. **Reddit/论坛一手用户经验**：本环境 `reddit.com/*.json` 返回 403、RSS 端点 404，未能采集 r/PICO、r/PSRemotePlay、r/xcloud 的最新帖子；建议后续用浏览器或已登录会话补充"PICO + chiaki/xCloud"实测帖。
9. **ProximityLock 自动解锁（Keychain 密码 + 辅助功能）在 macOS 27 上的兼容性与权限流程**；Near Lock 在最新 macOS 的后台/蓝牙行为。
10. **Meta Quest 官方 Xbox App 与 PICO 侧载 Android Xbox App 的功能差异**，以及 Xbox 自有主机 Remote Play 在 PICO 上的端到端延迟。
11. **Pico2DockAndroid 等窗口形态改造工具对 PICO OS 6 / B3110 的兼容性**（其 README 明确面向 PICO 4 / Neo 3）。
12. 本报告引用的 B 站视频细节来自姊妹报告 `bili-space-pro.md` 的字幕/评论调研，关键结论（影视飓风三路 Switch 实测、潮玩 PS5 4K 透传）建议在拿到真机 + 官方坞后复现验收（8 个视频的 BV 号、标题、UP 主与发布日期已于 2026-12-04 经 B 站官方 API 全部核对存在）。
13. **被反爬/错误页拦截的来源正文复核**：JEYI 采集卡博客（Cloudflare 验证）、Manuals+ MS2109/MS2130 手册（Security check）、Meta Help Xbox 页（curl Error 页、WebFetch 仅标题）在 2026-12-04 自动核查中均未取得正文，相关引用已降级为线索并标注"未能核实"；需用 ego-browser/浏览器或已登录会话复核后再恢复为正式来源。
