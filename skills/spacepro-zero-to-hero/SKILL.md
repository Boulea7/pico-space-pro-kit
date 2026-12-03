---
name: spacepro-zero-to-hero
description: Turnkey zero-to-hero setup playbook enabling any AI coding agent (Claude Code, Codex, Antigravity, Cursor) to guide a non-technical user from unboxing PICO Space Pro to full wireless parity, macOS mic protection, MCP integration, offline AI readiness, and zero-click auto-provisioning of OpenLark, Persona, Buffin, NetSight MR, HoloVoice XR, and GazeDrop XR.
---

# PICO Space Pro Zero-to-Hero Agent Playbook

Use this playbook when a user says **"read this repo and set up my PICO Space Pro"** (even if they have never used `adb`, SSH, or Android developer tools). Execute read-only probes first, preview mutating steps with `--dry-run`, and ask the user for one clear confirmation before running `--confirm` mutations or host LaunchAgent installs.

---

## Non-Negotiable Safety Rules (Read Before Running Anything)

1. **Zero Secret Leakage**: NEVER print, log, or commit `tailcat.addr` contents, SSH private keys, API keys, pairing tokens, cookies, device serials (`PB3110*`), RFC 1918 LAN IPs, Tailscale CGNAT IPs, or company internal hostnames. Run `spacepro repo audit` (or `./scripts/zero-leak-audit.sh`) before every public push and pipe ad-hoc logs through `spacepro redact`.
2. **Never Kill `PICO Connect` / `ps_server`**: Never run `pico_connect.stop_streaming` or launch `PDC 1.5.1` cast takeover while PICO Connect is active.
3. **Never Trigger `UsbFfs` Reverse Overwrite**: NEVER run `adb -s <usb-serial> reverse ...` when wireless parity (`127.0.0.1:15555`) is active — doing so rebinds device-side tunnels to `UsbFfs` and wipes ALL 8 app tunnels the moment USB is unplugged! Always bind reverse ports on `127.0.0.1:15555` or use `spacepro-sshd` `ssh -R`.
4. **Never Run `scrcpy` Without `--no-audio`**: Always use `spacepro cast camera`.
5. **Never Call OBS `SetVideoSettings`**: On macOS OBS `33.0.3`, it triggers a Qt crash; edit `basic.ini` while OBS is closed and remove `.sentinel/run_*`.
6. **Never Use `rm -rf`** or attempt bootloader unlock on locked retail `B3110` (`ro.boot.flash.locked=1`).

---

## Phase 0 — Build `spacepro` & Inspect Host Prerequisites

Run inside the cloned `pico-space-pro-kit` repository:

```bash
# 1. Build host CLI (bin/spacepro) and Android arm64 SSHD (bin/spacepro-sshd-arm64 with tcpip-forward!)
make build

# 2. Check installed host tools
command -v adb tailcat pico-cli ffmpeg go node || true

# 3. Optional macOS dependency installs (ask user before installing missing packages)
# brew install android-platform-tools tailcat ffmpeg
# npm install -g @picoxr/pico-cli
```

Verify `./bin/spacepro doctor --json` and check whether a Space Pro is already connected over USB or wireless `127.0.0.1:15555`.

---

## Phase 1 — Guide the User to Enable Developer Mode (First Time Only)

If `adb devices` shows no Space Pro, give the user these exact 4 steps in plain language (no jargon):

1. Put on PICO Space Pro and open **Settings → General → About (设置 → 通用 → 关于本机)**.
2. Tap **OS / Software Version (软件版本号) 7 times** until it says **"Developer Mode enabled (已处于开发者模式)"**.
3. Go back to **Settings → General → Developer Options (开发者选项)** and turn ON **USB Debugging (USB 调试)**.
4. Connect the Space Pro compute puck to the Mac/PC using a **full-featured USB-C data cable** (not a charge-only cable). Inside the headset, check **"Always allow from this computer (一律允许)"** and tap **Allow**.

- **Official Software & Accessories to Share with Beginners**:
  - **PICO Connect (PICO 互联)**: `https://www.picoxr.com/cn/software/pico-connect`
  - **PICO Connectivity Dock / DP-PCVR Public Beta**: Scroll to the very bottom of `https://www.picoxr.com/cn/software/pico-connect` (opens a personal account-bound Feishu survey — tell the user to fill it out themselves and never share their personal survey URL publicly!).
  - **Official Magnetic Prescription Lenses (¥599)**: `https://item.jd.com/10238802000353.html` (recommended over glasses to protect Pancake lenses and keep eye-tracking / ETAF accurate).

Confirm with `adb devices` before moving to Phase 2.

---

## Phase 2 — 1-Command Permanent Wireless Bridge & Anti-Pitfall Hardening

This eliminates ALL 4 major wireless pitfalls in one shot:
- Android 16 Phantom Process Killer (`max_phantom_processes=2147483647`),
- macOS Local Network privacy silent `No route to host` (via WireGuard P2P loopback `127.0.0.1:{15555,12222,13342}`),
- OpenSSH `10-1password.conf` global `IdentityAgent` stall (via `~/.ssh/config.d/spacepro.conf` with `IdentityAgent none` + `UseKeychain yes`),
- `UsbFfs` reverse overwrite (strictly binds reverse tunnels on wireless TCP or `ssh -R`!).

```bash
# 1. Preview first (safe read-only dry-run)
./bin/spacepro system phantom-fix --dry-run --json
./bin/spacepro wireless bridge-install --dry-run --json
./bin/spacepro wireless up --dry-run --json

# 2. Apply with explicit user confirmation (keep USB plugged for ~5 seconds)
./bin/spacepro system phantom-fix --confirm --json
./bin/spacepro wireless bridge-install --confirm --json
./bin/spacepro wireless up --tunnel-mode adb --confirm --json
# Or use `--tunnel-mode ssh-r` to route reverse tunnels through upgraded `spacepro-sshd` (zero adbd dependency!)

# 3. Unplug the USB-C cable and verify full wireless parity!
./bin/spacepro wireless doctor --json
adb -s 127.0.0.1:15555 reverse --list   # Verify NO "UsbFfs" entries!
ssh -T spacepro 'uname -a'
```

### Wi-Fi & Streaming Health Check
Inspect `./bin/spacepro doctor --json`:
- If Space Pro is on **2.4 GHz** (`137–258 Mbps`), advise splitting router SSIDs to lock the headset onto **5 GHz (non-DFS channel 36–48 or 149–161) / 6 GHz**.
- If the user streams on macOS and sees periodic **60-second micro-stutters**, explain the **macOS AWDL Channel 149** cause and recommend pinning the 5 GHz router to Channel `149` (zero disruption to Apple Watch Unlock / AirDrop).

---

## Phase 3 — Protect macOS External Microphones (`PICO Connect` Defect Guard)

Even when PICO mic is OFF (`audio.mic=false`), `PICO Connect TMP/settings.json` retains `audio.changeDefaultMic=true`, causing `ps_server` to hardware-mute external USB mics (`mute=1`) and steal Default Input to `PICO 虚拟麦克风` on every reconnect!

```bash
# 1. Audit current PICO Connect settings.json & live CoreAudio state
./bin/spacepro mac audio-guard audit --json

# 2. Fix settings.json AND install zero-polling Swift CoreAudio LaunchAgent
#    Replace "<mic-substring>" with user's USB mic name (e.g., "BOYA", "Shure", "Yeti", "MacBook Pro Microphone")
./bin/spacepro mac audio-guard install \
  --prefer-mic "<mic-substring>" \
  --fix-pico-settings \
  --confirm --json

# 3. Verify LaunchAgent is loaded and active
./bin/spacepro mac audio-guard status --json
```

Optional macOS comfort upgrades (always read-only check first):
- `./bin/spacepro mac watch-check --json` (verifies Apple Watch Auto Unlock + 1Password Watch + `/etc/pam.d/sudo_local` without any bypasses).
- `./bin/spacepro mac keepawake --follow-wear` (prevents Mac sleep only while headset `mProximityPositive=true`).
- `./bin/spacepro cast obs-doctor --strict --json` (if user records/shares 4K HTTP-FLV in OBS).

---

## Phase 4 — Wire `spacepro` MCP Server into the User's AI Agent

Verify available MCP tools:
```bash
./bin/spacepro mcp tools --json
./bin/spacepro mcp tools --allow-write --json
```

Add the `spacepro` stdio MCP server to the user's client config (replace `/path/to/pico-space-pro-kit/bin/spacepro` with the absolute built binary path; start with `--readonly` and switch to `--allow-write` only when the user wants autonomous mutations):

```json
{
  "mcpServers": {
    "spacepro": {
      "command": "/path/to/pico-space-pro-kit/bin/spacepro",
      "args": ["mcp", "serve", "--readonly"]
    }
  }
}
```

Optionally export the compact skill into the user's agent skill directory:
```bash
./bin/spacepro skill export --target antigravity --out ~/.gemini/antigravity/skills
# Supports: claude-code | codex | antigravity | cursor | all
```

---

## Phase 5 — Zero-Click Auto-Provisioning for the 6 Spatial Companion Apps

Ensure all 8 loopback reverse ports are active on wireless `127.0.0.1:15555` (or USB `spacepro offline tunnel --profile all --mode adb` when traveling offline):
`3333, 8081, 18660, 18662, 19514, 9477, 9488, 9499`.

Then provision each installed app so the user lands directly into live, real data/agents with **ZERO manual pairing walls**:

### 1. OpenLark Spatial (`:3333` Web/API + `:8081` Agent API)
- Confirm local OpenLark server is listening on `127.0.0.1:3333`.
- Install APK wirelessly (`adb -s 127.0.0.1:15555 install -r -g <openlark-spacepro.apk>`).
- Run `open-lark/scripts/spacepro-provision-local.sh` (uses Cookie-based auth — **never** print or log cookies/tokens!). If Owner Auth requires interactive Passkey/TOTP, prompt the user to sign in inside the headset or desktop PKCE flow.

### 2. Persona Spatial (`:18660` HTTP + `:18662` TLS)
- Confirm local `persona-hub` is running and exposes live Claude Code / Codex / Antigravity / Herdr / Orca sessions.
- Install APK wirelessly and run `persona/scripts/spacepro-auto-pair.sh` (silently mints a loopback pair link via `persona-hub pair --android` and sends it directly to `LaunchActivity`, saving the durable token in `AndroidKeyStore` without printing it).

### 3. Buffin Spatial (`:19514` E2EE Daemon)
- Confirm local `buffin` daemon is running on `127.0.0.1:19514`.
- Install APK wirelessly and run `buffin/scripts/spacepro-auto-pair.sh` (consumes `buffin pair --json` silently to enroll the headset into E2EE inner-TLS-1.3 `SecureBuffinVault` and sync live native Claude Code / Codex / Antigravity sessions into `BuffinTopologyVolume`).

### 4. NetSight MR (`:9477`, `Boulea7/netsight-mr`)
- Start the real multi-protocol LAN bridge (NO toy demo mode!):
  ```bash
  ./bin/spacepro netdeck run --detach --json
  ./bin/spacepro netdeck tunnel --mode adb --json
  ./bin/spacepro netdeck discover --json
  ```
- Install `netsight-mr` APK; on launch it auto-probes `127.0.0.1:9477/api/v1/health` and offers **1-Tap Loopback Auto-Pair** + live mDNS/SSDP/ONVIF/ARP LAN radar.

### 5. HoloVoice XR (`:9488`, `Boulea7/holovoice-xr`)
- **Mandatory 100% Offline ARM64 Models** (Snapdragon 8 Elite safe `sherpa-onnx v2.0.3`, GMS-free!):
  ```bash
  # Downloads ten-vad, x-asr-480ms, SenseVoiceSmall, 3dspeaker CAM++ into ~/.cache/holovoice-models/
  # and pushes them to Space Pro internal UFS (/sdcard/Android/data/dev.holovoice.xr/files/models/)
  /path/to/holovoice-xr/scripts/push-offline-models.sh
  ```
- Start the real local Mac offload daemon (`--provider local`, NEVER demo):
  ```bash
  ./bin/spacepro captions run --provider local --detach --json
  ./bin/spacepro captions status --json
  ```
- Remind the user to grant `RECORD_AUDIO` and `CAMERA` on first launch and record `>=2.5s` of voice for `"ME"` CAM++ voiceprint enrollment.

### 6. GazeDrop XR (`:9499`, `Boulea7/gazedrop-xr`)
- Start `gazedropd` for Kiroshi Gaze-Lock LAN AirDrop & Trisolaran Agent Context Capsules (`.agctx.json`):
  ```bash
  ./bin/spacepro gazedrop run --detach --json
  ./bin/spacepro gazedrop tunnel --mode adb --json
  ./bin/spacepro gazedrop peers --json
  ```
- Optionally register `gazedrop mcp` alongside `spacepro mcp` so the user's AI Agent can pack and beam `.agctx.json` capsules across colleagues' headsets/Macs (always consent-gated!).

---

## Phase 6 — Air-Gap Travel Readiness & Real Visual Verification

1. **Offline / Travel Check** (before flights or high-speed rail):
   ```bash
   ./bin/spacepro offline probe --json
   ./bin/spacepro offline tunnel --profile all --mode adb --json
   # For offline single or split-APK installs (runs 16 KB ELF pre-check):
   ./bin/spacepro offline sideload /path/to/app.apk --grant-permissions --json
   ```
   Follow the **Pre-Flight Offline Reboot Check** in `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`.
2. **Real Spatial Visual Acceptance & Demo Recording**:
   ```bash
   # Capture a real spatial FOV screenshot and inspect it!
   ./bin/spacepro xr capture-shot --spatial --size 1920x1080 --out ./spacepro-check.png --json

   # Record a 12-second real 4K HTTP-FLV VR demo clip + lightweight animated preview
   ./bin/spacepro xr capture-video --duration 12 --out ./spacepro-demo.mp4 --preview-gif --json

   # Inspect 3D scene tree & accessibility compliance
   ./bin/spacepro xr scene-inspect --action hierarchy --package <pkg> --json
   ./bin/spacepro xr a11y-audit --mode runtime-audit --package <pkg> --json
   ```

---

## Phase 7 — Keep the Public Repo Leak-Free (Zero-Leak Gate)

Before any public push or `gh repo create`, run the native gate (the Go successor of `scripts/zero-leak-audit.sh`):

```bash
# 1. Build once so scripts/zero-leak-audit.sh delegates to the extended Go gate
make build

# 2. Scan the working tree: file:line + stable rule id + redacted snippet (exit 1 on hits)
./bin/spacepro repo audit . --allowlist scripts/repo-audit-allowlist.txt --json

# 3. Scan only the staged index right before committing (allowlist applies to staged paths too)
./bin/spacepro repo audit --staged --allowlist scripts/repo-audit-allowlist.txt --json

# 4. Redact ad-hoc logs / config dumps through the streaming filter
cat device-log.txt | ./bin/spacepro redact > device-log.redacted.txt
# Adjacent quoted fragments concatenate in the shell to a value the serial rule matches.
./bin/spacepro redact --text "serial=PB3110""QAFAKE001" --json

# 5. Preview the whole ship sequence (audit + staged guard + git identity + go vet / bash -n + commit plan).
#    Ship auto-uses scripts/repo-audit-allowlist.txt when present; pass --allowlist explicitly to override.
./bin/spacepro repo ship --dry-run -m "feat(repo): your change" --allowlist scripts/repo-audit-allowlist.txt --json
```

- The gate covers `PB3110*` serials, RFC1918/CGNAT/IPv6 addresses, token prefixes, PEM/SSH keys, Wi-Fi PSK assignments, `/Users/<name>` paths, emails and CN mobile numbers. Snippets are already redacted — never paste raw hit lines into chat, issues, or commit messages.
- `repo ship` is plan-only in this revision: it prints the exact commit/push/`gh repo create` steps and blockers (staged `bin/`, `authorized_keys`, `ssh_host_*`, `*.apk` paths; company-vs-personal git identity; missing `go`/`bash`) but performs no writes.
- Wire `./scripts/zero-leak-audit.sh` into a `pre-push` hook; CI runs it in the docs/security job. Full rule table and allowlist semantics: [`docs/REPO_AUDIT_AND_SHIP.md`](../../docs/REPO_AUDIT_AND_SHIP.md).

---

## Knowledge Deep-Dive Map (Load Only What You Need)

| Problem Domain | Reference Document |
| :--- | :--- |
| Zero-tech 3-line prompt & turnkey `./scripts/one-click-setup.sh` / `./scripts/verify-all-repos.sh` | [`docs/AGENT_ONBOARDING_PLAYBOOK.md`](../../docs/AGENT_ONBOARDING_PLAYBOOK.md) |
| PICO Connect mic mute/hijack, `UsbFfs` reverse wipe, macOS Local Network, `sherpa-onnx` `SIGILL`, MS2130 UVC, DP-In vs laptop hub, OBS 33.0.3, WebSpatial issues (`#1340`/`#1325`/`#1286`/`#1209`) | [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](../../docs/PITFALLS_AND_HARDWARE_BUGS.md) |
| Local `llama.cpp` / `LiteRT-LM` / `HY-MT1.5-1.8B` RAM limits (`4.25 GB` Shared Space), `sherpa-onnx v2.0.3` stack, zero-router links, Travel Mode, `./scripts/offline-llm-pack.sh` | [`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) · [`docs/SM8850P_OFFLINE_BENCHMARKS.md`](../../docs/SM8850P_OFFLINE_BENCHMARKS.md) |
| Sticky Beyond-Vision-Pro workflows, Geekerwan breakdown, `Apollo`/`Artemis`/`moonlight-android-xr`, `XRoboToolkit`/`GR00T`/`LeRobot`, OSS index, Top 15 blueprints | [`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../../docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) · [`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../../docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) |
| 4-layer wireless persistence (`adb tcpip`, TLS intents, `spacepro-sshd`, `tailcat` + FlClash) | [`docs/WIRELESS_AND_NETWORKING.md`](../../docs/WIRELESS_AND_NETWORKING.md) |
| Apple Watch Auto Unlock + 1Password CLI/SSH Agent + `/etc/pam.d/sudo_local` | [`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](../../docs/MAC_WATCH_1PASSWORD_UNLOCK.md) |
| Store 16 KB ELF, `PXRC-Package-R1001`, Vibe Lab, `CE-001`–`CE-016` & spatial UI rules | [`docs/DISTRIBUTION_AND_STORE.md`](../../docs/DISTRIBUTION_AND_STORE.md) · [`docs/VISIONOS_MIGRATION_AND_PITFALLS.md`](../../docs/VISIONOS_MIGRATION_AND_PITFALLS.md) |
| Public-repo zero-leak gate (`repo audit` / `redact` / `repo ship --dry-run`), rule ids, allowlist, pre-push hook | [`docs/REPO_AUDIT_AND_SHIP.md`](../../docs/REPO_AUDIT_AND_SHIP.md) |
