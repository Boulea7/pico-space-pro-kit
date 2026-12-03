# 验收投屏的动态画面与声音

`spacepro cast sample-check` 读取已保存在本地的一段 FLV、MP4/MOV、MKV/WebM、TS 或 AVI。需要 PATH 中有 FFmpeg 和 ffprobe。它只输出数值，适合在源端、OBS 和会议接收端分别检查同一段受控运动。把连续移动且覆盖足够大区域的图案放在画面里，保留明显的左、右标识，另用正常音量播放持续的合成测试音。

```sh
# 例如 30 fps 测试图，要求样片至少 1080p，每秒至少 25 次有效画面变化
spacepro cast sample-check --sample receiver.mkv --seconds 10 --min-size 1920x1080 --min-motion-fps 25 --require-audio --json

# 60 fps 测试图的 OBS 视频，麦克风另行收音
spacepro cast sample-check --sample obs.mp4 --min-size 1920x1080 --min-motion-fps 55

# OBS 若给麦克风单独分配了第二条音轨
spacepro cast sample-check --sample receiver.mkv --audio-track 2 --require-audio
```

上面的 25 和 55 是两个示例验收下限，可以改成自己的要求。默认分析文件开头至多 10 秒；`--seconds` 可取 1 到 30，有效视频计时至少需要约 0.8 秒。每轮最多检查 4096 帧，整条命令限时 60 秒。源码检出时可在仓库根目录用 `go run ./cmd/spacepro cast sample-check` 作为同一入口。

| 输出 | 如何阅读 |
| --- | --- |
| `sampled_seconds`、`width`、`height` | 实际检查窗口和所选视频轨的像素数。若媒体提前结束，检查窗口短于申请值。像素数说明文件尺寸，文字清晰度仍需在接收端实看。 |
| `frames`、`picture_changes_per_second` | 第一个视频轨跳过封面图，解码后缩小到 160×90。Y、U、V 三平面中有一项相邻平均差达到 1 个 8 位色阶，且展示时间戳前进，才计一次画面变化。分母为首尾视频展示时间之差，包含停顿。小字闪光、压缩噪声、插帧或无关动画均可能影响结果，故用已知测试图。 |
| `repeated_pts`、`backwards_pts`、`longest_pts_gap_seconds` | 分别表示重复、回退的解码展示时间戳和相邻时间戳的最长间隔。重复或回退会使检查失败。FLV/H.264 的正常 B 帧解码顺序重排另由解码器处理。 |
| `longest_unchanged_seconds` | 跨多个重复画面连续未见变化的最长时间，也计入视频提前停下、录制继续写入其他轨道的尾部。静帧、达到 1 秒的冻结或长包间隔会使检查失败。 |
| `audio.status`、`longest_quiet_or_missing_seconds` | 默认分析第一条音轨，`--audio-track` 从 1 起计。以约 100 毫秒为一块计算全通道 RMS，门槛为 −50 dBFS，同时逐采样检测静音起止。时长依据展示时间和实际样本数计算，可区分无音轨、整段低于门槛、传输间歇或提前结束。加 `--require-audio` 时还须有可测信号，期间达到 1 秒的安静或中断会使检查失败。真人正常停顿也可能触发，连续测试音最适合这一项。 |

`ok=true` 和 `sample_meets_thresholds` 说明本地文件满足上述数值条件。`receiver_observation=not_observed` 表示输入文件来自哪一端、是否是头显真实视野、麦克风身份和人声可懂度仍待现场核实。`flv-start` 只确认设备返回了成功业务码，`flv-check` 只确认收到第一个完整编码视频包。[FFmpeg 展示时间处理](https://ffmpeg.org/ffmpeg.html) · [FFmpeg 图像差异与音量计算](https://ffmpeg.org/ffmpeg-filters.html)

## 同一轮现场验收

1. 在可以分享的测试场景里，让头显显示持续移动的图案，记录源端的画幅和目标帧率。头显佩戴者再主动改变视角一次，验证画面确实随本人头部运动。截取用于验证的时间段即可。
2. 在 OBS 预览的同一时段核对左右标记和时间码。在已经约好的受控会议里由另一台设备观看共享窗口。接收方独立回报画面的方向、随机停下时的时间码和是否卡顿；有接收方同意保存的当地样片，再用上述命令检查。源端合格而 OBS 卡顿，问题位于 OBS 或其上游取流；OBS 合格而接收端卡顿，再检查会议上行、编码与对端显示。
3. 若人声应该走 BOYA CastMic S60，先用 `spacepro mac audio-guard audit --prefer-mic S60 --json` 读取系统输入属性，在会议本身的输入选择器确认 S60。佩戴者对 S60 念一个此前未告诉接收方的短口令，让接收方复述，佩戴者另外确认是否听到自己的延迟返声。合成音可以校验一段音轨的连续性，独立复述才验到本人说话的整条链路。
