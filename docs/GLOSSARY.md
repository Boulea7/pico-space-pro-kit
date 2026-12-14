# PICO Space Pro Kit 术语表（GLOSSARY）

> **核验基线：2026-12-05。** 本表收录 `pico-space-pro-kit` 文档与代码中反复出现的中英术语，按主题分组；每条给出与仓内代码 / 文档一致的定义，必要时链接深度文档。
> 证据口径分四级：**真机实测**（在 B3110 上通过只读命令或受控测试取得）、**官方公开**（PICO 开发者文档、官网、发布会、公开仓库等可复核来源）、**待复测**（已有现场记录，但需在当前固件 / 网络 / 配件条件下重新验证）、**未验证线索**（社区或第三方说法，尚未独立证实）。
> 常见问题见 [FAQ.md](FAQ.md)，文档总索引见 [README.md](README.md)；本表共 45 条。

## 一、项目与命令入口

- **spacepro**：本仓主程序，Go 编写的 Agent-First 超级 CLI（`cmd/spacepro`，v0.3.0，Go 1.24，依赖仅 cobra / pflag / pty / x/crypto 等少量库），同一批 Cobra handler 服务人类表格、JSON envelope 与 MCP 三种接口。
  项目口径为 **13 个命令组**（`wireless`、`mac`、`offline`、`xr`、`system`、`cast`、`gaming`、`netdeck`、`captions`、`gazedrop`、`mcp`、`schema`、`skill`），外加独立的 `doctor` 顶层审计；`--help` 共列 14 个非内置命令。契约见 [`../skills/spacepro/SKILL.md`](../skills/spacepro/SKILL.md)。

- **spacepro-sshd**：仓内自带的纯静态 `linux/arm64` Ed25519 SSH 服务（`cmd/spacepro-sshd`，`CGO_ENABLED=0`），默认监听设备 `0.0.0.0:2222`，主机密钥与 authorized_keys 放在 `/data/local/tmp/.spacepro-ssh/`，默认 shell 为 `/system/bin/sh`。
  支持 exec、`direct-tcpip` 与 `tcpip-forward`（即 `ssh -R`），是锁机态免 Root 远程 shell 的底座，见 [无线与网络](networking/WIRELESS_AND_NETWORKING.md)。

- **`@picoxr/pico-cli`**：PICO 官方 npm CLI（2026-12-05 npm latest 核验为 `1.0.0`），提供设备连接、项目脚手架、模拟器、`app-function`、scene-inspector、perfetto、capture 等能力。
  `spacepro` 在其之上做编排、安全分级、脱敏与 MCP 包装；安装与共存规则见 [工具链与工作流](getting-started/TOOLCHAIN_AND_WORKFLOWS.md)。

- **PICO Connect（PICO 互联）与 PDC**：PICO Connect 是官方 PC 串流 / 互联软件（设备 / PC 侧进程 `ps_server`，官网 `picoxr.com/cn/software/pico-connect`）；PDC（PICO Developer Center）是官方开发者工具，文档基线版本 `1.5.1`（1.5.0 起适配 Space Pro 并移除登录与 Test Plan 门禁）。
  两者串流句柄互斥：不得杀掉 `ps_server`，也不得在 PICO Connect 活跃时用 PDC 投屏接管。

- **SKILL 与 `spacepro skill export`**：SKILL 是带 YAML frontmatter 的 `SKILL.md` Agent 技能文件；仓内签入 [`skills/spacepro/SKILL.md`](../skills/spacepro/SKILL.md) 为 65 行 / 约 880 词的紧凑契约（命令组、退出码、8 条硬护栏），[`skills/spacepro-zero-to-hero/SKILL.md`](../skills/spacepro-zero-to-hero/SKILL.md) 为 250 行零基础全流程手册。
  `spacepro skill export --target claude-code|codex|antigravity|cursor|all` 按目标客户端生成更长的技能文件（v0.3.0 的 claude-code 产物实测 1451 词 / 10,718 字节）。

## 二、设备、系统与芯片

- **B3110 / SM8850P / swan / canoe**：同一台 PICO Space Pro 在不同语境的四个标识，引用数字时需注意出处口径。
  零售型号为 **B3110**；设备构建代号为 **swan**（实测构建指纹含 `..._swan_b19009_user`）；离线基准文档记录主板平台代号为 **canoe** 并配 **PICO Luna** 协处理器；高通 SoC 型号为 **SM8850P**（Oryon CPU / Adreno 840 GPU）。详见 [SM8850P 离线基准](device-field-notes/SM8850P_OFFLINE_BENCHMARKS.md)。

- **PICO OS 6 / Android 16**：Space Pro 量产机系统基线，实测 PICO OS `6.3.0`、Android 16（SDK 36）、国行 GMS-Free 固件；PICO OS 6 在 Android 之上提供 Spatial Engine、Cloud Crystal 设计语言与 Web App Runtime。
  空间运行分 **Shared Space**（多窗口 / 多立体应用共存，系统统一合成）与 **Full Space**（单应用独占，用于手势骨骼、眼动、场景感知与裸 OpenXR）。

- **GKI 6.12.58**：设备 Linux 内核为 `6.12.58-android16-6-...`，属于 Android 16 的 GKI（Generic Kernel Image）体系；分区布局含 A/B `init_boot`。
  这是未来若官方开放解锁后适配 Magisk / KernelSU LKM 的前提，当前锁机态不可写。

- **arm64-v8a**：Android 64 位 ARM ABI（ELF 机器类型 `EM_AARCH64`）。
  PICO OS 6、Vibe Lab 与本套件预检都要求只交付 `arm64-v8a`，不打包 `armeabi-v7a` / `x86` 等 32 位 ABI；`spacepro offline sideload` 与 `SP-ANDROID-002` 规则会检查。

- **16 KB ELF 对齐（`0x4000`）**：Android 16 要求原生 `.so` 的 `PT_LOAD` 段 `p_align >= 0x4000`（16384 字节，即 16 KB 页对齐）；构建方式为 NDK r27+ 加链接参数 `-Wl,-z,max-page-size=16384`，并配置 `jniLibs { useLegacyPackaging = false }`。
  `SP-ELF-16K` 用纯 Node ELF 解析器检查，`spacepro offline sideload` 内置同样预检（`--skip-elf-check` 可绕过）。

- **AVB / vbmeta / `verifiedbootstate`**：Android Verified Boot 启动校验链。量产机只读属性为 `ro.boot.flash.locked=1`、`ro.boot.verifiedbootstate=green`、`ro.boot.vbmeta.device_state=locked`，叠加 `ro.debuggable=0` 与 SELinux Enforcing，构成硬件锁定 verdict。
  `spacepro system root-check` 与 [`../scripts/spacepro-root-helper.sh`](../scripts/spacepro-root-helper.sh) `check` 采集这些属性；结论专题见 [Root 与 Bootloader](root/ROOT_AND_BOOTLOADER.md)。

- **A/B 槽与 `init_boot`**：设备采用 A/B 无缝更新分区，含 `init_boot_a/b`、`boot_a/b`、`vbmeta_a/b`；Android 13+ 的 GKI 把通用 ramdisk 放在 `init_boot`，Magisk 类方案在已解锁设备上针对当前活动槽的 `init_boot` 修补。
  本仓 root-helper 的 `flash` 子命令按槽生成 fastboot 命令、默认 dry-run，且只在 `flash.locked=0` 且状态为 `orange` 时执行。

- **AVF / Gunyah / Microdroid**：AVF（Android Virtualization Framework）是 Android 虚拟化框架，Gunyah 是高通 hypervisor，Microdroid 是其受保护 pVM。
  Space Pro 虽预装 `com.android.virtualization.terminal`（v16），但出厂禁用 `VmTerminalApp`；经 shell 强拉 `--protected` Microdroid 约数秒会触发看门狗复位重启，因此不能把 AVF 当常驻 Linux 容器，见 [内置工具与架构](spatial-development/BUILTIN_TOOLS_AND_ARCHITECTURE.md)。

- **FastRPC**：高通 Hexagon DSP / NPU 的远程调用机制，设备上有 `/dev/fastrpc*` 节点与相关公共库；端侧 LLM / 语音可经 FastRPC 走 Hexagon HTP / NPU。
  基准文档提醒使用洁净命名空间，切勿把 `/vendor/lib64` 加入 `LD_LIBRARY_PATH`；详见 [离线 AI 与 Air-Gap 工作流](device-field-notes/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 与 [SM8850P 基准](device-field-notes/SM8850P_OFFLINE_BENCHMARKS.md)。

- **OpenXR 运行时与 170 扩展**：设备加载链为 `/vendor/etc/openxr/1/active_runtime.json` → `libopenxr_forwardloader.so` → `XRRuntime.apk`（`libpxrruntime.so`）；真机提取运行时导出 **170 个扩展**，关键包括 `XR_FB_passthrough`、`XR_PICO_passthrough`、`XR_PICO_camera_image`、`XR_PICO_eye_tracking`、`XR_EXT_spatial_mesh/plane/anchor` 等。
  `spacepro xr openxr-probe` 与 [`../examples/openxr-native/`](../examples/openxr-native/) 可复跑枚举。

- **Cloud Crystal（云晶玻璃）**：PICO OS 6 的空间 UI 设计语言与材质体系，核心是半透明、校准过的玻璃表面和单一清晰层级。
  WebSpatial 用 CSS `--xr-background-material: thin|translucent|transparent|none`，Spatial Compose 用 `PicoTheme` 与 `Modifier.backgroundMaterial(...)`；`CE-001` 等规则专门拦截不透明 `#fff/#000` 窗板与堆叠纯色背景。

## 三、连接、网络与采集

- **ADB over TCP/TLS 无线调试**：Android 11+ 无线调试在本仓分两层——Layer 1 是插线约 3 秒执行 `adb tcpip 5555` 开明文 TCP ADB（整机重启后复位）；Layer 2 是 Android 16 原生 TLS 无线调试（配对码 + 动态 `service.adb.tls.port` + mDNS，可纯头显 UI 配对）。
  `spacepro wireless tls-enable` 与 `probe-settings` 负责启用并探测被 OEM 折叠的设置 Intent；完整架构见 [无线与网络](networking/WIRELESS_AND_NETWORKING.md)。

- **UsbFfs**：USB Function File System，Android 经 USB 暴露 ADB 的传输模式。
  关键陷阱：无线 parity 运行时若对 USB 串口执行 `adb -s <usb-serial> reverse`，反向隧道会被重绑到 UsbFfs 传输，拔掉 USB 时全部反向端口被清空；本仓护栏要求反向隧道只绑无线 `127.0.0.1:15555`，或走 `spacepro-sshd` 的 `ssh -R`。

- **端口映射（15555 / 12222 / 13342）**：桥接在 Mac 回环上把本地端口转发到设备端口，约定为 **ADB `:5555 → 127.0.0.1:15555`、sshd `:2222 → 127.0.0.1:12222`、FLV `:3342 → 127.0.0.1:13342`**。
  由 `wireless bridge-install` 安装的 `com.boulea7.spacepro-wireless` LaunchAgent 运行 `tailcat forward --bind=127.0.0.1` 建立，也可用 `adb forward` 手工等价实现；歧义详解见 [FAQ Q5](FAQ.md#q5)。

- **HTTP-FLV 与 `abr_pts`**：头显 PicoCast 在设备 `:3342` 提供单路独占 HTTP-FLV，实测 `3840×2160@30`、约 15 Mbps，响应类型 `video/x-flv`（流首 `FLV\x01`）。
  拉流 URL 形如 `http://127.0.0.1:13342/test.flv?abr_pts=-800`；`abr_pts` 是该端点的时间戳 / ABR 对齐偏移参数（示例值 `-800`）；`spacepro cast flv-start` 负责唤醒推流、打印 OBS 配置并做媒体检查。

- **Reverse tunnel（`adb reverse` / `ssh -R`）**：与上面的 forward 方向相反，把 **Mac 上的伴随守护端口**映射进头显回环，供头显 App 访问本机服务。
  默认 8 个反向端口 `3333,8081,18660,18662,19514,9477,9488,9499` 对应 6 个守护进程（OpenLark 占 3333+8081，Persona 占 18660+18662，Buffin 占 19514，NetSight / HoloVoice / GazeDrop 各占一个，Neon Coaster 无隧道）；由 `wireless up --reverse-ports` 管理，`--tunnel-mode adb|ssh-r` 选择传输。

- **tailcat**：[`github.com/tailscale/tailcat`](https://github.com/tailscale/tailcat) 的无中心控制面 WireGuard P2P SSH + SFTP 工具；本仓交叉编译静态 `linux/arm64` 版推到 `/data/local/tmp`，以 `tailcat serve ... ssh,files,perf,2222,5555,3342` 同时转发 sshd、ADB 与 FLV 端口。
  它不申请 Android `VpnService`，可与 FlClash TUN 共存；同局域网 UDP P2P 往返现场测得约 `6.96 ms`（特定网络环境值，非通用 SLA）。

- **LaunchAgent**：macOS 用户级 launchd 服务，plist 位于 `~/Library/LaunchAgents/`，用 `launchctl` 加载 / 核查。
  本仓涉及三个标签：`com.boulea7.spacepro-wireless`（tailcat 端口桥）、`com.boulea7.spacepro-mic-guard`（Swift CoreAudio 护麦，源码内嵌于 `internal/mac/audio_guard_swift.go`）、`local.spacepro.wear-guard`（佩戴联动 `caffeinate` 保活）。

- **FlClash / TUN / 单 VpnService**：FlClash 是开源 Clash Meta Android 客户端（包名 `com.follow.clash`，arm64），其 TUN 依赖 Android `VpnService`；Android 同时只允许一个基于 `VpnService` 的全局 TUN 代理存活，所以 FlClash TUN 与官方 Tailscale App 不能同时开启 VPN。
  需要加密远程开发通道时改用不占 VPN 权限的 `spacepro-sshd` / tailcat，即可与 FlClash 同时在线。

- **Air-Gap（气隙）工作流**：无路由器 / 无外网的离线开发与出行模式，包括 `offline probe` 硬件基线、`offline tunnel --profile all|openlark|persona|buffin|netsight|holovoice|gazedrop` 的 USB/SSH 端口矩阵、`scripts/offline-llm-pack.sh` 模型包下载（SHA-256 校验后推送）、零路由器传输矩阵与旅行前重启检查。
  完整流程见 [离线 AI 与 Air-Gap 工作流](device-field-notes/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)。

- **MS2130 UVC**：MacroSilicon MS2130 是常见 USB-C UVC HDMI 采集芯片；Space Pro 内核已启用 `CONFIG_USB_VIDEO_CLASS=y` 与 USB host。
  协商到 USB 3.0 SuperSpeed（`5000M`）时可输出无压缩 `YUY2 1080p60`（延迟最低），退化为 USB 2.0（`480M`）时只有高延迟 MJPEG；避坑规律：关 PS5 HDCP、先供 PD 电再接 HDMI 后插计算盒、USB-C 插头旋转 180° 重插，见 [实战缺陷库](device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md)。

- **CoreAudio AudioGuard（护麦）**：针对 PICO Connect 麦克风缺陷的 macOS 守护——即使头显麦克风关闭（`audio.mic=false`），`PICO Connect TMP/settings.json` 中 `changeDefaultMic=true` 仍会在每次重连时让 `ps_server` 硬件静音外部 USB 麦（`mute=1`）并把默认输入切到“PICO 虚拟麦克风”。
  `spacepro mac audio-guard install --prefer-mic <名称> --fix-pico-settings --confirm` 修复配置并安装零轮询 Swift CoreAudio LaunchAgent 监控恢复。

- **Phantom Process（幽灵进程杀手）**：Android 16 ActivityManager 的 Phantom Process Killer 默认上限约 32 个监控子进程，会把 `spacepro-sshd`、tailcat、Termux 后台服务运行几分钟后 SIGKILL。
  `spacepro system phantom-fix --confirm` 将 `max_phantom_processes` 设为 `2147483647`（等价 `device_config put activity_manager max_phantom_processes ...`）；`--status` 为只读核查。

## 四、CLI / MCP 契约与隐私

- **MCP（Model Context Protocol，stdio JSON-RPC 2.0）**：`spacepro mcp serve` 把同一批 Cobra handler 经标准输入输出暴露为 MCP 服务，工具名遵循 `spacepro_<命令组>_<子命令>`（连字符转下划线）。
  默认 `--readonly`（标志默认 true）暴露 **33 个只读工具**；显式 `--allow-write` 暴露全部 **61 个 = 33 read + 28 write**（v0.3.0 二进制 `mcp tools --json` 实测）；客户端最小配置见 [FAQ Q7](FAQ.md#q7)。

- **JSON envelope 与退出码 0–6**：`--json` 输出严格 stdout 的信封 `{ok, schema_version, command, device, data, error{code, category, message, retryable, requires_user_action, remediation, next_commands}}`。
  退出码契约：`0` 成功、`1` 运行时错误、`2` 参数校验、`3` 设备 / 守护离线、`4` 需确认（非 TTY 下变更命令不挂起）、`5` 资源冲突（如 PDC 与 PICO Connect 互斥）、`6` 锁机需解锁；机器可读目录可用 `spacepro schema [subcmd] --json` 导出。

- **redact 脱敏与 zero-leak 审计**：envelope 默认开启 redact（实现于 `internal/cli/redact.go`），自动掩码设备序列号（`PB3110` 开头完整串）、RFC1918 与 Tailscale CGNAT IP、token、私钥；`--no-redact` 仅用于本机调试。
  提交前 [`../scripts/zero-leak-audit.sh`](../scripts/zero-leak-audit.sh) 同时扫描工作树（含未跟踪非忽略文件）与 git 暂存区，覆盖序列号、内网 / CGNAT 地址、常见 token 前缀、私钥块与 SSH 公钥材料；命中只报告 `文件:行号`，不回显密钥内容。

- **App Functions（294 项 / 14 包 / safe·modify·high_risk）**：PICO OS 6 系统经 `pico-cli app-function` 暴露的静态自动化函数，真机导出共 **294 项、分布在 14 个系统 / 预装包**（`com.pico.assistant` 104、`com.picoxr.browser` 77、`com.picovr.store` 31 等）。
  `spacepro xr app-function` 把每项分为 `safe`（只读查询）、`modify`（导航 / 焦点 / 状态修改）、`high_risk`（关机重启、OTA、删云数据 / 文件、卸载、清浏览数据、停止串流、商店购买等，必须人工确认）；全量索引见 [App Functions 目录](spatial-development/APP_FUNCTIONS_CATALOG.md)。

## 五、空间开发与质量门禁

- **spatial-lint**：仓内自带的零依赖 Node.js（>=18，包名 `@pico-space-pro-kit/spatial-lint@1.0.0`，MIT）静态分析器，入口 `node tools/spatial-lint/cli.mjs --strict <dir>`，支持 `--json`、`--rules` 与 `spatial-lint-disable-next-line` 行内豁免。
  分析器覆盖 CSS / WebSpatial / Kotlin Compose / AndroidManifest / Gradle / webmanifest / PNG 图标 / ELF `.so`；2026-12-05 复跑 examples 49 文件 0 error / 0 warning、34 个 node 测试全过，说明见 [`../tools/spatial-lint/README.md`](../tools/spatial-lint/README.md)。

- **CE-001–CE-016 与 SP-\* 规则**：spatial-lint 共编码 **30 条规则**。`CE-001`–`CE-016`（16 条）是 PICO 官方空间 UI 反例：不透明窗板（CE-001）、过细 / 过小字体（CE-002）、列锚错位（CE-003）、重复标题（CE-004）、主题被替换（CE-005）、图标资产缺失（CE-006）、横幅未跨列（CE-007）、滚动容器溢出（CE-008）、标题对齐（CE-009）、重造标准控件（CE-010）、弹窗缺关闭生命周期（CE-011）、导航拥挤（CE-012）、空状态重复（CE-013）、按钮融入底色（CE-014）、`sui-button` 简写（CE-015）、slot 布局藏在 CSS 类（CE-016）。
  14 条 `SP-*` 为平台 / 工程门禁：`SP-MANIFEST-001/002`、`SP-A11Y-001`、`SP-ERG-001/002/003`、`SP-ANDROID-001..004`、`SP-PXRC-R1001`、`SP-VIBELAB-001`、`SP-ELF-16K`、`SP-WEBSPATIAL-001`。

- **PXRC-Package-R1001 与 R1001 三层图标**：PICO 商店 / PICO Space Program 对 Space Pro 应用图标的硬规范——`1024×1024` PNG（Display P3），包含 **2–3 个图层**（1 层不透明背景 + 1–2 层前景，按 `mesh.svg` 的中心 / 扩展 / 缓冲三区构图）。
  内切圆内像素必须 `alpha === 255` 全不透明、零半透明边缘且无烘焙阴影 / 高光；`SP-PXRC-R1001` 用纯 Node PNG 解码器校验尺寸与不透明性。

- **Vibe Lab**：PICO 的轻量创作者分发通道（经 `pico-release-cli-cn` 与 `vibelab.yaml` 提审，审核周期短于传统商店，优先中国区，美国区暂未开放）。
  准入要求 `arm64-v8a` + 16 KB ELF 对齐 + R1001 分层图标 + `1024×1024` 图标、`2560×1440` 宽幅海报、`1024×1024` 方形海报；经 Vibe Lab 提交 PICO Space Program 参赛作品须带前缀 `【PICO Space Program 参赛作品】`。

- **PICO Space Program**：PICO 2026 年底面向 PICO Space Pro 的开发者大赛，双赛区。中国区由 PICO 开发者社区主办（`spaceprogram-cn.picoxr.com`），提交窗口 2026-11-25 至 2026-12-19，线下真机测期 12-04 至 12-18，12-26 北京决赛；海外 “Build with AI” 由 XR Bootcamp 执行、走 Devpost，提交至 2027-02-01，无需实体头显（官方模拟器 + pico-cli 评审）。
  共同基本要求包括多窗口、30 分钟无崩溃运行，开源可二次开发有加分；详见 [竞赛与奖励指南](ecosystem/CONTESTS_AND_AWARDS.md)。

- **WebSpatial（`@webspatial/react-sdk` 2.0.0 / Chromium M138）**：PICO OS 6 内置三套均基于 Chromium M138 的内核（Web App Runtime / PICO Browser / WebView），其中仅 Web App Runtime 完整支持 WebSpatial API；技术栈为 `@webspatial/react-sdk@2.0.0` + `@webspatial/core-sdk@2.0.0`，配合空间 CSS（`enable-xr`、`--xr-back`、`--xr-background-material`、`--xr-depth`）与 `<Model>` / `<Reality>` 组件。
  网页经 `app.webmanifest` 的 snake_case `xr_main_scene` 配置即可被 `pico-cli url launch --manifest-url ...` 直接升级为多窗 3D 空间应用，无需原生打包壳；路线对比见 [空间开发路线](spatial-development/SPATIAL_DEV_ROUTES.md)。

- **Spatial Compose 6.3.4**：PICO 原生 Kotlin / Jetpack Compose 空间应用主力栈，BOM 为 `com.pico.spatial:bom:6.3.4`（compileSdk / targetSdk 35，模板 AGP 8.13.2、Kotlin 2.1.20）；模块包括 Foundation/Core ECS、Spatial UI（`PicoTheme`、`TitleBar`、`SideNavigation`、`Subwindow`、`Modifier.backgroundMaterial`）、Sense Pack 与 Tracking Pack（HMD / 手柄 / 26 关节手 / 眼动）。
  三种容器入口为 `Planar`（平面窗）、`Volumetric`（体积盒）、`Stage`（Full Space）；6.3.4 起实验 API 还须在 manifest 加 `pico.spatial.use_experimental_api=1`。

- **Unity Spatial Adapter 6.3.0**：Unity 路线的空间适配包 `com.bytedance.pico.spatialadapter` `6.3.0`，配合统一后的 PICO Unity SDK `com.bytedance.pico.xr` `6.3.2`（原 `com.unity.xr.picoxr` 与 openxr 包已合并）与 Unity 6 LTS（`6000.0/6000.3`，URP）使用。
  Spatial 模式下由 `SpatialCamera` 与系统统一合成，提供 `XRSpatialPointerInteractor` 和 Play-to-PICO 热同步；Full Space 的 MR / 手部 / AR Foundation 仍走 PICO XR / Unity OpenXR 模式；示例见 [`../examples/unity-spatial/`](../examples/unity-spatial/)。

- **LiteRT / QNN**：LiteRT（原 TensorFlow Lite）的 `.tflite` 是 PICO SpatialML 端侧推理首选模型格式；系统通过 `ModelOperatorConfiguration` + `SecureMRModelType.LiteRtModel` + `LiteRtModelConfiguration(SecureMRModelTarget.Npu, ...)` 调度高通 NPU / QNN 运行时 JIT 编译，相机帧与张量可留在 Secure Mode 沙箱内。
  SDK 6.3.2 已明确弃用离线 QNN context binary 流程；仓库 [`../examples/spatialml-litert/`](../examples/spatialml-litert/) 提供 `inspect_litert_pipeline.py` 与 Kotlin 回读片段。

- **sherpa-onnx**：k2-fsa 开源的端侧语音识别 / 语音活动检测 / 说话人工具包；HoloVoice XR 离线字幕栈使用 `sherpa-onnx v2.0.3` 的 ARM64 自包含模型（ten-vad、SenseVoiceSmall 480ms 流式中英双语、3dspeaker CAM++ 声纹等），目标 RTF `< 0.3`，不依赖 GMS。
  部分设备 / 模型组合曾遇到 `SIGILL`（缺陷库编号 #3490），需按 [离线 AI 文档](device-field-notes/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) 选择模型与线程数。

- **Roborazzi 渲染帧 vs 真机截图口径**：Roborazzi 是 Android JVM / Robolectric 截图测试库，用于在 CI 中渲染 Compose 帧并做回归对比；公开伴随应用 `store/screens/real-*.png` 多为 Roborazzi 在 JVM 渲染的真实 Compose 帧（常见 2240×1360 / 2240×1640 等分辨率），**不是头显实拍**，引用展示素材时必须标注该口径。
  真正的机捕获素材是各应用仓 `docs/media/*-headset.png` 与 kit 的 v0.3.0 集锦 WebP / MP4；两类素材不能混作“真机验收”证据，台账见 [伴随应用目录](ecosystem/COMPANION_APPS_CATALOG.md)。

## 六、生态与社区

- **伴随应用台账（20 公开仓 + 3 私有项目）**：公开生态为 `netsight-mr` 加 19 个 `*-xr` 仓库，共 **20 个公开伴随仓**；套件 CLI 直接托管的 4 个基础设施仓为 NetSight MR（`:9477`）、HoloVoice XR（`:9488`）、GazeDrop XR（`:9499`）与 Neon Coaster XR（无隧道端口），2026-12-04 批量发布的 16 款包括 WordSpace、FocusSpace、GazeRepel、CloudBreath、LampLetters、SpatialFiles、MemeMuseum、TraceSpace、LaserParty、TracingTable、PhotoSpace、FitCounter、SpatialPuzzle、MusicSpace、OpenStereo、SlideSpace。
  OpenLark、Persona、Buffin 是私有 / 本地伴随项目（GitHub 地址 404 属预期），kit 全新 clone 可独立使用；唯一权威台账是 [COMPANION_APPS_CATALOG.md](ecosystem/COMPANION_APPS_CATALOG.md)。

- **contrib.rocks / star-history**：两个免 token 的公开 README 嵌入服务；`contrib.rocks/image?repo=Boulea7/pico-space-pro-kit&max=400&columns=20` 生成贡献者头像网格并链接到 `/graphs/contributors`，`api.star-history.com/svg?repos=Boulea7/pico-space-pro-kit&type=Date` 生成 Star 历史曲线（官方片段提供 dark / light 两套 source）。
  根 README 的「贡献者」与「Star History」章节使用这两个服务，入口见 [`../README.md`](../README.md)。

---

> 本表随代码与文档同步维护；若某条术语与仓内实现冲突，以代码和带核验基线的深度文档为准，并按 [`../CONTRIBUTING.md`](../CONTRIBUTING.md) 的流程提修正。
