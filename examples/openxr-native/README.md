# Native OpenXR 1.x C++ Probe (Android NDK)

Minimal Native C++ starter demonstrating how to enumerate PICO Space Pro's OpenXR runtime extensions at runtime and check availability of:

- **Passthrough / Color Seethrough:** `XR_FB_passthrough`, `XR_PICO_passthrough`, `XR_ANDROID_passthrough_camera_state`
- **Safety Boundary / Guardian:** `xrGetReferenceSpaceBoundsRect(session, XR_REFERENCE_SPACE_TYPE_STAGE, ...)`, `XR_PICO_boundary`, `XR_PICO_virtual_boundary`
- **Depth & Meshing:** `XR_META_environment_depth`, `XR_EXT_spatial_mesh_tracking`, `XR_BD_spatial_mesh`, `XR_ANDROID_scene_meshing`
- **Hand / Eye / Face / Body Tracking:** `XR_EXT_hand_tracking`, `XR_PICO_eye_tracking`, `XR_EXT_eye_gaze_interaction`, `XR_FB_face_tracking2`, `XR_PICO_body_tracking2`

## Inspect Supported Extensions Directly Over ADB

Before compiling a full APK with Android NDK + Khronos OpenXR SDK, run the zero-dependency device probe from the repository root:

```bash
make openxr-probe
```

On Android Studio / NDK projects, link against the Khronos OpenXR loader (`libopenxr_loader.so`) and initialize with `xrInitializeLoaderKHR` using your Android Activity's `JavaVM*` and `jobject`.
