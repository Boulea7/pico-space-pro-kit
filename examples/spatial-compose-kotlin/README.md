# Spatial Compose Kotlin Starter (`com.pico.spatial:bom:6.3.4`)

Minimal Kotlin + Jetpack Compose starter aligned with `@picoxr/pico-cli@1.0.0` and PICO Spatial SDK BOM `6.3.4` (`compileSdk = 35`, `agp = 8.13.2`, `kotlin = 2.1.20`).

## Key Verified Configuration Details

1. **Maven Repository**: `https://artifact.bytedance.com/repository/Volcengine`
2. **Compose Exclusion**: `configurations.all` excludes upstream `androidx.compose.ui:{ui,ui-graphics,ui-text}` and `androidx.compose.foundation:foundation` so PICO Spatial UI's spatial Compose runtime does not collide.
3. **Runtime Permissions (`protectionLevel = dangerous`)**: Request `SPATIAL_DATA`, `HAND_TRACKING`, `EYE_TRACKING`, and `ETFR` at runtime inside a Full Space `Stage` container when using `SensePack` or `TrackingPack`.

## Generate Full Android Studio Wrapper via `pico-cli`

If you do not have `gradlew` / `gradle-wrapper.jar` initialized locally, let `pico-cli` scaffold a complete wrapper + theme assets, or open this folder in Android Studio `2025.1+` / `2026.1.4` with Android SDK 35 + **PICO Spatial Plugin v6.3.0**:

```bash
pico-cli project create --sdk-type spatial --template planar --name SpaceStarter --package com.example.spacepro --dir ./SpaceStarter
cd SpaceStarter
./gradlew assembleDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
```
