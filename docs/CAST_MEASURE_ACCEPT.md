# 投屏链路量化测量与一跳一证验收（cast measure / diagnose / accept）

> 适用：PICO Space Pro（PICO OS 6 / Android 16）经 USB `adb forward`（`127.0.0.1:13342 -> :3342`）或 Wi-Fi 局域网 `:3342` 提供的 4K HTTP-FLV 投屏链路（`/api/cast_initiative` 唤醒 + `/test.flv?abr_pts=-800` 媒体）。
> 成稿基线：工具分支 `claude/tool-cast-measure-accept-a`，FFmpeg 9.1 / Go 1.24+；全部测试离线（本地 ffmpeg 夹具 + `httptest` + `cli.FakeRunner`），不连真设备。
> English: `spacepro cast measure|diagnose|accept` turns cast claims into one-hop, hash-bound evidence — real changing frames, black/freeze/PTS defects, stage-by-stage diagnosis, and a receiver-confirmed acceptance report with a QA ledger draft.

---

## 1. 为什么需要这三个命令

旧流程的教训（见 [`DEVELOPER_FIELD_NOTES.md`](DEVELOPER_FIELD_NOTES.md)「投屏返回 HTTP 200，OBS 仍然只有静帧」）：

- **RTC `encodedFrameCount`、OBS 显示帧率、容器标称帧率都不能证明头显呈现了新画面**。合成文件可以标称 30 fps，但每个动画画面保留两帧时，120 个展示包只有 59 次相邻画面变化（约 15 fps）。
- 2026-12-04 复现过 `wake_ok_media_404`：唤醒请求 HTTP 200、业务码 0，但 USB 与无线转发的同一媒体路径 `/test.flv?abr_pts=-800` 随后都返回 404，收到的视频包数为零；另一次状态查询 HTTP 200 但业务码为 `-4`（单槽占用）。
- 约 2 fps 的截图链曾被当成主路径；已验证的 4K30 FLV 主路径没有被优先量化。黑帧证据已经在上下文里，仍可能被口头宣布成功。

因此本工具把「标称时序」和「真实变化」分开计量，并要求**接收端第二证据**（截图 + SHA-256）才能出 PASS。

| 命令 | 职责 | 是否触设备写 | 退出码 |
| --- | --- | --- | --- |
| `cast measure` | 对 FLV URL（ffmpeg 限时拉流）或本地文件做逐帧量化：真实变化帧率、黑场、冻结、时间戳间隙、方向、contact sheet、指标哈希 | 只读源；只写 `--out` 证据目录 | 0 pass；1 阈值失败；2 参数错；3 源不可达/拉流失败；4 ffmpeg/ffprobe 缺失 |
| `cast diagnose` | 七阶段一跳诊断：forward → TCP 健康 → 唤醒业务码 → `/cast` 页面 → 媒体 GET → FLV tag → 抽样解码，给出 `verdict_code` 与修复建议 | 只读探测；会向 PicoCast 发一次 `POST /api/cast_initiative`（诊断协议的一部分，与 `flv-start` 同一唤醒调用） | 0 `ok`；1 诊断结论非 ok；2 参数错；5 PDC/Connect 互斥冲突 |
| `cast accept` | 编排 diagnose → measure → obs-doctor → 接收端截图/第二端确认 → `report.json/md` + QA ledger `receiver-confirm` claim 草稿 | 只读各阶段；写证据目录与 claim 草稿；不安装、不转发、不改设备 | 0 PASS；1 验收不达标；2 参数/任务 YAML 错；3/4 透传阶段硬错误；5 互斥冲突 |

全局 `--json` 输出统一 Envelope（`{ok,schema_version,command,data,error}`）；失败时 `data` 仍携带完整报告，`error.code` 为稳定机器码。

---

## 2. `spacepro cast measure` — 量化真实画面

### 2.1 用法

```bash
# USB 回环上的真机 FLV：拉 30 秒，证据落到目录
spacepro cast measure \
  --source 'http://127.0.0.1:13342/test.flv?abr_pts=-800' \
  --duration-sec 30 --out cast-measure-20261205-usb --json

# Wi-Fi（文档地址示例，实际用头显 5GHz IPv4）
spacepro cast measure \
  --source 'http://203.0.113.10:3342/test.flv?abr_pts=-800' \
  --duration-sec 30 --out cast-measure-wifi --json

# 本地录屏/夹具（--duration-sec 0 表示整文件）
spacepro cast measure --source ./receiver-record.mkv --duration-sec 0 --out ./evidence --json

# 覆盖阈值（accept 任务 YAML 也可覆盖同一组阈值）
spacepro cast measure --source ./clip.mp4 --duration-sec 0 \
  --min-real-change-fps 25 --max-black-ratio 0.02 \
  --max-freeze-sec 0.75 --max-stall-gap-ms 1500 --json
```

`--out` 省略时在当前目录创建 `cast-measure-<YYYYMMDD-HHMMSS>/`。目录内产物：

- `metrics.json`：完整报告（即 Envelope 的 `data`）。
- `contact-sheet-01.jpg`：最多 12 个等步长抽样帧拼成的 4 列 contact sheet（分析网格 320×180，JPEG q82），用于人工目检黑场/冻结/内容。

### 2.2 `data` 契约（摘要）

```json
{
  "schema_version": "cast-measure/v1",
  "source": "http://127.0.0.1:13342/test.flv?abr_pts=-800",
  "source_kind": "url",
  "started_at": "2026-12-05T01:00:00Z",
  "duration_sec": 30,
  "ffprobe": {
    "codec": "h264", "width": 3840, "height": 2160,
    "fps_nominal": 29.97, "fps_rate": "30000/1001",
    "frame_count": 900, "duration_sec": 30.0,
    "audio": "aac", "orientation_hint": "none"
  },
  "measured": {
    "decoded_frames": 899,
    "real_change_fps": 29.9,
    "black_ratio": 0.0,
    "black_segments": [],
    "freeze_segments": [],
    "stalls": [],
    "mean_frame_delta": 4.21,
    "orientation_hint": "none",
    "timestamp_gaps_p95_ms": 33.36
  },
  "thresholds": {
    "min_real_change_fps": 30, "max_black_ratio": 0.01,
    "max_freeze_sec": 0.5, "max_stall_gap_ms": 1000
  },
  "checks": [
    {"id": "ffprobe_video", "pass": true, "detail": "h264 3840x2160 ..."},
    {"id": "decoded_frames", "pass": true, "detail": "ffmpeg decoded 899 video frames ..."},
    {"id": "real_change_fps", "pass": true, "detail": "real changing-frame rate 29.90 fps (gate >= 30 ...)"},
    {"id": "black_ratio", "pass": true, "detail": "fully-black frame share 0.0000 ..."},
    {"id": "freeze_segments", "pass": true, "detail": "longest unchanged run 0.000s ..."},
    {"id": "stall_gap", "pass": true, "detail": "largest PTS gap ... p95 ..."},
    {"id": "contact_sheet", "pass": true, "detail": "contact-sheet-01.jpg 1280x540 ..."}
  ],
  "contact_sheet": ["/abs/path/contact-sheet-01.jpg"],
  "metrics_sha256": "<64 hex>",
  "tool_versions": {"ffmpeg": "9.1", "ffprobe": "9.1", "spacepro": "0.3.0"},
  "verdict": "pass"
}
```

### 2.3 指标口径（固定统计口径，避免数字在文档间漂移）

- **分析网格**：ffmpeg 把视频缩放到 `320×180`（`scale=320:180:flags=area`）输出 RGB24，同时用 `showinfo` 取每帧 `pts_time`；4K 源与小夹具的分析成本相同。
- **真实变化帧**：相邻帧在网格上的平均 8-bit 亮度绝对差 `mean|ΔY|`（0–255）≥ `0.15` 记为一次真实画面变化。该阈值按仓库夹具标定：`testsrc` 连续运动约 0.30–0.40，H.264 克隆冻结尾帧最大约 0.09。`real_change_fps = 变化边数 / (末帧 PTS − 首帧 PTS)`。**容器/编码标称帧率（`r_frame_rate`）与插帧帧率只进 `ffprobe.fps_nominal`，不计入 `real_change_fps`。**
- **黑场**：单帧 ≥98% 像素亮度 ≤24（对齐 ffmpeg `blackdetect` 的 `picture_black_ratio_th=0.98` / `pixel_black_th≈0.10`）记为黑帧；`black_ratio = 黑帧数 / 解码帧数`（时间线覆盖占比，不是全片平均黑像素比例——testsrc 与深色 UI 本身含大面积黑条）。连续黑帧合并为 `black_segments:[{start,end}]`，段长 = 末帧 PTS + 一帧时长。
- **冻结**：相邻边 `mean|ΔY| < 0.15` 且两端都不是黑帧的连续运行，合并为 `freeze_segments`（黑场不计入冻结，避免重复计数）；短于 0.1 s 的运行丢弃。
- **时间戳间隙**：相邻 PTS 差 ≥100 ms 记入 `stalls:[{ts,gap_ms}]`（`ts` 为间隙前一帧 PTS）；`timestamp_gaps_p95_ms` 是全部相邻帧间隔的 95 分位（线性插值），刻画正常节拍。
- **方向**：优先读 ffprobe `side_data_list[].rotation`（Display Matrix），回退流标签 `rotate`；归一化为 `none / rotate_90 / rotate_180 / rotate_270`。
- **`metrics_sha256`**：对 `{ffprobe, measured, thresholds, checks}` 的规范化 JSON（固定字段顺序）取 SHA-256；不含产物绝对路径、时间戳与工具版本，便于跨目录复算。
- **判定**：7 个 check 全过 `verdict=pass`，否则 `fail`；CLI 分别返回 0 / 1，且失败 Envelope 的 `data` 仍是完整报告。

### 2.4 合成夹具回归（与单测同一配方）

`go test ./internal/cast/...` 会在本机有 ffmpeg 时自动生成下列夹具并断言指标与造入参数一致（无 ffmpeg 时 skip）。手工复现：

```bash
FF=ffmpeg
# 干净 30fps testsrc：6s = 180 帧，连续运动
$FF -y -f lavfi -i "testsrc=size=320x240:rate=30:duration=6" \
  -c:v libx264 -pix_fmt yuv420p -crf 20 -g 30 clean30.mp4

# 三段：3s 运动(90帧) + 1.5s 黑场(45帧) + 1s testsrc 经 tpad 克隆 2s(共90帧)
$FF -y -f lavfi -i "testsrc=size=320x240:rate=30:duration=3" -c:v libx264 seg-a.mp4
$FF -y -f lavfi -i "color=c=black:size=320x240:rate=30:duration=1.5" -c:v libx264 seg-b.mp4
$FF -y -f lavfi -i "testsrc=size=320x240:rate=30:duration=1" \
  -vf "tpad=stop_mode=clone:stop_duration=2" -c:v libx264 seg-c.mp4
printf "file 'seg-a.mp4'\nfile 'seg-b.mp4'\nfile 'seg-c.mp4'\n" > concat.txt
$FF -y -f concat -safe 0 -i concat.txt -c copy concat.mp4
# 第 135 帧起 PTS +2s，制造约 2033ms 时间戳间隙
$FF -y -i concat.mp4 -vf "setpts='if(lt(N\,135),PTS,PTS+2/TB)'" \
  -c:v libx264 -pix_fmt yuv420p bad-segments.mp4
# 180° Display Matrix（ffprobe 报 rotation=-180，工具归一化为 rotate_180）
$FF -y -display_rotation 180 -i clean30.mp4 -c copy rot180.mp4

spacepro cast measure --source bad-segments.mp4 --duration-sec 0 --out /tmp/measure-fixture --json
```

断言口径（容差内）：`decoded_frames≈225`、`black_ratio≈0.20`、`black_segments=[3.0,4.5]`（1.5 s）、`freeze_segments` 含 `[7.5,9.5]`（2.0 s）、`stalls[0].gap_ms≈2033` 且 `ts≈4.467`、`timestamp_gaps_p95_ms≈33.33`、`rot180.mp4` 的 `orientation_hint=rotate_180`、contact sheet 为 1280×540 非空 JPEG。

---

## 3. `spacepro cast diagnose` — 一跳一阶段诊断

### 3.1 用法

```bash
# USB：默认 local-port 13342 -> 头显 3342
spacepro cast diagnose --transport usb --local-port 13342 --duration-sec 5 --json

# Wi-Fi：显式头显地址（文档地址示例）
spacepro cast diagnose --transport wifi --host 203.0.113.10 --remote-port 3342 --duration-sec 5 --json
```

### 3.2 七个阶段

| 阶段 id | 动作 | 关键证据 |
| --- | --- | --- |
| `loopback_forward` | USB：`adb forward --list` 中匹配 `tcp:<local> -> tcp:3342`；Wi-Fi：跳过并附 Wi-Fi 频段信息 | 规则行 / 行数 |
| `forward_health` | TCP 拨号 `127.0.0.1:<local>`（USB）或 `<host>:<remote>`（Wi-Fi），2 s 超时 | 拨号成功/错误 |
| `wake_business_code` | `POST /api/cast_initiative`（与 `cast flv-start` 同一 payload），解析 HTTP 状态与 JSON `code` | `http_status`、`business_code`（0 为接受；`-4` 等为会话态/忙） |
| `cast_page` | `GET /cast`，记录状态、字节数、是否含 cast 标记 | HTTP 状态/字节 |
| `media_get` | 对 `/test.flv?abr_pts=-800` 发**有界** GET（5 s 超时、最多读 2 MiB、不跟随重定向） | HTTP 状态、读取字节 |
| `flv_tags` | 纯 Go 逐 tag 校验 FLV 头/PreviousTagSize/边界，并要求到达**完整 coded video tag**（AVC packet type=1 等）；只有 sequence header 不算 | `valid_header/status/tags/video_tags/coded_video_tags/first_video_codec` |
| `sample_decode` | ffmpeg 限时解码媒体 URL 到 null，解析最后 `frame=` 计数；ffmpeg 缺失时该阶段 `skipped`（不影响前六阶段结论） | 解码帧数 |

前置阶段失败时，下游阶段标记 `skipped`（例如媒体 404 后不再扫 tag/解码）。

### 3.3 `verdict_code` 判定表（优先级从高到低）

| verdict_code | 触发条件 | CLI 退出 | 典型 remediation（`remediation[].command` 可直接复制） | pit_refs |
| --- | --- | --- | --- | --- |
| `pdc_connect_conflict` | 主机 `ps` 同时见 PICO Developer Center 与 PICO Connect/`ps_server`（或头显 `ps_server`） | **5** | `spacepro cast obs-doctor --strict --json`；退出 PDC 或 PICO Connect 其一 | `docs/PITFALLS_AND_HARDWARE_BUGS.md` §1.1/§3.5；`skills/spacepro/SKILL.md` |
| `forward_missing` | USB 无匹配 forward 规则，或 TCP 健康拨号失败；或健康但唤醒请求不可达 | 1 | `spacepro cast flv-start --transport usb --local-port 13342 --remote-port 3342 --json`；`adb forward tcp:13342 tcp:3342`；`spacepro doctor --json` | PITFALLS §2.1；DEVICE_ACCEPTANCE_SPEC 队列规则 |
| `wifi_24g_bottleneck` | Wi-Fi 且 ADB `cmd wifi status` 报 2.4 GHz | 1 | 把头显锁到 5/6 GHz SSID；`spacepro cast flv-start --transport wifi --host <5GHz-ip> --json` | PITFALLS §2.5（2.4G/DFS/AWDL Ch.149 周期卡顿）；WIRELESS_AND_NETWORKING |
| `single_slot_busy` | 唤醒 HTTP 2xx 但业务码非 0（如 `-4`）/忙标记 | 1 | 关闭其他投屏消费者（OBS 媒体源、PDC 接管、PICO Connect 虚拟屏）后重建 `/cast` 会话；`spacepro cast obs-doctor --json` | DEVELOPER_FIELD_NOTES 2026-12-04 业务码 −4；DEVICE_ACCEPTANCE_SPEC §4.3 单写者 |
| `wake_ok_media_404` | 唤醒 HTTP 200 且业务码 0，但媒体 GET 为 404（2026-12-04 复现项） | 1 | 从头显「投屏」入口重开 `/cast`、点「建立投屏」并完成头显系统确认（页面在播放器 play 事件后才报成功）；随后跑 `cast measure` | DEVELOPER_FIELD_NOTES「投屏返回 HTTP 200，OBS 仍然只有静帧」 |
| `wake_business_error` | 唤醒 ok 但媒体返回其他 4xx/5xx | 1 | 核对固件媒体路径（本版 `/test.flv?abr_pts=-800`），重建会话后重试 | 同上 |
| `flv_stall` | 媒体 200 但无完整 coded video tag，或抽样解码 0 帧 | 1 | `spacepro cast measure --source <flv-url> --duration-sec 30 --out cast-measure --json`；检查编码器/单槽 | CAST_SAMPLE_CHECK 口径；FIELD_NOTES「画面有多少张真正发生了变化」 |
| `ok` | 七阶段全部通过（sample_decode 在 ffmpeg 缺失时为 skipped 且 FLV tag 已证明 coded 视频） | 0 | 建议直接跑 `cast measure` 量化 | — |

`remediation[].risk` 取值 `safe`（只读命令）/ `modify`（建 forward、切频段、关消费者等需用户在设备时间窗执行的动作）/ `high_risk`（退出 PDC/Connect 等）。diagnose 本身不执行这些修复命令。

离线表驱动测试用 `httptest` 模拟 `/api/cast_initiative`、`/cast`、`/test.flv` 的 200/404/忙码/伪 FLV，用 `cli.FakeRunner` 模拟 `adb forward --list`、`cmd wifi status`、`ps` 与 ffmpeg，覆盖上表全部 verdict 与退出码。

---

## 4. `spacepro cast accept` — 一跳一证验收编排

### 4.1 任务 YAML

```yaml
# cast-accept.yaml —— 投屏链路验收任务卡（支持本工具的两级缩进 YAML 子集）
name: cast-link-4k30-usb
slug: cast-link-usb
source: http://127.0.0.1:13342/test.flv?abr_pts=-800   # 也可用 --source 覆盖；本地文件路径亦可
transport: usb                 # usb | wifi
local_port: 13342
remote_port: 3342
host: ""                       # wifi 时填头显 5GHz IPv4（公开文档用 203.0.113.x）
duration_sec: 30               # measure 拉流/量化窗口
diagnose_duration_sec: 5       # diagnose 抽样解码窗口
strict: false                  # true 时 obs-doctor 的 warn 也判失败
obs_doctor: true
thresholds:
  min_real_change_fps: 30
  max_black_ratio: 0.01
  max_freeze_sec: 0.5
  max_stall_gap_ms: 1000
receiver:
  screenshot: ./evidence/second-end-obs-projector.png  # 接收端（Mac/OBS/会议侧）第二证据截图
  manual: true                # 截图由操作者人工截取/提供（来源标记）
  label: obs-projector-preview
  note: OBS 投影-预览窗口 4K30 画面，已目检编号卡递增
```

运行：

```bash
spacepro cast accept \
  --task cast-accept.yaml \
  --out docs/device-evidence/cast-link-usb/20261205-0900-local \
  --json
# 也可不用 YAML：--source <url|file> [--receiver-shot <png>] [--receiver-manual] [--strict]
```

### 4.2 证据目录（沿用 device-acceptance 契约）

```text
<out>/
  report.json            # AcceptReport（criteria/verdict/各阶段报告内联）
  report.md              # 中文人读报告（阶段表、指标、checks、接收端哈希、followups）
  diagnose.json          # 七阶段诊断报告
  obs-doctor.json        # OBS/PDC/Connect 只读报告
  qa-claim-draft.json    # qa-ledger/v1 claim 事件草稿，tier=receiver-confirm，status=unverified
  receiver/
    second-end.png       # 接收端截图副本（PNG/JPEG/GIF/WebP；校验非空与图像尺寸）
  measure/
    metrics.json         # cast measure 完整报告
    contact-sheet-01.jpg
```

`report.json` 的 `receiver_confirm` 块严格包含：

```json
"receiver_confirm": {
  "second_end_screenshot": true,
  "path": "receiver/second-end.png",
  "sha256": "<64hex>",
  "bytes": 183422,
  "width": 1920, "height": 1080,
  "manual": true,
  "label": "obs-projector-preview",
  "note": "..."
}
```

### 4.3 判定与 QA ledger 草稿

`verdict=PASS` 要求 `criteria` 全部为 true：

- `diagnose_ok`：diagnose `verdict_code=ok`；
- `measure_pass`：measure `verdict=pass`（四道阈值 + 解码/contact sheet 全过）；
- `obs_doctor_ok`：obs-doctor 非 conflict；`--strict`/任务 `strict:true` 时 warn 也失败；
- `receiver_confirm`：存在**非空、可解码、带 SHA-256 的接收端截图**。只有 `manual:true` 文字而无截图不算证据；
- `no_mutex_conflict`：无 PDC/Connect 互斥。

任一不满足 → `verdict=FAIL`，CLI 退出 1（互斥冲突为 5），报告与草稿仍落盘。Agent 不代用户勾选佩戴/目视结论；接收端截图含真实房间/IM/姓名时，提交前须过 `scripts/zero-leak-audit.sh` 并人工脱敏目检。

`qa-claim-draft.json` 是 [`internal/qa`](../) `qa-ledger/v1` 的 `claim` 事件形状（本分支不依赖 qa 包）：`type:"claim"`、`tier:"receiver-confirm"`、`status:"unverified"`、`prompt_ref:"cast-measure-accept-a"`、`evidence[]` 对接收端截图标 `receiver-confirm`、对 `measure/metrics.json` 标 `offline-dsp`、对 `diagnose.json`/`obs-doctor.json` 标 `process-liveness`，每条带路径/SHA-256/字节数。后续由 QA ledger 工作流（`spacepro qa claim add` / reconcile）复核哈希后再 `verify`；accept 自身绝不把 claim 写成 verified。

---

## 5. 测试与离线验证

```bash
go build ./...
go vet ./...
go test ./internal/cast/...          # 含 ffmpeg 夹具参数恢复、httptest 诊断表、Fake 编排聚合
go test ./...                        # 全仓
go test -race ./internal/cast/...    # 流式解码 goroutine/channel 竞态
```

测试覆盖：

- `measure_test.go` + `cast_fixture_test.go`：真实 ffmpeg lavfi 夹具（30fps testsrc 已知帧数、黑场段、tpad 冻结段、setpts 时间戳间隙、`-display_rotation 180`），断言指标与造入参数一致（容差）、contact sheet 尺寸、`metrics_sha256` 可复算、`metrics.json` 落盘、退出码 0/1/2/3/4 与 Envelope。
- `diagnose_test.go`：`httptest` 模拟唤醒/`/cast`/媒体 404·200·伪 FLV，`cli.FakeRunner` 模拟 forward/2.4G Wi-Fi/PDC+Connect/ffmpeg，表驱动断言 8 种 `verdict_code` 与退出码（含 5）；`ScanFLVTags` 对真实 FLV 夹具与 404 文本的单测。
- `accept_test.go`：YAML 子集解析（含错误）、Fake 阶段注入下的 PASS/缺接收端/measure 失败聚合与 followups、真实 `RunMeasure` 阶段接入证据目录与 claim 哈希、CLI 退出码 0/1/5 映射与 YAML→配置传递。

所有测试离线运行；无 ffmpeg 时夹具测试自动 skip，其余单测不受影响。

## 6. 安全与边界

- `measure`/`diagnose` 标注只读（`spacepro.access=read`，MCP 默认暴露）；`accept` 标注 `modify`（只写本次证据目录与草稿，不触设备）。
- 本工具不执行 `adb forward` 变更、不安装/启动应用、不停 PICO Connect/`ps_server`、不改网络；修复动作以 `remediation[].command` 建议给出，由设备时间窗内的单一写者执行。
- 文档与测试夹具只使用 `127.0.0.1` 与 RFC 5737 文档地址（`192.0.2.x`、`203.0.113.x`）；公开提交前运行 `./scripts/zero-leak-audit.sh`。
