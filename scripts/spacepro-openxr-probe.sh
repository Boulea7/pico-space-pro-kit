#!/usr/bin/env bash
set -euo pipefail

# Read-only inspector for PICO Space Pro OpenXR runtime, Spatial OS services, and XR extensions.
ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

command -v adb >/dev/null 2>&1 || { echo "adb not found in PATH" >&2; exit 1; }
adb "${ADB_ARGS[@]}" get-state >/dev/null

echo "=== Active OpenXR Loader Manifest ==="
adb "${ADB_ARGS[@]}" shell "cat /vendor/etc/openxr/1/active_runtime.json 2>/dev/null || true"

echo "=== Runtime Package Versions ==="
adb "${ADB_ARGS[@]}" shell '
  for pkg in com.pico.xr.openxr_runtime com.pico.spatial.runtime com.pico.mrservice com.pico.xr.runtime.ext; do
    ver="$(dumpsys package "$pkg" 2>/dev/null | grep -m1 "versionName=" | xargs)"
    echo "$pkg: ${ver:-not installed}"
  done
'

echo "=== Extracted OpenXR Runtime Extensions (libpxrruntime.so) ==="
adb "${ADB_ARGS[@]}" shell '
  rt_exts="$(unzip -p /product/priv-app/XRRuntime/XRRuntime.apk "lib/arm64-v8a/libpxrruntime.so" 2>/dev/null \
    | strings | grep -E "^XR_(KHR|EXT|EXTX|FB|META|ANDROID|BD|PICO|QCOM|MSFT|ML|EPIC|ALMALENCE)_[a-z][a-z0-9_]*$" | sort -u)"
  echo "count: $(echo "$rt_exts" | grep -c . || true)"
  echo "$rt_exts"
  echo ""
  echo "=== Plugin / Compositor / Loader String Counts ==="
  for entry in \
    "XRRuntime.apk:lib/arm64-v8a/libpxrplugin.so" \
    "XRRuntime.apk:lib/arm64-v8a/libpxrcompositor.so"; do
    so="${entry#*:}"
    c="$(unzip -p /product/priv-app/XRRuntime/XRRuntime.apk "$so" 2>/dev/null \
      | strings | grep -E "^XR_(KHR|EXT|EXTX|FB|META|ANDROID|BD|PICO|QCOM|MSFT|ML|EPIC|ALMALENCE)_[a-z][a-z0-9_]*$" | sort -u | wc -l | tr -d " ")"
    echo "$so: $c"
  done
  for sys_so in /system_ext/lib64/libopenxr_api.so /system/lib64/libopenxr_forwardloader.so; do
    c="$(strings "$sys_so" 2>/dev/null | grep -E "^XR_(KHR|EXT|EXTX|FB|META|ANDROID|BD|PICO|QCOM|MSFT|ML|EPIC|ALMALENCE)_[a-z][a-z0-9_]*$" | sort -u | wc -l | tr -d " ")"
    echo "$sys_so: $c"
  done
'
