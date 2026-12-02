# pico-space-pro-kit

Geek-friendly developer toolkit for **PICO Space Pro** (`B3110` / Qualcomm `SM8850P` / Android 16 / Linux 6.12) without requiring bootloader unlock or device root.

It solves the common gap on locked consumer `user` builds (where built-in `VmTerminalApp` / AVF Linux Terminal is disabled in firmware and `sshd` is absent) by running pure-Go static `linux/arm64` networking binaries cleanly from `/data/local/tmp` (mounted `f2fs` with `exec` allowed) alongside optional Tailscale Android sideloading and low-overhead spatial display capture.

## Repository Contents

| Component | Target | Purpose |
| --- | --- | --- |
| [`cmd/spacepro-sshd`](cmd/spacepro-sshd/main.go) | Device (`linux/arm64`) | Rootless Ed25519 SSH server (`PTY`, `exec`, `direct-tcpip` port forwarding) running as ADB `shell` (`UID 2000`) |
| [`scripts/bootstrap-ssh.sh`](scripts/bootstrap-ssh.sh) | Host -> Device | Cross-compile static `spacepro-sshd`, push host `~/.ssh/*.pub` into `authorized_keys`, launch on `:2222`, and verify SSH over `adb forward` |
| [`scripts/bootstrap-tailcat.sh`](scripts/bootstrap-tailcat.sh) | Host -> Device | Cross-compile [`github.com/tailscale/tailcat`](https://github.com/tailscale/tailcat) (`linux/arm64`) for rootless WireGuard P2P SSH + SFTP with `HOME`/`XDG_CONFIG_HOME` fixed for read-only Android `/` |
| [`scripts/bootstrap-wireless-kit.sh`](scripts/bootstrap-wireless-kit.sh) | Host -> Device | One-shot wireless Wi-Fi bootstrap: detect `wlan0`, enable TCP ADB (`:5555`), launch SSH/tailcat, connect `pico-cli`, and optionally push sanitized FlClash YAML |
| [`scripts/install-tailscale-apk.sh`](scripts/install-tailscale-apk.sh) | Host -> Device | Fetch the latest stable universal `com.tailscale.ipn` Android APK from `pkgs.tailscale.com` and sideload via `adb install -r` |
| [`scripts/install-flclash-apk.sh`](scripts/install-flclash-apk.sh) | Host -> Device | Fetch and sideload the `arm64-v8a` `FlClash` Android APK (`com.follow.clash`) via `adb install -r` |
| [`scripts/install-gaming-apks.sh`](scripts/install-gaming-apks.sh) | Host -> Device | Inspect PlayStation/Xbox/Switch HID & UVC support and optionally sideload `Moonlight`, `Chiaki` (`PS Remote`), or `ALVR` |
| [`scripts/spacepro-probe.sh`](scripts/spacepro-probe.sh) | Host -> Device | Read-only hardware, kernel, spatial display/HDR mode, audio `STREAM_MUSIC`, AVF, and TCP listener inspector |
| [`scripts/spacepro-openxr-probe.sh`](scripts/spacepro-openxr-probe.sh) | Host -> Device | Inspect `/vendor/etc/openxr/1/active_runtime.json`, XR package versions, and runtime extensions from `XRRuntime.apk` |
| [`scripts/spacepro-root-helper.sh`](scripts/spacepro-root-helper.sh) | Host -> Device | Read-only bootloader lock (`flash.locked`), verified boot, SELinux, and A/B `init_boot` / `boot` / `vbmeta` partition checker |
| [`scripts/zero-leak-audit.sh`](scripts/zero-leak-audit.sh) | Local Repo | Pre-commit zero-leak scanner for device serials, private/Tailscale IPs, tokens, and SSH keys |
| [`scripts/serve-webxr-demo.sh`](scripts/serve-webxr-demo.sh) | Host -> Device | Serve the local WebXR + WebSpatial starter locally and optionally launch it on PICO Browser via `adb` |
| [`tools/spatial-cast/spatial_cast.swift`](tools/spatial-cast/spatial_cast.swift) | macOS Host | Direct HTTP MJPEG/JPEG server over `adb exec-out screencap --spatial` with auto-reconnect HTML viewer for OBS Browser Source |
| [`examples/webxr-webspatial/`](examples/webxr-webspatial/) | Web / Spatial | Starter WebSpatial PWA manifest + WebXR `immersive-ar` / `immersive-vr` capability probe & Three.js demo |
| [`examples/webspatial-react/`](examples/webspatial-react/) | Web / React 2.0 | Minimal Vite + React 18 + TypeScript starter using `@webspatial/react-sdk@2.0.0` (`<SpatialBoot>`, `enable-xr`, `<Reality>`) |
| [`examples/spatial-compose-kotlin/`](examples/spatial-compose-kotlin/) | Android / Kotlin | Minimal Spatial Compose starter (`com.pico.spatial:bom:6.3.4`, `DefaultWindowContainer` + `Form.Volumetric` + Compose exclusions) |
| [`examples/unity-spatial/`](examples/unity-spatial/) | Unity / C# | Minimal UPM manifest + `SpatialAdapterPlayerActivity` AndroidManifest + capability & SecureMR LiteRT C# stubs (`6.3.2` / `6.3.0`) |
| [`examples/spatialml-litert/`](examples/spatialml-litert/) | SpatialML / LiteRT | Host LiteRT `.tflite` / SecureMR pipeline JSON verifier + Kotlin `SharedMemory` & `readbackContentSuspend` snippet |
| [`examples/openxr-native/`](examples/openxr-native/) | C++ NDK | Minimal native OpenXR `CMakeLists.txt` + `xrEnumerateInstanceExtensionProperties` & Space Pro capability checker |

## Documentation Index

- [`docs/SPATIAL_DEV_ROUTES.md`](docs/SPATIAL_DEV_ROUTES.md) — Unity C# (`6.3.2` + Spatial Adapter `6.3.0`), Spatial Compose Kotlin (`6.3.4`), WebSpatial + React + DOM (`@webspatial/react-sdk@2.0.0`), and Chromium M138 WebXR / Native OpenXR developer comparison & quickstarts
- [`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md) — Real-device verified display/HDR modes, 12+1 camera & dToF topology, OpenXR `170` runtime extensions & permission matrix, built-in ADB diagnostic binaries (`SensorTest`, `ipdclient_test`, `gtestSwan`, `fte_collect`, etc.), and Android 16 AVF / `Gunyah` boundaries
- [`docs/APP_FUNCTIONS_CATALOG.md`](docs/APP_FUNCTIONS_CATALOG.md) — Full sanitized on-device inventory of all **294** PICO OS 6 App Functions across **14** system packages with `pico-cli` automation safety tiers
- [`docs/TOOLCHAIN_AND_WORKFLOWS.md`](docs/TOOLCHAIN_AND_WORKFLOWS.md) — `PDC 1.5.1`, `@picoxr/pico-cli@1.0.0`, rootless `spacepro-sshd` / `tailcat`, OBS native 4K HTTP-FLV & Wi-Fi workflows, Tailscale vs FlClash VPN coexistence, `scrcpy --no-audio` rules, and bootloader state
- [`docs/DISTRIBUTION_AND_STORE.md`](docs/DISTRIBUTION_AND_STORE.md) — Packaging, sideloading, zero-APK WebSpatial URL launch (`WebRouterActivity`), `arm64-v8a` + 16 KB ELF alignment, `PXRC-Package-R1001` layered icons, PICO Vibe Lab (`pico-release-cli-cn`), PICO Store Early Access, and `CE-001`–`CE-016` design checklist
- [`docs/ECOSYSTEM_AND_REVIEWS.md`](docs/ECOSYSTEM_AND_REVIEWS.md) — Launch specs comparison, creator & XR media coverage index (incl. Geekerwan timestamped analysis), and official GitHub repo directory
- [`docs/PLAYSTATION_AND_BEYOND_VISION.md`](docs/PLAYSTATION_AND_BEYOND_VISION.md) — PlayStation Remote (`Chiaki`/`PXPlay`), DualSense HID kernel map, USB-C UVC HDMI capture, and Space Pro capabilities beyond Apple Vision Pro
- [`docs/IDEAS.md`](docs/IDEAS.md) — Geek workflow ideas & platform boundary notes (including PICO-online Apple device auto-unlock feasibility)

## Prerequisites

- macOS or Linux host with:
  - Android Platform Tools (`adb`)
  - Go 1.24+
  - Xcode Command Line Tools / `swiftc` (macOS only, for `spatial-cast`)
- PICO Space Pro with Developer Mode + USB Debugging (or wireless ADB) enabled
- At least one SSH public key in `~/.ssh/*.pub`

## Quick Start

### 1. Rootless Ed25519 SSH over ADB / LAN

```bash
./scripts/bootstrap-ssh.sh
```

Or select a specific device and port:

```bash
ADB_SERIAL=<serial> SPACEPRO_SSH_PORT=2222 ./scripts/bootstrap-ssh.sh
```

Once bootstrapped, add a host alias in `~/.ssh/config`:

```sshconfig
Host spacepro
  HostName 127.0.0.1
  Port 2222
  User shell
  StrictHostKeyChecking accept-new
```

`spacepro-sshd` binds `0.0.0.0:2222` on the headset and also exposes direct LAN access when connected to trusted Wi-Fi. Because Android `shell` (`UID 2000`) cannot allocate privileges outside its SELinux domain, PTY allocation gracefully falls back to pipes if constrained, and local TCP forwarding (`ssh -L`) works out of the box.

### 2. Peer-to-Peer WireGuard SSH + SFTP (`tailcat`)

Want direct encrypted access without touching the headset UI or configuring an Android VPN profile? `tailcat` embeds user-space WireGuard + SSH/SFTP inside a single unprivileged `linux/arm64` binary:

```bash
./scripts/bootstrap-tailcat.sh
```

Check `/data/local/tmp/.spacepro-ssh/tailcat.log` for the peer dial command and connect from your desktop `tailcat` client (`brew install tailcat` on macOS).

### 3. Official Tailscale Android Client

If you want full tailnet routing for Android apps on the headset:

```bash
./scripts/install-tailscale-apk.sh
```

After sideloading `com.tailscale.ipn`, open Tailscale inside the headset once to sign in and approve the Android VPN prompt.

### 4. Inspect Hardware & Capabilities

```bash
make probe
```

### 5. Direct Spatial View Streamer (macOS -> OBS)

Capture the headset's composited spatial view (`screencap --spatial`) directly over ADB without optical-flow warping and serve it at `http://127.0.0.1:18999/` (`/stream.mjpg`, `/frame.jpg`, `/health`):

```bash
make build-cast
./bin/spatial-cast --size 1280x720 --port 18999
```

Note on real physical FPS:
- ADB `screencap --spatial` is bound by headset `ISpatialScreencapProxy` readback (~2–4 fps depending on load and headset render state).
- For full 60 fps casting, use PICO OS native Web Cast (headset quick settings -> Cast) or USB Developer Center preview, and reserve `spatial-cast` for lightweight headless capture and inspection when PICO Connect is already occupying streaming channels.
- If invoking `scrcpy` alongside Space Pro tools, always pass `--no-audio` so Android `STREAM_MUSIC` is not rerouted away from headset speakers.

## Make Targets

```text
make build-sshd         Cross-compile bin/spacepro-sshd-arm64 (linux/arm64)
make build-tailcat      Clone & cross-compile bin/tailcat-linux-arm64 (linux/arm64)
make build-cast         Compile macOS spatial-cast binary (bin/spatial-cast)
make bootstrap-ssh      Build, push, start, and verify spacepro-sshd over ADB
make bootstrap-tailcat  Build, push, and start WireGuard P2P tailcat SSH+SFTP
make wireless-bootstrap Configure TCP ADB, Wi-Fi SSH/tailcat, pico-cli Wi-Fi, and optional sanitized FlClash sync
make install-tailscale  Download and sideload official Tailscale universal APK
make install-flclash    Download and sideload FlClash Android APK (arm64-v8a)
make gaming-check       Inspect PlayStation/Xbox/Switch HID, keylayouts, and open-source gaming APKs
make probe              Print device hardware, spatial displays, AVF, and TCP ports
make openxr-probe       Inspect active OpenXR manifest, XR packages, and extensions
make root-check         Inspect bootloader lock, verified boot, SELinux, and A/B slots
make serve-webxr        Serve starter WebXR/WebSpatial demo and open on headset
make test               Run go vet, shell syntax checks, swiftc typecheck, and python checks
make audit              Run zero-leak security audit before committing
make clean              Remove build artifacts
```

## Security Notes

- `authorized_keys`, host keys (`ssh_host_*`), binaries (`bin/`), and logs are excluded via [`.gitignore`](.gitignore) and are never committed.
- Run `make audit` (`scripts/zero-leak-audit.sh`) before every commit to catch serial numbers, private/Tailscale IPs, keys, or tokens.
- Never run untrusted listeners on open public Wi-Fi; keep `authorized_keys` restricted to your own hardware keys and prefer `adb forward` (`127.0.0.1`) or WireGuard (`tailcat` / Tailscale) outside trusted LANs.

## License

MIT — see [`LICENSE`](LICENSE).
