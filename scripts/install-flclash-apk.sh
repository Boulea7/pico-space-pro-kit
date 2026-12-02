#!/usr/bin/env bash
set -euo pipefail

# Sideload FlClash Android APK onto PICO Space Pro (arm64-v8a).
# Usage: ./scripts/install-flclash-apk.sh
# Env overrides:
#   ADB_SERIAL=<device-serial>
#   FLCLASH_VERSION=v0.9.5   (defaults to latest release tag from GitHub API)

ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

VERSION="${FLCLASH_VERSION:-}"
if [[ -z "$VERSION" ]]; then
  VERSION="$(curl -fsSL https://api.github.com/repos/concord-net/FlClash/releases/latest \
    | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n 1)"
fi

if [[ -z "$VERSION" ]]; then
  echo "error: could not determine latest FlClash release version" >&2
  exit 1
fi

VER_NO_V="${VERSION#v}"
APK_NAME="FlClash-${VER_NO_V}-android-arm64.apk"
DOWNLOAD_URL="https://github.com/concord-net/FlClash/releases/download/${VERSION}/${APK_NAME}"
TMP_APK="$(mktemp "/tmp/${APK_NAME}.XXXXXX")"
trap 'rm -f "$TMP_APK"' EXIT

echo "Downloading ${APK_NAME} (${VERSION})..."
curl -fL --retry 2 -o "$TMP_APK" "$DOWNLOAD_URL"

echo "Installing onto PICO Space Pro..."
adb "${ADB_ARGS[@]}" install -r "$TMP_APK"

echo "Installed package info:"
adb "${ADB_ARGS[@]}" shell dumpsys package com.follow.clash | grep -E "versionName|versionCode|firstInstallTime|lastUpdateTime" | head -n 6 || true

cat <<'EOF'

Next steps inside the headset:
1. Open FlClash -> Profiles -> Import your local YAML profile (e.g. from /sdcard/Download/).
2. Approve the Android VPN consent dialog when enabling TUN mode.
Note: Android permits only one active VpnService at a time, so FlClash TUN and the official Tailscale VPN app cannot run concurrently. Rootless `spacepro-sshd` (:2222) and `tailcat` work normally alongside FlClash TUN.
EOF
