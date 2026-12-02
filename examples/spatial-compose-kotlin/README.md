# Spatial Compose Kotlin Starter (`com.pico.spatial:bom:6.3.4`)

Award-grade Kotlin + Jetpack Compose starter aligned with `@picoxr/pico-cli@1.0.0`, PICO Spatial SDK BOM `6.3.4` (`compileSdk = 35`, `agp = 8.13.2`, `kotlin = 2.1.20`), and visionOS -> PICO OS 6 Cloud Crystal spatial ergonomics.

## Spatial Ergonomics & Compliance Highlights

1. **Reusable Token System**: [`SpatialTokens.kt`](./app/src/main/kotlin/com/example/spacepro/tokens/SpatialTokens.kt) defines `HitMin = 60.dp`, `GapMin = 16.dp`, `DestructiveGap = 24.dp`, concentric radii (`32.dp / 22.dp / 16.dp`), calibrated Cloud Crystal translucent glass surfaces, `>= 17.sp` Medium+ body typography, and `Modifier.spatialHitTarget()` / `Modifier.spatialGlassSurface()` helpers.
2. **Chrome Evacuation & Multi-Window**: Uses a collapsed leading vertical rail (`<= 3` primary views), single primary window header (`CE-004` / `CE-012`), single compact bottom pill ornament, a complete `CE-011` Inspector modal lifecycle, and a calibrated companion `Form.Volumetric` `WindowContainer`.
3. **Android 16 / Vibe Lab Manifest & Packaging**:
   - `AndroidManifest.xml` declares `android.hardware.vr.headtracking`, `pico.spatial.use_experimental_api = 1`, and full spatial `android:configChanges`.
   - `app/build.gradle.kts` locks `abiFilters.add("arm64-v8a")`, `packaging { jniLibs { useLegacyPackaging = false } }` (16 KB ELF page alignment), `noCompress` for `.bundle`/`.glb`/`.ktx`/`.usdz`, and upstream Compose UI exclusions.
4. **Maven Repository**: `https://artifact.bytedance.com/repository/Volcengine`.
5. **Runtime Permissions (`protectionLevel = dangerous`)**: Request `SPATIAL_DATA`, `HAND_TRACKING`, `EYE_TRACKING`, and `ETFR` at runtime inside a Full Space `Stage` container when using `SensePack` or `TrackingPack`.

## Verify with `spatial-lint`

```bash
node ../../tools/spatial-lint/cli.mjs --strict .
```

## Generate Full Android Studio Wrapper via `pico-cli`

If you do not have `gradlew` / `gradle-wrapper.jar` initialized locally, let `pico-cli` scaffold a complete wrapper + theme assets, or open this folder in Android Studio `2025.1+` / `2026.1.4` with Android SDK 35 + **PICO Spatial Plugin v6.3.0**:

```bash
pico-cli project create --sdk-type spatial --template planar --name SpaceStarter --package com.example.spacepro --dir ./SpaceStarter
cd SpaceStarter
./gradlew assembleDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
```
