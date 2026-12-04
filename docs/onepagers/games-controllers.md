# 游戏与手柄一页通：PS/Switch 手柄 · 串流游戏 · 无手柄可玩

> 整理日期：**2026-12-05**。适用设备：PICO Space Pro（代号 B3110，PICO OS 6.3 / Android 16）。
> 证据口径：固件驱动与按键映射文件为 2026-12-04 真机只读核验；手柄物理配对、逐键、震动、延迟与串流闭环在硬件专场验收前一律标 **待实测**——不把「系统里有驱动」说成「手柄实测能用」。事实来源随文标注为本仓文档或官方/上游链接。

## 一、先看结论

- **最少要求**：头显 + 一个主流蓝牙手柄（PS5 DualSense、Switch Pro、Xbox 任一，固件均已内置驱动和按键映射）；要玩 PS5/PS4 串流，还需要一台开机的主机和同一局域网。来源：[手柄兼容矩阵](../CONTROLLER_COMPAT_MATRIX.md) §1–2。
- **推荐组合**：
  - 有 PS5/PS4 → **DualSense（蓝牙或 USB-C 有线）+ Chiaki**（免费开源，仓内脚本一键侧载）；要完整 DualSense 触控板/自适应扳机/震动选付费 **PXPlay**。来源：[PlayStation 与 Beyond Vision](../PLAYSTATION_AND_BEYOND_VISION.md) §1.2。
  - 想把 Switch/PS5/笔记本/相机当**零延迟随身巨幕** → 几十元的 **MS2130 USB-C 采集棒**直连计算盒，离线环境也能用；官方 PICO 互联扩展坞预计 2027 年初才发货、价格未公布。来源：[坞指南](../DOCK_AND_DISPLAY_GUIDE.md) §1。
  - 玩 **PCVR / PC 大作** → 官方 **PICO Connect**（多虚拟屏、高码率、眼动注视点渲染）或开源 **ALVR**；普通 PC 游戏用 **Moonlight + Sunshine**。来源：[PlayStation 与 Beyond Vision](../PLAYSTATION_AND_BEYOND_VISION.md) §二。
  - 玩 **VR 原生游戏** → 头显自带双 6DoF 手柄；要全身追踪加 PICO Motion Tracker。**PSVR2 Sense 手柄蓝牙直连只有基础按键，没有 6DoF 空间追踪**。来源：[兼容矩阵](../CONTROLLER_COMPAT_MATRIX.md) §1.1。
  - **没有任何手柄** → 本仓游戏全部按「凝视 / 裸手 / 触屏 / 鼠标键盘」多源降级设计，推荐见第四节。来源：[游戏矩阵](../GAME_MATRIX.md) §1。
- **别踩的坑（按常见程度）**：
  1. 现有 2 台 PS5、2 台 Switch、1 台 Xbox 及全部手柄**从未在头显上完成物理配对验收**，证据停在固件层；先跑第五节检查脚本再下结论（[兼容矩阵](../CONTROLLER_COMPAT_MATRIX.md) §0）。
  2. DualSense 走 USB-C 有线可能把音频劫持到手柄耳机孔，**头显突然没声**：设置 → 声音切回头显扬声器，或跑 `scripts/spacepro-audio-doctor.sh`（[兼容矩阵](../CONTROLLER_COMPAT_MATRIX.md) §6）。
  3. Switch Pro 在开启 Android 无障碍服务时，蓝牙可能周期性卡顿 100–300 ms；用 `spacepro gaming controller-check` 排查并做开关 A/B（同上 §6）。
  4. Joy-Con 左右是**两个独立输入节点**且固件无专用按键映射，不会自动合并成一个手柄（同上 §1、§6）。
  5. PICO 自带手柄的 **Y（左）/ B（右）默认映射系统返回**，应用必须拦截，否则按了就退出（[官方手柄文档](../CONTROLLERS_AND_TRACKERS.md) §1.1）。
  6. 蓝牙配对必须在头显内人工确认，ADB 只读命令代替不了配对动作（[兼容矩阵](../CONTROLLER_COMPAT_MATRIX.md) §6）。

## 二、手柄支持速查表

| 手柄（VID:PID） | 连接方式 | 固件支持（2026-12-04 真机核验） | 行为验收 | 最适合 |
| :--- | :--- | :--- | :--- | :--- |
| **PS5 DualSense** `054c:0ce6`、**Edge** `054c:0df2` | 蓝牙；USB-C OTG 有线 | `HID_PLAYSTATION=y` + 力反馈；对应 `Vendor_054c_Product_0ce6/0df2.kl` 在机 | 识别后逐键/震动/延迟**待实测** | PS Remote Play 首选；PXPlay 对自适应扳机适配最全 |
| **PS4 DualShock 4**（`05c4/09cc/0ba0`）、**PS3 DS3** `0268` | 蓝牙；有线；接收器 OTG | 4 个 PID 共 14 个 keylayout 文件；`playstation/sony` 驱动活跃 | **待实测** | Chiaki 连 PS4/PS5；DS4 是 Remote Play 原生手柄 |
| **Switch Pro** `057e:2009` | 长按配对键蓝牙；USB-C 有线 | `HID_NINTENDO=y`、`nintendo` 驱动活跃、`Vendor_057e_Product_2009.kl` 在机 | **待实测**；留意无障碍 SSR 卡顿 | 安卓游戏/模拟器（Dolphin 等）、Moonlight 串 PC |
| **Joy-Con 左/右** `057e:2006/2007` | 左右分别蓝牙配对 | 内核支持该 ID 族，但**无专用 kl**，走 Generic 映射 | **待实测**；按两个设备记录 | 需握把或键位映射工具合并后才好用 |
| **Xbox Series X/S** `045e:0b12`、**One/360 族**（9 个 PID） | USB-C 有线；蓝牙；360 接收器 OTG | `JOYSTICK_XPAD=y`；`045e` 共 10 个 kl 文件在机 | **待实测**；Xbox 手柄无陀螺仪 | Moonlight/Artemis 串 PC、better-xcloud 云游戏 |
| **PICO 双 6DoF 手柄** | 私有蓝牙 + 运行时栈 | 两个虚拟输入节点当天在线；经 OpenXR/Spatial SDK 暴露 6DoF、模拟 Trigger/Grip、HyperSense 50–500 Hz 震动 | 节点**已实测**；逐键与触觉待硬件专场 | VR 原生游戏、空间交互 |
| **PICO Motion Tracker** | 2.4 GHz 私有协议（非标准蓝牙 HID） | 不产生标准输入节点；走 `XR_BD_motion_tracker` 等 API；官方规格 9 轴 200 Hz、端到端约 20 ms、迈步识别 >98–99% | 本机校准/漂移**待实测** | 全身追踪、VRChat（可经 PICO Connect 透传 SteamVR） |
| **PSVR2 Sense** | 普通蓝牙 HID | 只能识别基础按键；6DoF 依赖主机摄像头追踪红外光环与专用授权 | 在 Space Pro 上**不适用**于 6DoF | 不要把它当 Space Pro 的 VR 手柄 |

来源：[兼容矩阵 §1–2、§7](../CONTROLLER_COMPAT_MATRIX.md)；上游 ID 对照 [hid-playstation.c](https://github.com/torvalds/linux/blob/master/drivers/hid/hid-playstation.c)、[hid-nintendo.c](https://github.com/torvalds/linux/blob/master/drivers/hid/hid-nintendo.c)、[xpad.c](https://github.com/torvalds/linux/blob/master/drivers/input/joystick/xpad.c)。

## 三、串流与外接：四条路线怎么选

| 路线 | 需要准备 | 客户端 / 工具（仓内脚本侧载，官方 GitHub Release + SHA-256 校验） | 特点 |
| :--- | :--- | :--- | :--- |
| **A. PS 远程串流** | PS5/PS4 开机；头显与主机同局域网（外网可走 Tailscale 等） | `./scripts/install-gaming-apks.sh --chiaki`（[Chiaki](https://github.com/thestr4ng3r/chiaki) 免费）；`--chiaki-ng` 扩展 fork；付费 PXPlay（DualSense 适配最全）；官方 PS Remote Play（对外设校验较严） | 无需采集卡；目标 1080p60；延迟看网络 |
| **B. USB-C 采集卡直连** | MS2130 免驱 UVC HDMI 采集棒（认准 MS2130 芯片 + USB 3.0；低价变体可能是 MS2109/USB2.0 30 Hz）；HDMI 线；头显内 UVC 相机 App | USB Camera Pro / Noir 等；`spacepro gaming uvc-check` 查 USB 速率与格式 | 不走网络、无压缩排队；Switch/PS5/笔记本/相机通用，离线可用 |
| **C. 官方 PICO 互联扩展坞** | PICO 互联扩展坞（DP / HDMI / USB-C 三路输入，实体键切换） | 系统原生视频管线（DP_IN 通道） | 官方口径最高 4K 90 Hz、P3 广色域、10-bit、HDR10；**预计 2027 年初发货、价格未公布**；本机 HDMI 档实测仅 4K 25/30 Hz，DP 输入待实测 |
| **D. PC 串流 / PCVR** | 游戏 PC；同网或有线 | `--moonlight` / `--artemis` / `--moonlight-xr`（[Moonlight](https://github.com/moonlight-stream/moonlight-android) + Sunshine/Apollo）；`--alvr`（[ALVR](https://github.com/alvr-org/ALVR)）；`--wivrn`（仅 Linux 主机）；`--better-xcloud`（Xbox 云游戏）；官方 [PICO Connect](https://www.picoxr.com/cn/software/pico-connect) | PICO Connect 支持单眼 5184×5184、眼动 DFR、有线 1000 Mbps、空间内多块虚拟屏 |

来源：[PlayStation 与 Beyond Vision §1.2、§二](../PLAYSTATION_AND_BEYOND_VISION.md)、[坞指南 §0–1](../DOCK_AND_DISPLAY_GUIDE.md)、[install-gaming-apks.sh](../../scripts/install-gaming-apks.sh)。

### 采购参考（2026-12-05 检索；价格随促销波动，为大致区间而非报价）

| 物品 | 参考价（人民币） | 核对渠道 |
| :--- | :--- | :--- |
| PS5 DualSense 标准版 | 约 ¥400–530（Edge 更贵） | [京东 PS 手柄频道](https://www.jd.com/chanpin/109691.html)、PlayStation 官方店 |
| Nintendo Switch Pro 手柄 | 约 ¥450–600（注意 Switch 2 新款型号） | [腾讯 Nintendo Switch 官网](https://www.nintendoswitch.com.cn/)、[Nintendo 官方 Pro Controller 页](https://www.nintendo.com/us/store/products/pro-controller/) |
| Xbox 无线控制器基础配色 | 约 ¥400–500（特别版更高） | [Microsoft Store · Xbox 控制器集合](https://www.microsoft.com/en-us/store/collections/xboxcontrollers)（可切中文区） |
| MS2130 1080p60 采集棒 | 通用款约 ¥30–100；绿联/海备思/阿卡西斯品牌款约 ¥100–300 | [淘宝采集卡检索](https://mobile-phone.taobao.com/chanpin/c2d5ea74d5786a719f00ceb3f5287792eb1874974e4234759ad62e0ebdc76f06.html)；比价见 [BigGo MS2130](https://biggo.com.tw/s/ms2130)（台湾常见 NT$390–900） |
| PICO 互联扩展坞 | 官方未公布 | [PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro)；官方口径 2027 年初发货 |

## 四、没有手柄也能玩：本仓游戏推荐

| 游戏（公开仓库） | 不用手柄怎么操作 | 时长与内容 | 舒适 / 无障碍 |
| :--- | :--- | :--- | :--- |
| **抽象名画馆 Meme Museum**（[Boulea7/meme-museum-xr](https://github.com/Boulea7/meme-museum-xr)） | **凝视停留即可通关**：默认注视 600 ms 触发，可调 400/600/800/1000 ms；捏合/扳机/鼠标等价；手柄可选 | 6 幅公有领域名画修复，首通约 18–25 分钟，可分多次 | 坐姿固定视点、站点淡入传送；无失败/倒计时/惩罚；中英双语 |
| **回声花园 Echo Garden**（kit 示例） | 触屏点植物/琴键；桌面点击或数字键 1–6；头显内凝视+捏合；支持裸手指尖敲击虚拟琴键 | 9 句乐谱 42 音，约 5–10 分钟；谱码可交换 | 场景固定无自动相机；**静音也能靠轮廓+编号通关**；有 reduced-motion/quiet 开关 |
| **借景邮票 Perspective Postcards**（kit 示例） | 单指/鼠标拖动取景，方向键+Shift 大步、空格拍照；头显内靠头部移动视差、捏合拍摄 | 3 座纸雕景约 10–15 分钟；导出 1600×1000 明信片 PNG | 核心是小幅头部移动；可拖动整景 + 键盘坐姿解；PWA 离线、零权限 |
| **引力邮差 Orbit Courier**（[示例 README](../../examples/orbit-courier/README.md)） | 鼠标/触屏**反向拖拽弹弓**；键盘滑杆/方向键；XR 内射线或捏合拖动 | 3 条邮路，单飞 5–10 秒，一轮约 2–5 分钟；挑战码可发给朋友复现 | 全程坐姿、星图固定；无自动相机移动；碰撞/错过有文本预报 |
| **霓虹过山车 Neon Coaster XR**（[Boulea7/neon-coaster-xr](https://github.com/Boulea7/neon-coaster-xr)） | 桌面鼠标/触屏/键盘完整可玩；头显内有凝视+捏合回退层（6DoF 手柄射线为首选） | 3 条轨道单圈约 39–60 秒，含选线结算一局 3–8 分钟；4 挑战模式 | 动态防晕暗角可关、MR 坐姿座舱、速度/G 上限；矩阵中最成熟、已有 Release APK |
| 更多已公开小品 | [眼神退退退 Gaze Repel](https://github.com/Boulea7/gaze-repel-xr)（凝视玩法）、[空间拼图 SpatialPuzzle](https://github.com/Boulea7/spatialpuzzle-xr)（面板模式、离线零权限）、[空间音乐 MusicSpace](https://github.com/Boulea7/musicspace-xr)（触摸/键盘/手柄/USB MIDI 四通道） | 各仓 README 有玩法与测试说明 | 完整清单见 [已发布仓库](../PUBLISHED_REPOS.md) |

来源：[游戏矩阵 §1–2、§4.2](../GAME_MATRIX.md)、[已发布仓库清单](../PUBLISHED_REPOS.md)。注意：这些游戏的头戴双目帧率与 30 分钟长稳验收多数仍**待实测**（[游戏矩阵 §6](../GAME_MATRIX.md)）。

## 五、上手步骤与检查方法

**配对与识别（约 10 分钟）**

1. 头显内「设置 → 蓝牙」配对：DualSense 长按 `PS + Create` 至灯条快闪；Switch Pro 长按手柄顶部配对键；Xbox 长按手柄配对键。求稳或低延迟可直接 USB-C 线连计算盒。
2. 电脑有 adb 并连上头显后，在仓库根目录运行只读检查（多设备时必须指定目标）：
   ```bash
   ./scripts/controller-matrix-check.sh
   ADB_SERIAL=<serial 或 transport> ./scripts/controller-matrix-check.sh --json
   ```
   目标手柄行出现 `match_by=vid:pid`、`KeyLayoutFile` 指向对应 `Vendor_xxxx_Product_yyyy.kl`，即**识别层通过**。
3. 逐键验证：`adb shell getevent -lt /dev/input/eventN`，按遍所有键、摇杆推四角、半扣扳机，核对事件码与量程（码表见 [兼容矩阵 §4.1](../CONTROLLER_COMPAT_MATRIX.md)）。
4. 装串流客户端：先 `./scripts/install-gaming-apks.sh --list` 做固件审计并查看 APK 目录，再按第三节参数安装；加 `--dry-run` 可只解析 Release 与 SHA-256 元数据。
5. 进游戏或串流**连续 ≥10 分钟**，录屏同时拍到手柄操作与画面响应，记录分辨率/帧率/延迟/断连——这才算**应用闭环通过**。

**三级验收口径（不要越级签收）**

| 级别 | 证据 | 命令 / 现象 |
| :--- | :--- | :--- |
| ① 固件支持 | 内核驱动 / keylayout 文件存在 | `install-gaming-apks.sh --list`；keylayout `find` |
| ② 节点识别 | Android 出现设备并读到 VID:PID | `controller-matrix-check.sh`、`dumpsys input`、`getevent -lp` |
| ③ 应用闭环 | 游戏内按键/摇杆/震动/画面正常 ≥10 分钟 | 录屏 + 逐键采集 + 结论回填矩阵 |

排障命令：`spacepro gaming audit`（HID/keylayout/UVC 审计）、`spacepro gaming controller-check --json`（DualSense 音频劫持、Switch SSR 卡顿）、`spacepro gaming uvc-check`（采集卡速率/格式）。量产固件上 `cat /proc/bus/input/devices` 返回 Permission denied 是 SELinux 限制，改用 `dumpsys input` 的 Identifier 取 VID:PID。

## 六、深入阅读

- [手柄与追踪器兼容性矩阵](../CONTROLLER_COMPAT_MATRIX.md)：29 个 keylayout 全清单、逐键事件码表、每台设备 Day-1 验收清单与记录模板、9 条已知坑。
- [PlayStation 与 Beyond Vision](../PLAYSTATION_AND_BEYOND_VISION.md)：内核 HID 实测、Remote Play 三方案、UVC/Dock 路径、PSVR2 边界、PCVR 与侧载生态。
- [PICO 官方手柄与追踪器](../CONTROLLERS_AND_TRACKERS.md)：Space Controller 规格与 OpenXR 绑定、HyperSense 震动、Motion Tracker 校准与 Runbook。
- [游戏矩阵 GAME_MATRIX](../GAME_MATRIX.md)：五款游戏状态卡、输入降级链、六阶段生产流水线与 12 项 DoD 检查表。
- [PICO 互联扩展坞与外接显示指南](../DOCK_AND_DISPLAY_GUIDE.md)：两条画面路径、接口表、实测上限与 B1–B14 接线矩阵。
- [已发布仓库清单](../PUBLISHED_REPOS.md)：全部公开应用/游戏仓与首次发布提交 ID。
- 工具脚本：[controller-matrix-check.sh](../../scripts/controller-matrix-check.sh) · [install-gaming-apks.sh](../../scripts/install-gaming-apks.sh) · [spacepro-audio-doctor.sh](../../scripts/spacepro-audio-doctor.sh)。
- 官方与上游：[PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro) · [PICO Connect](https://www.picoxr.com/cn/software/pico-connect) · [PICO 开发者中心 · pico-cli 快速开始](https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/) · [Chiaki](https://github.com/thestr4ng3r/chiaki) · [Moonlight](https://github.com/moonlight-stream/moonlight-android) · [ALVR](https://github.com/alvr-org/ALVR)。

---

*本页为一页速查，细节与证据以所链详细文档为准；标「待实测」的结论将在手柄硬件专场后按日期与证据路径回填。整理日期：2026-12-05。*
