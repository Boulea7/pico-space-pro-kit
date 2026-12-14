# Bug Report Template · 缺陷报告模板（中英双语）

> 用法 / Usage: 复制本模板填写后，提交到 kit 的 GitHub Issues，或作为 PICO 官方反馈渠道（售后邮箱 / 开发者工单 / 客户端表单）的正文底稿。
> Copy this template, fill every section, then file it on the kit GitHub Issues or use it as the draft for an official PICO feedback channel.
>
> **脱敏红线 / Redaction rules（提交前逐项自检）**：
> - 设备序列号只保留前缀（如 `PB3110****`），不写完整序列号 / 订单号；完整信息只在官方工单系统按要求提供。
> - 不写非回环私网 IP（`192.168.*` / `10.*` / `172.16–31.*`）、Tailscale CGNAT 地址、内部主机名 / 群名 / 人名；地址用 `<headset-ip>`、`<serial>` 占位。
> - 不粘贴密码、Token、Cookie、私钥、配对码、Wi-Fi 名称与口令；日志先过 `./scripts/zero-leak-audit.sh`。
> - 截图 / 录屏先逐张 / 逐帧目检：真实房间、IM 标题、姓名水印、二维码、配对码必须裁剪或打码。
> - 不写本机绝对路径（如 `/Users/<name>/...`）；证据文件用相对路径或「本机验收证据包（私有）」描述。
> - 对外发送（邮件 / 工单 / 表单）前必须由用户本人预览并确认；Agent 只生成草稿，不代发。

---

## 中文模板（简体中文）

### 1. 标题（一句话说清现象与触发条件）

`[设备/CLI/示例] <现象>，<触发条件> 后必现/偶现`

示例：`[cast] 头显 FLV 投屏返回 HTTP 200 但 OBS 静帧，重建 /cast 会话后恢复`

### 2. 基本信息

| 项 | 填写 |
| --- | --- |
| 报告编号（维护者填） | `BUG-2026-___` |
| 报告日期 | `YYYY-MM-DD` |
| 报告人 / 渠道 | `<GitHub 用户名 / 官方邮箱渠道 / 工单编号>` |
| 设备型号 | `PICO Space Pro（B3110 / swan）` 或 `<其他型号>` |
| 设备序列号（脱敏） | `PB3110****` |
| PICO OS / Android | `PICO OS x.y.z / Android 16（SDK 36）` |
| 内核 / SoC | `Linux x.y.z / SM8850P`（`adb shell getprop` 只读输出） |
| 主机系统 | `macOS <版本> / Windows <版本> / Linux <发行版>` |
| 关键软件版本 | `spacepro <version/commit>`、`pico-cli <version>`、`PICO Connect <version>`、`adb <version>`、FFmpeg `<version>` |
| 相关应用 / 示例 | `<包名或 examples/ 目录，如 examples/stereo-viewer>` |
| 运输方式 | `USB / 回环 127.0.0.1:15555 / Wi-Fi <headset-ip>:5555 / 无线调试 TLS 端口` |

### 3. 现象描述

- 预期行为：`<应该发生什么>`
- 实际行为：`<实际发生什么，包括错误码 / 退出码 / 业务码，如 exit 3、业务码 -4、FLV_VIDEO_UNCONFIRMED>`
- 发生频率：`必现 / 约 N 次中 M 次 / 仅一次`
- 影响范围：`<功能不可用 / 数据风险 / 仅体验问题>`

### 4. 复现步骤（可被他人按图复现）

1. `<环境准备：连接方式、命令、前置状态>`
2. `<执行的精确命令或 UI 路径，含完整 flag>`
3. `<观察到的现象>`
4. `<尝试过的恢复动作与结果>`

```bash
# 在此粘贴可复现命令（脱敏后），例如：
spacepro doctor --json
spacepro cast flv-check --idle-url 'http://<headset-ip>:3342/test.flv?abr_pts=-800' --json
```

### 5. 证据与日志

- 命令输出：`<粘贴脱敏后的 JSON / 表格关键行；完整日志作为附件>`
- 日志片段：`<logcat / dropsys / spacepro 日志的关键行，注明时间窗>`
- 截图 / 录屏：`<文件名 + 场景 + 来源 commit/构建 SHA；媒体已脱敏>`
- 量化数据（如适用）：帧率 / 帧时间 p95 / 内存 PSS / soak 时长 / `sample-check` 指标
- 证据绑定：`<构建 SHA / APK SHA-256 前缀 / 日期 / 命令>`

### 6. 已尝试的规避与缓解

| 动作 | 结果 |
| --- | --- |
| `<如 spacepro system phantom-fix --confirm>` | `恢复 / 部分恢复 / 无效` |
| `<如重启 PICO Connect / 重建投屏会话>` | `...` |

### 7. 期望的修复与优先级

- 期望修复：`<产品行为 / 文档 / 工具守卫 / 官方反馈>`
- 优先级建议：`P0 阻断 / P1 本迭代 / P2 增量`
- 是否需要真机窗口 / 用户佩戴：`是（说明需要什么）/ 否`

### 8. 脱敏自检（提交前勾选）

- [ ] 完整序列号、订单号已移除或仅在官方工单渠道提供
- [ ] 私网 / CGNAT IP、内部主机名、群名、人名已替换
- [ ] 无 Token / 密钥 / Cookie / 配对码 / Wi-Fi 口令
- [ ] 截图录屏已目检并打码（房间、IM、姓名、二维码）
- [ ] 无本机绝对路径
- [ ] 已运行 `./scripts/zero-leak-audit.sh` 并通过（或仅余已知测试夹具告警并说明）
- [ ] 对外发送内容已经用户本人预览授权

---

## English template

### 1. Title (one line: symptom + trigger)

`[<area>] <symptom> after <trigger> (reproducible / intermittent)`

Example: `[cast] Headset FLV cast returns HTTP 200 but OBS stays on a still frame; recovered after recreating the /cast session`

### 2. Environment

| Field | Value |
| --- | --- |
| Report ID (maintainer) | `BUG-2026-___` |
| Date | `YYYY-MM-DD` |
| Reporter / channel | `<GitHub handle / official email channel / ticket id>` |
| Device model | `PICO Space Pro (B3110 / swan)` or `<other>` |
| Device serial (redacted) | `PB3110****` |
| PICO OS / Android | `PICO OS x.y.z / Android 16 (SDK 36)` |
| Kernel / SoC | `Linux x.y.z / SM8850P` (read-only `getprop`) |
| Host OS | `macOS <version> / Windows <version> / Linux <distro>` |
| Tool versions | `spacepro <version/commit>`, `pico-cli <version>`, `PICO Connect <version>`, `adb <version>`, FFmpeg `<version>` |
| App / example | `<package or examples/ path>` |
| Transport | `USB / loopback 127.0.0.1:15555 / Wi-Fi <headset-ip>:5555 / wireless-debug TLS port` |

### 3. Symptom

- Expected: `<what should happen>`
- Actual: `<what happens, including exit/business codes>`
- Frequency: `always / M of N / once`
- Impact: `<feature blocked / data risk / polish only>`

### 4. Reproduction steps

1. `<setup: transport, commands, preconditions>`
2. `<exact command or UI path with flags>`
3. `<observed result>`
4. `<recovery attempts and outcomes>`

```bash
# Paste redacted reproducible commands here, e.g.
spacepro doctor --json
spacepro cast sample-check --sample rec.flv --require-audio --json
```

### 5. Evidence and logs

- Command output: `<redacted JSON / key table rows; full logs as attachment>`
- Log excerpts: `<logcat / dumpsys / spacepro log key lines with time window>`
- Screenshots / clips: `<filename + scene + source commit/build SHA; redacted>`
- Metrics (if any): fps / frame-time p95 / PSS / soak duration / `sample-check` fields
- Evidence binding: `<build SHA / APK SHA-256 prefix / date / command>`

### 6. Workarounds tried

| Action | Result |
| --- | --- |
| `<e.g. spacepro system phantom-fix --confirm>` | `recovered / partial / no effect` |

### 7. Expected fix and priority

- Expected fix: `<product behavior / docs / tool guard / official report>`
- Suggested priority: `P0 blocker / P1 this iteration / P2 backlog`
- Real-device window or wearer needed: `yes (describe) / no`

### 8. Redaction checklist (tick before submitting)

- [ ] Full serial / order numbers removed (or provided only via the official ticket system)
- [ ] Private/CGNAT IPs, internal host/group names and personal names replaced
- [ ] No tokens / keys / cookies / pairing codes / Wi-Fi secrets
- [ ] Screenshots and clips visually reviewed and masked (room, IM, names, QR codes)
- [ ] No local absolute paths
- [ ] `./scripts/zero-leak-audit.sh` passes (or only the known test-fixture warning remains, explained)
- [ ] Any external send was previewed and explicitly approved by the user

---

## 提交渠道 / Where to file

- Kit CLI / MCP / docs / examples defects: GitHub Issues on `Boulea7/pico-space-pro-kit`（使用本模板；PR/Issue 模板由 A 区 T60 补齐后以仓库模板为准）。
- PICO 硬件 / PICO OS / PICO Connect / 官方表单缺陷：见 [`BUG_REPORTS.md`](BUG_REPORTS.md) §2.1 的官方渠道；发送前走用户预览授权。
- 上游 SDK 缺陷（WebSpatial、sherpa-onnx 等）：在对应公开仓库 issue 跟踪，并在 [`BUG_REPORTS.md`](BUG_REPORTS.md) 登记编号与链接。
