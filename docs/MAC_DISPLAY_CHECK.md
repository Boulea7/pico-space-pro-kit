# Mac 桌面分辨率与刷新率

在运行 PICO 互联的 Mac 上执行。命令读取每块在线屏幕的当前模式和可选刷新率，无需连接 ADB、安装开发工具或切换显示设置。

```sh
spacepro mac display-check
spacepro mac display-check --json
```

| 输出列 | 怎么读 |
| --- | --- |
| `DISPLAY` | 屏幕编号，主屏标为 `main`，镜像屏标为 `mirrored`。 |
| `PATH` | 标出 PICO 虚拟屏和其他已识别的虚拟屏。macOS 明确给出物理连接时显示 `physical`。只提供屏幕名称时，普通显示器标为 `likely physical`。 |
| `MODE PIXELS` | CoreGraphics 当前模式的像素尺寸。缩放配置可能使用额外的渲染像素，线缆协商时序和面板原生像素需要独立核对。 |
| `LOOKS LIKE` | macOS 桌面的逻辑尺寸，决定窗口和文字的布局大小。4K 模式可以看起来像 1920 × 1080。 |
| `CURRENT HZ` | macOS 为该显示模式报告的刷新率。动态刷新屏可能显示 `unreported`。 |
| `HZ AT THESE PIXELS` | 同一屏幕在当前像素尺寸可用的固定刷新率。相同比例、较低分辨率下能提高刷新率的模式列在 `faster modes`。 |

例如，一块屏幕在 3840 × 2160 下列出 25、30 Hz，另在 2560 × 1440 下提供 60 Hz，在 1920 × 1080 下提供 120 Hz。这时 `faster modes` 会列出后两项。它只选相同比例且降低分辨率后能进一步提高刷新率的桌面模式。两块 PICO 虚拟屏即使都显示 90 Hz，也要单独测量每路的采集、编码和头显实际呈现帧率。

默认报告使用屏幕编号，省略自定义屏幕名、序列号和系统显示 ID。命令用 `system_profiler` 读取清单，用系统自带的 `osascript` 调用 CoreGraphics 读取模式。仅清单可用时会保留系统读到的当前值，可选率显示 `unavailable`。机器可读输出用 `data.status` 区分 `ok`、`partial`、`no_displays` 以及非 macOS 平台的 `unavailable`。加 `--dry-run` 只预览读取步骤，此时状态为 `dry_run`。
