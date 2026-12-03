# Spatial Compose Kotlin Flagship Starter (`com.pico.spatial:bom:6.3.4`)

2026 flagship Kotlin + Jetpack Compose starter aligned with `@picoxr/pico-cli@1.0.0`, PICO Spatial SDK BOM **`6.3.4`** (`compileSdk = 35`, `agp = 8.13.2`, `kotlin = 2.1.20`), and PICO OS 6 Cloud Crystal ergonomics.

## 2026 Flagship Spatial Highlights

1. **Cloud Crystal Spatial Primitives (`Main.kt`)**:
   - **Leading `TabBar`**: Native collapsed vertical spatial rail using `PicoIcons.Filled` (`Grid`, `Gear`, `Cube`) with `followViewpoints` and spring `AnimatedContent` transitions (single navigation authority per `CE-012`).
   - **Bottom `Augment`**: Native bottom-anchored (`NormalizedPoint3D.Bottom`, zero top anchors) pill ornament with `>= 60.dp` hit targets and `>= 16.dp` spacing.
   - **Right `Subwindow`**: Native on-demand spatial inspector (`SubwindowPlacement.Right`) with `24.dp` destructive separation (`SpatialTokens.DestructiveGap`) and complete `CE-011` close/dismiss lifecycle.
   - **Volumetric Companion**: Secondary `Form.Volumetric` `WindowContainer` with calibrated translucent backdrop (`CE-001`).
2. **6DoF Controller Back Handling (`LaunchActivity.kt`)**:
   - Declares `android:enableOnBackInvokedCallback="true"` and registers Android 13+/16 `OnBackInvokedCallback` so 6DoF controller Y/B dismisses the `Subwindow` or returns to the primary workspace before closing.
3. **Broadband Haptics + Spatial Audio Cue (`spatial/`)**:
   - [`SpatialHapticFeedback.kt`](./app/src/main/kotlin/com/example/spacepro/spatial/SpatialHapticFeedback.kt): Installs `ZeroHoverBuzzHapticConfiguration` via `LocalControllerHapticConfiguration` and exposes `rememberSpatialHapticFeedback()` driving 50–500 Hz broadband LRA feedback strictly on deliberate commits.
   - [`SpatialAudioCuePlayer.kt`](./app/src/main/kotlin/com/example/spacepro/spatial/SpatialAudioCuePlayer.kt): Preloads bundled [`assets/audio/spatial_commit_cue.wav`](./app/src/main/assets/audio/spatial_commit_cue.wav) through PICO Core `AudioResource.load(..., LoadType.FROM_ASSETS, AudioResourceConfig(...))` alongside `LocalAudioEffectPlayer` system spatial cues.
4. **`PXRC-Package-R1001` 3-Layer 1024×1024 Spatial Icon**:
   - Ships `res/drawable/icon_3d_layer_{0,1,2}.png` (`layer_0` 100% opaque `alpha === 255`), matching `icon_3d_sdf_{0,1,2}.png`, `res/mipmap-xxxhdpi/ic_spatial_launcher.png`, and `res/values/drawables_3d.xml` wired in `AndroidManifest.xml` (`icon.3d.list` / `icon.sdf.list`).
5. **Default Simplified Chinese (`zh-CN`) + English i18n**:
   - Provides `res/values-zh-rCN/strings.xml`, default Simplified Chinese `res/values/strings.xml`, `res/values-en/strings.xml`, and live in-app `EN / 中文` toggling via `StarterStrings`.
6. **Android 16 / Vibe Lab Packaging**:
   - `arm64-v8a` only, `packaging { jniLibs { useLegacyPackaging = false } }` (16 KB ELF page alignment), `noCompress` for `.bundle`/`.glb`/`.ktx`/`.usdz`, `pico.spatial.use_experimental_api = 1`, and upstream Compose UI exclusions.

## Verify Locally (`spatial-lint` + Gradle Build)

```bash
cd examples/spatial-compose-kotlin

# 1. Verify zero CE-001..CE-016 / SP-ERG / SP-ANDROID / PXRC-R1001 violations
node ../../tools/spatial-lint/cli.mjs --strict .

# 2. Build debug APK (requires JDK 17/21 + Android SDK 35)
./gradlew assembleDebug

# 3. Install to PICO Space Pro
adb install -r app/build/outputs/apk/debug/app-debug.apk
```
