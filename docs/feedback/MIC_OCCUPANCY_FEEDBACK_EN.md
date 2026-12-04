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
