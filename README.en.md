<p align="center">
  <a href="README.md">简体中文</a> · <strong>English</strong> (current)
</p>

<p align="center">
  <a href="https://github.com/Boulea7/pico-space-pro-kit/releases">
    <img src="docs/media/pico-space-pro-ecosystem-showcase-preview.webp" alt="Neon Coaster XR after the trademark cleanup: the original Rainline City route with neon skyline, elevated track and first-person cockpit" width="900" />
  </a>
</p>

<p align="center"><small>Hero image: the cleaned "Rainline City" route of the public companion repo <a href="https://github.com/Boulea7/neon-coaster-xr">Neon Coaster XR</a> (in-repo WebP; on 2026-12-05 it replaced the v0.3.0 same-source image whose pixels baked in legacy third-party branding; the legacy Release WebP / poster / MP4 assets await rebuild and replacement). Prebuilt binaries and all Release assets are on <a href="https://github.com/Boulea7/pico-space-pro-kit/releases">Releases</a>.</small></p>

# PICO Space Pro Kit

**PICO Space Pro engineering kit**: an Agent-First toolkit for the retail locked firmware of the PICO Space Pro (model `B3110` / Qualcomm `SM8850P` / PICO OS 6 / Android 16) — a Go-written `spacepro` super-CLI with a built-in stdio MCP server, a rootless wireless bridge (a static `spacepro-sshd` plus tailcat P2P), a macOS CoreAudio mic guard and wear-based keep-awake, the `spatial-lint` spatial UI rule engine, seven example stacks, and a bilingual engineering knowledge base. Every capability runs on the official locked device state; **unlocking the Bootloader or Root is not required**, and this project provides no unlock or bypass capability.

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green" alt="License: MIT" /></a>
  <a href="https://github.com/Boulea7/pico-space-pro-kit/releases"><img src="https://img.shields.io/github/v/release/Boulea7/pico-space-pro-kit?label=Release" alt="Release v0.3.0" /></a>
  <a href="https://github.com/Boulea7/pico-space-pro-kit/actions/workflows/ci.yml"><img src="https://github.com/Boulea7/pico-space-pro-kit/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI" /></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go" alt="Go 1.24+" /></a>
  <a href="tools/spatial-lint/package.json"><img src="https://img.shields.io/badge/Node-18%2B-339933?logo=node.js" alt="Node 18+" /></a>
  <a href="skills/spacepro/SKILL.md"><img src="https://img.shields.io/badge/MCP-61%20tools%20%C2%B7%2033%20readonly-6E40C9?logo=modelcontextprotocol" alt="MCP: 61 tools, 33 readonly" /></a>
</p>

## Table of Contents

- [30-Second Quick Start](#30-second-quick-start)
- [Capability Matrix](#capability-matrix)
- [Architecture and Connectivity](#architecture-and-connectivity)
- [Ecosystem Gallery](#ecosystem-gallery)
- [Documentation Map](#documentation-map)
- [FAQ](#faq)
- [Contributing](#contributing)
- [Community and Security](#community-and-security)
- [License](#license)

## 30-Second Quick Start

**Host support**: the CLI runs on macOS 13+ (Apple Silicon / arm64) and Linux (x86_64, arm64). Releases do not ship a native Windows binary: on Windows use WSL2 for the CLI, or use the official PICO Connect together with the [Windows dock runbook](docs/device-field-notes/WINDOWS_DOCK_RUNBOOK.md).

**Required tools**: Android Platform Tools (`adb`); the CoreAudio mic guard and LaunchAgent keep-awake are macOS-only; Node.js 18+ is only needed for `spatial-lint`. Path B (build from source) additionally needs Go 1.24+ and `make` (install Xcode Command Line Tools on macOS).

### Option A: Prebuilt binaries (no Go, recommended for new users)

The v0.3.0 Release ships the CLI for macOS arm64 and Linux x86_64/arm64, the device-side `spacepro-sshd-arm64`, and `SHA256SUMS.txt`:

```bash
mkdir -p ~/spacepro-kit && cd ~/spacepro-kit
BASE=https://github.com/Boulea7/pico-space-pro-kit/releases/download/v0.3.0
# Pick the CLI for your host: the line below is Apple Silicon Mac;
# Linux x86_64 uses spacepro-linux-amd64; Linux arm64 uses spacepro-linux-arm64
curl -fL -o spacepro-darwin-arm64 "$BASE/spacepro-darwin-arm64"
# wireless bootstrap pushes this device-side sshd to the headset: keep it in the
# same directory as the CLI and leave its filename unchanged
curl -fL -o spacepro-sshd-arm64 "$BASE/spacepro-sshd-arm64"
curl -fLO "$BASE/SHA256SUMS.txt"
chmod +x spacepro-darwin-arm64 spacepro-sshd-arm64
# macOS tags downloaded unsigned binaries with a quarantine attribute; remove it
# before the first run (skip this on Linux)
xattr -d com.apple.quarantine spacepro-darwin-arm64 spacepro-sshd-arm64 2>/dev/null || true
shasum -a 256 spacepro-darwin-arm64 spacepro-sshd-arm64   # compare with SHA256SUMS.txt; use sha256sum on Linux
./spacepro-darwin-arm64 --version                          # spacepro version 0.3.0
./spacepro-darwin-arm64 doctor                            # read-only audit: ADB, Wi-Fi band, toolchain, conflicts, Mac readiness
```

The commands below use the source-build path `./bin/spacepro`; prebuilt users replace `./bin/spacepro` with `~/spacepro-kit/spacepro-darwin-arm64` (or `mv spacepro-darwin-arm64 spacepro` and run `./spacepro` — but do not rename or move the sibling `spacepro-sshd-arm64`).

### Option B: Build from source

```bash
git clone https://github.com/Boulea7/pico-space-pro-kit.git
cd pico-space-pro-kit
make build                  # produces bin/spacepro and the device-side bin/spacepro-sshd-arm64
./bin/spacepro --version     # spacepro version 0.3.0
./bin/spacepro doctor        # read-only audit: ADB, Wi-Fi band, toolchain, conflicts, Mac readiness
```

The first wireless bootstrap needs a full-featured USB-C cable (used only for setup; you can unplug afterwards):

```bash
./bin/spacepro wireless bootstrap   # ~3 s over USB: tcpip 5555 + deploy sshd/tailcat
./bin/spacepro wireless status      # ADB/TLS, sshd, tailcat and port status
./bin/spacepro wireless doctor       # loopback bridge, SSH alias and UsbFfs regression checks
```

Connect `spacepro` to any MCP-compatible client (Claude Code, Codex, Cursor, Antigravity, ...). `command` must be the absolute path to the binary:

```json
{
  "mcpServers": {
    "spacepro": {
      "command": "/absolute/path/to/pico-space-pro-kit/bin/spacepro",
      "args": ["mcp", "serve"]
    }
  }
}
```

By default `mcp serve` runs as `--readonly` and exposes 33 read-only tools; set `args` to `["mcp", "serve", "--allow-write"]` to expose all 61 tools (33 read + 28 write; write operations still go through `--dry-run` previews, the `--confirm` gate and exit code 4). Run `./bin/spacepro mcp tools --json` any time to verify the counts.

For the full beginner-to-expert flow (Developer Mode, wireless bridge, mic guard, MCP wiring, companion apps), see the [Zero-to-Hero skill](skills/spacepro-zero-to-hero/SKILL.md) and the [Agent onboarding playbook](docs/getting-started/AGENT_ONBOARDING_PLAYBOOK.md). The authoritative CLI/MCP contract, exit codes 0-6 and the eight safety guardrails live in the [spacepro SKILL](skills/spacepro/SKILL.md).

## Capability Matrix

| Domain | Entry commands | Verified facts (2026-12-05) | Docs |
| :--- | :--- | :--- | :--- |
| CLI + MCP | `spacepro`, `mcp serve` | 13 command groups plus the top-level `doctor`; 61 MCP tools = 33 read-only + 28 write; exit codes 0-6; JSON envelope redacts by default | [SKILL contract](skills/spacepro/SKILL.md) |
| Rootless wireless bridge | `wireless bootstrap/status/doctor` | Port convention `5555->15555`, `2222->12222`, `3342->13342`; tailcat WireGuard P2P; never run `adb reverse` on a USB serial device (UsbFfs overwrite) | [Wireless & networking](docs/networking/WIRELESS_AND_NETWORKING.md) |
| Cast & capture | `cast flv-start`, `xr capture-shot/capture-video` | Device-side 4K (3840x2160@30) HTTP-FLV on `:3342`; scrcpy is guarded with `--no-audio`; spatial screenshots and clips in one command | [Pitfalls & field bugs](docs/device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md) |
| spatial-lint | `node tools/spatial-lint/cli.mjs --strict examples/` | 30 rules (16 CE-* + 14 SP-*), zero dependencies; examples: 49 files, 0 errors / 0 warnings; all 34 node tests pass | [spatial-lint](tools/spatial-lint/README.md) |
| macOS mic guard & keep-awake | `mac audio-guard install`, `mac keepawake --follow-wear` | Zero-polling Swift CoreAudio LaunchAgent fixes PICO Connect hardware-muting USB mics on reconnect; wear state drives `caffeinate` | [Toolchain & workflows](docs/getting-started/TOOLCHAIN_AND_WORKFLOWS.md) |
| Offline AI & sideloading | `offline probe/tunnel/sideload` | B3110 RAM/UFS/FastRPC baseline; on-device models via FastRPC/Hexagon; APK sideload with built-in 16 KB ELF (`0x4000`) pre-check | [Offline AI workflows](docs/device-field-notes/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) |
| Root read-only checks | `system root-check`, `scripts/spacepro-root-helper.sh check` | Retail B3110 locked verdict (`flash.locked=1` / green / locked / SELinux Enforcing); checks only, no bypass; unlock-required operations exit 6 | [Root & bootloader](docs/root/ROOT_AND_BOOTLOADER.md) |
| Seven example stacks | `examples/` | WebSpatial React 2.0.0, Spatial Compose 6.3.4, Kotlin controller/tracker acceptance harness, WebXR, Unity 6.3.2, LiteRT, OpenXR NDK | [Spatial dev routes](docs/spatial-development/SPATIAL_DEV_ROUTES.md) |
| Ecosystem daemons | `netdeck` / `captions` / `gazedrop` | Manage the NetSight MR `:9477`, HoloVoice XR `:9488` and GazeDrop XR `:9499` daemons, discovery and tunnels | [Companion catalog](docs/ecosystem/COMPANION_APPS_CATALOG.md) |

## Architecture and Connectivity

Between the Host (macOS/Linux and AI agents) and the locked headset, the kit builds a four-layer rootless transport. Bridge ports bind to the Mac loopback only; reverse tunnels map companion-app ports on the Mac into the headset.

```mermaid
flowchart TB
    H["Host macOS / Linux · AI Agent"]
    CLI["spacepro CLI + stdio MCP (61 tools · 33 readonly by default)"]
    LA["LaunchAgent: tailcat forward loopback bridge"]
    H --> CLI --> LA
    subgraph T["Four-layer rootless transport"]
        T1["1. USB bootstrap adb tcpip 5555"]
        T2["2. Android 16 TLS wireless debugging"]
        T3["3. spacepro-sshd :2222 (ssh -R)"]
        T4["4. tailcat WireGuard P2P"]
    end
    subgraph D["PICO Space Pro B3110 · PICO OS 6 / Android 16 locked"]
        A["adbd :5555"]
        S["spacepro-sshd :2222 (/data/local/tmp)"]
        F["PicoCast FLV :3342 · 4K30"]
    end
    LA --> T1 --> T2 --> A
    LA --> T3 --> S
    LA <--> T4
    T4 <--> S
    LA -->|"loopback 13342"| F
    D -.->|"reverse tunnel: 8 ports to companion apps"| H
```

Port mapping convention (device port -> Mac loopback entry; loopback port = device port + 10000):

| Service | Device port | Mac loopback entry |
| :--- | :--- | :--- |
| ADB (`tcpip` / TLS wireless debugging) | `:5555` | `127.0.0.1:15555` |
| `spacepro-sshd` (RFC 4254 `ssh -R`) | `:2222` | `127.0.0.1:12222` |
| PicoCast HTTP-FLV (4K30) | `:3342` | `127.0.0.1:13342` |

<p align="center">
  <img src="docs/assets/diagrams/connection-topology.png" alt="PICO Space Pro connection topology: Mac loopback port mapping, four-layer transport and reverse tunnels" width="100%" />
</p>

The image above is the full connection topology; the same diagram set includes the [capability map](docs/assets/diagrams/capability-map.png) and the [ecosystem map](docs/assets/diagrams/ecosystem-map.png). Their contents and reproducible generator are documented in the [docs index](docs/README.md). Architecture details (the UsbFfs ban, Phantom process fix, 5/6 GHz diagnostics, VPN coexistence) are in [Wireless and networking](docs/networking/WIRELESS_AND_NETWORKING.md).

## Ecosystem Gallery

| App | Form factor | Purpose | GitHub |
| :--- | :--- | :--- | :--- |
| NetSight MR | MR LAN scanner / smart-home console / video deck | Multi-protocol LAN discovery with HA / Matter / TV / ONVIF / SSH control, port `:9477` | [netsight-mr](https://github.com/Boulea7/netsight-mr) |
| HoloVoice XR | Offline ARM64 spatial subtitles | On-device sherpa-onnx bilingual Chinese/English captions anchored to speakers in 3D, port `:9488` | [holovoice-xr](https://github.com/Boulea7/holovoice-xr) |
| GazeDrop XR | LAN file drop / Agent context capsules | Pairing-code and consent-gated file transfer and context delivery, port `:9499` | [gazedrop-xr](https://github.com/Boulea7/gazedrop-xr) |
| Neon Coaster XR | WebXR VR/MR roller coaster | 90 fps dual-world coaster with comfort vignette, passthrough cockpit and offline APK | [neon-coaster-xr](https://github.com/Boulea7/neon-coaster-xr) |
| WordSpace | Spatial vocabulary cards / language learning | Panel-style Spatial Compose word learning (SPEC v1.0, in progress) | [wordspace-xr](https://github.com/Boulea7/wordspace-xr) |
| FocusSpace | Focus room | Pomodoro timer, breathing exercises, CC0 soundscapes and daily stats in a persistent subwindow | [focusspace-xr](https://github.com/Boulea7/focusspace-xr) |
| PhotoSpace | Spatial photo album | MR album anchored to real walls / desks with multi-window browsing | [photospace-xr](https://github.com/Boulea7/photospace-xr) |
| TraceSpace | Spatial tracing desk | Eye/hand depth-interaction MR tracing and drawing tool | [tracespace-xr](https://github.com/Boulea7/tracespace-xr) |
| SlideSpace | Spatial slide player | Spatial playback and multi-window display of slides and courseware | [slidespace-xr](https://github.com/Boulea7/slidespace-xr) |
| FitCounter | Fitness counter | Rep counting, workout stats and a persistent subwindow | [fitcounter-xr](https://github.com/Boulea7/fitcounter-xr) |

The complete **20 public companion repositories** (`netsight-mr` plus 19 `*-xr` repos, including GazeRepel, CloudBreath, LampLetters, SpatialFiles, MemeMuseum, LaserParty, TracingTable, SpatialPuzzle, MusicSpace and OpenStereo) are tracked with form factor, license, test and media policy in the [companion apps catalog](docs/ecosystem/COMPANION_APPS_CATALOG.md), the single authoritative ledger.

**OpenLark, Persona and Buffin are private / local companion projects and are not on GitHub** (their repository URLs return 404): OpenLark is a local Feishu/Lark client and Agent API (`3333` / `8081`), Persona is a multi-agent session hub (`18660` / `18662`), and Buffin is an end-to-end encrypted daemon (`19514`). A fresh clone of this kit works fully without them — CLI, MCP, bridge, linter and docs are all self-contained. [`scripts/verify-all-repos.sh`](scripts/verify-all-repos.sh) is the maintainer full-ecosystem acceptance script (its 8-repo matrix includes the three private sibling repos); it is not a prerequisite for ordinary users.

## Documentation Map

| Topic | Entry | What is inside |
| :--- | :--- | :--- |
| Getting started | [docs/getting-started/](docs/getting-started/) | Zero-base prompts, Agent onboarding playbook, toolchain and official links, Apple Watch / 1Password |
| Wireless & networking | [docs/networking/](docs/networking/) | Four-layer bridge, port maps, band optimization, PICO domain rules, wired/wireless parity runbook |
| Spatial development | [docs/spatial-development/](docs/spatial-development/) | Four-stack routes, store distribution and 16 KB / R1001 gates, controllers and trackers, App Functions catalog |
| Field notes & pitfalls | [docs/device-field-notes/](docs/device-field-notes/) | Defect registry, hardware baselines, offline AI, dock and Mac/Windows connection runbooks |
| Ecosystem & contests | [docs/ecosystem/](docs/ecosystem/) | 20-repo ledger, mature apps, community workflows, PICO Space Program guide, asset license policy |
| Root & bootloader | [docs/root/](docs/root/) | The read-only answer to whether the device can be rooted, lock properties, future Magisk/KernelSU path |
| Playbooks | [docs/playbooks/](docs/playbooks/) | Developer account and listing, contest registration and submission execution |
| Research / Creator / Clones | [docs/research/](docs/research/) · [docs/creator/](docs/creator/) · [docs/clones/](docs/clones/) | 30 fact-checked research reports, 13 brainstorm portfolios, PICO Story manuals, 11 product SPECs |

Root-level references: [docs/FAQ.md](docs/FAQ.md) (14 questions), [docs/GLOSSARY.md](docs/GLOSSARY.md) (45 bilingual terms), and [docs/README.md](docs/README.md) (master index with the evidence-grading baseline).

## FAQ

- **Do I need Root?** No. The retail B3110 is hardware-locked and, as of 2026-12-05, has no public unlock channel; the kit only performs read-only checks and every capability works in the locked state. See [FAQ Q3](docs/FAQ.md#q3) and the [Root & bootloader guide](docs/root/ROOT_AND_BOOTLOADER.md).
- **Which devices are supported?** The only fully accepted target is the retail PICO Space Pro (B3110 / SM8850P / PICO OS 6.3 / Android 16). Generic ADB and some read-only commands may work on older Neo 3 / PICO 4 devices, but the measured numbers were not validated there. See [FAQ Q2](docs/FAQ.md#q2).
- **What is the difference between 3342 and 13342?** `3342` is the FLV port on the headset; `13342` is the Mac loopback entry `127.0.0.1:13342`. The same +10000 convention applies to `5555->15555` and `2222->12222`. See [FAQ Q5](docs/FAQ.md#q5).
- **Are there 61 or 33 MCP tools?** Both numbers are correct depending on startup flags: default `--readonly` exposes 33 read-only tools; `--allow-write` exposes 61 (33 read + 28 write), measured on the v0.3.0 binary. See [FAQ Q6](docs/FAQ.md#q6).
- **Why do OpenLark / Persona / Buffin return 404?** They are private/local companion projects with no public GitHub repository; the kit is usable on its own. See [FAQ Q9](docs/FAQ.md#q9).
- **How do I run the tests and gates?** `make test`, `bash scripts/check-local-links.sh` and `./scripts/zero-leak-audit.sh` are the three local gates. See [FAQ Q12](docs/FAQ.md#q12).

The full 14-question FAQ is at [docs/FAQ.md](docs/FAQ.md). Official accessory and software links (including the optional prescription lenses and the dock beta notice) live in [Toolchain and workflows](docs/getting-started/TOOLCHAIN_AND_WORKFLOWS.md); the entry page carries no shopping links.

## Contributing

We welcome four kinds of contributions: new `spatial-lint` rules and official counterexamples, `spacepro` CLI / MCP tools, improvements to the seven `examples/` stacks, and documentation or field-note corrections. Read [CONTRIBUTING.md](CONTRIBUTING.md) and the [PR template](.github/pull_request_template.md) first; file bugs with the [bug report form](.github/ISSUE_TEMPLATE/bug_report.yml) and feature requests with the [feature form](.github/ISSUE_TEMPLATE/feature_request.yml).

Before opening a PR, run the local gates: `make test` (includes the link check, Go vet/tests, spatial-lint tests and strict examples scan, and script syntax), `bash scripts/check-local-links.sh`, and `./scripts/zero-leak-audit.sh`. AI-assisted code or documentation must be disclosed in the PR template; commit messages use conventional prefixes.

## Community and Security

- Questions, usage help and feature requests: [GitHub Issues](https://github.com/Boulea7/pico-space-pro-kit/issues) (bug / feature forms). Triage and routing are described in [SUPPORT.md](SUPPORT.md); the community code of conduct is [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
- For security vulnerabilities, please do not open a public issue: follow the private GitHub advisory path in [SECURITY.md](SECURITY.md). The report checklist asks for the device model, PICO OS / Android versions and the `spacepro --version` output.

## Contributors

<a href="https://github.com/Boulea7/pico-space-pro-kit/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=Boulea7/pico-space-pro-kit&max=400&columns=20" width="100%" alt="Contributors to Boulea7/pico-space-pro-kit" />
</a>

## Star History

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=Boulea7/pico-space-pro-kit&type=Date&theme=dark" />
  <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=Boulea7/pico-space-pro-kit&type=Date" />
  <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=Boulea7/pico-space-pro-kit&type=Date" />
</picture>

## License

Released under the [MIT License](LICENSE). When citing this project, use the metadata in [CITATION.cff](CITATION.cff).
