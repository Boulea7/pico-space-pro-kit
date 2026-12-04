---
name: spacepro-zero-to-hero
description: Turnkey zero-to-hero setup playbook enabling any AI coding agent (Claude Code, Codex, Antigravity, Cursor) to guide a non-technical user from unboxing PICO Space Pro to full wireless parity, macOS mic protection, MCP integration, offline AI readiness, and zero-click auto-provisioning of OpenLark, Persona, Buffin, NetSight MR, HoloVoice XR, and GazeDrop XR.
---

# PICO Space Pro Zero-to-Hero Agent Playbook

Use this playbook when a user says **"read this repo and set up my PICO Space Pro"** (even if they have never used `adb`, SSH, or Android developer tools). Execute read-only probes first, preview mutating steps with `--dry-run`, and ask the user for one clear confirmation before running `--confirm` mutations or host LaunchAgent installs.

> **Install route for the agent.** Phase 0 builds from the cloned checkout because later phases also drive `scripts/` and the bundled skills. If the user only wants the CLI without a Go toolchain, the human-facing four-path entry is README [Quick Start](../../README.md#quick-start): Path A verifies a Release binary against `SHA256SUMS.txt` (walked through on `v0.3.0`), Path B is the forthcoming root `install.sh` (iteration task T16, not merged yet), Path C is the `make build` below, and Path D is this 3-line prompt. When using Path A or B, invoke `spacepro` instead of `./bin/spacepro` throughout. Data stays on the host/device, output is redacted by default, and `make audit` is the pre-share gate; see README [Data & Privacy](../../README.md#data-and-privacy).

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

### Discover Commands and Run Verified Recipes

Before hand-writing `adb` or reading 20+ docs, use the built-in discovery entry points (all offline):

```bash
# Full-text search over the embedded docs/ and skills/ Markdown
./bin/spacepro docs search "UsbFfs reverse" --limit 10 --json

# List, inspect and preview the built-in recipe library
./bin/spacepro recipe list --json
./bin/spacepro recipe show device-health-check
./bin/spacepro recipe run device-health-check --dry-run --json
./bin/spacepro recipe run device-health-check --json   # doctor + system root-check
./bin/spacepro recipe run wireless-status-patrol --json
```

The three shipped recipes are read-only: `device-health-check`, `apk-delivery-verify` (pass `--set package=<id> --set apk=<path>`), and `wireless-status-patrol`. Recipes containing `modify`/`high_risk` steps print a plan with `--dry-run` and require `--confirm` (or a TTY `y`) otherwise exit `4`. Format and tier rules: [`docs/RECIPES.md`](../../docs/RECIPES.md).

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

### Device Baseline Snapshot (Read-Only)
Capture a versioned health baseline before provisioning or a device queue; the command only runs `getprop`/`pm list`/`dumpsys`/`ls` and is safe while the user wears the headset:
```bash
./bin/spacepro device snapshot --dry-run --json          # review the 14-step read-only recipe
./bin/spacepro device snapshot --out ./device-snap.json --markdown-out ./device-snap.md --json
# Later, attribute changes between two baselines:
./bin/spacepro device diff ./device-snap-old.json ./device-snap.json --json
```
A `critical` ANR finding in `data.health` (e.g. a watched package ANR within `--anr-window`) is a real signal to fix before acceptance; use `--fail-on-unhealthy` in queue scripts (exit 1). See [`docs/DEVICE_SNAPSHOT.md`](../../docs/DEVICE_SNAPSHOT.md).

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

### B7 — Wear-Linked Mac KeepAwake + Apple Watch / 1Password Delivery (standard on macOS)

When the user wears the PICO Space Pro for long virtual-screen sessions, deliver the zero-bypass chain documented in [`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](../../docs/MAC_WATCH_1PASSWORD_UNLOCK.md) section 5: Apple Watch Auto Unlock + 1Password Watch/CLI/SSH Agent + `/etc/pam.d/sudo_local`, with Mac `caffeinate` held ONLY while `mProximityPositive=true` and released immediately on doff/offline/exit. The CLI install path fixes the historical silent failures (launchd minimal PATH hiding adb; USB + multiple network transports without a pinned serial; a pinned USB serial vanishing after the documented USB unplug — the poll loop re-lists `adb devices -l` and fails over to a surviving loopback/Wi-Fi transport, and the dry-run plan emits `data.warnings` for USB-pinned targets).

```bash
# Step 1 — read-only baseline (sharingd Watch list/last-seen, 1Password op/SSH agent, sudo_local)
./bin/spacepro mac watch-check --json
#   apple_watch_auto_unlock: enabled | pairing_present_needs_toggle_confirm |
#     bluetooth_off | check_system_settings | unavailable
#   pairing_present_needs_toggle_confirm = Watch is paired in sharingd but the master toggle
#   is not readable via defaults: ask the user to visually confirm System Settings ->
#   Touch ID & Password -> Apple Watch and complete one real Watch unlock.
#   bluetooth_off = ControllerPowerState=0 with no pairing evidence: follow the
#   apple_watch_auto_unlock check item's remediation (enable Bluetooth first).

# Step 2 — preview the LaunchAgent plan (writes nothing; no confirmation needed)
./bin/spacepro mac keepawake install --dry-run --json
#   Check data.serial_source (device_flag|adb_serial_env|adb_devices), data.environment
#   (PATH pinned to /opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin +
#   ADB_SERIAL), data.program_arguments ending in --device <serial>, and data.warnings.
#   A USB-pinned serial is the least durable transport: after unplugging USB the pinned
#   entry disappears; the running loop re-resolves and fails over to a surviving
#   127.0.0.1:15555 loopback / <headset-ip>:5555 Wi-Fi transport within one interval,
#   and releases caffeinate (safe lock) if no transport remains. For a fully untethered
#   install pin the durable target explicitly:
#     ./bin/spacepro mac keepawake install --device 127.0.0.1:15555 --dry-run --json
#   Multiple distinct devices -> exit 2 MULTIPLE_DEVICES: re-run with --device <serial>.
#   Minimal-PATH adb resolution falls back to /opt/homebrew/bin/adb and /usr/local/bin/adb.

# Step 3 — install only after showing the plan and getting explicit user approval
./bin/spacepro mac keepawake install --confirm --json
launchctl list | grep spacepro.wear
./bin/spacepro mac keepawake status --json
tail -f ~/Library/Logs/spacepro-wear-guard.log
```

The install is a `high_risk` write (annotation `AnnotateMutating(cmd, true)`; MCP tool `spacepro_mac_keepawake_install` requires `--allow-write` and `confirm:true`). The live acceptance loop — put the headset on, confirm `pmset -g assertions` shows the bounded `caffeinate -diu -t 45` assertion within 45s and it clears after doffing, the user confirms the Watch unlock toggle and does one real unlock, and approves one non-sensitive `op` read with Watch double-click — **requires the user present (R3)**. Use the acceptance record table in the doc's section 5.5 and archive sanitized evidence under `docs/media/mac-watch-unlock/`; never run the install or LaunchAgent changes as an unattended agent step.

Agent secret handling for this chain is mandatory: fetch credentials only via `op read op://...` or `op run -- <cmd>` (env injection), never print/log/screenshot/commit secret values; unattended automation uses a least-privilege read-only 1Password Service Account; SSH keys stay behind the 1Password agent socket. Details: doc section 5.6.

Other optional macOS comfort upgrades (always read-only check first):
- `./bin/spacepro cast obs-doctor --strict --json` (if user records/shares 4K HTTP-FLV in OBS).
- The shell prototype `scripts/spacepro-stay-awake.sh` remains as a no-CLI fallback with the same serial/PATH handling; the CLI install path is the supported mainline.

---

## Phase 4 — Wire `spacepro` MCP Server into the User's AI Agent

Verify available MCP tools:
```bash
./bin/spacepro mcp tools --json
./bin/spacepro mcp tools --allow-write --json
```

Add the `spacepro` stdio MCP server to the user's client config. The supported one-click path is `spacepro mcp install`, which merges the entry into the right file for Claude Code (`~/.claude.json`), a project (`.mcp.json`), Cursor (`~/.cursor/mcp.json`), Claude Desktop, Codex (`~/.codex/config.toml`), Antigravity, or Gemini; it preserves existing servers/keys and keeps timestamped backups. Always preview first and gate writes with `--confirm` (non-TTY exits 4 otherwise):

```bash
make build   # produces a stable bin/spacepro path
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --dry-run --json
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --confirm
# Or all mainstream clients, or an arbitrary config file:
./bin/spacepro mcp install --target all --binary "$(pwd)/bin/spacepro" --confirm
./bin/spacepro mcp install --config ~/.gemini/antigravity/mcp_config.json --confirm
# Start with --readonly; register --mode allow-write only when the user wants autonomous mutations.
```

Restart the agent after install. Manual fallback (replace `/path/to/pico-space-pro-kit/bin/spacepro` with the absolute built binary path; start with `--readonly` and switch to `--allow-write` only when the user wants autonomous mutations):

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
- Start `gazedropd` for OptiScan Gaze-Lock LAN AirDrop and the Agent Context Capsule Relay (`.agctx.json`):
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
   After provisioning, verify the installed package and run the guarded lifecycle/acceptance flow
   (read-only `app list/info` are always safe; writes require `--dry-run` then `--confirm`):
   ```bash
   ./bin/spacepro app list --third-party --filter <package-substr> --json
   ./bin/spacepro app info <pkg> --json
   # One-click acceptance: install -r -> launch -W -> wait -> screenshot -> FATAL/ANR report
   ./bin/spacepro app accept /path/to/app.apk --wait 8s --shot ./accept.png --dry-run --json
   ./bin/spacepro app accept /path/to/app.apk --wait 8s --shot ./accept.png --confirm --json
   ```
   See [`docs/APP_LIFECYCLE.md`](../../docs/APP_LIFECYCLE.md) for the verified `pm`/`dumpsys` formats and safety tiers.
   Follow the **Pre-Flight Offline Reboot Check** in `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`.

   **APK delivery verification (every build round, read-only):**
   ```bash
   # Full audit: badging, signer cert SHA-256, zipalign -P 16, ELF PT_LOAD 0x4000, ZIP CRC
   ./bin/spacepro system apk-audit /path/to/app-release.apk --check-signer --json
   # Delivery ZIP: entry hashes + packages.json/SHA256SUMS reconciliation;
   # --expect-package is asserted against the package IDs in packages.json (fail-closed)
   ./bin/spacepro system apk-audit /path/to/delivery.zip --expect-package <pkg> --json
   # Base + split APKs against the installed package (pm path once per package;
   # base/split digests matched role-by-role; unmapped splits are skip, not fail)
   ./bin/spacepro system apk-audit --apk /path/to/app.apk --apk /path/to/split_config.arm64_v8a.apk \
     --match-installed -s <serial> --json
   # Prove the shared web assets + native libs are identical across two builds
   ./bin/spacepro system apk-compare app-7.apk app-32.apk \
     --prefix assets/spatial-web --prefix lib --json
   ```
   `apk-audit` exits `2` with `APK_AUDIT_FAILED` when any check fails (missing build-tools mark checks `skipped`; a per-file hash failure is a receipt error that still gates via `APK_AUDIT_FAILED`; `--out` is written even when device matching aborts with exit 3/4/5). `apk-compare` exits `1` with `APK_CONTENT_MISMATCH`; a `--prefix` that matches nothing exits `2` with `APK_COMPARE_NO_MATCHED_ENTRIES` (check prefix spelling; do not pass a leading `/`). See [`docs/APK_AUDIT.md`](../../docs/APK_AUDIT.md).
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
| Recipe library (`recipe list/show/run`, YAML sequences, safe/modify/high_risk layering, `--dry-run`/`--confirm`, `--set`) and offline `docs search` | [`docs/RECIPES.md`](../../docs/RECIPES.md) |
| Zero-tech 3-line prompt & turnkey `./scripts/one-click-setup.sh` / `./scripts/verify-all-repos.sh` | [`docs/AGENT_ONBOARDING_PLAYBOOK.md`](../../docs/AGENT_ONBOARDING_PLAYBOOK.md) |
| PICO Connect mic mute/hijack, `UsbFfs` reverse wipe, macOS Local Network, `sherpa-onnx` `SIGILL`, MS2130 UVC, DP-In vs laptop hub, OBS 33.0.3, WebSpatial issues (`#1340`/`#1325`/`#1286`/`#1209`) | [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](../../docs/PITFALLS_AND_HARDWARE_BUGS.md) |
| Local `llama.cpp` / `LiteRT-LM` / `HY-MT1.5-1.8B` RAM limits (`4.25 GB` Shared Space), `sherpa-onnx v2.0.3` stack, zero-router links, Travel Mode, `./scripts/offline-llm-pack.sh` | [`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) · [`docs/SM8850P_OFFLINE_BENCHMARKS.md`](../../docs/SM8850P_OFFLINE_BENCHMARKS.md) |
| Sticky Beyond-Vision-Pro workflows, Geekerwan breakdown, `Apollo`/`Artemis`/`moonlight-android-xr`, `XRoboToolkit`/`GR00T`/`LeRobot`, OSS index, Top 15 blueprints | [`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](../../docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md) · [`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../../docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) |
| 4-layer wireless persistence (`adb tcpip`, TLS intents, `spacepro-sshd`, `tailcat` + FlClash) | [`docs/WIRELESS_AND_NETWORKING.md`](../../docs/WIRELESS_AND_NETWORKING.md) |
| Apple Watch Auto Unlock + 1Password CLI/SSH Agent + `/etc/pam.d/sudo_local` + wear-pinned `keepawake install` 3-step CLI path, R3 acceptance table, Agent `op` secret rules | [`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`](../../docs/MAC_WATCH_1PASSWORD_UNLOCK.md) · defect 2.6 in [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](../../docs/PITFALLS_AND_HARDWARE_BUGS.md) |
| Store 16 KB ELF, `PXRC-Package-R1001`, Vibe Lab, `CE-001`–`CE-016` & spatial UI rules | [`docs/DISTRIBUTION_AND_STORE.md`](../../docs/DISTRIBUTION_AND_STORE.md) · [`docs/VISIONOS_MIGRATION_AND_PITFALLS.md`](../../docs/VISIONOS_MIGRATION_AND_PITFALLS.md) |
| Per-build APK/delivery audit (badging, signer cert, `zipalign -P 16`, ELF `0x4000`, ZIP/manifest reconciliation, device match) and prefix hash compare | [`docs/APK_AUDIT.md`](../../docs/APK_AUDIT.md) |
| Public-repo zero-leak gate (`repo audit` / `redact` / `repo ship --dry-run`), rule ids, allowlist, pre-push hook | [`docs/REPO_AUDIT_AND_SHIP.md`](../../docs/REPO_AUDIT_AND_SHIP.md) |
