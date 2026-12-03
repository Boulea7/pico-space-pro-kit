# PICO Space Pro 成熟第三方应用安装清单（Mature Apps Catalog）

> 核验日期：**2026-12-04**。目标设备：**PICO Space Pro**（机型标识 `B3110`、代号 Project Swan，量产系统 **PICO OS 6.3.0 / Android 16（SDK 36）**，国行零售固件无 GMS）；兼容参照机型 PICO 4 / 4 Pro / 4 Ultra（PICO OS 5.x）。
> 事实来源：各应用官网与官方帮助中心、PICO 中国/全球商店页面与官方商店接口、SideQuest 官方条目、GitHub Releases 元数据与官方 SHA-256 旁车、本仓真机记录（[`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)、[`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md)、[`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)、[`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)）。文中官方链接在核验当日均返回正常。
> 本文只收录可从**官方渠道**获得的成熟应用；**不提供、不链接任何破解版、汉化整合包或第三方网盘归档 APK**。价格/版本为当日快照，以头显商店实时页面为准。

## 证据分级与三条安装通道

表格中「OS 6 兼容证据」使用以下标记：

- **[SP-Store]**：PICO 商店官方兼容机型列表明确包含 **PICO Space Pro**（OS 6 原生适配证据最强）。
- **[OS6-真机]**：本项目已在 B3110 / PICO OS 6.3.0 / Android 16 真机完成安装或运行核验。
- **[Pico-Pkg]**：官方提供 PICO 专用商店条目、PicoXR 专用 APK，或官方帮助明确指引的 SideQuest Pico 包。
- **[兼容待验]**：PICO 官方 FAQ 承诺「现有 Android 应用可直接在 PICO OS 6 运行」，但 Space Pro 于 2026-12-02 才在中国上市，第三方长期实测仍在积累，装机后需按本文验收步骤首验。

三条安装通道（按优先级）：

1. **头显内 PICO Store 商店安装（首选）**：签名、更新、控制器映射与区域权益由商店保证，最稳。国区商店 `store.picoxr.com` 用中国 PICO 账号（手机号），人民币结算；全球商店 `store-global.picoxr.com` 用国际 PICO 账号（邮箱，`sso-global.picoxr.com`），美元结算。两套账号/目录相互独立；从中国大陆网络访问全球商店详情接口可能返回 `110004 no offer in this region`，需对应网络环境与国际账号。
2. **电脑 ADB / 本套件 `spacepro` CLI 侧载**：头显开启开发者模式与 USB 调试后，`adb install -r` 或 `spacepro offline sideload`（自带 Android 16 16 KB ELF 对齐预检）。OS 6 零售机 Bootloader 锁定、SELinux Enforcing，但**免 Root 即可自由侧载标准 arm64 APK**（见 [`../BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)）。
3. **头显内 AnExplorer 等文件管理器点击 APK 安装**：适合没有电脑的场景，需在头显上授权「安装未知应用」。

> 侧载 APK **不需要更改头显区域**；要安装全球商店正版应用，在头显上登录国际 PICO 账号即可。

---

## 一、首批推荐安装 10 个（Day-1 Starter Pack）

选型原则：官方渠道可获得、项目成熟仍在维护、OS 6 / Space Pro 证据最强或已有真机与哈希核验，覆盖**影音播放、VR 浏览器、PC 串流、VR 创作、组网、终端工具、文件管理**七大基础场景。其中国区账号可直接在国区商店安装 3 个（Moon、4XVR、PICO 互联），其余可经官方 APK / SideQuest / 国际账号获得。

| # | 应用（包名） | 用途 | 通道 / 费用 | OS 6 证据 | 官方链接 |
|---|---|---|---|---|---|
| 1 | **MOON VR 视频播放器**（`com.rockvr.moonplayer`） | 全格式 VR/MR 播放器：MKV/MP4/TS/MXF、4K–12K、180/190/200/220/360 投影、自动格式识别、SMB/DLNA/USB/云盘、字幕音轨、畸变/IPD 校正；配套 Moon Link 串流工具 | 国区 PICO 商店原生，**¥49.9 一次性买断**（item `7204807087128379426`，v2.9.13.1，约 811 MB，评分 4.3 / 推荐率 88%）；全球商店同一 ID | **[SP-Store]** 商店兼容列表明确含 PICO Space Pro | [国区商店](https://store.picoxr.com/cn/detail/1/7204807087128379426) · [官网](https://moonvrplayer.com/) · [Steam 版](https://store.steampowered.com/app/705160/Moon_VR_Video_Player/) |
| 2 | **4XVR 视频播放器**（`cn.vr4p.pico4xvrplayer`） | 免费国产主力播放器：MV-HEVC 空间视频、蓝光 MVC 3D、AI 实时 2D→3D、多种左右/上下片源、NAS 远程播放；配套 4XLink | 国区 PICO 商店**免费**（item `7278276366968291383`，v2.1.4，约 428 MB，评分 4.1 / 推荐率 84%；另有「完整版」条目 `7301125390477869096` 内购）；全球商店同一 ID；SideQuest `app/23549` | **[SP-Store]** 兼容列表含 PICO Space Pro | [国区商店](https://store.picoxr.com/cn/detail/1/7278276366968291383) · [现行官网 4xvr.net](https://www.4xvr.net/) · [SideQuest](https://sidequestvr.com/app/23549/4xvr-video-player) |
| 3 | **DeoVR**（新线 `com.DeoVR.Hyper`；经典 Pico 包 `com.deovr.pico`） | 事实标准级 VR 播放器 + 内容平台：180/360/3D、本地与在线目录、最高 8K、H264/HEVC 切换、Passthrough/MR；App 免费，Premium 订阅（年付约 $5.99/月起） | 全球商店免费：新线 item `7628239608660525061`（Pico 4 Ultra/4 Pro 及更新）、Classic item `7093170485210398725`（Pico 4 初代用 Classic）；国区无上架，国区/无国际账号走 DeoVR 官方帮助指定的 SideQuest「DeoVR Pico」`app/12018`（`com.deovr.pico` v15.11.4031） | **[Pico-Pkg] + [OS6-真机]** 官方帮助把商店列为最稳路径；SideQuest 经典 Pico 包已在 B3110/OS 6.3.0 完成签名核验与安装、读回 APK 哈希与原件一致；deovr.com 对 Space Pro 按钮仍标 Coming soon，全球商店新条目调研日已可见并列出 Space Pro，播放体验待佩戴首验 | [DeoVR 下载页](https://deovr.com/app) · [官方 Pico 安装指南](https://deovr.zendesk.com/hc/en-us/articles/35319205404061-Pico-4-4-Ultra) · [全球商店新线](https://store-global.picoxr.com/global/detail/1/7628239608660525061) · [Classic 商店](https://store-global.picoxr.com/global/detail/1/7093170485210398725) · [SideQuest DeoVR Pico](https://sidequestvr.com/app/12018/deovr-pico) |
| 4 | **Wolvic**（Igalia 开源 XR 浏览器，Firefox Reality 后继） | PICO 上唯一有官方商店与 PicoXR 专用构建的 VR 浏览器：WebXR/WebSpatial 调试、手柄/手势、Firefox 账号同步书签 | 全球商店免费（item `7171016990772166662`，v1.10，2026-10-01，Igalia 官方）；或 GitHub `Wolvic-picoxr-arm64-gecko-generic-release.apk` v1.10 直装 | **[SP-Store]** 商店支持机型明确列出 **PICO Space Pro**（另含 4E/Neo3/4/4 Pro/4 Ultra） | [全球商店](https://store-global.picoxr.com/en/detail/1/7171016990772166662) · [官网下载](https://wolvic.com/dl/) · [GitHub v1.10（含 PicoXR APK）](https://github.com/Igalia/wolvic/releases/tag/v1.10) |
| 5 | **PICO 互联 / PICO Connect**（`com.picovr.picostreamassistant`，PICO 官方第一方） | 官方 PC VR 串流（SteamVR/OpenXR）与 PC 桌面投屏，OS 6 支持最多三块桌面窗口；Space Pro 首发周 VRChat 面捕链路的底座 | 国区/全球商店免费（国区 item `7257472870996230207`，评分 4.5）；PC 端装 PICO Connect 客户端 | **[SP-Store] + [OS6-真机]** Space Pro 首发周大量实测；社区 VRCFT 兼容补丁明确在 B3110 / OS 6.3.0 + VRCFaceTracking 5.1.1 测试 | [国区商店](https://store.picoxr.com/cn/detail/1/7257472870996230207) · [PICO 互联官网](https://www.picoxr.com/cn/software/pico-connect) · [Space Pro VRCFT 补丁](https://github.com/George-Bai-VDS/pico-space-pro-vrcft) |
| 6 | **Steam Link（VR 版）**（Valve 官方） | 免费官方 Steam/SteamVR 串流到一体机，使用头显手柄原生映射，无需第三方侧载 | 全球商店免费（item `7494362493653958711`，2026-07 观察版本 2.0.22）；VR 版仅商店分发，无独立 APK | **[Pico-Pkg]** Steam 官方 FAQ 明确支持 PICO 4 Ultra / PICO 4 / Neo 3，要求 **PICO OS v5.13 或更高**；未单列 OS 6，按官方 Android/PCVR 兼容承诺预期可用 **[兼容待验]** | [PICO 商店](https://store-global.picoxr.com/global/detail/1/7494362493653958711) · [Steam 官方支持 FAQ](https://help.steampowered.com/en/faqs/view/0E2C-406B-9135-38A4) |
| 7 | **Gravity Sketch**（`com.gravitysketch.gravitysketch`） | 专业级 VR 3D 概念设计/工业建模：Mesh/NURBS/SubD、无限图层、导入参考图、导出 obj/fbx/iges、LandingPad 云协作 | 全球商店 PICO 版**免费**（item `3338`，v7.0.002，2026-11-27 更新，包体约 213 MB；LandingPad 账号与团队订阅另计）；仅商店分发 | **[SP-Store]** 官方兼容设备列表（商店接口实测）明确包含 **PICO Space Pro**，且支持眼动/手势标记，是创作类中 OS 6 证据最强的应用 | [全球商店](https://store-global.picoxr.com/global/detail/1/3338) · [官网](https://www.gravitysketch.com/) · [帮助中心](https://help.gravitysketch.com/) |
| 8 | **Open Brush**（Icosa Foundation，Apache-2.0） | Google Tilt Brush 的官方开源继承者：VR 空间绘画/动画/导出，维护活跃（稳定版 2.32.0，2026-09） | 全球商店免费（item `7246792261630050310`，官方文档称「Pico Store build is the usual choice for most users」）；备选 GitHub 官方 **PICO 专用包** `OpenBrush_Pico_2.32.0.apk`（约 213 MB） | **[Pico-Pkg]** 官方文档同时给出商店与 GitHub Pico APK；商店版随 PICO 商店更新，Space Pro 专项声明待补 **[兼容待验]** | [官方获取文档](https://docs.openbrush.app/how-to-get-open-brush) · [全球商店](https://store-global.picoxr.com/global/detail/1/7246792261630050310) · [GitHub Release 2.32.0](https://github.com/icosa-foundation/open-brush/releases/tag/2.32.0) · [SideQuest](https://sidequestvr.com/app/2852/open-brush) |
| 9 | **Tailscale**（`com.tailscale.ipn`） | 基于 WireGuard 的零配置 mesh VPN：把头显与 Mac/PC/服务器组成同一虚拟内网，支持 MagicDNS、子网路由、exit node、Tailscale SSH；个人版免费 | 无 PICO 商店；官方 universal APK（v1.106.3）+ 官方 `.sha256`；本仓提供 `make install-tailscale` 与 `scripts/install-tailscale-apk.sh` | **[OS6-真机]** 本仓已用官方 APK 在 B3110/OS 6.3.0 真机侧载并运行（见 [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)） | [官方 APK](https://pkgs.tailscale.com/stable/tailscale-android-universal-1.106.3.apk) · [SHA-256 旁车](https://pkgs.tailscale.com/stable/tailscale-android-universal-1.106.3.apk.sha256) · [Android 下载文档](https://tailscale.com/download/android) |
| 10 | **Termux**（`com.termux`） | Android 终端模拟器 + `pkg`/`proot-distro` 完整 Linux 用户态（Node/Python/Go/git/SSH/MCP 工具链），是头显内跑 CLI/Agent 的核心 | 无 PICO 商店；GitHub Release v0.118.3 arm64 包 + 官方 `sha256sums`，或 F-Droid 版；国区不想自行折腾可装商店封装「**空间术语**」（item `7703047082633920512`，v1.11，内置 Termux 环境） | **[OS6-真机]** 已在 OS 6.3.0 跑通 Termux + proot/Node/Python；Android 16 幻影进程杀后台需 `spacepro system phantom-fix --confirm` + Doze 白名单 | [GitHub Release](https://github.com/termux/termux-app/releases/tag/v0.118.3) · [F-Droid](https://f-droid.org/packages/com.termux/) · [国区「空间术语」](https://store.picoxr.com/cn/detail/1/7703047082633920512) |

**首批安装顺序建议**：先在头显商店登录对应区域账号，装 1、2、5（国区账号即可，零侧载）；需要 VR 浏览器/创作时用国际账号装 4、6、7、8 的商店版；DeoVR 按账号区域选商店或 SideQuest 路线；最后在电脑上用 `spacepro`/ADB 侧载 9、10 两个工具类 APK 并完成保活配置。

---

## 二、一键安装建议与安装后验收

### 2.1 电脑端一次性准备（ADB 通道）

```bash
# macOS 安装 platform-tools（含 adb）；Linux 用发行版包管理器安装 android-tools-adb
brew install android-platform-tools

# 在本仓库构建套件 CLI（也可直接使用已安装的 spacepro）
make build-spacepro        # 产物 ./bin/spacepro
./bin/spacepro doctor      # 检查 adb、设备连接、Wi-Fi 频段与工具链
```

头显侧需要人工完成的授权步骤（**【需头显授权】**）：

1. **开启开发者模式**：头显内「设置 → 关于本机」，连续点击「版本号」约 7 次，直到提示开发者选项已开启。
2. **开启 USB 调试**：「设置 → 通用 → 开发者」中打开 USB 调试（如有「通过 USB 安装」一并打开）。
3. **允许调试**：USB-C 连接电脑后，头显弹出「允许 USB 调试吗？」勾选「一律允许」并确定。
4. 电脑上 `adb devices` 应显示设备序列号且状态为 `device`（若显示 `unauthorized`，回头显确认授权弹窗）。

无线 ADB 可使用 `spacepro wireless`（含 Android 16 无线调试 TLS 配对封装）；多设备时用 `-s <serial>` 或 `ADB_SERIAL` 指定。

### 2.2 路径 A：商店一键获取（首批 1/2/4/5/6/7/8 及全部商店应用）

- 国区账号：头显 PICO Store 搜索 `MOON`、`4XVR`、`PICO 互联`、`NEX`、`AnExplorer`、`空间术语`，直接「获取/购买」。
- 国际账号：在头显上登录国际 PICO 账号后搜索 `DeoVR`、`Wolvic`、`Steam Link`、`Gravity Sketch`、`Open Brush`、`Immersed`、`VRChat`、`Rec Room`。
- 付费应用（如 Moon ¥49.9、Virtual Desktop）需在商店绑定支付方式；商店安装无需电脑、无需开发者模式，更新走商店「我的应用」。

### 2.3 路径 B：`spacepro` CLI 一键侧载（开源 / 哈希校验子集）

本仓库 CLI 已内置「官方 Release 解析 → SHA-256 校验 → 16 KB ELF 预检 → `adb install`」流水线：

```bash
# 查看已固化的开源游戏/串流 APK 配方（ALVR、Moonlight、Moonlight XR、Artemis、
# Better xCloud、Chiaki、chiaki-ng 分叉、WiVRn）及主机兼容性
spacepro gaming install --list

# 先预览：解析最新官方 Release URL 与 GitHub 公布的 SHA-256，不下载不安装
spacepro gaming install alvr moonlight --dry-run

# 确认后执行（自动校验哈希；mutating 操作需 --confirm / -y）
spacepro gaming install alvr moonlight --confirm

# 任意官方 APK（如 Tailscale、Wolvic PicoXR 包、RetroArch）：
#   --grant-permissions 等价 adb install -g 自动授予运行时权限
spacepro offline sideload ~/Downloads/tailscale-android-universal-1.106.3.apk \
  --grant-permissions --confirm

# 安装后把本地 APK 哈希与设备上已装 base.apk 读回值比对
spacepro system verify-apk ~/Downloads/tailscale-android-universal-1.106.3.apk

# Tailscale 有专用 Make 目标/脚本（自动取官方最新 universal 包并安装、读回版本）
make install-tailscale
./scripts/install-tailscale-apk.sh ~/Downloads
```

`spacepro offline sideload` 对拆分 APK 用 `adb install-multiple`，并在安装前做 Android 16 16 KB ELF 页对齐预检；若旧原生库报 `ELF alignment` / SIGILL，应换近期构建或 F-Droid 包（详见 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)）。

### 2.4 关于 `spacepro app install`（清单式一键安装）

任务中提到的 `spacepro app install` 清单入口，**当前发布的 `spacepro` v0.3.0 二进制尚未注册 `app` 命令组**（执行 `spacepro app --help` 返回 `unknown command "app"`）。声明式多应用清单命令 `spacepro app deploy --manifest <apps.toml|apps.json> [--profile demo|all|ecosystem]`（清单化批量安装 + 双端哈希台账 + 配对启动）已在 [`CLI_PROPOSALS.md`](CLI_PROPOSALS.md) 中列为 P0 提案。

在该命令落地前，「首批 10 个一键安装」的等价做法是：**商店应用走 2.2 头显商店；开源侧载子集用下面的哈希钉死批处理**（哈希为 2026-12-04 从官方旁车/Release 元数据核验的值；版本升级后请重新获取对应 `.sha256`）：

```bash
#!/usr/bin/env bash
# 首批中可侧载的开源工具：下载 -> SHA-256 比对 -> 16KB 预检 + ADB 安装
set -euo pipefail
mkdir -p "$HOME/Downloads/spacepro-apps" && cd "$HOME/Downloads/spacepro-apps"

install_pinned() { # $1=URL  $2=期望 SHA-256
  local url="$1" want="$2" f
  f="$(basename "${url%%\?*}")"
  [ -f "$f" ] || curl -fL --retry 3 -o "$f" "$url"
  printf '%s  %s\n' "$want" "$f" | shasum -a 256 -c -   # Linux 改用 sha256sum -c
  spacepro offline sideload "$f" --grant-permissions --confirm
}

# Tailscale 1.106.3（官方 .sha256 旁车，2026-12-04 实时复核）
install_pinned \
  "https://pkgs.tailscale.com/stable/tailscale-android-universal-1.106.3.apk" \
  "73641fe01bfd968f3bc813273900554863d173f9dc97d12e957c80bf945e7eb0"

# Termux v0.118.3 arm64（官方 sha256sums；注意 +github-debug 为公开测试密钥签名，
# 与 F-Droid/Google Play 版签名不同，不可混装，换渠道须先卸载全部 Termux 组件）
install_pinned \
  "https://github.com/termux/termux-app/releases/download/v0.118.3/termux-app_v0.118.3%2Bgithub-debug_arm64-v8a.apk" \
  "72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e"
```

> 仅 Google Play 分发、无官方直 APK 的应用（Chrome、Microsoft Windows App、Jump Desktop、Parsec）在国行 GMS-Free 固件上没有官方侧载通道，不要从第三方镜像取包（见第四节安全原则与第五节）。

### 2.5 安装后验收步骤

| 验收项 | 命令 / 操作 | 通过标准 | 需头显授权 |
|---|---|---|---|
| ADB 连接 | `adb devices` | 序列号 + `device` | **【需头显授权】** USB 调试 RSA 弹窗 |
| 包已安装 | `adb shell pm list packages` 后在输出中核对包名：`com.rockvr.moonplayer`、`cn.vr4p.pico4xvrplayer`、`com.deovr.pico` / `com.DeoVR.Hyper`、`org.wolvic`（PicoXR 构建包名以 APK 为准）、`com.picovr.picostreamassistant`、`com.gravitysketch.gravitysketch`、`com.tailscale.ipn`、`com.termux`；或 `adb shell dumpsys package <pkg> \| grep versionName` | 能看到对应包名且版本与清单一致 | 否 |
| 侧载完整性 | `spacepro system verify-apk /path/to/app.apk` | 本地哈希与设备读回 base.apk 一致（DeoVR SideQuest 包已用此法核验） | 否 |
| 启动与输入 | 头显应用库启动各 App | VR 应用进入沉浸场景；2D Android 应用以空间窗口运行；手柄激光指针/按键可用 | **【需头显授权】** 首次启动的运行时权限弹窗 |
| 播放器基础 | 各播放器播放自制 SBS 测试片（左右眼放不同字母）+ 一段 H.265/HEVC | 左右眼顺序正确、投影/画幅自动识别、无明显丢帧；本地/USB 可浏览 | **【需头显授权】** 存储/所有文件访问权限 |
| NAS 播放 | Moon/4XVR/DeoVR 添加 SMB/DLNA | 能发现同局域网共享并起播；PC/路由器无 AP 隔离 | 网络权限（一般默认） |
| DeoVR 专项 | 确认包名；卡顿改 Codec H264→H265；异常时设置→应用→DeoVR→清除缓存 | `com.deovr.pico`（SideQuest 经典包）或商店新线包；8K 片可流畅播放 | 存储权限 |
| Wolvic | 打开 `https://wolvic.com` 与 WebXR 样例页 | 网页正常渲染；WebXR 样例可进入沉浸 | 相机/麦克风按站点需要 |
| 串流配对 | PICO 互联/Steam Link 内按向导配对 PC；PC 有线、头显连 5GHz/Wi-Fi 6/6E、同 LAN、关 VPN/访客网络 | 头显内看到 PC 桌面/SteamVR 画面，手柄映射正确、麦克风可用 | **【需头显授权】** 麦克风权限 |
| 创作应用 | Gravity Sketch / Open Brush 新建场景，手柄画一笔或建一个模型并导出 | 6DoF 追踪正常、手柄绘制/建模可用、导出文件可在文件管理器找到 | 存储权限 |
| Tailscale | App 内登录账号，观察 VPN 状态；Mac 执行 `tailscale status` | 头显显示 Connected，Mac 节点列表出现头显 | **【需头显授权】** Android VPN 连接请求 |
| Termux 保活 | 启动 Termux 执行 `uname -m`（输出 `aarch64`）；执行 `spacepro system phantom-fix --confirm`；`adb shell dumpsys deviceidle whitelist +com.termux` | 终端可运行；息屏数分钟后进程不被 Phantom Process Killer 杀掉 | **【需头显授权】** 通知/电池优化豁免（头显内弹窗） |
| 商店更新 | PICO Store → 我的应用 → 更新 | 商店版应用可正常更新 | 否 |

---

## 三、分类应用总表

> 表中链接均为官方来源；「校验方式」列给出该渠道下可执行的完整性核对手段。哈希台账见第四节。

### 3.1 影音播放与空间视频

| 应用 | 用途 | PICO 商店/侧载 | 官方来源 | 校验方式 | OS 6 兼容证据 | 推荐指数 | 注意事项 |
|---|---|---|---|---|---|---|---|
| **MOON VR 视频播放器** | 全格式 VR/MR 播放、海量容器、8K/12K、全投影、SMB/DLNA/USB、字幕音轨、校正 | 国区商店原生 ¥49.9 买断（ID `7204807087128379426`，v2.9.13.1）；全球同 ID | [国区店](https://store.picoxr.com/cn/detail/1/7204807087128379426) · [官网](https://moonvrplayer.com/) · [Moon Link 开源仓](https://github.com/RockVR/MoonLink-Release) | 商店签名 + 商店更新；官网不发头显 APK 哈希 | **[SP-Store]** 兼容列表含 Space Pro | **5/5** | 需国区账号与支付；首次播本地授存储；NAS 需同局域网；PICO 版为一次性买断 |
| **4XVR 视频播放器** | 免费；MV-HEVC 空间视频、蓝光 3D、AI 2D→3D、NAS | 国区商店免费（ID `7278276366968291383`，v2.1.4）；全球同 ID；SideQuest `23549` | [国区店](https://store.picoxr.com/cn/detail/1/7278276366968291383) · [官网 4xvr.net](https://www.4xvr.net/cn/col.jsp?id=104) · [SideQuest](https://sidequestvr.com/app/23549/4xvr-video-player) | 商店签名；官网 Pico 按钮跳商店；无公开哈希 | **[SP-Store]** 含 Space Pro；国区 4.1 分/84% 推荐即大规模实测 | **4.5/5** | 小团队、旧域名 4xvr.com 已失效；勿从旧域名/网盘下 APK；完整版内购以商店为准 |
| **DeoVR（新 Hyper 线）** | VR 播放 + 内容平台，8K 流、编码切换、MR | 全球商店免费（ID `7628239608660525061`，Pico 4 Ultra/Pro 及更新）；SideQuest `43404` 为 Quest 包 | [deovr.com/app](https://deovr.com/app) · [官方 Pico 指南](https://deovr.zendesk.com/hc/en-us/articles/35319205404061-Pico-4-4-Ultra) · [商店](https://store-global.picoxr.com/global/detail/1/7628239608660525061) | 商店/SideQuest 签名；官方不公布哈希，用 `apksigner verify --print-certs` 核证书 | **[Pico-Pkg]** 官网 Space Pro 标 Coming soon；商店条目调研日可见 Space Pro；**[兼容待验]** 播放首验 | **5/5**（4 Ultra/新线） | 国区商店无；需国际账号+网络或 SideQuest；Premium 为内容订阅非播放器授权；卡顿切 H265 |
| **DeoVR Classic（`com.deovr.pico`）** | 经典版；Pico 4 初代首选，4/4 Ultra 亦可用 | 全球商店 ID `7093170485210398725`；官方指引 SideQuest `12018`（v15.11.4031） | [Classic 商店](https://store-global.picoxr.com/global/detail/1/7093170485210398725) · [SideQuest](https://sidequestvr.com/app/12018/deovr-pico) | SideQuest CDN 无官方哈希；下载后 `shasum -a 256` 留档 + `apksigner`；本项目真机读回哈希一致 | **[OS6-真机]** B3110 已装已核；播放待佩戴验收 | **4.5/5** | 与新线包名/签名不同，勿混装覆盖；2024–25 旧侧载版在 4 Ultra 有崩溃史，只用官方条目 |
| **NEX（NEXt-Gen Video Player，`com.nexxr.nexplayer`）** | 2D→3D、MVC 蓝光 3D、180/360、SMB/DLNA/WebDAV | 国区商店免费（ID `7668282982343426048`，v1.7.0.3，4.3 分/85%；完整版内购约 ¥55.9） | [国区店](https://store.picoxr.com/cn/detail/1/7668282982343426048) · [官网](https://nexplayer.net/) | 商店签名 | **[SP-Store]** 兼容含 Space Pro | **4/5** | 官网主推 Quest 版，PICO 包以国区商店为准 |
| **PICO TV / PICO 本地播放器（系统自带）** | OS 6 一方播放器：Dolby Vision、IMAX Enhanced、HDR10/10-bit、MV-HEVC 空间视频、2D/3D/全景、本地/USB/NAS、AI 2D→3D、中心 16K FW-EAC | 系统预装免费；PICO TV 商店页 ID `7633313726493491206`，随 OTA 更新 | [Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro) · [PICO TV 商店页](https://store.picoxr.com/cn/detail/1/7633313726493491206) | 系统签名/OTA；**不要从外部安装所谓「Pico Player APK」** | **[OS6-真机]** OS 6.3.0 内置 PICO TV 5.1.3 与 `com.picoxr.videoplayer` | **4/5**（OS 6） | Dolby Vision 文件可能色调偏移，转 Moon/4XVR/DeoVR 或换 HDR10/SDR；作为对照基准 |
| **Kodi 21.3 Omega** | 开源媒体中心：本地库、SMB/NFS/DLNA、刮削、JellyCon；可播 SBS/TAB 3D，但无原生 VR 投影 | PICO 商店无；侧载官方 `arm64-v8a` APK | [下载页](https://kodi.tv/download/android/) · [arm64 镜像目录](https://mirrors.kodi.tv/releases/android/arm64-v8a/) | 官方 SHA-256 旁车：`34e7526705a038fa12f70161d0c1cc38f10deb0fee305b46fbd46ff015d05b44`；`apksigner` 核 Kodi 签名 | **[兼容待验]** 标准 Android 2D 应用；16 KB 对齐需安装首验 | **3.5/5** | 以 2D 窗口+激光指针运行；中文界面/字体需手动设置；定位「媒体库/NAS 中心」，VR 投影交给专用播放器 |
| **VLC for Android 3.7.0** | 开源万能播放器，全格式、内置 360° 球面、SMB/DLNA | PICO 商店无官方；侧载 `VLC-Android-3.7.0-arm64-v8a.apk` | [下载页](https://www.videolan.org/vlc/download-android.html) · [3.7.0 目录](https://get.videolan.org/vlc-android/3.7.0/) | 官方 SHA-256：`4f3c08e4ef6f66ee1f9abd27115790d6e9d160226bb7158787c7b21d3cae924f`（本次实时复核） | **[兼容待验]** | **3.5/5** | 国区商店「XRVLC for PICO」（`com.ijkm.xr_vlc`）是个人开发者第三方包，**不是 VideoLAN 官方 VLC**，勿混淆；VR 舒适化调节弱 |
| **Jellyfin Android v2.7.3** | 开源 Plex 替代客户端（2D）；服务器内置 DLNA 可被 VR 播放器发现 | PICO 商店无；GitHub Release 专有/自由风味 APK | [下载页](https://jellyfin.org/downloads/) · [v2.7.3 Release](https://github.com/jellyfin/jellyfin-android/releases/tag/v2.7.3) | Release 未附 SHA 文件；只从官方仓库取，`apksigner` 核 Jellyfin 签名 | **[兼容待验]** 不依赖 GMS | 客户端 **3/5**；服务器 + Moon/4XVR DLNA 组合 **4.5/5** | 需自备 Jellyfin 服务器；头显客户端填局域网 IP；VR 播放建议用 Moon/4XVR/DeoVR 接 DLNA |
| **Plex Android** | Plex 媒体库客户端（2D）、转码、离线（Plex Pass） | PICO 商店无；官网/Google Play | [Plex Apps](https://www.plex.tv/apps/) · [Play](https://play.google.com/store/apps/details?id=com.plexapp.android) | 商店签名；官网引导至商店，无独立哈希 | **[兼容待验]** | 客户端 **3/5**；服务器组合 **4.5/5** | 无官方 PICO/VR 客户端；更顺用法是 Plex 开 DLNA 供 VR 播放器访问 |
| **NEX 之外的国区特色播放器**：Depthray（ID `7687668893993123845`，免费 + 解锁内购 ¥59.9，实时 2D→3D）、Thru3D（ID `7694550447880814627`，MV-HEVC/立体强度/字幕）、Kandao XR（ID `7343539465668821028`，看到科技相机空间素材） | 细分空间视频/转换播放 | 均为国区商店原生，兼容列表含 Space Pro | [Depthray](https://store.picoxr.com/cn/detail/1/7687668893993123845) · [Thru3D](https://store.picoxr.com/cn/detail/1/7694550447880814627) · [Kandao XR](https://store.picoxr.com/cn/detail/1/7343539465668821028) | 商店签名 | **[SP-Store]** | **3.5–4/5** | 小团队应用，转换帧率/眼序需用已知测试片验收；内购前先试免费功能 |
| **SKYBOX VR Player** | 老牌高画质 VR 播放器 | **无官方 PICO 原生版**；仅 Quest/Steam/Vision Pro | [官网](https://skybox.xyz/) · [Steam app/721090](https://store.steampowered.com/app/721090/SKYBOX_VR_Video_Player/) · [官方论坛 Pico 支持帖](https://forum.skybox.xyz/d/1467-please-support-pico-4) | 各平台商店签名；官网仅剩 2017 Daydream 旧 APK，不适用 PICO | 不适用（官方明确短期不支持 Pico） | **3/5**（仅 PC 串流场景） | PICO 上只能 PC 端 SKYBOX Steam 版 + PICO 互联/Virtual Desktop 串流；不要侧载 Quest 包 |
| **Pigasus VR Media Player** | 功能型通用播放器（libVLC、UPnP/SMB、投影、书签） | 无 PICO 版；仅 Quest（$6.99，v4.1.3，近期更新停滞） | [官网](https://hanginghatstudios.com/pigasus/) · [FAQ](https://hanginghatstudios.com/pigasus-faq) · [Quest 店](https://www.meta.com/experiences/quest/2436667223120459/) | Quest 商店签名；不提供 APK | 无 PICO 证据 | **2.5/5** | PICO 用户直接选 Moon/4XVR/DeoVR |

### 3.2 PC 串流与远程桌面

| 应用 | 用途 | PICO 商店/侧载 | 官方来源 | 校验方式 | OS 6 兼容证据 | 推荐指数 | 注意事项 |
|---|---|---|---|---|---|---|---|
| **PICO 互联 PICO Connect** | 官方 SteamVR 串流 + 最多三桌面投屏；VRChat 面捕兼容模式 | 国区/全球商店免费（国区 ID `7257472870996230207`，4.5 分） | [国区店](https://store.picoxr.com/cn/detail/1/7257472870996230207) · [官网](https://www.picoxr.com/cn/software/pico-connect) | 商店签名 | **[SP-Store] + [OS6-真机]** 首发周 Space Pro 实测最充分 | **5/5** | PC 装客户端；同网/直连；VRCFT 需在连接设置开「VRCFT Compatibility Mode」 |
| **Steam Link（VR 版）** | Valve 官方免费 SteamVR 串流 | 全球商店免费（ID `7494362493653958711`） | [商店](https://store-global.picoxr.com/global/detail/1/7494362493653958711) · [官方 FAQ](https://help.steampowered.com/en/faqs/view/0E2C-406B-9135-38A4) | 商店签名（Valve）；VR 版无独立 APK | **[Pico-Pkg]** 支持 Pico 4 Ultra/4/Neo3，要求固件 ≥ v5.13；OS6 **[兼容待验]** | **5/5** | PC 需 Win10+、SteamVR；RX 6400/6500 XT 无 HEVC 硬编不支持；关 VPN、设专用网络、不用访客 Wi-Fi；放行防火墙；授麦克风 |
| **Virtual Desktop** | 标杆付费 PCVR 串流，低延迟高画质、码率/编码/注视点丰富 | 全球商店付费一次性（ID `3540`，价格以商店页为准，历史约 US$19.99）；PC 端 Streamer 免费 | [PICO 商店](https://store-global.picoxr.com/global/detail/1/3540) · [官网](https://www.vrdesktop.net/) | 商店签名；无 Pico 独立 APK | **[Pico-Pkg]** 官网支持列表含 Neo3/4/4 Ultra；Space Pro 以商店条目/实测为准 | **4.5/5** | PC 有线 + 头显 5GHz/Wi-Fi 6/6E；同 LAN、关 AP 隔离；切换过其他 OpenXR 运行时需切回 |
| **ALVR v20.14.1** | 开源（MIT）VR 串流，H.264/HEVC/AV1、动态码率、注视点、USB 模式 | 无商店；GitHub APK / SideQuest `app/9`；`spacepro gaming install alvr` | [仓库](https://github.com/alvr-org/ALVR) · [v20.14.1 Release](https://github.com/alvr-org/ALVR/releases/tag/v20.14.1) · [安装 Wiki](https://github.com/alvr-org/ALVR/wiki/Installation-guide) | APK SHA-256（GitHub digest）：`be68feeb02665e3d69f1cdbcabf38ea4d15c42868a7ec6b5e698dbefee4e4e36`；CLI 自动校验 | **[Pico-Pkg]** README 兼容表列 Pico Neo3/4/4 Ultra；2026 年底 Pico 修复仍活跃；OS6 **[兼容待验]** | **4/5** | PC 与头显版本必须一致；配对时 PC 端对 headset 点 Trust；国行 fw 5.15.4 有未登录 PICO 账号阻断 ALVR 的已知 issue（[#3291](https://github.com/alvr-org/ALVR/issues/3291)） |
| **Moonlight Android v12.2 + Sunshine** | 开源（GPL-3.0）高画质游戏串流；头显内为 2D 大屏窗口（非立体） | 无 PICO 商店；GitHub nonRoot APK；`spacepro gaming install moonlight` | [Moonlight v12.2](https://github.com/moonlight-stream/moonlight-android/releases/tag/v12.2) · [Sunshine 最新版](https://github.com/LizardByte/Sunshine/releases/latest) · [官网](https://moonlight-stream.org/) | nonRoot APK SHA-256：`a871f6190365386ef3ac5722a016d4da015ee1555631ec257f6e5dc3f4a45fe0`；Sunshine Windows MSI 摘要见 Release | **[兼容待验]** 主线 2026-09 仍发版 | **4/5** | PICO 上装 nonRoot 版；蓝牙配 Xbox/DualSense 手柄（PICO 手柄在 2D 应用里是激光指针）；PC 跑 Sunshine 输 PIN 配对；放行 47984/47989/47990 等端口 |
| **Moonlight XR v0.4.3** | Moonlight 的第三方 OpenXR 立体分支（单目流 + 深度生成双眼视差） | 无商店；GitHub Release APK | [moonlight-android-xr v0.4](https://github.com/Gilleece/moonlight-android-xr/releases/tag/v0.4) | APK SHA-256：`acb2221aff323b4da23e5acb04667797dc2043bd1e6895e1a2eb44119c4a1f99` | **[Pico-Pkg]** README 明确同一 APK 测于 Pico 4 Ultra 与 Quest 3（XR2 Gen2）；Space Pro 待验 | **3.5/5** | 实验性社区项目，深度伪 3D 有边缘瑕疵；真 VR 串流优先 Steam Link/VD/ALVR |
| **RustDesk 1.5.3** | 开源（AGPL-3.0）远程桌面，可自建中继/ID 服务器 | 无商店；GitHub 官方 `-signed` APK（aarch64/universal） | [Release 1.5.3](https://github.com/rustdesk/rustdesk/releases/tag/1.5.3) · [官网](https://rustdesk.com/download) | `rustdesk-1.5.3-aarch64-signed.apk` SHA-256：`6b3aca1a7e68c3f80e5abe7ecbe3a3e5ff445a03cf77131ff79a1ee4270288f`；另有 update.json.sig | **[兼容待验]** 无 PICO 专属阻断问题；以 2D 面板运行 | **4/5** | 仅远程控制 PC 时不需账号；若要让头显被控需授无障碍+录屏；自建服务器在 App 内填地址 |
| **Tailscale 1.106.3** | mesh VPN/虚拟内网底座（见首批 #9） | 官方 APK + Make 目标/脚本 | [APK](https://pkgs.tailscale.com/stable/tailscale-android-universal-1.106.3.apk) · [SHA](https://pkgs.tailscale.com/stable/tailscale-android-universal-1.106.3.apk.sha256) | SHA-256 `73641fe0…e7eb0`（已复核）+ `apksigner` | **[OS6-真机]** | **5/5** | 首次需 VPN 授权与登录；官方 TUN 与 Clash 类 TUN 互斥，需并存时用无 VpnService 的 tailcat；加 Doze 白名单 |
| **Parsec** | 低延迟远程桌面/游戏串流 | PICO 商店无；Android 客户端**仅 Google Play 实验版**，官网不提供直 APK | [Android 官方指南](https://support.parsec.app/hc/en-us/articles/32381582866452-Install-Parsec-App-on-Android) · [Play](https://play.google.com/store/apps/details?id=tv.parsec.client) | Play 签名；无官方哈希 | 无 PICO 实测；国行 GMS-free 渠道缺口 | **3/5** | 官方明示 Android 版实验性、仅作客户端；PICO 场景优先 RustDesk/Moonlight |
| **Microsoft Windows App / Jump Desktop** | RDP/AVD/Windows 365 与跨平台远程桌面 | 无 PICO 商店；Android 仅 Google Play（Windows App 包名 `com.microsoft.rdc.androidx`；Jump `com.p5sys.jump.android`，Android 版现为免费 Beta），均无官方直 APK | [Windows App 文档](https://learn.microsoft.com/en-us/windows-app/get-started-connect-devices-desktops-apps) · [Jump 官网](https://jumpdesktop.com/) · [Jump 定价](https://jumpdesktop.com/pricing-plans.html) | 商店签名；无独立哈希，只能 `apksigner` 核厂商证书 | **[兼容待验]** 标准 Android 10+ 应用 | **3/5** | 国行 GMS-free 无官方 APK 渠道；个人 RDP 建议 Tailscale + 系统 RDP/VNC 或 Jump；工作账号/MDM 可能依赖 GMS |
| **Chiaki / chiaki-ng 分叉 / PSPlay** | PS5/PS4 远程游玩 | 原版 Chiaki v1.3.0（2020）有官方 Android APK；**chiaki-ng 官方不提供 Android APK**；`SalamiTheMan/chiaki-ng-android-extended` v1.9.9.1 为社区 debug 包；`spacepro gaming install chiaki`（原版）或 `spacepro gaming install chiaki-ng`（社区扩展分叉）；PSPlay 为商业付费 | [Chiaki v1.3.0](https://github.com/thestr4ng3r/chiaki/releases/tag/v1.3.0) · [chiaki-ng](https://github.com/chiaki-ng/chiaki-ng) · [Android 现状说明](https://chiaki-ng.com/android/) · [扩展分叉](https://github.com/SalamiTheMan/chiaki-ng-android-extended/releases/tag/v1.9.9.1) | 分叉 debug APK SHA-256：`414dc1638f50037846a0ff9f3f4496d2ecd05a78f967f893c871c938348a0b23`（**debug 签名**） | **[兼容待验]** 无 PICO 专属实测 | **3/5** | 分叉作者自述 AI 生成、风险自负；debug 包与正式签名不同、升级需卸载；DualSense USB-C OTG 可能劫持音频，跑 `spacepro gaming controller-check` |
| **Xbox 云游戏 / NVIDIA GeForce NOW** | 云游戏 | xCloud 无 PICO 官方支持（官方 VR 仅 Quest），可用 PICO 浏览器开 `xbox.com/play` 尝试；**GeForce NOW 经 PICO Store 官方分发**（CES 2025 宣布支持全部 PICO 头显），头显商店搜 GeForce NOW | [xCloud 入口](https://www.xbox.com/en-US/play) · [Xbox 浏览器支持](https://support.xbox.com/en-US/help/games-apps/cloud-gaming/supported-browsers) | 浏览器/商店签名 | xCloud **[兼容待验]**（DRM/Widevine 与手柄未验证）；GeForce NOW 商店渠道 | xCloud **3/5**；GeForce NOW **4/5** | xCloud 需 Game Pass 订阅与区域一致、≥20 Mbps、蓝牙手柄；不要下载来路不明的「Xbox 云游戏 APK」 |

### 3.3 浏览器、生产力与开发工具

| 应用 | 用途 | PICO 商店/侧载 | 官方来源 | 校验方式 | OS 6 兼容证据 | 推荐指数 | 注意事项 |
|---|---|---|---|---|---|---|---|
| **Wolvic v1.10** | 开源 VR 浏览器 + WebXR | 全球商店免费（ID `7171016990772166662`）；GitHub PicoXR 专用 APK | [商店](https://store-global.picoxr.com/en/detail/1/7171016990772166662) · [Release](https://github.com/Igalia/wolvic/releases/tag/v1.10) · [官网](https://wolvic.com/en/) | Release 无 SHA 资产；`apksigner` 核 Igalia 签名；商店版走商店签名 | **[SP-Store]** 明示含 Space Pro | **5/5** | 相机/麦克风/位置按站点授权；Firefox 同步可选；国区账号看不到商店时直接装 GitHub PicoXR 包 |
| **Immersed v2.42.0** | VR 虚拟多屏办公（免费档 3 屏；Pro $5.99/月起 5 屏高分辨率） | 全球商店免费 + IAP（ID `7108618501144739846`） | [商店](https://store-global.picoxr.com/en/detail/1/7108618501144739846) · [官网](https://immersed.com/) · [定价](https://immersed.com/pricing) | 商店签名；无独立 APK | **[SP-Store]** 支持机型含 PICO Space Pro | **4/5** | 需注册账号并在电脑装 Immersed Agent；优先 WiFi Direct/5GHz；国区商店无 |
| **Obsidian v1.15.1** | 本地优先 Markdown 知识库，纯文本 vault，可 Git/LocalSend 同步 | 无 PICO 商店；GitHub 官方 APK（`obsidianmd/obsidian-releases`） | [下载页](https://obsidian.md/download) · [v1.15.1 APK](https://github.com/obsidianmd/obsidian-releases/releases/download/v1.15.1/Obsidian-1.15.1.apk) · [定价](https://obsidian.md/pricing) | Release 无 SHA；只从官方仓取，`apksigner` 核 Obsidian 证书 | **[兼容待验]** 有 Quest 3 侧载成功社区帖旁证；标准 Android 2D | **4/5** | 个人使用免费、无需账号；VR 内长文本输入建议配蓝牙键盘；Sync 订阅非必需 |
| **Termux v0.118.3** | 终端 + Linux 用户态/CLI Agent 工具链 | GitHub/F-Droid 侧载；国区「空间术语」封装 | [GitHub](https://github.com/termux/termux-app/releases/tag/v0.118.3) · [F-Droid](https://f-droid.org/packages/com.termux/) · [空间术语](https://store.picoxr.com/cn/detail/1/7703047082633920512) | arm64 SHA-256 `72fdb596…83a4e`（官方 sha256sums，已复核）；注意 GitHub 包为公开测试密钥签名 | **[OS6-真机]** 工具链已跑通 | **5/5** | GitHub 版与 F-Droid/Play 版签名不同、共享 `sharedUserId`，不可混装；必须做 phantom-fix + Doze 白名单 |
| **LocalSend v1.19.0** | 局域网无云文件/文本互传（Apache-2.0），头显↔Mac/手机传 APK/PDF/视频 | 无商店；GitHub arm64 APK / F-Droid | [官网](https://localsend.org/) · [v1.19.0 Release](https://github.com/localsend/localsend/releases/tag/v1.19.0) · [签名政策](https://localsend.org/code-signing) | Release 无 checksum 资产；`apksigner` 核签名 + 只从官方 release/F-Droid 取 | **[兼容待验]** 不依赖 GMS/账号 | **4/5** | 需同一局域网；Android 13+ 附近设备/通知权限手动授予 |
| **KDE Connect** | 手机↔头显通知同步、剪贴板、文件、远程输入、多媒体遥控 | 无商店；F-Droid / Google Play / 华为 AppGallery | [下载页](https://kdeconnect.kde.org/download.html) · [F-Droid](https://f-droid.org/packages/org.kde.kdeconnect_tp/) | F-Droid 仓库索引含 SHA-256 与 PGP；各渠道签名不同勿混装 | **[兼容待验]** 后台/通知监听受 OS 6 管控 | **3/5** | 需通知使用权、电池白名单/自启动；远程输入需无障碍；PICO 上实际通知表现待验收 |
| **AnExplorer 文件管理器 v6.0.8** | 文件浏览、PDF/图片/压缩包、USB/WiFi 传输、安装 APK/APKS/APKM/XAPK | 国区商店免费（ID `7293748670124703750`，含内购；专业版 ID `7576377778292031541` ¥99.9） | [国区店](https://store.picoxr.com/cn/detail/1/7293748670124703750) · [官网](https://anexplorer.io/cn) · [PICO 侧载指南](https://anexplorer.io/install/apk-on-vr-headset) | 商店签名 | 官方指南 2026-12 更新覆盖 PICO 4/4 Ultra/Space Pro 路径 | **4/5** | 点击 APK 安装时需在头显授权「安装未知应用」；适合无电脑侧载场景 |
| **Chrome / Firefox（Fennec F-Droid）** | 常规 2D 浏览器 | Chrome 仅 Google Play 分发、无官方独立 APK；Fennec 可从 F-Droid 直下 | [Chrome Android](https://www.google.com/chrome/android/) · [Fennec F-Droid](https://f-droid.org/packages/org.mozilla.fennec_fdroid/) | Play/F-Droid 签名体系；F-Droid 索引哈希 | **[兼容待验]** | Chrome **2/5**；Fennec **3/5** | 国行 GMS-free 无 Play，Chrome 无官方渠道且同步依赖 GMS；VR/WebXR 需求用 Wolvic；旧 `download.mozilla.org` Fennec 端点停在 2020 版勿用 |

### 3.4 创作、拍摄与直播工具

| 应用 | 用途 | PICO 商店/侧载 | 官方来源 | 校验方式 | OS 6 兼容证据 | 推荐指数 | 注意事项 |
|---|---|---|---|---|---|---|---|
| **Gravity Sketch** | 专业 VR 3D 建模/工业设计 | 全球商店免费（ID `3338`，v7.0.002） | [商店](https://store-global.picoxr.com/global/detail/1/3338) · [官网](https://www.gravitysketch.com/) | 商店签名，无独立 APK | **[SP-Store]** 兼容列表明确含 Space Pro | **5/5** | 完整工作流需免费 LandingPad 账号；云服务网络可达性自测；协作语音需麦克风 |
| **Open Brush 2.32.0** | 开源 VR 空间绘画/动画 | 全球商店免费（ID `7246792261630050310`）；GitHub Pico APK | [获取文档](https://docs.openbrush.app/how-to-get-open-brush) · [Release](https://github.com/icosa-foundation/open-brush/releases/tag/2.32.0) · [SideQuest 2852](https://sidequestvr.com/app/2852/open-brush) | GitHub 资产无 SHA；`apksigner` 核项目签名并与历史版本证书比对 | **[Pico-Pkg]** 官方 Pico 专用包；Space Pro 专项待验 | **5/5** | 侧载选稳定版 `OpenBrush_Pico_*.apk`；Icosa Gallery 账号仅分享用，非必需 |
| **ShapesXR** | 团队空间设计/原型/1:1 MR 评审、Figma 集成、多人协作 | 全球商店免费（ID `7254554404550934533`）；Web 端 | [PICO 商店](https://store-global.picoxr.com/global/detail/1/7254554404550934533) · [官网/定价](https://www.shapesxr.com/plans) | 商店签名；无独立 APK | **[兼容待验]** 商业活跃、基于 OpenXR | **4/5** | 需注册 Shapes 账号；Starter 免费（1 个可编辑 Space）；云协作在国内网络可能需要代理 |
| **Hand Physics Lab v1.4.1** | 手势 + MR 物理沙盒（80+ 谜题：绘画、积木、磁铁、机械键盘、虚拟猫），完全支持手势/手柄 | 全球商店（ID `7636017726217158709`；国区接口显示未开放购买） | [商店](https://store-global.picoxr.com/global/detail/1/7636017726217158709) · [官网](https://www.holonautic.com/hand-physics-lab) | 商店签名 | 商店元数据兼容 Pico 4/4 Pro/4 Ultra/4E，标记 `feature_hand_tracking`+`feature_mixed_reality`；Space Pro 系统级手势/眼动但条目未列 | **4.5/5** | 手势体验需在系统设置开启手势追踪；深度集成 PICO SDK 的应用优先商店版，勿侧载 Quest 包 |
| **Open Blocks 0.11.0** | Google Blocks 开源复兴（Icosa，Apache-2.0），方块式 VR 建模 | 无 PICO 商店；GitHub `OpenBlocks_OpenXR_0.11.0.apk` 侧载（实验性） | [Release](https://github.com/icosa-foundation/open-blocks/releases/latest) · [获取文档](https://docs.openblocks.app/getting-open-blocks.md) | 无官方哈希；`apksigner` 核签名 | 官方文档承认「正在修复其他 Android 头显的问题」；**[兼容待验]** | **3/5** | 选 OpenXR 包而非 Android2D 包；项目仍 0.11.x beta；生产建模用 Gravity Sketch/Open Brush |
| **空间视频转换工具（Mac/Apple 侧，非头显应用）**：Spatial（Mike Swanson，免费开源 macOS CLI，`brew install spatial`，MV-HEVC↔SBS）、SpaceRay（macOS GUI，MVC→MV-HEVC/SBS，试用 3 次、$29.99 买断，[DMG](https://jamdillo.com/spaceray/SpaceRay.dmg) 下载后 `codesign -dv`/`spctl -a -vv` 验公证）、MV Converter（App Store id6471924175，$17.99/年）、Apple Compressor、FFmpeg + [Google Spatial Media](https://github.com/google/spatial-media) | 把 iPhone 空间视频/360 相机素材转成 PICO 可播的 SBS/180/360 | 运行在 Mac/iPhone，产出文件经 USB/局域网传入头显 | [Spatial 介绍](https://www.dotstore.io/apps/spatial) · [SpaceRay](https://jamdillo.com/spaceray/) · [MV Converter](https://mvconverter.app/) · [Compressor 空间视频指南](https://support.apple.com/guide/compressor/cpsr9b545a4e/mac) | Homebrew formula 校验 / Apple 公证与签名 / 官方站点 | 输出按 `_LR/_TB/_180/_360` 命名即可被 Moon/4XVR/DeoVR 识别 | **3.5–4/5** | 转换在电脑端完成；文件名投影约定见 [`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md) |
| **系统录屏 / PICO Developer Center（PDC）/ PICO Cast** | 头显内截屏录屏（控制中心，文件落 `/DCIM/Recordings`）；PDC 对应用画面截屏录屏存 PC；PICO Cast 投到 Android TV | 系统自带；PDC 与 Cast 为 PICO 官方免费工具 | [截屏录屏投屏文档](https://developer-cn.picoxr.com/document/unreal/capture-record-and-cast/) · [Cast for PICO](https://www.picoxr.com/global/software/pico-cast) | 官方分发/系统签名 | **[OS6-真机]** OS 6 工具链延续 | **5/5**（系统录制） | 普通 Android 录屏 App 的 MediaProjection 大概率录不到 VR 合成画面，不建议 |
| **OBS Studio / scrcpy / LIV（PC 侧组合）** | OBS 录制直播（**无 Android/VR 版，不能装进 PICO**），采集 PDC 投屏或串流窗口；scrcpy 经 ADB 镜像/录制 2D 界面；LIV 做 MR 采集（经 SteamVR 组合） | OBS 仅 Win/Mac/Linux 官方包；scrcpy 开源 | [OBS](https://obsproject.com/download) · [scrcpy](https://github.com/Genymobile/scrcpy) · [LIV](https://liv.tv/) | OBS 安装包代码签名/公证；scrcpy GitHub Release | scrcpy 对 VR 合成画面可能黑屏需实测；LIV 未官方声明 PICO | OBS **5/5（PC 端）**；scrcpy **4/5**；LIV **4/5（组合）** | 架构是「头显采集/投屏 → PC → OBS」；同局域网、麦克风权限 |

### 3.5 游戏与社交

| 应用 | 用途 | PICO 商店/侧载 | 官方来源 | 校验方式 | OS 6 兼容证据 | 推荐指数 | 注意事项 |
|---|---|---|---|---|---|---|---|
| **VRChat（PICO 原生版 `com.vrchat.android`）** | 最大 UGC 社交 VR 平台 | 全球商店免费（ID `7288745304105664518`，社区目录列 Pico 4/4 Pro/4 Ultra）；国区无；高级取包可用社区开源工具 [PICO Store Lab](https://github.com/nkanf-dev/pico-store-lab)（MIT，用国际账号走 PICO 官方下载接口，元数据含官方 MD5） | [PICO 商店](https://store-global.picoxr.com/global/detail/1/7288745304105664518) · [Store Lab 专页](https://pico.kanglives.top/en/apps/vrchat/) | 优先头显商店签名；Store Lab 取包核对官方 MD5 + `apksigner` + 包名 | **[兼容待验]** Space Pro 原生无专项实测 | **4/5** | 需 VRChat 账号与麦克风；大陆网络连通性自测；不要用 GamePort 桥接（VRChat 因 APK 保护会自退） |
| **VRChat PCVR 串流路线（PICO 互联 + 面捕桥）** | Space Pro 首发周证据最充分的 VRChat 玩法：PC 版 VRChat 经 PICO Connect 进 SteamVR，眼/面捕经 VRCFaceTracking | PICO 互联国区免费（ID `7257472870996230207`）；面捕补丁开源 | [pico-space-pro-vrcft](https://github.com/George-Bai-VDS/pico-space-pro-vrcft) · [码率工具 PicoStreamingSet](https://github.com/LRB1230/PicoStreamingSet) | GitHub 官方仓库 Release；补丁为配置/模块 ZIP | **[OS6-真机]** 补丁 README 明确在 B3110 + PICO Connect TMP + VRCFT 5.1.1 测试；多个 B 站首发实测 | **5/5** | 流程：PICO Connect 开 VRCFT Compatibility Mode → 连 SteamVR → 启动 VRCFT → VRChat 开 OSC 并用支持 VRCFT 的 Avatar；面捕硬件有嘴部角度上限 |
| **Rec Room** | 跨平台 UGC 派对社交 + 创作 | 全球商店免费 + 内购（ID `7125141015953948677`）；国区无 | [PICO 商店](https://store-global.picoxr.com/en/detail/1/7125141015953948677) · [官方设备兼容说明](https://recroom.zendesk.com/hc/en-us/articles/7901926792343-Device-Compatibility-and-Minimum-Required-Specifications-) | 商店签名 | 商店条目即官方上架；Space Pro 专项 **[兼容待验]** | **4/5** | 需 Rec Room 账号、麦克风；全球详情在大陆 IP 被区域拦截，需国际账号/网络 |
| **Gorilla Tag（官方）** | 手臂 locomotion 多人追逐 | **无任何 PICO 官方版本**：官网仅链 Quest 与 Steam；SideQuest 条目 `app/2157` 标记 `supports_pico=false` 且无 APK | [官网](https://www.gorillatagvr.com/) · [Steam app/1533390](https://store.steampowered.com/app/1533390/Gorilla_Tag/) · [Quest](https://www.meta.com/experiences/gorilla-tag/4979055762136823/) | 官方仅 Quest/Steam 分发 | 不存在 PICO 包；Quest APK 跨平台侧载无成功实测 | 原生侧载 **2/5**；Steam 串流 **4/5** | 不要侧载 Quest 包或 QuestPatcher 模组；想玩走 Steam 版 + PICO 互联/ALVR，重点验手柄映射与延迟 |
| **GoGoFight** | 国区原生 Gorilla 类「敲地前进」多人追逐 | 国区商店免费（ID `7442219585966915611`，`com.JunjieXian.GoGoFight`，评分 3.2） | [国区商店](https://store.picoxr.com/cn/detail/1/7442219585966915611) | 商店签名 | 国区在售；Space Pro 适配未知 | **3/5** | 机制对口、零成本；完成度/评分一般 |
| **我是猴子 I Am Monkey / 我是猫 I AM CAT** | 高口碑动物题材沙盒（抓扔物品、互动；我是猫支持最多 20 人联机） | 国区商店付费买断：猴子 ID `7611109807357050885` ¥47.9（4.6 分，2026-05 更新）；猫 ID `7475335600636198967` ¥43.9（4.5 分） | [我是猴子](https://store.picoxr.com/cn/detail/1/7611109807357050885) · [我是猫](https://store.picoxr.com/cn/detail/1/7475335600636198967) | 商店签名 | 国区原生、近期更新 | **4/5** | 是沙盒玩法而非 Gorilla Tag 式竞技，预期需对齐 |
| **RetroArch 1.22.2** | 开源（GPLv3）全能模拟器前端，80+ 核心；PICO 上为 2D 窗口 | PICO 商店无；官方 buildbot `RetroArch_aarch64.apk`；推荐 F-Droid 版（带索引哈希与 PGP）；`scripts/install-gaming-apks.sh` 生态 | [下载页](https://www.retroarch.com/?page=platforms) · [arm64 APK](https://buildbot.libretro.com/stable/1.22.2/android/RetroArch_aarch64.apk) · [F-Droid](https://f-droid.org/en/packages/com.retroarch/) | buildbot 无 SHA 旁车，靠 HTTPS + `apksigner` 核 Libretro 证书；F-Droid 有 SHA-256/`.asc` | **[兼容待验]** 活跃 NDK 现代构建，16 KB 对齐概率高，安装首验 | **5/5** | 只装 aarch64 包（勿装 ra32）；ROM 需自备且合法；核心在线下载；buildbot 与 F-Droid 签名不同勿互覆盖 |
| **Dolphin（官方 Android）** | GameCube/Wii 模拟器，SM8850P + 16GB 性能充裕 | PICO 商店无；官网 `dl.dolphin-emu.org` 或 Google Play `org.dolphinemu.dolphinemu` | [官网下载](https://dolphin-emu.org/download/) · [Play](https://play.google.com/store/apps/details?id=org.dolphinemu.dolphinemu) · [源码](https://github.com/dolphin-emu/dolphin) | Play 签名信任；官网 APK 用 `apksigner` 核 Dolphin 证书 | **[兼容待验]** 2D 窗口；16 KB 待验 | **4/5** | 勿用 APKPure 等第三方镜像；ROM 自备合法 |
| **DolphinXR v0.5 / RetroXR v0.16.0** | VR 原生模拟器 fork（OpenXR 6DoF/MR），Quest 定向 | GitHub Release / SideQuest（DolphinXR `app/62233`、RetroXR `app/61366`），API 标记 `supports_pico=false` | [DolphinXR v0.5](https://github.com/iChris4/dolphinXR/releases/tag/v0.5) · [RetroXR v0.16.0](https://github.com/RetroXR/RetroXR/releases/tag/v0.16.0) | DolphinXR APK SHA-256 `49334c5d4a05facb040ea380038d04d5a18c2348f45a1d6ff834cfd52d7a10ac`；RetroXR `0b61225edf304b82b506c5aea06085cbe6184c5dbbb65243a52eb9efaad1bd42` | 基于原生 OpenXR 理论可在 PICO runtime 尝试；无 PICO 证据 | **3/5**（实验） | Quest Touch 键位 vs PICO 手柄、debug 签名、16 KB 对齐均需自测 |
| **QuestCraft 6.0.0 / Amethyst-Android 1.1.7** | Minecraft: Java Edition 的 Quest/Pico 原生 Roomscale VR 移植（启动器，不含游戏本体，需自有正版 MC + Microsoft 登录） | SideQuest `app/7150`（`supports_pico=true`，404 万下载）；GitHub APK；`spacepro` 游戏配方生态 | [QuestCraft 6.0.0](https://github.com/QuestCraftPlusPlus/QuestCraft/releases/tag/6.0.0) · [官网 questcraft.org](https://questcraft.org/) · [UploadVR 6.0 Pico 报道](https://www.uploadvr.com/questcraft-6-0-release-pico-support/) · [Amethyst 1.1.7](https://github.com/AngelAuraMC/Amethyst-Android/releases/tag/1.1.7) | QuestCraft APK SHA-256 `4d474dff57ba131a8719e073078c9212c739c18841716f37968dfee6732b783c`；Amethyst `6b5579e93f50a62f4d96279683bb447325e5a4de9015deae787eee56c248211f` | **[Pico-Pkg]** 6.0 官方支持 Pico Neo3 Link/4/4 Ultra；Space Pro/Android 16/16KB **[兼容待验]**，优先试更新的 Amethyst | **4/5** | 首次启动联网下载运行时；渲染分辨率 80% 起步；报 `ELF alignment`/原生库崩溃换 Amethyst；警惕仿冒站 `questcraft.net`，官方为 `questcraft.org` |
| **闪韵灵境**（`com.bytedance.cipher`，PICO 第一方） | 节奏光剑类音游，国区高口碑免费 | 国区商店免费（ID `4414`，评分 4.7） | [国区商店搜索](https://store.picoxr.com/cn/search?keyWords=%E9%97%AA%E9%9F%B5%E7%81%B5%E5%A2%83) | 商店签名 | 国区原生、Space Pro 专区在售 | **4.5/5** | 国区商店无官方 Beat Saber；音游对手柄追踪与延迟敏感，建议实测 |

---

## 四、侧载来源安全原则与完整性校验台账

### 4.1 五条安全原则

1. **只用官方渠道**：PICO 商店（账号区域与应用目录匹配）、应用官网明确链接的商店条目、DeoVR/Open Brush 等官方帮助指定的 SideQuest 条目、项目官方 GitHub Releases、F-Droid、官方包仓库（`pkgs.tailscale.com`、`mirrors.kodi.tv`、`get.videolan.org`、`buildbot.libretro.com`）。SideQuest 条目要核对开发者名称、包名与版本；社区取包工具（如 PICO Store Lab）只作为走 PICO 官方接口的辅助，仍需核对 MD5/签名。
2. **下载后必校验**：有官方 SHA-256 旁车的逐位比对；所有 APK 用 `apksigner verify --verbose --print-certs` 核对签名证书主体，并确认包名与官方一致。商店应用依赖商店签名与自动更新，**不要从商店外重复安装同名应用**——不同渠道可能包名/签名不同（DeoVR 新线 `com.DeoVR.Hyper` vs 经典 `com.deovr.pico`；Termux GitHub-debug 测试密钥 vs F-Droid 签名），混装会导致无法覆盖升级或数据冲突。
3. **不装破解版/修改版/来路不明整合包**：拒绝「DeoVR 破解/旧版归档」（如评论区第三方 APK 归档站、各类网盘与 CSDN 资源包、APKPure 上的 VR 应用变体）。重打包 APK 无哈希/签名保证，存在篡改、恶意代码、账号封禁与无法更新风险；旧版在新系统上还有已知崩溃记录。本文所有条目均为免费正版或官方付费买断。
4. **匹配架构与系统要求**：Space Pro 为 arm64-v8a + Android 16，优先近期构建（原生库需 16 KB 页对齐）；国行固件无 GMS，仅 Google Play 分发且无直 APK 的应用（Chrome、Microsoft Windows App、Jump Desktop、Parsec）不存在可信官方侧载路径，不要用镜像站 APK 并在头显登录主账号。
5. **权限最小化 + 后台保活**：存储、麦克风、VPN、无障碍、通知等权限按应用实际需要授予；Termux/Tailscale 等常驻服务安装后执行 phantom 修复与 Doze 白名单（`spacepro system phantom-fix --confirm`），否则 Android 16 会在数分钟内 SIGKILL 后台进程。

### 4.2 本文引用的官方 SHA-256 台账（2026-12-04 核验）

| 应用 / 资产 | 版本 | SHA-256 | 来源 |
|---|---|---|---|
| Tailscale universal APK | 1.106.3 | `73641fe01bfd968f3bc813273900554863d173f9dc97d12e957c80bf945e7eb0` | [官方 .sha256](https://pkgs.tailscale.com/stable/tailscale-android-universal-1.106.3.apk.sha256)（本次实时复核） |
| Kodi arm64-v8a | 21.3 Omega | `34e7526705a038fa12f70161d0c1cc38f10deb0fee305b46fbd46ff015d05b44` | [官方 .sha256](https://mirrors.kodi.tv/releases/android/arm64-v8a/kodi-21.3-Omega-arm64-v8a.apk.sha256)（实时复核） |
| VLC arm64-v8a | 3.7.0 | `4f3c08e4ef6f66ee1f9abd27115790d6e9d160226bb7158787c7b21d3cae924f` | [官方 .sha256](https://get.videolan.org/vlc-android/3.7.0/VLC-Android-3.7.0-arm64-v8a.apk.sha256)（实时复核） |
| Termux arm64-v8a（GitHub-debug） | v0.118.3 | `72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e` | [官方 sha256sums](https://github.com/termux/termux-app/releases/download/v0.118.3/termux-app_v0.118.3%2Bgithub-debug_sha256sums)（实时复核；debug 测试密钥签名） |
| ALVR `alvr_client_android.apk` | v20.14.1 | `be68feeb02665e3d69f1cdbcabf38ea4d15c42868a7ec6b5e698dbefee4e4e36` | [GitHub Release](https://github.com/alvr-org/ALVR/releases/tag/v20.14.1) API digest；`spacepro gaming install alvr` 自动校验 |
| Moonlight nonRoot APK | v12.2 | `a871f6190365386ef3ac5722a016d4da015ee1555631ec257f6e5dc3f4a45fe0` | [GitHub Release](https://github.com/moonlight-stream/moonlight-android/releases/tag/v12.2) API digest |
| Moonlight XR APK | v0.4.3 | `acb2221aff323b4da23e5acb04667797dc2043bd1e6895e1a2eb44119c4a1f99` | [GitHub Release](https://github.com/Gilleece/moonlight-android-xr/releases/tag/v0.4) API digest |
| RustDesk aarch64 signed | 1.5.3 | `6b3aca1a7e68c3f80e5abe7ecbe3a3e5ff445a03cf77131ff79a1ee4270288f` | [GitHub Release](https://github.com/rustdesk/rustdesk/releases/tag/1.5.3) API digest |
| chiaki-ng-android-extended debug | v1.9.9.1 | `414dc1638f50037846a0ff9f3f4496d2ecd05a78f967f893c871c938348a0b23` | [GitHub Release](https://github.com/SalamiTheMan/chiaki-ng-android-extended/releases/tag/v1.9.9.1)（**debug 签名，社区分叉**） |
| QuestCraft QCXR APK | 6.0.0 | `4d474dff57ba131a8719e073078c9212c739c18841716f37968dfee6732b783c` | [GitHub Release](https://github.com/QuestCraftPlusPlus/QuestCraft/releases/tag/6.0.0) 公布摘要 |
| Amethyst APK | 1.1.7 | `6b5579e93f50a62f4d96279683bb447325e5a4de9015deae787eee56c248211f` | [GitHub Release](https://github.com/AngelAuraMC/Amethyst-Android/releases/tag/1.1.7) API digest |
| DolphinVR-Redux Quest APK | v0.5 | `49334c5d4a05facb040ea380038d04d5a18c2348f45a1d6ff834cfd52d7a10ac` | [GitHub Release](https://github.com/iChris4/dolphinXR/releases/tag/v0.5) API digest（Quest debug 包） |
| RetroXR APK | v0.16.0 | `0b61225edf304b82b506c5aea06085cbe6184c5dbbb65243a52eb9efaad1bd42` | [GitHub Release](https://github.com/RetroXR/RetroXR/releases/tag/v0.16.0) API digest |

校验命令：

```bash
# macOS
shasum -a 256 app.apk
# Linux
sha256sum app.apk
# 签名证书（Android SDK build-tools）
apksigner verify --verbose --print-certs app.apk
# 或 JDK 自带
keytool -printcert -jarfile app.apk
# 本套件：与设备已装包读回哈希比对
spacepro system verify-apk app.apk
```

商店应用（Moon、4XVR、DeoVR 商店版、Wolvic 商店版、Gravity Sketch、Open Brush 商店版、Steam Link、PICO 互联、AnExplorer 等）不提供独立哈希，完整性由 PICO 商店签名与更新机制保证；如需取证，可用 PICO Store Lab 等工具经官方接口获取 CDN 包并核对其元数据 MD5，或安装后用 `apksigner` 查看签名主体。

---

## 五、明确不建议在 PICO Space Pro 上折腾的应用

- **SKYBOX / Pigasus / Bigscreen / 官方 Gorilla Tag**：均无 PICO 原生版；SKYBOX 与 Bigscreen 只能走 PC 串流（SKYBOX Steam 版 + PICO 互联/VD；Bigscreen 经 Virtual Desktop 社区实测可用但麦克风/键位有兼容问题），Pigasus 与 Gorilla Tag 的 Quest 包不建议跨平台侧载（SideQuest 官方兼容标记 `supports_pico=false`）。
- **任何「DeoVR 官网 APK / 第三方旧版归档」**：deovr.com 当前不提供 PICO APK 直链（历史直链均已 404）；2024–2025 年 Pico 4 Ultra 上的 DeoVR 崩溃多来自非官方变体，正规路径是 PICO 商店或官方指引的 SideQuest `app/12018`。
- **Chrome / Microsoft Windows App / Jump Desktop / Parsec 的第三方镜像 APK**：这些应用官方仅经 Google Play 分发，国行 GMS-Free 固件无 Play；镜像包无官方哈希且可能被重打包。
- **chiaki-ng「官方 Android 版」**：chiaki-ng 官方从未发布 Android APK，存在冒充官网/假版本；PICO 上用原版 Chiaki 旧包或带哈希的社区 debug 分叉，并知悉风险。
- **普通 Android 录屏 App 录制 VR 画面**：MediaProjection 类录屏在独立 VR 合成面上大概率黑屏；用系统录屏或 PDC。

---

## 六、证据边界与后续维护

1. **OS 6 / Space Pro 实测窗口**：Space Pro 于 2026-12-02 在中国上市，OS 6.3.0 真机基线（Android 16 SDK 36、免 Root ADB 侧载、GMS-Free、16 KB 对齐要求）已由本仓探针确认；但 DeoVR 播放、Wolvic WebXR、Steam Link/VD/ALVR 串流、RetroArch/Dolphin/QuestCraft 在 OS 6 上的长期表现仍需按第二节验收步骤积累现场记录。表中 `[兼容待验]` 条目不应视为已验证。
2. **区域与价格快照**：全球商店部分商品价格/支持机型字段在核验网络出口被 PICO 区域判定拦截（`110004 no offer in this region`），未取到美元数字；Virtual Desktop、Rec Room、DeoVR 全球价以头显商店或国际账号页面为准。国区价格来自 2026-12-04 商店接口/页面。
3. **CLI 命令现状**：本文所有 `spacepro` 命令均对应 v0.3.0 已发布命令树（`gaming install`、`offline sideload`、`system verify-apk/phantom-fix`、`doctor`、`wireless`）；`spacepro app install/deploy` 为 [`CLI_PROPOSALS.md`](CLI_PROPOSALS.md) 中的规划命令，落地后应以清单文件替换 2.4 的手写批处理。
4. **链接维护**：商店 item ID 与 GitHub Release 版本会随更新变化；若链接失效，从应用官网「Download / PICO」入口或 PICO 商店内搜索应用名重新定位，并重新核对哈希台账。

## 相关文档

- [分发、侧载与商店上架指南](../DISTRIBUTION_AND_STORE.md)（开发者模式、ADB、16 KB 合规、PDC）
- [OS 6 商店应用与开发对照](../OS6_APP_EXPLORATIONS.md)（国区 395 商品巡检、播放器/文件/创作实测线索）
- [无线与网络工作流](../WIRELESS_AND_NETWORKING.md)（Tailscale 真机安装、VPN 共存、保活）
- [陷阱与硬件 Bug](../PITFALLS_AND_HARDWARE_BUGS.md)（Phantom Process Killer、16 KB ELF、音频劫持）
- [CLI 提案：`spacepro app deploy`](CLI_PROPOSALS.md)（声明式多应用清单）
- [PICO OS 6 / Space Pro 官方 FAQ](https://developer.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/) · [PICO OS 6 开发者页](https://developer.picoxr.com/pico-os-6/) · [Space Pro 中国产品页](https://www.picoxr.com/cn/products/pico-space-pro)
