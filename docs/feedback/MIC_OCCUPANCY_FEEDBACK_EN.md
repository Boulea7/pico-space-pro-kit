# MIC_OCCUPANCY_FEEDBACK_EN.md — PICO Connect macOS Microphone Preemption & External USB Mic Mute Bug Report

> 文档性质：面向 PICO 官方的英文缺陷反馈包（英文正文可直接粘贴发送，文末附中文摘要）。
> 对应台账：`docs/BUG_REPORTS.md` BUG-2026-004；任务来源 `docs/handoff/INTENT_GAPS_20261204.md` Q22（第 192–197 行）；主证据条 `docs/PITFALLS_AND_HARDWARE_BUGS.md` §1.1（第 28–81 行）。
> 成稿日期：2026-12-04（CST）。状态：**草稿，未发送**。按 `docs/BUG_REPORTS.md` §0.2/§4.2 规则，任何外发须经报告人预览并明确授权；发送前补全 `{{报告人姓名}}` 与 `{{联系邮箱}}`。
> 脱敏口径：不含序列号、私网 IP、姓名、电话、个人邮箱、令牌或日志原文；设备只写公开型号 PICO Space Pro（型号代码 B3110）；证据只列文件名与汇总计数。
> 引用约定：英文报告内 `[E1]`–`[E10]` 对应第 9 节「Evidence and sources」；中文摘要直接给仓库相对路径或 URL。

---

# ENGLISH BUG REPORT (sendable package)

**To:** PICO Support / PICO Connect engineering team

**Suggested public channels (verified 2026-12-04):**

- PICO China official support email: `service@picoxr.com` — listed on <https://www.picoxr.com/cn/support> (page fetched and address re-confirmed on 2026-12-04) `[E2][E10]`
- PICO Connect product / developer contact: `pico_connect@bytedance.com` — recorded in `docs/BUG_REPORTS.md` §4.1 from the official PICO Store PICO Connect detail page `[E2]`

**From:** `{{报告人姓名}}` · contact email: `{{联系邮箱}}` (to be filled by the reporter before sending; device serial number / order ID can be provided through the official ticket system)

**Date:** 2026-12-04
**Internal tracking:** defect registry BUG-2026-004 (no PICO ticket number yet; this package is a draft and has not been submitted)

## Subject

PICO Connect for macOS 20.6.7 (`ps_server`): with the headset microphone disabled (`audio.mic=false`), session reconnects still hijack the macOS default input to "PICO Virtual Microphone" and write hardware mute (`kAudioDevicePropertyMute=1`) to the user's unrelated external USB microphone

## 1. Environment

| Item | Observed value |
| --- | --- |
| Headset (public model) | PICO Space Pro, retail production unit; model code `B3110` (codename `swan`). Serial number intentionally omitted; available via the ticket channel on request. `[E1][E2]` |
| Headset system | PICO OS `6.3.0`; Android 16 (SDK 36); Linux kernel `6.12.58`; SoC Qualcomm `SM8850P`. Verified by read-only `getprop` / `dumpsys` checks on 2026-12-04. `[E2]` |
| Host computer | Mac Studio (Apple M5 Max), macOS `27.0.1` (build `26A434`), arm64; `sw_vers` and `uname -m` re-checked on 2026-12-04. `[E2]` |
| PICO Connect for Mac | `20.6.7` (CFBundleShortVersionString read from `/Applications/PICO Connect.app/Contents/Info.plist` on 2026-12-04); Mac package `pico_connect_pc_swan`, publish version `20.6.7.8` (`Contents/Resources/__META-INF__/publish_info.json`, read 2026-12-04); bundled PICOStreamingService `2.5.6.7` (installed at `/Library/Application Support/PICO Streaming Service.app`). `[E2][E6]` |
| Headset-side streaming component | `com.picovr.picostreamassistant` version `20.6.7` (read-only `dumpsys package` verification). `[E2]` |
| PICO virtual audio devices | `PICO Virtual Speaker` and `PICO Virtual Microphone` CoreAudio HAL drivers (`PicoVirtualSpeaker.driver` / `PicoVirtualMicrophone.driver`, 48 kHz / 2 ch), installed by PICO Streaming Service. `[E3]` |
| Affected third-party microphone | BOYA CastMic S60 USB microphone, used as the macOS default input for meetings and desktop recording. `[E1]` |
| Triggering connection modes | USB-C direct connection, official PICO Connect Dock (USB-C data path), and Wi-Fi streaming; plus sleep/wake and `ps_server` session rebuilds. The routing defect is independent of the transport. `[E4]` |

## 2. Problem summary

On macOS, PICO Connect's background audio router (`ps_server`, shipped with PICO Streaming Service) takes over the system audio input path even when the user has explicitly turned the headset microphone **off** in PICO Connect settings. A stale configuration flag (`audio.changeDefaultMic = true`) is not cleared when `audio.mic` is set to `false`. Whenever the streaming session is rebuilt — USB replug, Wi-Fi reconnect, sleep/wake, or service restart — `ps_server` (a) forces the CoreAudio global default input property (`kAudioHardwarePropertyDefaultInputDevice`) to the **PICO Virtual Microphone**, and (b) writes the hardware mute property `kAudioDevicePropertyMute = 1` on the user's physical external USB microphone (BOYA CastMic S60).

The result is silent microphone capture in meeting and recording applications, with no error message from PICO Connect or macOS. Manually selecting the external USB mic as the macOS default input again does **not** restore audio, because the device itself remains hardware-muted; sound returns only after the mute property is cleared (USB replug or a low-level CoreAudio unmute). The behavior recurred repeatedly from 2026-12-02 through 2026-12-04 during normal use. A user-side CoreAudio guard daemon logged 262 default-input restorations and 261 unmute actions in the roughly 24 hours from 2026-12-03 03:50 UTC to 2026-12-04 04:19 UTC. `[E1][E6]`

## 3. Reproduction steps

**Preconditions**

1. PICO Space Pro (PICO OS 6.3.0) with the headset-side PICO Connect assistant 20.6.7; Mac Studio with macOS 27.0.1 and PICO Connect for Mac 20.6.7 (PICOStreamingService 2.5.6.7).
2. A third-party USB microphone (BOYA CastMic S60) connected to the Mac and selected as the macOS default input in System Settings > Sound > Input; verify it captures audio in a recording or meeting application.
3. In PICO Connect settings, turn the headset microphone toggle **off**. The profile file `~/Library/Application Support/PICO Connect TMP/settings.json` then contains the audio block below. This exact state was observed in the reporter's profile and re-verified read-only on 2026-12-04 while PICO Connect and `ps_server` were running (the file had been rewritten minutes earlier). `[E1][E6]`

```json
{
  "audio": {
    "mic": false,
    "volume": 80,
    "output": "hmd",
    "latency": 30,
    "changeDefaultMic": true,
    "micDenoise": true,
    "desktopSpatialAudioEnabled": true
  }
}
```

**Steps**

4. Start a PICO Connect desktop/streaming session with the Space Pro (USB-C or Wi-Fi).
5. Trigger one session rebuild: unplug and replug the USB-C cable, or disconnect and reconnect the Wi-Fi stream, or sleep/wake the Mac or headset, or restart the PICO Streaming Service.
6. Open macOS System Settings > Sound > Input (or query CoreAudio). The default input has been changed to **PICO Virtual Microphone**.
7. Query the external USB microphone's CoreAudio mute property (for example via a CoreAudio property listener or `AudioDeviceGetProperty` on `kAudioDevicePropertyMute`): it reads `1` (muted).
8. Start or observe a meeting/recording application using the default input: the external USB microphone delivers silence (remote meeting participants cannot hear the user; recordings contain no signal).
9. In System Settings > Sound > Input, manually re-select the BOYA CastMic S60 as the default input. The application still captures silence because `kAudioDevicePropertyMute` on the USB device remains `1`.
10. Clear the mute (replug the USB microphone, or set `kAudioDevicePropertyMute = 0` through CoreAudio). Audio capture from the external mic is restored immediately.

**Reproducibility and one controlled recovery measurement:** the sequence was reproduced multiple times on 2026-12-02, 2026-12-03 and 2026-12-04 across USB replug, wireless reconnect and sleep/wake triggers; the guard log shows the same hijack/mute pattern recurring throughout that window. In a controlled recovery test on 2026-12-03, after the mitigation cycle the S60 was read back as the default input with `mute=0`, and a Mac-local recording showed a linear sample peak of `0.013605`, confirming both the mute/routing state and the recovery path. `[E1][E6]`

## 4. Expected vs actual behavior

| # | Expected (correct) behavior | Actual behavior in PICO Connect 20.6.7 |
| --- | --- | --- |
| 1 | With the headset microphone disabled (`audio.mic=false`), PICO Connect must not touch macOS input routing: no default-device switch and no mute writes. | On every session rebuild, `ps_server` switches `kAudioHardwarePropertyDefaultInputDevice` to `PICO Virtual Microphone` despite `mic=false`. `[E1]` |
| 2 | The "automatically switch default microphone" action must be gated on the headset mic being enabled: `audio.mic == true && audio.changeDefaultMic == true`. | The reconnect handler appears to act on the stale `changeDefaultMic == true` flag alone; turning off the headset mic only sets `audio.mic=false` and leaves `changeDefaultMic=true`. `[E1]` |
| 3 | An audio router must never mutate the mute state of unrelated third-party CoreAudio input devices. | `ps_server` writes `kAudioDevicePropertyMute=1` on the user's BOYA CastMic S60; the guard log repeatedly records the same mute event on that device. `[E1][E6]` |
| 4 | Turning the headset mic off in the UI should also turn off (or disable) the separate "auto-switch default microphone" option and persist `changeDefaultMic=false`. | The two toggles are not linked; the profile keeps `changeDefaultMic=true`. The flag can also be restored by client updates or settings reset. `[E1][E3]` |
| 5 | Manually re-selecting the user's physical microphone as default should restore capture. | The default selection is restored by the user, but capture stays silent until the underlying hardware mute is cleared. `[E1]` |

## 5. Root-cause analysis (reporter's findings)

The configuration file is the direct evidence: the UI state "headset microphone off" is represented only by `audio.mic=false`, while the independent `audio.changeDefaultMic` flag remains `true`. The timing of the CoreAudio changes — immediately after session-rebuild events that re-run the `ps_server` connection callback — and the exact properties changed (`kAudioHardwarePropertyDefaultInputDevice`, then `kAudioDevicePropertyMute` on the previously preferred physical input) localize the defect to the PICO Connect macOS audio router inside `ps_server` / PICOStreamingService 2.5.6.7. The reporter's reference guard (`spacepro mac audio-guard`, a Swift CoreAudio implementation using `AudioObjectAddPropertyListenerBlock` on both properties) detects the same transitions and reverses them; its embedded source and tests are maintained in the kit repository (`internal/mac/audio_guard_swift.go`, `internal/mac/audio_guard_test.go`). `[E1][E5]`

This is not a macOS privacy-permission issue: PICO Connect has been granted the macOS Microphone (TCC) permission, and the failure is a CoreAudio routing/mute mutation performed by the signed PICO service, independent of TCC. `[E3]` It is also not specific to one connection transport: the same trigger pattern occurs over USB and over Wi-Fi. `[E4]`

## 6. Impact and severity recommendation

- **Silent failure in core productivity workflows.** Online meetings (for example Feishu/Lark and Zoom), voice transcription and desktop recording lose the user's primary microphone with no error in PICO Connect or macOS; the user often discovers the problem only when remote participants cannot hear them.
- **Persistent across manual correction.** Because the third-party device is hardware-muted rather than merely de-selected, switching the default input back does not recover audio; a physical replug or a low-level unmute is required.
- **High recurrence from routine events.** Cable replugs, network reconnects and sleep/wake are ordinary daily operations; the deployed guard recorded hundreds of recovery actions in about one day (262 default-input restorations and 261 unmute actions in the local log). `[E6]`
- **Multi-microphone workflows become unreliable.** Users combining a studio USB mic, the headset array mic and Bluetooth headsets cannot keep a stable input route; Bluetooth headset input additionally collapses the link to 16 kHz HFP/SCO mono quality when its microphone is opened. `[E1][E3]`
- **Recommended severity: High (P1-class).** The defect silently disables the user's primary audio input in professional use and is triggered by unavoidable routine events. It does not crash the headset or the client, causes no data loss or security impact, and a user-side workaround exists (Section 7), so we do not rate it Critical. We would appreciate a fix in the next PICO Connect for macOS maintenance release (20.6.x or 20.7.x).

## 7. Workarounds already attempted by the reporter

1. **Disable the auto-switch option in the PICO Connect UI** ("Automatically switch default microphone"), or quit PICO Connect and edit `~/Library/Application Support/PICO Connect TMP/settings.json` to set `"changeDefaultMic": false`. This removes the trigger while the setting persists; however, client updates or settings resets may restore the flag, and in the reporter's live profile on 2026-12-04 the file still contained `changeDefaultMic: true` together with `mic: false` (the client and `ps_server` were running and the file had been rewritten shortly before the read). `[E1][E6]`
2. **Manual recovery after each incident:** re-select the USB mic in Sound settings and clear its mute by replugging the BOYA CastMic S60 or via CoreAudio. This restores audio but does not prevent the next hijack.
3. **Event-driven CoreAudio guard daemon (deployed and running).** A zero-polling Swift LaunchAgent (`com.boulea7.s60-mic-guard`; user-level plist `~/Library/LaunchAgents/com.boulea7.s60-mic-guard.plist`; binary `~/.local/bin/s60-mic-guard`) registers CoreAudio property listeners for the default input and for the preferred USB mic's mute state, then restores the preferred device and unmutes it. The same implementation is embedded in the reporter's open-source `spacepro` CLI (`spacepro mac audio-guard audit|install|status|uninstall`); Go tests cover embedded-Swift type-checking, hijack detection and install/uninstall flows. `[E5][E6]`
   - Controlled verification on 2026-12-03: after a recovery cycle the S60 was the default input, `mute` read back `0`, and a Mac-local recording showed a sample peak of `0.013605`. `[E1]`
   - The guard log `~/Library/Logs/s60-mic-guard.log` (525 lines counted on 2026-12-04) contains 262 `restored DefaultInput ...` entries and 261 `unmuted S60 ...` entries spanning 2026-12-03T03:50:00Z to 2026-12-04T04:19:39Z. The log is retained locally as evidence; only aggregate counts are quoted here and no log lines are attached. `[E6]`
   - Not yet closed on the reporter side: a planned 20-reconnect drill measuring recovery-latency p50/p95 and input levels, Mac/headset reboot persistence, and a real 10-minute meeting confirmed by the remote party (tracked as T34 / U-16 in the reporter's registry). `[E2][E8]`
4. **Meeting routing architecture:** keep the external USB mic as the meeting input and route headset video through capture/OBS with the FLV audio source muted and "share audio" disabled, to avoid echo; do not use a Bluetooth headset as the input (HFP/SCO 16 kHz mono collapse). `[E3][E4]`
5. **Measures ruled out as ineffective:** granting the macOS Microphone (TCC) permission to PICO Connect does not affect this CoreAudio routing behavior; manually switching the default input without clearing the device mute does not restore sound. `[E1][E3]`

## 8. Requested fixes

1. **Gate default-input switching strictly behind the headset-mic state:** perform any `kAudioHardwarePropertyDefaultInputDevice` change only when `audio.mic == true && audio.changeDefaultMic == true`. When `audio.mic == false`, treat `changeDefaultMic` as inactive and do not touch CoreAudio input routing.
2. **Never mutate mute state on unrelated devices:** `ps_server` must not write `kAudioDevicePropertyMute` (or any mute/volume property) on third-party CoreAudio input devices while switching routes; mute changes should be limited to PICO-owned virtual devices and only on explicit user action.
3. **Link the UI toggles:** when the user turns off the headset microphone in PICO Connect, automatically uncheck/disable "Automatically switch default microphone" and persist `changeDefaultMic=false`; resetting audio settings must not silently re-enable route hijacking for users with external microphones.
4. **Diagnostics and a channel fix (minor):** provide an audio-routing log/export recording CoreAudio default-device and mute changes together with the `ps_server` decision path, so this class of issue can be diagnosed from a time-bounded log. Separately, the in-app feedback form in PICO Connect Mac 20.6.7 requires selecting a headset model whose list contains only PICO 4 / PICO 4 Pro / PICO Neo 3 / PICO 4 Ultra and no PICO Space Pro (and no "Other"); please add `PICO Space Pro (B3110)` so consumer reports can be filed with the correct model. `[E2][E9]`

## 9. Evidence and sources

Repository documents (paths relative to the kit repository root `pico-space-pro-kit-claude`; the repository is the reporter's public QA/tooling kit):

- `[E1]` `docs/PITFALLS_AND_HARDWARE_BUGS.md` §1.1 (lines 28–81): the official-level defect record — redacted `settings.json` audio block, mechanism analysis, the three vendor fix requests, and the 2026-12-03 controlled recovery measurement (sample peak `0.013605`); also quick-reference table row 1 and §1.2 related audio traps.
- `[E2]` `docs/BUG_REPORTS.md`: entry BUG-2026-004 (registry row and detailed record in §2), §0.1 environment/version baseline with verification provenance, §4.1 official channel table, §4.2 sending registry; BUG-2026-013 covers the feedback-form model list.
- `[E3]` `docs/MAC_CONNECTION_TROUBLESHOOTING.md` §5.5-B (audio device missing vs preempted/muted; fixes), §6 (TCC microphone permission is unrelated to this defect), §7 (PICO Connect / PICO Streaming Service reinstall and the `PICO Connect TMP` profile directory).
- `[E4]` `docs/WIRED_VS_WIRELESS_PARITY.md` §4.7 "Microphone and audio path" (preemption is transport-independent; recommended meeting audio routing).
- `[E5]` `internal/mac/audio_guard.go`, `internal/mac/audio_guard_swift.go`, `internal/mac/audio_guard_test.go`: reference CoreAudio event-driven guard implementation, embedded Swift source and tests.
- `[E7]` `scripts/spacepro-audio-doctor.sh`: read-only audio routing diagnostics.
- `[E8]` `docs/handoff/GAPS_connectivity.md` P01/P16 and `docs/handoff/INTENT_GAPS_20261204.md` Q20–Q22: evidence cross-check and outstanding acceptance items.
- `[E9]` QA workspace note `PICO-XR-QA-2026-12-04/三屏与空间研究/PICO官方反馈入口.md` (outside the repository; accessibility-tree read of the PICO Connect 20.6.7 feedback form) supporting the model-list item.
- `[E10]` Public web pages: <https://www.picoxr.com/cn/support> (official support page listing `service@picoxr.com`; reachable and re-checked 2026-12-04) and <https://www.picoxr.com/cn/software/pico-connect> (official PICO Connect download page).
- `[E6]` Local machine evidence retained by the reporter (redacted; available to PICO via the ticket system on request): `~/Library/Application Support/PICO Connect TMP/settings.json` (live audio block re-read 2026-12-04); `~/Library/Logs/s60-mic-guard.log` (aggregate counts quoted above); `~/Library/LaunchAgents/com.boulea7.s60-mic-guard.plist`; `/Applications/PICO Connect.app/Contents/Resources/__META-INF__/publish_info.json`.

**Related but distinct audio issue (community-reported, not independently reproduced by the reporter):** PICO Connect microphone return latency accumulating to 1–5 seconds after world/scene switches, attributed by community reverse engineering to an unflushed 100 ms audio sink buffer when `PicoStreamingMicrophone` is released and reopened; community keep-alive tool <https://github.com/Kill11/PicoStreamingMicrophoneKeeper>; long-standing community microphone complaints are indexed in `docs/research/claude-sweep/reddit-pico.md` (including <https://www.reddit.com/r/PicoXR/comments/1x0bycu/so_3_years_later_and_i_still_have_the_same_mic/>). This report covers only the CoreAudio preemption/mute defect; the latency issue is listed for completeness and should be tracked separately.

---

# 中文摘要（供报告人预览与工作流归档；不随英文正文发送）

## 缺陷一句话

PICO Connect macOS 20.6.7（内置 PICOStreamingService 2.5.6.7 的 `ps_server`）存在麦克风路由抢占缺陷：用户在设置中关闭头显麦克风（`audio.mic=false`）后，残留的 `audio.changeDefaultMic=true` 仍在每次会话重建（USB 重插、无线重连、休眠唤醒、服务重启）时触发，把 macOS 默认输入强行切到「PICO 虚拟麦克风」，并对第三方 USB 麦克风（实测 BOYA CastMic S60）写入 CoreAudio 硬件静音 `kAudioDevicePropertyMute=1`；手动把默认输入切回 USB 麦也无法恢复声音，必须解除底层静音或重插设备。本文件对应仓库台账 BUG-2026-004 与任务 Q22/P16，是独立英文反馈包，**当前为草稿、未发送、无工单编号**。

## 成稿时只读复核（2026-12-04 13:19 CST 前后，来源为本机命令与仓库文档）

- `sw_vers` 输出 macOS 27.0.1；`uname -m` 为 arm64（主机基线 Mac Studio / Apple M5 Max 见 `docs/BUG_REPORTS.md` §0.1）。
- `/Applications/PICO Connect.app/Contents/Info.plist` 的 `CFBundleShortVersionString=20.6.7`；`Contents/Resources/__META-INF__/publish_info.json` 为 `repo=pico_connect_pc_swan`、`base_version=20.6.7`、`publish_version=20.6.7.8`。
- `~/Library/Application Support/PICO Connect TMP/settings.json` 的 `audio` 块仍为 `mic=false` 且 `changeDefaultMic=true`（文件当日 13:13:35 被改写；PICO Connect 与 `ps_server` 进程在运行）。
- `~/Library/Logs/s60-mic-guard.log` 共 525 行：`restored DefaultInput` 262 条、`unmuted S60` 261 条，时间跨度 2026-12-03T03:50:00Z 至 2026-12-04T04:19:39Z；`~/Library/LaunchAgents/com.boulea7.s60-mic-guard.plist` 与 `~/.local/bin/s60-mic-guard` 存在，`launchctl list` 可见该 label 在运行。
- 公开网页 <https://www.picoxr.com/cn/support> 当日可访问，页面含 `service@picoxr.com`（curl 复核）；渠道登记另见 `docs/BUG_REPORTS.md` §4.1。

## 报告结构与结论

- 英文正文含：标题与主题、收件渠道、环境表（只写公开型号 PICO Space Pro / B3110，无序列号）、问题摘要、10 步复现（含 settings.json 实证块）、期望/实际五条对照表、根因分析、影响与严重度、5 类已尝试绕过、4 条修复要求、10 项证据来源清单（只列文件名与汇总计数，不贴日志原文）。
- 严重度建议：**High（P1 级）**。理由：日常必发事件触发、会议/录音无声且手动纠正无效、约一天内守护记录数百次干预；但无崩溃、无数据丢失、有用户侧绕过，故不评 Critical。
- 三条核心修复要求与 `docs/PITFALLS_AND_HARDWARE_BUGS.md` §1.1 的 Official Fix Request 一致：① 默认输入切换必须以 `audio.mic==true && audio.changeDefaultMic==true` 为门；② 禁止修改无关第三方输入设备的 `kAudioDevicePropertyMute`；③ UI 关闭头显麦时联动关闭「自动切换默认麦克风」并持久化。第四条为渠道项：客户端反馈表单机型列表缺 PICO Space Pro（BUG-2026-013）。
- 已尝试绕过：界面/配置关闭自动切换（可能被更新或重置还原；本次复核配置仍为 true）、手动解除静音/重插、已部署的 CoreAudio 事件守护（2026-12-03 受控恢复后 S60 回默认、`mute=0`、录音采样峰值 0.013605）、会议路由走独立 USB 麦且 OBS 静音 FLV 源；并排除 TCC 麦克风权限、单纯手动切默认等无效措施。
- 已明确区分独立问题：PICO Connect 麦回传延迟在场景切换后累积 1–5 秒（BUG-2026-011，社区逆向缓冲根因与 Kill11 保活工具），本项目未独立复现，仅在英文报告末尾列为相关背景，不与抢占缺陷混同。

## 发送前必须由报告人完成

1. 替换 `{{报告人姓名}}` 与 `{{联系邮箱}}`；如工单系统要求，再按渠道提供序列号/订单信息（正文已声明可经工单渠道提供，全文不含序列号）。
2. 选择渠道并取得明确授权：首选 `service@picoxr.com`（官网公布的中国官方售后邮箱，2026-12-04 公开网页复核）；或 `pico_connect@bytedance.com`（PICO Connect 产品/开发者渠道，登记于 `docs/BUG_REPORTS.md` §4.1）；或 <https://developer.picoxr.com/zh/support/> Freshdesk 工单。BUG-2026-001 第三屏首报邮件是另一主题，本麦反馈不构成重复首报。
3. 可选附件仅限脱敏材料：settings.json 的 audio 块摘录、`spacepro mac audio-guard audit --json` 输出、守护日志统计；不要附含 `/Users/<用户名>` 路径、序列号全文、个人邮箱或会议语音内容的原始日志。
4. 发送后把回执/工单号回填 `docs/BUG_REPORTS.md` §4.2 与 BUG-2026-004 状态，并按防重规则登记。

## 待核 / 未验收（英文报告中未下结论）

- T34/U-16：20 次重连抢占演练的恢复时延 p50/p95 与电平、Mac/头显重启后保持、约 10 分钟真人会议远端确认；Q21 的守护日志统计脚本与长测记录器尚未产出仓内 JSON。
- `docs/WIRED_VS_WIRELESS_PARITY.md` §4.7 所记守护模拟自愈约 `0.35–0.4 s`、累计 253 次恢复来自会话记录 DIGEST_antigravity（agy_13），文档自身标注「属会话记录待仓内补证」；本包改用可直接复核的日志计数 262/261。
- 本次复核时 `changeDefaultMic` 仍为 `true`：当前运行的是仓库外 legacy 守护 `com.boulea7.s60-mic-guard`（仓库 CLI 新默认 label 为 `com.boulea7.spacepro-mic-guard`，其 plist 不存在），故「`--fix-pico-settings` 是否曾执行」与「是否被运行中的客户端重写」待退出 PICO Connect 后对照验证。

## 本包引用的仓库文件（均为仓库相对路径，根目录为 pico-space-pro-kit-claude）

`docs/PITFALLS_AND_HARDWARE_BUGS.md`（§1.1 主证据、§1.2 相关音频陷阱）；`docs/BUG_REPORTS.md`（BUG-2026-004、BUG-2026-013、§0.1 基线、§4 渠道与外发登记）；`docs/MAC_CONNECTION_TROUBLESHOOTING.md`（§5.5-B、§6、§7）；`docs/WIRED_VS_WIRELESS_PARITY.md`（§4.7）；`docs/handoff/GAPS_connectivity.md`（P01、P16）；`docs/handoff/INTENT_GAPS_20261204.md`（Q20–Q22）；`internal/mac/audio_guard.go`、`internal/mac/audio_guard_swift.go`、`internal/mac/audio_guard_test.go`；`scripts/spacepro-audio-doctor.sh`；`docs/research/claude-sweep/reddit-pico.md`（社区麦问题索引）。

> 生成说明：本文件由看板 workflow 的 Q22 任务生成，仅写入 `docs/feedback/MIC_OCCUPANCY_FEEDBACK_EN.md` 这一个输出文件；未发送任何反馈、未运行 adb、未推送、未修改仓库其他文件。
