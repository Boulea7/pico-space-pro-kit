# Unity PICO Spatial & XR Starter (`6.3.2` + `SpatialAdapter 6.3.0`)

Minimal UPM manifest, AndroidManifest (`SpatialAdapterPlayerActivity`), and C# probes for **PICO Space Pro** (`B3110` / `PICO OS 6.3.0`).

## Quick Bootstrap via `pico-cli`

For a full Unity 6 (`6000.0` / `6000.3`) URP project with pre-wired `SpatialAdapterRuntimeSettings.asset` and `PXR_ProjectSetting.asset`:

```bash
pico-cli project create --sdk-type unity --template picospatial --dir ./MyUnitySpatial
```

Or add the official UPM packages manually to any Unity `2022.3.15f1+` / Unity 6 project:

- `com.bytedance.pico.xr` (`6.3.2`): `https://github.com/Pico-Developer/PICO-Unity-SDK.git?path=/XR#main`
- `com.bytedance.pico.spatialadapter` (`6.3.0`): `https://github.com/Pico-Developer/PICO-Unity-SDK.git?path=/SpatialAdapter#main`

## macOS Quarantine Fix (First Package Import)

If macOS Gatekeeper blocks `libPicoAmbisonicDecoder.dylib` or `libSpatialAdapterClient.dylib`:

```bash
sudo xattr -r -d com.apple.quarantine "/path/to/UnityProject/Library/PackageCache"
```

## Switching Modes & Play-to-PICO

- Open `PICO > Portal` in Unity Editor to toggle between **PICO Spatial** (`PICO_MS_SDK`, Shared Space), **Unity OpenXR** (`ENABLE_PICO_OPENXR_SDK`, Full Space), and **PICO XR** (`ENABLE_PICO_XR_SDK`, Full Space + `ByteDance.PICO.SecureMR`).
- In **PICO Spatial** mode, use **Play-to-PICO** (installs `SpatialAdapterServer.apk` via USB/Wi-Fi ADB) for rapid scene iteration without full APK rebuilds.
