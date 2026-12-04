---
name: spacepro
description: Operate PICO Space Pro (B3110 / SM8850P / PICO OS 6 / Android 16) via the static Go `spacepro` Super-CLI & MCP server — wireless WireGuard loopback bridge, macOS CoreAudio mic guard, offline AI/air-gap tunnels & split-APK sideloading, OpenXR/scene-inspector/capture, gaming HID/UVC, NetSight MR, HoloVoice XR, and GazeDrop XR.
---

# spacepro Super-CLI & MCP Reference

Static Go value-add CLI & stdio MCP server layered over `@picoxr/pico-cli@1.0.0`, `PICO-Intelligent-Plugins`, and `adb` for locked retail PICO Space Pro (`B3110`, `SM8850P`, PICO OS 6, Android 16).

## Machine & MCP Contract

- Pass `--json` (or `SPACEPRO_FORMAT=json`) for single-shot commands; `--ndjson` for streams (`captions`, `mac keepawake`).
- Envelope: `{ok, schema_version, command, device, data, error{code, category, message, retryable, requires_user_action, remediation, next_commands}}`.
- Redaction is ON by default (masks serials, LAN/Tailscale IPs, tokens, keys); the `repo audit`/`redact` rule set additionally covers IPv6, `/Users/<name>` paths, emails, CN mobile numbers, and Wi-Fi PSK assignments.
- Preview writes with `--dry-run`; approve high-risk writes with `--confirm` / `--yes` (non-TTY never hangs — exits `4`).
- Exit codes: `0` ok, `1` runtime/gate findings (`REPO_AUDIT_FINDINGS`, `REPO_SHIP_PLAN_BLOCKED`), `2` validation, `3` offline, `4` auth/confirm, `5` conflict, `6` locked retail.
- Introspect flags via `spacepro schema [subcmd] --json`; inspect MCP catalog via `spacepro mcp tools [--allow-write]`; start stdio MCP via `spacepro mcp serve --readonly` (or `--allow-write`). MCP tool names follow `spacepro_<group>_<subcmd>` (hyphens -> underscores). `repo audit` and `redact` are read-only MCP tools (`spacepro_repo_audit`, `spacepro_redact`); `repo ship` is CLI-only and MCP-hidden.

## Hard Safety Guardrails

1. **Never stop active PICO Connect (`ps_server`)** or run `PDC 1.5.1` cast takeover concurrently with PICO Connect.
2. **Never bind `adb -s <usb-serial> reverse` while running wireless parity** — it overwrites TCP tunnels to `UsbFfs` and wipes all reverse ports on unplug! Bind ONLY on wireless `127.0.0.1:15555` or use `spacepro-sshd` `ssh -R`.
3. **Never invoke `scrcpy` without `--no-audio`** (hijacks `STREAM_MUSIC`); always use `spacepro cast camera`.
4. **Never call OBS `SetVideoSettings` via obs-websocket** (macOS OBS 33.0.3 Qt crash); edit profile `basic.ini` while closed and clear `.sentinel/run_*`.
5. **Never commit or print secrets**: no tokens, private keys, `tailcat.addr`, real LAN/Tailscale IPs, device serials (`PB3110*`), or company hostnames.
6. **Android allows one `VpnService`**: keep FlClash TUN alongside rootless `spacepro-sshd` (`:2222`, supports `tcpip-forward` / `ssh -R`) and `tailcat`.
7. **PICO Connect mic defect**: `audio.mic=false` leaves `changeDefaultMic=true` in `PICO Connect TMP/settings.json`, hardware-muting external USB mics on reconnect -> run `spacepro mac audio-guard install --prefer-mic "<name>" --fix-pico-settings --confirm`.
8. **PICO OS 6 Spatial Compose `WebView` & `ActionBar` traps**: `SpatialLaunchActivity` keeps `DecorView=View.INVISIBLE`, causing bare Android `WebView` (`AwContents`) to freeze at `visibilityState="hidden"` / `0 FPS` blank pane -> subclass `WebView` (`SpatialVisibleWebView` overriding `getWindowVisibility() = View.VISIBLE`, `onWindowVisibilityChanged(View.VISIBLE)`, `dispatchWindowVisibilityChanged(View.VISIBLE)` + `LAYER_TYPE_HARDWARE` + `onResume()` + `hardwareAccelerated="true"`). Always set `android:theme="@android:style/Theme.Translucent.NoTitleBar.Fullscreen"` (or translucent `NoTitleBar`) on `<application>` & `LaunchActivity` to avoid black Android `ActionBar` top-clipping.
9. **Run the zero-leak gate before every public push**: `spacepro repo audit . --allowlist scripts/repo-audit-allowlist.txt --json` (and `spacepro repo audit --staged --allowlist scripts/repo-audit-allowlist.txt` for the index; staged paths honor the same allowlist). It exits `1` with `REPO_AUDIT_FINDINGS` and file:line + rule ids + redacted snippets; never bypass it, never paste raw hit lines into logs or chat. Mask ad-hoc logs with `spacepro redact` (stdin→stdout stream; `redact --text ...` without `--json` is also plain text). Preview the full ship sequence with `spacepro repo ship --dry-run -m "<message>"` (ship auto-uses `scripts/repo-audit-allowlist.txt` when present, or pass `--allowlist` explicitly); the plan blocks on audit hits, `bin/`/`authorized_keys`/`ssh_host_*`/`*.apk` paths, company git identity, or missing `go`/`bash`. `repo ship` is plan-only in this revision and is not an MCP tool.

## Command Groups (`[R]` read-only, `[W]` mutating, `[W!]` confirm required)

- **Core**: `doctor` [R] — ADB, 2.4 vs 5/6 GHz Wi-Fi, `pico-cli`, PDC/Connect conflict, VPN, Mac Watch summary.
- **Wireless**: `wireless <probe-settings|status|doctor>` [R] | `bridge-install` [W] (LaunchAgent `tailcat forward --bind=127.0.0.1` + `~/.ssh/config.d/spacepro.conf` with `IdentityAgent none`) | `up [--tunnel-mode adb|ssh-r] [--reverse-ports ...]` [W] | `bootstrap [--flclash-profile]` [W] | `tls-enable` [W] | `ssh` / `tailcat-shell` / `reverse-tunnel`.
- **Mac Host**: `mac audio-guard <status|audit>` [R] | `mac audio-guard install [--prefer-mic <name>] [--fix-pico-settings]` [W] | `mac audio-guard uninstall` [W!] | `mac watch-check` [R] | `mac keepawake [--follow-wear | status|install|uninstall]` [R/W/W!].
- **Offline / Air-Gap**: `offline probe` [R] (`B3110` RAM/UFS/FastRPC/OpenCL/NCM/AX88179/exFAT/UVC/GMS-free) | `offline tunnel [--profile all|openlark|persona|buffin|netsight|holovoice|gazedrop] [--mode adb|ssh]` [W] | `offline sideload <apk-or-dir...>` [W] (single & split-APK with 16 KB ELF pre-check).
- **XR & Capture**: `xr <openxr-probe|dock-status|scene-inspect|a11y-audit|capture-shot|input-probe|soak-test>` [R] | `xr capture-video [--duration 12] [--preview-gif]` [W] | `xr app-function <list|run>` [R/W!] | `xr <webspatial-dev|perfetto|workspace|interact|spatialml|scaffold|emulator>` [R/W] (`webspatial-dev` auto-detects `/app.webmanifest`).
- **System**: `system <root-check|sensors|audio-doctor|preflight|support-bundle>` [R] | `system phantom-fix` [W!] (`max_phantom_processes=2147483647`).
- **Repository Gate**: `repo audit [path] [--staged] [--allowlist <f>]` [R] (13 rule ids, file:line, redacted snippets, exit 1 on hits; MCP `spacepro_repo_audit`) | `redact [FILE|-] [--text <s>]` [R] (streaming stdin→stdout filter; MCP `spacepro_redact`) | `repo ship --dry-run [-m <msg>] [--push] [--create-public-repo --name <n>]` [W!] (gated plan only; CLI-only, not MCP). See `docs/REPO_AUDIT_AND_SHIP.md`.
- **Cast**: `cast flv-start --transport <usb|wifi>` [W] (`:3342` 4K FLV) | `cast camera` [W] (`scrcpy --no-audio`) | `cast spatial-shot` [W] | `cast obs-doctor [--strict]` [R].
- **Gaming**: `gaming <audit|controller-check|uvc-check>` [R] | `gaming install [artemis|moonlight|moonlight-xr|better-xcloud|chiaki-ng|chiaki|alvr|wivrn] [--list] [--dry-run]` [W].
- **Companion Spatial Apps**:
  - `netdeck <status|discover>` [R] | `netdeck <run|tunnel>` [W] (`Boulea7/netsight-mr` `:9477`)
  - `captions <status|speakers|stream>` [R] | `captions <run|enroll>` [W] (`Boulea7/holovoice-xr` `:9488`, defaults `--provider local`, requires real PCM for `enroll`)
  - `gazedrop <status|peers>` [R] | `gazedrop <run|send|tunnel>` [W] (`Boulea7/gazedrop-xr` `:9499`)
- **Spatial Lint (`tools/spatial-lint`)**: `node tools/spatial-lint/cli.mjs --strict <dir>` — checks `CE-001`–`CE-016`, `SP-*` ergonomics, 16 KB ELF `0x4000`, `PXRC-Package-R1001`, plus `SP-ANDROID-003` (commented perception permissions), `SP-WEBSPATIAL-001` (disallowed `<Ornament>` top anchors), and `SP-ANDROID-004` (release cleartext traffic).

## Quick Examples

```bash
spacepro doctor --json
spacepro wireless doctor --json
spacepro mac audio-guard audit --prefer-mic "BOYA" --json
spacepro offline probe --json
spacepro offline tunnel --profile all --mode adb --json
spacepro xr capture-shot --spatial --out shot.png --json
spacepro repo audit . --allowlist scripts/repo-audit-allowlist.txt --json
cat device-log.txt | spacepro redact > device-log.redacted.txt
spacepro repo ship --dry-run -m "feat(repo): security gate" --allowlist scripts/repo-audit-allowlist.txt --json
spacepro mcp tools --allow-write --json
```

For full beginner-friendly zero-to-hero onboarding and 6-app auto-provisioning, read `skills/spacepro-zero-to-hero/SKILL.md` and `docs/PITFALLS_AND_HARDWARE_BUGS.md`.
