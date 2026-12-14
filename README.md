<p align="center">
  <strong>简体中文</strong> · <a href="README.en.md">English</a>
</p>

# pico-space-pro-kit

**Agent-First Developer Super-CLI, Rootless Wireless Parity Kit, CoreAudio Mic Guard, Offline AI/Air-Gap Playbook, Spatial UI Linter, and Definitive Field Bible for PICO Space Pro (`B3110` / Qualcomm `SM8850P` / PICO OS 6 / Android 16)**

面向 **PICO Space Pro** 量产锁机固件（`ro.boot.flash.locked=1`，无需解锁 Bootloader 或 Root）的开源空间计算工程套件与 AI Agent 一键配置宝典：集 **Go 静态 CLI 与完整 MCP 工具目录的 MCP 服务（`spacepro mcp tools`；只读/总数真值由 `make mcp-counts` 从 Cobra 命令树动态派生，按组真值台账见 [`docs/MCP_TOOL_COUNTS.md`](docs/MCP_TOOL_COUNTS.md)，README 与技能文档不手写计数）**、**防 `UsbFfs` 覆写的四层无线持久化桥接（支持 `ssh -R` 的 `spacepro-sshd` + 互信 `tailcat` 回环）**、**零轮询 macOS CoreAudio 护麦守护（`spacepro mac audio-guard`）**、**30 条 PICO OS 6 空间 UI 自动检查规则（`spatial-lint`）**、**零基础 3 行提示词与一键配置脚本** 以及 **工程指南和现场记录** 于一体。

> **Scope.** This toolkit adds local setup, diagnostics and spatial examples to the PICO CLI and Android Platform Tools. The field guide records workarounds tested on a retail PICO Space Pro and calls out checks that need a second participant or device. [PICO CLI](https://www.npmjs.com/package/@picoxr/pico-cli) · [PICO developer plugins](https://github.com/Pico-Developer/PICO-Intelligent-Plugins) · [Field guide](docs/PITFALLS_AND_HARDWARE_BUGS.md)

<p align="center">
  <a href="examples/echo-garden/README.md">
    <img src="docs/media/echo-garden-play.webp" alt="Echo Garden — an original offline spatial music garden shipped with this kit: six named animated plants on a still lake, rendered by the same Web code that runs in the headset" width="100%" />
  </a>
</p>

<p align="center">
  <a href="examples/echo-garden/README.md"><strong>Echo Garden · 回声花园</strong></a> — one of the original, license-clean spatial examples in <a href="examples/">examples/</a>. The full Works &amp; Interfaces gallery of the kit's own apps and material lab is below.
</p>

---

## Agent-First Zero-to-Hero Setup (给非技术用户的 AI Agent 一键配置)

Even if you have never used `adb`, SSH, or Android SDK tools, point **Claude Code**, **Codex**, **Antigravity**, or **Cursor** at this repository and say:

> *"Read `skills/spacepro-zero-to-hero/SKILL.md` and `docs/PITFALLS_AND_HARDWARE_BUGS.md`, then set up my PICO Space Pro end-to-end with wireless loopback bridge, macOS mic guard, MCP server, and auto-provisioned companion apps."*

- **零基础 3 行提示词 & AI Agent 一键配置手册**: [`docs/AGENT_ONBOARDING_PLAYBOOK.md`](docs/AGENT_ONBOARDING_PLAYBOOK.md) — 开箱即用的 3 行中英复制提示词 + [`scripts/one-click-setup.sh`](scripts/one-click-setup.sh) 端到端自动化初始化 + [`scripts/verify-all-repos.sh`](scripts/verify-all-repos.sh) 全生态 8 仓验收工具。
- **Turnkey Zero-to-Hero Playbook**: [`skills/spacepro-zero-to-hero/SKILL.md`](skills/spacepro-zero-to-hero/SKILL.md) — full guided unboxing -> Developer Mode -> permanent wireless bridge -> CoreAudio mic protection -> MCP wiring -> zero-click auto-provisioning for **OpenLark**, **Persona**, **Buffin**, **NetSight MR**, **HoloVoice XR**, and **GazeDrop XR**.
- The [operational skill](skills/spacepro/SKILL.md) covers the CLI and its full MCP tool catalog (read-only subset and total counts are the single-source output of `make mcp-counts`; the per-group ledger is [`docs/MCP_TOOL_COUNTS.md`](docs/MCP_TOOL_COUNTS.md)). Use `spacepro skill export --target antigravity|claude-code|codex|cursor|all` to install it for a coding agent. Run `spacepro mcp tools --json` for the live read-only count and `spacepro mcp tools --allow-write --json` for the full catalog.

---

## APK 与头显验收

安装前运行 `spacepro apk preflight`，批量冷启动和取证用 `spacepro system smoke`。单独截图用 `spacepro xr wake-shot`，长测完成后用 `spacepro xr soak-report` 生成 Markdown。遇到头显休眠或无线掉线，先看 `spacepro doctor`；持续监视与重连用 `spacepro wireless watch`。示例与报告字段见 [APK 与头显验收命令](docs/DEVICE_QA_CLI.md)。

## Architecture Overview

```mermaid
flowchart TB
    Host["macOS / Linux Host & AI Agents\n(Human TTY · --json / --ndjson · SKILL.md · spacepro mcp serve)"]
    Official["Official PICO Toolchain\n(@picoxr/pico-cli · PICO-Intelligent-Plugins · adb)"]
    Lint["tools/spatial-lint (30 Rules)\n(CE-001..CE-016 · SP-* · R1001 · 16KB ELF · Android/WebSpatial)"]
    AudioGuard["macOS CoreAudio Guard\n(Zero-Polling Swift LaunchAgent\nDefeats ps_server USB Mic Mute/Hijack)"]

    subgraph Transport["4-Layer Rootless Transport (Zero Bootloader Unlock · Zero UsbFfs Wipe)"]
        Loopback["1. Mutual-Auth tailcat WireGuard Loopback\n127.0.0.1:{15555,12222,13342} (~6.96ms LAN UDP)\nBypasses macOS Local Network Privacy · Coexists w/ FlClash"]
        SSHD["2. Static Go spacepro-sshd (:2222)\nRFC 4254 tcpip-forward (ssh -R) · Ed25519"]
        Airgap["3. Air-Gap / Travel Links\nUSB ADB Reverse · USB-C NCM · Dual AX88179 1GbE"]
        TLS["4. Android 16 Wireless Debugging TLS + mDNS"]
    end

    subgraph Headset["PICO Space Pro (B3110 · SM8850P + PICO Luna · PICO OS 6 / Android 16 · 264g/390g)"]
        XR["294 Verified App Functions (300+ Official) · 170 OpenXR Extensions\nETAF 1ms Focus · <10ms VST · WebSpatial M138 · Spatial Compose 6.3.4"]
        OfflineAI["100% Offline GMS-Free Compute (~4.25GB Live Shared Space MemAvailable)\nsherpa-onnx v2.0.3 (ORT>=1.24.4) · HY-MT1.5-1.8B · llama.cpp · LiteRT-LM"]
        Media["4K HTTP-FLV (:3342) · scrcpy --no-audio\nApollo/Artemis · moonlight-android-xr 3D · MS2130 UVC"]
    end

    subgraph Companions["Companion Open-Source Spatial Apps (8 Loopback Tunnels)"]
        NetSight["Boulea7/netsight-mr (:9477)\nCyber-Optics LAN Scanner & Multi-Protocol MR Control"]
        HoloVoice["Boulea7/holovoice-xr (:9488)\nOffline ARM64 3D Speaker-Anchored Bilingual Subtitles"]
        GazeDrop["Boulea7/gazedrop-xr (:9499)\nGaze-Lock AirDrop & Agent Context Capsules"]
        NeonCoaster["Boulea7/neon-coaster-xr\nWebXR VR/MR Coaster"]
    end

    Host --> Official
    Host --> Lint
    Host --> AudioGuard
    Host --> Transport
    Transport --> Headset
    Host <-->|"mac watch-check · keepawake"| Host
    Host <-->|"netdeck · captions · gazedrop"| Companions
    Headset <--> Companions
```

---

## Works & Interfaces — Example Gallery (作品与界面画廊)

The repository ships original spatial examples for the PICO Space Pro. The frames below are real renders of the code in [`examples/`](examples/) — desktop and headless-browser captures of the same Web/Compose implementations that run in the headset. They are development captures rather than final signed-store screenshots; on-headset acceptance evidence follows [`docs/DEVICE_ACCEPTANCE_SPEC.md`](docs/DEVICE_ACCEPTANCE_SPEC.md).

| Preview | Project | What the frame shows |
| --- | --- | --- |
| ![Echo Garden scene with six plants on a lake](docs/media/echo-garden-play.webp) | [Echo Garden · 回声花园](examples/echo-garden/README.md) | Original offline music garden: listen to a phrase, then replay it on six named plants. Local Web code plus an Android window host; scores persist locally and can be exchanged as short codes. |
| ![Perspective Postcards Whale Bay scene](docs/media/perspective-postcards-play.webp) | [Perspective Postcards · 借景邮票](examples/perspective-postcards/README.md) | Move the viewpoint until scattered shapes align into a picture (the Whale Bay / 鲸落湾 card); save the composition to a three-card album. |
| ![Tracing Table calibration entry with ginkgo sheet](docs/media/tracing-table-entry.webp) | [Tracing Table · 描图台](examples/tracing-table/README.md) | Welcome and three-corner paper-calibration entry with the built-in ginkgo calibration sheet and the primary "Calibrate paper" action. |
| ![Tracing Table corner-reticle comparison](docs/media/tracing-table-reticle.webp) | [Tracing Table · 描图台](examples/tracing-table/README.md) | Corner-reticle layer check: sphere projection versus the actual reticle layer on light and dark paper for the 100 mm calibration sheet (14 mm detail width). |
| ![Parallax Studio stereo adjustments panel](docs/media/parallax-studio-adjustments.webp) | [Parallax Studio · 视差放映室](examples/stereo-viewer/README.md) | Stereo adjustment panel: fast/model depth estimation, stereo strength, side-by-side versus swapped eyes, and built-in photo/video samples. |
| ![Parallax Studio English sound and motion panel](docs/media/parallax-studio-sound.webp) | [Parallax Studio · 视差放映室](examples/stereo-viewer/README.md) | English UI for sound and motion playback of a stereo sample with Play/Mute and a timeline. |
| ![Point Ruler entry card](docs/media/point-ruler-entry.webp) | [Point Ruler · 点尺](examples/spatial-measure/README.md) | Entry card for marking start and end points on tracked surfaces and reading the metric distance; the spatial-data permission flow is explained inline. |
| ![WebSpatial material lab dune comparison](docs/media/webspatial-material-desktop.webp) | [WebSpatial React Material Lab](examples/webspatial-react/README.md) | Tokenized white-glass design system: frosted-glass versus opaque bottom navigation over a dune test plate (public-domain NPS photo). |
| ![WebSpatial material lab narrow window](docs/media/webspatial-material-narrow.webp) | [WebSpatial React Material Lab](examples/webspatial-react/README.md) | Narrow (390 px-class) window: glass material cards and the floating tab bar reflow without clipping. |
| ![WebSpatial studio rim-light plate](docs/media/webspatial-studio-rim.webp) | [WebSpatial React Material Lab](examples/webspatial-react/README.md) | Studio rim-light ribbon test plate comparing the same glass and opaque navigation materials. |
| ![WebSpatial studio softbox plate](docs/media/webspatial-studio-softbox.webp) | [WebSpatial React Material Lab](examples/webspatial-react/README.md) | Studio soft-light plate (Blender studio setup) for checking glass highlights. |
| ![WebSpatial counter tab](docs/media/webspatial-counter-desktop.webp) | [WebSpatial React Material Lab](examples/webspatial-react/README.md) | Counter tab with 60 px hit targets and the floating glass segmented tab bar. |
| ![WebSpatial interaction spec narrow](docs/media/webspatial-spec-narrow.webp) | [WebSpatial React Material Lab](examples/webspatial-react/README.md) | Interaction spec sheet: 60 px touch area, 16 px button gap, 24 px reset gap, 17 px body text. |

Capture your own real VR/MR screenshots and clips in one command:
```bash
./bin/spacepro xr capture-shot --spatial --size 1920x1080 --out ./spacepro-shot.png
./bin/spacepro xr capture-video --duration 12 --out ./spacepro-demo.mp4 --preview-gif
```

### Community games, companion apps and the v0.3.0 showcase reel

Release v0.3.0 contains an edited 49.8-second overview exported at 1080p30 from headset recordings and spatial screenshots. The reel tours the companion apps listed in [Companion Open-Source Spatial Ecosystem](#companion-open-source-spatial-ecosystem) and the community games; it is an edited overview, so UI state such as the OpenLark login page and the Neon Coaster cockpit is shown without separate claims about meeting audio, translation accuracy or frame timing. The preview frame below is the tracked thumbnail asset and shows the Neon Coaster companion in its pre-rename skin.

<!-- SHOWCASE_SLOT_START -->
<p align="center">
  <a href="https://github.com/Boulea7/neon-coaster-xr">
    <img src="docs/media/pico-space-pro-ecosystem-showcase-preview.webp" alt="Neon Coaster XR pre-rename preview frame: legacy themed cockpit; trademark-derived branding is being replaced by the original Rainline City skin" width="100%" />
  </a>
</p>

> **IP and original-skin status.** This frame is the **pre-rename** Neon Coaster build whose on-screen title and badge used legacy third-party fictional branding. The companion project is replacing trademark-derived names, identifiers and pixel-baked art with original names (`Rainline City / 雨线城`, `Rainline Ace / 雨线王牌`) and original artwork before store submission. The kit's own bundled examples in the gallery above use original skins and assets. The word classification, replacement mapping, per-repository cleanup checklist and owner decision points are tracked in [`docs/IP_RENAME_MAP.md`](docs/IP_RENAME_MAP.md); final naming and store-facing art sign-off is the project owner's decision. Generic genre vocabulary (for example "cyberpunk" as a visual style) is retained; third-party proper names are not used as product branding.

<p align="center">
  <strong><a href="https://github.com/Boulea7/pico-space-pro-kit/releases/download/v0.3.0/pico-space-pro-ecosystem-showcase.mp4">Watch the Full 49.8s 1080p30 Master Ecosystem Highlight Reel (MP4, Release <code>v0.3.0</code>)</a></strong> ·
  <a href="https://github.com/Boulea7/pico-space-pro-kit/releases/tag/v0.3.0">Browse All <code>v0.3.0</code> Release Binaries &amp; Showcase Media</a>
</p>

| Showcase | Release media |
| --- | --- |
| Seven-app overview, edited at 1080p30 | [Full video](https://github.com/Boulea7/pico-space-pro-kit/releases/download/v0.3.0/pico-space-pro-ecosystem-showcase.mp4) · [Preview frame](docs/media/pico-space-pro-ecosystem-showcase-preview.webp) (pre-rename Neon skin; see the IP note above) |
| NetSight MR device panel | [NetSight MR v0.2.0](https://github.com/Boulea7/netsight-mr/releases/tag/v0.2.0) |
| HoloVoice XR subtitle controls and model selection | [HoloVoice XR v0.2.0](https://github.com/Boulea7/holovoice-xr/releases/tag/v0.2.0) |
| GazeDrop XR pairing and file sharing UI | [GazeDrop XR v0.1.0](https://github.com/Boulea7/gazedrop-xr/releases/tag/v0.1.0) |
| Neon Coaster XR cockpit (legacy skin in v0.1.0) | [Neon Coaster XR v0.1.0](https://github.com/Boulea7/neon-coaster-xr/releases/tag/v0.1.0) |
| OpenLark, Persona and Buffin headset clients | [PICO kit v0.3.0](https://github.com/Boulea7/pico-space-pro-kit/releases/tag/v0.3.0) |
<!-- SHOWCASE_SLOT_END -->

---

## Build the PICO OS 6 examples

| Project | What you can try |
| --- | --- |
| [Parallax Studio · 视差放映室](examples/stereo-viewer/README.md) | Open a photo or video locally, compare the original and estimated depth, and adjust the left and right eye views. |
| [Point Ruler · 点尺](examples/spatial-measure/README.md) | Mark two points on tracked surfaces in Full Space and read their distance in metres or centimetres. |
| [Tracing Table · 描图台](examples/tracing-table/README.md) | Choose a local drawing, mark three corners on a tracked plane and adjust the overlay to guide a tracing. |
| [Orbit Courier · 引力邮差](examples/orbit-courier/README.md) | Aim and launch a mail capsule through three gravity fields. Play in a desktop browser or build the offline Android window. |
| [Echo Garden · 回声花园](examples/echo-garden/README.md) | Listen to a phrase, replay it on six plants, or record and exchange your own short score. |
| [Perspective Postcards · 借景邮票](examples/perspective-postcards/README.md) | Move the viewpoint until scattered shapes form a picture. Save your composition as a postcard. |

Play the community games from this checkout with `spacepro gaming demo --list`. Start a game with its ID and open the printed loopback address. [Desktop game instructions](docs/GAME_PREVIEWS.md)

## `spacepro` Super-CLI & Full MCP Server

One static Go binary (`cmd/spacepro/`) providing **three ergonomic interfaces** from the exact same Cobra command handlers:

1. **Human TTY**: Colorized tables, severity badges, and remediation hints (`--no-color` / `NO_COLOR`).
2. **Machine JSON / NDJSON (`--json`, `--ndjson`, `SPACEPRO_FORMAT=json`)**: Strict stdout-only envelope (`ok`, `schema_version`, `command`, `device`, `data`, `error{code,category,message,retryable,requires_user_action,remediation,next_commands}`), default secret/IP/serial redaction (`--no-redact` to opt out), `--dry-run` previews, non-interactive `!isatty` confirmation guard (`--confirm` / `--yes`), and deterministic exit codes `0..6`.
3. **Agent skill and stdio MCP.** Inspect commands with `spacepro schema --json` and export the agent instructions with `spacepro skill export`. `spacepro mcp serve` defaults to the read-only tool catalog. `spacepro mcp tools --allow-write` lists all tools including mutating ones. Each `spacepro <group> <subcmd>` maps to `spacepro_<group>_<subcmd>`. `spacepro mcp install` registers that same server into Claude Code, Codex, Cursor, Claude Desktop, Antigravity, or Gemini configs (host-only writer, itself excluded from the MCP tool catalog). The stdio runtime is production-grade for agents: the JSON-RPC read loop stays responsive while `tools/call` runs in goroutines (mutex-serialized frames), a default 120s per-call **execution** timeout (`--timeout` and `SPACEPRO_MCP_TIMEOUT` accept Go durations such as `30s`/`2m` or plain seconds such as `180`; the per-tool `spacepro.mcp_timeout` annotation overrides; the budget starts after queue and per-device lock wait) cancels and kills `adb`-style subprocesses, `notifications/cancelled` propagates cancellation even for back-to-back frames, a 4-call concurrency cap (`--max-concurrency` / `SPACEPRO_MCP_MAX_CONCURRENCY`, excess queued) plus per-device serialization of mutating tools (selectors are normalized and canonicalized to `ro.serialno`, so a USB serial and a `host:port` Wi-Fi target of the same headset share one lock), 256KiB output truncation with a notice (`--max-output-bytes` / `SPACEPRO_MCP_MAX_OUTPUT_BYTES`), `notifications/progress` heartbeats via `_meta.progressToken`, and base64 PNG/JPEG `image` content for read-only `xr capture-shot` and mutating `cast spatial-shot`. See the [MCP runtime contract](docs/AGENT_ONBOARDING_PLAYBOOK.md#41-mcp-运行时契约--production-runtime-contract). The exact read-only/total tool counts are generated by `make mcp-counts` (single source of truth); the per-group ledger [`docs/MCP_TOOL_COUNTS.md`](docs/MCP_TOOL_COUNTS.md) is regenerated from that output, and README and skills cite it rather than hand-maintained numbers.

### Exit Code Contract (`0..6`)

| Code | Meaning | Typical Trigger |
| :---: | :--- | :--- |
| `0` | Success | Command completed cleanly |
| `1` | Runtime error | Unexpected ADB, SSH, or process failure; build/compiler failure (`BUILD_FAILED`) and test/assertion failure (`TESTS_FAILED`); both envelopes carry `log_path` and log tail, and agents branch on `error.code` |
| `2` | Validation error | Invalid flags, port range, conflicting options, unknown `--target`/`--variant`/`--jdk`, or missing project directory |
| `3` | Device / daemon offline | No Space Pro attached or target daemon unreachable; required host toolchain missing (`TOOLCHAIN_MISSING`, e.g. no JDK 17/21 or Android SDK) |
| `4` | Auth / confirmation needed | Mutating/high-risk command run without `--confirm` / `--yes` |
| `5` | Resource conflict | `PDC` vs `PICO Connect` `ps_server` mutex, unsafe `stop_streaming` block, or APK hash mismatch (`APK_HASH_MISMATCH`) |
| `6` | Locked retail build | Operation requires unlocked bootloader (`ro.boot.flash.locked=1`) |

### CLI & MCP Command Matrix

| Command | Mode | MCP Tool Name | Purpose |
| :--- | :---: | :--- | :--- |
| `spacepro doctor` | `[R]` | `spacepro_doctor` | Audit USB/Wi-Fi ADB, 2.4 vs 5/6 GHz band, `pico-cli`, PDC vs PICO Connect conflict, FlClash/Tailscale VPN, and Mac Watch readiness (`--fail-on-conflict`) |
| `spacepro device snapshot [--watch <pkg>]... [--anr-window 168h] [--out f.json] [--markdown-out f.md] [--fail-on-unhealthy]` | `[R]` | `spacepro_device_snapshot` | Repeatable read-only baseline: transports, getprop identity, 25 watched package versions, focus, battery/thermal/disk, Wi-Fi MLO, `/data/anr` + exit-info ANRs, and Mac LaunchAgent/loopback port health → redacted JSON + Markdown verdict. [Device snapshot guide](docs/DEVICE_SNAPSHOT.md) |
| `spacepro device diff <a.json> <b.json>` | `[R]` | `spacepro_device_diff` | Compare two snapshot artifacts (raw JSON or `--json` Envelope) for identity, package versions, telemetry, ANR, and health changes |
| `spacepro toolchain resolve [--export]` | `[R]` | `spacepro_toolchain_resolve` | Discover adb, Android SDK roots/platforms/build-tools, JDK 17/21 (and active `JAVA_HOME`), Gradle wrapper, scrcpy/ffmpeg/cwebp/inkscape/tailcat/pico-cli/node/python paths and versions; `--export` prints eval-able `JAVA_HOME`/`ANDROID_HOME`/`PATH` lines |
| `spacepro app build --project <dir> [--target android\|go] [--variant debug\|release] [--tasks test,assemble] [--jdk 17\|21] [--offline] [--log-dir]` | `[W]` | `spacepro_app_build` | Resolve+inject toolchain env, per-project flock `~/.cache/spacepro/locks/build-<hash>.lock`, logged synchronous Gradle/Go build with NDJSON phases, JUnit `tests{total,passed,failed,skipped}` scoped to this run's variant/test tasks and freshness-filtered, and APK/binary `path/bytes/sha256` (+package via aapt2); `--dry-run` prints resolved env and argv only. Test failures exit `1` with `error.code=TESTS_FAILED`, missing toolchain exits `3` |
| `spacepro wireless bridge-install` | `[W]` | `spacepro_wireless_bridge_install` | Install LaunchAgent `tailcat forward --bind=127.0.0.1` (`15555`/`12222`/`13342`) + `~/.ssh/config.d/spacepro.conf` (`IdentityAgent none` + `UseKeychain yes`) |
| `spacepro wireless up` | `[W]` | `spacepro_wireless_up` | Bring up `spacepro-sshd` (with `tcpip-forward`), `tailcat`, and wireless TCP/`ssh -R` reverse tunnels for all 8 app ports (strictly avoids `UsbFfs` wipe!) |
| `spacepro wireless doctor` | `[R]` | `spacepro_wireless_doctor` | Verify LaunchAgent bridge, `127.0.0.1:{15555,12222,13342}`, SSH alias, and zero `UsbFfs` reverse regressions |
| `spacepro wireless bootstrap` | `[W]` | `spacepro_wireless_bootstrap` | 3-second USB bootstrap: `adb tcpip 5555` + `spacepro-sshd` + `tailcat` + `pico-cli device connect` + optional sanitized `--flclash-profile` |
| `spacepro wireless status [--wifi-only]` | `[R]` | `spacepro_wireless_status` | Inspect the connection. Use `--wifi-only` to show per-link MLO bands, channels and RX/TX PHY rates without device or network identifiers. |
| `spacepro wireless flclash <status\|probe\|stage>` | `[R/R/W]` | `spacepro_wireless_flclash_*` | Check FlClash status, verify a TLS request through its local proxy, or stage a personal profile for manual import on the selected headset. [FlClash workflow](docs/WIRELESS_AND_NETWORKING.md) |
| `spacepro wireless <probe-settings\|tls-enable\|ssh\|tailcat-shell\|reverse-tunnel>` | `[R/W]` | `spacepro_wireless_*` | Probe hidden AOSP Wireless Debugging fragments, enable Android 16 TLS ADB, open SSH/`tailcat` shells, and manage reverse tunnels |
| `spacepro mac audio-guard <status\|audit\|install\|uninstall>` | `[R/W/W!]` | `spacepro_mac_audio_guard_*` | Audit `PICO Connect TMP/settings.json` `changeDefaultMic` & CoreAudio mute state; install zero-polling Swift CoreAudio LaunchAgent (`--prefer-mic`, `--fix-pico-settings`) |
| `spacepro mac watch-check` | `[R]` | `spacepro_mac_watch_check` | Read-only audit of Apple Watch Auto Unlock (parses sharingd `AutoUnlockWatchCurrentlyInList` / `AutoUnlockLastSeenWatchDate`; `pairing_present_needs_toggle_confirm` when the master toggle needs visual confirmation; `bluetooth_off` when Bluetooth is off with no pairing evidence), 1Password Watch/`op`/SSH Agent, `/etc/pam.d/sudo_local`, and iPhone Mirroring Secure Enclave boundaries |
| `spacepro mac display-check [--stream-status]` | `[R]` | `spacepro_mac_display_check` | Show each display’s current and available modes. Add `--stream-status` to compare online displays with recent PICO Connect encoder activity. |
| `spacepro mac keepawake [--once\|--max-ticks]` | `[W]` (loop, MCP-excluded) | CLI only | Poll Space Pro `mProximityPositive` and hold `caffeinate -diu -t 45` only while worn; releases immediately when doffed/offline/exit. The long-running `--follow-wear` loop is excluded from MCP. |
| `spacepro mac keepawake status` | `[R]` | `spacepro_mac_keepawake_status` | Inspect the `local.spacepro.wear-guard` LaunchAgent plist, loaded/running state, PID, and recent log lines |
| `spacepro mac keepawake install [--device <serial>]` | `[W!]` | `spacepro_mac_keepawake_install` | Install the wear-guard LaunchAgent with serial pinned from `--device`/`ADB_SERIAL`/`adb devices -l` (USB preferred among co-located transports; USB pins emit `warnings` about unplug durability); plist gets `EnvironmentVariables.PATH` + `ADB_SERIAL` and argv gets `--device`; the running loop re-resolves and fails over from a vanished USB transport to `127.0.0.1:15555`/Wi-Fi (events carry `serial`/`transport`/`rerouted`); untethered installs should pin `--device 127.0.0.1:15555`; adb resolves `/opt/homebrew/bin`/`/usr/local/bin` fallbacks; `--dry-run` plan then `--confirm` |
| `spacepro mac keepawake uninstall` | `[W!]` | `spacepro_mac_keepawake_uninstall` | Boot out and remove `~/Library/LaunchAgents/local.spacepro.wear-guard.plist` (`--confirm`) |
| `spacepro offline probe` | `[R]` | `spacepro_offline_probe` | Probe `B3110` RAM/live `MemAvailable`, free UFS, `/dev/fastrpc-cdsp`, `libOpenCL.so`, `CONFIG_USB_CONFIGFS_NCM`, `AX88179`, `exFAT`, `UVC`, and GMS-free state |
| `spacepro offline tunnel` | `[W]` | `spacepro_offline_tunnel` | Declarative air-gap USB/SSH reverse port profiles (`all\|openlark\|persona\|buffin\|netsight\|holovoice\|gazedrop` or custom `--ports`) |
| `spacepro offline sideload <apk-or-dir...>` | `[W]` | `spacepro_offline_sideload` | Offline single-APK and Split-APK (`adb install-multiple`) installer with automatic **16 KB ELF (`0x4000`)** pre-check |
| `spacepro xr <scene-inspect\|a11y-audit\|capture-shot\|capture-video\|input-probe\|soak-test>` | `[R/W]` | `spacepro_xr_*` | Scene Inspector, A11Y audit, spatial FOV screenshots, 4K HTTP-FLV `:13342` `ffmpeg` VR demo video/GIF capture, Day-1 6DoF controller/Motion Tracker `input-probe`, and 30-min contest `soak-test` |
| `spacepro xr <openxr-probe\|app-function\|webspatial-dev\|perfetto\|workspace\|dock-status\|interact\|spatialml\|scaffold\|emulator>` | `[R/W/W!]` | `spacepro_xr_*` | Inspect 170 OpenXR extensions & `DP_IN0`/`DP_IN1`, run safety-tiered App Functions, launch WebSpatial (`/app.webmanifest` auto-detect), trace Perfetto, apply window presets, and wrap `pico-cli interact`/`spatialml`/`project`/`emulator` |
| `spacepro system <root-check\|sensors\|audio-doctor\|preflight\|support-bundle>` | `[R]` | `spacepro_system_*` | Audit locked bootloader/AVF, 12+1 sensors, `STREAM_MUSIC` audio, PICO Store/Vibe Lab gates (16 KB ELF + `R1001` + posters), and redacted `.zip` support bundles |
| `spacepro system verify-apk --package org.example.app --apk ./app.apk` | `[R]` | `spacepro_system_verify_apk` | Compare the local and installed base APK SHA-256 for the current Android user. Split APKs and signing certificates require separate checks. |
| `spacepro system apk-audit <apk-or-zip...> [--check-signer] [--match-installed] [--expect-package <pkg>] [--expect-sha256 <h>] [--out <file>]` | `[R]` | `spacepro_system_apk_audit` | One-shot delivery audit: SHA-256/size, aapt2 badging (package/split/version/minSdk/launcher/ABI), apksigner schemes + certificate SHA-256, `zipalign -c -P 16 4`, Go `debug/elf` `PT_LOAD p_align>=0x4000`, ZIP CRC integrity, entry hashes + `packages.json`/`SHA256SUMS` reconciliation for delivery ZIPs, `--expect-package` against APK badging or ZIP `packages.json` (fail-closed), and optional read-only installed-device match with base/split role mapping (unmapped splits and ZIPs are explicit `skip`). Findings exit `2` `APK_AUDIT_FAILED`; device aborts exit `3/4/5` and still write `--out`; missing build-tools mark checks `skipped`. [APK audit guide](docs/APK_AUDIT.md) |
| `spacepro system apk-compare <a.apk> <b.apk> [--prefix assets/spatial-web] [--prefix lib]` | `[R]` | `spacepro_system_apk_compare` | Boundary-aware prefix-scoped per-entry SHA-256 diff of two APK/ZIP archives (names normalized, `./` tolerated); lists the first four differing files and exits `1` `APK_CONTENT_MISMATCH` on any difference; a `--prefix` matching no entries exits `2` `APK_COMPARE_NO_MATCHED_ENTRIES`. [APK audit guide](docs/APK_AUDIT.md) |
| `spacepro system phantom-fix` | `[W!]` | `spacepro_system_phantom_fix` | Set Android 16 `max_phantom_processes=2147483647` so background `sshd`/`tailcat`/Termux survive (`--confirm`) |
| `spacepro app list [--third-party] [--filter <substr>]` | `[R]` | `spacepro_app_list` | List packages with versionName/versionCode and first-install time from one `dumpsys package` enrichment (`-3` for third-party) |
| `spacepro app info <pkg>` | `[R]` | `spacepro_app_info` | Version/SDK, install+runtime permission grant state, resolved launcher activity, base APK path and byte size |
| `spacepro app install <apk> [--replace] [--grant-all] [--dry-run]` | `[W!]` | `spacepro_app_install` | Validate APK via `aapt2`/`apkanalyzer` (zip-manifest fallback), compare installed version diff, then `adb install -r [-g]` after `--confirm` |
| `spacepro app launch <pkg> [--activity <c>]` | `[W!]` | `spacepro_app_launch` | Resolve launcher activity and run `am start -W`, reporting cold/warm state and `TotalTime` |
| `spacepro app stop <pkg>` / `app clear <pkg>` | `[W!]` | `spacepro_app_stop` / `spacepro_app_clear` | `am force-stop` (with before/after `stopped=` readback) or `pm clear`; dry-run prints the exact adb command |
| `spacepro app uninstall <pkg> [--keep-data]` | `[W!]` | `spacepro_app_uninstall` | `pm uninstall [-k]` with installed pre-check and post-uninstall path readback |
| `spacepro app grant <pkg> <perm...>` | `[W!]` | `spacepro_app_grant` | Batch `pm grant` with per-permission before/after grant state from `dumpsys package` |
| `spacepro app accept <apk> [--wait 8s] [--shot out.png]` | `[W!]` | `spacepro_app_accept` | One-click acceptance pipeline: `install -r` → `am start -W` → wait → `exec-out screencap -p` PNG → logcat FATAL/ANR JSON report (exit 1 `APP_ACCEPTANCE_FAILED` on crashes). [App lifecycle guide](docs/APP_LIFECYCLE.md) |
| `spacepro cast <flv-start\|flv-check\|camera\|spatial-shot\|obs-doctor>` | `[R/W]` | `spacepro_cast_*` | Wake the HTTP-FLV source on port 3342, check an idle stream or a file for an encoded video packet, launch `scrcpy --no-audio`, capture spatial shots, and diagnose OBS 33.0.3 `.sentinel`, Local Network and PDC conflicts. |
| `spacepro cast sample-check --sample <file>` | `[R]` | `spacepro_cast_sample_check` | Decode a local recording with FFmpeg and measure frame changes, timestamp gaps and audio continuity. [Check a casting sample](docs/CAST_SAMPLE_CHECK.md) |
| `spacepro gaming demo [id]` | `[R]` | CLI only | List playable local games or serve one in the desktop browser. Press Ctrl-C to close the preview. |
| `spacepro gaming <audit\|install\|controller-check\|uvc-check>` | `[R/W]` | `spacepro_gaming_*` | Audit HID/UVC, verify MS2130 USB3 `YUY2` vs USB2 `MJPEG`, and SHA-256 install `artemis`, `moonlight`, `moonlight-xr` (real-time 3D stereo), `better-xcloud`, `chiaki-ng`, `alvr`, `wivrn` |
| `spacepro netdeck <run\|status\|discover\|tunnel>` | `[R/W]` | `spacepro_netdeck_*` | Manage `Boulea7/netsight-mr` `netdeck-bridge` (`:9477`), LAN discovery, and loopback tunnels |
| `spacepro captions <run\|status\|speakers\|enroll\|stream>` | `[R/W]` | `spacepro_captions_*` | Manage `Boulea7/holovoice-xr` `holovoice-daemon` (`:9488`, defaults `--provider local`, requires real PCM for `enroll`) |
| `spacepro gazedrop <run\|status\|peers\|send\|tunnel>` | `[R/W]` | `spacepro_gazedrop_*` | Manage `Boulea7/gazedrop-xr` `gazedropd` (`:9499`), LAN peer discovery, file/context-capsule beaming, and tunnels |
| `spacepro mcp install [--target ...]` | `[W!]` | CLI only | Merge the canonical `spacepro mcp serve` entry into agent configs: `claude-code` (`~/.claude.json`), `project` (`./.mcp.json`), `cursor`, `claude-desktop`, `codex` (TOML), `antigravity`, `gemini`, `all`, or any file via `--config`; preserves unrelated keys/tables, writes timestamped `.bak-<UTC>` backups, supports `--dry-run` and the `--confirm` gate. Host config only; not exposed as an MCP tool |
| `spacepro repo audit [path] [--staged] [--allowlist f]` | `[R]` | `spacepro_repo_audit` | Native zero-leak gate extending `scripts/zero-leak-audit.sh`: file:line + stable rule ids (serial, RFC1918/CGNAT/IPv6, tokens, keys, Wi-Fi secrets, `/Users` paths, email, phone) with redacted snippets only; exits `1` on findings. [Repo audit guide](docs/REPO_AUDIT_AND_SHIP.md) |
| `spacepro redact [FILE\|-] [--text s]` | `[R]` | `spacepro_redact` | Streaming stdin/file → stdout redaction filter using the same rule set as `repo audit` and Envelope redaction; PEM blocks collapsed wholesale |
| `spacepro repo ship --dry-run [-m msg] [--allowlist f] [--push] [--create-public-repo --name n]` | `[W!]` | CLI only | Build the gated ship plan (audit → staged guard for `bin/`/`authorized_keys`/`ssh_host_*`/`.apk` → personal-vs-company git identity → `go vet`/`bash -n`/`swiftc` → commit/push/`gh create` steps); plan-only in this revision, never pushes; auto-uses `scripts/repo-audit-allowlist.txt` when present; excluded from MCP |
| `spacepro docs check-links [path...] [--check-anchors]` | `[R]` | `spacepro_docs_check_links` | CI-compatible Markdown gate: relative links (angle brackets, spaces, percent-encoding), GitHub-style heading anchors, `file:line` refs, and code-fence pairing; broken links/anchors/fences exit `2` with a structured report |
| `spacepro qa gallery build --manifest <gallery.yaml\|gallery.json> --out <dir> [--check] [--thumb-width 320]` | `[W]` | `spacepro_qa_gallery_build` | Idempotent declarative evidence gallery: app/media/title/source-category (`real-device`/`desktop`/`render`/`composite` = 真机/桌面/渲染/合成), count/file/SHA-256/category assertions, media copy + `sips` thumbnails (skipped without sips), accessible static `index.html` + `index.json`; `--check` validates only, global `--dry-run` previews the plan. [QA Gallery guide](docs/QA_GALLERY.md) |
| `spacepro <schema\|skill export\|mcp serve\|mcp tools>` | `[R]` | — | Machine-readable CLI schema, compact `SKILL.md` export, stdio MCP server, and MCP tool catalog inspection |
| `spacepro docs search <query> [--limit N] [--scope all\|docs\|skills]` | `[R]` | `spacepro_docs_search` | Offline full-text search over the embedded `docs/*.md` and `skills/*/SKILL.md` corpus; returns file, Markdown heading path, line number and snippet ([Recipe & Docs guide](docs/RECIPES.md)) |
| `spacepro recipe list [--tag <t>]` | `[R]` | `spacepro_recipe_list` | List the embedded declarative recipe library with step counts and maximum safety tier |
| `spacepro recipe show <id> [--set k=v]...` | `[R]` | `spacepro_recipe_show` | Show a recipe's resolved command paths, safety tiers and parameters without executing it |
| `spacepro recipe run <id> [--dry-run] [--confirm] [--set k=v]...` | `[W!]` | `spacepro_recipe_run` | Run a recipe's registered-command sequence in-process through the same Cobra handlers; dynamic `safe`/`modify`/`high_risk` confirmation layering and propagated exit codes ([docs/RECIPES.md](docs/RECIPES.md)) |

### Offline Docs Search & Declarative Recipes

Agents no longer need to guess which document or command to use: `docs search`
indexes the Markdown shipped inside the binary (`go:embed`, so it works offline
from any cwd and matches the built source revision), and `recipe` packages
verified workflows as YAML sequences that only call registered `spacepro`
subcommands. Three read-only recipes ship in `recipes/`: `device-health-check`
(`doctor` + `system root-check`), `apk-delivery-verify` (`system verify-apk`
with `--set package=... --set apk=...`), and `wireless-status-patrol`
(`wireless status`).

```bash
spacepro docs search "UsbFfs reverse" --limit 10 --json
spacepro recipe list --json
spacepro recipe show device-health-check
spacepro recipe run device-health-check --dry-run --json   # plan only, no subprocess
spacepro recipe run device-health-check --json            # read-only, runs immediately
spacepro recipe run apk-delivery-verify \
  --set package=com.example.app --set apk=./app.apk --dry-run --json
```

Recipes containing `modify`/`high_risk` steps follow the same confirmation
contract as standalone commands (non-TTY without `--confirm` exits `4`); the
`recipe run` MCP tool is therefore in the `--allow-write` set. Full format,
tier rules, and authoring guidance: [`docs/RECIPES.md`](docs/RECIPES.md).

---

## Automated Spatial UI Linter & Ergonomics Tokens

`tools/spatial-lint/` is a zero-dependency Node.js (`>= 18`) static analyzer encoding **30 rules** across WebSpatial React (`src/`, `*.webmanifest`, CSS, HTML), Kotlin Spatial Compose (`*.kt`, `AndroidManifest.xml`, `build.gradle.kts`, `network_security_config.xml`), and Android release binaries:

- **Official PICO Counterexamples (`CE-001`–`CE-016`)**: Bans `#fff`/`#000` opaque slabs in favor of Cloud Crystal glass, catches thin/sub-readable fonts, dual stacked headers (`CE-004`), unbacked `Form.Volumetric` 2D slabs, missing modal close lifecycles (`CE-011`), overcrowded workspace rails (`CE-012`), clickable `<div>`/`Box` redraws (`CE-010`), and low-contrast dark button fills (`CE-014`).
- **visionOS -> PICO OS 6 Ergonomics & WebSpatial Rules (`SP-*`)**: Enforces `"xr_main_scene"` + `"baseplate_visibility": "hidden"` (`SP-MANIFEST-*`), flags `autoFocus` keyboard ambushes (`SP-A11Y-001`), `<60px`/`60dp` hit targets (`SP-ERG-001`), `<16px`/`<24px` destructive spacing (`SP-ERG-002`), hover-audio/layout-jump spam (`SP-ERG-003`), and disallowed WebSpatial `<Ornament>` `top`/`topFront`/`topBack` anchors (`SP-WEBSPATIAL-001`).
- **Android Manifest, Binary & Store Redlines**: Pure Node parsers verify `arm64-v8a`-only `useLegacyPackaging = false` (`SP-ANDROID-002`), commented-out PICO perception permissions conflicting with `vibelab.yaml` (`SP-ANDROID-003`), release `cleartextTrafficPermitted="true"` outside RFC 1918/loopback (`SP-ANDROID-004`), ELF64 `PT_LOAD` **16 KB page alignment (`0x4000`, `SP-ELF-16K`)**, **PXRC-Package-R1001** `1024×1024` icon background **100% opaque inscribed circle (`alpha === 255`, `SP-PXRC-R1001`)**, and Vibe Lab posters (`SP-VIBELAB-001`).

Both [`examples/webspatial-react/`](examples/webspatial-react/) and [`examples/spatial-compose-kotlin/`](examples/spatial-compose-kotlin/) ship drop-in **Spatial Ergonomics Token** modules (`spatial-tokens.css` / `spatialTokens.ts` and `SpatialTokens.kt`).

```bash
npm --prefix tools/spatial-lint test
node tools/spatial-lint/cli.mjs --strict examples/
```

---

## Official Software, Accessories & Public Beta Links (官方软件、配件与公测入口)

| Item | Official Link | Notes |
| :--- | :--- | :--- |
| **PICO Connect（PICO 互联）客户端下载** | [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) | macOS / Windows 官方多虚拟屏 & 无线/有线 PCVR 串流客户端（macOS 用户请配合 `spacepro mac audio-guard` 规避重连静音外接 USB 麦的缺陷） |
| **PICO 互联扩展坞 / DP-PCVR 公测报名** | 访问 [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) **拉至页面最底部** | 点击底部的扩展坞公测入口后，页面会跳转到**与个人账号绑定的专属飞书问卷链接**——请自行打开填写，**切勿公开分享或提交个人专属问卷 URL** |
| **官方磁吸近视镜片（¥599）** | 京东自营 [`https://item.jd.com/10238802000353.html`](https://item.jd.com/10238802000353.html) | 强烈建议近视用户选购磁吸镜片替代戴框镜入仓，既保护曲面 Pancake 光学镜片不被刮花，又大幅提升眼动追踪（ETFR / ETAF）精度与佩戴舒适度 |

---

## Companion Open-Source Spatial Ecosystem

| Project | Purpose | Integration with `pico-space-pro-kit` |
| :--- | :--- | :--- |
| [**`Boulea7/netsight-mr`**](https://github.com/Boulea7/netsight-mr) | Real Multi-Protocol Mixed-Reality LAN Scanner with a cyber-optics HUD, Smart-Home Control (HA / Matter / Mi Home / TV / ONVIF / SSH) & Live Video Stream Deck (`:9477`) | Managed via `spacepro netdeck {run,status,discover,tunnel}` and validated with `spatial-lint` + `spacepro system preflight` |
| [**`Boulea7/holovoice-xr`**](https://github.com/Boulea7/holovoice-xr) | 100% Offline Snapdragon 8 Elite (`sherpa-onnx v2.0.3` + `CAM++` + `HY-MT1.5-1.8B`) & 4-Tier Compute 3D Speaker-Anchored Bilingual MR Subtitles (`:9488`) | Managed via `spacepro captions {run,status,speakers,enroll,stream}` and offline model push (`push-offline-models.sh`) |
| [**`Boulea7/gazedrop-xr`**](https://github.com/Boulea7/gazedrop-xr) | Gaze-Lock LAN AirDrop (X25519 4-Symbol Cyber-Sigil), an optical-scan world scanner and consent-gated `.agctx.json` AI Agent Context Capsules (`:9499`, `gazedrop mcp`); legacy fictional narrative branding is being replaced with the original Relay/Capsule skin | Managed via `spacepro gazedrop {run,status,peers,send,tunnel}` + wireless loopback tunnel `:9499` |
| [**`Boulea7/neon-coaster-xr`**](https://github.com/Boulea7/neon-coaster-xr) | Dual-World WebXR VR/MR Interactive Roller Coaster (original *Rainline City / 雨线城* and *Arcane Castle Express* worlds; the v0.1.0 release still ships the pre-rename skin while the rename and original art land) with Comfort Vignette, Passthrough Cockpit & Offline Android APK | Built with `spatial-lint` & 16 KB ELF compliance; sideloadable offline via `spacepro offline sideload` |

> **Brand and IP cleanup.** Several companion projects originally used third-party fictional theme names in their branding and pixel-baked art. This README describes them by function and uses the original replacement names where the rename has landed; the full word classification, rename mapping and cleanup checklist — including technical identifiers (USB VID, kernel config names, compatibility strings) that must stay — is in [`docs/IP_RENAME_MAP.md`](docs/IP_RENAME_MAP.md). The kit's own bundled examples and the `store/` asset library use original skins.

---

## Documentation Index

### December 2026 Community Knowledge Base & Field Bibles (2026-12-15 Unified Release)

| Document | Coverage |
| :--- | :--- |
| [`docs/COMMUNITY_INTELLIGENCE_202612.md`](docs/COMMUNITY_INTELLIGENCE_202612.md) | **首发两周社区深度情报与 20 条传言辟谣综述（12-02 → 12-15）**：官方 OS `6.3.1` / `6.4.0`（12-21 众测 / 01-06 全量）与 DP-PCVR/扩展坞时间线、官方已确认三大平台边界、6 维两周主力体验实测（佩戴/遮光罩吹眼、VST ~35 PPD 与 VAC、办公、PCVR、影院内容、3 风扇与 20/10/5% 低电降频）、留存与退货分析、竞品横评及 20 条传言 Fact-Check |
| [`docs/ACCESSORIES_AND_HARDWARE_MATRIX.md`](docs/ACCESSORIES_AND_HARDWARE_MATRIX.md) | **配件、线材、扩展坞、镜片与外设兼容矩阵**：36 W 亮屏 vs 100 W 息屏供电物理铁律、AMVR LC6 / Ugreen / Baseus / 雷电线、官方 Dock vs 第三方 DP 三合一与供电 HDMI 转 C 避坑、Switch 2 专用线/便携坞、蔡司磁吸镜片扫码与下单渠道、Quest 3/P4U 收纳包、MakerWorld 3D 打印改件、Smartype/P4U 手柄与官方备件维修价参考 |
| [`docs/ECOSYSTEM_TOOLS_AND_IDEAS.md`](docs/ECOSYSTEM_TOOLS_AND_IDEAS.md) | **30+ 公开开源工具目录与高价值未实现生态空白**：按影院 NAS、Linux/HDR/PCVR、文件互传/手机镜像、GMS/跨区商店、原生 PCVR 移植与官方 SDK 分类索引 30+ 开源仓库；明确标出截至 `2026-12-15` 尚无成熟成品的生产力、Apple 生态、AI Agent、社交阅读与硬件空白机会 |
| [`docs/APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md`](docs/APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md) | **Apple 生态 × Apple Watch × PICO Space Pro 无越狱桥接指南**：Mac + iPhone + Apple Watch 协同可行性边界（含 watchOS `CBPeripheralManager` 与 Apple TN3135 限制）、Watch 自动解锁与佩戴联动、Shortcuts/watchOS `URLSession` 遥控与心率 HUD、通用剪贴板脱敏桥接与 MV-HEVC 空间影音管线 |
| [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](docs/PITFALLS_AND_HARDWARE_BUGS.md) & [`docs/pitfalls/registry.yaml`](docs/pitfalls/registry.yaml) | **实战缺陷库与 40 条结构化排障索引（`PIT-001`–`PIT-040`）**：完整整合 `ps_server` 护麦与 VideoToolbox 死锁、HPD 幽灵屏、`UsbFfs` 覆写、72 Hz 频闪、残胶白晕、VST/VAC/左眼对焦、遮光罩吹眼、2.6 W 装包漏电、`WifiDebuggingActivity` 裁剪、OS 6 WebView LMK 崩溃、MR 透视截胡、`SensorManager` 0 IMU、Vibe Lab 云构建红线、IPv4 八进制安全检查与多 Agent 真机冲突 |
| [`docs/TODO_ROADMAP.md`](docs/TODO_ROADMAP.md) | **公开待办与演进路线图（P0/P1/P2）**：CLI/MCP 下一里程碑（共享设备锁、`vibelab preflight`、`spatial-tree`、`thermal-sample`、`ota-forensics`、OBS 清理）、Apple 生态桥接、Space Program 2026（12-19 截止）与 OS `6.4.0` / 2027-01 官方 Dock 真机回归验收清单 |
| [`docs/FAQ.md`](docs/FAQ.md) · [`docs/GLOSSARY.md`](docs/GLOSSARY.md) · [`findings/README.md`](findings/README.md) | **24 条高频问答（含首发两周硬件/系统/生态十问）**、中英术语表与社区实测发现提交流程 |

### Flagship Engineering & Agent Onboarding Guides

| Document | Coverage |
| :--- | :--- |
| [`docs/AGENT_ONBOARDING_PLAYBOOK.md`](docs/AGENT_ONBOARDING_PLAYBOOK.md) | **零基础用户 3 行复制提示词 + AI Agent 端到端一键配置手册**: Bilingual copy-paste prompt boxes for Claude Code / Codex / Antigravity, 4-step physical Developer Mode guide, `scripts/one-click-setup.sh`, MCP wiring, 7-app auto-provisioning, and `scripts/verify-all-repos.sh` multi-repo verification |
| [`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) | **100% Offline AI & Air-Gap Workflows**: Verified `B3110` baseline (`15.0 GB` / `~4.25 GB` Shared Space `MemAvailable`, `183 GB` UFS, `/dev/fastrpc-cdsp`, `libOpenCL.so`, `NCM`, `AX88179`, `exFAT`, `UVC`), `llama.cpp` FastRPC namespace fix & safe `1.8B–3.8B` RAM sizing (`HY-MT1.5-1.8B`, `Qwen2.5-3B`, `Phi-4-mini`), `LiteRT-LM`, full GMS-free `sherpa-onnx v2.0.3` speech stack, zero-router Mac <-> Headset transport matrix (+ `AirgapAP` Watch Unlock conflict warning), split-APK sideloading, Jellyfin/WebDAV/SMB vs Plex, offline `code-server`, and Flight/HSR Travel Mode + IR illuminator checklist |
| [`docs/OFFLINE_OS6_MATRIX.md`](docs/OFFLINE_OS6_MATRIX.md) | **PICO OS 6 Offline Capability Matrix (断网系统能力矩阵)**: store, assistant/voice, cloud data/account media, casting/transport, developer chain, and spatial anchors/peripherals scored across S1 (internet off, LAN up), S2 (airplane mode, USB only) and S3 (airplane mode + reboot cold test) with evidence grades and a 30–45 minute cold-test runbook; every `待冷测` cell needs the user device window before public claims |
| [`docs/CAPABILITY_MAP.md`](docs/CAPABILITY_MAP.md) | **Four-Layer Capability Map (能力地图)**: system baseline anchors, hardware/sensor topology (cameras, dToF, eye/hand/face, controllers, dock), OS/SDK/API layers (Spatial SDK 6.3.4, 170 OpenXR extensions, WebXR/WebSpatial M138, 294 App Functions), the `spacepro` CLI/MCP tool layer, and the bundled examples × capability matrix |
| [`docs/SM8850P_OFFLINE_BENCHMARKS.md`](docs/SM8850P_OFFLINE_BENCHMARKS.md) | **Verified `B3110` (`SM8850P`) Offline Benchmarks & Model Packs**: Retail RAM/UFS/FastRPC/OpenCL/kernel metrics, safe Shared Space XR memory budgets, FastRPC namespace isolation recipe, `sherpa-onnx v2.0.3` ORT `>=1.24.4` verification, and [`scripts/offline-llm-pack.sh`](scripts/offline-llm-pack.sh) SHA-256 downloader & ADB model pusher |
| [`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) | **Community Playbook & OSS Index**: Synthesizing Reddit (`r/VisionPro`, `r/PicoXR`, `r/homeassistant`, `r/selfhosted`), Hacker News, GitHub, and Chinese communities — sticky Beyond-Vision-Pro workflows (`moshVR+tmux`, YubiKey/USB-C cinema monitoring, `GameNative` ARM Steam, 264 g ergonomics, `Apollo+Artemis+BetterDisplay`, `moonlight-android-xr` real-time 3D stereo, `NetSight MR`, `HoloVoice XR`, `GazeDrop XR`, `XRoboToolkit`/`GR00T`/`LeRobot`, ETAF 1 ms PCB bench HUD, `SpatialMP4`/`SecureMR`) |
| [`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) | **Top 15 Community Spatial App & Game Blueprints**: Ranked global & CN community wishlist distilled into 15 build-ready Space Pro architectures with SDK decision tree & contest/monetization playbooks |

### Core Hardware, Wireless, UX, Store & Contest Guides

[七种短局空间游戏设计](docs/SPATIAL_GAME_STUDIES.md)记录了首局玩法、可复用机制、开放素材许可及头显验收条件。

[PICO OS 6 商店应用与开发对照](docs/OS6_APP_EXPLORATIONS.md)列出公开商店条目、系统接口和四种可以独立复现的实验。

| Document | Coverage |
| :--- | :--- |
| [`docs/RECIPES.md`](docs/RECIPES.md) | **Recipe Library & Offline Docs Search**: declarative `recipes/*.yaml` sequences (`recipe list/show/run`), safety-tier confirmation layering and `--dry-run`, the three built-in read-only recipes (device health, APK delivery verify, wireless patrol), `--set` parameters, and `docs search` over the embedded `docs/` + `skills/` Markdown corpus |
| [`docs/CONTESTS_AND_AWARDS.md`](docs/CONTESTS_AND_AWARDS.md) | **PICO Space Program 2026 CN** (`spaceprogram-cn.picoxr.com`), **Global "Build with AI" Devpost**, Vibe Lab, Store Early Access, 10-point 100/100 Award Rubric, employee COI boundaries, and 7-project v2 elevation playbooks (including `GazeDrop XR`) |
| [`docs/VISIONOS_MIGRATION_AND_PITFALLS.md`](docs/VISIONOS_MIGRATION_AND_PITFALLS.md) | **visionOS 1–27** teardowns (12 apps), quantified Cloud Crystal ergonomics, 12 Vision Pro post-launch pitfalls mapped to Space Pro engineering fixes, and Pre-Ship Checklist |
| [`docs/CONTROLLERS_AND_TRACKERS.md`](docs/CONTROLLERS_AND_TRACKERS.md) | **PICO Space Controller (6DoF)** + **PICO Motion Tracker & Waist Version** SDKs, OpenXR bindings (`XR_BD_*`/`XR_PICO_*`), 24-joint `BodyTrackerRole`, HyperSense `50–500 Hz` haptics, and Day-1 hardware runbook |
| [`docs/WIRELESS_AND_NETWORKING.md`](docs/WIRELESS_AND_NETWORKING.md) | **4-layer locked-build wireless persistence** (USB `tcpip 5555` -> Wireless Debugging TLS intents -> `spacepro-sshd` `:2222` -> `tailcat`/`ssh -R` + FlClash VPN), `max_phantom_processes` fix, 5/6 GHz diagnostics, and OBS 4K HTTP-FLV |
| [Mac display inspection](docs/MAC_DISPLAY_CHECK.md) | Read the output resolution, logical size and refresh rate macOS reports for each display. |
| [Mac 三屏桌面现场记录](docs/MAC_THREE_DISPLAY_FIELD_REPORT.md) | 比较扩展坞 HDMI 和 USB-C 两种输入下的物理与虚拟桌面、可选刷新率和实际串流采样。 |
| [开发现场排查笔记](docs/DEVELOPER_FIELD_NOTES.md) | 按症状检查 ADB 映射、空间 Web 入口、APK 升级和投屏有效帧。 |
| [`docs/BUG_REPORTS.md`](docs/BUG_REPORTS.md) | **硬件/系统/官方客户端缺陷台账**：18 条 `BUG-2026-NNN` 登记、状态与外发回执、官方反馈渠道、与坑库的分工 |
| [`docs/BUG_REPORT_TEMPLATE.md`](docs/BUG_REPORT_TEMPLATE.md) | **中英双语缺陷报告模板**：复现步骤、设备信息占位、量化证据与提交前脱敏自检清单 |
| [`docs/DOD_QUALITY_GATE.md`](docs/DOD_QUALITY_GATE.md) | **完成定义质量门**：PR/Release 两档闸门、L1–L9 量化阈值（soak/帧率/内存/UX/玻璃/无障碍/安全/证据/i18n）、九镜头评审与 PR 勾选清单 |
| [`docs/DEVICE_ACCEPTANCE_SPEC.md`](docs/DEVICE_ACCEPTANCE_SPEC.md) | **设备验收规范**：八步验收流水线、runbook 蓝本、`report.json`/`DEVICE_QUEUE` 契约、证据目录、脱敏标准与时间窗 SOP（可执行脚本由 `scripts/acceptance/` 落地） |
| [`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](docs/MAC_WATCH_1PASSWORD_UNLOCK.md) | **Zero-bypass Mac × Apple Watch × 1Password** workflow while wearing Space Pro: Watch Auto Unlock (sharingd evidence), `op` CLI & SSH Agent Secure Enclave, `/etc/pam.d/sudo_local`, the 3-step CLI wear-guard delivery (`mac watch-check` → `keepawake install --dry-run` → `--confirm`, serial/PATH pinning plus runtime transport failover), real-device acceptance record table, and Agent secret-fetching rules; manual script/plist fallback |
| [`docs/SPATIAL_DEV_ROUTES.md`](docs/SPATIAL_DEV_ROUTES.md) | Unity C# (`6.3.2` + Spatial Adapter `6.3.0`), Spatial Compose Kotlin (`6.3.4`), WebSpatial React (`@webspatial/react-sdk@2.0.0`), Chromium M138 WebXR, and Native OpenXR comparison & quickstarts |
| [`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md) | Real-device display/HDR modes, 12+1 camera & dToF topology, 170 OpenXR runtime extensions, built-in ADB diagnostic binaries, and Android 16 `Gunyah` AVF boundaries |
| [`docs/APP_FUNCTIONS_CATALOG.md`](docs/APP_FUNCTIONS_CATALOG.md) | Full sanitized on-device inventory of all **294** verified PICO OS 6 App Functions across **14** system packages with safety tiers |
| [`docs/MCP_TOOL_COUNTS.md`](docs/MCP_TOOL_COUNTS.md) | **MCP 工具计数真值台账 / MCP tool count ledger**: per-group read-only/total counts generated by `make mcp-counts` from the merged Cobra tree, the exact `mcp tools --json` reproduction commands, and the no-handwritten-numbers drift rule |
| [`docs/DEVICE_SNAPSHOT.md`](docs/DEVICE_SNAPSHOT.md) | **`spacepro device snapshot` field guide**: verified read-only `getprop`/`pm list`/`dumpsys`/`ls` formats (transport, battery, thermal, diskstats, MLO, ANR), health thresholds, redacted JSON + Markdown artifacts, `--dry-run` recipe, `device diff`, and the doctor/snapshot division of labor |
| [`docs/APP_LIFECYCLE.md`](docs/APP_LIFECYCLE.md) | **`spacepro app` lifecycle field guide**: verified read-only `pm list`/`pm path`/`dumpsys package`/`resolve-activity`/`ls -l` formats, `aapt2`/`apkanalyzer` APK inspection, package/launch-activity records, `[R]/[W!]` tiers, `--dry-run`/`--confirm` examples, and the read-only boundary for a headset in daily use |
| [`docs/TOOLCHAIN_AND_WORKFLOWS.md`](docs/TOOLCHAIN_AND_WORKFLOWS.md) | `PDC 1.5.1`, `@picoxr/pico-cli@1.0.0`, rootless `spacepro-sshd` / `tailcat`, OBS native 4K HTTP-FLV, Tailscale vs FlClash coexistence, and `scrcpy --no-audio` rules |
| [`docs/DISTRIBUTION_AND_STORE.md`](docs/DISTRIBUTION_AND_STORE.md) | Packaging, sideloading, `WebRouterActivity`, `arm64-v8a` + 16 KB ELF alignment, `PXRC-Package-R1001` layered icons, **Vibe Lab cloud-build hard rules & 5-star rubric (Dec 2026)**, China Store rules, and `CE-001`–`CE-016` |
| [`docs/APK_AUDIT.md`](docs/APK_AUDIT.md) | **`spacepro system apk-audit` / `apk-compare` field guide**: per-build delivery verification (badging, signer cert SHA-256, `zipalign -P 16`, ELF `PT_LOAD 0x4000`, ZIP CRC, `packages.json` reconciliation, read-only device match), prefix hash diffs, exit codes, and toolchain resolution |
| [`docs/DEVICE_QA_CLI.md`](docs/DEVICE_QA_CLI.md) · [`docs/MEDIA_GATE.md`](docs/MEDIA_GATE.md) · [`docs/QA_LEDGER_RECONCILE.md`](docs/QA_LEDGER_RECONCILE.md) | **Device QA, Media Privacy/OCR Gate & Evidence Ledger**: `apk preflight`, `system smoke`, `xr wake-shot`, `xr soak-report`, `wireless watch`, `media *` OCR/provenance gate, and `qa` three-state ledger verification |
| [`docs/MAC_CONNECT_DOCTOR.md`](docs/MAC_CONNECT_DOCTOR.md) · [`docs/CAST_MEASURE_ACCEPT.md`](docs/CAST_MEASURE_ACCEPT.md) · [`docs/DEVICE_CAPTURE_GUARD.md`](docs/DEVICE_CAPTURE_GUARD.md) | **Diagnostic & Capture Guard Runbooks**: `mac connect-doctor`/`replug-drill`, `cast measure`/`diagnose`/`accept`, and `device ready`/`reconnect`/`wait` PNG sentinel guards |
| [`docs/ECOSYSTEM_AND_REVIEWS.md`](docs/ECOSYSTEM_AND_REVIEWS.md) | Verified launch specs (264g/390g, 100 Gbps 4.2 mm fiber, 9000 nit/45 PPD/1 ms ETAF, Luna 13-sensor <10 ms VST, Smartype, early-2027 Dock, Cloud Crystal, Seedance Space & PICO Story), creator reviews, and official GitHub directory |
| [`docs/IP_RENAME_MAP.md`](docs/IP_RENAME_MAP.md) | **IP / trademark cleanup map (IP 与商标口径清理映射)**: four-class word policy, original rename table (OptiScan/光鉴, Relay/接力, Cyber Optics, Metro Frost, Rainline City/雨线城), cleanup checklist, and owner decision points |
| [`docs/compliance/README.md`](docs/compliance/README.md) | **Store Compliance Index (上架合规索引)**: CN/Global store channels, Vibe Lab / Early Access / test channels, entity & account rules, arm64-only + 16 KB + package-name + R1001 icon requirements, and the ten-step listing flow |
| [`docs/reviews/README.md`](docs/reviews/README.md) | **Reviews index (评审索引)**: sanitized four-view review summary, loopback-server security checklist, and [`TRACING_APPS_COMPARE.md`](docs/reviews/TRACING_APPS_COMPARE.md) donor-vs-base migration checklist |
| [`docs/handoff/KIT_GAPS_REGISTER.md`](docs/handoff/KIT_GAPS_REGISTER.md) | **Knowledge Gaps Register (缺口登记册)**: deduplicated gap analyses across connectivity, CLI/MCP kernel, platform capability domains, example UX, and compliance |
| [`docs/PLAYSTATION_AND_BEYOND_VISION.md`](docs/PLAYSTATION_AND_BEYOND_VISION.md) | PlayStation Remote (`Artemis`/`Chiaki`/`PXPlay`), DualSense HID kernel map, MS2130 USB-C UVC capture, and Space Pro capabilities beyond Vision Pro |
| [`docs/REPO_AUDIT_AND_SHIP.md`](docs/REPO_AUDIT_AND_SHIP.md) | **Public-repo zero-leak gate**: `spacepro repo audit` rule ids/exit codes/allowlist, `spacepro redact` streaming filter, `spacepro repo ship --dry-run` plan, pre-push hook and `scripts/zero-leak-audit.sh` integration |
| [`docs/IDEAS.md`](docs/IDEAS.md) | Geek workflow ideas & platform boundary notes |
| [`docs/QA_GALLERY.md`](docs/QA_GALLERY.md) | **Declarative QA Evidence Gallery & Markdown Link Gate**: `spacepro qa gallery build` manifest schema (apps/media/titles/source categories 真机/桌面/渲染/合成), idempotent static HTML + `index.json`, SHA-256/count/category assertions, `sips` thumbnails, `--check`/`--dry-run`, and `spacepro docs check-links` anchor/fence rules wired into CI with the Python fallback |

---

## Quick Start

Four paths lead to the same `spacepro` binary and the same local MCP server. Pick the one that matches how you want to install; every path then shares the headset connection and MCP wiring steps in [After any path](#after-any-path) below.

| Path | Best for | Prerequisites |
| :--- | :--- | :--- |
| **A. Download a Release** | Use the CLI now, no Go toolchain | macOS / Linux, `curl`, `shasum` (macOS) or `sha256sum` (Linux) |
| **B. One-command `install.sh`** | Non-technical users who want a single command | `bash` + `curl` (or `wget`) + `shasum`/`sha256sum`; no Go toolchain |
| **C. Build from source** | Developers and contributors | Go 1.24+, `make`, host tools listed in [`docs/TOOLCHAIN_AND_WORKFLOWS.md`](docs/TOOLCHAIN_AND_WORKFLOWS.md) |
| **D. Ask your AI Agent** | Zero-tech onboarding with Claude Code / Codex / Antigravity / Cursor | An AI coding agent and this repository |

> The Path A commands were walked through in a clean temporary directory against the published `v0.3.0` release: the `spacepro-darwin-arm64` asset passed `SHA256SUMS.txt` verification and printed `spacepro version 0.3.0`. That historical `v0.3.0` artifact carried **33 read-only / 61 total** MCP tools. On the current unified development tree, MCP tool counts are derived dynamically from the Cobra registry — check the authoritative per-group truth table in [`docs/MCP_TOOL_COUNTS.md`](docs/MCP_TOOL_COUNTS.md) (`make mcp-counts` / `make mcp-counts-check`) or run `spacepro mcp tools --json` on the binary you installed.

### Path A — Download the verified Release binary

Open the [Releases page](https://github.com/Boulea7/pico-space-pro-kit/releases) and choose the asset for your platform:

| Asset | Platform |
| :--- | :--- |
| `spacepro-darwin-arm64` | macOS on Apple Silicon (M1–M4) |
| `spacepro-linux-amd64` | Linux x86_64 |
| `spacepro-linux-arm64` | Linux ARM64 |
| `spacepro-sshd-arm64` | Device-side rootless SSH server; normally deployed by `make bootstrap-ssh` or `spacepro wireless up`, not downloaded by hand |

```bash
VERSION=v0.3.0   # use the newest tag shown on the Releases page
ASSET=spacepro-darwin-arm64   # replace with your platform asset

# 1. Download the binary and the checksum manifest into one directory
curl -fL -O "https://github.com/Boulea7/pico-space-pro-kit/releases/download/${VERSION}/${ASSET}"
curl -fL -O "https://github.com/Boulea7/pico-space-pro-kit/releases/download/${VERSION}/SHA256SUMS.txt"

# 2. Verify this asset against its manifest line
grep " ${ASSET}$" SHA256SUMS.txt | shasum -a 256 -c        # macOS
grep " ${ASSET}$" SHA256SUMS.txt | sha256sum -c             # Linux

# 3. Install onto your PATH
chmod +x "${ASSET}"
sudo mv "${ASSET}" /usr/local/bin/spacepro
#    Without sudo: mkdir -p ~/.local/bin && mv "${ASSET}" ~/.local/bin/spacepro
#    then add ~/.local/bin to PATH in ~/.zshrc or ~/.bashrc.

# 4. Smoke test (read-only; safe with no headset attached)
spacepro --version
spacepro doctor --json
```

If the verification line does not print `OK`, delete the downloaded file and re-download it; never run a binary whose SHA-256 does not match the manifest.

### Path B — One-command installer (`install.sh`)

The root-level [`install.sh`](install.sh) automates Path A: it detects OS/architecture (`darwin/linux` × `arm64/amd64`), downloads the matching asset together with the release `SHA256SUMS(.txt)` manifest, verifies the asset's SHA-256 by its manifest line and aborts on any mismatch before installing, installs to `~/.local/bin/spacepro` (no sudo), prints PATH guidance (or appends an idempotent export to `~/.zshrc`/`~/.bashrc` with `--add-path`), runs `spacepro --version` as a smoke test, and supports `--dry-run` with no downloads or writes. It only needs `bash`, `curl`/`wget`, and `shasum`/`sha256sum`.

```bash
# Preview first — downloads nothing and changes nothing
curl -fsSL https://raw.githubusercontent.com/Boulea7/pico-space-pro-kit/main/install.sh | bash -s -- --dry-run

# Run for real after reviewing the preview
curl -fsSL https://raw.githubusercontent.com/Boulea7/pico-space-pro-kit/main/install.sh | bash

# Or, from a checkout of this repository, preview and run the local script:
./install.sh --dry-run
./install.sh
```

The same script is published as a release asset by the release workflow (`releases/latest/download/install.sh`) once the next release is published. On Windows, use the Path A `spacepro-windows-amd64.zip` asset; `install.sh` prints the manual ZIP steps under Git-Bash/MSYS/Cygwin.

### Path C — Build from source

Requires Go 1.24+ (`go version`) and GNU Make. The build produces the host CLI at `bin/spacepro` and the device SSH server at `bin/spacepro-sshd-arm64`.

```bash
git clone https://github.com/Boulea7/pico-space-pro-kit.git
cd pico-space-pro-kit

# Build native host `bin/spacepro` + device `bin/spacepro-sshd-arm64` (with RFC 4254 ssh -R support)
make build

# Cross-compile darwin/arm64, linux/arm64, linux/amd64 + spacepro-sshd-arm64
make build-all

# Run Go vet & race tests, spatial-lint unit tests + strict examples check, bash syntax, Swift/Python checks
make test

# Run pre-commit zero-leak audit
make audit
```

The commands in [After any path](#after-any-path) below use `./bin/spacepro` for the source build. If you installed via Path A or B, replace `./bin/spacepro` with `spacepro`.

### Path D — Let your AI Agent run the setup (3-line prompt)

Point Claude Code, Codex, Antigravity, or Cursor at this repository and paste the bilingual prompt shown at the top of this README, or the copy-ready version in [`docs/AGENT_ONBOARDING_PLAYBOOK.md`](docs/AGENT_ONBOARDING_PLAYBOOK.md):

> *"Read `skills/spacepro-zero-to-hero/SKILL.md` and `docs/PITFALLS_AND_HARDWARE_BUGS.md`, then set up my PICO Space Pro end-to-end with wireless loopback bridge, macOS mic guard, MCP server, and auto-provisioned companion apps."*

The agent follows the same read-only probe → `--dry-run` preview → one explicit confirmation → apply → verify rhythm in [`skills/spacepro-zero-to-hero/SKILL.md`](skills/spacepro-zero-to-hero/SKILL.md) and the [`scripts/one-click-setup.sh`](scripts/one-click-setup.sh) bootstrapper. It can build from source (Path C) or install a verified release (Path A/B); no Go or adb experience is required from the user.

<a id="after-any-path"></a>
### After any path — 1. Permanent Wireless Parity & Audio Guard (Zero `UsbFfs` Wipe)

```bash
# 1. Disable Android 16 Phantom Process Killer
./bin/spacepro system phantom-fix --confirm

# 2. Install WireGuard loopback bridge LaunchAgent + 1Password-safe ~/.ssh/config.d/spacepro.conf
./bin/spacepro wireless bridge-install --confirm

# 3. Deploy upgraded spacepro-sshd + tailcat + wireless TCP (or ssh -R) reverse tunnels for all 8 app ports
./bin/spacepro wireless up --confirm

# 4. Protect macOS external USB mics against PICO Connect ps_server mute/hijack bug
./bin/spacepro mac audio-guard install --prefer-mic "<your-usb-mic>" --fix-pico-settings --confirm

# 5. Unplug USB-C and verify everything is green!
./bin/spacepro wireless doctor
./bin/spacepro doctor

# 6. (macOS, optional) Wear-linked keepawake + Apple Watch/1Password chain:
#    read-only baseline -> preview pinned-serial LaunchAgent plan -> confirm install
./bin/spacepro mac watch-check --json
./bin/spacepro mac keepawake install --dry-run --json
./bin/spacepro mac keepawake install --confirm
#    Live wear/Watch/op acceptance needs the user present; see
#    docs/MAC_WATCH_1PASSWORD_UNLOCK.md section 5 (3-step path + acceptance table).
```

### After any path — 2. Connect Your AI Agent via Skills & MCP

```bash
# One-click registration of the built binary into Claude Code (~/.claude.json, user scope).
# Preview the merge first (reads existing config, writes nothing), then apply with --confirm.
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --dry-run
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --confirm

# Team-shared project config (./.mcp.json), or every detected client at once:
./bin/spacepro mcp install --target project --binary "$(pwd)/bin/spacepro" --confirm
./bin/spacepro mcp install --target all --binary "$(pwd)/bin/spacepro" --confirm
# Other targets: codex (~/.codex/config.toml), cursor, claude-desktop, antigravity, gemini;
# any other JSON/TOML client config: --config /path/to/mcp_config.json
# Add --mode allow-write to register the MCP server with mutating tools enabled (default: --readonly).

# Export compact SKILL.md into Antigravity / Claude Code / Codex / Cursor
./bin/spacepro skill export --target antigravity --out ~/.gemini/antigravity/skills

# Inspect every available MCP tool (read-only vs write; counts are live-derived)
./bin/spacepro mcp tools --json
./bin/spacepro mcp tools --allow-write --json

# Start stdio JSON-RPC 2.0 MCP server (default --readonly; pass --allow-write for mutations)
./bin/spacepro mcp serve --readonly

# Runtime knobs (flags or environment): per-call timeout, concurrency cap, output cap.
# --timeout accepts a Go duration (180s, 2m) or plain seconds (180), like SPACEPRO_MCP_TIMEOUT.
SPACEPRO_MCP_TIMEOUT=180 SPACEPRO_MCP_MAX_CONCURRENCY=4 \
  ./bin/spacepro mcp serve --allow-write --timeout 180 --max-concurrency 4
```

The install command merges into existing configs without dropping other servers or keys and keeps a timestamped backup (`<config>.bak-<UTC>`); restart the agent after installing. The manual `mcpServers` JSON snippet in [Agent Onboarding Playbook](docs/AGENT_ONBOARDING_PLAYBOOK.md) remains the fallback for unsupported clients.

### All Make Targets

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

<a id="data-and-privacy"></a>
## Data & Privacy (数据与隐私)

`spacepro` is a local-first developer tool. In one sentence: **device data never leaves your computer or headset through the kit itself, and every artifact you share can be redacted and audited first.**

- **Local-only data path.** The CLI talks to the headset over USB (`adb`) or over your own LAN/loopback transports (`adb forward` on `127.0.0.1`, the rootless `spacepro-sshd`/`tailcat` loopback, Wi-Fi ADB). Screenshots, spatial captures, recordings, logcat, crash tombstones, and acceptance evidence are written to paths you pass on the command line (for example `./spacepro-shot.png` or `docs/device-evidence/`). The `spacepro` binary contains no telemetry or analytics code; its own HTTP calls target the headset and the companion-app endpoints you configure. Downloads of official tooling come from the documented GitHub / PICO / Tailscale / Hugging Face sources via Make targets or scripts you invoke explicitly.
- **Redaction is on by default.** Human TTY, JSON/NDJSON, MCP, and support-bundle output all pass through `RedactValue`/`RedactString`, which masks device serials (`PB3110…`), RFC 1918 and Tailscale CGNAT addresses, Bearer tokens, GitHub/Tailscale/API keys, SSH private keys, and internal URLs as `<REDACTED_*>` placeholders. Use `--no-redact` only for local debugging on a trusted machine. Redaction applies to command output, not to raw evidence files you saved yourself — treat those files as sensitive.
- **Audit before sharing.** Run `make audit` (`scripts/zero-leak-audit.sh`) before committing or sending logs, screenshots, or bug reports; CI runs the same audit. The bilingual report template [`docs/BUG_REPORT_TEMPLATE.md`](docs/BUG_REPORT_TEMPLATE.md) includes an 8-item redaction checklist, and the sanitized ledger [`docs/BUG_REPORTS.md`](docs/BUG_REPORTS.md) shows what a shareable report looks like.
- **MCP is local and least-privilege.** `spacepro mcp serve` is a stdio JSON-RPC server on your own machine and defaults to the read-only tool catalog (the live count is `spacepro mcp tools --json`; the pinned per-group ledger is [`docs/MCP_TOOL_COUNTS.md`](docs/MCP_TOOL_COUNTS.md)); mutating tools require `--allow-write`, and mutating CLI commands require `--confirm`/`--yes` when run non-interactively. Your AI client handles its own model traffic and prompts under its own privacy terms; the kit does not proxy, store, or transmit them.
- **Repository hygiene.** [`.gitignore`](.gitignore) excludes `bin/`, `build/`, `node_modules/`, logs, APKs, and common media extensions; `authorized_keys`, host keys (`ssh_host_*`), and `tailcat.addr` are never committed. Intentional store media is tracked explicitly with a SHA-256 ledger in [`store/LEDGER.json`](store/LEDGER.json) and a tested validator. See also [Security & Zero-Leak Notes](#security-zero-leak-notes).

A formal bilingual privacy policy (publisher legal entity, contact email, effective date, and age-rating channel) is being prepared and will be linked from this section once the publisher confirms the legal details; the bullets above are the current technical data-handling statement.

---

## Repository Layout

| Path | Role |
| :--- | :--- |
| [`cmd/spacepro/`](cmd/spacepro/main.go) & [`internal/`](internal/) | `spacepro` Go Super-CLI & MCP server (`cli`, `adb`, `app`, `device`, `repo`, `repoaudit`, `wireless`, `xr`, `system`, `cast`, `gaming`, `mac`, `offline`, `netdeck`, `captions`, `gazedrop`, `schema`, `mcp`) |
| [`cmd/spacepro-sshd/`](cmd/spacepro-sshd/main.go) | Rootless Ed25519 SSH server (`linux/arm64`, `/data/local/tmp`, supports `direct-tcpip` & `tcpip-forward` / `ssh -R`) |
| [`tools/spatial-lint/`](tools/spatial-lint/README.md) | Zero-dependency Node.js Spatial UI & Store compliance linter (30 rules: `CE-001`–`CE-016`, `SP-*`, 16 KB ELF, `R1001`) |
| [`tools/spatial-cast/`](tools/spatial-cast/spatial_cast.swift) | macOS HTTP MJPEG/JPEG server wrapping `adb exec-out screencap --spatial` |
| [`skills/spacepro/SKILL.md`](skills/spacepro/SKILL.md) | Compact CLI/MCP operational agent skill |
| [`skills/spacepro-zero-to-hero/SKILL.md`](skills/spacepro-zero-to-hero/SKILL.md) | Turnkey beginner-to-expert agent onboarding & 6-app auto-provisioning playbook |
| [`examples/`](examples/) | Upgraded `webspatial-react` & `spatial-compose-kotlin` token kits, Day-1 6DoF & 3-point Motion Tracker test harness ([`examples/controller-tracker-harness/`](examples/controller-tracker-harness/)), plus `webxr-webspatial`, `unity-spatial`, `spatialml-litert`, `openxr-native` |
| [`scripts/`](scripts/) | Executable Bash automation including [`one-click-setup.sh`](scripts/one-click-setup.sh), [`verify-all-repos.sh`](scripts/verify-all-repos.sh), [`offline-llm-pack.sh`](scripts/offline-llm-pack.sh), gaming APK, workspace, audio, stay-awake, and zero-leak audit scripts |
| [`docs/`](docs/) | PICO Space Pro and PICO OS 6 engineering guides and field reports |
| [`store/`](store/README.md) | PICO Store asset library for GazeDrop XR and Tracing Table: named 1024/2560 px icons, posters, detail shots and a clip with `LEDGER.json` + `SHA256SUMS` and a zero-dependency validator (`node store/validate-store-assets.mjs`) |
| [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | Automated CI for Go race tests, cross-builds, `spatial-lint`, script checks, zero-leak audit, and doc link validation |

---

<a id="security-zero-leak-notes"></a>
## Security & Zero-Leak Notes

The end-to-end data-handling summary — local data path, default redaction, audit entry points, and MCP least-privilege — is in [Data & Privacy](#data-and-privacy) above. The operational repository-hygiene rules are below.

- `authorized_keys`, host keys (`ssh_host_*`), `tailcat.addr`, build outputs (`bin/`, `dist/`), and logs are excluded via [`.gitignore`](.gitignore) and are never committed.
- Run `make audit` (`scripts/zero-leak-audit.sh`) before every commit to catch device serials (`PB3110*`), RFC 1918 LAN IPs, Tailscale CGNAT IPs, API tokens, or SSH private/public keys.
- `spacepro` defaults to redacting serials, LAN/Tailscale IPs, Bearer tokens, API keys, and internal URLs in TTY, JSON, MCP, and support-bundle output.
- Never run untrusted listeners on open public Wi-Fi; keep `authorized_keys` restricted to your own hardware keys and prefer loopback WireGuard (`tailcat`) or `adb forward` (`127.0.0.1`).

## License

MIT — see [`LICENSE`](LICENSE).
