# APK 与头显验收命令

下列命令从本地 APK 检查开始，覆盖安装冒烟、截图取证、长测和无线掉线恢复。需要改变设备状态的命令支持 `--dry-run` 预览，非交互执行时传 `--confirm`。多台设备同时在线时，用 `--device <serial>` 指定目标。

## 安装前检查 APK

```sh
spacepro apk preflight release.apk --json
spacepro apk preflight --apk release.apk --icon-bg icon-background.png --json
```

本机需要 Android SDK build-tools 中的 `aapt2`、`apksigner` 和支持 `-P 16` 的 `zipalign`。命令检查 ZIP 完整性、原生库 PT_LOAD 段的 16 KiB 对齐和 APK 内未压缩库的页对齐，并读取包名、target SDK、请求的权限和签名证书 SHA-256。标准 Android Debug 证书会产生警告。

PXRC-Package-R1001 背景层检查覆盖 1024×1024 PNG 的尺寸和内切圆不透明度。默认读取示例项目的 `res/drawable*/icon_3d_layer_0.png`；自定义或混淆资源名用 `--icon-bg` 明确指定待检查的背景层。缺少背景层会使预检失败。

## 批量冷启动冒烟

```sh
spacepro system smoke first.apk second.apk --wait 10 --dry-run --json
spacepro system smoke first.apk second.apk --wait 10 --out-dir shots --confirm --json > smoke.json
```

每个独立 APK 先过签名、ELF 和 ZIP 对齐检查，再执行替换安装、停止旧进程、唤醒、冷启动其 launcher Activity。`--wait` 是启动返回后的观测秒数。报告记录 PID、PSS（KiB）和本次启动窗口内 Android 为该包及其子进程记录的崩溃与 ANR（`am_crash`、`am_anr`）。命令保存经过校验的 PNG，最后停止该包并保留安装。

JSON Envelope 的 `data` 按输入顺序列出结果。检查 `stage`、`error`、`stopped`、`cleanup_error` 和 `screenshot`。某个 APK 失败会继续处理后续输入，整批返回非零。截图按序号和包名保存在输出目录，重复运行前可指定新的目录以保留上一轮证据。

## 唤醒与截图

```sh
spacepro xr wake-shot --out headset.png --confirm --json
spacepro xr wake-shot --out headset.png --size 4160x2176 --confirm --json
```

命令发送 `KEYCODE_WAKEUP`，轮询 `dumpsys power` 至 `mWakefulness=Awake`，检查前台窗口保护，再通过 ADB 采集全屏。它在临时文件中验证 PNG 文件头、像素尺寸和完整解码，验证成功才替换目标文件。`--size` 用于断言原生分辨率。休眠超时、检测到前台 `FLAG_SECURE`、返回失败文本、PNG 截断和尺寸不符均返回错误，保留原文件。

## 将长测样本转换为 Markdown

```sh
spacepro xr soak-test --package dev.example.app --duration 1800 --interval 30 --report soak.json
spacepro xr soak-report soak.json > soak.md
spacepro xr soak-report --input soak.json --json
```

先启动待测应用。默认 30 分钟采样包含起点和终点。报告转换可离线读取 `--report` 文件或 `soak-test --json` 的 Envelope。表格逐次列出 PSS、崩溃和 ANR 次数、电池温度（°C），缺测值显示为「—」。30 分钟门槛按首末采样时间、PID 存活与稳定性、采样间隔和按包读取的日志判定。缩短的采样、日志读取失败、旧版滚动日志或预演均不能证明达标。

报告生成成功时退出 0；流水线应读取 `data.crash_free_30m` 判定门槛。`data.markdown` 是与终端相同的报告正文。

## 无线掉线与诊断

```sh
spacepro doctor --json
spacepro wireless watch --confirm --ndjson
spacepro wireless watch --count 5 --interval 2s --confirm --ndjson
```

`doctor` 会报告在线设备的唤醒状态，以及 ADB 列表中仍登记为 offline 的无线通道，并给出相应修复命令。

`watch` 默认关注本地无线桥和 USB，优先选在线无线桥；`--adb-local-port` 可指定桥端口。`--device` 固定监视一个目标。监视器对离线端点尝试定向重连，随后重新枚举设备确认结果。每次状态变化输出一行 Envelope，包含 `data.state`、当前 `transport` 以及 `usb`、`wireless` 两条通道的状态。默认持续到中断，有限轮询结束时若选定通道仍不可用，返回相应错误。

命令沿用 CLI 退出码。0 表示成功，1 表示执行或产物校验失败，2 表示参数或输入校验失败，3 表示离线或缺工具，4 表示需要授权或确认，5 表示状态冲突，6 保留给零售固件限制。
