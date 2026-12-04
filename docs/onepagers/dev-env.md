# 开发环境一页纸：版本矩阵 → 第一个空间应用 → 真机调试/截图录屏/Soak/常见报错

> 核验日期：**2026-12-05**。适用设备：**PICO Space Pro（型号 B3110，PICO OS 6.3 / Android 16 / 内核 6.12，芯片平台 SM8850P）**；量产机 Bootloader 锁定（`flash.locked=1`、verifiedbootstate=green、SELinux Enforcing），本页全部操作免 root。设备规格与售价见 [ECOSYSTEM_AND_REVIEWS.md](../ECOSYSTEM_AND_REVIEWS.md)：中国大陆 2026-12-02 开售，16+256GB 定价 ¥15,999、16+512GB ¥17,499（前五日首发价 ¥13,499 / ¥14,999；来源：PICO 官网参数页、Road to VR，仓库索引日期 2026-12-03）。
>
> 来源代号：**[TC]** [TOOLCHAIN_AND_WORKFLOWS](../TOOLCHAIN_AND_WORKFLOWS.md)｜**[RT]** [SPATIAL_DEV_ROUTES](../SPATIAL_DEV_ROUTES.md)｜**[FN]** [DEVELOPER_FIELD_NOTES](../DEVELOPER_FIELD_NOTES.md)｜**[DOD]** [DOD_QUALITY_GATE](../DOD_QUALITY_GATE.md)｜**[SUB]** [SUBMISSION_READINESS](../SUBMISSION_READINESS.md)。版本基线核对于 2026-12-02/04，网页来源随文附链接。

## 1. 先给结论

**最少能跑（原生 Spatial Compose 路线）**：Apple Silicon Mac 或 Windows 独显机；Node.js ≥ 20；JDK 17；Android SDK Platform 35 + Build-Tools 35；Gradle wrapper 8.13 + AGP 8.13.2 + Kotlin 2.1.20；PICO Spatial SDK BOM `com.pico.spatial:bom:6.3.4`；`@picoxr/pico-cli@1.0.0`；ADB Platform-Tools 37.0.3。[RT][TC][FN]（pico-cli 的 Node 要求见 [npm 包页](https://www.npmjs.com/package/@picoxr/pico-cli)：`version 1.0.0`、`engines.node >=20`）

**推荐配置**：JDK 21（Temurin）；Android Studio 2025.1.x+（推荐 2026.1.4）+ PICO Spatial Plugin 6.3.0（插件主副版本必须与 SDK/模拟器严格对齐）；PICO Developer Center 1.5.1（1.5.0 起适配 Space Pro 并移除登录与 Test Plan 门禁，零账号可用）；真机优先 USB 或锁定 5/6 GHz Wi-Fi。[RT][TC]

**十条别踩的坑**：

| # | 坑 | 正确做法 | 来源 |
|---|---|---|---|
| 1 | 本机默认 `java` 是 JDK 25，Gradle 8.13/AGP 8.13.2 构建失败 | 构建前显式切 JDK 17 或 21（`JAVA_HOME`）；云构建口径同为 JDK 17、Java/Kotlin target ≤17 | [SUB] |
| 2 | PDC 投屏/诊断与 PICO Connect（`ps_server`）并发抢占串流句柄 | 用 PDC 前退出 PC 端和头显端 PICO Connect，反之亦然 | [TC] |
| 3 | `scrcpy` 带音频转发后，头显音乐输出脱离扬声器 | 所有 scrcpy 命令一律加 `--no-audio` | [TC] |
| 4 | Spatial SDK 6.3.4 实验 API 运行时直接异常退出 | 除 Kotlin Opt-In 外，Manifest `<application>` 内加 `<meta-data android:name="pico.spatial.use_experimental_api" android:value="1"/>` | [RT] |
| 5 | 上游 Compose 与 Spatial UI 类冲突 | `app/build.gradle.kts` 的 `configurations.all` 排除 `androidx.compose.ui:{ui,ui-graphics,ui-text}` 与 `androidx.compose.foundation:foundation` | [RT] |
| 6 | `pico-cli url launch --url ...` 只在 PICO Browser 开普通网页 | 直拉 Web App 必须用 `--manifest-url http://<宿主>:<端口>/manifest.json` | [FN][RT] |
| 7 | 想 `fastboot flashing unlock` 或刷未签名分区 | 量产机硬件锁定；只做只读 `make root-check`，本仓功能全部免 root 运行 | [TC] |
| 8 | FlClash TUN 与官方 Tailscale 同时开 VPN 互相踢 | Android 同时只允许一个 VpnService；加密远程通道改用无 VPN 权限的 `spacepro-sshd`（端口 2222）或 `tailcat` | [TC] |
| 9 | 模拟器在 Intel Mac 上不可用 | 模拟器仅支持 Apple Silicon M1 Pro+（16GB+ 内存）或 Windows NVIDIA GTX 1060 8GB+ / 16GB+ | [RT] |
| 10 | 录屏文件存在就当验收证据 | 屏幕录制曾产出 0 字节/静帧；必须 ffprobe 核编码分辨率帧率并抽帧目检 | [FN][DOD] |

## 2. 版本矩阵（钉版，不要随手升级）

| 层 | 版本 / 坐标 | 备注 | 来源 |
|---|---|---|---|
| 设备 | PICO Space Pro `B3110`；PICO OS 6.3.0；Android 16；Linux 6.12；SM8850P | 真机 `getprop` 复核 | [TC][ECO] |
| JDK | **17（最低/云构建口径）或 21（本机推荐）**；字节码 target ≤17 | 不要用 JDK 25 跑本构建链 | [SUB] |
| Node.js | **≥ 20**（pico-cli engines 硬要求）；前端构建建议 22 LTS | `@picoxr/pico-cli@1.0.0` | [npm](https://www.npmjs.com/package/@picoxr/pico-cli) |
| Gradle | wrapper **8.13** | Vibe Lab 云构建同口径 | [SUB] |
| Android Gradle Plugin | **8.13.2** | pico-cli 6.3.4 新建模板钉版 | [RT] |
| Kotlin | **2.1.20** | 与新模板配套 | [RT] |
| compileSdk / targetSdk | **35** | 云构建允许 36；新模板 minSdk 35，兼容示例 WelcomeSpace 用 26，云口径 minSdk ≤35 | [RT] |
| Android SDK | Platform 35；Build-Tools 35.0.0（字段实测 `aapt2` 亦用 36.0.0）；Platform-Tools 37.0.3 | ADB 命令按 37.0.3 口径 | [FN][RT] |
| Spatial SDK（Kotlin） | `com.pico.spatial:bom:6.3.4`；资产插件 `id("com.pico.spatial.tools")` 6.3.0 | Maven 仓 `https://artifact.bytedance.com/repository/Volcengine`；禁止 `mavenLocal()` 与私有凭据 | [RT] |
| Unity 路线 | PICO Unity SDK `com.bytedance.pico.xr` **6.3.2** + Spatial Adapter **6.3.0**；PICO XR/OpenXR 模式 Unity 2022.3.15f1+，PICO Spatial Shared 模式 Unity 6000.0/6000.3（推荐 URP） | UPM：`https://github.com/Pico-Developer/PICO-Unity-SDK.git?path=/XR#main` | [RT] |
| WebSpatial 路线 | `@webspatial/react-sdk@2.0.0` + `@webspatial/core-sdk@2.0.0`；Web App Runtime 为 Chromium M138 | 普通浏览器自动优雅降级为 2D | [RT] |
| CLI / IDE / 投屏 | `@picoxr/pico-cli@1.0.0`；Android Studio 2025.1.x+（推荐 2026.1.4）+ PICO Spatial Plugin 6.3.0（CN/Global）；PDC 1.5.1 | 官方 CLI 文档 <https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/>；资源下载 <https://developer-cn.picoxr.com/resources/> | [TC][RT] |

## 3. 第一个空间应用（两条最快路径）

**路径 A：原生 Spatial Compose（能力最全，推荐）**

```bash
npm install -g @picoxr/pico-cli            # 需要 Node >= 20
pico-cli setup --agent-tool claude-code codex antigravity --region row --yes
pico-cli doctor --format json              # 体检 Node/ADB/SDK/设备，无 error 再继续
pico-cli project create --sdk-type spatial --template planar \
  --name MyApp --package com.example.myapp --dir ./MyApp
cd ./MyApp                                 # Android Studio 打开，Gradle JDK 选 17/21
./gradlew :app:assembleDebug               # 命令行构建验证
```

模板已配好 Volcengine Maven 仓、AGP 8.13.2、Kotlin 2.1.20、SDK 35。三种空间入口：`planar` 平面窗（Shared Space，默认在用户前方约 1.75m）、`volumetric` 体积盒（声明宽高深、超界裁剪）、`stage` 全空间（SensePack/TrackingPack 核心 API 必须在 Stage 内调用）。[TC][RT]

**路径 B：WebSpatial + React（零原生打包，最快出画面）**

```bash
npm install @webspatial/react-sdk@2.0.0 @webspatial/core-sdk@2.0.0
# tsconfig: "jsx": "react-jsx", "jsxImportSource": "@webspatial/react-sdk"
# <head> 引入 /manifest.webmanifest（键名必须 snake_case，含 xr_main_scene）
# 宿主目录起静态服务后：
pico-cli url launch --manifest-url http://localhost:8765/manifest.json
```

桌面 Chrome 打开 `chrome://inspect` 可直接断点调试头显内空间 DOM 与 Console。官方 Web 运行环境说明：<https://developer.picoxr.com/document/web/>；WebSpatial 入门：<https://webspatial.dev/docs/introduction/getting-started>。[RT]

**检查方法**：`pico-cli doctor --format json` 无 error；`./gradlew :app:assembleDebug` 成功；`adb devices -l` 列出 B3110；头显中出窗且手柄/gaze 可交互。

## 4. 真机调试

1. 头显「设置 → 开发者选项」打开 USB 调试，USB 连电脑后在头显弹窗允许；`adb devices -l` 应列出设备（ADB 官方文档：<https://developer.android.com/tools/adb>）。[TC][FN]
2. **无线**：开发者选项 → 无线调试，先 `adb pair <头显IP>:<配对端口>`，再 `adb connect <头显IP>:<调试端口>`，最后 `pico-cli device connect <头显IP>:<调试端口>`；或插线执行 `make wireless-bootstrap`，一次打通无线 ADB（tcpip 5555）、`spacepro-sshd`、`tailcat` 与 pico-cli Wi-Fi 目标。[TC]
3. 安装与日志：`adb install -r app/build/outputs/apk/debug/app-debug.apk`；`adb logcat` 过滤 `FATAL EXCEPTION` / `ANR`。
4. **USB 与无线同时枚举同一台时**：用 `adb devices -l` 的 transport id 分别执行 `adb -t <id> shell getprop ro.serialno`，确认两路序列号相同；再查 `adb forward --list` 与 `adb -t <id> reverse --list`，确认应用流量实际走哪条映射。拔线后连不上宿主，多半是 reverse 映射绑错传输或被重复绑定改道——在当前传输上重建映射。[FN]
5. 进阶：`pico-cli scene-inspector start --device <serial> --package <pkg> --pid <pid> --format json` 实时检视/修改 Entity 与 Component；`pico-cli perf trace record --package <pkg> --duration 30 --output ./trace.perfetto-trace` 抓 Perfetto；Web 应用用 `chrome://inspect`。[TC][RT]
6. Unity 首次导入若 macOS 拦截 `libPicoAmbisonicDecoder.dylib` 等：`sudo xattr -r -d com.apple.quarantine "<PICO Unity SDK 目录>"`。[RT]

## 5. 截图、录屏与画面核验

> 命令区分：`pico-cli` 是官方 npm CLI；`spacepro` 是本仓库自带 kit CLI（soak、截图、证据封装），子命令参数以 `spacepro xr --help` 为准。[DOD]

| 目的 | 命令 | 验收要点 | 来源 |
|---|---|---|---|
| 空间截图 | `pico-cli capture screenshot --spatial --size 1920x1080 --out shot.png` | 普通 `screencap` 曾直接失败，优先 `--spatial` | [TC][DOD] |
| kit 封装截图 | `spacepro xr capture-shot --spatial --package <pkg> --launch --out screenshots/01.png` | 底层走 pico-cli，带 ADB 回退 | [DOD] |
| 头显视角录屏 | `spacepro xr capture-video --out video/demo.mp4` | 参数以 `capture-video --help` 为准 | [DOD] |
| 系统备选 | `adb exec-out screencap -p > shot.png`；`adb shell screenrecord /sdcard/demo.mp4` | 录屏/虚拟显示曾产出 0 字节，必须核验 | [DOD][FN] |
| 物理 VST 相机实拍 | `scrcpy -s <serial> --no-audio --video-source=camera --camera-id=0 --camera-size=1920x1080 --camera-fps=30` | 原图上下颠倒，OBS 垂直翻转 180° 纠正 | [TC] |
| 视频核验 | `ffprobe -v error -show_entries format=duration,size:stream=codec_name,width,height,r_frame_rate,nb_frames demo.mp4` | 再抽帧或 `ffmpeg ... -f framemd5 -` 确认画面真的在变化 | [DOD][FN] |

纪律：采集前先抓一帧查方向、分辨率、黑帧与隐私（空间截图可能拍到真实房间、通知、姓名水印）；证据必须绑定 head SHA 与 APK SHA-256，禁止复用旧 head 图片。[DOD][FN]

## 6. Soak、冷启与性能门槛（PR/提审/比赛前必过）

| 项 | 命令 / 口径 | 门槛 | 来源 |
|---|---|---|---|
| 30 分钟 soak | `spacepro xr soak-test --package <pkg> --duration 1800 --interval 30 --json` | 0 次 `FATAL EXCEPTION`、0 次 `ANR in <pkg>`、进程 PID 不重启；JSON 自动给 PSS 趋势（首末增长建议 ≤10%；CLI 的 Passed 只判存活/崩溃/ANR，内存阈值需人工按序列判） | [DOD] S1/S3 |
| 冷启动 | 先 `adb shell am force-stop <pkg>`，再 `adb shell am start -W -n <pkg>/<LaunchActivity>`，连测 5 次报中位/p95 | 团队目标 ≤3s 到首帧/可交互；平台审核线 5s 内出 VR/Loading、10s 内进主菜单 | [DOD] S2 |
| 帧率 / 帧时间 | `pico-cli perf trace record --package <pkg> --duration 30 --output t.perfetto-trace` 或 `spacepro xr perfetto`；核心场景每路线连续 ≥3min | 游戏/交互 ≥72 fps（媒体类 ≥60，冲 90）；p95 ≤13.9ms（90Hz 档 ≤11.1ms）；无成串 >50ms 尖峰；桌面帧率不能替代头显数据 | [TC][DOD] P1/P2 |
| 内存红线 | soak 并行 `dumpsys meminfo`（TOTAL PSS）与 `/proc/meminfo`，模型加载前后差分 | Shared Space 活跃多窗 RSS ≤2.5–3.0GB；轻载单应用 ≤3.2–3.5GB；独占 Full Space ≤4.5–5.0GB；严禁依赖 zRAM 换页 | [DOD] P4 |
| 热/电 | soak 同窗口采样 `dumpsys battery` 与温度节点 | Space Pro 满电连续 60min 不触发低电/过热警告（PICO 4/Neo3 系列为 45min） | [DOD] S3 |
| 发布包自检 | `apksigner verify --verbose --print-certs app-release.apk`；`zipalign -c -P 16 -v 4 app-release.apk`；`aapt2 dump badging app-release.apk \| grep native-code` | 仅 `arm64-v8a`；`.so` 16KB 页对齐；v2/v3 签名；release 非 debuggable、R8 开启、versionCode 递增；APK ≤3GB | [DOD] P5/5.3 |

## 7. 常见报错速查

| 症状 | 原因 | 处理 | 来源 |
|---|---|---|---|
| Gradle 报 class file version 错误或构建中途 JVM 异常 | 默认 JDK 25 与 Gradle 8.13/AGP 8.13.2 不兼容 | `export JAVA_HOME=$(/usr/libexec/java_home -v 21)`（17 亦可）后重跑；Android Studio 的 Gradle JDK 同步选 21 | [SUB] |
| `Could not find com.pico.spatial:bom:6.3.4` | 未加 PICO Maven 仓，或用了 `mavenLocal()`/私有凭据 | 在 Gradle 仓库列表加 `https://artifact.bytedance.com/repository/Volcengine`；依赖只走公开 Maven | [RT] |
| 调用实验 API 时应用直接闪退 | 6.3.4 起强制 Manifest 开关 | 加 `pico.spatial.use_experimental_api=1` meta-data 并保留 Kotlin Opt-In | [RT] |
| Compose 重复类 / UI 资源冲突 | 上游 Compose 与 Spatial UI 同包 | 按第 1 节坑 5 排除四个 androidx 模块 | [RT] |
| 插线能装 APK，拔线后应用连不上宿主 | 无线 reverse 映射属于另一 transport，或重复绑定改变了传输 | 按第 4 节第 4 步核对两路 serialno 与 `reverse --list`，在当前传输重建映射 | [FN] |
| `pico-cli url launch` 后是普通网页、没有空间窗 | 误用 `--url` | 改用 `--manifest-url`；确认 manifest 键为 snake_case 且含 `xr_main_scene` | [FN][RT] |
| 投屏唤醒返回 HTTP 200，OBS 仍是静帧/媒体 404 | 当轮媒体路径（如 `/test.flv?abr_pts=-800`）没有完整视频包 | `spacepro cast flv-check` 或 ffprobe 找第一个视频 tag；画面放递增标记，用 framemd5 判变化 | [FN][TC] |
| OBS 调 obs-websocket 改分辨率后崩溃 | macOS OBS 33.0.3 的 `SetVideoSettings` 触发 Qt 跨线程断言 | 退出 OBS 直接改 profile `basic.ini`；崩溃恢复卡壳时清理 `obs-studio/.sentinel/run_*` 残留锁 | [TC] |
| 无线 4K 投屏卡顿/带宽不足 | 双频合一路由使头显驻留 2.4GHz（实测约 258Mbps） | 锁定 5/6GHz 频段；长时投屏前查链路频段 | [TC] |
| 原生 WebView 点文件选择无反应 | 宿主未实现 `WebChromeClient.onShowFileChooser`，Android 默认取消 | 按文件类型/单选多选接系统选择器，用户取消时回空结果 | [FN] |
| 网页改好了，装机版本还是旧界面 | APK 内资源未更新，或同机并装了另一个包名客户端 | `unzip -Z1 <apk>` 逐文件比对；`apksigner verify` + `aapt2 dump badging` 核对包名/版本/签名；原位升级后冷启复查 | [FN] |
| scrcpy 后音频路由异常 | 音频转发改变了 `STREAM_MUSIC` 输出 | scrcpy 统一加 `--no-audio` | [TC] |
| 尝试解锁 Bootloader / root | 量产消费者版本硬件锁定 | 不要 `fastboot flashing unlock`、不要刷未签名 `init_boot`；`make root-check` 只读核查即可，开发不需要 root | [TC] |

## 8. 提交前一分钟自检

```bash
pico-cli doctor --format json
export JAVA_HOME=$(/usr/libexec/java_home -v 21)   # 或 17；切勿用 JDK 25
./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug
spacepro xr soak-test --package <pkg> --duration 1800 --interval 30 --json
apksigner verify --verbose --print-certs app-release.apk
zipalign -c -P 16 -v 4 app-release.apk
aapt2 dump badging app-release.apk | grep native-code   # 应只有 arm64-v8a
```

另需：≥4 张 head 同树真机截图、每个头条功能 10–30s 头显视角录屏（过 ffprobe/抽帧）、APK SHA-256 写入证据 manifest、默认简体中文与 Back 成栈。完整九镜头质量门与证据目录规范见 [DOD_QUALITY_GATE.md](../DOD_QUALITY_GATE.md)。[DOD]

---

## 深入阅读（仓库内详细文档）

- [TOOLCHAIN_AND_WORKFLOWS.md](../TOOLCHAIN_AND_WORKFLOWS.md) — pico-cli 常用工作流、PDC 1.5.1 官方直链、`spacepro-sshd`/`tailcat` 无 root 通道、三路视野采集与 OBS 4K、纯无线全控、Bootloader 核查
- [SPATIAL_DEV_ROUTES.md](../SPATIAL_DEV_ROUTES.md) — Unity / Spatial Compose / WebSpatial / 原生 OpenXR 四条路线的完整版本、模块与 API 对照
- [DEVELOPER_FIELD_NOTES.md](../DEVELOPER_FIELD_NOTES.md) — 2026-12-03/04 真机排障实录：传输映射、manifest 启动、投屏静帧判读、图标图层与签名核对
- [DOD_QUALITY_GATE.md](../DOD_QUALITY_GATE.md) — PR/Release 完成定义：量化阈值总表、证据包结构、采集命令速查、发布包自检顺序、九镜头评审
- [MAC_CONNECTION_TROUBLESHOOTING.md](../MAC_CONNECTION_TROUBLESHOOTING.md) — macOS 连接与投屏专项排障
- [PITFALLS_AND_HARDWARE_BUGS.md](../PITFALLS_AND_HARDWARE_BUGS.md) — 已记录的坑与硬件 bug 全集
- [WIRED_VS_WIRELESS_PARITY.md](../WIRED_VS_WIRELESS_PARITY.md) ／ [WIRELESS_AND_NETWORKING.md](../WIRELESS_AND_NETWORKING.md) — 有线/无线能力对照与网络方案
- [compliance/README.md](../compliance/README.md) — PICO 上架合规、审核阈值与商店素材规格
- [AGENT_ONBOARDING_PLAYBOOK.md](../AGENT_ONBOARDING_PLAYBOOK.md) — 零基础用户把环境配置交给 AI Agent 的一键手册

**官方入口**：[PICO CLI 安装并初始化（官方快速开始）](https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/) ｜ [PICO 开发者资源与下载（CLI/模拟器/Spatial Plugin）](https://developer-cn.picoxr.com/resources/) ｜ [PICO Space Pro 官方参数页](https://www.picoxr.com/cn/products/pico-space-pro/specs) ｜ [PICO Unity SDK（GitHub）](https://github.com/Pico-Developer/PICO-Unity-SDK) ｜ [WebSpatial 官方文档](https://webspatial.dev/docs/introduction/getting-started)

*本页是导航式一页纸：结论与命令可直接照做，阈值与细节以所链接详细文档和设备实测为准。版本信息核对日期 2026-12-05；SDK/CLI/IDE 升级后请同步修订本页并标注新日期。*
