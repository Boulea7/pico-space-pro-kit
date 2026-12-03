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
   - **PICO OS 原生网页投屏（HTTP-FLV / WebRTC）**。此前一次会话的头显心跳报告 `3840×2160`、编码约 `29.94 fps`。使用下面的媒体检查确认当前会话能出流，再把 OBS 投影窗口共享到会议。人声走麦克风时，在 OBS 静音该视频源可避免回声。
   - **USB Camera-id=0**（`scrcpy --no-audio --video-source=camera --camera-id=0`）：约 29 fps 物理 VST 相机原图（图像上下颠倒，OBS 可垂直翻转 `180°` 纠正），适合硬件光学与手势实拍。
   - **`tools/spatial-cast/spatial_cast.swift`**：通过 `adb exec-out screencap --spatial -j` 直接吐出合成画面 MJPEG/JPEG（受限于系统 `ISpatialScreencapProxy` 回读，约 1.8–4 fps），无任何光流插帧伪影，适合自动化截屏巡检与低频备用源。

### 4.2 在 OBS 中接收 4K HTTP-FLV 并共享投影窗口

会议摄像头模式曾出现文字模糊与本地自视镜像。下面的步骤将 HTTP-FLV 接入 OBS，再共享独立的预览窗口。该次测试在本机观察到了投影和共享选择器，接收端的清晰度、方向和帧率需要另行测量。

1. **建立官方网页会话并检查媒体。** 先选择 USB 设备与空闲本地端口。以下命令准备转发并打印媒体地址。

   ```bash
   spacepro --device "$USB_SERIAL" cast flv-start --transport usb --local-port 13342 --skip-wake
   ```

   官方页面位于 `http://127.0.0.1:13342/cast`。在空闲测试时段打开页面，点击「建立投屏」并按头显提示操作。当前版本的页面先检查会话状态，再提交唤醒请求，播放器开始播放后才通知成功。已有观众或 OBS 正在取流时，请沿用现有播放器观察画面，或用下方 `--sample` 检查已有样本。

   ```bash
   # 空闲媒体地址。发一次 GET，最多 4 秒、2 MiB，不跟随跳转
   spacepro cast flv-check --idle-url 'http://127.0.0.1:13342/test.flv?abr_pts=-800' --json

   # 已在播。读取从文件头开始的现有本地 FLV 样本
   spacepro cast flv-check --sample /path/to/existing.flv --json
   ```

   检查遇到第一个完整的编码视频 tag 即返回 `video_packet`。HTTP 404 会返回 `http_error` 和状态码，HTML 返回 `not_flv`，完整文件头或编解码器配置后即结束的样本返回 `no_video_packet`。达到时限或字节上限分别返回 `timeout`、`byte_limit`。实际探测未确认视频包时退出码非零。`--dry-run` 的 `not_checked` 表示尚未访问源。已有本地录像时，可运行 `spacepro cast sample-check --sample receiver.mkv --require-audio --json`，检查分辨率、实际画面变化、停顿和音轨连续性。会议接收方另行确认所见画面和收音。[样片验收方法](CAST_SAMPLE_CHECK.md)

   2026-12-04 的复测中，USB 唤醒接口返回 HTTP 200、业务码 0，USB 与无线 ADB 转发上的媒体 GET 均返回 404。随后头显内置投屏页 `/cast` 和静态脚本可访问，页面使用的媒体路径仍是 `/test.flv?abr_pts=-800`。该轮没有可供测帧的视频包。
2. **OBS 原生 4K 媒体源配置**：
   - Profile 画布与输出统一设为 **`3840×2160`、`30 fps`**，场景项 Transform 用 `OBS_BOUNDS_SCALE_INNER` 设为 **`3840×2160`** 1:1 铺满画布；
   - `ffmpeg_source` 参数：`hw_decode: true`、`buffering_mb: 1`、`reconnect_delay_sec: 1`，静音该源（人声独立走实体麦克风），并叠加轻量 **`sharpness_filter_v2`（`0.12`）** 提升小字边缘对比度；
   - 一次重连恢复后，Mac 的 OBS 状态显示 `30.00 fps`、渲染耗时 `6.63 ms`、零输出丢帧。
3. **OBS `33.0.3` macOS 自动化避坑**：
   - **禁止通过 `obs-websocket` 调用 `SetVideoSettings`**：macOS OBS `33.0.3` 会触发 Qt 跨线程 `QBasicTimer::start` 断言崩溃。如需改分辨率/帧率，退出 OBS 后直接修改对应 profile 的 `basic.ini`；
   - 若因异常退出被崩溃恢复弹窗卡住，OBS `33.0.3` **不识别** `--disable-shutdown-check`；应先清理 `obs-studio/.sentinel/run_*` 残留锁文件再启动。
4. **飞书「共享窗口」高质量出流**：
   - 通过 OBS 右键菜单或 `obs-websocket` 的 `OpenVideoMixProjector`（建议显式传 Retina 大尺寸 Qt `projectorGeometry`，例如 `1600×900` 或 `1152×648` 逻辑尺寸）弹出干净的 **`投影 - 预览`** 窗口；
   - 在飞书会议点 **共享 → 桌面与窗口 → 选中 OBS 投影窗口**，取消勾选「共享音频」与「流畅模式」（保持清晰度优先），再点击“开始共享”。在第二台参会设备上检查运动、文字方向及收音。

### 4.3 纯 Wi-Fi 无线全控与无线 4K 投屏实验结论

1. **局域网投屏记录**
   - 早前的一次纯 Wi-Fi 会话中，Mac 浏览器通过头显的局域网地址访问端口 `3342`，唤醒返回业务码 0，媒体 GET 返回 HTTP 200 和 FLV 文件头。复测时应分别记录访问路径、唤醒、媒体 HTTP 状态和完整视频包。局域网直连与无线 ADB 环回转发应分别记录。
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

---

## 6. 可复现构建：`spacepro toolchain resolve` 与 `spacepro app build`

多 Agent / 多 worker 并行构建时，最常见的重复劳动是每个 brief 各自抄写 `JAVA_HOME=.../mise/installs/java/temurin-21`、`ANDROID_HOME=~/Library/Android/sdk`、自造 `/private/tmp` flock 与 `nice` 参数，以及构建后手工找 APK、算哈希、翻测试报告。v0.4 起由两个命令统一收口（对应 `docs/handoff/CLI_PROPOSALS.md` Top 5）。

### 6.1 `spacepro toolchain resolve`（只读，MCP 只读工具 `spacepro_toolchain_resolve`）

按固定顺序发现主机工具链并探测版本（每个 `--version` 探测带 4 秒超时，缺失工具以 `found:false` 报告而不是报错）：

1. 环境变量（`JAVA_HOME`、`ANDROID_HOME`、`ANDROID_SDK_ROOT`）；
2. `PATH`（经 Runner `LookPath`，非交互 shell 也可测试）；
3. mise shims（`~/.local/share/mise/shims`）与 mise installs（`~/.local/share/mise/installs/java/*`，含 `temurin-17/21/25` 别名与版本目录）；
4. Homebrew（`/opt/homebrew/bin`、`/usr/local/bin`、`openjdk@17/21`）；
5. 标准目录（`~/Library/Android/sdk`、`/Library/Java/JavaVirtualMachines`、Android Studio JBR）；
6. 各 QA 日期目录的 `tooling/node_modules/.bin`（最后兜底，`source:"qa-tooling"` 标注）。

输出 `data` 覆盖 `adb{path,version}`、`android_sdk{root,roots,platforms,build_tools,adb_path}`、`jdk{home,version,major,source}` 与全部 `jdks[]`、`gradle{path,version,wrapper_version}`（wrapper 版本读当前工作目录的 `gradle/wrapper/gradle-wrapper.properties`）、`scrcpy/ffmpeg/ffprobe/cwebp/magick/inkscape/tailcat/pico_cli/ego_qa/node/python`，以及可 `eval` 的 `exports[]`。

```bash
spacepro toolchain resolve --json                 # Agent 决策用完整 Envelope
eval "$(spacepro toolchain resolve --export)"     # 注入 JAVA_HOME / ANDROID_HOME / ANDROID_SDK_ROOT / PATH
spacepro toolchain resolve --export               # 只打印 export 行（人工/脚本）
```

实测本机（2026-12-04）：默认 `JAVA_HOME` 落在 mise `temurin-25.0.5.1`（Gradle/AGP 构建不使用它），同时发现 `temurin-17.0.21.1` 与 `temurin-21.0.13.1`；Android SDK 含 platforms `android-35/36/37.0` 与 build-tools `35.0.0/36.0.0/37.0.0`；`adb` 为 Homebrew `37.0.3`。

### 6.2 `spacepro app build`（modify 分级，MCP 写集 `spacepro_app_build`，不进默认只读 MCP）

```bash
# 先预览：只打印解析出的环境与完整 argv，不拿锁、不跑构建
spacepro app build --project ~/Developer/Personal/vibelab-starter --jdk 17 --dry-run --json

# 真实 Android debug 构建（默认 tasks=test,assemble；同步执行，NDJSON 可看阶段行）
spacepro app build --project ~/Developer/Personal/vibelab-starter \
  --target android --variant debug --tasks test,assemble --jdk 17 --json

# release + 仅 assemble + 离线依赖 + 流式阶段事件
spacepro app build --project ./app --variant release --tasks assemble --offline --ndjson

# Go 工程：固化 CGO_ENABLED=0 -trimpath -ldflags="-s -w"，产物 <project>/build/<module>
spacepro app build --project ./my-go-cli --target go --tasks test,assemble --json
```

行为契约：

- **目标识别**：`--target` 省略时按 `gradlew`/`build.gradle*`/`settings.gradle*` 与 `go.mod` 自动检测；两者并存要求显式 `--target`；参数非法返回退出码 `2`（`INVALID_TARGET/INVALID_VARIANT/INVALID_JDK/EMPTY_TASKS/PROJECT_DIR_NOT_FOUND`）。`--jdk` 只接受 `17|21`；Android 自动选择偏好 17 再 21，找不到返回退出码 `3` `TOOLCHAIN_MISSING` 并附安装建议与 `spacepro toolchain resolve --json` 下一步。
- **环境注入**：Android 阶段注入 `JAVA_HOME=<选中的 JDK>`、`ANDROID_HOME/ANDROID_SDK_ROOT=<SDK root>`，并把 `<jdk>/bin` 与 `<sdk>/platform-tools` 前置到 `PATH`；Gradle 命令为 `<project>/gradlew -p <project> <映射任务> --console=plain [--offline]`。逻辑任务映射：`test → test<Variant>UnitTest`、`assemble → assemble<Variant>`、`lint → lint<Variant>`，其余 token 原样作为 Gradle 任务名。
- **工程锁**：真实构建前获取 `~/.cache/spacepro/locks/build-<sha256(projectAbs)[:16]>.lock` 上的阻塞式 `flock(2)`；同一工程的多个 Agent 串行，不同工程并行。`--dry-run` 只计算锁路径，不创建锁文件。缓存根可用 `SPACEPRO_CACHE_DIR` 覆盖（测试隔离用）。
- **日志**：完整 stdout/stderr 与命令/环境（经 `cli.RedactValue` 脱敏）流式写入 `~/.cache/spacepro/logs/build-<project>-<target>[-<variant>]-<时间戳>-<projectHash16>-<rand6>.log`（`<projectHash16>` 为 `sha256(projectAbs)[:8]` 的 16 位十六进制，与锁文件名一致；`--log-dir` 可改；Go 目标省略 variant 段；每次运行随机后缀避免同秒/同名工程互相截断）；人类模式下每个阶段在 stderr 打印 `[RUN]/[OK]/[FAIL]` 进度行，子进程输出同时实时 tee 到日志文件，可 `tail -f`；成功/失败信封都回传 `log_path`，失败时附 `log_tail`。
- **报告与产物**：仅当本次 `--tasks` 含逻辑 `test`（或映射出的 Gradle 任务名含 `UnitTest`，如 `testDebugUnitTest`/自定义 `testMyVariantUnitTest`）时才采集 JUnit；扫描根收敛到本次变体/任务专属目录 `app/build/test-results/test<Variant>UnitTest` 与根工程 `build/test-results/test<Variant>UnitTest`（不递归整个 `test-results`，跨变体报告不计入）；阶段执行前快照 `TEST-*.xml` 的路径+modtime，只汇总本次新建或变更的报告，历史遗留/未刷新 XML 不触发失败判定。汇总 `tests:{total,passed,failed,skipped,errors}`；扫描 `app/build/outputs/apk/<variant>/**/*.apk`，对每个 APK 给出 `{kind,variant,path,bytes,sha256,package}`，包名通过解析到的最新 build-tools `aapt2 dump badging` 获取（失败不阻断）。Go 目标报告 `<project>/build/<module-base>` 二进制的同样哈希清单，且结果不回显仅 Android 适用的 `variant/jdk`。
- **退出码**：`0` 成功；`1` 运行时失败——`BUILD_FAILED`（编译/进程非零）与 `TESTS_FAILED`（本次 JUnit `failures+errors>0` 或 Go `go test` 非零）共用 exit 1，Agent 按信封 `error.code` 分支，信封带 `log_path` 与失败摘要；`2` 参数错误（纯 flag 校验先于目录/目标检测，非法 `--variant/--jdk/--tasks/--target` 稳定返回 `INVALID_*`）；`3` `TOOLCHAIN_MISSING`；`5` 仅保留互斥/资源冲突语义（如 `system verify-apk` 的 `APK_HASH_MISMATCH`、PDC/PICO Connect 锁冲突），测试失败不再复用 5。
- **流式**：`--ndjson` 时每个阶段（resolve/lock/stage/reports）输出一行 `{"type":"phase",...}`，末行为标准 Envelope；人类模式在 stderr 输出等价的阶段进度行，日志文件实时落盘。

2026-12-04 对本机真实工程 `~/Developer/Personal/vibelab-starter`（AGP 8.13.2 / Gradle 8.13 / compileSdk 35）冒烟：`--dry-run` 正确解析 `temurin-17` 与 SDK；真实 `app build --variant debug --jdk 17` 约 8 秒增量构建成功，产出 `app/build/outputs/apk/debug/app-debug.apk`（31,257,667 字节，SHA-256 `fb1e2ee0…377db4a` 与 `shasum -a 256` 一致），aapt2 解析包名 `io.github.boulea7.vibelabstarter`；该工程无单元测试源（`testDebugUnitTest NO-SOURCE`），故 `tests.total=0`。

### 6.3 本轮明确未做（后续计划）

- `spacepro self install`（`go build` → 时间戳备份 → 原子替换 → 校正 `~/.local/bin/spacepro` 符号链接 → PATH/冒烟 → 失败回滚，Makefile 补 `install` 目标）尚未实现。
- `app build` 尚未集成 `tools/spatial-lint --strict` 前置阶段与 `--audit`（构建后联动 Top 4 `apk audit`）；当前 `--tasks lint` 仅映射到 Gradle 自带 `lint<Variant>`。
- `doctor` 的工具链检查段暂未改为调用 `toolchain resolve`（后续在 JSON 中补 `fixCommand`）。

English summary: `spacepro toolchain resolve` is a read-only, MCP-exposed discovery command for the host build toolchain with eval-able exports; `spacepro app build` is the modify-tier, MCP-write-only orchestrator that injects the resolved JDK/Android SDK environment, serializes per-project Gradle/Go builds with an `flock` under `~/.cache/spacepro/locks`, streams NDJSON phases (and human progress on stderr), writes redacted unique logs with live teeing, aggregates only this run's variant-scoped and freshness-filtered JUnit totals, and manifests APK/binary `path/bytes/sha256`. `--dry-run` prints the resolved environment and argv without side effects; exit codes follow the shared 0..6 contract (`TOOLCHAIN_MISSING`=3, `TESTS_FAILED`=1 with `error.code` as the branch key, `BUILD_FAILED`=1; exit 5 stays for conflicts such as `APK_HASH_MISMATCH`).
