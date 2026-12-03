# 设备验收规范与设备时间队列（DEVICE_ACCEPTANCE_SPEC）

> 文档定位：PICO Space Pro 单台共享设备上，全部在册应用的**可重复验收脚本**、**用户时间窗 SOP** 与 **DEVICE_QUEUE 队列规则**。本文件是 `docs/handoff/GAPS_games-clones.md` M11（`docs/DEVICE_ACCEPTANCE_SPEC.md` 媒体标准 + 设备排队/回滚，见该文件:269-286）与 `docs/handoff/GAPS_own-apps.md` OA-05（30 分钟 soak 与真机前台验收流水线，:108-119）的落地规范，对应主待办 T17/T18/T20/T22/T57/T60（`docs/handoff/MASTER_BACKLOG.md:23-24,26,28,63,66`；T57 表行在 :63）。
>
> 成稿锚点：2026-12-04 04:30 CST。写作时只读执行 `adb devices -l` 核对：同一台机型代号 **B3110**（机型见 `docs/DOCK_AND_DISPLAY_GUIDE.md:3`；PICO OS 6.3.0 / Android 16 见 `docs/handoff/GAPS_own-apps.md:6`，事实核查时只读 `getprop` 复核 `ro.build.display.id=6.3.0`、`ro.build.version.release=16`）同时挂三条 transport——USB（序列号按零泄漏规则不录）、回环无线 `127.0.0.1:15555`、局域网直连 `:5555`（RFC1918 地址不录；事实核查时 `adb devices -l` 复核三 transport 仍在线、model 均为 B3110）。这与 T01 要求对账的「adb 三 transport」一致（`docs/handoff/MASTER_BACKLOG.md:7`）。
>
> 证据约定：每条关键结论标注出处（仓内相对路径:行、可复现命令或 PR/URL）。凡本机尚未闭环的步骤一律标 **待实测**。本文不含设备序列号、私网地址、凭据、真实姓名/联系方式；提交前须过 `scripts/zero-leak-audit.sh`（规则见 `scripts/zero-leak-audit.sh:49-53`）。
>
> 写入边界：本文件只新增于 Claude 工作树 `pico-space-pro-kit-claude`（分支 `claude/takeover-board`）；Codex 主检出 `pico-space-pro-kit`（分支 `feat/white-spatial-starters`）为只读来源，不在其中创建或修改任何文件。

---

## 1. 适用范围与验收对象

### 1.1 七款在册应用（本文表 1 的「7 apps」）

「7 款应用」以 kit 官方一键配置手册的 **7-App 生态矩阵**为准（`docs/AGENT_ONBOARDING_PLAYBOOK.md:152-164`），也是 DIGEST 综合判断中的「七个面向用户的产品」（`/tmp/claude-takeover/understand/DIGEST_repos.md:27`）与 T59「七产品发布工程」（`docs/handoff/MASTER_BACKLOG.md:65`）：

| # | 应用 | 包名（applicationId） | 主机侧依赖 / 端口 | 代码与 PR 归属 |
|---|---|---|---|---|
| 1 | GazeDrop XR | `dev.gazedrop.xr` | `gazedropd` 三 LaunchAgent，`127.0.0.1:9499`（web/API）、`:24997`（peer relay）、`:24998`（宿主 adb forward）；设备侧端口映射（设备 9498/9499 ↔ 主机 24997/24998）见 `docs/handoff/GAPS_own-apps.md:227,419` | 兄弟仓 `gazedrop-xr/`；PR `Boulea7/gazedrop-xr#1` head `2693df6` |
| 2 | HoloVoice XR | `dev.holovoice.xr`（debug 轨道为 `dev.holovoice.xr.debug`） | Mac daemon `:9488` + Python worker `:9489/:9490`；离线翻译 `:8080`（loopback） | 兄弟仓 `holovoice-xr/`；PR `Boulea7/holovoice-xr#1` 事实核查时 live head 为 `4b3400c`（即表 3 设备包 `32792432…` 对应 HEAD；成稿台账 `docs/handoff/GAPS_games-clones.md:381` 所记 `eea776e` 是其父提交、03:47 推送前的旧 head，2026-12-04 以 `gh api` 复核） |
| 3 | NetSight MR | `dev.netsight.mr` | `netdeck-bridge` `:9477` | 兄弟仓 `netsight-mr/`；PR `Boulea7/netsight-mr#1`（面板线 head `c0b3339`/装机构建 `4130f06`）；v0.2.0 tag `67267ef` |
| 4 | Neon Coaster / Rainline | `dev.neoncoaster.xr` | 零主机端口；APK 内 loopback 静态服务 `127.0.0.1:18477` | 兄弟仓 `neon-coaster-xr/`；PR `Boulea7/neon-coaster-xr#1` head `a82d811` |
| 5 | OpenLark Spatial | `com.nwverse.openlark.spacepro` | 本机 OpenLark 服务 `:3333/:8081`（运行实例禁碰 data/PG） | `nwverse/open-lark` PR #4304 head `483a1ea5a`；验收脚本 `open-lark/scripts/spacepro-provision-local.sh` |
| 6 | Persona Spatial | `com.example.persona.spacepro`（占位 applicationId） | Persona Hub `:18660/:18662` + Postgres（Docker） | `nwverse/persona` PR #21972 head `e8c195298`（Draft、CONFLICTING） |
| 7 | Buffin Spatial | `dev.buffin.spatial`（QA 共存轨道 `dev.buffin.spatial.qa32`） | Buffin daemon `127.0.0.1:19514`（现网 protocol 7，commit `93ec8932`） | `buffin-ai/buffin` PR #569 成稿台账 head `73dc4750`（protocol 32 硬校验，`docs/handoff/MASTER_BACKLOG.md:15`）；事实核查 `gh api` 复核现 head 为 `4dad1a83`（即 `docs/handoff/BUFFIN_PROTOCOL_DUAL_TRACK.md:26` 台账 p32 标准包 `e342cafedc4a…` 的源码提交） |

> 另有 Claude 泳道在途新应用 **WordSpace**（`io.github.boulea7.wordspace`，兄弟仓 `wordspace-xr/`，已有 debug APK）、**Meme Museum 黄团修复师**（兄弟仓 `meme-museum-xr/`，当前仅 Web M1、无 APK）、**TraceSpace 空间描图台**（规格 `docs/clones/tracespace-SPEC.md`，新仓尚未创建），以及 kit `examples/` 下 14 个示例（6 个旗舰示例已有 APK）。它们的验收安排见第 7 节；本规范的流水线对任何 APK 同样适用。

### 1.2 工具现状：哪些命令现在就能用，哪些是待合入 PR

| 能力 | 现状（2026-12-04） | 出处 |
|---|---|---|
| 空间截图 `spacepro xr capture-shot --spatial` | 已可用；优先 `pico-cli capture screenshot --spatial`，失败回退 `adb exec-out screencap -p`；默认 `1920x1080` | `internal/xr/inspect_capture.go:249-352`；README 用法示例与命令表 `README.md:92,144` |
| 头显录屏 `spacepro xr capture-video --duration N --out x.mp4` | 已可用；经 HTTP-FLV `:13342` 用 ffmpeg 录制，`--duration` 限 1–300 秒 | `internal/xr/inspect_capture.go:397-419` |
| 30 分钟 soak `spacepro xr soak-test --package <pkg>` | 已可用；默认 `--duration 1800 --interval 30`，轮询 PID 存活/重启、`dumpsys meminfo` PSS 趋势、logcat FATAL/ANR，输出 `passed/pid_stable/pss_growth_pct` | `internal/xr/inspect_capture.go:619-753` |
| APK 哈希对账 `spacepro system verify-apk --package <pkg> --apk <file>` | 已可用；本机与设备 base.apk 各自算 SHA-256，不一致退出码 5；签名/分拆 APK 需另验 | `internal/system/verify_apk.go:63-110`；`README.md:147` |
| 16 KB ELF 预检侧载 `spacepro offline sideload <apk>` | 已可用；安装前做 `0x4000` 对齐检查，支持 split APK | `README.md:143` |
| 只读体检 `spacepro doctor`（根命令，非 `system doctor`）、`system support-bundle`、`mac display-check [--stream-status]`、`wireless status` | 已可用 | `internal/system/doctor.go:46`（注册于 `cmd/spacepro/main.go:36`）、`internal/system/support_bundle.go:84`、`README.md:135,139,146` |
| **PR #4** `spacepro app list/info/install/launch/stop/uninstall/clear/grant/accept` | **DRAFT 待合入**（2026-12-04 `gh pr list` 实测：`Boulea7/pico-space-pro-kit#4`，分支 `claude/cli-app-lifecycle-v2`，head `6ddc3f7`）。`app accept` 已实现「APK 检查→版本对比→`install -r`→解析 LAUNCHER→`am start -W`→等待→screencap→logcat 窗口内 FATAL/ANR→JSON 报告」，59 个测试函数，真机只跑过只读 `list/info` | PR 说明 `/tmp/claude-takeover/pr_app.md:1-27`；实现 `internal/app/accept.go:271-482`（PR 分支 worktree `pico-kit-claude-app-lifecycle`）；PR URL https://github.com/Boulea7/pico-space-pro-kit/pull/4 |
| **PR #3** `spacepro device snapshot` / `device diff` | **DRAFT 待合入**（PR #3，分支 `claude/cli-device-snapshot-v2`）：14 步只读采集（三 transport、getprop、25 个关注包版本、焦点、电池/温度/存储、Wi-Fi MLO、近 7 天 ANR、Mac LaunchAgent 与回环端口），9 项健康结论，默认脱敏，`--out/--markdown-out` 写 0600 报告 | https://github.com/Boulea7/pico-space-pro-kit/pull/3 ；说明 `/tmp/claude-takeover/pr_devsnap.md:1-24` |
| **PR #2** `spacepro mcp install` | **DRAFT 待合入**（PR #2，分支 `claude/cli-mcp-install-v2`）：注册 claude-code/codex/cursor/antigravity 等目标，备份+幂等+dry-run；与设备验收无直接关系，但验收证据可经 MCP 只读工具消费 | https://github.com/Boulea7/pico-space-pro-kit/pull/2 |
| `scripts/device-smoke.sh`（T18 门禁脚本） | **尚不存在**（2026-12-04 对两个 kit 检出 `ls` 均无此文件）；本文件第 3 节即其规格蓝本 | `docs/handoff/MASTER_BACKLOG.md:24`（T18） |

> 命令约定：下文所有 `spacepro` 命令默认使用已构建的 `bin/spacepro`（或 PATH 中的 v0.3.0+）；用到 PR #4 的 `app` 命令时，先在 PR #4 worktree `make build` 并以 `SPACEPRO_BIN` 指向该二进制，或等 PR 合入后随主树更新。所有命令加 `--json` 获取 Envelope；写命令先 `--dry-run`。

---

## 2. 验收流水线总览（八步门禁）

每个应用、每个构建版本跑一次完整流水线，产物全部落入 `docs/device-evidence/<app-slug>/<YYYYMMDD-HHMM>-<lane>/`（目录契约见第 6 节）。任一门禁 FAIL 即终止该应用并按第 5 节队列规则记录，不得「先记 PASS 后补证据」。

| 步 | 名称 | 关键动作 | 门禁（不通过即 FAIL/BLOCKED） | 主要产物 |
|---|---|---|---|---|
| 0 | 排队与基线 | 查 DEVICE_QUEUE 台账无 running；取设备只读快照；记录窗口与操作者 | 已获 booking；无其他写者；设备在线且热等级可接受 | `queue-event`、`device-snapshot.json` |
| 1 | 精确 APK 对账 | 算 SHA-256；apksigner 验签与证书摘要；16 KB ELF；aapt2 读包名/版本/LAUNCHER/权限；与冻结 RC 清单比对 | 哈希与指定 APK 逐字节一致；包名与表 1 一致；16 KB 对齐 | `apk-meta.json` |
| 2 | 安装 | 单一 transport（优先 `127.0.0.1:15555`）安装精确 APK；写 JSONL 台账；需要时授权权限 | `Success`；`system verify-apk` 本地/设备哈希一致（退出 0） | `install.jsonl` 追加行、`verify-apk.json` |
| 3 | 冷启动 | `force-stop` 后 `am start -W` 解析 LAUNCHER；回读 ResumedActivity；记录冷启动 TotalTime | 启动成功且目标 Activity  resumed；冷启动耗时留数（参考阈值 ≤3 s，`docs/handoff/GAPS_games-clones.md:259`，本机基线 **待实测**） | `launch.json`、首屏截图 |
| 4 | 核心流程 | 按第 3 节表 1 对应应用行的场景序列执行；每步截图/标记；区分自动化步骤与需佩戴者步骤 | 场景序列中 P0 步骤全部有证据；已知回归项按实际构建判定（不得用旧包证据顶替） | `flows.json`、`shots/step-*.png` |
| 5 | 截图与录屏 | 每关键态空间截图；60–120 s（或场景规定）头显视角视频；ffprobe 核验非空；contact sheet 脱敏目检 | 截图为真实空间合成（非 0 字节/桌面渲染）；视频有有效帧与时长；脱敏检查通过 | `shots/`、`clips/`、`media-check.json` |
| 6 | Soak | 单应用验收 30–300 s（流水线默认 300 s）；参赛门禁跑 1800 s（30 min）并每 5 min 一次核心交互 | PID 不重启、0 FATAL、0 ANR；PSS 无失控增长；温度/电量记录 | `soak.json`、`thermal.json` |
| 7 | 崩溃/ANR 复查 | logcat 窗口过滤 + `/data/anr` + PR#3 快照的近 7 天 ANR；Persona 三个历史 ANR 必须复验 | 本窗口内目标包 0 FATAL/0 ANR；历史 ANR 在新构建上不复现（或建 issue） | `crashes.json`、`logs/logcat-window.txt` |
| 8 | 证据归档与脱敏 | 生成 `report.json`+`report.md`；过 zero-leak；更新 `docs/device-evidence/INDEX.md`；大视频走 Release/本机 QA 树清单 | 报告字段完整；脱敏审计通过；INDEX 行可回溯 | `report.json/md`、`INDEX.md` 行 |

流水线的时间窗归因口径直接采用 PR #4 `app accept` 的实现：只统计启动时刻之后时间戳的 FATAL/ANR 块，避免 ring buffer 里的旧崩溃被算到本次运行（`internal/app/accept.go:117-181,410-465`）。

### 2.1 可直接照做的 Runbook 脚本（规格蓝本）

> 这是第 3 节流水线的脚本化蓝本，也是 T18 `scripts/device-smoke.sh` 与 T20 `app accept --scenario` 的验收口径。本任务只交付本规范文件，不创建脚本文件；执行时由队列写者在自己的工作目录落盘（建议路径 `scripts/device-accept-runbook.sh`，归 T18/T20 落地）。脚本必须 `bash -n` 通过、非 TTY 不挂起、所有写操作先 dry-run。

```bash
#!/usr/bin/env bash
# device-accept-runbook.sh — 单应用八步验收（规格蓝本，见 docs/DEVICE_ACCEPTANCE_SPEC.md）
# 用法: APP_PKG=dev.gazedrop.xr APK=/path/to/app.apk APP_SLUG=gazedrop \
#       EXPECT_SHA256=<可选> SOAK_SEC=300 ./device-accept-runbook.sh [--dry-run]
set -euo pipefail

TRANSPORT="${TRANSPORT:-127.0.0.1:15555}"   # 优先回环无线；USB 时由 booking 指定 serial
SPACEPRO="${SPACEPRO_BIN:-spacepro}"
SOAK_SEC="${SOAK_SEC:-300}"
LANE="${LANE:-claude-takeover}"
TS="$(date +%Y%m%d-%H%M)"
EVID="docs/device-evidence/${APP_SLUG:?}/$TS-$LANE"
DRY=""
[[ "${1:-}" == "--dry-run" ]] && DRY="--dry-run"

mkdir -p "$EVID"/{shots,clips,logs}
ADB=(adb -s "$TRANSPORT")

# 0. 基线（只读）。PR#3 合入后替换为: $SPACEPRO device snapshot --out "$EVID/snapshot.json" --json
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
AAPT2="$(ls "$HOME/Library/Android/sdk/build-tools/"*/aapt2 2>/dev/null | tail -1)"
"$AAPT2" dump badging "$APK" | grep -E "^package:|launchable-activity:|uses-permission:" > "$EVID/apk-badging.txt" || true
apksigner verify --print-certs "$APK" > "$EVID/apk-signer.txt" 2>&1 || true
# 16KB ELF 对齐（arm64）：任一 LOAD 段 align 为 0x4000 量级；或直接用 spacepro offline sideload 的预检
if command -v readelf >/dev/null 2>&1; then
  readelf -lW "$APK" 2>/dev/null | grep -E "LOAD" | head -5 > "$EVID/apk-elf-loads.txt" || true
fi

if [[ -n "$DRY" ]]; then
  echo "[dry-run] 将安装 $APK 到 $TRANSPORT，验收 $APP_PKG，soak ${SOAK_SEC}s，证据 $EVID"; exit 0
fi

# 2. 安装（PR#4 合入后优先: $SPACEPRO app install "$APK" --replace --grant-all --json）
"${ADB[@]}" install -r "$APK" | tee "$EVID/install.txt"
"$SPACEPRO" system verify-apk --package "$APP_PKG" --apk "$APK" --json > "$EVID/verify-apk.json"

# 3. 冷启动（PR#4: $SPACEPRO app launch "$APP_PKG" --json）
"${ADB[@]}" shell am force-stop "$APP_PKG"
COMP="$("${ADB[@]}" shell cmd package resolve-activity --brief "$APP_PKG" | tail -1)"
"${ADB[@]}" shell am start -W -n "$COMP" | tee "$EVID/launch.txt"
sleep 8
"${ADB[@]}" shell dumpsys activity activities | grep -E "ResumedActivity|mResumedActivity" | head -3 > "$EVID/resumed.txt"

# 4-5. 核心流程由第 3 节表 1 对应行的场景序列驱动；每步截图示例：
#   $SPACEPRO xr capture-shot --spatial --size 1920x1080 --out "$EVID/shots/step-01.png" --json
"$SPACEPRO" xr capture-shot --spatial --size 1920x1080 --out "$EVID/shots/00-cold.png" --json > "$EVID/shot-00.json" || \
  "${ADB[@]}" exec-out screencap -p > "$EVID/shots/00-cold.png"

# 5b. 录屏（单次 ≤300s；长片分段或用头显原生录屏）
"$SPACEPRO" xr capture-video --duration "${VIDEO_SEC:-60}" --out "$EVID/clips/main.mp4" --json > "$EVID/video.json" || true
ffprobe -v error -show_entries format=duration,size:stream=width,height,nb_frames \
  -of json "$EVID/clips/main.mp4" > "$EVID/media-check.json" 2>/dev/null || true

# 6. Soak（30–300s 验收档；参赛 30min 用 SOAK_SEC=1800 INTERVAL=30）
"$SPACEPRO" xr soak-test --package "$APP_PKG" --duration "$SOAK_SEC" --interval "${INTERVAL:-30}" \
  --json > "$EVID/soak.json"
"${ADB[@]}" shell dumpsys battery > "$EVID/thermal-after.txt"

# 7. 崩溃/ANR 窗口复查
"${ADB[@]}" logcat -d -v threadtime > "$EVID/logs/logcat-window.txt"
grep -E "FATAL EXCEPTION|ANR in $APP_PKG" "$EVID/logs/logcat-window.txt" > "$EVID/crashes.txt" || true
"${ADB[@]}" shell 'ls -lt /data/anr/ 2>/dev/null | head -10' > "$EVID/anr-list.txt" || true

# 8. 报告由报告生成步骤汇总 report.json/report.md（schema 见第 6 节），随后：
#   bash scripts/zero-leak-audit.sh
#   人工 contact sheet 脱敏目检后，把 INDEX 行追加到 docs/device-evidence/INDEX.md
```

脚本纪律：`ADB` 一律带 `-s "$TRANSPORT"`，杜绝多 transport 下 `Multiple online ADB devices`（`docs/handoff/CLI_PROPOSALS.md:671` F3）；**严禁对 USB serial 执行 `adb reverse`**，无线隧道只走 `127.0.0.1:15555` 回环或 `ssh -R`（`docs/AGENT_ONBOARDING_PLAYBOOK.md:191`；`docs/handoff/AGENT_LESSONS.md:139`）。

---

## 3. 表 1 七款应用验收场景（主表）

> 「设备基线」列为 2026-12-04 核查时点的装机事实，验收时必须以第 1 步哈希重新对账；若装的是更新构建，报告记录新 SHA 与来源 commit。各应用的分步核心场景见本表对应行（①–⑧序列），窗口内的时间安排与用户配合点见第 4 节。

| # | 应用 / 包名 | 设备基线（版本 / SHA 前缀 / 状态） | 必须跑通的核心验收场景 | 建议 soak | 关键证据与通过线 | 主要已知缺口（来源） |
|---|---|---|---|---|---|---|
| 1 | **GazeDrop XR** `dev.gazedrop.xr` | 0.1.0(vc1)；03:47 静默装入 PR head 包 `2d00b4a1…`（= PR `2693df6` debug），核查时进程从未启动、`deviceUIStarted=false`（`docs/handoff/GAPS_own-apps.md:227`；评审佐证 `docs/handoff/reviews/gazedrop-1.md:76`） | ①Mac 伴侣在线（`:9499` health）→ ②头显冷启 → ③NSD 发现 Mac 目标 ≤5 s → ④凝视 dwell 选目标（录环/高亮/取消）→ ⑤四符号配对核对 → ⑥双向传含中文/空格/Emoji 文件名且 ≥10 MB 文件 + 1 个 Agent 上下文摘录 → ⑦SHA-256 一致、十态回执、落盘 `Download/GazeDrop` → ⑧先拒绝一次验证持久化 | 场景内 300 s 传输循环；参赛 RC 另跑 1800 s | 60–90 s 录屏 + 每步截图 + 传输 JSON（双方 SHA/字节/回执态）；历史基线：41,556 B 中文文件双向 SHA 一致、20 次转发（`GAPS_own-apps.md:227`） | 最新组合从未前台验收；5–10 min 窗口曾被用户推迟（「我还在用，保留三屏」，`GAPS_own-apps.md:227`）；PR 删了胶囊接收/Agent chips 与相机扫描链（OA-03，`GAPS_own-apps.md:74-85`）；全 debug 签名（OA-04） |
| 2 | **HoloVoice XR** `dev.holovoice.xr`（debug 轨 `.debug`） | 装机 `32792432…`= HEAD `4b3400c`（03:47 装入后未启动）；RECORD_AUDIO/CAMERA/EYE/HAND/SPATIAL 已 granted；5 个离线模型已在应用数据目录（`docs/handoff/GAPS_own-apps.md:253`） | ①冷启并读到 5 模型就绪 → ②（可选）飞行模式验证离线 → ③2–3 人中英交替、不同方位对话 3–5 min → ④出分说话人标签字幕并锚到说话人（当前 Full Stage 锚定未接线，预期可能 FAIL，如实记录）→ ⑤中↔英双语翻译（HY-MT loopback 在跑）→ ⑥声纹注册（正确参数 `captions enroll --duration-ms 3000`，`--duration` 不存在，`GAPS_own-apps.md:280`）→ ⑦导出 SRT/MD | 1800 s 真实对话 soak（队列堆积/麦克风释放/内存） | 30–90 s 多人样片（含 ME/A/B 标签与双语）+ `soak.json` + 分说话人 WER/轮次正确率（目标 ≥90%、延迟 P50/P95，T37）+ mic 路由日志 | 核心锚定渲染未闭合、生产库 speakers=0 零真实写入、唯一 showcase 是空占位片（OA-15，`GAPS_own-apps.md:250-261`）；麦克风被 PICO 互联抢占/回声待复现（OA-18）；文档延迟口径失真（OA-16） |
| 3 | **NetSight MR** `dev.netsight.mr` | 设备 `0.2.0(vc2)`；03:47 静默升级为 PR 面板-only 包 `93901fbc…`（= PR 分支 `4130f06`），未前台测试；该包 Manifest 仅 INTERNET+NETWORK_STATE（`docs/handoff/GAPS_own-apps.md:64`） | **先确认构建形态**：当前面板包只验 ComputerPanel；完整招牌流程须等 OA-02 入口修复 RC：①首启五步向导（含视线校准）→ ②LAN 雷达出真实设备（历史证据有 Q990H/Chromecast/AirPlay）→ ③凝视 dwell 环（代码默认 420 ms，与宣传 2.0 s 口径必须二选一）→ ④视频窗出真实源 ≥30 fps（当前 MJPEG 封顶 15 fps、bridge snapshot 503）→ ⑤Hold-to-Breach 1.5 s 控制 → ⑥（有环境时）HA/米家/Matter 配对控制回读 → ⑦`gazedrop://beam` 移交 | 导航/雷达场景 300 s；RC 参赛 1800 s | 分步录屏（向导→雷达→锁定→出画→控制）+ 协议×源×帧率矩阵行 + logcat ExoPlayer 帧统计 | PR#1 主线入口回归（OA-02 P0）；三类视频源零真机出画（OA-07）；智能家居零配对（OA-08）；向导不可达（OA-09）；物体扫描缺失（OA-10） |
| 4 | **Neon Coaster / Rainline** `dev.neoncoaster.xr` | `0.1.0(vc1)`；最新三路线包 `9a0dff6e…`（03:46 哈希装机、无启动记录）；最新改名 head `a82d811` 候选未佩戴验收（`docs/handoff/GAPS_own-apps.md:361`；`docs/handoff/GAPS_games-clones.md:108`） | ①冷启进主菜单（默认中文）→ ②三路线各跑 ≥3 min：雨线城 1162 m / Arcane 1066 m / Tidepost 598 m → ③双目 72/90 Hz 帧时间采样（`dumpsys gfxinfo`/FrameMetrics）→ ④手柄扳机/震动/暂停舒适遮挡 → ⑤结算页与排行榜（当前 `getLeaderboard` UI 零引用，T49 未接线 → 记录缺口）→ ⑥沉浸 VR 会话进入（修 PICO Browser 经 loopback `:18477` 拉 dist；历史 `sessionEntered:false`） | 每路线 ≥3 min；参赛 1800 s 三路线循环无崩溃 | 2560×1440 双目录屏 + p50/p95 帧时间/GPU/温度 + 手柄震动回执 + SSQ 晕动表（≤3 测试者，T50） | 无真机帧率/soak（DW-9）；结算/排行榜 UI 未接线；IP 扫净未完成（T47，内部 id 与公开描述仍含旧商标）；缺 adaptive icon |
| 5 | **OpenLark Spatial** `com.nwverse.openlark.spacepro` | `0.1.0(vc1)`；设备 03:47 已装最终 head 包 `f77b4b20…`（与 QA 副本逐字节一致；只读 `pm path`+拉取哈希复核，`docs/handoff/OPENLARK_PARITY_MATRIX.md:25,481`）；上一硬件确认包 `2b935378…` 仅有 12-03 一次手动鉴权验收（同文件:188） | **特殊授权 E2E（T06）**：用户在场授权后用 `open-lark/scripts/spacepro-provision-local.sh --cookie-stdin` 注入真实 Owner 会话（凭据只走 stdin/FD，不入参数/日志/history/报告）→ 冷启 WebView 工作台 → 消息/群聊/搜索/文档/日历 5 条只读真实链路 → 重启后会话仍在 → 脱敏录屏 | 链路走查 30–45 min 窗；不要求 30 min soak（另排 T57） | `docs/device-evidence/openlark-real-auth/`：JSON 回执（哈希/时间戳/链路状态）+ 脱敏录屏；验证凭据未落日志/仓库（T06 验收标准，`MASTER_BACKLOG.md:12`） | 真实鉴权可重复门禁未闭环（头号断点）；PR #4304 CI 红多为主线存量；`:3333` 运行服务 PID 属 Codex 线，禁重启/碰 data/PG |
| 6 | **Persona Spatial** `com.example.persona.spacepro` | V1.0.0(vc1) DEBUGGABLE；机上为旧冻结包 `fe221a8a…`（PR #21972 的 887 条目 Web 整包，`docs/handoff/MASTER_BACKLOG.md:16,86`；03:47 又有重装记录 `docs/handoff/AGENT_KILLER_LOOP_AUDIT.md:27`）；`/data/anr` 有三个本包 LaunchActivity 输入超时 ANR（12-03 13:15:48/13:33:06/13:34:29；三 ANR 事实见 `docs/handoff/GAPS_own-apps.md:111`，精确时间戳见 `/tmp/claude-takeover/understand/DIGEST_repos.md:336`） | ①先记录当前包轨道与哈希（不覆盖其他轨道）→ ②装 PR #21972 最新 head（先 rebase 解 CONFLICTING，T11）→ ③选工程 → ④三 runtime（Claude Code/Codex/Antigravity）各建会话 ≥1 次（Antigravity 未实测）→ ⑤真实流→测试指令→回执 → ⑥复验三个历史 ANR | 每 runtime 会话 + 30 min 稳定性（T57 Persona ANR 复验） | 2560×1440 录屏 + 关键帧 + 脱敏 JSON 入 `docs/device-evidence/persona-killer-loop/`（T10，`MASTER_BACKLOG.md:16`） | PR CONFLICTING/无 CI；三 ANR 未在新包复验；包名仍是 `com.example` 占位、全 debug；PR 截图多为桌面渲染 |
| 7 | **Buffin Spatial** `dev.buffin.spatial`（+ `dev.buffin.spatial.qa32`） | 标准轨 0.1.0，04:02 实测 `lastUpdateTime=03:57:08`（`docs/handoff/AGENT_KILLER_LOOP_AUDIT.md:437`）；轨道哈希台账：p32 标准 `e342cafedc4a…`、p7 标准 `1cdb849cebfa…`/回滚包 `655dc3be6ae9…`、QA32 共存轨 `397e57dbb38a…`（`docs/handoff/BUFFIN_PROTOCOL_DUAL_TRACK.md:498-503`）；Mac daemon 为 protocol 7（`MASTER_BACKLOG.md:18` T12） | ①先按 T12 双轨矩阵选定匹配组合（p7 头显包 × 现网 p7 daemon，或升级 daemon 后 p32）→ ②`buffin/scripts/spacepro-auto-pair.mjs --serial 127.0.0.1:15555` 零点击配对（debug 包 run-as；release 需手工路径）→ ③配对/收发/历史/独立终端窗口/接管 → ④与 Persona 同批完成三 runtime 建会话链路 | 配对后 300 s 终端会话；30 min soak 查 ANR/内存（审计时 PSS 227 MB/RSS 510 MB，`DIGEST_repos.md:237`） | 配对回执 JSON + 终端窗口录屏 + mismatch 协商卡片截图（两种 mismatch 各一次，`BUFFIN_PROTOCOL_DUAL_TRACK.md:454`） | protocol 7/32 双轨未收敛，直装 PR APK 即 mismatch；release 无 NSD/相机、2 KB QR 不可扫；Android 不进 CI |

### 3.1 窗口批次的建议顺序

30–45 min 授权窗口内的批次顺序沿用 M11 既定优先级（`docs/handoff/GAPS_games-clones.md:284`），并按当时构建就绪情况裁剪：

**Persona#21972 最新头（先 rebase）→ OpenLark#4304 最终头（需用户在场鉴权）→ Buffin#569 p32/qa32（先定协议轨）→ HoloVoice 改版 → NetSight 入口 RC → GazeDrop 2693df6/RC → Neon a82d811/RC**。

每个应用尽量 USB 与无线（`127.0.0.1:15555`）各留至少一个完整场景记录；时间不足时优先保证「精确哈希安装 + 冷启动 + 一个核心流程 + 截图 + 崩溃检查」的最小证据，30 min soak 集中在窗口内后台跑或另约长窗。热等级 ≥3 或电池温度偏高时停止交互队列、只跑后台 instrumentation（真实热约束：02:51 因热等级 2–3、电池 39–40 °C 停队列；03:54 电池 37 °C 而 CPU 98.9 °C，`GAPS_games-clones.md:277`）。

---

## 4. 两类用户时间窗 SOP

### 4.1 5–10 分钟快窗（单应用冒烟 / 单点复验）

适用：一个已就绪 APK 的哈希安装、冷启动、1–2 个核心步骤、截图与短录屏、60–300 s 短 soak、崩溃复查；或 PR#3 只读快照 + 一次前台确认。**不包含 30 min 参赛 soak，也不安排需要多人语音/尺量/手柄配对的场景。**

| 时间 | 执行者 | 动作 | 产出/核对 |
|---|---|---|---|
| T-10 min | 预约发起方 | 按 5.3 模板发 booking；写明应用、APK 路径与期望 SHA、是否需要用户佩戴 | 台账 `requested` |
| T-5 min | 队列写者（Codex 或授权会话） | 查台账无 running；`adb devices -l` 核对三 transport 身份；`spacepro device snapshot --dry-run` 或只读基线；`bash -n` 脚本；确认证据目录可写、磁盘充足 | 基线快照 |
| 0:00–1:30 | 写者 | 第 0–1 步：快照 + SHA/签名/16KB/badging 对账；不匹配立即中止并报 `HASH_MISMATCH` | `apk-meta.json` |
| 1:30–3:30 | 写者 | 第 2–3 步：经 `127.0.0.1:15555` 安装、`verify-apk`、force-stop+冷启动、回读 ResumedActivity | `install.txt`、`launch.txt`、`resumed.txt` |
| 3:30–6:00 | 写者 + 用户（如需佩戴） | 第 4 步：执行场景卡 P0 的 1–2 个步骤（如 GazeDrop 发现+凝视选目标；NetSight 向导首屏；WordSpace 第一张卡评级）；每步 `capture-shot` | `shots/` |
| 6:00–8:00 | 写者 | 第 5–6 步：30–60 s 视频（或 2–3 张关键态截图）；启动 `soak-test --duration 120/300`（与收尾并行） | `clips/`、`soak.json` |
| 8:00–10:00 | 写者 | 第 7–8 步：logcat/ANR 复查、报告 JSON 初稿、脱敏自查；若窗口结束 soak 未完成，转为后台任务并在台账登记 job，结果回补同一证据目录 | `report.json`、台账 `done` 或 `running-job` |
| 窗口后 5 min | 写者 + 用户 | 按第 4.4 节恢复三屏；用户目视确认 | 恢复核对表 |

快窗纪律：到点即收尾，不临时追加第二个应用；需要用户佩戴的步骤提前说明，用户可只戴 2–3 分钟。历史教训：Codex 的 5 分钟 GazeDrop 窗口曾被用户以「我还在用，保留三屏」推迟（`docs/handoff/GAPS_own-apps.md:227`）——预约时必须给出「前台切换会打断三屏」的明确预期，或改为只做安装+快照的后台段。

### 4.2 30–45 分钟标准窗（批次验收 / 单旗舰完整场景 + 长 soak）

适用：M11 批次顺序中 2–4 个应用的完整 accept；或单个旗舰应用（GazeDrop 双向传输、HoloVoice 多人对话、NetSight 向导+视频源、Neon 三路线）的完整核心流程；可在窗内并行跑一次 1800 s（30 min）soak（soak 为只读轮询，不占写者交互）。

| 时段 | 内容 | 说明 |
|---|---|---|
| 0–5 min | 队列确认、设备快照、热/电基线、APK 哈希清单批量对账、Mac 伴侣健康检查（loopback health 端点）、录屏链路预检（`:13342` FLV 或原生录屏） | 任一门禁不过则缩窗为只读巡检并改约 |
| 5–15 min | 应用 A（按 3.1 顺序首位）：安装→冷启→场景卡前半（主菜单/引导/核心入口）→四屏高清组截图（主菜单/核心玩法/设置/结果页，≥2560×1440 或原生捕获，M11 媒体标准 `GAPS_games-clones.md:282`） | 每步留截图与时间戳 |
| 15–25 min | 应用 A 核心闭环 + 60–120 s 真实交互视频；启动该包 `soak-test --duration 1800 --interval 30`（后台） | 视频须是头显视角真实交互，非桌面录制（`GAPS_games-clones.md:282`） |
| 25–35 min | 应用 B/C 的最小完整验收（安装+冷启+一个 P0 流程+截图+崩溃检查）；或应用 A 的佩戴者深度场景（HoloVoice 多人/Neon SSQ/GazeDrop 双向） | 需要用户佩戴/说话/手柄的环节集中在此时段 |
| 35–42 min | 回收 soak 中段/结束样本；逐包 logcat/ANR 复查；ffprobe 核验视频；contact sheet 脱敏目检；写各包 `report.json/md` | 30 min soak 若在窗内启动，结束时刻可能超出窗口——允许 job 跨窗，结果回补 |
| 42–45 min | 队列台账收尾、证据目录落位、INDEX 追加；向用户口头汇报 PASS/FAIL/BLOCKED；启动第 4.4 节三屏恢复 | 不把未完成项记为 PASS |

需要用户全程参与的场景：HoloVoice 需 2–3 名真人中英对话（T37）、Neon 需 ≤3 测试者戴头显做 SSQ 与 90 fps 体验（T50）、OpenLark 需用户本人在场授权 Cookie、手柄/追踪器 Day-1 验收需硬件到货与配对（T28，`MASTER_BACKLOG.md:34`）。这类窗口应在 booking 中注明 `needs_wear=true`、`needs_people=true`，并优先与同主题任务合并排窗（OA-05 路线建议累计 2–3 h 的 1–2 个大窗，`GAPS_own-apps.md:492`）。

### 4.3 预约请求模板（发给用户，可直接复制）

```text
【设备窗口预约 · DEVICE_QUEUE booking】
任务：<T/OA/W 编号与一句话目标，如 T20 流水线首跑 / OA-13 GazeDrop 最新包双向验收>
应用与包：<名称> <package>；APK：<仓内/QA 树相对路径>；期望 SHA-256 前缀：<12 位>
窗口类型：5–10 分钟快窗 / 30–45 分钟标准窗；建议时间：<起止>
需要你做的：<仅授权 / 佩戴 2–3 分钟 / 全程佩戴并操作 / 提供真人语音或手柄>
会对设备做的写操作：安装指定 APK（原位替换，保留数据或全新安装已注明）、冷启动<包>、
录屏与截图、运行 soak；不会做：不改网络/代理/VPN、不停 PICO 互联与 ps_server、
不切坞输入档、不提交任何账号/表单、不读凭据文件。
对三屏的影响：验收期间头显前台会切到被测应用，你的三屏办公会被打断；
结束后我按 DEVICE_ACCEPTANCE_SPEC §4.4 把三块 PICO 虚拟屏恢复到窗口前档位并请你目视确认。
回滚：若新包异常，用 <QA rollback 目录中的旧包名/SHA 前缀> 回滚（签名不一致需卸载重装时会先再问你一次）。
```

### 4.4 窗口结束后的三屏恢复 SOP（必做）

用户的日常形态是在头显里摆放三个独立 Mac 桌面（三屏）。2026-12-04 现场基线有两种接线档（`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md:3,14-32`；`docs/DOCK_AND_DISPLAY_GUIDE.md:159-167`）：

- **USB-C 档（M7，稳定态）**：Mac 雷雳 5 C 线接坞数据侧，macOS 枚举三块 `PICO Streaming Display`，均 3840×2160 @90 Hz（逻辑 1920×1080），USB 协商 10 Gb/s。
- **HDMI 档（M6）**：Mac HDMI→坞 HDMI IN 为一块物理屏 3840×2160 @29.999 Hz（HDR），另有两块互联虚拟屏 4K90。

**恢复目标以窗口前 `spacepro mac display-check --json` 基线为准**（第 0 步必须留基线），默认恢复到用户最近稳定的 USB-C 三虚拟屏形态。

1. **停止采集与被测应用**：确认无 `screenrecord`/ffmpeg/`capture-video` 残留进程；`spacepro app stop <pkg>`（或 `adb -s 127.0.0.1:15555 shell am force-stop <pkg>`）；soak job 若仍在跑且窗口已结束，允许其跑完并回收 JSON，但不再发起新交互。
2. **头显前台切回 PICO 互联**：请用户戴上头显，在系统中回到 PICO 互联（PICO Connect）桌面入口；Agent 不停止、不重启 PICO 互联/`ps_server`（安全铁律，`docs/AGENT_ONBOARDING_PLAYBOOK.md:192`）。
3. **Mac 侧只读核对屏数与模式**：
   ```sh
   spacepro mac display-check --json          # 期望：基线屏数/像素/刷新率与窗口前一致
   spacepro mac display-check --stream-status --json
   ```
   读法见 `docs/MAC_DISPLAY_CHECK.md:5-34`：`--stream-status` 看近 30 秒各屏订阅/启停请求与编码区间；三路编码器区间重叠时报告 `three_overlapping_encoder_intervals_observed`。
4. **修复「只恢复两路」的已知问题**：现场记录过重连后只重新订阅 Display 1/2、Display 0 停止后不自动恢复（`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md:57-59`）。处理：在头显 PICO 互联界面用桌面流开关或「添加屏幕」重新申请第三路；**注意三屏是分配上限，三屏已分配时点「添加屏幕」会申请第 4 块虚拟屏，约 2 秒后创建返回 `-1`**（`docs/DOCK_AND_DISPLAY_GUIDE.md:324`）——遇到 `-1` 时先在 PICO 互联内关闭一路桌面流再重新添加，或请用户断开重连 PICO 互联会话。切换/重建需 2–4 分钟才稳定（46 s 列表空、116 s 三屏重建、235 s 稳定，`DOCK_AND_DISPLAY_GUIDE.md:230`），期间不要反复点击或拔线。具体菜单路径以当前固件为准，**待实测**并回填本规范。
5. **坞输入档与物理接线**：本验收默认不碰坞实体键；若窗口属 T30 硬件矩阵且动过输入档，请用户按坞实体键切回窗口前档位并等待重建（实体键与系统设置由用户本人操作，Agent 只只读采集，`DOCK_AND_DISPLAY_GUIDE.md:217,330`）。
6. **桌面排列与窗口**：验收中若移动过 Mac 窗口或显示器排列，由用户在「系统设置 → 显示器」恢复扩展排列；Agent 不执行任何显示设置写入。
7. **常驻服务回读**（只读）：
   ```sh
   launchctl list | grep -E 'spacepro|gazedrop|holovoice|open-lark|buffin|s60' || true
   spacepro wireless doctor          # 期望 127.0.0.1:{15555,12222,13342} 与 reverse 正常、零 UsbFfs
   spacepro mac audio-guard status   # 护麦守护（HoloVoice/麦克风场景后必查）
   ```
   用户级 LaunchAgent 清单见 `/tmp/claude-takeover/understand/DIGEST_repos.md:514`（`com.boulea7.spacepro-wireless`、`com.boulea7.s60-mic-guard`、GazeDrop 三个 agent、`com.open-lark.local` 等；T01 对 LaunchAgent/端口的对账要求见 `docs/handoff/MASTER_BACKLOG.md:7`）。
8. **三屏画面实证**：请用户在三块桌面分别打开离线三屏测试卡 `examples/display-cadence/index.html`（下载 raw file 后开三个窗口分拖三屏、各选屏幕 1/2/3，方法见 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md:72-76`），确认三块屏帧号递增、鼠标可跨屏；用户口头确认「三屏恢复」后在台账记 `restored=true`。
9. **资源收尾**：关闭本任务创建的临时浏览器标签/Ego worker（按 `--worker qa-<topic>` 名清理）、停止临时端口转发（仅清理本任务新建的）、删除 `/tmp` 临时探针（不用 `rm -rf`，按全局规则用白名单精确删除）；证据目录落盘并过脱敏。
10. **升级回滚核对**：若验收安装的新包覆盖了用户日常包，按 booking 约定用本机 QA 证据树 `rollback/` 中的旧 APK（台账记录旧哈希与回滚文件一致，`docs/handoff/GAPS_own-apps.md:471`）经同一 transport `adb install -r` 回滚并 `verify-apk` 复核；debug→正式签名切换因签名不一致必须卸载重装，须在 booking 中事先获用户同意（OA-04，`GAPS_own-apps.md:99-105`）。

恢复核对表（写入本次 `report.md` 末尾）：

| 检查项 | 命令/方式 | 期望 | 结果 |
|---|---|---|---|
| 屏数与模式 | `spacepro mac display-check --json` | 与窗口前基线一致（USB-C：3×4K90；HDMI：1×4K30+2×4K90） | 待填 |
| 三路订阅 | `spacepro mac display-check --stream-status --json` | 三路近期编码区间重叠 | 待填 |
| 头显三屏画面 | display-cadence 三窗口 | 三屏帧号均递增 | 待填 |
| 无线桥接 | `spacepro wireless doctor` | 15555/12222/13342 正常、无 UsbFfs | 待填 |
| 护麦守护 | `spacepro mac audio-guard status` | 守护在跑、默认输入未被静音 | 待填 |
| 队列与证据 | DEVICE_QUEUE 台账 + `docs/device-evidence/INDEX.md` | 本次 booking `done`、证据可回溯 | 待填 |
| 用户确认 | 佩戴目视 | 三屏与窗口前一致 | 待用户签字/回复 |

---

## 5. DEVICE_QUEUE 规则

### 5.1 单一写入者

1. **一台头显同一时刻只有一个设备写者**。当前阶段该写者为 **Codex 主会话**：它持有 kit 主检出 `pico-space-pro-kit`（PR #1 线）与五个应用仓 PR #1 的高频提交上下文，是共享代码树与设备操作的单一写入者（`docs/BOARD.md:3,77-80`；`docs/handoff/GAPS_own-apps.md:8`；`docs/handoff/GAPS_connectivity.md:36`）。
2. **Claude 泳道（本 workflow 各子代理、Haiku 扇出、ego-qa/QA worker、其他本地会话）默认对设备只读**（`docs/BOARD.md:80` 原文：「头显正被用户以三屏方式使用：Claude 的设备操作仅限只读查询；安装、启动应用、切换显示等需要与用户确认时间窗口」）。
3. Claude 泳道需要执行验收写操作时，必须先有 booking；执行方式二选一：(a) 由 Codex 写者按本规范脚本执行，Claude 负责脚本/报告模板/证据归档；(b) 由编排器在 booking 中明确授权**一个具名执行会话**（如 `qa-killer-loop-claude`、`qa-visual-claude`，命名遵循全局约定 `qa-<topic>`），该会话在窗口内成为唯一写者，窗口结束即释放。T10 已指定 worker `qa-killer-loop-claude` 经 15555 装包（`MASTER_BACKLOG.md:16`），T17 指定 `qa-visual-claude`（`MASTER_BACKLOG.md:23`）。
4. **设备锁**：访问同一设备的命令共享锁 `~/.cache/spacepro/locks/device-<device-key>.lock`（flock/Go 文件锁，契约见 `docs/handoff/CLI_PROPOSALS.md:39`；F7 痛点与方案见同文件:675）。PR #4/#3 合入后由 CLI 内置；脚本侧在拿不到锁时按退出码 5（互斥/单槽冲突，`CLI_PROPOSALS.md:33`）退出，不得排队强抢。booking 台账的 `running` 状态是跨会话的业务锁，文件锁是进程锁，两者都要。
5. 主机侧资源同理：同一应用仓/同一文件串行编辑、不同文件才可并行（`docs/handoff/AGENT_LESSONS.md:37`）；Gradle 构建共享工程锁、Ego/浏览器实例按 `--worker` 名注册（`CLI_PROPOSALS.md:39`）。设备队列不替代代码分支 owner 约定。

### 5.2 优先级顺序

| 级别 | 队列项 | 来源 | 窗口形态 | 约束 |
|---|---|---|---|---|
| P0-1 | 用户当场指令、需本人在场的真实鉴权/闭环：OpenLark 真实 Owner E2E | T06（`MASTER_BACKLOG.md:12`） | 30–45 min，`needs_user` | Cookie 只走 `--cookie-stdin`；用户本人授权 |
| P0-2 | Persona/Buffin 头显直连三 runtime 建会话端到端 | T10/T12（`MASTER_BACKLOG.md:16,18`；`BUFFIN_PROTOCOL_DUAL_TRACK.md:454`） | 30–45 min，可能需佩戴 | 先记录包轨道、不覆盖 qa32；协议轨先匹配 |
| P0-3 | 12-19 截止相关冻结 RC 的逐应用验收 + 30 min soak + 视觉证据批量 | T17/T57/T56（`MASTER_BACKLOG.md:23,63,62`；赛规截止 `GAPS_own-apps.md:7`） | 30–45 min 批次或 60–90 min 合并大窗 | 批次顺序见 §3.1；媒体标准见 §6.3 |
| P1-1 | 本规范流水线首跑：PR #4 `app accept` 对至少 1 个 APK 真机跑通并产出报告 | T20（`MASTER_BACKLOG.md:26`） | 5–10 min 快窗即可 | PR #4 目前仅假 runner 测试 + 只读真机（`pr_app.md:19`） |
| P1-2 | 各 OA 修复后复验：NetSight 入口 RC、GazeDrop 最新组合、HoloVoice 锚定、Neon RC、WordSpace 首验 | OA-02/13/15/23；WordSpace SPEC §16.3 | 按场景 10–45 min | 必须用修复后新哈希包 |
| P1-3 | 硬件/网络/真人会议窗口：手柄+Tracker Day-1、坞矩阵 B1–B14、FlClash/Tailscale、飞书/B 站 | T28/T30/T35/T33（`MASTER_BACKLOG.md:34,36,41,39`） | 30–60 min，多需用户操作硬件/账号 | 网络改动单一写入者；禁停活跃通道 |
| P2 | 9 示例视觉采集、Meme Museum WebXR 设备验证、TraceSpace 出包后首验 | T17/OA-22；`meme-museum-xr/docs/GDD.md:1064-1067`；`docs/clones/tracespace-SPEC.md:5-8` | 批量窗 | 示例可用后台 instrumentation + 前台截图组合 |
| P3 | 只读快照、版本/ANR 巡检、文档取证、CI/PR 核对 | T22/T02/T03 | 任何时间（§5.4） | 轮询 ≥30 s，不碰写操作 |

排序规则：同级别按 booking 批准时间先到先得，编排器可按 12-19 倒排调整；需要用户本人的窗口尽量合并（一次佩戴覆盖多应用）；Codex 正在进行的设备操作不抢占，新 booking 排队或降级为只读；热等级 ≥3 或用户三屏活跃时，只排后台 instrumentation/只读项（`GAPS_games-clones.md:283`）。

### 5.3 Booking 格式

队列载体建议为 **`docs/device-evidence/queue/DEVICE_QUEUE.jsonl`**（每行一个状态事件；本规范定义 schema，台账初始化与日常维护归队列 owner/Codex，或由 T62 `scripts/sync-progress-board` 生成，`MASTER_BACKLOG.md:68`；本任务只写本规范，不创建台账文件）。人类可读镜像可在 `docs/BOARD.md` 设备矩阵区维护（后续 T17/T62）。M11 也曾建议独立 `docs/DEVICE_QUEUE.md` 或 `spacepro device queue`（`GAPS_games-clones.md:278`）；在该载体落地前，以本文件 §5 为规则、JSONL 为事实源。

Booking 记录 schema（JSONL，追加不覆盖；状态变更各写一行，带同一 `booking_id`）：

```json
{
  "schema": "device-queue-booking/v1",
  "booking_id": "BQ-20261204-001",
  "event": "requested|approved|scheduled|running|done|blocked|cancelled",
  "ts": "2026-12-04T05:00:00+08:00",
  "requester": {"lane": "claude-takeover", "session": "<会话/worker 名>", "agent": "claude"},
  "writer": {"lane": "codex-main|claude-named-worker", "session": "<唯一写者会话>"},
  "task_refs": ["T20", "OA-05"],
  "app": {"slug": "gazedrop", "package": "dev.gazedrop.xr"},
  "apk": {"path": "<仓内或 QA 树相对路径>", "sha256_prefix12": "2d00b4a1....", "source_commit": "2693df6"},
  "window": {"type": "5-10min|30-45min|long-soak|read-only", "scheduled_start": "2026-12-04T05:10:00+08:00", "duration_min": 10},
  "needs_user": false, "needs_wear": false, "needs_people": false,
  "operations": ["install", "launch", "screenshot", "video", "soak-300s", "logcat"],
  "transport": "127.0.0.1:15555",
  "foreground_interrupts_three_screens": true,
  "rollback": {"old_apk": "<QA rollback 相对路径>", "old_sha256_prefix12": "....", "signature_change": false},
  "evidence_dir": "docs/device-evidence/gazedrop/20261204-0510-claude-takeover",
  "authorization": {"user_window_granted_at": "<时间或引用>", "granted_by": "user"},
  "restored_three_screens": null,
  "notes": ""
}
```

规则：

- 字段缺失或 `authorization` 为空的写操作 booking 不得进入 `running`；用户授权以当次对话/窗口明确同意为准，历史会话转述不算当次授权（OpenLark 凭据注入尤其如此，`/tmp/claude-takeover/understand/backlog.json` `privacy_and_boundary_flags` 第 4 条）。
- `scheduled_start` 超过 10 分钟未开始，写者可将其置 `cancelled` 并释放锁；证据目录与已采只读数据保留。
- 一个 booking 只覆盖一个连续窗口；窗口内多应用用 `app` 数组或多个 booking 共享同一 `window_id`。
- 任何 Agent 不得自行把自己的事件写成 `running`；`running` 只能由持锁写者在拿到设备锁后追加。

### 5.4 任何时间都允许的只读操作（白名单）

以下操作不改变设备状态、不抢前台，所有 Agent（含未预约的子代理）可随时执行，但须遵守脱敏与频率约束：

| 类别 | 命令示例 | 边界与出处 |
|---|---|---|
| 设备/transport 枚举 | `adb devices -l`；`adb -s 127.0.0.1:15555 shell getprop <prop>` | 报告中序列号只记 transport 类型；三 transport 身份核对方法见 `AGENT_LESSONS.md:137-138` |
| 包与版本 | `adb shell pm list packages [-3]`；`adb shell dumpsys package <pkg>`；PR#4 合入后 `spacepro app list/info` | 只读；`app list/info` 已在真机跑过（`pr_app.md:19`） |
| 前台/焦点 | `adb shell dumpsys activity activities \| grep ResumedActivity`；`dumpsys window` | 不发 `am start` |
| 健康/资源 | `dumpsys battery`、`dumpsys meminfo <pkg>`、`dumpsys thermalservice`、`dumpsys gfxinfo <pkg>`；`spacepro device snapshot --json`（PR#3）；`spacepro doctor`；`spacepro wireless status --wifi-only --json`；`spacepro mac display-check [--stream-status]` | PR#3 默认脱敏；`wireless status` 不输出设备/网络标识（`README.md:135`） |
| 日志/ANR | `adb logcat -d -v threadtime`（dump）；`ls -l /data/anr/` 与读取 ANR 块 | 不执行 `logcat -c`（清缓冲属写操作，仅窗口内写者可做）；ANR/日志可能含隐私，归档前脱敏 |
| 截图 | `spacepro xr capture-shot --spatial`；`adb exec-out screencap -p` | 截图含真实房间/IM/姓名水印，保存或外传前必须目检+脱敏（`AGENT_LESSONS.md:146`）；轮询截图 1–4 fps 且抢截图代理，勿常驻循环（`AGENT_LESSONS.md:205`） |
| 本机伴侣健康 | `curl -s http://127.0.0.1:<port>/health`（端口见表 1） | 仅 loopback；不读各服务 data/凭据目录 |
| 仓库与 CI 取证 | `git log/show`、`gh pr checks/view`、`gh run view`；本地 `go test`/`gradle test`/`npm test` | 构建不碰设备；Gradle 并发遵守工程锁与 `--max-workers` 经验（`CLI_PROPOSALS.md:244`） |

频率与安全约束：只读轮询间隔 ≥30 s（与 soak 口径一致），禁止 tight loop；adb 命令串行使用单一 adb server；只读 ADB 也可能因多 transport 产生歧义，命令显式带 `-s`。

**未经 booking 明确禁止的操作**：`adb install/uninstall`、`pm install`、`am start/force-stop`（改变前台/进程）、`pm grant/revoke`、`adb push`（含模型/配置）、`logcat -c`、`settings put`、任何 `adb reverse/forward` 变更（尤其对 USB serial）、`adb reboot`、切换坞输入/显示/网络、启动或停止 PICO 互联与 `ps_server`、`scrcpy`（默认音频会劫持路由，`AGENT_LESSONS.md:213`）、OBS `SetVideoSettings`、以及任何对外提交/消息/表单。深链与 `am start` 核心流程测试一律在窗口内由写者执行。

---

## 6. 证据目录、JSON 契约与脱敏规范

### 6.1 目录布局

```text
docs/device-evidence/
  INDEX.md                         # 每行一次验收：日期/应用/包/版本/SHA前缀/transport/窗口/verdict/证据路径/操作者
  queue/DEVICE_QUEUE.jsonl          # §5.3 队列台账（后续初始化）
  <app-slug>/<YYYYMMDD-HHMM>-<lane>/
    report.json                    # 机器可读报告（schema 见 6.2）
    report.md                      # 人类可读报告（含恢复核对表）
    apk-meta.json                  # SHA-256/版本/签名者/16KB/badging
    apk-badging.txt  apk-signer.txt  apk-elf-loads.txt
    install.txt  verify-apk.json  launch.txt  resumed.txt
    device-transports.txt  snapshot.json
    thermal-before.txt  thermal-after.txt
    flows.json                     # 场景卡逐步结果
    shots/step-01-*.png ...
    clips/main.mp4  media-check.json
    soak.json
    crashes.txt  anr-list.txt
    logs/logcat-window.txt
    redaction-check.txt            # zero-leak 结果 + contact sheet 目检记录
```

大视频（通常 >20 MB）不进 git：上传对应应用 GitHub Release 或保留在本机 QA 证据树（`~/Downloads/PICO-XR-QA-2026-12-0{3,4}/`，权限 600/700、含未脱敏素材，不入库），`report.json` 中记录视频的 Release URL 或本机清单路径与 SHA-256（OA-05 方案 4，`GAPS_own-apps.md:117`；M11 媒体落点策略 `GAPS_games-clones.md:282`：Boulea7 仓入 `docs/media`+Release；nwverse/persona 按其仓库规则只贴 PR 附件）。

### 6.2 `report.json` 最小 schema

```json
{
  "spec_version": "device-acceptance/v1",
  "booking_id": "BQ-20261204-001",
  "generated_at": "2026-12-04T05:20:00+08:00",
  "operator_lane": "codex-main|claude-<worker>",
  "device": {"model_code": "B3110", "os": "PICO OS 6.3", "android": "16",
             "transport": "loopback-15555|usb|lan-5555", "serial_recorded": false},
  "apk": {"path": "...", "package": "dev.gazedrop.xr", "version_name": "0.1.0",
          "version_code": 1, "sha256": "<64hex>", "signer_cert_sha256": "<...>",
          "signature_kind": "CN=Android Debug|release", "elf_16kb_aligned": true,
          "source_repo": "gazedrop-xr", "source_commit": "2693df6"},
  "launch": {"component": "dev.gazedrop.xr/.MainActivity", "cold_total_ms": 0,
             "launch_state": "COLD|WARM", "resumed_activity": "..."},
  "steps": [{"name": "apk_inspect|install|launch|wait|screenshot|logcat_scan|soak",
             "status": "ok|warn|fail|skipped", "detail": "...", "artifact": "..."}],
  "flows": [{"id": "gd-discover-pair-transfer", "name": "发现-配对-双向传输",
             "driver": "adb|deep-link|instrumented|human-wear", "status": "pass|fail|blocked",
             "evidence": ["shots/step-*.png", "clips/main.mp4"]}],
  "media": [{"path": "clips/main.mp4", "kind": "video", "bytes": 0,
             "ffprobe": {"duration_s": 60, "width": 2560, "height": 1440, "frames": 0},
             "redaction_reviewed": true}],
  "soak": {"duration_s": 300, "interval_s": 30, "passed": true, "pid_stable": true,
           "pss_start_kb": 0, "pss_end_kb": 0, "pss_growth_pct": 0.0, "samples": []},
  "crashes": [], "anrs": [],
  "thermal": {"battery_temp_c_before": 0, "battery_temp_c_after": 0, "battery_level_before": 0, "battery_level_after": 0},
  "verdict": "PASS|PASS_WITH_FOLLOWUPS|FAIL|BLOCKED_NEEDS_USER",
  "criteria": {"hash_match": true, "install_ok": true, "resumed": true,
               "zero_fatal_in_window": true, "zero_anr_in_window": true,
               "core_flows_evidence": true, "soak_passed": true, "redaction_passed": true},
  "followups": ["OA-03", "T44"],
  "redaction": {"zero_leak_audit": "pass", "contact_sheet_reviewed_by": "<lane>", "masked": ["serial", "lan-ip", "pairing-code"]},
  "restore": {"three_screens_restored": true, "display_check_ref": "...", "user_confirmed_at": null}
}
```

判定口径：`verdict=PASS` 要求 `criteria` 全 true 且无 P0 流程缺口；有非阻断缺口但证据完整为 `PASS_WITH_FOLLOWUPS`（必须列 followups 任务号）；任一硬门禁失败为 `FAIL`（附崩溃/ANR/哈希不符等）；需用户在场/硬件/凭据而无法继续为 `BLOCKED_NEEDS_USER`，不得写成 PASS。退出码对齐 CLI 契约（`docs/handoff/CLI_PROPOSALS.md:33`）：参数/契约错误 2、运行时验收失败 1（PR#4 用 `APP_ACCEPTANCE_FAILED`）、设备不可达 3、缺确认/人工动作 4、互斥/单槽或哈希对账不一致 5（`system verify-apk` 摘要不一致即退出 5，`internal/system/verify_apk.go` 命令 Long 说明）、锁定零售机操作 6。

### 6.3 媒体与脱敏标准

- 每组应用至少：主菜单/核心玩法/设置/结果页四屏高清组（≥2560×1440 或设备原生空间捕获；`capture-shot --spatial --size 1920x1080` 起步，可用 `--size 2560x1440` 待实测）；≥60–120 s 头显视角真实交互 MP4（非桌面/离屏录制）；可选 <1.8 MB 动画 WebP 预览；文件名带应用 slug、版本与日期（M11 标准，`GAPS_games-clones.md:282`；OA-06 要求参赛片 <3 min、1080p/60、与当前版本一致，`GAPS_own-apps.md:121-131`）。
- 采集路径层级（`docs/handoff/AGENT_LESSONS.md:198-222`，均为已验证经验）：空间截图优先 `pico-cli capture screenshot --spatial`（普通 screencap 曾直接失败）；`adb exec-out screencap --spatial --size 1280x720 -j` 可出 JPEG；HTTP-FLV `:13342` 路径稳定输出 3840×2160@约 30 fps/约 15 Mbps，但 compositor 对该路径固定约 30 fps，是投屏路径上限而非原生上限；屏幕录制/虚拟显示曾产出 0 字节文件，**必须 ffprobe/抽帧核验**，不得把「文件存在」当有效画面。
- 脱敏流水线：素材先过 `scripts/zero-leak-audit.sh` 五类模式（序列号 `PB3110…`、CGNAT、RFC1918、token 前缀、私钥，`scripts/zero-leak-audit.sh:49-53`）；再生成 contact sheet 由执行者逐张目检（空间截图会包含真实房间、桌面窗口、内部 IM、姓名水印，`AGENT_LESSONS.md:146`），必要时裁剪/打码；配对码、QR、设备名、Wi-Fi 名、二维码、真实 Lark 标题、家庭环境一律不入公开证据；证据 JSON 中设备只写型号代号与 transport 类型。
- 证据绑定构建哈希、日期、设备型号与命令（`AGENT_LESSONS.md:63`）；派生指标（帧率/内存/延迟）固定唯一命令与统计口径，避免同一数字在多文档漂移。

---

## 7. 泳道新应用与 kit 示例的验收安排

### 7.1 Claude 泳道在途新应用（不在表 1 七款在册矩阵内，但同一流水线适用）

| 应用 | 包名 / 状态 | 当前可验物（2026-12-04） | 验收场景要点 | 特殊门禁 | 来源 |
|---|---|---|---|---|---|
| **WordSpace 空间单词卡** | `io.github.boulea7.wordspace` vc1/v1.0；成稿时点 debug APK 33,047,669 B（2026-12-04 04:27 构建，SHA 前缀 `8d17eb82f149d668…`）；事实核查时该路径已被 04:31 新构建覆盖（33,106,836 B，SHA 前缀 `f462559be71bec7a…`，包名/LAUNCHER/权限 badging 复核不变），旧哈希对应的 04:27 产物已不在原路径、无法复算，验收第 1 步必须以当时 APK 重算哈希对账 **待实测**；LAUNCHER `io.github.boulea7.wordspace.platform.LaunchActivity`；badging 无危险权限（仅 DYNAMIC_RECEIVER）；成稿时点 7 个 JVM 测试类（Scheduler/Store/StudyEngine/DeckParser 等），事实核查时仓内已有 9 个测试类、74 个 `@Test` | 兄弟仓 `wordspace-xr/app/build/outputs/apk/debug/app-debug.apk` | 首启 3 内置词库 520 卡→今日会话→`Space/1-4` 评级 ≥40 卡（含两次 AGAIN 进错词本）→总结→开关统计窗 `wordspace_stats_board` ≥2 次核对数字同步→切 5 Tab→切语言 4 次→减透明度/大字号/减动效→导入测试 CSV 与 Anki txt→杀进程重启校验 JSON 完整 | SPEC §16.3 的 30 min soak：0 崩溃/ANR/卡死、`reviewLogs.size` 与评级数一致、原子写无半截 JSON、统计窗反复开关 ≥30 次无重复容器；对比度 ≥4.5:1；默认简中 | `wordspace-xr/docs/SPEC.md:69,1075-1099,1117-1123`；`wordspace-xr/app/build.gradle.kts:8-16` |
| **Meme Museum 黄团修复师** | 无 Android 工程；Web M1 核心已完成（圆形画廊、六幅公有领域画、三类谜题、gaze-dwell 600 ms、43 个 node:test、zh/en、CC0 音频） | 兄弟仓 `meme-museum-xr/web/`；`python3 -m http.server 8080 --bind 127.0.0.1 --directory web` 或 `npm test` | 当前设备级验收：头显 PICO Browser/WebSpatial 打开静态站，验证注视 dwell 环→捏合/点击收集黄团→进度增加→存档；桌面鼠标悬停可模拟 dwell | Android/WebXR 打包按 GDD M2（六画+谜题全参数化+证书）后才有 APK；M1 设备证据 **待实测**（WebXR 眼手 transient-pointer 在 OS 6.3 可能待 OTA，需降级控制器射线/头凝视） | `meme-museum-xr/README.md:1-11,30-46`；`meme-museum-xr/docs/GDD.md:46,87,966,992-1067`；`meme-museum-xr/docs/TECH_NOTES.md:14-17,316-334` |
| **TraceSpace 空间描图台** | 规格 v1.0 已落 `docs/clones/tracespace-SPEC.md`；计划包名 `io.github.boulea7.tracespace`、新仓 `tracespace-xr`（截至 2026-12-04 04:30 本机 Personal 目录无该仓） | 仅规格与 ranking（`docs/clones/RANKING.md`） | 出包后按 SPEC：选内置原创线稿/导入图→打印 100 mm 校准格→三点标定（skew>42% 拒绝）→透明度/大小/旋转调节→沿投影落笔→隐藏参考检查→锚点保存/恢复/失效提示 | 毫米级真机精度（中位 ≤1 mm、P95 ≤3 mm 为 OA-20 目标）需打印框+尺量+侧拍；30 min 稳定；当前全部 **待实测/未出包** | `docs/clones/tracespace-SPEC.md:1-10`（§1.1/§2）；`docs/handoff/GAPS_own-apps.md:316-330`（OA-20 tracing-table 现状） |

### 7.2 kit 旗舰示例（`examples/`，Codex 主检出只读来源）

六个旗舰示例已有 APK 且 03:49 哈希对账装机（`docs/handoff/GAPS_own-apps.md:347-350`；包表见 `/tmp/claude-takeover/understand/DIGEST_repos.md:326-330`）。设备窗口内按 OA-22 步骤逐个前台采集（`GAPS_own-apps.md:350`）：

| 示例 | 包名 / 版本基线 | 核心验收循环 | 自动化/证据钩子 |
|---|---|---|---|
| Echo Garden | `dev.spacepro.echogarden`（示例包） | 9 句 42 音通关、EG1 谱码、双存档、杀进程续档 | `EchoGardenSmoke` 输出 `ECHO_GARDEN_WEBVIEW_OK`（smoke 从未运行，待跑） |
| Orbit Courier | `dev.spacepro.orbitcourier` 1.1(vc2)（`5e46f3f`） | 三路线签收+回放+OC1 挑战码；120 Hz 引力积分 | node 19/19；匿名断网试玩签收 |
| Perspective Postcards | `dev.spacepro.postcards` | 三景深度纸雕合拢→1600×1000 PNG 导出→回读 | `PostcardSmokeRunner`（androidTest 未装，待跑） |
| Parallax Studio（stereo-viewer） | `dev.spacepro.stereoviewer` 0.2.1(vc3)（`35c4718`）；已装 0.3.0 SHA `f1b457fb…` 三方一致 | 内置三片+自选照片/真实 SBS 片；左右异字样校准眼别融合；手柄拖条；30 min 播放 | 真机 instrumentation 9 项过、22.75 fps（`GAPS_own-apps.md:464`）；佩戴融合待验（OA-19） |
| Tracing Table | `dev.spacepro.tracing` 0.1.1(vc2) | 三点标定+调节（现版本无描线业务，TraceSpace 将产品化） | 14 JVM 测试；`calibration/ginkgo.svg` |
| Spatial Measure | `dev.spacepro.measure`（+`.test`） | 平面射线测距 0.5/1 m；未来深度模式与套件 | GeometryTest 14+MeasurementTest 4；真机 runner 907 ms |
| Controller Tracker Harness | `dev.spacepro.trackerharness` 1.0.0 | 手柄/追踪器 6DoF/按键/摇杆/触觉 75–450 Hz、24 关节校准 | 5695 行五面板；**物理手柄/追踪器未到货配对，Day-1 全流程待实测（T28）** |

其余 7 个技术 sample（spatial-compose-kotlin、webspatial-react、display-cadence、openxr-native、unity-spatial、webxr-webspatial、spatialml-litert）按 OA-22 第 3 条处置：能跑的采引导循环证据，薄 sample 明确降级定位（诊断卡/探针/骨架），不与七款产品混排验收。

---

## 8. 与既有文档/任务的衔接

- 本规范是 **T20（PR #4 `spacepro app accept`）的验收操作层**：CLI 负责可重复编排与 JSON 报告，本文件负责场景库、窗口 SOP、队列与证据契约；PR #4 合入并对 1 个 APK 真机跑通后，§2.1 脚本中手工 adb 段替换为 `spacepro app accept … --json`，并把 `--scenario` 场景 JSON 化（M11 补做方案 1，`GAPS_games-clones.md:280`）。
- **T22（PR #3 `device snapshot`）** 提供第 0 步与第 7 步的只读基线/ANR 巡检；**T21（PR #2 `mcp install`）** 让验收报告可经 MCP 只读工具被任意 Agent 消费，但不改变设备写权限边界。
- 证据归档目录 `docs/device-evidence/` 是 T17/T06/T10/T57 共同的落点；本文件定义其契约，各任务的专项子目录（如 `openlark-real-auth/`、`persona-killer-loop/`）在对应窗口创建。
- 三屏恢复与坞/显示操作的事实来源是 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/DOCK_AND_DISPLAY_GUIDE.md`、`docs/MAC_DISPLAY_CHECK.md`；网络/隧道/投屏护栏见 `docs/AGENT_ONBOARDING_PLAYBOOK.md` §7 与 `docs/WIRELESS_AND_NETWORKING.md`；设备坑与采集路径见 `docs/PITFALLS_AND_HARDWARE_BUGS.md` 与 `docs/handoff/AGENT_LESSONS.md`。
- 本文件自身提交前必须通过 `bash scripts/zero-leak-audit.sh`；若 autosync 每 5 分钟落库机制先于人工提交，也以该审计通过为前提（`docs/handoff/GAPS_own-apps.md:472`）。

---

## 9. 待实测清单（本规范成稿时未闭环项）

1. PR #4 `spacepro app accept` 在真实头显对至少 1 个 APK 跑通完整八步（当前仅 fake runner 测试与只读 `app list/info` 真机，`/tmp/claude-takeover/pr_app.md:19`）。
2. 同一精确 APK 在 USB / `127.0.0.1:15555` 回环 / 局域网 `:5555` 三 transport 下的安装、启动、录屏对照（帧计数/码率/中断），OA-05 缺口 5（`GAPS_own-apps.md:118`）。
3. 冷启动 `am start -W` TotalTime 本机基线（参考阈值 ≤3 s，`GAPS_games-clones.md:259`）与各应用 P50。
4. 三屏恢复中「PICO 互联内重新订阅第三路」的具体菜单路径与 `-1` 后恢复操作（§4.4 第 4 步）。
5. `capture-video`（FLV `:13342`）在用户三屏 PICO Connect 活跃占用时的单槽可用性与画质；原生头显录屏在当前固件的可用性（曾产出 0 字节）。
6. 表 1 各应用修复后 RC 的精确 SHA、签名者（正式 keystore 切换时机由用户决策，OA-04）与 30 min soak 指标。
7. HoloVoice VST Camera2 人脸 landmark 对第三方可用性（OA-15/T39）；NetSight 眼动/手势权限在恢复 RC 后的实际源回读。
8. 手柄与 3 点追踪器到货后的 harness Day-1 全流程（T28，硬件未到货）。
9. WordSpace debug APK 首次真机安装与 §7.1 soak：成稿记录哈希前缀 `8d17eb82…`（04:27 包）已被 04:31 重建包 `f462559be71bec7a…` 覆盖，安装前以第 1 步哈希对账为准；Meme Museum Android/WebXR 打包与设备会话；TraceSpace 建仓出包（核查时 `~/Developer/Personal/tracespace-xr` 尚不存在）。
10. DEVICE_QUEUE JSONL 台账与 `docs/device-evidence/INDEX.md` 的首次实际写入与 Codex 侧确认（本规范只定义格式，未创建台账）。

---

## 10. 来源索引（关键证据）

**仓内规范与台账（`pico-space-pro-kit-claude`，分支 `claude/takeover-board`）**

- `docs/handoff/GAPS_own-apps.md:8`（单一写入者边界）、`:38`（全 debug 签名）、`:41`（03:46–03:49 静默升级未前台测试）、`:64`（NetSight 面板包 `93901fbc`）、`:108-119`（OA-05 流水线与窗口 SOP 缺口）、`:121-131`（OA-06 媒体标准）、`:227`（GazeDrop `2d00b4a1` 与窗口推迟）、`:253`（HoloVoice `32792432`）、`:361`（Neon `9a0dff6e`）、`:471-472`（QA 台账与 zero-leak）、`:488-494`（倒排窗口路线）
- `docs/handoff/GAPS_games-clones.md:259`（指标阈值）、`:269-286`（M11 验收流水线/队列/回滚/30–45 min 顺序）、`:277`（热约束）、`:284`（批次优先级）
- `docs/handoff/MASTER_BACKLOG.md:12`（T06 OpenLark 鉴权 E2E）、`:16`（T10 Persona/Buffin）、`:18`（T12 协议双轨）、`:23-24`（T17/T18）、`:26`（T20）、`:28`（T22）、`:34`（T28 手柄）、`:63`（T57 30 min soak）、`:65`（T59 七产品发布工程）、`:68`（T62 看板脚本）
- `docs/AGENT_ONBOARDING_PLAYBOOK.md:35`（回环 15555/13342）、`:100-110`（一键脚本六阶段与 7 应用探测）、`:152-164`（7-App 矩阵）、`:188-195`（安全铁律）
- `docs/BOARD.md:3,77-80`（泳道分工与设备只读约定）
- `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md:3,14-32,55-61,70-76`（三屏基线、两路订阅缺陷、复测卡）
- `docs/DOCK_AND_DISPLAY_GUIDE.md:159-167,215-236,324,334-345`（接线矩阵、切换等待、三屏上限、诊断命令）
- `docs/MAC_DISPLAY_CHECK.md:5-34`（display-check 与 stream-status 读法）
- `docs/handoff/AGENT_LESSONS.md:37,102,132-140,146,198-222`（串行编辑、runbook 四段、设备安全、截图脱敏、三条采集路径）
- `docs/handoff/CLI_PROPOSALS.md:33,39,671,675`（退出码契约、设备锁、多 transport 痛点）
- `docs/handoff/OPENLARK_PARITY_MATRIX.md:25,188-189,227,481`（OpenLark 包哈希与鉴权缺口）
- `docs/handoff/BUFFIN_PROTOCOL_DUAL_TRACK.md:26,454,498-503,580`（Buffin 轨道哈希与验收）
- `docs/handoff/AGENT_KILLER_LOOP_AUDIT.md:27,437`（Persona/Buffin 设备状态）
- `docs/clones/tracespace-SPEC.md:1-10`；`wordspace-xr/docs/SPEC.md:69,1075-1099`（兄弟仓，与 kit 同级目录）；`meme-museum-xr/README.md:1-11`、`meme-museum-xr/docs/GDD.md:1062-1067`
- 代码：`internal/xr/inspect_capture.go:249,397-419,619-753`；`internal/system/verify_apk.go:63-110`；`scripts/zero-leak-audit.sh:49-53`；PR #4 分支 `internal/app/accept.go:271-482`

**外部/实时来源**

- GitHub PR 状态（2026-12-04 04:20 CST `gh pr list --state all` 实测）：https://github.com/Boulea7/pico-space-pro-kit/pull/2 、/pull/3 、/pull/4 （均 DRAFT）、/pull/1 （OPEN，Codex 主检出 head `564f960`）
- 官方事实链接（三屏/坞/规格）：https://www.picoxr.com/cn/software/pico-connect ；https://www.picoxr.com/cn/products/pico-space-pro/specs ；https://www.picoxr.com/cn/products/pico-space-pro
- 本机只读命令取证：`adb devices -l`（2026-12-04 04:29 CST，三 transport；事实核查时复核 USB + `127.0.0.1:15555` + 局域网 `:5555` 三 transport 仍在线、model 均为 B3110，`getprop` 复核 OS 6.3.0/Android 16）；`shasum -a 256 wordspace-xr/app/build/outputs/apk/debug/app-debug.apk`（成稿时前缀 `8d17eb82f149d668…`；核查时该 APK 已被 04:31 构建覆盖，前缀 `f462559be71bec7a…`）；`aapt2 dump badging`（WordSpace 包名/LAUNCHER/权限，核查复核一致）。
- 事实核查复跑（2026-12-04，只读）：`gh pr list/view` 复核 kit #2/#3/#4 均 DRAFT 且 head 分别为 `6716294`/`4556015`/`6ddc3f7`、#1 OPEN head `564f960`；应用 PR 中 gazedrop#1 `2693df6`、netsight#1 `c0b3339`、neon#1 `a82d811`、open-lark#4304 `483a1ea5a`、persona#21972 `e8c195298`（Draft、mergeable=false）与表 1 一致，holovoice#1 已推进至 `4b3400c`、buffin#569 已推进至 `4dad1a83`（见表 1 修订注）；`npm test`（`meme-museum-xr`）实测 43/43 通过；`node --test test/`（Codex 检出 `examples/orbit-courier`）实测 19/19 通过；`bash scripts/zero-leak-audit.sh` 通过。

> 本规范由 Claude 泳道在 `claude/takeover-board` 分支新增，不写 Codex 主树；执行中的设备写操作一律以第 5 节队列授权为准。
