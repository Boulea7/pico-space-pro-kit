# Bug Report / Feedback Package: PICO Connect Dock Display Paths on macOS

**Subject:** Official PICO Connect Dock with PICO Space Pro + Mac Studio (M5 Max, macOS 27.0.1, PICO Connect 20.6.7): (1) HDMI input is locked to 4K 25/30 Hz with an HDMI 1.4-style EDID profile instead of the advertised up-to-4K-90 capability; (2) switching the dock to USB-C yields USB 10 Gb/s plus three 4K90 PICO Connect virtual displays but no native DP Alt Mode video; (3) the third allocated virtual desktop is enumerated on the Mac but is never subscribed/encoded in the headset, and "Add screen" at the three-screen limit returns `-1` after about two seconds. Intermittent 1–2 second freezes during three-desktop office use are also reported and need time-aligned diagnostics.

- **Document:** `docs/feedback/DOCK_DISPLAY_FEEDBACK_EN.md` (English vendor feedback package with Chinese summary at the end)
- **Evidence date:** 2026-12-04 (all measurements taken in one home test session, China mainland)
- **Reporter contact:** `{{联系邮箱}}` (name / contact details to be filled by the reporter before submission; device serial and order info to be provided through the official ticket system only)
- **Intended channel:** PICO official support (https://www.picoxr.com/cn/support) and/or the PICO Connect developer support channel; this package is a draft and is **not** sent by the kit maintainers
- **Traceability note:** bracketed `Source:` tags point to the local evidence files in the `pico-space-pro-kit-claude` repository and to public URLs. The file-path tags are for the kit's fact traceability; they may be removed or replaced by attached redacted logs when submitting to PICO. No serial numbers, IP addresses, Wi-Fi names, personal names or contact data are included.

## 1. Summary of the three problems

| ID | Problem | Measured result on 2026-12-04 | Vendor claim / expectation |
| --- | --- | --- | --- |
| A (registry BUG-2026-002) | Dock **HDMI IN** cannot select 4K 60 Hz | Mac enumerates the dock HDMI path only at **3840×2160 @ 29.999 Hz**; 4K modes are only **25/30 Hz** (CTA VIC 94/95). EDID reports max TMDS clock **340 MHz** and **FRL rate 0** — an HDMI 1.4 bandwidth profile. EDID name string reads `AORUS FO32U2P` | Official product page states the dock's three video inputs match DP direct-connect specs: **up to 4K 90 Hz, P3 wide color, 10-bit, HDR10** (`https://www.picoxr.com/cn/products/pico-space-pro`; Source: `docs/official/LAUNCH_PUBLIC_FACTS.md` §5.3) |
| B | Dock **USB-C** switch does not bring up native DP video | After pressing the dock's physical input button to USB-C and waiting for rebuild, macOS shows **three `PICO Streaming Display` at 3840×2160 @ 90 Hz** over a **USB 3 10 Gb/s** link, but **no physical display EDID, no framebuffer, HPD low, 0 active DP lanes / 0 receivers** | The dock is marketed with DP / HDMI / full-function USB-C three-input switching, each input accepting up to 4K 90 Hz (same official page). A full-function USB-C input from a DP-Alt-Mode computer should enumerate a native display |
| C (registry BUG-2026-001) | **Third virtual desktop** allocated but unusable in headset | Mac enumerates three 4K90 virtual displays; the Connect session subscribes/encodes only two (Display 0 was stopped by the headset and never re-requested after reconnect). Clicking "Add screen" with three allocated requests a fourth virtual display; SDK reports the three-screen allocation limit and the create call returns **`-1` after ~2 s** | PICO Connect official page states the desktop feature supports **up to three simulated computer screens** with keyboard/mouse cross-screen flow (`https://www.picoxr.com/cn/software/pico-connect`). All three allocated desktops should be reachable in the headset |
| D (related symptom) | Intermittent **1–2 second picture freezes** in three-desktop office work | Reported by the user; one 60 s Mac display-clock sample showed no second-scale interruption (max gap 44.3 ms); encoder callbacks show proactive dropped frames on one high-motion stream (144 in 40 s). No freeze has yet been captured with synchronized Mac/dock/headset evidence | Three-screen office work should be continuous; root cause must be localizable with time-aligned diagnostics |

Primary evidence: `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` (full field record), `docs/DOCK_AND_DISPLAY_GUIDE.md` (synthesis and test matrix), `docs/BUG_REPORTS.md` (BUG-2026-001/002/013 registry and submission history).

## 2. Environment under test

| Item | Version / configuration | Source |
| --- | --- | --- |
| Headset | PICO Space Pro, model **B3110** (internal codename `swan`), **PICO OS 6.3.0 / Android 16**; dual Micro-OLED 3840×3552 per eye, default 90 Hz | `docs/BUG_REPORTS.md` Appendix A; `docs/DOCK_AND_DISPLAY_GUIDE.md` header; specs at `https://www.picoxr.com/cn/products/pico-space-pro/specs` |
| Compute box | PICO Space Pro external compute unit (390 g, 7000 mAh battery), connected to headset via the fixed 100 Gbps aggregated fiber link | `docs/DOCK_AND_DISPLAY_GUIDE.md` §2.1/§3.4; `https://www.picoxr.com/cn/products/pico-space-pro/specs` |
| Dock | Official **PICO Connect Dock (PICO 互联扩展坞)** with DP IN / HDMI IN / USB-C IN inputs, physical input-switch button and PD power input. **Dock hardware revision and firmware version were not read during the session — to be confirmed (`待核`)** | `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`; `docs/DOCK_AND_DISPLAY_GUIDE.md` §1–§2 |
| Host computer | **Mac Studio with Apple M5 Max, macOS 27.0.1**. Per Apple, this model's external display outputs are the rear Thunderbolt 5 ports and the rear HDMI port; the two front USB-C ports are for data devices | `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`; Apple: `https://support.apple.com/zh-cn/148405`; HDMI configs above 4K30: `https://support.apple.com/zh-cn/108928` |
| PICO Connect (Mac) | **20.6.7** (Mac package `pico_connect_pc_swan` 20.6.7.8; bundled PICOStreamingService 2.5.6.7); headset-side Connect assistant also 20.6.7. Public release notes date the Space Pro dedicated 20.6.7 build to 2026-12-02, listing 4K virtual displays, DP direct connection, up to 600 Mbps wireless bitrate and adaptive bitrate | `docs/BUG_REPORTS.md` Appendix A; `docs/official/LAUNCH_PUBLIC_FACTS.md` §5.1 |
| Second source connected (control) | Windows PC with NVIDIA RTX 4070 Ti, DisplayPort cable plugged into dock **DP IN**; this input was **not selected** during the 2026-12-04 session and no Windows-side enumeration was captured | `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` (wiring paragraph); `docs/DOCK_AND_DISPLAY_GUIDE.md` §5.1 W1 |
| Network context | Mac on wired 10 Gb/s Ethernet; headset on Wi-Fi 7 MLO, 5 GHz channel 44, negotiated Rx 1441–2401 Mb/s / Tx 1441–2161 Mb/s over 46.67 s / 17 samples. The China-market home AP provides 2.4 / 5.2 / 5.8 GHz bands only (no 6 GHz). This is context for symptom D, not a proven cause | `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` Wi-Fi table |
| Test location / date | Mainland China home environment, session of 2026-12-04 (Beijing time) | `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` opening |

**Submission history (for the support thread):** a first report covering problem C (third virtual desktop) was sent to PICO China official support on 2026-12-04 01:55 CST as plain text; the delivery receipt recorded `officialTicketNumberReceived=false`, and as of 2026-12-04 04:05 there was no reply or ticket number (`Source: docs/BUG_REPORTS.md` §4.2). This consolidated package adds problems A, B and D plus the cross-cutting diagnostic requests and is intended as the follow-up in that thread or as a new consolidated ticket.

---

## 3. Reproduction setup and steps

### 3.1 Cabling used on 2026-12-04 (no serial numbers)

| Link | Cable / port | Role | Link result |
| --- | --- | --- | --- |
| Mac Studio rear HDMI (the machine's HDMI 2.1-class port per the field notes) → dock **HDMI IN** | The original HDMI cable already in use; cable certification/version marking was not recorded (`待核`) | Path A: dock external video input to the headset | macOS enumerates a physical 3840×2160 display at 29.999 Hz; EDID HDMI 1.4 profile (see §5) |
| Mac Studio rear **Thunderbolt 5** → dock USB-C side | USB-C data cable (full-function data cable; not a charge-only cable) | Path B: PICO Connect USB desktop streaming; the same physical cable was also present when the dock was switched to USB-C mode | USB 3 negotiated **10 Gb/s**; three 4K90 virtual displays; no DP Alt Mode video |
| Dock → PICO compute box | Dedicated cable supplied/used with the dock (connector form per the actual unit) | Carries dock-received video and USB data to the compute box | PICO Space Pro visible on the USB bus at 10 Gb/s |
| PD charger → dock PD input | PD power adapter | Powers the dock and can charge the compute box | Working throughout the session |
| Windows RTX 4070 Ti DP → dock **DP IN** | DisplayPort cable (DP version not recorded) | Reserved control path; dock input left on HDMI/USB-C during the session | Connected only; not selected, no enumeration (`待实测`, matrix B9) |

The Mac therefore had **two cables to the dock at the same time**: one carrying the HDMI external-input path (A) and one carrying PICO Connect USB data (B). In the HDMI dock mode, macOS simultaneously enumerated one physical 4K30 wired screen plus two PICO virtual 4K90 screens, and both Mac-side and headset-side streaming records showed three H.265 video paths (main + virtual 1 + virtual 2). (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` wiring paragraph and HDMI table; `docs/DOCK_AND_DISPLAY_GUIDE.md` §0, M6.)

### 3.2 Reproduction procedure

1. Power the dock from its PD input; connect the dock to the PICO compute box with the dedicated cable; power on the headset and compute box (compute-box battery > 20% or powered).
2. Connect the Mac rear HDMI port to the dock HDMI IN with the HDMI cable; connect the Mac rear Thunderbolt 5 port to the dock USB-C data side with a data-capable USB-C cable.
3. Start PICO Connect on the Mac (version 20.6.7) and on the headset; establish the USB desktop session and add virtual displays until the Mac lists three `PICO Streaming Display` devices.
4. Press the dock's physical input-switch button once to select **HDMI**; do not press repeatedly. Wait for enumeration. On the Mac run, read-only:
   ```sh
   spacepro mac display-check --json
   spacepro mac display-check --stream-status --json
   system_profiler SPDisplaysDataType
   ```
   Record current mode, available modes at 3840×2160, EDID blocks, TMDS/FRL/SCDC readings and the EDID monitor-name string.
5. In the headset, open the external-video-input entry and confirm whether the shown picture is the dock external input or a PICO Connect desktop; record which source is selected.
6. Press the dock button once to switch to **USB-C** and wait (the observed rebuild took roughly 2–4 minutes). Repeat the read-only commands at ~0 s, 46–48 s, 116 s, 134 s and 235–362 s relative to the first two-virtual-screen snapshot.
7. With three virtual displays enumerated, observe in the headset how many desktops are actually subscribed and visible. Keep two streams active and click **"Add screen"** once; capture the Mac-side create request, the SDK allocation-limit event and the return code/timing.
8. For symptom D, open the offline three-screen cadence card (`examples/display-cadence/index.html` in the kit repository; three browser windows, one per desktop, each with an independent incrementing frame counter and moving marker), run the four scenarios (wired-only / one virtual / two virtual / three virtual), and mark the local time and affected screen at each freeze.

The `spacepro mac display-check` command reads CoreGraphics modes via the system `osascript` bridge and the display inventory via `system_profiler`; it requires no ADB, no developer tools and no setting changes (`Source: docs/MAC_DISPLAY_CHECK.md`).

## 4. Expected versus actual

### 4.1 Expected behavior (based on PICO's public specifications and macOS capabilities)

- The official PICO Connect Dock's three video inputs (DP / HDMI / full-function USB-C) are specified to accept signals up to **4K 90 Hz with P3 wide gamut, 10-bit and HDR10**, matching DP direct connection (`Source: https://www.picoxr.com/cn/products/pico-space-pro`; `docs/official/LAUNCH_PUBLIC_FACTS.md` §5.3).
- Apple documents that the M5 Max Mac Studio supports HDMI configurations above 4K 30 Hz and that its rear HDMI/Thunderbolt outputs drive external displays (`Source: https://support.apple.com/zh-cn/108928`, `https://support.apple.com/zh-cn/148405`). With a compatible cable and dock HDMI input, macOS should therefore offer a 4K 60 Hz mode (and the dock spec targets higher).
- A full-function USB-C/Thunderbolt connection to the dock's USB-C video input should negotiate DisplayPort Alt Mode and enumerate a native physical display on the Mac, while the PICO Connect USB data path may coexist or be selectable per the dock design.
- PICO Connect's "up to three simulated screens" should allow the user to place three independent Mac desktops in the headset, with all three subscribed, encoded and presented, and with a visible way to select each allocated desktop. At the hard limit of three, "Add screen" should either be disabled or return a clear user-facing limit message rather than issuing a fourth-display create request that fails with `-1` after two seconds.
- Three-screen office use should run without unexplained 1–2 second freezes; per-screen frame statistics should be diagnosable.

### 4.2 Actual behavior observed on 2026-12-04

- **HDMI path (problem A):** macOS's current wired-screen mode was 3840×2160 at **29.999 Hz with HDR enabled** and a scaled logical size of "looks like 1920×1080". At 3840×2160 the only refresh options were **25 and 30 Hz**; no 4K 50/60 Hz mode was listed. The EDID presented a preferred timing of 4K 29.999 Hz, CTA 4K entries only VIC 94/95 (25/30 Hz), a maximum traditional HDMI TMDS clock of **340 MHz** (the HDMI 1.4 ceiling; HDMI 2.0 raises this to 600 MHz and HDMI 2.1 uses FRL), and **FRL rate 0** with TMDS locked under SCDC — i.e. no HDMI 2.1 link was established. The EDID name string was `AORUS FO32U2P`, a third-party 4K high-refresh monitor model name that does not match the dock. (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` HDMI table; `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.1; registry entry BUG-2026-002 in `docs/BUG_REPORTS.md`.)
- **USB-C path (problem B):** the switch produced a multi-minute rebuild: empty display list at 46–48 s; an unnamed 1080p60 temporary virtual display at ~48 s lasting ~51.27 s; three rebuilt `PICO Streaming Display` at 116 s (one initially 2560×1440@90 with 4K90 in its list); at 134 s no Mac-side EDID, physical framebuffer or active DP video link while the USB bus showed the 10 Gb/s PICO Space Pro; from 235–362 s both macOS query paths agreed on three 3840×2160@90 virtual screens at logical 1920×1080 with virtual-display attributes true. Link diagnostics for the same C port showed USB 3 at **10 Gb/s**, DP pin reservation recorded but **HPD low, active channel count 0, receiver count 0**. A PICO Connect SDK device close/reopen (~0.60 s gap) and a later peer-requested desktop-stream stop/session rebuild were separate timed events. (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` USB-C timeline table; `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.2.)
- **Third display (problem C):** on the same USB connection the Mac published three capturable 4K90 sources. The session started Display 0 then Display 1; after the headset requested stopping Display 0, Display 2 started successfully. Subsequent reconnections re-requested only Display 1 and Display 2. The current client window's accessible controls list connected device, resolution, keyboard and disconnect actions; **no entry to choose an already-allocated desktop was found**. With two streams active, one "Add screen" click made the headset acknowledge and the Mac receive a new 90 Hz virtual-display create request; the SDK recorded the three-desktop allocation limit and ~2 s later the create returned **`-1`** (that request targeted a fourth virtual display). In the SDK desktop statistics for the 30 s windows immediately before and after the action (390 records in each window), only Display 1 and Display 2 appeared. (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` "Three desktops allocated, headset uses only two"; `docs/BUG_REPORTS.md` BUG-2026-001 and Appendix A.)
- **Freezes (problem D):** the user reports occasional ~1–2 s stalls while arranging three Mac desktops in the headset. A 60 s Mac display-clock sample recorded 1794 notifications with a maximum adjacent interval of 44.3 ms and zero intervals over 100 ms — no second-scale Mac display-pipeline interruption inside that window, but the sample did not cover a reported freeze. The headset compositor returned an 11,111,111 ns (~90 Hz) refresh period for both `RemoteDisplay` layers but no three-column per-frame presentation timestamps, so per-screen presented frame rates and the freeze location (encode / transport / decode / present) could not be determined. (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`; `docs/DOCK_AND_DISPLAY_GUIDE.md` §7.2 evidence ledger.)

---

## 5. Measurement data tables (resolution, refresh, cable and interface; no serial numbers)

### 5.1 Display modes and link capabilities by dock input

| Dock mode / path | Source → cable → dock port | macOS / system enumeration | Link & EDID readings | Headset-side observation |
| --- | --- | --- | --- | --- |
| **HDMI IN** (problem A) | Mac Studio rear HDMI (HDMI 2.1-class port) → original HDMI cable (version unmarked, `待核`) → dock `HDMI IN` | Current: **3840×2160 @ 29.999 Hz**, HDR on, scaled "looks like 1920×1080". At 4K only **25 / 30 Hz** selectable. Also enumerated: 2560×1440 @ 60 Hz; 1920×1080 @ 60 / 100 / 120 Hz (alternate modes enumerated but not switched during the session) | EDID: 3 × 128-byte blocks valid; DisplayID with empty timing slots; preferred timing 4K 29.999 Hz; CTA extension lists 4K only as VIC 94/95 (25/30 Hz); traditional HDMI data block max TMDS clock **340 MHz**; SCDC read with TMDS locked and **FRL = 0**; EDID name string **`AORUS FO32U2P`** | External-video-input path selected in headset; per-screen presented rate not yet measured |
| **USB-C** after physical-key switch (problem B) | Mac rear Thunderbolt 5 → USB-C data cable → dock USB-C side/input | Stable (t=235–362 s): **3 × `PICO Streaming Display`, each 3840×2160 @ 90 Hz**, logical 1920×1080, virtual-display attributes true. At t=116 s display #1 was 2560×1440 @ 90 with 3840×2160@90 in its list | USB 3 negotiation **10 Gb/s**; DP pin reservation present; **HPD low; active DP lanes 0; receivers 0**; no physical EDID / display framebuffer / active DP video link at t=134 s; PICO Space Pro visible on USB bus at 10 Gb/s | PICO Connect foreground; two `RemoteDisplay` compositor layers report 11,111,111 ns (~90 Hz) refresh period; no per-frame presentation timestamps |
| **DP IN** (control, not run) | Windows RTX 4070 Ti DP → DP cable → dock `DP IN` | Not selected; no enumeration captured | Not read | Not confirmed |
| **DP IN from Mac** (planned control B5) | Mac rear Thunderbolt 5 → USB-C/Thunderbolt-to-DP video cable (DP Alt) → dock `DP IN` | Not yet tested | Not yet read (target: DP rate / lanes / DSC) | Not yet tested |
| **Direct-to-monitor control** (planned B7) | Same Mac, same HDMI cable → known 4K60-capable display, no dock | Not yet tested | — | — |

Source for every row: `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` (HDMI table, USB-C timeline table, QA retest table); `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.1–§3.2, §8.1 baseline matrix. The planned control rows correspond to matrix items B1–B14 in `docs/DOCK_AND_DISPLAY_GUIDE.md` §8.2 and to tasks Q16/Q19 in `docs/handoff/INTENT_GAPS_20261204.md`.

### 5.2 Input-switch transition timeline (HDMI → USB-C, cables unchanged)

Relative time is measured from the first snapshot showing two virtual screens. (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` USB-C table.)

| Relative time | Read-only Mac snapshot |
| --- | --- |
| 0 s | Two 4K 90 Hz PICO Connect virtual displays |
| 46–48 s | Display list empty in one snapshot; ~2 s later an unnamed 1080p60 screen appears; WindowServer classifies it as a temporary virtual display; it persists ~51.27 s |
| 116 s | Three `PICO Streaming Display` rebuilt; #0 and #2 at 3840×2160 @ 90; #1 currently 2560×1440 @ 90 with 3840×2160@90 available |
| 134 s | No monitor EDID, no physical display framebuffer, no active DP video link; USB bus shows PICO Space Pro at 10 Gb/s |
| 235–362 s | Both macOS display queries agree: three screens at 3840×2160 @ 90, logical 1920×1080, all virtual |

### 5.3 PICO Connect encoder / telemetry samples

| Window | Stream | Configured | Measured in the window | Reported proactive dropped frames |
| --- | --- | --- | --- | --- |
| HDMI dock mode, ~5 s static-office reports weighted by duration | Main screen | H.265, **49,152 kb/s, 30 fps** | Avg output 2.103 Mb/s; 21.42 encoded frames/s | 0 encoded drops in those reports |
| Same | Virtual screen 1 | H.265, **147,456 kb/s, 90 fps** | 0.243 Mb/s; 0.90 encoded fps | 0 |
| Same | Virtual screen 2 | H.265, **147,456 kb/s, 90 fps** | 0.299 Mb/s; 0.80 encoded fps | 0 |
| USB-C mode, 01:18:50–01:19:30 | Stream 1 (active desktop) | Per-stream SDK callbacks | 2715 frames / 40.046 s = **67.80 fps avg**; 2.599 Mb/s | **144** |
| Same | Stream 2 (static desktop) | Per-stream SDK callbacks | 93 frames / 37.017 s = 2.51 fps; 1.159 Mb/s | 5 |
| Same | Third desktop | No encoder samples in this interval | Not observed | — |

Static desktops naturally drop encoded frame rate toward zero when nothing moves; low fps alone is not evidence of a stall. A valid stall test requires independent incrementing motion markers on each screen and head-set receive/present timestamps. (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` encoder tables; interpretation in `docs/DOCK_AND_DISPLAY_GUIDE.md` §3.3.)

### 5.4 Third-display allocation / subscription event log

| Event (2026-12-04 session) | Observation |
| --- | --- |
| Session start | Connect starts Display 0, then Display 1; both appear as 3840×2160 @ 90 `PICO Streaming Display` |
| Headset request | Peer requests stopping Display 0; Display 2 is then started successfully |
| Later reconnect | Only Display 1 and Display 2 are re-subscribed; the already-allocated Display 0 is never requested again |
| UI check | Current Mac client window exposes connected device, resolution, keyboard and disconnect controls; no entry to select an allocated desktop |
| "Add screen" click (two streams active) | Headset acknowledges; Mac receives a new 90 Hz virtual-display create request |
| Allocation limit | SDK records three-desktop allocation reached; ~2 s later the create call returns **`-1`** — the request was for a fourth virtual display |
| ±30 s SDK statistics | 390 records in each of the 30 s before/after windows; only Display 1 and Display 2 appear |

(`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` section "Three desktops allocated, headset uses only two"; `docs/BUG_REPORTS.md` BUG-2026-001.)

### 5.5 Mac display-clock and wireless context for symptom D

| Probe | Result | What it does / does not rule out |
| --- | --- | --- |
| Mac display notifications, 60 s | 1794 notifications; median interval ~33.3 ms; max adjacent gap 44.3 ms; 0 gaps > 100 ms | No second-scale Mac display-clock interruption in that window; window did not cover a reported freeze |
| Headset compositor | Two `RemoteDisplay` layers at 11,111,111 ns (~90 Hz); no three-column per-frame present timestamps | Compositor period normal; per-screen presented fps and stall segment unknown |
| Headset Wi-Fi, 46.67 s / 17 samples | Wi-Fi 7 MLO, 5 GHz channel 44; Rx negotiated 1441–2401 Mb/s; Tx 1441–2161 Mb/s; top-level frequency field also shows 2412 MHz | High negotiation rates do not prove sustained throughput; controlled 600 Mb/s load not yet measured |
| Known periodic-stutter pattern | macOS AWDL periodically hops the Wi-Fi radio (~every 60 s, social channels 149/44) for scanning, causing tens-to-hundreds-of-ms jitter; router band-steering/DFS can cause similar | Signature is periodic sub-second; the reported symptom is occasional 1–2 s and not yet time-correlated; see `docs/PITFALLS_AND_HARDWARE_BUGS.md` §2.5 |

---

## 6. Actions already tried and their outcomes

1. **Read-only baseline capture without changing settings.** Ran `spacepro mac display-check --json` and `--stream-status --json`, plus `system_profiler SPDisplaysDataType`, before and after the dock input switch. All numbers in §5 come from these reads; no display settings were changed during the baseline session. (`Source: docs/MAC_DISPLAY_CHECK.md`; `docs/DOCK_AND_DISPLAY_GUIDE.md` §10.)
2. **Switched the dock via its physical button once, HDMI → USB-C, and waited through the full rebuild** (~4 minutes) instead of pressing repeatedly or unplugging. The transition timeline in §5.2 was captured; the stable state is three 4K90 virtual displays with USB 10 Gb/s and no native DP link. (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`; guide §6.)
3. **Kept the original cabling and both Mac-to-dock links in place** (HDMI video cable plus Thunderbolt 5 USB-C data cable), so the HDMI physical path and the PICO Connect virtual path were observed in the same session.
4. **Verified the USB link rate and DP status** from macOS link diagnostics: USB 3 at 10 Gb/s; DP pin reservation present but HPD low with 0 active lanes and 0 receivers. This distinguishes "USB data works" from "native DP Alt Mode video negotiated".
5. **Enumerated alternative refresh modes on the HDMI path** (2560×1440 @ 60 Hz; 1920×1080 @ 60/100/120 Hz). They are offered by macOS but had **not yet been switched to** at the time of writing; actual smoothness tests are queued as matrix B2/B3.
6. **Confirmed current software versions:** macOS 27.0.1; PICO Connect Mac 20.6.7 (released 2026-12-02 per official release notes) and headset assistant 20.6.7; PICO OS 6.3.0 / Android 16. No newer client version was available to test at the evidence date. (`Source: docs/official/LAUNCH_PUBLIC_FACTS.md` §5.1.)
7. **Submitted the third-display report to PICO China support** on 2026-12-04 01:55 CST (plain-text email to the official support mailbox listed on `https://www.picoxr.com/cn/support`); the delivery receipt showed no ticket number and no reply had arrived by 2026-12-04 04:05. A structured four-question field feedback covering the HDMI modes, USB-C DP Alt conditions, per-screen metrics and stall forensics was prepared in the field report but the consolidated package here is the first complete English package covering all three issues. (`Source: docs/BUG_REPORTS.md` §4.2; `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` "Feedback to PICO".)
8. **Checked the network context** for the freeze symptom (Wi-Fi band/channel/negotiated rates) and reviewed known periodic-stutter mechanisms (macOS AWDL ~60 s channel scans, router band steering, DFS). The observed freeze is described as occasional 1–2 s rather than strictly periodic, so these mechanisms are hypotheses only. (`Source: docs/PITFALLS_AND_HARDWARE_BUGS.md` §2.5.)
9. **Prepared a repeatable three-screen cadence test** (`examples/display-cadence/index.html`, an offline HTML card with independent incrementing frame numbers and moving markers per screen, plus a "mark the stall" button recording local time and desktop) and a read-only capture plan (`spacepro mac display-check --stream-status --json`, SurfaceFlinger frame times / logcat via read-only ADB when available). (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` QA checklist; `docs/DOCK_AND_DISPLAY_GUIDE.md` §7.3; task Q16 in `docs/handoff/INTENT_GAPS_20261204.md`.)

### 6.1 Controls not yet completed (honest evidence gaps)

The following discriminating tests are queued in the kit's B1–B14 matrix and have **no results yet**; we do not present them as conclusions:

- **B1/B2/B3:** same HDMI cable/port, explicitly select 4K60 (if offered after re-read), 1440p60 and 1080p120; re-read EDID after any cable/port/firmware change.
- **B4:** Thunderbolt 5 → verified full-function/Thunderbolt USB-C cable → dock USB-C IN; check whether a physical DP display enumerates and whether USB rate or DP lanes change.
- **B5/B6 (key):** Mac Thunderbolt 5 → USB-C-to-DP video cable (DP Alt) / alternate DP 1.4 cable → dock **DP IN**, targeting 4K60/4K90 HDR; this is the primary control for the dock's native high-refresh path from a Mac.
- **B7:** same Mac and same HDMI cable directly to a known 4K60-capable monitor (bypassing the dock) to isolate source/cable from dock/EDID.
- **B8:** Mac Thunderbolt/C → USB-C data cable → compute box C port directly (no dock) for PICO Connect virtual-screen baseline. A handoff note from 2026-12-03 mentions a possible direct Thunderbolt read of at least 60 Hz / possibly 90 Hz, but the original raw readings have **not been located**; per task Q19 this lead is recorded as **unverified (`待核`)**, not as evidence. (`Source: docs/handoff/INTENT_GAPS_20261204.md` Q19; `docs/DOCK_AND_DISPLAY_GUIDE.md` M4.)
- **B9/B10/B11:** Windows RTX 4070 Ti via DP / HDMI 2.1 / USB-C DP Alt into the dock.
- **B13:** repeat B1/B5/B9 after any dock firmware or PICO Connect update, recording exact firmware versions.
- **B14:** synchronized cadence-card capture across wired-only / one / two / three virtual screens with per-screen frame numbers and stall timestamps.

We also note a channel defect: in PICO Connect Mac 20.6.7 the required headset-model dropdown in the in-client feedback form lists only PICO 4 / PICO 4 Pro / PICO Neo 3 / PICO 4 Ultra and has no PICO Space Pro or "Other" entry, so a Space Pro report cannot be filed with the correct model through that form (`Source: docs/BUG_REPORTS.md` BUG-2026-013; channel page `https://www.picoxr.com/cn/support`).

## 7. Symptom D (1–2 second freezes): current evidence and capture plan

The freeze is a real user-reported symptom in the target workflow (three independent Mac desktops placed in the headset for office work), but no freeze has yet been captured with synchronized evidence from all three sides, so no root cause is claimed. Existing evidence either excludes a Mac display-clock interruption in one 60 s sample or leaves the segment unidentified: the Mac encoder showed 144 proactive dropped frames on one 40 s high-motion stream (while a near-static stream encoded at 2.51 fps normally), the headset compositor period is normal at ~90 Hz but lacks per-frame presentation timestamps, and one SDK device reopen (~0.60 s) plus a separate stream-session rebuild were timed but not aligned to any reported freeze. The next capture will use the cadence card on all three desktops, record local stall start/end and affected screen, keep `display-check --stream-status --json` output, and (if ADB is connected) take read-only `dumpsys display` / SurfaceFlinger frame-time and logcat windows; the decision tree then localizes the stall to the wired input relock, a specific virtual stream's encode/transport/decode/present chain, or the headset compositor. (`Source: docs/DOCK_AND_DISPLAY_GUIDE.md` §7; `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` "Reproduce 1–2 s stalls".)

---

## 8. Items we ask PICO to confirm or investigate

The following questions are the consolidated follow-up to the four structured questions already prepared in the 2026-12-04 field record (`Source: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` "Feedback to PICO") and to registry bugs BUG-2026-001/002/013 (`Source: docs/BUG_REPORTS.md`).

1. **HDMI input mode table and the 4K60 path (problem A).** Please provide the exact supported 4K refresh rates, color depths and HDR conditions for each of the dock's three inputs (DP IN / HDMI IN / USB-C IN), the interface generations (e.g. HDMI 1.4 vs 2.0 vs 2.1; DP 1.4 + DSC or otherwise), and the applicable dock hardware revision and firmware. On our unit the Mac reads an EDID whose traditional HDMI block advertises a maximum TMDS clock of 340 MHz, SCDC is locked with FRL rate 0, and 4K is listed only as VIC 94/95 (25/30 Hz). Is this EDID profile expected for the current dock firmware? The EDID name string is `AORUS FO32U2P` — is the dock passing through or caching EDID from another connected device, or is that string written by dock firmware? If HDMI supports 4K60 under specific conditions, please give a reproducible wiring and settings recipe for a Mac Studio (M5 Max) rear HDMI port, including required cable certification and any firmware update.
2. **USB-C input and DP Alt Mode negotiation (problem B).** In our test, pressing the dock button to USB-C with a Thunderbolt 5 USB-C data cable produced USB 3 at 10 Gb/s and three PICO Connect virtual 4K90 displays, but the Mac saw no native DP display (HPD low, 0 DP lanes). Please state: (a) which cable type and dock firmware are required for the USB-C input to negotiate DP Alt Mode; (b) whether the USB-C data port used by PICO Connect and the "USB-C IN" video input are the same physical socket (please confirm the silkscreen/port map for the retail unit); (c) whether USB data and native DP video on that port are mutually exclusive or share lanes, and what USB rate should remain after DP lane allocation; (d) the supported modes for that input (4K60/4K90, HDR, color depth).
3. **Target mixed layout.** Our desired workstation layout is **one native physical 4K60 external input through the dock plus two PICO Connect virtual 4K90 desktops** (or, alternatively, three virtual desktops). Please confirm the supported combination for macOS: which dock mode and cabling achieve a native 4K60 screen alongside two Connect virtual screens, and whether the Mac's rear HDMI and Thunderbolt ports can be used simultaneously as in our wiring.
4. **DP IN from Mac.** Please confirm the expected result when a Mac Studio Thunderbolt 5 port connects to the dock DP IN via a USB-C/Thunderbolt-to-DP video cable (DP Alt): should macOS enumerate 4K60 and/or 4K90 with HDR10 / 10-bit / P3, and is DSC involved? Which cable/adapter classes are validated? (Our B5/B6 test is pending; we will attach the read-only EDID/link output.)
5. **Third-desktop lifecycle and the `-1` return (problem C).** Please confirm: (a) the exact semantics of "up to three simulated screens" (one main plus two extended? three independent displays?) and the correct headset/client entry point to bring up an already-allocated third desktop; (b) whether the behavior we captured — Display 0 stopped by the headset and never re-requested after reconnect, only two streams encoded, and "Add screen" issuing a fourth-display create that returns `-1` after ~2 s at the three-screen limit — is a known issue in PICO Connect for macOS 20.6.7 / PICO OS 6.3.0; if so, please provide a ticket number, fixed version and workaround; (c) the intended UX at the three-screen quota (disabled control or explicit limit message versus a failed create call).
6. **Per-screen diagnostics and time-aligned evidence for freezes (problem D).** Please provide the supported diagnostic surface for three-screen macOS sessions: per-screen and aggregate configured/actual bitrate and refresh, subscription/start-stop events, encoder frames and proactive drops, transport (USB/Wi-Fi) counters, decoder and compositor presentation timestamps, and any log export or diagnostic bundle from the Mac client, the dock and the headset. Please identify which counters mark (i) HDMI input signal relock/EDID renegotiation at the dock, (ii) Mac capture/encode, (iii) transport wait/loss, (iv) decode, and (v) final presentation, so a future 1–2 s freeze can be submitted with a tightly bounded time window. If dock-side logs exist, please tell us how to collect them without disassembling the unit.
7. **Firmware/version and availability.** Public materials state the dock is expected to ship in early 2027 and no independent spec page or firmware version is published as of 2026-12-04 (Source: https://www.picoxr.com/cn/products/pico-space-pro ; `docs/official/LAUNCH_PUBLIC_FACTS.md` §5.3). The unit in our field test is already in use; please confirm its hardware revision/firmware identification method, the recommended dock and PICO OS / PICO Connect versions for the 4K60/4K90 and DP Alt features, and whether the dock/DP public-beta enrollment (`https://www.picoxr.com/cn/software/pico-connect`, bottom of page) is the correct channel for early firmware.
8. **Client feedback form model list (channel issue).** The required headset-model dropdown in the PICO Connect Mac 20.6.7 in-client feedback form lacks PICO Space Pro / B3110 (only PICO 4, PICO 4 Pro, PICO Neo 3, PICO 4 Ultra). Please add the Space Pro model so reports can be routed correctly (`Source: docs/BUG_REPORTS.md` BUG-2026-013).

### 8.1 Evidence we can provide on request

Redacted copies of: the `spacepro mac display-check --json` and `--stream-status --json` outputs; the `system_profiler SPDisplaysDataType` / EDID parse (blocks, TMDS/FRL/SCDC, mode lists); the SDK desktop subscription/statistics timeline (event categories, times and counts only); the 40 s encoder callback table; the Wi-Fi link snapshot; and the offline cadence-card capture from the next stall window. All attachments will exclude device serial numbers, IP addresses, network names, personal accounts and contact data; serial numbers and order information can be supplied through the official ticket system after identity verification. Reporter contact for the ticket: `{{联系邮箱}}`; issuing entity if required: `{{发行主体}}`; privacy policy URL if the channel requires one: `{{隐私政策网址}}`.

---

## 9. Sources and evidence index

All measurements in this package are traceable to the following local repository files (repository root: `pico-space-pro-kit-claude/`, with all paths relative to it) and public pages. Facts not yet closed by measurement are explicitly marked `待核` / "to be verified" / "pending".

**Local evidence (kit repository):**

- `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` — primary 2026-12-04 field record: HDMI EDID/mode table, USB-C switch timeline, encoder and Wi-Fi telemetry, third-display allocation event, the four questions to PICO, QA retest matrix.
- `docs/DOCK_AND_DISPLAY_GUIDE.md` — synthesized dock/display guide: two signal paths (A dock external input vs B PICO Connect virtual screens), interface table, §3 bandwidth findings, Mac matrix M1–M7, fill-in matrix B1–B14, switching procedure, stall forensics, pitfalls checklist.
- `docs/MAC_DISPLAY_CHECK.md` — semantics of `spacepro mac display-check` and `--stream-status` output columns and read-only log tails.
- `docs/PITFALLS_AND_HARDWARE_BUGS.md` — §2.5 AWDL/DFS/band-steering periodic stutter; §3.4 USB-C peripherals, `DP_IN0/DP_IN1` dedicated input pipeline, why ordinary laptop USB-C/HDMI docks cannot act as video inputs, MS2130 USB 2.0/3.0 lane fallback, power/thermal notes.
- `docs/BUG_REPORTS.md` — registry entries BUG-2026-001 (third virtual desktop), BUG-2026-002 (HDMI 4K30 cap), BUG-2026-013 (feedback form missing Space Pro model); §4.2 submission history; Appendix A bilingual first-report draft.
- `docs/official/LAUNCH_PUBLIC_FACTS.md` — §5 verified public facts on PICO Connect 20.6.7 release notes, bitrate figures, dock positioning and the 4K90/P3/10-bit/HDR10 claim; dock shipping expectation (early 2027) and absence of a published dock spec page as of 2026-12-04.
- `docs/handoff/INTENT_GAPS_20261204.md` — Q16 (B1–B14 matrix, DP precheck, three-side time-aligned capture package), Q17 (Windows runbook), Q18 (docs-only PR consolidation), Q19 (search for the unverified 2026-12-03 Thunderbolt direct high-refresh readings; no raw evidence located yet).
- `examples/display-cadence/index.html` — offline three-screen cadence test card used for the next synchronized stall capture.

**Public web sources (verified against the pages on 2026-12-04):**

- PICO Space Pro product page (dock accessory, DP direct-connect "up to 4K 90 Hz, P3, 10-bit, HDR10"): https://www.picoxr.com/cn/products/pico-space-pro
- PICO Space Pro specifications (headset panel 3840×3552 per eye @ 90 Hz, HDR10 / 95% DCI-P3 / 10-bit, compute-box charging): https://www.picoxr.com/cn/products/pico-space-pro/specs
- PICO Connect page (up to three virtual screens, 4K virtual displays, macOS/Windows, wireless up to 600 Mbps / wired up to 1000 Mbps, dock/DP beta entry): https://www.picoxr.com/cn/software/pico-connect
- PICO Connect cable recommendations: https://www.picoxr.com/cn/software/pico-connect/wire
- PICO China support channel: https://www.picoxr.com/cn/support
- Apple — M5 Max Mac Studio display connections (rear Thunderbolt 5 / HDMI): https://support.apple.com/zh-cn/148405
- Apple — HDMI connection guidance and compatible configurations above 4K 30 Hz: https://support.apple.com/zh-cn/108928

**Submission checklist for the reporter (not part of the vendor text):** fill `{{联系邮箱}}` and optional `{{发行主体}}`; decide whether to reply in the existing 2026-12-04 support thread (third-display first report) or open a new consolidated ticket; attach only redacted evidence; do not include serial numbers, full logs with network identifiers, or personal data; after sending, record the ticket number and reply in `docs/BUG_REPORTS.md` §4.2. This file is a draft package only; nothing here has been sent.

---

## 中文摘要

本文件是面向 PICO 官方的英文反馈包，汇总 2026-12-04 在中国大陆家庭环境对 PICO Space Pro（机型 B3110，PICO OS 6.3.0 / Android 16）、官方 PICO 互联扩展坞与 Mac Studio（M5 Max，macOS 27.0.1，PICO Connect Mac 20.6.7）的只读实测，覆盖三个问题：

1. **扩展坞 HDMI 输入被锁在 4K 25/30 Hz（对应仓库 BUG-2026-002）**：Mac 后置 HDMI 经原 HDMI 线接坞 HDMI IN 后，当前模式为 3840×2160 @ 29.999 Hz、HDR 开启，4K 仅列 25/30 Hz（CTA VIC 94/95）；EDID 三块校验通过，最高 TMDS 时钟 340 MHz（HDMI 1.4 上限），SCDC 已锁定但 FRL=0，未走 HDMI 2.1；EDID 名称字符串为 `AORUS FO32U2P`，与扩展坞不符。官方产品页称坞三路输入最高接收 4K 90 Hz、P3、10-bit、HDR10（来源：https://www.picoxr.com/cn/products/pico-space-pro ；`docs/official/LAUNCH_PUBLIC_FACTS.md` §5.3）。根因（坞接收端版本、EDID 透传、线材、Mac 设置或固件）尚未闭环，B1/B5/B7 等对照测试待做。
2. **USB-C 档未协商原生 DP Alt Mode**：按坞实体键切到 USB-C 并等待约 2–4 分钟重建后，Mac 稳定读到三块 3840×2160 @ 90 Hz 的 `PICO Streaming Display`（逻辑 1920×1080），同一 C 口 USB 3 协商 10 Gb/s；但无物理显示器 EDID/帧缓冲/活跃 DP 链路，HPD 为低、活动 lane 与接收端均为 0。即该档实测是「USB 数据 + PICO 互联三虚拟屏」，不是原生 DP 视频输入（来源：`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/DOCK_AND_DISPLAY_GUIDE.md` §3.2）。
3. **第三块虚拟桌面已分配但头显只用两块（BUG-2026-001）**：Mac 枚举三块 4K90 虚拟屏；会话先开 Display 0/1，头显请求停 Display 0 后开 Display 2，重连后只重新订阅 Display 1/2，客户端无选择已分配桌面的入口；保持两路时点「添加屏幕」实际申请第四块虚拟屏，SDK 记录三屏上限，约 2 秒后创建返回 `-1`；±30 秒 390 条统计仅见 Display 1/2，01:18:50–01:19:30 两路编码回调分别为 67.80 fps/丢帧 144 与 2.51 fps/丢帧 5，第三路无编码样本。官方页面称桌面最多三个模拟屏（https://www.picoxr.com/cn/software/pico-connect ）。该问题首报邮件已于 2026-12-04 01:55 CST 发往 PICO 中国官方售后，截至当日 04:05 无回复、无工单编号（来源：`docs/BUG_REPORTS.md` §4.2）。

另有**偶发 1–2 秒画面停顿**症状：60 秒 Mac 显示时钟采样无秒级中断（最大间隔 44.3 ms），头显合成器两层 RemoteDisplay 周期约 90 Hz 但缺逐帧呈现时间戳，停顿尚未三侧对时定位；已备好离线三屏计数卡（`examples/display-cadence/index.html`）与只读采集流程。

反馈包向官方请求八项确认：HDMI/DP/USB-C 各输入的 4K 刷新率、色深、HDR 条件与固件版本及 EDID 名称含义；USB-C 档 DP Alt Mode 的线材/固件/模式条件与 USB 数据和 DP 视频是否互斥；「一个物理 4K60 + 两个互联虚拟屏」的可行接线；Mac 经 USB-C 转 DP 线走 DP IN 的预期；第三屏订阅与 `-1` 是否已知缺陷及修复版本；三屏逐屏诊断与三侧对时日志导出；坞固件识别与推荐版本；客户端反馈表单型号列表补 PICO Space Pro/B3110（BUG-2026-013）。

所有关键数据均标注来源（仓内文件路径或公开 URL），未闭环项标「待核/待实测」；全文不含序列号、IP、网络名、个人信息或人名；联系信息使用 `{{联系邮箱}}`、`{{发行主体}}`、`{{隐私政策网址}}` 占位符，由使用者发送前补全。本文件仅为成稿，未发送、未运行 adb、未推送。
