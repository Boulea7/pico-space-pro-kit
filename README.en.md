<p align="center">
  <a href="README.md">简体中文</a> · <strong>English</strong> (current)
</p>

<p align="center">
  <a href="examples/echo-garden/README.md">
    <img src="docs/media/echo-garden-play.webp" alt="Echo Garden — an original offline spatial music garden shipped with this kit" width="900" />
  </a>
</p>

<p align="center"><small>Hero frame: <a href="examples/echo-garden/README.md">Echo Garden</a>, one of the original, license-clean spatial examples in <a href="examples/">examples/</a>. Prebuilt binaries and Release assets are on <a href="https://github.com/Boulea7/pico-space-pro-kit/releases">Releases</a>.</small></p>

# PICO Space Pro Kit

**Agent-First engineering toolkit and December 2026 field bible for PICO Space Pro** (retail locked firmware, model `B3110` / Qualcomm `SM8850P` + PICO Luna / PICO OS `6.3.0`–`6.3.1` / Android 16): a static Go `spacepro` super-CLI with a dynamically derived stdio MCP server, a 4-layer rootless wireless bridge (`spacepro-sshd` + `tailcat` loopback), a zero-polling macOS CoreAudio mic guard and wear-linked keep-awake, the 30-rule `spatial-lint` static analyzer, spatial example apps, and a sanitized bilingual knowledge base covering launch-to-week-2 hardware, accessories, ecosystem tools, Apple Watch bridging, and 40 structured pitfalls.

Every capability runs on the official hardware-locked retail state (`ro.boot.flash.locked=1`); **unlocking the Bootloader or rooting the headset is never required**, and this project provides no unlock or exploit tooling.

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green" alt="License: MIT" /></a>
  <a href="https://github.com/Boulea7/pico-space-pro-kit/releases"><img src="https://img.shields.io/github/v/release/Boulea7/pico-space-pro-kit?label=Release" alt="Release" /></a>
  <a href="https://github.com/Boulea7/pico-space-pro-kit/actions/workflows/ci.yml"><img src="https://github.com/Boulea7/pico-space-pro-kit/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI" /></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go" alt="Go 1.24+" /></a>
  <a href="tools/spatial-lint/package.json"><img src="https://img.shields.io/badge/Node-18%2B-339933?logo=node.js" alt="Node 18+" /></a>
  <a href="docs/MCP_TOOL_COUNTS.md"><img src="https://img.shields.io/badge/MCP-Dynamic%20Catalog%20(See%20Ledger)-6E40C9?logo=modelcontextprotocol" alt="MCP Tool Ledger" /></a>
</p>

## Table of Contents

- [What's New in the Dec 15, 2026 Knowledge Base](#whats-new-in-the-dec-15-2026-knowledge-base)
- [30-Second Quick Start](#30-second-quick-start)
- [Capability Matrix](#capability-matrix)
- [Architecture and Connectivity](#architecture-and-connectivity)
- [Ecosystem Gallery](#ecosystem-gallery)
- [Documentation Map](#documentation-map)
- [FAQ Highlights](#faq-highlights)
- [Contributing & Security](#contributing--security)
- [License](#license)

---

## What's New in the Dec 15, 2026 Knowledge Base

- **[Launch-to-Week-2 Community Intelligence & 20-Item Fact-Check](docs/COMMUNITY_INTELLIGENCE_202612.md)**: OS `6.3.1` retail baseline, OS `6.4.0` beta (`Dec 21`) / GA (`Jan 6, 2027`), Official Connect Dock (`early Jan 2027`), confirmed official platform boundaries (raw camera closed, Doubao `AppFunctions` first-party only, Linux subsystem not yet open), 6-dimension real-world evaluation, head-to-head verdict, and 20 debunked rumors (UFS 3.1, Widevine L3 retail, 3 active fans, 36 W screen-on vs 100 W screen-off, VST ~35 PPD + VAC + left-eye autofocus, AMD DP-PCVR beta, etc.).
- **[Accessories, Cables, Docks & Hardware Matrix](docs/ACCESSORIES_AND_HARDWARE_MATRIX.md)**: Tested cables (AMVR LC6 36 W USB-only, Ugreen L701, Baseus USB4, TB5 coax), DP-PCVR 3-in-1 caveats, powered HDMI-to-C adapters (ULT-unite cable warning), Switch 2 compatibility (GUERMOK / Switch 2 Dock / VITURE Pro Mobile Dock), ZEISS magnetic Rx lens QR calibration & fast channels, Quest 3 / PICO 4U cases, MakerWorld 3D-printed mods, Smartype vs Motion Tracker conflict, and official spare-parts repair pricing.
- **[30+ Open-Source Tools & Unbuilt Ecosystem Opportunities](docs/ECOSYSTEM_TOOLS_AND_IDEAS.md)**: Curated directory of 30+ public repos (`Reality NAS Player`, `Astra Player`, `FNTV-PSP`, `pico-connect-linux`, `PICO-Desktop-HDR-Fix`, `FaceGaze Bridge`, `TypeRemote`, `pico-phone-mirror-android`, `GStoreCN`, `PLyx`/`Qualyx`, `PinchDrop_PSP`, etc.) plus prioritized **UNBUILT** market gaps for indie builders and PICO Space Program 2026 (`Dec 19` CN cutoff / `Feb 1, 2027` Global Devpost).
- **[Apple Ecosystem & Apple Watch Bridge Guide](docs/APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md)**: Zero-jailbreak architecture linking Mac, iPhone, and Apple Watch with PICO Space Pro while respecting watchOS `CBPeripheralManager` and Apple TN3135 boundaries.
- **[Structured Pitfalls Registry (`PIT-001`–`PIT-040`)](docs/pitfalls/registry.yaml)** & updated **[Field Defects & Pitfalls Registry](docs/PITFALLS_AND_HARDWARE_BUGS.md)** + **[Vibe Lab Cloud-Build Rules](docs/DISTRIBUTION_AND_STORE.md)** + **[Public Roadmap](docs/TODO_ROADMAP.md)**.

---

## 30-Second Quick Start

**Host support**: `spacepro` runs on macOS 13+ (Apple Silicon / arm64) and Linux (`x86_64`, `arm64`). On Windows, run the CLI inside WSL2 alongside official PICO Connect (`v20.6.7.8`).

**Required tools**: Android Platform Tools (`adb`). CoreAudio mic guard and LaunchAgent keep-awake are macOS-only; Node.js 18+ is only needed for `spatial-lint`. Building from source requires Go 1.24+ and `make`.

### Option A: One-command installer (`install.sh`) or Release binary

```bash
# Preview installer first (no downloads, no writes)
./install.sh --dry-run
# Install verified SHA-256 release binary to ~/.local/bin/spacepro
./install.sh
```

Or download directly from [Releases](https://github.com/Boulea7/pico-space-pro-kit/releases), verify against `SHA256SUMS.txt`, and run `spacepro doctor`.

### Option B: Build from source

```bash
git clone https://github.com/Boulea7/pico-space-pro-kit.git
cd pico-space-pro-kit
make build                   # builds bin/spacepro and device-side bin/spacepro-sshd-arm64
./bin/spacepro --version
./bin/spacepro doctor        # read-only audit: ADB, Wi-Fi band, toolchain, conflicts, Mac readiness
```

Bootstrap permanent rootless wireless parity once over a full-featured USB-C cable (note: the stock 60 W charging cable is USB 2.0 only):

```bash
./bin/spacepro system phantom-fix --confirm     # prevent Android 16 SIGKILL of background daemons
./bin/spacepro wireless bridge-install --confirm
./bin/spacepro wireless up --confirm
./bin/spacepro wireless doctor                  # verify loopback ports, SSH alias & zero UsbFfs overwrite
```

### Wire `spacepro` to any MCP client (Claude Code, Codex, Cursor, Antigravity, Gemini)

```bash
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --dry-run
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --confirm
```

`spacepro mcp serve` defaults to `--readonly` and dynamically derives its full tool catalog from the Cobra command tree. Always inspect live counts with `./bin/spacepro mcp tools --json` (read-only) and `./bin/spacepro mcp tools --allow-write --json` (full catalog), or check the generated per-group ledger at [`docs/MCP_TOOL_COUNTS.md`](docs/MCP_TOOL_COUNTS.md).

For zero-experience AI Agent setup, see [`skills/spacepro-zero-to-hero/SKILL.md`](skills/spacepro-zero-to-hero/SKILL.md) and [`docs/AGENT_ONBOARDING_PLAYBOOK.md`](docs/AGENT_ONBOARDING_PLAYBOOK.md). The authoritative CLI/MCP contract, exit codes `0..6`, and safety guardrails live in [`skills/spacepro/SKILL.md`](skills/spacepro/SKILL.md).

---

## Capability Matrix

| Domain | Entry Commands | Key Verified Capabilities (Dec 2026) | Documentation |
| :--- | :--- | :--- | :--- |
| **CLI + stdio MCP** | `spacepro`, `mcp serve`, `mcp install` | Dynamically derived MCP catalog (`--readonly` default, `--allow-write` opt-in), `--json`/`--ndjson` redacted envelopes, exit codes `0..6`, concurrent stdio timeouts & per-device write locks | [SKILL contract](skills/spacepro/SKILL.md) · [MCP Ledger](docs/MCP_TOOL_COUNTS.md) |
| **Rootless Wireless Bridge** | `wireless bootstrap/up/status/doctor/watch` | Port map `5555→15555`, `2222→12222`, `3342→13342`; `tailcat` WireGuard P2P (`~6.96 ms` LAN UDP); RFC 4254 `ssh -R` avoiding `UsbFfs` wipe; multi-ADB-server discovery (`5037`/`5038`) | [Wireless & Networking](docs/WIRELESS_AND_NETWORKING.md) |
| **Device QA, Build & Acceptance** | `device snapshot/diff/ready`, `app *`, `apk preflight`, `system apk-audit/smoke`, `xr wake-shot/soak-report` | Repeatable device baselines, PNG sentinel capture guards, 16 KB ELF + `R1001` icon + signer audits, 30-min soak reports, declarative `recipe` runner & `docs search/check-links` | [Device QA CLI](docs/DEVICE_QA_CLI.md) · [App Lifecycle](docs/APP_LIFECYCLE.md) · [APK Audit](docs/APK_AUDIT.md) |
| **Cast, Capture & Media Gate** | `cast flv-start/flv-check/measure/accept/obs-doctor`, `media *`, `qa *` | Native 4K HTTP-FLV (`:3342`), `scrcpy --no-audio` guard, FFmpeg frame-delta/PTS verification, OBS `33.0.3` diagnostics, Vision OCR pixel-privacy gate, and declarative evidence gallery | [Cast Measure & Accept](docs/CAST_MEASURE_ACCEPT.md) · [Media Gate](docs/MEDIA_GATE.md) · [QA Gallery](docs/QA_GALLERY.md) |
| **macOS Mic Guard & Apple Bridge** | `mac audio-guard`, `mac watch-check`, `mac keepawake`, `mac display-check/connect-doctor` | Zero-polling Swift CoreAudio LaunchAgent defeating `ps_server` USB mic hardware mute; Apple Watch Auto-Unlock audit & wear-driven `caffeinate` with USB-unplug failover | [Apple & Watch Bridge](docs/APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md) · [Watch/1Password Guide](docs/MAC_WATCH_1PASSWORD_UNLOCK.md) |
| **Spatial UI Linter** | `node tools/spatial-lint/cli.mjs --strict examples/` | 30 zero-dependency rules (`CE-001`–`CE-016`, `SP-*`, 16 KB ELF, `PXRC-Package-R1001`, WebSpatial `app.webmanifest`, Vibe Lab assets) | [spatial-lint](tools/spatial-lint/README.md) |
| **Offline AI & Sideloading** | `offline probe/tunnel/sideload` | Verified `B3110` RAM/UFS/FastRPC/OpenCL baseline, GMS-free `sherpa-onnx v2.0.3` (`ORT>=1.24.4`), split-APK install with 16 KB ELF pre-check | [Offline AI & Air-Gap](docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) · [SM8850P Benchmarks](docs/SM8850P_OFFLINE_BENCHMARKS.md) |
| **Zero-Leak Repo Gate** | `repo audit/ship`, `redact`, `scripts/zero-leak-audit.sh` | Native secret/serial/RFC1918/CGNAT/home-path auditor, streaming redactor, and gated pre-publish plan | [Repo Audit & Ship](docs/REPO_AUDIT_AND_SHIP.md) |

---

## Architecture and Connectivity

Between your macOS/Linux host (plus AI Agents) and the locked retail headset, the kit establishes a 4-layer rootless transport where host bridge ports bind strictly to `127.0.0.1` (bypassing macOS Local Network privacy blocks) and reverse tunnels forward companion services safely without `UsbFfs` overwrites:

| Service | Device Port | Mac Loopback Entry |
| :--- | :--- | :--- |
| ADB (`tcpip` wireless debugging) | `:5555` | `127.0.0.1:15555` |
| `spacepro-sshd` (RFC 4254 `ssh -R`) | `:2222` | `127.0.0.1:12222` |
| PicoCast HTTP-FLV (`3840×2160@30`) | `:3342` | `127.0.0.1:13342` |

<p align="center">
  <img src="docs/media/diagrams/wireless-bridge.svg" alt="PICO Space Pro rootless wireless bridge topology" width="100%" />
</p>

See also the [system architecture diagram](docs/media/diagrams/architecture.svg), [agent workflow diagram](docs/media/diagrams/agent-workflow.svg), and [`docs/WIRELESS_AND_NETWORKING.md`](docs/WIRELESS_AND_NETWORKING.md).

---

## Ecosystem Gallery

| Companion App | Purpose | GitHub |
| :--- | :--- | :--- |
| **NetSight MR** | Multi-protocol MR LAN scanner, smart-home control (HA / Matter / Mi Home / TV / ONVIF / SSH) & stream deck (`:9477`) | [Boulea7/netsight-mr](https://github.com/Boulea7/netsight-mr) |
| **HoloVoice XR** | 100% offline ARM64 3D speaker-anchored bilingual subtitles (`sherpa-onnx v2.0.3` + `HY-MT1.5-1.8B`, `:9488`) | [Boulea7/holovoice-xr](https://github.com/Boulea7/holovoice-xr) |
| **GazeDrop XR** | Gaze-lock LAN AirDrop & consent-gated `.agctx.json` Agent context capsules (`:9499`) | [Boulea7/gazedrop-xr](https://github.com/Boulea7/gazedrop-xr) |
| **Neon Coaster XR** | Dual-world WebXR VR/MR roller coaster (*Rainline City* & *Arcane Castle Express*) with offline APK | [Boulea7/neon-coaster-xr](https://github.com/Boulea7/neon-coaster-xr) |
| **Pico Photo Portal** | Phone-photo to 3D Gaussian Splatting MR pickup using distributable open-weight depth models | [Boulea7/pico-photo-portal](https://github.com/Boulea7/pico-photo-portal) |

For 30+ broader community open-source tools and high-value unbuilt project ideas, see [`docs/ECOSYSTEM_TOOLS_AND_IDEAS.md`](docs/ECOSYSTEM_TOOLS_AND_IDEAS.md). Note that **OpenLark**, **Persona**, and **Buffin** are private/local companion projects not hosted publicly on GitHub; this kit is 100% self-contained without them.

---

## Documentation Map

| Area | Key Documents |
| :--- | :--- |
| **Dec 2026 Field Intelligence & Hardware** | [Community Intelligence & 20-Item Fact-Check](docs/COMMUNITY_INTELLIGENCE_202612.md) · [Accessories & Hardware Matrix](docs/ACCESSORIES_AND_HARDWARE_MATRIX.md) · [Ecosystem Tools & Unbuilt Ideas](docs/ECOSYSTEM_TOOLS_AND_IDEAS.md) · [Public Roadmap](docs/TODO_ROADMAP.md) |
| **Pitfalls & Diagnostics** | [Field Defects & Pitfalls Registry](docs/PITFALLS_AND_HARDWARE_BUGS.md) · [Structured YAML Registry (`PIT-001`–`PIT-040`)](docs/pitfalls/registry.yaml) · [Developer Field Notes](docs/DEVELOPER_FIELD_NOTES.md) · [Bug Reports Ledger](docs/BUG_REPORTS.md) · [Mac Connect Doctor](docs/MAC_CONNECT_DOCTOR.md) |
| **Apple Ecosystem & Mac Streaming** | [Apple Ecosystem & Watch Bridge](docs/APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md) · [Mac × Watch × 1Password Unlock](docs/MAC_WATCH_1PASSWORD_UNLOCK.md) · [Mac Three-Display Field Report](docs/MAC_THREE_DISPLAY_FIELD_REPORT.md) · [Mac Display Check](docs/MAC_DISPLAY_CHECK.md) |
| **Onboarding, CLI & QA** | [Agent Onboarding Playbook](docs/AGENT_ONBOARDING_PLAYBOOK.md) · [Toolchain & Workflows](docs/TOOLCHAIN_AND_WORKFLOWS.md) · [Device QA CLI](docs/DEVICE_QA_CLI.md) · [Device Snapshot](docs/DEVICE_SNAPSHOT.md) · [Recipes & Offline Docs Search](docs/RECIPES.md) · [Device Acceptance Spec](docs/DEVICE_ACCEPTANCE_SPEC.md) · [DoD Quality Gate](docs/DOD_QUALITY_GATE.md) |
| **Wireless, Offline AI & Gaming** | [Wireless & Networking](docs/WIRELESS_AND_NETWORKING.md) · [Offline AI & Air-Gap Workflows](docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) · [Offline OS 6 Matrix](docs/OFFLINE_OS6_MATRIX.md) · [SM8850P Benchmarks](docs/SM8850P_OFFLINE_BENCHMARKS.md) · [PlayStation & Beyond Vision](docs/PLAYSTATION_AND_BEYOND_VISION.md) |
| **Spatial Dev, Store & Contests** | [Spatial Dev Routes](docs/SPATIAL_DEV_ROUTES.md) · [Distribution, Vibe Lab & Store](docs/DISTRIBUTION_AND_STORE.md) · [Contests & Awards (Space Program 2026)](docs/CONTESTS_AND_AWARDS.md) · [visionOS Migration](docs/VISIONOS_MIGRATION_AND_PITFALLS.md) · [App Functions Catalog (294)](docs/APP_FUNCTIONS_CATALOG.md) · [Controllers & Trackers](docs/CONTROLLERS_AND_TRACKERS.md) · [IP Rename Map](docs/IP_RENAME_MAP.md) |
| **References & Community Intake** | [FAQ (24 Questions)](docs/FAQ.md) · [Bilingual Glossary](docs/GLOSSARY.md) · [Community Findings Intake](findings/README.md) · [Submit Your Findings](docs/community/SUBMIT_YOUR_FINDINGS.md) |

---

## FAQ Highlights

- **Do I need Root?** No. Retail `B3110` is hardware-locked and every kit feature runs rootless on stock firmware. See [FAQ Q3](docs/FAQ.md#q3).
- **Widevine L1 vs L3 / UFS 3.1 / Cooling Fans?** Retail units currently expose **Widevine L3**, ship **UFS 3.1** storage, and contain **3 active fans** (1 visor + 2 compute box). See [FAQ Q15–Q16](docs/FAQ.md#q15).
- **Why does screen-on charging cap at 36 W?** Screen-on caps at PD `12V/3A` (~36 W, enough for zero drain under load); screen-off/powered-off accepts 90–100 W. See [FAQ Q17](docs/FAQ.md#q17).
- **Why does Switch 2 output a black screen on bare USB-C?** Switch 2 enforces a proprietary vendor dock handshake — use the verified GUERMOK Switch 2 cable, official Switch 2 Dock + powered HDMI-to-C, or VITURE Pro Mobile Dock. See [FAQ Q18](docs/FAQ.md#q18).
- **How do I run all local verification gates?** Run `make test`, `python3 scripts/check_markdown_links.py` (or `./bin/spacepro docs check-links --check-anchors`), and `./scripts/zero-leak-audit.sh`. See [FAQ Q12](docs/FAQ.md#q12).

Read all 24 questions at [`docs/FAQ.md`](docs/FAQ.md).

---

## Contributing & Security

- Read [`CONTRIBUTING.md`](CONTRIBUTING.md), [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md), and the [PR template](.github/PULL_REQUEST_TEMPLATE.md) before submitting PRs.
- Report bugs with the [bug report template](.github/ISSUE_TEMPLATE/bug_report.md), hardware pitfalls via [pitfall form](.github/ISSUE_TEMPLATE/pitfall.yml), or submit real-device notes under [`findings/`](findings/README.md).
- For security vulnerabilities, follow the private reporting instructions in [`SECURITY.md`](SECURITY.md) rather than opening a public issue.

## License

Released under the [MIT License](LICENSE). Citation metadata is available in [`CITATION.cff`](CITATION.cff).
