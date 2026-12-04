# DEVICE_ACCEPTANCE_SPEC.md — 设备验收规范与时间窗 SOP

> 文档定位：单台共享 PICO Space Pro 上，kit 示例与配套应用的**可重复验收流水线**、证据契约、脱敏标准与设备时间窗规则。它是 [`DOD_QUALITY_GATE.md`](DOD_QUALITY_GATE.md) L2/L8 指标的操作层；可执行脚本由设备链路分区在 `scripts/acceptance/` 落地（待办 T19），本文件是其规格蓝本。
> 成稿基线：2026-12-04，PICO Space Pro（`B3110` / `SM8850P` / PICO OS 6.3.0 / Android 16）。凡本机尚未闭环的步骤一律标 **待实测**；本文不含设备序列号、私网地址、凭据、真实姓名/联系方式与本机绝对路径，提交前须过 `./scripts/zero-leak-audit.sh`。
> 边界：本规范只定义流程与契约；任何安装、启动、录屏、网络变更等设备写操作都必须在授权时间窗内由单一设备写者执行，Agent 不代用户勾选佩戴验收结论。

---

## 1. 适用对象

- kit 仓 `examples/` 下全部示例，重点是六个旗舰示例：`stereo-viewer`（Parallax Studio 视差放映室）、`spatial-measure`（Point Ruler 点尺）、`tracing-table`（Tracing Table 描图台）、`orbit-courier`（Orbit Courier 引力邮差）、`echo-garden`（Echo Garden 回声花园）、`perspective-postcards`（Perspective Postcards 借景邮票）；其余技术 sample（`webspatial-react`、`spatial-compose-kotlin`、`display-cadence`、`openxr-native`、`unity-spatial`、`webxr-webspatial`、`spatialml-litert`、`controller-tracker-harness` 等）按其定位采引导循环或降级为诊断卡/探针验收。
- 经 kit CLI 管理的配套开源应用（GazeDrop XR、HoloVoice XR、NetSight MR、Neon Coaster XR 等兄弟仓）适用同一流水线；其包名、版本与场景卡由各仓维护，本规范提供统一契约。
- 任何 APK / Web 构建在进入 Release 门或比赛交件前，至少跑一次第 2 节八步流水线；参赛硬指标（多窗口编排 + 30 分钟无崩溃 soak）按 [`DOD_QUALITY_GATE.md`](DOD_QUALITY_GATE.md) S1 执行。

## 2. 验收流水线总览（八步门禁）

每个应用、每个构建版本跑一次完整流水线，产物全部落入 `docs/device-evidence/<app-slug>/<YYYYMMDD-HHMM>-<lane>/`（目录契约见第 6 节）。任一门禁 FAIL 即终止该应用并按第 5 节队列规则记录，不得「先记 PASS 后补证据」。

| 步 | 名称 | 关键动作 | 门禁（不通过即 FAIL/BLOCKED） | 主要产物 |
| --- | --- | --- | --- | --- |
| 0 | 排队与基线 | 查设备队列无 running；取设备只读快照；记录窗口与操作者 | 已获窗口授权；无其他写者；设备在线且热等级可接受 | `queue-event`、`device-snapshot.json` |
| 1 | 精确 APK 对账 | 算 SHA-256；`apksigner` 验签与证书摘要；16 KB ELF；`aapt2` 读包名/版本/LAUNCHER/权限；与冻结 RC 清单比对 | 哈希与指定 APK 逐字节一致；包名一致；16 KB 对齐 | `apk-meta.json` |
| 2 | 安装 | 单一 transport（优先回环无线 `127.0.0.1:15555`）安装精确 APK；写 JSONL 台账；需要时授权权限 | `Success`；`spacepro system verify-apk` 本地/设备哈希一致（退出 0） | `install.jsonl`、`verify-apk.json` |
| 3 | 冷启动 | `force-stop` 后 `am start -W` 解析 LAUNCHER；回读 ResumedActivity；记录冷启动 TotalTime | 启动成功且目标 Activity resumed；冷启耗时留数（参考 ≤3 s 团队目标，基线**待实测**） | `launch.json`、首屏截图 |
| 4 | 核心流程 | 按第 3 节场景卡执行序列；每步截图/标记；区分自动化步骤与需佩戴者步骤 | 场景卡 P0 步骤全部有证据；已知回归项按实际构建判定（不得用旧包证据顶替） | `flows.json`、`shots/step-*.png` |
| 5 | 截图与录屏 | 每关键态空间截图；60–120 s（或场景规定）头显视角视频；`ffprobe` 核验非空；contact sheet 脱敏目检 | 截图为真实空间合成（非 0 字节/桌面渲染）；视频有有效帧与时长；脱敏通过 | `shots/`、`clips/`、`media-check.json` |
| 6 | Soak | 单应用验收 30–300 s（流水线默认 300 s）；参赛门禁跑 1800 s（30 min）并每 5 min 一次核心交互 | PID 不重启、0 FATAL、0 ANR；PSS 无失控增长；温度/电量记录 | `soak.json`、`thermal.json` |
| 7 | 崩溃/ANR 复查 | logcat 窗口过滤 + `/data/anr` + 近 7 天 ANR 快照；历史 ANR 必须复验 | 本窗口目标包 0 FATAL/0 ANR；历史 ANR 在新构建不复现（或建 issue） | `crashes.json`、`logs/logcat-window.txt` |
| 8 | 证据归档与脱敏 | 生成 `report.json`+`report.md`；过 zero-leak；更新 `docs/device-evidence/INDEX.md`；大视频走 Release/本机证据树清单 | 报告字段完整；脱敏审计通过；INDEX 行可回溯 | `report.json/md`、`INDEX.md` 行 |

时间窗归因口径：只统计启动时刻之后时间戳的 FATAL/ANR 块，避免 ring buffer 旧崩溃算到本次运行（kit `spacepro app accept` 实现同一口径；该命令随 PR 合并后可直接编排本流水线）。

### 2.1 可照做的 Runbook 脚本蓝本

> 这是第 2 节流水线的脚本化规格，也是 `scripts/acceptance/`（T19）的实现蓝本。本文件不创建脚本；落地脚本必须 `bash -n` 通过、非 TTY 不挂起、所有写操作先 `--dry-run`，并用 FakeRunner/夹具测试，不真的调 adb 跑测试。

```bash
#!/usr/bin/env bash
# device-accept-runbook.sh — 单应用八步验收（规格蓝本，见 docs/DEVICE_ACCEPTANCE_SPEC.md）
# 用法: APP_PKG=dev.spacepro.tracing APK=/path/to/app.apk APP_SLUG=tracing-table \
#       EXPECT_SHA256=<可选> SOAK_SEC=300 ./device-accept-runbook.sh [--dry-run]
set -euo pipefail

TRANSPORT="${TRANSPORT:-127.0.0.1:15555}"   # 优先回环无线；USB 时由窗口 booking 指定 serial
SPACEPRO="${SPACEPRO_BIN:-spacepro}"
SOAK_SEC="${SOAK_SEC:-300}"
LANE="${LANE:-local}"
TS="$(date +%Y%m%d-%H%M)"
EVID="docs/device-evidence/${APP_SLUG:?}/${TS}-${LANE}"
DRY=""
[[ "${1:-}" == "--dry-run" ]] && DRY="--dry-run"

mkdir -p "$EVID"/{shots,clips,logs}
ADB=(adb -s "$TRANSPORT")

# 0. 基线（只读）
"${ADB[@]}" devices -l | sed -E 's/^([A-Za-z0-9._:-]+) +device .*/transport=<masked> state=device/' > "$EVID/device-transports.txt"
"${ADB[@]}" shell getprop ro.build.version.release        > "$EVID/logs/android-release.txt"
"${ADB[@]}" shell getprop ro.build.version.incremental    >> "$EVID/logs/android-release.txt"
"${ADB[@]}" shell dumpsys battery                         > "$EVID/thermal-before.txt"

# 1. APK 哈希与静态门禁
ACTUAL_SHA="$(shasum -a 256 "$APK" | awk '{print $1}')"
echo "{\"apk\":\"$APK\",\"sha256\":\"$ACTUAL_SHA\"}" > "$EVID/apk-meta.json"
if [[ -n "${EXPECT_SHA256:-}" && "$ACTUAL_SHA" != "$EXPECT_SHA256" ]]; then
  echo "HASH_MISMATCH: $ACTUAL_SHA != $EXPECT_SHA256" >&2; exit 2
fi
AAPT2="$(ls "$HOME/Library/Android/sdk/build-tools/"*/aapt2 2>/dev/null | tail -1 || true)"
[[ -n "$AAPT2" ]] && "$AAPT2" dump badging "$APK" | grep -E "^package:|launchable-activity:|uses-permission:" > "$EVID/apk-badging.txt" || true
apksigner verify --print-certs "$APK" > "$EVID/apk-signer.txt" 2>&1 || true
# 16KB ELF 对齐：或直接用 spacepro offline sideload 的安装前预检
if command -v readelf >/dev/null 2>&1; then
  readelf -lW "$APK" 2>/dev/null | grep -E "LOAD" | head -5 > "$EVID/apk-elf-loads.txt" || true
fi

if [[ -n "$DRY" ]]; then
  echo "[dry-run] 将安装 $APK 到 $TRANSPORT，验收 $APP_PKG，soak ${SOAK_SEC}s，证据 $EVID"; exit 0
fi

# 2. 安装（app accept 合入后优先: $SPACEPRO app install "$APK" --replace --grant-all --json）
"${ADB[@]}" install -r "$APK" | tee "$EVID/install.txt"
"$SPACEPRO" system verify-apk --package "$APP_PKG" --apk "$APK" --json > "$EVID/verify-apk.json"

# 3. 冷启动
"${ADB[@]}" shell am force-stop "$APP_PKG"
COMP="$("${ADB[@]}" shell cmd package resolve-activity --brief "$APP_PKG" | tail -1)"
"${ADB[@]}" shell am start -W -n "$COMP" | tee "$EVID/launch.txt"
sleep 8
"${ADB[@]}" shell dumpsys activity activities | grep -E "ResumedActivity|mResumedActivity" | head -3 > "$EVID/resumed.txt"

# 4-5. 核心流程由第 3 节场景卡驱动；每步截图示例：
"$SPACEPRO" xr capture-shot --spatial --size 1920x1080 --out "$EVID/shots/00-cold.png" --json > "$EVID/shot-00.json" || \
  "${ADB[@]}" exec-out screencap -p > "$EVID/shots/00-cold.png"

# 5b. 录屏（单次 ≤300s；长片分段或用头显原生录屏）
"$SPACEPRO" xr capture-video --duration "${VIDEO_SEC:-60}" --out "$EVID/clips/main.mp4" --json > "$EVID/video.json" || true
ffprobe -v error -show_entries format=duration,size:stream=width,height,nb_frames \
  -of json "$EVID/clips/main.mp4" > "$EVID/media-check.json" 2>/dev/null || true

# 6. Soak（验收档 30–300s；参赛 30min 用 SOAK_SEC=1800 INTERVAL=30）
"$SPACEPRO" xr soak-test --package "$APP_PKG" --duration "$SOAK_SEC" --interval "${INTERVAL:-30}" \
  --json > "$EVID/soak.json"
"${ADB[@]}" shell dumpsys battery > "$EVID/thermal-after.txt"

# 7. 崩溃/ANR 窗口复查
"${ADB[@]}" logcat -d -v threadtime > "$EVID/logs/logcat-window.txt"
grep -E "FATAL EXCEPTION|ANR in $APP_PKG" "$EVID/logs/logcat-window.txt" > "$EVID/crashes.txt" || true
"${ADB[@]}" shell 'ls -lt /data/anr/ 2>/dev/null | head -10' > "$EVID/anr-list.txt" || true

# 8. 报告汇总 report.json/report.md（schema 见第 6 节），随后：
#   bash scripts/zero-leak-audit.sh
#   人工 contact sheet 脱敏目检后，把 INDEX 行追加到 docs/device-evidence/INDEX.md
```

脚本纪律：`ADB` 一律带 `-s "$TRANSPORT"`，杜绝多 transport 下 `Multiple online ADB devices`；**严禁对 USB serial 执行 `adb reverse`**，无线隧道只走 `127.0.0.1:15555` 回环或 `ssh -R`（见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §2.1）。

## 3. 应用场景卡（按 app 裁剪的 ①–⑧ 序列）

每个应用在验收前填写一张场景卡（模板见 [`DOD_QUALITY_GATE.md`](DOD_QUALITY_GATE.md) 附录清单与本文件第 6 节 schema 的 `flows`）。通用最小序列：

1. **安装与首跑**：精确哈希安装 → 冷启 → 首屏（默认中文、无调试控件、无占位数据）。
2. **权限**：首次权限弹窗授予走主流程；再测拒绝态有替代路径与「去系统设置开启」引导（不得像死路）。
3. **核心闭环**：按应用主路径完成至少一个完整任务（如描图台：选图→三点标定→调透明度→投影描线；回声花园：听短语→六植物回放→录音交换；放映室：开片→深度估计→左右眼校准→播放/中断恢复；点尺：平面两点测距 0.5/1.0 m 五组读数；邮差：三路线签收+挑战码；借景邮票：三景合拢→导出 PNG 回读）。
4. **输入与交互**：手柄 Y/B Back 成栈；凝视/悬停焦点环与放大/按压态；60dp 命中。
5. **i18n 与主题**：中文默认；英文资源完整（C 区 T12 类任务）；明暗主题与减弱透明/减弱动效降级。
6. **失败与中断**：断网/切 AP（如适用）、权限拒绝、媒体解码错误与音频恢复、传输取消、进程重启后续档。
7. **性能与稳定**：核心场景分段帧率/帧时间；300 s 短 soak；参赛 RC 跑 1800 s。
8. **证据**：每步截图 + 头条功能 10–30 s 视频 + JSON 回执；真机/桌面分区标注。

已知真机待验项（截至 2026-12-04，由用户时间窗执行，Agent 不代勾）：描图台三点标定毫米精度与权限流程、放映室音频中断恢复与深度模型首备、各示例最终签名包连续 30 min soak、controller-tracker-harness 的 Motion Tracker/手柄 HyperSense 配对校准（硬件已到货）、GazeDrop 四符号配对核对、四款 WebXR 佩戴交接。

## 4. 设备时间窗 SOP

### 4.1 窗口类型

| 窗口 | 时长 | 适用 | 可完成步骤 |
| --- | --- | --- | --- |
| 快窗 | 5–10 min | 单 APK 哈希安装、冷启、1–2 个核心步骤、截图与短录屏、60–300 s 短 soak、崩溃复查、只读快照 | 第 0–5、7–8 步的最小证据集；不含 30 min 参赛 soak 与多人/尺量/手柄配对 |
| 标准窗 | 30–45 min | 2–4 个应用批次验收，或单旗舰完整场景；窗内后台并行 1800 s soak（soak 为只读轮询，不占写者交互） | 完整八步；需要佩戴/说话/手柄的环节集中在此时段 |
| 长窗 | 60–90 min 或跨窗 job | 30 min soak + 多应用 + 真机精度/佩戴主观记录 | soak 可跨窗，结果回补同一证据目录 |

### 4.2 预约模板（发给设备所有者，可直接复制）

```text
【设备窗口预约 · DEVICE_QUEUE booking】
任务：<任务编号与一句话目标>
应用与包：<名称> <package>；APK：<仓内/证据树相对路径>；期望 SHA-256 前缀：<12 位>
窗口类型：5–10 分钟快窗 / 30–45 分钟标准窗；建议时间：<起止>
需要你做的：<仅授权 / 佩戴 2–3 分钟 / 全程佩戴并操作 / 提供真人语音或手柄>
会对设备做的写操作：安装指定 APK（原位替换，保留数据或全新安装已注明）、冷启动<包>、
录屏与截图、运行 soak；不会做：不改网络/代理/VPN、不停 PICO 互联与 ps_server、
不切坞输入档、不提交任何账号/表单、不读凭据文件。
对当前三屏办公的影响：验收期间头显前台切到被测应用，三屏会被打断；
结束后按本规范第 8 节恢复显示并请你目视确认。
回滚：若新包异常，用旧包名/SHA 前缀的回滚 APK 经同一 transport 回滚并 verify-apk；
签名不一致需卸载重装时会先再问一次。
```

快窗纪律：到点即收尾，不临时追加第二个应用；需要佩戴的步骤提前说明；历史上「用户正在使用三屏、要求保留」的推迟必须在预约时显式预期。

### 4.3 队列规则（单一写入者）

1. 一台头显同一时刻只有一个设备写者；所有写操作（`adb install/uninstall`、`am start/force-stop`、`pm grant`、`adb push`、`logcat -c`、`settings put`、`adb reverse/forward` 变更、`adb reboot`、切坞/显示/网络、启停 PICO 互联/`ps_server`、`scrcpy`、OBS 写设置、任何对外提交）必须持 booking。
2. 队列载体建议 `docs/device-evidence/queue/DEVICE_QUEUE.jsonl`（schema 见 6.2），追加不覆盖，状态变更各写一行带同一 `booking_id`；`running` 只能由持锁写者在拿到设备锁后追加。
3. 设备锁：访问同一设备的命令共享锁（如 `~/.cache/spacepro/locks/device-<key>.lock`，flock）；脚本侧拿不到锁按退出码 5（互斥/单槽冲突）退出，不排队强抢。业务 booking 锁与进程文件锁两者都要。
4. `scheduled_start` 超过 10 min 未开始可置 `cancelled` 并释放锁；证据目录与已采只读数据保留。
5. 主机侧同理：同一文件串行编辑、不同文件才可并行；Gradle 构建遵守工程锁与 `--offline --max-workers=2`（本仓 Android 任务约定）。

### 4.4 任何时间都允许的只读白名单

| 类别 | 命令示例 | 边界 |
| --- | --- | --- |
| transport 枚举 | `adb devices -l`；`adb -s 127.0.0.1:15555 shell getprop <prop>` | 报告中序列号只记 transport 类型 |
| 包与版本 | `adb shell pm list packages [-3]`；`dumpsys package <pkg>`；`spacepro app list/info`（命令合入后） | 只读 |
| 前台/焦点 | `dumpsys activity activities \| grep ResumedActivity`；`dumpsys window` | 不发 `am start` |
| 健康/资源 | `dumpsys battery`、`dumpsys meminfo <pkg>`、`dumpsys thermalservice`、`dumpsys gfxinfo <pkg>`；`spacepro doctor`；`spacepro wireless status --wifi-only --json`；`spacepro mac display-check [--stream-status]` | 不写 |
| 日志/ANR | `adb logcat -d -v threadtime`；`ls -l /data/anr/` 与读 ANR 块 | 不执行 `logcat -c`；归档前脱敏 |
| 截图 | `spacepro xr capture-shot --spatial`；`adb exec-out screencap -p` | 截图含真实房间/IM/姓名时必须目检+脱敏；轮询 ≥30 s、不常驻循环 |
| 本机伴侣健康 | `curl -s http://127.0.0.1:<port>/health` | 仅 loopback；不读各服务 data/凭据目录 |
| 仓库与 CI 取证 | `git log/show`、`gh pr checks/view`、本地 `go test`/`gradle test`/`npm test` | 构建不碰设备 |

只读轮询间隔 ≥ 30 s，禁止 tight loop；adb 命令串行使用单一 adb server；显式带 `-s` 消除多 transport 歧义。

## 5. 证据目录与 JSON 契约

### 5.1 目录布局

```text
docs/device-evidence/
  INDEX.md                         # 每行一次验收：日期/应用/包/版本/SHA前缀/transport/窗口/verdict/证据路径/操作者
  queue/DEVICE_QUEUE.jsonl          # 队列事件（第 4.3 节）
  <app-slug>/<YYYYMMDD-HHMM>-<lane>/
    report.json  report.md
    apk-meta.json  apk-badging.txt  apk-signer.txt  apk-elf-loads.txt
    install.txt  verify-apk.json  launch.txt  resumed.txt
    device-transports.txt  snapshot.json
    thermal-before.txt  thermal-after.txt
    flows.json
    shots/step-01-*.png
    clips/main.mp4  media-check.json
    soak.json
    crashes.txt  anr-list.txt
    logs/logcat-window.txt
    redaction-check.txt            # zero-leak 结果 + contact sheet 目检记录
```

大视频（通常 >20 MB）不进 git：上传对应应用 GitHub Release 或保留在本机权限 600/700 的 QA 证据树（含未脱敏素材，不入库），`report.json` 记录 Release URL 或本机清单与 SHA-256。

### 5.2 `report.json` 最小 schema

```json
{
  "spec_version": "device-acceptance/v1",
  "booking_id": "BQ-YYYYMMDD-001",
  "generated_at": "2026-12-04T05:20:00+08:00",
  "operator_lane": "local|ci|named-worker",
  "device": {"model_code": "B3110", "os": "PICO OS 6.3", "android": "16",
             "transport": "loopback-15555|usb|lan-5555", "serial_recorded": false},
  "apk": {"path": "...", "package": "dev.spacepro.tracing", "version_name": "0.1.2",
          "version_code": 3, "sha256": "<64hex>", "signer_cert_sha256": "<...>",
          "signature_kind": "CN=Android Debug|release", "elf_16kb_aligned": true,
          "source_repo": "pico-space-pro-kit", "source_commit": "<head>"},
  "launch": {"component": "<pkg>/.MainActivity", "cold_total_ms": 0,
             "launch_state": "COLD|WARM", "resumed_activity": "..."},
  "steps": [{"name": "apk_inspect|install|launch|wait|screenshot|logcat_scan|soak",
             "status": "ok|warn|fail|skipped", "detail": "...", "artifact": "..."}],
  "flows": [{"id": "tr-calibrate", "name": "三点标定",
             "driver": "adb|deep-link|instrumented|human-wear", "status": "pass|fail|blocked",
             "evidence": ["shots/step-*.png", "clips/main.mp4"]}],
  "media": [{"path": "clips/main.mp4", "kind": "video", "bytes": 0,
             "ffprobe": {"duration_s": 60, "width": 2560, "height": 1440, "frames": 0},
             "redaction_reviewed": true}],
  "soak": {"duration_s": 300, "interval_s": 30, "passed": true, "pid_stable": true,
           "pss_start_kb": 0, "pss_end_kb": 0, "pss_growth_pct": 0.0, "samples": []},
  "crashes": [], "anrs": [],
  "thermal": {"battery_temp_c_before": 0, "battery_temp_c_after": 0,
              "battery_level_before": 0, "battery_level_after": 0},
  "verdict": "PASS|PASS_WITH_FOLLOWUPS|FAIL|BLOCKED_NEEDS_USER",
  "criteria": {"hash_match": true, "install_ok": true, "resumed": true,
               "zero_fatal_in_window": true, "zero_anr_in_window": true,
               "core_flows_evidence": true, "soak_passed": true, "redaction_passed": true},
  "followups": ["T11", "BUG-2026-012"],
  "redaction": {"zero_leak_audit": "pass", "contact_sheet_reviewed_by": "<lane>",
                "masked": ["serial", "lan-ip", "pairing-code"]},
  "restore": {"three_screens_restored": null, "display_check_ref": "...", "user_confirmed_at": null}
}
```

判定口径：`PASS` 要求 `criteria` 全 true 且无 P0 流程缺口；有非阻断缺口但证据完整为 `PASS_WITH_FOLLOWUPS`（必须列 followups）；任一硬门禁失败为 `FAIL`；需用户在场/硬件/凭据而无法继续为 `BLOCKED_NEEDS_USER`，不得写成 PASS。退出码对齐 CLI 契约：参数/契约错误 2、运行时验收失败 1、设备不可达 3、缺确认/人工动作 4、互斥/单槽或哈希对账不一致 5、锁定零售机操作 6。

### 5.3 Booking JSONL schema

```json
{
  "schema": "device-queue-booking/v1",
  "booking_id": "BQ-20261204-001",
  "event": "requested|approved|scheduled|running|done|blocked|cancelled",
  "ts": "2026-12-04T05:00:00+08:00",
  "requester": {"lane": "<lane>", "session": "<session/worker>", "agent": "claude|codex|human"},
  "writer": {"lane": "<lane>", "session": "<唯一写者会话>"},
  "task_refs": ["T19"],
  "app": {"slug": "tracing-table", "package": "dev.spacepro.tracing"},
  "apk": {"path": "<相对路径>", "sha256_prefix12": "<12hex>", "source_commit": "<sha>"},
  "window": {"type": "5-10min|30-45min|long-soak|read-only", "scheduled_start": "<ISO>", "duration_min": 10},
  "needs_user": false, "needs_wear": false, "needs_people": false,
  "operations": ["install", "launch", "screenshot", "video", "soak-300s", "logcat"],
  "transport": "127.0.0.1:15555",
  "foreground_interrupts_desktop": true,
  "rollback": {"old_apk": "<相对路径>", "old_sha256_prefix12": "<12hex>", "signature_change": false},
  "evidence_dir": "docs/device-evidence/tracing-table/20261204-0510-local",
  "authorization": {"user_window_granted_at": "<时间或引用>", "granted_by": "user"},
  "restored_desktop": null,
  "notes": ""
}
```

规则：字段缺失或 `authorization` 为空的写操作 booking 不得进入 `running`；用户授权以当次对话/窗口明确同意为准，历史会话转述不算当次授权。

## 6. 媒体与脱敏标准

- 每组应用至少：主菜单/核心玩法/设置/结果页四屏高清组（≥2560×1440 或设备原生空间捕获；`capture-shot --spatial --size 1920x1080` 起步，`--size 2560x1440` 可用性待实测）；≥60–120 s 头显视角真实交互 MP4（非桌面/离屏录制）；可选 <1.8 MB 动画 WebP 预览；文件名带应用 slug、版本与日期。
- 采集路径经验：空间截图优先 `pico-cli capture screenshot --spatial`（普通 screencap 曾直接失败）；`adb exec-out screencap --spatial --size 1280x720 -j` 可出 JPEG；HTTP-FLV 路径稳定输出 3840×2160@约 30 fps/约 15 Mbps，但合成器对该路径固定约 30 fps，是投屏路径上限而非原生上限；屏幕录制/虚拟显示曾产出 0 字节文件，**必须 ffprobe/抽帧核验**，不得把「文件存在」当有效画面。
- 脱敏流水线：素材先过 `scripts/zero-leak-audit.sh` 五类模式（序列号 `PB3110…`、CGNAT、RFC1918、token 前缀、私钥）；再生成 contact sheet 由执行者逐张目检（空间截图含真实房间、桌面窗口、IM、姓名水印），必要时裁剪/打码；配对码、QR、设备名、Wi-Fi 名、二维码、真实消息标题、家庭环境一律不入公开证据；证据 JSON 中设备只写型号代号与 transport 类型。
- 证据绑定构建哈希、日期、设备型号与命令；派生指标（帧率/内存/延迟）固定唯一命令与统计口径，避免同一数字在多文档漂移。
- 商店入库素材另走 [`store/README.md`](../store/README.md) 命名约定与 `node store/validate-store-assets.mjs` 台账。

## 7. 窗口结束后的环境恢复（必做）

1. **停止采集与被测应用**：确认无 `screenrecord`/ffmpeg/`capture-video` 残留；`spacepro app stop <pkg>`（命令合入后）或 `adb -s 127.0.0.1:15555 shell am force-stop <pkg>`；soak job 允许跑完并回收 JSON，不再发起新交互。
2. **头显前台切回用户日常入口**：请用户戴头显回到 PICO 互联/桌面；Agent 不停止、不重启 PICO Connect 与 `ps_server`（安全铁律，见 PITFALLS §1.1/§3.5）。
3. **Mac 侧只读核对显示**：
   ```sh
   spacepro mac display-check --json
   spacepro mac display-check --stream-status --json
   spacepro wireless doctor
   spacepro mac audio-guard status   # 麦克风场景后必查
   ```
   期望屏数/像素/刷新率与窗口前基线一致；`--stream-status` 看近 30 s 各屏订阅/编码区间。
4. **三屏只恢复两路的已知问题**：现场记录过重连后只重新订阅部分虚拟屏、已分配屏停止后不自动恢复（[`BUG_REPORTS.md`](BUG_REPORTS.md) BUG-2026-001）。处理：在头显 PICO 互联界面用桌面流开关或「添加屏幕」重新申请；注意三屏是分配上限，三屏已分配时点「添加屏幕」会申请第 4 块并约 2 s 返回 `-1`——遇到 `-1` 先关闭一路桌面流再添加，或请用户断开重连 PICO Connect 会话；重建需 2–4 分钟稳定，期间不反复点击/拔线；具体菜单路径以当前固件为准，**待实测**并回填本规范。
5. **坞输入档与物理接线**：默认不碰坞实体键；若窗口动过输入档，请用户按实体键切回窗口前档位并等待重建（实体键与系统设置由用户本人操作，Agent 只只读采集）。
6. **桌面排列**：验收中移动过 Mac 窗口/显示器排列的，由用户在「系统设置 → 显示器」恢复；Agent 不执行显示设置写入。
7. **常驻服务回读**：`launchctl list | grep -E 'spacepro|wear' || true`；`spacepro wireless doctor`（期望回环端口与 reverse 正常、零 UsbFfs）；`spacepro mac keepawake status --json`（佩戴守护见 PITFALLS §2.7 的固化与拔线口径）。
8. **画面实证**：需要时请用户在各屏打开 [`examples/display-cadence/index.html`](../examples/display-cadence/index.html) 独立编号卡，确认帧号递增、鼠标可跨屏；用户口头确认后在台账记 `restored=true`。
9. **资源收尾**：关闭本任务创建的临时浏览器标签/QA worker（按 `qa-<topic>` 名清理）、停止本任务新建的临时端口转发、精确删除本任务临时探针（禁用 `rm -rf`）；证据目录落盘并过脱敏。
10. **升级回滚核对**：新包覆盖用户日常包时，按 booking 约定用回滚 APK 经同一 transport `adb install -r` 回滚并 `verify-apk`；debug→正式签名切换因签名不一致必须卸载重装，须在 booking 事先获用户同意。

恢复核对表（写入本次 `report.md` 末尾）：

| 检查项 | 命令/方式 | 期望 | 结果 |
| --- | --- | --- | --- |
| 屏数与模式 | `spacepro mac display-check --json` | 与窗口前基线一致 | 待填 |
| 多路订阅 | `spacepro mac display-check --stream-status --json` | 近期编码区间符合预期 | 待填 |
| 多屏画面 | display-cadence 编号卡 | 各屏帧号递增 | 待填 |
| 无线桥接 | `spacepro wireless doctor` | 回环端口正常、无 UsbFfs | 待填 |
| 护麦/佩戴守护 | `spacepro mac audio-guard status` / `keepawake status` | 守护在跑、输入未被静音 | 待填 |
| 队列与证据 | DEVICE_QUEUE + `INDEX.md` | booking `done`、证据可回溯 | 待填 |
| 用户确认 | 佩戴目视 | 环境与窗口前一致 | 待用户签字/回复 |

## 8. 待实测清单（本规范成稿时未闭环项）

1. 可执行 `scripts/acceptance/` 脚本对至少 1 个 APK 跑通完整八步（当前只有规格与蓝本；T19 交付，测试用 FakeRunner）。
2. 同一精确 APK 在 USB / `127.0.0.1:15555` 回环 / 局域网 `:5555` 三 transport 下的安装、启动、录屏对照（帧计数/码率/中断）。
3. 冷启动 `am start -W` TotalTime 本机基线（参考 ≤3 s 团队目标）与各应用 P50。
4. 三屏恢复中「PICO 互联内重新订阅第三路」的具体菜单路径与 `-1` 后恢复操作（第 7 节第 4 条）。
5. `capture-video`（FLV 路径）在 PICO Connect 三屏会话活跃占用时的单槽可用性与画质；原生头显录屏在当前固件的可用性（曾产出 0 字节）。
6. 各应用修复后 RC 的精确 SHA、签名者（正式 keystore 切换由用户决策）与 30 min soak 指标。
7. 描图台三点标定毫米精度、放映室音频中断恢复与深度模型首备、Tracker 24 关节流与触觉、GazeDrop 配对核对等佩戴项（用户时间窗 U3）。
8. `DEVICE_QUEUE.jsonl` 与 `docs/device-evidence/INDEX.md` 的首次实际写入与维护者确认（本规范只定义格式，未创建台账文件）。

## 9. 与既有文档/任务的衔接

- 质量门阈值与 PR 勾选清单：[`DOD_QUALITY_GATE.md`](DOD_QUALITY_GATE.md)。
- 设备坑与采集路径：[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)（§2.1 UsbFfs、§2.6 重启不自启、§2.7 wear-guard、§3.7 Microdroid、§3.8 FLV 断流）。
- 缺陷台账与官方渠道：[`BUG_REPORTS.md`](BUG_REPORTS.md)；双语报告模板：[`BUG_REPORT_TEMPLATE.md`](BUG_REPORT_TEMPLATE.md)。
- 无线/隧道/投屏护栏：[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)、[`CAST_SAMPLE_CHECK.md`](CAST_SAMPLE_CHECK.md)、[`DEVELOPER_FIELD_NOTES.md`](DEVELOPER_FIELD_NOTES.md)。
- 三屏/坞/显示事实：[`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)、[`MAC_DISPLAY_CHECK.md`](MAC_DISPLAY_CHECK.md)。
- 商店素材：[`store/README.md`](../store/README.md)；分发与上架：[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)。
