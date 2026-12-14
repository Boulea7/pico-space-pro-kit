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

## 检查第三个窗口是否有画面来源

```sh
spacepro mac display-check --stream-status
spacepro mac display-check --stream-status --json
```

两张表共用同一次枚举的屏幕编号。第二张表显示每块屏最近一次开始请求、接受、失败或停止请求，以及最近一次编码区间的帧数和时长。编号可能在重新连接后改变。SDK 桌面遥测单独记录。Mac 端读数能定位到编码器输出，头显是否收到或显示这些帧需要接收端测量。

例如，Mac 枚举三屏，其中两屏最近 30 秒有编码帧，剩下一屏上次记录为停止请求。此时应查看打开第三个窗口时，互联是否重新请求了该屏。如果当次操作请求创建新虚拟屏，报告另列创建结果。创建失败时，若同一个待处理请求期间明确记录了三屏分配上限，报告也会标出。

“最近”取采样前 30 秒。三块屏的编码器在这一时段各有产出且统计区间相互重叠，才会显示 `three_overlapping_encoder_intervals_observed`。过期的最后一次观测保留时间。缺少能匹配的记录标为 `not_observed_in_readable_tail`，文件不可读或格式无法识别时显示 `unknown`。查询读取两个用户级日志来源的当前文件和上一份轮转文件，每份最多读取尾部 16 MiB。输出仅保留事件类别、时间和计数。

## 画面停顿时记录 Mac 的后台写入

```sh
spacepro mac display-check --stream-status --sample-log-writes 5s --json
```

`--sample-log-writes` 接受 1 至 30 秒。命令按秒检查 `ps_server` 日志文件大小，根据文件身份跟踪轮转。`data.ps_server_log_growth` 给出逻辑增长字节数、实际采样时长、平均每秒字节数和结束时间。`observed` 表示有可用读数，`partial` 表示截断或读数缺口，`no_files` 表示没有发现匹配的文件。采样仅需文件元数据。省略这个选项即可立即取得常规显示报告。

与 `--stream-status` 同用时，可以把日志增长与采样结束时的桌面编码器数一起保存。要判断哪一层发生掉帧，还需同一时段的头显接收数据。[实际采样与三屏反馈](MAC_THREE_DISPLAY_FIELD_REPORT.md)
