---
name: spacepro
description: Operate PICO Space Pro (PICO OS 6 / Android 16) via the static Go `spacepro` Super-CLI — wireless bootstrap, OpenXR/App Functions, 4K HTTP-FLV & guarded scrcpy cast, gaming APKs/HID/UVC, Mac Watch/keepawake, system preflight, and HoloVoice live captions.
---

# spacepro Super-CLI

Static Go value-add CLI layered over `@picoxr/pico-cli@1.0.0`, `PICO-Intelligent-Plugins`, and `adb` for PICO Space Pro (`B3110`, PICO OS 6, Android 16).

## Machine Contract

- Pass `--json` (or `SPACEPRO_FORMAT=json`) for single-shot commands; `--ndjson` for streams (`captions`, `mac keepawake`).
- Envelope: `{ok, schema_version, command, device, data, error{code, category, message, retryable, requires_user_action, remediation, next_commands}}`.
- Redaction is ON by default (masks serials, LAN/Tailscale IPs, tokens, keys).
- Preview writes with `--dry-run`; approve high-risk mutations with `--confirm`/`--yes` (non-TTY never hangs — exits `4`).
- Exit codes: `0` ok, `1` runtime, `2` validation, `3` offline, `4` auth/confirm, `5` conflict, `6` locked retail.
- Introspect flags via `spacepro schema [subcmd] --json`, or run `spacepro mcp serve --readonly` for stdio MCP.

## Hard Safety Guardrails

1. Never stop active PICO Connect streaming or run PDC cast takeover concurrently with PICO Connect (`ps_server` mutex).
2. Never invoke `scrcpy` without `--no-audio` (hijacks `STREAM_MUSIC`); always use `spacepro cast camera`.
3. Never call OBS `SetVideoSettings` via obs-websocket (macOS OBS 33.0.3 Qt crash); edit profile `basic.ini` while closed.
4. Never bypass locked bootloaders or Apple Secure Enclave; Watch/1Password audits are strictly read-only.
5. Android allows one `VpnService`: pair FlClash TUN with rootless `spacepro-sshd` (`:2222`) or `tailcat`.

## Commands (`[R]` read-only, `[W]` mutating, `[W!]` confirm required)

- **Core**: `doctor` [R] — ADB, 2.4 vs 5/6GHz Wi-Fi, `pico-cli`, PDC/Connect conflict, VPN, Mac Watch summary.
- **Wireless**: `wireless <probe-settings|status>` [R] | `bootstrap [--flclash-profile]` [W] | `tls-enable` [W] | `ssh` / `tailcat-shell` / `reverse-tunnel`.
- **XR**: `xr <openxr-probe|dock-status>` [R] | `app-function <list|run>` [R/W!] | `webspatial-dev` / `perfetto` / `workspace <coding|meeting|focus|recall>` [W].
- **System**: `system <root-check|sensors|audio-doctor|preflight|support-bundle>` [R] | `phantom-fix` [W!].
- **Cast**: `cast flv-start --transport <usb|wifi>` [W] (`:3342` 4K FLV + OBS setup) | `camera` [W] (`scrcpy --no-audio`) | `spatial-shot` [W] | `obs-doctor [--strict]` [R] (`.sentinel`, Local Network, 33.0.3 guard, PDC mutex).
- **Gaming**: `gaming audit` [R] (HID/keylayouts/UVC) | `install [artemis|moonlight|better-xcloud|chiaki-ng|chiaki|alvr|wivrn] [--list] [--dry-run]` [W] (GitHub SHA-256; `artemis`=Apollo/Sunshine, `wivrn`=Linux host only, PXPlay DualSense OTG note) | `controller-check` [R] (DualSense audio hijack, Switch Pro BT SSR/a11y) | `uvc-check` [R] (MS2130 USB3 YUY2 248.8 MB/s vs USB2 MJPEG + Switch 1080p EDID).
- **Mac**: `mac watch-check` [R] (Watch Auto Unlock, 1Password Watch/`op`, `/etc/pam.d/sudo_local`, iPhone Mirroring) | `keepawake --follow-wear` [W] (`mProximityPositive` -> `caffeinate -diu -t 45`, instant release on doff).
- **Captions**: `captions <status|speakers>` [R] | `enroll` [W] | `stream [--transport auto|ws|sse]` [R] | `run --provider <demo|openai|doubao|local>` [W] (HoloVoice `:9488`).

## Quick Examples

```bash
spacepro doctor --json
spacepro cast flv-start --transport usb --dry-run --json
spacepro gaming install artemis wivrn --dry-run --json
spacepro captions run --provider demo --ndjson --max-events 10
```
