#!/usr/bin/env bash
set -euo pipefail

# Inspect PlayStation/Xbox/Switch HID & UVC support on PICO Space Pro and
# optionally sideload open-source gaming/streaming APKs (Moonlight, Chiaki, ALVR).
# Usage:
#   ./scripts/install-gaming-apks.sh --list
#   ./scripts/install-gaming-apks.sh --moonlight [--chiaki] [--alvr]
# Env override:
#   ADB_SERIAL=<device-serial>

ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

command -v adb >/dev/null 2>&1 || { echo "adb not found in PATH" >&2; exit 1; }

DO_LIST=0
DO_MOONLIGHT=0
DO_CHIAKI=0
DO_ALVR=0

if [[ $# -eq 0 ]]; then
  DO_LIST=1
fi

for arg in "$@"; do
  case "$arg" in
    --list) DO_LIST=1 ;;
    --moonlight) DO_MOONLIGHT=1 ;;
    --chiaki) DO_CHIAKI=1 ;;
    --alvr) DO_ALVR=1 ;;
    -h|--help)
      sed -n '3,12p' "$0"
      exit 0
      ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 2
      ;;
  esac
done

adb "${ADB_ARGS[@]}" get-state >/dev/null

if [[ "$DO_LIST" -eq 1 ]]; then
  echo "=== Kernel HID / Gamepad / UVC Support ==="
  adb "${ADB_ARGS[@]}" shell '
    if [ -r /proc/config.gz ]; then
      zcat /proc/config.gz | grep -E "CONFIG_(HID_PLAYSTATION|PLAYSTATION_FF|HID_SONY|JOYSTICK_XPAD|INPUT_UINPUT|UHID|USB_VIDEO_CLASS|MEDIA_USB_SUPPORT)=" || true
    fi
    echo "--- PlayStation (054c) / Xbox (045e) / Switch (057e) keylayouts ---"
    find /system/usr/keylayout /vendor/usr/keylayout /product/usr/keylayout -type f \( -iname "*054c*" -o -iname "*045e*" -o -iname "*057e*" \) 2>/dev/null | sort || true
    echo "--- USB Host / BLE / Vulkan / MIDI features ---"
    pm list features | grep -iE "usb\.host|bluetooth_le\.channel_sounding|vulkan\.version|software\.midi" | sort || true
  '
  echo ""
  echo "=== Open-Source Sideload Options ==="
  echo "  --moonlight : moonlight-stream/moonlight-android (latest app-nonRoot-release.apk)"
  echo "  --chiaki    : thestr4ng3r/chiaki PS4/PS5 Remote Play (v1.3.0 Android APK)"
  echo "  --alvr      : alvr-org/ALVR open-source SteamVR client (latest alvr_client_android.apk)"
fi

install_from_url() {
  local name="$1"
  local url="$2"
  local tmp_apk
  tmp_apk="$(mktemp "/tmp/${name}.XXXXXX.apk")"
  echo "Downloading ${name}..."
  curl -fL --retry 2 -o "$tmp_apk" "$url"
  echo "Installing ${name} onto PICO Space Pro..."
  adb "${ADB_ARGS[@]}" install -r "$tmp_apk"
  rm -f "$tmp_apk"
}

latest_apk_url() {
  local repo="$1"
  local pattern="$2"
  curl -fsSL "https://api.github.com/repos/${repo}/releases/latest" \
    | sed -n 's/.*"browser_download_url": *"\([^"]*\)".*/\1/p' \
    | grep -E "$pattern" | head -n 1
}

if [[ "$DO_MOONLIGHT" -eq 1 ]]; then
  url="$(latest_apk_url "moonlight-stream/moonlight-android" "app-nonRoot-release\\.apk$")"
  [[ -n "$url" ]] || { echo "error: could not resolve Moonlight APK URL" >&2; exit 1; }
  install_from_url "moonlight" "$url"
fi

if [[ "$DO_CHIAKI" -eq 1 ]]; then
  url="$(latest_apk_url "thestr4ng3r/chiaki" "Chiaki-.*-Android\\.apk$")"
  [[ -n "$url" ]] || { echo "error: could not resolve Chiaki APK URL" >&2; exit 1; }
  install_from_url "chiaki" "$url"
fi

if [[ "$DO_ALVR" -eq 1 ]]; then
  url="$(latest_apk_url "alvr-org/ALVR" "alvr_client_android\\.apk$")"
  [[ -n "$url" ]] || { echo "error: could not resolve ALVR APK URL" >&2; exit 1; }
  install_from_url "alvr" "$url"
fi
