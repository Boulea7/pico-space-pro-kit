# `spacepro app` — Android App Lifecycle Commands

中文叙述 + English 命令。本文记录 `spacepro app` 命令组的设计、在量产 PICO Space Pro（`B3110` / PICO OS 6 / Android 16）上**只读核验过**的 `adb` 输出格式、安全分级与 `--dry-run` / `--confirm` 约定。

> 边界：编写本功能时，用户正在使用的头显（USB 序列号形如 `PB3110…`，本文一律脱敏）只执行了 `getprop`、`pm list`、`dumpsys`、`settings get`、`ls` 等只读命令。所有写操作（install / launch / stop / uninstall / clear / grant / accept）均通过可注入的 `cli.FakeRunner` 单元测试覆盖，并提供 `--dry-run` 计划；**不得在用户正在使用的头显上未经明确授权执行任何写命令**。

## 1. 命令总览与安全分级

| 命令 | 分级 | MCP 工具 | 说明 |
| :--- | :---: | :--- | :--- |
| `app list [--third-party] [--filter <substr>]` | `[R]` safe | `spacepro_app_list` | 包名 + versionName/versionCode + 首次安装时间 |
| `app info <pkg>` | `[R]` safe | `spacepro_app_info` | 版本、权限授予状态、主 Activity、APK 路径与大小 |
| `app install <apk> [--replace] [--grant-all]` | `[W!]` high_risk | `spacepro_app_install` | APK 校验 + 版本差异对比 + 安装 |
| `app launch <pkg> [--activity <c>]` | `[W!]` high_risk | `spacepro_app_launch` | `am start -W` 启动并读取 TotalTime |
| `app stop <pkg>` | `[W!]` high_risk | `spacepro_app_stop` | `am force-stop`，回读 `stopped=` |
| `app uninstall <pkg> [--keep-data]` | `[W!]` high_risk | `spacepro_app_uninstall` | `pm uninstall [-k]` |
| `app clear <pkg>` | `[W!]` high_risk | `spacepro_app_clear` | `pm clear` 清空数据 |
| `app grant <pkg> <perm...>` | `[W!]` high_risk | `spacepro_app_grant` | 批量 `pm grant`，回读授权状态 |
| `app accept <apk> [--wait 8s] [--shot out.png]` | `[W!]` high_risk | `spacepro_app_accept` | 一键验收流水线 + FATAL/ANR 报告 |

所有命令支持全局 `--json` Envelope 与约定退出码（`0/2/3/4/5/6`）。写命令在非 TTY 下没有 `--confirm`/`--yes` 时立即返回 `4 CONFIRMATION_REQUIRED`，绝不挂起；`--dry-run` 只输出结构化计划与将执行的完整 adb 命令，不触碰设备。MCP `--readonly`（默认）只暴露 `app list` / `app info`；`mcp serve --allow-write` 才暴露写工具，且高风险工具带 `destructiveHint=true`。

## 2. 真机只读核验过的命令与输出格式

以下片段均在 `B3110` 量产固件上以 `adb -s <usb-serial> shell ...` 只读验证（2026-12）。

### 2.1 包列表

```bash
adb shell pm list packages                 # package:com.example.app
adb shell pm list packages -3              # 仅第三方（对应 app list --third-party）
adb shell pm list packages -s              # 仅系统包（含无点号的 package:android）
adb shell pm list packages -u              # 含已卸载但保留数据的包
adb shell pm list packages -f              # package:/data/app/.../base.apk=com.example.app
adb shell pm list packages <substr>        # pm 原生子串过滤
```

`spacepro app list` 先用 `pm list packages`（`--third-party` 时为 `pm list packages -3`）取包名，再用**一次** `dumpsys package`（全量约 2.8 MB）解析所有包的版本与时间，避免逐包几十次往返。`--filter` **不下传给 `pm`**：`pm list packages <substr>` 的位置参数过滤是大小写敏感的 contains（真机只读核验：`pm list packages spacepro` 有 12 行，`SPACEPRO` / `SpacePro` 均为 0 行），而命令承诺大小写不敏感；因此过滤完全在 Go 侧对包名做 `strings.ToLower` + `Contains`，`filter` 仅用于结果回显（`data.filter` 与人类输出的 Filter 行）。这样 `--filter SpacePro` 与 `--filter spacepro` 结果一致，不会静默空结果。

### 2.2 版本与安装时间（`dumpsys package <pkg>`）

```text
  Package [dev.spacepro.tracing] (aa2a05):
    codePath=/data/app/~~<hash>==/dev.spacepro.tracing-<hash>==
    primaryCpuAbi=arm64-v8a
    versionCode=2 minSdk=35 targetSdk=35
    versionName=0.1.1
    lastUpdateTime=2026-12-04 03:49:43
    pkgFlags=[ DEBUGGABLE HAS_CODE ALLOW_CLEAR_USER_DATA ]
    User 0: ceDataInode=... installed=true hidden=false suspended=false ... stopped=false ...
      firstInstallTime=2026-12-04 02:23:06
```

注意：测试包可能出现字面量 `versionName=null`、`versionCode=0`（如 `dev.spacepro.tracing.test`），解析器会把 `null` 归一化为空串。`app list` 的 `install_time` 取 `firstInstallTime`，另输出 `last_update_time`。

### 2.3 权限授予状态

```text
  install permissions:
      android.permission.INTERNET: granted=true
  runtime permissions:
      android.permission.POST_NOTIFICATIONS: granted=false, flags=[ USER_SENSITIVE_WHEN_GRANTED|...]
      com.picovr.permission.SPATIAL_DATA: granted=false, flags=[...]
```

解析器按 `install permissions:` / `runtime permissions:` 分段，提取 `<permission>: granted=true|false`。`app info` 以表格展示 STATE / SECTION / PERMISSION，并汇总 granted / not granted 数量。

### 2.4 主 Activity

```bash
adb shell cmd package resolve-activity --brief <pkg>
# priority=0 preferredOrder=0 match=0x108000 specificIndex=-1 isDefault=false
# dev.spacepro.tracing/.TracingActivity
# com.picovr.vibelab/.platform.VibeLabLaunchActivity
# com.example.persona.spacepro/persona.spacepro.platform.LaunchActivity
# dev.picospace.echogarden/.MainActivity
# 不存在时输出：No activity found
```

组件有两种形态：`pkg/.Relative.Activity`（点号开头的相对类）与 `pkg/<dotted.Class>`（不带前导点的点分类名）。`app launch --activity` 接受 `.MainActivity`、`MainActivity`、`platform.LaunchActivity` 或完整 `pkg/.MainActivity`，统一归一化为 `am start -W -n <component>`。

### 2.5 APK 路径与大小

```bash
adb shell pm path dev.spacepro.tracing
# package:/data/app/~~<hash>==/dev.spacepro.tracing-<hash>==/base.apk
adb shell ls -l /data/app/.../base.apk
# -rw-r--r-- 1 system system 31382913 2026-12-04 03:49 /data/app/.../base.apk
```

`pm path` 先输出 base APK（`sourceDir`），随后是 split APK；未安装时退出码 1 且无输出，`app info` 据此返回 `2 PACKAGE_NOT_INSTALLED`。`ls -l` 的第 5 列是字节数，日期列（近期文件为 `YYYY-MM-DD HH:MM`）一并保留。

### 2.6 主机侧 APK 元数据工具

本机（macOS）已验证两条提取路径，`spacepro app install` 按可用性自动选择：

```bash
# 1) Android SDK build-tools（不在 PATH 时可加入 PATH 或使用完整路径）
aapt2 dump badging app.apk | grep -E '^package|launchable-activity'
# package: name='com.example.persona.spacepro' versionCode='1' versionName='V1.0.0' ...
# launchable-activity: name='persona.spacepro.platform.LaunchActivity' ...

# 2) Homebrew / cmdline-tools 的 apkanalyzer（TSV：applicationId \t versionCode \t versionName）
apkanalyzer apk summary app.apk
# com.example.persona.spacepro	1	V1.0.0
```

两者都不可用时，回退到 `archive/zip` 读取 `AndroidManifest.xml`：纯文本 manifest 直接解析；二进制 AXML 则解析字符串池（UTF-8/UTF-16）并启发式识别包名与版本。若仍无法读出包名，`app install` 给出降级警告并继续（由设备安装结果为准）；`app accept` 因需要按包名归因崩溃，返回 `2 APK_PACKAGE_UNKNOWN`。

## 3. 常用示例

```bash
# 只读：列出第三方包并按子串过滤（JSON Envelope，serial/IP 默认脱敏）
spacepro app list --third-party --filter spacepro --json

# 只读：单个包的完整画像
spacepro app info dev.spacepro.tracing --json

# 安装前先看计划与版本差异（不写设备）
spacepro app install ./build/app.apk --replace --grant-all --dry-run --json

# 确认后安装（非交互环境用 --confirm / -y）
spacepro app install ./build/app.apk --replace --grant-all --confirm --json

# 启动并读取冷启动 TotalTime
spacepro app launch com.demo.app --confirm --json
spacepro app launch com.demo.app --activity .MainActivity --dry-run --json

# 生命周期写操作（均先 --dry-run 审阅计划）
spacepro app stop com.demo.app --dry-run --json
spacepro app stop com.demo.app --confirm --json
spacepro app uninstall com.demo.app --keep-data --dry-run --json
spacepro app clear com.demo.app --confirm --json
spacepro app grant com.demo.app android.permission.CAMERA android.permission.RECORD_AUDIO --confirm --json

# 一键验收：install -r -> launch -W -> 等待 8s -> 截图 -> logcat FATAL/ANR 报告
spacepro app accept ./build/app.apk --wait 8s --shot ./accept.png --dry-run --json
spacepro app accept ./build/app.apk --wait 8s --shot ./accept.png --confirm --json
```

`app accept` 的 JSON `data` 包含：`apk`（主机解析的包名/版本/工具/`launch_activity`）、`version_diff`（install/upgrade/downgrade/same/unknown）、`steps[]`（apk_inspect / install_replace / launch / wait / screenshot / logcat_scan 的 planned|ok|warn|fail；组件无法在安装前确定时 launch 步骤 detail 标注 `resolved-after-install`）、`launch`（`AMStartTiming`，统一 snake_case：`status` / `launch_state` / `activity` / `total_time_ms` / `wait_time_ms` / `error`）、`screenshot{path,bytes,png}`、`crashes[]` 与 `anrs[]`（每条含 `kind`/`package`/`title`/`timestamp`（threadtime 行首前缀 `MM-DD HH:MM:SS.mmm`）与最多 60/40 行日志块）、`healthy`。

崩溃门控有本次运行的时间边界：流水线在 `am start` 前记录窗口起点（注入 `AppHooks.Now`，生产为 `time.Now`），`ParseCrashReports` 解析每个块首行的 threadtime 时间戳（无年份，按窗口年份推断并处理跨年回退），丢弃早于窗口起点的块。因此头显 logcat 环形缓冲里本次验收之前、同一包名的历史 FATAL/ANR（日常调试包频繁崩溃时可能残留）不会被误判为本次验收失败；无法解析时间戳的块保留以免漏掉真实崩溃。发现 FATAL/ANR 或启动失败（含 `am start -W` 只输出 `Error:`/Exception 而无 `Status:` 行的形态）时输出带 `data` 的失败 Envelope 并以退出码 `1 APP_ACCEPTANCE_FAILED` / `APP_ACCEPT_LAUNCH_FAILED` 结束，便于 Agent 直接门控。

## 4. 测试与安全约定

- 解析纯函数（`ParsePackageList`、`ParsePackageDump`、`ParseCrashReports`、`ParseAMStartOutput`、`ParseAAPT2Badging`、`ExtractAXMLStrings` 等）均有表驱动单测。
- 命令编排用 `cli.NewFakeRunner()` 断言实际 argv：dry-run 与未确认路径下不得出现 `install` / `am start` / `am force-stop` / `pm uninstall|clear|grant` / `screencap` 等写调用；`--confirm` 后断言 argv 与顺序（如 `adb -s <serial> install -r -g <apk>`、批量 `pm grant` 顺序、accept 的 install → launch → screenshot → logcat 顺序）。
- MCP 边界由 `internal/mcp/app_tools_test.go` 覆盖：readonly 列表不含写工具、`tools/call spacepro_app_list` 返回合法 Envelope、readonly 下调 `spacepro_app_stop` 返回 `MCP_READONLY_BLOCKED`、allow-write 下缺 confirm 返回 `CONFIRMATION_REQUIRED`、`dry_run:true` 成功。
- 测试与文档中的设备序列号、局域网 IP 一律字符串拼接或占位，`scripts/zero-leak-audit.sh`（`make audit`，CI 必跑）按字面量扫描。

## 5. 排障

| 现象 | 原因 / 处理 |
| :--- | :--- |
| `3 NO_DEVICE` / `DEVICE_NOT_FOUND` | USB 线仅供电、未授权调试，或多传输（USB + Wi-Fi）并存；用 `--device <serial>` 固定 USB 传输，或先跑 `spacepro doctor`。 |
| `4 CONFIRMATION_REQUIRED` | 非 TTY 且未加 `--confirm/--yes`；先 `--dry-run` 审阅，再带 `--confirm` 重跑。 |
| `2 PACKAGE_NOT_INSTALLED` | 包名拼写错误或未对当前 Android 用户安装；`spacepro app list --filter <substr>` 核对。 |
| 安装返回 `INSTALL_FAILED_VERSION_DOWNGRADE` | 本地 versionCode 低于已装；`version_diff.relation=downgrade` 已提示。`app install` 只做 `adb install -r`、没有 `--allow-downgrade`；需要降级时改用 `spacepro offline sideload <apk> --allow-downgrade`（追加 `-d`），或先 `app uninstall` 再安装。 |
| 输入是目录 / `.apks` / `.xapk` / split APK | `app install` 与 `app accept` 只接受单个常规 `.apk`，目录或 bundle 会返回 `2 LOCAL_APK_UNREADABLE`；split/bundle、目录批量安装、16 KB ELF 预检与降级请用 `spacepro offline sideload <apk-or-dir...> [--allow-downgrade] [--grant-permissions]`。 |
| `app accept` 报 `APK_PACKAGE_UNKNOWN` | 主机缺少 aapt2/apkanalyzer 且二进制 manifest 未能解析；安装 Android build-tools 或 `brew install --cask android-commandlinetools`。 |
| 截图不是 PNG | `exec-out screencap -p` 输出异常时步骤标记 `warn` 并写入 `warnings`；可改用 `spacepro xr capture-shot`。 |

## 6. 相关命令：与 `offline sideload` 的边界

`spacepro app install` / `app accept` 与既有 `spacepro offline sideload`（`internal/offline/offline.go`）都能把 APK 装到头显，但定位不同，按场景选择入口：

| 场景 | 推荐入口 | 说明 |
| :--- | :--- | :--- |
| 单个常规 APK，需要主机侧包名/版本解析、与已装版本的 diff、统一 Envelope 与 `--confirm` 门禁 | `spacepro app install <apk> [--replace] [--grant-all]` | 只接受一个 regular `.apk`；`--replace` → `adb install -r`，`--grant-all` → `adb install -g` |
| 单 APK 的一键验收（安装 → 启动计时 → 等待 → 截图 → 带时间窗的 FATAL/ANR 门控） | `spacepro app accept <apk> [--wait 8s] [--shot out.png]` | 固定 `install -r`，崩溃报告只统计本次运行窗口 |
| split APK（多文件）、`.apks` / `.xapk` bundle、包含多个 `.apk` 的目录 | `spacepro offline sideload <apk-or-dir...>` | 多文件自动走 `adb install-multiple -r`；bundle 先解包到临时目录 |
| 安装前 16 KB ELF 页对齐预检（Android 16 / 16 KB page size） | `spacepro offline sideload <apk-or-dir...>` | 默认对每个 APK 跑 `InspectAPK16KELF`，失败返回 `ELF_16K_CHECK_FAILED`；`--skip-elf-check` 可覆盖 |
| 降级安装（本地 versionCode 更低，需要 `adb install -d`） | `spacepro offline sideload <apk> --allow-downgrade` | `app install` 无对应 flag；版本 diff 的 downgrade note 与本排障表均指向该命令 |
| 安装时自动授予运行时权限 | 两者等价：`app install --grant-all` 与 `offline sideload --grant-permissions` 都追加 `adb install -g` | 词汇不同，底层参数一致 |

参数词汇对照：`app install --grant-all` ≡ `offline sideload --grant-permissions`（均为 `-g`）；`offline sideload` 的 `-r` 是无条件追加的（单包 `install -r`、多包 `install-multiple -r`），而 `app install` 需要显式 `--replace`。两个入口都支持 `--dry-run` 与 `--confirm`/`--yes`，且都经过 `cli.FakeRunner` 单测覆盖；`app install` 的 Long 帮助与 `LOCAL_APK_UNREADABLE` remediation 也会在遇到目录/bundle/降级场景时给出 `offline sideload` 指引。
