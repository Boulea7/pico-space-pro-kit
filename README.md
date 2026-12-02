# pico-space-pro-kit

**Developer Super-CLI, Rootless Networking Kit, Spatial UI Linter, and Field Reference for PICO Space Pro (`B3110` / Qualcomm `SM8850P` / PICO OS 6 / Android 16)**

面向 **PICO Space Pro** 量产锁机固件（`ro.boot.flash.locked=1`，无需解锁 Bootloader 或 Root）的开源空间计算工程套件：集 **Go 静态 Super-CLI（`spacepro`）**、**四层无线持久化桥接（`spacepro-sshd` + `tailcat` + Wi-Fi ADB）**、**PICO OS 6 空间 UI 自动检查器（`spatial-lint`）**、**Cloud Crystal 示例工程与 Ergonomics Tokens** 以及 **13 篇真机实测工程手册** 于一体。

> **Ecosystem Positioning**: `pico-space-pro-kit` is built as a **value-add layer** on top of the official [`@picoxr/pico-cli`](https://www.npmjs.com/package/@picoxr/pico-cli) (`1.0.0`), [`Pico-Developer/PICO-Intelligent-Plugins`](https://github.com/Pico-Developer/PICO-Intelligent-Plugins) (`CE-001`–`CE-016`), and Android Platform Tools (`adb`). It fills the practical gaps on locked retail Android 16 builds (rootless SSH/WireGuard, 2.4 vs 5/6 GHz & `STREAM_MUSIC` audio diagnostics, gaming APK SHA-256 sideloading, Apple Watch/1Password wear-aware host ergonomics, Store preflight checks, and agentic JSON/MCP orchestration).

---

## Architecture Overview

```mermaid
flowchart TB
    Host["macOS / Linux Host & AI Agents\n(Human TTY · --json / --ndjson · SKILL.md · mcp serve)"]
    Official["Official PICO Toolchain\n(@picoxr/pico-cli · PICO-Intelligent-Plugins · adb)"]
    Lint["tools/spatial-lint\n(CE-001..CE-016 · SP-* Ergonomics · R1001 · 16KB ELF)"]

    subgraph Transport["4-Layer Rootless Transport (No Bootloader Unlock)"]
        USB["1. USB-C ADB -> adb tcpip 5555"]
        TLS["2. Wi-Fi 5/6GHz ADB + mDNS TLS"]
        SSHD["3. spacepro-sshd (:2222 on /data/local/tmp)"]
        Tailcat["4. Rootless WireGuard tailcat / ssh -R\n(Coexists with FlClash Single-VpnService)"]
    end

    subgraph Headset["PICO Space Pro (B3110 · SM8850P + Luna · PICO OS 6 / Android 16)"]
        XR["294 App Functions · 170 OpenXR Extensions\nWebSpatial M138 · Spatial Compose 6.3.4"]
        Media["4K HTTP-FLV (:3342) · scrcpy --no-audio\nArtemis / PXPlay / WiVRn · MS2130 UVC"]
    end

    subgraph Companions["Companion Open-Source Spatial Apps"]
        NetSight["Boulea7/netsight-mr\n(Spatial Deck & netdeck-bridge :9477)"]
        HoloVoice["Boulea7/holovoice-xr\n(Per-Speaker MR Subtitles :9488)"]
    end

    Host --> Official
    Host --> Lint
    Host --> Transport
    Transport --> Headset
    Host <-->|"mac watch-check · keepawake"| Host
    Host -->|"spacepro captions"| HoloVoice
    Headset <--> NetSight
    Headset <--> HoloVoice
```

---

## `spacepro` Super-CLI

One static Go binary (`cmd/spacepro/`) providing **three ergonomic interfaces** from the same Cobra command handlers:

1. **Human TTY**: Colorized tables, severity badges, remediation hints (`--no-color` / `NO_COLOR` supported).
2. **Machine JSON / NDJSON (`--json`, `--ndjson`, `SPACEPRO_FORMAT=json`)**: Strict stdout-only envelope (`ok`, `schema_version`, `command`, `device`, `data`, `error{code,category,message,retryable,requires_user_action,remediation,next_commands}`), default PII/IP/serial/token redaction (`--no-redact` to disable), `--dry-run` planning, non-interactive `!isatty` confirmation guard (`--confirm` / `--yes`), and deterministic exit codes `0..6`.
3. **Agent Skill + Thin MCP**: Built-in `spacepro schema --json` introspection, compact `spacepro skill export`, and `spacepro mcp serve` (stdio JSON-RPC 2.0 defaulting to `--readonly`; pass `--allow-write` to unlock mutating tools).

### Exit Code Contract (`0..6`)

| Code | Meaning | Typical Trigger |
| :---: | :--- | :--- |
| `0` | Success | Command completed cleanly |
| `1` | Runtime error | Unexpected ADB, SSH, or process failure |
| `2` | Validation error | Invalid flags, port range, or conflicting options |
| `3` | Device / daemon offline | No Space Pro attached or target daemon unreachable |
| `4` | Auth / confirmation needed | Mutating/high-risk command run without `--confirm` / `--yes` |
| `5` | Resource conflict | `PDC` vs `PICO Connect` `ps_server` mutex, or unsafe `stop_streaming` block |
| `6` | Locked retail build | Operation requires unlocked bootloader (`ro.boot.flash.locked=1`) |

### Command Reference

| Command | Mode | Purpose |
| :--- | :---: | :--- |
| `spacepro doctor` | `[R]` | Audit USB/Wi-Fi ADB, 2.4 vs 5/6 GHz band, `pico-cli`, PDC vs PICO Connect conflict, FlClash/Tailscale VPN, and Mac Watch readiness (`--fail-on-conflict`) |
| `spacepro wireless probe-settings` | `[R]` | Probe hidden AOSP Developer Options & Wireless Debugging intents/fragments (`--launch` optional) |
| `spacepro wireless bootstrap` | `[W]` | 3-second USB bootstrap: `adb tcpip 5555` + `spacepro-sshd` (`:2222`) + `tailcat` + `pico-cli device connect` + optional sanitized `--flclash-profile` |
| `spacepro wireless tls-enable` | `[W]` | Enable Android 16 Wireless Debugging (`adb_wifi_enabled=1`, `service.adb.tls.port`) and inspect `adb mdns services` |
| `spacepro wireless status` | `[R]` | Inspect headset Wi-Fi band, ADB TCP/TLS ports, `spacepro-sshd`, `tailcat`, and mDNS services |
| `spacepro wireless ssh` | `[W]` | Connect to rootless `spacepro-sshd` (`:2222`) over LAN or ADB USB forward |
| `spacepro wireless tailcat-shell` | `[W]` | Open P2P WireGuard `tailcat` SSH/SFTP shell (coexists with FlClash single-`VpnService`) |
| `spacepro wireless reverse-tunnel` | `[W]` | Expose host services to the headset via `adb reverse` or outbound `ssh -R` |
| `spacepro xr openxr-probe` | `[R]` | Inspect `/vendor/etc/openxr/1/active_runtime.json`, XR packages, and 170 runtime extensions |
| `spacepro xr app-function <list\|run>` | `[R/W!]` | Safety-tiered wrapper (`safe` / `modify` / `high_risk`) over PICO OS 6's 294 App Functions (blocks `pico_connect.stop_streaming`) |
| `spacepro xr webspatial-dev` | `[W]` | Serve local WebSpatial app with `adb reverse` and launch via `pico-cli url launch` |
| `spacepro xr perfetto` | `[W]` | Record Perfetto XR traces via `pico-cli perf trace record` |
| `spacepro xr workspace <preset>` | `[W]` | Apply `coding`, `meeting`, `focus`, or `recall` window presets via `worldspace.set_window_*` |
| `spacepro xr dock-status` | `[R]` | Inspect DP / HDMI / USB-C external video dock channels (`DP_IN0` / `DP_IN1`) |
| `spacepro system root-check` | `[R]` | Read-only audit of `ro.boot.flash.locked`, vbmeta/AVB, SELinux, A/B slots, and Gunyah AVF (`--require-unlocked` exits `6`) |
| `spacepro system sensors` | `[R]` | Safe read-only probe of 12 cameras + 1 dToF (`SensorTest getcaminfo`), HDR, and 72–90 Hz display modes |
| `spacepro system phantom-fix` | `[W!]` | Set Android 16 `max_phantom_processes=2147483647` so background `sshd`/`tailcat` survive (`--confirm`) |
| `spacepro system audio-doctor` | `[R]` | Diagnose stuck `STREAM_MUSIC` mute/`remote_submix`, DualSense USB-C audio hijack, and headset mic echo splits |
| `spacepro system preflight` | `[R]` | Verify PICO Store / Space Program 2026 release gates (`--apk` 16 KB ELF + `arm64-v8a`, `--icon-bg` PXRC-R1001 opaque 1024×1024 inscribed circle, Vibe Lab `--wide-poster`/`--square-poster`) |
| `spacepro system support-bundle` | `[R]` | Generate an always-redacted diagnostic `.zip` bundle with SHA-256 `manifest.json` |
| `spacepro cast flv-start` | `[W]` | Wake `:3342/api/cast_initiative` for 4K HTTP-FLV over `--transport usb\|wifi`, print OBS setup, warn on 2.4 GHz |
| `spacepro cast camera` | `[W]` | Launch `scrcpy` VST feed with hard-enforced `--no-audio` (`STREAM_MUSIC` guard) |
| `spacepro cast spatial-shot` | `[W]` | Capture spatial view via `pico-cli capture --spatial`, `spatial-cast`, or `adb` |
| `spacepro cast obs-doctor` | `[R]` | Read-only check for OBS `.sentinel` locks, macOS Local Network privacy, OBS `33.0.3` `SetVideoSettings` crash guard, and `PDC`/`PICO Connect` mutex (`--strict`) |
| `spacepro gaming audit` | `[R]` | Audit kernel HID (`hid_playstation`/`xpad`/`nintendo`), DualSense/Xbox/Switch keylayouts, and USB-C UVC host |
| `spacepro gaming install` | `[W]` | Fetch official GitHub Release gaming APKs with `--dry-run`, host compatibility tags (`artemis`=Apollo/Sunshine, `wivrn`=Linux host only), SHA-256 verification, and `PXPlay` DualSense OTG guide |
| `spacepro gaming controller-check` | `[R]` | Detect DualSense USB-C `STREAM_MUSIC` hijack and Switch Pro BT SSR/Accessibility latency |
| `spacepro gaming uvc-check` | `[R]` | Inspect MS2130 USB 3.0 (`YUY2` 248.8 MB/s) vs USB 2.0 (`MJPEG` 1080p60) UVC speed + Switch 1080p EDID tip |
| `spacepro mac watch-check` | `[R]` | Strictly read-only audit of Apple Watch Auto Unlock, 1Password Watch/`op`/SSH Agent, `/etc/pam.d/sudo_local`, and iPhone Mirroring Secure Enclave boundaries |
| `spacepro mac keepawake` | `[W]` | Poll Space Pro `mProximityPositive` every 20s and hold `caffeinate -diu -t 45`; releases immediately when doffed |
| `spacepro captions <status\|speakers\|enroll\|stream\|run>` | `[R/W]` | Connect to or launch `holovoice-daemon` (`:9488`, WS/SSE/NDJSON) for live speaker-attributed MR captions (`demo\|openai\|doubao\|local`) |
| `spacepro schema [subcmd]` | `[R]` | Output complete machine-readable CLI schema, flags, safety tiers, and exit codes |
| `spacepro skill export` | `[R]` | Emit compact `<1000`-token `SKILL.md` (`--target claude-code\|codex\|antigravity\|cursor\|all`) |
| `spacepro mcp serve` | `[R]` | Run thin stdio JSON-RPC 2.0 MCP server (`--readonly` default, or `--allow-write`) |

---

## Automated Spatial UI Linter & Ergonomics Tokens

`tools/spatial-lint/` is a zero-dependency Node.js (`>= 18`) static analyzer encoding **27 rules** across WebSpatial React (`src/`, `*.webmanifest`, CSS, HTML), Kotlin Spatial Compose (`*.kt`, `AndroidManifest.xml`, `build.gradle.kts`), and Android release binaries:

- **Official PICO Counterexamples (`CE-001`–`CE-016`)**: Bans `#fff`/`#000` opaque slabs in favor of Cloud Crystal glass, catches thin/sub-readable fonts, dual stacked headers (`CE-004`), unbacked `Form.Volumetric` 2D slabs, missing modal close lifecycles (`CE-011`), overcrowded workspace rails (`CE-012`), clickable `<div>`/`Box` redraws (`CE-010`), and low-contrast dark button fills (`CE-014`).
- **visionOS -> PICO OS 6 Ergonomics (`SP-*`)**: Enforces `"xr_main_scene"` + `"baseplate_visibility": "hidden"` (`SP-MANIFEST-*`), flags `autoFocus` keyboard ambushes (`SP-A11Y-001`), `<60px`/`60dp` hit targets (`SP-ERG-001`), `<16px`/`<24px` destructive spacing (`SP-ERG-002`), and hover-audio/layout-jump spam (`SP-ERG-003`).
- **Binary & Store Redlines**: Pure Node binary parsers verify `arm64-v8a`-only `useLegacyPackaging = false` (`SP-ANDROID-002`), ELF64 `PT_LOAD` **16 KB page alignment** (`0x4000`, `SP-ELF-16K`), **PXRC-Package-R1001** `1024×1024` icon background **100% opaque inscribed circle (`alpha === 255`)** (`SP-PXRC-R1001`), and Vibe Lab poster dimensions (`SP-VIBELAB-001`).

Both [`examples/webspatial-react/`](examples/webspatial-react/) and [`examples/spatial-compose-kotlin/`](examples/spatial-compose-kotlin/) ship drop-in **Spatial Ergonomics Token** modules (`spatial-tokens.css` / `spatialTokens.ts` and `SpatialTokens.kt`) implementing `>=60dp/px` targets, `>=16dp/px` gaps, `>=24dp/px` destructive spacing, collapsed leading vertical rails, single bottom pill ornaments, and `initScene()` / `Subwindow` multi-window layouts.

```bash
npm --prefix tools/spatial-lint test
node tools/spatial-lint/cli.mjs --strict examples/
```

---

## Companion Spatial Projects

| Project | Purpose | Integration with `pico-space-pro-kit` |
| :--- | :--- | :--- |
| [**`Boulea7/netsight-mr`**](https://github.com/Boulea7/netsight-mr) | Mixed-Reality Device Profiler, Optics Reticle, Bézier Data Tether & Tiered Signal Action Deck (`Kotlin Spatial Compose` + `WebSpatial React 2.0` + Go `netdeck-bridge` on `:9477`) | Tested with `tools/spatial-lint`, preflight-checked via `spacepro system preflight`, and cast/tunneled over `spacepro wireless` / `cast flv-start` |
| [**`Boulea7/holovoice-xr`**](https://github.com/Boulea7/holovoice-xr) | Real-Time Spatial Per-Speaker Live Subtitles, Galgame MR Captions, Feishu-Calm Transcript Drawer & Speaker Diarization (`Go holovoice-daemon` `:9488` + `OpenAI Realtime` / `Doubao SAUC v3` / `sherpa-onnx` + `Spatial Compose` + `WebSpatial`) | Directly consumed by `spacepro captions <run\|status\|speakers\|enroll\|stream>` and verified against `tools/spatial-lint` |

---

## Documentation Index (13 Field Guides)

### Flagship Guides (New)

| Document | Coverage |
| :--- | :--- |
| [`docs/CONTESTS_AND_AWARDS.md`](docs/CONTESTS_AND_AWARDS.md) | **PICO Space Program 2026 CN** (`spaceprogram-cn.picoxr.com`), **Global "Build with AI" Devpost**, Vibe Lab, Store Early Access, 10-point 100/100 Award Rubric, employee COI boundaries, and per-project elevation playbooks |
| [`docs/VISIONOS_MIGRATION_AND_PITFALLS.md`](docs/VISIONOS_MIGRATION_AND_PITFALLS.md) | **visionOS 1–27** teardowns (12 apps), quantified Cloud Crystal "简洁、优雅、大气" specs, 12 real Vision Pro post-launch pitfalls mapped to Space Pro engineering fixes, and Pre-Ship Checklist |
| [`docs/CONTROLLERS_AND_TRACKERS.md`](docs/CONTROLLERS_AND_TRACKERS.md) | **PICO Space Controller (6DoF)** + **PICO Motion Tracker & Waist Version** SDKs, OpenXR action paths (`XR_BD_*`/`XR_PICO_*`), 24-joint `BodyTrackerRole`, HyperSense `50–500 Hz` haptics, 5-tier fallback ergonomics, and Day-1 hardware runbook |
| [`docs/WIRELESS_AND_NETWORKING.md`](docs/WIRELESS_AND_NETWORKING.md) | **4-layer locked-build wireless persistence** (USB `tcpip 5555` -> Wireless Debugging TLS intents -> `spacepro-sshd` `:2222` -> `tailcat`/`ssh -R` + FlClash VPN), `max_phantom_processes` fix, 5/6 GHz vs 2.4 GHz diagnostics, and OBS 4K HTTP-FLV |
| [`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](docs/MAC_WATCH_1PASSWORD_UNLOCK.md) | **Zero-bypass Mac × Apple Watch × 1Password** workflow while wearing Space Pro: Watch Auto Unlock, `op` CLI & SSH Agent Secure Enclave, `/etc/pam.d/sudo_local`, `mProximityPositive`-synced `caffeinate`, and iPhone Mirroring Face ID boundaries |

### Core Hardware, Tooling & Store Reference

- [`docs/SPATIAL_DEV_ROUTES.md`](docs/SPATIAL_DEV_ROUTES.md) — Unity C# (`6.3.2` + Spatial Adapter `6.3.0`), Spatial Compose Kotlin (`6.3.4`), WebSpatial React (`@webspatial/react-sdk@2.0.0`), Chromium M138 WebXR, and Native OpenXR comparison & quickstarts
- [`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md) — Real-device display/HDR modes, 12+1 camera & dToF topology, 170 OpenXR runtime extensions, built-in ADB diagnostic binaries, and Android 16 `Gunyah` AVF boundaries
- [`docs/APP_FUNCTIONS_CATALOG.md`](docs/APP_FUNCTIONS_CATALOG.md) — Full sanitized on-device inventory of all **294** PICO OS 6 App Functions across **14** system packages with safety tiers
- [`docs/TOOLCHAIN_AND_WORKFLOWS.md`](docs/TOOLCHAIN_AND_WORKFLOWS.md) — `PDC 1.5.1`, `@picoxr/pico-cli@1.0.0`, rootless `spacepro-sshd` / `tailcat`, OBS native 4K HTTP-FLV, Tailscale vs FlClash coexistence, and `scrcpy --no-audio` rules
- [`docs/DISTRIBUTION_AND_STORE.md`](docs/DISTRIBUTION_AND_STORE.md) — Packaging, sideloading, `WebRouterActivity`, `arm64-v8a` + 16 KB ELF alignment, `PXRC-Package-R1001` layered icons, Vibe Lab (`pico-release-cli-cn`), and `CE-001`–`CE-016`
- [`docs/ECOSYSTEM_AND_REVIEWS.md`](docs/ECOSYSTEM_AND_REVIEWS.md) — Launch specs comparison, creator & XR media coverage index (including Geekerwan `BV1KJkvzvEfP`), and official GitHub repo directory
- [`docs/PLAYSTATION_AND_BEYOND_VISION.md`](docs/PLAYSTATION_AND_BEYOND_VISION.md) — PlayStation Remote (`Artemis`/`Chiaki`/`PXPlay`), DualSense HID kernel map, MS2130 USB-C UVC capture, and Space Pro capabilities beyond Vision Pro
- [`docs/IDEAS.md`](docs/IDEAS.md) — Geek workflow ideas & platform boundary notes

---

## Quick Start

### 1. Build & Verify Locally

```bash
# Build native host `bin/spacepro` + device `bin/spacepro-sshd-arm64`
make build

# Cross-compile darwin/arm64, linux/arm64, linux/amd64 + spacepro-sshd-arm64
make build-all

# Run Go vet & race tests, spatial-lint unit tests + strict examples check, bash syntax, Swift/Python checks
make test

# Run pre-commit zero-leak audit
make audit
```

### 2. Three-Second Untethered Wireless Bootstrap

```bash
# Preview every step before touching the headset
./bin/spacepro wireless bootstrap --dry-run

# Plug USB-C briefly -> enable Wi-Fi ADB + spacepro-sshd (:2222) + tailcat + pico-cli Wi-Fi
./bin/spacepro wireless bootstrap --confirm
./bin/spacepro doctor
```

Or use the shell helpers directly (`make bootstrap-ssh`, `make bootstrap-tailcat`, `make wireless-bootstrap`, `make probe`).

### 3. Export Compact Agent Skill or Start Thin MCP Server

```bash
# Install compact SKILL.md (<1000 tokens) into Antigravity / Claude Code / Codex / Cursor
./bin/spacepro skill export --target antigravity > ~/.gemini/antigravity/skills/spacepro/SKILL.md

# Or load the checked-in repository skill directly: skills/spacepro/SKILL.md
# Start read-only stdio JSON-RPC 2.0 MCP server:
./bin/spacepro mcp serve --readonly
```

### 4. All Make Targets

```text
make build              Build host bin/spacepro and device bin/spacepro-sshd-arm64
make build-all          Cross-compile spacepro (darwin/arm64, linux/arm64, linux/amd64) + spacepro-sshd-arm64
make build-spacepro     Build host bin/spacepro
make build-sshd         Cross-compile bin/spacepro-sshd-arm64 (linux/arm64)
make build-tailcat      Clone & cross-compile bin/tailcat-linux-arm64 (linux/arm64)
make build-cast         Compile macOS spatial-cast binary (bin/spatial-cast)
make lint-spatial       Run spatial-lint --strict against examples/
make test               Run go vet, go test -v -race, spatial-lint tests, bash -n, swiftc, and py_compile
make audit              Run zero-leak security audit (scripts/zero-leak-audit.sh)
make bootstrap-ssh      Build, push, start, and verify spacepro-sshd over ADB
make bootstrap-tailcat  Build, push, and start WireGuard P2P tailcat SSH+SFTP
make wireless-bootstrap Configure TCP ADB, Wi-Fi SSH/tailcat, pico-cli Wi-Fi, and optional sanitized FlClash sync
make install-tailscale  Download and sideload official Tailscale universal APK
make install-flclash    Download and sideload FlClash Android APK (arm64-v8a)
make gaming-check       Inspect PlayStation/Xbox/Switch HID, keylayouts, and verified gaming APKs
make probe              Print device hardware, spatial displays, AVF, and TCP ports
make openxr-probe       Inspect active OpenXR manifest, XR packages, and extensions
make root-check         Inspect bootloader lock, verified boot, SELinux, and A/B slots
make serve-webxr        Serve starter WebXR/WebSpatial demo and open on headset
make clean              Remove build binaries from bin/
```

---

## Repository Layout

| Path | Role |
| :--- | :--- |
| [`cmd/spacepro/`](cmd/spacepro/main.go) & [`internal/`](internal/) | `spacepro` Go Super-CLI (`cli`, `adb`, `wireless`, `xr`, `system`, `cast`, `gaming`, `mac`, `captions`, `schema`, `mcp`) |
| [`cmd/spacepro-sshd/`](cmd/spacepro-sshd/main.go) | Rootless Ed25519 SSH server (`linux/arm64`, `/data/local/tmp`) |
| [`tools/spatial-lint/`](tools/spatial-lint/README.md) | Zero-dependency Node.js Spatial UI & Store compliance linter (`CE-001`–`CE-016`, `SP-*`, 16 KB ELF, R1001) |
| [`tools/spatial-cast/`](tools/spatial-cast/spatial_cast.swift) | macOS HTTP MJPEG/JPEG server wrapping `adb exec-out screencap --spatial` |
| [`skills/spacepro/SKILL.md`](skills/spacepro/SKILL.md) | Compact `<1000`-token coding-agent skill manifest |
| [`examples/`](examples/) | Upgraded `webspatial-react` & `spatial-compose-kotlin` token kits + `webxr-webspatial`, `unity-spatial`, `spatialml-litert`, `openxr-native` |
| [`scripts/`](scripts/) | 14 executable Bash automation, gaming APK, workspace, audio, stay-awake, and zero-leak audit scripts |
| [`docs/`](docs/) | 13 public, zero-leak PICO Space Pro / PICO OS 6 engineering guides |

---

## Security & Zero-Leak Notes

- `authorized_keys`, host keys (`ssh_host_*`), build outputs (`bin/`, `dist/`), and logs are excluded via [`.gitignore`](.gitignore) and are never committed.
- Run `make audit` (`scripts/zero-leak-audit.sh`) before every commit to catch device serials (`PB3110...`), RFC1918 LAN IPs, Tailscale CGNAT IPs, API tokens, or SSH private/public keys.
- `spacepro` defaults to redacting serials, LAN/Tailscale IPs, Bearer tokens, API keys, and internal URLs in both TTY and JSON/support-bundle output.
- Never run untrusted listeners on open public Wi-Fi; keep `authorized_keys` restricted to your own hardware keys and prefer `adb forward` (`127.0.0.1`) or WireGuard (`tailcat` / Tailscale).

## License

MIT — see [`LICENSE`](LICENSE).
