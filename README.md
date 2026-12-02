# pico-space-pro-kit

Geek-friendly developer toolkit for **PICO Space Pro** (`B3110` / Qualcomm `SM8850P` / Android 16 / Linux 6.12) without requiring bootloader unlock or device root.

It solves the common gap on locked consumer `user` builds (where built-in `VmTerminalApp` / AVF Linux Terminal is disabled in firmware and `sshd` is absent) by running pure-Go static `linux/arm64` networking binaries cleanly from `/data/local/tmp` (mounted `f2fs` with `exec` allowed) alongside optional Tailscale Android sideloading and low-overhead spatial display capture.

## Repository Contents

| Component | Target | Purpose |
| --- | --- | --- |
| [`cmd/spacepro-sshd`](cmd/spacepro-sshd/main.go) | Device (`linux/arm64`) | Rootless Ed25519 SSH server (`PTY`, `exec`, `direct-tcpip` port forwarding) running as ADB `shell` (`UID 2000`) |
| [`scripts/bootstrap-ssh.sh`](scripts/bootstrap-ssh.sh) | Host -> Device | Cross-compile static `spacepro-sshd`, push host `~/.ssh/*.pub` into `authorized_keys`, launch on `:2222`, and verify SSH over `adb forward` |
| [`scripts/bootstrap-tailcat.sh`](scripts/bootstrap-tailcat.sh) | Host -> Device | Cross-compile [`github.com/tailscale/tailcat`](https://github.com/tailscale/tailcat) (`linux/arm64`) for rootless WireGuard P2P SSH + SFTP with `HOME`/`XDG_CONFIG_HOME` fixed for read-only Android `/` |
| [`scripts/install-tailscale-apk.sh`](scripts/install-tailscale-apk.sh) | Host -> Device | Fetch the latest stable universal `com.tailscale.ipn` Android APK from `pkgs.tailscale.com` and sideload via `adb install -r` |
| [`scripts/install-flclash-apk.sh`](scripts/install-flclash-apk.sh) | Host -> Device | Fetch and sideload the `arm64-v8a` `FlClash` Android APK (`com.follow.clash`) via `adb install -r` |
| [`scripts/spacepro-probe.sh`](scripts/spacepro-probe.sh) | Host -> Device | Read-only hardware, kernel, spatial display mode, Android Virtualization Framework, and `/proc/net/tcp` listener inspector |
| [`scripts/spacepro-openxr-probe.sh`](scripts/spacepro-openxr-probe.sh) | Host -> Device | Inspect `/vendor/etc/openxr/1/active_runtime.json`, XR package versions, and runtime extensions from `XRRuntime.apk` |
| [`scripts/spacepro-root-helper.sh`](scripts/spacepro-root-helper.sh) | Host -> Device | Read-only bootloader lock (`flash.locked`), verified boot, SELinux, and A/B `init_boot` / `boot` / `vbmeta` partition checker |
| [`scripts/serve-webxr-demo.sh`](scripts/serve-webxr-demo.sh) | Host -> Device | Serve the local WebXR + WebSpatial starter locally and optionally launch it on PICO Browser via `adb` |
| [`tools/spatial-cast/spatial_cast.swift`](tools/spatial-cast/spatial_cast.swift) | macOS Host | Direct HTTP MJPEG/JPEG server over `adb exec-out screencap --spatial` with auto-reconnect HTML viewer for OBS Browser Source |
| [`examples/webxr-webspatial/`](examples/webxr-webspatial/) | Web / Spatial | Starter WebSpatial PWA manifest + WebXR `immersive-ar` / `immersive-vr` capability probe & Three.js demo |
| [`examples/openxr-native/`](examples/openxr-native/) | C++ NDK | Minimal native OpenXR `xrEnumerateInstanceExtensionProperties` & passthrough/hand/depth checker |

## Documentation Index

- [`docs/SPATIAL_DEV_ROUTES.md`](docs/SPATIAL_DEV_ROUTES.md) — Unity C# (`6.3.2` + Spatial Adapter), Spatial Compose Kotlin (`6.3.4`), WebSpatial + React + DOM (`@webspatial/react-sdk@2.0.0`), and Chromium M138 WebXR / Native OpenXR developer comparison & quickstarts
- [`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md) — On-device OpenXR runtime breakdown, built-in ADB diagnostic binaries (`SensorTest`, `pxrseethroughservicetest`, `gtestSwan`, etc.), OS 6 services, and App Functions architecture
- [`docs/TOOLCHAIN_AND_WORKFLOWS.md`](docs/TOOLCHAIN_AND_WORKFLOWS.md) — `PDC 1.5.1`, `@picoxr/pico-cli@1.0.0`, rootless `spacepro-sshd` / `tailcat`, Tailscale vs FlClash VPN coexistence, `scrcpy --no-audio` rules, and bootloader state
- [`docs/ECOSYSTEM_AND_REVIEWS.md`](docs/ECOSYSTEM_AND_REVIEWS.md) — Launch specs comparison, creator & XR media coverage index (with strict evidence boundaries), and official GitHub repo directory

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
make install-tailscale  Download and sideload official Tailscale universal APK
make install-flclash    Download and sideload FlClash Android APK (arm64-v8a)
make probe              Print device hardware, spatial displays, AVF, and TCP ports
make openxr-probe       Inspect active OpenXR manifest, XR packages, and extensions
make root-check         Inspect bootloader lock, verified boot, SELinux, and A/B slots
make serve-webxr        Serve starter WebXR/WebSpatial demo and open on headset
make test               Run go vet, shell syntax checks, and swiftc typecheck
make clean              Remove build artifacts
```

## Security Notes

- `authorized_keys`, host keys (`ssh_host_*`), binaries (`bin/`), and logs are excluded via [`.gitignore`](.gitignore) and are never committed.
- Never run untrusted listeners on open public Wi-Fi; keep `authorized_keys` restricted to your own hardware keys and prefer `adb forward` (`127.0.0.1`) or WireGuard (`tailcat` / Tailscale) outside trusted LANs.

## License

MIT — see [`LICENSE`](LICENSE).
