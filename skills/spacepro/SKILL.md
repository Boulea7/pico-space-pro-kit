---
name: spacepro
description: Operate PICO Space Pro (B3110 / SM8850P / PICO OS 6 / Android 16) via the static Go `spacepro` Super-CLI & MCP server — wireless WireGuard loopback bridge, macOS CoreAudio mic guard, offline AI/air-gap tunnels & split-APK sideloading, read-only device snapshot/health baseline with cross-time diff, OpenXR/scene-inspector/capture, gaming HID/UVC, NetSight MR, HoloVoice XR, and GazeDrop XR.
---

# spacepro Super-CLI & MCP Reference

Static Go value-add CLI & stdio MCP server layered over `@picoxr/pico-cli@1.0.0`, `PICO-Intelligent-Plugins`, and `adb` for locked retail PICO Space Pro (`B3110`, `SM8850P`, PICO OS 6, Android 16).

## Machine & MCP Contract

- Pass `--json` (or `SPACEPRO_FORMAT=json`) for single-shot commands; `--ndjson` for streams (`captions`, `mac keepawake`).
- Envelope: `{ok, schema_version, command, device, data, error{code, category, message, retryable, requires_user_action, remediation, next_commands}}`.
- Redaction is ON by default (masks serials, LAN/Tailscale IPs, tokens, keys).
- Preview writes with `--dry-run`; approve high-risk writes with `--confirm` / `--yes` (non-TTY never hangs — exits `4`).
- Exit codes: `0` ok, `1` runtime, `2` validation, `3` offline, `4` auth/confirm, `5` conflict, `6` locked retail.
- Introspect flags via `spacepro schema [subcmd] --json`; inspect MCP catalog via `spacepro mcp tools [--allow-write]`; start stdio MCP via `spacepro mcp serve --readonly` (or `--allow-write`). MCP tool names follow `spacepro_<group>_<subcmd>` (hyphens -> underscores).
- Wire the server into an agent's config with `spacepro mcp install [--target claude-code|project|cursor|claude-desktop|codex|antigravity|gemini|all] [--config <file>] [--mode readonly|allow-write] [--binary <path>]` `[W!]`: JSON/TOML merge with timestamped backups, `--dry-run` plan, `--confirm` gate; host-only and annotated `mcp_exposed=false`, so it does not change the 39/68 MCP tool counts.
- MCP runtime contract: `tools/call` runs concurrently (read loop stays responsive to `ping`/`tools/list`; frames are mutex-serialized). Per-call **execution** timeout defaults to 120s (`--timeout` and `SPACEPRO_MCP_TIMEOUT` accept Go durations like `30s`/`2m` or plain seconds like `180`; the tool annotation `spacepro.mcp_timeout` / schema `mcp_timeout_sec` wins; the budget starts after concurrency-queue and per-device lock wait); timeout or `notifications/cancelled` (including frames batched back-to-back with the call) cancels the context and kills adb/child processes, returning `MCP_CALL_TIMEOUT` / `MCP_CALL_CANCELLED` as `isError` Envelopes. Concurrency cap defaults to 4 (`--max-concurrency` / `SPACEPRO_MCP_MAX_CONCURRENCY`, excess queues); mutating calls to the same headset serialize via per-device locks keyed by normalized `--device`/`ADB_SERIAL` selectors and canonicalized to `ro.serialno` when adb is reachable, so a USB serial and a Wi-Fi `host:port` target of one device share a lock; a non-string `device` argument is rejected with -32602. Text results over 256 KiB are truncated with a notice (`--max-output-bytes` / `SPACEPRO_MCP_MAX_OUTPUT_BYTES`). Calls with `_meta.progressToken` receive `notifications/progress`; read-only `spacepro_xr_capture_shot` is available on the default readonly server (39 tools), while mutating `spacepro_cast_spatial_shot` is exposed only with `--allow-write` (68 tools; readonly calls return `MCP_READONLY_BLOCKED`); both return base64 PNG/JPEG `image` content when the reported `out_path` is a real image.

## Hard Safety Guardrails

1. **Never stop active PICO Connect (`ps_server`)** or run `PDC 1.5.1` cast takeover concurrently with PICO Connect.
2. **Never bind `adb -s <usb-serial> reverse` while running wireless parity** — it overwrites TCP tunnels to `UsbFfs` and wipes all reverse ports on unplug! Bind ONLY on wireless `127.0.0.1:15555` or use `spacepro-sshd` `ssh -R`.
3. **Never invoke `scrcpy` without `--no-audio`** (hijacks `STREAM_MUSIC`); always use `spacepro cast camera`.
4. **Never call OBS `SetVideoSettings` via obs-websocket** (macOS OBS 33.0.3 Qt crash); edit profile `basic.ini` while closed and clear `.sentinel/run_*`.
5. **Never commit or print secrets**: no tokens, private keys, `tailcat.addr`, real LAN/Tailscale IPs, device serials (`PB3110*`), or company hostnames.
6. **Android allows one `VpnService`**: keep FlClash TUN alongside rootless `spacepro-sshd` (`:2222`, supports `tcpip-forward` / `ssh -R`) and `tailcat`.
7. **PICO Connect mic defect**: `audio.mic=false` leaves `changeDefaultMic=true` in `PICO Connect TMP/settings.json`, hardware-muting external USB mics on reconnect -> run `spacepro mac audio-guard install --prefer-mic "<name>" --fix-pico-settings --confirm`.
8. **PICO OS 6 Spatial Compose `WebView` & `ActionBar` traps**: `SpatialLaunchActivity` keeps `DecorView=View.INVISIBLE`, causing bare Android `WebView` (`AwContents`) to freeze at `visibilityState="hidden"` / `0 FPS` blank pane -> subclass `WebView` (`SpatialVisibleWebView` overriding `getWindowVisibility() = View.VISIBLE`, `onWindowVisibilityChanged(View.VISIBLE)`, `dispatchWindowVisibilityChanged(View.VISIBLE)` + `LAYER_TYPE_HARDWARE` + `onResume()` + `hardwareAccelerated="true"`). Always set `android:theme="@android:style/Theme.Translucent.NoTitleBar.Fullscreen"` (or translucent `NoTitleBar`) on `<application>` & `LaunchActivity` to avoid black Android `ActionBar` top-clipping.
9. **1Password secrets only via official `op`**: read with `op read op://<vault>/<item>/<field>` or inject with `op run -- <cmd>` (env, never argv); never print, log, screenshot, or commit secret values; unattended jobs use a least-privilege read-only 1Password Service Account. SSH keys stay behind the 1Password agent socket (`ssh-add -l` lists public keys only).
10. **Wear-guard install is high-risk and serial-pinned**: `mac keepawake install` writes a user LaunchAgent and now requires `--confirm` (MCP: `--allow-write` + `confirm:true`) after `--dry-run`. It resolves the serial from `--device`/`ADB_SERIAL`/`adb devices -l` (USB preferred among co-located transports; multiple distinct devices -> exit 2) and pins plist `EnvironmentVariables.PATH` + `ADB_SERIAL` and argv `--device`; the adb client falls back to `/opt/homebrew/bin/adb` and `/usr/local/bin/adb`. A USB-shaped pin emits `data.warnings` (USB vanishes on unplug); the running loop re-lists transports and fails over to a surviving `127.0.0.1:15555` loopback / `<ip>:5555` Wi-Fi target (events carry `serial`/`transport`/`rerouted`), and untethered installs should pin `--device 127.0.0.1:15555`. `mac watch-check` enum is `enabled | pairing_present_needs_toggle_confirm | bluetooth_off | check_system_settings | unavailable` (read `data.checks` for the precise remediation). The real wear/Watch/`op` acceptance loop needs the user present (R3) — do not run the live wearable acceptance unattended. Full runbook: `docs/MAC_WATCH_1PASSWORD_UNLOCK.md` section 5 (3-step CLI path, acceptance table, agent secret rules).
11. **Device snapshot is strictly read-only and safe on a headset in daily use**: `spacepro device snapshot` only runs `getprop`/`pm list`/`dumpsys`/`ls` plus Mac-side `launchctl`/TCP dials; it never installs, starts, stops, or changes settings. Run `--dry-run` to review the 14-step recipe, `--json` for the redacted Envelope with `data.health` verdict, and `device diff a.json b.json` for attribution. A `critical` ANR finding (e.g. watched package ANRs within `--anr-window`) is data, not a command failure; use `--fail-on-unhealthy` for queue gates (exit 1). Never substitute snapshot probes with mutating adb commands while the user is wearing/using the headset.

## Command Groups (`[R]` read-only, `[W]` mutating, `[W!]` confirm required)

- **Core**: `doctor` [R] — ADB, 2.4 vs 5/6 GHz Wi-Fi, `pico-cli`, PDC/Connect conflict, VPN, Mac Watch summary.
- **Device Baseline**: `device snapshot [--watch <pkg>]... [--anr-window 168h] [--all-packages] [--no-host] [--out f.json] [--markdown-out f.md] [--fail-on-unhealthy] [--dry-run]` [R] — versioned read-only baseline (transports, getprop identity, 25 watched package versions, focus, battery/thermal/disk, Wi-Fi MLO, `/data/anr` + exit-info ANRs, Mac LaunchAgent/ports) with redacted JSON + Markdown health verdict; `device diff <a.json> <b.json>` [R] compares snapshots locally. See [`docs/DEVICE_SNAPSHOT.md`](../../docs/DEVICE_SNAPSHOT.md).
- **Wireless**: `wireless <probe-settings|status|doctor>` [R] | `bridge-install` [W] (LaunchAgent `tailcat forward --bind=127.0.0.1` + `~/.ssh/config.d/spacepro.conf` with `IdentityAgent none`) | `up [--tunnel-mode adb|ssh-r] [--reverse-ports ...]` [W] | `bootstrap [--flclash-profile]` [W] | `tls-enable` [W] | `ssh` / `tailcat-shell` / `reverse-tunnel`.
- **Mac Host**: `mac audio-guard <status|audit>` [R] | `mac audio-guard install [--prefer-mic <name>] [--fix-pico-settings]` [W] | `mac audio-guard uninstall` [W!] | `mac watch-check` [R] (parses sharingd `AutoUnlockWatchCurrentlyInList` / `AutoUnlockLastSeenWatchDate`; state `pairing_present_needs_toggle_confirm` means the Watch is paired but the master toggle needs visual confirmation; `bluetooth_off` means Bluetooth is off with no pairing evidence and the `checks` remediation is to enable Bluetooth) | `mac keepawake [--follow-wear|--once|--max-ticks|--dry-run]` [W loop, NoMCP] (pinned serial auto-fails-over from a vanished USB transport to loopback/Wi-Fi; events expose `serial`/`transport`/`rerouted`) | `mac keepawake status` [R] | `mac keepawake install [--device <serial>] [--interval-sec 20] [--hold-sec 45]` [W!] (pins plist `PATH` + `ADB_SERIAL` and argv `--device`; USB pins carry `warnings` and untethered users should pass `--device 127.0.0.1:15555`; adb resolves `/opt/homebrew/bin`/`/usr/local/bin` fallbacks; `--dry-run` first) | `mac keepawake uninstall` [W!].
- **Offline / Air-Gap**: `offline probe` [R] (`B3110` RAM/UFS/FastRPC/OpenCL/NCM/AX88179/exFAT/UVC/GMS-free) | `offline tunnel [--profile all|openlark|persona|buffin|netsight|holovoice|gazedrop] [--mode adb|ssh]` [W] | `offline sideload <apk-or-dir...>` [W] (single & split-APK with 16 KB ELF pre-check).
- **XR & Capture**: `xr <openxr-probe|dock-status|scene-inspect|a11y-audit|capture-shot|input-probe|soak-test>` [R] | `xr capture-video [--duration 12] [--preview-gif]` [W] | `xr app-function <list|run>` [R/W!] | `xr <webspatial-dev|perfetto|workspace|interact|spatialml|scaffold|emulator>` [R/W] (`webspatial-dev` auto-detects `/app.webmanifest`).
- **System**: `system <root-check|sensors|audio-doctor|preflight|support-bundle>` [R] | `system verify-apk --package <pkg> --apk <file>` [R] (local vs installed base SHA-256) | `system apk-audit <apk-or-zip...> [--check-signer] [--match-installed] [--expect-package <pkg>] [--expect-sha256 <h>] [--out <file>]` [R] (badging incl. split marker, signer cert SHA-256, `zipalign -P 16`, ELF `PT_LOAD 0x4000`, ZIP CRC, `packages.json` reconciliation; `--expect-package` asserts APK badging or ZIP `packages.json` (fail-closed); `--match-installed` matches base+split role-by-role with explicit skip for unmapped splits/ZIPs; findings exit 2 `APK_AUDIT_FAILED`, device aborts exit 3/4/5 and still write `--out`) | `system apk-compare <a> <b> [--prefix assets/spatial-web] [--prefix lib]` [R] (prefix per-file SHA-256 diff, first 4 differences, `prefixes`/`differences` always arrays; exit 1 `APK_CONTENT_MISMATCH`; a prefix matching nothing exits 2 `APK_COMPARE_NO_MATCHED_ENTRIES`) | `system phantom-fix` [W!] (`max_phantom_processes=2147483647`). See [`docs/APK_AUDIT.md`](../../docs/APK_AUDIT.md).
- **Cast**: `cast flv-start --transport <usb|wifi>` [W] (`:3342` 4K FLV) | `cast camera` [W] (`scrcpy --no-audio`) | `cast spatial-shot` [W] | `cast obs-doctor [--strict]` [R].
- **Gaming**: `gaming <audit|controller-check|uvc-check>` [R] | `gaming install [artemis|moonlight|moonlight-xr|better-xcloud|chiaki-ng|chiaki|alvr|wivrn] [--list] [--dry-run]` [W].
- **Companion Spatial Apps**:
  - `netdeck <status|discover>` [R] | `netdeck <run|tunnel>` [W] (`Boulea7/netsight-mr` `:9477`)
  - `captions <status|speakers|stream>` [R] | `captions <run|enroll>` [W] (`Boulea7/holovoice-xr` `:9488`, defaults `--provider local`, requires real PCM for `enroll`)
  - `gazedrop <status|peers>` [R] | `gazedrop <run|send|tunnel>` [W] (`Boulea7/gazedrop-xr` `:9499`)
- **Agent Wiring**: `mcp install [--target ...] [--config <file>] [--mode readonly|allow-write]` [W!] — merge the `spacepro mcp serve` entry into Claude Code (`~/.claude.json`), project `.mcp.json`, Cursor, Claude Desktop, Codex TOML, Antigravity, or Gemini configs; preserves existing entries with `.bak-<UTC>` backups; `--dry-run` previews and `--confirm` is required (exit 4 on non-TTY). Host-only and not exposed as an MCP tool; `mcp serve`/`mcp tools` remain the MCP interface.
- **Spatial Lint (`tools/spatial-lint`)**: `node tools/spatial-lint/cli.mjs --strict <dir>` — checks `CE-001`–`CE-016`, `SP-*` ergonomics, 16 KB ELF `0x4000`, `PXRC-Package-R1001`, plus `SP-ANDROID-003` (commented perception permissions), `SP-WEBSPATIAL-001` (disallowed `<Ornament>` top anchors), and `SP-ANDROID-004` (release cleartext traffic).

## Quick Examples

```bash
spacepro doctor --json
spacepro device snapshot --json
spacepro device snapshot --dry-run --json
spacepro device diff ./snap-20261203.json ./snap-20261204.json --json
spacepro wireless doctor --json
spacepro mac audio-guard audit --prefer-mic "BOYA" --json
spacepro mac watch-check --json
spacepro mac keepawake install --dry-run --json   # review pinned serial/PATH/ADB_SERIAL plan
spacepro mac keepawake install --confirm --json   # only after user approval; high_risk
spacepro mac keepawake status --json
spacepro offline probe --json
spacepro offline tunnel --profile all --mode adb --json
spacepro xr capture-shot --spatial --out shot.png --json
spacepro system apk-audit ./app-release.apk --check-signer --json
spacepro system apk-compare app-7.apk app-32.apk --prefix assets/spatial-web --prefix lib --json
spacepro mcp tools --allow-write --json
spacepro mcp install --target claude-code --dry-run --json
```

For full beginner-friendly zero-to-hero onboarding and 6-app auto-provisioning, read `skills/spacepro-zero-to-hero/SKILL.md` and `docs/PITFALLS_AND_HARDWARE_BUGS.md`.
