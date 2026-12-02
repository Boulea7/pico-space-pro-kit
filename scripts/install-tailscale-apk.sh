#!/usr/bin/env bash
set -euo pipefail

# Fetch and sideload the latest official Tailscale universal Android APK via ADB.
OUT_DIR="${1:-$HOME/Downloads}"
mkdir -p "$OUT_DIR"

ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

command -v adb >/dev/null 2>&1 || { echo "adb not found" >&2; exit 1; }
command -v curl >/dev/null 2>&1 || { echo "curl not found" >&2; exit 1; }

APK_NAME="$(curl -fsSL "https://pkgs.tailscale.com/stable/?mode=json" | python3 -c 'import sys,json; print(json.load(sys.stdin)["APKs"]["universal"])')"
APK_URL="https://pkgs.tailscale.com/stable/$APK_NAME"
APK_PATH="$OUT_DIR/$APK_NAME"

if [[ ! -f "$APK_PATH" ]]; then
  echo "Downloading $APK_URL -> $APK_PATH"
  curl -fL -o "$APK_PATH" "$APK_URL"
else
  echo "Using existing $APK_PATH"
fi

echo "Installing onto headset..."
adb "${ADB_ARGS[@]}" install -r "$APK_PATH"
adb "${ADB_ARGS[@]}" shell dumpsys package com.tailscale.ipn | grep -E "versionName=|versionCode=" | head -n 4
