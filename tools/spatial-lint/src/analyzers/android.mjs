import fs from 'node:fs';
import path from 'node:path';
import {
  createFinding,
  getLineText,
  indexToLineCol,
  stripCodeCommentsPreserveLines,
  stripXmlCommentsPreserveLines,
} from '../utils.mjs';

/**
 * Analyze AndroidManifest.xml for PICO Spatial / XR compliance:
 * - SP-ANDROID-001: android.hardware.vr.headtracking, pico.spatial.use_experimental_api, spatial configChanges
 * - CE-006: Delivered drawable/mipmap icon asset check (when res/ directory exists alongside manifest)
 *
 * @param {string} filePath
 * @param {string} source
 * @param {{ checkAssetFiles?: boolean }} [options]
 * @returns {import('../utils.mjs').Finding[]}
 */
export function analyzeAndroidManifest(filePath, source, options = {}) {
  const checkAssetFiles = options.checkAssetFiles !== false;
  const cleaned = stripXmlCommentsPreserveLines(source);
  /** @type {import('../utils.mjs').Finding[]} */
  const findings = [];

  const isSpatialManifest =
    /pico\.spatial\.|com\.picovr\.|pvr\.app\.type|SpatialLaunchActivity|SpatialAdapterPlayerActivity|org\.khronos\.openxr/i.test(
      cleaned,
    );
  if (!isSpatialManifest) {
    return findings;
  }

  const isSpatialCompose =
    /pico\.spatial\.windowcontainer\.(?:id|style)|SpatialLaunchActivity|SpatialApplication/i.test(
      cleaned,
    ) && !/SpatialAdapterPlayerActivity|unityplayer\.UnityActivity/i.test(cleaned);

  // 1. android.hardware.vr.headtracking
  if (!/uses-feature[^>]*android:name\s*=\s*["']android\.hardware\.vr\.headtracking["']/i.test(cleaned)) {
    const manifestMatch = /<manifest\b/.exec(cleaned);
    const loc = manifestMatch ? indexToLineCol(cleaned, manifestMatch.index) : { line: 1, column: 1 };
    findings.push(
      createFinding({
        ruleId: 'SP-ANDROID-001',
        severity: 'warning',
        file: filePath,
        line: loc.line,
        column: loc.column,
        message:
          'XR AndroidManifest.xml is missing <uses-feature android:name="android.hardware.vr.headtracking" android:required="false" android:version="1" />.',
        snippet: getLineText(source, loc.line),
      }),
    );
  }

  // 2. pico.spatial.use_experimental_api (SDK 6.3.4+ Spatial Compose)
  if (
    isSpatialCompose &&
    !/meta-data[^>]*android:name\s*=\s*["']pico\.spatial\.use_experimental_api["']/i.test(cleaned)
  ) {
    const appMatch = /<application\b/.exec(cleaned);
    const loc = appMatch ? indexToLineCol(cleaned, appMatch.index) : { line: 1, column: 1 };
    findings.push(
      createFinding({
        ruleId: 'SP-ANDROID-001',
        severity: 'error',
        file: filePath,
        line: loc.line,
        column: loc.column,
        message:
          'Spatial Compose AndroidManifest.xml is missing <meta-data android:name="pico.spatial.use_experimental_api" android:value="1" /> inside <application> (required by PICO Spatial SDK 6.3.4+).',
        snippet: getLineText(source, loc.line),
      }),
    );
  }

  // 3. Spatial Compose activity configChanges guard against resize recreation flicker
  if (isSpatialCompose) {
    const activityRegex = /<activity\b([\s\S]*?)>/gi;
    let m;
    while ((m = activityRegex.exec(cleaned)) !== null) {
      const attrs = m[1];
      const hasConfigChanges = /android:configChanges\s*=\s*["']([^"']+)["']/i.exec(attrs);
      const loc = indexToLineCol(cleaned, m.index);
      if (!hasConfigChanges) {
        findings.push(
          createFinding({
            ruleId: 'SP-ANDROID-001',
            severity: 'warning',
            file: filePath,
            line: loc.line,
            column: loc.column,
            message:
              'Spatial Compose <activity> is missing android:configChanges="screenSize|smallestScreenSize|screenLayout|orientation|density|uiMode|keyboardHidden|navigation|keyboard" to prevent window-resize recreations.',
            snippet: getLineText(source, loc.line),
          }),
        );
      } else {
        const val = hasConfigChanges[1];
        const requiredTokens = ['screenSize', 'smallestScreenSize', 'screenLayout', 'orientation', 'density'];
        const missing = requiredTokens.filter(t => !val.includes(t));
        if (missing.length > 0) {
          findings.push(
            createFinding({
              ruleId: 'SP-ANDROID-001',
              severity: 'warning',
              file: filePath,
              line: loc.line,
              column: loc.column,
              message: `Spatial Compose <activity> android:configChanges is missing: ${missing.join(', ')}.`,
              snippet: getLineText(source, loc.line),
            }),
          );
        }
      }
    }
  }

  // 4. CE-006: Check referenced android:icon exists in local res/ when res/ is present (skip Unity overlay manifest)
  const isUnityOverlay = /package\s*=\s*["']com\.unity3d\.player["']/.test(cleaned);
  if (checkAssetFiles && !isUnityOverlay && fs.existsSync(filePath)) {
    const iconMatch = /android:icon\s*=\s*["']@(drawable|mipmap)\/([a-zA-Z0-9_]+)["']/.exec(cleaned);
    if (iconMatch) {
      const resType = iconMatch[1];
      const resName = iconMatch[2];
      const resDir = path.resolve(path.dirname(filePath), 'res');
      if (fs.existsSync(resDir)) {
        const resFolders = fs
          .readdirSync(resDir, { withFileTypes: true })
          .filter(d => d.isDirectory() && (d.name === resType || d.name.startsWith(`${resType}-`)));
        let found = false;
        for (const folder of resFolders) {
          const files = fs.readdirSync(path.join(resDir, folder.name));
          if (files.some(f => f.startsWith(`${resName}.`))) {
            found = true;
            break;
          }
        }
        if (!found) {
          const loc = indexToLineCol(cleaned, iconMatch.index);
          findings.push(
            createFinding({
              ruleId: 'CE-006',
              file: filePath,
              line: loc.line,
              column: loc.column,
              message: `android:icon="@${resType}/${resName}" does not resolve to any delivered file under res/${resType}*/.`,
              snippet: getLineText(source, loc.line),
            }),
          );
        }
      }
    }
  }

  return findings;
}

/**
 * Analyze build.gradle.kts / build.gradle for 64-bit arm64-v8a & 16 KB JNI nativeLibs compliance.
 * - SP-ANDROID-002
 *
 * @param {string} filePath
 * @param {string} source
 * @returns {import('../utils.mjs').Finding[]}
 */
export function analyzeGradle(filePath, source) {
  const cleaned = stripCodeCommentsPreserveLines(source);
  /** @type {import('../utils.mjs').Finding[]} */
  const findings = [];

  // Only inspect Android application modules (skip root plugin declarations)
  const isAppModule =
    /\bcom\.android\.application\b|\bandroid\.application\b|\bapplicationId\s*=/.test(cleaned) &&
    /\bandroid\s*\{/.test(cleaned);
  if (!isAppModule) {
    return findings;
  }

  // 1. Flag 32-bit ABIs (armeabi-v7a / x86)
  const badAbiRegex = /["'](armeabi-v7a|armeabi|x86)["']/g;
  let abiMatch;
  while ((abiMatch = badAbiRegex.exec(cleaned)) !== null) {
    const loc = indexToLineCol(cleaned, abiMatch.index);
    findings.push(
      createFinding({
        ruleId: 'SP-ANDROID-002',
        severity: 'error',
        file: filePath,
        line: loc.line,
        column: loc.column,
        message: `32-bit ABI "${abiMatch[1]}" is rejected on PICO OS 6 / Space Pro; restrict abiFilters strictly to "arm64-v8a".`,
        snippet: getLineText(source, loc.line),
      }),
    );
  }

  // 2. Require explicit arm64-v8a abiFilter
  if (!/["']arm64-v8a["']/.test(cleaned)) {
    const dcMatch = /\bdefaultConfig\s*\{/.exec(cleaned);
    const loc = dcMatch ? indexToLineCol(cleaned, dcMatch.index) : { line: 1, column: 1 };
    findings.push(
      createFinding({
        ruleId: 'SP-ANDROID-002',
        severity: 'error',
        file: filePath,
        line: loc.line,
        column: loc.column,
        message:
          'Android application module is missing ndk { abiFilters.add("arm64-v8a") } for 64-bit PICO Space Pro packaging.',
        snippet: getLineText(source, loc.line),
      }),
    );
  }

  // 3. Flag legacy compressed JNI packaging (breaks 16 KB ELF page alignment on Android 15/16 & Vibe Lab)
  const legacyTrueMatch = /\buseLegacyPackaging\s*=\s*true\b|\bextractNativeLibs\s*=\s*true\b/.exec(
    cleaned,
  );
  if (legacyTrueMatch) {
    const loc = indexToLineCol(cleaned, legacyTrueMatch.index);
    findings.push(
      createFinding({
        ruleId: 'SP-ANDROID-002',
        severity: 'error',
        file: filePath,
        line: loc.line,
        column: loc.column,
        message:
          'useLegacyPackaging = true / extractNativeLibs = true breaks 16 KB ELF page alignment required by Android 16 & PICO Vibe Lab.',
        snippet: getLineText(source, loc.line),
      }),
    );
  } else if (!/jniLibs\s*\{[\s\S]*?useLegacyPackaging\s*=\s*false/m.test(cleaned)) {
    const androidMatch = /\bandroid\s*\{/.exec(cleaned);
    const loc = androidMatch ? indexToLineCol(cleaned, androidMatch.index) : { line: 1, column: 1 };
    findings.push(
      createFinding({
        ruleId: 'SP-ANDROID-002',
        severity: 'warning',
        file: filePath,
        line: loc.line,
        column: loc.column,
        message:
          '16 KB JNI alignment hint: add packaging { jniLibs { useLegacyPackaging = false } } so arm64-v8a .so libraries stay uncompressed and 16 KB page-aligned.',
        snippet: getLineText(source, loc.line),
      }),
    );
  }

  // 4. Spatial asset noCompress check when Spatial SDK dependencies are used
  const usesSpatialSdk = /spatial|com\.pico\.spatial/.test(cleaned);
  if (usesSpatialSdk && !/\bnoCompress\b/.test(cleaned)) {
    const androidMatch = /\bandroid\s*\{/.exec(cleaned);
    const loc = androidMatch ? indexToLineCol(cleaned, androidMatch.index) : { line: 1, column: 1 };
    findings.push(
      createFinding({
        ruleId: 'SP-ANDROID-002',
        severity: 'warning',
        file: filePath,
        line: loc.line,
        column: loc.column,
        message:
          'Spatial SDK module is missing androidResources { noCompress += listOf(".bundle", ".glb", ".ktx", ".usdz") } for 3D asset streaming.',
        snippet: getLineText(source, loc.line),
      }),
    );
  }

  return findings;
}
