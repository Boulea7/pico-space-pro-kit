# Native OpenXR 1.x C++ Probe (Android NDK)

Minimal Native C++ starter demonstrating how to enumerate PICO Space Pro's OpenXR runtime extensions at runtime (`170` extension strings verified in `XRRuntime.apk` `libpxrruntime.so`) and check availability of:

- **Passthrough / Camera:** `XR_FB_passthrough`, `XR_PICO_passthrough`, `XR_PICO_camera_image` (note: `XR_ANDROID_passthrough_camera_state` is absent in PICO OS `6.3.0`)
- **Safety Boundary / Guardian:** `xrGetReferenceSpaceBoundsRect(session, XR_REFERENCE_SPACE_TYPE_STAGE, ...)`, `XR_PICO_boundary`, `XR_PICO_virtual_boundary`
- **Depth & Meshing:** `XR_META_environment_depth`, `XR_EXT_spatial_mesh_tracking`, `XR_BD_spatial_mesh`, `XR_PICO_spatial_mesh`
- **Hand / Eye / Face / Body Tracking:** `XR_EXT_hand_tracking`, `XR_PICO_eye_tracking`, `XR_EXT_eye_gaze_interaction`, `XR_META_foveation_eye_tracked`, `XR_BD_facial_simulation`, `XR_PICO_body_tracking2`
- **Refresh Rate & SecureMR:** `XR_FB_display_refresh_rate` (`72–90 Hz`), `XR_PICO_secure_mixed_reality`, `XR_PICO_readback_tensor`

## Inspect Supported Extensions Directly Over ADB

Before compiling a full APK with Android NDK + Khronos OpenXR SDK, run the zero-dependency device probe from the repository root:

```bash
make openxr-probe
```

## Runtime Permissions Note (`AndroidManifest.xml`)

On PICO Space Pro (Android 16), the following permissions have `protectionLevel=dangerous` and must be requested at runtime when opening perception features:

- `com.picovr.permission.SPATIAL_DATA` (Guardian / Depth / Mesh / Anchors)
- `com.picovr.permission.HAND_TRACKING`
- `com.picovr.permission.EYE_TRACKING`
- `com.pico.xrpermission.ETFR`
- `com.picovr.permission.FACE_TRACKING`

On Android Studio / NDK projects (see [`CMakeLists.txt`](CMakeLists.txt)), link against the Khronos OpenXR loader (`libopenxr_loader.so`) and initialize with `xrInitializeLoaderKHR` using your Android Activity's `JavaVM*` and `jobject`.
